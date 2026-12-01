package main

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"

	"aigw-cli/internal/adapter/hermes"
	"aigw-cli/internal/clients"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/store"

	"go.yaml.in/yaml/v4"
)

// auxiliaryProbeModel is the auxiliary model that the published journey adds
// on the probe's provider, in a family of its own that the probe's family
// names as its auxiliary family.
var auxiliaryProbeModel = domain.NewModelRef(probeModel.Provider(), "claude-small-test")

// declareAuxiliaryModel adds the auxiliary model to the configuration and
// names its family as the probe family's auxiliary family, then synchronizes,
// so the candidate writes every auxiliary setting. It returns the
// configuration's bytes from before, which restore a configuration without
// `auxiliary`.
func (j *journeyFixture) declareAuxiliaryModel() []byte {
	j.testing.Helper()
	before := readFile(j.testing, j.config)
	configStore := store.NewStore(j.config, clients.Admission())
	cfg, err := configStore.Load()
	if err != nil {
		j.testing.Fatal(err)
	}
	selected, listed := cfg.Models[probeModel]
	if !listed {
		j.testing.Fatalf("the configuration does not list %s", probeModel)
	}
	if err := cfg.AppendModel(domain.Model{
		Label: "Native Journey Small Claude", Provider: probeModel.Provider(), Family: auxiliaryProbeModel.ID(), ID: auxiliaryProbeModel.ID(),
		Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolAnthropic: {}},
	}); err != nil {
		j.testing.Fatal(err)
	}
	if err := cfg.AppendFamily(auxiliaryProbeModel.ID(), domain.Family{Label: "Native Journey Small Claude"}); err != nil {
		j.testing.Fatal(err)
	}
	family := cfg.Families[selected.FamilyID()]
	family.Auxiliary = auxiliaryProbeModel.ID()
	cfg.Families[selected.FamilyID()] = family
	if err := configStore.Save(cfg); err != nil {
		j.testing.Fatal(err)
	}
	j.run("sync")
	return before
}

// restoreConfiguration writes data back as the configuration, without a
// synchronization, as a person restores a copy before a rollback. Without
// `auxiliary`, the previous release can tell the settings its own only by the
// record's digests, which is what the rollback step exercises.
func (j *journeyFixture) restoreConfiguration(data []byte) {
	j.testing.Helper()
	if err := os.WriteFile(j.config, data, 0o600); err != nil {
		j.testing.Fatal(err)
	}
}

// claudeAuxiliaryModel reads Claude Code's auxiliary variable from its
// settings' `env`, and whether the settings hold it.
func (j *journeyFixture) claudeAuxiliaryModel() (string, bool) {
	j.testing.Helper()
	var settings struct {
		Env map[string]string `json:"env"`
	}
	if err := json.Unmarshal(readFile(j.testing, j.settings), &settings); err != nil {
		j.testing.Fatalf("Claude Code's settings: %v", err)
	}
	value, present := settings.Env["ANTHROPIC_DEFAULT_HAIKU_MODEL"]
	return value, present
}

// requireClaudeAuxiliaryModel requires the auxiliary model's ID want in
// Claude Code's settings and AIGW's entry for it in the record of owned
// settings.
func (j *journeyFixture) requireClaudeAuxiliaryModel(want string) {
	j.testing.Helper()
	if got, present := j.claudeAuxiliaryModel(); !present || got != want {
		j.testing.Fatalf("Claude Code's ANTHROPIC_DEFAULT_HAIKU_MODEL = %q (present %t), want %s", got, present, want)
	}
	var record struct {
		Keys map[string]json.RawMessage `json:"keys"`
	}
	if err := json.Unmarshal(readFile(j.testing, j.claudeOwnedKeysRecord()), &record); err != nil {
		j.testing.Fatalf("the record of owned settings: %v", err)
	}
	if _, recorded := record.Keys["env.ANTHROPIC_DEFAULT_HAIKU_MODEL"]; !recorded {
		j.testing.Fatalf("the record of owned settings has no entry of the auxiliary variable: %v", record.Keys)
	}
}

