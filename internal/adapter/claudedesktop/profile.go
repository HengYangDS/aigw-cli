package claudedesktop

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"aigw-cli/internal/adapter"
)

// managedPolicy holds AIGW's fixed profile settings. A setting with
// desktopDefault may be omitted because Claude Desktop applies the same value
// to an omitted key, and its configuration editor omits it when it saves the
// profile: Allow Cowork and Allow Code default to true, and a gateway without
// the x-api-key scheme uses bearer (Claude Desktop 3.1623.0).
var managedPolicy = []struct {
	key, label     string
	value          json.RawMessage
	desktopDefault bool
}{
	{"chatTabEnabled", "Allow Chat", adapter.RawJSON(true), false},
	{"coworkTabEnabled", "Allow Cowork", adapter.RawJSON(true), true},
	{"inferenceCredentialKind", "credential kind", adapter.RawJSON("helper-script"), false},
	{"inferenceGatewayAuthScheme", "gateway authentication scheme", adapter.RawJSON("bearer"), true},
	{"inferenceProvider", "inference provider", adapter.RawJSON("gateway"), false},
	{"isClaudeCodeForDesktopEnabled", "Allow Code", adapter.RawJSON(true), true},
	{"modelDiscoveryEnabled", "model discovery", adapter.RawJSON(false), false},
}

// requestKeys carry the projection request; every key outside requestKeys and
// managedPolicy belongs to Claude Desktop.
var requestKeys = []string{"inferenceCredentialHelper", "inferenceCredentialHelperArgs", "inferenceGatewayBaseUrl", "inferenceModels", "toolSearchEnabled"}

// readManagedProfile reads the projection request that a profile carries and
// names each managed setting that no longer holds AIGW's value.
func readManagedProfile(profile document) (Desired, []string) {
	var changed []string
	for _, setting := range managedPolicy {
		value, present := profile[setting.key]
		if !present && setting.desktopDefault {
			continue
		}
		if !present || !sameJSON(value, setting.value) {
			changed = append(changed, setting.label)
		}
	}
	var request Desired
	for _, field := range []struct {
		key, label string
		target     any
	}{
		{"inferenceGatewayBaseUrl", "gateway base URL", &request.BaseURL},
		{"inferenceCredentialHelper", "credential helper", &request.CredentialExecutable},
		{"inferenceCredentialHelperArgs", "credential helper arguments", &request.CredentialArguments},
		{"toolSearchEnabled", "tool search", &request.ToolSearch},
	} {
		value, present := profile[field.key]
		if !present && field.key == "toolSearchEnabled" {
			continue
		}
		if !present || json.Unmarshal(value, field.target) != nil {
			changed = append(changed, field.label)
		}
	}
	models, modelsValid := readInferenceModels(profile)
	if !modelsValid {
		changed = append(changed, "models")
	}
	request.Models = models
	return request, changed
}

// readInferenceModels accepts only the properties AIGW writes; another
// property or a non-string value would be lost when the profile is rewritten.
func readInferenceModels(profile document) ([]Model, bool) {
	value, present := profile["inferenceModels"]
	if !present {
		return nil, false
	}
	var entries []map[string]json.RawMessage
	if json.Unmarshal(value, &entries) != nil || entries == nil {
		return nil, false
	}
	models := make([]Model, 0, len(entries))
	for _, entry := range entries {
		if entry == nil {
			return nil, false
		}
		var model Model
		for key, raw := range entry {
			var text string
			if json.Unmarshal(raw, &text) != nil {
				return nil, false
			}
			switch key {
			case "name":
				model.Name = text
			case "labelOverride":
				model.Label = text
			case "behavesAs":
				model.BehavesAs = text
			default:
				return nil, false
			}
		}
		models = append(models, model)
	}
	return models, true
}

// selectionChanges names each Claude Desktop selection that no longer applies
// the AIGW profile.
func selectionChanges(standard, thirdParty, metadata document) []string {
	var changed []string
	if !sameJSON(standard["deploymentMode"], adapter.RawJSON("3p")) || !sameJSON(thirdParty["deploymentMode"], adapter.RawJSON("3p")) {
		changed = append(changed, "Claude Desktop deployment mode")
	}
	if !sameJSON(metadata["appliedId"], adapter.RawJSON(profileID)) {
		changed = append(changed, "selected Claude Desktop profile")
	}
	entry, _ := json.Marshal(map[string]string{"id": profileID, "name": profileName})
	entries, err := metadataEntries(metadata)
	owned := 0
	matches := false
	if err == nil {
		for _, candidate := range entries {
			var value struct {
				ID string `json:"id"`
			}
			if json.Unmarshal(candidate, &value) == nil && value.ID == profileID {
				owned++
				matches = sameJSON(candidate, entry)
			}
		}
	}
	if err != nil || owned != 1 || !matches {
		changed = append(changed, "Claude Desktop profile entry")
	}
	return changed
}

