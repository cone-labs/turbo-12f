package ui

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Aurora glass: a night sky with soft curtain ribbons, a few saturated spheres, and dark frosted panels that blur what sits behind them.
// The look fails when nothing saturated sits behind the glass, so every page keeps two or three spheres partly behind its panels (the
// page's own ::before and ::after, and a pair inside each hero) and every panel that carries copy uses a tint of .74 or more, which is
// what keeps Muted at 5:1 or better over the brightest sphere body. The proof is ~/.cache/mock-out/styles/aurora.html and the recipe is
// design/mock-references/art-styles.md section 4.5.
//
// How the page is drawn: the body is the sky (a gradient and eight stars), body::before and ::after are two ribbons (stacked rays, masked
// to a band, blurred, blended with screen), and .app::before and ::after are the spheres. Everything with copy on it is a panel of the
// shared glass declaration. Text is never gradient: headings are solid ink.

func init() {
	registerStyle(artStyle{
		ID:     "aurora-glass",
		Tokens: auroraTokens,
		CSS:    auroraCSS,
		Heroes: map[string]func(c *mockCtx) string{
			"landing":   auroraLandingHero,
			"shop":      auroraShopHero,
			"countdown": auroraCountdownHero,
			"blog":      auroraBlogHero,
			"portfolio": auroraPortfolioHero,
		},
		Allow: map[slopRule]string{
			slopGlow:   "the ribbons are blurred bands and the spheres carry a soft shadow: the style is light seen through frosted glass, and each blur has a sphere or ribbon to refract",
			slopCards:  "the panels are the style: frosted glass over saturated spheres. Rows stay hairlines; only things a person acts on or reads as a unit are panels",
			slopTilt:   "not the style's: the shop's product drawings and the blog's and portfolio's plate art carry rotated shapes in the template's own inline SVG; the style's CSS tilts one element, the hero ticket",
			slopArrows: "not the style's: the shop's calm flavour and the blog's paper flavour draw their own chrome (pager, filter chevrons, newsletter go-arrow) that the house look draws as other flavours; no hero, button or link of this style adds an arrow",
		},
	})
}

// ---------- tokens ----------

// auroraHueGap is the distance between two hues on the colour wheel, 0 to 180 degrees.
func auroraHueGap(a, b float64) float64 {
	d := math.Mod(math.Abs(a-b), 360)
	return min(d, 360-d)
}

// auroraHues gives the three lights of the sky: the person's primary, secondary and accent hues, each pushed apart from the ones before
// it when it falls within 50 degrees of them, so a monochrome palette still gets a violet, a teal and a pink to refract. A colour with
// no saturation has no hue of its own and takes the sky's.
func auroraHues(th rolecontext.MockTheme, sky float64) [3]float64 {
	var hues [3]float64
	for i, hex := range []string{th.Primary, th.Secondary, th.Accent} {
		h, s, _ := hslOf(hex)
		hues[i] = h * 360
		if s < .18 {
			hues[i] = sky + float64(i)*120
		}
	}
	spread := [3]float64{0, 140, 250}
	for i := 1; i < 3; i++ {
		clash := false
		for j := range i {
			if auroraHueGap(hues[i], hues[j]) < 50 {
				clash = true
			}
		}
		if clash {
			hues[i] = math.Mod(hues[0]+spread[i], 360)
		}
	}
	return hues
}

func auroraClamp(v, lo, hi float64) float64 { return min(max(v, lo), hi) }

// auroraLuminance is the WCAG relative luminance of a colour, read back from the contrast against black.
func auroraLuminance(hex string) float64 {
	return rolecontext.Contrast(hex, "#000000")*.05 - .05
}

// auroraRibbon is the hue at the lightness where its relative luminance is lum: a ribbon is a light added to the sky, so every hue is
// given the same strength, and a neon green no longer lifts the sky to where muted copy cannot read on it.
func auroraRibbon(h, s, lum float64) string {
	lo, hi := .2, .9
	for range 14 {
		mid := (lo + hi) / 2
		if auroraLuminance(hexOfHSL(math.Mod(h+360, 360)/360, s, mid)) < lum {
			lo = mid
		} else {
			hi = mid
		}
	}
	return hexOfHSL(math.Mod(h+360, 360)/360, s, (lo+hi)/2)
}

// auroraSkyHue is the hue of the night: the deep blue of the recipe, pulled at most 30 degrees toward the project's own background hue,
// so a violet project gets a violet night and a warm one a teal-blue night, never a brown or green sky.
func auroraSkyHue(projectHue float64) float64 {
	const night = 232.0
	d := math.Mod(projectHue-night+540, 360) - 180
	return night + auroraClamp(d, -30, 30)
}

// auroraTokens is the night sky in the project's hue. The sky is the recipe's deep blue at lightness .075, tinted toward the project's
// background; the three lights are the project's colours at lightness .7, raised until the dark label reads on them at 4.5:1, and the
// spheres are the same hues at full body (lightness .58, a pale highlight, a dark limb); ink and muted are near-white fitted to hold
// 7:1 on the sky and on the panel.
func auroraTokens(th rolecontext.MockTheme) styleTokens {
	bh, bs, _ := hslOf(th.Background)
	ph, ps, _ := hslOf(th.Primary)
	proj := bh * 360
	if bs < .25 {
		proj = ph * 360
		if ps < .2 {
			proj = 232
		}
	}
	sky := auroraSkyHue(proj)
	const skySat = .55
	hsl := func(h, s, l float64) string { return hexOfHSL(math.Mod(h+360, 360)/360, s, l) }
	t := styleTokens{
		Bg:      hsl(sky, skySat, .075),
		Surface: hsl(sky, skySat*.9, .13),
	}
	t.Ink = holdOn("#f5f7ff", 7, t.Bg, t.Surface)
	t.Muted = holdOn(mix("#f5f7ff", t.Bg, .14), 7, t.Bg, t.Surface)
	t.Line = mix(t.Surface, "#ffffff", .22)

	hues := auroraHues(th, sky)
	const label = "#0b0b12"
	var lights [3]string
	t.Extra = map[string]string{
		"sky1":  hsl(sky, skySat, .09),
		"sky2":  hsl(sky+4, skySat, .115),
		"sky3":  hsl(sky+8, skySat*.95, .135),
		"glass": hsl(sky, skySat*.9, .095),
		"row":   hsl(sky, skySat, .11),
	}
	for i, hex := range []string{th.Primary, th.Secondary, th.Accent} {
		_, s, _ := hslOf(hex)
		s = auroraClamp(s, .65, .98)
		lights[i] = fill(hsl(hues[i], s, .7), label)
		n := fmt.Sprint(i + 1)
		t.Extra["s"+n] = hsl(hues[i], s*.92, .66)
		t.Extra["s"+n+"hi"] = hsl(hues[i], s, .88)
		t.Extra["s"+n+"lo"] = hsl(hues[i], s*.75, .3)
		t.Extra["rib"+n] = auroraRibbon(hues[i], s, .3)
	}
	t.A1, t.A2, t.A3, t.Action = lights[0], lights[1], lights[2], lights[0]
	return t.finish()
}

// ---------- the project's own words in the hero ----------

type auroraFacts struct {
	Key, Big, Label, Value, Chip string
	Long, Longer                 bool
}

var auroraNumberRe = regexp.MustCompile(`\d[\d:.,]*(?:\s?[\p{L}%]+)?`)

