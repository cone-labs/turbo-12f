package ui

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Hand-drawn (Excalidraw, Minick's hand-drawn page): a paper sheet with a faint dot grid, ink that wobbles, a marker highlight under one
// word and a pencil squiggle under another, dashed pen frames, a taped sheet of doodles, and the odd margin note with a curl of an arrow.
// No handwriting face ships, so the lettering is the rounded stack with a wobble filter on the headline, and the hand comes from the
// drawing: every shape here is a path drawn with a deterministic jitter and a faint second stroke beside it, never a perfect circle.
// Recipe: design/mock-references/art-styles.md section 5 (tactile print); references: excalidraw.com, minick.studio/styles/hand-drawn.
func init() {
	registerStyle(artStyle{
		ID:     "hand-drawn",
		Tokens: handTokens,
		CSS:    handCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   (*mockCtx).handLandingHero,
			"shop":      (*mockCtx).handShopHero,
			"countdown": (*mockCtx).handCountdownHero,
			"blog":      (*mockCtx).handBlogHero,
			"portfolio": (*mockCtx).handPortfolioHero,
			"game":      (*mockCtx).handGameHero,
		},
		Allow: map[slopRule]string{
			slopCards:  "the wobbly outlined box is the style's one container (Excalidraw draws every shape as one); rows, schedules and footers stay open lines",
			slopTilt:   "the style tilts a few things on purpose (the taped sheet, the margin note, the main button); each page carries two or three, and the CSS block holds every template's own pair",
			slopArrows: "not the style's: the shop's calm flavour and the blog's paper flavour draw their own chrome (pager, filter chevrons, newsletter go-arrow) that the house look draws as other flavours; the one hand-drawn curl in a hero is a drawing, not a button arrow",
		},
	})
}

// ---------- tokens ----------

// handTokens: the paper is the project's own page, the ink its text, the blue pen its primary (pulled to read as text on the paper), the
// red pencil its accent, and the marker the accent's hue washed to a pastel an ink word still reads on. Two plates and a grid tone are the
// paper moved toward those pens.
func handTokens(th rolecontext.MockTheme) styleTokens {
	t := baseTokens(th)
	t.Bg, t.Surface = th.Background, th.Surface
	if rolecontext.Contrast(t.Surface, t.Bg) < 1.03 {
		t.Surface = mix(t.Bg, "#ffffff", .6)
	}
	t.Ink = holdOn(th.Text, 7, t.Bg, t.Surface)
	t.Line = mix(t.Bg, t.Ink, .35)
	pen := holdOn(th.Primary, styleTextRatio, t.Bg, t.Surface)
	pencil := th.Accent
	if ph, ps, _ := hslOf(pen); ps > .2 {
		if ah, as, _ := hslOf(pencil); as > .2 && handHueGap(ph*360, ah*360) < 40 {
			pencil = hueShift(pencil, 150)
		}
	}
	pencil = holdOn(pencil, styleTextRatio, t.Bg, t.Surface)
	h, s, _ := hslOf(th.Accent)
	if s < .25 {
		if h, s, _ = hslOf(th.Primary); s < .25 {
			h, s = 52.0/360, .95
		}
	}
	marker := hexOfHSL(h, min(max(s, .6), .95), .74)
	for l := .74; rolecontext.Contrast(t.Ink, marker) < 7 && l < .96; l += .02 {
		marker = hexOfHSL(h, min(max(s, .6), .95), l)
	}
	t.Muted = holdOn(th.Muted, styleTextRatio, t.Bg, t.Surface, marker)
	t.Action, t.A1, t.A2, t.A3 = pen, pen, pencil, marker
	t.Link = holdOn(pen, 5.3, t.Bg, t.Surface, mix(t.Bg, pen, .14), mix(t.Bg, t.Ink, .08))
	t.Extra = map[string]string{
		"marker": marker,
		"plate1": mix(t.Bg, marker, .5),
		"plate2": mix(t.Bg, pen, .14),
		"plate3": mix(t.Bg, pencil, .14),
		"plate4": mix(t.Bg, t.Ink, .07),
		"grid":   mix(t.Bg, t.Ink, .16),
	}
	deep := pen
	plates := []string{t.Extra["plate1"], t.Extra["plate2"], t.Extra["plate3"], t.Extra["plate4"]}
	for i := 0; i < 24 && handMinContrast(deep, plates) < 3; i++ {
		deep = mix(deep, t.Ink, .2)
	}
	t.Extra["deep"] = deep
	return t.finish()
}

func handMinContrast(fg string, grounds []string) float64 {
	low := 22.0
	for _, g := range grounds {
		low = min(low, rolecontext.Contrast(fg, g))
	}
	return low
}

func handHueGap(a, b float64) float64 {
	d := math.Mod(math.Abs(a-b), 360)
	return min(d, 360-d)
}

// ---------- the hand ----------

// handPen is a pen that never draws the same line twice: each jitter is the next number from the brand's seed.
type handPen struct {
	seed uint32
	n    int
}

func (p *handPen) j(amp float64) float64 {
	p.n++
	return seedFloat(p.seed, fmt.Sprint("j", p.n), -amp, amp)
}

func handPoints(pts [][2]float64, closed bool) string {
	var b strings.Builder
	n := len(pts)
	mid := func(i, k int) (float64, float64) {
		a, c := pts[i%n], pts[k%n]
		return (a[0] + c[0]) / 2, (a[1] + c[1]) / 2
	}
	x, y := mid(0, 1)
	fmt.Fprintf(&b, "M%.1f %.1f", x, y)
	end := n - 1
	if closed {
		end = n
	}
	for i := 1; i <= end; i++ {
		mx, my := mid(i, i+1)
		fmt.Fprintf(&b, "Q%.1f %.1f %.1f %.1f", pts[i%n][0], pts[i%n][1], mx, my)
	}
	return b.String()
}

// handCircle is a circle drawn in one go: the end overshoots the start a little and the radius drifts by a few percent.
func handCircle(p *handPen, cx, cy, r float64) string {
	const steps = 26
	var pts [][2]float64
	for i := 0; i <= steps+3; i++ {
		a := 2*math.Pi*float64(i)/steps - math.Pi/2
		rr := r*(1+float64(i)*.0018) + p.j(r*.035)
		pts = append(pts, [2]float64{cx + rr*math.Cos(a), cy + rr*math.Sin(a)})
	}
	return handPoints(pts, false)
}

func handStar(p *handPen, cx, cy, r float64) string {
	var b strings.Builder
	for i := range 10 {
		rr := r
		if i%2 == 1 {
			rr = r * .46
		}
		a := math.Pi*float64(i)/5 - math.Pi/2
		cmd := "L"
		if i == 0 {
			cmd = "M"
		}
		fmt.Fprintf(&b, "%s%.1f %.1f", cmd, cx+(rr+p.j(r*.06))*math.Cos(a), cy+(rr+p.j(r*.06))*math.Sin(a))
	}
	return b.String() + "Z"
}

