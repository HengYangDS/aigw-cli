package claude

import (
	"encoding/json"
	"errors"
	"maps"
	"strings"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/domain"
)

const (
	// ownedKeyModelOverrides is the record's key of the model map.
	ownedKeyModelOverrides = "modelOverrides"
	// auxiliaryModelVariable names the model of Claude Code's background work
	// and of its `haiku` alias.
	auxiliaryModelVariable = "ANTHROPIC_DEFAULT_HAIKU_MODEL"
	// ownedKeyAuxiliaryModel is the record's key of that variable in `env`.
	ownedKeyAuxiliaryModel = "env." + auxiliaryModelVariable
	// ownedKeyProjectedModel is the record's reserved key of the model that
	// the first record's digest covers. A withdrawal with no selection, as in
	// an uninstall of an unconfigured client, reads it to recognize a model
	// that the user changed after the projection.
	ownedKeyProjectedModel = "aigw.projectedModel"
)

// projectedModelEntry is the record's entry for the projected model: the
// digest of the written value and the model itself.
type projectedModelEntry struct {
	WrittenSHA256  string `json:"written_sha256"`
	ProjectedModel string `json:"projected_model"`
}

// projectedModel returns the model that the record says AIGW projected, and
// whether the record holds a well-formed entry for one.
func projectedModel(record adapter.OwnedSettings) (string, bool) {
	entry, present := record.Keys[ownedKeyProjectedModel]
	if !present {
		return "", false
	}
	var recorded projectedModelEntry
	if json.Unmarshal(entry, &recorded) != nil || recorded.ProjectedModel == "" {
		return "", false
	}
	value, _ := json.Marshal(recorded.ProjectedModel)
	if recorded.WrittenSHA256 != adapter.ValueDigest(value) {
		return "", false
	}
	return recorded.ProjectedModel, true
}

// recordProjectedModel sets the record's entry for the model that a
// projection of runtime writes into the settings, or drops it when runtime
// projects none, which is a withdrawal.
func recordProjectedModel(record adapter.OwnedSettings, runtime domain.Runtime) adapter.OwnedSettings {
	keys := make(map[string]json.RawMessage, len(record.Keys)+1)
	maps.Copy(keys, record.Keys)
	if runtime.UpstreamModel == "" {
		delete(keys, ownedKeyProjectedModel)
	} else {
		value, _ := json.Marshal(runtime.UpstreamModel)
		entry, _ := json.Marshal(projectedModelEntry{WrittenSHA256: adapter.ValueDigest(value), ProjectedModel: runtime.UpstreamModel})
		keys[ownedKeyProjectedModel] = entry
	}
	if len(keys) == 0 {
		keys = nil
	}
	record.Keys = keys
	return record
}

// ownedSetting is one setting that AIGW owns in Claude Code's settings
// through the record of owned settings: its key in the record, `env.NAME` for
// a variable of the settings' `env`, and how it meets a value that AIGW did
// not write.
type ownedSetting struct {
	key    string
	policy adapter.OwnedSettingPolicy
	// auxiliary marks a setting of the auxiliary model, which status reports.
	auxiliary bool
}

// ownedSettings are the settings that the record covers, in the order a
// transition decides them. The model map replaces the user's map and records
// it; the auxiliary model leaves a value that the user set as the user's.
var ownedSettings = []ownedSetting{
	{key: ownedKeyModelOverrides, policy: adapter.ReplaceForeign},
	{key: ownedKeyAuxiliaryModel, policy: adapter.YieldToUser, auxiliary: true},
}

// desired is the value that runtime needs for the setting, nil when it needs
// none: the map when a listed model serves an Anthropic model ID under
// another ID, and the auxiliary model's ID when the selection has one.
func (setting ownedSetting) desired(runtime domain.Runtime) json.RawMessage {
	switch setting.key {
	case ownedKeyModelOverrides:
		if overrides := modelOverrides(runtime); len(overrides) > 0 {
			return adapter.RawJSON(overrides)
		}
	case ownedKeyAuxiliaryModel:
		if runtime.Auxiliary.Present() {
			return adapter.RawJSON(runtime.Auxiliary.ID)
		}
	}
	return nil
}

// current is the setting's value in document, nil when it has none.
func (setting ownedSetting) current(document settingsDocument) json.RawMessage {
	if variable, inEnvironment := strings.CutPrefix(setting.key, "env."); inEnvironment {
		environment, _ := decodeEnvironment(document)
		return environment[variable]
	}
	return document[setting.key]
}

// put sets the setting in document to value, or removes it when value is
// absent. An `env` that holds nothing more goes, as withdrawal leaves it.
func (setting ownedSetting) put(document settingsDocument, value adapter.OptionalValue) {
	variable, inEnvironment := strings.CutPrefix(setting.key, "env.")
	if !inEnvironment {
		restoreOptional(document, setting.key, value)
		return
	}
	environment, _ := decodeEnvironment(document)
	if value.Present {
		environment[variable] = append(json.RawMessage(nil), value.Value...)
	} else {
		delete(environment, variable)
	}
	if len(environment) == 0 {
		delete(document, "env")
	} else {
		document["env"], _ = json.Marshal(environment)
	}
}

