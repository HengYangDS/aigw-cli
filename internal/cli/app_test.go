package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode"

	"aigw-cli/internal/adapter/codex"
	"aigw-cli/internal/clients"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform/process"
	"aigw-cli/internal/secret"
	"aigw-cli/internal/store"
	"aigw-cli/internal/terminal"

	"github.com/charmbracelet/x/ansi"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func configuredApp(t *testing.T) *App {
	t.Helper()
	configStore := store.NewStore(filepath.Join(t.TempDir(), "configuration.toml"), clients.Admission())
	cfg := domain.NewConfig(clients.Admission())
	cfg.Providers["one"] = domain.Provider{Label: "One", Endpoints: domain.Endpoints{Responses: "http://127.0.0.1:1234/v1", Anthropic: "https://one.test"}}
	cfg.Models[domain.NewModelRef("one", "gpt")] = domain.Model{
		Label: "One", Provider: "one", Family: "gpt", ID: "gpt",
		Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolResponses: {}},
	}
	cfg.SetSelectedModel(codex.ID, domain.NewModelRef("one", "gpt"), "")
	if err := configStore.Save(cfg); err != nil {
		t.Fatal(err)
	}
	out := &bytes.Buffer{}
	secretStore := secret.NewMemoryStore()
	diagnostics, err := secret.NewDiagnosticCredentialStore(secretStore)
	if err != nil {
		t.Fatal(err)
	}
	return &App{Clients: clients.Registry(), Config: configStore, Secrets: secretStore, Providers: diagnostics, Out: out, Err: out}
}

func TestNewDefaultBuildsAFunctioningApp(t *testing.T) {
	app, err := NewDefault(clients.Registry())
	if err != nil {
		t.Fatalf("NewDefault(clients.Registry()) error = %v", err)
	}
	if app.GOOS == "" || app.DataDir == "" || app.Version == "" {
		t.Fatalf("NewDefault(clients.Registry()) produced an incomplete app: %#v", app)
	}
	if app.Config.Path() == "" {
		t.Fatal("NewDefault(clients.Registry()) did not wire a config path")
	}
	if filepath.Base(app.Config.Path()) != "aigw.toml" {
		t.Fatalf("NewDefault(clients.Registry()) config path = %q, want aigw.toml", app.Config.Path())
	}
	if app.Secrets == nil || app.Providers == nil || app.Runner == nil || app.HTTP == nil || app.Prompt == nil || app.Discovery == nil || app.Updater == nil {
		t.Fatalf("NewDefault(clients.Registry()) left a required dependency nil: %#v", app)
	}
	if _, ok := app.Runner.(process.Runner); !ok {
		t.Fatalf("NewDefault(clients.Registry()) runner = %T, want process.Runner", app.Runner)
	}
}

// A command that another AIGW command keeps from the configuration says so and
// names its own exact command line to run once that command finishes; the
// step waits on another command, so JSON carries it as guidance.
func TestExecuteReturnsBusyLockErrorWhenAnotherMutationHoldsIt(t *testing.T) {
	configStore := store.NewStore(filepath.Join(t.TempDir(), "configuration.toml"), clients.Admission())
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	unlock, err := configStore.Lock(ctx)
	if err != nil {
		t.Fatalf("acquire external lock: %v", err)
	}
	t.Cleanup(func() {
		if err := unlock(); err != nil {
			t.Error(err)
		}
	})

	out := &bytes.Buffer{}
	app := &App{Clients: clients.Registry(), Config: configStore, Out: out, Err: &bytes.Buffer{}}
	err = Execute(app, []string{"provider", "add", "dmx", "--endpoint", "anthropic=https://example.test", "--token-stdin", "--json"})
	if !errors.Is(err, store.ErrConfigurationBusy) {
		t.Fatalf("Execute() error = %v, want a busy-lock error", err)
	}
	var failure struct {
		Error      string `json:"error"`
		Impact     string `json:"impact"`
		NextAction string `json:"next_action"`
		NextDetail string `json:"next_detail"`
	}
	if err := json.Unmarshal(out.Bytes(), &failure); err != nil {
		t.Fatalf("busy-lock failure is not one JSON document: %v\n%s", err, out.String())
	}
	want := "After the other aigw command finishes, rerun `aigw provider add dmx --endpoint anthropic=https://example.test --json --token-stdin`."
	if failure.Error != "Another AIGW command holds the configuration" || failure.Impact != "This command changed nothing." ||
		failure.NextAction != "" || failure.NextDetail != want {
		t.Fatalf("busy-lock failure = %+v", failure)
	}
}

