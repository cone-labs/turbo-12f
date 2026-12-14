package safego_test

import (
	"bytes"
	"strings"
	"sync"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/safego"
)

func TestRunSwallowsAPanicAndLogsItsNameValueAndStack(t *testing.T) {
	var log bytes.Buffer
	safego.Run(&log, "board sync", func() { panic("corrupt record") })
	out := log.String()
	if !strings.Contains(out, "board sync: panic: corrupt record") {
		t.Fatalf("log = %q, want the name and the panic value", out)
	}
	if !strings.Contains(out, "safego_test.go") {
		t.Fatalf("log = %q, want a stack trace of the panic", out)
	}
}

func TestRunWithoutALogSurvivesAPanic(t *testing.T) {
	safego.Run(nil, "quiet", func() { panic("boom") })
}

func TestRunLeavesACleanFunctionSilent(t *testing.T) {
	var log bytes.Buffer
	ran := false
	safego.Run(&log, "ok", func() { ran = true })
	if !ran || log.Len() != 0 {
		t.Fatalf("ran=%v log=%q, want the function run and nothing logged", ran, log.String())
	}
}

func TestGoRunsInTheBackgroundAndSurvivesAPanic(t *testing.T) {
	logged := make(chan string, 1)
	safego.Go(writerFunc(func(p []byte) { logged <- string(p) }), "mail", func() { panic("smtp exploded") })
	if out := <-logged; !strings.Contains(out, "mail: panic: smtp exploded") {
		t.Fatalf("log = %q", out)
	}
}

func TestGoErrStoresThePanicInTheCallersSlotAndWaitReturns(t *testing.T) {
	var (
		wg   sync.WaitGroup
		errs [3]error
		got  string
	)
	safego.GoErr(&wg, &errs[0], "events", func() { panic("bad event") })
	safego.GoErr(&wg, &errs[1], "meta", func() { got = "read" })
	safego.GoErr(&wg, &errs[2], "nil map", func() {
		var m map[string]int
		m["x"] = 1
	})
	wg.Wait()
	if errs[0] == nil || errs[0].Error() != "events: panic: bad event" {
		t.Fatalf("errs[0] = %v", errs[0])
	}
	if errs[1] != nil || got != "read" {
		t.Fatalf("errs[1] = %v got = %q, want the clean slot untouched", errs[1], got)
	}
	if errs[2] == nil || !strings.HasPrefix(errs[2].Error(), "nil map: panic: ") {
		t.Fatalf("errs[2] = %v", errs[2])
	}
}

type writerFunc func([]byte)

func (f writerFunc) Write(p []byte) (int, error) {
	f(p)
	return len(p), nil
}
