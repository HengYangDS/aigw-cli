package hermes

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"aigw-cli/internal/adapter/hermes/hermestest"
	"aigw-cli/internal/platform/process"
)

// gatewayLockHolder stands in for the detached gateway that a Hermes chat
// starts: it holds the per-home gateway lock until released.
type gatewayLockHolder struct {
	mu       sync.Mutex
	lock     *os.File
	released time.Time
}

func (holder *gatewayLockHolder) take(t *testing.T, home string) {
	t.Helper()
	lock, err := os.OpenFile(filepath.Join(home, "gateway.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	holder.mu.Lock()
	holder.lock = lock
	holder.mu.Unlock()
	t.Cleanup(holder.release)
}

func (holder *gatewayLockHolder) release() {
	holder.mu.Lock()
	defer holder.mu.Unlock()
	if holder.lock != nil {
		_ = holder.lock.Close()
		holder.lock = nil
		holder.released = time.Now()
	}
}

func shortenHermesGatewayWaits(t *testing.T, idle, stop time.Duration) {
	t.Helper()
	previousIdle, previousStop, previousPoll := hermesGatewayIdleWait, hermesGatewayStopWait, hermesGatewayPoll
	hermesGatewayIdleWait, hermesGatewayStopWait, hermesGatewayPoll = idle, stop, 20*time.Millisecond
	t.Cleanup(func() {
		hermesGatewayIdleWait, hermesGatewayStopWait, hermesGatewayPoll = previousIdle, previousStop, previousPoll
	})
}

func TestHermesVerificationDeletesItsHomeOnlyAfterItsGatewayExits(t *testing.T) {
	cfg, selected, deps := hermesVerificationFixture(t)
	shortenHermesGatewayWaits(t, 5*time.Second, time.Second)
	holder := &gatewayLockHolder{}
	runner := launcherRunner(fixtureCheckout(cfg), "Hermes Agent v1\n", "AIGW_OK\n")
	runner.observe = func(plan process.Plan) {
		if hermestest.Arguments(plan.Args)[0] == "chat" {
			holder.take(t, plan.Directory)
			time.AfterFunc(300*time.Millisecond, holder.release)
		}
	}
	deps.Runner = runner
	if _, err := (hermesAdapter{}).Verify(t.Context(), deps, cfg, selected, ""); err != nil {
		t.Fatal(err)
	}
	finished := time.Now()
	home := runner.plans[2].Directory
	if _, err := os.Lstat(home); !os.IsNotExist(err) {
		t.Fatalf("verification home survived after its gateway exited: %v", err)
	}
	holder.mu.Lock()
	released := holder.released
	holder.mu.Unlock()
	if released.IsZero() || released.After(finished) {
		t.Fatal("verification returned before its gateway released the home")
	}
	if len(runner.plans) != 3 {
		t.Fatalf("an idle gateway was stopped natively: %#v", runner.plans[3:])
	}
}

func TestHermesVerificationWaitsForItsGatewayProcessAfterTheLock(t *testing.T) {
	cfg, selected, deps := hermesVerificationFixture(t)
	shortenHermesGatewayWaits(t, 5*time.Second, time.Second)
	holder := &gatewayLockHolder{}
	// The gateway's exit tail: its process outlives the lock it already released.
	tail := exec.Command("sleep", "1")
	reaped := make(chan struct{})
	runner := launcherRunner(fixtureCheckout(cfg), "Hermes Agent v1\n", "AIGW_OK\n")
	runner.observe = func(plan process.Plan) {
		if hermestest.Arguments(plan.Args)[0] != "chat" {
			return
		}
		holder.take(t, plan.Directory)
		if err := tail.Start(); err != nil {
			t.Fatal(err)
		}
		// Init reaps a real gateway; here the test does, so that the process can be seen gone.
		go func() {
			_ = tail.Wait()
			close(reaped)
		}()
		state := fmt.Sprintf(`{"pid": %d, "kind": "gateway", "gateway_state": "running"}`, tail.Process.Pid)
		if err := os.WriteFile(filepath.Join(plan.Directory, "gateway_state.json"), []byte(state), 0o600); err != nil {
			t.Fatal(err)
		}
		time.AfterFunc(100*time.Millisecond, holder.release)
	}
	deps.Runner = runner
	if _, err := (hermesAdapter{}).Verify(t.Context(), deps, cfg, selected, ""); err != nil {
		t.Fatal(err)
	}
	// The kernel answers for the process itself, so no clock of this test decides the order.
	if tail.Process == nil {
		t.Fatal("verification never started its chat")
	}
	if err := syscall.Kill(tail.Process.Pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("verification returned while the gateway process still ran: signal 0 gave %v", err)
	}
	<-reaped
	if _, err := os.Lstat(runner.plans[2].Directory); !os.IsNotExist(err) {
		t.Fatalf("verification home survived after its gateway process exited: %v", err)
	}
}

func TestHermesVerificationStopsItsGatewayOnceAfterTheIdleBound(t *testing.T) {
	cfg, selected, deps := hermesVerificationFixture(t)
	shortenHermesGatewayWaits(t, 200*time.Millisecond, 5*time.Second)
	holder := &gatewayLockHolder{}
	runner := launcherRunner(fixtureCheckout(cfg), "Hermes Agent v1\n", "AIGW_OK\n")
	runner.observe = func(plan process.Plan) {
		switch {
		case hermestest.Arguments(plan.Args)[0] == "chat":
			holder.take(t, plan.Directory)
		case slices.Equal(hermestest.Arguments(plan.Args), []string{"gateway", "stop"}):
			holder.release()
		}
	}
	deps.Runner = runner
	if _, err := (hermesAdapter{}).Verify(t.Context(), deps, cfg, selected, ""); err != nil {
		t.Fatal(err)
	}
	if len(runner.plans) != 4 {
		t.Fatalf("verification plans = %#v, want the launcher's report, version, chat and one native stop", runner.plans)
	}
	home, stop := runner.plans[2].Directory, runner.plans[3]
	if stop.Stdin != "" || stop.Executable != runner.plans[2].Executable || stop.Directory != home ||
		!slices.Contains(stop.Env, "HERMES_HOME="+home) || !slices.Equal(stop.Env, runner.plans[2].Env) {
		t.Fatalf("native gateway stop = %#v, want closed input in the verification environment", stop)
	}
	if !runner.deadlines[3] {
		t.Fatal("native gateway stop ran without a deadline")
	}
	if _, err := os.Lstat(home); !os.IsNotExist(err) {
		t.Fatalf("verification home survived after its gateway stopped: %v", err)
	}
}

func TestHermesVerificationRetainsAHomeItsGatewayStillHolds(t *testing.T) {
	cfg, selected, deps := hermesVerificationFixture(t)
	shortenHermesGatewayWaits(t, 100*time.Millisecond, 100*time.Millisecond)
	holder := &gatewayLockHolder{}
	runner := launcherRunner(fixtureCheckout(cfg), "Hermes Agent v1\n", "AIGW_OK\n")
	runner.observe = func(plan process.Plan) {
		if hermestest.Arguments(plan.Args)[0] == "chat" {
			holder.take(t, plan.Directory)
		}
	}
	deps.Runner = runner
	_, err := (hermesAdapter{}).Verify(t.Context(), deps, cfg, selected, "")
	home := runner.plans[2].Directory
	t.Cleanup(func() {
		holder.release()
		_ = os.RemoveAll(home)
	})
	if err == nil || !strings.Contains(err.Error(), home) {
		t.Fatalf("verification under a live gateway = %v, want an error naming the retained home", err)
	}
	if _, statErr := os.Stat(filepath.Join(home, "config.yaml")); statErr != nil {
		t.Fatalf("verification deleted state under a live gateway: %v", statErr)
	}
}