type failingWriter struct{ err error }

func (writer failingWriter) Write([]byte) (int, error) { return 0, writer.err }

func TestExecuteCredentialFailureStaysMachineReadable(t *testing.T) {
	app := configuredApp(t)
	var stdout, stderr bytes.Buffer
	app.Out = &stdout
	app.Err = &stderr
	err := Execute(app, []string{"credential", "unsupported"})
	if err == nil || !strings.Contains(stderr.String(), "aigw sync") || stdout.Len() != 0 {
		t.Fatalf("error=%v stderr=%q", err, stderr.String())
	}
}

func TestExecuteCredentialFailurePreservesDiagnosticWriteError(t *testing.T) {
	app := configuredApp(t)
	writeErr := errors.New("diagnostic writer failed")
	app.Err = failingWriter{err: writeErr}
	if err := Execute(app, []string{"credential", "unsupported"}); !errors.Is(err, writeErr) {
		t.Fatalf("credential diagnostic lost write failure: %v", err)
	}
}

func TestExecuteCredentialStaleProjectionExplainsRecovery(t *testing.T) {
	app := configuredApp(t)
	cfg, err := app.Config.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.SetClientActivation(codex.ID, true, "/opt/codex", nil)
	if err := app.Config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	app.Out = &stdout
	app.Err = &stderr
	err = Execute(app, []string{"credential", codex.ID, "stale-projection"})
	if err == nil || stdout.Len() != 0 {
		t.Fatalf("error=%v stdout=%q", err, app.Out)
	}
	for _, expected := range []string{"no longer matches", "aigw sync", "reload"} {
		if !strings.Contains(stderr.String(), expected) {
			t.Fatalf("credential diagnostic lacks %q: %q", expected, stderr.String())
		}
	}
}

func TestExecuteReturnsRendererFailureAfterSuccessfulCommand(t *testing.T) {
	want := errors.New("output unavailable")
	app := configuredApp(t)
	app.Out = failingWriter{err: want}
	app.Err = io.Discard
	if err := Execute(app, []string{"status"}); err == nil || !errors.Is(err, want) {
		t.Fatalf("renderer error = %v", err)
	}
}

func TestFinishExecutionPreservesCommandAndUnlockFailures(t *testing.T) {
	commandErr := errors.New("command failed")
	unlockErr := errors.New("unlock failed")
	if err := finishExecution(commandErr, func() error { return unlockErr }); err == nil || !errors.Is(err, commandErr) || !strings.Contains(err.Error(), "release config lock") {
		t.Fatalf("combined error = %v", err)
	}
	if err := finishExecution(nil, func() error { return unlockErr }); err == nil || !errors.Is(err, unlockErr) {
		t.Fatalf("unlock error = %v", err)
	}
	if err := finishExecution(commandErr, nil); !errors.Is(err, commandErr) {
		t.Fatalf("command error = %v", err)
	}
}

func TestExecuteReturnsConfigurationLoadFailure(t *testing.T) {
	out := new(bytes.Buffer)
	app := &App{Clients: clients.Registry(), Config: store.NewStore(t.TempDir(), clients.Admission()), Out: out, Err: out}
	if err := Execute(app, nil); err == nil {
		t.Fatal("expected configuration load error")
	}
}

func TestGroupedHelpUsesDeclaredOrderAndTitles(t *testing.T) {
	out := new(bytes.Buffer)
	app := &App{Clients: clients.Registry(), Out: out, Err: out}
	command := &cobra.Command{Use: "workflow"}
	command.AddGroup(
		&cobra.Group{ID: "second", Title: "Prepare the workspace"},
		&cobra.Group{ID: "first", Title: "Run the application"},
	)
	command.AddCommand(
		&cobra.Command{Use: "launch", Short: "Run the chosen service", GroupID: "first", Run: func(*cobra.Command, []string) {}},
		&cobra.Command{Use: "prepare", Short: "Connect the chosen account", GroupID: "second", Run: func(*cobra.Command, []string) {}},
		&cobra.Command{Use: "inspect", Short: "Inspect without changing state", Run: func(*cobra.Command, []string) {}},
	)

	renderCommandHelp(app, command)
	remaining := out.String()
	for _, want := range []string{"Prepare the workspace", "prepare", "Connect the chosen account", "Run the application", "launch", "Run the chosen service", "Commands", "inspect", "Inspect without changing state"} {
		_, after, found := strings.Cut(remaining, want)
		if !found {
			t.Fatalf("help does not project declared group sequence at %q:\n%s", want, out.String())
		}
		remaining = after
	}
}