// auroraFactsOf is what the hero's ticket and chip say, taken from the screen: the eyebrow (or the brand) as the ticket's label, the first
// price or time found in the items as its big value (else the first item's title), two more items below the dashed line, and the last
// item as the status chip. Nothing is invented: with no items the ticket shows the brand and the action.
func auroraFactsOf(c *mockCtx) auroraFacts {
	s := c.scr
	f := auroraFacts{Key: s.Eyebrow, Big: c.spec.Brand, Label: s.Cta, Value: s.Headline, Chip: c.spec.Brand}
	if f.Key == "" {
		f.Key = c.spec.Brand
	}
	items := s.Items
	if len(items) > 0 {
		f.Big = items[0].Title
		for _, it := range items {
			if m := strings.TrimSpace(it.Meta); m != "" && utf8.RuneCountInString(m) <= 12 {
				f.Big = m
				break
			}
			if m := auroraNumberRe.FindString(it.Text); m != "" && utf8.RuneCountInString(m) <= 12 {
				f.Big = strings.TrimSpace(m)
				break
			}
		}
		f.Label, f.Value = items[min(1, len(items)-1)].Title, items[min(2, len(items)-1)].Title
		if len(items) == 1 {
			f.Label, f.Value = s.Cta, items[0].Title
		}
		f.Chip = items[len(items)-1].Title
	}
	f.Long = utf8.RuneCountInString(f.Big) > 6
	f.Longer = utf8.RuneCountInString(f.Big) > 12
	return f
}

// auroraTicket is the tilted glass ticket and the status chip. Only the eyebrow stays in the accessibility tree (it is the one line the
// page has nowhere else); the rest repeats the items below it and is hidden from a screen reader.
func auroraTicket(f auroraFacts, eyebrow bool) string {
	long := ""
	if f.Long {
		long = " long"
	}
	if f.Longer {
		long += " longer"
	}
	hide := ` aria-hidden="true"`
	key := hide
	if eyebrow {
		key = ""
	}
	return `<div class="st-ticket"><p class="k"` + key + `>` + esc(f.Key) + `</p><p class="v` + long + `"` + hide + `>` + esc(f.Big) + `</p><div class="line"` + hide + `></div><p class="k"` + hide + `>` + esc(f.Label) + `</p><p class="v2"` + hide + `>` + esc(f.Value) + `</p></div>` +
		`<div class="st-chip"` + hide + `><span class="dot"></span>` + esc(f.Chip) + `</div>`
}

const auroraOrbs = `<i class="st-orb o1"></i><i class="st-orb o2"></i>`

func auroraLandingHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="lp-hero st-hero" data-k="hero"><div class="st-copy">`)
	fmt.Fprintf(&b, `<h1 class="display">%s</h1>%s`, esc(s.Headline), pText(s.Tagline, "lede"))
	b.WriteString(c.ctaButton("lg"))
	b.WriteString(`</div><div class="st-stage"><span aria-hidden="true">` + auroraOrbs + `</span>` + auroraTicket(auroraFactsOf(c), s.Eyebrow != "") + `</div></header>`)
	return b.String()
}

// auroraPill is a small glass chip with a line of the project's own words: what the house look shows as a tiny label above the headline.
func auroraPill(text string) string {
	if text == "" {
		return ""
	}
	return `<p class="st-pill">` + esc(text) + `</p>`
}

// auroraShopHero opens the shelf: the headline and its line on the sky, the one action as a gradient pill (a link to the cart, as in the
// house look but without the arrow), and two spheres behind the product cards that follow.
func auroraShopHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="sp st-sp" data-k="header"><span class="st-orbs" aria-hidden="true">` + auroraOrbs + `</span><div class="hd">`)
	fmt.Fprintf(&b, `<div class="ttl"><h1>%s</h1></div>`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="sub">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(`</div>`)
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(c.screenLink("link st-go", cart, esc(s.Cta)))
		} else {
			fmt.Fprintf(&b, `<span class="link st-go">%s</span>`, esc(s.Cta))
		}
	}
	b.WriteString(`</header>`)
	return b.String()
}

// auroraCountdownHero is the masthead: the headline and the project's lines on the sky, and a glass slab with the four numerals over two
// spheres, the date on a chip at the slab's top. The clock keeps the data attributes the page's script ticks.
func auroraCountdownHero(c *mockCtx) string {
	s := c.scr
	l, t := c.cdLook(), c.countdownTarget()
	h1, ledes := c.cdNames()
	date := t.Format("2 January 2006")
	if place(s.Tagline) {
		date += " · " + s.Tagline
	}
	var b strings.Builder
	b.WriteString(`<header class="cd-mast st-cd" data-k="hero"><div class="st-copy">` + auroraPill(s.Eyebrow) + h1)
	for _, lede := range ledes {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(lede))
	}
	if len(s.Items) > 0 {
		b.WriteString(`<a class="cd-begin st-go" href="#schedule">Begin</a>`)
	}
	b.WriteString(`</div><div class="st-stage"><span aria-hidden="true">` + auroraOrbs + `</span><div class="st-slab"><p class="cd-date st-pill">` + esc(date) + `</p>` + c.cdClock(l, t) + `</div></div></header>`)
	return b.String()
}

// auroraBlogHero is the index opening: the headline and its line, the eyebrow as a glass chip, and the house look's one ghost action when
// no featured post carries it. No tile glyph inside the headline.
func auroraBlogHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="bh st-bh" data-k="header">` + auroraPill(s.Eyebrow))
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

// auroraPortfolioHero is the studio opening: the eyebrow as a chip, the headline large on the left and the line and the one ghost action
// beside it.
func auroraPortfolioHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="pfh st-pfh" data-k="header"><span class="st-orbs" aria-hidden="true">` + auroraOrbs + `</span>` + auroraPill(s.Eyebrow))
	fmt.Fprintf(&b, `<h1 class="display">%s</h1><div class="pfd">`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="cnt">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(ghostIf(s.Cta) + `</div></header>`)
	return b.String()
}

// ---------- CSS ----------

// auroraGlass is the one panel declaration: dark tint, a hairline edge, an inner highlight, and a blur of what sits behind. The tint is
// .74 and never less, because copy sits on it. Where the browser cannot blur, or the person asks for less transparency, the panel is the
// solid surface colour.
const auroraGlass = `background:var(--st-glassbg);border:1px solid var(--st-edge);border-radius:22px;box-shadow:inset 0 1px 0 rgba(255,255,255,.22),0 24px 60px -24px rgba(0,0,0,.6);-webkit-backdrop-filter:blur(22px) saturate(1.35);backdrop-filter:blur(22px) saturate(1.35)`

func auroraCSS(c *mockCtx) string {
	r := strings.NewReplacer("{{GLASS}}", auroraGlass, "{{SANS}}", fontStacks["sans"], "@S", "@st .app.shop", "@C", "@st .app.cd", "@A", "@st .app")
	return r.Replace(auroraBaseCSS + auroraLandingCSS + auroraShopCSS + auroraCountdownCSS + auroraContentCSS + auroraToolsCSS)
}

