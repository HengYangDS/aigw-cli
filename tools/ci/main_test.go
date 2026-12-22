package main

import (
	"aigw-cli/tools/gitfixture"
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/rogpeppe/go-internal/robustio"
)

// TestMain keeps the runner's release-tag selection out of these tests; a tag
// push would otherwise select that tag for every candidate under test. Tests
// that need a selected tag set it explicitly. gitfixture keeps host Git hooks
// and templates out of fixture repositories. A process that the supply
// interruption test starts under a tool name serves that tool instead.
func TestMain(m *testing.M) {
	if record := os.Getenv(testInstallerRecord); record != "" {
		os.Exit(serveTestTool(filepath.Base(os.Args[0]), record))
	}
	for _, name := range []string{"AIGW_CHANGELOG_RELEASE_TAG", "GITHUB_REF_TYPE", "GITHUB_REF_NAME", "CI_COMMIT_TAG"} {
		_ = os.Unsetenv(name)
	}
	os.Exit(gitfixture.Run(m))
}

func TestSourceRunsThePortableGateSequence(t *testing.T) {
	t.Chdir(repositoryRoot(t))
	t.Setenv("AIGW_COMMIT_BASE", "")
	t.Setenv("AIGW_RELEASE_AUTHOR_EMAIL", "")
	t.Setenv("AIGW_RELEASE_ALLOWED_SIGNERS_FILE", "")
	want := [][]string{
		{"golangci-lint", "config", "verify", "--config", ".config/checks/golangci-lint/golangci-lint.toml"},
		{"goreleaser", "check", ".config/release/goreleaser/.goreleaser.yaml"},
		{"cue", "fmt", "--check", "--files", ".config/ci"},
		{"go", "run", "./tools/ci", "project", "--check"},
		{"npm", "audit", "signatures"},
		{"go", "run", "./tools/ci", "openspec"},
		{"editorconfig-checker", "-disable-indentation", "-disable-indent-size"},
		{"ethos", "lane", "format", "--check", "--root", "."},
		{"go", "run", "./tools/ci", "check-markdown", "."},
		{"go", "run", "./tools/ci", "links", "."},
		{"go", "run", "./tools/ci", "check-spelling", "."},
		{"go", "run", "./tools/ci", "check-toml", "."},
		{"go", "mod", "tidy", "-diff"},
		{"go", "mod", "verify"},
		{"go", "run", "./tools/release", "scan-dependencies", ".", "build/verification/dependencies"},
		{"go", "run", "./tools/ci", "check-secrets", "."},
		{"go", "run", "./tools/release", "validate-toolchain", "go.mod"},
		{"go", "run", "./tools/ci", "check-release-age", "."},
		{"go", "run", "./tools/release", "validate-changelog"},
		{"go", "run", "./tools/forge", "subjects"},
		{"go", "run", "./tools/architecture", "--root", "."},
		{"node", "--test", "tools/ci/test/text.test.mjs", "tools/ci/test/release-age.test.mjs"},
		{"go", "run", "./tools/ci", "check-source-size", "."},
		{"go", "run", "./tools/ci", "check-go", "."},
		{"go", "test", "-tags=client_acceptance", "./tools/release", "-run", "^(TestNativeClient(Inputs|StreamEnvelope|InferenceEnvelope|FilePreservation)|TestCodexToolLoopStopsAfterUnsuccessfulToolResult)$"},
		{"go", "test", "-tags=performance_acceptance", "./tools/release", "-run", "^TestNative(PeakMemoryBudget|MemoryRetainsInterruptedObservations|PerformanceCases|Attribution(KeepsTheProjectedReaderBoundary|SummaryRetainsItsNonqualifyingScope))$"},
		{"go", "test", "-tags=dependency_acceptance", "./tools/ci", "-run", "^TestNativeDependencyEvidenceRetainsFindings$"},
		// The selection matrix's own command and bound are declared once.
		append([]string{selectionMatrixCommand.Name}, selectionMatrixCommand.Args...),
		{"go", "run", "./tools/ci", "check-workflows", "."},
		{"go", "run", "./tools/ci", "native-tests"},
	}
	var got [][]string
	runner := func(call command) error {
		got = append(got, append([]string{call.Name}, call.Args...))
		return nil
	}
	if err := run([]string{"source"}, &bytes.Buffer{}, runner); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commands = %#v, want %#v", got, want)
	}
}