// TestTheCommandTreeIsTheDesignedOne pins design.md's command tree: twelve
// top-level commands and thirty-two leaves, besides the hidden credential
// command that client files run.
func TestTheCommandTreeIsTheDesignedOne(t *testing.T) {
	root := NewRoot(&App{Clients: clients.Registry()})
	var top, leaves []string
	var walk func(*cobra.Command)
	walk = func(command *cobra.Command) {
		for _, child := range command.Commands() {
			if !child.IsAvailableCommand() {
				continue
			}
			path := strings.TrimPrefix(child.CommandPath(), "aigw ")
			if command == root {
				top = append(top, path)
			}
			if child.HasAvailableSubCommands() {
				walk(child)
				continue
			}
			leaves = append(leaves, path)
		}
	}
	walk(root)
	wantTop := []string{"check", "client", "completion", "config", "model", "provider", "self", "setup", "status", "sync", "use", "version"}
	wantLeaves := []string{
		"check",
		"client disable", "client edit", "client enable", "client list",
		"completion",
		"config export", "config path", "config rollback",
		"model add", "model edit", "model list", "model remove", "model search", "model show",
		"provider add", "provider balance", "provider edit", "provider list", "provider remove", "provider rotate", "provider show",
		"self install", "self rollback", "self status", "self uninstall", "self update",
		"setup", "status", "sync", "use", "version",
	}
	if !slices.Equal(top, wantTop) || !slices.Equal(leaves, wantLeaves) {
		t.Fatalf("top-level commands %q (%d), leaves %q (%d)", top, len(top), leaves, len(leaves))
	}
	if len(wantTop) != 12 || len(wantLeaves) != 32 {
		t.Fatalf("the designed tree has %d top-level commands and %d leaves", len(wantTop), len(wantLeaves))
	}
	if credential, _, err := root.Find([]string{"credential"}); err != nil || credential == root || !credential.Hidden {
		t.Fatalf("the credential command = %v, %v", credential, err)
	}
}

func TestRootHelpPresentsTheOrderedUserJourney(t *testing.T) {
	out := new(bytes.Buffer)
	app := &App{Clients: clients.Registry(), Out: out, Err: out}
	if err := Execute(app, []string{"--help"}); err != nil {
		t.Fatal(err)
	}
	remaining := out.String()
	for _, want := range []string{
		"Start with one path",
		"aigw setup", "Set up a provider, a client and a model",
		"aigw use <client> <provider/model>", "Point a client at a model",
		"aigw check", "Check enabled clients (may use quota)",
		"Usage", "aigw [command]",
		"Daily", "check", "status", "use",
		"Models", "model",
		"Providers", "provider",
		"Clients", "client",
		"Maintain", "completion", "config", "self", "setup", "sync", "version",
		"Options", "show help", "show version",
	} {
		_, after, found := strings.Cut(remaining, want)
		if !found {
			t.Fatalf("help journey is missing or misorders %q:\n%s", want, out.String())
		}
		remaining = after
	}
}

func TestRootHelpSeparatesCommandsFromDescriptions(t *testing.T) {
	nativeName := NewRoot(&App{Clients: clients.Registry()}).Name()
	for _, test := range []struct {
		name  string
		width int
		color bool
	}{
		{nativeName, 32, false}, {nativeName, 32, true},
		{nativeName, 80, false}, {nativeName, 80, true},
		{nativeName, 120, false}, {nativeName, 120, true},
		{"gateway", 32, false}, {"gateway", 32, true},
		{"gateway", 80, false}, {"gateway", 80, true},
		{"gateway", 120, false}, {"gateway", 120, true},
	} {
		var out bytes.Buffer
		app := &App{Clients: clients.Registry(), Out: &out, Err: &out, Color: test.color, Env: []string{"COLUMNS=" + strconv.Itoa(test.width)}}
		command := NewRoot(app)
		command.Use = test.name
		renderCommandHelp(app, command)
		_, help, found := strings.Cut(ansi.Strip(out.String()), "Start with one path\n")
		if !found {
			t.Fatal("root help omitted the starting journey")
		}
		help, _, _ = strings.Cut(help, "\nUsage")
		semanticHelp := strings.Join(strings.Fields(help), " ")
		column := -1
		for _, row := range [][2]string{
			{command.Name() + " setup", "Set up a provider, a client and a model"},
			{command.Name() + " use <client> <provider/model>", "Point a client at a model"},
			{command.Name() + " check", "Check enabled clients (may use quota)"},
		} {
			if !strings.Contains(semanticHelp, row[0]) || !strings.Contains(semanticHelp, row[1]) {
				t.Fatalf("width=%d color=%t lost command or description %q:\n%s", test.width, test.color, row, help)
			}
			for line := range strings.SplitSeq(help, "\n") {
				if prefix, _, present := strings.Cut(line, row[1]); present && test.width >= 80 {
					position := terminal.DisplayWidth(prefix)
					if column >= 0 && position != column {
						t.Fatalf("descriptions use different display columns %d/%d:\n%s", column, position, help)
					}
					column = position
				}
			}
		}
		if longest := terminal.DisplayWidth(command.Name() + " use <client> <provider/model>"); test.width >= 80 && column < 2+longest+2 {
			t.Fatalf("width=%d descriptions start at column %d, less than two cells after the longest command:\n%s", test.width, column, help)
		}
		if strings.Contains(help, "#") {
			t.Fatalf("help embeds explanations as executable shell comments: %q", help)
		}
	}
}

