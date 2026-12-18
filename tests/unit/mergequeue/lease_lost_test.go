package mergequeue_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/mergequeue"
)

func TestACancelledContextStopsTheMergeBeforeStagingMoves(t *testing.T) {
	errLost := errors.New("lease lost")
	w := newWorld(t)
	w.lane("lane-1", "staging", map[string]string{"lane.txt": "from the lane\n"})
	other := w.advance("staging", map[string]string{"other.txt": "from another lane\n"})
	git(t, w.repo, "branch", "-f", "staging", other)
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	recheck := func(string, string) (mergequeue.Outcome, error) {
		cancel(errLost)
		return mergequeue.Outcome{Pass: true}, nil
	}
	_, err := mergequeue.Merge(ctx, w.input("lane-1", recheck))
	if !errors.Is(err, errLost) {
		t.Fatalf("Merge = %v, want the cancellation cause", err)
	}
	if w.tip("staging") != other {
		t.Fatal("staging moved after the context was cancelled")
	}
	if len(mergedEvents(t, w)) != 0 {
		t.Fatal("EvMerged logged for a merge that did not happen")
	}
}
