package hermes

// The tests in this file cover the Hermes YAML document model's defensive
// branches: malformed and shared documents, merge-key refusals, verification
// preparation, and the scalar readers behind the compression threshold.

import (
	"strings"
	"testing"

	"aigw-cli/internal/platform"

	"go.yaml.in/yaml/v4"
)

func parsed(t *testing.T, text string) *yaml.Node {
	t.Helper()
	root, err := parse([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestDocumentHelpersReadAndDereferenceNodes(t *testing.T) {
	if got := keyValue(&yaml.Node{Kind: yaml.SequenceNode}); got != "" {
		t.Errorf("keyValue of a sequence = %q, want empty", got)
	}
	if got := field(nil, "a"); got != nil {
		t.Errorf("field of nil = %v, want nil", got)
	}
	if got := field(&yaml.Node{Kind: yaml.ScalarNode}, "a"); got != nil {
		t.Errorf("field of a scalar = %v, want nil", got)
	}
	root := parsed(t, lines("base: &b", "  x: 1", "alias: *b"))
	alias := field(root, "alias")
	if got := deref(alias); got == nil || got.Kind != yaml.MappingNode || got.Anchor != "b" {
		t.Errorf("deref(alias) = %v, want the anchored mapping", got)
	}
	if got := mergeMappings(nil); got != nil {
		t.Errorf("mergeMappings(nil) = %v, want nil", got)
	}
	if got := mergeMappings(&yaml.Node{Kind: yaml.ScalarNode}); got != nil {
		t.Errorf("mergeMappings(scalar) = %v, want nil", got)
	}
	if got := mergeMappings(field(root, "base")); len(got) != 1 || got[0].Kind != yaml.MappingNode {
		t.Errorf("mergeMappings(mapping) = %v, want one mapping", got)
	}
	seq := &yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{
		field(root, "base"), alias, {Kind: yaml.ScalarNode, Value: "skip"},
	}}
	if got := mergeMappings(seq); len(got) != 2 {
		t.Errorf("mergeMappings(sequence) = %d mappings, want 2", len(got))
	}
	if hasMergeKey(root) {
		t.Error("hasMergeKey(root) = true, want false")
	}
	merged := parsed(t, lines("base: &b", "  x: 1", "<<: *b"))
	if !hasMergeKey(merged) {
		t.Error("hasMergeKey(mapping with <<) = false, want true")
	}
	if got := lookupValue(merged, "x"); got == nil || got.Value != "1" {
		t.Errorf("lookupValue through merge key = %v, want 1", got)
	}
	if got := lookupValue(merged, "absent"); got != nil {
		t.Errorf("lookupValue of absent = %v, want nil", got)
	}
}

func TestParseDocumentRefusesSharedOrMalformedDocuments(t *testing.T) {
	for _, item := range []struct{ name, text, want string }{
		{name: "invalid YAML", text: "a: [\n", want: "read Hermes YAML"},
		{name: "two documents", text: "a: 1\n---\nb: 2\n", want: "exactly one YAML document"},
		{name: "non-mapping root", text: "- a\n", want: "must be a YAML mapping"},
		{name: "model through merge", text: lines("base: &b", "  model: {}", "<<: *b"), want: "Hermes model is supplied through a YAML merge key"},
		{name: "model anchored", text: lines("model: &m", "  provider: x"), want: "Hermes model uses a shared YAML anchor"},
		{name: "model scalar not text", text: "model: 3\n", want: "Hermes model must be a mapping"},
		{name: "providers anchored", text: "providers: &p {}\n", want: "Hermes providers uses a shared YAML anchor"},
		{name: "providers sequence", text: "providers: [a]\n", want: "Hermes providers must be a mapping"},
		{name: "model field through merge", text: lines("base: &b", "  provider: x", "model:", "  <<: *b", "  default: y"), want: "Hermes model.provider is supplied through a YAML merge key"},
		{name: "model field anchored", text: lines("model:", "  provider: &p aigw"), want: "Hermes model.provider uses a shared YAML anchor"},
	} {
		t.Run(item.name, func(t *testing.T) {
			if _, err := parseDocument([]byte(item.text)); err == nil || !strings.Contains(err.Error(), item.want) {
				t.Fatalf("parseDocument = %v, want error containing %q", err, item.want)
			}
		})
	}
	if _, err := parse([]byte("a: [\n")); err == nil || !strings.Contains(err.Error(), "read Hermes YAML") {
		t.Errorf("parse of invalid YAML = %v, want a conflict error", err)
	}
	root := parsed(t, "model: gpt\n")
	if got := field(root, "model"); got == nil || got.Value != "gpt" {
		t.Errorf("model text scalar = %v, want gpt", got)
	}
}

func TestEncodeDocumentRefusesAnAliasWithoutItsAnchor(t *testing.T) {
	root := parsed(t, lines("a: &x 1", "b: *x"))
	field(root, "a").Anchor = ""
	if _, err := encodeDocument(root); err == nil || !strings.Contains(err.Error(), "would not read back") {
		t.Fatalf("encodeDocument = %v, want a read-back error", err)
	}
}

func TestPrepareVerificationRefusesSharedOrMissingConfiguration(t *testing.T) {
	if _, err := (&Plan{}).PrepareVerification(); err == nil || !strings.Contains(err.Error(), "missing") {
		t.Errorf("PrepareVerification without a configuration = %v, want a missing error", err)
	}
	broken := &Plan{configBefore: platform.FileSnapshot{Exists: true, Data: []byte("a: [\n")}}
	if _, err := broken.PrepareVerification(); err == nil || !strings.Contains(err.Error(), "read Hermes YAML") {
		t.Errorf("PrepareVerification of invalid YAML = %v, want a parse error", err)
	}
	written := &Plan{
		Action:       "write",
		configBefore: platform.FileSnapshot{Exists: true, Data: []byte("terminal: {}\n")},
		configAfter:  []byte("terminal:\n  backend: local\n"),
	}
	data, err := written.PrepareVerification()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "backend: local") || !strings.Contains(string(data), "allow_lazy_installs: false") {
		t.Errorf("PrepareVerification of a write did not use the written configuration:\n%s", data)
	}
	for _, item := range []struct{ name, text, want string }{
		{name: "section through merge", text: lines("base: &b", "  security: {}", "<<: *b"), want: "Hermes security is supplied through a YAML merge key for verification"},
		{name: "section anchored", text: "security: &s {}\n", want: "Hermes security must be an independent mapping for verification"},
		{name: "section scalar", text: "security: true\n", want: "Hermes security must be an independent mapping for verification"},
		{name: "memory sequence", text: "memory: [a]\n", want: "Hermes memory must be an independent mapping for verification"},
		{name: "memory provider through merge", text: lines("base: &b", "  provider: x", "memory:", "  <<: *b"), want: "Hermes memory.provider is supplied through a YAML merge key"},
		{name: "replaced setting anchored", text: lines("security:", "  allow_lazy_installs: &a true", "other: *a"), want: "shared through YAML anchors"},
	} {
		t.Run(item.name, func(t *testing.T) {
			plan := &Plan{configBefore: platform.FileSnapshot{Exists: true, Data: []byte(item.text)}}
			if _, err := plan.PrepareVerification(); err == nil || !strings.Contains(err.Error(), item.want) {
				t.Fatalf("PrepareVerification = %v, want error containing %q", err, item.want)
			}
		})
	}
}

func TestRefuseSharedManagedNamesTheSharedForm(t *testing.T) {
	for _, item := range []struct{ name, text, want string }{
		{name: "entry through merge", text: lines("base: &b", "  aigw: {base_url: https://x}", "providers:", "  <<: *b"), want: "providers.aigw is supplied through a YAML merge key"},
		{name: "entry also merged", text: lines("base: &b", "  aigw: {base_url: https://x}", "providers:", "  <<: *b", "  aigw: {base_url: https://y}"), want: "providers.aigw is also supplied through a YAML merge key"},
		{name: "key anchored", text: lines("providers:", "  &k aigw: {base_url: https://x}"), want: "providers.aigw uses a shared YAML anchor"},
		{name: "entry anchored", text: lines("providers:", "  aigw: &e {base_url: https://x}"), want: "providers.aigw uses a shared YAML anchor"},
		{name: "entry merge key", text: lines("defaults: &d {base_url: https://x}", "providers:", "  aigw:", "    <<: *d"), want: "providers.aigw uses a YAML merge key"},
		{name: "field merge key", text: lines("defaults: &d", "  <<: {base_url: https://x}", "providers:", "  aigw:", "    models:", "      - <<: *d"), want: "providers.aigw.models uses a YAML merge key"},
		{name: "field shared anchor", text: lines("providers:", "  aigw:", "    models:", "      - &m {id: x}", "      - *m"), want: "providers.aigw.models uses a shared YAML anchor"},
	} {
		t.Run(item.name, func(t *testing.T) {
			root := parsed(t, item.text)
			if err := refuseSharedManaged(root, []string{"aigw"}); err == nil || !strings.Contains(err.Error(), item.want) {
				t.Fatalf("refuseSharedManaged = %v, want error containing %q", err, item.want)
			}
		})
	}
	independent := parsed(t, lines("providers:", "  aigw:", "    base_url: https://x"))
	if err := refuseSharedManaged(independent, []string{"aigw"}); err != nil {
		t.Errorf("refuseSharedManaged of an independent entry = %v, want nil", err)
	}
	if err := refuseSharedManaged(independent, []string{"other"}); err != nil {
		t.Errorf("refuseSharedManaged of an absent provider = %v, want nil", err)
	}
}

func TestSharedValueHelpersReadNodesDirectly(t *testing.T) {
	if directKeyNode(nil, "a") != nil || directKeyNode(&yaml.Node{Kind: yaml.ScalarNode}, "a") != nil {
		t.Error("directKeyNode of a non-mapping = non-nil, want nil")
	}
	if directKeyNode(mapping(), "a") != nil {
		t.Error("directKeyNode of an empty mapping = non-nil, want nil")
	}
	if mergedValue(nil, "a") != nil || mergedValue(&yaml.Node{Kind: yaml.ScalarNode}, "a") != nil {
		t.Error("mergedValue of a non-mapping = non-nil, want nil")
	}
	if containsMergeKey(nil) {
		t.Error("containsMergeKey(nil) = true, want false")
	}
	if containsShared(nil) {
		t.Error("containsShared(nil) = true, want false")
	}
	root := parsed(t, lines("base: &b", "  aigw: {base_url: https://x}", "providers:", "  <<: *b"))
	providers := field(root, "providers")
	if got := mergedValue(providers, "aigw"); got == nil {
		t.Error("mergedValue of a merged provider = nil, want its value")
	}
	if got := mergedValue(providers, "absent"); got != nil {
		t.Errorf("mergedValue of an absent key = %v, want nil", got)
	}
}

func TestHermesRatioAndPositiveIntReadScalars(t *testing.T) {
	for _, item := range []struct {
		name, text string
		ratio      float64
		readable   bool
	}{
		{name: "int", text: "v: 2\n", ratio: 2, readable: true},
		{name: "float", text: "v: 0.25\n", ratio: 0.25, readable: true},
		{name: "true", text: "v: true\n", ratio: 1, readable: true},
		{name: "false", text: "v: false\n", ratio: 0, readable: true},
		{name: "numeric text", text: "v: ' 0.4 '\n", ratio: 0.4, readable: true},
		{name: "unreadable text", text: "v: half\n", ratio: 0, readable: false},
		{name: "mapping", text: "v: {a: 1}\n", ratio: 0, readable: false},
	} {
		t.Run(item.name, func(t *testing.T) {
			root := parsed(t, item.text)
			ratio, readable := hermesRatio(lookupValue(root, "v"))
			if ratio != item.ratio || readable != item.readable {
				t.Fatalf("hermesRatio = %v, %v; want %v, %v", ratio, readable, item.ratio, item.readable)
			}
		})
	}
	if ratio, readable := hermesRatio(nil); ratio != hermesCompressionRatio || !readable {
		t.Errorf("hermesRatio(nil) = %v, %v; want the default ratio", ratio, readable)
	}
	for _, item := range []struct {
		name, text string
		number     int
		ok         bool
	}{
		{name: "int", text: "v: 3\n", number: 3, ok: true},
		{name: "float", text: "v: 3.9\n", number: 3, ok: true},
		{name: "true", text: "v: true\n", number: 1, ok: true},
		{name: "false", text: "v: false\n", number: 0, ok: false},
		{name: "text", text: "v: ' 5 '\n", number: 5, ok: true},
		{name: "unreadable text", text: "v: five\n", number: 0, ok: false},
		{name: "zero", text: "v: 0\n", number: 0, ok: false},
		{name: "negative", text: "v: -2\n", number: -2, ok: false},
		{name: "mapping", text: "v: {a: 1}\n", number: 0, ok: false},
	} {
		t.Run(item.name, func(t *testing.T) {
			root := parsed(t, item.text)
			number, ok := hermesPositiveInt(lookupValue(root, "v"))
			if number != item.number || ok != item.ok {
				t.Fatalf("hermesPositiveInt = %v, %v; want %v, %v", number, ok, item.number, item.ok)
			}
		})
	}
	if _, ok := hermesPositiveInt(nil); ok {
		t.Error("hermesPositiveInt(nil) is set, want unset")
	}
}

func TestValidateRefusesIncompleteDesired(t *testing.T) {
	for _, item := range []struct {
		name   string
		mutate func(*Desired)
		want   string
	}{
		{name: "empty selection", mutate: func(d *Desired) { d.SelectedProvider = " " }, want: "selected provider and model are required"},
		{name: "duplicate provider", mutate: func(d *Desired) { d.Providers = append(d.Providers, d.Providers[0]) }, want: "is duplicated"},
		{name: "absent model", mutate: func(d *Desired) { d.SelectedModel = "other" }, want: "selected model is absent"},
		{name: "missing endpoint", mutate: func(d *Desired) { d.Providers[0].Endpoint = "" }, want: "Hermes endpoint is required"},
		{name: "missing endpoint and credential command names the endpoint", mutate: func(d *Desired) {
			d.Providers[0].Endpoint = ""
			d.Providers[0].CredentialCommand = ""
		}, want: "Hermes endpoint is required"},
		{name: "no models", mutate: func(d *Desired) { d.Providers[0].Models = nil }, want: "requires at least one model"},
	} {
		t.Run(item.name, func(t *testing.T) {
			desired := testDesired()
			item.mutate(&desired)
			if err := desired.Validate(); err == nil || !strings.Contains(err.Error(), item.want) {
				t.Fatalf("Validate = %v, want error containing %q", err, item.want)
			}
		})
	}
}
