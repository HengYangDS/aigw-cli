//go:build !darwin && !linux

package platform

import "errors"

// cloneFile refuses every file: this platform has no file clone, so each
// regular file is copied.
func cloneFile(string, string) error { return errors.ErrUnsupported }
