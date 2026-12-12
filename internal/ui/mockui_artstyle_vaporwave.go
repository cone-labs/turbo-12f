package ui

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Vaporwave: a dusk sky with a striped sun sinking behind the horizon, a checkerboard floor running to it in perspective, a retro
// window that holds the page's one fact, a marble column and two palms as silhouettes, a ticker of the project's own words, serif
// capitals with a chromatic fringe, mono labels, hard offset shadows, scanlines. The recipe is design/mock-references/art-styles.md
// section 5 ("vaporwave"); there is no proof page, the live references are New Sincerity (fable-25.netlify.app/newsincerity/) and
// remember.style/vaporwave.
//
// How the page is drawn: every opening is a scene (.vw-scene: sky, sun, horizon, floor, silhouettes) laid behind the first screen as an
// absolutely positioned layer of the page root, and the heading, line and action sit on it. The scene is one element, so the hero is
// the style: take it away and the page is a plain dark page with mono labels. Below the opening the page is flat dark violet with
// windows (a title bar in the two lights and a hard teal shadow) for the four things a person acts on: points, plans, products and
// tiles. Rows and everything else are hairlines.
//
// The colours: the sky is the project's background hue drawn toward violet, the pink light is its primary, the teal light its
// secondary (or the hue across the wheel from the primary when the two are close), the sun's top its accent. Each light is lifted to a
// neon tone and fitted to carry the dark label at 4.5:1; ink and muted are near-white fitted to 7:1 and 5.5:1 on the page, the panel
// and the glow at the horizon, so copy never sits on a colour it cannot read on.

func init() {
	registerStyle(artStyle{
		ID:     "vaporwave",
		Tokens: vaporwaveTokens,
		CSS:    vaporwaveCSS,
		Heroes: map[string]func(c *mockCtx) string{
			"landing":   vaporwaveLandingHero,
			"shop":      vaporwaveShopHero,
			"countdown": vaporwaveCountdownHero,
			"blog":      vaporwaveBlogHero,
			"portfolio": vaporwavePortfolioHero,
			"game":      vaporwaveGameHero,
		},
		Allow: map[slopRule]string{
			slopGlow:   "the sun and the horizon give off light: the glow is a radial gradient, never a blur, and every glow has the sun or the horizon line to come from",
			slopArrows: "not the style's: the shop's calm flavour and the blog's paper flavour draw their own chrome (pager, filter chevrons, newsletter go-arrow) that the house look draws as other flavours; no hero, button or link of this style adds an arrow",
			slopTilt:   "not the style's: the shop's product drawings and the blog's and portfolio's plate art carry rotated shapes in the template's own inline SVG; the style's CSS tilts nothing",
		},
	})
}

// ---------- tokens ----------

// vaporwaveGap is the distance between two hues on the colour wheel, 0 to 180 degrees.
func vaporwaveGap(a, b float64) float64 {
	d := math.Mod(math.Abs(a-b), 360)
	return math.Min(d, 360-d)
}

// vaporwaveToward turns hue h toward target by at most max degrees along the short way.
func vaporwaveToward(h, target, max float64) float64 {
	d := math.Mod(target-h+540, 360) - 180
	return math.Mod(h+math.Min(math.Max(d, -max), max)+360, 360)
}

// vaporwaveHues is the four hues of the picture, in degrees: the dusk, the pink light, the teal light and the sun's top. A colour with
// no saturation has no hue of its own and takes the style's (violet dusk, magenta pink, cyan teal, amber sun).
func vaporwaveHues(th rolecontext.MockTheme) (sky, pink, teal, sun float64) {
	hue := func(hex string, fallback float64) float64 {
		h, s, _ := hslOf(hex)
		if s < .2 {
			return fallback
		}
		return h * 360
	}
	pink = hue(th.Primary, 322)
	sky = vaporwaveToward(hue(th.Background, hue(th.Primary, 270)), 272, 60)
	teal = hue(th.Secondary, 178)
	if vaporwaveGap(teal, pink) < 70 {
		teal = 178
		if vaporwaveGap(teal, pink) < 70 {
			teal = math.Mod(pink+180, 360)
		}
	}
	sun = hue(th.Accent, 48)
	if vaporwaveGap(sun, pink) < 25 || vaporwaveGap(sun, teal) < 25 {
		sun = math.Mod(pink+40+360, 360)
	}
	return sky, pink, teal, sun
}

// vaporwaveLum is the WCAG relative luminance of a colour, read back from its contrast against black.
func vaporwaveLum(hex string) float64 { return rolecontext.Contrast(hex, "#000000")*.05 - .05 }

// vaporwaveAtLum is the hue at the lightness where its relative luminance reaches lum: every step of the sky is as bright as every other
// whatever the hue, so a green project does not lift the horizon to where copy cannot read on it.
func vaporwaveAtLum(h, s, lum float64) string {
	lo, hi := .02, .95
	for range 24 {
		mid := (lo + hi) / 2
		if vaporwaveLum(hexOfHSL(math.Mod(h+360, 360)/360, s, mid)) > lum {
			hi = mid
		} else {
			lo = mid
		}
	}
	return hexOfHSL(math.Mod(h+360, 360)/360, s, (lo+hi)/2)
}

// vaporwaveTokens is the dusk in the project's hues: a deep dusk page, a lighter panel, three neon lights fitted to the dark label,
// and the colours of the scene (the sky in three steps of fixed luminance, two floor tones, the window's edge).
func vaporwaveTokens(th rolecontext.MockTheme) styleTokens {
	sky, pink, teal, sun := vaporwaveHues(th)
	hsl := func(h, s, l float64) string {
		return hexOfHSL(math.Mod(h+360, 360)/360, math.Min(math.Max(s, 0), 1), l)
	}
	const label = "#0d0716"
	t := styleTokens{Bg: hsl(sky, .6, .085), Surface: hsl(sky, .5, .145)}
	neon := func(hex string, h, l float64) string {
		_, s, _ := hslOf(hex)
		return fill(hsl(h, math.Min(math.Max(s, .72), .98), l), label)
	}
	t.A1, t.A2, t.A3 = neon(th.Primary, pink, .68), neon(th.Secondary, teal, .62), neon(th.Accent, sun, .72)
	t.Action = t.A1
	glow := vaporwaveAtLum(pink, .8, .095)
	t.Extra = map[string]string{
		"sky1":  vaporwaveAtLum(sky, .68, .02),
		"sky2":  vaporwaveAtLum(sky+10, .64, .055),
		"sky3":  glow,
		"floor": hsl(sky, .55, .05),
		"tile":  hsl(sky, .55, .19),
		"win":   hsl(sky, .5, .72),
		"deep":  hsl(sky, .6, .06),
		"sun3":  hsl(pink-38, .85, .6),
	}
	t.Extra["a2t"] = holdOn(t.A2, 4.5, t.Bg, t.Surface, glow)
	t.Ink = holdOn(hsl(pink, .9, .96), 7, t.Bg, t.Surface, glow)
	t.Muted = holdOn(hsl(sky, .5, .84), 4.5, t.Bg, t.Surface, glow)
	t.Line = hsl(sky, .5, .3)
	return t.finish()
}

// ---------- the project's own words in the opening ----------

type vaporwaveFacts struct {
	Key, Big, Label, Value string
	Long, Longer           bool
}

var vaporwaveNumberRe = regexp.MustCompile(`\d[\d:.,]*(?:\s?[\p{L}%]+)?`)

