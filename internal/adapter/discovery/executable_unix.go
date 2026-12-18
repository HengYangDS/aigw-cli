//go:build unix

package discovery

import (
	"os"

	"golang.org/x/sys/unix"
)

// executeAccess reports whether the calling process's credentials may execute path.
func executeAccess(path string, _ os.FileInfo) bool {
	return unix.Access(path, unix.X_OK) == nil
}
