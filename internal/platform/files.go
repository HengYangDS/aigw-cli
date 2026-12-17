package platform

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// FileSnapshot is the exact file state observed during transaction
// preparation. It deliberately captures only data, existence, digest, POSIX
// mode, and the symbolic link at the path, if one stood there: ownership,
// ACLs, and extended attributes need a separately designed cross-platform
// contract.
type FileSnapshot struct {
	Exists bool
	Data   []byte
	SHA256 string
	Mode   os.FileMode
	// LinkTarget is the link a symbolic link at the path named, as
	// Readlink returned it; empty when the path was not a link. A removal
	// takes the link with its file, so a rollback needs it to put both back.
	LinkTarget string
	// LinkFile is the file that the links at the path ended in, when one
	// stood there and its file existed. A rollback writes the preimage there,
	// because a chain of links may lead nowhere once the removal has taken
	// the file at its end.
	LinkFile string
}

// ErrCompensationIncomplete marks a failed write whose own compensation also
// failed, so some of its postimage may remain and may still be consumed.
var ErrCompensationIncomplete = errors.New("compensation incomplete")

// CompensationFailed reports cause, and, when its compensation failed too,
// both errors marked with ErrCompensationIncomplete.
func CompensationFailed(cause, compensation error) error {
	if compensation == nil {
		return cause
	}
	return fmt.Errorf("%w: %w; compensation also failed: %w", ErrCompensationIncomplete, cause, compensation)
}

type snapshotFile interface {
	io.Reader
	Stat() (os.FileInfo, error)
	Close() error
}

type temporaryFile interface {
	Name() string
	Write(value []byte) (int, error)
	Chmod(mode os.FileMode) error
	Sync() error
	Close() error
}

// CaptureFileSnapshot records a file's byte-exact current state, the link that
// the path was when it was one, and the file that the links ended in. A
// missing file is a valid snapshot because sidecars are optional.
func CaptureFileSnapshot(path string) (FileSnapshot, error) {
	link := ""
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(path)
		if err != nil {
			return FileSnapshot{}, fmt.Errorf("read %s: %w", path, err)
		}
		link = target
	}
	file, err := os.Open(path)
	if absent, refusal := MissingAt(path, FileExpected, err); absent || refusal != nil {
		if refusal != nil {
			return FileSnapshot{}, fmt.Errorf("read %s: %w", path, refusal)
		}
		return FileSnapshot{LinkTarget: link}, nil
	}
	if err != nil {
		return FileSnapshot{}, fmt.Errorf("read %s: %w", path, err)
	}
	snapshot, err := captureOpenedFile(path, file)
	snapshot.LinkTarget = link
	if link != "" && err == nil {
		// The links still lead to their file here, so this is the one moment
		// that resolves a chain whose end a removal is about to take.
		snapshot.LinkFile, _ = CanonicalPath(path)
	}
	return snapshot, err
}

func captureOpenedFile(path string, file snapshotFile) (FileSnapshot, error) {
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(file)
	if err != nil {
		return FileSnapshot{}, fmt.Errorf("read %s: %w", path, err)
	}
	info, err := file.Stat()
	if err != nil {
		return FileSnapshot{}, fmt.Errorf("inspect %s: %w", path, err)
	}
	return NewFileSnapshot(data, info.Mode()), nil
}

// WriteFileAtomicIfUnchanged makes a best-effort guarded write: it refuses to
// replace a file whose current snapshot differs from the prepared preimage.
// This is not a cross-process compare-and-swap; an uncooperative writer can
// still race the subsequent atomic rename.
func WriteFileAtomicIfUnchanged(path string, expected FileSnapshot, data []byte, defaultMode os.FileMode) (FileSnapshot, error) {
	return writeFileAtomicIfUnchanged(path, expected, data, defaultMode, true, WriteFileAtomic)
}

// WriteFileAtomicExactModeIfUnchanged is the same guarded write with the mode
// taken as given rather than inherited from the file already there. An artifact
// whose permissions are part of its contract uses this, so a mode that drifted
// wider is corrected instead of carried forward.
func WriteFileAtomicExactModeIfUnchanged(path string, expected FileSnapshot, data []byte, mode os.FileMode) (FileSnapshot, error) {
	return writeFileAtomicIfUnchanged(path, expected, data, mode, false, WriteFileAtomicExactMode)
}

