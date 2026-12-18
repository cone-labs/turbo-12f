package tdd

import (
	"context"
	"errors"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/model"
)

type countingHost struct {
	tiers, lints int
	afterTier    func()
}

func (h *countingHost) RunTier(string, string, []string, string) (Outcome, error) {
	h.tiers++
	if h.afterTier != nil {
		h.afterTier()
	}
	return Outcome{}, nil
}

func (h *countingHost) RunLint(string, []string, string) (Outcome, error) {
	h.lints++
	return Outcome{}, nil
}

func (h *countingHost) Save(string, map[string]any) error { return nil }

func TestChecksStopBetweenTiersWhenTheEnginesContextIsCancelled(t *testing.T) {
	errLost := errors.New("lease lost")
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	host := &countingHost{afterTier: func() { cancel(errLost) }}
	rec := map[string]any{
		"tiers":        map[string]any{"unit": map[string]any{"command": []any{"t"}}, "e2e": map[string]any{"command": []any{"e"}}},
		"lint_command": []any{"lint"},
	}
	e := Engine{Ctx: ctx, Run: model.Run{"budgets": map[string]any{}}, Host: host, Lane: rec}
	_, _, err := e.runChecks(e.lane(), "abc", "final", "e2e")
	if !errors.Is(err, errLost) {
		t.Fatalf("runChecks = %v, want the cancellation cause", err)
	}
	if host.tiers != 1 || host.lints != 0 {
		t.Fatalf("ran %d tier(s) and %d lint(s) after the context was cancelled, want 1 and 0", host.tiers, host.lints)
	}
}

func TestChecksRunEveryTierWhenTheEngineHasNoContext(t *testing.T) {
	host := &countingHost{}
	rec := map[string]any{
		"tiers":        map[string]any{"unit": map[string]any{"command": []any{"t"}}, "e2e": map[string]any{"command": []any{"e"}}},
		"lint_command": []any{"lint"},
	}
	e := Engine{Run: model.Run{"budgets": map[string]any{}}, Host: host, Lane: rec}
	if _, _, err := e.runChecks(e.lane(), "abc", "final", "e2e"); err != nil {
		t.Fatal(err)
	}
	if host.tiers != 2 || host.lints != 1 {
		t.Fatalf("ran %d tier(s) and %d lint(s), want 2 and 1", host.tiers, host.lints)
	}
}
