package codex

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform"

	"github.com/pelletier/go-toml/v2"
)

func TestCodexSchedulerPreservesUserTextAcrossNativeTableSpellings(t *testing.T) {
	const userText = "instructions = '''\n[agents]\nmax_depth = 73 # managed by AIGW\n[features.multi_agent_v2]\nmax_concurrent_threads_per_session = 74 # managed by AIGW\n'''\n\n"
	const neighbor = "\n[profiles.user]\nmax_depth = 75 # managed by AIGW\n"
	for _, tables := range []string{
		"[agents]\nmax_threads = 9\nmax_depth = 3\n[features.multi_agent_v2]\nmax_concurrent_threads_per_session = 7\n",
		"[ 'agents' ] # user table\n'max_threads' = +9\n\"max_depth\" = 0x3\n[features . 'multi_agent_v2']\n'max_concurrent_threads_per_session' = 1_7\n",
	} {
		t.Run(tables, func(t *testing.T) {
			original := userText + tables + neighbor
			captured, err := captureCodexScheduler(original)
			if err != nil {
				t.Fatal(err)
			}
			projected, err := projectCodexScheduler(original)
			if err != nil {
				t.Fatal(err)
			}
			if err := validateCodexScheduler(projected); err != nil {
				t.Fatal(err)
			}
			var observed struct {
				Agents struct {
					Threads int `toml:"max_threads"`
					Depth   int `toml:"max_depth"`
				} `toml:"agents"`
				Features struct {
					Agents struct {
						Threads int `toml:"max_concurrent_threads_per_session"`
					} `toml:"multi_agent_v2"`
				} `toml:"features"`
			}
			if err := toml.Unmarshal([]byte(projected), &observed); err != nil || observed.Agents.Threads != codexSessionConcurrency || observed.Agents.Depth != codexAgentDepth || observed.Features.Agents.Threads != codexSessionConcurrency {
				t.Fatalf("native TOML values do not match the projected policy: %+v, %v", observed, err)
			}
			if !strings.HasPrefix(projected, userText) || !strings.Contains(projected, neighbor) {
				t.Fatalf("projection changed user text or a neighboring profile:\n%s", projected)
			}
			restored, err := restoreCodexScheduler(projected, captured)
			if err != nil {
				t.Fatal(err)
			}
			var before, after map[string]any
			if err := toml.Unmarshal([]byte(original), &before); err != nil {
				t.Fatal(err)
			}
			if err := toml.Unmarshal([]byte(restored), &after); err != nil || !reflect.DeepEqual(after, before) {
				t.Fatalf("scheduler restoration changed values: %v\n%s", err, restored)
			}
			if !strings.HasPrefix(restored, userText) || !strings.Contains(restored, neighbor) {
				t.Fatalf("restoration changed unrelated source bytes:\n%s", restored)
			}
		})
	}
}

func TestCodexSchedulerTableEditsPreserveNativeBoundaries(t *testing.T) {
	for _, test := range []struct{ source, assignment, want string }{
		{"['agents'] # table\r\n\"max_depth\" = +3 # original\r\n[profiles.user]\r\nmax_depth = 9\r\n", "max_depth = 1", "['agents'] # table\r\nmax_depth = 1\r\n[profiles.user]\r\nmax_depth = 9\r\n"},
		{"[agents]\nexample = '''\nmax_depth = 9\n'''\nmax_depth = 3\n[[examples]]\nmax_depth = 8\n", "", "[agents]\nexample = '''\nmax_depth = 9\n'''\n[[examples]]\nmax_depth = 8\n"},
		{"[agents]", "", "[agents]"},
	} {
		got, err := setCodexTableAssignment(test.source, "agents", "max_depth", test.assignment)
		if err != nil || got != test.want {
			t.Fatalf("table edit = %q, %v; want %q", got, err, test.want)
		}
	}
	for _, source := range []string{"[agents\n", "[agents]\n[agents]\n", "[agents]\nmax_depth = 1\nmax_depth = 2\n"} {
		if _, err := setCodexTableAssignment(source, "agents", "max_depth", "max_depth = 1"); err == nil {
			t.Fatalf("ambiguous or malformed table accepted: %q", source)
		}
	}
}

