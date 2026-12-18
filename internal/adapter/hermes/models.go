package hermes

import (
	"slices"
	"strconv"

	"go.yaml.in/yaml/v4"
)

// Model is one model that a Hermes provider entry lists: its ID, and the
// context window, in tokens, at which Hermes runs it.
type Model struct {
	ID            string
	ContextWindow int
}

// listsModel reports whether models holds the model with the given ID.
func listsModel(models []Model, id string) bool {
	return slices.ContainsFunc(models, func(model Model) bool { return model.ID == id })
}

// modelsNode is the `models` value that AIGW writes for a provider entry: a
// mapping, in the order of models, from each ID to the one setting that AIGW
// owns for a model, its context window as Hermes' `context_length`.
func modelsNode(models []Model) *yaml.Node {
	node := mapping()
	for _, model := range models {
		settings := mapping()
		setField(settings, "context_length", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.Itoa(model.ContextWindow)})
		setField(node, model.ID, settings)
	}
	return node
}

// modelsInOrder reports whether root's entry of each desired provider lists
// that provider's models in their order. The digest of the owned settings does
// not see the order of a mapping's keys, so a projection compares it here.
func modelsInOrder(root *yaml.Node, desired Desired) bool {
	providers := lookupValue(root, "providers")
	for _, provider := range desired.Providers {
		listed := modelIDs(lookupValue(lookupValue(providers, provider.ID), "models"))
		if !slices.EqualFunc(listed, provider.Models, func(id string, model Model) bool { return id == model.ID }) {
			return false
		}
	}
	return true
}

// modelIDs returns the IDs of the models that a provider entry lists, in the
// order of its `models` node. It reads the two shapes that AIGW has written:
// the mapping from each ID to that model's settings, and the sequence of IDs
// that the releases before the mapping wrote. A node of any other shape lists
// no model.
func modelIDs(models *yaml.Node) []string {
	models = deref(models)
	if models == nil {
		return nil
	}
	var ids []string
	if models.Kind == yaml.SequenceNode {
		for _, id := range models.Content {
			if id.Kind != yaml.ScalarNode {
				return nil
			}
			ids = append(ids, id.Value)
		}
	}
	if models.Kind == yaml.MappingNode {
		for index := 0; index+1 < len(models.Content); index += 2 {
			id, settings := deref(models.Content[index]), deref(models.Content[index+1])
			if id == nil || id.Kind != yaml.ScalarNode || settings == nil || settings.Kind != yaml.MappingNode {
				return nil
			}
			ids = append(ids, id.Value)
		}
	}
	return ids
}

// reorderedModels reports whether root lists the models of an entry of
// written, the projection that AIGW wrote, in another order: the same models,
// whose settings the record's digest proves unchanged, in an order that AIGW
// did not write, which that digest does not see. An entry that lists other
// models than written gives no verdict, because AIGW did not write written
// there.
func reorderedModels(root *yaml.Node, written []Provider) bool {
	providers := lookupValue(root, "providers")
	for _, provider := range written {
		ids := make([]string, 0, len(provider.Models))
		for _, model := range provider.Models {
			ids = append(ids, model.ID)
		}
		listed := modelIDs(lookupValue(lookupValue(providers, provider.ID), "models"))
		if !slices.Equal(listed, ids) && slices.Equal(slices.Sorted(slices.Values(listed)), slices.Sorted(slices.Values(ids))) {
			return true
		}
	}
	return false
}
