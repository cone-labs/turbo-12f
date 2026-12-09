package ui

import (
	"fmt"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Blog and portfolio are drawn after real sites, chosen by the spec's mood (design/mock-references/blog-portfolio.md):
//
//	blog       paper   Anthropic Engineering: a statement, a featured row, a grid of square plates
//	           linear  Linear Now: quiet cards with hairline gutters, an archive after six
//	           card    Maggie Appleton: bordered paper cards, light subtitle
//	portfolio  studio  Pentagram: an airy title, a 12-column grid of 3/2 plates
//	           calm    Samuel Kraft: one column of dark pictures
const (
	flPaper  = "paper"
	flLinear = "linear"
	flCard   = "card"
	flStudio = "studio"
	flCalm   = "calm"
)

func blogFlavour(mood string) string {
	switch mood {
	case "techy", "dark":
		return flLinear
	case "elegant":
		return flCard
	}
	return flPaper
}

func portfolioFlavour(mood string) string {
	switch mood {
	case "calm", "elegant", "warm":
		return flCalm
	}
	return flStudio
}

// loud is a mood that wants saturated colour: festive, playful and bold pages; warm and calm ones stay tinted and
// set their titles a weight lighter.
func (c *mockCtx) loud() bool {
	return c.spec.Mood == "festive" || c.spec.Mood == "playful" || c.spec.Mood == "bold"
}

func (c *mockCtx) soft() string {
	if c.spec.Mood == "warm" || c.spec.Mood == "calm" {
		return " data-soft"
	}
	return ""
}

func (c *mockCtx) dark() bool { return readableOn(c.th.Background) == "#ffffff" }

// contentVars hands the plates and the long text their colours: --q0..--q4 are the project's primary, secondary,
// accent, ink and paper; --f0..--f4 the flat fills (a tint of each colour, a blend of two, and paper); --body is the
// reading colour, the text at 85% when that stays AAA on the page; --dk the dark ground of a picture and --ic the icon drawn on it, the primary lightened when it would sink into the ground.
func (c *mockCtx) contentVars() string {
	th := c.th
	body := mix(th.Background, th.Text, .85)
	if rolecontext.Contrast(body, th.Background) < 7 {
		body = th.Text
	}
	dk := mix(th.Text, th.Background, .06)
	if c.dark() {
		dk = mix(th.Background, th.Text, .1)
	}
	light := th.Background
	if c.dark() {
		light = th.Text
	}
	icon := th.Primary
	for t := .2; t <= 1 && rolecontext.Contrast(icon, dk) < 3; t += .1 {
		icon = mix(th.Primary, light, t)
	}
	return fmt.Sprintf(`--q0:%s;--q1:%s;--q2:%s;--q3:%s;--q4:%s;--ql:%s;--qd:%s;--f0:%s;--f1:%s;--f2:%s;--f3:%s;--f4:%s;--body:%s;--dk:%s;--ic:%s`,
		th.Primary, th.Secondary, th.Accent, th.Text, th.Background, light, dk,
		mix(th.Background, th.Primary, .7), mix(th.Background, th.Accent, .7), mix(th.Background, th.Secondary, .7),
		mix(th.Background, mix(th.Primary, th.Accent, .5), .7), mix(th.Background, th.Text, .07), body, dk, icon)
}

func (c *mockCtx) blogCSS() string {
	ui := "var(--font)"
	if c.design.Brand && c.spec.Font == "serif" && blogFlavour(c.spec.Mood) == flPaper {
		ui = fontStacks["sans"]
	}
	return plateArtCSS + blogStyle + ":root{--ui:" + ui + "}body.t-blog .tb{font-family:var(--ui)}"
}

// fitCols picks, from the column counts a grid may have, the one that leaves the fewest empty places in its last row;
// when two tie, the larger wins.
func fitCols(n int, options ...int) int {
	best, gap := options[0], n
	for _, o := range options {
		if g := (o - n%o) % o; g < gap || g == gap && o > best {
			best, gap = o, g
		}
	}
	return best
}

func cardCols(n int) (wide, mid int) {
	switch {
	case n <= 3:
		return max(n, 1), max(min(n, 3), 1)
	case n == 4:
		return 2, 2
	}
	return 3, 3
}

func heading(level int, t string) string {
	return fmt.Sprintf(`<h%d>%s</h%d>`, level, esc(t), level)
}

func eyb(t string) string {
	if t == "" {
		return ""
	}
	return `<p class="eyb">` + esc(t) + `</p>`
}

func (c *mockCtx) blogHead(withCta bool) string {
	s := c.scr
	var b strings.Builder
	fmt.Fprintf(&b, `<header class="bh" data-k="header">%s<h1>%s</h1>`, eyb(s.Eyebrow), esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(s.Tagline))
	}
	if withCta && s.Cta != "" {
		fmt.Fprintf(&b, `<div class="acts-row"><button type="button" class="btn ghost chip">%s</button></div>`, esc(s.Cta))
	}
	b.WriteString(`</header>`)
	return b.String()
}

