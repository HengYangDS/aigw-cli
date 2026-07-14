//go:build windows

package cli

import (
	"fmt"
	"os"
	"os/exec"

	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/adapters"
)

func replaceProcess(plan adapters.ProcessPlan) error {
	cmd := exec.Command(plan.Executable, plan.Args...)
	cmd.Env = plan.Env
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Failed to run %s: %w", plan.Executable, err)
	}
	return nil
}
