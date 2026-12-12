package ui

import (
	"fmt"
	"math"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Soft illustration: a warm, friendly page after the Good Creature and NovaraAI golden designs (design/mock-references/art-styles.md,
// section 2 and the recipe in section 5). A light ground with a cream arch holding one line-drawn mascot, three white cards floating
// round it, a deep panel with white text, a deep pill for the one action, and a headline set in a light weight. The mascot is two or
// three shapes in a single rounded stroke over a soft fill, never a gradient or a photograph; the sparkles are the same stroke.
//
// The colours come from the project: the ground is its background, the cards its surface, the deep panel and the action are its primary
// (or secondary) drawn down to a tone that carries white text, the line of the drawings is its primary fitted to 3:1 on the ground, and
// the soft fill is its accent at a pale tone. Nothing is a hex the project did not give, except where a guard fits it.

func init() {
	registerStyle(artStyle{
		ID:     "soft-illustration",
		Tokens: softTokens,
		CSS:    softCSS,
		Heroes: map[string]func(c *mockCtx) string{
			"landing":   softLandingHero,
			"shop":      softShopHero,
			"countdown": softCountdownHero,
			"blog":      softBlogHero,
			"portfolio": softPortfolioHero,
			"game":      softGameHero,
		},
		Allow: map[slopRule]string{
			slopCards:  "the style is white cards with a soft shadow floating round one illustration, and a deep panel; rows stay hairlines and only things a person acts on or reads as a unit are cards",
			slopArrows: "not the style's: the shop's calm flavour and the blog's paper flavour draw their own chrome (pager, filter chevrons, newsletter go-arrow) that the house look draws as other flavours; no hero, button or link of this style adds an arrow",
			slopTilt:   "not the style's: the shop's product drawings and the blog's and portfolio's plate art carry rotated shapes in the template's own inline SVG; the style's CSS tilts nothing",
		},
	})
}

// ---------- tokens ----------

// softLum is the WCAG relative luminance of a colour, read back from its contrast against black.
func softLum(hex string) float64 { return rolecontext.Contrast(hex, "#000000")*.05 - .05 }

// softAtLum is the hue at the lightness where its relative luminance reaches lum.
func softAtLum(h, s, lum float64) string {
	lo, hi := .02, .98
	for range 24 {
		mid := (lo + hi) / 2
		if softLum(hexOfHSL(math.Mod(h+360, 360)/360, s, mid)) > lum {
			hi = mid
		} else {
			lo = mid
		}
	}
	return hexOfHSL(math.Mod(h+360, 360)/360, s, (lo+hi)/2)
}

// softTokens draws the project's light palette as the soft page: its ground and surface kept (the surface lifted to white when it is
// darker than the ground), a cream a step warmer than the ground, a deep panel and action from its primary at a luminance white reads on
// at 12:1, a line for the drawings from its primary at 3:1 on the cream, and a pale fill from its accent.
func softTokens(th rolecontext.MockTheme) styleTokens {
	hsl := func(h, s, l float64) string {
		return hexOfHSL(math.Mod(h+360, 360)/360, math.Min(math.Max(s, 0), 1), l)
	}
	ph, ps, _ := hslOf(th.Primary)
	ah, as, _ := hslOf(th.Accent)
	sh, ss, _ := hslOf(th.Secondary)
	warm := ph * 360
	if ps < .2 {
		warm = 28
	}
	t := styleTokens{Bg: th.Background, Surface: th.Surface}
	if softLum(t.Surface) < softLum(t.Bg) {
		t.Surface = "#ffffff"
	}
	cream := mix(t.Bg, hsl(ah*360, math.Max(as, .5), .8), .22)
	if as < .2 {
		cream = mix(t.Bg, hsl(warm, .5, .8), .22)
	}
	deepHue := sh * 360
	if ss < .2 || ps >= .2 {
		deepHue = warm
	}
	panel := softAtLum(deepHue, math.Min(math.Max(ps, .3), .55), .035)
	line := softAtLum(warm, math.Min(math.Max(ps, .55), .85), .2)
	for i := 0; i < 20 && rolecontext.Contrast(line, cream) < 3.2; i++ {
		line = mix(line, "#000000", .06)
	}
	softFill := softAtLum(ah*360, math.Min(math.Max(as, .5), .9), .82)
	if as < .2 {
		softFill = softAtLum(warm, .6, .82)
	}
	t.Ink = holdOn(th.Text, 9, t.Bg, t.Surface, cream)
	t.Muted = holdOn(th.Muted, 5.5, t.Bg, t.Surface, cream)
	t.Line = mix(t.Bg, t.Ink, .16)
	t.A1, t.A2, t.A3 = line, panel, softFill
	t.Action = panel
	t.Extra = map[string]string{
		"cream":  cream,
		"panel":  panel,
		"line2":  line,
		"line2t": holdOn(line, 5.2, t.Bg, t.Surface, cream),
		"soft":   softFill,
		"sun":    softAtLum(ah*360, .8, .72),
	}
	t.Link = holdOn(panel, 7, t.Bg, t.Surface)
	return t.finish()
}

// ---------- the drawings ----------

// softSparkle is a four-point star in the drawing stroke, at (x, y), size units across.
func softSparkle(x, y, size float64) string {
	k := size / 16
	return fmt.Sprintf(`<path class="ln" transform="translate(%.1f %.1f) scale(%.2f)" d="M0 -8C1 -2 2 -1 8 0C2 1 1 2 0 8C-1 2 -2 1 -8 0C-2 -1 -1 -2 0 -8Z"/>`, x, y, k)
}

const softCat = `<g class="cat"><path class="ln sf" d="M30 132C20 100 34 70 60 70C86 70 100 100 90 132Z"/>` +
	`<path class="ln" fill="none" d="M92 124C116 122 120 98 106 92"/>` +
	`<circle class="ln sf" cx="60" cy="52" r="22"/>` +
	`<path class="ln sf" d="M42 38L37 17L55 31M78 38L83 17L65 31"/>` +
	`<circle class="ct" cx="52" cy="52" r="2.4"/><circle class="ct" cx="68" cy="52" r="2.4"/>` +
	`<path class="ln" fill="none" d="M56 60C58 63 62 63 64 60M60 57V60"/>` +
	`<path class="ln" fill="none" d="M44 58L32 56M44 62L33 66M76 58L88 56M76 62L87 66"/>` +
	`<path class="ln" fill="none" d="M48 128V112M72 128V112"/></g>`

const softPlant = `<g class="plant"><path class="ln sf" d="M10 132H38L34 106H14Z"/>` +
	`<path class="ln" fill="none" d="M24 106C24 90 22 78 14 66M24 106C24 88 30 76 40 70M24 106V58"/>` +
	`<path class="ln sf" d="M14 66C4 62 2 50 8 44C16 48 18 58 14 66ZM40 70C50 68 54 58 50 50C42 52 38 62 40 70ZM24 58C16 54 16 42 24 34C32 42 32 52 24 58Z"/></g>`

// softArt is the mascot scene of the landing stage: an arch window with a sun and a hill, the cat sitting under it, a plant and two
// sparkles. It is drawn in the stroke and the soft fill of the tokens and is hidden from a screen reader.
func softArt() string {
	return `<svg class="sl-art-svg" viewBox="0 0 320 400" preserveAspectRatio="xMidYMax meet" aria-hidden="true">` +
		`<path class="ln wf" d="M60 250V130C60 88 104 56 160 56C216 56 260 88 260 130V250"/>` +
		`<circle class="ln sn" cx="160" cy="132" r="26"/>` +
		`<path class="ln" fill="none" d="M60 208C100 188 140 214 190 200C220 192 244 198 260 206"/>` +
		`<g transform="translate(96 168) scale(1.7)">` + softCat + `</g>` +
		`<g transform="translate(222 206) scale(1.05)">` + softPlant + `</g>` +
		softSparkle(46, 120, 22) + softSparkle(282, 90, 16) + softSparkle(244, 44, 12) +
		`<path class="ln" fill="none" d="M30 356H290"/></svg>`
}

// softGlyph is the small line icon in a card's circle, chosen by position: a clock, a heart, a check.
func softGlyph(i int) string {
	switch i % 3 {
	case 0:
		return `<svg viewBox="0 0 24 24" aria-hidden="true"><circle class="ln" cx="12" cy="12" r="8"/><path class="ln" fill="none" d="M12 7V12L15 14"/></svg>`
	case 1:
		return `<svg viewBox="0 0 24 24" aria-hidden="true"><path class="ln" fill="none" d="M12 19C5 14 4 10 4 8C4 5 8 4 12 8C16 4 20 5 20 8C20 10 19 14 12 19Z"/></svg>`
	}
	return `<svg viewBox="0 0 24 24" aria-hidden="true"><circle class="ln" cx="12" cy="12" r="8"/><path class="ln" fill="none" d="M8 12.5L11 15.5L16.5 9"/></svg>`
}

// ---------- the project's own words in the opening ----------

type softCardFacts struct{ Title, Text string }

// softCardsOf is the three floating cards' words, taken from the screen's own items: the title of each and a line of its text (its meta
// when it has no text). A screen with fewer than three items draws fewer cards, and none with no items.
func softCardsOf(c *mockCtx) []softCardFacts {
	var out []softCardFacts
	for _, it := range c.scr.Items {
		if len(out) == 3 {
			break
		}
		text := it.Text
		if text == "" {
			text = it.Meta
		}
		out = append(out, softCardFacts{it.Title, text})
	}
	return out
}

// softStage is the landing's right half: the cream arch with the mascot and the three cards round it. Only the cards' words are read;
// they repeat nothing the page does not say elsewhere, so they stay in the accessibility tree as a list.
func softStage(c *mockCtx) string {
	var b strings.Builder
	b.WriteString(`<div class="sl-stage"><div class="sl-arch" aria-hidden="true">` + softArt() + `</div>`)
	cards := softCardsOf(c)
	if len(cards) > 0 {
		b.WriteString(`<ul class="sl-cards">`)
		for i, f := range cards {
			text := ""
			if f.Text != "" {
				text = `<p>` + esc(f.Text) + `</p>`
			}
			fmt.Fprintf(&b, `<li class="sl-card c%d"><span class="gl">%s</span><div><b>%s</b>%s</div></li>`, i+1, softGlyph(i), esc(f.Title), text)
		}
		b.WriteString(`</ul>`)
	}
	return b.String() + `</div>`
}

func softLandingHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="lp-hero sl-hero" data-k="hero"><div class="sl-copy">`)
	if s.Eyebrow != "" {
		b.WriteString(`<p class="sl-pill">` + esc(s.Eyebrow) + `</p>`)
	}
	fmt.Fprintf(&b, `<h1 class="display">%s</h1>%s`, esc(s.Headline), pText(s.Tagline, "lede"))
	b.WriteString(c.ctaButton("lg"))
	b.WriteString(`</div>` + softStage(c) + `</header>`)
	return b.String()
}

// softBanner is the strip of drawing at the right of a short opening: the cat, the plant and a sparkle on a cream arch-topped plate.
func softBanner() string {
	return `<div class="sl-ban" aria-hidden="true"><svg viewBox="0 0 220 150" preserveAspectRatio="xMaxYMax meet">` +
		`<g transform="translate(30 6)">` + softCat + `</g><g transform="translate(142 8)">` + softPlant + `</g>` + softSparkle(14, 40, 14) + softSparkle(204, 24, 10) +
		`<path class="ln" fill="none" d="M4 140H216"/></svg></div>`
}

// softTag is the small pill that carries the eyebrow where the house look shows a label above the headline.
func softTag(text string) string {
	if text == "" {
		return ""
	}
	return `<p class="sl-pill">` + esc(text) + `</p>`
}

// softShopHero opens the shelf: the headline and its line on a cream plate with the cat sitting at its right, the one action as the deep
// pill (a link to the cart, as in the house look but without the arrow).
func softShopHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="sp sl-sp" data-k="header"><div class="hd">`)
	fmt.Fprintf(&b, `<div class="ttl"><h1>%s</h1></div>`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="sub">%s</p>`, esc(s.Tagline))
	}
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(c.screenLink("link sl-go", cart, esc(s.Cta)))
		} else {
			fmt.Fprintf(&b, `<span class="link sl-go">%s</span>`, esc(s.Cta))
		}
	}
	b.WriteString(`</div>` + softBanner() + `</header>`)
	return b.String()
}

// softCountdownHero is the masthead: the headline and the project's lines, and the deep panel with the four numerals in white, the date
// on its top edge, a sparkle at its corner. The clock keeps the data attributes the page's script ticks.
func softCountdownHero(c *mockCtx) string {
	s := c.scr
	l, t := c.cdLook(), c.countdownTarget()
	h1, ledes := c.cdNames()
	date := t.Format("2 January 2006")
	if place(s.Tagline) {
		date += " · " + s.Tagline
	}
	var b strings.Builder
	b.WriteString(`<header class="cd-mast sl-cd" data-k="hero"><div class="sl-copy">` + softTag(s.Eyebrow) + h1)
	for _, lede := range ledes {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(lede))
	}
	if len(s.Items) > 0 {
		b.WriteString(`<a class="cd-begin sl-go" href="#schedule">Begin</a>`)
	}
	b.WriteString(`</div><div class="sl-stage sl-clk"><div class="sl-arch" aria-hidden="true">` + softArt() + `</div><div class="sl-panel"><p class="cd-date">` + esc(date) + `</p>` + c.cdClock(l, t) + `</div></div></header>`)
	return b.String()
}

// softBlogHero is the index opening: the headline and its line with the drawing at the right, the eyebrow as a pill, and the house look's
// one ghost action when no featured post carries it. No tile glyph inside the headline.
func softBlogHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="bh sl-bh" data-k="header"><div class="sl-in">` + softTag(s.Eyebrow))
	fmt.Fprintf(&b, `<h1>%s</h1>`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(s.Tagline))
	}
	if featured := blogFlavour(c.spec.Mood) == flPaper && len(s.Items) >= 3; !featured && s.Cta != "" {
		fmt.Fprintf(&b, `<div class="acts-row"><button type="button" class="btn ghost chip">%s</button></div>`, esc(s.Cta))
	}
	b.WriteString(`</div>` + softBanner() + `</header>`)
	return b.String()
}

