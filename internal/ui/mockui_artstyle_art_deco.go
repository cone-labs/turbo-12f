package ui

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Art Deco, drawn after design/mock-references/art-styles.md section 4.9 and its proof page deco.html: warm black and gold only, one centred
// axis of symmetry, a sunburst rising behind an arch fan, a foil headline in wide-tracked serif capitals, a double-line divider with a
// diamond, notched double-bordered panels, arch windows, a stepped ziggurat tier. Radius is zero except the arch.
//
// The project's own colours: the gold takes the project's own gold hue when it has one (a Primary, Secondary or Accent between 28 and 58
// degrees), else the recipe's; the ground is the warm black. Every colour goes through the guards. A light project is refused by the
// validator (the recipe sends a light theme to editorial).

func init() {
	registerStyle(artStyle{
		ID:     "art-deco",
		Tokens: dcTokens,
		CSS:    dcCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   dcLandingHero,
			"shop":      dcShopHero,
			"countdown": dcCountdownHero,
			"blog":      dcBlogHero,
			"portfolio": dcPortfolioHero,
		},
		Allow: map[slopRule]string{
			slopCentred: "centred headings are native to Art Deco: the recipe makes the one style whose every title sits on the axis of symmetry",
			slopCards:   "every panel is a notched double-bordered frame: the style is framed symmetry, and rows stay hairlines",
			slopArrows:  "not the style's: the shop's calm flavour and the blog's paper flavour draw their own chrome (pager, filter chevrons, newsletter go-arrow) that the house look draws as other flavours; the style hides what it can and adds no arrow of its own",
			slopTilt:    "not the style's: the product drawings and plate art carry rotated shapes in the template's own inline SVG; the style's ornaments are clip-path diamonds and turn nothing",
		},
	})
}

var dcScopes = map[string]string{
	"a": "@st .app",
	"s": "@st .app.shop[data-flavour]",
	"c": "@st .app.cd[data-look]",
	"b": "@st .app .bp",
	"p": "@st .app .pf",
}

var dcScopeRe = regexp.MustCompile(`@([asbcp])([ {,.:\[])`)

func dcCSS(c *mockCtx) string {
	css := dcBaseCSS + dcLandingCSS + dcShopCSS + dcCountdownCSS + dcContentCSS + dcGameCSS
	r := strings.NewReplacer(
		"{{SERIF}}", fontStacks["serif"], "{{SANS}}", fontStacks["sans"],
		"{{NOTCH}}", "polygon(0 18px,18px 0,calc(100% - 18px) 0,100% 18px,100% 100%,0 100%)",
		"{{NOTCHIN}}", "polygon(0 14px,14px 0,calc(100% - 14px) 0,100% 14px,100% 100%,0 100%)",
		"{{STEP}}", "polygon(0 36px,22px 36px,22px 18px,44px 18px,44px 0,calc(100% - 44px) 0,calc(100% - 44px) 18px,calc(100% - 22px) 18px,calc(100% - 22px) 36px,100% 36px,100% 100%,0 100%)",
		"{{OCT}}", "polygon(10px 0,calc(100% - 10px) 0,100% 10px,100% calc(100% - 10px),calc(100% - 10px) 100%,10px 100%,0 calc(100% - 10px),0 10px)",
		"{{DIAMOND}}", "polygon(50% 0,100% 50%,50% 100%,0 50%)",
		"{{SUN}}", sunburst("color-mix(in srgb,var(--st-gold) 22%,transparent)", 7.5),
	)
	css = r.Replace(css)
	g := dcGlyphs(c.tok.Extra["gold"])
	css = "@st{" + fmt.Sprintf("--dc-g1:%s;--dc-g2:%s;--dc-g3:%s;--dc-g4:%s", g[0], g[1], g[2], g[3]) + "}" + css
	return dcScopeRe.ReplaceAllStringFunc(css, func(m string) string { return dcScopes[m[1:2]] + m[2:] })
}

// dcGlyphs are four gold outline glyphs for the arch windows, as CSS background layers in the rule's own gold.
func dcGlyphs(gold string) [4]string {
	g := func(inner string) string {
		return dataURI(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 70" fill="none" stroke="` + gold + `" stroke-width="2" stroke-linejoin="round" stroke-linecap="round">` + inner + `</svg>`)
	}
	return [4]string{
		g(`<ellipse cx="50" cy="48" rx="34" ry="20"/><path d="M34 44l12-6M52 40l14-4M42 54l16-5"/>`),
		g(`<path d="M18 62V44a32 26 0 0 1 64 0v18z"/><circle cx="40" cy="46" r="1.8"/><circle cx="52" cy="38" r="1.8"/><circle cx="62" cy="50" r="1.8"/>`),
		g(`<circle cx="36" cy="40" r="14"/><circle cx="64" cy="40" r="14"/><circle cx="50" cy="56" r="14"/>`),
		g(`<path d="M50 10 84 62H16z"/><path d="M50 30 66 54H34z"/>`),
	}
}

// ---------- tokens ----------

// dcTokens is the warm black and the gold. The gold's hue is the project's own when it has one near the recipe's; every gold, the ink
// and the muted tone are fitted to hold their ratio on the ground and on the panel.
func dcTokens(th rolecontext.MockTheme) styleTokens {
	gh := 41.0
	for _, hex := range []string{th.Primary, th.Secondary, th.Accent} {
		if h, s, _ := hslOf(hex); s >= .3 && h*360 >= 28 && h*360 <= 58 {
			gh = h * 360
			break
		}
	}
	hsl := func(h, s, l float64) string { return hexOfHSL(math.Mod(h+360, 360)/360, s, l) }
	t := styleTokens{Bg: hsl(30, .17, .05), Surface: hsl(35, .26, .075)}
	t.Ink = holdOn(hsl(gh+2, .6, .86), 9, t.Bg, t.Surface)
	t.Muted = holdOn(hsl(gh+2, .32, .65), 7, t.Bg, t.Surface)
	t.Line = hsl(gh, .5, .27)
	gold := holdOn(hsl(gh, .55, .54), 6, t.Bg, t.Surface)
	gold2 := holdOn(hsl(gh+1, .7, .72), 9, t.Bg, t.Surface)
	t.Action, t.A1, t.A2, t.A3, t.Link = gold, gold, gold2, t.Ink, gold2
	foil := func(h, s, l float64) string { return holdOn(hsl(h, s, l), 4.5, t.Bg, t.Surface) }
	t.Extra = map[string]string{
		"gold": gold, "gold2": gold2,
		"f1": foil(gh-2, .6, .35), "f2": foil(gh+1, .65, .7), "f3": foil(gh, .5, .5), "f4": foil(gh+2, .7, .79), "f5": foil(gh-1, .55, .4),
		"well": hsl(gh, .3, .045),
	}
	return t.finish()
}

// ---------- heroes ----------

const dcFan = `<svg class="dc-fan" viewBox="0 0 400 120" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true"><path d="M20 118a180 110 0 0 1 360 0"/><path d="M60 118a140 86 0 0 1 280 0"/><path d="M100 118a100 62 0 0 1 200 0"/><path d="M140 118a60 38 0 0 1 120 0"/><g stroke-width="1.2"><path d="M200 118V8M200 118L60 28M200 118L340 28M200 118L26 62M200 118L374 62"/></g><circle cx="200" cy="118" r="7" fill="currentColor"/></svg>`

const dcRule = `<div class="dc-rule" aria-hidden="true"><i></i></div>`

// dcLine is a small tracked line of the project's own words on the axis of the page.
func dcLine(text string) string {
	if text == "" {
		return ""
	}
	return `<p class="dc-line">` + esc(text) + `</p>`
}

func dcLandingHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="lp-hero dc-hero" data-k="hero">` + dcLine(s.Eyebrow) + dcFan)
	fmt.Fprintf(&b, `<h1 class="display">%s</h1>%s%s`, esc(s.Headline), dcRule, pText(s.Tagline, "lede"))
	b.WriteString(c.ctaButton("lg") + `</header>`)
	return b.String()
}

// dcShopHero opens the shelf on the axis: the fan, the headline, the rule and the line, then the link to the cart as a notched outline.
func dcShopHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="sp dc-sp" data-k="header">` + dcFan + `<div class="hd"><div class="ttl">`)
	fmt.Fprintf(&b, `<h1>%s</h1></div>%s`, esc(s.Headline), dcRule)
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="sub">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(`</div>`)
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(c.screenLink("link dc-go", cart, esc(s.Cta)))
		} else {
			fmt.Fprintf(&b, `<span class="link dc-go">%s</span>`, esc(s.Cta))
		}
	}
	b.WriteString(`</header>`)
	return b.String()
}

