package ui

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Naive cartoon, drawn after design/mock-references/art-styles.md section 5 and the Bad Move golden design of the Contra benchmark: a
// warm cream page with faint contour lines, every object in a 3px ink outline, a big flat hill under a sky of cloud blobs and
// round-leaved trees, a small crew of fluffy creatures standing on it, and pills that sit on a hard 5px shadow. The ink is a deep tint
// of the project's own text, the three fills are the project's own hues kept apart; nothing is a gradient and nothing has a soft shadow.

func init() {
	registerStyle(artStyle{
		ID:     "naive-cartoon",
		Tokens: ncTokens,
		CSS:    ncCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   ncLandingHero,
			"shop":      ncShopHero,
			"countdown": ncCountdownHero,
			"blog":      ncBlogHero,
			"portfolio": ncPortfolioHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "the plain flavour a styled page is forced into draws its own chevrons and icons (accordion carets, pager, filter pill, nav glyphs), which the lint counts against a house look drawn in another flavour; the style puts no arrow on a button or a link",
			slopTilt:   "the rotated elements the lint counts are the product, cover and chevron art the shop, blog and portfolio templates draw inline (rotate in their own SVG plates); the style turns nothing, its scenery has no rotation",
			slopCards:  "naive cartoon outlines every object in the same 3px ink: cards, plans, tiles, rows and panels all carry the line and the hard shadow, as the Bad Move reference does",
		},
	})
}

var ncScopes = map[string]string{
	"a": "@st .app",
	"s": "@st .app.shop[data-flavour]",
	"c": "@st .app.cd[data-look]",
	"b": "@st .app .bp",
	"p": "@st .app .pf",
}

var ncScopeRe = regexp.MustCompile(`@([asbcp])([ {,.:\[])`)

func ncCSS(c *mockCtx) string {
	css := ncBaseCSS + ncLandingCSS + ncShopCSS + ncCountdownCSS + ncBlogCSS + ncPortfolioCSS + ncGameCSS
	css = strings.NewReplacer("{{ROUND}}", fontStacks["rounded"], "{{CONTOUR}}", ncContour(c.spec.Brand), "{{TUFTS}}", ncTufts()).Replace(css)
	return ncScopeRe.ReplaceAllStringFunc(css, func(m string) string { return ncScopes[m[1:2]] + m[2:] })
}

// ---------- tokens ----------

func ncClamp(v, lo, hi float64) float64 { return math.Min(math.Max(v, lo), hi) }

func ncHueGap(a, b float64) float64 {
	d := math.Abs(a - b)
	d -= math.Floor(d)
	return math.Min(d, 1-d)
}

func ncTooNear(hues []float64, h float64) bool {
	for _, o := range hues {
		if ncHueGap(h, o) < .1 {
			return true
		}
	}
	return false
}

// ncHues is four hues: the person's three (Primary, Secondary, Accent), a neutral or a repeated one turned away from the first until it
// clashes, and a fourth in the widest gap that is left.
func ncHues(th rolecontext.MockTheme) []float64 {
	chosen := []string{th.Primary, th.Secondary, th.Accent}
	p0 := .25
	for _, c := range chosen {
		if h, s, _ := hslOf(c); s >= .2 {
			p0 = h
			break
		}
	}
	hues := []float64{p0}
	for _, c := range chosen[1:] {
		h, s, _ := hslOf(c)
		if s < .2 || ncTooNear(hues, h) {
			for _, turn := range []float64{.36, .64, .5, .25, .75, .14, .86} {
				if h = math.Mod(p0+turn, 1); !ncTooNear(hues, h) {
					break
				}
			}
		}
		hues = append(hues, h)
	}
	best, bestGap := 0.0, -1.0
	for k := range 72 {
		h := float64(k) / 72
		gap := 1.0
		for _, o := range hues {
			gap = math.Min(gap, ncHueGap(h, o))
		}
		if gap > bestGap {
			best, bestGap = h, gap
		}
	}
	return append(hues, best)
}

// ncTokens turns any palette into the cartoon's: a cream page of the project's background hue, a deep ink tinted by its text, and four
// bright flat fills in the project's own hues. A dark project keeps its hues and gets the cream (ink outlines vanish on a dark page).
func ncTokens(th rolecontext.MockTheme) styleTokens {
	hues := ncHues(th)
	hb, sb, lb := hslOf(th.Background)
	bgH, bgS := hb, ncClamp(sb, .3, .55)
	if sb < .12 || lb < .5 {
		bgH, bgS = hues[0], .42
	}
	bg := hexOfHSL(bgH, bgS, .9)
	surface := mix(bg, "#ffffff", .62)
	ht, st, _ := hslOf(th.Text)
	inkH, inkS := ht, ncClamp(st, .22, .42)
	if st < .1 || readableOn(th.Background) == "#ffffff" {
		inkH, inkS = hues[0]+.62, .3
	}
	ink := holdOn(hexOfHSL(inkH, inkS, .2), 9, bg, surface)
	flat := func(i int) string { return fill(hexOfHSL(hues[i], .85, .64), ink) }
	a1, a2, a3, a4 := flat(0), flat(1), flat(2), flat(3)
	t := styleTokens{Bg: bg, Surface: surface, Ink: ink, Line: ink, Action: a1, A1: a1, A2: a2, A3: a3, Link: ink}
	t.Muted = holdOn(mix(ink, bg, .2), styleTextRatio, bg, surface)
	t = t.finish()
	t.OnAction, t.OnA1, t.OnA2, t.OnA3 = ink, ink, ink, ink
	t.Extra = map[string]string{"a4": a4, "on-a4": ink}
	return t
}

// ---------- the pictures ----------

// ncBlob draws a union of circles as one outlined shape: the circles are drawn once with a fat ink stroke and once more in the fill, so
// the line runs only round the outside, as a hand-inked blob does. A circle is {cx, cy, r}.
func ncBlob(fillVar string, circles [][3]float64) string {
	var under, over strings.Builder
	for _, c := range circles {
		fmt.Fprintf(&under, `<circle cx="%g" cy="%g" r="%g"/>`, c[0], c[1], c[2])
		fmt.Fprintf(&over, `<circle cx="%g" cy="%g" r="%g"/>`, c[0], c[1], c[2])
	}
	return `<g fill="var(--st-line)" stroke="var(--st-line)" stroke-width="8" stroke-linejoin="round" style="vector-effect:non-scaling-stroke">` + under.String() + `</g><g style="fill:var(` + fillVar + `)">` + over.String() + `</g>`
}

const ncSvgOpen = `<svg xmlns="http://www.w3.org/2000/svg" aria-hidden="true" focusable="false" `

// ncCloud is a cloud of three bumps and a flat belly, with two pale strokes for the light on it.
func ncCloud(class, fillVar string, flip bool) string {
	circles := [][3]float64{{62, 66, 30}, {104, 46, 38}, {150, 62, 32}, {104, 76, 30}, {62, 78, 22}, {150, 78, 22}}
	hi := `M66 56q10-14 28-10M112 34q10-4 18 4`
	if flip {
		hi = `M150 50q-10-12-26-8M96 32q-8-2-14 4`
	}
	return ncSvgOpen + `class="nc-cloud ` + class + `" viewBox="0 0 210 110"><g stroke-linejoin="round" stroke-linecap="round">` + ncBlob(fillVar, circles) +
		`<path d="` + hi + `" fill="none" stroke="var(--st-surface)" stroke-width="4" style="vector-effect:non-scaling-stroke"/></g></svg>`
}

