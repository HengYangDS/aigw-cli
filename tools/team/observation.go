package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
)

// curationPath and observationPath are the declaration and the record that the
// shipped team file is derived from.
const (
	curationPath    = "manifests/curation.toml"
	observationPath = "manifests/team-observation.toml"
	teamPath        = "manifests/team.toml"
)

// Observation is manifests/team-observation.toml: what each declared
// provider's authenticated catalog listed, on each protocol, at Observed.
type Observation struct {
	Observed  string             `toml:"observed"`
	Providers []ObservedProvider `toml:"providers"`
}

// ObservedProvider is one provider's record: its sources, each with the model
// IDs that the source listed, in sorted order.
type ObservedProvider struct {
	ID      string           `toml:"id"`
	Sources []ObservedSource `toml:"sources"`
}

// ObservedSource is one protocol's catalog as it was read.
type ObservedSource struct {
	Protocol string   `toml:"protocol"`
	Endpoint string   `toml:"endpoint"`
	Models   []string `toml:"models"`
}

// observationHeader is the record's own explanation, kept above the document.
const observationHeader = `# Written by ` + "`tools/team observe`" + `. It records what each provider's
# authenticated catalog listed, on each protocol, at ` + "`observed`" + `.
# ` + "`tools/team build`" + ` derives manifests/team.toml from this record and
# manifests/curation.toml. Do not edit it by hand.

`

// ReadObservation reads the catalog record at path.
func ReadObservation(path string) (Observation, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Observation{}, err
	}
	var observation Observation
	if err := toml.Unmarshal(data, &observation); err != nil {
		return Observation{}, fmt.Errorf("%s: %w", path, err)
	}
	if observation.Observed == "" {
		return Observation{}, fmt.Errorf("%s: the record names no observation time", path)
	}
	seen := map[string]bool{}
	for _, provider := range observation.Providers {
		if provider.ID == "" {
			return Observation{}, fmt.Errorf("%s: a provider has no id", path)
		}
		if seen[provider.ID] {
			return Observation{}, fmt.Errorf("%s: provider %q is recorded twice", path, provider.ID)
		}
		seen[provider.ID] = true
	}
	return observation, nil
}

// searchDocument is the part of `aigw model search --json` that this tool
// reads: each provider's sources and the models they listed.
type searchDocument struct {
	Providers []searchProvider `json:"providers"`
}

type searchProvider struct {
	ID      string         `json:"id"`
	Sources []searchSource `json:"sources"`
	Models  []searchModel  `json:"models"`
	Problem string         `json:"problem,omitempty"`
}

type searchSource struct {
	Protocol string `json:"protocol"`
	Endpoint string `json:"endpoint"`
	Status   string `json:"status"`
}

type searchModel struct {
	ID       string   `json:"id"`
	State    string   `json:"state"`
	ListedBy []string `json:"listed_by"`
}

// catalogStatusOK is the one source status that a complete read reports.
const catalogStatusOK = "ok"

// Observe reads each declared provider's catalog through the product's own
// search document and writes the record. It refuses, and writes nothing, when a
// provider's catalog was not read completely.
func Observe(root string, aigw []string, stdout io.Writer) error {
	curation, err := ReadCuration(filepath.Join(root, curationPath))
	if err != nil {
		return err
	}
	document, err := search(root, aigw, curation)
	if err != nil {
		return err
	}
	observation, err := record(document, curation)
	if err != nil {
		return err
	}
	previous, err := ReadObservation(filepath.Join(root, observationPath))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	target := filepath.Join(root, observationPath)
	if err := os.WriteFile(target, append([]byte(observationHeader), encodeObservation(observation)...), 0o644); err != nil {
		return err
	}
	reportChanges(previous, observation, stdout)
	_, err = fmt.Fprintf(stdout, "observed %d providers at %s\n", len(observation.Providers), observation.Observed)
	return err
}

// reportChanges names every model that this observation lists and the record it
// replaces did not, and every one it no longer lists. Those are the changes a
// person reviews; a model that both records list needs no attention.
func reportChanges(previous, next Observation, stdout io.Writer) {
	if previous.Observed == "" {
		_, _ = fmt.Fprintln(stdout, "no earlier record, so every listed model is new")
		return
	}
	before := listedSet(previous)
	for _, provider := range next.Providers {
		after := listedSetProvider(provider)
		var added, removed []string
		for id := range after {
			if !before[provider.ID][id] {
				added = append(added, id)
			}
		}
		for id := range before[provider.ID] {
			if !after[id] {
				removed = append(removed, id)
			}
		}
		sort.Strings(added)
		sort.Strings(removed)
		_, _ = fmt.Fprintf(stdout, "%s: %d listed, %d added, %d removed\n", provider.ID, len(after), len(added), len(removed))
		for _, id := range added {
			_, _ = fmt.Fprintf(stdout, "  added %s\n", id)
		}
		for _, id := range removed {
			_, _ = fmt.Fprintf(stdout, "  removed %s\n", id)
		}
	}
}