func TestQualityCommandsResolveInDeclaredToolchain(t *testing.T) {
	t.Chdir(repositoryRoot(t))
	activeToolchain := os.Getenv("MISE_ENABLE_TOOLS")
	output, err := exec.Command("cue", "export", ".config/ci/pipeline.cue", "--expression", "qualityToolchain", "--out", "json").Output()
	if err != nil {
		t.Fatal(err)
	}
	var environment map[string]string
	if err := json.Unmarshal(output, &environment); err != nil {
		t.Fatal(err)
	}
	if environment["MISE_ENABLE_TOOLS"] == "" {
		t.Fatal("quality toolchain must declare its native tools")
	}
	toolchain := strings.Split(environment["MISE_ENABLE_TOOLS"], ",")
	for _, required := range []string{"shellcheck", "typos", "github:sharkdp/hyperfine"} {
		if !slices.Contains(toolchain, required) {
			t.Fatalf("quality toolchain lacks %s: %q", required, toolchain)
		}
	}
	if activeToolchain == "" {
		for key, value := range environment {
			t.Setenv(key, value)
		}
	}
	observed := make(map[string]bool)
	for _, call := range qualityCommands {
		if observed[call.Name] {
			continue
		}
		if !miseCommandEnabled(call.Name) {
			continue
		}
		observed[call.Name] = true
		t.Run(call.Name, func(t *testing.T) {
			if output, err := exec.Command("mise", "which", call.Name).CombinedOutput(); err != nil {
				t.Fatalf("quality command is unavailable in its declared toolchain: %v\n%s", err, output)
			}
		})
	}
}