func writeFileAtomicIfUnchanged(
	path string,
	expected FileSnapshot,
	data []byte,
	defaultMode os.FileMode,
	preserveExistingMode bool,
	write func(string, []byte, os.FileMode) error,
) (FileSnapshot, error) {
	current, err := CaptureFileSnapshot(path)
	if err != nil {
		return FileSnapshot{}, fileError(path, false, err)
	}
	if !current.Equal(expected) {
		return FileSnapshot{}, fileError(path, true, fmt.Errorf("preimage changed for %s; refusing to overwrite newer state", path))
	}
	target, err := WriteTarget(path)
	if err != nil {
		return FileSnapshot{}, fileError(path, false, err)
	}
	if current.LinkTarget != "" && target != current.LinkFile {
		return FileSnapshot{}, fileError(path, true, fmt.Errorf("the link at %s now names %s; refusing to overwrite newer state", path, target))
	}
	mode := defaultMode
	if preserveExistingMode && expected.Exists {
		mode = expected.Mode
	}
	postimage := NewFileSnapshot(data, mode.Perm())
	postimage.LinkTarget, postimage.LinkFile = current.LinkTarget, current.LinkFile
	if err := write(target, data, defaultMode); err != nil {
		if errors.Is(err, ErrCommitted) {
			return postimage, fileError(path, false, err)
		}
		return FileSnapshot{}, fileError(path, false, err)
	}
	return postimage, nil
}

// NewFileSnapshot captures owned bytes, their digest and permission bits for an
// existing file. The zero value represents an absent file instead.
func NewFileSnapshot(data []byte, mode os.FileMode) FileSnapshot {
	return FileSnapshot{
		Exists: true,
		Data:   append([]byte(nil), data...),
		SHA256: SHA256(data),
		Mode:   mode.Perm(),
	}
}

// SHA256 returns the lowercase hexadecimal SHA-256 of data, the digest that a
// FileSnapshot records.
func SHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// ReadSHA256 reads reader to its end and returns the lowercase hexadecimal
// SHA-256 of what it read, or the read error unwrapped.
func ReadSHA256(reader io.Reader) (string, error) {
	digest := sha256.New()
	if _, err := io.Copy(digest, reader); err != nil {
		return "", err
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

// FileSHA256 streams the file at path and returns its lowercase hexadecimal
// SHA-256, or its open, read or close error unwrapped.
func FileSHA256(path string) (digest string, err error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	return ReadSHA256(file)
}

// RemoveFileIfUnchanged removes a prepared file only when it has not changed
// since preparation. It is used for sidecars that were absent before a
// projection and must be absent again after a compensated rollback. It removes
// the path as given, so a symbolic link there is removed as the link it is; the
// credential store's files take this stricter rule.
func RemoveFileIfUnchanged(path string, expected FileSnapshot) (FileSnapshot, error) {
	return removeFileIfUnchanged(path, expected, os.Remove)
}

// RemoveFileFollowingIfUnchanged removes what RemoveFileIfUnchanged removes,
// through the file that a symbolic link at path names, and then removes the
// link itself when it is left leading nowhere: the content an owner wrote there
// goes with its file, and the path is clear for the next write. A link that
// already led nowhere when the preimage recorded it leaves nothing to take, so
// the removal clears it; a link that appeared or changed since is newer state
// and is refused. A removal that reached disk and then failed to flush its
// folder reports the state the path now holds, marked ErrCommitted.
func RemoveFileFollowingIfUnchanged(path string, expected FileSnapshot) (FileSnapshot, error) {
	current, err := CaptureFileSnapshot(path)
	if err != nil {
		return FileSnapshot{}, fileError(path, false, err)
	}
	if !current.Equal(expected) {
		// A link whose file is already gone is removed when the preimage
		// recorded that link: there is nothing left to compare or take.
		if !current.Exists && current.LinkTarget != "" && current.LinkTarget == expected.LinkTarget {
			return removeFollowingDangling(path, current)
		}
		return FileSnapshot{}, fileError(path, true, fmt.Errorf("preimage changed for %s; refusing to overwrite newer state", path))
	}
	if !current.Exists {
		if current.LinkTarget == "" {
			return FileSnapshot{}, nil
		}
		return removeFollowingDangling(path, current)
	}
	target, err := WriteTarget(path)
	if err != nil {
		return current, fileError(path, false, err)
	}
	if current.LinkTarget != "" && target != current.LinkFile {
		return current, fileError(path, true, fmt.Errorf("the link at %s now names %s; refusing to overwrite newer state", path, target))
	}
	atTarget, err := CaptureFileSnapshot(target)
	if err != nil {
		return current, fileError(path, false, err)
	}
	if !atTarget.sameContent(current) {
		return current, fileError(path, true, fmt.Errorf("preimage changed for %s; refusing to overwrite newer state", path))
	}
	if err := os.Remove(target); err != nil {
		return current, fileError(path, false, fmt.Errorf("remove %s: %w", target, err))
	}
	flushErr := flushFolder(target)
	var linkErr error
	if current.LinkTarget != "" {
		linkErr = removeDanglingLink(path)
	}
	postimage := FileSnapshot{}
	if linkErr != nil && !errors.Is(linkErr, ErrCommitted) {
		// The file is gone and the link is still there, leading nowhere.
		postimage = FileSnapshot{LinkTarget: current.LinkTarget}
	}
	// The file is gone from disk: whatever failed after it, the caller has to
	// compensate with the state the path now holds.
	return postimage, fileError(path, false, markCommitted(errors.Join(flushErr, linkErr)))
}

// removeFollowingDangling removes a link whose file is already gone and reports
// the absence the removal leaves. A flush that fails after the link was removed
// is committed, with absence as the postimage.
func removeFollowingDangling(path string, current FileSnapshot) (FileSnapshot, error) {
	if err := removeDanglingLink(path); err != nil {
		if errors.Is(err, ErrCommitted) {
			return FileSnapshot{}, fileError(path, false, err)
		}
		return current, fileError(path, false, err)
	}
	return FileSnapshot{}, nil
}

// syncDirectory flushes a folder so that a change to its entries, such as a
// replacement, a removal or a new link, reaches storage. A test replaces it to
// force a failure.
var syncDirectory = func(dir string) error {
	folder, err := os.Open(dir)
	if err != nil {
		return err
	}
	err = folder.Sync()
	if closeErr := folder.Close(); err == nil {
		err = closeErr
	}
	return err
}

// stagingPrefix names the temporary files a replacement creates, so a write
// that an interruption left unfinished is recognised in its folder.
const stagingPrefix = ".aigw-write-"

// flushFolder flushes the folder that holds path, naming path in a failure.
func flushFolder(path string) error {
	if err := syncDirectory(filepath.Dir(path)); err != nil {
		return fmt.Errorf("flush folder of %s: %w", path, err)
	}
	return nil
}

// removeDanglingLink removes path when it is a symbolic link that now leads
// nowhere. The file that the link named is gone, so the link would refuse the
// next write at the path; a link that still resolves is left as it is.
func removeDanglingLink(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && info.Mode()&os.ModeSymlink == 0) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err := os.Remove(path); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("remove %s: %w", path, err)
	}
	return markCommitted(flushFolder(path))
}

