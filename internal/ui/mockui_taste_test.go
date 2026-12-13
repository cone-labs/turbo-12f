package ui

import (
	"regexp"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/design/tokens"
	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

var rootVar = regexp.MustCompile(`--([a-z-]+):(#[0-9a-f]{6})[;}]`)

func rootColours(doc string) map[string]string {
	root := doc[strings.Index(doc, ":root{") : strings.Index(doc, "}")+1]
	out := map[string]string{}
	for _, m := range rootVar.FindAllStringSubmatch(root, -1) {
		out[m[1]] = m[2]
	}
	return out
}

func TestEveryDesignKeepsItsTextReadable(t *testing.T) {
	everyScreen(t, func(t *testing.T, name string, spec rolecontext.MockUISpec, screen, design, device, doc string) {
		if device != "desktop" {
			return
		}
		v := rootColours(doc)
		id := name + "/" + screen + "/" + design
		if v["bg"] == "" || v["on-p"] == "" || v["ok"] == "" {
			t.Fatalf("%s: the stylesheet names no colours to check", id)
		}
		for _, p := range []struct{ what, fg, bg string }{
			{"text on the page", "text", "bg"}, {"muted text on the page", "muted", "bg"}, {"text on a field", "text", "field"},
			{"muted text on a field", "muted", "field"}, {"button label on its fill", "on-p", "primary"}, {"link on the page", "primary", "bg"},
			{"status words: done", "ok", "bg"}, {"status words: needs attention", "bad", "bg"},
		} {
			if got := rolecontext.Contrast(v[p.fg], v[p.bg]); got < 4.5 {
				t.Errorf("%s: %s is %.2f:1 (%s on %s), AA needs 4.5", id, p.what, got, v[p.fg], v[p.bg])
			}
		}
	})
}

func TestProjectColoursDrawTheDividerInTheProjectsOwnColour(t *testing.T) {
	for name, spec := range map[string]rolecontext.MockUISpec{"landing": physioLanding(), "wedding": calmed(weddingSpec()), "shop": calmed(shopSpec())} {
		doc := renderMockUI(spec, spec.Screens[0].ID, "desktop", designBrand, "n", mockNow)
		want := mix(spec.Theme.Background, spec.Theme.Primary, .4)
		if got := rootColours(doc)["plum"]; got != want {
			t.Errorf("%s: the divider is %s, want %s from the project's own primary", name, got, want)
		}
		for _, factory := range []string{tokens.Light.PlumRule, tokens.Dark.PlumRule} {
			if strings.Contains(doc, "--plum:"+factory) {
				t.Errorf("%s: the project's page carries the factory plum %s", name, factory)
			}
		}
	}
	for design, want := range map[string]string{designCircuit: tokens.Dark.PlumRule, designPaddock: tokens.Light.PlumRule} {
		doc := renderMockUI(calmed(plannerMock()), "tasks-matrix", "desktop", design, "n", mockNow)
		if rootColours(doc)["plum"] != want {
			t.Errorf("%s keeps the factory plum", design)
		}
	}
}

func TestAWholeOfAFewDaysIsOnePipPerDayAndMoneyStaysABar(t *testing.T) {
	streaks := renderMockUI(composed(sproutSpec()), "streaks", "desktop", designCircuit, "n", mockNow)
	for _, want := range []string{`aria-label="Water: 6 of 7"`, `aria-label="Walking: 7 of 7"`, `aria-label="Stretching: 2 of 7"`} {
		if !strings.Contains(streaks, want) {
			t.Errorf("the streaks lack %q", want)
		}
	}
	if n, on := countOf(streaks, `<div class="seg"`), countOf(streaks, `<i class="on"></i>`); n != 4 || on != 6+4+2+7 {
		t.Errorf("four tallies with %d lit pips, got %d tallies and %d lit", 19, n, on)
	}
	budget := renderMockUI(composed(plannerMock()), "budget-planner", "desktop", designCircuit, "n", mockNow)
	if strings.Contains(budget, `class="seg"`) || countOf(budget, `class="bar"`) != 5 {
		t.Error("a budget is dollars against a limit: one total bar and one bar per line")
	}
	for _, q := range []quantity{{Value: 3, Max: 30, Ratio: true}, {Value: 1, Max: 1, Ratio: true}, {Value: 3, Max: 7, Unit: "$", Ratio: true}, {Value: 2.5, Max: 7, Ratio: true}} {
		if wholeDays(q) {
			t.Errorf("%+v is not a small whole number of days", q)
		}
	}
}

func TestFormFieldsFillTheirRowsAndAHintIsThePlaceholder(t *testing.T) {
	doc := renderMockUI(calmed(weddingSpec()), "rsvp", "desktop", designBrand, "n", mockNow)
	form := doc[strings.Index(doc, `class="form"`):]
	for _, want := range []string{
		`<div class="fld"><span class="lbl">Full name</span>`, `<div class="fld"><span class="lbl">Guests</span>`,
		`<div class="fld wide"><span class="lbl">Dietary needs</span><div class="inp">Anything the kitchen should know</div></div>`,
		`<div class="fld tall"><span class="lbl">Message</span><div class="inp">A note for the couple</div></div>`, `class="btn lg">Send reply`,
	} {
		if !strings.Contains(form, want) {
			t.Errorf("the reservation form lacks %q", want)
		}
	}
	if strings.Contains(form, "<small>") {
		t.Error("a field with only a hint has no caption under an empty box")
	}
	both := calmed(todoMock())
	both.Screens[1].Items = []rolecontext.MockItem{{Title: "Email", Meta: "ana@example.com", Text: "We only write about the day"}}
	hint := renderMockUI(both, "new-task", "desktop", designBrand, "n", mockNow)
	if !strings.Contains(hint, `<div class="inp">ana@example.com</div><small>We only write about the day</small>`) {
		t.Error("a field with a value keeps the value in the box and its hint under it")
	}
}

func TestGridsNeverLeaveAnOrphanRowWhenTheCountAllowsIt(t *testing.T) {
	for n := 1; n <= 12; n++ {
		wide, mid := gridCols(n)
		if n <= 4 || n%3 == 0 || n%4 == 0 {
			if n%wide != 0 {
				t.Errorf("%d items in %d columns leave an orphan row", n, wide)
			}
		}
		if mid > wide || mid > 3 || mid < 1 {
			t.Errorf("%d items: %d wide, %d at tablet width", n, wide, mid)
		}
	}
	for _, c := range []struct {
		doc, want string
	}{
		{renderMockUI(physioLanding(), "home", "desktop", designBrand, "n", mockNow), `class="points" data-k="points" style="--c:3;--cm:3;--cs:1"`},
		{renderMockUI(physioLanding(), "prices", "desktop", designBrand, "n", mockNow), `class="plans" data-k="plans" style="--c:3;--cm:3;--cs:1"`},
	} {
		if !strings.Contains(c.doc, c.want) {
			t.Errorf("a grid lacks %s", c.want)
		}
	}
}
