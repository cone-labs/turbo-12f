package ui

import (
	"fmt"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// The pro dashboard is the shell of a hosted developer product: Vercel's dashboard (a team switcher over a search and an
// icon nav, a slim top bar, bordered cards) or Neon's console (a global top bar, a project selector over the nav, a content
// panel with an info rail). The reference numbers are the owner's own captures of both (design/mock-references/dashboard-pro.md);
// the colours are the design's, so Light and Project colours recolour the same shell.
const (
	proVercel = "vercel"
	proNeon   = "neon"
)

// proApp says whether a dashboard is drawn as a pro product: the mood is techy, bold or dark, or the app is about numbers: its first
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

func (c *mockCtx) pro() bool { return proApp(c.spec) }

// proStyle is the product the shell borrows from: a techy mood is Neon's console, every other one is Vercel's dashboard.
func (c *mockCtx) proStyle() string {
	if c.spec.Mood == "techy" {
		return proNeon
	}
	return proVercel
}

func (c *mockCtx) proDark() bool {
	if c.design.Brand {
		return readableOn(c.th.Background) == "#ffffff"
	}
	return c.design.dark
}

// proVars are the shell's greys, mixed from the design's own ground and ink: Vercel's #000 / #0a0a0a / #1f1f1f ladder on a dark
// ground, a #fafafa page of white cards on a light one.
func (c *mockCtx) proVars() string {
	bg, ink := c.th.Background, c.th.Text
	page, card, hov, sel, line, line2, chrome := bg, bg, mix(bg, ink, .06), mix(bg, ink, .1), mix(bg, ink, .12), mix(bg, ink, .2), mix(bg, ink, .045)
	if c.proDark() {
		if !c.design.Brand {
			page = mix(bg, "#000000", .85)
		}
		card = mix(page, ink, .04)
		hov = mix(page, ink, .07)
		sel = mix(page, ink, .12)
		line = mix(page, ink, .12)
		line2 = mix(page, ink, .18)
		chrome = mix(page, ink, .075)
	} else {
		page = mix(bg, ink, .025)
		hov = mix(bg, ink, .05)
		sel = mix(bg, ink, .08)
		line = mix(bg, ink, .1)
		line2 = mix(bg, ink, .17)
		chrome = mix(bg, ink, .04)
	}
	return fmt.Sprintf(`.px{--px-page:%s;--px-card:%s;--px-hov:%s;--px-sel:%s;--px-line:%s;--px-line2:%s;--px-chrome:%s}`, page, card, hov, sel, line, line2, chrome)
}

func (c *mockCtx) proPage() (css, body string) {
	main := c.proMain()
	return layoutsCSS + c.proVars() + proCSS, c.proShell(main)
}

func slug(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), "-") }

func (c *mockCtx) brandInitial() string {
	if r := []rune(strings.TrimSpace(c.spec.Brand)); len(r) > 0 {
		return strings.ToUpper(string(r[:1]))
	}
	return "·"
}

// proPlan is the small pill beside the team name: the first screen's eyebrow when it is short ("December 2026").
func (c *mockCtx) proPlan() string {
	if e := c.spec.Screens[0].Eyebrow; e != "" && len([]rune(e)) <= 16 && len([]rune(c.spec.Brand)) <= 14 {
		return e
	}
	return ""
}

const pxIconAttrs = `class="ic" viewBox="0 0 16 16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"`

var pxIcons = map[string]string{
	"search": `<circle cx="7" cy="7" r="4.5"/><path d="M10.5 10.5L14 14"/>`,
	"updown": `<path d="M5 6.5L8 3.5l3 3M5 9.5l3 3 3-3"/>`,
	"plus":   `<path d="M8 3v10M3 8h10"/>`,
	"bell":   `<path d="M4 11V7a4 4 0 018 0v4l1 1.5H3zM6.5 14a1.5 1.5 0 003 0"/>`,
	"dots":   `<circle cx="3.5" cy="8" r=".9" fill="currentColor"/><circle cx="8" cy="8" r=".9" fill="currentColor"/><circle cx="12.5" cy="8" r=".9" fill="currentColor"/>`,
	"filter": `<path d="M2.5 4.5h11M4.5 8h7M6.5 11.5h3"/>`,
	"grid":   `<rect x="2.5" y="2.5" width="4.5" height="4.5" rx="1"/><rect x="9" y="2.5" width="4.5" height="4.5" rx="1"/><rect x="2.5" y="9" width="4.5" height="4.5" rx="1"/><rect x="9" y="9" width="4.5" height="4.5" rx="1"/>`,
	"rows":   `<path d="M3 4h10M3 8h10M3 12h10"/>`,
	"branch": `<circle cx="4.5" cy="3.5" r="1.5"/><circle cx="4.5" cy="12.5" r="1.5"/><circle cx="11.5" cy="6" r="1.5"/><path d="M4.5 5v6M11.5 7.5c0 2.5-3 2.7-7 3.7"/>`,
	"cal":    `<rect x="2.5" y="3.5" width="11" height="10" rx="2"/><path d="M2.5 6.5h11M5.5 2v3M10.5 2v3"/>`,
	"check":  `<circle cx="8" cy="8" r="5.5"/><path d="M5.8 8.2l1.6 1.6 2.9-3.4"/>`,
	"chev":   `<path d="M6 3.5L10.5 8 6 12.5"/>`,
	"help":   `<circle cx="8" cy="8" r="5.5"/><path d="M6.4 6.4a1.7 1.7 0 013.2.6c0 1.2-1.6 1.4-1.6 2.5M8 11.4v.1"/>`,
	"export": `<path d="M8 10V2.5M5 5l3-2.5L11 5M3 9v4h10V9"/>`,
}

