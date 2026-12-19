package client

import (
	"strings"
	"testing"

	"aigw-cli/internal/adapter/codex"
	"aigw-cli/internal/clients"
	"aigw-cli/internal/store"
)

// A boolean edit flag that is false names no action.
func TestEditRefusesABooleanFlagThatIsOnlyFalse(t *testing.T) {
	runtime, _, _, _ := adapterRuntime(t, adapterConfig())
	runtime.Config = store.NewStore(t.TempDir(), clients.Admission())
	for _, arg := range []string{"--direct=false", "--native-retries=false"} {
		err := executeAdapter(t, runtime, "edit", codex.ID, arg)
		if err == nil || !strings.Contains(err.Error(), "client edit needs --program, --extensions, --target, --via, --direct") {
			t.Errorf("%s = %v", arg, err)
		}
	}
}
