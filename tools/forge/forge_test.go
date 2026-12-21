package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestForgeCommandsReportOutputFailure(t *testing.T) {
	fixture := newForgeFixture(t)
	remote := newBareRepository(t)
	gitTest(t, fixture.repository, "remote", "add", "peer", remote)
	gitTest(t, fixture.repository, "push", "-q", "peer", "main:main")
	commit := gitOutputForTest(t, fixture.repository, "rev-parse", "main")
	closed, err := os.CreateTemp(t.TempDir(), "closed-result")
	if err != nil {
		t.Fatal(err)
	}
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	for _, scenario := range []struct {
		name      string
		arguments []string
	}{
		{"verify commits", []string{"commits", "--email", fixture.email, "--allowed-signers", fixture.allowedSigners}},
		{"verify tag", []string{"tag", "--tag", "v1.2.3", "--allowed-signers", fixture.allowedSigners}},
		{"verify tags", []string{"tags", "--allowed-signers", fixture.allowedSigners}},
		{"verify refs", []string{"refs", "--remote", "peer", "--expect", "main=" + commit}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			if code := execute(append(scenario.arguments, "--repository", fixture.repository), closed); code != 1 {
				t.Fatalf("result output failure code = %d", code)
			}
		})
	}
}

func TestReferenceVerificationRequiresEveryExpectedRemoteObject(t *testing.T) {
	fixture := newForgeFixture(t)
	remote := newBareRepository(t)
	gitTest(t, fixture.repository, "remote", "add", "peer", remote)
	want := gitOutputForTest(t, fixture.repository, "rev-parse", "main")
	gitTest(t, fixture.repository, "push", "-q", "peer", "main:main", "main:dev")

	arguments := []string{
		"refs", "--repository", fixture.repository, "--remote", "peer",
		"--expect", "main=" + want, "--expect", "dev=" + want,
	}
	if _, err := run(arguments); err != nil {
		t.Fatal(err)
	}

	writeCommitForTest(t, fixture.repository, "next", "next\n")
	newer := gitOutputForTest(t, fixture.repository, "rev-parse", "main")
	if _, err := run([]string{
		"refs", "--repository", fixture.repository, "--remote", "peer",
		"--expect", "main=" + newer, "--expect", "dev=" + newer,
	}); err == nil || !strings.Contains(err.Error(), "remote ") {
		t.Fatalf("stale peer refs accepted: %v", err)
	}
}

func TestReferenceVerificationRejectsInvalidInput(t *testing.T) {
	fixture := newForgeFixture(t)
	remote := newBareRepository(t)
	gitTest(t, fixture.repository, "remote", "add", "peer", remote)
	want := gitOutputForTest(t, fixture.repository, "rev-parse", "main")

	for name, arguments := range map[string][]string{
		"usage":        {"refs"},
		"remote":       {"refs", "--repository", fixture.repository, "--remote", "missing", "--expect", "main=" + want},
		"expectation":  {"refs", "--repository", fixture.repository, "--remote", "peer", "--expect", "bad"},
		"duplicate":    {"refs", "--repository", fixture.repository, "--remote", "peer", "--expect", "main=" + want, "--expect", "main=" + want},
		"branch":       {"refs", "--repository", fixture.repository, "--remote", "peer", "--expect", "-bad=" + want},
		"not a commit": {"refs", "--repository", fixture.repository, "--remote", "peer", "--expect", "main=deadbeef"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := run(arguments); err == nil {
				t.Fatal("invalid reference verification accepted")
			}
		})
	}
}

func TestQualifiedTagNamespaceIsRejected(t *testing.T) {
	fixture := newForgeFixture(t)
	gitTest(t, fixture.repository, "tag", "-s", "-a", "github/v1.2.4", "-m", "obsolete")
	if _, err := run([]string{
		"tags", "--repository", fixture.repository,
		"--allowed-signers", fixture.allowedSigners,
	}); err == nil || !strings.Contains(err.Error(), "release tag is malformed") {
		t.Fatalf("qualified namespace: %v", err)
	}
}

func TestExecuteAndGitFailureSurfaces(t *testing.T) {
	var stdout bytes.Buffer
	if code := execute([]string{"unknown"}, &stdout); code != 1 {
		t.Fatalf("code=%d", code)
	}
	frame := stdout.String()
	for _, want := range []string{"forge  unknown  failed\n", "\nProblem\n", "  unknown forge command: unknown\n"} {
		if !strings.Contains(frame, want) {
			t.Fatalf("stdout=%q lacks %q", frame, want)
		}
	}
	if _, err := gitBytes(t.TempDir(), "not-a-command"); err == nil {
		t.Fatal("Git failure hidden")
	}
}

func TestExecuteHelpCarriesTheFlagListing(t *testing.T) {
	var stdout bytes.Buffer
	if code := execute([]string{"commits", "-h"}, &stdout); code != 1 {
		t.Fatalf("code=%d", code)
	}
	frame := stdout.String()
	for _, want := range []string{"forge  commits  failed\n", "usage: forge commits", "-allowed-signers string"} {
		if !strings.Contains(frame, want) {
			t.Fatalf("stdout=%q lacks %q", frame, want)
		}
	}
}

func TestExecuteFlagErrorCarriesTheReason(t *testing.T) {
	for _, scenario := range []struct {
		name      string
		arguments []string
		reason    string
	}{
		{"unknown flag", []string{"commits", "--bogus"}, "flag provided but not defined: -bogus"},
		{"missing flag value", []string{"commits", "--email"}, "flag needs an argument: -email"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			var stdout bytes.Buffer
			if code := execute(scenario.arguments, &stdout); code != 1 {
				t.Fatalf("code=%d", code)
			}
			frame := stdout.String()
			for _, want := range []string{"forge  commits  failed\n", "usage: forge commits", scenario.reason} {
				if !strings.Contains(frame, want) {
					t.Fatalf("stdout=%q lacks %q", frame, want)
				}
			}
		})
	}
}

func TestEmptyInvocationAndSuccessfulExecute(t *testing.T) {
	if _, err := run(nil); err == nil || !strings.Contains(err.Error(), "usage") {
		t.Fatalf("empty invocation: %v", err)
	}
	fixture := newForgeFixture(t)
	var stdout bytes.Buffer
	code := execute([]string{"commits", "--repository", fixture.repository, "--email", fixture.email, "--allowed-signers", fixture.allowedSigners}, &stdout)
	if code != 0 {
		t.Fatalf("code=%d", code)
	}
	frame := stdout.String()
	for _, want := range []string{"forge  commits  verified\n", "\n  ✓ product commit provenance: 1 verified commit(s)\n"} {
		if !strings.Contains(frame, want) {
			t.Fatalf("stdout=%q lacks %q", frame, want)
		}
	}
}

func TestRemoteObservationRejectsAnUnknownRemote(t *testing.T) {
	fixture := newForgeFixture(t)
	if _, err := remoteReference(fixture.repository, "missing", "refs/heads/main"); err == nil {
		t.Fatal("missing remote observation accepted")
	}
}

func TestRemoteObservationRejectsMalformedRows(t *testing.T) {
	fixture := newForgeFixture(t)
	remote := newBareRepository(t)
	gitTest(t, fixture.repository, "remote", "add", "peer", remote)
	gitTest(t, fixture.repository, "push", "-q", "peer", "main:refs/heads/main", "main:refs/tags/main")
	if _, err := remoteReference(fixture.repository, "peer", "main"); err == nil || !strings.Contains(err.Error(), "malformed") {
		t.Fatalf("ambiguous remote row: %v", err)
	}
}
