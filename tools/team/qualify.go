package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
)

// QualifyEntry is one qualification result, appended to the local record.
type QualifyEntry struct {
	Model       string   `toml:"model"`
	Digest      string   `toml:"digest"`
	Clients     []string `toml:"clients"`
	Protocols   []string `toml:"protocols"`
	Outcome     string   `toml:"outcome"`
	QualifiedAt string   `toml:"qualified_at"`
}

// QualifyRecord is the local, untracked qualification record.
type QualifyRecord struct {
	Entries []QualifyEntry `toml:"entries"`
}

// checkDocument is the shape of `aigw check --json` output that qualify reads.
type checkDocument struct {
	OK      bool          `json:"ok"`
	Error   string        `json:"error,omitempty"`
	Clients []checkClient `json:"clients"`
}

type checkClient struct {
	ID       string        `json:"id"`
	Protocol string        `json:"protocol"`
	State    string        `json:"state"`
	Depth    string        `json:"depth"`
	Failure  *checkFailure `json:"failure,omitempty"`
}

type checkFailure struct {
	Problem string `json:"problem"`
}

// runQualify implements `team qualify <provider/model>`.
func runQualify(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("team qualify", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	root := flags.String("root", ".", "repository root")
	aigw := flags.String("aigw", "", "the product to run")
	record := flags.String("record", "", "qualification record path (default: build/runtime/work/team-qualify.toml)")
	depth := flags.String("depth", "client", "check depth: local, endpoint, model or client")
	client := flags.String("client", "", "the client that tries the model; the default is the first declared client that speaks one of its protocols")
	if err := flags.Parse(args); err != nil || flags.NArg() != 1 {
		return errors.New("usage: team qualify [--root <path>] [--aigw <executable>] [--record <path>] [--depth <depth>] [--client <id>] <provider/model>")
	}
	ref := flags.Arg(0)

	inputs, err := readInputs(*root)
	if err != nil {
		return err
	}
	def, found := inputs.definition(ref)
	if !found {
		return fmt.Errorf("%q is not in the shipped file; %s", ref, carriedBy(inputs.result, ref))
	}

	candidates := []string{*client}
	if *client == "" {
		candidates, err = clientsFor(def, inputs.curation)
		if err != nil {
			return err
		}
	}

	var clients, protocols []string
	seen := map[string]bool{}
	outcome := ""
	for _, candidate := range candidates {
		doc, err := runCheck(ref, candidate, *root, productCommand(*aigw), *depth)
		if err != nil {
			return err
		}
		for _, run := range doc.Clients {
			if run.ID != "" && !seen[run.ID] {
				clients = append(clients, run.ID)
				seen[run.ID] = true
			}
			if run.Protocol != "" && !seen["p:"+run.Protocol] {
				protocols = append(protocols, run.Protocol)
				seen["p:"+run.Protocol] = true
			}
		}
		if doc.OK {
			outcome = "pass"
			break
		}
		if detail := failureOf(doc); detail != "" {
			outcome = "fail: " + detail
		} else {
			outcome = "fail"
		}
	}
	if len(clients) == 0 {
		clients = candidates
	}
	sort.Strings(clients)
	sort.Strings(protocols)

	entry := QualifyEntry{
		Model:       ref,
		Digest:      def.Digest(),
		Clients:     clients,
		Protocols:   protocols,
		Outcome:     outcome,
		QualifiedAt: time.Now().UTC().Format(time.RFC3339),
	}

	recordPath := *record
	if recordPath == "" {
		recordPath = filepath.Join(*root, qualifyPath)
	}
	if err := appendEntry(recordPath, entry); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "qualified %s with %s: %s\n", ref, strings.Join(clients, "+"), outcome)
	return err
}

// inputs is the two committed inputs, read once and derived once.
type inputs struct {
	curation Curation
	result   Result
}

// readInputs reads the declaration and the record and derives the projection.
func readInputs(root string) (inputs, error) {
	curation, err := ReadCuration(filepath.Join(root, curationPath))
	if err != nil {
		return inputs{}, err
	}
	observation, err := ReadObservation(filepath.Join(root, observationPath))
	if err != nil {
		return inputs{}, err
	}
	result, err := Derive(curation, observation)
	if err != nil {
		return inputs{}, err
	}
	return inputs{curation: curation, result: result}, nil
}

// definition returns the projected definition of one provider/model reference.
func (in inputs) definition(ref string) (ModelDefinition, bool) {
	for _, model := range in.result.Models {
		if model.Provider+"/"+model.ID == ref {
			return model, true
		}
	}
	return ModelDefinition{}, false
}

// clientsFor returns every declared client that speaks one of the model's
// protocols, in declaration order: the first is tried first, and the rest only
// when it does not record a passing probe.
func clientsFor(def ModelDefinition, curation Curation) ([]string, error) {
	var clients []string
	for _, client := range curation.Clients {
		for _, protocol := range def.Protocols {
			if containsFold(client.Protocols, protocol) {
				clients = append(clients, client.ID)
				break
			}
		}
	}
	if len(clients) == 0 {
		return nil, fmt.Errorf("%s/%s speaks %s, and no declared client speaks any of them", def.Provider, def.ID, strings.Join(def.Protocols, ", "))
	}
	return clients, nil
}

// failureOf returns the first problem that a check recorded, so a refused
// probe carries the reason it failed.
func failureOf(doc checkDocument) string {
	if doc.Error != "" {
		return doc.Error
	}
	for _, client := range doc.Clients {
		if client.Failure != nil && client.Failure.Problem != "" {
			return client.Failure.Problem
		}
	}
	return ""
}

func containsFold(values []string, want string) bool {
	for _, value := range values {
		if strings.EqualFold(value, want) {
			return true
		}
	}
	return false
}

// runCheck calls the product's check command for one model with one client.
func runCheck(ref, client, root string, aigw []string, depth string) (checkDocument, error) {
	arguments := append(append([]string{}, aigw[1:]...), "check", client,
		"--model", ref, "--depth", depth, "--json")
	command := exec.Command(aigw[0], arguments...)
	command.Dir = root
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil && len(output) == 0 {
		return checkDocument{}, fmt.Errorf("%s check: %w: %s", aigw[0], err, strings.TrimSpace(stderr.String()))
	}
	var doc checkDocument
	if err := json.Unmarshal(output, &doc); err != nil {
		return checkDocument{}, fmt.Errorf("read check document: %w", err)
	}
	return doc, nil
}

// appendEntry appends one QualifyEntry to the record at path, creating it if
// it does not exist.
func appendEntry(path string, entry QualifyEntry) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var record QualifyRecord
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if len(data) > 0 {
		if err := toml.Unmarshal(data, &record); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	record.Entries = append(record.Entries, entry)
	out, err := toml.Marshal(record)
	if err != nil {
		return err
	}
	return os.WriteFile(path, out, 0o644)
}

// carriedBy names what the shipped file does carry for the same provider, so a
// mistyped or unadmitted model points at the models that are there.
func carriedBy(result Result, ref string) string {
	provider := ref
	if index := strings.Index(ref, "/"); index >= 0 {
		provider = ref[:index]
	}
	var ids []string
	for _, model := range result.Models {
		if model.Provider == provider {
			ids = append(ids, model.ID)
		}
	}
	if len(ids) == 0 {
		return fmt.Sprintf("provider %q carries no model", provider)
	}
	return fmt.Sprintf("provider %q carries %s", provider, strings.Join(ids, ", "))
}
