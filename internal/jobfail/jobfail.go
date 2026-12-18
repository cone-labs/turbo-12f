package jobfail

import (
	"cmp"
	"errors"
	"os/exec"
	"slices"
	"strings"

	"github.com/cone-labs/turbo-12f/internal/orchestrator"
)

const (
	WorkerStartedPrefix    = "Worker started:"
	CredentialsReadyPrefix = "Credentials ready for "
)

const maxMessageRunes = 400

// IsOutcome reports whether err is t12 ending because a part is blocked or waiting for a person, which the
// conversation records and is not a failed job.
func IsOutcome(err error) bool {
	var exit *exec.ExitError
	return errors.As(err, &exit) && exit.ExitCode() == orchestrator.ExitOutcome
}

// FailureMessage is what a person sees for a job that ended in err: stderr's panic line or last line, else the
// panic line or last meaningful line of the job's output when err says nothing but an exit status, else err.
func FailureMessage(stderr string, lines []string, err error) string {
	if IsOutcome(err) {
		return err.Error()
	}
	msg := strings.TrimSpace(stderr)
	if msg == "" && len(lines) > 0 && (err == nil || isBareExitStatus(err.Error())) {
		if line := outputLine(lines); line != "" {
			return line
		}
	}
	if msg == "" {
		if err != nil {
			return strings.TrimSpace(err.Error())
		}
		return ""
	}
	for line := range strings.SplitSeq(msg, "\n") {
		if trimmed := strings.TrimSpace(line); strings.HasPrefix(trimmed, "panic:") {
			return truncate(trimmed)
		}
	}
	if i := strings.LastIndex(msg, "\n"); i >= 0 && len(msg) > maxMessageRunes {
		msg = strings.TrimSpace(msg[i+1:])
	}
	if err != nil {
		return cmp.Or(msg, err.Error())
	}
	return msg
}

func outputLine(lines []string) string {
	for _, raw := range lines {
		if trimmed := strings.TrimSpace(raw); strings.HasPrefix(trimmed, "panic:") {
			return truncate(trimmed)
		}
	}
	for _, line := range slices.Backward(lines) {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, WorkerStartedPrefix) || strings.HasPrefix(trimmed, CredentialsReadyPrefix) {
			continue
		}
		return truncate(trimmed)
	}
	return ""
}

func isBareExitStatus(msg string) bool {
	rest, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(msg)), "exit status ")
	if !ok || rest == "" {
		return false
	}
	for _, r := range rest {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func truncate(s string) string {
	if len(s) <= maxMessageRunes {
		return s
	}
	r := []rune(s)
	if len(r) <= maxMessageRunes {
		return s
	}
	return string(r[:maxMessageRunes])
}
