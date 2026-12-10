package ui

import (
	"fmt"
	"strings"
)

const mobileCSS = `
html{scroll-padding-bottom:calc(var(--s8) + var(--s4))}
.stage{min-height:100vh}
.phone{position:relative;display:flex;flex-direction:column;width:100%;max-width:30rem;min-height:100vh;margin:0 auto;background:var(--ground);font-family:var(--font)}
@supports(color:color-mix(in oklab,red,red)){.app[data-flavour=calm] .phone{background:radial-gradient(130% 20rem at 0% 0%,color-mix(in oklab,var(--primary) 15%,transparent),transparent 72%),radial-gradient(100% 16rem at 100% 0%,color-mix(in oklab,var(--secondary) 12%,transparent),transparent 72%),var(--ground)}}
.top{position:relative;display:flex;align-items:center;justify-content:space-between;height:3.25rem;padding:0 var(--s2)}
.top .brand{position:absolute;left:50%;max-width:calc(100% - 7rem);transform:translateX(-50%);gap:var(--s2);font-size:var(--t-sm)}
.top .brand i{width:1.5rem;height:1.5rem;font-size:var(--t-xs)}
.top .brand span{min-width:0;overflow-wrap:anywhere;white-space:normal;line-height:1.2}
.tbtn{display:grid;place-items:center;width:2.75rem;height:2.75rem;border-radius:50%;color:var(--muted)}
.tbtn .ic{width:1.5rem;height:1.5rem}
.scr{flex:1;padding:var(--s1) var(--s4) var(--s5)}
.dock{position:sticky;bottom:0;z-index:5;display:flex;align-items:flex-end;justify-content:center;gap:var(--s3);padding:var(--s7) var(--s3) calc(var(--s3) + env(safe-area-inset-bottom,0));background:linear-gradient(transparent,var(--ground) 60%);pointer-events:none}
.dock>*{pointer-events:auto}
.tabbar{display:flex;flex:1;max-width:20rem;gap:2px;padding:var(--s1);border:1px solid var(--line);border-radius:999px;background:var(--bg);box-shadow:0 2px 14px rgba(0,0,0,.1)}
.tabbar a{display:flex;flex:1;min-width:0;height:3.5rem;flex-direction:column;align-items:center;justify-content:center;gap:2px;border-radius:999px;color:var(--muted);font-size:var(--t-xs);font-weight:500;line-height:1.1;text-align:center;overflow-wrap:anywhere}
.tabbar a.on{background:var(--sel);color:var(--text)}
.tabbar svg{width:1.25rem;height:1.25rem;flex:none}
.fab{display:grid;place-items:center;flex:none;width:4rem;height:4rem;border-radius:50%;background:var(--primary);color:var(--on-p);box-shadow:0 4px 16px rgba(0,0,0,.18)}
.fab svg{width:1.5rem;height:1.5rem}
.phone .ph{border-bottom:0;padding-bottom:0}
.app[data-shell] .phone .ph .tt{display:block}
.phone .ph h1{font-size:var(--t-page);font-weight:650}
.phone .ph .eyb{margin-top:var(--s1);font-size:var(--t-md)}
.phone .prog.ring{display:flex;flex-direction:row;align-items:center;gap:var(--s3);padding:var(--s3) var(--s4);border-radius:var(--r);background:var(--bg)}
.rg{flex:none;width:3.25rem;height:3.25rem}
.rg circle{fill:none;stroke-width:5}
.rg .tr{stroke:var(--line)}
.rg .vl{stroke:var(--primary);stroke-linecap:round}
.prog.ring p{display:flex;align-items:baseline;gap:var(--s1);color:var(--text)}
.prog.ring b{font-size:var(--t-page);font-weight:600;line-height:1.2;letter-spacing:-.025em}
.prog.ring .of{color:var(--muted);font-size:var(--t-md)}
.prog.ring small{color:var(--muted);font-size:var(--t-xs)}
.wk{display:flex;gap:var(--s2);margin:0 calc(-1 * var(--s4));padding:0 var(--s4) var(--s1);overflow-x:auto;scrollbar-width:none}
.wk li{display:flex;flex:none;flex-direction:column;align-items:center;gap:2px;width:2.875rem;padding:var(--s3) 0 var(--s2);border-radius:var(--r-lg);background:var(--bg);box-shadow:0 1px 2px rgba(0,0,0,.05),0 6px 16px -8px rgba(0,0,0,.12);list-style:none}
.wk .dw{color:var(--muted);font-size:var(--t-xs);font-weight:500}
.wk .dn{font-size:var(--t-md);font-weight:600;line-height:1.5;font-variant-numeric:tabular-nums}
.wk .dd{display:flex;gap:2px;height:.375rem}
.wk .dd i{width:.375rem;height:.375rem;border-radius:50%;background:var(--ok)}
.gl-cards{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:var(--s3)}
.gc{display:flex;flex-direction:column;gap:var(--s2);padding:var(--s4);border-radius:var(--r-lg);background:var(--bg);box-shadow:0 1px 2px rgba(0,0,0,.05),0 6px 16px -8px rgba(0,0,0,.12)}
.gc.gn{grid-column:1/-1;flex-direction:row;align-items:center;gap:var(--s4)}
.gc.gd:last-child{grid-column:1/-1}
.gk{color:var(--muted);font-size:var(--t-xs);font-weight:600;letter-spacing:.04em;text-transform:uppercase}
.gn .gk{color:var(--ok-ink)}
.gn .gt{display:flex;flex-direction:column;flex:none;padding-right:var(--s4);border-right:2px solid var(--ok-t)}
.gn .gt b{font-size:var(--t-page);font-weight:650;line-height:1.2;letter-spacing:-.025em}
.gn .gt small{color:var(--muted);font-size:var(--t-xs)}
.gn .gb{flex:1;min-width:0}
.gn .gb b{font-size:var(--t-lg);font-weight:600;line-height:1.35}
.gn>.ic{flex:none;width:1.25rem;height:1.25rem;color:var(--muted)}
.gr{display:flex;align-items:center;gap:var(--s3)}
.gr .rg{width:3.5rem;height:3.5rem}
.gr p{display:flex;align-items:baseline;gap:2px}
.gr p b{font-size:var(--t-page);font-weight:650;line-height:1.2;letter-spacing:-.025em}
.gr p .of{color:var(--muted);font-size:var(--t-lg);font-weight:500}
.gr>.ic{margin-left:auto;width:1.25rem;height:1.25rem;color:var(--muted)}
.gx{background:var(--bad-t2)}
.gx .gk,.gx p b{color:var(--bad-ink)}
.gi{display:grid;place-items:center;flex:none;width:3.5rem;height:3.5rem;border-radius:50%;background:var(--bad);color:#fff}
.gi .ic{width:1.5rem;height:1.5rem}
.app[data-shell] .phone .band{min-height:2.75rem;padding:0 var(--s1);background:none;font-size:var(--t-sm)}
.app[data-shell] .phone .band .n{background:var(--sel)}
.phone .band .ba{display:inline-flex;padding:var(--s2) var(--s3);border-radius:999px;background:var(--bad-t2);color:var(--bad-ink)}
.phone .tl .row{padding:var(--s3) 0}
.phone .tl .mk{width:1.5rem;height:1.5rem;margin-top:0}
.phone .tl .tt b{font-size:var(--t-md);line-height:1.5}
.phone .tl .mt{font-size:var(--t-13)}
.phone .tl .go{display:none}
.phone .ph-t{display:none}
.phone .band .ba:not(.bg){display:none}
.phone .ph{padding-top:var(--s5)}
`

