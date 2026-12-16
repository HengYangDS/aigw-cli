package projection

import (
	"path/filepath"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestGitHubNativeJobsUseHostedRunners(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", "..", ".."))
	projections, err := renderProjections(root)
	if err != nil {
		t.Fatal(err)
	}

	var workflow struct {
		On struct {
			Dispatch struct {
				Inputs map[string]struct {
					Type        string    `yaml:"type"`
					Default     yaml.Node `yaml:"default"`
					Description string    `yaml:"description"`
				} `yaml:"inputs"`
			} `yaml:"workflow_dispatch"`
		} `yaml:"on"`
		Jobs map[string]struct {
			RunsOn yaml.Node `yaml:"runs-on"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[0].Content), &workflow); err != nil {
		t.Fatal(err)
	}

	for _, input := range []string{"self_hosted_linux_arm64"} {
		if _, present := workflow.On.Dispatch.Inputs[input]; present {
			t.Errorf("GitHub Verify retains obsolete input %q", input)
		}
	}
	// Each native job runs on its platform's declared runner, and every other
	// job on the Linux one.
	var runners map[string]string
	declaredValue(t, "{for platform, evidence in nativeEvidence {(platform): evidence.github.runner}}", &runners)
	if len(runners) == 0 {
		t.Fatal("the declaration names no GitHub runner")
	}
	expected := map[string]string{
		"accepted-ref-parity":  runners["linux"],
		"linux-secret-service": runners["linux"],
		"quality":              runners["linux"],
	}
	for platform, runner := range runners {
		expected["native-"+platform] = runner
	}
	for name, runner := range expected {
		if got := workflow.Jobs[name].RunsOn.Value; got != runner {
			t.Errorf("%s runner = %q, want %q", name, got, runner)
		}
	}
}

func TestGitHubProjectionIncludesTheCompleteNativeMatrix(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", "..", ".."))
	projections, err := renderProjections(root)
	if err != nil {
		t.Fatal(err)
	}
	var github struct {
		Jobs map[string]any `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[0].Content), &github); err != nil {
		t.Fatal(err)
	}
	for _, platform := range []string{"darwin", "linux"} {
		if _, present := github.Jobs["native-"+platform]; !present {
			t.Fatalf("GitHub projection lacks required native %s evidence", platform)
		}
	}
}
