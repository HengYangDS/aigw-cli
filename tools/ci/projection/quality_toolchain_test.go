package projection

import (
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestQualityJobsUseTheirExactToolClosure(t *testing.T) {
	projections := canonicalProjections(t)
	var github struct {
		Jobs map[string]struct {
			Env   map[string]string `yaml:"env"`
			Steps []struct {
				Name string `yaml:"name"`
				Run  string `yaml:"run"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[0].Content), &github); err != nil {
		t.Fatal(err)
	}
	qualityTools := github.Jobs["quality"].Env["MISE_ENABLE_TOOLS"]
	if qualityTools == "" {
		t.Fatal("GitHub quality job must declare its native toolchain")
	}
	if !slices.Contains(strings.Split(qualityTools, ","), "github:sharkdp/hyperfine") {
		t.Fatal("quality toolchain omits Hyperfine required by its selected performance diagnostics")
	}
	steps := github.Jobs["quality"].Steps
	if !slices.ContainsFunc(steps, func(step struct {
		Name string `yaml:"name"`
		Run  string `yaml:"run"`
	}) bool {
		return step.Name == "Prepare locked dependencies" && step.Run == "mise run bootstrap"
	}) {
		t.Fatalf("GitHub quality job lacks locked dependency preparation: %#v", steps)
	}
}

func TestEverySourceConsumerRetainsDependencyEvidenceOnFailure(t *testing.T) {
	projections := canonicalProjections(t)
	var github struct {
		Jobs map[string]struct {
			Steps []struct {
				If   string            `yaml:"if"`
				Uses string            `yaml:"uses"`
				With map[string]string `yaml:"with"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[0].Content), &github); err != nil {
		t.Fatal(err)
	}
	for _, job := range []string{"quality", "native-darwin", "native-linux"} {
		for _, evidence := range []string{"build/verification/dependencies", "build/verification/workflows", "build/verification/coverage"} {
			found := false
			for _, step := range github.Jobs[job].Steps {
				found = found || step.If == "always()" && strings.Contains(step.Uses, "upload-artifact@") && slices.Contains(strings.Fields(step.With["path"]), evidence)
			}
			if !found {
				t.Errorf("GitHub %s loses native evidence %s after failure", job, evidence)
			}
		}
	}
}