// listedSet indexes an observation as provider → listed ID.
func listedSet(observation Observation) map[string]map[string]bool {
	index := make(map[string]map[string]bool, len(observation.Providers))
	for _, provider := range observation.Providers {
		index[provider.ID] = listedSetProvider(provider)
	}
	return index
}

func listedSetProvider(provider ObservedProvider) map[string]bool {
	ids := map[string]bool{}
	for _, source := range provider.Sources {
		for _, id := range source.Models {
			ids[id] = true
		}
	}
	return ids
}

// search runs the product's search command for each declared provider and
// returns its document.
func search(root string, aigw []string, curation Curation) (searchDocument, error) {
	arguments := append(append([]string{}, aigw[1:]...), "model", "search", "--json")
	for _, provider := range curation.Providers {
		arguments = append(arguments, "--provider", provider.ID)
	}
	command := exec.Command(aigw[0], arguments...)
	command.Dir = root
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		return searchDocument{}, fmt.Errorf("%s model search: %w: %s", aigw[0], err, strings.TrimSpace(stderr.String()))
	}
	var document searchDocument
	if err := json.Unmarshal(output, &document); err != nil {
		return searchDocument{}, fmt.Errorf("read the search document: %w", err)
	}
	return document, nil
}

// record turns the search document into the record, refusing a provider or a
// source that was not read completely.
func record(document searchDocument, curation Curation) (Observation, error) {
	byID := map[string]searchProvider{}
	for _, provider := range document.Providers {
		byID[provider.ID] = provider
	}
	observation := Observation{
		Observed:  time.Now().UTC().Format(time.RFC3339),
		Providers: make([]ObservedProvider, 0, len(curation.Providers)),
	}
	var problems []string
	for _, declared := range curation.Providers {
		provider, present := byID[declared.ID]
		if !present {
			problems = append(problems, declared.ID+": the search read no catalog for it")
			continue
		}
		if provider.Problem != "" {
			problems = append(problems, declared.ID+": "+provider.Problem)
		}
		recorded := ObservedProvider{ID: declared.ID, Sources: make([]ObservedSource, 0, len(provider.Sources))}
		for _, source := range provider.Sources {
			if source.Status != catalogStatusOK {
				problems = append(problems, declared.ID+" on "+source.Protocol+": "+source.Status)
				continue
			}
			recorded.Sources = append(recorded.Sources, ObservedSource{
				Protocol: source.Protocol,
				Endpoint: source.Endpoint,
				Models:   listedBy(provider.Models, source.Protocol, declared.ID),
			})
		}
		if len(recorded.Sources) == 0 {
			problems = append(problems, declared.ID+": no protocol of its catalog was read")
		}
		observation.Providers = append(observation.Providers, recorded)
	}
	if len(problems) > 0 {
		return Observation{}, errors.New("the catalog was not read completely, so no record was written: " + strings.Join(problems, "; "))
	}
	return observation, nil
}

// listedBy returns the IDs that one protocol listed, without their provider
// prefix and in sorted order.
func listedBy(models []searchModel, protocol, provider string) []string {
	var listed []string
	for _, model := range models {
		for _, source := range model.ListedBy {
			if source == protocol {
				listed = append(listed, strings.TrimPrefix(model.ID, provider+"/"))
				break
			}
		}
	}
	sort.Strings(listed)
	return listed
}

// encodeObservation writes the record in the layout the repository's TOML
// formatter (taplo, array_auto_collapse = false) keeps: one block per provider
// and source, separated by one blank line, and each source's model IDs one per
// line. Writing that layout directly keeps the committed record canonical
// without a formatter at run time.
func encodeObservation(observation Observation) []byte {
	var out strings.Builder
	fmt.Fprintf(&out, "observed = %s\n", tomlString(observation.Observed))
	for _, provider := range observation.Providers {
		fmt.Fprintf(&out, "\n[[providers]]\nid = %s\n", tomlString(provider.ID))
		for _, source := range provider.Sources {
			fmt.Fprintf(&out, "\n[[providers.sources]]\nprotocol = %s\nendpoint = %s\nmodels = [\n",
				tomlString(source.Protocol), tomlString(source.Endpoint))
			for _, model := range source.Models {
				fmt.Fprintf(&out, "  %s,\n", tomlString(model))
			}
			out.WriteString("]\n")
		}
	}
	return []byte(out.String())
}

// tomlString quotes a value as a TOML literal string, falling back to a basic
// string for a value a literal string cannot hold.
func tomlString(value string) string {
	if !strings.ContainsAny(value, "'\n\r\t") {
		return "'" + value + "'"
	}
	return strconv.Quote(value)
}
