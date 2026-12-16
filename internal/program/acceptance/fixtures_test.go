package acceptance_test

import (
	"aigw-cli/internal/platform/process"
	"aigw-cli/internal/program"
	"aigw-cli/internal/program/artifact"
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/hiddeco/sshsig"
	"golang.org/x/crypto/ssh"
)

var releaseTestSigner ssh.Signer

func TestMain(m *testing.M) {
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	releaseTestSigner, err = ssh.NewSignerFromKey(privateKey)
	if err != nil {
		panic(err)
	}
	artifact.BuildReleasePublicKey = string(ssh.MarshalAuthorizedKey(releaseTestSigner.PublicKey()))
	isolated, err := os.MkdirTemp("", "aigw-upgrade-test-")
	if err != nil {
		panic(err)
	}

	values := map[string]string{
		"AIGW_GITHUB_RELEASE_ORIGIN":     "",
		"AIGW_GITHUB_RELEASE_REPOSITORY": "",
		"AIGW_GITHUB_TOKEN":              "",
		"GITHUB_TOKEN":                   "",
		"GH_TOKEN":                       "",
		"XDG_CONFIG_HOME":                filepath.Join(isolated, "config"),
		"HOME":                           filepath.Join(isolated, "home"),
	}
	for _, directory := range []string{values["XDG_CONFIG_HOME"], values["HOME"]} {
		if err := os.MkdirAll(directory, 0o700); err != nil {
			panic(err)
		}
	}
	for name, value := range values {
		if err := os.Setenv(name, value); err != nil {
			panic(err)
		}
	}
	code := m.Run()
	if err := os.RemoveAll(isolated); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "remove isolated release-test home: %v\n", err)
		code = 1
	}
	os.Exit(code)
}

func releaseSignature(manifest string) ([]byte, error) {
	signature, err := sshsig.Sign(bytes.NewBufferString(manifest), releaseTestSigner, sshsig.HashSHA512, artifact.SignatureNamespace)
	if err != nil {
		return nil, err
	}
	return sshsig.Armor(signature), nil
}

// githubReleaseServer serves one published release of example-owner/aigw-cli:
// its latest tag, the tag's asset list, the archive bytes and the signed
// checksum manifest that the test supplies. It counts asset downloads, so a
// test can prove that a refused update downloaded nothing.
type githubReleaseServer struct {
	*httptest.Server
	downloads atomic.Int64
}

func newGitHubReleaseServer(t *testing.T, goos, goarch, tag string, archive []byte, checksum string) *githubReleaseServer {
	t.Helper()
	asset := (artifact.Target{OS: goos, Arch: goarch}).ArchiveName(strings.TrimPrefix(tag, "v"))
	server := &githubReleaseServer{}
	const repository = "/repos/example-owner/aigw-cli/releases"
	server.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == repository+"/latest" || r.URL.Path == repository+"/tags/"+url.PathEscape(tag) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"tag_name":%q,"assets":[{"name":%q,"browser_download_url":%q},{"name":"checksums.txt","browser_download_url":%q},{"name":"checksums.txt.sig","browser_download_url":%q}]}`,
				tag, asset, server.URL+"/downloads/"+asset, server.URL+"/downloads/checksums.txt", server.URL+"/downloads/checksums.txt.sig")
			return
		}
		switch r.URL.Path {
		case "/downloads/" + asset:
			server.downloads.Add(1)
			_, _ = w.Write(archive)
		case "/downloads/checksums.txt":
			_, _ = io.WriteString(w, checksum)
		case "/downloads/checksums.txt.sig":
			_, _ = w.Write(signedManifest(t, checksum))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

// githubUpdater is the updater of a portable program that reads its release
// from a githubReleaseServer and runs no release client.
func githubUpdater(binary, goos, goarch, version string, server *githubReleaseServer) program.Updater {
	return program.Updater{
		GOOS: goos, GOARCH: goarch, Executable: binary,
		Runner: &unavailableRunner{version: version},
		GitHub: program.ReleaseSource{Provider: program.ReleaseProviderGitHub, Origin: server.URL, Repository: "example-owner/aigw-cli"},
	}
}

func signedManifest(t *testing.T, manifest string) []byte {
	t.Helper()
	signature, err := releaseSignature(manifest)
	if err != nil {
		t.Fatal(err)
	}
	return signature
}

type releaseRunner struct {
	download func(directory, asset string) error
	archive  []byte
	checksum string
	tag      string
	version  string
	calls    [][]string
}

type unavailableRunner struct {
	calls   [][]string
	version string
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func (r *unavailableRunner) RunCapture(_ context.Context, plan process.Plan) ([]byte, error) {
	name, args := plan.Executable, plan.Args
	r.calls = append(r.calls, append([]string{name}, args...))
	if filepath.IsAbs(name) && slices.Equal(args, []string{"--version"}) {
		version := r.version
		if version == "" {
			version = "0.2.0"
		}
		return []byte("aigw version " + version + "\n"), nil
	}
	return nil, &exec.Error{Name: name, Err: exec.ErrNotFound}
}

func (r *releaseRunner) RunCapture(_ context.Context, plan process.Plan) ([]byte, error) {
	name, args := plan.Executable, plan.Args
	r.calls = append(r.calls, append([]string{name}, args...))
	if filepath.IsAbs(name) && slices.Equal(args, []string{"--version"}) {
		version := r.version
		if version == "" {
			version = "0.2.0"
		}
		return []byte("aigw version " + version + "\n"), nil
	}
	if len(args) >= 2 && args[0] == "release" && args[1] == "list" {
		tag := r.tag
		if tag == "" {
			tag = "v0.2.0"
		}
		if slices.Contains(args, "--jq") {
			return []byte(tag + "\n"), nil
		}
		return []byte(`[{"tag_name":"` + tag + `"}]`), nil
	}
	if len(args) < 2 || args[0] != "release" || args[1] != "download" {
		switch name {
		case "open", "sudo", "msiexec":
			return []byte("ok"), nil
		}
		return nil, fmt.Errorf("unexpected args: %v", args)
	}
	dir, asset := "", ""
	for i, arg := range args {
		if arg == "--dir" {
			dir = args[i+1]
		}
		if arg == "--asset-name" {
			asset = args[i+1]
		}
	}
	if r.download != nil {
		return nil, r.download(dir, asset)
	}
	if asset == "checksums.txt" {
		return nil, os.WriteFile(filepath.Join(dir, asset), []byte(r.checksum), 0o600)
	}
	if asset == "checksums.txt.sig" {
		signature, err := releaseSignature(r.checksum)
		if err != nil {
			return nil, err
		}
		return nil, os.WriteFile(filepath.Join(dir, asset), signature, 0o600)
	}
	return nil, os.WriteFile(filepath.Join(dir, asset), r.archive, 0o600)
}

func calledCommand(calls [][]string, prefix ...string) bool {
	return slices.ContainsFunc(calls, func(call []string) bool {
		return len(call) >= len(prefix) && slices.Equal(call[:len(prefix)], prefix)
	})
}

func tarGz(t *testing.T, name string, payloads ...[]byte) []byte {
	t.Helper()
	var out bytes.Buffer
	gz := gzip.NewWriter(&out)
	tw := tar.NewWriter(gz)
	for _, data := range payloads {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(data))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}
