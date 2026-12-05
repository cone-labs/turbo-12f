package drive_test

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/drive"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/record/recordtest"
)

func envFor(stdout, stderr *bytes.Buffer) drive.Env {
	return drive.Env{Stdout: stdout, Stderr: stderr, BinDir: "/no/such/install", Getenv: os.Getenv,
		Files: fstest.MapFS{"adapters/omp/guard.ts": {Data: []byte("//")}, "prompts/omp-worker.md": {Data: []byte("#")}}}
}

func useHome(t *testing.T, h record.Home) {
	t.Helper()
	for _, kv := range recordtest.Env(h) {
		k, v, _ := strings.Cut(kv, "=")
		t.Setenv(k, v)
	}
}

func TestASecondRunnerOnTheSameHomeIsRefused(t *testing.T) {
	h := recordtest.New(t)
	useHome(t, h)
	host, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	holder, err := h.DB.AcquireLease(context.Background(), drive.RunnerLease(host), db.NewOwner("other-runner"), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := drive.Main([]string{"--home", h.Dir}, envFor(&stdout, &stderr)); code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if got := stderr.String(); got != "error: another runner is driving this state home\n" {
		t.Errorf("stderr = %q", got)
	}
	if stdout.Len() != 0 {
		t.Errorf("a refused runner printed %q", stdout.String())
	}

	if err := holder.Release(context.Background()); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := drive.Main([]string{"--home", h.Dir}, envFor(&stdout, &stderr)); code != 1 {
		t.Errorf("exit code = %d, want 1 (no board: nothing is installed)", code)
	}
	if !strings.HasPrefix(stdout.String(), "worker: omp profile t12-worker; the final answer is a host tool call\n") ||
		!strings.Contains(stderr.String(), "error: board failed:") {
		t.Errorf("a runner that holds the lease goes on: stdout %q stderr %q", stdout.String(), stderr.String())
	}
	if h.LeaseHeld(drive.RunnerLease(host)) {
		t.Error("the runner kept its lease after it ended")
	}
}

func TestAUsageErrorExitsTwoBeforeTheLeaseIsTaken(t *testing.T) {
	h := recordtest.New(t)
	useHome(t, h)
	var stdout, stderr bytes.Buffer
	if code := drive.Main([]string{"--home", h.Dir, "--role-model", "reviewer"}, envFor(&stdout, &stderr)); code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "t12-runner: error: --role-model 'reviewer': expected ROLE=VALUE") {
		t.Errorf("stderr = %q", stderr.String())
	}
	host, _ := os.Hostname()
	if stdout.Len() != 0 || h.LeaseHeld(drive.RunnerLease(host)) {
		t.Errorf("a refused command line printed %q or left the runner lease held", stdout.String())
	}
}
