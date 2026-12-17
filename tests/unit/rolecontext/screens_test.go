package rolecontext_test

import (
	"strings"
	"testing"

	rolecontext "github.com/cone-labs/turbo-12f/internal/roles/context"
	"github.com/cone-labs/turbo-12f/internal/spec"
)

func withoutScreens(m map[string]any) { delete(m["change"].(map[string]any), "screens") }

func postPageAction(label, leadsTo string) func(map[string]any) {
	return func(m map[string]any) {
		page := m["change"].(map[string]any)["screens"].([]any)[1].(map[string]any)
		page["primary_action"] = map[string]any{"label": label, "leads_to": leadsTo}
		page["controls"] = []any{map[string]any{"label": label, "does": "returns to the list of posts", "leads_to": leadsTo}}
	}
}

func TestADraftWhoseBackToHomeButtonLeadsToThePostIsSentBackAndTheRevisionIsKept(t *testing.T) {
	h := newHome(t)
	wrong := args(t, turn1, postPageAction("Back to Home", "post-page"))
	f := &fakeHarness{t: t, turns: [][]map[string]any{{wrong, args(t, turn1)}}}
	res, err := rolecontext.Start(h, "r-1", request, f.opts("omp"))
	if err != nil {
		t.Fatal(err)
	}
	first := f.messages[0][0]
	for _, want := range []string{
		spec.RuleScreenLabelMismatch,
		`the control "Back to Home" on screen post-page says it goes to "Home" but leads to post-page ("Post")`,
		`lead it to the screen its label names`,
	} {
		if !strings.Contains(first, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, first)
		}
	}
	draft := loadDraft(t, h, res)
	if len(draft.Screens) != 2 || draft.Screens[1].PrimaryAction.LeadsTo != "home" {
		t.Fatalf("the revised draft lost its screens: %+v", draft.Screens)
	}
	var design string
	for _, f := range spec.Files(draft) {
		if f.Path == "design.md" {
			design = f.Content
		}
	}
	if !strings.Contains(design, "### post-page: Post\n") || !strings.Contains(design, "- **Primary action:** Back to Home\n  - **Leads to:** home\n") {
		t.Fatalf("design.md does not carry the screen briefs:\n%s", design)
	}
}

func TestADraftWithAScreenThatServesNothingAndAnOutcomeNoScreenServesIsRefusedSayingWhatToWrite(t *testing.T) {
	h := newHome(t)
	bad := args(t, turn1, func(m map[string]any) {
		screens := m["change"].(map[string]any)["screens"].([]any)
		screens[0].(map[string]any)["serves"] = []any{}
		screens[1].(map[string]any)["serves"] = []any{}
		screens[1].(map[string]any)["no_outcome"] = "a reader needs a way back"
	})
	f := &fakeHarness{t: t, turns: [][]map[string]any{{bad, args(t, turn1)}}}
	if _, err := rolecontext.Start(h, "r-1", request, f.opts("omp")); err != nil {
		t.Fatal(err)
	}
	first := f.messages[0][0]
	for _, want := range []string{
		spec.RuleScreenNoOutcome, "screen home serves no outcome: list the outcome ids it serves in serves (O1)",
		spec.RuleOutcomeNoScreen, "outcome O1 is served by no screen",
	} {
		if !strings.Contains(first, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, first)
		}
	}
	if strings.Contains(first, "screen post-page serves no outcome") {
		t.Errorf("a system screen with a reason was refused:\n%s", first)
	}
}

func TestAUIDraftWithoutScreensIsRefusedOnceThePagesAndTheJourneyAreGivenButNotBefore(t *testing.T) {
	h := newHome(t)
	f := &fakeHarness{t: t, turns: [][]map[string]any{
		{args(t, turn1, withoutScreens)},
		{args(t, turn1, withMustHaves(t, turn2Musts), withoutScreens), args(t, turn1, withMustHaves(t, turn2Musts))},
	}}
	if _, err := rolecontext.Start(h, "r-1", request, f.opts("omp")); err != nil {
		t.Fatalf("a first guess without screens was refused: %v", err)
	}
	res, err := rolecontext.Answer(h, "r-1", answerText, f.opts("omp"))
	if err != nil {
		t.Fatal(err)
	}
	refusal := f.messages[1][0]
	for _, want := range []string{"change.screens is empty", "primary_action", "game_rules"} {
		if !strings.Contains(refusal, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, refusal)
		}
	}
	if !res.Ready {
		t.Fatalf("the plan with screens is not ready: %+v", res)
	}
	g, err := rolecontext.Gate(h, "r-1")
	if err != nil || g.Open {
		t.Fatalf("gate %+v, %v", g, err)
	}
}

