package domain

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

// EndpointProtocol is a protocol that a provider's endpoint serves and a
// client speaks. Its value is its name in the configuration, on the command
// line and in output.
type EndpointProtocol string

const (
	// ProtocolAnthropic identifies the native Anthropic Messages-compatible endpoint.
	ProtocolAnthropic EndpointProtocol = "anthropic"
	// ProtocolResponses identifies the OpenAI Responses-compatible endpoint.
	ProtocolResponses EndpointProtocol = "responses"
	// ProtocolChat identifies OpenAI Chat Completions-compatible endpoints.
	ProtocolChat EndpointProtocol = "chat"
)

// knownProtocols are the protocols in display order.
var knownProtocols = []EndpointProtocol{ProtocolAnthropic, ProtocolResponses, ProtocolChat}

// ProtocolNames returns the protocol names in display order.
func ProtocolNames() []string {
	names := make([]string, 0, len(knownProtocols))
	for _, protocol := range knownProtocols {
		names = append(names, string(protocol))
	}
	return names
}

// ProtocolUsage renders the protocol names for help and refusals.
func ProtocolUsage() string { return naturalChoices(ProtocolNames()) }

// ProtocolNamed returns the protocol that name names. Any other spelling
// names none.
func ProtocolNamed(name string) (EndpointProtocol, bool) {
	if protocol := EndpointProtocol(name); slices.Contains(knownProtocols, protocol) {
		return protocol, true
	}
	return "", false
}

// Name returns the protocol's name.
func (protocol EndpointProtocol) Name() string { return string(protocol) }

// ClientSpec is the canonical admission record for an implemented client
// adapter. A provider or model alone never admits a client. Every adapter must
// prove its own configuration, credential, protocol, activation, verification,
// rollback, and uninstall boundaries.
type ClientSpec struct {
	ID                     string
	Label                  string
	EndpointProtocols      []EndpointProtocol
	RestartAfterProjection bool
	// SessionsKeepModel marks a client whose existing sessions keep the route
	// they were created with, so a projection change reaches new sessions only.
	SessionsKeepModel  bool
	QualifiedModes     []string
	QualifiedPlatforms []string
	// ProductName is the full product name where it differs from Label.
	ProductName string
	// TargetFile names the native configuration file that an explicit target
	// names; a client with one is enabled only with at least one target.
	TargetFile string
	// TargetsUsage explains repeated targets in the target option's help.
	TargetsUsage string
	// OptionalTarget names what an explicit target names for a client that
	// reads one but finds it through discovery when none is given, such as
	// Hermes's configuration file.
	OptionalTarget string
	// OperatorCreatesTargets marks a client whose explicit target file and its
	// folder the operator creates, because AIGW does not create the client's
	// home, as for Codex; AIGW creates every other client's target as it
	// writes it.
	OperatorCreatesTargets bool
	// RetryBudgets marks a client that honors per-connection retry budgets.
	RetryBudgets bool
	// ModelDiscoveryOptional marks a client that works without its endpoint's
	// model discovery, so a missing discovery endpoint still counts as reachable.
	ModelDiscoveryOptional bool
	// InAppAcceptance marks a client whose session only acceptance inside its
	// own app proves, so `aigw check` runs no session of it.
	InAppAcceptance bool
	// ContextWindow marks a client that AIGW tells a model's context window.
	// Only such a client's runtime carries one, so a changed window is a
	// change for no other client.
	ContextWindow bool
	// AuxiliaryModel marks a client that AIGW gives an auxiliary model for its
	// auxiliary work. Only such a client's runtime carries one, so a changed
	// auxiliary model is a change for no other client.
	AuxiliaryModel bool
	// Extension is the editor extension that ships the client's program, for
	// a client that can declare an extensions directory; its zero value
	// declares none.
	Extension ClientExtension
}

// ClientExtension is the editor extension that ships a client's program, as
// the client's adapter declares it. Each installed version is a directory of
// an editor's extensions directory named <ID>-<version>, optionally followed
// by -<platform>.
type ClientExtension struct {
	ID string
	// Program is the program's slash-separated path inside one installed
	// version. In it, {os} and {arch} stand for the host's operating system
	// and processor as OS and Arch name them, by Go's names.
	Program  string
	OS, Arch map[string]string
}

