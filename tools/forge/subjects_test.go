package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSubjectVerificationUsesTheMergeBaseWithDev(t *testing.T) {
	fixture := newForgeFixture(t)
	t.Setenv("AIGW_COMMIT_BASE", "")
	gitTest(t, fixture.repository, "branch", "dev")
	writeCommitWithSubjectForTest(t, fixture.repository, "valid", "valid\n", "fix: accept a plain subject")
	if _, err := run([]string{"subjects", "--repository", fixture.repository}); err != nil {
		t.Fatalf("valid subjects: %v", err)
	}
	gitTest(t, fixture.repository, "checkout", "-q", "dev")
	writeCommitWithSubjectForTest(t, fixture.repository, "later-dev", "later\n", "docs: advance dev")
	gitTest(t, fixture.repository, "checkout", "-q", "main")
	writeCommitWithSubjectForTest(t, fixture.repository, "invalid", "invalid\n", "style(projection): outside the shared grammar")
	if _, err := run([]string{"subjects", "--repository", fixture.repository}); err == nil || !strings.Contains(err.Error(), "subject does not match commit policy") {
		t.Fatalf("invalid subject: %v", err)
	}
}

func TestSubjectVerificationTakesTheEnvironmentBaseAndAppliesDeclaredScopes(t *testing.T) {
	fixture := newForgeFixture(t)
	base := gitOutputForTest(t, fixture.repository, "rev-parse", "HEAD")
	policy := "[commit_policy]\nscopes = [\"cli\"]\n"
	if err := os.WriteFile(filepath.Join(fixture.repository, ".ethos", "workspace.toml"), []byte(policy), 0o600); err != nil {
		t.Fatal(err)
	}
	gitTest(t, fixture.repository, "add", ".ethos/workspace.toml")
	writeCommitWithSubjectForTest(t, fixture.repository, "valid", "valid\n", "docs(cli): accept a declared scope")
	t.Setenv("AIGW_COMMIT_BASE", base)
	if _, err := run([]string{"subjects", "--repository", fixture.repository}); err != nil {
		t.Fatalf("valid declared scope: %v", err)
	}
	writeCommitWithSubjectForTest(t, fixture.repository, "invalid", "invalid\n", "docs(other): outside the declared scopes")
	if _, err := run([]string{"subjects", "--repository", fixture.repository}); err == nil || !strings.Contains(err.Error(), "subject does not match commit policy") {
		t.Fatalf("undeclared scope: %v", err)
	}
}

func TestSubjectVerificationFallsBackToTheRemoteDevRef(t *testing.T) {
	fixture := newForgeFixture(t)
	t.Setenv("AIGW_COMMIT_BASE", "")
	gitTest(t, fixture.repository, "update-ref", "refs/remotes/origin/dev", "HEAD")
	gitTest(t, fixture.repository, "checkout", "-q", "--detach")
	writeCommitWithSubjectForTest(t, fixture.repository, "valid", "valid\n", "fix: accept a plain subject")
	if _, err := run([]string{"subjects", "--repository", fixture.repository}); err != nil {
		t.Fatalf("valid subjects on a detached head with only origin/dev: %v", err)
	}
	writeCommitWithSubjectForTest(t, fixture.repository, "invalid", "invalid\n", "update everything")
	if _, err := run([]string{"subjects", "--repository", fixture.repository}); err == nil || !strings.Contains(err.Error(), "subject does not match commit policy") {
		t.Fatalf("invalid subject: %v", err)
	}
}

func TestSubjectVerificationRefusesANonAncestorBase(t *testing.T) {
	fixture := newForgeFixture(t)
	gitTest(t, fixture.repository, "checkout", "-q", "--orphan", "other")
	writeCommitWithSubjectForTest(t, fixture.repository, "unrelated", "unrelated\n", "feat: unrelated root")
	unrelated := gitOutputForTest(t, fixture.repository, "rev-parse", "HEAD")
	gitTest(t, fixture.repository, "checkout", "-q", "main")
	if _, err := run([]string{"subjects", "--repository", fixture.repository, "--base", unrelated}); err == nil || !strings.Contains(err.Error(), "not an ancestor") {
		t.Fatalf("non-ancestor base: %v", err)
	}
}

func TestSubjectVerificationRefusesAMissingOrUnrelatedBase(t *testing.T) {
	fixture := newForgeFixture(t)
	t.Setenv("AIGW_COMMIT_BASE", "")
	if _, err := run([]string{"subjects", "--repository", fixture.repository}); err == nil || !strings.Contains(err.Error(), "integration base dev") {
		t.Fatalf("missing dev: %v", err)
	}
	if _, err := run([]string{"subjects", "--repository", fixture.repository, "--base", "missing-ref"}); err == nil || !strings.Contains(err.Error(), "base commit does not exist") {
		t.Fatalf("missing base ref: %v", err)
	}
}
