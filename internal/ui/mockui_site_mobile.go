package ui

import rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"

// siteForMobileApp picks the page of OpenTodo's demo a phone-app screen is drawn from. The screen's layout names the page:
// a list is Inbox, Today, Upcoming or Anytime, a calendar is the day, week or month, a board is a project's board, a
// settings or form page is the Views page, a chart is the Today page with its cards (Up next, Done today, Late). On a phone
// the demo's own phone pages are used where it has them (tab bar, round add button, the cards above Today); a week is too
// wide for a phone, so a phone shows the day, and a month is too wide for a tablet, which shows the week. On a tablet or
// desktop the same app draws its sidebar. The demo has no playful look (the Finch site is one illustrated hero whose
// pictures cannot be made static), so a playful mood changes the colours only.
func siteForMobileApp(spec rolecontext.MockUISpec, scr rolecontext.MockScreen, device string) string {
	phone := device == "mobile"
	pick := func(wide, narrow string) string {
		if phone {
			return narrow
		}
		return wide
	}
	w := screenWords(scr)
	switch layoutOf(scr) {
	case layoutCalendar:
		if hasAny(w, "month", "monthly") && device == "desktop" {
			return "app-month"
		}
		return pick("app-week", "app-calendar-m")
	case layoutBoard:
		return "app-board"
	case layoutSettings, layoutForm:
		return pick("app-views", "app-views-m")
	case layoutDetail:
		return "app-project"
	case layoutChart:
		return pick("app-project", "app-today-m")
	}
	// the pages hold 2 (Inbox), 4 (Today), 6 (Upcoming) and 10 (Anytime) rows: a list takes the page its name says when it has
	// the rows to fill it, and otherwise the page that is nearest in size, so that a short list does not repeat itself
	n := len(scr.Items)
	switch {
	case hasAny(w, "inbox", "feed", "message", "messages", "thread", "threads", "capture"):
		return pick("app-inbox", "app-inbox-m")
	case hasAny(w, "upcoming", "week", "next", "schedule", "agenda", "plan", "planner") && n >= 5:
		return pick("app-upcoming", "app-upcoming-m")
	case hasAny(w, "anytime", "backlog", "someday", "all", "projects", "project", "areas", "library", "browse", "friends", "people") && n >= 7:
		return pick("app-anytime", "app-anytime-m")
	case n <= 2:
		return pick("app-inbox", "app-inbox-m")
	}
	return pick("app-today", "app-today-m")
}
