package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Quiet editorial serif (Kinfolk, Kiln, Carafe): warm paper with a faint grain, one light serif at every size, a masthead rule,
// hairline grids where other styles draw boxes, flat plates with one still life, a drop cap and a pull quote. Square corners, no
// shadow, one accent used a handful of times. Slow and expensive. Recipe: design/mock-references/art-styles.md section 4.3; proof:
// ~/.cache/mock-out/styles/editorial.html.
func init() {
	registerStyle(artStyle{
		ID:     "editorial",
		Tokens: editorialTokens,
		CSS:    editorialCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   (*mockCtx).edLandingHero,
			"shop":      (*mockCtx).edShopHero,
			"countdown": (*mockCtx).edCountdownHero,
			"blog":      (*mockCtx).edBlogHero,
			"portfolio": (*mockCtx).edPortfolioHero,
			"game":      (*mockCtx).edGameHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "not the style's: the shop's calm flavour and the blog's paper flavour draw their own chrome (pager, filter chevrons, newsletter go-arrow) that the house look draws as other flavours; no hero, button or link of this style adds an arrow",
			slopTilt:   "not the style's: the shop's product drawings and the blog's plate art carry rotated shapes in the template's own inline SVG; the style's CSS rotates nothing",
		},
	})
}

// ---------- tokens ----------

// editorialTokens: the page is the project's own paper and ink. The action is the ink itself (a square black button, as a magazine
// would print it); the project's primary is the one accent (the last line of the headline, the drop cap, the pull-quote rule) and is
// pulled until it reads as text on the paper and on the panels. Four flat plate tones are the paper moved toward the project's own
// hues, and a deeper tone is what a still life is drawn in.
func editorialTokens(th rolecontext.MockTheme) styleTokens {
	t := baseTokens(th)
	t.Bg = th.Background
	t.Surface = th.Surface
	if rolecontext.Contrast(t.Surface, t.Bg) < 1.04 {
		t.Surface = mix(t.Bg, th.Text, .07)
	}
	t.Ink = holdOn(th.Text, styleTextRatio, t.Bg, t.Surface)
	t.Muted = holdOn(th.Muted, styleTextRatio, t.Bg, t.Surface)
	t.Line = mix(t.Bg, t.Ink, .2)
	accent := holdOn(th.Primary, styleTextRatio, t.Bg, t.Surface)
	t.Action, t.OnAction = t.Ink, t.Bg
	t.A1, t.A2, t.A3 = accent, t.Ink, accent
	t.OnA1, t.OnA2, t.OnA3 = labelOn(t.A1), labelOn(t.A2), labelOn(t.A3)
	t.Link = accent
	// a plate is the paper itself turned to tan (its own hue, deeper and richer) with a little of one project colour in it
	bh, bs, bl := hslOf(t.Bg)
	paper := func(drop float64) string { return hexOfHSL(bh, min(bs*1.4, .55), max(bl-drop, .45)) }
	tone := func(hue string, drop, amount float64) string {
		h, s, l := hslOf(hue)
		return mix(paper(drop), hexOfHSL(h, s*.55, min(l, .6)), amount)
	}
	plates := [4]string{tone(th.Primary, .13, .18), tone(th.Secondary, .16, .12), tone(th.Accent, .1, .18), mix(t.Bg, t.Ink, .13)}
	deep := th.Primary
	for i := 0; i < 24 && minContrast(deep, plates[:]) < 2.6; i++ {
		deep = mix(deep, t.Ink, .2)
	}
	t.Extra = map[string]string{"p1": plates[0], "p2": plates[1], "p3": plates[2], "p4": plates[3], "deep": deep, "hi": paper(.1), "mid": mix(deep, t.Bg, .5), "soft": mix(t.Bg, deep, .3)}
	return t.finish()
}

func minContrast(fg string, grounds []string) float64 {
	low := 22.0
	for _, g := range grounds {
		low = min(low, rolecontext.Contrast(fg, g))
	}
	return low
}

// ---------- the staggered headline ----------

// edLines splits a headline into display lines of near-equal length, as many as its length asks for: one word stays one line, a short
// phrase takes two, a sentence three, a long one four. Words are never cut.
func edLines(h string) []string {
	words := strings.Fields(h)
	if len(words) == 0 {
		return nil
	}
	total := utf8.RuneCountInString(strings.Join(words, " "))
	n := 4
	switch {
	case total <= 9:
		n = 1
	case total <= 22:
		n = 2
	case total <= 46:
		n = 3
	}
	n = min(n, len(words))
	width := func(i, j int) int { return utf8.RuneCountInString(strings.Join(words[i:j], " ")) }
	// best[k][i] is the smallest longest-line width of words[i:] set in k lines.
	type key struct{ k, i int }
	best := map[key]int{}
	var solve func(k, i int) int
	solve = func(k, i int) int {
		if v, ok := best[key{k, i}]; ok {
			return v
		}
		bv := width(i, len(words))
		if k > 1 {
			bv = 1 << 30
			for j := i + 1; j <= len(words)-(k-1); j++ {
				bv = min(bv, max(width(i, j), solve(k-1, j)))
			}
		}
		best[key{k, i}] = bv
		return bv
	}
	m := solve(n, 0)
	// among the partitions that reach the best width, take the one that puts the most words on the first lines: the last line is the shortest
	var lines []string
	for k, i := n, 0; k >= 1 && i < len(words); k-- {
		j := len(words)
		if k > 1 {
			j = i + 1
			for e := len(words) - (k - 1); e > i; e-- {
				if width(i, e) <= m && solve(k-1, e) <= m {
					j = e
					break
				}
			}
		}
		lines = append(lines, strings.Join(words[i:j], " "))
		i = j
	}
	return lines
}

// edHeadline is the page's one h1, its lines stepping across the page, set from a headline by edLines.
func edHeadline(class, text string) string { return edSet(class, edLines(text)) }

