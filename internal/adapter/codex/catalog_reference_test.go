package codex

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Codex resolves a relative model_catalog_json from the directory of the
// configuration that names it, so a managed relative reference to the catalog
// beside the file names the catalog AIGW wrote, while one to another file is a
// conflict.
func TestCodexCatalogReferenceResolvesRelativePathAgainstConfigFolder(t *testing.T) {
	stubCodexBundledCatalog(t, ExecutableIdentity{Version: "1.0.0", SHA256: "aaaa"}, "gpt-5.6-sol")
	path := writeCodexTestConfig(t, "model_provider = 'native'\n")
	target := HomeTarget(path)
	target.Executable = filepath.Join(filepath.Dir(path), "codex")
	runtimeConfig := catalogTestRuntime("openai.gpt-5.6-sol")
	if _, err := ReconcileConfigs(nil, []TargetRef{target}, runtimeConfig, runtimeConfig, false); err != nil {
		t.Fatal(err)
	}
	projected, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	quotedPath, err := codexTOMLString(codexCatalogPath(path))
	if err != nil {
		t.Fatal(err)
	}
	ownedLine := "model_catalog_json = " + quotedPath + " # managed by AIGW"
	relativeLine := "model_catalog_json = \"./" + filepath.Base(codexCatalogPath(path)) + "\" # managed by AIGW"
	relative := strings.Replace(string(projected), ownedLine, relativeLine, 1)
	if relative == string(projected) {
		t.Fatal("fixture did not replace the managed catalog reference")
	}
	if err := os.WriteFile(path, []byte(relative), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateConfig(path, runtimeConfig); err != nil {
		t.Fatalf("a relative catalog reference beside the configuration was rejected: %v", err)
	}
	links := filepath.Join(t.TempDir(), "links")
	if err := os.MkdirAll(links, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(links, "alias.toml")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if err := ValidateConfig(link, runtimeConfig); err != nil {
		t.Fatalf("a relative catalog reference read through a link was rejected: %v", err)
	}
	foreign := strings.Replace(string(projected), ownedLine, "model_catalog_json = \"../elsewhere/catalog.json\" # managed by AIGW", 1)
	if err := os.WriteFile(path, []byte(foreign), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateConfig(path, runtimeConfig); err == nil || !strings.Contains(err.Error(), "model catalog selection") {
		t.Fatalf("a relative catalog reference to another file was accepted: %v", err)
	}
}
