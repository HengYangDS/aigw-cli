package codex

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/adapter/surface"
	"aigw-cli/internal/platform"
)

func codexTargetUnion(before, after []TargetRef) ([]codexReconciliationTarget, error) {
	normalizedBefore, err := normalizeCodexTargets(before, false)
	if err != nil {
		return nil, err
	}
	normalizedAfter, err := normalizeCodexTargets(after, true)
	if err != nil {
		return nil, err
	}
	union := make([]codexReconciliationTarget, 0, len(normalizedBefore)+len(normalizedAfter))
	// A kept target replaces the dropped one that names the same file, however
	// each is spelled, so one file is never both restored and projected.
	merge := func(target TargetRef, desired bool) error {
		for index, existing := range union {
			if platform.SameFile(existing.ref.configured, target.configured) {
				statePath, err := mergeCodexRecordPath(target.statePath, existing.ref.statePath)
				if err != nil {
					return &adapter.TargetError{Path: target.Path, Desired: desired, Err: err}
				}
				target.statePath = statePath
				union[index] = codexReconciliationTarget{ref: target, desired: desired}
				return nil
			}
		}
		union = append(union, codexReconciliationTarget{ref: target, desired: desired})
		return nil
	}
	for _, target := range normalizedBefore {
		if err := merge(target, false); err != nil {
			return nil, err
		}
	}
	for _, target := range normalizedAfter {
		if err := validateDesiredCodexTarget(target); err != nil {
			return nil, err
		}
		if err := merge(target, true); err != nil {
			return nil, err
		}
	}
	sort.Slice(union, func(left, right int) bool { return union[left].ref.Path < union[right].ref.Path })
	return union, nil
}

// normalizeCodexTargets resolves each target's path, keeping it as
// configured for reports. A target that cannot be resolved, or that names the
// same file as another, fails as that target, which desired says the change
// keeps.
func normalizeCodexTargets(values []TargetRef, desired bool) ([]TargetRef, error) {
	normalized := make([]TargetRef, 0, len(values))
	for _, target := range values {
		if target.Path == "" || target.SurfaceID == "" {
			return nil, fmt.Errorf("Codex target requires surface_id and path")
		}
		sourcePath, err := absoluteCodexTargetPath(target.Path)
		if err != nil {
			return nil, &adapter.TargetError{Path: target.Path, Desired: desired, Err: err}
		}
		path, err := platform.CanonicalPath(sourcePath)
		if err != nil {
			return nil, &adapter.TargetError{Path: sourcePath, Desired: desired, Err: ownedTarget(err, target)}
		}
		if index := slices.IndexFunc(normalized, func(kept TargetRef) bool { return platform.SameFile(kept.configured, sourcePath) }); index >= 0 {
			// A configuration from before sync converged one file's names, which
			// the change drops, has nothing to plan twice; a record that an
			// earlier release left beside the link is kept for its migration.
			if desired {
				return nil, &adapter.TargetError{Path: sourcePath, Desired: desired, Err: duplicateTargetError{}}
			}
			state, err := codexRecordChoice(sourcePath, path)
			if err != nil {
				return nil, &adapter.TargetError{Path: sourcePath, Desired: desired, Err: err}
			}
			statePath, err := mergeCodexRecordPath(normalized[index].statePath, state)
			if err != nil {
				return nil, &adapter.TargetError{Path: sourcePath, Desired: desired, Err: err}
			}
			normalized[index].statePath = statePath
			continue
		}
		statePath, err := codexRecordChoice(sourcePath, path)
		if err != nil {
			return nil, &adapter.TargetError{Path: sourcePath, Desired: desired, Err: err}
		}
		folder, err := platform.CanonicalPath(filepath.Dir(sourcePath))
		if err != nil {
			return nil, &adapter.TargetError{Path: sourcePath, Desired: desired, Err: ownedTarget(err, target)}
		}
		target.Path = path
		target.statePath = statePath
		target.configured, target.configuredFolder = sourcePath, folder
		normalized = append(normalized, target)
	}
	sort.Slice(normalized, func(left, right int) bool { return normalized[left].Path < normalized[right].Path })
	return normalized, nil
}

// ownedTarget marks a path failure of target as a file that the operator gave,
// and creates unless sync creates it again in Codex's default home.
func ownedTarget(err error, target TargetRef) error {
	if failure, classified := errors.AsType[*platform.PathConditionError](err); classified {
		return failure.Owned(!target.CreateIfAbsent)
	}
	return err
}

