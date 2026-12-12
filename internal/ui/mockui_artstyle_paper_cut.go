package ui

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Paper cut, drawn after design/mock-references/art-styles.md section 5 and the Paper Moon page it names: butter-coloured paper with a
// grain over it, a moon and stars hung on strings, a torn cream cloud, three layers of paper waves with a paper boat on them, a serif
// headline in warm brown (never black), coral pill buttons that stand on a hard shadow, and sections that are sheets with a torn top edge,
// their colour moving down the page from butter to coral to teal to night. Every tear is the shared SVG displacement filter applied to
// a flat colour; no paper has a gradient. The four paper colours are the project's own hues kept apart.

func init() {
	registerStyle(artStyle{
		ID:     "paper-cut",
		Tokens: pcTokens,
		CSS:    pcCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   pcLandingHero,
			"shop":      pcShopHero,
			"countdown": pcCountdownHero,
			"blog":      pcBlogHero,
			"portfolio": pcPortfolioHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "the plain flavour a styled page is forced into draws its own chevrons and icons (accordion carets, pager, filter pill, nav glyphs), which the lint counts against a house look drawn in another flavour; the style puts no arrow on a button or a link",
			slopCards:  "cut paper is layered sheets: cards, plans, tiles and rows are paper slips with the same soft offset shadow, as the recipe's shadow is on every sheet",
			slopTilt:   "the rotated elements the lint counts are the product, cover and chevron art the shop, blog and portfolio templates draw inline (rotate in their own SVG plates); the style turns nothing",
		},
	})
}

var pcScopes = map[string]string{
	"a": "@st .app",
	"s": "@st .app.shop[data-flavour]",
	"c": "@st .app.cd[data-look]",
	"b": "@st .app .bp",
	"p": "@st .app .pf",
}

var pcScopeRe = regexp.MustCompile(`@([asbcp])([ {,.:\[])`)

func pcCSS(c *mockCtx) string {
	seed := brandSeed(c.spec.Brand)
	css := pcBaseCSS + pcLandingCSS + pcSheet(seed, "@a .points", "--st-a1", true) + pcSheet(seed, "@a .plans", "--st-a2", true) + pcSheet(seed, "@a .lp-fw", "--st-night", true) +
		pcSheet(seed, "@s .sf", "--st-night", false) + pcSheet(seed, "@c .cd-foot", "--st-night", false) + pcSheet(seed, "@b .bf", "--st-night", false) + pcSheet(seed, "@p .pff", "--st-night", false) +
		pcShopCSS + pcCountdownCSS + pcBlogCSS + pcPortfolioCSS + pcGameCSS
	css = strings.NewReplacer("{{SERIF}}", fontStacks["serif"], "{{ROUND}}", fontStacks["rounded"], "{{GRAIN}}", grainURI(.8, 3, .55, "#000000"), "{{STAR}}", starClip()).Replace(css)
	return pcScopeRe.ReplaceAllStringFunc(css, func(m string) string { return pcScopes[m[1:2]] + m[2:] })
}

// ---------- tokens ----------

func pcHueGap(a, b float64) float64 {
	d := math.Abs(a - b)
	d -= math.Floor(d)
	return math.Min(d, 1-d)
}

func pcTooNear(hues []float64, h float64) bool {
	for _, o := range hues {
		if pcHueGap(h, o) < .1 {
			return true
		}
	}
	return false
}

// pcTokens turns any palette into the paper's: butter of the project's background warmth, a warm brown ink tinted by its text, a coral, a
// teal and a moon-yellow in its own three hues kept apart (a neutral or repeated one is turned away until it clashes), and a deep night
// from the teal's hue. A dark project keeps its hues and gets the butter the paper needs.
func pcTokens(th rolecontext.MockTheme) styleTokens {
	chosen := []string{th.Primary, th.Secondary, th.Accent}
	p0 := .04
	for _, c := range chosen {
		if h, s, _ := hslOf(c); s >= .2 {
			p0 = h
			break
		}
	}
	hues := []float64{p0}
	for _, c := range chosen[1:] {
		h, s, _ := hslOf(c)
		if s < .2 || pcTooNear(hues, h) {
			for _, turn := range []float64{.36, .64, .5, .25, .75, .14, .86} {
				if h = math.Mod(p0+turn, 1); !pcTooNear(hues, h) {
					break
				}
			}
		}
		hues = append(hues, h)
	}
	hb, sb, lb := hslOf(th.Background)
	bgH, bgS := hb, math.Min(math.Max(sb, .3), .55)
	if sb < .1 || lb < .5 {
		bgH, bgS = p0, .45
	}
	bg := hexOfHSL(bgH, bgS, .92)
	surface := mix(bg, "#ffffff", .55)
	ht, st, _ := hslOf(th.Text)
	inkH := ht
	if st < .08 || readableOn(th.Background) == "#ffffff" {
		inkH = p0
	}
	ink := holdOn(hexOfHSL(inkH, .28, .22), 9, bg, surface)
	a1 := fillAt(hexOfHSL(hues[0], .78, .72), ink, 5.4)
	a2 := fillAt(hexOfHSL(hues[1], .45, .52), ink, 5.4)
	a3 := fillAt(hexOfHSL(hues[2], .86, .68), ink, 5.4)
	night := hexOfHSL(hues[1], .35, .17)
	onNight := bg
	t := styleTokens{Bg: bg, Surface: surface, Ink: ink, Line: ink, Action: a1, A1: a1, A2: a2, A3: a3, Link: ink}
	t.Muted = holdOn(mix(ink, bg, .2), styleTextRatio, bg, surface)
	t = t.finish()
	t.OnAction, t.OnA1, t.OnA2, t.OnA3 = ink, ink, ink, ink
	t.Extra = map[string]string{
		"night": night, "on-night": onNight,
		"coral-deep": mix(a1, ink, .38),
		"coral-ink":  holdOn(a1, 3.3, bg, mix(a2, bg, .8)),
		"teal-mid":   mix(a2, bg, .4),
		"teal-deep":  mix(a2, night, .5),
		"sky":        mix(a2, bg, .8),
	}
	return t
}

// fillAt is fill with a margin: the accent pulled to a tone that carries the label at ratio, so a grain or a halftone over the fill (which
// lifts or lowers a few pixels around each glyph) never takes the label under 4.5:1. The styles with a texture over their fills use it
// with 5.2 to 5.4.
func fillAt(accent, label string, ratio float64) string {
	if rolecontext.Contrast(accent, label) >= ratio {
		return accent
	}
	h, s, l := hslOf(accent)
	step := 0.02
	if rolecontext.Contrast(label, "#000000") > rolecontext.Contrast(label, "#ffffff") {
		step = -0.02
	}
	for range 50 {
		l = min(max(l+step, 0), 1)
		if c := hexOfHSL(h, s, l); rolecontext.Contrast(c, label) >= ratio {
			return c
		}
	}
	return mix(accent, label, .9)
}

// ---------- the pictures ----------

const pcSvgOpen = `<svg xmlns="http://www.w3.org/2000/svg" aria-hidden="true" focusable="false" `

// pcStar is a five-point star path centred on cx, cy.
func pcStar(cx, cy, outer, inner float64) string {
	var b strings.Builder
	for i := range 10 {
		r := outer
		if i%2 == 1 {
			r = inner
		}
		a := -math.Pi/2 + float64(i)*math.Pi/5
		cmd := "L"
		if i == 0 {
			cmd = "M"
		}
		fmt.Fprintf(&b, "%s%.1f %.1f", cmd, cx+r*math.Cos(a), cy+r*math.Sin(a))
	}
	return b.String() + "Z"
}

