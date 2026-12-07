package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestShippedTeamFileMatchesCuration derives the team file from the committed
// inputs and verifies it equals manifests/team.toml byte for byte.
func TestShippedTeamFileMatchesCuration(t *testing.T) {
	t.Helper()
	root := repositoryRoot(t)

	curation, err := ReadCuration(filepath.Join(root, curationPath))
	if err != nil {
		t.Fatalf("read curation: %v", err)
	}
	observation, err := ReadObservation(filepath.Join(root, observationPath))
	if err != nil {
		t.Fatalf("read observation: %v", err)
	}
	result, err := Derive(curation, observation)
	if err != nil {
		t.Fatalf("derive: %v", err)
	}

	shipped, err := os.ReadFile(filepath.Join(root, teamPath))
	if err != nil {
		t.Fatalf("read shipped team file: %v", err)
	}

	if !bytes.Equal(shipped, result.Data) {
		t.Errorf("shipped %s differs from the projection: %s",
			teamPath, firstDifference(shipped, result.Data))
	}
}

// repositoryRoot walks upward from this file's location to find the root by
// spotting go.mod, so the test works from any subdirectory.
func repositoryRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not find repository root (no go.mod found)")
		}
		dir = parent
	}
}

// TestModelDefinitionDigest verifies that equal definitions produce equal
// digests, and that a changed window or protocol set produces a different one.
func TestModelDefinitionDigest(t *testing.T) {
	base := ModelDefinition{
		Provider:  "dmxapi",
		ID:        "claude-opus-5-5",
		Family:    "claude-opus-5-5",
		Protocols: []string{"anthropic", "responses"},
		Window:    1_000_000,
	}

	// Same definition → same digest.
	if base.Digest() != base.Digest() {
		t.Fatal("two calls on the same definition returned different digests")
	}

	// Protocol order must not matter.
	reversed := base
	reversed.Protocols = []string{"responses", "anthropic"}
	if base.Digest() != reversed.Digest() {
		t.Errorf("protocol order changed the digest: %q vs %q", base.Digest(), reversed.Digest())
	}

	// Changed window → different digest.
	wider := base
	wider.Window = 2_000_000
	if base.Digest() == wider.Digest() {
		t.Errorf("changing the window did not change the digest (%q)", base.Digest())
	}

	// Changed protocol set → different digest.
	fewer := base
	fewer.Protocols = []string{"anthropic"}
	if base.Digest() == fewer.Digest() {
		t.Errorf("removing a protocol did not change the digest (%q)", base.Digest())
	}

	// Changed provider → different digest.
	other := base
	other.Provider = "suheai"
	if base.Digest() == other.Digest() {
		t.Errorf("changing the provider did not change the digest (%q)", base.Digest())
	}
}
