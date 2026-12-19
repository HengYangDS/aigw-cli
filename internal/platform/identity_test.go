package platform

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// onVolume makes each path in names read the identity of its real file, so a
// test stands for a volume that keeps case, where two names that differ only
// in case are two files, or one that ignores case, where they are one.
func onVolume(t *testing.T, names map[string]string) {
	t.Helper()
	original := statTarget
	t.Cleanup(func() { statTarget = original })
	statTarget = func(path string) (os.FileInfo, error) {
		if file, named := names[filepath.Clean(path)]; named {
			return os.Stat(file)
		}
		return original(path)
	}
}

// realFile writes an empty file and returns its path.
func realFile(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// linkTo makes a symbolic link to target at link; a failure fails the test.
func linkTo(t *testing.T, target, link string) string {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	return link
}

// On a volume that keeps case, .codex and .Codex are two files: neither names
// the other, and a change from one to the other drops it. On a volume that
// ignores case they are one file, and the change drops nothing.
func TestTwoPathsAreOneFileOnlyWhenTheSystemSaysSo(t *testing.T) {
	home := t.TempDir()
	lower, upper := filepath.Join(home, ".codex", "config.toml"), filepath.Join(home, ".Codex", "config.toml")
	first, second := realFile(t, filepath.Join(home, "real", "a.toml")), realFile(t, filepath.Join(home, "real", "b.toml"))

	onVolume(t, map[string]string{lower: first, upper: second})
	if SameFile(lower, upper) {
		t.Fatal("two files were taken for one")
	}
	if dropped := DroppedFiles([]string{lower}, []string{upper}); !slices.Equal(dropped, []string{lower}) {
		t.Fatalf("a change to the other file drops %q", dropped)
	}

	onVolume(t, map[string]string{lower: first, upper: first})
	if !SameFile(lower, upper) {
		t.Fatal("one file was taken for two")
	}
	if dropped := DroppedFiles([]string{lower}, []string{upper}); len(dropped) != 0 {
		t.Fatalf("a change of the file's spelling drops %q", dropped)
	}
}

// A file is one file through a link to it, through a link to its folder and
// by its resolved path, in either order; another file is not.
func TestAFileThroughALinkIsTheFileItself(t *testing.T) {
	root := t.TempDir()
	file := realFile(t, filepath.Join(root, "home", "config.toml"))
	other := realFile(t, filepath.Join(root, "other", "config.toml"))
	resolved, err := filepath.EvalSymlinks(file)
	if err != nil {
		t.Fatal(err)
	}
	spellings := map[string]string{
		"a link to the file":   linkTo(t, file, filepath.Join(root, "linked.toml")),
		"a link to its folder": filepath.Join(linkTo(t, filepath.Dir(file), filepath.Join(root, "linked")), "config.toml"),
	}
	for name, spelling := range spellings {
		if !SameFile(spelling, resolved) || !SameFile(resolved, spelling) {
			t.Errorf("%s and the resolved path were taken for two files", name)
		}
		for _, change := range [][2][]string{{{spelling}, {resolved}}, {{resolved}, {spelling}}} {
			if dropped := DroppedFiles(change[0], change[1]); len(dropped) != 0 {
				t.Errorf("%s: a change from %q to %q drops %q", name, change[0], change[1], dropped)
			}
		}
		if dropped := DroppedFiles([]string{spelling, other}, []string{resolved}); !slices.Equal(dropped, []string{other}) {
			t.Errorf("%s: a change that keeps the file and leaves another drops %q", name, dropped)
		}
	}
}

// The canonical form is absolute, resolves a link to the file, and is the same
// before a file under a linked folder exists and after.
func TestCanonicalPathResolvesLinksAndIsStableBeforeCreation(t *testing.T) {
	root := t.TempDir()
	file := realFile(t, filepath.Join(root, "real", "target.toml"))
	resolved, err := CanonicalPath(file)
	if err != nil || !filepath.IsAbs(resolved) {
		t.Fatalf("the canonical form of a file = %q, %v; want an absolute path", resolved, err)
	}
	if got, err := CanonicalPath(linkTo(t, file, filepath.Join(root, "link.toml"))); err != nil || got != resolved {
		t.Errorf("the canonical form of a link to the file = %q, %v; want %q", got, err, resolved)
	}
	target := filepath.Join(linkTo(t, filepath.Dir(file), filepath.Join(root, "alias")), "new", "config.toml")
	before, err := CanonicalPath(target)
	if err != nil {
		t.Fatal(err)
	}
	realFile(t, target)
	if after, err := CanonicalPath(target); err != nil || after != before {
		t.Errorf("the canonical form changed when the file was created: before %q, after %q, %v", before, after, err)
	}
}

// A file in the way refuses the canonical form, classified at the path as
// given, and a link that leads to itself is refused as a failure to resolve
// links. Neither path names a file that another path could be.
func TestCanonicalPathRefusesAPathItCannotResolve(t *testing.T) {
	root := t.TempDir()
	through := filepath.Join(realFile(t, filepath.Join(root, "file")), "config.toml")
	_, err := CanonicalPath(through)
	if failure, classified := errors.AsType[*PathConditionError](err); !classified || !failure.Blocked() || failure.Path != through {
		t.Errorf("a path through a file = %v; want it blocked at %s", err, through)
	}
	if SameFile(through, filepath.Join(root, "other", "config.toml")) {
		t.Error("a path through a file was taken for another path's file")
	}
	loop := linkTo(t, filepath.Join(root, "loop"), filepath.Join(root, "loop"))
	if _, err := CanonicalPath(loop); err == nil || !strings.Contains(err.Error(), "resolve symbolic links") {
		t.Errorf("a link to itself = %v; want a failure to resolve symbolic links", err)
	}
}

// A path that names no existing file is the same file as another when their
// deepest existing folders are one folder by the operating system and the
// names below those folders are equal. So a missing file through a link to
// its folder, or through its folder named in another case on a volume that
// ignores case, is the file in the folder itself, as it will be once it
// exists, and a missing file of another name is another file.
func TestAMissingFileIsOneFileByItsExistingFolder(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, "home")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(folder, "config.toml")
	unclean := strings.Join([]string{folder, ".", "nested", "..", "config.toml"}, string(filepath.Separator))
	if !SameFile(missing, unclean) {
		t.Error("two spellings that clean to one path were taken for two files")
	}
	through := filepath.Join(linkTo(t, folder, filepath.Join(root, "linked")), "config.toml")
	if !SameFile(through, missing) || !SameFile(missing, through) {
		t.Error("a missing file through a folder link was taken for another file than the one in the folder itself")
	}
	if dropped := DroppedFiles([]string{through}, []string{missing}); len(dropped) != 0 {
		t.Errorf("a change between two spellings of a missing file drops %q", dropped)
	}
	other := filepath.Join(folder, "other.toml")
	if dropped := DroppedFiles([]string{through}, []string{other}); !slices.Equal(dropped, []string{through}) {
		t.Errorf("a change to a missing file of another name drops %q", dropped)
	}

	// The folder named in another case, on a volume that ignores case and on
	// one that keeps it.
	lower, upper := filepath.Join(root, ".codex"), filepath.Join(root, ".Codex")
	first, second := filepath.Join(root, "first"), filepath.Join(root, "second")
	for _, made := range []string{first, second} {
		if err := os.Mkdir(made, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	inLower, inUpper := filepath.Join(lower, "config.toml"), filepath.Join(upper, "config.toml")
	onVolume(t, map[string]string{lower: first, upper: first})
	if !SameFile(inLower, inUpper) || len(DroppedFiles([]string{inLower}, []string{inUpper})) != 0 {
		t.Error("on a volume that ignores case, a missing file in its folder named in another case was taken for another file")
	}
	onVolume(t, map[string]string{lower: first, upper: second})
	if SameFile(inLower, inUpper) {
		t.Error("on a volume that keeps case, missing files in two folders were taken for one file")
	}
}

// A ".." after a symbolic link follows the link, so a path that cleans to one
// file can name another, and a path that cleans to another can name the file.
func TestSameFileResolvesTraversalThroughALink(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "dir")
	elsewhere := filepath.Join(root, "elsewhere")
	local := realFile(t, filepath.Join(dir, "aigw"))
	foreign := realFile(t, filepath.Join(elsewhere, "aigw"))
	if err := os.MkdirAll(filepath.Join(dir, "nested"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(elsewhere, "nested"), 0o700); err != nil {
		t.Fatal(err)
	}
	out := linkTo(t, filepath.Join(elsewhere, "nested"), filepath.Join(dir, "sub"))
	back := linkTo(t, filepath.Join(dir, "nested"), filepath.Join(elsewhere, "back"))
	throughOut := out + "/../aigw"
	throughBack := back + "/../aigw"
	if SameFile(throughOut, local) || !SameFile(throughOut, foreign) {
		t.Error("a traversal out through a link was taken for the file it cleans to")
	}
	if SameFile(throughBack, foreign) || !SameFile(throughBack, local) {
		t.Error("a traversal back through a link was taken for the file it cleans to")
	}
}

// A path whose links do not resolve up to its root, as on a share that does
// not answer, ends at the root with a classified failure at the path as
// given, and never climbs past the root.
func TestCanonicalPathEndsAtTheRoot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "config.toml")
	original := resolveLinks
	t.Cleanup(func() { resolveLinks = original })
	resolveLinks = func(path string) (string, error) {
		return "", &fs.PathError{Op: "lstat", Path: path, Err: fs.ErrNotExist}
	}
	ended := make(chan error, 1)
	go func() {
		_, err := CanonicalPath(path)
		ended <- err
	}()
	select {
	case err := <-ended:
		if failure, classified := errors.AsType[*PathConditionError](err); !classified || !failure.Absent() || failure.Path != path {
			t.Errorf("a path whose root does not resolve = %v; want it classified as missing at %s", err, path)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("CanonicalPath did not end within 5 s for a path whose root does not resolve")
	}
}

// WriteTarget follows a symbolic link at the path and leaves any other path as
// it was given. A link that leads nowhere is refused at the path as given.
func TestWriteTargetFollowsOnlyALinkAtThePath(t *testing.T) {
	home := t.TempDir()
	target := realFile(t, filepath.Join(home, "dotfiles", "settings.json"))
	link := linkTo(t, target, filepath.Join(home, "settings.json"))
	canonical, err := CanonicalPath(target)
	if err != nil {
		t.Fatal(err)
	}
	if resolved, err := WriteTarget(link); err != nil || resolved != canonical {
		t.Fatalf("WriteTarget(%q) = %q, %v, want %q", link, resolved, err, canonical)
	}

	plain := filepath.Join(home, "plain.json")
	if resolved, err := WriteTarget(plain); err != nil || resolved != plain {
		t.Fatalf("WriteTarget(%q) = %q, %v", plain, resolved, err)
	}

	dangling := linkTo(t, filepath.Join(home, "nowhere.json"), filepath.Join(home, "dangling.json"))
	resolved, err := WriteTarget(dangling)
	var refusal *PathConditionError
	if resolved != "" || !errors.As(err, &refusal) || refusal.Path != dangling || refusal.Reason() != "broken symbolic link" {
		t.Fatalf("WriteTarget(%q) = %q, %v, want a broken-link refusal at the path as given", dangling, resolved, err)
	}
}

// "link/.." is resolved by the operating system through the link, not dropped
// lexically, so a path that steps out of a linked folder names a file in the
// folder that the link leads to, before and after that file exists.
func TestCanonicalPathResolvesParentThroughTheLink(t *testing.T) {
	root := t.TempDir()
	realDir := filepath.Join(root, "realDir")
	inner := filepath.Join(realDir, "inner")
	if err := os.MkdirAll(inner, 0o700); err != nil {
		t.Fatal(err)
	}
	link := linkTo(t, inner, filepath.Join(root, "link"))
	// Joined by hand: filepath.Join cleans "link/.." away lexically.
	up := string(filepath.Separator) + ".." + string(filepath.Separator)
	through := link + up + "target.toml"
	want := realFile(t, filepath.Join(realDir, "target.toml"))
	canonical, err := CanonicalPath(want)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := CanonicalPath(through); err != nil || got != canonical {
		t.Errorf("CanonicalPath(%q) = %q, %v; want %q", through, got, err, canonical)
	}
	canonicalDir, err := CanonicalPath(realDir)
	if err != nil {
		t.Fatal(err)
	}
	missing := link + up + "missing.toml"
	if got, err := CanonicalPath(missing); err != nil || got != filepath.Join(canonicalDir, "missing.toml") {
		t.Errorf("CanonicalPath(%q) = %q, %v; want %q", missing, got, err, filepath.Join(canonicalDir, "missing.toml"))
	}
}

// WriteTarget reports a path that cannot be inspected as its classified
// failure at the path as given, never as a path that can be written.
func TestWriteTargetReportsAPathItCannotInspect(t *testing.T) {
	root := t.TempDir()
	blocked := filepath.Join(realFile(t, filepath.Join(root, "file")), "config.toml")
	if resolved, err := WriteTarget(blocked); resolved != "" || !errors.Is(err, ErrFileAsFolder) {
		t.Errorf("WriteTarget(%q) = %q, %v; want a file-in-the-way refusal", blocked, resolved, err)
	}
	if os.Geteuid() == 0 {
		t.Skip("root reads a folder without permission")
	}
	locked := filepath.Join(root, "locked")
	if err := os.Mkdir(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
	path := filepath.Join(locked, "config.toml")
	resolved, err := WriteTarget(path)
	var refusal *PathConditionError
	if resolved != "" || !errors.As(err, &refusal) || refusal.Condition != PathPermission || refusal.Path != path {
		t.Errorf("WriteTarget(%q) = %q, %v; want a permission refusal at the path as given", path, resolved, err)
	}
}

// A dangling link reached through a link parent is refused at the path as
// given: the operating system resolves "link/.." through the link, so the
// classification looks where that leads, not at a lexically cleaned path.
func TestCanonicalPathRefusesADanglingLinkThroughALinkParent(t *testing.T) {
	root := t.TempDir()
	realDir := filepath.Join(root, "realDir")
	sub := filepath.Join(realDir, "sub")
	if err := os.MkdirAll(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	link := linkTo(t, sub, filepath.Join(root, "link"))
	if err := os.Symlink(filepath.Join(root, "missing.toml"), filepath.Join(realDir, "cfg")); err != nil {
		t.Fatal(err)
	}
	up := string(filepath.Separator) + ".." + string(filepath.Separator)
	through := link + up + "cfg"
	canonical, err := CanonicalPath(through)
	var refusal *PathConditionError
	if canonical != "" || !errors.As(err, &refusal) || refusal.Condition != PathDanglingLink || refusal.Path != through {
		t.Fatalf("CanonicalPath(%q) = %q, %v; want a dangling-link refusal at the path as given", through, canonical, err)
	}
	failure := ClassifyPath(through, FileExpected, &fs.PathError{Op: "open", Path: through, Err: fs.ErrNotExist})
	if failure.Condition != PathDanglingLink || failure.Culprit != through {
		t.Fatalf("ClassifyPath(%q) = %+v; want the dangling link at the path as given", through, failure)
	}
}
