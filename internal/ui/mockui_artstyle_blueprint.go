package ui

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Blueprint and technical drawing, drawn after design/mock-references/art-styles.md section 4.10 and its proof page blueprint.html: a cobalt
// drawing sheet with a two-level grid, white linework, a sheet frame with + registration marks, dimension lines with arrowheads, mono
// uppercase labels as data (a drawing number, a revision), serif display, a parts list of drawing windows over spec lists, a bill of
// materials with one inverted row, a title block, and one orange annotation.
//
// The ground follows the project: a dark theme draws the cobalt sheet with white linework, a light one the paper variant (warm paper,
// ink-blue linework), same layout. The blue is the project's own when it has one; the orange is the project's Primary when that is not
// a blue, else the recipe's.

func init() {
	registerStyle(artStyle{
		ID:     "blueprint",
		Tokens: bpTokens,
		CSS:    bpCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   bpLandingHero,
			"shop":      bpShopHero,
			"countdown": bpCountdownHero,
			"blog":      bpBlogHero,
			"portfolio": bpPortfolioHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "dimension lines end in arrowheads: they are the drawing's own notation, drawn in the hero's SVG, and the style adds no arrow to a button or a link; the shop's calm flavour and the blog's paper flavour also draw chrome (pager, filter chevrons) that the house look draws as other flavours",
			slopCards:  "a drawing is made of bordered things: sheets, parts, rows of a bill of materials and title blocks all carry the 1px line; the lint counts containers, the recipe asks for them",
			slopTilt:   "not the style's: the product drawings and the plate art carry rotated shapes in the template's own inline SVG; the style's CSS tilts nothing",
		},
	})
}

var bpScopes = map[string]string{
	"a": "@st .app",
	"s": "@st .app.shop[data-flavour]",
	"c": "@st .app.cd[data-look]",
	"b": "@st .app .bp",
	"p": "@st .app .pf",
	"d": "@st .app[data-shell]",
	"x": "@st .app.px",
}

var bpScopeRe = regexp.MustCompile(`@([asbcpdx])([ {,.:\[])`)

func bpCSS(c *mockCtx) string {
	css := bpBaseCSS + bpLandingCSS + bpShopCSS + bpCountdownCSS + bpContentCSS + bpAppCSS + bpGameCSS
	ini := bpInitials(c.spec.Brand)
	d := bpDrawings(c.tok.Ink)
	r := strings.NewReplacer(
		"{{SERIF}}", fontStacks["serif"], "{{SANS}}", fontStacks["sans"], "{{MONO}}", fontStacks["mono"],
		"{{INI}}", ini,
	)
	css = r.Replace(css)
	css = fmt.Sprintf("@st{--bp-d1:%s;--bp-d2:%s;--bp-d3:%s}", d[0], d[1], d[2]) + css
	return bpScopeRe.ReplaceAllStringFunc(css, func(m string) string { return bpScopes[m[1:2]] + m[2:] })
}

// bpInitials is the drawing number's prefix: the capitals of the project's name, at most three.
func bpInitials(brand string) string {
	var b strings.Builder
	for _, w := range strings.Fields(brand) {
		for _, r := range w {
			if unicode.IsLetter(r) {
				b.WriteRune(unicode.ToUpper(r))
				break
			}
		}
		if b.Len() >= 3 {
			break
		}
	}
	if b.Len() == 0 {
		return "DW"
	}
	return strings.NewReplacer(`"`, "", `\`, "").Replace(b.String())
}

// ---------- tokens ----------

func bpHueGap(a, b float64) float64 {
	d := math.Abs(a - b)
	return math.Min(d, 360-d)
}

// bpTokens is the drawing sheet. Dark theme: the cobalt of the recipe (the project's own blue when it has one), white ink. Light theme:
// warm paper with ink-blue ink. The orange annotation is the project's Primary when its hue is at least 50 degrees from the blue,
// else the recipe's 19 degrees; it is a fill and a stroke, never body text, and holds 3:1 on the sheet.
func bpTokens(th rolecontext.MockTheme) styleTokens {
	dark := readableOn(th.Background) == "#ffffff"
	hsl := func(h, s, l float64) string { return hexOfHSL(math.Mod(h+360, 360)/360, s, l) }
	blue := 224.0
	for _, hex := range []string{th.Secondary, th.Primary, th.Accent, th.Background} {
		if h, s, _ := hslOf(hex); s >= .4 && h*360 >= 200 && h*360 <= 262 {
			blue = h * 360
			break
		}
	}
	orange := 19.0
	if h, s, _ := hslOf(th.Primary); s >= .5 && bpHueGap(h*360, blue) >= 50 {
		orange = h * 360
	}
	var t styleTokens
	if dark {
		t.Bg = hsl(blue, .85, .42)
		for l := .42; rolecontext.Contrast("#ffffff", t.Bg) < 8 && l > .2; l -= .01 {
			t.Bg = hsl(blue, .85, l)
		}
		t.Surface = mix(t.Bg, hsl(blue, .9, .25), .42)
		t.Ink = "#ffffff"
		t.Muted = holdOn(mix("#ffffff", t.Bg, .18), 6.5, t.Bg, t.Surface, mix(t.Bg, "#ffffff", .3))
		t.Line = mix(t.Bg, t.Ink, .55)
		t.Action = hsl(orange, .95, .62)
		for l := .62; rolecontext.Contrast(t.Action, t.Bg) < 3.4 && l < .9; l += .02 {
			t.Action = hsl(orange, .95, l)
		}
	} else {
		t.Bg = hsl(40, .22, .93)
		t.Ink = holdOn(hsl(blue, .85, .42), 8, t.Bg)
		t.Surface = mix(t.Bg, t.Ink, .05)
		t.Ink = holdOn(t.Ink, 8, t.Bg, t.Surface)
		t.Muted = holdOn(mix(t.Ink, t.Bg, .22), 6.5, t.Bg, t.Surface, mix(t.Bg, t.Ink, .3))
		t.Line = mix(t.Bg, t.Ink, .55)
		t.Action = hsl(orange, .95, .5)
		for l := .5; rolecontext.Contrast(t.Action, t.Bg) < 3 && l > .3; l -= .02 {
			t.Action = hsl(orange, .95, l)
		}
	}
	t.A1, t.A2, t.A3, t.Link = t.Action, t.Ink, t.Muted, t.Ink
	t.Extra = map[string]string{"hl": t.Ink, "on-hl": t.Bg}
	return t.finish()
}

// bpDrawings are the three object drawings of the parts list, as CSS background images in the sheet's ink: the orange annotation belongs to
// the hero's drawing alone, so a viewport never holds more than one.
func bpDrawings(ink string) [3]string {
	g := func(inner string) string {
		return dataURI(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 60" fill="none" stroke="` + ink + `" stroke-width="1.6" stroke-linejoin="round" stroke-linecap="round">` + inner + `</svg>`)
	}
	o := `stroke-width="2.6"`
	return [3]string{
		g(`<path d="M14 46C12 24 34 12 60 12S108 24 106 46Z"/><path d="M34 34l12-6M54 30l14-4M74 34l12-6" ` + o + `/><path d="M14 54H106" stroke-width=".9"/>`),
		g(`<path d="M20 50V32a40 26 0 0 1 80 0v18z"/><path d="M60 6v44" stroke-dasharray="4 3" stroke-opacity=".6"/><circle cx="60" cy="30" r="3" ` + o + `/><path d="M20 56H100" stroke-width=".9"/>`),
		g(`<circle cx="42" cy="28" r="14"/><circle cx="78" cy="28" r="14"/><circle cx="60" cy="44" r="14"/><circle cx="60" cy="34" r="2" fill="` + ink + `" stroke="none"/>`),
	}
}

// ---------- heroes ----------