// tabs shows four screens at most, the way the phone's pill does: the window slides so the current screen is always in it.
func (c *mockCtx) tabs() string {
	n := len(c.spec.Screens)
	from := 0
	if n > 4 {
		from = min(max(c.idx-1, 0), n-4)
	}
	var b strings.Builder
	b.WriteString(`<nav class="tabbar" data-k="tabs" aria-label="Screens">`)
	for i := from; i < min(from+4, n); i++ {
		s := c.spec.Screens[i]
		cls := ""
		if i == c.idx {
			cls = ` class="on" aria-current="page"`
		}
		fmt.Fprintf(&b, `<a%s href="%s" data-screen="%s">%s<span>%s</span></a>`, cls, esc(c.screenURL(s.ID)), esc(s.ID), icon(navIcon(s, true)), esc(s.Name))
	}
	b.WriteString(`</nav>`)
	return b.String()
}

// mobileApp draws a phone with a tab bar only for the Mobile device; Desktop and Tablet get the app at their own
// width, as a person using the same app in a browser would see it.
func (c *mockCtx) mobileApp() (string, string) {
	if c.device != "mobile" {
		return c.appPage()
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="app" data-shell="app" data-flavour="%s" data-mood="%s"%s><div class="stage"><div class="phone" data-k="phone"><header class="top" data-k="topbar">%s</header><main class="scr">%s</main><div class="dock">%s`,
		map[bool]string{true: "play", false: "calm"}[c.playful()], esc(c.spec.Mood), map[bool]string{true: " data-planner", false: ""}[c.plannerShell()], c.topBar(), c.composeScreen(), c.tabs())
	if _, _, ok := creates(c.scr.Cta); ok && c.fab() {
		fmt.Fprintf(&b, `<button type="button" class="fab" data-k="add" aria-label="%s">%s</button>`, esc(c.scr.Cta), iconPlusLg)
	}
	b.WriteString(`</div></div></div></div>`)
	return layoutsCSS + appCSS + mobileCSS + c.flavourCSS(), b.String()
}

// topBar is the phone's bar: the menu that opens the screens, the app's name, and the page's more menu, as in OpenTodo.
func (c *mockCtx) topBar() string {
	return `<button type="button" class="tbtn" aria-label="Menu">` + icon("menu") + `</button>` + c.brandMark() + `<button type="button" class="tbtn" aria-label="More">` + icon("more") + `</button>`
}

const iconPlusLg = `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"/></svg>`

// fab is whether the screen's own add action is the round button on the phone rather than a button on the page.
func (c *mockCtx) fab() bool {
	switch layoutOf(c.scr) {
	case layoutList, layoutChart, layoutBoard, layoutCalendar:
		return c.phone()
	}
	return false
}
