package claudedesktop

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/terminal"
)

// userDesktop gives Claude Desktop the user's own deployment mode and profile
// before AIGW projects, and returns the paths and the request.
func userDesktop(t *testing.T) (Paths, Desired) {
	t.Helper()
	paths, desired := desktopFixture(t)
	if _, err := Prepare(paths, nil); err != nil {
		t.Fatal(err)
	}
	withdrawal, err := Prepare(paths, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := withdrawal.Apply(); err != nil {
		t.Fatal(err)
	}
	writeJSON(t, paths.StandardConfig, map[string]any{"deploymentMode": "1p", "preferences": map[string]any{"keep": true}})
	writeJSON(t, paths.ThirdPartyConfig, map[string]any{"deploymentMode": "1p"})
	writeJSON(t, paths.Metadata, map[string]any{"appliedId": "mine", "entries": []any{map[string]any{"id": "mine", "name": "Mine"}}})
	applyProjection(t, paths, desired)
	return paths, desired
}

// With the profile file gone and the record intact, a withdrawal restores the
// user's deployment mode and selected profile from the record, keeps the
// user's own entries and removes the record. A projection refuses, naming
// withdrawal as the step that keeps the user's settings, and before aigw.toml
// exists, where no command withdraws, the profile restored from a copy.
func TestAWithdrawalRestoresTheRecordedSettingsWithoutTheProfile(t *testing.T) {
	paths, desired := userDesktop(t)
	if err := os.Remove(paths.Profile); err != nil {
		t.Fatal(err)
	}
	_, err := Prepare(paths, &desired)
	if problem := terminal.ProblemFor(err); !strings.Contains(problem.Fix, "aigw client disable claude-desktop") {
		t.Fatalf("a projection without the profile = %+v", problem)
	}
	want := "Restore " + filepath.Base(paths.Profile) + " in its folder from a copy of it, then run the same command again."
	if problem := terminal.ProblemFor(adapter.BeforeConfiguration(err)); problem.Fix != want {
		t.Fatalf("a projection without the profile or aigw.toml = %+v", problem)
	}
	withdrawal, err := Prepare(paths, nil)
	if err != nil || withdrawal.Action != ActionRestore {
		t.Fatalf("the withdrawal = %#v, %v", withdrawal, err)
	}
	if _, err := withdrawal.Apply(); err != nil {
		t.Fatal(err)
	}
	if got := readJSON(t, paths.StandardConfig); got["deploymentMode"] != "1p" || got["preferences"] == nil {
		t.Fatalf("the standard configuration = %#v", got)
	}
	if got := readJSON(t, paths.ThirdPartyConfig); got["deploymentMode"] != "1p" {
		t.Fatalf("the third-party configuration = %#v", got)
	}
	metadata := readJSON(t, paths.Metadata)
	if entries, _ := metadata["entries"].([]any); metadata["appliedId"] != "mine" || len(entries) != 1 {
		t.Fatalf("the file list = %#v", metadata)
	}
	if _, err := os.Stat(paths.State); !os.IsNotExist(err) {
		t.Fatalf("the record after the withdrawal: %v", err)
	}
}

// A withdrawal without the profile still refuses when a setting that AIGW
// recorded was changed outside it, naming the setting.
func TestAWithdrawalWithoutTheProfileRefusesAChangedSetting(t *testing.T) {
	paths, _ := userDesktop(t)
	if err := os.Remove(paths.Profile); err != nil {
		t.Fatal(err)
	}
	writeJSON(t, paths.StandardConfig, map[string]any{"deploymentMode": "1p"})
	if _, err := Prepare(paths, nil); err == nil || !strings.Contains(err.Error(), "deployment mode") {
		t.Fatalf("the withdrawal = %v", err)
	}
}

// A withdrawal without AIGW's record refuses when AIGW's profile or its entry
// in _meta.json remains, naming the file and the record, and changes no file.
// A folder that holds none of AIGW's content withdraws as unchanged.
func TestAWithdrawalWithoutTheRecordRefusesAProfileThatRemains(t *testing.T) {
	paths, _ := desktopFixture(t)
	before := map[string][]byte{}
	for _, path := range []string{paths.Profile, paths.StandardConfig, paths.ThirdPartyConfig, paths.Metadata} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		before[path] = data
	}
	if err := os.Remove(paths.State); err != nil {
		t.Fatal(err)
	}
	_, err := Prepare(paths, nil)
	problem := terminal.ProblemFor(err)
	if !strings.Contains(problem.Title, filepath.Base(paths.Profile)) || !strings.Contains(problem.Title, filepath.Base(paths.State)) {
		t.Fatalf("the refusal = %+v", problem)
	}
	if !strings.Contains(problem.Fix, filepath.Base(paths.State)) {
		t.Fatalf("the fix = %q", problem.Fix)
	}
	for path, want := range before {
		if got, _ := os.ReadFile(path); string(got) != string(want) {
			t.Fatalf("the refusal changed %s", path)
		}
	}
	if _, err := os.Stat(paths.State); !os.IsNotExist(err) {
		t.Fatalf("the refusal wrote the record: %v", err)
	}
}