func (c *mockCtx) blogFooter() string {
	var b strings.Builder
	fmt.Fprintf(&b, `<footer class="bf" data-k="footer"><span>%s</span><nav aria-label="Footer">`, esc(c.spec.Brand))
	for _, s := range c.spec.Screens[:min(len(c.spec.Screens), 4)] {
		fmt.Fprintf(&b, `<a href="%s" data-screen="%s">%s</a>`, esc(c.screenURL(s.ID)), esc(s.ID), esc(s.Name))
	}
	b.WriteString(`</nav></footer>`)
	return b.String()
}

func (c *mockCtx) blogCard(fl string, it rolecontext.MockItem, i, wide, mid, at int, deck bool, h int) string {
	var b strings.Builder
	cls := "story row-toggle"
	if fl == flLinear {
		if at%wide != 0 {
			cls += " dw"
		}
		if at%mid != 0 {
			cls += " dm"
		}
	}
	fmt.Fprintf(&b, `<article class="%s">`, cls)
	switch fl {
	case flPaper:
		b.WriteString(eyb(it.Meta) + tintPlate(i, 1, c.loud()) + heading(h, it.Title))
		if deck {
			b.WriteString(pText(it.Text, "deck"))
		}
	case flLinear:
		b.WriteString(linePlate(i) + heading(h, it.Title) + pText(it.Text, "deck"))
		if it.Meta != "" {
			b.WriteString(`<p class="stamp">` + esc(it.Meta) + `</p>`)
		}
	default:
		b.WriteString(cardPlate(i) + heading(h, it.Title) + pText(it.Text, "deck"))
		if it.Meta != "" {
			b.WriteString(`<p class="stamp">` + esc(it.Meta) + `</p>`)
		}
	}
	b.WriteString(`</article>`)
	return b.String()
}

func (c *mockCtx) blogMain() string {
	s, fl := c.scr, blogFlavour(c.spec.Mood)
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page blog b%c"%s data-layout="%s" data-flavour="%s" style="%s">`, fl[0], c.soft(), layoutFeed, fl, c.contentVars())
	if fl == flPaper {
		b.WriteString(hatchDefs)
	}
	items := s.Items
	featured := fl == flPaper && len(items) >= 3
	b.WriteString(c.blogHead(!featured))
	first := 0
	if featured {
		f := items[0]
		fmt.Fprintf(&b, `<article class="fr row-toggle" data-k="featured" data-vis>%s<div class="ft">%s<h2>%s</h2>%s<button type="button" class="btn ghost chip">%s%s</button></div></article>`,
			tintPlate(0, 2, false), eyb(f.Meta), esc(f.Title), pText(f.Text, "deck"), esc(cmpStr(s.Cta, "Read post")), iconArrow)
		first = 1
	}
	grid, archive := items[first:], []rolecontext.MockItem(nil)
	if fl == flLinear && len(grid) > 6 {
		grid, archive = grid[:6], grid[6:]
	}
	if len(grid) > 0 {
		wide, mid := gridCols(len(grid))
		switch {
		case fl == flCard:
			wide, mid = cardCols(len(grid))
		case len(grid) > 4:
			wide, mid = fitCols(len(grid), 4, 3), fitCols(len(grid), 3, 2)
		}
		ar := "1/1"
		if wide <= 2 {
			ar = "2/1"
		}
		level := 2 + first
		fmt.Fprintf(&b, `<div class="cards" data-k="posts" style="--c:%d;--cm:%d;--ar:%s">`, wide, mid, ar)
		for at, it := range grid {
			b.WriteString(c.blogCard(fl, it, first+at, wide, mid, at, wide <= 2, level))
		}
		b.WriteString(`</div>`)
	}
	if len(archive) > 0 {
		b.WriteString(`<section class="arc" data-k="archive"><h2 class="lbl">Archive</h2><ul class="rows">`)
		for _, it := range archive {
			fmt.Fprintf(&b, `<li class="row row-toggle"><div class="rt"><b>%s</b></div>%s</li>`, esc(it.Title), meta("", it.Meta))
		}
		b.WriteString(`</ul></section>`)
	}
	b.WriteString(c.blogFooter() + `</div>`)
	return b.String()
}

