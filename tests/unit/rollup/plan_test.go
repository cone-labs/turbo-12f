package rollup_test

import (
	"errors"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/orchestrator"
	"github.com/cone-labs/turbo-12f/internal/record/recordtest"
	"github.com/cone-labs/turbo-12f/internal/rollup"
)

func TestPlanOfALaneThatNeverPassedAnalyzeIsErrNoPlan(t *testing.T) {
	t.Parallel()
	h := recordtest.New(t)
	if _, err := h.Create("r-noplan", map[string]any{"title": "t"}); err != nil {
		t.Fatal(err)
	}
	if _, err := rollup.Plan(h, "r-noplan", "t1"); !errors.Is(err, rollup.ErrNoPlan) {
		t.Fatalf("Plan = %v, want ErrNoPlan", err)
	}
}

func TestAnAnalyzeStepWithNoPlanReferenceIsErrNoPlanNotAnUnreadablePlan(t *testing.T) {
	t.Parallel()
	h := recordtest.New(t)
	if _, err := h.Create("r-bare", map[string]any{"title": "t"}); err != nil {
		t.Fatal(err)
	}
	if err := h.StepDone("r-bare", "t1", orchestrator.Analyze, map[string]any{"verdict": "pass"}); err != nil {
		t.Fatal(err)
	}
	if _, err := rollup.Plan(h, "r-bare", "t1"); !errors.Is(err, rollup.ErrNoPlan) {
		t.Fatalf("Plan = %v, want ErrNoPlan", err)
	}
}
