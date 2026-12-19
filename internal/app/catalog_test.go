package app

import (
	"aigw-cli/internal/clients"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/secret"
	"context"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"
	"testing/iotest"
	"time"
)

func TestModelCatalogHelpersAndResponseParsing(t *testing.T) {
	for status, want := range map[CatalogStatus]string{
		CatalogEndpointUnavailable: "No supported",
		CatalogTokenUnavailable:    "Token unavailable",
		CatalogRequestFailed:       "Catalog request failed",
		"future":                   "future",
	} {
		if got := status.Label(); !strings.Contains(got, want) {
			t.Errorf("%q.Label() = %q", status, got)
		}
	}

	parseTests := []struct {
		name string
		body string
		want []string
		fail bool
	}{
		{name: "invalid JSON", body: `{`, fail: true},
		{name: "missing data", body: `{}`, fail: true},
		{name: "non-array", body: `{"data":{}}`, fail: true},
		{name: "all shapes", body: `{"data":["z",{"id":"a"},{"model":"b"},{"name":"c"},{"id":"a"}]}`, want: []string{"a", "b", "c", "z"}},
	}
	for _, test := range parseTests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseIDs([]byte(test.body))
			if test.fail {
				if err == nil {
					t.Fatal("expected parse failure")
				}
				return
			}
			if err != nil || strings.Join(got, ",") != strings.Join(test.want, ",") {
				t.Fatalf("models=%#v error=%v", got, err)
			}
		})
	}
}

func TestFetchModelIDsRequestErrorsAndEndpointForms(t *testing.T) {
	endpoint := "://bad"
	if _, _, err := fetchIDs(context.Background(), catalogHTTPClient(nil), endpoint, domain.ProtocolResponses, "token"); err == nil {
		t.Fatal("expected URL error")
	}

	want := errors.New("network failed")
	endpoint = "https://one.test/v1"
	client := catalogHTTPClient(func(*http.Request) (*http.Response, error) { return nil, want })
	if _, _, err := fetchIDs(context.Background(), client, endpoint, domain.ProtocolResponses, "token"); !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}

	for _, endpoint := range []string{"https://one.test", "https://one.test/models"} {
		t.Run(endpoint, func(t *testing.T) {
			client := catalogHTTPClient(func(request *http.Request) (*http.Response, error) {
				if request.URL.Path != "/models" || request.Header.Get("Authorization") != "Bearer token" {
					t.Fatalf("request = %#v", request)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"data":["gpt"]}`)), Request: request}, nil
			})
			ids, source, err := fetchIDs(context.Background(), client, endpoint, domain.ProtocolResponses, "token")
			if err != nil || len(ids) != 1 || ids[0] != "gpt" {
				t.Fatalf("ids=%#v error=%v", ids, err)
			}
			if !strings.HasSuffix(source, "/models") {
				t.Fatalf("source = %q", source)
			}
		})
	}

	endpoint = "https://one.test/v1"
	client = catalogHTTPClient(func(request *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusBadGateway, Body: io.NopCloser(strings.NewReader("bad")), Request: request}, nil
	})
	if _, _, err := fetchIDs(context.Background(), client, endpoint, domain.ProtocolResponses, "token"); err == nil || !strings.Contains(err.Error(), "HTTP 502") {
		t.Fatalf("error = %v", err)
	}
}

func TestCatalogMembershipRequiresACompleteResponse(t *testing.T) {
	interrupted := errors.New("catalog read interrupted")
	for _, test := range []struct {
		name string
		body io.Reader
	}{
		{name: "read failure after valid JSON", body: io.MultiReader(strings.NewReader(`{"data":[{"id":"listed"}]}`), iotest.ErrReader(interrupted))},
		{name: "oversized response", body: strings.NewReader(`{"data":[{"id":"listed"}]}` + strings.Repeat(" ", 4<<20))},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := catalogHTTPClient(func(request *http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(test.body), Request: request}, nil
			})
			if ids, _, err := fetchIDs(context.Background(), client, "https://catalog.test/v1", domain.ProtocolResponses, "token"); err == nil || len(ids) != 0 {
				t.Fatalf("incomplete catalog established membership: ids=%v error=%v", ids, err)
			}
		})
	}
}

type recordingClient struct{ path string }

func (client *recordingClient) Do(request *http.Request) (*http.Response, error) {
	client.path = request.URL.Path
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`{"data":[{"id":"zeta"},{"id":"alpha"},{"id":"alpha"}]}`)),
		Request:    request,
	}, nil
}

func TestFetchIDsOwnsCatalogProtocol(t *testing.T) {
	client := &recordingClient{}
	ids, _, err := fetchIDs(context.Background(), client, "https://gateway.test/v1", domain.ProtocolResponses, "token")
	if err != nil {
		t.Fatal(err)
	}
	if client.path != "/v1/models" {
		t.Fatalf("path = %q, want /v1/models", client.path)
	}
	if got := strings.Join(ids, ","); got != "alpha,zeta" {
		t.Fatalf("IDs = %q, want alpha,zeta", got)
	}
}

func TestCatalogObservationsFollowProviderOrder(t *testing.T) {
	cfg := configuredCatalog()
	cfg.Providers["alpha"] = domain.Provider{Label: "Alpha"}
	client := catalogHTTPClient(func(request *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"data":["gpt-codex"]}`)), Request: request}, nil
	})
	observations := DiscoverCatalog(context.Background(), catalogSecrets(t, map[string]string{"gateway": "token"}), client, cfg).Observations
	if len(observations) != 3 || observations[0].Provider != "alpha" || observations[1].Provider != "gateway" || observations[2].Provider != "gateway" {
		t.Fatalf("catalog observations = %#v", observations)
	}
}

