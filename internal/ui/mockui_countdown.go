package ui

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Two flavours, chosen from mood and font (design/mock-references/countdown.md):
// elegant follows the Aisle wedding page (names as the hero, hairline chapters, quiet clock),
// bold follows the Config 2027 page (a strip of facts and the action above a statement, a dense clock).
const countdownCSS = `
.page.cd{--cd-side:11.5rem;--t-names:clamp(2.25rem,1.4rem + 3.6vw,4.2rem);--t-mid:var(--t-names);--t-join:calc(var(--t-names)*.45);--t-clock:clamp(2.25rem,.5rem + 5vw,4.5rem);max-width:var(--wide);gap:0}
.page.cd[data-look=elegant]{--cd-side:19rem;--t-names:clamp(3.5rem,1rem + 11vw,8.75rem);--t-mid:clamp(2.5rem,1rem + 6vw,5rem);--t-clock:clamp(2.25rem,.7rem + 4vw,3.75rem);max-width:68.75rem}
.cd-open{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s5);padding:var(--s6) 0 var(--s7)}
.cd h1.display{max-width:100%;font-size:var(--t-names);font-weight:400;letter-spacing:-.02em;line-height:1.1;overflow-wrap:break-word}
.cd[data-look=elegant] h1.display{font-weight:400;letter-spacing:-.025em;line-height:.92}
.cd [data-size=mid] h1.display{font-size:var(--t-mid);line-height:1}
.cd h1 .nm{display:block}
.cd h1 .nm.j{margin:var(--s1) 0;font-size:var(--t-join);font-style:italic;font-weight:400;line-height:1}
.cd-date{display:flex;flex-wrap:wrap;align-items:center;gap:var(--s2) var(--s4);margin-top:var(--s2);font-size:var(--t-xl);line-height:1.3}
.cd-date i{width:4px;height:4px;border-radius:50%;background:var(--muted)}
.cd-date em{font-style:italic}
.cd .lede{font-size:var(--t-lg);max-width:35rem}
.cd[data-look=elegant] .lede{font-style:italic}
.cd .btn{border-radius:0}
.cd[data-look=elegant] .btn.lg{height:3rem;padding:0 var(--s6);background:var(--text);color:var(--bg);font-size:var(--t-sm)}
.cd .link{min-height:2.75rem}
.cd[data-look=elegant] .link{color:var(--muted)}
.cd[data-look=bold] .link{color:var(--text);font-size:var(--t-lg);text-decoration:underline dashed;text-underline-offset:.25em}
.cd-strip{display:flex;align-items:flex-start;gap:var(--s5);width:100%;padding-bottom:var(--s5);border-bottom:1px solid var(--line)}
.cd-f{flex:1 1 0;min-width:0}
.cd-f.where{flex-grow:2.4}
.cd-f b{display:block;font-weight:500}
.cd-f span{display:block;color:var(--muted)}
.cd-go{flex:none;margin-left:auto}
.cd[data-look=bold] .cd-go .btn{height:2.25rem}
.cd h1.cd-t{font-size:var(--t-title);font-weight:500;letter-spacing:-.015em;line-height:1.15}
.cd-side .lede{font-size:var(--t-md);font-style:normal}
.cd[data-align=centre] .cd-open{align-items:center;text-align:center}
.cd[data-align=centre] .cd-date,.cd[data-align=centre] .acts-row{justify-content:center}
.clk{display:flex;flex-direction:column;gap:var(--s3);padding-bottom:var(--s7)}
.clock{--cd-pad:var(--s5);display:grid;grid-template-columns:repeat(4,max-content);justify-content:start;margin-inline:calc(-1*var(--cd-pad))}
.clock>div{position:relative;padding:0 var(--cd-pad)}
.clock>div+div::before{content:"";position:absolute;left:0;top:calc(var(--t-clock)/2 - 1rem);width:1px;height:2rem;background:var(--line)}
.clock b{display:block;font-size:var(--t-clock);font-weight:400;line-height:1;letter-spacing:-.02em;font-variant-numeric:tabular-nums}
.clock span{display:block;margin-top:var(--s2);color:var(--muted);font-size:var(--t-xs)}
.cd[data-look=bold] .clock{--cd-pad:var(--s4);grid-template-columns:repeat(4,minmax(0,1fr));margin-inline:0;padding:var(--s6) 0;border-top:1px solid var(--line);border-bottom:1px solid var(--line)}
.cd[data-look=bold] .clock>div:first-child{padding-left:0}
.cd[data-look=bold] .clock span{font-size:var(--t-sm)}
.cd[data-align=centre] .cd-ch{grid-template-columns:minmax(0,1fr);gap:var(--s6);border-top-color:var(--text)}
.cd[data-align=centre] .clock{justify-content:center;margin-inline:0}
.cd[data-align=centre] .clk{align-items:center}
.when{display:flex;align-items:center;gap:var(--s2);color:var(--muted);font-size:var(--t-sm)}
.cd-ch{display:grid;grid-template-columns:var(--cd-side) minmax(0,1fr);gap:var(--s5) var(--s8);padding:var(--s8) 0;border-top:1px solid var(--line)}
.cd-ch.first{padding-top:var(--s6);border-top:0}
.cd-side{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s3)}
.cd-side h2{font-size:var(--t-title);font-weight:500;letter-spacing:-.015em;line-height:1.15}
.cd[data-look=bold] .cd-side h2{color:var(--muted);font-size:var(--t-md);font-weight:500;letter-spacing:normal;line-height:1.5}
.cd[data-look=bold] .cd-ch{padding-top:var(--s6);border-top:0}
.cd .rows{border-top:0}
.cd .sched .row{display:grid;grid-template-columns:6.875rem minmax(0,1fr);align-items:baseline;gap:var(--s5);padding:var(--s4) 0}
.cd .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
.cd .sched.flat .row>.meta{max-width:none;white-space:nowrap}
.cd .sched .row:first-child{padding-top:0}
.cd .sched .row:last-child{padding-bottom:0;border-bottom:0}
.cd .sched .t{font-size:var(--t-md);font-weight:500}
.cd[data-look=elegant] .sched .t{font-family:var(--font)}
.cd .sched .rt b{font-size:var(--t-lg);font-weight:400;letter-spacing:-.01em;line-height:1.25}
.cd .sched .rt small{margin-top:var(--s1);font-size:var(--t-md)}
.cd[data-look=elegant] .sched .rt b{font-size:var(--t-xl);line-height:1.2}
.cd[data-look=elegant] .sched .rt small{font-style:italic}
.cd[data-look=bold] .sched .row{padding:var(--s5) 0}
.cd[data-look=bold] .sched .row:first-child{padding-top:0}
.cd-choices{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:var(--s3);margin-bottom:var(--s6)}
.cd-choice{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s1);padding:var(--s5);border:1px solid var(--line);border-radius:0;background:var(--field);text-align:left}
.cd-choice b{font-size:var(--t-xl);font-weight:400;letter-spacing:-.01em;line-height:1.2}
.cd-choice span{color:var(--muted);font-size:var(--t-sm)}
.cd-choice[aria-pressed=true]{border-color:var(--text);box-shadow:inset 0 0 0 1px var(--text)}
.cd .inp{border-radius:0}
.cd[data-look=elegant] .inp,.cd[data-look=elegant] .cd-choice{background:none}
.cd[data-look=bold] .cd-body .form{padding:var(--s5);border:2px dashed var(--text)}
.cd[data-look=bold] .inp{background:none}
.cd[data-look=elegant] .acts .btn{width:auto}
.cd[data-look=bold] .acts .btn{width:100%}
.cd-rsvp-head{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s4);margin-bottom:var(--s6)}
.cd[data-look=bold] h1.cd-t{font-weight:400;letter-spacing:-.02em}
.cd[data-round] .btn,.cd[data-round] .inp,.cd[data-round] .cd-choice{border-radius:var(--r)}
.cd-foot{display:flex;flex-wrap:wrap;justify-content:space-between;gap:var(--s2) var(--s5);padding-top:var(--s6);border-top:1px solid var(--line);color:var(--muted);font-size:var(--t-sm)}
@container (max-width:48rem){.cd-ch{grid-template-columns:minmax(0,1fr);gap:var(--s6);padding:var(--s7) 0}.cd-ch.first{padding-top:var(--s5)}}
@container (max-width:40rem){.cd-strip{flex-direction:column;gap:var(--s3)}.cd-go{width:100%;margin-left:0}.cd-go .btn{width:100%}}
@container (max-width:36rem){.cd-date i{display:none}.clock{--cd-pad:var(--s3)}.cd .sched .row{grid-template-columns:minmax(0,1fr);gap:var(--s1)}.cd .sched.flat .row{grid-template-columns:minmax(0,1fr);gap:var(--s2)}.cd-choices{grid-template-columns:minmax(0,1fr)}.cd .sched.flat .row>.meta{white-space:normal;text-align:left}}
`

