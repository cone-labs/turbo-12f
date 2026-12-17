package rolecontext_test

import (
	"strings"
	"testing"

	rolecontext "github.com/cone-labs/turbo-12f/internal/roles/context"
	"github.com/cone-labs/turbo-12f/internal/spec"
)

func withoutOutcomes(m map[string]any) {
	ch := m["change"].(map[string]any)
	delete(ch, "outcomes")
	for _, cp := range ch["capabilities"].([]any) {
		for _, r := range cp.(map[string]any)["requirements"].([]any) {
			delete(r.(map[string]any), "serves")
		}
	}
}

func TestADraftWithoutOutcomesIsSentBackToTheModelAndTheRevisionIsKept(t *testing.T) {
	h := newHome(t)
	f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1, withoutOutcomes), args(t, turn1)}}}
	res, err := rolecontext.Start(h, "r-1", request, f.opts("omp"))
	if err != nil {
		t.Fatal(err)
	}
	first := f.messages[0][0]
	for _, want := range []string{
		spec.RuleNoOutcomes, "the change has no outcomes",
		spec.RuleServesNothing, "requirement posts/BLOG-REQ-001 serves no outcome: name the outcome it serves or drop it",
	} {
		if !strings.Contains(first, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, first)
		}
	}
	draft := loadDraft(t, h, res)
	if len(draft.Outcomes) != 1 || draft.Outcomes[0].ID != "O1" || draft.Capabilities[0].Requirements[0].Serves[0] != "O1" {
		t.Fatalf("the revised draft lost its outcomes: %+v", draft.Outcomes)
	}
	var proposal string
	for _, f := range spec.Files(draft) {
		if f.Path == "proposal.md" {
			proposal = f.Content
		}
	}
	if !strings.Contains(proposal, "## Outcomes\n\n- **O1:** Customers find the bakery's newest news at once") {
		t.Fatalf("the proposal does not state the outcome:\n%s", proposal)
	}
}

func TestADraftWhoseOutcomeMeasureIsVagueIsRefused(t *testing.T) {
	h := newHome(t)
	vague := args(t, turn1, func(m map[string]any) {
		m["change"].(map[string]any)["outcomes"].([]any)[0].(map[string]any)["measure"] = "customers find the news easily"
	})
	f := &fakeHarness{t: t, turns: [][]map[string]any{{vague, args(t, turn1)}}}
	if _, err := rolecontext.Start(h, "r-1", request, f.opts("omp")); err != nil {
		t.Fatal(err)
	}
	if first := f.messages[0][0]; !strings.Contains(first, spec.RuleVague) || !strings.Contains(first, "easily") || !strings.Contains(first, "outcome O1") {
		t.Fatalf("a vague measure was not refused:\n%s", first)
	}
}
