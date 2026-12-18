package claude

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"strings"
	"unicode"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform"
	"aigw-cli/internal/secret"
)

var (
	captureSnapshot  = platform.CaptureFileSnapshot
	writeGuarded     = platform.WriteFileAtomicIfUnchanged
	removeGuarded    = platform.RemoveFileFollowingIfUnchanged
	restoreFollowing = platform.Restore
)

var managedEnvironmentKeys = []string{
	"ANTHROPIC_API_KEY",
	"ANTHROPIC_AUTH_TOKEN",
	"ANTHROPIC_BASE_URL",
	"ANTHROPIC_MODEL",
}

type originalSettings struct {
	FileExisted  bool                             `json:"file_existed"`
	APIKeyHelper adapter.OptionalValue            `json:"api_key_helper"`
	Model        adapter.OptionalValue            `json:"model"`
	Environment  map[string]adapter.OptionalValue `json:"environment,omitempty"`
}

type settingsState struct {
	Version       int              `json:"version"`
	WriterID      string           `json:"writer_id"`
	Original      originalSettings `json:"original"`
	ManagedSHA256 string           `json:"managed_sha256"`
}

// SettingsAction identifies one closed Claude settings transition.
type SettingsAction string

const (
	// SettingsActionProject writes the selected AIGW projection.
	SettingsActionProject SettingsAction = "project"
	// SettingsActionRestore restores the settings that preceded AIGW ownership.
	SettingsActionRestore SettingsAction = "restore"
	// SettingsActionAlreadyConverged reports that the selected projection needs no change.
	SettingsActionAlreadyConverged SettingsAction = "already-converged"
	// SettingsActionAlreadyRestored reports that no AIGW-owned settings remain.
	SettingsActionAlreadyRestored SettingsAction = "already-restored"
)

// SettingsPlan describes the non-secret action and target for a Claude settings projection.
type SettingsPlan struct {
	Action SettingsAction `json:"action"`
	Target string         `json:"target"`
	// ownedKeys reports whether applying the plan may write or remove the
	// record of the settings keys that AIGW newly owns.
	ownedKeys bool
}

// ChangesState reports whether applying the plan changes owned settings.
func (plan SettingsPlan) ChangesState() bool {
	return plan.Action == SettingsActionProject || plan.Action == SettingsActionRestore
}

// Effects returns every file that applying the plan may write or remove: the
// settings file, its ownership state, and the record of the keys that AIGW
// newly owns when the plan may write or remove it.
func (plan SettingsPlan) Effects() []string {
	effects := []string{plan.Target, plan.Target + adapter.StateSuffix}
	if plan.ownedKeys {
		effects = append(effects, adapter.OwnedSettingsPath(plan.Target))
	}
	return effects
}

type settingsDocument map[string]json.RawMessage

type settingsChange struct {
	plan           SettingsPlan
	path           string
	statePath      string
	keysPath       string
	settingsBefore platform.FileSnapshot
	stateBefore    platform.FileSnapshot
	keysBefore     platform.FileSnapshot
	settingsData   []byte
	stateData      []byte
	keysData       []byte
	planKeys       adapter.OwnedSettingsDisposition
	removeSettings bool
}

// CopyProjection copies one complete AIGW-owned Claude projection to a private
// target without interpreting or changing its contents.
func CopyProjection(source, target string) error {
	for _, suffix := range []string{"", adapter.StateSuffix, adapter.OwnedSettingsSuffix} {
		snapshot, err := platform.CaptureFileSnapshot(source + suffix)
		if err != nil {
			return err
		}
		if !snapshot.Exists {
			continue
		}
		if err := platform.WriteFileAtomicExactMode(target+suffix, snapshot.Data, snapshot.Mode); err != nil {
			return err
		}
	}
	return nil
}

// PlanSettings returns the exact non-secret Claude Code settings change that
// ReconcileSettings would apply without writing either the settings file or
// its ownership state. previousModel is the selection before this transition,
// not a replacement inferred from the user's settings.
func PlanSettings(path string, disabled bool, runtime domain.Runtime, executable, previousModel string) (SettingsPlan, error) {
	change, err := prepareSettingsChange(path, disabled, runtime, executable, previousModel)
	if err != nil {
		return SettingsPlan{}, err
	}
	return change.plan, nil
}

// ReconcileSettings atomically projects or removes AIGW-owned Claude Code
// user settings. It preserves every foreign setting, never writes a token, and
// preserves a proven native model preference while the Route model and
// credential scope stay unchanged. Connection and credential conflicts remain protected.
func ReconcileSettings(path string, disabled bool, runtime domain.Runtime, executable, previousModel string) (SettingsReceipt, error) {
	change, err := prepareSettingsChange(path, disabled, runtime, executable, previousModel)
	if err != nil {
		return SettingsReceipt{}, err
	}
	switch change.plan.Action {
	case SettingsActionAlreadyConverged, SettingsActionAlreadyRestored:
		return SettingsReceipt{SettingsPlan: change.plan}, nil
	case SettingsActionProject, SettingsActionRestore:
		return change.apply()
	default:
		return SettingsReceipt{}, fmt.Errorf("unsupported Claude settings action %q", change.plan.Action)
	}
}

