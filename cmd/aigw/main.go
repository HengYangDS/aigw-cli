package main

import (
	"fmt"
	"os"

	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/cli"
)

func main() {
	app, err := cli.NewDefault()
	if err != nil {
		fmt.Fprintln(os.Stderr, "aigw:", err)
		os.Exit(1)
	}
	if err := cli.NewRoot(app).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "aigw:", err)
		os.Exit(1)
	}
}