// vaporwaveFactsOf is what the window says, taken from the screen: the eyebrow (or the brand) in the title bar, the first price or time
// found in the items as its big value (else the first item's title), and two more items below the dashed line. Nothing is invented.
func vaporwaveFactsOf(c *mockCtx) vaporwaveFacts {
	s := c.scr
	f := vaporwaveFacts{Key: s.Eyebrow, Big: c.spec.Brand, Label: s.Cta, Value: s.Headline}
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
			if m := vaporwaveNumberRe.FindString(it.Text); m != "" && utf8.RuneCountInString(m) <= 12 {
				f.Big = strings.TrimSpace(m)
				break
			}
		}
		f.Label, f.Value = items[min(1, len(items)-1)].Title, items[min(2, len(items)-1)].Title
		if len(items) == 1 {
			f.Label, f.Value = s.Cta, items[0].Title
		}
	}
	f.Long = utf8.RuneCountInString(f.Big) > 6
	f.Longer = utf8.RuneCountInString(f.Big) > 12
	return f
}

// ---------- the scene ----------

const (
	vaporwavePalm = `<svg class="vw-palm" viewBox="0 0 130 210" preserveAspectRatio="xMaxYMax meet" aria-hidden="true"><path d="M58 210C61 160 62 118 71 74" fill="none" stroke-width="6" stroke-linecap="round"/>` +
		`<path d="M71 74C50 54 24 54 6 74C28 62 48 64 71 74Z"/><path d="M71 74C56 42 36 30 12 36C36 40 54 52 71 74Z"/><path d="M71 74C80 44 102 30 124 38C102 44 86 56 71 74Z"/>` +
		`<path d="M71 74C94 58 114 62 128 84C110 72 90 70 71 74Z"/><path d="M71 74C76 46 72 24 60 6C68 28 70 50 71 74Z"/><path d="M71 74C60 86 44 96 30 118C50 102 62 92 71 74Z"/></svg>`

	vaporwaveColumn = `<svg class="vw-col" viewBox="0 0 64 220" preserveAspectRatio="xMidYMax meet" aria-hidden="true"><rect x="2" y="4" width="60" height="10"/><rect x="9" y="14" width="46" height="8"/>` +
		`<path d="M15 22H49L47 188H17Z"/><path class="sh" d="M36 22H49L47 188H36Z"/><path class="fl" d="M24 24L23 186M32 24V186M40 24L41 186"/><rect x="7" y="188" width="50" height="9"/><rect x="2" y="197" width="60" height="12"/></svg>`
)

// vaporwaveScene is the picture behind an opening: sky, sun, horizon glow, floor, and the silhouettes when the opening is tall enough
// for them. The whole of it is decoration and hidden from a screen reader.
func vaporwaveScene(full bool) string {
	if !full {
		return `<div class="vw-scene s" aria-hidden="true"><i class="vw-sun"></i><i class="vw-glow"></i><div class="vw-floor"><i></i></div></div>`
	}
	return `<div class="vw-scene" aria-hidden="true"><i class="vw-sun"></i><i class="vw-glow"></i><div class="vw-floor"><i></i></div>` + vaporwaveColumn + strings.Replace(vaporwavePalm, `vw-palm`, `vw-palm a`, 1) + strings.Replace(vaporwavePalm, `vw-palm`, `vw-palm b`, 1) + `</div>`
}

// vaporwaveWindow is the retro window: a title bar in the two lights with three square buttons, the one big fact and two lines below a
// dashed rule. Only the title is in the accessibility tree (the one line the page has nowhere else); the rest repeats the items below.
func vaporwaveWindow(f vaporwaveFacts, eyebrow bool) string {
	long := ""
	if f.Long {
		long = " long"
	}
	if f.Longer {
		long += " longer"
	}
	hide := ` aria-hidden="true"`
	title := hide
	if eyebrow {
		title = ""
	}
	return `<div class="vw-win"><div class="vw-bar"><span` + title + `>` + esc(f.Key) + `</span></div><div class="vw-body"><p class="v` + long + `"` + hide + `>` + esc(f.Big) + `</p><div class="line"` + hide + `></div>` +
		`<p class="k"` + hide + `>` + esc(f.Label) + `</p><p class="v2"` + hide + `>` + esc(f.Value) + `</p></div></div>`
}

// vaporwaveTicker is the strip of the project's own words that runs along the floor: the item titles, three times over so it fills any
// width and can slide by a third of its length. Only the first run is read.
func vaporwaveTicker(c *mockCtx) string {
	items := c.scr.Items
	if len(items) == 0 {
		return ""
	}
	var run strings.Builder
	for _, it := range items[:min(len(items), 8)] {
		fmt.Fprintf(&run, `<li>%s</li>`, esc(it.Title))
	}
	return `<ul class="lp-strip vw-ticker" data-k="strip"><li class="run" role="presentation"><ul>` + run.String() + `</ul></li>` +
		`<li class="run" aria-hidden="true"><ul>` + run.String() + `</ul></li><li class="run" aria-hidden="true"><ul>` + run.String() + `</ul></li></ul>`
}

func vaporwaveLandingHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(vaporwaveScene(true))
	b.WriteString(`<header class="lp-hero vw-hero" data-k="hero"><div class="vw-copy">`)
	fmt.Fprintf(&b, `<h1 class="display">%s</h1>%s`, esc(s.Headline), pText(s.Tagline, "lede"))
	b.WriteString(c.ctaButton("lg"))
	b.WriteString(`</div><div class="vw-stage">` + vaporwaveWindow(vaporwaveFactsOf(c), s.Eyebrow != "") + `</div></header>`)
	b.WriteString(vaporwaveTicker(c))
	return b.String()
}

// vaporwavePill is the small mono tag that carries the eyebrow where the house look shows a label above the headline.
func vaporwavePill(text string) string {
	if text == "" {
		return ""
	}
	return `<p class="vw-pill">` + esc(text) + `</p>`
}

// vaporwaveShopHero opens the shelf on a short scene: the headline and its line, the one action as a hard-shadowed button (a link to the
// cart, as in the house look but without the arrow).
func vaporwaveShopHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(vaporwaveScene(false) + `<header class="sp vw-sp" data-k="header"><div class="hd">`)
	fmt.Fprintf(&b, `<div class="ttl"><h1>%s</h1></div>`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="sub">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(`</div>`)
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(c.screenLink("link vw-go", cart, esc(s.Cta)))
		} else {
			fmt.Fprintf(&b, `<span class="link vw-go">%s</span>`, esc(s.Cta))
		}
	}
	b.WriteString(`</header>`)
	return b.String()
}

// vaporwaveCountdownHero is the masthead: the headline and the project's lines on the dusk, and a window with the four numerals, the
// date in its title bar. The clock keeps the data attributes the page's script ticks.
func vaporwaveCountdownHero(c *mockCtx) string {
	s := c.scr
	l, t := c.cdLook(), c.countdownTarget()
	h1, ledes := c.cdNames()
	date := t.Format("2 January 2006")
	if place(s.Tagline) {
		date += " · " + s.Tagline
	}
	var b strings.Builder
	b.WriteString(vaporwaveScene(true))
	b.WriteString(`<header class="cd-mast vw-cd" data-k="hero"><div class="vw-copy">` + vaporwavePill(s.Eyebrow) + h1)
	for _, lede := range ledes {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(lede))
	}
	if len(s.Items) > 0 {
		b.WriteString(`<a class="cd-begin vw-go" href="#schedule">Begin</a>`)
	}
	b.WriteString(`</div><div class="vw-stage"><div class="vw-win"><div class="vw-bar"><span class="cd-date">` + esc(date) + `</span></div><div class="vw-body">` + c.cdClock(l, t) + `</div></div></div></header>`)
	return b.String()
}

