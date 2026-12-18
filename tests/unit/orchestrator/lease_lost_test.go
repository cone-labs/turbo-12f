package orchestrator_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/db"
	"github.com/cone-labs/turbo-12f/internal/orchestrator"
	"github.com/cone-labs/turbo-12f/internal/record"
)

func TestARunStopsAtTheNextStepWhenItsContextIsCancelled(t *testing.T) {
	cfg, home := setup(t)
	errLost := errors.New("lease lost")
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	s := &script{}
	steps := s.steps()
	engineer := steps[orchestrator.Engineer]
	steps[orchestrator.Engineer] = func(c orchestrator.Ctx) (orchestrator.Outcome, error) {
		out, err := engineer(c)
		cancel(errLost)
		return out, err
	}
	err := orchestrator.Run(ctx, cfg, steps)
	if !errors.Is(err, errLost) {
		t.Fatalf("Run = %v, want the cancellation cause", err)
	}
	if got := s.calls[len(s.calls)-1]; got != "t1/engineer" {
		t.Fatalf("a step started after the context was cancelled: %v", s.calls)
	}
	events, evErr := home.Events("r-1")
	if evErr != nil {
		t.Fatal(evErr)
	}
	for _, e := range events {
		if e.Type == record.EvRequestBlocked || e.Type == record.EvMerged {
			t.Fatalf("cancelling the run wrote %s", e.Type)
		}
	}
}

func TestAStepThatFailsBecauseTheLeaseWasLostIsNotRetriedOrBlocked(t *testing.T) {
	cfg, home := setup(t)
	cfg.StepRetries = 2
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	s := &script{}
	steps := s.steps()
	steps[orchestrator.Engineer] = func(orchestrator.Ctx) (orchestrator.Outcome, error) {
		cancel(db.ErrLeaseLost)
		return orchestrator.Outcome{}, context.Cause(ctx)
	}
	err := orchestrator.Run(ctx, cfg, steps)
	if !errors.Is(err, db.ErrLeaseLost) {
		t.Fatalf("Run = %v, want ErrLeaseLost", err)
	}
	events, evErr := home.Events("r-1")
	if evErr != nil {
		t.Fatal(evErr)
	}
	for _, e := range events {
		switch e.Type {
		case orchestrator.EvRetried, record.EvRequestBlocked, record.EvProblem:
			t.Fatalf("a process that lost its lock wrote %s", e.Type)
		}
	}
}
