package release_test

import (
	"strings"
	"testing"
	"time"

	"github.com/cone-labs/turbo-12f/internal/orchestrator"
	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/record/recordtest"
	"github.com/cone-labs/turbo-12f/internal/roles/release"
	"github.com/cone-labs/turbo-12f/internal/served"
)

func explorerReport(t *testing.T, h record.Home, verdict record.Verdict, ended time.Time, proofs ...served.Proof) {
	t.Helper()
	ref, err := served.KeepProofs(h, req, orchestrator.ReleaseLane, "qc-explorer", ended.Format("150405"), proofs)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.WriteReport(record.RoleReport{Role: "qc-explorer", Request: req, Lane: orchestrator.ReleaseLane, Step: orchestrator.Release,
		Verdict: verdict, Did: []string{"d"}, Done: []string{"d"}, NotDone: []string{}, Next: "n", Evidence: []record.Ref{ref}, Started: ended, Ended: ended}); err != nil {
		t.Fatal(err)
	}
}

func TestAFixLaneClosesWhenTheFreshChecksNoLongerShowItsFinding(t *testing.T) {
	h := recordtest.New(t)
	if _, err := h.Create(req, map[string]any{"title": "Game"}); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour).UTC()
	now := time.Now().UTC()
	reach := served.Proof{ID: "explorer-aaaa1111", Title: "a screen the spec names cannot be reached by clicking"}
	other := served.Proof{ID: "explorer-bbbb2222", Title: "the title has no Mute button"}
	explorerReport(t, h, record.Fail, old, reach, other)
	reports := func() []record.RoleReport {
		rs, err := h.Reports(req)
		if err != nil {
			t.Fatal(err)
		}
		return rs
	}
	fixes := map[string]string{"t2-rf1": reach.ID, "t2-rf2": other.ID, "t2-rf3": "explorer-unknown00"}
	at := float64(now.Add(-time.Minute).UnixMilli()) / 1000

	stale := release.Checks{At: at, Tree: "tree0123456789ab", Factory: "build0123456789", Checks: []release.Check{{Name: "explorer", Verdict: "fail", Findings: 2}}}
	if got, err := release.ClearedFixes(h, reports(), stale, fixes); err != nil || len(got) != 0 {
		t.Fatalf("checks from an older run cleared %v (%v); the explorer gave no verdict on this one", got, err)
	}

	explorerReport(t, h, record.Fail, now, other)
	fresh := release.Checks{At: at, Tree: "tree0123456789ab", Factory: "build0123456789", Checks: []release.Check{{Name: "explorer", Verdict: "fail", Findings: 1}}}
	got, err := release.ClearedFixes(h, reports(), fresh, fixes)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !strings.Contains(got["t2-rf1"], "no longer shows the finding") {
		t.Fatalf("cleared %v, want only t2-rf1 (t2-rf2 still shows, t2-rf3 is unknown)", got)
	}

	explorerReport(t, h, record.Pass, now.Add(time.Second))
	passing := release.Checks{At: at, Tree: "tree0123456789ab", Factory: "build0123456789", Checks: []release.Check{{Name: "explorer", Verdict: "pass"}}}
	got, err = release.ClearedFixes(h, reports(), passing, fixes)
	if err != nil || len(got) != 2 || got["t2-rf3"] != "" {
		t.Fatalf("with the explorer passing cleared %v (%v), want t2-rf1 and t2-rf2 but not the unknown t2-rf3", got, err)
	}
}
