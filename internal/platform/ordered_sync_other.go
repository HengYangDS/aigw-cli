//go:build !darwin

package platform

// orderedSync flushes file before the rename that replaces a target with it.
// Sync is fsync here, which already returns without waiting for the drive's
// cache.
func orderedSync(file temporaryFile) error { return file.Sync() }
