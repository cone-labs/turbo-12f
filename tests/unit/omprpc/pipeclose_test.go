package omprpc_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/cone-labs/turbo-12f/internal/omprpc"
)

func TestClosingAWorkerEndsItsReadersEvenWhenADetachedGrandchildHoldsThePipes(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	detached := filepath.Join(dir, "detached")
	script := "setsid sh -c 'echo $$ > \"$0.tmp\"; mv \"$0.tmp\" \"$0\"; exec sleep 3' \"" + detached + "\" & while [ ! -e \"" + detached + "\" ]; do sleep 0.01; done; echo started; exit 0"
	t.Cleanup(func() { killRecordedPID(detached) })
	w, err := omprpc.StartWorkerProcess(omprpc.Spec{
		Argv:       []string{"sh", "-c", script},
		Timeout:    time.Minute,
		Transcript: filepath.Join(dir, "t.jsonl"),
	}, "probe")
	if err != nil {
		t.Fatal(err)
	}
	if line, ok := <-w.Lines; !ok || line != "started\n" {
		t.Fatalf("first line = %q, ok=%v", line, ok)
	}
	w.Close()

	began := time.Now()
	for range w.Lines {
	}
	if d := time.Since(began); d > time.Second {
		t.Errorf("the stdout reader ended %s after Close, it is held open by the detached grandchild", d)
	}
	began = time.Now()
	w.WaitStderr(2 * time.Second)
	if d := time.Since(began); d > time.Second {
		t.Errorf("the stderr reader ended %s after Close, it is held open by the detached grandchild", d)
	}
}

func killRecordedPID(path string) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	if pid, err := strconv.Atoi(strings.TrimSpace(string(raw))); err == nil && pid > 1 {
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
}
