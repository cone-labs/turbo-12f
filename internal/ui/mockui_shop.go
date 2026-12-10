package ui

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// The shop draws three real stores, measured in design/mock-references/shop.md:
// Volare Bread (warm: a typewriter page, an ink announcement bar, loaves on the ground, a ruled product box),
// Shopify Horizon (clean: a flush two-up gallery, black pills and buttons, a toolbar over 4/5 pictures) and the
// Shopify Craft and Dawn demos (calm: a centred logo, boxed cards, outlined pills, Add and Buy it now).
// The mood picks one; every flavour is drawn in the project's own colours.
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

const (
	iconSearch = `<svg viewBox="0 0 20 20" aria-hidden="true"><circle cx="9" cy="9" r="5.5" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="M13.5 13.5L17 17" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`
	iconUser   = `<svg viewBox="0 0 20 20" aria-hidden="true"><circle cx="10" cy="7" r="3.2" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="M3.5 17c.6-3.2 3.1-5 6.5-5s5.9 1.8 6.5 5" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`
	iconBag    = `<svg viewBox="0 0 20 20" aria-hidden="true"><path d="M4.5 7h11l-.8 9.5h-9.4z" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"/><path d="M7.5 7V5.5a2.5 2.5 0 0 1 5 0V7" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`
	iconBagAdd = `<svg viewBox="0 0 20 20" aria-hidden="true"><path d="M4.5 7h11l-.8 9.5h-9.4z" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"/><path d="M7.5 7V5.5a2.5 2.5 0 0 1 5 0V7M10 9.8v4M8 11.8h4" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`
	iconBurger = `<svg viewBox="0 0 20 20" aria-hidden="true"><path d="M3 6h14M3 10h14M3 14h14" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`
	iconCaret  = `<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M4 6.5l4 4 4-4" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"/></svg>`
	iconTrash  = `<svg viewBox="0 0 20 20" aria-hidden="true"><path d="M4.5 6h11M8 6V4.5h4V6M6 6l.6 9.5h6.8L14 6" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"/></svg>`
	iconGrid   = `<svg viewBox="0 0 20 20" aria-hidden="true"><path d="M3.5 3.5h5v5h-5zM11.5 3.5h5v5h-5zM3.5 11.5h5v5h-5zM11.5 11.5h5v5h-5z" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round"/></svg>`
	iconArrowR = `<svg viewBox="0 0 24 10" aria-hidden="true"><path d="M1 5h21M18 1l4 4-4 4" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round"/></svg>`
)

// shopGlyphs are the small line icons of a fact row or a strip column, chosen by the word in its title.
var shopGlyphs = []struct {
	words []string
	svg   string
}{
	{[]string{"ship", "deliver", "post"}, `<path d="M2.5 6.5h9v7h-9zM11.5 9h3.2l2.3 2.3v2.2h-5.5zM5.5 15.2a1.3 1.3 0 1 0 0 .01M14 15.2a1.3 1.3 0 1 0 0 .01"/>`},
	{[]string{"collect", "pick", "store", "stock"}, `<path d="M3.5 8l1-4h11l1 4M4 8v8h12V8M8 16v-4h4v4"/>`},
	{[]string{"keep", "life", "fresh", "baked", "time", "hour"}, `<circle cx="10" cy="10" r="7"/><path d="M10 6v4.4l3 1.8"/>`},
	{[]string{"return", "refund", "exchange"}, `<path d="M5 8h8a3.5 3.5 0 0 1 0 7H8M7.5 5.5L5 8l2.5 2.5"/>`},
	{[]string{"warrant", "guarantee", "secure", "safe"}, `<path d="M10 3l6 2.2v4.6c0 3.4-2.4 5.8-6 7.2-3.6-1.400-6-3.800-6-7.200V5.200z"/><path d="M7.200 10l2 2 3.600-3.800"/>`},
	{[]string{"care", "wash", "clean"}, `<path d="M10 3.500s5 5 5 8.500a5 5 0 0 1-10 0c0-3.500 5-8.500 5-8.500z"/>`},
	{[]string{"ingredient", "contain", "material", "made", "origin", "grown", "organic"}, `<path d="M4 16c0-7 4-11 12-12 0 8-4 12-11 12M4 16c2-4 4-6 7-8"/>`},
}

