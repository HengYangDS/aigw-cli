package app

import (
	"aigw-cli/internal/adapter"
	clientactivation "aigw-cli/internal/app/activation"
	"aigw-cli/internal/app/diagnostics"
	domainreadiness "aigw-cli/internal/app/readiness"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform"
	"aigw-cli/internal/secret"
	"context"
	"errors"
	"net/url"
	"strings"
)

// ClientStatus is one client's readiness as status and check report it.
type ClientStatus struct {
	domainreadiness.Client
	// Auxiliary is the client's auxiliary model, which each document reports
	// in its own fields.
	Auxiliary          AuxiliaryReport       `json:"-"`
	EndpointConfigured bool                  `json:"endpoint_configured"`
	Transport          EndpointTransportKind `json:"transport,omitempty"`
	ProjectionReady    bool                  `json:"client_files_ready"`
	QualifiedModes     []string              `json:"qualified_modes,omitempty"`
	QualifiedPlatforms []string              `json:"qualified_platforms,omitempty"`
	CheckPassed        *bool                 `json:"check_passed,omitempty"`
	DiagnosticKind     string                `json:"diagnostic_kind,omitempty"`
	DiagnosticScope    diagnostics.Scope     `json:"diagnostic_scope,omitempty"`
	Attempts           int                   `json:"attempts,omitempty"`
	Retryable          bool                  `json:"retryable,omitempty"`
}

// EndpointTransportKind names how a client reaches its endpoint.
type EndpointTransportKind string

// EndpointTransportExternalLoopback marks an endpoint on the loopback
// interface, whose runtime AIGW does not manage.
const EndpointTransportExternalLoopback EndpointTransportKind = "external_loopback"

// InspectStatusClients observes every admitted client without authenticating
// an endpoint or reading Token values. Whether an enabled client's files wait,
// and for what, is clientactivation.AwaitedFiles's to decide from the client's
// inspection, and activation then follows what it decided for every client
// observed (see Activation.ObserveFiles), so that its state and step agree
// with the clients'.
func InspectStatusClients(runtime Dependencies, cfg domain.Config, activation *clientactivation.Activation, selected string) map[string]ClientStatus {
	if activation == nil {
		assessed := clientactivation.AssessActivation(cfg, runtime.Secrets)
		activation = &assessed
	}
	clientIDs := runtime.Synchronizer().ClientIDs()
	clients := make(map[string]ClientStatus, len(clientIDs))
	observed := map[string]clientactivation.Awaited{}
	for _, clientID := range clientIDs {
		if selected != "" && clientID != selected {
			continue
		}
		spec, _ := runtime.Clients.Admission().Spec(clientID)
		clientRuntime, resolveErr := cfg.ResolveRuntime(clientID, domain.ModelRef{})
		if resolveErr != nil {
			client := unresolvedClientStatus(&cfg, clientID, resolveErr)
			client.QualifiedModes = spec.QualifiedModes
			client.QualifiedPlatforms = spec.QualifiedPlatforms
			clients[clientID] = client
			continue
		}
		adapterStatus := runtime.InspectClient(context.Background(), cfg, clientID, clientRuntime)
		facts, awaited := projectionFacts(runtime, cfg, clientID, adapterStatus)
		observed[clientID] = awaited
		facts.Model, facts.Provider = clientRuntime.Model, clientRuntime.ProviderID
		facts.CredentialRequired = clientRuntime.UsesAIGWCredentialStore()
		applyCredentialFacts(&facts, activation, runtime.Secrets, clientID, clientRuntime.ProviderID, runtime.Host.Home)
		state := domainreadiness.ClassifyClient(facts)
		if adapterStatus.NativeModelOverride && state.State == domainreadiness.Configured {
			state.NativeModelOverride, state.NativeModel = true, adapterStatus.NativeModel
			state.Detail = runtime.Clients.Admission().ProductName(clientID) + " " + adapterStatus.NativeModelNote("uses a native") + "; its AIGW endpoint and credential helper remain configured"
			state.NextAction = "aigw check " + clientID + " --depth client"
		}
		client := ClientStatus{
			Client:             state,
			EndpointConfigured: strings.TrimSpace(clientRuntime.Endpoint) != "",
			Transport:          EndpointTransport(clientRuntime.Endpoint),
			ProjectionReady:    adapterStatus.Ready,
			QualifiedModes:     spec.QualifiedModes,
			QualifiedPlatforms: spec.QualifiedPlatforms,
			Auxiliary:          ReportInspectedAuxiliary(runtime.Clients.Admission(), clientID, clientRuntime, adapterStatus),
		}
		if adapterStatus.Ready && awaited.Step == "" && !clientRuntime.UsesAIGWCredentialStore() {
			client.State = domainreadiness.Configured
			client.Detail = "Client files ready; the external credential helper is not verified"
			client.NextAction = "aigw check " + clientID + " --depth client"
		}
		clients[clientID] = client
	}
	if selected == "" {
		activation.ObserveFiles(observed)
	}
	return clients
}

