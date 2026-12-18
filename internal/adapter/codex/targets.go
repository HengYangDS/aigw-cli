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
	merge := func(target TargetRef, desired bool) {
		for index, existing := range union {
			if platform.SameFile(existing.ref.configured, target.configured) {
				if desired && !existingCodexStatePath(target.statePath) && existingCodexStatePath(existing.ref.statePath) {
					target.statePath = existing.ref.statePath
				}
				union[index] = codexReconciliationTarget{ref: target, desired: desired}
				return
			}
		}
		union = append(union, codexReconciliationTarget{ref: target, desired: desired})
	}
	for _, target := range normalizedBefore {
		merge(target, false)
	}
	for _, target := range normalizedAfter {
		if err := validateDesiredCodexTarget(target); err != nil {
			return nil, err
		}
		merge(target, true)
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
			if !desired {
				if state := preferredCodexStatePath(sourcePath, path); !existingCodexStatePath(normalized[index].statePath) && existingCodexStatePath(state) {
					normalized[index].statePath = state
				}
				continue
			}
			return nil, &adapter.TargetError{Path: sourcePath, Desired: desired, Err: duplicateTargetError{}}
		}
		folder, err := platform.CanonicalPath(filepath.Dir(sourcePath))
		if err != nil {
			return nil, &adapter.TargetError{Path: sourcePath, Desired: desired, Err: ownedTarget(err, target)}
		}
		target.Path = path
		target.statePath = preferredCodexStatePath(sourcePath, path)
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
	return preferredCodexStatePath(sourcePath, canonicalPath)
}

func preferredCodexStatePath(sourcePath, canonicalPath string) string {
	canonicalStatePath := codexStatePath(canonicalPath)
	if sourcePath == canonicalPath {
		return canonicalStatePath
	}
	if existingCodexStatePath(canonicalStatePath) {
		return canonicalStatePath
	}
	if sourceStatePath := codexStatePath(sourcePath); existingCodexStatePath(sourceStatePath) {
		return sourceStatePath
	}
	return canonicalStatePath
}

// existingCodexStatePath reports whether a record file is already there.
func existingCodexStatePath(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && !info.IsDir()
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
