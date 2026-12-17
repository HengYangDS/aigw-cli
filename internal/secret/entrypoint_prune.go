package secret

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"aigw-cli/internal/platform"
)

// ReaderPair is one owned versioned credential reader in the credential
// namespace: the path of its reader file and the bytes of the reader file and
// its receipt.
type ReaderPair struct {
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
}

// KeptEntrypoint is one entry in the credential namespace that a prune leaves
// in place, with the bytes its regular files hold.
type KeptEntrypoint struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

// EntrypointPrune reports what scanning or pruning the credential namespace
// beside the current reader found: the folder, the owned reader pairs that
// were removed or would be removed, and every other entry kept.
type EntrypointPrune struct {
	Namespace string
	Removed   []ReaderPair
	Kept      []KeptEntrypoint
}

// Bytes returns the total bytes of the removed reader pairs.
func (p EntrypointPrune) Bytes() int64 {
	var total int64
	for _, pair := range p.Removed {
		total += pair.Bytes
	}
	return total
}

// ScanEntrypoints reports the owned versioned reader pairs in the credential
// namespace that current names, and every other entry there, without changing
// anything. An absent namespace has nothing to scan.
func ScanEntrypoints(current string) (EntrypointPrune, error) {
	namespace, name, ok := versionedEntrypointIdentity(current)
	if !ok {
		return EntrypointPrune{}, errors.New("credential reader path is not versioned")
	}
	result := EntrypointPrune{Namespace: namespace}
	info, err := os.Lstat(namespace)
	if errors.Is(err, os.ErrNotExist) {
		return result, nil
	}
	if err != nil {
		return result, fmt.Errorf("inspect credential folder: %w", err)
	}
	if err := validatePrivateDirectory(info); err != nil {
		return result, fmt.Errorf("credential folder %s: %w", namespace, err)
	}
	entries, err := os.ReadDir(namespace)
	if err != nil {
		return result, fmt.Errorf("read credential folder: %w", err)
	}
	for _, entry := range entries {
		path := filepath.Join(namespace, entry.Name())
		if pair, owned := ownedReaderPair(namespace, name, entry); owned {
			result.Removed = append(result.Removed, pair)
			continue
		}
		result.Kept = append(result.Kept, KeptEntrypoint{Path: path, Size: entryBytes(path)})
	}
	return result, nil
}

// entryBytes is the size a kept entry reports: a regular file's own size, or
// the sum of the regular files below a folder. A symbolic link is neither read
// nor followed.
func entryBytes(path string) int64 {
	var total int64
	_ = filepath.WalkDir(path, func(_ string, entry fs.DirEntry, err error) error {
		if err == nil && entry.Type().IsRegular() {
			if info, infoErr := entry.Info(); infoErr == nil {
				total += info.Size()
			}
		}
		return nil
	})
	return total
}

// ownedReaderPair reports whether entry is an owned versioned reader pair: a
// directory named by a lower-case SHA-256 digest holding only the
// reader file named as the current reader and its receipt, both owner-only
// regular files whose contents match the digest.
func ownedReaderPair(namespace, name string, entry os.DirEntry) (ReaderPair, bool) {
	if !entry.IsDir() {
		return ReaderPair{}, false
	}
	return ownedPairAt(filepath.Join(namespace, entry.Name()), name)
}

// ownedPairAt reports whether directory is a real directory that holds the
// owned reader pair for name, by the same rules that ownedReaderPair applies,
// reading it anew before a prune removes anything.
func ownedPairAt(directory, name string) (ReaderPair, bool) {
	digest := filepath.Base(directory)
	decoded, err := hex.DecodeString(digest)
	if err != nil || len(decoded) != sha256.Size || hex.EncodeToString(decoded) != digest {
		return ReaderPair{}, false
	}
	info, err := os.Lstat(directory)
	if err != nil || !info.IsDir() {
		return ReaderPair{}, false
	}
	entries, err := os.ReadDir(directory)
	if err != nil || len(entries) != 2 {
		return ReaderPair{}, false
	}
	var readerSize, receiptSize int64
	foundReader, foundReceipt := false, false
	for _, file := range entries {
		info, err := os.Lstat(filepath.Join(directory, file.Name()))
		if err != nil {
			return ReaderPair{}, false
		}
		switch file.Name() {
		case name:
			if err := validatePrivateFile(info, 0o700); err != nil {
				return ReaderPair{}, false
			}
			readerSize, foundReader = info.Size(), true
		case name + ".sha256":
			if err := validatePrivateFile(info, 0o600); err != nil {
				return ReaderPair{}, false
			}
			receiptSize, foundReceipt = info.Size(), true
		default:
			return ReaderPair{}, false
		}
	}
	if !foundReader || !foundReceipt {
		return ReaderPair{}, false
	}
	receipt, err := os.ReadFile(filepath.Join(directory, name+".sha256"))
	if err != nil || string(receipt) != digest+"\n" {
		return ReaderPair{}, false
	}
	observed, err := (executables{}).observe(filepath.Join(directory, name), false)
	if err != nil || hex.EncodeToString(observed.digest[:]) != digest {
		return ReaderPair{}, false
	}
	return ReaderPair{Path: filepath.Join(directory, name), Bytes: readerSize + receiptSize}, true
}

// PruneEntrypoints removes the owned versioned reader pairs in the credential
// namespace that current names, then the folder when it is empty. Every other
// entry is left in place and returned as kept. A pair that cannot be removed is
// kept and its failure returned beside the rest of the result.
func PruneEntrypoints(current string) (EntrypointPrune, error) {
	scanned, err := ScanEntrypoints(current)
	if err != nil {
		return scanned, err
	}
	result := EntrypointPrune{Namespace: scanned.Namespace, Kept: scanned.Kept}
	var failures []error
	for _, pair := range scanned.Removed {
		if err := removeRetiredReader(pair.Path); err != nil {
			result.Kept = append(result.Kept, KeptEntrypoint{Path: filepath.Dir(pair.Path), Size: entryBytes(filepath.Dir(pair.Path))})
			failures = append(failures, fmt.Errorf("remove retired credential reader %s: %w", pair.Path, err))
			continue
		}
		result.Removed = append(result.Removed, pair)
	}
	if len(failures) > 0 {
		return result, errors.Join(failures...)
	}
	entries, err := os.ReadDir(result.Namespace)
	if errors.Is(err, os.ErrNotExist) {
		return result, nil
	}
	if err != nil {
		return result, fmt.Errorf("inspect credential folder: %w", err)
	}
	if len(entries) == 0 {
		if err := os.Remove(result.Namespace); err != nil && !errors.Is(err, os.ErrNotExist) {
			return result, fmt.Errorf("remove credential folder: %w", err)
		}
	}
	return result, nil
}

func removeRetiredReader(path string) error {
	if _, owned := ownedPairAt(filepath.Dir(path), filepath.Base(path)); !owned {
		return errors.New("credential reader is no longer the owned pair that was scanned")
	}
	binary, err := platform.CaptureFileSnapshot(path)
	if err != nil {
		return err
	}
	receipt, err := platform.CaptureFileSnapshot(path + ".sha256")
	if err != nil {
		return err
	}
	if err := removeEntrypointPair(path, binary, receipt); err != nil {
		// A committed removal took the files before its folder flush failed;
		// the folder it leaves empty still goes.
		_ = os.Remove(filepath.Dir(path))
		return err
	}
	if err := os.Remove(filepath.Dir(path)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
