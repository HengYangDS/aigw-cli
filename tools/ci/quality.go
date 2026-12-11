package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"aigw-cli/tools/ci/projection"

	"github.com/pelletier/go-toml/v2"
)

type qualityConcern string

const (
	qualityFormat        qualityConcern = "format"
	qualityLint          qualityConcern = "lint"
	qualityType          qualityConcern = "type"
	qualityTest          qualityConcern = "test"
	qualitySecurity      qualityConcern = "security"
	qualityArchitecture  qualityConcern = "architecture"
	qualityDocumentation qualityConcern = "documentation"
	qualitySchema        qualityConcern = "schema"
	qualityWorkflow      qualityConcern = "workflow"
	qualityProjection    qualityConcern = "projection"
)

var requiredRepositoryConcerns = []qualityConcern{
	qualityFormat,
	qualityLint,
	qualityType,
	qualityTest,
	qualitySecurity,
	qualityArchitecture,
	qualityDocumentation,
	qualitySchema,
	qualityWorkflow,
	qualityProjection,
}

type qualityGate struct {
	ID         string
	Command    command
	Concerns   []qualityConcern
	SourceOnly bool
	// Fast marks a gate that a lane runs before each commit; `ci fast` runs
	// these. A marked gate reads no file that another gate writes, and the
	// marked set as a whole stays light work for the host: about a minute
	// within two cores when the mark was introduced.
	Fast bool
}

type carrierQuality struct {
	Class    string
	Required []qualityConcern
	Gates    []string
}

type qualityGraph struct {
	Gates       []qualityGate
	CommonGates []string
	Carriers    []carrierQuality
}

// selectionMatrixGate names the gate of the exhaustive selection tests, which
// a native job also runs on a platform where its pipeline runs no quality job.
const selectionMatrixGate = "selection-matrix"

// selectionMatrixCommand runs the exhaustive selection tests within the bound
// that the CUE graph also derives its job budgets from.
var selectionMatrixCommand = command{Name: "go", Args: []string{"test", "-tags=selection_matrix", "-count=1",
	fmt.Sprintf("-timeout=%dm", projection.SelectionMatrixBound/time.Minute), "./" + selectionMatrixPackage, "-run", "^TestMatrix"}}

// selectionMatrixPackage holds the exhaustive selection tests.
const selectionMatrixPackage = "internal/cli/acceptance"

