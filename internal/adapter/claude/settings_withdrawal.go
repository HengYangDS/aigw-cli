package claude

import (
	"encoding/json"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/domain"
)

// withdrawal plans the removal of AIGW's settings from document, restoring
// the values that the first record holds and the settings that the record of
// owned settings holds. Without the first record nothing is AIGW's to remove,
// unless AIGW's credential helper is still there, which it refuses; the record
// of owned settings still says what each of its settings held before AIGW
// wrote it, including when a previous release withdrew the client after a
// rollback.
func (change settingsChange) withdrawal(document settingsDocument, previousModel string) (settingsChange, error) {
	var original originalSettings
	if change.stateBefore.Exists {
		var err error
		if original, err = change.withdrawRecorded(document, previousModel); err != nil {
			return settingsChange{}, err
		}
	} else if err := refuseUnrecordedWithdrawal(change.path, document); err != nil {
		return settingsChange{}, err
	}
	change, err := change.planOwnedSettings(document, domain.Runtime{})
	if err != nil {
		return settingsChange{}, err
	}
	change.plan = SettingsPlan{Action: SettingsActionRestore, Target: change.path, ownedKeys: change.planKeys != adapter.SettingsRecordUnchanged}
	if !change.stateBefore.Exists {
		if change.planKeys == adapter.SettingsRecordUnchanged {
			change.plan = SettingsPlan{Action: SettingsActionAlreadyRestored, Target: change.path}
			return change, nil
		}
		// Only the settings that a previous release left behind are AIGW's to
		// take back, and their entries alone say what to restore.
		change.settingsData, _ = adapter.EncodeJSON(document)
		return change, nil
	}
	// The first record owns whether the file existed before AIGW. Settings
	// that AIGW created and that hold nothing once its values are back are
	// removed. The record of owned settings is as planOwnedSettings planned
	// it: removed with its last entry, or kept with an entry that this release
	// does not know, which is never dropped.
	if !original.FileExisted && len(document) == 0 {
		change.removeSettings = true
		return change, nil
	}
	change.settingsData, _ = adapter.EncodeJSON(document)
	return change, nil
}

// withdrawRecorded restores into document the values that the first record
// holds and returns them. Without a selection, as in an uninstall of an
// unconfigured client, the model that AIGW projected, which the record of
// owned settings kept, is the one the managed digest covers.
func (change settingsChange) withdrawRecorded(document settingsDocument, previousModel string) (originalSettings, error) {
	state, err := readSettingsState(change.path, change.stateBefore.Data)
	if err != nil {
		return originalSettings{}, err
	}
	if previousModel == "" {
		record, err := adapter.ReadOwnedSettings(change.path, change.keysBefore)
		if err != nil {
			return originalSettings{}, err
		}
		if projected, ok := projectedModel(record); ok {
			previousModel = projected
		}
	}
	if !state.acceptModelPreference(document, previousModel) {
		return originalSettings{}, outsideEdit("managed Claude settings changed outside AIGW; refusing to remove user edits")
	}
	// The first record's values go back first, and the record of owned
	// settings then decides each of its settings against the settings as the
	// user has them, with no value to write.
	restoreOriginalSettings(document, state.Original)
	return state.Original, nil
}

// restoreOriginalSettings restores the values that the first record holds.
// The map is the record of owned keys' to restore, not the first record's.
func restoreOriginalSettings(document settingsDocument, original originalSettings) {
	restoreOptional(document, "apiKeyHelper", original.APIKeyHelper)
	restoreOptional(document, "model", original.Model)
	environment, _ := decodeEnvironment(document)
	for _, key := range managedEnvironmentKeys {
		value := original.Environment[key]
		if value.Present {
			environment[key] = append(json.RawMessage(nil), value.Value...)
		} else {
			delete(environment, key)
		}
	}
	if len(environment) == 0 {
		delete(document, "env")
	} else {
		document["env"], _ = json.Marshal(environment)
	}
}