func TestCodexSchedulerHelpersCoverAbsentAndMalformedShapes(t *testing.T) {
	original := "model_provider = \"native\"\n\n[agents]\nmax_threads = 9\n"
	projected, err := projectCodexScheduler(original)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"[agents]",
		"max_threads = 16 # managed by AIGW",
		"max_depth = 1 # managed by AIGW",
		"[features.multi_agent_v2]",
		"max_concurrent_threads_per_session = 16 # managed by AIGW",
	} {
		if !strings.Contains(projected, want) {
			t.Fatalf("projection lacks %q:\n%s", want, projected)
		}
	}
	captured, err := captureCodexScheduler(original)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := restoreCodexScheduler(projected, captured)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimRight(restored, "\n") != strings.TrimRight(original, "\n") {
		t.Fatalf("restore mismatch\nwant:\n%s\ngot:\n%s", original, restored)
	}

	if _, err := captureCodexScheduler("[agents\n"); err == nil {
		t.Fatal("capture accepted malformed TOML")
	}
	if _, err := projectCodexScheduler("[agents\n"); err == nil {
		t.Fatal("projection accepted malformed TOML")
	}
	if err := validateCodexSchedulerState(map[string]*int{"invalid": nil}); err == nil {
		t.Fatal("scheduler state validation accepted an invalid key")
	}
}

func TestCodexSchedulerHelpersCoverTableBoundariesAndHashing(t *testing.T) {
	text := "[agents]\nmax_depth = 4 # note\nother = 1\n\n[next]\nvalue = 2\n"
	start, end, err := codexTableBounds(text, "agents")
	if err != nil || start < 0 || text[start:end] != "[agents]\nmax_depth = 4 # note\nother = 1\n\n" {
		t.Fatalf("table bounds = %d, %d, %v", start, end, err)
	}
	if start, _, err := codexTableBounds(text, "missing"); err != nil || start >= 0 {
		t.Fatal("missing table reported present")
	}
	withoutTrailingNewline := "[agents]\nmax_depth = 4\n[next]"
	start, end, err = codexTableBounds(withoutTrailingNewline, "agents")
	if err != nil || start < 0 || withoutTrailingNewline[end:] != "[next]" {
		t.Fatalf("table without trailing newline ends at %d: %q", end, withoutTrailingNewline[end:])
	}
	if value, present, err := codexIntegerKey(text, "agents", "max_depth"); err != nil || !present || value != 4 {
		t.Fatalf("integer key = %d, %v, %v", value, present, err)
	}
	if _, present, err := codexIntegerKey(text, "agents", "unknown"); err != nil || present {
		t.Fatalf("missing integer key = %v, %v", present, err)
	}

	for _, test := range []struct{ source, table, assignment, want string }{
		{"[agents]", "agents", "max_depth = 1 # managed by AIGW", "[agents]\nmax_depth = 1 # managed by AIGW\n"},
		{"external = true", "agents", "max_depth = 1 # managed by AIGW", "external = true\n\n[agents]\nmax_depth = 1 # managed by AIGW\n"},
		{text, "missing", "", text},
	} {
		updated, err := setCodexTableAssignment(test.source, test.table, "max_depth", test.assignment)
		if err != nil || updated != test.want {
			t.Fatalf("table assignment in %q = %q, %v; want %q", test.source, updated, err, test.want)
		}
	}
	if got, err := removeEmptyCodexTable("[agents]\n# comment\n\n[next]\nvalue = 2\n", "agents"); err != nil || got != "[agents]\n# comment\n\n[next]\nvalue = 2\n" {
		t.Fatalf("comment-only table removal = %q", got)
	}
	if got, err := removeEmptyCodexTable("[agents]\n\n[next]\nvalue = 2\n", "agents"); err != nil || got != "[next]\nvalue = 2\n" {
		t.Fatalf("empty table removal = %q", got)
	}
	if got, err := removeEmptyCodexTable(text, "agents"); err != nil || got != text {
		t.Fatal("non-empty table was removed")
	}
}

func TestCodexSchedulerValidationAndHash(t *testing.T) {
	if err := validateCodexScheduler(projectedSchedulerFixture()); err != nil {
		t.Fatal(err)
	}
	drifted := strings.Replace(projectedSchedulerFixture(), "max_depth = 1", "max_depth = 2", 1)
	if err := validateCodexScheduler(drifted); err == nil {
		t.Fatal("scheduler validation accepted drift")
	}
	if codexSchedulerHash(projectedSchedulerFixture()) == codexSchedulerHash("") {
		t.Fatal("scheduler hash did not distinguish missing keys")
	}
}

