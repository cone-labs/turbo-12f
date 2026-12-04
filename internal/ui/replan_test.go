package ui

import (
	"errors"
	"net/http"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/orchestrator"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/roles/strategist"
)

func TestValidateReplanEvents(t *testing.T) {
	t.Parallel()
	tasks := []strategist.Task{
		{ID: "t1", Title: "Merged"},
		{ID: "t2", Title: "Pending"},
	}
	bound := []record.Event{
		{Type: record.EvProjectBound},
		{Lane: "t1", Type: record.EvLaneDone},
	}

	// Blank note -> 400
	if err := validateReplanEvents(bound, tasks, "   ", false); actionStatusOf(err) != http.StatusBadRequest {
		t.Fatalf("blank note: got status %d (%v), want 400", actionStatusOf(err), err)
	}

	// Busy -> 409
	if err := validateReplanEvents(bound, tasks, "Split t2", true); actionStatusOf(err) != http.StatusConflict {
		t.Fatalf("busy: got status %d (%v), want 409", actionStatusOf(err), err)
	}

	// Already delivered -> 409
	delivered := append(append([]record.Event{}, bound...), record.Event{Type: record.EvDelivered})
	if err := validateReplanEvents(delivered, tasks, "Split t2", false); actionStatusOf(err) != http.StatusConflict {
		t.Fatalf("delivered: got status %d (%v), want 409", actionStatusOf(err), err)
	}

	// All lanes merged or split -> 409
	allMerged := append(append([]record.Event{}, bound...), record.Event{Lane: "t2", Type: record.EvLaneDone})
	if err := validateReplanEvents(allMerged, tasks, "Split t2", false); actionStatusOf(err) != http.StatusConflict {
		t.Fatalf("all merged: got status %d (%v), want 409", actionStatusOf(err), err)
	}
	allSplitOrMerged := append(append([]record.Event{}, bound...), record.Event{Lane: "t2", Type: orchestrator.EvLaneSplit})
	if err := validateReplanEvents(allSplitOrMerged, tasks, "Split t2", false); actionStatusOf(err) != http.StatusConflict {
		t.Fatalf("all split/merged: got status %d (%v), want 409", actionStatusOf(err), err)
	}

	// Valid -> nil
	if err := validateReplanEvents(bound, tasks, "Split t2 into API and UI", false); err != nil {
		t.Fatalf("valid replan: unexpected error %v", err)
	}
}

func actionStatusOf(err error) int {
	var ae *actionError
	if errors.As(err, &ae) {
		return ae.status
	}
	return 0
}