// pcHang is a cut-paper thing that hangs from a string: len is how far down it hangs, the thing is the shape drawn at the end.
func pcHang(class string, length float64, thing string) string {
	return pcSvgOpen + `class="pc-hang ` + class + `" viewBox="0 0 80 ` + fmt.Sprintf("%.0f", length+80) + `"><path d="M40 0V` + fmt.Sprintf("%.0f", length) + `" stroke="var(--st-ink)" stroke-opacity=".45" stroke-width="2"/>` + thing + `</svg>`
}

// pcSky is the moon and three stars on strings, and the torn cloud behind them.
func pcSky(seed uint32) string {
	moon := fmt.Sprintf(`<defs><mask id="pc-moon-cut"><rect width="80" height="%d" fill="#fff"/><circle cx="56" cy="%d" r="30" fill="#000"/></mask></defs><circle cx="40" cy="%d" r="34" style="fill:var(--st-a3)" mask="url(#pc-moon-cut)"/>`, 260, 112, 120)
	star := func(cy float64, k string) string {
		return `<path d="` + pcStar(40, cy, 24, 10) + `" style="fill:var(--st-` + k + `)"/>`
	}
	var b strings.Builder
	b.WriteString(`<div class="pc-sky" aria-hidden="true">`)
	b.WriteString(pcSvgOpen + `class="pc-cloud" viewBox="0 0 520 220" preserveAspectRatio="none"><path d="M0 220V130C30 98 84 108 112 76C152 28 230 34 252 74C292 44 362 54 384 94C434 72 502 102 520 136V220Z" style="fill:var(--st-surface)" filter="url(#st-torn)"/></svg>`)
	b.WriteString(pcHang("moon", 70+float64(seedPick(seed, "moon", 30)), moon))
	b.WriteString(pcHang("s1", 120, star(144, "a1")))
	b.WriteString(pcHang("s2", 46, star(70, "a3")))
	b.WriteString(pcHang("s3", 160, star(184, "a2")))
	b.WriteString(`</div>`)
	return b.String()
}

// pcBoat is a paper boat: a coral hull, a pale sail and a yellow one.
func pcBoat() string {
	return pcSvgOpen + `class="pc-boat" viewBox="0 0 160 150"><path d="M80 12V94H26Z" style="fill:var(--st-surface)"/><path d="M88 30V94H138Z" style="fill:var(--st-a3)"/><path d="M80 12V94H26Z" style="fill:var(--st-ink)" fill-opacity=".08"/><path d="M80 8V98" stroke="var(--st-ink)" stroke-width="3" stroke-linecap="round"/><path d="M8 98H152L130 134H30Z" style="fill:var(--st-a1)"/><path d="M14 112H146L141 120H19Z" style="fill:var(--st-coral-deep)"/></svg>`
}

// pcSea is three layers of paper waves, back to front, with the boat on the middle one.
func pcSea() string {
	wave := func(class, col, d string) string {
		return pcSvgOpen + `class="pc-wave ` + class + `" viewBox="0 0 1440 200" preserveAspectRatio="none"><path d="` + d + `" style="fill:var(--st-` + col + `)" filter="url(#st-torn)"/></svg>`
	}
	return `<div class="pc-sea" aria-hidden="true">` +
		wave("w1", "teal-mid", "M0 80C160 30 330 30 520 70S880 120 1080 70S1330 30 1440 60V200H0Z") +
		wave("w2", "a2", "M0 70C200 120 380 120 600 70S1000 20 1200 70S1380 100 1440 80V200H0Z") +
		pcBoat() +
		wave("w3", "teal-deep", "M0 90C180 50 380 50 560 90S940 130 1140 90S1340 60 1440 80V200H0Z") +
		`</div>`
}

// pcAccent is the headline with its last word in the deep coral: one word, and only when the headline has more than one.
func pcAccent(headline string) string {
	f := strings.Fields(headline)
	if len(f) < 2 {
		return esc(headline)
	}
	return esc(strings.Join(f[:len(f)-1], " ")) + ` <span class="pc-hl">` + esc(f[len(f)-1]) + `</span>`
}

func pcLandingHero(c *mockCtx) string {
	s := c.scr
	return `<header class="pc-hero" data-k="hero">` + pcSky(brandSeed(c.spec.Brand)) + `<div class="pc-copy"><h1 class="display">` + pcAccent(s.Headline) + `</h1>` + pText(s.Tagline, "lede") + c.ctaButton("lg") + `</div>` + pcSea() + `</header>`
}

func pcShopHero(c *mockCtx) string {
	s := c.scr
	link := ""
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			link = c.screenLink("pc-go", cart, esc(s.Cta))
		} else {
			link = `<span class="pc-go">` + esc(s.Cta) + `</span>`
		}
	}
	return `<header class="pc-hero sm" data-k="header">` + pcSky(brandSeed(c.spec.Brand)) + `<div class="pc-copy"><h1>` + pcAccent(s.Headline) + `</h1>` + pText(s.Tagline, "sub") + link + `</div>` + pcSea() + `</header>`
}

func pcCountdownHero(c *mockCtx) string {
	s := c.scr
	t := c.countdownTarget()
	var b strings.Builder
	b.WriteString(`<header class="pc-hero cdh" data-k="hero">` + pcSky(brandSeed(c.spec.Brand)) + `<div class="pc-copy">`)
	if s.Eyebrow != "" {
		b.WriteString(`<p class="lbl pc-tag">` + esc(s.Eyebrow) + `</p>`)
	}
	b.WriteString(`<h1 class="display plain">` + pcAccent(s.Headline) + `</h1><p class="cd-date"><span class="pc-date">` + esc(t.Format("2 January 2006")) + `</span>`)
	where := place(s.Tagline)
	if where {
		b.WriteString(`<em>` + esc(s.Tagline) + `</em>`)
	}
	b.WriteString(`</p>`)
	if s.Tagline != "" && !where {
		b.WriteString(pText(s.Tagline, "lede"))
	}
	b.WriteString(`</div><div class="pc-tiles">` + c.cdClock(c.cdLook(), t) + `</div>` + pcSea() + `</header>`)
	return b.String()
}

func pcBlogHero(c *mockCtx) string {
	s := c.scr
	cta := ""
	if len(s.Items) < 3 && s.Cta != "" {
		cta = `<div class="acts-row"><button type="button" class="btn ghost chip">` + esc(s.Cta) + `</button></div>`
	}
	return `<header class="pc-hero sm" data-k="header">` + pcSky(brandSeed(c.spec.Brand)) + `<div class="pc-copy"><h1>` + pcAccent(s.Headline) + `</h1>` + pText(s.Tagline, "lede") + cta + `</div>` + pcSea() + `</header>`
}

func pcPortfolioHero(c *mockCtx) string {
	s := c.scr
	return `<header class="pc-hero sm" data-k="header">` + pcSky(brandSeed(c.spec.Brand)) + `<div class="pc-copy"><h1 class="display">` + pcAccent(s.Headline) + `</h1>` + pText(s.Tagline, "cnt") + ghostIf(s.Cta) + `</div>` + pcSea() + `</header>`
}

// ---------- the skin ----------

// pcTear is the torn edge of a sheet as a mask image: a strip 1440 by 48 that is solid on one side of a ragged line. The line is a slow
// wander (anchors every 120 units, joined smoothly) with a fine jitter on top, all chosen from the seed and the label, so a project always
// tears its paper the same way and each sheet tears differently. top is the edge along the top of a sheet; false is the one along its foot.
func pcTear(seed uint32, label string, top bool) string {
	var anchors [14]float64
	for k := range anchors {
		anchors[k] = seedFloat(seed, fmt.Sprintf("%sa%d", label, k), 0, 1)
	}
	var d strings.Builder
	for i := 0; i <= 96; i++ {
		x := float64(i) * 15
		k := int(x / 120)
		f := (x - float64(k)*120) / 120
		f = f * f * (3 - 2*f)
		lo := anchors[k] + (anchors[k+1]-anchors[k])*f
		hi := seedFloat(seed, fmt.Sprintf("%sj%d", label, i), 0, 1)
		y := 8 + 18*lo + 7*hi
		if !top {
			y = 48 - y
		}
		if i == 0 {
			fmt.Fprintf(&d, "M0 %.1fL0 %.1f", map[bool]float64{true: 48, false: 0}[top], y)
		}
		fmt.Fprintf(&d, "L%.0f %.1f", x, y)
	}
	fmt.Fprintf(&d, "L1440 %.0fZ", map[bool]float64{true: 48, false: 0}[top])
	return dataURI(`<svg xmlns='http://www.w3.org/2000/svg' width='1440' height='48' viewBox='0 0 1440 48' preserveAspectRatio='none'><path d='` + d.String() + `' fill='black'/></svg>`)
}

