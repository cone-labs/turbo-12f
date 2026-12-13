package ui

import (
	"regexp"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

const (
	cdHome     = "home"
	cdReply    = "reply"
	cdSchedule = "schedule"
	cdFacts    = "facts"
)

func cdKindOf(spec rolecontext.MockUISpec, scr rolecontext.MockScreen) string {
	idx := 0
	for i, s := range spec.Screens {
		if s.ID == scr.ID {
			idx = i
		}
	}
	switch {
	case scr.Target == "" && layoutOf(scr) == layoutForm:
		return cdReply
	case scr.Target == "" && idx > 0:
		if len(scr.Items) > 0 && timedItems(scr.Items)*2 >= len(scr.Items) {
			return cdSchedule
		}
		return cdFacts
	}
	return cdHome
}

func siteForCountdown(spec rolecontext.MockUISpec, scr rolecontext.MockScreen, _ string) string {
	look := (&mockCtx{spec: spec}).cdLook()
	kind := cdKindOf(spec, scr)
	if look.bold {
		switch kind {
		case cdReply:
			return "countdown-config-register"
		case cdSchedule:
			return "countdown-config-schedule"
		case cdFacts:
			return "countdown-config-info"
		}
		return "countdown-config-home"
	}
	switch kind {
	case cdReply:
		return "countdown-aisle-rsvp"
	case cdSchedule:
		return "countdown-aisle-schedule"
	case cdFacts:
		return "countdown-aisle-list"
	}
	return "countdown-aisle-home"
}

var (
	cdRowRe = regexp.MustCompile(`(?s)<!--mk-row-->(.*?)<!--/mk-row-->`)
	cdNavRe = regexp.MustCompile(`(?s)<!--mk-nav-->(.*?)<!--/mk-nav-->`)
)

func (c *mockCtx) cdOpening() rolecontext.MockScreen {
	for _, s := range c.spec.Screens {
		if s.Target != "" {
			return s
		}
	}
	return c.spec.Screens[0]
}

func (c *mockCtx) cdSiteTokens(page string) string {
	open := c.cdOpening()
	t := c.targetOf(c.scr.Target)
	if c.scr.Target == "" {
		t = c.targetOf(open.Target)
	}
	where := t.Format("15:04")
	if place(open.Tagline) {
		where = strings.TrimSpace(open.Tagline)
	}
	page = cdRowRe.ReplaceAllStringFunc(page, func(m string) string {
		row := cdRowRe.FindStringSubmatch(m)[1]
		var b strings.Builder
		for _, it := range c.scr.Items {
			b.WriteString(strings.NewReplacer("{{r.title}}", esc(it.Title), "{{r.meta}}", esc(it.Meta), "{{r.text}}", esc(it.Text),
				"{{r.hint}}", esc(cdFirst(it.Text, it.Meta)), "{{r.line}}", esc(strings.Join(nonEmpty([]string{it.Meta, it.Text}), " · "))).Replace(row))
		}
		return b.String()
	})
	page = cdNavRe.ReplaceAllStringFunc(page, func(m string) string {
		link := cdNavRe.FindStringSubmatch(m)[1]
		var b strings.Builder
		for i, sc := range c.spec.Screens {
			cur := "false"
			if i == c.idx {
				cur = "page"
			}
			b.WriteString(strings.NewReplacer("{{n.id}}", esc(sc.ID), "{{n.name}}", esc(sc.Name), "{{n.cur}}", cur).Replace(link))
		}
		return b.String()
	})
	return strings.NewReplacer(
		"{{brand}}", esc(c.spec.Brand),
		"{{name}}", esc(c.scr.Name),
		"{{headline}}", esc(c.scr.Headline),
		"{{tagline}}", esc(c.scr.Tagline),
		"{{cta}}", esc(c.scr.Cta),
		"{{eyebrow}}", esc(cdFirst(c.scr.Eyebrow, c.scr.Name)),
		"{{time}}", esc(t.Format("15:04")),
		"{{subhead}}", esc(c.cdSubhead(open)),
		"{{target}}", t.Format("2006-01-02T15:04:05"),
		"{{date}}", esc(t.Format("2 January 2006")),
		"{{place}}", esc(where),
		"{{count}}", esc(strings.TrimSpace(count(len(c.scr.Items)))),
	).Replace(page)
}

func (c *mockCtx) cdSubhead(open rolecontext.MockScreen) string {
	if t := strings.TrimSpace(open.Tagline); t != "" && !place(t) {
		return t
	}
	if open.Copy != nil && len(open.Copy.Lines) > 0 {
		return open.Copy.Lines[0]
	}
	for _, it := range open.Items {
		if it.Text != "" {
			return it.Text
		}
	}
	return ""
}

func cdFirst(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}