func TestPublicCommandTreeCarriesOneCoherentMetadataContract(t *testing.T) {
	root := NewRoot(&App{Clients: clients.Registry(), Out: io.Discard, Err: io.Discard})
	identifier := regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	paths := make(map[string]struct{})

	var inspect func(*cobra.Command)
	inspect = func(command *cobra.Command) {
		if command.Hidden {
			return
		}
		path := command.CommandPath()
		if _, duplicate := paths[path]; duplicate {
			t.Fatalf("duplicate public command path %q", path)
		}
		paths[path] = struct{}{}
		if !identifier.MatchString(command.Name()) {
			t.Errorf("command %q has a non-canonical name", path)
		}
		if command != root {
			summary := strings.TrimSpace(command.Short)
			if summary == "" || !unicode.IsUpper([]rune(summary)[0]) {
				t.Errorf("command %q summary = %q, want a concise sentence beginning with an uppercase letter", path, command.Short)
			}
		}
		command.NonInheritedFlags().VisitAll(func(flag *pflag.Flag) {
			if flag.Hidden {
				return
			}
			if !identifier.MatchString(flag.Name) || strings.TrimSpace(flag.Usage) == "" {
				t.Errorf("command %q option --%s lacks canonical source-owned metadata", path, flag.Name)
			}
		})
		for _, child := range command.Commands() {
			inspect(child)
		}
	}
	inspect(root)
}

func TestPublicCommandHelpFitsDeclaredTerminalWidths(t *testing.T) {
	// Start-path commands and examples keep their logical line instead; the
	// terminal soft-wraps them (see TestRootHelpKeepsStartCommandsWhole and
	// TestCommandHelpIncludesNativeFlagMetadataAndExamples).
	copyable := map[string]bool{}
	for _, field := range startPath("aigw") {
		copyable[field.Label] = true
	}
	for _, width := range []int{24, 48, 80, 120} {
		for _, color := range []bool{false, true} {
			var out bytes.Buffer
			app := &App{Clients: clients.Registry(), Out: &out, Err: &out, Color: color, Env: []string{"COLUMNS=" + strconv.Itoa(width)}}
			var visit func(*cobra.Command)
			visit = func(command *cobra.Command) {
				out.Reset()
				renderCommandHelp(app, command)
				var reference bytes.Buffer
				renderCommandHelp(&App{Clients: clients.Registry(), Out: &reference, Err: io.Discard}, command)
				actual := strings.ReplaceAll(ansi.Strip(out.String()), "─", "")
				original := strings.ReplaceAll(reference.String(), "─", "")
				if strings.Join(strings.Fields(actual), "") != strings.Join(strings.Fields(original), "") {
					t.Fatalf("%s width=%d color=%t changed help content", command.CommandPath(), width, color)
				}
				for line := range strings.SplitSeq(out.String(), "\n") {
					text := strings.TrimSpace(ansi.Strip(line))
					example := command.Example != "" && slices.Contains(strings.Split(command.Example, "\n"), text)
					if got := terminal.DisplayWidth(line); got > width && !copyable[text] && !example {
						t.Fatalf("%s width=%d color=%t overflow=%d: %q", command.CommandPath(), width, color, got, line)
					}
				}
				for _, child := range command.Commands() {
					if !child.Hidden {
						visit(child)
					}
				}
			}
			visit(NewRoot(app))
		}
	}
}

