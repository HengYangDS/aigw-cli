package codex

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/platform"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
)

// refuseUnrecordedProvider refuses, before any write, a Codex file that holds
// content AIGW wrote while AIGW keeps no record of it. AIGW cannot prove that
// content is its own, so it neither adopts it nor writes a second provider
// table, which Codex would refuse to read. The record restored from a copy
// proves the content; taking AIGW's content out lets a first projection begin
// again.
func refuseUnrecordedProvider(config, state, catalog platform.FileSnapshot, configPath, statePath string) error {
	content := unrecordedContent(config, state)
	if content == "" {
		return nil
	}
	record, fileName := filepath.Base(statePath), filepath.Base(configPath)
	remedy := fmt.Sprintf("Restore %s in its folder from a copy of it, or take the [model_providers.%s] table and the lines marked \"# managed by AIGW\" out of %s", record, modelProviderAIGW, fileName)
	if catalog.Exists {
		remedy += ", and delete its model catalog " + filepath.Base(codexCatalogPath(configPath))
	}
	return adapter.NewConflictError(
		fmt.Sprintf("Codex file %s already holds AIGW's %s, but AIGW's record of it, %s, is missing; refusing to adopt it or write a second one", fileName, content, record),
		adapter.ThenRun(remedy),
		nil,
	)
}

// catalogBesideConfig reads AIGW's model catalog beside the canonical form of
// configPath, where reconciliation writes it, for a refusal that names it.
func catalogBesideConfig(configPath string) platform.FileSnapshot {
	path := codexCatalogPath(configPath)
	if resolved, err := platform.CanonicalPath(configPath); err == nil {
		path = codexCatalogPath(resolved)
	}
	catalog, err := platform.CaptureFileSnapshot(path)
	if err != nil {
		return platform.FileSnapshot{}
	}
	return catalog
}

// catalogCoupledToRecord is the clause a refusal adds when AIGW's model
// catalog sits beside the Codex file: deleting the record alone would leave
// the catalog, and a first projection refuses to overwrite a file there that
// no record proves is AIGW's.
func catalogCoupledToRecord(configPath string, catalog platform.FileSnapshot) string {
	if !catalog.Exists {
		return ""
	}
	return " and its model catalog " + filepath.Base(codexCatalogPath(configPath))
}

// refuseUnrecordedWithdrawal refuses a withdrawal from a Codex file that
// still holds content AIGW wrote while AIGW's record of it is missing.
func refuseUnrecordedWithdrawal(config, state platform.FileSnapshot, configPath, statePath string) error {
	content := unrecordedContent(config, state)
	if content == "" {
		return nil
	}
	return adapter.UnrecordedWithdrawal("Codex", configPath, statePath, content,
		"take the [model_providers."+modelProviderAIGW+"] table and the lines marked \"# managed by AIGW\" out of "+filepath.Base(configPath)+" yourself")
}

// unrecordedContent names the content in a Codex configuration that AIGW
// wrote while its record of the file is missing, or nothing.
func unrecordedContent(config, state platform.FileSnapshot) string {
	if !config.Exists || state.Exists {
		return ""
	}
	return aigwContent(config.Data)
}

// aigwContent names the content that a Codex configuration holds that AIGW
// wrote: the provider table it projects, a line it marks as managed, or both.
// A file the TOML parser rejects is read by its table headers and lines, so
// the refusal of unrecorded content never depends on the file parsing.
func aigwContent(config []byte) string {
	table := hasAIGWProviderTable(config)
	marked := slices.ContainsFunc(strings.Split(string(config), "\n"), managedLine)
	switch {
	case table && marked:
		return "provider table [model_providers." + modelProviderAIGW + "] and a line marked \"# managed by AIGW\""
	case table:
		return "provider table [model_providers." + modelProviderAIGW + "]"
	case marked:
		return "line marked \"# managed by AIGW\""
	}
	return ""
}

// hasAIGWProviderTable reports whether config declares the provider table
// AIGW projects. A file that does not parse is read by its table headers.
func hasAIGWProviderTable(config []byte) bool {
	var document map[string]any
	if err := toml.Unmarshal(config, &document); err == nil {
		providers, ok := document["model_providers"].(map[string]any)
		if !ok {
			return false
		}
		_, present := providers[modelProviderAIGW]
		return present
	}
	header := "[model_providers." + modelProviderAIGW
	for line := range strings.SplitSeq(string(config), "\n") {
		line, _, _ = strings.Cut(line, "#")
		line = strings.Join(strings.Fields(line), "")
		if line == header+"]" || strings.HasPrefix(line, header+".") {
			return true
		}
	}
	return false
}

// requireParsableCodexConfig refuses Codex settings that the TOML parser
// rejects: a write never leaves a file that Codex cannot read, and a
// withdrawal never assumes that a file it cannot read holds none of AIGW's
// content.
func requireParsableCodexConfig(text string) error {
	var document map[string]any
	if err := toml.Unmarshal([]byte(text), &document); err != nil {
		return fmt.Errorf("Codex config does not parse as TOML: %w", err)
	}
	return nil
}

// refuseRepeatedProvider refuses a Codex file that declares the provider table
// AIGW projects more than once, which Codex cannot read. AIGW 0.6.1 and
// earlier wrote one when AIGW's record was missing. Only one of the tables is
// AIGW's, so the operator keeps the right one by hand.
func refuseRepeatedProvider(text, provider string) error {
	var parser unstable.Parser
	parser.Reset([]byte(text))
	headers := 0
	for parser.NextExpression() {
		node := parser.Expression()
		if node.Kind != unstable.Table && node.Kind != unstable.ArrayTable {
			continue
		}
		keys := node.Key()
		if !keys.Next() || string(keys.Node().Data) != "model_providers" || !keys.Next() || string(keys.Node().Data) != provider || keys.Next() {
			continue
		}
		headers++
	}
	if err := parser.Error(); err != nil {
		return fmt.Errorf("parse Codex provider tables: %w", err)
	}
	if headers < 2 {
		return nil
	}
	return adapter.NewConflictError(
		fmt.Sprintf("Codex config declares [model_providers.%s] %d times, so Codex cannot read it", provider, headers),
		adapter.ThenRun(fmt.Sprintf("Keep one [model_providers.%s] table in config.toml, the one between AIGW's markers, and remove the others", provider)),
		nil,
	)
}
