package construction

import (
	"aigw-cli/tools/release/artifact"
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"
)

func TestGoReleaserStagePreservesPaths(t *testing.T) {
	for _, stage := range []string{`/tmp/native release/goreleaser`, `C:\Users\runner\AppData\Local\Temp\native release\goreleaser`} {
		t.Run(stage, func(t *testing.T) {
			config, err := renderGoReleaserConfig(releaseRoot(t), t.TempDir(), stage)
			if err != nil {
				t.Fatal(err)
			}
			if got := goReleaserStage(t, []string{"--config", config}); got != stage {
				t.Fatalf("GoReleaser stage = %q, want %q", got, stage)
			}
		})
	}
}

func TestReleaseBuildInvokesPortableToolchainWithExplicitInputs(t *testing.T) {
	root := releaseRoot(t)
	for name, content := range map[string]string{
		"go.mod": "fixture", "go.sum": "fixture", "package-lock.json": "fixture",
		"mise.lock": "fixture", "LICENSE": "fixture", "README.md": "fixture",
		"mise.toml": "[tools]\ngo = \"1.27.1\"\nosv-scanner = \"2.5.1\"\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	key := signingKey(t)
	output := filepath.Join(root, "dist")
	var calls []toolCall
	fault := ""
	runner := releaseFixtureRunner(t, root, &calls, &fault)
	request := buildRequest{
		Root: root, Output: output, Version: "1.2.3", Epoch: "1784246400",
		GitLabOrigin: "https://gitlab.example", GitLabRepository: "98ce67a65a9edc609b946009500cc5e5.ef5bf2e13374932985cc9481a50fc4de.private-peer.invalid",
		GitHubOrigin: "https://github.example", GitHubRepository: "org/aigw-cli",
		SigningKey: key,
	}
	if err := buildRelease(t.Context(), request, runner); err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(calls))
	for index, call := range calls {
		names[index] = call.Name
	}
	if !slices.Equal(names, []string{"git", "osv-scanner", "goreleaser", "syft", "git", "git", "ssh-keygen"}) {
		t.Fatalf("calls = %#v", calls)
	}
	osv := calls[slices.IndexFunc(calls, func(call toolCall) bool { return call.Name == "osv-scanner" })]
	for _, expected := range []string{"scan", "source", "--config", filepath.Join(filepath.Dir(osv.Args[len(osv.Args)-1]), "policy.toml"), "--lockfile", filepath.Join(root, "go.mod"), filepath.Join(root, "package-lock.json"), "--no-call-analysis=go", "--all-packages", "--all-vulns", "--licenses="} {
		if !slices.Contains(osv.Args, expected) {
			t.Fatalf("OSV arguments missing %q: %v", expected, osv.Args)
		}
	}
	for _, expected := range []string{"AIGW_VERSION=1.2.3", "GORELEASER_CURRENT_TAG=v1.2.3", "AIGW_RELEASE_EPOCH=1784246400", "AIGW_GITLAB_RELEASE_ORIGIN=https://gitlab.example", "AIGW_GITHUB_RELEASE_REPOSITORY=org/aigw-cli"} {
		goReleaser := calls[slices.IndexFunc(calls, func(call toolCall) bool { return call.Name == "goreleaser" })]
		if !slices.Contains(goReleaser.Env, expected) {
			t.Fatalf("GoReleaser environment missing %q: %v", expected, goReleaser.Env)
		}
	}
	if err := artifact.ValidateMatrix(t.Context(), output, "1.2.3"); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(output, "homebrew", "Casks", "aigw.rb")); err != nil || string(data) != "generated cask" {
		t.Fatalf("generated package projection was discarded: %q, %v", data, err)
	}
}

