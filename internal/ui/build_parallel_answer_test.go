package ui

import (
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/orchestrator"
	"github.com/huyle-gradion/turbo-12f/internal/projectenv/projectenvtest"
	"github.com/huyle-gradion/turbo-12f/internal/record"
)

func TestStartBuildLaneAnswersPausedLaneWhileBuildIsBusy(t *testing.T) {
	projectenvtest.UseKey(t)
	t.Setenv("T12_SHARED_CREDENTIALS", "")
	f := newAccountFixture(t)
	f.addUser(t, "ada@example.com")
	connectAI(t, f, "ada@example.com")

	reqID := "r-parallel-1"
	if _, err := f.srv.Home.Append(reqID, record.Event{
		Lane:   "t4",
		Step:   orchestrator.Engineer,
		Type:   record.EvProblem,
		Detail: map[string]any{"reason": "waiting on person"},
	}); err != nil {
		t.Fatal(err)
	}

	// Simulate another parallel lane (t3) still running inside the active build job.
	f.srv.jobs.mu.Lock()
	f.srv.jobs.byID[runJob(reqID)] = &job{running: true}
	f.srv.jobs.mu.Unlock()

	if err := f.srv.startBuildLane("ada@example.com", reqID, "t4", "Accept the change", false); err != nil {
		t.Fatalf("startBuildLane while busy failed: %v", err)
	}

	paused, err := orchestrator.Paused(f.srv.Home, reqID)
	if err != nil {
		t.Fatal(err)
	}
	if _, stillPaused := paused["t4"]; stillPaused {
		t.Fatalf("t4 is still paused after answering while build busy: %+v", paused)
	}
	events, err := f.srv.Home.Events(reqID)
	if err != nil {
		t.Fatal(err)
	}
	last := events[len(events)-1]
	if last.Type != record.EvAnswer || last.Lane != "t4" || last.Detail["text"] != "Accept the change" {
		t.Fatalf("unexpected last event: %+v", last)
	}
}
