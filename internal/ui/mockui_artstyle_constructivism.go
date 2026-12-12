package ui

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Constructivism, drawn after design/mock-references/art-styles.md section 5, minick.studio/styles/constructivism and the Soviet
// poster: a cream sheet and black and one red, uppercase condensed type that is set as a block, a red beam cut across the title on a
// diagonal, black bars with the word reversed out of them, a ringed circle, a tilted black-framed plate with diagonal stripes, and a
// black ticker with red slashes. The red is the project's own primary hue (red when it has none). Two things turn: the title (-4deg)
// and the plate; the body text never does.

func init() {
	registerStyle(artStyle{
		ID:     "constructivism",
		Tokens: cvTokens,
		CSS:    cvCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   cvLandingHero,
			"shop":      cvShopHero,
			"countdown": cvCountdownHero,
			"blog":      cvBlogHero,
			"portfolio": cvPortfolioHero,
			"game":      cvGameHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "not the style's: the plain flavour a styled page is forced into draws its own chrome (accordion carets, pager, filter chevrons, nav glyphs) that the lint counts against a house look drawn in another flavour; the style puts no arrow on a button or a link",
			slopTilt:   "the recipe turns the title by -4 degrees and the plate in the first screen; the shop's, blog's and portfolio's drawings carry rotated shapes in the template's own inline SVG; no body text turns",
		},
	})
}

var cvScopes = map[string]string{
	"a": "@st .app",
	"s": "@st .app.shop[data-flavour]",
	"c": "@st .app.cd[data-look]",
	"b": "@st .app .bp",
	"p": "@st .app .pf",
}

var cvScopeRe = regexp.MustCompile(`@([ascbp])([ {,.:\[])`)

func cvCSS(c *mockCtx) string {
	css := cvBaseCSS + cvLandingCSS + cvShopCSS + cvCountdownCSS + cvBlogCSS + cvPortfolioCSS + cvGameCSS
	return cvScopeRe.ReplaceAllStringFunc(css, func(m string) string { return cvScopes[m[1:2]] + m[2:] })
}

// ---------- tokens ----------

// cvTokens is the sheet and the one red. The ground is the project's background pulled toward the poster's paper, ink is near-black from
// its text, and the red takes the hue of the project's primary (the poster's own red when the primary has no hue), at the lightest tone
// that still carries white at 4.6:1; that tone also carries ink as display type (3.2:1). The action is the black itself.
func cvTokens(th rolecontext.MockTheme) styleTokens {
	paper := "#f0ece4"
	bg := mix(th.Background, paper, .6)
	surface := mix(bg, "#ffffff", .55)
	ink := holdOn(mix(th.Text, "#111111", .7), 14, bg, surface)
	muted := holdOn(mix(ink, bg, .3), styleTextRatio, bg, surface)
	// the red takes the project's hue, but a hue within forty degrees of the poster's red is held within ten of it, so a caramel or a
	// coral project is still a red poster and a blue one is a blue poster
	hue := 4.0
	for _, hex := range []string{th.Primary, th.Secondary, th.Accent} {
		if h, s, _ := hslOf(hex); s >= .35 {
			hue = h * 360
			if d := math.Mod(hue-4+540, 360) - 180; math.Abs(d) <= 40 {
				hue = math.Mod(4+max(min(d, 10), -10)+360, 360)
			}
			break
		}
	}
	hsl := func(l float64) string { return hexOfHSL(math.Mod(hue+360, 360)/360, .78, l) }
	red := hsl(.3)
	for l := .62; l > .2; l -= .01 {
		c := hsl(l)
		if rolecontext.Contrast(c, "#ffffff") >= 4.6 && rolecontext.Contrast(c, ink) >= 3.2 {
			red = c
			break
		}
	}
	t := styleTokens{Bg: bg, Surface: surface, Ink: ink, Muted: muted, Line: ink, Action: ink, A1: red, A2: ink, A3: surface}
	t = t.finish()
	t.OnAction, t.OnA1, t.OnA2, t.OnA3 = bg, "#ffffff", bg, ink
	t.Link = holdOn(red, styleTextRatio, bg, surface)
	return t
}

// ---------- the title block ----------

// cvLines breaks a title into at most three lines of near-equal length in letters (the narrowest width that holds it).
func cvLines(headline string) []string {
	w := strings.Fields(headline)
	k := len(w)
	switch {
	case k <= 3:
		return w
	default:
		k = 3
	}
	pack := func(width int) []string {
		var lines []string
		cur := ""
		for _, x := range w {
			if cur != "" && len([]rune(cur))+1+len([]rune(x)) > width {
				lines = append(lines, cur)
				cur = ""
			}
			if cur != "" {
				cur += " "
			}
			cur += x
		}
		return append(lines, cur)
	}
	for width := 1; ; width++ {
		if lines := pack(width); len(lines) <= k {
			return lines
		}
	}
}

// cvTitle is the h1: each line a block of black capitals and one line reversed out of a black bar (the middle one of three, the last of
// two). The longest line's length in letters sizes the type to the page.
func cvTitle(headline string) string {
	lines := cvLines(headline)
	rev := len(lines) / 2
	if len(lines) == 1 {
		rev = -1
	}
	longest := 1
	var b strings.Builder
	for i, l := range lines {
		longest = max(longest, len([]rune(l)))
		cls := "cv-ln"
		if i == rev {
			cls += " cv-rv"
		}
		fmt.Fprintf(&b, `<span class="%s">%s</span>`, cls, esc(l))
	}
	return fmt.Sprintf(`<h1 class="display cv-h1" style="--cv-n:%d">%s</h1>`, longest, b.String())
}

// cvFlag is the white strip with a black line on it that sits across the ring: the eyebrow, else the screen's name.
func cvFlag(c *mockCtx) string {
	t := strings.TrimSpace(c.scr.Eyebrow)
	if t == "" {
		t = strings.TrimSpace(c.scr.Name)
	}
	if t == "" {
		return ""
	}
	return `<p class="cv-flag">` + esc(t) + `</p>`
}

// cvWords is the ticker's words: the screen's item titles, else the brand, in a run long enough to fill a screen.
func cvWords(c *mockCtx) []string {
	var w []string
	for _, it := range c.scr.Items {
		if t := strings.TrimSpace(it.Title); t != "" {
			w = append(w, t)
		}
	}
	if len(w) == 0 {
		w = []string{strings.TrimSpace(c.spec.Brand)}
	}
	w = w[:min(len(w), 8)]
	out := make([]string, 0, 12)
	for len(out) < 8 {
		out = append(out, w...)
	}
	return out
}

// cvTicker is the black band of the screen's words with red slashes between them. The group is written twice so the run can end at -50%.
func cvTicker(c *mockCtx) string {
	group := func() string {
		var b strings.Builder
		for _, w := range cvWords(c) {
			fmt.Fprintf(&b, `<span>%s</span><i></i>`, esc(w))
		}
		return b.String()
	}
	return `<div class="cv-tick" aria-hidden="true"><div class="cv-run"><div>` + group() + `</div><div>` + group() + `</div></div></div>`
}

// cvPlate is the tilted plate: a black frame round a cream field with diagonal stripes, a black disc and a red ring.
const cvPlate = `<div class="cv-plate" aria-hidden="true"><i class="cv-ps"></i><i class="cv-pd"></i><i class="cv-pr"></i></div>`

