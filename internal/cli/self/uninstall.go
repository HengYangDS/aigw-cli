package self

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/app/synchronization"
	"aigw-cli/internal/cli/invocation"
	"aigw-cli/internal/platform"
	"aigw-cli/internal/program"
	"aigw-cli/internal/secret"
	"aigw-cli/internal/terminal"

	"github.com/spf13/cobra"
)

// uninstallSchemaVersion is the version of `aigw self uninstall`'s JSON
// document, which continues from `aigw uninstall`'s 1.
const uninstallSchemaVersion = 3

// uninstallDocument is `aigw self uninstall`'s JSON document: the program
// path, whether a program was there, and the clients whose AIGW settings were
// removed. When that removal was committed but the program could not be
// removed, problem names that, and the document's ok is false.
type uninstallDocument struct {
	DryRun           bool     `json:"dry_run,omitempty"`
	Path             string   `json:"path"`
	ProgramFound     bool     `json:"program_found"`
	WithdrawnClients []string `json:"withdrawn_clients"`
	// Removed is a preview's files that uninstalling would remove, and its
	// Preview what removing the client settings would change.
	Removed []string `json:"removed,omitempty"`
	invocation.Preview
	// CredentialReaders is the versioned readers removed once no client was
	// enabled, or in a preview the readers and folder it would remove.
	CredentialReaders *credentialReadersDocument `json:"credential_readers,omitempty"`
	Problem           string                     `json:"problem,omitempty"`
	NextAction        string                     `json:"next_action,omitempty"`
	NextDetail        string                     `json:"next_detail,omitempty"`
}

// credentialReadersDocument is the versioned credential readers that
// uninstalling removed, or in a preview would remove, with the folder they
// are in and every entry that was kept.
type credentialReadersDocument struct {
	Folder  string                  `json:"folder"`
	Removed []secret.ReaderPair     `json:"removed"`
	Kept    []secret.KeptEntrypoint `json:"kept,omitempty"`
}

// admitUninstallTarget refuses a program that is not the running executable,
// a program that Homebrew owns, and a directory at the program's path or at
// its rollback copy's path, before any client changes. A symbolic or hard link
// that names the running executable is admitted, because the operator may run
// the program through a link. The fix for a directory names no file:
// uninstalling removes the client settings even when no program is at the
// path, so it cannot guess.
func admitUninstallTarget(target, running, configuration string) error {
	if strings.TrimSpace(target) == "" {
		return errors.New("portable uninstall target is empty")
	}
	if !platform.SameFile(target, running) {
		return terminal.ProblemError(
			"Uninstall removes only the running program",
			"The path "+target+" is not the program running this command, "+running+".",
			terminal.UnchangedImpact,
			"Omit --path to uninstall the running program, "+running+", or name that path.", nil)
	}
	if err := program.RequirePortableOwnership(target); err != nil {
		if !errors.Is(err, program.ErrHomebrewManaged) {
			return err
		}
		return homebrewManaged("brew uninstall --cask aigw", "No client file or program file changed; clients that AIGW configured still call it.", err)
	}
	rollback, err := program.RollbackPath(target)
	if err != nil {
		return err
	}
	for _, path := range []string{target, rollback} {
		if platform.SameFile(path, configuration) {
			return terminal.ProblemError(
				"Uninstall keeps the AIGW configuration",
				"The target "+path+" is the active AIGW configuration, "+configuration+".",
				terminal.UnchangedImpact,
				"Name the installed program file with --path; providers, models and stored Tokens stay.", nil)
		}
	}
	err = program.RefuseDirectories(target)
	if directory, refused := errors.AsType[*program.TargetDirectoryError](err); refused {
		return terminal.ProblemError(err.Error(), "", "", "Run the same command with --path naming the program file inside "+directory.Path+".", err)
	}
	return err
}

