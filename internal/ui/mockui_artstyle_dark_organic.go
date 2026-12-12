package ui

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Dark organic (Threatlane): a charcoal that has olive in it, cream type at a size that does not shout, flowing contour lines over the
// page the way a survey map draws a hill, soft olive blobs that hold a few chips, a grain laid over everything, 16px panels and pills,
// and exactly one lime thing per screen: the action. The hue of the olive is the project's own background hue pulled at most 40 degrees
// toward 85, so a violet project gets a dark moss and a warm one a dark olive-brown. Product screens (the dashboard and the phone app)
// get the same ground, rows on soft panels, and the lime kept for the one button. Recipe: design/mock-references/art-styles.md section 5
// (quiet and luxe); reference: Threatlane golden, ~/.cache/mock-refs/styles/threatlane-human-d-view.png.
func init() {
	registerStyle(artStyle{
		ID:     "dark-organic",
		Tokens: darkOrganicTokens,
		CSS:    darkOrganicCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   (*mockCtx).dkLandingHero,
			"shop":      (*mockCtx).dkShopHero,
			"countdown": (*mockCtx).dkCountdownHero,
			"blog":      (*mockCtx).dkBlogHero,
			"portfolio": (*mockCtx).dkPortfolioHero,
			"game":      (*mockCtx).dkGameHero,
		},
		Allow: map[slopRule]string{
			slopCards:  "the soft panel is how a dark screen separates things (rows stay open lines, the page's blobs are shapes, not boxes); the product screens group a list, a calendar and a total each in one panel",
			slopArrows: "not the style's: the shop's calm flavour and the blog's paper flavour draw their own chrome (pager, filter chevrons, newsletter go-arrow) that the house look draws as other flavours; no hero, button or link of this style adds an arrow",
			slopTilt:   "not the style's: the shop's product drawings and the blog's and portfolio's plate art carry rotated shapes in the template's own inline SVG; the style's CSS rotates nothing",
		},
	})
}

// ---------- tokens ----------

func dkHueGap(a, b float64) float64 {
	d := math.Mod(a-b+540, 360) - 180
	return d
}

// darkOrganicHue is the olive of the night: 85 degrees, pulled at most 40 toward the project's own background (or primary, when the
// background has no hue of its own).
func darkOrganicHue(th rolecontext.MockTheme) float64 {
	const olive = 85.0
	h, s, _ := hslOf(th.Background)
	if s < .12 {
		h, s, _ = hslOf(th.Primary)
	}
	if s < .12 {
		return olive
	}
	return math.Mod(olive+min(max(dkHueGap(h*360, olive), -40), 40)+360, 360)
}

// darkOrganicTokens: the ground is the olive hue at lightness .065 and the panel at .115; the ink is a cream held at 8:1 on both; the
// olive blob is the same hue at .27 with the cream on it at 6:1 or more; the muted ink holds 5:1 on ground, panel and blob. The action is
// the project's primary when that reaches 4.5:1 on the ground (and is not too pale to carry a dark label), else the recipe's lime.
func darkOrganicTokens(th rolecontext.MockTheme) styleTokens {
	h := darkOrganicHue(th) / 360
	t := styleTokens{
		Bg:      hexOfHSL(h, .18, .065),
		Surface: hexOfHSL(h, .15, .115),
	}
	olive := hexOfHSL(h, .24, .27)
	olive2 := hexOfHSL(h, .2, .2)
	t.Ink = holdOn(hexOfHSL(.14, .42, .92), 8, t.Bg, t.Surface, olive)
	t.Muted = holdOn(hexOfHSL(h, .1, .68), 5.4, t.Bg, t.Surface, olive, mix(olive, t.Ink, .27))
	t.Line = mix(t.Surface, t.Ink, .16)
	lime := "#d4ef47"
	action := th.Primary
	if rolecontext.Contrast(action, t.Bg) < 4.5 || rolecontext.Contrast(action, t.Surface) < 4.5 {
		action = lime
	} else if _, s, l := hslOf(action); s < .2 && l < .5 {
		action = lime
	}
	t.Action, t.A1 = action, action
	t.A2 = holdOn(mix(olive, t.Ink, .45), styleTextRatio, t.Bg, t.Surface)
	t.A3 = holdOn(th.Accent, styleTextRatio, t.Bg, t.Surface)
	t.Link = holdOn(action, styleTextRatio, t.Bg, t.Surface)
	t.Extra = map[string]string{
		"olive":  olive,
		"olive2": olive2,
		"olive3": mix(olive, t.Ink, .27),
		"topo":   mix(t.Bg, t.Ink, .11),
		"bead":   mix(t.Bg, t.Ink, .62),
		"chip":   mix(olive, t.Bg, .35),
	}
	t.Extra["on3"] = labelOn(t.Extra["olive3"])
	return t.finish()
}

// ---------- the contours ----------

// dkRing is one closed contour: a ring of 28 points whose radius swells and dips with two sines whose phases come from the seed, then is
// drawn as a smooth closed curve. rx and ry make it an ellipse.
func dkRing(seed uint32, label string, cx, cy, rx, ry float64) string {
	const n = 28
	p1 := seedFloat(seed, label+"p1", 0, 2*math.Pi)
	p2 := seedFloat(seed, label+"p2", 0, 2*math.Pi)
	var pts [][2]float64
	for i := range n {
		a := 2 * math.Pi * float64(i) / n
		k := 1 + .14*math.Sin(2*a+p1) + .08*math.Sin(3*a+p2)
		pts = append(pts, [2]float64{cx + rx*k*math.Cos(a), cy + ry*k*math.Sin(a)})
	}
	return handPoints(pts, true) + "Z"
}

// dkTopo is the survey map: two hills of nested contours, one low on the right and one high on the left, as the d of a single path and
// the contour colour, ready to lay behind a hero. The brand's seed moves the hills and their phases, so two projects get two maps.
func dkTopo(seed uint32) string {
	var b strings.Builder
	hills := []struct {
		label  string
		cx, cy float64
		rings  int
		gap    float64
	}{
		{"a", 860 + seedFloat(seed, "ax", -80, 80), 520 + seedFloat(seed, "ay", -40, 40), 9, 54},
		{"b", 190 + seedFloat(seed, "bx", -60, 60), 150 + seedFloat(seed, "by", -30, 30), 6, 50},
	}
	for _, hill := range hills {
		for i := 1; i <= hill.rings; i++ {
			r := float64(i) * hill.gap
			b.WriteString(dkRing(seed, fmt.Sprintf("%s%d", hill.label, i), hill.cx, hill.cy, r*1.55, r*.9))
		}
	}
	return b.String()
}