// dcCountdownHero is the masthead: the event in foil capitals under the fan, the date, and four numerals in four arch windows.
func dcCountdownHero(c *mockCtx) string {
	s := c.scr
	l, t := c.cdLook(), c.countdownTarget()
	h1, ledes := c.cdNames()
	date := t.Format("2 January 2006")
	if place(s.Tagline) {
		date += " · " + s.Tagline
	}
	var b strings.Builder
	b.WriteString(`<header class="cd-mast dc-cd" data-k="hero">` + dcLine(s.Eyebrow) + dcFan + h1 + dcRule + fmt.Sprintf(`<p class="cd-date">%s</p>`, esc(date)))
	for _, lede := range ledes {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(lede))
	}
	b.WriteString(c.cdClock(l, t))
	if len(s.Items) > 0 {
		b.WriteString(`<a class="cd-begin" href="#schedule">Begin</a>`)
	}
	b.WriteString(`</header>`)
	return b.String()
}

// dcBlogHero is the centred masthead: the eyebrow as a tracked line, the headline, the rule, the line, and the house look's one ghost
// action when no featured post carries it.
func dcBlogHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="bh dc-bh" data-k="header">` + dcLine(s.Eyebrow))
	fmt.Fprintf(&b, `<h1>%s</h1>%s`, esc(s.Headline), dcRule)
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(s.Tagline))
	}
	if featured := blogFlavour(c.spec.Mood) == flPaper && len(s.Items) >= 3; !featured && s.Cta != "" {
		fmt.Fprintf(&b, `<div class="acts-row"><button type="button" class="btn ghost chip">%s</button></div>`, esc(s.Cta))
	}
	b.WriteString(`</header>`)
	return b.String()
}

func dcPortfolioHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="pfh dc-pfh" data-k="header">` + dcLine(s.Eyebrow))
	fmt.Fprintf(&b, `<h1 class="display">%s</h1>%s<div class="pfd">`, esc(s.Headline), dcRule)
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="cnt">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(ghostIf(s.Cta) + `</div></header>`)
	return b.String()
}

// ---------- the skin ----------

