//go:build client_acceptance

package main

import (
	"aigw-cli/internal/adapter/claude"
	"aigw-cli/internal/adapter/codex"
	"aigw-cli/internal/adapter/hermes"
	"aigw-cli/internal/clients"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform/process"
	"aigw-cli/internal/secret"
	"aigw-cli/internal/store"
	"aigw-cli/tools/release/construction"
	"aigw-cli/tools/release/identity"
	"bytes"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func TestNativeClientInputs(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "program")
	if err := os.WriteFile(file, []byte("program"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name      string
		path      string
		directory bool
		valid     bool
	}{
		{"missing", "", false, false},
		{"relative", "program", false, false},
		{"absent", filepath.Join(root, "absent"), false, false},
		{"directory as executable", root, false, false},
		{"explicit file", file, false, true},
		{"file as directory", file, true, false},
		{"explicit directory", root, true, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("AIGW_ACCEPTANCE_CODEX", test.path)
			_, err := requiredClientInput("AIGW_ACCEPTANCE_CODEX", test.directory)
			if (err == nil) != test.valid {
				t.Fatalf("valid=%t, error=%v", test.valid, err)
			}
		})
	}
	t.Run("isolated client capabilities", func(t *testing.T) {
		journey := &journeyFixture{
			testing: t, root: root, manifest: filepath.Join(root, "team.toml"),
			endpoint: "http://127.0.0.1:1/v1", firstProgramSchema: domain.ConfigVersion,
		}
		team := readFile(t, filepath.Join("..", "..", "manifests", "team.toml"))
		manifest, err := store.ParseTeamFile(team, clients.Admission())
		if err != nil {
			t.Fatal(err)
		}
		manifest.Recommendations = map[string]domain.ClientRecommendation{codex.ID: manifest.Recommendations[codex.ID]}
		if err := journey.prepareNativeClient(codex.ID, file, team); err != nil {
			t.Fatal(err)
		}
		environment := environmentValues(journey.environment)
		temporary := environment["TMPDIR"]
		if filepath.Dir(temporary) != root || temporary == filepath.Join(root, "home") {
			t.Fatal("native client temporary directory must be owned alongside, not above, its home")
		}
		for _, key := range []string{"TMP", "TEMP"} {
			if environment[key] != temporary {
				t.Fatalf("native client %s does not share its owned temporary directory", key)
			}
		}
		if info, err := os.Stat(temporary); err != nil || !info.IsDir() {
			t.Fatal("native client temporary directory is unavailable")
		}
		journey.requireNativePreferences(codex.ID)
		prepared, err := store.ParseTeamFile(readFile(t, journey.manifest), clients.Admission())
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(prepared.Models, manifest.Models) || !reflect.DeepEqual(prepared.Recommendations, manifest.Recommendations) {
			t.Fatal("native preparation substituted its own route or model for the supplied recommendation")
		}
	})
	t.Run("hermes-offline-version-preflight", testHermesNativeClientInputs)
	t.Run("hermes-session-identifier", testHermesSessionIdentifier)
}

func TestNativeClientJourney(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	version, err := identity.ReadProductVersion(root)
	if err != nil {
		t.Fatal(err)
	}
	team := readFile(t, filepath.Join(root, "manifests", "team.toml"))
	manifest, err := store.ParseTeamFile(team, clients.Admission())
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.Recommendations) != len(clients.Admission().IDs()) {
		t.Fatal("team manifest must recommend one route for every admitted client")
	}
	candidate, archive, checksums := nativeReleaseCandidate(t, root, version)
	baseline := requireNativeLifecycleBaseline(t, func() string { return buildNativeProgram(t, root, "0.0.0") })
	for _, path := range []string{candidate, archive, checksums} {
		t.Logf("artifact %s sha256=%x", filepath.Base(path), sha256.Sum256(readFile(t, path)))
	}
	plan := nativeClientJourneyPlan{
		version: version, team: team, manifest: manifest,
		baseline: baseline, candidate: candidate, archive: archive, checksums: checksums,
		publishedBaseline: os.Getenv("AIGW_ACCEPTANCE_BASELINE") != "",
	}
	for _, client := range construction.NativeAcceptanceClients(runtime.GOOS) {
		t.Run(client, func(t *testing.T) { plan.run(t, client) })
	}
	if slices.Contains(construction.NativeAcceptanceClients(runtime.GOOS), claude.ID) {
		t.Run("claude-auxiliary-model", plan.runClaudeAuxiliaryModel)
	}
	if slices.Contains(construction.NativeAcceptanceClients(runtime.GOOS), hermes.ID) {
		t.Run("hermes-auxiliary-model", plan.runHermesAuxiliaryModel)
	}
	t.Run("codex-general-routes", plan.runCodexGeneralModels)
	t.Run("codex-tool-loop", plan.runCodexToolLoop)
	t.Run("codex-relative-catalog", plan.runCodexRelativeCatalog)
	t.Run("codex-connection-retries", plan.runCodexConnectionRetries)
}

