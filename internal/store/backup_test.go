package store

import (
	"aigw-cli/internal/domain"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadBackupRoundTrips(t *testing.T) {
	path := filepath.Join(t.TempDir(), "aigw.toml")
	store := NewStore(path, testAdmission())
	if err := store.Save(convergenceConfig("old")); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(convergenceConfig("current")); err != nil {
		t.Fatal(err)
	}
	backup, err := store.LoadBackup()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := backup.Providers["old"]; !ok {
		t.Fatalf("backup config = %#v, want the previous version", backup)
	}
}

func TestLoadBackupSurfacesMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "aigw.toml")
	if _, err := NewStore(path, testAdmission()).LoadBackup(); err == nil || !strings.Contains(err.Error(), "read previous config backup") {
		t.Fatalf("missing backup error = %v", err)
	}
}

func convergenceConfig(id string) domain.Config {
	cfg := domain.NewConfig(testAdmission())
	cfg.Providers[id] = domain.Provider{Label: strings.ToUpper(id), Endpoints: domain.Endpoints{Responses: "https://" + id + ".test/v1"}}
	cfg.Models[domain.NewModelRef(id, id+"-model")] = testModel(strings.ToUpper(id), id, id+"-model", domain.ProtocolResponses)
	cfg.SetSelectedModel(ClientCodex, domain.NewModelRef(id, id+"-model"), "")
	cfg.SetClientActivation(ClientCodex, true, "", nil)
	return cfg
}

// A configuration that is a symbolic link is written through the file that it
// names, and its backup sits beside the path as given.
func TestSaveFollowsALinkAtTheConfigurationPath(t *testing.T) {
	home := t.TempDir()
	target := filepath.Join(home, "dotfiles", "aigw.toml")
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := NewStore(target, testAdmission()).Save(convergenceConfig("first")); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, "aigw.toml")
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	store := NewStore(path, testAdmission())
	if err := store.Save(convergenceConfig("second")); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the configuration link was replaced: %v, %v", info, err)
	}
	snapshot, err := store.CaptureSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	cfg, exists, err := snapshot.Configuration(testAdmission())
	if err != nil || !exists {
		t.Fatalf("configuration = %#v, %t, %v", cfg, exists, err)
	}
	if _, ok := cfg.Providers["second"]; !ok {
		t.Fatalf("the link's target holds %v", cfg.Providers)
	}
	backup, err := store.LoadBackup()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := backup.Providers["first"]; !ok {
		t.Fatalf("backup = %v, want the previous version beside the link", backup.Providers)
	}
	if _, err := os.Stat(target + ".bak"); !os.IsNotExist(err) {
		t.Fatalf("a backup was written beside the link's target: %v", err)
	}
}

// RestoreSnapshot restores every file that it owns through the file that a
// symbolic link at its path names, so a rollback keeps the links.
func TestRestoreSnapshotFollowsLinks(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "aigw.toml")
	store := NewStore(path, testAdmission())
	if err := store.Save(convergenceConfig("first")); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(convergenceConfig("second")); err != nil {
		t.Fatal(err)
	}
	// The configuration and its backup become links to copies elsewhere.
	for _, file := range []string{path, store.backupPath()} {
		target := filepath.Join(home, "dotfiles", filepath.Base(file))
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(file, target); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, file); err != nil {
			t.Fatal(err)
		}
	}
	before, err := store.CaptureSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	after, err := store.Commit(before, convergenceConfig("third"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.RestoreSnapshot(before, after); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{path, store.backupPath()} {
		if info, err := os.Lstat(file); err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("%s is no longer a link after the restore: %v, %v", file, info, err)
		}
	}
	current, err := store.CaptureSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	cfg, _, err := current.Configuration(testAdmission())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := cfg.Providers["second"]; !ok {
		t.Fatalf("the restored configuration holds %v", cfg.Providers)
	}
	backup, err := store.LoadBackup()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := backup.Providers["first"]; !ok {
		t.Fatalf("the restored backup holds %v", backup.Providers)
	}
}