const dcBaseCSS = `
@st{--font:{{SERIF}};--ui:{{SANS}};--r:0;--r-sm:0;--on-p:var(--st-on-action);--field:var(--st-bg);--glass:transparent;--wide:70rem;--dc-sans:{{SANS}};--dc-foil:linear-gradient(100deg,var(--st-f1),var(--st-f2) 28%,var(--st-f3) 50%,var(--st-f4) 72%,var(--st-f5));color-scheme:dark;background:var(--st-bg);color:var(--st-ink);font:400 1.0625rem/1.65 var(--font);-webkit-font-smoothing:antialiased}
@st *,@st *::before,@st *::after{border-radius:0!important}
@a{background:transparent;color:var(--st-ink)}
@a a:focus-visible,@a button:focus-visible,@a summary:focus-visible,@a input:focus-visible{outline:2px solid var(--st-gold2);outline-offset:4px}
@a h1,@a h2,@a h3{font-family:var(--font);font-weight:400;color:var(--st-gold2);text-wrap:balance;text-transform:uppercase}
@a h1{font-size:clamp(2.25rem,1.2rem + 4vw,4.75rem);line-height:1.05;letter-spacing:.08em;color:var(--st-gold2);background:var(--dc-foil);-webkit-background-clip:text;background-clip:text;-webkit-text-fill-color:transparent;overflow-wrap:anywhere}
@a h2{font-size:clamp(1.5rem,3.4vw,2.25rem);line-height:1.15;letter-spacing:.2em;text-align:center}
@a h3{font-size:1.25rem;letter-spacing:.14em;line-height:1.3}
@a .lede,@a .sub,@a .cnt{color:var(--st-muted);font-family:var(--font);font-style:normal;font-size:1.1875rem;line-height:1.65}
@a .eyb,@a .lbl,@a .dc-line{color:var(--st-muted);font-family:var(--dc-sans);font-size:.8125rem;font-weight:600;font-style:normal;letter-spacing:.28em;text-transform:uppercase}
@a .dc-line{margin:0 0 1.25rem;line-height:1.6}
@a .price,@a .num{font-family:var(--font);font-weight:400;font-variant-numeric:lining-nums tabular-nums}
@a a{color:inherit}
@a .tb{position:static;display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 2rem;width:calc(100% - 2 * var(--gutter));max-width:70rem;height:auto;min-height:0;margin:0 auto;padding:1.5rem 0;overflow:visible;mask:none;animation:none;border:0;border-bottom:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@a .brand,@a .tb .brand{gap:0;padding:0;background:none;color:var(--st-gold2)}
@a .brand i{display:none}
@a .brand span,@a .tb .brand span{font:400 1.25rem/1.2 var(--font);letter-spacing:.32em;text-transform:uppercase;color:var(--st-gold2)}
@a .tb nav{display:flex;flex:0 1 auto;margin:0 0 0 auto;flex-wrap:wrap;gap:.25rem 2rem;justify-content:flex-end;min-width:0;overflow:visible;mask:none}
@a .tb nav a{height:auto;padding:.25rem 0;border:0;background:none;color:var(--st-muted);font:600 .8125rem/1.4 var(--dc-sans);letter-spacing:.28em;text-transform:uppercase;text-decoration:none;box-shadow:none}
@a .tb nav a:hover{color:var(--st-gold2)}
@a .tb nav a.on{color:var(--st-gold2);box-shadow:0 1px 0 var(--st-gold)}
@a .tb nav a.on::before,@a .tb nav a.on::after{display:none}
@a .btn{display:inline-flex;align-items:center;justify-content:center;position:relative;height:auto;min-height:0;padding:1rem 2.25rem;border:1px solid var(--st-gold);background:transparent;color:var(--st-gold2);font:600 .875rem/1.3 var(--dc-sans);letter-spacing:.26em;text-transform:uppercase;box-shadow:none;clip-path:{{OCT}};transition:background-color .2s,color .2s;white-space:normal;text-align:center}
@a .btn svg,@a .link svg{display:none}
@a .btn:hover{background:var(--st-gold);color:var(--st-on-action);filter:none}
@a .btn:focus-visible{outline-offset:-6px}
@a .btn.ghost,@a .btn.chip{border-color:var(--st-line);color:var(--st-gold2)}
@a .btn.ghost:hover,@a .btn.chip:hover{background:var(--st-gold);border-color:var(--st-gold);color:var(--st-on-action)}
@a .link{color:var(--st-gold2);text-decoration:underline;text-decoration-color:var(--st-line);text-underline-offset:.3em}
@a .link:hover{text-decoration-color:var(--st-gold)}
@a .sq,@a .ctl,@a .tf,@a .inp,@a .qty,@a .lq,@a .nlf,@a .pill span{border:1px solid var(--st-line);background:var(--st-well);color:var(--st-ink);font-family:var(--dc-sans);box-shadow:none}
@a .dc-fan{display:block;width:min(26rem,70vw);margin:0 auto 1.75rem;color:var(--st-gold)}
@a .dc-rule{display:flex;align-items:center;justify-content:center;gap:1rem;width:100%;max-width:28rem;margin:1.75rem auto;color:var(--st-gold)}
@a .dc-rule::before,@a .dc-rule::after{content:"";flex:1;height:3px;border-block:1px solid var(--st-gold)}
@a .dc-rule i{flex:none;width:.85rem;height:.85rem;background:var(--st-gold);clip-path:{{DIAMOND}}}
@a .dc-hero,@a .dc-sp,@a .dc-cd,@a .dc-bh,@a .dc-pfh{position:relative;isolation:isolate;display:flex;flex-direction:column;align-items:center;gap:0;text-align:center}
@a .dc-hero::before,@a .dc-sp::before,@a .dc-cd::before,@a .dc-bh::before,@a .dc-pfh::before{content:"";position:absolute;left:50%;top:50%;z-index:-1;width:min(64rem,140vw);aspect-ratio:1;transform:translate(-50%,-50%);pointer-events:none;background:{{SUN}};-webkit-mask-image:radial-gradient(circle at 50% 50%,#000 0,transparent 62%);mask-image:radial-gradient(circle at 50% 50%,#000 0,transparent 62%)}
@a .dc-hero .lede,@a .dc-sp .sub,@a .dc-cd .lede,@a .dc-bh .lede,@a .dc-pfh .cnt{max-width:34rem;margin:0 auto}
@a .dc-hero .btn,@a .dc-bh .btn{margin-top:2.25rem}
@media (prefers-reduced-motion:no-preference){
@st .dc-hero::before,@st .dc-sp::before,@st .dc-cd::before{animation:dc-rise 2.4s ease-out both}
@keyframes dc-rise{from{opacity:0;transform:translate(-50%,-44%)}}
}
@media (forced-colors:active){@a .btn{border:1px solid ButtonText}@a h1{-webkit-text-fill-color:currentColor;background:none}}
`

