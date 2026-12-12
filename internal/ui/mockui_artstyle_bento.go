package ui

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Bento (bentogrids.com, Apple's feature pages, Linear's changelog): the page is a grid of rounded tiles of unequal size, each tile
// one fact (a number, a sparkline, a ring, a line of words), the headline in the biggest tile, one tile filled with the action colour.
// 14px gaps, 24px radius, a hairline edge, no shadow. It draws on a light or a dark ground; the tile is the ground moved one step toward
// the ink. Recipe: design/mock-references/art-styles.md section 5, "Dimensional".

func init() {
	registerStyle(artStyle{
		ID:     "bento",
		Tokens: bentoTokens,
		CSS:    bentoCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   bentoLandingHero,
			"shop":      bentoShopHero,
			"countdown": bentoCountdownHero,
			"blog":      bentoBlogHero,
			"portfolio": bentoPortfolioHero,
		},
		Allow: map[slopRule]string{
			slopCards:  "bento is tiles: every plan, point, product, post, project and row is one rounded tile with a hairline edge, by definition of the style (the recipe's 'one fact per tile'); the rule against everything-in-a-card is the opposite of this look",
			slopTilt:   "not the style's: the shop's product drawings and the blog's and portfolio's plate art carry rotated shapes in the template's own inline SVG; the style's CSS rotates nothing and its own markup draws no rotated element",
			slopArrows: "not the style's: the plain flavours the page is forced into draw their own chevrons (accordion carets, pager, filter menu, nav glyphs); no hero, button or link of this style adds an arrow",
		},
	})
}

// ---------- tokens ----------

// bentoTokens: a ground, a tile one step lighter (light page) or one step toward the ink (dark page), two tinted tiles made of the tile
// and the project's secondary and accent, and the project's primary as the one filled tile. Ink and Muted hold on the ground, the tile and
// both tints; the chart strokes hold 3:1 on the tile.
func bentoTokens(th rolecontext.MockTheme) styleTokens {
	dark := readableOn(th.Background) == "#ffffff"
	var t styleTokens
	if dark {
		t.Bg = th.Background
		t.Surface = mix(t.Bg, "#ffffff", .07)
	} else {
		t.Bg = mix(th.Background, th.Text, .05)
		t.Surface = mix(th.Background, "#ffffff", .75)
	}
	// an accent that has to show against the tile as a shape: pulled apart from it until it holds 3:1
	shape := func(hex string) string {
		if rolecontext.Contrast(hex, t.Surface) >= 3 {
			return hex
		}
		h, s, l := hslOf(hex)
		for range 40 {
			if dark {
				l = min(l+.02, .92)
			} else {
				l = max(l-.02, .08)
			}
			if c := hexOfHSL(h, s, l); rolecontext.Contrast(c, t.Surface) >= 3 {
				return c
			}
		}
		return hexOfHSL(h, s, l)
	}
	action, a2, a3 := shape(th.Primary), shape(th.Secondary), shape(th.Accent)
	tintA, tintB := mix(t.Surface, a2, .16), mix(t.Surface, a3, .16)
	if dark {
		tintA, tintB = mix(t.Surface, a2, .2), mix(t.Surface, a3, .2)
	}
	grounds := []string{t.Bg, t.Surface, tintA, tintB}
	t.Ink = holdOn(th.Text, 7, grounds...)
	t.Muted = holdOn(th.Muted, styleTextRatio, grounds...)
	t.Line = mix(t.Surface, t.Ink, .13)
	t.Action, t.A1, t.A2, t.A3 = action, action, a2, a3
	t.Link = holdOn(action, styleTextRatio, grounds...)
	t = t.finish()
	soft := mix(t.OnAction, t.Action, .2)
	if rolecontext.Contrast(soft, t.Action) < styleTextRatio {
		soft = t.OnAction
	}
	t.Extra = map[string]string{"tint-a": tintA, "tint-b": tintB, "on-action-soft": soft, "hover": mix(t.Surface, t.Ink, .06)}
	return t
}

// ---------- the project's own facts ----------

var bentoNumberRe = regexp.MustCompile(`[$€£]?\d[\d:.,]*%?`)

type bentoFacts struct {
	Big, Unit, Cap string // the number, the word after it, the tile's caption
	Cap2, Cap3     string // the captions of the two small tiles
}

// bentoFactsOf is what the hero's tiles say, all taken from the screen: the first short number in the items (a price, a time, a count)
// with the word that follows it, captioned by the screen's eyebrow or the item it came from; the next two item titles caption the small
// tiles. With no number the big tile says the brand. Nothing is invented.
func bentoFactsOf(c *mockCtx) bentoFacts {
	s := c.scr
	f := bentoFacts{Big: c.spec.Brand, Cap: s.Eyebrow, Cap2: s.Tagline, Cap3: s.Cta}
	from := ""
	for _, it := range s.Items {
		for _, src := range []string{it.Meta, it.Text, it.Title} {
			m := bentoNumberRe.FindStringIndex(src)
			if m == nil {
				continue
			}
			f.Big = src[m[0]:m[1]]
			if rest := strings.Fields(src[m[1]:]); len(rest) > 0 {
				if u := strings.TrimRight(rest[0], ",.;:"); utf8.RuneCountInString(u) <= 8 && !strings.ContainsAny(u, "0123456789$€£") && u != "per" {
					f.Unit = u
				}
			}
			from = it.Title
			break
		}
		if from != "" {
			break
		}
	}
	if f.Big == c.spec.Brand {
		f.Cap = s.Eyebrow
	} else if f.Cap == "" {
		f.Cap = from
	}
	// the small tiles are captioned by the last item and the brand: the first items are the tiles right below the hero
	if n := len(s.Items); n > 1 {
		if t := strings.TrimSpace(s.Items[n-1].Title); t != "" {
			f.Cap2 = t
		}
	}
	f.Cap3 = c.spec.Brand
	return f
}

// bentoSpark is a rising line with a soft area under it; the wobble comes from the brand's seed, so two projects draw two lines.
func bentoSpark(seed uint32) string {
	var pts, area strings.Builder
	for i := range 8 {
		y := 52 - 34*float64(i)/7 + seedFloat(seed, fmt.Sprint("spark", i), -9, 9)
		y = min(max(y, 8), 58)
		fmt.Fprintf(&pts, "%d,%.0f ", 8+i*20, y)
	}
	fmt.Fprintf(&area, "8,64 %s148,64", pts.String())
	return `<svg viewBox="0 0 156 64" preserveAspectRatio="none" aria-hidden="true"><polygon class="a" points="` + area.String() + `"/><polyline class="l" points="` + strings.TrimSpace(pts.String()) + `"/></svg>`
}

