package ui

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Botanical (Mycelium, Aesop's paper-and-glass calm): cream paper under a faint grain, a light serif the size of a poster, one specimen
// drawn in wobbly ink on a sage blob that runs off the page, a second blob of clay behind the words, round pill buttons, and a closing
// band that turns to forest with gold branching lines. Every plant is drawn here, never picked from a set: a stem, leaves that sit on it at
// angles the brand's seed chooses, and a faint second pen stroke beside each line. Recipe: design/mock-references/art-styles.md section 5
// (tactile print); references: fable-25.netlify.app/mycelium, aesop.com.
func init() {
	registerStyle(artStyle{
		ID:     "botanical",
		Tokens: botanicalTokens,
		CSS:    botanicalCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   (*mockCtx).botLandingHero,
			"shop":      (*mockCtx).botShopHero,
			"countdown": (*mockCtx).botCountdownHero,
			"blog":      (*mockCtx).botBlogHero,
			"portfolio": (*mockCtx).botPortfolioHero,
			"game":      (*mockCtx).botGameHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "not the style's: the shop's calm flavour and the blog's paper flavour draw their own chrome (pager, filter chevrons, newsletter go-arrow) that the house look draws as other flavours; no hero, button or link of this style adds an arrow",
			slopTilt:   "the specimen's caption tag sits at a slight angle, as a label pinned to a plate would; the shop's product drawings and the blog's and portfolio's plate art carry rotated shapes in the template's own inline SVG",
		},
	})
}

// ---------- tokens ----------

// botanicalTokens: the paper is the project's page, the ink its text (the forest), the action its primary as a clay tone, and the foliage
// its secondary with the saturation held down so a leaf is a leaf whatever hue the project chose. The forest band is the secondary's hue
// at lightness .15 with the paper as its text; the gold is the accent pulled until it shows on that band.
func botanicalTokens(th rolecontext.MockTheme) styleTokens {
	t := baseTokens(th)
	t.Bg, t.Surface = th.Background, th.Surface
	if rolecontext.Contrast(t.Surface, t.Bg) < 1.03 {
		t.Surface = mix(t.Bg, "#ffffff", .5)
	}
	t.Ink = holdOn(th.Text, 7, t.Bg, t.Surface)
	t.Line = mix(t.Bg, t.Ink, .22)
	clay := holdOn(th.Primary, styleTextRatio, t.Bg, t.Surface)
	h, s := botFoliage(th)
	moss := holdOn(hexOfHSL(h, s, .38), styleTextRatio, t.Bg, t.Surface)
	berry := holdOn(th.Accent, styleTextRatio, t.Bg, t.Surface)
	t.Muted = holdOn(th.Muted, 4.8, t.Bg, t.Surface, mix(t.Bg, moss, .26), mix(t.Bg, clay, .15), mix(t.Bg, t.Ink, .06))
	t.Action, t.A1, t.A2, t.A3 = clay, clay, moss, berry
	t.Link = holdOn(clay, 5.3, t.Bg, t.Surface, mix(t.Bg, clay, .2), mix(t.Bg, moss, .26), mix(t.Bg, t.Ink, .08))
	forest := hexOfHSL(h, s, .15)
	for l := .15; rolecontext.Contrast(t.Bg, forest) < 8 && l > .03; l -= .01 {
		forest = hexOfHSL(h, s, l)
	}
	gold := holdOn(th.Accent, 4.5, forest)
	if rolecontext.Contrast(gold, forest) < 4.5 {
		gold = holdOn(mix(th.Accent, "#ffffff", .3), 4.5, forest)
	}
	t.Extra = map[string]string{
		"forest":  forest,
		"gold":    gold,
		"on-for2": holdOn(mix(t.Bg, forest, .3), styleTextRatio, forest),
		"sage":    mix(t.Bg, moss, .26),
		"peach":   mix(t.Bg, clay, .15),
		"sand":    mix(t.Bg, t.Ink, .06),
		"leaf":    mix(t.Bg, moss, .5),
		"leaf2":   mix(t.Bg, moss, .28),
		"speck":   mix(t.Bg, clay, .4),
	}
	return t.finish()
}

// botFoliage is the hue and saturation of every leaf: the style defines it, because a plant drawn in a project's blue is no longer a plant.
// A project colour already in the greens (70 to 170 degrees) lends its own hue; any other project gets a sage of 105 degrees.
func botFoliage(th rolecontext.MockTheme) (h, s float64) {
	for _, hex := range []string{th.Secondary, th.Primary, th.Accent} {
		if ph, ps, _ := hslOf(hex); ps >= .15 && ph*360 >= 70 && ph*360 <= 170 {
			return ph, min(max(ps, .22), .4)
		}
	}
	return 105.0 / 360, .3
}

// ---------- the specimen ----------

type botPen struct {
	seed uint32
	n    int
}

func (p *botPen) j(amp float64) float64 {
	p.n++
	return seedFloat(p.seed, fmt.Sprint("b", p.n), -amp, amp)
}

// botLeaf is a leaf: a lens from its base to its tip, bowed a little to one side.
func botLeaf(p *botPen, x, y, ang, length, width float64) (outline, rib string) {
	a := ang * math.Pi / 180
	ux, uy := math.Cos(a), math.Sin(a)
	px, py := -uy, ux
	tx, ty := x+ux*length, y+uy*length
	w1, w2 := width+p.j(width*.15), width+p.j(width*.15)
	c1x, c1y := x+ux*length*.45+px*w1, y+uy*length*.45+py*w1
	c2x, c2y := x+ux*length*.45-px*w2, y+uy*length*.45-py*w2
	outline = fmt.Sprintf("M%.1f %.1fQ%.1f %.1f %.1f %.1fQ%.1f %.1f %.1f %.1fZ", x, y, c1x, c1y, tx, ty, c2x, c2y, x, y)
	rib = fmt.Sprintf("M%.1f %.1fQ%.1f %.1f %.1f %.1f", x, y, x+ux*length*.5+p.j(2), y+uy*length*.5+p.j(2), x+ux*length*.86, y+uy*length*.86)
	return
}

type botKind struct {
	stems       int
	leafLen     float64
	leafW       float64
	pairs       int
	tip         string
	opposite    bool
	spread      float64
	leafClasses [2]string
}

var botKinds = [3]botKind{
	{stems: 3, leafLen: 78, leafW: 17, pairs: 6, tip: "berry", opposite: false, spread: 52, leafClasses: [2]string{"lf", "lf2"}},
	{stems: 4, leafLen: 104, leafW: 9, pairs: 3, tip: "ear", opposite: false, spread: 18, leafClasses: [2]string{"lf2", "lf"}},
	{stems: 3, leafLen: 56, leafW: 27, pairs: 5, tip: "flower", opposite: true, spread: 62, leafClasses: [2]string{"lf", "lf2"}},
}