const dcLandingCSS = `
@a .lp-mn{padding:0}
@a .lp{max-width:70rem}
@a .lp-tb .tbr{display:none}
@a .lp-tb .lp-next{padding:0;min-height:0;border:0;box-shadow:none;background:none;color:var(--st-gold2);font:600 .8125rem/1.4 var(--dc-sans);letter-spacing:.28em;text-transform:uppercase;text-decoration:none}
@a .dc-hero{padding:4.5rem 0 4rem;overflow:clip}
@a .dc-hero h1{max-width:16ch;margin:0}
@a .dc-hero .dc-rule{margin-block:1.75rem}
@a .lp>*+*{margin-top:4.5rem}
@a .lp>.dc-hero+*{margin-top:1rem}
@a .points,@a .plans{gap:2rem}
@a .pt:nth-child(n){position:relative;display:flex;flex-direction:column;align-items:center;gap:.5rem;min-height:0;padding:1.25rem 1.25rem 1.75rem;border:1px solid var(--st-gold);background:var(--st-surface);box-shadow:none;clip-path:{{NOTCH}};text-align:center;cursor:default}
@a .pt::before{content:"";position:absolute;inset:6px;border:1px solid var(--st-line);pointer-events:none;clip-path:{{NOTCHIN}}}
@a .pt .idx{order:-1;display:block;width:70%;height:9rem;margin:1rem auto 1rem;border:1px solid var(--st-gold);border-radius:999px 999px 0 0!important;background-color:var(--st-well);background-repeat:no-repeat;background-position:center 78%;background-size:62% auto;color:var(--st-ink);font-size:1rem;line-height:1;text-indent:-200vw;white-space:nowrap;overflow:hidden}
@a .pt:nth-child(4n+1) .idx{background-image:var(--dc-g1),radial-gradient(circle at 50% 100%,color-mix(in srgb,var(--st-gold) 28%,transparent),transparent 70%)}
@a .pt:nth-child(4n+2) .idx{background-image:var(--dc-g2),radial-gradient(circle at 50% 100%,color-mix(in srgb,var(--st-gold) 28%,transparent),transparent 70%)}
@a .pt:nth-child(4n+3) .idx{background-image:var(--dc-g3),radial-gradient(circle at 50% 100%,color-mix(in srgb,var(--st-gold) 28%,transparent),transparent 70%)}
@a .pt:nth-child(4n+4) .idx{background-image:var(--dc-g4),radial-gradient(circle at 50% 100%,color-mix(in srgb,var(--st-gold) 28%,transparent),transparent 70%)}
@a .pt h3{margin:0;font-size:1.25rem}
@a .pt p{margin:0;padding:0;color:var(--st-muted);font-size:1.0625rem}
@a .plans{align-items:stretch;gap:0}
@a .plan{position:relative;display:flex;flex-direction:column;align-items:center;gap:.5rem;min-height:0;padding:2rem 1.5rem;border:1px solid var(--st-line);background:var(--st-surface);box-shadow:none;text-align:center;cursor:default}
@a .plan:nth-child(n){background:var(--st-surface)}
@a .plan h3{font-size:1.125rem;letter-spacing:.3em}
@a .plan .price{margin:.5rem 0;color:var(--st-ink);font-size:3.75rem;line-height:1;letter-spacing:0}
@a .plan .per{display:inline;color:var(--st-muted);font:600 .75rem/1.4 var(--dc-sans);letter-spacing:.2em;text-transform:uppercase}
@a .plan p{margin:0 0 auto;color:var(--st-muted)}
@a .plan .btn{margin-top:1.25rem}
@a .plans .plan:nth-child(2):nth-last-child(2){padding-top:3.5rem;border-color:var(--st-gold);background:linear-gradient(180deg,var(--st-surface),var(--st-well));clip-path:{{STEP}}}
@a .lp-head{padding:4rem 0 1rem;text-align:center}
@a .lp-head h1{margin:0 auto;max-width:18ch}
@a .lp-head .lede{margin:1.5rem auto 0;max-width:34rem}
@a .lp-fw{padding:0}
@a .lp-foot{max-width:70rem}
@a .lp-end{display:flex;flex-direction:column;align-items:center;gap:2rem;margin-top:3rem;padding-top:3rem;border-top:1px solid var(--st-line);text-align:center}
@a .lp-el,@a .lp-er{display:flex;flex-direction:column;align-items:center;gap:1.75rem}
@a .lp-big{padding:0;border:0;background:none}
@a .lp-big h2{max-width:20ch;font-size:clamp(1.5rem,1rem + 2.4vw,2.75rem)}
@a .lp-big h2::before{content:none}
@a .lp-cta{padding:0;border:0;background:none}
@a .lp-cta .lpb{position:static;display:inline-flex;min-height:0;padding:1rem 2.25rem;border:1px solid var(--st-gold);background:transparent;color:var(--st-gold2);font:600 .875rem/1.3 var(--dc-sans);letter-spacing:.26em;text-transform:uppercase;clip-path:{{OCT}}}
@a .lp-cta .lpb::after{display:none}
@a .lp-cta .lpb:hover{background:var(--st-gold);color:var(--st-on-action)}
@a .lp-cta svg,@a .lp-art,@a .lp-cta .ic{display:none}
@a .lp-links{display:flex;flex-direction:column;align-items:center;gap:.75rem;padding:0;border:0;background:none}
@a .lp-links nav{display:flex;flex-wrap:wrap;justify-content:center;gap:.25rem 2rem}
@a .lp-links nav a,@a .lp-foot nav a{padding:0;border:0;background:none;color:var(--st-muted);font:600 .8125rem/1.4 var(--dc-sans);letter-spacing:.28em;text-transform:uppercase;text-decoration:none}
@a .lp-links nav a.on,@a .lp-foot nav a.on{color:var(--st-gold2)}
@a .lp-foot>.lp-links{margin-top:3rem;padding-top:2rem;border-top:1px solid var(--st-line)}
@a .lp-fine{margin:0;padding:1.25rem 0 2rem;color:var(--st-muted);font:600 .75rem/1.4 var(--dc-sans);letter-spacing:.24em;text-align:center;text-transform:uppercase}
@container (max-width:50rem){@st .app .plans .plan:nth-child(2):nth-last-child(2){order:-1}@st .app .plan{border-top-width:0}}
@media (max-width:48rem){@st .app .lp-tb nav{display:none}@st .app .lp-tb .tbr{display:block;margin-left:auto}@st .app .dc-hero{padding:3rem 0 2.5rem}}
`

