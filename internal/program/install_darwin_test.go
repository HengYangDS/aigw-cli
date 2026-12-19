//go:build darwin

package program

import (
	"aigw-cli/internal/platform/process"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestInstallationObservationSeparatesCommandAndPayload(t *testing.T) {
	root := t.TempDir()
	payload, command := filepath.Join(root, "payload"), filepath.Join(root, "aigw")
	if err := os.WriteFile(payload, []byte("program"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(payload, command); err != nil {
		t.Fatal(err)
	}
	result, err := InspectInstallation(command, "test")
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := filepath.EvalSymlinks(payload)
	if err != nil {
		t.Fatal(err)
	}
	if result.CommandPath != command || result.Payload.Path != resolved {
		t.Fatalf("command and payload were conflated: %+v", result)
	}
	if err := os.Symlink(filepath.Join(root, "missing"), mustRollbackPath(t, command)); err != nil {
		t.Fatal(err)
	}
	if _, err := InspectInstallation(command, "test"); err == nil || !strings.Contains(err.Error(), "retained portable program") {
		t.Fatalf("broken retained link accepted as absent: %v", err)
	}
}

func makeImmutable(t *testing.T, path string) {
	t.Helper()
	if err := unix.Chflags(path, unix.UF_IMMUTABLE); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = unix.Chflags(path, 0) })
}

func TestUpdatePreservesDownloadAndWorkspaceCleanupFailures(t *testing.T) {
	root := t.TempDir()
	t.Setenv("TMPDIR", root)
	failure := errors.New("interrupted asset download")
	u := Updater{
		GOOS: "darwin", GOARCH: "arm64", Executable: filepath.Join(root, "aigw"),
		HTTPClient: &http.Client{Transport: githubRoundTripFunc(func(*http.Request) (*http.Response, error) {
			entries, err := os.ReadDir(root)
			if err != nil || len(entries) != 1 {
				t.Fatalf("expected one owned update workspace: %v, %v", entries, err)
			}
			directory := filepath.Join(root, entries[0].Name())
			makeImmutable(t, directory)
			return nil, failure
		})},
	}
	releases := []resolvedRelease{{Source: ReleaseSource{Provider: ReleaseProviderGitHub, Origin: "https://github.test", Repository: "team/product"}, Tag: "v1.0.0"}}
	_, err := u.updateFromResolvedPeers(t.Context(), releases, "0.1.0")
	if !errors.Is(err, failure) || !errors.Is(err, unix.EPERM) {
		t.Fatalf("update discarded download or cleanup failure: %v", err)
	}
}

func TestReplacePortableBinaryPropagatesWriteFailure(t *testing.T) {
	directory := t.TempDir()
	executable := filepath.Join(directory, "aigw")
	if err := os.WriteFile(executable, []byte("old-binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	makeImmutable(t, executable)
	u := Updater{Executable: executable, Runner: &recordingRunner{output: []byte("aigw version 1.2.3\n")}}
	if activated, err := u.replacePortableBinary(t.Context(), []byte("new-binary")); err == nil || activated || !strings.Contains(err.Error(), "replace AIGW executable") {
		t.Fatalf("error = %v", err)
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if !slices.Equal(names, []string{"aigw"}) {
		t.Fatalf("failed replacement retained staging: %v", names)
	}
}

func TestProgramTransitionsReportActivationWhenReplacementCleanupFails(t *testing.T) {
	for _, mode := range []string{"candidate", "rollback"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			executable := filepath.Join(root, "aigw")
			for path, data := range map[string]string{executable: "current", mustRollbackPath(t, executable): "previous"} {
				if err := os.WriteFile(path, []byte(data), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			archive := filepath.Join(t.TempDir(), "aigw_1.0.0_darwin_arm64.tar.gz")
			archiveData := tarGzForTest(t, "aigw_1.0.0_darwin_arm64/aigw", []byte("candidate"))
			for path, data := range map[string][]byte{
				archive: archiveData,
				filepath.Join(filepath.Dir(archive), "checksums.txt"): []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256(archiveData), filepath.Base(archive))),
			} {
				if err := os.WriteFile(path, data, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			identity, err := exec.CommandContext(t.Context(), "id", "-un").Output()
			if err != nil {
				t.Fatal(err)
			}
			acl := "user:" + strings.TrimSpace(string(identity)) + " deny delete,directory_inherit,only_inherit"
			t.Cleanup(func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				if output, err := exec.CommandContext(ctx, "chmod", "-RN", root).CombinedOutput(); err != nil {
					t.Errorf("reclaim owned cleanup fault: %s: %v", output, err)
				}
			})
			u := Updater{Executable: executable, GOOS: "darwin", GOARCH: "arm64", Runner: &recordingRunner{inspect: func(process.Plan) ([]byte, error) {
				if output, err := exec.CommandContext(t.Context(), "chmod", "+a", acl, root).CombinedOutput(); err != nil {
					t.Fatalf("prepare owned replacement cleanup fault: %s: %v", output, err)
				}
				return []byte("aigw version 1.0.0\n"), nil
			}}}
			var result Transition
			want := "candidate"
			if mode == "rollback" {
				want = "previous"
				result, err = u.Rollback(t.Context(), nil)
			} else {
				result, err = u.UpdateCandidate(t.Context(), "0.1.0", CandidateArchive{ArchivePath: archive, ChecksumsPath: filepath.Join(filepath.Dir(archive), "checksums.txt")})
			}
			if program, readErr := os.ReadFile(executable); readErr != nil || string(program) != want {
				t.Fatalf("replacement did not activate: program=%q error=%v", program, readErr)
			}
			if !errors.Is(err, os.ErrPermission) || result.State == "" {
				t.Fatalf("replacement committed but its result was lost: result=%+v error=%v", result, err)
			}
		})
	}
}

func TestRollbackPropagatesRestoreWriteFailure(t *testing.T) {
	directory := t.TempDir()
	executable := filepath.Join(directory, "aigw")
	if err := os.WriteFile(executable, []byte("current"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mustRollbackPath(t, executable), []byte("previous"), 0o755); err != nil {
		t.Fatal(err)
	}
	makeImmutable(t, executable)
	u := Updater{Executable: executable, Runner: &recordingRunner{output: []byte("aigw version 1.2.3\n")}}
	if _, err := u.Rollback(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "restore previous AIGW executable") {
		t.Fatalf("error = %v", err)
	}
}

func TestRollbackReportsBackupThatCannotBeReplaced(t *testing.T) {
	directory := t.TempDir()
	executable := filepath.Join(directory, "aigw")
	if err := os.WriteFile(executable, []byte("current"), 0o755); err != nil {
		t.Fatal(err)
	}
	backup := mustRollbackPath(t, executable)
	if err := os.WriteFile(backup, []byte("previous"), 0o755); err != nil {
		t.Fatal(err)
	}
	makeImmutable(t, backup)
	u := Updater{Executable: executable, Runner: &recordingRunner{output: []byte("aigw version 1.2.3\n")}}
	_, err := u.Rollback(context.Background(), nil)
	if err == nil || !strings.Contains(err.Error(), "replace AIGW executable") || !strings.Contains(err.Error(), "keep the replaced program") {
		t.Fatalf("error = %v", err)
	}
	got, readErr := os.ReadFile(executable)
	if readErr != nil || string(got) != "previous" {
		t.Fatalf("rollback did not activate the previous program: got=%q err=%v", got, readErr)
	}
	if data, readErr := os.ReadFile(backup + ".replaced"); readErr != nil || string(data) != "current" {
		t.Fatalf("replaced program was not kept: got=%q err=%v", data, readErr)
	}
}

func TestHomebrewOwnershipFollowsCommandAndParentLinks(t *testing.T) {
	root := t.TempDir()
	version := filepath.Join(root, "Caskroom", "aigw", "1.2.3")
	program := filepath.Join(version, "bin", "aigw")
	receipt := filepath.Join(root, "Caskroom", "aigw", ".metadata", "INSTALL_RECEIPT.json")
	for name, data := range map[string]string{program: "retained", receipt: `{"homebrew_version":"7.0.2","source":{"tap":"owner/tap"}}`} {
		if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	command, directory := filepath.Join(root, "aigw"), filepath.Join(root, "linked-bin")
	if err := os.Symlink(program, command); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Dir(program), directory); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{command, filepath.Join(directory, "new-program")} {
		if err := RequirePortableOwnership(target); err == nil || !strings.Contains(err.Error(), "Homebrew") {
			t.Fatalf("linked ownership = %v", err)
		}
	}
	data, err := os.ReadFile(program)
	if err != nil || string(data) != "retained" {
		t.Fatalf("program changed: %q, %v", data, err)
	}
}
