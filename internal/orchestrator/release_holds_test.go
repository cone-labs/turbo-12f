package orchestrator

import (
	"context"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/record/recordtest"
	"github.com/cone-labs/turbo-12f/internal/roles/strategist"
)

func TestReleaseWaitsWhileALaneIsPausedAsAProblem(t *testing.T) {
	home := recordtest.New(t)
	if _, err := home.Create("r-hold", map[string]any{"title": "release hold"}); err != nil {
		t.Fatal(err)
	}
	rules, err := strategist.BaseRules()
	if err != nil {
		t.Fatal(err)
	}
	tasks := []strategist.Task{
		{ID: "t1", Type: "feature", Title: "merges", Criteria: []string{"R1"}},
		{ID: "t2", Type: "feature", Title: "never passes", Criteria: []string{"R2"}},
	}
	var releases atomic.Int32
	t2Passes := atomic.Bool{}
	steps := map[string]StepFunc{}
	for _, name := range append(slices.Clone(Team.Steps), Release) {
		stepName := name
		steps[stepName] = func(c Ctx) (Outcome, error) {
			if stepName == Release {
				releases.Add(1)
			}
			if stepName == Engineer && c.Lane == "t2" && !t2Passes.Load() {
				return Outcome{Verdict: record.Fail, Findings: []record.Finding{{ID: "f1", Severity: record.Blocking, Message: "still broken"}}}, nil
			}
			return Outcome{Verdict: record.Pass}, nil
		}
	}
	cfg := Config{Home: home, Request: "r-hold", Repo: testGitRepo(t), Staging: "staging", FixAttempts: 1, Tokens: 2, Tasks: tasks, Rules: rules}

	if err := Run(context.Background(), cfg, steps); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if n := releases.Load(); n != 0 {
		t.Fatalf("the release step ran %d time(s) while t2 was paused and not merged", n)
	}
	paused, err := Paused(home, "r-hold")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := paused["t2"]; !ok {
		t.Fatalf("t2 should be paused as a Problem, paused = %v", paused)
	}

	t2Passes.Store(true)
	if err := AnswerLane(home, "r-hold", "t2", "try it this way", "ada@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := Run(context.Background(), cfg, steps); err != nil {
		t.Fatalf("Run after the answer: %v", err)
	}
	if n := releases.Load(); n != 1 {
		t.Fatalf("the release step ran %d time(s) after every lane merged, want 1", n)
	}
}
