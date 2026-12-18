package ui

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/cone-labs/turbo-12f/internal/project"
	"github.com/cone-labs/turbo-12f/internal/record/recordtest"
)

func TestLiveBufferStreamsKeepTheirUnfinishedLinesApart(t *testing.T) {
	t.Parallel()
	b := newLiveBuffer(10)
	stdout, stderr := b.stream(), b.stream()
	_, _ = stdout.Write([]byte("compiling pkg/a"))
	_, _ = stderr.Write([]byte("warning: x\n"))
	_, _ = stdout.Write([]byte(" ok\n"))
	lines, _ := b.snapshot()
	if want := []string{"warning: x", "compiling pkg/a ok"}; !slices.Equal(lines, want) {
		t.Fatalf("lines = %q, want %q", lines, want)
	}
	_, _ = stdout.Write([]byte("out tail"))
	_, _ = stderr.Write([]byte("err tail"))
	lines, _ = b.snapshot()
	if want := []string{"warning: x", "compiling pkg/a ok", "out tail", "err tail"}; !slices.Equal(lines, want) {
		t.Fatalf("lines with unfinished tails = %q, want %q", lines, want)
	}
}

type slowStart struct {
	srv     *Server
	entered chan struct{}
	release chan struct{}
	started chan error
}

func newSlowStart(t *testing.T) *slowStart {
	t.Helper()
	fake := filepath.Join(t.TempDir(), "t12")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nexec sleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	f := &slowStart{
		srv:     &Server{Home: recordtest.New(t), T12: fake},
		entered: make(chan struct{}),
		release: make(chan struct{}),
		started: make(chan error, 1),
	}
	f.srv.jobs.prepare = func(jobSlot, string, *project.RoleModel) ([]string, func(), error) {
		close(f.entered)
		<-f.release
		return os.Environ(), func() {}, nil
	}
	t.Cleanup(func() {
		select {
		case <-f.release:
		default:
			close(f.release)
		}
		f.srv.Close()
	})
	go func() { f.started <- f.srv.start(actionSlot("r-slow"), "", jobSlot{}, "ask") }()
	select {
	case <-f.entered:
	case <-time.After(10 * time.Second):
		t.Fatal("the job never reached its environment preparation")
	}
	return f
}

func TestSlowJobEnvironmentDoesNotBlockTheJobTable(t *testing.T) {
	f := newSlowStart(t)
	got := make(chan job, 1)
	go func() { got <- f.srv.jobs.get("r-other") }()
	select {
	case jb := <-got:
		if jb.isRunning {
			t.Fatalf("unrelated slot reported running: %+v", jb)
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatal("jobs.get blocked while another job prepared its environment")
	}
	if jb := f.srv.jobs.get("r-slow"); !jb.isRunning || jb.kind != "ask" {
		t.Fatalf("starting job = %+v, want running ask", jb)
	}
	if err := f.srv.start(actionSlot("r-slow"), "", jobSlot{}, "ask"); err == nil {
		t.Fatal("a second start on the same slot was accepted while the first was starting")
	}
}

func TestHaltDuringStartDoesNotLeakTheProcess(t *testing.T) {
	f := newSlowStart(t)
	if err := f.srv.jobs.halt("r-slow", false, "ada@example.com"); err != nil {
		t.Fatal(err)
	}
	close(f.release)
	if err := <-f.started; err != nil {
		t.Fatal(err)
	}
	f.srv.jobs.mu.Lock()
	ended := f.srv.jobs.byID["r-slow"].ended
	f.srv.jobs.mu.Unlock()
	select {
	case <-ended:
	case <-time.After(10 * time.Second):
		t.Fatal("the process outlived a halt requested while it was starting")
	}
	if jb := f.srv.jobs.get("r-slow"); jb.isRunning || jb.stopped == nil || jb.failed != "" {
		t.Fatalf("job after halt = %+v, want stopped and not failed", jb)
	}
}

func TestFailedStartRestoresThePreviousJobRecord(t *testing.T) {
	f := newSlowStart(t)
	close(f.release)
	if err := <-f.started; err != nil {
		t.Fatal(err)
	}
	if err := f.srv.jobs.halt("r-slow", false, "ada@example.com"); err != nil {
		t.Fatal(err)
	}
	f.srv.jobs.mu.Lock()
	ended := f.srv.jobs.byID["r-slow"].ended
	f.srv.jobs.mu.Unlock()
	<-ended
	f.srv.T12 = filepath.Join(t.TempDir(), "missing")
	f.srv.jobs.prepare = nil
	prev := f.srv.jobs.get("r-slow")
	if err := f.srv.start(actionSlot("r-slow"), "", jobSlot{}, "ask"); err == nil {
		t.Fatal("start with a missing binary succeeded")
	}
	if got := f.srv.jobs.get("r-slow"); got.stopped != prev.stopped || got.isRunning {
		t.Fatalf("job after failed start = %+v, want previous record %+v", got, prev)
	}
}

func TestSlowExternalLockReadDoesNotBlockTheJobTable(t *testing.T) {
	srv := &Server{Home: recordtest.New(t), T12: filepath.Join(t.TempDir(), "missing")}
	entered := make(chan struct{})
	release := make(chan struct{})
	srv.jobs.externallyLocked = func(jobSlot) bool {
		close(entered)
		<-release
		return false
	}
	started := make(chan error, 1)
	go func() { started <- srv.start(actionSlot("r-slow"), "", jobSlot{}, "ask") }()
	t.Cleanup(func() {
		close(release)
		<-started
	})
	select {
	case <-entered:
	case <-time.After(10 * time.Second):
		t.Fatal("start never read the external lock state")
	}
	got := make(chan job, 1)
	go func() { got <- srv.jobs.get("r-other") }()
	select {
	case <-got:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("jobs.get blocked while the external lock state was being read")
	}
}