// vaporwaveBlogHero is the index opening on a short scene: the headline and its line, the eyebrow as a tag, and the house look's one
// ghost action when no featured post carries it. No tile glyph inside the headline.
func vaporwaveBlogHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(vaporwaveScene(false) + `<header class="bh vw-bh" data-k="header">` + vaporwavePill(s.Eyebrow))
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

// vaporwavePortfolioHero is the studio opening on a short scene: the tag, the headline large, and the line and the one ghost action.
func vaporwavePortfolioHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(vaporwaveScene(false) + `<header class="pfh vw-pfh" data-k="header">` + vaporwavePill(s.Eyebrow))
	fmt.Fprintf(&b, `<h1 class="display">%s</h1><div class="pfd">`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="cnt">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(ghostIf(s.Cta) + `</div></header>`)
	return b.String()
}

// vaporwaveGameHero is the game's opening on a short scene: the level as a tag, the headline and its line. The game itself, the board and
// the scores below are the template's own.
func vaporwaveGameHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(strings.Replace(vaporwaveScene(false), `scene s"`, `scene s g"`, 1) + `<header class="ph vw-gh" data-k="header">` + vaporwavePill(s.Eyebrow))
	fmt.Fprintf(&b, `<h1>%s</h1>`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="sub">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(`</header>`)
	return b.String()
}

// ---------- CSS ----------

// vaporwaveWinCSS is the one window declaration: the panel colour, a light two-pixel edge and a hard teal shadow.
const vaporwaveWinCSS = `background:var(--st-surface);border:2px solid var(--st-win);border-radius:0;box-shadow:6px 6px 0 var(--st-a2)`

// vaporwaveBarBG is the title bar of a window as background layers on the window itself (two lights, a rule under them and three square
// buttons), so it does not depend on the window's layout: a grid that places its items by row would send a pseudo-element to the bottom.
const vaporwaveBarBG = `linear-gradient(var(--st-bg),var(--st-bg)) right .4rem top .4rem/.7rem .7rem no-repeat,linear-gradient(var(--st-bg),var(--st-bg)) right 1.3rem top .4rem/.7rem .7rem no-repeat,linear-gradient(var(--st-bg),var(--st-bg)) right 2.2rem top .4rem/.7rem .7rem no-repeat,linear-gradient(90deg,var(--st-a1),var(--st-a2)) top/100% 1.5rem no-repeat,linear-gradient(var(--st-win),var(--st-win)) 0 1.5rem/100% 2px no-repeat,var(--st-surface)`

func vaporwaveCSS(c *mockCtx) string {
	r := strings.NewReplacer("{{WIN}}", vaporwaveWinCSS, "{{BARBG}}", vaporwaveBarBG,
		"{{SANS}}", fontStacks["sans"], "{{SERIF}}", fontStacks["serif"], "{{MONO}}", fontStacks["mono"],
		"@S", "@st .app.app.shop", "@C", "@st .app.app.cd", "@A", "@st .app.app")
	return r.Replace(vaporwaveBaseCSS + vaporwaveSceneCSS + vaporwaveLandingCSS + vaporwaveShopCSS + vaporwaveCountdownCSS + vaporwaveContentCSS + vaporwaveGameCSS + vaporwaveInnerCSS)
}

const vaporwaveBaseCSS = `
@st{--font:{{SANS}};--vw-serif:{{SERIF}};--vw-mono:{{MONO}};--line:var(--st-line);
background:var(--st-bg);color:var(--st-ink);font-family:var(--font);font-size:1.0625rem;line-height:1.6;min-height:100vh}
@st .app{position:relative;isolation:isolate;overflow-x:clip;background:transparent;color:var(--st-ink)}
@st ::selection{background:var(--st-a1);color:var(--st-on-a1)}
@A h1,@A h2,@A h3{font-family:var(--vw-serif);color:var(--st-ink);text-wrap:balance;overflow-wrap:break-word}
@A h1{font-weight:700;letter-spacing:.01em;line-height:.98;text-transform:uppercase;text-shadow:3px 0 color-mix(in oklab,var(--st-a1) 62%,transparent),-3px 0 color-mix(in oklab,var(--st-a2) 62%,transparent)}
@A h2{font-weight:700;letter-spacing:.02em;line-height:1.05;text-transform:uppercase}
@A h3{font-weight:700;letter-spacing:.01em;line-height:1.2}
@A .lede,@A .sub{color:var(--st-muted)}
@st a:focus-visible,@st button:focus-visible{outline:3px solid var(--st-a3);outline-offset:3px}
@A .btn,@A .lpb,@A .vw-go{display:inline-flex;align-items:center;justify-content:center;min-height:3rem;height:auto;padding:.6rem 1.5rem;border:2px solid var(--st-ink);border-radius:0;background:var(--st-action);color:var(--st-on-action);font-family:var(--vw-mono);font-size:.9375rem;font-weight:700;letter-spacing:.08em;text-transform:uppercase;text-decoration:none;box-shadow:5px 5px 0 var(--st-a2);transition:transform .12s ease,box-shadow .12s ease}
@A .btn:hover,@A .lpb:hover,@A .vw-go:hover{transform:translate(2px,2px);box-shadow:3px 3px 0 var(--st-a2);filter:none}
@A .btn:active,@A .lpb:active,@A .vw-go:active{transform:translate(5px,5px);box-shadow:0 0 0 var(--st-a2)}
@A .btn.ghost{background:transparent;color:var(--st-ink);border-color:var(--st-a2);box-shadow:5px 5px 0 var(--st-a1)}
@A .btn.ghost:hover{background:color-mix(in oklab,var(--st-a2) 18%,transparent);box-shadow:3px 3px 0 var(--st-a1)}
@A .btn.lg{min-height:3.25rem;padding:.65rem 1.75rem;font-size:1rem}
@A .brand i{border-radius:0;background:linear-gradient(135deg,var(--st-a1),var(--st-a2));color:var(--st-on-a1);box-shadow:3px 3px 0 var(--st-bg),3px 3px 0 1px var(--st-win)}
@A .brand span{font-family:var(--vw-serif);font-weight:700;letter-spacing:.06em;text-transform:uppercase}
@A .lp-tb,@A>.tb,@S .sh,@C .cd-ebar{background:color-mix(in oklab,var(--st-bg) 92%,transparent);border-bottom:2px solid var(--st-a2);border-radius:0;box-shadow:0 2px 0 var(--st-a1)}
@A .lp-tb nav a,@A>.tb nav a,@S .sh nav a,@C .cd-elinks a{border-radius:0;color:var(--st-muted);font-family:var(--vw-mono);font-size:.8125rem;font-weight:700;letter-spacing:.1em;text-transform:uppercase;text-decoration:none}
@A .lp-tb nav a:hover,@A>.tb nav a:hover,@S .sh nav a:hover,@C .cd-elinks a:hover{color:var(--st-ink);background:color-mix(in oklab,var(--st-a2) 16%,transparent);box-shadow:none}
@A .lp-tb nav a.on,@A>.tb nav a.on,@S .sh nav a[aria-current],@C .cd-elinks a[aria-current]{color:var(--st-a2t);background:transparent;box-shadow:inset 0 -2px 0 var(--st-a2)}
@A>.tb nav a.on::after{display:none}
@supports not (color:color-mix(in oklab,red,blue)){@A .lp-tb,@A>.tb,@S .sh,@C .cd-ebar{background:var(--st-bg)}}
@media (forced-colors:active){@A .btn,@A .lpb,@A .vw-go{border:1px solid ButtonText}@A .vw-win,@A .pt,@A .plan,@A .product,@A .tile{border:1px solid CanvasText}}
`

