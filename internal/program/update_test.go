package program

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"golang.org/x/crypto/ssh"
)

func TestReleaseHTTPClientStripsCredentialsAcrossOriginChain(t *testing.T) {
	forwarded := make(chan http.Header, 2)
	var originURL string
	target := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		forwarded <- r.Header.Clone()
		http.Redirect(w, r, originURL+"/asset", http.StatusFound)
	}))
	defer target.Close()
	origin := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/asset" {
			forwarded <- r.Header.Clone()
			return
		}
		http.Redirect(w, r, target.URL+"/asset", http.StatusFound)
	}))
	defer origin.Close()
	originURL = origin.URL
	roots := x509.NewCertPool()
	roots.AddCert(origin.Certificate())
	roots.AddCert(target.Certificate())
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}}
	t.Cleanup(transport.CloseIdleConnections)
	u := Updater{HTTPClient: &http.Client{Transport: transport}}
	client := u.releaseHTTPClient()
	request, err := http.NewRequest(http.MethodGet, origin.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer secret")
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	for range 2 {
		headers := <-forwarded
		for _, name := range []string{"Authorization", "PRIVATE-TOKEN"} {
			if got := headers.Get(name); got != "" {
				t.Fatalf("%s forwarded across origins: %q", name, got)
			}
		}
	}
}

func TestReleaseHTTPClientPreservesNativeRedirectBound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		step, _ := strconv.Atoi(r.URL.Query().Get("step"))
		if step < 12 {
			http.Redirect(w, r, fmt.Sprintf("/?step=%d", step+1), http.StatusFound)
		}
	}))
	defer server.Close()
	base := server.Client()
	for _, client := range []*http.Client{base, (Updater{HTTPClient: base}).releaseHTTPClient()} {
		response, err := client.Get(server.URL)
		if response != nil {
			_ = response.Body.Close()
		}
		if err == nil || !strings.Contains(err.Error(), "stopped after 10 redirects") {
			t.Errorf("native redirect bound: %v", err)
		}
	}
}

func TestReleaseHTTPClientUsesSchemeInOrigin(t *testing.T) {
	for _, target := range []string{"http://release.example.test", "https://release.example.test"} {
		t.Run(target, func(t *testing.T) {
			previous, err := http.NewRequest(http.MethodGet, "http://release.example.test", nil)
			if err != nil {
				t.Fatal(err)
			}
			request, err := http.NewRequest(http.MethodGet, target, nil)
			if err != nil {
				t.Fatal(err)
			}
			request.Header.Set("Authorization", "Bearer secret")
			want := request.Header.Clone()
			if request.URL.Scheme != previous.URL.Scheme {
				want = make(http.Header)
			}
			client := (Updater{}).releaseHTTPClient()
			if err := client.CheckRedirect(request, []*http.Request{previous}); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"Authorization"} {
				if request.Header.Get(name) != want.Get(name) {
					t.Errorf("%s = %q, want %q", name, request.Header.Get(name), want.Get(name))
				}
			}
		})
	}
}

func TestReleaseHTTPClientRejectsHTTPSDowngradeRedirect(t *testing.T) {
	plainCalled := make(chan struct{}, 1)
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		plainCalled <- struct{}{}
	}))
	defer plain.Close()
	origin := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.URL+"/asset", http.StatusFound)
	}))
	defer origin.Close()
	u := Updater{HTTPClient: origin.Client()}
	client := u.releaseHTTPClient()
	response, err := client.Get(origin.URL)
	if response != nil {
		_ = response.Body.Close()
	}
	if err == nil || !strings.Contains(err.Error(), "HTTPS to HTTP") {
		t.Fatalf("error = %v", err)
	}
	select {
	case <-plainCalled:
		t.Fatal("client followed an HTTPS-to-HTTP downgrade redirect")
	default:
	}
}

func TestReleaseHTTPClientRejectsDowngradeAfterHTTPOrigin(t *testing.T) {
	client := (Updater{}).releaseHTTPClient()
	request := &http.Request{URL: &url.URL{Scheme: "http", Host: "release.example.test"}}
	previous := []*http.Request{
		{URL: &url.URL{Scheme: "http", Host: "release.example.test"}},
		{URL: &url.URL{Scheme: "https", Host: "release.example.test"}},
	}
	if err := client.CheckRedirect(request, previous); err == nil || !strings.Contains(err.Error(), "HTTPS to HTTP") {
		t.Fatalf("downgrade after HTTPS hop: %v", err)
	}
}