func shopGlyph(title string) string {
	t := strings.ToLower(title)
	body := `<circle cx="10" cy="10" r="7"/><path d="M10 9v5M10 6.300v.1"/>`
	for _, g := range shopGlyphs {
		for _, w := range g.words {
			if strings.Contains(t, w) {
				body = g.svg
				goto done
			}
		}
	}
done:
	return `<svg class="gl" viewBox="0 0 20 20" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`
}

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

// shopHeader is the store's masthead: the warm shop's wordmark, centred links and text cart, Horizon's bar of
// wordmark, links and three icons, or the calm shop's centred wordmark over its link row. Below 40rem the links
// fold into one menu that opens without script.
func (c *mockCtx) shopHeader(fl, layout string) string {
	cart, hasCart := c.screenOf(layoutCart)
	first := c.spec.Screens[0].ID
	var b strings.Builder
	b.WriteString(`<header class="sh" data-k="topbar"><details class="bg"><summary aria-label="Menu">` + iconBurger + `</summary></details>`)
	fmt.Fprintf(&b, `<a class="wm" href="%s" data-screen="%s">%s</a>`, esc(c.screenURL(first)), esc(first), esc(c.spec.Brand))
	var links strings.Builder
	for _, s := range c.spec.Screens {
		if !hasCart || s.ID != cart {
			links.WriteString(c.screenLink("", s.ID, esc(s.Name)))
		}
	}
	if links.Len() > 0 {
		fmt.Fprintf(&b, `<nav aria-label="Screens">%s</nav>`, links.String())
	}
	n := 0
	if layout == layoutCart {
		n = len(c.scr.Items)
	}
	count := fmt.Sprintf(`Cart <b data-cart>%d</b>`, n)
	if fl != flavourWarm {
		count = fmt.Sprintf(`<span class="bag">%s<b data-cart>%d</b></span><span class="sr">Cart</span>`, iconBag, n)
	}
	if fl == flavourCalm {
		b.WriteString(`<span class="ico srch">` + iconSearch + `</span>`)
	}
	b.WriteString(`<div class="tools">`)
	if fl != flavourCalm {
		b.WriteString(`<span class="ico">` + iconSearch + `</span><span class="ico acct">` + iconUser + `</span>`)
	}
	if hasCart {
		b.WriteString(c.screenLink("cartl", cart, count))
	} else {
		fmt.Fprintf(&b, `<span class="cartl">%s</span>`, count)
	}
	b.WriteString(`</div></header>`)
	return b.String()
}