// pcSheet is the rules that make a section a sheet of paper: its colour is a layer behind it, masked to a torn top and a torn foot, with a
// second layer of ink behind that, a few pixels higher, for the shadow the sheet casts on the one above. bleed runs the layers to the
// edges of the screen from inside a narrower column. col is the token the sheet is filled with.
func pcSheet(seed uint32, selector, col string, bleed bool) string {
	edge := "0"
	if bleed {
		edge = "calc(50% - 50vw)"
	}
	mask := pcTear(seed, selector, true) + ` top/100% 3rem no-repeat,` + pcTear(seed, selector, false) + ` bottom/100% 3rem no-repeat,linear-gradient(#000,#000) 0 2.5rem/100% calc(100% - 5rem) no-repeat`
	return selector + `{position:relative;isolation:isolate}` + "\n" +
		selector + `::before,` + selector + `::after{content:"";position:absolute;z-index:-1;top:0;bottom:0;left:` + edge + `;right:` + edge + `;-webkit-mask:` + mask + `;mask:` + mask + `}` + "\n" +
		selector + `::before{background:var(` + col + `)}` + "\n" +
		selector + `::after{z-index:-2;background:var(--st-ink);opacity:.24;transform:translateY(-5px)}` + "\n"
}

const pcBaseCSS = `
@st{--wide:69.5rem;--pc-sh:0 2px 0 color-mix(in oklab,var(--st-ink) 10%,transparent),0 10px 22px color-mix(in oklab,var(--st-ink) 26%,transparent);--pc-sh-sm:0 1px 0 color-mix(in oklab,var(--st-ink) 10%,transparent),0 6px 14px color-mix(in oklab,var(--st-ink) 22%,transparent);--pc-btn:0 5px 0 var(--st-coral-deep),0 12px 18px -6px color-mix(in oklab,var(--st-ink) 40%,transparent);--font:{{ROUND}};--ui:var(--font);--r:16px;--r-sm:10px;--on-p:var(--st-ink);--field:var(--st-surface);--glass:transparent;color-scheme:light;font-weight:500;background:var(--st-bg)}
@st::after{content:"";position:fixed;inset:0;z-index:2;pointer-events:none;background:{{GRAIN}};mix-blend-mode:multiply;opacity:.12}
@a{background:transparent}
@a a:focus-visible,@a button:focus-visible,@a summary:focus-visible{outline:4px solid var(--st-ink);outline-offset:4px;border-radius:12px}
@a h1,@a h2,@a h3{font-family:{{SERIF}};font-weight:600;letter-spacing:-.015em;color:var(--st-ink)}
@a .btn{min-height:3.5rem;height:auto;padding:0 2rem;border:0;border-radius:999px;background:var(--st-action);color:var(--st-on-action);box-shadow:var(--pc-btn);font:700 1.0625rem/1.1 {{ROUND}};letter-spacing:0;white-space:normal;text-align:center;transition:transform .12s,box-shadow .12s}
@a .btn:hover{filter:none;transform:translateY(2px);box-shadow:0 3px 0 var(--st-coral-deep),0 8px 14px -6px color-mix(in oklab,var(--st-ink) 40%,transparent)}
@a .btn:active{transform:translateY(5px);box-shadow:0 0 0 var(--st-coral-deep)}
@a .btn.ghost{min-height:2.75rem;padding:0 1.25rem;background:var(--st-surface);color:var(--st-ink);box-shadow:var(--pc-sh-sm);font-size:1rem}
@a .btn.ghost:hover{background:var(--st-a3);transform:translateY(1px)}
@a .link{color:var(--st-ink);font-weight:700;text-decoration:underline;text-decoration-thickness:2px;text-underline-offset:4px}
@a .lede,@a .sub{color:var(--st-ink);font-weight:500}
@a .eyb,@a .lbl{color:var(--st-muted);font-weight:700}
@a .price{font-family:{{SERIF}};font-weight:600;font-variant-numeric:tabular-nums}
@a .tb{position:static;display:flex;flex-wrap:wrap;align-items:center;height:auto;min-height:0;padding:1.25rem max(var(--gutter),calc(50% - 34.75rem));overflow:visible;mask:none;animation:none;background:transparent;border-bottom:0;gap:.75rem 1rem}
@a .tb nav{display:flex;flex:0 1 auto;flex-wrap:wrap;gap:.5rem;align-items:center;min-width:0;max-width:100%}
@a .tb nav a{display:inline-flex;align-items:center;height:auto;padding:.5rem 1.125rem;border-radius:999px;background:var(--st-surface);box-shadow:var(--pc-sh-sm);color:var(--st-ink);font-weight:700;font-size:1rem;line-height:1.2;white-space:normal;text-align:center}
@a .tb nav a:hover{background:var(--st-a1)}
@a .tb nav a.on{background:var(--st-a3);box-shadow:0 3px 0 color-mix(in oklab,var(--st-a3) 55%,var(--st-ink)),0 8px 14px -6px color-mix(in oklab,var(--st-ink) 30%,transparent)}
@a .tb nav a.on::after{display:none}
@a .brand{max-width:100%;min-width:0;gap:0;padding:0;border:0;background:none;color:var(--st-ink);box-shadow:none;font:700 1.5rem/1 {{SERIF}};letter-spacing:-.01em}
@a .brand i{display:none}
@a .brand span,@a .tb .brand span{white-space:normal;font:700 1.5rem/1 {{SERIF}};letter-spacing:-.01em;text-transform:none;overflow-wrap:break-word}
@a .brand span::before{content:"";display:inline-block;width:1.25rem;height:1.25rem;margin-right:.5rem;border-radius:50%;background:var(--st-a3);vertical-align:-.2em;box-shadow:inset -.3rem -.1rem 0 -.05rem color-mix(in oklab,var(--st-a3) 70%,var(--st-ink))}
@a .pc-hl{color:var(--st-ink);background:linear-gradient(transparent 58%,var(--st-a1) 58% 94%,transparent 94%);box-decoration-break:clone;-webkit-box-decoration-break:clone}
@a .pc-hero{position:relative;isolation:isolate;overflow:hidden;display:flex;flex-direction:column;justify-content:flex-start;width:100vw;max-width:none;margin-left:calc(50% - 50vw);min-height:clamp(34rem,calc(100svh - 5.5rem),50rem);padding:clamp(2rem,7vh,4.5rem) max(var(--gutter),calc(50% - 34.75rem)) clamp(9rem,26vh,15rem);background:var(--st-sky);--pc-sea:clamp(9rem,26vh,15rem)}
@a .pc-hero.sm{min-height:0;--pc-sea:6rem;padding-bottom:calc(var(--pc-sea) + 1.5rem);padding-top:2rem}
@a .pc-copy{position:relative;z-index:3;display:flex;flex-direction:column;align-items:flex-start;max-width:40rem;min-width:0}
@a .pc-hero h1{max-width:10em;margin:0;font:600 clamp(2.75rem,6.6vw,5.5rem)/1 {{SERIF}};letter-spacing:-.025em;text-wrap:balance;overflow-wrap:anywhere}
@a .pc-hero.sm h1{font-size:clamp(2.25rem,5vw,3.75rem)}
@a .pc-hero .lede,@a .pc-hero .sub,@a .pc-hero .cnt{margin:1.25rem 0 0;max-width:32rem;font:500 1.25rem/1.5 {{ROUND}};color:var(--st-ink)}
@a .pc-hero .btn,@a .pc-hero .acts-row{margin-top:1.75rem}
@a .pc-sky{position:absolute;inset:0;z-index:0;pointer-events:none}
@a .pc-cloud{position:absolute;right:max(1rem,calc(50% - 34.75rem));top:42%;width:min(46%,34rem);height:auto;aspect-ratio:520/220;max-width:none;overflow:visible;filter:drop-shadow(0 6px 8px color-mix(in oklab,var(--st-ink) 20%,transparent))}
@a .pc-hang{position:absolute;top:0;height:auto;max-width:none;overflow:visible}
@a .pc-hang.moon{right:calc(max(1rem,calc(50% - 34.75rem)) + 14%);width:clamp(4.5rem,8vw,7rem)}
@a .pc-hang.s1{right:calc(max(1rem,calc(50% - 34.75rem)) + 3%);width:clamp(2.5rem,4.2vw,3.75rem)}
@a .pc-hang.s2{right:calc(max(1rem,calc(50% - 34.75rem)) + 30%);width:clamp(2rem,3.4vw,3rem)}
@a .pc-hang.s3{right:calc(max(1rem,calc(50% - 34.75rem)) + 24%);width:clamp(2rem,3.2vw,3rem);top:5rem}
@a .pc-sea{position:absolute;left:0;right:0;bottom:0;z-index:2;height:var(--pc-sea);pointer-events:none}
@a .pc-wave{position:absolute;left:0;width:100%;height:68%;max-width:none;overflow:visible}
@a .pc-wave.w1{bottom:32%}
@a .pc-wave.w2{bottom:16%}
@a .pc-wave.w3{bottom:0}
@a .pc-boat{position:absolute;right:20%;bottom:34%;width:clamp(5.5rem,11vw,10rem);height:auto;max-width:none;overflow:visible;z-index:0;filter:drop-shadow(0 5px 5px color-mix(in oklab,var(--st-ink) 25%,transparent))}
@media(prefers-reduced-motion:no-preference){@st .pc-boat{animation:pc-bob 6s ease-in-out infinite alternate}@st .pc-hang.s1{animation:pc-sway 7s ease-in-out infinite alternate}@st .pc-hang.s2{animation:pc-sway 9s ease-in-out 1s infinite alternate}@st .pc-hang.s3{animation:pc-sway 11s ease-in-out 2s infinite alternate}@keyframes pc-bob{from{transform:translateY(0)}to{transform:translateY(7px)}}@keyframes pc-sway{from{transform:translateY(-4px)}to{transform:translateY(6px)}}}
@media(max-width:56rem){@st .app .pc-cloud{display:none}@st .app .pc-hang.s2,@st .app .pc-hang.s3{display:none}}
@media(max-width:40rem){@st .app .pc-hero{--pc-sea:clamp(8rem,20vh,11rem);padding-top:1.25rem;padding-bottom:calc(var(--pc-sea) + 3rem);min-height:clamp(32rem,calc(100svh - 5rem),44rem)}@st .app .pc-hero.sm{--pc-sea:5rem;min-height:0}@st .app .pc-hero .lede,@st .app .pc-hero .sub,@st .app .pc-hero .cnt{font-size:1.0625rem}@st .app .pc-hang.moon{right:1rem;width:3.75rem}@st .app .pc-hang.s1{right:5.5rem;width:2.25rem}@st .app .pc-boat{right:8%;width:5.5rem}}
`

