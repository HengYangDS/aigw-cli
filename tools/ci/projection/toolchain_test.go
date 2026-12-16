package projection

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v4"
)

type miseLock struct {
	Tools map[string][]struct {
		LinuxARM64 misePlatformLock `toml:"platforms.linux-arm64"`
		LinuxX64   misePlatformLock `toml:"platforms.linux-x64"`
		MacOSARM64 misePlatformLock `toml:"platforms.macos-arm64"`
	} `toml:"tools"`
}

type misePlatformLock struct {
	Provenance any    `toml:"provenance"`
	URL        string `toml:"url"`
	URLAPI     string `toml:"url_api"`
}

func TestToolchainCachesPreserveLockAndExecutionBoundaries(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", "..", ".."))
	projections, err := renderProjections(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, projection := range projections {
		var workflow struct {
			Jobs map[string]struct {
				Env   map[string]string `yaml:"env"`
				Steps []struct {
					Uses string            `yaml:"uses"`
					Env  map[string]string `yaml:"env"`
					With struct {
						Cache          string `yaml:"cache"`
						Install        bool   `yaml:"install"`
						InstallArgs    string `yaml:"install_args"`
						CacheKeyPrefix string `yaml:"cache_key_prefix"`
					} `yaml:"with"`
				} `yaml:"steps"`
			} `yaml:"jobs"`
		}
		if err := yaml.Unmarshal([]byte(projection.Content), &workflow); err != nil {
			t.Fatal(err)
		}
		for name, job := range workflow.Jobs {
			if job.Env["GODEBUG"] != "" {
				t.Fatalf("%s/%s leaks installation transport into product verification", projection.Path, name)
			}
			refuseSupplyCredentials(t, projection.Path+"/"+name, job.Env)
			for _, step := range job.Steps {
				refuseSupplyCredentials(t, projection.Path+"/"+name+" step", step.Env)
				transport := ""
				if strings.HasPrefix(step.Uses, "jdx/mise-action@") {
					transport = "http2client=0"
					if step.With.Cache != "true" || !step.With.Install || step.With.InstallArgs != "--locked" || step.With.CacheKeyPrefix != "mise-${{ github.job }}" {
						t.Fatalf("%s/%s must cache the locked upstream installs: %#v", projection.Path, name, step.With)
					}
				}
				if step.Env["GODEBUG"] != transport {
					t.Fatalf("%s/%s transport = %q, want %q", projection.Path, name, step.Env["GODEBUG"], transport)
				}
			}
		}
	}
}

func TestForgeBootstrapUsesOneMiseRelease(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", "..", ".."))
	projections, err := renderProjections(root)
	if err != nil {
		t.Fatal(err)
	}
	output, err := projectionCommand(root, "{version: miseVersion}").Output()
	if err != nil {
		t.Fatal(err)
	}
	var declared struct {
		Version string `yaml:"version"`
	}
	if err := yaml.Unmarshal(output, &declared); err != nil {
		t.Fatal(err)
	}
	if declared.Version == "" {
		t.Fatal("the CI model must declare one Mise release")
	}
	for _, projection := range projections {
		var github struct {
			Jobs map[string]struct {
				Steps []struct {
					Uses string            `yaml:"uses"`
					With map[string]string `yaml:"with"`
				} `yaml:"steps"`
			} `yaml:"jobs"`
		}
		if err := yaml.Unmarshal([]byte(projection.Content), &github); err != nil {
			t.Fatal(err)
		}
		observed := 0
		for name, job := range github.Jobs {
			for _, step := range job.Steps {
				if strings.HasPrefix(step.Uses, "jdx/mise-action@") {
					observed++
					if got := step.With["version"]; got != declared.Version {
						t.Errorf("%s/%s bootstrap version = %q, want the declared %q", projection.Path, name, got, declared.Version)
					}
				}
			}
		}
		if observed == 0 {
			t.Fatalf("%s did not exercise a mise bootstrap step", projection.Path)
		}
	}
}

func TestForgeToolchainsIgnoreForeignMiseConfiguration(t *testing.T) {
	repository := filepath.Clean(filepath.Join("..", "..", ".."))
	projections, err := renderProjections(repository)
	if err != nil {
		t.Fatal(err)
	}
	earlyConfig, err := os.ReadFile(filepath.Join(repository, ".config", "miserc.toml"))
	if err != nil {
		t.Fatal(err)
	}
	workspace, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(workspace, "checkout with spaces")
	inputs := map[string]string{
		filepath.Join(workspace, "mise.toml"):                             "[env]\nAIGW_PARENT_PROBE = 'foreign'\n",
		filepath.Join(workspace, "global", "config.toml"):                 "[env]\nAIGW_GLOBAL_PROBE = 'foreign'\n",
		filepath.Join(workspace, "system", "config.toml"):                 "[env]\nAIGW_SYSTEM_PROBE = 'foreign'\n",
		filepath.Join(root, ".config", "mise", "config.toml"):             fmt.Sprintf("[tools]\ngo = '%s'\n[env]\nAIGW_PROJECT_PROBE = 'owned'\n[tasks.probe]\nrun = 'go env GOMOD'\n", strings.TrimPrefix(runtime.Version(), "go")),
		filepath.Join(root, "go.mod"):                                     "module fixture\n",
		filepath.Join(root, ".config", "mise", "external", "config.toml"): "[env]\nAIGW_GLOBAL_PROBE = 'foreign'\nAIGW_SYSTEM_PROBE = 'foreign'\n",
		filepath.Join(root, ".config", "miserc.toml"):                     string(earlyConfig),
		filepath.Join(root, ".config", "ci", ".keep"):                     "",
		filepath.Join(root, "nested", ".keep"):                            "",
	}
	for path, content := range inputs {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// HOME and the caller's data and cache directories stay shared, as when a
	// GitLab job selects its own, and the test never installs a tool there.
	shared := []string{"MISE_DATA_DIR", "MISE_CACHE_DIR"}
	environment := slices.DeleteFunc(os.Environ(), func(value string) bool {
		name, _, _ := strings.Cut(value, "=")
		return (strings.HasPrefix(name, "MISE_") && !slices.Contains(shared, name)) || strings.HasPrefix(name, "__MISE_")
	})
	environment = append(environment,
		"MISE_AUTO_INSTALL=false",
		"MISE_CONFIG_DIR="+filepath.Join(workspace, "global"),
		"MISE_GLOBAL_CONFIG_FILE="+filepath.Join(workspace, "global", "config.toml"),
		"MISE_SYSTEM_CONFIG_DIR="+filepath.Join(workspace, "system"),
		"MISE_TRUSTED_CONFIG_PATHS="+workspace,
		"MISE_STATE_DIR="+filepath.Join(workspace, "state"),
	)
	local, err := projectionCommand(repository, `{env: #MiseConfigurationEnvironment & {_root: "$AIGW_PROJECT_ROOT"}}`).Output()
	if err != nil {
		t.Fatal(err)
	}
	projections = append(projections, projection{Path: "local", Content: string(local)})
	for _, projection := range projections {
		t.Run(projection.Path, func(t *testing.T) {
			var config struct {
				Env       map[string]string `yaml:"env"`
				Variables map[string]string `yaml:"variables"`
			}
			if err := yaml.Unmarshal([]byte(projection.Content), &config); err != nil {
				t.Fatal(err)
			}
			projected := make(map[string]string)
			maps.Copy(projected, config.Env)
			maps.Copy(projected, config.Variables)
			projectedEnvironment := slices.Clone(environment)
			for name, value := range projected {
				if strings.HasPrefix(name, "MISE_") {
					value = strings.NewReplacer("$CI_PROJECT_DIR", root, "${{ github.workspace }}", root, "$AIGW_PROJECT_ROOT", root).Replace(value)
					projectedEnvironment = append(projectedEnvironment, name+"="+value)
				}
			}
			for _, directory := range []string{root, filepath.Join(root, "nested")} {
				assertMiseConfigurationBoundary(t, root, directory, projectedEnvironment)
			}
		})
	}
	for path, want := range inputs {
		if got, err := os.ReadFile(path); err != nil || string(got) != want {
			t.Errorf("configuration discovery modified %s: %v", path, err)
		}
	}
	// Mise records every project it trusts and tracks in its state directory;
	// the test's own state keeps those records out of the operator's.
	if records, err := os.ReadDir(filepath.Join(workspace, "state", "tracked-configs")); err != nil || len(records) == 0 {
		t.Errorf("mise tracked the temporary checkout outside the test's state directory: %d records, %v", len(records), err)
	}
}

// miseChildHangBound stops a mise child that hangs; it is not a speed check. A
// CI host shared with other jobs runs a child several times slower than a
// quiet one.
const miseChildHangBound = 3 * time.Minute

func assertMiseConfigurationBoundary(t *testing.T, root, directory string, environment []string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), miseChildHangBound)
	defer cancel()
	var diagnostics strings.Builder
	command := exec.CommandContext(ctx, "mise", "env", "--json")
	command.Dir, command.Env, command.Stderr = directory, environment, &diagnostics
	output, err := command.Output()
	if err != nil {
		t.Fatalf("native mise configuration discovery: %v: %s", err, &diagnostics)
	}
	var observed map[string]string
	if err := json.Unmarshal(output, &observed); err != nil {
		t.Fatal(err)
	}
	probe := exec.CommandContext(ctx, "mise", "run", "probe")
	probe.Dir, probe.Env, probe.Stderr = directory, environment, &diagnostics
	module, probeErr := probe.Output()
	if probeErr != nil || filepath.Clean(strings.TrimSpace(string(module))) != filepath.Join(root, "go.mod") {
		t.Fatalf("native task left the project root: %q, %v: %s", module, probeErr, &diagnostics)
	}
	for name, want := range map[string]string{
		"AIGW_PROJECT_PROBE": "owned", "AIGW_PARENT_PROBE": "",
		"AIGW_GLOBAL_PROBE": "", "AIGW_SYSTEM_PROBE": "",
	} {
		if observed[name] != want {
			t.Errorf("%s from %s = %q, want %q", name, directory, observed[name], want)
		}
	}
}