// bentoRing is three open rings, the way an activity gauge is drawn: lengths from the seed, each ring starting at twelve o'clock.
func bentoRing(seed uint32) string {
	var b strings.Builder
	b.WriteString(`<svg viewBox="0 0 100 100" aria-hidden="true">`)
	for i, r := range []int{40, 29, 18} {
		fmt.Fprintf(&b, `<circle class="t" cx="50" cy="50" r="%d" pathLength="100"/><circle class="v v%d" cx="50" cy="50" r="%d" pathLength="100" stroke-dasharray="%d 100" transform="matrix(0 -1 1 0 0 100)"/>`, r, i, r, 58+seedPick(seed, fmt.Sprint("ring", i), 36))
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// bentoBars is a short column chart in the hot tile, drawn in the label colour at low alpha.
func bentoBars(seed uint32) string {
	var b strings.Builder
	b.WriteString(`<svg viewBox="0 0 120 56" preserveAspectRatio="xMaxYMax meet" aria-hidden="true">`)
	for i := range 7 {
		h := 12 + seedPick(seed, fmt.Sprint("bar", i), 34) + i*2
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="11" height="%d" rx="4"/>`, 2+i*17, 56-h, h)
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// ---------- heroes ----------

func bentoLandingHero(c *mockCtx) string {
	s := c.scr
	f := bentoFactsOf(c)
	seed := brandSeed(c.spec.Brand)
	var b strings.Builder
	b.WriteString(`<header class="lp-hero bt-hero" data-k="hero"><div class="bt-main"><h1 class="display">` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "lede") + c.ctaButton("lg") + `</div>`)
	b.WriteString(`<div class="bt-hot" aria-hidden="true">` + bentoBars(seed) + `<p class="bt-big">` + esc(f.Big))
	if f.Unit != "" {
		b.WriteString(`<small>` + esc(f.Unit) + `</small>`)
	}
	b.WriteString(`</p>` + bentoCap(f.Cap) + `</div>`)
	b.WriteString(`<div class="bt-spark" aria-hidden="true">` + bentoSpark(seed) + bentoCap(f.Cap2) + `</div>`)
	b.WriteString(`<div class="bt-ring" aria-hidden="true">` + bentoRing(seed) + bentoCap(f.Cap3) + `</div></header>`)
	return b.String()
}

func bentoCap(t string) string {
	if strings.TrimSpace(t) == "" {
		return ""
	}
	return `<p class="bt-cap">` + esc(t) + `</p>`
}

// bentoShopHero: a headline tile, a tile that counts the shelf (the one number the page really has) and the cart as the filled tile.
func bentoShopHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="sp bt-sp" data-k="header"><div class="bt-main"><h1>` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "sub") + `</div>`)
	if n := len(s.Items); n > 0 {
		fmt.Fprintf(&b, `<div class="bt-hot bt-count" aria-hidden="true"><p class="bt-big">%d</p><p class="bt-cap">products</p></div>`, n)
	}
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(c.screenLink("bt-go", cart, `<span>`+esc(s.Cta)+`</span>`+iconBagAdd))
		} else {
			b.WriteString(`<span class="bt-go"><span>` + esc(s.Cta) + `</span>` + iconBagAdd + `</span>`)
		}
	}
	b.WriteString(`</header>`)
	return b.String()
}

// bentoCountdownHero: the headline tile, the four units as four tiles in a two by two block, and the date in the filled tile.
func bentoCountdownHero(c *mockCtx) string {
	s := c.scr
	l, t := c.cdLook(), c.countdownTarget()
	h1, ledes := c.cdNames()
	date := t.Format("2 January 2006")
	var b strings.Builder
	b.WriteString(`<header class="cd-mast bt-cd" data-k="hero"><div class="bt-main">`)
	if s.Eyebrow != "" {
		b.WriteString(`<p class="bt-kick">` + esc(s.Eyebrow) + `</p>`)
	}
	b.WriteString(h1)
	for _, lede := range ledes {
		b.WriteString(pText(lede, "lede"))
	}
	b.WriteString(`</div>` + c.cdClock(l, t) + `<div class="bt-hot bt-date"><p class="bt-big">` + esc(date) + `</p>`)
	if place(s.Tagline) {
		b.WriteString(`<p class="bt-cap">` + esc(s.Tagline) + `</p>`)
	}
	if len(s.Items) > 0 {
		b.WriteString(`<a class="cd-begin bt-go" href="#schedule">Begin</a>`)
	}
	b.WriteString(`</div></header>`)
	return b.String()
}

// bentoKick is the eyebrow as a small pill of the project's own words, set in the page's own type, not a tracked-capital label.
func bentoKick(t string) string {
	if strings.TrimSpace(t) == "" {
		return ""
	}
	return `<p class="bt-kick">` + esc(t) + `</p>`
}

// bentoBlogHero is the index opening: the headline tile (the eyebrow as a pill, the headline, the line) beside a filled tile that counts
// the posts, the one number the page has. The house look's one ghost action stays when no featured post carries it.
func bentoBlogHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="bh bt-bh" data-k="header"><div class="bt-main">` + bentoKick(s.Eyebrow) + `<h1>` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "lede"))
	if featured := blogFlavour(c.spec.Mood) == flPaper && len(s.Items) >= 3; !featured && s.Cta != "" {
		b.WriteString(`<div class="acts-row"><button type="button" class="btn ghost chip">` + esc(s.Cta) + `</button></div>`)
	}
	b.WriteString(`</div>`)
	if n := len(s.Items); n > 0 {
		fmt.Fprintf(&b, `<div class="bt-hot" aria-hidden="true">%s<p class="bt-big">%d</p><p class="bt-cap">articles</p></div>`, bentoBars(brandSeed(c.spec.Brand)), n)
	}
	b.WriteString(`</header>`)
	return b.String()
}

// bentoPortfolioHero is the studio opening: the headline tile with the line and the one ghost action, beside the filled tile that counts
// the projects.
func bentoPortfolioHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="pfh bt-pfh" data-k="header"><div class="bt-main">` + bentoKick(s.Eyebrow) + `<h1 class="display">` + esc(s.Headline) + `</h1><div class="pfd">`)
	b.WriteString(pText(s.Tagline, "cnt") + ghostIf(s.Cta) + `</div></div>`)
	if n := len(s.Items); n > 0 {
		fmt.Fprintf(&b, `<div class="bt-hot" aria-hidden="true">%s<p class="bt-big">%d</p><p class="bt-cap">projects</p></div>`, bentoBars(brandSeed(c.spec.Brand)), n)
	}
	b.WriteString(`</header>`)
	return b.String()
}

// ---------- the stylesheet ----------

func bentoCSS(c *mockCtx) string {
	scheme := "light"
	if readableOn(c.tok.Bg) == "#ffffff" {
		scheme = "dark"
	}
	css := bentoBaseCSS + bentoLandingCSS + bentoShopCSS + bentoCountdownCSS + bentoContentCSS + bentoToolsCSS
	return strings.NewReplacer(
		"@SCHEME", scheme, "@SANS", fontStacks["sans"],
		"@L", "@st .app[data-fl]", "@S", "@st .app.shop[data-flavour]", "@C", "@st .app.cd[data-look]",
		"@B", "@st .app .bp", "@P", "@st .app .ps", "@D", "@st .app[data-shell]", "@X", "@st .app.px", "@A", "@st .app",
	).Replace(css)
}