// ncTree is a round-leaved tree on a slim ink trunk. The foliage is a union of circles in the fill, with short ink strokes for leaves.
func ncTree(class string, flip bool) string {
	foliage := [][3]float64{{112, 96, 60}, {62, 132, 42}, {162, 130, 46}, {110, 168, 42}, {70, 74, 36}, {156, 74, 34}}
	trunk := `M78 376C88 300 92 250 80 196L134 196C122 250 134 308 150 376Z`
	marks := `M96 330q-4-30 2-56M118 340q6-26 2-58`
	branch := `M92 220q-22-26-40-30M124 214q26-30 44-36`
	tufts := `M58 112q6-14 12 0q6-14 12 0M140 96q6-14 12 0q6-14 12 0M96 150q6-14 12 0q6-14 12 0M136 176q6-12 10 0q6-12 10 0`
	if flip {
		tufts = `M64 96q6-14 12 0q6-14 12 0M132 120q6-14 12 0q6-14 12 0M100 160q6-14 12 0q6-14 12 0M60 150q6-12 10 0q6-12 10 0`
	}
	mark := `stroke="color-mix(in oklab,var(--st-ink) 50%,var(--st-a2))"`
	return ncSvgOpen + `class="nc-tree ` + class + `" viewBox="0 0 224 380"><g stroke-linejoin="round" stroke-linecap="round">` +
		`<path d="` + trunk + `" fill="var(--st-line)" stroke="var(--st-line)" stroke-width="4" style="vector-effect:non-scaling-stroke"/>` +
		`<path d="` + branch + `" fill="none" stroke="var(--st-line)" stroke-width="9"/>` +
		`<path d="` + marks + `" fill="none" ` + mark + ` stroke-width="5" style="vector-effect:non-scaling-stroke"/>` +
		ncBlob("--st-a1", foliage) +
		`<path d="` + tufts + `" fill="none" stroke="var(--st-line)" stroke-width="4" style="vector-effect:non-scaling-stroke"/></g></svg>`
}

// ncCrew is three fluffy creatures standing in a row: a body of ink bumps, a pale face with two eyes, two legs and a pink shadow. Where
// they look follows the project's name, so two projects do not stand the same way.
func ncCrew(seed uint32, class string) string {
	body := [][3]float64{{0, 0, 30}, {-26, -4, 22}, {26, -4, 22}, {0, -24, 24}, {-15, 20, 20}, {15, 20, 20}}
	creature := func(x float64, k int, scale float64) string {
		look := float64(seedPick(seed, fmt.Sprintf("look%d", k), 3)-1) * 3
		var b strings.Builder
		fmt.Fprintf(&b, `<g transform="translate(%g %g) scale(%g)">`, x, 74.0, scale)
		b.WriteString(`<ellipse cx="0" cy="62" rx="44" ry="8" style="fill:var(--st-a2)"/>`)
		b.WriteString(`<g fill="var(--st-line)"><rect x="-20" y="30" width="11" height="32" rx="5"/><rect x="9" y="30" width="11" height="32" rx="5"/>`)
		for _, c := range body {
			fmt.Fprintf(&b, `<circle cx="%g" cy="%g" r="%g"/>`, c[0], c[1], c[2])
		}
		b.WriteString(`</g>`)
		fmt.Fprintf(&b, `<g transform="translate(%g 0)"><path d="M-13 8C-27 10-31-6-22-14C-13-12-11 0-13 8Z" fill="var(--st-line)"/><path d="M13 8C27 10 31-6 22-14C13-12 11 0 13 8Z" fill="var(--st-line)"/>`, look*.4)
		b.WriteString(`<ellipse cx="0" cy="10" rx="17" ry="21" style="fill:var(--st-surface)" stroke="var(--st-line)" stroke-width="3"/><ellipse cx="-10" cy="16" rx="4.5" ry="3" style="fill:var(--st-a2)"/><ellipse cx="10" cy="16" rx="4.5" ry="3" style="fill:var(--st-a2)"/>`)
		fmt.Fprintf(&b, `<circle cx="%g" cy="5" r="3.4" fill="var(--st-line)"/><circle cx="%g" cy="5" r="3.4" fill="var(--st-line)"/>`, look*.6-6, look*.6+6)
		fmt.Fprintf(&b, `<path d="M%g 20q%g 5 %g 0" fill="none" stroke="var(--st-line)" stroke-width="3" stroke-linecap="round"/></g></g>`, look*.6-4, 4.0, 8.0)
		return b.String()
	}
	return ncSvgOpen + `class="nc-crew ` + class + `" viewBox="0 0 440 150"><g stroke-linejoin="round">` +
		creature(78, 0, 1) + creature(222, 1, .86) + creature(362, 2, 1) + `</g></svg>`
}

// ncHill is the big flat hill: a wide arc filled with the first accent, its outline wobbled by hand (small seeded jitter on every point,
// so no filter is needed and the line can run off the screen). The stroke keeps one width however the arc is stretched.
func ncHill(seed uint32) string {
	var d strings.Builder
	for i := 0; i <= 52; i++ {
		x := -10 + float64(i)*1300/52
		u := (x - 640) / 650
		y := 14 + 40*u*u + (seedFloat(seed, fmt.Sprintf("hill%d", i), 0, 1)-.5)*3.5
		if i == 0 {
			fmt.Fprintf(&d, "M%.0f %.1f", x, y)
		} else {
			fmt.Fprintf(&d, "L%.0f %.1f", x, y)
		}
	}
	d.WriteString("V236Q640 280 -10 236Z")
	return ncSvgOpen + `class="nc-hill" viewBox="0 0 1280 260" preserveAspectRatio="none"><path d="` + d.String() + `" style="fill:var(--st-a1)" stroke="var(--st-line)" stroke-width="4" stroke-linejoin="round" vector-effect="non-scaling-stroke"/></svg>`
}

// ncContour is the faint contour map under the page: wavy lines in black at low alpha, their rhythm taken from the project's name.
func ncContour(brand string) string {
	seed := brandSeed(brand)
	var b strings.Builder
	for i := range 6 {
		y := 40 + i*130
		a := 30 + seedPick(seed, fmt.Sprintf("a%d", i), 40)
		d := seedPick(seed, fmt.Sprintf("d%d", i), 50) - 25
		fmt.Fprintf(&b, `<path d='M0 %d C170 %d 300 %d 400 %d S650 %d 800 %d'/>`, y, y-a, y+a+d, y+d, y-a-d, y)
	}
	return dataURI(`<svg xmlns='http://www.w3.org/2000/svg' width='800' height='800' viewBox='0 0 800 800'><g fill='none' stroke='black' stroke-opacity='.05' stroke-width='9' stroke-linecap='round'>` + b.String() + `</g></svg>`)
}

// ncTufts is a mask of grass tufts (the colour it paints with is the element's own, only the shape is read).
func ncTufts() string {
	return dataURI(`<svg xmlns='http://www.w3.org/2000/svg' width='360' height='150' viewBox='0 0 360 150'><g fill='none' stroke='black' stroke-width='5' stroke-linecap='round' stroke-linejoin='round'><path d='M30 50l-8-16M30 50l2-20M30 50l10-14'/><path d='M150 110l-8-14M150 110l1-18M150 110l10-12'/><path d='M270 40l-8-14M270 40l2-18M270 40l9-13'/><path d='M330 120l-6-12M330 120l1-16M330 120l8-10'/><path d='M90 126l-6-10M90 126l1-14M90 126l8-9'/></g></svg>`)
}

// ---------- heroes ----------

// ncSky is the clouds of a scene. Which of them are drawn, and where, is the scene's CSS.
func ncSky() string {
	return `<div class="nc-sky" aria-hidden="true">` + ncCloud("c1", "--st-a2", false) + ncCloud("c2", "--st-a2", true) + ncCloud("c3", "--st-a2", false) + ncCloud("c4", "--st-a2", true) + `</div>`
}

// ncLand is the ground of a scene: two trees, the hill with its grass and the crew standing on it.
func ncLand(c *mockCtx) string {
	return `<div class="nc-land" aria-hidden="true">` + ncTree("l", false) + ncTree("r", true) + ncHill(brandSeed(c.spec.Brand)) + `<div class="nc-grass"></div>` + ncCrew(brandSeed(c.spec.Brand), "") + `</div>`
}

func ncLandingHero(c *mockCtx) string {
	s := c.scr
	return `<header class="nc-hero" data-k="hero">` + ncSky() + `<div class="nc-copy"><h1 class="display">` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "lede") + c.ctaButton("lg") + `</div>` + ncLand(c) + `</header>`
}

