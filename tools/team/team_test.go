package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

// tomlDecode is a helper so tests don't import go-toml directly in multiple spots.
func tomlDecode(data []byte, v any) error {
	return toml.Unmarshal(data, v)
}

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
	first, second := base.Digest(), base.Digest()
	if first != second {
		t.Fatalf("two calls on the same definition returned different digests: %q vs %q", first, second)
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

// TestQualifyAppendEntry verifies that appendEntry creates the file and appends
// one QualifyEntry to it.
func TestQualifyAppendEntry(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "qualify.toml")

	entry := QualifyEntry{
		Model:       "dmxapi/claude-opus-5-5",
		Digest:      "abc123",
		Clients:     []string{"claude"},
		Protocols:   []string{"anthropic"},
		Outcome:     "pass",
		QualifiedAt: "2026-12-07T05:00:00Z",
	}
	if err := appendEntry(path, entry); err != nil {
		t.Fatalf("first append: %v", err)
	}
	// Append a second entry.
	entry2 := entry
	entry2.Outcome = "fail"
	if err := appendEntry(path, entry2); err != nil {
		t.Fatalf("second append: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read record: %v", err)
	}
	var record QualifyRecord
	if err := tomlDecode(data, &record); err != nil {
		t.Fatalf("decode record: %v", err)
	}
	if len(record.Entries) != 2 {
		t.Errorf("want 2 entries, got %d", len(record.Entries))
	}
	if record.Entries[0].Outcome != "pass" {
		t.Errorf("entries[0].Outcome = %q, want %q", record.Entries[0].Outcome, "pass")
	}
	if record.Entries[1].Outcome != "fail" {
		t.Errorf("entries[1].Outcome = %q, want %q", record.Entries[1].Outcome, "fail")
	}
}

// TestQualifyRefusesUnlistedModel verifies that qualify refuses a model the
// shipped file does not carry, naming models it does carry.
func TestQualifyRefusesUnlistedModel(t *testing.T) {
	root := repositoryRoot(t)
	var buf strings.Builder
	err := runQualify([]string{"--root", root, "dmxapi/nonexistent-model-xyz"}, &buf)
	if err == nil {
		t.Fatal("expected error for unlisted model, got nil")
	}
	if !strings.Contains(err.Error(), "not in the shipped file") {
		t.Errorf("error %q does not mention 'not in the shipped file'", err.Error())
	}
	if !strings.Contains(err.Error(), "carries") {
		t.Errorf("error %q does not name the models the provider carries", err.Error())
	}
}

// TestVerifyPass verifies that verify reports all models qualified when the
// record holds a fresh entry for every emitted model.
func TestVerifyPass(t *testing.T) {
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

	// Build a record with one passing entry per emitted model.
	dir := t.TempDir()
	recordPath := filepath.Join(dir, "qualify.toml")
	for _, def := range result.Models {
		ref := def.Provider + "/" + def.ID
		entry := QualifyEntry{
			Model:       ref,
			Digest:      def.Digest(),
			Clients:     []string{"claude"},
			Protocols:   []string{"anthropic"},
			Outcome:     "pass",
			QualifiedAt: "2026-12-07T05:00:00Z",
		}
		if err := appendEntry(recordPath, entry); err != nil {
			t.Fatalf("append entry for %s: %v", ref, err)
		}
	}

	var buf strings.Builder
	err = runVerify([]string{"--root", root, "--record", recordPath, "--strict"}, &buf)
	if err != nil {
		t.Errorf("unexpected error on full record: %v", err)
	}
	if !strings.Contains(buf.String(), "emitted models qualified") {
		t.Errorf("output %q does not say the models are qualified", buf.String())
	}
}

// TestVerifyUnqualified verifies that verify reports an unqualified model and
// that --strict makes it exit non-zero.
func TestVerifyUnqualified(t *testing.T) {
	root := repositoryRoot(t)
	dir := t.TempDir()
	recordPath := filepath.Join(dir, "qualify.toml")
	// empty record — no entries

	var buf strings.Builder
	err := runVerify([]string{"--root", root, "--record", recordPath, "--strict"}, &buf)
	if err == nil {
		t.Fatal("expected non-zero exit with --strict and empty record")
	}
	if !strings.Contains(buf.String(), "unqualified") {
		t.Errorf("output %q does not mention unqualified models", buf.String())
	}
}

// TestVerifyStale verifies that verify detects a model whose window changed
// after its qualification.
func TestVerifyStale(t *testing.T) {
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
	if len(result.Models) == 0 {
		t.Skip("no emitted models")
	}
	def := result.Models[0]
	ref := def.Provider + "/" + def.ID

	// Write a record with a digest from a different window.
	staleDef := def
	staleDef.Window = def.Window + 1
	dir := t.TempDir()
	recordPath := filepath.Join(dir, "qualify.toml")
	entry := QualifyEntry{
		Model:       ref,
		Digest:      staleDef.Digest(), // stale digest
		Clients:     []string{"claude"},
		Protocols:   []string{"anthropic"},
		Outcome:     "pass",
		QualifiedAt: "2026-12-07T05:00:00Z",
	}
	if err := appendEntry(recordPath, entry); err != nil {
		t.Fatalf("append entry: %v", err)
	}

	var buf strings.Builder
	err = runVerify([]string{"--root", root, "--record", recordPath}, &buf)
	if err != nil {
		t.Fatalf("unexpected error (non-strict): %v", err)
	}
	if !strings.Contains(buf.String(), "stale") {
		t.Errorf("output %q does not mention stale entry", buf.String())
	}
}