const auroraBaseCSS = `
@st{--font:{{SANS}};--line:rgba(255,255,255,.14);--st-edge:rgba(255,255,255,.18);--st-glassbg:color-mix(in oklab,var(--st-glass) 74%,transparent);
background:radial-gradient(1.2px 1.2px at 12% 7rem,#fff,transparent),radial-gradient(1px 1px at 28% 3rem,#fff,transparent),radial-gradient(1.4px 1.4px at 44% 9rem,#fff,transparent),radial-gradient(1px 1px at 63% 4rem,#fff,transparent),radial-gradient(1.3px 1.3px at 78% 11rem,#fff,transparent),radial-gradient(1px 1px at 91% 3.5rem,#fff,transparent),radial-gradient(1px 1px at 6% 16rem,#fff,transparent),radial-gradient(1.2px 1.2px at 52% 2rem,#fff,transparent),linear-gradient(180deg,var(--st-sky1) 0%,var(--st-sky2) 38%,var(--st-sky3) 70%,var(--st-bg) 100%);
background-color:var(--st-bg);color:var(--st-ink);font-family:var(--font);font-size:1.0625rem;line-height:1.6;min-height:100vh;position:relative}
@st::before,@st::after{content:"";position:absolute;z-index:-1;left:-10%;right:-10%;height:46rem;pointer-events:none;filter:blur(14px);mix-blend-mode:screen;
background:repeating-linear-gradient(90deg,transparent 0 14px,rgba(255,255,255,.05) 14px 16px,transparent 16px 40px),linear-gradient(180deg,transparent 0,var(--rib) 38%,transparent 100%);
-webkit-mask-image:radial-gradient(ellipse 60% 55% at var(--x) 40%,#000 25%,transparent 72%);mask-image:radial-gradient(ellipse 60% 55% at var(--x) 40%,#000 25%,transparent 72%)}
@st::before{--rib:color-mix(in oklab,var(--st-rib1) 62%,transparent);--x:25%;top:2rem;transform:skewY(5deg);opacity:.8}
@st::after{--rib:color-mix(in oklab,var(--st-rib3) 44%,transparent);--x:50%;top:12rem;transform:skewY(-3deg);opacity:.5}
@st .app{position:relative;isolation:isolate;overflow:clip;background:transparent;color:var(--st-ink)}
@st .app::before,@st .app::after{content:"";position:absolute;z-index:-1;border-radius:50%;pointer-events:none}
@st .app::before{width:22rem;height:22rem;top:16rem;right:-6rem;background:radial-gradient(circle at 32% 30%,var(--st-s1hi),var(--st-s1) 45%,var(--st-s1lo));box-shadow:0 30px 80px -20px color-mix(in oklab,var(--st-a1) 60%,transparent)}
@st .app::after{width:18rem;height:18rem;bottom:8rem;left:-6rem;background:radial-gradient(circle at 32% 30%,var(--st-s2hi),var(--st-s2) 50%,var(--st-s2lo))}
/* The spheres hang off the first group of panels, so they sit behind glass whatever the length of the words above them. A page with no such group (a countdown, an article, the dashboards) keeps its two page-level spheres. */
@A:has(:is(.points,.plans,.shelf,.pdx,.cartx,.cards,.work,.gm))::before,@A:has(:is(.points,.plans,.shelf,.pdx,.cartx,.cards,.work,.gm))::after{display:none}
@A :is(.points,.plans,.shelf,.pdx,.cartx,.cards,.work,.gm){position:relative}
@A :is(.points,.plans,.shelf,.pdx,.cartx,.cards,.work,.gm)::before,@A .cartx::before{top:7rem}
@A :is(.points,.plans,.shelf,.pdx,.cartx,.cards,.work,.gm)::after{content:"";position:absolute;z-index:-1;border-radius:50%;pointer-events:none}
@A :is(.points,.plans,.shelf,.pdx,.cartx,.cards,.work,.gm)::before{width:22rem;height:22rem;right:-9rem;top:1rem;background:radial-gradient(circle at 32% 30%,var(--st-s1hi),var(--st-s1) 45%,var(--st-s1lo));box-shadow:0 30px 80px -20px color-mix(in oklab,var(--st-a1) 60%,transparent)}
@A :is(.points,.plans,.shelf,.pdx,.cartx,.cards,.work,.gm)::after{width:16rem;height:16rem;left:-8rem;top:55%;background:radial-gradient(circle at 32% 30%,var(--st-s2hi),var(--st-s2) 50%,var(--st-s2lo))}
@media (max-width:820px){
@A :is(.points,.plans,.shelf,.pdx,.cartx,.cards,.work,.gm)::before{width:14rem;height:14rem;right:-6rem;top:.5rem}
@A :is(.points,.plans,.shelf,.pdx,.cartx,.cards,.work,.gm)::after{width:11rem;height:11rem;left:-5rem;top:60%}
}
@st h1,@st h2,@st h3{color:var(--st-ink);font-weight:650;letter-spacing:-.035em;text-wrap:balance}
@st h1{font-size:clamp(2.25rem,1.2rem + 4vw,4rem);line-height:1.02;letter-spacing:-.045em}
@st .lede,@st .sub{color:var(--st-muted)}
@st a:focus-visible,@st button:focus-visible{outline:2px solid #fff;outline-offset:4px}
@A .btn,@A .lpb{background:linear-gradient(135deg,var(--st-a1),var(--st-a2));color:var(--st-on-action);border-radius:999px;font-weight:650;box-shadow:0 10px 30px -8px color-mix(in oklab,var(--st-a1) 70%,transparent),inset 0 1px 0 rgba(255,255,255,.5)}
@A .btn:hover,@A .lpb:hover{filter:brightness(1.08)}
@A .btn.lg,@A .lpb{height:3.25rem;min-height:3.25rem;padding:0 1.75rem;font-size:1.0625rem}
@A .st-go{display:inline-flex;align-items:center;justify-content:center;min-height:3.25rem;padding:0 1.75rem;border-radius:999px;background:linear-gradient(135deg,var(--st-a1),var(--st-a2));color:var(--st-on-action);font-size:1.0625rem;font-weight:650;letter-spacing:0;text-transform:none;text-decoration:none;box-shadow:0 10px 30px -8px color-mix(in oklab,var(--st-a1) 70%,transparent),inset 0 1px 0 rgba(255,255,255,.5)}
@A .brand span{font-family:var(--font);font-weight:700;letter-spacing:-.02em}
@A .btn.ghost{background:transparent;color:var(--st-ink);box-shadow:inset 0 0 0 1px var(--st-edge);font-weight:600}
@A .btn.ghost:hover{background:rgba(255,255,255,.08);filter:none}
@A .tb{` + "{{GLASS}}" + `}
@A .st-copy,@A .st-bh,@A .st-sp .hd,@A .pfh,@A .lp-head,@A .ph{position:relative}
@A .st-copy::before,@A .st-bh::before,@A .st-sp .hd::before,@A .pfh::before,@A .lp-head::before,@A .ph::before{content:"";position:absolute;inset:-3rem -4rem;z-index:-1;pointer-events:none;background:radial-gradient(ellipse at 38% 50%,color-mix(in oklab,var(--st-bg) 62%,transparent),transparent 70%)}
@supports not (backdrop-filter:blur(1px)){@st{--st-glassbg:var(--st-surface)}}
@media (prefers-contrast:more){@st{--st-glassbg:var(--st-surface);--st-edge:rgba(255,255,255,.5)}}
@media (prefers-reduced-transparency:reduce){@st{--st-glassbg:var(--st-surface)}@st *{-webkit-backdrop-filter:none!important;backdrop-filter:none!important}}
@media (prefers-reduced-motion:no-preference){
@st::before{animation:st-drift-a 4.5s ease-out both}
@st::after{animation:st-drift-b 4.5s ease-out both}
@keyframes st-drift-a{from{transform:translateX(-4%) skewY(7deg)}}
@keyframes st-drift-b{from{transform:translateX(4%) skewY(-5deg)}}
}
@media (forced-colors:active){
@A .btn,@A .lpb,@A .st-go,@A .lp-next,@A .fab,@A .sp .link{border:1px solid ButtonText}
@A .st-ticket,@A .st-chip,@A .st-pill{border:1px solid CanvasText}
}
}
`