// edSet sets given lines as the h1. The last line takes the accent when there is more than one. The size shrinks when a line is long, so
// no word is ever wider than the column.
func edSet(class string, lines []string) string {
	if len(lines) == 0 {
		return `<h1 class="` + class + `"></h1>`
	}
	longest := 0
	for _, l := range lines {
		longest = max(longest, utf8.RuneCountInString(l))
	}
	k := 1.0
	if longest > 11 {
		k = max(11/float64(longest), .5)
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<h1 class="%s" style="--ed-k:%.2f">`, class, k)
	for i, l := range lines {
		if i > 0 {
			b.WriteString(" ")
		}
		cls := ""
		if i == len(lines)-1 && len(lines) > 1 {
			cls = ` class="ac"`
		}
		fmt.Fprintf(&b, `<span%s>%s</span>`, cls, esc(l))
	}
	b.WriteString(`</h1>`)
	return b.String()
}

// ---------- the still life on a plate ----------

// edStill is one flat plate with one object drawn on it in two or three tones, the way the proof draws a loaf. i picks the plate tone and
// the object; the brand's seed shifts the start so two projects do not open on the same picture. The picture holds no text and names
// nothing: a vessel with stems, a dome, three discs, blocks, an arch and a sphere.
func (c *mockCtx) edStill(i int) string {
	n := seedPick(brandSeed(c.spec.Brand), "still", 6) + i
	ground := fmt.Sprintf("var(--st-p%d)", 1+((n%4)+4)%4)
	var obj string
	switch ((n % 6) + 6) % 6 {
	case 0:
		obj = `<path d="M24 92 C22 62 40 50 56 52 C74 54 80 70 78 92Z" style="fill:var(--st-deep)"/>` +
			`<path d="M38 66 l14 -6 M46 78 l16 -6 M34 84 l12 -4" style="fill:none;stroke:var(--st-hi);stroke-width:3;stroke-linecap:round"/>` +
			`<rect x="66" y="28" width="3" height="46" style="fill:var(--st-ink);opacity:.8" transform="rotate(18 66 28)"/>`
	case 1:
		obj = `<path d="M50 52 C50 40 44 32 38 26 M50 52 C52 38 60 30 66 26 M50 52 L50 22" style="fill:none;stroke:var(--st-ink);stroke-width:1.4;stroke-linecap:round"/>` +
			`<circle cx="38" cy="25" r="4.4" style="fill:var(--st-a1)"/><circle cx="66" cy="25" r="4.4" style="fill:var(--st-a1)"/><circle cx="50" cy="20" r="4.4" style="fill:var(--st-a1)"/>` +
			`<path d="M39 92 C26 78 34 64 44 60 L44 50 L56 50 L56 60 C66 64 74 78 61 92Z" style="fill:var(--st-deep)"/>`
	case 2:
		obj = `<path d="M22 92 V70 a28 24 0 0 1 56 0 V92Z" style="fill:var(--st-deep)"/>` +
			`<g style="fill:var(--st-hi)"><circle cx="40" cy="66" r="1.7"/><circle cx="52" cy="58" r="1.7"/><circle cx="62" cy="68" r="1.7"/><circle cx="46" cy="76" r="1.7"/><circle cx="58" cy="80" r="1.7"/></g>`
	case 3:
		obj = `<g style="fill:var(--st-deep);stroke:var(--st-ink);stroke-width:1.1"><circle cx="38" cy="66" r="14"/><circle cx="62" cy="66" r="14"/><circle cx="50" cy="82" r="14"/></g>` +
			`<g style="fill:none;stroke:var(--st-hi);stroke-width:1.4"><path d="M30 66 a8 8 0 0 1 16 0"/><path d="M54 66 a8 8 0 0 1 16 0"/><path d="M42 82 a8 8 0 0 1 16 0"/></g>`
	case 4:
		obj = `<rect x="30" y="48" width="22" height="44" style="fill:var(--st-deep)"/><rect x="54" y="64" width="20" height="28" style="fill:var(--st-ink);opacity:.78"/>` +
			`<circle cx="64" cy="54" r="8" style="fill:var(--st-a1)"/>`
	default:
		obj = `<path d="M28 92 V62 a22 22 0 0 1 44 0 V92Z" style="fill:var(--st-deep)"/><circle cx="50" cy="60" r="9" style="fill:var(--st-bg);opacity:.55"/>` +
			`<circle cx="78" cy="82" r="10" style="fill:var(--st-a1)"/>`
	}
	return `<svg viewBox="0 0 100 125" preserveAspectRatio="xMidYMid slice" aria-hidden="true" focusable="false"><rect width="100" height="125" style="fill:` + ground + `"/>` +
		`<rect y="92" width="100" height="33" style="fill:var(--st-ink);opacity:.09"/><ellipse cx="50" cy="93" rx="34" ry="3.6" style="fill:var(--st-ink);opacity:.2"/>` + obj + `</svg>`
}

// edFigure is a plate with a still life and its caption, the one place the style sets italic.
func (c *mockCtx) edFigure(i int, caption string) string {
	fc := ""
	if caption != "" {
		fc = `<figcaption>` + esc(caption) + `</figcaption>`
	}
	return `<figure class="ed-fig"><div class="ed-plate">` + c.edStill(i) + `</div>` + fc + `</figure>`
}

// ---------- heroes ----------

func (c *mockCtx) edLandingHero() string {
	s := c.scr
	caption := s.Eyebrow
	if caption == "" {
		caption = c.spec.Brand
	}
	return `<header class="ed-hero" data-k="hero">` + edHeadline("ed-h1", s.Headline) +
		`<div class="ed-side">` + pText(s.Tagline, "lede") + c.ctaButton("lg") + c.edFigure(0, caption) + `</div></header>`
}

func (c *mockCtx) edShopHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="sp ed-shead" data-k="header">` + edHeadline("ed-h1 ed-h1s", s.Headline) + `<div class="ed-sub">`)
	b.WriteString(pText(s.Tagline, "sub"))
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

func (c *mockCtx) edCountdownHero() string {
	s := c.scr
	t := c.countdownTarget()
	h1 := edHeadline("ed-h1", s.Headline)
	if a, b, ok := splitNames(s.Headline); ok {
		h1 = edSet("ed-h1", []string{a, "& " + b})
	}
	when := t.Format("2 January 2006")
	caption := ""
	if place(s.Tagline) {
		when += " · " + s.Tagline
		caption = s.Tagline
	}
	var b strings.Builder
	b.WriteString(`<header class="cd-mast ed-cd" data-k="hero"><div class="ed-main">`)
	if s.Eyebrow != "" {
		fmt.Fprintf(&b, `<p class="ed-kick">%s</p>`, esc(s.Eyebrow))
	}
	b.WriteString(h1 + `<p class="ed-when">` + esc(when) + `</p>`)
	if s.Tagline != "" && !place(s.Tagline) {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(`</div><div class="ed-aside">` + c.edFigure(2, caption) + `</div>` + c.cdClock(c.cdLook(), t) + `</header>`)
	return b.String()
}

func (c *mockCtx) edBlogHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="bh ed-bh" data-k="header">`)
	if s.Eyebrow != "" {
		fmt.Fprintf(&b, `<p class="ed-kick">%s</p>`, esc(s.Eyebrow))
	}
	b.WriteString(edHeadline("ed-h1 ed-h1m", s.Headline))
	b.WriteString(pText(s.Tagline, "lede"))
	if len(s.Items) < 3 && s.Cta != "" {
		fmt.Fprintf(&b, `<div class="acts-row"><button type="button" class="btn ghost chip">%s</button></div>`, esc(s.Cta))
	}
	b.WriteString(`</header>`)
	return b.String()
}

func (c *mockCtx) edPortfolioHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="pfh ed-hero ed-phero" data-k="header">` + edHeadline("ed-h1", s.Headline) + `<div class="ed-side">`)
	if s.Eyebrow != "" {
		fmt.Fprintf(&b, `<p class="ed-kick">%s</p>`, esc(s.Eyebrow))
	}
	b.WriteString(pText(s.Tagline, "lede") + ghostIf(s.Cta) + `</div></header>`)
	return b.String()
}

