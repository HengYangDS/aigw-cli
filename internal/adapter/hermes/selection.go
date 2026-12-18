package hermes

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/platform"

	"go.yaml.in/yaml/v4"
)

// Selection is Hermes' own selected provider entry and model.
type Selection struct {
	Provider string
	Model    string
}

// selectionKind says what Hermes' own model block selects among the provider
// entries that AIGW owns.
type selectionKind int

const (
	// kindListed is an owned entry, with that entry's address and mode, and a
	// model that the entry lists: a choice that AIGW can follow.
	kindListed selectionKind = iota
	// kindUnlisted is an owned entry, with that entry's address and mode, and
	// a model that the entry does not list.
	kindUnlisted
	// kindEdited is an owned entry whose address or mode the block changed:
	// an edit of an endpoint, not a choice of a model.
	kindEdited
	// kindForeign is no owned entry: another provider's selection, or no
	// selection that AIGW can read.
	kindForeign
)

// classifySelection reads Hermes' own selection and says what it selects.
func classifySelection(root *yaml.Node, state ownership) (Selection, selectionKind) {
	model := lookupValue(root, "model")
	selection := Selection{Provider: scalar(lookupValue(model, "provider")), Model: scalar(lookupValue(model, "default"))}
	if !slices.Contains(state.ProviderIDs, selection.Provider) {
		return selection, kindForeign
	}
	provider := lookupValue(lookupValue(root, "providers"), selection.Provider)
	for _, keys := range [][2]string{{"base_url", "base_url"}, {"api_mode", "transport"}} {
		actual, owned := lookupValue(model, keys[0]), lookupValue(provider, keys[1])
		if actual == nil || owned == nil || scalar(actual) != scalar(owned) {
			return selection, kindEdited
		}
	}
	models := lookupValue(provider, "models")
	if lookupValue(model, "default") == nil || models == nil {
		return selection, kindEdited
	}
	// An entry's models are a mapping from model ID, or a list of IDs in a file
	// that an earlier release wrote; one reader serves both.
	if slices.Contains(modelIDs(models), selection.Model) {
		return selection, kindListed
	}
	return selection, kindUnlisted
}

// ObserveSelection reports Hermes' own selection when the operator changed it
// to another listed model of a provider entry that AIGW owns and nothing else
// that AIGW owns changed. It reports nothing when the owned settings are
// unchanged or absent. A selection that is the only difference and that AIGW
// cannot follow is an unfollowedSelectionError; any other difference, an
// edited address or mode of the selection included, is an outside edit.
func ObserveSelection(path string) (Selection, bool, error) {
	file, err := observe(path)
	return file.selection, file.changed, err
}

// observed is one reading of Hermes' file and of AIGW's record of it: the
// choice that ObserveSelection reports, and for a write of the record alone
// the file as parsed, the record, and the record's file as it was read.
type observed struct {
	selection Selection
	changed   bool
	root      *yaml.Node
	state     ownership
	record    platform.FileSnapshot
}

// observe reads Hermes' file at path and AIGW's record of it once, as
// ObserveSelection reports them.
func observe(path string) (observed, error) {
	config, err := adapter.CaptureTarget(path, true)
	if err != nil {
		return observed{}, err
	}
	file, err := fileOf(path, true)
	if err != nil {
		return observed{}, err
	}
	record, err := adapter.CaptureTarget(file+adapter.StateSuffix, true)
	if err != nil || !record.Exists {
		return observed{}, err
	}
	if !config.Exists {
		return observed{}, missingWithRecord(path)
	}
	root, err := parse(config.Data)
	if err != nil {
		return observed{}, err
	}
	state, err := readOwnershipRecord(file, record.Data)
	if err != nil {
		return observed{}, err
	}
	owned, err := managedBytes(root, state.ProviderIDs)
	if err != nil {
		return observed{}, err
	}
	if platform.SHA256(owned) == state.ManagedDigest {
		return observed{}, nil
	}
	if !onlySelectionDiffers(root, state) {
		return observed{}, errExternalEdit
	}
	switch selection, kind := classifySelection(root, state); kind {
	case kindListed:
		return observed{selection: selection, changed: true, root: root, state: state, record: record}, nil
	case kindUnlisted, kindForeign:
		return observed{}, &unfollowedSelectionError{Selection: selection}
	case kindEdited:
	}
	return observed{}, errExternalEdit
}

// unfollowedSelectionError reports that Hermes' own selection is the only
// owned value that differs from the record, and that AIGW cannot follow it:
// it names a model that its provider entry does not list, or a provider
// entry that AIGW does not own.
type unfollowedSelectionError struct {
	Selection
}

func (e *unfollowedSelectionError) Error() string {
	return fmt.Sprintf("Hermes selects model %q of provider %q, which AIGW's catalog does not list", e.Model, e.Provider)
}

// scalar is a node's value, following an alias to the scalar it names, or ""
// for an absent node.
func scalar(node *yaml.Node) string {
	node = deref(node)
	if node == nil {
		return ""
	}
	return node.Value
}

var errExternalEdit = adapter.NewConflictError(
	"managed Hermes settings changed outside AIGW; refusing to overwrite user edits",
	adapter.UndoOutsideEdit("Hermes"), nil)

// missingWithRecord refuses a Hermes configuration file at path that was
// deleted while AIGW's record of it remains.
func missingWithRecord(path string) error {
	return adapter.MissingWithRecord("Hermes", path, path+adapter.StateSuffix, "")
}

// readOwnershipRecord decodes AIGW's record of the Hermes configuration at path.
func readOwnershipRecord(path string, data []byte) (ownership, error) {
	state, err := decodeOwnership(data)
	if err != nil {
		return state, adapter.UnreadableRecord(path+adapter.StateSuffix, err)
	}
	return state, nil
}

func decodeOwnership(data []byte) (ownership, error) {
	var state ownership
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&state); err != nil {
		return state, errors.Join(errors.New("invalid Hermes ownership record"), err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) || state.Version != 2 || state.ManagedDigest == "" || len(state.ProviderIDs) == 0 {
		return state, errors.New("invalid Hermes ownership record")
	}
	return state, nil
}

// onlySelectionDiffers proves that nothing but Hermes' selection differs from
// the record: replacing the selection with some owned provider and model
// reproduces the recorded owned settings. It says nothing about what the
// selection itself names, which classifySelection reads.
func onlySelectionDiffers(root *yaml.Node, state ownership) bool {
	providers := lookupValue(root, "providers")
	for _, providerID := range state.ProviderIDs {
		owned := lookupValue(providers, providerID)
		baseURL, transport := lookupValue(owned, "base_url"), lookupValue(owned, "transport")
		if baseURL == nil || transport == nil {
			continue
		}
		for _, candidate := range modelIDs(lookupValue(owned, "models")) {
			replacement := mapping()
			setString(replacement, "provider", providerID)
			setString(replacement, "default", candidate)
			setString(replacement, "base_url", scalar(baseURL))
			setString(replacement, "api_mode", scalar(transport))
			probe := mapping()
			setField(probe, "model", replacement)
			setField(probe, "providers", providers)
			if proven, err := managedBytes(probe, state.ProviderIDs); err == nil && platform.SHA256(proven) == state.ManagedDigest {
				return true
			}
		}
	}
	return false
}

// selects reports whether the file's own selection names this provider entry
// and model.
func (selection Selection) selects(root *yaml.Node) bool {
	model := lookupValue(root, "model")
	return scalar(lookupValue(model, "provider")) == selection.Provider && scalar(lookupValue(model, "default")) == selection.Model
}
