package projection

import (
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestPublishedArtifactVerificationUsesExactTagAndPublicTrust(t *testing.T) {
	projections := canonicalProjections(t)
	var workflow struct {
		On map[string]struct {
			Inputs map[string]struct{ Required bool }
		} `yaml:"on"`
		Permissions map[string]string `yaml:"permissions"`
		Jobs        map[string]struct {
			Permissions map[string]string `yaml:"permissions"`
			Env         map[string]string `yaml:"env"`
			Steps       []struct {
				Name string            `yaml:"name"`
				Run  string            `yaml:"run"`
				Env  map[string]string `yaml:"env"`
				With map[string]string `yaml:"with"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[2].Content), &workflow); err != nil {
		t.Fatal(err)
	}
	job, present := workflow.Jobs["release-assets"]
	if !present || len(workflow.Jobs) != 1 || workflow.Permissions["contents"] != "read" || workflow.Permissions["actions"] != "read" || len(job.Permissions) != 0 {
		t.Fatal("published artifact verification must have read-only authority")
	}
	if len(workflow.On) != 1 || !workflow.On["workflow_dispatch"].Inputs["tag"].Required {
		t.Fatal("artifact verification requires explicit dispatch after complete publication")
	}

	const tag = "${{ inputs.tag }}"
	if job.Env["CI_COMMIT_TAG"] != tag || job.Steps[0].With["ref"] != "${{ github.event.pull_request.head.sha || github.sha }}" {
		t.Fatal("release artifact identity and verifier revision must remain separate")
	}
	if job.Env["AIGW_RELEASE_ARTIFACT_SIGNER"] != "${{ vars.AIGW_RELEASE_ARTIFACT_SIGNER }}" ||
		job.Env["MISE_ENABLE_TOOLS"] != "${{ inputs.native_lifecycle && (startsWith(inputs.runner, 'macos-') && 'go,gh,node,github:goreleaser/goreleaser,github:indygreg/apple-platform-rs' || 'go,gh,node,github:goreleaser/goreleaser') || 'go,gh' }}" {
		t.Fatal("release signer trust or lifecycle tool closure is absent")
	}
	var commands []string
	var trust []string
	for _, step := range job.Steps {
		if step.Run != "" {
			commands = append(commands, step.Run)
		}
		for _, key := range []string{"AIGW_RELEASE_ALLOWED_SIGNERS", "AIGW_RELEASE_ARTIFACT_ALLOWED_SIGNERS"} {
			if step.Env[key] == "${{ vars."+key+" }}" {
				trust = append(trust, key)
			}
		}
	}
	want := []string{
		"mise exec --locked -- go run ./tools/release validate-version-tag",
		`mise exec --locked -- go run ./tools/ci trust-input --output "$RUNNER_TEMP/aigw-allowed-signers" --github-env "$GITHUB_ENV"`,
		`mise exec --locked -- go run ./tools/ci trust-input --artifact --output "$RUNNER_TEMP/aigw-artifact-signers" --github-env "$GITHUB_ENV"`,
		`mise exec --locked -- gh release download "$CI_COMMIT_TAG" --repo "$GITHUB_REPOSITORY" --dir build/artifacts/published`,
		"mise exec --locked -- go run ./tools/release verify-artifacts build/artifacts/published",
		`mise exec --locked -- go run ./tools/release accept-native --artifacts build/artifacts/published --peer=github --repository="$GITHUB_REPOSITORY" --baseline-tag="$AIGW_BASELINE_TAG"`,
	}
	if len(commands) != len(want)+1 || !slices.Equal(commands[:3], want[:3]) || !slices.Equal(commands[4:], want[3:]) || !slices.Equal(trust, []string{"AIGW_RELEASE_ALLOWED_SIGNERS", "AIGW_RELEASE_ARTIFACT_ALLOWED_SIGNERS"}) {
		t.Fatalf("release verification order or trust differs: %q, %q", commands, trust)
	}
	evidence := commands[3]
	// The release-evidence command peels the selected tag to its commit itself.
	for _, required := range []string{
		"release-evidence", "--repository", "--workflow verify.yml",
		"--tag", "--job 'Quality and governance'", "--job 'Native macOS acceptance'",
		"--job 'Native Linux acceptance'", "--job 'Linux Secret Service'",
		"--job 'Release version'",
	} {
		if !strings.Contains(evidence, required) {
			t.Fatalf("release evidence command lacks %q: %q", required, evidence)
		}
	}
}

func TestPublishedNativeLifecycleUsesSelectedIsolatedRunner(t *testing.T) {
	projections := canonicalProjections(t)
	var workflow struct {
		On map[string]struct {
			Inputs map[string]struct {
				Type    string
				Default string
				Options []string
			}
		} `yaml:"on"`
		Defaults    struct{ Run struct{ Shell string } }
		Concurrency struct{ Group string }
		Jobs        map[string]struct {
			Runner   string `yaml:"runs-on"`
			Defaults struct{ Run struct{ Shell string } }
			Steps    []struct {
				If  string            `yaml:"if"`
				Env map[string]string `yaml:"env"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[2].Content), &workflow); err != nil {
		t.Fatal(err)
	}
	job := workflow.Jobs["release-assets"]
	inputs := workflow.On["workflow_dispatch"].Inputs
	runner := inputs["runner"]
	// The choices are the declared native runners and, for the published
	// linux-arm64 archive, the ARM64 runner of the same Ubuntu release.
	var native struct{ Linux, Darwin string }
	declaredValue(t, "{linux: nativeEvidence.linux.github.runner, darwin: nativeEvidence.darwin.github.runner}", &native)
	if runner.Type != "choice" || runner.Default != native.Linux ||
		!slices.Equal(runner.Options, []string{native.Linux, native.Linux + "-arm", native.Darwin}) {
		t.Fatalf("release verification runner choices = %#v", runner)
	}
	if inputs["native_lifecycle"].Type != "boolean" || inputs["native_lifecycle"].Default != "false" {
		t.Fatal("published native lifecycle must be an explicit optional verification")
	}
	if baseline := inputs["baseline_tag"]; baseline.Type != "string" || baseline.Default != "" {
		t.Fatal("published native lifecycle must name its predecessor through an explicit input")
	}
	if job.Runner != "${{ inputs.runner }}" || workflow.Defaults.Run.Shell != "bash" || job.Defaults.Run.Shell != "" {
		t.Fatal("release verification must use the selected native runner and the workflow's bash")
	}
	if workflow.Concurrency.Group != "release-${{ github.repository }}-${{ inputs.tag }}-${{ inputs.runner }}" {
		t.Fatal("different native release targets must be able to run independently")
	}
	lifecycle := job.Steps[len(job.Steps)-1]
	// No release runner opts into the host's credential store; the scope names
	// the disposable host for the journeys that need it.
	if _, keyring := lifecycle.Env["AIGW_VERIFY_SYSTEM_KEYRING"]; lifecycle.If != "inputs.native_lifecycle" || keyring || lifecycle.Env["AIGW_SYSTEM_CREDENTIAL_TEST_SCOPE"] != "ephemeral-host" {
		t.Fatal("native lifecycle must retain explicit isolated credential-store admission")
	}
	if lifecycle.Env["AIGW_BASELINE_TAG"] != "${{ inputs.baseline_tag }}" {
		t.Fatal("native lifecycle must pass the selected published predecessor")
	}
}

func TestGitLabPublishedAssetsUsePeerLocalDownloadAndVerification(t *testing.T) {
	projections := canonicalProjections(t)
	var pipeline struct {
		Version   gitLabJob `yaml:"release-version"`
		Assets    gitLabJob `yaml:"release-assets"`
		Toolchain struct {
			AfterScript []string `yaml:"after_script"`
		} `yaml:".linux-toolchain"`
	}
	if err := yaml.Unmarshal([]byte(projections[0].Content), &pipeline); err != nil {
		t.Fatal(err)
	}
	if len(pipeline.Version.Script) != 5 || len(pipeline.Version.AfterScript) != 1 ||
		!strings.Contains(pipeline.Version.Script[0], "Runner-owned Mise digest differs") ||
		!strings.Contains(pipeline.Version.Script[1], "MISE_NETRC_FILE") ||
		!slices.Equal(pipeline.Version.Script[2:4], []string{"env GODEBUG=http2client=0 mise install --locked", "mise exec --locked -- go run ./tools/release validate-version-tag"}) ||
		pipeline.Version.Script[4] != pipeline.Version.AfterScript[0] {
		t.Fatal("tag admission is missing")
	}
	want := []string{"mkdir -p build/artifacts/published", `mise exec --locked -- glab release download "$CI_COMMIT_TAG" --repo "$CI_PROJECT_URL" --asset-name 'aigw_*' --asset-name 'checksums.txt*' --dir build/artifacts/published`, "mise exec --locked -- go run ./tools/release verify-artifacts build/artifacts/published"}
	if len(pipeline.Toolchain.AfterScript) != 1 || !strings.Contains(pipeline.Toolchain.AfterScript[0], "Mise job-owned supply state retired.") {
		t.Fatal("published asset acceptance requires exact job-owned cleanup")
	}
	want = append(want, pipeline.Toolchain.AfterScript[0])
	if !slices.Equal(pipeline.Assets.Extends, []string{".linux-toolchain"}) || !slices.Equal(pipeline.Assets.Script, want) {
		t.Fatalf("GitLab asset verification = %q", pipeline.Assets.Script)
	}
	variables := pipeline.Assets.Variables
	if variables["AIGW_RELEASE_ALLOWED_SIGNERS_FILE"] != "$AIGW_RELEASE_ALLOWED_SIGNERS" || variables["AIGW_RELEASE_ARTIFACT_ALLOWED_SIGNERS_FILE"] != "$AIGW_RELEASE_ARTIFACT_ALLOWED_SIGNERS" || variables["GLAB_ENABLE_CI_AUTOLOGIN"] != "true" {
		t.Fatal("GitLab asset verification lacks native job authentication or public trust")
	}
	var needs []string
	for _, need := range pipeline.Assets.Needs {
		needs = append(needs, need.Job)
	}
	if !slices.Equal(needs, []string{"quality", "native-darwin", "native-linux", "selection-matrix-darwin", "linux-secret-service", "release-version"}) {
		t.Fatalf("release requirements = %q", needs)
	}
	if len(pipeline.Assets.Rules) != 2 || pipeline.Assets.Rules[0].If != `$CI_COMMIT_TAG && ($CI_PIPELINE_SOURCE == "api" || $CI_PIPELINE_SOURCE == "web") && $CI_COMMIT_REF_PROTECTED == "true"` || pipeline.Assets.Rules[1].When != "never" {
		t.Fatal("asset verification must follow explicit post-publication dispatch")
	}
}
