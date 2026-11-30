package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"aigw-cli/internal/adapter/claude"
	"aigw-cli/internal/adapter/claudedesktop"
	"aigw-cli/internal/adapter/codex"
	"aigw-cli/internal/adapter/discovery"
	"aigw-cli/internal/adapter/hermes"
	"aigw-cli/internal/cli"
	"aigw-cli/internal/domain"

	"go.yaml.in/yaml/v4"
)

func TestHermesSetupDeferredSyncCredentialCheckAndWithdrawal(t *testing.T) {
	t.Parallel()
	app, output, credentials, runner, httpClient := testApp(t, "")
	root := t.TempDir()
	manifest := filepath.Join(root, "team.toml")
	writeFile(t, manifest, []byte(`version = 9

[[providers]]
id = "team"
label = "Team"
endpoints = {anthropic = "https://provider.test"}

[[providers.models]]
id = "model-test"
family = "model-test"
label = "Team Model"
protocols = {anthropic = ["text", "streaming", "tools"]}

[[families]]
id = "model-test"
label = "Model Test"

[recommendations.hermes]
primary = {model = "team/model-test", protocol = "anthropic"}
`), 0o600)
	if err := credentials.Set("team", "public-fixture-token"); err != nil {
		t.Fatal(err)
	}
	if err := cli.Execute(app, []string{"setup", "--from", manifest}); err != nil {
		t.Fatal(err)
	}
	cfg, err := app.Config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Clients[hermes.ID].Enabled || cfg.SelectedModel(hermes.ID) != domain.NewModelRef("team", "model-test") {
		t.Fatal("deferred setup lost selected or enabled intent")
	}
	target := filepath.Join(root, "hermes", "config.yaml")
	executable := executableFixture(t, "hermes")
	app.Discovery = fakeDiscovery{result: discovery.Result{
		Executables: map[string]string{hermes.ID: executable},
		Surfaces:    []discovery.Surface{{ID: "hermes-home-default", ConfigPath: target}},
	}}
	for _, args := range [][]string{{"sync"}, {"status", "--json"}, {"check"}, {"check", "hermes", "--depth", "endpoint"}, {"check", "hermes", "--depth", "client"}} {
		output.Reset()
		err := cli.Execute(app, args)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, output.String())
		}
		if strings.Contains(output.String(), "public-fixture-token") {
			t.Fatal("public command exposed its fixture credential")
		}
	}
	wantPlans := 2
	if len(runner.plans) != wantPlans {
		t.Fatalf("native verification invocation count = %d, want %d", len(runner.plans), wantPlans)
	}
	if httpClient.headers.Get("X-Api-Key") != "public-fixture-token" || httpClient.headers.Get("Authorization") != "" {
		t.Fatalf("wrong selected protocol headers: %v", httpClient.headers)
	}
	before := readFile(t, target)
	if !bytes.Contains(before, []byte("key_cmd:")) || bytes.Contains(before, []byte("public-fixture-token")) {
		t.Fatal("Hermes did not receive a secret-free native helper projection")
	}
	if err := cli.Execute(app, []string{"client", "disable", "hermes"}); err != nil {
		t.Fatal(err)
	}
	if err := cli.Execute(app, []string{"sync"}); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{target, target + ".aigw-state.json"} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("withdrawal left %s: %v", path, err)
		}
	}
}

func TestHermesUseProjectsShippedChannelWireID(t *testing.T) {
	t.Parallel()
	app, output, credentials, _, httpClient := testApp(t, "")
	if err := credentials.Set("dmxapi", "fixture-token"); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "hermes", "config.yaml")
	app.Discovery = fakeDiscovery{result: discovery.Result{
		Executables: map[string]string{hermes.ID: executableFixture(t, "hermes")},
		Surfaces:    []discovery.Surface{{ID: "hermes-home-default", ConfigPath: target}},
	}}
	manifest := filepath.Join("..", "..", "..", "manifests", "team.toml")
	if err := cli.Execute(app, []string{"setup", "--from", manifest}); err != nil {
		t.Fatalf("shipped setup: %v\n%s", err, output.String())
	}
	output.Reset()
	if err := cli.Execute(app, []string{"use", "hermes", "dmxapi/gpt-6.2-sol-cdx", "--protocol", "responses"}); err != nil {
		t.Fatalf("select shipped channel: %v\n%s", err, output.String())
	}
	var projected struct {
		Model struct {
			Provider string `yaml:"provider"`
			Default  string `yaml:"default"`
		} `yaml:"model"`
		Providers map[string]struct {
			Models map[string]struct{} `yaml:"models"`
		} `yaml:"providers"`
	}
	if err := yaml.Unmarshal(readFile(t, target), &projected); err != nil {
		t.Fatal(err)
	}
	_, listed := projected.Providers[projected.Model.Provider].Models[projected.Model.Default]
	if projected.Model.Default != "gpt-6.2-sol-cdx" || !listed {
		t.Fatalf("shipped Hermes projection = %#v", projected)
	}
	if httpClient.calls != 0 || strings.Contains(string(readFile(t, target)), "fixture-token") {
		t.Fatal("Hermes selection sent a provider request or disclosed the Account Token")
	}
}