func removeFileIfUnchanged(path string, expected FileSnapshot, remove func(string) error) (FileSnapshot, error) {
	current, err := CaptureFileSnapshot(path)
	if err != nil {
		return FileSnapshot{}, fileError(path, false, err)
	}
	if !current.Equal(expected) {
		return FileSnapshot{}, fileError(path, true, fmt.Errorf("preimage changed for %s; refusing to overwrite newer state", path))
	}
	if !current.Exists {
		return FileSnapshot{}, nil
	}
	if err := remove(path); err != nil {
		return FileSnapshot{}, fileError(path, false, fmt.Errorf("remove %s: %w", path, err))
	}
	return FileSnapshot{}, fileError(path, false, markCommitted(flushFolder(path)))
}

// RestoreFileAtomicIfPostimage restores a prepared preimage only while the
// file still equals the transaction's own postimage. It never overwrites a
// newer external edit.
func RestoreFileAtomicIfPostimage(path string, preimage, postimage FileSnapshot) error {
	return restoreFileAtomicIfPostimage(path, preimage, postimage, os.Remove)
}

func restoreFileAtomicIfPostimage(path string, preimage, postimage FileSnapshot, remove func(string) error) error {
	current, err := CaptureFileSnapshot(path)
	if err != nil {
		return fileError(path, false, err)
	}
	if !current.Equal(postimage) {
		return fileError(path, true, fmt.Errorf("postimage changed for %s; refusing to overwrite newer state", path))
	}
	// The removal took the link with the file it named, so the link has to
	// stand again before the preimage's file can be written at what it names.
	if preimage.LinkTarget != "" {
		return restoreLink(path, preimage, postimage, current)
	}
	if !preimage.Exists && !current.Exists {
		// The file is already gone; a link left leading nowhere still has to
		// go, or it refuses the next write at the path.
		return fileError(path, false, removeDanglingLink(path))
	}
	// The file that a link names is the file the attempt wrote, so the restore
	// writes or removes that file, then drops a link it leaves leading nowhere.
	target, err := WriteTarget(path)
	if err != nil {
		return fileError(path, false, err)
	}
	if preimage.Exists {
		return fileError(path, false, WriteFileAtomicExactMode(target, preimage.Data, preimage.Mode))
	}
	if err := remove(target); err != nil {
		return fileError(path, false, fmt.Errorf("remove %s: %w", target, err))
	}
	flushErr := markCommitted(flushFolder(target))
	if linkErr := removeDanglingLink(path); linkErr != nil {
		return fileError(path, false, errors.Join(uncommitted(flushErr), linkErr))
	}
	return fileError(path, false, flushErr)
}

