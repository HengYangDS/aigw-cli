package projection

import (
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestVerificationRoutingCoversReviewAndMaintainerPaths(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", "..", ".."))
	projections, err := renderProjections(root)
	if err != nil {
		t.Fatal(err)
	}

	var github struct {
		On struct {
			Push struct {
				Branches []string `yaml:"branches"`
				Tags     []string `yaml:"tags"`
			} `yaml:"push"`
			PullRequest struct {
				Branches []string `yaml:"branches"`
			} `yaml:"pull_request"`
			WorkflowDispatch any `yaml:"workflow_dispatch"`
		} `yaml:"on"`
	}
	if err := yaml.Unmarshal([]byte(projections[0].Content), &github); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(github.On.Push.Branches, []string{"dev", "main"}) || !slices.Equal(github.On.Push.Tags, []string{"v*"}) {
		t.Fatalf("GitHub protected-branch routes = %q, want [dev main]", github.On.Push.Branches)
	}
	if !slices.Equal(github.On.PullRequest.Branches, []string{"dev", "main"}) {
		t.Errorf("GitHub review targets = %q, want [dev main]", github.On.PullRequest.Branches)
	}
	if github.On.WorkflowDispatch == nil {
		t.Fatal("GitHub verification lacks the explicit maintainer dispatch route")
	}
}

func TestFullNativeQualityIsExplicitAndUsesTheExistingEntryPoint(t *testing.T) {
	projections := canonicalProjections(t)
	var github struct {
		On struct {
			Dispatch struct {
				Inputs map[string]struct {
					Type     string    `yaml:"type"`
					Default  yaml.Node `yaml:"default"`
					Required bool      `yaml:"required"`
					Options  []string  `yaml:"options"`
				} `yaml:"inputs"`
			} `yaml:"workflow_dispatch"`
		} `yaml:"on"`
		Jobs map[string]struct {
			Steps []struct {
				Run string            `yaml:"run"`
				If  string            `yaml:"if"`
				Env map[string]string `yaml:"env"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[0].Content), &github); err != nil {
		t.Fatal(err)
	}
	input, present := github.On.Dispatch.Inputs["full_quality"]
	if !present || input.Type != "boolean" || input.Default.Value != "false" || input.Required {
		t.Fatal("full native quality must be an optional disabled-by-default input")
	}
	selection := github.On.Dispatch.Inputs["native_platform"]
	if selection.Type != "choice" || selection.Required || selection.Default.Value != "all" || !slices.Equal(selection.Options, []string{"all", "darwin", "linux"}) {
		t.Fatalf("native qualification must default to the complete platform set: %#v", selection)
	}
	for _, platform := range []string{"darwin", "linux"} {
		ordinary, full := 0, 0
		for _, step := range github.Jobs["native-"+platform].Steps {
			flags, native := nativeCommandFlags(step.Run, platform)
			switch {
			case native && len(flags) == 0:
				ordinary++
				if step.If != "github.event_name != 'workflow_dispatch' || (!inputs.full_quality && inputs.baseline_tag == '' && inputs.candidate_tag == '')" {
					t.Fatalf("%s ordinary native selection = %q", platform, step.If)
				}
			case native && slices.Equal(flags, []string{"--full-quality"}):
				full++
				if step.If != "github.event_name == 'workflow_dispatch' && inputs.full_quality" || step.Env["CGO_ENABLED"] != "1" {
					t.Fatalf("%s full native selection or compiler capability is incomplete: %#v", platform, step)
				}
			}
		}
		if ordinary != 1 || full != 1 {
			t.Fatalf("%s native paths = %d/%d, want one mutually exclusive pair", platform, ordinary, full)
		}
	}
}

func TestGitHubDarwinSystemCredentialJourneyRequiresAnEphemeralHost(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", "..", ".."))
	projections, err := renderProjections(root)
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		On struct {
			Dispatch struct {
				Inputs map[string]struct {
					Type     string    `yaml:"type"`
					Default  yaml.Node `yaml:"default"`
					Required bool      `yaml:"required"`
				} `yaml:"inputs"`
			} `yaml:"workflow_dispatch"`
		} `yaml:"on"`
		Jobs map[string]struct {
			Steps []struct {
				Name string            `yaml:"name"`
				Env  map[string]string `yaml:"env"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[0].Content), &workflow); err != nil {
		t.Fatal(err)
	}
	steps := workflow.Jobs["native-darwin"].Steps
	ordinary := slices.IndexFunc(steps, func(step struct {
		Name string            `yaml:"name"`
		Env  map[string]string `yaml:"env"`
	}) bool {
		return step.Name == "Run native macOS acceptance"
	})
	if ordinary < 0 {
		t.Fatal("GitHub native macOS acceptance step is missing")
	}
	input, present := workflow.On.Dispatch.Inputs["macos_keychain"]
	if !present || input.Type != "boolean" || input.Default.Value != "false" || input.Required {
		t.Fatal("retained macOS Keychain qualification must be explicit and disabled by default")
	}
	if got := steps[ordinary].Env["AIGW_SYSTEM_CREDENTIAL_TEST_SCOPE"]; got != "ephemeral-host" {
		t.Fatalf("ordinary GitHub macOS credential scope = %q, want ephemeral-host", got)
	}
	if _, present := steps[ordinary].Env["AIGW_VERIFY_SYSTEM_KEYRING"]; present {
		t.Fatal("ordinary GitHub macOS acceptance must not read credential values")
	}
	historical := slices.IndexFunc(steps, func(step struct {
		Name string            `yaml:"name"`
		Env  map[string]string `yaml:"env"`
	}) bool {
		return step.Name == "Run historical release acceptance"
	})
	if historical < 0 {
		t.Fatal("GitHub historical macOS acceptance step is missing")
	}
	if got := steps[historical].Env["AIGW_SYSTEM_CREDENTIAL_TEST_SCOPE"]; got != "ephemeral-host" {
		t.Fatalf("historical GitHub macOS credential scope = %q, want ephemeral-host", got)
	}
	if got := steps[historical].Env["AIGW_VERIFY_SYSTEM_KEYRING"]; got != "${{ github.event_name == 'workflow_dispatch' && inputs.macos_keychain && '1' || '0' }}" {
		t.Fatalf("historical GitHub macOS credential selection = %q", got)
	}
}

func TestVerificationProjectsIndependentQualityAndNativeFacts(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", "..", ".."))
	projections, err := renderProjections(root)
	if err != nil {
		t.Fatal(err)
	}

	type gitHubStep struct {
		Run string            `yaml:"run"`
		Env map[string]string `yaml:"env"`
	}
	var github struct {
		Jobs map[string]struct {
			If    string       `yaml:"if"`
			Needs []string     `yaml:"needs"`
			Steps []gitHubStep `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[0].Content), &github); err != nil {
		t.Fatal(err)
	}
	wantGitHubJobs := []string{"accepted-ref-parity", "linux-secret-service", "native-darwin", "native-linux", "quality", "release-version", "selection-matrix-darwin"}
	if got := slices.Sorted(maps.Keys(github.Jobs)); !slices.Equal(got, wantGitHubJobs) {
		t.Fatalf("GitHub jobs = %q, want %q", got, wantGitHubJobs)
	}
	version := github.Jobs["release-version"]
	// A GitHub tag push names its tag only through github.ref_name, so the
	// projection supplies the gate's explicit CI_COMMIT_TAG input from it.
	if version.If != "github.ref_type == 'tag'" || !slices.ContainsFunc(version.Steps, func(step gitHubStep) bool {
		return step.Run == "mise exec --locked -- go run ./tools/release validate-version-tag" && step.Env["CI_COMMIT_TAG"] == "${{ github.ref_name }}"
	}) {
		t.Fatalf("GitHub tag version gate = %#v", version)
	}
	quality := github.Jobs["quality"]
	if !slices.ContainsFunc(quality.Steps, func(step gitHubStep) bool {
		return step.Run == "mise exec --locked -- go run ./tools/ci quality"
	}) {
		t.Fatalf("GitHub quality job = %#v", quality.Steps)
	}
}

func TestManualGitHubChecksCannotSatisfyRequiredVerification(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", "..", ".."))
	projections, err := renderProjections(root)
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]struct {
			Name string `yaml:"name"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[0].Content), &workflow); err != nil {
		t.Fatal(err)
	}
	for job, required := range map[string]string{
		"quality": "Quality and governance", "native-darwin": "Native macOS acceptance",
		"native-linux":         "Native Linux acceptance",
		"linux-secret-service": "Linux Secret Service", "accepted-ref-parity": "Accepted ref parity",
	} {
		want := "${{ github.event_name == 'workflow_dispatch' && 'Manual " + required + "' || '" + required + "' }}"
		if got := workflow.Jobs[job].Name; got != want {
			t.Errorf("%s check identity = %q; manual runs must not report required %q", job, got, required)
		}
	}
	var release struct {
		Jobs map[string]struct {
			Steps []struct {
				Run string `yaml:"run"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[1].Content), &release); err != nil {
		t.Fatal(err)
	}
	for _, step := range release.Jobs["release-assets"].Steps {
		if strings.Contains(step.Run, "release-evidence") && strings.Contains(step.Run, "Manual ") {
			t.Fatal("tag evidence must require canonical checks, not diagnostic identities")
		}
	}
}

func TestGitHubVerificationChecksOutTheExactProductCommit(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", "..", ".."))
	projections, err := renderProjections(root)
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]struct {
			Steps []struct {
				Uses string            `yaml:"uses"`
				With map[string]string `yaml:"with"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[0].Content), &workflow); err != nil {
		t.Fatal(err)
	}
	const productRef = "${{ github.event.pull_request.head.sha || github.sha }}"
	for name, job := range workflow.Jobs {
		index := slices.IndexFunc(job.Steps, func(step struct {
			Uses string            `yaml:"uses"`
			With map[string]string `yaml:"with"`
		}) bool {
			return strings.HasPrefix(step.Uses, "actions/checkout@")
		})
		if index < 0 {
			t.Fatalf("%s lacks checkout", name)
		}
		if got := job.Steps[index].With["ref"]; got != productRef {
			t.Fatalf("%s checkout ref = %q, want exact product ref %q", name, got, productRef)
		}
	}
}

func TestHostedGitCommandsPreserveBranchesAndPaths(t *testing.T) {
	projections := canonicalProjections(t)
	for _, carrier := range projections {
		var workflow struct {
			Env map[string]string `yaml:"env"`
		}
		if err := yaml.Unmarshal([]byte(carrier.Content), &workflow); err != nil {
			t.Fatal(err)
		}
		for name, value := range map[string]string{
			"GIT_CONFIG_COUNT":   "1",
			"GIT_CONFIG_KEY_0":   "init.defaultBranch",
			"GIT_CONFIG_VALUE_0": "main",
		} {
			if got := workflow.Env[name]; got != value {
				t.Fatalf("%s %s = %q, want %q", carrier.Path, name, got, value)
			}
		}
	}
}

func TestSemanticGraphDefinesExactClaims(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", "..", ".."))
	export := func(expression string, target any) {
		t.Helper()
		output, err := projectionCommand(root, expression).Output()
		if err != nil {
			t.Fatalf("export %s: %v", expression, err)
		}
		if err := yaml.Unmarshal(output, target); err != nil {
			t.Fatalf("decode %s: %v", expression, err)
		}
	}

	type job struct {
		Stage  string   `yaml:"stage"`
		Rank   int      `yaml:"rank"`
		Needs  []string `yaml:"needs"`
		Claims []string `yaml:"claims"`
	}
	var graph map[string]job
	export("graph", &graph)
	wantGraph := map[string]job{
		"accepted-ref-parity":     {Stage: "verify", Needs: []string{}, Claims: []string{"accepted-ref-parity"}},
		"quality":                 {Stage: "verify", Needs: []string{}, Claims: []string{"source-quality"}},
		"native-darwin":           {Stage: "verify", Needs: []string{}, Claims: []string{"go-source-compatibility", "native-product-journey", "lifecycle-acceptance"}},
		"native-linux":            {Stage: "verify", Needs: []string{}, Claims: []string{"go-source-compatibility", "native-product-journey", "lifecycle-acceptance"}},
		"selection-matrix-darwin": {Stage: "verify", Needs: []string{}, Claims: []string{"selection-matrix"}},
		"linux-secret-service":    {Stage: "verify", Needs: []string{}, Claims: []string{"linux-secret-service"}},
		"release-version":         {Stage: "verify", Needs: []string{}, Claims: []string{"release-metadata"}},
		"release-assets":          {Stage: "release", Rank: 1, Needs: []string{"quality", "native-darwin", "native-linux", "selection-matrix-darwin", "linux-secret-service", "release-version"}, Claims: []string{"artifact-verification"}},
	}
	if !reflect.DeepEqual(graph, wantGraph) {
		t.Fatalf("CI graph = %#v, want %#v", graph, wantGraph)
	}
}
