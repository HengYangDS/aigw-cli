package construction

import (
	"aigw-cli/internal/program/artifact"
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestNativeRetainedPackagePreservesCallerArchiveWithoutTransport(t *testing.T) {
	root, source, contents := nativePackageFixture(t)
	archive := filepath.Join(t.TempDir(), "retained native input.tar")
	if err := os.WriteFile(archive, contents, 0o400); err != nil {
		t.Fatal(err)
	}
	args := []string{"--input-archive", archive, "--input-sha256", fmt.Sprintf("%x", sha256.Sum256(contents)), "--candidate-source", source, "--candidate", "--baseline-tag", "v1.2.3"}
	input, err := ParseNativeAcceptance(args)
	if err != nil {
		t.Fatalf("retained native input was refused: %v", err)
	}
	journeys := 0
	err = acceptNativeInput(t.Context(), input, buildRequest{Root: root, Version: "1.3.0", Epoch: "1784246400"}, func(call toolCall) error {
		if call.Name == "git" {
			return executeTool(t.Context())(call)
		}
		if call.Name != "go" {
			t.Fatalf("retained native input caused another download: %#v", call)
		}
		journeys++
		return nil
	})
	if err != nil || journeys != 2 {
		t.Fatalf("retained native input journeys=%d, error=%v", journeys, err)
	}
	readback, err := os.ReadFile(archive)
	if err != nil || !bytes.Equal(readback, contents) {
		t.Fatalf("native acceptance changed its caller-owned archive: %v", err)
	}
	input.InputArchive = t.TempDir()
	err = acceptNativeInput(t.Context(), input, buildRequest{Root: root, Version: "1.2.4", Epoch: "1784246400"}, func(call toolCall) error {
		if call.Name != "git" {
			t.Fatalf("nonregular caller input reached execution: %#v", call)
		}
		return executeTool(t.Context())(call)
	})
	if err == nil || !strings.Contains(err.Error(), "regular file") {
		t.Fatalf("native retained input accepted a directory: %v", err)
	}
}

func nativePackageFixture(t *testing.T) (string, string, []byte) {
	t.Helper()
	t.Setenv("AIGW_ACCEPTANCE_BASELINE", "")
	root, key := releaseRoot(t), signingKey(t)
	baseline := signedNativeInputFixture(t, root, "1.2.3", key)
	candidate := signedNativeInputFixture(t, root, "1.2.4", key)
	if output, err := exec.CommandContext(t.Context(), "git", "-C", root, "tag", "-d", "v1.2.4").CombinedOutput(); err != nil {
		t.Fatalf("untagged candidate fixture failed: %v, %s", err, output)
	}
	output, err := exec.CommandContext(t.Context(), "git", "-C", root, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	var contents bytes.Buffer
	writer := tar.NewWriter(&contents)
	for _, input := range []struct{ directory, path, version string }{{"candidate", candidate, "1.2.4"}, {"baseline", baseline, "1.2.3"}} {
		for _, name := range artifact.Names(input.version) {
			data, err := os.ReadFile(filepath.Join(input.path, name))
			if err != nil {
				t.Fatal(err)
			}
			if err := writer.WriteHeader(&tar.Header{Name: input.directory + "/" + name, Mode: 0o600, Size: int64(len(data))}); err != nil {
				t.Fatal(err)
			}
			if _, err := writer.Write(data); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := writer.WriteHeader(&tar.Header{Name: "suppliers/ignored.tar", Size: 1, Mode: 0o600}); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(writer, "x"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return root, strings.TrimSpace(string(output)), contents.Bytes()
}

// The predecessor in a native input package brings the matrix that its own manifest names, which may hold a
// platform that the candidate's lacks; the matrix check after extraction judges its completeness.
func TestNativePackageTakesThePredecessorsOwnMatrix(t *testing.T) {
	pack := func(names ...string) *bytes.Buffer {
		t.Helper()
		var contents bytes.Buffer
		writer := tar.NewWriter(&contents)
		for _, name := range names {
			if err := writer.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: 1}); err != nil {
				t.Fatal(err)
			}
			if _, err := io.WriteString(writer, "x"); err != nil {
				t.Fatal(err)
			}
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		return &contents
	}
	var names []string
	for _, name := range artifact.Names("1.2.4") {
		names = append(names, "candidate/"+name)
	}
	for _, name := range append(artifact.Names("1.2.3"), "aigw_1.2.3_windows_amd64.zip") {
		names = append(names, "baseline/"+name)
	}
	workspace := t.TempDir()
	if err := extractNativePackage(t.Context(), pack(append(names, "baseline/aigw_1.2.2_linux_arm64.tar.gz")...), workspace, "1.2.4", "1.2.3"); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Join(workspace, "baseline"))
	if err != nil || len(entries) != len(artifact.Names("1.2.3"))+1 {
		t.Fatalf("predecessor files taken = %v, %v", entries, err)
	}
	if _, err := os.Stat(filepath.Join(workspace, "baseline", "aigw_1.2.3_windows_amd64.zip")); err != nil {
		t.Fatalf("the predecessor's earlier platform was not taken: %v", err)
	}
	unsigned := slices.DeleteFunc(slices.Clone(names), func(name string) bool { return name == "baseline/checksums.txt.sig" })
	err = extractNativePackage(t.Context(), pack(unsigned...), t.TempDir(), "1.2.4", "1.2.3")
	if err == nil || !strings.Contains(err.Error(), "missing baseline/checksums.txt.sig") {
		t.Fatalf("a predecessor without its manifest signature = %v", err)
	}
}