// bpDrawing is the hero sheet's drawing: a loaf section, an arch or three circles, chosen by the project's name, with dimension lines
// labelled A and B and a callout C to the first part. Strokes are the sheet's ink; the one orange stroke is the annotation.
func bpDrawing(seed uint32, label string) string {
	const mono = `font-family="ui-monospace,monospace" font-size="13"`
	dimH := `<path d="M70 252V270M450 252V270M70 262H450" stroke-width="1.2"/><path d="M70 262l10-4v8zM450 262l-10-4v8z" fill="currentColor" stroke="none"/><text x="260" y="256" ` + mono + ` text-anchor="middle">A</text>`
	dimV := `<path d="M486 90H504M486 220H504M496 90V220" stroke-width="1.2"/><path d="M496 90l-4 10h8zM496 220l-4-10h8z" fill="currentColor" stroke="none"/><text x="500" y="162" ` + mono + ` text-anchor="middle" transform="rotate(-90 500 162) translate(0 -8)">B</text>`
	call := `<path d="M200 142L120 70H70" stroke-width="1.2"/><circle cx="200" cy="142" r="3" fill="currentColor" stroke="none"/><text x="30" y="62" ` + mono + `>C</text>`
	corners := `<path d="M30 20H60M30 20V50" stroke-width="2"/><path d="M490 310H460M490 310V280" stroke-width="2"/>`
	var body string
	switch seed % 3 {
	case 0:
		body = `<g stroke-opacity=".5" stroke-dasharray="6 5"><path d="M30 190H490"/><path d="M260 40V300"/></g><path d="M70 220C60 140 130 90 260 90C390 90 460 140 450 220Z" stroke-width="2.4"/><path d="M70 220H450" stroke-width="2.4"/><path class="o" d="M150 168l50-26M230 152l56-20M310 168l56-24" stroke-width="3"/><circle cx="260" cy="190" r="38" stroke-opacity=".6" stroke-dasharray="4 4"/>`
	case 1:
		body = `<g stroke-opacity=".5" stroke-dasharray="6 5"><path d="M30 190H490"/><path d="M260 40V300"/></g><path d="M70 220V150a190 100 0 0 1 380 0V220Z" stroke-width="2.4"/><path d="M110 220V160a150 70 0 0 1 300 0V220" stroke-opacity=".6"/><path class="o" d="M240 90h40M260 80v20" stroke-width="3"/><circle cx="260" cy="190" r="38" stroke-opacity=".6" stroke-dasharray="4 4"/>`
	default:
		body = `<g stroke-opacity=".5" stroke-dasharray="6 5"><path d="M30 190H490"/><path d="M260 40V300"/></g><circle cx="200" cy="170" r="50" stroke-width="2.4"/><circle cx="320" cy="170" r="50" stroke-width="2.4"/><circle cx="260" cy="120" r="50" stroke-width="2.4"/><circle class="o" cx="260" cy="155" r="6" stroke-width="3"/>`
	}
	return `<svg viewBox="0 0 520 330" fill="none" stroke="currentColor" stroke-width="1.6" role="img" aria-label="` + esc(label) + `">` + body + dimH + dimV + call + corners + `</svg>`
}

// bpFacts is the drawing's words: the number and revision, the caption and the sheet count, all made of the project's name and its screens.
func bpFacts(c *mockCtx) (tag, left, right, label string) {
	ini := bpInitials(c.spec.Brand)
	tag = fmt.Sprintf("Drawing %s-%02d · Rev %c", ini, c.idx+1, 'A'+rune(min(c.idx, 25)))
	left = c.scr.Eyebrow
	if left == "" {
		left = c.spec.Brand
	}
	right = fmt.Sprintf("Sheet %d of %d", c.idx+1, max(len(c.spec.Screens), 1))
	first := ""
	if len(c.scr.Items) > 0 {
		first = ", with a note on the first part, " + c.scr.Items[0].Title
	}
	label = "Technical drawing for " + c.spec.Brand + ": the object in section, with dimensions A and B" + first
	return
}

func bpSheet(c *mockCtx, extra string) string {
	_, left, right, label := bpFacts(c)
	return `<figure class="bp-sheet">` + bpDrawing(brandSeed(c.spec.Brand), label) + extra + `<figcaption class="bp-cap"><span>` + esc(left) + `</span><span>` + esc(right) + `</span></figcaption></figure>`
}

func bpTagLine(c *mockCtx) string {
	tag, _, _, _ := bpFacts(c)
	return `<p class="bp-dno">` + esc(tag) + `</p>`
}

func bpLandingHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="lp-hero bp-hero" data-k="hero"><div class="bp-copy">` + bpTagLine(c))
	fmt.Fprintf(&b, `<h1 class="display">%s</h1>%s`, esc(s.Headline), pText(s.Tagline, "lede"))
	b.WriteString(c.ctaButton("lg") + `</div>` + bpSheet(c, "") + `</header>`)
	return b.String()
}

func bpShopHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="sp bp-sp" data-k="header"><div class="hd bp-copy">` + bpTagLine(c))
	fmt.Fprintf(&b, `<div class="ttl"><h1>%s</h1></div>`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="sub">%s</p>`, esc(s.Tagline))
	}
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(c.screenLink("link bp-go", cart, esc(s.Cta)))
		} else {
			fmt.Fprintf(&b, `<span class="link bp-go">%s</span>`, esc(s.Cta))
		}
	}
	b.WriteString(`</div>` + bpSheet(c, "") + `</header>`)
	return b.String()
}

// bpCountdownHero is the masthead: the drawing tag, the event and the date at the left, and a sheet with four dimensioned readouts and the
// title block at the right. The clock is the template's own, so the script that ticks it finds the same hooks.
func bpCountdownHero(c *mockCtx) string {
	s := c.scr
	l, t := c.cdLook(), c.countdownTarget()
	h1, ledes := c.cdNames()
	date := t.Format("2 January 2006")
	_, left, right, _ := bpFacts(c)
	cell := func(k, v string) string {
		return `<div><small>` + esc(k) + `</small>` + esc(v) + `</div>`
	}
	block := cell("Date", date) + cell("Time", t.Format("15:04"))
	if place(s.Tagline) {
		block += cell("Place", s.Tagline)
	}
	block += cell("Drawing", fmt.Sprintf("%s-%02d", bpInitials(c.spec.Brand), c.idx+1))
	var b strings.Builder
	b.WriteString(`<header class="cd-mast bp-cd" data-k="hero"><div class="bp-copy">` + bpTagLine(c) + h1 + fmt.Sprintf(`<p class="cd-date">%s</p>`, esc(date)))
	for _, lede := range ledes {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(lede))
	}
	if len(s.Items) > 0 {
		b.WriteString(`<a class="cd-begin" href="#schedule">Begin</a>`)
	}
	b.WriteString(`</div><figure class="bp-sheet bp-clk">` + c.cdClock(l, t) + `<div class="bp-block">` + block + `</div><figcaption class="bp-cap"><span>` + esc(left) + `</span><span>` + esc(right) + `</span></figcaption></figure></header>`)
	return b.String()
}

func bpBlogHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="bh bp-bh" data-k="header">` + bpTagLine(c))
	fmt.Fprintf(&b, `<h1>%s</h1>`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(s.Tagline))
	}
	if featured := blogFlavour(c.spec.Mood) == flPaper && len(s.Items) >= 3; !featured && s.Cta != "" {
		fmt.Fprintf(&b, `<div class="acts-row"><button type="button" class="btn ghost chip">%s</button></div>`, esc(s.Cta))
	}
	b.WriteString(`</header>`)
	return b.String()
}

func bpPortfolioHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="pfh bp-pfh" data-k="header">` + bpTagLine(c))
	fmt.Fprintf(&b, `<h1 class="display">%s</h1><div class="pfd">`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="cnt">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(ghostIf(s.Cta) + `</div></header>`)
	return b.String()
}

// ---------- the skin ----------

const bpBaseCSS = `
@st{--font:{{SANS}};--ui:{{SANS}};--r:0;--r-sm:0;--on-p:var(--st-on-action);--field:var(--st-surface);--glass:transparent;--wide:72rem;--bp-sans:{{SANS}};--bp-serif:{{SERIF}};--bp-mono:{{MONO}};--bp-line:color-mix(in srgb,var(--st-ink) 55%,transparent);--bp-faint:color-mix(in srgb,var(--st-ink) 16%,transparent);--bp-dash:1px dashed color-mix(in srgb,var(--st-ink) 35%,transparent);color-scheme:light dark;background-color:var(--st-bg);color:var(--st-ink);font:400 1.0625rem/1.6 var(--bp-sans);-webkit-font-smoothing:antialiased;background-image:linear-gradient(var(--bp-faint) 1px,transparent 1px),linear-gradient(90deg,var(--bp-faint) 1px,transparent 1px),linear-gradient(color-mix(in srgb,var(--st-ink) 7%,transparent) 1px,transparent 1px),linear-gradient(90deg,color-mix(in srgb,var(--st-ink) 7%,transparent) 1px,transparent 1px);background-size:120px 120px,120px 120px,24px 24px,24px 24px;background-position:-1px -1px}
@st *,@st *::before,@st *::after{border-radius:0!important}
@a{background:transparent;color:var(--st-ink)}
@a a:focus-visible,@a button:focus-visible,@a summary:focus-visible,@a input:focus-visible{outline:2px dashed var(--st-ink);outline-offset:4px}
@a h1,@a h2,@a h3{font-family:var(--bp-serif);font-weight:500;color:var(--st-ink);letter-spacing:-.02em;text-wrap:balance}
@a h1{font-size:clamp(2.75rem,1.4rem + 5.4vw,5.75rem);line-height:.98;letter-spacing:-.03em;overflow-wrap:anywhere}
@a h2{font-size:clamp(1.75rem,3.8vw,2.75rem);line-height:1.05}
@a h3{font-size:1.5rem;line-height:1.1;letter-spacing:-.01em}
@a .lede,@a .sub,@a .cnt{color:var(--st-muted);font-family:var(--bp-sans);font-style:normal;font-size:1.1875rem}
@a .eyb,@a .lbl,@a .bp-dno{color:var(--st-muted);font-family:var(--bp-mono);font-size:.8125rem;font-weight:500;font-style:normal;letter-spacing:.04em;text-transform:uppercase}
@a .bp-dno{margin:0 0 .75rem}
@a .price,@a .num{font-family:var(--bp-mono);font-weight:500;font-variant-numeric:tabular-nums}
@a a{color:inherit}
@a .tb{position:static;display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 2rem;width:calc(100% - 2 * var(--gutter));max-width:72rem;height:auto;min-height:0;margin:0 auto;padding:1.25rem 0;overflow:visible;mask:none;animation:none;border:0;border-bottom:1px solid var(--bp-line);background:transparent;color:var(--st-ink)}
@a .brand,@a .tb .brand{gap:.6rem;padding:0;background:none;color:var(--st-ink)}
@a .brand i{display:block;flex:none;position:relative;width:1.25rem;height:1.25rem;border:2px solid var(--st-ink);border-radius:50%!important;background:transparent;font-size:0;color:var(--st-ink)}
@a .brand i::after{content:"";position:absolute;inset:3px;background:var(--st-action);border-radius:50%!important}
@a .brand span,@a .tb .brand span{font:700 1.125rem/1.2 var(--bp-sans);letter-spacing:-.01em;text-transform:none;color:var(--st-ink)}
@a .tb nav{display:flex;flex:0 1 auto;flex-wrap:wrap;gap:.25rem 1.75rem;justify-content:flex-end;margin:0 0 0 auto;min-width:0;overflow:visible;mask:none}
@a .tb nav a{height:auto;padding:.25rem 0;border:0;background:none;color:var(--st-ink);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase;text-decoration:none;box-shadow:none}
@a .tb nav a:hover{text-decoration:underline;text-underline-offset:.3em}
@a .tb nav a.on{box-shadow:0 1px 0 var(--st-ink)}
@a .tb nav a.on::before,@a .tb nav a.on::after{display:none}
@a .btn{display:inline-flex;align-items:center;justify-content:center;gap:.75rem;height:auto;min-height:0;padding:.95rem 1.5rem;border:1px solid var(--st-ink);border-radius:4px!important;background:var(--st-action);color:var(--st-on-action);font:700 1rem/1.3 var(--bp-sans);letter-spacing:0;text-transform:none;box-shadow:none;white-space:normal;text-align:center}
@a .btn svg,@a .link svg{display:none}
@a .btn:hover{background:var(--st-ink);color:var(--st-bg);filter:none}
@a .btn.ghost,@a .btn.chip{background:transparent;color:var(--st-ink)}
@a .btn.ghost:hover,@a .btn.chip:hover{background:var(--st-ink);color:var(--st-bg)}
@a .link{color:var(--st-ink);text-decoration:underline;text-underline-offset:.3em}
@a .sq,@a .ctl,@a .tf,@a .inp,@a .qty,@a .lq,@a .nlf,@a .pill span{border:1px solid var(--bp-line);background:var(--st-surface);color:var(--st-ink);font-family:var(--bp-mono);box-shadow:none}
@a .bp-hero,@a .bp-sp,@a .bp-cd{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.1fr);gap:2.5rem;align-items:center;padding:4rem 0 4.5rem}
@a .bp-copy{display:flex;flex-direction:column;align-items:flex-start;min-width:0}
@a .bp-copy h1{max-width:12ch;margin:0}
@a .bp-copy .lede,@a .bp-copy .sub{max-width:28rem;margin:1.5rem 0 0}
@a .bp-copy .btn,@a .bp-go,@a .cd-begin{margin-top:2rem}
@a .bp-sheet{position:relative;margin:0;padding:1rem;border:1px solid var(--bp-line);background:color-mix(in srgb,var(--st-surface) 70%,transparent);color:var(--st-ink)}
@a .bp-sheet::before,@a .bp-sheet::after{content:"+";position:absolute;font:400 1.25rem/1 var(--bp-mono);color:var(--st-ink)}
@a .bp-sheet::before{left:-.45rem;top:-.7rem}
@a .bp-sheet::after{right:-.45rem;bottom:-.7rem}
@a .bp-sheet svg{display:block;width:100%;height:auto}
@a .bp-sheet svg text{fill:currentColor;stroke:none}
@a .bp-sheet svg .o{stroke:var(--st-action)}
@a .bp-cap{display:flex;justify-content:space-between;gap:1rem;padding-top:.75rem;color:var(--st-muted);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@a .bp-go{text-decoration:none;display:inline-flex;align-items:center;justify-content:center;padding:.95rem 1.5rem;border:1px solid var(--st-ink);border-radius:4px!important;background:var(--st-action);color:var(--st-on-action);font:700 1rem/1.3 var(--bp-sans);text-decoration:none}
@a a.bp-go:hover{background:var(--st-ink);color:var(--st-bg)}
@media (prefers-reduced-motion:no-preference){@st .bp-sheet svg path.o{stroke-dasharray:240;animation:bp-draw 1.6s ease-out both}@keyframes bp-draw{from{stroke-dashoffset:240}}}
@media (max-width:48rem){@st .app .bp-hero,@st .app .bp-sp,@st .app .bp-cd{grid-template-columns:minmax(0,1fr);gap:2rem;padding:2.5rem 0 3rem}}
@media (forced-colors:active){@a .btn,@a .bp-go{border:1px solid ButtonText}}
`

const bpLandingCSS = `
@a .lp-mn{padding:0 var(--gutter)}
@a .lp{max-width:72rem}
@a .lp-tb .tbr{display:none}
@a .lp-tb .lp-next{padding:0;min-height:0;border:0;box-shadow:none;background:none;color:var(--st-ink);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase;text-decoration:none}
@a .lp>*+*{margin-top:4rem}
@a .lp>.bp-hero+*{margin-top:0}
@a .points{gap:1.5rem;counter-reset:bp}
@a .pt:nth-child(n){position:relative;display:flex;flex-direction:column;gap:0;min-height:0;padding:0 0 1.25rem;border:1px solid var(--bp-line);background:color-mix(in srgb,var(--st-surface) 70%,transparent);box-shadow:none;cursor:default;counter-increment:bp}
@a .pt::before{content:"";order:-2;display:block;aspect-ratio:16/10;margin-bottom:1rem;border-bottom:1px solid var(--bp-line);background-color:transparent;background-image:var(--bp-d1),linear-gradient(var(--bp-faint) 1px,transparent 1px);background-size:68% auto,100% 20px;background-position:center,0 0;background-repeat:no-repeat,repeat}
@a .pt:nth-child(3n+2)::before{background-image:var(--bp-d2),linear-gradient(var(--bp-faint) 1px,transparent 1px)}
@a .pt:nth-child(3n+3)::before{background-image:var(--bp-d3),linear-gradient(var(--bp-faint) 1px,transparent 1px)}
@a .pt .idx{order:-1;margin:0 1.125rem;color:var(--st-muted);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-indent:0}
@a .pt .idx::before{content:"{{INI}}-"}
@a .pt h3{margin:.25rem 1.125rem 0}
@a .pt p{margin:.75rem 1.125rem 0;padding:.5rem 0 0;border-top:1px solid var(--bp-line);color:var(--st-muted);font-size:1rem}
@a .plans{display:block;border:1px solid var(--bp-line);background:color-mix(in srgb,var(--st-surface) 70%,transparent);counter-reset:bp}
@a .plan{display:grid;grid-template-columns:4rem minmax(0,1.1fr) minmax(0,2fr) auto auto;gap:.5rem 1.25rem;align-items:baseline;min-height:0;padding:.9rem 1.125rem;border:0;border-bottom:1px solid var(--bp-line);background:transparent;box-shadow:none;cursor:default;counter-increment:bp}
@a .plan:nth-child(n){background:transparent}
@a .plan:last-child{border-bottom:0}
@a .plan::before{content:"{{INI}}-" counter(bp,decimal-leading-zero);color:var(--st-muted);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em}
@a .plan h3{margin:0;font-size:1.5rem}
@a .plan p{grid-column:3;grid-row:1;margin:0;color:var(--st-muted);font-size:1rem;text-align:left}
@a .plan .price{grid-column:4;grid-row:1;font-size:1.25rem;text-align:right}
@a .plan .per{grid-column:4;grid-row:2;display:block;color:var(--st-muted);font:500 .75rem/1.3 var(--bp-mono);letter-spacing:.04em;text-align:right;text-transform:uppercase}
@a .plan .btn{grid-column:5;grid-row:1/3;margin:0;padding:.5rem 1rem;font-size:.875rem}
@a .plans .plan:nth-child(2):nth-last-child(2){background:var(--st-ink);color:var(--st-bg)}
@a .plans .plan:nth-child(2):nth-last-child(2)::before,@a .plans .plan:nth-child(2):nth-last-child(2) h3,@a .plans .plan:nth-child(2):nth-last-child(2) p,@a .plans .plan:nth-child(2):nth-last-child(2) .price,@a .plans .plan:nth-child(2):nth-last-child(2) .per{color:var(--st-bg)}
@a .plans .plan:nth-child(2):nth-last-child(2) .btn{border-color:var(--st-bg);color:var(--st-bg);background:transparent}
@a .lp-head{padding:3rem 0 0}
@a .lp-head h1{max-width:16ch}
@a .lp-head .lede{max-width:34rem;margin-top:1.25rem}
@a .lp-fw{padding:0 var(--gutter)}
@a .lp-foot{max-width:72rem}
@a .lp-end{display:grid;grid-template-columns:minmax(0,1.5fr) minmax(0,1fr);gap:1.5rem;margin-top:4rem;padding-top:1.5rem;border-top:1px solid var(--bp-line)}
@a .lp-el,@a .lp-er{display:flex;flex-direction:column;gap:1.5rem}
@a .lp-big{padding:0;border:0;background:none}
@a .lp-big h2{max-width:16ch}
@a .lp-cta{padding:0;border:0;background:none}
@a .lp-cta .lpb{position:static;display:inline-flex;min-height:0;padding:.95rem 1.5rem;border:1px solid var(--st-ink);border-radius:4px!important;background:var(--st-action);color:var(--st-on-action);font:700 1rem/1.3 var(--bp-sans)}
@a .lp-cta .lpb::after{display:none}
@a .lp-cta svg,@a .lp-art,@a .lp-cta .ic{display:none}
@a .lp-links{display:grid;grid-template-columns:1fr 1fr;gap:0;padding:0;border:1px solid var(--bp-line);background:none}
@a .lp-links>*{padding:.5rem .75rem;border-right:1px solid var(--bp-line)}
@a .lp-links nav{display:flex;flex-wrap:wrap;gap:.25rem 1.25rem;border-right:0}
@a .lp-links nav a,@a .lp-foot nav a{padding:0;border:0;background:none;color:var(--st-ink);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase;text-decoration:none}
@a .lp-links nav a.on,@a .lp-foot nav a.on{text-decoration:underline;text-underline-offset:.3em}
@a .lp-foot>.lp-links{margin-top:2rem}
@a .lp-fine{margin:0;padding:1rem 0 2rem;color:var(--st-muted);font:500 .75rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@container (max-width:50rem){@st .app .lp-end{grid-template-columns:minmax(0,1fr)}@st .app .plan{grid-template-columns:3rem minmax(0,1fr) auto}@st .app .plan h3{grid-column:2;grid-row:1}@st .app .plan p{grid-column:2/-1;grid-row:auto}@st .app .plan .btn{grid-column:2/-1;grid-row:auto;justify-self:start}@st .app .plan .price{grid-column:3;grid-row:1}@st .app .plan .per{grid-column:2/-1;text-align:left}}
@media (max-width:48rem){@st .app .lp-tb nav{display:none}@st .app .lp-tb .tbr{display:block;margin-left:auto}}
`

const bpShopCSS = `
@s .ann{min-height:0;padding:.35rem var(--gutter);border-bottom:1px solid var(--bp-line);background:transparent;color:var(--st-ink);font:500 .75rem/1.5 var(--bp-mono);letter-spacing:.04em;text-align:center;text-transform:uppercase}
@s .ann p{margin:0}
@s .sh{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 2rem;width:calc(100% - 2 * var(--gutter));max-width:72rem;min-height:0;margin:0 auto;padding:1.25rem 0;border:0;border-bottom:1px solid var(--bp-line);background:transparent;position:static}
@s .bg,@s .sh .srch,@s .sh .ico{display:none}
@s .wm{padding:0;color:var(--st-ink);font:700 1.125rem/1.2 var(--bp-sans);letter-spacing:-.01em;text-transform:none;text-align:left}
@s .sh nav{flex:0 1 auto;margin:0 0 0 auto;padding:0;gap:.25rem 1.75rem;justify-content:flex-end;max-width:none;overflow:visible;mask:none;animation:none}
@s .sh nav a{padding:.25rem 0;color:var(--st-ink);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase;text-decoration:none}
@s .sh nav a:hover{text-decoration:underline}
@s .sh nav a[aria-current]{box-shadow:0 1px 0 var(--st-ink)}
@s .tools{margin:0 0 0 auto}
@s .cartl{padding:0;color:var(--st-ink)}
@s .bag b{background:var(--st-action);color:var(--st-on-action);font:700 .75rem var(--bp-mono)}
@s .sx{width:calc(100% - 2 * var(--gutter));max-width:72rem}
@s .bp-sp{padding:3rem 0 2.5rem}
@s .bp-sp .hd{max-width:none}
@s .bp-sp h1{max-width:12ch}
@s .tbar{min-height:0;margin:1rem 0 1.5rem;padding:.75rem 0;gap:.5rem 1.5rem;border-block:1px solid var(--bp-line);color:var(--st-muted)}
@s .tf{padding:.3rem .8rem;font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@s .lb,@s .cnt{color:var(--st-muted);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@s .shelf{gap:1.5rem;counter-reset:bp}
@s .product{position:relative;display:flex;flex-direction:column;gap:0;grid-row:auto;justify-self:stretch;width:auto;padding:0 0 1.25rem;border:1px solid var(--bp-line);background:color-mix(in srgb,var(--st-surface) 70%,transparent);overflow:visible;box-shadow:none;text-align:left;cursor:default;counter-increment:bp}
@s .product>*{align-self:stretch;justify-self:stretch;grid-row:auto}
@s .product>.plate{margin:0 0 1rem;aspect-ratio:16/10;border:0;border-bottom:1px solid var(--bp-line);background-color:transparent;background-image:var(--bp-d1),linear-gradient(var(--bp-faint) 1px,transparent 1px);background-size:68% auto,100% 20px;background-position:center,0 0;background-repeat:no-repeat,repeat;overflow:hidden}
@s .product:nth-child(3n+2)>.plate{background-image:var(--bp-d2),linear-gradient(var(--bp-faint) 1px,transparent 1px)}
@s .product:nth-child(3n+3)>.plate{background-image:var(--bp-d3),linear-gradient(var(--bp-faint) 1px,transparent 1px)}
@s .product>.plate svg{display:none}
@s .product>h3{margin:0 1.125rem;max-width:none;font-size:1.5rem}
@s .product>h3::before{content:"{{INI}}-" counter(bp,decimal-leading-zero);display:block;margin-bottom:.125rem;color:var(--st-muted);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em}
@s .product>.t{display:block;margin:.5rem 1.125rem 0;color:var(--st-muted);font-size:1rem}
@s .product>.cost{display:flex;justify-content:space-between;align-items:baseline;margin:.75rem 1.125rem 0;padding:.4rem 0;border-block:var(--bp-dash);font-size:1rem}
@s .product>.cost::before{content:"Price";color:var(--st-muted);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@s .product>footer{margin:1rem 1.125rem 0}
@s .product>footer .btn{width:auto;min-height:0;padding:.55rem 1rem;font-size:.875rem}
@s .badge{position:absolute;top:.75rem;left:.75rem;padding:.1rem .6rem;border:1px solid var(--st-ink);background:var(--st-bg);color:var(--st-ink);font:500 .75rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@s .cost .price{color:var(--st-ink);font-size:1rem}
@s .cost .per,@s .cost .was{color:var(--st-muted);font-size:.8125rem}
@s .qa{display:none}
@s .sf{width:calc(100% - 2 * var(--gutter));max-width:72rem;margin:4rem auto 0;padding:0 0 2rem;border-top:1px solid var(--bp-line);background:transparent;color:var(--st-ink)}
@s .fg{padding:2rem 0;gap:2rem;border:0}
@s .fh{margin:0 0 .5rem;color:var(--st-ink);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@s .fc,@s .fs,@s .fsub{color:var(--st-muted);font-size:1rem}
@s .fc a{color:var(--st-muted)}
@s .fs{border-top:var(--bp-dash);padding-top:1rem;font:500 .75rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@s .nl,@s .nlf{letter-spacing:0;text-transform:none}
@s .nlf{padding:.6rem .9rem;color:var(--st-muted)}
@s .nlf .go{display:none}
@s .pdx{padding-top:2rem;gap:2rem}
@s .gal{padding:0;border:0;gap:1rem}
@s .gal .plate,@s .gal .plate.pa{border:1px solid var(--bp-line);background:linear-gradient(var(--bp-faint) 1px,transparent 1px) 0 0/100% 20px,color-mix(in srgb,var(--st-surface) 70%,transparent);overflow:hidden}
@s .plate svg{filter:grayscale(1) contrast(1.2);opacity:.4}
@s .info{padding:0;gap:1rem;border:0;background:none}
@s .info h1{max-width:none;font-size:clamp(2.25rem,1.2rem + 3.4vw,3.75rem)}
@s .info .eyb{color:var(--st-muted)}
@s .pdx .cost{font-size:1.75rem}
@s .price.big{font-size:2.25rem}
@s .opt .lbl,@s .ql{color:var(--st-muted)}
@s .pill span{min-height:0;padding:.4rem 1rem}
@s .pill:has(input:checked) span{background:var(--st-ink);border-color:var(--st-ink);color:var(--st-bg)}
@s .buyrow{gap:1rem}
@s .btn.now{background:var(--st-action);color:var(--st-on-action)}
@s .accs{border-top:1px solid var(--bp-line)}
@s .acc{border-color:var(--bp-line)}
@s .acc summary{font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@s .acc p{color:var(--st-muted)}
@s .dv{border-color:var(--bp-line)}
@s .rel{max-width:none}
@s .rel h2{padding-bottom:.75rem;border-bottom:1px solid var(--bp-line)}
@s .rcs{gap:1.5rem}
@s .rc{padding:.75rem;border:1px solid var(--bp-line);background:color-mix(in srgb,var(--st-surface) 70%,transparent)}
@s .rc h3{margin:.75rem 0 0;font-size:1.25rem}
@s .cartpg .sp{padding:2rem 0 1rem;display:flex;flex-wrap:wrap;gap:1rem 2rem}
@s .cartx{gap:2rem}
@s .lines{display:block;margin:0;padding:0;border:1px solid var(--bp-line);background:color-mix(in srgb,var(--st-surface) 70%,transparent)}
@s .th{padding:.9rem 1.125rem;border-bottom:1px solid var(--bp-line);color:var(--st-muted);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@s .line{padding:.9rem 1.125rem;border:0;border-bottom:var(--bp-dash);background:transparent;box-shadow:none}
@s .line:last-child{border-bottom:0}
@s .line .plate{border:1px solid var(--bp-line);background-color:transparent;background-image:var(--bp-d1),linear-gradient(var(--bp-faint) 1px,transparent 1px);background-size:70% auto,100% 12px;background-position:center,0 0;background-repeat:no-repeat,repeat}
@s .line:nth-child(3n+2) .plate{background-image:var(--bp-d2),linear-gradient(var(--bp-faint) 1px,transparent 1px)}
@s .line:nth-child(3n+3) .plate{background-image:var(--bp-d3),linear-gradient(var(--bp-faint) 1px,transparent 1px)}
@s .line .plate svg{display:none}
@s .line .rt b{color:var(--st-ink);font:500 1.5rem/1.1 var(--bp-serif)}
@s .line .lu,@s .line .lu .price{color:var(--st-muted)}
@s .rm{border:1px solid var(--bp-line);background:transparent;color:var(--st-ink)}
@s .sumpanel{position:static;width:auto;justify-self:stretch;align-self:start;gap:1rem;padding:1.25rem;border:1px solid var(--st-ink);background:var(--st-ink);color:var(--st-bg);text-align:left}
@s .sumtot{justify-content:space-between}
@s .sumtot span,@s .sumtot b{color:var(--st-bg);font:500 1.5rem/1.2 var(--bp-serif)}
@s .sumpanel .note{color:var(--st-bg)}
@s .sumpanel .btn{width:100%}
@s .note{color:var(--st-muted);font-size:.9375rem}
@media (max-width:48rem){@st .app.shop[data-flavour] .sh nav{display:none}}
`

const bpCountdownCSS = `
@c{--cd-pad:var(--gutter);background:transparent}
@c .cd-dots{display:none}
@c .cd-ebar{position:static;display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 2rem;width:calc(100% - 2 * var(--cd-pad));max-width:72rem;margin:0 auto;padding:1.25rem 0;border:0;border-bottom:1px solid var(--bp-line);background:transparent}
@c .cd-mono{gap:.6rem;color:var(--st-ink)}
@c .cd-mono svg{display:none}
@c .cd-mono::before{content:"";flex:none;width:1.25rem;height:1.25rem;border:2px solid var(--st-ink);background:radial-gradient(circle,var(--st-action) 0 38%,transparent 42%);border-radius:50%!important}
@c .cd-mono span{color:var(--st-ink);font:700 1.125rem/1.2 var(--bp-sans);letter-spacing:-.01em;text-transform:none}
@c .cd-elinks{display:flex;flex-wrap:wrap;gap:.25rem 1.75rem;margin-left:auto}
@c .cd-elinks a{padding:.25rem 0;border:0;background:none;color:var(--st-ink);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase;box-shadow:none}
@c .cd-elinks a.on,@c .cd-elinks a[aria-current]{box-shadow:0 1px 0 var(--st-ink)}
@c .cd-ebar .btn{min-height:0;padding:.5rem 1rem;font-size:.875rem}
@c .bp-cd{width:calc(100% - 2 * var(--cd-pad));max-width:72rem;margin:0 auto}
@c .bp-cd h1.display,@c .bp-cd h1.display.plain,@c .bp-cd h1.display.long{max-width:12ch;margin:0;font-size:clamp(2.75rem,1.4rem + 5vw,5.25rem);letter-spacing:-.03em;line-height:.98}
@c .bp-cd h1 .nm{display:inline;margin:0;font-size:1em;font-style:normal;letter-spacing:inherit}
@c .bp-cd h1 .nm.j{margin:0 .15em;font-size:.6em}
@c .cd-date{margin:1.25rem 0 0;color:var(--st-ink);font:500 .9375rem/1.5 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@c .cd-date i{display:none}
@c .bp-cd .lede{max-width:28rem;margin-top:1rem}
@c .bp-clk{display:flex;flex-direction:column;gap:1.25rem}
@c .clk{width:100%}
@c .when{margin:0 0 .75rem;color:var(--st-muted);font:500 .75rem/1.5 var(--bp-mono);letter-spacing:.04em;font-style:normal;text-transform:uppercase}
@c .clock{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:.75rem;max-width:none;padding:0;border:0;background:none}
@c .clock>div{position:relative;display:flex;flex-direction:column;align-items:flex-start;min-width:0;padding:.9rem .25rem 0;border-top:1px solid var(--st-ink);background:none}
@c .clock>div::before{content:"";position:absolute;left:0;right:0;top:-.4rem;height:.8rem;background:linear-gradient(90deg,var(--st-ink) 0 1px,transparent 1px),linear-gradient(270deg,var(--st-ink) 0 1px,transparent 1px)}
@c .clock b{color:var(--st-ink);font:500 clamp(1.75rem,1rem + 2.8vw,3.25rem)/1 var(--bp-mono);letter-spacing:-.02em;font-variant-numeric:tabular-nums}
@c .clock span{margin-top:.5rem;color:var(--st-muted);font:500 .75rem/1.3 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@c .bp-block{display:grid;grid-template-columns:1fr 1fr;border:1px solid var(--bp-line)}
@c .bp-block div{padding:.5rem .75rem;border-right:1px solid var(--bp-line);border-bottom:1px solid var(--bp-line);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase;overflow-wrap:anywhere}
@c .bp-block div:nth-child(2n){border-right:0}
@c .bp-block div:nth-last-child(-n+2){border-bottom:0}
@c .bp-block small{display:block;color:var(--st-muted);font-size:.75rem}
@c .cd-begin{padding:0;border:0;background:none;color:var(--st-ink);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase;text-decoration:underline;text-underline-offset:.3em}
@c .cd-begin svg{display:none}
@c .cd-ch{display:grid;grid-template-columns:minmax(0,15rem) minmax(0,1fr);gap:1.5rem 3rem;width:calc(100% - 2 * var(--cd-pad));max-width:72rem;margin:0 auto;padding:2rem 0 0;border:0;border-top:1px solid var(--bp-line);background:none}
@c .cd-ch.first{padding-top:2rem}
@c .cd-side .lbl{color:var(--st-muted)}
@c .cd-side h2,@c h1.cd-t{font-size:clamp(1.75rem,3.8vw,2.75rem)}
@c h1.cd-t{max-width:12ch}
@c .sched{display:block;border:1px solid var(--bp-line);background:color-mix(in srgb,var(--st-surface) 70%,transparent)}
@c .sched .row{display:grid;grid-template-columns:5.5rem minmax(0,1fr);gap:.25rem 1.25rem;align-items:baseline;padding:.9rem 1.125rem;border:0;border-bottom:var(--bp-dash);background:transparent;cursor:default}
@c .sched .row:last-child{border-bottom:0}
@c .sched .t{color:var(--st-ink);font:500 1rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:none}
@c .sched .rt b{color:var(--st-ink);font:500 1.5rem/1.1 var(--bp-serif)}
@c .sched .rt small{display:block;color:var(--st-muted);font-size:1rem;font-style:normal}
@c .sched .meta{color:var(--st-muted);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@c .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
@c .cd-sign{display:grid;grid-template-columns:minmax(0,1fr);gap:.25rem;width:calc(100% - 2 * var(--cd-pad));max-width:26rem;margin:3rem 0 0 auto;padding:.75rem 1rem;border:1px solid var(--bp-line);background:none;text-align:left}
@c .cd-sign svg{display:none}
@c .cd-sign b{color:var(--st-ink);font:500 1.5rem/1.2 var(--bp-serif);font-style:normal}
@c .cd-sign span{color:var(--st-muted);font:500 .75rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@c .cd-foot{width:calc(100% - 2 * var(--cd-pad));max-width:72rem;margin:2rem auto 0;padding:1rem 0 2rem;border-top:1px solid var(--bp-line);background:transparent;color:var(--st-muted);font:500 .75rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@c .cd-choices{gap:1rem}
@c .cd-choice{padding:.9rem 1.125rem;border:1px solid var(--bp-line);background:var(--st-surface);box-shadow:none;color:var(--st-ink)}
@c .cd-choice b{color:var(--st-ink);font:500 1.25rem/1.2 var(--bp-serif)}
@c .cd-choice span{color:var(--st-muted)}
@c .cd-choice[aria-pressed=true]{background:var(--st-ink);border-color:var(--st-ink)}
@c .cd-choice[aria-pressed=true] b,@c .cd-choice[aria-pressed=true] span{color:var(--st-bg)}
@c .fld .lbl{color:var(--st-muted)}
@c .inp{min-height:0;padding:.7rem .9rem;border:1px solid var(--bp-line);background:var(--st-surface);color:var(--st-ink)}
@c .acts .btn,@c .btn.lg{width:auto}
@container (max-width:50rem){@st .app.cd[data-look] .cd-ch{grid-template-columns:minmax(0,1fr)}@st .app.cd[data-look] .cd-elinks{display:none}@st .app.cd[data-look] .sched .row{grid-template-columns:minmax(0,1fr)}}
`

const bpContentCSS = `
@st .app:has(.bp) .mn,@st .app:has(.pf) .mn{padding:0 var(--gutter)}
@a .sq{width:auto;height:auto;padding:.2rem .6rem;color:var(--st-ink)}
@a .sq svg{width:.875rem;height:.875rem}
@b,@p{max-width:72rem}
@b .bp-bh,@p .bp-pfh{display:flex;flex-direction:column;align-items:flex-start;gap:0;padding:4rem 0 2rem}
@b .bh h1{display:block;max-width:14ch;margin:0;font-size:clamp(2.75rem,1.4rem + 5vw,5.25rem)}
@b .bh .lede{display:block;max-width:34rem;margin:1.25rem 0 0}
@b .bp-bh .acts-row{margin-top:1.5rem}
@b .fr{position:relative;display:grid;grid-template-columns:minmax(0,1.2fr) minmax(0,1fr);gap:1.5rem;align-items:center;margin-top:1.5rem;padding:1rem;border:1px solid var(--bp-line);background:color-mix(in srgb,var(--st-surface) 70%,transparent);box-shadow:none}
@b .fr::before,@b .fr::after{content:"+";position:absolute;font:400 1.25rem/1 var(--bp-mono);color:var(--st-ink)}
@b .fr::before{left:-.45rem;top:-.7rem}
@b .fr::after{right:-.45rem;bottom:-.7rem}
@b .fr .ft{padding:0;border:0;background:none;font-family:var(--bp-sans)}
@b .fr h2{max-width:none;font-size:clamp(1.5rem,2.4vw,2rem)}
@b .fr .deck{max-width:none;color:var(--st-muted);font-size:1.0625rem}
@b .pl,@p .pl,@p .tile>svg,@p .hero-plate,@p .pair>svg,@p .pair>.pl{border:1px solid var(--bp-line);background:linear-gradient(var(--bp-faint) 1px,transparent 1px) 0 0/100% 20px,color-mix(in srgb,var(--st-surface) 70%,transparent)}
@b .pl svg,@b svg.pl,@p .tile>svg,@p .hero-plate svg,@p .pair>svg,@p .pl svg{filter:grayscale(1) contrast(1.2);opacity:.4}
@b .mr{display:flex;align-items:center;gap:.75rem;margin-bottom:.5rem;color:var(--st-muted);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@b .mr .more{display:none}
@b .pg{padding-top:1rem}
@b .cnt2{color:var(--st-muted);font:500 .8125rem var(--bp-mono);letter-spacing:.04em}
@b .idx{margin-top:3rem}
@b .stat{padding-bottom:.75rem;border-bottom:1px solid var(--bp-line);color:var(--st-muted);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@b .stat b{color:var(--st-ink);font:500 1.5rem var(--bp-serif)}
@b .ctl{min-height:0;padding:.3rem .8rem;font:500 .8125rem var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@b .ctl svg{display:none}
@b .cards{margin-top:1.5rem;gap:1.5rem;counter-reset:bp}
@b .story{position:relative;display:flex;flex-direction:column;padding:0 0 1.25rem;border:1px solid var(--bp-line);background:color-mix(in srgb,var(--st-surface) 70%,transparent);box-shadow:none;cursor:default}
@b .story .pl,@b .story>svg{order:-1;margin-bottom:.75rem;border:0;border-bottom:1px solid var(--bp-line)}
@b .story .mr{order:0;margin:0 1.125rem}
@b .story :is(h2,h3){order:1;margin:.25rem 1.125rem 0;max-width:none;font-size:1.5rem}
@b .story .deck{order:2;margin:.5rem 1.125rem 0;color:var(--st-muted);font-size:1rem}
@b .bf{margin:3rem 0 0;padding:1rem 0 2rem;border:0;border-top:1px solid var(--bp-line);background:transparent;color:var(--st-muted);font:500 .75rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@b .bf>span{color:var(--st-ink)}
@b .bf a{color:var(--st-muted)}
@b .toc{position:static;height:auto;margin:1.5rem 0;padding:.5rem .75rem;border:1px solid var(--bp-line);background:var(--st-surface);color:var(--st-muted);font:500 .8125rem var(--bp-mono);letter-spacing:.04em;box-shadow:none}
@b .ah{padding:1rem 0 0}
@b .ah h1{max-width:18ch;font-size:clamp(2.25rem,1.2rem + 4vw,4.25rem)}
@b .ah .eyb{color:var(--st-muted)}
@b .ar{gap:2rem;padding:0;border:0;background:none}
@b .bdy .copy,@b .copy{padding:1.5rem;border:1px solid var(--bp-line);background:color-mix(in srgb,var(--st-surface) 70%,transparent);font-family:var(--bp-sans)}
@b .copy p{color:var(--st-ink);font-size:1.125rem;line-height:1.65}
@b .copy h2{margin-top:1.5rem;font-size:1.75rem}
@b .copy .note{color:var(--st-muted);font-style:normal}
@b .copy .eyb{color:var(--st-muted)}
@b .side{font-family:var(--bp-mono);color:var(--st-muted);border:1px solid var(--bp-line)}
@b .side>div{padding:.5rem .75rem;border:0;border-bottom:var(--bp-dash);background:none}
@b .side dt{color:var(--st-muted);font:500 .75rem var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@b .side dd{color:var(--st-ink)}
@b .thr{max-width:none;margin-top:1.5rem;border-color:var(--bp-line)}
@p .pfh h1{max-width:14ch;margin:0;font-size:clamp(2.75rem,1.4rem + 5vw,5.25rem)}
@p .pfd{display:flex;flex-wrap:wrap;align-items:center;gap:1.25rem 2rem;margin-top:1.25rem}
@p .pfd .cnt{max-width:34rem;margin:0}
@p .work{gap:1.5rem;margin-top:1.5rem}
@p .tile{position:relative;display:flex;flex-direction:column;padding:0 0 1rem;border:1px solid var(--bp-line);background:color-mix(in srgb,var(--st-surface) 70%,transparent);box-shadow:none;transition:none}
@p .tile:hover{border-color:var(--st-ink)}
@p .tile>svg,@p .tile .pl{width:100%;height:auto;aspect-ratio:16/10;border:0;border-bottom:1px solid var(--bp-line)}
@p .tile h2{margin:.75rem 1.125rem 0;font-size:1.5rem}
@p .tile p{margin:.25rem 1.125rem 0;color:var(--st-muted);font-size:1rem}
@p .tile .stamp{align-self:stretch;margin:.75rem 1.125rem 0;padding:.4rem 0 0;border:0;border-top:var(--bp-dash);background:none;color:var(--st-ink);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em}
@p .wd{position:static;display:flex;flex-wrap:wrap;align-self:flex-start;gap:.25rem .75rem;margin:2rem 0 0;padding:.5rem .9rem;border:1px solid var(--bp-line);background:var(--st-surface);color:var(--st-muted);font:500 .8125rem/1.4 var(--bp-mono);letter-spacing:.04em;text-transform:uppercase;transform:none;box-shadow:none}
@p .wd b{color:var(--st-ink)}
@p .wd svg{display:none}
@p .pff{margin:3rem 0 0;padding:1rem 0 2rem;border:0;border-top:1px solid var(--bp-line);background:transparent;color:var(--st-muted)}
@p .pff .fw{display:none}
@p .pff a,@p .pff .fl span{color:var(--st-muted);font:500 .75rem var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@p .facts{display:grid;grid-template-columns:1fr 1fr;gap:0;padding:0;border:1px solid var(--bp-line);background:none}
@p .facts>div{padding:.6rem .9rem;border:0;border-right:1px solid var(--bp-line);border-bottom:1px solid var(--bp-line);background:none}
@p .facts dt{color:var(--st-muted);font:500 .75rem var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@p .facts dd{color:var(--st-ink);font:500 1.125rem/1.4 var(--bp-serif)}
@p .tags li{padding:.1rem .6rem;border:1px solid var(--bp-line);background:transparent;color:var(--st-muted);font:500 .75rem var(--bp-mono);letter-spacing:.04em;text-transform:uppercase}
@p .pair{gap:1.5rem}
@p .dsc .cnt{color:var(--st-muted)}
@container (max-width:48rem){@st .app .bp .fr{grid-template-columns:minmax(0,1fr)}@st .app .pf .facts{grid-template-columns:minmax(0,1fr)}}
`

const bpGameCSS = `
@a .page[data-layout^=game] .ph{padding-bottom:1rem;border-bottom:1px solid var(--bp-line)}
@a .page[data-layout^=game] .ph h1{font-size:clamp(2.25rem,1.2rem + 3.4vw,3.75rem)}
@a .page[data-layout^=game] .ph .eyb{display:block;color:var(--st-muted)}
@a .page[data-layout^=game] .ph .sub{color:var(--st-muted)}
@a .bar{height:.75rem;border:1px solid var(--bp-line);background:var(--st-surface)}
@a .bar i{background:var(--st-ink)}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-muted)}
@a .gm .board{gap:0;border:1px solid var(--bp-line);background:color-mix(in srgb,var(--st-surface) 70%,transparent)}
@a .cell{border:1px solid var(--bp-faint);background:transparent;box-shadow:none;transition:none}
@a .cell:hover{border-color:var(--st-ink)}
@a .cell.lit{background:var(--st-action);border-color:var(--st-ink)}
@a .hud .row,@a .ctl .rows .row{padding:.6rem 0;border:0;border-bottom:var(--bp-dash);background:none;box-shadow:none}
@a .ctl .rows{display:block;border-top:0}
@a .hud .big{color:var(--st-ink);font:500 2.25rem/1 var(--bp-mono);letter-spacing:-.02em}
@a .rank{color:var(--st-ink);font-weight:500}
@a .gcab{border:1px solid var(--bp-line);background:var(--st-surface);box-shadow:none}
@a .gbg,@a .ghud,@a .gstage{border-color:var(--bp-line);background:var(--st-surface)}
@a .gbar{border:1px solid var(--bp-line);background:var(--st-surface)}
@a .gbar i{background:var(--st-ink)}
@a .gtit h1{font-size:2.5rem}
`

const bpAppCSS = `
@d{--sel:var(--st-ink);--p-t:var(--st-ink);--ok-t:var(--st-ink);--warn-t:var(--st-ink);--bad-t:var(--st-ink);--bad-t2:var(--st-ink);--ground:transparent;--ok-ink:var(--st-ink);--bad-ink:var(--st-ink);--ok:var(--st-ink);--warn:var(--st-ink);--bad:var(--st-action);--info:var(--st-muted)}
@d,@d .phone,@d .stage{background:transparent}
@d .mn{padding:1.25rem clamp(1rem,3vw,1.75rem) 2rem;background:transparent}
@d .page.ap{max-width:none;gap:1.25rem}
@d .ap .ph{padding:0 0 .75rem;border-bottom:1px solid var(--st-line)}
@d .ap .ph h1{font-size:clamp(1.75rem,1rem + 2.6vw,2.75rem)}
@d .ap .ph .eyb{display:block;color:var(--st-muted);font-size:.9375rem}
@d .ap .ph .sub{color:var(--st-ink);font-size:1rem}
@d .ap .sub b,@d .px-ph .sub b{color:var(--st-ink)}
@d .ap .cph h1{font-size:1.5rem;overflow-wrap:normal}
@d .ap .cph{flex-wrap:wrap;gap:.5rem 1rem}
@d .ap .cph .ph-t{flex:0 1 auto;flex-wrap:wrap;min-width:0;max-width:100%}
@d .ap .compose{min-height:0;padding:.5rem .75rem;border:1px solid var(--st-line);background:var(--st-surface);color:var(--st-muted);box-shadow:none}
@d .ap .compose .ic{color:var(--st-ink)}
@d .ap .compose .btn{min-height:0;padding:.25rem .75rem;font-size:.9375rem}
@d .ap .rows{display:block;padding:0;border:0;background:transparent}
@d .ap .row{padding:.6rem 0;border:0;border-bottom:var(--bp-dash);background:transparent;box-shadow:none;gap:1rem}
@d .ap .row:first-child{border-top:var(--bp-dash)}
@d .ap .row::before{display:none}
@d .ap .rows .row:hover{background:color-mix(in srgb,var(--st-ink) 7%,transparent)}
@d .ap .rt b,@d .ap .tt b{color:var(--st-ink);font:700 1rem/1.35 var(--bp-sans);letter-spacing:0}
@d .ap .rt small{color:var(--st-muted);font-size:.9375rem}
@d .ap .mk{width:1.25rem;height:1.25rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@d .ap .s-done .mk{background:var(--st-ink);color:var(--st-surface)}
@d .ap .s-now .mk,@d .ap .s-active .mk{border-color:var(--st-ink);color:var(--st-ink)}
@d .ap .s-bad .mk{border-color:var(--st-ink);color:var(--st-ink)}
@d .ap .meta{display:inline-flex;align-items:center;gap:.375rem;margin:0;padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-muted);font:700 .8125rem/1.5 var(--bp-sans);text-transform:uppercase}
@d .ap .s-done .meta{border-color:var(--st-ink);color:var(--st-ink)}
@d .ap .s-now .meta,@d .ap .s-active .meta{border-color:var(--st-ink);color:var(--st-ink)}
@d .ap .s-bad .meta{border-color:var(--st-ink);color:var(--st-ink)}
@d .flag{border-color:var(--st-line)}
@d .ap .prog{padding:.75rem 1rem;border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none;color:var(--st-ink)}
@d .ap .prog .seg i{border:1px solid var(--st-line);background:transparent}
@d .ap .prog .seg i.on{background:var(--st-ink)}
@d .bar{height:.875rem;border:1px solid var(--st-line);background:var(--st-surface)}
@d .bar i,@d .mtr .bar i,@d .sum .bar i{background:var(--st-ink)}
@d .bar i.over{background:var(--st-action)}
@d .bar i.full{background:var(--st-ink)}
@d .bar i.warn{background:var(--st-action)}
@d .seg i{background:transparent;border:1px solid var(--st-line)}
@d .seg i.on{background:var(--st-ink)}
@d .ap .mrow,@d .ap .grow{padding:.6rem 0}
@d .ap .mrow .amt,@d .ap .grow .of,@d .ap .mrow .of{color:var(--st-ink);font:700 1rem/1.2 var(--bp-sans)}
@d .pill{padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@d .pill.ok{border-color:var(--st-ink);color:var(--st-ink)}
@d .pill.bad{border-color:var(--st-ink);color:var(--st-ink)}
@d .ap .sum{padding:.75rem 1rem;border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none;color:var(--st-ink)}
@d .ap .sum b{color:var(--st-ink);font:700 1.75rem/1.1 var(--bp-sans);letter-spacing:-.03em}
@d .sum .lf{border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@d .sum .lf.bad{border-color:var(--st-ink)}
@d .sum .lf strong,@d .sum .lf span{color:var(--st-ink)}
@a .col{padding:.75rem;border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none}
@a .col h3{color:var(--st-ink);font-size:1rem}
@a .col .n{border:1px solid var(--st-line);background:transparent;color:var(--st-muted)}
@a .col .card{padding:.5rem .75rem;border:1px solid var(--bp-faint);background:var(--st-bg);box-shadow:none}
@a .slot{padding:.25rem .625rem;border:1px solid var(--st-ink);background:transparent;box-shadow:none;color:var(--st-ink)}
@a .slot b{color:var(--st-ink);font:700 1rem/1.25 var(--bp-sans)}
@a .slot.s-now{border-color:var(--st-ink)}
@a .slot.s-bad{border-color:var(--st-ink)}
@a .slot small,@a .slot .meta{color:var(--st-muted)}
@a .matrix{border:1px solid var(--st-line);background:var(--bp-faint);box-shadow:none}
@a .q{background:var(--st-surface)}
@a .q h3{color:var(--st-ink)}
@a .cal{border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none}
@a .hrs span{color:var(--st-muted)}
@a .agenda li{padding:.6rem 0;border:0;border-bottom:var(--bp-dash);background:none;margin:0;box-shadow:none}
@a .agenda time{color:var(--st-ink);font-weight:700}
@a .chip:not(.btn),@a .tl .chip{padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-muted)}
@d .ap .inp{min-height:0;padding:.6rem .75rem;border:1px solid var(--st-line);background:var(--st-surface);color:var(--st-ink);box-shadow:none}
@d .fld .lbl{color:var(--st-ink);font-size:.9375rem}
@d .sw{width:2.5rem;height:1.25rem;border:1px solid var(--st-line);background:var(--st-surface)}
@d .sw::after{background:var(--st-muted)}
@d .sw.on{border-color:var(--st-ink);background:var(--st-surface)}
@d .sw.on::after{background:var(--st-ink)}
@d .ap .prose{color:var(--st-ink)}
@a .band{border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@a .band .n{border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@d .tb .ct{margin-left:.5rem;padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@d .tb .ni{color:var(--st-muted)}
@d .tb .rk{border-top:1px solid var(--st-line);color:var(--st-muted)}
@d .tb .rk b{color:var(--st-ink)}
@media (min-width:48rem){
@st .app[data-nav=side]{display:grid;grid-template-columns:15rem minmax(0,1fr)}
@st .app[data-nav=side]>.tb{width:auto;max-width:none;margin:0;padding:.75rem 1rem}
@st .app[data-nav=side] .tb .brand span{font-size:.9375rem;overflow-wrap:anywhere}
@st .app[data-nav=side] .tb{position:sticky;top:0;flex-direction:column;align-items:stretch;flex-wrap:nowrap;gap:.75rem;height:auto;min-height:100%;padding:.75rem 1rem;overflow:hidden auto;border:0;border-right:1px solid var(--st-line);background:var(--st-surface)}
@st .app[data-nav=side] .tb nav{flex:1;flex-direction:column;flex-wrap:nowrap;align-items:stretch;gap:.125rem;justify-content:flex-start}
@st .app[data-nav=side] .tb nav a{display:flex;align-items:center;justify-content:space-between;gap:.5rem;height:auto;padding:.3rem .5rem;font-size:.9375rem;text-align:left}
@st .app[data-nav=side] .tb nav a.on{background:color-mix(in srgb,var(--st-ink) 14%,transparent);color:var(--st-ink)}
@st .app[data-nav=side] .mn{margin:0;min-height:0;padding:1.25rem clamp(1rem,3vw,1.75rem) 2rem;border:0;background:transparent}
}
@d .stage{min-height:0}
@d .phone{max-width:none;width:100%;background:transparent}
@d .top{height:auto;padding:.75rem 1rem .25rem;background:transparent;border:0}
@d .top .brand{position:static;max-width:calc(100% - 7rem);transform:none}
@d .tbtn{width:auto;height:auto;padding:.1rem .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ink);box-shadow:none}
@d .scr{padding:.5rem 1rem 1.5rem}
@d .phone .ph{padding:.5rem 0;border:0}
@d .phone .ph h1{font-size:clamp(2rem,1rem + 3vw,2.5rem)}
@d .phone .prog.ring{border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none}
@d .rg .tr{stroke:var(--bp-faint)}
@d .rg .vl{stroke:var(--st-ink)}
@d .dock{background:linear-gradient(transparent,var(--st-bg) 65%);padding-top:1.5rem}
@d .tabbar{padding:0;border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none;gap:0}
@d .tabbar a{height:2.75rem;color:var(--st-muted);font:400 .875rem var(--bp-sans)}
@d .tabbar a.on{background:color-mix(in srgb,var(--st-ink) 14%,transparent);color:var(--st-ink);box-shadow:none}
@d .fab{width:3.25rem;height:3.25rem;border:1px solid var(--st-action);background:var(--st-surface);color:var(--st-ink);box-shadow:none}
@d .wk li,@d .gc{border:1px solid var(--st-line);background:transparent;box-shadow:none}
@d .gk{color:var(--st-muted)}
@d .gi{background:transparent;color:var(--st-ink)}
@d .gx{background:var(--st-action)}
@a .page[data-layout^=game] .ph{padding-bottom:.75rem;border-bottom:1px solid var(--st-line)}
@a .page[data-layout^=game] .ph h1{font-size:clamp(1.75rem,1rem + 2.6vw,2.75rem)}
@a .page[data-layout^=game] .ph .eyb{display:block;color:var(--st-muted)}
@a .page[data-layout^=game] .ph .sub{color:var(--st-ink)}
@a .bar{height:1rem;border:1px solid var(--st-line);background:var(--st-surface)}
@a .bar i{background:var(--st-ink)}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-muted)}
@a .gm .board{gap:.5rem}
@a .cell{border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none;transition:none}
@a .cell:hover{border-color:var(--st-ink)}
@a .cell.lit{background:var(--st-ink);border-color:var(--st-ink)}
@a .hud .row,@a .ctl .rows .row{padding:.5rem 0;border:0;border-bottom:var(--bp-dash);background:none;box-shadow:none}
@a .ctl .rows{display:block;border-top:0}
@a .hud .big{color:var(--st-ink);font:700 2rem/1 var(--bp-sans);letter-spacing:-.03em}
@a .rank{color:var(--st-ink);font-weight:700}
@a .gcab{border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none}
@a .gbg,@a .ghud,@a .gstage{border-color:var(--st-line);background:var(--st-surface)}
@a .gbar{border:1px solid var(--st-line);background:var(--st-surface)}
@a .gbar i{background:var(--st-ink)}
@a .gtit h1{font-size:2.25rem}
@x{--px-page:var(--st-bg);--px-card:var(--st-surface);--px-hov:color-mix(in srgb,var(--st-ink) 8%,transparent);--px-sel:var(--st-ink);--px-line:var(--st-line);--px-line2:var(--bp-faint);--px-chrome:var(--st-bg);--ok-t:var(--st-ink);--warn-t:var(--st-ink);--bad-t:var(--st-ink);--inf-t:var(--st-muted);--ok-x:var(--st-ink);--warn-x:var(--st-ink);--bad-x:var(--st-ink);--inf-x:var(--st-muted);--ok:var(--st-ink);--warn:var(--st-action);--bad:var(--st-action);--info:var(--st-muted);background:transparent}
@x .px-top{min-height:0;padding:.25rem clamp(1rem,3vw,1.75rem);border-bottom:1px solid var(--st-line);background:transparent}
@x .px-crumb{color:var(--st-muted);font-weight:400}
@x .btn{min-height:0;padding:.25rem .875rem}
@x .px-side{border-right:1px solid var(--st-line);background:var(--st-surface)}
@x .px-side nav a{justify-content:flex-start;gap:.5rem;text-align:left}
@x .px-side nav a.on{background:color-mix(in srgb,var(--st-ink) 14%,transparent);color:var(--st-ink)}
@x .px-side .ct{margin-left:auto;padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@x .px-team,@x .px-foot{color:var(--st-muted)}
@x .px-find{min-height:0;border:1px solid var(--st-line);background:var(--st-surface);color:var(--st-muted);box-shadow:none}
@x kbd,@x .px-find kbd{border:1px solid var(--st-line);background:transparent;color:var(--st-muted)}
@x .rk{margin-top:.5rem;padding:.5rem .75rem;border:1px solid var(--st-line);background:transparent;box-shadow:none;color:var(--st-ink)}
@x .px-ph h1{font-size:clamp(1.75rem,1rem + 2.6vw,2.75rem)}
@x .px-ph .sub,@x .px-uh,@x .px-c small,@x .px-c-v span{color:var(--st-muted)}
@x .px-chip{height:auto;padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@x .px-card,@x .px-c{border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none}
@x .px-c b,@x .px-sec>h2{color:var(--st-ink);font:700 1.0625rem/1.3 var(--bp-sans)}
@x .px-ib,@x .px-btn,@x .px-search,@x .px-seg{border:1px solid var(--st-line);background:transparent;color:var(--st-ink);box-shadow:none}
@x .px-seg button.on{background:var(--st-ink);color:var(--st-surface)}
@x .px-tile,@x .px-av{border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@x .pxp{min-height:0;padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@x .pxp.ok{border-color:var(--st-ink);color:var(--st-ink)}
@x .pxp.warn{border-color:var(--st-ink);color:var(--st-ink)}
@x .pxp.bad{border-color:var(--st-ink);color:var(--st-ink)}
@x .pxp.info{color:var(--st-muted)}
@x .pxp i,@x .pxs i{background:currentColor}
@x .px-c-v strong,@x .px-kpi strong{color:var(--st-ink);font-family:var(--bp-sans);font-weight:700}
@x .px-kpi{border-bottom:1px solid var(--st-line)}
@x .px-kpi>div{border-right:1px solid var(--st-line)}
@x .px-kpi .lbl{color:var(--st-muted)}
@x .pxr .t{stroke:var(--bp-faint)}
@x .pxr .v{stroke:var(--st-ink)}
@x .px-c .bar{height:.75rem;border:1px solid var(--st-line);background:var(--st-surface)}
@x .px-c .bar i{background:var(--st-ink)}
@x .px-c .bar i.full{background:var(--st-ink)}
@x .px-c .bar i.over{background:var(--st-action)}
@x .px-plot .g{stroke:var(--bp-faint);opacity:1}
@x .px-plot .ln{stroke:var(--st-ink);stroke-width:2}
@x .px-plot .lim{stroke:var(--st-action)}
@x .px-plot .s0{stop-color:var(--st-ink);stop-opacity:.25}
@x .px-plot .s1{stop-color:var(--st-ink);stop-opacity:0}
@x .px-plot circle{fill:var(--st-surface);stroke:var(--st-ink)}
@x .px-yl span{color:var(--st-muted)}
@x .n{padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@x .px-col{border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none}
@x .px-uh{border-bottom:1px solid var(--st-line)}
@x .px-al{color:var(--st-ink)}
@x .px-main{padding-inline:clamp(1rem,3vw,1.75rem)}`