const vaporwaveSceneCSS = `
@A{--vw-h:max(100svh,40rem);--vw-z:.7;--vw-hz:calc(var(--vw-z) * 100%)}
@A .vw-scene{position:absolute;z-index:-1;top:0;left:0;right:0;height:var(--vw-h);overflow:hidden;pointer-events:none;background:radial-gradient(circle 26rem at calc(50% + 22rem) calc(var(--vw-h) * var(--vw-z) - 10rem),color-mix(in oklab,var(--st-a1) 38%,transparent),transparent),linear-gradient(180deg,var(--st-sky1) 0%,var(--st-sky2) 42%,var(--st-sky3) var(--vw-hz),var(--st-floor) var(--vw-hz),var(--st-floor) 100%);-webkit-mask-image:linear-gradient(#000 90%,transparent);mask-image:linear-gradient(#000 90%,transparent)}
@A .vw-scene::after{content:"";position:absolute;inset:0;background:repeating-linear-gradient(180deg,rgba(0,0,0,.18) 0 1px,transparent 1px 3px);pointer-events:none}
@A .vw-sun{position:absolute;left:calc(50% + 7rem);top:calc(var(--vw-h) * var(--vw-z) - 24.6rem);width:30rem;aspect-ratio:1;border-radius:50%;background:linear-gradient(180deg,var(--st-a3) 0%,var(--st-a1) 52%,var(--st-sun3) 100%);-webkit-mask-image:linear-gradient(180deg,#000 0 46%,transparent 46% 50%,#000 50% 57%,transparent 57% 62%,#000 62% 68%,transparent 68% 74%,#000 74% 79%,transparent 79% 86%,#000 86% 90%,transparent 90%);mask-image:linear-gradient(180deg,#000 0 46%,transparent 46% 50%,#000 50% 57%,transparent 57% 62%,#000 62% 68%,transparent 68% 74%,#000 74% 79%,transparent 79% 86%,#000 86% 90%,transparent 90%)}
@A .vw-glow{position:absolute;left:0;right:0;top:calc(var(--vw-h) * var(--vw-z) - 10rem);height:13rem;background:radial-gradient(ellipse 50% 62% at 72% 78%,color-mix(in oklab,var(--st-a1) 60%,transparent),transparent 72%)}
@A .vw-floor{position:absolute;left:0;right:0;top:var(--vw-hz);bottom:0;overflow:hidden;perspective:22rem;perspective-origin:50% 0;border-top:2px solid var(--st-a2);background:var(--st-floor)}
@A .vw-floor i{position:absolute;left:-60%;right:-60%;top:0;height:260%;transform-origin:50% 0;transform:rotateX(74deg);background:linear-gradient(90deg,color-mix(in oklab,var(--st-a2) 30%,transparent) 0 2px,transparent 2px) 0 0/6rem 6rem,linear-gradient(180deg,color-mix(in oklab,var(--st-a2) 30%,transparent) 0 2px,transparent 2px) 0 0/6rem 6rem,repeating-conic-gradient(var(--st-tile) 0 25%,var(--st-floor) 0 50%) 0 0/12rem 12rem}
@A .vw-palm{position:absolute;bottom:calc(var(--vw-h) * (1 - var(--vw-z)) - .25rem);fill:var(--st-deep);stroke:var(--st-deep)}
@A .vw-palm.a{right:1rem;width:9rem;height:15rem}
@A .vw-palm.b{left:calc(50% - 5rem);width:7rem;height:11rem}
@A .vw-col{position:absolute;bottom:calc(var(--vw-h) * (1 - var(--vw-z)) - 2.5rem);left:calc(50% + 1.5rem);width:5rem;height:17rem;fill:var(--st-ink);opacity:.92}
@A .vw-col .sh{fill:var(--st-win);opacity:.55}
@A .vw-col .fl{fill:none;stroke:var(--st-win);stroke-width:1;opacity:.7}
@media (prefers-reduced-motion:no-preference){
@A .vw-floor i{animation:vw-floor 6.4s linear infinite}
@keyframes vw-floor{to{background-position:0 12rem,0 12rem,0 12rem}}
}
@media (max-width:820px){
@A{--vw-h:58rem;--vw-z:.37}
@A .vw-scene{background:radial-gradient(circle 14rem at 50% calc(var(--vw-h) * var(--vw-z) - 6rem),color-mix(in oklab,var(--st-a1) 38%,transparent),transparent),linear-gradient(180deg,var(--st-sky1) 0%,var(--st-sky2) 20%,var(--st-sky3) var(--vw-hz),var(--st-floor) var(--vw-hz),var(--st-floor) 100%)}
@A .vw-sun{left:calc(50% - 8rem);width:16rem;top:calc(var(--vw-h) * var(--vw-z) - 13rem)}
@A .vw-col{display:none}
@A .vw-palm.a{right:.5rem;width:6rem;height:10rem}
@A .vw-palm.b{left:.5rem;width:5rem;height:7rem}
}
`

