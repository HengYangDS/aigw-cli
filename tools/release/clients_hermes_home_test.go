//go:build client_acceptance

package main

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"aigw-cli/internal/adapter/hermes"
	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/platform/process"
)

// isolateHermesHome gives the journey a Hermes home of its own, built as AIGW's
// own verification builds one for the supplied installation, and starts every
// Hermes command of the journey in it on the home's copy of the selected
// environment. The journey stops the gateway that its chats start and removes
// the home when it ends.
func (j *journeyFixture) isolateHermesHome(executable string) error {
	installation, err := requiredClientInput("AIGW_ACCEPTANCE_HERMES_HOME", true)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(j.testing.Context(), clientverification.ProtocolTimeout)
	defer cancel()
	home, err := hermes.CreateVerificationHome(ctx, process.Runner{}, filepath.Join(installation, "config.yaml"), executable, j.environment)
	if err != nil {
		return err
	}
	t := j.testing
	t.Cleanup(func() {
		j.stopHermesGateway(home)
		if err := home.Remove(); err != nil {
			t.Errorf("remove native Hermes acceptance profile: %v", err)
		}
	})
	for _, variable := range home.Variables() {
		key, value, _ := strings.Cut(variable, "=")
		j.setEnvironment(key, value)
	}
	j.hermes = home
	return nil
}

// runHermes runs Hermes with args in the journey's Hermes home, as runWith runs
// a program, through the command that the installed launcher reported.
func (j *journeyFixture) runHermes(args ...string) []byte {
	j.testing.Helper()
	stdout, _ := j.runHermesStreams(j.testing.Context(), "", args...)
	return stdout
}

// runHermesStreams runs Hermes with input and args in the journey's Hermes
// home, as runStreamsWithContext runs a program.
func (j *journeyFixture) runHermesStreams(parent context.Context, input string, args ...string) ([]byte, []byte) {
	j.testing.Helper()
	executable, arguments := j.hermes.Command(args...)
	return j.runStreamsWithContext(parent, executable, input, arguments...)
}

// stopHermesGateway stops the gateway that the journey's chats started in its
// Hermes home through the native command, which refuses an active turn, and
// waits until the gateway releases the home's lock.
func (j *journeyFixture) stopHermesGateway(home hermes.VerificationHome) {
	if hermes.AwaitGatewayAbsence(home.Path, 0, 0) {
		return
	}
	executable, arguments := home.Command("gateway", "stop")
	ctx, cancel := context.WithTimeout(context.Background(), clientverification.ProtocolTimeout)
	defer cancel()
	_, _, _ = (process.Runner{}).RunCaptureStreams(ctx, process.Plan{Executable: executable, Directory: home.Path, Env: j.environment, Args: arguments})
	hermes.AwaitGatewayAbsence(home.Path, 15*time.Second, 250*time.Millisecond)
}