// nativeClientJourneyPlan holds the inputs of the native client journeys.
// publishedBaseline says that the baseline is a published predecessor rather
// than a source build of this tree.
type nativeClientJourneyPlan struct {
	version                                 string
	team                                    []byte
	manifest                                domain.Config
	baseline, candidate, archive, checksums string
	publishedBaseline                       bool
}

func (p nativeClientJourneyPlan) run(t *testing.T, client string) {
	t.Helper()
	executable, err := requiredClientInput("AIGW_ACCEPTANCE_"+strings.ToUpper(client), false)
	if err != nil {
		t.Fatal(err)
	}
	selection := p.manifest.Recommendations[client].Primary
	route := p.manifest.Models[selection.Model]
	const token = "native-real-client-token"
	var completions atomic.Int64
	protocol := selection.Protocol
	if protocol == "" {
		spec, _ := clients.Admission().Spec(client)
		protocol = spec.EndpointProtocols[0]
	}
	if client == hermes.ID {
		p.requireDeclaredWindowSource(t, route.Provider)
	}
	server, hermesSession := newNativeClientServer(t, client, protocol, route.ID, p.auxiliaryModelID(t, client, selection.Model, protocol), token, &completions)
	journey := newNativeJourney(t, p.baseline, server.URL+"/v1", false)
	if client == hermes.ID && !p.publishedBaseline {
		journey.run("self", "update", "--archive", p.archive, "--checksums", p.checksums)
		journey.requireVersion(p.version)
		journey.requireProgramBytes(p.candidate)
	}
	if err := journey.prepareNativeClient(client, executable, p.team); err != nil {
		t.Fatal(err)
	}
	journey.setEnvironment(secret.EnvironmentKey(route.Provider), token)
	journey.run("setup", "--from", p.baselineManifest(journey))
	journey.enableNativeClient(client, executable)
	retainedCredential := journey.retainedCredential(client)
	before := journey.preserveClientFiles(client)
	steps := p.clientLifecycle(journey, client)
	hermesSessionItems := 0
	hermesSessionID := ""
	continueClient := func() {
		if hermesSession != nil {
			hermesSessionItems, hermesSessionID = journey.requireHermesContinuedTurn(hermesSession, &completions, hermesSessionItems, hermesSessionID)
		}
	}
	for _, step := range steps {
		if !t.Run(step.name, func(t *testing.T) {
			journey.testing = t
			journey.enterStep(step, p.candidate)
			configurationBefore := readFile(t, journey.config)
			replacement := step.args[0] == "self" && step.args[1] == "update"
			if replacement && step.program == p.candidate {
				journey.synchronizeWithCandidate(p.candidate, client, token, configurationBefore, retainedCredential)
			}
			projectedCredential := journey.retainedCredential(client)
			journey.run(step.args...)
			if !bytes.Equal(readFile(t, journey.config), configurationBefore) {
				t.Fatal("lifecycle operation changed the retained client configuration")
			}
			journey.requireVersion(step.version)
			journey.requireProgramBytes(step.program)
			journey.requireCredential(retainedCredential, token)
			journey.requireCredential(projectedCredential, token)
			if replacement {
				journey.requireReplacementServes(p.candidate, client, token, configurationBefore, projectedCredential, &completions)
			}
			continueClient()
			if step.synchronize {
				// The candidate first judges the client files that the
				// baseline wrote, after the schema edits that it asks for.
				journey.crossSchema(p.candidate)
				journey.synchronizeWithCandidate(p.candidate, client, token, readFile(t, journey.config), retainedCredential)
			}
			count := completions.Load()
			journey.runWith(journey.configurationReader(p.candidate), "check", client, "--depth", "client")
			journey.requireNativePreferences(client)
			if completions.Load() <= count {
				t.Fatal("client returned without an authenticated streaming request")
			}
			if err := before(); err != nil {
				t.Fatal(err)
			}
		}) {
			return
		}
	}
	journey.testing = t
	if client == hermes.ID {
		p.requireHermesDeclaredWindows(journey, &completions)
	}
	journey.requireNativeForwarding(client, token, server, continueClient)
	journey.verifyNativeConfigEditing(client, executable)
	// The client moves to a provider with another ID, which then serves it,
	// and the provider that it left is removed.
	const renamedAccount = "renamed-client-account"
	journey.setEnvironment(secret.EnvironmentKey(renamedAccount), token)
	journey.replaceProvider(route.Provider, renamedAccount, "")
	count := completions.Load()
	journey.run("check", "--depth", "client")
	if completions.Load() <= count {
		t.Fatal("bulk verification did not invoke the enabled native client")
	}
	checkpoint, err := store.NewStore(journey.config, clients.Admission()).LoadVerifiedCheckpoint()
	if err != nil || len(checkpoint.Clients) != 1 || checkpoint.Clients[0] != (store.VerifiedClient{Client: client, Depth: "client"}) {
		t.Fatalf("single-client checkpoint = %v: %v", checkpoint.Clients, err)
	}
	journey.environment = environmentWithout(journey.environment, secret.EnvironmentKey(route.Provider))
	journey.run("provider", "remove", route.Provider)
	journey.requireExternalCredentialClient(client, executable, renamedAccount, completions.Load)
	journey.uninstallWithAndRequireInstallationRemoved(p.candidate)
	journey.requireNativePreferences(client)
	if err := before(); err != nil {
		t.Fatal(err)
	}
}

