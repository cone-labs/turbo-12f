package cli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/huyle-gradion/turbo-12f/internal/orchestrator"
	"github.com/huyle-gradion/turbo-12f/internal/project"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/runner"
	"github.com/huyle-gradion/turbo-12f/internal/sandbox"
)

func TestBaselinePreflight(t *testing.T) {
	t.Run("skips when no static commands configured", func(t *testing.T) {
		called := 0
		err := runBaselinePreflight(preflightInput{
			Request: "req-1",
			Dir:     t.TempDir(),
			Exec: func(runner.Spec) (runner.Observation, error) {
				called++
				return runner.Observation{ExitCode: 0}, nil
			},
			Append: func(record.Event) error { return nil },
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if called != 0 {
			t.Fatalf("exec called %d times, want 0", called)
		}
	})

	t.Run("runs build typecheck lint in order and records step done", func(t *testing.T) {
		var seen []string
		var evs []record.Event
		err := runBaselinePreflight(preflightInput{
			Request: "req-2",
			Dir:     t.TempDir(),
			Commands: project.Commands{
				Build:     []string{"npm", "run", "build"},
				Typecheck: []string{"npm", "run", "typecheck"},
				Lint:      []string{"npm", "run", "lint"},
			},
			Exec: func(spec runner.Spec) (runner.Observation, error) {
				seen = append(seen, strings.Join(spec.Argv, " "))
				return runner.Observation{ExitCode: 0}, nil
			},
			Append: func(ev record.Event) error {
				evs = append(evs, ev)
				return nil
			},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := []string{"npm run build", "npm run typecheck", "npm run lint"}
		if strings.Join(seen, "|") != strings.Join(want, "|") {
			t.Fatalf("commands = %v, want %v", seen, want)
		}
		if len(evs) != 1 || evs[0].Type != record.EvStepDone || evs[0].Step != preflightStep {
			t.Fatalf("events = %+v, want single preflight EvStepDone", evs)
		}
	})

	t.Run("stops on first failure records blocked and recovers on retry", func(t *testing.T) {
		wt := t.TempDir()
		_ = os.WriteFile(wt+"/dummy", []byte("ok"), 0o644)
		var evs []record.Event
		failOnce := true
		in := preflightInput{
			Request: "req-3",
			Dir:     wt,
			Commands: project.Commands{
				Build:     []string{"npm", "run", "build"},
				Typecheck: []string{"npm", "run", "typecheck"},
				Lint:      []string{"npm", "run", "lint"},
			},
			Exec: func(spec runner.Spec) (runner.Observation, error) {
				if failOnce && strings.Join(spec.Argv, " ") == "npm run typecheck" {
					return runner.Observation{ExitCode: 2, Stderr: "e2e/t12/capture.ts(79,5): error TS2322"}, nil
				}
				return runner.Observation{ExitCode: 0}, nil
			},
			Append: func(ev record.Event) error {
				evs = append(evs, ev)
				return nil
			},
		}
		err := runBaselinePreflight(in)
		if !errors.Is(err, orchestrator.ErrBlocked) || !strings.Contains(err.Error(), "typecheck") || !strings.Contains(strings.ToLower(err.Error()), "staging") {
			t.Fatalf("expected ErrBlocked naming typecheck and staging, got %v", err)
		}
		if len(evs) != 1 || evs[0].Type != record.EvRequestBlocked || evs[0].Step != preflightStep {
			t.Fatalf("events after failure = %+v, want preflight EvRequestBlocked", evs)
		}
		if evs[0].Detail["command"] != "npm run typecheck" {
			t.Fatalf("command detail = %v, want npm run typecheck", evs[0].Detail["command"])
		}

		failOnce = false
		if err := runBaselinePreflight(in); err != nil {
			t.Fatalf("expected recovery after fix, got %v", err)
		}
		if len(evs) != 2 || evs[1].Type != record.EvStepDone || evs[1].Step != preflightStep {
			t.Fatalf("events after recovery = %+v, want EvStepDone on preflight", evs)
		}
	})

	t.Run("runs install before checks and blocks on install failure", func(t *testing.T) {
		var order []string
		var evs []record.Event
		err := runBaselinePreflight(preflightInput{
			Request:  "req-4",
			Dir:      t.TempDir(),
			Commands: project.Commands{Typecheck: []string{"npm", "run", "typecheck"}},
			Install: func() error {
				order = append(order, "install")
				return errors.New("npm ci exited 1")
			},
			Exec: func(spec runner.Spec) (runner.Observation, error) {
				order = append(order, "exec")
				return runner.Observation{ExitCode: 0}, nil
			},
			Append: func(ev record.Event) error {
				evs = append(evs, ev)
				return nil
			},
		})
		if !errors.Is(err, orchestrator.ErrBlocked) || !strings.Contains(err.Error(), "baseline install failed") {
			t.Fatalf("expected ErrBlocked install failure error, got %v", err)
		}
		if strings.Join(order, ",") != "install" {
			t.Fatalf("order = %v, want [install]", order)
		}
		if len(evs) != 1 || evs[0].Type != record.EvRequestBlocked || evs[0].Detail["check"] != "install" {
			t.Fatalf("events = %+v, want install EvRequestBlocked", evs)
		}
	})

	t.Run("truncating long output keeps valid UTF-8", func(t *testing.T) {
		longOut := "x" + strings.Repeat("✖", 700)
		err := runBaselinePreflight(preflightInput{
			Request:  "req-5",
			Dir:      t.TempDir(),
			Commands: project.Commands{Lint: []string{"npm", "run", "lint"}},
			Exec: func(runner.Spec) (runner.Observation, error) {
				return runner.Observation{ExitCode: 1, Stdout: longOut}, nil
			},
			Append: func(record.Event) error { return nil },
		})
		if err == nil {
			t.Fatalf("expected error")
		}
		if !utf8.ValidString(err.Error()) {
			t.Fatalf("truncated preflight error contains invalid UTF-8")
		}
	})
}

func TestRunPreflightRealRepoFailAndRecover(t *testing.T) {
	repo := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@local",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@local",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-b", "staging")
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("broken baseline\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "README.md")
	git("commit", "-m", "initial broken staging")

	homeDir := t.TempDir()
	s := &runSession{
		h: record.Home{Dir: homeDir},
		p: project.Project{Name: "demo", Branches: project.Branches{Staging: "staging"}},
		cmds: project.Commands{
			Typecheck: []string{"sh", "-c", "test -f ok.txt"},
		},
	}

	err := s.runPreflight("req-live", repo)
	if err == nil || !strings.Contains(err.Error(), "baseline typecheck failed on staging") {
		t.Fatalf("expected baseline typecheck failure on broken staging, got %v", err)
	}
	if _, statErr := os.Stat(sandbox.TempDir(homeDir, "preflight-req-live")); !os.IsNotExist(statErr) {
		t.Fatalf("expected preflight temp dir to be removed after failure, statErr=%v", statErr)
	}

	if err := os.WriteFile(filepath.Join(repo, "ok.txt"), []byte("fixed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "ok.txt")
	git("commit", "-m", "fix staging baseline")

	if err := s.runPreflight("req-live", repo); err != nil {
		t.Fatalf("expected preflight recovery after fixing staging, got %v", err)
	}
	if _, statErr := os.Stat(sandbox.TempDir(homeDir, "preflight-req-live")); !os.IsNotExist(statErr) {
		t.Fatalf("expected preflight temp dir to be removed after success, statErr=%v", statErr)
	}
}
