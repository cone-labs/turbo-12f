package gitio_test

import (
	"os/exec"
	"slices"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/gitio"
	"github.com/cone-labs/turbo-12f/tests/support/hookrepo"
)

func TestCommandCarriesTheHardenedFlagsBeforeTheArguments(t *testing.T) {
	cmd := gitio.Command(t.Context(), "/repo", []string{"A=1"}, "push", "origin")
	want := append(append([]string{"git"}, gitio.Hardened...), "push", "origin")
	if !slices.Equal(cmd.Args, want) {
		t.Fatalf("argv = %q, want %q", cmd.Args, want)
	}
	if cmd.Dir != "/repo" || !slices.Equal(cmd.Env, []string{"A=1"}) {
		t.Fatalf("dir = %q, env = %q", cmd.Dir, cmd.Env)
	}
}

func TestCommandDoesNotRunTheRepositorysHooks(t *testing.T) {
	dir, marker := hookrepo.New(t)
	commit := func(run func() error) {
		t.Helper()
		if err := run(); err != nil {
			t.Fatal(err)
		}
	}

	commit(func() error {
		return exec.Command("git", "-C", dir, "commit", "-q", "--allow-empty", "-m", "plain").Run()
	})
	if !hookrepo.Ran(marker) {
		t.Fatal("the control commit did not run the hook, so this test proves nothing")
	}
	commit(func() error {
		return gitio.Command(t.Context(), dir, nil, "commit", "-q", "--allow-empty", "-m", "hardened").Run()
	})
	if hookrepo.Ran(marker) {
		t.Fatal("a git run through gitio.Command ran the repository's pre-commit hook")
	}
}
