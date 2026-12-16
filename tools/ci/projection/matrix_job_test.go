package projection

import (
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

// matrixJobPrefix names the jobs that run only the selection tests of a
// platform without a quality job; the rest of the name is its native job's.
const matrixJobPrefix = "selection-matrix-"

// A matrix job runs the selection tests in exactly its native job's source
// run, on the same runner: where the native job runs and its source step would.
func TestMatrixJobsRunInTheirNativeJobsSourceRuns(t *testing.T) {
	projections := canonicalProjections(t)
	var github struct {
		Jobs map[string]struct {
			If     string `yaml:"if"`
			RunsOn string `yaml:"runs-on"`
			Steps  []struct {
				If  string `yaml:"if"`
				Run string `yaml:"run"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[0].Content), &github); err != nil {
		t.Fatal(err)
	}
	matrixJobs := 0
	for name, matrixJob := range github.Jobs {
		platform, matrix := strings.CutPrefix(name, matrixJobPrefix)
		if !matrix {
			continue
		}
		matrixJobs++
		native := github.Jobs["native-"+platform]
		source := slices.IndexFunc(native.Steps, func(step struct {
			If  string `yaml:"if"`
			Run string `yaml:"run"`
		}) bool {
			flags, ok := nativeCommandFlags(step.Run, platform)
			return ok && !slices.Contains(flags, "--full-quality")
		})
		if source < 0 {
			t.Fatalf("GitHub native-%s has no source run", platform)
		}
		if want := "(" + native.If + ") && (" + native.Steps[source].If + ")"; matrixJob.If != want || matrixJob.RunsOn != native.RunsOn {
			t.Errorf("GitHub %s runs if %q on %q, want if %q on %q", name, matrixJob.If, matrixJob.RunsOn, want, native.RunsOn)
		}
	}
	if matrixJobs == 0 {
		t.Fatal("GitHub has no selection matrix job")
	}
}
