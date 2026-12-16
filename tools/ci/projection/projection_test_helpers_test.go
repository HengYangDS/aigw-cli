package projection

import (
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

// declaredValue decodes one expression of the CI declaration into value, so a
// test compares a projection with the declaration instead of repeating it.
func declaredValue(t *testing.T, expression string, value any) {
	t.Helper()
	output, err := projectionCommand(filepath.Clean(filepath.Join("..", "..", "..")), expression).Output()
	if err != nil {
		t.Fatalf("export %s: %v", expression, err)
	}
	if err := yaml.Unmarshal(output, value); err != nil {
		t.Fatalf("decode %s: %v", expression, err)
	}
}

// nativeCommandFlags returns the flags of a native acceptance command line for
// the platform; ok is false for any other line.
func nativeCommandFlags(line, platform string) (flags []string, ok bool) {
	base := "mise exec --locked -- go run ./tools/ci native --platform " + platform
	if line != base && !strings.HasPrefix(line, base+" ") {
		return nil, false
	}
	return strings.Fields(strings.TrimPrefix(line, base)), true
}