const pcLandingCSS = `
@a .lp-tb{justify-content:space-between;position:relative;z-index:4;height:5rem;padding-block:0}
@a .lp-tb nav{margin-left:auto;margin-inline:auto 0}
@a .lp-tb .tbr{display:none}
@media(max-width:40rem){@st .app .lp-tb nav{display:none}@st .app .lp-tb .tbr{display:block;margin-left:auto}@st .app .lp-tb .lp-next{display:inline-flex;min-height:0;padding:.5rem 1.125rem;border-radius:999px;background:var(--st-a3);box-shadow:var(--pc-sh-sm);color:var(--st-ink);font-weight:700;text-decoration:none}}
@a .lp-mn{padding-top:0}
@a .lp-mn:has(.pc-hero){margin-top:-5rem}
@a .lp .pc-hero{padding-top:calc(5rem + clamp(2rem,7vh,4.5rem))}
@a .lp>*+*{margin-top:4rem}
@a .lp>.pc-hero+*{margin-top:-1.5rem}
@a .points{padding-block:5rem}
@a .plans{padding-block:5rem}
@a .points,@a .plans{gap:1.75rem}
@a .pt:nth-child(n){display:flex;flex-direction:column;align-items:flex-start;gap:.5rem;min-height:0;padding:1.5rem;border-radius:18px 22px 16px 24px;background:var(--st-surface);box-shadow:var(--pc-sh);cursor:default}
@a .pt .idx{display:block;flex:none;width:3rem;height:3rem;margin-bottom:.75rem;font-size:0;color:transparent;background:var(--st-a3);clip-path:{{STAR}}}
@a .pt:nth-child(2) .idx{background:var(--st-a2)}
@a .pt:nth-child(3) .idx{background:var(--st-a1)}
@a .pt h3{font:600 1.5rem/1.1 {{SERIF}}}
@a .pt p{margin:0;color:var(--st-muted);font-size:1.0625rem}
@a .plan{display:flex;flex-direction:column;align-items:flex-start;gap:.75rem;min-height:0;padding:1.75rem;border-radius:18px 22px 16px 24px;background:var(--st-surface);box-shadow:var(--pc-sh);cursor:default}
@a .plan:nth-child(n){background:var(--st-surface)}
@a .plan:nth-child(2){background:var(--st-night);color:var(--st-on-night);transform:translateY(-.5rem)}
@a .plan:nth-child(2) :is(h3,.price,.per,p){color:var(--st-on-night)}
@a .plan h3{font:600 1.5rem/1.1 {{SERIF}}}
@a .plan .price{font-size:3.5rem;line-height:1;letter-spacing:-.03em}
@a .plan .per{display:inline;color:var(--st-ink);font:700 1rem {{ROUND}}}
@a .plan p{margin:0;color:var(--st-ink)}
@a .plan .btn.ghost,@a .lp-head .btn{margin-top:1rem;font:700 1rem/1.1 {{ROUND}}}
@a .plan:nth-child(2) .btn.ghost{background:var(--st-a1)}
@a .lp-fw{padding-top:4rem}
@a .lp-end{display:grid;grid-template-columns:minmax(0,3fr) minmax(0,2fr);gap:1.75rem}
@a .lp-el,@a .lp-er{display:flex;flex-direction:column;gap:1.75rem}
@a .lp-big{flex:1;padding:2.25rem;border-radius:22px;background:var(--st-surface);box-shadow:var(--pc-sh)}
@a .lp-big h2{max-width:12em;font:600 clamp(2rem,4.4vw,3.25rem)/1.03 {{SERIF}};letter-spacing:-.02em;color:var(--st-ink)}
@a .lp-cta{display:flex;align-items:center;padding:0;border:0;background:none}
@a .lp-cta .lpb{min-height:3.5rem;padding:0 2rem;border:0;border-radius:999px;background:var(--st-action);color:var(--st-on-action);box-shadow:var(--pc-btn);font:700 1.0625rem/1.1 {{ROUND}}}
@a .lp-cta .lpb::after,@a .lp-cta .ic{display:none}
@a .lp-art{position:relative;flex:1;min-height:9rem;overflow:hidden;border-radius:22px;background:var(--st-a2);box-shadow:var(--pc-sh)}
@a .lp-art svg{display:none}
@a .lp-art::before{content:"";position:absolute;right:14%;top:16%;width:4rem;height:4rem;border-radius:50%;background:var(--st-a3)}
@a .lp-art::after{content:"";position:absolute;left:-10%;right:-10%;bottom:-45%;height:85%;border-radius:50%;background:var(--st-teal-deep)}
@a .lp-links{display:flex;flex-direction:column;align-items:flex-start;gap:1rem;padding:1.25rem 1.5rem;border-radius:22px;background:var(--st-surface);box-shadow:var(--pc-sh)}
@a .lp-foot nav a{display:inline-flex;padding:.375rem .875rem;border-radius:999px;background:var(--st-bg);color:var(--st-ink);font-weight:700;font-size:.9375rem}
@a .lp-foot nav a.on{background:var(--st-a3)}
@a .lp-foot>.lp-links{flex-direction:row;align-items:center;justify-content:space-between}
@a .lp-fine{color:var(--st-ink);font-weight:700}
@container (max-width:56rem){@st .app .lp-end{grid-template-columns:minmax(0,1fr)}}

@a .lp-fw .lp-fine{color:var(--st-on-night)}
`