// botSpecimen is one plant on a plate, three kinds picked by the brand's seed: a branch with berries, grass with seed heads, a round-
// leaved plant with flowers. Each line is drawn twice, the second pass pale and a few units aside.
func (c *mockCtx) botSpecimen() string {
	seed := brandSeed(c.spec.Brand)
	p := &botPen{seed: seed}
	k := botKinds[seedPick(seed, "kind", 3)]
	var b strings.Builder
	b.WriteString(`<svg class="bt-plant" viewBox="0 0 400 440" aria-hidden="true" focusable="false">`)
	b.WriteString(`<ellipse class="gr" cx="200" cy="404" rx="150" ry="14"/>`)
	draw := func(class, d string) {
		fmt.Fprintf(&b, `<path class="g" d="%s" transform="translate(3 2)"/><path class="%s" d="%s"/>`, d, class, d)
	}
	for i := range k.stems {
		f := float64(i) - float64(k.stems-1)/2
		x0 := 200 + f*46 + p.j(8)
		top := 70 + math.Abs(f)*52 + p.j(18)
		x1 := x0 + f*22 + p.j(8)
		stem := fmt.Sprintf("M%.1f 404C%.1f 330 %.1f 250 %.1f %.1f", x0, x0+p.j(36), x1+p.j(36), x1, top)
		draw("s", stem)
		for q := 0; q < k.pairs; q++ {
			t := .22 + .68*float64(q)/float64(k.pairs)
			x := x0 + (x1-x0)*t*t*(3-2*t) + p.j(2)
			y := 404 - (404-top)*t
			scale := 1 - .45*t
			for side := range 2 {
				if !k.opposite && side == 1 && q%2 == 0 || !k.opposite && side == 0 && q%2 == 1 {
					continue
				}
				ang := -90 - k.spread + float64(side)*2*k.spread + p.j(9)
				if k.opposite {
					ang = -90 - k.spread*(.7+.3*t) + float64(side)*2*k.spread*(.7+.3*t) + p.j(7)
				}
				out, rib := botLeaf(p, x, y, ang, k.leafLen*scale+p.j(8), k.leafW*scale)
				fmt.Fprintf(&b, `<path class="%s" d="%s"/>`, k.leafClasses[(q+side)%2], out)
				draw("s", out)
				fmt.Fprintf(&b, `<path class="s v" d="%s"/>`, rib)
			}
		}
		switch k.tip {
		case "berry":
			for m := range 3 {
				ang := (-90 + float64(m-1)*50) * math.Pi / 180
				bx, by := x1+math.Cos(ang)*20+p.j(3), top+math.Sin(ang)*20-8+p.j(3)
				fmt.Fprintf(&b, `<circle class="fr" cx="%.1f" cy="%.1f" r="%.1f"/><circle class="g" cx="%.1f" cy="%.1f" r="%.1f" transform="translate(2 2)"/>`, bx, by, 9+p.j(1.5), bx, by, 9+p.j(1.5))
				fmt.Fprintf(&b, `<path class="s" d="M%.1f %.1fL%.1f %.1f"/>`, x1, top, bx, by)
			}
		case "ear":
			ex, ey := x1, top-34
			d := fmt.Sprintf("M%.1f %.1fC%.1f %.1f %.1f %.1f %.1f %.1fC%.1f %.1f %.1f %.1f %.1f %.1fZ", x1, top+6, x1-17, top-10, x1-14, top-48, ex+p.j(2), ey-14, x1+14, top-46, x1+17, top-10, x1, top+6)
			fmt.Fprintf(&b, `<path class="fr" d="%s"/>`, d)
			draw("s", d)
			for m := range 4 {
				y := top - 6 - float64(m)*12
				fmt.Fprintf(&b, `<path class="s v" d="M%.1f %.1fl12 -6M%.1f %.1fl-12 -6"/>`, x1, y, x1, y)
			}
		default:
			cx, cy := x1, top-18
			for m := range 7 {
				out, _ := botLeaf(p, cx, cy, float64(m)*360/7+p.j(6), 30+p.j(4), 11)
				fmt.Fprintf(&b, `<path class="fr" d="%s"/>`, out)
			}
			fmt.Fprintf(&b, `<circle class="ct" cx="%.1f" cy="%.1f" r="9"/>`, cx, cy)
			draw("s", fmt.Sprintf("M%.1f %.1fa9 9 0 1 0 .1 0", cx-9, cy))
		}
	}
	for m := range 9 {
		fmt.Fprintf(&b, `<circle class="sp" cx="%.1f" cy="%.1f" r="%.1f"/>`, 40+seedFloat(seed, fmt.Sprint("x", m), 0, 320), 40+seedFloat(seed, fmt.Sprint("y", m), 0, 360), 1.6+seedFloat(seed, fmt.Sprint("r", m), 0, 2))
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// botBranches is the gold branching line the forest band is drawn with, as a tile.
func botBranches(gold string) string {
	return dataURI(fmt.Sprintf(`<svg xmlns='http://www.w3.org/2000/svg' width='360' height='240' viewBox='0 0 360 240'><g fill='none' stroke='%s' stroke-width='1.4' stroke-linecap='round' opacity='.55'><path d='M0 200C60 190 90 150 140 120S230 70 270 20'/><path d='M140 120C150 90 178 74 214 70'/><path d='M90 160C110 168 140 166 164 150'/><path d='M200 90C230 100 262 96 292 76'/><path d='M270 20C290 26 316 24 340 8'/><path d='M60 188C58 214 72 230 96 240'/></g><g fill='%s' opacity='.55'><circle cx='214' cy='70' r='3'/><circle cx='164' cy='150' r='3'/><circle cx='292' cy='76' r='3'/><circle cx='340' cy='8' r='3'/></g></svg>`, gold, gold))
}

// ---------- the headline ----------

// botHeadline sets the page's one h1 in the light serif, its last word in the clay accent. A long headline is set smaller.
func botHeadline(class, text string) string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return `<h1 class="` + class + `"></h1>`
	}
	scale := 1.0
	switch n := utf8.RuneCountInString(text); {
	case n > 70:
		scale = .6
	case n > 48:
		scale = .72
	case n > 32:
		scale = .86
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<h1 class="%s" style="--bt-k:%g">`, class, scale)
	for i, w := range words {
		if i > 0 {
			b.WriteByte(' ')
		}
		if i == len(words)-1 && len(words) > 1 {
			fmt.Fprintf(&b, `<span class="ac">%s</span>`, esc(w))
		} else {
			b.WriteString(esc(w))
		}
	}
	b.WriteString(`</h1>`)
	return b.String()
}

// ---------- heroes ----------

func (c *mockCtx) botFigure(caption, class string) string {
	tag := ""
	if caption != "" {
		tag = `<figcaption class="bt-tag">` + esc(caption) + `</figcaption>`
	}
	return `<figure class="bt-fig` + class + `"><div class="bt-blob">` + c.botSpecimen() + `</div>` + tag + `</figure>`
}

func botKick(text string) string {
	if text == "" {
		return ""
	}
	return `<p class="bt-kick"><i aria-hidden="true"></i>` + esc(text) + `</p>`
}

func (c *mockCtx) botLandingHero() string {
	s := c.scr
	return `<header class="bt-hero" data-k="hero"><div class="bt-copy">` + botKick(s.Eyebrow) + botHeadline("bt-h1", s.Headline) +
		pText(s.Tagline, "lede") + `<div class="bt-act">` + c.ctaButton("lg") + `</div></div>` + c.botFigure(c.spec.Brand, "") + `</header>`
}

func (c *mockCtx) botShopHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="sp bt-shead" data-k="header"><div class="bt-copy">` + botKick(s.Eyebrow) + botHeadline("bt-h1 bt-h1s", s.Headline) + pText(s.Tagline, "sub"))
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(`<div class="bt-act">` + c.screenLink("link", cart, esc(s.Cta)) + `</div>`)
		} else {
			fmt.Fprintf(&b, `<div class="bt-act"><span class="link">%s</span></div>`, esc(s.Cta))
		}
	}
	b.WriteString(`</div>` + c.botFigure("", " bt-mini") + `</header>`)
	return b.String()
}

