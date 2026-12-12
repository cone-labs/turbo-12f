package ui

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// The elegant flavour, measured on aisle.wedding (Quaderno and Letterpress, 1280x800 and 390x844):
// a tinted bar of tracked small caps with one dark button, a masthead of tracked eyebrow, giant names, one date line and an
// italic line, a quiet clock, then chapters: a hairline, an ordinal and a title in a left column, the content beside it.
const cdElegantCSS = `
.cd[data-look=elegant]{--cd-pad:clamp(1.5rem,4vw,3rem);--cd-side:19rem;--cd-t-names:clamp(5.6rem,1rem + 18vw,14rem);--cd-t-clock:clamp(2.25rem,.7rem + 4vw,3.75rem);--cd-t-date:1.375rem;--cd-track:.2em;background:var(--bg)}
.cd-ebar{position:sticky;top:0;z-index:5;display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:var(--s2) var(--s5);padding:var(--s3) var(--cd-pad);border-bottom:1px solid var(--line);background:var(--cd-bar)}
.cd-mono{display:inline-flex;align-items:center;gap:var(--s3);min-width:0;color:var(--text)}
.cd-mono svg{flex:none;width:2rem;height:2rem}
.cd-mono svg text{font-family:inherit;font-style:italic}
.cd-mono span,.cd-elinks a{color:var(--muted);font-size:var(--cd-t-cap);font-weight:400;letter-spacing:.2em;text-transform:uppercase}
.cd-elinks{display:flex;flex-wrap:wrap;gap:var(--s1) var(--s5)}
.cd-elinks a{position:relative;padding:var(--s2) 0}
.cd-elinks a[aria-current]{color:var(--text);box-shadow:inset 0 -1px 0 var(--text)}
.cd-ebar .btn{height:auto;min-height:2.25rem;padding:0 var(--s4);background:var(--text);color:var(--bg);font-size:var(--cd-t-cap);font-weight:500;letter-spacing:.08em}
.cd-mast{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s5);width:100%;max-width:68.75rem;margin:0 auto;padding:clamp(3rem,7cqw,5.5rem) var(--cd-pad) var(--s7)}
.cd-mast .lbl{font-size:var(--cd-t-cap);font-weight:400;letter-spacing:var(--cd-track);text-transform:uppercase}
.cd h1.display{max-width:100%;font-size:min(var(--cd-t-names),calc((100cqw - var(--cd-pad)*2)/(var(--n,6)*.54)));font-weight:400;letter-spacing:-.025em;line-height:.92;overflow-wrap:break-word}
.cd h1.display.plain{font-size:clamp(2.5rem,1rem + 7.5vw,6.25rem);line-height:1}
.cd h1.display.plain.long{font-size:clamp(2.25rem,1rem + 5vw,4.75rem)}
.cd h1 .nm{display:block}
.cd h1 .nm.j{margin:var(--s1) 0;font-size:.45em;font-style:italic;font-weight:400;line-height:1}
.cd-date{display:flex;flex-wrap:wrap;align-items:center;gap:var(--s2) var(--s4);margin-top:var(--s2);font-size:var(--cd-t-date);line-height:1.3}
.cd-date i{width:4px;height:4px;border-radius:50%;background:var(--muted)}
.cd-date em{font-style:italic}
.cd[data-look=elegant] .lede{max-width:35rem;font-size:var(--t-lg);font-style:italic}
.cd[data-look=elegant] .clock{--cd-cell:var(--s5);width:100%;max-width:36rem;padding:var(--s4) 0;border-block:1px solid var(--line)}
.cd[data-look=elegant] .clock>div{padding:0 var(--cd-cell)}
.cd[data-look=elegant] .clock>div:first-child{padding-left:0}
.cd[data-look=elegant] .clock>div+div::before{content:"";position:absolute;left:0;top:calc(var(--cd-t-clock)/2 - .5rem);width:1px;height:1rem;background:var(--line)}
.cd[data-look=elegant] .clock b{font-size:var(--cd-t-clock);letter-spacing:-.02em}
.cd[data-look=elegant] .clock span{margin-top:var(--s2);color:var(--muted);font-size:var(--cd-t-cap);letter-spacing:var(--cd-track);text-transform:uppercase}
.cd[data-look=elegant] .when{font-size:var(--t-sm);font-style:italic}
.cd-begin{display:inline-flex;align-items:center;gap:var(--s2);min-height:2.75rem;color:var(--muted);font-size:var(--cd-t-cap);letter-spacing:var(--cd-track);text-transform:uppercase}
.cd-begin svg{width:.9rem;height:.9rem}
.cd-ch{display:grid;grid-template-columns:var(--cd-side) minmax(0,1fr);gap:var(--s5) var(--s8);width:100%;max-width:68.75rem;margin:0 auto;padding:var(--s8) var(--cd-pad);border-top:1px solid var(--line)}
.cd-ch.first{border-top:0;padding-top:var(--s6)}
.cd-side{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s3)}
.cd-side .lbl{font-size:var(--cd-t-cap);font-weight:400;letter-spacing:var(--cd-track);text-transform:uppercase}
.cd-side h2,.cd h1.cd-t{font-size:var(--t-title);font-weight:400;letter-spacing:-.015em;line-height:1.15}
.cd-side .lede{font-size:var(--t-md)}
.cd-body{min-width:0}
.cd[data-look=elegant] .sched .t{font-size:var(--cd-t-cap);font-weight:400;letter-spacing:.14em;text-transform:uppercase}
.cd[data-look=elegant] .sched .rt b{font-size:var(--t-xl);font-weight:400;letter-spacing:-.01em;line-height:1.2}
.cd[data-look=elegant] .sched .rt small{margin-top:var(--s1);font-size:var(--t-md);font-style:italic}
.cd[data-look=elegant] .sched .meta{font-size:var(--cd-t-cap);letter-spacing:var(--cd-track);text-transform:uppercase}
.cd[data-look=elegant] .btn.lg{height:auto;min-height:3rem;padding:0 var(--s6);background:var(--text);color:var(--bg);font-size:var(--t-sm);letter-spacing:.04em}
.cd[data-look=elegant] .link{color:var(--muted)}
.cd[data-look=elegant] .inp,.cd[data-look=elegant] .cd-choice{background:none}
.cd[data-look=elegant] .fld .lbl{font-size:var(--cd-t-cap);letter-spacing:var(--cd-track);text-transform:uppercase}
.cd-sign{display:flex;flex-direction:column;align-items:center;gap:var(--s3);width:100%;max-width:68.75rem;margin:0 auto;padding:var(--s8) var(--cd-pad) var(--s6);border-top:1px solid var(--line);text-align:center}
.cd-sign svg{width:12rem;height:1rem;color:var(--muted)}
.cd-sign b{font-size:var(--t-title);font-weight:400;font-style:italic;letter-spacing:-.015em;line-height:1.15}
.cd-sign span{color:var(--muted);font-size:var(--cd-t-cap);letter-spacing:var(--cd-track);text-transform:uppercase}
.cd-foot{display:flex;flex-wrap:wrap;justify-content:space-between;gap:var(--s2) var(--s5);width:100%;max-width:68.75rem;margin:0 auto;padding:var(--s5) var(--cd-pad) var(--s6);color:var(--muted);font-size:var(--cd-t-cap);letter-spacing:.14em;text-transform:uppercase}
.cd[data-align=centre] .cd-mast{align-items:center;text-align:center}
.cd[data-align=centre] .cd-date,.cd[data-align=centre] .clock{justify-content:center}
.cd[data-align=centre] .clock{margin-inline:auto}
.cd[data-align=centre] .cd-ch{grid-template-columns:minmax(0,1fr);gap:var(--s6);border-top-color:var(--text)}
.cd[data-align=centre] .cd-side{align-items:center;text-align:center}
.cd-dots{position:fixed;z-index:4;top:38%;right:var(--cd-pad);display:none;flex-direction:column;align-items:flex-end;gap:var(--s2)}
.cd-dots a{display:flex;align-items:center;gap:var(--s2);color:var(--muted);font:400 var(--cd-t-cap)/1 var(--cd-mono)}
.cd-dots a::after{content:"";width:.75rem;height:1px;background:currentColor;opacity:.5}
.cd-dots a.on{color:var(--text)}
.cd-dots a.on::after{width:1.25rem;opacity:1}
.cd[data-round] .cd-ebar .btn{border-radius:var(--r)}
@container (min-width:80rem){.cd-dots{display:flex}}
@container (max-width:48rem){.cd-ch{grid-template-columns:minmax(0,1fr);gap:var(--s6);padding:var(--s7) var(--cd-pad)}.cd-ch.first{padding-top:var(--s5)}}
@container (max-width:40rem){.cd-ebar{display:grid;grid-template-columns:minmax(0,1fr) auto;grid-template-areas:"brand cta" "nav nav";align-items:center}.cd-mono{grid-area:brand}.cd-elinks{grid-area:nav}.cd-ebar .btn{grid-area:cta}.cd-ebar:not(:has(.btn)) .cd-elinks{grid-column:1/-1}}
@container (max-width:36rem){.cd[data-look=elegant] .clock{--cd-cell:var(--s3)}.cd-date i{display:none}}
`

