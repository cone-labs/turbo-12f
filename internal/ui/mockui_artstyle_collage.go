package ui

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Collage, drawn after design/mock-references/art-styles.md section 5 and the Minick collage page: warm paper with a dotted grid, a
// ransom-note headline where every word is cut from a different torn strip in its own face and colour, polaroids with tape at a few
// fixed angles, a dashed label, white paper slips for the small print, and a black torn block for weight. The strips are the project's own
// hues kept apart, the ink a warm near-black from its text; every tear is a clip-path polygon seeded from the project's name.

func init() {
	registerStyle(artStyle{
		ID:     "collage",
		Tokens: clTokens,
		CSS:    clCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   clLandingHero,
			"shop":      clShopHero,
			"countdown": clCountdownHero,
			"blog":      clBlogHero,
			"portfolio": clPortfolioHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "the plain flavour a styled page is forced into draws its own chevrons and icons (accordion carets, pager, filter pill, nav glyphs), which the lint counts against a house look drawn in another flavour; the style puts no arrow on a button or a link",
			slopCards:  "a collage is paper pinned on paper: cards, plans, tiles and rows are slips and polaroids with the same soft paper shadow",
			slopTilt:   "tilted paper is native to collage: the opening turns at most four ransom words, two polaroids and the label by angles from the fixed bank [-4,-2,1,3,-1]; the other rotations the lint counts are the product, cover and chevron art the templates draw inline",
		},
	})
}

var clScopes = map[string]string{
	"a": "@st .app",
	"s": "@st .app.shop[data-flavour]",
	"c": "@st .app.cd[data-look]",
	"b": "@st .app .bp",
	"p": "@st .app .pf",
}

var clScopeRe = regexp.MustCompile(`@([asbcp])([ {,.:\[])`)

func clCSS(c *mockCtx) string {
	seed := brandSeed(c.spec.Brand)
	css := clBaseCSS + clLandingCSS + clShopCSS + clCountdownCSS + clBlogCSS + clPortfolioCSS + clGameCSS
	css = strings.NewReplacer("{{SERIF}}", fontStacks["serif"], "{{SANS}}", fontStacks["sans"], "{{MONO}}", fontStacks["mono"], "{{DISPLAY}}", fontStacks["display"], "{{ROUND}}", fontStacks["rounded"],
		"{{GRAIN}}", grainURI(.8, 3, .55, "#000000"),
		"{{TORN1}}", clTorn(seed, "s1", 9, 2.2), "{{TORN2}}", clTorn(seed, "s2", 12, 1.8), "{{TORN3}}", clTorn(seed, "s3", 7, 3),
		"{{TORNB}}", tornClip(seed, 28)).Replace(css)
	return clScopeRe.ReplaceAllStringFunc(css, func(m string) string { return clScopes[m[1:2]] + m[2:] })
}

// ---------- tokens ----------

func clHueGap(a, b float64) float64 {
	d := math.Abs(a - b)
	d -= math.Floor(d)
	return math.Min(d, 1-d)
}

func clTooNear(hues []float64, h float64) bool {
	for _, o := range hues {
		if clHueGap(h, o) < .1 {
			return true
		}
	}
	return false
}

// clTokens turns any palette into the collage's: warm paper of the project's background hue, a near-black ink tinted by its text, three torn
// strip colours in its own hues kept apart (a neutral or repeated one is turned away until it clashes), and a black strip. A dark project
// keeps its hues and gets the paper the strips need.
func clTokens(th rolecontext.MockTheme) styleTokens {
	chosen := []string{th.Primary, th.Secondary, th.Accent}
	p0 := .02
	for _, c := range chosen {
		if h, s, _ := hslOf(c); s >= .2 {
			p0 = h
			break
		}
	}
	hues := []float64{p0}
	for _, c := range chosen[1:] {
		h, s, _ := hslOf(c)
		if s < .2 || clTooNear(hues, h) {
			for _, turn := range []float64{.36, .64, .5, .25, .75, .14, .86} {
				if h = math.Mod(p0+turn, 1); !clTooNear(hues, h) {
					break
				}
			}
		}
		hues = append(hues, h)
	}
	hb, sb, lb := hslOf(th.Background)
	bgH, bgS := hb, math.Min(math.Max(sb, .25), .45)
	if sb < .1 || lb < .5 {
		bgH, bgS = p0, .35
	}
	bg := hexOfHSL(bgH, bgS, .93)
	surface := mix(bg, "#ffffff", .72)
	ht, st, _ := hslOf(th.Text)
	inkH := ht
	if st < .08 || readableOn(th.Background) == "#ffffff" {
		inkH = p0
	}
	ink := holdOn(hexOfHSL(inkH, .16, .14), 12, bg, surface)
	a1 := fillAt(hexOfHSL(hues[0], .66, .6), ink, 5.3)
	a2 := fillAt(hexOfHSL(hues[1], .55, .55), ink, 5.3)
	a3 := fillAt(hexOfHSL(hues[2], .85, .72), ink, 5.3)
	t := styleTokens{Bg: bg, Surface: surface, Ink: ink, Line: ink, Action: a3, A1: a1, A2: a2, A3: a3, Link: ink}
	t.Muted = holdOn(mix(ink, bg, .25), styleTextRatio, bg, surface)
	t = t.finish()
	t.OnAction, t.OnA1, t.OnA2, t.OnA3 = ink, ink, ink, ink
	t.Extra = map[string]string{"a4": ink, "on-a4": surface, "paperd": mix(bg, ink, .09)}
	return t
}

// ---------- the pieces ----------

// clTorn is a clip-path polygon that tears all four sides of a box: n points along each edge, each pulled inward by up to amp percent, chosen
// from the seed and the label so the same project tears the same way and each piece of paper tears differently.
func clTorn(seed uint32, label string, n int, amp float64) string {
	jit := func(k string, i int) float64 { return seedFloat(seed, fmt.Sprintf("%s%s%d", label, k, i), 0, amp) }
	var pts []string
	add := func(x, y float64) { pts = append(pts, fmt.Sprintf("%.1f%% %.1f%%", x, y)) }
	for i := 0; i <= n; i++ {
		add(float64(i)*100/float64(n), jit("t", i))
	}
	for i := 1; i < n; i++ {
		add(100-jit("r", i), float64(i)*100/float64(n))
	}
	for i := n; i >= 0; i-- {
		add(float64(i)*100/float64(n), 100-jit("b", i))
	}
	for i := n - 1; i > 0; i-- {
		add(jit("l", i), float64(i)*100/float64(n))
	}
	return "polygon(" + strings.Join(pts, ",") + ")"
}

// clSet is the style of one ransom word: a face, a strip colour and the label on it, in a fixed order so a headline of any length repeats it.
var clSet = []struct{ face, class string }{{"serif", "r0"}, {"display", "r1"}, {"mono", "r2"}, {"round", "r3"}, {"sans", "r4"}}

// clRansom is the headline as one h1 whose words are each cut from their own strip. The first four words turn by the fixed bank; the
// rest lie flat, so a long headline never fills the page with tilted paper.
func clRansom(c *mockCtx, headline string) string {
	seed := brandSeed(c.spec.Brand)
	bank := [4]float64{-3, 2, -1.5, 1}
	var b strings.Builder
	for i, w := range strings.Fields(headline) {
		set := clSet[i%len(clSet)]
		tilt := ""
		if i < len(bank) {
			tilt = fmt.Sprintf(`transform:rotate(%gdeg);`, bank[i])
		}
		fmt.Fprintf(&b, `<span class="cl-w %s" style="%s"><span class="cl-chip" style="clip-path:%s">%s</span></span>`, set.class, tilt, clTorn(seed, fmt.Sprintf("w%d", i), 6, 5), esc(w))
	}
	return b.String()
}