func prepareSettingsChange(path string, disabled bool, runtime domain.Runtime, executable, previousModel string) (settingsChange, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return settingsChange{}, errors.New("Claude settings path is empty")
	}
	statePath, keysPath := path+adapter.StateSuffix, adapter.OwnedSettingsPath(path)
	settingsBefore, err := captureSnapshot(path)
	if err != nil {
		return settingsChange{}, &adapter.TargetError{Path: path, Desired: !disabled, Err: err}
	}
	stateBefore, err := captureSnapshot(statePath)
	if err != nil {
		return settingsChange{}, &adapter.TargetError{Path: statePath, Desired: !disabled, Err: err}
	}
	keysBefore, err := captureSnapshot(keysPath)
	if err != nil {
		return settingsChange{}, &adapter.TargetError{Path: keysPath, Desired: !disabled, Err: err}
	}
	document, err := decodeSettings(settingsBefore)
	if err != nil {
		return settingsChange{}, err
	}
	if err := refuseMissingSettings(path, settingsBefore, stateBefore); err != nil {
		return settingsChange{}, err
	}
	change := settingsChange{
		plan:           SettingsPlan{Target: path},
		path:           path,
		statePath:      statePath,
		keysPath:       keysPath,
		settingsBefore: settingsBefore,
		stateBefore:    stateBefore,
		keysBefore:     keysBefore,
	}

	if disabled {
		return change.withdrawal(document, previousModel)
	}
	if runtime.Endpoint == "" {
		return settingsChange{}, fmt.Errorf("Claude has no endpoint for model %q", runtime.Model)
	}
	if runtime.ProviderID == "" {
		return settingsChange{}, fmt.Errorf("model %q names no provider", runtime.Model)
	}
	executable, err = validateExecutable(executable)
	if err != nil {
		return settingsChange{}, err
	}

	state, err := prepareSettingsState(path, document, settingsBefore, stateBefore, previousModel)
	if _, refused := errors.AsType[*adapter.ConflictError](err); refused && previousModel == "" {
		// A first setup has no earlier selection. An earlier release recorded
		// the model that it projected, which is the new selection's model
		// whenever the user kept the connection, so only that substitution,
		// and only when it reproduces the record, recognizes the user's model
		// preference.
		var recognized error
		if state, recognized = prepareSettingsState(path, document, settingsBefore, stateBefore, runtime.UpstreamModel); recognized == nil {
			previousModel, err = runtime.UpstreamModel, nil
		}
	}
	if err != nil {
		return settingsChange{}, err
	}
	observedHash := managedSettingsHash(document)
	observedModel := captureOptional(document, "model")
	var observedHelper string
	_ = json.Unmarshal(document["apiKeyHelper"], &observedHelper)
	projectSettings(document, runtime, executable)
	projectedHash := managedSettingsHash(document)
	scope := runtime.CredentialProjectionFingerprint(ID)
	preserveModel := stateBefore.Exists && state.ManagedSHA256 != observedHash &&
		previousModel == runtime.UpstreamModel &&
		strings.HasSuffix(observedHelper, " credential claude "+scope)
	if preserveModel {
		// The sidecar retains the canonical Route hash, even when an owned
		// helper path change preserves the user's visible native model.
		restoreOptional(document, "model", observedModel)
	}
	change, err = change.planOwnedSettings(document, runtime)
	if err != nil {
		return settingsChange{}, err
	}
	return change.planProjection(document, state, projectedHash, preserveModel), nil
}

// planProjection plans what the projection writes once document holds the
// projected settings, state is the first record as it was read, and
// projectedHash is the digest that the record takes. A projection writes only
// what differs: a map that AIGW gave back, with the other values as it
// projected them, leaves the settings as they are, and the record of owned
// keys is the transition's only change. A model preference that the user
// changed since the projection is adopted into the record rather than written
// back.
func (change settingsChange) planProjection(document settingsDocument, state settingsState, projectedHash string, preserveModel bool) settingsChange {
	settingsBefore, stateBefore := change.settingsBefore, change.stateBefore
	converged := stateBefore.Exists && (state.ManagedSHA256 == projectedHash || preserveModel)
	if data, _ := adapter.EncodeJSON(document); !adapter.SameJSON(data, settingsBefore.Data) ||
		(change.plan.ownedKeys && !stateBefore.Exists && !settingsBefore.Exists) {
		change.settingsData = data
	}
	if converged && change.settingsData == nil && !change.plan.ownedKeys {
		change.plan.Action = SettingsActionAlreadyConverged
		return change
	}
	if change.settingsData == nil {
		change.settingsData = settingsBefore.Data
	}
	state.ManagedSHA256 = projectedHash
	change.stateData, _ = adapter.EncodeJSON(state)
	change.plan.Action = SettingsActionProject
	return change
}

