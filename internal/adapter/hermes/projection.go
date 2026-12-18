// Package hermes owns reversible Hermes provider and model projection.
package hermes

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform"

	"go.yaml.in/yaml/v4"
)

// Provider is one AIGW-owned Hermes provider projection.
type Provider struct {
	ID                string
	Name              string
	Models            []Model
	Endpoint          string
	Protocol          string
	CredentialCommand string
}

// Desired is the complete non-secret AIGW projection into Hermes.
type Desired struct {
	SelectedProvider string
	SelectedModel    string
	Providers        []Provider
	// Auxiliary is the provider entry and model that Hermes' auxiliary slots
	// name, zero when the selection has no auxiliary model.
	Auxiliary Selection
}

// Validate checks that the selected model belongs to one complete provider,
// and that the entry of an auxiliary model lists it.
func (desired Desired) Validate() error {
	if strings.TrimSpace(desired.SelectedProvider) == "" || strings.TrimSpace(desired.SelectedModel) == "" {
		return errors.New("Hermes selected provider and model are required")
	}
	providerIDs := make(map[string]bool, len(desired.Providers))
	selected := false
	for _, provider := range desired.Providers {
		if err := provider.validate(); err != nil {
			return err
		}
		if providerIDs[provider.ID] {
			return fmt.Errorf("Hermes provider %q is duplicated", provider.ID)
		}
		providerIDs[provider.ID] = true
		if provider.ID == desired.SelectedProvider && listsModel(provider.Models, desired.SelectedModel) {
			selected = true
		}
	}
	if !selected {
		return errors.New("Hermes selected model is absent from its provider catalog")
	}
	if desired.Auxiliary != (Selection{}) && desired.window(desired.Auxiliary) == 0 {
		return errors.New("Hermes auxiliary model is absent from its provider catalog")
	}
	return nil
}

func (provider Provider) validate() error {
	for name, value := range map[string]string{"provider ID": provider.ID, "endpoint": provider.Endpoint, "credential command": provider.CredentialCommand} {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("Hermes %s is required", name)
		}
	}
	if len(provider.Models) == 0 {
		return fmt.Errorf("Hermes provider %q requires at least one model", provider.ID)
	}
	for _, model := range provider.Models {
		if err := domain.ValidateContextWindow(model.ContextWindow); err != nil {
			return fmt.Errorf("Hermes model %q of provider %q: %w", model.ID, provider.ID, err)
		}
	}
	_, err := nativeProtocol(provider.Protocol)
	return err
}

// refuseReorderedModels refuses, as an outside edit, a plan over a file that
// AIGW's record proves its own and whose provider entries list the models of
// written, the projection that AIGW wrote, in another order
// (reorderedModels).
func (plan *Plan) refuseReorderedModels(written []Provider) error {
	if !plan.stateBefore.Exists || len(written) == 0 {
		return nil
	}
	root, err := parse(plan.configBefore.Data)
	if err != nil {
		return err
	}
	if reorderedModels(root, written) {
		return errExternalEdit
	}
	return nil
}

// Plan describes a prepared configuration change without applying it.
type Plan struct {
	Action       string
	path         string
	configBefore platform.FileSnapshot
	stateBefore  platform.FileSnapshot
	ownedBefore  platform.FileSnapshot
	configAfter  []byte
	stateAfter   []byte
	ownedAfter   []byte
	owned        adapter.OwnedSettingsDisposition
	removeConfig bool
	keepConfig   bool
	// slotsOnly marks a plan whose file differs only in the auxiliary slots,
	// which trail the selection without making Hermes unready.
	slotsOnly bool
	commands  map[string]string
	auxiliary adapter.AuxiliaryStatus
	// providedIDs are the provider entries that the plan writes, which the
	// declaration of written configuration reads: `project` writes every one
	// of them, not only the selected provider's.
	providedIDs []string
}

// ChangesState reports whether applying the plan changes owned configuration.
func (plan *Plan) ChangesState() bool { return plan.Action == "write" || plan.Action == "remove" }

// Effects returns every file that applying the plan may write or remove: the
// configuration, its ownership state, and the record of owned settings when
// the plan writes or removes it.
func (plan *Plan) Effects() []string {
	effects := []string{plan.path, plan.path + adapter.StateSuffix}
	if plan.owned != adapter.SettingsRecordUnchanged {
		effects = append(effects, adapter.OwnedSettingsPath(plan.path))
	}
	return effects
}

