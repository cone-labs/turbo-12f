package ui

import (
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Wabi-sabi (Yamanaka, a Kyoto ryokan page): washi paper with fibres, light serif at the size of a banner, ink-wash ridges that fade into
// mist, one season colour (the sun, the seal, the link) and nothing else loud, hairlines where other styles draw boxes, room that is
// meant to be felt (sections breathe at 12 to 20vh), and a line of type set vertically along the edge when the person has given words
// for it. The brush circle (enso) is drawn here from three arcs. No Japanese is invented: the vertical line and the seal carry the
// project's own words. Recipe: design/mock-references/art-styles.md section 5 (quiet and luxe); reference: fable-25.netlify.app/yamanaka.
func init() {
	registerStyle(artStyle{
		ID:     "wabi-sabi",
		Tokens: wabiTokens,
		CSS:    wabiCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   (*mockCtx).wabiLandingHero,
			"shop":      (*mockCtx).wabiShopHero,
			"countdown": (*mockCtx).wabiCountdownHero,
			"blog":      (*mockCtx).wabiBlogHero,
			"portfolio": (*mockCtx).wabiPortfolioHero,
			"game":      (*mockCtx).wabiGameHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "not the style's: the shop's calm flavour and the blog's paper flavour draw their own chrome (pager, filter chevrons, newsletter go-arrow) that the house look draws as other flavours; no hero, button or link of this style adds an arrow",
			slopTilt:   "not the style's: the shop's product drawings and the blog's and portfolio's plate art carry rotated shapes in the template's own inline SVG; the style's CSS rotates nothing",
		},
	})
}

// ---------- tokens ----------

// wabiTokens: washi is the project's page, ink its text, and the season colour its primary pulled until it reads as text on the paper (a
// project with no colour in its primary gets the rust of the recipe). Three washes are the paper moved toward the ink; the seal and the
// sun are the season colour itself.
func wabiTokens(th rolecontext.MockTheme) styleTokens {
	t := baseTokens(th)
	t.Bg, t.Surface = th.Background, th.Surface
	if rolecontext.Contrast(t.Surface, t.Bg) < 1.03 {
		t.Surface = mix(t.Bg, "#ffffff", .45)
	}
	t.Ink = holdOn(th.Text, 8, t.Bg, t.Surface)
	washes := []string{mix(t.Bg, t.Ink, .07), mix(t.Bg, t.Ink, .14), mix(t.Bg, t.Ink, .2)}
	t.Muted = holdOn(th.Muted, 5.6, append([]string{t.Bg, t.Surface}, washes...)...)
	t.Line = mix(t.Bg, t.Ink, .26)
	season := th.Primary
	if _, s, _ := hslOf(season); s < .2 {
		season = "#9a5a3c"
	}
	season = holdOn(season, 5.4, append([]string{t.Bg, t.Surface}, washes...)...)
	t.Action, t.A1, t.A2, t.A3 = season, season, t.Ink, holdOn(th.Accent, styleTextRatio, t.Bg, t.Surface)
	t.Link = season
	t.Extra = map[string]string{
		"wash1": mix(t.Bg, t.Ink, .07),
		"wash2": mix(t.Bg, t.Ink, .14),
		"wash3": mix(t.Bg, t.Ink, .26),
		"fibre": mix(t.Bg, t.Ink, .3),
	}
	return t.finish()
}

// ---------- the brush ----------

func wabiSmooth(pts [][2]float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, "M%.1f %.1f", pts[0][0], pts[0][1])
	for i := 1; i < len(pts)-1; i++ {
		mx, my := (pts[i][0]+pts[i+1][0])/2, (pts[i][1]+pts[i+1][1])/2
		fmt.Fprintf(&b, "Q%.1f %.1f %.1f %.1f", pts[i][0], pts[i][1], mx, my)
	}
	last := pts[len(pts)-1]
	fmt.Fprintf(&b, "L%.1f %.1f", last[0], last[1])
	return b.String()
}

// wabiRidge is a far ridge of hills as a closed shape that fills down to the bottom of the sheet: peaks come from the seed and are
// averaged with their neighbours so the line is soft.
func wabiRidge(seed uint32, label string, base, amp float64, w, h float64) string {
	const n = 9
	raw := make([]float64, n+2)
	for i := range raw {
		raw[i] = seedFloat(seed, fmt.Sprintf("%s%d", label, i), 0, 1)
	}
	pts := [][2]float64{{-20, base}}
	for i := 1; i <= n; i++ {
		v := (raw[i-1] + 2*raw[i] + raw[i+1]) / 4
		pts = append(pts, [2]float64{w * float64(i-1) / float64(n-1), base - amp*v})
	}
	pts = append(pts, [2]float64{w + 20, base - amp*raw[n]*.5})
	return wabiSmooth(pts) + fmt.Sprintf("L%.1f %.1fL-20 %.1fZ", w+20, h, h)
}

// wabiArc is an arc of a circle from one angle to another, in degrees from twelve o'clock, going clockwise.
func wabiArc(cx, cy, r, from, to float64) string {
	pt := func(a float64) (float64, float64) {
		rad := (a - 90) * math.Pi / 180
		return cx + r*math.Cos(rad), cy + r*math.Sin(rad)
	}
	x1, y1 := pt(from)
	x2, y2 := pt(to)
	large := 0
	if to-from > 180 {
		large = 1
	}
	return fmt.Sprintf("M%.1f %.1fA%.1f %.1f 0 %d 1 %.1f %.1f", x1, y1, r, r, large, x2, y2)
}

// wabiEnso is a brush circle: a wide stroke that stops short of closing and two thinner, drier ones that start and end elsewhere.
func (c *mockCtx) wabiEnso() string {
	seed := brandSeed(c.spec.Brand)
	start := 330 + seedFloat(seed, "enso", 0, 60)
	return `<svg class="ws-enso" viewBox="0 0 240 240" aria-hidden="true" focusable="false">` +
		`<path class="a" d="` + wabiArc(120, 120, 92, start, start+322) + `"/>` +
		`<path class="b" d="` + wabiArc(120, 120, 95, start+14, start+292) + `"/>` +
		`<path class="c" d="` + wabiArc(120, 120, 89, start-6, start+250) + `"/></svg>`
}

