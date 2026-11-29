//go:build darwin

package platform

import (
	"errors"
	"syscall"

	"golang.org/x/sys/unix"
)

// orderedSync flushes file so that its bytes reach the disk before any later
// write to the same device, such as the rename that replaces a target with it.
// Go's Sync on darwin is F_FULLFSYNC, which waits until the drive has written
// its whole cache: about 240 of them complete per second on a host, whatever
// the parallelism (measured 2026-11-29). A replacement needs only the order,
// which F_BARRIERFSYNC gives: after a power loss the target holds its old or
// its complete new content. When the barrier fails, on a file system that does
// not support it or on a file that is not a regular one, Sync runs as before
// and reports its own error.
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
				_, barrier = unix.FcntlInt(descriptor, unix.F_BARRIERFSYNC, 0)
			}
		})
	}
	if err != nil || barrier != nil {
		return file.Sync()
	}
	return nil
}
