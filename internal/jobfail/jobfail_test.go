package jobfail_test

import (
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/cone-labs/turbo-12f/internal/jobfail"
	"github.com/cone-labs/turbo-12f/internal/orchestrator"
)

func exit(code int) error { return exec.Command("sh", "-c", "exit "+strconv.Itoa(code)).Run() }

func TestOnlyARunThatEndedAsAFactoryOutcomeIsNotAFailedJob(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		want bool
	}{
		"blocked or waiting":       {exit(orchestrator.ExitOutcome), true},
		"blocked, then wrapped":    {fmt.Errorf("run: %w", exit(orchestrator.ExitOutcome)), true},
		"an error of the command":  {exit(1), false},
		"a usage error":            {exit(2), false},
		"killed by a signal":       {exit(137), false},
		"the database is down":     {errors.New("database: connection refused"), false},
		"authentication is absent": {errors.New("GitHub authentication is missing"), false},
		"no error":                 {nil, false},
	} {
		if got := jobfail.IsOutcome(tc.err); got != tc.want {
			t.Errorf("%s: IsOutcome(%v) = %t, want %t", name, tc.err, got, tc.want)
		}
	}
}

func TestFailureMessageOfAnErrorWithATrailingNewlineIsTrimmed(t *testing.T) {
	t.Parallel()
	err := errors.New("git fetch --all --prune: signal: killed\n")
	if got := jobfail.FailureMessage("", nil, err); got != "git fetch --all --prune: signal: killed" {
		t.Fatalf("FailureMessage = %q", got)
	}
}

func TestFailureMessageFromStderr(t *testing.T) {
	t.Parallel()
	fallback := errors.New("exit status 2")

	panicTrace := strings.Join([]string{
		"panic: runtime error: invalid memory address or nil pointer dereference",
		"[signal SIGSEGV: segmentation violation code=0x1 addr=0x20 pc=0x88f932]",
		"",
		"goroutine 1 [running]:",
		"github.com/cone-labs/turbo-12f/internal/agyrpc.(*agySession).recordToolStep(0x68f96b948, 0x68f9ae120)",
		"\t/src/factory/internal/agyrpc/run.go:167 +0x1f2",
		"github.com/cone-labs/turbo-12f/internal/cli.Main({0x68f6de1f0, 0x5, 0x5})",
		"\t/src/factory/internal/cli/cli.go:190 +0x591",
		"main.main()",
		"\t/src/factory/cmd/t12/main.go:16 +0x208",
	}, "\n")

	cases := []struct {
		name   string
		stderr string
		want   string
	}{
		{"panic stack trace surfaces panic line", panicTrace, "panic: runtime error: invalid memory address or nil pointer dereference"},
		{
			"long panic line is capped at 400 bytes",
			"panic: " + strings.Repeat("x", 450) + "\nmain.main()\n\t/src/factory/cmd/t12/main.go:16 +0x208\n",
			"panic: " + strings.Repeat("x", 393),
		},
		{"long non-panic stderr keeps trimmed last line", strings.Repeat("info: step output line\n", 20) + "  fatal: final error line  \n", "fatal: final error line"},
		{"short multi-line stderr keeps full trimmed message", "line one\nline two\n", "line one\nline two"},
		{"empty stderr falls back to err.Error", "   \n\t ", "exit status 2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := jobfail.FailureMessage(tc.stderr, nil, fallback); got != tc.want {
				t.Fatalf("FailureMessage() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFailureMessageFromTheJobsOutputWhenTheErrorIsABareExitStatus(t *testing.T) {
	t.Parallel()
	bare := errors.New("exit status 1")

	cases := []struct {
		name  string
		lines []string
		err   error
		want  string
	}{
		{
			name: "takes the last meaningful line, skipping the worker's own",
			lines: []string{
				jobfail.WorkerStartedPrefix + " confirm (run 42)",
				jobfail.CredentialsReadyPrefix + "alice@example.com",
				"running unit tests",
				"FAIL: TestCheckout expected 200, got 500",
				"",
			},
			err:  bare,
			want: "FAIL: TestCheckout expected 200, got 500",
		},
		{
			name:  "prefers a panic line over stack frames",
			lines: []string{jobfail.WorkerStartedPrefix + " ask (run 43)", "panic: runtime error: index out of range", "goroutine 1 [running]:", "main.main()"},
			err:   bare,
			want:  "panic: runtime error: index out of range",
		},
		{
			name:  "keeps the exit status when only the worker's own lines exist",
			lines: []string{jobfail.WorkerStartedPrefix + " confirm (run 44)", jobfail.CredentialsReadyPrefix + "alice@example.com"},
			err:   bare,
			want:  "exit status 1",
		},
		{name: "keeps the exit status when there is no output", err: bare, want: "exit status 1"},
		{name: "keeps an error that says more than the exit status", lines: []string{"some line"}, err: errors.New("database: connection refused"), want: "database: connection refused"},
		{name: "keeps a signal", lines: []string{"fatal: missing token without newline"}, err: errors.New("signal: killed"), want: "signal: killed"},
		{name: "reads a partial last line", lines: []string{"step 1", "fatal: missing token without newline"}, err: bare, want: "fatal: missing token without newline"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := jobfail.FailureMessage("", tc.lines, tc.err); got != tc.want {
				t.Fatalf("FailureMessage() = %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("leaves a factory outcome alone", func(t *testing.T) {
		t.Parallel()
		outcome := exit(orchestrator.ExitOutcome)
		if got := jobfail.FailureMessage("stderr noise", []string{"lane t1 waiting for review"}, outcome); got != outcome.Error() {
			t.Fatalf("FailureMessage(outcome) = %q, want %q", got, outcome.Error())
		}
	})

	t.Run("truncates multi-byte UTF-8 safely", func(t *testing.T) {
		t.Parallel()
		got := jobfail.FailureMessage("", []string{"error: " + strings.Repeat("é", 450)}, bare)
		if !utf8.ValidString(got) || len([]rune(got)) != 400 {
			t.Fatalf("got invalid or wrong-length UTF-8: valid=%v runes=%d", utf8.ValidString(got), len([]rune(got)))
		}
	})
}
