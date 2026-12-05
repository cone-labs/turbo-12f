package orchestrator

import (
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/record"
)

func TestNextTaskNumberAndSupersedeFilter(t *testing.T) {
	t.Parallel()
	events := []record.Event{
		{Lane: "t1", Type: EvTaskAdded, Detail: map[string]any{"id": "t1", "title": "Merged"}},
		{Lane: "t1", Type: record.EvLaneDone},
		{Lane: "t2", Type: EvTaskAdded, Detail: map[string]any{"id": "t2", "title": "Old A"}},
		{Lane: "t3", Type: EvTaskAdded, Detail: map[string]any{"id": "t3", "title": "Old B"}},
		{Lane: "t2", Step: Engineer, Type: record.EvProblem, Detail: map[string]any{"reason": "stuck"}},
		{Lane: "t2", Type: EvLaneSuperseded, Detail: map[string]any{"reason": "re-plan", "by": "ada@example.com"}},
		{Lane: "t3", Type: EvLaneSuperseded, Detail: map[string]any{"reason": "re-plan", "by": "ada@example.com"}},
		{Lane: "t4", Type: EvTaskAdded, Detail: map[string]any{"id": "t4", "title": "New A"}},
		{Lane: "t5", Type: EvTaskAdded, Detail: map[string]any{"id": "t5", "title": "New B"}},
		{Lane: "t4", Type: EvLaneSuperseded, Detail: map[string]any{"reason": "re-plan 2", "by": "ada@example.com"}},
		{Lane: "t5", Type: EvLaneSuperseded, Detail: map[string]any{"reason": "re-plan 2", "by": "ada@example.com"}},
	}

	if got := nextTaskNumberFrom(events); got != 6 {
		t.Fatalf("nextTaskNumberFrom = %d, want 6", got)
	}

	tasks, err := tasksFrom(events)
	if err != nil {
		t.Fatalf("tasksFrom: %v", err)
	}
	if len(tasks) != 1 || tasks[0].ID != "t1" {
		t.Fatalf("tasksFrom = %+v, want only [t1]", tasks)
	}

	paused := pausedFrom(events)
	if len(paused) != 0 {
		t.Fatalf("pausedFrom = %+v, want empty after t2 superseded", paused)
	}
}