// newUninstallCommand constructs `aigw self uninstall`, which removes AIGW's
// settings from the client files, then the portable program and its rollback
// copy.
func newUninstallCommand(runtime invocation.Context) *cobra.Command {
	var target string
	var jsonMode, dryRun bool
	command := &cobra.Command{
		Use:   "uninstall",
		Short: "Remove AIGW's client settings and this portable program",
		Long: "Remove AIGW's settings from the client files, then the portable program\n" +
			"and its rollback copy. Providers, models and stored Tokens stay. Homebrew\n" +
			"removes a program that it installed.",
		Example: "aigw self uninstall --dry-run\naigw self uninstall\naigw self uninstall --path ~/bin/aigw --json",
		// The target is the command's argument, refused before any client
		// changes.
		Args: cobra.MatchAll(cobra.NoArgs, func(cmd *cobra.Command, _ []string) error {
			if !cmd.Flags().Changed("path") {
				target = runtime.Executable
			}
			return admitUninstallTarget(target, runtime.Executable, runtime.Config.Path())
		}),
		RunE: func(cmd *cobra.Command, _ []string) error {
			removable, err := program.PlanUninstall(target)
			if err != nil {
				return err
			}
			programFound := slices.Contains(removable, target)
			_, statErr := os.Stat(runtime.Config.Path())
			if absent, refusal := platform.MissingAt(runtime.Config.Path(), platform.FileExpected, statErr); refusal != nil {
				return fmt.Errorf("inspect AIGW configuration: %w", refusal)
			} else if !absent && statErr != nil {
				return fmt.Errorf("inspect AIGW configuration: %w", statErr)
			}
			configured := statErr == nil
			if dryRun {
				return previewUninstall(cmd, runtime, target, removable, programFound, configured, jsonMode)
			}
			var withdrawn []string
			if configured {
				withdrawn, err = withdrawEveryClient(cmd, runtime)
			} else {
				withdrawn, err = withdrawUnconfiguredClients(cmd, runtime)
			}
			var readersFailure *synchronization.RetiredReadersError
			if err != nil {
				readersFailure, _ = errors.AsType[*synchronization.RetiredReadersError](err)
				if readersFailure == nil {
					return err
				}
			}
			run := uninstallRun{target: target, programFound: programFound, withdrawn: withdrawn, configured: configured, readersFailure: readersFailure}
			changed := len(withdrawn) > 0
			if configured {
				written, _, _ := runtime.Stops.Written()
				changed = len(written) > 0
			}
			if err := program.Uninstall(target); err != nil {
				return incompleteUninstall(runtime, run, jsonMode, err)
			}
			readers := uninstallReaders(runtime)
			if jsonMode {
				document := uninstallDocument{Path: target, ProgramFound: programFound, WithdrawnClients: withdrawn, CredentialReaders: readers}
				if readersFailure != nil {
					document.Problem, document.NextDetail = uninstallReadersProblem(readers, readersFailure)
				}
				if err := terminal.WriteDocument(runtime.Out, uninstallSchemaVersion, readersFailure == nil, document); err != nil {
					return err
				}
				if readersFailure != nil {
					return terminal.Presented(uninstallReadersError(readers, readersFailure, changed))
				}
				return nil
			}
			render := invocation.Renderer(runtime)
			render.ProductTitle("Portable uninstall")
			switch {
			case programFound && changed:
				render.Success("Removed AIGW's client settings, the program and its rollback copy")
			case programFound:
				render.Success("No AIGW client settings were found; removed the program and its rollback copy")
			case changed:
				render.Success("Removed AIGW's client settings; no program file was found at " + target)
			default:
				render.Success("No AIGW client settings or program file were found at " + target)
			}
			if configured {
				render.Text("The configuration and the stored Tokens were kept.")
			} else {
				render.Text("No AIGW configuration existed; the stored Tokens were kept.")
			}
			renderUninstallReaders(render, readers)
			if readersFailure != nil {
				return uninstallReadersError(readers, readersFailure, changed)
			}
			return nil
		},
	}
	command.Flags().BoolVar(&dryRun, "dry-run", false, "Show the client files and program files that uninstalling would change or remove without changing them")
	command.Flags().StringVar(&target, "path", "", "installed executable path; defaults to the running executable")
	command.Flags().BoolVar(&jsonMode, "json", false, "Write the removal as JSON")
	return command
}

// uninstallRun is what an uninstall did before it tried to remove the program:
// the target and whether it was found, the clients whose settings it withdrew
// or would withdraw, whether a configuration existed, and any retired-reader
// failure beside a committed withdrawal.
type uninstallRun struct {
	target         string
	programFound   bool
	withdrawn      []string
	configured     bool
	readersFailure *synchronization.RetiredReadersError
}