// softPortfolioHero is the studio opening: the pill, the headline large, the line and the one ghost action, the drawing at the right.
func softPortfolioHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="pfh sl-pfh" data-k="header"><div class="sl-in">` + softTag(s.Eyebrow))
	fmt.Fprintf(&b, `<h1 class="display">%s</h1><div class="pfd">`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="cnt">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(ghostIf(s.Cta) + `</div></div>` + softBanner() + `</header>`)
	return b.String()
}

// softGameHero is the game's opening: the level as a pill, the headline and its line, the drawing at the right. The board and the scores
// below are the template's own.
func softGameHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="ph sl-gh" data-k="header"><div class="sl-in">` + softTag(s.Eyebrow))
	fmt.Fprintf(&b, `<h1>%s</h1>`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="sub">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(`</div>` + softBanner() + `</header>`)
	return b.String()
}

// ---------- CSS ----------

// softCardCSS is the one card declaration: the surface, a twelve-pixel radius and a long soft shadow in the deep tone.
const softCardCSS = `background:var(--st-surface);border:0;border-radius:12px;box-shadow:0 8px 24px color-mix(in oklab,var(--st-panel) 12%,transparent)`

func softCSS(c *mockCtx) string {
	r := strings.NewReplacer("{{CARD}}", softCardCSS, "{{SANS}}", fontStacks["sans"],
		"@S", "@st .app.app.shop", "@C", "@st .app.app.cd", "@A", "@st .app.app")
	return r.Replace(softBaseCSS + softLandingCSS + softShopCSS + softCountdownCSS + softContentCSS + softGameCSS)
}

