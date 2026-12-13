package ui

import (
	"fmt"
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
	for name, spec := range map[string]rolecontext.MockUISpec{"shop": shopSpec(), "wedding": weddingSpec(), "landing": landingSpec()} {
		doc := renderDrawnMockUI(spec, spec.Screens[0].ID, "desktop", designBrand, "n", mockNow)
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
		doc := renderDrawnMockUI(plannerMock(), "tasks-matrix", "desktop", design, "n", mockNow)
		if rootColours(doc)["plum"] != want {
			t.Errorf("%s keeps the factory plum", design)
		}
	}
}

func TestADashboardOfThreeScreensOrMoreGetsASideNav(t *testing.T) {
	for name, spec := range map[string]rolecontext.MockUISpec{"planner": plannerMock(), "todo": todoMock()} {
		doc := renderDrawnMockUI(spec, spec.Screens[0].ID, "desktop", "", "n", mockNow)
		if !regexp.MustCompile(`<div class="app"[^>]* data-nav="side"`).MatchString(doc) || strings.Count(doc, `aria-current="page"`) != 1 {
			t.Errorf("%s: %d screens should be a side nav with one current item", name, len(spec.Screens))
		}
	}
	two := todoMock()
	two.Screens = two.Screens[:2]
	for name, spec := range map[string]rolecontext.MockUISpec{"two screens": two, "shop": shopSpec(), "blog": bakeryMock(), "wedding": weddingSpec()} {
		if doc := renderDrawnMockUI(spec, spec.Screens[0].ID, "desktop", "", "n", mockNow); strings.Contains(doc, `data-nav="side"`) {
			t.Errorf("%s keeps its top bar", name)
		}
	}
}

func TestAWholeOfAFewDaysIsOnePipPerDayAndMoneyStaysABar(t *testing.T) {
	streaks := renderDrawnMockUI(sproutSpec(), "streaks", "desktop", designCircuit, "n", mockNow)
	for _, want := range []string{`aria-label="Water: 6 of 7"`, `aria-label="Walking: 7 of 7"`, `aria-label="Stretching: 2 of 7"`} {
		if !strings.Contains(streaks, want) {
			t.Errorf("the streaks lack %q", want)
		}
	}
	if n, on := countOf(streaks, `<div class="seg"`), countOf(streaks, `<i class="on"></i>`); n != 4 || on != 6+4+2+7 {
		t.Errorf("four tallies with %d lit pips, got %d tallies and %d lit", 19, n, on)
	}
	budget := renderDrawnMockUI(plannerMock(), "budget-planner", "desktop", designCircuit, "n", mockNow)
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
	doc := renderDrawnMockUI(weddingSpec(), "rsvp", "desktop", designBrand, "n", mockNow)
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
	both := todoMock()
	both.Screens[1].Items = []rolecontext.MockItem{{Title: "Email", Meta: "ana@example.com", Text: "We only write about the day"}}
	hint := renderDrawnMockUI(both, "new-task", "desktop", designBrand, "n", mockNow)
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
		{renderDrawnMockUI(shopSpec(), "products", "desktop", designBrand, "n", mockNow), `class="shelf" data-k="products" style="--c:3;--cm:3;--cs:2"`},
		{renderDrawnMockUI(landingSpec(), "home", "desktop", designBrand, "n", mockNow), `class="points" data-k="points" style="--c:3;--cm:3;--cs:1"`},
		{renderDrawnMockUI(landingSpec(), "pricing", "desktop", designBrand, "n", mockNow), `class="plans" data-k="plans" style="--c:3;--cm:3;--cs:1"`},
	} {
		if !strings.Contains(c.doc, c.want) {
			t.Errorf("a grid lacks %s", c.want)
		}
	}
}

func TestTheLandingHeroShowsTheProductAndTheBlogLeadsWithAPicture(t *testing.T) {
	home := renderDrawnMockUI(landingSpec(), "home", "desktop", designBrand, "n", mockNow)
	hero := home[strings.Index(home, `data-k="hero"`):strings.Index(home, `class="points"`)]
	if countOf(hero, `class="lp-card"`) != 3 || !strings.Contains(hero, `<rect x="46" y="86" width="34" height="11" rx="3"`) || strings.Contains(hero, "<circle cx=\"108\"") {
		t.Error("the landing hero draws app windows, not a loose circle")
	}
	blog := renderDrawnMockUI(bakeryMock(), "home", "desktop", designBrand, "n", mockNow)
	feat := blog[strings.Index(blog, `class="fr row-toggle"`):strings.Index(blog, `class="cards"`)]
	if !strings.Contains(feat, `class="ft"`) || !strings.Contains(feat, `<svg class="pl"`) {
		t.Error("the featured post has its text and a picture")
	}
	if tag := renderDrawnMockUI(bakeryMock(), "tag-page", "desktop", designBrand, "n", mockNow); strings.Contains(tag, `data-k="featured"`) {
		t.Error("a plain list of two posts has no featured picture")
	}
}

func TestACountdownPutsItsActionBeforeTheClockAndNamesWhatItCountsTo(t *testing.T) {
	doc := renderDrawnMockUI(weddingSpec(), "home", "desktop", designBrand, "n", mockNow)
	action, clock, schedule := strings.Index(doc, ">Send your RSVP<"), strings.Index(doc, `class="clock"`), strings.Index(doc, `class="rows sched"`)
	if !(action > 0 && action < clock && clock < schedule) || countOf(doc, ">Send your RSVP<") != 1 {
		t.Errorf("one action, then the clock, then the day (%d %d %d)", action, clock, schedule)
	}
	if want := fmt.Sprintf(`<p class="when">Counting down to 12 June 2027, 16:00</p>`); !strings.Contains(doc, want) {
		t.Errorf("the clock's caption lacks %q", want)
	}
}

