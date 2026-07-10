package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/cli"
)

func main() {
	app, err := cli.NewDefault()
	if err != nil {
		fmt.Fprintln(os.Stderr, "aigw:", err)
		os.Exit(1)
	}
	name := strings.TrimSuffix(strings.ToLower(filepath.Base(os.Args[0])), ".exe")
	if name == "claude" || name == "claude.cmd" {
		err = cli.RunClaude(app, os.Args[1:])
	} else {
		err = cli.Execute(app, os.Args[1:])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "aigw:", err)
		os.Exit(1)
	}
}
