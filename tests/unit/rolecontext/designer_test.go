package rolecontext_test

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/omprpc"
	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

type designerFake struct {
	f         *fakeHarness
	answers   [][]map[string]any
	failWith  string
	failAfter int
	status    string
	prompts   []string
	maxCosts  []*float64
	messages  [][]string
	mu        sync.Mutex
}

func (d *designerFake) opts() rolecontext.Options {
	o := d.f.opts("omp")
	o.Designer = true
	o.Session = d.session
	return o
}

func (d *designerFake) session(spec omprpc.Spec) omprpc.Outcome {
	if !strings.Contains(spec.Prompt, "Call the `"+rolecontext.DesignerToolName+"` tool once.") {
		return d.f.session(spec)
	}
	d.mu.Lock()
	n := len(d.prompts)
	d.prompts = append(d.prompts, spec.Prompt)
	d.maxCosts = append(d.maxCosts, spec.MaxCost)
	d.mu.Unlock()
	if d.failWith != "" && n >= d.failAfter {
		return omprpc.Outcome{Status: d.status, Detail: d.failWith, Calls: []omprpc.Call{}}
	}
	if n >= len(d.answers) {
		d.f.t.Fatalf("designer session %d was not expected", n+1)
	}
	var msgs []string
	for _, a := range d.answers[n] {
		ok, msg, _ := spec.OnCall(rolecontext.DesignerToolName, a)
		msgs = append(msgs, msg)
		if ok {
			d.messages = append(d.messages, msgs)
			return omprpc.Outcome{Status: omprpc.StatusAccepted, Turns: 1, Calls: []omprpc.Call{}, Usage: []omprpc.ModelUsage{{Model: "fake", Input: 40, Output: 20}}}
		}
	}
	d.messages = append(d.messages, msgs)
	return omprpc.Outcome{Status: omprpc.StatusRejected, Detail: msgs[len(msgs)-1], Calls: []omprpc.Call{}}
}

func designArgs(edits ...func(map[string]any)) map[string]any {
	m := map[string]any{
		"system": "turbo-12f",
		"brief":  "Type: Geist Sans, body 16/24, Geist Mono for times.\nColour: accent only on the main button.",
	}
	for _, e := range edits {
		e(m)
	}
	return m
}

func nightTheme() map[string]any {
	return map[string]any{
		"background": "#0b0f1a", "surface": "#141a2b", "text": "#f5f7ff", "muted": "#aab4d4",
		"primary": "#e8b84a", "secondary": "#8f9bd0", "accent": "#e8b84a",
	}
}

func TestTheDesignerPassChangesOnlyDesignFieldsAndKeepsTheContextsWords(t *testing.T) {
	h := newHome(t)
	f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027")))}}}
	d := &designerFake{f: f, answers: [][]map[string]any{{designArgs(
		set("second", "geist"), set("mood", "elegant"), set("font", "sans"), set("theme", nightTheme()),
		set("screens", []any{map[string]any{"id": "home", "eyebrow": ""}}),
	)}}}
	res, err := rolecontext.Start(h, "r-1", request, d.opts())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Message, "You want a blog for your bakery") {
		t.Fatalf("the designer changed what the person reads: %q", res.Message)
	}
	c, err := rolecontext.View(h, "r-1")
	if err != nil {
		t.Fatal(err)
	}
	m := c.MockUI
	if m.Mood != "elegant" || m.Font != "sans" || m.Theme.Background != "#0b0f1a" || m.Screens[0].Eyebrow != "" {
		t.Fatalf("the design fields were not applied: %+v", m)
	}
	s := m.Screens[0]
	if m.Template != rolecontext.TemplateCountdown || m.Brand != "Midnight 2027" || s.Headline != "Welcome 2027" ||
		s.Tagline != "Count down with us to midnight." || s.Cta != "Join the party" || s.Target != "2027-01-01T00:00:00" || len(s.Items) != 1 || s.Items[0].Title != "Fireworks" {
		t.Fatalf("the designer touched the Context creator's words or content: %+v", m)
	}
	if c.MockRev != 1 {
		t.Fatalf("one turn made %d mock revisions", c.MockRev)
	}
	for _, want := range []string{
		"## Design direction", "Source: the turbo-12f design system, with Vercel Geist as the second source.", "Geist Mono for times", "accent only on the main button",
	} {
		if !strings.Contains(c.Draft.Design, want) {
			t.Errorf("the design notes lack %q:\n%s", want, c.Draft.Design)
		}
	}
	if len(d.prompts) != 1 || !strings.Contains(d.prompts[0], `"headline":"Welcome 2027"`) || !strings.Contains(d.prompts[0], "<mock_ui>") {
		t.Fatalf("the designer was not given the mock: %v", d.prompts)
	}
}

