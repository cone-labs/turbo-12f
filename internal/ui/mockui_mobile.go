package ui

import (
	"fmt"
	"strings"
)

const mobileCSS = `
html{scroll-padding-bottom:calc(var(--s8) + var(--s4))}
.stage{min-height:100vh}
.phone{position:relative;display:flex;flex-direction:column;width:100%;max-width:30rem;min-height:100vh;margin:0 auto;background:var(--ground);font-family:var(--font)}
.top{display:flex;align-items:center;height:3rem;padding:0 var(--s4)}
.scr{flex:1;padding:var(--s1) var(--s4) var(--s5)}
.dock{position:sticky;bottom:0;z-index:5;display:flex;align-items:flex-end;justify-content:center;gap:var(--s2);padding:var(--s7) var(--s3) calc(var(--s2) + env(safe-area-inset-bottom,0));background:linear-gradient(transparent,var(--ground) 60%);pointer-events:none}
.dock>*{pointer-events:auto}
.tabbar{display:flex;flex:1;max-width:20rem;gap:2px;padding:var(--s1);border:1px solid var(--line);border-radius:999px;background:var(--bg)}
.tabbar a{display:flex;flex:1;min-width:0;height:3.5rem;flex-direction:column;align-items:center;justify-content:center;gap:2px;border-radius:999px;color:var(--muted);font-size:var(--t-xs);font-weight:500;line-height:1.1;text-align:center;overflow-wrap:anywhere}
.tabbar a.on{background:var(--sel);color:var(--text)}
.tabbar svg{width:1.25rem;height:1.25rem;flex:none}
.fab{display:grid;place-items:center;flex:none;width:4rem;height:4rem;border-radius:50%;background:var(--primary);color:var(--on-p)}
.fab svg{width:1.5rem;height:1.5rem}
.phone .ph{border-bottom:0;padding-bottom:0}
.phone .ph h1{font-size:var(--t-page)}
.phone .prog.ring{display:flex;flex-direction:row;align-items:center;gap:var(--s3);padding:var(--s3) var(--s4);border-radius:var(--r);background:var(--bg)}
.rg{flex:none;width:3.25rem;height:3.25rem}
.rg circle{fill:none;stroke-width:5}
.rg .tr{stroke:var(--line)}
.rg .vl{stroke:var(--primary);stroke-linecap:round}
.prog.ring p{display:flex;align-items:baseline;gap:var(--s1);color:var(--text)}
.prog.ring b{font-size:var(--t-page);font-weight:600;line-height:1.2;letter-spacing:-.025em}
.prog.ring .of{color:var(--muted);font-size:var(--t-md)}
.prog.ring small{color:var(--muted);font-size:var(--t-xs)}
`

// playCSS is the playful flavour of the phone app, drawn at every width: the same app, rows as rewards, a tree behind them.
const playCSS = `
.app[data-flavour=play] .page.ap{max-width:44rem;margin-inline:0}
.app[data-flavour=play][data-nav=side] .mn{background:var(--ground)}
.scene{aspect-ratio:2/1;max-height:14rem;overflow:hidden;border-radius:var(--r);background:var(--ground)}
.scene svg{width:100%;height:100%}
.app[data-flavour=play] .ap .ph .sub{color:var(--text);font-size:var(--t-lg);font-weight:700}
.app[data-flavour=play] .ap .ph h1{font-weight:700}
.app[data-flavour=play] .ap .rows{display:flex;flex-direction:column;gap:var(--s2);padding:0;background:none}
.app[data-flavour=play] .ap .row{align-items:center;min-height:4.75rem;padding:0 var(--s4);border-bottom:0;border-radius:999px;background:var(--bg);background-image:none}
.app[data-flavour=play] .ap .row:hover{background:var(--bg)}
.app[data-flavour=play] .ap .rt b{font-size:var(--t-md);font-weight:700}
.app[data-flavour=play] .ap .row>.meta{order:2;align-self:center;margin:0;font-size:var(--t-sm)}
.app[data-flavour=play] .ap .row>.mk{order:3;display:grid;place-items:center;flex:none;position:relative;width:2.875rem;height:2.375rem;margin:0;border:0;border-radius:var(--r-sm);background:var(--field);box-shadow:0 3px 0 var(--line);color:var(--primary)}
.app[data-flavour=play] .ap .row:not(.s-done):not(.s-bad)>.mk::after{content:"";width:.9rem;height:.5rem;margin-top:-4px;border-bottom:3px solid currentcolor;border-left:3px solid currentcolor;transform:rotate(-45deg);opacity:.55}
.app[data-flavour=play] .ap .row.s-done>.mk{background:var(--primary);box-shadow:0 3px 0 var(--sel);color:var(--on-p)}
.app[data-flavour=play] .ap .row.s-bad>.mk{background:var(--bad-t);color:var(--text)}
.app[data-flavour=play] .ap .row>.mk svg{width:1rem;height:1rem}
.app[data-flavour=play] .ap .tk{grid-template-columns:minmax(0,1fr) auto auto;align-items:center}
.app[data-flavour=play] .ap .tk .rt{display:contents}
.app[data-flavour=play] .ap .tk .tt{display:block;grid-column:1}
.app[data-flavour=play] .ap .tk .meta{display:flex;grid-column:2;margin:0}
.app[data-flavour=play] .ap .tk .mk{grid-column:3}
.app[data-flavour=play] .prog{padding:var(--s3) var(--s5);border-radius:999px;background:var(--bg)}
.app[data-flavour=play] .prog b{font-family:var(--font);font-size:var(--t-md);font-weight:700}
.app[data-flavour=play] .ap .mrow,.app[data-flavour=play] .ap .grow{min-height:0;padding:var(--s3) var(--s4);border-radius:var(--r)}
.app[data-flavour=play] .band{background:var(--bg)}
.app[data-flavour=play] .band .n{background:var(--field)}
.app[data-flavour=play] .seg{display:flex;flex-wrap:wrap;gap:var(--s2);height:auto}
.app[data-flavour=play] .seg i{width:var(--s3);height:var(--s3);border:2px solid var(--line);border-radius:50%;background:none}
.app[data-flavour=play] .seg i.on{border-color:var(--primary);background:var(--primary)}
`