const pcShopCSS = `
@s .ann{min-height:0;padding:.5rem var(--gutter);background:var(--st-night);color:var(--st-on-night);font:700 .9375rem/1.2 {{ROUND}};letter-spacing:0}
@s .sh{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 1rem;width:calc(100% - 2 * var(--gutter));max-width:69.5rem;min-height:0;padding:1.125rem 0;border:0;position:relative;z-index:4}
@s .wm{justify-self:auto;padding:0;font:700 1.5rem/1 {{SERIF}};letter-spacing:-.01em;text-align:left;color:var(--st-ink)}
@s .sh nav{display:flex;flex:1;flex-wrap:wrap;gap:.5rem;justify-content:flex-end;max-width:none;padding:0;overflow:visible;mask:none;animation:none}
@s .sh nav a{padding:.5rem 1.125rem;border-radius:999px;background:var(--st-surface);box-shadow:var(--pc-sh-sm);font-weight:700;font-size:1rem;line-height:1.2;text-decoration:none}
@s .sh nav a:hover{background:var(--st-a1)}
@s .sh nav a[aria-current]{background:var(--st-a3)}
@s .sh .srch{display:none}
@s .tools{gap:.5rem;margin-left:0}
@s .cartl{gap:.5rem;padding:.5rem 1.125rem;border-radius:999px;background:var(--st-a1);box-shadow:var(--pc-sh-sm);font-weight:700;font-size:1rem;line-height:1.2;text-decoration:none}
@s .bag b{position:static;min-width:1.5rem;height:1.5rem;background:var(--st-surface);color:var(--st-ink);font-weight:800}
@s .bag{width:auto;height:auto;display:inline-flex;gap:.375rem;align-items:center}
@s .sx{width:calc(100% - 2 * var(--gutter));max-width:69.5rem;margin-inline:auto}
@s .pc-go{display:inline-flex;align-items:center;justify-content:center;min-height:3.5rem;margin-top:1.75rem;padding:0 2rem;border-radius:999px;background:var(--st-a1);color:var(--st-ink);box-shadow:var(--pc-btn);font:700 1.0625rem/1.1 {{ROUND}};text-decoration:none;transition:transform .12s,box-shadow .12s}
@s a.pc-go:hover{transform:translateY(2px);box-shadow:0 3px 0 var(--st-coral-deep)}
@s .pc-hero{margin-left:calc(50% - 50vw)}
@s .tbar{min-height:0;margin:2.5rem 0 1.5rem;gap:.75rem 1.25rem}
@s .tbar .tf{padding:.375rem 1rem;border-radius:999px;background:var(--st-surface);box-shadow:var(--pc-sh-sm);font-weight:700}
@s .tbar .lb,@s .tbar .cnt{color:var(--st-ink);font-weight:700}
@s .tbar .cv svg{width:.875rem;height:.875rem}
@s .shelf{gap:1.75rem}
@s .product{display:flex;flex-direction:column;gap:0;grid-row:auto;padding:.75rem .75rem 1.25rem;overflow:hidden;border:0;border-radius:20px 24px 18px 26px;background:var(--st-surface);box-shadow:var(--pc-sh);cursor:default}
@s .product>.plate{margin:0;aspect-ratio:4/3;border-radius:14px;background:var(--st-a1)}
@s .product:nth-child(3n+2)>.plate{background:var(--st-a2)}
@s .product:nth-child(3n+3)>.plate{background:var(--st-a3)}
@s .plate.pa svg{inset:8%;width:84%;height:84%;--m0:var(--st-surface)!important;--m1:var(--st-surface)!important;--m2:var(--st-surface)!important;--m3:var(--st-ink)!important;--m4:var(--st-surface)!important;--m5:var(--st-surface)!important;--m6:var(--st-coral-deep)!important;--g0:var(--st-coral-deep)!important;--g1:var(--st-coral-deep)!important;--g2:var(--st-coral-deep)!important;--g3:var(--st-surface)!important}
@s .plate.pa svg ellipse[cy="89"],@s .plate.pa svg ellipse[style*="fill:var(--m3)"]{display:none}
@s .product>*{align-self:stretch;justify-self:stretch}
@s .product>h3{margin:1rem .5rem 0;font:600 1.375rem/1.1 {{SERIF}}}
@s .product>.t{margin:.5rem .5rem 0;color:var(--st-muted);font-size:1rem}
@s .product>.cost{margin:.75rem .5rem 0;font-size:1.5rem}
@s .product>footer{margin:auto .5rem 0;padding-top:.75rem}
@s .product>footer .btn{width:auto}
@s .product>footer .btn.ghost{min-height:2.5rem;background:var(--st-a1);font-size:.9375rem;font-weight:700}
@s .product>footer .btn.ghost:hover{background:var(--st-a3)}
@s .badge{top:1.25rem;left:1.25rem;bottom:auto;padding:.25rem .75rem;border-radius:999px;background:var(--st-a3);color:var(--st-ink);font-weight:700;box-shadow:var(--pc-sh-sm)}
@s .cost .price{font-size:1.5rem}
@s .cost .per{font-size:.875rem;font-weight:700;color:var(--st-ink)}
@s .cost .was{color:var(--st-muted)}
@s .sf{width:100%;max-width:none;margin:5rem 0 0;padding:4.5rem var(--gutter) 1.25rem;border:0;background:transparent;color:var(--st-on-night);position:relative;isolation:isolate}
@s .fg{max-width:69.5rem;padding:2.5rem 0;border:0}
@s .fh{font:600 1.375rem/1.1 {{SERIF}};color:var(--st-on-night)}
@s .sf :is(.fc,.fs,.fsub,a,p,span,li){color:var(--st-on-night)}
@s .fs{max-width:69.5rem;border-top:1px solid color-mix(in oklab,var(--st-on-night) 30%,transparent)}
@s .nlf{border:0;border-radius:999px;background:var(--st-surface)}
@s .sf .nlf *{color:var(--st-ink)}
@s .pdx{max-width:none;padding-top:2.5rem;gap:2.5rem}
@s .gal .plate.pa{border-radius:22px;background:var(--st-a1);box-shadow:var(--pc-sh)}
@s .gal .plate.pa:nth-child(3n+2){background:var(--st-a2)}
@s .gal .plate.pa:nth-child(3n+3){background:var(--st-a3)}
@s .info h1,@s .info .cost{color:var(--st-ink)}
@s .info h1{font:600 clamp(2.5rem,5vw,3.75rem)/1 {{SERIF}};letter-spacing:-.02em}
@s .info .eyb{display:inline-block;align-self:flex-start;padding:.25rem .875rem;border-radius:999px;background:var(--st-a3);color:var(--st-ink);font-size:.875rem;font-weight:700;letter-spacing:0;text-transform:none}
@s .pdx .cost{font-size:2rem}
@s .price.big{font-size:3rem;line-height:1}
@s .opt .lbl,@s .ql{color:var(--st-ink);font-weight:700}
@s .pill span{min-height:2.75rem;padding:0 1.125rem;border-radius:999px;background:var(--st-surface);box-shadow:var(--pc-sh-sm);font-weight:700}
@s .pill:has(input:checked) span{background:var(--st-a3);color:var(--st-ink)}
@s .pill:has(input:focus-visible) span{outline:4px solid var(--st-ink);outline-offset:3px}
@s .qty{border:0;border-radius:999px;background:var(--st-surface);box-shadow:var(--pc-sh-sm);font-weight:700;min-height:3.5rem}
@s .buyrow{gap:1rem}
@s .buyrow .btn{min-height:3.5rem;border-radius:999px}
@s .buyrow .btn.ghost{background:var(--st-surface);font-weight:700}
@s .accs{border-top:0;display:flex;flex-direction:column;gap:.75rem}
@s .acc{border:0;border-radius:16px;background:var(--st-surface);box-shadow:var(--pc-sh-sm)}
@s .acc summary{padding:.875rem 1.125rem;font-weight:700}
@s .acc p{padding:0 1rem 1rem calc(1rem + 1.25rem + .75rem);color:var(--st-ink)}
@s .rel{max-width:69.5rem}
@s .rel h2{font:600 clamp(2rem,4.4vw,3rem)/1.05 {{SERIF}};margin-bottom:1.75rem}
@s .rcs{gap:1.5rem}
@s .rc{padding:.5rem .5rem 1rem;overflow:hidden;border-radius:18px;background:var(--st-surface);box-shadow:var(--pc-sh)}
@s .rc .plate{border-radius:12px;background:var(--st-a1)}
@s .rc:nth-child(2n) .plate{background:var(--st-a2)}
@s .rc h3,@s .rc .cost{margin-inline:.5rem}
@s .rc h3{margin-top:.75rem;font:600 1.125rem/1.15 {{SERIF}}}
@s .cartpg .sp{padding:2rem 0 1.5rem;gap:1rem 2rem}
@s .cartpg .sp h1{font:600 clamp(2.5rem,6vw,4.5rem)/1 {{SERIF}}}
@s .sp .link{display:inline-flex;padding:.5rem 1.125rem;border-radius:999px;background:var(--st-surface);font-weight:700;text-decoration:none;box-shadow:var(--pc-sh-sm)}
@s .th{border-bottom:2px solid var(--st-ink);color:var(--st-ink);font-weight:700;letter-spacing:.02em}
@s .lines{display:flex;flex-direction:column;gap:1.25rem;margin-top:0}
@s .line{padding:1rem;border-radius:18px;background:var(--st-surface);box-shadow:var(--pc-sh)}
@s .line .plate{border-radius:12px;background:var(--st-a1)}
@s .line:nth-child(2n) .plate{background:var(--st-a2)}
@s .line .rt b{font:600 1.25rem/1.15 {{SERIF}}}
@s .line .lu,@s .line .lu .price{color:var(--st-muted)}
@s .lq{min-height:2.75rem;border:0;border-radius:999px;background:var(--st-surface);box-shadow:var(--pc-sh-sm);font-weight:700}
@s .rm{border:0;border-radius:50%;background:var(--st-surface);box-shadow:var(--pc-sh-sm);color:var(--st-ink)}
@s .sumpanel{position:static;width:min(100%,24rem);justify-self:end;align-self:end;gap:1rem;padding:1.5rem;border-radius:22px;background:var(--st-a1);box-shadow:var(--pc-sh);text-align:left}
@s .sumtot{justify-content:space-between}
@s .sumtot span,@s .sumtot b{font:600 1.5rem/1.1 {{SERIF}}}
@s .note{color:var(--st-ink);font-weight:600;font-size:.875rem}
@s .sumpanel .btn{width:100%;min-height:3.5rem}
@media(max-width:40rem){@st .app.shop[data-flavour] .sh{display:flex;flex-wrap:nowrap}@st .app.shop[data-flavour] .sh .bg{display:none}@st .app.shop[data-flavour] .sh nav{display:none}@st .app.shop[data-flavour] .wm{font-size:1.25rem}}
`

