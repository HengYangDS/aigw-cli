// Package cli composes the AIGW command tree. It builds the App, runs one
// command under the configuration lock, presents help and errors, and groups
// the top-level commands, each implemented by its own subpackage.
package cli

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/adapter/discovery"
	"aigw-cli/internal/app"
	"aigw-cli/internal/app/synchronization"
	"aigw-cli/internal/cli/check"
	clientcli "aigw-cli/internal/cli/client"
	completioncli "aigw-cli/internal/cli/completion"
	"aigw-cli/internal/cli/config"
	credentialcli "aigw-cli/internal/cli/credential"
	"aigw-cli/internal/cli/invocation"
	modelcli "aigw-cli/internal/cli/model"
	providercli "aigw-cli/internal/cli/provider"
	selfcli "aigw-cli/internal/cli/self"
	"aigw-cli/internal/cli/setup"
	"aigw-cli/internal/cli/status"
	synccli "aigw-cli/internal/cli/sync"
	"aigw-cli/internal/cli/use"
	versioncli "aigw-cli/internal/cli/version"
	"aigw-cli/internal/platform"
	"aigw-cli/internal/platform/process"
	"aigw-cli/internal/program"
	"aigw-cli/internal/secret"
	"aigw-cli/internal/store"
	"aigw-cli/internal/terminal"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// App owns the dependencies and presentation state for one AIGW invocation.
type App struct {
	GOOS                  string
	DataDir               string
	Version               string
	Executable            string
	ResolveCredentialPath func() (string, error)
	ResolveProgram        func() (secret.Program, error)
	Files                 secret.Files
	InstallTarget         string
	Host                  discovery.Host
	Config                store.Store
	Secrets               secret.Store
	Providers             secret.DiagnosticCredentialStore
	Env                   []string
	In                    io.Reader
	Out                   io.Writer
	Err                   io.Writer
	Interactive           bool
	// OutputTerminal reports whether Out is an interactive terminal, which the
	// credential command refuses to write a Token to; whoever replaces Out
	// sets it again.
	OutputTerminal bool
	Color          bool
	Runner         process.VerificationRunner
	HTTP           app.HTTPDoer
	Prompt         invocation.Prompter
	Discovery      discovery.Discoverer
	// Clients is the composition root's adapter registry.
	Clients adapter.Registry
	Updater app.Updater
	output  *invocation.Output
	// follows is the running invocation's record of the clients' choices,
	// and followed its report of them.
	follows  *synchronization.Follows
	followed *invocation.FollowedReport
	// stops is the running invocation's record of the clients that its
	// transitions stopped, and stopped its report of them.
	stops   *synchronization.Stops
	stopped *invocation.StopReport
	// adoptions is the running invocation's record of the programs that it
	// adopted, and adopted its report of them.
	adoptions *synchronization.Adoptions
	adopted   *invocation.AdoptionReport
	// readers is the running invocation's record of the retired credential
	// readers its transitions removed, or their previews would remove.
	readers *synchronization.CredentialReaders
}

func (a *App) outputWriter() io.Writer {
	if a.output != nil {
		return a.output
	}
	return a.Out
}

// Renderer uses invocation output while measuring the original terminal writer.
func (a *App) Renderer() *terminal.Renderer {
	return terminal.NewRendererWithWidth(a.outputWriter(), a.Color, terminal.PresentationWidth(a.Out, environmentMap(a.Env)))
}

// beginReports starts the running invocation's reports of what it makes of
// the clients' own choices, the clients that its transition stops (which fail
// the invocation) and the programs that its convergence adopts: its command's
// document carries them, and its human output names each once. The returned
// function ends them.
func (a *App) beginReports() func() {
	a.follows, a.stops, a.adoptions, a.readers = &synchronization.Follows{}, &synchronization.Stops{}, &synchronization.Adoptions{}, &synchronization.CredentialReaders{}
	a.followed = invocation.NewFollowedReport(a.follows)
	a.stopped = invocation.NewStopReport(a.stops, a.Clients.Admission())
	a.adopted = invocation.NewAdoptionReport(a.adoptions, a.Clients.Admission())
	return func() {
		a.follows, a.followed, a.stops, a.stopped, a.adoptions, a.adopted, a.readers = nil, nil, nil, nil, nil, nil, nil
	}
}