func ncShopHero(c *mockCtx) string {
	s := c.scr
	link := ""
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			link = c.screenLink("nc-go", cart, esc(s.Cta))
		} else {
			link = `<span class="nc-go">` + esc(s.Cta) + `</span>`
		}
	}
	return `<header class="nc-hero sm" data-k="header">` + ncSky() + `<div class="nc-copy"><h1>` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "sub") + link + `</div>` + ncLand(c) + `</header>`
}

func ncCountdownHero(c *mockCtx) string {
	s := c.scr
	t := c.countdownTarget()
	var b strings.Builder
	b.WriteString(`<header class="nc-hero cdh" data-k="hero">` + ncSky() + `<div class="nc-copy">`)
	if s.Eyebrow != "" {
		b.WriteString(`<p class="lbl nc-tag">` + esc(s.Eyebrow) + `</p>`)
	}
	b.WriteString(`<h1 class="display plain">` + esc(s.Headline) + `</h1><p class="cd-date"><span class="nc-date">` + esc(t.Format("2 January 2006")) + `</span>`)
	where := place(s.Tagline)
	if where {
		b.WriteString(`<em>` + esc(s.Tagline) + `</em>`)
	}
	b.WriteString(`</p>`)
	if s.Tagline != "" && !where {
		b.WriteString(pText(s.Tagline, "lede"))
	}
	b.WriteString(`</div><div class="nc-tiles">` + c.cdClock(c.cdLook(), t) + `</div>` + ncLand(c) + `</header>`)
	return b.String()
}

func ncBlogHero(c *mockCtx) string {
	s := c.scr
	cta := ""
	if len(s.Items) < 3 && s.Cta != "" {
		cta = `<div class="acts-row"><button type="button" class="btn ghost chip">` + esc(s.Cta) + `</button></div>`
	}
	return `<header class="nc-hero sm" data-k="header">` + ncSky() + `<div class="nc-copy"><h1>` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "lede") + cta + `</div>` + ncLand(c) + `</header>`
}

func ncPortfolioHero(c *mockCtx) string {
	s := c.scr
	return `<header class="nc-hero sm" data-k="header">` + ncSky() + `<div class="nc-copy"><h1 class="display">` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "cnt") + ghostIf(s.Cta) + `</div>` + ncLand(c) + `</header>`
}

// ---------- the skin ----------

const ncBaseCSS = `
@st{--wide:69.5rem;--nc-bd:3px;--nc-r:28px;--nc-r-sm:18px;--nc-sh:0 6px 0 var(--st-line);--nc-sh-sm:0 4px 0 var(--st-line);--nc-disp:{{ROUND}};--font:{{ROUND}};--ui:var(--font);--r:20px;--r-sm:14px;--on-p:var(--st-ink);--field:var(--st-surface);--glass:transparent;color-scheme:light;font-weight:600;background-color:var(--st-bg);background-image:{{CONTOUR}};background-size:800px 800px}
@a{background:transparent}
@a a:focus-visible,@a button:focus-visible,@a summary:focus-visible{outline:4px solid var(--st-line);outline-offset:4px;border-radius:var(--nc-r-sm)}
@a h1,@a h2,@a h3{font-family:var(--nc-disp);font-weight:800;letter-spacing:-.01em;color:var(--st-ink)}
@a .btn{min-height:3.5rem;height:auto;padding:0 2rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-action);color:var(--st-on-action);box-shadow:0 5px 0 var(--st-line);font:800 1.125rem/1.1 var(--nc-disp);letter-spacing:0;white-space:normal;text-align:center;transition:transform .12s,box-shadow .12s}
@a .btn:hover{filter:none;transform:translateY(2px);box-shadow:0 3px 0 var(--st-line)}
@a .btn:active{transform:translateY(5px);box-shadow:0 0 0 var(--st-line)}
@a .btn.ghost{min-height:2.75rem;padding:0 1.25rem;background:var(--st-surface);color:var(--st-ink);box-shadow:0 4px 0 var(--st-line);font-size:1rem}
@a .btn.ghost:hover{background:var(--st-a2);transform:translateY(2px);box-shadow:0 2px 0 var(--st-line)}
@a .btn.ghost:active{transform:translateY(4px);box-shadow:0 0 0 var(--st-line)}
@a .link{color:var(--st-ink);font-weight:800;text-decoration:underline;text-decoration-thickness:3px;text-underline-offset:4px}
@a .link:hover{text-decoration-thickness:5px}
@a .lede,@a .sub{color:var(--st-ink);font-weight:600}
@a .eyb,@a .lbl{color:var(--st-muted);font-weight:700}
@a .price{font-family:var(--nc-disp);font-weight:800;font-variant-numeric:tabular-nums}
@a .tb{position:static;display:flex;flex-wrap:wrap;align-items:center;height:auto;min-height:0;padding:1.25rem max(var(--gutter),calc(50% - 34.75rem));overflow:visible;mask:none;animation:none;background:transparent;border-bottom:0;gap:.75rem 1rem}
@a .tb nav{display:flex;flex:0 1 auto;flex-wrap:wrap;gap:.625rem;align-items:center;min-width:0;max-width:100%}
@a .tb nav a{display:inline-flex;align-items:center;height:auto;padding:.5rem 1.125rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);box-shadow:0 4px 0 var(--st-line);color:var(--st-ink);font-weight:700;font-size:1rem;line-height:1.2;white-space:normal;text-align:center}
@a .tb nav a:hover{background:var(--st-a2)}
@a .tb nav a.on{background:var(--st-a3)}
@a .tb nav a.on::after{display:none}
@a .brand{max-width:100%;min-width:0;gap:0;padding:0;border:0;background:none;color:var(--st-ink);box-shadow:none;font:800 1.75rem/1 var(--nc-disp);letter-spacing:-.03em}
@a .brand i{display:none}
@a .brand span,@a .tb .brand span{white-space:normal;font:800 1.75rem/1 var(--nc-disp);letter-spacing:-.03em;text-transform:none;overflow-wrap:break-word}
@a .nc-sky,@a .nc-land{pointer-events:none}
@a .nc-cloud{position:absolute;display:block;height:auto;overflow:visible;filter:url(#st-rough)}
@a .nc-sky .c1{left:3%;top:5rem;width:clamp(6rem,18vw,15rem)}
@a .nc-sky .c2{right:2%;top:6rem;width:clamp(5rem,15vw,12.5rem)}
@a .nc-sky .c3{left:20%;top:1.75rem;width:clamp(3.5rem,8vw,7rem)}
@a .nc-sky .c4{right:20%;top:2.75rem;width:clamp(3.5rem,7vw,6.5rem)}
@a .nc-land{position:absolute;inset:0;z-index:1}
@a .nc-tree{position:absolute;bottom:calc(var(--nc-hill) * .4);width:clamp(9.5rem,20vw,20rem);height:auto;overflow:visible;filter:url(#st-rough)}
@a .nc-tree.l{left:clamp(-2.5rem,3vw,4rem)}
@a .nc-tree.r{right:clamp(-2.5rem,3vw,4rem)}
@a .nc-hill{position:absolute;left:0;bottom:0;width:100%;max-width:none;height:var(--nc-hill);overflow:visible}
@a .nc-grass{position:absolute;left:0;bottom:0;width:100%;height:calc(var(--nc-hill) - 2.5rem);background:var(--st-line);opacity:.9;-webkit-mask:{{TUFTS}} 0 0/clamp(11rem,28vw,22.5rem) auto;mask:{{TUFTS}} 0 0/clamp(11rem,28vw,22.5rem) auto}
@a .nc-crew{position:absolute;left:50%;bottom:calc(var(--nc-hill) * .4);width:clamp(18rem,44vw,38rem);height:auto;transform:translateX(-50%);overflow:visible;filter:url(#st-rough)}
@a .nc-hero{position:relative;isolation:isolate;overflow:hidden;width:100vw;max-width:none;margin-left:calc(50% - 50vw);--nc-hill:clamp(9rem,30vh,15rem);min-height:clamp(35rem,calc(100svh - 6.5rem),50rem);display:flex;flex-direction:column;align-items:center;padding:clamp(1.5rem,5vh,3.5rem) var(--gutter) 0}
@a .nc-hero.sm{--nc-hill:clamp(6rem,16vh,9rem);min-height:clamp(26rem,56vh,34rem)}
@a .nc-hero.sm .nc-tree{width:clamp(6rem,12vw,12rem)}
@a .nc-hero.sm .nc-crew{width:clamp(11rem,26vw,21rem);bottom:calc(var(--nc-hill) * .3)}
@a .nc-hero.sm .nc-sky .c1{top:3rem}
@a .nc-hero.sm .nc-sky .c2{top:4rem}
@a .nc-hero.sm .nc-sky .c3,@a .nc-hero.sm .nc-sky .c4{display:none}
@a .nc-copy{position:relative;z-index:3;display:flex;flex-direction:column;align-items:center;max-width:46rem;min-width:0;text-align:center}
@a .nc-hero h1{max-width:12em;margin:0;font:800 clamp(2.5rem,6.2vw,4.75rem)/1.02 var(--nc-disp);letter-spacing:-.015em;text-wrap:balance;overflow-wrap:anywhere}
@a .nc-hero.sm h1{font-size:clamp(2.25rem,5vw,3.75rem)}
@a .nc-hero .lede,@a .nc-hero .sub,@a .nc-hero .cnt{margin:1.25rem auto 0;max-width:33rem;font:600 1.25rem/1.4 var(--font);color:var(--st-ink)}
@a .nc-hero .btn,@a .nc-hero .acts-row{margin-top:1.75rem}
@media(max-width:40rem){@st .app .nc-hero{--nc-hill:clamp(11rem,28vh,15rem);padding-top:1rem;padding-bottom:calc(var(--nc-hill) + 3rem);min-height:clamp(30rem,calc(100svh - 5.5rem),44rem)}@st .app .nc-hero.sm,@st .app .nc-hero.cdh{--nc-hill:clamp(8rem,20vh,11rem);min-height:0;padding-bottom:calc(var(--nc-hill) + 1rem)}@st .app .nc-hill{left:-35%;width:170%}@st .app .nc-grass{left:-35%;width:170%}@st .app .nc-tree{width:clamp(8.5rem,34vw,11rem)}@st .app .nc-tree.l{left:-2.5rem}@st .app .nc-tree.r{right:-2.5rem}@st .app .nc-hero .lede,@st .app .nc-hero .sub,@st .app .nc-hero .cnt{font-size:1.0625rem;margin-top:1rem}@st .app .nc-sky .c3,@st .app .nc-sky .c4{display:none}@st .app .nc-sky .c1{top:20.5rem;left:-1.75rem;width:6.5rem}@st .app .nc-sky .c2{top:22rem;right:-1.5rem;width:5.5rem}@st .app .nc-hero.sm .nc-sky .c1{top:19rem}@st .app .nc-hero.sm .nc-sky .c2{top:20.5rem}@st .app .nc-hero.cdh .nc-sky .c1{top:30rem}@st .app .nc-hero.cdh .nc-sky .c2{top:32rem}}
`

