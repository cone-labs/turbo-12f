package ui

import (
	"regexp"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// iconSet is the app flavours' one icon family: 24px grid, 1.5px stroke, round caps and joins, no emoji. A path may carry
// fill="currentColor" stroke="none" for a dot.
var iconSet = map[string]string{
	"check":          `<path d="M5 12.5l4.5 4.5L19 7.5"/>`,
	"check-circle":   `<circle cx="12" cy="12" r="8.5"/><path d="M8.5 12.2l2.4 2.4 4.6-5"/>`,
	"calendar":       `<rect x="4" y="5.5" width="16" height="14.5" rx="3"/><path d="M4 10h16M8.5 3.5v4M15.5 3.5v4"/>`,
	"calendar-check": `<rect x="4" y="5.5" width="16" height="14.5" rx="3"/><path d="M4 10h16M8.5 3.5v4M15.5 3.5v4M9 15l2 2 4-4"/>`,
	"inbox":          `<path d="M4 13.5l2.2-6.9A2 2 0 0 1 8.1 5.2h7.8a2 2 0 0 1 1.9 1.4l2.2 6.9V18a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2zM4 13.5h4.5a3.5 3.5 0 0 0 7 0H20"/>`,
	"search":         `<circle cx="11" cy="11" r="6.5"/><path d="M16 16l4 4"/>`,
	"plus":           `<path d="M12 5v14M5 12h14"/>`,
	"flag":           `<path d="M6 21V4.5M6 5h11l-2.5 4 2.5 4H6"/>`,
	"tag":            `<path d="M3.5 12.2V5A1.5 1.5 0 0 1 5 3.5h7.2a1.5 1.5 0 0 1 1.06.44l7.3 7.3a1.5 1.5 0 0 1 0 2.12l-6.9 6.9a1.5 1.5 0 0 1-2.12 0l-7.3-7.3a1.5 1.5 0 0 1-.44-1.06z"/><circle cx="8" cy="8" r="1.1" fill="currentColor" stroke="none"/>`,
	"clock":          `<circle cx="12" cy="12" r="8.5"/><path d="M12 7.5V12l3 2"/>`,
	"settings":       `<path d="M4 7h9M17 7h3M4 17h3M11 17h9"/><circle cx="15" cy="7" r="2"/><circle cx="9" cy="17" r="2"/>`,
	"chart":          `<path d="M5 19v-8M12 19V5M19 19v-6"/>`,
	"list":           `<path d="M9 7h11M9 12h11M9 17h11"/><circle cx="4.8" cy="7" r=".9" fill="currentColor" stroke="none"/><circle cx="4.8" cy="12" r=".9" fill="currentColor" stroke="none"/><circle cx="4.8" cy="17" r=".9" fill="currentColor" stroke="none"/>`,
	"board":          `<rect x="3.5" y="4" width="5" height="16" rx="1.5"/><rect x="10" y="4" width="5" height="10" rx="1.5"/><rect x="16.5" y="4" width="4" height="13" rx="1.5"/>`,
	"chev-down":      `<path d="M6 9.5l6 6 6-6"/>`,
	"chev-right":     `<path d="M9.5 6l6 6-6 6"/>`,
	"chev-left":      `<path d="M14.5 6l-6 6 6 6"/>`,
	"repeat":         `<path d="M17 3.5l3 3-3 3M4 11V9.5a3 3 0 0 1 3-3h13M7 20.5l-3-3 3-3M20 13v1.5a3 3 0 0 1-3 3H4"/>`,
	"sun":            `<circle cx="12" cy="12" r="3.6"/><path d="M12 3.5v2M12 18.5v2M3.5 12h2M18.5 12h2M6 6l1.4 1.4M16.6 16.6L18 18M6 18l1.4-1.4M16.6 7.4L18 6"/>`,
	"moon":           `<path d="M19.5 14.5A8 8 0 0 1 9.5 4.5a8 8 0 1 0 10 10z"/>`,
	"more":           `<circle cx="5.5" cy="12" r="1.4" fill="currentColor" stroke="none"/><circle cx="12" cy="12" r="1.4" fill="currentColor" stroke="none"/><circle cx="18.5" cy="12" r="1.4" fill="currentColor" stroke="none"/>`,
	"menu":           `<path d="M4 7h16M4 12h16M4 17h16"/>`,
	"alert":          `<circle cx="12" cy="12" r="8.5"/><path d="M12 7.8v5M12 16h.01"/>`,
	"folder":         `<path d="M3.5 7.5a2 2 0 0 1 2-2H10l2 2.5h6.5a2 2 0 0 1 2 2V17a2 2 0 0 1-2 2h-13a2 2 0 0 1-2-2z"/>`,
	"filter":         `<path d="M4 5h16l-6 7.5V19l-4-2v-4.5z"/>`,
	"help":           `<circle cx="12" cy="12" r="8.5"/><path d="M9.6 9.6a2.5 2.5 0 1 1 3.5 2.3c-.7.3-1.1.9-1.1 1.6M12 16.4h.01"/>`,
	"bell":           `<path d="M6 16.5V11a6 6 0 0 1 12 0v5.5l1.5 1.5h-15zM10 20.5h4"/>`,
	"user":           `<circle cx="12" cy="8.5" r="3.5"/><path d="M5 20a7 7 0 0 1 14 0"/>`,
	"notes":          `<rect x="4" y="4" width="16" height="16" rx="3"/><path d="M8 9h8M8 13h8M8 17h4"/>`,
	"doc":            `<path d="M7 3.5h7l4 4V20.5H7z"/><path d="M14 3.5v4h4M9.5 12h5M9.5 15.5h5"/>`,
	"form":           `<rect x="4" y="4" width="16" height="16" rx="4"/><path d="M12 8.5v7M8.5 12h7"/>`,
	"home":           `<path d="M4 11l8-6.5 8 6.5M6 9.5V19h12V9.5"/>`,
	"bolt":           `<path d="M13 3L5.5 13.5H11L10 21l8-10.5h-5.5z" fill="currentColor"/>`,
	"drop":           `<path d="M12 3.5c3.5 4.2 6 7.2 6 10.3a6 6 0 0 1-12 0c0-3.1 2.5-6.1 6-10.3z"/>`,
	"sprout":         `<path d="M12 20.5v-8.5M12 12c0-4 3-6.5 7.5-6.5 0 4.2-2.7 6.5-7.5 6.5zM12 14.5c0-3-2.2-5-5.5-5 0 3 1.8 5 5.5 5z"/>`,
	"book":           `<path d="M5 5.5A1.5 1.5 0 0 1 6.5 4H19v14H6.5A1.5 1.5 0 0 0 5 19.5zM5 19.5A1.5 1.5 0 0 0 6.5 21H19"/>`,
	"heart":          `<path d="M12 20s-7.5-4.6-7.5-10.2A4.3 4.3 0 0 1 12 7.3a4.3 4.3 0 0 1 7.5 2.5C19.5 15.4 12 20 12 20z"/>`,
	"star":           `<path d="M12 3.8l2.5 5.2 5.7.8-4.1 4 1 5.7-5.1-2.7-5.1 2.7 1-5.7-4.1-4 5.7-.8z"/>`,
	"subtasks":       `<path d="M9 7h11M9 12h11M9 17h11M4 7l1 1 2-2M4 12l1 1 2-2M4 17l1 1 2-2"/>`,
	"comment":        `<path d="M5.5 5h13a1.5 1.5 0 0 1 1.5 1.5v8a1.5 1.5 0 0 1-1.5 1.5H11l-4.5 3.5V16h-1A1.5 1.5 0 0 1 4 14.5v-8A1.5 1.5 0 0 1 5.5 5z"/>`,
}

// icon draws one of the set at 1rem; the caller may add a class with iconClass.
func icon(name string) string { return iconClass(name, "ic") }

func iconClass(name, class string) string {
	p, ok := iconSet[name]
	if !ok {
		p = iconSet["list"]
	}
	return `<svg class="` + class + `" viewBox="0 0 24 24" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">` + p + `</svg>`
}

// navIcon picks a screen's icon from what it is called, then from what it is: Inbox is a tray, Today a day with a tick, a
// board is columns. On the phone's pill Today is a sun, as in the reference.
func navIcon(s rolecontext.MockScreen, phone bool) string {
	w := words(s.ID + " " + s.Name)
	switch {
	case hasAny(w, "inbox", "capture"):
		return "inbox"
	case hasAny(w, "today", "now"):
		if phone {
			return "sun"
		}
		return "calendar-check"
	case hasAny(w, "search", "find"):
		return "search"
	case hasAny(w, "upcoming", "week", "calendar", "agenda", "schedule", "planner", "timeline", "plan"):
		return "calendar"
	case hasAny(w, "anytime", "someday", "backlog", "list", "lists", "tasks"):
		return "list"
	case hasAny(w, "home", "garden", "house"):
		return "home"
	case hasAny(w, "streak", "streaks", "stats", "hours", "budget", "progress", "report", "reports", "insights"):
		return "chart"
	case hasAny(w, "settings", "preferences", "account", "profile"):
		return "settings"
	case hasAny(w, "review", "done", "habits", "habit"):
		return "check-circle"
	}
	switch layoutOf(s) {
	case layoutCalendar:
		return "calendar"
	case layoutChart:
		return "chart"
	case layoutBoard:
		return "board"
	case layoutForm:
		return "form"
	case layoutSettings:
		return "settings"
	case layoutDetail, layoutFeed:
		return "doc"
	}
	return "check-circle"
}

var glyphWords = []struct {
	key  string
	icon string
}{
	{"water|drink|hydrat|tea|coffee", "drop"},
	{"read|book|study|journal|write|learn", "book"},
	{"sleep|bed|night|evening|bath", "moon"},
	{"morning|wake|sun|outside|walk|run|stretch|yoga|exercise|workout|move", "sun"},
	{"meditat|breath|gratitude|kind|friend|call|family|love|care", "heart"},
	{"clean|tidy|laundry|dish|chore", "star"},
}

var glyphRes = func() []*regexp.Regexp {
	out := make([]*regexp.Regexp, len(glyphWords))
	for i, g := range glyphWords {
		out[i] = regexp.MustCompile(`(?i)` + g.key)
	}
	return out
}()

// glyphFor is a habit's picture tile: a plain pictogram chosen from the habit's words, a sprout when none fits.
func glyphFor(title string) string {
	for i, re := range glyphRes {
		if re.MatchString(title) {
			return glyphWords[i].icon
		}
	}
	return "sprout"
}
