package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Scandinavian (HAY, Muuto): a warm white page, one sage that does every job, oak as the second material, soft plates in three quiet tones
// each holding one piece of furniture drawn as a few flat shapes (an arch, a circle, a rounded block), medium-weight sans with a tight
// tracking, 14px corners, 96px between sections, hairlines the colour of paper edges, and grids of three or four that put the product
// before the words. Nothing is black, nothing is loud, nothing has a heavy shadow. Recipe: design/mock-references/art-styles.md section 5
// (quiet and luxe); references: hay.com, muuto.com.
func init() {
	registerStyle(artStyle{
		ID:     "scandi",
		Tokens: scandiTokens,
		CSS:    scandiCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   (*mockCtx).scLandingHero,
			"shop":      (*mockCtx).scShopHero,
			"countdown": (*mockCtx).scCountdownHero,
			"blog":      (*mockCtx).scBlogHero,
			"portfolio": (*mockCtx).scPortfolioHero,
			"game":      (*mockCtx).scGameHero,
		},
		Allow: map[slopRule]string{
			slopCards:  "the soft plate is the style's one container (HAY and Muuto set every product and room on one); rows, schedules and footers stay open lines",
			slopArrows: "not the style's: the shop's calm flavour and the blog's paper flavour draw their own chrome (pager, filter chevrons, newsletter go-arrow) that the house look draws as other flavours; no hero, button or link of this style adds an arrow",
			slopTilt:   "not the style's: the shop's product drawings and the blog's and portfolio's plate art carry rotated shapes in the template's own inline SVG; the style's CSS rotates nothing",
		},
	})
}

// ---------- tokens ----------

// scandiTokens: the page is the project's warm white, the text its ink, the sage its primary pulled until a white label reads on it (the
// one fill and the one link), the oak its accent held to a quiet sand, and three plate tones are the page moved toward sand, sage and a
// blush made from the secondary. Two furniture tones sit on those plates: a deep sage and the oak.
func scandiTokens(th rolecontext.MockTheme) styleTokens {
	t := baseTokens(th)
	t.Bg, t.Surface = th.Background, th.Surface
	if rolecontext.Contrast(t.Surface, t.Bg) < 1.03 {
		t.Surface = mix(t.Bg, "#ffffff", .6)
	}
	t.Ink = holdOn(th.Text, 8, t.Bg, t.Surface)
	t.Line = mix(t.Bg, t.Ink, .14)
	sage := th.Primary
	if _, s, _ := hslOf(sage); s > .32 {
		sage = withSat(sage, .32)
	}
	sage = holdOn(sage, 5, t.Bg, t.Surface)
	for rolecontext.Contrast("#ffffff", sage) < 5 {
		next := mix(sage, t.Ink, .1)
		if next == sage {
			break
		}
		sage = next
	}
	t.Action, t.OnAction = sage, "#ffffff"
	if rolecontext.Contrast("#ffffff", sage) < styleTextRatio {
		t.OnAction = labelOn(sage)
	}
	oakH, oakS, _ := hslOf(th.Accent)
	oak := hexOfHSL(oakH, min(max(oakS, .25), .45), .64)
	blush := th.Secondary
	if _, s, _ := hslOf(blush); s > .35 {
		blush = withSat(blush, .3)
	}
	plates := [3]string{mix(t.Bg, oak, .34), mix(t.Bg, sage, .2), mix(t.Bg, blush, .2)}
	t.Muted = holdOn(th.Muted, 4.8, t.Bg, t.Surface, plates[0], plates[1], plates[2])
	for i := 0; i < 20 && scMinContrast(oak, plates[:]) < 1.6; i++ {
		oak = mix(oak, t.Ink, .08)
	}
	t.A1, t.A2, t.A3 = sage, holdOn(t.Ink, 8, t.Bg), holdOn(mix(oak, t.Ink, .5), styleTextRatio, t.Bg, t.Surface)
	t.Link = sage
	t.Extra = map[string]string{
		"plate1": plates[0],
		"plate2": plates[1],
		"plate3": plates[2],
		"deep":   mix(sage, t.Ink, .18),
		"oak":    oak,
		"window": mix(t.Bg, "#ffffff", .5),
	}
	return t.finish()
}

func scMinContrast(fg string, grounds []string) float64 {
	low := 22.0
	for _, g := range grounds {
		low = min(low, rolecontext.Contrast(fg, g))
	}
	return low
}

// ---------- the room ----------