const ncLandingCSS = `
@a .lp-tb{justify-content:space-between}
@a .lp-tb nav{margin-left:auto;margin-inline:auto 0}
@a .lp-tb .tbr{display:none}
@media(max-width:40rem){@st .app .lp-tb nav{display:none}@st .app .lp-tb .tbr{display:block;margin-left:auto}@st .app .lp-tb .lp-next{display:inline-flex;min-height:0;padding:.5rem 1.125rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);box-shadow:0 4px 0 var(--st-line);color:var(--st-ink);font-weight:700;text-decoration:none}}
@a .lp-mn{padding-top:0}
@a .lp>*+*{margin-top:5rem}
@a .lp>.nc-hero+*{margin-top:4.5rem}
@a .points,@a .plans{gap:1.75rem}
@a .pt:nth-child(n){display:flex;flex-direction:column;align-items:flex-start;gap:.5rem;min-height:0;padding:1.5rem;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r);background:var(--st-surface);box-shadow:var(--nc-sh);cursor:default}
@a .pt .idx{position:relative;display:block;flex:none;width:4.5rem;height:4.5rem;margin-bottom:.75rem;border:var(--nc-bd) solid var(--st-line);border-radius:50%;font-size:0;color:transparent;background:var(--st-a1)}
@a .pt:nth-child(4n+2) .idx{background:var(--st-a2)}
@a .pt:nth-child(4n+3) .idx{background:var(--st-a4)}
@a .pt:nth-child(4n+4) .idx{background:var(--st-a3)}
@a .pt .idx::before{content:"";position:absolute;inset:0;background:radial-gradient(circle at 34% 40%,var(--st-line) 0 .2rem,transparent calc(.2rem + 1px)),radial-gradient(circle at 66% 40%,var(--st-line) 0 .2rem,transparent calc(.2rem + 1px))}
@a .pt .idx::after{content:"";position:absolute;left:50%;bottom:20%;width:1.5rem;height:.75rem;border:var(--nc-bd) solid var(--st-line);border-top:0;border-radius:0 0 1rem 1rem;transform:translateX(-50%)}
@a .pt:nth-child(2) .idx::before{background:radial-gradient(circle at 30% 44%,var(--st-line) 0 .2rem,transparent calc(.2rem + 1px)),radial-gradient(circle at 62% 44%,var(--st-line) 0 .2rem,transparent calc(.2rem + 1px))}
@a .pt:nth-child(3) .idx::after{width:.9rem;height:.9rem;border:var(--nc-bd) solid var(--st-line);border-radius:50%}
@a .pt:nth-child(4) .idx::after{width:1.1rem;height:.4rem;border-radius:0 0 .6rem .6rem}
@a .pt h3{font:800 1.5rem/1.1 var(--nc-disp);letter-spacing:-.01em}
@a .pt p{margin:0;color:var(--st-muted);font-size:1.0625rem}
@a .plan{display:flex;flex-direction:column;align-items:flex-start;gap:.75rem;min-height:0;padding:1.75rem;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r);background:var(--st-surface);box-shadow:var(--nc-sh);cursor:default}
@a .plan:nth-child(n){background:var(--st-surface)}
@a .plan:nth-child(2){background:var(--st-a3)}
@a .plan h3{font:800 1.5rem/1.1 var(--nc-disp)}
@a .plan .price{font-size:3.75rem;line-height:1;letter-spacing:-.03em}
@a .plan .per{display:inline;color:var(--st-ink);font:700 1rem var(--font)}
@a .plan p{margin:0;color:var(--st-ink)}
@a .plan .btn.ghost,@a .lp-head .btn{margin-top:1rem;font:800 1rem/1.1 var(--nc-disp)}
@a .lp-end{display:grid;grid-template-columns:minmax(0,3fr) minmax(0,2fr);gap:1.75rem}
@a .lp-el,@a .lp-er{display:flex;flex-direction:column;gap:1.75rem}
@a .lp-big{flex:1;padding:2.25rem;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r);background:var(--st-a1);box-shadow:var(--nc-sh)}
@a .lp-big h2{max-width:12em;font:800 clamp(2rem,4.4vw,3.25rem)/1.03 var(--nc-disp);letter-spacing:-.015em}
@a .lp-cta{display:flex;align-items:center;padding:0;border:0;background:none;color:var(--st-ink)}
@a .lp-cta .lpb{min-height:3.5rem;padding:0 2rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);color:var(--st-ink);box-shadow:0 5px 0 var(--st-line);font:800 1.125rem/1.1 var(--nc-disp)}
@a .lp-cta .lpb::after,@a .lp-cta .ic{display:none}
@a .lp-art{position:relative;flex:1;min-height:9rem;overflow:hidden;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r);background:var(--st-a2);box-shadow:var(--nc-sh)}
@a .lp-art svg{display:none}
@a .lp-art::before{content:"";position:absolute;left:-15%;right:-15%;bottom:-62%;height:100%;border:var(--nc-bd) solid var(--st-line);border-radius:50%;background:var(--st-a1)}
@a .lp-art::after{content:"";position:absolute;right:12%;top:18%;width:4.5rem;height:4.5rem;border:var(--nc-bd) solid var(--st-line);border-radius:50%;background:var(--st-a3)}
@a .lp-links{display:flex;flex-direction:column;align-items:flex-start;gap:1rem;padding:1.25rem 1.5rem;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r);background:var(--st-surface);box-shadow:var(--nc-sh)}
@a .lp-foot nav a{display:inline-flex;padding:.375rem .875rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);color:var(--st-ink);font-weight:700;font-size:.9375rem}
@a .lp-foot nav a.on{background:var(--st-a3)}
@a .lp-foot>.lp-links{flex-direction:row;align-items:center;justify-content:space-between}
@a .lp-fine{color:var(--st-ink);font-weight:700}
@container (max-width:56rem){@st .app .lp-end{grid-template-columns:minmax(0,1fr)}}
`