// cvStage is the head of a first screen: the beam, the ring, the black block, the flag, the title and the plate.
func cvStage(c *mockCtx, headline string) string {
	return `<div class="cv-stage"><i class="cv-beam" aria-hidden="true"></i><i class="cv-ring" aria-hidden="true"></i><i class="cv-blk" aria-hidden="true"></i>` + cvFlag(c) + cvTitle(headline) + cvPlate + `</div>`
}

func cvLandingHero(c *mockCtx) string {
	s := c.scr
	return `<header class="cv-hero" data-k="hero">` + cvStage(c, s.Headline) + `<div class="cv-sub">` + pText(s.Tagline, "lede") + c.ctaButton("lg") + `</div></header><i class="cv-bars" aria-hidden="true"></i>` + cvTicker(c)
}

func cvShopHero(c *mockCtx) string {
	s := c.scr
	link := ""
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			link = c.screenLink("cv-go", cart, esc(s.Cta))
		} else {
			link = `<span class="cv-go">` + esc(s.Cta) + `</span>`
		}
	}
	return `<header class="sp cv-hero" data-k="header">` + cvStage(c, s.Headline) + `<div class="cv-sub">` + pText(s.Tagline, "sub") + link + `</div></header><i class="cv-bars" aria-hidden="true"></i>` + cvTicker(c)
}

// cvCountdownHero is the countdown's opening: the stage, the date, then the clock as black numerals with red slashes between. The clock
// is the template's own (cdClock), so the script that ticks it finds the same data-target and data-u hooks.
func cvCountdownHero(c *mockCtx) string {
	s := c.scr
	t := c.countdownTarget()
	var b strings.Builder
	b.WriteString(`<header class="cd-mast cv-hero cv-cdhero" data-k="hero">` + cvStage(c, s.Headline))
	b.WriteString(`<div class="cv-sub cv-when"><p class="cd-date"><span>` + esc(t.Format("2 January 2006")) + `</span>`)
	where := place(s.Tagline)
	if where {
		b.WriteString(`<em>` + esc(s.Tagline) + `</em>`)
	}
	b.WriteString(`</p>`)
	if s.Tagline != "" && !where {
		b.WriteString(pText(s.Tagline, "lede"))
	}
	b.WriteString(`</div><div class="cv-clock">` + c.cdClock(c.cdLook(), t))
	if len(s.Items) > 0 {
		b.WriteString(`<a class="cd-begin" href="#schedule">Begin</a>`)
	}
	b.WriteString(`</div></header><i class="cv-bars" aria-hidden="true"></i>` + cvTicker(c))
	return b.String()
}

func cvBlogHero(c *mockCtx) string {
	s := c.scr
	cta := ""
	if len(s.Items) < 3 && s.Cta != "" {
		cta = `<div class="acts-row"><button type="button" class="btn ghost chip">` + esc(s.Cta) + `</button></div>`
	}
	return `<header class="bh cv-hero" data-k="header">` + cvStage(c, s.Headline) + `<div class="cv-sub">` + pText(s.Tagline, "lede") + cta + `</div></header><i class="cv-bars" aria-hidden="true"></i>` + cvTicker(c)
}

func cvPortfolioHero(c *mockCtx) string {
	s := c.scr
	return `<header class="pfh cv-hero" data-k="header">` + cvStage(c, s.Headline) + `<div class="cv-sub">` + pText(s.Tagline, "cnt") + ghostIf(s.Cta) + `</div></header><i class="cv-bars" aria-hidden="true"></i>` + cvTicker(c)
}

func cvGameHero(c *mockCtx) string {
	s := c.scr
	return `<header class="ph cv-hero cv-small" data-k="header"><div class="cv-stage"><i class="cv-beam" aria-hidden="true"></i>` + cvFlag(c) + cvTitle(s.Headline) + `</div>` + pText(s.Tagline, "sub") + `</header>`
}

// ---------- the skin ----------

