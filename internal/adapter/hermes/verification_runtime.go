package hermes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"aigw-cli/internal/platform/process"

	"github.com/Masterminds/semver/v3"
)

// nativeRepair is the remedy that a refusal names: Hermes's own repair of its
// recorded dependency environment, which AIGW never runs.
const nativeRepair = "run `hermes pm repair`"

// namedInstallStateRelease is the first Hermes release whose start-up honours
// HERMES_INSTALL_STATE_DIR. An earlier release ignores the variable, so from
// the verification home it would still repair from and collect the operator's
// installation.
const namedInstallStateRelease = "0.23.5"

var errUnsupportedHermes = errors.New("the installed Hermes records no release of " + namedInstallStateRelease + " or later, the first that runs on a private install-state folder; update Hermes; verification is not started")

var errNoRuntimeCommand = errors.New("the installed Hermes launcher did not report a start-up command that AIGW can run in isolation; verification is not started")

// runtimeCommand is the command that the installed launcher reports for
// itself through --print-runtime-command: [python, -I, -c, bootstrap, ...].
// Its bootstrap puts the launcher's checkout first on the module path.
type runtimeCommand struct {
	// arguments follow the interpreter, the bootstrap among them.
	arguments []string
	checkout  string
}

// checkoutInsertion is how the bootstrap names its checkout on POSIX:
// sys.path.insert(0, <the checkout as a Python string>).
var checkoutInsertion = regexp.MustCompile(`sys\.path\.insert\(0, ('(?:[^'\\]|\\.)*'|"(?:[^"\\]|\\.)*")\)`)

// parseRuntimeCommand reads what the launcher printed. A command that is not
// a Hermes start-up command refuses: AIGW cannot then start Hermes on an
// interpreter of its own without guessing.
func parseRuntimeCommand(output []byte) (runtimeCommand, error) {
	var command []string
	if err := json.Unmarshal(output, &command); err != nil || len(command) < 4 || command[1] != "-I" || command[2] != "-c" {
		return runtimeCommand{}, errNoRuntimeCommand
	}
	match := checkoutInsertion.FindStringSubmatch(command[3])
	if match == nil {
		return runtimeCommand{}, errNoRuntimeCommand
	}
	checkout, ok := pythonString(match[1])
	if !ok || !filepath.IsAbs(checkout) {
		return runtimeCommand{}, errNoRuntimeCommand
	}
	return runtimeCommand{arguments: command[1:], checkout: checkout}, nil
}

// pythonString decodes a Python string literal as repr writes one: quoted,
// with backslash escapes for the quote, the backslash, three control
// characters, and other unprintable characters by their code points.
func pythonString(literal string) (string, bool) {
	var text strings.Builder
	body := literal[1 : len(literal)-1]
	for i := 0; i < len(body); {
		if body[i] != '\\' {
			text.WriteByte(body[i])
			i++
			continue
		}
		if i+1 == len(body) {
			return "", false
		}
		escape, width := body[i+1], map[byte]int{'x': 2, 'u': 4, 'U': 8}[body[i+1]]
		switch {
		case width > 0 && i+2+width <= len(body):
			digits := body[i+2 : i+2+width]
			point, err := strconv.ParseInt(digits, 16, 32)
			if err != nil || strings.Trim(digits, "0123456789abcdefABCDEF") != "" || point < 0 || point > unicode.MaxRune {
				return "", false
			}
			text.WriteRune(rune(point))
			i += 2 + width
			continue
		case strings.IndexByte(`\'"`, escape) >= 0:
			text.WriteByte(escape)
		case strings.IndexByte("ntr", escape) >= 0:
			text.WriteByte("\n\t\r"[strings.IndexByte("ntr", escape)])
		default:
			return "", false
		}
		i += 2
	}
	return text.String(), true
}

