package ui

import (
	"fmt"
	"strings"
)

const landingCSS = `
.points{gap:0 var(--s6);border-top:1px solid var(--line)}
.pt{padding:var(--s6) 0}
.pt .idx{color:var(--muted);font-size:var(--t-sm)}
.pt h3{margin:var(--s2) 0 var(--s2);font-size:var(--t-lg);line-height:1.3;letter-spacing:-.01em}
.pt p{color:var(--muted)}
.plans{gap:0 var(--s6)}
.plan{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s2);padding:var(--s5) 0;border-top:1px solid var(--line)}
.plan p{color:var(--muted);font-size:var(--t-sm)}
.price{font-size:var(--t-title);font-weight:600;letter-spacing:-.03em}
.per{color:var(--muted);font-size:var(--t-sm)}
.plan .btn{margin-top:var(--s3)}
`

func (c *mockCtx) landingMain() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<div class="page" data-layout="landing">`)
	plans := pricedCount(s.Items) >= 2
	if c.idx == 0 {
		b.WriteString(c.opening(c.ctaButton("lg")+c.nextLink(), windowPlate()))
	} else {
		b.WriteString(c.pageHeader(layoutList, !plans))
	}
	if plans {
		fmt.Fprintf(&b, `<div class="plans" data-k="plans" style="%s">`, gridStyle(len(s.Items), 1))
		for _, it := range s.Items {
			fmt.Fprintf(&b, `<article class="plan row-toggle"><h3>%s</h3>%s%s%s</article>`, esc(it.Title), priceTag(it, ""), pText(it.Text, ""), ghostIf(s.Cta))
		}
		b.WriteString(`</div>`)
	} else if len(s.Items) > 0 {
		fmt.Fprintf(&b, `<div class="points" data-k="points" style="%s">`, gridStyle(len(s.Items), 1))
		for i, it := range s.Items {
			fmt.Fprintf(&b, `<article class="pt row-toggle"><span class="idx num">%02d</span><h3>%s</h3>%s</article>`, i+1, esc(it.Title), pText(it.Text, ""))
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}
