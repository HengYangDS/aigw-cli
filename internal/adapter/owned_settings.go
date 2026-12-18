package adapter

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"

	"aigw-cli/internal/platform"
)

// OwnedSettingsSuffix names the record of the settings that AIGW owns in a
// client file beyond what the file's first record covers. It is a record of
// its own because the first record beside a client file is a published
// contract with a strict reader, while this one keeps an entry that its own
// release does not know, so a later release can own one more setting without
// breaking an earlier one.
const OwnedSettingsSuffix = ".aigw-owned-keys.json"

// OwnedSettingsPath returns the record of owned settings beside the client
// file at path.
func OwnedSettingsPath(path string) string { return path + OwnedSettingsSuffix }

// OptionalValue is a setting's raw JSON value, or its absence.
type OptionalValue struct {
	Present bool            `json:"present"`
	Value   json.RawMessage `json:"value,omitempty"`
}

// OptionalValueShaped reports whether raw is an OptionalValue object as
// EncodeJSON writes it: a boolean present, and a value only when present.
func OptionalValueShaped(raw json.RawMessage) bool {
	var fields map[string]json.RawMessage
	if len(raw) == 0 || raw[0] != '{' || json.Unmarshal(raw, &fields) != nil || fields == nil {
		return false
	}
	for key := range fields {
		if key != "present" && key != "value" {
			return false
		}
	}
	present, ok := fields["present"]
	if !ok || bytes.Equal(bytes.TrimSpace(present), []byte("null")) {
		return false
	}
	var value bool
	if json.Unmarshal(present, &value) != nil {
		return false
	}
	_, hasValue := fields["value"]
	return value == hasValue
}

// CaptureOptional reports raw as an optional value: absent when raw is empty.
func CaptureOptional(raw json.RawMessage) OptionalValue {
	if len(raw) == 0 {
		return OptionalValue{}
	}
	return OptionalValue{Present: true, Value: append(json.RawMessage(nil), raw...)}
}

// Raw is the raw value that an optional value holds, nil when it is absent.
func (value OptionalValue) Raw() json.RawMessage {
	if !value.Present {
		return nil
	}
	return value.Value
}

// OwnedSettings is the record of owned settings. Keys holds each entry as it
// was read, so an entry of a later release is written back as it was and its
// setting is neither read nor written.
type OwnedSettings struct {
	Version  int                        `json:"version"`
	WriterID string                     `json:"writer_id"`
	Keys     map[string]json.RawMessage `json:"keys"`
}

// OwnedSetting is one entry of the record: what the setting held before AIGW
// wrote it, and a digest of what AIGW wrote. The digest is taken over the
// value's canonical JSON, because a previous release re-indents the file
// without changing the value.
type OwnedSetting struct {
	Original      OptionalValue `json:"original"`
	WrittenSHA256 string        `json:"written_sha256"`
}

// OwnedSettingPolicy is how a setting that AIGW owns meets a value that AIGW
// did not write.
type OwnedSettingPolicy int

const (
	// ReplaceForeign writes the selection's value over a value that AIGW did
	// not write, recording it as the original, and refuses a value that
	// replaced AIGW's own as an outside edit.
	ReplaceForeign OwnedSettingPolicy = iota
	// YieldToUser leaves a value that AIGW did not write as the user's: one
	// that was there before AIGW wrote is never written or recorded, and one
	// that replaced AIGW's own becomes the user's, its entry forgotten.
	YieldToUser
)

// OwnedSettingAction is what a transition does with one owned setting.
type OwnedSettingAction int

const (
	// SettingLeave leaves a setting that is not AIGW's as it is.
	SettingLeave OwnedSettingAction = iota
	// SettingWrite writes the selection's value and records its digest.
	SettingWrite
	// SettingRestore returns the setting to the value that AIGW recorded.
	SettingRestore
	// SettingForget leaves the setting as the user changed it and drops its
	// entry.
	SettingForget
)

// ErrOwnedSettingEdited reports a setting under ReplaceForeign whose value is
// neither what AIGW wrote, nor what it is about to write, nor the recorded
// original. The caller names the client in the conflict that it returns.
var ErrOwnedSettingEdited = errors.New("an owned setting changed outside AIGW")

