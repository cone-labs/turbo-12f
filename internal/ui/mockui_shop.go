package ui

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// The shop draws two real shops, measured in design/mock-references/shop.md:
// Volare Bread (warm: one ink, ruled box, centred cards) and Shopify Horizon
// (clean: black buttons, 4/5 pictures, summary panel). The mood picks one, the
// calm mood takes Horizon's structure with Volare's text cart and rule.
const (
	flavourWarm  = "warm"
	flavourCalm  = "calm"
	flavourClean = "clean"
)

func shopFlavourOf(spec rolecontext.MockUISpec) string {
	switch spec.Mood {
	case "warm", "festive", "playful", "elegant":
		return flavourWarm
	case "calm":
		return flavourCalm
	case "techy", "bold", "dark":
		return flavourClean
	}
	if readableOn(safeTheme(spec.Theme).Background) == "#ffffff" {
		return flavourClean
	}
	return flavourCalm
}

const shopCSS = `
.shop .mn{padding-top:var(--s7)}
.shop .mn.pg-product{padding-top:var(--s5)}
.shop .price,.shop .num{font-family:inherit}
.ann{display:flex;align-items:center;justify-content:center;min-height:2.5rem;padding:var(--s2) var(--gutter);background:var(--primary);color:var(--on-p);font-size:var(--t-sm);text-align:center;text-wrap:balance}
.sh{display:grid;grid-template-columns:minmax(0,auto) minmax(0,1fr) auto;align-items:center;column-gap:var(--s6);width:calc(100% - 2 * var(--gutter));max-width:var(--wide);min-height:4.125rem;margin:0 auto}
.wm{min-width:0;padding:var(--s3) 0;font-size:var(--t-md);font-weight:600;letter-spacing:-.01em;overflow-wrap:anywhere}
.sh nav{display:flex;gap:var(--s5);min-width:0;overflow-x:auto}
.sh nav a{padding:var(--s2) 0;font-size:var(--t-sm);white-space:nowrap}
.sh a[aria-current]{text-decoration:underline;text-underline-offset:.35em}
@supports(animation-timeline:scroll()){.sh nav{--fade-size:2rem;mask:linear-gradient(#000,#000) no-clip subtract,linear-gradient(to right,#000,transparent) 0 0/var(--fade-start) 100% no-repeat no-clip,linear-gradient(to right,transparent,#000) 100% 0/var(--fade-end) 100% no-repeat no-clip;animation:fade-start linear both,fade-end linear both;animation-timeline:scroll(self inline);animation-range:0 var(--fade-size),calc(100% - var(--fade-size)) 100%}}
.tools{display:flex;align-items:center;gap:var(--s4);justify-self:end;font-size:var(--t-sm)}
.cartl{display:inline-flex;align-items:center;gap:var(--s1);white-space:nowrap}
.ico,.bag{position:relative;display:grid;flex:none;place-items:center;width:1.5rem;height:1.5rem}
.ico svg,.bag svg{width:1.25rem;height:1.25rem}
.bag b{position:absolute;top:-.5rem;right:-.5rem;display:grid;place-items:center;min-width:1.25rem;height:1.25rem;padding:0 var(--s1);border-radius:999px;background:var(--text);color:var(--bg);font-size:var(--t-xs);font-weight:500;line-height:1}
.shop[data-flavour=warm] .sh{grid-template-columns:minmax(0,1fr) minmax(0,auto) minmax(0,1fr);min-height:var(--s8);border-bottom:1px solid var(--plum)}
.shop[data-flavour=warm] .wm{font-size:var(--t-sm);font-weight:500}
.shop[data-flavour=calm] .sh{border-bottom:1px solid var(--plum)}
@media(max-width:40rem){
.sh,.shop[data-flavour=warm] .sh{grid-template-columns:minmax(0,1fr) auto;grid-template-rows:minmax(3.5rem,auto) auto;grid-template-areas:"wm tools" "nav nav"}
.wm{grid-area:wm}
.sh nav{grid-area:nav;gap:var(--s4);overflow-x:auto}
.tools{grid-area:tools}
}
.sp{display:flex;flex-wrap:wrap;align-items:flex-end;justify-content:space-between;gap:var(--s3) var(--s6)}
.sp .link{font-size:var(--t-sm)}
.sp .ttl{display:flex;align-items:center;gap:var(--s3)}
[data-layout=cart] .sp h1{font-size:var(--t-xl)}
.chip{display:inline-grid;flex:none;place-items:center;min-width:1.5rem;min-height:1.5rem;padding:0 var(--s2);border-radius:999px;background:var(--field);font-size:var(--t-sm);font-weight:500}
.shop[data-flavour=warm] .sp{flex-direction:column;align-items:center;gap:var(--s3);text-align:center}
.shop[data-flavour=warm] .hd{width:100%}
.shop[data-flavour=warm] .ttl{justify-content:center}
.shop[data-flavour=warm] h1{font-weight:400;letter-spacing:normal}
.shop[data-flavour=warm] .sub{max-width:31.25rem;margin-inline:auto}
.shop .shelf{--rg:var(--s5);gap:0 var(--s4);margin-bottom:calc(-1 * var(--rg))}
.shop[data-flavour=warm] .shelf{--rg:var(--s6);column-gap:var(--s6)}
.product{display:grid;grid-template-rows:repeat(5,auto);grid-template-rows:subgrid;grid-row:span 5;row-gap:0;justify-self:start;width:100%;max-width:30rem;min-width:0;overflow-wrap:break-word}
.product>.plate{grid-row:1;aspect-ratio:4/5;border-radius:0}
.product>h3{grid-row:2;align-self:end;margin-top:var(--s3);font-size:var(--t-sm);font-weight:400;line-height:1.4}
.product>.t{grid-row:3;margin-top:var(--s1);color:var(--muted);font-size:var(--t-sm);text-wrap:pretty}
.product>.cost{grid-row:4;margin-top:var(--s1);font-size:var(--t-xs);font-weight:500}
.product>footer{grid-row:5;margin:var(--s3) 0 var(--rg)}
.product>.cost .per,.product>.cost .meta{max-width:none;font-size:var(--t-xs)}
.badge{position:absolute;top:var(--s2);left:var(--s2);padding:var(--s1) var(--s2);border-radius:var(--r-sm);background:var(--accent);color:var(--on-a);font-size:var(--t-xs);font-weight:500}
.shop[data-flavour=warm] .product{justify-self:center;text-align:center}
.shop[data-flavour=warm] .product>.plate{aspect-ratio:1;border-radius:var(--r);background:none}
.shop[data-flavour=warm] .product>.plate svg{inset:18%;width:64%;height:64%}
.shop[data-flavour=warm] .product>h3{max-width:14rem;margin-inline:auto;font-size:var(--t-lg);text-wrap:balance}
.shop[data-flavour=warm] .product>.cost,.shop[data-flavour=warm] .product>.cost .per,.shop[data-flavour=warm] .product>.cost .meta{font-size:var(--t-sm);font-weight:400}
.shop[data-flavour=warm] .btn.ghost{min-height:2.625rem;padding:0 var(--s6);border:1px solid var(--rule);background:var(--surface);box-shadow:none;font-weight:500}
@media(hover:hover){.shop[data-flavour=warm] .btn.ghost:hover{background:var(--field)}}
.btn:disabled{color:var(--muted);cursor:default}
.btn.ghost:disabled:hover{background:none}
@container (max-width:36rem){.shop .shelf,.shop[data-flavour=warm] .shelf{--rg:var(--s5);column-gap:var(--s3)}.shop[data-flavour=warm] .btn.ghost{padding:0 var(--s4)}}
.pdp{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr);gap:var(--s7);align-items:start}
.pdp .plate{aspect-ratio:4/5;border-radius:0}
.pdp .info{position:sticky;top:var(--s5);display:flex;flex-direction:column;gap:var(--s4);min-width:0}
@container (min-width:56rem){.shop:not([data-flavour=warm]) .pdp{grid-template-columns:minmax(0,2fr) minmax(0,1fr)}}
.pdp .head{display:flex;flex-direction:column;gap:var(--s1)}
.pdp .body{display:flex;flex-direction:column;gap:var(--s4)}
.pdp .body .lede{font-size:var(--t-sm)}
.pdp .cost{padding-bottom:var(--s4);border-bottom:1px solid var(--line)}
.pdp .price{font-size:var(--t-sm);font-weight:500}
.buyrow{display:flex;gap:var(--s3)}
.qty{display:flex;flex:none;align-items:center;justify-content:space-between;gap:var(--s3);width:7.875rem;min-height:3.25rem;padding:0 var(--s4);border:1px solid var(--line);border-radius:var(--r);font-size:var(--t-sm)}
.buyrow .btn{flex:1;min-width:0;min-height:3.25rem;font-size:var(--t-sm);font-weight:400}
.facts{align-self:stretch}
.facts .val{margin-left:auto;color:var(--text);text-align:right}
.shop[data-flavour=warm] .pdp{grid-template-columns:minmax(0,1fr) minmax(0,1fr);grid-template-rows:auto 1fr auto auto;grid-template-areas:"pic head" "pic body" "pic buy" "facts facts";gap:0;align-items:stretch;border:1px solid var(--rule)}
.shop[data-flavour=warm] .pdp .info{display:contents}
.shop[data-flavour=warm] .pic{grid-area:pic;display:grid;place-items:center;padding:var(--s7) var(--s6);border-right:1px solid var(--rule)}
.shop[data-flavour=warm] .pic .plate{width:100%;max-width:31.25rem;aspect-ratio:5/6;background:none}
.shop[data-flavour=warm] .head{grid-area:head;align-items:center;padding:var(--s5);border-bottom:1px solid var(--rule);text-align:center}
.shop[data-flavour=warm] .head h1{font-size:var(--t-xl)}
.shop[data-flavour=warm] .body{grid-area:body;align-items:center;justify-content:center;padding:var(--s6) var(--s5);text-align:center}
.shop[data-flavour=warm] .body>*{max-width:26rem}
.shop[data-flavour=warm] .cost{padding-bottom:0;border-bottom:0}
.shop[data-flavour=warm] .facts{grid-area:facts;border-top-color:var(--rule)}
.shop[data-flavour=warm] .facts .row{padding-inline:var(--s5);border-bottom-color:var(--rule)}
.shop[data-flavour=warm] .facts .row:last-child{border-bottom:0}
.shop[data-flavour=warm] .buyrow{grid-area:buy;display:grid;gap:0}
.shop[data-flavour=warm] .qty{width:auto;min-height:3.125rem;justify-content:center;gap:var(--s6);padding:0;border:0;border-top:1px solid var(--rule);border-radius:0}
.shop[data-flavour=warm] .buyrow .btn{min-height:4rem;border-radius:0;font-weight:500}
@container (max-width:40rem){
.pdp,.shop:not([data-flavour=warm]) .pdp{grid-template-columns:minmax(0,1fr);gap:var(--s5)}
.pdp .info{position:static}
.shop[data-flavour=warm] .pdp{grid-template-columns:minmax(0,1fr);grid-template-rows:auto;grid-template-areas:"head" "pic" "body" "buy" "facts";gap:0}
.shop[data-flavour=warm] .pic{padding:var(--s5);border-right:0;border-bottom:1px solid var(--rule)}
.shop[data-flavour=warm] .pic .plate{max-width:20rem}
}
.cartx{display:grid;gap:var(--s7);align-items:start}
.lines{border-top:0}
.line{display:grid;grid-template-columns:auto minmax(0,1fr) auto;gap:var(--s4);padding:var(--s4) 0}
.line .plate{width:7.5rem;aspect-ratio:4/5;border-radius:0}
.line .rt b{font-weight:400}
.line .price{font-size:var(--t-sm);font-weight:500}
.sumpanel{position:sticky;top:var(--s5);display:flex;flex-direction:column;gap:var(--s4);padding:var(--s3) var(--s6) var(--s6);background:var(--field)}
.sumtot{display:flex;align-items:baseline;justify-content:space-between;gap:var(--s3);padding:var(--s4) 0;border-top:1px solid var(--line);font-weight:500}
.sumtot b{font-size:var(--t-md);font-weight:500}
.note{color:var(--muted);font-size:var(--t-sm)}
.sumpanel .btn{width:100%;min-height:3.25rem;font-size:var(--t-sm);font-weight:400}
.back{align-self:center;font-size:var(--t-sm)}
.shop[data-flavour=warm] .cartx{width:100%;max-width:31.25rem;margin:0 auto;gap:var(--s5)}
.shop[data-flavour=warm] .lines,.shop[data-flavour=warm] .line{border-color:var(--rule)}
.shop[data-flavour=warm] .line{grid-template-columns:5.625rem minmax(0,1fr) auto}
.shop[data-flavour=warm] .line .plate{width:100%;aspect-ratio:1;border-radius:var(--r);background:none}
.shop[data-flavour=warm] .sumpanel{position:static;padding:0;background:none;text-align:right}
.shop[data-flavour=warm] .sumtot{justify-content:flex-end;padding:0;border-top:0;font-weight:400}
.shop[data-flavour=warm] .sumpanel .btn{min-height:4rem;border-radius:0;font-weight:500}
@container (min-width:48rem){.shop:not([data-flavour=warm]) .cartx{grid-template-columns:minmax(0,2fr) minmax(0,1fr)}}
@container (max-width:36rem){.line .plate{width:3.5rem}.sumpanel{padding:var(--s3) var(--s4) var(--s5)}}
`

