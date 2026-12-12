package ui

import (
	"fmt"
	"regexp"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Memphis pop, drawn after design/mock-references/art-styles.md section 4.8 and its proof page memphis.html: a cream page, 3px ink
// outlines on everything, four loud hues (the project's own first, then pink, teal and yellow), uppercase display type with a squiggle
// under its last word, pill buttons and pill navigation, cards with one square corner, a hazard-stripe band, terrazzo strips and a drawing
// made of a half-disc, a ringed circle, a triangle and a wave. All text sits on solid fills; the shapes are decoration.
func init() {
	registerStyle(artStyle{
		ID:     "memphis",
		Tokens: memphisTokens,
		CSS:    memphisCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   (*mockCtx).mmLandingHero,
			"shop":      (*mockCtx).mmShopHero,
			"countdown": (*mockCtx).mmCountdownHero,
			"blog":      (*mockCtx).mmBlogHero,
			"portfolio": (*mockCtx).mmPortfolioHero,
			"game":      (*mockCtx).mmGameHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "not the style's: the shop's calm flavour, the paper blog and the studio portfolio draw their own chevrons, pagers and go-arrows that the house look draws in other flavours; no hero, button or link of this style adds an arrow",
			slopCards:  "memphis outlines every object a person acts on in 3px ink: cards, tiers, tiles, posts, rows and slots all carry the line and one square corner",
			slopTilt:   "tilted stickers are native to memphis: the price disc, the tilted pills of the navigation and a few shapes turn; nothing that holds a paragraph does",
		},
	})
}

// ---------- tokens ----------

// memphisTokens: the page is the project's ground warmed toward cream; the first loud hue is the project's primary (the action, in a
// pill; a colour with no saturation gets the style's blue), pulled until white reads on it; pink, teal and yellow are the style's own,
// each replaced by a hue further from the first when it would sit next to it. Text on a loud fill is ink, white on the first.
func memphisTokens(th rolecontext.MockTheme) styleTokens {
	cream := mix(th.Background, "#fff3d6", .8)
	surface := mix(cream, "#ffffff", .85)
	ink := holdOn(mix(th.Text, "#14121c", .7), 12, cream, surface)
	one := th.Primary
	if _, s, _ := hslOf(one); s < .35 {
		one = "#2c45f2"
	}
	one = holdOn(one, styleTextRatio, cream, surface)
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
	pink := pick([]string{"#ff5fa8", "#ff8a3d", "#b36bff"}, one)
	teal := pick([]string{"#19c6ae", "#7ee05c", "#3fb0ff", "#ffb000"}, one, pink)
	yellow := pick([]string{"#ffd21f", "#ff9f1c", "#9b5cff", "#ff4d4d"}, one, pink, teal)
	label := func(f string) string {
		if rolecontext.Contrast(ink, f) >= styleTextRatio {
			return ink
		}
		return labelOn(f)
	}
	pink, teal, yellow = fillAt(pink, label(pink), 5.3), fillAt(teal, label(teal), 5.3), fillAt(yellow, label(yellow), 5.3)
	t := styleTokens{Bg: cream, Surface: surface, Ink: ink, Line: ink, Link: one}
	t.Muted = holdOn(mix(ink, cream, .18), styleTextRatio, cream, surface)
	t.A1, t.A2, t.A3 = one, pink, yellow
	t.Action = one
	t.OnAction, t.OnA1, t.OnA2, t.OnA3 = labelOn(one), labelOn(one), label(pink), label(yellow)
	t.Extra = map[string]string{"teal": teal, "on-teal": label(teal)}
	return t.finish()
}

// ---------- the headline and the picture ----------

