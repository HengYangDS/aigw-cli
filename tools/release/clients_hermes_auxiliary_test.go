//go:build client_acceptance

package main

import (
	"context"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"aigw-cli/internal/adapter/hermes"
	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/clients"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform/process"
	"aigw-cli/internal/secret"
	"aigw-cli/internal/store"

	"go.yaml.in/yaml/v4"
)

// hermesAuxiliaryRouting is the line in which `hermes doctor` names each
// routed auxiliary task as task→provider@host, after resolving it through the
// entry point that the tasks use (hermes_cli/doctor_config.py:327-354,
// v0.23.5). A named entry resolves as provider `custom`.
const hermesAuxiliaryRouting = "auxiliary task routing resolves: "

// requireHermesAuxiliaryRouting runs the installed Hermes's own diagnosis in
// the journey's Hermes home and requires each slot that AIGW wrote to resolve
// at its entry's host, with a credential, and none to fail; it logs the Hermes
// version that it measured. The diagnosis exits non-zero for an issue
// elsewhere in the home, so only its auxiliary lines decide.
func (j *journeyFixture) requireHermesAuxiliaryRouting() {
	j.testing.Helper()
	cfg, err := store.NewStore(j.config, clients.Admission()).Load()
	if err != nil {
		j.testing.Fatal(err)
	}
	selected, err := cfg.ResolveRuntime(hermes.ID, domain.ModelRef{})
	if err != nil {
		j.testing.Fatal(err)
	}
	if !selected.Auxiliary.Present() {
		j.testing.Fatalf("the journey's Hermes selection %s has no auxiliary model; the team file names an auxiliary family for it", selected.Model)
	}
	var file struct {
		Providers map[string]struct {
			BaseURL string `yaml:"base_url"`
		} `yaml:"providers"`
	}
	if err := yaml.Unmarshal(readFile(j.testing, j.clientProjectionPaths(hermes.ID)[0]), &file); err != nil {
		j.testing.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(j.testing.Context(), 2*clientverification.ProtocolTimeout)
	defer cancel()
	version, _, _ := strings.Cut(strings.TrimSpace(string(j.runHermes("--version"))), "\n")
	executable, arguments := j.hermes.Command("doctor")
	stdout, _, err := (process.Runner{}).RunCaptureStreams(ctx, process.Plan{Executable: executable, Args: arguments, Env: j.environment})
	if ctx.Err() != nil {
		j.testing.Fatalf("hermes doctor did not finish: %v", err)
	}
	report := string(stdout)
	var routed string
	for line := range strings.Lines(report) {
		if _, after, found := strings.Cut(line, hermesAuxiliaryRouting); found {
			routed = strings.TrimSpace(after)
		}
		if strings.Contains(line, "auxiliary.") && (strings.Contains(line, "does not resolve") || strings.Contains(line, "without credentials")) {
			j.testing.Fatalf("%s does not resolve an auxiliary slot: %s", version, strings.TrimSpace(line))
		}
	}
	j.testing.Logf("%s routes its auxiliary tasks as %q", version, routed)
	routes := strings.Split(routed, ", ")
	checked := 0
	for task, slot := range j.hermesAuxiliarySlots() {
		if !strings.HasPrefix(slot.Provider, "aigw-") {
			continue
		}
		checked++
		endpoint, err := url.Parse(file.Providers[slot.Provider].BaseURL)
		if err != nil || endpoint.Hostname() == "" {
			j.testing.Fatalf("Hermes's entry %s has no base URL: %v", slot.Provider, err)
		}
		if want := task + "→custom@" + endpoint.Hostname(); !slices.Contains(routes, want) {
			j.testing.Fatalf("%s routes its auxiliary tasks as %q, want %s", version, routed, want)
		}
	}
	if checked == 0 {
		j.testing.Fatalf("AIGW wrote no auxiliary slot of Hermes for %s", selected.Auxiliary.ID)
	}
}

// provedSlots is the verification scope that the check prints for Hermes,
// with the auxiliary slots that it proved.
var provedSlots = regexp.MustCompile(`Native text response and answers on (auxiliary\.[a-z_]+(?:, auxiliary\.[a-z_]+)*);`)

// runHermesAuxiliaryModel runs the client-depth check of the installed Hermes
// with the team file's recommendation, whose family names an auxiliary
// family. AIGW writes the auxiliary model into Hermes's slots, and the check
// makes one request through Hermes's own auxiliary client for each slot that
// it writes; the fixture answers the auxiliary model's requests with the
// marker and records them. A Hermes release that changes its auxiliary client
// fails here before it reaches an operator.
func (p nativeClientJourneyPlan) runHermesAuxiliaryModel(t *testing.T) {
	t.Helper()
	executable, err := requiredClientInput("AIGW_ACCEPTANCE_HERMES", false)
	if err != nil {
		t.Fatal(err)
	}
	selection := p.manifest.Recommendations[hermes.ID].Primary
	route := p.manifest.Models[selection.Model]
	protocol := selection.Protocol
	if protocol == "" {
		spec, _ := clients.Admission().Spec(hermes.ID)
		protocol = spec.EndpointProtocols[0]
	}
	auxiliary := p.auxiliaryModelID(t, hermes.ID, selection.Model, protocol)
	if auxiliary == "" {
		t.Fatalf("the team file gives Hermes's recommendation %s no auxiliary model", selection.Model)
	}
	const token = "native-hermes-auxiliary-token"
	var completions atomic.Int64
	models := newClientModels(protocol, clientResponseHandler(protocol, map[string]*atomic.Int64{route.ID: &completions}, token, ""), auxiliary, token)
	server := httptest.NewServer(models)
	t.Cleanup(server.Close)
	journey := newNativeJourney(t, p.candidate, server.URL+"/v1", false)
	if err := journey.prepareNativeClient(hermes.ID, executable, p.team); err != nil {
		t.Fatal(err)
	}
	journey.setEnvironment(secret.EnvironmentKey(route.Provider), token)
	journey.run("setup", "--from", journey.manifest)
	journey.enableNativeClient(hermes.ID, executable)
	// The check runs the version probe, the chat and one probe per slot that
	// AIGW writes, each within ProtocolTimeout, so its own bound is their sum
	// rather than the one timeout that bounds every other journey command.
	ctx, cancel := context.WithTimeout(t.Context(), 5*clientverification.ProtocolTimeout)
	defer cancel()
	output := string(journey.runWithContext(ctx, journey.binary, "", "check", hermes.ID, "--depth", "client"))
	var slots []string
	if match := provedSlots.FindStringSubmatch(output); match != nil {
		slots = strings.Split(match[1], ", ")
	}
	requests := models.Requests()
	served := slices.DeleteFunc(slices.Clone(requests), func(request clientModelRequest) bool { return request.Model != auxiliary })
	t.Logf("Hermes proved %v with requests %v", slots, requests)
	// The journey's home has no slot of the user's, so AIGW writes all three
	// and the check must prove each, whatever the check's own scope says. Each
	// proved slot leaves at least one request on the auxiliary route; Hermes
	// may leave one more of its own, because it titles the session of the
	// check's chat turn through the same slot (agent/turn_context.py calls
	// title_generator.generate_title with task="title_generation"), and that
	// request races the check, so the count is three or four by timing.
	want := []string{"auxiliary.approval", "auxiliary.title_generation", "auxiliary.compression"}
	if !slices.Equal(slots, want) || len(served) < len(want) || completions.Load() == 0 {
		t.Fatalf("Hermes proved %v and sent %d requests on the auxiliary model %s for %v, %d turns:\n%s",
			slots, len(served), auxiliary, want, completions.Load(), domain.Redact(output, token))
	}
}