func TestADesignerAnswerThatBreaksARuleIsRefusedAndTheContextsMockSurvives(t *testing.T) {
	for name, tc := range map[string]struct {
		edit func(map[string]any)
		want string
	}{
		"quiet text too faint": {func(m map[string]any) {
			th := nightTheme()
			th["muted"] = "#2a3350"
			m["theme"] = th
		}, "quiet text"},
		"text unreadable": {func(m map[string]any) {
			th := nightTheme()
			th["text"] = "#2a3350"
			m["theme"] = th
		}, "contrast"},
		"accent invisible": {func(m map[string]any) {
			th := nightTheme()
			th["primary"] = "#10162a"
			m["theme"] = th
		}, "primary color"},
		"a screen that is not in the mock": {set("screens", []any{map[string]any{"id": "pricing", "eyebrow": "x"}}), "not a screen of the mock"},
		"a layout on a countdown":          {set("screens", []any{map[string]any{"id": "home", "layout": "list"}}), "layout"},
		"the same source twice":            {set("second", "turbo-12f"), "second"},
		"a brief that runs on":             {set("brief", strings.Repeat("a", 901)), "brief"},
		"an unknown system":                {set("system", "bootstrap"), "system"},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHome(t)
			f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027")))}}}
			d := &designerFake{f: f, answers: [][]map[string]any{{designArgs(tc.edit)}}}
			if _, err := rolecontext.Start(h, "r-1", request, d.opts()); err != nil {
				t.Fatalf("a refused designer answer failed the Context turn: %v", err)
			}
			if len(d.messages) != 1 || !strings.Contains(strings.ToLower(d.messages[0][0]), tc.want) {
				t.Fatalf("refusal %v lacks %q", d.messages, tc.want)
			}
			c, err := rolecontext.View(h, "r-1")
			if err != nil {
				t.Fatal(err)
			}
			if c.MockUI.Mood != "festive" || c.MockUI.Theme.Background != "#12062b" || c.MockUI.Screens[0].Eyebrow != "Happy New Year" || c.Draft.Design != "" {
				t.Fatalf("the Context creator's turn was not left as it was: %+v design %q", c.MockUI, c.Draft.Design)
			}
		})
	}
}

func TestADesignerSessionThatFailsLeavesTheTurnUntouched(t *testing.T) {
	for name, status := range map[string]string{
		"error":   omprpc.StatusError,
		"timeout": omprpc.StatusTimeout,
		"no call": omprpc.StatusNoCall,
	} {
		t.Run(name, func(t *testing.T) {
			h := newHome(t)
			f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027")))}}}
			d := &designerFake{f: f, failWith: "the model went away", status: status}
			res, err := rolecontext.Start(h, "r-1", request, d.opts())
			if err != nil {
				t.Fatalf("a failed designer session failed the Context turn: %v", err)
			}
			c, err := rolecontext.View(h, "r-1")
			if err != nil || c.MockUI == nil || c.MockUI.Mood != "festive" || c.MockRev != 1 || c.Draft.Design != "" || !strings.Contains(res.Message, "You want a blog for your bakery") {
				t.Fatalf("turn changed: %+v rev %d design %q err %v", c.MockUI, c.MockRev, c.Draft.Design, err)
			}
			if len(d.prompts) != 1 {
				t.Fatalf("the designer ran %d times", len(d.prompts))
			}
		})
	}
}