const cvBaseCSS = `
@st{--wide:76rem;--cv-disp:"Bebas Neue","Oswald","Avenir Next Condensed","Arial Narrow","Franklin Gothic Medium",Impact,"Trebuchet MS",system-ui,sans-serif;--cv-rule:8px;--r:0px;--r-sm:0px;--on-p:var(--st-bg);--field:var(--st-surface);--glass:transparent;color-scheme:light;background:var(--st-bg)}
@a{background:transparent}
@a a:focus-visible,@a button:focus-visible,@a summary:focus-visible{outline:4px solid var(--st-a1);outline-offset:3px;border-radius:0}
@a h1,@a h2,@a h3{font-family:var(--cv-disp);font-weight:900;text-transform:uppercase;letter-spacing:.005em;color:var(--st-ink)}
@a .btn{min-height:3.5rem;height:auto;padding:0 2rem;border:0;border-radius:0;background:var(--st-action);color:var(--st-on-action);box-shadow:6px 6px 0 var(--st-a1);font:900 1.125rem/1.1 var(--cv-disp);letter-spacing:.06em;text-transform:uppercase;white-space:normal;text-align:center;transition:transform .12s,box-shadow .12s}
@a .btn:hover{filter:none;transform:translate(3px,3px);box-shadow:3px 3px 0 var(--st-a1)}
@a .btn:active{transform:translate(6px,6px);box-shadow:0 0 0 var(--st-a1)}
@a .btn.ghost{min-height:2.75rem;padding:0 1.25rem;background:transparent;color:var(--st-ink);box-shadow:inset 0 0 0 3px var(--st-ink);font-size:1rem}
@a .btn.ghost:hover{background:var(--st-ink);color:var(--st-bg);transform:none}
@a .link{color:var(--st-link);font-weight:800;text-decoration:underline;text-decoration-thickness:4px;text-underline-offset:4px}
@a .lede,@a .sub{color:var(--st-ink);font-weight:500}
@a .eyb,@a .lbl{color:var(--st-muted);font-weight:800}
@a .price{font-family:var(--cv-disp);font-weight:900;font-variant-numeric:tabular-nums}
@a .tb{position:static;display:flex;flex-wrap:wrap;align-items:center;height:auto;min-height:0;padding:.875rem max(var(--gutter),calc(50% - 38rem));overflow:visible;mask:none;animation:none;background:transparent;border-bottom:var(--cv-rule) solid var(--st-ink);gap:.5rem 2rem}
@a .tb nav{display:flex;flex:0 1 auto;flex-wrap:wrap;gap:.25rem 1.5rem;align-items:center;min-width:0}
@a .tb nav a{display:inline-flex;align-items:center;height:auto;padding:.25rem 0;border-radius:0;background:transparent;color:var(--st-ink);font:900 1rem/1.2 var(--cv-disp);letter-spacing:.08em;text-transform:uppercase;white-space:normal;text-align:center}
@a .tb nav a:hover{box-shadow:0 4px 0 var(--st-a1)}
@a .tb nav a.on{box-shadow:0 var(--cv-rule) 0 var(--st-a1)}
@a .tb nav a.on::after{display:none}
@a .brand{max-width:100%;min-width:0;gap:.625rem;color:var(--st-ink);font:900 1.5rem/1 var(--cv-disp);letter-spacing:.02em;text-transform:uppercase}
@a .brand i{display:grid;place-items:center;width:2rem;height:2rem;border-radius:0;background:var(--st-a1);color:var(--st-on-a1);font:900 1.125rem/1 var(--cv-disp);font-style:normal;transform:skewX(-10deg)}
@a .brand span,@a .tb .brand span{white-space:normal;font:inherit;letter-spacing:inherit;text-transform:uppercase;overflow-wrap:break-word}
@a .tb .tbr .link,@a .tb .lp-next{color:var(--st-bg);background:var(--st-ink);text-decoration:none;padding:.375rem 1rem;font:900 .9375rem/1.2 var(--cv-disp);letter-spacing:.08em;text-transform:uppercase}

/* the stage: the beam under the title, the ring, the black block, the plate */
@a .cv-hero{display:flex;flex-direction:column;align-items:stretch;padding:0}
@a .cv-stage{container-type:inline-size;position:relative;isolation:isolate;display:flex;flex-direction:column;align-items:flex-start;padding:5.5rem 0 4.5rem}
@a .cv-beam{position:absolute;z-index:-1;left:calc(50% - 50vw);width:100vw;top:1.5rem;bottom:0;background:var(--st-a1);clip-path:polygon(0 18%,100% 0,100% 82%,0 100%)}
@a .cv-ring{position:absolute;z-index:-1;left:-1.5rem;top:.5rem;width:9rem;height:9rem;border-radius:50%;box-shadow:inset 0 0 0 1.125rem var(--st-ink)}
@a .cv-blk{position:absolute;z-index:-1;right:0;top:0;width:11rem;height:7rem;background:var(--st-ink);clip-path:polygon(14% 0,100% 0,86% 100%,0 100%)}
@a .cv-flag{position:relative;margin:0 0 1.75rem 1rem;padding:.375rem 1rem;background:var(--st-surface);color:var(--st-ink);font:900 1rem/1.2 var(--cv-disp);letter-spacing:.14em;text-transform:uppercase;transform:rotate(-4deg)}
@a .cv-h1{display:flex;flex-direction:column;align-items:flex-start;width:min(100%,calc(100% - 1.5rem));max-width:none;margin:0;font:900 clamp(2.25rem,calc(64cqi / (var(--cv-n) * .72)),9rem)/.9 var(--cv-disp);letter-spacing:.005em;text-transform:uppercase;overflow-wrap:anywhere;transform:rotate(-4deg);transform-origin:0 0}
@a .cv-ln{display:block;max-width:100%;overflow-wrap:anywhere;color:var(--st-ink)}
@a .cv-rv{padding:.02em .14em .04em;background:var(--st-ink);color:var(--st-bg)}
@a .cv-plate{position:absolute;right:2%;top:50%;width:min(24cqi,17rem);aspect-ratio:3/4;translate:0 -46%;background:var(--st-surface);box-shadow:inset 0 0 0 .875rem var(--st-ink);transform:rotate(6deg)}
@a .cv-plate i{position:absolute;display:block}
@a .cv-ps{inset:.875rem;background:repeating-linear-gradient(-45deg,var(--st-ink) 0 14px,var(--st-a1) 14px 28px)}
@a .cv-pd{left:22%;top:26%;width:56%;aspect-ratio:1;border-radius:50%;background:var(--st-surface)}
@a .cv-pr{left:30%;top:34%;width:40%;aspect-ratio:1;border-radius:50%;box-shadow:inset 0 0 0 .75rem var(--st-ink)}
@a .cv-sub{display:flex;flex-wrap:wrap;align-items:flex-end;justify-content:space-between;gap:1.5rem 2.5rem;margin:2rem 0 2.5rem}
@a .cv-sub .lede,@a .cv-sub .sub,@a .cv-sub .cnt{flex:1 1 20rem;max-width:34rem;margin:0;font-size:1.25rem;line-height:1.45;color:var(--st-ink)}
@a .cv-sub .btn,@a .cv-go{flex:0 1 auto;max-width:100%}
@a .cv-go{display:inline-flex;align-items:center;justify-content:center;min-height:3.5rem;padding:0 2rem;background:var(--st-action);color:var(--st-on-action);box-shadow:6px 6px 0 var(--st-a1);font:900 1.125rem/1.1 var(--cv-disp);letter-spacing:.06em;text-decoration:none;text-transform:uppercase;transition:transform .12s,box-shadow .12s}
@a a.cv-go:hover{transform:translate(3px,3px);box-shadow:3px 3px 0 var(--st-a1)}
@a .cv-bars{display:block;height:1.25rem;margin-inline:calc(50% - 50vw);background:repeating-linear-gradient(-45deg,var(--st-ink) 0 14px,var(--st-a1) 14px 28px)}
@a .cv-tick{margin-inline:calc(50% - 50vw);overflow:hidden;background:var(--st-ink);white-space:nowrap}
@a .cv-run{display:flex;width:max-content}
@a .cv-run>div{display:flex;flex:none;align-items:center}
@a .cv-tick span{padding:.9rem 1.25rem .9rem 0;color:var(--st-bg);font:900 1.5rem/1 var(--cv-disp);font-style:italic;letter-spacing:.06em;text-transform:uppercase}
@a .cv-tick i{flex:none;width:1.5rem;height:1.5rem;margin-right:1.25rem;background:var(--st-a1);clip-path:polygon(60% 0,100% 0,40% 100%,0 100%)}
@media(prefers-reduced-motion:no-preference){@st .cv-run{animation:cv-run 8s linear 1 forwards}@keyframes cv-run{to{transform:translateX(-50%)}}}
@a .cv-small .cv-stage{padding:3.75rem 0 1.5rem}
@a .cv-small .cv-h1{font-size:clamp(2rem,calc(62cqi / (var(--cv-n) * .72)),5.5rem)}
@a .cv-small .cv-beam{top:.5rem}
@media(max-width:52rem){@st .app .cv-stage{padding:4rem 0 3rem}@st .app .cv-h1{font-size:clamp(2rem,calc(86cqi / (var(--cv-n) * .72)),9rem)}@st .app .cv-plate,@st .app .cv-blk{display:none}@st .app .cv-ring{left:auto;right:0;width:6rem;height:6rem;box-shadow:inset 0 0 0 .75rem var(--st-ink)}@st .app .cv-small .cv-h1{font-size:clamp(2rem,calc(86cqi / (var(--cv-n) * .72)),5.5rem)}}
`

