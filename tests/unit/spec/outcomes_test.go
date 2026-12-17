package spec_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/spec"
)

func problemsOf(c spec.Change, rule string) []spec.Problem {
	var out []spec.Problem
	for _, p := range spec.Lint(c) {
		if p.Rule == rule {
			out = append(out, p)
		}
	}
	return out
}

func TestOutcomeRules(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*spec.Change)
		rule    string
		message string
	}{
		{"no outcomes", func(c *spec.Change) {
			c.Outcomes = nil
			c.Capabilities[0].Requirements[0].Serves = nil
			c.Capabilities[0].Requirements[0].Keeps, c.ExistingProject = false, false
		}, spec.RuleNoOutcomes, "the change has no outcomes"},
		{"outcome without measure", func(c *spec.Change) { c.Outcomes[0].Measure = "" }, spec.RuleOutcomeUnmeasured, "outcome O1 has no measure"},
		{"measure nobody can check", func(c *spec.Change) { c.Outcomes[0].Measure = "customers feel at home" }, spec.RuleOutcomeUnmeasured, "write a number with a unit or what the person sees"},
		{"vague measure", func(c *spec.Change) { c.Outcomes[0].Measure = "sees the newest post quickly" }, spec.RuleVague, "cannot be tested"},
		{"nice measure", func(c *spec.Change) { c.Outcomes[0].Measure = "sees a nice home page" }, spec.RuleVague, "cannot be tested"},
		{"outcome id", func(c *spec.Change) { c.Outcomes[0].ID = "first" }, spec.RuleOutcome, "must look like O1"},
		{"outcome without task", func(c *spec.Change) { c.Outcomes[0].Task = " " }, spec.RuleOutcome, "outcome O1 has no task"},
		{"duplicate outcome", func(c *spec.Change) { c.Outcomes = append(c.Outcomes, c.Outcomes[0]) }, spec.RuleDuplicateID, "two outcomes have the id O1"},
		{"requirement serves nothing", func(c *spec.Change) { c.Capabilities[0].Requirements[0].Serves = nil }, spec.RuleServesNothing,
			"requirement posts/BLOG-REQ-001 serves no outcome: name the outcome it serves or drop it"},
		{"serves unknown outcome", func(c *spec.Change) { c.Capabilities[0].Requirements[0].Serves = []string{"O1", "O7"} }, spec.RuleServesUnknown, "serves \"O7\""},
		{"outcome unserved", func(c *spec.Change) {
			c.Outcomes = append(c.Outcomes, spec.Outcome{ID: "O2", Statement: "Rosa publishes", Persona: "Rosa", Task: "writes a post", Measure: "sees the post on the home page"})
		}, spec.RuleOutcomeUnserved, "outcome O2 is served by no requirement"},
		{"outcome untested", func(c *spec.Change) {
			c.Capabilities[0].Requirements[0].Scenarios = nil
			c.Capabilities[0].Requirements[0].Priority = spec.Should
		}, spec.RuleOutcomeUntested, "outcome O1 has no scenario"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := bakery()
			tc.mutate(&c)
			ps := problemsOf(c, tc.rule)
			if len(ps) == 0 {
				t.Fatalf("want rule %s, got %v", tc.rule, rules(spec.Lint(c)))
			}
			if !strings.Contains(ps[0].Message, tc.message) {
				t.Fatalf("message %q does not say %q", ps[0].Message, tc.message)
			}
		})
	}
}

func TestAnOutcomeTracedEndToEndPassesEveryOutcomeRule(t *testing.T) {
	for _, measure := range []string{"under 10 seconds", "sees the final score and a Play Again button", `the page says "No posts yet"`, "at most 3 taps"} {
		c := bakery()
		c.Outcomes[0].Measure = measure
		if ps := spec.Lint(c); len(ps) != 0 {
			t.Errorf("measure %q refused: %v", measure, ps)
		}
	}
}