const dcShopCSS = `
@s .ann{min-height:0;padding:.5rem var(--gutter);border-bottom:1px solid var(--st-line);background:transparent;color:var(--st-gold2);font:600 .75rem/1.4 var(--dc-sans);letter-spacing:.24em;text-align:center;text-transform:uppercase}
@s .ann p{margin:0}
@s .sh{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 2rem;width:calc(100% - 2 * var(--gutter));max-width:70rem;min-height:0;margin:0 auto;padding:1.5rem 0;border:0;border-bottom:1px solid var(--st-line);background:transparent;position:static}
@s .bg,@s .sh .srch,@s .sh .ico{display:none}
@s .wm{padding:0;color:var(--st-gold2);font:400 1.25rem/1.2 var(--font);letter-spacing:.32em;text-transform:uppercase;text-align:left}
@s .sh nav{flex:0 1 auto;margin:0 0 0 auto;padding:0;gap:.25rem 2rem;justify-content:flex-end;max-width:none;overflow:visible;mask:none;animation:none}
@s .sh nav a{padding:.25rem 0;color:var(--st-muted);font:600 .8125rem/1.4 var(--dc-sans);letter-spacing:.28em;text-transform:uppercase;text-decoration:none}
@s .sh nav a:hover,@s .sh nav a[aria-current]{color:var(--st-gold2);text-decoration:none}
@s .sh nav a[aria-current]{box-shadow:0 1px 0 var(--st-gold)}
@s .tools{margin:0 0 0 auto}
@s .cartl{padding:0;color:var(--st-gold2);font:600 .8125rem/1.4 var(--dc-sans);letter-spacing:.2em;text-decoration:none}
@s .bag b{background:var(--st-gold);color:var(--st-on-action);font-weight:600}
@s .sx{width:calc(100% - 2 * var(--gutter));max-width:70rem}
@s .dc-sp{padding:4rem 0 2rem;overflow:clip}
@s .dc-sp .hd{display:flex;flex-direction:column;align-items:center;max-width:46rem}
@s .dc-sp h1{max-width:16ch;margin:0}
@s .dc-sp .sub{margin-top:0}
@s .dc-go{display:inline-flex;align-items:center;justify-content:center;margin-top:2rem;padding:1rem 2.25rem;border:1px solid var(--st-gold);background:transparent;color:var(--st-gold2);font:600 .875rem/1.3 var(--dc-sans);letter-spacing:.26em;text-decoration:none;text-transform:uppercase;clip-path:{{OCT}}}
@s a.dc-go:hover{background:var(--st-gold);color:var(--st-on-action)}
@s .tbar{min-height:0;margin:1rem 0 2rem;padding:.75rem 0;gap:.5rem 1.5rem;justify-content:center;border-block:1px solid var(--st-line);color:var(--st-muted)}
@s .tf{padding:.35rem .9rem;font:600 .75rem/1.4 var(--dc-sans);letter-spacing:.2em;text-transform:uppercase}
@s .lb,@s .cnt{color:var(--st-muted);font:600 .75rem/1.4 var(--dc-sans);letter-spacing:.2em;text-transform:uppercase}
@s .shelf{gap:2rem}
@s .product{position:relative;display:flex;flex-direction:column;gap:0;grid-row:auto;justify-self:stretch;width:auto;padding:1.25rem 1.25rem 1.75rem;border:1px solid var(--st-gold);background:var(--st-surface);overflow:visible;box-shadow:none;clip-path:{{NOTCH}};text-align:center;cursor:default}
@s .product::before{content:"";position:absolute;inset:6px;border:1px solid var(--st-line);pointer-events:none;clip-path:{{NOTCHIN}}}
@s .product>*{align-self:stretch;justify-self:stretch;grid-row:auto}
@s .product>.plate{align-self:center;width:70%;height:10rem;margin:1rem auto 1.25rem;aspect-ratio:auto;border:1px solid var(--st-gold);border-radius:999px 999px 0 0!important;background:radial-gradient(circle at 50% 100%,color-mix(in srgb,var(--st-gold) 28%,transparent),transparent 70%),var(--st-well);overflow:hidden}
@s .plate svg{filter:grayscale(1) sepia(1) saturate(2.2) brightness(.5) contrast(1.2)}
@s .plate.pa svg{inset:8%;width:84%;height:84%}
@s .product>h3{margin:0;max-width:none;font-size:1.25rem;letter-spacing:.14em}
@s .product>.t{display:block;margin:.5rem 0 0;color:var(--st-muted);font-size:1.0625rem}
@s .product>.cost{margin:1rem 0 0;color:var(--st-gold);font:600 .9375rem/1.4 var(--dc-sans);letter-spacing:.2em}
@s .product>footer{margin:1.25rem 0 0}
@s .product>footer .btn{width:auto;min-height:0;padding:.7rem 1.5rem;font-size:.75rem}
@s .badge{position:absolute;top:1.75rem;left:1.75rem;padding:.15rem .6rem;border:1px solid var(--st-gold);background:var(--st-bg);color:var(--st-gold2);font:600 .6875rem/1.4 var(--dc-sans);letter-spacing:.2em;text-transform:uppercase}
@s .cost .price{color:var(--st-gold);font:600 .9375rem/1.4 var(--dc-sans);letter-spacing:.2em}
@s .cost .per,@s .cost .was{color:var(--st-muted);font-size:.75rem;letter-spacing:.2em}
@s .qa{display:none}
@s .sf{width:calc(100% - 2 * var(--gutter));max-width:70rem;margin:4rem auto 0;padding:0 0 2rem;border-top:1px solid var(--st-line);background:transparent;color:var(--st-ink);text-align:center}
@s .fg{padding:2.5rem 0;gap:2rem;border:0}
@s .fh{margin:0 0 .75rem;color:var(--st-gold2);font:400 1rem/1.4 var(--font);letter-spacing:.2em;text-transform:uppercase}
@s .fc,@s .fs,@s .fsub{color:var(--st-muted);font-size:1rem}
@s .fc a{color:var(--st-muted)}
@s .fs{border-top:1px solid var(--st-line);padding-top:1.25rem;font:600 .75rem/1.4 var(--dc-sans);letter-spacing:.24em;text-transform:uppercase}
@s .nl,@s .nlf{letter-spacing:.1em;text-transform:none}
@s .nlf{padding:.6rem 1rem;color:var(--st-muted)}
@s .nlf .go{display:none}
@s .pdx{padding-top:2.5rem;gap:2.5rem}
@s .gal{padding:0;border:0;gap:1rem}
@s .gal .plate,@s .gal .plate.pa{border:1px solid var(--st-gold);background:radial-gradient(circle at 50% 100%,color-mix(in srgb,var(--st-gold) 22%,transparent),transparent 70%),var(--st-well);overflow:hidden}
@s .gal .main{border-radius:999px 999px 0 0!important}
@s .info{padding:0;gap:1rem;border:0;background:none}
@s .info h1{font-size:clamp(2rem,1rem + 3.4vw,3.5rem)}
@s .info .eyb{color:var(--st-muted)}
@s .pdx .cost{color:var(--st-gold2);font-size:1.75rem}
@s .price.big{font-size:2.5rem}
@s .opt .lbl,@s .ql{color:var(--st-muted)}
@s .pill span{min-height:0;padding:.4rem 1rem}
@s .pill:has(input:checked) span{background:var(--st-gold);border-color:var(--st-gold);color:var(--st-on-action)}
@s .buyrow{gap:1rem}
@s .btn.now{background:var(--st-gold);color:var(--st-on-action)}
@s .btn.now:hover{background:var(--st-gold2)}
@s .accs{border-top:1px solid var(--st-line)}
@s .acc{border-color:var(--st-line)}
@s .acc summary{font:600 .8125rem/1.4 var(--dc-sans);letter-spacing:.2em;text-transform:uppercase}
@s .acc p{color:var(--st-muted)}
@s .dv{border-color:var(--st-line)}
@s .rel{max-width:none}
@s .rcs{gap:1.5rem}
@s .rc{padding:1rem;border:1px solid var(--st-line);background:var(--st-surface);text-align:center}
@s .rc h3{margin:.75rem 0 0;font-size:1.0625rem}
@s .cartpg .sp{padding:2.5rem 0 1rem}
@s .cartx{gap:2rem}
@s .lines{display:block;margin:0;padding:0;border:0}
@s .th{border-bottom:1px solid var(--st-gold);color:var(--st-muted);font:600 .75rem/1.4 var(--dc-sans);letter-spacing:.24em;text-transform:uppercase}
@s .line{padding:1rem 0;border:0;border-bottom:1px solid var(--st-line);background:transparent;box-shadow:none}
@s .line .plate{border:1px solid var(--st-gold);background:var(--st-well)}
@s .line .rt b{color:var(--st-gold2);font:400 1.125rem/1.3 var(--font);letter-spacing:.1em;text-transform:uppercase}
@s .line .lu,@s .line .lu .price{color:var(--st-muted)}
@s .rm{border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@s .sumpanel{position:relative;width:auto;justify-self:stretch;align-self:start;gap:1rem;padding:1.75rem 1.5rem;border:1px solid var(--st-gold);background:var(--st-surface);clip-path:{{NOTCH}};text-align:center}
@s .sumpanel::before{content:"";position:absolute;inset:6px;border:1px solid var(--st-line);pointer-events:none;clip-path:{{NOTCHIN}}}
@s .sumtot{justify-content:space-between}
@s .sumtot span,@s .sumtot b{color:var(--st-gold2);font:400 1.25rem/1.3 var(--font);letter-spacing:.14em;text-transform:uppercase}
@s .sumpanel .btn{width:100%}
@s .note{color:var(--st-muted);font-size:1rem}
@media (max-width:48rem){@st .app.shop[data-flavour] .sh nav{display:none}}
`

