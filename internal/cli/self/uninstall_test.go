package self

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"aigw-cli/internal/adapter/claude"
	"aigw-cli/internal/adapter/discovery"
	"aigw-cli/internal/app/synchronization"
	"aigw-cli/internal/cli/invocation"
	"aigw-cli/internal/clients"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/secret"
	"aigw-cli/internal/store"
	"aigw-cli/internal/terminal"
)

// hostAt observes home as the user's home directory, so Claude Code's settings
// file is home/.claude/settings.json.
func hostAt(home string) discovery.Host {
	return discovery.Host{GOOS: runtime.GOOS, Home: home, Env: map[string]string{"HOME": home}}
}

func TestUninstallCommandDefaultsToRunningExecutableAndReportsFailure(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "aigw")
	if err := os.WriteFile(target, []byte("current"), 0o755); err != nil {
		t.Fatal(err)
	}
	out := new(bytes.Buffer)
	command := newUninstallCommand(invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{}, Executable: target, Out: out})
	command.SetArgs(nil)
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("target remains: %v", err)
	}
	if !strings.Contains(out.String(), "the stored Tokens were kept") || strings.Contains(out.String(), "credential reader") {
		t.Fatalf("output = %q", out.String())
	}
	command = newUninstallCommand(invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{}, Executable: ""})
	command.SetArgs(nil)
	if err := command.Execute(); err == nil || !strings.Contains(err.Error(), "target is empty") {
		t.Fatalf("empty target error = %v", err)
	}
}

func TestUninstallCommandHandlesConfigurationAndWithdrawalFailures(t *testing.T) {
	t.Run("configuration load", func(t *testing.T) {
		root := t.TempDir()
		command := newUninstallCommand(invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{}, Executable: filepath.Join(root, "aigw"), Config: store.NewStore(root, clients.Admission())})
		command.SetArgs(nil)
		if err := command.Execute(); err == nil {
			t.Fatal("uninstall succeeded despite an unreadable configuration path")
		}
	})

	t.Run("configuration inspection", func(t *testing.T) {
		root := t.TempDir()
		target := filepath.Join(root, "aigw")
		if err := os.WriteFile(target, []byte("current"), 0o755); err != nil {
			t.Fatal(err)
		}
		command := newUninstallCommand(invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{},
			Executable: target,
			Config:     store.NewStore(filepath.Join(root, "invalid")+"\x00configuration.toml", clients.Admission()),
		})
		command.SetArgs(nil)
		if err := command.Execute(); err == nil || !strings.Contains(err.Error(), "inspect AIGW configuration") {
			t.Fatalf("configuration inspection error = %v", err)
		}
		if _, err := os.Stat(target); err != nil {
			t.Fatalf("program was removed after failed configuration inspection: %v", err)
		}
	})

	t.Run("client withdrawal", func(t *testing.T) {
		root := t.TempDir()
		target := filepath.Join(root, "aigw")
		if err := os.WriteFile(target, []byte("current"), 0o755); err != nil {
			t.Fatal(err)
		}
		configStore := store.NewStore(filepath.Join(root, "configuration.toml"), clients.Admission())
		cfg := domain.NewConfig(clients.Admission())
		cfg.Providers["gateway"] = domain.Provider{Label: "Gateway", Endpoints: domain.Endpoints{Anthropic: "https://gateway.test"}}
		cfg.Models[domain.NewModelRef("gateway", "claude-test")] = domain.Model{
			Label: "Claude", Provider: "gateway", Family: "claude-test", ID: "claude-test",
			Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolAnthropic: {}},
		}
		cfg.SetSelectedModel(claude.ID, domain.NewModelRef("gateway", "claude-test"), "")
		cfg.SetClientActivation(claude.ID, true, "/opt/claude", nil)
		if err := configStore.Save(cfg); err != nil {
			t.Fatal(err)
		}
		blockedHome := filepath.Join(root, "blocked")
		if err := os.MkdirAll(filepath.Join(blockedHome, ".claude", "settings.json"), 0o700); err != nil {
			t.Fatal(err)
		}
		command := newUninstallCommand(invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{},
			Executable: target,
			Config:     configStore,
			Host:       hostAt(blockedHome),
		})
		command.SetArgs(nil)
		if err := command.Execute(); err == nil {
			t.Fatal("uninstall succeeded despite failed client withdrawal")
		}
		if _, err := os.Stat(target); err != nil {
			t.Fatalf("program was removed after failed client withdrawal: %v", err)
		}
	})
}

