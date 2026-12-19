package program

import (
	"aigw-cli/internal/platform"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

var writeFileAtomic = platform.WriteFileAtomic

// InstallPlan is what Install would do: place the running program at Path,
// keeping the program that it replaces at Rollback, unless Path already
// holds this program.
type InstallPlan struct {
	Path      string
	Rollback  string
	Unchanged bool
}

// PlanInstall returns what Install would do, and writes nothing.
func PlanInstall(source, target string) (InstallPlan, error) {
	plan, _, _, err := planInstall(source, target)
	return plan, err
}

// planInstall decides an installation and returns the program bytes and the
// bytes of the program that it replaces, if any.
func planInstall(source, target string) (InstallPlan, []byte, []byte, error) {
	if err := RequirePortableOwnership(source); err != nil {
		return InstallPlan{}, nil, nil, err
	}
	// Before the ownership check, whose symbolic-link resolution reports a file
	// used as a folder differently: a file in the way, or a link that
	// leads nowhere, which a create through it cannot pass, refuses the target,
	// and the preview promises no folder that the install cannot create.
	if err := platform.RefuseBlockedFile(target); err != nil {
		return InstallPlan{}, nil, nil, err
	}
	if err := RequirePortableOwnership(target); err != nil {
		return InstallPlan{}, nil, nil, err
	}
	sourcePath := filepath.Clean(source)
	targetPath, err := admittedPath(target)
	if err != nil {
		return InstallPlan{}, nil, nil, err
	}
	if sourcePath == targetPath {
		return InstallPlan{}, nil, nil, samePathError{}
	}
	rollback, err := RollbackPath(target)
	if err != nil {
		return InstallPlan{}, nil, nil, err
	}
	if filepath.Base(targetPath) == rollbackName {
		return InstallPlan{}, nil, nil, rollbackTargetError{}
	}
	sourceInfo, err := os.Stat(sourcePath)
	if err != nil {
		return InstallPlan{}, nil, nil, fmt.Errorf("read portable AIGW executable: %w", err)
	}
	if !sourceInfo.Mode().IsRegular() {
		return InstallPlan{}, nil, nil, fmt.Errorf("read portable AIGW executable %s: not a regular file", sourcePath)
	}
	targetInfo, statErr := os.Stat(targetPath)
	if statErr == nil {
		if err := admitInstallTargetFile(sourceInfo, targetInfo, target); err != nil {
			return InstallPlan{}, nil, nil, err
		}
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return InstallPlan{}, nil, nil, fmt.Errorf("inspect installed portable AIGW executable: %w", statErr)
	}
	data, err := os.ReadFile(sourcePath)
	if err != nil {
		return InstallPlan{}, nil, nil, fmt.Errorf("read portable AIGW executable: %w", err)
	}
	previous, err := os.ReadFile(targetPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return InstallPlan{}, nil, nil, fmt.Errorf("read installed portable AIGW executable: %w", err)
	}
	plan := InstallPlan{Path: targetPath}
	switch {
	case err != nil:
		previous = nil
	case bytes.Equal(data, previous):
		plan.Unchanged = true
	default:
		plan.Rollback = rollback
		if err := refuseRollbackDirectory(plan.Rollback); err != nil {
			return InstallPlan{}, nil, nil, err
		}
	}
	return plan, data, previous, nil
}

// admitInstallTargetFile refuses a directory, a non-regular file or the
// source itself at the installation target.
func admitInstallTargetFile(sourceInfo, targetInfo os.FileInfo, target string) error {
	switch {
	case targetInfo.IsDir():
		return &TargetDirectoryError{Path: target}
	case !targetInfo.Mode().IsRegular():
		return notRegularFileError{path: target}
	case os.SameFile(sourceInfo, targetInfo):
		return samePathError{}
	}
	return nil
}

// rollbackName is the file name that AIGW reserves for the rollback copy.
const rollbackName = ".aigw.previous"

// admittedPath resolves symbolic links only when the path climbs through "..":
// cleaning such a path first would interpret the traversal after a link where
// the operating system interprets it through the link. Any other spelling is
// cleaned as the operator gave it.
func admittedPath(path string) (string, error) {
	climbs := slices.Contains(strings.FieldsFunc(path, func(r rune) bool { return r == '/' || r == '\\' }), "..")
	if !climbs {
		return filepath.Clean(path), nil
	}
	// filepath.Abs cleans first, which would apply ".." before a link.
	absolute := path
	if !filepath.IsAbs(absolute) {
		working, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("resolve portable AIGW path: %w", err)
		}
		absolute = working + string(filepath.Separator) + absolute
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("resolve portable AIGW path: %w", err)
		}
		return resolveParentKeepingTraversal(absolute)
	}
	return resolved, nil
}

