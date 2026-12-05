package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/orchestrator"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/roles/strategist"
)

func TestReplanPartitionAndAtomicity(t *testing.T) {
	t.Parallel()
	active := []strategist.Task{
		{ID: "t0", Title: "Split parent", Criteria: []string{"R0"}},
		{ID: "t1", Title: "Auth", Criteria: []string{"R1"}},
		{ID: "t2", Title: "API", Criteria: []string{"R2"}},
		{ID: "t3", Title: "UI", Criteria: []string{"R3"}},
	}
	events := []record.Event{
		{Lane: "t0", Type: orchestrator.EvLaneSplit},
		{Lane: "t1", Type: record.EvLaneDone},
		{Lane: "t2", Step: orchestrator.Engineer, Type: record.EvProblem},
	}

	merged, unfinished := partitionReplanTasks(events, active)
	if len(merged) != 1 || merged[0].ID != "t1" {
		t.Fatalf("merged = %+v, want [t1] (excluding split parent t0)", merged)
	}
	if len(unfinished) != 2 || unfinished[0].ID != "t2" || unfinished[1].ID != "t3" {
		t.Fatalf("unfinished = %+v, want [t2, t3] (excluding split parent t0)", unfinished)
	}

	// 1. All lanes already merged returns conflict error without calling planner.
	called := false
	_, err := replanWith(active, nil, 4, func([]strategist.Task, int) ([]strategist.Task, error) {
		called = true
		return nil, nil
	}, func([]string, []strategist.Task) error {
		called = true
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "all lanes are already merged") || called {
		t.Fatalf("all-merged: err=%v called=%v", err, called)
	}

	// 2. Planner failure never commits supersede events.
	committed := false
	_, err = replanWith(merged, unfinished, 4, func([]strategist.Task, int) ([]strategist.Task, error) {
		return nil, errors.New("model timeout")
	}, func([]string, []strategist.Task) error {
		committed = true
		return nil
	})
	if err == nil || committed {
		t.Fatalf("planner-fail: err=%v committed=%v, want error and committed=false", err, committed)
	}

	// 3. Planner success passes completed=[t1], startID=4, and commits superseded=[t2,t3] + planned=[t4].
	var gotSuperseded []string
	var gotPlanned []strategist.Task
	out, err := replanWith(merged, unfinished, 4, func(comp []strategist.Task, startID int) ([]strategist.Task, error) {
		if len(comp) != 1 || comp[0].ID != "t1" || startID != 4 {
			t.Fatalf("planFn got comp=%+v startID=%d", comp, startID)
		}
		return []strategist.Task{{ID: "t4", Title: "Combined API+UI", Criteria: []string{"R2", "R3"}}}, nil
	}, func(sup []string, planned []strategist.Task) error {
		gotSuperseded = sup
		gotPlanned = planned
		return nil
	})
	if err != nil {
		t.Fatalf("replanWith success failed: %v", err)
	}
	if len(out) != 1 || out[0].ID != "t4" || len(gotSuperseded) != 2 || gotSuperseded[0] != "t2" || gotSuperseded[1] != "t3" || len(gotPlanned) != 1 {
		t.Fatalf("unexpected commit: out=%+v sup=%v planned=%+v", out, gotSuperseded, gotPlanned)
	}
}