func handLine(p *handPen, x1, y1, x2, y2 float64) string {
	return fmt.Sprintf("M%.1f %.1fQ%.1f %.1f %.1f %.1f", x1+p.j(1.5), y1+p.j(1.5), (x1+x2)/2+p.j(4), (y1+y2)/2+p.j(4), x2+p.j(1.5), y2+p.j(1.5))
}

func handSpiral(p *handPen, cx, cy, rmax float64, turns float64) string {
	var pts [][2]float64
	const per = 14
	n := int(turns * per)
	for i := 0; i <= n; i++ {
		f := float64(i) / float64(n)
		a := 2 * math.Pi * turns * f
		r := rmax*f + p.j(.8)
		pts = append(pts, [2]float64{cx + r*math.Cos(a), cy + r*math.Sin(a)})
	}
	return handPoints(pts, false)
}

func handHeart(cx, cy, s float64) string {
	return fmt.Sprintf("M%.1f %.1fC%.1f %.1f %.1f %.1f %.1f %.1fC%.1f %.1f %.1f %.1f %.1f %.1fC%.1f %.1f %.1f %.1f %.1f %.1f",
		cx, cy+s*.9, cx-s*1.4, cy+s*.1, cx-s*1.1, cy-s*1.0, cx-s*.1, cy-s*.45,
		cx+s*.2, cy-s*.9, cx+s*1.2, cy-s*1.15, cx+s*1.2, cy-s*.1,
		cx+s*1.1, cy+s*.45, cx+s*.2, cy+s*.7, cx, cy+s*.9)
}

func handCloud(x, y, w float64) string {
	return fmt.Sprintf("M%.1f %.1fA%.1f %.1f 0 0 1 %.1f %.1fA%.1f %.1f 0 0 1 %.1f %.1fA%.1f %.1f 0 0 1 %.1f %.1fZ",
		x, y, w*.16, w*.16, x+w*.24, y-w*.24, w*.2, w*.2, x+w*.66, y-w*.28, w*.17, w*.17, x+w, y)
}

// handDoodle is one sheet of doodles, three different sheets drawn by the brand's seed: sun and cloud, moon and stars, a bulb and a
// checklist. Strokes take their colour from the page (classes i, p, r are ink, pen and pencil; m is the marker fill), and each line has a
// pale second pass beside it, as a pen that went over it twice.
func (c *mockCtx) handDoodle() string {
	seed := brandSeed(c.spec.Brand)
	p := &handPen{seed: seed}
	var b strings.Builder
	line := func(class, d string) {
		fmt.Fprintf(&b, `<path class="g %s" d="%s" transform="translate(3 3)"/><path class="%s" d="%s"/>`, class, d, class, d)
	}
	fill := func(d string) { fmt.Fprintf(&b, `<path class="m" d="%s"/>`, d) }
	b.WriteString(`<svg class="hd-doodle" viewBox="0 0 360 400" aria-hidden="true" focusable="false">`)
	switch seedPick(seed, "scene", 3) {
	case 0:
		fill(handCircle(p, 256, 118, 40))
		line("i", handCircle(p, 252, 114, 42))
		for i := range 10 {
			a := 2 * math.Pi * float64(i) / 10
			line("i", handLine(p, 252+56*math.Cos(a), 114+56*math.Sin(a), 252+76*math.Cos(a), 114+76*math.Sin(a)))
		}
		line("p", handCloud(138, 196, 120))
		line("r", handStar(p, 68, 84, 22))
		line("r", handStar(p, 150, 60, 12))
		line("i", handStar(p, 318, 232, 14))
		line("p", handSpiral(p, 96, 316, 40, 3))
		line("r", handHeart(268, 306, 26))
		line("i", handLine(p, 176, 352, 332, 350))
	case 1:
		fill("M210 52a64 64 0 1 0 96 98a74 74 0 0 1 -96 -98z")
		line("i", "M206 48a66 66 0 1 0 100 102a78 78 0 0 1 -100 -102z")
		for _, s := range [][3]float64{{86, 78, 20}, {168, 150, 12}, {70, 190, 11}, {312, 214, 16}, {250, 262, 10}} {
			line("r", handStar(p, s[0], s[1], s[2]))
		}
		line("p", handSpiral(p, 106, 306, 44, 3.2))
		line("i", handHeart(260, 320, 28))
		line("r", "M150 262l16 -26l16 26l16 -26l16 26l16 -26l16 26")
	default:
		fill(handCircle(p, 190, 120, 46))
		line("i", handCircle(p, 186, 116, 48))
		line("i", "M168 164h40v28h-40z")
		line("i", handLine(p, 172, 204, 204, 204))
		for _, a := range []float64{-150, -112, -68, -30} {
			r := a * math.Pi / 180
			line("p", handLine(p, 186+66*math.Cos(r), 116+66*math.Sin(r), 186+88*math.Cos(r), 116+88*math.Sin(r)))
		}
		for i, y := range []float64{262, 306, 350} {
			line("i", fmt.Sprintf("M52 %.0fh28v28h-28z", y))
			line("r", fmt.Sprintf("M58 %.0fl8 10l16 -22", y+14))
			line("p", handLine(p, 104, y+16, 130+float64(i)*46, y+14))
			line("i", handLine(p, 104, y+16, 150+float64(i)*40, y+16))
		}
		line("r", handStar(p, 300, 280, 20))
		line("i", handStar(p, 316, 340, 11))
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// handCurl is a margin note's arrow: one loose curve that ends in a two-stroke head.
func handCurl() string {
	return `<svg class="hd-curl" viewBox="0 0 92 70" aria-hidden="true" focusable="false"><path d="M4 8C34 -2 82 8 76 40C73 56 58 60 44 52"/><path d="M52 44L42 52L54 62"/></svg>`
}

// ---------- the headline ----------

// handHeadline sets the page's one h1: one word under the red-pencil squiggle (the last), one on the marker (the word before it, or the
// first when that one is short). A long headline is set smaller so no word is wider than the column.
func handHeadline(class, text string) string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return `<h1 class="` + class + `"></h1>`
	}
	mk := -1
	if n := len(words); n >= 2 {
		mk = n - 2
		if utf8.RuneCountInString(words[mk]) < 4 && n > 2 {
			mk = 0
		}
	}
	scale := 1.0
	switch n := utf8.RuneCountInString(text); {
	case n > 70:
		scale = .62
	case n > 48:
		scale = .74
	case n > 32:
		scale = .86
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<h1 class="%s" style="--hd-k:%g">`, class, scale)
	for i, w := range words {
		if i > 0 {
			b.WriteByte(' ')
		}
		switch {
		case i == len(words)-1:
			fmt.Fprintf(&b, `<span class="w hd-ul">%s</span>`, esc(w))
		case i == mk:
			fmt.Fprintf(&b, `<span class="w hd-mk">%s</span>`, esc(w))
		default:
			fmt.Fprintf(&b, `<span class="w">%s</span>`, esc(w))
		}
	}
	b.WriteString(`</h1>`)
	return b.String()
}

// ---------- heroes ----------

func (c *mockCtx) handSheet(caption, class string) string {
	note := ""
	if caption != "" {
		note = `<figcaption>` + esc(caption) + `</figcaption>`
	}
	return `<figure class="hd-sheet` + class + `"><span class="hd-tape" aria-hidden="true"></span>` + c.handDoodle() + note + `</figure>`
}

func (c *mockCtx) handNote(text string) string {
	if text == "" {
		return ""
	}
	return `<p class="hd-note">` + esc(text) + handCurl() + `</p>`
}

func (c *mockCtx) handLandingHero() string {
	s := c.scr
	return `<header class="hd-hero" data-k="hero"><div class="hd-copy">` + c.handNote(s.Eyebrow) + handHeadline("hd-h1", s.Headline) +
		pText(s.Tagline, "lede") + `<div class="hd-act">` + c.ctaButton("lg") + `</div></div>` + c.handSheet(c.spec.Brand, "") + `</header>`
}

func (c *mockCtx) handShopHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="sp hd-shead" data-k="header"><div class="hd-copy">` + handHeadline("hd-h1 hd-h1s", s.Headline) + pText(s.Tagline, "sub") + `</div><div class="hd-sub">` + c.handSheet("", " hd-mini"))
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(c.screenLink("link", cart, esc(s.Cta)))
		} else {
			fmt.Fprintf(&b, `<span class="link">%s</span>`, esc(s.Cta))
		}
	}
	b.WriteString(`</div></header>`)
	return b.String()
}