// dkBeads are the small dots strung along the contours, the way a survey marks a spot height: a few on every third ring, at places the
// seed picks.
func dkBeads(seed uint32) string {
	var b strings.Builder
	for i := range 14 {
		a := seedFloat(seed, fmt.Sprint("ba", i), 0, 2*math.Pi)
		r := 54 * float64(2+i%7*3/2)
		cx, cy, k := 860.0, 520.0, 1.0
		if i%3 == 0 {
			cx, cy, k = 190, 150, .9
		}
		fmt.Fprintf(&b, "<circle cx='%.0f' cy='%.0f' r='3.2'/>", cx+r*1.55*k*math.Cos(a), cy+r*.9*k*math.Sin(a))
	}
	return b.String()
}

func dkTopoURI(seed uint32, stroke, bead string) string {
	return dataURI(fmt.Sprintf(`<svg xmlns='http://www.w3.org/2000/svg' width='1200' height='700' viewBox='0 0 1200 700'><path d='%s' fill='none' stroke='%s' stroke-width='1.3'/><g fill='%s'>%s</g></svg>`, dkTopo(seed), stroke, bead, dkBeads(seed)))
}

// ---------- the headline ----------

// dkHeadline sets the page's one h1 in the medium sans, cream, tight. A long headline is set smaller.
func dkHeadline(class, text string) string {
	scale := 1.0
	switch n := utf8.RuneCountInString(text); {
	case n > 70:
		scale = .58
	case n > 48:
		scale = .7
	case n > 32:
		scale = .84
	}
	return fmt.Sprintf(`<h1 class="%s" style="--dk-k:%g">%s</h1>`, class, scale, esc(text))
}

// ---------- heroes ----------

// dkChips are the first three item titles as pills on the blob, the way the page previews what it holds: each is the project's own word.
func (c *mockCtx) dkChips() string {
	var b strings.Builder
	for i, it := range c.scr.Items {
		if i == 3 {
			break
		}
		fmt.Fprintf(&b, `<span class="dk-chip dk-c%d"><i aria-hidden="true"></i>%s</span>`, i+1, esc(it.Title))
	}
	return b.String()
}

func (c *mockCtx) dkBlob(class string) string {
	return `<div class="dk-blobs` + class + `" aria-hidden="true"><span class="b1"></span><span class="b2"></span><span class="b3"></span></div>`
}

func dkTag(text string) string {
	if text == "" {
		return ""
	}
	return `<p class="dk-tag">` + esc(text) + `</p>`
}

func (c *mockCtx) dkLandingHero() string {
	s := c.scr
	return `<header class="dk-hero" data-k="hero"><div class="dk-copy">` + dkTag(s.Eyebrow) + dkHeadline("dk-h1", s.Headline) + pText(s.Tagline, "lede") +
		`<div class="dk-act">` + c.ctaButton("lg") + `</div></div><div class="dk-stage">` + c.dkBlob("") + c.dkChips() + `</div></header>`
}

func (c *mockCtx) dkShopHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="sp dk-shead" data-k="header"><div class="dk-copy">` + dkTag(s.Eyebrow) + dkHeadline("dk-h1 dk-h1s", s.Headline) + pText(s.Tagline, "sub"))
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(`<div class="dk-act">` + c.screenLink("link", cart, esc(s.Cta)) + `</div>`)
		} else {
			fmt.Fprintf(&b, `<div class="dk-act"><span class="link">%s</span></div>`, esc(s.Cta))
		}
	}
	b.WriteString(`</div><div class="dk-stage dk-mini">` + c.dkBlob(" dk-small") + `</div></header>`)
	return b.String()
}

func (c *mockCtx) dkCountdownHero() string {
	s := c.scr
	t := c.countdownTarget()
	h1 := dkHeadline("dk-h1", s.Headline)
	if a, b, ok := splitNames(s.Headline); ok {
		h1 = dkHeadline("dk-h1", a+" & "+b)
	}
	when := t.Format("2 January 2006")
	if place(s.Tagline) {
		when += " · " + s.Tagline
	}
	var b strings.Builder
	b.WriteString(`<header class="cd-mast dk-cd" data-k="hero"><div class="dk-copy">` + dkTag(s.Eyebrow) + h1 + `<p class="dk-when">` + esc(when) + `</p>`)
	if s.Tagline != "" && !place(s.Tagline) {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(`</div><div class="dk-stage dk-mini">` + c.dkBlob(" dk-small") + `</div>` + c.cdClock(c.cdLook(), t) + `</header>`)
	return b.String()
}

func (c *mockCtx) dkBlogHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="bh dk-bh" data-k="header">` + dkTag(s.Eyebrow) + dkHeadline("dk-h1 dk-h1m", s.Headline) + pText(s.Tagline, "lede"))
	if len(s.Items) < 3 && s.Cta != "" {
		fmt.Fprintf(&b, `<div class="acts-row"><button type="button" class="btn ghost chip">%s</button></div>`, esc(s.Cta))
	}
	b.WriteString(`</header>`)
	return b.String()
}

func (c *mockCtx) dkPortfolioHero() string {
	s := c.scr
	return `<header class="pfh dk-hero dk-phero" data-k="header"><div class="dk-copy">` + dkTag(s.Eyebrow) + dkHeadline("dk-h1", s.Headline) + pText(s.Tagline, "lede") + ghostIf(s.Cta) +
		`</div><div class="dk-stage dk-mini">` + c.dkBlob(" dk-small") + `</div></header>`
}

func (c *mockCtx) dkGameHero() string {
	s := c.scr
	return `<header class="ph dk-ph" data-k="header"><div class="dk-copy">` + dkTag(s.Eyebrow) + dkHeadline("dk-h1 dk-h1m", s.Headline) + pText(s.Tagline, "sub") + `</div></header>`
}

// ---------- the stylesheet ----------

func darkOrganicCSS(c *mockCtx) string {
	k := 1
	if n := len(c.scr.Items); n > 1 {
		k = min(3, n-1)
	}
	t := c.tok
	seed := brandSeed(c.spec.Brand)
	css := dkBaseCSS + dkLandingCSS + dkShopCSS + dkCountdownCSS + dkContentCSS + dkGameCSS + dkToolsCSS
	return strings.NewReplacer(
		"@GRAIN", grainLayer("@st::after", .8, 2, .5, "#ffffff", "overlay"),
		"@TOPO", dkTopoURI(seed, t.Extra["topo"], t.Extra["bead"]),
		"@SANS", fontStacks["sans"],
		"@L", "@st .app[data-fl]", "@S", "@st .shop[data-flavour]", "@C", "@st .cd[data-look]", "@B", "@st .app .bp", "@P", "@st .app .ps", "@A", "@st .app[data-shell]", "@K", fmt.Sprint(k),
	).Replace(css) + c.dkPlateInks()
}