func TestReleaseHTTPClientChainsExistingCheckRedirect(t *testing.T) {
	called := false
	base := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		called = true
		return nil
	}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/start" {
			http.Redirect(w, r, "/end", http.StatusFound)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()
	u := Updater{HTTPClient: base}
	client := u.releaseHTTPClient()
	response, err := client.Get(server.URL + "/start")
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if !called {
		t.Fatal("existing CheckRedirect was not invoked")
	}
}

func TestReleaseHTTPClientDefaultsClientWhenUnset(t *testing.T) {
	u := Updater{}
	client := u.releaseHTTPClient()
	if client.Timeout != releaseRequestTimeout {
		t.Fatalf("timeout = %v, want %v", client.Timeout, releaseRequestTimeout)
	}
}

func TestUpdateWithNilRunnerRequiresConfiguredSource(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, name := range []string{
		"AIGW_GITHUB_RELEASE_ORIGIN", "AIGW_GITHUB_RELEASE_REPOSITORY",
	} {
		t.Setenv(name, "")
	}
	u := Updater{GOOS: "darwin", GOARCH: "arm64"}
	if _, err := u.Update(context.Background(), "0.1.0"); err == nil || !strings.Contains(err.Error(), "release source is not configured") {
		t.Fatalf("unconfigured source error = %v", err)
	}
}

func TestUpdateRejectsUnwritableWorkspace(t *testing.T) {
	// os.MkdirTemp("", ...) resolves the base directory through
	// os.TempDir(), which honors $TMPDIR; pointing it at a missing directory
	// makes the workspace creation fail deterministically.
	missing := filepath.Join(t.TempDir(), "does-not-exist")
	t.Setenv("TMPDIR", missing)
	u := Updater{Runner: &recordingRunner{}, Executable: filepath.Join(t.TempDir(), "aigw")}
	releases := []resolvedRelease{{Source: ReleaseSource{Provider: ReleaseProviderGitHub}, Tag: "v1.0.0"}}
	if _, err := u.updateFromResolvedPeers(t.Context(), releases, "0.1.0"); err == nil || !strings.Contains(err.Error(), "create update workspace") {
		t.Fatalf("error = %v", err)
	}
}

func TestUpdateOwnsDownloadWorkspace(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			temporary, installation := t.TempDir(), t.TempDir()
			for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
				t.Setenv(name, temporary)
			}
			executable := filepath.Join(installation, "aigw")
			for path, content := range map[string]string{
				executable: "current", mustRollbackPath(t, executable): "previous",
				filepath.Join(temporary, "foreign"): "preserved",
			} {
				if err := os.WriteFile(path, []byte(content), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			archive := tarGzForTest(t, "aigw_1.0.0_darwin_arm64/aigw", []byte("candidate"))
			manifest := fmt.Sprintf("%x  aigw_1.0.0_darwin_arm64.tar.gz\n", sha256.Sum256(archive))
			signature := signReleaseForTest(t, manifest)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
				w.WriteHeader(status)
				if strings.Contains(request.URL.Path, "/releases/tags/") {
					_, _ = fmt.Fprintf(w, `{"tag_name":"v1.0.0","assets":[{"name":"aigw_1.0.0_darwin_arm64.tar.gz","browser_download_url":"http://%[1]s/archive"},{"name":"checksums.txt","browser_download_url":"http://%[1]s/checksums.txt"},{"name":"checksums.txt.sig","browser_download_url":"http://%[1]s/checksums.txt.sig"}]}`, request.Host)
					return
				}
				if strings.HasSuffix(request.URL.Path, "/checksums.txt") {
					_, _ = w.Write([]byte(manifest))
					return
				}
				if strings.HasSuffix(request.URL.Path, "/checksums.txt.sig") {
					_, _ = w.Write(signature)
					return
				}
				_, _ = w.Write(archive)
			}))
			defer server.Close()
			u := Updater{
				GOOS: "darwin", GOARCH: "arm64", Executable: executable,
				Runner: &recordingRunner{output: []byte("aigw version 1.0.0\n")}, HTTPClient: server.Client(),
			}
			releases := []resolvedRelease{{Source: ReleaseSource{Provider: ReleaseProviderGitHub, Origin: server.URL, Repository: "team/product"}, Tag: "v1.0.0"}}
			_, err := u.updateFromResolvedPeers(t.Context(), releases, "0.1.0")
			if (err == nil) != (status == http.StatusOK) {
				t.Fatalf("update outcome for HTTP %d: %v", status, err)
			}
			current, previous := "current", "previous"
			if status == http.StatusOK {
				current, previous = "candidate", "current"
			}
			for path, want := range map[string]string{
				executable: current, mustRollbackPath(t, executable): previous,
				filepath.Join(temporary, "foreign"): "preserved",
			} {
				got, err := os.ReadFile(path)
				if err != nil || string(got) != want {
					t.Fatalf("owned cleanup changed %s: %q, %v; want %q", path, got, err, want)
				}
			}
			entries, err := os.ReadDir(temporary)
			if err != nil || len(entries) != 1 || entries[0].Name() != "foreign" {
				t.Fatalf("update workspace cleanup left %v: %v", entries, err)
			}
		})
	}
}

