package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/cloud/cloudstate"
	"github.com/cone-labs/turbo-12f/internal/record"
)

const fakeT12 = `#!/bin/sh
printf '%s\n' "$*" >> "$FAKE_T12_LOG"
sub=$(printf '%s' "$1" | tr 'a-z-' 'A-Z_')
eval "out=\${FAKE_T12_OUT_$sub:-}"
eval "hook=\${FAKE_T12_HOOK_$sub:-}"
eval "code=\${FAKE_T12_EXIT_$sub:-0}"
[ -n "$out" ] && printf '%s\n' "$out"
[ -n "$hook" ] && eval "$hook"
exit "$code"
`

type actionFixture struct {
	t      *testing.T
	home   record.Home
	board  *fakeBoard
	origin string
	prod   string
	log    string
	reqID  string
	cfg    workerConfig
}

func newActionFixture(t *testing.T, reqID string, lanes ...string) *actionFixture {
	t.Helper()
	root := t.TempDir()
	f := &actionFixture{t: t, reqID: reqID, board: newFakeBoard(t), log: filepath.Join(root, "t12.log")}
	f.home = newPlannedRequest(t, reqID, lanes...)
	f.prod = record.ProjectDir(f.home.Dir, "app")
	f.origin = filepath.Join(root, "git", "acme", "app.git")

	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "url.file://"+filepath.Join(root, "git")+"/.insteadOf")
	t.Setenv("GIT_CONFIG_VALUE_0", "https://github.com/")
	t.Setenv("FAKE_T12_LOG", f.log)
	t.Setenv("FAKE_PROD", f.prod)

	if err := os.MkdirAll(filepath.Dir(f.origin), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "init", "--bare", "-q", "-b", "main", f.origin).CombinedOutput(); err != nil {
		t.Fatalf("git init --bare: %v\n%s", err, out)
	}
	seed := filepath.Join(root, "seed")
	if out, err := exec.Command("git", "init", "-q", "-b", "main", seed).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	gitIn(t, seed, "config", "user.name", "Seed")
	gitIn(t, seed, "config", "user.email", "seed@example.com")
	commitFile(t, seed, "shared.txt", "one\n", "init")
	gitIn(t, seed, "branch", "staging")
	gitIn(t, seed, "push", "-q", f.origin, "main", "staging")
	if out, err := exec.Command("git", "clone", "-q", f.origin, f.prod).CombinedOutput(); err != nil {
		t.Fatalf("git clone: %v\n%s", err, out)
	}
	gitIn(t, f.prod, "config", "user.name", "Someone")
	gitIn(t, f.prod, "config", "user.email", "someone@example.com")
	gitIn(t, f.prod, "branch", "staging", "origin/staging")

	bin := filepath.Join(root, "t12")
	if err := os.WriteFile(bin, []byte(fakeT12), 0o755); err != nil {
		t.Fatal(err)
	}
	f.cfg = workerConfig{
		HomeDir:    f.home.Dir,
		State:      cloudstate.Open(f.home),
		T12Bin:     bin,
		Token:      "tok",
		GitHubAPI:  f.board.srv.URL,
		JobKey:     reqID,
		RequestID:  reqID,
		Project:    "app",
		Repository: "acme/app",
		Acceptor:   "ada@example.com",
		RunID:      42,
		HTMLURL:    "https://github.com/acme/ops/actions/runs/42",
	}
	return f
}

func (f *actionFixture) aheadOfOrigin(name string) {
	f.t.Helper()
	gitIn(f.t, f.prod, "checkout", "-q", "staging")
	commitFile(f.t, f.prod, name, name+"\n", "local "+name)
}

type execResult struct {
	err  error
	job  *liveJob
	tail *rollingTail
}

func (f *actionFixture) exec(action cloudstate.Action, with ...func(*workerConfig)) execResult {
	f.t.Helper()
	cfg := f.cfg
	cfg.Action = action
	for _, w := range with {
		w(&cfg)
	}
	tail := &rollingTail{}
	job := &liveJob{rec: cloudstate.JobRecord{Key: cfg.JobKey, RequestID: cfg.RequestID, Action: string(cfg.Action)}}
	err := executeAction(context.Background(), cfg, f.home, job, tail)
	tail.finish()
	return execResult{err: err, job: job, tail: tail}
}

func (r execResult) output() string { return strings.Join(r.tail.snapshot(), "\n") }

func (f *actionFixture) argv() []string {
	f.t.Helper()
	raw, err := os.ReadFile(f.log)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		f.t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(raw)), "\n")
}

func (f *actionFixture) snapshotTree() string {
	f.t.Helper()
	snap, ok, err := f.cfg.State.ReadSnapshot("app")
	if err != nil || !ok {
		f.t.Fatalf("no project snapshot: ok=%v err=%v", ok, err)
	}
	return snap.StagingTree
}

func (f *actionFixture) hasSnapshot() bool {
	f.t.Helper()
	_, ok, err := f.cfg.State.ReadSnapshot("app")
	if err != nil {
		f.t.Fatal(err)
	}
	return ok
}