func TestHermesExplicitSelectionAdoptsNativeSwitchThenSyncs(t *testing.T) {
	t.Parallel()
	app, output, credentials, _, httpClient := testApp(t, "")
	for _, account := range []string{"dmxapi", "ucloud"} {
		if err := credentials.Set(account, "fixture-token"); err != nil {
			t.Fatal(err)
		}
	}
	target := filepath.Join(t.TempDir(), "hermes", "config.yaml")
	app.Discovery = fakeDiscovery{result: discovery.Result{
		Executables: map[string]string{hermes.ID: executableFixture(t, "hermes")},
		Surfaces:    []discovery.Surface{{ID: "hermes-home-default", ConfigPath: target}},
	}}
	manifest := filepath.Join("..", "..", "..", "manifests", "team.toml")
	for _, args := range [][]string{{"setup", "--from", manifest}, {"use", "hermes", "ucloud/gpt-6.2-sol", "--protocol", "responses"}} {
		if err := cli.Execute(app, args); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	// Hermes' own command changes the selection in place and keeps the order
	// of the file, whose reorder AIGW refuses as an outside edit.
	drifted := hermesNativeSelection(t, target, "aigw-dmxapi-responses", "gpt-6.2-sol", nil)
	stateBefore := readFile(t, target+".aigw-state.json")
	configBefore, err := app.Config.Load()
	if err != nil {
		t.Fatal(err)
	}
	// Explicit selection still adopts a proved native switch.
	args := []string{"use", "hermes", "dmxapi/gpt-6.2-sol", "--protocol", "responses"}
	if err := cli.Execute(app, append(slices.Clone(args), "--dry-run", "--json")); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readFile(t, target), drifted) || !bytes.Equal(readFile(t, target+".aigw-state.json"), stateBefore) {
		t.Fatal("selection preview mutated native state")
	}
	if err := cli.Execute(app, args); err != nil {
		t.Fatal(err)
	}
	if err := cli.Execute(app, []string{"sync"}); err != nil {
		t.Fatalf("sync after explicit adoption: %v", err)
	}
	cfg, err := app.Config.Load()
	if err != nil || cfg.SelectedModel(hermes.ID) != domain.NewModelRef("dmxapi", "gpt-6.2-sol") {
		t.Fatalf("Hermes binding after adoption: %#v, %v", cfg.Clients, err)
	}
	for _, client := range []string{codex.ID, claude.ID, claudedesktop.ID} {
		if cfg.SelectedModel(client) != configBefore.SelectedModel(client) {
			t.Fatalf("Hermes adoption changed %s", client)
		}
	}
	if httpClient.calls != 0 || strings.Contains(output.String(), "fixture-token") {
		t.Fatal("selection recovery sent requests or disclosed credentials")
	}
}

// hermesNativeSelection switches Hermes' own model selection to another
// projected model in place, as Hermes' model picker does, and returns the
// drifted bytes. Key order and every other value stay as projected.
func hermesNativeSelection(t *testing.T, target, providerID, model string, edit func(provider *yaml.Node)) []byte {
	t.Helper()
	var document yaml.Node
	if err := yaml.Unmarshal(readFile(t, target), &document); err != nil {
		t.Fatal(err)
	}
	value := func(node *yaml.Node, key string) *yaml.Node {
		for index := 0; node != nil && index+1 < len(node.Content); index += 2 {
			if node.Content[index].Value == key {
				return node.Content[index+1]
			}
		}
		t.Fatalf("native Hermes configuration lacks %q", key)
		return nil
	}
	root := document.Content[0]
	selection, provider := value(root, "model"), value(value(root, "providers"), providerID)
	value(selection, "provider").Value, value(selection, "default").Value = providerID, model
	value(selection, "base_url").Value = value(provider, "base_url").Value
	value(selection, "api_mode").Value = value(provider, "transport").Value
	if edit != nil {
		edit(provider)
	}
	drifted, err := yaml.Marshal(&document)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, target, drifted, 0o600)
	return drifted
}

