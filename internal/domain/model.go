// Package domain owns AIGW's configuration model: its schema, the clients a
// configuration admits, validation, the endpoint requests that prove a
// provider's Token, the semantics of the token-free team file and the
// redaction rules. It imports only the standard library, names no client and
// performs no I/O.
package domain

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"
)

// Capability identifies one behavior qualified for a model on one protocol.
type Capability string

const (
	// ConfigVersion is the only schema version of aigw.toml and of a team
	// file that this build reads and writes.
	ConfigVersion = 9

	// DefaultContextWindow is the context window, in tokens, of a model that
	// declares none.
	DefaultContextWindow int = 1_000_000
	// MinContextWindow is the lowest context window, in tokens, that a model
	// may declare: Hermes refuses a session below 64,000 tokens.
	MinContextWindow int = 64_000
	// MaxContextWindow is the highest context window, in tokens, that a model
	// may declare: Codex multiplies a window by 95 in 64-bit integers, which
	// 100,000,000 keeps far from an overflow.
	MaxContextWindow int = 100_000_000

	// CapabilityText identifies ordinary text input and output.
	CapabilityText Capability = "text"
	// CapabilityReasoning identifies native reasoning controls and results.
	CapabilityReasoning Capability = "reasoning"
	// CapabilityStreaming identifies incremental response delivery.
	CapabilityStreaming Capability = "streaming"
	// CapabilityTools identifies native tool invocation and results.
	CapabilityTools Capability = "tools"
	// CapabilityStructuredOutput identifies schema-constrained output.
	CapabilityStructuredOutput Capability = "structured_output"
	// CapabilityContinuation identifies response continuation semantics.
	CapabilityContinuation Capability = "continuation"
	// CapabilityCompaction identifies context compaction semantics.
	CapabilityCompaction Capability = "compaction"
	// CapabilityMultimodalInput identifies non-text model input.
	CapabilityMultimodalInput Capability = "multimodal_input"
	// CapabilityToolSearch identifies the Anthropic host tool-search shape:
	// the tool-search beta, deferred tool loading, and tool_reference results.
	CapabilityToolSearch Capability = "tool_search"
)

var identifierPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// Config is the typed source of truth for providers and their models,
// families, recommendations and clients. Its maps find an entry by its
// identity; the display order of providers, families and each provider's
// models is the order of the file that it was read from, followed by the
// entries that were added since (see ordering.go).
type Config struct {
	Version         int
	Providers       map[string]Provider
	Families        map[string]Family
	Models          map[ModelRef]Model
	Recommendations map[string]ClientRecommendation
	Clients         map[string]ClientBinding
	// admission is the client set that this configuration admits. NewConfig
	// and the store that loads a configuration set it.
	admission Admission
	// order is the display order that the file gave.
	order displayOrder
}

// Provider is a service that AIGW holds a Token for: a label, one endpoint per
// protocol and an optional balance probe. It holds no credential.
type Provider struct {
	ID           string
	Label        string
	Endpoints    Endpoints
	BalanceProbe *BalanceProbe
}

// Family is the canonical model that several providers' models are, so that
// they can be compared, independently of a provider, protocol or client.
// Auxiliary is the ID of another declared family whose model does a client's
// auxiliary work, such as background requests and titles, while this family
// is selected; it is empty when the family names none.
type Family struct {
	ID        string
	Label     string
	Auxiliary string
}

// Model is one provider's model, named `provider/model`: ID is the provider's
// own model ID, byte for byte. Family is empty for a model that is its own
// family. Protocols maps each protocol on which AIGW may use the model to the
// capabilities qualified there. ContextWindow is the context window, in
// tokens, that the model declares, or zero for a model that declares none:
// DeclaredContextWindow gives it for a window, and Window the window for it.
type Model struct {
	Provider      string
	ID            string
	Family        string
	Label         string
	Protocols     map[EndpointProtocol][]Capability
	ContextWindow int
	Deprecated    bool
}

// Window returns the context window, in tokens, that AIGW tells a client to
// use for the model: the one that it declares, or DefaultContextWindow.
func (model Model) Window() int {
	if model.ContextWindow != 0 {
		return model.ContextWindow
	}
	return DefaultContextWindow
}