var repositoryQualityGraph = qualityGraph{
	Gates: []qualityGate{
		{ID: "go-policy-schema", Command: command{Name: "golangci-lint", Args: []string{"config", "verify", "--config", ".config/checks/golangci-lint/golangci-lint.toml"}}, Concerns: []qualityConcern{qualitySchema}},
		{ID: "release-policy-schema", Command: command{Name: "goreleaser", Args: []string{"check", ".config/release/goreleaser/.goreleaser.yaml"}}, Concerns: []qualityConcern{qualitySchema}},
		{ID: "cue-format", Command: command{Name: "cue", Args: []string{"fmt", "--check", "--files", ".config/ci"}}, Concerns: []qualityConcern{qualityFormat}},
		{ID: "ci-projection", Command: command{Name: "go", Args: []string{"run", "./tools/ci", "project", "--check"}}, Concerns: []qualityConcern{qualitySchema, qualityWorkflow, qualityProjection}},
		{ID: "npm-signatures", Command: command{Name: "npm", Args: []string{"audit", "signatures"}}, Concerns: []qualityConcern{qualitySecurity}},
		{ID: "openspec", Command: command{Name: "go", Args: []string{"run", "./tools/ci", "openspec"}}, Concerns: []qualityConcern{qualityDocumentation, qualitySchema}, Fast: true},
		{ID: "text-layout", Command: command{Name: "editorconfig-checker", Args: []string{"-disable-indentation", "-disable-indent-size"}}, Concerns: []qualityConcern{qualityFormat}},
		{ID: "format", Command: command{Name: "ethos", Args: []string{"lane", "format", "--check", "--root", "."}}, Concerns: []qualityConcern{qualityFormat}},
		{ID: "markdown", Command: command{Name: "go", Args: []string{"run", "./tools/ci", "check-markdown", "."}}, Concerns: []qualityConcern{qualityLint, qualityDocumentation}, Fast: true},
		{ID: "links", Command: command{Name: "go", Args: []string{"run", "./tools/ci", "links", "."}}, Concerns: []qualityConcern{qualityDocumentation}},
		{ID: "spelling", Command: command{Name: "go", Args: []string{"run", "./tools/ci", "check-spelling", "."}}, Concerns: []qualityConcern{qualityLint, qualityDocumentation}, Fast: true},
		{ID: "toml", Command: command{Name: "go", Args: []string{"run", "./tools/ci", "check-toml", "."}}, Concerns: []qualityConcern{qualityFormat, qualitySchema}, Fast: true},
		{ID: "go-module-tidy", Command: command{Name: "go", Args: []string{"mod", "tidy", "-diff"}}, Concerns: []qualityConcern{qualityLint, qualitySchema}},
		{ID: "go-module-integrity", Command: command{Name: "go", Args: []string{"mod", "verify"}}, Concerns: []qualityConcern{qualitySecurity}},
		{ID: "vulnerabilities", Command: command{Name: "go", Args: []string{"run", "./tools/release", "scan-dependencies", ".", "build/verification/dependencies"}}, Concerns: []qualityConcern{qualitySecurity}},
		{ID: "secrets", Command: command{Name: "go", Args: []string{"run", "./tools/ci", "check-secrets", "."}}, Concerns: []qualityConcern{qualitySecurity}},
		{ID: "toolchain", Command: command{Name: "go", Args: []string{"run", "./tools/release", "validate-toolchain", "go.mod"}}, Concerns: []qualityConcern{qualitySchema}},
		{ID: "release-age", Command: command{Name: "go", Args: []string{"run", "./tools/ci", "check-release-age", "."}}, Concerns: []qualityConcern{qualitySchema, qualitySecurity}},
		{ID: "release-sources", Command: command{Name: "go", Args: []string{"run", "./tools/release", "validate-release-sources"}}, Concerns: []qualityConcern{qualitySchema, qualityProjection}},
		{ID: "changelog", Command: command{Name: "go", Args: []string{"run", "./tools/release", "validate-changelog"}}, Concerns: []qualityConcern{qualityDocumentation, qualitySchema}, Fast: true},
		{ID: "architecture", Command: command{Name: "go", Args: []string{"run", "./tools/architecture", "--root", "."}}, Concerns: []qualityConcern{qualityArchitecture}, Fast: true},
		{ID: "node-source", Command: command{Name: "node", Args: []string{"--test", "tools/ci/test/text.test.mjs", "tools/ci/test/release-age.test.mjs"}}, Concerns: []qualityConcern{qualityTest, qualitySchema}},
		{ID: "source-size", Command: command{Name: "go", Args: []string{"run", "./tools/ci", "check-source-size", "."}}, Concerns: []qualityConcern{qualityArchitecture}},
		{ID: "go-analysis", Command: command{Name: "go", Args: []string{"run", "./tools/ci", "check-go", "."}}, Concerns: []qualityConcern{qualityFormat, qualityLint, qualityType, qualitySecurity}, Fast: true},
		{ID: "client-acceptance", Command: command{Name: "go", Args: []string{"test", "-tags=client_acceptance", "./tools/release", "-run", "^(TestNativeClient(Inputs|StreamEnvelope|InferenceEnvelope|FilePreservation)|TestCodexToolLoopStopsAfterUnsuccessfulToolResult)$"}}, Concerns: []qualityConcern{qualityTest}},
		{ID: "performance-acceptance", Command: command{Name: "go", Args: []string{"test", "-tags=performance_acceptance", "./tools/release", "-run", "^TestNative(PeakMemoryBudget|MemoryRetainsInterruptedObservations|PerformanceCases|Attribution(KeepsTheProjectedReaderBoundary|SummaryRetainsItsNonqualifyingScope))$"}}, Concerns: []qualityConcern{qualityTest}},
		{ID: "dependency-acceptance", Command: command{Name: "go", Args: []string{"test", "-tags=dependency_acceptance", "./tools/ci", "-run", "^TestNativeDependencyEvidenceRetainsFindings$"}}, Concerns: []qualityConcern{qualityTest, qualitySecurity}},
		// The exhaustive tests of a client's own choice: every command in every state of the files. They run without
		// the race detector and coverage, whose run they would carry past its package limit.
		{ID: selectionMatrixGate, Command: selectionMatrixCommand, Concerns: []qualityConcern{qualityTest}},
		{ID: "workflow-lint", Command: command{Name: "go", Args: []string{"run", "./tools/ci", "check-workflows", "."}}, Concerns: []qualityConcern{qualityLint, qualitySchema, qualityWorkflow}},
		// The host's one native Go test attempt, the native resource tests included; the proof's go-behavior gate runs it.
		{ID: "coverage", Command: command{Name: "go", Args: []string{"run", "./tools/ci", "native-tests"}}, Concerns: []qualityConcern{qualityTest}, SourceOnly: true},
	},
	CommonGates: []string{"text-layout", "secrets", "architecture"},
	Carriers: []carrierQuality{
		{Class: "go-source", Required: []qualityConcern{qualityFormat, qualityLint, qualityType, qualityTest, qualitySecurity, qualityArchitecture}, Gates: []string{"spelling", "go-analysis", "source-size", "client-acceptance", "performance-acceptance", "dependency-acceptance", selectionMatrixGate, "coverage"}},
		{Class: "acceptance-scripts", Required: []qualityConcern{qualityFormat, qualityLint, qualityTest, qualitySecurity, qualityArchitecture}, Gates: []string{"spelling", "coverage"}},
		{Class: "pinned-bytes", Required: []qualityConcern{qualityFormat, qualityLint, qualityTest, qualitySecurity, qualityArchitecture}, Gates: []string{"spelling", "coverage"}},
		{Class: "native-check-adapters", Required: []qualityConcern{qualityFormat, qualityLint, qualityTest, qualitySecurity, qualityArchitecture}, Gates: []string{"format", "spelling", "npm-signatures", "node-source"}},
		{Class: "current-documentation", Required: []qualityConcern{qualityFormat, qualityLint, qualityDocumentation, qualitySecurity, qualityArchitecture}, Gates: []string{"format", "markdown", "links", "spelling", "changelog"}},
		{Class: "active-openspec", Required: []qualityConcern{qualityFormat, qualityLint, qualityDocumentation, qualitySchema, qualitySecurity, qualityArchitecture}, Gates: []string{"format", "markdown", "links", "spelling", "openspec"}},
		{Class: "archived-openspec", Required: []qualityConcern{qualityFormat, qualitySecurity, qualityArchitecture}},
		{Class: "ethos-governance", Required: []qualityConcern{qualityFormat, qualityLint, qualityTest, qualitySecurity, qualityArchitecture, qualitySchema, qualityProjection}, Gates: []string{"spelling", "toml", "ci-projection", "coverage"}},
		{Class: "ci-authority", Required: []qualityConcern{qualityFormat, qualityLint, qualityTest, qualitySecurity, qualityArchitecture, qualitySchema, qualityWorkflow, qualityProjection}, Gates: []string{"cue-format", "spelling", "ci-projection", "coverage"}},
		{Class: "ci-retention", Required: []qualityConcern{qualityFormat, qualityLint, qualitySecurity, qualityArchitecture, qualitySchema}, Gates: []string{"spelling", "toml"}},
		{Class: "ci-projection", Required: []qualityConcern{qualityFormat, qualityLint, qualityTest, qualitySecurity, qualityArchitecture, qualitySchema, qualityWorkflow, qualityProjection}, Gates: []string{"format", "spelling", "ci-projection", "workflow-lint", "coverage"}},
		{Class: "quality-policy", Required: []qualityConcern{qualityFormat, qualityLint, qualityTest, qualitySecurity, qualityArchitecture, qualitySchema}, Gates: []string{"go-policy-schema", "format", "markdown", "spelling", "toml", "vulnerabilities", "source-size", "go-analysis", "coverage"}},
		{Class: "release-policy", Required: []qualityConcern{qualityFormat, qualityLint, qualityTest, qualitySecurity, qualityArchitecture, qualitySchema, qualityProjection}, Gates: []string{"release-policy-schema", "format", "spelling", "release-sources", "coverage"}},
		{Class: "dependency-policy", Required: []qualityConcern{qualityFormat, qualityLint, qualityTest, qualitySecurity, qualityArchitecture}, Gates: []string{"format", "spelling", "release-age", "coverage"}},
		{Class: "team-manifest", Required: []qualityConcern{qualityFormat, qualityLint, qualityTest, qualitySecurity, qualityArchitecture, qualitySchema}, Gates: []string{"spelling", "toml", "coverage"}},
		{Class: "toolchain", Required: []qualityConcern{qualityFormat, qualityLint, qualityTest, qualitySecurity, qualityArchitecture, qualitySchema}, Gates: []string{"format", "spelling", "toml", "npm-signatures", "go-module-tidy", "go-module-integrity", "vulnerabilities", "dependency-acceptance", "toolchain", "release-age", "coverage"}},
		{Class: "repository-metadata", Required: []qualityConcern{qualityFormat, qualityLint, qualityTest, qualitySecurity, qualityArchitecture, qualitySchema}, Gates: []string{"format", "spelling", "release-sources", "coverage"}},
	},
}