func shippedHermesApp(t *testing.T) (*cli.App, *bytes.Buffer, *fakeHTTP, string) {
	t.Helper()
	return shippedHermesAppWith(t, false)
}

// shippedHermesAppWith optionally binds a private credential reader, as
// production does, so that a missing Account Token defers its clients.
func shippedHermesAppWith(t *testing.T, reader bool) (*cli.App, *bytes.Buffer, *fakeHTTP, string) {
	t.Helper()
	return shippedHermesAppAt(t, reader, filepath.Join(t.TempDir(), "hermes", "config.yaml"))
}

// shippedHermesAppAt is shippedHermesAppWith with Hermes's file at target,
// which the caller may have prepared, such as a link to a file elsewhere.
func shippedHermesAppAt(t *testing.T, reader bool, target string) (*cli.App, *bytes.Buffer, *fakeHTTP, string) {
	t.Helper()
	app, output, credentials, _, httpClient := testApp(t, "")
	if reader {
		bindCredentialReader(t, app)
	}
	for _, account := range []string{"dmxapi", "ucloud"} {
		if err := credentials.Set(account, "fixture-token"); err != nil {
			t.Fatal(err)
		}
	}
	app.Discovery = fakeDiscovery{result: discovery.Result{
		Executables: map[string]string{hermes.ID: executableFixture(t, "hermes")},
		Surfaces:    []discovery.Surface{{ID: "hermes-home-default", ConfigPath: target}},
	}}
	manifest := filepath.Join("..", "..", "..", "manifests", "team.toml")
	for _, args := range [][]string{{"setup", "--from", manifest}, {"use", "hermes", "dmxapi/gpt-6.2-sol", "--protocol", "responses"}} {
		if err := cli.Execute(app, args); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, output)
		}
	}
	return app, output, httpClient, target
}

func hermesProjectedSelection(t *testing.T, target string) (provider, model string) {
	t.Helper()
	var projected struct {
		Model struct {
			Provider string `yaml:"provider"`
			Default  string `yaml:"default"`
		} `yaml:"model"`
	}
	if err := yaml.Unmarshal(readFile(t, target), &projected); err != nil {
		t.Fatal(err)
	}
	return projected.Model.Provider, projected.Model.Default
}

func TestHermesSyncAdoptsNativeModelChoice(t *testing.T) {
	t.Parallel()
	app, output, httpClient, target := shippedHermesApp(t)
	before, err := app.Config.Load()
	if err != nil {
		t.Fatal(err)
	}
	drifted := hermesNativeSelection(t, target, "aigw-dmxapi-anthropic", "claude-opus-5-5", nil)
	output.Reset()
	if err := cli.Execute(app, []string{"sync", "--json"}); err != nil {
		t.Fatalf("sync after a native Hermes model choice: %v\n%s", err, output)
	}
	var result struct {
		Adopted followedModels `json:"followed_selections"`
	}
	if err := json.Unmarshal(output.Bytes(), &result); err != nil {
		t.Fatalf("sync result: %v\n%s", err, output)
	}
	if result.Adopted[hermes.ID] != "dmxapi/claude-opus-5-5" {
		t.Fatalf("adopted selections = %v", result.Adopted)
	}
	after, err := app.Config.Load()
	if err != nil {
		t.Fatal(err)
	}
	binding := after.Clients[hermes.ID]
	if binding.Model != domain.NewModelRef("dmxapi", "claude-opus-5-5") || binding.Protocol != domain.ProtocolAnthropic {
		t.Fatalf("Hermes binding = %#v", binding)
	}
	for _, client := range []string{codex.ID, claude.ID, claudedesktop.ID} {
		if after.SelectedModel(client) != before.SelectedModel(client) {
			t.Fatalf("Hermes adoption changed %s", client)
		}
	}
	if provider, model := hermesProjectedSelection(t, target); provider != "aigw-dmxapi-anthropic" || model != "claude-opus-5-5" {
		t.Fatalf("sync replaced the native choice: %s %s", provider, model)
	}
	requireHermesChoiceKept(t, target, drifted, hermesSlot{Provider: "aigw-dmxapi-anthropic", Model: "claude-haiku-5-5"})
	output.Reset()
	if err := cli.Execute(app, []string{"sync", "--dry-run", "--json"}); err != nil {
		t.Fatalf("second sync: %v\n%s", err, output)
	}
	var preview struct {
		Adopted followedModels `json:"followed_selections"`
		Targets []struct {
			Client string `json:"client"`
			Action string `json:"action"`
		} `json:"client_files"`
	}
	if err := json.Unmarshal(output.Bytes(), &preview); err != nil {
		t.Fatalf("second sync preview: %v\n%s", err, output)
	}
	for _, target := range preview.Targets {
		if target.Client == hermes.ID && target.Action != "unchanged" {
			t.Fatalf("adopted Hermes state did not converge: %+v", preview)
		}
	}
	if len(preview.Adopted) != 0 {
		t.Fatalf("second sync adopted again: %v", preview.Adopted)
	}
	if httpClient.calls != 0 || strings.Contains(output.String(), "fixture-token") {
		t.Fatal("adoption sent requests or disclosed credentials")
	}
}