func TestCodexSchedulerHelpersCoverRemainingErrorPaths(t *testing.T) {
	originalKeys := codexSchedulerKeys
	defer func() { codexSchedulerKeys = originalKeys }()

	codexSchedulerKeys = map[string]map[string]int{"agents": {"max_depth": 1}}
	if err := validateCodexScheduler("[agents]\nmax_depth = 1\n"); err != nil {
		t.Fatal(err)
	}
	if err := validateCodexScheduler("[agents]\nmax_depth = 2\n"); err == nil {
		t.Fatal("validation accepted a different scheduler value")
	}
	if err := validateCodexScheduler("[agents]\nmax_depth = 999999999999999999999999999999999999999999999999999999999999\n"); err == nil || !strings.Contains(err.Error(), "decimal number is too large") {
		t.Fatalf("scheduler integer overflow error = %v", err)
	}
	if _, err := captureCodexScheduler("[agents]\nmax_depth = 999999999999999999999999999999999999999999999999999999999999\n"); err == nil || !strings.Contains(err.Error(), "decimal number is too large") {
		t.Fatalf("scheduler capture overflow error = %v", err)
	}

	codexSchedulerKeys = map[string]map[string]int{"bad[": {"max_depth": 1}}
	if _, err := projectCodexScheduler(""); err == nil {
		t.Fatal("projection accepted an invalid table name")
	}
	value := 1
	if _, err := restoreCodexScheduler("", map[string]*int{"bad[.max_depth": &value}); err == nil {
		t.Fatal("restore accepted an invalid table name")
	}
}

func TestCodexSchedulerRejectsMalformedKeyInspection(t *testing.T) {
	if _, err := codexKeyPresent("[agents\n", "agents", "max_threads"); err == nil {
		t.Fatal("codexKeyPresent accepted malformed TOML")
	}
}

func projectedSchedulerFixture() string {
	return "[agents]\nmax_threads = 16\nmax_depth = 1\n\n[features.multi_agent_v2]\nmax_concurrent_threads_per_session = 16\n"
}

// TestCodexSchedulerBindsOneKeyOfTheAliasPairPerTable pins the reason the
// projected key set changed: Codex reads [agents].max_threads as the session
// concurrency field and max_concurrent_threads_per_session as its retired alias,
// so a table declaring both is one field declared twice and Codex refuses to
// start. AIGW must therefore clear the alias it once projected.
func TestCodexSchedulerBindsOneKeyOfTheAliasPairPerTable(t *testing.T) {
	legacy := "[agents]\nmax_concurrent_threads_per_session = 7\nmax_depth = 3\n"
	projected, err := projectCodexScheduler(legacy)
	if err != nil {
		t.Fatal(err)
	}
	start, end, err := codexTableBounds(projected, "agents")
	if err != nil || start < 0 {
		t.Fatalf("projection lost the agents table:\n%s", projected)
	}
	agents := projected[start:end]
	if !strings.Contains(agents, "max_threads = 16 # managed by AIGW") {
		t.Fatalf("agents table does not bind max_threads:\n%s", agents)
	}
	if strings.Contains(agents, "max_concurrent_threads_per_session") {
		t.Fatalf("agents table still declares the retired alias beside max_threads:\n%s", agents)
	}
	if value, present, err := codexIntegerKey(projected, "features.multi_agent_v2", "max_concurrent_threads_per_session"); err != nil || !present || value != codexSessionConcurrency {
		t.Fatalf("feature-gated key = %d, %v, %v", value, present, err)
	}
	if err := validateCodexTOML(projected); err != nil {
		t.Fatalf("projection is not parseable TOML: %v\n%s", err, projected)
	}
	if err := validateCodexScheduler(projected); err != nil {
		t.Fatal(err)
	}
	// The alias the projection cleared is still recorded, so a restore returns the
	// user's own value rather than dropping it.
	captured, err := captureCodexScheduler(legacy)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := restoreCodexScheduler(projected, captured)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimRight(restored, "\n") != strings.TrimRight(legacy, "\n") {
		t.Fatalf("restore mismatch\nwant:\n%s\ngot:\n%s", legacy, restored)
	}
	// Validation must no longer demand the retired alias: the old projected shape
	// is now a scheduler mismatch, not a match.
	if err := validateCodexScheduler("[agents]\nmax_concurrent_threads_per_session = 16\nmax_depth = 1\n\n[features.multi_agent_v2]\nmax_concurrent_threads_per_session = 16\n"); err == nil {
		t.Fatal("validation accepted the retired [agents] alias as the projected key")
	}
}

