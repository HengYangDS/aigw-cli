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

func field(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for index := 0; index < len(node.Content); index += 2 {
		if node.Content[index].Value == key {
			return node.Content[index+1]
		}
	}
	return nil
}

func setField(node *yaml.Node, key string, value *yaml.Node) {
	for index := 0; index < len(node.Content); index += 2 {
		if node.Content[index].Value != key {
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
	return root, nil
}

// encode writes root as YAML with an indentation of two spaces, sequences
// indented below their key, and no line folded, whatever the library's
// defaults are.
func encode(root *yaml.Node) ([]byte, error) {
	return yaml.Dump(root, yaml.WithV3Defaults(), yaml.WithIndent(2), yaml.WithCompactSeqIndent(false), yaml.WithLineWidth(-1))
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
	data, err = encode(root)
	if err != nil {
		return nil, err
	}
	// A replaced setting can hold an anchor that another setting still
	// references; the projection must stay readable on its own.
	if _, err := parse(data); err != nil {
		return nil, fmt.Errorf("Hermes verification settings are shared through YAML anchors; use independent values: %w", err)
	}
	return data, nil
}

func selectedModel(root *yaml.Node) *yaml.Node {
	model := field(root, "model")
	if model == nil || model.Kind != yaml.MappingNode {
		return model
	}
	selected := mapping()
	for _, key := range modelKeys {
		setField(selected, key, field(model, key))
	}
	return selected
}

func managedBytes(root *yaml.Node, providerIDs []string) ([]byte, error) {
	selected := mapping()
	setField(selected, "model", selectedModel(root))
	providers := mapping()
	for _, providerID := range providerIDs {
		setField(providers, providerID, field(field(root, "providers"), providerID))
	}
	if !slices.Contains(providerIDs, legacyProviderID) {
		setField(providers, legacyProviderID, field(field(root, "providers"), legacyProviderID))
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
			id := providers.Content[index].Value
			if slices.Contains(ids, id) {
				order = append(order, id)
			}
		}
	}
	return order
}
