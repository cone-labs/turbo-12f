package mutate

import (
	"testing"

	"github.com/cone-labs/turbo-12f/tests/support/hookrepo"
)

func TestGitDoesNotRunTheRepositorysHooks(t *testing.T) {
	dir, marker := hookrepo.New(t)
	if _, err := git(t.Context(), dir, "commit", "-q", "--allow-empty", "-m", "x"); err != nil {
		t.Fatal(err)
	}
	if hookrepo.Ran(marker) {
		t.Fatal("git ran the repository's pre-commit hook")
	}
}
