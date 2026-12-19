package app

import (
	"aigw-cli/internal/domain"
	"aigw-cli/internal/secret"
	"aigw-cli/internal/secret/probe"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// Label describes the status for a person.
func (status CatalogStatus) Label() string {
	switch status {
	case CatalogOK:
		return string(status)
	case CatalogEndpointUnavailable:
		return "No supported model catalog endpoint is configured"
	case CatalogTokenUnavailable:
		return "Token unavailable"
	case CatalogCredentialUnavailable:
		return "Credential backend failed; catalog was not queried"
	case CatalogRequestFailed:
		return "Catalog request failed; configuration was not changed"
	default:
		return string(status)
	}
}

// CatalogModel is one model ID that a provider catalog lists.
type CatalogModel struct {
	ID string `json:"id"`
}

// CatalogSource is the endpoint and protocol that one observation read.
type CatalogSource struct {
	Protocol domain.EndpointProtocol `json:"protocol"`
	Endpoint string                  `json:"endpoint"`
}

// CatalogObservation is one provider's catalog for one protocol: the model
// IDs that it lists, in sorted order.
type CatalogObservation struct {
	ObservationID   string         `json:"observation_id,omitempty"`
	Provider        string         `json:"provider"`
	Label           string         `json:"label"`
	Source          CatalogSource  `json:"source"`
	SecretAvailable bool           `json:"secret_available"`
	Status          CatalogStatus  `json:"status"`
	Models          []CatalogModel `json:"models"`
	// Failure is why the catalog could not be read: the credential backend's
	// failure or the request's, such as a CatalogStatusError. Documents do
	// not carry it.
	Failure error `json:"-"`
}

// CatalogStatusError is a catalog request that its endpoint answered with a
// status other than success.
type CatalogStatusError struct{ Status int }

// Error names the status.
func (e *CatalogStatusError) Error() string {
	return fmt.Sprintf("model catalog endpoint returned HTTP %d", e.Status)
}

// ErrCatalogFormat marks a successful response that is not one complete,
// unambiguous model list, which the same request would not change.
var ErrCatalogFormat = errors.New("the response is not a model catalog")

// CatalogStatus is the outcome of one catalog observation.
type CatalogStatus string

// The catalog statuses.
const (
	CatalogOK                    CatalogStatus = "ok"
	CatalogEndpointUnavailable   CatalogStatus = "catalog_endpoint_unavailable"
	CatalogCredentialUnavailable CatalogStatus = "credential_backend_failed"
	CatalogTokenUnavailable      CatalogStatus = "token_unavailable"
	CatalogRequestFailed         CatalogStatus = "request_failed"
)

// CatalogReport holds every catalog observation of one discovery.
type CatalogReport struct {
	Observations []CatalogObservation `json:"observations"`
}

// DiscoverCatalog reads each configured provider's catalog for each protocol
// it serves, without changing configuration. It reads the providers' Tokens
// one provider at a time, and then sends every distinct catalog request at
// once: protocols whose requests are the same share one read, and each read
// keeps its own 15-second bound, so the whole discovery takes one bound.
func DiscoverCatalog(ctx context.Context, secrets secret.Store, client HTTPDoer, cfg domain.Config) CatalogReport {
	result := CatalogReport{Observations: []CatalogObservation{}}
	var reads []*catalogRead
	pending := map[string]*catalogRead{}
	for _, providerID := range cfg.ProviderIDs() {
		provider := cfg.Providers[providerID]
		sources := catalogSources(provider)
		if len(sources) == 0 {
			result.Observations = append(result.Observations, CatalogObservation{
				Provider: providerID, Label: provider.Label, Status: CatalogEndpointUnavailable, Models: []CatalogModel{},
			})
			continue
		}
		// Whether the provider has a Token that AIGW can use is the one
		// judgement of secret.ObserveToken; only a usable Token is read.
		observation := secret.ObserveToken(secrets, providerID)
		secretAvailable, observationErr := observation.Usable(), observation.Unobserved
		if observation.Refusal != nil {
			observationErr = observation.Refusal
		}
		var token string
		if secretAvailable {
			token, observationErr = secrets.Get(providerID)
		}
		for _, source := range sources {
			entry := CatalogObservation{
				Provider: providerID, Label: provider.Label, Source: source,
				SecretAvailable: secretAvailable, Models: []CatalogModel{},
			}
			switch {
			case observationErr != nil:
				entry.Status, entry.Failure = CatalogCredentialUnavailable, observationErr
			case !secretAvailable:
				entry.Status = CatalogTokenUnavailable
			default:
				key := providerID + "\x00" + domain.CatalogRequestKey(source.Endpoint, source.Protocol)
				if pending[key] == nil {
					pending[key] = &catalogRead{source: source, token: token}
					reads = append(reads, pending[key])
				}
				pending[key].observations = append(pending[key].observations, len(result.Observations))
			}
			result.Observations = append(result.Observations, entry)
		}
	}
	var wait sync.WaitGroup
	for _, read := range reads {
		wait.Go(func() {
			read.ids, read.endpoint, read.err = fetchIDs(ctx, client, read.source.Endpoint, read.source.Protocol, read.token)
		})
	}
	wait.Wait()
	for _, read := range reads {
		for _, index := range read.observations {
			read.record(&result.Observations[index])
		}
	}
	return result
}

// catalogRead is one distinct catalog request, the observations that it
// answers, and its outcome.
type catalogRead struct {
	source       CatalogSource
	token        string
	observations []int
	ids          []string
	endpoint     string
	err          error
}

// record completes an observation that the read answers: a failure, or the
// model IDs that the catalog lists.
func (read *catalogRead) record(entry *CatalogObservation) {
	if read.err != nil {
		entry.Status, entry.Failure = CatalogRequestFailed, read.err
		return
	}
	entry.Status = CatalogOK
	entry.Source.Endpoint = read.endpoint
	ids := slices.Sorted(slices.Values(read.ids))
	for _, id := range ids {
		entry.Models = append(entry.Models, CatalogModel{ID: id})
	}
	entry.ObservationID = catalogObservationID(entry.Provider, entry.Source.Protocol, read.endpoint, read.ids)
}

func catalogSources(account domain.Provider) []CatalogSource {
	protocols := []domain.EndpointProtocol{
		domain.ProtocolAnthropic,
		domain.ProtocolChat,
		domain.ProtocolResponses,
	}
	slices.SortFunc(protocols, domain.CompareProtocols)
	sources := make([]CatalogSource, 0, len(protocols))
	for _, protocol := range protocols {
		if endpoint := strings.TrimRight(account.Endpoints.For(protocol), "/"); endpoint != "" {
			sources = append(sources, CatalogSource{Protocol: protocol, Endpoint: endpoint})
		}
	}
	return sources
}

func catalogObservationID(account string, protocol domain.EndpointProtocol, endpoint string, ids []string) string {
	ids = slices.Clone(ids)
	slices.Sort(ids)
	parts := append([]string{account, string(protocol), endpoint}, ids...)
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(parts, "\x00"))))
}