const (
	iconSearch = `<svg viewBox="0 0 20 20" aria-hidden="true"><circle cx="9" cy="9" r="5.5" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="M13.5 13.5L17 17" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`
	iconUser   = `<svg viewBox="0 0 20 20" aria-hidden="true"><circle cx="10" cy="7" r="3.2" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="M3.5 17c.6-3.2 3.1-5 6.5-5s5.9 1.8 6.5 5" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`
	iconBag    = `<svg viewBox="0 0 20 20" aria-hidden="true"><path d="M4.5 7h11l-.8 9.5h-9.4z" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"/><path d="M7.5 7V5.5a2.5 2.5 0 0 1 5 0V7" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`
)

func (c *mockCtx) shopTemplate(layout string) (css, body string) {
	var main string
	switch layout {
	case layoutList:
		main = c.shelfMain()
	case layoutDetail:
		main = c.productMain()
	case layoutCart:
		main = c.cartMain()
	default:
		main = c.composeScreen()
	}
	return c.shopFrame(layout, main)
}

// shopRule is the ruled-box and outline colour: the theme's text pulled toward the ground until it holds 3:1 (WCAG 1.4.11).
func shopRule(bg, text string) string {
	rule := text
	for t := .45; t < 1; t += .05 {
		if rule = mix(bg, text, t); rolecontext.Contrast(rule, bg) >= 3 {
			break
		}
	}
	return rule
}