// DecideOwnedSetting is the one rule that both a projection and a withdrawal
// follow: it says what to do with current, the file's value of the setting,
// when desired is the value the selection needs (nil for none) and entry is
// what the record holds for the setting.
func DecideOwnedSetting(current, desired, entry json.RawMessage, policy OwnedSettingPolicy) (OwnedSettingAction, error) {
	recorded, err := DecodeOwnedSetting(entry)
	if err != nil {
		return SettingLeave, err
	}
	desiredPresent := len(desired) > 0
	switch {
	case len(entry) == 0 && !desiredPresent:
		return SettingLeave, nil
	case len(entry) == 0 && policy == YieldToUser && len(current) > 0:
		return SettingLeave, nil
	case len(entry) == 0:
		return SettingWrite, nil
	}
	// A previous release re-indents every value without changing it, and a
	// projection takes a value off only to write the same one again while it
	// records it, so the current value may be either what AIGW recorded
	// before or what it wrote last.
	ours := ValueDigest(current) == recorded.WrittenSHA256
	switch {
	case !desiredPresent && (ours || SameJSON(recorded.Original.Raw(), current)):
		return SettingRestore, nil
	case ours && desiredPresent:
		return SettingWrite, nil
	// Under YieldToUser a value that replaced AIGW's own is the user's even
	// when it equals the desired one: writing it would make it AIGW's again,
	// and a later withdrawal would overwrite the user's choice.
	case policy == YieldToUser:
		return SettingForget, nil
	case desiredPresent && SameJSON(desired, current):
		return SettingWrite, nil
	}
	return SettingLeave, ErrOwnedSettingEdited
}

// ForgetVacated drops the entry of a setting under YieldToUser that holds no
// value. The value that AIGW wrote was removed, so the setting holds nothing
// of AIGW's or the user's: it is decided afresh, and a projection writes it
// with its absence as the original. A setting under ReplaceForeign keeps its
// entry, and the removal of its value is an outside edit.
func ForgetVacated(record OwnedSettings, key string, current json.RawMessage, policy OwnedSettingPolicy) OwnedSettings {
	if policy != YieldToUser || len(current) > 0 || len(record.Keys[key]) == 0 {
		return record
	}
	record.Keys = RefreshOwnedSettings(record, key, SettingForget, nil, nil)
	return record
}

// DecodeOwnedSetting decodes one entry of the record. An entry that is not an
// object of this shape is a record this program cannot read; a field that
// this release does not know is kept as the entry was read.
func DecodeOwnedSetting(entry json.RawMessage) (OwnedSetting, error) {
	var recorded OwnedSetting
	if len(entry) == 0 {
		return recorded, nil
	}
	if err := json.Unmarshal(entry, &recorded); err != nil {
		return OwnedSetting{}, fmt.Errorf("parse the entry of an owned setting: %w", err)
	}
	return recorded, nil
}

// RefreshOwnedSettings returns the record's entries as this transition writes
// them: an entry for key that AIGW wrote, no entry once the setting is back to
// its recorded original or the user's, an unchanged entry that this release
// does not know, and nil when no entry remains. An entry that AIGW wrote
// before keeps the original that it recorded first, so a later projection
// does not take AIGW's own value for the user's.
func RefreshOwnedSettings(record OwnedSettings, key string, action OwnedSettingAction, original, written json.RawMessage) map[string]json.RawMessage {
	keys := make(map[string]json.RawMessage, len(record.Keys))
	maps.Copy(keys, record.Keys)
	switch action {
	case SettingLeave:
		// The record keeps every entry as it was read.
	case SettingWrite:
		entry := OwnedSetting{Original: CaptureOptional(original), WrittenSHA256: ValueDigest(written)}
		if previous, kept := record.Keys[key]; kept {
			// The entry recorded what the file held before AIGW first wrote
			// the setting, which the file may by now hold AIGW's own value
			// at. It is kept even when that was no value: then the setting,
			// once nothing is written there, goes rather than holding AIGW's.
			if earlier, err := DecodeOwnedSetting(previous); err == nil {
				entry.Original = earlier.Original
			}
		}
		data, _ := json.Marshal(entry)
		keys[key] = data
	case SettingRestore, SettingForget:
		delete(keys, key)
	}
	if len(keys) == 0 {
		return nil
	}
	return keys
}

