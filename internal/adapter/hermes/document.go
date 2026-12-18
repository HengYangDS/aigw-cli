package hermes

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"

	"aigw-cli/internal/adapter"

	"go.yaml.in/yaml/v4"
)

// The fields of the selection and of each provider entry, named once: the
// projection writes them and the declaration reads them.
const (
	modelKeyProvider = "provider"
	modelKeyDefault  = "default"
	modelKeyBaseURL  = "base_url"
	modelKeyAPIMode  = "api_mode"

	providerFieldName           = "name"
	providerFieldBaseURL        = "base_url"
	providerFieldTransport      = "transport"
	providerFieldKeyCommand     = "key_cmd"
	providerFieldModels         = "models"
	providerFieldDiscoverModels = "discover_models"
)

var modelKeys = []string{modelKeyProvider, modelKeyDefault, modelKeyBaseURL, modelKeyAPIMode}

const legacyProviderID = "aigw"

func mapping() *yaml.Node { return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"} }

// keyValue is the text of a mapping key, following an alias to the scalar it
// names: an alias key holds the anchor's name, not the key it stands for.
func keyValue(name *yaml.Node) string {
	name = deref(name)
	if name == nil || name.Kind != yaml.ScalarNode {
		return ""
	}
	return name.Value
}

func field(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for index := 0; index < len(node.Content); index += 2 {
		if keyValue(node.Content[index]) == key {
			return node.Content[index+1]
		}
	}
	return nil
}

// deref follows aliases to the node they name.
func deref(node *yaml.Node) *yaml.Node {
	for node != nil && node.Kind == yaml.AliasNode {
		node = node.Alias
	}
	return node
}

// lookupField returns the value of key in node as YAML resolves it: the
// mapping's own key first, then the mappings its merge keys (`<<`) name,
// earlier ones before later ones. inherited reports that the value came
// through a merge key.
func lookupField(node *yaml.Node, key string) (*yaml.Node, bool) {
	return lookupFieldWithin(deref(node), key, nil)
}

func lookupValue(node *yaml.Node, key string) *yaml.Node {
	value, _ := lookupField(node, key)
	return value
}

func lookupFieldWithin(node *yaml.Node, key string, seen []*yaml.Node) (*yaml.Node, bool) {
	if node == nil || node.Kind != yaml.MappingNode || slices.Contains(seen, node) {
		return nil, false
	}
	seen = append(seen, node)
	var merged []*yaml.Node
	for index := 0; index+1 < len(node.Content); index += 2 {
		name, value := node.Content[index], node.Content[index+1]
		if name.Tag == "!!merge" {
			merged = append(merged, mergeMappings(value)...)
			continue
		}
		if keyValue(name) == key {
			return value, false
		}
	}
	for _, source := range merged {
		if value, _ := lookupFieldWithin(source, key, seen); value != nil {
			return value, true
		}
	}
	return nil, false
}

// mergeMappings lists the mappings that a merge key's value merges: one
// mapping, or a sequence of them, each possibly through an alias.
func mergeMappings(value *yaml.Node) []*yaml.Node {
	value = deref(value)
	if value == nil {
		return nil
	}
	if value.Kind == yaml.MappingNode {
		return []*yaml.Node{value}
	}
	if value.Kind != yaml.SequenceNode {
		return nil
	}
	mappings := make([]*yaml.Node, 0, len(value.Content))
	for _, item := range value.Content {
		if item = deref(item); item != nil && item.Kind == yaml.MappingNode {
			mappings = append(mappings, item)
		}
	}
	return mappings
}

// hasMergeKey reports whether node is a mapping that holds a merge key.
func hasMergeKey(node *yaml.Node) bool {
	node = deref(node)
	if node == nil || node.Kind != yaml.MappingNode {
		return false
	}
	for index := 0; index+1 < len(node.Content); index += 2 {
		if node.Content[index].Tag == "!!merge" {
			return true
		}
	}
	return false
}

func setField(node *yaml.Node, key string, value *yaml.Node) {
	for index := 0; index < len(node.Content); index += 2 {
		if keyValue(node.Content[index]) != key {
			continue
		}
		if value == nil {
			node.Content = append(node.Content[:index], node.Content[index+2:]...)
		} else {
			// A key's line comment follows its value: left on the key, it would
			// end the line before a flow value and leave unreadable YAML.
			name := node.Content[index]
			if name.LineComment != "" && value.LineComment == "" {
				value.LineComment, name.LineComment = name.LineComment, ""
			}
			node.Content[index+1] = value
		}
		return
	}
	if value != nil {
		name := &yaml.Node{}
		name.SetString(key)
		node.Content = append(node.Content, name, value)
	}
}

func setString(node *yaml.Node, key, value string) {
	child := &yaml.Node{}
	child.SetString(value)
	setField(node, key, child)
}

// parse reads Hermes' configuration. AIGW refuses one that does not parse,
// because it could not preserve what the file holds.
func parse(data []byte) (*yaml.Node, error) {
	root, err := parseDocument(data)
	if err != nil {
		return nil, adapter.NewConflictError(err.Error(), adapter.Rerun("Correct the YAML in Hermes' configuration file, then run the same command again."), err)
	}
	return root, nil
}

func parseDocument(data []byte) (*yaml.Node, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var document yaml.Node
	err := decoder.Decode(&document)
	if errors.Is(err, io.EOF) {
		return mapping(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("read Hermes YAML: %w", err)
	}
	if err := decoder.Decode(&yaml.Node{}); !errors.Is(err, io.EOF) {
		return nil, errors.New("Hermes configuration must contain exactly one YAML document")
	}
	root := document.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, errors.New("Hermes configuration must be a YAML mapping")
	}
	var checked map[string]any
	if err := root.Decode(&checked); err != nil {
		return nil, fmt.Errorf("ambiguous Hermes configuration: %w", err)
	}
	for _, key := range []string{"model", "providers"} {
		node := field(root, key)
		if node == nil {
			if lookupValue(root, key) != nil {
				return nil, fmt.Errorf("Hermes %s is supplied through a YAML merge key; use an independent value before enabling the client", key)
			}
			continue
		}
		if node.Anchor != "" || node.Kind == yaml.AliasNode {
			return nil, fmt.Errorf("Hermes %s uses a shared YAML anchor; use an independent value before enabling the client", key)
		}
		if key == "model" && node.Kind == yaml.ScalarNode && node.Tag == "!!str" {
			continue
		}
		if node.Kind != yaml.MappingNode {
			return nil, fmt.Errorf("Hermes %s must be a mapping", key)
		}
	}
	if model := field(root, "model"); model != nil && model.Kind == yaml.MappingNode {
		for _, key := range modelKeys {
			node := field(model, key)
			if node == nil {
				if lookupValue(model, key) != nil {
					return nil, fmt.Errorf("Hermes model.%s is supplied through a YAML merge key; use an independent value before enabling the client", key)
				}
				continue
			}
			if node.Anchor != "" || node.Kind == yaml.AliasNode {
				return nil, fmt.Errorf("Hermes model.%s uses a shared YAML anchor; use an independent value before enabling the client", key)
			}
		}
	}
	return root, nil
}

// encode writes root as YAML with an indentation of two spaces, sequences
// indented below their key, and no line folded, whatever the library's
// defaults are.
func encode(root *yaml.Node) ([]byte, error) {
	return yaml.Dump(root, yaml.WithV3Defaults(), yaml.WithIndent(2), yaml.WithCompactSeqIndent(false), yaml.WithLineWidth(-1))
}

// encodeDocument is encode for a whole configuration. It reads its own output
// back and refuses one that does not parse, such as a change that left an
// alias without its anchor.
func encodeDocument(root *yaml.Node) ([]byte, error) {
	data, err := encode(root)
	if err != nil {
		return nil, err
	}
	if _, err := parseDocument(data); err != nil {
		return nil, fmt.Errorf("Hermes configuration would not read back after the change: %w", err)
	}
	return data, nil
}

// VerificationGatewayIdleExitSeconds bounds how long the gateway that a
// verification chat auto-starts stays up without clients or work.
const VerificationGatewayIdleExitSeconds = 2

// PrepareVerification preserves native settings in an isolated projection,
// disables dependency installation, passive software-update checks and launcher
// publication, leaves out operator extensions, and bounds the idle life of the
// gateway a chat starts.
func (plan *Plan) PrepareVerification() ([]byte, error) {
	if !plan.configBefore.Exists {
		return nil, errors.New("Hermes native configuration is missing; run aigw sync")
	}
	data := plan.configBefore.Data
	if plan.Action == "write" {
		data = plan.configAfter
	}
	root, err := parse(data)
	if err != nil {
		return nil, err
	}
	for _, policy := range []struct{ section, setting, tag, value string }{
		{"security", "allow_lazy_installs", "!!bool", "false"},
		{"updates", "check", "!!bool", "false"},
		{"cli", "expose_on_path", "!!bool", "false"},
		{"gateway", "unmanaged_idle_exit_seconds", "!!int", strconv.Itoa(VerificationGatewayIdleExitSeconds)},
	} {
		section := field(root, policy.section)
		if section == nil {
			if lookupValue(root, policy.section) != nil {
				return nil, fmt.Errorf("Hermes %s is supplied through a YAML merge key for verification; use an independent value", policy.section)
			}
			section = mapping()
			setField(root, policy.section, section)
		}
		if section.Kind != yaml.MappingNode || section.Anchor != "" {
			return nil, fmt.Errorf("Hermes %s must be an independent mapping for verification", policy.section)
		}
		setField(section, policy.setting, &yaml.Node{Kind: yaml.ScalarNode, Tag: policy.tag, Value: policy.value})
	}
	// Dependency-only profiles retain the native member union; the probe itself
	// must not activate operator plugins or their credential-backed providers,
	// start operator MCP servers or run operator shell hooks.
	plugins := mapping()
	setField(plugins, "enabled", &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"})
	setField(root, "plugins", plugins)
	setField(root, "mcp_servers", mapping())
	setField(root, "hooks", mapping())
	setField(root, "hooks_auto_accept", nil)
	if memory := field(root, "memory"); memory != nil {
		if memory.Kind != yaml.MappingNode || memory.Anchor != "" {
			return nil, errors.New("Hermes memory must be an independent mapping for verification")
		}
		setField(memory, "provider", nil)
	}
	// A merge into memory, or a root merge that supplies memory, can still
	// name a provider once the direct key is gone.
	if lookupValue(lookupValue(root, "memory"), "provider") != nil {
		return nil, errors.New("Hermes memory.provider is supplied through a YAML merge key; use an independent value for verification")
	}
	// A replaced setting can hold an anchor that another setting still
	// references; encode refuses a projection that would not read back.
	data, err = encodeDocument(root)
	if err != nil {
		return nil, fmt.Errorf("Hermes verification settings are shared through YAML anchors; use independent values: %w", err)
	}
	return data, nil
}

func selectedModel(root *yaml.Node) *yaml.Node {
	model := lookupValue(root, "model")
	if model == nil || model.Kind != yaml.MappingNode {
		return model
	}
	selected := mapping()
	for _, key := range modelKeys {
		setField(selected, key, lookupValue(model, key))
	}
	return selected
}

func managedBytes(root *yaml.Node, providerIDs []string) ([]byte, error) {
	selected := mapping()
	setField(selected, "model", selectedModel(root))
	providers := mapping()
	for _, providerID := range providerIDs {
		setField(providers, providerID, lookupValue(lookupValue(root, "providers"), providerID))
	}
	if !slices.Contains(providerIDs, legacyProviderID) {
		setField(providers, legacyProviderID, lookupValue(lookupValue(root, "providers"), legacyProviderID))
	}
	setField(selected, "providers", providers)
	var value map[string]any
	if err := selected.Decode(&value); err != nil {
		return nil, err
	}
	return json.Marshal(value)
}

func nativeProtocol(wire string) (string, error) {
	protocol, found := map[string]string{
		"responses": "codex_responses",
		"anthropic": "anthropic_messages",
		"chat":      "chat_completions",
	}[wire]
	if !found {
		return "", fmt.Errorf("unsupported Hermes protocol %q", wire)
	}
	return protocol, nil
}

func project(root *yaml.Node, desired Desired) {
	model := field(root, "model")
	if model == nil || model.Kind != yaml.MappingNode {
		model = mapping()
		setField(root, "model", model)
	}
	setString(model, modelKeyProvider, desired.SelectedProvider)
	setString(model, modelKeyDefault, desired.SelectedModel)
	selected := desired.Providers[slices.IndexFunc(desired.Providers, func(provider Provider) bool { return provider.ID == desired.SelectedProvider })]
	setString(model, modelKeyBaseURL, selected.Endpoint)
	protocol, _ := nativeProtocol(selected.Protocol)
	setString(model, modelKeyAPIMode, protocol)
	providers := field(root, "providers")
	if providers == nil {
		providers = mapping()
		setField(root, "providers", providers)
	}
	for _, desiredProvider := range desired.Providers {
		provider := mapping()
		if desiredProvider.Name != "" {
			setString(provider, providerFieldName, desiredProvider.Name)
		}
		setString(provider, providerFieldBaseURL, desiredProvider.Endpoint)
		protocol, _ := nativeProtocol(desiredProvider.Protocol)
		setString(provider, providerFieldTransport, protocol)
		setString(provider, providerFieldKeyCommand, desiredProvider.CredentialCommand)
		setField(provider, providerFieldModels, modelsNode(desiredProvider.Models))
		discovery := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "false"}
		setField(provider, providerFieldDiscoverModels, discovery)
		setField(providers, desiredProvider.ID, provider)
	}
}

func ownedProviderOrder(root *yaml.Node, ids []string) []string {
	providers := field(root, "providers")
	var order []string
	if providers != nil {
		for index := 0; index < len(providers.Content); index += 2 {
			id := keyValue(providers.Content[index])
			if slices.Contains(ids, id) {
				order = append(order, id)
			}
		}
	}
	return order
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
		if mergedValue(providers, id) != nil {
			return fmt.Errorf("Hermes providers.%s is also supplied through a YAML merge key; give it an independent value before enabling the client", id)
		}
		if name := directKeyNode(providers, id); name != nil && (name.Anchor != "" || name.Kind == yaml.AliasNode) {
			return fmt.Errorf("Hermes providers.%s uses a shared YAML anchor; give it an independent value before enabling the client", id)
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
			if containsMergeKey(node) {
				return fmt.Errorf("Hermes providers.%s.%s uses a YAML merge key; give it an independent value before enabling the client", id, key)
			}
			if containsShared(node) {
				return fmt.Errorf("Hermes providers.%s.%s uses a shared YAML anchor; give it an independent value before enabling the client", id, key)
			}
		}
	}
	return nil
}

