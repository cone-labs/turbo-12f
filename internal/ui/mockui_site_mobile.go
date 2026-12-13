package ui

import rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"

// The Finch site is one illustrated hero whose pictures cannot be made static, so a playful mood changes the colours only.
func siteForMobileApp(scr rolecontext.MockScreen, device string) string {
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