func TestCatalogObservationSeparatesProtocolCapabilitiesAndDifferences(t *testing.T) {
	cfg := domain.NewConfig(clients.Admission())
	cfg.Providers["gateway"] = domain.Provider{
		Label: "Gateway",
		Endpoints: domain.Endpoints{
			Chat:      "https://chat.test/v1",
			Responses: "https://responses.test/v1",
		},
	}
	cfg.Families["shared"] = domain.Family{Label: "Shared"}
	cfg.Families["missing"] = domain.Family{Label: "Missing"}
	cfg.Models[domain.NewModelRef("gateway", "provider-shared")] = domain.Model{
		Label:      "Chat",
		Provider:   "gateway",
		Family:     "shared",
		ID:         "provider-shared",
		Deprecated: true,
		Protocols: map[domain.EndpointProtocol][]domain.Capability{
			domain.ProtocolChat: {domain.CapabilityText},
		},
	}
	cfg.Models[domain.NewModelRef("gateway", "provider-shared")] = domain.Model{
		Label:    "Responses",
		Provider: "gateway",
		Family:   "shared",
		ID:       "provider-shared",
		Protocols: map[domain.EndpointProtocol][]domain.Capability{
			domain.ProtocolResponses: {
				domain.CapabilityText,
				domain.CapabilityReasoning,
			},
		},
	}
	cfg.Models[domain.NewModelRef("gateway", "provider-missing")] = domain.Model{
		Label:    "Missing",
		Provider: "gateway",
		Family:   "missing",
		ID:       "provider-missing",
		Protocols: map[domain.EndpointProtocol][]domain.Capability{
			domain.ProtocolResponses: {domain.CapabilityText},
		},
	}

	before := cfg.Clone()
	client := catalogHTTPClient(func(request *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Body: io.NopCloser(strings.NewReader(
				`{"data":[{"id":"provider-shared"},{"id":"provider-new"}]}`,
			)),
			Request: request,
		}, nil
	})
	result := DiscoverCatalog(context.Background(), catalogSecrets(t, map[string]string{"gateway": "token"}), client, cfg)
	if !reflect.DeepEqual(cfg, before) {
		t.Fatalf("catalog observation mutated configuration:\nbefore=%#v\nafter=%#v", before, cfg)
	}
	assertObservationIdentityAndSources(t, result)
	for _, protocol := range []domain.EndpointProtocol{domain.ProtocolChat, domain.ProtocolResponses} {
		observation := observationForProtocol(t, result, protocol)
		if len(observation.Models) != 2 || observation.Models[0].ID != "provider-new" || observation.Models[1].ID != "provider-shared" {
			t.Fatalf("%s lists %#v, want every listed ID once, sorted", protocol, observation.Models)
		}
	}
}

func assertObservationIdentityAndSources(t *testing.T, result CatalogReport) {
	t.Helper()
	if len(result.Observations) != 2 {
		t.Fatalf("observations = %#v", result.Observations)
	}

	chat := observationForProtocol(t, result, domain.ProtocolChat)
	responses := observationForProtocol(t, result, domain.ProtocolResponses)
	if chat.ObservationID == "" || responses.ObservationID == "" || chat.ObservationID == responses.ObservationID {
		t.Fatalf("observation identities do not bind protocol: chat=%q responses=%q", chat.ObservationID, responses.ObservationID)
	}
	if got := catalogObservationID("gateway", domain.ProtocolResponses, responses.Source.Endpoint, []string{"provider-new", "provider-shared"}); got != responses.ObservationID {
		t.Fatalf("observation identity depends on provider order: got %q want %q", got, responses.ObservationID)
	}
	if chat.Source.Endpoint != "https://chat.test/v1/models" || responses.Source.Endpoint != "https://responses.test/v1/models" {
		t.Fatalf("sources = chat %#v responses %#v", chat.Source, responses.Source)
	}
}

