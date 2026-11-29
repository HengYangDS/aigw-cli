package projection

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

// matrixJobPrefix names the jobs that run only the selection tests of a
// platform without a quality job; the rest of the name is its native job's.
const matrixJobPrefix = "selection-matrix-"

// A matrix job runs the selection tests in exactly its native job's source
// runs, on the same runner: on GitHub, where the native job runs and its
// source step would; on GitLab, by the native job's admission routes, after
// refusing every artifact-only scope of the native job and full quality.
func TestMatrixJobsRunInTheirNativeJobsSourceRuns(t *testing.T) {
	projections := canonicalProjections(t)
	var gitlab map[string]yaml.Node
	if err := yaml.Unmarshal([]byte(projections[0].Content), &gitlab); err != nil {
		t.Fatal(err)
	}
	job := func(name string) gitLabJob {
		t.Helper()
		node, ok := gitlab[name]
		if !ok {
			t.Fatalf("GitLab has no job %s", name)
		}
		var decoded gitLabJob
		if err := node.Decode(&decoded); err != nil {
			t.Fatal(err)
		}
		return decoded
	}
	matrixJobs := 0
	for name := range gitlab {
		suffix, matrix := strings.CutPrefix(name, matrixJobPrefix)
		if !matrix {
			continue
		}
		matrixJobs++
		matrixJob, native := job(name), job("native-"+suffix)
		if !slices.Equal(matrixJob.Tags, native.Tags) {
			t.Errorf("GitLab %s tags = %q, want its native job's %q", name, matrixJob.Tags, native.Tags)
		}
		refusals := 0
		for refusals < len(matrixJob.Rules) && matrixJob.Rules[refusals].When == "never" && matrixJob.Rules[refusals].If != "" {
			refusals++
		}
		if routes := matrixJob.Rules[refusals:]; !reflect.DeepEqual(routes, admissionRules(native.Rules)) {
			t.Errorf("GitLab %s routes = %#v, want its native job's %#v", name, routes, admissionRules(native.Rules))
		}
		refused := func(condition string) bool {
			return slices.ContainsFunc(matrixJob.Rules[:refusals], func(rule gitLabRule) bool { return strings.Contains(condition, rule.If) })
		}
		for _, rule := range native.Rules {
			if rule.Variables["MISE_ENABLE_TOOLS"] != "" && !refused(rule.If) {
				t.Errorf("GitLab %s runs in its native job's artifact-only scope %q", name, rule.If)
			}
		}
		if !refused(`$AIGW_FULL_NATIVE_QUALITY == "true"`) {
			t.Errorf("GitLab %s runs beside a native job that qualifies every quality tool", name)
		}
		// One refusal covers every artifact-only scope and one full quality;
		// another would narrow the native job's source runs.
		if refusals != 2 {
			t.Errorf("GitLab %s refuses %d conditions before its routes, want 2", name, refusals)
		}
	}
	if matrixJobs == 0 {
		t.Fatal("GitLab has no selection matrix job")
	}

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
	if err := yaml.Unmarshal([]byte(projections[1].Content), &github); err != nil {
		t.Fatal(err)
	}
	matrixJobs = 0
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