func TestAGameDraftWithGameControlsAndNoRulesIsSentBack(t *testing.T) {
	h := newHome(t)
	noRules := args(t, turn1, func(m map[string]any) {
		page := m["change"].(map[string]any)["screens"].([]any)[0].(map[string]any)
		page["controls"] = []any{map[string]any{"label": "Move left", "does": "moves the basket left", "game": true}}
	})
	withRules := args(t, turn1, func(m map[string]any) {
		ch := m["change"].(map[string]any)
		ch["screens"].([]any)[0].(map[string]any)["controls"] = []any{map[string]any{"label": "Move left", "does": "moves the basket left", "game": true}}
		ch["game_rules"] = map[string]any{"start": "a round starts on Play", "scoring": "10 points per gift", "ending": "the clock at 0", "opponent": "none"}
	})
	f := &fakeHarness{t: t, turns: [][]map[string]any{{noRules, withRules}}}
	res, err := rolecontext.Start(h, "r-1", request, f.opts("omp"))
	if err != nil {
		t.Fatal(err)
	}
	if first := f.messages[0][0]; !strings.Contains(first, spec.RuleGameRulesMissing) || !strings.Contains(first, "write game_rules with start (how a round starts), scoring") {
		t.Fatalf("the refusal does not say what to write:\n%s", first)
	}
	draft := loadDraft(t, h, res)
	if draft.GameRules == nil || draft.GameRules.Scoring != "10 points per gift" {
		t.Fatalf("the rules were lost: %+v", draft.GameRules)
	}
}

func TestTheDesignerReadsTheScreenBriefsAndMayNotAddAScreenOrAControl(t *testing.T) {
	h := newHome(t)
	f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027")))}}}
	addsScreen := designArgs(set("brief", "Direction: warm bakery journal, cream paper\nScreens:\nhome: post list newest first, the headline on top\nsettings: a sheet of switches on the right"))
	addsControl := designArgs(set("brief", "Direction: warm bakery journal, cream paper\nScreens:\nhome: post list newest first, a \"Subscribe\" button in the corner"))
	keeps := designArgs(set("brief", "Direction: warm bakery journal, cream paper\nScreens:\nhome: post list newest first, a \"Read the newest post\" button under the headline\npost-page: the title, the date, a \"Back to Home\" link"))
	d := &designerFake{f: f, answers: [][]map[string]any{{addsScreen, addsControl, keeps}}}
	if _, err := rolecontext.Start(h, "r-1", request, d.opts()); err != nil {
		t.Fatal(err)
	}
	if len(d.prompts) != 1 || !strings.Contains(d.prompts[0], "<screens>") || !strings.Contains(d.prompts[0], "### post-page: Post") || !strings.Contains(d.prompts[0], "- **Primary action:** Back to Home") {
		t.Fatalf("the designer was not given the screen briefs:\n%v", d.prompts)
	}
	msgs := d.messages[0]
	if len(msgs) != 3 || !strings.Contains(msgs[0], `"settings" is not a screen of the screen brief (home, post-page); the design may not add a screen`) ||
		!strings.Contains(msgs[1], `names the control "Subscribe", which the screen brief does not have`) {
		t.Fatalf("the designer's messages: %q", msgs)
	}
	c, _ := rolecontext.View(h, "r-1")
	if !strings.Contains(c.Draft.Design, "home: post list newest first, a \"Read the newest post\" button") || strings.Contains(c.Draft.Design, "Subscribe") || strings.Contains(c.Draft.Design, "settings:") {
		t.Fatalf("the design is not the accepted brief:\n%s", c.Draft.Design)
	}
	if len(c.Draft.Screens) != 2 {
		t.Fatalf("the screens changed: %+v", c.Draft.Screens)
	}
}