// duplicateTargetError refuses two configured targets that name one file. A
// sync converges them into one, so a refusal here came from an explicit edit,
// whose own command line names the targets again.
type duplicateTargetError struct{}

func (duplicateTargetError) Error() string {
	return "Codex config target is duplicated: another target names the same file"
}

// NextAction names each file once with client edit.
func (duplicateTargetError) NextAction() string {
	return "aigw client edit codex --target <file>, naming each Codex configuration file once"
}

func absoluteCodexTargetPath(path string) (string, error) {
	absolute, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		return "", fmt.Errorf("resolve Codex target: %w", err)
	}
	return absolute, nil
}

// codexRecordPath is where AIGW keeps its record of the Codex file that path
// names, for every surface that reads or writes it. A path through a symbolic
// link keeps the record beside the resolved file, so two targets that resolve
// to one file share it; a record that an earlier release left beside the link
// is read until the next write moves it beside the resolved file.
func codexRecordPath(path string) string {
	sourcePath, err := absoluteCodexTargetPath(path)
	if err != nil {
		return codexStatePath(path)
	}
	canonicalPath, err := platform.CanonicalPath(sourcePath)
	if err != nil {
		return codexStatePath(sourcePath)
	}
	statePath, err := codexRecordChoice(sourcePath, canonicalPath)
	if err != nil {
		return codexStatePath(canonicalPath)
	}
	return statePath
}

// codexRecordConflict names two AIGW records for one Codex file: one beside
// the resolved file and one that an earlier release left beside the link.
const codexRecordConflict = "Codex sidecar conflict: another AIGW record exists beside the resolved configuration file"

// codexRecordChoice picks where the record of the configured file sourcePath
// is read and written: beside the resolved file canonicalPath, or beside the
// link as an earlier release left it until the next write moves it. Two
// existing records are a conflict, and a record path that cannot be read or
// is a directory is refused rather than taken for absence.
func codexRecordChoice(sourcePath, canonicalPath string) (string, error) {
	canonicalStatePath := codexStatePath(canonicalPath)
	canonical, err := existingCodexRecord(canonicalStatePath)
	if err != nil {
		return "", err
	}
	if sourcePath == canonicalPath {
		return canonicalStatePath, nil
	}
	sourceStatePath := codexStatePath(sourcePath)
	legacy, err := existingCodexRecord(sourceStatePath)
	if err != nil {
		return "", err
	}
	switch {
	// The two spellings may name one file through a link in a parent folder.
	case canonical && legacy && !platform.SameFile(canonicalStatePath, sourceStatePath):
		return "", errors.New(codexRecordConflict)
	case canonical:
		return canonicalStatePath, nil
	case legacy:
		return sourceStatePath, nil
	}
	return canonicalStatePath, nil
}

// mergeCodexRecordPath combines the records that two targets naming one file
// chose: an existing record is kept, and two distinct existing records are
// refused rather than one left behind.
func mergeCodexRecordPath(kept, incoming string) (string, error) {
	keptExists, err := existingCodexRecord(kept)
	if err != nil {
		return "", err
	}
	incomingExists, err := existingCodexRecord(incoming)
	if err != nil {
		return "", err
	}
	switch {
	case keptExists && incomingExists && kept != incoming && !platform.SameFile(kept, incoming):
		return "", errors.New(codexRecordConflict)
	case keptExists:
		return kept, nil
	case incomingExists:
		return incoming, nil
	}
	return kept, nil
}

// existingCodexRecord reports whether a record file is already at path.
// Absence is false; any other failure, and a directory there, is an error,
// because a record that cannot be read must not be overwritten or ignored.
func existingCodexRecord(path string) (bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read Codex adapter state: %w", err)
	}
	if info.IsDir() {
		return false, fmt.Errorf("Codex adapter state %s is a directory", path)
	}
	return true, nil
}

func targetCodexStatePath(target TargetRef) string {
	if target.statePath != "" {
		return target.statePath
	}
	return codexStatePath(target.Path)
}

// validateDesiredCodexTarget refuses a surface other than a Codex home. The
// refusal keeps the text that released versions print.
func validateDesiredCodexTarget(target TargetRef) error {
	if !IsHome(surface.ID(target.SurfaceID)) {
		return fmt.Errorf("Codex target %s cannot use authority aigw with file mode %s", target.SurfaceID, ProjectionFullSelection)
	}
	return nil
}

// HomeTarget names the existing configuration at path as the default Codex
// Home.
func HomeTarget(path string) TargetRef {
	return TargetRef{SurfaceID: string(HomeDefault), Path: path}
}
