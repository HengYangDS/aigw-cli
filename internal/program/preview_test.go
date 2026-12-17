package program

import (
	"aigw-cli/internal/program/artifact"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

// previewServer serves release metadata documents by escaped path and records
// each request with any credential header that it carried.
func previewServer(t *testing.T, documents map[string]string) (*httptest.Server, func() []string) {
	t.Helper()
	var lock sync.Mutex
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.EscapedPath()
		if r.URL.RawQuery != "" {
			path += "?" + r.URL.RawQuery
		}
		lock.Lock()
		requests = append(requests, strings.TrimSpace(path+" "+r.Header.Get("Authorization")))
		lock.Unlock()
		document, ok := documents[path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, document)
	}))
	t.Cleanup(server.Close)
	return server, func() []string {
		lock.Lock()
		defer lock.Unlock()
		return slices.Clone(requests)
	}
}

// previewUpdater is an updater of a portable program in its own directory
// whose release sources are the test's, with the environment's overrides
// cleared and tokens that a preview must not send.
func previewUpdater(t *testing.T, server *httptest.Server) Updater {
	t.Helper()
	for _, name := range append([]string{"AIGW_GITHUB_RELEASE_ORIGIN", "AIGW_GITHUB_RELEASE_REPOSITORY"}, RetiredReleaseSourceVariables...) {
		t.Setenv(name, "")
	}
	for _, name := range []string{"AIGW_GITHUB_TOKEN", "GITHUB_TOKEN", "GH_TOKEN"} {
		t.Setenv(name, "preview-must-not-send")
	}
	executable := filepath.Join(t.TempDir(), "aigw")
	if err := os.WriteFile(executable, []byte("program"), 0o700); err != nil {
		t.Fatal(err)
	}
	return Updater{GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, Executable: executable, HTTPClient: server.Client(),
		GitHub: ReleaseSource{Origin: server.URL, Repository: "team/aigw"}}
}

func TestPreviewReadsPublicMetadataAlone(t *testing.T) {
	server, requests := previewServer(t, map[string]string{
		"/repos/team/aigw/releases/latest": `{"tag_name":"v0.3.0"}`,
	})
	updater := previewUpdater(t, server)
	result, err := updater.Preview(context.Background(), "0.2.0")
	if err != nil {
		t.Fatal(err)
	}
	if result.State != TransitionAvailable || result.Version != "0.3.0" {
		t.Fatalf("preview = %+v", result)
	}
	want := []string{"/repos/team/aigw/releases/latest"}
	if got := requests(); !slices.Equal(got, want) {
		t.Fatalf("requests = %q, want only the two metadata documents without a credential", got)
	}
	entries, err := os.ReadDir(filepath.Dir(updater.Executable))
	if err != nil || len(entries) != 1 {
		t.Fatalf("preview wrote beside the program: %v %v", entries, err)
	}
}

func TestPreviewFollowsTheUpdateRules(t *testing.T) {
	t.Run("prerelease only", func(t *testing.T) {
		server, _ := previewServer(t, map[string]string{
			"/repos/team/aigw/releases?per_page=100": `[{"tag_name":"v0.3.0-rc.1","prerelease":true,"published_at":"2026-10-31T00:00:00Z"}]`,
		})
		result, err := previewUpdater(t, server).Preview(context.Background(), "0.2.0")
		if err != nil || result.State != TransitionAvailable || result.Version != "0.3.0-rc.1" {
			t.Fatalf("preview = %+v, %v", result, err)
		}
	})
	t.Run("current", func(t *testing.T) {
		server, _ := previewServer(t, map[string]string{"/repos/team/aigw/releases/latest": `{"tag_name":"v0.2.0"}`})
		result, err := previewUpdater(t, server).Preview(context.Background(), "0.2.0")
		if err != nil || result.State != TransitionCurrent {
			t.Fatalf("preview = %+v, %v", result, err)
		}
	})
	t.Run("older", func(t *testing.T) {
		server, _ := previewServer(t, map[string]string{"/repos/team/aigw/releases/latest": `{"tag_name":"v0.1.0"}`})
		if _, err := previewUpdater(t, server).Preview(context.Background(), "0.2.0"); err == nil || !strings.Contains(err.Error(), "older release v0.1.0") {
			t.Fatalf("preview error = %v", err)
		}
	})
	t.Run("private sources", func(t *testing.T) {
		server, _ := previewServer(t, nil)
		if _, err := previewUpdater(t, server).Preview(context.Background(), "0.2.0"); err == nil || !strings.Contains(err.Error(), "without authentication") {
			t.Fatalf("preview error = %v", err)
		}
	})
	t.Run("malformed metadata", func(t *testing.T) {
		server, _ := previewServer(t, map[string]string{"/repos/team/aigw/releases/latest": `{`})
		if _, err := previewUpdater(t, server).Preview(context.Background(), "0.2.0"); err == nil || !strings.Contains(err.Error(), "public release metadata failed") {
			t.Fatalf("preview error = %v", err)
		}
	})
}