func TestTheDesignerIsSkippedWhenOffWhenThereIsNoMockAndWhenTheMockDidNotChange(t *testing.T) {
	t.Run("not switched on", func(t *testing.T) {
		h := newHome(t)
		f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027")))}}}
		d := &designerFake{f: f}
		o := d.opts()
		o.Designer = false
		if _, err := rolecontext.Start(h, "r-1", request, o); err != nil {
			t.Fatal(err)
		}
		c, _ := rolecontext.View(h, "r-1")
		if len(d.prompts) != 0 || c.MockUI.Mood != "festive" || c.Draft.Design != "" {
			t.Fatalf("the live path changed with the designer off: %d calls, %+v, %q", len(d.prompts), c.MockUI, c.Draft.Design)
		}
	})
	t.Run("switched off by the environment", func(t *testing.T) {
		t.Setenv(rolecontext.DesignerOffEnv, "off")
		h := newHome(t)
		f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027")))}}}
		d := &designerFake{f: f}
		if _, err := rolecontext.Start(h, "r-1", request, d.opts()); err != nil {
			t.Fatal(err)
		}
		if len(d.prompts) != 0 {
			t.Fatalf("the designer ran with %s=off", rolecontext.DesignerOffEnv)
		}
	})
	t.Run("no mock", func(t *testing.T) {
		h := newHome(t)
		f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1)}}}
		d := &designerFake{f: f}
		if _, err := rolecontext.Start(h, "r-1", request, d.opts()); err != nil {
			t.Fatal(err)
		}
		if len(d.prompts) != 0 {
			t.Fatalf("the designer ran on a turn with no mock")
		}
	})
	for name, second := range map[string]map[string]any{
		"the same mock again": args(t, turn1, withMustHaves(t, turn2Musts), set("mock_ui", countdownMock("Welcome 2027")), set("message", "Thank you. Here is the plan.")),
		"no mock this turn":   completeDraft(t),
	} {
		t.Run(name, func(t *testing.T) {
			h := newHome(t)
			f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027")))}, {second}}}
			d := &designerFake{f: f, answers: [][]map[string]any{{designArgs()}}}
			if _, err := rolecontext.Start(h, "r-1", request, d.opts()); err != nil {
				t.Fatal(err)
			}
			if _, err := rolecontext.Answer(h, "r-1", answerText, d.opts()); err != nil {
				t.Fatal(err)
			}
			if len(d.prompts) != 1 {
				t.Fatalf("the designer ran again on a mock that did not change: %d calls", len(d.prompts))
			}
			c, _ := rolecontext.View(h, "r-1")
			if !strings.Contains(c.Draft.Design, "## Design direction") || strings.Count(c.Draft.Design, "## Design direction") != 1 {
				t.Fatalf("the design brief was lost or doubled on the next turn:\n%s", c.Draft.Design)
			}
		})
	}
}

func TestAPinnedChangeKeepsTheDesignerToTheBriefAndTheBriefIsRewrittenForTheNewMock(t *testing.T) {
	h := newHome(t)
	redrawn := countdownMock("Welcome 2027, with fireworks", set("mood", "dark"))
	f := &fakeHarness{t: t, turns: [][]map[string]any{
		{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027")))},
		{completeDraft(t), completeDraft(t, set("mock_ui", redrawn))},
	}}
	d := &designerFake{f: f, answers: [][]map[string]any{
		{designArgs()},
		{designArgs(set("theme", nightTheme())), designArgs(set("brief", "Type: Geist Sans.\n## Not a heading\nColour: gold accent."))},
	}}
	if _, err := rolecontext.Start(h, "r-1", request, d.opts()); err != nil {
		t.Fatal(err)
	}
	if _, err := rolecontext.AddMockComment(h, "r-1", pin("Make this title gold")); err != nil {
		t.Fatal(err)
	}
	if _, err := rolecontext.SubmitMockComments(h, "r-1", "rosa@example.com"); err != nil {
		t.Fatal(err)
	}
	if _, err := rolecontext.Answer(h, "r-1", answerText, d.opts()); err != nil {
		t.Fatal(err)
	}
	if len(d.prompts) != 2 || !strings.Contains(d.prompts[1], "<pins>") || !strings.Contains(d.prompts[1], "Make this title gold") || !strings.Contains(d.prompts[1], "<locked>") {
		t.Fatalf("the designer was not told about the pin and what is locked:\n%v", d.prompts)
	}
	if len(d.messages[1]) != 2 || !strings.Contains(d.messages[1][0], "leave theme out") {
		t.Fatalf("a re-theme after a pin was accepted: %v", d.messages[1])
	}
	c, _ := rolecontext.View(h, "r-1")
	if c.MockUI.Mood != "dark" || c.MockUI.Theme.Background != "#12062b" {
		t.Fatalf("the designer overrode what the person pinned: %+v", c.MockUI)
	}
	design := c.Draft.Design
	if strings.Count(design, "## Design direction") != 1 || !strings.Contains(design, "gold accent") || strings.Contains(design, "Geist Mono for times") || strings.Contains(design, "## Not a heading") {
		t.Fatalf("the brief was not replaced by the one for the new mock:\n%s", design)
	}
}

func TestTheDesignersBriefAndTheContextsDesignNotesLiveSideBySide(t *testing.T) {
	h := newHome(t)
	f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027")), func(m map[string]any) {
		m["change"].(map[string]any)["design"] = "Warm cream page, caramel buttons, 16 px text.\n\n## Footer\n\nOne line of small text."
	})}}}
	d := &designerFake{f: f, answers: [][]map[string]any{{designArgs()}}}
	if _, err := rolecontext.Start(h, "r-1", request, d.opts()); err != nil {
		t.Fatal(err)
	}
	c, _ := rolecontext.View(h, "r-1")
	design := c.Draft.Design
	if !strings.HasPrefix(design, "Warm cream page") || !strings.Contains(design, "## Footer\n\nOne line of small text.") || !strings.HasSuffix(design, "accent only on the main button.") {
		t.Fatalf("the Context creator's notes were not kept in front of the brief:\n%s", design)
	}
	if !strings.Contains(d.prompts[0], "<design_notes>\nWarm cream page") {
		t.Fatalf("the designer did not read the Context creator's notes:\n%s", d.prompts[0])
	}
}

