package self

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aigw-cli/internal/app/synchronization"
	"aigw-cli/internal/cli/invocation"
	"aigw-cli/internal/clients"
)

func TestInstallationCommandReportsHumanStateAndOutputFailures(t *testing.T) {
	root := t.TempDir()
	executable := filepath.Join(root, "aigw")
	for path, content := range map[string]string{executable: "current", mustRollbackPath(t, executable): "previous"} {
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, retained := range []bool{true, false} {
		out := new(bytes.Buffer)
		command := newStatusCommand(invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{}, Executable: executable, Version: "1.2.3", Out: out})
		command.SetArgs(nil)
		if err := command.Execute(); err != nil {
			t.Fatal(err)
		}
		want := "No retained predecessor"
		if retained {
			resolved, err := filepath.EvalSymlinks(mustRollbackPath(t, executable))
			if err != nil {
				t.Fatal(err)
			}
			want = resolved
		}
		if !strings.Contains(out.String(), "1.2.3") || !strings.Contains(out.String(), want) || !strings.Contains(out.String(), "Bytes") {
			t.Fatalf("human installation output = %s", out)
		}
		if retained {
			if err := os.Remove(mustRollbackPath(t, executable)); err != nil {
				t.Fatal(err)
			}
		}
	}
	closed, err := os.CreateTemp(root, "closed-output")
	if err != nil {
		t.Fatal(err)
	}
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{nil, {"--json"}} {
		command := newStatusCommand(invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{}, Executable: executable, Out: closed})
		command.SetArgs(args)
		if err := command.Execute(); !errors.Is(err, os.ErrClosed) {
			t.Fatalf("output error = %v", err)
		}
	}
	command := newStatusCommand(invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{}, Executable: root, Out: new(bytes.Buffer)})
	command.SetArgs(nil)
	if err := command.Execute(); err == nil || !strings.Contains(err.Error(), "current portable program") {
		t.Fatalf("invalid installation observation = %v", err)
	}
}
