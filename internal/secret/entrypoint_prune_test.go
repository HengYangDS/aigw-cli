package secret

import (
	"aigw-cli/internal/platform"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// installedReader writes a source file and installs its versioned reader at
// data/credential/<digest>/aigw, returning the reader path and its digest.
func installedReader(t *testing.T, root, data, version string) (string, string) {
	t.Helper()
	source := filepath.Join(root, "source-"+version)
	if err := os.WriteFile(source, []byte(version), 0o700); err != nil {
		t.Fatal(err)
	}
	path, err := VersionedEntrypointPath(data, source, "aigw")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := EnsureEntrypoint(source, path); err != nil {
		t.Fatal(err)
	}
	return path, filepath.Base(filepath.Dir(path))
}

func keptPaths(kept []KeptEntrypoint) []string {
	paths := make([]string, 0, len(kept))
	for _, entry := range kept {
		paths = append(paths, entry.Path)
	}
	return paths
}

// pruneFixture is two owned reader pairs and five entries that are not
// proven pairs: a foreign file and folder, a digest folder with an extra file,
// a drifted receipt, and a reader with a mode AIGW does not install.
type pruneFixture struct {
	namespace                 string
	first, second             string
	firstDigest, secondDigest string
	foreign                   []string
}

func writeFixtureFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func makeFixtureFolder(t *testing.T, path string) {
	t.Helper()
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
}

func newPruneFixture(t *testing.T) pruneFixture {
	t.Helper()
	root := t.TempDir()
	data := filepath.Join(root, "data")
	var f pruneFixture
	f.first, f.firstDigest = installedReader(t, root, data, "first-version")
	f.second, f.secondDigest = installedReader(t, root, data, "second-version")
	f.namespace = filepath.Dir(filepath.Dir(f.first))

	foreignFile := filepath.Join(f.namespace, "notes.txt")
	makeFixtureFolder(t, filepath.Join(f.namespace, "other"))
	extra := filepath.Join(f.namespace, hex.EncodeToString(bytes.Repeat([]byte{1}, sha256.Size)))
	makeFixtureFolder(t, extra)
	drifted := filepath.Join(f.namespace, hex.EncodeToString(bytes.Repeat([]byte{2}, sha256.Size)))
	makeFixtureFolder(t, drifted)
	permissive := filepath.Join(f.namespace, hex.EncodeToString(bytes.Repeat([]byte{3}, sha256.Size)))
	makeFixtureFolder(t, permissive)
	writeFixtureFile(t, foreignFile, "mine", 0o600)
	writeFixtureFile(t, filepath.Join(extra, "aigw"), "x", 0o700)
	writeFixtureFile(t, filepath.Join(extra, "aigw.sha256"), filepath.Base(extra)+"\n", 0o600)
	writeFixtureFile(t, filepath.Join(extra, "extra"), "y", 0o600)
	writeFixtureFile(t, filepath.Join(drifted, "aigw"), "other", 0o700)
	writeFixtureFile(t, filepath.Join(drifted, "aigw.sha256"), filepath.Base(drifted)+"\n", 0o600)
	receipt := sha256.Sum256([]byte("z"))
	writeFixtureFile(t, filepath.Join(permissive, "aigw"), "z", 0o600)
	writeFixtureFile(t, filepath.Join(permissive, "aigw.sha256"), hex.EncodeToString(receipt[:])+"\n", 0o600)
	f.foreign = []string{foreignFile, filepath.Join(f.namespace, "other"), extra, drifted, permissive}
	return f
}

// ownedBytes is the size of the two owned reader pairs that prune removes.
func (f pruneFixture) ownedBytes(t *testing.T) int64 {
	t.Helper()
	var total int64
	for _, digest := range []string{f.firstDigest, f.secondDigest} {
		for _, name := range []string{"aigw", "aigw.sha256"} {
			info, err := os.Stat(filepath.Join(f.namespace, digest, name))
			if err != nil {
				t.Fatal(err)
			}
			total += info.Size()
		}
	}
	return total
}

func TestPruneEntrypointsRemovesOwnedPairsAndKeepsForeignEntries(t *testing.T) {
	f := newPruneFixture(t)
	scanned, err := ScanEntrypoints(f.second)
	if err != nil {
		t.Fatal(err)
	}
	if scanned.Namespace != f.namespace || len(scanned.Removed) != 2 || len(scanned.Kept) != 5 {
		t.Fatalf("scan = %+v; want namespace %s, 2 removed and 5 kept", scanned, f.namespace)
	}
	removedPaths := []string{scanned.Removed[0].Path, scanned.Removed[1].Path}
	if !slices.Contains(removedPaths, f.first) || !slices.Contains(removedPaths, f.second) {
		t.Fatalf("scan removed paths = %v; want %s and %s", removedPaths, f.first, f.second)
	}
	for _, kept := range f.foreign {
		if !slices.Contains(keptPaths(scanned.Kept), kept) {
			t.Fatalf("scan kept %v; want %s", keptPaths(scanned.Kept), kept)
		}
	}
	if _, err := os.Stat(f.first); err != nil {
		t.Fatalf("scan changed the reader: %v", err)
	}
	extra := filepath.Join(f.namespace, hex.EncodeToString(bytes.Repeat([]byte{1}, sha256.Size)))
	if want := int64(len("x") + len("y") + len(filepath.Base(extra)) + 1); !slices.ContainsFunc(scanned.Kept, func(entry KeptEntrypoint) bool {
		return entry.Path == extra && entry.Size == want
	}) {
		t.Fatalf("scan kept %+v; want the folder %s with its regular files' %d bytes", scanned.Kept, extra, want)
	}

	wantBytes := f.ownedBytes(t)
	pruned, err := PruneEntrypoints(f.second)
	if err != nil {
		t.Fatal(err)
	}
	if len(pruned.Removed) != 2 || pruned.Bytes() != wantBytes {
		t.Fatalf("prune removed %d pairs (%d bytes); want 2 pairs (%d bytes)", len(pruned.Removed), pruned.Bytes(), wantBytes)
	}
	for _, folder := range []string{filepath.Dir(f.first), filepath.Dir(f.second)} {
		if _, err := os.Lstat(folder); !os.IsNotExist(err) {
			t.Fatalf("owned reader folder %s remains: %v", folder, err)
		}
	}
	for _, kept := range f.foreign {
		if _, err := os.Lstat(kept); err != nil {
			t.Fatalf("prune removed %s: %v", kept, err)
		}
	}
	if len(pruned.Kept) != 5 {
		t.Fatalf("prune kept %v; want 5 entries", keptPaths(pruned.Kept))
	}
	again, err := PruneEntrypoints(f.second)
	if err != nil || len(again.Removed) != 0 {
		t.Fatalf("second prune = %+v, %v; want nothing removed", again, err)
	}
}

func TestPruneEntrypointsRemovesEmptyNamespaceAndSkipsAbsent(t *testing.T) {
	root := t.TempDir()
	data := filepath.Join(root, "data")
	reader, _ := installedReader(t, root, data, "only-version")
	namespace := filepath.Dir(filepath.Dir(reader))
	pruned, err := PruneEntrypoints(reader)
	if err != nil {
		t.Fatal(err)
	}
	if len(pruned.Removed) != 1 || len(pruned.Kept) != 0 {
		t.Fatalf("prune = %+v; want one removed and nothing kept", pruned)
	}
	if _, err := os.Lstat(namespace); !os.IsNotExist(err) {
		t.Fatalf("empty credential folder remains: %v", err)
	}

	absent := filepath.Join(root, "absent", "credential", hex.EncodeToString(bytes.Repeat([]byte{4}, sha256.Size)), "aigw")
	scanned, err := ScanEntrypoints(absent)
	if err != nil || len(scanned.Removed) != 0 || len(scanned.Kept) != 0 || scanned.Namespace != filepath.Dir(filepath.Dir(absent)) {
		t.Fatalf("scan of absent namespace = %+v, %v", scanned, err)
	}
	pruned, err = PruneEntrypoints(absent)
	if err != nil || len(pruned.Removed) != 0 {
		t.Fatalf("prune of absent namespace = %+v, %v", pruned, err)
	}
	if _, err := os.Lstat(filepath.Dir(filepath.Dir(absent))); !os.IsNotExist(err) {
		t.Fatalf("scan or prune created the absent namespace: %v", err)
	}
}

func TestEntrypointPruneRejectsUnversionedPath(t *testing.T) {
	legacy := filepath.Join(t.TempDir(), "data", "credential", "aigw")
	for _, current := range []string{legacy, ""} {
		if _, err := ScanEntrypoints(current); err == nil || err.Error() != "credential reader path is not versioned" {
			t.Fatalf("ScanEntrypoints(%q) error = %v", current, err)
		}
		if _, err := PruneEntrypoints(current); err == nil || err.Error() != "credential reader path is not versioned" {
			t.Fatalf("PruneEntrypoints(%q) error = %v", current, err)
		}
	}
}

func TestPruneEntrypointsKeepsPairWhoseRemovalFails(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory write permissions")
	}
	root := t.TempDir()
	data := filepath.Join(root, "data")
	reader, _ := installedReader(t, root, data, "locked")
	directory := filepath.Dir(reader)
	if err := os.Chmod(directory, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(directory, 0o700) })
	pruned, err := PruneEntrypoints(reader)
	if err == nil {
		t.Fatal("prune reported success after it could not remove the reader")
	}
	if len(pruned.Removed) != 0 || len(pruned.Kept) != 1 || pruned.Kept[0].Path != directory {
		t.Fatalf("prune = %+v; want the locked folder kept", pruned)
	}
	if _, statErr := os.Lstat(reader); statErr != nil {
		t.Fatalf("failed removal lost the reader: %v", statErr)
	}
}

