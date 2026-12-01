//go:build darwin

package platform

import "golang.org/x/sys/unix"

// cloneFile clones the regular file at source to a new file at target, which
// shares its blocks and keeps its mode and times, never following a link and
// never copying its owner. A file system without clones refuses it.
func cloneFile(source, target string) error {
	return unix.Clonefile(source, target, unix.CLONE_NOFOLLOW|unix.CLONE_NOOWNERCOPY)
}
