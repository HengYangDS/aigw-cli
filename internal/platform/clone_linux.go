//go:build linux

package platform

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// cloneFile clones the regular file at source to a new file at target, which
// shares its blocks, through the file system's reflink. A file system without
// reflinks refuses it, and a refused clone leaves no file at target, so that
// the caller can copy the file instead.
func cloneFile(source, target string) (err error) {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, input.Close()) }()
	info, err := input.Stat()
	if err != nil {
		return err
	}
	output, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	cloned := unix.IoctlFileClone(int(output.Fd()), int(input.Fd()))
	if cloned == nil {
		cloned = output.Chmod(info.Mode().Perm())
	}
	if err := errors.Join(cloned, output.Close()); err != nil {
		return errors.Join(err, os.Remove(target))
	}
	if err := os.Chtimes(target, info.ModTime(), info.ModTime()); err != nil {
		return errors.Join(err, os.Remove(target))
	}
	return nil
}