func TestCodexSchedulerHashAdmitsOnlyCurrentProjection(t *testing.T) {
	current := projectedSchedulerFixture()
	if !codexSchedulerHashMatches(codexSchedulerHash(current), current) {
		t.Fatal("the current projection hash was rejected")
	}
	if codexSchedulerHashMatches("", current) {
		t.Fatal("an absent projection hash proved ownership")
	}
	if codexSchedulerHashMatches("foreign", current) {
		t.Fatal("a foreign hash was accepted")
	}
}

func TestCodexReconciliationRecognizesOwnedState(t *testing.T) {
	state := codexState{
		ProjectionMode: ProjectionFullSelection,
		WriterID:       ProjectionWriterID,
		TransactionID:  "transaction",
	}
	data, err := adapter.EncodeJSON(state)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := codexStateForTarget(platform.FileSnapshot{Exists: true, Data: data})
	if err != nil || parsed.TransactionID != state.TransactionID {
		t.Fatalf("state = %#v, err=%v", parsed, err)
	}

	config := t.TempDir() + "/config.toml"
	if transactionID := newCodexTransactionID(); len(transactionID) != 32 {
		t.Fatalf("transaction ID = %q", transactionID)
	}
	if absent, err := codexStateForTarget(platform.FileSnapshot{}); err != nil || !reflect.DeepEqual(absent, codexState{}) {
		t.Fatalf("absent state = %#v, err %v", absent, err)
	}
	if _, err := codexStateForTarget(platform.FileSnapshot{Exists: true, Data: []byte("{")}); err == nil {
		t.Fatal("invalid state JSON was accepted")
	}
	if _, err := normalizeCodexTargets([]TargetRef{{}}, true); err == nil {
		t.Fatal("incomplete target was accepted")
	}
	if _, err := normalizeCodexTargets([]TargetRef{HomeTarget(config), HomeTarget(config)}, true); err == nil {
		t.Fatal("duplicate target was accepted")
	}
	if _, err := codexStateForTarget(platform.FileSnapshot{Exists: true, Data: []byte(`{"projection_mode":"full_selection"}`)}); err == nil {
		t.Fatal("incomplete state attribution was accepted")
	}
	if _, err := codexStateForTarget(platform.FileSnapshot{Exists: true, Data: []byte(`{"projection_mode":"other","writer_id":"aigw-cli","transaction_id":"x"}`)}); err == nil {
		t.Fatal("unsupported projection mode was accepted")
	}
	if _, err := codexStateForTarget(platform.FileSnapshot{Exists: true, Data: []byte(`{"projection_mode":"full_selection","writer_id":"foreign","transaction_id":"x"}`)}); err == nil {
		t.Fatal("foreign writer was accepted")
	}
}

