package ui

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Dark neon, drawn after design/mock-references/art-styles.md section 5 (digital nostalgia, dark-neon) and its references (synthwave.fm and
// minick.studio/styles/retrofuturism, opened and screenshotted into ~/.cache/mock-refs/style-dark-neon/): a near-black navy, one cyan and
// one magenta, a receding grid floor under the hero, clipped corners drawn as a neon edge, HUD readouts in mono, display capitals.
//
// One neon colour per element: the headline, the action and the panel edges are the first neon, the index numerals and the highlighted
// tier the second. Panels are clipped by a polygon, so the edge is a background showing through an inset panel (a box-shadow or border
// would be cut by the clip) and the glow is a drop-shadow on the group that holds them. Body text never glows.

func init() {
	registerStyle(artStyle{
		ID:     "dark-neon",
		Tokens: nnTokens,
		CSS:    nnCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   nnLandingHero,
			"shop":      nnShopHero,
			"countdown": nnCountdownHero,
			"blog":      nnBlogHero,
			"portfolio": nnPortfolioHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "not the style's: the shop's calm flavour and the blog's paper flavour draw their own chrome (pager, filter chevrons, newsletter go-arrow) that the house look draws as other flavours; the style hides what it can and adds no arrow of its own",
			slopTilt:   "not the style's: the product drawings and plate art carry rotated shapes in the template's own inline SVG; the style's CSS tilts nothing",
		},
	})
}

var nnScopes = map[string]string{
	"a": "@st .app",
	"s": "@st .app.shop[data-flavour]",
	"c": "@st .app.cd[data-look]",
	"b": "@st .app .bp",
	"p": "@st .app .pf",
	"d": "@st .app[data-shell]",
	"x": "@st .app.px",
}

var nnScopeRe = regexp.MustCompile(`@([asbcpdx])([ {,.:\[])`)

const nnClip = "polygon(0 0,calc(100% - 14px) 0,100% 14px,100% 100%,14px 100%,0 calc(100% - 14px))"

func nnCSS(c *mockCtx) string {
	css := nnBaseCSS + nnLandingCSS + nnShopCSS + nnCountdownCSS + nnContentCSS + nnAppCSS + nnGameCSS
	r := strings.NewReplacer(
		"{{SANS}}", fontStacks["sans"], "{{DISP}}", fontStacks["display"], "{{MONO}}", fontStacks["mono"], "{{CLIP}}", nnClip,
		"{{STARS}}", nnStars(brandSeed(c.spec.Brand)),
	)
	return nnScopeRe.ReplaceAllStringFunc(r.Replace(css), func(m string) string { return nnScopes[m[1:2]] + m[2:] })
}

// nnStars is eight pin-point stars as background layers at positions taken from the project's name, so the same name draws the same sky.
func nnStars(seed uint32) string {
	var b strings.Builder
	for i := range 8 {
		x := seedPick(seed, fmt.Sprint("sx", i), 96) + 2
		y := seedPick(seed, fmt.Sprint("sy", i), 36) + 2
		fmt.Fprintf(&b, "radial-gradient(1.2px 1.2px at %d%% %dvh,var(--st-ink),transparent),", x, y)
	}
	return b.String()
}

// ---------- tokens ----------

func nnHueGap(a, b float64) float64 {
	d := math.Abs(a - b)
	return math.Min(d, 360-d)
}

// nnTokens is the night, one cyan and one magenta. The first neon is the project's Primary hue when it is saturated (else cyan, 186
// degrees); the second is the hue of its Secondary or Accent when that is at least 60 degrees from the first, else 130 degrees on. Both
// are fitted to hold 7:1 on the ground and the panel; the ground takes its hue from the project's background (else the recipe's 232).
func nnTokens(th rolecontext.MockTheme) styleTokens {
	hsl := func(h, s, l float64) string { return hexOfHSL(math.Mod(h+360, 360)/360, s, l) }
	bh := 232.0
	if h, s, _ := hslOf(th.Background); s >= .25 {
		bh = h * 360
	}
	n1h := 186.0
	if h, s, _ := hslOf(th.Primary); s >= .35 {
		n1h = h * 360
	}
	n2h := n1h + 130
	for _, hex := range []string{th.Secondary, th.Accent} {
		if h, s, _ := hslOf(hex); s >= .35 && nnHueGap(h*360, n1h) >= 60 {
			n2h = h * 360
			break
		}
	}
	t := styleTokens{Bg: hsl(bh, .55, .06), Surface: hsl(bh, .5, .095)}
	t.Ink = holdOn(hsl(bh, .9, .95), 12, t.Bg, t.Surface)
	t.Muted = holdOn(hsl(bh, .45, .74), 7, t.Bg, t.Surface)
	t.Line = hsl(bh, .4, .24)
	n1 := holdOn(hsl(n1h, 1, .55), 7, t.Bg, t.Surface)
	n2 := holdOn(hsl(n2h, 1, .62), 6, t.Bg, t.Surface)
	t.Action, t.A1, t.A2, t.A3, t.Link = n1, n1, n2, t.Ink, n1
	t.Extra = map[string]string{"n1": n1, "n2": n2}
	return t.finish()
}

// ---------- heroes ----------

// nnHud is the readout chip above a headline: where this screen is among the project's screens, and the project's own line.
func nnHud(c *mockCtx, text string) string {
	if text == "" {
		text = c.spec.Brand
	}
	return fmt.Sprintf(`<p class="nn-hud"><b>%02d/%02d</b><span>%s</span></p>`, c.idx+1, max(len(c.spec.Screens), 1), esc(text))
}

const nnFloor = `<div class="nn-floor" aria-hidden="true"></div>`

func nnLandingHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="lp-hero nn-hero" data-k="hero">` + nnHud(c, s.Eyebrow))
	fmt.Fprintf(&b, `<h1 class="display">%s</h1>%s`, esc(s.Headline), pText(s.Tagline, "lede"))
	b.WriteString(c.ctaButton("lg") + nnFloor + `</header>`)
	return b.String()
}

func nnShopHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="sp nn-sp" data-k="header"><div class="hd">` + nnHud(c, s.Eyebrow))
	fmt.Fprintf(&b, `<div class="ttl"><h1>%s</h1></div>`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="sub">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(`</div>`)
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(c.screenLink("link nn-go", cart, esc(s.Cta)))
		} else {
			fmt.Fprintf(&b, `<span class="link nn-go">%s</span>`, esc(s.Cta))
		}
	}
	b.WriteString(nnFloor + `</header>`)
	return b.String()
}

// nnCountdownHero is the masthead: the readout chip, the headline, the date, and the clock as four clipped readouts. The clock is the
// template's own, so the script that ticks it finds the same hooks.
func nnCountdownHero(c *mockCtx) string {
	s := c.scr
	l, t := c.cdLook(), c.countdownTarget()
	h1, ledes := c.cdNames()
	date := t.Format("2 January 2006")
	if place(s.Tagline) {
		date += " · " + s.Tagline
	}
	var b strings.Builder
	b.WriteString(`<header class="cd-mast nn-cd" data-k="hero">` + nnHud(c, s.Eyebrow) + h1 + fmt.Sprintf(`<p class="cd-date">%s</p>`, esc(date)))
	for _, lede := range ledes {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(lede))
	}
	b.WriteString(c.cdClock(l, t))
	if len(s.Items) > 0 {
		b.WriteString(`<a class="cd-begin" href="#schedule">Begin</a>`)
	}
	b.WriteString(nnFloor + `</header>`)
	return b.String()
}

func nnBlogHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="bh nn-bh" data-k="header">` + nnHud(c, s.Eyebrow))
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

func nnPortfolioHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="pfh nn-pfh" data-k="header">` + nnHud(c, s.Eyebrow))
	fmt.Fprintf(&b, `<h1 class="display">%s</h1><div class="pfd">`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="cnt">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(ghostIf(s.Cta) + `</div></header>`)
	return b.String()
}

// ---------- the skin ----------