// commands returns the commands that quality runs, in the graph's order,
// without the skipped gates.
func (graph qualityGraph) commands(skipped map[string]bool) []command {
	commands := make([]command, 0, len(graph.Gates))
	for _, gate := range graph.Gates {
		if !gate.SourceOnly && !skipped[gate.ID] {
			commands = append(commands, gate.Command)
		}
	}
	return commands
}

// fastCommands returns the commands of the gates marked fast, in the graph's
// order.
func (graph qualityGraph) fastCommands() []command {
	var commands []command
	for _, gate := range graph.Gates {
		if gate.Fast {
			labelled := gate.Command
			labelled.Gate = gate.ID
			commands = append(commands, labelled)
		}
	}
	return commands
}

// commandsExcept returns the commands that quality runs, without the named
// gates. It refuses a name that the graph does not declare and a gate that
// quality does not run.
func (graph qualityGraph) commandsExcept(except []string) ([]command, error) {
	skipped := make(map[string]bool, len(except))
	for _, id := range except {
		gate, err := graph.gate(id)
		if err != nil {
			return nil, err
		}
		if gate.SourceOnly {
			return nil, fmt.Errorf("quality does not run gate %q", id)
		}
		skipped[id] = true
	}
	return graph.commands(skipped), nil
}

// gate returns the gate that the graph declares under id.
func (graph qualityGraph) gate(id string) (qualityGate, error) {
	index := slices.IndexFunc(graph.Gates, func(gate qualityGate) bool { return gate.ID == id })
	if index < 0 {
		return qualityGate{}, fmt.Errorf("the quality graph declares no gate %q", id)
	}
	return graph.Gates[index], nil
}

