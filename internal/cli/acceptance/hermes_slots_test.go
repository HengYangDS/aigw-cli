package cli_test

import (
	"reflect"
	"testing"

	"go.yaml.in/yaml/v4"
)

// hermesSlot is the provider and model of one of Hermes' auxiliary slots.
type hermesSlot struct {
	Provider string `yaml:"provider"`
	Model    string `yaml:"model"`
}

// requireHermesChoiceKept requires that Hermes' file at target holds what
// before held, apart from the auxiliary slots, and that every slot that AIGW
// owns names want: a synchronization that follows Hermes' own choice moves
// only the slots to the chosen family's auxiliary model.
func requireHermesChoiceKept(t *testing.T, target string, before []byte, want hermesSlot) {
	t.Helper()
	decode := func(data []byte) (map[string]any, map[string]hermesSlot) {
		var document map[string]any
		var slots struct {
			Auxiliary map[string]hermesSlot `yaml:"auxiliary"`
		}
		if err := yaml.Unmarshal(data, &document); err != nil {
			t.Fatal(err)
		}
		if err := yaml.Unmarshal(data, &slots); err != nil {
			t.Fatal(err)
		}
		withoutAuxiliaryRoutes(document)
		return document, slots.Auxiliary
	}
	wantDocument, _ := decode(before)
	gotDocument, slots := decode(readFile(t, target))
	if !reflect.DeepEqual(gotDocument, wantDocument) {
		t.Fatal("synchronization changed Hermes' file beyond the routes of its auxiliary slots")
	}
	for _, task := range []string{"approval", "title_generation", "compression"} {
		if slots[task] != want {
			t.Fatalf("Hermes' %s slot = %+v, want %+v", task, slots[task], want)
		}
	}
}

// withoutAuxiliaryRoutes removes from a decoded Hermes configuration the
// provider and model of each auxiliary slot that AIGW writes, the only keys of
// the auxiliary section that a synchronization may change, and the
// containers that hold nothing more.
func withoutAuxiliaryRoutes(document map[string]any) {
	auxiliary, _ := document["auxiliary"].(map[string]any)
	for _, task := range []string{"approval", "title_generation", "compression"} {
		slot, _ := auxiliary[task].(map[string]any)
		delete(slot, "provider")
		delete(slot, "model")
		if slot != nil && len(slot) == 0 {
			delete(auxiliary, task)
		}
	}
	if auxiliary != nil && len(auxiliary) == 0 {
		delete(document, "auxiliary")
	}
}

// hermesApartFromAuxiliaryRoutes is Hermes' file decoded without the routes of
// its auxiliary slots, the settings that AIGW's record of owned settings
// covers; nil for a missing file.
func hermesApartFromAuxiliaryRoutes(t *testing.T, file []byte) any {
	t.Helper()
	if file == nil {
		return nil
	}
	var document map[string]any
	if err := yaml.Unmarshal(file, &document); err != nil {
		t.Fatal(err)
	}
	withoutAuxiliaryRoutes(document)
	return document
}