// removeRetiredReader reads the pair anew before it removes anything: a pair
// whose files no longer satisfy the ownership rules stays in place.
func TestRemoveRetiredReaderRefusesAChangedPair(t *testing.T) {
	root := t.TempDir()
	data := filepath.Join(root, "data")
	reader, _ := installedReader(t, root, data, "changed")
	if err := os.Chmod(reader, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := removeRetiredReader(reader); err == nil {
		t.Fatal("removed a reader whose mode changed")
	}
	for _, path := range []string{reader, reader + ".sha256", filepath.Dir(reader)} {
		if _, err := os.Lstat(path); err != nil {
			t.Fatalf("the refusal removed %s: %v", path, err)
		}
	}
}

// A scan or prune that refuses the namespace still names the folder it read,
// so the command that reports the failure can name where the entries are.
func TestScanEntrypointsReportsItsNamespaceOnFailure(t *testing.T) {
	f := newPruneFixture(t)
	if err := os.Chmod(f.namespace, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(f.namespace, 0o700) })
	scanned, err := ScanEntrypoints(f.second)
	if err == nil || scanned.Namespace != f.namespace {
		t.Fatalf("scan = %+v, %v; want namespace %s beside the failure", scanned, err, f.namespace)
	}
	pruned, err := PruneEntrypoints(f.second)
	if err == nil || pruned.Namespace != f.namespace {
		t.Fatalf("prune = %+v, %v; want namespace %s beside the failure", pruned, err, f.namespace)
	}
	if _, err := os.Stat(f.first); err != nil {
		t.Fatalf("a refused scan removed a reader: %v", err)
	}
}