// TestUpdateRefusesARollbackDirectoryBeforeDownloading shows that a release
// update and a candidate update both refuse a directory at the rollback
// copy's path before they download or read anything.
func TestUpdateRefusesARollbackDirectoryBeforeDownloading(t *testing.T) {
	executable := filepath.Join(t.TempDir(), "aigw")
	if err := os.WriteFile(executable, []byte("current"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(mustRollbackPath(t, executable), 0o700); err != nil {
		t.Fatal(err)
	}
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.NotFound(w, r)
	}))
	defer server.Close()
	u := Updater{GOOS: "darwin", GOARCH: "arm64", Executable: executable, HTTPClient: server.Client()}
	releases := []resolvedRelease{{Source: ReleaseSource{Provider: ReleaseProviderGitHub, Origin: server.URL, Repository: "team/product"}, Tag: "v1.0.0"}}
	if _, err := u.updateFromResolvedPeers(t.Context(), releases, "0.1.0"); err == nil || !strings.Contains(err.Error(), "rollback copy path") {
		t.Fatalf("update error = %v", err)
	}
	if got := requests.Load(); got != 0 {
		t.Fatalf("update sent %d requests before refusing", got)
	}
	directory := t.TempDir()
	candidate := CandidateArchive{ArchivePath: filepath.Join(directory, "aigw_1.0.0_darwin_arm64.tar.gz"), ChecksumsPath: filepath.Join(directory, "checksums.txt")}
	if _, err := u.UpdateCandidate(t.Context(), "0.1.0", candidate); err == nil || !strings.Contains(err.Error(), "rollback copy path") {
		t.Fatalf("candidate update error = %v", err)
	}
}

func TestDownloadPeerAssetsPropagatesNonUnavailableFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()
	u := Updater{HTTPClient: server.Client()}
	releases := []resolvedRelease{{Source: ReleaseSource{Provider: ReleaseProviderGitHub, Origin: server.URL, Repository: "team/product"}, Tag: "v1.0.0"}}
	if _, err := u.downloadPeerAssets(context.Background(), releases, "asset.tar.gz", t.TempDir()); err == nil || !strings.Contains(err.Error(), "release assets failed") {
		t.Fatalf("error = %v", err)
	}
}

// A 403 whose headers confirm a rate limit is source unavailability; the
// same status without them is reported as itself.
func TestDownloadPeerAssetsTreatsOnlyConfirmedRateLimitsAsUnavailable(t *testing.T) {
	for name, headers := range map[string]map[string]string{
		"remaining zero": {"X-Ratelimit-Remaining": "0"},
		"retry after":    {"Retry-After": "60"},
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				for key, value := range headers {
					w.Header().Set(key, value)
				}
				w.WriteHeader(http.StatusForbidden)
			}))
			defer server.Close()
			u := Updater{HTTPClient: server.Client()}
			releases := []resolvedRelease{{Source: ReleaseSource{Provider: ReleaseProviderGitHub, Origin: server.URL, Repository: "team/product"}, Tag: "v1.0.0"}}
			_, err := u.downloadPeerAssets(context.Background(), releases, "asset.tar.gz", t.TempDir())
			if err == nil || !strings.Contains(err.Error(), "all reachable release sources failed") {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func TestDownloadPeerAssetsFailsWhenAllSourcesAreUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	u := Updater{HTTPClient: server.Client()}
	releases := []resolvedRelease{{Source: ReleaseSource{Provider: ReleaseProviderGitHub, Origin: server.URL, Repository: "team/product"}, Tag: "v1.0.0"}}
	_, err := u.downloadPeerAssets(context.Background(), releases, "asset.tar.gz", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "all reachable release sources failed") {
		t.Fatalf("error = %v", err)
	}
}