// scRoom is one still life of furniture on a plate, three rooms picked by the brand's seed: a lamp, a stool and a vase before an arched
// window; a round table, a chair and a pendant; a shelf, a bench and a mirror. Every shape is flat and in one of two tones.
func (c *mockCtx) scRoom() string {
	seed := brandSeed(c.spec.Brand)
	var b strings.Builder
	b.WriteString(`<svg class="sc-room" viewBox="0 0 480 560" preserveAspectRatio="xMidYMax meet" aria-hidden="true" focusable="false">`)
	switch seedPick(seed, "room", 3) {
	case 0:
		b.WriteString(`<path class="w" d="M96 500V230a144 144 0 0 1 288 0V500z"/>`)
		b.WriteString(`<rect class="a" x="303" y="196" width="6" height="304" rx="3"/><path class="b" d="M262 196a44 44 0 0 1 88 0z"/><ellipse class="a" cx="306" cy="500" rx="34" ry="7"/>`)
		b.WriteString(`<rect class="a" x="96" y="382" width="104" height="16" rx="8"/><path class="s" d="M112 398l-12 102M184 398l12 102"/>`)
		b.WriteString(`<rect class="b" x="216" y="410" width="46" height="90" rx="22"/><path class="s" d="M239 410V330"/><circle class="a" cx="239" cy="322" r="11"/>`)
	case 1:
		b.WriteString(`<rect class="w" x="70" y="60" width="340" height="440" rx="24"/>`)
		b.WriteString(`<path class="s" d="M240 60V150"/><path class="b" d="M196 150a44 44 0 0 1 88 0z"/>`)
		b.WriteString(`<ellipse class="a" cx="154" cy="420" rx="62" ry="12"/><path class="s" d="M154 432V500M122 500h64"/>`)
		b.WriteString(`<rect class="b" x="262" y="392" width="100" height="20" rx="10"/><rect class="a" x="342" y="290" width="20" height="110" rx="10"/><path class="s" d="M276 412l-8 88M348 412l8 88"/>`)
		b.WriteString(`<circle class="a" cx="152" cy="396" r="14"/>`)
	default:
		b.WriteString(`<circle class="w" cx="324" cy="190" r="86"/><circle class="s" cx="324" cy="190" r="86" fill="none"/>`)
		b.WriteString(`<rect class="a" x="70" y="250" width="124" height="250" rx="12"/><path class="s" d="M70 330H194M70 410H194"/><rect class="b" x="86" y="274" width="30" height="46" rx="8"/><circle class="b" cx="166" cy="296" r="14"/><rect class="b" x="92" y="346" width="52" height="54" rx="10"/>`)
		b.WriteString(`<rect class="b" x="240" y="420" width="190" height="24" rx="12"/><path class="s" d="M262 444l-8 56M408 444l8 56"/><path class="a" d="M290 420a26 26 0 0 1 52 0z"/>`)
	}
	b.WriteString(`<path class="s" d="M0 500H480"/>`)
	b.WriteString(`</svg>`)
	return b.String()
}

// ---------- the headline ----------

// scHeadline sets the page's one h1 in the medium sans, tight and left. A long headline is set smaller.
func scHeadline(class, text string) string {
	scale := 1.0
	switch n := utf8.RuneCountInString(text); {
	case n > 70:
		scale = .6
	case n > 48:
		scale = .72
	case n > 32:
		scale = .86
	}
	return fmt.Sprintf(`<h1 class="%s" style="--sc-k:%g">%s</h1>`, class, scale, esc(text))
}

// ---------- heroes ----------

func (c *mockCtx) scPlate(class string) string {
	return `<figure class="sc-plate` + class + `">` + c.scRoom() + `</figure>`
}

func scTag(text string) string {
	if text == "" {
		return ""
	}
	return `<p class="sc-tag">` + esc(text) + `</p>`
}

func (c *mockCtx) scLandingHero() string {
	s := c.scr
	return `<header class="sc-hero" data-k="hero"><div class="sc-copy">` + scTag(s.Eyebrow) + scHeadline("sc-h1", s.Headline) +
		pText(s.Tagline, "lede") + `<div class="sc-act">` + c.ctaButton("lg") + `</div></div>` + c.scPlate("") + `</header>`
}

func (c *mockCtx) scShopHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="sp sc-shead" data-k="header"><div class="sc-copy">` + scTag(s.Eyebrow) + scHeadline("sc-h1 sc-h1s", s.Headline) + pText(s.Tagline, "sub"))
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(`<div class="sc-act">` + c.screenLink("link", cart, esc(s.Cta)) + `</div>`)
		} else {
			fmt.Fprintf(&b, `<div class="sc-act"><span class="link">%s</span></div>`, esc(s.Cta))
		}
	}
	b.WriteString(`</div>` + c.scPlate(" sc-wide") + `</header>`)
	return b.String()
}

func (c *mockCtx) scCountdownHero() string {
	s := c.scr
	t := c.countdownTarget()
	h1 := scHeadline("sc-h1", s.Headline)
	if a, b, ok := splitNames(s.Headline); ok {
		h1 = scHeadline("sc-h1", a+" & "+b)
	}
	when := t.Format("2 January 2006")
	if place(s.Tagline) {
		when += " · " + s.Tagline
	}
	var b strings.Builder
	b.WriteString(`<header class="cd-mast sc-cd" data-k="hero"><div class="sc-copy">` + scTag(s.Eyebrow) + h1 + `<p class="sc-when">` + esc(when) + `</p>`)
	if s.Tagline != "" && !place(s.Tagline) {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(`</div>` + c.scPlate(" sc-side") + c.cdClock(c.cdLook(), t) + `</header>`)
	return b.String()
}

func (c *mockCtx) scBlogHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="bh sc-bh" data-k="header">` + scTag(s.Eyebrow) + scHeadline("sc-h1 sc-h1m", s.Headline) + pText(s.Tagline, "lede"))
	if len(s.Items) < 3 && s.Cta != "" {
		fmt.Fprintf(&b, `<div class="acts-row"><button type="button" class="btn ghost chip">%s</button></div>`, esc(s.Cta))
	}
	b.WriteString(`</header>`)
	return b.String()
}

func (c *mockCtx) scPortfolioHero() string {
	s := c.scr
	return `<header class="pfh sc-hero sc-phero" data-k="header"><div class="sc-copy">` + scTag(s.Eyebrow) + scHeadline("sc-h1", s.Headline) + pText(s.Tagline, "lede") + ghostIf(s.Cta) + `</div>` + c.scPlate("") + `</header>`
}

func (c *mockCtx) scGameHero() string {
	s := c.scr
	return `<header class="ph sc-ph" data-k="header"><div class="sc-copy">` + scTag(s.Eyebrow) + scHeadline("sc-h1 sc-h1m", s.Headline) + pText(s.Tagline, "sub") + `</div></header>`
}

// ---------- the stylesheet ----------

