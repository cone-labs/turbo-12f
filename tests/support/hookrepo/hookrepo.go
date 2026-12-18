package hookrepo

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// New is a git repository whose pre-commit hook creates the returned marker file, so a test can tell whether
// a git it ran let the repository's own hooks run.
func New(t testing.TB) (dir, marker string) {
	t.Helper()
	dir, marker = t.TempDir(), filepath.Join(t.TempDir(), "hook-ran")
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.name", "T"}, {"config", "user.email", "t@example.com"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	hook := "#!/bin/sh\n: > '" + marker + "'\n"
	if err := os.WriteFile(filepath.Join(dir, ".git", "hooks", "pre-commit"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir, marker
}

// Ran reports whether the hook ran since the last call.
func Ran(marker string) bool {
	_, err := os.Stat(marker)
	if err != nil {
		return false
	}
	_ = os.Remove(marker)
	return true
}