const bentoBaseCSS = `
@st{--font:@SANS;--ui:@SANS;--r:1.25rem;--r-sm:.75rem;--wide:72rem;--bt-gap:14px;--bt-r:24px;--bt-pad:1.375rem;--field:var(--st-tint-a);--glass:transparent;--on-p:var(--st-on-action);color-scheme:@SCHEME}
@A,@A[data-fl],@A.shop[data-flavour],@A.cd[data-look]{background:transparent}
@st ::selection{background:var(--st-action);color:var(--st-on-action)}
@A a:focus-visible,@A button:focus-visible,@A summary:focus-visible{outline:2px solid var(--st-link);outline-offset:3px;border-radius:12px}
@A h1,@A h2,@A h3{font-family:var(--font);font-weight:700;letter-spacing:-.035em;color:var(--st-ink)}
@A .btn,@A .lpb{min-height:2.75rem;height:auto;padding:0 1.375rem;border-radius:999px;background:var(--st-action);color:var(--st-on-action);box-shadow:none;font:600 1rem/1 var(--font);letter-spacing:-.01em;filter:none}
@A .btn:hover{background:var(--st-link);color:var(--st-bg);filter:none}
@A .btn.lg{min-height:3.25rem;padding:0 1.75rem}
@A .btn.ghost{background:var(--st-surface);color:var(--st-ink);box-shadow:inset 0 0 0 1px var(--st-line)}
@A .btn.ghost:hover{background:var(--st-hover);color:var(--st-ink)}
@A .link{color:var(--st-link);font-weight:600}
@A .lede,@A .sub{color:var(--st-muted)}
@A .eyb,@A .lbl{color:var(--st-muted);font-weight:500;letter-spacing:0;text-transform:none}
@A .tb{position:static;z-index:5;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 1rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);height:auto;min-height:0;margin:var(--gutter) auto 0;padding:.5rem .5rem .5rem 1rem;overflow:visible;mask:none;animation:none;border:1px solid var(--st-line);border-radius:999px;background:var(--st-surface)}
@A .tb .brand i{border-radius:10px;background:var(--st-action);color:var(--st-on-action)}
@A .tb .brand span{white-space:normal;color:var(--st-ink)}
@A .tb nav{margin-left:auto;flex:0 1 auto;min-width:0;max-width:100%;flex-wrap:wrap;gap:.25rem}
@A .tb nav a{padding:.5rem .875rem;border-radius:999px;color:var(--st-muted);font-size:.9375rem;font-weight:500}
@A .tb nav a:hover{background:var(--st-hover);color:var(--st-ink)}
@A .tb nav a.on{background:var(--st-tint-a);color:var(--st-ink)}
@A .tb nav a.on::after{display:none}
@A .tbr{margin-left:0}
@A .mn{padding:var(--bt-gap) var(--gutter) 4rem}
@A .page{max-width:var(--wide);gap:var(--bt-gap)}
@A .bt-main,@A .bt-hot,@A .bt-spark,@A .bt-ring{position:relative;display:flex;flex-direction:column;min-width:0;padding:var(--bt-pad);overflow:hidden;border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface)}
@A .bt-main h1{max-width:14ch;font-size:clamp(2.25rem,1rem + 3.9vw,3.875rem);line-height:1.02;letter-spacing:-.045em;text-wrap:balance;overflow-wrap:anywhere}
@A .bt-main .lede{max-width:28rem;margin-top:1rem;font-size:1.125rem;line-height:1.5}
@A .bt-main .btn{align-self:flex-start;margin-top:1.5rem}
@A .bt-hot{justify-content:flex-end;gap:.25rem;background:var(--st-action);border-color:transparent;color:var(--st-on-action)}
@A .bt-hot svg{position:absolute;right:1.5rem;top:1.5rem;width:44%;height:46%;fill:var(--st-on-action);opacity:.3}
@A .bt-big{position:relative;display:flex;align-items:baseline;flex-wrap:wrap;gap:.375rem;font:700 clamp(3rem,1rem + 5.4vw,6rem)/.9 var(--font);letter-spacing:-.05em;font-variant-numeric:tabular-nums;color:var(--st-on-action);overflow-wrap:anywhere}
@A .bt-big small{font:600 1.125rem/1 var(--font);letter-spacing:-.01em;color:var(--st-on-action-soft)}
@A .bt-cap{position:relative;color:var(--st-on-action-soft);font-size:1rem;font-weight:500;line-height:1.3}
@A .bt-spark{justify-content:space-between;background:var(--st-tint-a)}
@A .bt-ring{justify-content:space-between;background:var(--st-tint-b)}
@A .bt-spark .bt-cap,@A .bt-ring .bt-cap{color:var(--st-ink)}
@A .bt-spark svg{width:100%;height:4.5rem;overflow:visible}
@A .bt-spark .l{fill:none;stroke:var(--st-a1);stroke-width:3;stroke-linejoin:round;stroke-linecap:round;vector-effect:non-scaling-stroke}
@A .bt-spark .a{fill:var(--st-a1);opacity:.14}
@A .bt-ring svg{width:5.5rem;height:5.5rem;align-self:flex-start}
@A .bt-ring circle{fill:none;stroke-width:8;stroke-linecap:round}
@A .bt-ring .t{stroke:var(--st-line)}
@A .bt-ring .v0{stroke:var(--st-a1)}
@A .bt-ring .v1{stroke:var(--st-a2)}
@A .bt-ring .v2{stroke:var(--st-a3)}
@media(prefers-reduced-motion:no-preference){
@A .btn,@A .tb nav a,@A .pt,@A .plan,@A .product,@A .story,@A .tile{transition:background-color .16s ease-out,border-color .16s ease-out,transform .16s ease-out}
@A .pt:hover,@A .plan:hover,@A .product:hover,@A .story:hover,@A .tile:hover{transform:translateY(-2px)}
}
@A .sq,@A .ctl{border:1px solid var(--st-line);border-radius:999px;background:var(--st-surface);color:var(--st-ink)}
@A .tags li,@A .chip:not(.btn){border-radius:999px;background:var(--st-tint-a);color:var(--st-ink)}
@media(max-width:52rem){
@A .tb{padding:.5rem .5rem .5rem .875rem}
}
`