func (c *mockCtx) shopFrame(layout, main string) (css, body string) {
	fl := shopFlavourOf(c.spec)
	th := c.th
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="app shop" data-flavour="%s" style="--rule:%s;--on-a:%s;--fm:%s;--bn:%s">`,
		fl, shopRule(th.Background, th.Text), readableOn(th.Accent), mix(th.Text, th.Background, .72), mix(th.Background, th.Secondary, .13))
	if fl != flavourClean && (layout == layoutList || layout == layoutDetail || layout == layoutCart) {
		// Volare and Craft carry their bar on every page; its words are the shelf's eyebrow, never written by the mock.
		bar := c.scr.Eyebrow
		if shelf, ok := c.shelfScreen(); layout != layoutList && ok {
			bar = shelf.Eyebrow
		} else if layout != layoutList {
			bar = ""
		}
		if bar != "" {
			fmt.Fprintf(&b, `<div class="ann" data-k="announcement"><p>%s</p></div>`, esc(bar))
		}
	}
	b.WriteString(c.shopHeader(fl, layout))
	cls := "mn"
	switch layout {
	case layoutList:
		cls += " pg-shelf"
	case layoutDetail:
		cls += " pg-product"
	case layoutCart:
		cls += " pg-cart"
	}
	fmt.Fprintf(&b, `<main class="%s">%s</main>`, cls, main)
	_, hasShelf := c.shelfScreen()
	if layout == layoutList || layout == layoutDetail || layout == layoutCart && !(fl == flavourWarm && hasShelf) {
		b.WriteString(c.shopFooter(fl))
	}
	b.WriteString(`</div>`)
	return layoutsCSS + plateCSS + shopCSS, b.String()
}

// shopFooter is the foot of every store page: a newsletter field, the screens as links and the small print.
// Its policy words are the standard ones every store carries; the mock never writes an offer or a claim into it.
func (c *mockCtx) shopFooter(fl string) string {
	cart, hasCart := c.screenOf(layoutCart)
	var pages strings.Builder
	for _, s := range c.spec.Screens {
		if !hasCart || s.ID != cart {
			pages.WriteString(c.screenLink("", s.ID, esc(s.Name)))
		}
	}
	policy := `<a>Shipping policy</a><a>Returns policy</a><a>Privacy policy</a><a>Terms of service</a>`
	signup := `<div class="nl"><label class="nlf"><span class="sr">Email address</span><span class="em">Email address</span><span class="go" role="img" aria-label="Sign up">` + iconArrowR + `</span></label></div>`
	year := c.now.Year()
	switch fl {
	case flavourWarm:
		return fmt.Sprintf(`<footer class="sf" data-k="footer"><div class="fg"><p class="fb">%s</p><nav class="fc" aria-label="Pages">%s</nav><nav class="fc" aria-label="Policies">%s</nav><div class="fn"><p class="fh">Sign up for news</p>%s</div></div><p class="fs">&copy; %d %s. All rights reserved.</p></footer>`,
			esc(c.spec.Brand), pages.String(), policy, signup, year, esc(c.spec.Brand))
	case flavourCalm:
		return fmt.Sprintf(`<footer class="sf" data-k="footer"><div class="fg"><div class="fn"><p class="fh">Subscribe to our emails</p>%s</div><nav class="fc" aria-label="Pages"><p class="fh">%s</p>%s</nav><nav class="fc" aria-label="Policies"><p class="fh">Info</p>%s</nav></div><p class="fs">&copy; %d %s</p></footer>`,
			signup, esc(c.spec.Brand), pages.String(), policy, year, esc(c.spec.Brand))
	}
	return fmt.Sprintf(`<footer class="sf" data-k="footer"><div class="fg"><div class="fn"><p class="fh">Join our mailing list</p><p class="fsub">Get news and new arrivals by email.</p></div>%s</div><div class="fs"><p>&copy; %d %s</p><nav aria-label="Pages">%s</nav></div></footer>`,
		signup, year, esc(c.spec.Brand), pages.String())
}

// shopHead is the page head of every shop screen: title and one muted line, the cta as a plain link at the right.
func (c *mockCtx) shopHead(chip string, withCta bool) string {
	s := c.scr
	fl := shopFlavourOf(c.spec)
	var b strings.Builder
	cls := "sp"
	if fl == flavourWarm && layoutOf(s) == layoutList {
		cls = "sp ban"
	}
	fmt.Fprintf(&b, `<header class="%s" data-k="header"><div class="hd">`, cls)
	if s.Eyebrow != "" && !(fl != flavourClean && layoutOf(s) == layoutList) {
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
	if cls == "sp ban" {
		b.WriteString(c.shopBannerArt())
	}
	b.WriteString(`</header>`)
	return b.String()
}

// shopBannerArt is the warm shelf's collection banner: the last two products of the shelf drawn large at either
// edge of the title band, as Volare's collection page puts its loaves around the heading.
func (c *mockCtx) shopBannerArt() string {
	items := c.scr.Items
	n := len(items)
	if n < 4 {
		return ""
	}
	return `<div class="bart l" aria-hidden="true">` + c.productArt(artKindOf(items[n-1].Title, n-1), "bl", n-1) + `</div><div class="bart r" aria-hidden="true">` + c.productArt(artKindOf(items[n-2].Title, n-2), "br", n-2) + `</div>`
}

// shopPrice is priceTag with the spec's own digits: money() trims "$9.50" to "$9.5".
func shopPrice(it rolecontext.MockItem, class string) string {
	tag := priceTag(it, class)
	if q, _, ok := priceOf(it); ok {
		tag = strings.Replace(tag, ">"+esc(money(q.Value, q.Unit))+"<", ">"+esc(strings.TrimSpace(priceHead.FindString(it.Meta)))+"<", 1)
	}
	return tag
}

var wasRe = regexp.MustCompile(`^(.*?)\s+was\s+(\S+)\s*$`)

// splitWas reads "$28 was $34" as the price now and the price before: the shared price reader takes one number.
func splitWas(it rolecontext.MockItem) (now rolecontext.MockItem, was string) {
	if m := wasRe.FindStringSubmatch(it.Meta); m != nil {
		it.Meta = m[1]
		return it, m[2]
	}
	return it, ""
}

// shopCardPrice is a price as a shelf or a list draws it: the digits as written, an old price struck through before it.
func shopCardPrice(it rolecontext.MockItem, class string) string {
	now, was := splitWas(it)
	tag := shopPrice(now, class)
	if was != "" && tag != "" {
		return `<s class="was num">` + esc(was) + `</s>` + tag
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

// plateOf is a product picture: the drawing on the backdrop of its place on the page. The i-th product takes the
// i-th colour of the project, so a shelf of six is not six of one tone.
func (c *mockCtx) plateOf(title, uid string, i int, extra string) string {
	return `<div class="plate pa" style="--bd:` + c.artTints(i) + `">` + c.productArt(artKindOf(title, i), uid, i) + extra + `</div>`
}

func (c *mockCtx) shelfScreen() (rolecontext.MockScreen, bool) {
	for _, s := range c.spec.Screens {
		if layoutOf(s) == layoutList {
			return s, true
		}
	}
	return rolecontext.MockScreen{}, false
}

// shelfToolbar is the row above a shelf: Horizon's filters, count and sort, Craft's filter and sort bar, or the
// warm shop's ruled line. It is the shop's own chrome and says nothing the spec did not.
func (c *mockCtx) shelfToolbar(fl string) string {
	n := len(c.scr.Items)
	chev := `<span class="cv">` + iconCaret + `</span>`
	filters := `<span class="tf">Availability` + chev + `</span>`
	if pricedCount(c.scr.Items) > 0 {
		filters += `<span class="tf">Price` + chev + `</span>`
	}
	count := fmt.Sprintf(`<span class="cnt">%d items</span>`, n)
	switch fl {
	case flavourWarm:
		count = fmt.Sprintf(`<span class="cnt">%d products</span>`, n)
		return `<div class="tbar" data-k="toolbar"><div class="tl"><span class="tf">Filter` + chev + `</span></div><div class="tr">` + count + `<span class="tf">Sort: Featured` + chev + `</span></div></div>`
	case flavourCalm:
		count = fmt.Sprintf(`<span class="cnt">%d products</span>`, n)
		return `<div class="tbar" data-k="toolbar"><div class="tl"><span class="lb">Filter:</span>` + filters + `</div><div class="tr"><span class="lb">Sort by:</span><span class="tf">Featured` + chev + `</span>` + count + `</div></div>`
	}
	return `<div class="tbar" data-k="toolbar"><div class="tl">` + filters + `</div><div class="tr">` + count + `<span class="tf">Sort` + chev + `</span><span class="vw" aria-hidden="true">` + iconGrid + `</span></div></div>`
}

func (c *mockCtx) shelfMain() string {
	s := c.scr
	fl := shopFlavourOf(c.spec)
	label := "Add to cart"
	var b strings.Builder
	head, styled := c.styleHero("shop")
	if !styled {
		head = c.shopHead("", true)
	}
	fmt.Fprintf(&b, `<div class="sx" data-layout="shelf">%s`, head)
	if len(s.Items) > 0 {
		b.WriteString(c.shelfToolbar(fl))
		fmt.Fprintf(&b, `<div class="shelf" data-k="products" style="%s">`, gridStyle(len(s.Items), 2))
		for i, it := range s.Items {
			badge := shopBadge(it)
			extra := ""
			if badge != "" {
				extra = `<span class="badge">` + esc(badge) + `</span>`
			}
			sold := hasAny(words(it.Meta), "sold")
			add := `data-add`
			if sold {
				add = `disabled`
			}
			if fl == flavourClean {
				extra += fmt.Sprintf(`<button type="button" class="qa" %s data-keep aria-label="Add %s to cart">%s</button>`, add, esc(it.Title), iconBagAdd)
			}
			cost := shopCardPrice(it, "")
			if cost == "" && badge == "" && it.Meta != "" {
				cost = `<span class="meta num">` + esc(it.Meta) + `</span>`
			}
			fmt.Fprintf(&b, `<article class="product row-toggle">%s<h3>%s</h3>%s`, c.plateOf(it.Title, "s"+strconv.Itoa(i), i, extra), esc(it.Title), pText(it.Text, "t"))
			if cost != "" {
				fmt.Fprintf(&b, `<div class="cost">%s</div>`, cost)
			}
			if fl != flavourClean {
				fmt.Fprintf(&b, `<footer><button type="button" class="btn ghost" %s>%s</button></footer>`, add, label)
			}
			b.WriteString(`</article>`)
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

// shopOpt is one row of pills on a product page, derived from a fact whose value is short enough to be a choice.
type shopOpt struct {
	Label  string
	Values []string
}

// notOptions are the facts that are information about the product, never a choice between versions of it.
var notOptions = []string{"ingredient", "contain", "care", "material", "ship", "deliver", "collect", "pick", "return", "warrant", "origin", "keeps", "storage", "allerg", "note", "descri", "made", "country", "dimension"}

// optionValues reads a fact as pills: its text split at commas, slashes and "or", each part one or two short words.
// A fact about delivery, care or ingredients is not a choice and yields none.
func optionValues(it rolecontext.MockItem) []string {
	t := strings.ToLower(it.Title)
	for _, w := range notOptions {
		if strings.Contains(t, w) {
			return nil
		}
	}
	val := strings.TrimSpace(cmpStr(it.Text, it.Meta))
	if val == "" || strings.ContainsAny(val, ".;:") {
		return nil
	}
	parts := strings.FieldsFunc(strings.ReplaceAll(val, " or ", ","), func(r rune) bool { return r == ',' || r == '/' || r == '|' })
	if len(parts) == 0 || len(parts) > 6 {
		return nil
	}
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" || len([]rune(p)) > 14 || len(strings.Fields(p)) > 2 {
			return nil
		}
		parts[i] = p
	}
	return parts
}

// shopProduct is a product page as the stores draw it: the price, the choices as pills and the rest of the facts as rows.
type shopProduct struct {
	Price, Was string
	Sale       bool
	Options    []shopOpt
	Details    []rolecontext.MockItem
}

func (c *mockCtx) productModel() shopProduct {
	var m shopProduct
	var facts []rolecontext.MockItem
	take := func(it rolecontext.MockItem) {
		now, was := splitWas(it)
		m.Price = shopPrice(now, "big")
		if was != "" {
			m.Was, m.Sale = was, true
			m.Price = `<s class="was num">` + esc(was) + `</s>` + m.Price
		}
	}
	for _, it := range c.scr.Items {
		if now, _ := splitWas(it); m.Price == "" && hasAny(words(it.Title), "price", "cost") && priceTagOK(now) {
			take(it)
			continue
		}
		facts = append(facts, it)
	}
	if m.Price == "" {
		for i, it := range facts {
			if now, _ := splitWas(it); priceTagOK(now) {
				take(it)
				facts = append(facts[:i:i], facts[i+1:]...)
				break
			}
		}
	}
	for _, it := range facts {
		if vals := optionValues(it); vals != nil && len(m.Options) < 2 {
			m.Options = append(m.Options, shopOpt{Label: it.Title, Values: vals})
		} else {
			m.Details = append(m.Details, it)
		}
	}
	return m
}

func priceTagOK(it rolecontext.MockItem) bool {
	_, _, ok := priceOf(it)
	return ok
}

func (m shopProduct) optionRows(group string) string {
	var b strings.Builder
	for gi, o := range m.Options {
		fmt.Fprintf(&b, `<fieldset class="opt"><legend class="lbl">%s</legend><div class="pills">`, esc(o.Label))
		for vi, v := range o.Values {
			checked := ""
			if vi == 0 {
				checked = " checked"
			}
			fmt.Fprintf(&b, `<label class="pill"><input type="radio" name="%s%d"%s><span>%s</span></label>`, group, gi, checked, esc(v))
		}
		b.WriteString(`</div></fieldset>`)
	}
	return b.String()
}

func (m shopProduct) accordion(open bool) string {
	var b strings.Builder
	for i, it := range m.Details {
		o := ""
		if open && i == 0 {
			o = " open"
		}
		fmt.Fprintf(&b, `<details class="acc"%s><summary>%s<span>%s</span><span class="cv">%s</span></summary><p>%s</p></details>`, o, shopGlyph(it.Title), esc(it.Title), iconCaret, esc(cmpStr(it.Text, it.Meta)))
	}
	return `<div class="accs">` + b.String() + `</div>`
}

const qtyBox = `<div class="qty" role="img" aria-label="Quantity 1"><span aria-hidden="true">&minus;</span><span aria-hidden="true">1</span><span aria-hidden="true">+</span></div>`

// gallery is the picture column: Horizon's six-up mosaic, the calm shop's large picture over four thumbnails, or the
// warm shop's one picture with its dots. The views are the one drawing seen whole, in another colour, close up and as a swatch.
func (c *mockCtx) gallery(fl string) string {
	kind := artKindOf(c.scr.Headline, 0)
	n := map[string]int{flavourWarm: 1, flavourCalm: 5, flavourClean: 6}[fl]
	var b strings.Builder
	for i := range n {
		uid := "g" + strconv.Itoa(i)
		var art string
		switch i % 6 {
		case 0:
			art = c.productArt(kind, uid, 0)
		case 1:
			art = c.productArt(kind, uid, 1)
		case 2:
			art = strings.Replace(c.productArt(kind, uid, 0), `viewBox="0 0 100 100"`, `viewBox="18 14 64 64"`, 1)
		case 3:
			art = c.productArt(kind, uid, 2)
		case 4:
			art = strings.Replace(c.productArt(kind, uid, 1), `viewBox="0 0 100 100"`, `viewBox="36 30 56 56"`, 1)
		default:
			art = `<div class="swatch"></div>`
		}
		cls := "plate pa gt"
		if i == 0 {
			cls += " main"
		}
		fmt.Fprintf(&b, `<div class="%s" style="--bd:%s">%s</div>`, cls, c.artTints(i), art)
	}
	if fl == flavourWarm {
		b.WriteString(`<span class="dots" aria-hidden="true"><i class="on"></i><i></i></span>`)
	}
	// Horizon's mosaic is a swipeable strip on a phone: a scroller a keyboard can reach.
	attrs := ""
	if fl == flavourClean {
		attrs = ` role="group" aria-label="Product pictures" tabindex="0"`
	}
	return `<div class="gal" data-k="gallery"` + attrs + `>` + b.String() + `</div>`
}

// related is the row of other products a store puts under a page: the shelf's items, minus the ones already here.
func (c *mockCtx) related(heading string, n int, skip ...string) string {
	shelf, ok := c.shelfScreen()
	if !ok {
		return ""
	}
	pdp, hasPdp := c.screenOf(layoutDetail)
	var b strings.Builder
	k := 0
	for i, it := range shelf.Items {
		if k >= n {
			break
		}
		dup := false
		for _, s := range skip {
			dup = dup || strings.EqualFold(strings.TrimSpace(s), strings.TrimSpace(it.Title))
		}
		if dup {
			continue
		}
		cost := shopCardPrice(it, "")
		if cost == "" && it.Meta != "" {
			cost = `<span class="meta num">` + esc(it.Meta) + `</span>`
		}
		title := esc(it.Title)
		if hasPdp {
			title = c.screenLink("", pdp, esc(it.Title))
			title = strings.Replace(title, ` aria-current="page"`, "", 1)
		}
		fmt.Fprintf(&b, `<li class="rc">%s<h3>%s</h3><div class="cost">%s</div>`, c.plateOf(it.Title, "r"+strconv.Itoa(i), i, ""), title, cost)
		if shopFlavourOf(c.spec) == flavourWarm {
			add := "data-add"
			if hasAny(words(it.Meta), "sold") {
				add = "disabled"
			}
			fmt.Fprintf(&b, `<button type="button" class="btn ghost" %s>Add to cart</button>`, add)
		}
		b.WriteString(`</li>`)
		k++
	}
	if k == 0 {
		return ""
	}
	return fmt.Sprintf(`<section class="rel" data-k="related"><h2>%s</h2><ul class="rcs" style="--c:%d">%s</ul></section>`, esc(heading), k, b.String())
}

func (c *mockCtx) productMain() string {
	s := c.scr
	fl := shopFlavourOf(c.spec)
	m := c.productModel()
	cta := esc(cmpStr(s.Cta, "Add to cart"))
	var b strings.Builder
	b.WriteString(`<div class="sx" data-layout="product"><div class="pdx" data-k="product">`)
	b.WriteString(c.gallery(fl))
	b.WriteString(`<div class="info">`)
	head := ""
	if s.Eyebrow != "" {
		head += fmt.Sprintf(`<p class="eyb">%s</p>`, esc(s.Eyebrow))
	}
	head += fmt.Sprintf(`<h1>%s</h1>`, esc(s.Headline))
	cost := ""
	if m.Price != "" {
		sale := ""
		if m.Sale {
			sale = `<span class="badge on">Sale</span>`
		}
		cost = `<div class="cost">` + m.Price + sale + `</div>`
	}
	switch fl {
	case flavourWarm:
		fmt.Fprintf(&b, `<header class="head">%s</header><div class="body">%s%s%s</div>`, head, cost, m.optionRows("o"), pText(s.Tagline, "lede"))
		b.WriteString(`<div class="buyrow">` + qtyBox)
		if m.Price != "" {
			priceOnly := m.Price
			if m.Was != "" {
				priceOnly = shopPriceOnly(m.Price)
			}
			fmt.Fprintf(&b, `<p class="tot">Price: %s</p>`, priceOnly)
		}
		fmt.Fprintf(&b, `<button type="button" class="btn lg" data-add>%s</button></div>`, cta)
	case flavourCalm:
		fmt.Fprintf(&b, `%s%s%s<p class="ql lbl">Quantity</p><div class="buyrow">%s<button type="button" class="btn lg ghost" data-add>%s</button><button type="button" class="btn lg now">Buy it now</button></div>%s%s`,
			head, cost, m.optionRows("o"), qtyBox, cta, pText(s.Tagline, "lede"), m.accordion(true))
	default:
		fmt.Fprintf(&b, `%s%s<hr class="dv">%s<div class="buyrow">%s<button type="button" class="btn lg" data-add>%s%s</button></div><button type="button" class="btn lg ghost now">Buy it now</button>%s%s`,
			head, cost, m.optionRows("o"), qtyBox, iconBagAdd, cta, pText(s.Tagline, "lede"), m.accordion(true))
	}
	b.WriteString(`</div></div>`)
	if fl == flavourWarm {
		b.WriteString(m.strip())
	}
	b.WriteString(`</div>`)
	heading := "You may also like"
	n := 4
	if fl == flavourWarm {
		heading, n = "Might we suggest", 3
	}
	b.WriteString(c.related(heading, n, s.Headline, s.Name))
	return b.String()
}

// shopPriceOnly is a price tag without its struck-through old price.
func shopPriceOnly(tag string) string {
	if i := strings.Index(tag, `</s>`); i >= 0 {
		return tag[i+len(`</s>`):]
	}
	return tag
}

// strip is the warm product page's row of three: icon, small-caps title and its words, one per remaining fact.
func (m shopProduct) strip() string {
	if len(m.Details) == 0 {
		return ""
	}
	var b strings.Builder
	for i, it := range m.Details {
		if i == 3 {
			break
		}
		fmt.Fprintf(&b, `<li>%s<h3>%s</h3><p>%s</p></li>`, shopGlyph(it.Title), esc(it.Title), esc(cmpStr(it.Text, it.Meta)))
	}
	return fmt.Sprintf(`<ul class="strip" data-k="facts" style="--c:%d">%s</ul>`, min(len(m.Details), 3), b.String())
}

func (c *mockCtx) cartMain() string {
	s := c.scr
	fl := shopFlavourOf(c.spec)
	var unit string
	var total float64
	same, cents := true, false
	for _, it := range s.Items {
		q, _, ok := priceOf(it)
		if !ok || (unit != "" && q.Unit != unit) {
			same = false
		}
		unit, total = q.Unit, total+q.Value
		cents = cents || strings.Contains(priceHead.FindString(it.Meta), ".")
	}
	chip := ""
	if fl == flavourClean && len(s.Items) > 0 {
		chip = `<span class="chip" role="img" aria-label="` + strconv.Itoa(len(s.Items)) + ` lines">` + strconv.Itoa(len(s.Items)) + `</span>`
	}
	var b strings.Builder
	shelf, hasShelf := c.screenOf(layoutList)
	if fl == flavourWarm {
		close := `<span class="cl">Close</span>`
		wrap := `<aside class="dw solo" data-layout="cart" aria-label="Cart">`
		if hasShelf {
			close = c.screenLink("cl", shelf, "Close")
			b.WriteString(c.cartBackdrop())
			wrap = `<aside class="dw" data-layout="cart" aria-label="Cart">`
		}
		fmt.Fprintf(&b, `%s<header class="dh" data-k="header"><h1>%s</h1>%s</header>`, wrap, esc(s.Headline), close)
		if s.Tagline != "" {
			fmt.Fprintf(&b, `<p class="dnote">%s</p>`, esc(s.Tagline))
		}
		b.WriteString(`<div class="cartx" data-k="cart">`)
	} else if fl == flavourCalm {
		head := fmt.Sprintf(`<header class="sp" data-k="header"><div class="hd"><div class="ttl"><h1>%s</h1></div></div>`, esc(s.Headline))
		if hasShelf {
			head += c.screenLink("link", shelf, "Continue shopping")
		}
		fmt.Fprintf(&b, `<div class="sx cartpg" data-layout="cart">%s</header><div class="cartx" data-k="cart"><div class="th" aria-hidden="true"><span>Product</span><span>Quantity</span><span>Total</span></div>`, head)
	} else {
		fmt.Fprintf(&b, `<div class="sx cartpg" data-layout="cart">%s<div class="cartx" data-k="cart">`, c.shopHead(chip, false))
	}
	b.WriteString(`<ul class="rows lines">`)
	for i, it := range s.Items {
		rm := `<span class="rm">Remove</span>`
		if fl != flavourWarm {
			rm = `<span class="rm" role="img" aria-label="Remove">` + iconTrash + `</span>`
		}
		unitPrice := ""
		if fl != flavourWarm {
			unitPrice = shopPrice(it, "unit")
		}
		fmt.Fprintf(&b, `<li class="row row-toggle line">%s<div class="rt"><b>%s</b>%s<div class="lu">%s</div></div><div class="lq" role="img" aria-label="Quantity 1"><span aria-hidden="true">&minus;</span><span aria-hidden="true">1</span><span aria-hidden="true">+</span></div>%s<div class="lp">%s</div></li>`,
			c.plateOf(it.Title, "c"+strconv.Itoa(i), i, ""), esc(it.Title), small(it.Text), unitPrice, rm, shopPrice(it, ""))
	}
	b.WriteString(`</ul>`)
	if fl == flavourWarm {
		b.WriteString(c.related("You may also like", 2, c.cartTitles()...))
	}
	b.WriteString(`<aside class="sumpanel" data-k="summary">`)
	label := "Estimated total"
	switch fl {
	case flavourWarm:
		label = "Subtotal:"
	case flavourCalm:
		label = "Subtotal"
	}
	if fl == flavourClean {
		b.WriteString(`<div class="disc"><span>Discount</span><span aria-hidden="true">+</span></div>`)
	}
	if same && unit != "" {
		fmt.Fprintf(&b, `<div class="sumtot"><span>%s</span><b class="num">%s</b></div>`, label, esc(shopTotal(total, unit, cents)))
	}
	b.WriteString(`<p class="note">Shipping and taxes are calculated at checkout.</p>`)
	fmt.Fprintf(&b, `<button type="button" class="btn lg">%s</button>`, esc(cmpStr(s.Cta, "Check out")))
	if hasShelf && fl == flavourWarm {
		b.WriteString(c.screenLink("link back", shelf, "Continue shopping"))
	}
	b.WriteString(`</aside></div>`)
	if fl != flavourWarm {
		if fl == flavourClean {
			b.WriteString(c.related("You may also like", 4, c.cartTitles()...))
		}
		b.WriteString(`</div>`)
	} else {
		b.WriteString(`</aside>`)
	}
	return b.String()
}

func (c *mockCtx) cartTitles() []string {
	var t []string
	for _, it := range c.scr.Items {
		t = append(t, it.Title)
	}
	return t
}

// cartBackdrop is what Volare's cart drawer slides over: its shelf, dimmed. It is the shelf screen again, inert,
// without the markers a comment pin would attach to, so the drawer is the only live thing on the page.
func (c *mockCtx) cartBackdrop() string {
	shelf, ok := c.shelfScreen()
	if !ok {
		return ""
	}
	cc := *c
	cc.scr = shelf
	page := cc.shelfMain() + cc.shopFooter(flavourWarm)
	page = dataK.ReplaceAllString(page, "")
	return `<div class="bd" aria-hidden="true" inert>` + page + `</div><div class="scrim" aria-hidden="true"></div>`
}

var dataK = regexp.MustCompile(` data-k="[^"]*"`)
