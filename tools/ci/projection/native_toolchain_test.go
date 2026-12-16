package projection

import (
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestNativeJobsEnableTheirExactCommandToolClosure(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", "..", ".."))
	projections, err := renderProjections(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range projections {
		if item.Path == ".github/workflows/verify.yml" {
			checkGitHubNativeToolClosure(t, item)
			return
		}
	}
	t.Fatal("GitHub verification projection is missing")
}

func TestLinuxSecretServiceUsesOnlyItsLockedExecutableClosure(t *testing.T) {
	projections := canonicalProjections(t)
	const tools = "go,github:goreleaser/goreleaser"
	var github struct {
		Jobs map[string]struct {
			Env   map[string]string `yaml:"env"`
			Steps []struct {
				Name string `yaml:"name"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[0].Content), &github); err != nil {
		t.Fatal(err)
	}
	job, present := github.Jobs["linux-secret-service"]
	if !present || job.Env["MISE_ENABLE_TOOLS"] != tools {
		t.Fatalf("GitHub Secret Service toolchain = %q, present=%t", job.Env["MISE_ENABLE_TOOLS"], present)
	}
	if len(job.Steps) != 3 || job.Steps[2].Name != "Qualify Linux Secret Service" {
		t.Fatal("GitHub Secret Service job runs more than its focused qualification")
	}
}

func TestNativePrebuiltAcceptanceKeepsBootstrapConditional(t *testing.T) {
	projections := canonicalProjections(t)
	var github struct {
		Jobs map[string]struct {
			If    string `yaml:"if"`
			Steps []struct {
				Run string `yaml:"run"`
				If  string `yaml:"if"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[0].Content), &github); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(github.Jobs["quality"].If, "inputs.candidate_tag") || !strings.Contains(github.Jobs["quality"].If, "inputs.full_quality") {
		t.Fatal("manual prebuilt acceptance still installs the quality toolchain")
	}
	for _, name := range []string{"native-linux", "native-darwin"} {
		for _, step := range github.Jobs[name].Steps {
			if step.Run == "mise run bootstrap" && !strings.Contains(step.If, "inputs.candidate_tag") {
				t.Errorf("%s does not scope source bootstrap away from explicit prebuilt inputs", name)
			}
		}
	}
}

func TestLinuxSecretServiceHasItsOwnRequiredJob(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", "..", ".."))
	projections, err := renderProjections(root)
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]struct {
			If    string `yaml:"if"`
			Steps []struct {
				Name string `yaml:"name"`
				Run  string `yaml:"run"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[0].Content), &workflow); err != nil {
		t.Fatal(err)
	}
	prepared := false
	for _, step := range workflow.Jobs["native-linux"].Steps {
		if step.Name == "Prepare native Secret Service" {
			prepared = strings.Contains(step.Run, "dbus-x11 gnome-keyring libglib2.0-bin")
		}
		if step.Name == "Qualify Linux Secret Service" {
			t.Fatal("native Linux job duplicates the Secret Service qualification")
		}
	}
	if !prepared {
		t.Fatal("Linux source coverage lacks its native Secret Service preparation")
	}
	secretService := workflow.Jobs["linux-secret-service"]
	if len(secretService.Steps) != 3 || secretService.Steps[2].Name != "Qualify Linux Secret Service" {
		t.Fatal("GitHub requires independent native Linux Secret Service qualification")
	}
	if secretService.If != workflow.Jobs["quality"].If {
		t.Fatal("GitHub Secret Service qualification must follow source admission, not artifact-only native selection")
	}
	qualification := secretService.Steps[2].Run
	if strings.Contains(qualification, "./internal/secret/native") {
		t.Fatal("standalone Secret Service job repeats source-level credential qualification")
	}
	for _, required := range []string{
		"dbus-x11 gnome-keyring",
		"sudo -n timeout --verbose --kill-after=5s 240s",
		"Acquire::http::Timeout=30",
		"dbus-run-session",
		"SetAlias default /org/freedesktop/secrets/collection/session",
		"AIGW_VERIFY_SYSTEM_KEYRING=1",
		"TestNativeProductJourney/system_credential_store",
		"AIGW_VERIFY_SYSTEM_KEYRING=1 mise exec --locked -- go test ./tools/release -run \"^TestNativeProductJourney/system_credential_store$\" -count=1 -v\nAIGW_SECRET_SERVICE",
	} {
		if !strings.Contains(qualification, required) {
			t.Fatalf("Linux Secret Service qualification omits %q", required)
		}
	}
}

func TestCompilerPrerequisitesBelongOnlyToRaceExecution(t *testing.T) {
	projections := canonicalProjections(t)
	var github struct {
		Jobs map[string]struct {
			Env   map[string]string `yaml:"env"`
			Steps []struct {
				Name string            `yaml:"name"`
				Env  map[string]string `yaml:"env"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[0].Content), &github); err != nil {
		t.Fatal(err)
	}
	if github.Jobs["linux-secret-service"].Env["CGO_ENABLED"] != "0" {
		t.Fatal("GitHub adds cgo to the pure-Go Secret Service journey")
	}
	for _, step := range github.Jobs["quality"].Steps {
		if step.Name == "Run quality and governance" && step.Env["CGO_ENABLED"] != "0" {
			t.Fatal("GitHub static quality adds a compiler without running race")
		}
	}
}

func checkGitHubNativeToolClosure(t *testing.T, projection projection) {
	t.Helper()
	var workflow struct {
		Jobs map[string]struct {
			Env   map[string]string `yaml:"env"`
			Steps []struct {
				Run string `yaml:"run"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projection.Content), &workflow); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"native-darwin", "native-linux"} {
		job := workflow.Jobs[name]
		tools := job.Env["MISE_ENABLE_TOOLS"]
		for _, required := range []string{"go,node,npm", "github:golangci/golangci-lint", "github:goreleaser/goreleaser", "github:anchore/syft", "github:lycheeverse/lychee", "gh"} {
			if !strings.Contains(tools, required) {
				t.Errorf("%s %s tool closure lacks %q: %q", projection.Path, name, required, tools)
			}
		}
		hasDarwinSigner := strings.Contains(tools, "github:indygreg/apple-platform-rs")
		if hasDarwinSigner != (name == "native-darwin") {
			t.Errorf("%s %s Darwin signer presence = %t", projection.Path, name, hasDarwinSigner)
		}
		if !strings.Contains(tools, "inputs.native_clients && ',node'") {
			t.Errorf("%s %s lacks the selected native client tool closure", projection.Path, name)
		}
		bootstrap := false
		for _, step := range job.Steps {
			if strings.Contains(step.Run, "./tools/ci native") && !bootstrap {
				t.Errorf("%s %s runs native acceptance before locked dependency preparation", projection.Path, name)
			}
			bootstrap = bootstrap || step.Run == "mise run bootstrap"
		}
	}
}