func naturalChoices(choices []string) string {
	switch len(choices) {
	case 0:
		return ""
	case 1:
		return choices[0]
	case 2:
		return strings.Join(choices, " or ")
	default:
		return strings.Join(choices[:len(choices)-1], ", ") + ", or " + choices[len(choices)-1]
	}
}

// ReadsTargets reports whether the client's adapter reads the native
// configuration that an explicit target names. Another client ignores
// targets, so a command refuses one for it.
func (s ClientSpec) ReadsTargets() bool { return s.TargetFile != "" || s.OptionalTarget != "" }

// ReadsOneTarget reports whether the client reads one configuration file,
// which discovery finds when no target names it, so a second target would
// name a file that the client never reads.
func (s ClientSpec) ReadsOneTarget() bool { return s.OptionalTarget != "" }

// ResolveEndpoint selects an explicitly requested protocol or the sole available
// supported endpoint. Multiple choices require a Route-level selection.
func (s ClientSpec) ResolveEndpoint(account Provider, requested EndpointProtocol) (string, EndpointProtocol, error) {
	return s.resolveEndpoint(account, nil, requested)
}

// resolveModelEndpoint selects one endpoint admitted by the client, Account,
// and Route interface declaration.
func (s ClientSpec) resolveModelEndpoint(account Provider, route Model, requested EndpointProtocol) (string, EndpointProtocol, error) {
	return s.resolveEndpoint(account, modelAdmittedProtocols(route), requested)
}

func (s ClientSpec) resolveEndpoint(account Provider, admitted []EndpointProtocol, requested EndpointProtocol) (string, EndpointProtocol, error) {
	protocol := requested
	if protocol == "" && len(s.EndpointProtocols) == 1 {
		protocol = s.EndpointProtocols[0]
	}
	if protocol == "" {
		for _, candidate := range s.EndpointProtocols {
			if account.Endpoints.For(candidate) == "" || admitted != nil && !slices.Contains(admitted, candidate) {
				continue
			}
			if protocol != "" {
				return "", "", fmt.Errorf("client %q has multiple compatible endpoints; select a protocol", s.ID)
			}
			protocol = candidate
		}
	}
	if protocol == "" {
		return "", "", fmt.Errorf("provider %q has no compatible endpoint for client %q", account.ID, s.ID)
	}
	if !slices.Contains(s.EndpointProtocols, protocol) {
		return "", "", fmt.Errorf("client %q does not support endpoint protocol %q", s.ID, protocol)
	}
	if admitted != nil && !slices.Contains(admitted, protocol) {
		return "", "", fmt.Errorf("the model does not admit endpoint protocol %q for client %q", protocol, s.ID)
	}
	switch protocol {
	case ProtocolAnthropic, ProtocolResponses, ProtocolChat:
	default:
		return "", "", fmt.Errorf("client %q has unsupported endpoint protocol %q", s.ID, protocol)
	}
	endpoint := account.Endpoints.For(protocol)
	if endpoint == "" {
		return "", "", &RuntimeMissingEndpointError{ProviderID: account.ID, Protocol: protocol}
	}
	return strings.TrimRight(endpoint, "/"), protocol, nil
}

// CompatibleProtocols returns the protocols this client and Account both
// expose, preserving the client's declared preference order.
func (s ClientSpec) CompatibleProtocols(account Provider) []EndpointProtocol {
	return s.compatibleProtocols(account, nil)
}

// CompatibleModelProtocols returns the client protocols admitted by both
// the Account endpoints and the Route's verified interface declaration.
func (s ClientSpec) CompatibleModelProtocols(account Provider, route Model) []EndpointProtocol {
	return s.compatibleProtocols(account, modelAdmittedProtocols(route))
}

// modelAdmittedProtocols returns the protocols that a model declares. A
// model that declares none admits none, never every protocol, because AIGW
// uses a model only on the protocols that it declares.
func modelAdmittedProtocols(model Model) []EndpointProtocol {
	return append([]EndpointProtocol{}, model.AdmittedProtocols()...)
}

