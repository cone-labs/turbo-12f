package orchestrator

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/record/recordtest"
	"github.com/cone-labs/turbo-12f/internal/roles/strategist"
)

func TestAStuckReleaseFixLaneClosesWhenTheReleaseNoLongerShowsItsFinding(t *testing.T) {
	for _, tc := range []struct {
		name         string
		clears       bool
		wantReleases int32
	}{{"the finding is gone", true, 1}, {"the finding still shows", false, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			home := recordtest.New(t)
			if _, err := home.Create("r-fix", map[string]any{"title": "fix lane"}); err != nil {
				t.Fatal(err)
			}
			rules, err := strategist.BaseRules()
			if err != nil {
				t.Fatal(err)
			}
			tasks := []strategist.Task{{ID: "t1", Type: "feature", Title: "merges", Criteria: []string{"R1"}}}
			var releases atomic.Int32
			steps := map[string]StepFunc{}
			for _, name := range append(slices.Clone(Team.Steps), Release) {
				stepName := name
				steps[stepName] = func(c Ctx) (Outcome, error) {
					if stepName == Release {
						releases.Add(1)
					}
					if stepName == Engineer && c.Lane == "t1-rf1" {
						return Outcome{Verdict: record.Fail, Findings: []record.Finding{{ID: "f1", Severity: record.Blocking, Message: "nothing to change"}}}, nil
					}
					return Outcome{Verdict: record.Pass}, nil
				}
			}
			var asked map[string]string
			cfg := Config{Home: home, Request: "r-fix", Repo: testGitRepo(t), Staging: "staging", FixAttempts: 1, Tokens: 2, Tasks: tasks, Rules: rules,
				ReleaseStale: func() (bool, error) { return tc.clears, nil },
				ClearFixLanes: func(fixes map[string]string) (map[string]string, error) {
					asked = fixes
					if !tc.clears {
						return nil, nil
					}
					return map[string]string{"t1-rf1": "the explorer no longer shows it"}, nil
				}}
			if err := Run(context.Background(), cfg, steps); err != nil {
				t.Fatalf("Run: %v", err)
			}
			releases.Store(0)
			if _, err := home.Append("r-fix", record.Event{Lane: "t1-rf1", Type: EvTaskAdded, Detail: map[string]any{
				"id": "t1-rf1", "type": "feature", "title": "fix after the release", "criteria": []string{"R1"}, "parent": "t1", "fixes": "explorer-aaaa1111", "depends_on": []string{}}}); err != nil {
				t.Fatal(err)
			}
			cfg.Tasks = append(slices.Clone(tasks), strategist.Task{ID: "t1-rf1", Type: "feature", Title: "fix after the release", Criteria: []string{"R1"}, Parent: "t1"})
			if err := Run(context.Background(), cfg, steps); err != nil {
				t.Fatalf("Run with the fix lane: %v", err)
			}
			if asked["t1-rf1"] != "explorer-aaaa1111" || len(asked) != 1 {
				t.Fatalf("the hook was asked about %v, want only the open fix lane and its finding id", asked)
			}
			if n := releases.Load(); n != tc.wantReleases {
				t.Fatalf("the release step ran %d time(s), want %d", n, tc.wantReleases)
			}
		})
	}
}

func TestABuildLaneThatIsNotAFixLaneIsNeverClosedByTheRelease(t *testing.T) {
	home := recordtest.New(t)
	if _, err := home.Create("r-nofix", map[string]any{"title": "no fix"}); err != nil {
		t.Fatal(err)
	}
	rules, err := strategist.BaseRules()
	if err != nil {
		t.Fatal(err)
	}
	tasks := []strategist.Task{{ID: "t1", Type: "feature", Title: "never passes", Criteria: []string{"R1"}}}
	steps := map[string]StepFunc{}
	for _, name := range append(slices.Clone(Team.Steps), Release) {
		stepName := name
		steps[stepName] = func(Ctx) (Outcome, error) {
			if stepName == Engineer {
				return Outcome{Verdict: record.Fail, Findings: []record.Finding{{ID: "f1", Severity: record.Blocking, Message: "broken"}}}, nil
			}
			return Outcome{Verdict: record.Pass}, nil
		}
	}
	called := false
	cfg := Config{Home: home, Request: "r-nofix", Repo: testGitRepo(t), Staging: "staging", FixAttempts: 1, Tokens: 2, Tasks: tasks, Rules: rules,
		ClearFixLanes: func(map[string]string) (map[string]string, error) {
			called = true
			return map[string]string{"t1": "x"}, nil
		}}
	if err := Run(context.Background(), cfg, steps); err != nil && !errors.Is(err, ErrBlocked) {
		t.Fatal(err)
	}
	if called {
		t.Fatal("the release was asked to clear a lane that fixes no release finding")
	}
}
