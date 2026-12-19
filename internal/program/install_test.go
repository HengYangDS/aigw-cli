package program

import (
	"aigw-cli/internal/platform"
	"aigw-cli/internal/platform/process"
	"archive/tar"
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestProgramReplacementKeepsReplacedProgramOnFailedBackup(t *testing.T) {
	for _, fail := range []string{"", "activation", "backup"} {
		t.Run("fail="+fail, func(t *testing.T) {
			root, calls, err := runProgramReplacement(t, fail)
			current, previous := filepath.Join(root, "current"), filepath.Join(root, "previous")
			switch fail {
			case "activation":
				if err == nil || !strings.Contains(err.Error(), "activation denied") {
					t.Fatalf("activation failure not reported: %v", err)
				}
				if !slices.Equal(calls, []string{"candidate->current"}) {
					t.Fatalf("replacement touched the backup before activation: %v", calls)
				}
				assertProgramFiles(t, map[string]string{current: "current", filepath.Join(root, "candidate"): "candidate", previous: "older"})
			case "backup":
				if err == nil || !strings.Contains(err.Error(), "backup denied") || !strings.Contains(err.Error(), previous+".replaced") {
					t.Fatalf("backup failure did not name the kept program: %v", err)
				}
				assertProgramFiles(t, map[string]string{current: "candidate", previous + ".replaced": "current", previous: "older"})
			default:
				if err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(calls, []string{"candidate->current", "previous.replaced->previous"}) {
					t.Fatalf("replacement order: %v", calls)
				}
				assertProgramFiles(t, map[string]string{current: "candidate", previous: "current"})
			}
		})
	}
}

func runProgramReplacement(t *testing.T, fail string) (string, []string, error) {
	t.Helper()
	root := t.TempDir()
	current, candidate, previous := filepath.Join(root, "current"), filepath.Join(root, "candidate"), filepath.Join(root, "previous")
	for path, content := range map[string]string{current: "current", candidate: "candidate", previous: "older"} {
		if err := os.WriteFile(path, []byte(content), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	activationErr, backupErr := errors.New("activation denied"), errors.New("backup denied")
	var calls []string
	err := commitProgramReplacement(candidate, current, previous, func(from, to string) error {
		calls = append(calls, filepath.Base(from)+"->"+filepath.Base(to))
		if fail == "activation" && from == candidate {
			return activationErr
		}
		if fail == "backup" && to == previous {
			return backupErr
		}
		return os.Rename(from, to)
	})
	return root, calls, err
}

func assertProgramFiles(t *testing.T, want map[string]string) {
	t.Helper()
	for path, content := range want {
		if data, err := os.ReadFile(path); err != nil || string(data) != content {
			t.Fatalf("%s=%q,%v want %q", path, data, err, content)
		}
	}
}

// A replacement after a failed backup rotation reuses the same staging path
// instead of failing on the copy that the failed rotation left behind.
func TestProgramReplacementRetriesAfterAFailedBackupRotation(t *testing.T) {
	root, _, err := runProgramReplacement(t, "backup")
	if err == nil || !strings.Contains(err.Error(), "backup denied") {
		t.Fatalf("first replacement = %v", err)
	}
	current, previous := filepath.Join(root, "current"), filepath.Join(root, "previous")
	next := filepath.Join(root, "next")
	if err := os.WriteFile(next, []byte("next"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := commitProgramReplacement(next, current, previous, os.Rename); err != nil {
		t.Fatalf("retry = %v", err)
	}
	assertProgramFiles(t, map[string]string{current: "next", previous: "candidate"})
	if _, err := os.Stat(previous + ".replaced"); !os.IsNotExist(err) {
		t.Fatalf("retry left the staged copy behind: %v", err)
	}
}

func TestReplacementPreservesForeignRollbackDirectory(t *testing.T) {
	root := t.TempDir()
	executable := filepath.Join(root, "aigw")
	if err := os.WriteFile(executable, []byte("current"), 0o700); err != nil {
		t.Fatal(err)
	}
	backup := mustRollbackPath(t, executable)
	if err := os.Mkdir(backup, 0o700); err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(backup, "foreign")
	if err := os.WriteFile(foreign, []byte("preserve"), 0o600); err != nil {
		t.Fatal(err)
	}
	if activated, err := (Updater{Executable: executable}).replacePortableBinary(t.Context(), []byte("next")); err == nil || activated {
		t.Fatal("replacement accepted a directory as its rollback file")
	}
	for path, want := range map[string]string{executable: "current", foreign: "preserve"} {
		if got, err := os.ReadFile(path); err != nil || string(got) != want {
			t.Fatalf("failed replacement changed %s: %q, %v", path, got, err)
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 2 {
		t.Fatalf("failed replacement retained staging: %v, %v", entries, err)
	}
}

func TestInstallPortableArchiveRequiresExistingInstallationDirectory(t *testing.T) {
	directory := t.TempDir()
	archiveName := "aigw_1.2.3_darwin_arm64.tar.gz"
	archivePath := filepath.Join(directory, archiveName)
	archive := tarGzForTest(t, "aigw_1.2.3_darwin_arm64/aigw", []byte("new-binary"))
	if err := os.WriteFile(archivePath, archive, 0o600); err != nil {
		t.Fatal(err)
	}
	sum := fileSHA256ForTest(t, archivePath)
	if err := os.WriteFile(filepath.Join(directory, "checksums.txt"), []byte(sum+"  "+archiveName+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	u := Updater{GOOS: "darwin", GOARCH: "arm64", Executable: filepath.Join(directory, "missing", "aigw")}
	if activated, err := u.installPortableArchive(t.Context(), archivePath, filepath.Join(directory, "checksums.txt"), "1.2.3"); err == nil || activated {
		t.Fatal("installPortableArchive accepted a missing executable directory")
	}
}

func TestRollbackRejectsEmptyExecutable(t *testing.T) {
	u := Updater{Executable: "  "}
	if _, err := u.Rollback(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "AIGW executable path is empty") {
		t.Fatalf("error = %v", err)
	}
}

func TestRollbackRejectsUnrunnablePredecessorWithoutReplacingPrograms(t *testing.T) {
	root := t.TempDir()
	current := filepath.Join(root, "aigw")
	previous := mustRollbackPath(t, current)
	for path, value := range map[string]string{current: "current-program", previous: "not an executable"} {
		if err := os.WriteFile(path, []byte(value), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := (Updater{Executable: current}).Rollback(t.Context(), nil); err == nil {
		t.Fatal("rollback activated an unverified predecessor")
	}
	for path, value := range map[string]string{current: "current-program", previous: "not an executable"} {
		if data, err := os.ReadFile(path); err != nil || string(data) != value {
			t.Fatalf("rollback changed %s: %q, %v", path, data, err)
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 2 {
		t.Fatalf("rollback retained staging: %v, %v", entries, err)
	}
}

func TestRollbackConfigurationVerdictsPreservePrograms(t *testing.T) {
	for _, test := range []struct {
		name       string
		given      string
		output     string
		failure    error
		compatible bool
	}{
		{name: "compatible", output: "version = 9\n\n[[providers]]\nid = 'team'\n", compatible: true},
		// A file restored from before an upgrade that moved the schema goes
		// back to the release that wrote it, which exports it in its schema.
		{name: "a restored earlier schema", given: "version = 8\n", output: "version = 8\n", compatible: true},
		{name: "an export in another schema than the file's", given: "version = 8\n", output: "version = 9\n"},
		{name: "a file without a version", given: "[clients]\n", output: "version = 9\n"},
		// A program of an earlier release reads no aigw.toml and exports its
		// own empty configuration in its own schema.
		{name: "an earlier schema", output: "version = 7\n"},
		{name: "failed export", failure: errors.New("export execution failed")},
		{name: "export deadline", failure: context.DeadlineExceeded},
		{name: "export permission", failure: &os.PathError{Op: "fork/exec", Path: "private-predecessor", Err: os.ErrPermission}},
		{name: "empty export"},
		{name: "invalid export", output: "not a configuration"},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			current := filepath.Join(root, "aigw")
			for path, value := range map[string]string{current: "current", mustRollbackPath(t, current): "previous"} {
				if err := os.WriteFile(path, []byte(value), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			runner := &recordingRunner{inspect: func(plan process.Plan) ([]byte, error) {
				if slices.Equal(plan.Args, []string{"--version"}) {
					return []byte("aigw version 0.1.0-rc.111\n"), nil
				}
				return []byte(test.output), test.failure
			}}
			given := cmp.Or(test.given, "version = 9\n")
			_, err := (Updater{Executable: current, Runner: runner}).Rollback(t.Context(), []byte(given))
			if test.compatible && err != nil || !test.compatible && err == nil {
				t.Fatalf("rollback admission: %v", err)
			}
			if test.failure != nil && (!errors.Is(err, test.failure) || errors.Is(err, ErrRollbackConfiguration)) {
				t.Fatalf("failed execution was classified as configuration incompatibility: %v", err)
			}
			if !test.compatible && test.failure == nil && !errors.Is(err, ErrRollbackConfiguration) {
				t.Fatalf("invalid successful export lost its configuration verdict: %v", err)
			}
			if len(runner.plans) != 2 {
				t.Fatalf("predecessor verification count = %d", len(runner.plans))
			}
			wantCurrent, wantPrevious := "current", "previous"
			if test.compatible {
				wantCurrent, wantPrevious = wantPrevious, wantCurrent
			}
			for path, want := range map[string]string{current: wantCurrent, mustRollbackPath(t, current): wantPrevious} {
				if data, err := os.ReadFile(path); err != nil || string(data) != want {
					t.Fatalf("program %s = %q, %v; want %q", path, data, err, want)
				}
			}
			if entries, err := os.ReadDir(root); err != nil || len(entries) != 2 {
				t.Fatalf("rollback retained temporary resources: %v, %v", entries, err)
			}
		})
	}
}

func TestRollbackVerificationReadsExactBytesWithoutHostCredentials(t *testing.T) {
	root := t.TempDir()
	config := []byte("version = 9\n# exact snapshot\n\n[[providers]]\nid = 'team'\n")
	t.Setenv("AIGW_TOKEN_TEAM", "ambient-secret")
	runner := &recordingRunner{inspect: func(plan process.Plan) ([]byte, error) {
		environment := map[string]string{}
		for _, entry := range plan.Env {
			name, value, _ := strings.Cut(entry, "=")
			environment[name] = value
		}
		if environment["AIGW_TOKEN_TEAM"] != "" || environment["AIGW_SECRET_BACKEND"] != "env" || environment["PATH"] != "" || environment["HOME"] != filepath.Join(filepath.Dir(plan.Executable), "home") {
			t.Fatal("predecessor inherited host credentials or client paths")
		}
		for _, goos := range []string{"darwin", "linux"} {
			configPath, err := platform.ConfigPathFor(goos, environment)
			if err != nil {
				t.Fatal(err)
			}
			if strings.HasPrefix(filepath.ToSlash(configPath), filepath.ToSlash(plan.Executable)+"/") {
				t.Fatalf("%s configuration directory collides with the staged program: %s", goos, configPath)
			}
		}
		if data, err := os.ReadFile(plan.Executable); err != nil || string(data) != "previous" {
			t.Fatalf("verified different predecessor bytes: %q, %v", data, err)
		}
		if slices.Equal(plan.Args, []string{"--version"}) {
			return []byte("aigw version 0.1.0-rc.111\n"), nil
		}
		if !slices.Equal(plan.Args, []string{"config", "export"}) {
			t.Fatalf("unexpected predecessor command: %v", plan.Args)
		}
		path, err := platform.ConfigPathFor(runtime.GOOS, environment)
		if err != nil {
			t.Fatal(err)
		}
		if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, config) {
			t.Fatalf("predecessor read different configuration: %q, %v", data, err)
		}
		return []byte("version = 9\n\n[[providers]]\nid = 'team'\n"), nil
	}}
	if _, err := (Updater{Executable: filepath.Join(root, "aigw"), Runner: runner}).verifyProgram(t.Context(), []byte("previous"), "", config); err != nil {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatalf("verification residue: %v, %v", entries, err)
	}
}

// A rollback that admitted the retained program but cannot activate it says
// so and keeps that program where it was. Here the installed program vanishes
// while the check runs.
func TestRollbackReportsAFailedActivationAndKeepsTheRetainedProgram(t *testing.T) {
	root := t.TempDir()
	current := filepath.Join(root, "aigw")
	for path, value := range map[string]string{current: "current", mustRollbackPath(t, current): "previous"} {
		if err := os.WriteFile(path, []byte(value), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	runner := &recordingRunner{inspect: func(process.Plan) ([]byte, error) {
		if err := os.Remove(current); err != nil {
			t.Fatal(err)
		}
		return []byte("aigw version 1.2.3\n"), nil
	}}
	result, err := (Updater{Executable: current, Runner: runner}).Rollback(t.Context(), nil)
	if err == nil || !strings.Contains(err.Error(), "restore previous AIGW executable") || result.State != "" {
		t.Fatalf("rollback = %+v, %v", result, err)
	}
	if data, err := os.ReadFile(mustRollbackPath(t, current)); err != nil || string(data) != "previous" {
		t.Fatalf("retained program = %q, %v", data, err)
	}
}

func TestRollbackRejectsMissingCurrentExecutable(t *testing.T) {
	directory := t.TempDir()
	executable := filepath.Join(directory, "missing")
	if err := os.WriteFile(mustRollbackPath(t, executable), []byte("previous-program"), 0o755); err != nil {
		t.Fatal(err)
	}
	u := Updater{Executable: executable}
	if _, err := u.Rollback(t.Context(), nil); err == nil || !strings.Contains(err.Error(), "inspect current AIGW executable") {
		t.Fatalf("error = %v", err)
	}
}

func TestRollbackRejectsUnreadableBackup(t *testing.T) {
	// A directory at the backup path is not a regular file.
	assertRollbackRefusesRetained(t, func(path string) error { return os.Mkdir(path, 0o700) })
}

// assertRollbackRefusesRetained places place's entry at the rollback path and
// checks that rollback refuses it before reading it.
func assertRollbackRefusesRetained(t *testing.T, place func(string) error) {
	t.Helper()
	executable := filepath.Join(t.TempDir(), "aigw")
	if err := os.WriteFile(executable, []byte("current"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := place(mustRollbackPath(t, executable)); err != nil {
		t.Fatal(err)
	}
	u := Updater{Executable: executable}
	if _, err := u.Rollback(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "read previous AIGW executable") || !strings.Contains(err.Error(), "not a regular file") {
		t.Fatalf("error = %v", err)
	}
}

// tarGzForTest builds the single executable used by installation tests.
func tarGzForTest(t *testing.T, name string, data []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	gz := gzip.NewWriter(&out)
	writer := tar.NewWriter(gz)
	err := writer.AddFS(fstest.MapFS{name: &fstest.MapFile{Data: data, Mode: 0o755}})
	if err := errors.Join(err, writer.Close(), gz.Close()); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestRollbackPathVariants(t *testing.T) {
	if got := mustRollbackPath(t, "/opt/aigw/aigw"); got != "/opt/aigw/.aigw.previous" {
		t.Fatalf("rollbackPath = %q", got)
	}
	if got := mustRollbackPath(t, "/opt//aigw/aigw"); got != "/opt//aigw/.aigw.previous" {
		t.Fatalf("rollbackPath = %q", got)
	}
	if _, err := RollbackPath("aigw"); err == nil || !strings.Contains(err.Error(), "has no folder") {
		t.Fatalf("a path without a folder = %v", err)
	}
}

func mustRollbackPath(t testing.TB, executable string) string {
	t.Helper()
	path, err := RollbackPath(executable)
	if err != nil {
		t.Fatalf("RollbackPath(%q): %v", executable, err)
	}
	return path
}

func TestReplacePortableBinaryPropagatesPreserveFailure(t *testing.T) {
	if activated, err := (Updater{Executable: filepath.Join(t.TempDir(), "missing")}).replacePortableBinary(t.Context(), []byte("data")); err == nil || activated {
		t.Fatal("replacePortableBinary accepted a missing executable")
	}
}

func TestInstallPortableArchiveRejectsChecksumMismatch(t *testing.T) {
	directory := t.TempDir()
	archiveName := "aigw_1.2.3_darwin_arm64.tar.gz"
	archivePath := filepath.Join(directory, archiveName)
	if err := os.WriteFile(archivePath, []byte("archive"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "checksums.txt"), []byte(strings.Repeat("0", 64)+"  "+archiveName+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	u := Updater{GOOS: "darwin", GOARCH: "arm64", Executable: filepath.Join(directory, "aigw")}
	if activated, err := u.installPortableArchive(t.Context(), archivePath, filepath.Join(directory, "checksums.txt"), "1.2.3"); err == nil || activated || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("error = %v", err)
	}
}

func fileSHA256ForTest(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func TestPortableInstallHelpersRejectEmptyTarget(t *testing.T) {
	if activated, err := (Updater{}).replacePortableBinary(t.Context(), []byte("binary")); err == nil || activated || !strings.Contains(err.Error(), "path is empty") {
		t.Fatalf("empty target error = %v", err)
	}
}