// Execute runs one argument vector, serializing mutations and returning any command or output failure.
func Execute(app *App, args []string) error {
	output := &invocation.Output{Writer: app.Out}
	app.output = output
	defer func() { app.output = nil }()
	var unlock func() error
	defer app.beginReports()()
	output.Fields = func() []terminal.DocumentField {
		return slices.Concat(app.followed.Document(), app.adopted.Document(), app.stopped.Document())
	}
	output.Failed = func() bool { return app.stopped.Failed() }
	root := NewRoot(app)
	root.PersistentPreRunE = func(command *cobra.Command, positional []string) error {
		// Cobra normally validates flag relationships after this mutation boundary.
		if err := command.ValidateRequiredFlags(); err != nil {
			return refusedFlag(command, err)
		}
		if err := command.ValidateFlagGroups(); err != nil {
			return refusedFlag(command, err)
		}
		if !requiresConfigurationLock(command) {
			return nil
		}
		locked, err := app.Config.Lock(command.Context())
		if errors.Is(err, store.ErrConfigurationBusy) {
			return invocation.ConfigurationBusy(command, positional, err)
		}
		if err != nil {
			return err
		}
		unlock = locked
		return nil
	}
	root.SetArgs(args)
	command, err := root, unknownSubcommand(root, args)
	if err == nil {
		command, err = root.ExecuteC()
		err = refusal(root, command, args, err)
		// A command that named no follow-up has not said what the
		// invocation followed; its human output ends with it.
		if jsonMode, _ := command.Flags().GetBool("json"); err == nil && !jsonMode && output.Err() == nil {
			app.renderFollowed(output.Started())
			app.adopted.Render(app.continued(output.Started()))
			app.stopped.Render(app.continued(output.Started()))
		}
	}
	if output.Err() != nil && !errors.Is(err, output.Err()) {
		err = errors.Join(err, output.Err())
	}
	err = finishExecution(err, unlock)
	if err != nil && credentialInvocation(args) {
		renderer := terminal.NewRenderer(app.Err, false)
		terminal.RenderCredentialError(renderer, err)
		return terminal.Presented(errors.Join(err, renderer.Err()))
	}
	if err == nil {
		// A command that succeeded while its transition stopped a client
		// fails, after its report and the stop's.
		return app.stopped.Err()
	}
	if output.Err() != nil {
		return err
	}
	jsonMode, _ := command.Flags().GetBool("json")
	// Cobra stops at the flag or word that it refuses, so a --json after it,
	// or at the root, which has no such flag, is read from the arguments.
	jsonMode = jsonMode || terminal.IsUsage(err) && jsonRequested(args)
	if jsonMode && output.Started() {
		return err
	}
	renderer := app.Renderer()
	// A failure names paths against the run's own home and configuration,
	// never the process's.
	at := platform.PathContext{Home: invocation.Home(app.invocationContext().Dependencies), Configuration: app.Config.Path(),
		Rollback: command.CommandPath() == command.Root().Name()+" config rollback"}
	// A command that failed recorded no choice; a report that failed still
	// names what its configuration follows.
	app.followed.Failed()
	// A command that failed reports no stop of its transition.
	app.stopped = nil
	terminal.RenderError(renderer, terminal.LocalFailure(Version, at, invocation.TokenRejection(command, err)), jsonMode)
	if !jsonMode {
		app.followed.Render(renderer)
	}
	return terminal.Presented(errors.Join(err, renderer.Err()))
}

// renderFollowed ends the invocation's human output with what it followed,
// unless the command's own output has said it ahead of its follow-up.
func (a *App) renderFollowed(started bool) {
	a.followed.Render(a.continued(started))
}

// continued is the invocation's renderer, continuing the output that the
// command started, if it started one.
func (a *App) continued(started bool) *terminal.Renderer {
	renderer := a.Renderer()
	if started {
		renderer.Continue()
	}
	return renderer
}

// refusedFlag marks a flag that command refused as a usage error, naming the
// command's help in the refusal as every flag error does.
func refusedFlag(command *cobra.Command, err error) error {
	return terminal.Usage(command.CommandPath(), fmt.Errorf("%w; run `%s --help`", err, command.CommandPath()))
}

// refusal marks an unknown command at the root as a usage error, which Cobra
// returns while it finds the command and before any command runs.
func refusal(root, command *cobra.Command, args []string, err error) error {
	if err == nil {
		return nil
	}
	if _, _, unknown := root.Find(args); unknown != nil {
		return terminal.Usage(root.CommandPath(), err)
	}
	return err
}