const ncShopCSS = `
@s .ann{min-height:0;padding:.5rem var(--gutter);background:var(--st-line);color:var(--st-a3);font:800 .9375rem/1.2 var(--nc-disp);letter-spacing:.01em}
@s .sh{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 1rem;width:calc(100% - 2 * var(--gutter));max-width:69.5rem;min-height:0;padding:1.125rem 0;border:0}
@s .wm{justify-self:auto;padding:0;font:800 1.75rem/1 var(--nc-disp);letter-spacing:-.03em;text-align:left;color:var(--st-ink)}
@s .sh nav{display:flex;flex:1;flex-wrap:wrap;gap:.625rem;justify-content:flex-end;max-width:none;padding:0;overflow:visible;mask:none;animation:none}
@s .sh nav a{padding:.5rem 1.125rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);box-shadow:0 4px 0 var(--st-line);font-weight:700;font-size:1rem;line-height:1.2;text-decoration:none}
@s .sh nav a:hover,@s .sh nav a[aria-current]{background:var(--st-a3)}
@s .sh .srch{display:none}
@s .tools{gap:.5rem;margin-left:auto}
@s .cartl{gap:.5rem;padding:.5rem 1.125rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-a1);box-shadow:0 4px 0 var(--st-line);font-weight:800;font-size:1rem;line-height:1.2;text-decoration:none}
@s .bag b{position:static;min-width:1.5rem;height:1.5rem;border:var(--nc-bd) solid var(--st-line);background:var(--st-surface);color:var(--st-ink);font-weight:800}
@s .bag{width:auto;height:auto;display:inline-flex;gap:.375rem;align-items:center}
@s .sx{width:calc(100% - 2 * var(--gutter));max-width:69.5rem}
@s .nc-go{display:inline-flex;align-items:center;justify-content:center;min-height:3.5rem;margin-top:1.75rem;padding:0 2rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-a1);color:var(--st-ink);box-shadow:0 5px 0 var(--st-line);font:800 1.125rem/1.1 var(--nc-disp);text-decoration:none;transition:transform .12s,box-shadow .12s}
@s a.nc-go:hover{transform:translateY(2px);box-shadow:0 3px 0 var(--st-line)}
@s .nc-hero.sm{margin-bottom:0}
@s .tbar{min-height:0;margin:2.5rem 0 1.5rem;gap:.75rem 1.25rem}
@s .tbar .tf{padding:.375rem 1rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);font-weight:700}
@s .tbar .lb,@s .tbar .cnt{color:var(--st-ink);font-weight:700}
@s .tbar .cv svg{width:.875rem;height:.875rem}
@s .shelf{gap:1.75rem}
@s .product{display:flex;flex-direction:column;gap:0;grid-row:auto;padding:0 0 1.25rem;overflow:hidden;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r);background:var(--st-surface);box-shadow:var(--nc-sh);cursor:default}
@s .product>.plate{margin:0;border-bottom:var(--nc-bd) solid var(--st-line);aspect-ratio:4/3;border-radius:0}
@s .product:nth-child(4n+1)>.plate{background:var(--st-a1)}
@s .product:nth-child(4n+2)>.plate{background:var(--st-a2)}
@s .product:nth-child(4n+3)>.plate{background:var(--st-a4)}
@s .product:nth-child(4n+4)>.plate{background:var(--st-a3)}
@s .plate.pa svg{inset:8%;width:84%;height:84%;--m0:var(--st-surface)!important;--m1:var(--st-surface)!important;--m2:var(--st-surface)!important;--m3:var(--st-line)!important;--m4:var(--st-surface)!important;--m5:var(--st-surface)!important;--m6:var(--st-line)!important;--g0:var(--st-a4)!important;--g1:var(--st-a4)!important;--g2:var(--st-a4)!important;--g3:var(--st-line)!important}
@s .plate.pa svg [fill^="url("]{stroke:var(--st-line);stroke-width:3px;vector-effect:non-scaling-stroke;stroke-linejoin:round}
@s .plate.pa svg ellipse[cy="89"],@s .plate.pa svg ellipse[style*="fill:var(--m3)"]{display:none}
@s .product>*{align-self:stretch;justify-self:stretch}
@s .product>h3{margin:1rem 1.25rem 0;font:800 clamp(1.125rem,5.2cqi,1.5rem)/1.1 var(--nc-disp);letter-spacing:-.01em}
@s .product>.t{margin:.5rem 1.25rem 0;color:var(--st-muted);font-size:1rem}
@s .product>.cost{margin:.75rem 1.25rem 0;font-size:1.5rem}
@s .product>footer{margin:auto 1.25rem 0;padding-top:.75rem}
@s .product>footer .btn{width:auto}
@s .product>footer .btn.ghost{min-height:2.5rem;background:var(--st-a3);color:var(--st-on-a3);font-size:.9375rem;font-weight:800}
@s .product>footer .btn.ghost:hover{background:var(--st-a2);color:var(--st-on-a2)}
@s .badge{top:.75rem;left:.75rem;bottom:auto;padding:.25rem .75rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);color:var(--st-ink);font-weight:800;box-shadow:0 3px 0 var(--st-line)}
@s .cost .price{font-size:1.5rem}
@s .cost .per{font-size:.875rem;font-weight:700;color:var(--st-ink)}
@s .cost .was{color:var(--st-muted)}
@s .sf{width:100%;max-width:none;margin:5rem 0 0;padding:0 var(--gutter) 1.25rem;border-top:var(--nc-bd) solid var(--st-line);background:var(--st-a1);color:var(--st-ink)}
@s .fg{max-width:69.5rem;padding:2.5rem 0;border:0}
@s .fh{font:800 1.375rem/1.1 var(--nc-disp);color:var(--st-ink)}
@s .fc,@s .fs,@s .fsub{color:var(--st-ink);font-weight:700}
@s .fs{max-width:69.5rem;border-top:var(--nc-bd) solid var(--st-line)}
@s .nlf{border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);color:var(--st-ink)}
@s .pdx{max-width:none;padding-top:2.5rem;gap:2.5rem}
@s .gal .plate.pa{border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r);background:var(--st-a1);box-shadow:var(--nc-sh-sm)}
@s .gal .plate.pa:nth-child(4n+2){background:var(--st-a2)}
@s .gal .plate.pa:nth-child(4n+3){background:var(--st-a4)}
@s .gal .plate.pa:nth-child(4n+4){background:var(--st-a3)}
@s .gal .main{box-shadow:var(--nc-sh)}
@s .info h1,@s .info .cost{color:var(--st-ink)}
@s .info h1{font:800 clamp(2.5rem,5vw,3.75rem)/1 var(--nc-disp);letter-spacing:-.02em}
@s .info .eyb{display:inline-block;align-self:flex-start;padding:.25rem .875rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-a4);color:var(--st-ink);font-size:.875rem;font-weight:800;letter-spacing:0;text-transform:none}
@s .pdx .cost{font-size:2rem}
@s .price.big{font-size:3rem;line-height:1}
@s .opt .lbl,@s .ql{color:var(--st-ink);font-weight:800}
@s .pill span{min-height:2.75rem;padding:0 1.125rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);font-weight:700}
@s .pill:has(input:checked) span{background:var(--st-a3);color:var(--st-ink);box-shadow:0 3px 0 var(--st-line)}
@s .pill:has(input:focus-visible) span{outline:4px solid var(--st-line);outline-offset:3px}
@s .qty{border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);font-weight:800;min-height:3.5rem}
@s .buyrow{gap:1rem}
@s .buyrow .btn{min-height:3.5rem}
@s .buyrow .btn.ghost{background:var(--st-surface);font-weight:800}
@s .accs{border-top:0;display:flex;flex-direction:column;gap:.75rem}
@s .acc{border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r-sm);background:var(--st-surface);box-shadow:var(--nc-sh-sm)}
@s .acc summary{padding:.875rem 1.125rem;font-weight:800}
@s .acc p{padding:0 1rem 1rem calc(1rem + 1.25rem + .75rem);color:var(--st-ink)}
@s .rel{max-width:69.5rem}
@s .rel h2{font:800 clamp(2rem,4.4vw,3.25rem)/1 var(--nc-disp);letter-spacing:-.015em;margin-bottom:1.75rem}
@s .rcs{gap:1.5rem}
@s .rc{padding-bottom:1rem;overflow:hidden;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r-sm);background:var(--st-surface);box-shadow:var(--nc-sh-sm)}
@s .rc .plate{border-bottom:var(--nc-bd) solid var(--st-line);border-radius:0;background:var(--st-a1)}
@s .rc:nth-child(4n+2) .plate{background:var(--st-a2)}
@s .rc:nth-child(4n+3) .plate{background:var(--st-a4)}
@s .rc:nth-child(4n+4) .plate{background:var(--st-a3)}
@s .rc h3,@s .rc .cost{margin-inline:1rem}
@s .rc h3{margin-top:.75rem;font:800 1.125rem/1.15 var(--nc-disp)}
@s .cartpg .sp{padding:2rem 0 1.5rem;gap:1rem 2rem}
@s .cartpg .sp h1{font:800 clamp(2.5rem,6vw,4.5rem)/1 var(--nc-disp)}
@s .sp .link{display:inline-flex;padding:.5rem 1.125rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);font-weight:800;text-decoration:none;box-shadow:0 4px 0 var(--st-line)}
@s .th{border-bottom:var(--nc-bd) solid var(--st-line);color:var(--st-ink);font-weight:800;letter-spacing:.02em}
@s .lines{display:flex;flex-direction:column;gap:1.25rem;margin-top:0}
@s .line{padding:1rem;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r-sm);background:var(--st-surface);box-shadow:var(--nc-sh-sm)}
@s .line .plate{border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r-sm);background:var(--st-a1)}
@s .line:nth-child(4n+2) .plate{background:var(--st-a2)}
@s .line:nth-child(4n+3) .plate{background:var(--st-a4)}
@s .line .rt b{font:800 1.25rem/1.15 var(--nc-disp)}
@s .line .lu,@s .line .lu .price{color:var(--st-muted)}
@s .lq{min-height:2.75rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);font-weight:800}
@s .rm{border:var(--nc-bd) solid var(--st-line);border-radius:50%;background:var(--st-surface);color:var(--st-ink)}
@s .sumpanel{position:static;width:min(100%,24rem);justify-self:end;align-self:end;gap:1rem;padding:1.5rem;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r);background:var(--st-a3);box-shadow:var(--nc-sh);text-align:left}
@s .sumtot{justify-content:space-between}
@s .sumtot span,@s .sumtot b{font:800 1.5rem/1.1 var(--nc-disp)}
@s .note{color:var(--st-ink);font-weight:600;font-size:.875rem}
@s .sumpanel .btn{width:100%;background:var(--st-action);min-height:3.5rem}
@media(max-width:40rem){@st .app.shop[data-flavour] .sh{display:flex;flex-wrap:nowrap}@st .app.shop[data-flavour] .wm{font-size:1.375rem}@st .app.shop[data-flavour] .sh .bg{display:none}@st .app.shop[data-flavour] .sh nav{display:none}@st .app.shop[data-flavour] .wm{text-align:left}}
`