func scandiCSS(c *mockCtx) string {
	k := 3
	if n := len(c.scr.Items); n >= 2 && n <= 4 {
		k = n
	}
	css := scBaseCSS + scLandingCSS + scShopCSS + scCountdownCSS + scContentCSS + scGameCSS
	return strings.NewReplacer(
		"@SANS", fontStacks["sans"],
		"@L", "@st .app[data-fl]", "@S", "@st .shop[data-flavour]", "@C", "@st .cd[data-look]", "@B", "@st .app .bp", "@P", "@st .app .ps", "@K", fmt.Sprint(k),
	).Replace(css) + c.scPlateInks()
}

func (c *mockCtx) scPlateInks() string {
	var b strings.Builder
	b.WriteString(`@st .blog svg,@st .pf svg{`)
	for i, g := range []string{"plate1", "plate2", "plate3", "plate1", "plate2", "plate3", "plate1", "plate2", "plate3"} {
		fmt.Fprintf(&b, "--gr%d:var(--st-%s);", i, g)
	}
	for i, s := range []string{"var(--st-deep)", "var(--st-oak)", "var(--st-a1)", "var(--st-oak)", "var(--st-deep)", "var(--st-oak)", "var(--st-a1)", "var(--st-oak)", "var(--st-deep)", "var(--st-a1)", "var(--st-bg)"} {
		fmt.Fprintf(&b, "--sh%d:%s;", i, s)
	}
	b.WriteString(`}`)
	return b.String()
}

const scBaseCSS = `
@st{--font:@SANS;--r:14px;--r-sm:10px;--sc-r:14px;--sc-r2:24px;--wide:76rem;--gutter:clamp(1.25rem,4vw,3.5rem)}
@st .app,@st .app[data-fl],@st .shop[data-flavour]{--r:14px;--r-sm:10px;background:transparent}
@st ::selection{background:var(--st-plate2);color:var(--st-ink)}
@st a:focus-visible,@st button:focus-visible,@st summary:focus-visible{outline:2px solid var(--st-link);outline-offset:3px;border-radius:12px}
@st h1,@st h2,@st h3{font-family:var(--font);font-weight:500;letter-spacing:-.02em}
@st .eyb,@st .lbl,@st .lp-tag,@st .sc-tag{font:500 .875rem/1.4 var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@st .lp-tag{padding:0;background:none}
@st .btn,@st .lpb{min-height:3.25rem;height:auto;padding:.9rem 1.75rem;border:0;border-radius:12px;background:var(--st-action);color:var(--st-on-action);font:500 1rem/1.1 var(--font);letter-spacing:0;box-shadow:none;filter:none}
@st .btn:hover,@st .lpb:hover{filter:none;background:var(--st-deep)}
@st .btn.ghost{background:transparent;color:var(--st-ink);box-shadow:inset 0 0 0 1px var(--st-line)}
@st .btn.ghost:hover{background:var(--st-plate2);box-shadow:inset 0 0 0 1px var(--st-plate2)}
@st .btn.lg{min-height:3.25rem;padding:.9rem 1.875rem}
@st .link{color:var(--st-link);font:500 1rem var(--font);text-decoration:underline;text-decoration-thickness:1px;text-underline-offset:.3em}
@st .tb{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 2rem;height:auto;min-height:0;padding:1.25rem var(--gutter);overflow:visible;mask:none;animation:none;border-bottom:1px solid var(--st-line);background:transparent}
@st .tb .brand i{display:none}
@st .tb .brand span{white-space:normal;font:600 1.375rem/1 var(--font);letter-spacing:-.03em;color:var(--st-ink)}
@st .tb nav{margin-left:auto;gap:.25rem;flex-wrap:wrap}
@st .tb nav a{height:auto;padding:.5rem .9rem;border-radius:999px;color:var(--st-muted);font:500 .9375rem/1.3 var(--font)}
@st .tb nav a:hover{color:var(--st-ink)}
@st .tb nav a.on{background:var(--st-plate2);color:var(--st-ink)}
@st .tb nav a.on::after{display:none}
@st .tbr{margin-left:0}
@st .mn{padding:0 var(--gutter) 6rem}
@st .page{max-width:var(--wide)}
@st .sc-h1{max-width:none;font-size:calc(clamp(2.5rem,.9rem + 5vw,5rem)*var(--sc-k,1));font-weight:500;line-height:1.04;letter-spacing:-.035em;text-wrap:balance;overflow-wrap:anywhere}
@st .sc-h1m{font-size:calc(clamp(2.25rem,.8rem + 4vw,4rem)*var(--sc-k,1))}
@st .sc-h1s{font-size:calc(clamp(2.25rem,.8rem + 3.6vw,3.75rem)*var(--sc-k,1))}
@st .sc-tag{margin:0 0 1.25rem}
@st .sc-hero{display:grid;grid-template-columns:minmax(0,5fr) minmax(0,6fr);gap:clamp(2rem,5vw,5rem);align-items:center;padding:clamp(1.5rem,4vw,3rem) 0 clamp(2.5rem,5vw,4.5rem)}
@st .sc-copy{min-width:0}
@st .sc-copy .lede{max-width:30rem;margin-top:1.5rem;color:var(--st-muted);font:400 clamp(1.0625rem,1rem + .3vw,1.1875rem)/1.65 var(--font)}
@st .sc-act{margin-top:2rem}
@st .sc-plate{position:relative;margin:0;aspect-ratio:1/1;max-height:min(34rem,calc(100svh - 10rem));width:100%;border-radius:28px;background:var(--st-plate2);overflow:hidden}
@st .sc-room{position:absolute;inset:0;width:100%;height:100%}
@st .sc-room .w{fill:var(--st-window)}
@st .sc-room .a{fill:var(--st-deep)}
@st .sc-room .b{fill:var(--st-oak)}
@st .sc-room .s{fill:none;stroke:var(--st-deep);stroke-width:3;stroke-linecap:round}
@media(max-width:820px){
@st .sc-hero{grid-template-columns:minmax(0,1fr);gap:2rem;padding-top:1rem}
@st .sc-plate{aspect-ratio:4/3}
@st .tb nav{margin-left:0}
}
`

