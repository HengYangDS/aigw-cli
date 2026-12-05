package hermes

import (
	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/domain"
)

// providerFields are the fields that `project` writes into each provider
// entry of Hermes's configuration.
var providerFields = []string{"name", "base_url", "transport", "key_cmd", "models", "discover_models"}

// ownedKeys are the configuration keys that AIGW writes for Hermes, as dotted
// names in the form in which Hermes prints one: its selection as
// `model.provider`, a field of that selection as `model.default`, and a field
// of an owned provider entry as `providers.aigw-dmxapi-openai.base_url`.
//
// The declaration is computed from the structures that write the file: the
// selected model's `modelKeys`, and the provider fields that `project` writes
// for each owned provider. A field that the projection begins to write joins
// the declaration without a second list.
func ownedKeys(selected domain.Runtime) clientverification.OwnedKeys {
	keys := clientverification.OwnedKeys{}
	for _, field := range modelKeys {
		keys = append(keys, "model."+field)
	}
	for _, field := range providerFields {
		keys = append(keys, "providers.*."+field)
	}
	if selected.ProviderID != "" {
		provider := hermesProviderID(selected.ProviderID, selected.Protocol)
		keys = append(keys, "providers."+provider)
		for _, field := range providerFields {
			keys = append(keys, "providers."+provider+"."+field)
		}
	}
	return keys
}

// declaration is what this adapter says it wrote for Hermes, which decides
// whether a diagnostic Hermes prints is AIGW's to repair.
func declaration(selected domain.Runtime) clientverification.Declaration {
	return clientverification.Declaration{Label: "Hermes", Keys: ownedKeys(selected), Model: selected.UpstreamModel}
}