func TestCodexReconciliationRejectsManagedDrift(t *testing.T) {
	driftPath := t.TempDir() + "/drift.toml"
	driftRuntime := atomicTestRuntime()
	driftRuntime.ModelLabel = "P"
	if err := os.WriteFile(driftPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReconcileConfigs(nil, []TargetRef{HomeTarget(driftPath)}, driftRuntime, driftRuntime, false); err != nil {
		t.Fatal(err)
	}
	driftData, err := os.ReadFile(driftPath)
	if err != nil {
		t.Fatal(err)
	}
	driftText := strings.Replace(string(driftData), `name = "AIGW: P"`, `name = "AIGW: changed"`, 1)
	if err := os.WriteFile(driftPath, []byte(driftText), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReconcileConfigs(nil, []TargetRef{HomeTarget(driftPath)}, driftRuntime, driftRuntime, false); err == nil {
		t.Fatal("sync unexpectedly repaired drift")
	}
	if after, err := os.ReadFile(driftPath); err != nil || string(after) != driftText {
		t.Fatalf("rejected drift changed configuration: %q, %v", after, err)
	}
}

func TestCodexReconciliationRejectsMalformedHelpers(t *testing.T) {
	if _, err := codexManagedBlockForProviderIn(codexBegin+"\n"+codexEnd, modelProviderAIGW); err == nil {
		t.Fatal("managed block without provider table was accepted")
	}
	if _, err := codexManagedBlockForProviderIn(codexBegin+"\n[model_providers.aigw]\n", modelProviderAIGW); err == nil {
		t.Fatal("incomplete managed block was accepted")
	}
	if got := removeCodexProviderMarkers("plain"); got != "plain" {
		t.Fatalf("plain text changed: %q", got)
	}
	if _, err := restoreModelSelection("plain", `model = "native"`); err == nil {
		t.Fatal("restoration accepted invalid TOML")
	}
}

// TestCodexRejectsAReappearingRetiredAliasAfterProjection pins the invariant that
// AIGW owns the *absence* of [agents].max_concurrent_threads_per_session, not only
// the value of the key it projects. Codex rejects a table carrying both members of
// the pair, so an alias that reappears after projection recreates exactly the shape
// this change exists to prevent. The invariant is that the key does not exist, so
// the table walks every TOML value type a user could reintroduce it with: detecting
// only an integer would let a string, boolean, or array value pass as absent.
// For each shape, validation must report the drift, the ownership hash must read it
// as drift, sync and disable must refuse instead of overwriting, and nothing may
// clean the key on the user's behalf.
func TestCodexRejectsAReappearingRetiredAliasAfterProjection(t *testing.T) {
	for _, testCase := range []struct {
		name  string
		value string
	}{
		{name: "integer", value: "16"},
		{name: "string", value: "\"16\""},
		{name: "boolean", value: "true"},
		{name: "array", value: "[16]"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			path := t.TempDir() + "/configuration.toml"
			original := "model_provider = \"native\"\n\n[agents]\nmax_threads = 6\n"
			if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
				t.Fatal(err)
			}
			runtime := atomicTestRuntime()
			if _, err := ReconcileConfigs(nil, []TargetRef{HomeTarget(path)}, runtime, runtime, false); err != nil {
				t.Fatal(err)
			}
			projected, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			// Positive control: without it, every assertion below could pass on a
			// fixture that was never a valid current projection in the first place.
			if err := ValidateConfig(path, runtime); err != nil {
				t.Fatalf("the fixture is not a valid current projection: %v", err)
			}

			injected := strings.Replace(string(projected), "max_threads = 16 # managed by AIGW", "max_threads = 16 # managed by AIGW\nmax_concurrent_threads_per_session = "+testCase.value, 1)
			if injected == string(projected) {
				t.Fatalf("the projection no longer carries the key this test injects beside:\n%s", projected)
			}
			if err := validateCodexTOML(injected); err != nil {
				t.Fatalf("the alias pair must be a semantic duplicate Codex parses, not a TOML error: %v", err)
			}
			if err := os.WriteFile(path, []byte(injected), 0o600); err != nil {
				t.Fatal(err)
			}

			// The reappearing alias is an outside edit, so validation reports the
			// same ownership conflict that makes synchronization refuse.
			err = ValidateConfig(path, runtime)
			if _, conflict := errors.AsType[*adapter.ConflictError](err); !conflict || !strings.Contains(err.Error(), "scheduler keys changed") {
				t.Fatalf("validation accepted the reappearing retired alias: %v", err)
			}
			if codexSchedulerHashMatches(codexSchedulerHash(string(projected)), injected) {
				t.Fatal("the ownership hash read the reappearing alias as AIGW's own projection")
			}
			if _, err := ReconcileConfigs(nil, []TargetRef{HomeTarget(path)}, runtime, runtime, false); err == nil || !strings.Contains(err.Error(), "scheduler keys changed") {
				t.Fatalf("sync overwrote the drifted table instead of refusing: %v", err)
			}
			if _, err := ReconcileConfigs([]TargetRef{HomeTarget(path)}, nil, domain.Runtime{}, domain.Runtime{}, false); err == nil || !strings.Contains(err.Error(), "scheduler keys changed") {
				t.Fatalf("disable overwrote the drifted table instead of refusing: %v", err)
			}
			// Every path above must report the drift, never clean it: the alias may
			// be the user's own line, and validation only reads configuration.
			unchanged, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(unchanged) != injected {
				t.Fatalf("a refusing path still edited the file:\n%s", unchanged)
			}
		})
	}
}

