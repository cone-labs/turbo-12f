package ui

import (
	"fmt"
	"regexp"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Friendly chunky, drawn after design/mock-references/art-styles.md section 5 and the Off You Go golden design of the Contra benchmark:
// a pale ground with big rounded panels (the opening is a yellow one inset from the screen edge), a huge heavy rounded headline
// in deep navy, a giant ghost of the project's name behind it at low alpha, a white pill menu with a navy pill beside it, an orange
// pill action, white cards with tall radii and a two-step soft shadow, pill chips, and a navy panel for the foot. The navy is a deep tint
// of the project's text, the yellow its own primary, the orange its accent held dark enough for a white label.

func init() {
	registerStyle(artStyle{
		ID:     "friendly-chunky",
		Tokens: fcTokens,
		CSS:    fcCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   fcLandingHero,
			"shop":      fcShopHero,
			"countdown": fcCountdownHero,
			"blog":      fcBlogHero,
			"portfolio": fcPortfolioHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "the plain flavour a styled page is forced into draws its own chevrons and icons (accordion carets, pager, filter pill, nav glyphs), which the lint counts against a house look drawn in another flavour; the style puts no arrow on a button or a link",
			slopCards:  "friendly chunky is built from rounded containers: panels, cards, tiers, rows and tiles all sit in the same tall radius with the same soft shadow, as the Off You Go reference does",
			slopTilt:   "the rotated elements the lint counts are the product, cover and chevron art the shop, blog and portfolio templates draw inline (rotate in their own SVG plates); the style turns nothing",
		},
	})
}

var fcScopes = map[string]string{
	"a": "@st .app",
	"s": "@st .app.shop[data-flavour]",
	"c": "@st .app.cd[data-look]",
	"b": "@st .app .bp",
	"p": "@st .app .pf",
}

var fcScopeRe = regexp.MustCompile(`@([asbcp])([ {,.:\[])`)