func validateRepositoryQualityGraph(root string) error {
	classes, err := loadTrackedCarrierClasses(filepath.Join(root, ".config", "checks", "architecture", "policy.toml"))
	if err != nil {
		return err
	}
	return validateQualityGraph(repositoryQualityGraph, classes)
}

func loadTrackedCarrierClasses(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read architecture policy: %w", err)
	}
	var document struct {
		TrackedCarrierClasses map[string]map[string]any `toml:"tracked_carrier_classes"`
	}
	if err := toml.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("decode architecture policy: %w", err)
	}
	classes := slices.Sorted(maps.Keys(document.TrackedCarrierClasses))
	if len(classes) == 0 {
		return nil, fmt.Errorf("architecture policy declares no tracked carrier classes")
	}
	return classes, nil
}

func validateQualityGraph(graph qualityGraph, classes []string) error {
	knownConcerns := qualityConcernSet(requiredRepositoryConcerns)
	knownGates, coveredConcerns, err := indexQualityGates(graph.Gates, knownConcerns)
	if err != nil {
		return err
	}
	declaredClasses, err := uniqueCarrierClasses(classes)
	if err != nil {
		return err
	}
	common, err := resolveQualityGates(graph.CommonGates, knownGates, "common")
	if err != nil {
		return err
	}
	consumers := make(map[string]int, len(graph.Gates))
	for id := range common {
		consumers[id] = len(classes)
	}
	coveredClasses, err := validateCarrierCoverage(graph.Carriers, declaredClasses, knownConcerns, knownGates, common, consumers)
	if err != nil {
		return err
	}
	if err := requireCoveredCarriers(declaredClasses, coveredClasses); err != nil {
		return err
	}
	if err := requireGateConsumers(graph.Gates, consumers); err != nil {
		return err
	}
	if err := requireFastGates(graph.Gates); err != nil {
		return err
	}
	for _, concern := range requiredRepositoryConcerns {
		if !coveredConcerns[concern] {
			return fmt.Errorf("quality graph has no gate for repository concern %q", concern)
		}
	}
	return nil
}

func qualityConcernSet(concerns []qualityConcern) map[qualityConcern]bool {
	set := make(map[qualityConcern]bool, len(concerns))
	for _, concern := range concerns {
		set[concern] = true
	}
	return set
}

func indexQualityGates(gates []qualityGate, knownConcerns map[qualityConcern]bool) (map[string]qualityGate, map[qualityConcern]bool, error) {
	indexed := make(map[string]qualityGate, len(gates))
	covered := make(map[qualityConcern]bool, len(knownConcerns))
	for _, gate := range gates {
		if strings.TrimSpace(gate.ID) == "" || strings.TrimSpace(gate.Command.Name) == "" {
			return nil, nil, fmt.Errorf("quality gates require non-empty identities and commands")
		}
		if _, exists := indexed[gate.ID]; exists {
			return nil, nil, fmt.Errorf("duplicate quality gate %q", gate.ID)
		}
		if len(gate.Concerns) == 0 {
			return nil, nil, fmt.Errorf("quality gate %q declares no concern", gate.ID)
		}
		seen := make(map[qualityConcern]bool, len(gate.Concerns))
		for _, concern := range gate.Concerns {
			if !knownConcerns[concern] {
				return nil, nil, fmt.Errorf("quality gate %q declares unknown concern %q", gate.ID, concern)
			}
			if seen[concern] {
				return nil, nil, fmt.Errorf("quality gate %q duplicates concern %q", gate.ID, concern)
			}
			seen[concern] = true
			covered[concern] = true
		}
		indexed[gate.ID] = gate
	}
	return indexed, covered, nil
}

