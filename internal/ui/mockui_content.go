package ui

import (
	"fmt"
	"strings"
	"unicode"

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

func (c *mockCtx) soft() string {
	if c.spec.Mood == "warm" || c.spec.Mood == "calm" {
		return " data-soft"
	}
	return ""
}

func (c *mockCtx) dark() bool { return readableOn(c.th.Background) == "#ffffff" }

// contentVars hands the plates and the long text their colours: --q0..--q4 are the project's primary, secondary,
// accent, ink and paper; --f0..--f4 the flat fills (a tint of each colour, a blend of two, and paper); --body is the
// reading colour, the text at 85% when that stays AAA on the page; --dk the dark ground of a picture and --ic the icon
// drawn on it, the primary lightened when it would sink into the ground; --qd and --ql the dark and the light of the
// page, --o0..--o2 the colour that reads on the primary, secondary and accent; --gr0..--gr8 and --sh0..--sh10 the print
// palette of the paper plates, nudged toward the primary; --pp, --pt0 and --pt2 the paper of a cover and its tints.
func (c *mockCtx) contentVars() string {
	th := c.th
	body := mix(th.Background, th.Text, .85)
	if rolecontext.Contrast(body, th.Background) < 7 {
		body = th.Text
	}
	dk := mix(th.Text, "#000000", .55)
	if c.dark() {
		dk = mix(th.Background, th.Text, .1)
	}
	light, ink := th.Background, th.Text
	if c.dark() {
		light, ink = th.Text, th.Background
	}
	icon := th.Primary
	for t := .2; t <= 1 && rolecontext.Contrast(icon, dk) < 3; t += .1 {
		icon = mix(th.Primary, light, t)
	}
	var b strings.Builder
	fmt.Fprintf(&b, `--q0:%s;--q1:%s;--q2:%s;--q3:%s;--q4:%s;--ql:%s;--qd:%s;--f0:%s;--f1:%s;--f2:%s;--f3:%s;--f4:%s;--body:%s;--dk:%s;--ic:%s;--ic2:%s;--o0:%s;--o1:%s;--o2:%s;--pp:%s;--pt0:%s;--pt2:%s;--fm:%s;--pill:%s;--pillon:%s`,
		th.Primary, th.Secondary, th.Accent, th.Text, th.Background, light, ink,
		mix(th.Background, th.Primary, .7), mix(th.Background, th.Accent, .7), mix(th.Background, th.Secondary, .7),
		mix(th.Background, mix(th.Primary, th.Accent, .5), .7), mix(th.Background, th.Text, .07), body, dk, icon, mix(icon, "#000000", .45),
		readableOn(th.Primary), readableOn(th.Secondary), readableOn(th.Accent),
		mix(light, th.Primary, .08), mix(light, th.Primary, .5), mix(light, th.Accent, .45), mix(ink, light, .72), mix(th.Background, th.Text, .035), mix(th.Background, th.Text, .09))
	for i, g := range printGrounds {
		fmt.Fprintf(&b, `;--gr%d:%s`, i, mix(g, th.Primary, .08))
	}
	for i, s := range printInks {
		fmt.Fprintf(&b, `;--sh%d:%s`, i, mix(s, th.Primary, .06))
	}
	return b.String()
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

const (
	ciChev   = `<svg class="ic" viewBox="0 0 16 16" aria-hidden="true"><path d="M4 6.5 8 10.5l4-4" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"/></svg>`
	ciSearch = `<svg class="ic" viewBox="0 0 16 16" aria-hidden="true"><circle cx="7" cy="7" r="4.6" fill="none" stroke="currentColor" stroke-width="1.3"/><path d="m10.6 10.6 3 3" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"/></svg>`
	ciMenu   = `<svg class="ic" viewBox="0 0 16 16" aria-hidden="true"><path d="M3 5h10M3 8h7M3 11h10" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/></svg>`
	ciLeft   = `<svg class="ic" viewBox="0 0 16 16" aria-hidden="true"><path d="M13 8H3M7 4 3 8l4 4" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"/></svg>`
	ciRight  = `<svg class="ic" viewBox="0 0 16 16" aria-hidden="true"><path d="M3 8h10M9 4l4 4-4 4" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"/></svg>`
	ciRss    = `<svg class="ic" viewBox="0 0 16 16" aria-hidden="true"><path d="M3 3a10 10 0 0 1 10 10M3 7a6 6 0 0 1 6 6" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"/><circle cx="3.6" cy="12.4" r="1.2" fill="currentColor"/></svg>`
	ciDots   = `<svg class="dots" viewBox="0 0 12 2" aria-hidden="true"><circle cx="1" cy="1" r="1"/><circle cx="6" cy="1" r="1"/><circle cx="11" cy="1" r="1"/></svg>`
	ciPlus   = `<svg class="ic" viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3.5v9M3.5 8h9" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"/></svg>`
)

// topRight is the part of the top bar a flavour adds on the right: the search and menu buttons of the paper blog.
func (c *mockCtx) topRight() string {
	if c.spec.Template == rolecontext.TemplateBlog && blogFlavour(c.spec.Mood) == flPaper {
		return `<div class="tbr tbi"><button type="button" class="sq" aria-label="Search">` + ciSearch + `</button><button type="button" class="sq" aria-label="Menu">` + ciMenu + `</button></div>`
	}
	return ""
}

// leadIn splits a headline into the bold subject that opens the paper statement and the rest of the sentence: up to
// the first comma or colon when that is four words or fewer, else the first three words, taking one more while the
// bold part would end on a connecting word ("The Flour &" becomes "The Flour & Finch").
func leadIn(t string) (lead, rest string) {
	if i := strings.IndexAny(t, ",:"); i > 0 && len(strings.Fields(t[:i])) <= 4 {
		return t[:i+1], t[i+1:]
	}
	f := strings.Fields(t)
	n := min(3, len(f))
	for n < len(f) && strings.Contains(" & and of the a an to for in on with ", " "+strings.ToLower(f[n-1])+" ") {
		n++
	}
	if n >= len(f) {
		return t, ""
	}
	cut, at := 0, 0
	for _, w := range f[:n] {
		at += strings.Index(t[at:], w)
		cut = at + len(w)
		at = cut
	}
	return t[:cut], t[cut:]
}

const inlineMark = `<span class="tile-mk" aria-hidden="true"><svg viewBox="0 0 40 40"><g fill="none" stroke="#faf9f5" stroke-width="1.6"><circle cx="14" cy="14" r="3.2"/><circle cx="26" cy="14" r="3.2"/><circle cx="14" cy="26" r="3.2"/><circle cx="26" cy="26" r="3.2"/><path d="M17.2 14h5.6M14 17.2v5.6M26 17.2v5.6M17.2 26h5.6"/></g></svg></span>`

func (c *mockCtx) blogHead(withCta bool) string {
	s, fl := c.scr, blogFlavour(c.spec.Mood)
	var b strings.Builder
	switch fl {
	case flPaper:
		lead, rest := leadIn(s.Headline)
		stop := ""
		if r := []rune(strings.TrimSpace(s.Headline)); len(r) > 0 && (unicode.IsLetter(r[len(r)-1]) || unicode.IsDigit(r[len(r)-1])) && s.Tagline != "" {
			stop = ` class="np"`
		}
		fmt.Fprintf(&b, `<header class="bh" data-k="header">%s<h1%s><b>%s</b>%s%s</h1>`, eyb(s.Eyebrow), stop, esc(lead), inlineMark, esc(rest))
		if s.Tagline != "" {
			fmt.Fprintf(&b, ` <p class="lede">%s</p>`, esc(s.Tagline))
		}
	default:
		fmt.Fprintf(&b, `<header class="bh" data-k="header">%s<h1>%s</h1>`, eyb(s.Eyebrow), esc(s.Headline))
		if s.Tagline != "" {
			fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(s.Tagline))
		}
		if fl == flLinear {
			b.WriteString(c.linearTabs(withCta))
			withCta = false
		}
	}
	if withCta && s.Cta != "" {
		fmt.Fprintf(&b, `<div class="acts-row"><button type="button" class="btn ghost chip">%s</button></div>`, esc(s.Cta))
	}
	b.WriteString(`</header>`)
	return b.String()
}

// linearTabs is the row under the Linear title: All, then a tab for each month the posts were written in, and the
// action at the end where the site has its RSS link.
func (c *mockCtx) linearTabs(withCta bool) string {
	var months []string
	seen := map[string]bool{}
	for _, it := range c.scr.Items {
		if f := strings.Fields(it.Meta); len(f) > 0 && !seen[f[0]] && len(f[0]) <= 4 {
			seen[f[0]] = true
			months = append(months, f[0])
		}
	}
	var b strings.Builder
	b.WriteString(`<div class="tabs"><span class="tab on" aria-current="true">All</span>`)
	for _, m := range months[:min(len(months), 5)] {
		fmt.Fprintf(&b, `<span class="tab">%s</span>`, esc(m))
	}
	if withCta && c.scr.Cta != "" {
		fmt.Fprintf(&b, `<button type="button" class="btn ghost chip rss">%s%s</button>`, ciRss, esc(c.scr.Cta))
	} else {
		b.WriteString(`<span class="rss" aria-hidden="true">` + ciRss + `</span>`)
	}
	b.WriteString(`</div>`)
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

// storyMeta is the line over a paper plate: the grey chip of dots and the date.
func storyMeta(t string) string {
	return `<header class="mr"><span class="more" aria-hidden="true">` + ciDots + `</span>` + esc(t) + `</header>`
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
		b.WriteString(storyMeta(it.Meta) + paperArt(i, artSquare) + heading(h, it.Title))
		if deck {
			b.WriteString(pText(it.Text, "deck"))
		}
	case flLinear:
		b.WriteString(lineArt(i, it.Title) + heading(h, it.Title) + pText(it.Text, "deck"))
		if it.Meta != "" {
			b.WriteString(`<p class="stamp">` + esc(it.Meta) + `</p>`)
		}
	default:
		b.WriteString(paperArt(i+2, artSquare) + heading(h, it.Title) + pText(it.Text, "deck"))
		if it.Meta != "" {
			b.WriteString(`<p class="stamp">` + esc(it.Meta) + `</p>`)
		}
	}
	b.WriteString(`</article>`)
	return b.String()
}

// paperFeatured is the Anthropic carousel row: a hairline and the post's words on the left, its plate on the right, and
// the pager that steps through the first three posts.
func (c *mockCtx) paperFeatured(f rolecontext.MockItem, slides int) string {
	return fmt.Sprintf(`<article class="fr row-toggle" data-k="featured" data-vis>%s<div class="ft">%s<h2>%s</h2>%s<button type="button" class="btn ghost chip">%s%s</button>`+
		`<div class="pg"><button type="button" class="sq" aria-label="Previous post">%s</button><span class="cnt2">01 / %02d</span><button type="button" class="sq" aria-label="Next post">%s</button></div></div></article>`,
		paperArt(0, artCrop), storyMeta(f.Meta), esc(f.Title), pText(f.Text, "deck"), esc(cmpStr(c.scr.Cta, "Read post")), iconArrow, ciLeft, slides, ciRight)
}

// paperTools is the count of articles, the rule under it and the sort, view and search controls of the Anthropic index.
func paperTools(n int) string {
	return fmt.Sprintf(`<div class="idx" data-k="toolbar"><p class="stat"><b>%d</b> articles</p><div class="tools"><button type="button" class="ctl">Most recent%s</button><button type="button" class="ctl">Grid view%s</button><div class="ctl srch" role="search"><span>Search posts</span>%s</div></div></div>`, n, ciChev, ciChev, ciSearch)
}

func (c *mockCtx) blogMain() string {
	s, fl := c.scr, blogFlavour(c.spec.Mood)
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page blog b%c"%s data-layout="%s" data-flavour="%s" style="%s">`, fl[0], c.soft(), layoutFeed, fl, c.contentVars())
	if fl != flLinear {
		b.WriteString(artDefs)
	}
	items := s.Items
	featured := fl == flPaper && len(items) >= 3
	if hero, ok := c.styleHero("blog"); ok {
		b.WriteString(hero)
	} else {
		b.WriteString(c.blogHead(!featured))
	}
	first := 0
	if featured {
		b.WriteString(c.paperFeatured(items[0], min(3, len(items))))
		first = 1
	}
	grid, archive := items[first:], []rolecontext.MockItem(nil)
	if fl == flLinear && len(grid) > 6 {
		grid, archive = grid[:6], grid[6:]
	}
	if featured {
		b.WriteString(paperTools(len(items)))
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
		b.WriteString(`<section class="arc" data-k="archive"><h2 class="lbl">Archive</h2><ol class="tl">`)
		for _, it := range archive {
			fmt.Fprintf(&b, `<li class="row-toggle"><span class="dot" aria-hidden="true"></span><b>%s</b>%s%s</li>`, esc(it.Title), pText(it.Text, "deck"), meta("", it.Meta))
		}
		b.WriteString(`</ol></section>`)
	}
	b.WriteString(c.blogFooter() + `</div>`)
	return b.String()
}

// paperAside is the facts beside an Anthropic article: when it was published and what it is about, one row each over a
// hairline. A part of the eyebrow with a digit in it is the date.
func paperAside(eyebrow string) string {
	var b strings.Builder
	for _, part := range strings.Split(eyebrow, " · ") {
		if part = strings.TrimSpace(part); part == "" {
			continue
		}
		label := "Topics"
		if strings.ContainsAny(part, "0123456789") {
			label = "Published"
		}
		fmt.Fprintf(&b, `<div><dt>%s</dt><dd>%s</dd></div>`, label, esc(part))
	}
	if b.Len() == 0 {
		return ""
	}
	return `<dl class="side" data-k="aside">` + b.String() + `</dl>`
}

// chart is the figure of a paper article: a pale panel, a white card in it and a column chart in the project's primary.
func chart() string {
	var b strings.Builder
	for k := range 24 {
		t := float64(k) / 23
		h := 2 + 66*t*t*t
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="3.4" height="%.1f" rx=".4"/>`, 30+float64(k)*6.1, 84-h, h)
	}
	return `<svg class="pl" data-art="ch" viewBox="0 0 200 110" preserveAspectRatio="xMidYMid meet" aria-hidden="true" focusable="false"><rect class="pn" width="200" height="110"/><rect class="card" x="4" y="4" width="192" height="102" rx="6"/>` +
		`<path class="ax" d="M26 12V84H184"/><g class="bars">` + b.String() + `</g><g class="tk"><rect x="30" y="90" width="12" height="2"/><rect x="66" y="90" width="12" height="2"/><rect x="102" y="90" width="12" height="2"/><rect x="138" y="90" width="12" height="2"/></g></svg>`
}

func (c *mockCtx) articleMain() string {
	s, fl := c.scr, blogFlavour(c.spec.Mood)
	thread := commentThread(s)
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page blog art b%c" data-layout="detail" data-flavour="%s" style="%s">`, fl[0], fl, c.contentVars())
	var hero string
	switch fl {
	case flPaper:
		b.WriteString(artDefs)
		hero = paperArt(0, artDouble)
		if len(s.Items) > 0 && !thread {
			fmt.Fprintf(&b, `<div class="toc" data-k="toc"><span class="cnt2">01</span><span>%s</span>%s</div>`, esc(s.Items[0].Title), ciChev)
		}
	case flLinear:
		hero = lineArt(3, s.Headline)
	default:
		b.WriteString(artDefs)
		hero = paperArt(1, artSquare)
	}
	b.WriteString(`<article class="ar" data-k="detail"><header class="ah">`)
	switch fl {
	case flLinear:
		crumb := esc(c.spec.Screens[0].Name)
		if parts := strings.Split(s.Eyebrow, " · "); len(parts) > 1 {
			crumb += ` <i>/</i> ` + esc(parts[len(parts)-1])
		}
		fmt.Fprintf(&b, `<p class="crumb">%s</p>`, crumb)
	case flPaper:
	default:
		b.WriteString(eyb(s.Eyebrow))
	}
	fmt.Fprintf(&b, `<h1>%s</h1></header>%s`, esc(s.Headline), hero)
	if fl == flLinear && s.Eyebrow != "" {
		fmt.Fprintf(&b, `<p class="by">%s</p>`, esc(s.Eyebrow))
	}
	if fl == flPaper {
		b.WriteString(`<div class="bdy">` + paperAside(s.Eyebrow))
	}
	b.WriteString(`<div class="copy">`)
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="note">%s</p>`, esc(s.Tagline))
	}
	if !thread {
		for k, it := range s.Items {
			fmt.Fprintf(&b, `<h2>%s</h2>%s%s`, esc(it.Title), eyb(it.Meta), pText(it.Text, ""))
			if k == 0 && fl == flPaper && len(s.Items) > 1 {
				fmt.Fprintf(&b, `<figure class="fig">%s<figcaption><span class="cnt2">FIGURE 1</span> %s</figcaption></figure>`, chart(), esc(it.Title))
			}
		}
	}
	b.WriteString(`</div>`)
	if fl == flPaper {
		b.WriteString(`</div>`)
	}
	b.WriteString(`</article>`)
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
