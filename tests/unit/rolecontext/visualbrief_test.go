package rolecontext_test

import (
	"strings"
	"testing"

	rolecontext "github.com/cone-labs/turbo-12f/internal/roles/context"
)

func TestAUIDraftWithOnlyAGenericDesignIsRefusedNamingTheMissingFields(t *testing.T) {
	for name, design := range map[string]string{
		"empty":   "",
		"generic": "Modern and clean. Nice colours.",
	} {
		t.Run(name, func(t *testing.T) {
			h := newHome(t)
			f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1)}, {completeDraft(t, withDesignNotes(design))}}}
			if _, err := rolecontext.Start(h, "r-1", request, f.opts("omp")); err != nil {
				t.Fatal(err)
			}
			_, err := rolecontext.Answer(h, "r-1", answerText, f.opts("omp"))
			if err == nil {
				t.Fatal("a UI draft with no concrete visual brief was accepted")
			}
			for _, field := range []string{"direction:", "palette:", "typography:", "composition:", "screens:"} {
				if !strings.Contains(err.Error(), field) {
					t.Fatalf("the refusal does not name the missing %s\n%v", field, err)
				}
			}
		})
	}
}

func TestAUIDraftWithACompleteVisualBriefReachesTheConfirmationGate(t *testing.T) {
	h := newHome(t)
	f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1)}, {completeDraft(t)}}}
	if _, err := rolecontext.Start(h, "r-1", request, f.opts("omp")); err != nil {
		t.Fatal(err)
	}
	res, err := rolecontext.Answer(h, "r-1", answerText, f.opts("omp"))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Ready {
		t.Fatalf("a complete visual brief did not let the plan reach confirmation: %+v", res)
	}
	g, err := rolecontext.Gate(h, "r-1")
	if err != nil || g.Open {
		t.Fatalf("the gate is closed on a complete brief: %+v %v", g, err)
	}
}
