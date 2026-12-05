package hermes

import (
	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/domain"
)

// ownedKeys are the configuration keys that AIGW writes for Hermes, as dotted
// names in the form in which Hermes prints one: its selection as
// `model.provider`, a field of that selection as `model.default`, and an owned
// provider entry as `providers.aigw-dmxapi-openai`. A provider entry is one
// value that `project` writes whole, so the entry names every field beneath
// it; the selection's own map may hold fields AIGW does not write, so it is
// named field by field.
//
// provided are the provider entries that the plan writes, which is every
// connected provider's — not only the selected one's. Each is named
// concretely, never wildcarded: Hermes's file may hold provider tables that
// AIGW neither writes nor repairs, and its check must not answer for them.
func ownedKeys(selected domain.Runtime, provided []string) clientverification.OwnedKeys {
	keys := clientverification.OwnedKeys{}
	for _, field := range modelKeys {
		keys = append(keys, "model."+field)
	}
	for _, provider := range provided {
		keys = append(keys, "providers."+provider)
	}
	return keys
}

// declaration is what this adapter says it wrote for Hermes, which decides
// whether a diagnostic Hermes prints is AIGW's to repair.
func declaration(selected domain.Runtime, provided []string) clientverification.Declaration {
	return clientverification.Declaration{Label: "Hermes", Keys: ownedKeys(selected, provided), Model: selected.UpstreamModel}
}