// DeclaredContextWindow returns what a model stores as its ContextWindow for
// a context window of tokens: zero, as a model that declares none, for
// DefaultContextWindow, and tokens for any other window. A model so declares
// a window only when it differs from the default, and a window has one
// spelling: whatever gives a model a window, a file or a command, stores what
// this function returns.
func DeclaredContextWindow(tokens int) int {
	if tokens == DefaultContextWindow {
		return 0
	}
	return tokens
}

// FamilyID returns the model's family: its declared family, or the model ID
// for a model that is its own family.
func (model Model) FamilyID() string {
	if model.Family != "" {
		return model.Family
	}
	return model.ID
}

// VariantOf returns the family that the model serves under another ID of its
// provider, such as a provider's channel of a vendor's model, or "" for a
// model that is its own family or names it.
func (model Model) VariantOf() string {
	if model.Family == "" || strings.EqualFold(model.ID, model.Family) {
		return ""
	}
	return model.Family
}

// Declares reports whether the model qualified capability on protocol.
func (model Model) Declares(protocol EndpointProtocol, capability Capability) bool {
	return slices.Contains(model.Protocols[protocol], capability)
}

// AdmittedProtocols returns the model's protocols in stable order.
func (model Model) AdmittedProtocols() []EndpointProtocol {
	return slices.Sorted(maps.Keys(model.Protocols))
}

// Runtime is the resolved, immutable input used to configure or invoke one
// client's selected model.
type Runtime struct {
	RetryPolicy       *RetryPolicy     `json:"retry_policy,omitempty"`
	Model             ModelRef         `json:"model"`
	ModelLabel        string           `json:"model_label"`
	ProviderID        string           `json:"provider"`
	ProviderLabel     string           `json:"provider_label"`
	Client            string           `json:"client"`
	Endpoint          string           `json:"endpoint"`
	UpstreamEndpoint  string           `json:"upstream_endpoint"`
	Protocol          EndpointProtocol `json:"protocol"`
	UpstreamModel     string           `json:"upstream_model,omitempty"`
	FamilyID          string           `json:"family,omitempty"`
	CredentialCommand string           `json:"-"`
	// FamilyVariants maps the family of each of the selection's FamilyModels
	// that serves its family under another ID to that model's ID: the
	// selected model's own ID for its family, and the first in configuration
	// order for any other. A client that knows a vendor's model IDs learns
	// from it which of them the provider serves, and as what.
	FamilyVariants map[string]string `json:"-"`
	// ContextWindow is the selected model's Window, in tokens, for a client
	// that AIGW tells it (ClientSpec.ContextWindow), and zero for any other.
	ContextWindow int `json:"-"`
	// Listed holds the selection's FamilyModels, the selected model first: the
	// models that a client which lists the provider's other models lists. It is
	// no part of the selected route, so Equal leaves it out.
	Listed []ListedModel `json:"-"`
	// Auxiliary is the model that does the client's auxiliary work for this
	// selection. It is no part of the selected route, so Equal leaves it out.
	Auxiliary AuxiliaryModel `json:"-"`
}

// AuxiliaryModel is a selection's auxiliary model. Family is the auxiliary
// family that the selected family declares, empty when it declares none.
// Model is that family's model among the selection's FamilyModels, and ID and
// Window are its provider's model ID and its window in tokens; Model is zero
// when the provider does not serve the family on the selected protocol.
type AuxiliaryModel struct {
	Family string
	Model  ModelRef
	ID     string
	Window int
}

// Present reports whether the selection has an auxiliary model.
func (auxiliary AuxiliaryModel) Present() bool { return !auxiliary.Model.IsZero() }

// ListedModel is one model that a client lists for the selection's provider
// and protocol: its ID, its family, its name without the provider's, and its
// Window for a client that AIGW tells it, zero for any other.
type ListedModel struct {
	ID     string
	Family string
	Name   string
	Window int
}

// ModelName is the model's label without the provider's name and its
// separator in front, compared without regard to case: the name that a
// client that already shows the provider gives the model. A label that does
// not begin with the provider's name is the name as it is.
func (runtime Runtime) ModelName() string {
	return withoutProvider(runtime.ModelLabel, Provider{ID: runtime.ProviderID, Label: runtime.ProviderLabel})
}

// withoutProvider is label without provider's name, its label or else its ID,
// and the separator in front, compared without regard to case.
func withoutProvider(label string, provider Provider) string {
	name := provider.Label
	if name == "" {
		name = provider.ID
	}
	prefix := name + " · "
	if len(label) > len(prefix) && strings.EqualFold(label[:len(prefix)], prefix) {
		return label[len(prefix):]
	}
	return label
}