func TestUnavailableSourcePreservesItsCause(t *testing.T) {
	transportFailure := errors.New("GitHub transport failure")
	u := Updater{
		Runner: &recordingRunner{err: exec.ErrNotFound},
		HTTPClient: &http.Client{Transport: githubRoundTripFunc(func(request *http.Request) (*http.Response, error) {
			return nil, transportFailure
		})},
	}
	sources := []ReleaseSource{{Provider: ReleaseProviderGitHub, Origin: "https://github.test", Repository: "team/product"}}
	t.Run("metadata", func(t *testing.T) {
		_, err := resolveLatestRelease(t.Context(), sources, u.latestTagFromSource, "release metadata failed", "no configured release source is reachable")
		if !errors.Is(err, transportFailure) {
			t.Fatalf("metadata error lost its cause: %v", err)
		}
	})
	t.Run("assets", func(t *testing.T) {
		releases := []resolvedRelease{{Source: sources[0], Tag: "v1.0.0"}}
		_, err := u.downloadPeerAssets(t.Context(), releases, "asset.tar.gz", t.TempDir())
		if !errors.Is(err, transportFailure) {
			t.Fatalf("asset error lost its cause: %v", err)
		}
	})
}

// TestUndeclaredReleaseSourceVariablesAreRefused shows that a run with a
// release source variable outside the allowlist fails by that name instead of
// updating from GitHub alone.
func TestUndeclaredReleaseSourceVariablesAreRefused(t *testing.T) {
	for _, name := range []string{"AIGW_GITLAB_RELEASE_ORIGIN", "AIGW_GITLAB_RELEASE_REPOSITORY", "AIGW_GITEA_RELEASE_REPOSITORY"} {
		t.Run(name, func(t *testing.T) {
			clearReleaseSourceEnvironment(t)
			t.Setenv(name, "https://gitlab.example.test")
			executable := filepath.Join(t.TempDir(), "aigw")
			if err := os.WriteFile(executable, []byte("program"), 0o700); err != nil {
				t.Fatal(err)
			}
			u := Updater{GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, Executable: executable}
			if _, err := u.Update(t.Context(), "0.1.0"); err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("update error = %v, want refusal naming %s", err, name)
			}
			if _, err := u.Preview(t.Context(), "0.1.0"); err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("preview error = %v, want refusal naming %s", err, name)
			}
		})
	}
}