func (c *mockCtx) articleMain() string {
	s, fl := c.scr, blogFlavour(c.spec.Mood)
	thread := commentThread(s)
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page blog art b%c" data-layout="detail" data-flavour="%s" style="%s">`, fl[0], fl, c.contentVars())
	var hero string
	switch fl {
	case flPaper:
		b.WriteString(hatchDefs)
		hero = tintPlate(0, 2, false)
	case flLinear:
		hero = linePlate(0)
	default:
		hero = cardPlate(1)
	}
	b.WriteString(`<article class="ar" data-k="detail"><header class="ah">`)
	if fl != flLinear {
		b.WriteString(eyb(s.Eyebrow))
	}
	fmt.Fprintf(&b, `<h1>%s</h1></header>%s`, esc(s.Headline), hero)
	if fl == flLinear && s.Eyebrow != "" {
		fmt.Fprintf(&b, `<p class="by">%s</p>`, esc(s.Eyebrow))
	}
	b.WriteString(`<div class="copy">`)
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="note">%s</p>`, esc(s.Tagline))
	}
	if !thread {
		for _, it := range s.Items {
			fmt.Fprintf(&b, `<h2>%s</h2>%s%s`, esc(it.Title), eyb(it.Meta), pText(it.Text, ""))
		}
	}
	b.WriteString(`</div></article>`)
	if thread {
		b.WriteString(`<section class="thread thr"><h2>Comments</h2><ul class="rows">`)
		for _, it := range s.Items {
			initial := "•"
			if r := []rune(strings.TrimSpace(it.Meta)); len(r) > 0 {
				initial = strings.ToUpper(string(r[:1]))
			}
			fmt.Fprintf(&b, `<li class="row row-toggle"><span class="av" aria-hidden="true">%s</span><div class="rt"><b>%s</b>%s</div>%s</li>`, esc(initial), esc(it.Title), small(it.Text), meta("", it.Meta))
		}
		b.WriteString(`</ul>`)
		if _, what, ok := creates(s.Cta); ok {
			fmt.Fprintf(&b, `<div class="compose">%s<span class="in">%s</span><button type="button" class="btn">%s</button></div>`, iconPlus, esc(composerHint("", what)), esc(s.Cta))
		} else if s.Cta != "" {
			fmt.Fprintf(&b, `<div class="acts-row">%s</div>`, c.ctaButton(""))
		}
		b.WriteString(`</section>`)
	} else if s.Cta != "" {
		fmt.Fprintf(&b, `<div class="acts-row thr">%s</div>`, c.ctaButton("lg"))
	}
	b.WriteString(c.blogFooter() + `</div>`)
	return b.String()
}

const blogStyle = `
.blog,.pf{overflow-wrap:break-word}
.blog{gap:var(--s8)}
.bh{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s4);padding-top:var(--s6)}
.bh h1{max-width:none}
.btn.chip{background:var(--field);border-radius:var(--r-sm)}
.btn.chip:hover{filter:none;background:var(--line)}
.cards{display:grid;grid-template-columns:repeat(var(--c),minmax(0,1fr));gap:var(--s7) var(--s4)}
.story{display:flex;flex-direction:column;min-width:0}
.cards .pl{aspect-ratio:var(--ar)}
.story :is(h2,h3){font-family:var(--ui)}
.bf{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:var(--s3) var(--s6);padding-top:var(--s5);border-top:1px solid var(--line);color:var(--muted);font-size:var(--t-sm)}
.bf nav{display:flex;flex-wrap:wrap;gap:var(--s2) var(--s5)}
.bf a{padding-block:var(--s1)}
.bf a:hover{color:var(--text)}
@container (max-width:60rem){.cards{grid-template-columns:repeat(var(--cm),minmax(0,1fr))}}
@container (max-width:36rem){.cards{grid-template-columns:minmax(0,1fr)}.blog{gap:var(--s7)}}

