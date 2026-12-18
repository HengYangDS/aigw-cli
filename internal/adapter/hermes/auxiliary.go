package hermes

import (
	"encoding/json"
	"fmt"
	"strings"

	"aigw-cli/internal/adapter"

	"go.yaml.in/yaml/v4"
)

// auxiliaryTasks are the tasks of Hermes' `auxiliary` section whose slots AIGW
// points at the auxiliary model, in the order in which it decides and creates
// them (decision D3 of the Change auxiliary-model-slots). Every other task
// stays as the file holds it.
var auxiliaryTasks = []string{"approval", "title_generation", "compression"}

const (
	// auxiliarySection is the section of Hermes' configuration that holds a
	// block for each auxiliary task.
	auxiliarySection = "auxiliary"
	// compressionTask is the task that AIGW writes only when the auxiliary
	// model's window holds Hermes' compression threshold.
	compressionTask = "compression"
)

// auxiliarySlotKey names task's slot, `auxiliary.<task>`, as the record of
// owned settings keys its entry and as status reports it.
func auxiliarySlotKey(task string) string { return auxiliarySection + "." + task }

// auxiliarySlot is one task's slot as Hermes' file holds it: the section and
// the task's block, each nil when absent, and whether either came through a
// merge key.
type auxiliarySlot struct {
	section, block *yaml.Node
	inherited      bool
}

func readSlot(root *yaml.Node, task string) auxiliarySlot {
	section, sectionInherited := lookupField(root, auxiliarySection)
	block, blockInherited := lookupField(section, task)
	return auxiliarySlot{section: section, block: block, inherited: sectionInherited || blockInherited}
}

// shared reports whether writing the slot could change another setting: its
// section, its block, or the block's provider or model is anchored or an
// alias, it comes through a merge key, or the block merges another mapping
// into itself.
func (slot auxiliarySlot) shared() bool {
	if slot.inherited {
		return true
	}
	for _, node := range []*yaml.Node{slot.section, slot.block} {
		if node != nil && (node.Anchor != "" || node.Kind == yaml.AliasNode) {
			return true
		}
	}
	if hasMergeKey(slot.block) {
		return true
	}
	for _, key := range []string{"provider", "model"} {
		node, _ := lookupField(slot.block, key)
		if node != nil && (node.Anchor != "" || node.Kind == yaml.AliasNode) {
			return true
		}
	}
	return false
}

// route is the slot's route as the record compares it. It is nil for a slot
// that runs on Hermes' main model, which Hermes' own test of a user-configured
// slot does not count (`_aux_slot_explicit`, hermes_cli/kanban_diagnostics.py
// lines 195-204 of v0.23.5): a provider that is absent, empty or `auto`, and no
// model, address or key. Any other slot's route names its provider, model and
// address and whether it carries a key, never the key itself; a slot that
// AIGW cannot write without changing another setting has a route of its own.
func (slot auxiliarySlot) route() json.RawMessage {
	if slot.shared() {
		return adapter.RawJSON(map[string]bool{"shared": true})
	}
	route := map[string]string{}
	for _, key := range []string{"provider", "model", "base_url", "api_key"} {
		if text := hermesText(lookupValue(slot.block, key)); text != "" {
			route[key] = text
		}
	}
	if strings.EqualFold(route["provider"], "auto") {
		delete(route, "provider")
	}
	if len(route) == 0 {
		return nil
	}
	if route["api_key"] != "" {
		route["api_key"] = "set"
	}
	return adapter.RawJSON(route)
}

// hermesText is the text that Hermes reads from a setting,
// `str(value or "").strip()`: empty for an absent, null, false, zero or empty
// value.
func hermesText(node *yaml.Node) string {
	switch {
	case node == nil:
		return ""
	case node.Kind == yaml.MappingNode || node.Kind == yaml.SequenceNode:
		if len(node.Content) == 0 {
			return ""
		}
		return node.Tag
	case node.Kind == yaml.AliasNode:
		return "*" + node.Value
	}
	var value any
	if node.Decode(&value) != nil {
		return strings.TrimSpace(node.Value)
	}
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(typed)
	case bool:
		if !typed {
			return ""
		}
	}
	if text := fmt.Sprint(value); text != "0" {
		return text
	}
	return ""
}