// nnPanel is the style's clipped panel: its background is the edge colour, an inset ::before is the panel, and the clip cuts two corners.
// Content sits above the ::before. Call it with the selector list, the edge colour and the panel colour.
const nnBaseCSS = `
@st{--font:{{SANS}};--ui:{{SANS}};--r:0;--r-sm:0;--on-p:var(--st-on-action);--field:var(--st-surface);--glass:transparent;--wide:72rem;--nn-sans:{{SANS}};--nn-disp:{{DISP}};--nn-mono:{{MONO}};--nn-faint:color-mix(in srgb,var(--st-n1) 24%,transparent);--nn-grid:color-mix(in srgb,var(--st-n1) 80%,transparent);--nn-dash:1px dashed color-mix(in srgb,var(--st-n1) 30%,transparent);--nn-glow:0 0 10px color-mix(in srgb,var(--st-n1) 55%,transparent);--nn-glow2:0 0 10px color-mix(in srgb,var(--st-n2) 55%,transparent);color-scheme:dark;background:{{STARS}}radial-gradient(ellipse 80% 45% at 50% 0,color-mix(in srgb,var(--st-n2) 14%,transparent),transparent 70%),var(--st-bg);color:var(--st-ink);font:400 1.0625rem/1.6 var(--nn-sans);-webkit-font-smoothing:antialiased}
@st *,@st *::before,@st *::after{border-radius:0!important}
@a{background:transparent;color:var(--st-ink)}
@a a:focus-visible,@a button:focus-visible,@a summary:focus-visible,@a input:focus-visible{outline:2px solid var(--st-n1);outline-offset:4px}
@a h1,@a h2,@a h3{font-family:var(--nn-disp);font-weight:900;letter-spacing:.02em;text-transform:uppercase;color:var(--st-ink);text-wrap:balance}
@a h1{font-weight:900;font-size:clamp(2.25rem,1rem + 5.4vw,5rem);line-height:1.02;letter-spacing:.04em;color:var(--st-n1);text-shadow:0 0 12px color-mix(in srgb,var(--st-n1) 60%,transparent),0 0 32px color-mix(in srgb,var(--st-n1) 30%,transparent);overflow-wrap:anywhere}
@a h2{font-size:clamp(1.5rem,1rem + 2.6vw,2.75rem);line-height:1.05}
@a h3{font-size:1.25rem;line-height:1.15;letter-spacing:.03em}
@a .lede,@a .sub,@a .cnt{color:var(--st-muted);font-family:var(--nn-sans);font-style:normal;font-size:1.1875rem}
@a .eyb,@a .lbl{color:var(--st-muted);font-family:var(--nn-mono);font-size:.8125rem;font-weight:500;font-style:normal;letter-spacing:.06em;text-transform:uppercase}
@a .price,@a .num{font-family:var(--nn-mono);font-weight:700;font-variant-numeric:tabular-nums}
@a a{color:inherit}
@a .nn-hud{display:inline-flex;align-items:stretch;margin:0 0 1.25rem;border:1px solid var(--st-n1);color:var(--st-ink);font:500 .8125rem/1.4 var(--nn-mono);letter-spacing:.06em;text-transform:uppercase;max-width:100%}
@a .nn-hud b{padding:.2rem .6rem;background:var(--st-n1);color:var(--st-bg);font-weight:700}
@a .nn-hud span{padding:.2rem .75rem;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
@a .tb{position:static;display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 2rem;width:calc(100% - 2 * var(--gutter));max-width:72rem;height:auto;min-height:0;margin:0 auto;padding:1.25rem 0;overflow:visible;mask:none;animation:none;border:0;border-bottom:1px solid var(--nn-faint);background:transparent;color:var(--st-ink)}
@a .brand,@a .tb .brand{gap:.6rem;padding:0;background:none;color:var(--st-n1)}
@a .brand i{display:block;flex:none;width:.7rem;height:.7rem;background:var(--st-n1);font-size:0;color:var(--st-bg);clip-path:{{CLIP}};box-shadow:none}
@a .brand span,@a .tb .brand span{font:900 1.125rem/1.2 var(--nn-disp);letter-spacing:.06em;text-transform:uppercase;color:var(--st-n1);text-shadow:var(--nn-glow)}
@a .tb nav{display:flex;flex:0 1 auto;flex-wrap:wrap;gap:.25rem 1.75rem;justify-content:flex-end;margin:0 0 0 auto;min-width:0;overflow:visible;mask:none}
@a .tb nav a{height:auto;padding:.25rem 0;border:0;background:none;color:var(--st-muted);font:500 .8125rem/1.4 var(--nn-mono);letter-spacing:.08em;text-transform:uppercase;text-decoration:none;box-shadow:none}
@a .tb nav a:hover{color:var(--st-ink)}
@a .tb nav a.on{color:var(--st-n1);box-shadow:0 1px 0 var(--st-n1)}
@a .tb nav a.on::before,@a .tb nav a.on::after{display:none}
@a .btn{position:relative;isolation:isolate;display:inline-flex;align-items:center;justify-content:center;height:auto;min-height:0;padding:.95rem 1.75rem;border:0;background:var(--st-n1);color:var(--st-n1);font:900 .9375rem/1.2 var(--nn-disp);letter-spacing:.08em;text-transform:uppercase;box-shadow:none;clip-path:{{CLIP}};white-space:normal;text-align:center;text-shadow:var(--nn-glow);transition:none}
@a .btn::before{content:"";position:absolute;inset:1px;z-index:-1;background:var(--st-bg);clip-path:{{CLIP}}}
@a .btn svg,@a .link svg{display:none}
@a .btn:hover{color:var(--st-on-action);text-shadow:none;filter:none}
@a .btn:hover::before{background:var(--st-n1)}
@a .btn:focus-visible{outline-offset:-6px}
@a .btn.ghost,@a .btn.chip{background:var(--st-n2);color:var(--st-n2);text-shadow:none}
@a .btn.ghost:hover,@a .btn.chip:hover{color:var(--st-bg)}
@a .btn.ghost:hover::before,@a .btn.chip:hover::before{background:var(--st-n2)}
@a .link{color:var(--st-n1);text-decoration:underline;text-underline-offset:.3em}
@a .sq,@a .ctl,@a .tf,@a .inp,@a .qty,@a .lq,@a .nlf,@a .pill span{border:1px solid var(--nn-faint);background:var(--st-surface);color:var(--st-ink);font-family:var(--nn-mono);box-shadow:none}
@a .nn-hero,@a .nn-sp,@a .nn-cd{position:relative;isolation:isolate;display:flex;flex-direction:column;align-items:center;gap:0;padding:4rem 0 13rem;text-align:center;overflow:clip}
@a .nn-hero h1,@a .nn-sp h1,@a .nn-cd h1{max-width:16ch;margin:0}
@a .nn-hero .lede,@a .nn-sp .sub,@a .nn-cd .lede{max-width:34rem;margin:1.25rem auto 0}
@a .nn-hero .btn,@a .nn-go,@a .nn-cd .cd-begin{margin-top:2rem}
@a .nn-floor{position:absolute;left:-30%;right:-30%;bottom:0;z-index:-1;height:16rem;pointer-events:none;background:linear-gradient(var(--nn-grid) 1.5px,transparent 1.5px) 0 0/100% 3.2rem,linear-gradient(90deg,var(--nn-grid) 1.5px,transparent 1.5px) 50% 0/5rem 100%;transform:perspective(13rem) rotateX(58deg);transform-origin:50% 100%;-webkit-mask-image:linear-gradient(transparent,#000 22%);mask-image:linear-gradient(transparent,#000 22%)}
@a .nn-hero::after,@a .nn-sp::after,@a .nn-cd::after{content:"";position:absolute;left:0;right:0;bottom:8rem;z-index:-1;height:2px;background:linear-gradient(90deg,transparent,var(--st-n2),transparent);filter:drop-shadow(0 0 6px var(--st-n2))}
@media (forced-colors:active){@a .btn{border:1px solid ButtonText}}
@media (max-width:48rem){@st .app .nn-hero,@st .app .nn-sp,@st .app .nn-cd{padding:2.5rem 0 8rem}@st .app .nn-floor{height:8rem}@st .app .nn-hero::after,@st .app .nn-sp::after,@st .app .nn-cd::after{bottom:4rem}}
`

