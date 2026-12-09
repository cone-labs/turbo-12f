package ui

import (
	"fmt"
	"strings"
)

const portfolioCSS = `
@container (max-width:36rem){.work .plate{aspect-ratio:16/10}}
.tile .tl{display:flex;align-items:baseline;justify-content:space-between;gap:var(--s3);margin-top:var(--s3)}
.tile p{color:var(--muted);font-size:var(--t-sm)}
.plate.wide{aspect-ratio:21/9}
.case{display:grid;grid-template-columns:minmax(0,2fr) minmax(0,1fr);gap:var(--s7);align-items:start}
.case>div{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s5)}
.case .prose{font-size:var(--t-xl)}
.facts{list-style:none;border-top:1px solid var(--line)}
.facts li{display:flex;flex-direction:column;gap:2px;padding:var(--s3) 0;border-bottom:1px solid var(--line)}
@container (max-width:40rem){.case{grid-template-columns:minmax(0,1fr);gap:var(--s5)}}
`

func (c *mockCtx) portfolioMain() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<div class="page" data-layout="portfolio">`)
	if c.idx == 0 {
		b.WriteString(c.opening(c.ctaButton("lg"), ""))
	} else {
		b.WriteString(c.pageHeader(layoutList, true))
	}
	if len(s.Items) > 0 {
		fmt.Fprintf(&b, `<div class="work" data-k="work" style="%s">`, gridStyle(len(s.Items), 1))
		for i, it := range s.Items {
			fmt.Fprintf(&b, `<article class="tile row-toggle">%s<div class="tl"><h3>%s</h3><span class="meta num">%s</span></div>%s</article>`, plate(i), esc(it.Title), esc(it.Meta), pText(it.Text, ""))
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

func (c *mockCtx) caseMain() string {
	s := c.scr
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page" data-layout="case">%s<div class="plate wide" data-k="cover">%s</div><div class="case" data-k="case"><div>`, c.pageHeader(layoutDetail, false), strings.TrimSuffix(strings.TrimPrefix(plate(2), `<div class="plate">`), `</div>`))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="prose">%s</p>`, esc(s.Tagline))
	}
	if cta := c.ctaButton("lg"); cta != "" {
		fmt.Fprintf(&b, `<div class="acts-row">%s</div>`, cta)
	}
	b.WriteString(`</div>`)
	if len(s.Items) > 0 {
		b.WriteString(`<ul class="facts">`)
		for _, it := range s.Items {
			fmt.Fprintf(&b, `<li><span class="lbl">%s</span><span>%s</span></li>`, esc(it.Title), esc(cmpStr(it.Text, it.Meta)))
		}
		b.WriteString(`</ul>`)
	}
	b.WriteString(`</div></div>`)
	return b.String()
}