// resolveParentKeepingTraversal resolves a missing path's parent without
// cleaning the path first, so ".." after a link follows the link.
func resolveParentKeepingTraversal(path string) (string, error) {
	cut := strings.LastIndexAny(path, `\/`)
	if cut <= 0 {
		return path, nil
	}
	parent, name := path[:cut], path[cut+1:]
	resolved, err := filepath.EvalSymlinks(parent)
	if err != nil {
		if absent, refusal := platform.MissingAt(parent, platform.FolderExpected, err); refusal != nil {
			return "", fmt.Errorf("resolve portable AIGW path: %w", refusal)
		} else if absent {
			resolved, err = resolveParentKeepingTraversal(parent)
		}
		if err != nil {
			return "", fmt.Errorf("resolve portable AIGW path: %w", err)
		}
	}
	return filepath.Join(resolved, name), nil
}

// Install atomically places the current executable at the requested portable target while retaining one rollback copy.
func Install(source, target string) error {
	plan, data, previous, err := planInstall(source, target)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(plan.Path), 0o755); err != nil {
		return fmt.Errorf("create portable installation directory: %w", err)
	}
	if plan.Unchanged {
		return os.Chmod(plan.Path, 0o755)
	}
	var previousMode os.FileMode = 0o755
	if plan.Rollback != "" {
		if current, statErr := os.Stat(plan.Path); statErr == nil {
			previousMode = current.Mode().Perm()
		}
	}
	// The new program is activated before the rollback copy is rotated, so a
	// failed activation keeps the earlier rollback copy that it would restore.
	if err := writeFileAtomic(plan.Path, data, 0o755); err != nil {
		return err
	}
	if err := os.Chmod(plan.Path, 0o755); err != nil {
		return err
	}
	if plan.Rollback != "" {
		if err := writeFileAtomic(plan.Rollback, previous, previousMode); err != nil {
			return fmt.Errorf("save previous portable AIGW executable: %w", err)
		}
	}
	return nil
}

// lstatProgramFile reads a program file's own entry. A test replaces it to
// report a path through a regular file as a missing path.
var lstatProgramFile = os.Lstat

// PlanUninstall returns the files among the portable executable and its owned
// rollback copy that Uninstall would remove, and removes nothing.
func PlanUninstall(target string) ([]string, error) {
	if err := admitUninstall(target); err != nil {
		return nil, err
	}
	return presentProgramFiles(target)
}

// presentProgramFiles returns the program file and its rollback copy that
// exist, refusing either one whose path runs through a regular file, even
// when the operating system reports it as a missing path.
func presentProgramFiles(target string) ([]string, error) {
	rollback, err := RollbackPath(target)
	if err != nil {
		return nil, err
	}
	present := []string{}
	for _, path := range []string{target, rollback} {
		_, err := lstatProgramFile(path)
		if err == nil {
			present = append(present, path)
			continue
		}
		if absent, refusal := platform.MissingAt(path, platform.FileExpected, err); refusal != nil {
			return nil, fmt.Errorf("inspect portable AIGW file %s: %w", path, refusal)
		} else if !absent {
			return nil, fmt.Errorf("inspect portable AIGW file %s: %w", path, err)
		}
	}
	return present, nil
}

