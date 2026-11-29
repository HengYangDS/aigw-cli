package main

import (
	"bytes"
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
	left := []string{selectionMatrixGate, "secrets"}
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

// A name that would select nothing is refused before any command runs, so a
// misspelt proof gate cannot pass by running less.
func TestQualityAndGateRefuseAnUnknownSelection(t *testing.T) {
	t.Chdir(repositoryRoot(t))
	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"quality", "--except", "no-such-gate"}, `declares no gate "no-such-gate"`},
		{[]string{"quality", "--except", "coverage"}, `quality does not run gate "coverage"`},
		{[]string{"quality", "extra"}, "usage: ci quality"},
		{[]string{"gate", "no-such-gate"}, `declares no gate "no-such-gate"`},
		{[]string{"gate"}, "usage: ci gate"},
		{[]string{"gate", selectionMatrixGate, "extra"}, "usage: ci gate"},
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
