package common

import (
	"testing"

	"github.com/cone-labs/turbo-12f/tests/support/hookrepo"
)

func TestRunGitDoesNotRunTheRepositorysHooks(t *testing.T) {
	dir, marker := hookrepo.New(t)
	if _, err := runGit(dir, "commit", "-q", "--allow-empty", "-m", "x"); err != nil {
		t.Fatal(err)
	}
	if hookrepo.Ran(marker) {
		t.Fatal("runGit ran the repository's pre-commit hook")
	}
}
