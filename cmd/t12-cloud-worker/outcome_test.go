package main

import (
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/orchestrator"
)

func TestOnlyARunThatEndedAsAFactoryOutcomeIsNotAFailedJob(t *testing.T) {
	exit := func(code int) error { return exec.Command("sh", "-c", "exit "+strconv.Itoa(code)).Run() }

	for name, tc := range map[string]struct {
		err              error
		isFactoryOutcome bool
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
		if got := isFactoryOutcome(tc.err); got != tc.isFactoryOutcome {
			t.Errorf("%s: isFactoryOutcome(%v) = %t, want %t", name, tc.err, got, tc.isFactoryOutcome)
		}
	}
}