// RefuseDirectories refuses a directory at the portable program's path or at
// its rollback copy's path, where AIGW keeps only program files, before
// anything changes.
func RefuseDirectories(target string) error {
	if info, err := os.Lstat(target); err == nil && info.IsDir() {
		return &TargetDirectoryError{Path: target}
	}
	rollback, err := RollbackPath(target)
	if err != nil {
		return err
	}
	return refuseRollbackDirectory(rollback)
}

// samePathError is an installation of the running program onto its own file.
type samePathError struct{}

func (samePathError) Error() string { return "source and target resolve to the same path" }

// NextAction is the step after which the command succeeds.
func (samePathError) NextAction() string {
	return "This program is already at that path. To install it elsewhere, run the same command with --path naming another file."
}

// TargetDirectoryError is a directory at the path of the portable program,
// which AIGW neither replaces nor removes. The command succeeds with a path
// that names the program file.
type TargetDirectoryError struct{ Path string }

// Error names the directory and what to name instead.
func (e *TargetDirectoryError) Error() string {
	return fmt.Sprintf("portable AIGW file %s is a directory; name the program file", e.Path)
}

// refuseRollbackDirectory refuses a directory at the rollback copy's path,
// which AIGW did not write and neither removes nor replaces.
func refuseRollbackDirectory(path string) error {
	if info, err := os.Lstat(path); err == nil && info.IsDir() {
		return rollbackDirectoryError{path: path}
	}
	return nil
}

// rollbackDirectoryError is a directory at the rollback copy's path. The
// command succeeds once that directory moves. It names the rollback copy by
// its file name, which is the same beside every program, and never the
// program's private directory.
type rollbackDirectoryError struct{ path string }

func (e rollbackDirectoryError) name() string {
	return e.path[strings.LastIndexAny(e.path, `/\`)+1:]
}

func (e rollbackDirectoryError) Error() string {
	return fmt.Sprintf("rollback copy path %s beside the program is a directory that AIGW did not write; move it, then run the command again", e.name())
}

// NextAction is the step after which the command succeeds.
func (e rollbackDirectoryError) NextAction() string {
	return "Move the directory " + e.name() + " beside the program, then run the command again."
}

// admitUninstall refuses an uninstall target that AIGW does not own, that is
// empty, that names the reserved rollback file, or whose program or rollback
// copy path holds a directory or a non-regular file.
func admitUninstall(target string) error {
	if err := RequirePortableOwnership(target); err != nil {
		return err
	}
	if strings.TrimSpace(target) == "" {
		return errors.New("portable uninstall target is empty")
	}
	resolved, err := admittedPath(target)
	if err != nil {
		return err
	}
	if filepath.Base(filepath.Clean(target)) == rollbackName {
		return rollbackTargetError{}
	}
	if err := RefuseDirectories(target); err != nil {
		return err
	}
	rollback, err := RollbackPath(target)
	if err != nil {
		return err
	}
	for _, path := range []string{resolved, rollback} {
		info, err := os.Lstat(path)
		if err == nil && !info.IsDir() && info.Mode()&os.ModeSymlink == 0 && !info.Mode().IsRegular() {
			return notRegularFileError{path: path}
		}
	}
	return nil
}

// Uninstall removes the portable executable and its owned rollback copy while tolerating absence.
func Uninstall(target string) error {
	if err := admitUninstall(target); err != nil {
		return err
	}
	targetPath, err := admittedPath(target)
	if err != nil {
		return err
	}
	rollback, err := RollbackPath(target)
	if err != nil {
		return err
	}
	for _, path := range []string{targetPath, rollback} {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove portable AIGW file %s: %w", path, err)
		}
	}
	return nil
}

// notRegularFileError is a non-regular file, such as a pipe or a device, at a
// portable program path; AIGW neither reads nor replaces it.
type notRegularFileError struct{ path string }

func (e notRegularFileError) Error() string {
	return fmt.Sprintf("portable AIGW file %s is not a regular file; name the program file", e.path)
}

// rollbackTargetError is an installation or removal target that names the
// rollback copy's reserved file name.
type rollbackTargetError struct{}

func (rollbackTargetError) Error() string {
	return "portable AIGW file cannot be named " + rollbackName + ", which AIGW reserves for the rollback copy"
}