func TestCatalogParsingRejectsAmbiguousProviderIdentifiers(t *testing.T) {
	for _, body := range []string{
		`{"data":[{"id":"one","model":"two"}]}`,
		`{"data":[{"id":3}]}`,
		`{"data":[{}]}`,
		`{"data":[null]}`,
		`{"data":[" "]}`,
	} {
		if ids, err := parseIDs([]byte(body)); err == nil || len(ids) != 0 {
			t.Fatalf("ambiguous catalog item established identity: body=%s ids=%#v error=%v", body, ids, err)
		}
	}

	ids, err := parseIDs([]byte(`{"data":[{"id":" exact ","model":"exact"},"zeta","exact"]}`))
	if err != nil || !reflect.DeepEqual(ids, []string{"exact", "zeta"}) {
		t.Fatalf("normalized IDs = %#v, error=%v", ids, err)
	}
}

// encoding/json reads null as an empty list and keeps the last of repeated
// members, so these responses would otherwise become confident observations.
// Other provider members, repeated or not, are not evidence and stay ignored.
func TestCatalogParsingRejectsAmbiguousContainers(t *testing.T) {
	for _, body := range []string{
		`{"data":null}`,
		`{"data":[],"data":["shadowed"]}`,
		`{"data":["shadowed"],"data":[]}`,
		`{"data":[{"id":"one","id":"two"}]}`,
		`{"data":[{"id":"same","id":"same"}]}`,
		`{"data":[{"model":"one","model":"two"}]}`,
		`{"data":[{"name":"one","name":"two"}]}`,
	} {
		if ids, err := parseIDs([]byte(body)); err == nil || len(ids) != 0 {
			t.Fatalf("ambiguous catalog established membership: body=%s ids=%#v error=%v", body, ids, err)
		}
	}
	for body, want := range map[string][]string{
		`{"data":[]}`: {},
		`{"object":"list","data":[{"id":"one","object":"model","owned_by":"x","owned_by":"y"}],"has_more":false,"has_more":true}`: {"one"},
	} {
		if ids, err := parseIDs([]byte(body)); err != nil || !reflect.DeepEqual(ids, want) {
			t.Fatalf("valid catalog body=%s ids=%#v error=%v", body, ids, err)
		}
	}
}

func observationForProtocol(t *testing.T, output CatalogReport, protocol domain.EndpointProtocol) CatalogObservation {
	t.Helper()
	for _, observation := range output.Observations {
		if observation.Source.Protocol == protocol {
			return observation
		}
	}
	t.Fatalf("protocol %q not observed: %#v", protocol, output.Observations)
	return CatalogObservation{}
}

// catalogSecrets returns a Token store that holds the given Account Tokens.
func catalogSecrets(t *testing.T, values map[string]string) secret.Store {
	t.Helper()
	store := secret.NewMemoryStore()
	for account, value := range values {
		if err := store.Set(account, value); err != nil {
			t.Fatal(err)
		}
	}
	return store
}

// concurrentCatalogs answers each catalog request only once every expected
// request has arrived, so a discovery that reads one source at a time never
// finishes; it records the requests.
type concurrentCatalogs struct {
	mu       sync.Mutex
	expected int
	arrived  chan struct{}
	requests []string
}