const nnLandingCSS = `
@a .lp-mn{padding:0 var(--gutter)}
@a .lp{max-width:72rem}
@a .lp-tb .tbr{display:none}
@a .lp-tb .lp-next{padding:0;min-height:0;border:0;box-shadow:none;background:none;color:var(--st-n1);font:500 .8125rem/1.4 var(--nn-mono);letter-spacing:.08em;text-transform:uppercase;text-decoration:none}
@a .lp>*+*{margin-top:3.5rem}
@a .lp>.nn-hero+*{margin-top:0}
@a .points,@a .plans{gap:1.5rem}
@a .points{filter:drop-shadow(0 0 8px color-mix(in srgb,var(--st-n1) 35%,transparent))}
@a :is(.pt,.plan):nth-child(n){position:relative;isolation:isolate;display:flex;flex-direction:column;gap:.5rem;min-height:0;padding:1.25rem 1.5rem 1.5rem;border:0;background:var(--st-n1);box-shadow:none;clip-path:{{CLIP}};cursor:default}
@a :is(.pt,.plan)::before{content:"";position:absolute;inset:1px;z-index:-1;background:var(--st-surface);clip-path:{{CLIP}}}
@a .pt .idx{order:-1;color:var(--st-n2);font:700 2.25rem/1 var(--nn-mono);letter-spacing:-.02em;text-shadow:none}
@a .pt h3{margin:.5rem 0 0;font-size:1.25rem}
@a .pt p{margin:0;padding:0;color:var(--st-muted);font-size:1rem}
@a .plan h3{color:var(--st-n1)}
@a .plan .price{margin-top:.5rem;color:var(--st-ink);font:700 3rem/1 var(--nn-mono);letter-spacing:-.04em}
@a .plan .per{display:inline;color:var(--st-muted);font:500 .8125rem/1.4 var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@a .plan p{margin:0 0 auto;color:var(--st-muted)}
@a .plan .btn{margin-top:.75rem}
@a .plans .plan:nth-child(2):nth-last-child(2){background:var(--st-n2);filter:drop-shadow(0 0 8px color-mix(in srgb,var(--st-n2) 45%,transparent))}
@a .plans .plan:nth-child(2):nth-last-child(2) h3{color:var(--st-n2)}
@a .lp-head{padding:3rem 0 0}
@a .lp-head h1{max-width:18ch}
@a .lp-head .lede{max-width:34rem;margin-top:1.25rem}
@a .lp-fw{padding:0 var(--gutter)}
@a .lp-foot{max-width:72rem}
@a .lp-end{display:grid;grid-template-columns:minmax(0,1.5fr) minmax(0,1fr);gap:1.5rem;margin-top:4rem;padding-top:2rem;border-top:1px solid var(--nn-faint)}
@a .lp-el,@a .lp-er{display:flex;flex-direction:column;gap:1.5rem}
@a .lp-big{padding:0;border:0;background:none}
@a .lp-big h2{max-width:16ch}
@a .lp-cta{padding:0;border:0;background:none}
@a .lp-cta .lpb{position:relative;isolation:isolate;display:inline-flex;min-height:0;padding:.95rem 1.75rem;border:0;background:var(--st-n1);color:var(--st-n1);font:900 .9375rem/1.2 var(--nn-disp);letter-spacing:.08em;text-transform:uppercase;clip-path:{{CLIP}}}
@a .lp-cta .lpb::before{content:"";position:absolute;inset:1px;z-index:-1;background:var(--st-bg);clip-path:{{CLIP}}}
@a .lp-cta .lpb::after{display:none}
@a .lp-cta .lpb:hover{color:var(--st-on-action)}
@a .lp-cta .lpb:hover::before{background:var(--st-n1)}
@a .lp-cta svg,@a .lp-art,@a .lp-cta .ic{display:none}
@a .lp-links{display:flex;flex-direction:column;gap:.75rem;padding:0;border:0;background:none}
@a .lp-links nav{display:flex;flex-wrap:wrap;gap:.25rem 1.5rem}
@a .lp-links nav a,@a .lp-foot nav a{padding:0;border:0;background:none;color:var(--st-muted);font:500 .8125rem/1.4 var(--nn-mono);letter-spacing:.08em;text-transform:uppercase;text-decoration:none}
@a .lp-links nav a.on,@a .lp-foot nav a.on{color:var(--st-n1)}
@a .lp-foot>.lp-links{margin-top:2rem}
@a .lp-fine{margin:0;padding:1rem 0 2rem;color:var(--st-muted);font:500 .75rem/1.4 var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@container (max-width:50rem){@st .app .lp-end{grid-template-columns:minmax(0,1fr)}}
@media (max-width:48rem){@st .app .lp-tb nav{display:none}@st .app .lp-tb .tbr{display:block;margin-left:auto}}
`

