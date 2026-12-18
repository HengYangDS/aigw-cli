package hermes

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func writeGatewayState(t *testing.T, home, data string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(home, "gateway_state.json"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestGatewayAbsentWaitsForTheRecordedGatewayProcess(t *testing.T) {
	home := t.TempDir()
	if absent, err := GatewayAbsent(home); err != nil || !absent {
		t.Fatalf("home without a gateway: absent=%t err=%v", absent, err)
	}
	writeGatewayState(t, home, `{"pid": `+strconv.Itoa(os.Getpid())+`, "kind": "gateway"}`)
	if absent, err := GatewayAbsent(home); err != nil || absent {
		t.Fatalf("free lock with a running recorded gateway: absent=%t err=%v", absent, err)
	}
	exited := exec.Command(os.Args[0], "-test.run=^$")
	if err := exited.Run(); err != nil {
		t.Fatal(err)
	}
	writeGatewayState(t, home, `{"pid": `+strconv.Itoa(exited.Process.Pid)+`, "gateway_state": "stopped"}`)
	if absent, err := GatewayAbsent(home); err != nil || !absent {
		t.Fatalf("recorded gateway that exited: absent=%t err=%v", absent, err)
	}
	release := holdGatewayLock(t, home)
	if absent, err := GatewayAbsent(home); err != nil || absent {
		t.Fatalf("held lock after the recorded gateway exited: absent=%t err=%v", absent, err)
	}
	release()
	writeGatewayState(t, home, `{"pid":`)
	if absent, err := GatewayAbsent(home); err == nil || absent {
		t.Fatalf("unreadable gateway state: absent=%t err=%v", absent, err)
	}
}

// A gateway that a chat launched writes its standard-output log before it
// takes its lock or records its process. Until its lifecycle record says it
// exited, that home still has a gateway on the way, and removing the home
// would let the gateway re-create it.
func TestGatewayAbsentWaitsForALaunchedGatewayStillStarting(t *testing.T) {
	home := t.TempDir()
	logs := filepath.Join(home, "logs")
	if err := os.Mkdir(logs, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(logs, "gateway-stdio.log"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if absent, err := GatewayAbsent(home); err != nil || absent {
		t.Fatalf("launched gateway without a lock or record: absent=%t err=%v", absent, err)
	}
	state := filepath.Join(home, "state")
	if err := os.Mkdir(state, 0o700); err != nil {
		t.Fatal(err)
	}
	lifecycle := filepath.Join(state, "gateway.lifecycle.json")
	running := `{"phase": "running", "pid": ` + strconv.Itoa(os.Getpid()) + `}`
	if err := os.WriteFile(lifecycle, []byte(running), 0o600); err != nil {
		t.Fatal(err)
	}
	if absent, err := GatewayAbsent(home); err != nil || absent {
		t.Fatalf("launched gateway recorded as running: absent=%t err=%v", absent, err)
	}
	// Hermes reads a running record whose process is gone as an unclean exit.
	died := exec.Command(os.Args[0], "-test.run=^$")
	if err := died.Run(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lifecycle, []byte(`{"phase": "running", "pid": `+strconv.Itoa(died.Process.Pid)+`}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if absent, err := GatewayAbsent(home); err != nil || !absent {
		t.Fatalf("launched gateway that died while running: absent=%t err=%v", absent, err)
	}
	if err := os.WriteFile(lifecycle, []byte(`{"phase":`), 0o600); err != nil {
		t.Fatal(err)
	}
	if absent, err := GatewayAbsent(home); err == nil || absent {
		t.Fatalf("unreadable gateway lifecycle: absent=%t err=%v", absent, err)
	}
	if err := os.WriteFile(lifecycle, []byte(`{"phase": "exited", "pid": 1, "exit_reason": "graceful_shutdown"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if absent, err := GatewayAbsent(home); err != nil || !absent {
		t.Fatalf("launched gateway recorded as exited: absent=%t err=%v", absent, err)
	}
}

// AwaitGatewayAbsence returns at its bound even when the poll interval is
// longer than what remains of it.
func TestAwaitGatewayAbsenceSleepsOnlyUntilItsDeadline(t *testing.T) {
	home := t.TempDir()
	writeGatewayState(t, home, `{"pid": `+strconv.Itoa(os.Getpid())+`}`)
	started := time.Now()
	if absent := AwaitGatewayAbsence(home, 30*time.Millisecond, 5*time.Second); absent {
		t.Fatal("a home with a live gateway was reported absent")
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("AwaitGatewayAbsence waited %s past its 30ms bound", elapsed)
	}
}

// A launch whose lifecycle record says running without a process names nothing
// to test, so the home is not reported as finished and is retained.
func TestARunningLaunchWithoutAPIDIsNotTreatedAsExited(t *testing.T) {
	for _, record := range []string{`{"phase": "running"}`, `{"phase": "running", "pid": 0}`} {
		home := t.TempDir()
		for _, dir := range []string{"logs", "state"} {
			if err := os.Mkdir(filepath.Join(home, dir), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(home, "logs", "gateway-stdio.log"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(home, "state", "gateway.lifecycle.json"), []byte(record), 0o600); err != nil {
			t.Fatal(err)
		}
		if absent, err := GatewayAbsent(home); err != nil || absent {
			t.Fatalf("%s: absent=%t err=%v, want the launch not proved ended", record, absent, err)
		}
		if err := removeVerificationHome(home); err == nil || !strings.Contains(err.Error(), "cannot confirm") || strings.Contains(err.Error(), "still running") {
			t.Fatalf("%s: cleanup = %v, want an unconfirmed launch retained", record, err)
		}
		if _, err := os.Stat(home); err != nil {
			t.Fatalf("%s: the unconfirmed home was removed: %v", record, err)
		}
	}
}