const auroraLandingCSS = `
@A .lp-tb{margin:1.25rem auto 0;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:.625rem .75rem .625rem 1.25rem;min-height:0;border-radius:999px;top:.75rem}
@A .lp-tb .brand i{background:linear-gradient(135deg,var(--st-a1),var(--st-a2));color:var(--st-on-action);border-radius:50%}
@A .lp-tb .brand span{font-size:1.0625rem;font-weight:700;letter-spacing:-.02em}
@A .lp-tb nav a{padding:.5rem .9rem;border-radius:999px;color:var(--st-muted);font-size:.9375rem;font-weight:400}
@A .lp-tb nav a:hover,@st .lp-tb nav a.on{background:rgba(255,255,255,.1);color:var(--st-ink)}
@A .lp-next{min-height:2.5rem;padding:0 1.25rem;border-radius:999px;background:linear-gradient(135deg,var(--st-a1),var(--st-a2));box-shadow:0 10px 30px -8px color-mix(in oklab,var(--st-a1) 70%,transparent),inset 0 1px 0 rgba(255,255,255,.5);color:var(--st-on-action);font-size:.9375rem;font-weight:650}
@A .lp-mn{padding-bottom:var(--sec)}
@A .st-hero{display:grid;grid-template-columns:minmax(0,1.3fr) minmax(0,1fr);gap:2rem;align-items:center;padding:clamp(3.5rem,8vw,6.5rem) 0 0}
@A .st-copy{display:flex;flex-direction:column;align-items:flex-start;gap:1.5rem}
@A .st-copy h1{font-size:clamp(3.25rem,7vw,5.5rem);line-height:.98;font-weight:650}
@A .st-copy .lede{max-width:32rem;color:var(--st-muted);font-size:1.25rem;line-height:1.6}
@A .st-copy .btn{margin-top:.5rem}
@A .st-stage{position:relative;min-height:22rem}
@A .st-orb{position:absolute;z-index:-1;border-radius:50%;pointer-events:none}
@A .st-orb.o1{width:22rem;height:22rem;right:2rem;top:-1rem;background:radial-gradient(circle at 32% 30%,var(--st-s1hi),var(--st-s1) 45%,var(--st-s1lo));box-shadow:0 30px 80px -20px color-mix(in oklab,var(--st-a1) 60%,transparent)}
@A .st-orb.o2{width:16rem;height:16rem;left:0;bottom:-2rem;background:radial-gradient(circle at 32% 30%,var(--st-s3hi),var(--st-s3) 50%,var(--st-s3lo))}
@A .st-ticket{position:absolute;left:12%;top:3.5rem;width:15rem;padding:1.25rem 1.25rem 1.5rem;transform:rotate(-3deg);{{GLASS}}}
@A .st-ticket .k{font-size:.875rem;color:var(--st-muted);line-height:1.4}
@A .st-ticket .v{margin-top:.6rem;font-size:3rem;font-weight:650;letter-spacing:-.04em;line-height:1.05;font-variant-numeric:tabular-nums;overflow-wrap:anywhere}
@A .st-ticket .v.long{font-size:2.25rem;line-height:1.1}
@A .st-ticket .v.longer{font-size:1.75rem;line-height:1.15}
@A .st-ticket .v2{font-weight:600;line-height:1.3}
@A .st-ticket .line{height:1px;margin:.9rem 0;background:repeating-linear-gradient(90deg,rgba(255,255,255,.45) 0 6px,transparent 6px 12px)}
@A .st-chip{position:absolute;right:0;bottom:2.5rem;max-width:80%;display:flex;gap:.6rem;align-items:center;padding:.7rem 1.1rem;border-radius:999px;font-size:.9375rem;font-weight:600;line-height:1.3;{{GLASS}}}
@A .st-chip .dot{flex:none;width:.6rem;height:.6rem;border-radius:50%;background:var(--st-a2);box-shadow:0 0 10px var(--st-a2)}
@A .points .pt,@A .plans .plan,@A .lp-big,@A .lp-links{{{GLASS}}}
@A .points .pt{min-height:0;gap:1rem;padding:1.5rem}
@A .points .pt::before{content:"";width:2.5rem;height:2.5rem;border-radius:50%;background:radial-gradient(circle at 32% 30%,var(--st-s1hi),var(--st-s1) 50%,var(--st-s1lo))}
@A .points .pt:nth-child(3n+2)::before{background:radial-gradient(circle at 32% 30%,var(--st-s2hi),var(--st-s2) 50%,var(--st-s2lo))}
@A .points .pt:nth-child(3n+3)::before{background:radial-gradient(circle at 32% 30%,var(--st-s3hi),var(--st-s3) 50%,var(--st-s3lo))}
@A .points .pt .idx{display:none}
@A .points .pt h3{font-size:1.375rem;font-weight:650;letter-spacing:-.02em}
@A .points .pt p{margin-top:0;padding-top:0;color:var(--st-muted);font-size:1rem}
@A .plans .plan{min-height:0;padding:1.75rem;gap:.5rem}
@A .plans .plan h3{color:var(--st-muted);font-size:1.0625rem;font-weight:600;letter-spacing:0}
@A .plans .plan .price{font-size:3.5rem;font-weight:650;letter-spacing:-.05em;line-height:1}
@A .per{color:var(--st-muted);font-size:1rem}
@A .plans .plan p{color:var(--st-muted);margin-bottom:auto}
@A .plans .plan .btn.ghost{margin-top:1rem;min-height:2.75rem;border-radius:999px;box-shadow:inset 0 0 0 1px var(--st-edge)}
@A .plans .plan:nth-child(2):nth-last-child(2){background:linear-gradient(var(--st-surface),var(--st-surface)) padding-box,linear-gradient(135deg,var(--st-a1),var(--st-a2),var(--st-a3)) border-box;border:1px solid transparent}
@A .plans .plan:nth-child(2):nth-last-child(2) h3{color:var(--st-ink)}
@A .lp-head{padding-top:clamp(3rem,6vw,5rem)}
@A .lp-head h1{font-weight:650;font-size:clamp(2.5rem,1.4rem + 4vw,4.25rem)}
@A .lp-head .lede{font-size:1.25rem}
@A .lp-head .btn{height:3.25rem;padding:0 1.75rem;border-radius:999px;background:linear-gradient(135deg,var(--st-a1),var(--st-a2))}
@A .lp-end{gap:1.25rem}
@A .lp-big{padding:clamp(1.5rem,4vw,2.5rem)}
@A .lp-big h2{font-weight:650;font-size:clamp(2rem,1.2rem + 3.4vw,3.5rem)}
@A .lp-cta{background:transparent;padding:0}
@A .lp-cta .lpb{background:linear-gradient(135deg,var(--st-a1),var(--st-a2));color:var(--st-on-action);position:static;height:3.25rem;padding:0 1.75rem;font-size:1.0625rem;font-weight:650;text-align:center}
@A .lp-cta .lpb::after{display:none}
@A .lp-art{display:none}
@A .lp-links{padding:1.25rem 1.5rem}
@A .lp-links nav a,@st .lp-foot nav a{color:var(--st-muted)}
@A .lp-links nav a.on,@st .lp-foot nav a.on{color:var(--st-ink)}
@A .lp-fine{color:var(--st-muted)}
@A .brand i{background:linear-gradient(135deg,var(--st-a1),var(--st-a2));color:var(--st-on-action)}
@A .lp-foot>.lp-links{border-radius:999px}
@st.t-landing .app::before{top:auto;bottom:14rem;right:-7rem}
@st.t-landing .app::after{top:30rem;bottom:auto;left:-6rem;width:16rem;height:16rem}

@media (max-width:820px){
@A .st-hero{grid-template-columns:minmax(0,1fr)}
@A .st-stage{min-height:18rem}
@A .st-orb.o1{width:14rem;height:14rem}
@A .st-ticket{left:0}
@st .app::before{width:14rem;height:14rem}
@st .app::after{width:12rem;height:12rem}
}
`