const vaporwaveLandingCSS = `
@A .lp-tb{position:relative;z-index:2;margin:0;padding:.75rem var(--gutter);min-height:4.5rem}
@A .lp-tb .tbr .lp-next{border:2px solid var(--st-a2);border-radius:0;color:var(--st-a2t);font-family:var(--vw-mono);font-size:.8125rem;font-weight:700;letter-spacing:.1em;text-transform:uppercase;box-shadow:none;background:transparent}
@A .lp-mn{padding-top:0}
@A .vw-hero{display:grid;grid-template-columns:minmax(0,1.1fr) minmax(0,1fr);gap:2rem;align-items:center;min-height:calc(var(--vw-h) - 4.5rem - 3.2rem);padding:0}
@A .vw-copy{display:flex;flex-direction:column;align-items:flex-start;gap:1.5rem}
@A .vw-copy h1{margin:0;max-width:13ch;font-size:clamp(2.75rem,6.2vw,6rem)}
@A .vw-copy .lede{max-width:30rem;margin:0;color:var(--st-muted);font-size:1.1875rem;line-height:1.55}
@A .vw-copy .btn{margin-top:.5rem}
@A .vw-stage{position:relative;display:flex;justify-content:center;align-self:center}
@A .vw-win{position:relative;width:min(100%,24rem);{{WIN}}}
@A .vw-bar{display:flex;align-items:center;min-height:1.75rem;padding:.15rem 5.4rem .15rem .75rem;border-bottom:2px solid var(--st-win);background:linear-gradient(var(--st-bg),var(--st-bg)) right .4rem center/.7rem .7rem no-repeat,linear-gradient(var(--st-bg),var(--st-bg)) right 1.3rem center/.7rem .7rem no-repeat,linear-gradient(var(--st-bg),var(--st-bg)) right 2.2rem center/.7rem .7rem no-repeat,linear-gradient(90deg,var(--st-a1),var(--st-a2));color:var(--st-on-a2)}
@A .vw-bar span{overflow:hidden;font-family:var(--vw-mono);font-size:.75rem;font-weight:700;letter-spacing:.08em;line-height:1.5;text-overflow:ellipsis;text-transform:uppercase;white-space:nowrap}
@A .vw-body{padding:1.25rem 1.25rem 1.5rem}
@A .vw-body .v{margin:0;font-family:var(--vw-serif);font-size:3.5rem;font-weight:700;line-height:1;overflow-wrap:anywhere;text-shadow:2px 0 color-mix(in oklab,var(--st-a1) 62%,transparent),-2px 0 color-mix(in oklab,var(--st-a2) 62%,transparent)}
@A .vw-body .v.long{font-size:2.5rem;line-height:1.05}
@A .vw-body .v.longer{font-size:1.75rem;line-height:1.1}
@A .vw-body .line{height:2px;margin:1rem 0;background:repeating-linear-gradient(90deg,var(--st-win) 0 6px,transparent 6px 12px)}
@A .vw-body .k{margin:0;color:var(--st-muted);font-family:var(--vw-mono);font-size:.8125rem;line-height:1.4}
@A .vw-body .v2{margin:.25rem 0 0;font-weight:700;line-height:1.3}
@A .vw-ticker{position:absolute;top:calc(var(--vw-h) - 3.1rem);left:0;right:0;display:flex;flex-wrap:nowrap;gap:0;margin:0;padding:.7rem 0;overflow:hidden;list-style:none;border-block:2px solid var(--st-ink);background:var(--st-a2);color:var(--st-on-a2)}
@A .vw-ticker .run{flex:none;list-style:none}
@A .vw-ticker .run>ul{display:flex;flex-wrap:nowrap;list-style:none}
@A .vw-ticker .run li{flex:none;max-width:none;padding:0 1.5rem;color:var(--st-on-a2);font-family:var(--vw-mono);font-size:.875rem;font-weight:700;letter-spacing:.1em;text-transform:uppercase;white-space:nowrap}
@A .vw-ticker .run li::after{content:"";display:inline-block;width:.45rem;height:.45rem;margin-left:1.5rem;background:var(--st-on-a2);transform:translateY(-.1em) rotate(45deg)}
@media (prefers-reduced-motion:no-preference){
@A .vw-ticker{animation:none}
@A .vw-ticker .run{animation:vw-tick 28s linear infinite}
@keyframes vw-tick{to{transform:translateX(-100%)}}
}
@A .points,@A .plans{gap:1.75rem}
@A .points .pt,@A .plans .plan{position:relative;min-height:0;padding:2.9rem 1.25rem 1.25rem;gap:.75rem;{{WIN}};background:{{BARBG}};color:var(--st-ink)}
@A .points .pt:nth-child(3n+2),@A .plans .plan:nth-child(3n+2){box-shadow:6px 6px 0 var(--st-a1)}
@A .points .pt:nth-child(3n+3),@A .plans .plan:nth-child(3n+3){box-shadow:6px 6px 0 var(--st-a3)}
@A .points .pt .idx{display:none}
@A .points .pt h3{font-size:1.375rem;text-transform:uppercase;letter-spacing:.03em}
@A .points .pt p{margin:0;padding-top:0;color:var(--st-muted);font-size:1rem}
@A .plans .plan h3{color:var(--st-muted);font-family:var(--vw-mono);font-size:.9375rem;letter-spacing:.08em;text-transform:uppercase}
@A .plans .plan .price{font-family:var(--vw-serif);font-size:3.25rem;font-weight:700;line-height:1;letter-spacing:0}
@A .per{color:var(--st-muted);font-size:.9375rem}
@A .plans .plan p{margin-bottom:auto;color:var(--st-muted)}
@A .plans .plan .btn.ghost{margin-top:1rem}
@A .lp-head{position:relative;padding-top:clamp(3rem,6vw,5rem)}
@A .lp-head h1{font-size:clamp(2.5rem,1.2rem + 5vw,4.75rem)}
@A .lp-head .lede{font-size:1.1875rem}
@A .lp-head .btn{margin-top:.5rem}
@A .lp-end{gap:1.5rem;align-items:stretch}
@A .lp-big{padding:clamp(1.5rem,4vw,2.5rem) 0;background:transparent;border-top:2px solid var(--st-a2)}
@A .lp-big h2{font-size:clamp(2rem,1.2rem + 3.2vw,3.5rem)}
@A .lp-cta{background:transparent;padding:0}
@A .lp-cta .lpb{position:static;height:auto;padding:.65rem 1.75rem;background:var(--st-action);color:var(--st-on-action);font-size:1rem;text-align:center}
@A .lp-cta .lpb::after{display:none}
@A .lp-cta .ic{display:none}
@A .lp-art{display:none}
@A .lp-links{padding:1.25rem 0;background:transparent;border-top:2px solid var(--st-line)}
@A .lp-links nav a,@st .lp-foot nav a{color:var(--st-muted);font-family:var(--vw-mono);font-size:.8125rem;letter-spacing:.1em;text-transform:uppercase}
@A .lp-links nav a.on,@st .lp-foot nav a.on{color:var(--st-a2t)}
@A .lp-fine{color:var(--st-muted);font-family:var(--vw-mono);font-size:.8125rem}
@media (max-width:820px){
@A .vw-hero{grid-template-columns:minmax(0,1fr);gap:2rem;min-height:0;padding:13rem 0 2.5rem}
@A .vw-copy h1{max-width:none;font-size:clamp(2.5rem,12vw,3.5rem)}
@A .vw-win{width:100%}
@A .vw-ticker{position:relative;top:auto;left:auto;right:auto;margin:0 calc(var(--gutter) * -1)}
}
`