func TestQualityUsesNativeConfigurationSchemas(t *testing.T) {
	repository := repositoryRoot(t)
	for _, test := range []struct {
		tool, policy, state string
	}{
		{"golangci-lint", ".config/checks/golangci-lint/golangci-lint.toml", "valid"},
		{"golangci-lint", ".config/checks/golangci-lint/golangci-lint.toml", "unknown field"},
		{"golangci-lint", ".config/checks/golangci-lint/golangci-lint.toml", "missing"},
		{"goreleaser", ".config/release/goreleaser/.goreleaser.yaml", "valid"},
		{"goreleaser", ".config/release/goreleaser/.goreleaser.yaml", "unknown field"},
		{"goreleaser", ".config/release/goreleaser/.goreleaser.yaml", "missing"},
	} {
		t.Run(test.tool+"/"+test.state, func(t *testing.T) {
			content := readFile(t, filepath.Join(repository, filepath.FromSlash(test.policy)))
			if test.state == "unknown field" {
				if test.tool == "golangci-lint" {
					content = append([]byte("aigw_unknown_configuration_field = true\n"), content...)
				} else {
					content = append(content, []byte("\naigw_unknown_configuration_field: true\n")...)
				}
			}
			root := filepath.Join(t.TempDir(), "checkout with spaces")
			policy := filepath.Join(root, filepath.FromSlash(test.policy))
			if err := os.MkdirAll(filepath.Dir(policy), 0o700); err != nil {
				t.Fatal(err)
			}
			t.Chdir(root)
			t.Setenv("AIGW_COMMIT_BASE", "")
			t.Setenv("AIGW_RELEASE_AUTHOR_EMAIL", "")
			t.Setenv("AIGW_RELEASE_ALLOWED_SIGNERS_FILE", "")
			if test.state != "missing" {
				if err := os.WriteFile(policy, content, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			architecturePolicy := filepath.Join(root, ".config", "checks", "architecture", "policy.toml")
			if err := os.MkdirAll(filepath.Dir(architecturePolicy), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(architecturePolicy, readFile(t, filepath.Join(repository, ".config", "checks", "architecture", "policy.toml")), 0o600); err != nil {
				t.Fatal(err)
			}
			observed := false
			var diagnostics []byte
			err := run([]string{"quality"}, &bytes.Buffer{}, func(call command) error {
				if call.Name != test.tool {
					return nil
				}
				observed = true
				var err error
				diagnostics, err = systemOutputRunner(call)
				return err
			})
			if !observed || (err == nil) != (test.state == "valid") {
				t.Fatalf("native schema validation: observed=%t state=%s error=%v\n%s", observed, test.state, err, diagnostics)
			}
			if test.state == "missing" {
				if _, err := os.Stat(policy); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("schema validation created missing input: %v", err)
				}
				return
			}
			if actual := readFile(t, policy); !bytes.Equal(actual, content) {
				t.Fatal("schema validation changed its input")
			}
		})
	}
}

func TestRepositoryInventoryUsesTheRequestedCheckoutIndex(t *testing.T) {
	root, foreign := newGitRepository(t), newGitRepository(t)
	for _, directory := range []string{root, foreign} {
		if err := os.WriteFile(filepath.Join(directory, ".gitignore"), []byte("*.md\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(directory, "README.md"), []byte("# Project\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if output, err := exec.Command("git", "-C", directory, "add", "-f", "README.md").CombinedOutput(); err != nil {
			t.Fatalf("git add: %v\n%s", err, output)
		}
	}
	owned := filepath.Join(root, "owned.md")
	if err := os.WriteFile(owned, []byte("# Owned source\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command("git", "-C", root, "add", "-f", "owned.md").CombinedOutput(); err != nil {
		t.Fatalf("git add: %v\n%s", err, output)
	}
	for _, binding := range []struct{ name, value string }{
		{"GIT_INDEX_FILE", filepath.Join(foreign, ".git", "index")},
		{"GIT_COMMON_DIR", filepath.Join(foreign, ".git")},
	} {
		t.Run(binding.name, func(t *testing.T) {
			t.Setenv(binding.name, binding.value)
			files, err := currentRepositoryFiles(root, "Markdown", "*.md")
			if err != nil || !slices.Equal(files, []string{"README.md", "owned.md"}) {
				t.Fatalf("requested checkout inventory = %v, %v", files, err)
			}
		})
	}
}

func TestSourceExtendsQualityWithCompleteCoverage(t *testing.T) {
	root := repositoryRoot(t)
	t.Chdir(root)
	t.Setenv("AIGW_COMMIT_BASE", "")
	t.Setenv("AIGW_RELEASE_AUTHOR_EMAIL", "")
	t.Setenv("AIGW_RELEASE_ALLOWED_SIGNERS_FILE", "")
	quality, err := configuredQualityCommands(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	source, err := configuredSourceCommands(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(source) != len(quality)+1 || !reflect.DeepEqual(source[:len(quality)], quality) {
		t.Fatalf("source gate does not extend quality exactly\nquality: %#v\nsource:  %#v", quality, source)
	}
	if call := source[len(quality)]; call.Name != "go" || !slices.Equal(call.Args, []string{"run", "./tools/ci", "native-tests"}) {
		t.Fatalf("source gate lacks complete coverage: %#v", source)
	}

	var got [][]string
	if err := run([]string{"quality"}, &bytes.Buffer{}, func(call command) error {
		got = append(got, append([]string{call.Name}, call.Args...))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if expected := commandArguments(quality); !reflect.DeepEqual(got, expected) {
		t.Fatalf("commands = %#v, want %#v", got, expected)
	}
}

func commandArguments(commands []command) [][]string {
	arguments := make([][]string, 0, len(commands))
	for _, call := range commands {
		arguments = append(arguments, append([]string{call.Name}, call.Args...))
	}
	return arguments
}

func TestSourceStopsAtTheFirstFailedGate(t *testing.T) {
	t.Chdir(repositoryRoot(t))
	t.Setenv("AIGW_COMMIT_BASE", "")
	t.Setenv("AIGW_RELEASE_AUTHOR_EMAIL", "")
	t.Setenv("AIGW_RELEASE_ALLOWED_SIGNERS_FILE", "")
	want := errors.New("failed")
	calls := 0
	err := run([]string{"source"}, &bytes.Buffer{}, func(command) error {
		calls++
		if calls == 3 {
			return want
		}
		return nil
	})
	if !errors.Is(err, want) || calls != 3 {
		t.Fatalf("error=%v calls=%d", err, calls)
	}
}

func TestSourceIncludesProductProvenanceWhenConfigured(t *testing.T) {
	t.Chdir(repositoryRoot(t))
	t.Setenv("AIGW_RELEASE_AUTHOR_EMAIL", "maintainer@example.com")
	t.Setenv("AIGW_RELEASE_ALLOWED_SIGNERS_FILE", "trust/allowed-signers")
	t.Setenv("AIGW_COMMIT_BASE", "accepted")
	var got []command
	if err := run([]string{"source"}, &bytes.Buffer{}, func(call command) error {
		got = append(got, call)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	want := command{Name: "go", Args: []string{"run", "./tools/forge", "commits", "--base", "accepted", "--email", "maintainer@example.com", "--allowed-signers", "trust/allowed-signers"}}
	if !slices.ContainsFunc(got, func(call command) bool { return reflect.DeepEqual(call, want) }) {
		t.Fatalf("missing provenance command: %#v", got)
	}
}

func TestSourceConfigurationRejectsIncompleteProductProvenance(t *testing.T) {
	root := repositoryRoot(t)
	for _, test := range []struct{ missing, variable string }{
		{"base", "AIGW_COMMIT_BASE"},
		{"email", "AIGW_RELEASE_AUTHOR_EMAIL"},
		{"signers", "AIGW_RELEASE_ALLOWED_SIGNERS_FILE"},
	} {
		t.Run(test.missing, func(t *testing.T) {
			t.Setenv("AIGW_COMMIT_BASE", "accepted")
			t.Setenv("AIGW_RELEASE_AUTHOR_EMAIL", "maintainer@example.com")
			t.Setenv("AIGW_RELEASE_ALLOWED_SIGNERS_FILE", "trust/allowed-signers")
			switch test.missing {
			case "base":
				t.Setenv("AIGW_COMMIT_BASE", "")
			case "email":
				t.Setenv("AIGW_RELEASE_AUTHOR_EMAIL", "")
			case "signers":
				t.Setenv("AIGW_RELEASE_ALLOWED_SIGNERS_FILE", "")
			}
			if _, err := configuredSourceCommands(root); err == nil || !strings.Contains(err.Error(), test.variable) {
				t.Fatalf("missing %s error = %v", test.variable, err)
			}
		})
	}
}

func TestSourceReportsInvalidArgumentsAndConfiguredSourceFailure(t *testing.T) {
	t.Chdir(repositoryRoot(t))
	if err := run([]string{"source", "extra"}, &bytes.Buffer{}, func(command) error { return nil }); err == nil {
		t.Fatal("source accepted an extra argument")
	}
	t.Setenv("AIGW_RELEASE_AUTHOR_EMAIL", "maintainer@example.com")
	t.Setenv("AIGW_RELEASE_ALLOWED_SIGNERS_FILE", "")
	if err := run([]string{"source"}, &bytes.Buffer{}, func(command) error { return nil }); err == nil || !strings.Contains(err.Error(), "AIGW_RELEASE_ALLOWED_SIGNERS_FILE") {
		t.Fatalf("configured source error = %v", err)
	}
}

func TestRunRejectsInvalidCommandShapes(t *testing.T) {
	for _, args := range [][]string{
		{"project", "extra"},
		{"quality", "extra"},
		{"source", "extra"},
		{"openspec", "extra"},
		{"links"},
		{"links", ".", "extra"},
		{"check-go"},
		{"check-go", ".", "extra"},
		{"check-spelling"},
		{"check-spelling", ".", "extra"},
		{"check-toml"},
		{"check-toml", ".", "extra"},
		{"check-markdown"},
		{"check-markdown", ".", "extra"},
		{"check-secrets"},
		{"check-secrets", ".", "extra"},
		{"native", "--platform", "linux", "extra"},
		{"trust-input"},
		{"trust-input", "--output", "out", "--github-env", "env", "extra"},
	} {
		if err := run(args, &bytes.Buffer{}, func(command) error { return nil }); err == nil {
			t.Fatalf("accepted %#v", args)
		}
	}
}

func TestTrustInputRejectsMissingOrUnwritableDestinations(t *testing.T) {
	t.Setenv("AIGW_RELEASE_ALLOWED_SIGNERS", "")
	root := t.TempDir()
	output := filepath.Join(root, "allowed-signers")
	environment := filepath.Join(root, "github-env")
	if err := writeTrustInput(output, environment, "AIGW_RELEASE_ALLOWED_SIGNERS"); err == nil || !strings.Contains(err.Error(), "is required") {
		t.Fatalf("missing trust error = %v", err)
	}

	t.Setenv("AIGW_RELEASE_ALLOWED_SIGNERS", "release ssh-ed25519 fixture")
	if err := writeTrustInput(filepath.Join(root, "missing", "allowed-signers"), environment, "AIGW_RELEASE_ALLOWED_SIGNERS"); err == nil || !strings.Contains(err.Error(), "write trust input") {
		t.Fatalf("write trust error = %v", err)
	}
	if err := writeTrustInput(output, filepath.Join(root, "missing", "github-env"), "AIGW_RELEASE_ALLOWED_SIGNERS"); err == nil || !strings.Contains(err.Error(), "open GitHub environment") {
		t.Fatalf("environment open error = %v", err)
	}
}

func TestTrustInputWritesPrivateFileAndGitHubEnvironment(t *testing.T) {
	t.Setenv("AIGW_RELEASE_ALLOWED_SIGNERS", "release ssh-ed25519 fixture")
	root := t.TempDir()
	output := filepath.Join(root, "allowed-signers")
	environment := filepath.Join(root, "github-env")
	if err := run([]string{"trust-input", "--output", output, "--github-env", environment}, &bytes.Buffer{}, func(command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(output)
	if err != nil || string(data) != "release ssh-ed25519 fixture\n" {
		t.Fatalf("trust input=%q error=%v", data, err)
	}
	info, err := os.Stat(output)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("trust mode=%v error=%v", info, err)
	}
	envData, err := os.ReadFile(environment)
	if err != nil || string(envData) != "AIGW_RELEASE_ALLOWED_SIGNERS_FILE="+output+"\n" {
		t.Fatalf("GitHub environment=%q error=%v", envData, err)
	}
}

func TestArtifactTrustInputHasItsOwnExplicitAuthority(t *testing.T) {
	t.Setenv("AIGW_RELEASE_ALLOWED_SIGNERS", "source-only ssh-ed25519 fixture")
	t.Setenv("AIGW_RELEASE_ARTIFACT_ALLOWED_SIGNERS", "release ssh-ed25519 artifact")
	root := t.TempDir()
	output, environment := filepath.Join(root, "artifact-signers"), filepath.Join(root, "github-env")
	if err := run([]string{"trust-input", "--artifact", "--output", output, "--github-env", environment}, &bytes.Buffer{}, func(command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(output)
	if err != nil || string(data) != "release ssh-ed25519 artifact\n" {
		t.Fatalf("artifact trust=%q error=%v", data, err)
	}
	data, err = os.ReadFile(environment)
	if err != nil || string(data) != "AIGW_RELEASE_ARTIFACT_ALLOWED_SIGNERS_FILE="+output+"\n" {
		t.Fatalf("artifact environment=%q error=%v", data, err)
	}
	t.Setenv("AIGW_RELEASE_ARTIFACT_ALLOWED_SIGNERS", "")
	missing := filepath.Join(root, "missing-artifact-signers")
	err = run([]string{"trust-input", "--artifact", "--output", missing, "--github-env", environment}, &bytes.Buffer{}, func(command) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "AIGW_RELEASE_ARTIFACT_ALLOWED_SIGNERS is required") {
		t.Fatalf("absent artifact authority must not adopt source trust: %v", err)
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatalf("absent authority wrote a trust file: %v", err)
	}
}

func TestProjectCommandRendersAndChecksTheTrackedProjections(t *testing.T) {
	root := t.TempDir()
	model := filepath.Join(root, ".config", "ci", "pipeline.cue")
	if err := os.MkdirAll(filepath.Dir(model), 0o755); err != nil {
		t.Fatal(err)
	}
	content := `package ci
githubVerify: {name: "Verify"}
githubRelease: {name: "Release"}
`
	if err := os.WriteFile(model, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"project", "--root", root}, &bytes.Buffer{}, nil); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"project", "--check", "--root", root}, &bytes.Buffer{}, nil); err != nil {
		t.Fatalf("fresh projection check: %v", err)
	}
	for _, relative := range []string{".github/workflows/verify.yml", ".github/workflows/release.yml"} {
		path := filepath.Join(root, relative)
		if data, err := os.ReadFile(path); err != nil || len(data) == 0 {
			t.Fatalf("projection %s: data=%q error=%v", relative, data, err)
		}
	}
}

func TestProjectCommandReportsRenderingFailure(t *testing.T) {
	if err := run([]string{"project", "--root", t.TempDir()}, &bytes.Buffer{}, nil); err == nil || !strings.Contains(err.Error(), "render .github/workflows/verify.yml") {
		t.Fatalf("project command model error = %v", err)
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func newGitRepository(t *testing.T) string {
	t.Helper()
	root, err := os.MkdirTemp("", "repo -")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := robustio.RemoveAll(root); err != nil {
			t.Error(err)
		}
	})
	if output, err := exec.Command("git", "-C", root, "init", "--quiet").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, output)
	}
	return root
}

func TestRepositoryRootWorksInSourceArchive(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "tools", "ci")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(directory)
	if got := repositoryRoot(t); got != root {
		t.Fatalf("repository root = %q, want %q", got, root)
	}
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}

func TestExecuteRendersARefusalOnStandardOutput(t *testing.T) {
	var stdout bytes.Buffer
	if code := execute([]string{"unknown-command"}, &stdout); code != 1 {
		t.Fatalf("execute exit = %d, want 1", code)
	}
	for _, want := range []string{"ci  unknown-command  failed", "Problem", "unknown ci command: unknown-command"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("stdout = %q, want it to contain %q", stdout.String(), want)
		}
	}
}