const cvLandingCSS = `
@a .lp-tb{justify-content:space-between}
@a .lp-tb nav{margin-inline:auto 0}
@a .lp-tb .tbr{display:block}
@media(max-width:40rem){@st .app .lp-tb nav{display:none}@st .app .lp-tb .tbr{margin-left:auto}@st .app .tb .brand,@st .app .tb .brand span{font-size:1.0625rem}@st .app .tb .brand i{width:1.5rem;height:1.5rem}@st .app .tb .tbr .link,@st .app .tb .lp-next{padding:.25rem .625rem;font-size:.8125rem}}
@a .lp-mn{padding-top:0}
@a .lp>*+*{margin-top:0}
@a .lp>.cv-tick+*{margin-top:3.5rem}
@a .points,@a .plans{gap:2.5rem 1.5rem}
@a .pt:nth-child(n){position:relative;display:flex;flex-direction:column;gap:.75rem;min-height:0;padding:1.25rem 1.25rem 1.5rem;border:0;border-top:var(--cv-rule) solid var(--st-ink);border-radius:0;background:transparent;box-shadow:none;cursor:default}
@a .pt:nth-child(2){background:var(--st-a1);color:var(--st-on-a1)}
@a .pt .idx{order:-1;color:var(--st-link);font:900 3.5rem/.85 var(--cv-disp);letter-spacing:0}
@a .pt:nth-child(2) .idx,@a .pt:nth-child(2) h3,@a .pt:nth-child(2) p{color:var(--st-on-a1)}
@a .pt h3{color:var(--st-ink);font:900 1.75rem/.95 var(--cv-disp);letter-spacing:.01em}
@a .pt p{margin:0;color:var(--st-muted);font-size:1rem}
@a .plan{display:flex;flex-direction:column;align-items:flex-start;gap:.75rem;min-height:0;padding:1.75rem;border:0;border-radius:0;background:var(--st-surface);color:var(--st-ink);box-shadow:inset 0 0 0 4px var(--st-ink);cursor:default}
@a .plan:nth-child(n){background:var(--st-surface)}
@a .plan:nth-child(2){background:var(--st-a1);color:var(--st-on-a1);box-shadow:none}
@a .plan:nth-child(3){background:var(--st-ink);color:var(--st-bg);box-shadow:none}
@a .plan h3{color:inherit;font:900 1.875rem/.95 var(--cv-disp)}
@a .plan .price{font-size:4.5rem;line-height:.9;letter-spacing:0;color:inherit}
@a .plan .per{display:inline;color:inherit;font:700 1rem var(--font)}
@a .plan p{margin:0;color:inherit}
@a .plan .btn.ghost{margin-top:.75rem;color:inherit;box-shadow:inset 0 0 0 3px currentColor}
@a .plan .btn.ghost:hover{background:var(--st-bg);color:var(--st-ink);box-shadow:none}
@a .lp-head{padding:3rem 0 1.5rem;border-bottom:var(--cv-rule) solid var(--st-ink)}
@a .lp-head h1{font:900 clamp(2.75rem,6.4vw,6rem)/.9 var(--cv-disp);text-wrap:balance}
@a .lp-head .lede{font-size:1.25rem}
@a .lp-fw{margin-top:3.5rem}
@a .lp-end{display:grid;grid-template-columns:minmax(0,3fr) minmax(0,2fr);gap:1.5rem}
@a .lp-el,@a .lp-er{display:flex;flex-direction:column;gap:1.5rem}
@a .lp-big{flex:1;padding:2.5rem;border-radius:0;background:var(--st-ink);color:var(--st-bg)}
@a .lp-big h2{max-width:12em;color:var(--st-bg);font:900 clamp(2.25rem,5vw,4.5rem)/.9 var(--cv-disp)}
@a .lp-cta{display:flex;align-items:center;padding:0;border:0;background:none;color:var(--st-ink)}
@a .lp-cta .lpb{min-height:3.5rem;padding:0 2rem;border-radius:0;background:var(--st-a1);color:var(--st-on-a1);box-shadow:6px 6px 0 var(--st-ink);font:900 1.125rem/1.1 var(--cv-disp);letter-spacing:.06em;text-transform:uppercase}
@a .lp-cta .lpb::after,@a .lp-cta .ic{display:none}
@a .lp-art{flex:1;min-height:9rem;overflow:hidden;border-radius:0;background:repeating-linear-gradient(-45deg,var(--st-ink) 0 14px,var(--st-a1) 14px 28px)}
@a .lp-art svg{display:none}
@a .lp-links{display:flex;flex-direction:column;align-items:flex-start;gap:1rem;padding:1.5rem 0 0;border-radius:0;border-top:var(--cv-rule) solid var(--st-ink);background:transparent}
@a .lp-foot nav{display:flex;flex-wrap:wrap;gap:.25rem 1.5rem}
@a .lp-foot nav a{color:var(--st-ink);font:900 1rem/1.2 var(--cv-disp);letter-spacing:.08em;text-transform:uppercase}
@a .lp-foot nav a.on{box-shadow:0 var(--cv-rule) 0 var(--st-a1)}
@a .lp-fine{color:var(--st-muted)}
@container (max-width:56rem){@st .app .lp-end{grid-template-columns:minmax(0,1fr)}}
`

