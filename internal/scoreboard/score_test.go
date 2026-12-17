package scoreboard

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/spec"
)

func mh(text, quote string, basis spec.Basis, alts ...spec.Alternative) spec.MustHave {
	return spec.MustHave{Text: text, Quote: quote, Basis: basis, Alternatives: alts}
}

func twoAlts() []spec.Alternative {
	return []spec.Alternative{
		{Label: "Sleigh run", Tradeoff: "faster to learn, less to do"},
		{Label: "Snowball fight", Tradeoff: "needs two players to be fun"},
	}
}

func req(id string, p spec.Priority, serves []string, scenarios int) spec.Requirement {
	r := spec.Requirement{ID: id, Title: id, Text: id, Priority: p, Source: spec.Said, Serves: serves}
	for i := 0; i < scenarios; i++ {
		r.Scenarios = append(r.Scenarios, spec.Scenario{ID: id + "-s", Name: "s", Given: []string{"g"}, When: []string{"w"}, Then: []string{"t"}})
	}
	return r
}

func change(m spec.MustHaves, outcomes []spec.Outcome, reqs ...spec.Requirement) spec.Change {
	return spec.Change{ID: "demo", Title: "Demo", Why: "why", MustHaves: m, Outcomes: outcomes,
		Capabilities: []spec.Capability{{Name: "play", Story: "story", Requirements: reqs}}}
}

func recorded(pages, journey, look spec.MustHave) spec.MustHaves {
	return spec.MustHaves{Pages: pages, CoreJourney: journey, Look: look}
}

func TestLegacyChangeInfersBasisFromTheQuote(t *testing.T) {
	c := change(spec.MustHaves{
		Pages:       mh("Title and arena", "yes", ""),
		CoreJourney: mh("Chase", "A reindeer delivers presents to chimneys", ""),
		Look:        mh("Cozy", "Sounds good!", ""),
	}, nil)
	dir := t.TempDir()
	if _, err := spec.Write(dir, c); err != nil {
		t.Fatal(err)
	}
	m, err := ScoreDir(filepath.Join(dir, spec.ChangeDir("demo")))
	if err != nil {
		t.Fatal(err)
	}
	if !m.Legacy || m.Weighed.String() != "1/3" {
		t.Fatalf("legacy=%v weighed=%s, want legacy 1/3 (only the journey was said in the person's words)", m.Legacy, m.Weighed)
	}
	if m.Alts != 0 {
		t.Fatalf("alternatives = %d, a legacy change never recorded any", m.Alts)
	}
	for _, want := range []string{"pages-not-weighed", "look-not-weighed"} {
		if !slices.Contains(m.Failed, want) {
			t.Errorf("failed = %v, want %s", m.Failed, want)
		}
	}
	if slices.Contains(m.Failed, "core_journey-not-weighed") {
		t.Errorf("failed = %v: the journey was said", m.Failed)
	}
}

func TestBareAgreementsAreDefaultsAndOwnWordsAreNot(t *testing.T) {
	for quote, want := range map[string]spec.Basis{
		"yes": spec.BasisDefaulted, "Yes.": spec.BasisDefaulted, "sounds good": spec.BasisDefaulted,
		"ok, sure": spec.BasisDefaulted, "use your suggestion": spec.BasisDefaulted, "y": spec.BasisDefaulted,
		"Accept all suggestions": spec.BasisDefaulted, "that's fine": spec.BasisDefaulted, "": spec.BasisDefaulted,
		"yes, but make the sleigh red": spec.BasisSaid, "a quiet page with one photo": spec.BasisSaid,
		"not the snowball one": spec.BasisSaid,
	} {
		if got := InferBasis(quote); got != want {
			t.Errorf("InferBasis(%q) = %s, want %s", quote, got, want)
		}
	}
}

