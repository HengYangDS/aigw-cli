//go:build !unix

package discovery

import "os"

// executeAccess reports whether any execute bit is set.
func executeAccess(_ string, info os.FileInfo) bool {
	return info.Mode().Perm()&0o111 != 0
}
