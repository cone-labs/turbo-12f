package rolecontext

import (
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

func designerMock() MockUISpec {
	return MockUISpec{
		Template: TemplateDashboard, Mood: "calm", Font: "sans", Brand: "Tasks",
		Theme: MockTheme{Background: "#0c0c0c", Surface: "#131014", Text: "#ffffff", Muted: "#c2c2c2", Primary: "#ff96ff", Secondary: "#1e1620", Accent: "#ff96ff"},
		Screens: []MockScreen{
			{ID: "today", Name: "Today", Eyebrow: "YOUR DAY", Headline: "Today", Items: []MockItem{{Title: "Write report", Meta: "09:00"}}},
			{ID: "settings", Name: "Settings", Headline: "Settings"},
		},
	}
}

func TestADesignPassChangesDesignFieldsAndNothingElse(t *testing.T) {
	before := designerMock()
	theme := MockTheme{Background: "#faf8fa", Surface: "#f3eef4", Text: "#141016", Muted: "#554a59", Primary: "#9e219e", Secondary: "#ede4ef", Accent: "#9e219e"}
	out, err := mergeDesign(before, designPass{
		System: "turbo-12f", Brief: "Type: Geist.", Mood: "bold", Font: "mono", Theme: &theme,
		Screens: []designScreen{{ID: "today", Layout: "board", Eyebrow: new("")}},
	}, designLocks{}, "")
	if err != nil {
		t.Fatal(err)
	}
	if out.Mood != "bold" || out.Font != "mono" || out.Theme != theme || out.Screens[0].Layout != "board" || out.Screens[0].Eyebrow != "" {
		t.Fatalf("design fields not applied: %+v", out)
	}
	want := designerMock()
	want.Mood, want.Font, want.Theme = out.Mood, out.Font, out.Theme
	want.Screens[0].Layout, want.Screens[0].Eyebrow = "board", ""
	if mustJSON(out) != mustJSON(want) {
		t.Fatalf("the pass changed more than the design fields:\n%s\n%s", mustJSON(out), mustJSON(want))
	}
	if mustJSON(before) != mustJSON(designerMock()) {
		t.Fatal("the pass edited the mock it was given instead of a copy")
	}
}

func TestADesignPassThatBreaksARuleLeavesTheMockAsItWas(t *testing.T) {
	bad := designerMock().Theme
	bad.Muted = "#2a2a2a"
	faint := designerMock().Theme
	faint.Primary = "#1a1a1a"
	for name, tc := range map[string]struct {
		pass designPass
		lock designLocks
		want string
	}{
		"quiet text too faint":     {designPass{System: "turbo-12f", Brief: "x", Theme: &bad}, designLocks{}, "quiet text"},
		"primary invisible":        {designPass{System: "turbo-12f", Brief: "x", Theme: &faint}, designLocks{}, "primary color"},
		"empty brief":              {designPass{System: "turbo-12f", Brief: "  "}, designLocks{}, "brief"},
		"long brief":               {designPass{System: "turbo-12f", Brief: strings.Repeat("é", maxDesignBrief+1)}, designLocks{}, "brief"},
		"same source twice":        {designPass{System: "geist", Second: "geist", Brief: "x"}, designLocks{}, "second"},
		"unknown screen":           {designPass{System: "geist", Brief: "x", Screens: []designScreen{{ID: "nope"}}}, designLocks{}, "not a screen"},
		"screen twice":             {designPass{System: "geist", Brief: "x", Screens: []designScreen{{ID: "today"}, {ID: "today"}}}, designLocks{}, "twice"},
		"theme when locked":        {designPass{System: "geist", Brief: "x", Theme: &faint}, designLocks{Theme: true}, "leave theme out"},
		"mood when locked":         {designPass{System: "geist", Brief: "x", Mood: "bold"}, designLocks{Mood: true}, "leave mood out"},
		"font when locked":         {designPass{System: "geist", Brief: "x", Font: "serif"}, designLocks{Font: true}, "leave font out"},
		"screens when locked":      {designPass{System: "geist", Brief: "x", Screens: []designScreen{{ID: "today", Layout: "list"}}}, designLocks{Screens: true}, "leave screens out"},
		"bad layout on a template": {designPass{System: "geist", Brief: "x", Screens: []designScreen{{ID: "today", Layout: "list"}}}, designLocks{}, "only the dashboard and mobile-app templates take a layout"},
	} {
		t.Run(name, func(t *testing.T) {
			mock := designerMock()
			if name == "bad layout on a template" {
				mock.Template = TemplateLanding
			}
			orig := mustJSON(mock)
			out, err := mergeDesign(mock, tc.pass, tc.lock, "")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("wanted a refusal naming %q, got %v", tc.want, err)
			}
			if mustJSON(out) != orig || mustJSON(mock) != orig {
				t.Fatalf("a refused pass changed the mock: %s", mustJSON(out))
			}
		})
	}
}

