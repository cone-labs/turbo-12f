package release

import (
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/orchestrator"
	"github.com/huyle-gradion/turbo-12f/internal/record"
)

func TestAllPartsMergedSkipsSupersededLanes(t *testing.T) {
	t.Parallel()
	merged := func(lane string) record.Event {
		return record.Event{Lane: lane, Step: orchestrator.Merge, Type: record.EvStepDone, Detail: map[string]any{"by": "orchestrator"}}
	}

	// Top-level lane t2 superseded and replaced by t3; both t1 and t3 merged.
	events := []record.Event{
		{Lane: "t1", Type: orchestrator.EvTaskAdded, Detail: map[string]any{"id": "t1"}},
		merged("t1"),
		{Lane: "t2", Type: orchestrator.EvTaskAdded, Detail: map[string]any{"id": "t2"}},
		{Lane: "t2", Type: orchestrator.EvLaneSuperseded},
		{Lane: "t3", Type: orchestrator.EvTaskAdded, Detail: map[string]any{"id": "t3"}},
	}
	if allPartsMerged(events) {
		t.Fatal("allPartsMerged = true while replacement lane t3 is still unmerged")
	}
	events = append(events, merged("t3"))
	if !allPartsMerged(events) {
		t.Fatal("allPartsMerged = false after merged t1 + superseded t2 + merged replacement t3")
	}

	// Split parent t1 whose unfinished child t1-2 was superseded and replaced by t2.
	splitEvents := []record.Event{
		{Lane: "t1", Type: orchestrator.EvTaskAdded, Detail: map[string]any{"id": "t1"}},
		{Lane: "t1", Type: orchestrator.EvLaneSplit},
		{Lane: "t1-1", Type: orchestrator.EvTaskAdded, Detail: map[string]any{"id": "t1-1", "parent": "t1"}},
		merged("t1-1"),
		{Lane: "t1-2", Type: orchestrator.EvTaskAdded, Detail: map[string]any{"id": "t1-2", "parent": "t1"}},
		{Lane: "t1-2", Type: orchestrator.EvLaneSuperseded},
		{Lane: "t2", Type: orchestrator.EvTaskAdded, Detail: map[string]any{"id": "t2"}},
		merged("t2"),
	}
	if !allPartsMerged(splitEvents) {
		t.Fatal("allPartsMerged = false after split child t1-2 superseded and replacement t2 merged")
	}
}