const cvShopCSS = `
@s .ann{min-height:0;padding:.5rem var(--gutter);background:var(--st-a1);color:var(--st-on-a1)}
@s .ann p{color:var(--st-on-a1);font:900 1rem/1.2 var(--cv-disp);letter-spacing:.1em;text-transform:uppercase}
@s .sh{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 1.5rem;width:calc(100% - 2 * var(--gutter));max-width:76rem;min-height:0;padding:1.25rem 0;border:0;border-bottom:var(--cv-rule) solid var(--st-ink);background:transparent}
@s .wm{justify-self:auto;color:var(--st-ink);font:900 1.75rem/1 var(--cv-disp);letter-spacing:.02em;text-align:left;text-transform:uppercase}
@s .sh nav{display:flex;flex:1;flex-wrap:wrap;gap:.25rem 1.5rem;justify-content:flex-end;max-width:none;padding:0;overflow:visible;mask:none;animation:none}
@s .sh nav a{padding:.25rem 0;color:var(--st-ink);font:900 1rem/1.2 var(--cv-disp);letter-spacing:.08em;text-decoration:none;text-transform:uppercase}
@s .sh nav a:hover{box-shadow:0 4px 0 var(--st-a1)}
@s .sh nav a[aria-current]{box-shadow:0 var(--cv-rule) 0 var(--st-a1)}
@s .sh .srch{display:none}
@s .tools{margin-left:0}
@s .cartl{gap:.5rem;color:var(--st-ink)}
@s .bag{width:auto;height:auto;display:inline-flex;gap:.375rem;align-items:center}
@s .bag b{position:static;min-width:1.5rem;height:1.5rem;border-radius:0;background:var(--st-a1);color:var(--st-on-a1);font-weight:900}
@s .sx{width:calc(100% - 2 * var(--gutter));max-width:76rem}
@s .tbar{min-height:0;margin:2rem 0 1.5rem;gap:.75rem 1.25rem}
@s .tbar .tf{padding:.375rem 1rem;border:0;border-radius:0;background:transparent;box-shadow:inset 0 0 0 3px var(--st-ink);color:var(--st-ink);font:900 .9375rem/1.2 var(--cv-disp);letter-spacing:.06em;text-transform:uppercase}
@s .tbar .lb,@s .tbar .cnt{color:var(--st-ink);font:900 .9375rem/1.2 var(--cv-disp);letter-spacing:.06em;text-transform:uppercase}
@s .shelf{gap:2.5rem 1.5rem}
@s .product{display:flex;flex-direction:column;gap:0;grid-row:auto;padding:0 0 1.25rem;overflow:hidden;border:0;border-top:var(--cv-rule) solid var(--st-ink);border-radius:0;background:transparent;box-shadow:none;cursor:default}
@s .product>.plate{position:relative;margin:1rem 0 0;aspect-ratio:4/3;overflow:hidden;border-radius:0;background:var(--st-ink)}
@s .product:nth-child(3n+2)>.plate{background:var(--st-a1)}
@s .product:nth-child(3n+3)>.plate{background:var(--st-surface);box-shadow:inset 0 0 0 4px var(--st-ink)}
@s .product>.plate svg{display:none}
@s .product>.plate::before{content:"";position:absolute;inset:14%;background:repeating-linear-gradient(-45deg,var(--st-a1) 0 12px,var(--st-ink) 12px 24px);clip-path:polygon(0 18%,100% 0,100% 82%,0 100%)}
@s .product:nth-child(3n+2)>.plate::before{inset:16%;border-radius:50%;clip-path:none;background:var(--st-ink)}
@s .product:nth-child(3n+3)>.plate::before{inset:16%;border-radius:50%;clip-path:none;background:transparent;box-shadow:inset 0 0 0 1.25rem var(--st-a1)}
@s .product>*{align-self:stretch}
@s .product>h3{margin:1rem 0 0;color:var(--st-ink);font:900 1.75rem/.95 var(--cv-disp);letter-spacing:.01em}
@s .product>.t{margin:.5rem 0 0;color:var(--st-muted);font-size:1rem}
@s .product>.cost{margin:.75rem 0 0;color:var(--st-ink)}
@s .product .price{font-size:2.25rem;line-height:1;letter-spacing:0;color:var(--st-ink)}
@s .cost .per{color:var(--st-muted);font-size:.875rem;font-weight:700}
@s .cost .was{color:var(--st-muted)}
@s .product>footer{margin:auto 0 0;padding-top:.75rem}
@s .product>footer .btn{width:100%;min-height:2.75rem;background:var(--st-ink);color:var(--st-bg);font-size:1rem;box-shadow:none}
@s .product>footer .btn:hover{background:var(--st-a1);color:var(--st-on-a1);transform:none}
@s .badge{top:.75rem;left:.75rem;bottom:auto;padding:.25rem .75rem;border-radius:0;background:var(--st-a1);color:var(--st-on-a1);font:900 .9375rem/1.2 var(--cv-disp);letter-spacing:.08em;text-transform:uppercase;box-shadow:none}
@s .sf{width:100%;max-width:none;margin:5rem 0 0;padding:0 var(--gutter) 1.25rem;border-top:0;background:var(--st-ink);color:var(--st-bg)}
@s .fg{max-width:76rem;padding:2.5rem 0;border:0}
@s .fh{color:var(--st-bg);font:900 1.375rem/1.1 var(--cv-disp);letter-spacing:.04em;text-transform:uppercase}
@s .fc,@s .fs,@s .fsub,@s .fc a{color:var(--st-bg);font-weight:700}
@s .fs{max-width:76rem;border-top:var(--cv-rule) solid var(--st-a1)}
@s .nlf{border:0;border-radius:0;background:var(--st-surface);color:var(--st-ink);box-shadow:5px 5px 0 var(--st-a1)}
@s .nlf .em{color:var(--st-muted)}
@s .pdx{max-width:none;padding-top:2rem;gap:2.5rem}
@s .gal .plate.pa{position:relative;overflow:hidden;border-radius:0;background:var(--st-ink)}
@s .gal .plate.pa:nth-child(3n+2){background:var(--st-a1)}
@s .gal .plate.pa:nth-child(3n+3){background:var(--st-surface);box-shadow:inset 0 0 0 4px var(--st-ink)}
@s .gal .plate.pa svg{display:none}
@s .gal .plate.pa::before{content:"";position:absolute;inset:14%;background:repeating-linear-gradient(-45deg,var(--st-a1) 0 12px,var(--st-ink) 12px 24px);clip-path:polygon(0 18%,100% 0,100% 82%,0 100%)}
@s .gal .plate.pa:nth-child(3n+2)::before{inset:16%;border-radius:50%;clip-path:none;background:var(--st-ink)}
@s .gal .plate.pa:nth-child(3n+3)::before{inset:16%;border-radius:50%;clip-path:none;background:transparent;box-shadow:inset 0 0 0 1.25rem var(--st-a1)}
@s .info h1{color:var(--st-ink);font:900 clamp(2.75rem,5.6vw,5rem)/.9 var(--cv-disp)}
@s .info .eyb{display:inline-block;align-self:flex-start;padding:.25rem .75rem;border-radius:0;background:var(--st-a1);color:var(--st-on-a1);font:900 .9375rem/1.2 var(--cv-disp);letter-spacing:.1em;text-transform:uppercase}
@s .info .cost,@s .pdx .cost{color:var(--st-ink)}
@s .pdx .cost .price,@s .price.big{font-size:3.5rem;line-height:1;color:var(--st-link)}
@s .opt .lbl,@s .ql{color:var(--st-ink);font:900 .9375rem/1.2 var(--cv-disp);letter-spacing:.08em;text-transform:uppercase}
@s .pill span{min-height:2.75rem;padding:0 1.25rem;border:0;border-radius:0;background:transparent;box-shadow:inset 0 0 0 3px var(--st-ink);color:var(--st-ink);font:900 1rem/1 var(--cv-disp);letter-spacing:.06em;text-transform:uppercase}
@s .pill:has(input:checked) span{background:var(--st-ink);color:var(--st-bg)}
@s .pill:has(input:focus-visible) span{outline:4px solid var(--st-a1);outline-offset:3px}
@s .qty{border:0;border-radius:0;background:transparent;box-shadow:inset 0 0 0 3px var(--st-ink);color:var(--st-ink);font-weight:900;min-height:3.5rem}
@s .buyrow{gap:1rem}
@s .buyrow .btn{min-height:3.5rem}
@s .accs{border-top:0;display:flex;flex-direction:column;gap:.5rem}
@s .acc{border:0;border-top:var(--cv-rule) solid var(--st-ink);border-radius:0;background:transparent}
@s .acc summary{padding:.875rem 0;color:var(--st-ink);font:900 1.25rem/1.2 var(--cv-disp);letter-spacing:.04em;text-transform:uppercase}
@s .acc p{padding:0 0 1rem;color:var(--st-ink)}
@s .rel{max-width:76rem}
@s .rel h2{margin-bottom:1.5rem;font:900 clamp(2.25rem,4.6vw,4rem)/.9 var(--cv-disp)}
@s .rcs{gap:1.5rem}
@s .rc{padding-bottom:1rem;overflow:hidden;border:0;border-top:var(--cv-rule) solid var(--st-ink);border-radius:0;background:transparent}
@s .rc .plate{border-radius:0;background:var(--st-ink)}
@s .rc:nth-child(3n+2) .plate{background:var(--st-a1)}
@s .rc h3,@s .rc .cost{margin-inline:0;color:var(--st-ink)}
@s .rc h3{margin-top:.75rem;font:900 1.25rem/.95 var(--cv-disp)}
@s .cartpg .sp{padding:2rem 0 1.5rem}
@s .th{border-bottom:var(--cv-rule) solid var(--st-ink);color:var(--st-ink);font:900 .9375rem/1.2 var(--cv-disp);letter-spacing:.08em;text-transform:uppercase}
@s .lines{display:flex;flex-direction:column;gap:1rem;margin-top:0}
@s .line{padding:1rem 0;border:0;border-bottom:4px solid var(--st-ink);border-radius:0;background:transparent}
@s .line .plate{border-radius:0;background:var(--st-ink)}
@s .line:nth-child(3n+2) .plate{background:var(--st-a1)}
@s .line .rt b{color:var(--st-ink);font:900 1.375rem/.95 var(--cv-disp);text-transform:uppercase}
@s .line .lu,@s .line .lu .price,@s .line .rt small{color:var(--st-muted)}
@s .lq{min-height:2.75rem;border:0;border-radius:0;background:transparent;box-shadow:inset 0 0 0 3px var(--st-ink);color:var(--st-ink);font-weight:900}
@s .rm{border:0;border-radius:0;background:var(--st-ink);color:var(--st-bg)}
@s .sumpanel{position:static;width:min(100%,24rem);justify-self:end;align-self:end;gap:1rem;padding:1.5rem;border:0;border-radius:0;background:var(--st-a1);color:var(--st-on-a1);text-align:left}
@s .sumtot{justify-content:space-between}
@s .sumtot span,@s .sumtot b{color:var(--st-on-a1);font:900 1.875rem/1 var(--cv-disp);text-transform:uppercase}
@s .note{color:var(--st-on-a1);font-weight:700;font-size:.875rem}
@s .sumpanel .btn{width:100%;background:var(--st-ink);color:var(--st-bg);min-height:3.5rem;box-shadow:none}
@media(max-width:40rem){@st .app.shop[data-flavour] .sh .bg{display:none}@st .app.shop[data-flavour] .sh nav{display:none}@st .app.shop[data-flavour] .product>h3{font-size:1.375rem}@st .app.shop[data-flavour] .product>footer .btn{padding:0 .5rem;font-size:.9375rem}@st .app.shop[data-flavour] .product .price{font-size:1.75rem}}
`

