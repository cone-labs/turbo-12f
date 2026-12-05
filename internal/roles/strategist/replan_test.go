package strategist

import (
	"slices"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

func TestValidatePlannedTasksWithReplanScope(t *testing.T) {
	t.Parallel()
	change := spec.Change{
		ID:    "ch-1",
		Title: "Checkout",
		Capabilities: []spec.Capability{
			{
				Name: "auth",
				Requirements: []spec.Requirement{
					{ID: "R1", Title: "Login", Scenarios: []spec.Scenario{{ID: "S1", Name: "Happy login"}}},
				},
			},
			{
				Name: "cart",
				Requirements: []spec.Requirement{
					{ID: "R2", Title: "Cart", Scenarios: []spec.Scenario{{ID: "S2", Name: "Add item"}}},
				},
			},
		},
	}
	completed := []Task{{ID: "t1", Title: "Auth", Type: "feature", Criteria: []string{"R1", "S1"}}}

	// Valid partial plan covering only remaining criteria with StartID=5 and depending on already-completed t1.
	ans := planAnswer{
		Reason: "Plan remaining cart work after auth merged",
		Tasks: []plannedTask{
			{ID: "cart", Title: "Cart flow", Type: "feature", Criteria: []string{"R2", "S2"}, DependsOn: []string{"t1"}},
		},
	}
	got, problem := validatePlannedTasksWith(change, ans, completed, 5)
	if problem != "" {
		t.Fatalf("unexpected problem: %s", problem)
	}
	if len(got) != 1 || got[0].ID != "t5" || !slices.Equal(got[0].DependsOn, []string{"t1"}) {
		t.Fatalf("got = %+v, want single task t5 depending on [t1]", got)
	}

	// Rejects duplicating already-completed criterion R1.
	dupAns := planAnswer{
		Reason: "Overlap",
		Tasks: []plannedTask{
			{ID: "both", Title: "Both", Type: "feature", Criteria: []string{"R1", "S1", "R2", "S2"}},
		},
	}
	if _, problem := validatePlannedTasksWith(change, dupAns, completed, 5); !strings.Contains(problem, "R1") {
		t.Fatalf("expected error mentioning already-merged R1, got %q", problem)
	}

	// Rejects omitting remaining criterion R2.
	missAns := planAnswer{
		Reason: "Missing",
		Tasks: []plannedTask{
			{ID: "only-s2", Title: "Only S2", Type: "feature", Criteria: []string{"S2"}},
		},
	}
	if _, problem := validatePlannedTasksWith(change, missAns, completed, 5); !strings.Contains(problem, "R2") {
		t.Fatalf("expected error mentioning missing R2, got %q", problem)
	}
}