func clPicture(c *mockCtx, variant int) string {
	hill := seedPick(brandSeed(c.spec.Brand), "hill", 3)
	var inner string
	switch variant {
	case 0:
		inner = `<circle cx="130" cy="58" r="26" style="fill:var(--st-a3)"/><path d="M0 120C50 70 90 70 140 112L140 150H0Z" style="fill:var(--st-a1)"/><path d="M60 150C110 84 170 80 220 128V150Z" style="fill:var(--st-a2)"/>`
		if hill == 1 {
			inner = `<circle cx="70" cy="52" r="24" style="fill:var(--st-a3)"/><path d="M0 130C60 90 120 90 220 120V150H0Z" style="fill:var(--st-a1)"/><path d="M110 150C150 100 190 96 220 112V150Z" style="fill:var(--st-a2)"/>`
		}
	default:
		inner = `<rect x="22" y="24" width="82" height="82" rx="6" style="fill:var(--st-a2)"/><circle cx="150" cy="70" r="46" style="fill:var(--st-a1)"/><path d="M96 130L130 62L168 130Z" style="fill:var(--st-a3)"/>`
		if hill == 2 {
			inner = `<circle cx="70" cy="70" r="46" style="fill:var(--st-a1)"/><rect x="108" y="30" width="86" height="86" rx="6" style="fill:var(--st-a2)"/><path d="M40 134L84 62L128 134Z" style="fill:var(--st-a3)"/>`
		}
	}
	return `<svg xmlns="http://www.w3.org/2000/svg" aria-hidden="true" focusable="false" viewBox="0 0 220 150" preserveAspectRatio="xMidYMid slice">` + inner + `</svg>`
}