func TestReleaseSourceMustBeClean(t *testing.T) {
	t.Run("clean", func(t *testing.T) {
		var call toolCall
		if err := ensureCleanSource("repository", func(got toolCall) error {
			call = got
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		if call.Name != "git" || call.Directory != "repository" || !reflect.DeepEqual(call.Args, []string{"--no-optional-locks", "status", "--porcelain=v1", "--untracked-files=all"}) {
			t.Fatalf("clean-source call = %#v", call)
		}
	})

	t.Run("inspection preserves the source index", func(t *testing.T) {
		root := t.TempDir()
		signedNativeInputFixture(t, root, "0.3.1", signingKey(t))
		t.Setenv("GIT_OPTIONAL_LOCKS", "1")
		index := filepath.Join(root, ".git", "index")
		before, err := os.ReadFile(index)
		if err != nil {
			t.Fatal(err)
		}
		stamp := time.Unix(1, 0)
		if err := os.Chtimes(filepath.Join(root, "VERSION"), stamp, stamp); err != nil {
			t.Fatal(err)
		}
		if err := ensureCleanSource(root, executeTool(t.Context())); err != nil {
			t.Fatal(err)
		}
		after, err := os.ReadFile(index)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(before, after) {
			t.Fatal("source inspection rewrote the Git index")
		}
	})

	t.Run("dirty", func(t *testing.T) {
		err := ensureCleanSource("repository", func(call toolCall) error {
			_, writeErr := call.Stdout.Write([]byte(" M tools/release/construction/build.go\n"))
			return writeErr
		})
		if err == nil || !strings.Contains(err.Error(), "requires committed source") {
			t.Fatalf("dirty source error = %v", err)
		}
	})

	t.Run("inspection failure", func(t *testing.T) {
		want := errors.New("git status failed")
		if err := ensureCleanSource("repository", func(toolCall) error { return want }); !errors.Is(err, want) {
			t.Fatalf("inspection error = %v", err)
		}
	})
}

func goReleaserStage(t *testing.T, args []string) string {
	t.Helper()
	var config string
	for index, argument := range args {
		if argument == "--config" && index+1 < len(args) {
			config = args[index+1]
			break
		}
	}
	if config == "" {
		t.Fatalf("GoReleaser config missing from %v", args)
	}
	data, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	var configuration struct {
		Dist string `yaml:"dist"`
	}
	if err := yaml.Unmarshal(data, &configuration); err != nil {
		t.Fatal(err)
	}
	if configuration.Dist == "" {
		t.Fatalf("GoReleaser dist missing from %s", config)
	}
	return configuration.Dist
}

func releaseRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	config := filepath.Join(root, ".config", "release")
	if err := os.MkdirAll(config, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config, "goreleaser.yaml"), []byte("version: 2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	policy, err := os.ReadFile(filepath.Join("..", "..", "..", ".config", "release", "syft.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config, "syft.yaml"), policy, 0o600); err != nil {
		t.Fatal(err)
	}
	dependencyPolicy := filepath.Join(root, ".config", "checks", "dependencies", "policy.toml")
	if err := os.MkdirAll(filepath.Dir(dependencyPolicy), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dependencyPolicy, []byte("PackageOverrides = []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

func signingKey(t *testing.T) string {
	t.Helper()
	key := filepath.Join(t.TempDir(), "release-signing-key")
	if output, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", key).CombinedOutput(); err != nil {
		t.Fatalf("generate signing key: %v: %s", err, output)
	}
	return key
}

func TestReleaseBuildAcceptsLocalOrSingleForgeContext(t *testing.T) {
	for name, request := range map[string]buildRequest{
		"local":          {Root: t.TempDir(), Output: t.TempDir(), Version: "1.2.3", Epoch: "1784246400", SigningKey: "key"},
		"gitlab":         {Root: t.TempDir(), Output: t.TempDir(), Version: "1.2.3", Epoch: "1784246400", GitLabOrigin: "https://gitlab.example", GitLabRepository: "group/subgroup/aigw-cli", SigningKey: "key"},
		"github":         {Root: t.TempDir(), Output: t.TempDir(), Version: "1.2.3", Epoch: "1784246400", GitHubOrigin: "https://github.example", GitHubRepository: "org/aigw-cli", SigningKey: "key"},
		"ipv6":           {Root: t.TempDir(), Output: t.TempDir(), Version: "1.2.3", Epoch: "1784246400", GitLabOrigin: "https://[be46e648ee804ccd31524843faaf281e.4a3379b26349d669aa394e83272a450e.private-peer.invalid]:8443/", GitLabRepository: "group_name/project.name-1", SigningKey: "key"},
		"private GitLab": {Root: t.TempDir(), Output: t.TempDir(), Version: "1.2.3", Epoch: "1784246400", GitLabOrigin: "http://09fbacbd0f798a47bbf138716345bf14.d5caed477e16b5016371a655dfaf3464.private-peer.invalid", GitLabRepository: "group/project", SigningKey: "key"},
		"private GitHub": {Root: t.TempDir(), Output: t.TempDir(), Version: "1.2.3", Epoch: "1784246400", GitHubOrigin: "http://[be46e648ee804ccd31524843faaf281e.4a3379b26349d669aa394e83272a450e.private-peer.invalid]:8080", GitHubRepository: "org/project", SigningKey: "key"},
	} {
		t.Run(name, func(t *testing.T) {
			if err := validateRequest(request); err != nil {
				t.Fatal(err)
			}
			t.Setenv("AIGW_GITLAB_RELEASE_ORIGIN", request.GitLabOrigin)
			t.Setenv("AIGW_GITLAB_RELEASE_REPOSITORY", request.GitLabRepository)
			t.Setenv("AIGW_GITHUB_RELEASE_ORIGIN", request.GitHubOrigin)
			t.Setenv("AIGW_GITHUB_RELEASE_REPOSITORY", request.GitHubRepository)
			if err := ValidateSources(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestReleaseBuildRejectsInvalidOrPartialInputsBeforeLaunchingTools(t *testing.T) {
	valid := buildRequest{Root: t.TempDir(), Output: t.TempDir(), Version: "1.2.3", Epoch: "1784246400", GitLabOrigin: "https://gitlab.example", GitLabRepository: "98ce67a65a9edc609b946009500cc5e5.ef5bf2e13374932985cc9481a50fc4de.private-peer.invalid", GitHubOrigin: "https://github.example", GitHubRepository: "org/aigw-cli", SigningKey: "key"}
	for name, mutate := range map[string]func(*buildRequest){
		"version":         func(r *buildRequest) { r.Version = "../escape" },
		"epoch":           func(r *buildRequest) { r.Epoch = "not-an-epoch" },
		"partial GitLab":  func(r *buildRequest) { r.GitLabRepository = "" },
		"partial GitHub":  func(r *buildRequest) { r.GitHubOrigin = "" },
		"insecure origin": func(r *buildRequest) { r.GitHubOrigin = "http://github.example" },
	} {
		t.Run(name, func(t *testing.T) {
			request := valid
			mutate(&request)
			launched := false
			err := buildRelease(t.Context(), request, func(toolCall) error { launched = true; return nil })
			if err == nil || launched {
				t.Fatalf("error=%v launched=%t", err, launched)
			}
		})
	}
}

func TestBuildCIResolvesTagVersionAndReproducibleEpoch(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "VERSION"), []byte("1.2.3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CI_COMMIT_TAG", "v1.2.3")
	t.Setenv("AIGW_GITLAB_RELEASE_ORIGIN", "https://gitlab.example")
	t.Setenv("AIGW_GITLAB_RELEASE_REPOSITORY", "98ce67a65a9edc609b946009500cc5e5.ef5bf2e13374932985cc9481a50fc4de.private-peer.invalid")
	t.Setenv("AIGW_GITHUB_RELEASE_ORIGIN", "https://github.example")
	t.Setenv("AIGW_GITHUB_RELEASE_REPOSITORY", "org/aigw-cli")
	output := filepath.Join(t.TempDir(), "nested", "release", "dist")
	var epochs []string
	build := func(request buildRequest) error {
		if info, err := os.Stat(filepath.Dir(output)); err != nil || !info.IsDir() {
			t.Fatalf("output parent was not prepared before building: %v", err)
		}
		epochs = append(epochs, request.Epoch)
		if request.Version != "1.2.3" {
			t.Fatalf("version=%q", request.Version)
		}
		if err := os.MkdirAll(request.Output, 0o755); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(request.Output, "artifact"), []byte("same"), 0o600)
	}
	epoch := func(root, version string) (string, error) {
		if root == "" || version != "1.2.3" {
			t.Fatalf("epoch root=%q version=%q", root, version)
		}
		return "1784246400", nil
	}
	if err := buildCI(root, filepath.Join(t.TempDir(), "build"), output, build, epoch, func(left, right, version string) error {
		if version != "1.2.3" {
			t.Fatalf("compare version=%q", version)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(epochs, []string{"1784246400", "1784246400"}) {
		t.Fatalf("epochs=%v", epochs)
	}
	if data, err := os.ReadFile(filepath.Join(output, "artifact")); err != nil || string(data) != "same" {
		t.Fatalf("published artifact=%q: %v", data, err)
	}
}

func TestBuildCIRejectsMissingVersionCarrier(t *testing.T) {
	missing := t.TempDir()
	t.Setenv("CI_COMMIT_TAG", "v1.2.3")
	if err := buildCI(missing, t.TempDir(), t.TempDir(), nil, nil, nil); err == nil || !strings.Contains(err.Error(), "read VERSION") {
		t.Fatalf("missing CI VERSION error = %v", err)
	}
}

func TestBuildIdentityUsesSemanticVersionGrammar(t *testing.T) {
	for _, tc := range []struct {
		version string
		valid   bool
	}{
		{"1.2.3-rc.1+build.7", true},
		{"01.2.3", false},
		{"1.2.3-rc.01", false},
	} {
		t.Run(tc.version, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "VERSION"), []byte(tc.version+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			err := validateRequest(buildRequest{Version: tc.version, Epoch: "0"})
			if (err == nil) != tc.valid {
				t.Errorf("build identity error=%v, valid=%t", err, tc.valid)
			}
			t.Setenv("CI_COMMIT_TAG", "v"+tc.version)
			epochReached := errors.New("identity admitted")
			err = buildCI(root, "", "", nil, func(string, string) (string, error) {
				return "", epochReached
			}, nil)
			if errors.Is(err, epochReached) != tc.valid || (!tc.valid && (err == nil || !strings.Contains(err.Error(), "invalid CI release version"))) {
				t.Fatalf("CI identity error=%v, valid=%t", err, tc.valid)
			}
		})
	}
}

func TestBuildCIRejectsTagThatDisagreesWithVersionCarrier(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "VERSION"), []byte("1.2.4\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CI_COMMIT_TAG", "v1.2.3")

	err := buildCI(root, filepath.Join(t.TempDir(), "build"), filepath.Join(t.TempDir(), "dist"), nil, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "VERSION") {
		t.Fatalf("error = %v, want VERSION mismatch", err)
	}
}

func TestBuildCIRejectsMalformedTagShapes(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "VERSION"), []byte("1.2.3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tag := range []string{"1.2.3", "vnot-semver"} {
		t.Run(tag, func(t *testing.T) {
			t.Setenv("CI_COMMIT_TAG", tag)
			if err := buildCI(root, t.TempDir(), t.TempDir(), nil, nil, nil); err == nil || !strings.Contains(err.Error(), "invalid CI") {
				t.Fatalf("tag %q error = %v", tag, err)
			}
		})
	}
}

func TestBuildCIFailsClosedAcrossUntaggedAndDependencyFailures(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "VERSION"), []byte("1.2.3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	workspace := filepath.Join(root, "workspace")
	output := filepath.Join(root, "dist")

	t.Setenv("CI_COMMIT_TAG", "")
	if err := buildCI(root, workspace, output, nil, nil, nil); err == nil || !strings.Contains(err.Error(), "requires CI_COMMIT_TAG") {
		t.Fatalf("missing identity error = %v", err)
	}
	t.Setenv("CI_COMMIT_TAG", "v1.2.3")
	want := errors.New("epoch failed")
	if err := buildCI(root, workspace, output, nil, func(string, string) (string, error) { return "", want }, nil); !errors.Is(err, want) {
		t.Fatalf("epoch error = %v", err)
	}

	epoch := func(string, string) (string, error) { return "1784246400", nil }
	calls := 0
	occupied := filepath.Join(root, "occupied")
	if err := os.WriteFile(occupied, []byte("preserved"), 0o600); err != nil {
		t.Fatal(err)
	}
	failingBuild := func(buildRequest) error {
		calls++
		return want
	}
	if err := buildCI(root, workspace, filepath.Join(occupied, "dist"), failingBuild, epoch, nil); err == nil || !strings.Contains(err.Error(), "prepare release output parent") || calls != 0 {
		t.Fatalf("output admission error=%v build calls=%d", err, calls)
	}
	if data, err := os.ReadFile(occupied); err != nil || string(data) != "preserved" {
		t.Fatalf("output admission changed the existing file: %q, %v", data, err)
	}
	if err := buildCI(root, workspace, output, failingBuild, epoch, nil); !errors.Is(err, want) || calls != 1 {
		t.Fatalf("first build error=%v calls=%d", err, calls)
	}
	calls = 0
	if err := buildCI(root, workspace, output, func(request buildRequest) error {
		calls++
		if calls == 2 {
			return want
		}
		return os.MkdirAll(request.Output, 0o755)
	}, epoch, nil); !errors.Is(err, want) || calls != 2 {
		t.Fatalf("second build error=%v calls=%d", err, calls)
	}
	if err := buildCI(root, workspace, output, func(request buildRequest) error {
		return os.MkdirAll(request.Output, 0o755)
	}, epoch, func(string, string, string) error { return want }); !errors.Is(err, want) {
		t.Fatalf("comparison error = %v", err)
	}
}

func TestResolveReleaseEpochUsesChangelogAuthorityInEveryEnvironment(t *testing.T) {
	root := t.TempDir()
	changelog := filepath.Join(root, "CHANGELOG.md")
	if err := os.WriteFile(changelog, []byte("# Changelog\n\nThis project follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/).\n\n## Unreleased\n\n## 1.2.3 - 2026-08-09\n\n### Fixed\n\n- Fix.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if epoch, err := resolveReleaseEpoch(t.Context(), root, "1.2.3"); err != nil || epoch != "1786233600" {
		t.Fatalf("local release epoch=%q error=%v", epoch, err)
	}

	t.Setenv("CI_COMMIT_TAG", "v1.2.3")
	if epoch, err := resolveReleaseEpoch(t.Context(), root, "1.2.3"); err != nil || epoch != "1786233600" {
		t.Fatalf("tagged release epoch=%q error=%v", epoch, err)
	}
	if _, err := resolveReleaseEpoch(t.Context(), root, "9.9.9"); err == nil || !strings.Contains(err.Error(), "heading not found") {
		t.Fatalf("missing heading error = %v", err)
	}
	if _, err := resolveReleaseEpoch(t.Context(), t.TempDir(), "1.2.3"); err == nil || !strings.Contains(err.Error(), "open CHANGELOG") {
		t.Fatalf("missing changelog error=%v", err)
	}
}

func TestCandidateBuildEpochUsesSourceCommitWithoutInventingARelease(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "CHANGELOG.md"), []byte("# Changelog\n\nThis project follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/).\n\n## Unreleased\n\n## 1.2.3 - 2026-08-09\n\n### Fixed\n\n- Fix.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"init", "--quiet", root},
		{"-C", root, "-c", "core.hooksPath=/dev/null", "-c", "commit.gpgsign=false", "-c", "user.name=Build Test", "-c", "user.email=build@example.test", "commit", "--allow-empty", "--quiet", "-m", "test source"},
	} {
		command := exec.Command("git", args...)
		command.Env = append(os.Environ(), "GIT_AUTHOR_DATE=2026-09-07T00:00:00Z", "GIT_COMMITTER_DATE=2026-09-07T00:00:00Z")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("prepare source commit: %v: %s", err, output)
		}
	}
	t.Setenv("CI_COMMIT_TAG", "")
	t.Setenv("GITHUB_REF_TYPE", "")
	if epoch, err := resolveReleaseEpoch(t.Context(), root, "1.2.4"); err != nil || epoch != "1788739200" {
		t.Fatalf("candidate source epoch=%q error=%v", epoch, err)
	}
	t.Setenv("CI_COMMIT_TAG", "v1.2.4")
	if _, err := resolveReleaseEpoch(t.Context(), root, "1.2.4"); err == nil {
		t.Fatal("tagged release accepted without its release chronicle")
	}
}

func TestReleaseBuildPropagatesToolFailureAndNeverPublishesPartialMatrix(t *testing.T) {
	root := releaseRoot(t)
	output := filepath.Join(root, "dist")
	if err := os.MkdirAll(output, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(output, "accepted"), []byte("previous release"), 0o600); err != nil {
		t.Fatal(err)
	}
	want := errors.New("tool failed")
	err := buildRelease(t.Context(), buildRequest{Root: root, Output: output, Version: "1.2.3", Epoch: "1784246400", GitLabOrigin: "https://gitlab.example", GitLabRepository: "98ce67a65a9edc609b946009500cc5e5.ef5bf2e13374932985cc9481a50fc4de.private-peer.invalid", GitHubOrigin: "https://github.example", GitHubRepository: "org/aigw-cli", SigningKey: "key"}, func(call toolCall) error {
		if call.Name == "goreleaser" {
			return populatePortableStage(t, call, "1.2.3", "portable_darwin_arm64_v8.0/aigw")
		}
		return want
	})
	if !errors.Is(err, want) {
		t.Fatalf("error = %v", err)
	}
	entries, readErr := os.ReadDir(output)
	if readErr != nil || len(entries) != 1 || entries[0].Name() != "accepted" {
		t.Fatalf("previous output was not preserved atomically: entries=%v error=%v", entries, readErr)
	}
}

func TestReleaseBuildPropagatesChecksumAndMatrixFailures(t *testing.T) {
	root := releaseRoot(t)
	for _, name := range []string{"go.mod", "go.sum", "package-lock.json", "mise.lock"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("fixture"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "mise.toml"), []byte("[tools]\ngo = \"1.27.1\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var calls []toolCall
	fault := ""
	runner := releaseFixtureRunner(t, root, &calls, &fault)
	output := filepath.Join(root, "dist")
	request := buildRequest{Root: root, Output: output, Version: "1.2.3", Epoch: "1784246400", SigningKey: signingKey(t)}
	if err := buildRelease(t.Context(), request, runner); err != nil {
		t.Fatal(err)
	}
	accepted, err := os.ReadFile(filepath.Join(output, "checksums.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, failure := range []string{"missing artifact", "unexpected artifact"} {
		t.Run(failure, func(t *testing.T) {
			fault, calls = failure, nil
			err := buildRelease(t.Context(), request, runner)
			if err == nil || (failure == "missing artifact" && !errors.Is(err, os.ErrNotExist)) || (failure == "unexpected artifact" && !strings.Contains(err.Error(), "unexpected")) {
				t.Fatalf("invalid artifact matrix was not rejected: %v", err)
			}
			if current, err := os.ReadFile(filepath.Join(output, "checksums.txt")); err != nil || string(current) != string(accepted) {
				t.Fatalf("invalid artifact matrix changed accepted output: %q, %v", current, err)
			}
			if err := artifact.ValidateMatrix(t.Context(), output, request.Version); err != nil {
				t.Fatal(err)
			}
			workspaces, err := filepath.Glob(filepath.Join(root, ".aigw-release-*"))
			if err != nil || len(workspaces) != 0 {
				t.Fatalf("invalid artifact matrix left workspace residue: %v, %v", workspaces, err)
			}
		})
	}
}