// projectionFacts are the readiness facts of an admitted client's files from
// its inspection, and what the client waits for, as
// clientactivation.AwaitedFiles decides it. Discovery is asked only whether
// the program of a client that declares none is installed, so a status of one
// client looks for no other client; a host without discovery finds none.
func projectionFacts(runtime Dependencies, cfg domain.Config, clientID string, inspected adapter.Status) (domainreadiness.ClientFacts, clientactivation.Awaited) {
	found := func() bool {
		discovered, _ := runtime.Discover(clientID)
		return discovered.Executable(clientID) != ""
	}
	awaited := clientactivation.AwaitedFiles(cfg, clientID, inspected, found)
	return domainreadiness.ClientFacts{
		ProjectionEnabled:  cfg.Clients[clientID].Enabled,
		ProjectionDeferred: awaited.Unwritten,
		ClientInstalled:    awaited.Unwritten && awaited.Found,
		ProjectionReady:    inspected.Ready,
		ProjectionIssue:    inspected.Issue,
		ProjectionAction:   inspected.RepairAction,
		ProgramIssue:       awaited.Problem,
		ProgramAction:      awaited.Step,
	}, awaited
}

func applyCredentialFacts(facts *domainreadiness.ClientFacts, activation *clientactivation.Activation, store secret.Store, clientID, accountID, home string) {
	if !facts.CredentialRequired {
		return
	}
	// A disabled binding is not activated. While other clients are enabled,
	// the activation's credential observation covers only those, so a
	// disabled client sharing a provider must not inherit their failure.
	if !facts.ProjectionEnabled && activation.EnabledClients > 0 {
		facts.CredentialRequired = false
		return
	}
	available, observationErr, observed := activation.CredentialAvailability(accountID)
	if !observed {
		if !facts.ProjectionEnabled {
			// Activation owns which Accounts a read-only command reads, so a
			// disabled binding outside its scope is classified without them.
			facts.CredentialRequired = false
			return
		}
		// The same observation as the activation's, so that a slot that
		// holds nothing, or a Keychain item that macOS refuses AIGW, is no
		// available Token here either, and the refusal is the error.
		observation := secret.ObserveToken(store, accountID)
		available, observationErr = observation.Usable(), observation.Unobserved
		if observation.Refusal != nil {
			observationErr = observation.Refusal
		}
	}
	facts.CredentialAvailable = available
	if observationErr != nil {
		facts.CredentialObservationIssue = "Credential metadata is unavailable"
		if secret.NamesItsFix(observationErr) {
			cause, fix := secret.ObservationFailure(observationErr, platform.PathContext{Home: home, Check: true})
			facts.CredentialObservationIssue, facts.CredentialObservationAction = cause, fix
		}
		// A Keychain item that macOS refuses AIGW names itself and its fix.
		if refusal, refused := errors.AsType[*secret.KeychainItemRefusedError](observationErr); refused {
			facts.CredentialObservationIssue, facts.CredentialObservationAction = refusal.Title(), refusal.Fix()
		}
		return
	}
	if available {
		return
	}
	facts.CredentialAction = activation.ClientCredentialPrerequisites[clientID]
	if facts.CredentialAction == "" {
		facts.CredentialAction, _ = secret.TokenRecovery(store, accountID)
	}
}

func unresolvedClientStatus(cfg *domain.Config, clientID string, resolveErr error) ClientStatus {
	facts := domainreadiness.ClientFacts{}
	if selected := cfg.SelectedModel(clientID); !selected.IsZero() {
		facts.Model = selected
		facts.BindingIssue = resolveErr.Error()
		facts.BindingAction = "aigw use " + clientID + " <provider/model>"
	} else if suggested := cfg.RecommendedModel(clientID); !suggested.IsZero() {
		facts.SuggestedModel = suggested
		facts.BindingAction = platform.AIGWCommand("use", clientID, suggested.String())
		if facts.BindingAction == "" {
			facts.BindingAction = "aigw use " + clientID + " <provider/model>"
		}
	} else if len(cfg.Models) == 0 && len(cfg.Providers) > 0 {
		// Providers left without models leave every client with nothing
		// selected and nothing recommended: the user chooses a model, which
		// the placeholder leaves to them. With models, an unselected client
		// names no step of its own, so the status's step stays the one that
		// the selected clients need; without providers, setup comes first.
		facts.BindingAction = "aigw use " + clientID + " <provider/model>"
	}
	return ClientStatus{Client: domainreadiness.ClassifyClient(facts), Auxiliary: ReportAuxiliary(cfg.Admission(), clientID, domain.Runtime{}, adapter.AuxiliaryStatus{})}
}

// EndpointTransport classifies how a client reaches endpoint.
func EndpointTransport(endpoint string) EndpointTransportKind {
	parsed, err := url.Parse(endpoint)
	if err == nil && domain.IsLoopbackHost(parsed.Hostname()) {
		return EndpointTransportExternalLoopback
	}
	return ""
}
