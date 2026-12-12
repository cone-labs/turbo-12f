package ui

import (
	"fmt"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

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

// portfolioFl is the portfolio flavour the page draws: the mood picks it, except that a styled page takes the airy studio grid.
func (c *mockCtx) portfolioFl() string {
	if c.style != nil {
		return flStudio
	}
	return portfolioFlavour(c.spec.Mood)
}

func (c *mockCtx) portfolioMain() string {
	if c.portfolioFl() == flCalm {
		return c.calmWork()
	}
	return c.studioWork()
}

func (c *mockCtx) caseMain() string {
	if c.portfolioFl() == flCalm {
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

// studioFilter is the pill that floats at the foot of the Pentagram work page: a sentence with two choices in it.
const studioFilter = `<div class="wd" aria-hidden="true"><span>Showing</span><b>All work` + ciChev + `</b><span>for</span><b>Everyone` + ciChev + `</b></div>`

// avatar is the round portrait over a Samuel Kraft page: a warm gradient with a head and shoulders cut out of it.
const avatar = `<svg class="disc" viewBox="0 0 28 28" aria-hidden="true" focusable="false"><defs><linearGradient id="av" x1="0" y1="0" x2="1" y2="1"><stop offset="0" style="stop-color:var(--q2)"/><stop offset="1" style="stop-color:var(--q0)"/></linearGradient></defs><circle cx="14" cy="14" r="14" fill="url(#av)"/><circle cx="14" cy="11.4" r="4.6" style="fill:var(--ql);fill-opacity:.88"/><path d="M4.6 24.2c1-4.6 4.6-7.2 9.4-7.2s8.4 2.6 9.4 7.2a14 14 0 0 1-18.8 0Z" style="fill:var(--ql);fill-opacity:.88"/></svg>`

// studioFooter is the black foot of the Pentagram pages: the studio's name set as one line the width of the page, and
// under it the way to the other screens and the year.
func (c *mockCtx) studioFooter() string {
	name := strings.TrimSpace(c.spec.Brand)
	n := max(len([]rune(name)), 1)
	size := min(210, int(940/(float64(n)*.52)))
	var b strings.Builder
	fmt.Fprintf(&b, `<footer class="pff" data-k="footer"><svg class="fw" viewBox="0 0 960 %d" role="img" aria-label="%s"><text x="10" y="%d" font-size="%d" textLength="%d" lengthAdjust="spacingAndGlyphs">%s</text></svg><div class="fl"><nav aria-label="Footer">`,
		size*8/7, esc(name), size*5/6, size, min(940, int(float64(n)*float64(size)*.52)), esc(name))
	for _, s := range c.spec.Screens[:min(len(c.spec.Screens), 4)] {
		fmt.Fprintf(&b, `<a href="%s" data-screen="%s">%s</a>`, esc(c.screenURL(s.ID)), esc(s.ID), esc(s.Name))
	}
	fmt.Fprintf(&b, `</nav><span>&copy; %d %s</span></div></footer>`, c.now.Year(), esc(name))
	return b.String()
}

func (c *mockCtx) studioWork() string {
	s := c.scr
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page pf ps" %s>`, c.pageAttrs(flStudio, "portfolio"))
	if hero, ok := c.styleHero("portfolio"); ok {
		b.WriteString(hero)
	} else {
		fmt.Fprintf(&b, `<header class="pfh" data-k="header">%s<h1 class="display">%s</h1><div class="pfd">`, eyb(s.Eyebrow), esc(s.Headline))
		if s.Tagline != "" {
			fmt.Fprintf(&b, `<p class="cnt">%s</p>`, esc(s.Tagline))
		}
		b.WriteString(ghostIf(s.Cta) + `</div></header>`)
	}
	if n := len(s.Items); n > 0 {
		odd := ""
		if n%2 == 1 {
			odd = " data-odd"
		}
		fmt.Fprintf(&b, `<div class="work" data-k="work"%s>`, odd)
		for i, sp := range studioSpans(n) {
			it := s.Items[i]
			fmt.Fprintf(&b, `<article class="tile row-toggle s%d">%s<h2>%s</h2>%s`, sp, coverArt(i, it.Title), esc(it.Title), pText(it.Text, ""))
			if it.Meta != "" {
				fmt.Fprintf(&b, `<p class="stamp">%s</p>`, esc(it.Meta))
			}
			b.WriteString(`</article>`)
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(c.studioFooter() + studioFilter + `</div>`)
	return b.String()
}

func (c *mockCtx) calmWork() string {
	s := c.scr
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page narrow pf pc" %s>`, c.pageAttrs(flCalm, "portfolio"))
	fmt.Fprintf(&b, `<header class="who" data-k="header">`+avatar+`<p class="nm"><b>%s</b>`, esc(c.spec.Brand))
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
			fmt.Fprintf(&b, `<article class="tile row-toggle">%s<h3>%s</h3>`, iconArt(i), esc(it.Title))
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

// studioCase is the Pentagram project page: the name, a line about it with its tags and the button that opens the
// brief, then a wide cover, the facts, and two more pictures.
func (c *mockCtx) studioCase() string {
	s := c.scr
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page pf ps cs" %s>`, c.pageAttrs(flStudio, "case"))
	fmt.Fprintf(&b, `<header class="pfh" data-k="header"><h1 class="display">%s</h1><div class="pfd"><div class="dsc">%s%s</div>%s</div></header>`,
		esc(s.Headline), pText(s.Tagline, "cnt"), tags(s.Eyebrow), ghostIf(s.Cta))
	fmt.Fprintf(&b, `<div class="hero-plate" data-k="cover">%s</div>`, coverOfKind(coverSheets, 1, s.Headline))
	b.WriteString(facts(s.Items))
	fmt.Fprintf(&b, `<div class="pair">%s%s</div>%s</div>`, coverOfKind(coverDome, 2, s.Headline), coverOfKind(coverSpread, 3, s.Headline), c.studioFooter()+studioFilter)
	return b.String()
}

func (c *mockCtx) calmCase() string {
	s := c.scr
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page pf pc cs" %s>`, c.pageAttrs(flCalm, "case"))
	fmt.Fprintf(&b, `<header class="cw" data-k="header">`+avatar+`<h1>%s</h1><p class="cm">`, esc(s.Headline))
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
	fmt.Fprintf(&b, `<div class="gal" data-k="cover">%s%s</div>`, deviceArt(0), deviceArt(1))
	first := c.spec.Screens[0]
	fmt.Fprintf(&b, `<div class="cw"><a class="link back" href="%s" data-screen="%s">%sBack to %s</a></div></div>`, esc(c.screenURL(first.ID)), esc(first.ID), iconArrow, esc(first.Name))
	return b.String()
}