// CredentialProjectionFingerprint hashes the client, provider and upstream
// endpoint. It detects a stale credential command in a client's files; it is
// not a secret or caller authorization.
func (runtime Runtime) CredentialProjectionFingerprint(client string) string {
	endpoint := runtime.UpstreamEndpoint
	if endpoint == "" {
		endpoint = runtime.Endpoint
	}
	return upstreamIdentity(client, runtime.ProviderID, endpoint)
}

func upstreamIdentity(client, providerID, endpoint string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(client+"\x00"+providerID+"\x00"+endpoint)))
}

// SameUpstream compares the provider, endpoint and protocol identity
// independently of model choice, serialized defaults and a client's
// forwarding destination.
func (runtime Runtime) SameUpstream(other Runtime) bool {
	return runtime.Client == other.Client && runtime.Protocol == other.Protocol &&
		runtime.CredentialProjectionFingerprint(runtime.Client) == other.CredentialProjectionFingerprint(other.Client)
}

// Equal reports whether two runtimes resolve the same selected route: every
// field but Listed. The models that a client lists beside the selection change
// with the provider's other models, which leave the route as it is; an adapter
// that lists them compares its own listing.
func (runtime Runtime) Equal(other Runtime) bool {
	runtime.Listed, other.Listed = nil, nil
	return reflect.DeepEqual(runtime, other)
}

// BalanceProbe declares an optional provider-owned diagnostic API independently from inference traffic.
type BalanceProbe struct {
	Kind    string
	BaseURL string
}

// Endpoints declares a provider's endpoint for each protocol it serves.
type Endpoints struct {
	Anthropic string
	Responses string
	Chat      string
}

// NewConfig returns an empty configuration that admits the given clients, with
// all collection invariants initialized.
func NewConfig(admission Admission) Config {
	return Config{
		Version:         ConfigVersion,
		Providers:       map[string]Provider{},
		Families:        map[string]Family{},
		Models:          map[ModelRef]Model{},
		Recommendations: map[string]ClientRecommendation{},
		Clients:         map[string]ClientBinding{},
		admission:       admission,
	}
}

// Admission returns the client set that this configuration admits.
func (c *Config) Admission() Admission { return c.admission }

// SetAdmission makes admission the client set that this configuration admits.
// A store calls it on a configuration that it decodes, because a decoder cannot
// carry the admission into the value it fills.
func (c *Config) SetAdmission(admission Admission) { c.admission = admission }

// Clone returns an independent configuration value. Config is the semantic
// owner of this copy operation so mutation workflows do not reproduce its
// nested map and slice shape.
func (c *Config) Clone() Config {
	out := NewConfig(c.admission)
	out.Version = c.Version
	for name, provider := range c.Providers {
		if provider.BalanceProbe != nil {
			probe := *provider.BalanceProbe
			provider.BalanceProbe = &probe
		}
		out.Providers[name] = provider
	}
	maps.Copy(out.Families, c.Families)
	for ref, model := range c.Models {
		model.Protocols = cloneProtocols(model.Protocols)
		out.Models[ref] = model
	}
	for client, recommendation := range c.Recommendations {
		recommendation.Alternatives = slices.Clone(recommendation.Alternatives)
		out.Recommendations[client] = recommendation
	}
	for name, binding := range c.Clients {
		binding.Targets = append([]string(nil), binding.Targets...)
		binding.RetryPolicy = binding.RetryPolicy.Clone()
		out.Clients[name] = binding
	}
	out.order = c.order.clone()
	return out
}

func cloneProtocols(protocols map[EndpointProtocol][]Capability) map[EndpointProtocol][]Capability {
	if protocols == nil {
		return nil
	}
	cloned := make(map[EndpointProtocol][]Capability, len(protocols))
	for protocol, capabilities := range protocols {
		cloned[protocol] = slices.Clone(capabilities)
	}
	return cloned
}

// ProtocolClientIDs returns the clients that speak a protocol of the model
// that its provider serves. Protocol overlap permits selection; it does not
// qualify native client behavior.
func (c *Config) ProtocolClientIDs(ref ModelRef) ([]string, error) {
	model, ok := c.Models[ref]
	if !ok {
		return nil, fmt.Errorf("unknown model %s", ref)
	}
	provider, ok := c.Providers[model.Provider]
	if !ok {
		return nil, &RuntimeModelUnknownProviderError{Model: ref, ProviderID: model.Provider}
	}
	provider.ID = model.Provider
	specs := c.admission.Specs()
	compatible := make([]string, 0, len(specs))
	for _, spec := range specs {
		if len(spec.CompatibleModelProtocols(provider, model)) > 0 {
			compatible = append(compatible, spec.ID)
		}
	}
	return compatible, nil
}