func (c *mockCtx) screenOf(layout string) (id string, ok bool) {
	for _, s := range c.spec.Screens {
		if layoutOf(s) == layout {
			return s.ID, true
		}
	}
	return "", false
}

func (c *mockCtx) screenLink(class, id, label string) string {
	attrs := ""
	if class != "" {
		attrs = ` class="` + class + `"`
	}
	if id == c.scr.ID {
		attrs += ` aria-current="page"`
	}
	return fmt.Sprintf(`<a%s href="%s" data-screen="%s">%s</a>`, attrs, esc(c.screenURL(id)), esc(id), label)
}

func (c *mockCtx) shopFrame(layout, main string) (css, body string) {
	flavour := shopFlavourOf(c.spec)
	cart, hasCart := c.screenOf(layoutCart)
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="app shop" data-flavour="%s" style="--rule:%s;--on-a:%s">`, flavour, shopRule(c.th.Background, c.th.Text), readableOn(c.th.Accent))
	if flavour == flavourWarm && layout == layoutList && c.scr.Eyebrow != "" {
		fmt.Fprintf(&b, `<div class="ann" data-k="announcement"><p>%s</p></div>`, esc(c.scr.Eyebrow))
	}
	first := c.spec.Screens[0].ID
	fmt.Fprintf(&b, `<header class="sh" data-k="topbar"><a class="wm" href="%s" data-screen="%s">%s</a>`, esc(c.screenURL(first)), esc(first), esc(c.spec.Brand))
	var links strings.Builder
	for _, s := range c.spec.Screens {
		if !hasCart || s.ID != cart {
			links.WriteString(c.screenLink("", s.ID, esc(s.Name)))
		}
	}
	if links.Len() > 0 {
		fmt.Fprintf(&b, `<nav aria-label="Screens">%s</nav>`, links.String())
	}
	b.WriteString(`<div class="tools">`)
	n := 0
	if layout == layoutCart {
		n = len(c.scr.Items)
	}
	count := fmt.Sprintf(`Cart <b data-cart>%d</b>`, n)
	if flavour == flavourClean {
		b.WriteString(`<span class="ico">` + iconSearch + `</span><span class="ico">` + iconUser + `</span>`)
		count = fmt.Sprintf(`<span class="bag">%s<b data-cart>%d</b></span><span class="sr">Cart</span>`, iconBag, n)
	}
	if hasCart {
		b.WriteString(c.screenLink("cartl", cart, count))
	} else {
		fmt.Fprintf(&b, `<span class="cartl">%s</span>`, count)
	}
	b.WriteString(`</div></header>`)
	cls := "mn"
	if layout == layoutDetail {
		cls += " pg-product"
	}
	fmt.Fprintf(&b, `<main class="%s">%s</main></div>`, cls, main)
	return layoutsCSS + plateCSS + shopCSS, b.String()
}

// shopHead is the page head of every shop screen: title and one muted line, the cta as a plain link at the right.
func (c *mockCtx) shopHead(chip string, withCta bool) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="sp" data-k="header"><div class="hd">`)
	if s.Eyebrow != "" && !(shopFlavourOf(c.spec) == flavourWarm && layoutOf(s) == layoutList) {
		fmt.Fprintf(&b, `<p class="eyb">%s</p>`, esc(s.Eyebrow))
	}
	fmt.Fprintf(&b, `<div class="ttl"><h1>%s</h1>%s</div>`, esc(s.Headline), chip)
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="sub">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(`</div>`)
	if withCta && s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(c.screenLink("link", cart, esc(s.Cta)+iconArrow))
		} else {
			fmt.Fprintf(&b, `<span class="link">%s%s</span>`, esc(s.Cta), iconArrow)
		}
	}
	b.WriteString(`</header>`)
	return b.String()
}