.bp .bh h1{font-size:var(--t-title);font-weight:400;line-height:1.25;letter-spacing:-.01em;text-wrap:pretty}
.bp .bh .eyb,.bp .story .eyb{font-family:var(--ui)}
.bp .fr{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,2fr);gap:var(--s5)}
.bp .fr .pl{grid-column:2;grid-row:1;aspect-ratio:12/7}
.bp .fr .ft{grid-column:1;grid-row:1;display:flex;flex-direction:column;align-items:flex-start;gap:var(--s3);padding-top:var(--s7);border-top:1px solid var(--line);font-family:var(--ui)}
.bp .fr h2{margin-bottom:var(--s2);font-size:var(--t-xl);font-weight:700;line-height:1.3}
.bp .fr .deck{color:var(--text);font-size:var(--t-sm);line-height:1.5}
.bp .fr .btn{margin-top:auto}
.bp .story .eyb{margin-bottom:var(--s2)}
.bp .story :is(h2,h3){margin-top:var(--s4);font-size:var(--t-md);font-weight:700;line-height:1.3}
.bp[data-soft] .story :is(h2,h3),.bp[data-soft] .fr h2{font-weight:600}
.bp .story .deck{margin-top:var(--s2);color:var(--muted);font-size:var(--t-sm)}
@container (max-width:48rem){.bp .fr{grid-template-columns:minmax(0,1fr)}.bp .fr .pl,.bp .fr .ft{grid-column:1;grid-row:auto}.bp .fr .ft{padding-top:var(--s5)}.bp .fr .btn{margin-top:var(--s3)}}

.bl .bh{padding-top:var(--s7)}
.bl .bh h1{font-size:var(--t-title);font-weight:500;line-height:1.1;letter-spacing:-.022em}
.bl .bh .lede{font-size:var(--t-md)}
.bl .cards{gap:var(--s8)}
.bl .story{position:relative}
.bl .story .pl{aspect-ratio:16/9;border:1px solid var(--line);border-radius:var(--r-sm);background:var(--field)}
.bl .story :is(h2,h3){margin-top:var(--s5);font-size:var(--t-lg);font-weight:500;line-height:1.33;letter-spacing:-.012em}
.bl .story .deck{margin-top:var(--s2);color:var(--muted);font-size:var(--t-sm);line-height:1.7}
.bl .story .stamp{margin-top:auto;padding-top:var(--s5);color:var(--muted);font-size:var(--t-xs)}
.bl .story.dw::before{content:"";position:absolute;top:0;bottom:0;left:calc(var(--s8) / -2);width:1px;background:var(--line)}
.bl .arc .rows .row{align-items:center;min-height:3.5rem;padding-block:var(--s3)}
.bl .arc .rt b{font-size:var(--t-sm)}
.bl .arc h2{margin-bottom:var(--s3);font-size:var(--t-xl);font-weight:500;letter-spacing:-.022em;color:var(--text)}
@container (max-width:60rem){.bl .cards{gap:var(--s7)}.bl .story.dw::before{display:none}.bl .story.dm::before{content:"";display:block;position:absolute;top:0;bottom:0;left:calc(var(--s7) / -2);width:1px;background:var(--line)}}
@container (max-width:36rem){.bl .story.dm::before{display:none}}