// equivalentProfile reports whether a profile that differs from the recorded
// bytes still carries AIGW's managed meaning. A record from an earlier release
// holds only the digest of AIGW's own encoding, so the profile's request is
// encoded again and compared by digest.
func equivalentProfile(state ownershipState, standard, thirdParty, metadata document, profile []byte) (bool, []string) {
	changed := selectionChanges(standard, thirdParty, metadata)
	var decoded document
	if json.Unmarshal(profile, &decoded) != nil || decoded == nil {
		return false, nil
	}
	request, policy := readManagedProfile(decoded)
	if changed = append(changed, policy...); len(changed) != 0 {
		return false, changed
	}
	if state.ManagedRequest != nil {
		changed = requestChanges(*state.ManagedRequest, request)
		return len(changed) == 0, changed
	}
	encoded, err := encodeProfile(request)
	if err != nil {
		return false, nil
	}
	entry, _ := json.Marshal(map[string]string{"id": profileID, "name": profileName})
	modes := document{"deploymentMode": adapter.RawJSON("3p")}
	recorded, err := managedHash(profileID, modes, modes, encoded, document{"appliedId": adapter.RawJSON(profileID), "entries": adapter.RawJSON([]json.RawMessage{entry})})
	return err == nil && recorded == state.ManagedSHA256, nil
}

func requestChanges(recorded, current Desired) []string {
	var changed []string
	for _, field := range []struct {
		label string
		same  bool
	}{
		{"gateway base URL", strings.TrimRight(recorded.BaseURL, "/") == strings.TrimRight(current.BaseURL, "/")},
		{"credential helper", recorded.CredentialExecutable == current.CredentialExecutable},
		{"credential helper arguments", slices.Equal(recorded.CredentialArguments, current.CredentialArguments)},
		{"models", slices.Equal(recorded.Models, current.Models)},
		{"tool search", recorded.ToolSearch == current.ToolSearch},
	} {
		if !field.same {
			changed = append(changed, field.label)
		}
	}
	return changed
}

// projectedProfile keeps a current profile that already carries the request,
// merges a changed request into Claude Desktop's own settings, or encodes a
// new profile.
func projectedProfile(path string, before snapshots, desired Desired) ([]byte, error) {
	owned, err := profileDocument(desired)
	if err != nil {
		return nil, err
	}
	if !before.state.Exists || !before.profile.Exists {
		return adapter.EncodeJSON(owned)
	}
	merged, err := decodeObject(path, before.profile)
	if err != nil {
		return nil, err
	}
	current, changed := readManagedProfile(merged)
	if len(changed) == 0 && len(requestChanges(desired, current)) == 0 {
		return slices.Clone(before.profile.Data), nil
	}
	for _, setting := range managedPolicy {
		delete(merged, setting.key)
	}
	for _, key := range requestKeys {
		delete(merged, key)
	}
	maps.Copy(merged, owned)
	return adapter.EncodeJSON(merged)
}

// recordOwnership returns the ownership record for a projection. Its digest
// covers the files as they will be on disk, which earlier releases compare,
// and it records the request for later comparisons by meaning.
func recordOwnership(state ownershipState, projected projectedFiles, before snapshots, desired Desired) ([]byte, error) {
	onDisk, err := encodeDocuments(projected, before)
	if err != nil {
		return nil, err
	}
	decoded := make([]document, len(onDisk))
	for index, data := range onDisk {
		if err := json.Unmarshal(data, &decoded[index]); data != nil && err != nil {
			return nil, err
		}
	}
	state.ManagedSHA256, err = managedHash(profileID, decoded[0], decoded[1], projected.profile, decoded[2])
	if err != nil {
		return nil, err
	}
	desired.BaseURL = strings.TrimRight(desired.BaseURL, "/")
	state.ManagedRequest = &desired
	return adapter.EncodeJSON(state)
}

func changedOutsideAIGW(settings []string) error {
	if len(settings) == 0 {
		return adapter.NewConflictError(
			"managed Claude Desktop configuration changed outside AIGW; refusing to overwrite user edits",
			adapter.ThenRun("Restore the AIGW profile in Claude Desktop"), nil)
	}
	names := strings.Join(settings, ", ")
	return adapter.NewConflictError(
		fmt.Sprintf("managed Claude Desktop configuration changed outside AIGW (%s); refusing to overwrite user edits", names),
		adapter.ThenRun("Restore AIGW's value of "+names+" in Claude Desktop"), nil)
}

func sameJSON(left, right json.RawMessage) bool {
	leftCanonical, leftOK := canonicalJSON(left)
	rightCanonical, rightOK := canonicalJSON(right)
	return leftOK && rightOK && bytes.Equal(leftCanonical, rightCanonical)
}