// A committed binary removal leaves the pair gone before its folder flush
// failed; the now-empty reader folder still goes and the failure is reported.
func TestPruneEntrypointsRemovesTheFolderAfterACommittedRemoval(t *testing.T) {
	root := t.TempDir()
	data := filepath.Join(root, "data")
	reader, _ := installedReader(t, root, data, "committed")
	original := removeFileIfUnchanged
	t.Cleanup(func() { removeFileIfUnchanged = original })
	removeFileIfUnchanged = func(path string, before platform.FileSnapshot) (platform.FileSnapshot, error) {
		post, err := original(path, before)
		if err == nil && path == reader {
			return post, fmt.Errorf("flush folder: %w", platform.ErrCommitted)
		}
		return post, err
	}
	pruned, err := PruneEntrypoints(reader)
	if !errors.Is(err, platform.ErrCommitted) {
		t.Fatalf("PruneEntrypoints() error = %v, want a committed failure", err)
	}
	if len(pruned.Removed) != 0 {
		t.Fatalf("prune reported removed %+v after a committed failure", pruned.Removed)
	}
	if _, statErr := os.Lstat(filepath.Dir(reader)); !os.IsNotExist(statErr) {
		t.Fatalf("reader folder remains after a committed removal: %v", statErr)
	}
}