const softBaseCSS = `
@st{--font:{{SANS}};--line:var(--st-line);background:var(--st-bg);color:var(--st-ink);font-family:var(--font);font-size:1.0625rem;line-height:1.6;min-height:100vh}
@st .app{position:relative;isolation:isolate;overflow-x:clip;background:transparent;color:var(--st-ink)}
@st ::selection{background:var(--st-soft);color:var(--st-ink)}
@A h1,@A h2,@A h3{font-family:var(--font);color:var(--st-ink);text-wrap:balance;overflow-wrap:break-word}
@A h1{font-weight:300;letter-spacing:-.03em;line-height:1.06}
@A h2{font-weight:300;letter-spacing:-.025em;line-height:1.1}
@A h3{font-weight:500;letter-spacing:-.01em;line-height:1.25}
@A .lede,@A .sub{color:var(--st-muted)}
@st a:focus-visible,@st button:focus-visible{outline:3px solid var(--st-line2);outline-offset:3px}
@A svg .ln{fill:none;stroke:var(--st-line2);stroke-width:2.2;stroke-linecap:round;stroke-linejoin:round}
@A svg .ln.sf{fill:var(--st-soft)}
@A svg .ln.wf{fill:var(--st-surface)}
@A svg .ln.sn{fill:var(--st-sun)}
@A svg .ct{fill:var(--st-line2)}
@A .btn,@A .lpb,@A .sl-go{display:inline-flex;align-items:center;justify-content:center;min-height:3rem;height:auto;padding:.6rem 1.6rem;border:0;border-radius:999px;background:var(--st-action);color:var(--st-on-action);font-size:1rem;font-weight:500;letter-spacing:0;text-decoration:none;box-shadow:none;transition:background .15s ease}
@A .btn:hover,@A .lpb:hover,@A .sl-go:hover{background:color-mix(in oklab,var(--st-action) 86%,#fff);filter:none}
@A .btn.ghost{background:transparent;color:var(--st-ink);box-shadow:inset 0 0 0 1.5px var(--st-action)}
@A .btn.ghost:hover{background:color-mix(in oklab,var(--st-action) 8%,transparent)}
@A .btn.lg{min-height:3.25rem;padding:.7rem 1.9rem;font-size:1.0625rem}
@A .brand i{border-radius:50%;background:var(--st-panel);color:var(--st-on-a2)}
@A .brand span{font-family:var(--font);font-weight:500;letter-spacing:-.01em}
@A .lp-tb,@A>.tb,@S .sh,@C .cd-ebar{background:transparent;border-bottom:0;border-radius:0;box-shadow:none}
@A .lp-tb nav a,@A>.tb nav a,@S .sh nav a,@C .cd-elinks a{border-radius:999px;color:var(--st-ink);font-size:1rem;font-weight:400;text-decoration:none}
@A .lp-tb nav a:hover,@A>.tb nav a:hover,@S .sh nav a:hover,@C .cd-elinks a:hover{background:color-mix(in oklab,var(--st-panel) 8%,transparent);box-shadow:none}
@A .lp-tb nav a.on,@A>.tb nav a.on,@S .sh nav a[aria-current],@C .cd-elinks a[aria-current]{background:var(--st-soft);color:var(--st-ink);box-shadow:none}
@A>.tb nav a.on::after{display:none}
@A .sl-pill{display:inline-flex;align-items:center;margin:0;padding:.3rem .95rem;border-radius:999px;background:var(--st-soft);color:var(--st-ink);font-size:.9375rem;font-weight:500;line-height:1.4}
@media (forced-colors:active){@A .btn,@A .lpb,@A .sl-go{border:1px solid ButtonText}@A .sl-card,@A .pt,@A .plan,@A .product,@A .tile{border:1px solid CanvasText}}
`

