package ui

import (
	"fmt"
	"strings"
	"time"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// The bold flavour, measured on config.figma.com at 1280x800 and 390x844 (design/mock-references/countdown.md):
// a paper header 325px high (bracketed wordmark and nav at the top, a mono tagline, a strip of facts and the ticket button at its foot),
// a full-bleed colour field under it with block letters, then a dark page: a 16.6rem mono label column and big light sans lines.
const cdBoldCSS = `
.cd-b{--cd-lab:clamp(8rem,20.8cqw,16.6rem);--cd-gap:clamp(3.5rem,8.5cqw,7.5rem);--cd-t-big:clamp(2.25rem,5.2cqw,4.2rem);--cd-t-h2:clamp(1.75rem,3.1cqw,2.5rem);--cd-t-h3:clamp(1.25rem,1.9cqw,1.5rem);--cd-t-body:1rem;--cd-t-logo:clamp(1.25rem,1.9cqw,1.5rem);background:var(--cd-night);color:var(--cd-paper);font-weight:300}
.cd[data-look=bold] .cd-paper{--bg:var(--cd-top);--text:var(--cd-topink);--muted:var(--cd-pm);--line:var(--cd-pl);background:var(--cd-top);color:var(--cd-topink)}
.cd[data-look=bold] .cd-night{--bg:var(--cd-night);--text:var(--cd-paper);--muted:var(--cd-nm);--line:var(--cd-nl);--field:var(--cd-nf);background:var(--cd-night);color:var(--cd-paper)}
.cd-b-top{display:flex;flex-direction:column;gap:var(--s2);min-height:20.3rem;padding:var(--cd-pad)}
.cd-bar{display:flex;align-items:flex-start;justify-content:space-between;gap:var(--s5)}
.cd-logo{--k:.5em;--w:.085em;display:inline-flex;align-items:stretch;gap:.2em;font-size:var(--cd-t-logo);font-weight:500;letter-spacing:-.02em;line-height:1;color:inherit}
.cd-logo span{display:flex;align-items:center;padding:.65em .6em;` + cdCorners4 + `}
.cd-logo .a{` + cdCorners2 + `}
.cd-links{display:flex;flex-wrap:wrap;justify-content:flex-end;gap:var(--s1) var(--s3);padding-top:var(--s1)}
.cd-links a{padding:var(--s1);font-size:var(--cd-t-body);font-weight:300;letter-spacing:-.02em;text-decoration:underline dashed 2px;text-underline-offset:.2em}
.cd-links a[aria-current]{text-decoration-style:solid}
.cd h1.cd-tag{max-width:26ch;margin-top:var(--s1);font:400 var(--cd-t-body)/1.25 var(--cd-mono);letter-spacing:0;text-transform:uppercase}
.cd-strip{display:grid;grid-template-columns:var(--cd-lab) minmax(0,1fr) auto;align-items:end;margin-top:auto;padding-top:var(--s6)}
.cd-f span{display:block;font-size:var(--cd-t-body);line-height:1.35;letter-spacing:-.01em}
.cd-go{grid-column:3;display:flex;align-items:center;gap:var(--s4)}
.cd-go p{font-size:var(--cd-t-body);line-height:1.35;letter-spacing:-.01em}
.cd[data-look=bold] .btn{height:auto;min-height:2.25rem;padding:0 var(--s4);background:var(--cd-topink);color:var(--cd-top);font-size:var(--cd-t-body);font-weight:300;letter-spacing:-.02em}
.cd[data-look=bold] .cd-night .btn{background:var(--cd-paper);color:var(--cd-night)}
.cd-field{position:relative;height:clamp(14rem,50cqw,42rem);overflow:hidden;background:var(--cd-field);color:var(--cd-fink)}
.cd-art{position:absolute;inset:0;width:100%;height:100%;padding:var(--cd-pad)}
.cd-art rect,.cd-art ellipse{fill:currentColor}
.cd-art .wm{fill:currentColor;stroke:currentColor;stroke-width:.2;stroke-linejoin:round}
.cd-band{display:grid;grid-template-columns:var(--cd-lab) minmax(0,1fr);padding:var(--cd-gap) var(--cd-pad) 0}
.cd-band:last-child{padding-bottom:var(--cd-gap)}
.cd-lbl{max-width:14ch;font:400 var(--cd-t-mono)/1.35 var(--cd-mono);text-transform:uppercase}
.cd-body{min-width:0}
.cd-big{font-size:var(--cd-t-big);font-weight:400;letter-spacing:-.02em;line-height:1.1}
.cd h2.cd-h2,.cd h1.cd-h2{font-size:var(--cd-t-h2);font-weight:400;letter-spacing:-.03em;line-height:1.15}
.cd-h3{font-size:var(--cd-t-h3);font-weight:400;letter-spacing:-.03em;line-height:1.25}
.cd-light{font-size:var(--cd-t-body);line-height:1.35;letter-spacing:-.01em}
.cd[data-look=bold] .clock{gap:var(--s5) var(--s3)}
.cd[data-look=bold] .clock b{font-size:var(--cd-t-big);letter-spacing:-.02em;line-height:1.1}
.cd[data-look=bold] .clock span{margin-top:var(--s2);font:400 var(--cd-t-mono)/1.3 var(--cd-mono);text-transform:uppercase}
.cd[data-look=bold] .clk{gap:var(--s5)}
.cd[data-look=bold] .when{color:var(--muted);font-size:var(--cd-t-body)}
.cd-go-on{display:inline-block;margin-top:var(--s6);font-size:var(--cd-t-h2);font-weight:400;letter-spacing:-.03em;line-height:1.15;text-decoration:underline dashed 2px;text-underline-offset:.2em}
.cd-stats{list-style:none}
.cd-stats li{font-size:var(--cd-t-big);font-weight:400;letter-spacing:-.02em;line-height:1.12}
.cd-b .sched.cards{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:var(--s7) var(--s5)}
.cd-b .sched.cards .row{display:flex;flex-direction:column;align-items:stretch;gap:var(--s2);padding:0;border:0}
.cd-plate{position:relative;aspect-ratio:16/9;overflow:hidden;background:var(--pc);color:var(--pi)}
.cd-plate .cd-art{padding:0}
.cd-b .sched.cards .t{margin-top:var(--s2);font:400 var(--cd-t-mono)/1.3 var(--cd-mono);text-transform:uppercase}
.cd-b .sched.cards .rt b{font-size:var(--cd-t-h3);font-weight:400;letter-spacing:-.03em;line-height:1.25}
.cd-b .sched.cards .rt small{margin-top:var(--s1);color:var(--cd-paper);font-size:var(--cd-t-body);line-height:1.35;letter-spacing:-.01em}
.cd-b .sched .row{border-bottom:1px solid var(--line)}
.cd-b .sched .rt b{font-size:var(--cd-t-h3);font-weight:400;letter-spacing:-.03em;line-height:1.25}
.cd-b .sched .rt small{font-size:var(--cd-t-body);line-height:1.35}
.cd-b .sched .t{font:400 var(--cd-t-mono)/1.3 var(--cd-mono);text-transform:uppercase}
.cd-b .sched .meta{font:400 var(--cd-t-mono)/1.3 var(--cd-mono);text-transform:uppercase}
.cd-tix{display:flex;flex-direction:column;gap:var(--s5);max-width:30rem;padding:var(--s5);border:2px dashed var(--cd-paper)}
.cd-tix h3{font-size:var(--cd-t-h2);font-weight:400;letter-spacing:-.03em;line-height:1.15}
.cd-tix p{font-size:var(--cd-t-h3);letter-spacing:-.03em;line-height:1.25}
.cd-tix small{color:var(--cd-paper);font-size:var(--cd-t-mono);line-height:1.45}
.cd-sel{display:flex;align-items:center;justify-content:center;min-height:2.25rem;padding:var(--s2) var(--s4);background:var(--cd-paper);color:var(--cd-night);font-size:var(--cd-t-body);letter-spacing:-.02em}
.cd[data-round] .cd-sel,.cd[data-round] .cd-tix{border-radius:var(--r)}
.cd-b .cd-body .form{padding:var(--s5);border:2px dashed var(--cd-paper)}
.cd-b .inp{border-color:var(--cd-paper);color:var(--cd-nm)}
.cd-b .fld .lbl{color:var(--cd-paper);font-size:var(--cd-t-body)}
.cd-b .acts .btn{width:100%}
.cd-b-sub{padding:var(--cd-pad)}
.cd-foot-b{display:flex;flex-wrap:wrap;align-items:flex-end;justify-content:space-between;gap:var(--s7) var(--s6);padding:var(--cd-gap) var(--cd-pad) var(--cd-pad)}
.cd-foot-b .cd-logo{--cd-t-logo:clamp(2rem,6cqw,4.75rem)}
.cd-foot-links{display:grid;grid-template-columns:repeat(2,minmax(9rem,1fr));gap:var(--s5)}
.cd-foot-links ul{list-style:none;display:flex;flex-direction:column;gap:var(--s1);margin-top:var(--s2)}
.cd-foot-links .cd-lbl{max-width:none;font-size:var(--cd-t-mono)}
.cd-foot-links a{font-size:var(--cd-t-body);text-decoration:underline dashed 1px;text-underline-offset:.2em}
.cd-foot-links small{font-size:var(--cd-t-mono)}
@container (max-width:64rem){.cd-b{--cd-lab:9.5rem}.cd-strip{grid-template-columns:var(--cd-lab) minmax(0,1fr)}.cd-go{grid-column:1/3;margin-top:var(--s5)}}
@container (max-width:44rem){.cd-b .sched.cards{grid-template-columns:minmax(0,1fr)}.cd-b .cd-band{grid-template-columns:minmax(0,1fr);gap:var(--s5)}.cd-foot-b{flex-direction:column;align-items:flex-start}.cd-lbl{max-width:none}}
.cd-b .p1{--pc:var(--cd-c1);--pi:var(--cd-i1)}.cd-b .p2{--pc:var(--cd-c2);--pi:var(--cd-i2)}.cd-b .p3{--pc:var(--cd-c3);--pi:var(--cd-i3)}
.cd .sp{margin-top:var(--s5)}.cd .sp-b{margin-bottom:var(--s5)}.cd-after{margin-top:var(--s6)}
@container (max-width:40rem){.cd-strip{grid-template-columns:minmax(0,1fr);gap:var(--s4)}.cd-go{grid-column:1;flex-direction:column;align-items:stretch;gap:var(--s2)}.cd-go .btn{width:100%}.cd-links{justify-content:flex-start}.cd-bar{flex-direction:column;gap:var(--s3)}.cd-b-top{min-height:0}.cd[data-look=bold] .clock{gap:var(--s3) var(--s2)}.cd-foot-links{grid-template-columns:repeat(2,minmax(0,1fr));width:100%}}
`

// One corner mark of the wordmark's brackets is an L of two strokes drawn with gradients, so it scales with the type.
// The name sits in a box open on its right (corners at the left), the year in a box with four corners.
const (
	cdG        = `linear-gradient(currentColor,currentColor) `
	cdTL       = cdG + `left top/var(--k) var(--w) no-repeat,` + cdG + `left top/var(--w) var(--k) no-repeat`
	cdBL       = cdG + `left bottom/var(--k) var(--w) no-repeat,` + cdG + `left bottom/var(--w) var(--k) no-repeat`
	cdTR       = cdG + `right top/var(--k) var(--w) no-repeat,` + cdG + `right top/var(--w) var(--k) no-repeat`
	cdBR       = cdG + `right bottom/var(--k) var(--w) no-repeat,` + cdG + `right bottom/var(--w) var(--k) no-repeat`
	cdCorners2 = `background:` + cdTL + `,` + cdBL
	cdCorners4 = `background:` + cdTL + `,` + cdBL + `,` + cdTR + `,` + cdBR
)

// boldVars are the colours of the bold page. The header takes the theme's own ground and text; the dark page below is the darker end of the
// two (a light theme gets Config's black, a dark theme keeps its own ground) with the lighter end as its ink. The field is the primary, the cards the three colours.
func (c *mockCtx) boldVars() string {
	th := c.th
	top, topInk := th.Background, th.Text
	night, paper := top, topInk
	if rolecontext.Contrast(night, "#ffffff") < rolecontext.Contrast(paper, "#ffffff") {
		night, paper = paper, night
	}
	field := th.Primary
	var b strings.Builder
	fmt.Fprintf(&b, "--cd-top:%s;--cd-topink:%s;--cd-pm:%s;--cd-pl:%s;--cd-night:%s;--cd-paper:%s;--cd-nm:%s;--cd-nl:%s;--cd-nf:%s;--cd-field:%s;--cd-fink:%s",
		top, topInk, cdMute(top, topInk), rgba(topInk, .2), night, paper, cdMute(night, paper), rgba(paper, .35), mix(night, paper, .08), field, readableOn(field))
	for i, col := range []string{th.Primary, th.Secondary, th.Accent} {
		fmt.Fprintf(&b, ";--cd-c%d:%s;--cd-i%d:%s", i+1, col, i+1, readableOn(col))
	}
	return b.String()
}

// cdMute is the muted tint of a ground: the least mix toward the other end that still reads at 4.8:1.
func cdMute(ground, other string) string {
	for t := .55; t <= 1.0001; t += .05 {
		if m := mix(ground, other, t); rolecontext.Contrast(m, ground) >= 4.8 {
			return m
		}
	}
	return other
}

// cdWordmark is the logo: the brand in one bracket box and the year in another.
func cdWordmark(href, screen, brand string, year int) string {
	return fmt.Sprintf(`<a class="cd-logo" href="%s" data-screen="%s" aria-label="%s"><span class="a">%s</span><span>%d</span></a>`, esc(href), esc(screen), esc(brand), esc(withoutYear(brand, year)), year)
}

func (c *mockCtx) cdBar(year int) string {
	first := c.spec.Screens[0].ID
	links := ""
	if len(c.spec.Screens) > 1 {
		links = `<nav class="cd-links" aria-label="Screens">` + c.nav("") + `</nav>`
	}
	return `<div class="cd-bar" data-k="topbar">` + cdWordmark(c.screenURL(first), first, c.spec.Brand, year) + links + `</div>`
}

// venue splits "Fish Market Hall, Bergen" into the two lines of the Config strip.
func venue(tagline string) (a, b string) {
	if x, y, ok := strings.Cut(tagline, ", "); ok {
		return x, y
	}
	return tagline, ""
}

func (c *mockCtx) boldStrip(t time.Time) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<div class="cd-strip" data-k="facts">`)
	fmt.Fprintf(&b, `<p class="cd-f"><span>%s</span><span>%s</span></p>`, esc(t.Format("2 January 2006")), esc(t.Format("15:04")))
	if place(s.Tagline) {
		a, rest := venue(s.Tagline)
		fmt.Fprintf(&b, `<p class="cd-f"><span>%s</span>`, esc(a))
		if rest != "" {
			fmt.Fprintf(&b, `<span>%s</span>`, esc(rest))
		}
		b.WriteString(`</p>`)
	}
	note := ""
	if s.Eyebrow != "" && !strings.EqualFold(s.Eyebrow, c.spec.Brand) && !strings.EqualFold(s.Eyebrow, fmt.Sprintf("%s %d", withoutYear(c.spec.Brand, t.Year()), t.Year())) {
		note = fmt.Sprintf(`<p>%s</p>`, esc(s.Eyebrow))
	}
	if cta := c.ctaButton("cd-buy"); cta != "" || note != "" {
		fmt.Fprintf(&b, `<div class="cd-go">%s%s</div>`, note, cta)
	}
	b.WriteString(`</div>`)
	return b.String()
}

// boldGlance are the facts the schedule gives away: how many, from when to when.
func (c *mockCtx) boldGlance(t time.Time) []string {
	items := c.scr.Items
	if len(items) == 0 {
		return nil
	}
	out := []string{fmt.Sprintf("%d sessions", len(items))}
	if len(items) == 1 {
		out[0] = "1 session"
	}
	from, to, ok := "", "", false
	for _, it := range items {
		if sl, has := slotOf(it.Meta); has {
			if !ok {
				from, ok = fmt.Sprintf("%02d:%02d", sl.start/60, sl.start%60), true
			}
			end := sl.end
			if end == 0 {
				end = sl.start
			}
			to = fmt.Sprintf("%02d:%02d", end/60, end%60)
		}
	}
	if ok && from != to {
		out = append(out, fmt.Sprintf("%s to %s", from, to))
	}
	if place(c.scr.Tagline) {
		a, _ := venue(c.scr.Tagline)
		out = append(out, a)
	}
	return out
}

func firstClock(meta string) string {
	if sl, ok := slotOf(meta); ok {
		return fmt.Sprintf("%02d:%02d", sl.start/60, sl.start%60)
	}
	return meta
}

func cardWord(title string) string {
	if f := strings.Fields(title); len(f) > 0 {
		return firstRunes(f[0], 8)
	}
	return ""
}

func (c *mockCtx) boldCards() string {
	var b strings.Builder
	b.WriteString(`<ul class="rows sched cards" data-k="schedule">`)
	for i, it := range c.scr.Items {
		plateText := firstClock(it.Meta)
		if pixelWidth(plateText) == 0 {
			plateText = cardWord(it.Title)
		}
		fmt.Fprintf(&b, `<li class="row row-toggle p%d"><div class="cd-plate">%s</div><span class="t num">%s</span><div class="rt"><b>%s</b>%s</div></li>`,
			i%3+1, cdPlateArt(plateText, c.spec.Brand+it.Title), esc(it.Meta), esc(it.Title), small(it.Text))
	}
	b.WriteString(`</ul>`)
	return b.String()
}

func (c *mockCtx) boldTicket() string {
	if !c.hasNext() {
		return ""
	}
	n := c.spec.Screens[c.idx+1]
	t := c.countdownTarget()
	var b strings.Builder
	b.WriteString(`<div class="cd-tix" data-k="ticket">`)
	fmt.Fprintf(&b, `<h3>%s</h3><p>%s`, esc(cmpStr(c.scr.Eyebrow, c.spec.Brand)), esc(t.Format("2 January 2006")))
	if place(c.scr.Tagline) {
		a, rest := venue(c.scr.Tagline)
		fmt.Fprintf(&b, `<br>%s`, esc(a))
		if rest != "" {
			fmt.Fprintf(&b, `<br>%s`, esc(rest))
		}
	}
	b.WriteString(`</p>`)
	if n.Tagline != "" {
		fmt.Fprintf(&b, `<small>%s</small>`, esc(n.Tagline))
	}
	fmt.Fprintf(&b, `<a class="cd-sel" href="%s" data-screen="%s">%s</a></div>`, esc(c.screenURL(n.ID)), esc(n.ID), esc(cmpStr(n.Cta, n.Name)))
	return b.String()
}

func (c *mockCtx) boldBand(label, body string) string {
	return fmt.Sprintf(`<section class="cd-band"><p class="cd-lbl">%s</p><div class="cd-body">%s</div></section>`, esc(label), body)
}

func (c *mockCtx) boldFoot(t *time.Time, year int) string {
	var links strings.Builder
	for _, s := range c.spec.Screens {
		fmt.Fprintf(&links, `<li><a href="%s" data-screen="%s">%s</a></li>`, esc(c.screenURL(s.ID)), esc(s.ID), esc(s.Name))
	}
	date := ""
	if t != nil {
		date = fmt.Sprintf(`<small>%s</small>`, esc(t.Format("2 January 2006")))
	}
	first := c.spec.Screens[0].ID
	return fmt.Sprintf(`<footer class="cd-foot-b cd-paper" data-k="footer">%s<div class="cd-foot-links"><div><p class="cd-lbl">Event</p><ul>%s</ul></div><div><p class="cd-lbl">%s</p><ul><li><small>%s</small></li><li>%s</li></ul></div></div></footer>`,
		cdWordmark(c.screenURL(first), first, c.spec.Brand, year), links.String(), esc(c.spec.Brand), esc(cmpStr(c.scr.Eyebrow, c.spec.Brand)), date)
}

// boldHome is the first screen: the paper header, the colour field with block letters, then the dark page.
func (c *mockCtx) boldHome(t time.Time) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<div class="cd-b">`)
	fmt.Fprintf(&b, `<header class="cd-b-top cd-paper" data-k="hero">%s<h1 class="cd-tag">%s</h1>%s</header>`, c.cdBar(t.Year()), esc(s.Headline), c.boldStrip(t))
	fmt.Fprintf(&b, `<div class="cd-field" data-k="stage">%s</div>`, cdStageArt(withoutYear(c.spec.Brand, t.Year()), c.spec.Brand))
	b.WriteString(`<div class="cd-night">`)
	clock := c.cdClock(cdLook{bold: true}, t)
	if c.hasNext() {
		n := c.spec.Screens[c.idx+1]
		clock += fmt.Sprintf(`<a class="cd-go-on" href="%s" data-screen="%s">%s &rarr;</a>`, esc(c.screenURL(n.ID)), esc(n.ID), esc(n.Name))
	}
	if !place(s.Tagline) && s.Tagline != "" {
		clock += fmt.Sprintf(`<p class="cd-h3 sp">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(c.boldBand("Counting down", clock))
	if g := c.boldGlance(t); len(g) > 0 {
		var l strings.Builder
		l.WriteString(`<ul class="cd-stats">`)
		for _, x := range g {
			fmt.Fprintf(&l, `<li>%s</li>`, esc(x))
		}
		l.WriteString(`</ul>`)
		b.WriteString(c.boldBand("At a glance", l.String()))
	}
	if len(s.Items) > 0 {
		b.WriteString(c.boldBand("Schedule", c.boldCards()))
	}
	if tix := c.boldTicket(); tix != "" {
		next := c.spec.Screens[c.idx+1]
		b.WriteString(c.boldBand(next.Name, fmt.Sprintf(`<p class="cd-h3 sp-b">%s</p>`, esc(next.Headline))+tix))
	}
	b.WriteString(c.boldFoot(&t, t.Year()))
	b.WriteString(`</div></div>`)
	return b.String()
}

// boldSub is a screen after the first: the same bracketed bar on the dark page, then one band with the title and the screen's body.
func (c *mockCtx) boldSub(body string) string {
	s := c.scr
	year := c.cdYear()
	head := fmt.Sprintf(`<h1 class="cd-h2">%s</h1>`, esc(s.Headline))
	if s.Tagline != "" {
		head += fmt.Sprintf(`<p class="cd-h3 sp">%s</p>`, esc(s.Tagline))
	}
	return fmt.Sprintf(`<div class="cd-b"><div class="cd-night"><header class="cd-b-sub" data-k="hero">%s</header>%s%s</div></div>`,
		c.cdBar(year), c.boldBand(cmpStr(s.Eyebrow, s.Name), head+`<div class="cd-after">`+body+`</div>`), c.boldFoot(nil, year))
}