const nnShopCSS = `
@s .ann{min-height:0;padding:.35rem var(--gutter);border-bottom:1px solid var(--nn-faint);background:transparent;color:var(--st-muted);font:500 .75rem/1.5 var(--nn-mono);letter-spacing:.08em;text-align:center;text-transform:uppercase}
@s .ann p{margin:0}
@s .sh{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 2rem;width:calc(100% - 2 * var(--gutter));max-width:72rem;min-height:0;margin:0 auto;padding:1.25rem 0;border:0;border-bottom:1px solid var(--nn-faint);background:transparent;position:static}
@s .bg,@s .sh .srch,@s .sh .ico{display:none}
@s .wm{padding:0;color:var(--st-n1);font:900 1.125rem/1.2 var(--nn-disp);letter-spacing:.06em;text-transform:uppercase;text-align:left;text-shadow:var(--nn-glow)}
@s .sh nav{flex:0 1 auto;margin:0 0 0 auto;padding:0;gap:.25rem 1.75rem;justify-content:flex-end;max-width:none;overflow:visible;mask:none;animation:none}
@s .sh nav a{padding:.25rem 0;color:var(--st-muted);font:500 .8125rem/1.4 var(--nn-mono);letter-spacing:.08em;text-transform:uppercase;text-decoration:none}
@s .sh nav a:hover{color:var(--st-ink)}
@s .sh nav a[aria-current]{color:var(--st-n1);box-shadow:0 1px 0 var(--st-n1)}
@s .tools{margin:0 0 0 auto}
@s .cartl{padding:0;color:var(--st-n1)}
@s .bag b{background:var(--st-n2);color:var(--st-bg);font:700 .75rem var(--nn-mono)}
@s .sx{width:calc(100% - 2 * var(--gutter));max-width:72rem}
@s .nn-sp h1{font-weight:900}
@s .nn-sp{padding:3.5rem 0 12rem}
@s .nn-sp .hd{display:flex;flex-direction:column;align-items:center;max-width:none}
@s .nn-go{display:inline-flex;align-items:center;justify-content:center;padding:.95rem 1.75rem;background:var(--st-n1);color:var(--st-n1);font:900 .9375rem/1.2 var(--nn-disp);letter-spacing:.08em;text-decoration:none;text-transform:uppercase;text-shadow:var(--nn-glow);position:relative;isolation:isolate;clip-path:{{CLIP}}}
@s .nn-go::before{content:"";position:absolute;inset:1px;z-index:-1;background:var(--st-bg);clip-path:{{CLIP}}}
@s a.nn-go:hover{color:var(--st-on-action);text-shadow:none}
@s a.nn-go:hover::before{background:var(--st-n1)}
@s .tbar{min-height:0;margin:0 0 1.5rem;padding:.75rem 0;gap:.5rem 1.5rem;border-block:1px solid var(--nn-faint);color:var(--st-muted)}
@s .tf{padding:.3rem .8rem;font:500 .8125rem/1.4 var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@s .lb,@s .cnt{color:var(--st-muted);font:500 .8125rem/1.4 var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@s .shelf{gap:1.5rem;filter:drop-shadow(0 0 8px color-mix(in srgb,var(--st-n1) 30%,transparent))}
@s .product{position:relative;isolation:isolate;display:flex;flex-direction:column;gap:0;grid-row:auto;justify-self:stretch;width:auto;padding:0 0 1.25rem;border:0;background:var(--st-n1);overflow:visible;box-shadow:none;clip-path:{{CLIP}};text-align:left;cursor:default}
@s .product::before{content:"";position:absolute;inset:1px;z-index:-1;background:var(--st-surface);clip-path:{{CLIP}}}
@s .product>*{align-self:stretch;justify-self:stretch;grid-row:auto}
@s .product>.plate{margin:1px 1px 1rem;aspect-ratio:16/10;border:0;background:linear-gradient(140deg,color-mix(in srgb,var(--st-n1) 28%,var(--st-bg)),color-mix(in srgb,var(--st-n2) 28%,var(--st-bg)));clip-path:{{CLIP}};overflow:hidden}
@s .plate svg{filter:grayscale(1) contrast(1.15);mix-blend-mode:screen;opacity:.5}
@s .product>h3{margin:0 1.25rem;max-width:none;font-size:1.25rem}
@s .product>.t{display:block;margin:.4rem 1.25rem 0;color:var(--st-muted);font-size:1rem}
@s .product>.cost{margin:.75rem 1.25rem 0;color:var(--st-n1);font-size:1.25rem}
@s .product>footer{margin:1rem 1.25rem 0}
@s .product>footer .btn{width:auto;min-height:0;padding:.55rem 1.1rem;font-size:.8125rem}
@s .badge{position:absolute;top:1rem;left:1rem;padding:.1rem .6rem;border:1px solid var(--st-n2);background:var(--st-bg);color:var(--st-n2);font:700 .75rem/1.4 var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@s .cost .price{color:var(--st-n1);font-size:1.25rem}
@s .cost .per,@s .cost .was{color:var(--st-muted);font-size:.8125rem}
@s .qa{display:none}
@s .sf{width:calc(100% - 2 * var(--gutter));max-width:72rem;margin:4rem auto 0;padding:0 0 2rem;border-top:1px solid var(--nn-faint);background:transparent;color:var(--st-ink)}
@s .fg{padding:2rem 0;gap:2rem;border:0}
@s .fh{margin:0 0 .5rem;color:var(--st-n1);font:900 .9375rem/1.4 var(--nn-disp);letter-spacing:.08em;text-transform:uppercase}
@s .fc,@s .fs,@s .fsub{color:var(--st-muted);font-size:1rem}
@s .fc a{color:var(--st-muted)}
@s .fs{border-top:var(--nn-dash);padding-top:1rem;font:500 .75rem/1.4 var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@s .nl,@s .nlf{letter-spacing:0;text-transform:none}
@s .nlf{padding:.6rem .9rem;color:var(--st-muted)}
@s .nlf .go{display:none}
@s .pdx{padding-top:2rem;gap:2rem}
@s .gal{padding:0;border:0;gap:1rem}
@s .gal .plate,@s .gal .plate.pa{border:1px solid var(--st-n1);background:linear-gradient(140deg,color-mix(in srgb,var(--st-n1) 22%,var(--st-bg)),color-mix(in srgb,var(--st-n2) 22%,var(--st-bg)));overflow:hidden}
@s .info{padding:0;gap:1rem;border:0;background:none}
@s .info h1{max-width:none;font-size:clamp(2rem,1rem + 3.4vw,3.5rem)}
@s .info .eyb{color:var(--st-muted)}
@s .pdx .cost{color:var(--st-n1);font-size:1.75rem}
@s .price.big{font-size:2.25rem}
@s .opt .lbl,@s .ql{color:var(--st-muted)}
@s .pill span{min-height:0;padding:.4rem 1rem}
@s .pill:has(input:checked) span{background:var(--st-n1);border-color:var(--st-n1);color:var(--st-bg)}
@s .buyrow{gap:1rem}
@s .btn.now{background:var(--st-n2);color:var(--st-n2)}
@s .btn.now:hover{color:var(--st-bg)}
@s .btn.now:hover::before{background:var(--st-n2)}
@s .accs{border-top:1px solid var(--nn-faint)}
@s .acc{border-color:var(--nn-faint)}
@s .acc summary{font:700 .8125rem/1.4 var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@s .acc p{color:var(--st-muted)}
@s .dv{border-color:var(--nn-faint)}
@s .rel{max-width:none}
@s .rcs{gap:1.5rem}
@s .rc{padding:.75rem;border:1px solid var(--nn-faint);background:var(--st-surface)}
@s .rc h3{margin:.75rem 0 0;font-size:1.0625rem}
@s .cartpg .sp{padding:2rem 0 1rem;display:flex;flex-wrap:wrap;gap:1rem 2rem}
@s .cartpg .sp h1{max-width:none}
@s .cartx{gap:2rem}
@s .lines{display:block;margin:0;padding:0;border:1px solid var(--nn-faint);background:var(--st-surface)}
@s .th{padding:.9rem 1.125rem;border-bottom:1px solid var(--nn-faint);color:var(--st-muted);font:500 .8125rem/1.4 var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@s .line{padding:.9rem 1.125rem;border:0;border-bottom:var(--nn-dash);background:transparent;box-shadow:none}
@s .line:last-child{border-bottom:0}
@s .line .plate{border:1px solid var(--nn-faint);background:var(--st-bg)}
@s .line .rt b{color:var(--st-ink);font:900 1.125rem/1.2 var(--nn-disp);letter-spacing:.03em;text-transform:uppercase}
@s .line .lu,@s .line .lu .price{color:var(--st-muted)}
@s .rm{border:1px solid var(--nn-faint);background:transparent;color:var(--st-ink)}
@s .sumpanel{position:relative;isolation:isolate;width:auto;justify-self:stretch;align-self:start;gap:1rem;padding:1.5rem;border:0;background:var(--st-n1);clip-path:{{CLIP}};text-align:left}
@s .sumpanel::before{content:"";position:absolute;inset:1px;z-index:-1;background:var(--st-surface);clip-path:{{CLIP}}}
@s .sumtot{justify-content:space-between}
@s .sumtot span,@s .sumtot b{color:var(--st-ink);font:900 1.25rem/1.2 var(--nn-disp);letter-spacing:.03em;text-transform:uppercase}
@s .sumpanel .btn{width:100%}
@s .note{color:var(--st-muted);font-size:.9375rem}
@media (max-width:48rem){@st .app.shop[data-flavour] .sh nav{display:none}}
`