func uniqueCarrierClasses(classes []string) (map[string]bool, error) {
	declared := make(map[string]bool, len(classes))
	for _, class := range classes {
		if strings.TrimSpace(class) == "" || declared[class] {
			return nil, fmt.Errorf("architecture policy has an empty or duplicate carrier class %q", class)
		}
		declared[class] = true
	}
	return declared, nil
}

func validateCarrierCoverage(
	carriers []carrierQuality,
	declaredClasses map[string]bool,
	knownConcerns map[qualityConcern]bool,
	knownGates map[string]qualityGate,
	common map[string]qualityGate,
	consumers map[string]int,
) (map[string]bool, error) {
	covered := make(map[string]bool, len(carriers))
	for _, carrier := range carriers {
		if covered[carrier.Class] {
			return nil, fmt.Errorf("duplicate carrier quality coverage %q", carrier.Class)
		}
		covered[carrier.Class] = true
		if !declaredClasses[carrier.Class] {
			return nil, fmt.Errorf("unknown carrier quality coverage %q", carrier.Class)
		}
		if len(carrier.Required) == 0 {
			return nil, fmt.Errorf("carrier quality coverage %q declares no required concern", carrier.Class)
		}
		selected, err := resolveQualityGates(carrier.Gates, knownGates, carrier.Class)
		if err != nil {
			return nil, err
		}
		for id := range selected {
			consumers[id]++
		}
		maps.Copy(selected, common)
		if err := requireCarrierConcerns(carrier, selected, knownConcerns); err != nil {
			return nil, err
		}
	}
	return covered, nil
}

func requireCarrierConcerns(carrier carrierQuality, gates map[string]qualityGate, known map[qualityConcern]bool) error {
	available := make(map[qualityConcern]bool, len(known))
	for _, gate := range gates {
		for _, concern := range gate.Concerns {
			available[concern] = true
		}
	}
	required := make(map[qualityConcern]bool, len(carrier.Required))
	for _, concern := range carrier.Required {
		if !known[concern] {
			return fmt.Errorf("carrier quality coverage %q declares unknown concern %q", carrier.Class, concern)
		}
		if required[concern] {
			return fmt.Errorf("carrier quality coverage %q duplicates concern %q", carrier.Class, concern)
		}
		required[concern] = true
		if !available[concern] {
			return fmt.Errorf("carrier quality coverage %q is missing required quality concern %q", carrier.Class, concern)
		}
	}
	return nil
}

func requireCoveredCarriers(declared, covered map[string]bool) error {
	missing := make([]string, 0)
	for class := range declared {
		if !covered[class] {
			missing = append(missing, class)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	slices.Sort(missing)
	return fmt.Errorf("missing carrier quality coverage: %s", strings.Join(missing, ", "))
}

func requireGateConsumers(gates []qualityGate, consumers map[string]int) error {
	for _, gate := range gates {
		if consumers[gate.ID] == 0 {
			return fmt.Errorf("quality gate has no carrier consumer: %s", gate.ID)
		}
	}
	return nil
}

// requireFastGates refuses a graph that marks no gate fast, which would leave a
// lane's commits unchecked while `ci fast` passes, and a fast gate that only
// the source check runs, which is the whole native test attempt.
func requireFastGates(gates []qualityGate) error {
	fast := 0
	for _, gate := range gates {
		if gate.Fast && gate.SourceOnly {
			return fmt.Errorf("quality gate %q is fast but only the source check runs it", gate.ID)
		}
		if gate.Fast {
			fast++
		}
	}
	if fast == 0 {
		return fmt.Errorf("the quality graph marks no gate fast")
	}
	return nil
}

func resolveQualityGates(ids []string, gates map[string]qualityGate, owner string) (map[string]qualityGate, error) {
	selected := make(map[string]qualityGate, len(ids))
	for _, id := range ids {
		if _, duplicate := selected[id]; duplicate {
			return nil, fmt.Errorf("quality coverage %q duplicates gate %q", owner, id)
		}
		gate, exists := gates[id]
		if !exists {
			return nil, fmt.Errorf("quality coverage %q references unknown quality gate %q", owner, id)
		}
		selected[id] = gate
	}
	return selected, nil
}
