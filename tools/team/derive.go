package main

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"aigw-cli/internal/domain"
	"aigw-cli/internal/store"
)

// FindingKind names one class of disagreement between the declaration and the
// observation.
type FindingKind string

const (
	// FindingMissing marks a declared line that the observation lists no model
	// for.
	FindingMissing FindingKind = "missing"
	// FindingProtocol marks a declared protocol that the catalog did not list
	// the model on, or a listing on a protocol the declaration does not name.
	FindingProtocol FindingKind = "protocol"
)

// Finding is one disagreement, phrased for the person who refreshes the file.
type Finding struct {
	Kind    FindingKind
	Message string
}

// Result is one derivation: the shipped file's bytes, the definition of every
// model it emits in emission order, and every disagreement.
type Result struct {
	Data     []byte
	Models   []ModelDefinition
	Findings []Finding
}

// separators delimit a channel token inside a model ID.
const separators = "-_.:/ "

// Derive projects the shipped team file from the declaration and the record.
// It reads nothing else, and equal inputs produce equal bytes.
func Derive(curation Curation, observation Observation) (Result, error) {
	admitted, err := admission(curation)
	if err != nil {
		return Result{}, err
	}
	listed := listedModels(observation)
	holds := holdIndex(curation)
	cfg := domain.NewConfig(admitted)
	if err := addProviders(&cfg, curation); err != nil {
		return Result{}, err
	}
	if err := addFamilies(&cfg, curation); err != nil {
		return Result{}, err
	}
	findings, models, err := addModels(&cfg, curation, holds, listed)
	if err != nil {
		return Result{}, err
	}
	if err := addRecommendations(&cfg, curation, holds); err != nil {
		return Result{}, err
	}
	data, err := store.ExportTeamFile(cfg)
	if err != nil {
		return Result{}, err
	}
	return Result{Data: data, Models: models, Findings: findings}, nil
}

// admission is the client set that the shipped file declares. A malformed
// client declaration is refused here rather than in a panic, so that a
// declaration built by hand reaches the same error as one read from the file.
func admission(curation Curation) (domain.Admission, error) {
	seen := map[string]bool{}
	specs := make([]domain.ClientSpec, 0, len(curation.Clients))
	for _, client := range curation.Clients {
		if client.ID == "" {
			return domain.Admission{}, errors.New("a client has no id")
		}
		if seen[client.ID] {
			return domain.Admission{}, fmt.Errorf("client %q is declared twice", client.ID)
		}
		seen[client.ID] = true
		if len(client.Protocols) == 0 {
			return domain.Admission{}, fmt.Errorf("client %q declares no protocol", client.ID)
		}
		resolved, err := protocols(client.Protocols)
		if err != nil {
			return domain.Admission{}, fmt.Errorf("client %q: %w", client.ID, err)
		}
		specs = append(specs, domain.ClientSpec{ID: client.ID, EndpointProtocols: resolved})
	}
	return domain.NewAdmission(specs...), nil
}

// holdIndex indexes the declaration as provider → family → hold.
func holdIndex(curation Curation) map[string]map[string]CurationHold {
	index := make(map[string]map[string]CurationHold, len(curation.Providers))
	for _, family := range curation.Families {
		for _, hold := range family.Holds {
			if index[hold.Provider] == nil {
				index[hold.Provider] = map[string]CurationHold{}
			}
			index[hold.Provider][family.ID] = hold
		}
	}
	return index
}

// match is the token that a listed ID must carry to belong to hold's line.
func match(family CurationFamily, hold CurationHold) string {
	if hold.Match != "" {
		return hold.Match
	}
	return family.ID
}

// listedModels indexes the record as provider → model ID → the protocols that
// listed it.
func listedModels(observation Observation) map[string]map[string][]string {
	index := make(map[string]map[string][]string, len(observation.Providers))
	for _, provider := range observation.Providers {
		models := map[string][]string{}
		for _, source := range provider.Sources {
			for _, id := range source.Models {
				if !slices.Contains(models[id], source.Protocol) {
					models[id] = append(models[id], source.Protocol)
				}
			}
		}
		index[provider.ID] = models
	}
	return index
}

