package ui

import (
	"fmt"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

const shopCSS = `
.product .plate{aspect-ratio:5/4}
.product{display:flex;flex-direction:column}
.product h3{margin-top:var(--s3)}
.product p{color:var(--muted);font-size:var(--t-sm)}
.buy{display:flex;align-items:center;justify-content:space-between;gap:var(--s3);margin-top:auto;padding-top:var(--s3)}
.price{font-size:var(--t-md);font-weight:500}
.per{color:var(--muted);font-size:var(--t-sm)}
.pdp{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr);gap:var(--s7);align-items:center}
.pdp .plate{aspect-ratio:1}
.pdp .info{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s4)}
.pdp .info .rows{align-self:stretch}
.price.big{font-size:var(--t-xl);font-weight:600}
@container (max-width:40rem){.pdp{grid-template-columns:minmax(0,1fr);gap:var(--s5)}}
`

func (c *mockCtx) shelfMain() string {
	s := c.scr
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page" data-layout="shelf">%s`, c.pageHeader(layoutList, true))
	if len(s.Items) > 0 {
		fmt.Fprintf(&b, `<div class="shelf" data-k="products" style="%s">`, gridStyle(len(s.Items), 2))
		for i, it := range s.Items {
			fmt.Fprintf(&b, `<article class="product row-toggle">%s<h3>%s</h3>%s<div class="buy">%s<button type="button" class="btn ghost" data-add>Add</button></div></article>`,
				plate(i), esc(it.Title), pText(it.Text, ""), cmpStr(priceTag(it, ""), `<span class="meta num">`+esc(it.Meta)+`</span>`))
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

func (c *mockCtx) productMain() string {
	s := c.scr
	var price string
	var facts []rolecontext.MockItem
	for _, it := range s.Items {
		if _, _, ok := priceOf(it); ok && price == "" && hasAny(words(it.Title), "price", "cost") {
			price = priceTag(it, "big")
			continue
		}
		facts = append(facts, it)
	}
	if price == "" {
		for i, it := range facts {
			if p := priceTag(it, "big"); p != "" {
				price, facts = p, append(facts[:i:i], facts[i+1:]...)
				break
			}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page" data-layout="product"><div class="pdp" data-k="product">%s<div class="info">`, plate(0))
	if s.Eyebrow != "" {
		fmt.Fprintf(&b, `<p class="eyb">%s</p>`, esc(s.Eyebrow))
	}
	fmt.Fprintf(&b, `<h1>%s</h1>%s%s`, esc(s.Headline), price, pText(s.Tagline, "lede"))
	if s.Cta != "" {
		fmt.Fprintf(&b, `<button type="button" class="btn lg" data-add>%s</button>`, esc(s.Cta))
	}
	if len(facts) > 0 {
		b.WriteString(`<ul class="rows">`)
		for _, it := range facts {
			fmt.Fprintf(&b, `<li class="row"><span class="lbl">%s</span><span class="meta" style="max-width:none">%s</span></li>`, esc(it.Title), esc(cmpStr(it.Text, it.Meta)))
		}
		b.WriteString(`</ul>`)
	}
	b.WriteString(`</div></div></div>`)
	return b.String()
}
