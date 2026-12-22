package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

// writeInputs writes the declaration and the record a command reads.
func writeInputs(t *testing.T, root string, curation Curation, observation Observation) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, filepath.Dir(curationPath)), 0o755); err != nil {
		t.Fatal(err)
	}
	declaration, err := toml.Marshal(curation)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, curationPath), declaration, 0o644); err != nil {
		t.Fatal(err)
	}
	record, err := toml.Marshal(observation)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, observationPath), record, 0o644); err != nil {
		t.Fatal(err)
	}
}

// fakeProduct writes a script that answers the two documents the tool runs.
func fakeProduct(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "aigw")
	script := `#!/bin/sh
case "$1" in
check)
  echo '{"ok":true,"clients":[{"id":"codex","protocol":"responses","state":"pass","depth":"client"}]}'
  ;;
model)
  echo '{"providers":[{"id":"example","sources":[{"protocol":"responses","endpoint":"https://example.test/v1","status":"ok"}],"models":[{"id":"example/gpt-6.2-sol","state":"available","listed_by":["responses"]}]}]}'
  ;;
*)
  exit 1
  ;;
esac
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestRunDispatches refuses no command and an unknown one.
func TestRunDispatches(t *testing.T) {
	if err := run(nil, io.Discard); err == nil {
		t.Fatal("no command was accepted")
	}
	if err := run([]string{"nope"}, io.Discard); err == nil {
		t.Fatal("an unknown command was accepted")
	}
}

// TestRunBuildWritesAndChecks runs the whole build step: it writes the file, a
// check accepts it, and a check refuses a file that differs.
func TestRunBuildWritesAndChecks(t *testing.T) {
	root := t.TempDir()
	writeInputs(t, root, fixtureCuration(), fixtureObservation("gpt-6.2-sol"))

	var out bytes.Buffer
	if err := run([]string{"build", "--root", root}, &out); err != nil {
		t.Fatalf("build: %v", err)
	}
	if !strings.Contains(out.String(), "wrote") {
		t.Errorf("build output = %q", out.String())
	}
	if err := run([]string{"build", "--root", root, "--check"}, io.Discard); err != nil {
		t.Fatalf("check of the written file: %v", err)
	}
	target := filepath.Join(root, teamPath)
	if err := os.WriteFile(target, []byte("version = 9\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"build", "--root", root, "--check"}, io.Discard); err == nil {
		t.Fatal("a check of a differing file passed")
	}
}

// TestRunBuildStrictFailsOnAFinding runs --strict over a declaration whose
// hold the record cannot satisfy.
func TestRunBuildStrictFailsOnAFinding(t *testing.T) {
	root := t.TempDir()
	writeInputs(t, root, fixtureCuration(), fixtureObservation("other-model"))
	if err := run([]string{"build", "--root", root, "--strict"}, io.Discard); err == nil {
		t.Fatal("a strict build over a missing hold passed")
	}
}

// TestRunQualifyRecordsTheProbe runs one qualification against a product that
// reports a passing probe, and reads the record it appends.
func TestRunQualifyRecordsTheProbe(t *testing.T) {
	root := t.TempDir()
	curation := fixtureCuration()
	curation.Clients = []CurationClient{{ID: "codex", Protocols: []string{"responses"}}}
	writeInputs(t, root, curation, fixtureObservation("gpt-6.2-sol"))
	record := filepath.Join(root, "record.toml")

	var out bytes.Buffer
	err := run([]string{"qualify", "--root", root, "--aigw", fakeProduct(t), "--record", record, "example/gpt-6.2-sol"}, &out)
	if err != nil {
		t.Fatalf("qualify: %v", err)
	}
	if !strings.Contains(out.String(), "pass") {
		t.Errorf("qualify output = %q", out.String())
	}
	saved, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(saved), "outcome = 'pass'") && !strings.Contains(string(saved), `outcome = "pass"`) {
		t.Errorf("record = %s", saved)
	}
}

// TestObserveWritesTheRecord runs the observe step against a product that
// reports one complete catalog.
func TestObserveWritesTheRecord(t *testing.T) {
	root := t.TempDir()
	writeInputs(t, root, fixtureCuration(), fixtureObservation())

	var out bytes.Buffer
	if err := run([]string{"observe", "--root", root, "--aigw", fakeProduct(t)}, &out); err != nil {
		t.Fatalf("observe: %v", err)
	}
	if !strings.Contains(out.String(), "observed 1 providers") {
		t.Errorf("observe output = %q", out.String())
	}
	saved, err := ReadObservation(filepath.Join(root, observationPath))
	if err != nil {
		t.Fatalf("read the written record: %v", err)
	}
	if len(saved.Providers) != 1 || len(saved.Providers[0].Sources) != 1 ||
		!slices.Equal(saved.Providers[0].Sources[0].Models, []string{"gpt-6.2-sol"}) {
		t.Errorf("record = %+v", saved)
	}
}

func TestExecuteRendersARefusalOnStandardOutput(t *testing.T) {
	var stdout bytes.Buffer
	if code := execute([]string{"unknown-command"}, &stdout); code != 1 {
		t.Fatalf("execute exit = %d, want 1", code)
	}
	for _, want := range []string{"team  unknown-command  failed", "Problem", `unknown team command "unknown-command"`} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("stdout = %q, want it to contain %q", stdout.String(), want)
		}
	}
}