func prepareSettingsState(path string, document settingsDocument, settingsBefore, stateBefore platform.FileSnapshot, previousModel string) (settingsState, error) {
	if !stateBefore.Exists {
		if hasCredentialOwnershipConflict(document) {
			return settingsState{}, foreignCredential()
		}
		return settingsState{
			Version:  1,
			WriterID: "aigw-cli",
			Original: captureOriginalSettings(document, settingsBefore.Exists),
		}, nil
	}
	state, err := readSettingsState(path, stateBefore.Data)
	if err != nil {
		return settingsState{}, err
	}
	if !state.acceptModelPreference(document, previousModel) {
		return settingsState{}, outsideEdit("managed Claude settings changed outside AIGW; refusing to overwrite user edits")
	}
	return state, nil
}

func (state *settingsState) acceptModelPreference(document settingsDocument, previousModel string) bool {
	if state.ManagedSHA256 == managedSettingsHash(document) {
		return true
	}
	previous := maps.Clone(document)
	delete(previous, "model")
	if previousModel != "" {
		previous["model"] = adapter.RawJSON(previousModel)
	}
	if state.ManagedSHA256 != managedSettingsHash(previous) {
		return false
	}
	state.Original.Model = captureOptional(document, "model")
	return true
}

func decodeSettings(snapshot platform.FileSnapshot) (settingsDocument, error) {
	document, err := parseSettings(snapshot)
	if err != nil {
		return nil, unreadableSettings(err)
	}
	return document, nil
}