func withDesignNotes(notes string) func(map[string]any) {
	return func(m map[string]any) { m["change"].(map[string]any)["design"] = notes }
}

func TestAStaleBriefNeverSurvivesARedrawTheDesignerDidNotAnswer(t *testing.T) {
	const oldBlock = "## Design direction\n\nSource: the turbo-12f design system.\nOLD-PALETTE: gold on night blue."
	for name, tc := range map[string]struct {
		off      bool
		failWith string
		second   []map[string]any
	}{
		"refused": {second: []map[string]any{designArgs(set("second", "turbo-12f"))}},
		"failed":  {failWith: "the model went away", second: nil},
		"off":     {off: true},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHome(t)
			redrawn := countdownMock("Welcome 2027, with fireworks", set("mood", "dark"))
			f := &fakeHarness{t: t, turns: [][]map[string]any{
				{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027")))},
				{completeDraft(t), completeDraft(t, set("mock_ui", redrawn), withDesignNotes("Warm cream.\n\n"+oldBlock))},
			}}
			d := &designerFake{f: f, answers: [][]map[string]any{{designArgs(set("brief", "Type: Geist.\nOLD-PALETTE: gold on night blue."))}, tc.second},
				failWith: tc.failWith, failAfter: 1, status: omprpc.StatusError}
			if _, err := rolecontext.Start(h, "r-1", request, d.opts()); err != nil {
				t.Fatal(err)
			}
			if _, err := rolecontext.AddMockComment(h, "r-1", pin("Make it moodier")); err != nil {
				t.Fatal(err)
			}
			if _, err := rolecontext.SubmitMockComments(h, "r-1", "rosa@example.com"); err != nil {
				t.Fatal(err)
			}
			o := d.opts()
			o.Designer = !tc.off
			if _, err := rolecontext.Answer(h, "r-1", answerText, o); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(f.specs[1].Prompt, "OLD-PALETTE") {
				t.Fatal("the Context creator was shown the factory's own design section")
			}
			c, _ := rolecontext.View(h, "r-1")
			if strings.Contains(c.Draft.Design, "OLD-PALETTE") || strings.Contains(c.Draft.Design, "## Design direction") || !strings.HasPrefix(c.Draft.Design, "Warm cream.") {
				t.Fatalf("the old brief outlived the mock it described:\n%s", c.Draft.Design)
			}
			if c.MockUI.Mood != "dark" {
				t.Fatalf("the redrawn mock was not kept: %+v", c.MockUI)
			}
		})
	}
}