func TestThePersonsWordsLockWhatTheDesignerMayChange(t *testing.T) {
	look := func(text, quote string) spec.MustHaves {
		return spec.MustHaves{Look: spec.MustHave{Text: text, Quote: quote}}
	}
	if l := locksFor(look("Warm and calm", "warm"), designTurn{}); l != (designLocks{}) {
		t.Fatalf("a look with no colors locked %+v", l)
	}
	if l := locksFor(look("Cream with caramel #D97706 buttons", "caramel"), designTurn{}); l != (designLocks{Theme: true}) {
		t.Fatalf("a look naming a hex color locked %+v", l)
	}
	if l := locksFor(look("calm", "calm"), designTurn{PersonAsked: true}); l != (designLocks{Theme: true, Mood: true, Font: true, Style: true, Screens: true}) {
		t.Fatalf("a visual request locked %+v", l)
	}
	if l := locksFor(look("calm", "calm"), designTurn{Pins: []MockComment{{N: 1}}}); !l.Mood || !l.Theme || !l.Font || !l.Style || !l.Screens {
		t.Fatalf("a pin locked %+v", l)
	}
}

func TestTheDesignBriefReplacesItselfAndKeepsTheContextsNotes(t *testing.T) {
	block := designBlock(designPass{System: "turbo-12f", Second: "geist", Brief: "# Type: Geist.\n\n## Colour: one accent."}, designerMock(), designerMock())
	for _, want := range []string{"## Design direction\n", "Source: the turbo-12f design system, with Vercel Geist as the second source.", "\nType: Geist.\nColour: one accent."} {
		if !strings.Contains(block, want) {
			t.Fatalf("the block lacks %q:\n%s", want, block)
		}
	}
	if strings.Contains(block[len(designHeading):], "#") {
		t.Fatalf("the brief carries a heading that would split the notes:\n%s", block)
	}
	notes := "Warm page.\n\n## Footer\n\nSmall text."
	once := withDesignBlock(notes, block)
	next := designBlock(designPass{System: "client-brand", Brief: "Type: DM Sans."}, designerMock(), designerMock())
	twice := withDesignBlock(once, next)
	if strings.Count(twice, designHeading) != 1 || strings.Contains(twice, "Geist") || !strings.Contains(twice, "Type: DM Sans.") ||
		!strings.HasPrefix(twice, "Warm page.") || !strings.Contains(twice, "## Footer\n\nSmall text.") {
		t.Fatalf("the brief was not replaced in place:\n%s", twice)
	}
	if withDesignBlock("", next) != next || stripDesignBlock(next) != "" {
		t.Fatalf("a brief with no notes around it: %q", withDesignBlock("", next))
	}
	mid := "Top.\n\n" + block + "\n\n## After\n\nTail."
	if got := stripDesignBlock(mid); got != "Top.\n\n## After\n\nTail." {
		t.Fatalf("stripping a brief from the middle: %q", got)
	}
}