// fetchIDs fetches and parses the model catalog exposed by one exact wire protocol.
// A catalog that reports more pages is followed by its last_id cursor within
// the one request deadline and one size budget, so the IDs are the whole
// catalog and never a silently shortened first page.
func fetchIDs(parent context.Context, client HTTPDoer, endpoint string, protocol domain.EndpointProtocol, token string) ([]string, string, error) {
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	const (
		maximumCatalogBytes = 4 << 20
		maximumCatalogPages = 1000
	)
	var (
		ids     []string
		seen    = map[string]bool{}
		first   string
		cursor  string
		used    int
		pageNum int
	)
	for {
		pageNum++
		if pageNum > maximumCatalogPages {
			return nil, first, fmt.Errorf("%w: it has more than %d pages", ErrCatalogFormat, maximumCatalogPages)
		}
		request, err := domain.ModelCatalogRequest(ctx, endpoint, protocol, token)
		if err != nil {
			return nil, "", err
		}
		if cursor != "" {
			query := request.URL.Query()
			query.Set("after_id", cursor)
			request.URL.RawQuery = query.Encode()
		}
		if first == "" {
			first = request.URL.String()
		}
		response, err := probe.Send(client, request)
		if err != nil {
			return nil, first, err
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			_ = response.Body.Close()
			return nil, first, &CatalogStatusError{Status: response.StatusCode}
		}
		body, readErr := io.ReadAll(io.LimitReader(response.Body, int64(maximumCatalogBytes-used)+1))
		_ = response.Body.Close()
		if readErr != nil {
			return nil, first, fmt.Errorf("model catalog response could not be read completely")
		}
		if len(body) > maximumCatalogBytes-used {
			return nil, first, fmt.Errorf("%w: it exceeds the %d-byte limit", ErrCatalogFormat, maximumCatalogBytes)
		}
		used += len(body)
		page, err := parseCatalogPage(body)
		if err != nil {
			return nil, first, fmt.Errorf("%w: %w", ErrCatalogFormat, err)
		}
		for _, id := range page.ids {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
		if !page.hasMore {
			break
		}
		if page.lastID == cursor {
			return nil, first, fmt.Errorf("%w: the cursor did not advance", ErrCatalogFormat)
		}
		cursor = page.lastID
	}
	sort.Strings(ids)
	return ids, first, nil
}

// catalogPage is one response page: its IDs, and the cursor that names the
// next page when the catalog reports more.
type catalogPage struct {
	ids     []string
	hasMore bool
	lastID  string
}

// parseCatalogPage reads one catalog page, including the has_more flag and
// the last_id cursor that Anthropic's /v1/models uses for the next page.
func parseCatalogPage(data []byte) (catalogPage, error) {
	members, ids, err := parseCatalogData(data, "has_more", "last_id")
	if err != nil {
		return catalogPage{}, err
	}
	page := catalogPage{ids: ids}
	if raw, present := members["has_more"]; present {
		if err := json.Unmarshal(raw, &page.hasMore); err != nil {
			return catalogPage{}, fmt.Errorf("model catalog response has_more is not a boolean")
		}
	}
	if raw, present := members["last_id"]; present && string(bytes.TrimSpace(raw)) != "null" {
		if err := json.Unmarshal(raw, &page.lastID); err != nil {
			return catalogPage{}, fmt.Errorf("model catalog response last_id is not a string")
		}
		page.lastID = strings.TrimSpace(page.lastID)
	}
	if page.hasMore && page.lastID == "" {
		return catalogPage{}, fmt.Errorf("model catalog response has_more is true without a last_id cursor")
	}
	return page, nil
}

// parseIDs accepts unambiguous common model item shapes and preserves exact IDs.
// The model list must be one array, and each item may name its identifier
// once: encoding/json would read null as an empty list and keep the last of
// repeated members, turning an ambiguous response into a confident observation.
func parseIDs(data []byte) ([]string, error) {
	_, ids, err := parseCatalogData(data)
	return ids, err
}

func parseCatalogData(data []byte, pagination ...string) (map[string]json.RawMessage, []string, error) {
	if !json.Valid(data) {
		return nil, nil, fmt.Errorf("model catalog response is not valid JSON")
	}
	members, err := catalogMembers(data, append([]string{"data"}, pagination...)...)
	if errors.Is(err, errNotObject) {
		return nil, nil, fmt.Errorf("model catalog response is not a JSON object")
	}
	if err != nil {
		return nil, nil, fmt.Errorf("model catalog response %w", err)
	}
	list, present := members["data"]
	if !present {
		return nil, nil, fmt.Errorf("model catalog response is missing the data field")
	}
	var items []json.RawMessage
	if list = bytes.TrimSpace(list); len(list) == 0 || list[0] != '[' || json.Unmarshal(list, &items) != nil {
		return nil, nil, fmt.Errorf("model catalog response data field is not an array")
	}
	ids := []string{}
	seen := map[string]bool{}
	for index, item := range items {
		id, err := parseCatalogID(item)
		if err != nil {
			return nil, nil, fmt.Errorf("model catalog item %d: %w", index, err)
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return members, ids, nil
}

func parseCatalogID(data json.RawMessage) (string, error) {
	var direct string
	if err := json.Unmarshal(data, &direct); err == nil {
		if direct = strings.TrimSpace(direct); direct == "" {
			return "", fmt.Errorf("identifier is empty")
		}
		return direct, nil
	}

	members, err := catalogMembers(data, "id", "model", "name")
	if errors.Is(err, errNotObject) {
		return "", fmt.Errorf("expected a string or object identifier")
	}
	if err != nil {
		return "", err
	}
	identifiers := map[string]bool{}
	for _, key := range []string{"id", "model", "name"} {
		raw, exists := members[key]
		if !exists {
			continue
		}
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return "", fmt.Errorf("%s is not a string", key)
		}
		if value = strings.TrimSpace(value); value == "" {
			return "", fmt.Errorf("%s is empty", key)
		}
		identifiers[value] = true
	}
	if len(identifiers) == 0 {
		return "", fmt.Errorf("identifier field is missing")
	}
	if len(identifiers) > 1 {
		return "", fmt.Errorf("identifier fields contradict each other")
	}
	for identifier := range identifiers {
		return identifier, nil
	}
	panic("unreachable")
}

var errNotObject = errors.New("not a JSON object")

// catalogMembers decodes one valid JSON object and returns the named members,
// refusing a repeated one. Other members are provider extensions; they are
// skipped unread, repeated or not.
func catalogMembers(data []byte, names ...string) (map[string]json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return nil, errNotObject
	}
	members := map[string]json.RawMessage{}
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		name, _ := token.(string)
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
		if !slices.Contains(names, name) {
			continue
		}
		if _, repeated := members[name]; repeated {
			return nil, fmt.Errorf("repeats the %s member", name)
		}
		members[name] = value
	}
	return members, nil
}