func (c *mockCtx) edGameHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="ph ed-ph" data-k="header">` + edHeadline("ed-h1 ed-h1m", s.Headline) + `<div class="ed-side">`)
	if s.Eyebrow != "" {
		fmt.Fprintf(&b, `<p class="ed-kick">%s</p>`, esc(s.Eyebrow))
	}
	b.WriteString(pText(s.Tagline, "sub") + `</div></header>`)
	return b.String()
}

// ---------- the stylesheet ----------

func editorialCSS(c *mockCtx) string {
	k := 1
	if n := len(c.scr.Items); n > 1 {
		k = min(3, n-1)
	}
	css := edBaseCSS + edLandingCSS + edShopCSS + edCountdownCSS + edContentCSS + edGameCSS
	return strings.NewReplacer(
		"@GRAIN", grainLayer("@st::after", .9, 2, .07, mix(c.tok.Ink, c.tok.Bg, .2), "multiply"),
		"@SERIF", fontStacks["serif"], "@SANS", fontStacks["sans"],
		"@L", "@st .app[data-fl]", "@S", "@st .shop[data-flavour]", "@C", "@st .cd[data-look]", "@B", "@st .app .bp", "@P", "@st .app .ps", "@K", fmt.Sprint(k),
	).Replace(css) + c.edPlateInks()
}

// edPlateInks hands the blog and portfolio plate art the style's own flat tones: the print grounds become the four plates and the
// printed shapes become the deep tone, the ink and the accent, so no plate brings a colour the project did not choose.
func (c *mockCtx) edPlateInks() string {
	var b strings.Builder
	b.WriteString(`@st .blog svg,@st .pf svg{`)
	grounds := []string{"p1", "p2", "p3", "p4", "p1", "p2", "p3", "p4", "p1"}
	for i, g := range grounds {
		fmt.Fprintf(&b, "--gr%d:var(--st-%s);", i, g)
	}
	shapes := []string{"var(--st-deep)", "var(--st-mid)", "var(--st-ink)", "var(--st-soft)", "var(--st-deep)", "var(--st-mid)", "var(--st-a1)", "var(--st-soft)", "var(--st-ink)", "var(--st-mid)", "var(--st-bg)"}
	for i, s := range shapes {
		fmt.Fprintf(&b, "--sh%d:%s;", i, s)
	}
	b.WriteString(`}`)
	return b.String()
}

// ---------- css ----------

const edBaseCSS = `
@st{--font:@SERIF;--ed-sans:@SANS;--r:0px;--r-sm:0px;--wide:80rem;--gutter:clamp(1.25rem,4vw,3rem)}
@GRAIN
@st .app,@st .app[data-fl],@st .shop[data-flavour]{--r:0px;--r-sm:0px;background:transparent}
@st ::selection{background:var(--st-a1);color:var(--st-on-a1)}
@st a:focus-visible,@st button:focus-visible,@st summary:focus-visible{outline:2px solid var(--st-link);outline-offset:4px;border-radius:0}
@st h1,@st h2,@st h3{font-family:var(--font);font-weight:400}
@st .eyb,@st .lbl,@st .lp-tag,@st .ed-kick{font:400 .875rem/1.4 var(--ed-sans);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@st .lp-tag{padding:0;background:none}
@st .btn,@st .lpb{height:auto;min-height:3.125rem;padding:1rem 1.75rem;border-radius:0;background:var(--st-action);color:var(--st-bg);font:500 1rem/1 var(--ed-sans);letter-spacing:.01em;filter:none;box-shadow:none}
@st .btn:hover{background:var(--st-link);color:var(--st-on-a1);filter:none}
@st .btn.ghost{background:transparent;color:var(--st-ink);box-shadow:inset 0 0 0 1px var(--st-ink)}
@st .btn.ghost:hover{background:var(--st-ink);color:var(--st-bg)}
@st .btn.lg{min-height:3.125rem;padding:1rem 1.75rem;font-size:1rem}
@st .link{color:var(--st-ink);font:400 .9375rem var(--ed-sans);text-decoration:underline;text-decoration-thickness:1px;text-underline-offset:.35em}
@st .link:hover{color:var(--st-link)}
@st .tb{position:relative;display:flex;flex-wrap:wrap;align-items:baseline;gap:.5rem 2rem;height:auto;min-height:0;padding:1.25rem var(--gutter) .875rem;overflow:visible;mask:none;animation:none;border-bottom:0;background:linear-gradient(var(--st-ink),var(--st-ink)) no-repeat left var(--gutter) bottom/calc(100% - 2*var(--gutter)) 1px}
@st .tb .brand{align-self:baseline;gap:0}
@st .tb .brand i{display:none}
@st .tb .brand span{white-space:normal;font:400 1.75rem/1 var(--font);letter-spacing:-.02em;color:var(--st-ink)}
@st .tb nav{margin-left:auto;gap:1.75rem;flex-wrap:wrap}
@st .tb nav a{padding:0;font:400 .875rem/1.4 var(--ed-sans);color:var(--st-muted)}
@st .tb nav a:hover{color:var(--st-link)}
@st .tb nav a.on{color:var(--st-ink);text-decoration:underline;text-decoration-thickness:1px;text-underline-offset:.45em}
@st .tb nav a.on::after{display:none}
@st .tbr{margin-left:0;font:400 .875rem var(--ed-sans)}
@st .mn{padding:0 var(--gutter) 4rem}
@st .page{max-width:var(--wide)}
@st .ed-h1{max-width:none;font-size:calc(clamp(3.25rem,.5rem + 8.8vw,8rem)*var(--ed-k,1));line-height:.94;letter-spacing:-.035em;text-wrap:initial;overflow-wrap:anywhere}
@st .ed-h1 span{display:block}
@st .ed-h1 span:nth-child(2){padding-left:clamp(1.5rem,9vw,8rem)}
@st .ed-h1 span:nth-child(3){padding-left:clamp(.5rem,3vw,3rem)}
@st .ed-h1 span:nth-child(4){padding-left:clamp(1rem,6vw,5rem)}
@st .ed-h1 .ac{color:var(--st-link)}
@st .ed-h1m{font-size:calc(clamp(2.75rem,7vw,6.25rem)*var(--ed-k,1))}
@st .ed-h1s{font-size:calc(clamp(2.5rem,6vw,5rem)*var(--ed-k,1))}
@st .ed-hero{display:grid;grid-template-columns:minmax(0,7fr) minmax(0,4fr);gap:clamp(2rem,6vw,5rem);align-items:center;padding:clamp(3rem,7vw,6rem) 0 4rem}
@st .ed-side .lede{max-width:22rem;color:var(--st-muted);font-size:1.1875rem;line-height:1.6}
@st .ed-side .btn{margin-top:1.75rem}
@st .ed-fig{margin-top:2.5rem}
@st .ed-plate{position:relative;aspect-ratio:4/5;overflow:hidden;background:var(--st-p1)}
@st .ed-plate svg{position:absolute;inset:0;width:100%;height:100%}
@st .ed-fig figcaption{margin-top:.625rem;font:italic .9375rem/1.4 var(--font);color:var(--st-muted)}
@media(max-width:820px){
@st .ed-hero{grid-template-columns:minmax(0,1fr);padding-top:2.5rem;gap:2rem}
@st .tb nav{margin-left:0;gap:1.25rem}
}
`

const edLandingCSS = `
@L .lp-tb{min-height:0;padding:1.25rem var(--gutter) .875rem;gap:.5rem 2rem}
@L .lp-tb nav{margin:0 0 0 auto;flex:0 1 auto}
@L .lp-tb nav a{padding:0;color:var(--st-muted);font-weight:400}
@L .lp-tb nav a.on{color:var(--st-ink)}
@L .lp-tb .tbr{display:none}
@L .lp-tb .brand span{font-size:1.75rem;font-weight:400;letter-spacing:-.02em}
@L .lp-mn{padding:0 var(--gutter) 0}
@L .lp{gap:0;max-width:var(--wide)}
@L .lp>*+*{margin-top:0}
@L .lp-head{padding:clamp(3rem,7vw,6rem) 0 3rem;gap:1.25rem}
@L .lp-head h1{max-width:16ch;font-size:clamp(2.5rem,6.4vw,5.5rem);line-height:.96;letter-spacing:-.035em;text-wrap:balance}
@L .lp-head .lede{max-width:34rem;color:var(--st-muted);font-size:1.1875rem}
@L .lp-head .btn{margin-top:.5rem;background:var(--st-action);color:var(--st-bg);font-size:1rem;font-weight:500}
@L .points{display:grid;grid-template-columns:repeat(@K,minmax(0,1fr));gap:0;border-top:1px solid var(--st-ink)}
@L .pt{min-height:0;gap:.5rem;padding:1.5rem 1.5rem 2rem;border-radius:0;background:none;border-right:1px solid var(--st-line);border-bottom:1px solid var(--st-line)}
@L .pt .idx{display:none}
@L .pt h3{font-size:1.75rem;line-height:1.1;letter-spacing:-.02em}
@L .pt p{margin-top:0;padding-top:0;color:var(--st-muted);font-size:1rem;line-height:1.6}
@L .pt:first-child{grid-column:1/-1;display:grid;grid-template-columns:minmax(0,4fr) minmax(0,6fr);gap:clamp(2rem,6vw,5rem);align-items:start;padding:3rem 0 4rem;border-right:0;border-bottom:0}
@L .pt:first-child h3{font-size:clamp(1.75rem,3vw,2.5rem);line-height:1.1}
@L .pt:first-child p{display:flow-root;max-width:32rem;color:var(--st-ink);font-size:1.1875rem}
@L .pt:first-child p::first-letter{float:left;padding:.3rem .55rem 0 0;color:var(--st-link);font-size:3.6rem;line-height:.8}
@L .pt:nth-child(1n+2):nth-child(@Kn+1){border-right:0;padding-right:0}
@L .pt:nth-child(1n+2):nth-child(@Kn+2){padding-left:0}
@L .plans{display:block;border-top:1px solid var(--st-ink)}
@L .plan{display:grid;grid-template-columns:minmax(0,2fr) minmax(0,3fr) minmax(6rem,1fr) auto;column-gap:1.5rem;row-gap:.25rem;align-items:start;min-height:0;padding:1.5rem 0;border-radius:0;background:none;border-bottom:1px solid var(--st-line)}
@L .plan h3{grid-column:1;grid-row:1/3;font-size:2rem;line-height:1.1;letter-spacing:-.02em}
@L .plan p{grid-column:2;grid-row:1/3;margin:0;color:var(--st-muted);font-size:1rem}
@L .plan .price{grid-column:3;grid-row:1;text-align:right;font-size:2rem;line-height:1.1;letter-spacing:-.02em;font-variant-numeric:lining-nums tabular-nums}
@L .plan .per{grid-column:3;grid-row:2;margin:0;text-align:right;color:var(--st-muted);font:400 .875rem var(--ed-sans)}
@L .plan .btn.ghost{grid-column:4;grid-row:1/3;align-self:center;margin:0;min-height:0;padding:0 0 .25rem;background:none;box-shadow:none;border-bottom:1px solid var(--st-ink);font:500 .9375rem var(--ed-sans)}
@L .plan .btn.ghost:hover{background:none;color:var(--st-link);border-color:var(--st-link)}
@L .lp-fw{padding:0 var(--gutter)}
@L .lp-end{display:block;margin-top:4rem;padding-top:3rem;border-top:1px solid var(--st-ink)}
@L .lp-el,@L .lp-er{display:block}
@L .lp-big{display:block;padding:0 0 0 1.25rem;background:none;border-left:3px solid var(--st-link)}
@L .lp-big h2{max-width:46rem;font-size:clamp(1.75rem,3.6vw,3rem);line-height:1.15;letter-spacing:-.02em}
@L .lp-cta{display:block;margin-top:2rem;padding:0;background:none;color:var(--st-ink)}
@L .lp-cta .lpb{min-height:3.125rem;padding:1rem 1.75rem;background:none;color:var(--st-ink);font:500 1rem/1 var(--ed-sans);box-shadow:inset 0 0 0 1px var(--st-ink)}
@L .lp-cta .lpb:hover{background:var(--st-ink);color:var(--st-bg)}
@L .lp-cta .lpb::after,@L .lp-cta .ic{display:none}
@L .lp-art{display:none}
@L .lp-links,@L .lp-foot>.lp-links{display:flex;flex-direction:row;flex-wrap:wrap;align-items:baseline;justify-content:space-between;gap:1rem 2rem;margin-top:4rem;padding:1.5rem 0 0;border-top:1px solid var(--st-ink);background:none;font:400 .875rem var(--ed-sans);color:var(--st-muted)}
@L .lp-foot>.lp-links{margin-top:0}
@L .lp-links .brand span{font:400 1.25rem/1 var(--font);color:var(--st-ink)}
@L .lp-links .brand i{display:none}
@L .lp-foot nav a{color:var(--st-muted);font:400 .875rem var(--ed-sans)}
@L .lp-foot nav a.on{color:var(--st-ink);font-weight:400}
@L .lp-fine{margin:0;padding:.75rem 0 3rem;color:var(--st-muted);font:400 .875rem var(--ed-sans)}
@media(max-width:820px){
@L .pt:first-child{grid-template-columns:minmax(0,1fr);gap:1.25rem;padding:2rem 0 2.5rem}
@L .points{grid-template-columns:minmax(0,1fr)}
@L .pt:nth-child(1n+2){padding:1.25rem 0 1.5rem;border-right:0}
@L .plan{grid-template-columns:minmax(0,1fr) auto;row-gap:.5rem}
@L .plan h3{grid-column:1;grid-row:1;font-size:1.75rem}
@L .plan .price{grid-column:2;grid-row:1;font-size:1.75rem}
@L .plan p{grid-column:1;grid-row:2}
@L .plan .per{grid-column:2;grid-row:2;align-self:start;margin:0}
@L .plan .btn.ghost{grid-column:1/-1;grid-row:3;justify-self:start;margin-top:.5rem}
}
`

const edShopCSS = `
@S .ann{min-height:0;padding:.5rem var(--gutter);background:none;color:var(--st-muted);font:400 .8125rem/1.4 var(--ed-sans);border-bottom:1px solid var(--st-line)}
@S .sh{display:grid;grid-template-columns:auto minmax(0,1fr) auto auto;grid-template-areas:"wm nav srch tools";align-items:baseline;column-gap:1.75rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);min-height:0;margin:0 auto;padding:1.25rem 0 .875rem;border-bottom:1px solid var(--st-ink)}
@S .wm{justify-self:start;padding:0;font:400 1.75rem/1 var(--font);letter-spacing:-.02em;text-align:left;color:var(--st-ink)}
@S .sh nav{justify-self:end;max-width:100%;padding:0;gap:1.75rem;mask:none;animation:none;overflow:visible}
@S .sh nav a{padding:0;font:400 .875rem/1.4 var(--ed-sans);color:var(--st-muted)}
@S .sh nav a[aria-current]{color:var(--st-ink);text-decoration:underline;text-decoration-thickness:1px;text-underline-offset:.45em}
@S .srch{justify-self:end;color:var(--st-muted)}
@S .tools{font:400 .875rem var(--ed-sans)}
@S .bag b{background:var(--st-ink);color:var(--st-bg);font-family:var(--ed-sans)}
@S .mn.pg-shelf,@S .mn.pg-product,@S .mn.pg-cart{padding:0}
@S .sx{width:calc(100% - 2*var(--gutter));max-width:var(--wide)}
@S .sp{display:grid;grid-template-columns:minmax(0,7fr) minmax(0,4fr);gap:clamp(1.5rem,5vw,4rem);align-items:end;padding:clamp(2.5rem,6vw,5rem) 0 2.5rem}
@S .sp .ed-sub{display:flex;flex-direction:column;align-items:flex-start;gap:1rem;padding-bottom:.5rem}
@S .sp .sub{max-width:22rem;margin:0;color:var(--st-muted);font-size:1.1875rem;line-height:1.6}
@S .sp:not(.ed-shead) h1{font-size:clamp(2.25rem,5vw,3.5rem);letter-spacing:-.03em;line-height:1}
@S .cartpg .sp,@S .shop .sp{padding-bottom:2.5rem}
@S .tbar{min-height:3rem;margin:0;border-top:1px solid var(--st-ink);border-bottom:1px solid var(--st-line);font:400 .875rem var(--ed-sans)}
@S .tf{color:var(--st-ink)}
@S .cnt,@S .lb{color:var(--st-muted)}
@S .shelf{--rg:0px;gap:0;overflow:hidden}
@S .product{width:calc(100% + 1px);margin-left:-1px;padding:1.5rem 1.5rem 2rem;border:0;border-left:1px solid var(--st-line);border-bottom:1px solid var(--st-line);border-radius:0;background:none;overflow:visible}
@S .product>.plate{margin:0}
@S .plate.pa{aspect-ratio:1/1;border-radius:0}
@S .product>h3{margin:1.25rem 0 0;font:400 1.75rem/1.1 var(--font);letter-spacing:-.02em}
@S .product>.t{margin:.5rem 0 0;color:var(--st-muted);font-size:1rem;line-height:1.5}
@S .product>.cost{margin:1.25rem 0 0;font:400 .9375rem var(--ed-sans);font-variant-numeric:tabular-nums}
@S .product>footer{margin:.5rem 0 0}
@S .product>footer .btn{width:auto;min-height:0;padding:0 0 .2rem;background:none;box-shadow:none;border-bottom:1px solid var(--st-ink);font:500 .875rem var(--ed-sans)}
@S .product>footer .btn:hover{background:none;color:var(--st-link);border-color:var(--st-link)}
@S .price{font-family:var(--ed-sans);font-weight:400}
@S .badge{top:.75rem;left:.75rem;bottom:auto;padding:.2rem .6rem;border-radius:0;background:var(--st-a1);color:var(--st-on-a1);font:500 .8125rem var(--ed-sans)}
@S .plate.pa svg{inset:6%;width:88%;height:88%;filter:url(#st-duotone);mix-blend-mode:multiply}
@S .plate.pa:nth-child(4n+1),@S .product:nth-child(4n+1)>.plate{background:var(--st-p1)}
@S .product:nth-child(4n+2)>.plate{background:var(--st-p2)}
@S .product:nth-child(4n+3)>.plate{background:var(--st-p3)}
@S .product:nth-child(4n+4)>.plate{background:var(--st-p4)}
@S .pdx{gap:clamp(2rem,5vw,4rem);padding-top:3rem;max-width:var(--wide)}
@S .gal .plate{background:var(--st-p1)}
@S .gal .plate:not(.main){background:var(--st-p2);box-shadow:none}
@S .gal .plate:nth-child(2){box-shadow:none}
@S .gal .main{aspect-ratio:1/1}
@S .info .eyb{font:400 .875rem var(--ed-sans);letter-spacing:0;text-transform:none}
@S .info h1{font-size:clamp(2.5rem,5vw,4rem);letter-spacing:-.03em;line-height:1}
@S .pdx .cost{font:400 1.5rem var(--font)}
@S .pill span{border-radius:0;border-color:var(--st-line);font-family:var(--ed-sans)}
@S .pill:has(input:checked) span{border-color:var(--st-ink);background:var(--st-ink);color:var(--st-bg)}
@S .qty,@S .lq{border-radius:0;border-color:var(--st-line);font-family:var(--ed-sans)}
@S .buyrow .btn{border-radius:0;font:500 1rem var(--ed-sans)}
@S .buyrow .btn.ghost{background:none}
@S .pdx .lede{color:var(--st-muted);font-size:1.0625rem}
@S .acc summary{font:400 1.125rem var(--font)}
@S .acc,@S .accs{border-color:var(--st-line)}
@S .accs{border-top-color:var(--st-ink)}
@S .rel{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-top:4rem}
@S .rel h2{margin-bottom:1.5rem;padding-top:1.5rem;border-top:1px solid var(--st-ink);font-size:clamp(1.75rem,3vw,2.5rem);font-weight:400;letter-spacing:-.02em}
@S .rc h3{font:400 1.25rem/1.2 var(--font)}
@S .rc .plate{background:var(--st-p3)}
@S .cartx{gap:3rem}
@S .th{border-bottom-color:var(--st-ink);font:400 .875rem var(--ed-sans);letter-spacing:0;text-transform:none}
@S .line{border-color:var(--st-line)}
@S .line .rt b{font:400 1.5rem/1.15 var(--font);letter-spacing:-.02em}
@S .line .plate{background:var(--st-p1)}
@S .sumpanel{padding:1.5rem 0 0;border-top:1px solid var(--st-ink);background:none}
@S .sumtot span,@S .sumtot b{font:400 1.5rem var(--font)}
@S .sumpanel .btn{border-radius:0}
@S .sf{width:100%;max-width:none;margin:4rem 0 0;padding:0 var(--gutter) 2rem;background:none;color:var(--st-ink)}
@S .fg{width:100%;max-width:var(--wide);margin-inline:auto;padding:1.5rem 0 2rem;border-top:1px solid var(--st-ink)}
@S .fh{font:400 1.25rem/1.2 var(--font)}
@S .fc,@S .fs{color:var(--st-muted);font:400 .875rem var(--ed-sans)}
@S .fs{width:100%;max-width:var(--wide);margin-inline:auto;border-top:1px solid var(--st-line)}
@S .nlf{border:0;border-bottom:1px solid var(--st-ink);border-radius:0;padding:0;color:var(--st-muted);font:400 .875rem var(--ed-sans)}
@media(max-width:820px){
@S .sp{grid-template-columns:minmax(0,1fr);align-items:start}
@S .product{padding:1rem 1rem 1.5rem}
}
@media(max-width:40rem){
@S .sh{grid-template-columns:2.5rem minmax(0,1fr) auto;grid-template-areas:"bg wm tools";align-items:center;column-gap:.5rem;padding:.75rem 0}
@S .wm{font-size:1.5rem;justify-self:center;text-align:center}
@S .sh .bg{display:block}
@S .sh nav{display:none}
@S .sh:has(.bg[open]) nav{display:flex;border-bottom:1px solid var(--st-ink);background:var(--st-bg)}
}
`
const edCountdownCSS = `
@C{--cd-pad:var(--gutter);--cd-t-cap:.875rem;--cd-track:0;--cd-t-clock:clamp(2.5rem,5vw,4rem);background:transparent}
@C .cd-ebar{position:relative;display:flex;flex-wrap:wrap;align-items:baseline;gap:.5rem 2rem;padding:1.25rem var(--gutter) .875rem;border-bottom:0;background:linear-gradient(var(--st-ink),var(--st-ink)) no-repeat left var(--gutter) bottom/calc(100% - 2*var(--gutter)) 1px}
@C .cd-mono{gap:0;align-self:baseline}
@C .cd-mono svg{display:none}
@C .cd-mono span{font:400 1.75rem/1 var(--font);letter-spacing:-.02em;text-transform:none;color:var(--st-ink)}
@C .cd-elinks{margin-left:auto;gap:.5rem 1.75rem}
@C .cd-elinks a{padding:0;font:400 .875rem/1.4 var(--ed-sans);letter-spacing:0;text-transform:none;color:var(--st-muted);box-shadow:none}
@C .cd-elinks a[aria-current]{color:var(--st-ink);text-decoration:underline;text-decoration-thickness:1px;text-underline-offset:.45em}
@C .cd-ebar .btn{min-height:0;padding:.7rem 1.25rem;background:var(--st-action);color:var(--st-bg);font:500 .875rem/1 var(--ed-sans);letter-spacing:.01em}
@C .cd-dots{display:none}
@C .cd-mast{align-items:flex-start;gap:1.25rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:clamp(3rem,7vw,6rem) 0 4rem}
@C .ed-cd{display:grid;grid-template-columns:minmax(0,7fr) minmax(0,4fr);gap:clamp(1.5rem,5vw,4rem);align-items:end}
@C .ed-cd .ed-main{display:flex;flex-direction:column;align-items:flex-start;gap:1.25rem}
@C .ed-cd .ed-aside .ed-fig{margin:0}
@C .ed-cd .ed-plate{aspect-ratio:1/1}
@C .ed-cd .clk{grid-column:1/-1;max-width:none;margin-top:1rem}
@C .ed-cd .clock{max-width:44rem}
@C .cd-mast .ed-kick{margin-bottom:.5rem}
@C .ed-when{margin-top:1.5rem;font:400 1.0625rem/1.4 var(--ed-sans);color:var(--st-ink);font-variant-numeric:tabular-nums}
@C .lede{max-width:34rem;color:var(--st-muted);font-size:1.1875rem;font-style:normal;line-height:1.6}
@C .clk{width:100%;max-width:40rem;margin-top:1.5rem}
@C .when{order:2;font:400 .875rem var(--ed-sans);font-style:normal;color:var(--st-muted)}
@C .clock{--cd-cell:1.5rem;max-width:none;padding:1rem 0;border-block:0;border-top:1px solid var(--st-ink);border-bottom:1px solid var(--st-line)}
@C .clock>div{padding:0 1.5rem}
@C .clock>div:first-child{padding-left:0}
@C .clock>div+div{border-left:1px solid var(--st-line)}
@C .clock>div+div::before{display:none}
@C .clock b{font-size:var(--cd-t-clock);letter-spacing:-.03em;line-height:1}
@C .clock span{margin-top:.5rem;font:400 .875rem var(--ed-sans);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-begin{display:none}
@C .cd-ch{width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:3rem 0 4rem;gap:2rem clamp(2rem,6vw,5rem);border-top:1px solid var(--st-ink);grid-template-columns:minmax(0,4fr) minmax(0,7fr)}
@C .cd-ch.first{border-top:1px solid var(--st-ink);padding-top:3rem}
@C .cd-side .lbl{font:400 .875rem var(--ed-sans);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-side h2,@C h1.cd-t{font-size:clamp(1.75rem,3vw,2.5rem);font-weight:400;letter-spacing:-.02em;line-height:1.1}
@C .cd-side .lede{font-size:1.0625rem}
@C .sched .row{padding:1.25rem 0;border-bottom:1px solid var(--st-line)}
@C .sched .row:first-child{padding-top:1.25rem}
@C .sched .row:last-child{padding-bottom:1.25rem;border-bottom:1px solid var(--st-line)}
@C .rows{border-top:1px solid var(--st-ink)}
@C .sched .t{font:400 .9375rem var(--ed-sans);letter-spacing:0;text-transform:none;font-variant-numeric:tabular-nums;color:var(--st-muted)}
@C .sched .rt b{font:400 1.75rem/1.15 var(--font);letter-spacing:-.02em}
@C .sched .rt small{margin-top:.25rem;color:var(--st-muted);font-size:1rem;font-style:normal}
@C .sched .meta{font:400 .9375rem var(--ed-sans);letter-spacing:0;text-transform:none}
@C .btn.lg{min-height:3.125rem;padding:1rem 1.75rem;background:var(--st-action);color:var(--st-bg);font:500 1rem/1 var(--ed-sans);letter-spacing:.01em}
@C .link{color:var(--st-ink)}
@C .fld .lbl{font:400 .875rem var(--ed-sans);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .inp{border:0;border-bottom:1px solid var(--st-ink);border-radius:0;background:none;padding-inline:0;color:var(--st-muted)}
@C .cd-choice{border:1px solid var(--st-line);background:none;border-radius:0}
@C .cd-choice b{font:400 1.5rem/1.2 var(--font)}
@C .cd-choice[aria-pressed=true]{border-color:var(--st-ink);box-shadow:inset 0 0 0 1px var(--st-ink)}
@C .cd-sign{align-items:flex-start;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:3rem 0 2.5rem;border-top:1px solid var(--st-ink);text-align:left}
@C .cd-sign svg{display:none}
@C .cd-sign b{font:400 clamp(1.75rem,3vw,2.5rem)/1.1 var(--font);font-style:normal;letter-spacing:-.02em}
@C .cd-sign span,@C .cd-foot{font:400 .875rem var(--ed-sans);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-foot{width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:1.25rem 0 3rem;border-top:1px solid var(--st-line)}
@media(max-width:820px){
@C .cd-ch{grid-template-columns:minmax(0,1fr);gap:1.5rem;padding:2rem 0 2.5rem}
@C .ed-cd{grid-template-columns:minmax(0,1fr);gap:1.5rem}
@C .ed-cd .ed-aside{order:3}
@C .ed-cd .ed-plate{aspect-ratio:4/3}
@C .cd-elinks{margin-left:0}
@C .clock>div{padding:0 .75rem}
}
`
const edContentCSS = `
@st .pl [fill^="url(#h"]{display:none}
@st .pl .mu{mix-blend-mode:normal}
@st .pl[data-art=cv]{--q0:var(--st-p2);--q1:var(--st-p1);--q2:var(--st-p3);--q3:var(--st-ink);--q4:var(--st-bg);--ql:var(--st-bg);--qd:var(--st-mid);--pp:var(--st-bg);--pt0:var(--st-p1);--pt2:var(--st-p3);--o0:var(--st-ink);--o1:var(--st-ink);--o2:var(--st-ink)}
@st .pl .xw{fill:var(--st-ink)}
@st .pl .wm{font-family:var(--font);font-weight:400;letter-spacing:-.03em;text-transform:none}
@st .pl .sx{font-family:var(--font);font-weight:400}
@B .bh{display:block;padding:clamp(3rem,7vw,6rem) 0 2rem}
@B .ed-bh .ed-kick{display:block;margin-bottom:1.5rem}
@B .ed-bh h1{display:block;margin:0;color:var(--st-ink);font-family:var(--font)}
@B .ed-bh .lede{display:block;max-width:34rem;margin-top:2rem;color:var(--st-muted);font-family:var(--font);font-size:1.1875rem;font-weight:400;line-height:1.6;letter-spacing:0}
@B .fr{gap:clamp(1.5rem,5vw,4rem);margin-top:2rem;padding-top:2rem;border-top:1px solid var(--st-ink)}
@B .fr .pl{aspect-ratio:12/7;border-radius:0}
@B .fr .ft{padding-top:0;border-top:0;font-family:var(--font)}
@B .fr h2{max-width:none;font-size:clamp(1.75rem,3vw,2.5rem);font-weight:400;line-height:1.1;letter-spacing:-.02em}
@B .fr .deck{max-width:24rem;margin-top:1rem;color:var(--st-muted);font:400 1.1875rem/1.6 var(--font)}
@B .mr{display:flex;align-items:center;gap:.5rem;margin-bottom:.75rem;color:var(--st-muted);font:400 .875rem var(--ed-sans);letter-spacing:0;text-transform:none}
@B .mr .more{display:none}
@B .sq{border-radius:0;border-color:var(--st-ink);background:none;color:var(--st-ink)}
@B .sq:hover{background:var(--st-ink);color:var(--st-bg)}
@B .cnt2{font:400 .875rem var(--ed-sans);letter-spacing:0;color:var(--st-muted)}
@B .idx{margin-top:4rem}
@B .stat{padding:0 0 1rem;border-bottom:0;font:400 1.5rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@B .stat b{color:var(--st-ink);font-weight:400}
@B .tools{margin-top:0;padding:.75rem 0;border-top:1px solid var(--st-ink);border-bottom:1px solid var(--st-line);justify-content:flex-start}
@B .ctl{height:auto;padding:0;border:0;border-radius:0;background:none;color:var(--st-ink);font:400 .875rem var(--ed-sans)}
@B .ctl.srch{width:auto;margin-left:auto;color:var(--st-muted)}
@B .cards{margin-top:0;gap:0;overflow:hidden}
@B .story{margin-left:-1px;padding:1.5rem;border-left:1px solid var(--st-line);border-bottom:1px solid var(--st-line)}
@B .story .pl,@B .cards .pl{border-radius:0}
@B .story :is(h2,h3){max-width:none;margin-top:1.25rem;font:400 1.75rem/1.1 var(--font);letter-spacing:-.02em}
@B .story .deck{color:var(--st-muted);font:400 1rem/1.5 var(--font)}
@B .bf{margin:4rem 0 0;padding:1.5rem 0 0;border-top:1px solid var(--st-ink);background:none;color:var(--st-muted);font:400 .875rem var(--ed-sans)}
@B .bf>span{color:var(--st-ink);font:400 1.25rem var(--font)}
@B .bf a:hover{color:var(--st-link)}
@st .app:has(.bp) .tb,@st .app:has(.ps) .tb,@st .app .tb{position:relative;height:auto;padding:1.25rem var(--gutter) .875rem;align-items:baseline;gap:.5rem 2rem;border-bottom:0;background:linear-gradient(var(--st-ink),var(--st-ink)) no-repeat left var(--gutter) bottom/calc(100% - 2*var(--gutter)) 1px}
@st .app:has(.bp) .tb .brand span,@st .app:has(.ps) .tb .brand span{font:400 1.75rem/1 var(--font);letter-spacing:-.02em;text-transform:none}
@st .app:has(.bp) .tb nav{margin-inline:0 0;margin-left:auto;gap:1.75rem}
@st .app:has(.bp) .tb nav a,@st .app:has(.ps) .tb nav a{height:auto;padding:0;border:0;border-radius:0;background:none;font:400 .875rem/1.4 var(--ed-sans);color:var(--st-muted)}
@st .app:has(.bp) .tb nav a.on,@st .app:has(.ps) .tb nav a.on{background:none;color:var(--st-ink)}
@st .app:has(.bp) .tb nav a.on{text-decoration:underline;text-decoration-thickness:1px;text-underline-offset:.45em}
@st .app:has(.ps) .tb .brand{margin-right:0}
@st .app:has(.bp) .mn,@st .app:has(.ps) .mn,@st .app:has(.bl) .mn{padding:0 var(--gutter) 4rem}
@st .app:has(.bp) .tb .sq{display:none}
@B{max-width:var(--wide)}
@B .ah{align-items:flex-start;padding-top:clamp(3rem,7vw,5rem);text-align:left}
@B .ah h1{max-width:none;font:400 clamp(2.5rem,6vw,5rem)/.98 var(--font);letter-spacing:-.035em}
@B .ah .eyb{font:400 .875rem var(--ed-sans);letter-spacing:0;text-transform:none}
@B .ar>.pl{max-width:none;aspect-ratio:16/7;border-radius:0}
@B .bdy{grid-template-columns:minmax(0,3fr) minmax(0,34em) minmax(0,3fr);column-gap:clamp(1.5rem,5vw,4rem)}
@B .side{justify-self:start;grid-column:1;width:100%;max-width:12rem;font:400 .875rem var(--ed-sans)}
@B .side>div{border-top:1px solid var(--st-line)}
@B .side dt{font-weight:500}
@B .copy,@B .thr{font-family:var(--font)}
@B .copy p{margin-top:1.25rem;font-size:1.1875rem;line-height:1.6;text-wrap:pretty}
@B .copy .note{font-style:normal;font-size:1.1875rem;color:var(--st-ink)}
@B .copy>p:first-child::first-letter{float:left;padding:.3rem .55rem 0 0;color:var(--st-link);font-size:3.6rem;line-height:.8}
@B .copy h2{margin-top:3rem;margin-bottom:1rem;font:400 clamp(1.75rem,3vw,2.25rem)/1.1 var(--font);letter-spacing:-.02em}
@B .fig .pl{border-radius:0}
@B .fig figcaption{font:italic .9375rem var(--font);color:var(--st-muted)}
@B .toc{height:3rem;margin:0 0 2.5rem;padding-inline:0;border-color:var(--st-line);font:400 .875rem var(--ed-sans)}
@B .thread h2{font:400 1.75rem var(--font)}
@st .app .ps{max-width:var(--wide);margin-inline:auto}
@P .pfh{display:grid;padding-top:0}
@P .ed-phero{padding:clamp(3rem,7vw,6rem) 0 3rem}
@P.cs .pfh{padding-top:clamp(3rem,6vw,5rem)}
@P h1.display{max-width:none;font-size:clamp(2.5rem,6vw,5rem);line-height:.98;letter-spacing:-.035em}
@P .pfd{margin-top:2rem}
@P .cnt{max-width:34rem;color:var(--st-muted);font-size:1.1875rem;line-height:1.6}
@P.cs .dsc .cnt{color:var(--st-ink)}
@P.cs .hero-plate .pl{border-radius:0}
@P .pair .pl{border-radius:0}
@P .ed-side .ed-kick{margin-bottom:1rem}
@P .ed-side .btn{margin-top:1.75rem}
@P .work{gap:4rem 2rem;margin-top:1rem;padding-top:1.5rem;border-top:1px solid var(--st-ink);align-items:start}
@P .tile .pl{aspect-ratio:3/2;border-radius:0;border:0}
@P .tile:nth-child(odd) .pl{aspect-ratio:4/3}
@P .tile h2{margin-top:1rem;font:400 1.75rem/1.1 var(--font);letter-spacing:-.02em}
@P .tile p{max-width:none;margin-top:.35rem;color:var(--st-muted);font-size:1rem;line-height:1.5}
@P .tile .stamp{margin-top:.5rem;font:400 .875rem var(--ed-sans);color:var(--st-muted)}
@P .pff{margin:4rem 0 0;padding:1.5rem 0 3rem;background:none;color:var(--st-muted);border-top:1px solid var(--st-ink)}
@P .pff .fw{display:none}
@P .pff .fl{margin-top:0;font:400 .875rem var(--ed-sans)}
@P .pff a,@P .pff .fl span{color:var(--st-muted)}
@P .pff a:hover{color:var(--st-link)}
@P .wd{display:none}
@P .facts>div{border-bottom:1px solid var(--st-ink)}
@P .facts dt{font:400 .875rem var(--ed-sans);color:var(--st-muted)}
@P .facts dd{font:400 1.5rem/1.2 var(--font)}
@P .tags li{border-radius:0;background:none;box-shadow:inset 0 0 0 1px var(--st-line);font-family:var(--ed-sans)}
@media(min-width:821px){@P .tile:nth-child(even){margin-top:5rem}}
@media(max-width:820px){
@B .bdy{display:flex;flex-direction:column;gap:1.5rem}
@B .side{max-width:34em}
@B .fr .pl{aspect-ratio:4/3}
@B .story{padding:1rem 0 1.5rem;border-left:0}
@B .ed-bh .lede{margin-top:1.5rem}
@P .tile:nth-child(even){margin-top:0}
}
`
const edGameCSS = `
@st .ph.ed-ph{display:grid;grid-template-columns:minmax(0,7fr) minmax(0,4fr);gap:clamp(1.5rem,5vw,4rem);align-items:end;padding:clamp(2.5rem,6vw,5rem) 0 2rem;border-bottom:1px solid var(--st-ink)}
@st .ed-ph .ed-side .sub{max-width:22rem;margin:0;color:var(--st-muted);font-size:1.1875rem;line-height:1.6}
@st .ph{align-items:flex-end;padding:clamp(2.5rem,6vw,4.5rem) 0 1.5rem;border-bottom:1px solid var(--st-ink)}
@st .ph h1{margin:0;font-size:clamp(2.25rem,5vw,3.75rem);letter-spacing:-.03em;line-height:1}
@st .ph .eyb{margin-bottom:.75rem}
@st .gm{gap:clamp(2rem,5vw,4rem)}
@st .cell{border-radius:0;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line)}
@st .cell.lit{background:var(--st-a1)}
@st .hud{border-top-color:var(--st-ink)}
@st .hud .row{border-bottom-color:var(--st-line)}
@st .lbl.lbl{font:400 .9375rem var(--ed-sans)}
@st .hud .big{font:400 2.25rem/1 var(--font);letter-spacing:-.02em;font-variant-numeric:lining-nums tabular-nums}
@st .num{font-family:var(--font)}
@st .rank{font:400 .9375rem var(--ed-sans)}
@st .ctl .bar,@st .bar{height:2px;border-radius:0;background:var(--st-line)}
@st .bar i{border-radius:0;background:var(--st-ink)}
@st .ctl .rows{border-top-color:var(--st-ink)}
@st .rows{border-top-color:var(--st-ink)}
@st .row{border-bottom-color:var(--st-line)}
@st .row .rt b{font:400 1.5rem/1.15 var(--font);letter-spacing:-.02em}
@st .gcab{border-radius:0;box-shadow:none;border:1px solid var(--st-ink);background:none}
@st .gbg,@st .gstage,@st .ghud{border-bottom-color:var(--st-line)}
@st .gcard{border-radius:0;box-shadow:inset 0 0 0 1px var(--st-line);background:none}
@st .gbar{border-radius:0;box-shadow:none;background:var(--st-line)}
@st .gbar i{background:var(--st-ink)}
@media(max-width:820px){@st .ph.ed-ph{grid-template-columns:minmax(0,1fr);align-items:start}}
`
