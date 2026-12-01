package platform

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

// CloneTree copies the folder tree at source to destination, which must not
// exist yet: its folders, its regular files with their permissions and
// modification times, and its symbolic links with their own targets, which it
// never follows. A regular file shares its blocks with its source where the
// file system can clone it, and is copied byte for byte otherwise. Any other
// kind of file refuses the copy, and a refused copy leaves what it created
// for the caller to remove.
func CloneTree(source, destination string) error {
	if err := os.Mkdir(destination, 0o700); err != nil {
		return err
	}
	type folder struct {
		path string
		mode fs.FileMode
	}
	var folders []folder
	err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(destination, relative)
		info, err := entry.Info()
		if err != nil {
			return err
		}
		switch mode := info.Mode(); {
		case mode.IsDir():
			if relative != "." {
				if err := os.Mkdir(target, 0o700); err != nil {
					return err
				}
			}
			folders = append(folders, folder{path: target, mode: mode.Perm()})
			return nil
		case mode&fs.ModeSymlink != 0:
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		case mode.IsRegular():
			if cloneFile(path, target) == nil {
				return nil
			}
			return copyFile(path, target, info)
		default:
			return fmt.Errorf("cannot copy %s: it is not a folder, a regular file or a link", relative)
		}
	})
	if err != nil {
		return err
	}
	// A folder takes its own mode last, so that a read-only folder still
	// received its entries.
	for _, created := range slices.Backward(folders) {
		if err := os.Chmod(created.path, created.mode); err != nil {
			return err
		}
	}
	return nil
}

// copyFile writes a new file at target with the bytes, permissions and
// modification time of the regular file at source.
func copyFile(source, target string, info fs.FileInfo) (err error) {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, input.Close()) }()
	output, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(output, input); err != nil {
		return errors.Join(err, output.Close())
	}
	if err := output.Chmod(info.Mode().Perm()); err != nil {
		return errors.Join(err, output.Close())
	}
	if err := output.Close(); err != nil {
		return err
	}
	return os.Chtimes(target, info.ModTime(), info.ModTime())
}