const ncCountdownCSS = `
@c{--cd-pad:var(--gutter);background:transparent}
@c .cd-ebar,@c .cd-ch,@c .cd-sign{width:calc(100% - 2 * var(--gutter));max-width:69.5rem;margin-inline:auto;padding-inline:0}
@c .cd-ebar{position:static;display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 1rem;padding-block:1.125rem;border:0;background:transparent}
@c .cd-mono{padding:0;border:0;background:none;color:var(--st-ink)}
@c .cd-mono svg{display:none}
@c .cd-mono span{color:var(--st-ink);font:800 1.75rem/1 var(--nc-disp);letter-spacing:-.03em;text-transform:none}
@c .cd-elinks{display:flex;flex-wrap:wrap;gap:.625rem;margin-left:auto}
@c .cd-elinks a{padding:.5rem 1.125rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);color:var(--st-ink);font:700 1rem/1.2 var(--font);letter-spacing:0;text-transform:none;box-shadow:0 4px 0 var(--st-line)}
@c .cd-elinks a.on,@c .cd-elinks a[aria-current]{background:var(--st-a3)}
@c .cd-ebar .btn{min-height:2.75rem;padding:0 1.25rem;background:var(--st-action);color:var(--st-on-action);box-shadow:0 4px 0 var(--st-line);font:800 1rem/1.1 var(--nc-disp)}
@c .cd-ebar .btn:hover{transform:translateY(2px);box-shadow:0 2px 0 var(--st-line)}
@c .cd-dots{display:none}
@c .nc-hero.cdh{--nc-hill:clamp(8rem,22vh,12rem);gap:0;min-height:clamp(40rem,calc(100svh - 6rem),54rem)}
@c .nc-tag{display:inline-block;margin:0 0 1rem;padding:.375rem 1rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);color:var(--st-ink);font:800 1rem/1.2 var(--font);letter-spacing:0;text-transform:none;box-shadow:0 4px 0 var(--st-line)}
@c .nc-hero h1.display.plain{max-width:11em;font:800 clamp(2.5rem,6.4vw,5rem)/1 var(--nc-disp);letter-spacing:-.015em}
@c .cd-date{margin:1.25rem 0 0;gap:.75rem 1rem;justify-content:center;font:700 1.25rem/1.3 var(--font);color:var(--st-ink)}
@c .nc-date{display:inline-block;padding:.25rem 1rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-a3);box-shadow:0 4px 0 var(--st-line);font:800 1.25rem/1.2 var(--nc-disp)}
@c .cd-date em{font-style:normal;font-weight:700}
@c .nc-hero .lede{margin-top:1rem;font-style:normal}
@c .nc-tiles{position:relative;z-index:3;width:100%;max-width:46rem;margin-top:1.75rem}
@c .clk{gap:.75rem;align-items:stretch}
@c .clk .when{align-self:center;text-align:center}
@c .clock{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:1rem;max-width:none;padding:0;border:0}
@c .clock>div{display:flex;flex-direction:column;align-items:center;justify-content:center;gap:.125rem;min-height:6.5rem;padding:.75rem .5rem;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r-sm);background:var(--st-a1);box-shadow:0 5px 0 var(--st-line);color:var(--st-ink)}
@c .clock>div:nth-child(2){background:var(--st-a2)}
@c .clock>div:nth-child(3){background:var(--st-a4)}
@c .clock>div:nth-child(4){background:var(--st-a3)}
@c .clock>div::before{display:none}
@c .clock b{font:800 clamp(2.25rem,5vw,3.5rem)/1 var(--nc-disp);letter-spacing:-.02em;font-variant-numeric:tabular-nums;color:var(--st-ink)}
@c .clock span{margin:0;color:var(--st-ink);font:700 .9375rem/1 var(--font);letter-spacing:0;text-transform:none}
@c .when{color:var(--st-ink);font:700 .9375rem/1.3 var(--font);font-style:normal;text-align:center}
@c .cd-ch{display:grid;grid-template-columns:minmax(0,15rem) minmax(0,1fr);gap:2rem 3rem;padding-block:4rem 0;border:0}
@c .cd-side{gap:.75rem}
@c .cd-side .lbl{display:inline-block;padding:.25rem .875rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);color:var(--st-ink);font:800 .875rem/1.2 var(--font);letter-spacing:0;text-transform:none}
@c .cd-side h2,@c h1.cd-t{font:800 clamp(2rem,4.4vw,3.25rem)/1.02 var(--nc-disp);letter-spacing:-.015em}
@c .cd-side .lede{font-size:1.125rem;font-style:normal;color:var(--st-ink)}
@c .sched{display:flex;flex-direction:column;gap:1.25rem}
@c .sched .row{display:grid;grid-template-columns:7rem minmax(0,1fr);align-items:center;gap:1rem;padding:1rem 1.25rem;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r-sm);background:var(--st-surface);box-shadow:var(--nc-sh-sm);cursor:default}
@c .sched .row:first-child{padding-top:1rem}
@c .sched .row:last-child{padding-bottom:1rem;border-bottom:var(--nc-bd) solid var(--st-line)}
@c .sched .t{justify-self:start;padding:.375rem .875rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-a1);color:var(--st-ink);font:800 1rem/1 var(--font);letter-spacing:0;text-transform:none}
@c .sched .row:nth-child(4n+2) .t{background:var(--st-a2)}
@c .sched .row:nth-child(4n+3) .t{background:var(--st-a4)}
@c .sched .row:nth-child(4n+4) .t{background:var(--st-a3)}
@c .sched .rt b{font:800 1.375rem/1.15 var(--nc-disp);letter-spacing:-.01em}
@c .sched .rt small{margin-top:.25rem;color:var(--st-muted);font-size:1rem;font-style:normal}
@c .sched .meta{color:var(--st-ink);font:800 .9375rem/1.2 var(--font);letter-spacing:0;text-transform:none}
@c .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
@c .cd-sign{display:flex;flex-direction:column;align-items:center;gap:.75rem;margin-block:4rem 0;padding:2rem 1.5rem;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r);background:var(--st-a3);box-shadow:var(--nc-sh);text-align:center}
@c .cd-sign svg{display:none}
@c .cd-sign b{font:800 clamp(2rem,4.4vw,3.25rem)/1 var(--nc-disp);font-style:normal;letter-spacing:-.015em;color:var(--st-ink)}
@c .cd-sign span{color:var(--st-ink);font:800 1rem/1.2 var(--font);letter-spacing:0;text-transform:none}
@c .cd-foot{width:100%;max-width:none;margin:4rem 0 0;padding:1.1rem var(--gutter);border-top:var(--nc-bd) solid var(--st-line);background:var(--st-a1);color:var(--st-ink);font:800 1.125rem/1.2 var(--nc-disp);letter-spacing:0;text-transform:none}
@c .cd-choices{gap:1.25rem}
@c .cd-choice{padding:1.25rem;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r-sm);background:var(--st-surface);box-shadow:var(--nc-sh-sm)}
@c .cd-choice b{font:800 1.375rem/1.15 var(--nc-disp);color:var(--st-ink)}
@c .cd-choice span{color:var(--st-muted)}
@c .cd-choice[aria-pressed=true]{background:var(--st-a4);box-shadow:var(--nc-sh)}
@c .cd-choice[aria-pressed=true] span{color:var(--st-ink)}
@c .fld .lbl{color:var(--st-ink);font:800 1rem/1.2 var(--font);letter-spacing:0;text-transform:none}
@c .inp{min-height:3.25rem;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r-sm);background:var(--st-surface);color:var(--st-ink);font-weight:600;box-shadow:var(--nc-sh-sm)}
@c .acts .btn,@c .btn.lg{width:auto;min-height:3.5rem;padding:0 2rem;background:var(--st-action);color:var(--st-on-action);font:800 1.125rem/1.1 var(--nc-disp)}
@container (max-width:40rem){@st .app.cd[data-look] .cd-ebar{flex-wrap:nowrap}@st .app.cd[data-look] .cd-ebar .btn{white-space:nowrap}@st .app.cd[data-look] .cd-mono span{font-size:1.25rem}@st .app.cd[data-look] .cd-elinks{display:none}@st .app.cd[data-look] .cd-mono span{font-size:1.375rem}@st .app.cd[data-look] .cd-ebar .btn{min-height:2.5rem;padding:0 1rem;font-size:.9375rem}@st .app.cd[data-look] .clock{gap:.5rem}@st .app.cd[data-look] .clock>div{min-height:5rem;padding:.5rem .25rem;border-radius:14px}@st .app.cd[data-look] .clock span{font-size:.75rem}}
@container (max-width:56rem){@st .app.cd[data-look] .cd-ch{grid-template-columns:minmax(0,1fr);gap:1.5rem;padding-top:3rem}}
@container (max-width:36rem){@st .app.cd[data-look] .sched .row{grid-template-columns:minmax(0,1fr);gap:.5rem}}
`

