package mutate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cone-labs/turbo-12f/tests/support/hookrepo"
)

func TestResetDirReportsWhenTheDirCannotBeRecreated(t *testing.T) {
	root := t.TempDir()
	blocker := filepath.Join(root, "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := resetDir(filepath.Join(blocker, "tmp")); err == nil {
		t.Fatal("resetDir returned nil though the directory cannot exist")
	}
	dir := filepath.Join(root, "ok")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "stale"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := resetDir(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "stale")); err == nil {
		t.Fatal("resetDir left stale content")
	}
}

func TestGitDoesNotRunTheRepositorysHooks(t *testing.T) {
	dir, marker := hookrepo.New(t)
	if _, err := git(t.Context(), dir, "commit", "-q", "--allow-empty", "-m", "x"); err != nil {
		t.Fatal(err)
	}
	if hookrepo.Ran(marker) {
		t.Fatal("git ran the repository's pre-commit hook")
	}
}
