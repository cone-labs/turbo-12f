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
}
