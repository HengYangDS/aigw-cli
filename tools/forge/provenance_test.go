package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProductObjectVerificationHasNoForgeIdentity(t *testing.T) {
	fixture := newForgeFixture(t)

	if _, err := run([]string{
		"commits", "--repository", fixture.repository,
		"--email", fixture.email,
		"--allowed-signers", fixture.allowedSigners,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := run([]string{
		"tag", "--repository", fixture.repository,
		"--tag", "v1.2.3",
		"--allowed-signers", fixture.allowedSigners,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := run([]string{
		"tags", "--repository", fixture.repository,
		"--allowed-signers", fixture.allowedSigners,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestSelectedPeerDoesNotDependOnAnotherRemote(t *testing.T) {
	for _, selected := range []string{"github", "origin"} {
		t.Run(selected, func(t *testing.T) {
			fixture := newForgeFixture(t)
			healthy := newBareRepository(t)
			missing := filepath.Join(t.TempDir(), "unavailable.git")
			other := "origin"
			if selected == "origin" {
				other = "github"
			}
			gitTest(t, fixture.repository, "remote", "add", selected, healthy)
			gitTest(t, fixture.repository, "remote", "add", other, missing)
			want := gitOutputForTest(t, fixture.repository, "rev-parse", "main")
			gitTest(t, fixture.repository, "push", "-q", selected, "main:main", "main:dev")

			if _, err := run([]string{
				"refs", "--repository", fixture.repository, "--remote", selected,
				"--expect", "main=" + want, "--expect", "dev=" + want,
			}); err != nil {
				t.Fatalf("selected peer parity: %v", err)
			}
			if _, err := run([]string{
				"refs", "--repository", fixture.repository, "--remote", other,
				"--expect", "main=" + want,
			}); err == nil {
				t.Fatal("unavailable peer was reported as verified")
			}
			if got := gitOutputForTest(t, fixture.repository, "rev-parse", "main"); got != want {
				t.Fatalf("local object changed: %s, want %s", got, want)
			}
			if _, err := run([]string{
				"commits", "--repository", fixture.repository,
				"--email", fixture.email, "--allowed-signers", fixture.allowedSigners,
			}); err != nil {
				t.Fatalf("local verification depended on unavailable peer: %v", err)
			}
			if _, err := os.Stat(missing); !os.IsNotExist(err) {
				t.Fatalf("unavailable peer path was changed: %v", err)
			}
		})
	}
}

func TestCommitVerificationRejectsInvalidInputsAndHistory(t *testing.T) {
	fixture := newForgeFixture(t)
	for name, arguments := range map[string][]string{
		"usage":      {"commits"},
		"email":      {"commits", "--email", "invalid", "--allowed-signers", fixture.allowedSigners},
		"trust":      {"commits", "--email", fixture.email, "--allowed-signers", "missing"},
		"repository": {"commits", "--repository", t.TempDir(), "--email", fixture.email, "--allowed-signers", fixture.allowedSigners},
		"revision":   {"commits", "--repository", fixture.repository, "--revision", "missing", "--email", fixture.email, "--allowed-signers", fixture.allowedSigners},
	} {
		t.Run(name, func(t *testing.T) {
			if name == "repository" {
				t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(arguments[2]))
			}
			_, err := run(arguments)
			if err == nil {
				t.Fatal("invalid commit verification accepted")
			}
			if name == "repository" && !strings.Contains(err.Error(), "not a Git repository") {
				t.Fatalf("repository refusal has the wrong boundary: %v", err)
			}
		})
	}
	writeCommitForTest(t, fixture.repository, ".mailmap", "x\n")
	if _, err := run([]string{"commits", "--repository", fixture.repository, "--email", fixture.email, "--allowed-signers", fixture.allowedSigners}); err == nil || !strings.Contains(err.Error(), ".mailmap") {
		t.Fatalf("mailmap: %v", err)
	}
	if err := os.Remove(filepath.Join(fixture.repository, ".mailmap")); err != nil {
		t.Fatal(err)
	}
	gitTest(t, fixture.repository, "add", ".mailmap")
	gitTest(t, fixture.repository, "config", "user.email", "wrong@example.invalid")
	writeCommitForTest(t, fixture.repository, "drift", "drift\n")
	if _, err := run([]string{"commits", "--repository", fixture.repository, "--email", fixture.email, "--allowed-signers", fixture.allowedSigners}); err == nil || !strings.Contains(err.Error(), "must use") {
		t.Fatalf("identity drift: %v", err)
	}
}

func TestCommitVerificationEnforcesTrackedSubjectPolicyOnTheIntegrationRange(t *testing.T) {
	fixture := newForgeFixture(t)
	base := gitOutputForTest(t, fixture.repository, "rev-parse", "HEAD")
	policy := `[commit_policy]
scopes = ["cli"]
`
	if err := os.MkdirAll(filepath.Join(fixture.repository, ".ethos"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fixture.repository, ".ethos", "workspace.toml"), []byte(policy), 0o600); err != nil {
		t.Fatal(err)
	}
	writeCommitWithSubjectForTest(t, fixture.repository, "plain", "plain\n", "fix: accept a plain subject")
	writeCommitWithSubjectForTest(t, fixture.repository, "scoped", "scoped\n", "docs(cli): accept a scoped subject")
	writeCommitWithSubjectForTest(t, fixture.repository, "breaking", "breaking\n", "feat(setup)!: accept a breaking subject")

	arguments := []string{
		"commits", "--repository", fixture.repository,
		"--base", base,
		"--email", fixture.email,
		"--allowed-signers", fixture.allowedSigners,
	}
	if _, err := run(arguments); err != nil {
		t.Fatalf("valid range: %v", err)
	}

	invalidBase := gitOutputForTest(t, fixture.repository, "rev-parse", "HEAD")
	writeCommitWithSubjectForTest(t, fixture.repository, "invalid", "invalid\n", "update everything")
	arguments = []string{
		"commits", "--repository", fixture.repository,
		"--base", invalidBase,
		"--email", fixture.email,
		"--allowed-signers", fixture.allowedSigners,
	}
	if _, err := run(arguments); err == nil || !strings.Contains(err.Error(), "subject") {
		t.Fatalf("invalid subject: %v", err)
	}
}

func TestCommitVerificationDoesNotApplyNewPolicyToHistoryBeforeBase(t *testing.T) {
	fixture := newForgeFixture(t)
	writeCommitWithSubjectForTest(t, fixture.repository, "legacy", "legacy\n", "old history")
	base := gitOutputForTest(t, fixture.repository, "rev-parse", "HEAD")
	policy := `[commit_policy]
scopes = ["source-tools"]
`
	writeCommitWithSubjectForTest(t, fixture.repository, ".ethos/workspace.toml", policy, "fix(source-tools): verify only the integration range")
	if err := os.WriteFile(filepath.Join(fixture.repository, ".mailmap"), []byte("untracked checkout metadata\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := run([]string{
		"commits", "--repository", fixture.repository,
		"--base", base,
		"--email", fixture.email,
		"--allowed-signers", fixture.allowedSigners,
	}); err != nil {
		t.Fatalf("legacy history before base blocked the integration range: %v", err)
	}
}

func TestCommitVerificationRejectsMissingOrUnrelatedBase(t *testing.T) {
	fixture := newForgeFixture(t)
	other := newForgeFixture(t)
	for name, base := range map[string]string{
		"missing":   "missing",
		"unrelated": gitOutputForTest(t, other.repository, "rev-parse", "HEAD"),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := run([]string{
				"commits", "--repository", fixture.repository,
				"--base", base,
				"--email", fixture.email,
				"--allowed-signers", fixture.allowedSigners,
			}); err == nil || !strings.Contains(err.Error(), "base") {
				t.Fatalf("base %q: %v", name, err)
			}
		})
	}
}

func TestCommitVerificationUsesTheSelectedRevisionPolicy(t *testing.T) {
	fixture := newForgeFixture(t)
	writeCommitWithSubjectForTest(t, fixture.repository, "selected", "selected\n", "docs(cli): qualify the selected object")
	selected := gitOutputForTest(t, fixture.repository, "rev-parse", "main")
	gitTest(t, fixture.repository, "checkout", "-q", "-b", "other")
	policy := `[commit_policy]
scopes = ["other"]
`
	writeCommitWithSubjectForTest(t, fixture.repository, ".ethos/workspace.toml", policy, "chore: change another branch policy")
	if _, err := run([]string{
		"commits", "--repository", fixture.repository, "--revision", selected,
		"--email", fixture.email, "--allowed-signers", fixture.allowedSigners,
	}); err != nil {
		t.Fatalf("selected revision was checked against another checkout: %v", err)
	}
}

func TestCommitVerificationKeepsPolicyInTheVerifiedObject(t *testing.T) {
	fixture := newForgeFixture(t)
	base := gitOutputForTest(t, fixture.repository, "rev-parse", "HEAD")
	writeCommitWithSubjectForTest(t, fixture.repository, "invalid", "invalid\n", "update everything")
	policy := `[commit_policy]
scopes = ["cli"]
`
	if err := os.WriteFile(filepath.Join(fixture.repository, ".ethos", "workspace.toml"), []byte(policy), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := run([]string{
		"commits", "--repository", fixture.repository, "--base", base,
		"--email", fixture.email, "--allowed-signers", fixture.allowedSigners,
	}); err == nil || !strings.Contains(err.Error(), "subject") {
		t.Fatalf("uncommitted policy replaced the verified policy: %v", err)
	}
}

func TestCommitVerificationRequiresAUsableTrackedPolicy(t *testing.T) {
	fixture := newForgeFixture(t)
	original := "[commit_policy]\nscopes = [\"cli\"]\n"
	for name, entry := range map[string]struct {
		policy string
		want   string
	}{
		"syntax":           {"[commit_policy", "parse commit policy"},
		"replaced grammar": {original + "subject_pattern = '.*'\n", "shared grammar"},
		"empty scopes":     {"[commit_policy]\nscopes = []\n", "scopes"},
		"invalid scope":    {"[commit_policy]\nscopes = ['cli--tools']\n", "scopes"},
		"duplicate scopes": {"[commit_policy]\nscopes = ['cli', 'cli']\n", "scopes"},
		"signing":          {original + "signing_required = true\n", "signing is shared"},
		"format":           {original + "signing_format = \"ssh\"\n", "signing is shared"},
	} {
		t.Run(name, func(t *testing.T) {
			base := gitOutputForTest(t, fixture.repository, "rev-parse", "HEAD")
			writeCommitWithSubjectForTest(t, fixture.repository, ".ethos/workspace.toml", entry.policy, "test: exercise tracked policy admission")
			if _, err := run([]string{
				"commits", "--repository", fixture.repository, "--base", base,
				"--email", fixture.email, "--allowed-signers", fixture.allowedSigners,
			}); err == nil || !strings.Contains(err.Error(), entry.want) {
				t.Fatalf("tracked policy admission = %v, want %s", err, entry.want)
			}
		})
	}
}

func TestCommitVerificationUsesTheSharedPolicyWithoutAWorkspaceTable(t *testing.T) {
	fixture := newForgeFixture(t)
	base := gitOutputForTest(t, fixture.repository, "rev-parse", "HEAD")
	writeCommitWithSubjectForTest(t, fixture.repository, "file", "next\n", "fix: accepted under the shared grammar")
	if _, err := run([]string{
		"commits", "--repository", fixture.repository, "--base", base,
		"--email", fixture.email, "--allowed-signers", fixture.allowedSigners,
	}); err != nil {
		t.Fatalf("shared commit policy refused a conforming commit: %v", err)
	}
	writeCommitWithSubjectForTest(t, fixture.repository, "file", "again\n", "update everything")
	if _, err := run([]string{
		"commits", "--repository", fixture.repository, "--base", base,
		"--email", fixture.email, "--allowed-signers", fixture.allowedSigners,
	}); err == nil || !strings.Contains(err.Error(), "subject") {
		t.Fatalf("shared commit policy admitted a nonconforming subject: %v", err)
	}
}

func TestCommitSubjectPolicyUsesSharedGrammarAndRestrictedScopes(t *testing.T) {
	fixture := newForgeFixture(t)
	base := gitOutputForTest(t, fixture.repository, "rev-parse", "HEAD")
	policy := `[commit_policy]
scopes = ["cli", "source-tools"]
`
	writeCommitWithSubjectForTest(t, fixture.repository, ".ethos/workspace.toml", policy, "fix(cli): accepted\n\nThe body is outside the subject grammar.")
	for _, kind := range []string{"build", "chore", "ci", "docs", "feat", "fix", "perf", "refactor", "revert", "test"} {
		writeCommitWithSubjectForTest(t, fixture.repository, "subject", kind+"\n", kind+"(source-tools)!: accepted")
	}
	if _, err := verifyCommits(fixture.repository, "HEAD", base, fixture.email, fixture.allowedSigners); err != nil {
		t.Fatalf("valid shared subjects: %v", err)
	}
	for _, subject := range []string{"fix(other): rejected", "fix(cli--tools): rejected", "fix(-cli): rejected", "update: rejected", "fix: ", "prefix fix: accepted"} {
		base = gitOutputForTest(t, fixture.repository, "rev-parse", "HEAD")
		writeCommitWithSubjectForTest(t, fixture.repository, "change", subject, subject)
		if _, err := verifyCommits(fixture.repository, "HEAD", base, fixture.email, fixture.allowedSigners); err == nil || !strings.Contains(err.Error(), "subject") {
			t.Fatalf("partial subject %q was not rejected: %v", subject, err)
		}
	}
}

func TestReleaseTagUsesTheSharedSemanticVersionGrammar(t *testing.T) {
	fixture := newForgeFixture(t)
	for _, test := range []struct {
		tag   string
		valid bool
	}{
		{"v1.2.3-rc.1", true},
		{"v1.2.3+build.7", true},
		{"v1.2.3-01", false},
		{"v01.2.3", false},
		{"1.2.3", false},
	} {
		t.Run(test.tag, func(t *testing.T) {
			gitTest(t, fixture.repository, "tag", "-s", "-a", test.tag, "-m", "release "+test.tag)
			t.Cleanup(func() { gitTest(t, fixture.repository, "tag", "-d", test.tag) })
			err := verifyTag(fixture.repository, test.tag, fixture.allowedSigners)
			if (err == nil) != test.valid {
				t.Fatalf("tag %q valid=%t: %v", test.tag, test.valid, err)
			}
			_, err = runTagSetVerification([]string{"--repository", fixture.repository, "--allowed-signers", fixture.allowedSigners})
			if (err == nil) != (test.valid || !strings.HasPrefix(test.tag, "v")) {
				t.Fatalf("tag set containing %q valid=%t: %v", test.tag, test.valid, err)
			}
		})
	}
}

func TestTagVerificationRejectsInvalidShapesAndTrust(t *testing.T) {
	fixture := newForgeFixture(t)
	for name, test := range map[string]struct {
		arguments []string
		want      string
	}{
		"usage":      {[]string{"tag"}, "usage"},
		"malformed":  {[]string{"tag", "--repository", fixture.repository, "--tag", "latest", "--allowed-signers", fixture.allowedSigners}, "malformed"},
		"missing":    {[]string{"tag", "--repository", fixture.repository, "--tag", "v9.9.9", "--allowed-signers", fixture.allowedSigners}, "does not exist"},
		"trust":      {[]string{"tag", "--repository", fixture.repository, "--tag", "v1.2.3", "--allowed-signers", "missing"}, "trust input"},
		"tags usage": {[]string{"tags"}, "usage"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := run(test.arguments); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("invalid tag verification = %v, want %q", err, test.want)
			}
		})
	}
	gitTest(t, fixture.repository, "-c", "tag.gpgsign=false", "tag", "v1.2.4")
	if _, err := run([]string{"tag", "--repository", fixture.repository, "--tag", "v1.2.4", "--allowed-signers", fixture.allowedSigners}); err == nil || !strings.Contains(err.Error(), "annotated") {
		t.Fatalf("lightweight tag: %v", err)
	}
	rogue := newSigningIdentity(t, "rogue@example.invalid")
	if _, err := run([]string{"tag", "--repository", fixture.repository, "--tag", "v1.2.3", "--allowed-signers", rogue.allowedSigners}); err == nil || !strings.Contains(err.Error(), "trusted signature") {
		t.Fatalf("untrusted tag: %v", err)
	}
}

func TestCommitVerificationRejectsUntrustedSignature(t *testing.T) {
	fixture := newForgeFixture(t)
	rogue := newSigningIdentity(t, fixture.email)
	if _, err := run([]string{"commits", "--repository", fixture.repository, "--email", fixture.email, "--allowed-signers", rogue.allowedSigners}); err == nil || !strings.Contains(err.Error(), "trusted signature") {
		t.Fatalf("untrusted commit: %v", err)
	}
}

func TestEmptyTagSetAndUntrustedTagSet(t *testing.T) {
	fixture := newForgeFixture(t)
	gitTest(t, fixture.repository, "tag", "-d", "v1.2.3")
	if _, err := run([]string{"tags", "--repository", fixture.repository, "--allowed-signers", fixture.allowedSigners}); err != nil {
		t.Fatalf("empty tag set: %v", err)
	}
	gitTest(t, fixture.repository, "tag", "-s", "-a", "v1.2.3", "-m", "release")
	rogue := newSigningIdentity(t, fixture.email)
	if _, err := run([]string{"tags", "--repository", fixture.repository, "--allowed-signers", rogue.allowedSigners}); err == nil || !strings.Contains(err.Error(), "trusted signature") {
		t.Fatalf("untrusted tag set: %v", err)
	}
}

func TestProductTagSetIgnoresTagsThatAreNotProductReleases(t *testing.T) {
	fixture := newForgeFixture(t)
	gitTest(t, fixture.repository, "tag", "-s", "-a", "notes-"+strings.Repeat("a", 40), "-m", "other tag")
	if _, err := run([]string{"tags", "--repository", fixture.repository, "--allowed-signers", fixture.allowedSigners}); err != nil {
		t.Fatalf("product tag qualification claimed a tag that is not a release: %v", err)
	}
}