// A choice whose provider has no Token is recorded by the first
// synchronization: the stored selection and AIGW's record of Hermes' file
// move to it, and the file is left. The synchronization after the Token
// returns follows nothing more and moves only the auxiliary slots to the
// chosen family's auxiliary model, and the next finds nothing to do; Hermes'
// own choice keeps its value throughout. Holds the cell chosen/other of the
// lane's state table.
func TestHermesSyncRecordsAChoiceWithoutItsToken(t *testing.T) {
	t.Parallel()
	app, output, httpClient, target := shippedHermesAppWith(t, true)
	drifted := hermesNativeSelection(t, target, "aigw-ucloud-anthropic", "claude-opus-5-5", nil)
	stateBefore := readFile(t, target+".aigw-state.json")
	if err := app.Secrets.Delete("ucloud"); err != nil {
		t.Fatal(err)
	}
	for _, step := range []string{"token-missing", "token-restored", "converged"} {
		if step == "token-restored" {
			if err := app.Secrets.Set("ucloud", "fixture-token"); err != nil {
				t.Fatal(err)
			}
		}
		output.Reset()
		if err := cli.Execute(app, []string{"sync", "--json"}); err != nil {
			t.Fatalf("%s sync: %v\n%s", step, err, output)
		}
		var result struct {
			Adopted followedModels `json:"followed_selections"`
		}
		if err := json.Unmarshal(output.Bytes(), &result); err != nil {
			t.Fatalf("%s sync result: %v\n%s", step, err, output)
		}
		wantAdopted, wantSelected := map[string]string{}, domain.NewModelRef("ucloud", "claude-opus-5-5")
		if step == "token-missing" {
			wantAdopted[hermes.ID] = wantSelected.String()
		}
		if len(result.Adopted) != len(wantAdopted) || result.Adopted[hermes.ID] != wantAdopted[hermes.ID] {
			t.Fatalf("%s followed selections = %v, want %v", step, result.Adopted, wantAdopted)
		}
		cfg, err := app.Config.Load()
		if err != nil || cfg.SelectedModel(hermes.ID) != wantSelected {
			t.Fatalf("%s Hermes binding = %#v, %v", step, cfg.Clients[hermes.ID], err)
		}
		if step == "token-missing" && !bytes.Equal(readFile(t, target), drifted) {
			t.Fatalf("%s sync rewrote Hermes' file", step)
		}
		if step != "token-missing" {
			requireHermesChoiceKept(t, target, drifted, hermesSlot{Provider: "aigw-ucloud-anthropic", Model: "claude-haiku-5-5"})
		}
		// A missing Token defers Hermes' file, not AIGW's record of it: the
		// choice is never saved without the record.
		if step == "token-missing" && bytes.Equal(readFile(t, target+".aigw-state.json"), stateBefore) {
			t.Fatal("the choice was saved and AIGW's record of Hermes' file stayed behind")
		}
	}
	output.Reset()
	if err := cli.Execute(app, []string{"sync", "--dry-run", "--json"}); err != nil {
		t.Fatalf("converged preview: %v\n%s", err, output)
	}
	var preview struct {
		Targets []struct {
			Client string `json:"client"`
			Action string `json:"action"`
		} `json:"client_files"`
	}
	if err := json.Unmarshal(output.Bytes(), &preview); err != nil {
		t.Fatal(err)
	}
	for _, target := range preview.Targets {
		if target.Client == hermes.ID && target.Action != "unchanged" {
			t.Fatalf("restored-Token adoption did not converge: %+v", preview.Targets)
		}
	}
	if httpClient.calls != 0 {
		t.Fatalf("adoption sent %d provider requests", httpClient.calls)
	}
}