// jsonRequested reports that the arguments, up to a "--" that ends the flags,
// ask for --json.
func jsonRequested(args []string) bool {
	for _, arg := range args {
		if arg == "--" {
			return false
		}
		if value, found := strings.CutPrefix(arg, "--json="); found {
			requested, err := strconv.ParseBool(value)
			return err == nil && requested
		}
		if arg == "--json" {
			return true
		}
	}
	return false
}

func finishExecution(commandErr error, unlock func() error) error {
	if unlock == nil {
		return commandErr
	}
	unlockErr := unlock()
	if unlockErr == nil {
		return commandErr
	}
	if commandErr == nil {
		return fmt.Errorf("release config lock: %w", unlockErr)
	}
	return fmt.Errorf("%w; release config lock: %w", commandErr, unlockErr)
}

func credentialInvocation(args []string) bool {
	return len(args) > 0 && args[0] == "credential"
}

func requiresConfigurationLock(command *cobra.Command) bool {
	// Bare aigw is aigw status, which writes nothing; self install writes the
	// program file, never the configuration.
	path := strings.TrimPrefix(command.CommandPath(), command.Root().Name()+" ")
	switch path {
	case "provider rotate":
		return true
	case "setup",
		"model add", "model edit", "model remove", "client enable", "client disable", "client edit",
		"provider add", "provider edit", "provider remove",
		"use", "sync",
		"config rollback", "self update", "self rollback", "self uninstall":
		dryRun, err := command.Flags().GetBool("dry-run")
		return err != nil || !dryRun
	default:
		return false
	}
}

// NewDefault constructs an App from the current platform, environment, configuration, and credential backend,
// operating clients only through the composition root's registry.
func NewDefault(clients adapter.Registry) (*App, error) {
	env := environmentMap(os.Environ())
	paths, err := platform.PathsFor(runtime.GOOS, env)
	if err != nil {
		return nil, err
	}
	host := discovery.Current()
	if err := clients.ValidateHost(host.Platform()); err != nil {
		return nil, err
	}
	executable, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("resolve AIGW executable: %w", err)
	}
	secretStore, err := secret.Select(secret.Selection{
		Backend:    env["AIGW_SECRET_BACKEND"],
		GOOS:       runtime.GOOS,
		Root:       paths.Secrets,
		Executable: executable,
		Getenv:     os.Getenv,
		Environ:    os.Environ,
	})
	if err != nil {
		return nil, err
	}
	diagnosticCredentialStore, err := secret.NewDiagnosticCredentialStore(secretStore)
	if err != nil {
		return nil, err
	}
	app := &App{
		GOOS:           runtime.GOOS,
		DataDir:        paths.Data,
		Version:        Version,
		Executable:     executable,
		InstallTarget:  filepath.Join(paths.InstallDir, paths.InstallName),
		Host:           host.Platform(),
		Config:         store.NewStore(paths.Config, clients.Admission()),
		Secrets:        secretStore,
		Providers:      diagnosticCredentialStore,
		Env:            os.Environ(),
		In:             os.Stdin,
		Out:            os.Stdout,
		Err:            os.Stderr,
		Interactive:    terminal.Interactive(os.Stdin),
		OutputTerminal: terminal.Interactive(os.Stdout),
		Color:          terminal.ColorEnabled(env, terminal.Interactive(os.Stdout)),
		Runner:         process.Runner{},
		HTTP:           &http.Client{},
		Prompt:         terminal.NewPrompter(os.Stdin, os.Stdout, terminal.Accessible(env)),
		Discovery:      adapter.NewDiscoverer(clients, host),
		Clients:        clients,
		Updater:        program.Current(executable),
	}
	app.UseExecutableIdentity(nil, paths.InstallName)
	return app, nil
}

// UseExecutableIdentity binds the App's credential reader to the bytes of its
// Executable. The program is read through files at most once for this App,
// and only when a command first needs the reader.
func (a *App) UseExecutableIdentity(files secret.Files, installName string) {
	executable, dataDir := a.Executable, a.DataDir
	program := sync.OnceValues(func() (secret.Program, error) {
		return secret.ReadProgram(files, executable)
	})
	a.Files, a.ResolveProgram = files, program
	a.ResolveCredentialPath = sync.OnceValues(func() (string, error) {
		current, err := program()
		if err != nil {
			return "", err
		}
		return current.EntrypointPath(dataDir, installName)
	})
}