// SelectedModel returns the model that one client selects, or the zero
// reference when it selects none.
func (c *Config) SelectedModel(client string) ModelRef { return c.Clients[client].Model }

// ModelLabel returns a model's explicit label, or derives one from its
// provider's and family's labels.
func (c *Config) ModelLabel(ref ModelRef) string {
	model, ok := c.Models[ref]
	if !ok {
		return ref.String()
	}
	return modelLabel(model, c.Providers[model.Provider], c.Families[model.Family])
}

// RecommendedModel returns the team recommendation for one client.
func (c *Config) RecommendedModel(client string) ModelRef {
	return c.Recommendations[client].Primary.Model
}

// SelectedClientsForModel returns the clients that select one model, in
// admission order.
func (c *Config) SelectedClientsForModel(ref ModelRef) []string {
	clients := make([]string, 0, len(c.Clients))
	for _, client := range c.admission.IDs() {
		if selected := c.Clients[client].Model; !selected.IsZero() && selected == ref {
			clients = append(clients, client)
		}
	}
	return clients
}

// EnabledClientIDs returns the stable client scope explicitly enabled by this configuration.
func (c *Config) EnabledClientIDs() []string {
	clients := make([]string, 0, len(c.Clients))
	for _, client := range c.admission.IDs() {
		if c.Clients[client].Enabled {
			clients = append(clients, client)
		}
	}
	return clients
}

// SelectedProviderIDs returns the providers that the clients' resolvable
// selections use, in sorted order. Providers that no selection uses are
// available for later use, not current runtime dependencies.
func (c *Config) SelectedProviderIDs() []string {
	selected := map[string]bool{}
	for _, client := range c.admission.IDs() {
		runtime, err := c.ResolveRuntime(client, ModelRef{})
		if err == nil && runtime.ProviderID != "" {
			selected[runtime.ProviderID] = true
		}
	}
	return slices.Sorted(maps.Keys(selected))
}

// RequiredProviderTokenIDs returns the providers whose Tokens AIGW reads for
// the enabled clients, in sorted order. A client whose Token an external
// reader supplies needs none from AIGW.
func (c *Config) RequiredProviderTokenIDs() []string {
	required := map[string]bool{}
	for _, client := range c.EnabledClientIDs() {
		runtime, err := c.ResolveRuntime(client, ModelRef{})
		if err == nil && runtime.ProviderID != "" && runtime.UsesAIGWCredentialStore() {
			required[runtime.ProviderID] = true
		}
	}
	return slices.Sorted(maps.Keys(required))
}

// SelectModelsForConnectedProviders keeps every model while filling the
// selections of clients without one from the recommendations whose provider
// is connected. The first such recommendation wins, and an existing
// selection is never replaced.
func (c *Config) SelectModelsForConnectedProviders(providerIDs []string, clients ...string) (Config, error) {
	selected := c.Clone()
	connected := make(map[string]bool, len(providerIDs))
	for _, providerID := range providerIDs {
		if _, ok := selected.Providers[providerID]; !ok {
			return Config{}, fmt.Errorf("unknown provider %q", providerID)
		}
		connected[providerID] = true
	}
	if len(clients) == 0 {
		clients = slices.Sorted(maps.Keys(c.Recommendations))
	}
	for _, client := range clients {
		binding := selected.clientBinding(client)
		if !binding.Model.IsZero() {
			continue
		}
		selection := selected.modelForConnectedProvider(client, connected)
		if selection.Model.IsZero() {
			continue
		}
		binding = binding.withSelection(selection)
		binding.Enabled = true
		selected.Clients[client] = binding
	}
	return selected, nil
}

func (c *Config) modelForConnectedProvider(client string, connected map[string]bool) ClientSelection {
	for _, selection := range c.Recommendations[client].Selections() {
		if runtime, err := c.resolveSelection(client, selection); err == nil && connected[runtime.ProviderID] {
			return selection
		}
	}
	return ClientSelection{}
}

