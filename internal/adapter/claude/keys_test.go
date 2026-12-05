package claude

import (
	"testing"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/domain"
)

// TestOwnedKeysCoverEveryWrittenSetting fails when the projection writes a
// setting that the declaration omits. The declaration is what the client-depth
// check reads, so a key it misses would leave a wrong projection of that key
// passing with a notice. The keys come from the writers themselves: the
// settings that `projectSettings` sets and `projectOwnedSettings` applies, and
// the environment variables that `managedEnvironmentKeys` replaces.
func TestOwnedKeysCoverEveryWrittenSetting(t *testing.T) {
	runtime := domain.Runtime{
		ProviderID:    "gateway",
		Model:         domain.NewModelRef("gateway", "claude-model"),
		UpstreamModel: "claude-model",
		Endpoint:      "https://gateway.test",
		Auxiliary:     domain.AuxiliaryModel{Model: domain.NewModelRef("gateway", "claude-haiku"), ID: "claude-haiku"},
	}
	written := settingsDocument{}
	projectSettings(written, runtime, testExecutable())
	if _, err := projectOwnedSettings(written, runtime, adapter.OwnedSettings{}); err != nil {
		t.Fatal(err)
	}
	keys := ownedKeys()
	for key := range written {
		if key == "env" {
			// A container: its variables are checked one by one below.
			continue
		}
		if _, owned := keys.Owns("`" + key + "`"); !owned {
			t.Errorf("the projection writes %q and the declaration omits it", key)
		}
	}
	environment, _ := decodeEnvironment(written)
	for variable := range environment {
		if _, owned := keys.Owns("`env." + variable + "`"); !owned {
			t.Errorf("the projection writes env.%s and the declaration omits it", variable)
		}
	}
	for _, setting := range ownedSettings {
		if _, owned := keys.Owns("`" + setting.key + "`"); !owned {
			t.Errorf("the record owns %q and the declaration omits it", setting.key)
		}
	}
}