const softLandingCSS = `
@A .lp-tb{position:relative;z-index:2;margin:0;padding:.75rem var(--gutter);min-height:4.5rem}
@A .lp-tb .tbr .lp-next{border-radius:999px;background:var(--st-action);color:var(--st-on-action);font-size:.9375rem;font-weight:500;box-shadow:none}
@A .lp-mn{padding-top:0}
@A .sl-hero{display:grid;grid-template-columns:minmax(0,1.05fr) minmax(0,1fr);gap:3rem;align-items:center;padding:clamp(1.5rem,4vw,3rem) 0 0}
@A .sl-copy{display:flex;flex-direction:column;align-items:flex-start;gap:1.5rem}
@A .sl-copy h1{margin:0;max-width:13ch;font-size:clamp(2.5rem,1.2rem + 4.6vw,4.75rem)}
@A .sl-copy .lede{max-width:30rem;margin:0;font-size:1.25rem;line-height:1.55}
@A .sl-copy .btn{margin-top:.5rem}
@A .sl-stage{position:relative;min-height:32rem}
@A .sl-arch{position:absolute;inset:0 3.5rem;overflow:hidden;border-radius:12rem 12rem 1.5rem 1.5rem;background:var(--st-cream)}
@A .sl-art-svg{position:absolute;left:0;bottom:0;width:100%;height:100%}
@A .sl-cards{position:absolute;inset:0;margin:0;padding:0;list-style:none;pointer-events:none}
@A .sl-card{position:absolute;display:flex;gap:.8rem;align-items:flex-start;width:15.5rem;padding:1rem 1.1rem;pointer-events:auto;{{CARD}}}
@A .sl-card.c1{left:0;top:4rem}
@A .sl-card.c2{right:0;top:13rem}
@A .sl-card.c3{left:1.5rem;bottom:2.5rem}
@A .sl-card .gl{flex:none;display:grid;place-items:center;width:2.4rem;height:2.4rem;border-radius:50%;background:var(--st-soft)}
@A .sl-card .gl svg{width:1.3rem;height:1.3rem}
@A .sl-card b{display:block;font-size:1.0625rem;font-weight:500;line-height:1.3;color:var(--st-ink)}
@A .sl-card p{margin:.25rem 0 0;color:var(--st-muted);font-size:.9375rem;line-height:1.45}
@A .points,@A .plans{gap:1.5rem}
@A .points .pt,@A .plans .plan{min-height:0;padding:1.5rem;gap:.75rem;color:var(--st-ink);{{CARD}}}
@A .points .pt::before{content:"";width:2.5rem;height:2.5rem;border-radius:50%;background:var(--st-soft) radial-gradient(circle,var(--st-line2) 0 18%,transparent 20%) center/100% 100% no-repeat}
@A .points .pt .idx{display:none}
@A .points .pt h3{font-size:1.375rem}
@A .points .pt p{margin:0;padding-top:0;color:var(--st-muted);font-size:1rem}
@A .plans .plan h3{color:var(--st-muted);font-size:1.0625rem;font-weight:500}
@A .plans .plan .price{font-size:3.25rem;font-weight:300;letter-spacing:-.04em;line-height:1}
@A .per{color:var(--st-muted);font-size:1rem}
@A .plans .plan p{margin-bottom:auto;color:var(--st-muted)}
@A .plans .plan .btn.ghost{margin-top:1rem}
@A .plans .plan:nth-child(2):nth-last-child(2){background:var(--st-panel);color:var(--st-on-a2)}
@A .plans .plan:nth-child(2):nth-last-child(2) :is(h3,p,.per){color:color-mix(in oklab,var(--st-on-a2) 82%,transparent)}
@A .plans .plan:nth-child(2):nth-last-child(2) .price{color:var(--st-on-a2)}
@A .plans .plan:nth-child(2):nth-last-child(2) .btn.ghost{background:var(--st-on-a2);color:var(--st-panel);box-shadow:none}
@A .lp-head{position:relative;padding-top:clamp(2.5rem,5vw,4rem)}
@A .lp-head h1{font-size:clamp(2.25rem,1.2rem + 4vw,4rem)}
@A .lp-head .lede{font-size:1.25rem}
@A .lp-head .btn{margin-top:.5rem}
@A .lp-end{gap:1.5rem;align-items:stretch}
@A .lp-big{padding:clamp(1.75rem,4vw,3rem);border-radius:1.5rem;background:var(--st-panel);color:var(--st-on-a2)}
@A .lp-big h2{color:var(--st-on-a2);font-size:clamp(1.75rem,1.1rem + 2.8vw,3rem)}
@A .lp-cta{background:transparent;padding:0}
@A .lp-cta .lpb{position:static;height:auto;padding:.7rem 1.9rem;background:var(--st-action);color:var(--st-on-action);font-size:1.0625rem;text-align:center}
@A .lp-cta .lpb::after{display:none}
@A .lp-cta .ic{display:none}
@A .lp-art{display:none}
@A .lp-links{padding:1.25rem 0;background:transparent;border-top:1px solid var(--st-line)}
@A .lp-links nav a,@st .lp-foot nav a{color:var(--st-muted);font-size:1rem}
@A .lp-links nav a.on,@st .lp-foot nav a.on{color:var(--st-ink);font-weight:500}
@A .lp-fine{color:var(--st-muted);font-size:.9375rem}
@media (max-width:820px){
@A .sl-hero{grid-template-columns:minmax(0,1fr);gap:2rem;padding-top:1rem}
@A .sl-copy h1{max-width:none;font-size:clamp(2.25rem,10vw,3rem)}
@A .sl-hero .sl-stage{min-height:0;display:flex;flex-direction:column;gap:1rem}
@A .sl-hero .sl-arch{position:relative;inset:auto;height:21rem;margin-inline:1.75rem}
@A .sl-hero .sl-cards{position:static;display:flex;flex-direction:column;gap:.75rem;pointer-events:auto}
@A .sl-hero .sl-card{position:relative;inset:auto;width:100%;padding:.85rem .95rem}
}
`

