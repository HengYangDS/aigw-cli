package program

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
)

// clearReleaseSourceEnvironment isolates a test from release source variables
// inherited from the host.
func clearReleaseSourceEnvironment(t *testing.T) {
	t.Helper()
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if IsReleaseSourceVariable(name) {
			t.Setenv(name, "")
		}
	}
	for _, name := range ReleaseSourceVariables {
		t.Setenv(name, "")
	}
}

func TestReleaseSourceVariablesAreTheGitHubSource(t *testing.T) {
	want := []string{"AIGW_GITHUB_RELEASE_ORIGIN", "AIGW_GITHUB_RELEASE_REPOSITORY"}
	if !slices.Equal(ReleaseSourceVariables, want) {
		t.Fatalf("ReleaseSourceVariables = %v, want %v", ReleaseSourceVariables, want)
	}
	prefix := "AIGW_" + strings.ToUpper(string(ReleaseProviderGitHub)) + "_RELEASE_"
	for _, name := range ReleaseSourceVariables {
		if !strings.HasPrefix(name, prefix) {
			t.Fatalf("%s does not name the %s release source", name, ReleaseProviderGitHub)
		}
	}
}

func TestIsReleaseSourceVariableNamesSourcesOnly(t *testing.T) {
	cases := map[string]bool{
		"AIGW_GITHUB_RELEASE_ORIGIN":        true,
		"AIGW_GITHUB_RELEASE_REPOSITORY":    true,
		"AIGW_GITLAB_RELEASE_ORIGIN":        true,
		"AIGW_GITEA_RELEASE_REPOSITORY":     true,
		"AIGW_RELEASE_ORIGIN":               false,
		"AIGW__RELEASE_ORIGIN":              false,
		"AIGW_CHANGELOG_RELEASE_TAG":        false,
		"AIGW_TEST_RELEASE_IMAGE":           false,
		"AIGW_RELEASE_ARTIFACT_SIGNER":      false,
		"AIGW_RELEASE_ALLOWED_SIGNERS_FILE": false,
		"AIGW_GITHUB_TOKEN":                 false,
		"GITLAB_TOKEN":                      false,
	}
	for name, want := range cases {
		if got := IsReleaseSourceVariable(name); got != want {
			t.Errorf("IsReleaseSourceVariable(%q) = %t, want %t", name, got, want)
		}
	}
}

func TestUndeclaredReleaseSourceVariableNamesOnlyUndeclaredSources(t *testing.T) {
	environ := []string{
		"AIGW_GITHUB_RELEASE_ORIGIN=https://github.example",
		"AIGW_GITHUB_RELEASE_REPOSITORY=org/aigw-cli",
		"AIGW_CHANGELOG_RELEASE_TAG=v9.9.9",
		"AIGW_TEST_RELEASE_IMAGE=image",
		"AIGW_RELEASE_EPOCH=1784246400",
		"AIGW_RELEASE_SIGNING_KEY=key",
		"AIGW_GITHUB_TOKEN=token",
		"GITLAB_TOKEN=token",
		"AIGW_GITLAB_RELEASE_ORIGIN=",
	}
	if got := UndeclaredReleaseSourceVariable(environ); got != "" {
		t.Fatalf("UndeclaredReleaseSourceVariable = %q, want none", got)
	}
	for _, name := range []string{"AIGW_GITLAB_RELEASE_ORIGIN", "AIGW_GITEA_RELEASE_REPOSITORY"} {
		if got := UndeclaredReleaseSourceVariable(append(slices.Clone(environ), name+"=https://forge.example")); got != name {
			t.Errorf("UndeclaredReleaseSourceVariable with %s = %q, want %q", name, got, name)
		}
	}
}