func TestRequirementsThatNeedNoOutcome(t *testing.T) {
	c := bakery()
	if slices.Contains(rules(spec.Lint(c)), spec.RuleServesNothing) {
		t.Fatalf("a could requirement and a quality requirement serve nothing and are fine: %v", spec.Lint(c))
	}
	c.Capabilities[0].Requirements[1].Priority = spec.Should
	if !slices.Contains(rules(spec.Lint(c)), spec.RuleServesNothing) {
		t.Fatal("a should requirement that serves nothing was accepted")
	}
	c = bakery()
	c.ExistingProject = true
	c.Capabilities[0].Requirements[1].Priority, c.Capabilities[0].Requirements[1].Keeps = spec.Must, true
	c.Capabilities[0].Requirements[1].Scenarios = []spec.Scenario{{ID: "BLOG-SC-003", Name: "Feed stays", Given: []string{"a feed"}, When: []string{"a reader opens it"}, Then: []string{"it lists 20 posts"}}}
	if slices.Contains(rules(spec.Lint(c)), spec.RuleServesNothing) {
		t.Fatalf("a requirement that only keeps existing behavior needs no outcome: %v", spec.Lint(c))
	}
	c.Capabilities[1].Requirements[0].Serves = []string{"O1"}
	if ps := spec.Lint(c); len(ps) != 0 {
		t.Fatalf("a quality requirement may serve an outcome: %v", ps)
	}
}

func TestAChangeThatOnlyGuardsExistingBehaviorNeedsNoOutcomes(t *testing.T) {
	c := bakery()
	c.Outcomes, c.ExistingProject = nil, true
	c.Capabilities = c.Capabilities[:1]
	c.Capabilities[0].Requirements = c.Capabilities[0].Requirements[:1]
	r := &c.Capabilities[0].Requirements[0]
	r.Serves, r.Keeps = nil, true
	if !spec.GuardsOnly(c) {
		t.Fatal("fixture is not guards-only")
	}
	if ps := spec.Lint(c); len(ps) != 0 {
		t.Fatalf("guards-only change refused: %v", ps)
	}
	r.Keeps = false
	if got := rules(spec.Lint(c)); !slices.Contains(got, spec.RuleNoOutcomes) {
		t.Fatalf("a change that adds behavior without outcomes was accepted: %v", got)
	}
}

func TestAStoredChangeWithoutOutcomesStillLoadsAndRenders(t *testing.T) {
	legacy := bakery()
	legacy.Outcomes = nil
	legacy.Capabilities[0].Requirements[0].Serves = nil
	raw, err := json.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "outcomes") || strings.Contains(string(raw), "serves") {
		t.Fatalf("a legacy change has no outcome keys: %s", raw)
	}
	var fromJSON spec.Change
	if err := json.Unmarshal(raw, &fromJSON); err != nil || !reflect.DeepEqual(fromJSON, legacy) {
		t.Fatalf("legacy JSON: %v, %+v", err, fromJSON)
	}

	dir := t.TempDir()
	if _, err := spec.Write(dir, legacy); err != nil {
		t.Fatal(err)
	}
	loaded, err := spec.Load(dir, "bakery-blog")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded, legacy) {
		t.Fatalf("a legacy change changed on load:\n got %+v\nwant %+v", loaded, legacy)
	}
	for _, f := range spec.Files(loaded) {
		if strings.Contains(f.Content, "Outcome") {
			t.Errorf("%s mentions outcomes for a change that has none", f.Path)
		}
	}
	if steps := spec.UATSteps(loaded); len(steps) != 2 || steps[0].Heading != "Journey 1: Posts" {
		t.Fatalf("legacy acceptance steps are grouped by journey: %+v", steps)
	}
	got := rules(spec.Lint(loaded))
	slices.Sort(got)
	if want := []string{spec.RuleNoOutcomes, spec.RuleServesNothing}; !slices.Equal(got, want) {
		t.Fatalf("a draft without outcomes breaks only the outcome rules: %v", got)
	}
}

func TestOutcomesAndServesSurviveWriteAndLoad(t *testing.T) {
	c := bakery()
	c.Outcomes = append(c.Outcomes, spec.Outcome{ID: "O2", Statement: "Rosa publishes in minutes", Persona: "Rosa", Task: "writes and publishes a post", Measure: "under 5 minutes from opening the editor to a live post"})
	c.Capabilities[0].Requirements[1].Serves = []string{"O1", "O2"}
	dir := t.TempDir()
	if _, err := spec.Write(dir, c); err != nil {
		t.Fatal(err)
	}
	got, err := spec.Load(dir, "bakery-blog")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, c) {
		t.Fatalf("round trip differs:\n got %+v\nwant %+v", got, c)
	}
}