// incompleteUninstall reports a program that uninstalling could not remove,
// after it withdrew the client settings that it found, and names what the run
// changed.
func incompleteUninstall(runtime invocation.Context, run uninstallRun, jsonMode bool, err error) error {
	changed := len(run.withdrawn) > 0
	if run.configured {
		written, _, _ := runtime.Stops.Written()
		changed = len(written) > 0
	}
	title := "Portable program removal is incomplete"
	impact := "No AIGW configuration existed and no AIGW client settings were found, so no client file changed. Stored Tokens are kept."
	switch {
	case changed && run.configured:
		title = "Client settings were removed; program removal is incomplete"
		impact = "AIGW's client settings are removed; the configuration and Tokens are kept."
	case changed:
		title = "Client settings were removed; program removal is incomplete"
		impact = "AIGW's client settings are removed; no AIGW configuration existed. Stored Tokens are kept."
	case run.configured:
		impact = "No AIGW client settings were found, so no client file changed. The configuration and Tokens are kept."
	}
	if run.readersFailure != nil {
		impact += " Retired credential readers could not all be removed: " + run.readersFailure.Err.Error() + "."
	}
	fix := "Inspect the program file and the retained files; once you can change them, run `aigw self uninstall` again from this program, or remove the retained files by hand."
	problem := terminal.ProblemError(title, "AIGW could not remove every selected portable program file.", impact, fix, err)
	if !jsonMode {
		return problem
	}
	document := uninstallDocument{Path: run.target, ProgramFound: run.programFound, WithdrawnClients: run.withdrawn,
		CredentialReaders: uninstallReaders(runtime), Problem: title, NextDetail: fix}
	if err := terminal.WriteDocument(runtime.Out, uninstallSchemaVersion, false, document); err != nil {
		return err
	}
	return terminal.Presented(problem)
}

// previewUninstallWithdrawal plans what uninstalling would withdraw from the
// client files: the configured clients from aigw.toml, or every client file
// that AIGW can locate when no configuration exists.
func previewUninstallWithdrawal(runtime invocation.Context, configured bool) (invocation.Preview, []string, error) {
	synchronizer := runtime.Synchronizer()
	if !configured {
		projection, err := synchronizer.PreviewUnconfiguredWithdrawal()
		if err != nil {
			return invocation.Preview{}, nil, adapter.BeforeConfiguration(err)
		}
		return invocation.Planned(runtime, projection), changedClients(projection.Targets), nil
	}
	before, err := runtime.LoadConfiguration()
	if err != nil {
		return invocation.Preview{}, nil, err
	}
	after := before.Clone()
	if err := synchronizer.Withdraw(&after); err != nil {
		return invocation.Preview{}, nil, err
	}
	preview, err := invocation.PreviewProjection(runtime, before, after)
	if err != nil {
		return invocation.Preview{}, nil, err
	}
	return preview, before.EnabledClientIDs(), nil
}

// previewUninstall reports the clients whose AIGW settings uninstalling would
// remove, what that would change, and the program file and rollback copy that
// it would remove. Its apply command names the target, because another aigw
// on PATH would otherwise remove itself.
func previewUninstall(cmd *cobra.Command, runtime invocation.Context, target string, removed []string, programFound, configured, jsonMode bool) error {
	document := uninstallDocument{DryRun: true, Path: target, ProgramFound: programFound, WithdrawnClients: []string{}, Removed: removed}
	preview, withdrawn, err := previewUninstallWithdrawal(runtime, configured)
	if err != nil {
		return err
	}
	document.Preview, document.WithdrawnClients = preview, withdrawn
	document.CredentialReaders = uninstallReaders(runtime)
	if !cmd.Flags().Changed("path") {
		if err := cmd.Flags().Set("path", target); err != nil {
			return err
		}
	}
	apply := invocation.ApplyCommand(cmd, nil)
	if jsonMode {
		document.NextAction, document.NextDetail = terminal.NextSteps(apply)
		return terminal.WriteDocument(runtime.Out, uninstallSchemaVersion, true, document)
	}
	r := invocation.Renderer(runtime)
	r.ProductTitle("Portable uninstall preview")
	rows := make([]terminal.Field, 0, len(removed)+1)
	for _, path := range removed {
		rows = append(rows, terminal.Field{Label: "Remove", Value: path})
	}
	if len(removed) == 0 {
		rows = append(rows, terminal.Field{State: terminal.Info, Label: "Program", Value: "No program file at " + target})
	}
	r.Rows(rows...)
	if readers := document.CredentialReaders; readers != nil && (len(readers.Removed) > 0 || len(readers.Kept) > 0) {
		readerRows := []terminal.Field{{Label: "Reader folder", Value: readers.Folder}}
		for _, pair := range readers.Removed {
			readerRows = append(readerRows, terminal.Field{Label: "Remove reader", Value: pair.Path})
		}
		for _, kept := range readers.Kept {
			readerRows = append(readerRows, terminal.Field{State: terminal.Info, Label: "Kept", Value: kept.Path})
		}
		r.Rows(readerRows...)
	}
	invocation.RenderPreview(r, document.Preview, apply)
	return nil
}