const pcCountdownCSS = `
@c{--cd-pad:var(--gutter);background:transparent}
@c .cd-ebar,@c .cd-ch,@c .cd-sign{width:calc(100% - 2 * var(--gutter));max-width:69.5rem;margin-inline:auto;padding-inline:0}
@c .cd-ebar{position:relative;z-index:4;display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 1rem;padding-block:1.125rem;border:0;background:transparent}
@c .cd-mono{padding:0;border:0;background:none;color:var(--st-ink)}
@c .cd-mono svg{display:none}
@c .cd-mono span{color:var(--st-ink);font:700 1.5rem/1 {{SERIF}};letter-spacing:-.01em;text-transform:none}
@c .cd-elinks{display:flex;flex-wrap:wrap;gap:.5rem;margin-left:auto}
@c .cd-elinks a{padding:.5rem 1.125rem;border-radius:999px;background:var(--st-surface);box-shadow:var(--pc-sh-sm);color:var(--st-ink);font:700 1rem/1.2 {{ROUND}};letter-spacing:0;text-transform:none}
@c .cd-elinks a.on,@c .cd-elinks a[aria-current]{background:var(--st-a3)}
@c .cd-ebar .btn{min-height:2.75rem;padding:0 1.25rem;font:700 1rem/1.1 {{ROUND}}}
@c .cd-dots{display:none}
@c .pc-hero.cdh{min-height:clamp(36rem,calc(100svh - 5.5rem),50rem)}
@c .pc-tag{display:inline-block;margin:0 0 1rem;padding:.375rem 1rem;border-radius:999px;background:var(--st-surface);box-shadow:var(--pc-sh-sm);color:var(--st-ink);font:700 1rem/1.2 {{ROUND}};letter-spacing:0;text-transform:none}
@c .pc-hero h1.display.plain{max-width:10em;font:600 clamp(2.5rem,6.2vw,5rem)/1 {{SERIF}}}
@c .cd-date{margin:1.25rem 0 0;gap:.75rem 1rem;font:700 1.125rem/1.3 {{ROUND}};color:var(--st-ink)}
@c .pc-date{display:inline-block;padding:.25rem 1rem;border-radius:999px;background:var(--st-a3);box-shadow:var(--pc-sh-sm);font:700 1.125rem/1.2 {{ROUND}}}
@c .cd-date em{font-style:normal;font-weight:700}
@c .pc-hero .lede{margin-top:1rem;font-style:normal}
@c .pc-tiles{position:relative;z-index:3;width:100%;max-width:40rem;margin-top:1.5rem}
@c .clk{gap:.5rem;align-items:stretch}
@c .clock{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:.875rem;max-width:none;padding:0;border:0}
@c .clock>div{display:flex;flex-direction:column;align-items:center;justify-content:center;gap:.125rem;min-height:6.25rem;padding:.75rem .5rem;border-radius:18px 22px 16px 24px;background:var(--st-surface);box-shadow:var(--pc-sh);color:var(--st-ink)}
@c .clock>div:nth-child(4){background:var(--st-night);color:var(--st-on-night)}
@c .clock>div::before{display:none}
@c .clock b{font:600 clamp(2rem,4.6vw,3.25rem)/1 {{SERIF}};letter-spacing:-.02em;font-variant-numeric:tabular-nums;color:inherit}
@c .clock span{margin:0;color:inherit;font:700 .9375rem/1 {{ROUND}};letter-spacing:0;text-transform:none}
@c .when{color:var(--st-ink);font:700 .9375rem/1.3 {{ROUND}};font-style:normal;text-align:left}
@c .cd-ch{display:grid;grid-template-columns:minmax(0,15rem) minmax(0,1fr);gap:2rem 3rem;padding-block:4rem 0;border:0}
@c .cd-side{gap:.75rem}
@c .cd-side .lbl{display:inline-block;padding:.25rem .875rem;border-radius:999px;background:var(--st-a3);color:var(--st-ink);font:700 .875rem/1.2 {{ROUND}};letter-spacing:0;text-transform:none}
@c .cd-side h2,@c h1.cd-t{font:600 clamp(2rem,4.4vw,3.25rem)/1.02 {{SERIF}};letter-spacing:-.02em}
@c .cd-side .lede{font-size:1.125rem;font-style:normal;color:var(--st-ink)}
@c .sched{display:flex;flex-direction:column;gap:1.25rem}
@c .sched .row{display:grid;grid-template-columns:7rem minmax(0,1fr);align-items:center;gap:1rem;padding:1rem 1.25rem;border-radius:18px 22px 16px 24px;background:var(--st-surface);box-shadow:var(--pc-sh);cursor:default}
@c .sched .row:first-child{padding-top:1rem}
@c .sched .row:last-child{padding-bottom:1rem;border-bottom:0}
@c .sched .t{justify-self:start;padding:.375rem .875rem;border-radius:999px;background:var(--st-a1);color:var(--st-ink);font:700 1rem/1 {{ROUND}};letter-spacing:0;text-transform:none}
@c .sched .row:nth-child(3n+2) .t{background:var(--st-a2)}
@c .sched .row:nth-child(3n+3) .t{background:var(--st-a3)}
@c .sched .rt b{font:600 1.375rem/1.15 {{SERIF}}}
@c .sched .rt small{margin-top:.25rem;color:var(--st-muted);font-size:1rem;font-style:normal}
@c .sched .meta{color:var(--st-ink);font:700 .9375rem/1.2 {{ROUND}};letter-spacing:0;text-transform:none}
@c .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
@c .cd-sign{display:flex;flex-direction:column;align-items:center;gap:.75rem;margin-block:4rem 0;padding:2.25rem 1.5rem;border-radius:22px;background:var(--st-a1);box-shadow:var(--pc-sh);text-align:center}
@c .cd-sign svg{display:none}
@c .cd-sign b{font:600 clamp(2rem,4.4vw,3.25rem)/1.03 {{SERIF}};font-style:normal;letter-spacing:-.02em;color:var(--st-ink)}
@c .cd-sign span{color:var(--st-ink);font:700 1rem/1.2 {{ROUND}};letter-spacing:0;text-transform:none}
@c .cd-foot{position:relative;isolation:isolate;width:100%;max-width:none;margin:4rem 0 0;padding:4rem var(--gutter) 1.25rem;background:transparent;color:var(--st-on-night);font:700 1.0625rem/1.2 {{ROUND}};letter-spacing:0;text-transform:none}
@c .cd-choices{gap:1.25rem}
@c .cd-choice{padding:1.25rem;border-radius:18px;background:var(--st-surface);box-shadow:var(--pc-sh)}
@c .cd-choice b{font:600 1.375rem/1.15 {{SERIF}};color:var(--st-ink)}
@c .cd-choice span{color:var(--st-muted)}
@c .cd-choice[aria-pressed=true]{background:var(--st-a3)}
@c .cd-choice[aria-pressed=true] span{color:var(--st-ink)}
@c .fld .lbl{color:var(--st-ink);font:700 1rem/1.2 {{ROUND}};letter-spacing:0;text-transform:none}
@c .inp{min-height:3.25rem;border:0;border-radius:16px;background:var(--st-surface);box-shadow:var(--pc-sh-sm);color:var(--st-ink);font-weight:600}
@c .acts .btn,@c .btn.lg{width:auto;min-height:3.5rem;padding:0 2rem;background:var(--st-action);color:var(--st-on-action);font:700 1.0625rem/1.1 {{ROUND}}}
@container (max-width:40rem){@st .app.cd[data-look] .cd-ebar{flex-wrap:nowrap}@st .app.cd[data-look] .cd-ebar .btn{white-space:nowrap}@st .app.cd[data-look] .cd-elinks{display:none}@st .app.cd[data-look] .cd-mono span{font-size:1.25rem}@st .app.cd[data-look] .clock{gap:.5rem}@st .app.cd[data-look] .clock>div{min-height:5rem;padding:.5rem .25rem;border-radius:14px}@st .app.cd[data-look] .clock span{font-size:.75rem}}
@container (max-width:56rem){@st .app.cd[data-look] .cd-ch{grid-template-columns:minmax(0,1fr);gap:1.5rem;padding-top:3rem}}
@container (max-width:36rem){@st .app.cd[data-look] .sched .row{grid-template-columns:minmax(0,1fr);gap:.5rem}}
`