// synchronizeWithCandidate runs the candidate's sync while it is not the
// installed program: before a step installs it, and before the candidate first
// judges client files that an earlier program wrote. The sync keeps the
// retained configuration and both credential commands.
func (j *journeyFixture) synchronizeWithCandidate(candidate, client, token string, configurationBefore []byte, retained process.Plan) {
	j.testing.Helper()
	j.runWith(candidate, "sync")
	if !bytes.Equal(readFile(j.testing, j.config), configurationBefore) {
		j.testing.Fatal("candidate synchronization changed retained client configuration")
	}
	j.requireCredential(retained, token)
	j.requireCredential(j.retainedCredential(client), token)
}

// requireReplacementServes checks that the retained client projection serves
// inference after a replacement and before synchronization, and that sync and
// check keep the configuration and the credential commands.
func (j *journeyFixture) requireReplacementServes(candidate, client, token string, configurationBefore []byte, projected process.Plan, completions *atomic.Int64) {
	j.testing.Helper()
	count := completions.Load()
	j.runWith(candidate, "check", client, "--depth", "client")
	if completions.Load() <= count {
		j.testing.Fatal("retained client projection stopped serving authenticated inference before synchronization")
	}
	j.run("sync")
	j.run("check")
	if !bytes.Equal(readFile(j.testing, j.config), configurationBefore) {
		j.testing.Fatal("post-replacement synchronization changed retained client configuration")
	}
	j.requireCredential(projected, token)
	j.requireCredential(j.retainedCredential(client), token)
}

// lifecycleStep is one installation state of a native client journey: the
// command that reaches it, the version and program that it leaves installed,
// and whether the candidate synchronizes before it judges the client, which
// only the step whose client files the baseline wrote needs.
type lifecycleStep struct {
	name, version, program string
	args                   []string
	synchronize            bool
}

func (p nativeClientJourneyPlan) clientLifecycle(journey *journeyFixture, client string) []lifecycleStep {
	if client == hermes.ID && !p.publishedBaseline {
		return []lifecycleStep{{name: "first-adoption", version: p.version, program: p.candidate, args: []string{"status", "--json"}}}
	}
	oldVersion := journey.predecessorVersion(p.version)
	update := []string{"self", "update", "--archive", p.archive, "--checksums", p.checksums}
	return []lifecycleStep{
		{name: "baseline", version: oldVersion, program: journey.source, args: []string{"status", "--json"}, synchronize: true},
		{name: "candidate", version: p.version, program: p.candidate, args: update},
		{name: "rollback", version: oldVersion, program: journey.source, args: []string{"self", "rollback"}},
		{name: "re-upgrade", version: p.version, program: p.candidate, args: update},
	}
}

// enterStep brings aigw.toml to the schema of the program that step leaves
// installed: the candidate's, after the edits that the candidate asks for,
// or, before a rollback to a first program that cannot read the candidate's
// file, the copy kept before those edits. A file that both programs read
// stays as it is.
func (j *journeyFixture) enterStep(step lifecycleStep, candidate string) {
	j.testing.Helper()
	switch {
	case step.program == candidate:
		j.crossSchema(candidate)
	case step.args[0] == "self" && step.args[1] == "rollback":
		j.prepareProgramRollback()
	}
}