// fixtureCuration returns a small declaration: one provider, one family, and
// one hold that names the CDX channel.
func fixtureCuration() Curation {
	return Curation{
		Version: 1,
		Clients: []CurationClient{{ID: "claude", Protocols: []string{"anthropic"}}},
		Providers: []CurationProvider{{
			ID:        "example",
			Label:     "Example",
			Endpoints: map[string]string{"responses": "https://example.test/v1"},
		}},
		Families: []CurationFamily{{
			ID:    "gpt-6.2-sol",
			Label: "GPT-6.2 Sol",
			Holds: []CurationHold{{
				Provider:  "example",
				Protocols: []string{"responses"},
				Channels:  map[string]string{"cdx": "CDX"},
			}},
		}},
	}
}

// fixtureObservation returns a record for that declaration.
func fixtureObservation(models ...string) Observation {
	return Observation{
		Observed: "2026-12-07T00:00:00Z",
		Providers: []ObservedProvider{{
			ID:      "example",
			Sources: []ObservedSource{{Protocol: "responses", Endpoint: "https://example.test/v1", Models: models}},
		}},
	}
}

// TestRecordWritesACompleteRead verifies that a complete search document
// becomes a record with provider-prefixed IDs stripped.
func TestRecordWritesACompleteRead(t *testing.T) {
	document := searchDocument{Providers: []searchProvider{{
		ID:      "example",
		Sources: []searchSource{{Protocol: "responses", Endpoint: "https://example.test/v1", Status: "ok"}},
		Models: []searchModel{
			{ID: "example/gpt-6.2-sol", ListedBy: []string{"responses"}},
			{ID: "example/gpt-6.2-sol-cdx", ListedBy: []string{"responses"}},
			{ID: "example/other", ListedBy: []string{"responses"}},
		},
	}}}
	observation, err := record(document, fixtureCuration())
	if err != nil {
		t.Fatalf("record: %v", err)
	}
	if len(observation.Providers) != 1 {
		t.Fatalf("providers = %d, want 1", len(observation.Providers))
	}
	got := observation.Providers[0].Sources[0].Models
	want := []string{"gpt-6.2-sol", "gpt-6.2-sol-cdx", "other"}
	if len(got) != len(want) {
		t.Fatalf("models = %v, want %v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Errorf("models[%d] = %q, want %q (sorted, prefix stripped)", index, got[index], want[index])
		}
	}
}

// TestRecordRefusesIncompleteRead verifies that a source that did not read
// completely refuses the record and names the provider.
func TestRecordRefusesIncompleteRead(t *testing.T) {
	for name, document := range map[string]searchDocument{
		"failed source": {Providers: []searchProvider{{
			ID:      "example",
			Sources: []searchSource{{Protocol: "responses", Status: "failed"}},
			Models:  []searchModel{{ID: "example/gpt-6.2-sol", ListedBy: []string{"responses"}}},
		}}},
		"provider problem": {Providers: []searchProvider{{
			ID:      "example",
			Problem: "no Token",
		}}},
		"absent provider": {},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := record(document, fixtureCuration())
			if err == nil {
				t.Fatal("expected refusal, got nil")
			}
			if !strings.Contains(err.Error(), "example") {
				t.Errorf("error %q does not name the provider", err.Error())
			}
		})
	}
}

// TestReadCurationRefusesModelID verifies that a declaration carrying a model
// ID in a hold is refused by name.
func TestReadCurationRefusesModelID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "curation.toml")
	body := `version = 1

[[clients]]
id = 'claude'
protocols = ['anthropic']

[[providers]]
id = 'example'
label = 'Example'
endpoints = { responses = 'https://example.test/v1' }

[[families]]
id = 'gpt-6.2-sol'
label = 'GPT-6.2 Sol'

[[families.holds]]
provider = 'example'
protocols = ['responses']
id = 'gpt-6.2-sol'
`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadCuration(path); err == nil {
		t.Fatal("expected a declaration with a model ID to be refused")
	}
}

// TestDeriveRefusesProviderWithoutRecord verifies that a declared provider the
// observation has no record for stops the derivation.
func TestDeriveRefusesProviderWithoutRecord(t *testing.T) {
	curation := fixtureCuration()
	curation.Providers = append(curation.Providers, CurationProvider{
		ID:        "absent",
		Endpoints: map[string]string{"responses": "https://absent.test/v1"},
	})
	curation.Families[0].Holds = append(curation.Families[0].Holds, CurationHold{
		Provider: "absent", Protocols: []string{"responses"}, Channels: map[string]string{"cdx": "CDX"},
	})
	// observation holds only "example"
	if _, err := Derive(curation, fixtureObservation("gpt-6.2-sol")); err == nil {
		t.Fatal("expected a provider without a record to be refused")
	}
}

