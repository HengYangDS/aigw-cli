//go:build native_hermes

package hermes

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"aigw-cli/internal/adapter/hermes/hermestest"
	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/platform"
	"aigw-cli/internal/platform/process"
)

// The installed Hermes, whose generation HERMES_NATIVE_PYTHON belongs to, runs
// through a verification home built for a synthetic data root: a checkout
// cloned from the generation's workspace that holds every interrupted-update
// marker Hermes repairs at start, an installation whose records select a clone
// of the generation, and the launcher that Hermes's own code writes for that
// checkout. Hermes answers --version; the synthetic root, its markers
// included, and the operator's installation of the generation are unchanged.
func TestHermesNativeVerificationLeavesTheInstallUnchanged(t *testing.T) {
	_, python := nativeHermesExecutables(t)
	source := filepath.Dir(filepath.Dir(filepath.Dir(python)))
	operator := filepath.Dir(filepath.Dir(source))
	before := operatorInstall(t, operator, source)
	environment := []string{"HOME=" + t.TempDir(), "PATH=" + os.Getenv("PATH")}
	root, launcher := syntheticHermes(t, source, environment)
	state := nativeTree(t, root)
	ctx, cancel := context.WithTimeout(t.Context(), clientverification.ProtocolTimeout)
	defer cancel()
	home, err := CreateVerificationHome(ctx, process.Runner{}, filepath.Join(root, "config.yaml"), launcher, environment)
	if err != nil {
		t.Fatal(err)
	}
	executable, arguments := home.Command("--version")
	plan := process.Plan{Executable: executable, Directory: home.Path, Env: verificationEnvironment(environment, home.Variables()), Args: arguments}
	stdout, stderr, err := (process.Runner{}).RunCaptureStreams(ctx, plan)
	if removed := home.Remove(); removed != nil {
		t.Error(removed)
	}
	if err != nil || !strings.Contains(string(stdout), "Hermes Agent") {
		t.Fatalf("Hermes --version in the verification home: %v\n%s\n%s", err, stdout, stderr)
	}
	requireUnchangedTree(t, root, state)
	if after := operatorInstall(t, operator, source); !maps.Equal(after, before) {
		t.Fatalf("the operator's Hermes installation changed:\nbefore %v\nafter  %v", before, after)
	}
	version, _, _ := strings.Cut(string(stdout), "\n")
	t.Logf("measured %s on generation %s of %s", strings.TrimSpace(version), filepath.Base(source), operator)
}

// syntheticHermes lays out a Hermes data root from the installed generation
// source and returns the root and the launcher of its checkout. The checkout is
// a clone of the generation's workspace, the source the generation was built
// from, with the operator checkout's install stamp and Hermes's three repair
// markers; the installation, under the key Hermes derives from the checkout,
// records the checkout and selects a clone of the generation. The launcher is
// written by the checkout's own launcher code for the generation's base
// interpreter, as Hermes publishes its own.
func syntheticHermes(t *testing.T, source string, environment []string) (root, launcher string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	checkout := filepath.Join(root, "hermes-agent")
	digest := sha256.Sum256([]byte(checkout))
	install := filepath.Join(root, "installs", hex.EncodeToString(digest[:])[:16])
	generation := filepath.Join(install, "environments", filepath.Base(source))
	for from, to := range map[string]string{filepath.Join(source, "workspace"): checkout, source: generation} {
		if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := platform.CloneTree(t.Context(), from, to); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(install, "inputs"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "inputs", ".project-root"), []byte(checkout+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	hermestest.WriteFacts(t, install, filepath.Join(generation, "venv"))
	operatorCheckout, err := os.ReadFile(filepath.Join(filepath.Dir(filepath.Dir(source)), "inputs", ".project-root"))
	if err != nil {
		t.Fatal(err)
	}
	stamp, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(operatorCheckout)), "install-stamp.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(checkout, "install-stamp.json"), stamp, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{filepath.Join(checkout, ".update-incomplete"), filepath.Join(checkout, ".lazy-refresh-incomplete"), filepath.Join(install, ".repair-incomplete")} {
		if err := os.WriteFile(marker, []byte(`{"attempts": 0}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	store, err := filepath.EvalSymlinks(filepath.Join(source, "venv", "bin", "python"))
	if err != nil {
		t.Fatal(err)
	}
	launcher = filepath.Join(checkout, ".hermes", "bin", "hermes")
	if err := os.MkdirAll(filepath.Dir(launcher), 0o700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	mint := "import pathlib, sys\nsys.path.insert(0, sys.argv[1])\nfrom hermes_cli._launchers import _launcher_script, _write_shell\n" +
		"root = pathlib.Path(sys.argv[1])\nassert _write_shell(pathlib.Path(sys.argv[3]), [sys.argv[2], '-I', '-c', _launcher_script('hermes', root, None)])\n"
	if output, err := (process.Runner{}).RunCapture(ctx, process.Plan{Executable: store, Directory: root, Env: environment, Args: []string{"-I", "-c", mint, checkout, store, launcher}}); err != nil {
		t.Fatalf("write the synthetic checkout's launcher: %v\n%s", err, output)
	}
	return root, launcher
}

// operatorInstall reads what the operator's installation install holds of its
// selection: the selection record, its generations, the configuration of the
// generation source, and which repair markers its recorded checkout and the
// installation hold.
func operatorInstall(t *testing.T, install, source string) map[string]string {
	t.Helper()
	state := map[string]string{}
	for name, path := range map[string]string{"facts": filepath.Join(install, "facts.json"), "project": filepath.Join(install, "inputs", ".project-root"), "source": filepath.Join(source, "venv", "pyvenv.cfg")} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read the operator's Hermes %s: %v", name, err)
		}
		state[name] = string(data)
	}
	var generations []string
	entries, err := os.ReadDir(filepath.Join(install, "environments"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		generations = append(generations, entry.Name())
	}
	state["generations"] = strings.Join(slices.Sorted(slices.Values(generations)), " ")
	checkout := strings.TrimSpace(state["project"])
	for _, marker := range []string{filepath.Join(checkout, ".update-incomplete"), filepath.Join(checkout, ".lazy-refresh-incomplete"), filepath.Join(install, ".repair-incomplete")} {
		_, err := os.Stat(marker)
		state[marker] = strconv.FormatBool(err == nil)
	}
	return state
}