func (s ClientSpec) compatibleProtocols(account Provider, admitted []EndpointProtocol) []EndpointProtocol {
	protocols := make([]EndpointProtocol, 0, len(s.EndpointProtocols))
	for _, protocol := range s.EndpointProtocols {
		if account.Endpoints.For(protocol) != "" && (admitted == nil || slices.Contains(admitted, protocol)) {
			protocols = append(protocols, protocol)
		}
	}
	return protocols
}

// protocolWire states what one wire protocol needs: the endpoint it selects
// from Endpoints, the scheme its catalog request carries, and how that request
// authenticates. This table is the one place that adds a protocol; a new
// protocol also adds the Endpoints field its entry selects and its entry in
// knownProtocols.
type protocolWire struct {
	endpoint     func(Endpoints) string
	scheme       string
	authenticate func(*http.Request, string)
}

var protocolWires = map[EndpointProtocol]protocolWire{
	ProtocolAnthropic: {
		endpoint: func(endpoints Endpoints) string { return endpoints.Anthropic },
		scheme:   "x-api-key",
		authenticate: func(request *http.Request, token string) {
			request.Header.Set("X-Api-Key", token)
			request.Header.Set("Anthropic-Version", "2023-06-01")
		},
	},
	ProtocolResponses: {
		endpoint:     func(endpoints Endpoints) string { return endpoints.Responses },
		scheme:       "bearer",
		authenticate: bearerToken,
	},
	ProtocolChat: {
		endpoint:     func(endpoints Endpoints) string { return endpoints.Chat },
		scheme:       "bearer",
		authenticate: bearerToken,
	},
}

// bearerToken gives a catalog request its Token as an Authorization bearer.
func bearerToken(request *http.Request, token string) {
	request.Header.Set("Authorization", "Bearer "+token)
}

// For returns the configured endpoint for one wire protocol.
func (endpoints Endpoints) For(protocol EndpointProtocol) string {
	wire, known := protocolWires[protocol]
	if !known {
		return ""
	}
	return wire.endpoint(endpoints)
}

// ClientSelection names one model and the protocol on which a client uses
// it, without coupling the model to a client brand.
type ClientSelection struct {
	Model    ModelRef
	Protocol EndpointProtocol
}

// ClientRecommendation orders reviewed choices without creating an active
// selection or a global ranking attached to a family or model.
type ClientRecommendation struct {
	Primary      ClientSelection
	Alternatives []ClientSelection
}

// Selections returns the reviewed choices in preference order.
func (recommendation ClientRecommendation) Selections() []ClientSelection {
	selections := make([]ClientSelection, 0, 1+len(recommendation.Alternatives))
	if !recommendation.Primary.Model.IsZero() {
		selections = append(selections, recommendation.Primary)
	}
	return append(selections, recommendation.Alternatives...)
}

// ClientBinding records one client's explicit selection, enabled intent,
// program declaration, owned native targets, retry budgets and forwarding.
// Program, the absolute path of the client's program, and Extensions, the
// absolute path of an editor's extensions directory that holds it, declare
// the program; a binding declares one of them or neither. ForwardingRoot is
// the root of the forwarding service through which the client's Responses
// traffic goes, or empty for its provider's endpoint; each resolution
// composes the destination from the upstream (see forwardingDestination).
type ClientBinding struct {
	RetryPolicy       *RetryPolicy
	ForwardingRoot    string
	Model             ModelRef
	Enabled           bool
	Protocol          EndpointProtocol
	Program           string
	Extensions        string
	Targets           []string
	CredentialCommand string
}

// DeclaresProgram reports whether the binding declares the client's program,
// by path or by extensions directory.
func (binding ClientBinding) DeclaresProgram() bool {
	return binding.Program != "" || binding.Extensions != ""
}

// SetForwardingRoot sends one client's Responses traffic through the
// forwarding service at root, its trailing slashes trimmed, or, for an empty
// root, connects the client to its provider directly. A root that
// ValidateForwardingRoot refuses is refused, and nothing changes; validation
// refuses a selection that the forwarding cannot carry.
func (c *Config) SetForwardingRoot(client, root string) error {
	root = strings.TrimRight(root, "/")
	if root != "" {
		if err := ValidateForwardingRoot(root); err != nil {
			return fmt.Errorf("client %q forwarding: %w", client, err)
		}
	}
	if c.Clients == nil {
		c.Clients = map[string]ClientBinding{}
	}
	binding := c.Clients[client]
	binding.ForwardingRoot = root
	c.Clients[client] = binding
	return nil
}

