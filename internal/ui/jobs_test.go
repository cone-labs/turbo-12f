package ui

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/cone-labs/turbo-12f/internal/jobfail"
)

func TestStoppedFailedJobRetainsBoundedFailureLines(t *testing.T) {
	t.Parallel()
	id := "r-fail-logs"

	longLines := make([]string, 0, 60)
	for i := 1; i <= 60; i++ {
		longLines = append(longLines, "line "+strings.Repeat("a", 270)+" #"+string(rune('0'+i%10)))
	}
	s := &Server{Cloud: jobsCloud{jobs: map[string]CloudJobStatus{
		id: {
			Action:    "confirm",
			Running:   false,
			Failed:    "exit status 1",
			StartedAt: 100,
			Lines:     longLines,
		},
	}}}

	if act := s.liveActivityOf(id); act != nil {
		t.Fatalf("liveActivityOf() for stopped job = %+v, want nil", act)
	}
	jv := s.jobViewOf(id)
	if jv.Failed != "exit status 1" {
		t.Fatalf("jobViewOf().Failed = %q, want exit status 1", jv.Failed)
	}
	if len(jv.FailedLines) != maxFailedLines {
		t.Fatalf("len(jobViewOf().FailedLines) = %d, want %d", len(jv.FailedLines), maxFailedLines)
	}
	for _, line := range jv.FailedLines {
		if len(line) > 256 {
			t.Fatalf("failure line exceeded 256 bytes: %d", len(line))
		}
	}

	s.Cloud = jobsCloud{jobs: map[string]CloudJobStatus{
		id: {Action: "ask", Running: false, Failed: "exit status 1", StartedAt: 101},
	}}
	jvEmpty := s.jobViewOf(id)
	if jvEmpty.Failed != "exit status 1" || jvEmpty.FailedLines != nil {
		t.Fatalf("empty failed jobView = %+v, want Failed='exit status 1' and nil FailedLines", jvEmpty)
	}
}

func TestLiveBufferFlushesPartialLineAndExtractsStdoutFailure(t *testing.T) {
	t.Parallel()
	buf := newLiveBuffer(10)
	_, _ = buf.Write([]byte("step 1\nfatal: missing token without newline"))
	lines, _ := buf.snapshot()
	if len(lines) != 2 || lines[1] != "fatal: missing token without newline" {
		t.Fatalf("snapshot() = %+v, want partial line included", lines)
	}
	if got := jobfail.FailureMessage("", lines, errors.New("exit status 1")); got != "fatal: missing token without newline" {
		t.Fatalf("jobfail.FailureMessage() = %q, want last meaningful stdout line", got)
	}
	if got := jobfail.FailureMessage("", lines, errors.New("signal: killed")); got != "signal: killed" {
		t.Fatalf("jobfail.FailureMessage(non-bare err) = %q, want %q", got, "signal: killed")
	}

	utf8Line := "error: " + strings.Repeat("é", 260)
	buf2 := newLiveBuffer(10)
	_, _ = buf2.Write([]byte(utf8Line))
	snap, _ := buf2.snapshot()
	if len(snap) != 1 || !utf8.ValidString(snap[0]) || len([]rune(snap[0])) != 256 {
		t.Fatalf("snapshot UTF-8 truncation = %q (valid=%v, runes=%d)", snap[0], utf8.ValidString(snap[0]), len([]rune(snap[0])))
	}
	tailed := tailLines([]string{utf8Line}, 10)
	if len(tailed) != 1 || !utf8.ValidString(tailed[0]) || len([]rune(tailed[0])) != 256 {
		t.Fatalf("tailLines UTF-8 truncation = %q (valid=%v, runes=%d)", tailed[0], utf8.ValidString(tailed[0]), len([]rune(tailed[0])))
	}
}
