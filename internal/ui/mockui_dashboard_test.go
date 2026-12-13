package ui

import (
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func TestABarSaysWhereItStandsByItsFill(t *testing.T) {
	for _, c := range []struct {
		pct  float64
		over bool
		want string
	}{{26, false, `<i style=`}, {79.9, false, `<i style=`}, {82, false, `<i class="warn"`}, {99.5, false, `<i class="warn"`}, {100, false, `<i class="full"`}, {104, true, `<i class="over"`}} {
		if got := bar(c.pct, c.over, "x"); !strings.Contains(got, c.want) {
			t.Errorf("%.1f%% is drawn %s, want %s", c.pct, got, c.want)
		}
	}
}

// A quantity read "25 kg" as 25 thousand, so a pantry of flour drew bars that were empty.
func TestAUnitThatStartsWithKIsNotAThousand(t *testing.T) {
	q, ok := quantityOf("18 / 25 kg")
	if !ok || q.Value != 18 || q.Max != 25 {
		t.Errorf("18 / 25 kg read as %+v", q)
	}
	if q, _ := quantityOf("$1.2k / $5k"); q.Value != 1200 || q.Max != 5000 {
		t.Errorf("$1.2k / $5k read as %+v", q)
	}
}

func TestTheRailCountsListsKeepsTheBudgetInViewAndPinsSettings(t *testing.T) {
	doc := renderDrawnMockUI(plannerView(householdSpec()), "tasks", "desktop", designPaddock, "n", mockNow)
	rail := doc[strings.Index(doc, `<header class="tb"`):strings.Index(doc, `</header>`)]
	for _, want := range []string{`<span class="nl">Tasks</span><span class="ct num">5</span>`, `<span class="nl">Home projects</span><span class="ct num">6</span>`, `<div class="rk" data-k="keys"><span>Budget</span><b class="num">$240 left</b></div>`, `role="separator"`} {
		if !strings.Contains(rail, want) {
			t.Errorf("the rail lacks %q", want)
		}
	}
	if strings.Contains(rail, `Budget</span><span class="ct`) || strings.Contains(rail, `Settings</span><span class="ct`) {
		t.Error("a budget and the settings are not lists of things, so they carry no count")
	}
	if sep, settings, projects := strings.Index(rail, `role="separator"`), strings.Index(rail, `>Settings</span>`), strings.Index(rail, `Home projects`); !(projects < sep && sep < settings) {
		t.Errorf("settings sit under the separator at the foot of the rail (%d %d %d)", projects, sep, settings)
	}
	if strings.Count(rail, `aria-current="page"`) != 1 {
		t.Error("one current screen in the rail")
	}
}

func TestAMoneyRowIsWhatIsUsedWhatItIsOutOfAndWhatIsLeft(t *testing.T) {
	doc := renderDrawnMockUI(plannerView(householdSpec()), "budget", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{
		`<span class="amt num">$682</span><span class="of num">of $730 limit</span><span class="pill num ok">$48 left</span>`,
		`<span class="pill num bad">-$22 over</span>`, `<span class="pill num zero">$0</span>`,
		`<p class="lf"><strong class="num">$240</strong><span>left</span></p>`,
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("the budget lacks %q", want)
		}
	}
	for want, n := range map[string]int{`<i class="warn"`: 3, `<i class="over"`: 1, `<i class="full"`: 2} {
		if got := strings.Count(doc, want); got != n {
			t.Errorf("%d bars are %s, want %d (two rows and the total are past 80%%, so warn; 80%% and over is a warning, all of it is settled, past it is over)", got, want, n)
		}
	}
}

func TestAToDoListIsBandedByWhatIsOpenAndWhatIsDone(t *testing.T) {
	doc := renderDrawnMockUI(plannerView(householdSpec()), "tasks", "desktop", designPaddock, "n", mockNow)
	for _, want := range []string{`<h2 class="band">`, `<span>Tasks</span><span class="n">4</span>`, `<span>Done</span><span class="n">1</span>`} {
		if !strings.Contains(doc, want) {
			t.Errorf("the list lacks %q", want)
		}
	}
	if strings.Count(doc, `class="rows tl"`) != 2 {
		t.Error("two bands of rows, open and done")
	}
	flat := renderDrawnMockUI(plannerView(studioSpec()), "invoices", "desktop", designPaddock, "n", mockNow)
	if strings.Contains(flat, `class="band"`) {
		t.Error("invoices are not a task list, so they are one run of rows")
	}
	grouped := renderDrawnMockUI(bakerySpec(), "orders", "desktop", designPaddock, "n", mockNow)
	if !strings.Contains(grouped, `class="cols"`) {
		t.Error("orders that name their stage are board columns")
	}
}

func TestTheDayIsThreeRemPerHourAndShowsNowOnlyWhenItIsToday(t *testing.T) {
	today := renderDrawnMockUI(plannerView(householdSpec()), "today", "desktop", designPaddock, "n", mockNow)
	if !strings.Contains(today, `style="--hh:48px"`) || !strings.Contains(today, `<li class="now" style="top:48.0px" aria-hidden="true">`) {
		t.Error("an hour is 48px and the line for now sits at 09:00")
	}
	other := renderDrawnMockUI(bakerySpec(), "deliveries", "desktop", designPaddock, "n", mockNow)
	if strings.Contains(other, `class="now"`) {
		t.Error("a day that is not today has no line for now")
	}
}

func TestTheSummaryNamesTheUnitItsRowsShare(t *testing.T) {
	doc := renderDrawnMockUI(plannerView(studioSpec()), "hours", "desktop", designPaddock, "n", mockNow)
	if !strings.Contains(doc, `<b>112</b><span>of 160 hours in total</span>`) {
		t.Errorf("the total of hours does not say hours: %.400q", doc[strings.Index(doc, `data-k="total"`):])
	}
}

func TestAPhoneAppHasOnePillOfFourTabsAndOneRoundAddButton(t *testing.T) {
	doc := renderDrawnMockUI(quillSpec(), "today", "mobile", designPaddock, "n", mockNow)
	tabs := doc[strings.Index(doc, `class="tabbar"`):]
	tabs = tabs[:strings.Index(tabs, `</nav>`)]
	if strings.Count(tabs, `<a`) != 4 || strings.Count(tabs, `aria-current="page"`) != 1 {
		t.Errorf("a pill of four tabs with one current: %s", tabs)
	}
	if strings.Count(doc, `class="fab"`) != 1 || strings.Count(doc, `aria-label="Add a task"`) != 1 {
		t.Error("one round add button, named by the screen's action")
	}
	if primaryButtons(doc) != 0 || strings.Contains(doc, `class="compose"`) || strings.Contains(doc, `class="status"`) {
		t.Error("the add button replaces the header button and the quick add, and the phone draws no fake status bar")
	}
	if !strings.Contains(doc, `<div class="gl-cards" data-k="progress">`) || !strings.Contains(doc, `aria-label="Done: 2 of 6"`) {
		t.Error("the phone shows progress as a ring with the count in the day's cards")
	}
	// five screens: the window slides so the screen being shown is always one of the four
	for _, id := range []string{"today", "calendar", "projects", "stats", "settings"} {
		d := renderDrawnMockUI(quillSpec(), id, "mobile", designPaddock, "n", mockNow)
		tabs := d[strings.Index(d, `class="tabbar"`):]
		tabs = tabs[:strings.Index(tabs, `</nav>`)]
		if !regexp.MustCompile(`class="on" aria-current="page" href="[^"]*screen=` + id + `&`).MatchString(tabs) {
			t.Errorf("%s is not in the pill: %s", id, tabs)
		}
	}
	form := renderDrawnMockUI(sproutPlaySpec(), "new-habit", "mobile", designPaddock, "n", mockNow)
	if strings.Contains(form, `class="fab"`) || !strings.Contains(form, `class="btn lg">Save habit`) {
		t.Error("a form saves with its own button, not the round add button")
	}
}

func TestThePlayfulFlavourDrawsTheSameAppAtEveryWidth(t *testing.T) {
	for _, device := range []string{"desktop", "tablet", "mobile"} {
		doc := renderDrawnMockUI(sproutPlaySpec(), "today", device, designBrand, "n", mockNow)
		if !strings.Contains(doc, `data-flavour="play"`) || !strings.Contains(doc, `class="scene"`) || !strings.Contains(styleOf(doc), `border-radius:999px;background:var(--bg)`) {
			t.Errorf("%s: a playful app is rows as pills over a scene", device)
		}
	}
	calm := renderDrawnMockUI(quillSpec(), "today", "desktop", designBrand, "n", mockNow)
	if strings.Contains(calm, `class="scene"`) || strings.Contains(calm, `data-flavour="play"`) {
		t.Error("a calm app has no scene and no pills")
	}
	done := func(n int) string {
		spec := sproutPlaySpec()
		for i := range spec.Screens[0].Items {
			spec.Screens[0].Items[i].Emoji = ""
			if i < n {
				spec.Screens[0].Items[i].Emoji = "✅"
			}
		}
		return renderDrawnMockUI(spec, "today", "desktop", designBrand, "n", mockNow)
	}
	if !strings.Contains(done(0), `aria-label="A tree grown to 0 of 5"`) || !strings.Contains(done(5), `aria-label="A tree grown to 5 of 5"`) || done(0) == done(5) {
		t.Error("the tree grows with what is done")
	}
}

func TestOnlyTheTwoAppTemplatesGetTheDockedRail(t *testing.T) {
	phone := renderDrawnMockUI(quillSpec(), "today", "desktop", designPaddock, "n", mockNow)
	if !regexp.MustCompile(`<div class="app"[^>]* data-nav="side"`).MatchString(phone) || strings.Contains(phone, `class="phone"`) {
		t.Error("the phone app at desktop width is a side nav and a panel, never a phone")
	}
	for name, spec := range map[string]rolecontext.MockUISpec{"shop": shopSpec(), "blog": bakeryMock(), "wedding": weddingSpec()} {
		doc := renderDrawnMockUI(spec, spec.Screens[len(spec.Screens)-1].ID, "desktop", designBrand, "n", mockNow)
		if strings.Contains(doc, `data-shell=`) || strings.Contains(doc, `class="rk"`) {
			t.Errorf("%s takes the app's shell", name)
		}
	}
}
