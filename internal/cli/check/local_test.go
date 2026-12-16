package check

import (
	"errors"
	"io/fs"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"aigw-cli/internal/adapter/claude"
	"aigw-cli/internal/adapter/codex"
	"aigw-cli/internal/adapter/discovery"
	domainreadiness "aigw-cli/internal/app/readiness"
	"aigw-cli/internal/platform/processtest"
)

// recordingDiscovery records the clients that each discovery observes, and
// finds none of them installed.
type recordingDiscovery struct{ calls *[][]string }

func (d recordingDiscovery) Discover(clients ...string) discovery.Result {
	*d.calls = append(*d.calls, slices.Clone(clients))
	return discovery.Result{}
}

// A variable that competes with AIGW's Token fails the local depth by its
// exact name; another spelling hands a client nothing.
func TestEnvironmentCheckNamesACompetingVariableAsTheClientReadsIt(t *testing.T) {
	environment := []string{"PATH=/usr/bin", "anthropic_api_key=sk-other", "Openai_Api_Key=sk-other", "ANTHROPIC_AUTH_TOKEN=", "ANTHROPIC_CUSTOM_HEADERS="}
	if got := environmentCheck(environment); got.State != checkPassed {
		t.Fatalf("another spelling: %+v", got)
	}
	if got := environmentCheck([]string{"ANTHROPIC_API_KEY=sk-other", "OPENAI_API_KEY=sk-other"}); got.State != checkFailed ||
		got.Detail != "ANTHROPIC_API_KEY and OPENAI_API_KEY are set in the environment, which a client may send instead of, or beside, the Token that AIGW gives it" ||
		got.fix != "Remove ANTHROPIC_API_KEY and OPENAI_API_KEY from the environment that starts your clients." {
		t.Fatalf("two exact names: %+v", got)
	}
	if got := environmentCheck([]string{"ANTHROPIC_API_KEY=sk-other"}); got.State != checkFailed || !strings.HasPrefix(got.Detail, "ANTHROPIC_API_KEY is set") {
		t.Fatalf("the exact name: %+v", got)
	}
	// A gateway's routing header is reported by its variable's name, and its
	// value, which may carry a tenant or an authorization, never appears.
	if got := environmentCheck([]string{"ANTHROPIC_CUSTOM_HEADERS=X-Tenant: secret-tenant"}); got.State != checkFailed ||
		!strings.HasPrefix(got.Detail, "ANTHROPIC_CUSTOM_HEADERS is set") || strings.Contains(got.Detail+got.fix, "secret-tenant") {
		t.Fatalf("a custom header: %+v", got)
	}
}

// A check of Codex discovers Codex alone, whether its files wait for it to be
// installed or one of its configuration files is missing: it looks for no
// other client's executable or files, although Claude Code is enabled too,
// and sends no request for a client whose local depth failed.
func TestOneClientCheckDiscoversThatClientAlone(t *testing.T) {
	for _, executable := range []string{"", processtest.Program(t, "/opt/codex")} {
		t.Run("executable="+executable, func(t *testing.T) {
			runtime, cfg, _ := configuredRuntime(t)
			cfg.SetClientActivation(codex.ID, true, executable, []string{filepath.Join(t.TempDir(), "missing", "config.toml")})
			cfg.SetClientActivation(claude.ID, true, "", nil)
			save(t, runtime, cfg)
			var calls [][]string
			runtime.Discovery = recordingDiscovery{calls: &calls}
			runtime.HTTP = roundTripFunc(func(request *http.Request) (*http.Response, error) {
				t.Fatalf("a check of a client whose files wait sent %s", request.URL)
				return nil, nil
			})
			if err := execute(runtime, codex.ID, "--json"); err == nil {
				t.Fatal("a check of a client without its files passed")
			}
			if len(calls) == 0 {
				t.Fatal("the check did not look for Codex")
			}
			for _, call := range calls {
				if !slices.Equal(call, []string{codex.ID}) {
					t.Fatalf("a one-client check discovered %q; calls = %q", call, calls)
				}
			}
		})
	}
}

// With no client enabled and a credential backend that cannot say which
// provider has a Token, the fix acts on the backend: activation's own step,
// this check's local depth, would fail the same way.
func TestCheckWithoutAClientNamesTheBackendItCannotObserve(t *testing.T) {
	runtime, _, out := configuredRuntime(t)
	secrets(t, runtime).existsErr = errors.New("locked")
	if err := execute(runtime, "--json"); err == nil {
		t.Fatal("a check without an enabled client passed")
	}
	doc := decode(t, out)
	if doc.State != domainreadiness.Unavailable || doc.NextAction != "" || doc.NextDetail != backendFix || len(doc.Clients) != 0 {
		t.Fatalf("a check without a client and an unobservable backend = %+v", doc)
	}
}

// A sandbox that denies the read of AIGW's Token folder gets the generic
// denial fix naming the folder, not a request to unlock a credential store.
func TestCheckNamesADeniedTokenFolder(t *testing.T) {
	runtime, cfg, out := configuredRuntime(t)
	cfg.SetClientActivation(codex.ID, true, processtest.Program(t, "/opt/codex"), nil)
	save(t, runtime, cfg)
	runtime.Discovery = recordingDiscovery{calls: new([][]string)}
	tokens := filepath.Join(runtime.Host.Home, "aigw", "secrets", "tokens")
	secrets(t, runtime).existsErr = &fs.PathError{Op: "lstat", Path: tokens, Err: syscall.EPERM}
	if err := execute(runtime, codex.ID, "--json"); err == nil {
		t.Fatal("a check that cannot read the Token folder passed")
	}
	text := out.String()
	for _, want := range []string{"~/aigw/secrets/tokens cannot be read", "forbids this operation on ~/aigw/secrets/tokens; allow it"} {
		if !strings.Contains(text, want) {
			t.Errorf("the document lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "unlock") || strings.Contains(text, runtime.Host.Home) {
		t.Errorf("the document names an unlock or the absolute home:\n%s", text)
	}
}
