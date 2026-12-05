package rollup

import (
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/record"
)

func TestPreflightBlockClearsAfterPreflightPasses(t *testing.T) {
	req := summarizeOutcomeEvents("req-preflight", []record.Event{
		{Step: "preflight", Type: record.EvRequestBlocked, Detail: map[string]any{"reason": "baseline typecheck failed"}},
		{Step: "preflight", Type: record.EvStepDone},
	}, nil)
	if req.requestBlocked {
		t.Fatalf("expected preflight EvStepDone to clear requestBlocked")
	}

	stillBlocked := summarizeOutcomeEvents("req-other", []record.Event{
		{Step: "engineer", Type: record.EvRequestBlocked, Detail: map[string]any{"reason": "lane failed"}},
		{Step: "preflight", Type: record.EvStepDone},
	}, nil)
	if !stillBlocked.requestBlocked {
		t.Fatalf("non-preflight EvRequestBlocked should not be cleared by preflight EvStepDone")
	}

	blockedSummary := SummarizeEvents("req-preflight", []record.Event{
		{Type: record.EvConfirmed},
		{Step: "preflight", Type: record.EvRequestBlocked, Detail: map[string]any{"reason": "baseline typecheck failed"}},
	})
	if blockedSummary.State != "blocked" || blockedSummary.Now != "Baseline checks failed on staging; fix staging and run again." {
		t.Fatalf("blocked summary = state:%q now:%q", blockedSummary.State, blockedSummary.Now)
	}

	recoveredSummary := SummarizeEvents("req-preflight", []record.Event{
		{Type: record.EvConfirmed},
		{Step: "preflight", Type: record.EvRequestBlocked, Detail: map[string]any{"reason": "baseline typecheck failed"}},
		{Step: "preflight", Type: record.EvStepDone},
	})
	if recoveredSummary.State != "building" || recoveredSummary.Now != "We are planning the work." {
		t.Fatalf("recovered summary = state:%q now:%q", recoveredSummary.State, recoveredSummary.Now)
	}
}