const scLandingCSS = `
@L .lp-tb{padding:1.25rem var(--gutter)}
@L .lp-tb nav{margin:0 0 0 auto;flex:0 1 auto}
@L .lp-tb .tbr{display:none}
@L .lp-mn{padding:0 var(--gutter)}
@L .lp{gap:0;max-width:var(--wide)}
@L .lp>*+*{margin-top:0}
@L .lp-head{padding:clamp(3rem,7vw,6rem) 0 2rem;gap:1rem}
@L .lp-head h1{max-width:16ch;font-size:clamp(2.25rem,5vw,4.25rem);line-height:1.05;letter-spacing:-.035em;text-wrap:balance}
@L .lp-head .lede{max-width:32rem;color:var(--st-muted);font:400 1.1875rem/1.65 var(--font)}
@L .points{display:grid;grid-template-columns:repeat(@K,minmax(0,1fr));gap:2rem;margin-top:1rem}
@L .pt{display:block;min-height:0;padding:0;border-radius:0;background:none}
@L .pt::before{content:"";display:block;aspect-ratio:5/4;margin-bottom:1.25rem;border-radius:20px;background:radial-gradient(circle at 36% 50%,var(--st-oak) 0 17%,transparent 17.6%),radial-gradient(circle at 68% 42%,var(--st-deep) 0 11%,transparent 11.6%),linear-gradient(var(--st-deep),var(--st-deep)) 68% 78%/20% 36% no-repeat,var(--st-plate1)}
@L .pt:nth-child(3n+2)::before{background:radial-gradient(circle at 50% 36%,var(--st-deep) 0 15%,transparent 15.6%),linear-gradient(var(--st-deep),var(--st-deep)) 50% 78%/30% 44% no-repeat,radial-gradient(circle at 24% 66%,var(--st-oak) 0 9%,transparent 9.6%),var(--st-plate2)}
@L .pt:nth-child(3n+3)::before{background:linear-gradient(var(--st-oak),var(--st-oak)) 34% 66%/40% 34% no-repeat,radial-gradient(circle at 72% 54%,var(--st-deep) 0 20%,transparent 20.6%),var(--st-plate3)}
@L .pt .idx{display:none}
@L .pt h3{font-size:1.375rem;line-height:1.2;letter-spacing:-.02em}
@L .pt p{margin-top:.5rem;color:var(--st-muted);font:400 1rem/1.6 var(--font)}
@L .plans{display:grid;gap:1.5rem;margin-top:1rem}
@L .plan{display:flex;flex-direction:column;gap:.5rem;min-height:0;padding:2rem;border-radius:24px;background:var(--st-plate1)}
@L .plan:nth-child(3n+2){background:var(--st-plate2)}
@L .plan:nth-child(3n+3){background:var(--st-plate3)}
@L .plan h3{font-size:1.5rem}
@L .plan .price{font:500 2.5rem/1.1 var(--font);letter-spacing:-.04em}
@L .plan p{color:var(--st-ink);opacity:.82}
@L .plan .per{color:var(--st-muted);font:500 .9375rem var(--font)}
@L .plan .btn.ghost{margin-top:1rem;align-self:flex-start;background:var(--st-bg)}
@L .lp-fw{padding:0 var(--gutter)}
@L .lp-end{display:grid;grid-template-columns:minmax(0,1fr);margin-top:clamp(4rem,8vw,6rem);padding:clamp(2.5rem,6vw,5rem);border-radius:28px;background:var(--st-plate2)}
@L .lp-el,@L .lp-er{display:block}
@L .lp-big{display:block;padding:0;background:none;border:0}
@L .lp-big h2{max-width:34rem;font-size:clamp(1.875rem,4vw,3.25rem);line-height:1.08;letter-spacing:-.035em}
@L .lp-cta{display:block;margin-top:1.75rem;padding:0;background:none}
@L .lp-cta .lpb{min-height:3.25rem;padding:.9rem 1.875rem;background:var(--st-action);color:var(--st-on-action)}
@L .lp-cta .lpb::after,@L .lp-cta .ic{display:none}
@L .lp-art{display:none}
@L .lp-links,@L .lp-foot>.lp-links{display:flex;flex-direction:row;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:1rem 2rem;margin-top:3rem;padding:1.5rem 0 0;border-top:1px solid var(--st-line);background:none;color:var(--st-muted)}
@L .lp-foot>.lp-links{margin-top:0}
@L .lp-links .brand i{display:none}
@L .lp-links .brand span{font:600 1.125rem var(--font);letter-spacing:-.03em;color:var(--st-ink)}
@L .lp-foot nav a{color:var(--st-muted);font:500 .9375rem var(--font)}
@L .lp-foot nav a.on{color:var(--st-ink)}
@L .lp-fine{margin:0;padding:.75rem 0 3rem;color:var(--st-muted);font:400 .875rem var(--font)}
@media(max-width:820px){
@L .points{grid-template-columns:minmax(0,1fr);gap:2rem}
@L .pt::before{aspect-ratio:16/9}
@L .lp-end{padding:2rem 1.5rem;border-radius:24px}
}
`

