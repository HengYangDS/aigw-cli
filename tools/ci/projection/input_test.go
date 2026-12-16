package projection

import (
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestLinuxNativeReleaseUsesPrivateSecretService(t *testing.T) {
	projections := canonicalProjections(t)
	var github struct {
		Jobs map[string]struct {
			Steps []struct {
				Name string `yaml:"name"`
				If   string `yaml:"if"`
				Run  string `yaml:"run"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(projections[0].Content), &github); err != nil {
		t.Fatal(err)
	}
	prepared := false
	performance, lifecycle := "", ""
	for _, step := range github.Jobs["native-linux"].Steps {
		if step.Name == "Prepare native Secret Service" {
			prepared = strings.Contains(step.If, "inputs.baseline_tag") && strings.Contains(step.If, "inputs.performance") && strings.Contains(step.Run, "dbus-x11 gnome-keyring libglib2.0-bin")
		}
		if step.Name == "Measure historical release performance" {
			performance = step.Run
		}
		if step.Name == "Run historical release acceptance" {
			lifecycle = step.Run
		}
	}
	if !prepared {
		t.Error("GitHub native release acceptance lacks its native-store prerequisites")
	}
	for peer, command := range map[string]string{"github performance": performance, "github lifecycle": lifecycle} {
		bus := strings.Index(command, "dbus-run-session")
		alias := strings.Index(command, "SetAlias default /org/freedesktop/secrets/collection/session")
		worker := strings.Index(command, "AIGW_VERIFY_SYSTEM_KEYRING=1")
		if bus < 0 || alias <= bus || worker <= alias {
			t.Errorf("%s acceptance starts outside an unlocked private Secret Service session", peer)
			continue
		}
		if !strings.Contains(command[worker:], "AIGW_SECRET_SERVICE") || peer == "github lifecycle" && !strings.Contains(command, "accept-native") || peer != "github lifecycle" && !strings.Contains(command, "--performance") {
			t.Errorf("%s private native-store session does not enclose the selected release command", peer)
		}
		if !strings.Contains(command[bus:worker], "bash -s -euo pipefail -- \"$@\"") {
			t.Errorf("%s private session loses the native command's exact argument vector", peer)
		}
		if strings.Contains(command, "TestNativeProductJourney/system_credential_store") {
			t.Errorf("%s release acceptance duplicates standalone lifecycle qualification", peer)
		}
	}
}