// OwnedSettingsDisposition is what a transition does with the record.
type OwnedSettingsDisposition int

const (
	// SettingsRecordUnchanged leaves the record as it is.
	SettingsRecordUnchanged OwnedSettingsDisposition = iota
	// SettingsRecordWritten writes the record.
	SettingsRecordWritten
	// SettingsRecordRemoved removes the record.
	SettingsRecordRemoved
)

// PlanOwnedSettings plans the record for keys: it is written when an entry
// changed, removed when no entry remains and the record exists, and left
// otherwise.
func PlanOwnedSettings(before platform.FileSnapshot, keys map[string]json.RawMessage) OwnedSettingsDisposition {
	if len(keys) == 0 {
		if before.Exists {
			return SettingsRecordRemoved
		}
		return SettingsRecordUnchanged
	}
	if before.Exists && SameJSON(before.Data, EncodeOwnedSettings(keys)) {
		return SettingsRecordUnchanged
	}
	return SettingsRecordWritten
}

// EncodeOwnedSettings encodes the record for keys.
func EncodeOwnedSettings(keys map[string]json.RawMessage) []byte {
	data, _ := EncodeJSON(OwnedSettings{Version: 1, WriterID: "aigw-cli", Keys: keys})
	return data
}

// ReadOwnedSettings decodes the record beside the client file at path. A
// record without its version or writer, or with one this program does not
// know, is refused as unreadable, like the first record of the same file,
// because only the record holds what AIGW replaced. An entry's own shape is
// fixed too; one that this program cannot read is unreadable, never silently
// dropped.
func ReadOwnedSettings(path string, before platform.FileSnapshot) (OwnedSettings, error) {
	record := OwnedSettings{Version: 1, WriterID: "aigw-cli"}
	if !before.Exists {
		return record, nil
	}
	unreadable := func(cause error) error {
		return UnreadableRecord(OwnedSettingsPath(path), cause)
	}
	var header struct {
		Version  *int                       `json:"version"`
		WriterID *string                    `json:"writer_id"`
		Keys     map[string]json.RawMessage `json:"keys"`
	}
	if err := json.Unmarshal(before.Data, &header); err != nil {
		return OwnedSettings{}, unreadable(fmt.Errorf("parse the record of owned settings: %w", err))
	}
	if header.Version == nil || *header.Version != 1 || header.WriterID == nil || *header.WriterID != "aigw-cli" {
		return OwnedSettings{}, unreadable(errors.New("the record of owned settings is incomplete or not owned by AIGW"))
	}
	record.Keys = header.Keys
	for _, entry := range record.Keys {
		if _, err := DecodeOwnedSetting(entry); err != nil {
			return OwnedSettings{}, unreadable(err)
		}
	}
	return record, nil
}

// SameJSON reports whether two raw JSON values are equal regardless of their
// formatting or the order of their object keys.
func SameJSON(left, right json.RawMessage) bool {
	if len(left) == 0 || len(right) == 0 {
		return len(left) == 0 && len(right) == 0
	}
	var leftValue, rightValue any
	if json.Unmarshal(left, &leftValue) != nil || json.Unmarshal(right, &rightValue) != nil {
		return bytes.Equal(bytes.TrimSpace(left), bytes.TrimSpace(right))
	}
	leftCanonical, _ := json.Marshal(leftValue)
	rightCanonical, _ := json.Marshal(rightValue)
	return bytes.Equal(leftCanonical, rightCanonical)
}

// ValueDigest is the digest that the record keeps of a written value: its
// canonical JSON, so that a rewrite that only re-indents the file does not
// change it.
func ValueDigest(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return platform.SHA256(raw)
	}
	canonical, err := json.Marshal(value)
	if err != nil {
		return platform.SHA256(raw)
	}
	return platform.SHA256(canonical)
}