func addProviders(cfg *domain.Config, curation Curation) error {
	for _, declared := range curation.Providers {
		provider, err := provider(declared)
		if err != nil {
			return err
		}
		if err := cfg.AppendProvider(declared.ID, provider); err != nil {
			return err
		}
	}
	return nil
}

func provider(declared CurationProvider) (domain.Provider, error) {
	provider := domain.Provider{Label: declared.Label}
	for name, endpoint := range declared.Endpoints {
		resolved, err := protocol(name)
		if err != nil {
			return domain.Provider{}, fmt.Errorf("provider %q: %w", declared.ID, err)
		}
		switch resolved {
		case domain.ProtocolAnthropic:
			provider.Endpoints.Anthropic = endpoint
		case domain.ProtocolResponses:
			provider.Endpoints.Responses = endpoint
		case domain.ProtocolChat:
			provider.Endpoints.Chat = endpoint
		}
	}
	if declared.Balance != nil {
		provider.BalanceProbe = &domain.BalanceProbe{Kind: declared.Balance.Kind, BaseURL: declared.Balance.BaseURL}
	}
	return provider, nil
}

func addFamilies(cfg *domain.Config, curation Curation) error {
	known := map[string]bool{}
	for _, family := range curation.Families {
		known[family.ID] = true
	}
	for _, declared := range curation.Families {
		if declared.Auxiliary != "" && !known[declared.Auxiliary] {
			return fmt.Errorf("family %q names auxiliary %q, which the declaration does not define", declared.ID, declared.Auxiliary)
		}
		family := domain.Family{ID: declared.ID, Label: declared.Label, Auxiliary: declared.Auxiliary}
		if err := cfg.AppendFamily(declared.ID, family); err != nil {
			return err
		}
	}
	return nil
}

// heldModel is one listed ID and the channel it declares within its line.
type heldModel struct {
	id      string
	variant string
}

// addModels emits every listed model of every declared line, provider by
// provider in declaration order and line by line within it, so the file keeps
// one stable order.
func addModels(cfg *domain.Config, curation Curation, holds map[string]map[string]CurationHold, listed map[string]map[string][]string) ([]Finding, []ModelDefinition, error) {
	var findings []Finding
	var models []ModelDefinition
	byProvider := map[string]CurationProvider{}
	for _, declared := range curation.Providers {
		byProvider[declared.ID] = declared
	}
	for _, declared := range curation.Providers {
		listsModel := listed[declared.ID]
		for _, family := range curation.Families {
			hold, on := holds[declared.ID][family.ID]
			if !on {
				continue
			}
			token := match(family, hold)
			ids := modelsOf(listsModel, token, hold)
			if len(ids) == 0 {
				findings = append(findings, Finding{
					Kind:    FindingMissing,
					Message: fmt.Sprintf("%s holds %s, and its catalog lists no model of it", declared.ID, family.ID),
				})
				continue
			}
			declaredProtocols, err := protocols(hold.Protocols)
			if err != nil {
				return nil, nil, fmt.Errorf("family %q: %w", family.ID, err)
			}
			if err := validateCapabilities(hold, declaredProtocols); err != nil {
				return nil, nil, fmt.Errorf("family %q at %s: %w", family.ID, declared.ID, err)
			}
			for _, held := range ids {
				listedNames := listsModel[held.id]
				kept := map[domain.EndpointProtocol][]domain.Capability{}
				for _, candidate := range declaredProtocols {
					if !slices.Contains(listedNames, candidate.Name()) {
						findings = append(findings, Finding{
							Kind:    FindingProtocol,
							Message: fmt.Sprintf("%s/%s: the declaration names %s, and the catalog did not list it there", declared.ID, held.id, candidate.Name()),
						})
						continue
					}
					capabilities, err := capabilitiesFor(hold, candidate)
					if err != nil {
						return nil, nil, fmt.Errorf("family %q at %s: %w", family.ID, declared.ID, err)
					}
					kept[candidate] = capabilities
				}
				if len(kept) == 0 {
					continue
				}
				model := domain.Model{
					Provider:      declared.ID,
					ID:            held.id,
					Family:        family.ID,
					Label:         displayLabel(byProvider[declared.ID], family, hold, held.variant),
					Protocols:     kept,
					ContextWindow: domain.DeclaredContextWindow(family.Window),
				}
				if err := cfg.AppendModel(model); err != nil {
					return nil, nil, err
				}
				models = append(models, definitionOf(model))
			}
		}
	}
	return findings, models, nil
}