const auroraShopCSS = `
@st .app.shop>*{--rule:var(--st-edge);--fm:var(--st-muted);--bn:transparent}
@S .ann{min-height:0;padding:1rem var(--gutter) 0;background:transparent;color:var(--st-muted)}
@S .ann p{padding:.35rem 1rem;border-radius:999px;font-size:.875rem;line-height:1.5;{{GLASS}}}
@S .sh{position:sticky;top:.75rem;z-index:5;display:flex;align-items:center;justify-content:space-between;gap:1rem;margin:1rem auto 0;padding:.625rem .75rem .625rem 1.25rem;min-height:0;border:1px solid var(--st-edge);border-radius:999px;{{GLASS}}}
@S .wm{padding:0;font-size:1.0625rem;font-weight:700;letter-spacing:-.02em;text-transform:none;text-align:left}
@S .sh nav{margin-inline:auto;padding:0;gap:.25rem}
@S .sh nav a{padding:.5rem .9rem;border-radius:999px;color:var(--st-muted);font-size:.9375rem;text-decoration:none;letter-spacing:0;text-transform:none}
@S .sh nav a:hover,@S .sh nav a[aria-current]{background:rgba(255,255,255,.1);color:var(--st-ink);text-decoration:none}
@S .tools{gap:.75rem}
@S .bag b{background:linear-gradient(135deg,var(--st-a1),var(--st-a2));color:var(--st-on-action)}
@S .sx{position:relative}
@S .sp{padding:clamp(3rem,6vw,5rem) 0 2rem;align-items:flex-end;text-align:left}
@S .sp h1{font-size:clamp(2.5rem,1.3rem + 4.4vw,4.5rem);line-height:1;font-weight:650;letter-spacing:-.045em;text-transform:none}
@S .sp .hd{max-width:46rem}
@S .sp .sub{max-width:32rem;margin-top:1rem;color:var(--st-muted);font-size:1.25rem;line-height:1.5}
@S .sp .link{display:inline-flex;align-items:center;justify-content:center;min-height:3.25rem;padding:0 1.75rem;border-radius:999px;background:linear-gradient(135deg,var(--st-a1),var(--st-a2));color:var(--st-on-action);font-size:1.0625rem;font-weight:650;text-decoration:none;box-shadow:0 10px 30px -8px color-mix(in oklab,var(--st-a1) 70%,transparent),inset 0 1px 0 rgba(255,255,255,.5)}
@S .st-orbs,@C .st-orbs{display:contents}
@S .st-orb.o1{width:17rem;height:17rem;right:-3rem;top:-4rem;left:auto;bottom:auto;background:radial-gradient(circle at 32% 30%,var(--st-s3hi),var(--st-s3) 50%,var(--st-s3lo));box-shadow:0 30px 80px -20px color-mix(in oklab,var(--st-a3) 60%,transparent)}
@S .st-orb.o2{width:15rem;height:15rem;left:-5rem;top:34rem;bottom:auto;background:radial-gradient(circle at 32% 30%,var(--st-s2hi),var(--st-s2) 50%,var(--st-s2lo))}
@S .tbar{margin-bottom:1.5rem;min-height:0;gap:.75rem 1.5rem}
@S .tf{padding:.45rem .9rem;border:1px solid var(--st-edge);border-radius:999px;background:var(--st-glassbg);font-size:.9375rem}
@S .lb,@S .cnt{color:var(--st-muted)}
@S .shelf{gap:1.25rem}
@S .product{justify-self:stretch;padding:1.25rem;border:1px solid var(--st-edge);border-radius:22px;overflow:visible;text-align:left;{{GLASS}}}
@S .product>.plate{margin:0;aspect-ratio:16/10;border:1px solid rgba(255,255,255,.14);border-radius:14px;background:linear-gradient(140deg,var(--st-s1),var(--st-s3))}
@S .product:nth-child(3n+2)>.plate{background:linear-gradient(140deg,var(--st-s2),var(--st-s1))}
@S .product:nth-child(3n+3)>.plate{background:linear-gradient(140deg,var(--st-s3),var(--st-s2))}
@S .plate.pa svg{inset:4%;width:92%;height:92%}
@S .product>h3{margin:1rem 0 0;font-size:1.375rem;font-weight:650;letter-spacing:-.02em;text-transform:none;max-width:none}
@S .product>.t{display:block;margin:.35rem 0 0;color:var(--st-muted);font-size:1rem}
@S .product>.cost{margin:.75rem 0 0;font-size:1.0625rem;font-weight:650;font-variant-numeric:tabular-nums}
@S .product>footer{margin:1rem 0 0}
@S .product>footer .btn{width:auto;min-height:2.75rem;padding:0 1.5rem;border-radius:999px;letter-spacing:0;text-transform:none}
@S .badge{background:linear-gradient(135deg,var(--st-a3),var(--st-a1));color:var(--st-on-a3);border-radius:999px}
@S .qa{background:var(--st-glassbg);color:var(--st-ink);box-shadow:0 0 0 1px var(--st-edge)}
@S .pdx{gap:2rem;align-items:start;border:0;grid-template-columns:minmax(0,1.1fr) minmax(0,1fr);padding-top:2rem}
@S .gal{padding:0;border:0;gap:.75rem}
@S .gal .plate.pa{border:1px solid rgba(255,255,255,.14);border-radius:14px;background:linear-gradient(140deg,var(--st-s1),var(--st-s3))}
@S .gal .main{border-radius:22px;aspect-ratio:4/3}
@S .info{padding:2rem;border:1px solid var(--st-edge);border-radius:22px;gap:1rem;{{GLASS}}}
@S .info h1{font-size:clamp(2rem,1.2rem + 3vw,3.25rem);font-weight:650;letter-spacing:-.04em;line-height:1.02;text-transform:none}
@S .info .eyb{font-size:.875rem;letter-spacing:0;text-transform:none;color:var(--st-muted)}
@S .pdx .cost{font-size:1.75rem;font-weight:650;font-variant-numeric:tabular-nums}
@S .pill span{border-color:var(--st-edge);border-radius:999px;color:var(--st-ink)}
@S .pill:has(input:checked) span{border-color:transparent;background:linear-gradient(135deg,var(--st-a1),var(--st-a2));color:var(--st-on-action)}
@S .qty,@S .lq{border-color:var(--st-edge);border-radius:999px;background:transparent}
@S .buyrow .btn{border-radius:999px;min-height:3.25rem}
@S .btn.now{background:linear-gradient(135deg,var(--st-a1),var(--st-a2));color:var(--st-on-action);font-weight:650}
@S .dv,@S .accs,@S .acc{border-color:var(--st-edge)}
@S .acc p{color:var(--st-muted)}
@S .cartx{gap:1.5rem}
@S .lines{border-top:0;padding:0 1.5rem;border:1px solid var(--st-edge);border-radius:22px;{{GLASS}}}
@S .th{border-bottom-color:var(--st-edge);color:var(--st-muted);letter-spacing:0;text-transform:none;font-size:.875rem}
@S .line{border-color:var(--st-edge)}
@S .line:last-child{border-bottom:0}
@S .line .plate{border-radius:12px;background:linear-gradient(140deg,var(--st-s1),var(--st-s3))}
@S .sumpanel{position:static;align-self:start;justify-self:stretch;width:auto;padding:1.5rem;border:1px solid var(--st-edge);border-radius:22px;text-align:left;{{GLASS}}}
@S .sumtot{justify-content:space-between}
@S .sumtot span,@S .sumtot b{font-size:1.25rem;font-weight:650}
@S .sumpanel .btn{border-radius:999px;font-weight:650}
@S .note{color:var(--st-muted)}
@S .rel h2{font-weight:650;letter-spacing:-.03em;text-transform:none}
@S .rc .plate{border-radius:14px;background:linear-gradient(140deg,var(--st-s2),var(--st-s1))}
@S .sf{width:calc(100% - 2*var(--gutter));max-width:75rem;margin:4rem auto 0;padding:0 0 2rem;background:transparent;color:var(--st-ink)}
@S .fg{border-top:1px solid var(--st-edge);padding:2rem 0;gap:2rem}
@S .fh{font-size:1rem;font-weight:650;letter-spacing:0;text-transform:none}
@S .fc,@S .fs,@S .fsub{color:var(--st-muted)}
@S .fs{border-top-color:var(--st-edge)}
@S .nlf{border:1px solid var(--st-edge);border-radius:999px;color:var(--st-muted);background:var(--st-glassbg)}
@S .nl,@S .nlf{letter-spacing:0;text-transform:none}
@st.t-ecommerce .app::before{top:34rem;right:-8rem}
@st.t-ecommerce .app::after{bottom:30rem;left:-9rem}
@media (max-width:820px){@S .st-orb{display:none}}
@media (max-width:640px){@S .sh{padding:.5rem .75rem}@S .pdx{grid-template-columns:minmax(0,1fr)}}
`