func (c *mockCtx) dkPlateInks() string {
	var b strings.Builder
	b.WriteString(`@st .blog svg,@st .pf svg{`)
	for i, g := range []string{"olive", "olive2", "olive", "chip", "olive", "olive2", "olive", "chip", "olive"} {
		fmt.Fprintf(&b, "--gr%d:var(--st-%s);", i, g)
	}
	for i, s := range []string{"var(--st-ink)", "var(--st-olive3)", "var(--st-olive3)", "var(--st-chip)", "var(--st-ink)", "var(--st-olive3)", "var(--st-a2)", "var(--st-chip)", "var(--st-ink)", "var(--st-a2)", "var(--st-bg)"} {
		fmt.Fprintf(&b, "--sh%d:%s;", i, s)
	}
	b.WriteString(`}`)
	return b.String()
}

const dkBaseCSS = `
@st{--font:@SANS;--r:16px;--r-sm:10px;--wide:76rem;--gutter:clamp(1.25rem,4vw,3rem);--dk-blob:60% 40% 55% 45%/50% 60% 40% 50%;--dk-blob2:42% 58% 38% 62%/58% 44% 56% 42%;--dk-blob3:52% 48% 64% 36%/44% 56% 44% 56%}
@GRAIN
@st::after{opacity:.55}
@st .app,@st .app[data-fl],@st .shop[data-flavour]{--r:16px;--r-sm:10px;background:transparent}
@st ::selection{background:var(--st-olive3);color:var(--st-ink)}
@st a:focus-visible,@st button:focus-visible,@st summary:focus-visible{outline:2px solid var(--st-ink);outline-offset:3px;border-radius:12px}
@st h1,@st h2,@st h3{font-family:var(--font);font-weight:500;letter-spacing:-.025em}
@st .eyb,@st .lbl,@st .lp-tag,@st .dk-tag{font:500 .9375rem/1.4 var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@st .lp-tag{padding:0;background:none}
@st .btn,@st .lpb{min-height:3rem;height:auto;padding:.8rem 1.6rem;border:0;border-radius:999px;background:var(--st-action);color:var(--st-on-action);font:600 .9375rem/1.1 var(--font);letter-spacing:0;box-shadow:none;filter:none}
@st .btn:hover,@st .lpb:hover{filter:none;background:var(--st-ink);color:var(--st-bg)}
@st .btn.ghost{background:transparent;color:var(--st-ink);box-shadow:inset 0 0 0 1px var(--st-olive3)}
@st .btn.ghost:hover{background:var(--st-olive);box-shadow:inset 0 0 0 1px var(--st-olive)}
@st .btn.lg{min-height:3.25rem;padding:.9rem 1.9rem;font-size:1rem}
@st .link{color:var(--st-link);font:600 .9375rem var(--font);text-decoration:underline;text-decoration-thickness:1px;text-underline-offset:.35em}
@st .tb{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 2rem;height:auto;min-height:0;padding:1.25rem var(--gutter);overflow:visible;mask:none;animation:none;border-bottom:0;background:transparent}
@st .tb .brand i{width:1.75rem;height:1.75rem;border-radius:50%;background:var(--st-olive3);color:var(--st-on3);font:700 .875rem var(--font)}
@st .tb .brand span{white-space:normal;font:600 1.125rem/1 var(--font);letter-spacing:-.02em;color:var(--st-ink)}
@st .tb nav{margin-left:auto;gap:.25rem;flex-wrap:wrap}
@st .tb nav a{height:auto;padding:.45rem .9rem;border-radius:999px;color:var(--st-muted);font:500 .9375rem/1.3 var(--font)}
@st .tb nav a:hover{color:var(--st-ink)}
@st .tb nav a.on{background:var(--st-olive);color:var(--st-ink)}
@st .tb nav a.on::after{display:none}
@st .tbr{margin-left:0}
@st .mn{padding:0 var(--gutter) 5rem}
@st .page{max-width:var(--wide)}
@st .dk-h1{max-width:none;font-size:calc(clamp(2.75rem,.9rem + 5.6vw,5.75rem)*var(--dk-k,1));font-weight:500;line-height:1;letter-spacing:-.045em;text-wrap:balance;overflow-wrap:anywhere}
@st .dk-h1m{font-size:calc(clamp(2.5rem,.9rem + 4.2vw,4.5rem)*var(--dk-k,1))}
@st .dk-h1s{font-size:calc(clamp(2.5rem,.9rem + 4vw,4.25rem)*var(--dk-k,1))}
@st .dk-tag{margin:0 0 1.25rem}
@st .dk-hero{position:relative;isolation:isolate;display:grid;grid-template-columns:minmax(0,7fr) minmax(0,5fr);gap:clamp(1.5rem,4vw,4rem);align-items:center;min-height:min(40rem,calc(100svh - 6rem));padding:clamp(2rem,6vh,4rem) 0 clamp(3rem,7vh,5rem)}
@st .dk-hero::before{content:"";position:absolute;z-index:-1;inset:-6rem calc(-1*var(--gutter)) 0;background:@TOPO center/cover no-repeat}
@st .dk-copy{min-width:0}
@st .dk-copy .lede{max-width:30rem;margin-top:1.5rem;color:var(--st-muted);font:400 clamp(1.0625rem,1rem + .3vw,1.1875rem)/1.65 var(--font)}
@st .dk-act{margin-top:2rem}
@st .dk-stage{position:relative;min-height:26rem}
@st .dk-blobs span{position:absolute;display:block}
@st .dk-blobs .b1{inset:2% 0 6% 6%;border-radius:var(--dk-blob);background:var(--st-olive)}
@st .dk-blobs .b2{left:-4%;bottom:0;width:46%;aspect-ratio:1;border-radius:var(--dk-blob2);background:var(--st-olive2)}
@st .dk-blobs .b3{right:4%;top:-4%;width:24%;aspect-ratio:1;border-radius:var(--dk-blob3);background:var(--st-olive3);opacity:.9}
@st .dk-chip{position:absolute;display:inline-flex;align-items:center;gap:.6rem;max-width:80%;padding:.6rem 1.1rem;border-radius:999px;background:var(--st-bg);color:var(--st-ink);font:500 .9375rem/1.2 var(--font);box-shadow:0 0 0 1px var(--st-olive3)}
@st .dk-chip i{flex:none;width:.6rem;height:.6rem;border-radius:50%;background:var(--st-olive3)}
@st .dk-c1{left:2%;top:22%}
@st .dk-c2{right:0;top:46%}
@st .dk-c3{left:12%;bottom:12%}
@media(max-width:820px){
@st .dk-hero{grid-template-columns:minmax(0,1fr);gap:1.5rem;min-height:0;padding-top:1.5rem}
@st .dk-stage{min-height:17rem}
@st .tb nav{margin-left:0}
}
`