// Auxiliary reports Hermes' auxiliary slots as the plan leaves them, for a
// selection that has an auxiliary model: each slot that AIGW writes, each that
// the user set, and compression when AIGW withholds it, with the auxiliary
// model's window and the compression threshold, both in tokens.
func (plan *Plan) Auxiliary() adapter.AuxiliaryStatus { return plan.auxiliary }

// ProvidedIDs returns the provider entries that the plan writes, in the order
// that it writes them, or none for a plan that writes no configuration.
func (plan *Plan) ProvidedIDs() []string { return plan.providedIDs }

// ObservedCredentialCommand returns one sidecar-validated managed command.
func (plan *Plan) ObservedCredentialCommand(providerID string) (string, bool) {
	command, ok := plan.commands[providerID]
	return command, ok
}

type ownership struct {
	Version          int           `json:"version"`
	OriginalModel    *recordedNode `json:"original_model"`
	ModelPresent     bool          `json:"model_present"`
	ProvidersPresent bool          `json:"providers_present"`
	ProviderIDs      []string      `json:"provider_ids"`
	FilePresent      bool          `json:"file_present"`
	ManagedDigest    string        `json:"managed_digest"`
}

// PrepareTransition prepares one projection or its withdrawal from a file
// whose own selection may differ from AIGW's record while everything else
// that AIGW owns matches it. shown is the selection that the transition
// starts from: a file that shows it as a listed model of an owned entry
// holds Hermes' own choice, which the configuration already follows.
// explicit marks a selection that the operator named: it replaces whatever
// model the file selects, but not an edited address or mode.
func PrepareTransition(path string, desired *Desired, shown *Selection, explicit bool) (Plan, error) {
	file, err := fileOf(path, desired != nil)
	if err != nil {
		return Plan{}, err
	}
	plan := Plan{path: file, Action: "unchanged"}
	plan.configBefore, err = adapter.CaptureTarget(file, desired != nil)
	if err != nil {
		return Plan{}, err
	}
	plan.stateBefore, err = adapter.CaptureTarget(file+adapter.StateSuffix, desired != nil)
	if err != nil {
		return Plan{}, err
	}
	plan.ownedBefore, err = adapter.CaptureTarget(adapter.OwnedSettingsPath(file), desired != nil)
	if err != nil {
		return Plan{}, err
	}
	if plan.stateBefore.Exists && !plan.configBefore.Exists {
		return Plan{}, missingWithRecord(path)
	}
	if desired == nil && !plan.stateBefore.Exists && !plan.ownedBefore.Exists && !plan.configBefore.Exists {
		return plan, nil
	}
	root, err := parse(plan.configBefore.Data)
	if err != nil {
		return Plan{}, err
	}
	if desired == nil && !plan.stateBefore.Exists {
		if err := refuseUnrecordedProviders(file, root); err != nil {
			return Plan{}, err
		}
		if !plan.ownedBefore.Exists {
			return plan, nil
		}
	}
	owned, err := adapter.ReadOwnedSettings(file, plan.ownedBefore)
	if err != nil {
		return Plan{}, err
	}
	// A withdrawal that finds only the record of owned settings, as after a
	// previous release withdrew Hermes, returns the slots that it records.
	if desired != nil || plan.stateBefore.Exists {
		if root, err = plan.prepareOwnership(root, desired, shown, explicit); err != nil {
			return Plan{}, err
		}
	}
	if err := plan.prepareAuxiliary(root, desired, owned); err != nil {
		return Plan{}, err
	}
	if plan.Action == "unchanged" {
		return plan, nil
	}
	plan.configAfter, err = encodeDocument(root)
	if err != nil {
		return Plan{}, err
	}
	if plan.keepConfig {
		plan.configAfter = plan.configBefore.Data
	}
	return plan, nil
}