func TestCriticalCommandHelpUsesEnglishGuidance(t *testing.T) {
	out := new(bytes.Buffer)
	app := &App{Clients: clients.Registry(), Out: out, Err: out}
	cases := []struct {
		args []string
		want []string
	}{
		{args: []string{"setup", "--help"}, want: []string{"With --from, a provider whose Token to read", "With --from, read the one --provider's Token from standard input"}},
		{args: []string{"check", "--help"}, want: []string{"Check the enabled clients, or the named ones, enabled or not; <client> is claude, claude-desktop, codex, or hermes", "one bounded inference request, which may use quota", "client runs a real client session", "How far to check: local, endpoint, model or client (default model)", "Show every local check, and a client's own report of a failed session"}},
		{args: []string{"completion", "--help"}, want: []string{"Generate shell completion"}},
		{args: []string{"self", "update", "--help"}, want: []string{"Replace only a portable AIGW program", "Homebrew upgrades a program that it installed", "Client settings and Tokens do not change"}},
		{args: []string{"self", "uninstall", "--help"}, want: []string{"Remove AIGW's settings from the client files", "Providers, models and stored Tokens stay", "Homebrew removes a program that it installed"}},
	}
	for _, tc := range cases {
		out.Reset()
		if err := Execute(app, tc.args); err != nil {
			t.Fatalf("%v: %v", tc.args, err)
		}
		help := strings.Join(strings.Fields(out.String()), " ")
		for _, want := range tc.want {
			if !strings.Contains(help, want) {
				t.Fatalf("%v help missing %q:\n%s", tc.args, want, help)
			}
		}
	}
}

func TestCommandHelpLeavesConfigurationStorageAbsent(t *testing.T) {
	var visit func(*cobra.Command, []string)
	visit = func(command *cobra.Command, path []string) {
		t.Run(command.CommandPath(), func(t *testing.T) {
			configRoot := filepath.Join(t.TempDir(), "configuration")
			var output bytes.Buffer
			app := &App{Clients: clients.Registry(),
				Config: store.NewStore(filepath.Join(configRoot, "aigw.toml"), clients.Admission()),
				Out:    &output,
				Err:    io.Discard,
			}
			if err := Execute(app, append(append([]string{}, path...), "--help")); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(configRoot); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("help created configuration storage: %v", err)
			}
			text := strings.Join(strings.Fields(output.String()), " ")
			if command.Runnable() && !strings.Contains(text, command.UseLine()) {
				t.Fatalf("help omitted runnable usage %q:\n%s", command.UseLine(), &output)
			}
			if command.HasAvailableSubCommands() && !strings.Contains(text, command.CommandPath()+" [command]") {
				t.Fatalf("help omitted subcommand usage for %s:\n%s", command.CommandPath(), &output)
			}
			command.InitDefaultHelpFlag()
			for _, flags := range []*pflag.FlagSet{command.NonInheritedFlags(), command.InheritedFlags()} {
				if !strings.Contains(text, strings.Join(strings.Fields(flags.FlagUsages()), " ")) {
					t.Fatalf("help omitted source-owned options:\n%s", &output)
				}
			}
		})
		for _, child := range command.Commands() {
			visit(child, append(append([]string{}, path...), child.Name()))
		}
	}
	visit(NewRoot(&App{Clients: clients.Registry(), Out: io.Discard, Err: io.Discard}), nil)
}

// jsonRequested follows the last valid --json setting before "--", so a later
// explicit false wins over an earlier true, and a flag after "--" is not one.
func TestJSONRequestedFollowsTheLastSettingBeforeTheSeparator(t *testing.T) {
	for _, test := range []struct {
		args []string
		want bool
	}{
		{args: nil, want: false},
		{args: []string{"--json"}, want: true},
		{args: []string{"--json=false"}, want: false},
		{args: []string{"--json=true"}, want: true},
		{args: []string{"--json=notabool"}, want: false},
		{args: []string{"--json", "--json=false"}, want: false},
		{args: []string{"--json=false", "--json"}, want: true},
		{args: []string{"--json=false", "--json=notabool"}, want: false},
		{args: []string{"--json", "--", "--json=false"}, want: true},
		{args: []string{"--", "--json"}, want: false},
		{args: []string{"check", "--json=false", "--model", "one/gpt"}, want: false},
	} {
		if got := jsonRequested(test.args); got != test.want {
			t.Errorf("jsonRequested(%q) = %v; want %v", test.args, got, test.want)
		}
	}
}