var cdOrdinals = []string{"Zero", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten", "Eleven", "Twelve"}

func ordinal(i int) string {
	if i >= 0 && i < len(cdOrdinals) {
		return cdOrdinals[i]
	}
	return fmt.Sprint(i)
}

const iconDown = `<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3v10M4 9l4 4 4-4" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round"/></svg>`

// initialsOf are the letters of a monogram: the first letter of each of two names, else of the first two words.
func initialsOf(brand string) string {
	first := func(s string) string {
		for _, r := range s {
			if unicode.IsLetter(r) {
				return strings.ToUpper(string(r))
			}
		}
		return ""
	}
	if a, b, ok := splitNames(brand); ok {
		return first(a) + "&amp;" + first(b)
	}
	var out string
	for _, w := range strings.Fields(brand) {
		if out += first(w); utf8.RuneCountInString(out) == 2 {
			break
		}
	}
	return out
}

// cdMonogram is the drawn monogram: the initials in italics inside a hairline circle.
func cdMonogram(brand string) string {
	size := 11
	if strings.Contains(initialsOf(brand), "&") {
		size = 10
	}
	return fmt.Sprintf(`<svg viewBox="0 0 40 40" aria-hidden="true" focusable="false"><circle cx="20" cy="20" r="19" fill="none" stroke="currentColor" stroke-width="1"/><text x="20" y="24" text-anchor="middle" font-size="%d" fill="currentColor">%s</text></svg>`, size, initialsOf(brand))
}

// cdOrnament is a hairline with a small diamond in the middle, drawn once above the closing signature.
const cdOrnament = `<svg viewBox="0 0 192 16" aria-hidden="true" focusable="false"><path d="M0 8h80M112 8h80" stroke="currentColor" stroke-width="1" fill="none"/><path d="M96 2l6 6-6 6-6-6z" fill="none" stroke="currentColor" stroke-width="1"/></svg>`

func (c *mockCtx) cdEBar(cta string) string {
	first := c.spec.Screens[0].ID
	var b strings.Builder
	b.WriteString(`<div class="cd-ebar" data-k="topbar">`)
	fmt.Fprintf(&b, `<a class="cd-mono" href="%s" data-screen="%s">%s<span>%s</span></a>`, esc(c.screenURL(first)), esc(first), cdMonogram(c.spec.Brand), esc(c.spec.Brand))
	if len(c.spec.Screens) > 1 {
		fmt.Fprintf(&b, `<nav class="cd-elinks" aria-label="Screens">%s</nav>`, c.nav(""))
	}
	b.WriteString(cta + `</div>`)
	if len(c.spec.Screens) > 1 {
		b.WriteString(`<nav class="cd-dots" aria-label="Chapters">`)
		for i, sc := range c.spec.Screens {
			cls := ""
			if i == c.idx {
				cls = ` class="on"`
			}
			fmt.Fprintf(&b, `<a%s href="%s" data-screen="%s"><span aria-hidden="true">%02d</span><span class="sr">%s</span></a>`, cls, esc(c.screenURL(sc.ID)), esc(sc.ID), i, esc(sc.Name))
		}
		b.WriteString(`</nav>`)
	}
	return b.String()
}

// cdNames is the masthead's heading: two names stacked with the joiner small and italic, taken from the headline, else from the brand.
// A headline that is not the names, and a tagline that is not a place, become the italic lines under the date.
func (c *mockCtx) cdNames() (h1 string, ledes []string) {
	s := c.scr
	names := func(a, b string) string {
		n := max(utf8.RuneCountInString(a), utf8.RuneCountInString(b), 5)
		return fmt.Sprintf(`<h1 class="display" style="--n:%d"><span class="nm">%s</span><span class="nm j">&amp;</span><span class="nm">%s</span></h1>`, n, esc(a), esc(b))
	}
	if a, b, ok := splitNames(s.Headline); ok {
		h1 = names(a, b)
	} else if a, b, ok := splitNames(c.spec.Brand); ok {
		h1, ledes = names(a, b), append(ledes, s.Headline)
	} else {
		cls := "display plain"
		if utf8.RuneCountInString(s.Headline) > 28 {
			cls += " long"
		}
		h1 = fmt.Sprintf(`<h1 class="%s">%s</h1>`, cls, esc(s.Headline))
	}
	if s.Tagline != "" && !place(s.Tagline) {
		ledes = append(ledes, s.Tagline)
	}
	return h1, ledes
}

func (c *mockCtx) elegantHome(l cdLook, t time.Time) string {
	s := c.scr
	h1, ledes := c.cdNames()
	where := place(s.Tagline)
	var b strings.Builder
	cta := ""
	if s.Cta != "" {
		cta = c.ctaButton("cd-buy")
	}
	b.WriteString(c.cdEBar(cta))
	if hero, ok := c.styleHero("countdown"); ok {
		b.WriteString(hero)
	} else {
		b.WriteString(`<header class="cd-mast" data-k="hero">`)
		if s.Eyebrow != "" {
			fmt.Fprintf(&b, `<p class="lbl">%s</p>`, esc(s.Eyebrow))
		}
		b.WriteString(h1)
		fmt.Fprintf(&b, `<p class="cd-date">%s`, esc(t.Format("2 January 2006")))
		if where {
			fmt.Fprintf(&b, `<i aria-hidden="true"></i><em>%s</em>`, esc(s.Tagline))
		}
		b.WriteString(`</p>`)
		for _, lede := range ledes {
			fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(lede))
		}
		b.WriteString(c.cdClock(l, t))
		if len(s.Items) > 0 {
			fmt.Fprintf(&b, `<a class="cd-begin" href="#schedule">Begin%s</a>`, iconDown)
		}
		b.WriteString(`</header>`)
	}
	if len(s.Items) > 0 {
		b.WriteString(cdChapter(false, `schedule`, fmt.Sprintf(`<p class="lbl">%s</p><h2>Schedule</h2><p class="lbl">%s</p>`, ordinal(1), count(len(s.Items))), c.cdRows(true)))
	}
	fmt.Fprintf(&b, `<section class="cd-sign" data-k="signature">%s<b>%s</b><span>%s</span></section>`, cdOrnament, esc(c.cdSignature()), esc(c.cdSignLine(t, where)))
	b.WriteString(c.elegantFoot(&t))
	return b.String()
}

