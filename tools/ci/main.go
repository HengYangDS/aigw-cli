// Command ci owns portable quality execution and CI projection reconciliation.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"aigw-cli/tools/ci/evidence"
	"aigw-cli/tools/ci/projection"
	"aigw-cli/tools/release/construction"
	"aigw-cli/tools/release/identity"

	"github.com/rogpeppe/go-internal/robustio"
)

var qualityCommands = repositoryQualityGraph.commands(nil)

func main() {
	if err := run(os.Args[1:], os.Stdout, systemRunner); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer, runner commandRunner) error {
	if len(args) == 0 {
		return errors.New("usage: ci <project|source|quality|gate|openspec|links|format|check-format|check-go|check-source-size|check-spelling|check-toml|check-markdown|check-secrets|release-age|check-release-age|native|native-tests|native-clients|release-evidence|trust-input>")
	}
	checks := map[string]func(string, commandRunner) error{
		"links": checkLinks, "check-go": checkGo, "check-workflows": checkWorkflows,
		"check-toml": checkTOML, "check-secrets": checkSecrets, "release-age": fillReleaseAge, "check-release-age": checkReleaseAge,
		"check-format":      func(root string, runner commandRunner) error { return formatSource(root, runner, false) },
		"format":            func(root string, runner commandRunner) error { return formatSource(root, runner, true) },
		"check-source-size": checkSourceSize,
		"check-spelling":    checkSpelling,
		"check-markdown":    checkMarkdown,
	}
	if check := checks[args[0]]; check != nil {
		if len(args) != 2 {
			return fmt.Errorf("usage: ci %s <root>", args[0])
		}
		root, err := filepath.Abs(args[1])
		if err != nil {
			return err
		}
		return check(root, runner)
	}
	switch args[0] {
	case "quality", "source", "gate":
		commands, err := qualityGraphCommands(args)
		if err != nil {
			return err
		}
		return runCommands(commands, stdout, runner)
	case "openspec":
		if len(args) != 1 {
			return errors.New("usage: ci openspec")
		}
		return runOpenSpecValidation(stdout, systemOutputRunner)
	case "project":
		flags := flag.NewFlagSet("ci project", flag.ContinueOnError)
		flags.SetOutput(io.Discard)
		check := flags.Bool("check", false, "verify tracked projections without writing")
		root := flags.String("root", ".", "repository root")
		if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 {
			return errors.New("usage: ci project [--check] [--root <path>]")
		}
		return projection.Reconcile(*root, *check)
	case "native":
		return runNative(args[1:], stdout, runner)
	case "native-tests":
		return runNativeTests(args[1:], stdout, runner)
	case "native-clients":
		return runNativeClients(args[1:], stdout, runner)
	case "release-evidence":
		return runReleaseEvidence(args[1:], stdout, systemOutputRunner)
	case "trust-input":
		flags := flag.NewFlagSet("ci trust-input", flag.ContinueOnError)
		flags.SetOutput(io.Discard)
		output := flags.String("output", "", "allowed signers output")
		githubEnvironment := flags.String("github-env", "", "GitHub environment file")
		artifact := flags.Bool("artifact", false, "materialize artifact-signature trust instead of Git source trust")
		if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 || *output == "" || *githubEnvironment == "" {
			return errors.New("usage: ci trust-input [--artifact] --output <path> --github-env <path>")
		}
		variable := "AIGW_RELEASE_ALLOWED_SIGNERS"
		if *artifact {
			variable = "AIGW_RELEASE_ARTIFACT_ALLOWED_SIGNERS"
		}
		return writeTrustInput(*output, *githubEnvironment, variable)
	default:
		return fmt.Errorf("unknown ci command: %s", args[0])
	}
}

type repeatedFlag []string

func (flags *repeatedFlag) String() string { return strings.Join(*flags, ", ") }

func (flags *repeatedFlag) Set(value string) error {
	*flags = append(*flags, value)
	return nil
}