// prepareOwnership prepares what the ownership state covers, the model
// selection and the provider entries, and returns the configuration on which
// the auxiliary slots are decided: the projected one, or the file as it was
// read when the file already shows AIGW's selection and entries, so that only
// the slots may change it.
// refuseUnrecordedProviders refuses a withdrawal from a Hermes configuration
// that still holds AIGW's provider entries while AIGW's ownership record is
// missing. An entry is AIGW's when its ID is aigw or begins aigw-, or when
// its key_cmd invokes AIGW's credential command.
func refuseUnrecordedProviders(path string, root *yaml.Node) error {
	var found []string
	for _, entry := range providerEntries(lookupValue(root, "providers")) {
		managed := entry.id == legacyProviderID || strings.HasPrefix(entry.id, legacyProviderID+"-")
		command := lookupValue(entry.node, providerFieldKeyCommand)
		if !managed && command != nil && command.Kind == yaml.ScalarNode {
			managed = strings.Contains(command.Value, " credential "+ID+" ")
		}
		if managed && !slices.Contains(found, entry.id) {
			found = append(found, entry.id)
		}
	}
	if len(found) == 0 {
		return nil
	}
	return adapter.UnrecordedWithdrawal("Hermes", path, path+adapter.StateSuffix,
		"provider entries "+strings.Join(found, ", "),
		"remove those providers, the model line AIGW set and the auxiliary slots from "+filepath.Base(path)+" yourself")
}

// providerEntry is one provider entry of Hermes' providers mapping, as a
// merge key supplies it or as it stands there.
type providerEntry struct {
	id   string
	node *yaml.Node
}

// providerEntries lists the entries of a providers mapping: its own first,
// then those its merge keys supply.
func providerEntries(providers *yaml.Node) []providerEntry {
	providers = deref(providers)
	if providers == nil || providers.Kind != yaml.MappingNode {
		return nil
	}
	var entries []providerEntry
	var merged []*yaml.Node
	for index := 0; index+1 < len(providers.Content); index += 2 {
		name, value := providers.Content[index], providers.Content[index+1]
		if name.Tag == "!!merge" {
			merged = append(merged, mergeMappings(value)...)
			continue
		}
		entries = append(entries, providerEntry{id: name.Value, node: value})
	}
	for _, source := range merged {
		for _, entry := range providerEntries(source) {
			if !slices.ContainsFunc(entries, func(known providerEntry) bool { return known.id == entry.id }) {
				entries = append(entries, entry)
			}
		}
	}
	return entries
}

// refuseSharedManaged refuses an owned provider entry that a merge key
// supplies, or that an anchor, alias or merge key shares with another value,
// because AIGW rewrites that entry and would drop or orphan the shared value.
func refuseSharedManaged(root *yaml.Node, providerIDs []string) error {
	providers := lookupValue(root, "providers")
	for _, id := range providerIDs {
		entry, inherited := lookupField(providers, id)
		if entry == nil {
			continue
		}
		if inherited {
			return fmt.Errorf("Hermes providers.%s is supplied through a YAML merge key; give it an independent value before enabling the client", id)
		}
		if entry.Anchor != "" || entry.Kind == yaml.AliasNode {
			return fmt.Errorf("Hermes providers.%s uses a shared YAML anchor; give it an independent value before enabling the client", id)
		}
		if hasMergeKey(entry) {
			return fmt.Errorf("Hermes providers.%s uses a YAML merge key; give it an independent value before enabling the client", id)
		}
		for _, key := range []string{providerFieldName, providerFieldBaseURL, providerFieldTransport, providerFieldKeyCommand, providerFieldModels, providerFieldDiscoverModels} {
			node := field(entry, key)
			if node == nil {
				if lookupValue(entry, key) != nil {
					return fmt.Errorf("Hermes providers.%s.%s is supplied through a YAML merge key; give it an independent value before enabling the client", id, key)
				}
				continue
			}
			if containsShared(node) {
				return fmt.Errorf("Hermes providers.%s.%s uses a shared YAML anchor; give it an independent value before enabling the client", id, key)
			}
		}
	}
	return nil
}

// containsShared reports whether node or any node below it carries an anchor
// or an alias.
func containsShared(node *yaml.Node) bool {
	if node == nil {
		return false
	}
	if node.Anchor != "" || node.Kind == yaml.AliasNode {
		return true
	}
	for _, child := range node.Content {
		if containsShared(child) {
			return true
		}
	}
	return false
}

