//go:build darwin

package platform

import (
	"errors"
	"io/fs"
	"syscall"

	"golang.org/x/sys/unix"
)

// fcntl issues a file-control command; a test replaces it to see the command
// and to answer with a failure.
var fcntl = unix.FcntlInt

// orderedSync flushes file so that its bytes reach the disk before any later
// write to the same device, such as the rename that replaces a target with it.
// Go's Sync on darwin is F_FULLFSYNC, which waits until the drive has written
// its whole cache: about 240 of them complete per second on a host, whatever
// the parallelism (measured 2026-11-29). A replacement needs only the order,
// which F_BARRIERFSYNC gives on APFS and HFS with Apple storage: after a power
// loss the target holds its old or its complete new content.
//
// The barrier runs fsync first. A descriptor or file system that refuses the
// command before any I/O gets Sync instead, as Go's own Sync falls back to
// fsync; any other failure, such as an I/O error of that fsync, is reported as
// the flush's failure and never retried, because a retried flush may find the
// failed pages clean.
func orderedSync(file temporaryFile) error {
	conn, ok := file.(syscall.Conn)
	if !ok {
		return file.Sync()
	}
	var barrier error
	raw, err := conn.SyscallConn()
	if err == nil {
		err = raw.Control(func(descriptor uintptr) {
			barrier = unix.EINTR
			for errors.Is(barrier, unix.EINTR) {
				_, barrier = fcntl(descriptor, unix.F_BARRIERFSYNC, 0)
			}
		})
	}
	switch {
	case err != nil || refusedBeforeIO(barrier):
		return file.Sync()
	case barrier != nil:
		return &fs.PathError{Op: "sync", Path: file.Name(), Err: barrier}
	}
	return nil
}

// refusedBeforeIO reports a failure by which the barrier command was refused
// for the descriptor or its file system, not a failure of the flush itself.
func refusedBeforeIO(err error) bool {
	for _, refusal := range []error{unix.ENOTSUP, unix.ENOTTY, unix.EINVAL, unix.ENODEV, unix.EBADF} {
		if errors.Is(err, refusal) {
			return true
		}
	}
	return false
}
