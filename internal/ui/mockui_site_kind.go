package ui

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	rolecontext "github.com/cone-labs/turbo-12f/internal/roles/context"
)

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

func shopWarm(spec rolecontext.MockUISpec) bool {
	switch spec.Mood {
	case "warm", "festive", "playful", "elegant":
		return true
	}
	return false
}

type cdLook struct{ isBold bool }

func (c *mockCtx) cdLook() cdLook {
	mood, font := strings.ToLower(c.spec.Mood), c.spec.Font
	switch mood {
	case "elegant", "warm", "calm":
		return cdLook{}
	case "bold", "techy", "playful":
		return cdLook{isBold: true}
	}
	return cdLook{isBold: font != "serif" && font != "rounded"}
}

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

func place(tagline string) bool {
	return tagline != "" && utf8.RuneCountInString(tagline) <= 48 && !strings.HasSuffix(strings.TrimSpace(tagline), ".")
}

func count(n int) string {
	if n == 1 {
		return "1 event"
	}
	return fmt.Sprintf("%d events", n)
}