func TestAListSaysHowManyAreDoneAndAFailedRowHasItsOwnShape(t *testing.T) {
	doc := renderDrawnMockUI(todoMock(), "today", "desktop", designCircuit, "n", mockNow)
	for _, want := range []string{`<div class="prog" data-k="progress"><p><b class="num">1 of 4</b> done</p>`, `aria-label="Done: 1 of 4"`} {
		if !strings.Contains(doc, want) {
			t.Errorf("the list lacks %q", want)
		}
	}
	if strings.Index(doc, `class="prog"`) > strings.Index(doc, `class="compose"`) {
		t.Error("the progress sits above the quick add, not between it and the rows")
	}
	bad := doc[strings.Index(doc, `row row-toggle s-bad`):]
	bad = bad[:strings.Index(bad, `</li>`)]
	done := doc[strings.Index(doc, `row row-toggle s-done`):]
	done = done[:strings.Index(done, `</li>`)]
	if !strings.Contains(bad, `M3.5 3.5l5 5`) || strings.Contains(bad, `M2.5 6.5l2.5 2.5`) || !strings.Contains(done, `M2.5 6.5l2.5 2.5`) {
		t.Error("a failed row is marked with a cross and a done row with a tick, so state is not colour alone")
	}
	none := todoMock()
	none.Screens[0].Items = none.Screens[0].Items[1:]
	few := todoMock()
	few.Screens[0].Items = few.Screens[0].Items[:2]
	for name, spec := range map[string]rolecontext.MockUISpec{"nothing done": none, "two rows": few} {
		if strings.Contains(renderDrawnMockUI(spec, "today", "desktop", designCircuit, "n", mockNow), `class="prog"`) {
			t.Errorf("%s: no progress line", name)
		}
	}
}

func TestEveryBlogPostIsACardWithAPicture(t *testing.T) {
	for _, screen := range []string{"home", "tag-page"} {
		doc := renderDrawnMockUI(bakeryMock(), screen, "desktop", designBrand, "n", mockNow)
		posts := doc[strings.Index(doc, `class="cards"`):]
		posts = posts[:strings.Index(posts, `</footer>`)]
		if n, m := countOf(posts, `<svg class="pl"`), countOf(posts, `<article class="story`); n != m || m == 0 {
			t.Errorf("%s: %d pictures for %d posts", screen, n, m)
		}
		for _, card := range strings.Split(posts, `<article class="story`)[1:] {
			if heading := regexp.MustCompile(`<h[23]>`).FindStringIndex(card); heading == nil || strings.Index(card, `<svg class="pl"`) > heading[0] {
				t.Errorf("%s: a post's picture comes after its title", screen)
			}
		}
	}
}

func TestProgressIsOnlyForTaskListsNotInvoicesOrAnInbox(t *testing.T) {
	invoices := rolecontext.MockScreen{ID: "invoices", Name: "Invoices", Headline: "Invoices", Cta: "New invoice", Items: []rolecontext.MockItem{
		{Title: "INV-101", Meta: "Paid"}, {Title: "INV-102", Meta: "Unpaid"}, {Title: "INV-103", Meta: "Paid"}, {Title: "INV-104", Meta: "Sent"}}}
	inbox := rolecontext.MockScreen{ID: "inbox", Name: "Inbox", Headline: "Inbox", Items: []rolecontext.MockItem{
		{Title: "Quarterly report", Meta: "Sent"}, {Title: "Draft reply", Meta: "Draft"}, {Title: "Welcome", Meta: "Received"}}}
	for name, screen := range map[string]rolecontext.MockScreen{"invoices": invoices, "inbox": inbox} {
		spec := plannerMock()
		spec.Screens = []rolecontext.MockScreen{screen}
		doc := renderDrawnMockUI(spec, screen.ID, "desktop", designCircuit, "n", mockNow)
		if strings.Contains(doc, `class="prog"`) {
			t.Errorf("%s: a list of %d rows is not a to-do, so it has no 'x of y done'", name, len(screen.Items))
		}
	}
	spec := plannerMock()
	spec.Screens = []rolecontext.MockScreen{invoices}
	if doc := renderDrawnMockUI(spec, "invoices", "desktop", designCircuit, "n", mockNow); !strings.Contains(doc, "s-done") {
		t.Error("the invoices list should still mark the paid rows as done")
	}
	for name, screen := range map[string]rolecontext.MockScreen{
		"habits": {ID: "today", Name: "Today", Headline: "Today", Cta: "Add habit", Items: sproutSpec().Screens[0].Items},
		"to-do":  {ID: "list", Name: "My to-do", Headline: "My to-do", Items: sproutSpec().Screens[0].Items},
	} {
		spec := plannerMock()
		spec.Screens = []rolecontext.MockScreen{screen}
		if doc := renderDrawnMockUI(spec, screen.ID, "desktop", designCircuit, "n", mockNow); !strings.Contains(doc, `class="prog"`) {
			t.Errorf("%s: a task list says how many are done", name)
		}
	}
}