func parseSettings(snapshot platform.FileSnapshot) (settingsDocument, error) {
	if !snapshot.Exists || len(bytes.TrimSpace(snapshot.Data)) == 0 {
		return settingsDocument{}, nil
	}
	var document settingsDocument
	decoder := json.NewDecoder(bytes.NewReader(snapshot.Data))
	decoder.UseNumber()
	if err := decoder.Decode(&document); err != nil {
		return nil, fmt.Errorf("parse Claude settings: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return nil, errors.New("parse Claude settings: trailing JSON value")
	}
	if document == nil {
		return settingsDocument{}, nil
	}
	if _, err := decodeEnvironment(document); err != nil {
		return nil, err
	}
	if raw, present := document[settingsKeyModel]; present {
		trimmed := bytes.TrimSpace(raw)
		var model string
		if len(trimmed) == 0 || trimmed[0] != '"' || json.Unmarshal(trimmed, &model) != nil {
			return nil, errors.New("Claude settings model must be a string")
		}
	}
	return document, nil
}

func decodeEnvironment(document settingsDocument) (map[string]json.RawMessage, error) {
	raw, ok := document["env"]
	if !ok {
		return map[string]json.RawMessage{}, nil
	}
	var environment map[string]json.RawMessage
	if err := json.Unmarshal(raw, &environment); err != nil {
		return nil, fmt.Errorf("parse Claude settings env: %w", err)
	}
	if environment == nil {
		environment = map[string]json.RawMessage{}
	}
	return environment, nil
}

// The root settings keys that projectSettings writes, named once so that the
// declaration reads the names the projection writes with.
const (
	settingsKeyModel        = "model"
	settingsKeyAPIKeyHelper = "apiKeyHelper"
	settingsKeyEnvironment  = "env"
	settingsVariableBaseURL = "ANTHROPIC_BASE_URL"
)

func projectSettings(document settingsDocument, runtime domain.Runtime, executable string) {
	environment, _ := decodeEnvironment(document)
	for _, key := range managedEnvironmentKeys {
		delete(environment, key)
	}
	environment[settingsVariableBaseURL] = adapter.RawJSON(runtime.Endpoint)
	document[settingsKeyEnvironment], _ = json.Marshal(environment)
	if runtime.UpstreamModel == "" {
		delete(document, settingsKeyModel)
	} else {
		document[settingsKeyModel] = adapter.RawJSON(runtime.UpstreamModel)
	}
	document[settingsKeyAPIKeyHelper] = adapter.RawJSON(credentialHelper(executable, runtime.CredentialProjectionFingerprint(ID)))
}

func validateExecutable(executable string) (string, error) {
	if strings.IndexFunc(executable, unicode.IsControl) >= 0 {
		return "", errors.New("AIGW executable path contains control characters")
	}
	executable = strings.TrimSpace(executable)
	if executable == "" || !filepath.IsAbs(executable) {
		return "", errors.New("AIGW executable path must be absolute")
	}
	if _, err := secret.Command(executable, ID, "validation"); err != nil {
		return "", err
	}
	return executable, nil
}

func credentialHelper(executable, scope string) string {
	command, _ := secret.Command(executable, ID, scope)
	return command
}

func captureOriginalSettings(document settingsDocument, fileExisted bool) originalSettings {
	environment, _ := decodeEnvironment(document)
	original := originalSettings{
		FileExisted:  fileExisted,
		APIKeyHelper: captureOptional(document, "apiKeyHelper"),
		Model:        captureOptional(document, "model"),
		Environment:  map[string]adapter.OptionalValue{},
	}
	for _, key := range managedEnvironmentKeys {
		if value, ok := environment[key]; ok {
			original.Environment[key] = adapter.OptionalValue{Present: true, Value: append(json.RawMessage(nil), value...)}
		} else {
			original.Environment[key] = adapter.OptionalValue{}
		}
	}
	return original
}

func captureOptional(document settingsDocument, key string) adapter.OptionalValue {
	value, ok := document[key]
	if !ok {
		return adapter.OptionalValue{}
	}
	return adapter.OptionalValue{Present: true, Value: append(json.RawMessage(nil), value...)}
}

func restoreOptional(document settingsDocument, key string, value adapter.OptionalValue) {
	if value.Present {
		document[key] = append(json.RawMessage(nil), value.Value...)
	} else {
		delete(document, key)
	}
}

func hasCredentialOwnershipConflict(document settingsDocument) bool {
	if _, ok := document["apiKeyHelper"]; ok {
		return true
	}
	environment, err := decodeEnvironment(document)
	if err != nil {
		return true
	}
	_, authToken := environment["ANTHROPIC_AUTH_TOKEN"]
	_, apiKey := environment["ANTHROPIC_API_KEY"]
	return authToken || apiKey
}

func managedSettingsHash(document settingsDocument) string {
	environment, _ := decodeEnvironment(document)
	managed := settingsDocument{}
	for _, key := range managedEnvironmentKeys {
		if value, ok := environment[key]; ok {
			managed[key] = value
		}
	}
	if value, ok := document["apiKeyHelper"]; ok {
		managed["apiKeyHelper"] = value
	}
	if value, ok := document["model"]; ok {
		managed["model"] = value
	}
	for key, raw := range managed {
		var value string
		if bytes.HasPrefix(bytes.TrimSpace(raw), []byte(`"`)) && json.Unmarshal(raw, &value) == nil {
			managed[key] = adapter.RawJSON(value)
		}
	}
	data, _ := json.Marshal(managed)
	return platform.SHA256(data)
}

func decodeSettingsState(data []byte) (settingsState, error) {
	var state settingsState
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&state); err != nil {
		return settingsState{}, fmt.Errorf("parse Claude settings state: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return settingsState{}, errors.New("parse Claude settings state: trailing JSON value")
	}
	if state.Version != 1 || state.WriterID != "aigw-cli" || state.ManagedSHA256 == "" {
		return settingsState{}, errors.New("Claude settings state is incomplete or not owned by AIGW")
	}
	if err := validateOriginalSettings(data); err != nil {
		return settingsState{}, err
	}
	return state, nil
}

// validateOriginalSettings requires every field that captureOriginalSettings
// writes, so a withdrawal never restores a missing value as "not set".
func validateOriginalSettings(data []byte) error {
	var record struct {
		Original json.RawMessage `json:"original"`
	}
	if err := json.Unmarshal(data, &record); err != nil {
		return fmt.Errorf("parse Claude settings state: %w", err)
	}
	original, ok := jsonFields(record.Original)
	if !ok {
		return errors.New("Claude settings state has no original snapshot")
	}
	if !jsonBool(original["file_existed"]) {
		return errors.New("Claude settings state has an incomplete original snapshot: file_existed")
	}
	for _, key := range []string{"api_key_helper", "model"} {
		if !adapter.OptionalValueShaped(original[key]) {
			return fmt.Errorf("Claude settings state has an incomplete original snapshot: %s", key)
		}
	}
	environment, ok := jsonFields(original["environment"])
	if !ok {
		return errors.New("Claude settings state has an incomplete original snapshot: environment")
	}
	for _, key := range managedEnvironmentKeys {
		if !adapter.OptionalValueShaped(environment[key]) {
			return fmt.Errorf("Claude settings state has an incomplete original snapshot: environment.%s", key)
		}
	}
	return nil
}

func jsonFields(raw json.RawMessage) (map[string]json.RawMessage, bool) {
	var fields map[string]json.RawMessage
	if raw == nil || json.Unmarshal(raw, &fields) != nil || fields == nil {
		return nil, false
	}
	return fields, true
}

func jsonBool(raw json.RawMessage) bool {
	return raw != nil && json.Unmarshal(raw, new(bool)) == nil && !bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}
