// Package hermestest lays out an installed Hermes for the tests of every
// package that verifies Hermes: a checkout with its install stamp, and one
// installation whose records name the checkout and select a generation.
// Verification starts Hermes on a copy of that generation, so a test that
// fakes Hermes needs this state on disk as well as a launcher that answers
// its start-up command.
package hermestest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// InstallName names the installation that Installed lays out. Hermes derives
// its own name from the checkout path; AIGW finds an installation by its
// record, so any name serves.
const InstallName = "0123456789abcdef"

// Installed lays out under root what an installed Hermes keeps under its data
// root, as Hermes v0.23.5 does: the checkout at hermes-agent, whose install
// stamp records release 0.23.5, and one installation whose records name the
// checkout and select the generation gen-1. The generation holds a venv, a
// workspace and a lease marker; the venv's interpreter links to interpreter,
// or, when interpreter is empty, to a managed interpreter that is a plain
// file under root/tools. It returns the checkout.
func Installed(t testing.TB, root, interpreter string) string {
	t.Helper()
	checkout := filepath.Join(root, "hermes-agent")
	install := filepath.Join(root, "installs", InstallName)
	generation := filepath.Join(install, "environments", "gen-1")
	venv := filepath.Join(generation, "venv")
	files := map[string]string{
		filepath.Join(checkout, "hermes_cli", "__init__.py"):     "",
		filepath.Join(checkout, "install-stamp.json"):            `{"schemaVersion": 2, "baseVersion": "0.23.5", "updateMechanism": "self"}`,
		filepath.Join(install, "inputs", ".project-root"):        checkout + "\n",
		filepath.Join(venv, "lib", "site-packages", "dep.py"):    "dependency",
		filepath.Join(generation, "workspace", "pyproject.toml"): "[project]\nname = 'hermes-agent'\n",
		filepath.Join(generation, ".lease-managed"):              "",
	}
	if interpreter == "" {
		interpreter = filepath.Join(root, "tools", "python", "bin", "python3")
		files[interpreter] = "managed interpreter"
	}
	files[filepath.Join(venv, "pyvenv.cfg")] = "home = " + filepath.Dir(interpreter) + "\nrelocatable = true\n"
	for path, content := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for link, target := range map[string]string{filepath.Join(venv, "bin", "python"): interpreter, filepath.Join(venv, "bin", "python3"): "python"} {
		if err := os.MkdirAll(filepath.Dir(link), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}
	WriteFacts(t, install, venv)
	return checkout
}

// WriteFacts records venv as the selected environment of install.
func WriteFacts(t testing.TB, install, venv string) {
	t.Helper()
	facts, err := json.Marshal(map[string]any{"packages": map[string]any{"venv": map[string]string{"environment": venv}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "facts.json"), facts, 0o600); err != nil {
		t.Fatal(err)
	}
}

// Bootstrap is the program that the installed launcher of checkout passes to
// its interpreter, which names the checkout as a Python string literal.
func Bootstrap(checkout string) string {
	literal := strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(checkout)
	return "import sys\nsys.path.insert(0, '" + literal + "')\nfrom hermes_cli.main import main\nmain()\n"
}

// RuntimeCommand is what the installed launcher of checkout prints for
// --print-runtime-command with no further arguments.
func RuntimeCommand(checkout string) []byte {
	report, _ := json.Marshal([]string{"/store/python3", "-I", "-c", Bootstrap(checkout)})
	return report
}

// IsRuntimeQuery reports whether args ask the launcher for its start-up
// command.
func IsRuntimeQuery(args []string) bool {
	return slices.Equal(args, []string{"--print-runtime-command", "--"})
}

// Arguments are the arguments that a probe passes to Hermes: args after the
// interpreter's options and the launcher's bootstrap, or args themselves when
// they do not start with them. A fake runner that also serves other clients
// uses it; ProbeArguments is the strict reading.
func Arguments(args []string) []string {
	if len(args) >= 3 && args[0] == "-I" && args[1] == "-c" {
		return args[3:]
	}
	return args
}

// ProbeArguments are the arguments that a probe passes to Hermes when args
// start with the interpreter's options and the bootstrap of checkout's
// launcher, as every probe through the reported command does; ok is false for
// any other args.
func ProbeArguments(args []string, checkout string) (probe []string, ok bool) {
	if len(args) < 3 || args[0] != "-I" || args[1] != "-c" || args[2] != Bootstrap(checkout) {
		return nil, false
	}
	return args[3:], true
}
