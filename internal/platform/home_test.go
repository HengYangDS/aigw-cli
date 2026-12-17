package platform

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestHomeTargetNamesOnlyFilesUnderHome(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	inside := filepath.Join(home, ".codex", "config.toml")
	outside := filepath.Join(root, "work", "codex", "config.toml")
	for _, test := range []struct {
		path, home, target string
		outside            bool
	}{
		{inside, home, "~/.codex/config.toml", false},
		{outside, home, "", true},
		{inside, "", "", false},
		{home, home, "", false},
		{"relative.toml", home, "", false},
	} {
		target, outside := HomeTarget(test.path, test.home)
		if target != test.target || outside != test.outside {
			t.Errorf("HomeTarget(%q, %q) = %q, %v; want %q, %v", test.path, test.home, target, outside, test.target, test.outside)
		}
	}
}

// TestHomeTargetFollowsALinkedHome names a resolved path below a home that a
// symbolic link names, as macOS's /var is.
func TestHomeTargetFollowsALinkedHome(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(home, link); err != nil {
		t.Skipf("symbolic links are unavailable: %v", err)
	}
	resolved, err := filepath.EvalSymlinks(home)
	if err != nil {
		t.Fatal(err)
	}
	if target, outside := HomeTarget(filepath.Join(resolved, "file"), link); target != "~/file" || outside {
		t.Errorf("a path below the home that a link names = %q, %v", target, outside)
	}
	// A path that names home through the link, below a directory that does
	// not exist yet, lies under the resolved home too.
	if target, outside := HomeTarget(filepath.Join(link, ".codex", "config.toml"), resolved); target != "~/.codex/config.toml" || outside {
		t.Errorf("a path through the link below the resolved home = %q, %v", target, outside)
	}
	// A link at the file itself does not move the file out of home.
	elsewhere := filepath.Join(root, "elsewhere.json")
	if err := os.WriteFile(elsewhere, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, filepath.Join(home, "settings.json")); err != nil {
		t.Fatal(err)
	}
	if target, outside := HomeTarget(filepath.Join(link, "settings.json"), resolved); target != "~/settings.json" || outside {
		t.Errorf("a linked file below home = %q, %v", target, outside)
	}
}

// A path on another volume than home cannot lie under it, so it is reported
// as outside rather than as unknown. Only Windows has more than one volume.
func TestHomeTargetReportsAnotherVolumeAsOutside(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("a second volume exists on Windows only")
	}
	if target, outside := HomeTarget(`D:\data\config.toml`, `C:\Users\alex`); target != "" || !outside {
		t.Errorf("a path on another volume = %q, %v; want outside", target, outside)
	}
}

// A ".." after a link is resolved through the link when a path is named, not
// dropped lexically.
func TestHomeTargetResolvesADotDotThroughALink(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	sub := filepath.Join(home, "realDir", "sub")
	if err := os.MkdirAll(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(home, "link")
	if err := os.Symlink(sub, link); err != nil {
		t.Skipf("symbolic links are unavailable: %v", err)
	}
	up := string(filepath.Separator) + ".." + string(filepath.Separator)
	if target, outside := HomeTarget(link+up+"cfg", home); target != "~/realDir/cfg" || outside {
		t.Errorf("HomeTarget through a link parent = %q, %v; want ~/realDir/cfg", target, outside)
	}
}
