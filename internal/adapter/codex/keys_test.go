package codex

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

// TestOwnedKeysCoverEveryWrittenKey fails when the projection writes a key that
// the declaration omits. The declaration is what the client-depth check reads,
// so a key it misses would leave a wrong projection of that key passing with a
// notice. The keys come from a real reconcile of a fresh configuration: the
// root selections, the scheduler tables and the provider block.
func TestOwnedKeysCoverEveryWrittenKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("model_provider = \"native\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runtime := atomicTestRuntime()
	if _, err := ReconcileConfigs(nil, []TargetRef{HomeTarget(path)}, runtime, runtime, true); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var written map[string]any
	if err := toml.Unmarshal(data, &written); err != nil {
		t.Fatal(err)
	}
	keys := ownedKeys()
	for _, key := range writtenTomlPaths(written, "") {
		if _, owned := keys.Owns("`" + key + "`"); !owned {
			t.Errorf("the projection writes %q and the declaration omits it", key)
		}
	}
}

// tomlPaths returns the dotted paths of document's leaf values, a table's
// fields under its own name, and an array's entries under its index.
func writtenTomlPaths(document map[string]any, prefix string) []string {
	var paths []string
	for name, value := range document {
		path := name
		if prefix != "" {
			path = prefix + "." + name
		}
		switch typed := value.(type) {
		case map[string]any:
			paths = append(paths, writtenTomlPaths(typed, path)...)
		default:
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	return paths
}