func TestForgeSourcesNameTheOneEmbeddedSource(t *testing.T) {
	clearReleaseSourceEnvironment(t)
	t.Setenv("AIGW_GITHUB_RELEASE_ORIGIN", "https://selected.example.test")
	t.Setenv("AIGW_GITHUB_RELEASE_REPOSITORY", "owner/project")
	u := Updater{}
	sources, err := u.forgeSources()
	if err != nil {
		t.Fatal(err)
	}
	if len(sources) != 1 || sources[0].Provider != ReleaseProviderGitHub {
		t.Fatalf("sources = %#v, want exactly the GitHub source", sources)
	}
	if sources[0].Origin != "https://selected.example.test" || sources[0].Repository != "owner/project" {
		t.Fatalf("source did not take the environment: %#v", sources[0])
	}
}

func TestForgeSourcesRefuseUndeclaredReleaseSourceVariables(t *testing.T) {
	for _, name := range []string{"AIGW_GITLAB_RELEASE_ORIGIN", "AIGW_GITLAB_RELEASE_REPOSITORY", "AIGW_GITEA_RELEASE_ORIGIN"} {
		t.Run(name, func(t *testing.T) {
			clearReleaseSourceEnvironment(t)
			t.Setenv(name, "https://example.test")
			if _, err := (Updater{}).forgeSources(); err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("error = %v, want a refusal naming %s", err, name)
			}
		})
	}
}

func TestDownloadReleaseAssetsFromExactSourceRejectsUnsupportedProvider(t *testing.T) {
	u := Updater{}
	unavailableFlag, err := u.downloadReleaseAssetsFromExactSource(context.Background(), ReleaseSource{Provider: "bogus"}, "v1.0.0", t.TempDir(), "asset.tar.gz")
	if err == nil || !strings.Contains(err.Error(), "unsupported release provider") {
		t.Fatalf("error = %v", err)
	}
	if unavailableFlag {
		t.Fatal("unsupported provider incorrectly reported as unavailable")
	}
}

func TestLatestTagFromSourceRejectsUnsupportedProvider(t *testing.T) {
	u := Updater{}
	_, unavailableFlag, err := u.latestTagFromSource(context.Background(), ReleaseSource{Provider: "bogus"})
	if err == nil || !strings.Contains(err.Error(), "unsupported release provider") {
		t.Fatalf("error = %v", err)
	}
	if unavailableFlag {
		t.Fatal("unsupported provider incorrectly reported as unavailable")
	}
}

func TestLatestTagFromSourceMapsGitHubUnavailability(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	u := Updater{HTTPClient: server.Client()}
	source := ReleaseSource{Provider: ReleaseProviderGitHub, Origin: server.URL, Repository: "o/r"}
	_, unavailableFlag, err := u.latestTagFromSource(context.Background(), source)
	if err == nil || !unavailableFlag {
		t.Fatalf("err=%v unavailable=%v", err, unavailableFlag)
	}
}

func TestValidateReleaseSourceRejectsUnsupportedProvider(t *testing.T) {
	source := ReleaseSource{Provider: "bogus", Origin: "https://example.test", Repository: "o/r"}
	if err := source.Validate(); err == nil || !strings.Contains(err.Error(), "unsupported release provider") {
		t.Fatalf("error = %v", err)
	}
}

func TestValidateReleaseSourceRejectsGitHubOverPlainHTTPForRealHost(t *testing.T) {
	source := ReleaseSource{Provider: ReleaseProviderGitHub, Origin: "http://github.example.com", Repository: "o/r"}
	if err := source.Validate(); err == nil || !strings.Contains(err.Error(), "must use HTTPS") {
		t.Fatalf("error = %v", err)
	}
}

func TestValidateReleaseSourceAllowsPrivateHostOverPlainHTTP(t *testing.T) {
	for _, origin := range []string{
		"http://104dcc89a111cf15f697129ca1a34ee9.af31f85776022b0de332af8c714c0e4d.private-peer.invalid",
		"http://dc4627e102d449c13445a45255b03953.9df7090932887ddd898d5759cc31e184.private-peer.invalid",
		"http://[be46e648ee804ccd31524843faaf281e.4a3379b26349d669aa394e83272a450e.private-peer.invalid]:8080",
	} {
		source := ReleaseSource{Provider: ReleaseProviderGitHub, Origin: origin, Repository: "o/r"}
		if err := source.Validate(); err != nil {
			t.Fatalf("origin=%q error = %v", origin, err)
		}
	}
}