const bentoLandingCSS = `
@L .lp-tb .tbr{display:none}
@L .lp-tb nav{margin:0 0 0 auto}
@media(max-width:40rem){@L .lp-tb .tbr{display:flex;margin-left:auto}@L .lp-tb .lp-next{padding:.5rem .875rem;border-radius:999px;background:var(--st-tint-a);color:var(--st-ink)}}
@L .lp-mn{padding-bottom:0}
@L .lp{gap:var(--bt-gap)}
@L .lp>*+*{margin-top:0}
@L .bt-hero{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));grid-auto-rows:minmax(10.5rem,auto);gap:var(--bt-gap);padding:0}
@L .bt-hero .bt-main{grid-column:1/3;grid-row:1/3;justify-content:flex-end;padding:2rem}
@L .bt-hero .bt-hot{grid-column:3/5;grid-row:1}
@L .bt-hero .bt-spark{grid-column:3;grid-row:2}
@L .bt-hero .bt-ring{grid-column:4;grid-row:2}
@media(max-width:52rem){
@L .bt-hero{grid-template-columns:repeat(2,minmax(0,1fr));grid-auto-rows:minmax(9rem,auto)}
@L .bt-hero .bt-main{grid-column:1/3;grid-row:auto;padding:1.5rem}
@L .bt-hero .bt-hot{grid-column:1/3;grid-row:auto;min-height:9rem}
@L .bt-hero .bt-spark{grid-column:1;grid-row:auto}
@L .bt-hero .bt-ring{grid-column:2;grid-row:auto}
}
@L .points{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));grid-auto-flow:dense;grid-auto-rows:minmax(10.5rem,auto);gap:var(--bt-gap)}
@L .pt{position:relative;display:flex;flex-direction:column;justify-content:flex-end;gap:.5rem;min-height:0;padding:calc(var(--bt-pad) + 3.25rem) var(--bt-pad) var(--bt-pad);overflow:hidden;border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface);cursor:default}
@L .pt::before{content:"";position:absolute;left:var(--bt-pad);top:var(--bt-pad);width:2.25rem;height:2.25rem;border-radius:50%;background:var(--st-a1)}
@L .pt:nth-child(4n+2)::before{border-radius:.7rem;background:var(--st-a2)}
@L .pt:nth-child(4n+3)::before{border-radius:50% 50% 50% .35rem;background:var(--st-a3)}
@L .pt:nth-child(4n+4)::before{border-radius:.35rem 50%;background:var(--st-ink)}
@L .pt .idx{display:none}
@L .pt h3{font-size:1.375rem;line-height:1.15;letter-spacing:-.03em}
@L .pt p{margin:0;padding:0;color:var(--st-muted);font-size:1rem;line-height:1.5}
@L .pt:nth-child(6n+1){grid-column:span 2;grid-row:span 2;padding:2rem;background:var(--st-tint-a)}
@L .pt:nth-child(6n+1)::before{left:2rem;top:2rem;width:3.5rem;height:3.5rem}
@L .pt:nth-child(6n+1)::after{content:"";position:absolute;right:0;top:0;width:62%;height:62%;background:radial-gradient(circle,var(--st-line) 0 1.6px,transparent 2px) 0 0/20px 20px;-webkit-mask-image:radial-gradient(circle at 100% 0,#000 0,transparent 70%);mask-image:radial-gradient(circle at 100% 0,#000 0,transparent 70%);pointer-events:none}
@L .pt:nth-child(6n+1) h3{font-size:clamp(1.75rem,1rem + 1.6vw,2.5rem);line-height:1.05;letter-spacing:-.04em}
@L .pt:nth-child(6n+1) p{max-width:26rem;font-size:1.125rem}
@L .pt:nth-child(6n+5){grid-column:span 2;background:var(--st-tint-b)}
@L .pt:nth-child(6n+3):not(:nth-child(1)){background:var(--st-action);border-color:transparent}
@L .pt:nth-child(6n+3):not(:nth-child(1))::before{background:var(--st-on-action)}
@L .pt:nth-child(6n+3):not(:nth-child(1)) h3{color:var(--st-on-action)}
@L .pt:nth-child(6n+3):not(:nth-child(1)) p{color:var(--st-on-action-soft)}
@L .pt:last-child:nth-child(6n+1),@L .pt:last-child:nth-child(6n+4){grid-column:1/-1;grid-row:span 1}
@L .pt:last-child:nth-child(6n+2){grid-column:span 2}
@L .pt:last-child:nth-child(6n+5){grid-column:span 3}
@media(max-width:52rem){
@L .points{grid-template-columns:repeat(2,minmax(0,1fr));grid-auto-rows:minmax(9rem,auto)}
@L .pt:nth-child(n){grid-column:span 1;grid-row:span 1;padding:4.25rem 1.25rem 1.25rem}
@L .pt:nth-child(1),@L .pt:last-child:nth-child(odd){grid-column:1/-1}
@L .pt:nth-child(1)::before{left:1.25rem;top:1.25rem;width:2.25rem;height:2.25rem}
@L .pt:nth-child(1){min-height:12rem}
}
@media(max-width:34rem){
@L .points{grid-template-columns:minmax(0,1fr)}
@L .pt:nth-child(n){grid-column:1/-1;min-height:0;padding-top:4.25rem}
@L .pt:nth-child(n)::before{width:2rem;height:2rem}
}
@L .plans{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:var(--bt-gap)}
@L .plan{display:flex;flex-direction:column;align-items:flex-start;gap:.5rem;min-height:0;padding:var(--bt-pad);border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface);cursor:default}
@L .plan:nth-child(3n+1){background:var(--st-tint-a)}
@L .plan:nth-child(3n+2){background:var(--st-action);border-color:transparent;color:var(--st-on-action)}
@L .plan:nth-child(3n+3){background:var(--st-tint-b)}
@L .plan h3{font-size:1.25rem;letter-spacing:-.02em}
@L .plan:nth-child(3n+2) h3,@L .plan:nth-child(3n+2) .price{color:var(--st-on-action)}
@L .plan:nth-child(3n+2) p,@L .plan:nth-child(3n+2) .per{color:var(--st-on-action-soft)}
@L .plan .price{font:700 clamp(2.5rem,1rem + 3vw,3.5rem)/1 var(--font);letter-spacing:-.05em}
@L .plan .per{color:var(--st-muted)}
@L .plan p{margin:0;color:var(--st-muted)}
@L .plan .btn.ghost{margin-top:auto}
@L .plan:nth-child(3n+2) .btn.ghost{background:var(--st-on-action);color:var(--st-action);box-shadow:none}
@media(max-width:52rem){@L .plans{grid-template-columns:minmax(0,1fr)}}
@L .lp-fw{padding:var(--bt-gap) var(--gutter) 0}
@L .lp-foot{gap:var(--bt-gap)}
@L .lp-end{display:grid;grid-template-columns:minmax(0,3fr) minmax(0,2fr);gap:var(--bt-gap);margin-top:0}
@L .lp-el,@L .lp-er{display:flex;flex-direction:column;gap:var(--bt-gap)}
@L .lp-big{flex:1;display:flex;flex-direction:column;justify-content:flex-end;padding:2rem;border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-action);color:var(--st-on-action)}
@L .lp-big h2{max-width:14ch;color:var(--st-on-action);font-size:clamp(1.75rem,1rem + 2.4vw,3rem);line-height:1.05;letter-spacing:-.04em}
@L .lp-cta{display:flex;padding:0;background:none}
@L .lp-cta .lpb{min-height:3.25rem;padding:0 1.75rem;background:var(--st-surface);color:var(--st-ink);box-shadow:inset 0 0 0 1px var(--st-line)}
@L .lp-cta .lpb::after,@L .lp-cta .ic,@L .lp-cta svg{display:none}
@L .lp-art{flex:1;min-height:9rem;overflow:hidden;border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-tint-b)}
@L .lp-art svg{display:none}
@L .lp-links{display:flex;flex-wrap:wrap;align-items:center;gap:.75rem 1.5rem;padding:var(--bt-pad);border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface)}
@L .lp-foot nav a{color:var(--st-muted);font-size:.9375rem}
@L .lp-foot nav a.on{color:var(--st-ink)}
@L .lp-fine{padding:.5rem 0 2.5rem;color:var(--st-muted)}
@media(max-width:52rem){@L .lp-end{grid-template-columns:minmax(0,1fr)}}
`

