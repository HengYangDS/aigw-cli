package hermes

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"aigw-cli/internal/platform/process"
)

// fixtureInstall names the Hermes installation that installedHermes lays out.
// Hermes derives its own name from the checkout path; AIGW finds the
// installation by its record, so any name serves.
const fixtureInstall = "0123456789abcdef"

// installedHermes lays out what an installed Hermes keeps under its data root
// root, as this host's Hermes v0.23.5 does: the checkout at hermes-agent, the
// managed Python under tools, and one installation whose records name the
// checkout and select the generation gen-1, which holds a venv whose
// interpreter links to the managed Python, a workspace and a lease marker. The
// checkout's install stamp records release 0.23.5. It returns the checkout.
func installedHermes(t *testing.T, root string) string {
	t.Helper()
	checkout := filepath.Join(root, "hermes-agent")
	install := filepath.Join(root, "installs", fixtureInstall)
	generation := filepath.Join(install, "environments", "gen-1")
	venv := filepath.Join(generation, "venv")
	python := filepath.Join(root, "tools", "python", "bin", "python3")
	files := map[string]string{
		filepath.Join(checkout, "hermes_cli", "__init__.py"): "",
		filepath.Join(checkout, "install-stamp.json"):        `{"schemaVersion": 2, "baseVersion": "0.23.5", "updateMechanism": "self"}`,
		python: "managed interpreter",
		filepath.Join(install, "inputs", ".project-root"):        checkout + "\n",
		filepath.Join(venv, "pyvenv.cfg"):                        "home = " + filepath.Dir(python) + "\nrelocatable = true\n",
		filepath.Join(venv, "lib", "site-packages", "dep.py"):    "dependency",
		filepath.Join(generation, "workspace", "pyproject.toml"): "[project]\nname = 'hermes-agent'\n",
		filepath.Join(generation, ".lease-managed"):              "",
	}
	for path, content := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for link, target := range map[string]string{filepath.Join(venv, "bin", "python"): python, filepath.Join(venv, "bin", "python3"): "python"} {
		if err := os.MkdirAll(filepath.Dir(link), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}
	writeFacts(t, install, venv)
	return checkout
}

// writeFacts records venv as the selected environment of install.
func writeFacts(t *testing.T, install, venv string) {
	t.Helper()
	facts, err := json.Marshal(map[string]any{"packages": map[string]any{"venv": map[string]string{"environment": venv}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "facts.json"), facts, 0o600); err != nil {
		t.Fatal(err)
	}
}

// launcherReport is what the installed launcher of checkout prints for
// --print-runtime-command with no further arguments.
func launcherReport(checkout string) []byte {
	bootstrap := "import sys\nsys.path.insert(0, '" + checkout + "')\nfrom hermes_cli.main import main\nmain()\n"
	report, _ := json.Marshal([]string{"/store/python3", "-I", "-c", bootstrap})
	return report
}

// launcherRunner answers the launcher's report for checkout, then outputs.
func launcherRunner(checkout string, outputs ...string) *captureAdapterRunner {
	runner := &captureAdapterRunner{outputs: [][]byte{launcherReport(checkout)}}
	for _, output := range outputs {
		runner.outputs = append(runner.outputs, []byte(output))
	}
	return runner
}

// launcherQuery reports whether plan asks the launcher for its command.
func launcherQuery(plan process.Plan) bool {
	return slices.Equal(plan.Args, []string{"--print-runtime-command", "--"})
}

// hermesArguments are the arguments that a probe passes to Hermes, after the
// interpreter's options and the launcher's bootstrap.
func hermesArguments(plan process.Plan) []string {
	if len(plan.Args) >= 3 && plan.Args[0] == "-I" && plan.Args[1] == "-c" {
		return plan.Args[3:]
	}
	return plan.Args
}

// nativeTree records every entry below root by kind, permissions, content and
// link target, to show that an operation left the tree as it was. Python's
// bytecode caches, which an interpreter writes beside the sources it imports,
// are not installation state and are left out.
func nativeTree(t *testing.T, root string) map[string]string {
	t.Helper()
	tree := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == "__pycache__" {
			return fs.SkipDir
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		relative, _ := filepath.Rel(root, path)
		state := info.Mode().String()
		switch {
		case info.Mode()&fs.ModeSymlink != 0:
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			state += " -> " + link
		case info.Mode().IsRegular():
			data, err := os.ReadFile(path)
			if err != nil && !errors.Is(err, fs.ErrPermission) {
				return err
			}
			state += " " + string(data) + " " + info.ModTime().String()
		}
		tree[relative] = state
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

func requireUnchangedTree(t *testing.T, root string, before map[string]string) {
	t.Helper()
	after := nativeTree(t, root)
	for path, state := range before {
		if after[path] != state {
			t.Errorf("native %s changed: %q, want %q", path, after[path], state)
		}
	}
	for path := range after {
		if _, ok := before[path]; !ok {
			t.Errorf("native root gained %s", path)
		}
	}
}

func TestParseRuntimeCommandReadsTheLaunchersCheckout(t *testing.T) {
	for literal, checkout := range map[string]string{
		`'/data/hermes-agent'`:     "/data/hermes-agent",
		`"/data/it's"`:             "/data/it's",
		`'/data/it\'s "x"'`:        `/data/it's "x"`,
		`'/data/caf\xe9'`:          "/data/café",
		`'/data/中\U0001f600'`:      "/data/中😀",
		`'/data/back\\slash'`:      `/data/back\slash`,
		`'/data/a\tb\nc\rd'`:       "/data/a\tb\nc\rd",
		`'/data/../hermes-agent/'`: "/hermes-agent",
	} {
		bootstrap := "import sys\nsys.path.insert(0, " + literal + ")\nmain()\n"
		report, err := json.Marshal([]string{"/store/python3", "-I", "-c", bootstrap, "--version"})
		if err != nil {
			t.Fatal(err)
		}
		command, err := parseRuntimeCommand(report)
		if err != nil || command.checkout != checkout || !slices.Equal(command.arguments, []string{"-I", "-c", bootstrap, "--version"}) {
			t.Fatalf("%s: command = %#v, %v; want the checkout %q", literal, command, err, checkout)
		}
	}
}

func TestParseRuntimeCommandRefusesWhatIsNotAHermesStartUp(t *testing.T) {
	for name, report := range map[string]string{
		"not JSON":             `Hermes Agent v0.23.5`,
		"not strings":          `["/py", "-I", "-c", 3]`,
		"too short":            `["/py", "-I", "-c"]`,
		"not isolated":         `["/py", "-E", "-c", "import sys\nsys.path.insert(0, '/data/hermes-agent')"]`,
		"not a program string": `["/py", "-I", "-m", "hermes_cli"]`,
		"no checkout":          `["/py", "-I", "-c", "print(1)"]`,
		"relative checkout":    `["/py", "-I", "-c", "import sys\nsys.path.insert(0, 'hermes-agent')"]`,
		"unknown escape":       `["/py", "-I", "-c", "import sys\nsys.path.insert(0, '/data/\\q')"]`,
		"broken code point":    `["/py", "-I", "-c", "import sys\nsys.path.insert(0, '/data/\\xZZ')"]`,
		"short code point":     `["/py", "-I", "-c", "import sys\nsys.path.insert(0, '/data/\\x4')"]`,
		"signed code point":    `["/py", "-I", "-c", "import sys\nsys.path.insert(0, '/data/\\x+1')"]`,
	} {
		if command, err := parseRuntimeCommand([]byte(report)); !errors.Is(err, errNoRuntimeCommand) {
			t.Fatalf("%s: command = %#v, %v; want a refusal", name, command, err)
		}
	}
}

func TestSelectedGenerationFollowsTheInstallationRecords(t *testing.T) {
	root := t.TempDir()
	checkout := installedHermes(t, root)
	generation, venv, err := selectedGeneration(root, checkout)
	want, _ := filepath.EvalSymlinks(filepath.Join(root, "installs", fixtureInstall, "environments", "gen-1"))
	if err != nil || generation != want || venv != "venv" {
		t.Fatalf("selected generation = %q, %q, %v; want %q", generation, venv, err, want)
	}
	// A record with a byte-order mark and the configured home without
	// installation records: the journey's isolated home keeps none, so the
	// checkout's own data root holds them.
	record := filepath.Join(root, "installs", fixtureInstall, "inputs", ".project-root")
	if err := os.WriteFile(record, []byte("\uFEFF"+checkout+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if generation, _, err := selectedGeneration(t.TempDir(), checkout); err != nil || generation != want {
		t.Fatalf("selected generation from the checkout's data root = %q, %v", generation, err)
	}
}

func TestSelectedGenerationRefusesMissingOrForeignSelections(t *testing.T) {
	for _, test := range []struct {
		name, want string
		breakIt    func(t *testing.T, root, install string)
	}{
		{"unrecorded checkout", "no Hermes installation records the installed checkout", func(t *testing.T, _, install string) {
			removeFixture(t, filepath.Join(install, "inputs", ".project-root"))
		}},
		{"unreadable records", "cannot read the installed Hermes dependency state", func(t *testing.T, root, _ string) {
			removeFixture(t, filepath.Join(root, "installs"))
			if err := os.WriteFile(filepath.Join(root, "installs"), nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{"missing checkout", "cannot resolve the installed Hermes checkout", func(t *testing.T, root, _ string) {
			removeFixture(t, filepath.Join(root, "hermes-agent"))
		}},
		{"no facts", "records no dependency environment", func(t *testing.T, _, install string) {
			removeFixture(t, filepath.Join(install, "facts.json"))
		}},
		{"no selection", "records no dependency environment", func(t *testing.T, _, install string) {
			writeFacts(t, install, "")
		}},
		{"missing environment", "is missing", func(t *testing.T, _, install string) {
			removeFixture(t, filepath.Join(install, "environments", "gen-1", "venv"))
		}},
		{"foreign environment", "lies outside its installation", func(t *testing.T, root, install string) {
			foreign := filepath.Join(root, "elsewhere", "gen-1", "venv")
			if err := os.MkdirAll(foreign, 0o700); err != nil {
				t.Fatal(err)
			}
			writeFacts(t, install, foreign)
		}},
		{"incomplete environment", "is incomplete", func(t *testing.T, _, install string) {
			removeFixture(t, filepath.Join(install, "environments", "gen-1", "venv", "pyvenv.cfg"))
		}},
		{"two installations", "more than one Hermes installation records", func(t *testing.T, root, install string) {
			record, err := os.ReadFile(filepath.Join(install, "inputs", ".project-root"))
			if err != nil {
				t.Fatal(err)
			}
			second := filepath.Join(root, "installs", "fedcba9876543210", "inputs", ".project-root")
			if err := os.MkdirAll(filepath.Dir(second), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(second, record, 0o600); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			checkout := installedHermes(t, root)
			test.breakIt(t, root, filepath.Join(root, "installs", fixtureInstall))
			if _, _, err := selectedGeneration(root, checkout); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("selection refusal = %v, want %q", err, test.want)
			}
		})
	}
}

func removeFixture(t *testing.T, path string) {
	t.Helper()
	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
}

// A home is the named install-state folder and a copy of the selected
// generation: it adds no link of its own into any data root, the probe starts
// on the copy's interpreter with the launcher's own command, and removing the
// home leaves the native data root as it was.
func TestVerificationHomeRunsACopyOfTheSelectedEnvironment(t *testing.T) {
	root, temporary := t.TempDir(), t.TempDir()
	t.Setenv("TMPDIR", temporary)
	checkout := installedHermes(t, root)
	before := nativeTree(t, root)
	program := filepath.Join(checkout, ".hermes", "bin", "hermes")
	runner := launcherRunner(checkout)
	home, err := CreateVerificationHome(t.Context(), runner, filepath.Join(root, "config.yaml"), program, []string{"PATH=/usr/bin", "HERMES_INSTALL_STATE_DIR=/parent/state"})
	if err != nil {
		t.Fatal(err)
	}
	query := runner.plans[0]
	if len(runner.plans) != 1 || !launcherQuery(query) || query.Executable != program || query.Directory != home.Path ||
		!slices.Equal(query.Env, append([]string{"PATH=/usr/bin"}, home.Variables()...)) {
		t.Fatalf("launcher query = %#v", runner.plans)
	}
	if entries, err := os.ReadDir(filepath.Join(home.Path, "install-state")); err != nil || len(entries) != 0 {
		t.Fatalf("named install-state folder = %v, %v", entries, err)
	}
	if !slices.Contains(home.Variables(), "HERMES_INSTALL_STATE_DIR="+filepath.Join(home.Path, "install-state")) {
		t.Fatalf("home variables = %q", home.Variables())
	}
	copied := filepath.Join(home.Path, "aigw-environment")
	executable, arguments := home.Command("--version")
	if executable != filepath.Join(copied, "venv", "bin", "python") || !slices.Equal(arguments[:2], []string{"-I", "-c"}) ||
		!strings.Contains(arguments[2], checkout) || !slices.Equal(arguments[3:], []string{"--version"}) {
		t.Fatalf("probe command = %q %q", executable, arguments)
	}
	generation := filepath.Join(root, "installs", fixtureInstall, "environments", "gen-1")
	source := nativeTree(t, generation)
	if cloned := nativeTree(t, copied); len(cloned) != len(source) {
		t.Fatalf("copy holds %d entries, the selected generation %d", len(cloned), len(source))
	}
	requireNoLinkOfItsOwn(t, home.Path, copied, generation)
	if err := home.Remove(); err != nil {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(temporary); err != nil || len(entries) != 0 {
		t.Fatalf("removed home left %v, %v", entries, err)
	}
	requireUnchangedTree(t, root, before)
}

// requireNoLinkOfItsOwn requires every link in home to be one that the copy
// carries from the selected generation, with the same target.
func requireNoLinkOfItsOwn(t *testing.T, home, copied, generation string) {
	t.Helper()
	links := 0
	err := filepath.WalkDir(home, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.Type()&fs.ModeSymlink == 0 {
			return err
		}
		links++
		relative, err := filepath.Rel(copied, path)
		if err != nil || strings.HasPrefix(relative, "..") {
			t.Errorf("home links %s outside its copy", path)
			return nil
		}
		target, _ := os.Readlink(path)
		if original, err := os.Readlink(filepath.Join(generation, relative)); err != nil || original != target {
			t.Errorf("link %s -> %s is not the selected environment's own", relative, target)
		}
		return nil
	})
	if err != nil || links != 2 {
		t.Fatalf("home holds %d links: %v", links, err)
	}
}

// Every refusal comes before Hermes starts: at most the launcher's report has
// run, and the temporary home is gone.
func TestVerificationHomeRefusesBeforeHermesStarts(t *testing.T) {
	for _, test := range []struct {
		name, want string
		prepare    func(t *testing.T, root, checkout string, runner *captureAdapterRunner)
	}{
		{"launcher fails", "did not report a start-up command", func(_ *testing.T, _, _ string, runner *captureAdapterRunner) {
			runner.err = os.ErrPermission
		}},
		{"launcher reports another command", "did not report a start-up command", func(_ *testing.T, _, _ string, runner *captureAdapterRunner) {
			runner.outputs[0] = []byte(`["/py", "-I", "-c", "print(1)"]`)
		}},
		{"release before the named folder", "update Hermes", func(t *testing.T, _, checkout string, _ *captureAdapterRunner) {
			if err := os.WriteFile(filepath.Join(checkout, "install-stamp.json"), []byte(`{"baseVersion": "0.23.4"}`), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{"no install stamp", "update Hermes", func(t *testing.T, _, checkout string, _ *captureAdapterRunner) {
			removeFixture(t, filepath.Join(checkout, "install-stamp.json"))
		}},
		{"no selection", "hermes pm repair", func(t *testing.T, root, _ string, _ *captureAdapterRunner) {
			removeFixture(t, filepath.Join(root, "installs", fixtureInstall, "facts.json"))
		}},
		{"uncopyable environment", "cannot copy the dependency environment", func(t *testing.T, root, _ string, _ *captureAdapterRunner) {
			private := filepath.Join(root, "installs", fixtureInstall, "environments", "gen-1", "venv", "private")
			if err := os.WriteFile(private, nil, 0o000); err != nil {
				t.Fatal(err)
			}
			if os.Geteuid() == 0 {
				t.Skip("the superuser reads files without permission")
			}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			root, temporary := t.TempDir(), t.TempDir()
			t.Setenv("TMPDIR", temporary)
			checkout := installedHermes(t, root)
			runner := launcherRunner(checkout)
			test.prepare(t, root, checkout, runner)
			before := nativeTree(t, root)
			home, err := CreateVerificationHome(t.Context(), runner, filepath.Join(root, "config.yaml"), "/installed/hermes", nil)
			if err == nil || !strings.Contains(err.Error(), test.want) || home.Path != "" || runner.calls != 1 {
				t.Fatalf("refusal = %#v, %v after %d calls; want %q", home, err, runner.calls, test.want)
			}
			if entries, err := os.ReadDir(temporary); err != nil || len(entries) != 0 {
				t.Fatalf("refused home left %v, %v", entries, err)
			}
			requireUnchangedTree(t, root, before)
		})
	}
}

// A launcher that does not answer within the probe's bound is reported as such.
func TestVerificationHomeNamesALauncherThatTimedOut(t *testing.T) {
	root := t.TempDir()
	checkout := installedHermes(t, root)
	runner := launcherRunner(checkout)
	runner.err = context.DeadlineExceeded
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := CreateVerificationHome(ctx, runner, filepath.Join(root, "config.yaml"), "/installed/hermes", nil)
	if !errors.Is(err, errNoRuntimeCommand) || !errors.Is(err, context.Canceled) {
		t.Fatalf("interrupted launcher report = %v", err)
	}
}

// The install stamp decides whether the installed Hermes honours a named
// install-state folder: release 0.23.5 or later, written as Hermes writes it.
func TestRequireNamedInstallStateReadsTheInstallStamp(t *testing.T) {
	for stamp, admitted := range map[string]bool{
		`{"baseVersion": "0.23.5"}`:            true,
		`{"baseVersion": "0.24.0"}`:            true,
		`{"baseVersion": "1.0.0"}`:             true,
		"\uFEFF" + `{"baseVersion": "0.23.5"}`: true,
		`{"baseVersion": "0.23.4"}`:            false,
		`{"baseVersion": "0.23.5rc1"}`:         false,
		`{"baseVersion": ""}`:                  false,
		`{"commit": "a428f534"}`:               false,
		`not JSON`:                             false,
	} {
		checkout := t.TempDir()
		if err := os.WriteFile(filepath.Join(checkout, "install-stamp.json"), []byte(stamp), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := requireNamedInstallState(checkout); (err == nil) != admitted || (err != nil && !errors.Is(err, errUnsupportedHermes)) {
			t.Errorf("stamp %q: %v, want admitted %t", stamp, err, admitted)
		}
	}
}

// A copy that outlives the bound of building the home is reported as a copy
// that did not finish, with the bound's own error.
func TestVerificationHomeNamesACopyThatOutlivedItsBound(t *testing.T) {
	root, temporary := t.TempDir(), t.TempDir()
	t.Setenv("TMPDIR", temporary)
	checkout := installedHermes(t, root)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := CreateVerificationHome(ctx, launcherRunner(checkout), filepath.Join(root, "config.yaml"), "/installed/hermes", nil)
	if err == nil || !strings.Contains(err.Error(), "cannot copy the dependency environment") || !errors.Is(err, context.Canceled) {
		t.Fatalf("copy past its bound = %v", err)
	}
	if entries, err := os.ReadDir(temporary); err != nil || len(entries) != 0 {
		t.Fatalf("refused home left %v, %v", entries, err)
	}
}