// directKeyNode is the key node of key as mapping node holds it itself, nil
// when node holds no direct key for it.
func directKeyNode(node *yaml.Node, key string) *yaml.Node {
	node = deref(node)
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for index := 0; index+1 < len(node.Content); index += 2 {
		if node.Content[index].Tag != "!!merge" && keyValue(node.Content[index]) == key {
			return node.Content[index]
		}
	}
	return nil
}

// mergedValue is the value that node's merge keys supply for key, nil when no
// merge source holds it.
func mergedValue(node *yaml.Node, key string) *yaml.Node {
	node = deref(node)
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for index := 0; index+1 < len(node.Content); index += 2 {
		if node.Content[index].Tag != "!!merge" {
			continue
		}
		for _, source := range mergeMappings(node.Content[index+1]) {
			if value, _ := lookupField(source, key); value != nil {
				return value
			}
		}
	}
	return nil
}

// containsMergeKey reports whether node, a mapping or any node below it,
// holds a merge key.
func containsMergeKey(node *yaml.Node) bool {
	node = deref(node)
	if node == nil {
		return false
	}
	if node.Kind == yaml.MappingNode {
		for index := 0; index+1 < len(node.Content); index += 2 {
			if node.Content[index].Tag == "!!merge" {
				return true
			}
		}
	}
	for _, child := range node.Content {
		if containsMergeKey(child) {
			return true
		}
	}
	return false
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
