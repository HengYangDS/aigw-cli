//go:build client_acceptance

package main

import (
	"context"
	"net/url"
	"slices"
	"strings"

	"aigw-cli/internal/adapter/hermes"
	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/clients"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform/process"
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
