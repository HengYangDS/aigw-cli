package platform

import (
	"path/filepath"
	"slices"
	"strings"
)

// HomeTarget names a file under home relative to "~", as a shell prompt does,
// with "/" between its parts on every platform. A file elsewhere is not
// named, so no document or diagnostic exposes a private path; outside reports
// whether the file is known to lie outside home. A file or home reached
// through a symbolic link, such as macOS's /var, still lies under home when
// both resolve to it.
func HomeTarget(path, home string) (target string, outside bool) {
	target, outside = homeTarget(path, home)
	resolvedHome := home
	if resolved, err := filepath.EvalSymlinks(home); err == nil {
		resolvedHome = resolved
	}
	if filepath.IsAbs(path) && stepsUp(path) {
		// A ".." after a link is resolved through the link, as the operating
		// system reads it, not dropped lexically as Rel does.
		if under, beyond := homeTarget(location(path), resolvedHome); !beyond {
			return under, false
		}
		return "", true
	}
	if !outside {
		return target, outside
	}
	if under, beyond := homeTarget(location(path), resolvedHome); !beyond {
		return under, false
	}
	return target, outside
}

// stepsUp reports whether path holds a ".." segment.
func stepsUp(path string) bool {
	return slices.Contains(strings.Split(path, string(filepath.Separator)), "..")
}

// location resolves the symbolic links of the longest existing directory
// that holds path, which may not exist yet, and keeps path's own name: a
// link at the file itself still names a file at this location. The path is
// split without cleaning, so a ".." after a link is resolved through it.
func location(path string) string {
	directory, rest := splitLast(path)
	if rest == "" {
		directory = path
	}
	for {
		if resolved, err := filepath.EvalSymlinks(directory); err == nil {
			if rest == "" {
				return resolved
			}
			return filepath.Join(resolved, rest)
		}
		parent, name := splitLast(directory)
		if name == "" {
			parent = filepath.Dir(directory)
			if parent == directory {
				return path
			}
			name = filepath.Base(directory)
		}
		rest = filepath.Join(name, rest)
		directory = parent
	}
}

func homeTarget(path, home string) (target string, outside bool) {
	if path == "" || home == "" {
		return "", false
	}
	relative, err := filepath.Rel(home, path)
	switch {
	case err != nil:
		// Two absolute paths on different volumes: path cannot lie under home.
		if filepath.IsAbs(path) && filepath.IsAbs(home) {
			return "", true
		}
		// A relative or invalid home leaves the location unknown.
		return "", false
	case relative == ".":
		return "", false
	case relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)):
		return "", true
	}
	return "~/" + filepath.ToSlash(relative), false
}
