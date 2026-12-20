package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

func TestRepositoryQualityGraphCoversTrackedCarrierAuthority(t *testing.T) {
	root := repositoryRoot(t)
	classes, err := loadTrackedCarrierClasses(filepath.Join(root, ".config", "checks", "architecture", "policy.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := validateQualityGraph(repositoryQualityGraph, classes); err != nil {
		t.Fatal(err)
	}
}

func TestQualityGraphRejectsIncompleteOrParallelCoverage(t *testing.T) {
	valid := repositoryQualityGraph
	valid.Carriers = []carrierQuality{{Class: "source", Required: []qualityConcern{qualityFormat, qualityTest}, Gates: []string{"format", "coverage"}}}
	tests := []struct {
		name    string
		graph   qualityGraph
		classes []string
		want    string
	}{
		{"missing carrier", valid, []string{"source", "documentation"}, "missing carrier quality coverage"},
		{"unknown carrier", valid, nil, "unknown carrier quality coverage"},
		{"unknown gate", qualityGraph{Gates: valid.Gates, CommonGates: valid.CommonGates, Carriers: []carrierQuality{{Class: "source", Required: []qualityConcern{qualityFormat}, Gates: []string{"missing"}}}}, []string{"source"}, "unknown quality gate"},
		{"missing concern", qualityGraph{Gates: valid.Gates, CommonGates: valid.CommonGates, Carriers: []carrierQuality{{Class: "source", Required: []qualityConcern{qualityType}, Gates: []string{"format"}}}}, []string{"source"}, "missing required quality concern"},
		{"unused gate", qualityGraph{Gates: valid.Gates, CommonGates: valid.CommonGates, Carriers: []carrierQuality{{Class: "source", Required: []qualityConcern{qualityFormat}, Gates: []string{"format"}}}}, []string{"source"}, "quality gate has no carrier consumer"},
		{"duplicate gate", qualityGraph{Gates: append(slices.Clone(valid.Gates), valid.Gates[0]), CommonGates: valid.CommonGates, Carriers: valid.Carriers}, []string{"source"}, "duplicate quality gate"},
		{"duplicate carrier", qualityGraph{Gates: valid.Gates, CommonGates: valid.CommonGates, Carriers: append(slices.Clone(valid.Carriers), valid.Carriers[0])}, []string{"source"}, "duplicate carrier quality coverage"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := validateQualityGraph(test.graph, test.classes); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("quality graph error = %v, want containing %q", err, test.want)
			}
		})
	}
}

// The graph names the gates a lane runs before each commit: at least one, and
// none that quality does not run.
func TestQualityGraphRefusesAnUnusableFastSet(t *testing.T) {
	classes, err := loadTrackedCarrierClasses(filepath.Join(repositoryRoot(t), ".config", "checks", "architecture", "policy.toml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name   string
		change func(*qualityGate)
		want   string
	}{
		{"no fast gate", func(gate *qualityGate) { gate.Fast = false }, "the quality graph marks no gate fast"},
		{"a fast gate that quality does not run", func(gate *qualityGate) { gate.Fast = gate.Fast || gate.SourceOnly }, "is fast but quality does not run it"},
	} {
		t.Run(test.name, func(t *testing.T) {
			graph := repositoryQualityGraph
			graph.Gates = slices.Clone(graph.Gates)
			for i := range graph.Gates {
				test.change(&graph.Gates[i])
			}
			if err := validateQualityGraph(graph, classes); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("quality graph error = %v, want containing %q", err, test.want)
			}
		})
	}
}