const auroraCountdownCSS = `
@C{--cd-pad:clamp(1.25rem,4vw,2rem)}
@C .cd-dots{display:none}
@C .cd-ebar{top:.75rem;width:calc(100% - 2*var(--cd-pad));max-width:75rem;margin:1rem auto 0;padding:.625rem .75rem .625rem 1.25rem;border-radius:999px;{{GLASS}}}
@C .cd-mono span{color:var(--st-ink);font-size:1.0625rem;font-weight:700;letter-spacing:-.02em;text-transform:none}
@C .cd-elinks a{padding:.5rem .9rem;border-radius:999px;color:var(--st-muted);font-size:.9375rem;letter-spacing:0;text-transform:none}
@C .cd-elinks a:hover,@C .cd-elinks a[aria-current]{background:rgba(255,255,255,.1);box-shadow:none;color:var(--st-ink)}
@C .cd-ebar .btn,@C .btn.lg{min-height:2.75rem;padding:0 1.5rem;border-radius:999px;background:linear-gradient(135deg,var(--st-a1),var(--st-a2));color:var(--st-on-action);font-size:.9375rem;font-weight:650;letter-spacing:0}
@C .st-cd{display:grid;grid-template-columns:minmax(0,1.1fr) minmax(0,1fr);gap:2rem;align-items:center;max-width:75rem;padding:clamp(3rem,7vw,6rem) var(--cd-pad) 3rem}
@C .st-cd .st-copy{display:flex;flex-direction:column;align-items:flex-start;gap:1.5rem}
@C .st-cd h1.display,@C .st-cd h1.display.plain{max-width:100%;font-size:clamp(3rem,6.4vw,5.25rem);font-weight:650;letter-spacing:-.045em;line-height:.98}
@C .st-cd h1 .nm.j{margin:0;font-size:.5em;font-style:normal;font-weight:650}
@C .st-cd .lede,@C .lede{max-width:32rem;color:var(--st-muted);font-size:1.25rem;font-style:normal;line-height:1.6}
@C .cd-begin{padding:0 1.5rem;min-height:3.25rem;border-radius:999px;color:var(--st-on-action);font-size:1.0625rem;font-weight:650;letter-spacing:0;text-transform:none}
@C .st-slab{position:relative;display:flex;flex-direction:column;align-items:stretch;gap:1.25rem;padding:1.75rem;border:1px solid var(--st-edge);border-radius:22px;{{GLASS}}}
@C .st-stage{position:relative}
@C .st-stage .st-orb.o1{width:18rem;height:18rem;right:-3rem;top:-4rem;left:auto}
@C .st-stage .st-orb.o2{width:13rem;height:13rem;left:-3rem;bottom:-4rem}
@C .st-slab .cd-date{align-self:flex-start;margin:0;font-size:.9375rem;font-weight:600;line-height:1.4}
@C .st-pill{display:inline-flex;align-items:center;gap:.6rem;padding:.4rem 1rem;border:1px solid var(--st-edge);border-radius:999px;background:var(--st-glassbg);color:var(--st-ink);font-size:.9375rem;font-weight:600;line-height:1.4;letter-spacing:0;text-transform:none}
@C .st-pill::before{content:"";flex:none;width:.6rem;height:.6rem;border-radius:50%;background:var(--st-a2);box-shadow:0 0 10px var(--st-a2)}
@C .st-slab .clk{gap:1rem}
@C .clock{max-width:none;padding:0;border:0;gap:0}
@C .clock>div{padding:0 .75rem}
@C .clock>div:first-child{padding-left:0}
@C .clock>div+div::before{top:.25rem;bottom:.25rem;height:auto;background:var(--st-edge)}
@C .clock b{font-size:clamp(2rem,4.4vw,3.5rem);font-weight:650;letter-spacing:-.04em}
@C .clock span{margin-top:.5rem;color:var(--st-muted);font-size:.875rem;letter-spacing:0;text-transform:none}
@C .when{color:var(--st-muted);font-size:.9375rem;font-style:normal}
@C .cd-ch{display:grid;grid-template-columns:minmax(0,15rem) minmax(0,1fr);gap:1.5rem 3rem;width:calc(100% - 2*var(--cd-pad));max-width:75rem;margin:2rem auto 0;padding:2.5rem;border:1px solid var(--st-edge);border-radius:22px;{{GLASS}}}
@C .cd-ch.first{padding-top:2.5rem}
@C .cd-side .lbl{display:none}
@C .cd-side h2,@C .cd h1.cd-t{font-size:clamp(1.75rem,3.6vw,2.75rem);font-weight:650;letter-spacing:-.035em;line-height:1.05}
@C .cd-side .lbl:last-child{display:block;color:var(--st-muted);font-size:.9375rem;letter-spacing:0;text-transform:none}
@C .sched .t{color:var(--st-muted);font-size:1rem;font-weight:600;letter-spacing:0;text-transform:none}
@C .sched .rt b{font-size:1.375rem;font-weight:650;letter-spacing:-.02em}
@C .sched .rt small{color:var(--st-muted);font-size:1rem;font-style:normal}
@C .sched .meta{color:var(--st-muted);font-size:.9375rem;letter-spacing:0;text-transform:none}
@C .row{border-color:var(--st-edge)}
@C .cd-sign{margin-top:3rem;border-top:1px solid var(--st-edge)}
@C .cd-sign b{font-size:1.75rem;font-style:normal;font-weight:650;letter-spacing:-.03em}
@C .cd-sign span,@C .cd-foot{color:var(--st-muted);font-size:.9375rem;letter-spacing:0;text-transform:none}
@C .cd-foot{width:calc(100% - 2*var(--cd-pad));max-width:75rem}
@C .inp{border-color:var(--st-edge);border-radius:14px;background:color-mix(in oklab,var(--st-bg) 60%,transparent);color:var(--st-ink)}
@C .fld .lbl{color:var(--st-ink);font-size:.9375rem;letter-spacing:0;text-transform:none}
@C .cd-choice{border-color:var(--st-edge);border-radius:14px;background:var(--st-glassbg)}
@C .cd-choice[aria-pressed=true]{border-color:var(--st-a1);box-shadow:none}
@st.t-countdown .app::before{top:40rem;right:-8rem}
@st.t-countdown .app::after{bottom:22rem;left:-9rem}
@media (max-width:820px){
@C .st-cd{grid-template-columns:minmax(0,1fr);padding-top:2.5rem}
@C .cd-ch{grid-template-columns:minmax(0,1fr);padding:1.5rem}
@C .st-stage .st-orb.o1{width:11rem;height:11rem;right:-1.5rem;top:-3rem}
@C .st-stage .st-orb.o2{width:9rem;height:9rem;left:-1.5rem;bottom:-2rem}
@C .clock>div{padding:0 .4rem}
}
`
const auroraContentCSS = `
@A:not([data-nav=side])>.tb{position:sticky;top:.75rem;margin:1.25rem auto 0;width:calc(100% - 2*var(--gutter));max-width:var(--wide);height:auto;padding:.625rem .75rem .625rem 1.25rem;overflow-x:auto;scrollbar-width:none;mask:none;animation:none;border-radius:999px;gap:1rem}
@A:not([data-nav=side])>.tb nav{margin-inline:auto}
@A:not([data-nav=side])>.tb nav a{padding:.5rem .9rem;border-radius:999px;color:var(--st-muted);font-size:.9375rem;font-weight:400}
@A:not([data-nav=side])>.tb nav a:hover,@A:not([data-nav=side])>.tb nav a.on{background:rgba(255,255,255,.1);color:var(--st-ink)}
@A:not([data-nav=side])>.tb nav a.on::after{display:none}
@A:has(.bp)>.tb .brand span{font-size:1.0625rem;font-weight:700;letter-spacing:-.02em;text-transform:none}
@A:has(.bp)>.tb .brand i,@A:has(.ps)>.tb .brand i{display:grid}
@A:has(.ps)>.tb .brand span{font-family:var(--font);font-size:1.0625rem;font-weight:700;letter-spacing:-.02em}
@A .sq,@A .ctl.srch,@A .idx .ctl{border-color:var(--st-edge);border-radius:999px;background:var(--st-glassbg);color:var(--st-ink);font-family:var(--font)}
@A .sq{width:2.25rem;height:2.25rem}
@A .idx .ctl{height:2.25rem;font-size:.9375rem;letter-spacing:0}
@A .bp,@A .bl{max-width:var(--wide)}
@A .bp .bh,@A .st-bh{display:flex;flex-direction:column;align-items:flex-start;gap:1.25rem;padding-top:clamp(3rem,6vw,5rem)}
@A .bp .bh h1,@A .bp .bh .lede{display:block;margin:0;font-family:var(--font);font-weight:650}
@A .bp .bh h1{max-width:16ch;font-size:clamp(2.75rem,1.4rem + 4.8vw,5rem);letter-spacing:-.045em;line-height:.98}
@A .bp .bh .lede{max-width:34rem;color:var(--st-muted);font-size:1.25rem;font-weight:400;letter-spacing:0;line-height:1.6}
@A .st-pill{display:inline-flex;align-items:center;gap:.6rem;margin:0;padding:.4rem 1rem;border:1px solid var(--st-edge);border-radius:999px;background:var(--st-glassbg);color:var(--st-ink);font-family:var(--font);font-size:.9375rem;font-weight:600;line-height:1.4;letter-spacing:0;text-transform:none}
@A .st-pill::before{content:"";flex:none;width:.6rem;height:.6rem;border-radius:50%;background:var(--st-a2);box-shadow:0 0 10px var(--st-a2)}
@A .bp .acts-row .btn{border-radius:999px}
@A .bp .fr{margin-top:3rem;padding:1.25rem;gap:1.5rem;border:1px solid var(--st-edge);border-radius:22px;{{GLASS}}}
@A .bp .fr .pl,@A .bp .cards .pl,@A .bp .ar>.pl{border:1px solid rgba(255,255,255,.14);border-radius:14px}
@A .bp .fr .ft{padding-top:1rem;border-top:0;font-family:var(--font)}
@A .bp .fr h2{max-width:none;font-size:clamp(1.5rem,2.4vw,2rem);font-weight:650;letter-spacing:-.03em}
@A .bp .fr .deck{max-width:24rem;color:var(--st-muted);font-size:1.0625rem}
@A .mr{color:var(--st-muted);font-family:var(--font);font-size:.9375rem}
@A .bp .stat{border-bottom-color:var(--st-edge);color:var(--st-muted);font-family:var(--font);font-size:.9375rem;letter-spacing:0;text-transform:none}
@A .bp .stat b{color:var(--st-ink);font-weight:650}
@A .bp .idx{margin-top:3rem}
@A .bp .cards{margin-top:1.5rem;gap:1.25rem}
@A .bp .story{padding:1.25rem;border:1px solid var(--st-edge);border-radius:22px;{{GLASS}}}
@A .bp .story :is(h2,h3){max-width:none;margin-top:1rem;font-family:var(--font);font-size:1.375rem;font-weight:650;letter-spacing:-.02em}
@A .bp .story .deck{color:var(--st-muted)}
@A .bp .pl,@A .tile .pl,@A .hero-plate{background:linear-gradient(140deg,var(--st-s1),var(--st-s3))}
@A .bp .story:nth-child(3n+2) .pl,@A .tile:nth-child(3n+2) .pl{background:linear-gradient(140deg,var(--st-s2),var(--st-s1))}
@A .bp .story:nth-child(3n+3) .pl,@A .tile:nth-child(3n+3) .pl{background:linear-gradient(140deg,var(--st-s3),var(--st-s2))}
@A .pl>*,@A .pl svg{mix-blend-mode:soft-light}
@A .bp .bf{margin:4rem 0 0;padding:2rem 0 0;border-top:1px solid var(--st-edge);background:transparent;color:var(--st-muted)}
@A .bp .bf>span{color:var(--st-ink);font-weight:650}
@A .bp .toc{height:auto;margin:1.5rem 0 0;padding:.5rem 1rem;border:1px solid var(--st-edge);border-radius:999px;background:var(--st-glassbg);font-family:var(--font);font-size:.9375rem;color:var(--st-muted)}
@A .bp .ar{padding:2.5rem;border:1px solid var(--st-edge);border-radius:22px;margin-top:1.5rem;{{GLASS}}}
@A .bp .ah{align-items:flex-start;text-align:left}
@A .bp .ah h1{font-family:var(--font);font-size:clamp(2rem,1.3rem + 3vw,3.5rem);font-weight:650;letter-spacing:-.045em;line-height:1}
@A .bp .copy,@A .bp .thr{font-family:var(--font)}
@A .bp .copy p{color:var(--st-ink);font-size:1.125rem;line-height:1.6}
@A .copy .note{font-style:normal;color:var(--st-muted)}
@A .bp .copy h2{font-family:var(--font);font-weight:650;letter-spacing:-.03em}
@A .copy .eyb{color:var(--st-muted);font-family:var(--font);font-size:.9375rem;letter-spacing:0;text-transform:none}
@A .bp .side dt{font-weight:650}
@A .bp .side dd{color:var(--st-muted)}
@A .bp .side>div,@A .thread.thr{border-color:var(--st-edge)}
@A .bp .acts-row.thr{margin-top:1.5rem}
@A .pfh.st-pfh{position:relative;display:flex;flex-direction:column;align-items:flex-start;gap:1.5rem;padding-top:clamp(3rem,6vw,5rem)}
@A .ps h1.display{max-width:18ch;font-size:clamp(2.75rem,1.4rem + 4.8vw,5rem);font-weight:650;letter-spacing:-.045em;line-height:.98}
@A .ps .pfd{display:flex;flex-wrap:wrap;align-items:center;justify-content:flex-start;gap:1.5rem 2rem;margin-top:0}
@A .ps .cnt{max-width:34rem;color:var(--st-muted);font-size:1.25rem;line-height:1.5}
@A .ps .pfd .btn{height:3rem;padding:0 1.5rem;border-radius:999px;background:transparent;box-shadow:inset 0 0 0 1px var(--st-edge);font-size:1rem;font-weight:600}
@A .ps .work{margin-top:3rem;gap:1.25rem}
@A .ps .tile{padding:1rem;border:1px solid var(--st-edge);border-radius:22px;{{GLASS}}}
@A .ps .tile .pl{border:1px solid rgba(255,255,255,.14);border-radius:14px}
@A .ps .tile h2{margin-top:1rem;font-size:1.375rem;font-weight:650;letter-spacing:-.02em}
@A .ps .tile p{max-width:none;color:var(--st-muted)}
@A .ps .tile .stamp{margin-top:.5rem;color:var(--st-ink);font-weight:600;font-variant-numeric:tabular-nums}
@A .ps[data-dark] .pl{border-color:rgba(255,255,255,.14)}
@A .tags li{border-radius:999px;background:var(--st-glassbg);color:var(--st-muted);padding:.2rem .8rem}
@A .facts{padding:1.5rem;border:1px solid var(--st-edge);border-radius:22px;{{GLASS}}}
@A .facts>div{border-bottom:2px solid var(--st-a1)}
@A .facts dt{color:var(--st-muted)}
@A .pff{margin:4rem 0 0;padding:2rem 0 0;border-top:1px solid var(--st-edge);background:transparent;color:var(--st-ink)}
@A .pff .fw text{fill:var(--st-muted);font-family:var(--font);opacity:.28}
@A .pff a,@A .pff .fl span{color:var(--st-muted)}
@A .pff a:hover{color:var(--st-ink)}
@A .wd{border:1px solid var(--st-edge);border-radius:999px;background:var(--st-glassbg);color:var(--st-ink);box-shadow:none}
@st.t-blog .app::before{top:34rem;right:-8rem}
@st.t-blog .app::after{bottom:14rem;left:-9rem}
@st.t-portfolio .app::before{top:30rem;right:-8rem}
@st.t-portfolio .app::after{bottom:12rem;left:-9rem}
@A .st-pfh .st-orb.o1{width:18rem;height:18rem;right:-2rem;top:-3rem}
@A .st-pfh .st-orb.o2{width:12rem;height:12rem;left:auto;right:12rem;top:auto;bottom:-4rem}
@media (max-width:820px){@A .st-pfh .st-orb{display:none}}
`

