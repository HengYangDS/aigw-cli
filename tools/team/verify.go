package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

// VerifyFinding is one problem found during verification.
type VerifyFinding struct {
	Kind    string // "unqualified" or "stale"
	Model   string
	Message string
}

// runVerify implements `team verify`.
func runVerify(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("team verify", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	root := flags.String("root", ".", "repository root")
	record := flags.String("record", "", "qualification record path (default: build/runtime/work/team-qualify.toml)")
	strict := flags.Bool("strict", false, "exit non-zero when a model is unqualified or stale")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		return errors.New("usage: team verify [--root <path>] [--record <path>] [--strict]")
	}

	inputs, err := readInputs(*root)
	if err != nil {
		return err
	}

	recordPath := *record
	if recordPath == "" {
		recordPath = filepath.Join(*root, qualifyPath)
	}
	latest, err := readRecord(recordPath)
	if err != nil {
		return err
	}

	var findings []VerifyFinding
	for _, def := range inputs.result.Models {
		ref := def.Provider + "/" + def.ID
		entry, qualified := latest[ref]
		if !qualified {
			findings = append(findings, VerifyFinding{
				Kind:    "unqualified",
				Model:   ref,
				Message: fmt.Sprintf("%s: no qualification entry; run `go run ./tools/team qualify %s`", ref, ref),
			})
			continue
		}
		if entry.Digest != def.Digest() {
			findings = append(findings, VerifyFinding{
				Kind:    "stale",
				Model:   ref,
				Message: fmt.Sprintf("%s: the definition changed since qualification", ref),
			})
			continue
		}
		if !passing(entry) {
			findings = append(findings, VerifyFinding{
				Kind:    "failing",
				Model:   ref,
				Message: fmt.Sprintf("%s: its qualification recorded %q", ref, entry.Outcome),
			})
		}
	}

	for _, finding := range findings {
		_, _ = fmt.Fprintf(stdout, "%s: %s\n", finding.Kind, finding.Message)
	}
	if len(findings) == 0 {
		_, err = fmt.Fprintf(stdout, "all %d emitted models qualified\n", len(inputs.result.Models))
		return err
	}
	if *strict {
		return fmt.Errorf("%d verification problem(s) across %d emitted models", len(findings), len(inputs.result.Models))
	}
	return nil
}

// passing reports whether an entry records a passing probe.
func passing(entry QualifyEntry) bool {
	return entry.Outcome == "pass"
}

// readRecord reads the qualification record as latest entry per model.
func readRecord(path string) (map[string]QualifyEntry, error) {
	latest := map[string]QualifyEntry{}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return latest, nil
		}
		return nil, fmt.Errorf("read record: %w", err)
	}
	if len(data) == 0 {
		return latest, nil
	}
	var record QualifyRecord
	if err := toml.Unmarshal(data, &record); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for _, entry := range record.Entries {
		latest[entry.Model] = entry
	}
	return latest, nil
}
