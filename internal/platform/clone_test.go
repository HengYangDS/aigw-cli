package platform

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A cloned tree has the source's folders, files, file modes, times and links,
// its folders private to the owner, and shares no entry with the source: a
// change to the copy leaves the source as it was.
func TestCloneTreeCopiesFoldersFilesModesAndLinks(t *testing.T) {
	source := filepath.Join(t.TempDir(), "source")
	for _, folder := range []string{"bin", "lib/site", "empty"} {
		if err := os.MkdirAll(filepath.Join(source, folder), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	written := time.Date(2026, 12, 1, 13, 8, 0, 0, time.UTC)
	for name, mode := range map[string]fs.FileMode{"bin/tool": 0o755, "lib/site/module.py": 0o644, "pyvenv.cfg": 0o600} {
		path := filepath.Join(source, filepath.FromSlash(name))
		if err := os.WriteFile(path, []byte(name), mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, written, written); err != nil {
			t.Fatal(err)
		}
	}
	outside := filepath.Join(t.TempDir(), "interpreter")
	for link, target := range map[string]string{"bin/python": outside, "bin/python3": "python"} {
		if err := os.Symlink(target, filepath.Join(source, filepath.FromSlash(link))); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(filepath.Join(source, "empty"), 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(source, "empty"), 0o700) })
	destination := filepath.Join(t.TempDir(), "copy")
	if err := CloneTree(t.Context(), source, destination); err != nil {
		t.Fatal(err)
	}
	requireSameTree(t, source, destination)
	if link, err := os.Readlink(filepath.Join(destination, "bin", "python")); err != nil || link != outside {
		t.Fatalf("an absolute link was rewritten: %q, %v", link, err)
	}
	if err := os.WriteFile(filepath.Join(destination, "bin", "tool"), []byte("changed"), 0o755); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(source, "bin", "tool")); err != nil || string(data) != "bin/tool" {
		t.Fatalf("a change to the copy reached its source: %q, %v", data, err)
	}
}

// requireSameTree compares two trees entry by entry: kind, a file's
// permissions, a folder's owner-only permissions, a regular file's bytes and
// modification time, and a link's own target. No entry of the copy may be the
// source's own.
func requireSameTree(t *testing.T, source, destination string) {
	t.Helper()
	count := 0
	err := filepath.WalkDir(source, func(path string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, _ := filepath.Rel(source, path)
		copied := filepath.Join(destination, relative)
		want, err := os.Lstat(path)
		if err != nil {
			return err
		}
		got, err := os.Lstat(copied)
		if err != nil {
			return err
		}
		count++
		mode := want.Mode()
		if mode.IsDir() {
			mode = fs.ModeDir | 0o700
		}
		if got.Mode() != mode || os.SameFile(got, want) {
			t.Errorf("%s: mode %v, want %v; shared %t", relative, got.Mode(), mode, os.SameFile(got, want))
		}
		switch {
		case want.Mode().IsRegular():
			wantData, _ := os.ReadFile(path)
			gotData, _ := os.ReadFile(copied)
			if string(gotData) != string(wantData) || !got.ModTime().Equal(want.ModTime()) {
				t.Errorf("%s: content or modification time differs", relative)
			}
		case want.Mode()&fs.ModeSymlink != 0:
			wantLink, _ := os.Readlink(path)
			gotLink, _ := os.Readlink(copied)
			if gotLink != wantLink {
				t.Errorf("%s: link %q, want %q", relative, gotLink, wantLink)
			}
		}
		return nil
	})
	if err != nil || count < 10 {
		t.Fatalf("compared %d entries: %v", count, err)
	}
}

// Without a file clone every regular file is copied with its bytes, mode and
// time, which is what the platforms without one rely on.
func TestCopyFileKeepsBytesModeAndTime(t *testing.T) {
	directory := t.TempDir()
	source, target := filepath.Join(directory, "source"), filepath.Join(directory, "target")
	if err := os.WriteFile(source, []byte("payload"), 0o751); err != nil {
		t.Fatal(err)
	}
	written := time.Date(2026, 11, 28, 14, 37, 0, 0, time.UTC)
	if err := os.Chtimes(source, written, written); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := copyFile(source, target, info); err != nil {
		t.Fatal(err)
	}
	copied, err := os.Stat(target)
	if err != nil || copied.Mode() != info.Mode() || !copied.ModTime().Equal(written) {
		t.Fatalf("copy = %v, %v", copied, err)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "payload" {
		t.Fatalf("copy holds %q, %v", data, err)
	}
	if err := copyFile(source, target, info); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("a copy over an existing file = %v, want a refusal", err)
	}
	if err := copyFile(filepath.Join(directory, "absent"), filepath.Join(directory, "other"), info); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a copy of a missing file = %v", err)
	}
}

func TestCloneTreeRefusesWhatItCannotCopy(t *testing.T) {
	for name, prepare := range map[string]func(t *testing.T, source, destination string){
		"existing destination": func(t *testing.T, _, destination string) {
			if err := os.Mkdir(destination, 0o700); err != nil {
				t.Fatal(err)
			}
		},
		"missing source": func(t *testing.T, source, _ string) {
			if err := os.Remove(source); err != nil {
				t.Fatal(err)
			}
		},
		"named pipe": func(t *testing.T, source, _ string) {
			if err := syscall.Mkfifo(filepath.Join(source, "pipe"), 0o600); err != nil {
				t.Fatal(err)
			}
		},
		"unreadable file": func(t *testing.T, source, _ string) {
			path := filepath.Join(source, "private")
			if err := os.WriteFile(path, []byte("private"), 0o000); err != nil {
				t.Fatal(err)
			}
		},
		"unreadable folder": func(t *testing.T, source, _ string) {
			path := filepath.Join(source, "sealed")
			if err := os.Mkdir(path, 0o000); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(path, 0o700) })
		},
	} {
		t.Run(name, func(t *testing.T) {
			if os.Geteuid() == 0 && strings.HasPrefix(name, "unreadable") {
				t.Skip("the superuser reads files without permission")
			}
			source, destination := filepath.Join(t.TempDir(), "source"), filepath.Join(t.TempDir(), "copy")
			if err := os.Mkdir(source, 0o700); err != nil {
				t.Fatal(err)
			}
			prepare(t, source, destination)
			if err := CloneTree(t.Context(), source, destination); err == nil {
				t.Fatal("an uncopyable tree was copied")
			}
		})
	}
}

// A copy whose context has ended stops before its next entry.
func TestCloneTreeStopsWithItsContext(t *testing.T) {
	source := filepath.Join(t.TempDir(), "source")
	if err := os.MkdirAll(filepath.Join(source, "lib"), 0o700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	destination := filepath.Join(t.TempDir(), "copy")
	if err := CloneTree(ctx, source, destination); !errors.Is(err, context.Canceled) {
		t.Fatalf("a cancelled copy = %v, want context.Canceled", err)
	}
	if _, err := os.Stat(filepath.Join(destination, "lib")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a cancelled copy went on: %v", err)
	}
}