func TestConfiguredQualityUsesTheArchitectureCarrierAuthority(t *testing.T) {
	root := t.TempDir()
	policy := filepath.Join(root, ".config", "checks", "architecture", "policy.toml")
	write := func(content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(policy), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(policy, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("[tracked_carrier_classes.unknown]\nresponsibility = 'fixture'\nprefixes = ['fixture']\n")
	t.Chdir(root)
	t.Setenv("AIGW_COMMIT_BASE", "")
	t.Setenv("AIGW_RELEASE_AUTHOR_EMAIL", "")
	t.Setenv("AIGW_RELEASE_ALLOWED_SIGNERS_FILE", "")
	if _, err := configuredQualityCommands(root, nil); err == nil || !strings.Contains(err.Error(), "unknown carrier quality coverage") {
		t.Fatalf("quality coverage error = %v", err)
	}
}

func TestRepositoryQualityGraphIncludesStableGenericChecks(t *testing.T) {
	for _, gate := range []struct {
		id   string
		name string
	}{
		{"spelling", "go"},
		{"workflow-lint", "go"},
	} {
		if !slices.ContainsFunc(repositoryQualityGraph.Gates, func(candidate qualityGate) bool {
			return candidate.ID == gate.id && candidate.Command.Name == gate.name
		}) {
			t.Fatalf("quality graph lacks %s through %s", gate.id, gate.name)
		}
	}
}

func TestRepositoryQualityGraphIncludesNativePerformanceCases(t *testing.T) {
	index := slices.IndexFunc(repositoryQualityGraph.Gates, func(gate qualityGate) bool {
		return gate.ID == "performance-acceptance"
	})
	if index < 0 {
		t.Fatal("source admission lacks its native performance owner")
	}
	args := repositoryQualityGraph.Gates[index].Command.Args
	index = slices.Index(args, "-run")
	if index < 0 || index+1 >= len(args) {
		t.Fatalf("performance acceptance lacks its bounded test selection: %v", args)
	}
	selection, err := regexp.Compile(args[index+1])
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{
		"TestNativePeakMemoryBudget":                               true,
		"TestNativePerformanceCases":                               true,
		"TestNativeAttributionKeepsTheProjectedReaderBoundary":     true,
		"TestNativeAttributionSummaryRetainsItsNonqualifyingScope": true,
		"TestNativeMemoryRetainsInterruptedObservations":           true,
		"TestNativePerformance":                                    false,
	} {
		if got := selection.MatchString(name); got != want {
			t.Fatalf("performance source admission selects %s = %t, want %t", name, got, want)
		}
	}
}

func TestRepositoryQualityGraphRunsNativeTextChecks(t *testing.T) {
	index := slices.IndexFunc(repositoryQualityGraph.Gates, func(gate qualityGate) bool {
		return gate.ID == "node-source"
	})
	if index < 0 {
		t.Fatal("native text behavior is not checked")
	}
	gate := repositoryQualityGraph.Gates[index]
	if gate.Command.Name != "node" || !slices.Equal(gate.Command.Args, []string{
		"--test",
		"tools/ci/test/text.test.mjs",
		"tools/ci/test/release-age.test.mjs",
	}) {
		t.Fatalf("native text command = %#v", gate.Command)
	}
}

func TestSpellingUsesCurrentCheckoutAndNativePolicy(t *testing.T) {
	repository := repositoryRoot(t)
	root := newGitRepository(t)
	write := func(relative, content string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(".config/checks/spelling/policy.toml", string(readFile(t, filepath.Join(repository, ".config", "checks", "spelling", "policy.toml"))))
	write(glossaryPath, string(readFile(t, filepath.Join(repository, filepath.FromSlash(glossaryPath)))))
	write(".gitignore", "ignored.md\n")
	misspelling := string([]byte{'t', 'e', 'h'})
	write("README.md", "This sentence contains "+misspelling+" defect.\n")
	write(".config/current.toml", "description = '"+misspelling+" hidden defect'\n")
	write("ignored.md", "This file contains "+misspelling+" ignored defect.\n")
	write("openspec/changes/archive/2026-01-01-history/tasks.md", string([]byte{'b', 'a'})+"\n")
	if output, err := exec.Command("git", "-C", root, "add", ".config", ".gitignore", "README.md", "openspec").CombinedOutput(); err != nil {
		t.Fatalf("git add: %v\n%s", err, output)
	}
	var diagnostics []byte
	err := checkSpelling(root, func(call command) error {
		var err error
		diagnostics, err = systemOutputRunner(call)
		return err
	})
	if err == nil || !strings.Contains(string(diagnostics), "README.md") || !strings.Contains(string(diagnostics), ".config/current.toml") {
		t.Fatalf("spelling error = %v\n%s", err, diagnostics)
	}
	write("README.md", "This sentence is correct.\n")
	write(".config/current.toml", "description = 'current hidden configuration'\n")
	if err := checkSpelling(root, systemRunner); err != nil {
		t.Fatalf("spelling rejected current clean sources: %v", err)
	}
}

// A Git or content hash names an object and is not prose: the declared policy lets a hexadecimal run of seven or more
// characters that holds a digit through, in either case, and still refuses a misspelling made of the same letters or
// written beside a hash. typos already passes a run of 32 characters or more by itself, so every run here is shorter.
func TestSpellingIgnoresHexIdentifiers(t *testing.T) {
	repository := repositoryRoot(t)
	root := newGitRepository(t)
	for _, relative := range []string{".config/checks/spelling/policy.toml", glossaryPath} {
		writeRepositoryFile(t, root, relative, string(readFile(t, filepath.Join(repository, filepath.FromSlash(relative)))))
	}
	// typos knows this misspelling of "embedded", and each of its letters is a hexadecimal digit.
	hexLetters := string([]byte{'e', 'b', 'e', 'd', 'd', 'e', 'd'})
	// The policy places the required digit by position, so one run puts its only digit at each position from 0 to 6:
	// typos refuses every one of them without the rule, and each needs its own entry.
	heads := []string{"814a5ba49", "814A5BA49"}
	for position := range 7 {
		heads = append(heads, strings.Repeat("f", position)+"5"+hexLetters)
	}
	hashes := "Landed at " + strings.Join(heads, ", ") + ".\n"
	writeRepositoryFile(t, root, "README.md", hashes)
	if err := checkSpelling(root, systemRunner); err != nil {
		t.Fatalf("spelling rejected hexadecimal object names: %v", err)
	}
	misspelling := string([]byte{'t', 'e', 'h'})
	for _, text := range []string{"The " + hexLetters + " output.\n", hashes + "This sentence contains " + misspelling + " defect.\n"} {
		writeRepositoryFile(t, root, "README.md", text)
		if err := checkSpelling(root, systemRunner); err == nil {
			t.Fatalf("spelling accepted %q", text)
		}
	}
}

func TestWorkflowLintUsesShellCheck(t *testing.T) {
	workflow := filepath.Join(t.TempDir(), "workflow.yml")
	content := "name: shellcheck-probe\non: push\njobs:\n  probe:\n    runs-on: ubuntu-latest\n    steps:\n      - run: echo $UNQUOTED\n"
	if err := os.WriteFile(workflow, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command("actionlint", "-oneline", workflow).CombinedOutput()
	if err == nil || !strings.Contains(string(output), "[shellcheck]") {
		t.Fatalf("actionlint did not execute ShellCheck: %v\n%s", err, output)
	}
}

func TestPortableQualityToolsHaveCompletePlatformLocks(t *testing.T) {
	content, err := os.ReadFile(filepath.Join(repositoryRoot(t), ".config", "mise", "mise.lock"))
	if err != nil {
		t.Fatal(err)
	}
	var lock struct {
		Tools map[string][]map[string]any `toml:"tools"`
	}
	if err := toml.Unmarshal(content, &lock); err != nil {
		t.Fatal(err)
	}
	// The Mise configuration declares the platforms that the lock holds.
	declaration, err := os.ReadFile(filepath.Join(repositoryRoot(t), ".config", "mise", "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Settings struct {
			LockfilePlatforms []string `toml:"lockfile_platforms"`
		} `toml:"settings"`
	}
	if err := toml.Unmarshal(declaration, &config); err != nil {
		t.Fatal(err)
	}
	if len(config.Settings.LockfilePlatforms) == 0 {
		t.Fatal("the Mise configuration declares no lockfile platforms")
	}
	var want []string
	for _, platform := range config.Settings.LockfilePlatforms {
		want = append(want, "platforms."+platform)
	}
	for tool, entries := range lock.Tools {
		for _, entry := range entries {
			for key := range entry {
				if strings.HasPrefix(key, "platforms.") && !slices.Contains(want, key) {
					t.Errorf("%s locks undeclared %s", tool, key)
				}
			}
		}
	}
	call := exec.CommandContext(t.Context(), "cue", "export", ".config/ci/pipeline.cue", "--expression", "toolchainTools.native", "--out", "json")
	call.Dir = repositoryRoot(t)
	output, err := call.Output()
	if err != nil {
		t.Fatal(err)
	}
	var tools []string
	if err := json.Unmarshal(output, &tools); err != nil {
		t.Fatal(err)
	}
	if len(tools) == 0 {
		t.Fatal("native toolchain must declare its portable tools")
	}
	for _, tool := range tools {
		for _, platform := range want {
			matches := 0
			for _, entry := range lock.Tools[tool] {
				_, native := entry[platform]
				packageLock, _ := entry["aube"].(map[string]any)
				path, _ := packageLock["path"].(string)
				digest, _ := packageLock["digest"].(string)
				packageLocked := entry["backend"] == "npm:npm" && path != "" && strings.HasPrefix(digest, "sha256:")
				if native || packageLocked {
					matches++
				}
			}
			if matches != 1 {
				t.Errorf("%s %s locks = %d, want one native or platform-independent package lock", tool, platform, matches)
			}
		}
	}
}

func TestWorkflowGateResourceBoundaryIsNativeAndExact(t *testing.T) {
	root := newGitRepository(t)
	file := filepath.Join(root, ".github", "workflows", "probe.yml")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	valid := "name: probe\non: push\ndefaults:\n  run:\n    shell: bash\njobs:\n  probe:\n    runs-on: ubuntu-latest\n    steps:\n      - run: printf native\n"
	write := func(content string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(valid)
	problem := errors.New("native workflow validator failed")
	if err := checkWorkflows(root, func(command) error { return problem }); !errors.Is(err, problem) {
		t.Fatalf("native validator error was not propagated: %v", err)
	}
	write(valid)
	block := filepath.Join(root, "build")
	if err := os.WriteFile(block, []byte("retained"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := checkWorkflows(root, func(command) error { return nil }); err == nil {
		t.Fatal("unavailable evidence parent accepted")
	}
	if err := os.Remove(block); err != nil {
		t.Fatal(err)
	}
	write("jobs: [\n")
	if err := checkWorkflows(root, func(command) error { return nil }); err == nil {
		t.Fatal("malformed native YAML accepted")
	}
	write(strings.ReplaceAll(valid, "shell: bash", "shell: sh"))
	if err := checkWorkflows(root, systemRunner); err != nil {
		t.Fatalf("native sh workflow rejected: %v", err)
	}
}

func TestUsageListsEveryCommandAndEveryCommandDispatches(t *testing.T) {
	err := run(nil, &bytes.Buffer{}, nil)
	want := "usage: ci <" + strings.Join(ciCommands, "|") + ">"
	if err == nil || err.Error() != want {
		t.Fatalf("usage = %v, want %s", err, want)
	}
	listed := make(map[string]bool, len(ciCommands))
	for _, name := range ciCommands {
		if listed[name] {
			t.Errorf("usage lists %q twice", name)
		}
		listed[name] = true
	}
	for name := range checkCommands {
		if !listed[name] {
			t.Errorf("check command %q is missing from the usage line", name)
		}
	}
	for _, name := range ciCommands {
		err := run([]string{name, "unexpected"}, &bytes.Buffer{}, nil)
		if err == nil || strings.Contains(err.Error(), "unknown ci command") {
			t.Errorf("command %q = %v, want its own refusal, not an unknown command", name, err)
		}
	}
}