// cdSignature is the closing line: the two names as the page's signature, else the brand.
func (c *mockCtx) cdSignature() string {
	if a, b, ok := splitNames(c.spec.Brand); ok {
		return a + " & " + b
	}
	return c.spec.Brand
}

func (c *mockCtx) cdSignLine(t time.Time, where bool) string {
	s := t.Format("2 January 2006")
	if where {
		s += " · " + c.scr.Tagline
	}
	return s
}

// cdChapter is a hairline, a label column and the content beside it.
func cdChapter(first bool, id, side, body string) string {
	cls := "cd-ch"
	if first {
		cls += " first"
	}
	return fmt.Sprintf(`<section class="%s" id="%s"><div class="cd-side">%s</div><div class="cd-body">%s</div></section>`, cls, id, side, body)
}

func (c *mockCtx) elegantFoot(t *time.Time) string {
	s := fmt.Sprintf(`<footer class="cd-foot"><span>%s</span>`, esc(c.spec.Brand))
	if t != nil {
		s += fmt.Sprintf(`<span>%s</span>`, esc(t.Format("2 January 2006")))
	}
	return s + `</footer>`
}

// elegantSub is a screen after the first: the same bar, then the title and its note in the label column with the content beside it.
func (c *mockCtx) elegantSub(l cdLook, body string) string {
	s := c.scr
	label := ordinal(c.idx + 1)
	if s.Eyebrow != "" {
		label += " · " + s.Eyebrow
	}
	title := fmt.Sprintf(`<p class="lbl">%s</p><h1 class="cd-t">%s</h1>`, esc(label), esc(s.Headline))
	if s.Tagline != "" {
		title += fmt.Sprintf(`<p class="lede">%s</p>`, esc(s.Tagline))
	}
	return c.cdEBar("") + cdChapter(true, "chapter", title, body) + c.elegantFoot(nil)
}
