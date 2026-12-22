// Command forge verifies product Git objects and the branch objects that
// independently selected optional Forge peers expose.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"aigw-cli/internal/terminal"
)

var branchName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*$`)

func main() { os.Exit(execute(os.Args[1:], os.Stdout)) }

// execute renders the result of one invocation as a human frame on stdout.
func execute(arguments []string, stdout io.Writer) int {
	label := "forge"
	if len(arguments) > 0 {
		label += "  " + arguments[0]
	}
	color := false
	if file, ok := stdout.(*os.File); ok {
		color = terminal.ColorEnabled(terminal.Environment(os.Environ()), terminal.Interactive(file))
	}
	renderer := terminal.NewRenderer(stdout, color)
	message, err := run(arguments)
	if err != nil {
		renderer.Title(label, "failed")
		renderer.Section("Problem")
		renderer.Text(err.Error())
		return 1
	}
	renderer.Title(label, "verified")
	renderer.Success(message)
	if renderer.Err() != nil {
		return 1
	}
	return 0
}

func run(arguments []string) (string, error) {
	if len(arguments) == 0 {
		return "", errors.New("usage: forge <commits|subjects|tag|tags|refs>")
	}
	switch arguments[0] {
	case "commits":
		return runCommitVerification(arguments[1:])
	case "tag":
		return runTagVerification(arguments[1:])
	case "tags":
		return runTagSetVerification(arguments[1:])
	case "subjects":
		return runSubjectVerification(arguments[1:])
	case "refs":
		return runRefVerification(arguments[1:])
	default:
		return "", fmt.Errorf("unknown forge command: %s", arguments[0])
	}
}

// parseFlags parses arguments into flags and returns the usage error when the
// arguments or required flags are invalid; the flag package's own message,
// including the listing that -h prints, stays in the frame.
func parseFlags(flags *flag.FlagSet, arguments []string, usage string, valid func() bool) error {
	var listing bytes.Buffer
	flags.SetOutput(&listing)
	err := flags.Parse(arguments)
	if err != nil {
		return fmt.Errorf("%s\n\n%s", usage, strings.TrimSpace(listing.String()))
	}
	if !valid() {
		return errors.New(usage)
	}
	return nil
}

type repeatedFlag []string

func (values *repeatedFlag) String() string { return strings.Join(*values, ",") }
func (values *repeatedFlag) Set(value string) error {
	*values = append(*values, value)
	return nil
}

func runCommitVerification(arguments []string) (string, error) {
	flags := flag.NewFlagSet("forge commits", flag.ContinueOnError)
	repository := flags.String("repository", ".", "Git repository")
	revision := flags.String("revision", "HEAD", "commit revision to verify")
	base := flags.String("base", "", "exclusive base commit of the integration range")
	email := flags.String("email", "", "required author and committer email")
	allowedSigners := flags.String("allowed-signers", "", "SSH allowed signers file")
	if err := parseFlags(flags, arguments, "usage: forge commits --email <email> --allowed-signers <path> [--repository <path>] [--revision <revision>] [--base <commit>]", func() bool { return flags.NArg() == 0 && *email != "" && *allowedSigners != "" }); err != nil {
		return "", err
	}
	count, err := verifyCommits(*repository, *revision, *base, *email, *allowedSigners)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("product commit provenance: %d verified commit(s)", count), nil
}

func runTagVerification(arguments []string) (string, error) {
	flags := flag.NewFlagSet("forge tag", flag.ContinueOnError)
	repository := flags.String("repository", ".", "Git repository")
	tag := flags.String("tag", "", "release tag")
	allowedSigners := flags.String("allowed-signers", "", "SSH allowed signers file")
	if err := parseFlags(flags, arguments, "usage: forge tag --tag <tag> --allowed-signers <path> [--repository <path>]", func() bool { return flags.NArg() == 0 && *tag != "" && *allowedSigners != "" }); err != nil {
		return "", err
	}
	if err := verifyTag(*repository, *tag, *allowedSigners); err != nil {
		return "", err
	}
	return fmt.Sprintf("product release tag signature: verified (%s)", *tag), nil
}

func runTagSetVerification(arguments []string) (string, error) {
	flags := flag.NewFlagSet("forge tags", flag.ContinueOnError)
	repository := flags.String("repository", ".", "Git repository")
	allowedSigners := flags.String("allowed-signers", "", "SSH allowed signers file")
	if err := parseFlags(flags, arguments, "usage: forge tags --allowed-signers <path> [--repository <path>]", func() bool { return flags.NArg() == 0 && *allowedSigners != "" }); err != nil {
		return "", err
	}
	tags, err := gitOutput(*repository, "for-each-ref", "--format=%(refname:short)", "refs/tags/v*", "refs/tags/*/v*")
	if err != nil {
		return "", err
	}
	for tag := range strings.FieldsSeq(tags) {
		if err := verifyTag(*repository, tag, *allowedSigners); err != nil {
			return "", err
		}
	}
	return "product release tag set: verified", nil
}

func runSubjectVerification(arguments []string) (string, error) {
	flags := flag.NewFlagSet("forge subjects", flag.ContinueOnError)
	repository := flags.String("repository", ".", "Git repository")
	revision := flags.String("revision", "HEAD", "commit revision to check")
	base := flags.String("base", "", "exclusive base commit or ref; default AIGW_COMMIT_BASE or the merge base with dev")
	if err := parseFlags(flags, arguments, "usage: forge subjects [--repository <path>] [--revision <revision>] [--base <commit>]", func() bool { return flags.NArg() == 0 }); err != nil {
		return "", err
	}
	count, err := verifyCommitSubjects(*repository, *revision, *base)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("commit subjects: %d checked", count), nil
}

func runRefVerification(arguments []string) (string, error) {
	var expected repeatedFlag
	flags := flag.NewFlagSet("forge refs", flag.ContinueOnError)
	repository := flags.String("repository", ".", "Git repository")
	remote := flags.String("remote", "", "target Git remote")
	flags.Var(&expected, "expect", "branch=OID expected remote object")
	if err := parseFlags(flags, arguments, "usage: forge refs --remote <name> --expect <branch=OID>... [--repository <path>]", func() bool { return flags.NArg() == 0 && *remote != "" && len(expected) > 0 }); err != nil {
		return "", err
	}
	if _, err := gitOutput(*repository, "remote", "get-url", *remote); err != nil {
		return "", fmt.Errorf("publication remote is not configured: %s", *remote)
	}
	wanted, err := parseExpectedTips(expected)
	if err != nil {
		return "", err
	}
	for branch, oid := range wanted {
		if !branchName.MatchString(branch) || strings.Contains(branch, "..") || strings.Contains(branch, "//") {
			return "", fmt.Errorf("expected remote branch is malformed: %s", branch)
		}
		commit, resolveErr := gitOutput(*repository, "rev-parse", "--verify", oid+"^{commit}")
		if resolveErr != nil || commit != oid {
			return "", fmt.Errorf("expected object is not an exact local commit: %s", oid)
		}
		actual, observeErr := remoteReference(*repository, *remote, "refs/heads/"+branch)
		if observeErr != nil {
			return "", observeErr
		}
		if actual != oid {
			return "", fmt.Errorf("remote %s is %s, want %s", branch, actual, oid)
		}
	}
	return fmt.Sprintf("remote branch objects verified: %s (%d ref(s))", *remote, len(wanted)), nil
}

func parseExpectedTips(values []string) (map[string]string, error) {
	result := make(map[string]string, len(values))
	for _, value := range values {
		branch, oid, ok := strings.Cut(value, "=")
		if !ok || branch == "" || oid == "" || result[branch] != "" {
			return nil, errors.New("expected remote tip must be a unique branch=OID value")
		}
		result[branch] = oid
	}
	return result, nil
}