const cvCountdownCSS = `
@c{--cd-pad:var(--gutter);background:transparent}
@c .cd-ebar{position:static;display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.5rem 1.5rem;width:100%;max-width:none;margin:0;padding:.875rem max(var(--gutter),calc(50% - 38rem));border:0;border-bottom:var(--cv-rule) solid var(--st-ink);background:transparent;color:var(--st-ink)}
@c .cd-mono{display:flex;align-items:center;gap:.5rem;color:var(--st-ink)}
@c .cd-mono svg{display:none}
@c .cd-mono span{color:var(--st-ink);font:900 1.5rem/1 var(--cv-disp);letter-spacing:.02em;text-transform:uppercase}
@c .cd-elinks{display:flex;flex-wrap:wrap;gap:.25rem 1.5rem;margin-left:auto}
@c .cd-elinks a{color:var(--st-ink);font:900 1rem/1.2 var(--cv-disp);letter-spacing:.08em;text-transform:uppercase}
@c .cd-elinks a.on,@c .cd-elinks a[aria-current]{box-shadow:0 var(--cv-rule) 0 var(--st-a1)}
@c .cd-ebar .btn{min-height:2.75rem;padding:0 1.5rem;font-size:1rem;box-shadow:4px 4px 0 var(--st-a1)}
@c .cd-dots{display:none}
@c .cd-mast.cv-hero{width:calc(100% - 2 * var(--gutter));max-width:76rem;margin-inline:auto;padding:0}
@c .cv-when{margin-bottom:1rem}
@c .cd-date{display:flex;flex-wrap:wrap;gap:.25rem 1rem;color:var(--st-ink);font:900 1.375rem/1.2 var(--cv-disp);letter-spacing:.06em;text-transform:uppercase}
@c .cd-date em{font-style:normal;color:var(--st-link)}
@c .cv-when .lede{max-width:34rem;font-size:1.25rem;font-style:normal;color:var(--st-ink)}
@c .cv-clock{margin:0 0 2.5rem}
@c .clk{width:100%}
@c .clock{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:0;max-width:none;padding:0;border:0}
@c .clock>div{position:relative;display:flex;flex-direction:column;align-items:flex-start;gap:.5rem;min-width:0;padding:0 0 0 1.5rem}
@c .clock>div:first-child{padding-left:0}
@c .clock>div+div::before{content:"/";position:absolute;left:0;top:0;display:block;margin:0;width:auto;height:auto;background:none;color:var(--st-a1);font:900 clamp(3rem,10vw,9rem)/.9 var(--cv-disp)}
@c .clock>div:first-child::before{display:none}
@c .clock b{color:var(--st-ink);font:900 clamp(3rem,10vw,9rem)/.9 var(--cv-disp);letter-spacing:0;font-variant-numeric:tabular-nums;padding-left:.5em}
@c .clock>div:first-child b{padding-left:0}
@c .clock span{margin:0;padding-left:.25rem;color:var(--st-ink);font:900 1rem/1 var(--cv-disp);letter-spacing:.12em;text-transform:uppercase}
@c .clock>div:first-child span{padding-left:0}
@c .when{color:var(--st-muted);font:700 .9375rem/1.3 var(--font);font-style:normal}
@c .cd-begin{display:inline-block;margin-top:1.5rem;color:var(--st-link);font:900 1rem/1 var(--cv-disp);letter-spacing:.1em;text-transform:uppercase;text-decoration:underline;text-decoration-thickness:4px;text-underline-offset:5px}
@c .cd-ch{display:grid;grid-template-columns:minmax(0,18rem) minmax(0,1fr);gap:2rem 3rem;width:calc(100% - 2 * var(--gutter));max-width:76rem;margin-inline:auto;padding:3.5rem 0 0;border:0}
@c .cd-ch.first{padding-top:2rem}
@c .cd-side{gap:.75rem}
@c .cd-side .lbl{display:inline-block;align-self:flex-start;padding:.25rem .75rem;background:var(--st-a1);color:var(--st-on-a1);font:900 .9375rem/1.2 var(--cv-disp);letter-spacing:.1em;text-transform:uppercase}
@c .cd-side h2,@c h1.cd-t{font:900 clamp(2.5rem,4vw,3.75rem)/.9 var(--cv-disp);overflow-wrap:anywhere}
@c .cd-side .lede{font-size:1.125rem;font-style:normal;color:var(--st-ink)}
@c .sched{display:flex;flex-direction:column;gap:0}
@c .sched .row{display:grid;grid-template-columns:8.5rem minmax(0,1fr);align-items:center;gap:1rem 1.5rem;padding:1.25rem 0;border:0;border-top:var(--cv-rule) solid var(--st-ink);background:transparent;cursor:default}
@c .sched .row:last-child{border-bottom:var(--cv-rule) solid var(--st-ink)}
@c .sched .t{justify-self:start;padding:.25rem .75rem;background:var(--st-ink);color:var(--st-bg);font:900 1.5rem/1 var(--cv-disp);letter-spacing:.02em;font-variant-numeric:tabular-nums;text-transform:none}
@c .sched .row:nth-child(2n) .t{background:var(--st-a1);color:var(--st-on-a1)}
@c .sched .rt b{color:var(--st-ink);font:900 clamp(1.75rem,3vw,2.75rem)/.95 var(--cv-disp);text-transform:uppercase}
@c .sched .rt small{display:block;margin-top:.375rem;color:var(--st-muted);font-size:1rem;font-style:normal}
@c .sched .meta{color:var(--st-ink);font:900 1rem/1.2 var(--cv-disp);letter-spacing:.06em;text-transform:uppercase}
@c .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
@c .cd-sign{display:flex;flex-direction:column;align-items:flex-start;gap:.75rem;width:100%;max-width:none;margin:4rem 0 0;padding:3rem max(var(--gutter),calc(50% - 38rem));background:var(--st-a1);color:var(--st-on-a1);text-align:left}
@c .cd-sign svg{display:none}
@c .cd-sign b{color:var(--st-on-a1);font:900 clamp(2.75rem,9vw,8rem)/.88 var(--cv-disp);font-style:normal;text-transform:uppercase;overflow-wrap:anywhere}
@c .cd-sign span{color:var(--st-on-a1);font:900 1.125rem/1.2 var(--cv-disp);letter-spacing:.1em;text-transform:uppercase}
@c .cd-foot{width:100%;max-width:none;margin:0;padding:1.1rem max(var(--gutter),calc(50% - 38rem));background:var(--st-ink);color:var(--st-bg);font:900 1.0625rem/1.2 var(--cv-disp);letter-spacing:.08em;text-transform:uppercase}
@c .cd-choices{gap:1rem}
@c .cd-choice{padding:1.25rem;border:0;border-radius:0;background:transparent;box-shadow:inset 0 0 0 4px var(--st-ink);color:var(--st-ink)}
@c .cd-choice b{color:var(--st-ink);font:900 1.5rem/.95 var(--cv-disp);text-transform:uppercase}
@c .cd-choice span{color:var(--st-muted)}
@c .cd-choice[aria-pressed=true]{background:var(--st-ink);box-shadow:none}
@c .cd-choice[aria-pressed=true] b,@c .cd-choice[aria-pressed=true] span{color:var(--st-bg)}
@c .fld .lbl{color:var(--st-ink);font:900 1rem/1.2 var(--cv-disp);letter-spacing:.08em;text-transform:uppercase}
@c .inp{min-height:3.25rem;border:0;border-radius:0;background:var(--st-surface);box-shadow:inset 0 0 0 4px var(--st-ink);color:var(--st-ink);font-weight:600}
@c .acts .btn,@c .btn.lg{width:auto;min-height:3.5rem;padding:0 2rem}
@container (max-width:40rem){@st .app.cd[data-look] .cd-elinks{display:none}@st .app.cd[data-look] .cd-mono span{font-size:1.25rem}}
@container (max-width:56rem){@st .app.cd[data-look] .cd-ch{grid-template-columns:minmax(0,1fr);gap:1.5rem;padding-top:2.5rem}}
@container (max-width:36rem){@st .app.cd[data-look] .sched .row{grid-template-columns:minmax(0,1fr);gap:.5rem}@st .app.cd[data-look] .clock{grid-template-columns:repeat(2,minmax(0,1fr));row-gap:1rem}@st .app.cd[data-look] .clock>div:nth-child(3){padding-left:0}@st .app.cd[data-look] .clock>div:nth-child(3)::before{display:none}@st .app.cd[data-look] .clock>div:nth-child(3) b{padding-left:0}@st .app.cd[data-look] .clock>div:nth-child(3) span{padding-left:0}@st .app.cd[data-look] .clock b,@st .app.cd[data-look] .clock>div+div::before{font-size:clamp(3rem,20vw,5.5rem)}}
`