// TestUninstallRemovesOwnedReadersAndKeepsForeignEntries withdraws every
// client without a configuration, which enables none, and so removes the owned
// versioned reader pairs beside the running program's reader while a foreign
// entry in the same credential folder stays and is named.
func TestUninstallRemovesOwnedReadersAndKeepsForeignEntries(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		t.Fatal(err)
	}
	invoker := filepath.Join(root, "invoker", "aigw")
	writeProgram(t, invoker, "previous")
	predecessorReader, err := versionedReaderPath(dataDir, invoker, "aigw")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ensureReader(invoker, predecessorReader); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(invoker, []byte("current"), 0o700); err != nil {
		t.Fatal(err)
	}
	currentReader, err := versionedReaderPath(dataDir, invoker, "aigw")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ensureReader(invoker, currentReader); err != nil {
		t.Fatal(err)
	}
	namespace := filepath.Dir(filepath.Dir(currentReader))
	foreign := filepath.Join(namespace, "notes.txt")
	if err := os.WriteFile(foreign, []byte("foreign"), 0o600); err != nil {
		t.Fatal(err)
	}
	readers := &synchronization.CredentialReaders{}
	out := new(bytes.Buffer)
	command := newUninstallCommand(invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{},
		Executable: invoker, ResolveCredentialPath: func() (string, error) { return currentReader, nil },
		Readers: readers, Out: out,
		Config: store.NewStore(filepath.Join(root, "aigw.toml"), clients.Admission()),
	})
	command.SetArgs(nil)
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(invoker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("uninstall retained the running program: %v", err)
	}
	for _, path := range []string{currentReader, currentReader + ".sha256", predecessorReader, predecessorReader + ".sha256",
		filepath.Dir(currentReader), filepath.Dir(predecessorReader)} {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("uninstall retained owned reader path %s: %v", path, err)
		}
	}
	if data, err := os.ReadFile(foreign); err != nil || string(data) != "foreign" {
		t.Fatalf("uninstall changed a foreign entry: %q, %v", data, err)
	}
	if !strings.Contains(out.String(), "Removed 2 versioned credential readers") || !strings.Contains(out.String(), "from "+namespace) ||
		!strings.Contains(out.String(), "Kept "+foreign) {
		t.Fatalf("output does not report the reader prune:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "No AIGW client settings were found; removed the program and its rollback copy") {
		t.Fatalf("success line does not say that no AIGW client settings were found:\n%s", out.String())
	}
	result, preview, pruneErr, ok := readers.Result()
	if !ok || preview || pruneErr != nil || len(result.Removed) != 2 || len(result.Kept) != 1 || result.Kept[0].Path != foreign {
		t.Fatalf("recorded prune = %+v, preview=%v, err=%v, ok=%v", result, preview, pruneErr, ok)
	}
}

