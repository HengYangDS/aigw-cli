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
// The declaration is computed from the structures that write the file:
// `modelKeys` for the selection, and `legacyProviderID` with the selected
// provider's own ID for the entries `project` writes whole. A provider that
// the projection begins to write joins the declaration without a second list.
func ownedKeys(selected domain.Runtime) clientverification.OwnedKeys {
	keys := clientverification.OwnedKeys{}
	for _, field := range modelKeys {
		keys = append(keys, "model."+field)
	}
	// The selected provider's entry is declared whole, because `project`
	// writes the entry whole, and it is named concretely, never wildcarded:
	// Hermes's file may hold provider tables that AIGW neither writes nor
	// repairs, and its check must not answer for them. The legacy entry
	// `providers.aigw` is not declared: AIGW removes it and never writes it.
	if selected.ProviderID != "" {
		keys = append(keys, "providers."+hermesProviderID(selected.ProviderID, selected.Protocol))
	}
	return keys
}

// declaration is what this adapter says it wrote for Hermes, which decides
// whether a diagnostic Hermes prints is AIGW's to repair.
func declaration(selected domain.Runtime) clientverification.Declaration {
	return clientverification.Declaration{Label: "Hermes", Keys: ownedKeys(selected), Model: selected.UpstreamModel}
}
