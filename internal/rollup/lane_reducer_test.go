package rollup

import (
	"testing"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/mergepolicy"
	"github.com/huyle-gradion/turbo-12f/internal/metrics"
	"github.com/huyle-gradion/turbo-12f/internal/orchestrator"
	"github.com/huyle-gradion/turbo-12f/internal/record"
)

type laneRow struct {
	typ, step string
	ts        float64
	by        string
}

func laneLog(rows ...laneRow) []record.Event {
	events := []record.Event{
		{Type: orchestrator.EvFlowChosen, Detail: map[string]any{"flow": "team"}},
		{Type: orchestrator.EvTaskAdded, Lane: "t1", Detail: map[string]any{"title": "Part"}},
	}
	for _, r := range rows {
		e := record.Event{Type: r.typ, Lane: "t1", Step: r.step, TS: r.ts}
		if r.by != "" {
			e.Detail = map[string]any{"by": r.by}
		}
		events = append(events, e)
	}
	for i := range events {
		events[i].Seq = i + 1
	}
	return events
}

func runningSpans(events []record.Event, now float64) []metrics.TimelineSpan {
	page := WithRunningSpans(metrics.TimelinePage{Spans: []metrics.TimelineSpan{}}, events, time.Unix(int64(now), 0))
	var out []metrics.TimelineSpan
	for _, s := range page.Spans {
		if s.EndMs == nil {
			out = append(out, s)
		}
	}
	return out
}

func TestRunningSpanStartsWhenTheAgentCouldStart(t *testing.T) {
	events := laneLog(
		laneRow{record.EvStepStarted, "engineer", 1000, ""},
		laneRow{record.EvStepStarted, "install-deps", 1001, ""},
		laneRow{record.EvStepDone, "install-deps", 1023, ""},
	)
	got := runningSpans(events, 1060)
	if len(got) != 1 || got[0].Role != "engineer" {
		t.Fatalf("running spans %+v", got)
	}
	if got[0].StartMs != 1023_000 {
		t.Fatalf("running span starts at %d, want the end of the install at 1023000", got[0].StartMs)
	}
}

func TestRunningSpanOfAStepWithoutInstallStartsAtTheStep(t *testing.T) {
	events := laneLog(
		laneRow{record.EvStepStarted, "install-deps", 1001, ""},
		laneRow{record.EvStepDone, "install-deps", 1023, ""},
		laneRow{record.EvStepStarted, "qa", 1200, ""},
	)
	got := runningSpans(events, 1210)
	if len(got) != 1 || got[0].Role != "code-review" || got[0].StartMs != 1200_000 {
		t.Fatalf("running spans %+v", got)
	}
}

func TestApprovingParkedStepReturnsItToRunning(t *testing.T) {
	for _, step := range []string{orchestrator.Engineer, orchestrator.DeployDryRun} {
		events := laneLog(
			laneRow{record.EvStepStarted, step, 1000, ""},
			laneRow{orchestrator.EvParked, step, 1010, ""},
			laneRow{mergepolicy.EvApproval, step, 1020, ""},
		)
		lr := reduceLanes(events)
		got := lr.grid("t1", []string{step})
		if len(got) != 1 || got[0] != ".." {
			t.Fatalf("step %q after approval: grid = %v, want [..]", step, got)
		}
	}
}

func TestSupersededLaneIsExcludedFromActiveTasksAndClearsRunning(t *testing.T) {
	events := []record.Event{
		{Lane: "t1", Type: orchestrator.EvTaskAdded, Detail: map[string]any{"id": "t1", "title": "Merged"}},
		{Lane: "t1", Step: orchestrator.Merge, Type: record.EvLaneDone, TS: 1000},
		{Lane: "t2", Type: orchestrator.EvTaskAdded, Detail: map[string]any{"id": "t2", "title": "Stuck"}},
		{Lane: "t2", Step: orchestrator.Engineer, Type: record.EvProblem, Detail: map[string]any{"reason": "blocked"}, TS: 1010},
		{Lane: "t2", Type: orchestrator.EvLaneSuperseded, Detail: map[string]any{"reason": "re-plan", "by": "ada@example.com"}, TS: 1020},
		{Lane: "t3", Type: orchestrator.EvTaskAdded, Detail: map[string]any{"id": "t3", "title": "Replacement"}},
	}
	lr := reduceLanes(events)
	tasks := lr.tasks()
	if len(tasks) != 2 || tasks[0].Lane != "t1" || tasks[1].Lane != "t3" {
		t.Fatalf("tasks = %+v, want [t1, t3]", tasks)
	}
	flow := (data{events: events}).flowLanes(false)
	if len(flow) != 2 || flow[0].ID != "t1" || flow[1].ID != "t3" {
		t.Fatalf("flowLanes = %+v, want [t1, t3]", flow)
	}
}
