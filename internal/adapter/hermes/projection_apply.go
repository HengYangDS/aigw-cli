package hermes

import (
	"errors"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/platform"
)

// Receipt retains the exact file snapshots needed for guarded compensation:
// each file that the plan wrote or removed, in that order.
type Receipt struct {
	path    string
	files   []writtenFile
	changed bool
}

// writtenFile is one file that a plan wrote or removed, with its preimage and
// postimage.
type writtenFile struct {
	path          string
	before, after platform.FileSnapshot
}

// These seams let the projection tests inject a committed failure.
var (
	writeFileIfUnchanged  = platform.WriteFileAtomicIfUnchanged
	removeFileIfUnchanged = platform.RemoveFileIfUnchanged
	restoreFile           = platform.Restore
)

// fileChange is one file that applying a plan writes, or removes.
type fileChange struct {
	path   string
	before platform.FileSnapshot
	data   []byte
	remove bool
}

// changes are the files that applying the plan writes or removes, in the
// order that makes a failure recoverable: the configuration, the record of
// owned settings, and the ownership state last. A configuration that the plan
// keeps is written with the bytes that it holds, which guards the records
// against an edit since the plan read it; one that is absent stays absent.
func (plan *Plan) changes() []fileChange {
	var changes []fileChange
	switch {
	case plan.removeConfig:
		changes = append(changes, fileChange{path: plan.path, before: plan.configBefore, remove: true})
	case !plan.keepConfig || plan.configBefore.Exists:
		changes = append(changes, fileChange{path: plan.path, before: plan.configBefore, data: plan.configAfter})
	}
	owned := adapter.OwnedSettingsPath(plan.path)
	switch plan.owned {
	case adapter.SettingsRecordUnchanged:
	case adapter.SettingsRecordWritten:
		changes = append(changes, fileChange{path: owned, before: plan.ownedBefore, data: plan.ownedAfter})
	case adapter.SettingsRecordRemoved:
		changes = append(changes, fileChange{path: owned, before: plan.ownedBefore, remove: true})
	}
	state := plan.path + adapter.StateSuffix
	switch {
	case plan.Action == "remove" && plan.stateBefore.Exists:
		changes = append(changes, fileChange{path: state, before: plan.stateBefore, remove: true})
	case plan.Action == "write" && plan.stateAfter != nil:
		changes = append(changes, fileChange{path: state, before: plan.stateBefore, data: plan.stateAfter})
	}
	return changes
}

// Apply commits the prepared projection while protecting newer edits. A
// failure gives back, newest first, each file that the plan already wrote.
func (plan *Plan) Apply() (Receipt, error) {
	if plan.Action == "unchanged" {
		return Receipt{}, nil
	}
	receipt := Receipt{path: plan.path, changed: true}
	for _, change := range plan.changes() {
		var after platform.FileSnapshot
		var err error
		if change.remove {
			after, err = removeFileIfUnchanged(change.path, change.before)
		} else {
			after, err = writeFileIfUnchanged(change.path, change.before, change.data, 0o600)
		}
		if err != nil {
			if errors.Is(err, platform.ErrCommitted) {
				receipt.files = append(receipt.files, writtenFile{path: change.path, before: change.before, after: after})
			}
			return Receipt{}, platform.FailedWrite(err, receipt.Restore())
		}
		receipt.files = append(receipt.files, writtenFile{path: change.path, before: change.before, after: after})
	}
	return receipt, nil
}

// Rollback restores only the receipt's unchanged postimages.
func (receipt Receipt) Rollback() error {
	return receipt.Restore().Err()
}

// Restore rolls the projection back as Rollback does and reports each file
// that it restored. It retains AIGW's records when restoring the
// configuration is unsafe, since they describe the file as it stays.
func (receipt Receipt) Restore() platform.Restoration {
	if !receipt.changed {
		return nil
	}
	restored := make(platform.Restoration, 0, len(receipt.files))
	for _, file := range receipt.files {
		outcome := restoreFile(file.path, file.before, file.after)
		restored = append(restored, outcome)
		// A configuration whose restore reached disk but failed to flush is
		// back; only one that could not be restored keeps the records that
		// describe it as it was.
		if outcome.Err != nil && file.path == receipt.path && !errors.Is(outcome.Err, platform.ErrCommitted) {
			break
		}
	}
	return restored
}