const dcCountdownCSS = `
@c{--cd-pad:var(--gutter);background:transparent}
@c .cd-dots{display:none}
@c .cd-ebar{position:static;display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 2rem;width:calc(100% - 2 * var(--cd-pad));max-width:70rem;margin:0 auto;padding:1.5rem 0;border:0;border-bottom:1px solid var(--st-line);background:transparent}
@c .cd-mono{gap:0;color:var(--st-gold2)}
@c .cd-mono svg{display:none}
@c .cd-mono span{color:var(--st-gold2);font:400 1.25rem/1.2 var(--font);letter-spacing:.32em;text-transform:uppercase}
@c .cd-elinks{display:flex;flex-wrap:wrap;gap:.25rem 2rem;margin-left:auto}
@c .cd-elinks a{padding:.25rem 0;border:0;background:none;color:var(--st-muted);font:600 .8125rem/1.4 var(--dc-sans);letter-spacing:.28em;text-transform:uppercase;box-shadow:none}
@c .cd-elinks a.on,@c .cd-elinks a[aria-current]{color:var(--st-gold2);box-shadow:0 1px 0 var(--st-gold)}
@c .cd-ebar .btn{min-height:0;padding:.65rem 1.5rem;font-size:.75rem}
@c .dc-cd{width:calc(100% - 2 * var(--cd-pad));max-width:70rem;margin:0 auto;padding:2.5rem 0 3rem;overflow:clip}
@c .dc-cd .dc-fan{width:min(15rem,60vw);margin-bottom:1rem}
@c .dc-cd .dc-rule{margin-block:1.25rem}
@c .dc-cd h1.display,@c .dc-cd h1.display.plain,@c .dc-cd h1.display.long{max-width:14ch;margin:0;font-size:clamp(2.25rem,1rem + 5vw,5rem);line-height:1.05;letter-spacing:.08em}
@c .dc-cd h1 .nm{display:inline;margin:0;font-size:1em;font-style:normal;letter-spacing:inherit}
@c .dc-cd h1 .nm.j{margin:0 .2em;font-size:.6em;font-style:normal}
@c .cd-date{margin:0;color:var(--st-gold2);font:600 .8125rem/1.6 var(--dc-sans);letter-spacing:.28em;text-transform:uppercase}
@c .cd-date i{display:none}
@c .dc-cd .lede{margin-top:1rem}
@c .clk{width:100%;margin-top:1.5rem}
@c .when{margin:1.5rem 0 0;text-align:center;color:var(--st-muted);font:600 .75rem/1.5 var(--dc-sans);letter-spacing:.2em;font-style:normal;text-transform:uppercase}
@c .clock{display:grid;grid-template-columns:repeat(4,minmax(0,9rem));justify-content:center;gap:clamp(.5rem,2.4vw,1.75rem);max-width:none;padding:0;border:0;background:none}
@c .clock>div{position:relative;display:flex;flex-direction:column;align-items:center;justify-content:flex-end;min-width:0;padding:1.5rem .25rem 1rem;border:1px solid var(--st-gold);border-radius:999px 999px 0 0!important;background:radial-gradient(circle at 50% 100%,color-mix(in srgb,var(--st-gold) 24%,transparent),transparent 70%),var(--st-well)}
@c .clock>div::before{display:none}
@c .clock b{color:var(--st-ink);font:400 clamp(1.75rem,1rem + 3.6vw,3.5rem)/1 var(--font);letter-spacing:0;font-variant-numeric:lining-nums tabular-nums}
@c .clock span{margin-top:.6rem;color:var(--st-gold);font:600 .6875rem/1.3 var(--dc-sans);letter-spacing:.2em;text-transform:uppercase}
@c .cd-begin{margin-top:2rem;padding:.8rem 2rem;border:1px solid var(--st-gold);background:transparent;color:var(--st-gold2);font:600 .8125rem/1.3 var(--dc-sans);letter-spacing:.26em;text-transform:uppercase;text-decoration:none;clip-path:{{OCT}}}
@c .cd-begin:hover{background:var(--st-gold);color:var(--st-on-action)}
@c .cd-begin svg{display:none}
@c .cd-ch{display:grid;grid-template-columns:minmax(0,1fr);gap:1.5rem;width:calc(100% - 2 * var(--cd-pad));max-width:46rem;margin:0 auto;padding:2.5rem 0 0;border:0;background:none;text-align:center}
@c .cd-ch.first{padding-top:3rem}
@c .cd-side{display:flex;flex-direction:column;align-items:center;gap:.5rem}
@c .cd-side .lbl{display:none}
@c .cd-side .lbl:last-child{display:block}
@c .cd-side h2,@c h1.cd-t{font-size:clamp(1.5rem,3.4vw,2.25rem);letter-spacing:.2em}
@c h1.cd-t{max-width:16ch}
@c .cd-side h2::before{content:none}
@c .sched{display:block}
@c .sched .row{display:grid;grid-template-columns:6rem minmax(0,1fr);gap:.25rem 1.5rem;align-items:baseline;padding:.9rem 0;border:0;border-bottom:1px solid var(--st-line);background:transparent;text-align:left;cursor:default}
@c .sched .row:first-child{border-top:1px solid var(--st-gold)}
@c .sched .t{color:var(--st-gold);font:600 .9375rem/1.4 var(--dc-sans);letter-spacing:.2em;text-transform:none}
@c .sched .rt b{color:var(--st-gold2);font:400 1.125rem/1.3 var(--font);letter-spacing:.1em;text-transform:uppercase}
@c .sched .rt small{display:block;color:var(--st-muted);font-size:1.0625rem;font-style:normal}
@c .sched .meta{color:var(--st-muted);font:600 .75rem/1.4 var(--dc-sans);letter-spacing:.2em;text-transform:uppercase}
@c .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
@c .cd-sign{position:relative;display:flex;flex-direction:column;align-items:center;gap:.5rem;width:calc(100% - 2 * var(--cd-pad));max-width:46rem;margin:3.5rem auto 0;padding:2rem 1.5rem;border:1px solid var(--st-gold);background:var(--st-surface);clip-path:{{NOTCH}};text-align:center}
@c .cd-sign svg{display:none}
@c .cd-sign b{color:var(--st-gold2);font:400 clamp(1.5rem,1rem + 2vw,2.25rem)/1.2 var(--font);font-style:normal;letter-spacing:.14em;text-transform:uppercase}
@c .cd-sign span{color:var(--st-muted);font:600 .75rem/1.4 var(--dc-sans);letter-spacing:.24em;text-transform:uppercase}
@c .cd-foot{width:calc(100% - 2 * var(--cd-pad));max-width:70rem;margin:3rem auto 0;padding:1.5rem 0 2rem;border-top:1px solid var(--st-line);background:transparent;color:var(--st-muted);font:600 .75rem/1.4 var(--dc-sans);letter-spacing:.24em;text-transform:uppercase;justify-content:center;gap:2rem}
@c .cd-choices{gap:1rem}
@c .cd-choice{padding:1rem 1.25rem;border:1px solid var(--st-line);background:var(--st-well);box-shadow:none;color:var(--st-ink)}
@c .cd-choice b{color:var(--st-gold2);font:400 1.125rem/1.3 var(--font);letter-spacing:.1em;text-transform:uppercase}
@c .cd-choice span{color:var(--st-muted)}
@c .cd-choice[aria-pressed=true]{border-color:var(--st-gold);box-shadow:inset 0 0 0 1px var(--st-gold)}
@c .fld .lbl{color:var(--st-muted)}
@c .inp{min-height:0;padding:.75rem 1rem;border:1px solid var(--st-line);background:var(--st-well);color:var(--st-ink)}
@c .acts .btn,@c .btn.lg{width:auto;border:1px solid var(--st-gold);background:transparent;color:var(--st-gold2)}
@c .acts .btn:hover,@c .btn.lg:hover{background:var(--st-gold);color:var(--st-on-action)}
@media (max-width:48rem){@st .app.cd[data-look] .cd-elinks{display:none}@st .app.cd[data-look] .clock{grid-template-columns:repeat(4,minmax(0,1fr))}@st .app.cd[data-look] .clock>div{padding:1rem .125rem .75rem}@st .app.cd[data-look] .clock span{letter-spacing:.08em;font-size:.625rem}@st .app.cd[data-look] .sched .row{grid-template-columns:minmax(0,1fr)}}
`