const bentoShopCSS = `
@S .ann{min-height:0;margin:var(--gutter) auto 0;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:.625rem 1rem;border-radius:999px;background:var(--st-action);color:var(--st-on-action);font:600 .875rem/1.3 var(--font);text-align:left}
@S .ann p{color:inherit}
@S .sh{display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 1rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);min-height:0;margin:var(--bt-gap) auto 0;padding:.5rem .75rem .5rem 1.25rem;border:1px solid var(--st-line);border-radius:999px;background:var(--st-surface)}
@S .wm{padding:0;font:700 1.25rem/1 var(--font);letter-spacing:-.04em;color:var(--st-ink)}
@S .sh nav{flex:1;display:flex;flex-wrap:wrap;justify-content:flex-end;gap:.25rem;padding:0;mask:none;animation:none;overflow:visible}
@S .sh nav a{padding:.5rem .875rem;border-radius:999px;color:var(--st-muted);font-size:.9375rem;font-weight:500}
@S .sh nav a[aria-current]{background:var(--st-tint-a);color:var(--st-ink)}
@S .srch{color:var(--st-muted)}
@S .bag b{background:var(--st-action);color:var(--st-on-action)}
@S .mn.pg-shelf,@S .mn.pg-product,@S .mn.pg-cart{padding:var(--bt-gap) 0 3rem}
@S .sx{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-inline:auto}
@S .bt-sp{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));grid-auto-rows:minmax(13rem,auto);align-items:stretch;gap:var(--bt-gap);padding:0 0 var(--bt-gap)}
@S .bt-sp .bt-main{grid-column:1/3;grid-row:1;justify-content:flex-end;padding:2rem}
@S .bt-sp .bt-main h1{max-width:12ch;font-size:clamp(2.25rem,1rem + 3.4vw,3.5rem)}
@S .bt-sp .bt-hot{grid-column:3;grid-row:1}
@S .bt-sp .bt-count{background:var(--st-tint-a);border-color:var(--st-line);color:var(--st-ink)}
@S .bt-sp .bt-count .bt-big,@S .bt-sp .bt-count .bt-cap{color:var(--st-ink)}
@S .bt-sp .bt-count .bt-big{font-size:clamp(4rem,2rem + 5vw,6.5rem)}
@S .bt-sp .bt-go{grid-column:4;grid-row:1;display:flex;flex-direction:column;justify-content:space-between;padding:var(--bt-pad);border-radius:var(--bt-r);background:var(--st-action);color:var(--st-on-action);font:700 clamp(1.25rem,.8rem + 1.2vw,1.75rem)/1.1 var(--font);letter-spacing:-.03em}
@S .bt-sp .bt-go svg{width:2.75rem;height:2.75rem;align-self:flex-end;padding:.625rem;border-radius:50%;background:var(--st-on-action);color:var(--st-action)}
@S .bt-sp .bt-go:hover{background:var(--st-link)}
@S .bt-sp:not(:has(.bt-count)) .bt-go{grid-column:3/5}
@media(max-width:52rem){
@S .bt-sp{grid-template-columns:repeat(2,minmax(0,1fr));grid-auto-rows:auto}
@S .bt-sp .bt-main{grid-column:1/3;grid-row:auto;padding:1.5rem}
@S .bt-sp .bt-hot{grid-column:1;grid-row:auto;min-height:9rem}
@S .bt-sp .bt-go{grid-column:2;grid-row:auto;min-height:9rem}
@S .bt-sp:not(:has(.bt-count)) .bt-go{grid-column:1/3}
}
@S .tbar{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.5rem 1rem;min-height:0;margin:0 0 var(--bt-gap);padding:.5rem .75rem .5rem 1.25rem;border:1px solid var(--st-line);border-radius:999px;background:var(--st-surface);font-size:.9375rem}
@S .tf{color:var(--st-ink)}
@S .cnt,@S .lb{color:var(--st-muted)}
@S .shelf{--rg:0px;display:grid;grid-template-columns:repeat(4,minmax(0,1fr));grid-auto-flow:dense;gap:var(--bt-gap)}
@S .product{display:flex;flex-direction:column;min-width:0;padding:.75rem .75rem 1.25rem;overflow:hidden;border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface)}
@S .product>.plate{border-radius:calc(var(--bt-r) - 8px);margin:0}
@S .product>h3{margin:1rem .5rem 0;font:700 1.125rem/1.2 var(--font);letter-spacing:-.03em}
@S .product>.t{margin:.25rem .5rem 0;color:var(--st-muted);font-size:.9375rem;line-height:1.45}
@S .product>.cost{margin:auto .5rem 0;padding-top:1rem;font:700 1.25rem/1 var(--font);letter-spacing:-.03em}
@S .product>footer{margin:.75rem .5rem 0}
@S .product>footer .btn{width:100%}
@S .price{font-family:var(--font);font-weight:700}
@S .badge{border-radius:999px;background:var(--st-action);color:var(--st-on-action);font:600 .8125rem var(--font)}
@S .product:nth-child(8n+1){grid-column:span 2}
@S .product:nth-child(8n+1)>.plate{flex:1;aspect-ratio:auto;min-height:14rem}
@S .product:nth-child(8n+1)>h3{font-size:1.75rem}
@S .product:nth-child(8n+1)>.t{font-size:1.0625rem}
@S .product:nth-child(8n+5){grid-column:span 2}
@S .product:nth-child(8n+4){background:var(--st-tint-a)}
@S .product:nth-child(8n+6){background:var(--st-tint-b)}
@S .plate.pa{background:var(--st-tint-a)}
@S .product:nth-child(odd) .plate.pa{background:var(--st-tint-b)}
@S .plate.pa svg{inset:8%;width:84%;height:84%}
@media(max-width:60rem){@S .shelf{grid-template-columns:repeat(2,minmax(0,1fr))}@S .product:nth-child(n){grid-column:auto;grid-row:auto}@S .product:nth-child(odd):last-child{grid-column:1/-1}@S .product:nth-child(n)>.plate{flex:none;aspect-ratio:1/1;min-height:0}}
@media(max-width:30rem){@S .product>footer .btn{padding:0 .75rem;font-size:.875rem}@S .product:nth-child(n)>h3{font-size:1.0625rem;overflow-wrap:anywhere}}
@media(max-width:40rem){@S .sh nav{display:none}@S .sh:has(.bg[open]) nav{display:flex;flex-basis:100%;justify-content:flex-start}@S .sh .bg{display:block}@S .sh .srch{margin-left:auto}}
@S .gal .plate{border-radius:var(--bt-r);background:var(--st-tint-a)}
@S .gal .plate:not(.main){background:var(--st-tint-b)}
@S .pdx{gap:var(--bt-gap)}
@S .info{padding:var(--bt-pad);border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface)}
@S .info h1{font-size:clamp(2rem,1rem + 2.6vw,3rem)}
@S .pill span{border-radius:999px;border-color:var(--st-line)}
@S .pill:has(input:checked) span{background:var(--st-action);border-color:var(--st-action);color:var(--st-on-action)}
@S .qty,@S .lq{border-radius:999px;border-color:var(--st-line)}
@S .buyrow .btn{border-radius:999px}
@S .acc,@S .accs{border-color:var(--st-line)}
@S .rel h2{font-size:clamp(1.5rem,1rem + 1.4vw,2rem)}
@S .rc .plate{background:var(--st-tint-b)}
@S .cartx{gap:var(--bt-gap)}
@S .line{border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface);padding:.75rem 1rem}
@S .line .plate{background:var(--st-tint-a);border-radius:calc(var(--bt-r) - 10px)}
@S .th{border-bottom-color:var(--st-line)}
@S .sumpanel{padding:var(--bt-pad);border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-action);color:var(--st-on-action)}
@S .sumpanel *{color:inherit}
@S .sumpanel .btn{background:var(--st-on-action);color:var(--st-action)}
@S .sf{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin:2rem auto 0;padding:0;background:none;color:var(--st-ink)}
@S .fg{padding:var(--bt-pad);border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface)}
@S .fh{font:700 1.0625rem var(--font);letter-spacing:-.02em}
@S .fc,@S .fs{color:var(--st-muted)}
@S .nlf{border:1px solid var(--st-line);border-radius:999px;background:var(--st-bg)}
@S .em{color:var(--st-muted)}
`