// TestUninstallReportsKeptReadersBesideRemovedProgram keeps an owned reader
// pair that cannot be removed: the withdrawal stays committed and the program
// is removed, and the result reports the kept entry and fails.
func TestUninstallReportsKeptReadersBesideRemovedProgram(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("folder permissions do not bind root")
	}
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		t.Fatal(err)
	}
	invoker := filepath.Join(root, "invoker", "aigw")
	writeProgram(t, invoker, "current")
	reader, err := versionedReaderPath(dataDir, invoker, "aigw")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ensureReader(invoker, reader); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Dir(reader), 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Dir(reader), 0o700) })
	out := new(bytes.Buffer)
	command := newUninstallCommand(invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{},
		Executable: invoker, ResolveCredentialPath: func() (string, error) { return reader, nil },
		Readers: &synchronization.CredentialReaders{}, Out: out,
		Config: store.NewStore(filepath.Join(root, "aigw.toml"), clients.Admission()),
	})
	command.SetArgs([]string{"--json"})
	err = command.Execute()
	if err == nil || !strings.Contains(err.Error(), "Retired credential readers were kept") {
		t.Fatalf("uninstall error = %v", err)
	}
	if impact := terminal.ProblemFor(err).Impact; impact != "No AIGW client settings were found; the kept entries remain in "+filepath.Dir(filepath.Dir(reader))+"." {
		t.Fatalf("reader prune failure impact = %q", impact)
	}
	var document struct {
		OK                bool `json:"ok"`
		ProgramFound      bool `json:"program_found"`
		CredentialReaders *struct {
			Folder  string   `json:"folder"`
			Removed []string `json:"removed"`
			Kept    []struct {
				Path string `json:"path"`
				Size int64  `json:"size"`
			} `json:"kept"`
		} `json:"credential_readers"`
	}
	if err := json.Unmarshal(out.Bytes(), &document); err != nil {
		t.Fatalf("document %q: %v", out.String(), err)
	}
	if document.OK || !document.ProgramFound || document.CredentialReaders == nil ||
		document.CredentialReaders.Folder != filepath.Dir(filepath.Dir(reader)) ||
		len(document.CredentialReaders.Removed) != 0 || len(document.CredentialReaders.Kept) != 1 ||
		document.CredentialReaders.Kept[0].Path != filepath.Dir(reader) || document.CredentialReaders.Kept[0].Size == 0 {
		t.Fatalf("document = %s", out.String())
	}
	if _, err := os.Lstat(invoker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a reader prune failure kept the program: %v", err)
	}
	if _, err := os.Stat(reader); err != nil {
		t.Fatalf("the kept reader is gone: %v", err)
	}
}

// TestUninstallReportsTheReaderFolderWhenScanRefuses keeps the folder that a
// scan or prune failure reports: an unreadable namespace is still named in the
// impact, the JSON document and the next step.
func TestUninstallReportsTheReaderFolderWhenScanRefuses(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		t.Fatal(err)
	}
	invoker := filepath.Join(root, "invoker", "aigw")
	writeProgram(t, invoker, "current")
	reader, err := versionedReaderPath(dataDir, invoker, "aigw")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ensureReader(invoker, reader); err != nil {
		t.Fatal(err)
	}
	namespace := filepath.Dir(filepath.Dir(reader))
	if err := os.Chmod(namespace, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(namespace, 0o700) })
	out := new(bytes.Buffer)
	command := newUninstallCommand(invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{},
		Executable: invoker, ResolveCredentialPath: func() (string, error) { return reader, nil },
		Readers: &synchronization.CredentialReaders{}, Out: out,
		Config: store.NewStore(filepath.Join(root, "aigw.toml"), clients.Admission()),
	})
	command.SetArgs([]string{"--json"})
	err = command.Execute()
	if err == nil || !strings.Contains(err.Error(), "Retired credential readers were kept") {
		t.Fatalf("uninstall error = %v", err)
	}
	if impact := terminal.ProblemFor(err).Impact; impact != "No AIGW client settings were found; the kept entries remain in "+namespace+"." {
		t.Fatalf("reader prune failure impact = %q", impact)
	}
	var document struct {
		NextDetail        string `json:"next_detail"`
		CredentialReaders *struct {
			Folder string `json:"folder"`
		} `json:"credential_readers"`
	}
	if err := json.Unmarshal(out.Bytes(), &document); err != nil {
		t.Fatalf("document %q: %v", out.String(), err)
	}
	if document.CredentialReaders == nil || document.CredentialReaders.Folder != namespace || !strings.Contains(document.NextDetail, namespace) {
		t.Fatalf("document does not name the reader folder %s: %s", namespace, out.String())
	}
	if _, err := os.Stat(reader); err != nil {
		t.Fatalf("the refused scan removed the reader: %v", err)
	}
}