const softShopCSS = `
@S>*{--rule:var(--st-line);--fm:var(--st-muted);--bn:transparent}
@S .ann{min-height:0;background:var(--st-panel);color:var(--st-on-a2)}
@S .ann p{font-size:.9375rem;font-weight:400}
@S .sh{position:relative;z-index:2;background:transparent}
@S .wm{font-family:var(--font);font-size:1.125rem;font-weight:500;letter-spacing:-.01em}
@S .bag b{background:var(--st-panel);color:var(--st-on-a2);border-radius:999px}
@S .sp{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:2rem;align-items:end;margin-top:1rem;padding:clamp(2rem,4vw,3.5rem) clamp(1.5rem,4vw,3.5rem) 0;overflow:hidden;border-radius:1.5rem;background:var(--st-cream);text-align:left}
@S .sp .hd{display:flex;flex-direction:column;align-items:flex-start;gap:1rem;padding-bottom:clamp(2rem,4vw,3.5rem)}
@S .sp h1{margin:0;font-size:clamp(2.25rem,1.2rem + 4vw,4rem)}
@S .sp .sub{max-width:30rem;margin:0;color:var(--st-muted);font-size:1.25rem;line-height:1.5}
@S .sp .link{margin-top:.5rem}
@S .tbar{margin:1.5rem 0;min-height:0;gap:.75rem 1.5rem}
@S .tf{padding:.4rem 1rem;border:0;border-radius:999px;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line);font-size:.9375rem}
@S .lb,@S .cnt{color:var(--st-muted)}
@S .shelf{gap:1.5rem}
@S .product{justify-self:stretch;padding:1rem 1rem 1.25rem;overflow:hidden;text-align:left;{{CARD}}}
@S .product>.plate{margin:0;aspect-ratio:16/11;border:0;border-radius:8px;background:var(--st-cream)}
@S .plate.pa svg{inset:6%;width:88%;height:88%}
@S .product>h3{margin:1rem 0 0;font-size:1.25rem;max-width:none;padding-inline:.25rem}
@S .product>.t{display:block;margin:.3rem 0 0;padding-inline:.25rem;color:var(--st-muted);font-size:1rem}
@S .product>.cost{margin:.6rem 0 0;padding-inline:.25rem;font-size:1.125rem;font-weight:500;font-variant-numeric:tabular-nums}
@S .product>footer{margin:1rem 0 0;padding-inline:.25rem}
@S .product>footer .btn{width:auto;min-height:2.75rem;padding:.5rem 1.4rem}
@S .badge{background:var(--st-soft);color:var(--st-ink);border-radius:999px}
@S .qa{background:var(--st-surface);color:var(--st-ink);box-shadow:0 0 0 1px var(--st-line)}
@S .pdx{gap:2.5rem;align-items:start;border:0;grid-template-columns:minmax(0,1.1fr) minmax(0,1fr);padding-top:2rem}
@S .gal{padding:0;border:0;gap:1rem}
@S .gal .plate.pa{border:0;border-radius:12px;background:var(--st-cream)}
@S .gal .main{border-radius:1.25rem;aspect-ratio:4/3}
@S .info{padding:0;border:0;gap:1rem;background:transparent}
@S .info h1{font-size:clamp(2rem,1.2rem + 3vw,3.25rem);line-height:1.05}
@S .info .eyb{color:var(--st-muted);font-size:.9375rem;letter-spacing:0;text-transform:none}
@S .pdx .cost{font-size:1.75rem;font-weight:400;font-variant-numeric:tabular-nums}
@S .pill span{border:0;border-radius:999px;box-shadow:inset 0 0 0 1px var(--st-line);color:var(--st-ink)}
@S .pill:has(input:checked) span{background:var(--st-panel);color:var(--st-on-a2);box-shadow:none}
@S .qty,@S .lq{border:0;border-radius:999px;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line)}
@S .buyrow .btn{min-height:3.25rem}
@S .btn.now{background:var(--st-action);color:var(--st-on-action)}
@S .dv,@S .accs,@S .acc{border-color:var(--st-line)}
@S .acc p{color:var(--st-muted)}
@S .cartx{gap:1.5rem}
@S .lines{border-top:0;padding:0 1.5rem;{{CARD}}}
@S .th{border-bottom-color:var(--st-line);color:var(--st-muted);font-size:.9375rem;letter-spacing:0;text-transform:none}
@S .line{border-color:var(--st-line)}
@S .line:last-child{border-bottom:0}
@S .line .plate{border-radius:10px;background:var(--st-cream)}
@S .sumpanel{position:static;align-self:start;justify-self:stretch;width:auto;padding:1.5rem;border:0;border-radius:1.25rem;background:var(--st-panel);color:var(--st-on-a2);text-align:left}
@S .sumpanel :is(span,b,p,.note){color:var(--st-on-a2)}
@S .sumpanel .btn{background:var(--st-on-a2);color:var(--st-panel)}
@S .sumtot{justify-content:space-between}
@S .sumtot span,@S .sumtot b{font-size:1.375rem;font-weight:500}
@S .note{color:var(--st-muted)}
@S .rel h2{font-size:1.75rem}
@S .rc .plate{border-radius:10px;background:var(--st-cream)}
@S .sf{width:calc(100% - 2*var(--gutter));max-width:75rem;margin:4rem auto 0;padding:0 0 2rem;background:transparent;color:var(--st-ink)}
@S .fg{border-top:1px solid var(--st-line);padding:2rem 0;gap:2rem}
@S .fh{font-size:1.0625rem;font-weight:500;letter-spacing:0;text-transform:none}
@S .fc,@S .fs,@S .fsub{color:var(--st-muted)}
@S .fs{border-top-color:var(--st-line)}
@S .nlf{border:0;border-radius:999px;color:var(--st-muted);background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line)}
@S .nl,@S .nlf{letter-spacing:0;text-transform:none}
@media (max-width:820px){@S .sp{grid-template-columns:minmax(0,1fr)}}
@media (max-width:640px){@S .pdx{grid-template-columns:minmax(0,1fr)}}
`