const pcBlogCSS = `
@st .app:has(.bp) .tb{height:auto;padding:1.25rem max(var(--gutter),calc(50% - 34.75rem));gap:.75rem 1rem;position:relative;z-index:4}
@st .app:has(.bp) .tb .brand span{font:700 1.5rem/1 {{SERIF}};letter-spacing:-.01em;text-transform:none}
@st .app:has(.bp) .tb nav{margin-inline:0 auto}
@st .app:has(.bp) .tb nav a{height:auto;padding:.5rem 1.125rem;font-size:1rem;font-weight:700}
@st .app:has(.bp) .mn{padding:0 var(--gutter) 0}
@st .app .tbi{margin-left:auto}
@st .app .sq{width:2.5rem;height:2.5rem;border:0;border-radius:50%;background:var(--st-surface);color:var(--st-ink);box-shadow:var(--pc-sh-sm)}
@st .app .sq:hover{background:var(--st-a3)}
@b{max-width:69.5rem}
@b>.pc-hero+*{margin-top:2rem}
@b .fr{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.6fr);gap:1.75rem;margin-top:2rem}
@b .fr .pl,@b .cards .pl,@b .ar>.pl,@b .fig .pl{border-radius:22px;box-shadow:var(--pc-sh)}
@b .pl g[filter]{filter:none}
@b .pl [fill^="url(#h"]{display:none}
@b .pl [class^="g"]{stroke:none}
@b .pl .g0,@b .pl .g4,@b .pl .g8{fill:var(--st-a1)}
@b .pl .g1,@b .pl .g5{fill:var(--st-a2)}
@b .pl .g2,@b .pl .g6{fill:var(--st-night)}
@b .pl .g3,@b .pl .g7{fill:var(--st-a3)}
@b .pl [class^="s"]{stroke:none;mix-blend-mode:normal}
@b .pl .s0,@b .pl .s2,@b .pl .s4,@b .pl .s6,@b .pl .s8,@b .pl .s10{fill:var(--st-coral-deep)}
@b .pl .s1,@b .pl .s3,@b .pl .s5,@b .pl .s7,@b .pl .s9{fill:var(--st-surface)}
@b .fr .ft{padding:1.75rem;border-radius:22px;background:var(--st-surface);box-shadow:var(--pc-sh);font-family:var(--font)}
@b .fr h2{max-width:none;font:600 clamp(1.75rem,3vw,2.5rem)/1.05 {{SERIF}};letter-spacing:-.015em}
@b .fr .deck{max-width:none;margin-top:1rem;color:var(--st-ink);font-size:1.125rem}
@b .fr .btn.chip{margin-top:1.5rem;min-height:2.75rem;background:var(--st-a3);font-size:1rem}
@b .mr{display:flex;align-items:center;gap:.75rem;margin-bottom:.75rem;color:var(--st-ink);font:700 .9375rem/1.2 {{ROUND}}}
@b .mr .more{display:none}
@b .pg{padding-top:1.5rem}
@b .cnt2{color:var(--st-ink);font:700 .9375rem {{ROUND}}}
@b .idx{margin-top:4rem}
@b .stat{padding-bottom:1rem;border-bottom:2px solid var(--st-ink);color:var(--st-ink);font:700 1rem/1.2 {{ROUND}};letter-spacing:0;text-transform:none}
@b .stat b{font:600 1.5rem/1 {{SERIF}}}
@b .ctl{min-height:2.5rem;padding:0 1.125rem;border:0;border-radius:999px;background:var(--st-surface);box-shadow:var(--pc-sh-sm);color:var(--st-ink);font:700 .9375rem {{ROUND}}}
@b .ctl.srch{min-width:14rem}
@b .cards{margin-top:2.5rem;gap:1.75rem;align-items:stretch}
@b .story{overflow:hidden;padding:.625rem;border-radius:22px 26px 20px 28px;background:var(--st-surface);box-shadow:var(--pc-sh);cursor:default}
@b .story .pl{order:-1;border:0;border-radius:16px;box-shadow:none}
@b .story .mr{order:0;margin:1rem .5rem 0}
@b .story :is(h2,h3){order:1;max-width:none;margin:.5rem .5rem 0;padding-bottom:1rem;font:600 1.5rem/1.1 {{SERIF}}}
@b .story .deck{order:2;margin:0 .5rem 1rem;color:var(--st-muted)}
@b .bf{position:relative;isolation:isolate;margin:5rem calc(50% - 50vw) 0;padding:4.5rem max(var(--gutter),calc(50vw - 34.75rem)) 1.5rem;border:0;background:transparent;color:var(--st-on-night);font:700 1.0625rem/1.2 {{ROUND}};letter-spacing:0}
@b .bf>span,@b .bf a{color:var(--st-on-night);font-weight:700}
@b .toc{position:static;height:auto;margin:1.5rem 0 2.5rem;padding:.75rem 1.25rem;border-radius:16px;background:var(--st-a3);box-shadow:var(--pc-sh-sm);font:700 1rem {{ROUND}}}
@b .ah{padding-top:1.5rem}
@b .ah h1{font:600 clamp(2.5rem,5.6vw,4.5rem)/1 {{SERIF}};letter-spacing:-.02em}
@b .ah .eyb{display:inline-block;padding:.25rem .875rem;border-radius:999px;background:var(--st-a3);color:var(--st-ink);font:700 .9375rem {{ROUND}};letter-spacing:0;text-transform:none}
@b .ar{gap:2.5rem}
@b .bdy .copy{padding:2rem;border-radius:22px;background:var(--st-surface);box-shadow:var(--pc-sh);font-family:var(--font)}
@b .copy p{font-size:1.125rem;line-height:1.55;color:var(--st-ink)}
@b .copy h2{font:600 clamp(1.75rem,3vw,2.25rem)/1.05 {{SERIF}}}
@b .side{font-family:var(--font)}
@b .side>div{margin-bottom:1rem;padding:.75rem 1rem;border-radius:16px;background:var(--st-surface);box-shadow:var(--pc-sh-sm)}
@b .side dt{font-weight:700;color:var(--st-ink)}
@b .side dd{color:var(--st-ink)}
@b .thr{max-width:none;margin-top:2rem}
@container (max-width:48rem){@st .app .bp .fr{grid-template-columns:minmax(0,1fr)}@st .app .bp .fr .ft{order:2}}
`

