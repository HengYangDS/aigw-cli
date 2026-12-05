package hermes

import (
	"testing"

	"aigw-cli/internal/domain"

	"go.yaml.in/yaml/v4"
)

// TestOwnedKeysCoverEveryWrittenField fails when the projection writes a field
// that the declaration omits. The declaration is what the client-depth check
// reads, so a field it misses would leave a wrong projection of that field
// passing with a notice. The fields come from `project` itself, on a selection
// whose provider entry AIGW owns.
func TestOwnedKeysCoverEveryWrittenField(t *testing.T) {
	selected := domain.Runtime{
		ProviderID:    "gateway",
		Model:         domain.NewModelRef("gateway", "claude-test"),
		UpstreamModel: "claude-test",
		Protocol:      domain.ProtocolAnthropic,
	}
	desired := Desired{
		SelectedProvider: "aigw-gateway-anthropic",
		SelectedModel:    "claude-test",
		Providers: []Provider{{
			ID:                "aigw-gateway-anthropic",
			Name:              "Gateway",
			Endpoint:          "https://gateway.test",
			Protocol:          "anthropic",
			CredentialCommand: "/usr/local/bin/aigw credential hermes",
			Models:            []Model{{ID: "claude-test"}},
		}},
	}
	root := mapping()
	project(root, desired)

	keys := ownedKeys(selected)
	for _, written := range writtenPaths(root, "") {
		if _, owned := keys.Owns("`" + written + "`"); !owned {
			t.Errorf("the projection writes %q and the declaration omits it", written)
		}
	}
}

// writtenPaths returns the dotted paths of node's scalar fields, a mapping
// under `providers` as `providers.<id>.<field>`.
func writtenPaths(node *yaml.Node, prefix string) []string {
	var paths []string
	if node.Kind != yaml.MappingNode {
		return paths
	}
	for index := 0; index < len(node.Content); index += 2 {
		name := node.Content[index].Value
		value := node.Content[index+1]
		path := name
		if prefix != "" {
			path = prefix + "." + name
		}
		if value.Kind == yaml.MappingNode {
			paths = append(paths, writtenPaths(value, path)...)
			continue
		}
		paths = append(paths, path)
	}
	return paths
}
