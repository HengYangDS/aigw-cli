package hermes

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/domain"

	"go.yaml.in/yaml/v4"
)

// auxiliaryOutcome is what a transition does with Hermes' auxiliary slots:
// whether it changed the file, the entries of the record of owned settings as
// it leaves them, and what status reports of the slots.
type auxiliaryOutcome struct {
	changed bool
	keys    map[string]json.RawMessage
	status  adapter.AuxiliaryStatus
}

// slotDecision is what a transition does with one task's slot, decided
// against the file as it was read: the record's action, and for a write that
// changes the slot or a restore, what the slot gets.
type slotDecision struct {
	task   string
	action adapter.OwnedSettingAction
	writes bool
	held   slotOriginal
}

// projectAuxiliary decides each auxiliary slot of root for desired, nil for a
// withdrawal, against record; writes the decisions into root; and returns the
// outcome. A slot follows the record's rule for a setting that yields to the
// user (decision D4): one that AIGW did not write is the user's and is
// neither written nor recorded, and one that AIGW wrote and the user changed
// becomes the user's. A slot that runs on Hermes' main model again holds
// nothing of AIGW's or the user's, so its stale entry goes, and a projection
// writes the slot afresh with what it holds now as its original. Every slot is
// decided against the file as it was read, before any is written, so each
// entry records what the file held.
func projectAuxiliary(root *yaml.Node, desired *Desired, record adapter.OwnedSettings) (auxiliaryOutcome, error) {
	var route Selection
	var window, threshold int
	if desired != nil {
		route = desired.Auxiliary
		window = desired.window(route)
		threshold = compressionThreshold(root, desired.window(Selection{Provider: desired.SelectedProvider, Model: desired.SelectedModel}))
	}
	var outcome auxiliaryOutcome
	decisions := make([]slotDecision, 0, len(auxiliaryTasks))
	for _, task := range auxiliaryTasks {
		key, slot := auxiliarySlotKey(task), readSlot(root, task)
		current := slot.route()
		withheld := route != (Selection{}) && task == compressionTask && window < threshold
		var want json.RawMessage
		if route != (Selection{}) && !withheld {
			want = adapter.RawJSON(map[string]string{"provider": route.Provider, "model": route.Model})
		}
		record = adapter.ForgetVacated(record, key, current, adapter.YieldToUser)
		entry := record.Keys[key]
		action, err := adapter.DecideOwnedSetting(current, want, entry, adapter.YieldToUser)
		if err != nil {
			return outcome, err
		}
		decision := slotDecision{task: task, action: action, writes: action == adapter.SettingWrite && !adapter.SameJSON(current, want)}
		if action == adapter.SettingRestore {
			if decision.held, err = heldOriginal(entry); err != nil {
				return outcome, err
			}
		}
		if action != adapter.SettingLeave {
			record.Keys = adapter.RefreshOwnedSettings(record, key, action, slot.original(), want)
		}
		decisions = append(decisions, decision)
		if route != (Selection{}) {
			reportSlot(&outcome.status, key, action, current != nil, withheld, window, threshold)
		}
		if decision.writes || action == adapter.SettingRestore {
			outcome.status.Pending = append(outcome.status.Pending, key)
		}
	}
	outcome.keys = record.Keys
	outcome.changed = applySlots(root, route, decisions)
	return outcome, nil
}

// heldOriginal reads the original that entry recorded for a slot.
func heldOriginal(entry json.RawMessage) (slotOriginal, error) {
	recorded, err := adapter.DecodeOwnedSetting(entry)
	if err != nil {
		return slotOriginal{}, err
	}
	var held slotOriginal
	if err := json.Unmarshal(recorded.Original.Raw(), &held); err != nil || !recorded.Original.Present {
		return slotOriginal{}, errors.Join(errors.New("the original of a Hermes auxiliary slot cannot be read"), err)
	}
	return held, nil
}

// applySlots writes decisions into root and reports whether the file
// changed. The section goes back to what it was before AIGW made a mapping of
// it once every slot is decided, since each restored slot recorded the same
// section.
func applySlots(root *yaml.Node, route Selection, decisions []slotDecision) bool {
	changed := false
	var section *heldNode
	for _, decision := range decisions {
		switch {
		case decision.writes:
			writeSlot(root, decision.task, route)
			changed = true
		case decision.action == adapter.SettingRestore:
			restoreSlot(root, decision.task, decision.held)
			changed = true
			if held := decision.held.Section; section == nil && (!held.Present || held.Node != nil) {
				section = &held
			}
		}
	}
	if section != nil {
		restoreContainer(root, auxiliarySection, *section)
	}
	return changed
}

// reportSlot adds one slot of a selection that has an auxiliary model to
// status: written when AIGW writes it, the user's when the user set it or
// changed it after AIGW wrote it, and withheld when the auxiliary model's
// window is below the compression threshold. A slot that the transition
// changes is pending as well, whatever the selection.
func reportSlot(status *adapter.AuxiliaryStatus, slot string, action adapter.OwnedSettingAction, set, withheld bool, window, threshold int) {
	switch {
	case action == adapter.SettingWrite:
		status.Written = append(status.Written, slot)
	case action == adapter.SettingForget || (action == adapter.SettingLeave && set):
		status.UserSlots = append(status.UserSlots, slot)
	case withheld:
		status.Withheld = append(status.Withheld, adapter.WithheldSlot{Slot: slot, Window: window, Threshold: threshold})
	}
}