func TestTheBlockRestatesEveryValueTheDesignerChangedAndOverridesTheNotesAbove(t *testing.T) {
	before := designerMock()
	after := designerMock()
	after.Theme = MockTheme{Background: "#0b0f1a", Surface: "#141a2b", Text: "#f5f7ff", Muted: "#aab4d4", Primary: "#e8b84a", Secondary: "#8f9bd0", Accent: "#e8b84a"}
	after.Mood, after.Font = "bold", "mono"
	after.Screens = append([]MockScreen(nil), before.Screens...)
	after.Screens[0].Layout = "board"
	block := designBlock(designPass{System: "turbo-12f", Brief: "#0b0f1a page with one accent."}, before, after)
	for _, want := range []string{
		"replace any colour, mood, font style, art style or layout named in the notes above",
		"Colour: background #0b0f1a, surface #141a2b, text #f5f7ff, muted #aab4d4, primary #e8b84a, secondary #8f9bd0, accent #e8b84a.",
		"Mood: bold.", "Font style: mono.", "Layout of today: board.",
		"\n#0b0f1a page with one accent.",
	} {
		if !strings.Contains(block, want) {
			t.Errorf("the block lacks %q:\n%s", want, block)
		}
	}
	if quiet := designBlock(designPass{System: "geist", Brief: "x"}, before, before); strings.Contains(quiet, "replace any") {
		t.Fatalf("a pass that changed nothing claims to override the notes:\n%s", quiet)
	}
}

func TestADesignerMayOnlyRemoveDecorativeEyebrowsAndNeverThePersonsWords(t *testing.T) {
	mock := designerMock()
	pass := func(s string) designPass {
		return designPass{System: "geist", Brief: "x", Screens: []designScreen{{ID: "today", Eyebrow: &s}}}
	}
	if _, err := mergeDesign(mock, pass("Your day, planned"), designLocks{}, ""); err == nil || !strings.Contains(err.Error(), "empty string") {
		t.Fatalf("new eyebrow words were accepted: %v", err)
	}
	if _, err := mergeDesign(mock, pass(""), designLocks{}, "I want it to say your day on top"); err == nil || !strings.Contains(err.Error(), "the person said") {
		t.Fatalf("an eyebrow the person asked for was removed: %v", err)
	}
	out, err := mergeDesign(mock, pass(""), designLocks{}, "a planner for my week")
	if err != nil || out.Screens[0].Eyebrow != "" {
		t.Fatalf("a decorative eyebrow was not removed: %+v %v", out.Screens[0], err)
	}
}

func TestTheAccentAndThePrimaryColourBothNeedThreeToOneOnTheBackground(t *testing.T) {
	for _, field := range []string{"primary", "accent"} {
		theme := designerMock().Theme
		if field == "primary" {
			theme.Primary = "#1a1a1a"
		} else {
			theme.Accent = "#1a1a1a"
		}
		_, err := mergeDesign(designerMock(), designPass{System: "geist", Brief: "x", Theme: &theme}, designLocks{}, "")
		if err == nil || !strings.Contains(err.Error(), "the "+field+" color") {
			t.Errorf("a %s with no contrast was accepted: %v", field, err)
		}
	}
}

func TestEveryThingThePersonSaidOrPinnedLocksTheColoursAndTheLocksStick(t *testing.T) {
	none := spec.MustHaves{}
	for name, dt := range map[string]designTurn{
		"a long hex in a message":  {Said: []string{"make the button #ff3b30"}},
		"a short hex in a message": {Said: []string{"I like #f00 for buttons"}},
		"a hex in an earlier pin":  {Earlier: []MockComment{{Note: "background #000000"}}},
	} {
		if l := locksFor(none, dt); !l.Theme || l.Mood || l.Font || l.Screens {
			t.Errorf("%s: locked %+v, want the theme only", name, l)
		}
	}
	if l := locksFor(none, designTurn{Images: true}); !l.Theme || !l.Mood || !l.Font || !l.Style || l.Screens {
		t.Errorf("a reference image locked %+v, want theme, mood, font and style", l)
	}
	sticky := designLocks{Theme: true, Mood: true, Font: true, Style: true, Screens: true}
	if l := locksFor(none, designTurn{Locked: sticky}); l != sticky {
		t.Errorf("a later quiet turn dropped the locks: %+v", l)
	}
}

func TestTheDesignerSwitchesOffWithOffZeroOrFalse(t *testing.T) {
	on := Options{Designer: true}
	if !on.designerOn() || (Options{}).designerOn() {
		t.Fatal("the option alone does not decide")
	}
	for _, v := range []string{"off", "OFF", " 0 ", "false", "False"} {
		t.Setenv(DesignerOffEnv, v)
		if on.designerOn() {
			t.Errorf("%s=%q left the designer on", DesignerOffEnv, v)
		}
	}
	t.Setenv(DesignerOffEnv, "on")
	if !on.designerOn() {
		t.Errorf("%s=on turned the designer off", DesignerOffEnv)
	}
}