// configurationReader is the program that judges a client while aigw.toml is
// as it is: the candidate, or, while the file has the schema that the
// candidate replaced, the installed program, which wrote it.
func (j *journeyFixture) configurationReader(candidate string) string {
	j.testing.Helper()
	if j.configurationSchema() == domain.ConfigVersion {
		return candidate
	}
	return j.binary
}

// baselineManifest is the team file that the baseline program applies. 0.10.0
// refuses a model's context_window, which the shipped file declares since
// 0.11.0, and 0.13.1 refuses a family's auxiliary family, so a published
// predecessor applies a copy without either; a source build applies the
// shipped file. Each goes once the oldest admissible baseline reads it.
func (p nativeClientJourneyPlan) baselineManifest(j *journeyFixture) string {
	j.testing.Helper()
	if !p.publishedBaseline {
		return j.manifest
	}
	manifest := j.readTeamFile()
	for ref, model := range manifest.Models {
		model.ContextWindow = 0
		manifest.Models[ref] = model
	}
	for id, family := range manifest.Families {
		family.Auxiliary = ""
		manifest.Families[id] = family
	}
	path := filepath.Join(j.root, "team-without-windows.toml")
	j.writeTeamFile(path, manifest)
	return path
}

// requireDeclaredWindowSource stops a Hermes journey at once when the shipped file declares no window for a model that Hermes would
// list for the route's provider, the only provider whose Token the journey
// gives; requireHermesDeclaredWindows would otherwise fail only after the
// whole lifecycle, for a reason of the file's data alone.
func (p nativeClientJourneyPlan) requireDeclaredWindowSource(t *testing.T, providerID string) {
	t.Helper()
	spec, _ := clients.Admission().Spec(hermes.ID)
	for _, ref := range p.manifest.ProviderModelRefs(providerID) {
		model := p.manifest.Models[ref]
		if model.ContextWindow != 0 && len(spec.CompatibleModelProtocols(p.manifest.Providers[providerID], model)) > 0 {
			return
		}
	}
	t.Fatalf("manifests/team.toml declares no context window for a model of %s that Hermes lists; the journey needs one to judge Hermes at a declared window", providerID)
}

// requireHermesDeclaredWindows judges Hermes with a file that declares
// windows. After a published predecessor, the installed candidate first
// applies the shipped file, whose windows the predecessor refused, and Hermes
// then serves a turn with it; this follows the last rollback, which 0.10.0
// refuses while a model declares a window. Hermes's file must then give every
// listed model its configured window, at least one of them declared. Codex
// gains nothing here: AIGW tells it only the selected model's window, and the
// selected model declares none.
func (p nativeClientJourneyPlan) requireHermesDeclaredWindows(j *journeyFixture, completions *atomic.Int64) {
	j.testing.Helper()
	if p.publishedBaseline {
		j.run("setup", "--from", j.candidateTeamFile())
		count := completions.Load()
		j.run("check", hermes.ID, "--depth", "client")
		if completions.Load() <= count {
			j.testing.Fatal("Hermes returned without an authenticated streaming request after the file with declared windows")
		}
	}
	if j.requireHermesModelWindows() == 0 {
		j.testing.Fatal("no model that Hermes lists declares a context window")
	}
}

func (j *journeyFixture) verifyNativeConfigEditing(client, executable string) {
	j.testing.Helper()
	if client == hermes.ID {
		j.verifyNativeHermesSelection()
		return
	}
	if client != codex.ID {
		return
	}
	j.runWith(executable, "mcp", "add", "aigw-acceptance", "--", j.binary, "--version")
	before := j.runWith(executable, "mcp", "get", "aigw-acceptance", "--json")
	j.run("check")
	j.run("sync")
	if after := j.runWith(executable, "mcp", "get", "aigw-acceptance", "--json"); !bytes.Equal(before, after) {
		j.testing.Fatal("AIGW synchronization changed the native MCP configuration")
	}
	j.requireNativePreferences(client)
	j.runWith(executable, "mcp", "remove", "aigw-acceptance")
	j.run("check")
}