const nnCountdownCSS = `
@c{--cd-pad:var(--gutter);background:transparent}
@c .cd-dots{display:none}
@c .cd-ebar{position:static;display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 2rem;width:calc(100% - 2 * var(--cd-pad));max-width:72rem;margin:0 auto;padding:1.25rem 0;border:0;border-bottom:1px solid var(--nn-faint);background:transparent}
@c .cd-mono{gap:.6rem;color:var(--st-n1)}
@c .cd-mono svg{display:none}
@c .cd-mono span{color:var(--st-n1);font:900 1.125rem/1.2 var(--nn-disp);letter-spacing:.06em;text-transform:uppercase;text-shadow:var(--nn-glow)}
@c .cd-elinks{display:flex;flex-wrap:wrap;gap:.25rem 1.75rem;margin-left:auto}
@c .cd-elinks a{padding:.25rem 0;border:0;background:none;color:var(--st-muted);font:500 .8125rem/1.4 var(--nn-mono);letter-spacing:.08em;text-transform:uppercase;box-shadow:none}
@c .cd-elinks a.on,@c .cd-elinks a[aria-current]{color:var(--st-n1);box-shadow:0 1px 0 var(--st-n1)}
@c .cd-ebar .btn{min-height:0;padding:.55rem 1.1rem;font-size:.8125rem}
@c .nn-cd{width:calc(100% - 2 * var(--cd-pad));max-width:72rem;margin:0 auto;padding:3rem 0 12rem}
@c .nn-cd h1.display,@c .nn-cd h1.display.plain,@c .nn-cd h1.display.long{max-width:14ch;margin:0;font-size:clamp(2.25rem,1rem + 5vw,4.75rem);line-height:1.02;letter-spacing:.02em}
@c .nn-cd h1 .nm{display:inline;margin:0;font-size:1em;font-style:normal;letter-spacing:inherit}
@c .nn-cd h1 .nm.j{margin:0 .15em;font-size:.6em;color:var(--st-n2)}
@c .cd-date{margin:1rem 0 0;color:var(--st-ink);font:500 .9375rem/1.5 var(--nn-mono);letter-spacing:.08em;text-transform:uppercase}
@c .cd-date i{display:none}
@c .nn-cd .lede{margin-top:1rem}
@c .clk{width:100%;margin-top:2rem}
@c .when{margin:0 0 .75rem;text-align:center;color:var(--st-muted);font:500 .75rem/1.5 var(--nn-mono);letter-spacing:.06em;font-style:normal;text-transform:uppercase}
@c .clock{display:grid;grid-template-columns:repeat(4,minmax(0,9.5rem));justify-content:center;gap:clamp(.5rem,2vw,1.25rem);max-width:none;padding:0;border:0;background:none;filter:drop-shadow(0 0 8px color-mix(in srgb,var(--st-n1) 35%,transparent))}
@c .clock>div{position:relative;isolation:isolate;display:flex;flex-direction:column;align-items:center;min-width:0;padding:1.25rem .25rem 1rem;background:var(--st-n1);clip-path:{{CLIP}}}
@c .clock>div::before,@c .clock>div+div::before{content:"";position:absolute;inset:1px;width:auto;height:auto;z-index:-1;background:var(--st-surface);clip-path:{{CLIP}};display:block;transform:none}
@c .clock b{color:var(--st-n1);font:700 clamp(1.75rem,1rem + 3vw,3.25rem)/1 var(--nn-mono);letter-spacing:-.02em;font-variant-numeric:tabular-nums}
@c .clock span{margin-top:.5rem;color:var(--st-muted);font:500 .6875rem/1.3 var(--nn-mono);letter-spacing:.1em;text-transform:uppercase}
@c .cd-begin{padding:0;border:0;background:none;color:var(--st-n1);font:700 .8125rem/1.4 var(--nn-mono);letter-spacing:.08em;text-transform:uppercase;text-decoration:underline;text-underline-offset:.3em}
@c .cd-begin svg{display:none}
@c .cd-ch{display:grid;grid-template-columns:minmax(0,15rem) minmax(0,1fr);gap:1.5rem 3rem;width:calc(100% - 2 * var(--cd-pad));max-width:72rem;margin:0 auto;padding:2.5rem 0 0;border:0;border-top:1px solid var(--nn-faint);background:none}
@c .cd-ch.first{padding-top:2rem}
@c .cd-side .lbl{color:var(--st-muted)}
@c .cd-side h2,@c h1.cd-t{font-size:clamp(1.5rem,1rem + 2.6vw,2.75rem)}
@c h1.cd-t{max-width:14ch}
@c .sched{display:block}
@c .sched .row{display:grid;grid-template-columns:5.5rem minmax(0,1fr);gap:.25rem 1.25rem;align-items:baseline;padding:.9rem 0;border:0;border-bottom:var(--nn-dash);background:transparent;cursor:default}
@c .sched .row:first-child{border-top:var(--nn-dash)}
@c .sched .t{color:var(--st-n2);font:700 1rem/1.4 var(--nn-mono);letter-spacing:.04em;text-transform:none}
@c .sched .rt b{color:var(--st-ink);font:900 1.125rem/1.2 var(--nn-disp);letter-spacing:.03em;text-transform:uppercase}
@c .sched .rt small{display:block;color:var(--st-muted);font-size:1rem;font-style:normal}
@c .sched .meta{color:var(--st-muted);font:500 .8125rem/1.4 var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@c .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
@c .cd-sign{display:flex;flex-direction:column;align-items:flex-start;gap:.25rem;width:calc(100% - 2 * var(--cd-pad));max-width:72rem;margin:3rem auto 0;padding:1.25rem 0 0;border:0;border-top:1px solid var(--nn-faint);background:none;text-align:left}
@c .cd-sign svg{display:none}
@c .cd-sign b{color:var(--st-n1);font:900 clamp(1.5rem,1rem + 2vw,2.5rem)/1.1 var(--nn-disp);font-style:normal;letter-spacing:.04em;text-transform:uppercase}
@c .cd-sign span{color:var(--st-muted);font:500 .8125rem/1.4 var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@c .cd-foot{width:calc(100% - 2 * var(--cd-pad));max-width:72rem;margin:2rem auto 0;padding:1rem 0 2rem;border-top:1px solid var(--nn-faint);background:transparent;color:var(--st-muted);font:500 .75rem/1.4 var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@c .cd-choices{gap:1rem}
@c .cd-choice{padding:.9rem 1.125rem;border:1px solid var(--nn-faint);background:var(--st-surface);box-shadow:none;color:var(--st-ink)}
@c .cd-choice b{color:var(--st-ink);font:900 1.0625rem/1.2 var(--nn-disp);letter-spacing:.03em;text-transform:uppercase}
@c .cd-choice span{color:var(--st-muted)}
@c .cd-choice[aria-pressed=true]{border-color:var(--st-n1);box-shadow:inset 0 0 0 1px var(--st-n1)}
@c .fld .lbl{color:var(--st-muted)}
@c .inp{min-height:0;padding:.7rem .9rem;border:1px solid var(--nn-faint);background:var(--st-surface);color:var(--st-ink)}
@c .acts .btn,@c .btn.lg{width:auto;color:var(--st-n1)}
@c .acts .btn:hover,@c .btn.lg:hover{color:var(--st-on-action)}
@container (max-width:50rem){@st .app.cd[data-look] .cd-ch{grid-template-columns:minmax(0,1fr)}@st .app.cd[data-look] .cd-elinks{display:none}@st .app.cd[data-look] .sched .row{grid-template-columns:minmax(0,1fr)}@st .app.cd[data-look] .clock{grid-template-columns:repeat(4,minmax(0,1fr))}@st .app.cd[data-look] .clock span{letter-spacing:.04em;font-size:.625rem}}
`

