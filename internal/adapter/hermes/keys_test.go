package hermes

import (
	"slices"
	"strings"
	"testing"

	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/domain"

	"go.yaml.in/yaml/v4"
)

// TestOwnedKeysCoverEveryWrittenField fails when the projection writes a field
// that the declaration omits. The declaration is what the client-depth check
// reads, so a field it misses would leave a wrong projection of that field
// passing with a notice. The fields come from `project` itself, on a selection
// whose provider entry AIGW owns.
//
// Each written path is matched against the declaration entry that names it
// exactly, not against a shorter entry that happens to contain it. A provider
// entry's own path would otherwise stand in for every field beneath it, and
// the test could not fail for a missing field.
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
	// Two connected providers: `project` writes both entries, and the
	// declaration must name both, not only the selected one.
	desired.Providers = append(desired.Providers, Provider{
		ID:                "aigw-other-openai",
		Name:              "Other",
		Endpoint:          "https://other.test",
		Protocol:          "openai",
		CredentialCommand: "/usr/local/bin/aigw credential hermes",
		Models:            []Model{{ID: "gpt-test"}},
	})
	root := mapping()
	project(root, desired)

	keys := ownedKeys(selected, []string{"aigw-gateway-anthropic", "aigw-other-openai"})
	written := writtenPaths(root, "")
	for _, path := range written {
		if !owned(keys, path) {
			t.Errorf("the projection writes %q and the declaration omits it", path)
		}
	}
	// A declared provider entry must be one the projection wrote whole: an
	// entry that drifts ahead of the projection would claim ownership of
	// configuration AIGW does not write.
	for _, declared := range keys {
		if !strings.HasPrefix(declared, "providers.") {
			continue
		}
		below := declared + "."
		if !slices.ContainsFunc(written, func(path string) bool { return strings.HasPrefix(path, below) }) {
			t.Errorf("the declaration names %q and the projection does not write it", declared)
		}
	}
}

// owned reports whether the declaration covers path: the path is one of its
// keys, or lies beneath one that `project` writes whole.
func owned(keys clientverification.OwnedKeys, path string) bool {
	for _, key := range keys {
		if path == key || strings.HasPrefix(path, key+".") {
			return true
		}
	}
	return false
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
