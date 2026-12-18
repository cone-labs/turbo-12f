package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/cone-labs/turbo-12f/tests/support/hookrepo"

	"github.com/cone-labs/turbo-12f/internal/cloud/cloudstate"
	"github.com/cone-labs/turbo-12f/internal/jobfail"
	"github.com/cone-labs/turbo-12f/internal/runner"
)

func TestRollingTailJoinsALineSplitAcrossWrites(t *testing.T) {
	var tail rollingTail
	_, _ = tail.Write([]byte("panic: half of a "))
	if got := tail.snapshot(); len(got) != 0 {
		t.Fatalf("an unfinished line reached the snapshot: %q", got)
	}
	_, _ = tail.Write([]byte("line\nnext\r\n\n"))
	want := []string{"panic: half of a line", "next"}
	if got := tail.snapshot(); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("lines = %q, want %q", got, want)
	}
	bare := exec.Command("sh", "-c", "exit 1").Run()
	if got := jobfail.FailureMessage("", tail.snapshot(), bare); got != "panic: half of a line" {
		t.Fatalf("failure message = %q", got)
	}
}

func TestRollingTailScrubsASecretSplitAcrossWrites(t *testing.T) {
	const secret = "ghs_split_across_two_writes_0123456789"
	runner.RegisterSecret(secret)
	var tail rollingTail
	_, _ = tail.Write([]byte("remote: token " + secret[:12]))
	_, _ = tail.Write([]byte(secret[12:] + " rejected\n"))
	got := strings.Join(tail.snapshot(), "\n")
	if strings.Contains(got, secret[:12]) || strings.Contains(got, secret[12:]) {
		t.Fatalf("a secret split across writes reached the job log: %q", got)
	}
	if !strings.Contains(got, "rejected") {
		t.Fatalf("the line was lost: %q", got)
	}
}

func TestRollingTailHoldsAHalfSecretBackUntilFinish(t *testing.T) {
	const secret = "ghs_half_written_secret_0123456789"
	runner.RegisterSecret(secret)
	var tail rollingTail
	_, _ = tail.Write([]byte("remote: " + secret[:10]))
	if got := strings.Join(tail.snapshot(), "\n"); strings.Contains(got, secret[:10]) {
		t.Fatalf("half a secret reached the snapshot: %q", got)
	}
	_, _ = tail.Write([]byte(secret[10:]))
	tail.finish()
	got := strings.Join(tail.snapshot(), "\n")
	if strings.Contains(got, secret[:10]) || strings.Contains(got, secret[10:]) || !strings.Contains(got, "remote: ") {
		t.Fatalf("finish() did not append the scrubbed last line: %q", got)
	}
	tail.finish()
	if n := len(tail.snapshot()); n != 1 {
		t.Fatalf("finish() twice left %d lines, want 1", n)
	}
}

func TestRollingTailKeepsEachStreamsPartialLineApart(t *testing.T) {
	const secret = "ghs_two_streams_secret_0123456789"
	runner.RegisterSecret(secret)
	var tail rollingTail
	out, errw := tail.stream(), tail.stream()
	_, _ = out.Write([]byte("compiling pkg/a"))
	_, _ = errw.Write([]byte("warning: x\n"))
	_, _ = out.Write([]byte(" ok\n"))
	want := []string{"warning: x", "compiling pkg/a ok"}
	if got := tail.snapshot(); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("lines = %q, want %q", got, want)
	}

	_, _ = out.Write([]byte("stdout " + secret[:8]))
	_, _ = errw.Write([]byte("stderr " + secret[:8]))
	_, _ = out.Write([]byte(secret[8:]))
	_, _ = errw.Write([]byte(secret[8:]))
	if n := len(tail.snapshot()); n != len(want) {
		t.Fatalf("unfinished lines reached the snapshot: %q", tail.snapshot())
	}
	tail.finish()
	got := tail.snapshot()
	if len(got) != len(want)+2 || strings.Contains(strings.Join(got, "\n"), secret[:8]) {
		t.Fatalf("finish() did not flush both streams scrubbed: %q", got)
	}
}

func TestRollingTailKeepsLongMultibyteLinesValid(t *testing.T) {
	var tail rollingTail
	_, _ = tail.Write([]byte(strings.Repeat("é", 600) + "\n" + strings.Repeat("日", 5000)))
	tail.finish()
	lines := tail.snapshot()
	if len(lines) != 2 {
		t.Fatalf("lines = %d, want 2", len(lines))
	}
	for _, line := range lines {
		if !utf8.ValidString(line) || utf8.RuneCountInString(line) != tailMaxRunes || !strings.HasSuffix(line, "...") {
			t.Fatalf("line valid=%v runes=%d", utf8.ValidString(line), utf8.RuneCountInString(line))
		}
	}
}

func TestRollingTailKeepsTheLastLines(t *testing.T) {
	var tail rollingTail
	for i := range tailMaxLines + 5 {
		_, _ = tail.Write([]byte(strings.Repeat("x", i+1) + "\n"))
	}
	lines := tail.snapshot()
	if len(lines) != tailMaxLines || len(lines[len(lines)-1]) != tailMaxLines+5 {
		t.Fatalf("lines = %d, last = %d bytes", len(lines), len(lines[len(lines)-1]))
	}
}

func TestLiveJobActionWriteDoesNotRaceTheLinesTicker(t *testing.T) {
	var tail rollingTail
	job := &liveJob{rec: cloudstate.JobRecord{Action: "confirm"}}
	var saved cloudstate.JobRecord
	var savedMu sync.Mutex
	save := func(rec cloudstate.JobRecord) error {
		savedMu.Lock()
		defer savedMu.Unlock()
		saved = rec
		return nil
	}

	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		job.syncLinesEvery(stop, time.Millisecond, &tail, save)
	}()

	deadline := time.Now().Add(50 * time.Millisecond)
	for i := 0; time.Now().Before(deadline); i++ {
		_, _ = tail.Write([]byte("line " + strings.Repeat("x", i%7) + "\n"))
		job.setAction("run")
		time.Sleep(100 * time.Microsecond)
	}
	close(stop)
	wg.Wait()

	savedMu.Lock()
	defer savedMu.Unlock()
	if saved.Action != "run" || len(saved.Lines) == 0 {
		t.Fatalf("saved record = action %q, %d lines", saved.Action, len(saved.Lines))
	}
}

func TestRunGitStopsWhenItsContextEnds(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\nexec sleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	prev := gitWaitDelay
	gitWaitDelay = 100 * time.Millisecond
	t.Cleanup(func() { gitWaitDelay = prev })

	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := runGit(ctx, os.Environ(), "", "push", "origin"); err == nil {
		t.Fatal("a stalled git push did not fail")
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Fatalf("runGit kept waiting for a stalled git for %v", took)
	}
}

func TestRunGitTimesOutWithoutACancel(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\nexec sleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	prev := gitTimeout
	gitTimeout = 100 * time.Millisecond
	t.Cleanup(func() { gitTimeout = prev })

	start := time.Now()
	if _, err := runGit(context.Background(), os.Environ(), "", "fetch"); err == nil {
		t.Fatal("a stalled git did not time out")
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Fatalf("runGit waited %v", took)
	}
}

func TestRunGitDoesNotRunTheRepositorysHooks(t *testing.T) {
	dir, marker := hookrepo.New(t)
	if _, err := runGit(t.Context(), os.Environ(), dir, "commit", "-q", "--allow-empty", "-m", "x"); err != nil {
		t.Fatal(err)
	}
	if hookrepo.Ran(marker) {
		t.Fatal("runGit ran the repository's pre-commit hook")
	}
}