const nnContentCSS = `
@st .app:has(.bp) .mn,@st .app:has(.pf) .mn{padding:0 var(--gutter)}
@a .sq{width:auto;height:auto;padding:.2rem .6rem;color:var(--st-n1)}
@a .sq svg{width:.875rem;height:.875rem}
@b,@p{max-width:72rem}
@b .nn-bh,@p .nn-pfh{display:flex;flex-direction:column;align-items:flex-start;gap:0;padding:3.5rem 0 2rem}
@b .bh h1{display:block;max-width:16ch;margin:0;font-size:clamp(2.25rem,1rem + 5vw,4.75rem)}
@b .bh .lede{display:block;max-width:34rem;margin:1.25rem 0 0}
@b .nn-bh .acts-row{margin-top:1.5rem}
@b .fr{position:relative;isolation:isolate;display:grid;grid-template-columns:minmax(0,1.2fr) minmax(0,1fr);gap:1.5rem;align-items:center;margin-top:1.5rem;padding:1.25rem;border:0;background:var(--st-n1);box-shadow:none;clip-path:{{CLIP}}}
@b .fr::before{content:"";position:absolute;inset:1px;z-index:-1;background:var(--st-surface);clip-path:{{CLIP}}}
@b .fr .ft{padding:0;border:0;background:none;font-family:var(--nn-sans)}
@b .fr h2{max-width:none;font-size:clamp(1.25rem,.8rem + 1.6vw,1.875rem)}
@b .fr .deck{max-width:none;color:var(--st-muted);font-size:1.0625rem}
@b .pl,@p .pl,@p .tile>svg,@p .hero-plate,@p .pair>svg,@p .pair>.pl{border:1px solid var(--nn-faint);background:linear-gradient(140deg,color-mix(in srgb,var(--st-n1) 22%,var(--st-bg)),color-mix(in srgb,var(--st-n2) 22%,var(--st-bg)))}
@b .pl svg,@b svg.pl,@p .tile>svg,@p .hero-plate svg,@p .pair>svg,@p .pl svg{filter:grayscale(1) contrast(1.15);mix-blend-mode:screen;opacity:.5}
@b .mr{display:flex;align-items:center;gap:.75rem;margin-bottom:.5rem;color:var(--st-n2);font:500 .8125rem/1.4 var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@b .mr .more{display:none}
@b .pg{padding-top:1rem}
@b .cnt2{color:var(--st-muted);font:500 .8125rem var(--nn-mono);letter-spacing:.06em}
@b .idx{margin-top:3rem}
@b .stat{padding-bottom:.75rem;border-bottom:1px solid var(--nn-faint);color:var(--st-muted);font:500 .8125rem/1.4 var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@b .stat b{color:var(--st-n1);font:700 1.5rem var(--nn-mono)}
@b .ctl{min-height:0;padding:.3rem .8rem;font:500 .8125rem var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@b .ctl svg{display:none}
@b .cards{margin-top:1.5rem;gap:1.5rem;filter:drop-shadow(0 0 8px color-mix(in srgb,var(--st-n1) 30%,transparent))}
@b .story{position:relative;isolation:isolate;display:flex;flex-direction:column;padding:0 0 1.25rem;border:0;background:var(--st-n1);box-shadow:none;clip-path:{{CLIP}};cursor:default}
@b .story::before{content:"";position:absolute;inset:1px;z-index:-1;background:var(--st-surface);clip-path:{{CLIP}}}
@b .story .pl,@b .story>svg{order:-1;margin:1px 1px .75rem;border:0}
@b .story .mr{order:0;margin:0 1.25rem}
@b .story :is(h2,h3){order:1;margin:.25rem 1.25rem 0;max-width:none;font-size:1.25rem}
@b .story .deck{order:2;margin:.5rem 1.25rem 0;color:var(--st-muted);font-size:1rem}
@b .bf{margin:3rem 0 0;padding:1rem 0 2rem;border:0;border-top:1px solid var(--nn-faint);background:transparent;color:var(--st-muted);font:500 .75rem/1.4 var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@b .bf>span{color:var(--st-n1)}
@b .bf a{color:var(--st-muted)}
@b .toc{position:static;height:auto;margin:1.5rem 0;padding:.5rem .75rem;border:1px solid var(--nn-faint);background:var(--st-surface);color:var(--st-muted);font:500 .8125rem var(--nn-mono);letter-spacing:.06em;box-shadow:none}
@b .ah{padding:1rem 0 0}
@b .ah h1{max-width:18ch;font-size:clamp(2rem,1rem + 4vw,3.75rem)}
@b .ah .eyb{color:var(--st-muted)}
@b .ar{gap:2rem;padding:0;border:0;background:none}
@b .bdy .copy,@b .copy{padding:0;border:0;background:none;font-family:var(--nn-sans)}
@b .copy p{color:var(--st-ink);font-size:1.125rem;line-height:1.65}
@b .copy h2{margin-top:1.5rem;font-size:1.5rem}
@b .copy .note{color:var(--st-muted);font-style:normal}
@b .copy .eyb{color:var(--st-muted)}
@b .side{font-family:var(--nn-mono);color:var(--st-muted)}
@b .side>div{padding:.5rem 0;border:0;border-bottom:var(--nn-dash);background:none}
@b .side dt{color:var(--st-n1);font:700 .75rem var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@b .side dd{color:var(--st-ink)}
@b .thr{max-width:none;margin-top:1.5rem;border-color:var(--nn-faint)}
@p .pfh h1{max-width:16ch;margin:0;font-size:clamp(2.25rem,1rem + 5vw,4.75rem)}
@p .pfd{display:flex;flex-wrap:wrap;align-items:center;gap:1.25rem 2rem;margin-top:1.25rem}
@p .pfd .cnt{max-width:34rem;margin:0}
@p .work{gap:1.5rem;margin-top:1.5rem;filter:drop-shadow(0 0 8px color-mix(in srgb,var(--st-n1) 30%,transparent))}
@p .tile{position:relative;isolation:isolate;display:flex;flex-direction:column;padding:0 0 1rem;border:0;background:var(--st-n1);box-shadow:none;clip-path:{{CLIP}};transition:none}
@p .tile::before{content:"";position:absolute;inset:1px;z-index:-1;background:var(--st-surface);clip-path:{{CLIP}}}
@p .tile>svg,@p .tile .pl{width:calc(100% - 2px);height:auto;margin:1px;aspect-ratio:16/10;border:0}
@p .tile h2{margin:.75rem 1.25rem 0;font-size:1.25rem}
@p .tile p{margin:.25rem 1.25rem 0;color:var(--st-muted);font-size:1rem}
@p .tile .stamp{align-self:flex-start;margin:.75rem 1.25rem 0;padding:0;border:0;background:none;color:var(--st-n2);font:700 .875rem/1.4 var(--nn-mono);letter-spacing:.06em}
@p .wd{position:static;display:flex;flex-wrap:wrap;align-self:flex-start;gap:.25rem .75rem;margin:2rem 0 0;padding:.5rem .9rem;border:1px solid var(--nn-faint);background:var(--st-surface);color:var(--st-muted);font:500 .8125rem/1.4 var(--nn-mono);letter-spacing:.06em;text-transform:uppercase;transform:none;box-shadow:none}
@p .wd b{color:var(--st-n1)}
@p .wd svg{display:none}
@p .pff{margin:3rem 0 0;padding:1rem 0 2rem;border:0;border-top:1px solid var(--nn-faint);background:transparent;color:var(--st-muted)}
@p .pff .fw{display:none}
@p .pff a,@p .pff .fl span{color:var(--st-muted);font:500 .75rem var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@p .facts{display:grid;grid-template-columns:1fr 1fr;gap:0 2rem;padding:0;border:0;background:none}
@p .facts>div{padding:.6rem 0;border:0;border-bottom:var(--nn-dash);background:none}
@p .facts dt{color:var(--st-muted);font:500 .75rem var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@p .facts dd{color:var(--st-ink);font:900 1.125rem/1.3 var(--nn-disp);letter-spacing:.03em;text-transform:uppercase}
@p .tags li{padding:.1rem .6rem;border:1px solid var(--st-n2);background:transparent;color:var(--st-n2);font:700 .75rem var(--nn-mono);letter-spacing:.06em;text-transform:uppercase}
@p .pair{gap:1.5rem}
@p .dsc .cnt{color:var(--st-muted)}
@container (max-width:48rem){@st .app .bp .fr{grid-template-columns:minmax(0,1fr)}@st .app .pf .facts{grid-template-columns:minmax(0,1fr)}}
`

const nnGameCSS = `
@a .page[data-layout^=game] .ph{padding-bottom:1rem;border-bottom:1px solid var(--nn-faint)}
@a .page[data-layout^=game] .ph h1{font-size:clamp(2rem,1rem + 3.4vw,3.5rem)}
@a .page[data-layout^=game] .ph .eyb{display:block;color:var(--st-muted)}
@a .page[data-layout^=game] .ph .sub{color:var(--st-muted)}
@a .bar{height:.75rem;border:1px solid var(--nn-faint);background:var(--st-surface)}
@a .bar i{background:var(--st-n1)}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-muted)}
@a .gm .board{gap:.5rem}
@a .cell{border:1px solid var(--nn-faint);background:var(--st-surface);box-shadow:none;transition:none}
@a .cell:hover{border-color:var(--st-n1);background:color-mix(in srgb,var(--st-n1) 14%,var(--st-surface))}
@a .cell.lit{background:var(--st-n2);border-color:var(--st-n2)}
@a .hud .row,@a .ctl .rows .row{padding:.6rem 0;border:0;border-bottom:var(--nn-dash);background:none;box-shadow:none}
@a .ctl .rows{display:block;border-top:0}
@a .hud .big{color:var(--st-n1);font:700 2.25rem/1 var(--nn-mono);letter-spacing:-.02em}
@a .rank{color:var(--st-n2);font-weight:700}
@a .gcab{border:1px solid var(--nn-faint);background:var(--st-surface);box-shadow:none}
@a .gbg,@a .ghud,@a .gstage{border-color:var(--nn-faint);background:var(--st-surface)}
@a .gbar{border:1px solid var(--nn-faint);background:var(--st-surface)}
@a .gbar i{background:var(--st-n1)}
@a .gtit h1{font-size:2.5rem}
`