// restoreLink puts back the symbolic link that a removal took, and then the
// file it names, as the preimage recorded them. The file is written at the
// path that the snapshot recorded, because the links between may lead nowhere
// once the removal has taken the file at the end. A link or a file that
// someone else put at the path, and a file at the end that holds a newer
// state, are refused as newer external state.
func restoreLink(path string, preimage, postimage, current FileSnapshot) error {
	if current.LinkTarget != "" && current.LinkTarget != preimage.LinkTarget {
		return fileError(path, true, fmt.Errorf("the link at %s now names %s; refusing to overwrite newer state", path, current.LinkTarget))
	}
	if current.LinkTarget == "" && current.Exists {
		return fileError(path, true, fmt.Errorf("a file stands at %s where the preimage had a link; refusing to overwrite newer state", path))
	}
	// The refusal comes before the link is made: a rollback that reports it
	// leaves the path as it found it. Bytes that reached the file with only a
	// failed folder flush come back too, and the link is still put back.
	target := ""
	var writeErr error
	if preimage.Exists {
		written, err := writeLinkFile(path, preimage, postimage)
		if err != nil && !errors.Is(err, ErrCommitted) {
			return err
		}
		writeErr, target = err, written
	}
	var linkErr error
	if current.LinkTarget == "" {
		if err := os.Symlink(preimage.LinkTarget, path); err != nil {
			linkErr = fileError(path, false, fmt.Errorf("restore the link %s: %w", path, err))
		} else if err := markCommitted(flushFolder(path)); err != nil {
			linkErr = fileError(path, false, err)
		}
	}
	if linkErr != nil {
		return errors.Join(uncommitted(writeErr), linkErr)
	}
	if !preimage.Exists {
		return writeErr
	}
	// A link between the path and the file may have been pointed elsewhere
	// since the capture: the recorded file is written, but the path no longer
	// leads to it, so the rollback reports that instead of a restoration.
	if landed, err := CanonicalPath(path); err != nil || landed != target {
		failure := fileError(path, true, fmt.Errorf("the link at %s no longer leads to %s; the preimage is not restored where it is read", path, target))
		return errors.Join(uncommitted(writeErr), failure)
	}
	return writeErr
}

// writeLinkFile writes the preimage's bytes at the file its links resolved to
// and answers that file. Bytes that match neither the preimage nor the
// postimage are refused as newer state, and the bytes come back before the
// link: a write that fails then leaves the path as the removal left it.
func writeLinkFile(path string, preimage, postimage FileSnapshot) (string, error) {
	target, err := linkFile(path, preimage)
	if err != nil {
		return "", fileError(path, false, err)
	}
	atTarget, err := CaptureFileSnapshot(target)
	if err != nil {
		return "", fileError(path, false, err)
	}
	if atTarget.LinkTarget != "" || (atTarget.Exists && !atTarget.sameContent(preimage) && !atTarget.sameContent(postimage)) {
		return "", fileError(path, true, fmt.Errorf("%s changed after the removal; refusing to overwrite newer state", target))
	}
	if err := WriteFileAtomicExactMode(target, preimage.Data, preimage.Mode); err != nil {
		if errors.Is(err, ErrCommitted) {
			// The bytes reached the file; only its folder flush failed.
			return target, fileError(path, false, err)
		}
		return "", fileError(path, false, err)
	}
	return target, nil
}

// linkFile is the file that a preimage's link names: the path that the capture
// resolved, or, for a snapshot taken before it recorded one, the link's own
// text resolved now.
func linkFile(path string, preimage FileSnapshot) (string, error) {
	if preimage.LinkFile != "" {
		return preimage.LinkFile, nil
	}
	named := preimage.LinkTarget
	if !filepath.IsAbs(named) {
		named = filepath.Join(filepath.Dir(path), named)
	}
	return CanonicalPath(named)
}

