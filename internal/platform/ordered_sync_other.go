//go:build !darwin

package platform

// orderedSync flushes file before the rename that replaces a target with it.
// Only darwin has a separate barrier command; every other platform keeps Sync.
func orderedSync(file temporaryFile) error { return file.Sync() }
