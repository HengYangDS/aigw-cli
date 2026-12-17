package platform

import (
	"errors"
	"fmt"
	"slices"
)

// FileError is the failure of a guarded write, removal or restore of one
// file: the file, and the failure, whose text it keeps. Changed marks a file
// that differed from what the transaction had read, which the guard refuses
// to overwrite.
type FileError struct {
	Path    string
	Changed bool
	Err     error
}

// Error returns the failure's own text.
func (e *FileError) Error() string { return e.Err.Error() }

// Unwrap returns the failure.
func (e *FileError) Unwrap() error { return e.Err }

// fileError names the file that err concerns, keeping err's text.
func fileError(path string, changed bool, err error) error {
	if err == nil {
		return nil
	}
	return &FileError{Path: path, Changed: changed, Err: err}
}

// ErrCommitted marks a failure that happened after the change reached disk,
// when only the flush of the folder that holds it failed: the postimage the
// operation reports is the state the path now holds.
var ErrCommitted = errors.New("committed")

// committedError marks a failure as committed, keeping its text and chain.
type committedError struct{ err error }

func (e *committedError) Error() string { return e.err.Error() }

func (e *committedError) Unwrap() error { return e.err }

func (e *committedError) Is(target error) bool { return target == ErrCommitted }

// markCommitted marks err as committed when it is not nil.
func markCommitted(err error) error {
	if err == nil {
		return nil
	}
	return &committedError{err: err}
}

// uncommitted returns err without its committed mark, for a restore that did
// not finish: a restore reports ErrCommitted only when the state it puts back
// reached disk.
func uncommitted(err error) error {
	if err == nil || !errors.Is(err, ErrCommitted) {
		return err
	}
	if file, atFile := errors.AsType[*FileError](err); atFile {
		return fileError(file.Path, file.Changed, uncommitted(file.Err))
	}
	if committed, marked := errors.AsType[*committedError](err); marked {
		return committed.err
	}
	return err
}

// FileOutcome is one file that a failed attempt had written, and the failure
// of its restore, nil when it was restored.
type FileOutcome struct {
	Path string
	Err  error
}

// Restoration is what undoing a failed attempt did to each file that the
// attempt had written, in the order of the undo.
type Restoration []FileOutcome

// Err joins the restores that failed, each naming its file, and is nil when
// every file was restored.
func (restoration Restoration) Err() error {
	var failures []error
	for _, outcome := range restoration {
		switch {
		case outcome.Err == nil:
		case outcome.Path == "":
			failures = append(failures, outcome.Err)
		default:
			failures = append(failures, fmt.Errorf("restore %s: %w", outcome.Path, outcome.Err))
		}
	}
	return errors.Join(failures...)
}

// Restore restores path to preimage while it still holds the attempt's
// postimage, through the file that a symbolic link at path names
// (RestoreFileAtomicIfPostimage), and reports the outcome at the path as given.
func Restore(path string, preimage, postimage FileSnapshot) FileOutcome {
	return FileOutcome{Path: path, Err: RestoreFileAtomicIfPostimage(path, preimage, postimage)}
}

// RestoreError is the failure of one undo of a failed attempt beyond the
// client files that a write reports, such as removing the credential reader
// that the attempt installed or restoring a Token that it stored: the undo,
// as a report names it, and why it failed. The undone effect stays.
type RestoreError struct {
	Undo string
	Err  error
}

// Error names the undo and its failure.
func (e *RestoreError) Error() string { return e.Undo + " failed: " + e.Err.Error() }

// Unwrap returns the undo's failure.
func (e *RestoreError) Unwrap() error { return e.Err }

// FailedUndo reports err, the failure of undo, as a RestoreError, and nil
// for an undo that succeeded, so that a failure that joins it keeps it
// recognizable.
func FailedUndo(undo string, err error) error {
	if err == nil {
		return nil
	}
	return &RestoreError{Undo: undo, Err: err}
}

// KeptError reports, beside a failure, what the failed attempt kept on
// purpose and why, each as a report states it: "the Token … was kept" and "a
// client file … may still read it".
type KeptError struct {
	Kept, Reason string
}

// Error names what was kept and why.
func (e *KeptError) Error() string { return e.Kept + ": " + e.Reason }

// WriteError is a failed attempt to write several files that undid the
// files it had written: its failure, as its owner reports it, and what the
// undo did to each file. A restore that failed makes the compensation
// incomplete.
type WriteError struct {
	Err      error
	Restored Restoration
}

// Error returns the attempt's failure.
func (e *WriteError) Error() string { return e.Err.Error() }

// Unwrap returns the attempt's failure.
func (e *WriteError) Unwrap() error { return e.Err }

// FailedWrite reports a write that failed with err after the attempt had
// written the files that restored lists, and undid them: err itself, marked
// as an incomplete compensation when one of those restores failed. The report
// starts with what an inner attempt that err reports undid first.
func FailedWrite(err error, restored Restoration) error {
	report := restored
	if inner, ok := errors.AsType[*WriteError](err); ok {
		report = append(slices.Clone(inner.Restored), restored...)
	}
	if len(report) == 0 {
		return err
	}
	return &WriteError{Err: CompensationFailed(err, restored.Err()), Restored: report}
}