func runReleaseEvidence(arguments []string, output io.Writer, inquiry outputRunner) error {
	const usage = "usage: ci release-evidence --repository <owner/name> --workflow <file> --tag <v...> [--sha <commit>] --job <name>..."
	flags := flag.NewFlagSet("ci release-evidence", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	repository := flags.String("repository", "", "selected GitHub repository")
	workflow := flags.String("workflow", "", "verification workflow filename")
	tag := flags.String("tag", "", "selected release tag")
	sha := flags.String("sha", "", "peeled release commit; defaults to the checkout's commit for the selected tag")
	var jobs repeatedFlag
	flags.Var(&jobs, "job", "required tag workflow job")
	if err := flags.Parse(arguments); err != nil || flags.NArg() != 0 || *repository == "" || *workflow == "" || *tag == "" || len(jobs) == 0 {
		return errors.New(usage)
	}
	if *sha == "" {
		commit, err := resolveTagCommit(*tag, inquiry)
		if err != nil {
			return err
		}
		*sha = commit
	}
	apiBase := os.Getenv("GITHUB_API_URL")
	if apiBase == "" {
		apiBase = "https://api.github.com"
	}
	token := os.Getenv("GH_TOKEN")
	if token == "" {
		token = os.Getenv("GITHUB_TOKEN")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	verifier := evidence.GitHubTagVerifier{APIBase: apiBase, Repository: *repository, Workflow: *workflow, Token: token}
	result, err := verifier.Verify(ctx, *tag, *sha, jobs)
	if err != nil {
		return fmt.Errorf("GitHub release evidence: %w", err)
	}
	if _, err := fmt.Fprintf(output, "GitHub release evidence verified: run %d attempt %d\n", result.RunID, result.Attempt); err != nil {
		return fmt.Errorf("report verified GitHub release evidence: %w", err)
	}
	return nil
}

// resolveTagCommit peels a release tag in the checkout to its commit.
func resolveTagCommit(tag string, inquiry outputRunner) (string, error) {
	output, err := inquiry(command{Name: "git", Args: []string{"rev-parse", "--verify", "--quiet", "refs/tags/" + tag + "^{commit}"}, Timeout: time.Minute})
	commit := strings.TrimSpace(string(output))
	if err != nil || !exactCommit.MatchString(commit) {
		return "", fmt.Errorf("cannot resolve selected release tag %s", tag)
	}
	return commit, nil
}

const nativeUsage = "usage: ci native [--platform <darwin|linux>] [--selection-matrix] [--full-quality] [--protected-file <path>] [-- <release accept-native arguments>] | ci native [--platform <darwin|linux>] [--selection-matrix] --from-env"

func runNative(args []string, stdout io.Writer, runner commandRunner) error {
	request := nativeRequest{}
	separated := false
	if separator := slices.Index(args, "--"); separator >= 0 {
		request.release, args, separated = args[separator+1:], args[:separator], true
	}
	flags := flag.NewFlagSet("ci native", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&request.platform, "platform", runtime.GOOS, "darwin or linux")
	flags.BoolVar(&request.fullQuality, "full-quality", false, "Qualify every repository quality tool on this host before native acceptance")
	flags.StringVar(&request.protectedFile, "protected-file", "", "Qualify denial and no elevation grant for an exact native review resource")
	flags.BoolVar(&request.selectionMatrix, "selection-matrix", false, "Run the quality graph's selection-matrix gate, on a platform where no quality job of the pipeline runs it")
	fromEnvironment := flags.Bool("from-env", false, "Derive the native job from its GitLab inputs")
	session := flags.Bool("secret-service-session", false, "Run the derived job inside its private Secret Service session")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 || !supportedNativePlatform(request.platform) ||
		*session && !*fromEnvironment || *fromEnvironment && (request.fullQuality || request.protectedFile != "" || separated) {
		return errors.New(nativeUsage)
	}
	if request.platform != runtime.GOOS {
		return fmt.Errorf("native acceptance requires %s host, running on %s", request.platform, runtime.GOOS)
	}
	if !*fromEnvironment {
		return runNativeRequest(request, stdout, runner)
	}
	workdir, err := physicalWorkdir()
	if err != nil {
		return err
	}
	host := nativeHost{getenv: os.Getenv, platform: request.platform, workdir: workdir, session: *session, selectionMatrix: request.selectionMatrix, inquiry: systemOutputRunner, attach: runAttached}
	return runNativeJob(host, stdout, runner)
}

// nativeRequest is one native acceptance invocation. Every command inherits
// environment; setup runs before source qualification only.
type nativeRequest struct {
	platform    string
	fullQuality bool
	// selectionMatrix adds the quality graph's selection-matrix gate where the
	// pipeline runs no quality job; the full quality graph already holds it.
	selectionMatrix bool
	protectedFile   string
	release         []string
	environment     []string
	setup           []command
}

func runNativeRequest(request nativeRequest, stdout io.Writer, runner commandRunner) (result error) {
	if request.protectedFile != "" {
		if err := qualifyProtectedResource(request.protectedFile, stdout, systemOutputRunner); err != nil {
			return err
		}
	}
	_, err := identity.ReadProductVersion(".")
	if err != nil {
		return err
	}
	input, err := construction.ParseNativeAcceptance(request.release)
	if err != nil {
		return err
	}
	commands := nativeCommands(request.platform)
	if input.UsesPrebuiltArtifacts() && !request.fullQuality && os.Getenv("AIGW_REFRESH_LOCKS") != "true" {
		commands = nil
	}
	if request.fullQuality {
		if err := validateRepositoryQualityGraph("."); err != nil {
			return err
		}
		commands = append(slices.Clone(qualityCommands), commands[1:]...)
	}
	// The matrix runs between the source check and the coverage run, with the
	// coverage run's isolated environment below.
	matrix := request.selectionMatrix && !request.fullQuality && len(commands) != 0
	if matrix {
		commands = slices.Insert(commands, 1, selectionMatrixCommand)
	}
	if os.Getenv("AIGW_ACCEPTANCE_BASELINE") != "" {
		for index := range commands {
			commands[index].Env = append(commands[index].Env, "AIGW_ACCEPTANCE_BASELINE=")
		}
	}
	if len(commands) != 0 {
		workspace, err := os.MkdirTemp("", "aigw-native-source-*")
		if err != nil {
			return err
		}
		defer func() { result = errors.Join(result, robustio.RemoveAll(workspace)) }()
		isolated := construction.NativeTestEnvironment(workspace, "", "")
		commands[len(commands)-1].Env = isolated
		if matrix {
			commands[1].Env = slices.Clone(isolated)
		}
		commands = append(slices.Clone(request.setup), commands...)
	}
	if input.UsesPrebuiltArtifacts() || input.BaselineTag != "" || os.Getenv("AIGW_ACCEPTANCE_BASELINE") != "" {
		commands = append(commands, command{Name: "go", Args: append([]string{"run", "./tools/release", "accept-native"}, request.release...)})
	}
	for index := range commands {
		commands[index].Env = append(slices.Clone(request.environment), commands[index].Env...)
	}
	return runCommands(commands, stdout, runner)
}

func configuredSourceCommands(root string) ([]command, error) {
	commands, err := configuredQualityCommands(root, nil)
	if err != nil {
		return nil, err
	}
	for _, gate := range repositoryQualityGraph.Gates {
		if gate.SourceOnly {
			commands = append(commands, gate.Command)
		}
	}
	return commands, nil
}

// qualityGraphCommands returns what `ci quality`, `ci source` and `ci gate`
// run from the repository's quality graph, which it validates first.
func qualityGraphCommands(args []string) ([]command, error) {
	switch args[0] {
	case "quality":
		except, err := parseQualityExceptions(args[1:])
		if err != nil {
			return nil, err
		}
		return configuredQualityCommands(".", except)
	case "source":
		if len(args) != 1 {
			return nil, errors.New("usage: ci source")
		}
		return configuredSourceCommands(".")
	default:
		if len(args) != 2 {
			return nil, errors.New("usage: ci gate <gate>")
		}
		if err := validateRepositoryQualityGraph("."); err != nil {
			return nil, err
		}
		gate, err := repositoryQualityGraph.gate(args[1])
		if err != nil {
			return nil, err
		}
		return []command{gate.Command}, nil
	}
}

// parseQualityExceptions reads the gates that `ci quality --except` leaves to
// another runner, such as a proof gate of their own.
func parseQualityExceptions(args []string) ([]string, error) {
	var except []string
	flags := flag.NewFlagSet("ci quality", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Func("except", "a quality gate to leave out; may be repeated", func(id string) error {
		except = append(except, id)
		return nil
	})
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		return nil, errors.New("usage: ci quality [--except <gate>]...")
	}
	return except, nil
}

func configuredQualityCommands(root string, except []string) ([]command, error) {
	if err := validateRepositoryQualityGraph(root); err != nil {
		return nil, err
	}
	commands, err := repositoryQualityGraph.commandsExcept(except)
	if err != nil {
		return nil, err
	}
	base := os.Getenv("AIGW_COMMIT_BASE")
	email := os.Getenv("AIGW_RELEASE_AUTHOR_EMAIL")
	signers := os.Getenv("AIGW_RELEASE_ALLOWED_SIGNERS_FILE")
	if base == "" && email == "" && signers == "" {
		return commands, nil
	}
	var missing []string
	if base == "" {
		missing = append(missing, "AIGW_COMMIT_BASE")
	}
	if email == "" {
		missing = append(missing, "AIGW_RELEASE_AUTHOR_EMAIL")
	}
	if signers == "" {
		missing = append(missing, "AIGW_RELEASE_ALLOWED_SIGNERS_FILE")
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("product provenance verification is missing %s; provide the named CI inputs before running quality", strings.Join(missing, ", "))
	}
	provenance := command{Name: "go", Args: []string{"run", "./tools/forge", "commits", "--base", base, "--email", email, "--allowed-signers", signers}}
	commands = append([]command{provenance}, commands...)
	return commands, nil
}

func writeTrustInput(output, githubEnvironment, variable string) error {
	allowed := os.Getenv(variable)
	if allowed == "" {
		return fmt.Errorf("%s is required", variable)
	}
	if err := os.WriteFile(output, []byte(allowed+"\n"), 0o600); err != nil {
		return fmt.Errorf("write trust input: %w", err)
	}
	return appendGitHubEnvironment(githubEnvironment, variable+"_FILE="+output)
}

func supportedNativePlatform(platform string) bool {
	return platform == "darwin" || platform == "linux"
}

const nativeTestsUsage = "usage: ci native-tests [--junit-output <path>] [--lcov-output <path>]"

// runNativeTests runs this host's one native Go test attempt in native
// acceptance's isolated environment, writing the reports its caller names.
func runNativeTests(args []string, stdout io.Writer, runner commandRunner) (result error) {
	flags := flag.NewFlagSet("ci native-tests", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	junit := flags.String("junit-output", "", "write the attempt's JUnit report at this path")
	lcov := flags.String("lcov-output", "", "write the attempt's LCOV report at this path")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		return errors.New(nativeTestsUsage)
	}
	tests := nativeTestCommand(runtime.GOOS, *junit, *lcov)
	workspace, err := os.MkdirTemp("", "aigw-native-source-*")
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, robustio.RemoveAll(workspace)) }()
	tests.Env = construction.NativeTestEnvironment(workspace, "", "")
	return runCommands([]command{tests}, stdout, runner)
}