// definitionOf returns the projected definition of one emitted model: the
// fields that a qualification records and a digest identifies.
func definitionOf(model domain.Model) ModelDefinition {
	names := make([]string, 0, len(model.Protocols))
	for protocol := range model.Protocols {
		names = append(names, protocol.Name())
	}
	sort.Strings(names)
	return ModelDefinition{
		Provider:  model.Provider,
		ID:        model.ID,
		Family:    model.Family,
		Protocols: names,
		Window:    model.Window(),
	}
}

// displayLabel is the label that the file shows for one model: the provider,
// the line, and the channel name when the model has one.
func displayLabel(provider CurationProvider, family CurationFamily, hold CurationHold, variant string) string {
	providerLabel := provider.Label
	if providerLabel == "" {
		providerLabel = provider.ID
	}
	familyLabel := family.Label
	if familyLabel == "" {
		familyLabel = family.ID
	}
	label := providerLabel + " · " + familyLabel
	if shown := channelName(hold, variant); shown != "" {
		label += " · " + shown
	}
	return label
}

// declaredChannel reports whether the hold admits a channel: the base model
// always, and a variant only when the hold names it. A newly published variant
// therefore waits for a person, who sees it in the observation's change report,
// instead of entering the file unqualified.
func declaredChannel(hold CurationHold, variant string) bool {
	if variant == "" {
		return true
	}
	for name := range hold.Channels {
		if strings.EqualFold(name, variant) {
			return true
		}
	}
	return false
}

// channelName is the name that the file shows for one channel: the hold's own
// name for it, upper case when the hold names none, and nothing for the base
// model.
func channelName(hold CurationHold, variant string) string {
	if variant == "" {
		return ""
	}
	for name, value := range hold.Channels {
		if strings.EqualFold(name, variant) {
			return value
		}
	}
	return strings.ToUpper(variant)
}

// modelsOf returns the listed IDs that carry token, the base model first and
// the channel variants after it in ID order.
func modelsOf(listed map[string][]string, token string, hold CurationHold) []heldModel {
	var models []heldModel
	for id := range listed {
		variant, ok := variantText(id, token)
		if !ok || !declaredChannel(hold, variant) {
			continue
		}
		models = append(models, heldModel{id: id, variant: variant})
	}
	sort.Slice(models, func(left, right int) bool {
		if (models[left].variant == "") != (models[right].variant == "") {
			return models[left].variant == ""
		}
		return models[left].id < models[right].id
	})
	return models
}

// variantText returns what id adds to token at either side, and whether id
// carries token as a delimited part at all.
func variantText(id, token string) (string, bool) {
	if token == "" {
		return "", false
	}
	if strings.EqualFold(id, token) {
		return "", true
	}
	lowered := strings.ToLower(id)
	index := strings.Index(lowered, strings.ToLower(token))
	if index < 0 {
		return "", false
	}
	before, after := id[:index], id[index+len(token):]
	if before != "" && !strings.ContainsRune(separators, rune(before[len(before)-1])) {
		return "", false
	}
	if after != "" && !strings.ContainsRune(separators, rune(after[0])) {
		return "", false
	}
	before = strings.TrimRight(before, separators)
	after = strings.TrimLeft(after, separators)
	if before != "" && after != "" {
		return before + "-" + after, true
	}
	return strings.Trim(before+after, separators), true
}

