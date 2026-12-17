package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/scoreboard"
	"github.com/cone-labs/turbo-12f/internal/spec"
)

func writeScoreboardChange(t *testing.T, id, quote string) string {
	t.Helper()
	repo := t.TempDir()
	c := spec.Change{ID: id, Title: "Demo", Why: "why", MustHaves: spec.MustHaves{
		Pages:       spec.MustHave{Text: "Title and arena", Quote: quote},
		CoreJourney: spec.MustHave{Text: "Throw snowballs", Quote: quote},
		Look:        spec.MustHave{Text: "Cozy", Quote: quote},
	}, Capabilities: []spec.Capability{{Name: "play", Story: "s", Requirements: []spec.Requirement{
		{ID: "R1", Title: "t", Text: "t", Priority: spec.Must, Source: spec.Said, Scenarios: []spec.Scenario{{ID: "S1", Name: "n", Given: []string{"g"}, When: []string{"w"}, Then: []string{"t"}}}},
	}}}}
	if _, err := spec.Write(repo, c); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(repo, spec.ChangeDir(id))
}

func runScoreboard(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := Main(append([]string{"scoreboard"}, args...), &out, &errb, Deps{})
	return code, out.String(), errb.String()
}

func TestScoreboardScoreListsTheFailedRubricLinesOfALegacyChange(t *testing.T) {
	dir := writeScoreboardChange(t, "demo-game", "yes")
	code, out, errs := runScoreboard(t, "score", dir)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	for _, want := range []string{"weighed", "0/3", "pages-not-weighed", "no-outcomes", "inferred (legacy)"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestScoreboardScoreJSONAndFlagsAfterDirectories(t *testing.T) {
	dir := writeScoreboardChange(t, "demo-game", "a quiet page with one photo")
	code, out, errs := runScoreboard(t, "score", dir, "--json")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	var ms []scoreboard.Metrics
	if err := json.Unmarshal([]byte(out), &ms); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if len(ms) != 1 || ms[0].Weighed.Have != 3 || ms[0].Vibe != 4 {
		t.Fatalf("metrics = %+v, want 3 weighed and the 4 outcome lines failing", ms)
	}
}

func TestScoreboardCompareShowsTwoRunsSideBySide(t *testing.T) {
	a := writeScoreboardChange(t, "demo-game", "yes")
	b := writeScoreboardChange(t, "demo-game", "my own idea")
	code, out, errs := runScoreboard(t, "compare", a, b)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if !strings.Contains(out, "0/3") || !strings.Contains(out, "3/3") || !strings.Contains(out, "failing in ") {
		t.Errorf("compare output:\n%s", out)
	}
	if code, _, _ := runScoreboard(t, "compare", a); code != 2 {
		t.Errorf("compare with one directory exits %d, want usage 2", code)
	}
}

func TestScoreboardDiversityNeedsTwoRuns(t *testing.T) {
	a := writeScoreboardChange(t, "demo-game", "x")
	b := writeScoreboardChange(t, "demo-game", "y")
	code, out, errs := runScoreboard(t, "diversity", a, b)
	if code != 0 || !strings.Contains(out, "word overlap 100%") || !strings.Contains(out, "1 distinct idea(s) in 2 run(s)") {
		t.Fatalf("exit %d: %s\n%s", code, errs, out)
	}
	if code, _, _ := runScoreboard(t, "diversity", a); code != 2 {
		t.Errorf("one directory exits %d, want 2", code)
	}
}

func TestScoreboardBriefsAndRunRejectUnknownBriefs(t *testing.T) {
	code, out, _ := runScoreboard(t, "briefs")
	if code != 0 || strings.Count(out, "\n") != 10 || !strings.Contains(out, "christmas-game") {
		t.Fatalf("exit %d, briefs:\n%s", code, out)
	}
	code, _, errs := runScoreboard(t, "run", "no-such-brief", "--work", t.TempDir())
	if code == 0 || !strings.Contains(errs, "no-such-brief") {
		t.Fatalf("exit %d: %s", code, errs)
	}
}

func TestScoreboardScoreFailsOnAMissingChange(t *testing.T) {
	if code, _, errs := runScoreboard(t, "score", filepath.Join(t.TempDir(), "openspec", "changes", "nope")); code == 0 || errs == "" {
		t.Fatalf("exit %d: %q", code, errs)
	}
}
