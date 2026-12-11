package projection

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	hermesclient "aigw-cli/internal/adapter/hermes"
	"aigw-cli/tools/release/construction"

	"go.yaml.in/yaml/v4"
)

func TestNativeClientSupplyMatchesEachHostsJourneys(t *testing.T) {
	projections := canonicalProjections(t)
	type step struct {
		Name           string            `yaml:"name"`
		If             string            `yaml:"if"`
		Run            string            `yaml:"run"`
		TimeoutMinutes int               `yaml:"timeout-minutes"`
		Env            map[string]string `yaml:"env"`
	}
	var workflow struct {
		Jobs map[string]struct {
			Steps []step `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[1].Content), &workflow); err != nil {
		t.Fatal(err)
	}
	const selection = "github.event_name == 'workflow_dispatch' && inputs.native_clients && inputs.baseline_tag != ''"
	// The pins come from the declaration, so a supply refresh edits one place;
	// the test requires their exact form and where each one lands.
	var clients struct {
		Codex  string `yaml:"codex"`
		Claude string `yaml:"claude"`
		Hermes struct {
			Commit    string `yaml:"commit"`
			Installer string `yaml:"installer"`
		} `yaml:"hermes"`
	}
	declaredValue(t, "nativeClients", &clients)
	version := regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
	if !version.MatchString(clients.Codex) || !version.MatchString(clients.Claude) ||
		!regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(clients.Hermes.Commit) ||
		!regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(clients.Hermes.Installer) {
		t.Fatalf("native clients are not pinned to an exact release, commit and installer digest: %+v", clients)
	}
	hermes := " --hermes-commit " + clients.Hermes.Commit + " --hermes-installer-sha256 " + clients.Hermes.Installer
	for _, platform := range []string{"darwin", "linux"} {
		job := workflow.Jobs["native-"+platform]
		steps := job.Steps
		supplyIndex := slices.IndexFunc(steps, func(item step) bool { return item.Name == "Prepare official native clients" })
		nativeIndex := slices.IndexFunc(steps, func(item step) bool { return item.Name == "Run historical release acceptance" })
		cleanupIndex := slices.IndexFunc(steps, func(item step) bool { return item.Name == "Remove official native client supply" })
		if supplyIndex < 0 || nativeIndex <= supplyIndex || cleanupIndex <= nativeIndex {
			t.Fatalf("%s native supply ordering: supply=%d native=%d cleanup=%d", platform, supplyIndex, nativeIndex, cleanupIndex)
		}
		supply, deadline := steps[supplyIndex], 20
		pins := ""
		if slices.Contains(construction.NativeAcceptanceClients(platform), hermesclient.ID) {
			pins = hermes
		}
		for _, field := range []struct{ got, want string }{
			{supply.If, selection}, {steps[cleanupIndex].If, "always() && " + selection},
			{supply.Env["GIT_TERMINAL_PROMPT"], "0"},
			{supply.Run, `mise exec --locked -- go run ./tools/ci native-clients supply --root "$RUNNER_TEMP" --github-env "$GITHUB_ENV" --codex ` + clients.Codex + ` --claude ` + clients.Claude + pins},
			{steps[cleanupIndex].Run, "mise exec --locked -- go run ./tools/ci native-clients retire"},
		} {
			if field.got != field.want {
				t.Fatalf("%s official supply input = %q, want %q", platform, field.got, field.want)
			}
		}
		if supply.TimeoutMinutes != deadline {
			t.Fatalf("%s official supply deadline = %d minutes, want %d", platform, supply.TimeoutMinutes, deadline)
		}
		for _, key := range []string{"GH_TOKEN", "GITHUB_TOKEN"} {
			if value, present := supply.Env[key]; !present || value != "" {
				t.Fatalf("%s official installation inherits %s", platform, key)
			}
		}
		// Codex's Linux sandbox needs the distribution's bubblewrap and its
		// AppArmor profile on Ubuntu 24.04, as OpenAI's sandbox prerequisites
		// state; the runner's user-namespace restriction otherwise stays on.
		sandboxIndex := slices.IndexFunc(steps, func(item step) bool { return item.Name == "Prepare the Linux client sandbox" })
		if platform != "linux" {
			if sandboxIndex >= 0 {
				t.Fatalf("%s prepares the Linux client sandbox", platform)
			}
			continue
		}
		if sandboxIndex < 0 || sandboxIndex > supplyIndex {
			t.Fatalf("Linux client sandbox step = %d, supply step = %d", sandboxIndex, supplyIndex)
		}
		if steps[sandboxIndex].If != selection {
			t.Fatalf("Linux client sandbox condition = %q, want %q", steps[sandboxIndex].If, selection)
		}
		sandbox := steps[sandboxIndex].Run
		for _, command := range []string{
			"install --no-install-recommends -y bubblewrap apparmor-profiles apparmor-utils\n",
			"sudo -n install -m 0644 /usr/share/apparmor/extra-profiles/bwrap-userns-restrict /etc/apparmor.d/bwrap-userns-restrict\n",
			"sudo -n apparmor_parser -r /etc/apparmor.d/bwrap-userns-restrict",
		} {
			if !strings.Contains(sandbox, command) {
				t.Fatalf("Linux client sandbox lacks %q:\n%s", command, sandbox)
			}
		}
		if strings.Contains(sandbox, "apparmor_restrict_unprivileged_userns") {
			t.Fatalf("Linux client sandbox lifts the runner's user-namespace restriction:\n%s", sandbox)
		}
	}
}

// TestNativeClientPinsLandOnlyInGitHubSupply names the one projection that
// carries the native-client pins: the GitHub verification workflow, once in
// each host's supply step. GitLab's native jobs read their clients from the
// job environment and the release workflow supplies none, so neither names a
// pin, and a supply refresh of a client changes them in no byte.
func TestNativeClientPinsLandOnlyInGitHubSupply(t *testing.T) {
	var clients struct {
		Codex  string `yaml:"codex"`
		Claude string `yaml:"claude"`
		Hermes struct {
			Commit string `yaml:"commit"`
		} `yaml:"hermes"`
	}
	declaredValue(t, "nativeClients", &clients)
	hosts, hermesHosts := []string{"darwin", "linux"}, 0
	for _, platform := range hosts {
		if slices.Contains(construction.NativeAcceptanceClients(platform), hermesclient.ID) {
			hermesHosts++
		}
	}
	// Each flag is counted with any value and with the declared one: the
	// carrier names only the declared value, once per host that supplies it.
	pins := []struct {
		flag, value string
		hosts       int
	}{
		{"--codex ", clients.Codex, len(hosts)},
		{"--claude ", clients.Claude, len(hosts)},
		{"--hermes-commit ", clients.Hermes.Commit, hermesHosts},
	}
	carriers := 0
	for _, item := range canonicalProjections(t) {
		carrier := item.Path == ".github/workflows/verify.yml"
		if carrier {
			carriers++
		}
		for _, pin := range pins {
			want := 0
			if carrier {
				want = pin.hosts
			}
			named := strings.Count(item.Content, pin.flag)
			declared := len(regexp.MustCompile(regexp.QuoteMeta(pin.flag+pin.value)+`(\s|$)`).FindAllStringIndex(item.Content, -1))
			if named != want || declared != want {
				t.Errorf("%s names %q %d times and %q %d times, want %d", item.Path, pin.flag, named, pin.flag+pin.value, declared, want)
			}
		}
	}
	if carriers != 1 {
		t.Fatalf("projections hold %d GitHub verification workflows, want 1", carriers)
	}
}