// tabIcon draws a screen's tab from what the screen is: plain geometry, never an emoji.
func tabIcon(layout string) string {
	var p string
	switch layout {
	case layoutCalendar:
		p = `<rect x="3" y="4.5" width="14" height="12" rx="2"/><path d="M3 8.5h14M7 3v3M13 3v3"/>`
	case layoutChart:
		p = `<path d="M4 16V9M10 16V4M16 16v-5"/>`
	case layoutBoard:
		p = `<rect x="3" y="3.5" width="4" height="13" rx="1"/><rect x="8.5" y="3.5" width="4" height="8" rx="1"/><rect x="14" y="3.5" width="3" height="10.5" rx="1"/>`
	case layoutForm:
		p = `<rect x="3.5" y="3.5" width="13" height="13" rx="3"/><path d="M10 7v6M7 10h6"/>`
	case layoutSettings:
		p = `<path d="M3 6h14M3 14h14"/><circle cx="7" cy="6" r="2" class="f"/><circle cx="13" cy="14" r="2" class="f"/>`
	case layoutDetail, layoutFeed:
		p = `<path d="M5 3.5h10v13H5z"/><path d="M8 7.5h4M8 10.5h4M8 13.5h2"/>`
	default:
		p = `<circle cx="10" cy="10" r="7"/><path d="M7 10.2l2.2 2.2L13.2 8"/>`
	}
	return `<svg viewBox="0 0 20 20" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">` + p + `</svg>`
}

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
		fmt.Fprintf(&b, `<a%s href="%s" data-screen="%s">%s<span>%s</span></a>`, cls, esc(c.screenURL(s.ID)), esc(s.ID), tabIcon(layoutOf(s)), esc(s.Name))
	}
	b.WriteString(`</nav>`)
	return b.String()
}

// scene is the plate behind a playful list: a sky, the ground and a tree that grows with what has been done.
func (c *mockCtx) scene() string {
	done, total := 0, len(c.scr.Items)
	for _, it := range c.scr.Items {
		if statusOf(it) == statusDone {
			done++
		}
	}
	f := float64(done) / float64(max(total, 1))
	trunk := 24 + 38*f
	top := 150 - trunk
	return fmt.Sprintf(`<div class="scene" data-k="scene" role="img" aria-label="A tree grown to %d of %d"><svg viewBox="0 0 320 160" preserveAspectRatio="xMidYMax slice" aria-hidden="true">`+
		`<ellipse cx="160" cy="178" rx="240" ry="56" style="fill:var(--primary);opacity:.3"/>`+
		`<rect x="153" y="%.0f" width="14" height="%.0f" rx="3" style="fill:var(--text);opacity:.4"/>`+
		`<circle cx="%.0f" cy="%.0f" r="%.0f" style="fill:var(--primary);opacity:.65"/>`+
		`<circle cx="%.0f" cy="%.0f" r="%.0f" style="fill:var(--accent);opacity:.7"/>`+
		`<circle cx="160" cy="%.0f" r="%.0f" style="fill:var(--primary);opacity:.9"/></svg></div>`,
		done, total, top, trunk+4,
		160-14-16*f, top+10-6*f, 9+14*f,
		160+14+16*f, top+8-6*f, 8+13*f,
		top-6, 14+22*f)
}

// mobileApp draws a phone with a tab bar only for the Mobile device; Desktop and Tablet get the app at their own
// width, as a person using the same app in a browser would see it.
func (c *mockCtx) mobileApp() (string, string) {
	if c.device != "mobile" {
		return c.appPage()
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="app" data-shell="app" data-flavour="%s" data-mood="%s"><div class="stage"><div class="phone" data-k="phone"><header class="top" data-k="topbar">%s</header><main class="scr">%s</main><div class="dock">%s`,
		map[bool]string{true: "play", false: "calm"}[c.playful()], esc(c.spec.Mood), c.brandMark(), c.composeScreen(), c.tabs())
	if _, _, ok := creates(c.scr.Cta); ok && c.fab() {
		fmt.Fprintf(&b, `<button type="button" class="fab" data-k="add" aria-label="%s">%s</button>`, esc(c.scr.Cta), iconPlusLg)
	}
	b.WriteString(`</div></div></div></div>`)
	return layoutsCSS + appCSS + mobileCSS + c.flavourCSS(), b.String()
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