const dkLandingCSS = `
@L .lp-tb{padding:1.25rem var(--gutter)}
@L .lp-tb nav{margin:0 0 0 auto;flex:0 1 auto}
@L .lp-tb .tbr{display:block}
@L .lp-tb .tbr .link{display:inline-flex;padding:.5rem 1.1rem;border-radius:999px;box-shadow:inset 0 0 0 1px var(--st-olive3);color:var(--st-ink);font:500 .9375rem var(--font);text-decoration:none}
@L .lp-tb .tbr .link:hover{background:var(--st-olive)}
@L .lp-mn{padding:0 var(--gutter)}
@L .lp{gap:0;max-width:var(--wide)}
@L .lp>*+*{margin-top:0}
@L .lp-head{padding:clamp(3rem,7vw,6rem) 0 2rem;gap:1rem}
@L .lp-head h1{max-width:15ch;font-size:clamp(2.5rem,5.6vw,4.75rem);line-height:1;letter-spacing:-.045em;text-wrap:balance}
@L .lp-head .lede{max-width:32rem;color:var(--st-muted);font:400 1.1875rem/1.65 var(--font)}
@L .points{display:grid;grid-template-columns:repeat(@K,minmax(0,1fr));gap:1.25rem;margin-top:1rem}
@L .pt{display:block;min-height:0;padding:1.75rem 1.75rem 2rem;border-radius:2rem 3rem 2rem 2.5rem/2.5rem 2rem 3rem 2rem;background:var(--st-surface)}
@L .pt:nth-child(3n+2){background:var(--st-olive);border-radius:3rem 2rem 2.5rem 2rem/2rem 2.5rem 2rem 3rem}
@L .pt .idx{display:inline-grid;place-items:center;width:2.25rem;height:2.25rem;margin-bottom:1.25rem;border-radius:50%;background:var(--st-olive3);color:var(--st-on3);font:600 .875rem var(--font)}
@L .pt h3{font-size:1.5rem;line-height:1.15;letter-spacing:-.03em}
@L .pt p{margin-top:.75rem;color:var(--st-muted);font:400 1rem/1.6 var(--font)}
@L .pt:nth-child(3n+2) p{color:var(--st-ink);opacity:.86}
@L .plans{display:grid;gap:1.25rem;margin-top:1rem}
@L .plan{display:flex;flex-direction:column;gap:.5rem;min-height:0;padding:2rem;border-radius:2rem 3rem 2rem 2.5rem/2.5rem 2rem 3rem 2rem;background:var(--st-surface)}
@L .plan:nth-child(even){background:var(--st-olive)}
@L .plan h3{font-size:1.5rem}
@L .plan .price{font:500 2.5rem/1.1 var(--font);letter-spacing:-.05em}
@L .plan p{color:var(--st-ink);opacity:.86}
@L .plan .per{color:var(--st-muted);font:500 .9375rem var(--font)}
@L .plan:nth-child(even) .per{color:var(--st-ink);opacity:.8}
@L .plan .btn.ghost{margin-top:1rem;align-self:flex-start}
@L .lp-fw{padding:0 var(--gutter)}
@L .lp-end{display:block;margin-top:clamp(3rem,7vw,5rem);padding:clamp(2.5rem,6vw,4.5rem);border-radius:3rem 4rem 3rem 3.5rem/3.5rem 3rem 4rem 3rem;background:var(--st-olive)}
@L .lp-el,@L .lp-er{display:block}
@L .lp-big{display:block;padding:0;background:none;border:0}
@L .lp-big h2{max-width:34rem;font-size:clamp(2rem,4.4vw,3.5rem);line-height:1.04;letter-spacing:-.045em}
@L .lp-cta{display:block;margin-top:1.75rem;padding:0;background:none}
@L .lp-cta .lpb{min-height:3.25rem;padding:.9rem 1.9rem;background:var(--st-action);color:var(--st-on-action)}
@L .lp-cta .lpb:hover{background:var(--st-ink);color:var(--st-bg)}
@L .lp-cta .lpb::after,@L .lp-cta .ic{display:none}
@L .lp-art{display:none}
@L .lp-links,@L .lp-foot>.lp-links{display:flex;flex-direction:row;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:1rem 2rem;margin-top:2.5rem;padding:1.5rem 0 0;border-top:1px solid var(--st-line);background:none;color:var(--st-muted)}
@L .lp-foot>.lp-links{margin-top:0}
@L .lp-links .brand i{display:none}
@L .lp-links .brand span{font:600 1.125rem var(--font);color:var(--st-ink)}
@L .lp-foot nav a{color:var(--st-muted);font:500 .9375rem var(--font)}
@L .lp-foot nav a.on{color:var(--st-ink)}
@L .lp-fine{margin:0;padding:.75rem 0 3rem;color:var(--st-muted);font:400 .875rem var(--font)}
@media(max-width:820px){
@L .points{grid-template-columns:minmax(0,1fr)}
@L .lp-end{padding:2rem 1.5rem;border-radius:2.5rem 3rem 2.5rem 3rem/3rem 2.5rem 3rem 2.5rem}
}
`