const cvBlogCSS = `
@st .app:has(.bp) .mn{padding:0 var(--gutter)}
@st .app .sq{width:2.5rem;height:2.5rem;border:0;border-radius:0;background:transparent;box-shadow:inset 0 0 0 3px var(--st-ink);color:var(--st-ink)}
@st .app .sq:hover{background:var(--st-ink);color:var(--st-bg)}
@st .app .tbi{margin-left:auto}
@b{max-width:76rem}
@b .bh.cv-hero{display:flex;padding:0}
@b .bh .cv-sub .lede{display:block;margin:0;max-width:34rem;color:var(--st-ink);font:500 1.25rem/1.45 var(--font);letter-spacing:0}
@b .fr{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.5fr);gap:1.5rem;margin-top:3rem}
@b .pl [fill^="url(#h"]{display:none}
@b .pl g[filter]{filter:none}
@b .pl [class^="g"]{stroke:none}
@b .pl .g0,@b .pl .g3,@b .pl .g6{fill:var(--st-ink)}
@b .pl .g1,@b .pl .g4,@b .pl .g7{fill:var(--st-a1)}
@b .pl .g2,@b .pl .g5,@b .pl .g8{fill:var(--st-surface)}
@b .pl [class^="s"]{stroke:none;mix-blend-mode:normal}
@b .pl .s0,@b .pl .s2,@b .pl .s4,@b .pl .s6,@b .pl .s8,@b .pl .s10{fill:var(--st-ink)}
@b .pl .s1,@b .pl .s3,@b .pl .s5,@b .pl .s7,@b .pl .s9{fill:var(--st-surface)}
@b .fr .ft{padding:1.75rem;background:var(--st-ink);color:var(--st-bg);font-family:var(--font)}
@b .fr h2{max-width:none;color:var(--st-bg);font:900 clamp(2rem,3.6vw,3.25rem)/.92 var(--cv-disp)}
@b .fr .deck{max-width:none;margin-top:1rem;color:var(--st-bg);font-size:1.125rem}
@b .fr .mr,@b .fr .mr *,@b .fr .cnt2{color:var(--st-bg)}
@b .fr .btn.chip{margin-top:1.5rem;min-height:2.75rem;background:var(--st-a1);color:var(--st-on-a1);font-size:1rem;box-shadow:none}
@b .fr .sq{box-shadow:inset 0 0 0 3px var(--st-bg);color:var(--st-bg)}
@b .fr .sq:hover{background:var(--st-bg);color:var(--st-ink)}
@b .mr{display:flex;align-items:center;gap:.75rem;margin-bottom:.75rem;color:var(--st-ink);font:700 .9375rem/1.2 var(--font)}
@b .mr .more{display:none}
@b .pg{padding-top:1.5rem}
@b .cnt2{color:var(--st-ink);font:900 .9375rem/1.2 var(--cv-disp);letter-spacing:.08em;text-transform:uppercase}
@b .idx{margin-top:4rem}
@b .stat{padding-bottom:1rem;border-bottom:var(--cv-rule) solid var(--st-ink);color:var(--st-ink);font:900 1rem/1.2 var(--cv-disp);letter-spacing:.08em;text-transform:uppercase}
@b .stat b{font:900 1.75rem/1 var(--cv-disp);color:var(--st-link)}
@b .ctl{min-height:2.5rem;padding:0 1.25rem;border:0;border-radius:0;background:transparent;box-shadow:inset 0 0 0 3px var(--st-ink);color:var(--st-ink);font:900 .9375rem var(--cv-disp);letter-spacing:.06em;text-transform:uppercase}
@b .cards{margin-top:2rem;gap:2.5rem 1.5rem;align-items:stretch}
@b .story{overflow:hidden;border:0;border-top:var(--cv-rule) solid var(--st-ink);border-radius:0;background:transparent;cursor:default}
@b .story .pl{order:-1;margin-top:1rem;border:0;border-radius:0}
@b .story .mr{order:0;margin:1rem 0 0;color:var(--st-muted)}
@b .story .mr *{color:var(--st-muted)}
@b .story :is(h2,h3){order:1;max-width:none;margin:.5rem 0 0;padding-bottom:1rem;color:var(--st-ink);font:900 1.75rem/.95 var(--cv-disp)}
@b .story .deck{order:2;margin:0 0 1.25rem;color:var(--st-muted)}
@b .bf{margin:5rem calc(50% - 50vw) 0;padding:1.5rem max(var(--gutter),calc(50vw - 38rem));border:0;background:var(--st-ink);color:var(--st-bg);font:900 1.125rem/1.2 var(--cv-disp);letter-spacing:.08em;text-transform:uppercase}
@b .bf>span,@b .bf a{color:var(--st-bg);font-weight:900}
@b .toc{position:static;height:auto;margin:1.5rem 0 2.5rem;padding:.75rem 1.25rem;border:0;background:var(--st-a1);color:var(--st-on-a1);font:900 1rem var(--cv-disp);letter-spacing:.06em;text-transform:uppercase}
@b .toc *{color:var(--st-on-a1)}
@b .ah{padding-top:0}
@b .ah h1{font:900 clamp(2.75rem,6.4vw,6rem)/.9 var(--cv-disp)}
@b .ah .eyb{display:inline-block;padding:.25rem .75rem;border:0;background:var(--st-a1);color:var(--st-on-a1);font:900 .9375rem/1.2 var(--cv-disp);letter-spacing:.1em;text-transform:uppercase}
@b .ar{gap:2.5rem}
@b .copy p{font-size:1.125rem;line-height:1.6;color:var(--st-ink)}
@b .copy h2{font:900 clamp(2rem,3.6vw,3rem)/.92 var(--cv-disp)}
@b .side>div{margin-bottom:1rem;padding:.75rem 0;border-top:var(--cv-rule) solid var(--st-ink)}
@b .side dt{font:900 1rem/1.2 var(--cv-disp);letter-spacing:.08em;text-transform:uppercase;color:var(--st-ink)}
@b .side dd{color:var(--st-ink)}
@b .thr{max-width:none;margin-top:2rem}
@container (max-width:48rem){@st .app .bp .fr{grid-template-columns:minmax(0,1fr)}@st .app .bp .fr .ft{order:2}}
`

