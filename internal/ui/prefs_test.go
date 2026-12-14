package ui

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/project"
)

func TestStagingConfigNamesACheckFailureAndKeepsOtherCauses(t *testing.T) {
	t.Run("a config that fails its check", func(t *testing.T) {
		repo := t.TempDir()
		git := func(args ...string) {
			t.Helper()
			cmd := exec.Command("git", args...)
			cmd.Dir = repo
			cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
		}
		if err := os.MkdirAll(filepath.Join(repo, ".t12"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, project.ConfigPath), []byte(`{"not":"a project"}`), 0o644); err != nil {
			t.Fatal(err)
		}
		git("init", "-q", "-b", "staging")
		git("add", "-A")
		git("commit", "-q", "-m", "bad config")
		_, err := stagingConfig(repo)
		if err == nil || !strings.Contains(err.Error(), "settings fail their check") || !errors.Is(err, project.ErrConfigCheck) {
			t.Fatalf("got %v, want the check wording wrapping project.ErrConfigCheck", err)
		}
	})
	t.Run("a failure that is not a check", func(t *testing.T) {
		notADir := filepath.Join(t.TempDir(), "file")
		if err := os.WriteFile(notADir, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := stagingConfig(notADir)
		if err == nil || strings.Contains(err.Error(), "fail their check") {
			t.Fatalf("got %v, want a non-check error", err)
		}
		if !errors.Is(err, syscall.ENOTDIR) {
			t.Fatalf("%v lost its cause", err)
		}
	})
}
