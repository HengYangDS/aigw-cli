package claude

import (
	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/domain"
)

// ownedKeys are the configuration keys that AIGW writes for Claude Code, in
// the form in which Claude Code prints one: a settings key as `model`, and a
// variable of the settings' `env` as `env.NAME`.
//
// The declaration is computed from the structures that write the settings, so
// a key that `projectSettings` or the record of owned settings begins to write
// joins it without a second list: `managedEnvironmentKeys`, the two root keys
// that `projectSettings` sets, and every key of `ownedSettings`.
func ownedKeys() clientverification.OwnedKeys {
	keys := clientverification.OwnedKeys{"model", "apiKeyHelper"}
	for _, variable := range managedEnvironmentKeys {
		keys = append(keys, "env."+variable)
	}
	for _, setting := range ownedSettings {
		keys = append(keys, setting.key)
	}
	return keys
}

// declaration is what this adapter says it wrote for Claude Code, which decides
// whether a diagnostic it prints is AIGW's to repair.
func declaration(selected domain.Runtime) clientverification.Declaration {
	return clientverification.Declaration{Label: "Claude", Keys: ownedKeys(), Model: selected.UpstreamModel}
}
