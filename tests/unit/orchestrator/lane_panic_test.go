package orchestrator_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cone-labs/turbo-12f/internal/gitio"
	"github.com/cone-labs/turbo-12f/internal/orchestrator"
	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/roles/strategist"
)

func parkedEvent(t *testing.T, home record.Home, lane string) record.Event {
	t.Helper()
	var found []record.Event
	for _, e := range eventsOf(t, home, orchestrator.EvParked) {
		if e.Lane == lane {
			found = append(found, e)
		}
	}
	if len(found) != 1 {
		t.Fatalf("lane %s has %d lane-parked events, want 1", lane, len(found))
	}
	return found[0]
}

func TestAPanickingLaneParksWhileTheOtherLaneFinishes(t *testing.T) {
	cfg, home := setup(t,
		strategist.Task{ID: "a", Type: "feature", Criteria: []string{"R1"}},
		strategist.Task{ID: "b", Type: "feature", Criteria: []string{"R2"}})
	s := &script{}
	steps := s.steps()
	engineer := steps[orchestrator.Engineer]
	steps[orchestrator.Engineer] = func(c orchestrator.Ctx) (orchestrator.Outcome, error) {
		if c.Lane == "a" {
			panic("engineer exploded")
		}
		return engineer(c)
	}
	err := orchestrator.Run(context.Background(), cfg, steps)
	if !errors.Is(err, orchestrator.ErrWaiting) {
		t.Fatalf("want waiting, got %v", err)
	}
	if !slices.Contains(s.calls, "b/merge") || slices.Contains(s.calls, "release/release") {
		t.Fatalf("calls %v: b merges, the release waits for the parked lane", s.calls)
	}
	e := parkedEvent(t, home, "a")
	if e.Step != orchestrator.Engineer {
		t.Errorf("parked at step %q, want the step the lane was in", e.Step)
	}
	if got, _ := e.Detail["panic"].(string); got != "engineer exploded" {
		t.Errorf("panic detail %q", got)
	}
	if got, _ := e.Detail["waiting_for"].(string); !strings.Contains(got, "a") || !strings.Contains(got, "engineer exploded") {
		t.Errorf("waiting_for %q does not name the lane and the panic", got)
	}
	if stack, _ := e.Detail["stack"].(string); stack == "" || len(stack) > 4096 {
		t.Errorf("stack has %d bytes, want 1..4096", len(stack))
	}
}

func TestALanePanickingAgainAfterARestartParksAgain(t *testing.T) {
	cfg, home := setup(t)
	runs := 0
	s := &script{}
	steps := s.steps()
	steps[orchestrator.QA] = func(orchestrator.Ctx) (orchestrator.Outcome, error) {
		runs++
		panic("qa exploded")
	}
	for i := 1; i <= 2; i++ {
		if err := orchestrator.Run(context.Background(), cfg, steps); !errors.Is(err, orchestrator.ErrWaiting) {
			t.Fatalf("run %d: want waiting, got %v", i, err)
		}
		if runs != i {
			t.Fatalf("after run %d the step ran %d times: a panic is never retried inside a run", i, runs)
		}
	}
	if n := len(eventsOf(t, home, orchestrator.EvParked)); n != 2 {
		t.Errorf("%d lane-parked events, want one per run", n)
	}
}

func TestAPanickingLaneGivesItsAgentSlotBackSoTheOtherLaneRuns(t *testing.T) {
	cfg, _ := setup(t,
		strategist.Task{ID: "a", Type: "feature", Criteria: []string{"R1"}},
		strategist.Task{ID: "b", Type: "feature", Criteria: []string{"R2"}})
	cfg.Capacity = orchestrator.Capacity{AgentSlots: 1, CheckSlots: 3}
	otherWaits, panicked := make(chan struct{}, 8), make(chan struct{})
	cfg.OnSlot = func(st orchestrator.SlotState) {
		if st.Event == "waiting" {
			select {
			case otherWaits <- struct{}{}:
			default:
			}
		}
	}
	s := &script{}
	steps := s.steps()
	analyze := steps[orchestrator.Analyze]
	steps[orchestrator.Analyze] = func(c orchestrator.Ctx) (orchestrator.Outcome, error) {
		if c.Lane == "a" {
			close(panicked)
			panic("analyze exploded")
		}
		select {
		case <-otherWaits:
		case <-panicked:
		}
		return analyze(c)
	}
	done := make(chan error, 1)
	go func() { done <- orchestrator.Run(context.Background(), cfg, steps) }()
	select {
	case err := <-done:
		if !errors.Is(err, orchestrator.ErrWaiting) {
			t.Fatalf("want waiting, got %v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the run hangs: the panicking lane kept the only agent slot")
	}
	if !slices.Contains(s.calls, "b/merge") {
		t.Fatalf("calls %v: b should have run on the slot a gave back", s.calls)
	}
}

type panickingWorktree struct {
	gitio.Git
	opened *atomic.Int32
}

func (p panickingWorktree) AddWorktree(dir, path, branch, base string) error {
	if p.opened.Add(1) == 1 {
		panic("worktree exploded")
	}
	return p.Git.AddWorktree(dir, path, branch, base)
}

func TestAPanicWhileOpeningALaneDoesNotLockTheOtherLanesOut(t *testing.T) {
	cfg, home := setup(t,
		strategist.Task{ID: "a", Type: "feature", Criteria: []string{"R1"}},
		strategist.Task{ID: "b", Type: "feature", Criteria: []string{"R2"}})
	real := gitio.Exec
	gitio.Exec = panickingWorktree{Git: real, opened: &atomic.Int32{}}
	t.Cleanup(func() { gitio.Exec = real })
	s := &script{}
	done := make(chan error, 1)
	go func() { done <- orchestrator.Run(context.Background(), cfg, s.steps()) }()
	select {
	case err := <-done:
		if !errors.Is(err, orchestrator.ErrWaiting) {
			t.Fatalf("want waiting, got %v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the run hangs: the lane that panicked while opening kept the open lock")
	}
	parked := eventsOf(t, home, orchestrator.EvParked)
	if len(parked) != 1 {
		t.Fatalf("%d lane-parked events, want 1", len(parked))
	}
	other := map[string]string{"a": "b", "b": "a"}[parked[0].Lane]
	if !slices.Contains(s.calls, other+"/merge") {
		t.Fatalf("calls %v: lane %s should have opened and merged", s.calls, other)
	}
	if got, _ := parked[0].Detail["panic"].(string); got != "worktree exploded" {
		t.Errorf("panic detail %q", got)
	}
}
