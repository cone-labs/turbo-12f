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

func TestStatusTrackerStaysDoneWhenTheTestSitePublishStartsALanelessStep(t *testing.T) {
	tr := NewStatusTracker("r-1", false)
	tr.Step(Event{Type: evTaskAdded, Lane: "t1"})
	tr.Step(Event{Type: EvReleasePR})
	tr.Step(Event{Type: EvLaneDone, Lane: "t1"})
	tr.Step(Event{Type: EvStepStarted, Step: "deploy-dry-run"})
	if tr.Status.State != "done: release PR open" {
		t.Fatalf("state = %q, want a finished build to stay done", tr.Status.State)
	}
	tr.Step(Event{Type: EvStepStarted, Lane: "t2", Step: "plan"})
	if tr.Status.State != "building" {
		t.Fatalf("state = %q, want a new lane to build again", tr.Status.State)
	}
}