const ncBlogCSS = `
@st .app:has(.bp) .tb{height:auto;padding:1.25rem max(var(--gutter),calc(50% - 34.75rem));gap:.75rem 1rem}
@st .app:has(.bp) .tb .brand span{font:800 1.75rem/1 var(--nc-disp);letter-spacing:-.03em;text-transform:none}
@st .app:has(.bp) .tb nav{margin-inline:0 auto}
@st .app:has(.bp) .tb nav a{height:auto;padding:.5rem 1.125rem;border:var(--nc-bd) solid var(--st-line);background:var(--st-surface);color:var(--st-ink);font-size:1rem;font-weight:700}
@st .app:has(.bp) .tb nav a.on{background:var(--st-a3);border-color:var(--st-line)}
@st .app:has(.bp) .mn{padding:0 var(--gutter) 0}
@st .app .tbi{margin-left:auto}
@st .app .sq{width:2.5rem;height:2.5rem;border:var(--nc-bd) solid var(--st-line);border-radius:50%;background:var(--st-surface);color:var(--st-ink);box-shadow:0 4px 0 var(--st-line)}
@st .app .sq:hover{background:var(--st-a2)}
@b{max-width:69.5rem}
@b>.nc-hero+*{margin-top:3.5rem}
@b .fr{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.6fr);gap:1.75rem;margin-top:3.5rem}
@b .fr .pl,@b .cards .pl,@b .ar>.pl,@b .fig .pl{border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r);box-shadow:var(--nc-sh)}
@b .pl g[filter]{filter:none}
@b .pl [fill^="url(#h"]{display:none}
@b .pl [class^="g"]{stroke:none}
@b .pl .g0,@b .pl .g4,@b .pl .g8{fill:var(--st-a1)}
@b .pl .g1,@b .pl .g5{fill:var(--st-a2)}
@b .pl .g2,@b .pl .g6{fill:var(--st-a4)}
@b .pl .g3,@b .pl .g7{fill:var(--st-a3)}
@b .pl [class^="s"]{stroke:var(--st-line);stroke-width:3px;vector-effect:non-scaling-stroke;mix-blend-mode:normal}
@b .pl .s0,@b .pl .s2,@b .pl .s4,@b .pl .s6,@b .pl .s8,@b .pl .s10{fill:var(--st-line)}
@b .pl .s1,@b .pl .s3,@b .pl .s5,@b .pl .s7,@b .pl .s9{fill:var(--st-surface)}
@b .fr .ft{padding:1.75rem;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r);background:var(--st-surface);box-shadow:var(--nc-sh);font-family:var(--font)}
@b .fr h2{max-width:none;font:800 clamp(1.75rem,3vw,2.5rem)/1.05 var(--nc-disp);letter-spacing:-.01em}
@b .fr .deck{max-width:none;margin-top:1rem;color:var(--st-ink);font-size:1.125rem}
@b .fr .btn.chip{margin-top:1.5rem;min-height:2.75rem;background:var(--st-a3);font-size:1rem}
@b .mr{display:flex;align-items:center;gap:.75rem;margin-bottom:.75rem;color:var(--st-ink);font:800 .9375rem/1.2 var(--font)}
@b .mr .more{display:none}
@b .pg{padding-top:1.5rem}
@b .cnt2{color:var(--st-ink);font:800 .9375rem var(--font)}
@b .idx{margin-top:4.5rem}
@b .stat{padding-bottom:1rem;border-bottom:var(--nc-bd) solid var(--st-line);color:var(--st-ink);font:800 1rem/1.2 var(--font);letter-spacing:0;text-transform:none}
@b .stat b{font:800 1.5rem/1 var(--nc-disp)}
@b .ctl{min-height:2.5rem;padding:0 1rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);color:var(--st-ink);font:700 .9375rem var(--font)}
@b .ctl.srch{min-width:14rem}
@b .cards{margin-top:2.5rem;gap:1.75rem;align-items:stretch}
@b .story{overflow:hidden;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r);background:var(--st-surface);box-shadow:var(--nc-sh);cursor:default}
@b .story .pl{order:-1;border:0;border-bottom:var(--nc-bd) solid var(--st-line);border-radius:0;box-shadow:none}
@b .story .mr{order:0;margin:1rem 1.25rem 0}
@b .story :is(h2,h3){order:1;max-width:none;margin:.5rem 1.25rem 0;padding-bottom:1.25rem;font:800 1.5rem/1.1 var(--nc-disp);letter-spacing:-.01em}
@b .story .deck{order:2;margin:0 1.25rem 1.25rem;color:var(--st-muted)}
@b .bf{margin:5rem calc(50% - 50vw) 0;padding:1.5rem max(var(--gutter),calc(50vw - 34.75rem));border:0;border-top:var(--nc-bd) solid var(--st-line);background:var(--st-a1);color:var(--st-ink);font:800 1.125rem/1.2 var(--nc-disp);letter-spacing:0}
@b .bf>span,@b .bf a{color:var(--st-ink);font-weight:800}
@b .toc{position:static;height:auto;margin:1.5rem 0 2.5rem;padding:.75rem 1.25rem;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r-sm);background:var(--st-a3);box-shadow:var(--nc-sh-sm);font:800 1rem var(--font)}
@b .ah{padding-top:1.5rem}
@b .ah h1{font:800 clamp(2.5rem,5.6vw,4.5rem)/1 var(--nc-disp);letter-spacing:-.02em}
@b .ah .eyb{display:inline-block;padding:.25rem .875rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);color:var(--st-ink);font:800 .9375rem var(--font);letter-spacing:0;text-transform:none}
@b .ar{gap:2.5rem}
@b .bdy .copy{padding:2rem;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r);background:var(--st-surface);box-shadow:var(--nc-sh);font-family:var(--font)}
@b .copy p{font-size:1.125rem;line-height:1.55;color:var(--st-ink)}
@b .copy h2{font:800 clamp(1.75rem,3vw,2.25rem)/1.05 var(--nc-disp);letter-spacing:-.01em}
@b .side{font-family:var(--font)}
@b .side>div{margin-bottom:1rem;padding:.75rem 1rem;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r-sm);background:var(--st-surface);box-shadow:var(--nc-sh-sm)}
@b .side dt{font-weight:800;color:var(--st-ink)}
@b .side dd{color:var(--st-ink)}
@b .thr{max-width:none;margin-top:2rem}
@container (max-width:48rem){@st .app .bp .fr{grid-template-columns:minmax(0,1fr)}@st .app .bp .fr .ft{order:2}}
`