func TestAPinnedColourStaysPinnedOnTheTurnsAfterIt(t *testing.T) {
	h := newHome(t)
	f := &fakeHarness{t: t, turns: [][]map[string]any{
		{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027")))},
		{completeDraft(t), completeDraft(t, set("mock_ui", countdownMock("Welcome 2027, with fireworks", set("mood", "dark"))))},
		{completeDraft(t, set("mock_ui", countdownMock("Welcome 2027, again", set("mood", "dark"))))},
	}}
	d := &designerFake{f: f, answers: [][]map[string]any{
		{designArgs()},
		{designArgs()},
		{designArgs(set("theme", nightTheme())), designArgs()},
	}}
	if _, err := rolecontext.Start(h, "r-1", request, d.opts()); err != nil {
		t.Fatal(err)
	}
	if _, err := rolecontext.AddMockComment(h, "r-1", pin("Black background, red button #ff3b30")); err != nil {
		t.Fatal(err)
	}
	if _, err := rolecontext.SubmitMockComments(h, "r-1", "rosa@example.com"); err != nil {
		t.Fatal(err)
	}
	if _, err := rolecontext.Answer(h, "r-1", answerText, d.opts()); err != nil {
		t.Fatal(err)
	}
	if _, err := rolecontext.Answer(h, "r-1", "yes", d.opts()); err != nil {
		t.Fatal(err)
	}
	if len(d.prompts) != 3 || !strings.Contains(d.prompts[2], "<locked>") || !strings.Contains(d.prompts[2], "theme") || !strings.Contains(d.prompts[2], "#ff3b30") {
		t.Fatalf("the third turn's designer was not told about the pin:\n%v", d.prompts[len(d.prompts)-1])
	}
	if len(d.messages[2]) != 2 || !strings.Contains(d.messages[2][0], "leave theme out") {
		t.Fatalf("a later turn re-themed what the person pinned: %v", d.messages[2])
	}
	c, _ := rolecontext.View(h, "r-1")
	if c.MockUI.Theme.Background != "#12062b" {
		t.Fatalf("the pinned look was lost: %+v", c.MockUI.Theme)
	}
}

func TestAColourNamedInAMessageLocksTheThemeButNotTheRest(t *testing.T) {
	h := newHome(t)
	f := &fakeHarness{t: t, turns: [][]map[string]any{
		{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027")))},
		{completeDraft(t, set("mock_ui", countdownMock("Welcome 2027, again")))},
	}}
	d := &designerFake{f: f, answers: [][]map[string]any{{designArgs()}, {designArgs(set("theme", nightTheme())), designArgs(set("mood", "elegant"))}}}
	if _, err := rolecontext.Start(h, "r-1", request, d.opts()); err != nil {
		t.Fatal(err)
	}
	if _, err := rolecontext.Answer(h, "r-1", answerText+" Our brand red is #ff3b30.", d.opts()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(d.prompts[1], "Leave out: theme.") || !strings.Contains(d.messages[1][0], "leave theme out") {
		t.Fatalf("a hex color in the person's message did not lock the theme: %v %v", d.prompts[1], d.messages[1])
	}
	if c, _ := rolecontext.View(h, "r-1"); c.MockUI.Mood != "elegant" || c.MockUI.Theme.Background != "#12062b" {
		t.Fatalf("the unlocked mood was not applied, or the theme moved: %+v", c.MockUI)
	}
}

func TestAReferenceImageOnTheFirstTurnLocksTheLookBeforeAnyMockExists(t *testing.T) {
	h := newHome(t)
	f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027")))}}}
	d := &designerFake{f: f, answers: [][]map[string]any{{designArgs(set("theme", nightTheme())), designArgs()}}}
	o := d.opts()
	o.Images = []string{writeTestPNG(t, t.TempDir(), "reference.png")}
	if _, err := rolecontext.Start(h, "r-1", request, o); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(d.prompts[0], "Leave out: font, mood, style, theme.") || !strings.Contains(d.messages[0][0], "leave theme out") {
		t.Fatalf("a reference image did not lock the look: %v %v", d.prompts[0], d.messages[0])
	}
	if c, _ := rolecontext.View(h, "r-1"); c.MockUI.Theme.Background != "#12062b" {
		t.Fatalf("the designer re-themed the person's reference: %+v", c.MockUI.Theme)
	}
}

func TestADesignerThatChangedTheThemeMakesTheBriefOverrideTheNotesAbove(t *testing.T) {
	h := newHome(t)
	f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027")), withDesignNotes("Palette: purple #7c3aed on #12062b."))}}}
	d := &designerFake{f: f, answers: [][]map[string]any{{designArgs(set("theme", nightTheme()), set("mood", "elegant"))}}}
	if _, err := rolecontext.Start(h, "r-1", request, d.opts()); err != nil {
		t.Fatal(err)
	}
	c, _ := rolecontext.View(h, "r-1")
	design := c.Draft.Design
	for _, want := range []string{
		"Palette: purple #7c3aed on #12062b.", "replace any colour, mood, font style, art style or layout named in the notes above",
		"Colour: background #0b0f1a, surface #141a2b, text #f5f7ff", "Mood: elegant.",
	} {
		if !strings.Contains(design, want) {
			t.Errorf("design.md lacks %q:\n%s", want, design)
		}
	}
	if strings.Index(design, "Palette: purple") > strings.Index(design, "Colour: background") {
		t.Fatalf("the override comes before the notes it overrides:\n%s", design)
	}
}

func TestTheDesignerSharesTheTurnsCostCapAndItsTimeCountsInTheTurn(t *testing.T) {
	capped := func(limit float64) (*designerFake, rolecontext.Options) {
		f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027")))}}}
		d := &designerFake{f: f, answers: [][]map[string]any{{designArgs()}}}
		o := d.opts()
		o.MaxCost = &limit
		return d, o
	}
	d, o := capped(1.0)
	if _, err := rolecontext.Start(newHome(t), "r-1", request, o); err != nil {
		t.Fatal(err)
	}
	if len(d.maxCosts) != 1 || d.maxCosts[0] == nil || *d.maxCosts[0] < 0.98 || *d.maxCosts[0] > 0.995 {
		t.Fatalf("the designer got a full cap instead of what the turn had left: %v", d.maxCosts)
	}
	h := newHome(t)
	d, o = capped(0.005)
	if _, err := rolecontext.Start(h, "r-1", request, o); err != nil {
		t.Fatal(err)
	}
	if c, _ := rolecontext.View(h, "r-1"); len(d.prompts) != 0 || c.Draft.Design != "" {
		t.Fatalf("the designer ran after the turn used its cap: %d calls, %q", len(d.prompts), c.Draft.Design)
	}

	worked := func(on bool) int {
		f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027")))}}}
		d := &designerFake{f: f, answers: [][]map[string]any{{designArgs()}}}
		o := d.opts()
		o.Designer = on
		tick := 0
		o.Now = func() time.Time {
			tick++
			return time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC).Add(time.Duration(tick) * 10 * time.Second)
		}
		h := newHome(t)
		if _, err := rolecontext.Start(h, "r-1", request, o); err != nil {
			t.Fatal(err)
		}
		c, _ := rolecontext.View(h, "r-1")
		return c.Messages[len(c.Messages)-1].Trace.Worked
	}
	if with, without := worked(true), worked(false); with <= without {
		t.Fatalf("the turn's time leaves out the designer: %d s with, %d s without", with, without)
	}
}

func TestTheContextCreatorMaySetAnArtStyleAndTheFactoryRefusesOneThePageCannotCarry(t *testing.T) {
	h := newHome(t)
	f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027", set("style", "art-deco"))))}}}
	if _, err := rolecontext.Start(h, "r-1", request, f.opts("omp")); err != nil {
		t.Fatal(err)
	}
	if c, _ := rolecontext.View(h, "r-1"); c.MockUI == nil || c.MockUI.Style != "art-deco" {
		t.Fatalf("the style was not kept: %+v", c.MockUI)
	}
	for name, tc := range map[string]struct {
		edit func(map[string]any)
		want string
	}{
		"a light style on the dark night theme": {set("style", "editorial"), "drawn on a light page"},
		"an id outside the catalogue":           {set("style", "cubism"), "style"},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHome(t)
			f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027", tc.edit)))}}}
			if _, err := rolecontext.Start(h, "r-1", request, f.opts("omp")); err == nil {
				t.Fatal("the draft was accepted")
			}
			if len(f.messages) == 0 || !strings.Contains(strings.ToLower(strings.Join(f.messages[0], "\n")), tc.want) {
				t.Fatalf("refusal %v lacks %q", f.messages, tc.want)
			}
		})
	}
}

