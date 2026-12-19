package artifact

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
)

// Target identifies the operating system and architecture of a portable archive.
type Target struct {
	OS   string
	Arch string
}

// targets is the release's platform matrix, in the order of its archives.
var targets = []Target{
	{OS: "darwin", Arch: "arm64"},
	{OS: "linux", Arch: "amd64"},
	{OS: "linux", Arch: "arm64"},
}

// Targets returns the platforms that every release archives, in the matrix's order.
func Targets() []Target {
	return slices.Clone(targets)
}

// ArchiveName returns the release asset name for this target and version.
func (target Target) ArchiveName(version string) string {
	return fmt.Sprintf("aigw_%s_%s_%s.tar.gz", version, target.OS, target.Arch)
}

// Version validates the target and returns the strict semantic version in an asset name.
func (target Target) Version(name string) (string, error) {
	const prefix = "aigw_"
	suffix := strings.TrimPrefix(target.ArchiveName(""), prefix)
	if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
		return "", fmt.Errorf("verified local candidate archive must target %s/%s", target.OS, target.Arch)
	}
	version := strings.TrimSuffix(strings.TrimPrefix(name, prefix), suffix)
	if _, err := semver.StrictNewVersion(version); err != nil {
		return "", fmt.Errorf("invalid release version %q: %w", version, err)
	}
	return version, nil
}

func (target Target) programPath(version string) string {
	return fmt.Sprintf("aigw_%s_%s_%s/aigw", version, target.OS, target.Arch)
}

// openArchiveFile opens the archive that ReadProgram hashes and extracts from one descriptor.
var openArchiveFile = os.Open

// ReadProgram verifies an archive and reads its unique platform-specific executable.
// One open descriptor is hashed and then rewound and extracted, so the bytes
// that passed the checksum are the bytes that are read.
func (target Target) ReadProgram(archivePath, checksumsPath, version string) ([]byte, error) {
	expected, err := expectedChecksum(checksumsPath, filepath.Base(archivePath))
	if err != nil {
		return nil, err
	}
	archive, err := openArchiveFile(archivePath)
	if err != nil {
		return nil, fmt.Errorf("open update archive: %w", err)
	}
	defer func() { _ = archive.Close() }()
	if _, err := verifyArchiveDigest(archive, expected, filepath.Base(archivePath)); err != nil {
		return nil, err
	}
	if _, err := archive.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("rewind update archive: %w", err)
	}
	return extractBinaryFromReader(archive, target.programPath(version))
}
