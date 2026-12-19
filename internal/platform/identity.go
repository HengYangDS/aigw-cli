package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// statTarget reads the identity that SameFile compares. A test replaces it to
// stand for a volume that keeps or ignores case.
var statTarget = os.Stat

// resolveLinks resolves a path's symbolic links for CanonicalPath. A test
// replaces it to stand for a volume whose root does not answer.
var resolveLinks = filepath.EvalSymlinks

// CanonicalPath is the one canonical form of a configured path: absolute,
// with the symbolic links of the part that exists resolved, keeping the names
// of the parts that do not exist yet, so a file has the same form before and
// after it is created. A file in the way or a link that leads nowhere refuses
// it, classified at path as given: nothing walks past or creates a folder
// through either one.
func CanonicalPath(path string) (string, error) {
	// The path is not cleaned before the links are resolved: the operating
	// system resolves "link/.." through the link, and a lexical clean would
	// drop it to the folder that holds the link instead.
	absolute := path
	if !filepath.IsAbs(absolute) {
		working, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("resolve the path: %w", err)
		}
		absolute = working + string(filepath.Separator) + absolute
	}
	missing := []string{}
	for {
		resolved, err := resolveLinks(absolute)
		if err == nil {
			for _, segment := range slices.Backward(missing) {
				resolved = filepath.Join(resolved, segment)
			}
			return filepath.Clean(resolved), nil
		}
		// A path through a regular file resolves to nothing; the file system
		// tells it from a missing one.
		failure := ClassifyPath(absolute, FileExpected, err)
		parent, name := splitLast(absolute)
		switch {
		case failure.Blocked(), failure.Absent() && parent == absolute:
			// A root that does not resolve, such as a share that does not
			// answer, ends the climb as missing, at the path as given.
			classified := *failure
			classified.Path = path
			return "", &classified
		case !failure.Absent():
			return "", fmt.Errorf("resolve symbolic links: %w", err)
		}
		missing = append(missing, name)
		absolute = parent
	}
}

// splitLast splits path into its parent and its last name without cleaning it,
// so that a parent holding ".." keeps the link it follows: the operating
// system resolves "link/.." through the link, which a lexical clean does not.
func splitLast(path string) (parent, name string) {
	volume := filepath.VolumeName(path)
	rest := path[len(volume):]
	for len(rest) > 1 && os.IsPathSeparator(rest[len(rest)-1]) {
		rest = rest[:len(rest)-1]
	}
	index := len(rest) - 1
	for index >= 0 && !os.IsPathSeparator(rest[index]) {
		index--
	}
	if index < 0 {
		return volume + rest, ""
	}
	parent = volume + rest[:index+1]
	for len(parent) > len(volume)+1 && os.IsPathSeparator(parent[len(parent)-1]) {
		parent = parent[:len(parent)-1]
	}
	return parent, rest[index+1:]
}

// parentPath is [filepath.Dir] without cleaning the path first: a parent that
// holds ".." keeps the link it follows, which a lexical clean would drop.
func parentPath(path string) string {
	parent, name := splitLast(path)
	if name == "" {
		return filepath.Dir(path)
	}
	return parent
}

// ParentPath is [filepath.Dir] without cleaning the path first: a parent that
// holds ".." keeps the link it follows, which a lexical clean would drop.
func ParentPath(path string) string { return parentPath(path) }

// WriteTarget is the file that a write at path replaces: path itself, or, when
// path is a symbolic link, the file that the link names, in the one canonical
// form. A write replaces its file by a rename, which would replace the link
// itself and leave the file that it names as it was. A link that leads nowhere
// refuses it, classified at the path as given.
func WriteTarget(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		if failure := ClassifyPath(path, FileExpected, err); !failure.Absent() {
			return "", failure
		}
		return path, nil
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return path, nil
	}
	return CanonicalPath(path)
}

// SameFile reports whether two configured paths name one file, by what the
// operating system reports, never by a guess from the platform. Two paths are
// one file when the deepest part of each that exists is one entry by the
// operating system, which covers a symbolic link, a hard link and a volume
// that ignores case, and the names below those parts, of files and folders
// that do not exist yet, are equal; for two paths that both exist, that is
// the file itself. The part that exists must be a folder when names follow
// it. A path is resolved as the operating system resolves it: ".." after a
// symbolic link follows the link, not the folder that holds it.
func SameFile(left, right string) bool {
	leftEntry, leftNames, leftFound := deepestEntry(left)
	rightEntry, rightNames, rightFound := deepestEntry(right)
	return leftFound && rightFound && slices.Equal(leftNames, rightNames) && os.SameFile(leftEntry, rightEntry)
}

// deepestEntry returns what the operating system reports, through links, for
// the deepest part of path that exists, and the names below it, outermost
// first. found is false when no part exists, or when the part that exists is
// not a folder and names follow it. The path is peeled without cleaning it
// first, so ".." after a symbolic link follows the link, and the names below
// the existing part are cleaned only once the existing part is found.
func deepestEntry(path string) (entry os.FileInfo, names []string, found bool) {
	absolute := path
	if !filepath.IsAbs(absolute) {
		working, err := os.Getwd()
		if err != nil {
			return nil, nil, false
		}
		absolute = working + string(filepath.Separator) + absolute
	}
	current := absolute
	for {
		info, err := statTarget(current)
		if err == nil {
			names, ok := cleanTrailingNames(names)
			if !ok {
				return nil, nil, false
			}
			return info, names, len(names) == 0 || info.IsDir()
		}
		parent, name := splitLast(current)
		if name == "" || parent == current {
			return nil, nil, false
		}
		names = slices.Insert(names, 0, name)
		current = parent
	}
}

// cleanTrailingNames cleans the names below the existing part of a path; ok
// is false when they climb past that part.
func cleanTrailingNames(names []string) ([]string, bool) {
	if len(names) == 0 {
		return nil, true
	}
	cleaned := filepath.Clean(strings.Join(names, string(filepath.Separator)))
	if cleaned == "." {
		return nil, true
	}
	cleanedNames := strings.Split(cleaned, string(filepath.Separator))
	if cleanedNames[0] == ".." {
		return nil, false
	}
	return cleanedNames, true
}

// DroppedFiles returns the paths of before that name no file of after
// (SameFile), each file once by its first path, in before's order: the files
// that a change of a client's configuration from before to after drops,
// however either list spells them.
func DroppedFiles(before, after []string) []string {
	var dropped []string
	for _, path := range before {
		names := func(other string) bool { return SameFile(other, path) }
		if !slices.ContainsFunc(after, names) && !slices.ContainsFunc(dropped, names) {
			dropped = append(dropped, path)
		}
	}
	return dropped
}