const scShopCSS = `
@S .ann{min-height:0;padding:.625rem var(--gutter);background:var(--st-plate1);color:var(--st-ink);font:500 .875rem var(--font)}
@S .sh{display:grid;grid-template-columns:auto minmax(0,1fr) auto auto;grid-template-areas:"wm nav srch tools";align-items:center;column-gap:1.75rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);min-height:0;margin:0 auto;padding:1.25rem 0;border-bottom:1px solid var(--st-line);background:transparent}
@S .wm{justify-self:start;padding:0;font:600 1.5rem/1 var(--font);letter-spacing:-.03em;color:var(--st-ink)}
@S .sh nav{justify-self:end;max-width:100%;padding:0;gap:.25rem;mask:none;animation:none;overflow:visible}
@S .sh nav a{padding:.5rem .9rem;border-radius:999px;font:500 .9375rem/1.3 var(--font);color:var(--st-muted)}
@S .sh nav a[aria-current]{background:var(--st-plate2);color:var(--st-ink)}
@S .srch{color:var(--st-ink)}
@S .tools{font:500 .9375rem var(--font)}
@S .bag b{background:var(--st-action);color:var(--st-on-action);font-family:var(--font)}
@S .mn.pg-shelf,@S .mn.pg-product,@S .mn.pg-cart{padding:0}
@S .sx{width:calc(100% - 2*var(--gutter));max-width:var(--wide)}
@S .sp{display:grid;grid-template-columns:minmax(0,6fr) minmax(0,5fr);gap:clamp(1.5rem,4vw,4rem);align-items:center;padding:clamp(1.5rem,4vw,3rem) 0 2rem}
@S .sp .sub{max-width:28rem;margin:1.25rem 0 0;color:var(--st-muted);font:400 1.1875rem/1.65 var(--font)}
@S .sp:not(.sc-shead) h1{font-size:clamp(2.25rem,4.4vw,3.5rem);letter-spacing:-.035em;line-height:1.05}
@S .sc-wide{aspect-ratio:16/9;border-radius:24px;background:var(--st-plate1)}
@S .tbar{min-height:3.25rem;margin:0;border:0;border-bottom:1px solid var(--st-line);font:500 .9375rem var(--font)}
@S .tf{color:var(--st-ink)}
@S .cnt,@S .lb{color:var(--st-muted)}
@S .shelf{--rg:2rem;gap:2.5rem 1.5rem;padding-top:2rem}
@S .product{padding:0;border:0;border-radius:0;background:none;overflow:visible}
@S .plate.pa{aspect-ratio:1/1;border-radius:20px}
@S .product>h3{margin:1rem 0 0;font:500 1.125rem/1.3 var(--font);letter-spacing:-.01em}
@S .product>.t{margin:.25rem 0 0;color:var(--st-muted);font:400 .9375rem/1.55 var(--font)}
@S .product>.cost{margin:.75rem 0 0;font:500 1rem var(--font)}
@S .product>footer{margin:.75rem 0 0}
@S .product>footer .btn{width:100%;min-height:3rem;border-radius:12px}
@S .price{font-family:var(--font);font-weight:500}
@S .badge{top:.875rem;left:.875rem;bottom:auto;padding:.25rem .7rem;border-radius:999px;background:var(--st-bg);color:var(--st-ink);font:500 .8125rem var(--font)}
@S .plate.pa svg{inset:8%;width:84%;height:84%;filter:url(#st-duotone);mix-blend-mode:multiply}
@S .plate.pa,@S .product:nth-child(3n+1)>.plate{background:var(--st-plate1)}
@S .product:nth-child(3n+2)>.plate{background:var(--st-plate2)}
@S .product:nth-child(3n+3)>.plate{background:var(--st-plate3)}
@S .pdx{gap:clamp(2rem,5vw,4rem);padding-top:2.5rem;max-width:var(--wide)}
@S .gal .plate{background:var(--st-plate1);border-radius:24px}
@S .gal .plate:not(.main){background:var(--st-plate2);box-shadow:none;border-radius:16px}
@S .gal .main{aspect-ratio:1/1}
@S .info .eyb{font:500 .875rem var(--font)}
@S .info h1{font-size:clamp(2.25rem,4.4vw,3.5rem);letter-spacing:-.035em;line-height:1.05}
@S .pdx .cost{font:500 1.5rem var(--font)}
@S .pill span{border-radius:12px;border-color:var(--st-line);font:500 .9375rem var(--font)}
@S .pill:has(input:checked) span{border-color:var(--st-action);background:var(--st-plate2);color:var(--st-ink);box-shadow:inset 0 0 0 1px var(--st-action)}
@S .qty,@S .lq{border-radius:12px;border-color:var(--st-line);font-family:var(--font)}
@S .buyrow .btn{font:500 1rem var(--font)}
@S .pdx .lede{color:var(--st-muted);font-size:1.0625rem}
@S .acc summary{font:500 1.0625rem var(--font)}
@S .acc,@S .accs{border-color:var(--st-line)}
@S .rel{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-top:4rem}
@S .rel h2{margin-bottom:1.5rem;font-size:clamp(1.5rem,3vw,2rem);letter-spacing:-.03em}
@S .rc h3{font:500 1.0625rem/1.3 var(--font)}
@S .rc .plate{background:var(--st-plate3);border-radius:16px}
@S .cartx{gap:3rem}
@S .th{border-bottom:1px solid var(--st-line);font:500 .875rem var(--font);letter-spacing:0;text-transform:none}
@S .line{border-color:var(--st-line)}
@S .line .rt b{font:500 1.125rem/1.3 var(--font)}
@S .line .plate{background:var(--st-plate1);border-radius:14px}
@S .sumpanel{padding:1.75rem;border-radius:24px;background:var(--st-plate2)}
@S .sumtot span,@S .sumtot b{font:500 1.375rem var(--font)}
@S .sf{width:100%;max-width:none;margin:5rem 0 0;padding:0 var(--gutter) 2rem;background:var(--st-plate1);color:var(--st-ink);border-radius:28px 28px 0 0}
@S .fg{width:100%;max-width:var(--wide);margin-inline:auto;padding:3rem 0 2rem}
@S .fh{font:600 1.125rem/1.2 var(--font);letter-spacing:-.02em}
@S .fc,@S .fs{color:var(--st-muted);font:400 .9375rem var(--font)}
@S .fs{width:100%;max-width:var(--wide);margin-inline:auto;border-top:1px solid color-mix(in oklab,var(--st-ink) 14%,transparent)}
@S .nlf{border:0;border-radius:12px;background:var(--st-bg);padding:.75rem 1rem;color:var(--st-muted);font:400 .9375rem var(--font)}
@media(max-width:820px){
@S .sp{grid-template-columns:minmax(0,1fr);align-items:start}
@S .sc-wide{aspect-ratio:16/10}
}
@media(max-width:40rem){
@S .sh{grid-template-columns:2.5rem minmax(0,1fr) auto;grid-template-areas:"bg wm tools";column-gap:.5rem;padding:.75rem 0}
@S .wm{font-size:1.375rem;justify-self:center}
@S .sh .bg{display:block}
@S .sh nav{display:none}
@S .sh:has(.bg[open]) nav{display:flex;border-bottom:1px solid var(--st-line);background:var(--st-bg)}
}
`

