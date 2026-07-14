//go:build !windows

package cli

import (
	"fmt"
	"os/exec"
	"syscall"

	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/adapters"
)

func replaceProcess(plan adapters.ProcessPlan) error {
	executable, err := exec.LookPath(plan.Executable)
	if err != nil {
		return fmt.Errorf("Failed to resolve %s: %w", plan.Executable, err)
	}
	argv := append([]string{executable}, plan.Args...)
	if err := syscall.Exec(executable, argv, plan.Env); err != nil {
		return fmt.Errorf("Failed to replace AIGW with %s: %w", executable, err)
	}
	return nil
}