const softCountdownCSS = `
@C{--cd-pad:clamp(1.25rem,4vw,2rem)}
@C .cd-dots{display:none}
@C .cd-ebar{position:relative;z-index:2;margin:0;padding:.75rem var(--cd-pad)}
@C .cd-mono span{color:var(--st-ink);font-size:1.125rem;font-weight:500;letter-spacing:-.01em;text-transform:none}
@C .cd-ebar .btn,@C .btn.lg{min-height:2.75rem;padding:.5rem 1.4rem;font-size:.9375rem}
@C .sl-cd{display:grid;grid-template-columns:minmax(0,1.05fr) minmax(0,1fr);gap:3rem;align-items:center;max-width:75rem;margin:0 auto;padding:clamp(1.5rem,4vw,3rem) var(--cd-pad) 3rem}
@C .sl-cd .sl-copy{display:flex;flex-direction:column;align-items:flex-start;gap:1.5rem}
@C .sl-cd h1.display,@C .sl-cd h1.display.plain{max-width:100%;margin:0;font-size:clamp(2.5rem,1.2rem + 4.4vw,4.5rem);font-weight:300;letter-spacing:-.03em;line-height:1.05}
@C .sl-cd h1 .nm.j{margin:0;font-size:.5em;font-style:normal;font-weight:300}
@C .sl-cd .lede,@C .lede{max-width:30rem;margin:0;color:var(--st-muted);font-size:1.25rem;font-style:normal;line-height:1.55}
@C .cd-begin{min-height:3rem;padding:.6rem 1.6rem}
@C .sl-clk{min-height:30rem}
@C .sl-clk .sl-arch{inset:0 2.5rem 6rem}
@C .sl-panel{position:absolute;left:0;right:0;bottom:0;padding:1.5rem 1.75rem;border-radius:1.25rem;background:var(--st-panel);color:var(--st-on-a2)}
@C .sl-panel .cd-date{margin:0 0 1rem;color:color-mix(in oklab,var(--st-on-a2) 82%,transparent);font-size:.9375rem;font-weight:500}
@C .sl-panel .clk{gap:1rem}
@C .clock{max-width:none;padding:0;border:0;gap:0}
@C .clock>div{padding:0 .75rem}
@C .clock>div:first-child{padding-left:0}
@C .clock>div+div::before{top:.25rem;bottom:.25rem;height:auto;background:color-mix(in oklab,var(--st-on-a2) 30%,transparent)}
@C .clock b{color:var(--st-on-a2);font-size:clamp(2rem,3.8vw,3.25rem);font-weight:300;letter-spacing:-.03em}
@C .clock span{margin-top:.5rem;color:color-mix(in oklab,var(--st-on-a2) 82%,transparent);font-size:.875rem;letter-spacing:0;text-transform:none}
@C .when{color:color-mix(in oklab,var(--st-on-a2) 82%,transparent);font-size:.9375rem;font-style:normal}
@C .cd-ch{display:grid;grid-template-columns:minmax(0,15rem) minmax(0,1fr);gap:1.5rem 3rem;width:calc(100% - 2*var(--cd-pad));max-width:75rem;margin:2rem auto 0;padding:2.5rem;border:0;border-radius:1.5rem;background:var(--st-surface);box-shadow:0 8px 24px color-mix(in oklab,var(--st-panel) 12%,transparent)}
@C .cd-side .lbl{display:none}
@C .cd-side h2,@C .cd h1.cd-t{font-size:clamp(1.75rem,3.4vw,2.75rem);font-weight:300;line-height:1.1}
@C .cd-side .lbl:last-child{display:block;color:var(--st-muted);font-size:.9375rem;letter-spacing:0;text-transform:none}
@C .sched .t{color:var(--st-line2t);font-size:1.0625rem;font-weight:500;letter-spacing:0;text-transform:none}
@C .sched .rt b{font-size:1.25rem;font-weight:500}
@C .sched .rt small{color:var(--st-muted);font-size:1rem;font-style:normal}
@C .sched .meta{color:var(--st-muted);font-size:.9375rem;letter-spacing:0;text-transform:none}
@C .row{border-color:var(--st-line)}
@C .cd-sign{margin-top:3rem;border-top:1px solid var(--st-line)}
@C .cd-sign b{font-size:1.5rem;font-style:normal;font-weight:300;letter-spacing:-.02em}
@C .cd-sign span,@C .cd-foot{color:var(--st-muted);font-size:.9375rem;letter-spacing:0;text-transform:none}
@C .cd-foot{width:calc(100% - 2*var(--cd-pad));max-width:75rem}
@C .inp{border:0;border-radius:12px;background:var(--st-bg);color:var(--st-ink);box-shadow:inset 0 0 0 1px var(--st-line)}
@C .fld .lbl{color:var(--st-ink);font-size:.9375rem;letter-spacing:0;text-transform:none}
@C .cd-choice{border:0;border-radius:12px;background:var(--st-bg);box-shadow:inset 0 0 0 1px var(--st-line)}
@C .cd-choice[aria-pressed=true]{background:var(--st-soft);box-shadow:inset 0 0 0 2px var(--st-line2)}
@media (max-width:820px){
@C .sl-cd{grid-template-columns:minmax(0,1fr);gap:2rem;padding-top:1rem}
@C .sl-cd h1.display,@C .sl-cd h1.display.plain{font-size:clamp(2.25rem,10vw,3rem)}
@C .sl-clk{min-height:24rem}
@C .sl-clk .sl-arch{inset:0 1.5rem 7rem}
@C .cd-ch{grid-template-columns:minmax(0,1fr);padding:1.5rem}
@C .clock>div{padding:0 .4rem}
}
`