func TestRecordedBasisCountsSaidAndChoseNotDefaulted(t *testing.T) {
	m := Score(change(recorded(
		mh("p", "", spec.BasisChose, twoAlts()...),
		mh("j", "my own idea", spec.BasisSaid),
		mh("l", "yes", spec.BasisDefaulted),
	), nil))
	if m.Legacy || m.Weighed.String() != "2/3" {
		t.Fatalf("legacy=%v weighed=%s, want recorded 2/3", m.Legacy, m.Weighed)
	}
	if !slices.Contains(m.Failed, "look-not-weighed") || slices.Contains(m.Failed, "pages-not-weighed") {
		t.Fatalf("failed = %v", m.Failed)
	}
}

func TestRecordedBasisIsNotOverriddenByAnAgreeingQuote(t *testing.T) {
	m := Score(change(recorded(
		mh("p", "yes", spec.BasisChose, twoAlts()...),
		mh("j", "yes", spec.BasisSaid),
		mh("l", "", spec.BasisChose, twoAlts()...),
	), nil))
	if m.Weighed.String() != "3/3" {
		t.Fatalf("weighed = %s: a recorded basis is the truth, the quote is only read for legacy changes", m.Weighed)
	}
}

func TestAlternativesNeedTwoDistinctOptionsEachWithATradeoff(t *testing.T) {
	cases := map[string][]spec.Alternative{
		"two with tradeoffs":     twoAlts(),
		"one only":               twoAlts()[:1],
		"same label twice":       {{Label: "Chase", Tradeoff: "a"}, {Label: " chase ", Tradeoff: "b"}},
		"second has no tradeoff": {{Label: "Chase", Tradeoff: "a"}, {Label: "Fight", Tradeoff: "  "}},
	}
	want := map[string]int{"two with tradeoffs": 1, "one only": 0, "same label twice": 0, "second has no tradeoff": 0}
	for name, alts := range cases {
		m := Score(change(recorded(mh("p", "", spec.BasisChose, alts...), mh("j", "x", spec.BasisSaid), mh("l", "x", spec.BasisSaid)), nil))
		if m.Alts != want[name] {
			t.Errorf("%s: alternatives = %d, want %d", name, m.Alts, want[name])
		}
		failing := slices.Contains(m.Failed, "pages-no-alternatives")
		if failing == (want[name] == 1) {
			t.Errorf("%s: failed = %v; a chosen pick with fewer than two weighed alternatives must fail", name, m.Failed)
		}
	}
}

func TestOutcomeMeasuresNeedANumberOrAnObservableEvent(t *testing.T) {
	for measure, want := range map[string]bool{
		"8 of 10 first-time players finish a round without help": true,
		"a guest taps Play within the first visit":               true,
		"a visitor sends the order form":                         true,
		"players find it delightful":                             false,
		"feels cozy and festive":                                 false,
		"":                                                       false,
	} {
		if got := Measurable(measure); got != want {
			t.Errorf("Measurable(%q) = %v, want %v", measure, got, want)
		}
	}
}

func TestTraceCountsMustAndShouldRequirementsThatServeARealOutcome(t *testing.T) {
	outcomes := []spec.Outcome{
		{ID: "O1", Statement: "s", Persona: "p", Task: "t", Measure: "7 of 10 finish a round"},
		{ID: "O2", Statement: "s", Persona: "p", Task: "t", Measure: "kids are happy"},
	}
	m := Score(change(recorded(mh("p", "x", spec.BasisSaid), mh("j", "x", spec.BasisSaid), mh("l", "x", spec.BasisSaid)), outcomes,
		req("R1", spec.Must, []string{"O1"}, 1),
		req("R2", spec.Should, nil, 1),
		req("R3", spec.Must, []string{"O9"}, 1),
		req("R4", spec.Could, nil, 1),
		req("R5", spec.Should, []string{"O2"}, 0),
	))
	if m.Traced.String() != "2/4" {
		t.Errorf("traced = %s, want 2/4 (R1 and R5 serve a stated outcome; R3 names one that does not exist; the could is not counted)", m.Traced)
	}
	if m.Untested != 1 {
		t.Errorf("untested = %d, want 1 (O2 is served only by a requirement with no scenario)", m.Untested)
	}
	if m.Measured.String() != "1/2" {
		t.Errorf("measurable = %s, want 1/2", m.Measured)
	}
	want := []string{"outcomes-not-measurable", "requirements-not-traced", "outcomes-not-tested"}
	if !slices.Equal(m.Failed, want) || m.Vibe != 3 {
		t.Errorf("failed = %v vibe = %d, want %v", m.Failed, m.Vibe, want)
	}
}

