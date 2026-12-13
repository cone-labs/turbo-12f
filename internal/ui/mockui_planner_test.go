package ui

import (
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func TestATaskDetailIsReadIntoTheCellsOfARow(t *testing.T) {
	got := parseTask(tk("Call the plumber", "Home renovation · call", "Yesterday 09:30 · 1h 30m · every Monday · waiting"))
	if got.time != "09:30" || got.date != "Yesterday" || !got.late || got.est != "1h 30m" || got.project != "Home renovation" || got.every != "every Monday" {
		t.Errorf("the detail was read as %+v", got)
	}
	if strings.Join(got.labels, ",") != "call,waiting" {
		t.Errorf("labels %v, want call and waiting", got.labels)
	}
	if long := parseTask(tk("Renew", "Reference is on the paper letter, ask Sam.", "")); long.project != "" || long.note == "" {
		t.Errorf("a sentence became a project: %+v", long)
	}
	if over := parseTask(tk("Pay", "", "Overdue · Dec 8")); over.date != "Dec 8" || !over.late {
		t.Errorf("a dated overdue task lost its date or its lateness: %+v", over)
	}
}

func TestEveryBandOfAListSharesOneSetOfColumns(t *testing.T) {
	doc := renderDrawnMockUI(openTodoSpec(), "upcoming", "desktop", designBrand, "n", mockNow)
	cols := regexp.MustCompile(`--cols:([^"]+)"`).FindAllStringSubmatch(doc, -1)
	if len(cols) < 3 {
		t.Fatalf("the upcoming list has %d bands, want 3", len(cols))
	}
	for _, c := range cols[1:] {
		if c[1] != cols[0][1] {
			t.Errorf("bands use different columns: %q and %q", cols[0][1], c[1])
		}
	}
}

func TestFailedTasksSayLateInWordsNotOnlyInColour(t *testing.T) {
	doc := renderDrawnMockUI(openTodoSpec(), "today", "desktop", designBrand, "n", mockNow)
	if !strings.Contains(doc, `class="mk p1"`) || !strings.Contains(doc, `<span class="sr">Needs attention. </span>`) || !strings.Contains(doc, `<span class="dt late">`) {
		t.Error("a late task is not a filled red ring with a late date and a status for a screen reader")
	}
}

func TestOnlyATaskAppGetsThePlannerRailAndAFinanceAppDoesNot(t *testing.T) {
	task := renderDrawnMockUI(openTodoSpec(), "today", "desktop", designBrand, "n", mockNow)
	if !strings.Contains(task, " data-planner") || !strings.Contains(task, `class="mw"`) || !strings.Contains(task, `data-k="projects"`) {
		t.Error("a task app lacks the workspace head, the Tasks well or its projects")
	}
	budget := renderDrawnMockUI(householdSpec(), "budget", "desktop", designBrand, "n", mockNow)
	if strings.Contains(budget, " data-planner") || strings.Contains(budget, `class="mw"`) {
		t.Error("a household budget was drawn as a task app")
	}
}

func TestTheRailListsEachProjectOnceWithItsOpenTasks(t *testing.T) {
	doc := renderDrawnMockUI(openTodoSpec(), "today", "desktop", designBrand, "n", mockNow)
	i := strings.Index(doc, `data-k="projects"`)
	rail := doc[i : i+strings.Index(doc[i:], `</div>`)]
	for _, p := range []string{"Work", "Home renovation", "Q4 launch", "Side project"} {
		if n := strings.Count(rail, `<span class="nl">`+p+`</span>`); n != 1 {
			t.Errorf("%s appears %d times in the rail's projects", p, n)
		}
	}
	if !regexp.MustCompile(`<span class="nl">Side project</span><span class="ct num">1</span>`).MatchString(rail) {
		t.Error("Side project should hold its one open task")
	}
}

func TestThePhoneShowsUpNextDoneAndLateOnADayAndOnlyThere(t *testing.T) {
	today := renderDrawnMockUI(quillPhoneSpec(), "today", "mobile", designBrand, "n", mockNow)
	for _, want := range []string{`class="gc gn"`, `<span class="gk">Up next</span><b>10:00</b>`, `class="gc gd"`, `class="gc gx"`, `<b>3</b>`} {
		if !strings.Contains(today, want) {
			t.Errorf("the phone's day lacks %q", want)
		}
	}
	for _, other := range []struct{ screen, device string }{{"today", "desktop"}, {"upcoming", "mobile"}, {"inbox", "mobile"}} {
		if strings.Contains(renderDrawnMockUI(quillPhoneSpec(), other.screen, other.device, designBrand, "n", mockNow), `class="gl-cards"`) {
			t.Errorf("%s on %s draws the day's cards", other.screen, other.device)
		}
	}
}

func TestTheWeekStripNeedsEveryBandToBeADay(t *testing.T) {
	up := renderDrawnMockUI(quillPhoneSpec(), "upcoming", "mobile", designBrand, "n", mockNow)
	if n := strings.Count(up, `<span class="dw">`); n != 3 {
		t.Errorf("the strip has %d days, want one per band (3)", n)
	}
	if strings.Contains(renderDrawnMockUI(quillPhoneSpec(), "work", "mobile", designBrand, "n", mockNow), `class="wk"`) {
		t.Error("a board of stages got a week strip")
	}
	spec := quillPhoneSpec()
	spec.Screens[2].Items[0].Meta = "Sprint review · 08:30"
	if strings.Contains(renderDrawnMockUI(spec, "upcoming", "mobile", designBrand, "n", mockNow), `class="wk"`) {
		t.Error("a band that is not a day still got a strip")
	}
}

func TestTheCalendarOfATaskAppTintsBlocksByProjectAndPutsUntimedOnesAllDay(t *testing.T) {
	doc := renderDrawnMockUI(openTodoSpec(), "calendar", "desktop", designBrand, "n", mockNow)
	if n := strings.Count(doc, `class="slot pl h`); n != 8 {
		t.Errorf("%d tinted blocks, want 6 timed and 2 all day", n)
	}
	if !strings.Contains(doc, `<span class="al">all day</span>`) || strings.Contains(doc, `data-k="unscheduled"><section`) {
		t.Error("untimed tasks are not an all-day strip above the grid")
	}
	if !strings.Contains(doc, `<small>10:00–11:00 1h</small>`) {
		t.Error("a block does not say its span")
	}
}

func TestABoardOfTasksHasAComposerColumnToolsAndADashedColumn(t *testing.T) {
	doc := renderDrawnMockUI(openTodoSpec(), "work", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{`data-k="compose"`, `Task in Work…`, `class="col add"`, `class="ctl"`, `class="card tc `} {
		if !strings.Contains(doc, want) {
			t.Errorf("the board lacks %q", want)
		}
	}
	if primaryButtons(doc) != 1 {
		t.Errorf("%d primary buttons on the board, want the composer's one", primaryButtons(doc))
	}
}

func TestFinchTodayIsASceneAStatusCardACountAndPillGoals(t *testing.T) {
	doc := renderDrawnMockUI(sproutPhoneSpec(), "today", "mobile", designBrand, "n", mockNow)
	for _, want := range []string{`class="scene"`, `class="pst"`, `2 of 6 done`, `<span class="gk">10 coins</span>`, `class="cnt"`, `3 goals left today!`, `class="rule"`, `<h1 class="sr">Today</h1>`} {
		if !strings.Contains(doc, want) {
			t.Errorf("the playful day lacks %q", want)
		}
	}
	if n := strings.Count(doc, `class="row row-toggle hb`); n != 6 {
		t.Errorf("%d goals, want 6", n)
	}
	if n := strings.Count(doc, `hb s-done`); n != 2 {
		t.Errorf("%d done goals, want 2", n)
	}
	if strings.Contains(doc, `class="bands"`) {
		t.Error("the playful day split its goals into open and done bands")
	}
}

func TestFinchProgressIsAreasWithDayPipsAndADashedNewArea(t *testing.T) {
	doc := renderDrawnMockUI(sproutPhoneSpec(), "progress", "mobile", designBrand, "n", mockNow)
	if n := strings.Count(doc, `class="area row-toggle"`); n != 4 {
		t.Errorf("%d areas, want 4", n)
	}
	for _, want := range []string{`aria-label="Nutrition: 5 of 7 days"`, `class="area new"`, `class="bubble"`} {
		if !strings.Contains(doc, want) {
			t.Errorf("the progress screen lacks %q", want)
		}
	}
	if n := strings.Count(doc, `<i class="on" style="height:`); n != 5+2+4+7 {
		t.Errorf("%d kept-day pips, want 18", n)
	}
	if strings.Contains(renderDrawnMockUI(sproutPhoneSpec(), "progress", "desktop", designBrand, "n", mockNow), `class="fab"`) {
		t.Error("a desktop draws the phone's add button")
	}
}

func TestEveryIconIsOneStrokeFamily(t *testing.T) {
	emoji := regexp.MustCompile(`[\x{1F300}-\x{1FAFF}\x{2600}-\x{27BF}]`)
	for name := range iconSet {
		svg := icon(name)
		if !strings.Contains(svg, `stroke-width="1.5"`) || !strings.Contains(svg, `viewBox="0 0 24 24"`) || !strings.Contains(svg, `stroke-linecap="round"`) || emoji.MatchString(svg) {
			t.Errorf("icon %s leaves the family: %s", name, svg)
		}
		if strings.Contains(svg, "http") {
			t.Errorf("icon %s reaches for the network", name)
		}
	}
	for _, s := range []rolecontext.MockScreen{{ID: "inbox", Name: "Inbox"}, {ID: "today", Name: "Today"}, {ID: "x", Name: "Hours", Layout: "chart"}, {ID: "y", Name: "Kanban", Layout: "board"}} {
		if _, ok := iconSet[navIcon(s, false)]; !ok {
			t.Errorf("screen %s has no icon in the set", s.Name)
		}
	}
	if navIcon(rolecontext.MockScreen{ID: "today", Name: "Today"}, true) != "sun" || navIcon(rolecontext.MockScreen{ID: "today", Name: "Today"}, false) != "calendar-check" {
		t.Error("Today is a sun on the phone's pill and a day with a tick in the rail")
	}
}

func TestAnEmptyOrFinishedTaskListStillHasItsOneAction(t *testing.T) {
	spec := openTodoSpec()
	spec.Screens[1].Items = nil
	empty := renderDrawnMockUI(spec, "today", "desktop", designBrand, "n", mockNow)
	if primaryButtons(empty) != 1 || strings.Contains(empty, `class="tl"`) || strings.Contains(empty, `class="band"`) {
		t.Error("an empty day should be its header and the composer's one button")
	}
	done := quillPhoneSpec()
	for i := range done.Screens[1].Items {
		done.Screens[1].Items[i].Emoji = "✅"
	}
	doc := renderDrawnMockUI(done, "today", "mobile", designBrand, "n", mockNow)
	if !strings.Contains(doc, `<b>10</b><span class="of">/10</span>`) || strings.Contains(doc, `class="gc gx"`) {
		t.Error("a finished day should read 10/10 with nothing late")
	}
}