const bentoCountdownCSS = `
@C{--cd-pad:var(--gutter);--cd-t-cap:.875rem;--cd-track:0;--cd-t-clock:clamp(2.5rem,1.5rem + 3.2vw,4.5rem);background:transparent}
@C .cd-ebar{display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 1rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin:var(--gutter) auto 0;padding:.5rem .5rem .5rem 1rem;border:1px solid var(--st-line);border-radius:999px;background:var(--st-surface)}
@C .cd-mono{gap:.5rem}
@C .cd-mono svg{width:1.5rem;height:1.5rem;color:var(--st-action)}
@C .cd-mono span{font:700 1.125rem/1 var(--font);letter-spacing:-.03em;text-transform:none;color:var(--st-ink)}
@C .cd-elinks{margin-left:auto;gap:.25rem}
@C .cd-elinks a{padding:.5rem .875rem;border-radius:999px;font:500 .9375rem/1 var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted);box-shadow:none}
@C .cd-elinks a[aria-current]{background:var(--st-tint-a);color:var(--st-ink)}
@C .cd-ebar .btn{min-height:2.5rem;padding:0 1.25rem;font-size:.9375rem}
@C .cd-dots{display:none}
@C .cd-mast.bt-cd{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));grid-template-rows:repeat(2,minmax(10rem,auto)) auto;gap:var(--bt-gap);align-items:stretch;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:var(--bt-gap) 0 0}
@C .bt-cd .bt-main{grid-column:1/3;grid-row:1/3;justify-content:flex-end;padding:2rem}
@C .bt-cd .bt-kick{align-self:flex-start;margin-bottom:1.25rem;padding:.3rem .875rem;border-radius:999px;background:var(--st-tint-a);color:var(--st-ink);font:600 .9375rem/1.4 var(--font);letter-spacing:0;text-transform:none}
@C .bt-cd .bt-main h1{max-width:12ch;font-size:clamp(2.25rem,1rem + 3.9vw,3.875rem);line-height:1.02;letter-spacing:-.045em}
@C .bt-cd .bt-main .lede{max-width:26rem;margin-top:1rem;font-size:1.0625rem;font-style:normal}
@C .bt-cd .clk{grid-column:3/5;grid-row:1/3;display:flex;flex-direction:column;gap:.5rem;width:auto;max-width:none;margin:0}
@C .bt-cd .when{order:2;margin:0;padding:0 .5rem;color:var(--st-muted);font:500 .875rem/1.3 var(--font);font-style:normal}
@C .bt-cd .clock{flex:1;display:grid;grid-template-columns:repeat(2,minmax(0,1fr));grid-template-rows:repeat(2,minmax(0,1fr));gap:var(--bt-gap);max-width:none;padding:0;border:0}
@C .bt-cd .clock>div{display:flex;flex-direction:column;justify-content:space-between;min-width:0;padding:var(--bt-pad);overflow:hidden;border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface)}
@C .bt-cd .clock>div::before{display:none}
@C .bt-cd .clock>div:nth-child(1){background:var(--st-tint-a)}
@C .bt-cd .clock>div:nth-child(2){background:var(--st-tint-b)}
@C .bt-cd .clock>div:nth-child(3){background:var(--st-tint-b)}
@C .bt-cd .clock>div:nth-child(4){background:var(--st-tint-a)}
@C .bt-cd .clock b{font-size:var(--cd-t-clock);font-weight:700;letter-spacing:-.05em;line-height:1;color:var(--st-ink)}
@C .bt-cd .clock span{margin:0;font:600 1rem/1 var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .bt-cd .bt-date{grid-column:1/-1;grid-row:3;flex-direction:row;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:.5rem 1.5rem;min-height:0;padding:1.25rem var(--bt-pad)}
@C .bt-cd .bt-date .bt-big{font-size:clamp(1.5rem,1rem + 1.6vw,2.25rem);letter-spacing:-.04em}
@C .bt-cd .bt-date .bt-cap{margin-right:auto}
@C .bt-cd .bt-go{padding:.625rem 1.25rem;text-transform:none;letter-spacing:0;border-radius:999px;background:var(--st-on-action);color:var(--st-action);font:600 1rem/1 var(--font)}
@media(max-width:52rem){
@C .cd-mast.bt-cd{grid-template-columns:repeat(2,minmax(0,1fr));grid-template-rows:auto}
@C .bt-cd .bt-main{grid-column:1/-1;grid-row:auto;padding:1.5rem}
@C .bt-cd .clk{grid-column:1/-1;grid-row:auto}
@C .bt-cd .clock>div{min-height:7.5rem}
@C .bt-cd .bt-date{grid-row:auto}
}
@C .cd-ch{display:grid;grid-template-columns:minmax(0,2fr) minmax(0,3fr);gap:var(--bt-gap);width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:var(--bt-gap) 0 0;border:0}
@C .cd-side,@C .cd-body{padding:var(--bt-pad);border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface)}
@C .cd-side{background:var(--st-tint-b)}
@C .cd-side .lbl{font:600 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-side h2,@C h1.cd-t{font-size:clamp(1.75rem,1rem + 2vw,2.5rem);line-height:1.05;letter-spacing:-.04em}
@C .cd-side .lede{margin-top:.75rem;font-size:1.0625rem}
@C .rows{border-top:0;display:flex;flex-direction:column}
@C .sched .row{padding:.875rem 0;border-bottom:1px solid var(--st-line)}
@C .sched .row:last-child{border-bottom:0}
@C .sched .t{min-width:3.5rem;font:700 1rem var(--font);letter-spacing:-.02em;color:var(--st-ink)}
@C .sched .rt b{font:700 1.125rem/1.2 var(--font);letter-spacing:-.025em}
@C .sched .rt small{color:var(--st-muted);font-size:.9375rem;font-style:normal}
@C .fld .lbl{font:600 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-ink)}
@C .inp{border:1px solid var(--st-line);border-radius:14px;background:var(--st-bg);color:var(--st-muted)}
@C .cd-choice{border:1px solid var(--st-line);border-radius:18px;background:var(--st-surface)}
@C .cd-choice[aria-pressed=true]{border-color:var(--st-action);box-shadow:inset 0 0 0 1px var(--st-action)}
@C .btn.lg{min-height:3.25rem;padding:0 1.75rem;border-radius:999px}
@C .cd-sign{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-top:var(--bt-gap);padding:2rem var(--bt-pad);align-items:flex-start;border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-tint-a);text-align:left}
@C .cd-sign svg{display:none}
@C .cd-sign b{font:700 clamp(1.75rem,1rem + 2vw,2.5rem)/1.05 var(--font);font-style:normal;letter-spacing:-.04em}
@C .cd-sign span,@C .cd-foot{font:500 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-foot{width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:1.25rem 0 3rem}
@media(max-width:52rem){@C .cd-ch{grid-template-columns:minmax(0,1fr)}}
`