const dkShopCSS = `
@S .ann{min-height:0;padding:.5rem var(--gutter);background:var(--st-olive);color:var(--st-ink);font:500 .875rem var(--font)}
@S .sh{display:grid;grid-template-columns:auto minmax(0,1fr) auto auto;grid-template-areas:"wm nav srch tools";align-items:center;column-gap:1.5rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);min-height:0;margin:0 auto;padding:1.25rem 0;background:transparent}
@S .wm{justify-self:start;padding:0;font:600 1.375rem/1 var(--font);letter-spacing:-.03em;color:var(--st-ink)}
@S .sh nav{justify-self:end;max-width:100%;padding:0;gap:.25rem;mask:none;animation:none;overflow:visible}
@S .sh nav a{padding:.45rem .9rem;border-radius:999px;font:500 .9375rem/1.3 var(--font);color:var(--st-muted)}
@S .sh nav a[aria-current]{background:var(--st-olive);color:var(--st-ink)}
@S .srch{color:var(--st-ink)}
@S .tools{font:500 .9375rem var(--font)}
@S .bag b{background:var(--st-action);color:var(--st-on-action);font-family:var(--font)}
@S .mn.pg-shelf,@S .mn.pg-product,@S .mn.pg-cart{padding:0}
@S .sx{width:calc(100% - 2*var(--gutter));max-width:var(--wide)}
@S .sp{position:relative;isolation:isolate;display:grid;grid-template-columns:minmax(0,8fr) minmax(0,4fr);gap:clamp(1.5rem,4vw,3rem);align-items:center;padding:clamp(1.5rem,4vw,3rem) 0 2rem}
@S .sp::before{content:"";position:absolute;z-index:-1;inset:-4rem calc(-1*var(--gutter)) 0;background:@TOPO center/cover no-repeat}
@S .sp .sub{max-width:28rem;margin:1.25rem 0 0;color:var(--st-muted);font:400 1.1875rem/1.65 var(--font)}
@S .sp:not(.dk-shead) h1{font-size:clamp(2.5rem,4.6vw,3.75rem);letter-spacing:-.045em;line-height:1}
@S .dk-mini{min-height:11rem}
@S .tbar{min-height:3rem;margin:0;border:0;border-top:1px solid var(--st-line);border-bottom:1px solid var(--st-line);font:500 .9375rem var(--font)}
@S .tf{color:var(--st-ink)}
@S .cnt,@S .lb{color:var(--st-muted)}
@S .shelf{--rg:2rem;gap:2.5rem 1.5rem;padding-top:2rem}
@S .product{padding:0;border:0;border-radius:0;background:none;overflow:visible}
@S .plate.pa{aspect-ratio:1/1;border-radius:var(--dk-blob);background:var(--st-olive)}
@S .product:nth-child(3n+2)>.plate{border-radius:var(--dk-blob2);background:var(--st-olive2)}
@S .product:nth-child(3n+3)>.plate{border-radius:var(--dk-blob3);background:var(--st-surface)}
@S .product>h3{margin:1.25rem 0 0;font:500 1.375rem/1.2 var(--font);letter-spacing:-.03em}
@S .product>.t{margin:.35rem 0 0;color:var(--st-muted);font:400 .9375rem/1.55 var(--font)}
@S .product>.cost{margin:.75rem 0 0;font:600 1.0625rem var(--font)}
@S .product>footer{margin:.75rem 0 0}
@S .product>footer .btn{width:auto;min-height:2.5rem;padding:.55rem 1.25rem;font-size:.875rem}
@S .price{font-family:var(--font);font-weight:600}
@S .badge{top:.875rem;left:.875rem;bottom:auto;padding:.25rem .75rem;border-radius:999px;background:var(--st-bg);color:var(--st-ink);font:500 .8125rem var(--font)}
@S .plate.pa svg{inset:8%;width:84%;height:84%;filter:url(#st-duotone);mix-blend-mode:normal}
@S .pdx{gap:clamp(2rem,5vw,4rem);padding-top:2.5rem;max-width:var(--wide)}
@S .gal .plate{background:var(--st-olive);border-radius:var(--dk-blob)}
@S .gal .plate:not(.main){background:var(--st-olive2);box-shadow:none;border-radius:var(--dk-blob3)}
@S .gal .main{aspect-ratio:1/1}
@S .info .eyb{font:500 .9375rem var(--font)}
@S .info h1{font-size:clamp(2.5rem,4.6vw,3.75rem);letter-spacing:-.045em;line-height:1}
@S .pdx .cost{font:500 1.75rem var(--font)}
@S .pill span{border-radius:999px;border-color:var(--st-line);font:500 .9375rem var(--font)}
@S .pill:has(input:checked) span{border-color:var(--st-ink);background:var(--st-olive);color:var(--st-ink)}
@S .qty,@S .lq{border-radius:999px;border-color:var(--st-line);font-family:var(--font)}
@S .buyrow .btn{font:600 .9375rem var(--font)}
@S .pdx .lede{color:var(--st-muted);font-size:1.0625rem}
@S .acc summary{font:500 1.125rem var(--font)}
@S .acc,@S .accs{border-color:var(--st-line)}
@S .rel{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-top:4rem}
@S .rel h2{margin-bottom:1.5rem;font-size:clamp(1.75rem,3vw,2.5rem);letter-spacing:-.04em}
@S .rc h3{font:500 1.125rem/1.25 var(--font)}
@S .rc .plate{background:var(--st-olive2);border-radius:var(--dk-blob2)}
@S .cartx{gap:3rem}
@S .th{border-bottom:1px solid var(--st-line);font:500 .875rem var(--font);letter-spacing:0;text-transform:none}
@S .line{border-color:var(--st-line)}
@S .line .rt b{font:500 1.25rem/1.2 var(--font)}
@S .line .plate{background:var(--st-olive);border-radius:var(--dk-blob2)}
@S .sumpanel{padding:2rem;border-radius:2rem 3rem 2rem 2.5rem/2.5rem 2rem 3rem 2rem;background:var(--st-olive)}
@S .sumtot span,@S .sumtot b{font:500 1.5rem var(--font)}
@S .sf{width:100%;max-width:none;margin:4rem 0 0;padding:0 var(--gutter) 2rem;background:var(--st-surface);color:var(--st-ink);border-radius:2.5rem 2.5rem 0 0}
@S .fg{width:100%;max-width:var(--wide);margin-inline:auto;padding:2.5rem 0 2rem}
@S .fh{font:600 1.0625rem/1.2 var(--font)}
@S .fc,@S .fs{color:var(--st-muted);font:400 .9375rem var(--font)}
@S .fs{width:100%;max-width:var(--wide);margin-inline:auto;border-top:1px solid var(--st-line)}
@S .nlf{border:0;border-radius:999px;background:var(--st-bg);padding:.7rem 1.1rem;color:var(--st-muted);font:400 .9375rem var(--font)}
@media(max-width:820px){
@S .sp{grid-template-columns:minmax(0,1fr);align-items:start}
@S .dk-mini{display:none}
}
@media(max-width:40rem){
@S .sh{grid-template-columns:2.5rem minmax(0,1fr) auto;grid-template-areas:"bg wm tools";column-gap:.5rem;padding:.75rem 0}
@S .wm{font-size:1.25rem;justify-self:center}
@S .sh .bg{display:block}
@S .sh nav{display:none}
@S .sh:has(.bg[open]) nav{display:flex;border-bottom:1px solid var(--st-line);background:var(--st-bg)}
}
`