type cdLook struct{ bold, centre, round bool }

func (c *mockCtx) cdLook() cdLook {
	mood, font := strings.ToLower(c.spec.Mood), c.spec.Font
	l := cdLook{round: mood == "playful"}
	switch mood {
	case "elegant", "warm", "calm":
	case "bold", "techy", "playful":
		l.bold = true
	default:
		l.bold = font != "serif" && font != "rounded"
	}
	l.centre = !l.bold && mood == "festive"
	return l
}

func (l cdLook) attrs() string {
	s := ` data-look="elegant"`
	if l.bold {
		s = ` data-look="bold"`
	}
	if l.centre {
		s += ` data-align="centre"`
	}
	if l.round {
		s += ` data-round`
	}
	return s
}

func (c *mockCtx) countdownTarget() time.Time {
	loc := c.now.Location()
	for _, layout := range []string{"2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, strings.TrimSpace(c.scr.Target), loc); err == nil {
			return t
		}
	}
	if t, ok := rolecontext.ParseMockTarget(c.scr.Target); ok {
		return t
	}
	return time.Date(c.now.Year()+1, time.January, 1, 0, 0, 0, 0, loc)
}

// splitNames turns "Ana & Tomas" into the three stacked lines of a wedding page.
func splitNames(h string) (a, b string, ok bool) {
	if utf8.RuneCountInString(h) > 40 {
		return "", "", false
	}
	lower := strings.ToLower(h)
	for _, sep := range []string{" & ", " and ", " + "} {
		if i := strings.Index(lower, sep); i > 0 {
			a, b = strings.TrimSpace(h[:i]), strings.TrimSpace(h[i+len(sep):])
			if a != "" && b != "" && len(strings.Fields(a)) <= 2 && len(strings.Fields(b)) <= 2 {
				return a, b, true
			}
		}
	}
	return "", "", false
}

