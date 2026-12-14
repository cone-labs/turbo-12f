package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Two flavours, chosen from mood and font (design/mock-references/countdown.md):
// elegant follows the Aisle wedding sites (a tinted bar, giant serif names, hairline chapters, a quiet clock),
// bold follows the Figma Config 2027 page (a paper header with a bracketed wordmark and a strip of facts, a full-bleed colour
// field with block letters, then a dark page of mono labels and big sans lines).
// Each flavour keeps its own CSS and its own tokens (--cd-*): the shared scale of the factory screens does not bind them.
const countdownCSS = cdBaseCSS + cdBoldCSS + cdElegantCSS

const cdBaseCSS = `
.cd{--cd-pad:clamp(1.25rem,6.9vw,1.7rem);--cd-mono:` + monoStack + `;--cd-t-cap:.6875rem;--cd-t-mono:.875rem;container-type:inline-size;gap:0}
.cd main,.cd .cd-main{display:flex;flex-direction:column;flex:1;min-width:0}
.cd h1,.cd h2{text-wrap:balance}
.cd .btn{border-radius:0}
.cd[data-round] .btn,.cd[data-round] .inp,.cd[data-round] .cd-choice{border-radius:var(--r)}
.cd .link{min-height:2.75rem}
.cd .rows{border-top:0}
.cd .sched .row{display:grid;grid-template-columns:6.875rem minmax(0,1fr);align-items:baseline;gap:var(--s5);padding:var(--s4) 0}
.cd .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
.cd .sched.flat .row>.meta{max-width:none;white-space:nowrap}
.cd .sched .row:first-child{padding-top:0}
.cd .sched .row:last-child{padding-bottom:0;border-bottom:0}
.cd .sched .t{font-size:var(--t-md);font-weight:500}
.cd .rt small{margin-top:var(--s1)}
.clk{display:flex;flex-direction:column;gap:var(--s3)}
.clock{display:grid;grid-template-columns:repeat(4,minmax(0,1fr))}
.clock>div{position:relative}
.clock b{display:block;font-weight:400;line-height:1;font-variant-numeric:tabular-nums}
.clock span{display:block}
.when{display:flex;align-items:center;gap:var(--s2);color:var(--muted);font-size:var(--t-sm)}
.cd-choices{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:var(--s3);margin-bottom:var(--s6)}
.cd-choice{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s1);padding:var(--s5);border:1px solid var(--line);border-radius:0;background:var(--field);text-align:left}
.cd-choice b{font-size:var(--t-xl);font-weight:400;letter-spacing:-.01em;line-height:1.2}
.cd-choice span{color:var(--muted);font-size:var(--t-sm)}
.cd-choice[aria-pressed=true]{border-color:var(--text);box-shadow:inset 0 0 0 1px var(--text)}
.cd .inp{border-radius:0;background:none}
.cd .acts .btn{width:auto}
@container (max-width:36rem){.cd .sched .row{grid-template-columns:minmax(0,1fr);gap:var(--s1)}.cd .sched.flat .row{grid-template-columns:minmax(0,1fr);gap:var(--s2)}.cd .sched.flat .row>.meta{white-space:normal;text-align:left}.cd-choices{grid-template-columns:minmax(0,1fr)}.cd .form{grid-template-columns:minmax(0,1fr)}}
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

func (c *mockCtx) countdownTarget() time.Time { return c.targetOf(c.scr.Target) }

func (c *mockCtx) targetOf(raw string) time.Time {
	loc := c.now.Location()
	for _, layout := range []string{"2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, strings.TrimSpace(raw), loc); err == nil {
			return t
		}
	}
	if t, ok := rolecontext.ParseMockTarget(raw); ok {
		return t
	}
	return time.Date(c.now.Year()+1, time.January, 1, 0, 0, 0, 0, loc)
}

// cdYear is the year the event is in, read from the first screen that counts down, for the wordmark on screens that do not.
func (c *mockCtx) cdYear() int {
	for _, s := range c.spec.Screens {
		if s.Target != "" {
			return c.targetOf(s.Target).Year()
		}
	}
	return c.now.Year()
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

// withoutYear drops a trailing year from a name that the wordmark shows on its own.
func withoutYear(name string, year int) string {
	y := strconv.Itoa(year)
	if s := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(name), y)); strings.HasSuffix(strings.TrimSpace(name), y) && s != "" {
		return s
	}
	return name
}

// cdRoot wraps a countdown page in its flavour. The whole page is the main landmark, bar included.
func (c *mockCtx) cdRoot(l cdLook, layout, style, inner string) string {
	if style != "" {
		style = fmt.Sprintf(` style="%s"`, style)
	}
	return fmt.Sprintf(`<div class="app cd" data-layout="%s"%s%s>%s</div>`, layout, l.attrs(), style, inner)
}

// countdownPage is the template entry: the first screen (or any screen with a target) is the opening, the clock and the schedule;
// a later screen without a target is a chapter without the opening and the clock.
func (c *mockCtx) countdownPage() (css, body string) {
	s := c.scr
	l := c.cdLook()
	layout := "countdown"
	var inner string
	switch {
	case s.Target == "" && layoutOf(s) == layoutForm:
		layout, inner = "form", c.cdSub(l, c.cdReplyBody(l))
	case s.Target == "" && c.idx > 0:
		inner = c.cdSub(l, c.cdInfoBody())
	default:
		t := c.countdownTarget()
		if l.bold {
			inner = c.boldHome(t)
		} else {
			inner = c.elegantHome(l, t)
		}
	}
	style := ""
	if l.bold {
		style = c.boldVars()
	} else {
		style = "--cd-bar:" + mix(c.th.Background, c.th.Primary, .06)
	}
	return layoutsCSS + countdownCSS, `<main class="cd-main">` + c.cdRoot(l, layout, style, inner) + `</main>`
}

func (c *mockCtx) cdInfoBody() string {
	body := ""
	if len(c.scr.Items) > 0 {
		body = c.cdRows(timedItems(c.scr.Items)*2 >= len(c.scr.Items))
	}
	if cta := c.ctaButton("lg"); cta != "" {
		body += `<div class="acts-row">` + cta + `</div>`
	}
	return body
}

// cdReplyBody is the reply screen: the two answers of the Aisle page (elegant) or one dashed register box (bold), then the fields.
func (c *mockCtx) cdReplyBody(l cdLook) string {
	s := c.scr
	body := ""
	if !l.bold && hasAny(words(s.ID+" "+s.Name+" "+s.Headline), "rsvp", "reply", "attend", "attending", "join", "coming") {
		body = `<div class="cd-choices" role="group" aria-label="Your reply">` +
			`<button type="button" class="cd-choice" aria-pressed="true"><b>Yes, I will be there</b><span>We will save you a seat</span></button>` +
			`<button type="button" class="cd-choice" aria-pressed="false"><b>Not able to</b><span>We will miss you</span></button></div>`
	}
	return body + c.formBody()
}

// cdSub is a screen after the first (or a reply screen): the flavour's bar, then the screen as one chapter.
func (c *mockCtx) cdSub(l cdLook, body string) string {
	if l.bold {
		return c.boldSub(body)
	}
	return c.elegantSub(l, body)
}