func TestUpdateRejectsUnauthenticatedReleaseBeforeExecution(t *testing.T) {
	archive := tarGzForTest(t, "aigw_1.0.0_darwin_arm64/aigw", []byte("unauthenticated candidate"))
	checksums := fmt.Sprintf("%x  aigw_1.0.0_darwin_arm64.tar.gz\n", sha256.Sum256(archive))
	otherSigner, err := ssh.NewSignerFromKey(ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize)))
	if err != nil {
		t.Fatal(err)
	}
	public := string(ssh.MarshalAuthorizedKey(releaseTestSigner.PublicKey()))
	for name, test := range map[string]struct {
		signature []byte
		publicKey string
		wantError string
	}{
		"absent signature":    {nil, public, "checksums.txt.sig"},
		"malformed signature": {[]byte("invalid signature"), public, "decode release signature"},
		"wrong signer":        {signReleaseForTest(t, checksums), string(ssh.MarshalAuthorizedKey(otherSigner.PublicKey())), "authenticate release manifest"},
		"changed manifest":    {signReleaseForTest(t, "different checksum manifest\n"), public, "authenticate release manifest"},
	} {
		t.Run(name, func(t *testing.T) {
			installation, temporary := t.TempDir(), t.TempDir()
			for _, variable := range []string{"TMPDIR", "TMP", "TEMP"} {
				t.Setenv(variable, temporary)
			}
			executable := filepath.Join(installation, "aigw")
			for path, contents := range map[string]string{executable: "current", mustRollbackPath(t, executable): "previous"} {
				if err := os.WriteFile(path, []byte(contents), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
				switch request.URL.Path {
				case "/archive":
					_, _ = w.Write(archive)
				case "/checksums.txt":
					_, _ = w.Write([]byte(checksums))
				case "/checksums.txt.sig":
					_, _ = w.Write(test.signature)
				default:
					signatureAsset := ""
					if test.signature != nil {
						signatureAsset = fmt.Sprintf(`,{"name":"checksums.txt.sig","browser_download_url":"http://%s/checksums.txt.sig"}`, request.Host)
					}
					_, _ = fmt.Fprintf(w, `{"tag_name":"v1.0.0","assets":[{"name":"aigw_1.0.0_darwin_arm64.tar.gz","browser_download_url":"http://%[1]s/archive"},{"name":"checksums.txt","browser_download_url":"http://%[1]s/checksums.txt"}%[2]s]}`, request.Host, signatureAsset)
				}
			}))
			defer server.Close()
			runner := &recordingRunner{output: []byte("aigw version 1.0.0\n")}
			u := Updater{GOOS: "darwin", GOARCH: "arm64", Executable: executable, Runner: runner, HTTPClient: server.Client(), ReleasePublicKey: test.publicKey}
			releases := []resolvedRelease{{Source: ReleaseSource{Provider: ReleaseProviderGitHub, Origin: server.URL, Repository: "team/product"}, Tag: "v1.0.0"}}
			if result, err := u.updateFromResolvedPeers(t.Context(), releases, "0.1.0"); result != (Transition{}) || err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Errorf("unauthenticated release result = %+v, %v; want %q refusal", result, err, test.wantError)
			}
			if len(runner.plans) != 0 {
				t.Errorf("unauthenticated release reached executable validation: %v", runner.plans)
			}
			for path, want := range map[string]string{executable: "current", mustRollbackPath(t, executable): "previous"} {
				got, err := os.ReadFile(path)
				if err != nil || string(got) != want {
					t.Errorf("unauthenticated release changed %s: %q, %v; want %q", path, got, err, want)
				}
			}
			if entries, err := os.ReadDir(temporary); err != nil || len(entries) != 0 {
				t.Errorf("rejected release left update resources: %v, %v", entries, err)
			}
		})
	}
}

// TestDownloadAssetRefusesBytesPastTheLimit rejects a body that continues
// past the limit instead of truncating it into a valid-looking asset.
func TestDownloadAssetRefusesBytesPastTheLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("12345"))
	}))
	defer server.Close()
	original := maxDownloadedAssetBytes
	maxDownloadedAssetBytes = 4
	t.Cleanup(func() { maxDownloadedAssetBytes = original })
	u := Updater{HTTPClient: server.Client()}
	destination := filepath.Join(t.TempDir(), "asset.tar.gz")
	request := releaseRequest{provider: ReleaseProviderGitHub, address: server.URL + "/asset.tar.gz", status: "download release asset"}
	if err := u.downloadAsset(context.Background(), request, destination, "asset.tar.gz"); err == nil || err.Error() != "downloaded asset.tar.gz is larger than 1 GiB" {
		t.Fatalf("oversize download = %v", err)
	}
	if _, err := os.Stat(destination); err != nil {
		t.Fatalf("oversize download left no file: %v", err)
	}
}

// TestDownloadPeerAssetsReportsALocalDestinationFailureAsItsOwn refuses a
// destination that cannot be written without naming the release sources as
// unavailable.
func TestDownloadPeerAssetsReportsALocalDestinationFailureAsItsOwn(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/releases/tags/v1.0.0"):
			_, _ = w.Write([]byte(`{"tag_name":"v1.0.0","assets":[{"name":"bad\u0000name","url":"` + "http://" + r.Host + `/asset"}]}`))
		default:
			_, _ = w.Write([]byte("asset"))
		}
	}))
	defer server.Close()
	u := Updater{HTTPClient: server.Client()}
	releases := []resolvedRelease{{Source: ReleaseSource{Provider: ReleaseProviderGitHub, Origin: server.URL, Repository: "team/product"}, Tag: "v1.0.0"}}
	_, err := u.downloadPeerAssets(context.Background(), releases, "bad\x00name", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "create downloaded") || strings.Contains(err.Error(), "release sources failed") || strings.Contains(err.Error(), "release assets failed") {
		t.Fatalf("local destination error = %v", err)
	}
}
