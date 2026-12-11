package main

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

type ethosProfile struct {
	Proof struct {
		CodeCorrectnessGates []string          `toml:"code_correctness_gates"`
		CodeCorrectnessMap   map[string]string `toml:"code_correctness_map"`
		Gates                []struct {
			ID                    string            `toml:"id"`
			Kind                  string            `toml:"kind"`
			Command               []string          `toml:"command"`
			Providers             []string          `toml:"providers"`
			VerificationProviders []string          `toml:"verification_providers"`
			DependsOn             []string          `toml:"depends_on"`
			NetworkPolicy         string            `toml:"network_policy"`
			WritesFiles           bool              `toml:"writes_files"`
			ResourceLocks         map[string]string `toml:"resource_locks"`
			NativeOutputs         []struct {
				Path     string   `toml:"path"`
				Format   string   `toml:"format"`
				Sessions []string `toml:"sessions"`
			} `toml:"native_outputs"`
		} `toml:"gates"`
	} `toml:"proof"`
}

func TestEthosProofDelegatesStaticAnalysisToQualityOwner(t *testing.T) {
	root := repositoryRoot(t)
	content, err := os.ReadFile(filepath.Join(root, ".ethos", "profile.toml"))
	if err != nil {
		t.Fatal(err)
	}
	var profile ethosProfile
	if err := toml.Unmarshal(content, &profile); err != nil {
		t.Fatal(err)
	}

	want := []string{"mise", "exec", "--locked", "--", "go", "run", "./tools/ci", "quality"}
	found := false
	for _, gate := range profile.Proof.Gates {
		if (gate.ID == "go-behavior" || gate.ID == "go-static-analysis") && !gate.WritesFiles {
			t.Errorf("gate %q omits its verification-output and temporary-file writes", gate.ID)
		}
		if gate.ID == "go-static-analysis" {
			found = true
			if _, err := parseQualityExceptions(gate.Command[min(len(want), len(gate.Command)):]); !slices.Equal(gate.Command[:min(len(want), len(gate.Command))], want) || err != nil {
				t.Fatalf("go-static-analysis command = %#v, want %#v and its exceptions", gate.Command, want)
			}
			if gate.NetworkPolicy != "required" {
				t.Errorf("quality includes npm signature and OSV checks but declares network policy %q", gate.NetworkPolicy)
			}
		}
	}
	if !found {
		t.Fatal("go-static-analysis proof gate is missing")
	}
}

// equivalentQualityGate names the quality gate whose tests a behaviour
// attempt runs with its own reports: the coverage gate's command with report
// flags added, or Node's test runner over exactly the node-source gate's files.
func equivalentQualityGate(t *testing.T, attempt []string) string {
	t.Helper()
	coverage := qualityGraphCommand(t, "coverage")
	if base := append([]string{coverage.Name}, coverage.Args...); len(attempt) > len(base) && slices.Equal(attempt[:len(base)], base) {
		return "coverage"
	}
	source := qualityGraphCommand(t, "node-source")
	if len(attempt) > 0 && attempt[0] == source.Name && slices.Contains(attempt, "--test") &&
		slices.Equal(testFiles(attempt[1:]), testFiles(source.Args)) {
		return "node-source"
	}
	return ""
}