// place is the tagline when it reads as a place: one short line that is not a sentence.
func place(tagline string) bool {
	return tagline != "" && utf8.RuneCountInString(tagline) <= 48 && !strings.HasSuffix(strings.TrimSpace(tagline), ".")
}

func (c *mockCtx) cdHeading(l cdLook, top bool) string {
	h := c.scr.Headline
	if a, b, ok := splitNames(h); ok && !l.bold && top {
		return fmt.Sprintf(`<h1 class="display"><span class="nm">%s</span><span class="nm j">&amp;</span><span class="nm">%s</span></h1>`, esc(a), esc(b))
	}
	return fmt.Sprintf(`<h1 class="display">%s</h1>`, esc(h))
}

func (c *mockCtx) cdOpen(l cdLook, top bool, t time.Time) string {
	s := c.scr
	var b strings.Builder
	size := ""
	if !top || utf8.RuneCountInString(s.Headline) > 36 {
		size = ` data-size="mid"`
	}
	fmt.Fprintf(&b, `<header class="cd-open" data-k="hero"%s>`, size)
	where := top && place(s.Tagline)
	if l.bold && top {
		b.WriteString(`<div class="cd-strip" data-k="facts">`)
		fmt.Fprintf(&b, `<p class="cd-f"><b>%s</b><span>%s</span></p>`, esc(t.Format("2 January 2006")), esc(t.Format("15:04")))
		if where {
			fmt.Fprintf(&b, `<p class="cd-f where"><b>%s</b></p>`, esc(s.Tagline))
		}
		if cta := c.ctaButton("lg"); cta != "" {
			fmt.Fprintf(&b, `<div class="cd-go">%s</div>`, cta)
		}
		b.WriteString(`</div>`)
	}
	if s.Eyebrow != "" {
		fmt.Fprintf(&b, `<p class="lbl">%s</p>`, esc(s.Eyebrow))
	}
	b.WriteString(c.cdHeading(l, top))
	if !l.bold && top {
		fmt.Fprintf(&b, `<p class="cd-date">%s`, esc(t.Format("2 January 2006")))
		if where {
			fmt.Fprintf(&b, `<i aria-hidden="true"></i><em>%s</em>`, esc(s.Tagline))
		}
		b.WriteString(`</p>`)
	}
	if s.Tagline != "" && !where {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(s.Tagline))
	}
	acts := c.nextLink()
	if !(l.bold && top) {
		acts = c.ctaButton("lg") + acts
	}
	if acts != "" {
		fmt.Fprintf(&b, `<div class="acts-row">%s</div>`, acts)
	}
	b.WriteString(`</header>`)
	return b.String()
}