func (c *mockCtx) handCountdownHero() string {
	s := c.scr
	t := c.countdownTarget()
	h1 := handHeadline("hd-h1", s.Headline)
	if a, b, ok := splitNames(s.Headline); ok {
		h1 = handHeadline("hd-h1", a+" & "+b)
	}
	when := t.Format("2 January 2006")
	caption := ""
	if place(s.Tagline) {
		when += " · " + s.Tagline
		caption = s.Tagline
	}
	var b strings.Builder
	b.WriteString(`<header class="cd-mast hd-cd" data-k="hero"><div class="hd-copy">` + c.handNote(s.Eyebrow) + h1 + `<p class="hd-when"><span class="hd-mk">` + esc(when) + `</span></p>`)
	if s.Tagline != "" && !place(s.Tagline) {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(`</div><div class="hd-aside">` + c.handSheet(caption, "") + `</div>` + c.cdClock(c.cdLook(), t) + `</header>`)
	return b.String()
}

func (c *mockCtx) handBlogHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="bh hd-bh" data-k="header">` + c.handNote(s.Eyebrow) + handHeadline("hd-h1 hd-h1m", s.Headline) + pText(s.Tagline, "lede"))
	if len(s.Items) < 3 && s.Cta != "" {
		fmt.Fprintf(&b, `<div class="acts-row"><button type="button" class="btn ghost chip">%s</button></div>`, esc(s.Cta))
	}
	b.WriteString(`</header>`)
	return b.String()
}

func (c *mockCtx) handPortfolioHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="pfh hd-hero hd-phero" data-k="header"><div class="hd-copy">` + c.handNote(s.Eyebrow) + handHeadline("hd-h1", s.Headline) + pText(s.Tagline, "lede") + ghostIf(s.Cta) + `</div>` + c.handSheet("", "") + `</header>`)
	return b.String()
}

