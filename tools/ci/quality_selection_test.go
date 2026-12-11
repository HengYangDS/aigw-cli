package main

import (
	"bytes"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// A gate left out of quality runs elsewhere, such as in a proof gate of its
// own; quality runs the rest in their order.
func TestQualityLeavesOutTheNamedGates(t *testing.T) {
	t.Chdir(repositoryRoot(t))
	t.Setenv("AIGW_COMMIT_BASE", "")
	t.Setenv("AIGW_RELEASE_AUTHOR_EMAIL", "")
	t.Setenv("AIGW_RELEASE_ALLOWED_SIGNERS_FILE", "")
	// The selection tests and the graph's first gate, so the remaining order is checked from its start.
	left := []string{selectionMatrixGate, repositoryQualityGraph.Gates[0].ID}
	var want [][]string
	for _, gate := range repositoryQualityGraph.Gates {
		if !gate.SourceOnly && !slices.Contains(left, gate.ID) {
			want = append(want, append([]string{gate.Command.Name}, gate.Command.Args...))
		}
	}
	var got [][]string
	if err := run([]string{"quality", "--except", left[0], "--except", left[1]}, &bytes.Buffer{}, func(call command) error {
		got = append(got, append([]string{call.Name}, call.Args...))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) || len(got) != len(qualityCommands)-len(left) {
		t.Fatalf("commands = %#v, want %#v", got, want)
	}
}

func TestGateRunsOneDeclaredGate(t *testing.T) {
	t.Chdir(repositoryRoot(t))
	var got []command
	if err := run([]string{"gate", selectionMatrixGate}, &bytes.Buffer{}, func(call command) error {
		got = append(got, call)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if want := []command{qualityGraphCommand(t, selectionMatrixGate)}; !reflect.DeepEqual(got, want) {
		t.Fatalf("commands = %#v, want %#v", got, want)
	}
}

// The fast gates are the ones the graph marks, in its order: a lane runs them
// before each commit and keeps no list of its own.
func TestFastRunsTheMarkedGates(t *testing.T) {
	t.Chdir(repositoryRoot(t))
	var want []command
	var named strings.Builder
	for _, gate := range repositoryQualityGraph.Gates {
		if gate.Fast {
			labelled := gate.Command
			labelled.Gate = gate.ID
			want = append(want, labelled)
			named.WriteString("==> " + gate.ID + "\n")
		}
	}
	if len(want) == 0 {
		t.Fatal("the quality graph marks no gate fast")
	}
	var got []command
	var stdout bytes.Buffer
	if err := run([]string{"fast"}, &stdout, func(call command) error {
		got = append(got, call)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commands = %#v, want %#v", got, want)
	}
	// Each gate is named before it runs, so a failure says which gate it was.
	if stdout.String() != named.String() {
		t.Fatalf("output = %q, want %q", stdout.String(), named.String())
	}
}

// A failing fast gate is named in the error, and the gates after it do not run.
func TestFastNamesTheGateThatFailed(t *testing.T) {
	t.Chdir(repositoryRoot(t))
	calls := 0
	err := run([]string{"fast"}, &bytes.Buffer{}, func(command) error {
		calls++
		if calls == 2 {
			return errors.New("exit status 1")
		}
		return nil
	})
	second := repositoryQualityGraph.fastCommands()[1].Gate
	if err == nil || !strings.HasPrefix(err.Error(), second+": ") || calls != 2 {
		t.Fatalf("error = %v after %d commands, want one naming %q after 2", err, calls, second)
	}
}

// The graph is validated before any fast gate runs: a root whose carrier
// policy cannot be read runs nothing.
func TestFastValidatesTheGraphFirst(t *testing.T) {
	t.Chdir(t.TempDir())
	calls := 0
	err := run([]string{"fast"}, &bytes.Buffer{}, func(command) error {
		calls++
		return nil
	})
	if err == nil || calls != 0 {
		t.Fatalf("error = %v after %d commands, want a refusal before any", err, calls)
	}
}

// A name that would select nothing is refused before any command runs, so a
// misspelt proof gate cannot pass by running less.
func TestQualityAndGateRefuseAnUnknownSelection(t *testing.T) {
	t.Chdir(repositoryRoot(t))
	at := slices.IndexFunc(repositoryQualityGraph.Gates, func(gate qualityGate) bool { return gate.SourceOnly })
	if at < 0 {
		t.Fatal("the quality graph has no gate that only source runs")
	}
	sourceOnly := repositoryQualityGraph.Gates[at]
	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"quality", "--except", "no-such-gate"}, `declares no gate "no-such-gate"`},
		{[]string{"quality", "--except", sourceOnly.ID}, `quality does not run gate "` + sourceOnly.ID + `"`},
		{[]string{"quality", "extra"}, "usage: ci quality"},
		{[]string{"gate", "no-such-gate"}, `declares no gate "no-such-gate"`},
		{[]string{"gate"}, "usage: ci gate"},
		{[]string{"gate", selectionMatrixGate, "extra"}, "usage: ci gate"},
		{[]string{"fast", "extra"}, "usage: ci fast"},
	} {
		t.Run(strings.Join(test.args, " "), func(t *testing.T) {
			calls := 0
			err := run(test.args, &bytes.Buffer{}, func(command) error {
				calls++
				return nil
			})
			if err == nil || !strings.Contains(err.Error(), test.want) || calls != 0 {
				t.Fatalf("error = %v after %d commands, want %q before any", err, calls, test.want)
			}
		})
	}
}

// Leaving a gate out keeps the product provenance check that the CI inputs ask
// for, ahead of the other gates.
func TestQualityWithExceptionsKeepsProductProvenance(t *testing.T) {
	t.Chdir(repositoryRoot(t))
	t.Setenv("AIGW_RELEASE_AUTHOR_EMAIL", "maintainer@example.com")
	t.Setenv("AIGW_RELEASE_ALLOWED_SIGNERS_FILE", "trust/allowed-signers")
	t.Setenv("AIGW_COMMIT_BASE", "accepted")
	var got []command
	if err := run([]string{"quality", "--except", selectionMatrixGate}, &bytes.Buffer{}, func(call command) error {
		got = append(got, call)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(got) == 0 || !slices.Equal(got[0].Args[:min(3, len(got[0].Args))], []string{"run", "./tools/forge", "commits"}) {
		t.Fatalf("the first command is not the provenance check: %#v", got)
	}
	if slices.ContainsFunc(got, func(call command) bool { return reflect.DeepEqual(call, selectionMatrixCommand) }) {
		t.Fatal("quality ran the gate it was told to leave out")
	}
}

// The budget check finds every command line that runs the selection tests: a
// quality run that leaves them out does not, and the rest of its line still
// counts.
func TestRunsTheSelectionMatrixReadsTheWholeLine(t *testing.T) {
	quality := "mise exec --locked -- go run ./tools/ci quality"
	for line, want := range map[string]bool{
		quality: true,
		quality + " --except " + selectionMatrixGate:                                                     false,
		quality + " --except " + selectionMatrixGate + " --except node-source":                           false,
		quality + " --except " + selectionMatrixGate + "-other":                                          true,
		quality + " --except " + selectionMatrixGate + "\ngo run ./tools/ci gate " + selectionMatrixGate: true,
	} {
		if got := runsTheSelectionMatrix(line); got != want {
			t.Errorf("runsTheSelectionMatrix(%q) = %t, want %t", line, got, want)
		}
	}
}