const scCountdownCSS = `
@C{--cd-pad:var(--gutter);--cd-t-cap:.875rem;--cd-track:0;--cd-t-clock:clamp(2.5rem,5vw,4rem);background:transparent}
@C .cd-ebar{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 2rem;padding:1.25rem var(--gutter);border-bottom:1px solid var(--st-line);background:transparent}
@C .cd-mono{gap:.6rem}
@C .cd-mono svg{display:none}
@C .cd-mono span{font:600 1.375rem/1 var(--font);letter-spacing:-.03em;text-transform:none;color:var(--st-ink)}
@C .cd-elinks{margin-left:auto;gap:.25rem}
@C .cd-elinks a{padding:.5rem .9rem;border-radius:999px;font:500 .9375rem/1.3 var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted);box-shadow:none}
@C .cd-elinks a[aria-current]{background:var(--st-plate2);color:var(--st-ink)}
@C .cd-ebar .btn{min-height:0;padding:.7rem 1.25rem;font:500 .9375rem/1 var(--font)}
@C .cd-dots{display:none}
@C .cd-mast{align-items:flex-start;gap:2rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:clamp(2rem,5vw,4rem) 0 3rem}
@C .sc-cd{display:grid;grid-template-columns:minmax(0,7fr) minmax(0,4fr);gap:clamp(2rem,5vw,5rem);align-items:center}
@C .sc-cd .sc-plate{aspect-ratio:5/6;max-height:26rem;justify-self:end;width:100%}
@C .sc-cd .clk{grid-column:1/-1;max-width:none;margin-top:.5rem}
@C .sc-when{margin-top:1.25rem;font:500 1.25rem/1.4 var(--font);color:var(--st-ink)}
@C .lede{max-width:32rem;color:var(--st-muted);font:400 1.1875rem/1.65 var(--font);font-style:normal}
@C .clk{width:100%;margin-top:1rem}
@C .when{order:2;margin-top:1rem;font:400 .9375rem var(--font);font-style:normal;color:var(--st-muted)}
@C .clock{--cd-cell:1.25rem;display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:1rem;max-width:46rem;padding:0;border:0}
@C .clock>div{padding:1.5rem 1.25rem;border-radius:20px;background:var(--st-plate1);text-align:left}
@C .clock>div:nth-child(2){background:var(--st-plate2)}
@C .clock>div:nth-child(3){background:var(--st-plate3)}
@C .clock>div:nth-child(4){background:var(--st-plate2)}
@C .clock>div+div::before{display:none}
@C .clock b{font:500 var(--cd-t-clock)/1 var(--font);letter-spacing:-.04em;color:var(--st-ink)}
@C .clock span{display:block;margin-top:.5rem;font:500 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-begin{display:none}
@C .cd-ch{width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:clamp(2.5rem,6vw,5rem) 0;gap:1.5rem clamp(2rem,6vw,5rem);border-top:1px solid var(--st-line);grid-template-columns:minmax(0,4fr) minmax(0,7fr)}
@C .cd-ch.first{border-top:1px solid var(--st-line)}
@C .cd-side .lbl{font:500 .875rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-side h2,@C h1.cd-t{font-size:clamp(1.875rem,3.4vw,2.75rem);letter-spacing:-.035em;line-height:1.08}
@C .sched .row{padding:1.25rem 0;border-bottom:1px solid var(--st-line)}
@C .rows{border-top:1px solid var(--st-line)}
@C .sched .t{font:500 .9375rem var(--font);letter-spacing:0;text-transform:none;font-variant-numeric:tabular-nums;color:var(--st-link)}
@C .sched .rt b{font:500 1.375rem/1.2 var(--font);letter-spacing:-.02em}
@C .sched .rt small{margin-top:.25rem;color:var(--st-muted);font-size:1rem;font-style:normal}
@C .sched .meta{font:500 .9375rem var(--font);letter-spacing:0;text-transform:none}
@C .btn.lg{min-height:3.25rem;padding:.9rem 1.875rem;font:500 1rem/1.1 var(--font)}
@C .fld .lbl{font:500 .875rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .inp{border:1px solid var(--st-line);border-radius:12px;background:var(--st-surface);padding-inline:1rem;color:var(--st-muted)}
@C .cd-choice{border:1px solid var(--st-line);background:none;border-radius:16px}
@C .cd-choice b{font:500 1.375rem/1.2 var(--font)}
@C .cd-choice[aria-pressed=true]{border-color:var(--st-action);background:var(--st-plate2)}
@C .cd-sign{align-items:flex-start;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:clamp(2.5rem,6vw,4rem) 0 2rem;border-top:1px solid var(--st-line);text-align:left}
@C .cd-sign svg{display:none}
@C .cd-sign b{font:500 clamp(1.875rem,3.6vw,3rem)/1.08 var(--font);font-style:normal;letter-spacing:-.035em}
@C .cd-sign span,@C .cd-foot{font:400 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-foot{width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:1.25rem 0 3rem;border-top:1px solid var(--st-line)}
@media(max-width:820px){
@C .sc-cd{grid-template-columns:minmax(0,1fr)}
@C .sc-cd .sc-plate{aspect-ratio:16/10;max-height:15rem;order:3}
@C .cd-ch{grid-template-columns:minmax(0,1fr);gap:1.25rem;padding:2rem 0 2.5rem}
@C .clock{grid-template-columns:repeat(2,minmax(0,1fr))}
@C .cd-elinks{margin-left:0}
}
`