const dkCountdownCSS = `
@C{--cd-pad:var(--gutter);--cd-t-cap:.875rem;--cd-track:0;--cd-t-clock:clamp(2.5rem,5.4vw,4.25rem);background:transparent}
@C .cd-ebar{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 2rem;padding:1.25rem var(--gutter);border-bottom:0;background:transparent}
@C .cd-mono{gap:.6rem}
@C .cd-mono svg{width:1.75rem;height:1.75rem;color:var(--st-olive3)}
@C .cd-mono span{font:600 1.125rem/1 var(--font);letter-spacing:-.02em;text-transform:none;color:var(--st-ink)}
@C .cd-elinks{margin-left:auto;gap:.25rem}
@C .cd-elinks a{padding:.45rem .9rem;border-radius:999px;font:500 .9375rem/1.3 var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted);box-shadow:none}
@C .cd-elinks a[aria-current]{background:var(--st-olive);color:var(--st-ink)}
@C .cd-ebar .btn{min-height:0;padding:.65rem 1.25rem;font:600 .875rem/1 var(--font)}
@C .cd-dots{display:none}
@C .cd-mast{align-items:flex-start;gap:1.5rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:clamp(2rem,5vw,4rem) 0 3rem}
@C .dk-cd{position:relative;isolation:isolate;display:grid;grid-template-columns:minmax(0,7fr) minmax(0,4fr);gap:clamp(1.5rem,4vw,3.5rem);align-items:center}
@C .dk-cd::before{content:"";position:absolute;z-index:-1;inset:-5rem calc(-1*var(--gutter)) 0;background:@TOPO center/cover no-repeat}
@C .dk-cd .dk-stage{min-height:15rem}
@C .dk-cd .clk{grid-column:1/-1;max-width:none;margin-top:.5rem}
@C .dk-when{margin-top:1.25rem;font:500 1.25rem/1.4 var(--font);color:var(--st-ink)}
@C .lede{max-width:32rem;color:var(--st-muted);font:400 1.1875rem/1.65 var(--font);font-style:normal}
@C .clk{width:100%;margin-top:1rem}
@C .when{order:2;margin-top:1rem;font:400 .9375rem var(--font);font-style:normal;color:var(--st-muted)}
@C .clock{--cd-cell:1.25rem;display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:1rem;max-width:46rem;padding:0;border:0}
@C .clock>div{padding:1.5rem 1.25rem;border-radius:1.75rem 2.5rem 1.75rem 2rem/2rem 1.75rem 2.5rem 1.75rem;background:var(--st-surface);text-align:left}
@C .clock>div:first-child{background:var(--st-olive)}
@C .clock>div+div::before{display:none}
@C .clock b{font:500 var(--cd-t-clock)/1 var(--font);letter-spacing:-.05em;color:var(--st-ink)}
@C .clock span{display:block;margin-top:.5rem;font:500 .875rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .clock>div:first-child span{color:var(--st-ink);opacity:.85}
@C .cd-begin{display:none}
@C .cd-ch{width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:clamp(2.5rem,6vw,4.5rem) 0;gap:1.5rem clamp(2rem,6vw,5rem);border-top:1px solid var(--st-line);grid-template-columns:minmax(0,4fr) minmax(0,7fr)}
@C .cd-ch.first{border-top:1px solid var(--st-line)}
@C .cd-side .lbl{font:500 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-side h2,@C h1.cd-t{font-size:clamp(1.875rem,3.4vw,2.75rem);letter-spacing:-.04em;line-height:1.05}
@C .sched .row{padding:1.25rem 0;border-bottom:1px solid var(--st-line)}
@C .rows{border-top:1px solid var(--st-line)}
@C .sched .t{font:600 .9375rem var(--font);letter-spacing:0;text-transform:none;font-variant-numeric:tabular-nums;color:var(--st-link)}
@C .sched .rt b{font:500 1.5rem/1.2 var(--font);letter-spacing:-.025em}
@C .sched .rt small{margin-top:.25rem;color:var(--st-muted);font-size:1rem;font-style:normal}
@C .sched .meta{font:500 .9375rem var(--font);letter-spacing:0;text-transform:none}
@C .btn.lg{min-height:3.25rem;padding:.9rem 1.9rem;font:600 1rem/1.1 var(--font)}
@C .fld .lbl{font:500 .875rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .inp{border:1px solid var(--st-line);border-radius:999px;background:var(--st-surface);padding-inline:1.25rem;color:var(--st-muted)}
@C .cd-choice{border:1px solid var(--st-line);background:none;border-radius:1.75rem}
@C .cd-choice b{font:500 1.375rem/1.2 var(--font)}
@C .cd-choice[aria-pressed=true]{border-color:var(--st-ink);background:var(--st-olive)}
@C .cd-sign{align-items:flex-start;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:clamp(2.5rem,6vw,4rem) 0 2rem;border-top:1px solid var(--st-line);text-align:left}
@C .cd-sign svg{display:none}
@C .cd-sign b{font:500 clamp(1.875rem,3.6vw,3rem)/1.05 var(--font);font-style:normal;letter-spacing:-.045em}
@C .cd-sign span,@C .cd-foot{font:400 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-foot{width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:1.25rem 0 3rem;border-top:1px solid var(--st-line)}
@media(max-width:820px){
@C .dk-cd{grid-template-columns:minmax(0,1fr)}
@C .dk-cd .dk-stage{display:none}
@C .cd-ch{grid-template-columns:minmax(0,1fr);gap:1.25rem;padding:2rem 0 2.5rem}
@C .clock{grid-template-columns:repeat(2,minmax(0,1fr))}
@C .cd-elinks{margin-left:0}
}
`