// proofGateRuns returns the quality gates that a proof gate's attempt runs and
// whether it runs one of them alone, beside the other test gates.
func proofGateRuns(t *testing.T, attempt []string) (runs []string, alone bool) {
	t.Helper()
	quality := []string{"go", "run", "./tools/ci", "quality"}
	single := []string{"go", "run", "./tools/ci", "gate"}
	fast := []string{"go", "run", "./tools/ci", "fast"}
	switch {
	case slices.Equal(attempt, fast):
		for _, gate := range repositoryQualityGraph.Gates {
			if gate.Fast {
				runs = append(runs, gate.ID)
			}
		}
		return runs, false
	case len(attempt) >= len(quality) && slices.Equal(attempt[:len(quality)], quality):
		except, err := parseQualityExceptions(attempt[len(quality):])
		if err != nil {
			t.Fatalf("proof gate %q: %v", attempt, err)
		}
		for _, gate := range repositoryQualityGraph.Gates {
			if !gate.SourceOnly && !slices.Contains(except, gate.ID) {
				runs = append(runs, gate.ID)
			}
		}
		return runs, false
	case len(attempt) == len(single)+1 && slices.Equal(attempt[:len(single)], single):
		return attempt[len(single):], true
	case equivalentQualityGate(t, attempt) != "":
		return []string{equivalentQualityGate(t, attempt)}, true
	}
	return nil, false
}

// A proof gate that ran `ci fast` would run every fast gate, so the division
// below counts them for it.
func TestProofGateRunsCountsTheFastGates(t *testing.T) {
	var want []string
	for _, gate := range repositoryQualityGraph.Gates {
		if gate.Fast {
			want = append(want, gate.ID)
		}
	}
	runs, alone := proofGateRuns(t, []string{"go", "run", "./tools/ci", "fast"})
	if !slices.Equal(runs, want) || alone {
		t.Fatalf("runs = %q alone = %t, want %q beside the others", runs, alone, want)
	}
}

// Every gate of the quality graph runs in exactly one proof gate. A gate that
// runs beside the other test gates is a test gate that writes no shared file
// and names its locks, so it neither holds every resource nor waits for all.
func TestEthosProofRunsEachQualityGateOnce(t *testing.T) {
	profile := readEthosProfile(t)
	runs := map[string][]string{}
	for _, gate := range profile.Proof.Gates {
		attempt := gate.Command[min(len(lockedExecution), len(gate.Command)):]
		ids, alone := proofGateRuns(t, attempt)
		for _, id := range ids {
			runs[id] = append(runs[id], gate.ID)
		}
		if !alone || equivalentQualityGate(t, attempt) == "node-source" {
			continue
		}
		if gate.Kind != "test" || len(gate.ResourceLocks) == 0 || gate.ResourceLocks["*"] != "" {
			t.Errorf("gate %q runs %q beside the other test gates, so it must be a test gate with named locks: %#v", gate.ID, ids, gate)
		}
		if gate.WritesFiles != (equivalentQualityGate(t, attempt) != "") {
			t.Errorf("gate %q declares writes_files %t; only the behaviour attempt writes shared files (its reports and build/)", gate.ID, gate.WritesFiles)
		}
	}
	for _, graph := range repositoryQualityGraph.Gates {
		if len(runs[graph.ID]) != 1 {
			t.Errorf("quality gate %q runs in the proof gates %q, want exactly one", graph.ID, runs[graph.ID])
		}
	}
}

// lockedExecution is how every proof gate reaches the repository's locked
// toolchain.
var lockedExecution = []string{"mise", "exec", "--locked", "--"}

const behaviorVerifier = "provider.code-behavior"

func readEthosProfile(t *testing.T) ethosProfile {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(repositoryRoot(t), ".ethos", "profile.toml"))
	if err != nil {
		t.Fatal(err)
	}
	var profile ethosProfile
	if err := toml.Unmarshal(content, &profile); err != nil {
		t.Fatal(err)
	}
	return profile
}

func qualityGraphCommand(t *testing.T, id string) command {
	t.Helper()
	index := slices.IndexFunc(repositoryQualityGraph.Gates, func(gate qualityGate) bool { return gate.ID == id })
	if index < 0 {
		t.Fatalf("quality graph has no %q gate", id)
	}
	return repositoryQualityGraph.Gates[index].Command
}

// testFiles returns a command's operands, the arguments that are not flags.
func testFiles(arguments []string) []string {
	var files []string
	for _, argument := range arguments {
		if !strings.HasPrefix(argument, "-") {
			files = append(files, argument)
		}
	}
	slices.Sort(files)
	return files
}