const auroraToolsCSS = `
@A[data-shell]{background:transparent}
@A[data-nav=side]>.tb{margin:.75rem 0 .75rem .75rem;height:calc(100vh - 1.5rem);padding:1rem .75rem;border-radius:22px}
@A[data-nav=side]>.tb nav a{border-radius:14px;color:var(--st-muted)}
@A[data-nav=side]>.tb nav a:hover,@A[data-nav=side]>.tb nav a.on{background:rgba(255,255,255,.1);color:var(--st-ink)}
@A[data-nav=side] .mn{min-height:0;margin:.75rem .75rem .75rem 0;padding:1.5rem 1.5rem 4rem;border:0;border-radius:0;background:transparent}
@A[data-shell] .tb .brand{letter-spacing:-.02em}
@A[data-shell] .ap .ph{padding-bottom:1.25rem;border-bottom:1px solid var(--st-edge)}
@A[data-shell] .ap .ph h1{font-size:clamp(1.75rem,1.2rem + 2vw,2.5rem);font-weight:650;letter-spacing:-.04em;line-height:1.1}
@A[data-shell] .ap .ph .eyb,@A[data-shell] .ap .ph .sub{color:var(--st-muted);font-size:1rem}
@A .ap .compose{min-height:3.5rem;padding:.5rem .75rem .5rem 1.25rem;border-radius:999px;color:var(--st-muted);{{GLASS}}}
@A .ap .compose .ic{color:var(--st-a1)}
@A .ap .compose .btn{height:2.5rem;padding:0 1.25rem}
@A .ap .rows,@A .ap .cal,@A .ap .sum,@A .ap .col,@A .ap .matrix{border:1px solid var(--st-edge);border-radius:18px;background:var(--st-row)}
@A .ap .rows{padding:.5rem 1rem}
@A .ap .col{padding:.75rem}
@A .ap .col .card{border-color:var(--st-edge);background:var(--st-surface)}
@A .ap .sum{padding:1.25rem 1.5rem}
@A .ap .sum b{font-size:2rem;font-weight:650;letter-spacing:-.04em}
@A .ap .row{border-color:var(--st-edge);padding:.75rem .5rem}
@A .ap .rows .row:hover{background:rgba(255,255,255,.06)}
@A .ap .rt b{font-size:1rem;font-weight:600}
@A .ap .rt small,@A .ap .meta{color:var(--st-muted);font-size:.875rem}
@A .ap .bar{height:.5rem;border-radius:999px;background:rgba(255,255,255,.1)}
@A .ap .bar i{border-radius:999px;background:linear-gradient(90deg,var(--st-a1),var(--st-a2))}
@A .ap .bar i.warn{background:linear-gradient(90deg,var(--st-a3),var(--st-a1))}
@A .slot{border-radius:12px;background:color-mix(in oklab,var(--st-a1) 18%,var(--st-surface));box-shadow:inset 3px 0 0 var(--st-a1),inset 0 0 0 1px var(--st-edge)}
@A .pill,@A .chip{border:1px solid var(--st-edge);background:rgba(255,255,255,.06)}
@A .sw{border-color:var(--st-edge);background:rgba(255,255,255,.08)}
@A .sw.on{border-color:transparent;background:linear-gradient(135deg,var(--st-a1),var(--st-a2))}
@A .sw.on::after{background:var(--st-on-action)}
@A .inp{border-color:var(--st-edge);border-radius:14px;background:color-mix(in oklab,var(--st-bg) 60%,transparent);color:var(--st-ink)}
@st.t-dashboard .app::before{top:12rem;right:-8rem}
@st.t-dashboard .app::after{bottom:8rem;left:-5rem}
@st.t-mobile-app .app::before,@st.t-mobile-app .app::after{display:none}
@A .stage{min-height:100vh}
@A[data-shell] .phone,@A[data-flavour] .phone{max-width:30rem;background:transparent;position:relative}
@A .phone::before,@A .phone::after{content:"";position:absolute;z-index:-1;border-radius:50%;pointer-events:none}
@A .phone::before{width:15rem;height:15rem;right:-5rem;top:16rem;background:radial-gradient(circle at 32% 30%,var(--st-s1hi),var(--st-s1) 45%,var(--st-s1lo));box-shadow:0 30px 80px -20px color-mix(in oklab,var(--st-a1) 60%,transparent)}
@A .phone::after{width:12rem;height:12rem;left:-4rem;top:34rem;background:radial-gradient(circle at 32% 30%,var(--st-s2hi),var(--st-s2) 50%,var(--st-s2lo))}
@A .phone .ph h1{font-size:clamp(2rem,1.5rem + 2vw,2.5rem);font-weight:650;letter-spacing:-.045em}
@A .phone .ap .rows{padding:.25rem 1rem;border-radius:22px;{{GLASS}}}
@A .top .brand span{font-weight:700}
@A .tabbar{border-radius:999px;{{GLASS}}}
@A .tabbar a{color:var(--st-muted)}
@A .tabbar a.on{background:rgba(255,255,255,.1);color:var(--st-ink)}
@A .dock{background:linear-gradient(transparent,color-mix(in oklab,var(--st-bg) 85%,transparent) 65%)}
@A .fab{background:linear-gradient(135deg,var(--st-a1),var(--st-a2));color:var(--st-on-action);box-shadow:0 10px 30px -8px color-mix(in oklab,var(--st-a1) 70%,transparent),inset 0 1px 0 rgba(255,255,255,.5)}
@A .gm{gap:1.5rem}
@A .board{padding:1rem;border:1px solid var(--st-edge);border-radius:22px;{{GLASS}}}
@A .cell{border-radius:16px;background:rgba(255,255,255,.07);box-shadow:inset 0 0 0 1px var(--st-edge)}
@A .cell.lit{background:radial-gradient(circle at 32% 30%,var(--st-s1hi),var(--st-s1) 55%,var(--st-s1lo))}
@A .gm .ctl{padding:1.5rem;border:1px solid var(--st-edge);border-radius:22px;{{GLASS}}}
@A .hud .big{font-size:2rem;font-weight:650;letter-spacing:-.04em}
@A .rank{color:var(--st-muted)}
@A .gcard{padding:1.25rem;border:1px solid var(--st-edge);border-radius:22px;{{GLASS}}}
@A .gcard p{color:var(--st-muted)}
@st.t-game .app::before{top:14rem;right:-9rem}
@st.t-game .app::after{bottom:8rem;left:-8rem}
@media (max-width:820px){
@A[data-nav=side]>.tb{height:auto;margin:.75rem}
@A[data-shell] .phone{max-width:none}
@A .phone::before{width:11rem;height:11rem;right:-4rem;top:14rem}
@A .phone::after{width:9rem;height:9rem;left:-3rem;top:36rem}
}
@media (max-width:820px){
@st.t-ecommerce .app::after,@st.t-countdown .app::after,@st.t-blog .app::after,@st.t-portfolio .app::after,@st.t-dashboard .app::after,@st.t-game .app::after{top:44rem;bottom:auto}
}
`
