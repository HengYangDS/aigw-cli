package projection

import (
	"strings"
	"testing"
)

// The retired peer's locked-tool mirror must not survive in any projection:
// every tool comes from its publisher, through the locked mise configuration.
func TestToolchainsDoNotDependOnAPeerToolCopy(t *testing.T) {
	for _, projection := range canonicalProjections(t) {
		for _, forbidden := range []string{"packages/generic/mise-github/", "MISE_URL_REPLACEMENTS"} {
			if strings.Contains(projection.Content, forbidden) {
				t.Fatalf("%s depends on a peer tool copy: %s", projection.Path, forbidden)
			}
		}
	}
}

// refuseSupplyCredentials checks that a GitHub toolchain environment carries none of
// the retired GitLab tool-supply credentials.
func refuseSupplyCredentials(t *testing.T, owner string, environment map[string]string) {
	t.Helper()
	for _, forbidden := range []string{"MISE_NETRC", "MISE_NETRC_FILE", "MISE_GITLAB_TOKEN"} {
		if _, set := environment[forbidden]; set {
			t.Fatalf("%s carries %s, a GitLab tool-supply credential, into a GitHub toolchain", owner, forbidden)
		}
	}
}