func (plan *Plan) prepareOwnership(root *yaml.Node, desired *Desired, shown *Selection, explicit bool) (*yaml.Node, error) {
	state, before, err := plan.readOwnership(root, desired, shown, explicit)
	if err != nil {
		return nil, err
	}
	if err := refuseSharedManaged(root, state.ProviderIDs); err != nil {
		return nil, err
	}
	if plan.stateBefore.Exists {
		plan.commands = make(map[string]string, len(state.ProviderIDs))
		providers := lookupValue(root, "providers")
		for _, id := range state.ProviderIDs {
			command := lookupValue(lookupValue(providers, id), providerFieldKeyCommand)
			if command != nil && command.Kind == yaml.ScalarNode {
				plan.commands[id] = command.Value
			}
		}
	}
	if desired == nil {
		if err := restore(root, state); err != nil {
			return nil, err
		}
		plan.Action = "remove"
		plan.removeConfig = !state.FilePresent
		return root, nil
	}
	if err := plan.prepareDesired(root, *desired, state, before); err != nil {
		return nil, err
	}
	if plan.Action == "unchanged" || plan.keepConfig {
		return parse(plan.configBefore.Data)
	}
	return root, nil
}

// prepareAuxiliary decides Hermes' auxiliary slots in root for desired, nil
// for a withdrawal, against owned, the record of owned settings, and plans
// that record. A plan that changes only the record keeps Hermes' file.
func (plan *Plan) prepareAuxiliary(root *yaml.Node, desired *Desired, owned adapter.OwnedSettings) error {
	outcome, err := projectAuxiliary(root, desired, owned)
	if err != nil {
		return adapter.UnreadableRecord(adapter.OwnedSettingsPath(plan.path), err)
	}
	plan.auxiliary = outcome.status
	plan.owned = adapter.PlanOwnedSettings(plan.ownedBefore, outcome.keys)
	if plan.owned == adapter.SettingsRecordWritten {
		plan.ownedAfter = adapter.EncodeOwnedSettings(outcome.keys)
	}
	// AIGW's file goes only when it created the file and nothing remains in
	// it once its settings and slots are back.
	plan.removeConfig = plan.removeConfig && len(root.Content) == 0
	if !outcome.changed && plan.owned == adapter.SettingsRecordUnchanged {
		return nil
	}
	if plan.Action == "unchanged" {
		plan.Action, plan.keepConfig = "write", true
		if desired == nil {
			plan.Action = "remove"
		}
	}
	if outcome.changed {
		plan.slotsOnly, plan.keepConfig = plan.keepConfig, false
	}
	return nil
}

func (plan *Plan) prepareDesired(root *yaml.Node, desired Desired, state ownership, before []byte) error {
	if err := desired.Validate(); err != nil {
		return err
	}
	orderChanged := !slices.Equal(ownedProviderOrder(root, state.ProviderIDs), desired.providerIDs()) || !modelsInOrder(root, desired)
	providers := field(root, "providers")
	for _, provider := range desired.Providers {
		if !slices.Contains(state.ProviderIDs, provider.ID) {
			if _, inherited := lookupField(providers, provider.ID); inherited {
				return fmt.Errorf("Hermes provider %s already exists without AIGW ownership", provider.ID)
			}
		}
	}
	if providers != nil {
		setField(providers, legacyProviderID, nil)
		for _, providerID := range state.ProviderIDs {
			setField(providers, providerID, nil)
		}
	}
	for _, provider := range desired.Providers {
		if !slices.Contains(state.ProviderIDs, provider.ID) && lookupValue(providers, provider.ID) != nil {
			return fmt.Errorf("Hermes provider %s already exists without AIGW ownership", provider.ID)
		}
	}
	project(root, desired)
	plan.providedIDs = desired.providerIDs()
	state.ProviderIDs = desired.providerIDs()
	after, err := managedBytes(root, state.ProviderIDs)
	if err != nil {
		return err
	}
	afterDigest := platform.SHA256(after)
	if plan.stateBefore.Exists && bytes.Equal(before, after) && !orderChanged && state.ManagedDigest == afterDigest {
		return nil
	}
	if plan.stateBefore.Exists && bytes.Equal(before, after) && !orderChanged {
		// Hermes already shows the desired projection; record it without
		// rewriting the operator's file.
		plan.keepConfig = true
	}
	state.ManagedDigest = afterDigest
	plan.stateAfter, err = adapter.EncodeJSON(state)
	if err != nil {
		return err
	}
	plan.Action = "write"
	return nil
}

