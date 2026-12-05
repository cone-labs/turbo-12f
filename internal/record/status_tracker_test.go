package record

import "testing"

func TestStatusTrackerClosesSupersededLanes(t *testing.T) {
	tr := NewStatusTracker("r-1", false)
	tr.Step(Event{Type: evTaskAdded, Lane: "t1"})
	tr.Step(Event{Type: evTaskAdded, Lane: "t2"})
	tr.Step(Event{Type: EvLaneDone, Lane: "t1"})
	tr.Step(Event{Type: evLaneSuperseded, Lane: "t2"})
	tr.Step(Event{Type: evTaskAdded, Lane: "t3"})
	tr.Step(Event{Type: EvLaneDone, Lane: "t3"})
	if tr.Status.State != "done: on staging" {
		t.Fatalf("state = %q, want %q", tr.Status.State, "done: on staging")
	}
}