// decide applies the record's rule to the setting, once the entry of a
// setting that the user emptied has gone (adapter.ForgetVacated), and returns
// the record as the decision read it. A value that replaced AIGW's own map is
// an outside edit, which the transition refuses.
func (setting ownedSetting) decide(document settingsDocument, desired json.RawMessage, record adapter.OwnedSettings) (adapter.OwnedSettingAction, adapter.OwnedSettings, error) {
	current := setting.current(document)
	record = adapter.ForgetVacated(record, setting.key, current, setting.policy)
	action, err := adapter.DecideOwnedSetting(current, desired, record.Keys[setting.key], setting.policy)
	if errors.Is(err, adapter.ErrOwnedSettingEdited) {
		return action, record, outsideEdit("managed Claude settings changed outside AIGW; refusing to overwrite user edits")
	}
	return action, record, err
}

// apply writes into document what action leaves there: the selection's
// value, or the original that entry recorded. A setting that is not AIGW's,
// or that the user changed, stays as it is.
func (setting ownedSetting) apply(document settingsDocument, action adapter.OwnedSettingAction, desired, entry json.RawMessage) {
	switch action {
	case adapter.SettingWrite:
		setting.put(document, adapter.CaptureOptional(desired))
	case adapter.SettingRestore:
		recorded, _ := adapter.DecodeOwnedSetting(entry)
		setting.put(document, recorded.Original)
	case adapter.SettingLeave, adapter.SettingForget:
		// The value stays as the file holds it.
	}
}

// projectOwnedSettings decides every owned setting for runtime against
// record, writes the decisions into document and returns the record as the
// transition leaves it. A zero runtime needs no value, which is a withdrawal.
func projectOwnedSettings(document settingsDocument, runtime domain.Runtime, record adapter.OwnedSettings) (adapter.OwnedSettings, error) {
	for _, setting := range ownedSettings {
		desired := setting.desired(runtime)
		action, decided, err := setting.decide(document, desired, record)
		if err != nil {
			return record, err
		}
		record = decided
		entry := record.Keys[setting.key]
		if action != adapter.SettingLeave {
			record.Keys = adapter.RefreshOwnedSettings(record, setting.key, action, setting.current(document), desired)
		}
		setting.apply(document, action, desired, entry)
	}
	return record, nil
}

// unsynchronizedOwnedSetting reports whether a setting that AIGW would write
// for runtime differs from what document holds: drift that `aigw sync`
// repairs. A setting of the auxiliary model that trails the selection is
// pending, which auxiliarySlots reports, not drift.
func unsynchronizedOwnedSetting(document settingsDocument, runtime domain.Runtime, record adapter.OwnedSettings) (bool, error) {
	for _, setting := range ownedSettings {
		if setting.auxiliary {
			continue
		}
		desired := setting.desired(runtime)
		action, decided, err := setting.decide(document, desired, record)
		if err != nil {
			return false, err
		}
		switch action {
		case adapter.SettingWrite:
			if !adapter.SameJSON(setting.current(document), desired) {
				return true, nil
			}
		case adapter.SettingRestore:
			recorded, err := adapter.DecodeOwnedSetting(decided.Keys[setting.key])
			if err != nil {
				return false, err
			}
			if !adapter.SameJSON(setting.current(document), recorded.Original.Raw()) {
				return true, nil
			}
		case adapter.SettingLeave, adapter.SettingForget:
		}
	}
	return false, nil
}

// planOwnedSettings decides every owned setting for runtime against the
// record beside the settings, writes the decisions into document and plans
// the record: written when an entry changed, removed when none remains, left
// otherwise. A zero runtime needs no value, which is a withdrawal.
func (change settingsChange) planOwnedSettings(document settingsDocument, runtime domain.Runtime) (settingsChange, error) {
	record, err := adapter.ReadOwnedSettings(change.path, change.keysBefore)
	if err != nil {
		return settingsChange{}, err
	}
	if record, err = projectOwnedSettings(document, runtime, record); err != nil {
		return settingsChange{}, err
	}
	record = recordProjectedModel(record, runtime)
	change.planKeys = adapter.PlanOwnedSettings(change.keysBefore, record.Keys)
	if change.planKeys == adapter.SettingsRecordWritten {
		change.keysData = adapter.EncodeOwnedSettings(record.Keys)
	}
	change.plan.ownedKeys = change.planKeys != adapter.SettingsRecordUnchanged
	return change, nil
}

// auxiliarySlots reports each setting of the auxiliary model as document
// holds it for runtime: written when AIGW writes it, the user's when the user
// set it before AIGW wrote or changed it after, and pending when it holds an
// earlier value of AIGW's that the next synchronization replaces.
func auxiliarySlots(document settingsDocument, runtime domain.Runtime, record adapter.OwnedSettings) adapter.AuxiliaryStatus {
	var status adapter.AuxiliaryStatus
	for _, setting := range ownedSettings {
		if !setting.auxiliary {
			continue
		}
		desired := setting.desired(runtime)
		action, _, err := setting.decide(document, desired, record)
		switch {
		case err != nil:
		case action == adapter.SettingRestore:
			status.Pending = append(status.Pending, setting.key)
		case len(desired) == 0:
		case action == adapter.SettingLeave || action == adapter.SettingForget:
			status.UserSlots = append(status.UserSlots, setting.key)
		default:
			status.Written = append(status.Written, setting.key)
			if !adapter.SameJSON(setting.current(document), desired) {
				status.Pending = append(status.Pending, setting.key)
			}
		}
	}
	return status
}