func TestHermesSyncRefusesChangedManagedProvider(t *testing.T) {
	t.Parallel()
	app, output, _, target := shippedHermesApp(t)
	before, err := app.Config.Load()
	if err != nil {
		t.Fatal(err)
	}
	drifted := hermesNativeSelection(t, target, "aigw-dmxapi-anthropic", "claude-opus-5-5", func(provider *yaml.Node) {
		for index := 0; index+1 < len(provider.Content); index += 2 {
			if provider.Content[index].Value == "base_url" {
				provider.Content[index+1].Value = "https://foreign.test"
			}
		}
	})
	stateBefore := readFile(t, target+".aigw-state.json")
	output.Reset()
	err = cli.Execute(app, []string{"sync"})
	if err == nil || !strings.Contains(err.Error(), "changed outside AIGW") {
		t.Fatalf("sync accepted a changed managed provider: %v\n%s", err, output)
	}
	after, loadErr := app.Config.Load()
	if loadErr != nil || after.SelectedModel(hermes.ID) != before.SelectedModel(hermes.ID) {
		t.Fatalf("refused sync changed the Hermes binding: %#v, %v", after.Clients[hermes.ID], loadErr)
	}
	if !bytes.Equal(readFile(t, target), drifted) || !bytes.Equal(readFile(t, target+".aigw-state.json"), stateBefore) {
		t.Fatal("refused sync changed native Hermes files")
	}
}

func TestHermesExplicitSelectionOverridesNativeModelChoice(t *testing.T) {
	t.Parallel()
	app, output, _, target := shippedHermesApp(t)
	hermesNativeSelection(t, target, "aigw-dmxapi-anthropic", "claude-opus-5-5", nil)
	if err := cli.Execute(app, []string{"use", "hermes", "ucloud/gpt-6.2-sol", "--protocol", "responses"}); err != nil {
		t.Fatalf("explicit selection after a native choice: %v\n%s", err, output)
	}
	if err := cli.Execute(app, []string{"sync"}); err != nil {
		t.Fatalf("sync after explicit selection: %v\n%s", err, output)
	}
	cfg, err := app.Config.Load()
	if err != nil || cfg.SelectedModel(hermes.ID) != domain.NewModelRef("ucloud", "gpt-6.2-sol") {
		t.Fatalf("explicit selection lost to the native choice: %#v, %v", cfg.Clients[hermes.ID], err)
	}
	if provider, model := hermesProjectedSelection(t, target); provider != "aigw-ucloud-responses" || model != "gpt-6.2-sol" {
		t.Fatalf("Hermes did not receive the explicitly selected model: %s %s", provider, model)
	}
}

// hermesSlot is the provider and model of one of Hermes' auxiliary slots.
type hermesSlot struct {
	Provider string `yaml:"provider"`
	Model    string `yaml:"model"`
}

// requireHermesChoiceKept requires that Hermes' file at target holds what
// before held, apart from the auxiliary slots, and that every slot that AIGW
// owns names want: a synchronization that follows Hermes' own choice moves
// only the slots to the chosen family's auxiliary model.
func requireHermesChoiceKept(t *testing.T, target string, before []byte, want hermesSlot) {
	t.Helper()
	decode := func(data []byte) (map[string]any, map[string]hermesSlot) {
		var document map[string]any
		var slots struct {
			Auxiliary map[string]hermesSlot `yaml:"auxiliary"`
		}
		if err := yaml.Unmarshal(data, &document); err != nil {
			t.Fatal(err)
		}
		if err := yaml.Unmarshal(data, &slots); err != nil {
			t.Fatal(err)
		}
		delete(document, "auxiliary")
		return document, slots.Auxiliary
	}
	wantDocument, _ := decode(before)
	gotDocument, slots := decode(readFile(t, target))
	if !reflect.DeepEqual(gotDocument, wantDocument) {
		t.Fatal("synchronization changed Hermes' file beyond its auxiliary slots")
	}
	for _, task := range []string{"approval", "title_generation", "compression"} {
		if slots[task] != want {
			t.Fatalf("Hermes' %s slot = %+v, want %+v", task, slots[task], want)
		}
	}
}
