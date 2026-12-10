package ui

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// appShell is true for the two templates that are a working app: a dashboard and the phone app. Only they get the
// docked rail on wide pages and the tinted ground behind an inset panel.
func (c *mockCtx) appShell() bool {
	return c.spec.Template == rolecontext.TemplateDashboard || c.spec.Template == rolecontext.TemplateMobileApp
}

func (c *mockCtx) sideNav() bool { return c.appShell() && len(c.spec.Screens) >= 3 }

// plannerShell is an app whose screens are mostly things to do: lists of tasks, a calendar of them, a board of them. It is
// drawn after OpenTodo (a rail with a workspace switcher, icons, rows with a time, a project and a label) where a budget or a
// back office is not.
func (c *mockCtx) plannerShell() bool {
	if !c.appShell() {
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

// headerTools are the quiet icon buttons at the right of a task page's title (filter, display, more, help). They are not
// actions of the page, so they stay out of the way of its one primary button.
func (c *mockCtx) headerTools(layout string) string {
	if !c.plannerShell() || c.device == "mobile" || (layout != layoutList && layout != layoutBoard) || c.scr.Cta != "" && !c.composes() {
		return ""
	}
	return `<div class="ph-a ph-t" aria-hidden="true">` + icon("filter") + icon("settings") + icon("more") + icon("help") + `</div>`
}

// composes is whether the screen's own add action is the quick-add bar above its list.
func (c *mockCtx) composes() bool {
	_, _, ok := creates(c.scr.Cta)
	return ok && layoutOf(c.scr) == layoutList && !c.fab()
}

// composerTools are the four quiet icons at the right end of OpenTodo's quick-add bar: date, priority, project, label.
func (c *mockCtx) composerTools() string {
	if !c.plannerShell() {
		return ""
	}
	return `<span class="ct2" aria-hidden="true">` + icon("calendar") + icon("flag") + icon("folder") + icon("tag") + `</span>`
}

// phone is the one device that draws the phone app's own chrome: a pill of tabs and a round add button.
func (c *mockCtx) phone() bool {
	return c.spec.Template == rolecontext.TemplateMobileApp && c.device == "mobile"
}

// playful is the Finch flavour of the phone app: rows are separate pills with a chunky check, on a tinted ground.
func (c *mockCtx) playful() bool {
	if c.spec.Template != rolecontext.TemplateMobileApp {
		return false
	}
	switch c.spec.Mood {
	case "playful", "festive", "warm":
		return true
	}
	return false
}

func (c *mockCtx) shellAttrs() string {
	var b strings.Builder
	if c.sideNav() {
		b.WriteString(` data-nav="side"`)
	}
	if c.appShell() {
		flavour := "calm"
		if c.playful() {
			flavour = "play"
		}
		fmt.Fprintf(&b, ` data-shell="app" data-flavour="%s" data-mood="%s"`, flavour, esc(c.spec.Mood))
		if c.plannerShell() {
			b.WriteString(` data-planner`)
		}
	}
	return b.String()
}

var inkRe = regexp.MustCompile(`[$€£¥]?\d[\d,.:]*\d%?|[$€£¥]?\d%?`)

// ink escapes a sentence and sets the numbers in it in ink: the figure that matters reads first.
func ink(s string) string {
	var b strings.Builder
	last := 0
	for _, m := range inkRe.FindAllStringIndex(s, -1) {
		b.WriteString(esc(s[last:m[0]]))
		b.WriteString("<b>" + esc(s[m[0]:m[1]]) + "</b>")
		last = m[1]
	}
	b.WriteString(esc(s[last:]))
	return b.String()
}

// totals sums the ratio rows of a screen: what is used, what is allowed, how many rows, whether they share a unit and the
// word they all end on ("hours").
type totals struct {
	used, limit float64
	unit, word  string
	n           int
	same        bool
}

// ratioTail is what a ratio says after its numbers: "limit" in "$1,120 / $1,500 limit".
func ratioTail(meta string) string {
	return strings.TrimSpace(strings.TrimPrefix(meta, ratioRe.FindString(meta)))
}

func sumOf(items []rolecontext.MockItem) (t totals, qs []quantity, ok []bool) {
	qs, ok = quantities(items)
	t.same = true
	for i, q := range qs {
		if !ok[i] || !q.Ratio || q.Unit == "%" {
			continue
		}
		if t.n > 0 && (q.Unit != t.unit || ratioTail(items[i].Meta) != t.word) {
			t.same = t.same && q.Unit == t.unit
			t.word = ""
		} else if t.n == 0 {
			t.word = ratioTail(items[i].Meta)
		}
		t.unit, t.used, t.limit, t.n = q.Unit, t.used+q.Value, t.limit+q.Max, t.n+1
	}
	return t, qs, ok
}

func isMoney(unit string) bool { return strings.ContainsAny(unit, "$€£¥") && unit != "" }

// left says how much of the whole is still there, or how far over it is, in the words a budget uses.
func left(remaining float64, unit string) (text, tone string) {
	switch {
	case remaining < 0:
		return "-" + money(math.Abs(remaining), unit) + " over", "bad"
	case remaining == 0:
		return money(0, unit), "zero"
	}
	return money(remaining, unit) + " left", "ok"
}

// railKeys is the rail's key-numbers block: the one number a budget screen is for, on every screen.
func (c *mockCtx) railKeys() string {
	for _, s := range c.spec.Screens {
		if layoutOf(s) != layoutChart {
			continue
		}
		t, _, _ := sumOf(s.Items)
		if !t.same || t.n < 2 || !isMoney(t.unit) {
			continue
		}
		text, _ := left(t.limit-t.used, t.unit)
		return fmt.Sprintf(`<div class="rk" data-k="keys"><span>%s</span><b class="num">%s</b></div>`, esc(s.Name), esc(text))
	}
	return ""
}

// railNav is the screens list of an app: a count where a screen is a list of things, key numbers under the first group, and
// the settings screens pinned to the foot of the rail.
func (c *mockCtx) railNav() string {
	var main, low strings.Builder
	for i, s := range c.spec.Screens {
		cls := ""
		if i == c.idx {
			cls = ` aria-current="page"`
		}
		layout := layoutOf(s)
		ct := ""
		switch layout {
		case layoutList, layoutBoard, layoutCalendar:
			if len(s.Items) > 0 {
				ct = fmt.Sprintf(`<span class="ct num">%d</span>`, len(s.Items))
			}
		}
		on := ""
		if i == c.idx {
			on = "on"
		}
		if layout == layoutSettings {
			on = strings.TrimSpace(on + " low")
		}
		if on != "" {
			on = ` class="` + on + `"`
		}
		ic := iconClass(navIcon(s, false), "ni")
		link := fmt.Sprintf(`<a%s%s href="%s" data-screen="%s">%s<span class="nl">%s</span>%s</a>`, on, cls, esc(c.screenURL(s.ID)), esc(s.ID), ic, esc(s.Name), ct)
		if layout == layoutSettings {
			low.WriteString(link)
		} else {
			main.WriteString(link)
		}
	}
	out := main.String() + c.railProjects() + c.railKeys()
	if low.Len() > 0 && main.Len() > 0 {
		out += `<span class="gap" role="separator"></span>`
	}
	return out + low.String()
}

const appCSS = `
:root{--t-page:1.75rem;--sel:var(--p-soft);--p-t:var(--p-soft);--ok-t:var(--field);--warn-t:var(--field);--bad-t:var(--field);--gnd:var(--field);--grd:var(--field)}
@supports(color:color-mix(in oklab,red,red)){:root{--sel:color-mix(in oklab,var(--bg),var(--text) 9%);--p-t:color-mix(in oklab,var(--primary) 14%,var(--bg));--ok-t:color-mix(in oklab,var(--ok) 18%,var(--bg));--warn-t:color-mix(in oklab,var(--warn) 18%,var(--bg));--bad-t:color-mix(in oklab,var(--bad) 18%,var(--bg));--gnd:color-mix(in oklab,var(--secondary) 14%,var(--bg));--grd:color-mix(in oklab,var(--bg),var(--text) 7%)}}
html{scroll-padding-top:var(--s8)}
.app[data-shell]{--ground:var(--grd);background:var(--ground)}
.app[data-flavour=play]{--ground:var(--gnd)}
.app[data-shell] .tb{height:3rem;background:var(--bg)}
.app[data-shell] .mn{padding:var(--s3) var(--s4) var(--s7)}
.app[data-shell] .tb nav a{font-weight:400}
.app[data-shell] .tb nav a.on{font-weight:500}
.tb .ct,.tb .rk,.tb .gap,.tb .ni{display:none}
.tb .ct{margin-left:var(--s2);color:var(--muted);font-size:var(--t-xs);font-weight:400}
.page.ap{gap:var(--s4)}
.app[data-shell] .page.ap{max-width:none}
.app[data-shell] .page.ap.narrow{max-width:var(--measure);margin-inline:0}
.app[data-shell] .ap .ph{align-items:flex-start;padding-bottom:var(--s4)}
.app[data-shell] .ap .ph>div:first-child{flex:1;min-width:0}
.app[data-shell] .ap .ph .tt{display:flex;flex-wrap:wrap;align-items:baseline;gap:var(--s1) var(--s3)}
.ph-a{flex:none}
.app[data-shell] .ap .ph h1{margin:0;font-size:var(--t-page);line-height:1.2;letter-spacing:-.025em}
.app[data-shell] .ap .ph .eyb{font-size:var(--t-md)}
.app[data-shell] .ap .ph .sub{max-width:var(--measure);margin:var(--s1) 0 0;font-size:var(--t-md);line-height:1.5}
.ap .sub b{color:var(--text);font-weight:600}
.ap .compose{min-height:3.25rem;padding:var(--s2) var(--s3);border:1px solid var(--line);border-radius:var(--r-sm);background:var(--field)}
.ap .compose .ic{color:var(--primary)}
.ap .compose .btn{height:2rem}
.ap .prog{display:flex;flex-direction:column;gap:var(--s1)}
.ap .prog .seg{margin-top:var(--s1)}
.bands{display:flex;flex-direction:column;gap:var(--s3)}
.grp>.rows{margin-top:var(--s1)}
.band{display:flex;align-items:center;gap:var(--s2);min-height:2rem;padding:0 var(--s2);border-radius:var(--r-sm);background:var(--field);font-size:var(--t-xs);font-weight:500;line-height:1.3}
.band .ic{width:.75rem;height:.75rem;color:var(--muted)}
.band .n{margin:0;padding:0 var(--s2);border-radius:999px;background:var(--bg);color:var(--muted);font-weight:500}
.ap .rows{border-top:0}
.ap .row{gap:var(--s3);padding:var(--s2);border-bottom:1px solid var(--line)}
.ap .row:last-child{border-bottom:0}
.ap .rows .row:hover{background:var(--field)}
.ap .rt b{font-size:var(--t-sm);font-weight:400;line-height:1.45}
.ap .rt small{margin-top:0;font-size:var(--t-xs);line-height:1.5}
.ap .meta{margin-top:2px;font-size:var(--t-xs);line-height:1.45}
.ap .tk{display:grid;grid-template-columns:auto minmax(0,1fr) auto;gap:0 var(--s3);align-items:start}
.ap .tk .mk{grid-column:1}
.ap .tk .rt{display:contents}
.ap .tk .tt{grid-column:2;min-width:0}
.ap .tk .meta{grid-column:3;max-width:none}
.ap .mk{width:1.25rem;height:1.25rem;margin-top:0;border-width:2px}
.ap .s-bad .mk{background:var(--bad-t)}
.ap .s-now .mk{background:var(--p-t)}
.ap .row.s-now::before,.ap .row.s-bad::before{left:calc(-1 * var(--s1))}
.ap .rows .row:is(.s-now,.s-bad)~.row:is(.s-now,.s-bad)::before{display:none}
.mtr .bar{height:3px;margin-top:0;border-radius:999px}
.mtr .bar i,.sum .bar i{border-radius:999px;background:var(--primary)}
.bar i.warn{background:var(--warn)}
.bar i.full{background:var(--ok)}
.bar i.over{background:var(--bad)}
.ap .mrow{display:grid;grid-template-columns:minmax(0,1fr) 5rem 8rem 7.5rem;grid-template-areas:"nm amt of pill" "br amt of pill";align-items:center;column-gap:var(--s3);row-gap:var(--s1);padding:var(--s2)}
.ap .mrow .rt{grid-area:nm;min-width:0}
.ap .mrow>.bar,.ap .mrow>.seg{grid-area:br;margin:0}
.ap .mrow .amt{grid-area:amt;justify-self:end;font-size:var(--t-sm);font-weight:500}
.ap .mrow .of{grid-area:of;justify-self:end;color:var(--muted);font-size:var(--t-sm)}
.ap .mrow .num,.ap .lf .num{font-family:var(--font)}
.app[data-mood=techy] .ap .mrow .num,.app[data-mood=techy] .ap .lf .num{font-family:var(--mono)}
.ap .mrow .pill{grid-area:pill;justify-self:end}
.ap .grow{display:grid;grid-template-columns:minmax(0,1fr) auto;grid-template-areas:"nm of" "br br";align-items:baseline;column-gap:var(--s4);row-gap:var(--s2);padding:var(--s3) var(--s2)}
.ap .grow .rt{grid-area:nm;min-width:0}
.ap .grow .of{grid-area:of;color:var(--muted);font-size:var(--t-sm);font-variant-numeric:tabular-nums}
.ap .grow>.bar,.ap .grow>.seg{grid-area:br;margin:0}
.pill{display:inline-flex;align-items:center;padding:2px var(--s3);border-radius:999px;background:var(--field);color:var(--text);font-size:var(--t-sm);font-weight:500;white-space:nowrap;font-variant-numeric:tabular-nums}
.pill.ok{background:var(--ok-t)}
.pill.bad{background:var(--bad-t)}
.ap .sum{flex-direction:row;align-items:baseline;gap:var(--s2) var(--s3);padding:var(--s4);border:1px solid var(--line);border-radius:var(--r);background:var(--bg)}
.ap .sum b{font-family:var(--font);font-size:var(--t-md);letter-spacing:normal}
.ap .sum span{font-size:var(--t-sm)}
.ap .sum .bar{height:var(--s3);margin-top:var(--s2);border-radius:999px}
.sum .lf{display:flex;flex:1 0 100%;flex-direction:column;align-items:center;padding:var(--s3) var(--s4);border-radius:var(--r);background:var(--ok-t);text-align:center}
.sum .lf.bad{background:var(--bad-t)}
.sum .lf strong{color:var(--text);font-size:var(--t-lg);font-weight:600;font-variant-numeric:tabular-nums}
.sum .lf span{color:var(--text);font-size:var(--t-xs)}
.ap .fin{gap:var(--s4)}
@container (min-width:56rem){.ap .fin{grid-template-columns:minmax(0,1fr) 20rem;gap:var(--s5)}.ap .fin>.sum{grid-column:2;grid-row:1;position:sticky;top:var(--s4)}.ap .fin>.mtr{grid-column:1;grid-row:1}}
@container (max-width:40rem){.ap .mrow{grid-template-columns:minmax(0,1fr) auto;grid-template-areas:"nm pill" "br br" "amt of";row-gap:var(--s2)}.ap .mrow .amt{justify-self:start}}
.ap .cols{display:flex;flex-wrap:wrap;gap:var(--s3);align-items:flex-start}
.ap .col{flex:1 1 15rem;max-width:18rem;padding:var(--s2);border-radius:var(--r);background:var(--field)}
.ap .col h3{align-items:center;min-height:2.25rem;padding:0 var(--s1);border-bottom:0;font-size:var(--t-sm);font-weight:500}
.ap .col .n{padding:0 var(--s2);border-radius:999px;background:var(--bg);font-size:var(--t-xs);font-weight:500}
.ap .col ul{display:flex;flex-direction:column;gap:calc(var(--s1) + 2px)}
.ap .card{display:flex;align-items:flex-start;gap:var(--s2)}
.ap .col .card{padding:var(--s3) var(--s2);border:1px solid var(--line);border-radius:var(--r-sm);background:var(--bg)}
.ap .card .cb{flex:1;min-width:0}
.ap .card b{font-size:var(--t-sm);font-weight:400;line-height:1.45}
.ap .card small{font-size:var(--t-xs)}
.ap .card .meta{margin-top:var(--s1);font-size:var(--t-xs)}
.ap .matrix{border-radius:var(--r)}
.ap .q{min-height:12rem;padding:var(--s4)}
.ap .q h3{font-size:var(--t-sm);font-weight:600}
.ap .q h3 small{font-size:var(--t-xs)}
.ap .q .card{padding:var(--s2) 0;border-width:0 0 1px;border-style:solid;border-color:var(--line)}
.ap .cal{grid-template-columns:3.25rem minmax(0,1fr)}
.ap .hrs span{right:var(--s2);font-weight:500}
.ap .slot{padding:2px var(--s2);border-radius:var(--r-sm);background:var(--p-t);box-shadow:inset 3px 0 0 var(--primary)}
.ap .slot.s-now{box-shadow:inset 3px 0 0 var(--primary)}
.ap .slot.s-bad{box-shadow:inset 3px 0 0 var(--bad);background:var(--bad-t)}
.ap .slot.s-done{box-shadow:inset 3px 0 0 var(--ok);background:var(--field)}
.ap .slot b{font-size:var(--t-xs);font-weight:500;line-height:1.5}
.ap .slot small,.ap .slot .meta{margin:0;font-size:var(--t-xs)}
.day .now{position:absolute;left:0;right:0;height:2px;margin-top:-1px;background:var(--bad);pointer-events:none}
.day .now::before{content:"";position:absolute;left:-4px;top:-3px;width:8px;height:8px;border-radius:50%;background:var(--bad)}
.ap .agenda{border-top:0}
.ap .agenda li{grid-template-columns:4.75rem minmax(0,1fr);gap:var(--s3);padding:var(--s2)}
.ap .agenda time{font-size:var(--t-xs);font-variant-numeric:tabular-nums;line-height:1.7}
.ap .inp{min-height:2.5rem;padding:var(--s2) var(--s3);border-radius:var(--r-sm)}
.ap .tall .inp{min-height:7rem}
.ap .set .row{align-items:center;min-height:2.75rem}
.ap .prose{font-size:var(--t-lg)}
.app[data-shell][data-mood=bold] .ph h1{font-weight:700}
.app[data-shell][data-mood=playful] .slot:nth-child(3n+2),.app[data-shell][data-mood=festive] .slot:nth-child(3n+2){box-shadow:inset 3px 0 0 var(--secondary)}
.app[data-shell][data-mood=playful] .slot:nth-child(3n),.app[data-shell][data-mood=festive] .slot:nth-child(3n){box-shadow:inset 3px 0 0 var(--accent)}
@media(min-width:48rem){
.app[data-nav=side]{display:grid;grid-template-columns:14rem minmax(0,1fr);align-items:start}
.app[data-nav=side] .tb{position:sticky;top:0;flex-direction:column;align-items:stretch;gap:var(--s3);height:100vh;padding:var(--s3) var(--s3) var(--s4);overflow:hidden auto;border:0;background:none;mask:none;animation:none}
.app[data-nav=side] .tb .brand{align-self:stretch;height:2.5rem;padding:0 var(--s3);font-size:var(--t-sm);letter-spacing:-.025em}
.app[data-nav=side] .tb nav{flex:1;flex-direction:column;gap:2px;min-height:0}
.app[data-nav=side] .tb nav a{height:2.25rem;justify-content:space-between;gap:var(--s2);padding:0 var(--s3);border-radius:var(--r-sm)}
.app[data-nav=side] .tb nav a:hover{background:var(--sel)}
.app[data-nav=side] .tb nav a.on{background:var(--sel);box-shadow:none}
.app[data-nav=side] .tb nav a.on::after{display:none}
.app[data-nav=side][data-mood=bold] .tb nav a.on{background:var(--primary);color:var(--on-p)}
.app[data-nav=side][data-mood=bold] .tb nav a.on::before{display:none}
.app[data-nav=side][data-mood=bold] .tb nav a.on .ct,.app[data-nav=side][data-mood=bold] .tb nav a.on .ni{color:var(--on-p)}
.app[data-nav=side] .tb nav a.on::before{content:"";position:absolute;left:0;top:var(--s1);bottom:var(--s1);width:3px;border-radius:2px;background:var(--primary)}
.app[data-nav=side] .tb nav a.on .ct{color:var(--text)}
.app[data-nav=side] .tb .ct{display:inline;margin:0}
.app[data-nav=side] .tb .ni{display:block;flex:none;width:1rem;height:1rem;color:var(--muted)}
.app[data-nav=side] .tb a.on .ni{color:var(--text)}
.app[data-nav=side] .tb .nl{flex:1;min-width:0}
.app[data-nav=side] .tb .rk{display:flex;align-items:baseline;justify-content:space-between;gap:var(--s2);margin-top:var(--s2);padding:var(--s2) var(--s3);border-top:1px solid var(--line);color:var(--muted);font-size:var(--t-xs)}
.app[data-nav=side] .tb .rk span{min-width:0;font-weight:500}
.app[data-nav=side] .tb .rk b{flex:none;color:var(--text);font-weight:600}
.app[data-nav=side] .tb .gap{display:block;flex:1;min-height:var(--s4)}
.app[data-nav=side] .tb .gap+a{border-top:0}
.app[data-nav=side] .mn{min-height:calc(100vh - var(--s4));margin:var(--s2) var(--s2) var(--s2) 0;padding:var(--s4) var(--s5) var(--s7);border:1px solid var(--line);border-radius:var(--r);background:var(--bg)}
.app[data-nav=side] .fin>.sum{top:var(--s4)}
}
@media(min-width:64rem){.app[data-nav=side]{grid-template-columns:16rem minmax(0,1fr)}}
@media(min-width:48rem){.app[data-shell]:not([data-nav=side]){--ground:var(--bg)}}
@media(max-width:47.99rem){
.app[data-shell] .ap .rows{padding:0 var(--s4);border-radius:var(--r);background:var(--bg)}
.app[data-shell] .ap .row{padding:var(--s3) 0;border-bottom:0;background-image:linear-gradient(var(--line),var(--line));background-repeat:no-repeat;background-position:right bottom;background-size:calc(100% - var(--s7)) 1px}
.app[data-shell] .ap .row:last-child{background-image:none}
.app[data-shell] .ap .rows .row:hover{background:none}
.app[data-shell] .ap .rt b{font-size:var(--t-md);line-height:1.5}
.app[data-shell] .ap .rt small{font-size:var(--t-xs)}
.app[data-shell] .ap .rows .row:is(.s-now,.s-bad)::before{left:calc(-1 * var(--s3))}
.app[data-shell] .ap .tk{grid-template-columns:auto minmax(0,1fr)}
.app[data-shell] .ap .tk .mk{width:1.5rem;height:1.5rem}
.app[data-shell] .ap .tk .rt{display:block;grid-column:2;min-width:0}
.app[data-shell] .ap .tk .tt{display:contents}
.app[data-shell] .ap .tk .rt small{display:inline;margin-right:var(--s3)}
.app[data-shell] .ap .tk .meta{display:inline-flex;margin:0;vertical-align:middle}
.app[data-shell] .ap .mrow{padding:var(--s3) 0}
.app[data-shell] .ap .mtr{display:flex;flex-direction:column;padding:0 var(--s4)}
.app[data-shell] .ap .mtr .bar{height:var(--s2)}
.app[data-shell] .ap .col{max-width:none}
}
@media(forced-colors:active){.pill,.band .n,.ap .col .n{border:1px solid CanvasText}.app[data-nav=side] .tb nav a.on{outline:2px solid Highlight}.ap .slot{border:1px solid CanvasText}.bar,.seg i{border:1px solid CanvasText}}
`

// flavourCSS is the playful flavour's rules, only when the project's mood asks for them.
func (c *mockCtx) flavourCSS() string {
	css := taskCSS + plannerCSS + plannerViewsCSS + plannerWrapCSS + plannerForcedCSS
	if c.playful() {
		css += playCSS
	}
	return css
}