const scContentCSS = `
@st .pl [fill^="url(#h"]{display:none}
@st .pl .mu{mix-blend-mode:normal}
@st .pl .xw{fill:var(--st-ink)}
@st .pl .wm{font-family:var(--font);font-weight:500;letter-spacing:-.03em;text-transform:none}
@st .pl .sx{font-family:var(--font);font-weight:500}
@st .pl[data-art=cv]{--q0:var(--st-plate2);--q1:var(--st-plate1);--q2:var(--st-plate3);--q3:var(--st-ink);--q4:var(--st-bg);--ql:var(--st-bg);--qd:var(--st-deep);--pp:var(--st-bg);--pt0:var(--st-plate1);--pt2:var(--st-plate3);--o0:var(--st-ink);--o1:var(--st-ink);--o2:var(--st-ink)}
@B .bh{display:block;padding:clamp(2.5rem,6vw,4.5rem) 0 1.5rem}
@B .sc-bh .sc-tag{margin-bottom:1rem}
@B .sc-bh h1{display:block;margin:0;font-family:var(--font)}
@B .sc-bh .lede{display:block;max-width:32rem;margin-top:1.5rem;color:var(--st-muted);font:400 1.1875rem/1.65 var(--font);letter-spacing:0}
@B .fr{gap:clamp(1.5rem,4vw,3.5rem);margin-top:1.5rem;padding:1rem;border-radius:28px;background:var(--st-plate1)}
@B .fr .pl{aspect-ratio:12/7;border-radius:20px}
@B .fr .ft{padding-top:0;border-top:0}
@B .fr h2{max-width:none;font-size:clamp(1.625rem,3vw,2.5rem);line-height:1.1;letter-spacing:-.035em}
@B .fr .deck{max-width:26rem;margin-top:.75rem;color:var(--st-ink);opacity:.82;font:400 1.125rem/1.6 var(--font)}
@B .mr{display:flex;align-items:center;gap:.5rem;margin-bottom:.5rem;color:var(--st-muted);font:500 .875rem var(--font);letter-spacing:0;text-transform:none}
@B .mr .more{display:none}
@B .sq{border-radius:50%;border-color:var(--st-line);background:var(--st-bg);color:var(--st-ink)}
@B .sq:hover{background:var(--st-ink);color:var(--st-bg)}
@B .cnt2{font:500 .9375rem var(--font);letter-spacing:0;color:var(--st-muted)}
@B .idx{margin-top:3.5rem}
@B .stat{padding:0 0 1rem;border-bottom:0;font:500 1.375rem var(--font);letter-spacing:-.02em;text-transform:none;color:var(--st-muted)}
@B .stat b{color:var(--st-ink);font-weight:500}
@B .tools{margin-top:0;padding:.75rem 0;border-top:0;border-bottom:1px solid var(--st-line);justify-content:flex-start}
@B .ctl{height:auto;padding:.4rem .9rem;border:0;border-radius:999px;background:none;color:var(--st-ink);font:500 .9375rem var(--font)}
@B .ctl.srch{width:auto;margin-left:auto;color:var(--st-muted)}
@B .cards{margin-top:1.5rem;gap:2.5rem 1.5rem}
@B .story{padding:0;border:0;background:none}
@B .story .pl,@B .cards .pl{border-radius:20px}
@B .story :is(h2,h3){max-width:none;margin-top:1rem;font:500 1.375rem/1.2 var(--font);letter-spacing:-.025em}
@B .story .deck{color:var(--st-muted);font:400 1rem/1.55 var(--font)}
@B .bf{margin:4rem 0 0;padding:1.5rem 0 0;border-top:1px solid var(--st-line);background:none;color:var(--st-muted);font:400 .9375rem var(--font)}
@B .bf>span{color:var(--st-ink);font:600 1.125rem var(--font);letter-spacing:-.02em}
@B .bf a:hover{color:var(--st-link)}
@st .app:has(.bp) .tb,@st .app:has(.ps) .tb,@st .app:has(.bl) .tb{position:relative;height:auto;padding:1.25rem var(--gutter);align-items:center;gap:.5rem 2rem;border-bottom:1px solid var(--st-line);background:transparent}
@st .app:has(.bp) .tb .brand span,@st .app:has(.ps) .tb .brand span{font:600 1.375rem/1 var(--font);letter-spacing:-.03em;text-transform:none}
@st .app:has(.bp) .tb nav a,@st .app:has(.ps) .tb nav a{height:auto;padding:.5rem .9rem;border:0;border-radius:999px;background:none;font:500 .9375rem/1.3 var(--font);color:var(--st-muted)}
@st .app:has(.bp) .tb nav a.on,@st .app:has(.ps) .tb nav a.on{background:var(--st-plate2);color:var(--st-ink)}
@st .app:has(.ps) .tb .brand{margin-right:0}
@st .app:has(.bp) .mn,@st .app:has(.ps) .mn,@st .app:has(.bl) .mn{padding:0 var(--gutter) 6rem}
@B{max-width:var(--wide)}
@B .ah{align-items:flex-start;padding-top:clamp(2.5rem,6vw,4rem);text-align:left}
@B .ah h1{max-width:none;font:500 clamp(2.25rem,5vw,4rem)/1.05 var(--font);letter-spacing:-.035em}
@B .ah .eyb{font:500 .875rem var(--font)}
@B .ar>.pl{max-width:none;aspect-ratio:16/7;border-radius:28px}
@B .bdy{grid-template-columns:minmax(0,3fr) minmax(0,34em) minmax(0,3fr);column-gap:clamp(1.5rem,5vw,4rem)}
@B .side{justify-self:start;grid-column:1;width:100%;max-width:12rem;font:400 .9375rem var(--font)}
@B .side>div{border-top:1px solid var(--st-line)}
@B .side dt{font-weight:500}
@B .copy,@B .thr{font-family:var(--font)}
@B .copy p{margin-top:1.25rem;font:400 1.125rem/1.7 var(--font);text-wrap:pretty}
@B .copy .note{font-style:normal;font-size:1.125rem;color:var(--st-ink);padding:1.25rem 1.5rem;border-radius:20px;background:var(--st-plate2)}
@B .copy h2{margin-top:2.5rem;margin-bottom:.75rem;font:500 clamp(1.5rem,3vw,2rem)/1.15 var(--font);letter-spacing:-.03em}
@B .fig .pl{border-radius:20px}
@B .fig figcaption{font:400 .9375rem var(--font);color:var(--st-muted)}
@B .toc{height:3rem;margin:0 0 2rem;padding-inline:0;border-color:var(--st-line);font:500 .9375rem var(--font)}
@B .thread h2{font:500 1.5rem var(--font)}
@st .app .ps{max-width:var(--wide);margin-inline:auto}
@P .pfh{display:grid}
@P.cs .pfh{padding-top:clamp(2.5rem,5vw,4rem)}
@P h1.display{max-width:none;font-size:clamp(2.5rem,5.6vw,4.75rem);line-height:1.04;letter-spacing:-.035em}
@P .pfd{margin-top:1.5rem}
@P .cnt{max-width:32rem;color:var(--st-muted);font:400 1.1875rem/1.65 var(--font)}
@P.cs .dsc .cnt{color:var(--st-ink)}
@P.cs .hero-plate .pl{border-radius:28px}
@P .pair .pl{border-radius:20px}
@P .sc-copy .btn{margin-top:1.75rem}
@P .work{gap:3rem 1.5rem;margin-top:1rem;align-items:start}
@P .tile .pl{aspect-ratio:4/3;border-radius:20px;border:0}
@P .tile h2{margin-top:1rem;font:500 1.375rem/1.2 var(--font);letter-spacing:-.025em}
@P .tile p{max-width:none;margin-top:.35rem;color:var(--st-muted);font-size:1rem;line-height:1.55}
@P .tile .stamp{margin-top:.5rem;font:500 .875rem var(--font);color:var(--st-muted)}
@P .pff{margin:4rem 0 0;padding:1.5rem 0 3rem;background:none;color:var(--st-muted);border-top:1px solid var(--st-line)}
@P .pff .fw{display:none}
@P .pff .fl{margin-top:0;font:400 .9375rem var(--font)}
@P .pff a,@P .pff .fl span{color:var(--st-muted)}
@P .pff a:hover{color:var(--st-link)}
@P .wd{display:none}
@P .facts>div{border-bottom:1px solid var(--st-line)}
@P .facts dt{font:500 .875rem var(--font);color:var(--st-muted)}
@P .facts dd{font:500 1.375rem/1.2 var(--font);letter-spacing:-.02em}
@P .tags li{border-radius:999px;background:var(--st-plate2);box-shadow:none;font-family:var(--font)}
@media(max-width:820px){
@B .bdy{display:flex;flex-direction:column;gap:1.5rem}
@B .side{max-width:34em}
@B .fr .pl{aspect-ratio:4/3}
}
`

