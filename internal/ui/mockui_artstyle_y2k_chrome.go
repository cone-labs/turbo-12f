package ui

import (
	"fmt"
	"regexp"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Y2K chrome, drawn after design/mock-references/art-styles.md section 4.7 and its proof page y2k.html: a navy dither ground with a blue
// glow, a brushed-aluminium title bar and panels with screws, liquid-chrome display type (a light face with a dark horizon band), aqua and
// orange jelly buttons with a gloss, translucent plastic cards, a lime mono status pill, four-point sparkles and a progress bar in every
// price panel. The chrome, the aluminium and the lime are the style's own hues; the aqua and the orange follow the project when it has them.
func init() {
	registerStyle(artStyle{
		ID:     "y2k-chrome",
		Tokens: y2kTokens,
		CSS:    y2kCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   (*mockCtx).y2LandingHero,
			"shop":      (*mockCtx).y2ShopHero,
			"countdown": (*mockCtx).y2CountdownHero,
			"blog":      (*mockCtx).y2BlogHero,
			"portfolio": (*mockCtx).y2PortfolioHero,
			"game":      (*mockCtx).y2GameHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "not the style's: the shop's calm flavour, the paper blog and the studio portfolio draw their own chevrons, pagers and go-arrows that the house look draws in other flavours; no hero, button or link of this style adds an arrow",
			slopCards:  "y2k is plastic and aluminium: every object a person acts on (point, plan, product, post, tile, row, slot) is a translucent card or a screwed aluminium panel",
			slopTilt:   "not the style's: the shop's product drawings and the blog's plate art carry rotated shapes in the template's own inline SVG; the style rotates nothing",
		},
	})
}

// ---------- tokens ----------

// y2kTokens: the ground is the project's own dark pulled toward navy; the aqua jelly follows the project's primary when it has a saturated
// one (darkened until white reads on its middle stop), the orange follows its warm secondary or accent; the aluminium, the lime and the
// chrome stops are the style's own, each through a guard. Chrome text is display size only: its darkest band holds 3:1 on the ground.
func y2kTokens(th rolecontext.MockTheme) styleTokens {
	bg := mix(th.Background, "#06173a", .8)
	surface := mix(bg, "#0d2a5c", .85)
	ink := holdOn(mix(th.Text, "#eaf4ff", .6), 12, bg, surface)
	muted := holdOn(mix(ink, bg, .25), styleTextRatio, bg, surface)
	aqua := "#0a70d2"
	for _, c := range []string{th.Primary, th.Secondary, th.Accent} {
		if _, s, l := hslOf(c); s >= .4 && l >= .2 && l <= .8 {
			aqua = c
			break
		}
	}
	mid := fillAt(aqua, "#ffffff", 6)
	orange := "#ff8a1f"
	for _, c := range []string{th.Accent, th.Secondary, th.Primary} {
		if h, s, _ := hslOf(c); s >= .5 && riGap(h, riHue(mid)) >= .1 && (h < .14 || h > .94) {
			orange = c
			break
		}
	}
	deep := "#2a1200"
	orange = fill(orange, deep)
	lime := holdOn("#b6ff3b", styleTextRatio, bg, surface)
	al1, al2, al3 := "#f4f7fb", "#c7d1de", "#aab6c6"
	alink := holdOn("#10213f", 7, al1, al2, al3)
	almuted := holdOn(mix(alink, "#ffffff", .3), styleTextRatio, al1, al2, al3)
	t := styleTokens{Bg: bg, Surface: surface, Ink: ink, Muted: muted, Line: mix(bg, ink, .32)}
	t.Action, t.OnAction = mid, labelOn(mid)
	t.A1, t.A2, t.A3 = mid, orange, lime
	t.OnA1, t.OnA2, t.OnA3 = labelOn(mid), deep, "#0a1a05"
	if rolecontext.Contrast(t.OnA2, orange) < styleTextRatio {
		t.OnA2 = labelOn(orange)
	}
	if rolecontext.Contrast(t.OnA3, lime) < styleTextRatio {
		t.OnA3 = labelOn(lime)
	}
	t.Link = holdOn(mix(mid, "#9fd8ff", .65), styleTextRatio, bg, surface)
	t.Extra = map[string]string{
		"top": mix(mid, "#8fd0ff", .55), "bot": mix(mid, "#031030", .45), "otop": mix(orange, "#ffd09a", .5), "obot": mix(orange, "#8a3a00", .35),
		"al1": al1, "al2": al2, "al3": al3, "alink": alink, "almuted": almuted, "lime": lime,
		"ch1": "#ffffff", "ch2": holdOn("#b9d3f2", 3.2, bg), "ch3": holdOn("#5c86bd", 3.2, bg), "ch4": holdOn("#3d6cae", 3.2, bg), "ch5": holdOn("#6fa2dc", 3.2, bg), "ch6": "#e9f4ff", "ch7": holdOn("#9fc3ee", 3.2, bg),
		"deep": mix(bg, "#000000", .5), "d1": mix(bg, "#1b5fcf", .1), "glow": mix(mid, "#4fa8ff", .5), "screen": mix(bg, "#000000", .6),
	}
	return t.finish()
}

// ---------- the chrome headline, sparkles, status ----------

