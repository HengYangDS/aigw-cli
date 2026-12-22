// Command team derives the shipped team file from the repository's curation
// declaration and the catalog observation it records. It is a repository tool:
// the product receives a team file, it does not generate one.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"aigw-cli/internal/terminal"
)

func main() { os.Exit(execute(os.Args[1:], os.Stdout)) }

// execute renders the result of one invocation as a human frame on stdout.
func execute(arguments []string, stdout io.Writer) int {
	label := "team"
	if len(arguments) > 0 {
		label += "  " + arguments[0]
	}
	color := false
	if file, ok := stdout.(*os.File); ok {
		color = terminal.ColorEnabled(terminal.Environment(os.Environ()), terminal.Interactive(file))
	}
	renderer := terminal.NewRenderer(stdout, color)
	if err := run(arguments, stdout); err != nil {
		renderer.Title(label, "failed")
		renderer.Section("Problem")
		renderer.Text(err.Error())
		return 1
	}
	if renderer.Err() != nil {
		return 1
	}
	return 0
}

func run(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: team <observe|build|qualify|verify> [flags]")
	}
	switch args[0] {
	case "observe":
		return runObserve(args[1:], stdout)
	case "build":
		return runBuild(args[1:], stdout)
	case "qualify":
		return runQualify(args[1:], stdout)
	case "verify":
		return runVerify(args[1:], stdout)
	}
	return fmt.Errorf("unknown team command %q; use observe, build, qualify or verify", args[0])
}

// runBuild derives the shipped team file from the declaration and the record.
// It writes the file unless --check asks only whether the file matches, and a
// finding fails the run only under --strict.
func runBuild(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("team build", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	root := flags.String("root", ".", "repository root")
	check := flags.Bool("check", false, "compare the derived file with the shipped one instead of writing it")
	strict := flags.Bool("strict", false, "fail when the declaration and the record disagree")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		return errors.New("usage: team build [--root <path>] [--check] [--strict]")
	}
	curation, err := ReadCuration(filepath.Join(*root, curationPath))
	if err != nil {
		return err
	}
	observation, err := ReadObservation(filepath.Join(*root, observationPath))
	if err != nil {
		return err
	}
	result, err := Derive(curation, observation)
	if err != nil {
		return err
	}
	for _, finding := range result.Findings {
		_, _ = fmt.Fprintf(stdout, "%s: %s\n", finding.Kind, finding.Message)
	}
	target := filepath.Join(*root, teamPath)
	if err := verifyOrWrite(target, result.Data, *check, stdout); err != nil {
		return err
	}
	if *strict && len(result.Findings) > 0 {
		return fmt.Errorf("%d disagreement(s) between the declaration and the record", len(result.Findings))
	}
	return nil
}

// verifyOrWrite compares the shipped file with the projection, or writes the
// projection when check is false.
func verifyOrWrite(target string, data []byte, check bool, stdout io.Writer) error {
	if !check {
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(stdout, "wrote %s\n", teamPath)
		return nil
	}
	shipped, err := os.ReadFile(target)
	if err != nil {
		return err
	}
	if !bytes.Equal(shipped, data) {
		return fmt.Errorf("%s differs from the projection: %s", teamPath, firstDifference(shipped, data))
	}
	_, err = fmt.Fprintf(stdout, "%s matches the projection\n", teamPath)
	return err
}

// firstDifference names the first line on which two documents differ.
func firstDifference(committed, derived []byte) string {
	left := bytes.Split(committed, []byte("\n"))
	right := bytes.Split(derived, []byte("\n"))
	for index := 0; index < len(left) && index < len(right); index++ {
		if !bytes.Equal(left[index], right[index]) {
			return fmt.Sprintf("line %d is %q, and the projection is %q", index+1, left[index], right[index])
		}
	}
	return fmt.Sprintf("the shipped file has %d lines, and the projection has %d", len(left), len(right))
}

// runObserve refreshes the catalog record from the declared providers.
func runObserve(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("team observe", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	root := flags.String("root", ".", "repository root")
	aigw := flags.String("aigw", "", "the product to run; the default runs this tree's `go run ./cmd/aigw`")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		return errors.New("usage: team observe [--root <path>] [--aigw <executable>]")
	}
	return Observe(*root, productCommand(*aigw), stdout)
}

// productCommand returns the command that runs the product: the one named, or
// this tree's own, so the record is read by the product under test.
func productCommand(aigw string) []string {
	if aigw != "" {
		return []string{aigw}
	}
	return []string{"go", "run", "./cmd/aigw"}
}
