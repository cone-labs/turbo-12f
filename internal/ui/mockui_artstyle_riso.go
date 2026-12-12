package ui

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Risograph zine, drawn after design/mock-references/art-styles.md section 4.4 and its proof page riso.html: cream paper with a visible
// grain, three spot inks printed over each other (overlaps make new colours, so the shapes multiply), halftone dot screens, a heavy
// uppercase display set in two inks with the second one printed a few pixels off, a round ink stamp, a yellow band, and cards that carry a
// spot-colour offset in place of a shadow. No more than three inks in a viewport.
func init() {
	registerStyle(artStyle{
		ID:     "riso",
		Tokens: risoTokens,
		CSS:    risoCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   (*mockCtx).riLandingHero,
			"shop":      (*mockCtx).riShopHero,
			"countdown": (*mockCtx).riCountdownHero,
			"blog":      (*mockCtx).riBlogHero,
			"portfolio": (*mockCtx).riPortfolioHero,
			"game":      (*mockCtx).riGameHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "not the style's: the shop's calm flavour, the paper blog and the studio portfolio draw their own chevrons, pagers and go-arrows that the house look draws in other flavours; no hero, button or link of this style adds an arrow",
			slopCards:  "a riso print is a stack of cards: every object a person acts on (point, plan, product, post, tile, row, schedule slot) is a bordered sheet with its own spot-colour offset",
			slopTilt:   "not the style's: the shop's product drawings and the blog's plate art carry rotated shapes in the template's own inline SVG; the style rotates one round stamp",
		},
	})
}

// ---------- tokens ----------

// riHue is a colour's hue in turns.
func riHue(hex string) float64 { h, _, _ := hslOf(hex); return h }

func riGap(a, b float64) float64 {
	d := math.Abs(a - b)
	d -= math.Floor(d)
	return math.Min(d, 1-d)
}

// risoTokens: the paper is the project's own ground warmed toward cream; the first ink is the project's primary (a colour that is not
// saturated at all gets the style's blue), pulled until it reads as text on paper; the second and third inks are the style's fluorescent
// pink, yellow, orange or teal, whichever two sit furthest from the first, each through the label guard.
func risoTokens(th rolecontext.MockTheme) styleTokens {
	paper := mix(th.Background, "#f0e6d0", .75)
	surface := mix(paper, "#fffaf0", .55)
	ink := holdOn(mix(th.Text, "#231f20", .6), 10, paper, surface)
	one := th.Primary
	if _, s, _ := hslOf(one); s < .3 {
		one = "#1458c4"
	}
	one = holdOn(one, styleTextRatio, paper, surface)
	pick := func(from []string, avoid ...string) string {
		for _, c := range from {
			ok := true
			for _, a := range avoid {
				if riGap(riHue(c), riHue(a)) < .1 {
					ok = false
				}
			}
			if ok {
				return c
			}
		}
		return from[0]
	}
	two := pick([]string{"#ff4fa3", "#ff7a1a", "#12b5a6"}, one)
	three := pick([]string{"#ffd21f", "#12b5a6", "#ff7a1a", "#9b5cff"}, one, two)
	label := func(f string) string {
		if rolecontext.Contrast(ink, f) >= styleTextRatio {
			return ink
		}
		return labelOn(f)
	}
	two, three = fillAt(two, ink, 6.6), fillAt(three, ink, 6.6)
	t := styleTokens{Bg: paper, Surface: surface, Ink: ink, Line: ink, Link: holdOn(one, 5.2, paper, surface, mix(paper, ink, .16))}
	t.Muted = holdOn(mix(ink, paper, .2), styleTextRatio, paper, surface)
	t.A1, t.A2, t.A3 = one, two, three
	t.Action = two
	t.OnAction, t.OnA1, t.OnA2, t.OnA3 = label(two), labelOn(one), label(two), label(three)
	num := one
	if rolecontext.Contrast(one, three) < styleTextRatio {
		num = ink
	}
	t.Extra = map[string]string{"pinkt": holdOn(mix(two, ink, .2), 4.2, paper, surface, mix(paper, ink, .16)), "num": num}
	return t.finish()
}

// ---------- the stacked headline ----------

// riLines splits a headline into display lines of near-equal width, as many as its length asks for. Words are never cut.
func riLines(h string) []string {
	words := strings.Fields(h)
	if len(words) == 0 {
		return nil
	}
	total := utf8.RuneCountInString(strings.Join(words, " "))
	n := min(max((total+9)/10, 1), 6)
	n = min(n, len(words))
	width := func(i, j int) int { return utf8.RuneCountInString(strings.Join(words[i:j], " ")) }
	type key struct{ k, i int }
	best := map[key]int{}
	var solve func(k, i int) int
	solve = func(k, i int) int {
		if v, ok := best[key{k, i}]; ok {
			return v
		}
		bv := width(i, len(words))
		if k > 1 {
			bv = 1 << 30
			for j := i + 1; j <= len(words)-(k-1); j++ {
				bv = min(bv, max(width(i, j), solve(k-1, j)))
			}
		}
		best[key{k, i}] = bv
		return bv
	}
	m := solve(n, 0)
	var lines []string
	for k, i := n, 0; k >= 1 && i < len(words); k-- {
		j := len(words)
		if k > 1 {
			j = i + 1
			for e := len(words) - (k - 1); e > i; e-- {
				if width(i, e) <= m && solve(k-1, e) <= m {
					j = e
					break
				}
			}
		}
		lines = append(lines, strings.Join(words[i:j], " "))
		i = j
	}
	return lines
}

// riEm is the width, in em, of a line set in heavy uppercase grotesk with the tight tracking the display uses: a width per letter (the
// narrow I, J, L, T, F, E, Z and the wide W and M differ from the rest), a quarter em for a space, and the tracking taken off.
func riEm(line string) float64 {
	w := 0.0
	for _, r := range strings.ToUpper(line) {
		switch r {
		case 'W':
			w += .96
		case 'M':
			w += .9
		case 'I':
			w += .32
		case 'J':
			w += .5
		case 'L':
			w += .58
		case 'T', 'F', 'E', 'Z':
			w += .62
		case ' ':
			w += .28
		case '.', ',', '\'', ':', ';', '!', '|':
			w += .3
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			w += .62
		default:
			w += .7
		}
		w -= .03
	}
	return w
}