func TestTheDesignerMayChangeTheStyleAndTheBriefNamesIt(t *testing.T) {
	h := newHome(t)
	f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027", set("style", "terminal"))))}}}
	d := &designerFake{f: f, answers: [][]map[string]any{{designArgs(set("style", "art-deco"), set("brief", "Gold on warm black because it is a gala night."))}}}
	if _, err := rolecontext.Start(h, "r-1", request, d.opts()); err != nil {
		t.Fatal(err)
	}
	c, _ := rolecontext.View(h, "r-1")
	if c.MockUI.Style != "art-deco" {
		t.Fatalf("the creator's style was not changed: %q", c.MockUI.Style)
	}
	for _, want := range []string{"replace any colour, mood, font style, art style or layout", "Art style: Art deco (warm black and gold foil", "gala night"} {
		if !strings.Contains(c.Draft.Design, want) {
			t.Errorf("design.md lacks %q:\n%s", want, c.Draft.Design)
		}
	}
	if !strings.Contains(d.prompts[0], `"style":"terminal"`) {
		t.Errorf("the designer was not shown the creator's style: %s", d.prompts[0])
	}
}

func TestAStyleThePersonNamedInAMessageIsLockedAgainstTheDesigner(t *testing.T) {
	h := newHome(t)
	f := &fakeHarness{t: t, turns: [][]map[string]any{
		{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027", set("style", "terminal"))))},
		{completeDraft(t, set("mock_ui", countdownMock("Welcome 2027, again", set("style", "terminal"))))},
	}}
	d := &designerFake{f: f, answers: [][]map[string]any{{designArgs()}, {designArgs(set("style", "art-deco")), designArgs(set("mood", "elegant"))}}}
	if _, err := rolecontext.Start(h, "r-1", request, d.opts()); err != nil {
		t.Fatal(err)
	}
	if _, err := rolecontext.Answer(h, "r-1", answerText+" Make it look like a hacker terminal.", d.opts()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(d.prompts[1], "Leave out: style.") || !strings.Contains(d.messages[1][0], "leave style out") {
		t.Fatalf("a style named in a message did not lock the style: %v %v", d.prompts[1], d.messages[1])
	}
	if c, _ := rolecontext.View(h, "r-1"); c.MockUI.Style != "terminal" || c.MockUI.Mood != "elegant" {
		t.Fatalf("the style moved, or the unlocked mood was not applied: %+v", c.MockUI)
	}
}

func TestAReferenceImageLocksTheStyleAndAGroundTheThemeCannotCarryIsRefused(t *testing.T) {
	h := newHome(t)
	f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027")))}}}
	d := &designerFake{f: f, answers: [][]map[string]any{{designArgs(set("style", "art-deco")), designArgs()}}}
	o := d.opts()
	o.Images = []string{writeTestPNG(t, t.TempDir(), "reference.png")}
	if _, err := rolecontext.Start(h, "r-1", request, o); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(d.messages[0][0], "leave style out") {
		t.Fatalf("a reference image did not lock the style: %v", d.messages[0])
	}
	if c, _ := rolecontext.View(h, "r-1"); c.MockUI.Style != "" {
		t.Fatalf("the designer styled the person's reference: %q", c.MockUI.Style)
	}

	h = newHome(t)
	f = &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1, set("mock_ui", countdownMock("Welcome 2027")))}}}
	d = &designerFake{f: f, answers: [][]map[string]any{{designArgs(set("style", "editorial"))}}}
	if _, err := rolecontext.Start(h, "r-1", request, d.opts()); err != nil {
		t.Fatal(err)
	}
	if len(d.messages) != 1 || !strings.Contains(d.messages[0][0], "drawn on a light page") {
		t.Fatalf("a light style on a dark theme was not refused: %v", d.messages)
	}
	if c, _ := rolecontext.View(h, "r-1"); c.MockUI.Style != "" {
		t.Fatalf("the refused style was kept: %q", c.MockUI.Style)
	}
}