// wabiWash is a landscape in four washes of ink under a sun: far ridges soft, near ones dark and sharp, a band of mist across the
// middle. Nothing in it names a place.
func (c *mockCtx) wabiWash(class string) string {
	seed := brandSeed(c.spec.Brand)
	var b strings.Builder
	strip := class != ""
	box := "0 0 800 560"
	if strip {
		box = "0 250 800 310"
	}
	fmt.Fprintf(&b, `<svg class="ws-wash %s" viewBox="%s" preserveAspectRatio="xMaxYMax slice" aria-hidden="true" focusable="false">`, class, box)
	b.WriteString(`<defs><filter id="ws-soft" x="-5%" y="-5%" width="110%" height="110%"><feGaussianBlur stdDeviation="3"/></filter><filter id="ws-soft2" x="-5%" y="-5%" width="110%" height="110%"><feGaussianBlur stdDeviation="1.2"/></filter>` +
		`<linearGradient id="ws-mist" x1="0" y1="0" x2="0" y2="1"><stop offset="0" style="stop-color:var(--st-bg);stop-opacity:0"/><stop offset=".5" style="stop-color:var(--st-bg);stop-opacity:.85"/><stop offset="1" style="stop-color:var(--st-bg);stop-opacity:0"/></linearGradient>` +
		`<linearGradient id="ws-fade" x1="0" y1="0" x2="0" y2="1"><stop offset="0" style="stop-color:var(--st-bg);stop-opacity:0"/><stop offset=".85" style="stop-color:var(--st-bg);stop-opacity:1"/></linearGradient></defs>`)
	sx := 470 + seedFloat(seed, "sun", -60, 90)
	if !strip {
		fmt.Fprintf(&b, `<circle class="sun" cx="%.0f" cy="250" r="58"/>`, sx)
	}
	fmt.Fprintf(&b, `<path class="r1" filter="url(#ws-soft)" d="%s"/>`, wabiRidge(seed, "r1", 300, 120, 800, 560))
	fmt.Fprintf(&b, `<path class="r2" filter="url(#ws-soft2)" d="%s"/>`, wabiRidge(seed, "r2", 370, 130, 800, 560))
	b.WriteString(`<rect x="0" y="300" width="800" height="90" fill="url(#ws-mist)"/>`)
	fmt.Fprintf(&b, `<path class="r3" d="%s"/>`, wabiRidge(seed, "r3", 440, 110, 800, 560))
	b.WriteString(`<rect x="0" y="400" width="800" height="70" fill="url(#ws-mist)" opacity=".7"/>`)
	fmt.Fprintf(&b, `<path class="r4" d="%s"/>`, wabiRidge(seed, "r4", 520, 70, 800, 560))
	b.WriteString(`<rect x="0" y="470" width="800" height="90" fill="url(#ws-fade)"/></svg>`)
	return b.String()
}

// wabiSeal is the red square: the first letters of the brand's words, never more than two.
func (c *mockCtx) wabiSeal() string {
	var letters []rune
	for _, w := range strings.Fields(c.spec.Brand) {
		if r, _ := utf8.DecodeRuneInString(w); unicode.IsLetter(r) && len(letters) < 2 {
			letters = append(letters, unicode.ToUpper(r))
		}
	}
	if len(letters) == 0 {
		return ""
	}
	return `<span class="ws-seal" aria-hidden="true">` + esc(string(letters)) + `</span>`
}

// ---------- the headline ----------

// wabiLines splits a headline into one to three lines of near-equal length without cutting a word: one word or a short phrase stays on a
// line, a sentence takes two, a long one three.
func wabiLines(text string) []string {
	words := strings.Fields(text)
	n := utf8.RuneCountInString(strings.Join(words, " "))
	lines := 3
	switch {
	case len(words) <= 2 || n <= 14:
		lines = 1
	case len(words) == 3 || n <= 26:
		lines = 2
	}
	lines = min(lines, len(words))
	if lines <= 1 {
		return []string{strings.Join(words, " ")}
	}
	var out []string
	var cur []string
	curLen := 0
	for i, w := range words {
		left := len(words) - i
		need := lines - len(out) - 1
		if len(cur) > 0 && (curLen >= n/lines || left <= need) && len(out) < lines-1 {
			out = append(out, strings.Join(cur, " "))
			cur, curLen = nil, 0
		}
		cur = append(cur, w)
		curLen += utf8.RuneCountInString(w) + 1
	}
	return append(out, strings.Join(cur, " "))
}

// wabiHeadline sets the h1 in the light serif, one block per line from wabiLines. When there are three lines the middle one is stepped in
// and set in the muted ink, as the recipe's headline is. The size steps down with the length.
func wabiHeadline(class, text string) string {
	lines := wabiLines(text)
	if len(lines) == 0 || lines[0] == "" {
		return `<h1 class="` + class + `"></h1>`
	}
	scale := 1.0
	switch n := utf8.RuneCountInString(text); {
	case n > 70:
		scale = .55
	case n > 48:
		scale = .68
	case n > 32:
		scale = .82
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<h1 class="%s" style="--ws-k:%g">`, class, scale)
	for i, l := range lines {
		cls := "l"
		if len(lines) == 3 && i == 1 {
			cls = "l ws-m"
		}
		fmt.Fprintf(&b, `<span class="%s">%s</span>`, cls, esc(l))
	}
	b.WriteString(`</h1>`)
	return b.String()
}

// ---------- heroes ----------

func wabiVert(text string) string {
	if text == "" {
		return ""
	}
	return `<p class="ws-vert">` + esc(text) + `</p>`
}

func (c *mockCtx) wabiLandingHero() string {
	s := c.scr
	vert := s.Eyebrow
	if vert == "" {
		vert = c.spec.Brand
	}
	return `<header class="ws-hero" data-k="hero">` + c.wabiWash("") + `<div class="ws-copy">` + wabiHeadline("ws-h1", s.Headline) +
		pText(s.Tagline, "lede") + `<div class="ws-act">` + c.ctaButton("lg") + `</div></div>` + wabiVert(vert) + c.wabiSeal() + `<span class="ws-line" aria-hidden="true"></span></header>`
}

func (c *mockCtx) wabiShopHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="sp ws-shead" data-k="header"><div class="ws-copy">` + wabiHeadline("ws-h1 ws-h1s", s.Headline) + pText(s.Tagline, "sub"))
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(`<div class="ws-act">` + c.screenLink("link", cart, esc(s.Cta)) + `</div>`)
		} else {
			fmt.Fprintf(&b, `<div class="ws-act"><span class="link">%s</span></div>`, esc(s.Cta))
		}
	}
	b.WriteString(`</div>` + c.wabiWash("ws-strip") + `</header>`)
	return b.String()
}