func TestTheTraceShowsEachOutcomeItsRequirementsAndScenarios(t *testing.T) {
	c := bakery()
	c.Outcomes = append(c.Outcomes, spec.Outcome{ID: "O2", Statement: "Rosa publishes in minutes", Persona: "Rosa", Task: "writes and publishes a post", Measure: "under 5 minutes from opening the editor to a live post"})
	c.Capabilities[0].Requirements = append(c.Capabilities[0].Requirements, spec.Requirement{
		ID: "BLOG-REQ-003", Title: "Publish a post", Priority: spec.Must, Source: spec.Said, Turn: 1, Serves: []string{"O2"},
		Text: "The blog SHALL let Rosa publish a post she wrote.",
		Scenarios: []spec.Scenario{{ID: "BLOG-SC-003", Name: "Rosa publishes", Given: []string{"Rosa wrote a post"}, When: []string{"Rosa presses Publish"},
			Then: []string{"the post is first on the home page"}}, {ID: "BLOG-SC-004", Name: "Empty post refused", Error: true, Given: []string{"Rosa wrote nothing"}, When: []string{"Rosa presses Publish"},
			Then: []string{"the page says Write something first"}}},
	})
	if ps := spec.Lint(c); len(ps) != 0 {
		t.Fatalf("fixture refused: %v", ps)
	}
	files := map[string]string{}
	for _, f := range spec.Files(c) {
		files[f.Path] = f.Content
	}

	for _, want := range []string{
		"## Outcomes",
		"- **O1:** Customers see what is new at the bakery at once\n  - **Persona:** customer\n  - **Task:** opens the home page to read the newest post\n  - **Measure:** sees the newest post first",
		"- **O2:** Rosa publishes in minutes",
	} {
		if !strings.Contains(files["proposal.md"], want) {
			t.Errorf("proposal.md lacks %q:\n%s", want, files["proposal.md"])
		}
	}
	if !strings.Contains(files["specs/posts/spec.md"], "| **Serves:** O2") {
		t.Errorf("the requirement does not say what it serves:\n%s", files["specs/posts/spec.md"])
	}

	srsRows := []string{
		"| O1: Customers see what is new at the bakery at once | sees the newest post first and, with none published, the words No posts yet | BLOG-REQ-001 | BLOG-SC-001, BLOG-SC-002 |",
		"| O2: Rosa publishes in minutes | under 5 minutes from opening the editor to a live post | BLOG-REQ-003 | BLOG-SC-003, BLOG-SC-004 |",
		"| no outcome (existing behavior and quality) | | BLOG-REQ-002, QUAL-REQ-001 | none |",
	}
	for _, want := range srsRows {
		if !strings.Contains(files["srs.md"], want) {
			t.Errorf("srs.md lacks the trace row %q:\n%s", want, files["srs.md"])
		}
		if !strings.Contains(files["uat.md"], want) {
			t.Errorf("uat.md lacks the trace row %q:\n%s", want, files["uat.md"])
		}
	}

	uat := files["uat.md"]
	o1, o2 := strings.Index(uat, "## Outcome O1: Customers see"), strings.Index(uat, "## Outcome O2: Rosa publishes in minutes")
	if o1 < 0 || o2 < o1 {
		t.Fatalf("acceptance steps are not grouped by outcome in order:\n%s", uat)
	}
	if first, second := strings.Index(uat, "(`BLOG-SC-001`, checks `BLOG-REQ-001`)"), strings.Index(uat, "(`BLOG-SC-003`, checks `BLOG-REQ-003`)"); first < o1 || first > o2 || second < o2 {
		t.Fatalf("scenarios sit under the wrong outcome:\n%s", uat)
	}
	steps := spec.UATSteps(c)
	if len(steps) != 4 || steps[0].Outcome != "O1" || steps[3].Outcome != "O2" || steps[1].N != 2 || !steps[1].WhenSomethingGoesWrong || steps[2].Journey != 2 {
		t.Fatalf("steps: %+v", steps)
	}
}