const nnAppCSS = `
@d{--sel:var(--st-n1);--p-t:var(--st-n1);--ok-t:var(--st-n1);--warn-t:var(--st-n2);--bad-t:var(--st-n2);--bad-t2:var(--st-n2);--ground:transparent;--ok-ink:var(--st-n1);--bad-ink:var(--st-n2);--ok:var(--st-n1);--warn:var(--st-n2);--bad:var(--st-n2);--info:var(--st-muted)}
@d,@d .phone,@d .stage{background:transparent}
@d .mn{padding:1.25rem clamp(1rem,3vw,1.75rem) 2rem;background:transparent}
@d .page.ap{max-width:none;gap:1.25rem}
@d .ap .ph{padding:0 0 .75rem;border-bottom:1px solid var(--st-line)}
@d .ap .ph h1{font-size:clamp(1.75rem,1rem + 2.6vw,2.75rem)}
@d .ap .ph .eyb{display:block;color:var(--st-muted);font-size:.9375rem}
@d .ap .ph .sub{color:var(--st-ink);font-size:1rem}
@d .ap .sub b,@d .px-ph .sub b{color:var(--st-n1)}
@d .ap .cph h1{font-size:1.5rem;overflow-wrap:normal}
@d .ap .cph{flex-wrap:wrap;gap:.5rem 1rem}
@d .ap .cph .ph-t{flex:0 1 auto;flex-wrap:wrap;min-width:0;max-width:100%}
@d .ap .compose{min-height:0;padding:.5rem .75rem;border:1px solid var(--st-line);background:var(--st-surface);color:var(--st-muted);box-shadow:none}
@d .ap .compose .ic{color:var(--st-n1)}
@d .ap .compose .btn{min-height:0;padding:.25rem .75rem;font-size:.9375rem}
@d .ap .rows{display:block;padding:0;border:0;background:transparent}
@d .ap .row{padding:.6rem 0;border:0;border-bottom:var(--nn-dash);background:transparent;box-shadow:none;gap:1rem}
@d .ap .row:first-child{border-top:var(--nn-dash)}
@d .ap .row::before{display:none}
@d .ap .rows .row:hover{background:color-mix(in srgb,var(--st-n1) 7%,transparent)}
@d .ap .rt b,@d .ap .tt b{color:var(--st-ink);font:700 1rem/1.35 var(--nn-sans);letter-spacing:0}
@d .ap .rt small{color:var(--st-muted);font-size:.9375rem}
@d .ap .mk{width:1.25rem;height:1.25rem;border:1px solid var(--st-line);background:transparent;color:var(--st-n1)}
@d .ap .s-done .mk{background:var(--st-n1);color:var(--st-surface)}
@d .ap .s-now .mk,@d .ap .s-active .mk{border-color:var(--st-n2);color:var(--st-n2)}
@d .ap .s-bad .mk{border-color:var(--st-n2);color:var(--st-n2)}
@d .ap .meta{display:inline-flex;align-items:center;gap:.375rem;margin:0;padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-muted);font:700 .8125rem/1.5 var(--nn-sans);text-transform:uppercase}
@d .ap .s-done .meta{border-color:var(--st-n1);color:var(--st-n1)}
@d .ap .s-now .meta,@d .ap .s-active .meta{border-color:var(--st-n2);color:var(--st-n2)}
@d .ap .s-bad .meta{border-color:var(--st-n2);color:var(--st-n2)}
@d .flag{border-color:var(--st-line)}
@d .ap .prog{padding:.75rem 1rem;border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none;color:var(--st-ink)}
@d .ap .prog .seg i{border:1px solid var(--st-line);background:transparent}
@d .ap .prog .seg i.on{background:var(--st-n1)}
@d .bar{height:.875rem;border:1px solid var(--st-line);background:var(--st-surface)}
@d .bar i,@d .mtr .bar i,@d .sum .bar i{background:var(--st-n1)}
@d .bar i.over{background:var(--st-n2)}
@d .bar i.full{background:var(--st-n1)}
@d .bar i.warn{background:var(--st-n2)}
@d .seg i{background:transparent;border:1px solid var(--st-line)}
@d .seg i.on{background:var(--st-n1)}
@d .ap .mrow,@d .ap .grow{padding:.6rem 0}
@d .ap .mrow .amt,@d .ap .grow .of,@d .ap .mrow .of{color:var(--st-ink);font:700 1rem/1.2 var(--nn-sans)}
@d .pill{padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@d .pill.ok{border-color:var(--st-n1);color:var(--st-n1)}
@d .pill.bad{border-color:var(--st-n2);color:var(--st-n2)}
@d .ap .sum{padding:.75rem 1rem;border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none;color:var(--st-ink)}
@d .ap .sum b{color:var(--st-n1);font:700 1.75rem/1.1 var(--nn-sans);letter-spacing:-.03em}
@d .sum .lf{border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@d .sum .lf.bad{border-color:var(--st-n2)}
@d .sum .lf strong,@d .sum .lf span{color:var(--st-ink)}
@a .col{padding:.75rem;border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none}
@a .col h3{color:var(--st-n1);font-size:1rem}
@a .col .n{border:1px solid var(--st-line);background:transparent;color:var(--st-muted)}
@a .col .card{padding:.5rem .75rem;border:1px solid var(--nn-faint);background:var(--st-bg);box-shadow:none}
@a .slot{padding:.25rem .625rem;border:1px solid var(--st-n1);background:transparent;box-shadow:none;color:var(--st-ink)}
@a .slot b{color:var(--st-n1);font:700 1rem/1.25 var(--nn-sans)}
@a .slot.s-now{border-color:var(--st-n2)}
@a .slot.s-bad{border-color:var(--st-n2)}
@a .slot small,@a .slot .meta{color:var(--st-muted)}
@a .matrix{border:1px solid var(--st-line);background:var(--nn-faint);box-shadow:none}
@a .q{background:var(--st-surface)}
@a .q h3{color:var(--st-n1)}
@a .cal{border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none}
@a .hrs span{color:var(--st-muted)}
@a .agenda li{padding:.6rem 0;border:0;border-bottom:var(--nn-dash);background:none;margin:0;box-shadow:none}
@a .agenda time{color:var(--st-n2);font-weight:700}
@a .chip:not(.btn),@a .tl .chip{padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-muted)}
@d .ap .inp{min-height:0;padding:.6rem .75rem;border:1px solid var(--st-line);background:var(--st-surface);color:var(--st-ink);box-shadow:none}
@d .fld .lbl{color:var(--st-ink);font-size:.9375rem}
@d .sw{width:2.5rem;height:1.25rem;border:1px solid var(--st-line);background:var(--st-surface)}
@d .sw::after{background:var(--st-muted)}
@d .sw.on{border-color:var(--st-n1);background:var(--st-surface)}
@d .sw.on::after{background:var(--st-n1)}
@d .ap .prose{color:var(--st-ink)}
@a .band{border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@a .band .n{border:1px solid var(--st-line);background:transparent;color:var(--st-n1)}
@d .tb .ct{margin-left:.5rem;padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-n1)}
@d .tb .ni{color:var(--st-muted)}
@d .tb .rk{border-top:1px solid var(--st-line);color:var(--st-muted)}
@d .tb .rk b{color:var(--st-n1)}
@media (min-width:48rem){
@st .app[data-nav=side]{display:grid;grid-template-columns:15rem minmax(0,1fr)}
@st .app[data-nav=side]>.tb{width:auto;max-width:none;margin:0;padding:.75rem 1rem}
@st .app[data-nav=side] .tb .brand span{font-size:.9375rem;letter-spacing:.02em;overflow-wrap:anywhere}
@st .app[data-nav=side] .tb{position:sticky;top:0;flex-direction:column;align-items:stretch;flex-wrap:nowrap;gap:.75rem;height:auto;min-height:100%;padding:.75rem 1rem;overflow:hidden auto;border:0;border-right:1px solid var(--st-line);background:var(--st-surface)}
@st .app[data-nav=side] .tb nav{flex:1;flex-direction:column;flex-wrap:nowrap;align-items:stretch;gap:.125rem;justify-content:flex-start}
@st .app[data-nav=side] .tb nav a{display:flex;align-items:center;justify-content:space-between;gap:.5rem;height:auto;padding:.3rem .5rem;font-size:.9375rem;text-align:left}
@st .app[data-nav=side] .tb nav a.on{background:color-mix(in srgb,var(--st-n1) 12%,transparent);color:var(--st-n1)}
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
@d .rg .tr{stroke:var(--nn-faint)}
@d .rg .vl{stroke:var(--st-n1)}
@d .dock{background:linear-gradient(transparent,var(--st-bg) 65%);padding-top:1.5rem}
@d .tabbar{padding:0;border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none;gap:0}
@d .tabbar a{height:2.75rem;color:var(--st-muted);font:400 .875rem var(--nn-sans)}
@d .tabbar a.on{background:color-mix(in srgb,var(--st-n1) 12%,transparent);color:var(--st-n1);box-shadow:none}
@d .fab{width:3.25rem;height:3.25rem;border:1px solid var(--st-n2);background:var(--st-surface);color:var(--st-n2);box-shadow:none}
@d .wk li,@d .gc{border:1px solid var(--st-line);background:transparent;box-shadow:none}
@d .gk{color:var(--st-muted)}
@d .gi{background:transparent;color:var(--st-n1)}
@d .gx{background:var(--st-n2)}
@a .page[data-layout^=game] .ph{padding-bottom:.75rem;border-bottom:1px solid var(--st-line)}
@a .page[data-layout^=game] .ph h1{font-size:clamp(1.75rem,1rem + 2.6vw,2.75rem)}
@a .page[data-layout^=game] .ph .eyb{display:block;color:var(--st-muted)}
@a .page[data-layout^=game] .ph .sub{color:var(--st-ink)}
@a .bar{height:1rem;border:1px solid var(--st-line);background:var(--st-surface)}
@a .bar i{background:var(--st-n1)}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-muted)}
@a .gm .board{gap:.5rem}
@a .cell{border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none;transition:none}
@a .cell:hover{border-color:var(--st-n1)}
@a .cell.lit{background:var(--st-n1);border-color:var(--st-n1)}
@a .hud .row,@a .ctl .rows .row{padding:.5rem 0;border:0;border-bottom:var(--nn-dash);background:none;box-shadow:none}
@a .ctl .rows{display:block;border-top:0}
@a .hud .big{color:var(--st-n1);font:700 2rem/1 var(--nn-sans);letter-spacing:-.03em}
@a .rank{color:var(--st-n2);font-weight:700}
@a .gcab{border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none}
@a .gbg,@a .ghud,@a .gstage{border-color:var(--st-line);background:var(--st-surface)}
@a .gbar{border:1px solid var(--st-line);background:var(--st-surface)}
@a .gbar i{background:var(--st-n1)}
@a .gtit h1{font-size:2.25rem}
@x{--px-page:var(--st-bg);--px-card:var(--st-surface);--px-hov:color-mix(in srgb,var(--st-n1) 8%,transparent);--px-sel:var(--st-n1);--px-line:var(--st-line);--px-line2:var(--nn-faint);--px-chrome:var(--st-bg);--ok-t:var(--st-n1);--warn-t:var(--st-n2);--bad-t:var(--st-n2);--inf-t:var(--st-muted);--ok-x:var(--st-n1);--warn-x:var(--st-n2);--bad-x:var(--st-n2);--inf-x:var(--st-muted);--ok:var(--st-n1);--warn:var(--st-n2);--bad:var(--st-n2);--info:var(--st-muted);background:transparent}
@x .px-top{min-height:0;padding:.25rem clamp(1rem,3vw,1.75rem);border-bottom:1px solid var(--st-line);background:transparent}
@x .px-crumb{color:var(--st-muted);font-weight:400}
@x .btn{min-height:0;padding:.25rem .875rem}
@x .px-side{border-right:1px solid var(--st-line);background:var(--st-surface)}
@x .px-side nav a{justify-content:flex-start;gap:.5rem;text-align:left}
@x .px-side nav a.on{background:color-mix(in srgb,var(--st-n1) 12%,transparent);color:var(--st-n1)}
@x .px-side .ct{margin-left:auto;padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-n1)}
@x .px-team,@x .px-foot{color:var(--st-muted)}
@x .px-find{min-height:0;border:1px solid var(--st-line);background:var(--st-surface);color:var(--st-muted);box-shadow:none}
@x kbd,@x .px-find kbd{border:1px solid var(--st-line);background:transparent;color:var(--st-muted)}
@x .rk{margin-top:.5rem;padding:.5rem .75rem;border:1px solid var(--st-line);background:transparent;box-shadow:none;color:var(--st-ink)}
@x .px-ph h1{font-size:clamp(1.75rem,1rem + 2.6vw,2.75rem)}
@x .px-ph .sub,@x .px-uh,@x .px-c small,@x .px-c-v span{color:var(--st-muted)}
@x .px-chip{height:auto;padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@x .px-card,@x .px-c{border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none}
@x .px-c b,@x .px-sec>h2{color:var(--st-n1);font:700 1.0625rem/1.3 var(--nn-sans)}
@x .px-ib,@x .px-btn,@x .px-search,@x .px-seg{border:1px solid var(--st-line);background:transparent;color:var(--st-ink);box-shadow:none}
@x .px-seg button.on{background:var(--st-n1);color:var(--st-surface)}
@x .px-tile,@x .px-av{border:1px solid var(--st-line);background:transparent;color:var(--st-n1)}
@x .pxp{min-height:0;padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@x .pxp.ok{border-color:var(--st-n1);color:var(--st-n1)}
@x .pxp.warn{border-color:var(--st-n2);color:var(--st-n2)}
@x .pxp.bad{border-color:var(--st-n2);color:var(--st-n2)}
@x .pxp.info{color:var(--st-muted)}
@x .pxp i,@x .pxs i{background:currentColor}
@x .px-c-v strong,@x .px-kpi strong{color:var(--st-n1);font-family:var(--nn-sans);font-weight:700}
@x .px-kpi{border-bottom:1px solid var(--st-line)}
@x .px-kpi>div{border-right:1px solid var(--st-line)}
@x .px-kpi .lbl{color:var(--st-muted)}
@x .pxr .t{stroke:var(--nn-faint)}
@x .pxr .v{stroke:var(--st-n1)}
@x .px-c .bar{height:.75rem;border:1px solid var(--st-line);background:var(--st-surface)}
@x .px-c .bar i{background:var(--st-n1)}
@x .px-c .bar i.full{background:var(--st-n1)}
@x .px-c .bar i.over{background:var(--st-n2)}
@x .px-plot .g{stroke:var(--nn-faint);opacity:1}
@x .px-plot .ln{stroke:var(--st-n1);stroke-width:2}
@x .px-plot .lim{stroke:var(--st-n2)}
@x .px-plot .s0{stop-color:var(--st-n1);stop-opacity:.25}
@x .px-plot .s1{stop-color:var(--st-n1);stop-opacity:0}
@x .px-plot circle{fill:var(--st-surface);stroke:var(--st-n1)}
@x .px-yl span{color:var(--st-muted)}
@x .n{padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-n1)}
@x .px-col{border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none}
@x .px-uh{border-bottom:1px solid var(--st-line)}
@x .px-al{color:var(--st-ink)}
@x .px-main{padding-inline:clamp(1rem,3vw,1.75rem)}`