func pxIcon(name string) string {
	return `<svg ` + pxIconAttrs + `>` + pxIcons[name] + `</svg>`
}

func (c *mockCtx) pxNav() string {
	var main, low strings.Builder
	for i, s := range c.spec.Screens {
		layout := layoutOf(s)
		on, cur := "", ""
		if i == c.idx {
			on, cur = ` class="on"`, ` aria-current="page"`
		}
		ct := ""
		switch layout {
		case layoutList, layoutBoard, layoutCalendar:
			if len(s.Items) > 0 {
				ct = fmt.Sprintf(`<span class="ct num">%d</span>`, len(s.Items))
			}
		}
		icon := strings.Replace(tabIcon(layout), "<svg ", `<svg class="ni" `, 1)
		link := fmt.Sprintf(`<a%s%s href="%s" data-screen="%s">%s<span class="nl">%s</span>%s</a>`, on, cur, esc(c.screenURL(s.ID)), esc(s.ID), icon, esc(s.Name), ct)
		if layout == layoutSettings {
			low.WriteString(link)
		} else {
			main.WriteString(link)
		}
	}
	out := main.String()
	if low.Len() > 0 && main.Len() > 0 {
		out += `<span class="gap" role="separator"></span>`
	}
	return out + low.String()
}

func (c *mockCtx) pxTeam() string {
	plan := ""
	if p := c.proPlan(); p != "" {
		plan = `<span class="px-plan">` + esc(p) + `</span>`
	}
	first := c.spec.Screens[0].ID
	return fmt.Sprintf(`<a class="px-team" href="%s" data-screen="%s"><i class="px-av sm" aria-hidden="true"></i><span class="px-tn">%s</span>%s%s</a>`,
		esc(c.screenURL(first)), esc(first), esc(c.spec.Brand), plan, pxIcon("updown"))
}

// pxMenu is the phone's drawer: the screens in a popover opened by the menu button, with no script (the browser gives it light dismiss and Escape).
func (c *mockCtx) pxMenu() string {
	head := ""
	if c.proStyle() == proVercel {
		head = fmt.Sprintf(`<p class="px-pt"><i class="px-av sm" aria-hidden="true"></i><span>%s</span></p>`, esc(c.spec.Brand))
	}
	return fmt.Sprintf(`<div class="px-pop" id="px-menu" popover aria-label="Menu">%s<nav aria-label="Screens">%s</nav></div>`, head, c.pxNav())
}

// pxPill is Vercel's phone bar: a floating pill that holds Find and the button that opens the screens.
func (c *mockCtx) pxPill() string {
	return fmt.Sprintf(`<div class="px-pill" data-k="menubar"><span class="px-pf">%s<span>Find</span></span><button type="button" popovertarget="px-menu" aria-label="Menu">%s</button></div>`, pxIcon("search"), pxIcon("rows"))
}

func (c *mockCtx) pxFoot() string {
	return fmt.Sprintf(`<div class="px-foot"><i class="px-av sm" aria-hidden="true"></i><span class="px-fn">%s</span><span class="px-rb" aria-hidden="true">%s</span><span class="px-rb dot" aria-hidden="true">%s</span></div>`,
		esc(slug(c.spec.Brand)), pxIcon("dots"), pxIcon("bell"))
}

// pxCtaTop is true when the screen's one primary action lives in the shell's bar: not on a form or a detail page, whose body brings its own.
func (c *mockCtx) pxCtaOnTop(layout string) bool {
	return c.scr.Cta != "" && layout != layoutForm && layout != layoutDetail
}