func (c *mockCtx) wabiCountdownHero() string {
	s := c.scr
	t := c.countdownTarget()
	h1 := wabiHeadline("ws-h1", s.Headline)
	if a, b, ok := splitNames(s.Headline); ok {
		h1 = wabiHeadline("ws-h1", a+" & "+b)
	}
	when := t.Format("2 January 2006")
	if place(s.Tagline) {
		when += " · " + s.Tagline
	}
	var b strings.Builder
	b.WriteString(`<header class="cd-mast ws-cd" data-k="hero"><div class="ws-copy">` + h1 + `<p class="ws-when">` + esc(when) + `</p>`)
	if s.Tagline != "" && !place(s.Tagline) {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(`</div><div class="ws-ring">` + c.wabiEnso() + c.wabiSeal() + `</div>` + wabiVert(s.Eyebrow) + c.cdClock(c.cdLook(), t) + `</header>`)
	return b.String()
}

func (c *mockCtx) wabiBlogHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="bh ws-bh" data-k="header">` + wabiHeadline("ws-h1 ws-h1m", s.Headline) + pText(s.Tagline, "lede"))
	if len(s.Items) < 3 && s.Cta != "" {
		fmt.Fprintf(&b, `<div class="acts-row"><button type="button" class="btn ghost chip">%s</button></div>`, esc(s.Cta))
	}
	b.WriteString(wabiVert(s.Eyebrow) + `</header>`)
	return b.String()
}

func (c *mockCtx) wabiPortfolioHero() string {
	s := c.scr
	return `<header class="pfh ws-hero ws-phero" data-k="header">` + c.wabiWash("") + `<div class="ws-copy">` + wabiHeadline("ws-h1", s.Headline) + pText(s.Tagline, "lede") + ghostIf(s.Cta) + `</div>` + wabiVert(s.Eyebrow) + `</header>`
}

func (c *mockCtx) wabiGameHero() string {
	s := c.scr
	return `<header class="ph ws-ph" data-k="header"><div class="ws-copy">` + wabiHeadline("ws-h1 ws-h1m", s.Headline) + pText(s.Tagline, "sub") + `</div>` + wabiVert(s.Eyebrow) + `</header>`
}

// ---------- the stylesheet ----------

func wabiCSS(c *mockCtx) string {
	k := 1
	if n := len(c.scr.Items); n > 1 {
		k = min(3, n-1)
	}
	t := c.tok
	css := wabiBaseCSS + wabiLandingCSS + wabiShopCSS + wabiCountdownCSS + wabiContentCSS + wabiGameCSS
	return strings.NewReplacer(
		"@FIBRE", grainLayer("@st::after", .04, 3, .09, t.Extra["fibre"], "multiply"),
		"@PAPER", grainLayer("@st::before", .9, 2, .05, t.Ink, "multiply"),
		"@SERIF", fontStacks["serif"], "@SANS", fontStacks["sans"],
		"@L", "@st .app[data-fl]", "@S", "@st .shop[data-flavour]", "@C", "@st .cd[data-look]", "@B", "@st .app .bp", "@P", "@st .app .ps", "@K", fmt.Sprint(k),
	).Replace(css) + c.wabiPlateInks()
}

func (c *mockCtx) wabiPlateInks() string {
	var b strings.Builder
	b.WriteString(`@st .blog svg,@st .pf svg{`)
	for i, g := range []string{"wash1", "wash2", "wash1", "wash2", "wash1", "wash2", "wash1", "wash2", "wash1"} {
		fmt.Fprintf(&b, "--gr%d:var(--st-%s);", i, g)
	}
	for i, s := range []string{"var(--st-ink)", "var(--st-wash3)", "var(--st-a1)", "var(--st-wash3)", "var(--st-ink)", "var(--st-wash3)", "var(--st-a1)", "var(--st-wash3)", "var(--st-ink)", "var(--st-a1)", "var(--st-bg)"} {
		fmt.Fprintf(&b, "--sh%d:%s;", i, s)
	}
	b.WriteString(`}`)
	return b.String()
}

const wabiBaseCSS = `
@st{--font:@SERIF;--ws-sans:@SANS;--r:0px;--r-sm:2px;--wide:76rem;--gutter:clamp(1.25rem,5vw,4rem)}
@FIBRE
@PAPER
@st .app,@st .app[data-fl],@st .shop[data-flavour]{--r:0px;--r-sm:2px;background:transparent}
@st ::selection{background:var(--st-wash2);color:var(--st-ink)}
@st a:focus-visible,@st button:focus-visible,@st summary:focus-visible{outline:1px solid var(--st-ink);outline-offset:5px;border-radius:0}
@st h1,@st h2,@st h3{font-family:var(--font);font-weight:300}
@st .eyb,@st .lbl,@st .lp-tag{font:400 .875rem/1.5 var(--font);letter-spacing:.04em;text-transform:none;color:var(--st-muted)}
@st .lp-tag{padding:0;background:none}
@st .btn,@st .lpb{min-height:3rem;height:auto;padding:.85rem 2rem;border:0;border-radius:0;background:transparent;color:var(--st-ink);font:400 .8125rem/1 var(--font);letter-spacing:.22em;text-transform:uppercase;box-shadow:inset 0 0 0 1px var(--st-ink);filter:none}
@st .btn:hover,@st .lpb:hover{filter:none;background:var(--st-action);color:var(--st-on-action);box-shadow:inset 0 0 0 1px var(--st-action)}
@st .btn.ghost{background:transparent;color:var(--st-ink);box-shadow:inset 0 0 0 1px var(--st-line)}
@st .btn.ghost:hover{background:transparent;color:var(--st-link);box-shadow:inset 0 0 0 1px var(--st-link)}
@st .btn.lg{min-height:3.25rem;padding:.95rem 2.25rem;font-size:.8125rem}
@st .link{color:var(--st-link);font:400 1rem var(--font);letter-spacing:.04em;text-decoration:underline;text-decoration-thickness:1px;text-underline-offset:.4em}
@st .tb{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 2rem;height:auto;min-height:0;padding:1.75rem var(--gutter);overflow:visible;mask:none;animation:none;border-bottom:0;background:transparent}
@st .tb .brand i{display:none}
@st .tb .brand span{white-space:normal;font:300 1.375rem/1 var(--font);letter-spacing:.12em;color:var(--st-ink)}
@st .tb nav{margin-left:auto;gap:2rem;flex-wrap:wrap}
@st .tb nav a{height:auto;padding:.25rem 0;color:var(--st-muted);font:400 .75rem/1.3 var(--font);letter-spacing:.24em;text-transform:uppercase}
@st .tb nav a:hover,@st .tb nav a.on{color:var(--st-ink)}
@st .tb nav a.on::after{left:0;right:0;bottom:-4px;height:1px;background:var(--st-link)}
@st .tbr{margin-left:0}
@st .mn{padding:0 var(--gutter) 6rem}
@st .page{max-width:var(--wide)}
@st .ws-h1{max-width:none;font-size:calc(clamp(2.75rem,.5rem + 7.2vw,7rem)*var(--ws-k,1));font-weight:300;line-height:1;letter-spacing:-.03em;text-wrap:balance;overflow-wrap:anywhere}
@st .ws-h1 .l{display:block}
@st .ws-h1 .ws-m{padding-left:clamp(1rem,5vw,4.5rem);color:var(--st-muted)}
@st .ws-h1m{font-size:calc(clamp(2.5rem,.8rem + 5vw,5rem)*var(--ws-k,1))}
@st .ws-h1s{font-size:calc(clamp(2.5rem,.8rem + 4.8vw,4.75rem)*var(--ws-k,1))}
@st .ws-hero{position:relative;isolation:isolate;display:flex;align-items:center;min-height:min(42rem,calc(100svh - 6.5rem));padding:clamp(3rem,10vh,8rem) 0 clamp(3rem,10vh,7rem)}
@st .ws-copy{position:relative;z-index:1;min-width:0;max-width:44rem}
@st .ws-copy .lede{max-width:28rem;margin-top:2.25rem;color:var(--st-muted);font:300 1.1875rem/1.75 var(--font)}
@st .ws-act{margin-top:2.5rem}
@st .ws-wash{max-width:none;position:absolute;z-index:-1;top:0;right:calc(-1*var(--gutter));bottom:0;width:min(82rem,100%);height:100%;-webkit-mask-image:linear-gradient(to right,transparent 18%,#000 58%);mask-image:linear-gradient(to right,transparent 18%,#000 58%)}
@st .ws-wash .sun{fill:var(--st-a1);opacity:.9}
@st .ws-wash .r1{fill:var(--st-ink);opacity:.09}
@st .ws-wash .r2{fill:var(--st-ink);opacity:.17}
@st .ws-wash .r3{fill:var(--st-ink);opacity:.3}
@st .ws-wash .r4{fill:var(--st-ink);opacity:.62}
@st .ws-vert{position:absolute;top:clamp(2.5rem,8vh,5rem);right:0;margin:0;writing-mode:vertical-rl;letter-spacing:.5em;font:300 .9375rem/1 var(--font);color:var(--st-muted);max-height:70%;overflow:hidden;white-space:nowrap;padding:.9rem .35rem;background:color-mix(in oklab,var(--st-bg) 88%,transparent)}
@st .ws-seal{position:absolute;right:clamp(1rem,6vw,5rem);bottom:clamp(2rem,9vh,5rem);display:grid;place-items:center;width:2.5rem;height:2.5rem;border-radius:3px;background:var(--st-a1);color:var(--st-on-a1);font:400 .8125rem/1 var(--font);letter-spacing:.08em}
@st .ws-line{position:absolute;left:0;bottom:0;width:1px;height:3.5rem;background:var(--st-ink);opacity:.5}
@st .ws-enso{width:100%;height:auto;overflow:visible}
@st .ws-enso path{fill:none;stroke:var(--st-ink);stroke-linecap:round}
@st .ws-enso .a{stroke-width:15;opacity:.88}
@st .ws-enso .b{stroke-width:6;opacity:.45}
@st .ws-enso .c{stroke-width:3;opacity:.4}
@media(prefers-reduced-motion:no-preference){
@st .ws-wash .sun{animation:ws-rise 2.4s cubic-bezier(.2,.7,.2,1) both}
}
@keyframes ws-rise{from{transform:translateY(1.5rem);opacity:0}to{transform:none;opacity:.9}}
@media(max-width:820px){
@st .ws-hero{min-height:0;padding:3rem 0 4rem}
@st .ws-hero{padding-bottom:16.5rem}
@st .ws-wash{top:auto;left:50%;right:auto;width:100vw;margin-left:-50vw;height:16rem;-webkit-mask-image:linear-gradient(to bottom,transparent,#000 40%);mask-image:linear-gradient(to bottom,transparent,#000 40%)}
@st .ws-vert{display:none}
@st .ws-seal{right:0;bottom:1.5rem}
@st .tb nav{margin-left:0;gap:1.25rem}
}
`

const wabiLandingCSS = `
@L .lp-tb{padding:1.75rem var(--gutter)}
@L .lp-tb nav{margin:0 0 0 auto;flex:0 1 auto}
@L .lp-tb .tbr{display:none}
@L .lp-mn{padding:0 var(--gutter)}
@L .lp{gap:0;max-width:var(--wide)}
@L .lp>*+*{margin-top:0}
@L .lp-head{padding:clamp(4rem,12vh,9rem) 0 3rem;gap:1.5rem}
@L .lp-head h1{max-width:14ch;font-size:clamp(2.5rem,6.5vw,5.5rem);line-height:1;letter-spacing:-.03em;text-wrap:balance}
@L .lp-head .lede{max-width:30rem;color:var(--st-muted);font:300 1.1875rem/1.75 var(--font)}
@L .points{display:block;margin-top:clamp(2rem,8vh,6rem);border-top:1px solid var(--st-line)}
@L .pt{display:grid;grid-template-columns:minmax(4rem,1fr) minmax(0,5fr) minmax(0,6fr);column-gap:clamp(1.5rem,4vw,4rem);align-items:baseline;min-height:0;padding:clamp(2rem,5vh,3.5rem) 0;border-radius:0;background:none;border-bottom:1px solid var(--st-line)}
@L .pt .idx{display:block;margin:0;font:300 .9375rem var(--font);letter-spacing:.2em;color:var(--st-link)}
@L .pt h3{font-size:clamp(1.5rem,2.6vw,2.25rem);line-height:1.15;letter-spacing:-.015em}
@L .pt p{margin:0;max-width:30rem;color:var(--st-muted);font:300 1.125rem/1.75 var(--font)}
@L .plans{display:block;margin-top:2rem;border-top:1px solid var(--st-line)}
@L .plan{display:grid;grid-template-columns:minmax(0,3fr) minmax(0,4fr) minmax(7rem,2fr) auto;column-gap:2rem;align-items:baseline;min-height:0;padding:2rem 0;border-radius:0;background:none;border-bottom:1px solid var(--st-line)}
@L .plan h3{font-size:1.875rem;letter-spacing:-.02em}
@L .plan p{margin:0;color:var(--st-muted);font:300 1.0625rem/1.65 var(--font)}
@L .plan .price{text-align:right;font:300 1.875rem/1.1 var(--font);letter-spacing:-.02em}
@L .plan .per{color:var(--st-muted);font:400 .8125rem var(--font)}
@L .plan .btn.ghost{align-self:center}
@L .lp-fw{padding:0 var(--gutter)}
@L .lp-end{display:block;margin-top:clamp(5rem,16vh,10rem);padding-top:clamp(3rem,9vh,6rem);border-top:1px solid var(--st-line)}
@L .lp-el,@L .lp-er{display:block}
@L .lp-big{display:block;padding:0;background:none;border:0}
@L .lp-big h2{max-width:44rem;font-size:clamp(2rem,4.8vw,4rem);line-height:1.08;letter-spacing:-.025em}
@L .lp-cta{display:block;margin-top:2.5rem;padding:0;background:none;color:var(--st-ink)}
@L .lp-cta .lpb{min-height:3.25rem;padding:.95rem 2.25rem;background:transparent;color:var(--st-ink);font-size:.8125rem;letter-spacing:.22em}
@L .lp-cta .lpb:hover{background:var(--st-action);color:var(--st-on-action)}
@L .lp-cta .lpb::after,@L .lp-cta .ic{display:none}
@L .lp-art{display:none}
@L .lp-links,@L .lp-foot>.lp-links{display:flex;flex-direction:row;flex-wrap:wrap;align-items:baseline;justify-content:space-between;gap:1rem 2rem;margin-top:clamp(4rem,10vh,7rem);padding:1.5rem 0 0;border-top:1px solid var(--st-line);background:none;color:var(--st-muted)}
@L .lp-foot>.lp-links{margin-top:0}
@L .lp-links .brand i{display:none}
@L .lp-links .brand span{font:300 1.125rem var(--font);letter-spacing:.12em;color:var(--st-ink)}
@L .lp-foot nav a{color:var(--st-muted);font:400 .75rem var(--font);letter-spacing:.24em;text-transform:uppercase}
@L .lp-foot nav a.on{color:var(--st-ink)}
@L .lp-fine{margin:0;padding:.75rem 0 4rem;color:var(--st-muted);font:300 .875rem var(--font);letter-spacing:.04em}
@media(max-width:820px){
@L .pt{grid-template-columns:minmax(0,1fr);row-gap:.75rem;padding:1.75rem 0}
@L .plan{grid-template-columns:minmax(0,1fr) auto;row-gap:.5rem}
@L .plan h3{grid-column:1}
@L .plan .price{grid-column:2;grid-row:1}
@L .plan p{grid-column:1/-1}
@L .plan .btn.ghost{grid-column:1/-1;justify-self:start;margin-top:.75rem}
}
`

const wabiShopCSS = `
@S .ann{min-height:0;padding:.625rem var(--gutter);background:none;color:var(--st-muted);font:300 .875rem var(--font);letter-spacing:.06em;border-bottom:1px solid var(--st-line)}
@S .sh{display:grid;grid-template-columns:auto minmax(0,1fr) auto auto;grid-template-areas:"wm nav srch tools";align-items:center;column-gap:2rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);min-height:0;margin:0 auto;padding:1.75rem 0;background:transparent}
@S .wm{justify-self:start;padding:0;font:300 1.375rem/1 var(--font);letter-spacing:.12em;color:var(--st-ink)}
@S .sh nav{justify-self:end;max-width:100%;padding:0;gap:2rem;mask:none;animation:none;overflow:visible}
@S .sh nav a{padding:.25rem 0;font:400 .75rem/1.3 var(--font);letter-spacing:.24em;text-transform:uppercase;color:var(--st-muted)}
@S .sh nav a[aria-current]{color:var(--st-ink);box-shadow:0 1px 0 var(--st-link)}
@S .srch{color:var(--st-muted)}
@S .tools{font:400 .75rem var(--font);letter-spacing:.2em}
@S .bag b{background:var(--st-a1);color:var(--st-on-a1);font-family:var(--font)}
@S .mn.pg-shelf,@S .mn.pg-product,@S .mn.pg-cart{padding:0}
@S .sx{width:calc(100% - 2*var(--gutter));max-width:var(--wide)}
@S .sp{position:relative;isolation:isolate;display:block;padding:clamp(3rem,9vh,6rem) 0 2rem}
@S .sp .sub{max-width:28rem;margin:1.75rem 0 0;color:var(--st-muted);font:300 1.1875rem/1.75 var(--font)}
@S .sp:not(.ws-shead) h1{font-size:clamp(2.5rem,5vw,4rem);letter-spacing:-.03em;line-height:1}
@S .ws-strip{position:absolute;z-index:-1;right:0;top:0;width:min(46rem,64%);height:100%;-webkit-mask-image:linear-gradient(to right,transparent,#000 50%);mask-image:linear-gradient(to right,transparent,#000 50%)}
@S .tbar{min-height:3rem;margin:0;border:0;border-top:1px solid var(--st-line);border-bottom:1px solid var(--st-line);font:400 .875rem var(--font);letter-spacing:.04em}
@S .tf{color:var(--st-ink)}
@S .cnt,@S .lb{color:var(--st-muted)}
@S .shelf{--rg:3rem;gap:clamp(3rem,7vh,5rem) clamp(2rem,4vw,4rem);padding-top:3rem}
@S .product{padding:0;border:0;border-radius:0;background:none;overflow:visible}
@S .plate.pa{aspect-ratio:4/5;border-radius:0}
@S .product>h3{margin:1.5rem 0 0;font:300 1.625rem/1.15 var(--font);letter-spacing:-.015em}
@S .product>.t{margin:.5rem 0 0;color:var(--st-muted);font:300 1.0625rem/1.65 var(--font)}
@S .product>.cost{margin:1rem 0 0;font:300 1.0625rem var(--font);letter-spacing:.04em}
@S .product>footer{margin:1rem 0 0}
@S .product>footer .btn{width:auto;min-height:0;padding:0 0 .35rem;background:none;box-shadow:inset 0 -1px 0 var(--st-ink);font:400 .75rem var(--font);letter-spacing:.22em}
@S .product>footer .btn:hover{background:none;color:var(--st-link);box-shadow:inset 0 -1px 0 var(--st-link)}
@S .price{font-family:var(--font);font-weight:300}
@S .badge{top:1rem;left:1rem;bottom:auto;padding:.2rem .6rem;border-radius:2px;background:var(--st-a1);color:var(--st-on-a1);font:400 .75rem var(--font);letter-spacing:.14em}
@S .plate.pa svg{inset:8%;width:84%;height:84%;filter:url(#st-duotone);mix-blend-mode:multiply}
@S .plate.pa{background:radial-gradient(ellipse at 50% 64%,var(--st-wash2),var(--st-wash1) 72%)}
@S .product:nth-child(3n+2)>.plate{background:radial-gradient(ellipse at 50% 64%,var(--st-wash3),var(--st-wash2) 74%)}
@S .product:nth-child(3n+3)>.plate{background:radial-gradient(ellipse at 50% 64%,var(--st-wash2),var(--st-wash1) 72%)}
@S .product:nth-child(3n+2){margin-top:3rem}
@S .pdx{gap:clamp(2rem,6vw,5rem);padding-top:3rem;max-width:var(--wide)}
@S .gal .plate{background:var(--st-wash1);border-radius:0}
@S .gal .plate:not(.main){background:var(--st-wash2);box-shadow:none}
@S .gal .main{aspect-ratio:4/5}
@S .info .eyb{font:400 .875rem var(--font);letter-spacing:.04em}
@S .info h1{font-size:clamp(2.5rem,5vw,4rem);letter-spacing:-.03em;line-height:1}
@S .pdx .cost{font:300 1.75rem var(--font)}
@S .pill span{border-radius:0;border-color:var(--st-line);font:400 .875rem var(--font);letter-spacing:.06em}
@S .pill:has(input:checked) span{border-color:var(--st-ink);background:transparent;color:var(--st-ink);box-shadow:inset 0 0 0 1px var(--st-ink)}
@S .qty,@S .lq{border-radius:0;border-color:var(--st-line);font-family:var(--font)}
@S .buyrow .btn{font:400 .8125rem var(--font)}
@S .pdx .lede{color:var(--st-muted);font:300 1.125rem/1.75 var(--font)}
@S .acc summary{font:300 1.25rem var(--font)}
@S .acc,@S .accs{border-color:var(--st-line)}
@S .rel{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-top:5rem}
@S .rel h2{margin-bottom:1.5rem;padding-top:1.5rem;border-top:1px solid var(--st-line);font-size:clamp(1.75rem,3vw,2.5rem);letter-spacing:-.02em}
@S .rc h3{font:300 1.25rem/1.2 var(--font)}
@S .rc .plate{background:var(--st-wash1)}
@S .cartx{gap:3rem}
@S .th{border-bottom:1px solid var(--st-ink);font:400 .75rem var(--font);letter-spacing:.2em;text-transform:uppercase}
@S .line{border-color:var(--st-line)}
@S .line .rt b{font:300 1.5rem/1.15 var(--font);letter-spacing:-.015em}
@S .line .plate{background:var(--st-wash1)}
@S .sumpanel{padding:1.75rem 0 0;border-top:1px solid var(--st-ink);background:none}
@S .sumtot span,@S .sumtot b{font:300 1.5rem var(--font)}
@S .sf{width:100%;max-width:none;margin:6rem 0 0;padding:0 var(--gutter) 2.5rem;background:none;color:var(--st-ink)}
@S .fg{width:100%;max-width:var(--wide);margin-inline:auto;padding:2rem 0 2.5rem;border-top:1px solid var(--st-line)}
@S .fh{font:300 1.25rem/1.2 var(--font);letter-spacing:.04em}
@S .fc,@S .fs{color:var(--st-muted);font:300 .9375rem var(--font);letter-spacing:.02em}
@S .fs{width:100%;max-width:var(--wide);margin-inline:auto;border-top:1px solid var(--st-line)}
@S .nlf{border:0;border-bottom:1px solid var(--st-ink);border-radius:0;padding:0;color:var(--st-muted);font:300 .9375rem var(--font)}
@media(max-width:820px){
@S .ws-strip{width:100%;opacity:.7}
@S .product:nth-child(3n+2){margin-top:0}
}
@media(max-width:40rem){
@S .sh{grid-template-columns:2.5rem minmax(0,1fr) auto;grid-template-areas:"bg wm tools";column-gap:.5rem;padding:1rem 0}
@S .wm{font-size:1.25rem;justify-self:center}
@S .sh .bg{display:block}
@S .sh nav{display:none}
@S .sh:has(.bg[open]) nav{display:flex;border-bottom:1px solid var(--st-line);background:var(--st-bg)}
}
`

const wabiCountdownCSS = `
@C{--cd-pad:var(--gutter);--cd-t-cap:.8125rem;--cd-track:.2em;--cd-t-clock:clamp(2.75rem,6vw,5rem);background:transparent}
@C .cd-ebar{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 2rem;padding:1.75rem var(--gutter);border-bottom:0;background:transparent}
@C .cd-mono{gap:.6rem}
@C .cd-mono svg{display:none}
@C .cd-mono span{font:300 1.375rem/1 var(--font);letter-spacing:.12em;text-transform:none;color:var(--st-ink)}
@C .cd-elinks{margin-left:auto;gap:.5rem 2rem}
@C .cd-elinks a{padding:.25rem 0;font:400 .75rem/1.3 var(--font);letter-spacing:.24em;text-transform:uppercase;color:var(--st-muted);box-shadow:none}
@C .cd-elinks a[aria-current]{color:var(--st-ink);box-shadow:0 1px 0 var(--st-link)}
@C .cd-ebar .btn{min-height:0;padding:.65rem 1.25rem;font:400 .75rem/1 var(--font);letter-spacing:.2em}
@C .cd-dots{display:none}
@C .cd-mast{position:relative;isolation:isolate;align-items:flex-start;gap:2rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:clamp(3rem,10vh,7rem) 0 clamp(3rem,8vh,5rem)}
@C .ws-cd{display:grid;grid-template-columns:minmax(0,7fr) minmax(0,3fr);column-gap:clamp(2rem,6vw,6rem);align-items:center}
@C .ws-cd .ws-vert{top:clamp(3rem,10vh,7rem)}
@C .ws-ring{position:relative;max-width:18rem;justify-self:center;width:100%}
@C .ws-ring .ws-seal{right:12%;bottom:8%}
@C .ws-cd .clk{grid-column:1/-1;max-width:none;margin-top:1.5rem}
@C .ws-when{margin-top:2rem;font:300 1.25rem/1.4 var(--font);letter-spacing:.04em;color:var(--st-ink)}
@C .lede{max-width:30rem;color:var(--st-muted);font:300 1.1875rem/1.75 var(--font);font-style:normal}
@C .clk{width:100%;margin-top:1.5rem}
@C .when{order:2;margin-top:1.25rem;font:300 .9375rem var(--font);letter-spacing:.04em;font-style:normal;color:var(--st-muted)}
@C .clock{--cd-cell:1.25rem;display:grid;grid-template-columns:repeat(4,minmax(0,1fr));max-width:48rem;padding:1.5rem 0;border-top:1px solid var(--st-ink);border-bottom:1px solid var(--st-line)}
@C .clock>div{padding:0 1.5rem;text-align:left}
@C .clock>div:first-child{padding-left:0}
@C .clock>div+div{border-left:1px solid var(--st-line)}
@C .clock>div+div::before{display:none}
@C .clock b{font:300 var(--cd-t-clock)/1 var(--font);letter-spacing:-.03em;color:var(--st-ink)}
@C .clock span{display:block;margin-top:.75rem;font:400 .75rem var(--font);letter-spacing:.24em;text-transform:uppercase;color:var(--st-muted)}
@C .cd-begin{display:none}
@C .cd-ch{width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:clamp(3rem,9vh,6rem) 0;gap:2rem clamp(2rem,6vw,6rem);border-top:1px solid var(--st-line);grid-template-columns:minmax(0,4fr) minmax(0,7fr)}
@C .cd-ch.first{border-top:1px solid var(--st-line)}
@C .cd-side .lbl{font:400 .875rem var(--font);letter-spacing:.04em;text-transform:none;color:var(--st-muted)}
@C .cd-side h2,@C h1.cd-t{font-size:clamp(2rem,3.8vw,3.25rem);letter-spacing:-.025em;line-height:1.05}
@C .sched .row{padding:1.5rem 0;border-bottom:1px solid var(--st-line)}
@C .rows{border-top:1px solid var(--st-ink)}
@C .sched .t{font:300 1rem var(--font);letter-spacing:.12em;text-transform:none;font-variant-numeric:tabular-nums;color:var(--st-link)}
@C .sched .rt b{font:300 1.75rem/1.15 var(--font);letter-spacing:-.015em}
@C .sched .rt small{margin-top:.35rem;color:var(--st-muted);font:300 1.0625rem var(--font);font-style:normal}
@C .sched .meta{font:300 1rem var(--font);letter-spacing:.04em;text-transform:none}
@C .btn.lg{min-height:3.25rem;padding:.95rem 2.25rem;font:400 .8125rem/1 var(--font);letter-spacing:.22em}
@C .fld .lbl{font:400 .875rem var(--font);letter-spacing:.04em;text-transform:none;color:var(--st-muted)}
@C .inp{border:0;border-bottom:1px solid var(--st-ink);border-radius:0;background:none;padding-inline:0;color:var(--st-muted)}
@C .cd-choice{border:1px solid var(--st-line);background:none;border-radius:0}
@C .cd-choice b{font:300 1.5rem/1.2 var(--font)}
@C .cd-choice[aria-pressed=true]{border-color:var(--st-ink);box-shadow:inset 0 0 0 1px var(--st-ink)}
@C .cd-sign{align-items:flex-start;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:clamp(3rem,9vh,6rem) 0 2.5rem;border-top:1px solid var(--st-line);text-align:left}
@C .cd-sign svg{display:none}
@C .cd-sign b{font:300 clamp(2rem,4vw,3.25rem)/1.05 var(--font);font-style:normal;letter-spacing:-.025em}
@C .cd-sign span,@C .cd-foot{font:300 .9375rem var(--font);letter-spacing:.04em;text-transform:none;color:var(--st-muted)}
@C .cd-foot{width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:1.25rem 0 3rem;border-top:1px solid var(--st-line)}
@media(max-width:820px){
@C .ws-cd{grid-template-columns:minmax(0,1fr)}
@C .ws-ring{max-width:9rem;justify-self:start;order:3}
@C .cd-ch{grid-template-columns:minmax(0,1fr);gap:1.25rem;padding:2.5rem 0}
@C .clock{grid-template-columns:repeat(2,minmax(0,1fr));row-gap:1.5rem}
@C .clock>div:nth-child(3){padding-left:0;border-left:0}
@C .cd-elinks{margin-left:0}
}
`

const wabiContentCSS = `
@st .pl [fill^="url(#h"]{display:none}
@st .pl .mu{mix-blend-mode:normal}
@st .pl .xw{fill:var(--st-ink)}
@st .pl .wm{font-family:var(--font);font-weight:300;letter-spacing:-.02em;text-transform:none}
@st .pl .sx{font-family:var(--font);font-weight:300}
@st .pl[data-art=cv]{--q0:var(--st-wash2);--q1:var(--st-wash1);--q2:var(--st-wash2);--q3:var(--st-ink);--q4:var(--st-bg);--ql:var(--st-bg);--qd:var(--st-wash3);--pp:var(--st-bg);--pt0:var(--st-wash1);--pt2:var(--st-wash2);--o0:var(--st-ink);--o1:var(--st-ink);--o2:var(--st-ink)}
@B .bh{position:relative;display:block;padding:clamp(3rem,10vh,7rem) 0 2rem}
@B .ws-bh .ws-vert{top:clamp(3rem,10vh,7rem)}
@B .ws-bh h1{display:block;margin:0;font-family:var(--font)}
@B .ws-bh .lede{display:block;max-width:30rem;margin-top:2rem;color:var(--st-muted);font:300 1.1875rem/1.75 var(--font);letter-spacing:0}
@B .fr{gap:clamp(2rem,6vw,5rem);margin-top:2.5rem;padding-top:2.5rem;border-top:1px solid var(--st-line)}
@B .fr .pl{aspect-ratio:12/7;border-radius:0}
@B .fr .ft{padding-top:0;border-top:0;font-family:var(--font)}
@B .fr h2{max-width:none;font-size:clamp(1.75rem,3.2vw,2.75rem);line-height:1.08;letter-spacing:-.025em}
@B .fr .deck{max-width:24rem;margin-top:1.25rem;color:var(--st-muted);font:300 1.125rem/1.75 var(--font)}
@B .mr{display:flex;align-items:center;gap:.5rem;margin-bottom:.75rem;color:var(--st-muted);font:400 .8125rem var(--font);letter-spacing:.14em;text-transform:none}
@B .mr .more{display:none}
@B .sq{border-radius:0;border-color:var(--st-ink);background:none;color:var(--st-ink)}
@B .sq:hover{background:var(--st-ink);color:var(--st-bg)}
@B .cnt2{font:300 .9375rem var(--font);letter-spacing:.04em;color:var(--st-muted)}
@B .idx{margin-top:5rem}
@B .stat{padding:0 0 1rem;border-bottom:0;font:300 1.5rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@B .stat b{color:var(--st-ink);font-weight:300}
@B .tools{margin-top:0;padding:.75rem 0;border-top:1px solid var(--st-ink);border-bottom:1px solid var(--st-line);justify-content:flex-start}
@B .ctl{height:auto;padding:0;border:0;border-radius:0;background:none;color:var(--st-ink);font:400 .875rem var(--font);letter-spacing:.04em}
@B .ctl.srch{width:auto;margin-left:auto;color:var(--st-muted)}
@B .cards{margin-top:2rem;gap:3rem 2.5rem}
@B .story{padding:0;border:0;background:none}
@B .story .pl,@B .cards .pl{border-radius:0}
@B .story :is(h2,h3){max-width:none;margin-top:1.5rem;font:300 1.75rem/1.12 var(--font);letter-spacing:-.02em}
@B .story .deck{color:var(--st-muted);font:300 1.0625rem/1.65 var(--font)}
@B .bf{margin:5rem 0 0;padding:1.5rem 0 0;border-top:1px solid var(--st-line);background:none;color:var(--st-muted);font:300 .9375rem var(--font)}
@B .bf>span{color:var(--st-ink);font:300 1.25rem var(--font);letter-spacing:.08em}
@B .bf a:hover{color:var(--st-link)}
@st .app:has(.bp) .tb,@st .app:has(.ps) .tb,@st .app:has(.bl) .tb{position:relative;height:auto;padding:1.75rem var(--gutter);align-items:center;gap:.5rem 2rem;border-bottom:0;background:transparent}
@st .app:has(.bp) .tb .brand span,@st .app:has(.ps) .tb .brand span{font:300 1.375rem/1 var(--font);letter-spacing:.12em;text-transform:none}
@st .app:has(.bp) .tb nav a,@st .app:has(.ps) .tb nav a{height:auto;padding:.25rem 0;border:0;border-radius:0;background:none;font:400 .75rem/1.3 var(--font);letter-spacing:.24em;text-transform:uppercase;color:var(--st-muted)}
@st .app:has(.bp) .tb nav a.on,@st .app:has(.ps) .tb nav a.on{background:none;color:var(--st-ink);box-shadow:0 1px 0 var(--st-link)}
@st .app:has(.ps) .tb .brand{margin-right:0}
@st .app:has(.bp) .mn,@st .app:has(.ps) .mn,@st .app:has(.bl) .mn{padding:0 var(--gutter) 6rem}
@B{max-width:var(--wide)}
@B .ah{align-items:flex-start;padding-top:clamp(3rem,9vh,6rem);text-align:left}
@B .ah h1{max-width:none;font:300 clamp(2.5rem,6vw,5rem)/1 var(--font);letter-spacing:-.03em}
@B .ah .eyb{font:400 .875rem var(--font);letter-spacing:.04em}
@B .ar>.pl{max-width:none;aspect-ratio:16/7;border-radius:0}
@B .bdy{grid-template-columns:minmax(0,3fr) minmax(0,34em) minmax(0,3fr);column-gap:clamp(1.5rem,5vw,4rem)}
@B .side{justify-self:start;grid-column:1;width:100%;max-width:12rem;font:300 .9375rem var(--font)}
@B .side>div{border-top:1px solid var(--st-line)}
@B .side dt{font-weight:400}
@B .copy,@B .thr{font-family:var(--font)}
@B .copy p{margin-top:1.5rem;font:300 1.1875rem/1.85 var(--font);text-wrap:pretty}
@B .copy .note{font-style:normal;font-size:1.1875rem;color:var(--st-ink);padding-left:1.25rem;border-left:1px solid var(--st-link)}
@B .copy h2{margin-top:3.5rem;margin-bottom:1rem;font:300 clamp(1.75rem,3vw,2.25rem)/1.1 var(--font);letter-spacing:-.02em}
@B .fig .pl{border-radius:0}
@B .fig figcaption{font:300 .9375rem var(--font);color:var(--st-muted)}
@B .toc{height:3rem;margin:0 0 2.5rem;padding-inline:0;border-color:var(--st-line);font:400 .875rem var(--font)}
@B .thread h2{font:300 1.75rem var(--font)}
@st .app .ps{max-width:var(--wide);margin-inline:auto}
@P .pfh{display:flex;flex-direction:row}
@P.cs .pfh{padding-top:clamp(3rem,8vh,5rem)}
@P h1.display{max-width:none;font-size:clamp(2.5rem,6vw,5rem);line-height:1;letter-spacing:-.03em}
@P .pfd{margin-top:2rem}
@P .cnt{max-width:30rem;color:var(--st-muted);font:300 1.1875rem/1.75 var(--font)}
@P.cs .dsc .cnt{color:var(--st-ink)}
@P.cs .hero-plate .pl{border-radius:0}
@P .pair .pl{border-radius:0}
@P .ws-copy .btn{margin-top:2rem}
@P .work{gap:5rem 3rem;margin-top:2rem;align-items:start}
@P .tile .pl{aspect-ratio:3/2;border-radius:0;border:0}
@P .tile h2{margin-top:1.25rem;font:300 1.75rem/1.1 var(--font);letter-spacing:-.02em}
@P .tile p{max-width:none;margin-top:.5rem;color:var(--st-muted);font:300 1.0625rem/1.65 var(--font)}
@P .tile .stamp{margin-top:.5rem;font:400 .8125rem var(--font);letter-spacing:.14em;color:var(--st-muted)}
@P .pff{margin:5rem 0 0;padding:1.5rem 0 3rem;background:none;color:var(--st-muted);border-top:1px solid var(--st-line)}
@P .pff .fw{display:none}
@P .pff .fl{margin-top:0;font:300 .9375rem var(--font)}
@P .pff a,@P .pff .fl span{color:var(--st-muted)}
@P .pff a:hover{color:var(--st-link)}
@P .wd{display:none}
@P .facts>div{border-bottom:1px solid var(--st-line)}
@P .facts dt{font:400 .8125rem var(--font);letter-spacing:.14em;color:var(--st-muted)}
@P .facts dd{font:300 1.5rem/1.2 var(--font)}
@P .tags li{border-radius:0;background:none;box-shadow:inset 0 0 0 1px var(--st-line);font-family:var(--font)}
@media(min-width:821px){@P .tile:nth-child(even){margin-top:6rem}}
@media(max-width:820px){
@B .bdy{display:flex;flex-direction:column;gap:1.5rem}
@B .side{max-width:34em}
@B .fr .pl{aspect-ratio:4/3}
@P .tile:nth-child(even){margin-top:0}
}
`

const wabiGameCSS = `
@st .ph.ws-ph{position:relative;padding:clamp(3rem,8vh,5rem) 0 2rem;border-bottom:1px solid var(--st-line)}
@st .ws-ph .sub{max-width:28rem;margin:1.5rem 0 0;color:var(--st-muted);font:300 1.1875rem/1.75 var(--font)}
@st .gm{gap:clamp(2rem,5vw,4rem)}
@st .cell{border-radius:0;background:var(--st-wash1);box-shadow:none}
@st .cell:nth-child(even){background:var(--st-wash2)}
@st .cell.lit{background:var(--st-a1)}
@st .hud{border-top:1px solid var(--st-ink)}
@st .hud .row{border-bottom:1px solid var(--st-line)}
@st .lbl.lbl{font:400 .875rem var(--font);letter-spacing:.04em}
@st .hud .big{font:300 2.5rem/1 var(--font);letter-spacing:-.02em;font-variant-numeric:lining-nums tabular-nums}
@st .num{font-family:var(--font)}
@st .rank{font:400 .9375rem var(--font)}
@st .bar,@st .ctl .bar{height:1px;border-radius:0;background:var(--st-line)}
@st .bar i{height:3px;margin-top:-1px;border-radius:0;background:var(--st-ink)}
@st .rows,@st .ctl .rows{border-top-color:var(--st-ink)}
@st .row{border-bottom-color:var(--st-line)}
@st .row .rt b{font:300 1.5rem/1.15 var(--font);letter-spacing:-.015em}
@st .gcab{border-radius:0;box-shadow:none;border:1px solid var(--st-ink);background:none}
@st .gcard{border-radius:0;box-shadow:inset 0 0 0 1px var(--st-line);background:none}
@st .gbar{border-radius:0;box-shadow:none;background:var(--st-line)}
@st .gbar i{background:var(--st-ink)}
`