func (binding ClientBinding) selection() ClientSelection {
	return ClientSelection{Model: binding.Model, Protocol: binding.Protocol}
}

func (binding ClientBinding) withSelection(selection ClientSelection) ClientBinding {
	binding.Model = selection.Model
	binding.Protocol = selection.Protocol
	return binding
}

// CredentialExecutable selects explicit host policy or the native AIGW executable.
// It changes client projection only; the credential command itself stays native.
func (runtime Runtime) CredentialExecutable(native string) string {
	if runtime.CredentialCommand != "" {
		return runtime.CredentialCommand
	}
	return native
}

// UsesAIGWCredentialStore reports whether AIGW reads the provider's Token for
// the client, rather than an explicitly configured credential command. Every
// selection sends its provider's Token; only the reader differs.
func (runtime Runtime) UsesAIGWCredentialStore() bool {
	return runtime.CredentialCommand == ""
}

// SetSelectedModel changes one client's model and endpoint protocol while
// preserving enabled intent and native options. An empty protocol retains
// compatible selection or infers the model's only protocol. Forwarding stays,
// its destination following the new upstream, and validation refuses a
// selection that it cannot carry; retry budgets belong to the provider, so a
// change of provider drops them.
func (c *Config) SetSelectedModel(client string, ref ModelRef, protocol EndpointProtocol) {
	if c.Clients == nil {
		c.Clients = map[string]ClientBinding{}
	}
	binding := c.Clients[client]
	if bound, selected := c.Models[binding.Model]; !selected || bound.Provider != c.Models[ref].Provider {
		binding.RetryPolicy = nil
	}
	if binding.Model.IsZero() {
		binding = binding.withSelection(c.recommendedSelectionFor(client, ref))
	}
	binding.Model = ref
	if protocol != "" {
		binding.Protocol = protocol
	} else if model, exists := c.Models[ref]; exists && !modelAdmitsProtocol(model, binding.Protocol) {
		binding.Protocol = ""
		if protocols := model.AdmittedProtocols(); len(protocols) == 1 {
			binding.Protocol = protocols[0]
		}
	}
	c.Clients[client] = binding
}

// FollowSelectedModel records ref on protocol, a model chosen in the client's
// own file, as SetSelectedModel does, and drops the client's forwarding when
// it cannot carry that selection: the client's choice counts, so following it
// never stops at the forwarding.
func (c *Config) FollowSelectedModel(client string, ref ModelRef, protocol EndpointProtocol) {
	c.SetSelectedModel(client, ref, protocol)
	binding := c.Clients[client]
	if _, cannot := errors.AsType[*ForwardingUpstreamError](c.validateForwarding(client, binding)); cannot {
		binding.ForwardingRoot = ""
		c.Clients[client] = binding
	}
}

// DeclareProgram replaces the client's program declaration with program, a
// program's path, or extensions, an editor's extensions directory: one of
// them, or neither, so that the client adopts the program that discovery
// finds.
func (c *Config) DeclareProgram(client, program, extensions string) {
	if c.Clients == nil {
		c.Clients = map[string]ClientBinding{}
	}
	binding := c.Clients[client]
	binding.Program, binding.Extensions = program, extensions
	c.Clients[client] = binding
}

// SetClientActivation changes one client's enabled intent, its program and
// its configuration files while preserving its selected model and
// client-specific options. A program replaces the extensions directory that
// the client declares; without one, the client keeps that directory.
func (c *Config) SetClientActivation(client string, enabled bool, program string, targets []string) {
	if c.Clients == nil {
		c.Clients = map[string]ClientBinding{}
	}
	binding := c.Clients[client]
	binding.Enabled = enabled
	binding.Program = program
	if program != "" {
		binding.Extensions = ""
	}
	binding.Targets = append([]string(nil), targets...)
	c.Clients[client] = binding
}