// heldNode is one node of a slot as it was before AIGW first wrote the slot:
// absent, a mapping whose own keys are held apart, or any other node.
type heldNode struct {
	Present bool          `json:"present"`
	Node    *recordedNode `json:"node,omitempty"`
}

// slotOriginal is what a slot held before AIGW first wrote it, as the slot's
// entry in the record of owned settings keeps it: the section and the task's
// block, which AIGW makes mappings of, and the block's provider and model,
// each as its node with its style and comments, so withdrawal puts each back
// as it was.
type slotOriginal struct {
	Section  heldNode `json:"section"`
	Block    heldNode `json:"block"`
	Provider heldNode `json:"provider"`
	Model    heldNode `json:"model"`
}

func holdContainer(node *yaml.Node) heldNode {
	if node == nil {
		return heldNode{}
	}
	if node.Kind == yaml.MappingNode {
		return heldNode{Present: true}
	}
	return heldNode{Present: true, Node: recordNode(node)}
}

func holdValue(node *yaml.Node) heldNode {
	if node == nil {
		return heldNode{}
	}
	return heldNode{Present: true, Node: recordNode(node)}
}

// original is what the slot holds now, as its entry records it.
func (slot auxiliarySlot) original() json.RawMessage {
	held := slotOriginal{Section: holdContainer(slot.section), Block: holdContainer(slot.block)}
	if slot.block != nil && slot.block.Kind == yaml.MappingNode {
		held.Provider, held.Model = holdValue(lookupValue(slot.block, "provider")), holdValue(lookupValue(slot.block, "model"))
	}
	return adapter.RawJSON(held)
}

// mappingAt is parent's mapping at key. An absent value becomes a new mapping
// at the end of parent, and a value that is no mapping is replaced by one in
// its place; a comment on the key stays there.
func mappingAt(parent *yaml.Node, key string) *yaml.Node {
	for index := 0; index < len(parent.Content); index += 2 {
		if parent.Content[index].Value == key {
			if value := parent.Content[index+1]; value.Kind == yaml.MappingNode {
				return value
			}
			parent.Content[index+1] = mapping()
			return parent.Content[index+1]
		}
	}
	node := mapping()
	setField(parent, key, node)
	return node
}

// putString sets key in block to the string value, keeping the comments of
// the value that it replaces.
func putString(block *yaml.Node, key, value string) {
	node := &yaml.Node{}
	node.SetString(value)
	if previous := field(block, key); previous != nil {
		node.HeadComment, node.LineComment, node.FootComment = previous.HeadComment, previous.LineComment, previous.FootComment
	}
	setField(block, key, node)
}

// writeSlot points task's slot at route: the provider entry and model, and
// nothing else of the block.
func writeSlot(root *yaml.Node, task string, route Selection) {
	block := mappingAt(mappingAt(root, auxiliarySection), task)
	putString(block, "provider", route.Provider)
	putString(block, "model", route.Model)
}

// restoreSlot puts back the provider and model that held recorded for task's
// slot, and its block when AIGW made a mapping of it and nothing more remains
// in it.
func restoreSlot(root *yaml.Node, task string, held slotOriginal) {
	section := field(root, auxiliarySection)
	block := field(section, task)
	if block == nil || block.Kind != yaml.MappingNode {
		return
	}
	setField(block, "provider", held.Provider.Node.node())
	setField(block, "model", held.Model.Node.node())
	restoreContainer(section, task, held.Block)
}

// restoreContainer puts back the value of key in parent that AIGW replaced by
// a mapping, once that mapping holds nothing: the node that held recorded, or
// no key when it was absent. A mapping that was there before is left.
func restoreContainer(parent *yaml.Node, key string, held heldNode) {
	node := field(parent, key)
	if node == nil || node.Kind != yaml.MappingNode || len(node.Content) > 0 || (held.Present && held.Node == nil) {
		return
	}
	if !held.Present {
		setField(parent, key, nil)
		return
	}
	for index := 0; index < len(parent.Content); index += 2 {
		if parent.Content[index].Value == key {
			parent.Content[index+1] = held.Node.node()
		}
	}
}