// TestDeriveVariantJoinsFamily verifies that a listed channel variant joins
// its base family and an undeclared variant is not emitted.
func TestDeriveVariantJoinsFamily(t *testing.T) {
	result, err := Derive(fixtureCuration(), fixtureObservation(
		"gpt-6.2-sol", "gpt-6.2-sol-cdx", "gpt-6.2-sol-unknown",
	))
	if err != nil {
		t.Fatalf("derive: %v", err)
	}
	var ids []string
	for _, model := range result.Models {
		ids = append(ids, model.ID+"/"+model.Family)
	}
	want := []string{"gpt-6.2-sol/gpt-6.2-sol", "gpt-6.2-sol-cdx/gpt-6.2-sol"}
	if strings.Join(ids, ",") != strings.Join(want, ",") {
		t.Errorf("models = %v, want %v (the base first, the declared CDX variant joining its family, the undeclared variant omitted)", ids, want)
	}
}

// TestDeriveIsDeterministic verifies that two derivations of the same inputs
// produce identical bytes.
func TestDeriveIsDeterministic(t *testing.T) {
	curation := fixtureCuration()
	observation := fixtureObservation("gpt-6.2-sol", "gpt-6.2-sol-cdx")
	first, err := Derive(curation, observation)
	if err != nil {
		t.Fatalf("first derive: %v", err)
	}
	second, err := Derive(curation, observation)
	if err != nil {
		t.Fatalf("second derive: %v", err)
	}
	if !bytes.Equal(first.Data, second.Data) {
		t.Error("two derivations of equal inputs produced different bytes")
	}
}

// TestObserveWritesNothingOnFailure verifies that a catalog the product could
// not read completely leaves the record untouched.
func TestObserveWritesNothingOnFailure(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "manifests"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "tools", "team"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Write a declaration with one provider.
	declaration := `version = 1

[[clients]]
id = 'claude'
protocols = ['anthropic']

[[providers]]
id = 'example'
label = 'Example'
endpoints = { responses = 'https://example.test/v1' }

[[families]]
id = 'gpt-6.2-sol'
label = 'GPT-6.2 Sol'

[[families.holds]]
provider = 'example'
protocols = ['responses']
`
	if err := os.WriteFile(filepath.Join(root, curationPath), []byte(declaration), 0o644); err != nil {
		t.Fatal(err)
	}
	// A fake product whose only source failed.
	fake := filepath.Join(root, "fake-aigw")
	script := `#!/bin/sh
cat <<'JSON'
{"providers":[{"id":"example","sources":[{"protocol":"responses","endpoint":"https://example.test/v1","status":"failed"}],"models":[]}]}
JSON
`
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	err := Observe(root, []string{fake}, &out)
	if err == nil {
		t.Fatal("expected the failed source to refuse the record")
	}
	if !strings.Contains(err.Error(), "example") {
		t.Errorf("error %q does not name the provider", err.Error())
	}
	if _, statErr := os.Stat(filepath.Join(root, observationPath)); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("the record was written on failure (stat: %v)", statErr)
	}
}

// TestReportChangesNamesAdditions verifies that observation reports each model
// the new record lists and the old one did not, and each one it dropped.
func TestReportChangesNamesAdditions(t *testing.T) {
	previous := fixtureObservation("gpt-6.2-sol", "gpt-6.2-sol-old")
	next := fixtureObservation("gpt-6.2-sol", "gpt-6.2-sol-cdx")
	var out strings.Builder
	reportChanges(previous, next, &out)
	text := out.String()
	if !strings.Contains(text, "added gpt-6.2-sol-cdx") {
		t.Errorf("report %q does not name the added model", text)
	}
	if !strings.Contains(text, "removed gpt-6.2-sol-old") {
		t.Errorf("report %q does not name the removed model", text)
	}
	if strings.Contains(text, "added gpt-6.2-sol\n") {
		t.Errorf("report %q names an unchanged model as added", text)
	}
}

// TestObservationEncodesCanonically verifies that the committed record is
// exactly what the writer produces: the file passes the toml formatter, so a
// later observe writes the same layout.
func TestObservationEncodesCanonically(t *testing.T) {
	root := repositoryRoot(t)
	path := filepath.Join(root, observationPath)
	committed, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read record: %v", err)
	}
	observation, err := ReadObservation(path)
	if err != nil {
		t.Fatalf("observe record: %v", err)
	}
	want := append([]byte(observationHeader), encodeObservation(observation)...)
	if !bytes.Equal(committed, want) {
		t.Errorf("the committed record is not what the writer produces: %s",
			firstDifference(committed, want))
	}
}