// window is the context window at which selection's provider entry lists its
// model, zero when the entry lists none.
func (desired Desired) window(selection Selection) int {
	for _, provider := range desired.Providers {
		for _, model := range provider.Models {
			if provider.ID == selection.Provider && model.ID == selection.Model {
				return model.ContextWindow
			}
		}
	}
	return 0
}

// Hermes' own values that decide its compression trigger, read from Hermes
// v0.23.5 (v0.23.5-2-ge7803cef6d).
const (
	// hermesCompressionRatio is the share of the window at which Hermes
	// compresses when `compression.threshold` sets none
	// (hermes_cli/config_defaults.py:576, agent/agent_init.py:1302).
	hermesCompressionRatio = 0.50
	// hermesSmallWindow and hermesSmallWindowRatio raise the ratio of a window
	// below 512,000 tokens to at least 0.75 (agent/context_compressor.py:1072-1073,
	// applied by _effective_threshold_percent at :2614-2618).
	hermesSmallWindow      = 512_000
	hermesSmallWindowRatio = 0.75
	// hermesMinimumWindow is MINIMUM_CONTEXT_LENGTH
	// (agent/model_metadata.py:281), the floor of the trigger, which is the
	// domain's lowest declared window: no model of a Hermes entry, the
	// auxiliary model included, declares a smaller one.
	hermesMinimumWindow = domain.MinContextWindow
	// hermesFlooredTriggerRatio is _MIN_CTX_TRIGGER_RATIO
	// (agent/context_compressor.py:2577): the share of the window that the
	// trigger keeps to when that floor would reach past it.
	hermesFlooredTriggerRatio = 0.85
)

// compressionThreshold is the number of tokens at which Hermes compresses a
// session on a model whose window is window, under root's `compression`
// section, as _derive_trigger computes it (agent/context_compressor.py
// :2510-2522): the ratio of `compression.threshold` or Hermes' default,
// raised for a small window, in tokens by _compute_threshold_tokens
// (:2628-2660) without an output reservation, which AIGW's entries do not
// set, and capped by a positive `compression.threshold_tokens`
// (_effective_threshold_cap, :2524-2527; agent/agent_init.py:1369-1371).
// Hermes lowers this trigger for the session to the compression model's
// window when that window is below it (agent/conversation_compression.py:2054).
// A ratio that Hermes cannot read gives the whole window, which no trigger
// reaches. Per-model ratios (`compression.model_thresholds`) and Hermes'
// built-in ratios for particular models are not read.
func compressionThreshold(root *yaml.Node, window int) int {
	settings := lookupValue(root, "compression")
	ratio, readable := hermesRatio(lookupValue(settings, "threshold"))
	if !readable {
		return window
	}
	if window < hermesSmallWindow {
		ratio = max(ratio, hermesSmallWindowRatio)
	}
	share := int(float64(window) * ratio)
	trigger := max(share, hermesMinimumWindow)
	ceiling := int(float64(window) * hermesFlooredTriggerRatio)
	if trigger > share && trigger > ceiling {
		trigger = max(share, ceiling)
	}
	if trigger >= window {
		trigger = max(1, min(ceiling, window-1))
	}
	if limit, set := hermesPositiveInt(lookupValue(settings, "threshold_tokens")); set {
		trigger = min(trigger, limit, window)
	}
	return trigger
}

// hermesRatio is the ratio that Hermes reads from node, Python's
// `float(value)`, or its default when node is absent. readable is false for a
// value that float() refuses.
func hermesRatio(node *yaml.Node) (float64, bool) {
	if node == nil {
		return hermesCompressionRatio, true
	}
	switch value := decodedScalar(node).(type) {
	case float64:
		return value, true
	case int:
		return float64(value), true
	case bool:
		if value {
			return 1, true
		}
		return 0, true
	case string:
		ratio, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		return ratio, err == nil
	}
	return 0, false
}

// hermesPositiveInt is the number that Hermes' _positive_int reads from node,
// Python's `int(value)` when it is positive (agent/agent_init.py:1287-1295).
func hermesPositiveInt(node *yaml.Node) (int, bool) {
	var number int
	switch value := decodedScalar(node).(type) {
	case int:
		number = value
	case float64:
		number = int(value)
	case bool:
		if value {
			number = 1
		}
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return 0, false
		}
		number = parsed
	}
	return number, number > 0
}

// decodedScalar is the value of a scalar node, following an alias to the
// scalar it names, and nil for any other node.
func decodedScalar(node *yaml.Node) any {
	node = deref(node)
	var value any
	if node == nil || node.Kind != yaml.ScalarNode || node.Decode(&value) != nil {
		return nil
	}
	return value
}
