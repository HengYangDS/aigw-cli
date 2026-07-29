package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/cli"
)

func main() {
	os.Exit(run(os.Args[0], os.Args[1:], os.Stdout, os.Stderr))
}

func run(program string, args []string, stdout, stderr io.Writer) int {
	app, err := cli.NewDefault()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "aigw:", err)
		return 1
	}
	app.Out = stdout
	app.Err = stderr
	name := strings.TrimSuffix(strings.ToLower(filepath.Base(program)), ".exe")
	if name == "claude" || name == "claude.cmd" {
		err = cli.RunClaude(app, args)
	} else {
		err = cli.Execute(app, args)
	}
	if err != nil {
		cli.RenderError(app, err)
		return 1
	}
	return 0
}