func (c *mockCtx) proShell(main string) string {
	layout := layoutOf(c.scr)
	style := c.proStyle()
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="app px" data-shell="pro" data-pro="%s" data-mood="%s">`, style, esc(c.spec.Mood))
	if style == proNeon {
		b.WriteString(c.pxBanner())
		b.WriteString(c.pxNeonTop())
	} else {
		b.WriteString(c.pxVercelTop(layout))
	}
	b.WriteString(`<aside class="tb px-side" data-k="sidebar">`)
	if style == proNeon {
		fmt.Fprintf(&b, `<a class="px-sel" href="%s" data-screen="%s"><span class="px-s1">%s</span><span class="px-s2">%s<b>%s</b></span>%s</a>`,
			esc(c.screenURL(c.spec.Screens[0].ID)), esc(c.spec.Screens[0].ID), esc(c.spec.Brand), pxIcon("branch"), esc(c.scr.Name), pxIcon("updown"))
		fmt.Fprintf(&b, `<button type="button" class="px-conn">%s<span>Share</span></button>`, pxIcon("export"))
	} else {
		b.WriteString(c.pxTeam())
		fmt.Fprintf(&b, `<div class="px-find" aria-hidden="true">%s<span>Find</span><kbd>F</kbd></div>`, pxIcon("search"))
	}
	fmt.Fprintf(&b, `<nav aria-label="Screens">%s</nav>`, c.pxNav())
	b.WriteString(c.railKeys())
	if style == proNeon {
		fmt.Fprintf(&b, `<div class="px-foot"><span>%s<span>Feedback</span></span><span>%s<span>Collapse menu</span></span></div>`, pxIcon("help"), pxIcon("chev"))
	} else {
		b.WriteString(c.pxFoot())
	}
	b.WriteString(`</aside>`)
	fmt.Fprintf(&b, `<main class="px-main">%s</main>`, main)
	b.WriteString(c.pxMenu())
	if style == proVercel {
		b.WriteString(c.pxPill())
	}
	b.WriteString(`</div>`)
	return b.String()
}

func (c *mockCtx) pxCta() string {
	icon := ""
	if _, _, adds := creates(c.scr.Cta); adds {
		icon = pxIcon("plus")
	}
	return fmt.Sprintf(`<button type="button" class="btn px-cta">%s<span>%s</span></button>`, icon, esc(c.scr.Cta))
}

func (c *mockCtx) pxVercelTop(layout string) string {
	cta := ""
	if c.pxCtaOnTop(layout) {
		cta = c.pxCta()
	}
	return fmt.Sprintf(`<header class="px-top" data-k="topbar"><span class="px-crumb"><i class="px-av sm" aria-hidden="true"></i><span>%s</span>%s</span><span class="px-ttl">%s</span>%s</header>`,
		esc(c.spec.Brand), pxIcon("updown"), esc(c.scr.Name), cta)
}

func (c *mockCtx) pxNeonTop() string {
	return fmt.Sprintf(`<header class="px-top" data-k="topbar"><a class="px-logo" href="%s" data-screen="%s"><i class="px-mk" aria-hidden="true">%s</i><span>%s</span></a><div class="px-gs" aria-hidden="true">%s<span>Search…</span><kbd>Ctrl K</kbd></div><div class="px-user"><span class="px-sb" aria-hidden="true">%s</span><i class="px-av sm" aria-hidden="true"></i><span class="px-un">%s</span><span class="px-ud" aria-hidden="true">%s</span></div></header>`,
		esc(c.screenURL(c.spec.Screens[0].ID)), esc(c.spec.Screens[0].ID), esc(c.brandInitial()), esc(c.spec.Brand), pxIcon("search"), pxIcon("search"), esc(c.spec.Brand), pxIcon("updown"))
}

// pxBanner is Neon's strip over the whole console: drawn only when a row of the screen is over its limit or past four fifths of it.
func (c *mockCtx) pxBanner() string {
	rows := c.pxRows()
	worst := -1
	for i, r := range rows {
		if r.state == "over" || r.state == "warn" && (worst < 0 || rows[worst].state != "over") {
			worst = i
		}
	}
	if worst < 0 {
		return ""
	}
	r := rows[worst]
	pill, msg := "Approaching limit", fmt.Sprintf("%s is at %.0f%% of its limit.", r.it.Title, r.pct)
	if r.state == "over" {
		pill, msg = "Over limit", fmt.Sprintf("%s is past its limit.", r.it.Title)
	}
	return fmt.Sprintf(`<div class="px-banner" role="status" data-k="banner"><span class="px-bp">%s</span><span>%s</span></div>`, pill, esc(msg))
}

// tabIcon is the pro shell's icon for a screen of the given layout, drawn from the shared icon set.
func tabIcon(layout string) string {
	name := "list"
	switch layout {
	case layoutCalendar:
		name = "calendar"
	case layoutChart:
		name = "chart"
	case layoutBoard:
		name = "board"
	case layoutForm:
		name = "form"
	case layoutSettings:
		name = "settings"
	case layoutDetail, layoutFeed:
		name = "doc"
	}
	return icon(name)
}
