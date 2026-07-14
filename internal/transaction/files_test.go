package transaction_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/transaction"
)

func TestWriteFileAtomicPreservesMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, []byte("old"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := transaction.WriteFileAtomic(path, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	info, _ := os.Stat(path)
	if string(data) != "new" {
		t.Fatalf("content=%q", data)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o640 {
		t.Fatalf("mode=%o", info.Mode().Perm())
	}
}