const bentoContentCSS = `
@A .bt-kick{align-self:flex-start;margin:0 0 1.25rem;padding:.3rem .875rem;border-radius:999px;background:var(--st-tint-a);color:var(--st-ink);font:600 .9375rem/1.4 var(--font);letter-spacing:0;text-transform:none}
@A:has(.bp) .tb .brand span,@A:has(.ps) .tb .brand span{font:700 1.125rem/1.1 var(--font);letter-spacing:-.03em;text-transform:none}
@A:has(.bp) .tb .brand i,@A:has(.ps) .tb .brand i{display:grid}
@B .bt-bh,@P .bt-pfh{display:grid;grid-template-columns:minmax(0,3fr) minmax(0,1fr);gap:var(--bt-gap);padding:0;border:0;background:none}
@B .bt-bh .bt-main,@P .bt-pfh .bt-main{padding:2rem;justify-content:flex-end;min-height:15rem}
@B .bt-bh h1,@P .bt-pfh h1{max-width:16ch;font-size:clamp(2.25rem,1rem + 3.9vw,3.875rem);line-height:1.02;letter-spacing:-.045em;text-wrap:balance}
@B .bt-bh .lede{max-width:34rem;margin-top:1rem;color:var(--st-muted);font-size:1.125rem;font-family:var(--font);font-weight:400;letter-spacing:0;line-height:1.5}
@B .bt-bh .acts-row{margin-top:1.25rem}
@B .bt-bh .bt-hot,@P .bt-pfh .bt-hot{min-height:15rem}
@B .copy,@B .thr,@B .fr .ft{font-family:var(--font)}
@media(max-width:52rem){@B .bt-bh,@P .bt-pfh{grid-template-columns:minmax(0,1fr)}@B .bt-bh .bt-main,@P .bt-pfh .bt-main{padding:1.5rem;min-height:0}@B .bt-bh .bt-hot,@P .bt-pfh .bt-hot{min-height:9rem}}
@B .bh{display:grid}
@B .fr{gap:var(--bt-gap);margin-top:0;padding:.75rem;border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-tint-a)}
@B .fr .pl{border-radius:calc(var(--bt-r) - 8px)}
@B .fr .ft{padding:var(--bt-pad)}
@B .fr h2{max-width:none;font-size:clamp(1.5rem,1rem + 1.6vw,2.25rem);line-height:1.08;letter-spacing:-.04em}
@B .fr .deck{max-width:26rem;color:var(--st-muted);font-size:1.0625rem}
@B .mr{color:var(--st-muted);font:500 .875rem var(--font);letter-spacing:0;text-transform:none}
@B .sq{border-radius:999px}
@B .cnt2{font:600 .875rem var(--font);letter-spacing:0;color:var(--st-muted)}
@B .idx{margin-top:0}
@B .stat{padding:0;border:0;font:500 1rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@B .stat b{color:var(--st-ink);font-weight:700}
@B .tools{margin:0;padding:.375rem;border:1px solid var(--st-line);border-radius:999px;background:var(--st-surface)}
@B .ctl{height:2.25rem;padding:0 .875rem;border:0;background:none;color:var(--st-ink);font:500 .9375rem var(--font)}
@B .cards{margin-top:var(--bt-gap);gap:var(--bt-gap);grid-auto-flow:dense}
@B .story{padding:.75rem .75rem 1.25rem;border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface);overflow:hidden}
@B .story:nth-child(5n+1){grid-column:span 2;grid-row:span 2;background:var(--st-tint-a)}
@B .story:nth-child(5n+4){background:var(--st-tint-b)}
@B .story .pl,@B .cards .pl{border-radius:calc(var(--bt-r) - 8px)}
@B .story:nth-child(5n+1) .pl{flex:none}
@B .story :is(h2,h3){max-width:none;margin:1rem .5rem 0;font:700 1.125rem/1.2 var(--font);letter-spacing:-.03em}
@B .story:nth-child(5n+1) :is(h2,h3){font-size:1.75rem}
@B .story .mr{margin:.75rem .5rem 0}
@B .story .deck{margin:.5rem .5rem 0;color:var(--st-muted)}
@B .bf{margin-top:var(--bt-gap);padding:var(--bt-pad);border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface);color:var(--st-muted)}
@B .bf>span{color:var(--st-ink);font-weight:700}
@media(max-width:52rem){@B .story:nth-child(n){grid-column:auto;grid-row:auto}@B .story:nth-child(5n+1) .pl{flex:none}}
@B .ah{align-items:flex-start;padding:var(--bt-pad);border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-tint-a);text-align:left}
@B .ah h1{font-size:clamp(2rem,1rem + 3vw,3.5rem);line-height:1.03;letter-spacing:-.045em}
@B .ar>.pl{max-width:none;border-radius:var(--bt-r)}
@B .bdy{gap:var(--bt-gap)}
@B .side{padding:var(--bt-pad);border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-tint-b)}
@B .copy{padding:var(--bt-pad);border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface)}
@B .copy p{font-size:1.125rem;line-height:1.6}
@B .copy h2{font-size:clamp(1.5rem,1rem + 1.4vw,2rem)}
@B .toc{border-radius:999px;border-color:var(--st-line)}
@B .thread,@B .thr{padding:var(--bt-pad);border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface)}
@P .pfh{padding-top:0}
@P .pfd{display:flex;flex-wrap:wrap;align-items:center;gap:1.25rem 1.5rem;margin-top:1.25rem}
@P .cnt{max-width:32rem;color:var(--st-muted);font-size:1.125rem}
@P .work{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));grid-auto-flow:dense;gap:var(--bt-gap);margin-top:0}
@P .tile{display:flex;flex-direction:column;grid-column:span 1;padding:.75rem .75rem 1.25rem;overflow:hidden;border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface)}
@P .tile:nth-child(5n+1){grid-column:span 2;grid-row:span 2;background:var(--st-tint-a)}
@P .tile:nth-child(5n+1) .pl{flex:none}
@P .tile:nth-child(5n+4){background:var(--st-tint-b)}
@P .tile .pl{border-radius:calc(var(--bt-r) - 8px);aspect-ratio:4/3}
@P .tile h2{margin:1rem .5rem 0;font:700 1.125rem/1.2 var(--font);letter-spacing:-.03em}
@P .tile:nth-child(5n+1) h2{font-size:1.75rem}
@P .tile p{max-width:none;margin:.25rem .5rem 0;color:var(--st-muted);font-size:.9375rem}
@P .tile .stamp{margin-top:.5rem;color:var(--st-ink);font-weight:700;font-variant-numeric:tabular-nums}
@P .tile:nth-child(n) .pl{margin-top:0}
@media(max-width:60rem){@P .work{grid-template-columns:repeat(2,minmax(0,1fr))}@P .tile:nth-child(n){grid-column:auto;grid-row:auto}@P .tile:nth-child(5n+1) .pl{flex:none}}
@media(max-width:34rem){@P .work{grid-template-columns:minmax(0,1fr)}}
@P.cs .hero-plate .pl,@P .pair .pl{border-radius:var(--bt-r)}
@P .facts{padding:var(--bt-pad);border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-tint-a)}
@P .facts>div{border-bottom-color:var(--st-line)}
@P .pff{margin:var(--bt-gap) 0 0;padding:var(--bt-pad);border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface);color:var(--st-muted)}
@P .pff .fw{display:none}
@P .pff a,@P .pff .fl span{color:var(--st-muted)}
@P .pff a:hover{color:var(--st-ink)}
@P .wd{display:none}
@st .ph{padding:var(--bt-pad);border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface)}
@st .gm{gap:var(--bt-gap)}
@st .board{gap:var(--bt-gap)}
@st .cell{border:1px solid var(--st-line);border-radius:20px;background:var(--st-surface);box-shadow:none}
@st .cell:nth-child(5n+1){background:var(--st-tint-a)}
@st .cell:nth-child(3n+2){background:var(--st-tint-b)}
@st .cell:hover{background:var(--st-hover)}
@st .cell.lit{background:var(--st-action);box-shadow:none}
@st .gm .ctl{display:flex;flex-direction:column;gap:var(--bt-gap)}
@st .hud{border:0;display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:var(--bt-gap)}
@st .hud .row{flex-direction:column;align-items:flex-start;gap:.25rem;padding:1rem;border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface)}
@st .hud .big{font:700 2rem/1 var(--font);letter-spacing:-.05em}
@st .lbl.lbl{color:var(--st-muted)}
@st .ctl .rows{border-top:0}
@st .ctl .rows:not(.hud) .row{padding:.75rem 1rem;border:1px solid var(--st-line);border-radius:18px;background:var(--st-surface);margin-bottom:.5rem}
@st .rank{font:700 1rem var(--font);color:var(--st-ink)}
@st .bar{height:.5rem;border-radius:999px;background:var(--st-tint-a)}
@st .bar i{border-radius:999px;background:var(--st-action)}
@st .gcab{border-radius:var(--bt-r);box-shadow:none;border:1px solid var(--st-line);background:var(--st-surface)}
@st .gcard{border-radius:var(--bt-r);box-shadow:inset 0 0 0 1px var(--st-line);background:var(--st-surface)}
@st .gbar{border-radius:999px;background:var(--st-tint-a)}
@st .gbar i{background:var(--st-action)}
`

