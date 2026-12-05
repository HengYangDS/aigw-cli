package codex

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// A turn that fails must not lose what it had already read: the notices it
// collected come back with the error, so the check still shows the client's
// own lines under --verbose.
func TestCodexNativeEvidenceKeepsItsNoticesWhenItFails(t *testing.T) {
	_, selected := configuredCodexVerification(t, filepath.Join(t.TempDir(), "config.toml"))
	item := fmt.Sprintf("{\"type\":\"item.completed\",\"item\":{\"id\":\"item_0\",\"type\":\"error\",\"message\":%q}}",
		"Native capability failed "+codexPrivate)
	for name, test := range map[string]struct{ events, want string }{
		"turn failed":         {strings.Join([]string{codexSession, item, `{"type":"turn.failed","error":{"message":"stream closed"}}`}, "\n"), "turn failed"},
		"evidence incomplete": {strings.Join([]string{codexSession, item}, "\n"), "evidence is incomplete"},
	} {
		t.Run(name, func(t *testing.T) {
			_, notices, err := turnEvidence([]byte(test.events), "", "challenge", declaration(selected))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
			if len(notices) != 1 || strings.Contains(notices[0].Message(), codexPrivate) {
				t.Fatalf("a failed turn dropped its notice: %v", notices)
			}
		})
	}
}