const dcContentCSS = `
@st .app:has(.bp) .mn,@st .app:has(.pf) .mn{padding:0 var(--gutter)}
@a .sq{width:auto;height:auto;padding:.2rem .6rem;color:var(--st-muted)}
@a .sq svg{width:.875rem;height:.875rem}
@b,@p{max-width:70rem}
@b .dc-bh{padding:4rem 0 2rem;overflow:clip}
@b .bh h1{display:block;max-width:18ch;margin:0;font-size:clamp(2.25rem,1rem + 4.8vw,4.75rem);letter-spacing:.08em}
@b .bh .lede{display:block;margin:0 auto;letter-spacing:0}
@b .dc-bh .acts-row{margin-top:2rem;justify-content:center}
@b .fr{position:relative;display:grid;grid-template-columns:minmax(0,1.1fr) minmax(0,1fr);gap:2rem;align-items:center;margin-top:2rem;padding:1.5rem;border:1px solid var(--st-gold);background:var(--st-surface);box-shadow:none;clip-path:{{NOTCH}}}
@b .fr::after{content:"";position:absolute;inset:6px;border:1px solid var(--st-line);pointer-events:none;clip-path:{{NOTCHIN}}}
@b .fr .ft{padding:0;border:0;background:none;font-family:var(--font);text-align:center}
@b .fr h2{max-width:none;font-size:clamp(1.25rem,.8rem + 1.6vw,1.875rem);letter-spacing:.14em}
@b .fr h2::before{content:none}
@b .fr .deck{max-width:none;color:var(--st-muted);font-size:1.0625rem}
@b .pl,@p .pl,@p .tile>svg,@p .hero-plate,@p .pair>svg,@p .pair>.pl{border:1px solid var(--st-gold);background:var(--st-well)}
@b .pl svg,@b svg.pl,@p .tile>svg,@p .hero-plate svg,@p .pair>svg,@p .pl svg{filter:grayscale(1) sepia(1) saturate(2.2) brightness(.5) contrast(1.2)}
@b .mr{display:flex;align-items:center;justify-content:center;gap:.75rem;margin-bottom:.75rem;color:var(--st-gold);font:600 .75rem/1.4 var(--dc-sans);letter-spacing:.24em;text-transform:uppercase}
@b .mr .more{display:none}
@b .pg{padding-top:1rem;justify-content:center}
@b .cnt2{color:var(--st-muted);font:600 .75rem var(--dc-sans);letter-spacing:.2em}
@b .idx{margin-top:3rem}
@b .stat{padding-bottom:.75rem;border-bottom:1px solid var(--st-gold);color:var(--st-muted);font:600 .75rem/1.4 var(--dc-sans);letter-spacing:.24em;text-transform:uppercase}
@b .stat b{color:var(--st-gold2);font:400 1.125rem var(--font);letter-spacing:.1em}
@b .ctl{min-height:0;padding:.35rem .9rem;font:600 .75rem var(--dc-sans);letter-spacing:.2em;text-transform:uppercase}
@b .ctl svg{display:none}
@b .cards{display:block;margin-top:0}
@b .story{display:grid;grid-template-columns:9rem minmax(0,1fr);gap:.25rem 2rem;align-items:baseline;padding:1.25rem 0;border:0;border-bottom:1px solid var(--st-line);background:transparent;box-shadow:none;cursor:default}
@b .story .pl,@b .story>svg{display:none}
@b .story .mr{grid-row:1/3;justify-content:flex-start;margin:0}
@b .story :is(h2,h3){grid-column:2;margin:0;max-width:none;color:var(--st-gold2);font:400 1.375rem/1.3 var(--font);letter-spacing:.1em;text-align:left;text-transform:uppercase}
@b .story h2::before{content:none}
@b .story .deck{grid-column:2;margin:0;color:var(--st-muted);font-size:1.0625rem}
@b .bf{margin:3rem 0 0;padding:1.5rem 0 2rem;border:0;border-top:1px solid var(--st-line);background:transparent;color:var(--st-muted);font:600 .75rem/1.4 var(--dc-sans);letter-spacing:.24em;text-transform:uppercase;justify-content:center;gap:2rem}
@b .bf>span{color:var(--st-gold2)}
@b .bf a{color:var(--st-muted)}
@b .toc{position:static;height:auto;margin:1.5rem 0;padding:.6rem 0;border:0;border-block:1px solid var(--st-line);background:transparent;color:var(--st-muted);font:600 .75rem var(--dc-sans);letter-spacing:.2em;box-shadow:none}
@b .ah{padding:2rem 0 0;align-items:center;text-align:center}
@b .ah h1{max-width:20ch;font-size:clamp(2rem,1rem + 4vw,3.75rem)}
@b .ah .eyb{color:var(--st-muted)}
@b .ar{gap:2rem;padding:0;border:0;background:none}
@b .bdy .copy,@b .copy{max-width:36em;margin-inline:auto;padding:0;border:0;background:none;font-family:var(--font)}
@b .copy p{color:var(--st-ink);font-size:1.1875rem;line-height:1.75}
@b .copy p:first-of-type::first-letter{float:left;margin:.08em .12em 0 0;color:var(--st-gold);font:400 4.25rem/.8 var(--font)}
@b .copy h2{margin-top:2rem;font-size:1.5rem;text-align:left}
@b .copy h2::before{content:none}
@b .copy .note{color:var(--st-muted);font-style:normal}
@b .copy .eyb{color:var(--st-muted)}
@b .side{font-family:var(--font);color:var(--st-muted)}
@b .side>div{padding:.5rem 0;border:0;border-bottom:1px solid var(--st-line);background:none}
@b .side dt{color:var(--st-gold2);font:600 .75rem var(--dc-sans);letter-spacing:.2em;text-transform:uppercase}
@b .side dd{color:var(--st-muted)}
@b .thr{max-width:none;margin-top:2rem;border-color:var(--st-line);justify-content:center}
@p .dc-pfh{padding:4rem 0 2rem;overflow:clip}
@p .pfh h1{max-width:18ch;margin:0;font-size:clamp(2.25rem,1rem + 4.8vw,4.75rem);letter-spacing:.08em}
@p .pfd{display:flex;flex-direction:column;align-items:center;gap:1.5rem;margin-top:0}
@p .pfd .cnt{max-width:34rem;margin:0}
@p .work{gap:2rem;margin-top:2rem}
@p .tile{position:relative;display:flex;flex-direction:column;align-items:center;padding:1.25rem 1.25rem 1.75rem;border:1px solid var(--st-gold);background:var(--st-surface);box-shadow:none;clip-path:{{NOTCH}};text-align:center;transition:none}
@p .tile::before{content:"";position:absolute;inset:6px;border:1px solid var(--st-line);pointer-events:none;clip-path:{{NOTCHIN}}}
@p .tile>svg,@p .tile .pl{width:100%;height:auto;aspect-ratio:16/10}
@p .tile h2{margin:1rem 0 0;font-size:1.25rem;letter-spacing:.14em}
@p .tile h2::before{content:none}
@p .tile p{margin:.5rem 0 0;color:var(--st-muted);font-size:1.0625rem}
@p .tile .stamp{margin:.75rem 0 0;padding:0;border:0;background:none;color:var(--st-gold);font:600 .75rem var(--dc-sans);letter-spacing:.24em}
@p .wd{position:static;display:flex;flex-wrap:wrap;justify-content:center;gap:.25rem .75rem;margin:2.5rem auto 0;padding:.5rem 1.25rem;border:1px solid var(--st-line);background:var(--st-well);color:var(--st-muted);font:600 .75rem/1.4 var(--dc-sans);letter-spacing:.2em;text-transform:uppercase;transform:none;box-shadow:none}
@p .wd b{color:var(--st-gold2)}
@p .wd svg{display:none}
@p .pff{margin:3rem 0 0;padding:1.5rem 0 2rem;border:0;border-top:1px solid var(--st-line);background:transparent;color:var(--st-muted);text-align:center}
@p .pff .fw{display:none}
@p .pff a,@p .pff .fl span{color:var(--st-muted);font:600 .75rem var(--dc-sans);letter-spacing:.24em;text-transform:uppercase}
@p .facts{gap:.5rem 2rem;padding:1.5rem;border:1px solid var(--st-gold);background:var(--st-surface)}
@p .facts>div{padding:.5rem 0;border:0;border-bottom:1px solid var(--st-line);background:none}
@p .facts dt{color:var(--st-muted);font:600 .75rem var(--dc-sans);letter-spacing:.2em;text-transform:uppercase}
@p .facts dd{color:var(--st-gold2);font:400 1.125rem/1.4 var(--font)}
@p .tags li{padding:.1rem .75rem;border:1px solid var(--st-line);background:transparent;color:var(--st-muted);font:600 .6875rem var(--dc-sans);letter-spacing:.2em;text-transform:uppercase}
@p .pair{gap:1.5rem}
@p .dsc .cnt{color:var(--st-muted)}
@p .pfh{display:flex;flex-direction:column;align-items:center;text-align:center}
@p .cs .pfh h1{max-width:20ch}
@p .cs .dsc{text-align:center}
@p .cs .tags{justify-content:center}
@container (max-width:48rem){@st .app .bp .fr{grid-template-columns:minmax(0,1fr)}@st .app .bp .story{grid-template-columns:minmax(0,1fr)}@st .app .bp .story .mr{grid-row:auto}@st .app .bp .story :is(h2,h3),@st .app .bp .story .deck{grid-column:1}}
`