// shopPrice is priceTag with the spec's own digits: money() trims "$9.50" to "$9.5".
func shopPrice(it rolecontext.MockItem, class string) string {
	tag := priceTag(it, class)
	if q, _, ok := priceOf(it); ok {
		tag = strings.Replace(tag, ">"+esc(money(q.Value, q.Unit))+"<", ">"+esc(strings.TrimSpace(priceHead.FindString(it.Meta)))+"<", 1)
	}
	return tag
}

// shopTotal sums the lines in two decimals when any line carries cents.
func shopTotal(v float64, unit string, cents bool) string {
	if !cents {
		return money(v, unit)
	}
	c := int(math.Round(v * 100))
	return fmt.Sprintf("%s.%02d", money(float64(c/100), unit), c%100)
}

var badgeWords = []string{"sale", "new", "sold", "limited", "bestseller", "restocked"}

// shopBadge is the word on a picture's corner, only when the spec's meta is that word and no price.
func shopBadge(it rolecontext.MockItem) string {
	if _, _, ok := priceOf(it); !ok && hasAny(words(it.Meta), badgeWords...) {
		return it.Meta
	}
	return ""
}

func (c *mockCtx) shelfMain() string {
	s := c.scr
	label := "Add to cart"
	if shopFlavourOf(c.spec) == flavourClean {
		label = "Add"
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page" data-layout="shelf">%s`, c.shopHead("", true))
	if len(s.Items) > 0 {
		fmt.Fprintf(&b, `<div class="shelf" data-k="products" style="%s">`, gridStyle(len(s.Items), 2))
		for i, it := range s.Items {
			pic := plate(i)
			if badge := shopBadge(it); badge != "" {
				pic = strings.TrimSuffix(pic, `</div>`) + `<span class="badge">` + esc(badge) + `</span></div>`
			}
			cost := shopPrice(it, "")
			if cost == "" && shopBadge(it) == "" && it.Meta != "" {
				cost = `<span class="meta num">` + esc(it.Meta) + `</span>`
			}
			fmt.Fprintf(&b, `<article class="product row-toggle">%s<h3>%s</h3>%s`, pic, esc(it.Title), pText(it.Text, "t"))
			if cost != "" {
				fmt.Fprintf(&b, `<div class="cost">%s</div>`, cost)
			}
			add := `data-add`
			if hasAny(words(it.Meta), "sold") {
				add = `disabled`
			}
			fmt.Fprintf(&b, `<footer><button type="button" class="btn ghost" %s>%s</button></footer></article>`, add, label)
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
			price = shopPrice(it, "big")
			continue
		}
		facts = append(facts, it)
	}
	if price == "" {
		for i, it := range facts {
			if p := shopPrice(it, "big"); p != "" {
				price, facts = p, append(facts[:i:i], facts[i+1:]...)
				break
			}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page" data-layout="product"><div class="pdp" data-k="product"><div class="pic">%s</div><div class="info"><header class="head">`, plate(0))
	if s.Eyebrow != "" {
		fmt.Fprintf(&b, `<p class="eyb">%s</p>`, esc(s.Eyebrow))
	}
	fmt.Fprintf(&b, `<h1>%s</h1></header><div class="body">`, esc(s.Headline))
	if price != "" {
		fmt.Fprintf(&b, `<div class="cost">%s</div>`, price)
	}
	b.WriteString(pText(s.Tagline, "lede") + `</div>`)
	fmt.Fprintf(&b, `<div class="buyrow"><div class="qty" role="img" aria-label="Quantity 1"><span aria-hidden="true">&minus;</span><span aria-hidden="true">1</span><span aria-hidden="true">+</span></div><button type="button" class="btn lg" data-add>%s</button></div>`, esc(cmpStr(s.Cta, "Add to cart")))
	if len(facts) > 0 {
		b.WriteString(`<ul class="rows facts">`)
		for _, it := range facts {
			fmt.Fprintf(&b, `<li class="row"><span class="lbl">%s</span><span class="val">%s</span></li>`, esc(it.Title), esc(cmpStr(it.Text, it.Meta)))
		}
		b.WriteString(`</ul>`)
	}
	b.WriteString(`</div></div></div>`)
	return b.String()
}

func (c *mockCtx) cartMain() string {
	s := c.scr
	flavour := shopFlavourOf(c.spec)
	var total float64
	unit, same, cents := "", true, false
	for _, it := range s.Items {
		q, _, ok := priceOf(it)
		if !ok {
			continue
		}
		if unit != "" && q.Unit != unit {
			same = false
		}
		unit, total = q.Unit, total+q.Value
		cents = cents || strings.Contains(priceHead.FindString(it.Meta), ".")
	}
	chip := ""
	if flavour != flavourWarm && len(s.Items) > 0 {
		chip = `<span class="chip" role="img" aria-label="` + strconv.Itoa(len(s.Items)) + ` lines">` + strconv.Itoa(len(s.Items)) + `</span>`
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page" data-layout="cart">%s<div class="cartx" data-k="cart"><ul class="rows lines">`, c.shopHead(chip, false))
	for i, it := range s.Items {
		fmt.Fprintf(&b, `<li class="row row-toggle line">%s<div class="rt"><b>%s</b>%s</div>%s</li>`, plate(i), esc(it.Title), small(it.Text), shopPrice(it, ""))
	}
	b.WriteString(`</ul><aside class="sumpanel" data-k="summary">`)
	label := "Estimated total"
	if flavour == flavourWarm {
		label = "Subtotal:"
	}
	if same && unit != "" {
		fmt.Fprintf(&b, `<div class="sumtot"><span>%s</span><b class="num">%s</b></div>`, label, esc(shopTotal(total, unit, cents)))
	}
	b.WriteString(`<p class="note">Shipping and taxes are calculated at checkout.</p>`)
	fmt.Fprintf(&b, `<button type="button" class="btn lg">%s</button>`, esc(cmpStr(s.Cta, "Check out")))
	if shelf, ok := c.screenOf(layoutList); ok && flavour != flavourClean {
		b.WriteString(c.screenLink("link back", shelf, "Continue shopping"))
	}
	b.WriteString(`</aside></div></div>`)
	return b.String()
}