// withdrawEveryClient withdraws every client's AIGW-owned configuration, as
// uninstall does before it removes the program, and returns the clients that
// were enabled. A client that the withdrawal stops is reported as every
// command that commits a projection reports one.
func withdrawEveryClient(cmd *cobra.Command, runtime invocation.Context) ([]string, error) {
	before, err := runtime.LoadConfiguration()
	if err != nil {
		return nil, err
	}
	after := before.Clone()
	synchronizer := runtime.Synchronizer()
	if err := synchronizer.Withdraw(&after); err != nil {
		return nil, err
	}
	if err := synchronizer.CommitProjection(cmd.Context(), before, after, "uninstall"); err != nil {
		return before.EnabledClientIDs(), err
	}
	return before.EnabledClientIDs(), nil
}

// withdrawUnconfiguredClients withdraws AIGW from every client file that AIGW
// can locate without a configuration, and returns the clients whose files it
// changed. A refused client file gives the fix that holds without aigw.toml.
func withdrawUnconfiguredClients(cmd *cobra.Command, runtime invocation.Context) ([]string, error) {
	changed, err := runtime.Synchronizer().UnconfiguredWithdrawal(cmd.Context())
	if err != nil {
		return changed, adapter.BeforeConfiguration(err)
	}
	return changed, nil
}

// changedClients returns, in admission order, the clients whose files the plans
// change.
func changedClients(plans []adapter.ProjectionPlan) []string {
	changed := make([]string, 0)
	for _, plan := range plans {
		if plan.ChangesState && !slices.Contains(changed, plan.Client) {
			changed = append(changed, plan.Client)
		}
	}
	return changed
}

// uninstallReaders returns the versioned credential readers that the run's
// withdrawal removed, or in a preview would remove, when the run scanned them.
func uninstallReaders(runtime invocation.Context) *credentialReadersDocument {
	result, _, _, ok := runtime.Readers.Result()
	if !ok {
		return nil
	}
	removed := result.Removed
	if removed == nil {
		removed = []secret.ReaderPair{}
	}
	return &credentialReadersDocument{Folder: result.Namespace, Removed: removed, Kept: result.Kept}
}

// renderUninstallReaders names the reader folder and what the withdrawal did
// there: the readers and bytes removed, the kept entries, or that none were
// found.
func renderUninstallReaders(render *terminal.Renderer, readers *credentialReadersDocument) {
	if readers == nil {
		return
	}
	switch {
	case len(readers.Removed) == 0 && len(readers.Kept) == 0:
		render.Text("No versioned credential readers were found in " + readers.Folder + ".")
	case len(readers.Removed) == 0:
		render.Text("No owned versioned credential readers were removed from " + readers.Folder + ".")
	default:
		total := int64(0)
		for _, pair := range readers.Removed {
			total += pair.Bytes
		}
		render.Text(fmt.Sprintf("Removed %d versioned credential readers (%d bytes) from %s.", len(readers.Removed), total, readers.Folder))
	}
	for _, kept := range readers.Kept {
		render.Text(fmt.Sprintf("Kept %s (%d bytes).", kept.Path, kept.Size))
	}
}

// uninstallReadersProblem titles a run whose client withdrawal committed but
// whose retired readers could not all be removed, and names the folder when
// the scan reached it.
func uninstallReadersProblem(readers *credentialReadersDocument, failure *synchronization.RetiredReadersError) (string, string) {
	next := failure.NextAction()
	if readers != nil && readers.Folder != "" {
		next = "The credential reader folder is " + readers.Folder + ". " + next
	}
	return "Retired credential readers were kept", next
}

// uninstallReadersError reports the kept readers beside the removed program,
// naming what happened to the client settings as the success line does.
func uninstallReadersError(readers *credentialReadersDocument, failure *synchronization.RetiredReadersError, changed bool) error {
	folder := "the credential reader folder"
	if readers != nil && readers.Folder != "" {
		folder = readers.Folder
	}
	impact := "No AIGW client settings were found; the kept entries remain in " + folder + "."
	if changed {
		impact = "The client settings were removed; the kept entries remain in " + folder + "."
	}
	evidence := "AIGW could not remove every owned versioned credential reader in " + folder + ": " + failure.Err.Error()
	return terminal.ProblemError("Retired credential readers were kept", evidence, impact, failure.NextAction(), failure)
}