func environmentMap(values []string) map[string]string {
	out := map[string]string{}
	for _, value := range values {
		key, v, ok := strings.Cut(value, "=")
		if ok {
			out[key] = v
		}
	}
	return out
}

// invocationContext builds the capabilities of one command execution. Its
// Secrets and its Providers are the two views of one availability scope over
// the App's credential stores, in which a command asks each fact of a
// provider's Token or of its balance credentials once, and again after it
// stores or removes that credential itself. NewRoot builds one context for
// the commands of one Execute call, so every command has the scope without
// opening one, and no reading outlives the call. A credential's value is read
// from the store each time.
func (a *App) invocationContext() invocation.Context {
	secrets, providers := secret.ObserveCredentials(a.Secrets, a.Providers)
	return invocation.Context{
		Version: appVersion(a), Executable: a.Executable, InstallTarget: a.InstallTarget,
		ResolveCredentialPath: a.ResolveCredentialPath,
		ResolveProgram:        a.ResolveProgram,
		Files:                 a.Files,
		Host:                  a.Host,
		Env:                   a.Env,
		Config:                a.Config, Secrets: secrets, Providers: providers, Out: a.outputWriter(),
		In:    a.In,
		Color: a.Color, Width: terminal.PresentationWidth(a.Out, environmentMap(a.Env)), Interactive: a.Interactive, OutputTerminal: a.OutputTerminal,
		Runner: a.Runner, HTTP: a.HTTP, Prompt: a.Prompt,
		Discovery: a.Discovery, Clients: a.Clients, Updater: a.Updater,
		Follows: a.follows, Followed: a.followed, Stops: a.stops, Adoptions: a.adoptions, Readers: a.readers,
	}
}

// Version is the product version injected by the release build.
var Version = "0.1.0-dev"

// NewRoot constructs the complete Cobra command tree from its authoritative command metadata.
func NewRoot(app *App) *cobra.Command {
	// One context serves every command of the tree, bare aigw among them.
	runtime := app.invocationContext()
	root := &cobra.Command{
		Use:           "aigw",
		Short:         "Local AI provider, model and client configuration, and diagnostics",
		SilenceUsage:  true,
		SilenceErrors: true,
		// Bare aigw is aigw status, which names `aigw setup` without a
		// configuration; only setup starts the guided first run.
		RunE: func(*cobra.Command, []string) error {
			return status.RunStatus(runtime, false)
		},
	}
	root.SetOut(app.outputWriter())
	root.SetErr(app.Err)
	root.Version = appVersion(app)
	root.InitDefaultHelpFlag()
	if flag := root.Flags().Lookup("help"); flag != nil {
		flag.Usage = "show help"
	}
	root.InitDefaultVersionFlag()
	if flag := root.Flags().Lookup("version"); flag != nil {
		flag.Usage = "show version"
	}
	root.SetHelpFunc(func(command *cobra.Command, _ []string) { renderCommandHelp(app, command) })
	root.SetHelpCommand(&cobra.Command{
		Use: "help [command]", Short: "show command help", Hidden: true,
		RunE: func(help *cobra.Command, args []string) error {
			target, rest, err := help.Root().Find(args)
			if err != nil || target == nil || len(rest) > 0 {
				return fmt.Errorf("unknown help topic %q; run `aigw --help`", strings.Join(args, " "))
			}
			target.InitDefaultHelpFlag()
			return target.Help()
		},
	})
	root.CompletionOptions.DisableDefaultCmd = true
	// The groups follow design.md's command tree; the hidden credential
	// command, which client files run, belongs to none.
	root.AddGroup(
		&cobra.Group{ID: "daily", Title: "Daily"},
		&cobra.Group{ID: "models", Title: "Models"},
		&cobra.Group{ID: "providers", Title: "Providers"},
		&cobra.Group{ID: "clients", Title: "Clients"},
		&cobra.Group{ID: "maintain", Title: "Maintain"},
	)
	for group, commands := range map[string][]*cobra.Command{
		"daily":     {status.NewCommand(runtime), use.NewCommand(runtime), check.NewCommand(runtime)},
		"models":    {modelcli.NewCommand(runtime)},
		"providers": {providercli.NewCommand(runtime)},
		"clients":   {clientcli.NewCommand(runtime)},
		"maintain": {
			setup.NewCommand(runtime), synccli.NewCommand(runtime), config.NewCommand(runtime),
			selfcli.NewCommand(runtime), completioncli.NewCommand(), versioncli.NewCommand(runtime),
		},
	} {
		for _, command := range commands {
			command.GroupID = group
			root.AddCommand(command)
		}
	}
	root.AddCommand(credentialcli.NewCommand(runtime))
	// A flag error names the help of the command that refused the flag, as a
	// flag-group failure does; a command that help does not list, such as the
	// help command, names top-level help. An argument error is a usage error
	// of its command too.
	root.SetFlagErrorFunc(func(command *cobra.Command, err error) error {
		if !command.IsAvailableCommand() {
			command = command.Root()
		}
		return refusedFlag(command, err)
	})
	invocation.MarkUsageErrors(root)
	return root
}