// readOwnership reads AIGW's record and the owned settings as they stand. A
// file whose owned settings differ from the record is admitted when only its
// selection moved: for an explicit selection, to anything but an edited
// address or mode, since the selection is replaced; otherwise only to the
// listed model that shown names, the choice that the transition starts from,
// or, for a withdrawal without a configuration, any listed model of an owned
// entry.
func (plan *Plan) readOwnership(root *yaml.Node, desired *Desired, shown *Selection, explicit bool) (ownership, []byte, error) {
	if !plan.stateBefore.Exists {
		return initialOwnership(root, desired, plan.configBefore.Exists)
	}
	state, err := readOwnershipRecord(plan.path, plan.stateBefore.Data)
	if err != nil {
		return state, nil, err
	}
	current, err := managedBytes(root, state.ProviderIDs)
	if err != nil {
		return state, nil, err
	}
	if platform.SHA256(current) != state.ManagedDigest && !selectionDriftAdmitted(root, state, shown, explicit, desired == nil) {
		return state, nil, errExternalEdit
	}
	return state, current, nil
}

// selectionDriftAdmitted reports whether a file whose owned settings differ
// from the record may be planned over: only its selection moved, and either
// an explicit selection replaces it, unless its address or mode was edited,
// or it shows the listed model that the transition starts from. A withdrawal
// without a configuration has no selection to start from, and accepts any
// listed model of an owned entry as Hermes' own choice.
func selectionDriftAdmitted(root *yaml.Node, state ownership, shown *Selection, explicit, withdrawal bool) bool {
	if !onlySelectionDiffers(root, state) {
		return false
	}
	_, kind := classifySelection(root, state)
	if explicit {
		return kind != kindEdited
	}
	if shown == nil {
		return withdrawal && kind == kindListed
	}
	return kind == kindListed && shown.selects(root)
}

func initialOwnership(root *yaml.Node, desired *Desired, filePresent bool) (ownership, []byte, error) {
	if desired == nil {
		return ownership{}, nil, errors.New("Hermes ownership record is required for withdrawal")
	}
	providerIDs := desired.providerIDs()
	if err := refuseSharedManaged(root, append([]string{legacyProviderID}, providerIDs...)); err != nil {
		return ownership{}, nil, err
	}
	providers := lookupValue(root, "providers")
	if lookupValue(providers, legacyProviderID) != nil {
		return ownership{}, nil, errors.New("Hermes provider aigw already exists without AIGW ownership")
	}
	for _, providerID := range providerIDs {
		if lookupValue(providers, providerID) != nil {
			return ownership{}, nil, fmt.Errorf("Hermes provider %s already exists without AIGW ownership", providerID)
		}
	}
	current, err := managedBytes(root, providerIDs)
	return ownership{
		Version: 2, OriginalModel: recordNode(selectedModel(root)), ModelPresent: field(root, "model") != nil,
		ProvidersPresent: providers != nil, ProviderIDs: providerIDs, FilePresent: filePresent,
	}, current, err
}

func restore(root *yaml.Node, state ownership) error {
	model, original := field(root, "model"), state.OriginalModel.node()
	if original != nil && original.Kind == yaml.ScalarNode {
		for index := 0; index < len(model.Content); index += 2 {
			if field(selectedModel(root), model.Content[index].Value) == nil {
				return errors.New("Hermes model gained independent fields; preserve them before restoring the original scalar model")
			}
		}
		setField(root, "model", original)
	} else {
		for _, key := range modelKeys {
			setField(model, key, field(original, key))
		}
		if !state.ModelPresent && len(model.Content) == 0 {
			setField(root, "model", nil)
		}
	}
	providers := field(root, "providers")
	for _, providerID := range state.ProviderIDs {
		setField(providers, providerID, nil)
	}
	if !state.ProvidersPresent && len(providers.Content) == 0 {
		setField(root, "providers", nil)
	}
	return nil
}

func (desired Desired) providerIDs() []string {
	ids := make([]string, 0, len(desired.Providers))
	for _, provider := range desired.Providers {
		ids = append(ids, provider.ID)
	}
	return ids
}

// fileOf is the file that Hermes's configuration path names, which AIGW
// writes and beside which it keeps its record: path itself, or, when path is
// a symbolic link, the file that the link leads to (platform.WriteTarget). kept
// says whether the configuration after the change keeps the file.
func fileOf(path string, kept bool) (string, error) {
	file, err := platform.WriteTarget(path)
	if err != nil {
		return "", &adapter.TargetError{Path: path, Desired: kept, Err: err}
	}
	return file, nil
}