// y2Headline is the page's one h1: its lines stacked, each one chrome, the middle one the darker band of blue. The size follows the
// widest line (--y2-w is its width in em, measured as the riso display is) as the container allows.
func y2Headline(class, text string) string {
	lines := riLines(text)
	if len(lines) == 0 {
		return `<h1 class="` + class + `"></h1>`
	}
	em := 3.0
	for _, l := range lines {
		em = max(em, riEm(l))
	}
	mid := -1
	if len(lines) > 2 || len(lines) == 2 {
		mid = len(lines) / 2
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<h1 class="%s" style="--y2-w:%.2f">`, class, em)
	for i, l := range lines {
		cls := ""
		if i == mid {
			cls = ` class="y2-m"`
		}
		if i > 0 {
			b.WriteString(" ")
		}
		fmt.Fprintf(&b, `<span%s>%s</span>`, cls, esc(l))
	}
	b.WriteString(`</h1>`)
	return b.String()
}

// y2Spark is a four-point star, decoration only.
func y2Spark(class string) string {
	return `<svg class="y2-spark ` + class + `" viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path d="M12 0c1 7 5 11 12 12-7 1-11 5-12 12-1-7-5-11-12-12 7-1 11-5 12-12z" style="fill:var(--st-ch6)"/></svg>`
}

// y2Status is the lime status pill above the headline: the screen's eyebrow in mono, when it has one.
func y2Status(c *mockCtx) string {
	if e := strings.TrimSpace(c.scr.Eyebrow); e != "" {
		return `<p class="y2-ver">` + esc(e) + `</p>`
	}
	return ""
}

// ---------- heroes ----------

func (c *mockCtx) y2LandingHero() string {
	s := c.scr
	second := ""
	if c.hasNext() {
		n := c.spec.Screens[c.idx+1]
		second = c.screenLink("y2-orange", n.ID, esc(n.Name))
	}
	return `<header class="y2-hero" data-k="hero">` + y2Spark("a") + y2Spark("b") + y2Status(c) + y2Headline("y2-h1", s.Headline) + pText(s.Tagline, "lede") +
		`<div class="y2-acts">` + c.ctaButton("lg") + second + `</div></header>`
}

func (c *mockCtx) y2ShopHero() string {
	s := c.scr
	link := ""
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			link = c.screenLink("btn y2-go", cart, esc(s.Cta))
		} else {
			link = `<span class="btn y2-go">` + esc(s.Cta) + `</span>`
		}
	}
	return `<header class="sp y2-hero y2-small" data-k="header">` + y2Spark("a") + y2Spark("b") + y2Status(c) + y2Headline("y2-h1", s.Headline) + pText(s.Tagline, "sub") + `<div class="y2-acts">` + link + `</div></header>`
}

func (c *mockCtx) y2CountdownHero() string {
	s := c.scr
	t := c.countdownTarget()
	h1 := y2Headline("y2-h1", s.Headline)
	if a, b, ok := splitNames(s.Headline); ok {
		h1 = y2Headline("y2-h1", a+" & "+b)
	}
	where := place(s.Tagline)
	var b strings.Builder
	b.WriteString(`<header class="cd-mast y2-hero y2-small" data-k="hero">` + y2Spark("a") + y2Spark("b") + h1)
	b.WriteString(`<p class="cd-date"><span class="y2-date">` + esc(t.Format("2 January 2006")) + `</span>`)
	if where {
		b.WriteString(` <em>` + esc(s.Tagline) + `</em>`)
	}
	b.WriteString(`</p>`)
	if s.Tagline != "" && !where {
		b.WriteString(pText(s.Tagline, "lede"))
	}
	b.WriteString(c.cdClock(c.cdLook(), t) + `</header>`)
	return b.String()
}

func (c *mockCtx) y2BlogHero() string {
	s := c.scr
	cta := ""
	if len(s.Items) < 3 && s.Cta != "" {
		cta = `<div class="acts-row"><button type="button" class="btn ghost chip">` + esc(s.Cta) + `</button></div>`
	}
	return `<header class="bh y2-hero y2-small" data-k="header">` + y2Spark("a") + y2Status(c) + y2Headline("y2-h1", s.Headline) + pText(s.Tagline, "lede") + cta + `</header>`
}

func (c *mockCtx) y2PortfolioHero() string {
	s := c.scr
	return `<header class="pfh y2-hero y2-small" data-k="header">` + y2Spark("a") + y2Status(c) + y2Headline("y2-h1 display", s.Headline) + pText(s.Tagline, "cnt") + ghostIf(s.Cta) + `</header>`
}

func (c *mockCtx) y2GameHero() string {
	s := c.scr
	return `<header class="ph y2-hero y2-small" data-k="header">` + y2Spark("a") + y2Status(c) + y2Headline("y2-h1", s.Headline) + pText(s.Tagline, "sub") + `</header>`
}

// ---------- the stylesheet ----------

var y2Scopes = map[string]string{
	"a": "@st .app",
	"l": "@st .app[data-fl]",
	"s": "@st .app.shop[data-flavour]",
	"c": "@st .app.cd[data-look]",
	"b": "@st .app .bp",
	"p": "@st .app .pf",
}

var y2ScopeRe = regexp.MustCompile(`@([alscbp])([ {,.:\[])`)

func y2kCSS(c *mockCtx) string {
	css := y2BaseCSS + y2LandingCSS + y2ShopCSS + y2CountdownCSS + y2ContentCSS + y2GameCSS
	css = y2ScopeRe.ReplaceAllStringFunc(css, func(m string) string { return y2Scopes[m[1:2]] + m[2:] })
	return strings.NewReplacer("@DISP", fontStacks["display"], "@SANS", fontStacks["sans"], "@MONO", fontStacks["mono"],
		"@DITHER", checker(c.tok.Extra["d1"], c.tok.Bg, 2),
	).Replace(css) + c.y2PlateInks()
}

// y2PlateInks hands the blog and portfolio art the style's glossy grounds (aqua, orange, lime) and its printed shapes in chrome and white.
func (c *mockCtx) y2PlateInks() string {
	var b strings.Builder
	b.WriteString(`@st .blog svg,@st .pf svg{`)
	grounds := []string{"a1", "a2", "a3", "a1", "a2", "a3", "a1", "a2", "a3"}
	for i, g := range grounds {
		fmt.Fprintf(&b, "--gr%d:var(--st-%s);", i, g)
	}
	shapes := []string{"ch1", "ch6", "al1", "ch2", "ch1", "ch6", "al2", "ch2", "ch1", "ch6", "ch7"}
	for i, s := range shapes {
		fmt.Fprintf(&b, "--sh%d:var(--st-%s);", i, s)
	}
	b.WriteString(`}`)
	return b.String()
}

// ---------- css ----------

// y2BaseCSS is the grammar on every template: the dither with its glow, the aluminium bar, the chrome display, the jelly pill, the plastic
// card, the screwed aluminium panel.
const y2BaseCSS = `
@st{--y2-disp:@DISP;--font:@SANS;--y2-mono:@MONO;--ui:var(--font);--r:22px;--r-sm:12px;--gutter:clamp(1rem,4.4vw,6rem);--wide:72rem;--y2-chrome:linear-gradient(180deg,var(--st-ch1) 0%,var(--st-ch2) 40%,var(--st-ch3) 49%,var(--st-ch4) 50%,var(--st-ch5) 53%,var(--st-ch6) 86%,var(--st-ch7) 100%);--y2-alu:linear-gradient(180deg,var(--st-al1),var(--st-al2) 45%,var(--st-al3) 52%,var(--st-al2));--y2-jelly:linear-gradient(180deg,var(--st-top),var(--st-a1) 22%,var(--st-a1) 66%,var(--st-bot));--y2-ojelly:linear-gradient(180deg,var(--st-otop),var(--st-a2) 52%,var(--st-obot));--y2-plastic:linear-gradient(160deg,color-mix(in oklab,var(--st-ch6) 14%,transparent),color-mix(in oklab,var(--st-top) 7%,transparent));background:radial-gradient(60rem 30rem at 50% -10%,color-mix(in oklab,var(--st-glow) 33%,transparent),transparent 70%),@DITHER}
@a,@a[data-fl],@a.shop[data-flavour]{background:transparent;color-scheme:dark}
@st ::selection{background:var(--st-a3);color:var(--st-on-a3)}
@a a:focus-visible,@a button:focus-visible,@a summary:focus-visible,@a input:focus-visible{outline:3px solid var(--st-a3);outline-offset:3px}
@a h1,@a h2,@a h3{font-family:var(--y2-disp);font-weight:900;text-transform:uppercase;letter-spacing:.01em;color:var(--st-ink)}
@a h2,@a h3{text-shadow:0 2px 0 var(--st-deep)}
@a .eyb,@a .lbl,@a .lp-tag{display:inline-block;width:fit-content;padding:.15rem .8rem;border:1px solid var(--st-lime);border-radius:999px;background:var(--st-screen);color:var(--st-lime);font:600 .8125rem/1.4 var(--y2-mono);letter-spacing:0;text-transform:none}
@a .btn,@a .lpb{position:relative;display:inline-flex;align-items:center;justify-content:center;gap:.5rem;height:auto;min-height:3.25rem;padding:.75rem 1.75rem;border:1px solid color-mix(in oklab,var(--st-bot) 70%,var(--st-deep));border-radius:999px;background:var(--y2-jelly);color:var(--st-on-action);box-shadow:inset 0 2px 3px color-mix(in oklab,var(--st-ch1) 90%,transparent),inset 0 -6px 10px color-mix(in oklab,var(--st-bot) 55%,transparent),0 6px 16px color-mix(in oklab,var(--st-a1) 55%,transparent);font:700 1.1875rem/1.1 var(--font);letter-spacing:.01em;text-shadow:0 1px 1px color-mix(in oklab,var(--st-bot) 80%,#000);text-decoration:none;filter:none;transition:transform .12s;overflow:hidden}
@a .btn::before,@a .lpb::before{content:"";position:absolute;left:6%;right:6%;top:3px;height:24%;border-radius:999px;background:linear-gradient(180deg,rgba(255,255,255,.55),rgba(255,255,255,0));pointer-events:none}
@a .btn:hover,@a .lpb:hover{transform:translateY(-2px);filter:brightness(1.08)}
@a .btn:active,@a .lpb:active{transform:translateY(1px)}
@a .btn.ghost,@a .btn.chip{min-height:2.75rem;padding:.5rem 1.25rem;background:var(--y2-alu);color:var(--st-alink);border:1px solid var(--st-ch1);box-shadow:inset 0 1px 0 var(--st-ch1),0 4px 10px color-mix(in oklab,var(--st-deep) 70%,transparent);text-shadow:none;font-size:1rem}
@a .btn.ghost::before,@a .btn.chip::before{display:none}
@a .link{color:var(--st-link);font:700 .9375rem/1.4 var(--font);text-decoration:underline;text-decoration-thickness:2px;text-underline-offset:.25em}
@a .link:hover{color:var(--st-ink)}
@a .tb{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 1.5rem;height:auto;min-height:3.5rem;margin:1rem var(--gutter) 0;padding:.6rem 1.25rem;overflow:visible;mask:none;animation:none;border:2px solid var(--st-ch1);border-radius:16px;background:var(--y2-alu);box-shadow:0 8px 24px color-mix(in oklab,var(--st-deep) 70%,transparent),inset 0 1px 0 var(--st-ch1)}
@a .tb .brand{gap:.65rem;flex-direction:row}
@a .tb .brand i{display:block;flex:none;width:1.75rem;height:1.75rem;margin:0;padding:0;border:1px solid var(--st-bot);border-radius:50%;background:radial-gradient(circle at 32% 28%,var(--st-ch1) 0 12%,var(--st-top) 35%,var(--st-a1) 70%,var(--st-bot));box-shadow:0 2px 4px color-mix(in oklab,var(--st-deep) 60%,transparent);font-size:0;color:transparent}
@a .tb .brand span{white-space:normal;font:900 1.0625rem/1 var(--y2-disp);letter-spacing:.08em;text-transform:uppercase;color:var(--st-alink)}
@a .tb nav{margin:0 0 0 auto;gap:.25rem 1.25rem;flex-wrap:wrap}
@a .tb nav a{height:auto;padding:.3rem .5rem;border:0;border-radius:999px;background:none;font:700 .9375rem/1.4 var(--font);color:var(--st-alink)}
@a .tb nav a:hover{background:color-mix(in oklab,var(--st-ch1) 55%,transparent)}
@a .tb nav a.on{color:var(--st-alink);background:linear-gradient(180deg,var(--st-al3),var(--st-al2));box-shadow:inset 0 1px 3px color-mix(in oklab,var(--st-deep) 45%,transparent)}
@a .tb nav a.on::after,@a .tb nav a.on::before{display:none}
@a .tbr{margin-left:0}
@a .mn{padding:0 var(--gutter) 4rem}
@a .page{max-width:var(--wide)}
@a .y2-hero{position:relative;display:flex;flex-direction:column;align-items:center;gap:1.25rem;padding:clamp(2.5rem,6vw,4.5rem) 0 clamp(2rem,4vw,3rem);text-align:center;container-type:inline-size}
@a .y2-hero>*{max-width:100%}
@a .y2-ver{margin:0;padding:.25rem 1rem;border:1px solid color-mix(in oklab,var(--st-lime) 60%,transparent);border-radius:999px;background:var(--st-screen);color:var(--st-lime);font:600 .8125rem/1.4 var(--y2-mono);letter-spacing:.01em}
@a .y2-h1{--y2-max:8rem;margin:.25rem 0;font:900 clamp(2.25rem,calc(100cqw / var(--y2-w,6) / 1.04),var(--y2-max))/.95 var(--y2-disp);letter-spacing:.005em;text-transform:uppercase;overflow-wrap:anywhere}
@a .y2-h1 span{display:block;background:var(--y2-chrome);-webkit-background-clip:text;background-clip:text;color:transparent;-webkit-text-fill-color:transparent;filter:drop-shadow(0 2px 0 var(--st-deep)) drop-shadow(0 0 14px color-mix(in oklab,var(--st-glow) 40%,transparent))}
@a .y2-h1 .y2-m{background-image:linear-gradient(180deg,var(--st-ch2),var(--st-ch3) 45%,var(--st-ch4) 50%,var(--st-ch5) 56%,var(--st-ch7))}
@a .y2-hero>p.lede,@a .y2-hero>p.sub,@a .y2-hero>p.cnt{max-width:34rem;margin:0;font:400 1.1875rem/1.55 var(--font);color:var(--st-muted)}
@a .y2-acts{display:flex;flex-wrap:wrap;justify-content:center;gap:1rem;margin-top:.5rem}
@a .y2-orange{position:relative;display:inline-flex;align-items:center;justify-content:center;min-height:3.25rem;padding:.75rem 1.75rem;border:1px solid color-mix(in oklab,var(--st-obot) 70%,var(--st-deep));border-radius:999px;background:var(--y2-ojelly);color:var(--st-on-a2);box-shadow:inset 0 2px 3px color-mix(in oklab,var(--st-ch1) 90%,transparent),inset 0 -6px 10px color-mix(in oklab,var(--st-obot) 55%,transparent),0 6px 16px color-mix(in oklab,var(--st-a2) 45%,transparent);font:700 1.1875rem/1.1 var(--font);text-decoration:none;overflow:hidden;transition:transform .12s}
@a .y2-orange::before{content:"";position:absolute;left:6%;right:6%;top:3px;height:24%;border-radius:999px;background:linear-gradient(180deg,rgba(255,255,255,.55),rgba(255,255,255,0));pointer-events:none}
@a .y2-orange:hover{transform:translateY(-2px)}
@a .y2-spark{position:absolute;width:1.75rem;height:1.75rem;filter:drop-shadow(0 0 6px var(--st-top));pointer-events:none}
@a .y2-spark.a{left:12%;top:18%;width:2.25rem;height:2.25rem}
@a .y2-spark.b{right:10%;top:10%}
@a .y2-small{padding-top:clamp(1.5rem,4vw,2.5rem)}
@a .y2-small .y2-h1{--y2-max:5.75rem}
@media(max-width:52rem){@st .app .tb nav{gap:.25rem .5rem}@st .app .y2-spark.a{left:2%}}
`

// y2LandingCSS draws the landing: the first screen (aluminium bar, lime status, chrome headline, aqua and orange pills, sparkles), the points
// as plastic cards with a glossy plate, the plans as screwed aluminium panels with a progress bar, the closing as an aluminium band.
const y2LandingCSS = `
@l .lp-tb .tbr{display:none}
@l .lp-tb nav{margin:0 0 0 auto}
@media(max-width:40rem){@st .app[data-fl] .lp-tb nav{display:none}@st .app[data-fl] .lp-tb .tbr{display:block;margin-left:auto}@st .app[data-fl] .lp-tb .lp-next{display:inline;padding:0;border:0;background:none;box-shadow:none;font:700 .9375rem var(--font);color:var(--st-alink);text-decoration:underline;text-decoration-thickness:2px}}
@l .lp-mn{padding:0 var(--gutter)}
@l .lp{gap:0;max-width:var(--wide)}
@l .lp>*+*{margin-top:0}
@l .lp>.y2-hero+*{margin-top:clamp(1.5rem,4vw,3rem)}
@l .lp-head{display:flex;flex-direction:column;align-items:center;gap:1.25rem;padding:clamp(2rem,5vw,3.5rem) 0 clamp(1rem,3vw,2rem);text-align:center}
@l .lp-head h1{max-width:none;margin:0;font:900 clamp(2.5rem,7vw,5.5rem)/.95 var(--y2-disp);letter-spacing:.005em;text-transform:uppercase;background:var(--y2-chrome);-webkit-background-clip:text;background-clip:text;color:transparent;-webkit-text-fill-color:transparent;filter:drop-shadow(0 2px 0 var(--st-deep));overflow-wrap:anywhere;text-wrap:balance}
@l .lp-head .lede{max-width:34rem;margin:0;font:400 1.1875rem/1.55 var(--font);color:var(--st-muted)}
@l .points{display:grid;gap:1.5rem;margin-top:0}
@l .pt{display:flex;flex-direction:column;gap:.5rem;min-height:0;padding:0 0 1.25rem;overflow:hidden;border:1px solid color-mix(in oklab,var(--st-ch6) 40%,transparent);border-radius:22px;background:var(--y2-plastic);box-shadow:inset 0 1px 0 color-mix(in oklab,var(--st-ch1) 45%,transparent),0 12px 28px color-mix(in oklab,var(--st-deep) 60%,transparent);cursor:default}
@l .pt .idx{order:-1;position:relative;display:block;height:7.5rem;margin:.75rem .75rem .5rem;padding:0;border:1px solid color-mix(in oklab,var(--st-ch6) 55%,transparent);border-radius:14px;font-size:0;color:transparent;background:linear-gradient(180deg,var(--st-top),var(--st-a1) 55%,var(--st-bot));overflow:hidden}
@l .pt:nth-child(3n+2) .idx{background:linear-gradient(180deg,var(--st-otop),var(--st-a2) 55%,var(--st-obot))}
@l .pt:nth-child(3n+3) .idx{background:linear-gradient(180deg,var(--st-lime),var(--st-a3) 55%,var(--st-bot))}
@l .pt .idx::before{content:"";position:absolute;left:0;right:0;top:0;height:42%;background:linear-gradient(180deg,rgba(255,255,255,.5),rgba(255,255,255,.05))}
@l .pt .idx::after{content:"";position:absolute;left:50%;top:50%;width:3rem;height:3rem;translate:-50% -50%;border-radius:50%;background:radial-gradient(circle at 35% 30%,var(--st-ch1),var(--st-ch2) 60%,var(--st-ch3));box-shadow:0 3px 6px color-mix(in oklab,var(--st-deep) 60%,transparent)}
@l .pt h3{margin:0;padding-inline:1.25rem;font:900 1.25rem/1.15 var(--y2-disp);letter-spacing:.02em}
@l .pt p{margin:0;padding:0 1.25rem;color:var(--st-muted);font:400 1rem/1.5 var(--font)}
@l .plans{display:grid;gap:1.5rem;margin-top:0}
@l .plan{position:relative;display:flex;flex-direction:column;align-items:flex-start;gap:.5rem;min-height:0;padding:1.5rem 1.5rem 1.25rem;border:2px solid var(--st-ch1);border-radius:16px;background:radial-gradient(circle at 12px 12px,var(--st-al3) 0 3.5px,transparent 4px),radial-gradient(circle at calc(100% - 12px) 12px,var(--st-al3) 0 3.5px,transparent 4px),var(--y2-alu);color:var(--st-alink);box-shadow:0 12px 28px color-mix(in oklab,var(--st-deep) 60%,transparent);cursor:default;transform:none}
@l .plan:nth-child(2){background:radial-gradient(circle at 12px 12px,var(--st-a2) 0 3.5px,transparent 4px),radial-gradient(circle at calc(100% - 12px) 12px,var(--st-a2) 0 3.5px,transparent 4px),linear-gradient(180deg,var(--st-al1),var(--st-otop) 55%,var(--st-a2))}
@l .plan h3{margin:0;width:100%;font:900 1rem/1.2 var(--y2-disp);letter-spacing:.1em;color:var(--st-alink);text-shadow:none}
@l .plan .price{margin-top:.25rem;font:900 clamp(2.75rem,5vw,3.75rem)/1 var(--y2-disp);letter-spacing:-.01em;font-variant-numeric:tabular-nums;color:var(--st-alink)}
@l .plan .per{display:inline;margin-left:.25rem;font:700 .9375rem/1.2 var(--y2-mono);color:var(--st-almuted)}
@l .plan p{width:100%;margin:.5rem 0 0;padding:.75rem 0 .5rem;border-top:1px solid color-mix(in oklab,var(--st-alink) 25%,transparent);color:var(--st-alink);font:500 1rem/1.5 var(--font)}
@l .plan::after{content:"";order:2;display:block;width:100%;height:.625rem;margin-top:.5rem;border-radius:999px;background:linear-gradient(90deg,var(--st-lime) 0 var(--y2-p,40%),var(--st-al3) var(--y2-p,40%) 100%);box-shadow:inset 0 1px 3px color-mix(in oklab,var(--st-deep) 45%,transparent)}
@l .plan:nth-child(2){--y2-p:70%}
@l .plan:nth-child(3){--y2-p:100%}
@l .plan .btn.ghost{margin-top:.5rem}
@l .lp-fw{padding:0}
@l .lp-foot{max-width:none}
@l .lp-end{display:grid;grid-template-columns:minmax(0,1.4fr) minmax(0,1fr);gap:2rem;align-items:center;width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin:4rem auto 0;padding:2rem;border:2px solid var(--st-ch1);border-radius:16px;background:var(--y2-alu);box-shadow:0 12px 28px color-mix(in oklab,var(--st-deep) 60%,transparent)}
@l .lp-el{display:flex;flex-direction:column;align-items:flex-start;gap:1.5rem}
@l .lp-er{display:flex;flex-direction:column;gap:1rem}
@l .lp-big{padding:0;border:0;background:none}
@l .lp-big h2{max-width:none;margin:0;font:900 clamp(1.75rem,4vw,3rem)/1 var(--y2-disp);letter-spacing:.01em;color:var(--st-alink);text-shadow:none;overflow-wrap:anywhere;text-wrap:balance}
@l .lp-cta{display:block;padding:0;background:none}
@l .lp-cta .ic,@l .lp-cta svg{display:none}
@l .lp-art{display:none}
@l .lp-links{display:flex;flex-direction:column;align-items:flex-start;gap:.75rem;padding:0;background:none;font:400 .9375rem var(--font);color:var(--st-alink)}
@l .lp-links nav{display:flex;flex-wrap:wrap;gap:.25rem 1rem}
@l .lp-links nav a{padding:0;font:700 .9375rem var(--font);color:var(--st-alink)}
@l .lp-links nav a.on{text-decoration:underline;text-decoration-thickness:2px}
@l .lp-links .brand i{display:none}
@l .lp-links .brand span{font:900 1rem/1 var(--y2-disp);text-transform:uppercase;letter-spacing:.08em;color:var(--st-alink)}
@l .lp-foot>.lp-links{display:none}
@l .lp-fine{margin:0;padding:1.5rem var(--gutter) 2.5rem;color:var(--st-muted);font:400 .8125rem var(--y2-mono);text-align:center}
@media(min-width:48rem){@st .app[data-fl] .points{grid-template-columns:repeat(var(--cm,2),minmax(0,1fr))}@st .app[data-fl] .plans{grid-template-columns:repeat(var(--cm,3),minmax(0,1fr))}}
@media(min-width:68rem){@st .app[data-fl] .points{grid-template-columns:repeat(var(--c,3),minmax(0,1fr))}@st .app[data-fl] .plans{grid-template-columns:repeat(var(--c,3),minmax(0,1fr))}}
@container (max-width:56rem){@st .app[data-fl] .lp-end{grid-template-columns:minmax(0,1fr)}}
`

// y2ShopCSS draws the shop: the aluminium bar, the hero as the landing's, plastic product cards with a glossy colour plate and a lime mono
// price, the product page and the cart as plastic and aluminium panels. "@s" is the shop root.
const y2ShopCSS = `
@s .ann{display:block;min-height:0;margin:.75rem var(--gutter) 0;padding:.35rem 1rem;border:1px solid color-mix(in oklab,var(--st-lime) 60%,transparent);border-radius:999px;background:var(--st-screen);color:var(--st-lime);font:600 .8125rem/1.4 var(--y2-mono);text-align:center}
@s .ann p{margin:0}
@s .sh{display:grid;grid-template-columns:auto minmax(0,1fr) auto auto;grid-template-areas:"wm nav srch tools";align-items:center;column-gap:1.25rem;width:calc(100% - 2*var(--gutter));max-width:none;min-height:3.5rem;margin:1rem auto 0;padding:.6rem 1.25rem;border:2px solid var(--st-ch1);border-radius:16px;background:var(--y2-alu);box-shadow:0 8px 24px color-mix(in oklab,var(--st-deep) 70%,transparent),inset 0 1px 0 var(--st-ch1)}
@s .wm{justify-self:start;display:inline-flex;align-items:center;gap:.65rem;padding:0;font:900 1.0625rem/1 var(--y2-disp);letter-spacing:.08em;text-transform:uppercase;text-align:left;color:var(--st-alink)}
@s .wm::before{content:"";width:1.75rem;height:1.75rem;border:1px solid var(--st-bot);border-radius:50%;background:radial-gradient(circle at 32% 28%,var(--st-ch1) 0 12%,var(--st-top) 35%,var(--st-a1) 70%,var(--st-bot))}
@s .sh nav{justify-self:end;max-width:100%;padding:0;gap:.25rem 1rem;mask:none;animation:none;overflow:visible}
@s .sh nav a{padding:.3rem .5rem;border:0;border-radius:999px;background:none;font:700 .9375rem/1.4 var(--font);color:var(--st-alink)}
@s .sh nav a[aria-current]{color:var(--st-alink);background:linear-gradient(180deg,var(--st-al3),var(--st-al2));box-shadow:inset 0 1px 3px color-mix(in oklab,var(--st-deep) 45%,transparent)}
@s .srch{justify-self:end;color:var(--st-alink)}
@s .tools{font:700 .9375rem var(--font);color:var(--st-alink)}
@s .tools a,@s .cartl{color:var(--st-alink)}
@s .bag b{border-radius:50%;background:var(--st-a2);color:var(--st-on-a2);font-family:var(--font)}
@s .mn.pg-shelf,@s .mn.pg-product,@s .mn.pg-cart{padding:0 0 4rem}
@s .sx{width:calc(100% - 2*var(--gutter));max-width:var(--wide)}
@s .sp.y2-hero{padding:clamp(1.5rem,4vw,2.5rem) 0 clamp(1.5rem,3vw,2rem)}
@s .btn.y2-go{text-decoration:none}
@s .tbar{min-height:3rem;margin:1.5rem 0 0;padding:.5rem .75rem;border:1px solid color-mix(in oklab,var(--st-ch6) 40%,transparent);border-radius:14px;background:var(--y2-plastic);font:600 .9375rem var(--font);gap:.75rem 1.25rem}
@s .tbar .tf{padding:.2rem .85rem;border:1px solid var(--st-ch1);border-radius:999px;background:var(--y2-alu);color:var(--st-alink);font-weight:700}
@s .tbar .lb,@s .tbar .cnt{color:var(--st-muted)}
@s .shelf{gap:1.5rem;margin-top:1.5rem}
@s .product{display:flex;flex-direction:column;align-items:stretch;gap:0;grid-row:auto;padding:.75rem .75rem 1.25rem;overflow:visible;border:1px solid color-mix(in oklab,var(--st-ch6) 40%,transparent);border-radius:22px;background:var(--y2-plastic);box-shadow:inset 0 1px 0 color-mix(in oklab,var(--st-ch1) 45%,transparent),0 12px 28px color-mix(in oklab,var(--st-deep) 60%,transparent);cursor:default;text-align:left}
@s .product>*{align-self:stretch;justify-self:stretch;text-align:left}
@s .product>.plate{position:relative;margin:0;aspect-ratio:16/10;border:1px solid color-mix(in oklab,var(--st-ch6) 55%,transparent);border-radius:14px;background:linear-gradient(180deg,var(--st-top),var(--st-a1) 55%,var(--st-bot));overflow:hidden}
@s .product:nth-child(3n+2)>.plate{background:linear-gradient(180deg,var(--st-otop),var(--st-a2) 55%,var(--st-obot))}
@s .product:nth-child(3n+3)>.plate{background:linear-gradient(180deg,var(--st-lime),var(--st-a3) 55%,var(--st-bot))}
@s .product>.plate::after{content:"";position:absolute;left:0;right:0;top:0;height:42%;background:linear-gradient(180deg,rgba(255,255,255,.5),rgba(255,255,255,.04));pointer-events:none}
@s .plate.pa svg{inset:12%;width:76%;height:76%}
@s .product>h3{margin:1rem .5rem 0;font:900 1.125rem/1.15 var(--y2-disp);letter-spacing:.04em}
@s .product>.t{margin:.35rem .5rem 0;color:var(--st-muted);font:400 .9375rem/1.5 var(--font)}
@s .product>.cost{margin:.75rem .5rem 0}
@s .cost .price{color:var(--st-lime);font:700 1.0625rem/1.2 var(--y2-mono)}
@s .cost .per{color:var(--st-muted);font:400 .8125rem var(--y2-mono)}
@s .cost .was{color:var(--st-muted)}
@s .product>footer{margin:.75rem .5rem 0}
@s .product>footer .btn{width:auto;min-height:2.5rem;padding:.4rem 1.1rem;font-size:.9375rem}
@s .badge{top:.5rem;left:.5rem;bottom:auto;padding:.15rem .6rem;border:1px solid color-mix(in oklab,var(--st-lime) 60%,transparent);border-radius:999px;background:var(--st-screen);color:var(--st-lime);font:600 .75rem/1.3 var(--y2-mono)}
@s .price{font-family:var(--y2-mono);font-weight:700;font-variant-numeric:tabular-nums}
@s .pdx{max-width:var(--wide);gap:clamp(2rem,5vw,4rem);padding-top:2rem}
@s .gal .plate,@s .gal .plate.pa{border:1px solid color-mix(in oklab,var(--st-ch6) 55%,transparent);border-radius:18px;background:linear-gradient(180deg,var(--st-top),var(--st-a1) 55%,var(--st-bot));box-shadow:0 12px 28px color-mix(in oklab,var(--st-deep) 60%,transparent)}
@s .gal .plate:not(.main){background:linear-gradient(180deg,var(--st-otop),var(--st-a2) 55%,var(--st-obot))}
@s .info .eyb{font:600 .8125rem var(--y2-mono)}
@s .info h1{font:900 clamp(2.25rem,5vw,3.75rem)/.95 var(--y2-disp);letter-spacing:.01em;background:var(--y2-chrome);-webkit-background-clip:text;background-clip:text;color:transparent;-webkit-text-fill-color:transparent;filter:drop-shadow(0 2px 0 var(--st-deep))}
@s .pdx .cost .price,@s .price.big{color:var(--st-lime);font:700 1.75rem/1.2 var(--y2-mono)}
@s .opt .lbl,@s .ql{font:700 .8125rem var(--y2-mono);color:var(--st-muted)}
@s .pill span{border:1px solid var(--st-ch1);border-radius:999px;background:var(--y2-alu);color:var(--st-alink);font:700 .9375rem var(--font)}
@s .pill:has(input:checked) span{background:var(--y2-jelly);color:var(--st-on-a1);border-color:var(--st-bot)}
@s .qty,@s .lq{border:1px solid var(--st-ch1);border-radius:999px;background:var(--y2-alu);color:var(--st-alink);font-family:var(--font)}
@s .buyrow .btn{border-radius:999px}
@s .pdx .lede{color:var(--st-muted);font-size:1.0625rem}
@s .acc{border:1px solid color-mix(in oklab,var(--st-ch6) 40%,transparent);border-radius:14px;background:var(--y2-plastic)}
@s .acc summary{font:700 1rem var(--font)}
@s .accs{border:0;display:flex;flex-direction:column;gap:.75rem}
@s .rel{max-width:var(--wide);margin-top:4rem}
@s .rel h2{margin-bottom:1.5rem;font:900 clamp(1.5rem,3.4vw,2.25rem)/1 var(--y2-disp)}
@s .rcs{gap:1.25rem}
@s .rc{padding:.6rem .6rem 1rem;border:1px solid color-mix(in oklab,var(--st-ch6) 40%,transparent);border-radius:18px;background:var(--y2-plastic);overflow:hidden}
@s .rc .plate{border:1px solid color-mix(in oklab,var(--st-ch6) 55%,transparent);border-radius:12px;background:linear-gradient(180deg,var(--st-top),var(--st-a1) 55%,var(--st-bot))}
@s .rc h3{margin:.75rem .35rem 0;font:900 1rem/1.15 var(--y2-disp)}
@s .cartpg .sp{padding:1rem 0;display:flex;flex-wrap:wrap;gap:1rem 2rem;align-items:flex-end;justify-content:space-between}
@s .cartpg .sp h1,@s .sp:not(.y2-hero) h1{font:900 clamp(2.25rem,5vw,3.75rem)/.95 var(--y2-disp);letter-spacing:.01em;background:var(--y2-chrome);-webkit-background-clip:text;background-clip:text;color:transparent;-webkit-text-fill-color:transparent;filter:drop-shadow(0 2px 0 var(--st-deep))}
@s .th{border-bottom:2px solid var(--st-line);font:700 .8125rem var(--y2-mono);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@s .lines{display:flex;flex-direction:column;gap:1rem;margin-top:1rem}
@s .line{padding:.75rem;border:1px solid color-mix(in oklab,var(--st-ch6) 40%,transparent);border-radius:18px;background:var(--y2-plastic)}
@s .line .plate{border:1px solid color-mix(in oklab,var(--st-ch6) 55%,transparent);border-radius:12px;background:linear-gradient(180deg,var(--st-top),var(--st-a1) 55%,var(--st-bot))}
@s .line:nth-child(3n+2) .plate{background:linear-gradient(180deg,var(--st-otop),var(--st-a2) 55%,var(--st-obot))}
@s .line .rt b{font:900 1.125rem/1.15 var(--y2-disp);letter-spacing:.03em;text-transform:uppercase}
@s .sumpanel{position:static;padding:1.5rem;border:2px solid var(--st-ch1);border-radius:16px;background:var(--y2-alu);color:var(--st-alink);box-shadow:0 12px 28px color-mix(in oklab,var(--st-deep) 60%,transparent)}
@s .sumtot span,@s .sumtot b{font:900 clamp(1.25rem,2.6vw,1.75rem)/1.1 var(--y2-disp);color:var(--st-alink);text-shadow:none}
@s .sumpanel .note{color:var(--st-almuted)}
@s .sumpanel .price{color:var(--st-alink)}
@s .sf{width:100%;max-width:none;margin:4rem 0 0;padding:0 var(--gutter) 1.5rem;background:none;color:var(--st-muted)}
@s .fg{max-width:var(--wide);margin-inline:auto;padding:1.5rem 0 2rem;border:0}
@s .fh{font:900 1rem/1.2 var(--y2-disp);letter-spacing:.06em;text-transform:uppercase;color:var(--st-ink)}
@s .fc,@s .fs,@s .fsub,@s .sf a,@s .sf p{color:var(--st-muted);font:400 .875rem var(--y2-mono)}
@s .fs{max-width:var(--wide);margin-inline:auto;border-top:1px solid var(--st-line)}
@s .nlf{border:1px solid var(--st-ch1);border-radius:999px;background:var(--y2-alu);color:var(--st-alink)}
@media(min-width:48rem){@st .app.shop[data-flavour] .shelf{grid-template-columns:repeat(var(--cm,2),minmax(0,1fr))}}
@media(min-width:68rem){@st .app.shop[data-flavour] .shelf{grid-template-columns:repeat(var(--c,3),minmax(0,1fr))}}
@media(max-width:40rem){
@st .app.shop[data-flavour] .sh{grid-template-columns:2.5rem minmax(0,1fr) auto;grid-template-areas:"bg wm tools";column-gap:.5rem;padding:.5rem .75rem}
@st .app.shop[data-flavour] .sh .bg{display:block}
@st .app.shop[data-flavour] .sh nav,@st .app.shop[data-flavour] .sh .srch{display:none}
@st .app.shop[data-flavour] .sh:has(.bg[open]) nav{display:flex;flex-direction:column;gap:.5rem;background:var(--y2-alu)}
}
`

// y2CountdownCSS draws the countdown: the bar as the landing's, the clock as four aluminium cells with an LED screen of lime digits, the date
// on a lime pill, the schedule as plastic rows with an aluminium time tag, the foot as a mono line. "@c" is the countdown root.
const y2CountdownCSS = `
@c{--cd-pad:var(--gutter);background:transparent}
@c .cd-ebar{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 1.5rem;min-height:3.5rem;margin:1rem var(--gutter) 0;padding:.6rem 1.25rem;border:2px solid var(--st-ch1);border-radius:16px;background:var(--y2-alu);box-shadow:0 8px 24px color-mix(in oklab,var(--st-deep) 70%,transparent),inset 0 1px 0 var(--st-ch1)}
@c .cd-mono{gap:.65rem}
@c .cd-mono svg{display:none}
@c .cd-mono::before{content:"";flex:none;width:1.75rem;height:1.75rem;border:1px solid var(--st-bot);border-radius:50%;background:radial-gradient(circle at 32% 28%,var(--st-ch1) 0 12%,var(--st-top) 35%,var(--st-a1) 70%,var(--st-bot))}
@c .cd-mono span{font:900 1.0625rem/1 var(--y2-disp);letter-spacing:.08em;text-transform:uppercase;color:var(--st-alink)}
@c .cd-elinks{margin-left:auto;gap:.25rem 1.25rem}
@c .cd-elinks a{padding:.3rem .5rem;border:0;box-shadow:none;border-radius:999px;background:none;font:700 .9375rem/1.4 var(--font);letter-spacing:0;text-transform:none;color:var(--st-alink)}
@c .cd-elinks a[aria-current]{background:linear-gradient(180deg,var(--st-al3),var(--st-al2));box-shadow:inset 0 1px 3px color-mix(in oklab,var(--st-deep) 45%,transparent)}
@c .cd-ebar .btn{min-height:2.5rem;padding:.4rem 1.1rem;font-size:.9375rem}
@c .cd-dots{display:none}
@c .cd-mast.y2-hero{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-inline:auto;padding:clamp(1.5rem,4vw,2.5rem) 0}
@c .cd-date{margin:0;font:600 .9375rem/1.4 var(--y2-mono);color:var(--st-ink)}
@c .y2-date,@c .cd-date em{display:inline-block;padding:.2rem 1rem;border:1px solid color-mix(in oklab,var(--st-lime) 60%,transparent);border-radius:999px;background:var(--st-screen);color:var(--st-lime);font-style:normal}
@c .y2-hero .lede{max-width:34rem;margin:0;font:400 1.1875rem/1.55 var(--font);font-style:normal;color:var(--st-muted)}
@c .clk{width:100%;max-width:none;margin:1rem 0 0}
@c .when{margin:0 0 .75rem;color:var(--st-muted);font:400 .875rem/1.4 var(--y2-mono);font-style:normal;order:-1}
@c .clock{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:1rem;max-width:none;padding:0;border:0;background:none}
@c .clock>div{display:flex;flex-direction:column;align-items:center;padding:.6rem .6rem .75rem;border:2px solid var(--st-ch1);border-radius:16px;background:var(--y2-alu);box-shadow:0 10px 24px color-mix(in oklab,var(--st-deep) 60%,transparent)}
@c .clock>div::before,@c .clock>div::after{display:none}
@c .clock b{display:block;width:100%;padding:.35rem .25rem;border-radius:10px;background:var(--st-screen);box-shadow:inset 0 2px 6px color-mix(in oklab,var(--st-deep) 90%,#000);color:var(--st-lime);font:700 clamp(1.75rem,6.4vw,4.75rem)/1.05 var(--y2-mono);letter-spacing:0;font-variant-numeric:tabular-nums;text-shadow:0 0 .35em color-mix(in oklab,var(--st-lime) 45%,transparent)}
@c .clock span{margin-top:.5rem;color:var(--st-alink);font:700 .8125rem/1.2 var(--y2-disp);letter-spacing:.1em;text-transform:uppercase}
@c .cd-begin{display:none}
@c .cd-ch{display:grid;grid-template-columns:minmax(0,15rem) minmax(0,1fr);gap:1.5rem 3rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-inline:auto;padding:2.5rem 0 0;border:0}
@c .cd-side{gap:.5rem}
@c .cd-side .lbl:first-child{display:none}
@c .cd-side h2,@c h1.cd-t{margin:0;font:900 clamp(1.75rem,3.6vw,2.75rem)/1 var(--y2-disp);letter-spacing:.02em}
@c .cd-side .lede{margin-top:.5rem;font:400 1.0625rem/1.5 var(--font);font-style:normal;color:var(--st-muted)}
@c .rows{border:0}
@c .sched{display:flex;flex-direction:column;gap:1rem}
@c .sched .row{display:grid;grid-template-columns:6.5rem minmax(0,1fr) auto;align-items:center;gap:1rem;padding:.9rem 1.25rem;border:1px solid color-mix(in oklab,var(--st-ch6) 40%,transparent);border-radius:18px;background:var(--y2-plastic);box-shadow:inset 0 1px 0 color-mix(in oklab,var(--st-ch1) 45%,transparent);cursor:default}
@c .sched .row:first-child{padding-top:.9rem}
@c .sched .row:last-child{padding-bottom:.9rem;border-bottom:1px solid color-mix(in oklab,var(--st-ch6) 40%,transparent)}
@c .sched .t{justify-self:start;padding:.2rem .8rem;border:1px solid var(--st-ch1);border-radius:999px;background:var(--y2-alu);color:var(--st-alink);font:700 .9375rem/1.3 var(--y2-mono);letter-spacing:0;text-transform:none}
@c .sched .rt b{font:900 1.125rem/1.15 var(--y2-disp);letter-spacing:.03em;text-transform:uppercase;color:var(--st-ink)}
@c .sched .rt small{margin-top:.25rem;color:var(--st-muted);font:400 .9375rem/1.4 var(--font);font-style:normal}
@c .sched .meta{font:600 .875rem var(--y2-mono);letter-spacing:0;text-transform:none;color:var(--st-lime)}
@c .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
@c .cd-sign{display:flex;flex-direction:column;align-items:center;width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin:3rem auto 0;padding:1.5rem;border:2px solid var(--st-ch1);border-radius:16px;background:var(--y2-alu);text-align:center}
@c .cd-sign svg{display:none}
@c .cd-sign b{display:block;font:900 clamp(1.75rem,4.4vw,3.25rem)/1 var(--y2-disp);font-style:normal;letter-spacing:.02em;text-transform:uppercase;color:var(--st-alink)}
@c .cd-sign span{display:block;margin-top:.5rem;color:var(--st-almuted);font:600 .875rem var(--y2-mono);letter-spacing:0;text-transform:none}
@c .cd-foot{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin:2rem auto 0;padding:1rem 0 2.5rem;border:0;color:var(--st-muted);font:400 .8125rem var(--y2-mono);letter-spacing:0;text-transform:none;text-align:center}
@c .cd-choices{gap:1rem}
@c .cd-choice{padding:1.25rem;border:1px solid color-mix(in oklab,var(--st-ch6) 40%,transparent);border-radius:18px;background:var(--y2-plastic)}
@c .cd-choice b{font:900 1.125rem/1.15 var(--y2-disp);letter-spacing:.03em;text-transform:uppercase;color:var(--st-ink)}
@c .cd-choice[aria-pressed=true]{background:var(--y2-alu);border:2px solid var(--st-ch1)}
@c .cd-choice[aria-pressed=true] b,@c .cd-choice[aria-pressed=true] span{color:var(--st-alink)}
@c .fld .lbl{font:600 .8125rem var(--y2-mono)}
@c .inp{min-height:3.25rem;border:1px solid var(--st-ch1);border-radius:12px;background:var(--st-screen);color:var(--st-ink);box-shadow:inset 0 2px 6px color-mix(in oklab,var(--st-deep) 90%,#000)}
@c .acts .btn,@c .btn.lg{width:auto;min-height:3.25rem;padding:.75rem 1.75rem}
@container (max-width:48rem){
@st .app.cd[data-look] .cd-ch{grid-template-columns:minmax(0,1fr)}
@st .app.cd[data-look] .clock{gap:.5rem}
@st .app.cd[data-look] .clock>div{padding:.4rem .3rem .5rem;border-radius:12px}
@st .app.cd[data-look] .clock span{font-size:.625rem;letter-spacing:.04em}
@st .app.cd[data-look] .sched .row{grid-template-columns:minmax(0,1fr)}
@st .app.cd[data-look] .cd-elinks{display:none}
}
`

// y2ContentCSS draws the blog and the portfolio: posts and tiles as aluminium window frames with a title bar of three dots, the article as
// one plastic panel. "@b" is the blog page, "@p" the portfolio.
const y2ContentCSS = `
@st .pl [fill^="url(#h"]{display:none}
@st .pl .mu{mix-blend-mode:normal}
@st .pl g[filter]{filter:none}
@st .pl .wm{font-family:var(--y2-disp);font-weight:900;letter-spacing:.02em}
@a .tbi{margin-left:0}
@a .sq{width:2.25rem;height:2.25rem;border:1px solid var(--st-ch1);border-radius:50%;background:var(--y2-alu);color:var(--st-alink)}
@a .sq:hover{background:var(--y2-jelly);color:var(--st-on-a1)}
@b{max-width:var(--wide)}
@b .acts-row{margin:0}
@b .fr{display:grid;grid-template-columns:minmax(0,1.3fr) minmax(0,1fr);gap:0;align-items:stretch;margin-top:0;border:2px solid var(--st-ch1);border-radius:16px;background:var(--y2-alu);box-shadow:0 12px 28px color-mix(in oklab,var(--st-deep) 60%,transparent);overflow:hidden}
@b .fr>.pl{width:100%;height:100%;aspect-ratio:auto;border-radius:0}
@b .fr .ft{padding:1.5rem;border:0;color:var(--st-alink);font-family:var(--font)}
@b .fr h2{max-width:none;margin:0;font:900 clamp(1.5rem,3vw,2.25rem)/1.05 var(--y2-disp);letter-spacing:.01em;color:var(--st-alink);text-shadow:none}
@b .fr .deck{max-width:none;margin-top:1rem;color:var(--st-alink);font:400 1.0625rem/1.5 var(--font)}
@b .fr .btn.chip{margin-top:1.25rem}
@b .mr{display:flex;align-items:center;gap:.5rem;margin-bottom:.75rem;color:var(--st-almuted);font:600 .8125rem/1.4 var(--y2-mono);letter-spacing:0;text-transform:none}
@b .mr .more{display:none}
@b .pg{display:flex;align-items:center;gap:.75rem;padding-top:1.25rem}
@b .cnt2{color:var(--st-almuted);font:600 .8125rem var(--y2-mono)}
@b .idx{margin-top:3rem}
@b .stat{padding:0 0 .75rem;border:0;font:600 .9375rem var(--y2-mono);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@b .stat b{color:var(--st-lime)}
@b .tools{margin-top:0;padding:.5rem .75rem;border:1px solid color-mix(in oklab,var(--st-ch6) 40%,transparent);border-radius:14px;background:var(--y2-plastic);justify-content:flex-start;gap:.5rem 1rem}
@b .ctl{height:auto;padding:.25rem .85rem;border:1px solid var(--st-ch1);border-radius:999px;background:var(--y2-alu);color:var(--st-alink);font:700 .875rem var(--font)}
@b .ctl.srch{width:auto;min-width:0;margin-left:auto}
@b .cards{margin-top:1.5rem;gap:1.5rem}
@b .story{display:flex;flex-direction:column;overflow:hidden;border:2px solid var(--st-ch1);border-radius:16px;background:var(--y2-alu);box-shadow:0 12px 28px color-mix(in oklab,var(--st-deep) 60%,transparent);cursor:default}
@b .story::before{content:"";order:-2;display:block;height:1.5rem;border-bottom:1px solid var(--st-al3);background:radial-gradient(circle at 14px 50%,var(--st-a2) 0 4px,transparent 5px),radial-gradient(circle at 30px 50%,var(--st-a3) 0 4px,transparent 5px),radial-gradient(circle at 46px 50%,var(--st-a1) 0 4px,transparent 5px),var(--y2-alu)}
@b .story>.pl{order:-1;width:100%;border:0;border-radius:0}
@b .story .mr{order:0;margin:.9rem 1.1rem 0}
@b .story :is(h2,h3){order:1;max-width:none;margin:.4rem 1.1rem 0;padding-bottom:1.1rem;font:900 1.125rem/1.15 var(--y2-disp);letter-spacing:.02em;color:var(--st-alink);text-shadow:none}
@b .story .deck{order:2;margin:0 1.1rem 1.1rem;color:var(--st-alink)}
@b .bf{display:flex;flex-wrap:wrap;justify-content:space-between;gap:.75rem 2rem;margin:3rem 0 0;padding:1.25rem 0 0;border:0;border-top:1px solid var(--st-line);background:none;color:var(--st-muted);font:400 .875rem var(--y2-mono)}
@b .bf>span{color:var(--st-ink);font:900 .9375rem var(--y2-disp);letter-spacing:.08em;text-transform:uppercase}
@b .bf nav{display:flex;gap:1.25rem}
@b .bf a{color:var(--st-muted)}
@b .bf a:hover{color:var(--st-ink)}
@b .ah{align-items:center;padding:clamp(2rem,5vw,3rem) 0 1.5rem;text-align:center}
@b .ah h1{max-width:none;font:900 clamp(2.25rem,6vw,4.75rem)/.95 var(--y2-disp);letter-spacing:.005em;text-transform:uppercase;background:var(--y2-chrome);-webkit-background-clip:text;background-clip:text;color:transparent;-webkit-text-fill-color:transparent;filter:drop-shadow(0 2px 0 var(--st-deep));overflow-wrap:anywhere}
@b .ah .eyb{font:600 .8125rem var(--y2-mono)}
@b .ar>.pl{max-width:none;aspect-ratio:16/7;border:2px solid var(--st-ch1);border-radius:16px;box-shadow:0 12px 28px color-mix(in oklab,var(--st-deep) 60%,transparent)}
@b .bdy .copy{padding:2rem;border:1px solid color-mix(in oklab,var(--st-ch6) 40%,transparent);border-radius:18px;background:var(--y2-plastic);font-family:var(--font)}
@b .copy p{font-size:1.125rem;line-height:1.55;color:var(--st-ink)}
@b .copy .note{font-style:normal;color:var(--st-muted)}
@b .copy h2{font:900 clamp(1.25rem,2.6vw,1.75rem)/1.1 var(--y2-disp);letter-spacing:.03em}
@b .side{font-family:var(--font)}
@b .side>div{margin-bottom:.75rem;padding:.6rem .9rem;border:2px solid var(--st-ch1);border-radius:12px;background:var(--y2-alu);color:var(--st-alink)}
@b .side dt{font:700 .75rem var(--y2-mono);color:var(--st-almuted)}
@b .side dd{margin:0;color:var(--st-alink);font-weight:600}
@b .toc{height:auto;margin:1.5rem 0;padding:.6rem 1rem;border:1px solid var(--st-ch1);border-radius:12px;background:var(--y2-alu);color:var(--st-alink);font:600 .875rem var(--y2-mono)}
@b .thread h2{font:900 1.25rem var(--y2-disp)}
@p{max-width:var(--wide)}
@p .work{gap:1.5rem;margin-top:.5rem}
@p .tile{display:flex;flex-direction:column;overflow:hidden;border:2px solid var(--st-ch1);border-radius:16px;background:var(--y2-alu);box-shadow:0 12px 28px color-mix(in oklab,var(--st-deep) 60%,transparent)}
@p .tile::before{content:"";order:-2;display:block;height:1.5rem;border-bottom:1px solid var(--st-al3);background:radial-gradient(circle at 14px 50%,var(--st-a2) 0 4px,transparent 5px),radial-gradient(circle at 30px 50%,var(--st-a3) 0 4px,transparent 5px),radial-gradient(circle at 46px 50%,var(--st-a1) 0 4px,transparent 5px),var(--y2-alu)}
@p .tile>.pl,@p .tile>svg{order:-1;width:100%;border:0;border-radius:0}
@p .tile h2{margin:.9rem 1.1rem 0;font:900 1.25rem/1.1 var(--y2-disp);letter-spacing:.02em;color:var(--st-alink);text-shadow:none}
@p .tile p{margin:.25rem 1.1rem 0;color:var(--st-alink);font:400 1rem/1.5 var(--font)}
@p .tile .stamp{align-self:flex-start;margin:.6rem 1.1rem 1.1rem;padding:.15rem .7rem;border:1px solid var(--st-bot);border-radius:999px;background:var(--st-screen);color:var(--st-lime);font:600 .8125rem var(--y2-mono)}
@p .wd{display:none}
@p .pff{margin:3rem 0 0;padding:1.25rem 0 2.5rem;background:none;border-top:1px solid var(--st-line);color:var(--st-muted)}
@p .pff .fw{display:none}
@p .pff .fl{margin-top:0;font:400 .875rem var(--y2-mono);color:var(--st-muted)}
@p .pff a,@p .pff .fl span{color:var(--st-muted)}
@p .hero-plate,@p .pair>.pl,@p .pair>svg{overflow:hidden;border:2px solid var(--st-ch1);border-radius:16px;box-shadow:0 12px 28px color-mix(in oklab,var(--st-deep) 60%,transparent)}
@p .facts{gap:1rem}
@p .facts>div{padding:.9rem 1.1rem;border:2px solid var(--st-ch1);border-radius:14px;background:var(--y2-alu);color:var(--st-alink)}
@p .facts dt{font:700 .75rem var(--y2-mono);color:var(--st-almuted)}
@p .facts dd{margin:.25rem 0 0;font:900 1.125rem/1.2 var(--y2-disp);letter-spacing:.02em;color:var(--st-alink)}
@p .tags li{padding:.15rem .7rem;border:1px solid color-mix(in oklab,var(--st-lime) 60%,transparent);border-radius:999px;background:var(--st-screen);color:var(--st-lime);font:600 .8125rem var(--y2-mono)}
@p .pair{gap:1.5rem}
@p .dsc .cnt,@p .pfd .cnt{color:var(--st-muted)}
@p h1.display:not(.y2-h1){max-width:none;font:900 clamp(2.25rem,6vw,4.75rem)/.95 var(--y2-disp);letter-spacing:.005em;text-transform:uppercase;background:var(--y2-chrome);-webkit-background-clip:text;background-clip:text;color:transparent;-webkit-text-fill-color:transparent;filter:drop-shadow(0 2px 0 var(--st-deep))}
@media(max-width:52rem){@st .app .bp .fr{grid-template-columns:minmax(0,1fr)}@st .app .bp .fr>.pl{height:auto;aspect-ratio:12/7}}
`

// y2GameCSS draws the game: the board as plastic cells with a gloss, the lit cell in lime, the hud as LED screens.
const y2GameCSS = `
@a .page[data-layout^=game] .ph:not(.y2-hero){padding-bottom:1rem;border-bottom:1px solid var(--st-line)}
@a .page[data-layout^=game] .ph:not(.y2-hero) h1{font:900 clamp(1.75rem,4vw,3rem)/1 var(--y2-disp);letter-spacing:.02em}
@a .page[data-layout^=game] .ph .sub{color:var(--st-muted)}
@a .bar{height:.875rem;border:1px solid var(--st-ch1);border-radius:999px;background:var(--st-al3);box-shadow:inset 0 1px 3px color-mix(in oklab,var(--st-deep) 60%,transparent)}
@a .bar i{border-radius:999px;background:linear-gradient(180deg,var(--st-lime),var(--st-a3))}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-muted)}
@a .gm .board{gap:.75rem}
@a .cell{border:1px solid color-mix(in oklab,var(--st-ch6) 45%,transparent);border-radius:16px;background:var(--y2-plastic);box-shadow:inset 0 1px 0 color-mix(in oklab,var(--st-ch1) 45%,transparent);transition:transform .12s}
@a .cell:hover{background:var(--y2-jelly)}
@a .cell:active{transform:translateY(2px)}
@a .cell.lit{background:linear-gradient(180deg,var(--st-lime),var(--st-a3));border-color:var(--st-ch1)}
@a .hud .row,@a .ctl .rows .row{padding:.6rem 1rem;border:1px solid color-mix(in oklab,var(--st-ch6) 40%,transparent);border-radius:14px;background:var(--y2-plastic)}
@a .ctl .rows{display:flex;flex-direction:column;gap:.75rem;border-top:0}
@a .hud .big{font:700 2rem/1.1 var(--y2-mono);color:var(--st-lime);text-shadow:0 0 .35em color-mix(in oklab,var(--st-lime) 45%,transparent)}
@a .rank{color:var(--st-lime);font-weight:700}
@a .row .rt b{font:900 1.125rem/1.15 var(--y2-disp);letter-spacing:.03em;text-transform:uppercase}
@a .gcab{border:2px solid var(--st-ch1);border-radius:16px;background:var(--y2-alu);box-shadow:0 12px 28px color-mix(in oklab,var(--st-deep) 60%,transparent)}
@a .gbg,@a .ghud,@a .gstage{border-color:var(--st-line);background:var(--st-surface)}
@a .gbar{border:1px solid var(--st-ch1);border-radius:999px;background:var(--st-al3)}
@a .gbar i{background:linear-gradient(180deg,var(--st-lime),var(--st-a3))}
@a .gtit h1{font:900 2.25rem/1 var(--y2-disp);letter-spacing:.02em}
`