// recommendedSelectionFor applies the client's recommended protocol to ref
// when it is the recommended model, or when the recommended model shares its
// provider and ref declares the recommended protocol. Another provider's
// model takes no recommended protocol.
func (c *Config) recommendedSelectionFor(client string, ref ModelRef) ClientSelection {
	recommended := c.Recommendations[client].Primary
	if recommended.Model == ref {
		return recommended
	}
	model, exists := c.Models[ref]
	recommendedModel, recommendedExists := c.Models[recommended.Model]
	if !exists || !recommendedExists || recommendedModel.Provider != model.Provider || !modelAdmitsProtocol(model, recommended.Protocol) {
		return ClientSelection{Model: ref}
	}
	recommended.Model = ref
	return recommended
}

// ResolveRuntime resolves one client's selection, or explicit, a model that
// it tries without selecting it, to its provider and endpoint.
func (c *Config) ResolveRuntime(client string, explicit ModelRef) (Runtime, error) {
	binding := c.clientBinding(client)
	selection := binding.selection()
	if explicit.IsZero() && selection.Model.IsZero() {
		return Runtime{}, &RuntimeBindingUnselectedError{Client: client}
	}
	if explicit.IsZero() || explicit == selection.Model {
		return c.resolveSelection(client, selection)
	}
	selection = ClientSelection{Model: explicit}
	model, ok := c.Models[explicit]
	if !ok {
		return Runtime{}, fmt.Errorf("unknown model %s", explicit)
	}
	if !binding.Model.IsZero() {
		bound := c.Models[binding.Model]
		if bound.Provider == model.Provider && modelAdmitsProtocol(model, binding.Protocol) {
			selection.Protocol = binding.Protocol
		}
	} else {
		selection = c.recommendedSelectionFor(client, explicit)
	}
	return c.resolveSelection(client, selection)
}

// ResolveModelProtocol resolves one model through an exact client protocol
// while retaining that client's credential policy.
func (c *Config) ResolveModelProtocol(client string, ref ModelRef, protocol EndpointProtocol) (Runtime, error) {
	return c.resolveSelection(client, ClientSelection{Model: ref, Protocol: protocol})
}

// ResolveSelection resolves one recommendation choice of client, as
// validation does, to the protocol that it reaches.
func (c *Config) ResolveSelection(client string, selection ClientSelection) (EndpointProtocol, error) {
	runtime, err := c.resolveSelection(client, selection)
	return runtime.Protocol, err
}

func modelAdmitsProtocol(model Model, protocol EndpointProtocol) bool {
	_, admitted := model.Protocols[protocol]
	return admitted
}

func (c *Config) clientBinding(client string) ClientBinding {
	return c.Clients[client]
}

func (c *Config) resolveSelection(client string, selection ClientSelection) (Runtime, error) {
	ref := selection.Model
	model, ok := c.Models[ref]
	if !ok {
		return Runtime{}, fmt.Errorf("unknown model %s", ref)
	}
	provider, ok := c.Providers[model.Provider]
	if !ok {
		return Runtime{}, &RuntimeModelUnknownProviderError{Model: ref, ProviderID: model.Provider}
	}
	provider.ID = model.Provider
	spec, admitted := c.admission.Spec(client)
	if !admitted {
		return Runtime{}, fmt.Errorf("unknown client %q", client)
	}
	endpoint, protocol, err := spec.resolveModelEndpoint(provider, model, selection.Protocol)
	if err != nil {
		return Runtime{}, err
	}
	destination, err := c.forwardingFor(client, provider.ID, endpoint, protocol)
	if err != nil {
		return Runtime{}, err
	}
	upstream := endpoint
	if destination != "" {
		endpoint = destination
	}
	window := 0
	if spec.ContextWindow {
		window = model.Window()
	}
	return Runtime{
		RetryPolicy:       c.retryPolicyFor(client, selection, upstream, protocol),
		Model:             ref,
		ModelLabel:        modelLabel(model, provider, c.Families[model.Family]),
		ProviderID:        provider.ID,
		ProviderLabel:     provider.Label,
		Client:            client,
		Endpoint:          endpoint,
		UpstreamEndpoint:  upstream,
		Protocol:          protocol,
		UpstreamModel:     model.ID,
		FamilyID:          model.FamilyID(),
		CredentialCommand: c.Clients[client].CredentialCommand,
		FamilyVariants:    c.familyVariants(ref, protocol),
		ContextWindow:     window,
		Listed:            c.listedModels(ref, protocol, provider, spec.ContextWindow),
		Auxiliary:         c.auxiliaryModel(ref, protocol),
	}, nil
}

