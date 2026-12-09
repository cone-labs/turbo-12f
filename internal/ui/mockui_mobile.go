package ui

import (
	"fmt"
	"strings"
)

// mobileApp draws a phone with a tab bar only for the Mobile device; Desktop and Tablet get the app at their own
// width, as a person using the same app in a browser would see it.
func (c *mockCtx) mobileApp() (string, string) {
	if c.device != "mobile" {
		return c.appPage()
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="stage"><div class="phone" data-k="phone"><div class="status"><b class="num">9:41</b></div><div class="scr">%s</div><nav class="tabbar" data-k="tabs" aria-label="Screens">`, c.composeScreen())
	for i, s := range c.spec.Screens {
		cls := ""
		if i == c.idx {
			cls = ` class="on" aria-current="page"`
		}
		fmt.Fprintf(&b, `<a%s href="%s" data-screen="%s"><i aria-hidden="true"></i><span>%s</span></a>`, cls, esc(c.screenURL(s.ID)), esc(s.ID), esc(s.Name))
	}
	b.WriteString(`</nav></div></div>`)
	return layoutsCSS + `
.stage{min-height:100vh;display:grid;place-items:center;padding:var(--s6) var(--s4);background:var(--field)}
.phone{position:relative;width:min(100%,24.5rem);min-height:48rem;border-radius:var(--r-phone);box-shadow:0 0 0 1px var(--line);background:var(--bg);display:flex;flex-direction:column;overflow:hidden}
.status{display:flex;justify-content:center;padding:var(--s3) var(--s5) var(--s1);font-size:var(--t-xs)}
.scr{flex:1;padding:var(--s4) var(--s4) var(--s5);font-family:var(--font)}
.scr .ph h1{font-size:var(--t-xl)}
.tabbar{position:sticky;bottom:0;display:flex;justify-content:space-around;padding:var(--s3) var(--s2) var(--s4);background:var(--bg);border-top:1px solid var(--line)}
.tabbar a{position:relative;display:flex;flex-direction:column;align-items:center;gap:var(--s1);min-width:3.5rem;color:var(--muted);font-size:var(--t-xs);font-weight:500}
.tabbar i{width:1.25rem;height:3px;border-radius:2px;background:var(--line)}
.tabbar a.on{color:var(--text)}.tabbar a.on i{background:var(--primary)}
@media(max-width:480px){.stage{padding:0;display:block}.phone{width:100%;min-height:100vh;border-radius:0;box-shadow:none}}
`, b.String()
}