const cvPortfolioCSS = `
@p{max-width:76rem}
@st .app:has(.pf) .mn{padding:0 var(--gutter)}
@p .pfh.cv-hero{display:flex;padding:0}
@p .pfh .cv-sub .cnt{margin:0;max-width:34rem;color:var(--st-ink);font:500 1.25rem/1.45 var(--font)}
@p .work{gap:2.5rem 1.5rem;margin-top:3rem}
@p .tile{display:flex;flex-direction:column;overflow:hidden;border:0;border-top:var(--cv-rule) solid var(--st-ink);border-radius:0;background:transparent;box-shadow:none}
@p .tile .pl,@p .tile>svg{margin-top:1rem;border:0;border-radius:0}
@p .tile h2{margin:1rem 0 0;color:var(--st-ink);font:900 1.75rem/.95 var(--cv-disp)}
@p .tile p{margin:.25rem 0 0;color:var(--st-muted);font-size:1rem}
@p .tile .stamp{align-self:flex-start;margin:.75rem 0 1.25rem;padding:.25rem .75rem;background:var(--st-ink);color:var(--st-bg);font:900 .9375rem/1.2 var(--cv-disp);letter-spacing:.08em;text-transform:uppercase}
@p .tile:nth-child(2n+2) .stamp{background:var(--st-a1);color:var(--st-on-a1)}
@p .wd{padding:.5rem 1rem;border:0;border-radius:0;background:var(--st-ink);color:var(--st-bg);font:900 .9375rem/1.2 var(--cv-disp);letter-spacing:.06em;text-transform:uppercase}
@p .wd b{font-weight:900}
@p .pff{margin:3rem calc(50% - 50vw) 0;padding:2rem max(var(--gutter),calc(50vw - 38rem)) 1.5rem;border:0;background:var(--st-a1);color:var(--st-on-a1)}
@p .pff .fw text{fill:var(--st-on-a1);font-family:var(--cv-disp);font-weight:900;text-transform:uppercase}
@p .pff .fl{color:var(--st-on-a1);font:900 1.0625rem var(--cv-disp);letter-spacing:.06em;text-transform:uppercase}
@p .pff :is(a,p,span,small,div){color:var(--st-on-a1)}
@p .hero-plate,@p .pair>.pl,@p .pair>svg{overflow:hidden;border:0;border-radius:0}
@p .facts{gap:1rem}
@p .facts>div{padding:1rem 0;border:0;border-top:var(--cv-rule) solid var(--st-ink);border-radius:0;background:transparent}
@p .facts dt{color:var(--st-ink);font:900 .9375rem/1.2 var(--cv-disp);letter-spacing:.08em;text-transform:uppercase}
@p .facts dd{color:var(--st-ink);font:900 1.5rem/1 var(--cv-disp);text-transform:uppercase}
@p .tags li{padding:.25rem .75rem;border:0;border-radius:0;background:var(--st-ink);color:var(--st-bg);font:900 .9375rem/1.2 var(--cv-disp);letter-spacing:.06em;text-transform:uppercase}
@p .pair{gap:1.5rem}
@p .dsc .cnt{color:var(--st-ink)}
`

const cvGameCSS = `
@a .page[data-layout^=game] .ph{padding-bottom:1.25rem}
@a .cv-small .cv-flag{margin-top:0}
@a .cv-small .cv-h1{transform:rotate(-2deg)}
@a .cv-small>.sub{margin:0 0 1.25rem;font-size:1.125rem}
@a .bar{height:1rem;border-radius:0;background:var(--st-surface);box-shadow:inset 0 0 0 3px var(--st-ink)}
@a .bar i{border-radius:0;background:var(--st-a1)}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-ink);font:900 1rem/1.2 var(--cv-disp);letter-spacing:.1em;text-transform:uppercase}
@a .gm .board{gap:.75rem}
@a .cell{border:0;border-radius:0;background:var(--st-surface);box-shadow:inset 0 0 0 4px var(--st-ink)}
@a .cell:hover{background:var(--st-ink)}
@a .cell.lit{background:var(--st-a1);box-shadow:none}
@a .hud .row,@a .ctl .rows .row{padding:.75rem 0;border:0;border-top:var(--cv-rule) solid var(--st-ink);background:transparent}
@a .hud .big{font:900 clamp(3rem,6vw,5rem)/.85 var(--cv-disp);letter-spacing:0;color:var(--st-ink)}
@a .rank{color:var(--st-link);font:900 1.25rem/1 var(--cv-disp)}
@a .gcab{border:0;background:var(--st-surface);box-shadow:inset 0 0 0 4px var(--st-ink)}
@a .gbg,@a .ghud,@a .gstage{border-color:var(--st-line);background:var(--st-surface)}
@a .gbar{border:0;background:var(--st-surface);box-shadow:inset 0 0 0 3px var(--st-ink)}
@a .gbar i{background:var(--st-a1)}
@a .gtit h1{font:900 2.75rem/.9 var(--cv-disp)}
`