// auxiliaryModel is the model of selected's auxiliary family among its
// FamilyModels on protocol, which is the family's first model there in
// configuration order. Without a declared auxiliary family, or without a
// model of it there, Model stays zero.
func (c *Config) auxiliaryModel(selected ModelRef, protocol EndpointProtocol) AuxiliaryModel {
	auxiliary := AuxiliaryModel{Family: c.Families[c.Models[selected].FamilyID()].Auxiliary}
	if auxiliary.Family == "" {
		return auxiliary
	}
	for _, ref := range c.FamilyModels(selected, protocol) {
		if model := c.Models[ref]; model.FamilyID() == auxiliary.Family {
			auxiliary.Model, auxiliary.ID, auxiliary.Window = ref, model.ID, model.Window()
			break
		}
	}
	return auxiliary
}

// listedModels describes selected's FamilyModels on protocol, in their order,
// with each model's Window where windows is set.
func (c *Config) listedModels(selected ModelRef, protocol EndpointProtocol, provider Provider, windows bool) []ListedModel {
	refs := c.FamilyModels(selected, protocol)
	listed := make([]ListedModel, 0, len(refs))
	for _, ref := range refs {
		model := c.Models[ref]
		entry := ListedModel{ID: model.ID, Family: model.FamilyID(), Name: withoutProvider(modelLabel(model, provider, c.Families[model.Family]), provider)}
		if windows {
			entry.Window = model.Window()
		}
		listed = append(listed, entry)
	}
	return listed
}

// FamilyModels lists the models that a client shows for the provider of
// selected on protocol: selected first, then, in configuration order, the
// first model of each other family that the provider serves on that
// protocol. A model that is its own family counts as one family. Every
// client that offers the provider's other models offers these.
func (c *Config) FamilyModels(selected ModelRef, protocol EndpointProtocol) []ModelRef {
	chosen := c.Models[selected]
	if protocol == "" || c.Providers[chosen.Provider].Endpoints.For(protocol) == "" {
		return []ModelRef{selected}
	}
	refs := []ModelRef{selected}
	taken := map[string]bool{chosen.FamilyID(): true}
	for _, ref := range c.ProviderModelRefs(chosen.Provider) {
		model := c.Models[ref]
		if ref == selected || taken[model.FamilyID()] || !modelAdmitsProtocol(model, protocol) {
			continue
		}
		taken[model.FamilyID()] = true
		refs = append(refs, ref)
	}
	return refs
}

// familyVariants maps the family that each of selected's FamilyModels serves
// under another ID to that model's ID. It is nil when none is a variant.
func (c *Config) familyVariants(selected ModelRef, protocol EndpointProtocol) map[string]string {
	var mapped map[string]string
	for _, ref := range c.FamilyModels(selected, protocol) {
		model := c.Models[ref]
		if family := model.VariantOf(); family != "" {
			if mapped == nil {
				mapped = map[string]string{}
			}
			mapped[family] = model.ID
		}
	}
	return mapped
}

// modelLabel is the model's explicit label, or `Provider · Family`, or
// `Provider · model-id` for a model that is its own family. A variant, a
// model whose ID begins or ends with its family's ID and has more, adds the
// rest of its ID as written, so it is not named like its family's own model.
func modelLabel(model Model, provider Provider, family Family) string {
	if model.Label != "" {
		return model.Label
	}
	providerLabel := provider.Label
	if providerLabel == "" {
		providerLabel = model.Provider
	}
	familyLabel := family.Label
	if model.Family == "" || familyLabel == "" {
		familyLabel = model.FamilyID()
	}
	label := providerLabel + " · " + familyLabel
	if rest := variantPart(model.ID, model.FamilyID()); rest != "" {
		label += " · " + rest
	}
	return label
}

// variantPart is what a model ID adds to its family's ID at either end,
// without the separators between them, or "" when the ID is the family's or
// neither begins nor ends with it. The comparison ignores case; the part
// keeps the ID's own spelling.
func variantPart(id, family string) string {
	if family == "" || len(id) <= len(family) {
		return ""
	}
	const separators = "-_.:/ "
	switch {
	case strings.EqualFold(id[:len(family)], family):
		return strings.Trim(id[len(family):], separators)
	case strings.EqualFold(id[len(id)-len(family):], family):
		return strings.Trim(id[:len(id)-len(family)], separators)
	}
	return ""
}