const dkContentCSS = `
@st .pl [fill^="url(#h"]{display:none}
@st .pl .mu{mix-blend-mode:normal}
@st .pl .xw{fill:var(--st-ink)}
@st .pl .wm{font-family:var(--font);font-weight:500;letter-spacing:-.03em;text-transform:none}
@st .pl .sx{font-family:var(--font);font-weight:500}
@st .pl[data-art=cv]{--q0:var(--st-olive2);--q1:var(--st-olive);--q2:var(--st-surface);--q3:var(--st-ink);--q4:var(--st-bg);--ql:var(--st-bg);--qd:var(--st-olive3);--pp:var(--st-ink);--pt0:var(--st-olive);--pt2:var(--st-olive2);--o0:var(--st-ink);--o1:var(--st-ink);--o2:var(--st-ink)}
@B .bh{display:block;padding:clamp(2.5rem,6vw,4.5rem) 0 1.5rem}
@B .dk-bh .dk-tag{margin-bottom:1rem}
@B .dk-bh h1{display:block;margin:0;font-family:var(--font)}
@B .dk-bh .lede{display:block;max-width:32rem;margin-top:1.5rem;color:var(--st-muted);font:400 1.1875rem/1.65 var(--font);letter-spacing:0}
@B .fr{gap:clamp(1.5rem,4vw,3.5rem);margin-top:1.5rem;padding:1.25rem;border-radius:2.5rem 3.5rem 2.5rem 3rem/3rem 2.5rem 3.5rem 2.5rem;background:var(--st-olive)}
@B .fr .pl{aspect-ratio:12/7;border-radius:var(--dk-blob2)}
@B .fr .ft{padding-top:0;border-top:0}
@B .fr h2{max-width:none;font-size:clamp(1.625rem,3vw,2.5rem);line-height:1.08;letter-spacing:-.04em}
@B .fr .deck{max-width:26rem;margin-top:.75rem;color:var(--st-ink);opacity:.86;font:400 1.125rem/1.6 var(--font)}
@B .mr{display:flex;align-items:center;gap:.5rem;margin-bottom:.5rem;color:var(--st-ink);opacity:.8;font:500 .875rem var(--font);letter-spacing:0;text-transform:none}
@B .mr .more{display:none}
@B .sq{border-radius:50%;border-color:var(--st-olive3);background:none;color:var(--st-ink)}
@B .sq:hover{background:var(--st-ink);color:var(--st-bg)}
@B .cnt2{font:500 .9375rem var(--font);letter-spacing:0;color:var(--st-ink);opacity:.86}
@B .idx{margin-top:3rem}
@B .stat{padding:0 0 1rem;border-bottom:0;font:500 1.375rem var(--font);letter-spacing:-.025em;text-transform:none;color:var(--st-muted)}
@B .stat b{color:var(--st-ink);font-weight:500}
@B .tools{margin-top:0;padding:.75rem 0;border-top:0;border-bottom:1px solid var(--st-line);justify-content:flex-start}
@B .ctl{height:auto;padding:.4rem .9rem;border:0;border-radius:999px;background:none;color:var(--st-ink);font:500 .9375rem var(--font)}
@B .ctl.srch{width:auto;margin-left:auto;color:var(--st-muted)}
@B .cards{margin-top:1.5rem;gap:2.5rem 1.5rem}
@B .story{padding:0;border:0;background:none}
@B .story .pl,@B .cards .pl{border-radius:var(--dk-blob)}
@B .story:nth-child(3n+2) .pl{border-radius:var(--dk-blob2)}
@B .story:nth-child(3n+3) .pl{border-radius:var(--dk-blob3)}
@B .story :is(h2,h3){max-width:none;margin-top:1.25rem;font:500 1.5rem/1.15 var(--font);letter-spacing:-.03em}
@B .story .deck{color:var(--st-muted);font:400 1rem/1.55 var(--font)}
@B .bf{margin:4rem 0 0;padding:1.5rem 0 0;border-top:1px solid var(--st-line);background:none;color:var(--st-muted);font:400 .9375rem var(--font)}
@B .bf>span{color:var(--st-ink);font:600 1.125rem var(--font)}
@B .bf a:hover{color:var(--st-ink)}
@st .app:has(.bp) .tb,@st .app:has(.ps) .tb,@st .app:has(.bl) .tb{position:relative;height:auto;padding:1.25rem var(--gutter);align-items:center;gap:.5rem 2rem;border-bottom:0;background:transparent}
@st .app:has(.bp) .tb .brand span,@st .app:has(.ps) .tb .brand span{font:600 1.125rem/1 var(--font);letter-spacing:-.02em;text-transform:none}
@st .app:has(.bp) .tb nav a,@st .app:has(.ps) .tb nav a{height:auto;padding:.45rem .9rem;border:0;border-radius:999px;background:none;font:500 .9375rem/1.3 var(--font);color:var(--st-muted)}
@st .app:has(.bp) .tb nav a.on,@st .app:has(.ps) .tb nav a.on{background:var(--st-olive);color:var(--st-ink)}
@st .app:has(.ps) .tb .brand{margin-right:0}
@st .app:has(.bp) .mn,@st .app:has(.ps) .mn,@st .app:has(.bl) .mn{padding:0 var(--gutter) 5rem}
@B{max-width:var(--wide)}
@B .ah{align-items:flex-start;padding-top:clamp(2.5rem,6vw,4rem);text-align:left}
@B .ah h1{max-width:none;font:500 clamp(2.5rem,5.4vw,4.5rem)/1 var(--font);letter-spacing:-.045em}
@B .ah .eyb{font:500 .9375rem var(--font)}
@B .ar>.pl{max-width:none;aspect-ratio:16/7;border-radius:var(--dk-blob3)}
@B .bdy{grid-template-columns:minmax(0,3fr) minmax(0,34em) minmax(0,3fr);column-gap:clamp(1.5rem,5vw,4rem)}
@B .side{justify-self:start;grid-column:1;width:100%;max-width:12rem;font:400 .9375rem var(--font)}
@B .side>div{border-top:1px solid var(--st-line)}
@B .side dt{font-weight:600}
@B .copy,@B .thr{font-family:var(--font)}
@B .copy p{margin-top:1.25rem;font:400 1.125rem/1.7 var(--font);text-wrap:pretty}
@B .copy .note{font-style:normal;font-size:1.125rem;color:var(--st-ink);padding:1.25rem 1.5rem;border-radius:1.75rem;background:var(--st-olive)}
@B .copy h2{margin-top:2.5rem;margin-bottom:.75rem;font:500 clamp(1.5rem,3vw,2rem)/1.12 var(--font);letter-spacing:-.04em}
@B .fig .pl{border-radius:var(--dk-blob2)}
@B .fig figcaption{font:400 .9375rem var(--font);color:var(--st-muted)}
@B .toc{height:3rem;margin:0 0 2rem;padding-inline:0;border-color:var(--st-line);font:500 .9375rem var(--font)}
@B .thread h2{font:500 1.5rem var(--font)}
@st .app .ps{max-width:var(--wide);margin-inline:auto}
@P .pfh{display:grid}
@P.cs .pfh{padding-top:clamp(2.5rem,5vw,4rem)}
@P h1.display{max-width:none;font-size:clamp(2.5rem,5.6vw,4.75rem);line-height:1;letter-spacing:-.045em}
@P .pfd{margin-top:1.5rem}
@P .cnt{max-width:32rem;color:var(--st-muted);font:400 1.1875rem/1.65 var(--font)}
@P.cs .dsc .cnt{color:var(--st-ink)}
@P.cs .hero-plate .pl{border-radius:var(--dk-blob3)}
@P .pair .pl{border-radius:var(--dk-blob2)}
@P .dk-copy .btn{margin-top:1.75rem}
@P .work{gap:3rem 1.5rem;margin-top:1rem;align-items:start}
@P .tile .pl{aspect-ratio:3/2;border-radius:var(--dk-blob);border:0}
@P .tile:nth-child(even) .pl{border-radius:var(--dk-blob2)}
@P .tile h2{margin-top:1.25rem;font:500 1.5rem/1.15 var(--font);letter-spacing:-.03em}
@P .tile p{max-width:none;margin-top:.35rem;color:var(--st-muted);font-size:1rem;line-height:1.55}
@P .tile .stamp{margin-top:.5rem;font:500 .875rem var(--font);color:var(--st-muted)}
@P .pff{margin:4rem 0 0;padding:1.5rem 0 3rem;background:none;color:var(--st-muted);border-top:1px solid var(--st-line)}
@P .pff .fw{display:none}
@P .pff .fl{margin-top:0;font:400 .9375rem var(--font)}
@P .pff a,@P .pff .fl span{color:var(--st-muted)}
@P .pff a:hover{color:var(--st-ink)}
@P .wd{display:none}
@P .facts>div{border-bottom:1px solid var(--st-line)}
@P .facts dt{font:500 .875rem var(--font);color:var(--st-muted)}
@P .facts dd{font:500 1.375rem/1.2 var(--font);letter-spacing:-.02em}
@P .tags li{border-radius:999px;background:var(--st-olive);box-shadow:none;font-family:var(--font);color:var(--st-ink)}
@media(max-width:820px){
@B .bdy{display:flex;flex-direction:column;gap:1.5rem}
@B .side{max-width:34em}
@B .fr .pl{aspect-ratio:4/3}
}
`