const ncPortfolioCSS = `
@p{max-width:69.5rem}
@st .app:has(.pf) .mn{padding:0 var(--gutter)}
@p>.nc-hero+*{margin-top:3.5rem}
@p .work{gap:1.75rem}
@p .tile{display:flex;flex-direction:column;overflow:hidden;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r);background:var(--st-surface);box-shadow:var(--nc-sh);transition:transform .12s,box-shadow .12s}
@p .tile:hover{transform:translateY(3px);box-shadow:0 3px 0 var(--st-line)}
@p .tile .pl,@p .tile>svg{border-bottom:var(--nc-bd) solid var(--st-line);border-radius:0}
@p .tile h2{margin:1rem 1.25rem 0;font:800 1.5rem/1.1 var(--nc-disp);letter-spacing:-.01em}
@p .tile p{margin:.25rem 1.25rem 0;color:var(--st-muted);font-size:1rem}
@p .tile .stamp{align-self:flex-start;margin:.75rem 1.25rem 1.25rem;padding:.25rem .875rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-a3);color:var(--st-ink);font-weight:800;font-size:.875rem}
@p .tile:nth-child(4n+2) .stamp{background:var(--st-a2)}
@p .tile:nth-child(4n+3) .stamp{background:var(--st-a4)}
@p .tile:nth-child(4n+4) .stamp{background:var(--st-a1)}
@p .wd{position:static;align-self:flex-start;margin:2.5rem 0 0;padding:.5rem 1.125rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);color:var(--st-ink);box-shadow:var(--nc-sh-sm);font-weight:700;transform:none}
@p .wd b{font-weight:800}
@p .pff{margin:3rem calc(50% - 50vw) 0;padding:2rem max(var(--gutter),calc(50vw - 34.75rem)) 1.5rem;border-top:var(--nc-bd) solid var(--st-line);background:var(--st-a1);color:var(--st-ink)}
@p .pff .fw text{fill:var(--st-ink);font-family:var(--nc-disp);font-weight:800}
@p .pff .fl{color:var(--st-ink);font:800 1rem var(--font)}
@p .pff .fl span,@p .pff .fl a{color:var(--st-ink)}
@p .pff a{color:var(--st-ink)}
@p .hero-plate,@p .pair>.pl,@p .pair>svg{overflow:hidden;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r);box-shadow:var(--nc-sh)}
@p .facts{gap:1.25rem}
@p .facts>div{padding:1rem 1.25rem;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r-sm);background:var(--st-surface);box-shadow:var(--nc-sh-sm)}
@p .facts dt{color:var(--st-ink);font-weight:800}
@p .facts dd{font:800 1.25rem/1.2 var(--nc-disp);color:var(--st-ink)}
@p .tags li{padding:.25rem .875rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-a3);color:var(--st-ink);font-weight:800}
@p .pair{gap:1.75rem}
@p .dsc .cnt{color:var(--st-ink)}
`

const ncGameCSS = `
@a .page[data-layout^=game] .ph{padding-bottom:1.25rem;border-bottom:var(--nc-bd) solid var(--st-line)}
@a .page[data-layout^=game] .ph h1{font:800 clamp(2rem,4vw,3rem)/1 var(--nc-disp);letter-spacing:-.02em}
@a .page[data-layout^=game] .ph .eyb{display:inline-block;padding:.25rem .875rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);color:var(--st-ink);font:800 .9375rem/1.2 var(--font)}
@a .page[data-layout^=game] .ph .sub{color:var(--st-ink);font-size:1.125rem}
@a .bar{height:1.25rem;border:var(--nc-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface)}
@a .bar i{border-radius:999px;background:var(--st-a4)}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-ink);font-weight:800}
@a .gm .board{gap:.75rem}
@a .cell{border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r-sm);background:var(--st-surface);box-shadow:var(--nc-sh-sm);transition:transform .12s,box-shadow .12s}
@a .cell:hover{background:var(--st-a2)}
@a .cell:active{transform:translateY(4px);box-shadow:0 0 0 var(--st-line)}
@a .cell.lit{background:var(--st-a1);box-shadow:var(--nc-sh)}
@a .hud .row,@a .ctl .rows .row{padding:.75rem 1rem;border:var(--nc-bd) solid var(--st-line);border-radius:var(--nc-r-sm);background:var(--st-surface);box-shadow:var(--nc-sh-sm)}
@a .ctl .rows{display:flex;flex-direction:column;gap:1rem;border-top:0}
@a .hud .big{font:800 2rem/1 var(--nc-disp);letter-spacing:-.02em;color:var(--st-ink)}
@a .rank{color:var(--st-ink);font-weight:800}
@a .gcab{border:var(--nc-bd) solid var(--st-line);background:var(--st-surface);box-shadow:var(--nc-sh)}
@a .gbg,@a .ghud,@a .gstage{border-color:var(--st-line);background:var(--st-a2)}
@a .gbar{border:var(--nc-bd) solid var(--st-line);background:var(--st-surface)}
@a .gbar i{background:var(--st-a1)}
@a .gtit h1{font:800 2.5rem/1 var(--nc-disp)}
`