// selectedGeneration is the dependency generation that the installation of
// checkout records as selected, the folder that holds the recorded
// environment, and that environment's name in it. The installation is the
// one, under the configured data root and then under the data root that holds
// the checkout, whose inputs/.project-root names the checkout. A selection
// that is absent, missing or outside its installation refuses, naming
// Hermes's own repair.
func selectedGeneration(dataRoot, checkout string) (generation, environment string, err error) {
	install, err := checkoutInstall(dataRoot, checkout)
	if err != nil {
		return "", "", err
	}
	var facts struct {
		Packages struct {
			Venv struct {
				Environment string `json:"environment"`
			} `json:"venv"`
		} `json:"packages"`
	}
	data, err := os.ReadFile(filepath.Join(install, "facts.json"))
	if err != nil || json.Unmarshal(data, &facts) != nil || facts.Packages.Venv.Environment == "" {
		return "", "", errors.New("the configured Hermes installation records no dependency environment; " + nativeRepair)
	}
	venv, err := filepath.EvalSymlinks(facts.Packages.Venv.Environment)
	if err != nil {
		return "", "", errors.New("the dependency environment that Hermes selected is missing; " + nativeRepair)
	}
	environments, err := filepath.EvalSymlinks(filepath.Join(install, "environments"))
	if err != nil || filepath.Dir(filepath.Dir(venv)) != environments {
		return "", "", errors.New("the dependency environment that Hermes selected lies outside its installation; " + nativeRepair)
	}
	if info, err := os.Stat(filepath.Join(venv, "pyvenv.cfg")); err != nil || !info.Mode().IsRegular() {
		return "", "", errors.New("the dependency environment that Hermes selected is incomplete; " + nativeRepair)
	}
	return filepath.Dir(venv), filepath.Base(venv), nil
}

// requireNamedInstallState reads the release that the checkout's install stamp
// records, Hermes's own record of its version, and refuses a release before
// the named install-state folder, or a stamp it cannot read.
func requireNamedInstallState(checkout string) error {
	// The checkout resolves through any link before its stamp is read, so the
	// stamp and the installation record that verification matches name the
	// same directory.
	resolved, err := filepath.EvalSymlinks(checkout)
	if err != nil {
		return errUnsupportedHermes
	}
	var stamp struct {
		BaseVersion string `json:"baseVersion"`
	}
	data, err := os.ReadFile(filepath.Join(resolved, "install-stamp.json"))
	if err != nil || json.Unmarshal(bytes.TrimPrefix(data, []byte("\uFEFF")), &stamp) != nil {
		return errUnsupportedHermes
	}
	release, err := semver.StrictNewVersion(stamp.BaseVersion)
	if err != nil || release.LessThan(semver.MustParse(namedInstallStateRelease)) {
		return errUnsupportedHermes
	}
	return nil
}

// checkoutInstall finds the installation folder whose record names checkout.
// Two installations of one data root that record it leave the selection
// ambiguous, and verification refuses rather than choose one.
func checkoutInstall(dataRoot, checkout string) (string, error) {
	resolved, err := filepath.EvalSymlinks(checkout)
	if err != nil {
		return "", errors.New("cannot resolve the installed Hermes checkout")
	}
	// The fallback data root is the checkout's parent as the launcher gave
	// it; without trimming, a trailing separator would make it the checkout.
	parent := filepath.Dir(strings.TrimRight(checkout, string(os.PathSeparator)))
	if strings.TrimRight(checkout, string(os.PathSeparator)) == "" {
		parent = filepath.Dir(checkout)
	}
	for _, root := range slices.Compact([]string{dataRoot, parent}) {
		installs := filepath.Join(root, "installs")
		entries, err := os.ReadDir(installs)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", errors.New("cannot read the installed Hermes dependency state")
		}
		var matches []string
		for _, entry := range entries {
			install := filepath.Join(installs, entry.Name())
			info, err := os.Stat(install)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return "", errors.New("cannot read the installed Hermes dependency state")
			}
			if !info.IsDir() {
				continue
			}
			recorded, err := os.ReadFile(filepath.Join(install, "inputs", ".project-root"))
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return "", errors.New("cannot read the installed Hermes dependency state")
			}
			named, err := filepath.EvalSymlinks(strings.TrimSpace(strings.TrimPrefix(string(recorded), "\uFEFF")))
			if err == nil && named == resolved {
				matches = append(matches, install)
			}
		}
		switch len(matches) {
		case 0:
			continue
		case 1:
			return matches[0], nil
		default:
			return "", errors.New("more than one Hermes installation records the installed checkout; verification is not started")
		}
	}
	return "", errors.New("no Hermes installation records the installed checkout; " + nativeRepair)
}

// reportedRuntimeCommand asks the installed launcher program for its start-up
// command, from the home, in the verification environment. The launcher
// prints its command and exits before Hermes's own start-up runs.
func reportedRuntimeCommand(ctx context.Context, runner process.VerificationRunner, program, home string, environment []string) (runtimeCommand, error) {
	output, _, err := runner.RunCaptureStreams(ctx, process.Plan{Executable: program, Directory: home, Env: environment, Args: []string{"--print-runtime-command", "--"}})
	if err != nil {
		return runtimeCommand{}, errors.Join(errNoRuntimeCommand, ctx.Err())
	}
	return parseRuntimeCommand(output)
}