const vaporwaveShopCSS = `
@S>*{--rule:var(--st-line);--fm:var(--st-muted);--bn:transparent}
@S .ann{min-height:0;background:var(--st-a2);color:var(--st-on-a2)}
@S .ann p{font-family:var(--vw-mono);font-size:.8125rem;font-weight:700;letter-spacing:.1em;text-transform:uppercase}
@S .sh{position:relative;z-index:2;background:transparent;border-bottom:0;box-shadow:none}
@S .wm{font-family:var(--vw-serif);font-size:1.0625rem;font-weight:700;letter-spacing:.06em;text-transform:uppercase}
@S .bag b{background:var(--st-a1);color:var(--st-on-a1);border-radius:0}
@S .sp{padding:clamp(3rem,6vw,5rem) 0 2.5rem;align-items:flex-end;text-align:left}
@S .sp h1{font-size:clamp(2.5rem,1.3rem + 4.4vw,4.75rem);line-height:.98;letter-spacing:.01em;text-transform:uppercase}
@S .sp .hd{max-width:calc(50% + 4rem)}
@S .sp .sub{max-width:32rem;margin-top:1rem;color:var(--st-muted);font-size:1.1875rem;line-height:1.5}
@S .tbar{margin-bottom:1.5rem;min-height:0;gap:.75rem 1.5rem}
@S .tf{padding:.4rem .9rem;border:2px solid var(--st-line);border-radius:0;background:color-mix(in oklab,var(--st-bg) 82%,transparent);font-family:var(--vw-mono);font-size:.8125rem;letter-spacing:.04em;text-transform:uppercase}
@S .lb,@S .cnt{color:var(--st-muted);font-family:var(--vw-mono);font-size:.8125rem}
@S .shelf{gap:1.75rem}
@S .product{justify-self:stretch;padding:2.9rem 1.25rem 1.25rem;overflow:visible;text-align:left;{{WIN}};background:{{BARBG}}}
@S .product:nth-child(3n+2){box-shadow:6px 6px 0 var(--st-a1)}
@S .product:nth-child(3n+3){box-shadow:6px 6px 0 var(--st-a3)}
@S .product>.plate{margin:0;aspect-ratio:16/10;border:2px solid var(--st-win);border-radius:0;background:linear-gradient(180deg,var(--st-sky2) 0 58%,var(--st-a1) 58% 60%,var(--st-floor) 60%)}
@S .product:nth-child(3n+2)>.plate{background:linear-gradient(180deg,var(--st-sky1) 0 58%,var(--st-a2) 58% 60%,var(--st-tile) 60%)}
@S .product:nth-child(3n+3)>.plate{background:linear-gradient(180deg,var(--st-sky3) 0 58%,var(--st-a3) 58% 60%,var(--st-floor) 60%)}
@S .plate.pa svg{inset:4%;width:92%;height:92%}
@S .product>h3{margin:1rem 0 0;font-size:1.25rem;text-transform:uppercase;letter-spacing:.03em;max-width:none}
@S .product>.t{display:block;margin:.35rem 0 0;color:var(--st-muted);font-size:1rem}
@S .product>.cost{margin:.75rem 0 0;font-family:var(--vw-serif);font-size:1.5rem;font-weight:700;font-variant-numeric:tabular-nums}
@S .product>footer{margin:1rem 0 0}
@S .product>footer .btn{width:auto;min-height:2.75rem;padding:.5rem 1.25rem}
@S .badge{background:var(--st-a3);color:var(--st-on-a3);border-radius:0;font-family:var(--vw-mono);font-weight:700;letter-spacing:.08em;text-transform:uppercase}
@S .qa{background:var(--st-surface);color:var(--st-ink);border-radius:0;box-shadow:inset 0 0 0 2px var(--st-win)}
@S .pdx{gap:2rem;align-items:start;border:0;grid-template-columns:minmax(0,1.1fr) minmax(0,1fr);padding-top:2rem}
@S .gal{padding:0;border:0;gap:.75rem}
@S .gal .plate.pa{border:2px solid var(--st-win);border-radius:0;background:linear-gradient(180deg,var(--st-sky2) 0 58%,var(--st-a1) 58% 60%,var(--st-floor) 60%)}
@S .gal .main{border-radius:0;aspect-ratio:4/3}
@S .info{padding:0 0 0 2rem;border:0;border-left:2px solid var(--st-a2);gap:1rem;background:transparent}
@S .info h1{font-size:clamp(2rem,1.2rem + 3vw,3.5rem);line-height:1;text-transform:uppercase}
@S .info .eyb{color:var(--st-muted);font-family:var(--vw-mono);font-size:.8125rem;letter-spacing:.06em;text-transform:none}
@S .pdx .cost{font-family:var(--vw-serif);font-size:2rem;font-weight:700;font-variant-numeric:tabular-nums}
@S .pill span{border-color:var(--st-line);border-radius:0;color:var(--st-ink);font-family:var(--vw-mono);font-size:.875rem}
@S .pill:has(input:checked) span{border-color:var(--st-ink);background:var(--st-a1);color:var(--st-on-a1)}
@S .qty,@S .lq{border:2px solid var(--st-line);border-radius:0;background:transparent}
@S .buyrow .btn{min-height:3.25rem}
@S .btn.now{background:var(--st-action);color:var(--st-on-action)}
@S .dv,@S .accs,@S .acc{border-color:var(--st-line)}
@S .acc p{color:var(--st-muted)}
@S .cartx{gap:1.5rem}
@S .lines{border-top:2px solid var(--st-a2);padding:0}
@S .th{border-bottom-color:var(--st-line);color:var(--st-muted);font-family:var(--vw-mono);font-size:.8125rem;letter-spacing:.06em;text-transform:uppercase}
@S .line{border-color:var(--st-line)}
@S .line .plate{border-radius:0;background:linear-gradient(180deg,var(--st-sky2) 0 58%,var(--st-a1) 58% 60%,var(--st-floor) 60%)}
@S .sumpanel{position:static;align-self:start;justify-self:stretch;width:auto;padding:1.5rem;border:0;border-top:2px solid var(--st-a1);background:var(--st-surface);text-align:left}
@S .sumtot{justify-content:space-between}
@S .sumtot span,@S .sumtot b{font-family:var(--vw-serif);font-size:1.5rem;font-weight:700}
@S .note{color:var(--st-muted)}
@S .rel h2{text-transform:uppercase}
@S .rc .plate{border-radius:0;background:linear-gradient(180deg,var(--st-sky2) 0 58%,var(--st-a2) 58% 60%,var(--st-floor) 60%)}
@S .sf{width:calc(100% - 2*var(--gutter));max-width:75rem;margin:4rem auto 0;padding:0 0 2rem;background:transparent;color:var(--st-ink)}
@S .fg{border-top:2px solid var(--st-a2);padding:2rem 0;gap:2rem}
@S .fh{font-family:var(--vw-mono);font-size:.875rem;font-weight:700;letter-spacing:.08em;text-transform:uppercase}
@S .fc,@S .fs,@S .fsub{color:var(--st-muted)}
@S .fs{border-top-color:var(--st-line)}
@S .nlf{border:2px solid var(--st-line);border-radius:0;color:var(--st-muted);background:transparent}
@S .nl,@S .nlf{letter-spacing:0;text-transform:none}
@media (max-width:640px){@S .pdx{grid-template-columns:minmax(0,1fr)}@S .info{padding-left:0;border-left:0}}
`