const scGameCSS = `
@st .ph.sc-ph{padding:clamp(2rem,5vw,3.5rem) 0 1.5rem}
@st .sc-ph .sub{max-width:30rem;margin:1.25rem 0 0;color:var(--st-muted);font:400 1.1875rem/1.65 var(--font)}
@st .gm{gap:clamp(1.5rem,4vw,3rem)}
@st .cell{border-radius:18px;background:var(--st-plate1);box-shadow:none}
@st .cell:nth-child(3n+2){background:var(--st-plate2)}
@st .cell:nth-child(3n+3){background:var(--st-plate3)}
@st .cell.lit{background:var(--st-action)}
@st .hud{border-top:1px solid var(--st-line)}
@st .hud .row{border-bottom:1px solid var(--st-line)}
@st .lbl.lbl{font:500 .9375rem var(--font)}
@st .hud .big{font:500 2.5rem/1 var(--font);letter-spacing:-.04em;font-variant-numeric:lining-nums tabular-nums}
@st .num{font-family:var(--font)}
@st .rank{font:500 .9375rem var(--font)}
@st .bar,@st .ctl .bar{height:.5rem;border-radius:999px;background:var(--st-plate2)}
@st .bar i{border-radius:999px;background:var(--st-action)}
@st .rows,@st .ctl .rows{border-top-color:var(--st-line)}
@st .row{border-bottom-color:var(--st-line)}
@st .row .rt b{font:500 1.25rem/1.2 var(--font);letter-spacing:-.02em}
@st .gcab{border-radius:24px;box-shadow:none;border:0;background:var(--st-plate2)}
@st .gcard{border-radius:18px;box-shadow:none;background:var(--st-plate1)}
@st .gbar{border-radius:999px;box-shadow:none;background:var(--st-line)}
@st .gbar i{background:var(--st-action)}
`
