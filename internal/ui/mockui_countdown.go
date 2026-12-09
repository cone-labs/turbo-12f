package ui

import (
	"fmt"
	"strings"
	"time"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

const countdownCSS = `
.clock{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));border-top:1px solid var(--line);border-bottom:1px solid var(--line)}
.clock>div{padding:var(--s6) var(--s4)}
.clock>div+div{border-left:1px solid var(--line)}
.clock b{display:block;font-size:var(--t-numeral);font-weight:600;line-height:1;letter-spacing:-.04em;font-variant-numeric:tabular-nums}
.clock span{display:block;margin-top:var(--s3);color:var(--muted);font-size:var(--t-sm)}
.clk{display:flex;flex-direction:column;gap:var(--s3)}
.when{display:flex;align-items:center;gap:var(--s2);color:var(--muted);font-size:var(--t-sm)}
.sched .t{flex:none;width:6rem;font-weight:500}
@container (max-width:36rem){.clock{grid-template-columns:repeat(2,minmax(0,1fr))}.clock>div:nth-child(3){border-left:0}.clock>div:nth-child(n+3){border-top:1px solid var(--line)}.sched .t{width:4.5rem}}
`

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

func (c *mockCtx) countdownMain() string {
	s := c.scr
	t := c.countdownTarget()
	left := int(t.Sub(c.now).Seconds())
	started := left <= 0
	left = max(left, 0)
	var b strings.Builder
	b.WriteString(`<div class="page" data-layout="countdown">`)
	b.WriteString(c.opening(c.ctaButton("lg")+c.nextLink(), ""))
	fmt.Fprintf(&b, `<div class="clk"><div class="clock" data-k="clock" data-target="%s" role="timer">`, t.Format("2006-01-02T15:04:05"))
	for _, u := range []struct {
		k, label string
		v        int
	}{{"d", "Days", left / 86400}, {"h", "Hours", left % 86400 / 3600}, {"m", "Minutes", left % 3600 / 60}, {"s", "Seconds", left % 60}} {
		fmt.Fprintf(&b, `<div><b data-u="%s">%02d</b><span>%s</span></div>`, u.k, u.v, u.label)
	}
	b.WriteString(`</div>`)
	when := "Counting down to "
	if started {
		when = `<i class="flag" aria-hidden="true"></i>Started `
	}
	fmt.Fprintf(&b, `<p class="when">%s%s</p></div>`, when, esc(t.Format("2 January 2006, 15:04")))
	if len(s.Items) > 0 {
		b.WriteString(`<ul class="rows sched" data-k="schedule">`)
		for _, it := range s.Items {
			fmt.Fprintf(&b, `<li class="row row-toggle"><span class="t num">%s</span><div class="rt"><b>%s</b>%s</div></li>`, esc(it.Meta), esc(it.Title), small(it.Text))
		}
		b.WriteString(`</ul>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}