const vaporwaveCountdownCSS = `
@C{--cd-pad:clamp(1.25rem,4vw,2rem)}
@C .cd-dots{display:none}
@C .cd-ebar{position:relative;z-index:2;margin:0;padding:.75rem var(--cd-pad)}
@C .cd-mono span{color:var(--st-ink);font-family:var(--vw-serif);font-size:1.0625rem;font-weight:700;letter-spacing:.06em;text-transform:uppercase}
@C .cd-ebar .btn,@C .btn.lg{min-height:2.75rem;padding:.5rem 1.25rem;font-size:.8125rem}
@C .vw-cd{position:relative;display:grid;grid-template-columns:minmax(0,1.1fr) minmax(0,1fr);gap:2rem;align-items:center;max-width:75rem;min-height:calc(var(--vw-h) - 4.5rem);margin:0 auto;padding:2rem var(--cd-pad) 4rem}
@C .vw-cd .vw-copy{display:flex;flex-direction:column;align-items:flex-start;gap:1.5rem}
@C .vw-cd h1.display,@C .vw-cd h1.display.plain{max-width:100%;margin:0;font-size:clamp(3rem,6.2vw,5.5rem);font-weight:700;letter-spacing:.01em;line-height:.98;text-transform:uppercase}
@C .vw-cd h1 .nm.j{margin:0;font-size:.5em;font-style:normal;font-weight:700}
@C .vw-cd .lede,@C .lede{max-width:30rem;color:var(--st-muted);font-size:1.1875rem;font-style:normal;line-height:1.55}
@C .vw-pill,@A .vw-pill{display:inline-flex;align-items:center;margin:0;padding:.3rem .75rem;border:2px solid var(--st-a2);background:var(--st-bg);color:var(--st-ink);font-family:var(--vw-mono);font-size:.8125rem;font-weight:700;line-height:1.4;letter-spacing:.06em;text-transform:none}
@C .cd-begin{min-height:3rem;padding:.6rem 1.5rem}
@C .vw-stage{position:relative;display:flex;justify-content:center;align-self:end;padding-bottom:1.5rem}
@C .vw-win{width:min(100%,27rem)}
@C .vw-bar .cd-date{margin:0}
@C .vw-body .clk{gap:1rem}
@C .clock{max-width:none;padding:0;border:0;gap:0}
@C .clock>div{padding:0 .6rem}
@C .clock>div:first-child{padding-left:0}
@C .clock>div+div::before{top:.25rem;bottom:.25rem;height:auto;background:var(--st-line)}
@C .clock b{font-family:var(--vw-serif);font-size:clamp(2rem,4vw,3.25rem);font-weight:700;letter-spacing:0;text-shadow:2px 0 color-mix(in oklab,var(--st-a1) 62%,transparent),-2px 0 color-mix(in oklab,var(--st-a2) 62%,transparent)}
@C .clock span{margin-top:.5rem;color:var(--st-muted);font-family:var(--vw-mono);font-size:.75rem;letter-spacing:.06em;text-transform:uppercase}
@C .when{color:var(--st-muted);font-family:var(--vw-mono);font-size:.8125rem;font-style:normal}
@C .cd-ch{display:grid;grid-template-columns:minmax(0,15rem) minmax(0,1fr);gap:1.5rem 3rem;width:calc(100% - 2*var(--cd-pad));max-width:75rem;margin:2rem auto 0;padding:2.5rem 0;border:0;border-top:2px solid var(--st-a2);background:transparent}
@C .cd-side .lbl{display:none}
@C .cd-side h2,@C .cd h1.cd-t{font-size:clamp(1.75rem,3.6vw,2.75rem);line-height:1.05;text-transform:uppercase}
@C .cd-side .lbl:last-child{display:block;color:var(--st-muted);font-family:var(--vw-mono);font-size:.8125rem;letter-spacing:.04em;text-transform:none}
@C .sched .t{color:var(--st-a2t);font-family:var(--vw-mono);font-size:1rem;font-weight:700;letter-spacing:.04em;text-transform:none}
@C .sched .rt b{font-family:var(--vw-serif);font-size:1.375rem;font-weight:700}
@C .sched .rt small{color:var(--st-muted);font-size:1rem;font-style:normal}
@C .sched .meta{color:var(--st-muted);font-size:.9375rem;letter-spacing:0;text-transform:none}
@C .row{border-color:var(--st-line)}
@C .cd-sign{margin-top:3rem;border-top:2px solid var(--st-line)}
@C .cd-sign b{font-family:var(--vw-serif);font-size:1.75rem;font-style:normal;font-weight:700;letter-spacing:.02em;text-transform:uppercase}
@C .cd-sign span,@C .cd-foot{color:var(--st-muted);font-family:var(--vw-mono);font-size:.8125rem;letter-spacing:.04em;text-transform:none}
@C .cd-foot{width:calc(100% - 2*var(--cd-pad));max-width:75rem}
@C .inp{border:2px solid var(--st-line);border-radius:0;background:var(--st-bg);color:var(--st-ink)}
@C .fld .lbl{color:var(--st-ink);font-family:var(--vw-mono);font-size:.8125rem;letter-spacing:.06em;text-transform:uppercase}
@C .cd-choice{border:2px solid var(--st-line);border-radius:0;background:transparent}
@C .cd-choice[aria-pressed=true]{border-color:var(--st-a2);box-shadow:4px 4px 0 var(--st-a1)}
@media (max-width:820px){
@C .vw-cd{grid-template-columns:minmax(0,1fr);min-height:0;padding-top:13rem}
@C .vw-cd h1.display,@C .vw-cd h1.display.plain{font-size:clamp(2.5rem,12vw,3.5rem)}
@C .cd-ch{grid-template-columns:minmax(0,1fr);padding:1.5rem 0}
@C .clock>div{padding:0 .35rem}
}
`

const vaporwaveContentCSS = `
@A>.tb{position:relative;z-index:2;margin:0;padding:.75rem var(--gutter);border-radius:0;height:auto;mask:none;animation:none}
@A .sq,@A .ctl.srch,@A .idx .ctl{border:2px solid var(--st-line);border-radius:0;background:transparent;color:var(--st-ink);font-family:var(--vw-mono);font-size:.8125rem}
@A .vw-bh,@A .vw-pfh,@A .vw-gh{display:flex;flex-direction:column;align-items:flex-start;gap:1.25rem;padding:clamp(3rem,6vw,5rem) 0 2.5rem}
@A .vw-gh h1{margin:0;font-size:clamp(2.5rem,1.4rem + 4.4vw,4.5rem)}
@A .vw-gh .sub{margin:0;max-width:34rem;font-size:1.1875rem}
@A .vw-scene.s{top:auto;--vw-h:31rem;--vw-z:.78}
@A .vw-scene.s .vw-sun{left:calc(50% + 12rem);top:1.5rem;width:12rem}
@A .vw-scene.s::before{content:"";position:absolute;inset:0;z-index:1;background:linear-gradient(180deg,transparent 0,color-mix(in oklab,var(--st-bg) 90%,transparent) 42%,color-mix(in oklab,var(--st-bg) 90%,transparent) 100%)}
@A .vw-scene.s.g{--vw-h:23rem}
@A .vw-bh>*,@A .vw-pfh>*,@A .vw-gh>*{max-width:calc(50% + 4rem)}
@A .bp .bh h1,@A .bp .bh .lede{display:block;margin:0;font-family:var(--vw-serif)}
@A .bp .bh h1{font-size:clamp(2.5rem,1.4rem + 4.6vw,4.75rem);line-height:.98}
@A .bp .bh .lede{max-width:34rem;color:var(--st-muted);font-family:var(--font);font-size:1.1875rem;font-weight:400;line-height:1.6}
@A .bp .acts-row .btn{border-radius:0}
@A .bp .fr{margin-top:2rem;padding:1.5rem 0;gap:1.5rem;border:0;border-block:2px solid var(--st-a2);background:transparent}
@A .bp .fr .pl,@A .bp .cards .pl,@A .bp .ar>.pl{border:2px solid var(--st-win);border-radius:0}
@A .bp .fr .ft{padding-top:1rem;border-top:0;font-family:var(--font)}
@A .bp .fr h2{max-width:none;font-size:clamp(1.5rem,2.4vw,2rem)}
@A .bp .fr .deck{max-width:24rem;color:var(--st-muted);font-size:1.0625rem}
@A .mr{color:var(--st-muted);font-family:var(--vw-mono);font-size:.8125rem}
@A .bp .stat{border-bottom-color:var(--st-line);color:var(--st-muted);font-family:var(--vw-mono);font-size:.8125rem;letter-spacing:.04em;text-transform:none}
@A .bp .stat b{color:var(--st-ink);font-weight:700}
@A .bp .idx{margin-top:3rem}
@A .bp .cards{margin-top:1.5rem;gap:1.75rem}
@A .bp .story{padding:0 0 1rem;border:0;border-bottom:2px solid var(--st-line);background:transparent}
@A .bp .story :is(h2,h3){max-width:none;margin-top:1rem;font-family:var(--vw-serif);font-size:1.375rem;font-weight:700}
@A .bp .story .deck{color:var(--st-muted)}
@A .bp .pl,@A .tile .pl,@A .hero-plate{background:linear-gradient(180deg,var(--st-sky2) 0 58%,var(--st-a1) 58% 60%,var(--st-floor) 60%)}
@A .bp .story:nth-child(3n+2) .pl,@A .tile:nth-child(3n+2) .pl{background:linear-gradient(180deg,var(--st-sky1) 0 58%,var(--st-a2) 58% 60%,var(--st-tile) 60%)}
@A .bp .story:nth-child(3n+3) .pl,@A .tile:nth-child(3n+3) .pl{background:linear-gradient(180deg,var(--st-sky3) 0 58%,var(--st-a3) 58% 60%,var(--st-floor) 60%)}
@A .pl>*,@A .pl svg{mix-blend-mode:soft-light}
@A .bp .bf{margin:4rem 0 0;padding:2rem 0 0;border-top:2px solid var(--st-a2);background:transparent;color:var(--st-muted)}
@A .bp .bf>span{color:var(--st-ink);font-weight:700}
@A .bp .toc{height:auto;margin:1.5rem 0 0;padding:.5rem 1rem;border:2px solid var(--st-line);border-radius:0;background:transparent;font-family:var(--vw-mono);font-size:.8125rem;color:var(--st-muted)}
@A .bp .ar{padding:2rem 0;margin-top:1.5rem;border:0;border-top:2px solid var(--st-a2);background:transparent}
@A .bp .ah{align-items:flex-start;text-align:left}
@A .bp .ah h1{font-family:var(--vw-serif);font-size:clamp(2rem,1.3rem + 3vw,3.5rem);line-height:1}
@A .bp .copy,@A .bp .thr{font-family:var(--font)}
@A .bp .copy p{color:var(--st-ink);font-size:1.125rem;line-height:1.65}
@A .copy .note{font-style:normal;color:var(--st-muted)}
@A .bp .copy h2{font-family:var(--vw-serif)}
@A .copy .eyb{color:var(--st-muted);font-family:var(--vw-mono);font-size:.8125rem;letter-spacing:.04em;text-transform:none}
@A .bp .side dt{font-weight:700}
@A .bp .side dd{color:var(--st-muted)}
@A .bp .side>div,@A .thread.thr{border-color:var(--st-line)}
@A .bp .acts-row.thr{margin-top:1.5rem}
@A .ps h1.display{font-size:clamp(2.5rem,1.4rem + 4.6vw,4.75rem);line-height:.98}
@A .ps .pfd{display:flex;flex-wrap:wrap;align-items:center;justify-content:flex-start;gap:1.5rem 2rem;margin-top:0}
@A .ps .cnt{max-width:34rem;color:var(--st-muted);font-size:1.1875rem;line-height:1.5}
@A .ps .work{margin-top:2.5rem;gap:1.75rem}
@A .ps .tile{padding:2.9rem 1.25rem 1.25rem;{{WIN}};background:{{BARBG}}}
@A .ps .tile:nth-child(3n+2){box-shadow:6px 6px 0 var(--st-a1)}
@A .ps .tile:nth-child(3n+3){box-shadow:6px 6px 0 var(--st-a3)}
@A .ps .tile .pl{border:2px solid var(--st-win);border-radius:0}
@A .ps .tile h2{margin-top:1rem;font-size:1.375rem;text-transform:uppercase}
@A .ps .tile p{max-width:none;color:var(--st-muted)}
@A .ps .tile .stamp{margin-top:.5rem;color:var(--st-ink);font-family:var(--vw-mono);font-weight:700;font-variant-numeric:tabular-nums}
@A .ps[data-dark] .pl{border-color:var(--st-win)}
@A .tags li{border-radius:0;border:2px solid var(--st-line);background:transparent;color:var(--st-muted);padding:.15rem .7rem;font-family:var(--vw-mono);font-size:.8125rem}
@A .facts{padding:1.5rem 0;border:0;border-top:2px solid var(--st-a2);background:transparent}
@A .facts>div{border-bottom:2px solid var(--st-line)}
@A .facts dt{color:var(--st-muted)}
@A .pff{margin:4rem 0 0;padding:2rem 0 0;border-top:2px solid var(--st-a2);background:transparent;color:var(--st-ink)}
@A .pff .fw text{fill:var(--st-muted);font-family:var(--vw-serif);opacity:.22}
@A .pff a,@A .pff .fl span{color:var(--st-muted)}
@A .pff a:hover{color:var(--st-ink)}
@A .wd{border:2px solid var(--st-line);border-radius:0;background:var(--st-bg);color:var(--st-ink);box-shadow:4px 4px 0 var(--st-a2)}
@media (max-width:40rem){
@A>.tb{flex-wrap:wrap;row-gap:.5rem}
@A>.tb .brand{margin-right:auto}
@A>.tb nav{order:3;flex:1 0 100%;margin-inline:0;overflow-x:auto}
}
@media (max-width:820px){
@A .vw-scene.s,@A .vw-scene.s.g{--vw-h:34rem;--vw-z:.3;background:linear-gradient(180deg,var(--st-sky1) 0%,var(--st-sky2) 20%,var(--st-sky3) var(--vw-hz),var(--st-floor) var(--vw-hz),var(--st-floor) 100%)}
@A .vw-scene.s .vw-sun{left:calc(50% - 4rem);width:9rem;top:.5rem}
@A .vw-bh,@A .vw-pfh,@A .vw-gh,@S .vw-sp{padding-top:10.5rem}
@A .vw-bh>*,@A .vw-pfh>*,@A .vw-gh>*,@S .sp .hd{max-width:none}
}
`

