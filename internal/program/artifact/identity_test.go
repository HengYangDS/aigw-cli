package artifact

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestArchiveVersionRejectsWrongTarget(t *testing.T) {
	if _, err := (Target{OS: "darwin", Arch: "arm64"}).Version("aigw_1.2.3_linux_amd64.tar.gz"); err == nil {
		t.Fatal("archiveVersion accepted a mismatched target")
	}
	if _, err := (Target{OS: "darwin", Arch: "arm64"}).Version("aigw_bogus_darwin_arm64.tar.gz"); err == nil {
		t.Fatal("archiveVersion accepted an invalid embedded version")
	}
	version, err := (Target{OS: "linux", Arch: "amd64"}).Version("aigw_1.2.3_linux_amd64.tar.gz")
	if err != nil || version != "1.2.3" {
		t.Fatalf("version = %q, err = %v", version, err)
	}
}

func TestExpectedBinaryPathFormatsComponents(t *testing.T) {
	got := (Target{OS: "linux", Arch: "amd64"}).programPath("1.2.3")
	want := "aigw_1.2.3_linux_amd64/aigw"
	if got != want {
		t.Fatalf("expectedBinaryPath = %q, want %q", got, want)
	}
}

// Every release archive is a gzip-compressed tar named by its target.
func TestEveryTargetArchivesAsTarGz(t *testing.T) {
	for _, target := range Targets() {
		name := target.ArchiveName("1.2.3")
		if name != "aigw_1.2.3_"+target.OS+"_"+target.Arch+".tar.gz" || !strings.HasSuffix(target.programPath("1.2.3"), "/aigw") {
			t.Errorf("%s/%s archives as %q with program %q", target.OS, target.Arch, name, target.programPath("1.2.3"))
		}
	}
}

func sha256LineForTest(name string, data []byte) string {
	return fmt.Sprintf("%x  %s\n", sha256.Sum256(data), name)
}

func TestReadProgramExtractsFromTheDescriptorItVerified(t *testing.T) {
	directory := t.TempDir()
	archiveName := "aigw_1.2.3_darwin_arm64.tar.gz"
	good := tarGzWithEntriesForTest(t, []tarEntryForTest{{name: "aigw_1.2.3_darwin_arm64/aigw", data: []byte("verified")}})
	other := tarGzWithEntriesForTest(t, []tarEntryForTest{{name: "aigw_1.2.3_darwin_arm64/aigw", data: []byte("replaced")}})
	archivePath := filepath.Join(directory, archiveName)
	if err := os.WriteFile(archivePath, good, 0o600); err != nil {
		t.Fatal(err)
	}
	checksums := filepath.Join(directory, "checksums.txt")
	if err := os.WriteFile(checksums, []byte(sha256LineForTest(archiveName, good)), 0o600); err != nil {
		t.Fatal(err)
	}
	original := openArchiveFile
	opened := 0
	openArchiveFile = func(path string) (*os.File, error) {
		file, err := os.Open(path)
		opened++
		if err == nil {
			// Another writer replaces the path after ReadProgram opened it.
			replacement := archivePath + ".new"
			if replaceErr := os.WriteFile(replacement, other, 0o600); replaceErr != nil {
				t.Fatal(replaceErr)
			}
			if replaceErr := os.Rename(replacement, archivePath); replaceErr != nil {
				t.Fatal(replaceErr)
			}
		}
		return file, err
	}
	t.Cleanup(func() { openArchiveFile = original })
	program, err := (Target{OS: "darwin", Arch: "arm64"}).ReadProgram(archivePath, checksums, "1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	if opened != 1 || string(program) != "verified" {
		t.Fatalf("opened=%d program=%q", opened, program)
	}
}