func (catalogs *concurrentCatalogs) Do(request *http.Request) (*http.Response, error) {
	catalogs.mu.Lock()
	catalogs.requests = append(catalogs.requests, request.Header.Get("X-Api-Key")+request.Header.Get("Authorization")+" "+request.URL.String())
	if len(catalogs.requests) == catalogs.expected {
		close(catalogs.arrived)
	}
	catalogs.mu.Unlock()
	select {
	case <-catalogs.arrived:
	case <-request.Context().Done():
		return nil, request.Context().Err()
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"data":["shared"]}`)), Request: request}, nil
}

// TestDiscoverCatalogReadsEachDistinctSourceOnceAndConcurrently shows that
// two protocols on one URL with one authentication share one read, that each
// distinct read runs at once, and that both observations get its result.
func TestDiscoverCatalogReadsEachDistinctSourceOnceAndConcurrently(t *testing.T) {
	cfg := domain.NewConfig(clients.Admission())
	cfg.Providers["one"] = domain.Provider{Label: "One", Endpoints: domain.Endpoints{
		Anthropic: "https://one.test", Responses: "https://one.test/v1", Chat: "https://one.test/v1",
	}}
	cfg.Providers["two"] = domain.Provider{Label: "Two", Endpoints: domain.Endpoints{Responses: "https://two.test/v1"}}
	catalogs := &concurrentCatalogs{expected: 3, arrived: make(chan struct{})}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	report := DiscoverCatalog(ctx, catalogSecrets(t, map[string]string{"one": "one-token", "two": "two-token"}), catalogs, cfg)
	if len(catalogs.requests) != 3 {
		t.Fatalf("requests = %q", catalogs.requests)
	}
	if len(report.Observations) != 4 {
		t.Fatalf("observations = %+v", report.Observations)
	}
	for _, observation := range report.Observations {
		if observation.Status != CatalogOK || len(observation.Models) != 1 || observation.Models[0].ID != "shared" {
			t.Fatalf("observation = %+v", observation)
		}
	}
}

// TestCatalogFailuresKeepTheirCause shows that a status, a response that is
// not a catalog and a failed credential backend keep a cause that a caller
// can classify.
func TestCatalogFailuresKeepTheirCause(t *testing.T) {
	cfg := domain.NewConfig(clients.Admission())
	cfg.Providers["status"] = domain.Provider{Label: "Status", Endpoints: domain.Endpoints{Responses: "https://status.test/v1"}}
	cfg.Providers["format"] = domain.Provider{Label: "Format", Endpoints: domain.Endpoints{Responses: "https://format.test/v1"}}
	client := catalogHTTPClient(func(request *http.Request) (*http.Response, error) {
		if request.URL.Host == "status.test" {
			return &http.Response{StatusCode: http.StatusTeapot, Body: io.NopCloser(strings.NewReader("{}")), Request: request}, nil
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("[]")), Request: request}, nil
	})
	report := DiscoverCatalog(context.Background(), catalogSecrets(t, map[string]string{"status": "token", "format": "token"}), client, cfg)
	for _, observation := range report.Observations {
		status, answered := errors.AsType[*CatalogStatusError](observation.Failure)
		switch observation.Provider {
		case "status":
			if !answered || status.Status != http.StatusTeapot || status.Error() != "model catalog endpoint returned HTTP 418" {
				t.Fatalf("a status failure = %v", observation.Failure)
			}
		case "format":
			if !errors.Is(observation.Failure, ErrCatalogFormat) {
				t.Fatalf("a format failure = %v", observation.Failure)
			}
		}
	}
}

// A catalog that reports more pages is read to its last page through the
// last_id cursor, so a model on a later page is observed.
func TestFetchIDsFollowsTheCatalogCursor(t *testing.T) {
	var seen []string
	client := catalogHTTPClient(func(request *http.Request) (*http.Response, error) {
		seen = append(seen, request.URL.RequestURI())
		body := `{"data":[{"id":"model-one"}],"has_more":true,"last_id":"model-one"}`
		if request.URL.Query().Get("after_id") == "model-one" {
			body = `{"data":[{"id":"model-two"}],"has_more":false,"last_id":"model-two"}`
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Request: request}, nil
	})
	ids, source, err := fetchIDs(context.Background(), client, "https://gateway.test/v1", domain.ProtocolAnthropic, "token")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(ids, ","); got != "model-one,model-two" {
		t.Fatalf("IDs = %q, want both pages", got)
	}
	if len(seen) != 2 || seen[0] != "/v1/models" || seen[1] != "/v1/models?after_id=model-one" {
		t.Fatalf("requests = %q", seen)
	}
	if source != "https://gateway.test/v1/models" {
		t.Fatalf("source = %q, want the first page without a cursor", source)
	}
}

// A page that says more follows without naming a cursor, or whose cursor
// repeats the one just read, is not a catalog that can be read to its end.
func TestFetchIDsRefusesACursorThatCannotAdvance(t *testing.T) {
	for name, body := range map[string]string{
		"no cursor":    `{"data":["one"],"has_more":true}`,
		"stuck cursor": `{"data":["one"],"has_more":true,"last_id":"same"}`,
		"not a bool":   `{"data":["one"],"has_more":"yes","last_id":"next"}`,
	} {
		t.Run(name, func(t *testing.T) {
			client := catalogHTTPClient(func(request *http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Request: request}, nil
			})
			if ids, _, err := fetchIDs(context.Background(), client, "https://gateway.test/v1", domain.ProtocolAnthropic, "token"); !errors.Is(err, ErrCatalogFormat) || len(ids) != 0 {
				t.Fatalf("ids=%v error=%v", ids, err)
			}
		})
	}
	// A cursor that repeats the previous one never ends the read.
	client := catalogHTTPClient(func(request *http.Request) (*http.Response, error) {
		cursor := request.URL.Query().Get("after_id")
		body := `{"data":["one"],"has_more":true,"last_id":"same"}`
		if cursor == "same" {
			body = `{"data":["two"],"has_more":true,"last_id":"same"}`
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Request: request}, nil
	})
	if ids, _, err := fetchIDs(context.Background(), client, "https://gateway.test/v1", domain.ProtocolAnthropic, "token"); !errors.Is(err, ErrCatalogFormat) || len(ids) != 0 {
		t.Fatalf("stuck cursor: ids=%v error=%v", ids, err)
	}
}