const pcPortfolioCSS = `
@p{max-width:69.5rem}
@st .app:has(.pf) .mn{padding:0 var(--gutter)}
@st .app:has(.pf) .tb{position:relative;z-index:4}
@p>.pc-hero+*{margin-top:2rem}
@p .work{gap:1.75rem}
@p .tile{display:flex;flex-direction:column;overflow:hidden;padding:.625rem;border-radius:22px 26px 20px 28px;background:var(--st-surface);box-shadow:var(--pc-sh);transition:transform .12s}
@p .tile:hover{transform:translateY(-3px)}
@p .tile .pl,@p .tile>svg{border-radius:16px}
@p .tile h2{margin:1rem .5rem 0;font:600 1.5rem/1.1 {{SERIF}}}
@p .tile p{margin:.25rem .5rem 0;color:var(--st-muted);font-size:1rem}
@p .tile .stamp{align-self:flex-start;margin:.75rem .5rem 1rem;padding:.25rem .875rem;border-radius:999px;background:var(--st-a3);color:var(--st-ink);font-weight:700;font-size:.875rem}
@p .tile:nth-child(2n) .stamp{background:var(--st-a1)}
@p .wd{position:static;align-self:flex-start;margin:2.5rem 0 0;padding:.5rem 1.125rem;border-radius:999px;background:var(--st-surface);color:var(--st-ink);box-shadow:var(--pc-sh-sm);font-weight:700;transform:none}
@p .wd b{font-weight:800}
@p .pff{position:relative;isolation:isolate;margin:3rem calc(50% - 50vw) 0;padding:4.5rem max(var(--gutter),calc(50vw - 34.75rem)) 1.5rem;background:transparent;color:var(--st-on-night)}
@p .pff .fw text{fill:var(--st-on-night);font-family:{{SERIF}};font-weight:600}
@p .pff .fl,@p .pff .fl span,@p .pff .fl a,@p .pff a{color:var(--st-on-night);font:700 1rem {{ROUND}}}
@p .hero-plate,@p .pair>.pl,@p .pair>svg{overflow:hidden;border-radius:22px;box-shadow:var(--pc-sh)}
@p .facts{gap:1.25rem}
@p .facts>div{padding:1rem 1.25rem;border-radius:16px;background:var(--st-surface);box-shadow:var(--pc-sh-sm)}
@p .facts dt{color:var(--st-ink);font-weight:700}
@p .facts dd{font:600 1.25rem/1.2 {{SERIF}};color:var(--st-ink)}
@p .tags li{padding:.25rem .875rem;border-radius:999px;background:var(--st-a3);color:var(--st-ink);font-weight:700}
@p .pair{gap:1.75rem}
@p .dsc .cnt{color:var(--st-ink)}
`

const pcGameCSS = `
@a .page[data-layout^=game] .ph{padding-bottom:1.25rem}
@a .page[data-layout^=game] .ph h1{font:600 clamp(2rem,4vw,3rem)/1 {{SERIF}};letter-spacing:-.02em}
@a .page[data-layout^=game] .ph .eyb{display:inline-block;padding:.25rem .875rem;border-radius:999px;background:var(--st-a3);color:var(--st-ink);font:700 .9375rem/1.2 {{ROUND}}}
@a .page[data-layout^=game] .ph .sub{color:var(--st-ink);font-size:1.125rem}
@a .bar{height:1.25rem;border-radius:999px;background:var(--st-surface);box-shadow:inset 0 2px 3px color-mix(in oklab,var(--st-ink) 20%,transparent)}
@a .bar i{border-radius:999px;background:var(--st-a1)}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-ink);font-weight:700}
@a .gm .board{gap:.75rem}
@a .cell{border:0;border-radius:16px;background:var(--st-surface);box-shadow:var(--pc-sh-sm);transition:transform .12s,box-shadow .12s}
@a .cell:hover{background:var(--st-a2)}
@a .cell:active{transform:translateY(2px);box-shadow:none}
@a .cell.lit{background:var(--st-a3);box-shadow:var(--pc-sh)}
@a .hud .row,@a .ctl .rows .row{padding:.75rem 1rem;border-radius:16px;background:var(--st-surface);box-shadow:var(--pc-sh-sm)}
@a .ctl .rows{display:flex;flex-direction:column;gap:1rem;border-top:0}
@a .hud .big{font:600 2rem/1 {{SERIF}};color:var(--st-ink)}
@a .rank{color:var(--st-ink);font-weight:700}
@a .gcab{border:0;background:var(--st-surface);box-shadow:var(--pc-sh)}
@a .gbg,@a .ghud,@a .gstage{border-color:transparent;background:var(--st-a2)}
@a .gbar{border:0;background:var(--st-surface)}
@a .gbar i{background:var(--st-a1)}
@a .gtit h1{font:600 2.5rem/1 {{SERIF}}}
`