func nativeCommands(platform string) []command {
	return []command{
		{Name: "go", Args: []string{"run", "./tools/ci", "check-go", "."}},
		nativeTestCommand(platform, "", ""),
	}
}

// nativeTestCommand is the host's native Go test attempt: every package under
// the race detector and coverage, the native resource tests included. An empty
// junit keeps the report in the coverage evidence folder.
func nativeTestCommand(platform, junit, lcov string) command {
	evidence := filepath.Join("build", "verification", "coverage")
	if junit == "" {
		junit = filepath.Join(evidence, "junit.xml")
	}
	tests := command{Name: "go", Args: []string{"run", "./tools/coverage", "--tags=native_resource_acceptance", "--race"}}
	// The JUnit report names each test that never finished ("No result"), so a
	// test binary that the platform ends without output still shows where it
	// stopped; the workflow retains the folder whatever the outcome.
	tests.Args = append(tests.Args, "--profile-output", filepath.Join(evidence, "profile.out"), "--junit-output", junit)
	if lcov != "" {
		tests.Args = append(tests.Args, "--lcov-output", lcov)
	}
	if platform == "linux" {
		tests.Name = "dbus-run-session"
		tests.Args = append([]string{"--", "env", "AIGW_VERIFY_LOCKED_SECRET_SERVICE=1", "AIGW_SYSTEM_CREDENTIAL_TEST_SCOPE=ephemeral-host", "go"}, tests.Args...)
	}
	return tests
}