// TestPreviewRefusesWhatTheUpdateRefuses shows that a preview refuses where
// the update would: disagreeing sources, empty tags, no reachable source, an
// unreadable current version and a directory at the rollback copy's path.
func TestPreviewRefusesWhatTheUpdateRefuses(t *testing.T) {
	t.Run("rollback directory", func(t *testing.T) {
		server, _ := previewServer(t, map[string]string{"/repos/team/aigw/releases/latest": `{"tag_name":"v0.3.0"}`})
		updater := previewUpdater(t, server)
		if err := os.Mkdir(mustRollbackPath(t, updater.Executable), 0o700); err != nil {
			t.Fatal(err)
		}
		if _, err := updater.Preview(context.Background(), "0.2.0"); err == nil || !strings.Contains(err.Error(), "rollback copy path") {
			t.Fatalf("preview error = %v", err)
		}
		if result, err := updater.Preview(context.Background(), "0.3.0"); err != nil || result.State != TransitionCurrent {
			t.Fatalf("current preview = %+v, %v", result, err)
		}
	})
	t.Run("empty tags", func(t *testing.T) {
		server, _ := previewServer(t, map[string]string{"/repos/team/aigw/releases/latest": `{"tag_name":""}`})
		if _, err := previewUpdater(t, server).Preview(context.Background(), "0.2.0"); err == nil || !strings.Contains(err.Error(), "no AIGW release is available") {
			t.Fatalf("preview error = %v", err)
		}
	})
	t.Run("unreachable source", func(t *testing.T) {
		server, _ := previewServer(t, nil)
		updater := previewUpdater(t, server)
		server.Close()
		if _, err := updater.Preview(context.Background(), "0.2.0"); err == nil || !strings.Contains(err.Error(), "without authentication") {
			t.Fatalf("preview error = %v", err)
		}
	})
	t.Run("invalid current version", func(t *testing.T) {
		server, _ := previewServer(t, map[string]string{"/repos/team/aigw/releases/latest": `{"tag_name":"v0.3.0"}`})
		if _, err := previewUpdater(t, server).Preview(context.Background(), "not-a-version"); err == nil {
			t.Fatal("an invalid current version was compared")
		}
	})
}