// mmHeadline is the page's one h1: lines stacked and set uppercase by the CSS, the last word underlined by a squiggle. The size follows
// the widest line (--mm-w is its width in em, measured as the riso display is), as the container allows.
func mmHeadline(class, text string) string {
	lines := riLines(text)
	if len(lines) == 0 {
		return `<h1 class="` + class + `"></h1>`
	}
	em := 3.0
	for _, l := range lines {
		em = max(em, riEm(l))
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<h1 class="%s" style="--mm-w:%.2f">`, class, em)
	for i, l := range lines {
		if i > 0 {
			b.WriteString(" ")
		}
		if i == len(lines)-1 {
			f := strings.Fields(l)
			head, last := strings.Join(f[:len(f)-1], " "), f[len(f)-1]
			if head != "" {
				head += " "
			}
			fmt.Fprintf(&b, `<span>%s<span class="mm-ul">%s</span></span>`, esc(head), esc(last))
			continue
		}
		fmt.Fprintf(&b, `<span>%s</span>`, esc(l))
	}
	b.WriteString(`</h1>`)
	return b.String()
}

// mmArt is the first screen's drawing: a half-disc with three cuts, a ringed circle, a triangle, a pink wave, a cream bun with a face,
// three slanted lines and a few dots, all in 4px ink. It holds no text.
func mmArt() string {
	return `<div class="mm-art" aria-hidden="true"><svg viewBox="0 0 400 360" focusable="false"><g style="stroke-linejoin:round;stroke-linecap:round">` +
		`<path d="M24 268c-6-132 62-196 174-196s180 64 178 196z" style="fill:var(--st-a1);stroke:var(--st-line);stroke-width:4"/>` +
		`<path d="M92 36 150 138H34z" style="fill:var(--st-teal);stroke:var(--st-line);stroke-width:4"/>` +
		`<circle cx="298" cy="92" r="54" style="fill:var(--st-a3);stroke:var(--st-line);stroke-width:4"/><circle cx="298" cy="92" r="24" style="fill:var(--st-bg);stroke:var(--st-line);stroke-width:4"/>` +
		`<path d="M8 318q30-52 62 0t62 0" style="fill:none;stroke:var(--st-a2);stroke-width:12"/><path d="M268 318q30-52 62 0t62 0" style="fill:none;stroke:var(--st-a2);stroke-width:12"/>` +
		`<rect x="138" y="268" width="124" height="76" rx="38" style="fill:var(--st-surface);stroke:var(--st-line);stroke-width:4"/>` +
		`<path d="M160 304q10-14 20 0M190 298q10-14 20 0M220 304q10-14 20 0" style="fill:none;stroke:var(--st-line);stroke-width:4"/>` +
		`<path d="M330 214l22 38M352 206l22 38M374 198l18 32" style="fill:none;stroke:var(--st-line);stroke-width:8"/>` +
		`</g><g style="fill:var(--st-line)"><circle cx="196" cy="34" r="6"/><circle cx="228" cy="14" r="5"/><circle cx="30" cy="206" r="7"/><circle cx="352" cy="258" r="6"/></g></svg></div>`
}

// mmZig is the hazard-stripe band under the opening: yellow with ink diagonals between two ink rules, never taller than 3rem.
func mmZig() string { return `<div class="mm-zig" aria-hidden="true"></div>` }

// ---------- heroes ----------

func (c *mockCtx) mmLandingHero() string {
	s := c.scr
	cta := c.ctaButton("lg")
	return `<header class="mm-hero" data-k="hero"><div class="mm-copy">` + mmHeadline("mm-h1", s.Headline) + pText(s.Tagline, "lede") + cta + `</div>` + mmArt() + `</header>` + mmZig()
}

func (c *mockCtx) mmShopHero() string {
	s := c.scr
	link := ""
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			link = c.screenLink("btn mm-go", cart, esc(s.Cta))
		} else {
			link = `<span class="btn mm-go">` + esc(s.Cta) + `</span>`
		}
	}
	return `<header class="sp mm-hero mm-shead" data-k="header"><div class="mm-copy">` + mmHeadline("mm-h1", s.Headline) + pText(s.Tagline, "sub") + link + `</div>` + mmArt() + `</header>` + mmZig()
}

func (c *mockCtx) mmCountdownHero() string {
	s := c.scr
	t := c.countdownTarget()
	h1 := mmHeadline("mm-h1", s.Headline)
	if a, b, ok := splitNames(s.Headline); ok {
		h1 = mmHeadline("mm-h1", a+" & "+b)
	}
	where := place(s.Tagline)
	var b strings.Builder
	b.WriteString(`<header class="cd-mast mm-hero mm-cd" data-k="hero"><div class="mm-copy">` + h1)
	b.WriteString(`<p class="cd-date"><span class="mm-pill">` + esc(t.Format("2 January 2006")) + `</span>`)
	if where {
		b.WriteString(` <em>` + esc(s.Tagline) + `</em>`)
	}
	b.WriteString(`</p>`)
	if s.Tagline != "" && !where {
		b.WriteString(pText(s.Tagline, "lede"))
	}
	b.WriteString(`</div>` + mmArt() + `<div class="mm-clk">` + c.cdClock(c.cdLook(), t) + `</div></header>`)
	return b.String()
}

func (c *mockCtx) mmBlogHero() string {
	s := c.scr
	cta := ""
	if len(s.Items) < 3 && s.Cta != "" {
		cta = `<div class="acts-row"><button type="button" class="btn ghost chip">` + esc(s.Cta) + `</button></div>`
	}
	return `<header class="bh mm-hero mm-small" data-k="header"><div class="mm-copy">` + mmHeadline("mm-h1", s.Headline) + pText(s.Tagline, "lede") + cta + `</div>` + mmArt() + `</header>`
}

func (c *mockCtx) mmPortfolioHero() string {
	s := c.scr
	return `<header class="pfh mm-hero mm-small" data-k="header"><div class="mm-copy">` + mmHeadline("mm-h1 display", s.Headline) + pText(s.Tagline, "cnt") + ghostIf(s.Cta) + `</div>` + mmArt() + `</header>`
}

func (c *mockCtx) mmGameHero() string {
	s := c.scr
	return `<header class="ph mm-hero mm-small" data-k="header"><div class="mm-copy">` + mmHeadline("mm-h1", s.Headline) + pText(s.Tagline, "sub") + `</div>` + mmArt() + `</header>`
}

// ---------- the stylesheet ----------

var mmScopes = map[string]string{
	"a": "@st .app",
	"l": "@st .app[data-fl]",
	"s": "@st .app.shop[data-flavour]",
	"c": "@st .app.cd[data-look]",
	"b": "@st .app .bp",
	"p": "@st .app .pf",
}

var mmScopeRe = regexp.MustCompile(`@([alscbp])([ {,.:\[])`)

func memphisCSS(c *mockCtx) string {
	css := mmBaseCSS + mmLandingCSS + mmShopCSS + mmCountdownCSS + mmContentCSS + mmGameCSS
	css = mmScopeRe.ReplaceAllStringFunc(css, func(m string) string { return mmScopes[m[1:2]] + m[2:] })
	return strings.NewReplacer(
		"@DISP", fontStacks["display"], "@SANS", fontStacks["sans"],
		"@ZIG", hatch("var(--st-line)", 135, 12, 6),
		"@SQ", squiggleURI(c.tok.A2, 4),
		"@SQI", squiggleURI(c.tok.Ink, 3),
		"@TERR", c.mmTerrazzo(),
		"@LOGO", c.mmLogo(),
	).Replace(css) + c.mmPlateInks()
}

// mmTerrazzo is the 120px tile of small circles, bars and triangles in ink, pink, teal and yellow, as a url().
func (c *mockCtx) mmTerrazzo() string {
	t := c.tok
	return dataURI(fmt.Sprintf(`<svg xmlns='http://www.w3.org/2000/svg' width='120' height='40' viewBox='0 0 120 40'><circle cx='10' cy='12' r='3' fill='%[1]s'/><rect x='26' y='24' width='9' height='3' rx='1.5' fill='%[2]s' transform='rotate(-24 30 25)'/><circle cx='48' cy='10' r='2.5' fill='%[3]s'/><path d='M62 28l5-9 5 9z' fill='%[4]s'/><circle cx='84' cy='26' r='3' fill='%[1]s'/><rect x='94' y='8' width='9' height='3' rx='1.5' fill='%[2]s' transform='rotate(30 98 9)'/><circle cx='112' cy='24' r='2.5' fill='%[3]s'/><circle cx='70' cy='7' r='2' fill='%[2]s'/></svg>`, t.Ink, t.A2, t.Extra["teal"], t.A3))
}

// mmLogo is the round mark of the brand: a yellow disc with a pink wave, 3px ink, as a url().
func (c *mockCtx) mmLogo() string {
	t := c.tok
	return dataURI(fmt.Sprintf(`<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 40 40'><circle cx='20' cy='20' r='18' fill='%s' stroke='%s' stroke-width='3'/><path d='M8 22q6-10 12 0t12 0' fill='none' stroke='%s' stroke-width='4' stroke-linecap='round'/></svg>`, t.A3, t.Ink, t.A2))
}

// mmPlateInks hands the blog and portfolio art the style's four flat fills and its printed shapes: ink, cream and the loud hues.
func (c *mockCtx) mmPlateInks() string {
	var b strings.Builder
	b.WriteString(`@st .blog svg,@st .pf svg{`)
	grounds := []string{"a2", "teal", "a3", "a1", "a2", "teal", "a3", "a1", "a2"}
	for i, g := range grounds {
		fmt.Fprintf(&b, "--gr%d:var(--st-%s);", i, g)
	}
	shapes := []string{"ink", "bg", "ink", "a3", "surface", "ink", "a2", "bg", "ink", "teal", "surface"}
	for i, s := range shapes {
		fmt.Fprintf(&b, "--sh%d:var(--st-%s);", i, s)
	}
	b.WriteString(`}`)
	return b.String()
}

// ---------- css ----------

// mmBaseCSS is the grammar on every template: cream, 3px ink, uppercase display, the pill action with a ringed dot, the three-colour
// pill navigation, cards with one square corner.
const mmBaseCSS = `
@st{--mm-disp:@DISP;--font:@SANS;--ui:var(--font);--r:26px;--r-sm:12px;--gutter:clamp(1rem,4.4vw,5.5rem);--wide:74rem;--mm-bd:3px;--mm-card:26px 26px 26px 0;--mm-tier:0 26px 0 26px}
@a,@a[data-fl],@a.shop[data-flavour]{background:transparent}
@st ::selection{background:var(--st-a3);color:var(--st-on-a3)}
@a a:focus-visible,@a button:focus-visible,@a summary:focus-visible,@a input:focus-visible{outline:4px solid var(--st-ink);outline-offset:4px}
@a h1,@a h2,@a h3{font-family:var(--mm-disp);font-weight:900;text-transform:uppercase;letter-spacing:-.03em;color:var(--st-ink)}
@a .eyb,@a .lbl,@a .lp-tag{display:inline-block;width:fit-content;padding:.15rem .7rem;border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-a3);color:var(--st-on-a3);font:800 .8125rem/1.3 var(--mm-disp);letter-spacing:0;text-transform:uppercase}
@a .btn,@a .lpb{display:inline-flex;align-items:center;justify-content:center;gap:.75rem;height:auto;min-height:3.5rem;padding:.75rem 1.75rem;border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-action);color:var(--st-on-action);box-shadow:none;font:900 1.0625rem/1.1 var(--mm-disp);letter-spacing:.03em;text-transform:uppercase;text-decoration:none;filter:none;transition:transform .12s}
@a .btn:not(.ghost):not(.chip)::after,@a .lpb::after{content:"";flex:none;width:1.125rem;height:1.125rem;border:var(--mm-bd) solid var(--st-line);border-radius:50%;background:var(--st-a3)}
@a .btn:hover,@a .lpb:hover{transform:translateY(-3px);filter:none}
@a .btn:active,@a .lpb:active{transform:translateY(1px)}
@a .btn.ghost,@a .btn.chip{min-height:2.75rem;padding:.5rem 1.25rem;background:var(--st-surface);color:var(--st-ink);font-size:.9375rem}
@a .btn.ghost::after,@a .btn.chip::after{display:none}
@a .btn.ghost:hover,@a .btn.chip:hover{background:var(--st-a3)}
@a .link{color:var(--st-link);font:900 .9375rem/1.4 var(--mm-disp);text-transform:uppercase;letter-spacing:.03em;text-decoration:underline;text-decoration-thickness:3px;text-underline-offset:.25em}
@a .link:hover{color:var(--st-ink)}
@a .tb{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:.75rem 1.5rem;height:auto;min-height:4.5rem;margin:0 var(--gutter);padding:1rem 0;overflow:visible;mask:none;animation:none;border:0;background:transparent}
@a .tb .brand{gap:.65rem;flex-direction:row}
@a .tb .brand i{display:block;flex:none;width:2.25rem;height:2.25rem;margin:0;padding:0;border:0;border-radius:0;background:@LOGO center/contain no-repeat;font-size:0;color:transparent}
@a .tb .brand span{white-space:normal;font:900 1.375rem/1 var(--mm-disp);letter-spacing:-.02em;text-transform:uppercase;color:var(--st-ink)}
@a .tb nav{margin:0 0 0 auto;gap:.5rem;flex-wrap:wrap}
@a .tb nav a{height:auto;padding:.45rem 1rem;border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);font:900 .9375rem/1.3 var(--mm-disp);letter-spacing:.01em;color:var(--st-ink);transition:transform .12s}
@a .tb nav a:nth-child(3n+2){background:var(--st-a3);color:var(--st-on-a3)}
@a .tb nav a:nth-child(3n+3){background:var(--st-teal);color:var(--st-on-teal)}
@a .tb nav a:hover{transform:translateY(-2px)}
@a .tb nav a.on{box-shadow:0 4px 0 var(--st-line)}
@a .tb nav a.on::after,@a .tb nav a.on::before{display:none}
@a .tbr{margin-left:0}
@a .mn{padding:0 var(--gutter) 4rem}
@a .page{max-width:var(--wide)}
@a .mm-hero{display:grid;grid-template-columns:minmax(0,1.1fr) minmax(0,1fr);gap:2rem clamp(1.5rem,4vw,4rem);align-items:center;padding:clamp(1.5rem,4vw,3rem) 0 clamp(2.5rem,5vw,4rem)}
@a .mm-copy{display:flex;flex-direction:column;align-items:flex-start;min-width:0;container-type:inline-size}
@a .mm-h1{--mm-max:6.75rem;max-width:100%;margin:0 0 1.5rem;font:900 clamp(2.25rem,calc(100cqw / var(--mm-w,6) / 1.04),var(--mm-max))/.92 var(--mm-disp);letter-spacing:-.03em;text-transform:uppercase;color:var(--st-ink);overflow-wrap:anywhere;text-wrap:initial}
@a .mm-h1>span{display:block}
@a .mm-h1 .mm-ul{display:inline-block;padding-bottom:.12em;background:@SQ left bottom/auto .16em repeat-x}
@a .mm-copy>p{max-width:30rem;margin:0 0 1.75rem;font:500 1.0625rem/1.55 var(--font);color:var(--st-ink)}
@a .mm-art{width:100%;max-width:32rem;margin-inline:auto}
@a .mm-art svg{display:block;width:100%;height:auto;overflow:visible}
@a .mm-zig{height:2.25rem;margin-inline:calc(50% - 50vw);border-block:var(--mm-bd) solid var(--st-line);background:@ZIG,var(--st-a3)}
@a .mm-small{padding-top:clamp(1.5rem,4vw,2.5rem)}
@a .mm-small .mm-h1{--mm-max:5.25rem}
@a .mm-small .mm-art{max-width:20rem}
@media(max-width:52rem){
@st .app .mm-hero{grid-template-columns:minmax(0,1fr)}
@st .app .mm-art{max-width:22rem;margin-inline:0}
@st .app .tb nav{gap:.5rem}
}
`

// mmLandingCSS draws the landing: the first screen (bar of pills, headline with a squiggle, pill action, shape composition, hazard band),
// the points as cards with a coloured plate, the plans as tiers with a terrazzo header (the featured one a full plate of the first hue),
// the closing as headline and pill over an ink band.
const mmLandingCSS = `
@l .lp-tb .tbr{display:none}
@l .lp-tb nav{margin:0 0 0 auto}
@media(max-width:40rem){@st .app[data-fl] .lp-tb nav{display:none}@st .app[data-fl] .lp-tb .tbr{display:block;margin-left:auto}@st .app[data-fl] .lp-tb .lp-next{display:inline-flex;padding:.4rem 1rem;border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-a3);color:var(--st-on-a3);box-shadow:none;font:900 .9375rem var(--mm-disp);text-transform:uppercase;text-decoration:none}}
@l .lp-mn{padding:0 var(--gutter)}
@l .lp{gap:0;max-width:var(--wide)}
@l .lp>*+*{margin-top:0}
@l .lp>.mm-zig+*{margin-top:clamp(2.5rem,6vw,4rem)}
@l .lp-head{display:flex;flex-direction:column;align-items:flex-start;gap:1.25rem;padding:clamp(2rem,5vw,3.5rem) 0 clamp(1.5rem,3vw,2.5rem)}
@l .lp-head h1{max-width:none;margin:0;font:900 clamp(2.75rem,7vw,5.5rem)/.92 var(--mm-disp);letter-spacing:-.03em;text-transform:uppercase;overflow-wrap:anywhere;text-wrap:balance}
@l .lp-head .lede{max-width:32rem;margin:0;font:500 1.1875rem/1.5 var(--font);color:var(--st-ink)}
@l .points{display:grid;gap:2rem;margin-top:0}
@l .pt{display:flex;flex-direction:column;gap:.5rem;min-height:0;padding:0 0 1.25rem;overflow:hidden;border:var(--mm-bd) solid var(--st-line);border-radius:var(--mm-card);background:var(--st-surface);box-shadow:none;cursor:default}
@l .pt .idx{order:-1;display:block;height:8.5rem;margin:0 0 .75rem;padding:0;border:0;border-bottom:var(--mm-bd) solid var(--st-line);border-radius:0;font-size:0;color:transparent;background:var(--st-a2)}
@l .pt:nth-child(4n+2) .idx{background:var(--st-teal)}
@l .pt:nth-child(4n+3) .idx{background:var(--st-a3)}
@l .pt:nth-child(4n+4) .idx{background:var(--st-a1)}
@l .pt .idx::before{content:"";position:absolute}
@l .pt .idx{position:relative;overflow:hidden}
@l .pt .idx::after{content:"";position:absolute;left:50%;top:50%;width:4.5rem;height:4.5rem;translate:-50% -50%;border:var(--mm-bd) solid var(--st-line);border-radius:50%;background:var(--st-surface)}
@l .pt:nth-child(4n+2) .idx::after{width:5rem;height:3rem;border-radius:2.5rem 2.5rem 0 0;translate:-50% -35%}
@l .pt:nth-child(4n+3) .idx::after{width:4.5rem;height:4rem;border-radius:0;background:var(--st-bg);clip-path:polygon(50% 0,100% 100%,0 100%);border:0}
@l .pt:nth-child(4n+4) .idx::after{border-radius:0 1.5rem 0 1.5rem;background:var(--st-a3)}
@l .pt h3{margin:0;padding-inline:1.25rem;font:900 1.375rem/1.05 var(--mm-disp);letter-spacing:-.01em}
@l .pt p{margin:0;padding:0 1.25rem;color:var(--st-ink);font:500 1rem/1.5 var(--font)}
@l .plans{display:grid;gap:2rem;margin-top:0}
@l .plan{display:flex;flex-direction:column;align-items:flex-start;gap:.5rem;min-height:0;padding:3.5rem 1.5rem 1.5rem;border:var(--mm-bd) solid var(--st-line);border-radius:var(--mm-tier);background:var(--st-surface) @TERR 0 0/120px 40px repeat-x no-repeat;background:@TERR 0 0/120px 40px repeat-x,linear-gradient(var(--st-surface),var(--st-surface));box-shadow:none;cursor:default;transform:none;position:relative}
@l .plan::before{content:"";position:absolute;left:0;right:0;top:calc(2.5rem - 3px);height:var(--mm-bd);background:var(--st-line)}
@l .plan:nth-child(2){background:@TERR 0 0/120px 40px repeat-x,linear-gradient(var(--st-a1),var(--st-a1));color:var(--st-on-a1)}
@l .plan h3{margin:0;font:900 1.25rem/1.1 var(--mm-disp)}
@l .plan:nth-child(2) h3,@l .plan:nth-child(2) .price,@l .plan:nth-child(2) .per,@l .plan:nth-child(2) p{color:var(--st-on-a1)}
@l .plan .price{margin-top:.25rem;font:900 clamp(3rem,5.4vw,4.25rem)/.95 var(--mm-disp);letter-spacing:-.04em;font-variant-numeric:tabular-nums}
@l .plan .per{display:inline;margin-left:.25rem;font:800 1rem/1.2 var(--font)}
@l .plan p{width:100%;margin:.75rem 0 0;padding-top:.75rem;color:var(--st-ink);font:500 1rem/1.5 var(--font)}
@l .plan p::before{content:"";display:inline-block;width:0;height:0;margin-right:.5rem;border-left:.4rem solid transparent;border-right:.4rem solid transparent;border-bottom:.7rem solid var(--st-a2)}
@l .plan:nth-child(2) p::before{border-bottom-color:var(--st-a3)}
@l .plan .btn.ghost{margin-top:auto}
@l .lp-fw{padding:0}
@l .lp-foot{max-width:none}
@l .lp-end{display:grid;grid-template-columns:minmax(0,1.4fr) minmax(0,1fr);gap:2rem;align-items:end;width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin:4rem auto 0}
@l .lp-el{display:flex;flex-direction:column;align-items:flex-start;gap:1.75rem}
@l .lp-er{display:flex;flex-direction:column;gap:1.5rem}
@l .lp-big{padding:0;border:0;background:none}
@l .lp-big h2{max-width:none;margin:0;font:900 clamp(2.25rem,5.2vw,4.25rem)/.92 var(--mm-disp);letter-spacing:-.03em;overflow-wrap:anywhere;text-wrap:balance}
@l .lp-cta{display:block;padding:0;background:none;color:var(--st-ink)}
@l .lp-cta .ic,@l .lp-cta svg{display:none}
@l .lp-art{display:none}
@l .lp-links{display:flex;flex-direction:column;align-items:flex-start;gap:1rem;padding:0;background:none;font:500 .9375rem var(--font);color:var(--st-ink)}
@l .lp-links nav{display:flex;flex-wrap:wrap;gap:.5rem}
@l .lp-links nav a{padding:.3rem .9rem;border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);font:900 .875rem var(--mm-disp);text-transform:uppercase;color:var(--st-ink)}
@l .lp-links nav a.on{background:var(--st-a3);color:var(--st-on-a3)}
@l .lp-links .brand i{display:none}
@l .lp-links .brand span{font:900 1.25rem/1 var(--mm-disp);text-transform:uppercase;letter-spacing:-.02em;color:var(--st-ink)}
@l .lp-foot>.lp-links{flex-direction:row;flex-wrap:wrap;justify-content:space-between;align-items:center;margin-top:3rem;padding:1.25rem var(--gutter);background:var(--st-ink);color:var(--st-bg)}
@l .lp-foot>.lp-links .brand span{color:var(--st-bg)}
@l .lp-fine{margin:0;padding:.75rem var(--gutter) 2.5rem;color:var(--st-muted);font:500 .875rem var(--font)}
@media(min-width:48rem){@st .app[data-fl] .points{grid-template-columns:repeat(var(--cm,2),minmax(0,1fr))}@st .app[data-fl] .plans{grid-template-columns:repeat(var(--cm,3),minmax(0,1fr))}}
@media(min-width:68rem){@st .app[data-fl] .points{grid-template-columns:repeat(var(--c,3),minmax(0,1fr))}@st .app[data-fl] .plans{grid-template-columns:repeat(var(--c,3),minmax(0,1fr))}}
@container (max-width:56rem){@st .app[data-fl] .lp-end{grid-template-columns:minmax(0,1fr)}}
`

// mmShopCSS draws the shop: the bar of pills, the hero as the landing's, cards with a coloured plate and a yellow price disc, the product
// page and the cart as outlined sheets. "@s" is the shop root.
const mmShopCSS = `
@s .ann{display:block;min-height:0;padding:.5rem var(--gutter);background:var(--st-a3);color:var(--st-on-a3);border-bottom:var(--mm-bd) solid var(--st-line);font:900 .875rem/1.3 var(--mm-disp);letter-spacing:.03em;text-transform:uppercase;text-align:left}
@s .ann p{margin:0;text-align:left}
@s .sh{display:grid;grid-template-columns:auto minmax(0,1fr) auto auto;grid-template-areas:"wm nav srch tools";align-items:center;column-gap:1.5rem;width:calc(100% - 2*var(--gutter));max-width:none;min-height:4.5rem;margin:0 auto;padding:1rem 0;border:0;background:none}
@s .wm{justify-self:start;display:inline-flex;align-items:center;gap:.65rem;padding:0;font:900 1.375rem/1 var(--mm-disp);letter-spacing:-.02em;text-transform:uppercase;text-align:left;color:var(--st-ink)}
@s .wm::before{content:"";width:2.25rem;height:2.25rem;background:@LOGO center/contain no-repeat}
@s .sh nav{justify-self:end;max-width:100%;padding:0;gap:.5rem;mask:none;animation:none;overflow:visible}
@s .sh nav a{padding:.45rem 1rem;border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);font:900 .9375rem/1.3 var(--mm-disp);color:var(--st-ink)}
@s .sh nav a:nth-child(3n+2){background:var(--st-a3);color:var(--st-on-a3)}
@s .sh nav a:nth-child(3n+3){background:var(--st-teal);color:var(--st-on-teal)}
@s .sh nav a[aria-current]{box-shadow:0 4px 0 var(--st-line)}
@s .srch{justify-self:end;color:var(--st-ink)}
@s .tools{font:900 .9375rem var(--mm-disp)}
@s .bag b{border:var(--mm-bd) solid var(--st-line);border-radius:50%;background:var(--st-a2);color:var(--st-on-a2);font-family:var(--mm-disp)}
@s .mn.pg-shelf,@s .mn.pg-product,@s .mn.pg-cart{padding:0 0 4rem}
@s .sx{width:calc(100% - 2*var(--gutter));max-width:var(--wide)}
@s .sx>.mm-zig{margin-inline:calc(50% - 50vw)}
@s .sp.mm-hero{padding:clamp(1.5rem,4vw,2.5rem) 0 clamp(2rem,4vw,3rem)}
@s .mm-shead .mm-h1{--mm-max:5.75rem}
@s .mm-shead .mm-art{max-width:26rem}
@s .btn.mm-go{align-self:flex-start;text-decoration:none}
@s .tbar{min-height:3rem;margin:2.5rem 0 0;padding:.5rem 0;border:0;border-bottom:var(--mm-bd) solid var(--st-line);font:700 .9375rem var(--font);gap:.75rem 1.25rem}
@s .tbar .tf{padding:.25rem .85rem;border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);color:var(--st-ink);font-weight:800}
@s .tbar .lb,@s .tbar .cnt{color:var(--st-ink)}
@s .shelf{gap:2rem;margin-top:2rem}
@s .product{display:flex;flex-direction:column;align-items:stretch;gap:0;grid-row:auto;padding:0 0 1.25rem;overflow:visible;border:var(--mm-bd) solid var(--st-line);border-radius:var(--mm-card);background:var(--st-surface);box-shadow:none;cursor:default;text-align:left;position:relative}
@s .product>*{align-self:stretch;justify-self:stretch;text-align:left}
@s .product>.plate{position:relative;margin:0;aspect-ratio:4/3;border:0;border-bottom:var(--mm-bd) solid var(--st-line);border-radius:23px 23px 0 0;background:var(--st-a2);overflow:hidden}
@s .product:nth-child(4n+2)>.plate{background:var(--st-teal)}
@s .product:nth-child(4n+3)>.plate{background:var(--st-a3)}
@s .product:nth-child(4n+4)>.plate{background:var(--st-a1)}
@s .plate.pa svg{inset:10%;width:80%;height:80%;--m0:var(--st-surface)!important;--m1:var(--st-surface)!important;--m2:var(--st-surface)!important;--m3:transparent!important;--m4:var(--st-ink)!important;--m5:var(--st-bg)!important;--m6:var(--st-ink)!important;--g0:var(--st-a3)!important;--g1:var(--st-a3)!important;--g2:var(--st-a3)!important;--g3:var(--st-ink)!important}
@s .plate.pa svg [fill^="url("]{stroke:var(--st-line);stroke-width:3px;vector-effect:non-scaling-stroke;stroke-linejoin:round}
@s .plate.pa svg ellipse[cy="89"],@s .plate.pa svg ellipse[style*="fill:var(--m3)"]{display:none}
@s .product>h3{margin:1rem 1.25rem 0;padding-right:4.5rem;font:900 1.375rem/1.05 var(--mm-disp);letter-spacing:-.01em}
@s .product>.t{margin:.5rem 1.25rem 0;color:var(--st-ink);font:500 1rem/1.5 var(--font)}
@s .product>.cost{position:absolute;right:.75rem;top:calc(75% - 2.25rem);margin:0}
@s .cost .price{display:grid;place-items:center;width:4.25rem;height:4.25rem;border:var(--mm-bd) solid var(--st-line);border-radius:50%;background:var(--st-a3);color:var(--st-on-a3);font:900 1rem/1 var(--mm-disp);transform:rotate(-8deg)}
@s .cost .per{display:none}
@s .cost .was{color:var(--st-muted)}
@s .product>footer{margin:auto 1.25rem 0;padding-top:.75rem}
@s .product>footer .btn{width:auto;min-height:2.5rem;padding:.4rem 1.1rem;font-size:.9375rem}
@s .badge{top:.75rem;left:.75rem;bottom:auto;padding:.2rem .7rem;border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-bg);color:var(--st-ink);font:900 .75rem/1.2 var(--mm-disp);text-transform:uppercase}
@s .price{font-family:var(--mm-disp);font-weight:900;font-variant-numeric:tabular-nums}
@s .pdx{max-width:var(--wide);gap:clamp(2rem,5vw,4rem);padding-top:2rem}
@s .gal .plate,@s .gal .plate.pa{border:var(--mm-bd) solid var(--st-line);border-radius:var(--mm-card);background:var(--st-a2);box-shadow:none}
@s .gal .plate:not(.main){background:var(--st-teal)}
@s .gal .plate:nth-child(3){background:var(--st-a3)}
@s .info .eyb{font:900 .8125rem var(--mm-disp)}
@s .info h1{font:900 clamp(2.25rem,5vw,4rem)/.92 var(--mm-disp);letter-spacing:-.03em;text-transform:uppercase}
@s .pdx .cost{position:static}
@s .pdx .cost .price,@s .price.big{display:inline-grid;width:auto;height:auto;min-width:5.5rem;padding:.4rem 1.1rem;border-radius:999px;font:900 1.75rem/1.1 var(--mm-disp);transform:rotate(-3deg)}
@s .opt .lbl,@s .ql{font:900 .875rem var(--mm-disp);color:var(--st-ink)}
@s .pill span{border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);color:var(--st-ink);font:900 .9375rem var(--mm-disp)}
@s .pill:has(input:checked) span{background:var(--st-a1);color:var(--st-on-a1)}
@s .qty,@s .lq{border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);color:var(--st-ink);font-family:var(--mm-disp)}
@s .buyrow .btn{border-radius:999px}
@s .pdx .lede{color:var(--st-ink);font-size:1.0625rem}
@s .acc{border:var(--mm-bd) solid var(--st-line);border-radius:18px;background:var(--st-surface)}
@s .acc summary{font:900 1rem var(--mm-disp);text-transform:uppercase}
@s .accs{border:0;display:flex;flex-direction:column;gap:1rem}
@s .rel{max-width:var(--wide);margin-top:4rem}
@s .rel h2{margin-bottom:1.5rem;font:900 clamp(1.75rem,4vw,3rem)/1 var(--mm-disp)}
@s .rcs{gap:1.5rem}
@s .rc{border:var(--mm-bd) solid var(--st-line);border-radius:var(--mm-card);background:var(--st-surface);padding-bottom:1rem;overflow:hidden}
@s .rc .plate{border:0;border-bottom:var(--mm-bd) solid var(--st-line);border-radius:0;background:var(--st-teal)}
@s .rc h3{margin-inline:1rem;font:900 1.125rem/1.1 var(--mm-disp)}
@s .cartpg .sp{padding:1.5rem 0 1rem;display:flex;flex-wrap:wrap;gap:1rem 2rem;align-items:flex-end;justify-content:space-between}
@s .cartpg .sp h1,@s .sp:not(.mm-hero) h1{font:900 clamp(2.5rem,6vw,4.5rem)/.92 var(--mm-disp);letter-spacing:-.03em;text-transform:uppercase}
@s .th{border-bottom:var(--mm-bd) solid var(--st-line);font:900 .875rem var(--mm-disp);letter-spacing:.03em;text-transform:uppercase;color:var(--st-ink)}
@s .lines{display:flex;flex-direction:column;gap:1.25rem;margin-top:1rem}
@s .line{padding:1rem;border:var(--mm-bd) solid var(--st-line);border-radius:var(--mm-card);background:var(--st-surface)}
@s .line .plate{border:var(--mm-bd) solid var(--st-line);border-radius:14px;background:var(--st-a2)}
@s .line:nth-child(4n+2) .plate{background:var(--st-teal)}
@s .line:nth-child(4n+3) .plate{background:var(--st-a3)}
@s .line .rt b{font:900 1.25rem/1.1 var(--mm-disp);text-transform:uppercase}
@s .sumpanel{position:static;padding:1.5rem;border:var(--mm-bd) solid var(--st-line);border-radius:var(--mm-tier);background:var(--st-a3);color:var(--st-on-a3)}
@s .sumtot span,@s .sumtot b{font:900 clamp(1.5rem,3vw,2.25rem)/1 var(--mm-disp);text-transform:uppercase;color:var(--st-on-a3)}
@s .sumpanel .note{color:var(--st-on-a3)}
@s .sf{width:100%;max-width:none;margin:4rem 0 0;padding:0 var(--gutter) 1.5rem;background:var(--st-ink);color:var(--st-bg)}
@s .fg{max-width:var(--wide);margin-inline:auto;padding:2rem 0;border:0}
@s .fh{font:900 1.25rem/1.1 var(--mm-disp);text-transform:uppercase;color:var(--st-bg)}
@s .fc,@s .fs,@s .fsub,@s .sf a,@s .sf p{color:var(--st-bg);font:500 .9375rem var(--font)}
@s .fs{max-width:var(--wide);margin-inline:auto;border-top:var(--mm-bd) solid var(--st-bg)}
@s .nlf{border:var(--mm-bd) solid var(--st-bg);border-radius:999px;background:var(--st-ink);color:var(--st-bg)}
@media(min-width:48rem){@st .app.shop[data-flavour] .shelf{grid-template-columns:repeat(var(--cm,2),minmax(0,1fr))}}
@media(min-width:68rem){@st .app.shop[data-flavour] .shelf{grid-template-columns:repeat(var(--c,3),minmax(0,1fr))}}
@media(max-width:40rem){
@st .app.shop[data-flavour] .sh{grid-template-columns:2.5rem minmax(0,1fr) auto;grid-template-areas:"bg wm tools";column-gap:.5rem}
@st .app.shop[data-flavour] .sh .bg{display:block}
@st .app.shop[data-flavour] .sh nav,@st .app.shop[data-flavour] .sh .srch{display:none}
@st .app.shop[data-flavour] .sh:has(.bg[open]) nav{display:flex;flex-direction:column;gap:.5rem;background:var(--st-bg)}
}
`

// mmCountdownCSS draws the countdown: the bar of pills, the clock as four colour blocks with a different corner each, the date on a yellow
// pill, the schedule as outlined sheets with a yellow time pill, the signature as a headline with a squiggle, the foot as an ink band.
const mmCountdownCSS = `
@c{--cd-pad:var(--gutter);background:transparent}
@c .cd-ebar{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 1.5rem;min-height:4.5rem;margin:0 var(--gutter);padding:1rem 0;border:0;background:transparent}
@c .cd-mono{gap:.65rem}
@c .cd-mono svg{display:none}
@c .cd-mono::before{content:"";flex:none;width:2.25rem;height:2.25rem;background:@LOGO center/contain no-repeat}
@c .cd-mono span{font:900 1.375rem/1 var(--mm-disp);letter-spacing:-.02em;text-transform:uppercase;color:var(--st-ink)}
@c .cd-elinks{margin-left:auto;gap:.5rem}
@c .cd-elinks a{padding:.4rem .95rem;border:var(--mm-bd) solid var(--st-line);border-radius:999px;box-shadow:none;background:var(--st-surface);font:900 .9375rem/1.3 var(--mm-disp);letter-spacing:0;text-transform:none;color:var(--st-ink)}
@c .cd-elinks a[aria-current]{background:var(--st-a3);color:var(--st-on-a3)}
@c .cd-ebar .btn{min-height:2.5rem;padding:.4rem 1.1rem;font-size:.9375rem}
@c .cd-dots{display:none}
@c .cd-mast.mm-hero{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-inline:auto;padding:clamp(1.5rem,4vw,2.5rem) 0}
@c .mm-cd .mm-h1{--mm-max:5.75rem}
@c .mm-cd .mm-art{max-width:22rem}
@c .cd-date{margin:0 0 1rem;font:900 1.125rem/1.3 var(--mm-disp);text-transform:uppercase;color:var(--st-ink)}
@c .mm-pill,@c .cd-date em{display:inline-block;padding:.2rem .85rem;border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-a3);color:var(--st-on-a3);font-style:normal}
@c .cd-date em{background:var(--st-teal);color:var(--st-on-teal)}
@c .mm-cd .lede{max-width:30rem;margin:0;font:500 1.0625rem/1.55 var(--font);font-style:normal;color:var(--st-ink)}
@c .mm-clk{grid-column:1/-1}
@c .clk{width:100%;max-width:none;margin:0}
@c .when{margin:0 0 .75rem;padding-bottom:.5rem;color:var(--st-ink);font:700 .9375rem/1.4 var(--font);font-style:normal;background:@SQI left bottom/auto 10px repeat-x}
@c .clock{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:1rem;max-width:none;padding:0;border:0;background:none}
@c .clock>div{display:flex;flex-direction:column;padding:.75rem 1rem 1rem;border:var(--mm-bd) solid var(--st-line);background:var(--st-a2);border-radius:26px 26px 26px 0;box-shadow:none;color:var(--st-on-a2)}
@c .clock>div:nth-child(2){background:var(--st-a3);color:var(--st-on-a3);border-radius:0 26px 26px 26px}
@c .clock>div:nth-child(3){background:var(--st-teal);color:var(--st-on-teal);border-radius:26px 0 26px 26px}
@c .clock>div:nth-child(4){background:var(--st-a1);color:var(--st-on-a1);border-radius:26px 26px 0 26px}
@c .clock>div::before,@c .clock>div::after{display:none}
@c .clock b{font:900 clamp(2.25rem,7.4vw,5.75rem)/.95 var(--mm-disp);letter-spacing:-.04em;font-variant-numeric:tabular-nums;color:inherit}
@c .clock span{margin-top:.5rem;color:inherit;font:900 .9375rem/1.2 var(--mm-disp);letter-spacing:.03em;text-transform:uppercase}
@c .cd-begin{display:none}
@c .cd-ch{display:grid;grid-template-columns:minmax(0,15rem) minmax(0,1fr);gap:1.5rem 3rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-inline:auto;padding:3rem 0 0;border:0}
@c .cd-side{gap:.5rem}
@c .cd-side .lbl:first-child{display:none}
@c .cd-side h2,@c h1.cd-t{margin:0;font:900 clamp(1.75rem,3vw,2.5rem)/.95 var(--mm-disp);letter-spacing:-.03em;padding-bottom:.2em;overflow-wrap:anywhere;background:@SQ left bottom/auto .16em repeat-x}
@c .cd-side .lede{margin-top:.5rem;font:500 1.0625rem/1.5 var(--font);font-style:normal;color:var(--st-ink)}
@c .rows{border:0}
@c .sched{display:flex;flex-direction:column;gap:1.25rem}
@c .sched .row{display:grid;grid-template-columns:6.5rem minmax(0,1fr) auto;align-items:center;gap:1rem;padding:1rem 1.25rem;border:var(--mm-bd) solid var(--st-line);border-radius:var(--mm-card);background:var(--st-surface);cursor:default}
@c .sched .row:first-child{padding-top:1rem}
@c .sched .row:last-child{padding-bottom:1rem;border-bottom:var(--mm-bd) solid var(--st-line)}
@c .sched .t{justify-self:start;padding:.25rem .8rem;border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-a3);color:var(--st-on-a3);font:900 1rem/1.2 var(--mm-disp);letter-spacing:0;text-transform:none;font-variant-numeric:tabular-nums}
@c .sched .row:nth-child(3n+2) .t{background:var(--st-teal);color:var(--st-on-teal)}
@c .sched .row:nth-child(3n+3) .t{background:var(--st-a2);color:var(--st-on-a2)}
@c .sched .rt b{font:900 1.375rem/1.05 var(--mm-disp);letter-spacing:-.01em;text-transform:uppercase}
@c .sched .rt small{margin-top:.25rem;color:var(--st-ink);font:500 1rem/1.4 var(--font);font-style:normal}
@c .sched .meta{font:900 .9375rem var(--mm-disp);letter-spacing:0;text-transform:uppercase;color:var(--st-ink)}
@c .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
@c .cd-sign{display:block;width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin:3rem auto 0;padding:0;border:0;text-align:left}
@c .cd-sign svg{display:none}
@c .cd-sign b{display:inline-block;padding-bottom:.15em;font:900 clamp(2.25rem,6vw,5rem)/.92 var(--mm-disp);font-style:normal;letter-spacing:-.03em;text-transform:uppercase;color:var(--st-ink);background:@SQ left bottom/auto .12em repeat-x}
@c .cd-sign span{display:block;margin-top:.75rem;color:var(--st-ink);font:900 1rem var(--mm-disp);letter-spacing:0;text-transform:uppercase}
@c .cd-foot{width:100%;max-width:none;margin:3rem 0 0;padding:1.25rem var(--gutter);background:var(--st-ink);color:var(--st-bg);font:900 .9375rem var(--mm-disp);letter-spacing:.03em;text-transform:uppercase}
@c .cd-choices{gap:1.25rem}
@c .cd-choice{padding:1.25rem;border:var(--mm-bd) solid var(--st-line);border-radius:var(--mm-card);background:var(--st-surface)}
@c .cd-choice b{font:900 1.375rem/1.1 var(--mm-disp);text-transform:uppercase;color:var(--st-ink)}
@c .cd-choice[aria-pressed=true]{background:var(--st-a1);color:var(--st-on-a1);border-radius:var(--mm-tier)}
@c .cd-choice[aria-pressed=true] b,@c .cd-choice[aria-pressed=true] span{color:var(--st-on-a1)}
@c .fld .lbl{font:900 .8125rem var(--mm-disp)}
@c .inp{min-height:3.25rem;border:var(--mm-bd) solid var(--st-line);border-radius:18px;background:var(--st-surface);color:var(--st-ink)}
@c .acts .btn,@c .btn.lg{width:auto;min-height:3.5rem;padding:.75rem 1.75rem}
@container (max-width:48rem){
@st .app.cd[data-look] .cd-ch{grid-template-columns:minmax(0,1fr)}
@st .app.cd[data-look] .clock{gap:.5rem}
@st .app.cd[data-look] .clock>div{padding:.5rem .5rem .75rem}
@st .app.cd[data-look] .clock span{font-size:.6875rem}
@st .app.cd[data-look] .sched .row{grid-template-columns:minmax(0,1fr)}
@st .app.cd[data-look] .cd-elinks{display:none}
}
`

// mmContentCSS draws the blog and the portfolio: the hero as the landing's, posts and tiles as outlined cards with a coloured plate and a
// terrazzo strip, the article as one white panel with a ringed drop initial. "@b" is the blog page, "@p" the portfolio.
const mmContentCSS = `
@st .pl [fill^="url(#h"]{display:none}
@st .pl .mu{mix-blend-mode:normal}
@st .pl g[filter]{filter:none}
@st .pl .wm{font-family:var(--mm-disp);font-weight:900;letter-spacing:-.02em}
@a .tbi{margin-left:0}
@a .sq{width:2.5rem;height:2.5rem;border:var(--mm-bd) solid var(--st-line);border-radius:50%;background:var(--st-a3);color:var(--st-on-a3)}
@a .sq:hover{background:var(--st-teal);color:var(--st-on-teal)}
@b{max-width:var(--wide)}
@b .acts-row{margin:0}
@b .fr{display:grid;grid-template-columns:minmax(0,1.3fr) minmax(0,1fr);gap:0;align-items:stretch;margin-top:0;border:var(--mm-bd) solid var(--st-line);border-radius:var(--mm-card);background:var(--st-surface);overflow:hidden}
@b .fr>.pl{width:100%;height:100%;aspect-ratio:auto;border-radius:0;border-right:var(--mm-bd) solid var(--st-line)}
@b .fr .ft{padding:1.5rem;border:0;font-family:var(--font)}
@b .fr h2{max-width:none;margin:0;font:900 clamp(1.75rem,3.4vw,2.75rem)/.95 var(--mm-disp);letter-spacing:-.03em}
@b .fr .deck{max-width:none;margin-top:1rem;color:var(--st-ink);font:500 1.0625rem/1.5 var(--font)}
@b .fr .btn.chip{margin-top:1.25rem}
@b .mr{display:flex;align-items:center;gap:.5rem;margin-bottom:.75rem;color:var(--st-ink);font:900 .8125rem/1.4 var(--mm-disp);letter-spacing:0;text-transform:uppercase}
@b .mr .more{display:none}
@b .pg{display:flex;align-items:center;gap:.75rem;padding-top:1.25rem}
@b .cnt2{color:var(--st-ink);font:900 .875rem var(--mm-disp)}
@b .idx{margin-top:3.5rem}
@b .stat{padding:0 0 .75rem;border:0;font:900 1rem var(--mm-disp);letter-spacing:0;text-transform:uppercase;color:var(--st-ink)}
@b .stat b{color:var(--st-link)}
@b .tools{margin-top:0;padding:.5rem 0;border:0;border-top:var(--mm-bd) solid var(--st-line);border-bottom:var(--mm-bd) solid var(--st-line);justify-content:flex-start;gap:.5rem 1rem}
@b .ctl{height:auto;padding:.25rem .85rem;border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface);color:var(--st-ink);font:900 .875rem var(--mm-disp)}
@b .ctl.srch{width:auto;min-width:0;margin-left:auto;font-weight:700}
@b .cards{margin-top:2rem;gap:2rem}
@b .story{display:flex;flex-direction:column;overflow:hidden;border:var(--mm-bd) solid var(--st-line);border-radius:var(--mm-card);background:var(--st-surface);cursor:default}
@b .story>.pl{order:-1;width:100%;border:0;border-bottom:var(--mm-bd) solid var(--st-line);border-radius:0}
@b .story::before{content:"";order:-1;display:block;height:2rem;border-bottom:var(--mm-bd) solid var(--st-line);background:@TERR 0 0/120px 40px repeat-x,var(--st-a3)}
@b .story:nth-child(4n+2)::before{background:@TERR 0 0/120px 40px repeat-x,var(--st-teal)}
@b .story:nth-child(4n+3)::before{background:@TERR 0 0/120px 40px repeat-x,var(--st-a2)}
@b .story:nth-child(4n+4)::before{background:@TERR 0 0/120px 40px repeat-x,var(--st-surface)}
@b .story .mr{order:0;margin:1rem 1.25rem 0}
@b .story :is(h2,h3){order:1;max-width:none;margin:.5rem 1.25rem 0;padding-bottom:1.25rem;font:900 1.375rem/1.05 var(--mm-disp);letter-spacing:-.01em}
@b .story .deck{order:2;margin:0 1.25rem 1.25rem;color:var(--st-ink)}
@b .bf{display:flex;flex-wrap:wrap;justify-content:space-between;gap:.75rem 2rem;margin:4rem calc(50% - 50vw) 0;padding:1.25rem max(var(--gutter),calc(50vw - 37rem));background:var(--st-ink);color:var(--st-bg);font:500 .9375rem var(--font)}
@b .bf>span{color:var(--st-bg);font:900 1.25rem var(--mm-disp);text-transform:uppercase;letter-spacing:-.02em}
@b .bf nav{display:flex;gap:1.25rem}
@b .bf a{color:var(--st-bg);font:900 .9375rem var(--mm-disp);text-transform:uppercase}
@b .ah{align-items:flex-start;padding:clamp(2rem,5vw,3.5rem) 0 1.5rem;text-align:left}
@b .ah h1{max-width:none;font:900 clamp(2.5rem,6.4vw,5.25rem)/.92 var(--mm-disp);letter-spacing:-.03em;text-transform:uppercase;overflow-wrap:anywhere}
@b .ah .eyb{font:900 .8125rem var(--mm-disp)}
@b .ar>.pl{max-width:none;aspect-ratio:16/7;border:var(--mm-bd) solid var(--st-line);border-radius:var(--mm-card)}
@b .bdy .copy{padding:2rem;border:var(--mm-bd) solid var(--st-line);border-radius:var(--mm-tier);background:var(--st-surface);font-family:var(--font)}
@b .copy p{font-size:1.125rem;line-height:1.55;color:var(--st-ink)}
@b .copy>p:first-child::first-letter{float:left;margin:.1rem .6rem 0 0;padding:.05rem .35rem;border:var(--mm-bd) solid var(--st-line);border-radius:50%;background:var(--st-a3);color:var(--st-on-a3);font:900 3rem/1.1 var(--mm-disp)}
@b .copy .note{font-style:normal;font-weight:700}
@b .copy h2{font:900 clamp(1.5rem,3vw,2.25rem)/1 var(--mm-disp);letter-spacing:-.03em}
@b .side{font-family:var(--font)}
@b .side>div{margin-bottom:1rem;padding:.75rem 1rem;border:var(--mm-bd) solid var(--st-line);border-radius:18px;background:var(--st-surface)}
@b .side dt{font:900 .8125rem var(--mm-disp);text-transform:uppercase;color:var(--st-ink)}
@b .side dd{margin:0;color:var(--st-ink)}
@b .toc{height:auto;margin:1.5rem 0;padding:.75rem 1rem;border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-a3);color:var(--st-on-a3);font:900 .9375rem var(--mm-disp)}
@b .thread h2{font:900 1.5rem var(--mm-disp)}
@p{max-width:var(--wide)}
@p .work{gap:2rem;margin-top:.5rem}
@p .tile{display:flex;flex-direction:column;overflow:hidden;border:var(--mm-bd) solid var(--st-line);border-radius:var(--mm-card);background:var(--st-surface);transition:transform .12s}
@p .tile:nth-child(even){border-radius:var(--mm-tier)}
@p .tile:hover{transform:translateY(-4px)}
@p .tile>.pl,@p .tile>svg{width:100%;border:0;border-bottom:var(--mm-bd) solid var(--st-line);border-radius:0}
@p .tile h2{margin:1rem 1.25rem 0;font:900 1.5rem/1.05 var(--mm-disp);letter-spacing:-.01em}
@p .tile p{margin:.25rem 1.25rem 0;color:var(--st-ink);font:500 1rem/1.5 var(--font)}
@p .tile .stamp{align-self:flex-start;margin:.75rem 1.25rem 1.25rem;padding:.15rem .7rem;border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-a3);color:var(--st-on-a3);font:900 .875rem var(--mm-disp)}
@p .wd{display:none}
@p .pff{margin:3rem calc(50% - 50vw) 0;padding:1.5rem max(var(--gutter),calc(50vw - 37rem)) 2rem;background:var(--st-ink);color:var(--st-bg)}
@p .pff .fw{display:none}
@p .pff .fl{margin-top:0;font:500 .9375rem var(--font);color:var(--st-bg)}
@p .pff a,@p .pff .fl span{color:var(--st-bg)}
@p .hero-plate,@p .pair>.pl,@p .pair>svg{overflow:hidden;border:var(--mm-bd) solid var(--st-line);border-radius:var(--mm-card)}
@p .facts{gap:1.25rem}
@p .facts>div{padding:1rem 1.25rem;border:var(--mm-bd) solid var(--st-line);border-radius:18px;background:var(--st-surface)}
@p .facts>div:nth-child(4n+1){background:var(--st-a3);color:var(--st-on-a3)}
@p .facts>div:nth-child(4n+2){background:var(--st-teal);color:var(--st-on-teal)}
@p .facts>div:nth-child(4n+3){background:var(--st-a2);color:var(--st-on-a2)}
@p .facts>div:nth-child(4n+4){background:var(--st-a1);color:var(--st-on-a1)}
@p .facts dt{font:900 .8125rem var(--mm-disp);text-transform:uppercase;color:inherit}
@p .facts dd{margin:.25rem 0 0;font:900 1.25rem/1.15 var(--mm-disp);color:inherit}
@p .tags li{padding:.15rem .7rem;border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-a3);color:var(--st-on-a3);font:900 .875rem var(--mm-disp)}
@p .pair{gap:2rem}
@p .dsc .cnt,@p .pfd .cnt{color:var(--st-ink)}
@p h1.display:not(.mm-h1){max-width:none;font:900 clamp(2.5rem,6.4vw,5.25rem)/.92 var(--mm-disp);letter-spacing:-.03em;text-transform:uppercase}
@media(max-width:52rem){@st .app .bp .fr{grid-template-columns:minmax(0,1fr)}@st .app .bp .fr>.pl{height:auto;aspect-ratio:12/7;border-right:0;border-bottom:var(--mm-bd) solid var(--st-line)}}
`

// mmGameCSS draws the game: the board as outlined colour squares with a different corner each, the lit cell in pink, the hud as pills.
const mmGameCSS = `
@a .page[data-layout^=game] .ph:not(.mm-hero){padding-bottom:1rem;border-bottom:var(--mm-bd) solid var(--st-line)}
@a .page[data-layout^=game] .ph:not(.mm-hero) h1{font:900 clamp(2rem,4.4vw,3.5rem)/.95 var(--mm-disp);letter-spacing:-.03em}
@a .page[data-layout^=game] .ph .sub{color:var(--st-ink)}
@a .bar{height:1.125rem;border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface)}
@a .bar i{border-radius:999px;background:var(--st-a2)}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-ink)}
@a .gm .board{gap:.75rem}
@a .cell{border:var(--mm-bd) solid var(--st-line);border-radius:var(--mm-card);background:var(--st-surface);box-shadow:none;transition:transform .12s}
@a .cell:nth-child(4n+2){border-radius:0 26px 26px 26px;background:var(--st-bg)}
@a .cell:nth-child(4n+3){border-radius:26px 0 26px 26px}
@a .cell:nth-child(4n+4){border-radius:26px 26px 0 26px;background:var(--st-bg)}
@a .cell:hover{background:var(--st-teal)}
@a .cell:active{transform:translateY(3px)}
@a .cell.lit{background:var(--st-a2)}
@a .hud .row,@a .ctl .rows .row{padding:.75rem 1.25rem;border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface)}
@a .ctl .rows{display:flex;flex-direction:column;gap:1rem;border-top:0}
@a .hud .big{font:900 2rem/1 var(--mm-disp);letter-spacing:-.04em;color:var(--st-ink)}
@a .rank{color:var(--st-ink);font-weight:900}
@a .row .rt b{font:900 1.25rem/1.1 var(--mm-disp);text-transform:uppercase}
@a .gcab{border:var(--mm-bd) solid var(--st-line);border-radius:var(--mm-card);background:var(--st-surface)}
@a .gbg,@a .ghud,@a .gstage{border-color:var(--st-line);background:var(--st-a3)}
@a .gbar{border:var(--mm-bd) solid var(--st-line);border-radius:999px;background:var(--st-surface)}
@a .gbar i{background:var(--st-a2)}
@a .gtit h1{font:900 2.5rem/.95 var(--mm-disp)}
`
