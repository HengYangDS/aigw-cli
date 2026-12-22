package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// integrationBaseRefs are the local and remote-tracking names of the
// integration branch, tried in order: a CI checkout has no local dev ref.
var integrationBaseRefs = []string{"dev", "refs/remotes/origin/dev", "refs/remotes/github/dev"}

// verifyCommitSubjects checks the subjects of the commits in the integration
// range against the shared commit grammar and any declared scope restriction.
// An empty base takes AIGW_COMMIT_BASE when set, else the merge base with the
// first integration ref that resolves.
func verifyCommitSubjects(repository, revision, base string) (int, error) {
	if _, err := gitOutput(repository, "rev-parse", "--is-inside-work-tree"); err != nil {
		return 0, fmt.Errorf("not a Git repository: %s", repository)
	}
	head, err := gitOutput(repository, "rev-parse", "--verify", revision+"^{commit}")
	if err != nil {
		return 0, err
	}
	baseCommit := ""
	if base == "" {
		if base = os.Getenv("AIGW_COMMIT_BASE"); base == "" {
			merged, err := integrationBase(repository, head)
			if err != nil {
				return 0, err
			}
			baseCommit = merged
		}
	}
	if baseCommit == "" {
		baseCommit, err = gitOutput(repository, "rev-parse", "--verify", base+"^{commit}")
		if err != nil {
			return 0, fmt.Errorf("base commit does not exist: %s", base)
		}
	}
	if err := gitRun(repository, "merge-base", "--is-ancestor", baseCommit, head); err != nil {
		return 0, fmt.Errorf("base commit %s is not an ancestor of revision %s", baseCommit, head)
	}
	policy, err := loadCommitSubjectPolicy(repository, head)
	if err != nil {
		return 0, err
	}
	list, err := gitOutput(repository, "rev-list", "--reverse", "--topo-order", baseCommit+".."+head)
	if err != nil {
		return 0, err
	}
	commits := strings.Fields(list)
	for _, commit := range commits {
		subject, err := gitOutput(repository, "show", "-s", "--format=%s", commit)
		if err != nil {
			return 0, err
		}
		if !policy.MatchString(subject) {
			return 0, errors.New("commit " + commit + " subject does not match commit policy: " + subject)
		}
	}
	return len(commits), nil
}

// integrationBase resolves the merge base of head with the first integration
// ref that exists.
func integrationBase(repository, head string) (string, error) {
	var lastErr error
	for _, ref := range integrationBaseRefs {
		if _, err := gitOutput(repository, "rev-parse", "--verify", ref+"^{commit}"); err != nil {
			lastErr = err
			continue
		}
		merged, err := gitOutput(repository, "merge-base", head, ref)
		if err != nil {
			lastErr = err
			continue
		}
		return merged, nil
	}
	return "", fmt.Errorf("cannot resolve integration base dev; pass --base: %w", lastErr)
}