.bc .bh h1{font-size:var(--t-display);font-weight:400;line-height:1.1;letter-spacing:-.02em;text-wrap:pretty}
.bc .bh .lede{max-width:none;color:var(--muted);font-size:var(--t-title);font-weight:300;line-height:1.4}
.bc .cards{gap:var(--s4)}
.bc .story{padding:var(--s5);border:1px solid var(--line);border-radius:var(--r);background:var(--surface)}
.bc .story .pl{aspect-ratio:1/1}
.bc .story :is(h2,h3){margin-top:var(--s3);font-size:var(--t-xl);font-weight:400;line-height:1.3}
.bc .story .deck{margin-top:var(--s2);color:var(--muted);font-size:var(--t-sm);line-height:1.5}
.bc .story .stamp{margin-top:auto;padding-top:var(--s3);color:var(--muted);font-size:var(--t-sm)}

.art{gap:var(--s7)}
.ar{--ag:calc(var(--s7) + var(--s4));display:flex;flex-direction:column;gap:var(--ag)}
.ah{display:flex;flex-direction:column;align-items:center;gap:var(--s3);padding-top:var(--s6);text-align:center}
.ah h1{max-width:var(--measure);font-size:var(--t-title);line-height:1.15}
.ar .pl{width:100%;margin-inline:auto}
.copy{width:100%;margin-inline:auto}
.copy p{margin-top:calc(var(--s4) + var(--s1));font-size:var(--t-md);line-height:1.55;text-wrap:pretty}
.copy>:first-child{margin-top:0}
.copy .note{font-style:italic}
.copy h2{margin-top:var(--s7);margin-bottom:var(--s5);font-size:var(--t-xl);line-height:1.2}
.copy h2+p,.copy h2+.eyb{margin-top:0}
.copy .eyb{margin-top:calc(var(--s2) * -1);margin-bottom:var(--s3)}
.thr{width:100%;margin-inline:auto}
.thread.thr{padding-top:var(--s6);border-top:1px solid var(--line)}
.acts-row.thr{justify-content:flex-start}
.bp .ah h1{font-weight:700;font-family:var(--ui)}
.bp .ar .pl{max-width:58rem;aspect-ratio:16/9;border-radius:var(--r-sm)}
.bp .copy,.bp .thr{max-width:34em}
.bp .copy h2{font-family:var(--ui);font-weight:700}
.bl .ah h1{max-width:56rem;font-weight:600;line-height:1.1;letter-spacing:-.022em}
.bl .ar .pl{max-width:61rem;aspect-ratio:11/5;border-radius:var(--r)}
.bl .by{margin-top:calc(var(--ag) * -1 + var(--s4));color:var(--muted);font-size:var(--t-sm);text-align:center}
.bl .copy,.bl .thr{max-width:39rem}
.bl .copy p{color:var(--body);line-height:1.6}
.bl .copy h2{font-weight:600;line-height:1.33;letter-spacing:-.012em}
.bc .ah{align-items:flex-start;width:100%;max-width:34em;margin-inline:auto;text-align:start}
.bc .ah h1{max-width:none;font-size:var(--t-display);font-weight:600;line-height:1.1;letter-spacing:-.02em}
.bc .ar .pl{max-width:34em;aspect-ratio:3/2;border:1px solid var(--line);border-radius:var(--r);background:var(--surface)}
.bc .copy,.bc .thr{max-width:34em}
.bc .copy p{line-height:1.7}
.bc .copy h2{font-weight:400}
@container (max-width:36rem){.ah h1{font-size:var(--t-title)}.bc .ah h1{font-size:var(--t-title)}.bp .ah h1{font-size:var(--t-xl)}}
`

// studioSpans are the widths, in twelfths of the row, of the tiles of a work grid: a row of three, a wide tile beside
// a small one to open (the small one first, as on pentagram.com), and a pair of halves for four.
func studioSpans(n int) []int {
	spans := make([]int, 0, n)
	switch {
	case n == 1:
		return []int{12}
	case n == 2:
		return []int{6, 6}
	case n == 4:
		return []int{6, 6, 6, 6}
	case n%3 == 2:
		spans = append(spans, 4, 8)
	case n%3 == 1:
		spans = append(spans, 4, 8, 8, 4)
	}
	for len(spans) < n {
		spans = append(spans, 4)
	}
	return spans
}

func (c *mockCtx) portfolioMain() string {
	if portfolioFlavour(c.spec.Mood) == flCalm {
		return c.calmWork()
	}
	return c.studioWork()
}

func (c *mockCtx) caseMain() string {
	if portfolioFlavour(c.spec.Mood) == flCalm {
		return c.calmCase()
	}
	return c.studioCase()
}

func (c *mockCtx) pageAttrs(fl, layout string) string {
	extra := ""
	if c.spec.Mood == "techy" || c.spec.Mood == "dark" {
		extra += " data-tech"
	}
	if c.dark() {
		extra += " data-dark"
	}
	return fmt.Sprintf(`data-layout="%s" data-flavour="%s"%s style="%s"`, layout, fl, extra, c.contentVars())
}

func (c *mockCtx) studioWork() string {
	s := c.scr
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page pf ps" %s>`, c.pageAttrs(flStudio, "portfolio"))
	fmt.Fprintf(&b, `<header class="pfh" data-k="header">%s<h1 class="display">%s</h1><div class="pfd">`, eyb(s.Eyebrow), esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="cnt">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(c.ctaButton("") + `</div></header>`)
	if n := len(s.Items); n > 0 {
		odd := ""
		if n%2 == 1 {
			odd = " data-odd"
		}
		fmt.Fprintf(&b, `<div class="work" data-k="work"%s>`, odd)
		for i, sp := range studioSpans(n) {
			it := s.Items[i]
			copies := 1
			if sp >= 8 {
				copies = 2
			}
			fmt.Fprintf(&b, `<article class="tile row-toggle s%d">%s<h2>%s</h2>%s`, sp, flatPlate(i, copies), esc(it.Title), pText(it.Text, ""))
			if it.Meta != "" {
				fmt.Fprintf(&b, `<p class="stamp">%s</p>`, esc(it.Meta))
			}
			b.WriteString(`</article>`)
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

func (c *mockCtx) calmWork() string {
	s := c.scr
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page narrow pf pc" %s>`, c.pageAttrs(flCalm, "portfolio"))
	fmt.Fprintf(&b, `<header class="who" data-k="header"><span class="disc" aria-hidden="true"></span><p class="nm"><b>%s</b>`, esc(c.spec.Brand))
	if s.Eyebrow != "" {
		fmt.Fprintf(&b, `<span class="role">%s</span>`, esc(s.Eyebrow))
	}
	fmt.Fprintf(&b, `</p><h1>%s</h1>`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="bio">%s</p>`, esc(s.Tagline))
	}
	if s.Cta != "" {
		fmt.Fprintf(&b, `<button type="button" class="link">%s%s</button>`, esc(s.Cta), iconArrow)
	}
	b.WriteString(`</header>`)
	if len(s.Items) > 0 {
		b.WriteString(`<section class="projects"><h2 class="lbl">Projects</h2><div class="work" data-k="work">`)
		for i, it := range s.Items {
			fmt.Fprintf(&b, `<article class="tile row-toggle">%s<h3>%s</h3>`, iconPlate(i), esc(it.Title))
			if it.Meta != "" {
				fmt.Fprintf(&b, `<p class="stamp">%s</p>`, esc(it.Meta))
			}
			b.WriteString(pText(it.Text, "") + `</article>`)
		}
		b.WriteString(`</div></section>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

// facts is the case study's table: two to four facts sit in a row, each over a rule in the primary colour (Layout);
// more than that is a plain list of rows.
func facts(items []rolecontext.MockItem) string {
	if len(items) == 0 {
		return ""
	}
	n := len(items)
	cls, style := "facts", ""
	if n > 4 {
		cls += " list"
	} else {
		style = fmt.Sprintf(` style="--n:%d;--nm:%d"`, n, min(n, 2))
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<dl class="%s" data-k="case"%s>`, cls, style)
	for _, it := range items {
		fmt.Fprintf(&b, `<div><dt>%s</dt><dd>%s</dd></div>`, esc(it.Title), esc(cmpStr(it.Text, it.Meta)))
	}
	b.WriteString(`</dl>`)
	return b.String()
}

func tags(eyebrow string) string {
	var b strings.Builder
	for _, t := range strings.Split(eyebrow, " · ") {
		if t = strings.TrimSpace(t); t != "" {
			fmt.Fprintf(&b, `<li>%s</li>`, esc(t))
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return `<ul class="tags">` + b.String() + `</ul>`
}

func (c *mockCtx) studioCase() string {
	s := c.scr
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page pf ps cs" %s>`, c.pageAttrs(flStudio, "case"))
	fmt.Fprintf(&b, `<header class="pfh" data-k="header"><h1 class="display">%s</h1><div class="pfd">%s%s</div></header>`, esc(s.Headline), tags(s.Eyebrow), ghostIf(s.Cta))
	list := len(s.Items) > 4
	if !list {
		b.WriteString(facts(s.Items))
	}
	fmt.Fprintf(&b, `<div class="hero-plate" data-k="cover">%s</div>`, flatPlate(0, 2))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="pull">%s</p>`, esc(s.Tagline))
	}
	if list {
		b.WriteString(`<div class="pull">` + facts(s.Items) + `</div>`)
	}
	fmt.Fprintf(&b, `<div class="pair">%s%s</div></div>`, flatPlate(2, 1), flatPlate(3, 1))
	return b.String()
}

func (c *mockCtx) calmCase() string {
	s := c.scr
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page pf pc cs" %s>`, c.pageAttrs(flCalm, "case"))
	fmt.Fprintf(&b, `<header class="cw" data-k="header"><h1>%s</h1><p class="cm">`, esc(s.Headline))
	if s.Eyebrow != "" {
		fmt.Fprintf(&b, `<span>%s</span>`, esc(s.Eyebrow))
	}
	if s.Cta != "" {
		fmt.Fprintf(&b, `<button type="button" class="link">%s%s</button>`, esc(s.Cta), iconArrow)
	}
	b.WriteString(`</p>`)
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="bio">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(`</header>` + facts(s.Items))
	fmt.Fprintf(&b, `<div class="gal" data-k="cover">%s%s</div>`, screenPlate(), screenPlate())
	first := c.spec.Screens[0]
	fmt.Fprintf(&b, `<div class="cw"><a class="link back" href="%s" data-screen="%s">%sBack to %s</a></div></div>`, esc(c.screenURL(first.ID)), esc(first.ID), iconArrow, esc(first.Name))
	return b.String()
}

const portfolioCSS = plateArtCSS + `
.pf{gap:var(--s7)}
.work .tile{min-width:0}
.tags{list-style:none;display:flex;flex-wrap:wrap;gap:var(--s2)}
.tags li{padding:var(--s1) var(--s2);border-radius:var(--r-sm);background:var(--field);color:var(--muted);font-size:var(--t-sm);line-height:1.25}
.facts{display:grid;grid-template-columns:repeat(var(--n),minmax(0,1fr));gap:var(--s5)}
.facts>div{display:flex;flex-direction:column;gap:var(--s1);padding-bottom:var(--s3);border-bottom:2px solid var(--primary)}
.facts dt{color:var(--muted);font-size:var(--t-md);font-weight:500;line-height:1.4}
.facts dd{font-size:var(--t-xl);font-weight:600;line-height:1.2;text-wrap:balance}
.facts.list{display:block;border-top:1px solid var(--line)}
.facts.list>div{flex-direction:row;align-items:baseline;justify-content:space-between;gap:var(--s4);padding:var(--s3) 0;border-bottom:1px solid var(--line)}
.facts.list dd{font-size:var(--t-md);font-weight:500;text-align:right}
@container (max-width:60rem){.facts:not(.list){grid-template-columns:repeat(var(--nm),minmax(0,1fr))}}
@container (max-width:36rem){.facts:not(.list){grid-template-columns:minmax(0,1fr)}}

.ps .pfh{display:flex;flex-direction:column;padding-top:var(--s7)}
.ps h1.display{margin-top:var(--s1);max-width:24ch;font-weight:400;line-height:1.05;letter-spacing:-.02em}
.ps .pfd{display:flex;flex-wrap:wrap;align-items:flex-end;justify-content:space-between;gap:var(--s4) var(--s6);margin-top:calc(var(--s8) + var(--s5))}
.ps .cnt{max-width:var(--measure);color:var(--muted);font-size:var(--t-md);line-height:1.4}
.ps .work{display:grid;grid-template-columns:repeat(12,minmax(0,1fr));gap:var(--s7) var(--s3)}
.ps .s4{grid-column:span 4}.ps .s6{grid-column:span 6}.ps .s8{grid-column:span 8}.ps .s12{grid-column:span 12}
.ps .tile .pl{aspect-ratio:3/2}
.ps .tile.s12 .pl{aspect-ratio:21/9}
.ps .tile h2{margin-top:var(--s2);font-weight:400;line-height:1.25}
.ps .tile p{color:var(--muted);line-height:1.4}
.ps .tile .stamp{margin-top:var(--s1);font-size:var(--t-sm)}
.ps[data-dark] .pl{border:1px solid var(--line)}
.ps[data-tech] .facts dd{font-family:var(--mono);font-size:var(--t-lg)}
@container (max-width:60rem){.ps .work{grid-template-columns:repeat(2,minmax(0,1fr))}.ps .work .tile{grid-column:auto}.ps .work[data-odd] .tile:first-child{grid-column:1/-1}.ps .tile.s12 .pl{aspect-ratio:3/2}}
@container (max-width:36rem){.ps .work{grid-template-columns:minmax(0,1fr);gap:var(--s5)}.ps .work[data-odd] .tile:first-child{grid-column:auto}.ps .pfd{margin-top:var(--s7)}.ps .pfh{padding-top:var(--s5)}}

.cs .pfd{margin-top:var(--s7);align-items:flex-start}
.cs .hero-plate .pl{aspect-ratio:21/9}
.cs .pull{max-width:37rem;margin-left:50%;font-size:var(--t-title);font-weight:400;line-height:1.2;letter-spacing:-.01em;text-wrap:pretty}
.cs .pull .facts{font-size:var(--t-md)}
.cs .pair{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:var(--s3)}
.cs .pair .pl{aspect-ratio:3/2}
.ps .pfd .tags{align-self:flex-end}
@container (max-width:48rem){.cs .pull{margin-left:0;max-width:none}}
@container (max-width:36rem){.cs .pull{font-size:var(--t-xl)}.cs .pair{grid-template-columns:minmax(0,1fr)}}

.pc .who{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s3)}
.pc .disc{width:1.75rem;height:1.75rem;border-radius:50%;background:var(--primary)}
.pc .nm{display:flex;flex-wrap:wrap;gap:var(--s1) var(--s2);font-weight:600}
.pc .role{color:var(--muted);font-weight:400}
.pc h1{font-size:var(--t-md);font-weight:500;line-height:1.5;letter-spacing:normal;text-wrap:pretty}
.pc .bio{color:var(--muted);line-height:1.5;text-wrap:pretty}
.pc .projects{display:flex;flex-direction:column;gap:var(--s3);margin-top:var(--s7)}
.pc .work{display:flex;flex-direction:column;gap:var(--s3);margin-inline:calc(var(--s3) * -1)}
.pc .tile{display:grid;grid-template-columns:minmax(0,1fr) fit-content(40%);column-gap:var(--s3);padding:var(--s3);border-radius:var(--r)}
.pc .tile .pl{grid-column:1/-1;aspect-ratio:2/1;margin-bottom:var(--s3);border-radius:var(--r);background:var(--dk)}
.pc .tile h3{line-height:1.5}
.pc .tile .stamp{align-self:baseline;color:var(--muted);font-size:var(--t-sm);text-align:right}
.pc .tile p:not(.stamp){grid-column:1/-1;margin-top:var(--s1);color:var(--muted);font-size:var(--t-sm);line-height:1.5}
@media(hover:hover){.pc .tile:hover{background:var(--field)}}
.pc .cw{width:100%;max-width:var(--measure);margin-inline:auto}
.pc .cw h1{font-size:var(--t-xl);font-weight:600;line-height:1.2}
.pc .cm{display:flex;flex-wrap:wrap;align-items:baseline;gap:var(--s1) var(--s4);margin-top:var(--s2);color:var(--muted)}
.pc .cw .bio{margin-top:var(--s3);color:var(--text)}
.pc .gal{display:flex;flex-direction:column;gap:var(--s8)}
.pc .gal .pl{aspect-ratio:16/10;border-radius:var(--r);background:var(--field)}
.pc .back .ic{transform:scaleX(-1)}
`