func (j *journeyFixture) prepareNativeClient(client, executable string, team []byte) error {
	j.testing.Helper()
	home := filepath.Join(j.root, "home")
	temporary := filepath.Join(j.root, "native-tmp")
	if err := os.MkdirAll(temporary, 0o700); err != nil {
		return err
	}
	for _, key := range []string{"TMPDIR", "TMP", "TEMP"} {
		j.setEnvironment(key, temporary)
	}
	// The journey left out every parent session's variables when it was built
	// (withoutParentSessions); OPENAI_API_KEY, which no adapter owns, stays out
	// of a client too.
	j.environment = environmentWithout(j.environment, "OPENAI_API_KEY")
	j.setEnvironment("CODEX_HOME", filepath.Join(home, ".codex"))
	j.setEnvironment("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude"))
	if client == hermes.ID {
		if err := j.isolateHermesHome(executable); err != nil {
			return err
		}
	}
	preferences := map[string]string{
		// This journey owns client inference and projection, not marketplace synchronization.
		codex.ID: `model_reasoning_effort = 'high'
model_context_window = 500000
model_auto_compact_token_limit = 450000
model_auto_compact_token_limit_scope = 'body_after_prefix'
[features]
plugins = false
[features.multi_agent_v2]
max_concurrent_threads_per_session = 16
`,
		claude.ID: `{"effortLevel":"high","autoCompactWindow":180000}`,
		hermes.ID: `model:
  temperature: 0.3
providers:
  personal:
    base_url: https://personal.test
terminal:
  backend: local
`,
	}
	path := map[string]string{
		claude.ID: j.settings,
		codex.ID:  filepath.Join(home, ".codex", "config.toml"),
		hermes.ID: filepath.Join(environmentValues(j.environment)["HERMES_HOME"], "config.yaml"),
	}[client]
	if path == "" {
		return errors.New("unsupported native client " + client)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(preferences[client]), 0o600); err != nil {
		return err
	}
	if client == hermes.ID {
		plan, err := hermes.PrepareTransition(path, nil, nil, false)
		if err != nil {
			return err
		}
		data, err := plan.PrepareVerification()
		if err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			return err
		}
	}
	manifest, err := store.ParseTeamFile(team, clients.Admission())
	if err != nil {
		return err
	}
	manifest.Recommendations = map[string]domain.ClientRecommendation{client: manifest.Recommendations[client]}
	// This journey owns the connections.
	for name, account := range manifest.Providers {
		account.Endpoints.Responses = j.endpoint
		account.Endpoints.Anthropic = strings.TrimSuffix(j.endpoint, "/v1")
		if account.BalanceProbe != nil {
			account.BalanceProbe.BaseURL = j.endpoint
		}
		manifest.Providers[name] = account
	}
	j.writeTeamFile(j.manifest, manifest)
	j.testing.Logf("client=%s executable=%s sha256=%x", client, executable, sha256.Sum256(readFile(j.testing, executable)))
	return nil
}

func (j *journeyFixture) enableNativeClient(client, executable string) {
	j.testing.Helper()
	path := strings.Join([]string{j.clientBin, os.Getenv("AIGW_ACCEPTANCE_CLIENT_PATH")}, string(os.PathListSeparator))
	j.setEnvironment("PATH", strings.TrimRight(path, string(os.PathListSeparator)))
	args := []string{"client", "enable", client, j.firstProgramFlag(), executable}
	if client == codex.ID {
		args = append(args, "--target", filepath.Join(j.root, "home", ".codex", "config.toml"))
	}
	j.run(args...)
	j.run("sync")
	var version string
	if client == hermes.ID {
		version = strings.TrimSpace(string(j.runHermes("--version")))
		if strings.Contains(version, "Update available") || strings.Contains(version, "Up to date") {
			j.testing.Fatal("isolated Hermes version probe performed a software-update check")
		}
		if _, err := os.Stat(filepath.Join(environmentValues(j.environment)["HERMES_HOME"], ".update_check")); !errors.Is(err, os.ErrNotExist) {
			j.testing.Fatalf("isolated Hermes version probe wrote an update-check cache: %v", err)
		}
	} else {
		version = strings.TrimSpace(string(j.runWith(executable, "--version")))
	}
	j.testing.Logf("client %s version=%s", client, version)
}

// firstProgramFlag is the flag through which the program that the journey
// installed first takes a client's program. 0.11.0, which writes the schema
// that the candidate replaced, knows only `--executable`, which the
// candidate's schema renamed `--program`. This is the one place under tools/
// that names the old flag; it goes once no admissible predecessor writes that
// schema.
func (j *journeyFixture) firstProgramFlag() string {
	j.testing.Helper()
	if j.firstProgramSchema == domain.ConfigVersion {
		return "--program"
	}
	if candidateSchemaEdits(j.firstProgramSchema) == "" {
		j.testing.Fatalf("a journey knows no flag for a client's program in schema %d", j.firstProgramSchema)
	}
	return "--executable"
}
