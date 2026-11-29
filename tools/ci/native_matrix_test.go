package main

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"aigw-cli/tools/ci/projection"

	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v4"
)

// nativeMatrixEnvironment clears the host inputs that a native run reads.
func nativeMatrixEnvironment(t *testing.T) {
	t.Helper()
	t.Chdir(repositoryRoot(t))
	t.Setenv("AIGW_VERIFY_SYSTEM_KEYRING", "0")
	t.Setenv("AIGW_SYSTEM_CREDENTIAL_TEST_SCOPE", "")
	t.Setenv("AIGW_ACCEPTANCE_BASELINE", "")
}

func recordNative(t *testing.T, args ...string) []command {
	t.Helper()
	var calls []command
	if err := run(append([]string{"native"}, args...), &bytes.Buffer{}, func(call command) error {
		calls = append(calls, call)
		return nil
	}); err != nil {
		t.Fatalf("native %v: %v", args, err)
	}
	return calls
}

func runsTheMatrix(calls []command) int {
	want := commandArguments([]command{selectionMatrixCommand})[0]
	count := 0
	for _, call := range commandArguments(calls) {
		if slices.Equal(call, want) {
			count++
		}
	}
	return count
}

// A native run reaches the selection tests only through the full quality
// graph; on a platform without a quality job a job of their own runs them.
func TestNativeRunsTheSelectionMatrixOnlyWithFullQuality(t *testing.T) {
	nativeMatrixEnvironment(t)
	for args, want := range map[string]int{"": 0, "--full-quality": 1} {
		if got := runsTheMatrix(recordNative(t, strings.Fields(args)...)); got != want {
			t.Errorf("native %q ran the selection matrix %d times, want %d", args, got, want)
		}
	}
	t.Setenv("CI_PIPELINE_SOURCE", "push")
	t.Setenv("CI_PROJECT_URL", "https://gitlab.example/aigw")
	var calls []command
	if err := runNativeJob(nativeHost{getenv: os.Getenv, platform: runtime.GOOS, workdir: "/work"}, &bytes.Buffer{}, func(call command) error {
		calls = append(calls, call)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if got := runsTheMatrix(calls); got != 0 {
		t.Fatalf("a GitLab native job ran the selection matrix %d times, want none", got)
	}
}

func TestNativeRefusesTheSelectionMatrixFlag(t *testing.T) {
	for _, args := range [][]string{{"--selection-matrix"}, {"--selection-matrix", "--from-env"}} {
		err := run(append([]string{"native", "--platform", runtime.GOOS}, args...), &bytes.Buffer{}, func(command) error { return nil })
		if err == nil || !strings.Contains(err.Error(), "usage: ci native") {
			t.Errorf("native %q = %v, want the usage", args, err)
		}
	}
}

var nativePlatformArgument = regexp.MustCompile(`\./tools/ci native --platform (\S+)`)

// forgeJob is what the placement test reads of one job of a Forge.
type forgeJob struct {
	runner   string
	commands []string
}

// nativeMatrixPlacement maps each native platform to whether a job of its own
// runs the selection matrix there, and checks that exactly the platforms on
// another runner than the Forge's quality job have one, that no native source
// run runs the matrix, and that only a full-quality run of a native job does.
func nativeMatrixPlacement(t *testing.T, forge string, jobs map[string]forgeJob) map[string]bool {
	t.Helper()
	quality, ok := jobs["quality"]
	if !ok {
		t.Fatalf("%s has no quality job", forge)
	}
	platforms := map[string]string{}
	for name, job := range jobs {
		for _, line := range job.commands {
			match := nativePlatformArgument.FindStringSubmatch(line)
			if match == nil {
				continue
			}
			platforms[job.runner] = match[1]
			if full := strings.Contains(line, "--full-quality"); runsTheSelectionMatrix(line) != full {
				t.Errorf("%s job %s: %q runs the selection matrix: %v, want %v", forge, name, line, !full, full)
			}
		}
	}
	matrixRunners := map[string]bool{}
	for name, job := range jobs {
		if slices.ContainsFunc(job.commands, func(line string) bool { return strings.Contains(line, "./tools/ci gate "+selectionMatrixGate) }) {
			if _, native := platforms[job.runner]; !native {
				t.Errorf("%s job %s runs the selection matrix on runner %q, where no native job runs", forge, name, job.runner)
			}
			matrixRunners[job.runner] = true
		}
	}
	placement := map[string]bool{}
	for runner, platform := range platforms {
		if want := runner != quality.runner; matrixRunners[runner] != want {
			t.Errorf("%s runner %q (%s) has a selection matrix job: %v, want %v (quality's runner %q)", forge, runner, platform, matrixRunners[runner], want, quality.runner)
		}
		placement[platform] = placement[platform] || matrixRunners[runner]
	}
	return placement
}

type githubVerifyJob struct {
	RunsOn  string `yaml:"runs-on"`
	Timeout any    `yaml:"timeout-minutes"`
	Steps   []struct {
		Run string `yaml:"run"`
	} `yaml:"steps"`
}

func readGitHubVerify(t *testing.T) map[string]githubVerifyJob {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repositoryRoot(t), ".github", "workflows", "verify.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]githubVerifyJob `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	return workflow.Jobs
}

func TestEachForgeRunsTheSelectionMatrixOnEveryPlatformWithoutItsQualityJob(t *testing.T) {
	github := map[string]forgeJob{}
	for name, job := range readGitHubVerify(t) {
		var lines []string
		for _, step := range job.Steps {
			lines = append(lines, step.Run)
		}
		github[name] = forgeJob{runner: job.RunsOn, commands: lines}
	}
	data, err := os.ReadFile(filepath.Join(repositoryRoot(t), ".gitlab-ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := yaml.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	gitlab := map[string]forgeJob{}
	for name, value := range document {
		if job, ok := value.(map[string]any); ok {
			gitlab[name] = forgeJob{runner: strings.Join(anyStrings(job["tags"]), ","), commands: anyStrings(job["script"])}
		}
	}
	githubPlacement := nativeMatrixPlacement(t, "GitHub", github)
	gitlabPlacement := nativeMatrixPlacement(t, "GitLab", gitlab)
	if !reflect.DeepEqual(githubPlacement, gitlabPlacement) {
		t.Fatalf("the Forges run the matrix on different platforms: GitHub %v, GitLab %v", githubPlacement, gitlabPlacement)
	}
	if values := slices.Collect(maps.Values(githubPlacement)); !slices.Contains(values, true) || !slices.Contains(values, false) {
		t.Fatalf("matrix placement %v names no platform that runs it or none that leaves it to the quality job", githubPlacement)
	}
}

// runsTheSelectionMatrix reports whether a command line runs the matrix: the
// quality graph (quality, source, the repository check, full native quality),
// the native matrix flag, or the tagged tests themselves.
// qualityRun matches a run of the quality graph with the gates it leaves out.
var qualityRun = regexp.MustCompile(`\./tools/ci quality((?: --except \S+)*)`)

func runsTheSelectionMatrix(line string) bool {
	// A quality run that leaves the matrix out, as the proof's static gate does, does not count; the rest of the line
	// still does.
	line = qualityRun.ReplaceAllStringFunc(line, func(run string) string {
		if slices.Contains(strings.Fields(qualityRun.FindStringSubmatch(run)[1]), selectionMatrixGate) {
			return ""
		}
		return run
	})
	for _, form := range []string{"./tools/ci quality", "./tools/ci source", "./tools/ci gate " + selectionMatrixGate, "mise run check", "--full-quality", "-tags=selection_matrix"} {
		if strings.Contains(line, form) {
			return true
		}
	}
	return false
}

func anyStrings(value any) []string {
	items, _ := value.([]any)
	texts := make([]string, 0, len(items))
	for _, item := range items {
		if text, ok := item.(string); ok {
			texts = append(texts, text)
		}
	}
	return texts
}

// selectionMatrixTimeout reads the bound that the matrix's command gives Go.
func selectionMatrixTimeout(t *testing.T) time.Duration {
	t.Helper()
	at := slices.IndexFunc(selectionMatrixCommand.Args, func(arg string) bool { return strings.HasPrefix(arg, "-timeout=") })
	if at < 0 {
		t.Fatalf("the selection matrix has no bound: %q", selectionMatrixCommand.Args)
	}
	bound, err := time.ParseDuration(strings.TrimPrefix(selectionMatrixCommand.Args[at], "-timeout="))
	if err != nil {
		t.Fatal(err)
	}
	return bound
}

// The matrix's bound is three times its slowest measured run, rounded up to
// whole five minutes; the rule is pinned here, not its result.
func TestSelectionMatrixBoundIsThreeSlowestRuns(t *testing.T) {
	bound, floor := selectionMatrixTimeout(t), 3*projection.SelectionMatrixSlowestRun
	if bound < floor || bound >= floor+5*time.Minute || bound%(5*time.Minute) != 0 {
		t.Fatalf("the selection matrix's bound %v is not three times its slowest run %v rounded up to five minutes", bound, projection.SelectionMatrixSlowestRun)
	}
}

// Every GitHub job and proof gate that runs the selection matrix has a budget
// above the matrix's own bound. The CUE graph derives each GitHub budget from
// that bound and the measured work before the matrix; the projection's tests
// pin that rule.
func TestEveryBudgetAroundTheSelectionMatrixExceedsItsBound(t *testing.T) {
	bound := selectionMatrixTimeout(t)
	checked := 0
	for name, job := range readGitHubVerify(t) {
		runs := false
		for _, step := range job.Steps {
			runs = runs || runsTheSelectionMatrix(step.Run)
		}
		if !runs {
			continue
		}
		checked++
		if minutes, ok := job.Timeout.(int); !ok || time.Duration(minutes)*time.Minute <= bound {
			t.Errorf("GitHub job %s gives the matrix %v minutes, not more than its bound %v", name, job.Timeout, bound)
		}
	}
	if checked == 0 {
		t.Fatal("no GitHub job runs the selection matrix")
	}
	data, err := os.ReadFile(filepath.Join(repositoryRoot(t), ".ethos", "profile.toml"))
	if err != nil {
		t.Fatal(err)
	}
	var profile struct {
		Proof struct {
			Gates []struct {
				Command []string `toml:"command"`
				Timeout int      `toml:"timeout_seconds"`
			} `toml:"gates"`
		} `toml:"proof"`
	}
	if err := toml.Unmarshal(data, &profile); err != nil {
		t.Fatal(err)
	}
	gates := 0
	for _, gate := range profile.Proof.Gates {
		if runsTheSelectionMatrix(strings.Join(gate.Command, " ")) {
			gates++
			if time.Duration(gate.Timeout)*time.Second <= bound {
				t.Errorf("the proof gate %q gives the matrix %d s, not more than its bound %v", gate.Command, gate.Timeout, bound)
			}
		}
	}
	if gates == 0 {
		t.Fatal("no proof gate runs the quality graph")
	}
}