func TestPreviewCandidateReadsTheArchiveNameAlone(t *testing.T) {
	server, requests := previewServer(t, nil)
	updater := previewUpdater(t, server)
	directory := t.TempDir()
	archive := filepath.Join(directory, (artifact.Target{OS: runtime.GOOS, Arch: runtime.GOARCH}).ArchiveName("0.3.0"))
	checksums := filepath.Join(directory, "checksums.txt")
	for _, path := range []string{archive, checksums} {
		if err := os.WriteFile(path, []byte("not an archive"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	result, err := updater.PreviewCandidate("0.2.0", CandidateArchive{ArchivePath: archive, ChecksumsPath: checksums})
	if err != nil || result.State != TransitionAvailable || result.Version != "0.3.0" {
		t.Fatalf("candidate preview = %+v, %v", result, err)
	}
	if got := requests(); len(got) != 0 {
		t.Fatalf("candidate preview sent requests: %q", got)
	}
	if _, err := updater.PreviewCandidate("0.2.0", CandidateArchive{ArchivePath: archive + ".missing", ChecksumsPath: checksums}); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing candidate error = %v", err)
	}
	if _, err := updater.PreviewCandidate("0.2.0", CandidateArchive{ArchivePath: archive, ChecksumsPath: directory}); err == nil || !strings.Contains(err.Error(), "is not a regular file") {
		t.Fatalf("directory checksums error = %v", err)
	}
	if _, err := updater.PreviewCandidate("0.2.0", CandidateArchive{ArchivePath: archive}); err == nil || !strings.Contains(err.Error(), "requires both") {
		t.Fatalf("missing checksums path error = %v", err)
	}
	if _, err := updater.PreviewCandidate("0.2.0", CandidateArchive{ArchivePath: checksums, ChecksumsPath: checksums}); err == nil {
		t.Fatal("an archive without a release name was previewed")
	}
}

// statusServer answers each escaped path with its status and body, and every
// other path with 404.
func statusServer(t *testing.T, answers map[string]struct {
	status int
	body   string
}) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		answer, ok := answers[r.URL.EscapedPath()]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(answer.status)
		_, _ = io.WriteString(w, answer.body)
	}))
	t.Cleanup(server.Close)
	return server
}

// Preview and Update resolve their sources alike, and each keeps its own words
// for a failed source, for no readable source and for disagreeing sources.
func TestReleaseResolutionKeepsItsWords(t *testing.T) {
	type answer = struct {
		status int
		body   string
	}
	const githubLatest = "/repos/team/aigw/releases/latest"
	t.Run("preview", func(t *testing.T) {
		for _, test := range []struct {
			name    string
			answers map[string]answer
			want    string
		}{
			{"failed source", map[string]answer{githubLatest: {http.StatusOK, "{"}},
				"github public release metadata failed: parse public release metadata: unexpected EOF"},
			{"no readable source", nil,
				"no configured release source publishes its metadata without authentication: github: github query public release metadata: 404 Not Found"},
		} {
			t.Run(test.name, func(t *testing.T) {
				if _, err := previewUpdater(t, statusServer(t, test.answers)).Preview(t.Context(), "0.2.0"); err == nil || err.Error() != test.want {
					t.Fatalf("preview error = %v, want %q", err, test.want)
				}
			})
		}
	})
	t.Run("update", func(t *testing.T) {
		for _, name := range append([]string{"AIGW_GITHUB_RELEASE_ORIGIN", "AIGW_GITHUB_RELEASE_REPOSITORY"}, RetiredReleaseSourceVariables...) {
			t.Setenv(name, "")
		}
		update := func(t *testing.T, github string) (Transition, error) {
			executable := filepath.Join(t.TempDir(), "aigw")
			if err := os.WriteFile(executable, []byte("program"), 0o700); err != nil {
				t.Fatal(err)
			}
			u := Updater{GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, Executable: executable,
				GitHub: ReleaseSource{Origin: github, Repository: "team/aigw"}}
			return u.Update(t.Context(), "0.3.0")
		}
		github := statusServer(t, map[string]answer{githubLatest: {http.StatusForbidden, ""}})
		if _, err := update(t, github.URL); err == nil || err.Error() != "github release metadata failed: github query release metadata: 403 Forbidden" {
			t.Fatalf("failed source = %v", err)
		}
		const unreachable = `no configured release source is reachable: github: query GitHub release metadata: Get "`
		if _, err := update(t, closedListenerURL(t)); err == nil || !strings.HasPrefix(err.Error(), unreachable) {
			t.Fatalf("no reachable source = %v, want it to start with %q", err, unreachable)
		}
	})
}