func (c *mockCtx) handGameHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="ph hd-ph" data-k="header"><div class="hd-copy">` + c.handNote(s.Eyebrow) + handHeadline("hd-h1 hd-h1m", s.Headline) + pText(s.Tagline, "sub") + `</div></header>`)
	return b.String()
}

// ---------- the stylesheet ----------

func handCSS(c *mockCtx) string {
	k := 1
	if n := len(c.scr.Items); n > 1 {
		k = min(3, n-1)
	}
	t := c.tok
	css := handBaseCSS + handLandingCSS + handShopCSS + handCountdownCSS + handContentCSS + handGameCSS
	return strings.NewReplacer(
		"@HAND", `"Segoe Print","Bradley Hand","Chalkboard SE","Marker Felt","Comic Neue","Comic Sans MS",ui-rounded,"Varela Round",system-ui,sans-serif`,
		"@ROUNDED", fontStacks["rounded"],
		"@SQUIGGLE", squiggleURI(t.A2, 3),
		"@L", "@st .app[data-fl]", "@S", "@st .shop[data-flavour]", "@C", "@st .cd[data-look]", "@B", "@st .app .bp", "@P", "@st .app .ps", "@K", fmt.Sprint(k),
	).Replace(css) + c.handPlateInks()
}

// handPlateInks hands the blog and portfolio plate art the style's own flat tones, so no plate brings a colour the project did not choose.
func (c *mockCtx) handPlateInks() string {
	var b strings.Builder
	b.WriteString(`@st .blog svg,@st .pf svg{`)
	grounds := []string{"plate1", "plate2", "plate3", "plate4", "plate1", "plate2", "plate3", "plate4", "plate1"}
	for i, g := range grounds {
		fmt.Fprintf(&b, "--gr%d:var(--st-%s);", i, g)
	}
	shapes := []string{"var(--st-deep)", "var(--st-ink)", "var(--st-a2)", "var(--st-marker)", "var(--st-deep)", "var(--st-ink)", "var(--st-a1)", "var(--st-marker)", "var(--st-ink)", "var(--st-a2)", "var(--st-bg)"}
	for i, s := range shapes {
		fmt.Fprintf(&b, "--sh%d:%s;", i, s)
	}
	b.WriteString(`}`)
	return b.String()
}

const handBaseCSS = `
@st{--font:@ROUNDED;--hd-hand:@HAND;--r:14px;--r-sm:9px;--wide:76rem;--gutter:clamp(1.25rem,4vw,3rem);--hd-wob:255px 15px 225px 15px/15px 225px 15px 255px;--hd-wob2:15px 225px 15px 255px/225px 15px 255px 15px;background:var(--st-bg) radial-gradient(circle,var(--st-grid) 1px,transparent 1.5px) 0 0/26px 26px}
@st .app,@st .app[data-fl],@st .shop[data-flavour]{background:transparent}
@st ::selection{background:var(--st-marker);color:var(--st-ink)}
@st a:focus-visible,@st button:focus-visible,@st summary:focus-visible{outline:2px dashed var(--st-link);outline-offset:4px}
@st h1,@st h2,@st h3{font-family:var(--font);font-weight:800;letter-spacing:-.01em}
@st .eyb,@st .lbl,@st .lp-tag{font:600 1rem/1.3 var(--hd-hand);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@st .lp-tag{padding:0;background:none}
@st .btn,@st .lpb{min-height:2.875rem;height:auto;padding:.65rem 1.5rem;border:2px solid var(--st-ink);border-radius:var(--hd-wob);background:var(--st-action);color:var(--st-on-action);font:800 1rem/1.1 var(--font);letter-spacing:0;box-shadow:3px 4px 0 var(--st-ink);filter:none}
@st .btn:hover,@st .lpb:hover{filter:none;transform:translate(1px,2px);box-shadow:2px 2px 0 var(--st-ink)}
@st .btn.ghost{background:var(--st-surface);color:var(--st-ink);border-style:dashed;box-shadow:none}
@st .btn.ghost:hover{background:var(--st-marker);box-shadow:none;transform:none}
@st .btn.lg{min-height:3.25rem;padding:.8rem 1.75rem;font-size:1.125rem}
@st .link{color:var(--st-link);font:700 1rem var(--font);text-decoration:underline;text-decoration-style:wavy;text-decoration-thickness:1.5px;text-underline-offset:.3em}
@st .tb{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 2rem;height:auto;min-height:0;padding:1rem var(--gutter);overflow:visible;mask:none;animation:none;border-bottom:2px dashed var(--st-line);background:transparent}
@st .tb .brand span{white-space:normal;font:800 1.375rem/1 var(--font);letter-spacing:-.02em;color:var(--st-ink)}
@st .tb .brand i{width:2rem;height:2rem;border:2px solid var(--st-ink);border-radius:var(--hd-wob);background:var(--st-marker);color:var(--st-ink);font:800 1rem var(--font)}
@st .tb nav{margin-left:auto;gap:.25rem;flex-wrap:wrap}
@st .tb nav a{height:auto;padding:.3rem .75rem;border-radius:var(--hd-wob);color:var(--st-muted);font:700 .9375rem/1.3 var(--font)}
@st .tb nav a:hover{color:var(--st-ink)}
@st .tb nav a.on{color:var(--st-ink);background:linear-gradient(transparent 40%,var(--st-marker) 40% 84%,transparent 84%)}
@st .tb nav a.on::after{display:none}
@st .tbr{margin-left:0}
@st .mn{padding:0 var(--gutter) 4rem}
@st .page{max-width:var(--wide)}
@st .hd-h1{max-width:none;font-size:calc(clamp(2.6rem,.7rem + 6.4vw,6.25rem)*var(--hd-k,1));font-weight:800;line-height:1.04;letter-spacing:-.025em;text-wrap:balance;overflow-wrap:anywhere}
@st .hd-h1 .w{display:inline-block}
@st .hd-h1 .w:nth-child(4n+1){transform:translateY(.012em) skewX(-1.5deg)}
@st .hd-h1 .w:nth-child(4n+2){transform:translateY(-.018em)}
@st .hd-h1 .w:nth-child(4n+3){transform:translateY(.02em) skewX(1.5deg)}
@st .hd-h1 .w:nth-child(4n){transform:translateY(-.01em) skewX(-1deg)}
@st .hd-h1m{font-size:calc(clamp(2.25rem,.7rem + 4.4vw,4.25rem)*var(--hd-k,1))}
@st .hd-h1s{font-size:calc(clamp(2.25rem,.6rem + 4.6vw,4rem)*var(--hd-k,1))}
@st .hd-mk{background:linear-gradient(transparent 40%,var(--st-marker) 40% 84%,transparent 84%);padding:0 .12em;margin:0 -.12em;-webkit-box-decoration-break:clone;box-decoration-break:clone}
@st .hd-ul{background:@SQUIGGLE repeat-x left bottom/40px 14px;padding-bottom:.2em}
@st .hd-note{position:relative;display:block;width:fit-content;max-width:100%;margin:0 0 .75rem;padding-right:4.25rem;font:600 1.25rem/1.25 var(--hd-hand);color:var(--st-link);transform:rotate(-2deg);transform-origin:left bottom}
@st .hd-curl{position:absolute;right:0;top:.35rem;width:3.5rem;height:auto;fill:none;stroke:var(--st-link);stroke-width:2.6;stroke-linecap:round;stroke-linejoin:round}
@st .hd-hero{display:grid;grid-template-columns:minmax(0,7fr) minmax(0,5fr);gap:clamp(2rem,5vw,4rem);align-items:center;margin-top:clamp(1.25rem,3vw,2.5rem);padding:clamp(1.75rem,4vw,3.5rem);border:2px dashed var(--st-link);border-radius:var(--hd-wob);background:color-mix(in oklab,var(--st-surface) 70%,transparent)}
@st .hd-copy{min-width:0}
@st .hd-copy .lede{max-width:34rem;margin-top:1.25rem;color:var(--st-muted);font:500 clamp(1.0625rem,1rem + .35vw,1.25rem)/1.55 var(--font)}
@st .hd-act{margin-top:1.75rem}
@st .hd-sheet{position:relative;margin:0;padding:1.1rem 1.1rem .9rem;border:2px dashed var(--st-link);border-radius:var(--hd-wob2);background:var(--st-surface);transform:rotate(2deg);box-shadow:0 14px 28px -18px var(--st-ink)}
@st .hd-sheet figcaption{margin-top:.25rem;font:600 1rem/1.3 var(--hd-hand);color:var(--st-muted)}
@st .hd-tape{position:absolute;top:-.85rem;left:50%;width:5.5rem;height:1.6rem;margin-left:-2.75rem;background:var(--st-marker);opacity:.92;border:1px dashed var(--st-line)}
@st .hd-doodle{width:100%;height:auto;max-height:26rem;overflow:visible}
@st .hd-doodle path{fill:none;stroke-width:3.2;stroke-linecap:round;stroke-linejoin:round}
@st .hd-doodle .i{stroke:var(--st-ink)}
@st .hd-doodle .p{stroke:var(--st-a1)}
@st .hd-doodle .r{stroke:var(--st-a2)}
@st .hd-doodle .g{opacity:.28;stroke-width:2}
@st .hd-doodle .m{fill:var(--st-marker);stroke:none}
@media(max-width:820px){
@st .hd-hero{grid-template-columns:minmax(0,1fr);gap:2.5rem;padding:1.5rem 1.25rem 2rem}
@st .hd-sheet{max-width:22rem;margin-inline:.5rem}
@st .tb nav{margin-left:0}
}
`

const handLandingCSS = `
@L .lp-tb{padding:1rem var(--gutter)}
@L .lp-tb nav{margin:0 0 0 auto;flex:0 1 auto}
@L .lp-tb .tbr{display:none}
@L .lp-mn{padding:0 var(--gutter)}
@L .lp{gap:0;max-width:var(--wide)}
@L .lp>*+*{margin-top:0}
@L .lp-head{padding:clamp(2.5rem,6vw,5rem) 0 2rem;gap:1rem}
@L .lp-head h1{max-width:18ch;font-size:clamp(2.25rem,5.2vw,4.5rem);line-height:1.05;letter-spacing:-.025em;text-wrap:balance}
@L .lp-head .lede{max-width:34rem;color:var(--st-muted);font-size:1.1875rem}
@L .points{display:grid;grid-template-columns:repeat(@K,minmax(0,1fr));gap:1.75rem}
@L .pt{display:block;min-height:0;padding:1.5rem 1.5rem 1.75rem;border:2px solid var(--st-ink);border-radius:var(--hd-wob);background:var(--st-surface)}
@L .pt:nth-child(even){border-radius:var(--hd-wob2);border-style:dashed;background:transparent}
@L .pt .idx{display:inline-grid;place-items:center;min-width:2.25rem;height:2.25rem;margin-bottom:.75rem;padding:0 .5rem;border:2px solid var(--st-ink);border-radius:var(--hd-wob2);background:var(--st-marker);color:var(--st-ink);font:800 1rem var(--font)}
@L .pt h3{font-size:1.5rem;font-weight:800;line-height:1.15;letter-spacing:-.01em}
@L .pt p{margin-top:.5rem;color:var(--st-muted);font-size:1.0625rem;line-height:1.55}
@L .plans{display:grid;gap:1.75rem}
@L .plan{display:flex;flex-direction:column;gap:.5rem;min-height:0;padding:1.5rem;border:2px solid var(--st-ink);border-radius:var(--hd-wob);background:var(--st-surface)}
@L .plan:nth-child(even){border-radius:var(--hd-wob2);border-style:dashed}
@L .plan h3{font-size:1.5rem;font-weight:800}
@L .plan .price{align-self:flex-start;padding:0 .35rem;background:linear-gradient(transparent 44%,var(--st-marker) 44% 86%,transparent 86%);font:800 2rem/1.15 var(--font)}
@L .plan p{color:var(--st-muted)}
@L .plan .per{color:var(--st-muted);font:600 1rem var(--hd-hand)}
@L .plan .btn.ghost{margin-top:.75rem;align-self:flex-start}
@L .lp-fw{padding:0 var(--gutter)}
@L .lp-end{display:block;margin-top:4rem;padding:2.5rem clamp(1.25rem,4vw,3rem);border:2px dashed var(--st-link);border-radius:var(--hd-wob)}
@L .lp-el,@L .lp-er{display:block}
@L .lp-big{display:block;padding:0;background:none}
@L .lp-big h2{max-width:34rem;font-size:clamp(1.75rem,3.6vw,2.75rem);line-height:1.1;letter-spacing:-.02em}
@L .lp-cta{display:block;margin-top:1.75rem;padding:0;background:none;color:var(--st-ink)}
@L .lp-cta .lpb{background:var(--st-action);color:var(--st-on-action)}
@L .lp-cta .lpb::after,@L .lp-cta .ic{display:none}
@L .lp-art{display:none}
@L .lp-links,@L .lp-foot>.lp-links{display:flex;flex-direction:row;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:1rem 2rem;margin-top:2.5rem;padding:1.25rem 0 0;border-top:2px dashed var(--st-line);background:none;color:var(--st-muted)}
@L .lp-foot>.lp-links{margin-top:0}
@L .lp-links .brand i{display:none}
@L .lp-links .brand span{font:800 1.25rem var(--font);color:var(--st-ink)}
@L .lp-foot nav a{color:var(--st-muted);font:700 .9375rem var(--font)}
@L .lp-foot nav a.on{color:var(--st-ink)}
@L .lp-fine{margin:0;padding:.75rem 0 3rem;color:var(--st-muted);font:600 1rem var(--hd-hand)}
@media(max-width:820px){
@L .points{grid-template-columns:minmax(0,1fr)}
@L .lp-end{padding:1.75rem 1.25rem}
}
`

const handShopCSS = `
@S .ann{min-height:0;padding:.5rem var(--gutter);background:var(--st-marker);color:var(--st-ink);font:700 1rem var(--hd-hand);border-bottom:2px dashed var(--st-line)}
@S .sh{display:grid;grid-template-columns:auto minmax(0,1fr) auto auto;grid-template-areas:"wm nav srch tools";align-items:center;column-gap:1.5rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);min-height:0;margin:0 auto;padding:1rem 0;border-bottom:2px dashed var(--st-line);background:transparent}
@S .wm{justify-self:start;padding:0;font:800 1.5rem/1 var(--font);letter-spacing:-.02em;color:var(--st-ink)}
@S .sh nav{justify-self:end;max-width:100%;padding:0;gap:.25rem;mask:none;animation:none;overflow:visible}
@S .sh nav a{padding:.3rem .75rem;border-radius:var(--hd-wob);font:700 .9375rem/1.3 var(--font);color:var(--st-muted)}
@S .sh nav a[aria-current]{color:var(--st-ink);background:linear-gradient(transparent 40%,var(--st-marker) 40% 84%,transparent 84%)}
@S .srch{color:var(--st-muted)}
@S .tools{font:700 .9375rem var(--font)}
@S .bag b{background:var(--st-a2);color:var(--st-on-a2);font-family:var(--font)}
@S .mn.pg-shelf,@S .mn.pg-product,@S .mn.pg-cart{padding:0}
@S .sx{width:calc(100% - 2*var(--gutter));max-width:var(--wide)}
@S .sp{display:grid;grid-template-columns:minmax(0,8fr) minmax(0,3fr);gap:clamp(1.5rem,4vw,3rem);align-items:end;padding:clamp(2rem,5vw,4rem) 0 2rem}
@S .sp .hd-sub{display:flex;flex-direction:column;align-items:flex-start;gap:1.25rem;padding-bottom:.75rem}
@S .hd-mini{width:min(100%,15rem);padding:.6rem .6rem .4rem;transform:rotate(-2deg)}
@S .hd-mini .hd-doodle{max-height:10rem}
@S .hd-h1{font-weight:800}
@S .sp .sub{max-width:30rem;margin:1rem 0 0;color:var(--st-muted);font:500 1.1875rem/1.55 var(--font)}
@S .sp:not(.hd-shead) h1{font-size:clamp(2.25rem,5vw,3.5rem);letter-spacing:-.025em;line-height:1.05}
@S .tbar{min-height:3rem;margin:0;border:0;border-top:2px dashed var(--st-line);border-bottom:2px dashed var(--st-line);font:700 .9375rem var(--font)}
@S .tf{color:var(--st-ink)}
@S .cnt,@S .lb{color:var(--st-muted);font-family:var(--hd-hand);font-weight:600}
@S .shelf{--rg:1.75rem;gap:1.75rem;padding-top:1.5rem}
@S .product{padding:1rem 1rem 1.25rem;border:2px solid var(--st-ink);border-radius:var(--hd-wob);background:var(--st-surface);overflow:visible}
@S .product:nth-child(even){border-radius:var(--hd-wob2)}
@S .product:nth-child(3n+2){border-style:dashed}
@S .plate.pa{aspect-ratio:1/1;border-radius:var(--hd-wob2);border:2px dashed var(--st-line)}
@S .product>h3{margin:1rem 0 0;font:800 1.25rem/1.2 var(--font);letter-spacing:-.01em}
@S .product>.t{margin:.35rem 0 0;color:var(--st-muted);font-size:1rem;line-height:1.5}
@S .product>.cost{margin:.75rem 0 0;font:800 1.25rem var(--font)}
@S .product>.cost .price{padding:0 .3rem;background:linear-gradient(transparent 44%,var(--st-marker) 44% 86%,transparent 86%)}
@S .product>footer{margin:.75rem 0 0}
@S .product>footer .btn{width:100%}
@S .price{font-family:var(--font);font-weight:800}
@S .badge{top:.75rem;left:.75rem;bottom:auto;padding:.15rem .65rem;border:2px solid var(--st-ink);border-radius:var(--hd-wob);background:var(--st-marker);color:var(--st-ink);font:800 .8125rem var(--font)}
@S .plate.pa svg{filter:url(#st-duotone);mix-blend-mode:multiply}
@S .plate.pa,@S .product:nth-child(4n+1)>.plate{background:var(--st-plate1)}
@S .product:nth-child(4n+2)>.plate{background:var(--st-plate2)}
@S .product:nth-child(4n+3)>.plate{background:var(--st-plate3)}
@S .product:nth-child(4n+4)>.plate{background:var(--st-plate4)}
@S .pdx{gap:clamp(2rem,5vw,4rem);padding-top:2.5rem;max-width:var(--wide)}
@S .gal .plate{background:var(--st-plate1);border:2px solid var(--st-ink);border-radius:var(--hd-wob)}
@S .gal .plate:not(.main){background:var(--st-plate2);box-shadow:none}
@S .info .eyb{font:600 1rem var(--hd-hand)}
@S .info h1{font-size:clamp(2.25rem,4.6vw,3.5rem);letter-spacing:-.025em;line-height:1.05}
@S .pdx .cost{font:800 1.75rem var(--font)}
@S .pill span{border:2px solid var(--st-ink);border-radius:var(--hd-wob);font:700 .9375rem var(--font)}
@S .pill:has(input:checked) span{background:var(--st-marker);color:var(--st-ink)}
@S .qty,@S .lq{border:2px solid var(--st-ink);border-radius:var(--hd-wob);font-family:var(--font)}
@S .buyrow .btn{font:800 1rem var(--font)}
@S .pdx .lede{color:var(--st-muted);font-size:1.0625rem}
@S .acc summary{font:800 1.0625rem var(--font)}
@S .acc,@S .accs{border-color:var(--st-line);border-style:dashed}
@S .rel{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-top:3.5rem}
@S .rel h2{margin-bottom:1.25rem;font-size:clamp(1.5rem,3vw,2.25rem)}
@S .rc h3{font:800 1.125rem/1.2 var(--font)}
@S .rc .plate{background:var(--st-plate3)}
@S .cartx{gap:2.5rem}
@S .th{border-bottom:2px dashed var(--st-line);font:600 1rem var(--hd-hand);letter-spacing:0;text-transform:none}
@S .line{border-color:var(--st-line);border-style:dashed}
@S .line .rt b{font:800 1.25rem/1.15 var(--font)}
@S .line .plate{background:var(--st-plate1)}
@S .sumpanel{padding:1.5rem;border:2px solid var(--st-ink);border-radius:var(--hd-wob);background:var(--st-surface)}
@S .sumtot span,@S .sumtot b{font:800 1.5rem var(--font)}
@S .sf{width:100%;max-width:none;margin:3.5rem 0 0;padding:0 var(--gutter) 2rem;background:none;color:var(--st-ink)}
@S .fg{width:100%;max-width:var(--wide);margin-inline:auto;padding:1.5rem 0 2rem;border-top:2px dashed var(--st-line)}
@S .fh{font:800 1.125rem/1.2 var(--font)}
@S .fc,@S .fs{color:var(--st-muted);font:600 .9375rem var(--font)}
@S .fs{width:100%;max-width:var(--wide);margin-inline:auto;border-top:2px dashed var(--st-line)}
@S .nlf{border:2px solid var(--st-ink);border-radius:var(--hd-wob);color:var(--st-muted);font:600 .9375rem var(--font)}
@media(max-width:820px){
@S .sp{grid-template-columns:minmax(0,1fr);align-items:start}
@S .hd-mini{width:9.5rem}
@S .sp .hd-sub{flex-direction:row;align-items:center;flex-wrap:wrap}
}
@media(max-width:40rem){
@S .sh{grid-template-columns:2.5rem minmax(0,1fr) auto;grid-template-areas:"bg wm tools";column-gap:.5rem;padding:.75rem 0}
@S .wm{font-size:1.375rem;justify-self:center}
@S .sh .bg{display:block}
@S .sh nav{display:none}
@S .sh:has(.bg[open]) nav{display:flex;border-bottom:2px dashed var(--st-line);background:var(--st-bg)}
}
`

const handCountdownCSS = `
@C{--cd-pad:var(--gutter);--cd-t-cap:1rem;--cd-track:0;--cd-t-clock:clamp(2.25rem,5vw,3.75rem);background:transparent}
@C .cd-ebar{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 2rem;padding:1rem var(--gutter);border-bottom:2px dashed var(--st-line);background:transparent}
@C .cd-mono{gap:.6rem}
@C .cd-mono svg{width:2rem;height:2rem;color:var(--st-ink)}
@C .cd-mono span{font:800 1.375rem/1 var(--font);letter-spacing:-.02em;text-transform:none;color:var(--st-ink)}
@C .cd-elinks{margin-left:auto;gap:.25rem}
@C .cd-elinks a{padding:.3rem .75rem;border-radius:var(--hd-wob);font:700 .9375rem/1.3 var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted);box-shadow:none}
@C .cd-elinks a[aria-current]{color:var(--st-ink);background:linear-gradient(transparent 40%,var(--st-marker) 40% 84%,transparent 84%)}
@C .cd-ebar .btn{min-height:0;padding:.55rem 1.1rem;font:800 .9375rem/1 var(--font)}
@C .cd-dots{display:none}
@C .cd-mast{align-items:flex-start;gap:1.5rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:clamp(2rem,5vw,4rem) 0 3rem}
@C .hd-cd{display:grid;grid-template-columns:minmax(0,7fr) minmax(0,4fr);gap:clamp(1.5rem,4vw,3.5rem);align-items:center}
@C .hd-cd .hd-aside{max-width:22rem;justify-self:center}
@C .hd-cd .hd-sheet{transform:rotate(-1.5deg)}
@C .hd-cd .clk{grid-column:1/-1;max-width:none;margin-top:.5rem}
@C .hd-when{margin-top:1.25rem;font:800 1.25rem/1.4 var(--font)}
@C .lede{max-width:34rem;color:var(--st-muted);font-size:1.1875rem;font-style:normal;line-height:1.55}
@C .clk{width:100%;margin-top:1rem}
@C .when{order:2;margin-top:.75rem;font:600 1rem var(--hd-hand);font-style:normal;color:var(--st-muted)}
@C .clock{--cd-cell:1.25rem;display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:1rem;max-width:44rem;padding:0;border:0}
@C .clock>div{padding:1rem .5rem;border:2px solid var(--st-ink);border-radius:var(--hd-wob);background:var(--st-surface);text-align:left;padding-left:1.1rem}
@C .clock>div:nth-child(even){border-radius:var(--hd-wob2);border-style:dashed;background:transparent}
@C .clock>div:first-child{background:linear-gradient(transparent 0,transparent 0),var(--st-marker)}
@C .clock>div+div::before{display:none}
@C .clock b{font:800 var(--cd-t-clock)/1 var(--font);letter-spacing:-.03em;color:var(--st-ink)}
@C .clock span{margin-top:.35rem;font:600 1rem var(--hd-hand);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .clock>div:first-child span{color:var(--st-ink)}
@C .cd-begin{display:none}
@C .cd-ch{width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:2.5rem 0 3rem;gap:1.5rem clamp(2rem,6vw,5rem);border-top:2px dashed var(--st-line);grid-template-columns:minmax(0,4fr) minmax(0,7fr)}
@C .cd-ch.first{border-top:2px dashed var(--st-line)}
@C .cd-side .lbl{font:600 1rem var(--hd-hand);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-side h2,@C h1.cd-t{font-size:clamp(1.75rem,3.2vw,2.5rem);letter-spacing:-.02em;line-height:1.1}
@C .sched .row{padding:1rem 0;border-bottom:2px dashed var(--st-line)}
@C .sched .row:last-child{border-bottom:2px dashed var(--st-line)}
@C .rows{border-top:0}
@C .sched .t{font:800 1rem var(--font);letter-spacing:0;text-transform:none;font-variant-numeric:tabular-nums;color:var(--st-link)}
@C .sched .rt b{font:800 1.375rem/1.2 var(--font);letter-spacing:-.01em}
@C .sched .rt small{margin-top:.25rem;color:var(--st-muted);font-size:1rem;font-style:normal}
@C .sched .meta{font:600 1rem var(--hd-hand);letter-spacing:0;text-transform:none}
@C .btn.lg{min-height:3.25rem;padding:.8rem 1.75rem;font:800 1.125rem/1.1 var(--font)}
@C .fld .lbl{font:600 1rem var(--hd-hand);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .inp{border:2px solid var(--st-ink);border-radius:var(--hd-wob);background:var(--st-surface);padding-inline:1rem;color:var(--st-muted)}
@C .cd-choice{border:2px dashed var(--st-line);background:none;border-radius:var(--hd-wob)}
@C .cd-choice b{font:800 1.375rem/1.2 var(--font)}
@C .cd-choice[aria-pressed=true]{border:2px solid var(--st-ink);background:var(--st-marker)}
@C .cd-sign{align-items:flex-start;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:2.5rem 0 2rem;border-top:2px dashed var(--st-line);text-align:left}
@C .cd-sign svg{display:none}
@C .cd-sign b{font:800 clamp(1.75rem,3vw,2.5rem)/1.1 var(--font);font-style:normal;letter-spacing:-.02em}
@C .cd-sign span,@C .cd-foot{font:600 1rem var(--hd-hand);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-foot{width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:1.25rem 0 3rem;border-top:2px dashed var(--st-line)}
@media(max-width:820px){
@C .hd-cd{grid-template-columns:minmax(0,1fr)}
@C .hd-cd .hd-aside{order:3;max-width:18rem;justify-self:start}
@C .cd-ch{grid-template-columns:minmax(0,1fr);gap:1.25rem;padding:2rem 0 2.5rem}
@C .clock{grid-template-columns:repeat(2,minmax(0,1fr))}
@C .cd-elinks{margin-left:0}
}
`

const handContentCSS = `
@st .pl [fill^="url(#h"]{display:none}
@st .pl .mu{mix-blend-mode:normal}
@st .pl .xw{fill:var(--st-ink)}
@st .pl .wm{font-family:var(--font);font-weight:800;letter-spacing:-.02em;text-transform:none}
@st .pl .sx{font-family:var(--font);font-weight:800}
@st .pl[data-art=cv]{--q0:var(--st-plate2);--q1:var(--st-plate1);--q2:var(--st-plate3);--q3:var(--st-ink);--q4:var(--st-bg);--ql:var(--st-bg);--qd:var(--st-deep);--pp:var(--st-bg);--pt0:var(--st-plate1);--pt2:var(--st-plate3);--o0:var(--st-ink);--o1:var(--st-ink);--o2:var(--st-ink)}
@B .bh{display:block;padding:clamp(2.5rem,6vw,4.5rem) 0 1.5rem}
@B .hd-bh .hd-note{margin-bottom:1rem}
@B .hd-bh h1{display:block;margin:0;font-family:var(--font)}
@B .hd-bh .lede{display:block;max-width:34rem;margin-top:1.5rem;color:var(--st-muted);font:500 1.1875rem/1.55 var(--font);letter-spacing:0}
@B .fr{gap:clamp(1.5rem,4vw,3.5rem);margin-top:1.5rem;padding:1.25rem;border:2px solid var(--st-ink);border-radius:var(--hd-wob);background:var(--st-surface)}
@B .fr .pl{aspect-ratio:12/7;border-radius:var(--hd-wob2);border:2px dashed var(--st-line)}
@B .fr .ft{padding-top:0;border-top:0}
@B .fr h2{max-width:none;font-size:clamp(1.5rem,2.8vw,2.25rem);line-height:1.12;letter-spacing:-.02em}
@B .fr .deck{max-width:26rem;margin-top:.75rem;color:var(--st-muted);font:500 1.125rem/1.55 var(--font)}
@B .mr{display:flex;align-items:center;gap:.5rem;margin-bottom:.5rem;color:var(--st-muted);font:600 1rem var(--hd-hand);letter-spacing:0;text-transform:none}
@B .mr .more{display:none}
@B .sq{border:2px solid var(--st-ink);border-radius:var(--hd-wob);background:none;color:var(--st-ink)}
@B .sq:hover{background:var(--st-marker)}
@B .cnt2{font:600 1rem var(--hd-hand);letter-spacing:0;color:var(--st-muted)}
@B .idx{margin-top:2.5rem}
@B .stat{padding:0 0 .75rem;border-bottom:0;font:600 1.25rem var(--hd-hand);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@B .stat b{color:var(--st-ink);font-weight:800}
@B .tools{margin-top:0;padding:.75rem 0;border-top:2px dashed var(--st-line);border-bottom:2px dashed var(--st-line);justify-content:flex-start}
@B .ctl{height:auto;padding:.25rem .75rem;border:0;border-radius:var(--hd-wob);background:none;color:var(--st-ink);font:700 .9375rem var(--font)}
@B .ctl.srch{width:auto;margin-left:auto;color:var(--st-muted)}
@B .cards{margin-top:1.5rem;gap:1.75rem}
@B .story{padding:1rem;border:2px solid var(--st-ink);border-radius:var(--hd-wob);background:var(--st-surface)}
@B .story:nth-child(even){border-radius:var(--hd-wob2);border-style:dashed}
@B .story .pl,@B .cards .pl{border-radius:var(--hd-wob2)}
@B .story :is(h2,h3){max-width:none;margin-top:1rem;font:800 1.375rem/1.15 var(--font);letter-spacing:-.015em}
@B .story .deck{color:var(--st-muted);font:500 1rem/1.5 var(--font)}
@B .bf{margin:3.5rem 0 0;padding:1.25rem 0 0;border-top:2px dashed var(--st-line);background:none;color:var(--st-muted);font:600 .9375rem var(--font)}
@B .bf>span{color:var(--st-ink);font:800 1.125rem var(--font)}
@B .bf a:hover{color:var(--st-link)}
@st .app:has(.bp) .tb,@st .app:has(.ps) .tb,@st .app:has(.bl) .tb{position:relative;height:auto;padding:1rem var(--gutter);align-items:center;gap:.5rem 2rem;border-bottom:2px dashed var(--st-line);background:transparent}
@st .app:has(.bp) .tb .brand span,@st .app:has(.ps) .tb .brand span{font:800 1.375rem/1 var(--font);letter-spacing:-.02em;text-transform:none}
@st .app:has(.bp) .tb nav a,@st .app:has(.ps) .tb nav a{height:auto;padding:.3rem .75rem;border:0;border-radius:var(--hd-wob);background:none;font:700 .9375rem/1.3 var(--font);color:var(--st-muted)}
@st .app:has(.bp) .tb nav a.on,@st .app:has(.ps) .tb nav a.on{color:var(--st-ink);background:linear-gradient(transparent 40%,var(--st-marker) 40% 84%,transparent 84%)}
@st .app:has(.ps) .tb .brand{margin-right:0}
@st .app:has(.bp) .mn,@st .app:has(.ps) .mn,@st .app:has(.bl) .mn{padding:0 var(--gutter) 4rem}
@B{max-width:var(--wide)}
@B .ah{align-items:flex-start;padding-top:clamp(2.5rem,6vw,4rem);text-align:left}
@B .ah h1{max-width:none;font:800 clamp(2.25rem,5vw,4rem)/1.05 var(--font);letter-spacing:-.025em}
@B .ah .eyb{font:600 1rem var(--hd-hand)}
@B .ar>.pl{max-width:none;aspect-ratio:16/7;border-radius:var(--hd-wob)}
@B .bdy{grid-template-columns:minmax(0,3fr) minmax(0,34em) minmax(0,3fr);column-gap:clamp(1.5rem,5vw,4rem)}
@B .side{justify-self:start;grid-column:1;width:100%;max-width:12rem;font:600 .9375rem var(--font)}
@B .side>div{border-top:2px dashed var(--st-line)}
@B .side dt{font-weight:800}
@B .copy p{margin-top:1.25rem;font:500 1.125rem/1.7 var(--font);text-wrap:pretty}
@B .copy .note{font-style:normal;font-size:1.125rem;color:var(--st-ink);padding:.75rem 1rem;border-left:3px solid var(--st-link);background:linear-gradient(var(--st-marker),var(--st-marker)) 0 0/100% 100% no-repeat}
@B .copy h2{margin-top:2.5rem;margin-bottom:.75rem;font:800 clamp(1.5rem,3vw,2rem)/1.15 var(--font);letter-spacing:-.02em}
@B .fig .pl{border-radius:var(--hd-wob2)}
@B .fig figcaption{font:600 1rem var(--hd-hand);color:var(--st-muted)}
@B .toc{height:3rem;margin:0 0 2rem;padding-inline:0;border-color:var(--st-line);border-style:dashed;font:700 .9375rem var(--font)}
@B .thread h2{font:800 1.5rem var(--font)}
@st .app .ps{max-width:var(--wide);margin-inline:auto}
@P .pfh{display:grid}
@P.cs .pfh{padding-top:clamp(2.5rem,5vw,4rem)}
@P h1.display{max-width:none;font-size:clamp(2.5rem,6vw,5rem);line-height:1.04;letter-spacing:-.025em}
@P .pfd{margin-top:1.5rem}
@P .cnt{max-width:34rem;color:var(--st-muted);font:500 1.1875rem/1.55 var(--font)}
@P.cs .dsc .cnt{color:var(--st-ink)}
@P.cs .hero-plate .pl{border-radius:var(--hd-wob)}
@P .pair .pl{border-radius:var(--hd-wob2)}
@P .hd-copy .btn{margin-top:1.5rem}
@P .work{gap:3rem 1.75rem;margin-top:1rem;align-items:start}
@P .tile{padding:1rem;border:2px solid var(--st-ink);border-radius:var(--hd-wob);background:var(--st-surface)}
@P .tile:nth-child(even){border-radius:var(--hd-wob2);border-style:dashed}
@P .tile .pl{aspect-ratio:3/2;border-radius:var(--hd-wob2);border:0}
@P .tile h2{margin-top:1rem;font:800 1.5rem/1.1 var(--font);letter-spacing:-.015em}
@P .tile p{max-width:none;margin-top:.35rem;color:var(--st-muted);font-size:1rem;line-height:1.5}
@P .tile .stamp{margin-top:.5rem;font:600 1rem var(--hd-hand);color:var(--st-muted)}
@P .pff{margin:3.5rem 0 0;padding:1.25rem 0 3rem;background:none;color:var(--st-muted);border-top:2px dashed var(--st-line)}
@P .pff .fw{display:none}
@P .pff .fl{margin-top:0;font:600 .9375rem var(--font)}
@P .pff a,@P .pff .fl span{color:var(--st-muted)}
@P .pff a:hover{color:var(--st-link)}
@P .wd{display:none}
@P .facts>div{border-bottom:2px dashed var(--st-line)}
@P .facts dt{font:600 1rem var(--hd-hand);color:var(--st-muted)}
@P .facts dd{font:800 1.375rem/1.2 var(--font)}
@P .tags li{border-radius:var(--hd-wob);background:none;box-shadow:inset 0 0 0 2px var(--st-line);font-family:var(--font)}
@media(max-width:820px){
@B .bdy{display:flex;flex-direction:column;gap:1.5rem}
@B .side{max-width:34em}
@B .fr .pl{aspect-ratio:4/3}
}
`

const handGameCSS = `
@st .ph.hd-ph{padding:clamp(2rem,5vw,3.5rem) 0 1.5rem;border-bottom:2px dashed var(--st-line)}
@st .hd-ph .sub{max-width:30rem;margin:1rem 0 0;color:var(--st-muted);font:500 1.125rem/1.55 var(--font)}
@st .gm{gap:clamp(1.5rem,4vw,3rem)}
@st .cell{border:2px solid var(--st-ink);border-radius:var(--hd-wob);background:var(--st-surface);box-shadow:none}
@st .cell:nth-child(even){border-radius:var(--hd-wob2);border-style:dashed}
@st .cell.lit{background:var(--st-marker);border-style:solid}
@st .hud{border-top:2px dashed var(--st-line)}
@st .hud .row{border-bottom:2px dashed var(--st-line)}
@st .lbl.lbl{font:600 1rem var(--hd-hand)}
@st .hud .big{font:800 2.25rem/1 var(--font);letter-spacing:-.02em;font-variant-numeric:lining-nums tabular-nums}
@st .num{font-family:var(--font)}
@st .rank{font:700 .9375rem var(--font)}
@st .bar,@st .ctl .bar{height:.75rem;border:2px solid var(--st-ink);border-radius:var(--hd-wob);background:var(--st-surface)}
@st .bar i{border-radius:var(--hd-wob);background:var(--st-marker)}
@st .rows,@st .ctl .rows{border-top-color:var(--st-line)}
@st .row{border-bottom:2px dashed var(--st-line)}
@st .row .rt b{font:800 1.375rem/1.15 var(--font);letter-spacing:-.01em}
@st .gcab{border:2px solid var(--st-ink);border-radius:var(--hd-wob);box-shadow:none;background:var(--st-surface)}
@st .gcard{border:2px dashed var(--st-line);border-radius:var(--hd-wob2);background:none;box-shadow:none}
@st .gbar{border-radius:var(--hd-wob);box-shadow:none;background:var(--st-line)}
@st .gbar i{background:var(--st-ink)}
`
