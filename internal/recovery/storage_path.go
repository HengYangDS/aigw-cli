package recovery

import (
	"os"
	"path/filepath"
	"strings"

	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/transaction"
)

func recoveryOwnedPath(root, path string) bool {
	relative, err := filepath.Rel(filepath.Clean(root), filepath.Clean(path))
	return err == nil && relative != "." && relative != ".." &&
		!strings.HasPrefix(relative, ".."+string(os.PathSeparator)) && !filepath.IsAbs(relative)
}

func captureStorePath(s Store, path string) (transaction.FileSnapshot, error) {
	if recoveryOwnedPath(s.root, path) {
		return s.captureRecovery(path)
	}
	return s.capture(path)
}
