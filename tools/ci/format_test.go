package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestOpenSpecCheckRequiresTheRepositoryLocalDependency(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	checker := filepath.Join(root, "node_modules", "@fission-ai", "openspec", "bin", "openspec.js")
	output, err := systemOutputRunner(command{Name: "node", Args: []string{checker, "validate", "--all", "--strict"}})
	if err == nil || !bytes.Contains(output, []byte("MODULE_NOT_FOUND")) || !bytes.Contains(output, []byte("node_modules")) {
		t.Fatalf("missing local dependency: error=%v output=%s", err, output)
	}
}

func TestTOMLChecksExecuteInRequestedRepository(t *testing.T) {
	repository := repositoryRoot(t)
	root := newGitRepository(t)
	caller := filepath.Dir(root)
	valid := `z = 2
a = 1
choices = [
  "z",
  "a",
]
record = { z = 2, a = 1 }
`
	compact := strings.ReplaceAll(valid, "{ z = 2, a = 1 }", "{z = 2, a = 1}")
	files := map[string]string{
		".config/mise/mise.lock":    valid,
		"tools/domain/config.toml":  valid,
		"internal/domain/test.toml": valid,
		"build/generated.toml":      "value = [\n",
	}
	for _, path := range []string{".gitignore", ".config/checks/taplo/taplo.toml"} {
		files[path] = string(readFile(t, filepath.Join(repository, filepath.FromSlash(path))))
	}
	for path, content := range files {
		destination := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(destination), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(destination, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(caller)
	for _, test := range []struct {
		name, root, path, content string
		valid                     bool
	}{
		{"absolute root", root, ".config/mise/mise.lock", valid, true},
		{"relative root", filepath.Base(root), ".config/mise/mise.lock", valid, true},
		// ETHOS's format ownership formats authored TOML; the Mise lock keeps Taplo's layout.
		{"authored layout belongs to the format owner", root, "tools/domain/config.toml", compact, true},
		{"lock layout stays with its native owner", root, ".config/mise/mise.lock", compact, false},
		{"source fixture syntax", root, "internal/domain/test.toml", "value = [\n", false},
		{"lock syntax", root, ".config/mise/mise.lock", "value = [\n", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			destination := filepath.Join(root, filepath.FromSlash(test.path))
			if err := os.WriteFile(destination, []byte(test.content), 0o600); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.WriteFile(destination, []byte(files[test.path]), 0o600); err != nil {
					t.Error(err)
				}
			})
			var output []byte
			var inputs []string
			err := run([]string{"check-toml", test.root}, &bytes.Buffer{}, func(call command) error {
				if call.Dir != root || !slices.Equal(call.Env, []string{"RUST_LOG=warn"}) {
					t.Fatalf("TOML subprocess contract: %#v", call)
				}
				inputs = append(inputs, call.Args[slices.Index(call.Args, "--")+1:]...)
				var err error
				output, err = systemOutputRunner(call)
				return err
			})
			for _, path := range inputs {
				if !filepath.IsLocal(path) {
					t.Fatalf("TOML input must be relative to its checkout: %q", path)
				}
			}
			if test.valid {
				if err != nil || len(output) != 0 {
					t.Fatalf("valid TOML checkout: %v\n%s", err, output)
				}
				return
			}
			if err == nil || !strings.Contains(filepath.ToSlash(string(output)), test.path) {
				t.Fatalf("TOML carrier %q was not diagnosed: %v\n%s", test.path, err, output)
			}
			if source := readFile(t, filepath.Join(root, filepath.FromSlash(test.path))); string(source) != test.content {
				t.Fatalf("check changed source: %q", source)
			}
		})
	}
}

func TestFormatGateRunsETHOSFormatOwnership(t *testing.T) {
	gate, err := repositoryQualityGraph.gate("format")
	if err != nil {
		t.Fatal(err)
	}
	if want := (command{Name: "ethos", Args: []string{"lane", "format", "--check", "--root", "."}}); gate.Command.Name != want.Name || !slices.Equal(gate.Command.Args, want.Args) {
		t.Fatalf("format gate = %#v, want %#v", gate.Command, want)
	}
	requireMiseTool(t, "github:HengYangDS/ethos")
	repository := repositoryRoot(t)
	root := newGitRepository(t)
	// Prettier writes underscore emphasis; OpenSpec keeps the author's asterisks.
	authored, official := "doc.md", "openspec/changes/demo/design.md"
	source := "# Document\n\nAn *emphasized* word.\n"
	for _, path := range []string{authored, official} {
		destination := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(destination), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(destination, []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	commit := func() {
		t.Helper()
		for _, arguments := range [][]string{{"add", "-A"}, {"-c", "user.name=fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "--quiet", "--no-verify", "-m", "fixture"}} {
			if output, err := exec.Command("git", append([]string{"-C", root}, arguments...)...).CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", arguments, err, output)
			}
		}
	}
	// The ETHOS executable is resolved once in the repository; each check then runs in the
	// temporary repository, whose `.` is the root under test.
	locate := exec.Command("mise", "-C", repository, "which", "--locked", gate.Command.Name)
	locate.Env = miseProbeEnvironment(t, repository)
	binary, err := locate.Output()
	if err != nil {
		t.Fatalf("resolve %s: %v", gate.Command.Name, err)
	}
	check := func() ([]byte, error) {
		call := exec.Command(strings.TrimSpace(string(binary)), gate.Command.Args...)
		call.Dir = root
		call.Env = miseProbeEnvironment(t, repository)
		return call.CombinedOutput()
	}
	commit()
	output, err := check()
	if err == nil || !strings.Contains(string(output), authored) || strings.Contains(string(output), official) {
		t.Fatalf("authored drift refused, official bytes kept: %v\n%s", err, output)
	}
	for _, path := range []string{authored, official} {
		if got := string(readFile(t, filepath.Join(root, filepath.FromSlash(path)))); got != source {
			t.Fatalf("check changed %s: %q", path, got)
		}
	}
	if err := os.WriteFile(filepath.Join(root, authored), []byte(strings.ReplaceAll(source, "*", "_")), 0o600); err != nil {
		t.Fatal(err)
	}
	commit()
	if output, err := check(); err != nil {
		t.Fatalf("canonical checkout refused: %v\n%s", err, output)
	}
}

func TestGitRepositoryOwnsCompactNativeScratch(t *testing.T) {
	workspace := t.TempDir()
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, workspace)
	}
	var root string
	t.Run("descriptive test names do not become Git object directories", func(t *testing.T) {
		root = newGitRepository(t)
		if filepath.Dir(root) != workspace || !strings.Contains(filepath.Base(root), " ") {
			t.Fatalf("Git fixture must retain spaces directly under owned native scratch: %s", root)
		}
		if err := os.WriteFile(filepath.Join(root, "tracked.json"), []byte("{}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if output, err := exec.Command("git", "-C", root, "add", "tracked.json").CombinedOutput(); err != nil {
			t.Fatalf("compact Git object write: %v\n%s", err, output)
		}
	})
	if _, err := os.Stat(root); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("owned Git fixture survived teardown: %v", err)
	}
}