// addRecommendations resolves each declared choice to the model the derivation
// emitted, and refuses one whose line holds no such model.
func addRecommendations(cfg *domain.Config, curation Curation, holds map[string]map[string]CurationHold) error {
	clients := make([]string, 0, len(curation.Recommendations))
	for client := range curation.Recommendations {
		clients = append(clients, client)
	}
	sort.Strings(clients)
	families := map[string]CurationFamily{}
	for _, family := range curation.Families {
		families[family.ID] = family
	}
	for _, client := range clients {
		if err := curation.undeclaredRecommendationClient(client); err != nil {
			return err
		}
		recommendation := curation.Recommendations[client]
		selections := make([]domain.ClientSelection, 0, len(recommendation.choices()))
		for _, choice := range recommendation.choices() {
			hold, held := holds[choice.Provider][choice.Family]
			if !held {
				return fmt.Errorf("the %q recommendation: the declaration does not hold %q on %q", client, choice.Family, choice.Provider)
			}
			selection, err := selection(*cfg, families[choice.Family], hold, choice)
			if err != nil {
				return fmt.Errorf("the %q recommendation: %w", client, err)
			}
			selections = append(selections, selection)
		}
		cfg.Recommendations[client] = domain.ClientRecommendation{
			Primary:      selections[0],
			Alternatives: selections[1:],
		}
	}
	return nil
}

// selection resolves one declared choice against the models the derivation
// emitted.
func selection(cfg domain.Config, family CurationFamily, hold CurationHold, choice CurationChoice) (domain.ClientSelection, error) {
	token := match(family, hold)
	var matched []domain.ModelRef
	for _, ref := range cfg.ProviderModelRefs(choice.Provider) {
		model := cfg.Models[ref]
		if model.Family != choice.Family {
			continue
		}
		variant, ok := variantText(model.ID, token)
		if ok && strings.EqualFold(channelName(hold, variant), choice.Channel) {
			matched = append(matched, ref)
		}
	}
	if len(matched) == 0 {
		return domain.ClientSelection{}, fmt.Errorf("provider %q holds no model of %q with channel %q", choice.Provider, choice.Family, choice.Channel)
	}
	slices.SortFunc(matched, func(left, right domain.ModelRef) int {
		return strings.Compare(left.String(), right.String())
	})
	var named domain.EndpointProtocol
	if choice.Protocol != "" {
		resolved, err := protocol(choice.Protocol)
		if err != nil {
			return domain.ClientSelection{}, err
		}
		named = resolved
	}
	return domain.ClientSelection{Model: matched[0], Protocol: named}, nil
}

// protocol returns the protocol that name denotes.
func protocol(name string) (domain.EndpointProtocol, error) {
	switch name {
	case domain.ProtocolAnthropic.Name():
		return domain.ProtocolAnthropic, nil
	case domain.ProtocolResponses.Name():
		return domain.ProtocolResponses, nil
	case domain.ProtocolChat.Name():
		return domain.ProtocolChat, nil
	}
	return "", fmt.Errorf("%q is not a protocol", name)
}

// validateCapabilities refuses a capability key that names no declared
// protocol, so a misspelt key cannot silently drop a capability.
func validateCapabilities(hold CurationHold, declared []domain.EndpointProtocol) error {
	for name := range hold.Capabilities {
		named, err := protocol(name)
		if err != nil {
			return err
		}
		if !slices.Contains(declared, named) {
			return fmt.Errorf("capabilities name %q, which the hold does not declare", name)
		}
	}
	return nil
}

// capabilitiesFor returns the capabilities the hold declares on one protocol,
// in declaration order.
func capabilitiesFor(hold CurationHold, onProtocol domain.EndpointProtocol) ([]domain.Capability, error) {
	names := hold.Capabilities[onProtocol.Name()]
	capabilities := make([]domain.Capability, 0, len(names))
	for _, name := range names {
		capability := domain.Capability(name)
		if !capability.Known() {
			return nil, fmt.Errorf("%q is not a capability", name)
		}
		if !onProtocol.Admits(capability) {
			return nil, fmt.Errorf("capability %q is not admitted on %s", name, onProtocol.Name())
		}
		if !slices.Contains(capabilities, capability) {
			capabilities = append(capabilities, capability)
		}
	}
	return capabilities, nil
}

// protocols returns the protocols that names denote, without repeats.
func protocols(names []string) ([]domain.EndpointProtocol, error) {
	resolved := make([]domain.EndpointProtocol, 0, len(names))
	for _, name := range names {
		candidate, err := protocol(name)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(resolved, candidate) {
			resolved = append(resolved, candidate)
		}
	}
	return resolved, nil
}