// fcQuote is s as the inside of a CSS string: backslashes, quotes, angle brackets and line breaks escaped, so a project's name can
// never end the string or the style block.
func fcQuote(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`, "<", `\3c `, ">", `\3e `, "\n", " ", "\r", " ").Replace(strings.TrimSpace(s))
}

func fcCSS(c *mockCtx) string {
	css := fcBaseCSS + fcLandingCSS + fcShopCSS + fcCountdownCSS + fcBlogCSS + fcPortfolioCSS + fcGameCSS
	css = strings.NewReplacer("{{ROUND}}", fontStacks["rounded"], "{{BRAND}}", fcQuote(c.spec.Brand)).Replace(css)
	return fcScopeRe.ReplaceAllStringFunc(css, func(m string) string { return fcScopes[m[1:2]] + m[2:] })
}

// ---------- tokens ----------

func fcHueGap(a, b float64) float64 {
	d := a - b
	d -= float64(int(d))
	if d < 0 {
		d = -d
	}
	return min(d, 1-d)
}

// fcTokens turns any palette into the chunky one: a pale ground and white cards, a deep ink tinted by the project's text (the navy), a bright
// panel colour from its primary (the yellow), a pale panel colour from its secondary (the ice), and an action from its accent pulled
// dark until a white label reads on it (the orange). A dark project keeps its hues and gets the pale ground the panels need.
func fcTokens(th rolecontext.MockTheme) styleTokens {
	huePrimary, sp, _ := hslOf(th.Primary)
	if sp < .2 {
		huePrimary = .12
	}
	hueSecond, ss, _ := hslOf(th.Secondary)
	hueAccent, sa, _ := hslOf(th.Accent)
	hueText, st, _ := hslOf(th.Text)
	inkH := hueText
	if st < .15 || readableOn(th.Background) == "#ffffff" {
		inkH = huePrimary + .52
	}
	if ss < .2 {
		hueSecond = inkH
	}
	if sa < .2 || fcHueGap(hueAccent, huePrimary) < .05 {
		hueAccent = huePrimary - .07
	}
	bg := hexOfHSL(inkH, .3, .95)
	surface := "#ffffff"
	ink := holdOn(hexOfHSL(inkH, .5, .2), 9, bg, surface)
	a1 := fill(hexOfHSL(huePrimary, .92, .76), ink)
	a2 := fill(hexOfHSL(hueSecond, .4, .88), ink)
	// the action: the accent hue, as light as it can be and still carry a white label at 4.6 to 1
	action := hexOfHSL(hueAccent, .82, .42)
	for l := .42; l > .1 && rolecontext.Contrast(action, "#ffffff") < 4.6; l -= .01 {
		action = hexOfHSL(hueAccent, .82, l)
	}
	t := styleTokens{Bg: bg, Surface: surface, Ink: ink, Line: ink, Action: action, A1: a1, A2: a2, A3: action, Link: ink}
	t.Muted = holdOn(mix(ink, bg, .25), styleTextRatio, bg, surface, a1, a2)
	t = t.finish()
	t.OnA1, t.OnA2 = ink, ink
	t.Extra = map[string]string{"navy": ink, "on-navy": "#ffffff"}
	return t
}

// ---------- heroes ----------

// fcChips is the screen's own words as pills for the stage under a headline: the item titles, at most three.
func fcChips(c *mockCtx) string {
	var b strings.Builder
	n := 0
	for _, it := range c.scr.Items {
		if t := strings.TrimSpace(it.Title); t != "" && n < 3 {
			fmt.Fprintf(&b, `<span class="fc-chip k%d">%s</span>`, n, esc(t))
			n++
		}
	}
	return b.String()
}

// fcDome is the big navy shape that rises from the foot of the opening: a soft hill with a stitched seam in the action colour and a
// pale highlight, the stand the chips sit on.
func fcDome() string {
	return `<svg xmlns="http://www.w3.org/2000/svg" aria-hidden="true" focusable="false" class="fc-dome" viewBox="0 0 760 292" preserveAspectRatio="xMidYMax meet">` +
		`<circle cx="92" cy="170" r="104" style="fill:var(--st-a2)"/><circle cx="676" cy="156" r="84" style="fill:var(--st-surface)" fill-opacity=".55"/>` +
		`<path d="M0 244C30 94 190 10 380 10S730 94 760 244Z" style="fill:var(--st-navy)"/>` +
		`<g style="fill:var(--st-navy)" stroke="var(--st-surface)" stroke-width="7"><circle cx="180" cy="248" r="42"/><circle cx="580" cy="248" r="42"/></g><g style="fill:var(--st-a2)"><circle cx="180" cy="248" r="14"/><circle cx="580" cy="248" r="14"/></g>` +
		`<path d="M20 232H740" fill="none" style="stroke:var(--st-a3)" stroke-width="6" stroke-linecap="round"/>` +
		`<path d="M70 240C104 120 220 50 380 50" fill="none" stroke="var(--st-surface)" stroke-opacity=".16" stroke-width="22" stroke-linecap="round"/>` +
		`<path d="M22 214C70 120 200 40 380 40S690 120 738 214" fill="none" style="stroke:var(--st-a3)" stroke-width="5" stroke-dasharray="2 14" stroke-linecap="round"/>` +
		`</svg>`
}

func fcStage(c *mockCtx) string {
	return `<div class="fc-stage" aria-hidden="true">` + fcDome() + fcChips(c) + `</div>`
}

func fcLandingHero(c *mockCtx) string {
	s := c.scr
	return `<header class="fc-hero" data-k="hero"><div class="fc-copy"><h1 class="display">` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "lede") + c.ctaButton("lg") + `</div>` + fcStage(c) + `</header>`
}

func fcShopHero(c *mockCtx) string {
	s := c.scr
	link := ""
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			link = c.screenLink("fc-go", cart, esc(s.Cta))
		} else {
			link = `<span class="fc-go">` + esc(s.Cta) + `</span>`
		}
	}
	return `<header class="fc-hero sm" data-k="header"><div class="fc-copy"><h1>` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "sub") + link + `</div></header>`
}

func fcCountdownHero(c *mockCtx) string {
	s := c.scr
	t := c.countdownTarget()
	var b strings.Builder
	b.WriteString(`<header class="fc-hero cdh" data-k="hero"><div class="fc-copy">`)
	if s.Eyebrow != "" {
		b.WriteString(`<p class="lbl fc-tag">` + esc(s.Eyebrow) + `</p>`)
	}
	b.WriteString(`<h1 class="display plain">` + esc(s.Headline) + `</h1><p class="cd-date"><span class="fc-date">` + esc(t.Format("2 January 2006")) + `</span>`)
	where := place(s.Tagline)
	if where {
		b.WriteString(`<em>` + esc(s.Tagline) + `</em>`)
	}
	b.WriteString(`</p>`)
	if s.Tagline != "" && !where {
		b.WriteString(pText(s.Tagline, "lede"))
	}
	b.WriteString(`</div><div class="fc-tiles">` + c.cdClock(c.cdLook(), t) + `</div></header>`)
	return b.String()
}

func fcBlogHero(c *mockCtx) string {
	s := c.scr
	cta := ""
	if len(s.Items) < 3 && s.Cta != "" {
		cta = `<div class="acts-row"><button type="button" class="btn ghost chip">` + esc(s.Cta) + `</button></div>`
	}
	return `<header class="fc-hero sm" data-k="header"><div class="fc-copy"><h1>` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "lede") + cta + `</div></header>`
}

func fcPortfolioHero(c *mockCtx) string {
	s := c.scr
	return `<header class="fc-hero sm" data-k="header"><div class="fc-copy"><h1 class="display">` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "cnt") + ghostIf(s.Cta) + `</div></header>`
}

// ---------- the skin ----------

const fcBaseCSS = `
@st{--wide:69.5rem;--fc-r:28px;--fc-r-md:22px;--fc-r-sm:16px;--fc-sh:0 4px 12px color-mix(in oklab,var(--st-ink) 25%,transparent),0 12px 32px color-mix(in oklab,var(--st-ink) 16%,transparent);--fc-sh-sm:0 2px 8px color-mix(in oklab,var(--st-ink) 16%,transparent),0 6px 18px color-mix(in oklab,var(--st-ink) 9%,transparent);--fc-pad:clamp(.75rem,2vw,1.25rem);--font:{{ROUND}};--ui:var(--font);--r:22px;--r-sm:14px;--on-p:var(--st-on-action);--field:var(--st-surface);--glass:transparent;color-scheme:light;font-weight:500;background:var(--st-bg)}
@a{background:transparent}
@a a:focus-visible,@a button:focus-visible,@a summary:focus-visible{outline:4px solid var(--st-ink);outline-offset:4px;border-radius:var(--fc-r-sm)}
@a h1,@a h2,@a h3{font-family:{{ROUND}};font-weight:800;letter-spacing:-.01em;color:var(--st-ink)}
@a .btn{min-height:3.5rem;height:auto;padding:0 2rem;border:2px solid var(--st-surface);border-radius:999px;background:var(--st-action);color:var(--st-on-action);box-shadow:var(--fc-sh-sm);font:800 1.125rem/1.1 {{ROUND}};letter-spacing:0;white-space:normal;text-align:center;transition:transform .15s,box-shadow .15s}
@a .btn:hover{filter:none;transform:translateY(-2px);box-shadow:var(--fc-sh)}
@a .btn:active{transform:translateY(1px);box-shadow:none}
@a .btn.ghost{min-height:2.75rem;padding:0 1.25rem;border:2px solid var(--st-ink);background:var(--st-surface);color:var(--st-ink);box-shadow:none;font-size:1rem}
@a .btn.ghost:hover{background:var(--st-a1);transform:none;box-shadow:none}
@a .link{color:var(--st-ink);font-weight:800;text-decoration:underline;text-decoration-thickness:3px;text-underline-offset:4px}
@a .lede,@a .sub{color:var(--st-ink);font-weight:500}
@a .eyb,@a .lbl{color:var(--st-muted);font-weight:700}
@a .price{font-family:{{ROUND}};font-weight:800;font-variant-numeric:tabular-nums}
@a .tb{position:static;display:flex;flex-wrap:wrap;align-items:center;height:auto;min-height:0;padding:1.25rem max(var(--gutter),calc(50% - 34.75rem));overflow:visible;mask:none;animation:none;background:transparent;border-bottom:0;gap:.75rem 1rem}
@a .tb nav{display:flex;flex:0 1 auto;flex-wrap:wrap;gap:.25rem;align-items:center;min-width:0;max-width:100%;padding:.375rem;border-radius:999px;background:var(--st-surface);box-shadow:var(--fc-sh-sm)}
@a .tb nav a{display:inline-flex;align-items:center;height:auto;padding:.5rem 1.125rem;border-radius:999px;color:var(--st-ink);font-weight:700;font-size:1rem;line-height:1.2;white-space:normal;text-align:center}
@a .tb nav a:hover{background:var(--st-a2)}
@a .tb nav a.on{background:var(--st-a1)}
@a .tb nav a.on::after{display:none}
@a .brand{max-width:100%;min-width:0;gap:0;padding:0;border:0;background:none;color:var(--st-ink);box-shadow:none;font:800 1.625rem/1 {{ROUND}};letter-spacing:-.03em}
@a .brand i{display:none}
@a .brand span,@a .tb .brand span{white-space:normal;font:800 1.625rem/1 {{ROUND}};letter-spacing:-.03em;text-transform:none;overflow-wrap:break-word}
@a .fc-hero{position:relative;isolation:isolate;overflow:hidden;display:flex;flex-direction:column;align-items:center;width:calc(100vw - 2 * var(--fc-pad));max-width:none;margin-left:calc(50% - 50vw + var(--fc-pad));min-height:clamp(30rem,calc(100svh - 2.5rem),48rem);padding:7.5rem 1.5rem 0;border-radius:var(--fc-r);background:var(--st-a1);text-align:center}
@a .fc-hero::before{content:"{{BRAND}}";position:absolute;z-index:-1;left:50%;bottom:-.18em;transform:translateX(-50%);max-width:none;color:color-mix(in oklab,var(--st-surface) 55%,transparent);font:800 clamp(7rem,27vw,23rem)/.8 {{ROUND}};letter-spacing:-.05em;white-space:nowrap;pointer-events:none}
@a .fc-hero.sm{min-height:0;padding:3.5rem 1.5rem}
@a .fc-copy{position:relative;z-index:2;display:flex;flex-direction:column;align-items:center;max-width:48rem;min-width:0}
@a .fc-hero h1{max-width:11em;margin:0;font:800 clamp(2.75rem,7vw,5.5rem)/1 {{ROUND}};letter-spacing:-.015em;-webkit-text-stroke:.018em currentColor;text-wrap:balance;overflow-wrap:anywhere}
@a .fc-hero.sm h1{font-size:clamp(2.25rem,5vw,3.75rem)}
@a .fc-hero .lede,@a .fc-hero .sub,@a .fc-hero .cnt{margin:1.25rem auto 0;max-width:34rem;font:500 1.25rem/1.45 {{ROUND}};color:var(--st-ink)}
@a .fc-hero .btn,@a .fc-hero .acts-row{margin-top:1.75rem}
@a .fc-stage{position:relative;z-index:1;display:flex;flex:1;justify-content:center;align-items:flex-end;width:100%;max-width:56rem;min-height:11rem;margin-top:1.5rem}
@a .fc-dome{display:block;width:min(100%,50rem);max-width:none;height:auto;margin-bottom:-.5rem}
@a .fc-chip{position:absolute;z-index:2;display:inline-flex;align-items:center;max-width:min(14rem,42%);padding:.5rem 1.125rem;border-radius:999px;background:var(--st-surface);box-shadow:var(--fc-sh);color:var(--st-ink);font:800 1rem/1.2 {{ROUND}};white-space:normal;text-align:left}
@a .fc-chip.k0{left:6%;bottom:52%}
@a .fc-chip.k1{right:4%;bottom:62%}
@a .fc-chip.k2{left:31%;bottom:14%}
@media(max-width:40rem){@st .app .fc-hero{padding-top:6rem;min-height:clamp(32rem,calc(100svh - 2rem),46rem)}@st .app .fc-hero .lede,@st .app .fc-hero .sub,@st .app .fc-hero .cnt{font-size:1.0625rem;margin-top:1rem}@st .app .fc-chip.k2{display:none}@st .app .fc-chip.k0{left:2%;bottom:44%}@st .app .fc-chip.k1{right:2%;bottom:60%}@st .app .fc-chip{font-size:.9375rem;padding:.375rem .875rem}}
`

const fcLandingCSS = `
@a .lp-tb{position:absolute;z-index:5;top:var(--fc-pad);left:var(--fc-pad);right:var(--fc-pad);justify-content:space-between;padding:1.25rem 1.5rem}
@a .lp-tb nav{position:absolute;left:50%;transform:translateX(-50%)}
@a .lp-tb .tbr{margin-left:auto}
@a .lp-tb .lp-next{display:inline-flex;align-items:center;min-height:3rem;padding:0 1.5rem;border-radius:999px;background:var(--st-navy);color:var(--st-on-navy);font:800 1rem/1 {{ROUND}};text-decoration:none}
@a .lp-tb .brand{position:relative;z-index:1}
@media(max-width:48rem){@st .app .lp-tb nav{display:none}}
@media(max-width:40rem){@st .app .lp-tb{flex-wrap:nowrap;padding:1rem}@st .app .lp-tb .brand span{font-size:1.25rem}@st .app .lp-tb .lp-next{min-height:2.5rem;padding:0 1rem}}
@a .lp-mn{padding-top:var(--fc-pad)}
@a .lp>*+*{margin-top:1.25rem}
@a .lp>.fc-hero+*{margin-top:3.5rem}
@a .lp>.fc-hero~*{max-width:var(--wide);margin-inline:auto;width:100%}
@a .points,@a .plans{gap:1.25rem;padding:clamp(1.25rem,3vw,2.25rem);border-radius:var(--fc-r);background:var(--st-a2)}
@a .plans{background:var(--st-a1)}
@a .pt:nth-child(n){display:flex;flex-direction:column;align-items:flex-start;gap:.5rem;min-height:0;padding:1.5rem;border-radius:var(--fc-r-md);background:var(--st-surface);box-shadow:var(--fc-sh-sm);cursor:default}
@a .pt .idx{display:inline-flex;align-items:center;justify-content:center;min-width:2.75rem;height:2.75rem;margin-bottom:.75rem;padding:0 .875rem;border-radius:999px;background:var(--st-a1);color:var(--st-ink);font:800 1.125rem/1 {{ROUND}}}
@a .pt:nth-child(2) .idx{background:var(--st-a2)}
@a .pt:nth-child(3) .idx{background:var(--st-navy);color:var(--st-on-navy)}
@a .pt:nth-child(4) .idx{background:var(--st-a3);color:var(--st-on-a3)}
@a .pt h3{font:800 1.5rem/1.1 {{ROUND}}}
@a .pt p{margin:0;color:var(--st-muted);font-size:1.0625rem}
@a .plan{display:flex;flex-direction:column;align-items:flex-start;gap:.75rem;min-height:0;padding:1.75rem;border-radius:var(--fc-r-md);background:var(--st-surface);box-shadow:var(--fc-sh-sm);cursor:default}
@a .plan:nth-child(n){background:var(--st-surface)}
@a .plan:nth-child(2){background:var(--st-navy);color:var(--st-on-navy);box-shadow:var(--fc-sh)}
@a .plan:nth-child(2) :is(h3,.price,.per,p){color:var(--st-on-navy)}
@a .plan h3{font:800 1.5rem/1.1 {{ROUND}}}
@a .plan .price{font-size:3.5rem;line-height:1;letter-spacing:-.03em}
@a .plan .per{display:inline;color:var(--st-ink);font:700 1rem {{ROUND}}}
@a .plan p{margin:0;color:var(--st-ink)}
@a .plan .btn.ghost,@a .lp-head .btn{margin-top:1rem;font:800 1rem/1.1 {{ROUND}}}
@a .plan:nth-child(2) .btn.ghost{border-color:var(--st-surface);background:var(--st-a1);color:var(--st-ink)}
@a .lp-end{display:grid;grid-template-columns:minmax(0,3fr) minmax(0,2fr);gap:1.25rem}
@a .lp-el,@a .lp-er{display:flex;flex-direction:column;gap:1.25rem}
@a .lp-big{flex:1;padding:2.5rem;border-radius:var(--fc-r);background:var(--st-navy)}
@a .lp-big h2{max-width:12em;color:var(--st-on-navy);font:800 clamp(2rem,4.4vw,3.25rem)/1.03 {{ROUND}};letter-spacing:-.015em}
@a .lp-cta{display:flex;align-items:center;padding:0;border:0;background:none;color:var(--st-ink)}
@a .lp-cta .lpb{min-height:3.5rem;padding:0 2rem;border:2px solid var(--st-surface);border-radius:999px;background:var(--st-action);color:var(--st-on-action);box-shadow:var(--fc-sh-sm);font:800 1.125rem/1.1 {{ROUND}}}
@a .lp-cta .lpb::after,@a .lp-cta .ic{display:none}
@a .lp-art{position:relative;flex:1;min-height:9rem;overflow:hidden;border-radius:var(--fc-r);background:var(--st-a1)}
@a .lp-art svg{display:none}
@a .lp-art::before{content:"";position:absolute;left:-12%;right:-12%;bottom:-70%;height:110%;border-radius:50%;background:var(--st-navy)}
@a .lp-art::after{content:"";position:absolute;right:14%;top:20%;width:3.5rem;height:3.5rem;border-radius:50%;background:var(--st-surface)}
@a .lp-links{display:flex;flex-direction:column;align-items:flex-start;gap:1rem;padding:1.25rem 1.5rem;border-radius:var(--fc-r);background:var(--st-a2)}
@a .lp-foot nav a{display:inline-flex;padding:.375rem .875rem;border-radius:999px;background:var(--st-surface);color:var(--st-ink);font-weight:700;font-size:.9375rem}
@a .lp-foot nav a.on{background:var(--st-a1)}
@a .lp-foot>.lp-links{flex-direction:row;align-items:center;justify-content:space-between}
@a .lp-fine{color:var(--st-ink);font-weight:700}
@container (max-width:56rem){@st .app .lp-end{grid-template-columns:minmax(0,1fr)}}
`

const fcShopCSS = `
@s .ann{min-height:0;margin:var(--fc-pad) var(--fc-pad) 0;padding:.5rem var(--gutter);border-radius:999px;background:var(--st-navy);color:var(--st-on-navy);font:800 .9375rem/1.2 {{ROUND}};letter-spacing:0}
@s .sh{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 1rem;width:calc(100% - 2 * var(--gutter));max-width:69.5rem;min-height:0;padding:1.125rem 0;border:0}
@s .wm{justify-self:auto;padding:0;font:800 1.625rem/1 {{ROUND}};letter-spacing:-.03em;text-align:left;color:var(--st-ink)}
@s .sh nav{display:flex;flex:0 1 auto;flex-wrap:wrap;gap:.25rem;justify-content:center;max-width:none;padding:.375rem;overflow:visible;mask:none;animation:none;border-radius:999px;background:var(--st-surface);box-shadow:var(--fc-sh-sm)}
@s .sh nav a{padding:.5rem 1.125rem;border-radius:999px;font-weight:700;font-size:1rem;line-height:1.2;text-decoration:none}
@s .sh nav a:hover{background:var(--st-a2)}
@s .sh nav a[aria-current]{background:var(--st-a1)}
@s .sh .srch{display:none}
@s .tools{gap:.5rem;margin-left:auto}
@s .cartl{gap:.5rem;padding:.625rem 1.25rem;border-radius:999px;background:var(--st-navy);color:var(--st-on-navy);font-weight:800;font-size:1rem;line-height:1.2;text-decoration:none}
@s .bag b{position:static;min-width:1.5rem;height:1.5rem;background:var(--st-a1);color:var(--st-ink);font-weight:800}
@s .bag{width:auto;height:auto;display:inline-flex;gap:.375rem;align-items:center;color:var(--st-on-navy)}
@s .sx{width:calc(100% - 2 * var(--gutter));max-width:none;margin-inline:auto}
@s .sx>*:not(.fc-hero){max-width:69.5rem;margin-inline:auto}
@s .fc-hero.sm{margin-bottom:0}
@s .fc-go{display:inline-flex;align-items:center;justify-content:center;min-height:3.5rem;margin-top:1.75rem;padding:0 2rem;border:2px solid var(--st-surface);border-radius:999px;background:var(--st-action);color:var(--st-on-action);box-shadow:var(--fc-sh-sm);font:800 1.125rem/1.1 {{ROUND}};text-decoration:none;transition:transform .15s,box-shadow .15s}
@s a.fc-go:hover{transform:translateY(-2px);box-shadow:var(--fc-sh)}
@s .tbar{min-height:0;margin:2.5rem auto 1.5rem;gap:.75rem 1.25rem}
@s .tbar .tf{padding:.375rem 1rem;border-radius:999px;background:var(--st-surface);box-shadow:var(--fc-sh-sm);font-weight:700}
@s .tbar .lb,@s .tbar .cnt{color:var(--st-ink);font-weight:700}
@s .tbar .cv svg{width:.875rem;height:.875rem}
@s .shelf{gap:1.5rem}
@s .product{display:flex;flex-direction:column;gap:0;grid-row:auto;padding:.75rem .75rem 1.25rem;overflow:hidden;border:0;border-radius:var(--fc-r-md);background:var(--st-surface);box-shadow:var(--fc-sh-sm);cursor:default}
@s .product>.plate{margin:0;aspect-ratio:4/3;border-radius:var(--fc-r-sm);background:var(--st-a2)}
@s .product:nth-child(4n+1)>.plate{background:var(--st-a1)}
@s .product:nth-child(4n+3)>.plate{background:var(--st-a1)}
@s .plate.pa svg{inset:8%;width:84%;height:84%;--m0:var(--st-navy)!important;--m1:var(--st-navy)!important;--m2:var(--st-navy)!important;--m3:var(--st-a2)!important;--m4:var(--st-surface)!important;--m5:var(--st-surface)!important;--m6:var(--st-a3)!important;--g0:var(--st-navy)!important;--g1:var(--st-navy)!important;--g2:var(--st-navy)!important;--g3:var(--st-a3)!important}
@s .plate.pa svg ellipse[cy="89"],@s .plate.pa svg ellipse[style*="fill:var(--m3)"]{display:none}
@s .product>*{align-self:stretch;justify-self:stretch}
@s .product>h3{margin:1rem .75rem 0;font:800 1.375rem/1.1 {{ROUND}};letter-spacing:-.01em}
@s .product>.t{margin:.5rem .75rem 0;color:var(--st-muted);font-size:1rem}
@s .product>.cost{margin:.75rem .75rem 0;font-size:1.5rem}
@s .product>footer{margin:auto .75rem 0;padding-top:.75rem}
@s .product>footer .btn{width:auto}
@s .product>footer .btn.ghost{min-height:2.5rem;border-color:var(--st-action);background:var(--st-action);color:var(--st-on-action);font-size:.9375rem;font-weight:800}
@s .product>footer .btn.ghost:hover{background:var(--st-navy);border-color:var(--st-navy);color:var(--st-on-navy)}
@s .badge{top:1.25rem;left:1.25rem;bottom:auto;padding:.25rem .875rem;border-radius:999px;background:var(--st-surface);color:var(--st-ink);font-weight:800;box-shadow:var(--fc-sh-sm)}
@s .cost .price{font-size:1.5rem}
@s .cost .per{font-size:.875rem;font-weight:700;color:var(--st-ink)}
@s .cost .was{color:var(--st-muted)}
@s .sf{width:calc(100% - 2 * var(--fc-pad));max-width:none;margin:5rem var(--fc-pad) var(--fc-pad);padding:0 var(--gutter) 1.25rem;overflow:hidden;position:relative;isolation:isolate;border-radius:var(--fc-r);background:var(--st-navy);color:var(--st-on-navy)}
@s .sf::after{content:"{{BRAND}}";position:absolute;z-index:-1;left:50%;bottom:-.2em;transform:translateX(-50%);color:color-mix(in oklab,var(--st-on-navy) 12%,transparent);font:800 clamp(6rem,22vw,18rem)/.8 {{ROUND}};letter-spacing:-.05em;white-space:nowrap;pointer-events:none}
@s .fg{max-width:69.5rem;padding:2.5rem 0;border:0}
@s .fh{font:800 1.375rem/1.1 {{ROUND}};color:var(--st-on-navy)}
@s .fc,@s .fs,@s .fsub,@s .sf a,@s .sf p,@s .sf span,@s .sf li{color:var(--st-on-navy)}
@s .fs{max-width:69.5rem;border-top:1px solid color-mix(in oklab,var(--st-on-navy) 30%,transparent)}
@s .nlf{border:0;border-radius:999px;background:var(--st-surface);color:var(--st-ink)}
@s .sf .nlf *{color:var(--st-ink)}
@s .pdx{max-width:none;padding-top:2.5rem;gap:2.5rem}
@s .gal .plate.pa{border-radius:var(--fc-r);background:var(--st-a1);box-shadow:var(--fc-sh-sm)}
@s .gal .plate.pa:nth-child(4n+2){background:var(--st-a2)}
@s .gal .plate.pa:nth-child(4n+3){background:var(--st-navy)}
@s .gal .main{box-shadow:var(--fc-sh)}
@s .info h1,@s .info .cost{color:var(--st-ink)}
@s .info h1{font:800 clamp(2.5rem,5vw,3.75rem)/1 {{ROUND}};letter-spacing:-.02em}
@s .info .eyb{display:inline-block;align-self:flex-start;padding:.25rem .875rem;border-radius:999px;background:var(--st-a2);color:var(--st-ink);font-size:.875rem;font-weight:800;letter-spacing:0;text-transform:none}
@s .pdx .cost{font-size:2rem}
@s .price.big{font-size:3rem;line-height:1}
@s .opt .lbl,@s .ql{color:var(--st-ink);font-weight:800}
@s .pill span{min-height:2.75rem;padding:0 1.125rem;border:2px solid var(--st-ink);border-radius:999px;background:var(--st-surface);font-weight:700}
@s .pill:has(input:checked) span{background:var(--st-a1);color:var(--st-ink)}
@s .pill:has(input:focus-visible) span{outline:4px solid var(--st-ink);outline-offset:3px}
@s .qty{border:2px solid var(--st-ink);border-radius:999px;background:var(--st-surface);font-weight:800;min-height:3.5rem}
@s .buyrow{gap:1rem}
@s .buyrow .btn{min-height:3.5rem;border-radius:999px}
@s .buyrow .btn.ghost{background:var(--st-surface);font-weight:800}
@s .accs{border-top:0;display:flex;flex-direction:column;gap:.75rem}
@s .acc{border:0;border-radius:var(--fc-r-sm);background:var(--st-surface);box-shadow:var(--fc-sh-sm)}
@s .acc summary{padding:.875rem 1.125rem;font-weight:800}
@s .acc p{padding:0 1rem 1rem calc(1rem + 1.25rem + .75rem);color:var(--st-ink)}
@s .rel{max-width:69.5rem}
@s .rel h2{font:800 clamp(2rem,4.4vw,3.25rem)/1 {{ROUND}};letter-spacing:-.015em;margin-bottom:1.75rem}
@s .rcs{gap:1.5rem}
@s .rc{padding:.5rem .5rem 1rem;overflow:hidden;border-radius:var(--fc-r-md);background:var(--st-surface);box-shadow:var(--fc-sh-sm)}
@s .rc .plate{border-radius:var(--fc-r-sm);background:var(--st-a1)}
@s .rc:nth-child(2n) .plate{background:var(--st-a2)}
@s .rc h3,@s .rc .cost{margin-inline:.75rem}
@s .rc h3{margin-top:.75rem;font:800 1.125rem/1.15 {{ROUND}}}
@s .cartpg .sp{padding:2rem 0 1.5rem;gap:1rem 2rem}
@s .cartpg .sp h1{font:800 clamp(2.5rem,6vw,4.5rem)/1 {{ROUND}}}
@s .sp .link{display:inline-flex;padding:.5rem 1.125rem;border-radius:999px;background:var(--st-surface);font-weight:800;text-decoration:none;box-shadow:var(--fc-sh-sm)}
@s .th{border-bottom:2px solid var(--st-ink);color:var(--st-ink);font-weight:800;letter-spacing:.02em}
@s .lines{display:flex;flex-direction:column;gap:1rem;margin-top:0}
@s .line{padding:1rem;border-radius:var(--fc-r-md);background:var(--st-surface);box-shadow:var(--fc-sh-sm)}
@s .line .plate{border-radius:var(--fc-r-sm);background:var(--st-a1)}
@s .line:nth-child(2n) .plate{background:var(--st-a2)}
@s .line .rt b{font:800 1.25rem/1.15 {{ROUND}}}
@s .line .lu,@s .line .lu .price{color:var(--st-muted)}
@s .lq{min-height:2.75rem;border:2px solid var(--st-ink);border-radius:999px;background:var(--st-surface);font-weight:800}
@s .rm{border:2px solid var(--st-ink);border-radius:50%;background:var(--st-surface);color:var(--st-ink)}
@s .sumpanel{position:static;width:min(100%,24rem);justify-self:end;align-self:end;gap:1rem;padding:1.5rem;border-radius:var(--fc-r);background:var(--st-a1);box-shadow:var(--fc-sh);text-align:left}
@s .sumtot{justify-content:space-between}
@s .sumtot span,@s .sumtot b{font:800 1.5rem/1.1 {{ROUND}}}
@s .note{color:var(--st-ink);font-weight:600;font-size:.875rem}
@s .sumpanel .btn{width:100%;background:var(--st-action);min-height:3.5rem}
@media(max-width:40rem){@st .app.shop[data-flavour] .sh{display:flex;flex-wrap:nowrap}@st .app.shop[data-flavour] .sh .bg{display:none}@st .app.shop[data-flavour] .sh nav{display:none}@st .app.shop[data-flavour] .wm{font-size:1.375rem}}
`

const fcCountdownCSS = `
@c{--cd-pad:var(--gutter);background:transparent}
@c .cd-ebar,@c .cd-ch,@c .cd-sign{width:calc(100% - 2 * var(--gutter));max-width:69.5rem;margin-inline:auto;padding-inline:0}
@c .cd-ebar{position:static;display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 1rem;padding-block:1.125rem;border:0;background:transparent}
@c .cd-mono{padding:0;border:0;background:none;color:var(--st-ink)}
@c .cd-mono svg{display:none}
@c .cd-mono span{color:var(--st-ink);font:800 1.625rem/1 {{ROUND}};letter-spacing:-.03em;text-transform:none}
@c .cd-elinks{display:flex;flex-wrap:wrap;gap:.25rem;margin-left:auto;padding:.375rem;border-radius:999px;background:var(--st-surface);box-shadow:var(--fc-sh-sm)}
@c .cd-elinks a{padding:.5rem 1.125rem;border-radius:999px;color:var(--st-ink);font:700 1rem/1.2 {{ROUND}};letter-spacing:0;text-transform:none;box-shadow:none}
@c .cd-elinks a.on,@c .cd-elinks a[aria-current]{background:var(--st-a1)}
@c .cd-ebar .btn{min-height:2.75rem;padding:0 1.25rem;background:var(--st-action);color:var(--st-on-action);font:800 1rem/1.1 {{ROUND}}}
@c .cd-dots{display:none}
@c .fc-hero.cdh{width:calc(100% - 2 * var(--fc-pad));margin-inline:auto;min-height:0;padding:3.5rem 1.5rem 3.5rem}
@c .fc-tag{display:inline-block;margin:0 0 1rem;padding:.375rem 1rem;border-radius:999px;background:var(--st-surface);color:var(--st-ink);font:800 1rem/1.2 {{ROUND}};letter-spacing:0;text-transform:none;box-shadow:var(--fc-sh-sm)}
@c .fc-hero h1.display.plain{max-width:11em;font:800 clamp(2.5rem,6.4vw,5rem)/1 {{ROUND}}}
@c .cd-date{margin:1.25rem 0 0;gap:.75rem 1rem;justify-content:center;font:700 1.25rem/1.3 {{ROUND}};color:var(--st-ink)}
@c .fc-date{display:inline-block;padding:.25rem 1rem;border-radius:999px;background:var(--st-navy);color:var(--st-on-navy);font:800 1.25rem/1.2 {{ROUND}}}
@c .cd-date em{font-style:normal;font-weight:700}
@c .fc-hero .lede{margin-top:1rem;font-style:normal}
@c .fc-tiles{position:relative;z-index:2;width:100%;max-width:50rem;margin-top:2rem}
@c .clk{gap:.75rem;align-items:stretch}
@c .clk .when{align-self:center;text-align:center}
@c .clock{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:1rem;max-width:none;padding:0;border:0}
@c .clock>div{display:flex;flex-direction:column;align-items:center;justify-content:center;gap:.125rem;min-height:7rem;padding:.75rem .5rem;border-radius:var(--fc-r-md);background:var(--st-surface);box-shadow:var(--fc-sh);color:var(--st-ink)}
@c .clock>div:nth-child(4){background:var(--st-navy);color:var(--st-on-navy)}
@c .clock>div::before{display:none}
@c .clock b{font:800 clamp(2.25rem,5vw,3.5rem)/1 {{ROUND}};letter-spacing:-.02em;font-variant-numeric:tabular-nums;color:inherit}
@c .clock span{margin:0;color:inherit;font:700 .9375rem/1 {{ROUND}};letter-spacing:0;text-transform:none}
@c .when{color:var(--st-ink);font:700 .9375rem/1.3 {{ROUND}};font-style:normal;text-align:center}
@c .cd-ch{display:grid;grid-template-columns:minmax(0,15rem) minmax(0,1fr);gap:2rem 3rem;padding-block:4rem 0;border:0}
@c .cd-side{gap:.75rem}
@c .cd-side .lbl{display:inline-block;padding:.25rem .875rem;border-radius:999px;background:var(--st-a2);color:var(--st-ink);font:800 .875rem/1.2 {{ROUND}};letter-spacing:0;text-transform:none}
@c .cd-side h2,@c h1.cd-t{font:800 clamp(2rem,4.4vw,3.25rem)/1.02 {{ROUND}};letter-spacing:-.015em}
@c .cd-side .lede{font-size:1.125rem;font-style:normal;color:var(--st-ink)}
@c .sched{display:flex;flex-direction:column;gap:1rem}
@c .sched .row{display:grid;grid-template-columns:7rem minmax(0,1fr);align-items:center;gap:1rem;padding:1rem 1.25rem;border-radius:var(--fc-r-md);background:var(--st-surface);box-shadow:var(--fc-sh-sm);cursor:default}
@c .sched .row:first-child{padding-top:1rem}
@c .sched .row:last-child{padding-bottom:1rem;border-bottom:0}
@c .sched .t{justify-self:start;padding:.375rem .875rem;border-radius:999px;background:var(--st-a1);color:var(--st-ink);font:800 1rem/1 {{ROUND}};letter-spacing:0;text-transform:none}
@c .sched .row:nth-child(2n) .t{background:var(--st-a2)}
@c .sched .rt b{font:800 1.375rem/1.15 {{ROUND}};letter-spacing:-.01em}
@c .sched .rt small{margin-top:.25rem;color:var(--st-muted);font-size:1rem;font-style:normal}
@c .sched .meta{color:var(--st-ink);font:800 .9375rem/1.2 {{ROUND}};letter-spacing:0;text-transform:none}
@c .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
@c .cd-sign{display:flex;flex-direction:column;align-items:center;gap:.75rem;margin-block:4rem 0;padding:2.5rem 1.5rem;border-radius:var(--fc-r);background:var(--st-a1);text-align:center}
@c .cd-sign svg{display:none}
@c .cd-sign b{font:800 clamp(2rem,4.4vw,3.25rem)/1 {{ROUND}};font-style:normal;letter-spacing:-.015em;color:var(--st-ink)}
@c .cd-sign span{color:var(--st-ink);font:800 1rem/1.2 {{ROUND}};letter-spacing:0;text-transform:none}
@c .cd-foot{position:relative;isolation:isolate;overflow:hidden;width:calc(100% - 2 * var(--fc-pad));max-width:none;margin:4rem var(--fc-pad) var(--fc-pad);padding:3rem var(--gutter) 1.25rem;border-radius:var(--fc-r);background:var(--st-navy);color:var(--st-on-navy);font:800 1.125rem/1.2 {{ROUND}};letter-spacing:0;text-transform:none}
@c .cd-foot::after{content:"{{BRAND}}";position:absolute;z-index:-1;left:50%;bottom:-.2em;transform:translateX(-50%);color:color-mix(in oklab,var(--st-on-navy) 12%,transparent);font:800 clamp(5rem,20vw,16rem)/.8 {{ROUND}};letter-spacing:-.05em;white-space:nowrap;pointer-events:none}
@c .cd-choices{gap:1.25rem}
@c .cd-choice{padding:1.25rem;border-radius:var(--fc-r-md);background:var(--st-surface);box-shadow:var(--fc-sh-sm)}
@c .cd-choice b{font:800 1.375rem/1.15 {{ROUND}};color:var(--st-ink)}
@c .cd-choice span{color:var(--st-muted)}
@c .cd-choice[aria-pressed=true]{background:var(--st-a1);box-shadow:var(--fc-sh)}
@c .cd-choice[aria-pressed=true] span{color:var(--st-ink)}
@c .fld .lbl{color:var(--st-ink);font:800 1rem/1.2 {{ROUND}};letter-spacing:0;text-transform:none}
@c .inp{min-height:3.25rem;border:2px solid var(--st-ink);border-radius:var(--fc-r-sm);background:var(--st-surface);color:var(--st-ink);font-weight:600}
@c .acts .btn,@c .btn.lg{width:auto;min-height:3.5rem;padding:0 2rem;background:var(--st-action);color:var(--st-on-action);font:800 1.125rem/1.1 {{ROUND}}}
@container (max-width:40rem){@st .app.cd[data-look] .cd-ebar{flex-wrap:nowrap}@st .app.cd[data-look] .cd-ebar .btn{white-space:nowrap}@st .app.cd[data-look] .cd-elinks{display:none}@st .app.cd[data-look] .cd-mono span{font-size:1.25rem}@st .app.cd[data-look] .cd-ebar .btn{min-height:2.5rem;padding:0 1rem;font-size:.9375rem}@st .app.cd[data-look] .clock{gap:.5rem}@st .app.cd[data-look] .clock>div{min-height:5.25rem;padding:.5rem .25rem;border-radius:16px}@st .app.cd[data-look] .clock span{font-size:.75rem}}
@container (max-width:56rem){@st .app.cd[data-look] .cd-ch{grid-template-columns:minmax(0,1fr);gap:1.5rem;padding-top:3rem}}
@container (max-width:36rem){@st .app.cd[data-look] .sched .row{grid-template-columns:minmax(0,1fr);gap:.5rem}}
`

const fcBlogCSS = `
@st .app:has(.bp) .tb{height:auto;padding:1.25rem max(var(--gutter),calc(50% - 34.75rem));gap:.75rem 1rem}
@st .app:has(.bp) .tb .brand span{font:800 1.625rem/1 {{ROUND}};letter-spacing:-.03em;text-transform:none}
@st .app:has(.bp) .tb nav{margin-inline:0 auto}
@st .app:has(.bp) .tb nav a{height:auto;padding:.5rem 1.125rem;background:transparent;color:var(--st-ink);font-size:1rem;font-weight:700}
@st .app:has(.bp) .tb nav a.on{background:var(--st-a1)}
@st .app:has(.bp) .mn{padding:0 var(--fc-pad) 0}
@st .app .tbi{margin-left:auto}
@st .app .sq{width:2.75rem;height:2.75rem;border:0;border-radius:50%;background:var(--st-surface);color:var(--st-ink);box-shadow:var(--fc-sh-sm)}
@st .app .sq:hover{background:var(--st-a1)}
@b{max-width:none}
@b>*:not(.fc-hero){max-width:69.5rem;margin-inline:auto;width:100%}
@b>.fc-hero+*{margin-top:3rem}
@b .fr{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.6fr);gap:1.5rem;margin-top:3rem}
@b .fr .pl,@b .cards .pl,@b .ar>.pl,@b .fig .pl{border-radius:var(--fc-r);box-shadow:var(--fc-sh-sm)}
@b .pl g[filter]{filter:none}
@b .pl [fill^="url(#h"]{display:none}
@b .pl [class^="g"]{stroke:none}
@b .pl .g0,@b .pl .g4,@b .pl .g8{fill:var(--st-a1)}
@b .pl .g1,@b .pl .g5{fill:var(--st-a2)}
@b .pl .g2,@b .pl .g6{fill:var(--st-navy)}
@b .pl .g3,@b .pl .g7{fill:var(--st-a1)}
@b .pl [class^="s"]{stroke:none;mix-blend-mode:normal}
@b .pl .s0,@b .pl .s2,@b .pl .s4,@b .pl .s6,@b .pl .s8,@b .pl .s10{fill:var(--st-navy)}
@b .pl .s1,@b .pl .s3,@b .pl .s5,@b .pl .s7,@b .pl .s9{fill:var(--st-surface)}
@b .fr .ft{padding:1.75rem;border-radius:var(--fc-r);background:var(--st-surface);box-shadow:var(--fc-sh-sm);font-family:var(--font)}
@b .fr h2{max-width:none;font:800 clamp(1.75rem,3vw,2.5rem)/1.05 {{ROUND}};letter-spacing:-.01em}
@b .fr .deck{max-width:none;margin-top:1rem;color:var(--st-ink);font-size:1.125rem}
@b .fr .btn.chip{margin-top:1.5rem;min-height:2.75rem;background:var(--st-a1);border-color:var(--st-ink);font-size:1rem}
@b .mr{display:flex;align-items:center;gap:.75rem;margin-bottom:.75rem;color:var(--st-ink);font:800 .9375rem/1.2 {{ROUND}}}
@b .mr .more{display:none}
@b .pg{padding-top:1.5rem}
@b .cnt2{color:var(--st-ink);font:800 .9375rem {{ROUND}}}
@b .idx{margin-top:4.5rem}
@b .stat{padding-bottom:1rem;border-bottom:2px solid var(--st-ink);color:var(--st-ink);font:800 1rem/1.2 {{ROUND}};letter-spacing:0;text-transform:none}
@b .stat b{font:800 1.5rem/1 {{ROUND}}}
@b .ctl{min-height:2.75rem;padding:0 1.125rem;border:0;border-radius:999px;background:var(--st-surface);color:var(--st-ink);box-shadow:var(--fc-sh-sm);font:700 .9375rem {{ROUND}}}
@b .ctl.srch{min-width:14rem}
@b .cards{margin-top:2.5rem;gap:1.5rem;align-items:stretch}
@b .story{overflow:hidden;padding:.625rem;border-radius:var(--fc-r);background:var(--st-surface);box-shadow:var(--fc-sh-sm);cursor:default}
@b .story .pl{order:-1;border:0;border-radius:var(--fc-r-md);box-shadow:none}
@b .story .mr{order:0;margin:1rem .75rem 0}
@b .story :is(h2,h3){order:1;max-width:none;margin:.5rem .75rem 0;padding-bottom:1rem;font:800 1.5rem/1.1 {{ROUND}};letter-spacing:-.01em}
@b .story .deck{order:2;margin:0 .75rem 1rem;color:var(--st-muted)}
@b .bf{position:relative;isolation:isolate;overflow:hidden;margin:5rem 0 var(--fc-pad);padding:2.5rem 1.5rem 1.5rem;border:0;border-radius:var(--fc-r);background:var(--st-navy);color:var(--st-on-navy);font:800 1.125rem/1.2 {{ROUND}};letter-spacing:0;max-width:none;width:100%}
@b .bf>span,@b .bf a{color:var(--st-on-navy);font-weight:800}
@b .toc{position:static;height:auto;margin:1.5rem 0 2.5rem;padding:.75rem 1.25rem;border-radius:var(--fc-r-sm);background:var(--st-a1);font:800 1rem {{ROUND}}}
@b .ah{padding-top:1.5rem}
@b .ah h1{font:800 clamp(2.5rem,5.6vw,4.5rem)/1 {{ROUND}};letter-spacing:-.02em}
@b .ah .eyb{display:inline-block;padding:.25rem .875rem;border-radius:999px;background:var(--st-a2);color:var(--st-ink);font:800 .9375rem {{ROUND}};letter-spacing:0;text-transform:none}
@b .ar{gap:2.5rem}
@b .bdy .copy{padding:2rem;border-radius:var(--fc-r);background:var(--st-surface);box-shadow:var(--fc-sh-sm);font-family:var(--font)}
@b .copy p{font-size:1.125rem;line-height:1.55;color:var(--st-ink)}
@b .copy h2{font:800 clamp(1.75rem,3vw,2.25rem)/1.05 {{ROUND}};letter-spacing:-.01em}
@b .side{font-family:var(--font)}
@b .side>div{margin-bottom:1rem;padding:.75rem 1rem;border-radius:var(--fc-r-sm);background:var(--st-surface);box-shadow:var(--fc-sh-sm)}
@b .side dt{font-weight:800;color:var(--st-ink)}
@b .side dd{color:var(--st-ink)}
@b .thr{max-width:none;margin-top:2rem}
@container (max-width:48rem){@st .app .bp .fr{grid-template-columns:minmax(0,1fr)}@st .app .bp .fr .ft{order:2}}
`

const fcPortfolioCSS = `
@p{max-width:none}
@p>*:not(.fc-hero){max-width:69.5rem;margin-inline:auto;width:100%}
@st .app:has(.pf) .mn{padding:0 var(--fc-pad)}
@p>.fc-hero+*{margin-top:3rem}
@p .work{gap:1.5rem}
@p .tile{display:flex;flex-direction:column;overflow:hidden;padding:.625rem;border-radius:var(--fc-r);background:var(--st-surface);box-shadow:var(--fc-sh-sm);transition:transform .15s,box-shadow .15s}
@p .tile:hover{transform:translateY(-3px);box-shadow:var(--fc-sh)}
@p .tile .pl,@p .tile>svg{border-radius:var(--fc-r-md)}
@p .tile h2{margin:1rem .75rem 0;font:800 1.5rem/1.1 {{ROUND}};letter-spacing:-.01em}
@p .tile p{margin:.25rem .75rem 0;color:var(--st-muted);font-size:1rem}
@p .tile .stamp{align-self:flex-start;margin:.75rem .75rem 1rem;padding:.25rem .875rem;border-radius:999px;background:var(--st-a1);color:var(--st-ink);font-weight:800;font-size:.875rem}
@p .tile:nth-child(2n) .stamp{background:var(--st-a2)}
@p .wd{position:static;align-self:flex-start;margin:2.5rem 0 0;padding:.5rem 1.125rem;border-radius:999px;background:var(--st-surface);color:var(--st-ink);box-shadow:var(--fc-sh-sm);font-weight:700;transform:none}
@p .wd b{font-weight:800}
@p .pff{position:relative;isolation:isolate;overflow:hidden;margin:3rem 0 var(--fc-pad);padding:2.5rem 1.5rem 1.5rem;border-radius:var(--fc-r);background:var(--st-navy);color:var(--st-on-navy);max-width:none;width:100%}
@p .pff .fw text{fill:color-mix(in oklab,var(--st-on-navy) 14%,transparent);font-family:{{ROUND}};font-weight:800}
@p .pff .fl,@p .pff .fl span,@p .pff .fl a,@p .pff a{color:var(--st-on-navy);font:800 1rem {{ROUND}}}
@p .hero-plate,@p .pair>.pl,@p .pair>svg{overflow:hidden;border-radius:var(--fc-r);box-shadow:var(--fc-sh-sm)}
@p .facts{gap:1.25rem}
@p .facts>div{padding:1rem 1.25rem;border-radius:var(--fc-r-sm);background:var(--st-surface);box-shadow:var(--fc-sh-sm)}
@p .facts dt{color:var(--st-ink);font-weight:800}
@p .facts dd{font:800 1.25rem/1.2 {{ROUND}};color:var(--st-ink)}
@p .tags li{padding:.25rem .875rem;border-radius:999px;background:var(--st-a1);color:var(--st-ink);font-weight:800}
@p .pair{gap:1.5rem}
@p .dsc .cnt{color:var(--st-ink)}
`

const fcGameCSS = `
@a .page[data-layout^=game] .ph{padding-bottom:1.25rem}
@a .page[data-layout^=game] .ph h1{font:800 clamp(2rem,4vw,3rem)/1 {{ROUND}};letter-spacing:-.02em}
@a .page[data-layout^=game] .ph .eyb{display:inline-block;padding:.25rem .875rem;border-radius:999px;background:var(--st-a1);color:var(--st-ink);font:800 .9375rem/1.2 {{ROUND}}}
@a .page[data-layout^=game] .ph .sub{color:var(--st-ink);font-size:1.125rem}
@a .bar{height:1.25rem;border-radius:999px;background:var(--st-a2)}
@a .bar i{border-radius:999px;background:var(--st-action)}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-ink);font-weight:800}
@a .gm .board{gap:.75rem}
@a .cell{border:0;border-radius:var(--fc-r-sm);background:var(--st-surface);box-shadow:var(--fc-sh-sm);transition:transform .15s,box-shadow .15s}
@a .cell:hover{background:var(--st-a2)}
@a .cell:active{transform:translateY(2px);box-shadow:none}
@a .cell.lit{background:var(--st-a1);box-shadow:var(--fc-sh)}
@a .hud .row,@a .ctl .rows .row{padding:.75rem 1rem;border-radius:var(--fc-r-sm);background:var(--st-surface);box-shadow:var(--fc-sh-sm)}
@a .ctl .rows{display:flex;flex-direction:column;gap:1rem;border-top:0}
@a .hud .big{font:800 2rem/1 {{ROUND}};letter-spacing:-.02em;color:var(--st-ink)}
@a .rank{color:var(--st-ink);font-weight:800}
@a .gcab{border:0;background:var(--st-surface);box-shadow:var(--fc-sh)}
@a .gbg,@a .ghud,@a .gstage{border-color:transparent;background:var(--st-a2)}
@a .gbar{border:0;background:var(--st-a2)}
@a .gbar i{background:var(--st-action)}
@a .gtit h1{font:800 2.5rem/1 {{ROUND}}}
`