func (c *mockCtx) cdClock(l cdLook, t time.Time) string {
	left := int(t.Sub(c.now).Seconds())
	started := left <= 0
	left = max(left, 0)
	when := "Counting down to "
	if started {
		when = `<i class="flag" aria-hidden="true"></i>Started `
	}
	caption := fmt.Sprintf(`<p class="when">%s%s</p>`, when, esc(t.Format("2 January 2006, 15:04")))
	var b strings.Builder
	b.WriteString(`<div class="clk">`)
	if !l.bold {
		b.WriteString(caption)
	}
	fmt.Fprintf(&b, `<div class="clock" data-k="clock" data-target="%s" role="timer" aria-label="Time left">`, t.Format("2006-01-02T15:04:05"))
	for _, u := range []struct {
		k, label string
		v        int
	}{{"d", "Days", left / 86400}, {"h", "Hours", left % 86400 / 3600}, {"m", "Minutes", left % 3600 / 60}, {"s", "Seconds", left % 60}} {
		fmt.Fprintf(&b, `<div><b data-u="%s">%02d</b><span>%s</span></div>`, u.k, u.v, u.label)
	}
	b.WriteString(`</div>`)
	if l.bold {
		b.WriteString(caption)
	}
	b.WriteString(`</div>`)
	return b.String()
}

// cdChapter is a hairline, a label column and the content beside it.
func cdChapter(first bool, side, body string) string {
	cls := "cd-ch"
	if first {
		cls += " first"
	}
	return fmt.Sprintf(`<section class="%s"><div class="cd-side">%s</div><div class="cd-body">%s</div></section>`, cls, side, body)
}

