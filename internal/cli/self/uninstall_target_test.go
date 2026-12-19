package self

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aigw-cli/internal/clients"
	"aigw-cli/internal/program"
	"aigw-cli/internal/store"
	"aigw-cli/internal/terminal"
)

// TestUninstallRefusesANonRunningProgramBeforeWithdrawal names a different
// program, with and without a preview and in JSON, while a client file holds
// AIGW content without its record: the refusal names the running program, and
// neither program, the client file nor the configuration changes.
func TestUninstallRefusesANonRunningProgramBeforeWithdrawal(t *testing.T) {
	for _, mode := range [][]string{{"--dry-run", "--json"}, {}, {"--json"}} {
		t.Run(strings.Join(mode, " "), func(t *testing.T) {
			runtime, _ := lifecycleRuntime(t, nil)
			other := filepath.Join(t.TempDir(), "aigw")
			writeProgram(t, other, "another program")
			home := t.TempDir()
			settings := filepath.Join(home, ".claude", "settings.json")
			if err := os.MkdirAll(filepath.Dir(settings), 0o700); err != nil {
				t.Fatal(err)
			}
			content := `{"apiKeyHelper":"/usr/local/bin/aigw credential claude abc"}` + "\n"
			if err := os.WriteFile(settings, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			runtime.Host = hostAt(home)
			args := append([]string{"uninstall", "--path", other}, mode...)
			err := runSelf(runtime, args...)
			problem := terminal.ProblemFor(err)
			if problem.Title != "Uninstall removes only the running program" || !strings.Contains(problem.Fix, runtime.Executable) {
				t.Fatalf("error = %v, problem = %+v", err, problem)
			}
			for path, want := range map[string]string{runtime.Executable: "current", other: "another program", settings: content} {
				if data, readErr := os.ReadFile(path); readErr != nil || string(data) != want {
					t.Fatalf("%s = %q, %v; want %q", path, data, readErr, want)
				}
			}
			if _, configErr := os.Stat(runtime.Config.Path()); !os.IsNotExist(configErr) {
				t.Fatalf("refused uninstall created a configuration: %v", configErr)
			}
		})
	}
}

// TestUninstallAdmitsTheRunningProgramThroughASymbolicOrHardLink removes a
// link to the running program as the path that was named, and leaves the
// program the link names in place.
func TestUninstallAdmitsTheRunningProgramThroughASymbolicOrHardLink(t *testing.T) {
	t.Run("symbolic link", func(t *testing.T) {
		runtime, _ := lifecycleRuntime(t, nil)
		link := filepath.Join(t.TempDir(), "aigw")
		if err := os.Symlink(runtime.Executable, link); err != nil {
			t.Fatal(err)
		}
		if err := runSelf(runtime, "uninstall", "--path", link, "--dry-run"); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Lstat(link); err != nil {
			t.Fatalf("preview removed the link: %v", err)
		}
		if err := runSelf(runtime, "uninstall", "--path", link); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Lstat(link); !os.IsNotExist(err) {
			t.Fatalf("uninstall kept the named link: %v", err)
		}
		if data, err := os.ReadFile(runtime.Executable); err != nil || string(data) != "current" {
			t.Fatalf("uninstall changed the program the link named: %q, %v", data, err)
		}
	})
	t.Run("hard link", func(t *testing.T) {
		runtime, _ := lifecycleRuntime(t, nil)
		hard := filepath.Join(t.TempDir(), "aigw")
		if err := os.Link(runtime.Executable, hard); err != nil {
			t.Skipf("hard links are unavailable here: %v", err)
		}
		if err := runSelf(runtime, "uninstall", "--path", hard); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Lstat(hard); !os.IsNotExist(err) {
			t.Fatalf("uninstall kept the named hard link: %v", err)
		}
		if data, err := os.ReadFile(runtime.Executable); err != nil || string(data) != "current" {
			t.Fatalf("uninstall changed the program the hard link named: %q, %v", data, err)
		}
	})
}

// TestSelfLifecycleCommandsRefuseAProgramPathWithoutAFolder covers the
// self commands whose operator-named or running program path has no folder:
// each refuses before it places a rollback copy in the working directory.
func TestSelfLifecycleCommandsRefuseAProgramPathWithoutAFolder(t *testing.T) {
	runtime, _ := lifecycleRuntime(t, nil)
	if err := runSelf(runtime, "install", "--path", "aigw"); err == nil || !strings.Contains(err.Error(), "has no folder") {
		t.Fatalf("install with a bare path = %v", err)
	}
	bare, _ := lifecycleRuntime(t, nil)
	bare.Executable = "aigw"
	if err := runSelf(bare, "rollback", "--dry-run"); err == nil || !strings.Contains(err.Error(), "has no folder") {
		t.Fatalf("rollback preview with a bare program = %v", err)
	}
	if err := runSelf(bare, "uninstall", "--dry-run"); err == nil || !strings.Contains(err.Error(), "has no folder") {
		t.Fatalf("uninstall preview with a bare program = %v", err)
	}
	if err := runSelf(bare, "uninstall"); err == nil || !strings.Contains(err.Error(), "has no folder") {
		t.Fatalf("uninstall with a bare program = %v", err)
	}
	updating, _ := lifecycleRuntime(t, &fakeUpdater{preview: program.Transition{State: program.TransitionAvailable}})
	updating.Executable = "aigw"
	if err := runSelf(updating, "update", "--dry-run"); err == nil || !strings.Contains(err.Error(), "has no folder") {
		t.Fatalf("update preview with a bare program = %v", err)
	}
}

// An explicit empty --path names no program and is refused before any client
// or configuration change.
func TestUninstallRefusesAnEmptyPath(t *testing.T) {
	runtime, _ := lifecycleRuntime(t, nil)
	err := runSelf(runtime, "uninstall", "--path", "")
	if err == nil || !strings.Contains(err.Error(), "portable uninstall target is empty") {
		t.Fatalf("empty --path = %v", err)
	}
	if data, readErr := os.ReadFile(runtime.Executable); readErr != nil || string(data) != "current" {
		t.Fatalf("program after refused uninstall = %q, %v", data, readErr)
	}
}

// A path that cleans to the running program but follows a link elsewhere is
// not the running program, so uninstall refuses it before touching either.
func TestUninstallResolvesTraversalThroughALinkBeforeComparing(t *testing.T) {
	runtime, _ := lifecycleRuntime(t, nil)
	elsewhere := filepath.Join(t.TempDir(), "nested")
	if err := os.MkdirAll(elsewhere, 0o700); err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(filepath.Dir(elsewhere), "aigw")
	if err := os.WriteFile(foreign, []byte("foreign"), 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(filepath.Dir(runtime.Executable), "sub")
	if err := os.Symlink(elsewhere, link); err != nil {
		t.Fatal(err)
	}
	traversal := link + "/../aigw"
	err := runSelf(runtime, "uninstall", "--path", traversal)
	if problem := terminal.ProblemFor(err); problem.Title != "Uninstall removes only the running program" {
		t.Fatalf("traversal target = %v: %+v", err, problem)
	}
	for path, want := range map[string]string{runtime.Executable: "current", foreign: "foreign"} {
		if data, readErr := os.ReadFile(path); readErr != nil || string(data) != want {
			t.Fatalf("%s = %q, %v; want %q", path, data, readErr, want)
		}
	}
}

// The active configuration file is never removed as the program.
func TestUninstallRefusesTheActiveConfigurationPath(t *testing.T) {
	runtime, _ := lifecycleRuntime(t, nil)
	runtime.Config = store.NewStore(runtime.Executable, clients.Admission())
	err := runSelf(runtime, "uninstall", "--path", runtime.Executable)
	problem := terminal.ProblemFor(err)
	if problem.Title != "Uninstall keeps the AIGW configuration" || problem.Impact != terminal.UnchangedImpact {
		t.Fatalf("configuration target = %v: %+v", err, problem)
	}
	if data, readErr := os.ReadFile(runtime.Executable); readErr != nil || string(data) != "current" {
		t.Fatalf("configuration file after refused uninstall = %q, %v", data, readErr)
	}
}