const dkGameCSS = `
@st .ph.dk-ph{padding:clamp(2rem,5vw,3.5rem) 0 1.5rem}
@st .dk-ph .sub{max-width:30rem;margin:1.25rem 0 0;color:var(--st-muted);font:400 1.1875rem/1.65 var(--font)}
@st .gm{gap:clamp(1.5rem,4vw,3rem)}
@st .cell{border-radius:var(--dk-blob);background:var(--st-olive);box-shadow:none}
@st .cell:nth-child(3n+2){border-radius:var(--dk-blob2);background:var(--st-olive2)}
@st .cell:nth-child(3n+3){border-radius:var(--dk-blob3);background:var(--st-surface)}
@st .cell.lit{background:var(--st-action)}
@st .hud{border-top:1px solid var(--st-line)}
@st .hud .row{border-bottom:1px solid var(--st-line)}
@st .lbl.lbl{font:500 .9375rem var(--font)}
@st .hud .big{font:500 2.5rem/1 var(--font);letter-spacing:-.05em;font-variant-numeric:lining-nums tabular-nums}
@st .num{font-family:var(--font)}
@st .rank{font:500 .9375rem var(--font)}
@st .bar,@st .ctl .bar{height:.5rem;border-radius:999px;background:var(--st-olive2)}
@st .bar i{border-radius:999px;background:var(--st-olive3)}
@st .rows,@st .ctl .rows{border-top-color:var(--st-line)}
@st .row{border-bottom-color:var(--st-line)}
@st .row .rt b{font:500 1.375rem/1.2 var(--font);letter-spacing:-.025em}
@st .gcab{border-radius:2rem;box-shadow:none;border:0;background:var(--st-olive)}
@st .gcard{border-radius:1.5rem;box-shadow:none;background:var(--st-surface)}
@st .gbar{border-radius:999px;box-shadow:none;background:var(--st-olive2)}
@st .gbar i{background:var(--st-olive3)}
`

const dkToolsCSS = `
@A{--kerb:repeating-linear-gradient(-63.435deg,var(--st-olive3) 0 6px,var(--st-olive) 6px 12px);background:transparent}
@A[data-nav=side]>.tb{margin:.75rem 0 .75rem .75rem;height:calc(100vh - 1.5rem);padding:1.25rem .9rem;border-radius:2rem;background:var(--st-surface)}
@A[data-nav=side]>.tb nav a{border-radius:999px;color:var(--st-muted)}
@A[data-nav=side]>.tb nav a:hover{color:var(--st-ink)}
@A[data-nav=side]>.tb nav a.on{background:var(--st-olive);color:var(--st-ink)}
@A[data-nav=side] .mn{min-height:0;margin:.75rem .75rem .75rem 0;padding:1.5rem 1.5rem 4rem;border:0;border-radius:0;background:transparent}
@A .tb .brand span{letter-spacing:-.02em}
@A .ap .ph{padding-bottom:1.25rem;border-bottom:1px solid var(--st-line)}
@A .ap .ph h1{font-size:clamp(1.875rem,1.2rem + 2.2vw,2.75rem);font-weight:500;letter-spacing:-.045em;line-height:1.05}
@A .ap .ph .eyb,@A .ap .ph .sub{color:var(--st-muted);font-size:1rem}
@A .ap .compose{min-height:3.5rem;padding:.5rem .6rem .5rem 1.25rem;border:0;border-radius:999px;background:var(--st-surface);color:var(--st-muted)}
@A .ap .compose .ic{color:var(--st-olive3)}
@A .ap .compose .btn{height:2.5rem;padding:0 1.25rem}
@A .ap .rows,@A .ap .cal,@A .ap .sum,@A .ap .col,@A .ap .matrix{border:0;border-radius:1.75rem;background:var(--st-surface)}
@A .ap .rows{padding:.5rem 1.25rem}
@A .ap .col{padding:.75rem}
@A .ap .col .card{border-color:var(--st-line);border-radius:1.25rem;background:var(--st-olive2)}
@A .ap .sum{padding:1.5rem}
@A .ap .sum:first-of-type{background:var(--st-olive)}
@A .ap .sum b{font-size:2.5rem;font-weight:500;letter-spacing:-.05em}
@A .ap .row{border-color:var(--st-line);padding:.9rem .5rem}
@A .ap .rows .row:hover{background:var(--st-olive2)}
@A .ap .rt b{font-size:1rem;font-weight:500;letter-spacing:-.01em}
@A .ap .rt small,@A .ap .meta{color:var(--st-muted);font-size:.875rem}
@A .ap .bar{height:.5rem;border-radius:999px;background:var(--st-olive2)}
@A .ap .bar i{border-radius:999px;background:var(--st-olive3)}
@A .ap .bar i.warn{background:var(--st-ink)}
@A .slot{border-radius:1rem;background:var(--st-olive);box-shadow:none}
@A .pill,@A .chip{border:0;background:var(--st-olive2);color:var(--st-ink)}
@A .sw{border-color:var(--st-olive3);background:var(--st-olive2)}
@A .sw.on{border-color:transparent;background:var(--st-olive3)}
@A .sw.on::after{background:var(--st-bg)}
@A .inp{border:1px solid var(--st-line);border-radius:999px;background:var(--st-surface);color:var(--st-ink)}
@A .stage{min-height:100vh}
@A[data-shell] .phone{max-width:30rem;background:transparent;position:relative}
@A .top .brand span{font-weight:600}
@A .phone .ph h1{font-size:clamp(2rem,1.5rem + 2vw,2.5rem);letter-spacing:-.045em}
@A .phone .ap .rows{padding:.25rem 1.25rem;border-radius:2rem}
@A .tabbar{border-radius:999px;background:var(--st-surface)}
@A .tabbar a{color:var(--st-muted)}
@A .tabbar a.on{background:var(--st-olive);color:var(--st-ink)}
@A .dock{background:linear-gradient(transparent,var(--st-bg) 70%)}
@A .fab{background:var(--st-action);color:var(--st-on-action);box-shadow:none}
@media(max-width:820px){
@A[data-nav=side]>.tb{height:auto;margin:.75rem;border-radius:1.75rem}
@A[data-shell] .phone{max-width:none}
}
`
