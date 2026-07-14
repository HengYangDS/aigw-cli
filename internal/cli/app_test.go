package cli

import (
	"testing"

	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/platform"
)

func TestDefaultShimDirectoryIsAIGWOwnedNotExecutableOrSharedUserBin(t *testing.T) {
	env := map[string]string{"HOME": "/Users/alex", "APPDATA": `C:\Users\alex\AppData\Roaming`, "LOCALAPPDATA": `C:\Users\alex\AppData\Local`}
	got, err := defaultShimDirFor("darwin", env, "/usr/local/bin/aigw")
	if err != nil {
		t.Fatal(err)
	}
	want, err := platform.ShimDirFor("darwin", env)
	if err != nil {
		t.Fatal(err)
	}
	if got != want || got == "/usr/local/bin" || got == "/Users/alex/.local/bin" {
		t.Fatalf("shim dir = %q, want %q and not executable or shared user bin", got, want)
	}
}

func TestDefaultWindowsShimDirectorySharesThePortableInstallDirectory(t *testing.T) {
	env := map[string]string{"APPDATA": `C:\Users\alex\AppData\Roaming`, "LOCALAPPDATA": `C:\Users\alex\AppData\Local`}
	got, err := defaultShimDirFor("windows", env, `C:\Users\alex\AppData\Local\Programs\aigw\bin\aigw.exe`)
	if err != nil {
		t.Fatal(err)
	}
	want := `C:\Users\alex\AppData\Local\Programs\aigw\bin`
	if got != want {
		t.Fatalf("Windows default shim dir = %q, want %q", got, want)
	}
}