func TestLockRefreshIsExplicitAndUsesOneNativeTask(t *testing.T) {
	projections := canonicalProjections(t)
	var workflow struct {
		On struct {
			Dispatch struct {
				Inputs map[string]struct {
					Type     string    `yaml:"type"`
					Required bool      `yaml:"required"`
					Default  yaml.Node `yaml:"default"`
				} `yaml:"inputs"`
			} `yaml:"workflow_dispatch"`
		} `yaml:"on"`
		Jobs map[string]struct {
			Steps []struct {
				Name string            `yaml:"name"`
				If   string            `yaml:"if"`
				Run  string            `yaml:"run"`
				Env  map[string]string `yaml:"env"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[0].Content), &workflow); err != nil {
		t.Fatal(err)
	}
	input, present := workflow.On.Dispatch.Inputs["refresh_locks"]
	if !present || input.Type != "boolean" || input.Required || input.Default.Value != "false" {
		t.Fatal("lock refresh must be an explicit optional manual input")
	}
	for _, platform := range []string{"darwin", "linux"} {
		found := false
		for _, step := range workflow.Jobs["native-"+platform].Steps {
			if step.Name != "Verify native lock resolution" {
				continue
			}
			found = true
			if step.If != "github.event_name == 'workflow_dispatch' && inputs.refresh_locks" || step.Run != "mise run dependencies:resolve" || step.Env["MISE_GITHUB_TOKEN"] != "${{ github.token }}" {
				t.Fatalf("%s lock refresh must use scoped native authority: %#v", platform, step)
			}
		}
		if !found {
			t.Fatalf("%s lacks manual lock resolution", platform)
		}
	}
}
