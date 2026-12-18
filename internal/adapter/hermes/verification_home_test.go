package hermes

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"aigw-cli/internal/adapter/hermes/hermestest"
)

func TestVerificationHomePreservesTheNativeRoot(t *testing.T) {
	for _, name := range []string{"ordinary-home", "named-profile"} {
		t.Run(name, func(t *testing.T) {
			named := name == "named-profile"
			root := t.TempDir()
			target := filepath.Join(root, "config.yaml")
			if named {
				target = filepath.Join(root, "profiles", "personal", "config.yaml")
				if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(target, []byte("# user-owned\nterminal: {backend: local}\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			hermestest.Installed(t, root, "")
			before := nativeTree(t, root)
			created := newVerificationHome(t, target)
			home, cleanup := created.Path, created.Remove
			if relative, err := filepath.Rel(root, home); err != nil || !strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
				t.Fatalf("verification home %q shares the native root %q", home, root)
			}
			if err := os.WriteFile(filepath.Join(home, "owned"), []byte("temporary"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := cleanup(); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(home); !os.IsNotExist(err) {
				t.Fatalf("owned profile remains: %v", err)
			}
			requireUnchangedTree(t, root, before)
		})
	}
}

func TestVerificationHomesHaveIndependentCleanup(t *testing.T) {
	for first, name := range []string{"older-first", "newer-first"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			hermestest.Installed(t, root, "")
			before := nativeTree(t, root)
			var homes [2]string
			var cleanup [2]func() error
			for i := range homes {
				created := newVerificationHome(t, filepath.Join(root, "config.yaml"))
				homes[i], cleanup[i] = created.Path, created.Remove
			}
			if err := cleanup[first](); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(homes[1-first]); err != nil {
				t.Fatalf("another active verification profile was removed: %v", err)
			}
			if err := cleanup[1-first](); err != nil {
				t.Fatal(err)
			}
			requireUnchangedTree(t, root, before)
		})
	}
}

func TestVerificationHomeRetainsItselfWhileItsGatewayLockIsHeld(t *testing.T) {
	created := newVerificationHome(t, "")
	home, cleanup := created.Path, created.Remove
	if locks := GatewayLockDirectory(home); filepath.Dir(locks) != home {
		t.Fatalf("verification gateway locks %q are outside the home", locks)
	}
	if absent, err := GatewayAbsent(home); err != nil || !absent {
		t.Fatalf("home whose gateway never started: absent=%t err=%v", absent, err)
	}
	release := holdGatewayLock(t, home)
	if absent, err := GatewayAbsent(home); err != nil || absent {
		t.Fatalf("held gateway lock: absent=%t err=%v", absent, err)
	}
	if AwaitGatewayAbsence(home, 20*time.Millisecond, time.Millisecond) {
		t.Fatal("awaiting a held gateway lock reported its gateway absent")
	}
	if err := cleanup(); err == nil || !strings.Contains(err.Error(), home) {
		t.Fatalf("cleanup under a live gateway = %v, want an error naming the retained home", err)
	}
	if _, err := os.Stat(home); err != nil {
		t.Fatalf("cleanup deleted a home whose gateway still runs: %v", err)
	}
	release()
	if !AwaitGatewayAbsence(home, 0, 0) {
		t.Fatal("released gateway lock was not observed as absent")
	}
	if err := cleanup(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatalf("verification home survived cleanup after its gateway exited: %v", err)
	}
}

// holdGatewayLock takes the per-home gateway lock the way a running Hermes
// gateway holds it, until the returned release runs.
func holdGatewayLock(t *testing.T, home string) func() {
	t.Helper()
	lock, err := os.OpenFile(filepath.Join(home, "gateway.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	released := false
	release := func() {
		if released {
			return
		}
		released = true
		if err := lock.Close(); err != nil {
			t.Error(err)
		}
	}
	t.Cleanup(release)
	return release
}

func TestVerificationHomeCleanupAcceptsAWithdrawnParent(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	created := newVerificationHome(t, "")
	home, cleanup := created.Path, created.Remove
	if err := os.RemoveAll(home); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Dir(home)); err != nil {
		t.Fatal(err)
	}
	if err := cleanup(); err != nil {
		t.Fatalf("another operation already removed the empty profile parent: %v", err)
	}
}

func TestVerificationHomeRejectsPhysicalNativeRoot(t *testing.T) {
	root := t.TempDir()
	alias := filepath.Join(t.TempDir(), "temporary")
	if err := os.Symlink(root, alias); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", alias)
	runner := &captureAdapterRunner{}
	home, err := CreateVerificationHome(t.Context(), runner, filepath.Join(root, "config.yaml"), "/installed/hermes", nil)
	if err == nil || home.Path != "" || !strings.Contains(err.Error(), "outside") || runner.calls != 0 {
		t.Fatalf("verification accepted temporary storage inside its physical native root: %q, %v", home.Path, err)
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatalf("rejected verification left native residue: %v, %v", entries, err)
	}
}

func TestVerificationHomeRefusesUnresolvablePlacement(t *testing.T) {
	for _, name := range []string{"temporary-storage", "user-home", "native-root"} {
		t.Run(name, func(t *testing.T) {
			root, temporary := t.TempDir(), t.TempDir()
			t.Setenv("TMPDIR", temporary)
			t.Setenv("HOME", t.TempDir())
			want := ""
			switch name {
			case "temporary-storage":
				t.Setenv("TMPDIR", filepath.Join(temporary, "absent"))
				want = "cannot create"
			case "user-home":
				t.Setenv("HOME", "")
				want = "native Hermes home"
			case "native-root":
				root = filepath.Join(root, "unresolvable")
				if err := os.Symlink(root, root); err != nil {
					t.Fatal(err)
				}
				want = "native Hermes data root"
			}
			requireVerificationHomeRefusal(t, filepath.Join(root, "config.yaml"), temporary, want)
		})
	}
}

func requireVerificationHomeRefusal(t *testing.T, target, temporary, want string) {
	t.Helper()
	runner := &captureAdapterRunner{}
	home, err := CreateVerificationHome(t.Context(), runner, target, "/installed/hermes", nil)
	if err == nil || !strings.Contains(err.Error(), want) || home.Path != "" || runner.calls != 0 {
		t.Fatalf("unusable verification state was accepted: %q, %v", home.Path, err)
	}
	if entries, err := os.ReadDir(temporary); err != nil || len(entries) != 0 {
		t.Fatalf("failed preparation left temporary state: %v, %v", entries, err)
	}
}

// A launch that never recorded its gateway leaves no proof that anything runs,
// so the retained home must not be reported as held by a running gateway.
func TestVerificationHomeRetainsAnUnconfirmedLaunchWithoutClaimingAGateway(t *testing.T) {
	created := newVerificationHome(t, "")
	home, cleanup := created.Path, created.Remove
	if err := os.Mkdir(filepath.Join(home, "logs"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "logs", "gateway-stdio.log"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	err := cleanup()
	if err == nil || !strings.Contains(err.Error(), home) {
		t.Fatalf("cleanup of an unconfirmed launch = %v, want an error naming the retained home", err)
	}
	if strings.Contains(err.Error(), "still running") {
		t.Fatalf("cleanup claimed a running gateway without evidence: %v", err)
	}
	if _, err := os.Stat(home); err != nil {
		t.Fatalf("cleanup deleted a home whose launch was not confirmed ended: %v", err)
	}
	if err := os.WriteFile(filepath.Join(home, "logs", "gateway-stdio.log"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(home, "logs", "gateway-stdio.log")); err != nil {
		t.Fatal(err)
	}
	if err := cleanup(); err != nil {
		t.Fatal(err)
	}
}

// newVerificationHome creates a verification home for the Hermes home whose
// configuration file is target, with an installed Hermes laid out beside it;
// an empty target stands for one in a fresh folder. The home is removed when
// the test ends, unless the test removed it.
func newVerificationHome(t *testing.T, target string) VerificationHome {
	t.Helper()
	if target == "" {
		target = filepath.Join(t.TempDir(), "config.yaml")
		hermestest.Installed(t, filepath.Dir(target), "")
	}
	root := filepath.Dir(target)
	if filepath.Base(filepath.Dir(root)) == "profiles" {
		root = filepath.Dir(filepath.Dir(root))
	}
	home, err := CreateVerificationHome(t.Context(), launcherRunner(filepath.Join(root, "hermes-agent")), target, "/installed/hermes", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = home.Remove() })
	return home
}

// A relative TMPDIR still places the verification home at an absolute path.
func TestVerificationHomeResolvesARelativeTemporaryDirectory(t *testing.T) {
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, "tmp"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(base)
	t.Setenv("TMPDIR", "tmp")
	target := filepath.Join(t.TempDir(), "config.yaml")
	hermestest.Installed(t, filepath.Dir(target), "")
	home := newVerificationHome(t, target)
	if !filepath.IsAbs(home.Path) {
		t.Fatalf("verification home %q is not absolute", home.Path)
	}
}