const vaporwaveGameCSS = `
@A .gm{gap:1.75rem}
@A .board{padding:0;gap:.5rem}
@A .cell{border:2px solid var(--st-win);border-radius:0;background:var(--st-tile);box-shadow:none}
@A .cell.lit{background:linear-gradient(180deg,var(--st-a3),var(--st-a1));border-color:var(--st-ink);box-shadow:4px 4px 0 var(--st-a2)}
@A .gm .ctl{padding:1.25rem 0 0;border:0;border-top:2px solid var(--st-a2);background:transparent}
@A .hud .big{font-family:var(--vw-serif);font-size:2rem;font-weight:700;letter-spacing:0}
@A .rank{color:var(--st-a2t);font-family:var(--vw-mono)}
@A .bar{height:.75rem;border:2px solid var(--st-line);border-radius:0;background:transparent}
@A .bar i{border-radius:0;background:linear-gradient(90deg,var(--st-a1),var(--st-a2))}
@A .gcard p{color:var(--st-muted)}
@A .ph h1{font-size:clamp(2.5rem,1.4rem + 4.4vw,4.5rem)}
@A .ph .eyb,@A .ph .sub{color:var(--st-muted)}
`

// vaporwaveInnerCSS is the dusk a page without an opening scene keeps: a band of sky behind its heading, a teal horizon under it and half a
// striped sun sinking into the line. The pages that draw a scene of their own (every opening) are left alone.
const vaporwaveInnerCSS = `
@A:not(:has(.vw-scene))::before{content:"";position:absolute;z-index:-1;top:0;left:0;right:0;height:17rem;border-bottom:1px solid color-mix(in oklab,var(--st-a2) 28%,transparent);background:repeating-linear-gradient(180deg,rgba(0,0,0,.18) 0 1px,transparent 1px 3px),radial-gradient(ellipse 40% 50% at 82% 100%,color-mix(in oklab,var(--st-a1) 14%,transparent),transparent),linear-gradient(180deg,var(--st-sky1),var(--st-sky2) 60%,color-mix(in oklab,var(--st-sky3) 40%,var(--st-bg)));pointer-events:none}
@A:not(:has(.vw-scene))::after{content:"";position:absolute;z-index:-1;top:9.8rem;left:calc(50% + 17rem);width:9rem;aspect-ratio:1;border-radius:50%;opacity:.22;background:linear-gradient(180deg,var(--st-a3) 0%,var(--st-a1) 52%,var(--st-sun3) 100%);-webkit-mask-image:linear-gradient(180deg,#000 0 46%,transparent 46% 50%,#000 50% 57%,transparent 57% 62%,#000 62% 68%,transparent 68% 74%,#000 74% 79%,transparent 79% 86%,#000 86% 90%,transparent 90%);mask-image:linear-gradient(180deg,#000 0 46%,transparent 46% 50%,#000 50% 57%,transparent 57% 62%,#000 62% 68%,transparent 68% 74%,#000 74% 79%,transparent 79% 86%,#000 86% 90%,transparent 90%);clip-path:inset(0 0 22% 0);pointer-events:none}
@media (max-width:820px){
@A:not(:has(.vw-scene))::before{height:15rem}
@A:not(:has(.vw-scene))::after{top:2.5rem;left:auto;right:1.5rem;width:7rem;opacity:.16}
}
`