func (c *mockCtx) cdRows(timeFirst bool) string {
	cls := "rows sched"
	if !timeFirst {
		cls += " flat"
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<ul class="%s" data-k="schedule">`, cls)
	for _, it := range c.scr.Items {
		if timeFirst {
			fmt.Fprintf(&b, `<li class="row row-toggle"><span class="t num">%s</span><div class="rt"><b>%s</b>%s</div></li>`, esc(it.Meta), esc(it.Title), small(it.Text))
			continue
		}
		m := ""
		if it.Meta != "" {
			m = `<span class="meta">` + esc(it.Meta) + `</span>`
		}
		fmt.Fprintf(&b, `<li class="row row-toggle"><div class="rt"><b>%s</b>%s</div>%s</li>`, esc(it.Title), small(it.Text), m)
	}
	b.WriteString(`</ul>`)
	return b.String()
}

func count(n int) string {
	if n == 1 {
		return "1 event"
	}
	return fmt.Sprintf("%d events", n)
}

func (c *mockCtx) cdFoot(t *time.Time) string {
	s := fmt.Sprintf(`<footer class="cd-foot"><span>%s</span>`, esc(c.spec.Brand))
	if t != nil {
		s += fmt.Sprintf(`<span>%s</span>`, esc(t.Format("2 January 2006")))
	}
	return s + `</footer>`
}

func (c *mockCtx) cdPage(l cdLook, layout, inner string) string {
	return fmt.Sprintf(`<div class="page cd" data-layout="%s"%s>%s</div>`, layout, l.attrs(), inner)
}

// countdownMain is the first screen (or any screen with a target): facts, clock and schedule.
// A later screen without a target is the same chapter without the hero and the clock.
func (c *mockCtx) countdownMain() string {
	s := c.scr
	l := c.cdLook()
	if c.idx > 0 && s.Target == "" {
		body := ""
		if len(s.Items) > 0 {
			body = c.cdRows(timedItems(s.Items)*2 >= len(s.Items))
		}
		if cta := c.ctaButton("lg"); cta != "" {
			body += `<div class="acts-row">` + cta + `</div>`
		}
		return c.cdSubpage(l, "countdown", body)
	}
	t := c.countdownTarget()
	var b strings.Builder
	b.WriteString(c.cdOpen(l, true, t))
	b.WriteString(c.cdClock(l, t))
	if len(s.Items) > 0 {
		b.WriteString(cdChapter(false, fmt.Sprintf(`<h2>Schedule</h2><p class="lbl">%s</p>`, count(len(s.Items))), c.cdRows(true)))
	}
	b.WriteString(c.cdFoot(&t))
	return c.cdPage(l, "countdown", b.String())
}

// cdSubpage is a screen after the first: the title and its note in the label column, as the Aisle reply chapter lays it out.
func (c *mockCtx) cdSubpage(l cdLook, layout, body string) string {
	s := c.scr
	title := fmt.Sprintf(`<h1 class="cd-t">%s</h1>`, esc(s.Headline))
	if s.Tagline != "" {
		title += fmt.Sprintf(`<p class="lede">%s</p>`, esc(s.Tagline))
	}
	lead := ""
	if s.Eyebrow != "" {
		lead = fmt.Sprintf(`<p class="lbl">%s</p>`, esc(s.Eyebrow))
	}
	side := lead + title
	if l.bold {
		side, body = fmt.Sprintf(`<p class="lbl">%s</p>`, esc(cmpStr(s.Eyebrow, s.Name))), `<div class="cd-rsvp-head">`+title+`</div>`+body
	}
	return c.cdPage(l, layout, cdChapter(true, side, body)+c.cdFoot(nil))
}

// rsvpMain is the reply screen: the two answers of the Aisle page (elegant) or one dashed register box (bold), then the fields.
func (c *mockCtx) rsvpMain() string {
	s := c.scr
	l := c.cdLook()
	body := ""
	if !l.bold && hasAny(words(s.ID+" "+s.Name+" "+s.Headline), "rsvp", "reply", "attend", "attending", "join", "coming") {
		body = `<div class="cd-choices" role="group" aria-label="Your reply">` +
			`<button type="button" class="cd-choice" aria-pressed="true"><b>Yes, I will be there</b><span>We will save you a seat</span></button>` +
			`<button type="button" class="cd-choice" aria-pressed="false"><b>Not able to</b><span>We will miss you</span></button></div>`
	}
	return c.cdSubpage(l, "form", body+c.formBody())
}