func TestChangeWithoutOutcomesHasNoTraceAndFailsTheOutcomeLines(t *testing.T) {
	m := Score(change(recorded(mh("p", "x", spec.BasisSaid), mh("j", "x", spec.BasisSaid), mh("l", "x", spec.BasisSaid)), nil, req("R1", spec.Must, nil, 1)))
	if !m.Traced.NA() || !m.Measured.NA() {
		t.Fatalf("traced=%s measurable=%s, want n/a for both", m.Traced, m.Measured)
	}
	want := []string{"no-outcomes", "outcomes-not-measurable", "requirements-not-traced", "outcomes-not-tested"}
	if !slices.Equal(m.Failed, want) {
		t.Fatalf("failed = %v, want %v", m.Failed, want)
	}
}

func TestAFullyWeighedTracedChangeFailsNothing(t *testing.T) {
	outcomes := []spec.Outcome{{ID: "O1", Statement: "s", Persona: "p", Task: "t", Measure: "7 of 10 finish a round"}}
	m := Score(change(recorded(
		mh("p", "", spec.BasisChose, twoAlts()...),
		mh("j", "my idea", spec.BasisSaid),
		mh("l", "", spec.BasisChose, twoAlts()...),
	), outcomes, req("R1", spec.Must, []string{"O1"}, 1)))
	if m.Vibe != 0 || len(m.Failed) != 0 {
		t.Fatalf("vibe = %d failed = %v, want a clean sheet", m.Vibe, m.Failed)
	}
}

func TestTableNamesEveryFailedLineAndCompareMarksWhatDiffers(t *testing.T) {
	bad := Score(change(spec.MustHaves{}, nil))
	bad.Label = "run-a"
	good := Score(change(recorded(mh("p", "x", spec.BasisSaid), mh("j", "x", spec.BasisSaid), mh("l", "x", spec.BasisSaid)), nil))
	good.Label = "run-b"
	table := Table([]Metrics{bad, good})
	for _, name := range bad.Failed {
		if !strings.Contains(table, name) {
			t.Errorf("table does not name failed line %s:\n%s", name, table)
		}
	}
	cmp := Compare(bad, good)
	if !strings.Contains(cmp, "pages-not-weighed") || !strings.Contains(cmp, "failing in run-a only") {
		t.Errorf("compare does not say what only run-a fails:\n%s", cmp)
	}
	var weighedRow string
	for line := range strings.SplitSeq(cmp, "\n") {
		if strings.HasPrefix(line, "weighed") {
			weighedRow = line
		}
	}
	if !strings.HasSuffix(strings.TrimSpace(weighedRow), "*") {
		t.Errorf("weighed row %q should be starred: the two runs differ there", weighedRow)
	}
}

func TestMetricsMarshalToTheDocumentedKeys(t *testing.T) {
	data, err := json.Marshal(Score(change(spec.MustHaves{}, nil)))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"weighed"`, `"alternatives"`, `"outcomes_measurable"`, `"traced"`, `"untested_outcomes"`, `"vibe"`, `"failed"`} {
		if !strings.Contains(string(data), key) {
			t.Errorf("JSON lacks %s: %s", key, data)
		}
	}
}