func TestEthosProofJudgesEachNativeTestAttemptOnce(t *testing.T) {
	profile := readEthosProfile(t)
	if profile.Proof.CodeCorrectnessMap["behavior"] != "go-behavior" {
		t.Error("behavior must be mapped to the Go coverage attempt")
	}
	reports := map[string][]string{}
	for _, gate := range profile.Proof.Gates {
		// A behaviour provider without the gate's own reports runs the tests again.
		if slices.Contains(gate.Providers, behaviorVerifier) {
			t.Errorf("gate %q asks ETHOS to run the tests itself", gate.ID)
		}
		if !slices.Contains(gate.VerificationProviders, behaviorVerifier) {
			continue
		}
		if !slices.Contains(profile.Proof.CodeCorrectnessGates, gate.ID) || len(gate.VerificationProviders) != 1 ||
			len(gate.Providers) != 0 || len(gate.DependsOn) != 0 || !gate.WritesFiles ||
			!slices.Equal(gate.Command[:min(len(lockedExecution), len(gate.Command))], lockedExecution) {
			t.Errorf("gate %q must be one locked native attempt that ETHOS judges: %#v", gate.ID, gate)
		}
		formats := map[string]bool{}
		for _, output := range gate.NativeOutputs {
			formats[output.Format] = true
			written := "{native_output}/" + output.Path
			if !slices.ContainsFunc(gate.Command, func(argument string) bool { return strings.HasSuffix(argument, written) }) ||
				len(output.Sessions) != 1 {
				t.Errorf("gate %q declares %s output %q that its attempt does not write", gate.ID, output.Format, output.Path)
			}
		}
		if len(gate.NativeOutputs) != 2 || !formats["junit-xml"] || !formats["lcov"] {
			t.Errorf("gate %q must declare one JUnit and one LCOV report: %#v", gate.ID, gate.NativeOutputs)
		}
		reports[gate.ID] = gate.Command[min(len(lockedExecution), len(gate.Command)):]
	}
	requireGoAttempt(t, reports["go-behavior"])
	requireNodeAttempt(t, reports["node-behavior"])
	if len(reports) != 2 {
		t.Fatalf("behaviour gates judged from their reports: %v", slices.Sorted(maps.Keys(reports)))
	}
}

// requireGoAttempt requires the Go behaviour gate to be the quality graph's
// coverage command plus its two report flags.
func requireGoAttempt(t *testing.T, attempt []string) {
	t.Helper()
	coverage := qualityGraphCommand(t, "coverage")
	base := append([]string{coverage.Name}, coverage.Args...)
	if len(attempt) != len(base)+4 || !slices.Equal(attempt[:len(base)], base) ||
		attempt[len(base)] != "--junit-output" || attempt[len(base)+2] != "--lcov-output" {
		t.Fatalf("go-behavior must run the coverage gate's command with both reports: %q", attempt)
	}
}

// requireNodeAttempt requires the Node behaviour gate to run exactly the Node
// test files that the quality graph runs, and those to be every tracked one.
func requireNodeAttempt(t *testing.T, attempt []string) {
	t.Helper()
	source := qualityGraphCommand(t, "node-source")
	tracked, err := currentRepositoryFiles(repositoryRoot(t), "Node test", "*.test.mjs")
	if err != nil {
		t.Fatal(err)
	}
	if len(attempt) == 0 || attempt[0] != source.Name || !slices.Contains(attempt, "--test") {
		t.Fatalf("node-behavior must run Node's test runner: %q", attempt)
	}
	if behavior, graph := testFiles(attempt[1:]), testFiles(source.Args); !reflect.DeepEqual(behavior, graph) ||
		!reflect.DeepEqual(graph, tracked) {
		t.Fatalf("Node test files: node-behavior %q, node-source %q, tracked %q", behavior, graph, tracked)
	}
}