func TestValidateReleaseSourceAllowsGitHubOverPlainHTTPForTestHosts(t *testing.T) {
	cases := []string{"http://example.test", "http://localhost:8080", "http://127.0.0.1:8080"}
	for _, origin := range cases {
		source := ReleaseSource{Provider: ReleaseProviderGitHub, Origin: origin, Repository: "o/r"}
		if err := source.Validate(); err != nil {
			t.Fatalf("origin=%q error = %v", origin, err)
		}
	}
}

func TestValidateReleaseSourceRejectsInvalidRepositoryPath(t *testing.T) {
	cases := []string{"/o/r", "o/r/", "o/r?x=1", "o/r#frag", "o\r\n/r", "project", "o/r with space", "o/r\tname", "o/%2e%2e", "o/r%2Fother"}
	for _, repository := range cases {
		source := ReleaseSource{Provider: ReleaseProviderGitHub, Origin: "https://example.test", Repository: repository}
		if err := source.Validate(); err == nil {
			t.Fatalf("repository=%q: accepted an invalid path", repository)
		}
	}
}

func TestValidateReleaseSourceRequiresOneAuthority(t *testing.T) {
	for _, origin := range []string{
		"https://:443", "https://example.test?", "https://example.test#", "https://example.test///",
	} {
		t.Run(origin, func(t *testing.T) {
			source := ReleaseSource{Provider: ReleaseProviderGitHub, Origin: origin, Repository: "o/r"}
			if err := source.Validate(); err == nil {
				t.Fatalf("non-authority origin %q was admitted", origin)
			}
		})
	}
}

func TestValidateReleaseSourceRejectsGitHubRepositoryWithWrongPartCount(t *testing.T) {
	source := ReleaseSource{Provider: ReleaseProviderGitHub, Origin: "https://api.github.com", Repository: "only-one-part"}
	if err := source.Validate(); err == nil || !strings.Contains(err.Error(), "owner/repository path") {
		t.Fatalf("error = %v", err)
	}
	source.Repository = "a/b/c"
	if err := source.Validate(); err == nil || !strings.Contains(err.Error(), "owner/repository path") {
		t.Fatalf("error = %v", err)
	}
}

func TestValidateReleaseSourceRejectsRepositoryPartsWithDotDotOrBackslash(t *testing.T) {
	cases := []string{"o/..", "o/.", "o\\name/r", "o/"}
	for _, repository := range cases {
		source := ReleaseSource{Provider: ReleaseProviderGitHub, Origin: "https://example.test", Repository: repository}
		if err := source.Validate(); err == nil {
			t.Fatalf("repository=%q: accepted an invalid segment", repository)
		}
	}
}

func TestValidateReleaseSourceAcceptsGitHubRepositoryShape(t *testing.T) {
	for _, source := range []ReleaseSource{
		{Provider: ReleaseProviderGitHub, Origin: "https://github.example.test/", Repository: "owner_name/project.name-1"},
		{Provider: ReleaseProviderGitHub, Origin: "https://[be46e648ee804ccd31524843faaf281e.4a3379b26349d669aa394e83272a450e.private-peer.invalid]:8443/", Repository: "owner/project"},
	} {
		if err := source.Validate(); err != nil {
			t.Fatalf("valid source %#v: %v", source, err)
		}
	}
}

func TestUnwrapReturnsWrappedError(t *testing.T) {
	inner := errors.New("boom")
	wrapped := sourceUnavailableError{err: inner}
	if !errors.Is(wrapped.Unwrap(), inner) {
		t.Fatalf("Unwrap() = %v, want %v", wrapped.Unwrap(), inner)
	}
	if !errors.Is(wrapped, inner) {
		t.Fatal("errors.Is did not see through Unwrap")
	}
}

func TestUnavailableReturnsNilForNilError(t *testing.T) {
	if unavailable(nil) != nil {
		t.Fatal("unavailable(nil) returned a non-nil error")
	}
}
