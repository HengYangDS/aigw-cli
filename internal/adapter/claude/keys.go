package claude

import clientverification "aigw-cli/internal/adapter/verification"

// ownedKeys are the configuration keys that AIGW writes for Claude Code, in
// the form in which Claude Code prints one: a settings key as `model`, and a
// variable of the settings' `env` as `env.NAME`.
//
// The declaration is computed from the names that write the settings, so a key
// that `projectSettings` or the record of owned settings begins to write joins
// it without a second list: the constants `projectSettings` sets,
// `managedEnvironmentKeys`, and every key of `ownedSettings`.
func ownedKeys() clientverification.OwnedKeys {
	keys := clientverification.OwnedKeys{settingsKeyModel, settingsKeyAPIKeyHelper}
	for _, variable := range managedEnvironmentKeys {
		// The settings path and the variable name are the two forms in which
		// Claude Code prints one of these: `env.X` is the setting, and `X` is
		// the variable that its messages name. Both are declared, so that
		// neither form relies on a matcher guessing that a shorter name means
		// the longer key.
		keys = append(keys, settingsKeyEnvironment+"."+variable, variable)
	}
	for _, setting := range ownedSettings {
		keys = append(keys, setting.key)
	}
	return keys
}

// declaration is what this adapter says it wrote for Claude Code, which decides
// whether a diagnostic it prints is AIGW's to repair. model is the model the
// route is expected to reach: the selected one, or the auxiliary model on the
// haiku alias.
func declaration(model string) clientverification.Declaration {
	return clientverification.Declaration{Label: "Claude", Keys: ownedKeys(), Model: model}
}
