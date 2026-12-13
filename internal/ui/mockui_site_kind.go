package ui

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// What kind of app a dashboard or phone app is decides which website its screens are drawn from (siteForDashboard,
// siteForMobileApp): a planner is OpenTodo, a pro product is Neon's console or Vercel's dashboard, any other is a household app.

// plannerShell is an app whose screens are mostly things to do: lists of tasks, a calendar of them, a board of them.
func (c *mockCtx) plannerShell() bool {
	if c.spec.Template != rolecontext.TemplateDashboard && c.spec.Template != rolecontext.TemplateMobileApp {
		return false
	}
	planner, other := 0, 0
	for _, s := range c.spec.Screens {
		switch layoutOf(s) {
		case layoutSettings, layoutForm:
			continue
		}
		w := screenWords(s)
		if taskLike(s) || hasAny(w, "today", "upcoming", "inbox", "anytime", "backlog", "planner", "agenda", "todo", "calendar", "schedule", "habit", "habits") {
			planner++
		} else {
			other++
		}
	}
	return planner > other
}

// proApp says whether a dashboard is a pro product: the mood is techy, bold or dark, or the app is about numbers: its first
// screen is a budget or a chart, or most of its screens are. The choice is per app, not per screen, so the shell does not change under
// the reader as they move between screens. A planner with one budget screen among tasks and a day stays a planner.
func proApp(spec rolecontext.MockUISpec) bool {
	if spec.Template != rolecontext.TemplateDashboard || len(spec.Screens) == 0 {
		return false
	}
	switch spec.Mood {
	case "techy", "bold", "dark":
		return true
	}
	data := 0
	for _, s := range spec.Screens {
		if dataScreen(s) {
			data++
		}
	}
	return dataScreen(spec.Screens[0]) || data*2 > len(spec.Screens)
}

// dataScreen is a screen of numbers: a chart, or a list whose rows are mostly amounts (used / limit, money or a percentage).
func dataScreen(s rolecontext.MockScreen) bool {
	switch layoutOf(s) {
	case layoutChart:
		return true
	case layoutList:
		qs, ok := quantities(s.Items)
		n := 0
		for i, q := range qs {
			if ok[i] && (q.Ratio || isMoney(q.Unit)) {
				n++
			}
		}
		return len(s.Items) >= 3 && n*10 >= len(s.Items)*6
	}
	return false
}

// The look of a blog is chosen from the mood: techy and dark moods are the dark pages, elegant the bordered cards, any other
// the paper pages (siteForBlog).
const (
	flPaper  = "paper"
	flLinear = "linear"
	flCard   = "card"
)

func blogFlavour(mood string) string {
	switch mood {
	case "techy", "dark":
		return flLinear
	case "elegant":
		return flCard
	}
	return flPaper
}

// shopWarm says whether a shop is Volare's warm typewriter store; every other mood is Shopify Horizon.
func shopWarm(spec rolecontext.MockUISpec) bool {
	switch spec.Mood {
	case "warm", "festive", "playful", "elegant":
		return true
	}
	return false
}

// cdLook is the look of a countdown: a bold one follows the Config page, any other the Aisle wedding sites. The mood and the font
// choose: calm, warm and elegant moods and serif or rounded type are the wedding pages.
type cdLook struct{ bold bool }

func (c *mockCtx) cdLook() cdLook {
	mood, font := strings.ToLower(c.spec.Mood), c.spec.Font
	switch mood {
	case "elegant", "warm", "calm":
		return cdLook{}
	case "bold", "techy", "playful":
		return cdLook{bold: true}
	}
	return cdLook{bold: font != "serif" && font != "rounded"}
}

// targetOf reads the time a countdown runs to; a date that cannot be read is the first of January of next year.
func (c *mockCtx) targetOf(raw string) time.Time {
	loc := c.now.Location()
	for _, layout := range []string{"2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, strings.TrimSpace(raw), loc); err == nil {
			return t
		}
	}
	if t, ok := rolecontext.ParseMockTarget(raw); ok {
		return t
	}
	return time.Date(c.now.Year()+1, time.January, 1, 0, 0, 0, 0, loc)
}

// place is the tagline when it reads as a place: one short line that is not a sentence.
func place(tagline string) bool {
	return tagline != "" && utf8.RuneCountInString(tagline) <= 48 && !strings.HasSuffix(strings.TrimSpace(tagline), ".")
}

func count(n int) string {
	if n == 1 {
		return "1 event"
	}
	return fmt.Sprintf("%d events", n)
}