// unknownSubcommand refuses an argument that names no subcommand of a command
// group. Cobra refuses an unknown command only at the root; a nested group
// would show its help and succeed. A subcommand's name after a flag that Find
// could not place stays Cobra's to report.
func unknownSubcommand(root *cobra.Command, args []string) error {
	group, rest, err := root.Find(args)
	if err != nil || group == root || !group.HasSubCommands() || group.Runnable() {
		return nil
	}
	for _, arg := range rest {
		if strings.HasPrefix(arg, "-") {
			continue
		}
		if slices.ContainsFunc(group.Commands(), func(child *cobra.Command) bool { return child.Name() == arg || child.HasAlias(arg) }) {
			return nil
		}
		return terminal.Usage(group.CommandPath(), fmt.Errorf("unknown command %q for %q; run `%s --help`", arg, group.CommandPath(), group.CommandPath()))
	}
	return nil
}

func appVersion(app *App) string {
	if version := strings.TrimSpace(app.Version); version != "" {
		return version
	}
	return Version
}

// startPath is the journey root help begins with. Each label is a command to
// copy, so it stays whole at every width.
func startPath(root string) []terminal.Field {
	return []terminal.Field{
		{Label: root + " setup", Value: "Set up a provider, a client and a model", Command: true},
		{Label: root + " use <client> <provider/model>", Value: "Point a client at a model", Command: true},
		{Label: root + " check", Value: "Check enabled clients (may use quota)", Command: true},
	}
}

func renderCommandHelp(app *App, command *cobra.Command) {
	r := app.Renderer()
	title := "Command help"
	if command.Parent() != nil {
		title = command.CommandPath()
	}
	r.ProductTitle(title)
	if command.Long != "" {
		for line := range strings.SplitSeq(strings.TrimSpace(command.Long), "\n") {
			r.Text(line)
		}
	} else if command.Short != "" {
		r.Text(command.Short)
	}
	if command.Parent() == nil {
		r.Section("Start with one path")
		r.Rows(startPath(command.CommandPath())...)
	}
	r.Section("Usage")
	if command.Runnable() {
		r.Text(command.UseLine())
	}
	if command.HasAvailableSubCommands() {
		r.Text(command.CommandPath() + " [command]")
	}
	if command.Example != "" {
		r.Section("Examples")
		r.Command(command.Example)
	}
	groups := map[string][]*cobra.Command{}
	for _, child := range command.Commands() {
		if !child.IsAvailableCommand() {
			continue
		}
		groups[child.GroupID] = append(groups[child.GroupID], child)
	}
	for _, group := range append(slices.Clone(command.Groups()), &cobra.Group{Title: "Commands"}) {
		if len(groups[group.ID]) == 0 {
			continue
		}
		r.Section(group.Title)
		rows := make([]terminal.Field, 0, len(groups[group.ID]))
		for _, child := range groups[group.ID] {
			rows = append(rows, terminal.Field{Label: child.Name(), Value: child.Short, Command: true})
		}
		r.Rows(rows...)
	}
	// pflag owns the option layout and indents every line by the two-cell section indentation.
	optionWidth := terminal.PresentationWidth(app.Out, environmentMap(app.Env))
	for _, group := range []struct {
		title string
		flags *pflag.FlagSet
	}{
		{title: "Options", flags: command.NonInheritedFlags()},
		{title: "Inherited options", flags: command.InheritedFlags()},
	} {
		if !group.flags.HasAvailableFlags() {
			continue
		}
		r.Section(group.title)
		for line := range strings.SplitSeq(strings.TrimRight(group.flags.FlagUsagesWrapped(optionWidth), "\n"), "\n") {
			r.Text(strings.TrimPrefix(strings.TrimRight(line, " \t"), "  "))
		}
	}
}