// riHeadline is the page's one h1: its lines stacked, the second ink on the middle line (printed off by a few pixels), the first on the
// rest. The size follows the widest line, in em, so that no word is wider than its column.
func riHeadline(class, text string) string {
	lines := riLines(text)
	if len(lines) == 0 {
		return `<h1 class="` + class + `"></h1>`
	}
	em := 3.0
	for _, l := range lines {
		em = max(em, riEm(l))
	}
	pink := -1
	if len(lines) > 1 {
		pink = len(lines) / 2
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<h1 class="%s" style="--ri-w:%.2f">`, class, em)
	for i, l := range lines {
		cls := ""
		if i == pink {
			cls = ` class="p"`
		}
		if i > 0 {
			b.WriteString(" ")
		}
		fmt.Fprintf(&b, `<span%s>%s</span>`, cls, esc(l))
	}
	b.WriteString(`</h1>`)
	return b.String()
}

// ---------- the print: circles, dot screen, stamp, band ----------

// riStampWords is the stamp's words: the eyebrow when short, else a short item meta, else the brand, else "New".
func riStampWords(c *mockCtx) string {
	fits := func(t string, n int) bool {
		if t == "" || utf8.RuneCountInString(t) > n {
			return false
		}
		for _, w := range strings.Fields(t) {
			if utf8.RuneCountInString(w) > 11 {
				return false
			}
		}
		return true
	}
	if e := strings.TrimSpace(c.scr.Eyebrow); fits(e, 26) {
		return e
	}
	for _, it := range c.scr.Items {
		if m := strings.TrimSpace(it.Meta); fits(m, 14) {
			return m
		}
	}
	if b := strings.TrimSpace(c.spec.Brand); fits(b, 26) {
		return b
	}
	for _, w := range strings.Fields(c.spec.Brand) {
		if fits(w, 14) {
			return w
		}
	}
	return "New"
}

// riArt is the first screen's picture: a pink, a yellow and a blue circle printed over each other with a dot screen behind the first and
// a round stamp over the last. It names nothing and holds only the stamp's words.
func riArt(stamp string) string {
	return `<div class="ri-art" aria-hidden="true"><i class="ri-dots"></i><i class="ri-c1"></i><i class="ri-c2"></i><i class="ri-c3"></i><b class="ri-stamp"><span>` + esc(stamp) + `</span></b></div>`
}

// riBand is the yellow band of repeated words under the opening: the screen's item titles, else the brand. The group is written twice
// so the drift loops at half.
func riBand(c *mockCtx) string {
	var words []string
	for _, it := range c.scr.Items {
		if t := strings.TrimSpace(it.Title); t != "" {
			words = append(words, swShort(t, 24))
		}
	}
	if len(words) == 0 {
		words = []string{strings.TrimSpace(c.spec.Brand)}
	}
	words = words[:min(len(words), 8)]
	var group strings.Builder
	for n := 0; n < 12; {
		for _, w := range words {
			group.WriteString(`<span>` + esc(w) + `</span>`)
			n++
		}
	}
	return `<div class="ri-band" aria-hidden="true"><div class="ri-track"><div>` + group.String() + `</div><div>` + group.String() + `</div></div></div>`
}

// ---------- heroes ----------

func (c *mockCtx) riLandingHero() string {
	s := c.scr
	return `<header class="ri-hero" data-k="hero"><div class="ri-copy">` + riHeadline("ri-h1", s.Headline) + pText(s.Tagline, "lede") + c.ctaButton("lg") + `</div>` + riArt(riStampWords(c)) + `</header>` + riBand(c)
}

func (c *mockCtx) riShopHero() string {
	s := c.scr
	link := ""
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			link = c.screenLink("btn ri-go", cart, esc(s.Cta))
		} else {
			link = `<span class="btn ri-go">` + esc(s.Cta) + `</span>`
		}
	}
	return `<header class="sp ri-hero ri-shead" data-k="header"><div class="ri-copy">` + riHeadline("ri-h1", s.Headline) + pText(s.Tagline, "sub") + link + `</div>` + riArt(riStampWords(c)) + `</header>` + riBand(c)
}

func (c *mockCtx) riCountdownHero() string {
	s := c.scr
	t := c.countdownTarget()
	h1 := riHeadline("ri-h1", s.Headline)
	if a, b, ok := splitNames(s.Headline); ok {
		h1 = riHeadline("ri-h1", a+" & "+b)
	}
	var b strings.Builder
	b.WriteString(`<header class="cd-mast ri-hero ri-cd" data-k="hero"><div class="ri-copy">` + h1)
	where := place(s.Tagline)
	b.WriteString(`<p class="cd-date">` + esc(t.Format("2 January 2006")))
	if where {
		b.WriteString(` <em>` + esc(s.Tagline) + `</em>`)
	}
	b.WriteString(`</p>`)
	if s.Tagline != "" && !where {
		b.WriteString(pText(s.Tagline, "lede"))
	}
	b.WriteString(`</div>` + riArt(t.Format("2 Jan 2006")) + `<div class="ri-clk">` + c.cdClock(c.cdLook(), t) + `</div></header>`)
	return b.String()
}

func (c *mockCtx) riBlogHero() string {
	s := c.scr
	cta := ""
	if len(s.Items) < 3 && s.Cta != "" {
		cta = `<div class="acts-row"><button type="button" class="btn ghost chip">` + esc(s.Cta) + `</button></div>`
	}
	return `<header class="bh ri-hero ri-small" data-k="header"><div class="ri-copy">` + riHeadline("ri-h1", s.Headline) + pText(s.Tagline, "lede") + cta + `</div>` + riArt(riStampWords(c)) + `</header>`
}

func (c *mockCtx) riPortfolioHero() string {
	s := c.scr
	return `<header class="pfh ri-hero ri-small" data-k="header"><div class="ri-copy">` + riHeadline("ri-h1 display", s.Headline) + pText(s.Tagline, "cnt") + ghostIf(s.Cta) + `</div>` + riArt(riStampWords(c)) + `</header>`
}

func (c *mockCtx) riGameHero() string {
	s := c.scr
	return `<header class="ph ri-hero ri-small" data-k="header"><div class="ri-copy">` + riHeadline("ri-h1", s.Headline) + pText(s.Tagline, "sub") + `</div>` + riArt(riStampWords(c)) + `</header>`
}

// ---------- the stylesheet ----------

var riScopes = map[string]string{
	"a": "@st .app",
	"l": "@st .app[data-fl]",
	"s": "@st .app.shop[data-flavour]",
	"c": "@st .app.cd[data-look]",
	"b": "@st .app .bp",
	"p": "@st .app .pf",
}

var riScopeRe = regexp.MustCompile(`@([alscbp])([ {,.:\[])`)

func risoCSS(c *mockCtx) string {
	css := riBaseCSS + riLandingCSS + riShopCSS + riCountdownCSS + riContentCSS + riGameCSS
	css = riScopeRe.ReplaceAllStringFunc(css, func(m string) string { return riScopes[m[1:2]] + m[2:] })
	return strings.NewReplacer(
		"@DISP", fontStacks["display"], "@SANS", fontStacks["sans"],
		"@GRAIN", grainLayer("@st::after", .8, 3, .32, c.tok.Ink, "multiply"),
		"@DOTS", halftone("var(--st-a2)", 9, 34),
		"@DOTB", halftone("var(--st-a1)", 9, 34),
		"@DOTY", halftone("var(--st-a3)", 9, 34),
		"@GLYPH0", c.riGlyph(0), "@GLYPH1", c.riGlyph(1), "@GLYPH2", c.riGlyph(2),
	).Replace(css) + c.riPlateInks()
}

// riGlyph is a two-ink drawing for a card's plate as a url(): a loaf with cuts, an arch with seeds, three overprinted discs. The colours
// are the style's own inks.
func (c *mockCtx) riGlyph(i int) string {
	t := c.tok
	var shapes string
	switch i {
	case 0:
		shapes = fmt.Sprintf(`<ellipse cx='50' cy='52' rx='34' ry='22' fill='%s'/><path d='M34 48l14-5M46 56l14-5M38 60l12-4' stroke='%s' stroke-width='4' stroke-linecap='round'/>`, t.A1, t.Bg)
	case 1:
		shapes = fmt.Sprintf(`<path d='M22 76V50a28 28 0 0 1 56 0v26z' fill='%s'/><circle cx='40' cy='54' r='2.6' fill='%s'/><circle cx='54' cy='46' r='2.6' fill='%s'/><circle cx='60' cy='60' r='2.6' fill='%s'/>`, t.A1, t.Bg, t.Bg, t.Bg)
	default:
		shapes = fmt.Sprintf(`<g style='mix-blend-mode:multiply'><circle cx='38' cy='44' r='20' fill='%s'/><circle cx='62' cy='44' r='20' fill='%s'/><circle cx='50' cy='62' r='20' fill='%s'/></g>`, t.A2, t.A3, t.A1)
	}
	return dataURI(`<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 100 100'>` + shapes + `</svg>`)
}

// riPlateInks hands the blog and portfolio art the style's flat inks: its grounds are left clear so the card's dot screen shows through,
// and its printed shapes become the first ink, the paper and the ink.
func (c *mockCtx) riPlateInks() string {
	var b strings.Builder
	b.WriteString(`@st .blog svg,@st .pf svg{`)
	for i := range 9 {
		fmt.Fprintf(&b, "--gr%d:transparent;", i)
	}
	shapes := []string{"a1", "bg", "ink", "a1", "bg", "ink", "a1", "bg", "ink", "a1", "bg"}
	for i, s := range shapes {
		fmt.Fprintf(&b, "--sh%d:var(--st-%s);", i, s)
	}
	b.WriteString(`}`)
	return b.String()
}

// ---------- css ----------

// riBaseCSS is the grammar on every template: paper with grain, the heavy uppercase display in the first ink, square sheets with a spot
// offset, the pink button with a blue offset, the bar's ink rule.
const riBaseCSS = `
@st{--ri-disp:@DISP;--font:@SANS;--ui:var(--font);--r:0px;--r-sm:0px;--gutter:clamp(1rem,4.4vw,4.5rem);--wide:76rem;--ri-sh:5px 5px 0 var(--st-a1);--ri-dot:color-mix(in oklab,var(--st-a2) 72%,var(--st-ink))}
@GRAIN
@a,@a[data-fl],@a.shop[data-flavour]{--r:0px;--r-sm:0px;background:transparent}
@st ::selection{background:var(--st-a3);color:var(--st-on-a3)}
@a a:focus-visible,@a button:focus-visible,@a summary:focus-visible,@a input:focus-visible{outline:3px solid var(--st-ink);outline-offset:3px;border-radius:0}
@a h1,@a h2,@a h3{font-family:var(--ri-disp);font-weight:900;text-transform:uppercase;letter-spacing:-.025em;color:var(--st-a1)}
@a .eyb,@a .lbl,@a .lp-tag{font:800 .875rem/1.3 var(--ri-disp);letter-spacing:0;text-transform:uppercase;color:var(--st-ink);padding:0;background:none}
@a .btn,@a .lpb{display:inline-flex;align-items:center;justify-content:center;gap:.6rem;height:auto;min-height:3.25rem;padding:.75rem 1.5rem;border:2px solid var(--st-ink);border-radius:0;background:var(--st-action);color:var(--st-on-action);box-shadow:var(--ri-sh);font:900 1.0625rem/1.1 var(--ri-disp);letter-spacing:.02em;text-transform:uppercase;text-decoration:none;filter:none;transition:transform .12s,box-shadow .12s}
@a .btn:hover,@a .lpb:hover{transform:translate(2px,2px);box-shadow:3px 3px 0 var(--st-a1);filter:none}
@a .btn:active,@a .lpb:active{transform:translate(5px,5px);box-shadow:0 0 0 var(--st-a1)}
@a .btn.ghost,@a .btn.chip{min-height:2.75rem;padding:.5rem 1.125rem;background:var(--st-surface);color:var(--st-ink);box-shadow:3px 3px 0 var(--st-a3);font-size:.9375rem}
@a .btn.lg{min-height:3.5rem;padding:.875rem 1.75rem}
@a .link{color:var(--st-link);font:800 .9375rem/1.4 var(--ri-disp);text-transform:uppercase;letter-spacing:.02em;text-decoration:underline;text-decoration-thickness:3px;text-underline-offset:.25em}
@a .link:hover{color:var(--st-ink)}
@a .tb{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 2rem;height:auto;min-height:4.25rem;margin:0 var(--gutter);padding:1rem 0;overflow:visible;mask:none;animation:none;border:0;border-bottom:2px solid var(--st-ink);background:transparent}
@a .tb .brand{gap:.5rem;flex-direction:row}
@a .tb .brand i{display:block;flex:none;order:-1;width:1.125rem;height:1.125rem;margin:0;padding:0;border-radius:50%;background:var(--st-a2);font-size:0;color:transparent}
@a .tb .brand span{white-space:normal;font:900 1.375rem/1 var(--ri-disp);letter-spacing:-.02em;text-transform:uppercase;color:var(--st-ink)}
@a .tb nav{margin:0 0 0 auto;gap:.5rem 1.5rem;flex-wrap:wrap}
@a .tb nav a{height:auto;padding:0;border:0;border-radius:0;background:none;font:800 .9375rem/1.4 var(--ri-disp);letter-spacing:.01em;color:var(--st-ink)}
@a .tb nav a:hover{color:var(--st-link)}
@a .tb nav a.on,@a .lp-tb nav a.on{color:var(--st-ink);background:transparent;box-shadow:inset 0 -.4rem 0 var(--st-a3)}
@a .tb nav a.on::after,@a .tb nav a.on::before{display:none}
@a .tbr{margin-left:0}
@a .mn{padding:0 var(--gutter) 4rem}
@a .page{max-width:var(--wide)}
@a .ri-hero{display:grid;grid-template-columns:minmax(0,1.25fr) minmax(0,1fr);gap:2rem clamp(1.5rem,4vw,4rem);align-items:center;padding:clamp(2rem,5vw,4rem) 0 clamp(2.5rem,5vw,4rem)}
@a .ri-copy{display:flex;flex-direction:column;align-items:flex-start;min-width:0;container-type:inline-size}
@a .ri-h1{--ri-max:7.25rem;max-width:100%;margin:0 0 1.5rem;font:900 clamp(2.25rem,calc(100cqw / var(--ri-w,6) / 1.04),var(--ri-max))/.9 var(--ri-disp);letter-spacing:-.025em;text-transform:uppercase;color:var(--st-a1);overflow-wrap:anywhere;text-wrap:initial}
@a .ri-h1 span{display:block}
@a .ri-h1 .p{width:fit-content;color:var(--st-pinkt);transform:translate(5px,3px);mix-blend-mode:multiply}
@a .ri-copy>p{max-width:30rem;margin:0 0 1.75rem;font:400 1.0625rem/1.55 var(--font);color:var(--st-ink)}
@a .ri-art{position:relative;isolation:isolate;width:100%;max-width:34rem;aspect-ratio:1/.95;margin-inline:auto}
@a .ri-art i{position:absolute;display:block;border-radius:50%;mix-blend-mode:multiply}
@a .ri-dots{left:0;top:5%;width:44%;aspect-ratio:1;border-radius:0!important;background:@DOTS;-webkit-mask-image:linear-gradient(90deg,#000,transparent);mask-image:linear-gradient(90deg,#000,transparent)}
@a .ri-c1{left:4%;top:0;width:64%;aspect-ratio:1;background:var(--st-a2)}
@a .ri-c2{right:0;top:18%;width:60%;aspect-ratio:1;background:var(--st-a3)}
@a .ri-c3{left:18%;bottom:0;width:46%;aspect-ratio:1;background:var(--st-a1)}
@a .ri-stamp{position:absolute;right:2%;bottom:4%;z-index:2;display:grid;place-items:center;width:28%;min-width:6rem;aspect-ratio:1;border-radius:50%;background:var(--st-ink);color:var(--st-bg);text-align:center;transform:rotate(-9deg)}
@a .ri-stamp span{display:block;max-width:80%;font:900 clamp(.8125rem,1.4vw,1.0625rem)/1.1 var(--ri-disp);letter-spacing:.02em;text-transform:uppercase;text-wrap:balance;overflow-wrap:anywhere}
@a .ri-band{margin-inline:calc(50% - 50vw);overflow:hidden;background:var(--st-a3);border-block:3px solid var(--st-ink);white-space:nowrap}
@a .ri-track{display:flex;width:max-content}
@a .ri-track>div{display:flex;flex:none}
@a .ri-band span{padding:.85rem 1.25rem;font:900 1.125rem/1 var(--ri-disp);letter-spacing:.03em;text-transform:uppercase;color:var(--st-on-a3)}
@media(prefers-reduced-motion:no-preference){@st .ri-track{animation:ri-drift 40s linear infinite}@keyframes ri-drift{to{transform:translateX(-50%)}}}
@a .ri-small{padding-top:clamp(1.5rem,4vw,3rem)}
@a .ri-small .ri-h1{--ri-max:5.5rem}
@a .ri-small .ri-art{max-width:22rem}
@media(max-width:52rem){
@st .app .ri-hero{grid-template-columns:minmax(0,1fr)}
@st .app .ri-art{max-width:24rem;margin-inline:0}
@st .app .tb nav{gap:.5rem 1rem}
}
`

// riLandingCSS draws the landing: the first screen (bar, stacked headline, circles, stamp, band), the points as print cards with a halftone
// plate, the plans as cards with the featured one a full plate of the first ink, the closing as headline and button over an ink band.
const riLandingCSS = `
@l .lp-tb .tbr{display:none}
@l .lp-tb nav{margin:0 0 0 auto}
@media(max-width:40rem){@st .app[data-fl] .lp-tb nav{display:none}@st .app[data-fl] .lp-tb .tbr{display:block;margin-left:auto}@st .app[data-fl] .lp-tb .lp-next{display:inline;padding:0;border:0;background:none;box-shadow:none;font:900 .9375rem var(--ri-disp);text-transform:uppercase;color:var(--st-ink);text-decoration:underline;text-decoration-thickness:3px;text-underline-offset:.3em}}
@l .lp-mn{padding:0 var(--gutter)}
@l .lp{gap:0;max-width:var(--wide)}
@l .lp>*+*{margin-top:0}
@l .lp>.ri-band+*{margin-top:clamp(2.5rem,6vw,4.5rem)}
@l .lp-head{display:flex;flex-direction:column;align-items:flex-start;gap:1.25rem;padding:clamp(2.5rem,6vw,4.5rem) 0 clamp(1.5rem,3vw,2.5rem)}
@l .lp-head h1{max-width:none;margin:0;font:900 clamp(2.75rem,7.4vw,6rem)/.92 var(--ri-disp);letter-spacing:-.025em;text-transform:uppercase;color:var(--st-a1);overflow-wrap:anywhere;text-wrap:balance}
@l .lp-head .lede{max-width:32rem;margin:0;font:400 1.1875rem/1.5 var(--font);color:var(--st-ink)}
@l .points{display:grid;gap:2rem;margin-top:0}
@l .pt{--ri-sh:5px 5px 0 var(--st-a1);display:flex;flex-direction:column;gap:.5rem;min-height:0;padding:0 0 1.25rem;overflow:visible;border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);box-shadow:var(--ri-sh);cursor:default}
@l .pt:nth-child(3n+2){--ri-sh:5px 5px 0 var(--st-a2)}
@l .pt:nth-child(3n+3){--ri-sh:5px 5px 0 var(--st-a3)}
@l .pt .idx{order:-1;display:block;height:9rem;margin:0 0 .75rem;padding:0;border:0;border-bottom:2px solid var(--st-ink);border-radius:0;font-size:0;color:transparent;background:@GLYPH0 center/6rem 6rem no-repeat,@DOTS,color-mix(in oklab,var(--st-a2) 70%,var(--st-bg))}
@l .pt:nth-child(3n+2) .idx{background:@GLYPH1 center/6rem 6rem no-repeat,@DOTY,color-mix(in oklab,var(--st-a3) 75%,var(--st-bg))}
@l .pt:nth-child(3n+3) .idx{background:@GLYPH2 center/6rem 6rem no-repeat,@DOTB,color-mix(in oklab,var(--st-a1) 22%,var(--st-bg))}
@l .pt .idx::before,@l .pt .idx::after{display:none}
@l .pt h3{margin:0;padding-inline:1.25rem;font:900 1.375rem/1.1 var(--ri-disp);letter-spacing:-.01em;color:var(--st-ink)}
@l .pt p{margin:0;padding:0 1.25rem;color:var(--st-ink);font:400 1rem/1.5 var(--font)}
@l .plans{display:grid;gap:2rem;margin-top:0}
@l .plan{--ri-sh:5px 5px 0 var(--st-a1);display:flex;flex-direction:column;align-items:flex-start;gap:.5rem;min-height:0;padding:1.5rem;border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);box-shadow:var(--ri-sh);cursor:default;transform:none}
@l .plan:nth-child(3n+3){--ri-sh:5px 5px 0 var(--st-a3)}
@l .plan:nth-child(2){--ri-sh:5px 5px 0 var(--st-a2);background:var(--st-a1);color:var(--st-on-a1)}
@l .plan h3{margin:0;font:900 1.25rem/1.1 var(--ri-disp);color:var(--st-ink)}
@l .plan:nth-child(2) h3,@l .plan:nth-child(2) .price,@l .plan:nth-child(2) .per,@l .plan:nth-child(2) p{color:var(--st-on-a1)}
@l .plan .price{margin-top:.5rem;font:900 clamp(3.25rem,5.6vw,4.5rem)/.9 var(--ri-disp);letter-spacing:-.04em;font-variant-numeric:tabular-nums;color:var(--st-ink)}
@l .plan .per{display:inline;margin-left:.25rem;font:800 1rem/1.2 var(--font);color:var(--st-ink)}
@l .plan p{width:100%;margin:.75rem 0 0;padding-top:.75rem;border-top:2px dashed currentColor;color:var(--st-ink);font:400 1rem/1.5 var(--font)}
@l .plan .btn.ghost{margin-top:auto}
@l .lp-fw{padding:0}
@l .lp-foot{max-width:none}
@l .lp-end{display:grid;grid-template-columns:minmax(0,1.4fr) minmax(0,1fr);gap:2rem;align-items:end;width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin:4rem auto 0}
@l .lp-el{display:flex;flex-direction:column;align-items:flex-start;gap:1.75rem}
@l .lp-er{display:flex;flex-direction:column;gap:1.5rem}
@l .lp-big{padding:0;border:0;background:none}
@l .lp-big h2{max-width:none;margin:0;font:900 clamp(2.25rem,5.4vw,4.25rem)/.92 var(--ri-disp);letter-spacing:-.025em;color:var(--st-a1);overflow-wrap:anywhere;text-wrap:balance}
@l .lp-cta{display:block;padding:0;background:none;color:var(--st-ink)}
@l .lp-cta .ic,@l .lp-cta svg,@l .lp-cta .lpb::after{display:none}
@l .lp-art{display:none}
@l .lp-links{display:flex;flex-direction:column;align-items:flex-start;gap:1rem;padding:0;background:none;font:400 .9375rem var(--font);color:var(--st-ink)}
@l .lp-links nav{display:flex;flex-wrap:wrap;gap:.5rem 1.25rem}
@l .lp-links nav a{padding:0;font:800 .9375rem var(--ri-disp);text-transform:uppercase;color:var(--st-ink)}
@l .lp-links nav a.on{box-shadow:inset 0 -.35rem 0 var(--st-a3)}
@l .lp-links .brand i{display:none}
@l .lp-links .brand span{font:900 1.25rem/1 var(--ri-disp);text-transform:uppercase;letter-spacing:-.02em;color:var(--st-ink)}
@l .lp-foot>.lp-links{flex-direction:row;flex-wrap:wrap;justify-content:space-between;align-items:center;margin-top:3rem;padding:1.25rem var(--gutter);background:var(--st-ink);color:var(--st-bg)}
@l .lp-foot>.lp-links .brand span,@l .lp-foot>.lp-links nav a{color:var(--st-bg)}
@l .lp-foot>.lp-links nav a.on{box-shadow:none;text-decoration:underline;text-decoration-color:var(--st-a3);text-decoration-thickness:4px;text-underline-offset:.3em}
@l .lp-fine{margin:0;padding:.75rem var(--gutter) 2.5rem;color:var(--st-muted);font:400 .875rem var(--font)}
@media(min-width:48rem){@st .app[data-fl] .points{grid-template-columns:repeat(var(--cm,2),minmax(0,1fr))}@st .app[data-fl] .plans{grid-template-columns:repeat(var(--cm,3),minmax(0,1fr))}}
@media(min-width:68rem){@st .app[data-fl] .points{grid-template-columns:repeat(var(--c,3),minmax(0,1fr))}@st .app[data-fl] .plans{grid-template-columns:repeat(var(--c,3),minmax(0,1fr))}}
@container (max-width:56rem){@st .app[data-fl] .lp-end{grid-template-columns:minmax(0,1fr)}}
`

// riShopCSS draws the shop: an ink announcement, a bar like the landing's, the hero as the landing's with the yellow band, print cards
// with a halftone plate and a yellow price tag, the product page and the cart as sheets with spot offsets. "@s" is the shop root.
const riShopCSS = `
@s .ann{display:block;min-height:0;padding:.5rem var(--gutter);background:var(--st-ink);color:var(--st-bg);font:800 .875rem/1.3 var(--ri-disp);letter-spacing:.02em;text-transform:uppercase;text-align:left}
@s .ann p{margin:0;text-align:left}
@s .sh{display:grid;grid-template-columns:auto minmax(0,1fr) auto auto;grid-template-areas:"wm nav srch tools";align-items:center;column-gap:2rem;width:calc(100% - 2*var(--gutter));max-width:none;min-height:4.25rem;margin:0 auto;padding:1rem 0;border-bottom:2px solid var(--st-ink);background:none}
@s .wm{justify-self:start;display:inline-flex;align-items:center;gap:.5rem;padding:0;font:900 1.375rem/1 var(--ri-disp);letter-spacing:-.02em;text-transform:uppercase;text-align:left;color:var(--st-ink)}
@s .wm::before{content:"";width:1.125rem;height:1.125rem;border-radius:50%;background:var(--st-a2)}
@s .sh nav{justify-self:end;max-width:100%;padding:0;gap:1.5rem;mask:none;animation:none;overflow:visible}
@s .sh nav a{padding:0;border:0;background:none;font:800 .9375rem/1.4 var(--ri-disp);color:var(--st-ink)}
@s .sh nav a[aria-current]{box-shadow:inset 0 -.4rem 0 var(--st-a3)}
@s .srch{justify-self:end;color:var(--st-ink)}
@s .tools{font:800 .9375rem var(--ri-disp)}
@s .bag b{border-radius:50%;background:var(--st-a2);color:var(--st-on-a2);font-family:var(--ri-disp)}
@s .mn.pg-shelf,@s .mn.pg-product,@s .mn.pg-cart{padding:0 0 4rem}
@s .sx{width:calc(100% - 2*var(--gutter));max-width:var(--wide)}
@s .sx>.ri-band{margin-inline:calc(50% - 50vw)}
@s .sp.ri-hero{padding:clamp(1.5rem,4vw,3rem) 0 clamp(2rem,4vw,3rem)}
@s .ri-shead .ri-h1{--ri-max:6.25rem}
@s .ri-shead .ri-art{max-width:27rem}
@s .btn.ri-go{align-self:flex-start;text-decoration:none}
@s .tbar{min-height:3rem;margin:2.5rem 0 0;padding:.5rem 0;border:0;border-bottom:2px solid var(--st-ink);font:700 .9375rem var(--font);gap:.75rem 1.5rem}
@s .tbar .tf{padding:.25rem .75rem;border:2px solid var(--st-ink);background:var(--st-surface);color:var(--st-ink);font-weight:800}
@s .tbar .lb,@s .tbar .cnt{color:var(--st-ink)}
@s .shelf{gap:2rem;margin-top:2rem}
@s .product{--ri-sh:5px 5px 0 var(--st-a1);display:flex;flex-direction:column;align-items:stretch;gap:0;grid-row:auto;padding:0 0 1.25rem;overflow:visible;border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);box-shadow:var(--ri-sh);cursor:default;text-align:left}
@s .product:nth-child(3n+2){--ri-sh:5px 5px 0 var(--st-a2)}
@s .product:nth-child(3n+3){--ri-sh:5px 5px 0 var(--st-a3)}
@s .product>*{align-self:stretch;justify-self:stretch;text-align:left}
@s .product>.plate{position:relative;margin:0;aspect-ratio:4/3;border:0;border-bottom:2px solid var(--st-ink);border-radius:0;background:@DOTS,color-mix(in oklab,var(--st-a2) 70%,var(--st-bg));overflow:hidden}
@s .product:nth-child(3n+2)>.plate{background:@DOTY,color-mix(in oklab,var(--st-a3) 75%,var(--st-bg))}
@s .product:nth-child(3n+3)>.plate{background:@DOTB,color-mix(in oklab,var(--st-a1) 22%,var(--st-bg))}
@s .plate.pa svg{inset:10%;width:80%;height:80%;mix-blend-mode:multiply;--m0:var(--st-a1)!important;--m1:var(--st-a1)!important;--m2:var(--st-a1)!important;--m3:transparent!important;--m4:var(--st-ink)!important;--m5:var(--st-bg)!important;--m6:var(--st-ink)!important;--g0:var(--st-a1)!important;--g1:var(--st-a1)!important;--g2:var(--st-a1)!important;--g3:var(--st-ink)!important}
@s .plate.pa svg ellipse[cy="89"],@s .plate.pa svg ellipse[style*="fill:var(--m3)"]{display:none}
@s .product>h3{margin:1rem 1.25rem 0;font:900 1.375rem/1.1 var(--ri-disp);letter-spacing:-.01em;color:var(--st-ink)}
@s .product>.t{margin:.5rem 1.25rem 0;color:var(--st-ink);font:400 1rem/1.5 var(--font)}
@s .product>.cost{margin:.75rem 1.25rem 0}
@s .cost .price{display:inline-block;padding:.1rem .5rem;border:2px solid var(--st-ink);background:var(--st-a3);color:var(--st-on-a3);font:900 1.125rem/1.3 var(--ri-disp);font-variant-numeric:tabular-nums}
@s .cost .per{color:var(--st-ink);font-weight:700}
@s .cost .was{color:var(--st-muted)}
@s .product>footer{margin:.75rem 1.25rem 0}
@s .product>footer .btn{width:auto;min-height:2.5rem;padding:.4rem 1rem;font-size:.9375rem;box-shadow:3px 3px 0 var(--st-a1)}
@s .badge{top:.75rem;left:.75rem;bottom:auto;padding:.2rem .6rem;border:2px solid var(--st-ink);border-radius:0;background:var(--st-bg);color:var(--st-ink);font:800 .8125rem/1.2 var(--ri-disp);text-transform:uppercase}
@s .price{font-family:var(--ri-disp);font-weight:900;font-variant-numeric:tabular-nums}
@s .pdx{max-width:var(--wide);gap:clamp(2rem,5vw,4rem);padding-top:2.5rem}
@s .gal .plate,@s .gal .plate.pa{border:2px solid var(--st-ink);border-radius:0;background:@DOTS,color-mix(in oklab,var(--st-a2) 70%,var(--st-bg));box-shadow:var(--ri-sh)}
@s .gal .plate:not(.main){box-shadow:3px 3px 0 var(--st-a3)}
@s .gal .plate.pa svg{inset:8%;width:84%;height:84%}
@s .info .eyb{font:800 .875rem var(--ri-disp)}
@s .info h1{font:900 clamp(2.25rem,5vw,4rem)/.92 var(--ri-disp);letter-spacing:-.025em;text-transform:uppercase}
@s .pdx .cost{font-size:1.5rem}
@s .price.big{padding:.1rem .6rem;border:2px solid var(--st-ink);background:var(--st-a3);color:var(--st-on-a3);font:900 2.5rem/1.1 var(--ri-disp)}
@s .opt .lbl,@s .ql{font:800 .875rem var(--ri-disp);color:var(--st-ink)}
@s .pill span{border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);color:var(--st-ink);font:800 .9375rem var(--ri-disp)}
@s .pill:has(input:checked) span{background:var(--st-a1);color:var(--st-on-a1);box-shadow:3px 3px 0 var(--st-a2)}
@s .qty,@s .lq{border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);color:var(--st-ink);font-family:var(--ri-disp)}
@s .buyrow .btn{border-radius:0}
@s .pdx .lede{color:var(--st-ink);font-size:1.0625rem}
@s .acc{border:2px solid var(--st-ink);background:var(--st-surface);box-shadow:3px 3px 0 var(--st-a3)}
@s .acc summary{font:900 1rem var(--ri-disp);text-transform:uppercase}
@s .accs{border:0;display:flex;flex-direction:column;gap:1rem}
@s .rel{max-width:var(--wide);margin-top:4rem}
@s .rel h2{margin-bottom:1.5rem;font:900 clamp(1.75rem,4vw,3rem)/1 var(--ri-disp)}
@s .rcs{gap:1.5rem}
@s .rc{border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);box-shadow:4px 4px 0 var(--st-a1);padding-bottom:1rem;overflow:hidden}
@s .rc .plate{border:0;border-bottom:2px solid var(--st-ink);border-radius:0;background:@DOTY,color-mix(in oklab,var(--st-a3) 75%,var(--st-bg))}
@s .rc h3{margin-inline:1rem;font:900 1.125rem/1.15 var(--ri-disp);color:var(--st-ink)}
@s .cartpg .sp{padding:1.5rem 0 1rem;display:flex;flex-wrap:wrap;gap:1rem 2rem;align-items:flex-end;justify-content:space-between}
@s .cartpg .sp h1,@s .sp:not(.ri-hero) h1{font:900 clamp(2.5rem,6vw,4.5rem)/.92 var(--ri-disp);letter-spacing:-.025em;text-transform:uppercase;color:var(--st-a1)}
@s .th{border-bottom:3px solid var(--st-ink);font:800 .875rem var(--ri-disp);letter-spacing:.02em;text-transform:uppercase;color:var(--st-ink)}
@s .lines{display:flex;flex-direction:column;gap:1.25rem;margin-top:1rem}
@s .line{padding:1rem;border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);box-shadow:4px 4px 0 var(--st-a1)}
@s .line:nth-child(3n+2){box-shadow:4px 4px 0 var(--st-a2)}
@s .line:nth-child(3n+3){box-shadow:4px 4px 0 var(--st-a3)}
@s .line .plate{border:2px solid var(--st-ink);border-radius:0;background:@DOTS,color-mix(in oklab,var(--st-a2) 70%,var(--st-bg))}
@s .line .rt b{font:900 1.25rem/1.15 var(--ri-disp);text-transform:uppercase}
@s .sumpanel{position:static;padding:1.5rem;border:2px solid var(--st-ink);border-radius:0;background:var(--st-a3);color:var(--st-on-a3);box-shadow:5px 5px 0 var(--st-a1)}
@s .sumtot span,@s .sumtot b{font:900 clamp(1.5rem,3vw,2.25rem)/1 var(--ri-disp);text-transform:uppercase;color:var(--st-on-a3)}
@s .sumpanel .note{color:var(--st-on-a3)}
@s .sf{width:100%;max-width:none;margin:4rem 0 0;padding:0 var(--gutter) 1.5rem;background:var(--st-ink);color:var(--st-bg)}
@s .fg{max-width:var(--wide);margin-inline:auto;padding:2rem 0;border:0}
@s .fh{font:900 1.25rem/1.1 var(--ri-disp);text-transform:uppercase;color:var(--st-bg)}
@s .fc,@s .fs,@s .fsub,@s .sf a,@s .sf p{color:var(--st-bg);font:400 .9375rem var(--font)}
@s .fs{max-width:var(--wide);margin-inline:auto;border-top:2px solid var(--st-bg)}
@s .nlf{border:2px solid var(--st-bg);border-radius:0;background:var(--st-ink);color:var(--st-bg)}
@media(min-width:48rem){@st .app.shop[data-flavour] .shelf{grid-template-columns:repeat(var(--cm,2),minmax(0,1fr))}}
@media(min-width:68rem){@st .app.shop[data-flavour] .shelf{grid-template-columns:repeat(var(--c,3),minmax(0,1fr))}}
@media(max-width:40rem){
@st .app.shop[data-flavour] .sh{grid-template-columns:2.5rem minmax(0,1fr) auto;grid-template-areas:"bg wm tools";column-gap:.5rem}
@st .app.shop[data-flavour] .sh .bg{display:block}
@st .app.shop[data-flavour] .sh nav,@st .app.shop[data-flavour] .sh .srch{display:none}
@st .app.shop[data-flavour] .sh:has(.bg[open]) nav{display:flex;flex-direction:column;gap:.75rem;border-bottom:2px solid var(--st-ink);background:var(--st-bg)}
}
`

// riCountdownCSS draws the countdown: the bar as the landing's, the clock as one yellow band of four cells with the numerals in the first
// ink and the second printed off, the schedule as sheets with a yellow time tag, the signature as a headline, the foot as the ink band.
const riCountdownCSS = `
@c{--cd-pad:var(--gutter);background:transparent}
@c .cd-ebar{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 2rem;min-height:4.25rem;margin:0 var(--gutter);padding:1rem 0;border:0;border-bottom:2px solid var(--st-ink);background:transparent}
@c .cd-mono{gap:.5rem}
@c .cd-mono svg{display:none}
@c .cd-mono::before{content:"";flex:none;width:1.125rem;height:1.125rem;border-radius:50%;background:var(--st-a2)}
@c .cd-mono span{font:900 1.375rem/1 var(--ri-disp);letter-spacing:-.02em;text-transform:uppercase;color:var(--st-ink)}
@c .cd-elinks{margin-left:auto;gap:.5rem 1.5rem}
@c .cd-elinks a{padding:0;border:0;box-shadow:none;background:none;font:800 .9375rem/1.4 var(--ri-disp);letter-spacing:.01em;text-transform:none;color:var(--st-ink)}
@c .cd-elinks a[aria-current]{box-shadow:inset 0 -.4rem 0 var(--st-a3)}
@c .cd-ebar .btn{min-height:2.5rem;padding:.4rem 1rem;font-size:.9375rem}
@c .cd-dots{display:none}
@c .cd-mast.ri-hero{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-inline:auto;padding:clamp(2rem,4vw,3rem) 0}
@c .ri-cd .ri-h1{--ri-max:6.25rem}
@c .ri-cd .ri-art{max-width:24rem}
@c .cd-date{margin:0 0 1rem;font:800 1.25rem/1.3 var(--ri-disp);text-transform:uppercase;color:var(--st-ink)}
@c .cd-date em{display:inline-block;margin-left:.5rem;padding:.1rem .6rem;border:2px solid var(--st-ink);background:var(--st-a3);color:var(--st-on-a3);font-style:normal}
@c .ri-cd .lede{max-width:30rem;margin:0;font:400 1.0625rem/1.55 var(--font);font-style:normal;color:var(--st-ink)}
@c .ri-clk{grid-column:1/-1}
@c .clk{width:100%;max-width:none;margin:0}
@c .when{margin:0 0 .75rem;color:var(--st-ink);font:700 .9375rem/1.4 var(--font);font-style:normal}
@c .clock{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:0;max-width:none;padding:0;border:3px solid var(--st-ink);background:var(--st-a3);box-shadow:5px 5px 0 var(--st-a1)}
@c .clock>div{display:flex;flex-direction:column;padding:.75rem 1rem 1rem;border:0;border-left:2px solid var(--st-ink);background:none;border-radius:0;box-shadow:none}
@c .clock>div:first-child{border-left:0}
@c .clock>div::before,@c .clock>div::after{display:none}
@c .clock b{font:900 clamp(2.25rem,8.4vw,6.75rem)/.95 var(--ri-disp);letter-spacing:-.03em;font-variant-numeric:tabular-nums;color:var(--st-num);text-shadow:4px 3px 0 var(--st-a2)}
@c .clock span{margin-top:.5rem;color:var(--st-on-a3);font:800 .9375rem/1.2 var(--ri-disp);letter-spacing:.02em;text-transform:uppercase}
@c .cd-begin{display:none}
@c .cd-ch{display:grid;grid-template-columns:minmax(0,15rem) minmax(0,1fr);gap:1.5rem 3rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-inline:auto;padding:3rem 0 0;border:0}
@c .cd-side{gap:.5rem}
@c .cd-side .lbl:first-child{display:none}
@c .cd-side h2,@c h1.cd-t{margin:0;font:900 clamp(2rem,4.4vw,3.5rem)/.95 var(--ri-disp);letter-spacing:-.025em;color:var(--st-a1)}
@c .cd-side .lbl{color:var(--st-ink)}
@c .cd-side .lede{margin-top:.5rem;font:400 1.0625rem/1.5 var(--font);font-style:normal;color:var(--st-ink)}
@c .rows{border:0}
@c .sched{display:flex;flex-direction:column;gap:1.25rem}
@c .sched .row{--ri-sh:5px 5px 0 var(--st-a1);display:grid;grid-template-columns:6.5rem minmax(0,1fr) auto;align-items:center;gap:1rem;padding:1rem 1.25rem;border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);box-shadow:var(--ri-sh);cursor:default}
@c .sched .row:nth-child(3n+2){--ri-sh:5px 5px 0 var(--st-a2)}
@c .sched .row:nth-child(3n+3){--ri-sh:5px 5px 0 var(--st-a3)}
@c .sched .row:first-child{padding-top:1rem}
@c .sched .row:last-child{padding-bottom:1rem;border-bottom:2px solid var(--st-ink)}
@c .sched .t{justify-self:start;padding:.25rem .6rem;border:2px solid var(--st-ink);background:var(--st-a3);color:var(--st-on-a3);font:900 1rem/1.2 var(--ri-disp);letter-spacing:0;text-transform:none;font-variant-numeric:tabular-nums}
@c .sched .rt b{font:900 1.375rem/1.1 var(--ri-disp);letter-spacing:-.01em;text-transform:uppercase;color:var(--st-ink)}
@c .sched .rt small{margin-top:.25rem;color:var(--st-ink);font:400 1rem/1.4 var(--font);font-style:normal}
@c .sched .meta{font:800 .9375rem var(--ri-disp);letter-spacing:0;text-transform:uppercase;color:var(--st-ink)}
@c .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
@c .cd-sign{display:block;width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin:3rem auto 0;padding:0;border:0;text-align:left}
@c .cd-sign svg{display:none}
@c .cd-sign b{display:block;font:900 clamp(2.25rem,6vw,5rem)/.92 var(--ri-disp);font-style:normal;letter-spacing:-.025em;text-transform:uppercase;color:var(--st-a1)}
@c .cd-sign span{display:inline-block;margin-top:.75rem;padding:.2rem .7rem;border:2px solid var(--st-ink);background:var(--st-a3);color:var(--st-on-a3);font:800 1rem var(--ri-disp);letter-spacing:0;text-transform:uppercase}
@c .cd-foot{width:100%;max-width:none;margin:3rem 0 0;padding:1.25rem var(--gutter);background:var(--st-ink);color:var(--st-bg);font:800 .9375rem var(--ri-disp);letter-spacing:.02em;text-transform:uppercase}
@c .cd-choices{gap:1.25rem}
@c .cd-choice{padding:1.25rem;border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);box-shadow:4px 4px 0 var(--st-a3)}
@c .cd-choice b{font:900 1.375rem/1.1 var(--ri-disp);text-transform:uppercase;color:var(--st-ink)}
@c .cd-choice[aria-pressed=true]{background:var(--st-a1);color:var(--st-on-a1);box-shadow:5px 5px 0 var(--st-a2)}
@c .cd-choice[aria-pressed=true] b,@c .cd-choice[aria-pressed=true] span{color:var(--st-on-a1)}
@c .fld .lbl{font:800 .875rem var(--ri-disp);letter-spacing:0;text-transform:uppercase;color:var(--st-ink)}
@c .inp{min-height:3.25rem;border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);color:var(--st-ink);box-shadow:3px 3px 0 var(--st-a3)}
@c .acts .btn,@c .btn.lg{width:auto;min-height:3.5rem;padding:.875rem 1.75rem}
@container (max-width:48rem){
@st .app.cd[data-look] .cd-ch{grid-template-columns:minmax(0,1fr)}
@st .app.cd[data-look] .clock>div{padding:.5rem .5rem .75rem}
@st .app.cd[data-look] .clock span{font-size:.75rem}
@st .app.cd[data-look] .sched .row{grid-template-columns:minmax(0,1fr)}
@st .app.cd[data-look] .cd-elinks{display:none}
}
`

// riContentCSS draws the blog and the portfolio: the hero as the landing's, the featured post and the posts and projects as print cards
// with a dot-screened plate, the article as one white sheet. "@b" is the blog page, "@p" the portfolio.
const riContentCSS = `
@st .pl [fill^="url(#h"]{display:none}
@st .pl .mu{mix-blend-mode:normal}
@st .pl g[filter]{filter:none}
@st .pl .wm{font-family:var(--ri-disp);font-weight:900;letter-spacing:-.02em}
@a .tbi{margin-left:0}
@a .sq{width:2.5rem;height:2.5rem;border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);color:var(--st-ink);box-shadow:3px 3px 0 var(--st-a3)}
@a .sq:hover{background:var(--st-a3);color:var(--st-on-a3)}
@b{max-width:var(--wide)}
@b .acts-row{margin:0}
@b .fr{--ri-sh:6px 6px 0 var(--st-a1);display:grid;grid-template-columns:minmax(0,1.3fr) minmax(0,1fr);gap:0;align-items:stretch;margin-top:0;border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);box-shadow:var(--ri-sh)}
@b .fr>.pl{width:100%;height:100%;aspect-ratio:auto;border-radius:0;border-right:2px solid var(--st-ink);background:@DOTS,color-mix(in oklab,var(--st-a2) 70%,var(--st-bg))}
@b .fr .ft{padding:1.5rem;border:0;font-family:var(--font)}
@b .fr h2{max-width:none;margin:0;font:900 clamp(1.75rem,3.4vw,2.75rem)/.95 var(--ri-disp);letter-spacing:-.02em;color:var(--st-a1)}
@b .fr .deck{max-width:none;margin-top:1rem;color:var(--st-ink);font:400 1.0625rem/1.5 var(--font)}
@b .fr .btn.chip{margin-top:1.25rem}
@b .mr{display:flex;align-items:center;gap:.5rem;margin-bottom:.75rem;color:var(--st-ink);font:800 .875rem/1.4 var(--ri-disp);letter-spacing:0;text-transform:uppercase}
@b .mr .more{display:none}
@b .pg{display:flex;align-items:center;gap:.75rem;padding-top:1.25rem}
@b .cnt2{color:var(--st-ink);font:800 .875rem var(--ri-disp)}
@b .idx{margin-top:3.5rem}
@b .stat{padding:0 0 .75rem;border:0;font:800 1rem var(--ri-disp);letter-spacing:0;text-transform:uppercase;color:var(--st-ink)}
@b .stat b{color:var(--st-a1);font-weight:900}
@b .tools{margin-top:0;padding:.5rem 0;border:0;border-top:3px solid var(--st-ink);border-bottom:3px solid var(--st-ink);justify-content:flex-start;gap:.5rem 1.25rem}
@b .ctl{height:auto;padding:.25rem .5rem;border:0;border-radius:0;background:none;color:var(--st-ink);font:800 .9375rem var(--ri-disp)}
@b .ctl.srch{width:auto;min-width:0;margin-left:auto;border:2px solid var(--st-ink);background:var(--st-surface);font-weight:700}
@b .cards{margin-top:2rem;gap:2rem}
@b .story{--ri-sh:5px 5px 0 var(--st-a1);display:flex;flex-direction:column;overflow:visible;border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);box-shadow:var(--ri-sh);cursor:default}
@b .story:nth-child(3n+2){--ri-sh:5px 5px 0 var(--st-a2)}
@b .story:nth-child(3n+3){--ri-sh:5px 5px 0 var(--st-a3)}
@b .story>.pl{order:-1;width:100%;border:0;border-bottom:2px solid var(--st-ink);border-radius:0;background:@DOTS,color-mix(in oklab,var(--st-a2) 70%,var(--st-bg))}
@b .story:nth-child(3n+2)>.pl{background:@DOTY,color-mix(in oklab,var(--st-a3) 75%,var(--st-bg))}
@b .story:nth-child(3n+3)>.pl{background:@DOTB,color-mix(in oklab,var(--st-a1) 22%,var(--st-bg))}
@b .story .mr{order:0;margin:1rem 1.25rem 0}
@b .story :is(h2,h3){order:1;max-width:none;margin:.5rem 1.25rem 0;padding-bottom:1.25rem;font:900 1.375rem/1.05 var(--ri-disp);letter-spacing:-.01em;color:var(--st-ink)}
@b .story .deck{order:2;margin:0 1.25rem 1.25rem;color:var(--st-ink)}
@b .bf{display:flex;flex-wrap:wrap;justify-content:space-between;gap:.75rem 2rem;margin:4rem calc(50% - 50vw) 0;padding:1.25rem max(var(--gutter),calc(50vw - 38rem));background:var(--st-ink);color:var(--st-bg);font:400 .9375rem var(--font)}
@b .bf>span{color:var(--st-bg);font:900 1.25rem var(--ri-disp);text-transform:uppercase;letter-spacing:-.02em}
@b .bf nav{display:flex;gap:1.5rem}
@b .bf a{color:var(--st-bg);font:800 .9375rem var(--ri-disp);text-transform:uppercase}
@b .ah{align-items:flex-start;padding:clamp(2rem,5vw,3.5rem) 0 1.5rem;text-align:left}
@b .ah h1{max-width:none;font:900 clamp(2.5rem,6.4vw,5.25rem)/.92 var(--ri-disp);letter-spacing:-.025em;text-transform:uppercase;color:var(--st-a1);overflow-wrap:anywhere}
@b .ah .eyb{display:inline-block;padding:.2rem .6rem;border:2px solid var(--st-ink);background:var(--st-a3);color:var(--st-on-a3);font:800 .875rem var(--ri-disp);text-transform:uppercase}
@b .ar>.pl{max-width:none;aspect-ratio:16/7;border:2px solid var(--st-ink);border-radius:0;background:@DOTS,color-mix(in oklab,var(--st-a2) 70%,var(--st-bg));box-shadow:6px 6px 0 var(--st-a1)}
@b .bdy .copy{padding:2rem;border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);box-shadow:6px 6px 0 var(--st-a3);font-family:var(--font)}
@b .copy p{font-size:1.125rem;line-height:1.55;color:var(--st-ink)}
@b .copy .note{font-style:normal;font-weight:700}
@b .copy h2{font:900 clamp(1.5rem,3vw,2.25rem)/1 var(--ri-disp);letter-spacing:-.02em;color:var(--st-a1)}
@b .side{font-family:var(--font)}
@b .side>div{margin-bottom:1rem;padding:.75rem 1rem;border:2px solid var(--st-ink);background:var(--st-surface);box-shadow:3px 3px 0 var(--st-a2)}
@b .side dt{font:900 .875rem var(--ri-disp);text-transform:uppercase;color:var(--st-ink)}
@b .side dd{margin:0;color:var(--st-ink)}
@b .toc{height:auto;margin:1.5rem 0;padding:.75rem 1rem;border:2px solid var(--st-ink);border-radius:0;background:var(--st-a3);color:var(--st-on-a3);box-shadow:3px 3px 0 var(--st-ink);font:800 .9375rem var(--ri-disp)}
@b .thread h2{font:900 1.5rem var(--ri-disp);color:var(--st-a1)}
@p{max-width:var(--wide)}
@p .work{gap:2rem;margin-top:.5rem}
@p .tile{--ri-sh:5px 5px 0 var(--st-a1);display:flex;flex-direction:column;overflow:visible;border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);box-shadow:var(--ri-sh);transition:transform .12s,box-shadow .12s}
@p .tile:nth-child(3n+2){--ri-sh:5px 5px 0 var(--st-a2)}
@p .tile:nth-child(3n+3){--ri-sh:5px 5px 0 var(--st-a3)}
@p .tile:hover{transform:translate(2px,2px);box-shadow:3px 3px 0 var(--st-ink)}
@p .tile>.pl,@p .tile>svg{width:100%;border:0;border-bottom:2px solid var(--st-ink);border-radius:0;background:@DOTS,color-mix(in oklab,var(--st-a2) 70%,var(--st-bg))}
@p .tile:nth-child(3n+2)>svg{background:@DOTY,color-mix(in oklab,var(--st-a3) 75%,var(--st-bg))}
@p .tile:nth-child(3n+3)>svg{background:@DOTB,color-mix(in oklab,var(--st-a1) 22%,var(--st-bg))}
@p .tile h2{margin:1rem 1.25rem 0;font:900 1.5rem/1.05 var(--ri-disp);letter-spacing:-.01em;color:var(--st-ink)}
@p .tile p{margin:.25rem 1.25rem 0;color:var(--st-ink);font:400 1rem/1.5 var(--font)}
@p .tile .stamp{align-self:flex-start;margin:.75rem 1.25rem 1.25rem;padding:.15rem .6rem;border:2px solid var(--st-ink);background:var(--st-a3);color:var(--st-on-a3);font:900 .875rem var(--ri-disp)}
@p .wd{display:none}
@p .pff{margin:3rem calc(50% - 50vw) 0;padding:1.5rem max(var(--gutter),calc(50vw - 38rem)) 2rem;background:var(--st-ink);color:var(--st-bg)}
@p .pff .fw{display:none}
@p .pff .fl{margin-top:0;font:400 .9375rem var(--font);color:var(--st-bg)}
@p .pff a,@p .pff .fl span{color:var(--st-bg)}
@p .hero-plate,@p .pair>.pl,@p .pair>svg{overflow:hidden;border:2px solid var(--st-ink);border-radius:0;box-shadow:6px 6px 0 var(--st-a1)}
@p .facts{gap:1.5rem}
@p .facts>div{padding:1rem 1.25rem;border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);box-shadow:4px 4px 0 var(--st-a3)}
@p .facts dt{font:800 .875rem var(--ri-disp);text-transform:uppercase;color:var(--st-ink)}
@p .facts dd{margin:.25rem 0 0;font:900 1.25rem/1.15 var(--ri-disp);color:var(--st-ink)}
@p .tags li{padding:.15rem .6rem;border:2px solid var(--st-ink);border-radius:0;background:var(--st-a3);color:var(--st-on-a3);font:800 .875rem var(--ri-disp)}
@p .pair{gap:2rem}
@p .dsc .cnt,@p .pfd .cnt{color:var(--st-ink)}
@p h1.display:not(.ri-h1){max-width:none;font:900 clamp(2.5rem,6.4vw,5.25rem)/.92 var(--ri-disp);letter-spacing:-.025em;text-transform:uppercase;color:var(--st-a1)}
@media(max-width:52rem){@st .app .bp .fr{grid-template-columns:minmax(0,1fr)}@st .app .bp .fr>.pl{height:auto;aspect-ratio:12/7;border-right:0;border-bottom:2px solid var(--st-ink)}}
`

// riGameCSS draws the game: the board as sheets with a spot offset, the lit cell in the second ink, the hud numerals in the first.
const riGameCSS = `
@a .page[data-layout^=game] .ph:not(.ri-hero){padding-bottom:1rem;border-bottom:3px solid var(--st-ink)}
@a .page[data-layout^=game] .ph:not(.ri-hero) h1{font:900 clamp(2rem,4.4vw,3.5rem)/.95 var(--ri-disp);letter-spacing:-.025em}
@a .page[data-layout^=game] .ph .sub{color:var(--st-ink)}
@a .bar{height:1rem;border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface)}
@a .bar i{border-radius:0;background:var(--st-a1)}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-ink)}
@a .gm .board{gap:.75rem}
@a .cell{border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);box-shadow:3px 3px 0 var(--st-a3);transition:transform .12s,box-shadow .12s}
@a .cell:hover{background:var(--st-a3)}
@a .cell:active{transform:translate(3px,3px);box-shadow:0 0 0 var(--st-a3)}
@a .cell.lit{background:var(--st-a2);box-shadow:3px 3px 0 var(--st-a1)}
@a .hud .row,@a .ctl .rows .row{padding:.75rem 1rem;border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);box-shadow:3px 3px 0 var(--st-a3)}
@a .ctl .rows{display:flex;flex-direction:column;gap:1rem;border-top:0}
@a .hud .big{font:900 2rem/1 var(--ri-disp);letter-spacing:-.03em;color:var(--st-a1)}
@a .rank{color:var(--st-ink);font-weight:900}
@a .row .rt b{font:900 1.25rem/1.15 var(--ri-disp);text-transform:uppercase}
@a .gcab{border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface);box-shadow:5px 5px 0 var(--st-a1)}
@a .gbg,@a .ghud,@a .gstage{border-color:var(--st-ink);background:var(--st-a3)}
@a .gbar{border:2px solid var(--st-ink);border-radius:0;background:var(--st-surface)}
@a .gbar i{background:var(--st-a1)}
@a .gtit h1{font:900 2.5rem/.95 var(--ri-disp)}
`