// hermesAuxiliaryTasks are the tasks whose slots AIGW writes in Hermes' file.
var hermesAuxiliaryTasks = []string{"approval", "title_generation", "compression"}

// hermesAuxiliarySlots reads the provider and model of each task's slot in
// Hermes' file.
func (j *journeyFixture) hermesAuxiliarySlots() map[string]struct{ Provider, Model string } {
	j.testing.Helper()
	var file struct {
		Auxiliary map[string]struct {
			Provider string `yaml:"provider"`
			Model    string `yaml:"model"`
		} `yaml:"auxiliary"`
	}
	if err := yaml.Unmarshal(readFile(j.testing, j.clientProjectionPaths(hermes.ID)[0]), &file); err != nil {
		j.testing.Fatalf("Hermes' file: %v", err)
	}
	slots := make(map[string]struct{ Provider, Model string }, len(file.Auxiliary))
	for task, slot := range file.Auxiliary {
		slots[task] = struct{ Provider, Model string }{slot.Provider, slot.Model}
	}
	return slots
}

// requireAuxiliarySettings requires the auxiliary model in Claude Code's
// settings and in each of Hermes' three slots, through an entry of AIGW's.
func (j *journeyFixture) requireAuxiliarySettings() {
	j.testing.Helper()
	j.requireClaudeAuxiliaryModel(auxiliaryProbeModel.ID())
	slots := j.hermesAuxiliarySlots()
	for _, task := range hermesAuxiliaryTasks {
		if slot := slots[task]; !strings.HasPrefix(slot.Provider, "aigw-") || slot.Model != auxiliaryProbeModel.ID() {
			j.testing.Fatalf("Hermes' %s slot = %+v, want AIGW's entry and %s", task, slot, auxiliaryProbeModel.ID())
		}
	}
}

// auxiliarySettings is what Claude Code's settings and Hermes' file hold
// where AIGW writes the auxiliary model: the variable, whether the settings
// hold it, and Hermes' `auxiliary` section as the file holds it.
type auxiliarySettings struct {
	claude        string
	claudePresent bool
	hermes        any
}

// readAuxiliarySettings reads the auxiliary settings of both clients.
func (j *journeyFixture) readAuxiliarySettings() auxiliarySettings {
	j.testing.Helper()
	value, present := j.claudeAuxiliaryModel()
	var file map[string]any
	if err := yaml.Unmarshal(readFile(j.testing, j.clientProjectionPaths(hermes.ID)[0]), &file); err != nil {
		j.testing.Fatalf("Hermes' file: %v", err)
	}
	return auxiliarySettings{claude: value, claudePresent: present, hermes: file["auxiliary"]}
}

// requireAuxiliarySettingsReturned requires both clients' auxiliary settings
// as they were before AIGW wrote them, and no entry of the auxiliary variable
// in Claude Code's record of owned settings.
func (j *journeyFixture) requireAuxiliarySettingsReturned(before auxiliarySettings) {
	j.testing.Helper()
	if after := j.readAuxiliarySettings(); !reflect.DeepEqual(after, before) {
		j.testing.Fatalf("the auxiliary settings = %+v, want them as before AIGW wrote them: %+v", after, before)
	}
	data, err := os.ReadFile(j.claudeOwnedKeysRecord())
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	var record struct {
		Keys map[string]json.RawMessage `json:"keys"`
	}
	if err != nil || json.Unmarshal(data, &record) != nil {
		j.testing.Fatalf("the record of owned settings: %v", err)
	}
	if _, recorded := record.Keys["env.ANTHROPIC_DEFAULT_HAIKU_MODEL"]; recorded {
		j.testing.Fatal("the record of owned settings still has an entry of the auxiliary variable")
	}
}