// A folder that holds no AIGW profile or entry withdraws as unchanged.
func TestAWithdrawalWithoutTheRecordLeavesANewFolderUnchanged(t *testing.T) {
	paths := PathsForLibrary(filepath.Join(t.TempDir(), "Claude-3p", "configLibrary"))
	plan, err := Prepare(paths, nil)
	if err != nil || plan.Action != ActionUnchanged {
		t.Fatalf("the withdrawal = %#v, %v", plan, err)
	}
}

func TestIncompleteOriginalStateIsRefusedWithoutChanges(t *testing.T) {
	root := t.TempDir()
	paths := PathsForLibrary(filepath.Join(root, "Claude-3p", "configLibrary"))
	desired := Desired{BaseURL: "https://gateway.example.test", CredentialExecutable: filepath.Join(root, "aigw"), Models: []Model{{Name: "model"}}}
	plan, err := Prepare(paths, &desired)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	stateBefore := readFileBytes(t, paths.State)
	for name, edit := range map[string]func(map[string]any){
		"no original": func(state map[string]any) { delete(state, "original") },
		"missing standard_mode": func(state map[string]any) {
			original, _ := state["original"].(map[string]any)
			delete(original, "standard_mode")
		},
		"missing existed": func(state map[string]any) {
			original, _ := state["original"].(map[string]any)
			delete(original, "metadata_exists")
		},
		"no digest": func(state map[string]any) { delete(state, "managed_sha256") },
	} {
		t.Run(name, func(t *testing.T) {
			statePath := filepath.Join(t.TempDir(), "state.json")
			data := stateBefore
			var state map[string]any
			if err := json.Unmarshal(data, &state); err != nil {
				t.Fatal(err)
			}
			edit(state)
			encoded, err := json.Marshal(state)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, statePath, encoded)
			if _, err := decodeOwnedState(paths.State, encoded); err == nil || !strings.Contains(err.Error(), "ownership state") {
				t.Fatalf("incomplete record accepted: %v", err)
			}
			// Withdraw against a real fixture whose record is incomplete.
			writeFile(t, paths.State, encoded)
			before := map[string][]byte{paths.Metadata: readFileBytes(t, paths.Metadata), paths.Profile: readFileBytes(t, paths.Profile)}
			if _, err := Prepare(paths, nil); err == nil || !strings.Contains(err.Error(), "ownership state") {
				t.Fatalf("withdrawal with incomplete record error = %v", err)
			}
			for path, want := range before {
				if got := readFileBytes(t, path); !bytes.Equal(got, want) {
					t.Fatalf("%s changed on refused withdrawal", path)
				}
			}
		})
	}
}

func TestWithdrawalRestoresOriginallyEmptyEntries(t *testing.T) {
	root := t.TempDir()
	paths := PathsForLibrary(filepath.Join(root, "Claude-3p", "configLibrary"))
	writeJSON(t, paths.Metadata, map[string]any{"entries": []any{}})
	desired := Desired{BaseURL: "https://gateway.example.test", CredentialExecutable: filepath.Join(root, "aigw"), Models: []Model{{Name: "model"}}}
	plan, err := Prepare(paths, &desired)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	withdrawal, err := Prepare(paths, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := withdrawal.Apply(); err != nil {
		t.Fatal(err)
	}
	got := readJSON(t, paths.Metadata)
	entries, ok := got["entries"].([]any)
	if !ok || len(entries) != 0 {
		t.Fatalf("withdrawn entries = %#v, want empty array", got["entries"])
	}
}