const dcGameCSS = `
@a .page[data-layout^=game] .ph{padding-bottom:1.25rem;border-bottom:1px solid var(--st-gold);text-align:center}
@a .page[data-layout^=game] .ph h1{font-size:clamp(1.75rem,1rem + 3vw,3rem)}
@a .page[data-layout^=game] .ph .eyb{display:block;color:var(--st-muted)}
@a .page[data-layout^=game] .ph .sub{color:var(--st-muted)}
@a .bar{height:.75rem;border:1px solid var(--st-gold);background:var(--st-well)}
@a .bar i{background:var(--st-gold)}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-muted)}
@a .gm .board{gap:.75rem}
@a .cell{border:1px solid var(--st-line);background:var(--st-well);box-shadow:none;transition:none}
@a .cell:hover{border-color:var(--st-gold)}
@a .cell.lit{background:var(--st-gold);border-color:var(--st-gold2)}
@a .hud .row,@a .ctl .rows .row{padding:.6rem 0;border:0;border-bottom:1px solid var(--st-line);background:none;box-shadow:none}
@a .ctl .rows{display:block;border-top:0}
@a .hud .big{color:var(--st-gold2);font:400 2.25rem/1 var(--font);letter-spacing:.04em}
@a .rank{color:var(--st-gold);font-weight:400}
@a .gcab{border:1px solid var(--st-gold);background:var(--st-surface);box-shadow:none}
@a .gbg,@a .ghud,@a .gstage{border-color:var(--st-line);background:var(--st-well)}
@a .gbar{border:1px solid var(--st-gold);background:var(--st-well)}
@a .gbar i{background:var(--st-gold)}
@a .gtit h1{font-size:2.25rem}
`