// A configuration that declares scheduler keys as root dotted assignments gets
// them updated in place, without a table header that would redeclare them, and
// a comment-only table the user left is not removed.
func TestCodexSchedulerWritesDottedRootAssignmentsInPlace(t *testing.T) {
	const original = "agents.max_threads = 4\nagents.max_depth = 2\n# note\n[profiles.user]\nmodel = 'x'\n"
	projected, err := projectCodexScheduler(original)
	if err != nil {
		t.Fatal(err)
	}
	const want = "agents.max_threads = 16 # managed by AIGW\nagents.max_depth = 1 # managed by AIGW\n# note\n[profiles.user]\nmodel = 'x'\n\n[features.multi_agent_v2]\nmax_concurrent_threads_per_session = 16 # managed by AIGW\n"
	if projected != want {
		t.Fatalf("dotted projection =\n%q\nwant\n%q", projected, want)
	}
	if err := validateCodexScheduler(projected); err != nil {
		t.Fatal(err)
	}
	restored, err := restoreCodexScheduler(projected, map[string]*int{
		"agents.max_threads":                                         new(4),
		"agents.max_depth":                                           new(2),
		"agents.max_concurrent_threads_per_session":                  nil,
		"features.multi_agent_v2.max_concurrent_threads_per_session": nil,
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimRight(restored, "\n") != strings.TrimRight(original, "\n") {
		t.Fatalf("dotted restore =\n%q\nwant\n%q", restored, original)
	}
}

// A root dotted table with one declared key accepts the other keys AIGW adds,
// dotted beside it, with or without a final line ending.
func TestCodexSchedulerAddsDottedKeysBesideOneDeclaredKey(t *testing.T) {
	for _, original := range []string{
		"agents.max_threads = 4\n",
		"agents.max_threads = 4",
	} {
		projected, err := projectCodexScheduler(original)
		if err != nil {
			t.Fatalf("projection of %q: %v", original, err)
		}
		if err := validateCodexScheduler(projected); err != nil {
			t.Fatalf("projected %q:\n%s\n%v", original, projected, err)
		}
		if !strings.Contains(projected, "agents.max_depth = 1 # managed by AIGW") || strings.Contains(projected, "[agents]") {
			t.Fatalf("dotted projection of %q =\n%s", original, projected)
		}
		restored, err := restoreCodexScheduler(projected, map[string]*int{
			"agents.max_threads":                                         new(4),
			"agents.max_depth":                                           nil,
			"agents.max_concurrent_threads_per_session":                  nil,
			"features.multi_agent_v2.max_concurrent_threads_per_session": nil,
		})
		if err != nil {
			t.Fatal(err)
		}
		if strings.TrimRight(restored, "\n") != strings.TrimRight(original, "\n") {
			t.Fatalf("dotted restore of %q = %q", original, restored)
		}
	}
}

// A trailing comment that the user wrote on a root dotted assignment survives
// projection and restoration, without keeping AIGW's marker.
func TestCodexSchedulerKeepsDottedAssignmentComments(t *testing.T) {
	const original = "agents.max_threads = 4 # laptop limit\nagents.max_depth = 2\n# note\n[profiles.user]\nmodel = 'x'\n"
	projected, err := projectCodexScheduler(original)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(projected, "agents.max_threads = 16 # managed by AIGW # laptop limit\n") {
		t.Fatalf("dotted projection lost the comment:\n%s", projected)
	}
	if again, err := projectCodexScheduler(projected); err != nil || again != projected {
		t.Fatalf("a second projection changed the comment:\n%s\n%v", again, err)
	}
	restored, err := restoreCodexScheduler(projected, map[string]*int{
		"agents.max_threads":                                         new(4),
		"agents.max_depth":                                           new(2),
		"agents.max_concurrent_threads_per_session":                  nil,
		"features.multi_agent_v2.max_concurrent_threads_per_session": nil,
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimRight(restored, "\n") != strings.TrimRight(original, "\n") {
		t.Fatalf("dotted restore =\n%q\nwant\n%q", restored, original)
	}
}

// A table whose header carries a user comment is kept when its last managed
// key is withdrawn.
func TestCodexSchedulerKeepsACommentedTableHeader(t *testing.T) {
	const source = "[agents] # local limits\nmax_threads = 16 # managed by AIGW\nmax_depth = 1 # managed by AIGW\n\n[profiles.user]\nmodel = 'x'\n"
	restored, err := restoreCodexScheduler(source, map[string]*int{
		"agents.max_threads":                                         nil,
		"agents.max_depth":                                           nil,
		"agents.max_concurrent_threads_per_session":                  nil,
		"features.multi_agent_v2.max_concurrent_threads_per_session": nil,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(restored, "[agents] # local limits\n") {
		t.Fatalf("commented table header was removed:\n%s", restored)
	}
	if got, err := removeEmptyCodexTable("[agents] # local limits\n\n[next]\nvalue = 2\n", "agents"); err != nil || got != "[agents] # local limits\n\n[next]\nvalue = 2\n" {
		t.Fatalf("commented table removal = %q, %v", got, err)
	}
}