// clBoard is the pinboard beside a headline: a teal and a black torn block, two polaroids with tape, a dashed label and a yellow scrap. The
// polaroids' captions are the screen's own item titles.
func clBoard(c *mockCtx, label string) string {
	cap := func(i int) string {
		if i < len(c.scr.Items) {
			if t := strings.TrimSpace(c.scr.Items[i].Title); t != "" {
				return t
			}
		}
		return strings.TrimSpace(c.spec.Brand)
	}
	seed := brandSeed(c.spec.Brand)
	var b strings.Builder
	b.WriteString(`<div class="cl-board" aria-hidden="true">`)
	fmt.Fprintf(&b, `<span class="cl-block b1" style="clip-path:%s"></span><span class="cl-block b2" style="clip-path:%s"></span><span class="cl-block b3" style="clip-path:%s"></span>`, clTorn(seed, "b1", 8, 3), clTorn(seed, "b2", 7, 4), clTorn(seed, "b3", 6, 3))
	for i := range 2 {
		fmt.Fprintf(&b, `<figure class="cl-polaroid p%d"><i class="cl-tape"></i><div class="cl-photo">%s</div><figcaption>%s</figcaption></figure>`, i+1, clPicture(c, i), esc(cap(i)))
	}
	if label != "" {
		b.WriteString(`<span class="cl-label">` + esc(label) + `</span>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

func clSlip(text, class string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	return `<p class="` + class + ` cl-slip">` + esc(text) + `</p>`
}

func clLandingHero(c *mockCtx) string {
	s := c.scr
	return `<header class="cl-hero" data-k="hero"><div class="cl-copy"><h1 class="display">` + clRansom(c, s.Headline) + `</h1>` + clSlip(s.Tagline, "lede") + c.ctaButton("lg") + `</div>` + clBoard(c, s.Eyebrow) + `</header>`
}

func clShopHero(c *mockCtx) string {
	s := c.scr
	link := ""
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			link = c.screenLink("cl-go", cart, esc(s.Cta))
		} else {
			link = `<span class="cl-go">` + esc(s.Cta) + `</span>`
		}
	}
	return `<header class="cl-hero sm" data-k="header"><div class="cl-copy"><h1>` + clRansom(c, s.Headline) + `</h1>` + clSlip(s.Tagline, "sub") + link + `</div>` + clBoard(c, "") + `</header>`
}

func clCountdownHero(c *mockCtx) string {
	s := c.scr
	t := c.countdownTarget()
	var b strings.Builder
	b.WriteString(`<header class="cl-hero cdh" data-k="hero"><div class="cl-copy">`)
	if s.Eyebrow != "" {
		b.WriteString(`<p class="lbl cl-tag">` + esc(s.Eyebrow) + `</p>`)
	}
	b.WriteString(`<h1 class="display plain">` + clRansom(c, s.Headline) + `</h1><p class="cd-date"><span class="cl-date">` + esc(t.Format("2 January 2006")) + `</span>`)
	where := place(s.Tagline)
	if where {
		b.WriteString(`<em>` + esc(s.Tagline) + `</em>`)
	}
	b.WriteString(`</p>`)
	if s.Tagline != "" && !where {
		b.WriteString(clSlip(s.Tagline, "lede"))
	}
	b.WriteString(`</div><div class="cl-tiles">` + c.cdClock(c.cdLook(), t) + `</div></header>`)
	return b.String()
}

func clBlogHero(c *mockCtx) string {
	s := c.scr
	cta := ""
	if len(s.Items) < 3 && s.Cta != "" {
		cta = `<div class="acts-row"><button type="button" class="btn ghost chip">` + esc(s.Cta) + `</button></div>`
	}
	return `<header class="cl-hero sm" data-k="header"><div class="cl-copy"><h1>` + clRansom(c, s.Headline) + `</h1>` + clSlip(s.Tagline, "lede") + cta + `</div>` + clBoard(c, "") + `</header>`
}

func clPortfolioHero(c *mockCtx) string {
	s := c.scr
	return `<header class="cl-hero sm" data-k="header"><div class="cl-copy"><h1 class="display">` + clRansom(c, s.Headline) + `</h1>` + clSlip(s.Tagline, "cnt") + ghostIf(s.Cta) + `</div>` + clBoard(c, "") + `</header>`
}

// ---------- the skin ----------

const clBaseCSS = `
@st{--wide:69.5rem;--cl-shadow:0 1px 1px color-mix(in oklab,var(--st-ink) 18%,transparent),0 8px 14px -6px color-mix(in oklab,var(--st-ink) 38%,transparent);--cl-drop:drop-shadow(0 1px 0 color-mix(in oklab,var(--st-ink) 22%,transparent)) drop-shadow(0 7px 7px color-mix(in oklab,var(--st-ink) 22%,transparent));--cl-serif:{{SERIF}};--cl-mono:{{MONO}};--cl-disp:{{DISPLAY}};--font:{{SANS}};--ui:var(--font);--r:3px;--r-sm:2px;--on-p:var(--st-ink);--field:var(--st-surface);--glass:transparent;color-scheme:light;font-weight:500;background-color:var(--st-bg);background-image:radial-gradient(circle,color-mix(in oklab,var(--st-ink) 9%,transparent) 0 1px,transparent 1.5px);background-size:14px 14px}
@st::after{content:"";position:fixed;inset:0;z-index:2;pointer-events:none;background:{{GRAIN}};mix-blend-mode:multiply;opacity:.14}
@a{background:transparent}
@a a:focus-visible,@a button:focus-visible,@a summary:focus-visible{outline:3px dashed var(--st-ink);outline-offset:4px}
@a h1,@a h2,@a h3{font-family:var(--cl-serif);font-weight:800;letter-spacing:-.015em;color:var(--st-ink)}
@a .btn{min-height:3.25rem;height:auto;padding:0 1.75rem;border:2px dashed var(--st-ink);border-radius:2px;background:var(--st-action);color:var(--st-on-action);box-shadow:var(--cl-shadow);font:700 1.0625rem/1.1 var(--cl-mono);letter-spacing:0;text-transform:none;white-space:normal;text-align:center;transition:transform .12s}
@a .btn:hover{filter:none;transform:translateY(-2px)}
@a .btn:active{transform:translateY(1px)}
@a .btn.ghost{min-height:2.5rem;padding:0 1.125rem;border-style:dashed;background:var(--st-surface);color:var(--st-ink);box-shadow:none;font-size:.9375rem}
@a .btn.ghost:hover{background:var(--st-a3)}
@a .link{color:var(--st-ink);font-weight:800;text-decoration:underline;text-decoration-style:wavy;text-decoration-thickness:2px;text-underline-offset:4px}
@a .lede,@a .sub{color:var(--st-ink);font-weight:500}
@a .eyb,@a .lbl{color:var(--st-muted);font-family:var(--cl-mono);font-weight:700}
@a .price{font-family:var(--cl-serif);font-weight:800;font-variant-numeric:tabular-nums}
@a .tb{position:static;display:flex;flex-wrap:wrap;align-items:center;height:auto;min-height:0;padding:1.25rem max(var(--gutter),calc(50% - 34.75rem));overflow:visible;mask:none;animation:none;background:transparent;border-bottom:0;gap:.75rem 1rem}
@a .tb nav{display:flex;flex:0 1 auto;flex-wrap:wrap;gap:.5rem;align-items:center;min-width:0;max-width:100%}
@a .tb nav a{display:inline-flex;align-items:center;height:auto;padding:.375rem .875rem;background:var(--st-ink);color:var(--st-surface);font:700 .9375rem/1.2 var(--cl-mono);white-space:normal;text-align:center;clip-path:{{TORN2}}}
@a .tb nav a:nth-child(2n){background:var(--st-a1);color:var(--st-ink)}
@a .tb nav a:nth-child(3n){background:var(--st-a2);color:var(--st-ink)}
@a .tb nav a:hover{background:var(--st-a3);color:var(--st-ink)}
@a .tb nav a.on{background:var(--st-a3);color:var(--st-ink)}
@a .tb nav a.on::after{display:none}
@a .brand{max-width:100%;min-width:0;gap:0;padding:0;border:0;background:none;color:var(--st-ink);box-shadow:none;font:800 1.5rem/1 var(--cl-serif);font-variant:small-caps;letter-spacing:.01em}
@a .brand i{display:none}
@a .brand span,@a .tb .brand span{white-space:normal;font:800 1.5rem/1 var(--cl-serif);font-variant:small-caps;letter-spacing:.01em;text-transform:none;overflow-wrap:break-word}
@a .cl-w{display:inline-block;max-width:100%;filter:var(--cl-drop)}
@a .cl-chip{display:inline-block;max-width:100%;padding:.12em .34em .16em;font:800 1em/1.05 var(--cl-serif);overflow-wrap:anywhere}
@a .cl-w.r0 .cl-chip{background:var(--st-a1);color:var(--st-ink);font-family:var(--cl-serif)}
@a .cl-w.r1 .cl-chip{background:var(--st-a2);color:var(--st-ink);font-family:var(--cl-disp);font-weight:900;text-transform:uppercase;letter-spacing:.01em}
@a .cl-w.r2 .cl-chip{background:var(--st-surface);color:var(--st-ink);font-family:var(--cl-mono);font-weight:700;letter-spacing:-.02em}
@a .cl-w.r3 .cl-chip{background:var(--st-a3);color:var(--st-ink);font-family:{{ROUND}};font-weight:800}
@a .cl-w.r4 .cl-chip{background:var(--st-a4);color:var(--st-on-a4);font-family:{{SANS}};font-weight:900}
@a .cl-slip{display:block;margin-top:1.5rem;max-width:30rem;padding:.875rem 1.125rem;background:var(--st-surface);color:var(--st-ink);font:500 1.125rem/1.45 {{SANS}};clip-path:{{TORN3}};filter:none}
@a .cl-hero{position:relative;isolation:isolate;display:grid;grid-template-columns:minmax(0,1.1fr) minmax(0,1fr);align-items:center;gap:2rem;min-height:clamp(30rem,calc(100svh - 6rem),46rem);padding:1.5rem 0 3rem}
@a .cl-copy{display:flex;flex-direction:column;align-items:flex-start;min-width:0}
@a .cl-hero h1{display:flex;flex-wrap:wrap;gap:.45rem .6rem;max-width:none;margin:0;font:800 clamp(2.25rem,6.2vw,5rem)/1.05 var(--cl-serif);letter-spacing:0}
@a .cl-hero.sm h1{font-size:clamp(2rem,4.6vw,3.5rem)}
@a .cl-hero.sm{min-height:0;padding-block:1rem 2rem}
@a .cl-hero.sm .cl-board{max-width:26rem}
@a .cl-hero .btn,@a .cl-hero .acts-row{margin-top:1.75rem}
@a .cl-board{position:relative;width:100%;max-width:34rem;aspect-ratio:1/1;margin-inline:auto}
@a .cl-block{position:absolute;display:block}
@a .cl-block.b1{left:2%;top:30%;width:56%;height:40%;background:var(--st-a2)}
@a .cl-block.b2{right:2%;top:4%;width:36%;height:28%;background:var(--st-a4)}
@a .cl-block.b3{right:8%;bottom:6%;width:40%;height:24%;background:var(--st-a3)}
@a .cl-polaroid{position:absolute;margin:0;padding:.625rem .625rem 2.25rem;background:var(--st-surface);box-shadow:var(--cl-shadow)}
@a .cl-polaroid.p1{left:14%;top:2%;width:44%;transform:rotate(-4deg)}
@a .cl-polaroid.p2{right:6%;top:32%;width:46%;transform:rotate(3deg)}
@a .cl-photo{aspect-ratio:220/150;overflow:hidden;background:var(--st-a2)}
@a .cl-photo svg{display:block;width:100%;height:100%;max-width:none}
@a .cl-polaroid figcaption{position:absolute;left:.625rem;right:.625rem;bottom:.5rem;overflow:hidden;font:italic 600 .9375rem/1.3 var(--cl-serif);text-align:center;text-overflow:ellipsis;white-space:nowrap;color:var(--st-ink)}
@a .cl-tape{position:absolute;z-index:2;left:50%;top:-.75rem;width:4.5rem;height:1.5rem;margin-left:-2.25rem;background:color-mix(in oklab,var(--st-a3) 82%,transparent);clip-path:polygon(0 0,100% 0,96% 25%,100% 50%,96% 75%,100% 100%,0 100%,4% 75%,0 50%,4% 25%)}
@a .cl-label{position:absolute;left:2%;bottom:5%;max-width:60%;padding:.5rem .875rem;border:2px dashed var(--st-ink);background:var(--st-surface);color:var(--st-ink);box-shadow:var(--cl-shadow);font:700 .9375rem/1.25 var(--cl-mono);transform:rotate(-1deg)}
@media(max-width:56rem){@st .app .cl-hero{grid-template-columns:minmax(0,1fr);gap:1.5rem;min-height:0;padding-top:1rem}@st .app .cl-board{max-width:26rem}}
@media(max-width:40rem){@st .app .cl-hero h1{gap:.25rem .375rem}@st .app .cl-slip{font-size:1rem}@st .app .cl-board{aspect-ratio:1/1.05}@st .app .cl-label{font-size:.8125rem}}
`

const clLandingCSS = `
@a .lp-tb{justify-content:space-between}
@a .lp-tb nav{margin-left:auto;margin-inline:auto 0}
@a .lp-tb .tbr{display:none}
@media(max-width:40rem){@st .app .lp-tb nav{display:none}@st .app .lp-tb .tbr{display:block;margin-left:auto}@st .app .lp-tb .lp-next{display:inline-flex;min-height:0;padding:.375rem .875rem;background:var(--st-a3);color:var(--st-ink);font:700 .9375rem var(--cl-mono);text-decoration:none;clip-path:{{TORN2}}}}
@a .lp-mn{padding-top:0}
@a .lp>*+*{margin-top:4.5rem}
@a .lp>.cl-hero+*{margin-top:3rem}
@a .points,@a .plans{gap:1.75rem}
@a .pt:nth-child(n){position:relative;display:flex;flex-direction:column;gap:.5rem;min-height:0;padding:2rem 1.5rem 1.5rem;border-radius:2px;background:var(--st-surface);box-shadow:var(--cl-shadow);cursor:default}
@a .pt .idx{position:absolute;top:-.75rem;left:1.25rem;display:block;width:4.5rem;height:1.5rem;font-size:0;color:transparent;background:color-mix(in oklab,var(--st-a3) 82%,transparent);clip-path:polygon(0 0,100% 0,96% 25%,100% 50%,96% 75%,100% 100%,0 100%,4% 75%,0 50%,4% 25%)}
@a .pt:nth-child(2n) .idx{background:color-mix(in oklab,var(--st-a2) 82%,transparent)}
@a .pt:nth-child(3n) .idx{background:color-mix(in oklab,var(--st-a1) 82%,transparent)}
@a .pt h3{font:800 1.5rem/1.1 var(--cl-serif)}
@a .pt p{margin:0;color:var(--st-muted);font-size:1.0625rem}
@a .plan{position:relative;display:flex;flex-direction:column;align-items:flex-start;gap:.75rem;min-height:0;padding:1.75rem;border-radius:2px;background:var(--st-surface);box-shadow:var(--cl-shadow);cursor:default}
@a .plan:nth-child(n){background:var(--st-surface)}
@a .plan:nth-child(2){background:var(--st-a3);transform:rotate(1deg) translateY(-.5rem)}
@a .plan h3{font:800 1.5rem/1.1 var(--cl-serif)}
@a .plan .price{font-size:3.5rem;line-height:1;letter-spacing:-.03em}
@a .plan .per{display:inline;color:var(--st-ink);font:700 1rem var(--cl-mono)}
@a .plan p{margin:0;color:var(--st-ink)}
@a .plan .btn.ghost,@a .lp-head .btn{margin-top:1rem;font:700 .9375rem/1.1 var(--cl-mono)}
@a .lp-end{display:grid;grid-template-columns:minmax(0,3fr) minmax(0,2fr);gap:1.75rem}
@a .lp-el,@a .lp-er{display:flex;flex-direction:column;gap:1.75rem}
@a .lp-big{flex:1;padding:2.25rem;background:var(--st-a4);clip-path:{{TORN1}}}
@a .lp-big h2{max-width:12em;color:var(--st-on-a4);font:800 clamp(2rem,4.4vw,3.25rem)/1.05 var(--cl-serif)}
@a .lp-cta{display:flex;align-items:center;padding:0;border:0;background:none;color:var(--st-ink)}
@a .lp-cta .lpb{min-height:3.25rem;padding:0 1.75rem;border:2px dashed var(--st-ink);border-radius:2px;background:var(--st-action);color:var(--st-on-action);box-shadow:var(--cl-shadow);font:700 1.0625rem/1.1 var(--cl-mono)}
@a .lp-cta .lpb::after,@a .lp-cta .ic{display:none}
@a .lp-art{position:relative;flex:1;min-height:9rem;overflow:hidden;background:var(--st-a2);clip-path:{{TORN2}}}
@a .lp-art svg{display:none}
@a .lp-art::before{content:"";position:absolute;left:12%;top:18%;width:5rem;height:5rem;border-radius:50%;background:var(--st-a3)}
@a .lp-art::after{content:"";position:absolute;left:-10%;right:-10%;bottom:-40%;height:80%;border-radius:50%;background:var(--st-a1)}
@a .lp-links{display:flex;flex-direction:column;align-items:flex-start;gap:1rem;padding:1.25rem 1.5rem;background:var(--st-surface);box-shadow:var(--cl-shadow)}
@a .lp-foot nav a{display:inline-flex;padding:.375rem .875rem;background:var(--st-ink);color:var(--st-surface);font:700 .9375rem var(--cl-mono)}
@a .lp-foot nav a.on{background:var(--st-a3);color:var(--st-ink)}
@a .lp-foot>.lp-links{flex-direction:row;align-items:center;justify-content:space-between}
@a .lp-fine{color:var(--st-ink);font:700 .9375rem var(--cl-mono)}
@container (max-width:56rem){@st .app .lp-end{grid-template-columns:minmax(0,1fr)}}
`

const clShopCSS = `
@s .ann{min-height:0;padding:.5rem var(--gutter);background:var(--st-ink);color:var(--st-surface);font:700 .9375rem/1.2 var(--cl-mono);letter-spacing:0;clip-path:{{TORNB}}}
@s .sh{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 1rem;width:calc(100% - 2 * var(--gutter));max-width:69.5rem;min-height:0;padding:1.125rem 0;border:0}
@s .wm{justify-self:auto;padding:0;font:800 1.5rem/1 var(--cl-serif);font-variant:small-caps;letter-spacing:.01em;text-align:left;color:var(--st-ink)}
@s .sh nav{display:flex;flex:1;flex-wrap:wrap;gap:.5rem;justify-content:flex-end;max-width:none;padding:0;overflow:visible;mask:none;animation:none}
@s .sh nav a{padding:.375rem .875rem;background:var(--st-ink);color:var(--st-surface);font:700 .9375rem/1.2 var(--cl-mono);text-decoration:none;clip-path:{{TORN2}}}
@s .sh nav a:nth-child(2n){background:var(--st-a1);color:var(--st-ink)}
@s .sh nav a:hover,@s .sh nav a[aria-current]{background:var(--st-a3);color:var(--st-ink)}
@s .sh .srch{display:none}
@s .tools{gap:.5rem;margin-left:0}
@s .cartl{gap:.5rem;padding:.375rem .875rem;background:var(--st-a3);color:var(--st-ink);font:700 .9375rem/1.2 var(--cl-mono);text-decoration:none;clip-path:{{TORN2}}}
@s .bag b{position:static;min-width:1.5rem;height:1.5rem;border:2px dashed var(--st-ink);background:var(--st-surface);color:var(--st-ink);font-weight:800}
@s .bag{width:auto;height:auto;display:inline-flex;gap:.375rem;align-items:center}
@s .sx{width:calc(100% - 2 * var(--gutter));max-width:69.5rem}
@s .cl-go{display:inline-flex;align-items:center;justify-content:center;min-height:3.25rem;margin-top:1.75rem;padding:0 1.75rem;border:2px dashed var(--st-ink);border-radius:2px;background:var(--st-a3);color:var(--st-ink);box-shadow:var(--cl-shadow);font:700 1.0625rem/1.1 var(--cl-mono);text-decoration:none}
@s .cl-hero.sm{min-height:0;padding-bottom:2rem}
@s .tbar{min-height:0;margin:2rem 0 1.5rem;gap:.75rem 1.25rem}
@s .tbar .tf{padding:.375rem .875rem;border:2px dashed var(--st-ink);border-radius:2px;background:var(--st-surface);font:700 .875rem var(--cl-mono)}
@s .tbar .lb,@s .tbar .cnt{color:var(--st-ink);font:700 .875rem var(--cl-mono)}
@s .tbar .cv svg{width:.875rem;height:.875rem}
@s .shelf{gap:1.75rem}
@s .product{position:relative;display:flex;flex-direction:column;gap:0;grid-row:auto;padding:.75rem .75rem 1.25rem;overflow:visible;border:0;border-radius:2px;background:var(--st-surface);box-shadow:var(--cl-shadow);cursor:default}
@s .product::before{content:"";position:absolute;z-index:2;left:50%;top:-.75rem;width:4.5rem;height:1.5rem;margin-left:-2.25rem;background:color-mix(in oklab,var(--st-a3) 82%,transparent);clip-path:polygon(0 0,100% 0,96% 25%,100% 50%,96% 75%,100% 100%,0 100%,4% 75%,0 50%,4% 25%)}
@s .product:nth-child(1){transform:rotate(-1.5deg)}
@s .product:nth-child(3){transform:rotate(1deg)}
@s .product>.plate{margin:0;aspect-ratio:4/3;border-radius:0;background:var(--st-a2)}
@s .product:nth-child(3n+1)>.plate{background:var(--st-a1)}
@s .product:nth-child(3n+3)>.plate{background:var(--st-a3)}
@s .plate.pa svg{inset:8%;width:84%;height:84%;--m0:var(--st-surface)!important;--m1:var(--st-surface)!important;--m2:var(--st-surface)!important;--m3:var(--st-ink)!important;--m4:var(--st-surface)!important;--m5:var(--st-surface)!important;--m6:var(--st-ink)!important;--g0:var(--st-ink)!important;--g1:var(--st-ink)!important;--g2:var(--st-ink)!important;--g3:var(--st-surface)!important}
@s .plate.pa svg ellipse[cy="89"],@s .plate.pa svg ellipse[style*="fill:var(--m3)"]{display:none}
@s .product>*{align-self:stretch;justify-self:stretch}
@s .product>h3{margin:1rem .5rem 0;font:800 1.375rem/1.1 var(--cl-serif)}
@s .product>.t{margin:.5rem .5rem 0;color:var(--st-muted);font-size:1rem}
@s .product>.cost{margin:.75rem .5rem 0;font-size:1.5rem}
@s .product>footer{margin:auto .5rem 0;padding-top:.75rem}
@s .product>footer .btn{width:auto}
@s .product>footer .btn.ghost{min-height:2.5rem;background:var(--st-a3);font-size:.9375rem;font-weight:700}
@s .product>footer .btn.ghost:hover{background:var(--st-a1)}
@s .badge{top:1.25rem;left:1.25rem;bottom:auto;padding:.25rem .625rem;border:2px dashed var(--st-ink);border-radius:2px;background:var(--st-surface);color:var(--st-ink);font:700 .8125rem var(--cl-mono);box-shadow:none}
@s .cost .price{font-size:1.5rem}
@s .cost .per{font-size:.875rem;font-weight:700;color:var(--st-ink)}
@s .cost .was{color:var(--st-muted)}
@s .sf{width:100%;max-width:none;margin:5rem 0 0;padding:2.5rem var(--gutter) 1.25rem;background:var(--st-ink);color:var(--st-surface);clip-path:polygon(0 3%,6% 0,14% 2.5%,23% .5%,31% 3%,42% 0,52% 2%,61% .5%,70% 3%,81% 0,90% 2.5%,100% 1%,100% 100%,0 100%)}
@s .fg{max-width:69.5rem;padding:2.5rem 0;border:0}
@s .fh{font:800 1.375rem/1.1 var(--cl-serif);color:var(--st-surface)}
@s .sf :is(.fc,.fs,.fsub,a,p,span,li){color:var(--st-surface)}
@s .fs{max-width:69.5rem;border-top:2px dashed color-mix(in oklab,var(--st-surface) 50%,transparent)}
@s .nlf{border:2px dashed var(--st-surface);border-radius:2px;background:var(--st-surface)}
@s .sf .nlf *{color:var(--st-ink)}
@s .pdx{max-width:none;padding-top:2.5rem;gap:2.5rem}
@s .gal .plate.pa{border:0;background:var(--st-a2);padding:0;box-shadow:var(--cl-shadow)}
@s .gal .plate.pa:nth-child(3n+1){background:var(--st-a1)}
@s .gal .plate.pa:nth-child(3n+3){background:var(--st-a3)}
@s .gal .main{outline:.75rem solid var(--st-surface);box-shadow:var(--cl-shadow)}
@s .info h1,@s .info .cost{color:var(--st-ink)}
@s .info h1{font:800 clamp(2.25rem,4.6vw,3.5rem)/1.02 var(--cl-serif)}
@s .info .eyb{display:inline-block;align-self:flex-start;padding:.25rem .75rem;border:2px dashed var(--st-ink);background:var(--st-surface);color:var(--st-ink);font:700 .8125rem var(--cl-mono);letter-spacing:0;text-transform:none}
@s .pdx .cost{font-size:2rem}
@s .price.big{font-size:3rem;line-height:1}
@s .opt .lbl,@s .ql{color:var(--st-ink);font:700 .875rem var(--cl-mono)}
@s .pill span{min-height:2.75rem;padding:0 1.125rem;border:2px dashed var(--st-ink);border-radius:2px;background:var(--st-surface);font:700 .9375rem var(--cl-mono)}
@s .pill:has(input:checked) span{background:var(--st-a3);color:var(--st-ink)}
@s .pill:has(input:focus-visible) span{outline:3px dashed var(--st-ink);outline-offset:3px}
@s .qty{border:2px dashed var(--st-ink);border-radius:2px;background:var(--st-surface);font-weight:800;min-height:3.25rem}
@s .buyrow{gap:1rem}
@s .buyrow .btn{min-height:3.25rem;border-radius:2px}
@s .buyrow .btn.ghost{background:var(--st-surface);font-weight:700}
@s .accs{border-top:0;display:flex;flex-direction:column;gap:.75rem}
@s .acc{border:2px dashed var(--st-ink);border-radius:2px;background:var(--st-surface)}
@s .acc summary{padding:.875rem 1.125rem;font-weight:800}
@s .acc p{padding:0 1rem 1rem calc(1rem + 1.25rem + .75rem);color:var(--st-ink)}
@s .rel{max-width:69.5rem}
@s .rel h2{font:800 clamp(2rem,4.4vw,3rem)/1.05 var(--cl-serif);margin-bottom:1.75rem}
@s .rcs{gap:1.5rem}
@s .rc{padding:.5rem .5rem 1rem;border-radius:2px;background:var(--st-surface);box-shadow:var(--cl-shadow)}
@s .rc .plate{border-radius:0;background:var(--st-a1)}
@s .rc:nth-child(2n) .plate{background:var(--st-a2)}
@s .rc h3,@s .rc .cost{margin-inline:.5rem}
@s .rc h3{margin-top:.75rem;font:800 1.125rem/1.15 var(--cl-serif)}
@s .cartpg .sp{padding:2rem 0 1.5rem;gap:1rem 2rem}
@s .cartpg .sp h1{font:800 clamp(2.5rem,6vw,4rem)/1 var(--cl-serif)}
@s .sp .link{display:inline-flex;padding:.375rem .875rem;border:2px dashed var(--st-ink);background:var(--st-surface);font:700 .875rem var(--cl-mono);text-decoration:none}
@s .th{border-bottom:2px dashed var(--st-ink);color:var(--st-ink);font:700 .8125rem var(--cl-mono);letter-spacing:0}
@s .lines{display:flex;flex-direction:column;gap:1.25rem;margin-top:0}
@s .line{padding:1rem;border-radius:2px;background:var(--st-surface);box-shadow:var(--cl-shadow)}
@s .line .plate{border-radius:0;background:var(--st-a1)}
@s .line:nth-child(2n) .plate{background:var(--st-a2)}
@s .line .rt b{font:800 1.25rem/1.15 var(--cl-serif)}
@s .line .lu,@s .line .lu .price{color:var(--st-muted)}
@s .lq{min-height:2.75rem;border:2px dashed var(--st-ink);border-radius:2px;background:var(--st-surface);font-weight:800}
@s .rm{border:2px dashed var(--st-ink);border-radius:50%;background:var(--st-surface);color:var(--st-ink)}
@s .sumpanel{position:static;width:min(100%,24rem);justify-self:end;align-self:end;gap:1rem;padding:1.5rem;border-radius:2px;background:var(--st-a3);box-shadow:var(--cl-shadow);text-align:left}
@s .sumtot{justify-content:space-between}
@s .sumtot span,@s .sumtot b{font:800 1.5rem/1.1 var(--cl-serif)}
@s .note{color:var(--st-ink);font-weight:600;font-size:.875rem}
@s .sumpanel .btn{width:100%;background:var(--st-surface);min-height:3.25rem}
@media(max-width:40rem){@st .app.shop[data-flavour] .sh{display:flex;flex-wrap:nowrap}@st .app.shop[data-flavour] .sh .bg{display:none}@st .app.shop[data-flavour] .sh nav{display:none}@st .app.shop[data-flavour] .wm{font-size:1.25rem}}
`

const clCountdownCSS = `
@c{--cd-pad:var(--gutter);background:transparent}
@c .cd-ebar,@c .cd-ch,@c .cd-sign{width:calc(100% - 2 * var(--gutter));max-width:69.5rem;margin-inline:auto;padding-inline:0}
@c .cd-ebar{position:static;display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 1rem;padding-block:1.125rem;border:0;background:transparent}
@c .cd-mono{padding:0;border:0;background:none;color:var(--st-ink)}
@c .cd-mono svg{display:none}
@c .cd-mono span{color:var(--st-ink);font:800 1.5rem/1 var(--cl-serif);font-variant:small-caps;letter-spacing:.01em;text-transform:none}
@c .cd-elinks{display:flex;flex-wrap:wrap;gap:.5rem;margin-left:auto}
@c .cd-elinks a{padding:.375rem .875rem;background:var(--st-ink);color:var(--st-surface);font:700 .9375rem/1.2 var(--cl-mono);letter-spacing:0;text-transform:none;clip-path:{{TORN2}}}
@c .cd-elinks a.on,@c .cd-elinks a[aria-current]{background:var(--st-a3);color:var(--st-ink)}
@c .cd-ebar .btn{min-height:2.5rem;padding:0 1.125rem;font:700 .9375rem/1.1 var(--cl-mono)}
@c .cd-dots{display:none}
@c .cl-hero.cdh{width:calc(100% - 2 * var(--gutter));max-width:69.5rem;margin-inline:auto;grid-template-columns:minmax(0,1fr);gap:1.5rem;min-height:0;padding:2rem 0 2rem}
@c .cl-tag{display:inline-block;margin:0 0 1rem;padding:.375rem .875rem;border:2px dashed var(--st-ink);background:var(--st-surface);color:var(--st-ink);font:700 .9375rem/1.2 var(--cl-mono);letter-spacing:0;text-transform:none;box-shadow:var(--cl-shadow)}
@c .cl-hero h1.display.plain{font:800 clamp(2rem,5.6vw,4.25rem)/1.05 var(--cl-serif)}
@c .cd-date{margin:1.25rem 0 0;gap:.75rem 1rem;font:700 1.125rem/1.3 var(--cl-mono);color:var(--st-ink)}
@c .cl-date{display:inline-block;padding:.25rem .875rem;border:2px dashed var(--st-ink);background:var(--st-a3);box-shadow:var(--cl-shadow);font:700 1.125rem/1.2 var(--cl-mono)}
@c .cd-date em{font-style:normal;font-weight:700}
@c .cl-hero .lede{margin-top:1.25rem;font-style:normal}
@c .cl-tiles{position:relative;z-index:2;width:100%;max-width:46rem}
@c .clk{gap:.75rem;align-items:stretch}
@c .clock{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:1rem;max-width:none;padding:0;border:0}
@c .clock>div{display:flex;flex-direction:column;align-items:center;justify-content:center;gap:.125rem;min-height:6.5rem;padding:.75rem .5rem;background:var(--st-a1);color:var(--st-ink);clip-path:{{TORN3}}}
@c .clock>div:nth-child(2){background:var(--st-a2);clip-path:{{TORN2}}}
@c .clock>div:nth-child(3){background:var(--st-a3);clip-path:{{TORN1}}}
@c .clock>div:nth-child(4){background:var(--st-a4);color:var(--st-on-a4)}
@c .clock>div::before{display:none}
@c .clock b{font:800 clamp(2rem,4.6vw,3.25rem)/1 var(--cl-serif);letter-spacing:-.02em;font-variant-numeric:tabular-nums;color:inherit}
@c .clock span{margin:0;color:inherit;font:700 .8125rem/1 var(--cl-mono);letter-spacing:0;text-transform:none}
@c .when{color:var(--st-ink);font:700 .875rem/1.3 var(--cl-mono);font-style:normal;text-align:left}
@c .cd-ch{display:grid;grid-template-columns:minmax(0,15rem) minmax(0,1fr);gap:2rem 3rem;padding-block:4rem 0;border:0}
@c .cd-side{gap:.75rem}
@c .cd-side .lbl{display:inline-block;padding:.25rem .75rem;border:2px dashed var(--st-ink);background:var(--st-surface);color:var(--st-ink);font:700 .8125rem/1.2 var(--cl-mono);letter-spacing:0;text-transform:none}
@c .cd-side h2,@c h1.cd-t{font:800 clamp(2rem,4.4vw,3rem)/1.05 var(--cl-serif)}
@c .cd-side .lede{font-size:1.125rem;font-style:normal;color:var(--st-ink)}
@c .sched{display:flex;flex-direction:column;gap:1.25rem}
@c .sched .row{display:grid;grid-template-columns:7rem minmax(0,1fr);align-items:center;gap:1rem;padding:1rem 1.25rem;border-radius:2px;background:var(--st-surface);box-shadow:var(--cl-shadow);cursor:default}
@c .sched .row:first-child{padding-top:1rem}
@c .sched .row:last-child{padding-bottom:1rem;border-bottom:0}
@c .sched .t{justify-self:start;padding:.375rem .75rem;background:var(--st-a1);color:var(--st-ink);font:700 .9375rem/1 var(--cl-mono);letter-spacing:0;text-transform:none;clip-path:{{TORN2}}}
@c .sched .row:nth-child(3n+2) .t{background:var(--st-a2)}
@c .sched .row:nth-child(3n+3) .t{background:var(--st-a3)}
@c .sched .rt b{font:800 1.375rem/1.15 var(--cl-serif)}
@c .sched .rt small{margin-top:.25rem;color:var(--st-muted);font-size:1rem;font-style:normal}
@c .sched .meta{color:var(--st-ink);font:700 .875rem/1.2 var(--cl-mono);letter-spacing:0;text-transform:none}
@c .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
@c .cd-sign{display:flex;flex-direction:column;align-items:center;gap:.75rem;margin-block:4rem 0;padding:2.25rem 1.5rem;background:var(--st-a3);clip-path:{{TORN1}};text-align:center}
@c .cd-sign svg{display:none}
@c .cd-sign b{font:800 clamp(2rem,4.4vw,3rem)/1.05 var(--cl-serif);font-style:normal;letter-spacing:-.01em;color:var(--st-ink)}
@c .cd-sign span{color:var(--st-ink);font:700 .9375rem/1.2 var(--cl-mono);letter-spacing:0;text-transform:none}
@c .cd-foot{width:100%;max-width:none;margin:4rem 0 0;padding:1.75rem var(--gutter) 1.25rem;background:var(--st-ink);color:var(--st-surface);font:700 .9375rem/1.2 var(--cl-mono);letter-spacing:0;text-transform:none;clip-path:polygon(0 8%,7% 0,15% 7%,25% 1%,34% 8%,45% 0,54% 6%,64% 1%,73% 8%,84% 0,92% 6%,100% 2%,100% 100%,0 100%)}
@c .cd-choices{gap:1.25rem}
@c .cd-choice{padding:1.25rem;border:2px dashed var(--st-ink);border-radius:2px;background:var(--st-surface)}
@c .cd-choice b{font:800 1.375rem/1.15 var(--cl-serif);color:var(--st-ink)}
@c .cd-choice span{color:var(--st-muted)}
@c .cd-choice[aria-pressed=true]{background:var(--st-a3);box-shadow:var(--cl-shadow)}
@c .cd-choice[aria-pressed=true] span{color:var(--st-ink)}
@c .fld .lbl{color:var(--st-ink);font:700 .875rem/1.2 var(--cl-mono);letter-spacing:0;text-transform:none}
@c .inp{min-height:3.25rem;border:2px dashed var(--st-ink);border-radius:2px;background:var(--st-surface);color:var(--st-ink);font-weight:600}
@c .acts .btn,@c .btn.lg{width:auto;min-height:3.25rem;padding:0 1.75rem;background:var(--st-action);color:var(--st-on-action);font:700 1.0625rem/1.1 var(--cl-mono)}
@container (max-width:40rem){@st .app.cd[data-look] .cd-ebar{flex-wrap:nowrap}@st .app.cd[data-look] .cd-ebar .btn{white-space:nowrap}@st .app.cd[data-look] .cd-elinks{display:none}@st .app.cd[data-look] .cd-mono span{font-size:1.25rem}@st .app.cd[data-look] .clock{gap:.5rem}@st .app.cd[data-look] .clock>div{min-height:5rem;padding:.5rem .25rem}@st .app.cd[data-look] .clock span{font-size:.6875rem}}
@container (max-width:56rem){@st .app.cd[data-look] .cd-ch{grid-template-columns:minmax(0,1fr);gap:1.5rem;padding-top:3rem}}
@container (max-width:36rem){@st .app.cd[data-look] .sched .row{grid-template-columns:minmax(0,1fr);gap:.5rem}}
`

const clBlogCSS = `
@st .app:has(.bp) .tb{height:auto;padding:1.25rem max(var(--gutter),calc(50% - 34.75rem));gap:.75rem 1rem}
@st .app:has(.bp) .tb .brand span{font:800 1.5rem/1 var(--cl-serif);font-variant:small-caps;letter-spacing:.01em;text-transform:none}
@st .app:has(.bp) .tb nav{margin-inline:0 auto}
@st .app:has(.bp) .tb nav a{height:auto;padding:.375rem .875rem;font-size:.9375rem;font-weight:700}
@st .app:has(.bp) .mn{padding:0 var(--gutter) 0}
@st .app .tbi{margin-left:auto}
@st .app .sq{width:2.5rem;height:2.5rem;border:2px dashed var(--st-ink);border-radius:2px;background:var(--st-surface);color:var(--st-ink)}
@st .app .sq:hover{background:var(--st-a3)}
@b{max-width:69.5rem}
@b>.cl-hero+*{margin-top:2.5rem}
@b .fr{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.6fr);gap:1.75rem;margin-top:2.5rem}
@b .fr .pl,@b .cards .pl,@b .ar>.pl,@b .fig .pl{border:.625rem solid var(--st-surface);border-radius:0;box-shadow:var(--cl-shadow)}
@b .pl g[filter]{filter:none}
@b .pl [fill^="url(#h"]{display:none}
@b .pl [class^="g"]{stroke:none}
@b .pl .g0,@b .pl .g4,@b .pl .g8{fill:var(--st-a1)}
@b .pl .g1,@b .pl .g5{fill:var(--st-a2)}
@b .pl .g2,@b .pl .g6{fill:var(--st-a4)}
@b .pl .g3,@b .pl .g7{fill:var(--st-a3)}
@b .pl [class^="s"]{stroke:none;mix-blend-mode:normal}
@b .pl .s0,@b .pl .s2,@b .pl .s4,@b .pl .s6,@b .pl .s8,@b .pl .s10{fill:var(--st-ink)}
@b .pl .s1,@b .pl .s3,@b .pl .s5,@b .pl .s7,@b .pl .s9{fill:var(--st-surface)}
@b .fr .ft{padding:1.75rem;background:var(--st-surface);box-shadow:var(--cl-shadow);font-family:var(--font)}
@b .fr h2{max-width:none;font:800 clamp(1.75rem,3vw,2.5rem)/1.08 var(--cl-serif)}
@b .fr .deck{max-width:none;margin-top:1rem;color:var(--st-ink);font-size:1.125rem}
@b .fr .btn.chip{margin-top:1.5rem;min-height:2.75rem;background:var(--st-a3);font-size:.9375rem}
@b .mr{display:flex;align-items:center;gap:.75rem;margin-bottom:.75rem;color:var(--st-ink);font:700 .8125rem/1.2 var(--cl-mono)}
@b .mr .more{display:none}
@b .pg{padding-top:1.5rem}
@b .cnt2{color:var(--st-ink);font:700 .875rem var(--cl-mono)}
@b .idx{margin-top:4rem}
@b .stat{padding-bottom:1rem;border-bottom:2px dashed var(--st-ink);color:var(--st-ink);font:700 .9375rem/1.2 var(--cl-mono);letter-spacing:0;text-transform:none}
@b .stat b{font:800 1.5rem/1 var(--cl-serif)}
@b .ctl{min-height:2.5rem;padding:0 1rem;border:2px dashed var(--st-ink);border-radius:2px;background:var(--st-surface);color:var(--st-ink);font:700 .875rem var(--cl-mono)}
@b .ctl.srch{min-width:14rem}
@b .cards{margin-top:2.5rem;gap:1.75rem;align-items:stretch}
@b .story{position:relative;overflow:visible;padding:.75rem;background:var(--st-surface);box-shadow:var(--cl-shadow);cursor:default}
@b .story .pl{order:-1;border:0;border-radius:0;box-shadow:none}
@b .story .mr{order:0;margin:1rem .5rem 0}
@b .story :is(h2,h3){order:1;max-width:none;margin:.5rem .5rem 0;padding-bottom:1rem;font:800 1.5rem/1.1 var(--cl-serif)}
@b .story .deck{order:2;margin:0 .5rem 1rem;color:var(--st-muted)}
@b .bf{margin:5rem calc(50% - 50vw) 0;padding:2rem max(var(--gutter),calc(50vw - 34.75rem)) 1.5rem;border:0;background:var(--st-ink);color:var(--st-surface);font:700 .9375rem/1.2 var(--cl-mono);letter-spacing:0;clip-path:polygon(0 4%,8% 0,17% 3%,27% 0,38% 4%,49% 0,58% 3%,69% 0,80% 4%,90% 0,100% 3%,100% 100%,0 100%)}
@b .bf>span,@b .bf a{color:var(--st-surface);font-weight:700}
@b .toc{position:static;height:auto;margin:1.5rem 0 2.5rem;padding:.75rem 1.25rem;border:2px dashed var(--st-ink);background:var(--st-a3);font:700 .9375rem var(--cl-mono)}
@b .ah{padding-top:1.5rem}
@b .ah h1{font:800 clamp(2.25rem,5.2vw,4rem)/1.04 var(--cl-serif)}
@b .ah .eyb{display:inline-block;padding:.25rem .75rem;border:2px dashed var(--st-ink);background:var(--st-surface);color:var(--st-ink);font:700 .8125rem var(--cl-mono);letter-spacing:0;text-transform:none}
@b .ar{gap:2.5rem}
@b .bdy .copy{padding:2rem;background:var(--st-surface);box-shadow:var(--cl-shadow);font-family:var(--font)}
@b .copy p{font-size:1.125rem;line-height:1.55;color:var(--st-ink)}
@b .copy h2{font:800 clamp(1.75rem,3vw,2.25rem)/1.08 var(--cl-serif)}
@b .side{font-family:var(--font)}
@b .side>div{margin-bottom:1rem;padding:.75rem 1rem;background:var(--st-surface);box-shadow:var(--cl-shadow)}
@b .side dt{font:700 .875rem var(--cl-mono);color:var(--st-ink)}
@b .side dd{color:var(--st-ink)}
@b .thr{max-width:none;margin-top:2rem}
@container (max-width:48rem){@st .app .bp .fr{grid-template-columns:minmax(0,1fr)}@st .app .bp .fr .ft{order:2}}
`

const clPortfolioCSS = `
@p{max-width:69.5rem}
@st .app:has(.pf) .mn{padding:0 var(--gutter)}
@p>.cl-hero+*{margin-top:2.5rem}
@p .work{gap:1.75rem}
@p .tile{position:relative;display:flex;flex-direction:column;overflow:visible;padding:.75rem;background:var(--st-surface);box-shadow:var(--cl-shadow);transition:transform .12s}
@p .tile:hover{transform:translateY(-3px)}
@p .tile .pl,@p .tile>svg{border-radius:0}
@p .tile h2{margin:1rem .5rem 0;font:800 1.5rem/1.1 var(--cl-serif)}
@p .tile p{margin:.25rem .5rem 0;color:var(--st-muted);font-size:1rem}
@p .tile .stamp{align-self:flex-start;margin:.75rem .5rem 1rem;padding:.25rem .625rem;border:2px dashed var(--st-ink);background:var(--st-a3);color:var(--st-ink);font:700 .8125rem var(--cl-mono)}
@p .tile:nth-child(2n) .stamp{background:var(--st-a2)}
@p .wd{position:static;align-self:flex-start;margin:2.5rem 0 0;padding:.5rem 1rem;border:2px dashed var(--st-ink);background:var(--st-surface);color:var(--st-ink);box-shadow:var(--cl-shadow);font:700 .9375rem var(--cl-mono);transform:none}
@p .wd b{font-weight:800}
@p .pff{margin:3rem calc(50% - 50vw) 0;padding:2.5rem max(var(--gutter),calc(50vw - 34.75rem)) 1.5rem;background:var(--st-ink);color:var(--st-surface);clip-path:polygon(0 4%,8% 0,17% 3%,27% 0,38% 4%,49% 0,58% 3%,69% 0,80% 4%,90% 0,100% 3%,100% 100%,0 100%)}
@p .pff .fw text{fill:var(--st-surface);font-family:var(--cl-serif);font-weight:800}
@p .pff .fl,@p .pff .fl span,@p .pff .fl a,@p .pff a{color:var(--st-surface);font:700 .9375rem var(--cl-mono)}
@p .hero-plate,@p .pair>.pl,@p .pair>svg{overflow:hidden;border:.625rem solid var(--st-surface);box-shadow:var(--cl-shadow)}
@p .facts{gap:1.25rem}
@p .facts>div{padding:1rem 1.25rem;background:var(--st-surface);box-shadow:var(--cl-shadow)}
@p .facts dt{color:var(--st-ink);font:700 .8125rem var(--cl-mono)}
@p .facts dd{font:800 1.25rem/1.2 var(--cl-serif);color:var(--st-ink)}
@p .tags li{padding:.25rem .625rem;border:2px dashed var(--st-ink);background:var(--st-a3);color:var(--st-ink);font:700 .8125rem var(--cl-mono)}
@p .pair{gap:1.75rem}
@p .dsc .cnt{color:var(--st-ink)}
`

const clGameCSS = `
@a .page[data-layout^=game] .ph{padding-bottom:1.25rem;border-bottom:2px dashed var(--st-ink)}
@a .page[data-layout^=game] .ph h1{font:800 clamp(2rem,4vw,3rem)/1.05 var(--cl-serif)}
@a .page[data-layout^=game] .ph .eyb{display:inline-block;padding:.25rem .75rem;border:2px dashed var(--st-ink);background:var(--st-surface);color:var(--st-ink);font:700 .8125rem/1.2 var(--cl-mono)}
@a .page[data-layout^=game] .ph .sub{color:var(--st-ink);font-size:1.125rem}
@a .bar{height:1.25rem;border:2px dashed var(--st-ink);border-radius:2px;background:var(--st-surface)}
@a .bar i{border-radius:0;background:var(--st-a2)}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-ink);font:700 .8125rem var(--cl-mono)}
@a .gm .board{gap:.75rem}
@a .cell{border:2px dashed var(--st-ink);border-radius:2px;background:var(--st-surface);box-shadow:var(--cl-shadow);transition:transform .12s}
@a .cell:hover{background:var(--st-a2)}
@a .cell:active{transform:translateY(2px)}
@a .cell.lit{background:var(--st-a3);border-style:solid}
@a .hud .row,@a .ctl .rows .row{padding:.75rem 1rem;border-radius:2px;background:var(--st-surface);box-shadow:var(--cl-shadow)}
@a .ctl .rows{display:flex;flex-direction:column;gap:1rem;border-top:0}
@a .hud .big{font:800 2rem/1 var(--cl-serif);color:var(--st-ink)}
@a .rank{color:var(--st-ink);font-weight:800}
@a .gcab{border:2px dashed var(--st-ink);background:var(--st-surface);box-shadow:var(--cl-shadow)}
@a .gbg,@a .ghud,@a .gstage{border-color:var(--st-ink);background:var(--st-a2)}
@a .gbar{border:2px dashed var(--st-ink);background:var(--st-surface)}
@a .gbar i{background:var(--st-a3)}
@a .gtit h1{font:800 2.5rem/1 var(--cl-serif)}
`
