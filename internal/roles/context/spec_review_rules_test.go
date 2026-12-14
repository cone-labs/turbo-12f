package rolecontext

import "testing"

func TestOnlyBlockModeBlocksAndOnlyForTheFirstRounds(t *testing.T) {
	for _, c := range []struct {
		mode  reviewMode
		round int
		want  bool
	}{
		{reviewBlock, 1, true},
		{reviewBlock, maxBlockingReviews, true},
		{reviewBlock, maxBlockingReviews + 1, false},
		{reviewWarn, 1, false},
		{reviewOff, 1, false},
	} {
		if got := isBlockingRound(c.mode, c.round); got != c.want {
			t.Errorf("%s round %d: blocking = %v, want %v", c.mode, c.round, got, c.want)
		}
	}
}

func TestSkippingSingularPassesOnlyTheSingularFailures(t *testing.T) {
	reqs := []judgedReq{
		{ID: "a", Verdict: verdictFail, Characteristic: "singular"},
		{ID: "b", Verdict: verdictFail, Characteristic: "verifiable"},
		{ID: "c", Verdict: verdictPass, Characteristic: "singular"},
	}
	waiveSingular(reqs)
	want := []string{verdictPass, verdictFail, verdictPass}
	for i, r := range reqs {
		if r.Verdict != want[i] {
			t.Errorf("%s: verdict %q, want %q", r.ID, r.Verdict, want[i])
		}
	}
}