func (c *mockCtx) botCountdownHero() string {
	s := c.scr
	t := c.countdownTarget()
	h1 := botHeadline("bt-h1", s.Headline)
	if a, b, ok := splitNames(s.Headline); ok {
		h1 = botHeadline("bt-h1", a+" & "+b)
	}
	when := t.Format("2 January 2006")
	caption := ""
	if place(s.Tagline) {
		when += " · " + s.Tagline
		caption = s.Tagline
	}
	var b strings.Builder
	b.WriteString(`<header class="cd-mast bt-cd" data-k="hero"><div class="bt-copy">` + botKick(s.Eyebrow) + h1 + `<p class="bt-when">` + esc(when) + `</p>`)
	if s.Tagline != "" && !place(s.Tagline) {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(`</div>` + c.botFigure(caption, " bt-mini") + c.cdClock(c.cdLook(), t) + `</header>`)
	return b.String()
}

func (c *mockCtx) botBlogHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="bh bt-bh" data-k="header">` + botKick(s.Eyebrow) + botHeadline("bt-h1 bt-h1m", s.Headline) + pText(s.Tagline, "lede"))
	if len(s.Items) < 3 && s.Cta != "" {
		fmt.Fprintf(&b, `<div class="acts-row"><button type="button" class="btn ghost chip">%s</button></div>`, esc(s.Cta))
	}
	b.WriteString(`</header>`)
	return b.String()
}

func (c *mockCtx) botPortfolioHero() string {
	s := c.scr
	return `<header class="pfh bt-hero bt-phero" data-k="header"><div class="bt-copy">` + botKick(s.Eyebrow) + botHeadline("bt-h1", s.Headline) + pText(s.Tagline, "lede") + ghostIf(s.Cta) + `</div>` + c.botFigure("", "") + `</header>`
}

func (c *mockCtx) botGameHero() string {
	s := c.scr
	return `<header class="ph bt-ph" data-k="header"><div class="bt-copy">` + botKick(s.Eyebrow) + botHeadline("bt-h1 bt-h1m", s.Headline) + pText(s.Tagline, "sub") + `</div></header>`
}

// ---------- the stylesheet ----------

func botanicalCSS(c *mockCtx) string {
	k := 1
	if n := len(c.scr.Items); n > 1 {
		k = min(3, n-1)
	}
	t := c.tok
	css := botBaseCSS + botLandingCSS + botShopCSS + botCountdownCSS + botContentCSS + botGameCSS
	return strings.NewReplacer(
		"@GRAIN", grainLayer("@st::after", .9, 2, .09, mix(t.Ink, t.Bg, .25), "multiply"),
		"@SERIF", fontStacks["serif"], "@SANS", fontStacks["sans"],
		"@BRANCH", botBranches(t.Extra["gold"]),
		"@L", "@st .app[data-fl]", "@S", "@st .shop[data-flavour]", "@C", "@st .cd[data-look]", "@B", "@st .app .bp", "@P", "@st .app .ps", "@K", fmt.Sprint(k),
	).Replace(css) + c.botPlateInks()
}

func (c *mockCtx) botPlateInks() string {
	var b strings.Builder
	b.WriteString(`@st .blog svg,@st .pf svg{`)
	for i, g := range []string{"sage", "peach", "sand", "leaf2", "sage", "peach", "sand", "leaf2", "sage"} {
		fmt.Fprintf(&b, "--gr%d:var(--st-%s);", i, g)
	}
	for i, s := range []string{"var(--st-a2)", "var(--st-ink)", "var(--st-a1)", "var(--st-leaf)", "var(--st-a2)", "var(--st-ink)", "var(--st-a3)", "var(--st-leaf)", "var(--st-ink)", "var(--st-a1)", "var(--st-bg)"} {
		fmt.Fprintf(&b, "--sh%d:%s;", i, s)
	}
	b.WriteString(`}`)
	return b.String()
}

const botBaseCSS = `
@st{--font:@SERIF;--bt-sans:@SANS;--r:999px;--r-sm:14px;--wide:76rem;--gutter:clamp(1.25rem,4vw,3rem);--bt-blob:63% 37% 54% 46%/55% 48% 52% 45%;--bt-blob2:40% 60% 38% 62%/52% 40% 60% 48%;--bt-blob3:55% 45% 62% 38%/42% 58% 42% 58%}
@GRAIN
@st .app,@st .app[data-fl],@st .shop[data-flavour]{background:transparent}
@st ::selection{background:var(--st-sage);color:var(--st-ink)}
@st a:focus-visible,@st button:focus-visible,@st summary:focus-visible{outline:2px solid var(--st-link);outline-offset:4px}
@st h1,@st h2,@st h3{font-family:var(--font);font-weight:400}
@st .eyb,@st .lbl,@st .lp-tag{font:500 .875rem/1.4 var(--bt-sans);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@st .lp-tag{padding:0;background:none}
@st .btn,@st .lpb{min-height:3rem;height:auto;padding:.8rem 1.75rem;border:0;border-radius:999px;background:var(--st-action);color:var(--st-on-action);font:600 .9375rem/1.1 var(--bt-sans);letter-spacing:.02em;box-shadow:none;filter:none}
@st .btn:hover,@st .lpb:hover{filter:none;background:var(--st-forest);color:var(--st-bg)}
@st .btn.ghost{background:transparent;color:var(--st-ink);box-shadow:inset 0 0 0 1.5px var(--st-ink)}
@st .btn.ghost:hover{background:var(--st-ink);color:var(--st-bg)}
@st .btn.lg{min-height:3.25rem;padding:.9rem 2rem;font-size:1rem}
@st .link{color:var(--st-link);font:600 .9375rem var(--bt-sans);text-decoration:underline;text-decoration-thickness:1px;text-underline-offset:.35em}
@st .tb{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 2rem;height:auto;min-height:0;padding:1.25rem var(--gutter);overflow:visible;mask:none;animation:none;border-bottom:0;background:transparent}
@st .tb .brand i{display:none}
@st .tb .brand span{white-space:normal;font:400 1.5rem/1 var(--font);letter-spacing:-.01em;color:var(--st-ink)}
@st .tb nav{margin-left:auto;gap:1.75rem;flex-wrap:wrap}
@st .tb nav a{height:auto;padding:.25rem 0;color:var(--st-ink);font:500 .9375rem/1.3 var(--bt-sans);letter-spacing:.01em}
@st .tb nav a:hover{color:var(--st-link)}
@st .tb nav a.on{color:var(--st-link);text-decoration:underline;text-decoration-thickness:1.5px;text-underline-offset:.5em}
@st .tb nav a.on::after{display:none}
@st .tbr{margin-left:0}
@st .mn{padding:0 var(--gutter) 4rem}
@st .page{max-width:var(--wide)}
@st .bt-h1{max-width:none;font-size:calc(clamp(2.75rem,.8rem + 6vw,6rem)*var(--bt-k,1));font-weight:400;line-height:.98;letter-spacing:-.025em;text-wrap:balance;overflow-wrap:anywhere}
@st .bt-h1 .ac{color:var(--st-link)}
@st .bt-h1m{font-size:calc(clamp(2.5rem,.8rem + 4.6vw,4.75rem)*var(--bt-k,1))}
@st .bt-h1s{font-size:calc(clamp(2.5rem,.8rem + 4.4vw,4.5rem)*var(--bt-k,1))}
@st .bt-kick{display:flex;align-items:center;gap:.9rem;margin:0 0 1.5rem;font:600 .8125rem/1.3 var(--bt-sans);letter-spacing:.16em;text-transform:uppercase;color:var(--st-link)}
@st .bt-kick i{flex:none;width:2.75rem;height:2px;background:var(--st-link)}
@st .bt-hero{position:relative;isolation:isolate;display:grid;grid-template-columns:minmax(0,7fr) minmax(0,6fr);gap:clamp(1.5rem,4vw,3.5rem);align-items:center;padding:clamp(1.5rem,4vw,3.5rem) 0 3rem}
@st .bt-hero::before{content:"";position:absolute;z-index:-1;left:calc(-1*var(--gutter) - 9rem);bottom:-5rem;width:34rem;aspect-ratio:1;border-radius:var(--bt-blob2);background:var(--st-peach)}
@st .bt-copy{min-width:0}
@st .bt-copy .lede{max-width:33rem;margin-top:1.5rem;color:var(--st-muted);font:400 clamp(1.0625rem,1rem + .35vw,1.25rem)/1.6 var(--bt-sans)}
@st .bt-act{margin-top:2rem}
@st .bt-fig{position:relative;margin:0}
@st .bt-blob{position:relative;width:calc(100% + var(--gutter) + 5rem);height:min(33rem,78vh);border-radius:var(--bt-blob);background:var(--st-sage);display:grid;grid-template-rows:minmax(0,1fr);grid-template-columns:minmax(0,1fr);place-items:end center;padding:2.5rem calc(var(--gutter) + 6rem) 1.25rem 3rem}
@st .bt-plant{width:100%;height:100%;min-height:0;overflow:visible}
@st .bt-plant path{fill:none;stroke:var(--st-ink);stroke-width:2.2;stroke-linecap:round;stroke-linejoin:round}
@st .bt-plant .lf{fill:var(--st-leaf)}
@st .bt-plant .lf2{fill:var(--st-leaf2)}
@st .bt-plant .fr{fill:var(--st-a1);stroke:var(--st-ink);stroke-width:2}
@st .bt-plant .ct{fill:var(--st-gold);stroke:var(--st-ink);stroke-width:2}
@st .bt-plant .g{opacity:.55;stroke-width:1.4;fill:none;stroke:var(--st-ink)}
@st .bt-plant .v{stroke-width:1.4;opacity:.7}
@st .bt-plant .gr{fill:var(--st-ink);opacity:.14}
@st .bt-plant .sp{fill:var(--st-a1);opacity:.55}
@st .bt-tag{position:absolute;right:calc(var(--gutter) + 6rem);bottom:1.25rem;max-width:70%;padding:.4rem 1rem;border-radius:999px;background:var(--st-surface);box-shadow:0 0 0 1px var(--st-line);color:var(--st-muted);font:400 .9375rem/1.3 var(--font);transform:rotate(-3deg)}
@media(max-width:820px){
@st .bt-hero{grid-template-columns:minmax(0,1fr);gap:1.5rem;padding-top:.5rem}
@st .bt-hero::before{left:-9rem;bottom:2rem;width:22rem}
@st .bt-fig{order:-1;margin:0 calc(-1*var(--gutter))}
@st .bt-blob{width:100%;height:16rem;padding:1.25rem 2rem .75rem 1.5rem;border-radius:var(--bt-blob3)}
@st .bt-tag{right:1.25rem;bottom:.75rem}
@S .bt-tag,@C .bt-tag{right:auto;left:1rem}
@st .tb nav{margin-left:0;gap:1.25rem}
}
`

const botLandingCSS = `
@L .lp-tb{padding:1.25rem var(--gutter)}
@L .lp-tb nav{margin:0 0 0 auto;flex:0 1 auto}
@L .lp-tb .tbr{display:none}
@L .lp-mn{padding:0 var(--gutter)}
@L .lp{gap:0;max-width:var(--wide)}
@L .lp>*+*{margin-top:0}
@L .lp-head{padding:clamp(2.5rem,6vw,5rem) 0 2rem;gap:1.25rem}
@L .lp-head h1{max-width:16ch;font-size:clamp(2.5rem,6vw,5rem);line-height:1;letter-spacing:-.025em;text-wrap:balance}
@L .lp-head .lede{max-width:34rem;color:var(--st-muted);font:400 1.1875rem/1.6 var(--bt-sans)}
@L .points{display:grid;grid-template-columns:repeat(@K,minmax(0,1fr));gap:2rem;margin-top:1.5rem}
@L .pt{display:block;min-height:0;padding:2rem 1.75rem 2.25rem;border-radius:var(--bt-blob3);border-radius:2rem 3.5rem 2rem 3rem/3rem 2rem 3.5rem 2rem;background:var(--st-sage)}
@L .pt:nth-child(3n+2){background:var(--st-peach);border-radius:3.5rem 2rem 3rem 2rem/2rem 3rem 2rem 3.5rem}
@L .pt:nth-child(3n+3){background:var(--st-sand)}
@L .pt .idx{display:inline-grid;place-items:center;width:2.5rem;height:2.5rem;margin-bottom:1rem;border-radius:50%;background:var(--st-bg);color:var(--st-ink);font:400 1.125rem var(--font)}
@L .pt h3{font-size:1.75rem;font-weight:400;line-height:1.1;letter-spacing:-.015em}
@L .pt p{margin-top:.75rem;color:var(--st-ink);font:400 1rem/1.6 var(--bt-sans);opacity:.86}
@L .plans{display:grid;gap:2rem;margin-top:1.5rem}
@L .plan{display:flex;flex-direction:column;gap:.5rem;min-height:0;padding:2rem 1.75rem;border-radius:2rem 3.5rem 2rem 3rem/3rem 2rem 3.5rem 2rem;background:var(--st-sage)}
@L .plan:nth-child(even){background:var(--st-peach);border-radius:3.5rem 2rem 3rem 2rem/2rem 3rem 2rem 3.5rem}
@L .plan h3{font-size:1.75rem;font-weight:400}
@L .plan .price{font:400 2.5rem/1.1 var(--font);letter-spacing:-.02em}
@L .plan p{color:var(--st-ink);opacity:.86}
@L .plan .per{color:var(--st-muted);font:500 .9375rem var(--bt-sans)}
@L .plan .btn.ghost{margin-top:1rem;align-self:flex-start}
@L .lp-fw{padding:0 var(--gutter)}
@L .lp-end{display:block;position:relative;margin:4rem calc(-1*var(--gutter)) 0;padding:clamp(3rem,7vw,5.5rem) var(--gutter);border-radius:2.5rem 2.5rem 0 0;background:var(--st-forest) @BRANCH right bottom/24rem auto no-repeat;color:var(--st-bg)}
@L .lp-el,@L .lp-er{display:block}
@L .lp-big{display:block;padding:0;background:none;border:0}
@L .lp-big h2{max-width:36rem;color:var(--st-bg);font-size:clamp(2rem,4.4vw,3.5rem);line-height:1.04;letter-spacing:-.02em}
@L .lp-cta{display:block;margin-top:2rem;padding:0;background:none}
@L .lp-cta .lpb{min-height:3.25rem;padding:.9rem 2rem;background:var(--st-bg);color:var(--st-ink)}
@L .lp-cta .lpb:hover{background:var(--st-gold);color:var(--st-forest)}
@L .lp-cta .lpb::after,@L .lp-cta .ic{display:none}
@L .lp-art{display:none}
@L .lp-links,@L .lp-foot>.lp-links{display:flex;flex-direction:row;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:1rem 2rem;margin-top:3rem;padding:1.5rem 0 0;border-top:1px solid color-mix(in oklab,var(--st-bg) 24%,transparent);background:none;color:var(--st-on-for2)}
@L .lp-foot>.lp-links{margin-top:0}
@L .lp-links .brand i{display:none}
@L .lp-links .brand span{font:400 1.25rem var(--font);color:var(--st-bg)}
@L .lp-foot nav a{color:var(--st-on-for2);font:500 .9375rem var(--bt-sans)}
@L .lp-foot nav a.on{color:var(--st-bg)}
@L .lp-foot{background:var(--st-forest);margin:0 calc(-1*var(--gutter));padding:0 var(--gutter)}
@L .lp-fw{background:var(--st-forest);padding:0 var(--gutter)}
@L .lp-fine{margin:0;padding:.75rem 0 3rem;color:var(--st-on-for2);font:400 .875rem var(--bt-sans)}
@media(max-width:820px){
@L .points{grid-template-columns:minmax(0,1fr);gap:1.25rem}
@L .lp-end{border-radius:2rem 2rem 0 0;background-size:16rem auto}
}
`

const botShopCSS = `
@S .ann{min-height:0;padding:.5rem var(--gutter);background:var(--st-forest);color:var(--st-bg);font:500 .875rem var(--bt-sans);letter-spacing:.02em}
@S .sh{display:grid;grid-template-columns:auto minmax(0,1fr) auto auto;grid-template-areas:"wm nav srch tools";align-items:center;column-gap:1.75rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);min-height:0;margin:0 auto;padding:1.25rem 0;background:transparent}
@S .wm{justify-self:start;padding:0;font:400 1.75rem/1 var(--font);letter-spacing:-.01em;color:var(--st-ink)}
@S .sh nav{justify-self:end;max-width:100%;padding:0;gap:1.75rem;mask:none;animation:none;overflow:visible}
@S .sh nav a{padding:.25rem 0;font:500 .9375rem/1.3 var(--bt-sans);color:var(--st-ink)}
@S .sh nav a[aria-current]{color:var(--st-link);text-decoration:underline;text-decoration-thickness:1.5px;text-underline-offset:.5em}
@S .srch{color:var(--st-ink)}
@S .tools{font:500 .9375rem var(--bt-sans)}
@S .bag b{background:var(--st-a1);color:var(--st-on-a1);font-family:var(--bt-sans)}
@S .mn.pg-shelf,@S .mn.pg-product,@S .mn.pg-cart{padding:0}
@S .sx{width:calc(100% - 2*var(--gutter));max-width:var(--wide)}
@S .sp{position:relative;isolation:isolate;display:grid;grid-template-columns:minmax(0,8fr) minmax(0,4fr);gap:clamp(1.5rem,4vw,3rem);align-items:center;padding:clamp(1.5rem,4vw,3rem) 0 2rem}
@S .sp::before{content:"";position:absolute;z-index:-1;left:-9rem;top:1rem;width:24rem;aspect-ratio:1;border-radius:var(--bt-blob2);background:var(--st-peach)}
@S .sp .sub{max-width:30rem;margin:1.25rem 0 0;color:var(--st-muted);font:400 1.1875rem/1.6 var(--bt-sans)}
@S .sp:not(.bt-shead) h1{font-size:clamp(2.5rem,5vw,4rem);letter-spacing:-.025em;line-height:1}
@S .bt-mini{margin:0}
@S .bt-mini .bt-blob{width:100%;height:14rem;padding:1rem 1.5rem 0 1rem}
@S .tbar{min-height:3rem;margin:0;border:0;border-top:1px solid var(--st-line);border-bottom:1px solid var(--st-line);font:500 .9375rem var(--bt-sans)}
@S .tf{color:var(--st-ink)}
@S .cnt,@S .lb{color:var(--st-muted)}
@S .shelf{--rg:2rem;gap:2.5rem 2rem;padding-top:2rem}
@S .product{padding:0;border:0;border-radius:0;background:none;overflow:visible}
@S .plate.pa{aspect-ratio:1/1;border-radius:var(--bt-blob)}
@S .product:nth-child(3n+2)>.plate{border-radius:var(--bt-blob2)}
@S .product:nth-child(3n+3)>.plate{border-radius:var(--bt-blob3)}
@S .product>h3{margin:1.25rem 0 0;font:400 1.625rem/1.1 var(--font);letter-spacing:-.015em}
@S .product>.t{margin:.5rem 0 0;color:var(--st-muted);font:400 1rem/1.55 var(--bt-sans)}
@S .product>.cost{margin:.75rem 0 0;font:500 1rem var(--bt-sans)}
@S .product>footer{margin:.75rem 0 0}
@S .product>footer .btn{width:auto;min-height:2.5rem;padding:.55rem 1.25rem;font-size:.875rem}
@S .price{font-family:var(--bt-sans);font-weight:500}
@S .badge{top:1rem;left:1rem;bottom:auto;padding:.25rem .8rem;border-radius:999px;background:var(--st-forest);color:var(--st-bg);font:500 .8125rem var(--bt-sans)}
@S .plate.pa svg{inset:6%;width:88%;height:88%;filter:url(#st-duotone);mix-blend-mode:multiply}
@S .plate.pa,@S .product:nth-child(3n+1)>.plate{background:var(--st-sage)}
@S .product:nth-child(3n+2)>.plate{background:var(--st-peach)}
@S .product:nth-child(3n+3)>.plate{background:var(--st-sand)}
@S .pdx{gap:clamp(2rem,5vw,4rem);padding-top:2.5rem;max-width:var(--wide)}
@S .gal .plate{background:var(--st-sage);border-radius:var(--bt-blob)}
@S .gal .plate:not(.main){background:var(--st-peach);box-shadow:none;border-radius:var(--bt-blob3)}
@S .gal .main{aspect-ratio:1/1}
@S .info .eyb{font:500 .875rem var(--bt-sans)}
@S .info h1{font-size:clamp(2.5rem,5vw,4rem);letter-spacing:-.025em;line-height:1}
@S .pdx .cost{font:400 1.75rem var(--font)}
@S .pill span{border-radius:999px;border-color:var(--st-line);font-family:var(--bt-sans)}
@S .pill:has(input:checked) span{border-color:var(--st-forest);background:var(--st-forest);color:var(--st-bg)}
@S .qty,@S .lq{border-radius:999px;border-color:var(--st-line);font-family:var(--bt-sans)}
@S .buyrow .btn{font:600 .9375rem var(--bt-sans)}
@S .pdx .lede{color:var(--st-muted);font-size:1.0625rem}
@S .acc summary{font:400 1.25rem var(--font)}
@S .acc,@S .accs{border-color:var(--st-line)}
@S .rel{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-top:4rem}
@S .rel h2{margin-bottom:1.5rem;font-size:clamp(1.75rem,3vw,2.5rem);letter-spacing:-.02em}
@S .rc h3{font:400 1.25rem/1.2 var(--font)}
@S .rc .plate{background:var(--st-peach);border-radius:var(--bt-blob2)}
@S .cartx{gap:3rem}
@S .th{border-bottom:1px solid var(--st-ink);font:500 .875rem var(--bt-sans);letter-spacing:0;text-transform:none}
@S .line{border-color:var(--st-line)}
@S .line .rt b{font:400 1.5rem/1.15 var(--font);letter-spacing:-.015em}
@S .line .plate{background:var(--st-sage);border-radius:var(--bt-blob2)}
@S .sumpanel{padding:2rem;border-radius:2rem 3.5rem 2rem 3rem/3rem 2rem 3.5rem 2rem;background:var(--st-sage)}
@S .sumtot span,@S .sumtot b{font:400 1.5rem var(--font)}
@S .sf{width:100%;max-width:none;margin:4rem 0 0;padding:1rem var(--gutter) 2rem;background:var(--st-forest);color:var(--st-bg);border-radius:2.5rem 2.5rem 0 0}
@S .fg{width:100%;max-width:var(--wide);margin-inline:auto;padding:2rem 0}
@S .fh{color:var(--st-bg);font:400 1.375rem/1.2 var(--font)}
@S .fc,@S .fc a,@S .fs{color:var(--st-on-for2);font:400 .9375rem var(--bt-sans)}
@S .fs{width:100%;max-width:var(--wide);margin-inline:auto;border-top:1px solid color-mix(in oklab,var(--st-bg) 24%,transparent)}
@S .nlf{border:0;border-bottom:1px solid var(--st-on-for2);border-radius:0;padding:0;color:var(--st-on-for2);font:400 .9375rem var(--bt-sans)}
@media(max-width:820px){
@S .sp{grid-template-columns:minmax(0,1fr);align-items:start}
@S .sp::before{left:-8rem;width:18rem}
@S .bt-mini{order:-1;max-width:12rem}
@S .bt-mini .bt-blob{height:9rem}
}
@media(max-width:40rem){
@S .sh{grid-template-columns:2.5rem minmax(0,1fr) auto;grid-template-areas:"bg wm tools";column-gap:.5rem;padding:.75rem 0}
@S .wm{font-size:1.5rem;justify-self:center}
@S .sh .bg{display:block}
@S .sh nav{display:none}
@S .sh:has(.bg[open]) nav{display:flex;border-bottom:1px solid var(--st-line);background:var(--st-bg)}
}
`

const botCountdownCSS = `
@C{--cd-pad:var(--gutter);--cd-t-cap:.875rem;--cd-track:0;--cd-t-clock:clamp(2.5rem,5.4vw,4.25rem);background:transparent}
@C .cd-ebar{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 2rem;padding:1.25rem var(--gutter);border-bottom:0;background:transparent}
@C .cd-mono{gap:.6rem}
@C .cd-mono svg{display:none}
@C .cd-mono span{font:400 1.5rem/1 var(--font);letter-spacing:-.01em;text-transform:none;color:var(--st-ink)}
@C .cd-elinks{margin-left:auto;gap:.5rem 1.75rem}
@C .cd-elinks a{padding:.25rem 0;font:500 .9375rem/1.3 var(--bt-sans);letter-spacing:0;text-transform:none;color:var(--st-ink);box-shadow:none}
@C .cd-elinks a[aria-current]{color:var(--st-link);text-decoration:underline;text-decoration-thickness:1.5px;text-underline-offset:.5em}
@C .cd-ebar .btn{min-height:0;padding:.65rem 1.25rem;font:600 .875rem/1 var(--bt-sans)}
@C .cd-dots{display:none}
@C .cd-mast{align-items:flex-start;gap:1.5rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:clamp(1.5rem,4vw,3rem) 0 3rem}
@C .bt-cd{position:relative;isolation:isolate;display:grid;grid-template-columns:minmax(0,7fr) minmax(0,4fr);gap:clamp(1.5rem,4vw,3.5rem);align-items:center}
@C .bt-cd::before{content:"";position:absolute;z-index:-1;left:-12rem;bottom:-3rem;width:30rem;aspect-ratio:1;border-radius:var(--bt-blob2);background:var(--st-peach)}
@C .bt-cd .bt-fig{margin:0}
@C .bt-cd .bt-blob{width:100%;height:20rem;padding:1.25rem 2rem 0 1.5rem}
@C .bt-cd .clk{grid-column:1/-1;max-width:none;margin-top:.5rem}
@C .bt-when{margin-top:1.5rem;font:400 1.375rem/1.35 var(--font);color:var(--st-ink)}
@C .lede{max-width:34rem;color:var(--st-muted);font:400 1.1875rem/1.6 var(--bt-sans);font-style:normal}
@C .clk{width:100%;margin-top:1rem}
@C .when{order:2;margin-top:1rem;font:400 .9375rem var(--bt-sans);font-style:normal;color:var(--st-muted)}
@C .clock{--cd-cell:1.25rem;display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:1rem;max-width:46rem;padding:0;border:0}
@C .clock>div{display:flex;flex-direction:column;align-items:center;justify-content:center;aspect-ratio:1/.9;padding:1rem .5rem;border-radius:var(--bt-blob);background:var(--st-sage);text-align:center}
@C .clock>div:nth-child(2){border-radius:var(--bt-blob2);background:var(--st-peach)}
@C .clock>div:nth-child(3){border-radius:var(--bt-blob3);background:var(--st-sand)}
@C .clock>div:nth-child(4){border-radius:var(--bt-blob2);background:var(--st-sage)}
@C .clock>div+div::before{display:none}
@C .clock b{font:400 var(--cd-t-clock)/1 var(--font);letter-spacing:-.03em;color:var(--st-ink)}
@C .clock span{margin-top:.4rem;font:500 .875rem var(--bt-sans);letter-spacing:.02em;text-transform:none;color:var(--st-ink);opacity:.8}
@C .cd-begin{display:none}
@C .cd-ch{width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:3rem 0 3.5rem;gap:1.5rem clamp(2rem,6vw,5rem);border-top:1px solid var(--st-line);grid-template-columns:minmax(0,4fr) minmax(0,7fr)}
@C .cd-ch.first{border-top:1px solid var(--st-line)}
@C .cd-side .lbl{font:500 .875rem var(--bt-sans);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-side h2,@C h1.cd-t{font-size:clamp(2rem,3.6vw,3rem);font-weight:400;letter-spacing:-.02em;line-height:1.05}
@C .sched .row{padding:1.25rem 0;border-bottom:1px solid var(--st-line)}
@C .rows{border-top:1px solid var(--st-ink)}
@C .sched .t{font:500 .9375rem var(--bt-sans);letter-spacing:.02em;text-transform:none;font-variant-numeric:tabular-nums;color:var(--st-link)}
@C .sched .rt b{font:400 1.75rem/1.15 var(--font);letter-spacing:-.015em}
@C .sched .rt small{margin-top:.25rem;color:var(--st-muted);font-size:1rem;font-style:normal}
@C .sched .meta{font:500 .9375rem var(--bt-sans);letter-spacing:0;text-transform:none}
@C .btn.lg{min-height:3.25rem;padding:.9rem 2rem;font:600 1rem/1.1 var(--bt-sans)}
@C .fld .lbl{font:500 .875rem var(--bt-sans);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .inp{border:1.5px solid var(--st-line);border-radius:999px;background:var(--st-surface);padding-inline:1.25rem;color:var(--st-muted)}
@C .cd-choice{border:1.5px solid var(--st-line);background:none;border-radius:1.5rem}
@C .cd-choice b{font:400 1.5rem/1.2 var(--font)}
@C .cd-choice[aria-pressed=true]{border-color:var(--st-forest);background:var(--st-sage)}
@C .cd-sign{align-items:flex-start;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:3rem 0 2.5rem;border-top:1px solid var(--st-line);text-align:left}
@C .cd-sign svg{display:none}
@C .cd-sign b{font:400 clamp(2rem,3.6vw,3rem)/1.05 var(--font);font-style:normal;letter-spacing:-.02em}
@C .cd-sign span,@C .cd-foot{font:400 .9375rem var(--bt-sans);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-foot{width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:1.25rem 0 3rem;border-top:1px solid var(--st-line)}
@media(max-width:820px){
@C .bt-cd{grid-template-columns:minmax(0,1fr)}
@C .bt-cd .bt-fig{order:-1;margin:0 calc(-1*var(--gutter));max-width:none}
@C .bt-cd .bt-blob{height:11rem}
@C .cd-ch{grid-template-columns:minmax(0,1fr);gap:1.25rem;padding:2rem 0 2.5rem}
@C .clock{grid-template-columns:repeat(2,minmax(0,1fr))}
@C .cd-elinks{margin-left:0}
}
`

const botContentCSS = `
@st .pl [fill^="url(#h"]{display:none}
@st .pl .mu{mix-blend-mode:normal}
@st .pl .xw{fill:var(--st-ink)}
@st .pl .wm{font-family:var(--font);font-weight:400;letter-spacing:-.02em;text-transform:none}
@st .pl .sx{font-family:var(--font);font-weight:400}
@st .pl[data-art=cv]{--q0:var(--st-peach);--q1:var(--st-sage);--q2:var(--st-sand);--q3:var(--st-ink);--q4:var(--st-bg);--ql:var(--st-bg);--qd:var(--st-a2);--pp:var(--st-bg);--pt0:var(--st-sage);--pt2:var(--st-sand);--o0:var(--st-ink);--o1:var(--st-ink);--o2:var(--st-ink)}
@B .bh{display:block;padding:clamp(2.5rem,6vw,4.5rem) 0 1.5rem}
@B .bt-bh .bt-kick{margin-bottom:1.25rem}
@B .bt-bh h1{display:block;margin:0;font-family:var(--font)}
@B .bt-bh .lede{display:block;max-width:34rem;margin-top:1.75rem;color:var(--st-muted);font:400 1.1875rem/1.6 var(--bt-sans);letter-spacing:0}
@B .fr{gap:clamp(1.5rem,4vw,3.5rem);margin-top:2rem;padding:0}
@B .fr .pl{aspect-ratio:12/7;border-radius:var(--bt-blob)}
@B .fr .ft{padding-top:0;border-top:0;font-family:var(--font)}
@B .fr h2{max-width:none;font-size:clamp(1.75rem,3.2vw,2.75rem);font-weight:400;line-height:1.05;letter-spacing:-.02em}
@B .fr .deck{max-width:26rem;margin-top:1rem;color:var(--st-muted);font:400 1.125rem/1.6 var(--bt-sans)}
@B .mr{display:flex;align-items:center;gap:.5rem;margin-bottom:.75rem;color:var(--st-link);font:600 .75rem var(--bt-sans);letter-spacing:.14em;text-transform:uppercase}
@B .mr .more{display:none}
@B .sq{border-radius:50%;border-color:var(--st-ink);background:none;color:var(--st-ink)}
@B .sq:hover{background:var(--st-ink);color:var(--st-bg)}
@B .cnt2{font:500 .875rem var(--bt-sans);letter-spacing:0;color:var(--st-muted)}
@B .idx{margin-top:3rem}
@B .stat{padding:0 0 1rem;border-bottom:0;font:400 1.5rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@B .stat b{color:var(--st-ink);font-weight:400}
@B .tools{margin-top:0;padding:.75rem 0;border-top:1px solid var(--st-ink);border-bottom:1px solid var(--st-line);justify-content:flex-start}
@B .ctl{height:auto;padding:0;border:0;border-radius:0;background:none;color:var(--st-ink);font:500 .875rem var(--bt-sans)}
@B .ctl.srch{width:auto;margin-left:auto;color:var(--st-muted)}
@B .cards{margin-top:1.5rem;gap:2.5rem 2rem}
@B .story{padding:0;border:0;background:none}
@B .story .pl,@B .cards .pl{border-radius:var(--bt-blob)}
@B .story:nth-child(3n+2) .pl{border-radius:var(--bt-blob2)}
@B .story:nth-child(3n+3) .pl{border-radius:var(--bt-blob3)}
@B .story :is(h2,h3){max-width:none;margin-top:1.25rem;font:400 1.75rem/1.1 var(--font);letter-spacing:-.015em}
@B .story .deck{color:var(--st-muted);font:400 1rem/1.55 var(--bt-sans)}
@B .bf{margin:4rem 0 0;padding:1.5rem 0 0;border-top:1px solid var(--st-line);background:none;color:var(--st-muted);font:400 .9375rem var(--bt-sans)}
@B .bf>span{color:var(--st-ink);font:400 1.25rem var(--font)}
@B .bf a:hover{color:var(--st-link)}
@st .app:has(.bp) .tb,@st .app:has(.ps) .tb,@st .app:has(.bl) .tb{position:relative;height:auto;padding:1.25rem var(--gutter);align-items:center;gap:.5rem 2rem;border-bottom:0;background:transparent}
@st .app:has(.bp) .tb .brand span,@st .app:has(.ps) .tb .brand span{font:400 1.5rem/1 var(--font);letter-spacing:-.01em;text-transform:none}
@st .app:has(.bp) .tb nav a,@st .app:has(.ps) .tb nav a{height:auto;padding:.25rem 0;border:0;border-radius:0;background:none;font:500 .9375rem/1.3 var(--bt-sans);color:var(--st-ink)}
@st .app:has(.bp) .tb nav a.on,@st .app:has(.ps) .tb nav a.on{background:none;color:var(--st-link);text-decoration:underline;text-decoration-thickness:1.5px;text-underline-offset:.5em}
@st .app:has(.ps) .tb .brand{margin-right:0}
@st .app:has(.bp) .mn,@st .app:has(.ps) .mn,@st .app:has(.bl) .mn{padding:0 var(--gutter) 4rem}
@B{max-width:var(--wide)}
@B .ah{align-items:flex-start;padding-top:clamp(2.5rem,6vw,4.5rem);text-align:left}
@B .ah h1{max-width:none;font:400 clamp(2.5rem,6vw,5rem)/1 var(--font);letter-spacing:-.025em}
@B .ah .eyb{font:500 .875rem var(--bt-sans)}
@B .ar>.pl{max-width:none;aspect-ratio:16/7;border-radius:var(--bt-blob3)}
@B .bdy{grid-template-columns:minmax(0,3fr) minmax(0,34em) minmax(0,3fr);column-gap:clamp(1.5rem,5vw,4rem)}
@B .side{justify-self:start;grid-column:1;width:100%;max-width:12rem;font:400 .875rem var(--bt-sans)}
@B .side>div{border-top:1px solid var(--st-line)}
@B .side dt{font-weight:600}
@B .copy,@B .thr{font-family:var(--font)}
@B .copy p{margin-top:1.25rem;font-size:1.1875rem;line-height:1.7;text-wrap:pretty}
@B .copy .note{font-style:normal;font-size:1.1875rem;color:var(--st-ink);padding:1rem 1.25rem;border-radius:1.5rem;background:var(--st-sage)}
@B .copy>p:first-child::first-letter{float:left;padding:.3rem .6rem 0 0;color:var(--st-link);font-size:3.8rem;line-height:.8}
@B .copy h2{margin-top:3rem;margin-bottom:1rem;font:400 clamp(1.75rem,3vw,2.25rem)/1.1 var(--font);letter-spacing:-.02em}
@B .fig .pl{border-radius:var(--bt-blob2)}
@B .fig figcaption{font:400 .9375rem var(--font);color:var(--st-muted)}
@B .toc{height:3rem;margin:0 0 2.5rem;padding-inline:0;border-color:var(--st-line);font:500 .875rem var(--bt-sans)}
@B .thread h2{font:400 1.75rem var(--font)}
@st .app .ps{max-width:var(--wide);margin-inline:auto}
@P .pfh{display:grid}
@P.cs .pfh{padding-top:clamp(2.5rem,5vw,4rem)}
@P h1.display{max-width:none;font-size:clamp(2.5rem,6vw,5rem);line-height:1;letter-spacing:-.025em}
@P .pfd{margin-top:2rem}
@P .cnt{max-width:34rem;color:var(--st-muted);font:400 1.1875rem/1.6 var(--bt-sans)}
@P.cs .dsc .cnt{color:var(--st-ink)}
@P.cs .hero-plate .pl{border-radius:var(--bt-blob3)}
@P .pair .pl{border-radius:var(--bt-blob2)}
@P .bt-copy .btn{margin-top:1.75rem}
@P .work{gap:4rem 2rem;margin-top:1rem;align-items:start}
@P .tile .pl{aspect-ratio:3/2;border-radius:var(--bt-blob);border:0}
@P .tile:nth-child(even) .pl{border-radius:var(--bt-blob2)}
@P .tile h2{margin-top:1.25rem;font:400 1.75rem/1.1 var(--font);letter-spacing:-.015em}
@P .tile p{max-width:none;margin-top:.35rem;color:var(--st-muted);font-size:1rem;line-height:1.55}
@P .tile .stamp{margin-top:.5rem;font:500 .875rem var(--bt-sans);color:var(--st-muted)}
@P .pff{margin:4rem 0 0;padding:1.5rem 0 3rem;background:none;color:var(--st-muted);border-top:1px solid var(--st-line)}
@P .pff .fw{display:none}
@P .pff .fl{margin-top:0;font:400 .9375rem var(--bt-sans)}
@P .pff a,@P .pff .fl span{color:var(--st-muted)}
@P .pff a:hover{color:var(--st-link)}
@P .wd{display:none}
@P .facts>div{border-bottom:1px solid var(--st-line)}
@P .facts dt{font:500 .875rem var(--bt-sans);color:var(--st-muted)}
@P .facts dd{font:400 1.5rem/1.2 var(--font)}
@P .tags li{border-radius:999px;background:none;box-shadow:inset 0 0 0 1px var(--st-line);font-family:var(--bt-sans)}
@media(min-width:821px){@P .tile:nth-child(even){margin-top:4rem}}
@media(max-width:820px){
@B .bdy{display:flex;flex-direction:column;gap:1.5rem}
@B .side{max-width:34em}
@B .fr .pl{aspect-ratio:4/3}
@P .tile:nth-child(even){margin-top:0}
}
`

const botGameCSS = `
@st .ph.bt-ph{padding:clamp(2rem,5vw,3.5rem) 0 1.5rem}
@st .bt-ph .sub{max-width:30rem;margin:1.25rem 0 0;color:var(--st-muted);font:400 1.1875rem/1.6 var(--bt-sans)}
@st .gm{gap:clamp(1.5rem,4vw,3rem)}
@st .cell{border-radius:var(--bt-blob);background:var(--st-sage);box-shadow:none}
@st .cell:nth-child(3n+2){border-radius:var(--bt-blob2);background:var(--st-peach)}
@st .cell:nth-child(3n+3){border-radius:var(--bt-blob3);background:var(--st-sand)}
@st .cell.lit{background:var(--st-a1)}
@st .hud{border-top:1px solid var(--st-ink)}
@st .hud .row{border-bottom:1px solid var(--st-line)}
@st .lbl.lbl{font:500 .9375rem var(--bt-sans)}
@st .hud .big{font:400 2.5rem/1 var(--font);letter-spacing:-.02em;font-variant-numeric:lining-nums tabular-nums}
@st .num{font-family:var(--font)}
@st .rank{font:500 .9375rem var(--bt-sans)}
@st .bar,@st .ctl .bar{height:.5rem;border-radius:999px;background:var(--st-sage)}
@st .bar i{border-radius:999px;background:var(--st-forest)}
@st .rows,@st .ctl .rows{border-top-color:var(--st-ink)}
@st .row{border-bottom-color:var(--st-line)}
@st .row .rt b{font:400 1.5rem/1.15 var(--font);letter-spacing:-.015em}
@st .gcab{border-radius:2rem;box-shadow:none;border:0;background:var(--st-sage)}
@st .gcard{border-radius:1.5rem;box-shadow:none;background:var(--st-sand)}
@st .gbar{border-radius:999px;box-shadow:none;background:var(--st-line)}
@st .gbar i{background:var(--st-forest)}
`