// TestUninstallReportsRemovedClientSettingsBesideKeptReaders withdraws
// Claude Code's projected settings from a configured home while an owned
// reader pair is locked: the success line says the client settings were
// removed, and the reader failure's impact says so too.
func TestUninstallReportsRemovedClientSettingsBesideKeptReaders(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("folder permissions do not bind root")
	}
	root := t.TempDir()
	home := filepath.Join(root, "home")
	settings := filepath.Join(home, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settings), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settings, []byte(`{"theme":"dark"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	executable := filepath.Join(root, "bin", "aigw")
	writeProgram(t, executable, "current")
	cfg := domain.NewConfig(clients.Admission())
	cfg.Providers["gateway"] = domain.Provider{Label: "Gateway", Endpoints: domain.Endpoints{Anthropic: "https://gateway.test"}}
	cfg.Models[domain.NewModelRef("gateway", "claude-test")] = domain.Model{Label: "Claude", Provider: "gateway", Family: "claude-test", ID: "claude-test", Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolAnthropic: {}}}
	cfg.SetSelectedModel(claude.ID, domain.NewModelRef("gateway", "claude-test"), "")
	cfg.SetClientActivation(claude.ID, true, executable, nil)
	selected, err := cfg.ResolveRuntime(claude.ID, domain.ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := claude.ReconcileSettings(settings, false, selected, executable, ""); err != nil {
		t.Fatal(err)
	}
	configStore := store.NewStore(filepath.Join(root, "configuration.toml"), clients.Admission())
	if err := configStore.Save(cfg); err != nil {
		t.Fatal(err)
	}
	reader, err := versionedReaderPath(filepath.Join(root, "data"), executable, "aigw")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ensureReader(executable, reader); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Dir(reader), 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Dir(reader), 0o700) })
	out := new(bytes.Buffer)
	command := newUninstallCommand(invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{},
		Executable: executable, Host: hostAt(home),
		ResolveCredentialPath: func() (string, error) { return reader, nil },
		Readers:               &synchronization.CredentialReaders{}, Out: out,
		Config: configStore,
	})
	command.SetArgs(nil)
	err = command.Execute()
	if err == nil || !strings.Contains(err.Error(), "Retired credential readers were kept") {
		t.Fatalf("uninstall error = %v\n%s", err, out)
	}
	if !strings.Contains(out.String(), "Removed AIGW's client settings, the program and its rollback copy") {
		t.Fatalf("success line does not say that the client settings were removed:\n%s", out.String())
	}
	if impact := terminal.ProblemFor(err).Impact; impact != "The client settings were removed; the kept entries remain in "+filepath.Dir(filepath.Dir(reader))+"." {
		t.Fatalf("reader prune failure impact = %q", impact)
	}
	restoredData, err := os.ReadFile(settings)
	if err != nil {
		t.Fatal(err)
	}
	var restored map[string]any
	if err := json.Unmarshal(restoredData, &restored); err != nil {
		t.Fatal(err)
	}
	if len(restored) != 1 || restored["theme"] != "dark" {
		t.Fatalf("Claude settings after withdrawal = %v; want only the user's theme", restored)
	}
}

// ensureReader installs the program at source as the credential reader at
// target, or verifies the one there, as a synchronization does, and returns
// the compensation that removes only what it created.
func ensureReader(source, target string) (func() error, error) {
	program, err := secret.ReadProgram(nil, source)
	if err != nil {
		return nil, err
	}
	_, undo, err := program.EnsureEntrypoint(target)
	return undo, err
}

// versionedReaderPath is the versioned credential reader below dataDir for
// the program at source, as the program names its own.
func versionedReaderPath(dataDir, source, installName string) (string, error) {
	program, err := secret.ReadProgram(nil, source)
	if err != nil {
		return "", err
	}
	return program.EntrypointPath(dataDir, installName)
}

// A dangling symbolic link at the program path is the program file that
// uninstalling removes, and the preview and the result both report it present.
func TestUninstallReportsADanglingSymbolicLinkAsTheProgram(t *testing.T) {
	runtime, out := lifecycleRuntime(t, nil)
	link := runtime.Executable
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(t.TempDir(), "missing"), link); err != nil {
		t.Fatal(err)
	}
	if err := runSelf(runtime, "uninstall", "--dry-run", "--json"); err != nil {
		t.Fatalf("uninstall preview: %v\n%s", err, out)
	}
	if !strings.Contains(out.String(), `"program_found": true`) || !strings.Contains(out.String(), `"removed": [`) {
		t.Fatalf("preview = %s", out)
	}
	if _, err := os.Lstat(link); err != nil {
		t.Fatalf("preview removed the link: %v", err)
	}
	out.Reset()
	if err := runSelf(runtime, "uninstall", "--json"); err != nil {
		t.Fatalf("uninstall: %v\n%s", err, out)
	}
	if !strings.Contains(out.String(), `"program_found": true`) {
		t.Fatalf("uninstall = %s", out)
	}
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Fatalf("the link remains: %v", err)
	}
}