// Equal compares existence, bytes, digest, permissions and the symbolic link
// at the path exactly. It does not infer ownership, normalize configuration or
// ignore a changed permission mode: a link standing where a snapshot recorded a
// file, or a link repointed elsewhere, is different state.
func (snapshot FileSnapshot) Equal(other FileSnapshot) bool {
	return snapshot.sameContent(other) &&
		snapshot.LinkTarget == other.LinkTarget &&
		snapshot.LinkFile == other.LinkFile
}

// sameContent compares what a path holds, ignoring the link that leads to it:
// for comparing a snapshot of a link path with the file the link names.
func (snapshot FileSnapshot) sameContent(other FileSnapshot) bool {
	return snapshot.Exists == other.Exists &&
		snapshot.SHA256 == other.SHA256 &&
		snapshot.Mode == other.Mode &&
		bytes.Equal(snapshot.Data, other.Data)
}

// WriteFileAtomic replaces one owned file atomically while preserving its requested mode.
func WriteFileAtomic(path string, data []byte, defaultMode os.FileMode) error {
	return writeFileAtomic(path, data, defaultMode, true)
}

// WriteFileAtomicExactMode replaces a file without inheriting the current
// target mode. It is used where the mode is part of what is being written:
// byte-and-mode-exact transaction rollback, and artifacts whose permissions are
// a contract rather than a user preference.
func WriteFileAtomicExactMode(path string, data []byte, mode os.FileMode) error {
	return writeFileAtomic(path, data, mode, false)
}

func writeFileAtomic(path string, data []byte, defaultMode os.FileMode, preserveExistingMode bool) (result error) {
	// A failure names the file that the write replaces, never the temporary
	// file that it goes through, whose name changes with every run.
	defer func() { result = AtTarget(path, result) }()
	mode := defaultMode
	if preserveExistingMode {
		if info, err := os.Stat(path); err == nil {
			mode = info.Mode().Perm()
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("inspect %s: %w", path, err)
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create parent directory: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), stagingPrefix+"*")
	if err != nil {
		return fmt.Errorf("create temporary file: %w", err)
	}
	tmpName := tmp.Name()
	defer func() {
		if result != nil {
			if err := os.Remove(tmpName); err != nil && !os.IsNotExist(err) {
				result = errors.Join(result, fmt.Errorf("remove temporary file %s: %w", tmpName, err))
			}
		}
	}()
	return commitTemporaryFile(tmp, path, data, mode)
}

// AtTarget reports err, the failure of a write that replaces target through a
// temporary file, as an operating-system error at target, its operation's
// intended destination, as a write there, keeping the error. A failure that
// names no path, or already names target, returns unchanged.
func AtTarget(target string, err error) error {
	if err == nil {
		return nil
	}
	failure, atPath := errors.AsType[*fs.PathError](err)
	if link, atLink := errors.AsType[*os.LinkError](err); atLink && (!atPath || failure.Path != target) {
		return &targetError{target: target, err: err, cause: link.Err}
	}
	if !atPath || filepath.Clean(failure.Path) == filepath.Clean(target) {
		return err
	}
	return &targetError{target: target, err: err, cause: failure.Err}
}

// targetError is a write's failure at its intended target: a path error at
// the target for every reader, which keeps the message and chain of the
// failure that it reports. It is a write, which a flag on the target or its
// folder can refuse.
type targetError struct {
	target     string
	err, cause error
}

func (e *targetError) Error() string { return e.err.Error() }

// Unwrap returns the path error at the target, and the failure as it was.
func (e *targetError) Unwrap() []error {
	return []error{&fs.PathError{Op: "write", Path: e.target, Err: e.cause}, e.err}
}

func commitTemporaryFile(tmp temporaryFile, path string, data []byte, mode os.FileMode) (result error) {
	closed := false
	defer func() {
		if !closed {
			if err := tmp.Close(); err != nil {
				result = errors.Join(result, fmt.Errorf("close temporary file: %w", err))
			}
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		return fmt.Errorf("write temporary file: %w", err)
	}
	if err := tmp.Chmod(mode); err != nil {
		return fmt.Errorf("set temporary mode: %w", err)
	}
	if err := orderedSync(tmp); err != nil {
		return fmt.Errorf("sync temporary file: %w", err)
	}
	err := tmp.Close()
	closed = true
	if err != nil {
		return fmt.Errorf("close temporary file: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("replace %s: %w", path, err)
	}
	return markCommitted(flushFolder(path))
}