const bentoToolsCSS = `
@D{--sel:var(--st-tint-a);--ok-t:var(--st-a2);--warn-t:var(--st-a3);--bad-t:var(--st-a1)}
@D .mn{padding:var(--bt-gap) var(--gutter) 3rem}
@D .page.ap{max-width:none;gap:var(--bt-gap)}
@D .ap .ph{padding:var(--bt-pad);border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface)}
@D .ap .ph h1{font-size:clamp(1.75rem,1rem + 2vw,2.5rem);letter-spacing:-.045em}
@D .ap .compose{padding:.5rem .5rem .5rem 1.25rem;border:1px solid var(--st-line);border-radius:999px;background:var(--st-surface)}
@D .ap .rows{display:flex;flex-direction:column;gap:var(--bt-gap);padding:0;border:0;background:none}
@D:not([data-planner]) .ap .rows{display:grid;grid-template-columns:repeat(2,minmax(0,1fr))}
@D .ap .row{flex-direction:row;padding:1rem 1.25rem;border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface)}
@D .ap .row:nth-child(5n+1){background:var(--st-tint-a)}
@D .ap .row:nth-child(5n+4){background:var(--st-tint-b)}
@D .ap .row::before{display:none}
@D .ap .rows .row:hover{background:var(--st-hover)}
@D .ap .rt b{font:600 1.0625rem/1.25 var(--font);letter-spacing:-.02em}
@D .ap .s-done .rt b{color:var(--st-ink)}
@D .ap .rt small{color:var(--st-muted)}
@D .ap .mk{border-radius:50%}
@D .ap .meta{padding:.125rem .625rem;border-radius:999px;background:var(--st-bg);color:var(--st-ink)}
@A .meta,@A .s-done .meta,@A .s-bad .meta,@A .tl .meta,@A .tl .s-bad .meta,@A .tl .s-bad :is(span,small){color:var(--st-ink)}
@D .ap .prog,@D .ap .sum,@D .ap .cal,@D .ap .col,@D .ap .matrix{border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface)}
@D .ap .sum{padding:var(--bt-pad);background:var(--st-action);color:var(--st-on-action)}
@D .ap .sum b{font:700 2.25rem/1 var(--font);letter-spacing:-.05em;color:var(--st-on-action)}
@D .ap .sum .bar{background:var(--st-on-action-soft)}
@D .ap .col{padding:.75rem}
@D .ap .col .card{padding:.75rem;border:1px solid var(--st-line);border-radius:14px;background:var(--st-bg)}
@D .slot{border-radius:14px;background:var(--st-tint-a);box-shadow:inset 3px 0 0 var(--st-a1),inset 0 0 0 1px var(--st-line)}
@D .agenda li{padding:1rem;margin-bottom:var(--bt-gap);border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface)}
@D .inp{border:1px solid var(--st-line);border-radius:14px;background:var(--st-bg)}
@D .pill{border-radius:999px}
@D .sw{border-color:var(--st-line);background:var(--st-tint-a)}
@D .sw.on{border-color:var(--st-action);background:var(--st-action)}
@D .sw.on::after{background:var(--st-on-action)}
@media(max-width:52rem){@D:not([data-planner]) .ap .rows{grid-template-columns:minmax(0,1fr)}}
@media(min-width:64rem){
@A[data-nav=side]{grid-template-columns:16.5rem minmax(0,1fr)}
@A[data-nav=side] .tb{width:auto;max-width:none;height:calc(100vh - 2*var(--bt-gap));margin:var(--bt-gap) 0 var(--bt-gap) var(--bt-gap);padding:1rem .75rem;border-radius:var(--bt-r);flex-direction:column;align-items:stretch;flex-wrap:nowrap}
@A[data-nav=side] .tb nav{margin-left:0;flex-direction:column;gap:.25rem}
@A[data-nav=side] .tb nav a{height:2.5rem;border-radius:14px}
@A[data-nav=side] .tb nav a.on{background:var(--st-tint-a);box-shadow:none;font-weight:600}
@A[data-nav=side] .mn{min-height:0;padding:var(--bt-gap) var(--bt-gap) 3rem}
}
@D .stage{min-height:100vh}
@D .phone{max-width:30rem;background:transparent}
@D .top{height:auto;padding:1rem 1rem .5rem}
@D .tbtn{border:1px solid var(--st-line);border-radius:50%;background:var(--st-surface)}
@D .scr{padding:.5rem 1rem 1.5rem}
@D .phone .ph{padding:1.25rem}
@D .phone .ph h1{font-size:2.25rem}
@D .phone .prog.ring,@D .wk li,@D .gc{border:1px solid var(--st-line);border-radius:var(--bt-r);background:var(--st-surface)}
@D .rg .tr{stroke:var(--st-line)}
@D .rg .vl{stroke:var(--st-action)}
@D .dock{background:none}
@D .tabbar{padding:.25rem;border:1px solid var(--st-line);border-radius:999px;background:var(--st-surface)}
@D .tabbar a{color:var(--st-muted)}
@D .tabbar a.on{background:var(--st-tint-a);color:var(--st-ink)}
@D .fab{background:var(--st-action);color:var(--st-on-action);box-shadow:none}
@X{--px-page:var(--st-bg);--px-card:var(--st-surface);--px-hov:var(--st-hover);--px-sel:var(--st-tint-a);--px-line:var(--st-line);--px-line2:var(--st-line);--px-chrome:var(--st-surface);--ok-t:var(--st-a2);--warn-t:var(--st-a3);--bad-t:var(--st-a1)}
@X .px-card,@X .px-c,@X .px-col{border-radius:var(--bt-r);border:1px solid var(--st-line);background:var(--st-surface)}
@X .px-kpi>div:first-child{background:var(--st-action);color:var(--st-on-action)}
@X .btn,@X .px-btn,@X .px-ib,@X .px-search,@X .px-seg{border-radius:999px}
@X .px-ph h1{letter-spacing:-.045em}
@X .px-main{padding-inline:var(--gutter)}
`