const softContentCSS = `
@A>.tb{position:relative;z-index:2;margin:0;padding:.75rem var(--gutter);border-radius:0;height:auto;mask:none;animation:none}
@A .sq,@A .ctl.srch,@A .idx .ctl{border:0;border-radius:999px;background:var(--st-surface);color:var(--st-ink);font-size:.9375rem;box-shadow:inset 0 0 0 1px var(--st-line)}
@A .sl-bh,@A .sl-pfh,@A .sl-gh,@A .sl-sp{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:2rem;align-items:end;margin-top:1rem;padding:clamp(2rem,4vw,3.5rem) clamp(1.5rem,4vw,3.5rem) 0;overflow:hidden;border-radius:1.5rem;background:var(--st-cream)}
@A .sl-in{display:flex;flex-direction:column;align-items:flex-start;gap:1.1rem;padding-bottom:clamp(2rem,4vw,3.5rem)}
@A .sl-in h1{margin:0;font-size:clamp(2.25rem,1.2rem + 4vw,4rem)}
@A .sl-in .lede,@A .sl-in .sub,@A .sl-in .cnt{max-width:32rem;margin:0;color:var(--st-muted);font-size:1.25rem;line-height:1.5}
@A .sl-ban{align-self:end;width:min(30vw,16rem);line-height:0}
@A .sl-ban svg{width:100%;height:auto}
@A .bp .bh .lede{font-weight:400}
@A .bp .acts-row .btn{border-radius:999px}
@A .bp .fr{margin-top:2rem;padding:1rem;gap:1.5rem;{{CARD}}}
@A .bp .fr .pl,@A .bp .cards .pl,@A .bp .ar>.pl{border:0;border-radius:10px}
@A .bp .fr .ft{padding-top:.5rem;border-top:0}
@A .bp .fr h2{max-width:none;font-size:clamp(1.5rem,2.4vw,2rem)}
@A .bp .fr .deck{max-width:24rem;color:var(--st-muted);font-size:1.0625rem}
@A .mr{color:var(--st-muted);font-size:.9375rem}
@A .bp .stat{border-bottom-color:var(--st-line);color:var(--st-muted);font-size:.9375rem;letter-spacing:0;text-transform:none}
@A .bp .stat b{color:var(--st-ink);font-weight:500}
@A .bp .idx{margin-top:3rem}
@A .bp .cards{margin-top:1.5rem;gap:1.5rem}
@A .bp .story{padding:1rem;{{CARD}}}
@A .bp .story :is(h2,h3){max-width:none;margin-top:1rem;font-size:1.375rem}
@A .bp .story .deck{color:var(--st-muted)}
@A .bp .pl,@A .tile .pl,@A .hero-plate{background:var(--st-cream)}
@A .bp .bf{margin:4rem 0 0;padding:2rem 0 0;border-top:1px solid var(--st-line);background:transparent;color:var(--st-muted)}
@A .bp .bf>span{color:var(--st-ink);font-weight:500}
@A .bp .toc{height:auto;margin:1.5rem 0 0;padding:.5rem 1rem;border:0;border-radius:999px;background:var(--st-surface);font-size:.9375rem;color:var(--st-muted);box-shadow:inset 0 0 0 1px var(--st-line)}
@A .bp .ar{padding:2rem;margin-top:1.5rem;{{CARD}}}
@A .bp .ah{align-items:flex-start;text-align:left}
@A .bp .ah h1{font-size:clamp(2rem,1.3rem + 3vw,3.5rem);line-height:1.05}
@A .bp .copy p{color:var(--st-ink);font-size:1.125rem;line-height:1.65}
@A .copy .note{font-style:normal;color:var(--st-muted)}
@A .copy .eyb{color:var(--st-muted);font-size:.9375rem;letter-spacing:0;text-transform:none}
@A .bp .side dt{font-weight:500}
@A .bp .side dd{color:var(--st-muted)}
@A .bp .side>div,@A .thread.thr{border-color:var(--st-line)}
@A .bp .acts-row.thr{margin-top:1.5rem}
@A .ps h1.display{font-size:clamp(2.25rem,1.2rem + 4vw,4rem);line-height:1.05}
@A .ps .pfd{display:flex;flex-wrap:wrap;align-items:center;justify-content:flex-start;gap:1.5rem 2rem;margin-top:0}
@A .ps .work{margin-top:2.5rem;gap:1.5rem}
@A .ps .tile{padding:1rem;{{CARD}}}
@A .ps .tile .pl{border:0;border-radius:10px}
@A .ps .tile h2{margin-top:1rem;font-size:1.375rem;font-weight:400}
@A .ps .tile p{max-width:none;color:var(--st-muted)}
@A .ps .tile .stamp{margin-top:.5rem;color:var(--st-line2t);font-weight:500;font-variant-numeric:tabular-nums}
@A .ps[data-dark] .pl{border-color:transparent}
@A .tags li{border-radius:999px;border:0;background:var(--st-soft);color:var(--st-ink);padding:.2rem .85rem;font-size:.9375rem}
@A .facts{padding:1.5rem;border:0;border-radius:1.25rem;background:var(--st-panel);color:var(--st-on-a2)}
@A .facts>div{border-bottom:1px solid color-mix(in oklab,var(--st-on-a2) 30%,transparent)}
@A .facts dt{color:color-mix(in oklab,var(--st-on-a2) 82%,transparent)}
@A .facts dd{color:var(--st-on-a2)}
@A .pff{margin:4rem 0 0;padding:2rem 0 0;border-top:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@A .pff .fw text{fill:var(--st-muted);opacity:.18}
@A .pff a,@A .pff .fl span{color:var(--st-muted)}
@A .pff a:hover{color:var(--st-ink)}
@A .wd{border:0;border-radius:999px;background:var(--st-surface);color:var(--st-ink);box-shadow:0 8px 24px color-mix(in oklab,var(--st-panel) 14%,transparent)}
@media (max-width:820px){
@A .sl-bh,@A .sl-pfh,@A .sl-gh,@A .sl-sp{grid-template-columns:minmax(0,1fr);padding-bottom:0}
@A .sl-ban{justify-self:end;width:min(52vw,13rem)}
}
`

const softGameCSS = `
@A .gm{gap:1.5rem}
@A .board{padding:1rem;gap:.75rem;{{CARD}}}
@A .cell{border:0;border-radius:14px;background:var(--st-cream);box-shadow:none}
@A .cell.lit{background:var(--st-soft);box-shadow:inset 0 0 0 2px var(--st-line2)}
@A .gm .ctl{padding:1.5rem;{{CARD}}}
@A .hud .big{font-size:2rem;font-weight:300;letter-spacing:-.03em}
@A .rank{color:var(--st-line2t)}
@A .bar{height:.5rem;border-radius:999px;background:var(--st-cream)}
@A .bar i{border-radius:999px;background:var(--st-line2)}
@A .gcard{padding:1.25rem;{{CARD}}}
@A .gcard p{color:var(--st-muted)}
@A .ph h1{font-size:clamp(2.25rem,1.2rem + 4vw,4rem)}
@A .ph .eyb,@A .ph .sub{color:var(--st-muted)}
`
