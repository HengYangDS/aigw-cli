package program

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHomebrewOwnershipPrecedesPortableMutation(t *testing.T) {
	for _, layout := range []string{"Cellar", "Caskroom"} {
		t.Run(layout, func(t *testing.T) {
			root := t.TempDir()
			packageRoot := filepath.Join(root, layout, "aigw")
			versionRoot := filepath.Join(packageRoot, "0.1.0")
			program := filepath.Join(versionRoot, "bin", "aigw")
			receipt := filepath.Join(versionRoot, "INSTALL_RECEIPT.json")
			if layout == "Caskroom" {
				receipt = filepath.Join(packageRoot, ".metadata", "INSTALL_RECEIPT.json")
			}
			for name, data := range map[string]string{program: "retained", receipt: `{"homebrew_version":"7.0.2","source":{"tap":"owner/tap"}}`} {
				if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(name, []byte(data), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			runner := &recordingRunner{}
			updater := Updater{Executable: program, Runner: runner}
			operations := map[string]func() error{
				"update":      func() error { _, err := updater.Update(t.Context(), "0.1.0"); return err },
				"candidate":   func() error { _, err := updater.UpdateCandidate(t.Context(), "0.1.0", CandidateArchive{}); return err },
				"rollback":    func() error { _, err := updater.Rollback(t.Context(), nil); return err },
				"replacement": func() error { _, err := updater.replacePortableBinary(t.Context(), []byte("replacement")); return err },
			}
			for name, operation := range operations {
				t.Run(name, func(t *testing.T) {
					err := operation()
					if err == nil || !strings.Contains(err.Error(), "Homebrew") {
						t.Fatalf("ownership error = %v", err)
					}
					if len(runner.plans) != 0 {
						t.Fatal("managed program started portable execution")
					}
					data, err := os.ReadFile(program)
					if err != nil || string(data) != "retained" {
						t.Fatalf("program changed: %q, %v", data, err)
					}
				})
			}
		})
	}
}

// The refusal of a Homebrew-owned program leaves every program operation to
// Homebrew and names its upgrade as the next action.
func TestHomebrewOwnershipRefusalNamesHomebrewForEveryOperation(t *testing.T) {
	const want = "Homebrew manages this executable; upgrade, roll back or remove it with Homebrew, such as `brew upgrade --cask aigw`, instead of portable installation commands"
	if got := ErrHomebrewManaged.Error(); got != want {
		t.Fatalf("refusal = %q, want %q", got, want)
	}
	refusal, ok := ErrHomebrewManaged.(interface{ NextAction() string })
	if !ok || refusal.NextAction() != "brew upgrade --cask aigw" {
		t.Fatalf("refusal names no Homebrew upgrade: %v", ErrHomebrewManaged)
	}
}

func TestPortableOwnershipUsesReceiptEvidence(t *testing.T) {
	for _, layout := range []string{"Cellar", "Caskroom"} {
		for _, content := range []string{"", "invalid", `{}`, `{"homebrew_version":"7.0.2","source":{"tap":"owner/tap"}}`} {
			t.Run(layout+"/"+content, func(t *testing.T) {
				root := t.TempDir()
				packageRoot := filepath.Join(root, layout, "renamed-package")
				versionRoot := filepath.Join(packageRoot, "1.2.3")
				target := filepath.Join(versionRoot, "new", "bin", "renamed-program")
				receipt := filepath.Join(versionRoot, "INSTALL_RECEIPT.json")
				if layout == "Caskroom" {
					receipt = filepath.Join(packageRoot, ".metadata", "INSTALL_RECEIPT.json")
				}
				if err := os.MkdirAll(filepath.Dir(receipt), 0o700); err != nil {
					t.Fatal(err)
				}
				if content != "" {
					if err := os.WriteFile(receipt, []byte(content), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				err := RequirePortableOwnership(target)
				if (err != nil) != (content != "") {
					t.Fatalf("ownership = %v", err)
				}
				if _, err := os.Stat(filepath.Dir(target)); !os.IsNotExist(err) {
					t.Fatalf("inspection created directories: %v", err)
				}
			})
		}
	}
	if err := RequirePortableOwnership(""); err != nil {
		t.Fatalf("empty path: %v", err)
	}
	if err := RequirePortableOwnership("invalid\x00path"); err == nil {
		t.Fatal("invalid path accepted")
	}
}

// Ownership checks the entry path with its parent resolved, so a link into a
// Homebrew installation is protected, and compares layout names without case.
func TestPortableOwnershipChecksTheEntryPathAndLayoutCase(t *testing.T) {
	root := t.TempDir()
	packageRoot := filepath.Join(root, "Cellar", "aigw")
	versionRoot := filepath.Join(packageRoot, "1.2.3")
	write := func(path, content string) {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(versionRoot, "INSTALL_RECEIPT.json"), `{"homebrew_version":"7.0.2","source":{"tap":"owner/tap"}}`)
	link := filepath.Join(root, "link")
	if err := os.Symlink(versionRoot, link); err != nil {
		t.Fatal(err)
	}
	if err := RequirePortableOwnership(filepath.Join(link, "bin", "aigw")); err == nil || !strings.Contains(err.Error(), "Homebrew") {
		t.Fatalf("entry through a link into Homebrew = %v", err)
	}
	lower := filepath.Join(root, "cellar", "aigw", "1.2.3", "bin", "aigw")
	if _, err := os.Stat(filepath.Dir(lower)); err == nil {
		if err := RequirePortableOwnership(lower); err == nil || !strings.Contains(err.Error(), "Homebrew") {
			t.Fatalf("lowercase layout spelling = %v", err)
		}
	}
}

// A ".." after a symbolic link follows the link, so a path that cleans to a
// folder outside Homebrew still reaches the installation that owns it.
func TestPortableOwnershipResolvesTraversalThroughALink(t *testing.T) {
	root := t.TempDir()
	homebrew := filepath.Join(root, "hb")
	nested := filepath.Join(homebrew, "real", "nested")
	if err := os.MkdirAll(nested, 0o700); err != nil {
		t.Fatal(err)
	}
	receipt := filepath.Join(homebrew, "real", "Cellar", "aigw", "1.2.3", "INSTALL_RECEIPT.json")
	if err := os.MkdirAll(filepath.Dir(receipt), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(receipt, []byte(`{"homebrew_version":"7.0.2","source":{"tap":"owner/tap"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(homebrew, "link")
	if err := os.Symlink(nested, link); err != nil {
		t.Fatal(err)
	}
	// Cleaning this path gives <hb>/Cellar/..., which no receipt owns; the
	// operating system resolves it to <hb>/real/Cellar/...
	traversal := link + "/../Cellar/aigw/1.2.3/bin/aigw"
	if err := RequirePortableOwnership(traversal); err == nil || !strings.Contains(err.Error(), "Homebrew") {
		t.Fatalf("traversal into a Homebrew installation = %v", err)
	}
}
