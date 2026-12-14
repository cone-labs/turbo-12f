package ui

import (
	"fmt"
	"hash/fnv"
	"regexp"
	"sort"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// The planner flavours (OpenTodo on a screen, OpenTodo and Finch on a phone) draw a task as one row of cells. The spec has no
// fields for priority, project or labels, so they are read from what a person writes in a task's detail: "09:30", "1h 30m",
// "Overdue", "Dec 9", "Work · deep-work". Whatever does not read as one of those stays as a label chip.

var (
	taskTimeRe   = regexp.MustCompile(`^(\d{1,2}):(\d{2})(?:\s*[–-]\s*(\d{1,2}):(\d{2}))?$`)
	taskEstRe    = regexp.MustCompile(`(?i)^\d+(?:\.\d+)?\s?(?:h|hr|hrs|hours?|m|min|mins|minutes?)(?:\s?\d+\s?(?:m|min))?$`)
	taskDayWords = `today|tomorrow|yesterday|tonight|this week|next week|this month|overdue|late|mon|tue|wed|thu|fri|sat|sun|(?:mon|tues|wednes|thurs|fri|satur|sun)day`
	taskDateRe   = regexp.MustCompile(`(?i)^(?:` + taskDayWords + `)(?:,?\s+(?:\d{1,2}:\d{2}|(?:jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*\.?\s+\d{1,2}))?$|^(?:jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*\.?\s+\d{1,2}$|^\d{1,2}\s+(?:jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*$`)
	taskDayTimeR = regexp.MustCompile(`(?i)^(` + taskDayWords + `)\s+(\d{1,2}:\d{2})$`)
	taskRepeatRe = regexp.MustCompile(`(?i)\b(every|daily|weekly|monthly|repeats?|recurring)\b`)
	taskRewardRe = regexp.MustCompile(`(?i)^\d+\s+(?:coins?|pts?|points?|xp|stars?|gems?)$`)
	taskNoteRe   = regexp.MustCompile(`[.!?,;:]|\s-\s|\s—\s`)
)

// taskCells is one task's detail split into the cells of a row.
type taskCells struct {
	time, date, est, reward string
	project                 string
	labels                  []string
	repeat, late            bool
	every                   string
	note                    string
}

func trimTokens(s string) []string {
	var out []string
	for _, p := range strings.FieldsFunc(s, func(r rune) bool { return r == '·' || r == '•' }) {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func parseTask(it rolecontext.MockItem) taskCells {
	var t taskCells
	for _, tok := range trimTokens(it.Meta) {
		low := strings.ToLower(tok)
		switch {
		case taskTimeRe.MatchString(tok):
			m := taskTimeRe.FindStringSubmatch(tok)
			t.time = fmt.Sprintf("%02d:%s", atoiSafe(m[1]), m[2])
		case taskRewardRe.MatchString(tok):
			t.reward = strings.Fields(tok)[0]
		case taskEstRe.MatchString(tok):
			t.est = tok
		case low == "overdue" || low == "late":
			t.late = true
			if t.date == "" {
				t.date = "Overdue"
			}
		case taskDayTimeR.MatchString(tok):
			m := taskDayTimeR.FindStringSubmatch(tok)
			t.date, t.time = capFirst(m[1]), m[2]
			t.late = strings.EqualFold(m[1], "yesterday")
		case taskDateRe.MatchString(tok):
			t.date = tok
		case hasAny(words(tok), doneWords...) && len(words(tok)) == 1:
		case taskRepeatRe.MatchString(tok):
		default:
			t.labels = append(t.labels, tok)
		}
		if taskRepeatRe.MatchString(tok) {
			t.repeat = true
			if t.every == "" {
				t.every = tok
			}
		}
	}
	if x := strings.TrimSpace(it.Text); x != "" {
		parts := trimTokens(x)
		switch {
		case len([]rune(x)) <= 28 && !taskNoteRe.MatchString(x) && len(parts) > 0 && len(strings.Fields(parts[0])) <= 3 && !startsWithDigit(parts[0]):
			t.project = parts[0]
			t.labels = append(parts[1:], t.labels...)
		default:
			t.note = x
		}
		if taskRepeatRe.MatchString(x) {
			t.repeat = true
		}
	}
	return t
}

func startsWithDigit(s string) bool { return s != "" && s[0] >= '0' && s[0] <= '9' }

func atoiSafe(s string) int {
	n := 0
	for _, r := range s {
		n = n*10 + int(r-'0')
	}
	return n
}

func capFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// hueOf gives a project or label one of four theme colours, the same one every time.
func hueOf(s string) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToLower(s)))
	return int(h.Sum32() % 4)
}

// ringOf is a task's circle. Its colour and fill carry the priority OpenTodo shows (red full, orange light, blue empty, grey
// empty); a tick or a cross says the state in a shape too, so it is never colour alone.
func ringOf(st string) string {
	p := "p4"
	switch st {
	case statusBad:
		p = "p1"
	case statusNow:
		p = "p2"
	case statusActive:
		p = "p3"
	case statusDone:
		p = "pd"
	}
	return fmt.Sprintf(`<span class="mk %s" aria-hidden="true">%s</span>`, p, markFor(st))
}

// taskCols is which cells any row of a list has, so the grid keeps only those columns.
type taskCols struct{ time, project, labels, est, date bool }

func colsOf(cells []taskCells) taskCols {
	var c taskCols
	for _, t := range cells {
		c.time = c.time || t.time != ""
		c.project = c.project || t.project != ""
		c.labels = c.labels || len(t.labels) > 0
		c.est = c.est || t.est != ""
		c.date = c.date || t.date != ""
	}
	return c
}

// template is the grid-template-columns the desktop row uses, one named line per cell.
func (c taskCols) template() string {
	var b strings.Builder
	b.WriteString("[mk] 1.25rem")
	if c.time {
		b.WriteString(" [tm] 4.25rem")
	}
	b.WriteString(" [tt] minmax(0,1fr)")
	if c.project {
		b.WriteString(" [pj] minmax(0,9.5rem)")
	}
	if c.labels {
		b.WriteString(" [lb] minmax(0,10rem)")
	}
	if c.est {
		b.WriteString(" [es] 4.5rem")
	}
	if c.date {
		b.WriteString(" [dt] 5.5rem")
	}
	b.WriteString(" [go] 1.25rem")
	return b.String()
}

func dotOf(name string) string {
	return fmt.Sprintf(`<i class="pd h%d" aria-hidden="true"></i>`, hueOf(name))
}

func chip(label string) string {
	return fmt.Sprintf(`<span class="chip h%d">%s</span>`, hueOf(label), esc(label))
}

// taskRow is one task: the ring, a time, the title with what repeats, then the cells the list has. On a wide page they sit in
// columns; on a narrow one they wrap under the title as one muted line, as OpenTodo does on a phone.
func (c *mockCtx) taskRow(it rolecontext.MockItem, t taskCells, cols taskCols) string {
	st := statusOf(it)
	var b strings.Builder
	fmt.Fprintf(&b, `<li class="row row-toggle s-%s tk2">%s%s`, orNone(st), srStatus(st), ringOf(st))
	rep := ""
	if t.repeat {
		rep = `<span class="rp" title="Repeats">` + icon("repeat") + `<span class="sr">Repeats</span></span>`
	}
	fmt.Fprintf(&b, `<div class="tt"><b>%s</b>%s%s</div><div class="mt">`, esc(it.Title), rep, small(t.note))
	if cols.time {
		cls := "tm num"
		if t.late {
			cls += " late"
		}
		if t.time != "" {
			fmt.Fprintf(&b, `<span class="%s">%s</span>`, cls, esc(t.time))
		} else {
			b.WriteString(`<span class="tm" aria-hidden="true"></span>`)
		}
	}
	if cols.project {
		if t.project != "" {
			fmt.Fprintf(&b, `<span class="pj">%s<span>%s</span></span>`, dotOf(t.project), esc(t.project))
		} else {
			b.WriteString(`<span class="pj" aria-hidden="true"></span>`)
		}
	}
	if cols.labels {
		if len(t.labels) > 0 {
			b.WriteString(`<span class="lb">` + icon("tag"))
			for _, l := range t.labels {
				b.WriteString(chip(l))
			}
			b.WriteString(`</span>`)
		} else {
			b.WriteString(`<span class="lb" aria-hidden="true"></span>`)
		}
	}
	if t.every != "" {
		fmt.Fprintf(&b, `<span class="ev">%s<span>%s</span></span>`, icon("repeat"), esc(t.every))
	}
	if cols.est {
		if t.est != "" {
			fmt.Fprintf(&b, `<span class="es">%s<span>%s</span></span>`, icon("clock"), esc(t.est))
		} else {
			b.WriteString(`<span class="es" aria-hidden="true"></span>`)
		}
	}
	if cols.date {
		if t.date != "" {
			cls := "dt"
			if t.late {
				cls += " late"
			}
			fmt.Fprintf(&b, `<span class="%s">%s<span>%s</span></span>`, cls, icon("calendar"), esc(t.date))
		} else {
			b.WriteString(`<span class="dt" aria-hidden="true"></span>`)
		}
	}
	b.WriteString(`</div><span class="go" aria-hidden="true">` + icon("chev-down") + `</span></li>`)
	return b.String()
}

// plannerList is whether a screen of a dashboard or phone app is a list of things to do rather than invoices or orders.
func (c *mockCtx) plannerList() bool {
	if !c.appShell() || layoutOf(c.scr) != layoutList {
		return false
	}
	return taskLike(c.scr) || hasAny(screenWords(c.scr), "today", "upcoming", "inbox", "anytime", "backlog", "planner", "agenda", "todo")
}

func withMeta(it rolecontext.MockItem, text func(i int) string, i int) rolecontext.MockItem {
	if text != nil {
		it.Meta = text(i)
	}
	return it
}

// screenCols is which cells any task on the screen has, so every band of a list shares one set of columns.
func screenCols(items []rolecontext.MockItem, text func(i int) string) taskCols {
	cells := make([]taskCells, len(items))
	for i := range items {
		cells[i] = parseTask(withMeta(items[i], text, i))
	}
	return colsOf(cells)
}

// taskList draws the rows of a list under one grid so the cells line up from row to row.
func (c *mockCtx) taskList(items []rolecontext.MockItem, idx []int, text func(i int) string, cols taskCols) string {
	cells := make([]taskCells, len(idx))
	for k, i := range idx {
		cells[k] = parseTask(withMeta(items[i], text, i))
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<ul class="rows tl" data-k="list" style="--cols:%s">`, cols.template())
	for k, i := range idx {
		b.WriteString(c.taskRow(withMeta(items[i], text, i), cells[k], cols))
	}
	b.WriteString(`</ul>`)
	return b.String()
}

var lateRe = regexp.MustCompile(`(?i)\b\d+\s+(?:\w+\s+){0,2}?(?:late|overdue|behind)\b`)

// lede is the sentence under a task page's title: the first clause in ink, what is late in red, the rest muted with its
// numbers in ink.
func lede(s string) string {
	first, rest := s, ""
	if i := strings.Index(s, ". "); i >= 0 && i < len(s)-2 {
		first, rest = s[:i+1], s[i+2:]
	}
	paint := func(x string) string {
		var b strings.Builder
		last := 0
		for _, m := range lateRe.FindAllStringIndex(x, -1) {
			b.WriteString(esc(x[last:m[0]]))
			b.WriteString(`<span class="late">` + esc(x[m[0]:m[1]]) + `</span>`)
			last = m[1]
		}
		b.WriteString(esc(x[last:]))
		return b.String()
	}
	out := `<b>` + paint(first) + `</b>`
	if rest != "" {
		out += ` ` + paint(rest)
	}
	return out
}

const taskCSS = `
:root{--t-11:.71875rem;--t-13:.8125rem;--t-20:1.25rem;--r-lg:1rem;--r-xl:1.5rem;--r-7:.4375rem;--tm:var(--ok);--ok-ink:var(--ok);--bad-ink:var(--bad);--bad-t2:var(--field);--bad-t55:var(--bad);--warn-t25:var(--field)}
@supports(color:color-mix(in oklab,red,red)){:root{--ok-ink:color-mix(in oklab,var(--ok) 55%,var(--text));--bad-ink:color-mix(in oklab,var(--bad) 72%,var(--text));--tm:var(--ok-ink);--bad-t2:color-mix(in oklab,var(--bad) 9%,var(--bg));--bad-t55:color-mix(in oklab,var(--bad) 55%,var(--bg));--warn-t25:color-mix(in oklab,var(--warn) 25%,var(--bg))}}
.tl{display:flex;flex-direction:column}
.tl .row{display:grid;grid-template-columns:var(--cols);align-items:center;column-gap:var(--s3);min-height:2.25rem;padding:var(--s2);border-bottom:1px solid var(--line)}
.tl .row:last-child{border-bottom:0}
.tl .mk{grid-column:mk;grid-row:1;width:1.25rem;height:1.25rem;margin:0;border:2px solid var(--muted)}
.tl .tm{grid-column:tm;grid-row:1;color:var(--tm);font:500 var(--t-xs)/1.4 var(--font);font-variant-numeric:tabular-nums;letter-spacing:0}
.tl .tm.late{color:var(--bad-ink)}
.tl .tt{grid-column:tt;grid-row:1;display:flex;align-items:center;gap:var(--s2);min-width:0}
.tl .tt b{display:block;min-width:0;font-size:var(--t-13);font-weight:400;line-height:1.5}
.tl .tt small{margin:0;font-size:var(--t-xs)}
.tl .rp{display:inline-flex;color:var(--muted)}
.tl .mt{display:contents}
.tl .pj{grid-column:pj}.tl .lb{grid-column:lb}.tl .es{grid-column:es}.tl .dt{grid-column:dt}.tl .go{grid-column:go}.tl .pj,.tl .lb,.tl .es,.tl .dt,.tl .go{grid-row:1}
.tl .pj,.tl .lb,.tl .es,.tl .dt{display:inline-flex;align-items:center;gap:var(--s1);min-width:0;color:var(--muted);font-size:var(--t-xs);line-height:1.4}
.tl .pj span,.tl .dt span,.tl .es span{min-width:0;overflow-wrap:anywhere}
.tl .es,.tl .dt{justify-content:flex-end;font-variant-numeric:tabular-nums}
.tl .es .ic,.tl .dt .ic{width:.8125rem;height:.8125rem}
.tl .dt.late{color:var(--bad-ink)}
.tl .go{display:grid;place-items:center;color:var(--muted)}
.tl .ev,.tl .lb .ic{display:none}
.tl .go .ic{width:.875rem;height:.875rem}
.tl .row:hover{background:var(--field)}
.tl .lb{flex-wrap:nowrap;gap:var(--s1);overflow:hidden}
.h0{--hue:var(--primary)}.h1{--hue:var(--secondary)}.h2{--hue:var(--accent)}.h3{--hue:var(--info,var(--primary))}
i.pd{display:inline-block;flex:none;width:.5rem;height:.5rem;border-radius:50%;background:var(--hue,var(--primary))}
.chip{display:inline-flex;align-items:center;max-width:100%;padding:0 var(--s2);border-radius:var(--r-sm);background:var(--field);color:var(--text);font-size:var(--t-xs);font-weight:400;line-height:1.5;overflow-wrap:anywhere}
.tl .chip{white-space:nowrap}
@supports(color:color-mix(in oklab,red,red)){.chip{background:color-mix(in oklab,var(--hue,var(--text)) 15%,var(--bg));color:color-mix(in oklab,var(--hue,var(--text)) 60%,var(--text))}}
.mk.p1{border-color:var(--bad);background:var(--bad-t55)}
.mk.p2{border-color:var(--warn);background:var(--warn-t25)}
.mk.p3{border-color:var(--primary);background:transparent}
.mk.pd{border-color:var(--ok);background:var(--ok)}
.tl .row.s-done .tt b{color:var(--muted)}
.tl .row.s-done .dt,.tl .row.s-done .tm{color:var(--muted)}
.tl .row.s-now::before,.tl .row.s-bad::before{display:none}
.tl .row.s-now,.tl .row.s-bad{padding-left:var(--s2)}
.late{color:var(--bad-ink)}
.ap .sub .late{font-weight:400}
@container (max-width:44rem){
.tl .row{grid-template-columns:auto minmax(0,1fr) auto;align-items:start;row-gap:2px}
.tl .mk{grid-column:1;grid-row:1/3;margin-top:2px}
.tl .tt{grid-column:2;grid-row:1}
.tl .mt{grid-column:2/4;grid-row:2;display:flex;flex-wrap:wrap;align-items:center;gap:2px var(--s3);min-width:0;font-size:var(--t-xs)}
.tl .go{grid-column:3;grid-row:1}
.tl .tm,.tl .pj,.tl .lb,.tl .es,.tl .dt{grid-column:auto;grid-row:auto}
.tl .tm{display:inline-flex;flex:none}
.tl .mt>[aria-hidden=true]:empty{display:none}
.tl .es,.tl .dt{justify-content:flex-start}
.tl .dt{order:-2}.tl .tm{order:-1}
.mt:has(.dt:not([aria-hidden])) .tm{margin-left:calc(var(--s1) - var(--s3))}
.tl .dt .ic{display:none}
.tl .lb{gap:0 var(--s1)}
.tl .lb .ic{display:block;width:.8125rem;height:.8125rem;margin-right:2px}
.tl .chip{padding:0;background:none;color:var(--muted);white-space:normal;overflow-wrap:anywhere}
.tl .lb{overflow:visible;flex-wrap:wrap}
.tl .chip:not(:last-child)::after{content:",";margin-right:2px}
.tl .ev{display:inline-flex;align-items:center;gap:var(--s1);color:var(--muted)}
.tl .ev .ic{width:.8125rem;height:.8125rem}
}
`

// plannerHead is the rail's head in a planner: the workspace switcher with search and add beside it, then the Tasks well.
func (c *mockCtx) plannerHead(brand string) string {
	return `<div class="bh">` + strings.Replace(brand, `</a>`, icon("chev-down")+`</a>`, 1) +
		`<span class="bi" aria-hidden="true">` + icon("search") + icon("plus") + `</span></div>` +
		`<div class="mw" aria-hidden="true"><span class="on">` + icon("check-circle") + `Tasks</span><span class="nt">` + icon("notes") + `</span></div>`
}

// plannerCSS is what a task app adds to the shared app shell, measured on OpenTodo: a rail head, a title with its date, a
// quick-add bar, bands with a ghost action.
const plannerCSS = `
.bh,.mw,.bi,.ph-t,.ct2,.ba,.brand .ic{display:none}
@media(min-width:48rem){
.app[data-planner][data-nav=side] .bh{display:flex;align-items:center;gap:var(--s1);height:2.5rem}
.app[data-planner][data-nav=side] .bh .brand{flex:1;min-width:0;height:2.25rem;padding:0 var(--s2);border-radius:var(--r-sm);font-size:var(--t-sm);font-weight:600;gap:var(--s2)}
.app[data-planner][data-nav=side] .bh .brand i{width:1.5rem;height:1.5rem;border-radius:var(--r-sm);font-size:var(--t-xs)}
.app[data-planner][data-nav=side] .bh .brand span{min-width:0;overflow-wrap:anywhere;white-space:normal;line-height:1.2}
.app[data-planner][data-nav=side] .bh .brand .ic{display:block;width:.875rem;height:.875rem;margin-left:auto;color:var(--muted)}
.app[data-planner][data-nav=side] .bi{display:none;flex:none;gap:2px;color:var(--muted)}
@media(min-width:64rem){.app[data-planner][data-nav=side] .bi{display:flex}}
.app[data-planner][data-nav=side] .bi .ic{box-sizing:content-box;width:1rem;height:1rem;padding:var(--s2);border-radius:var(--r-sm)}
.app[data-planner][data-nav=side] .mw{display:flex;gap:2px;padding:2px;border:1px solid var(--line);border-radius:var(--r-sm);background:var(--field);color:var(--muted);font-size:var(--t-xs);font-weight:500}
.app[data-planner][data-nav=side] .mw span{display:flex;align-items:center;justify-content:center;gap:var(--s2);height:1.625rem;border-radius:var(--r-sm)}
.app[data-planner][data-nav=side] .mw .on{flex:1;background:var(--bg);color:var(--text);box-shadow:0 0 0 1px var(--line)}
.app[data-planner][data-nav=side] .mw .nt{width:2rem}
.app[data-planner][data-nav=side] .mw .ic{width:.875rem;height:.875rem}
.app[data-planner][data-nav=side] .tb nav a.on::before{display:none}
.app[data-planner][data-nav=side] .tb nav a{height:2.25rem}
.app[data-planner][data-nav=side] .tb nav a.on{background:var(--sel);font-weight:500}
.app[data-planner][data-nav=side] .tb .ct{font-size:var(--t-xs);font-weight:400}
.app[data-planner][data-nav=side] .tb .rk{border-top:0}
.app[data-planner] .ph-t{display:flex;align-items:center;gap:2px;color:var(--muted)}
.app[data-planner] .ph-t .ic{box-sizing:content-box;width:1rem;height:1rem;padding:var(--s2);border-radius:var(--r-sm)}
}
.pg{display:none}
@media(min-width:48rem){
.app[data-nav=side] .pg{display:flex;flex-direction:column;gap:2px;margin-top:var(--s3)}
.pg .gl{padding:var(--s2) var(--s3);color:var(--muted);font-size:var(--t-11);font-weight:600;letter-spacing:.04em;text-transform:uppercase}
.pg .pr{display:flex;align-items:center;gap:var(--s3);height:2.25rem;padding:0 var(--s3);color:var(--muted);font-size:var(--t-sm)}
.pg .pr .nl{flex:1;min-width:0;overflow-wrap:anywhere}
.pg .pr .ct{margin:0;color:var(--muted);font:400 var(--t-xs) var(--font);font-variant-numeric:tabular-nums}
}
.app[data-planner] .ap .prog{flex-direction:row;align-items:center;gap:var(--s3);color:var(--muted)}
.app[data-planner] .ap .prog .seg{flex:0 1 10rem;margin:0;height:4px}
.app[data-planner] .ap .prog p{font-size:var(--t-xs)}
.app[data-planner] .ap .ph{padding-bottom:var(--s2)}
.app[data-planner] .ap .ph h1{font-weight:650}
.app[data-planner] .ap .ph .eyb{font-size:var(--t-md);font-weight:400}
.app[data-planner] .ap .ph .sub.lede{max-width:44rem;margin-top:var(--s2);color:var(--muted);font-size:var(--t-md);line-height:1.6}
.app[data-planner] .ap .ph .sub.lede b{color:var(--text);font-weight:600}
.app[data-planner] .ap .ph{border-bottom:0}
.app[data-planner] .ap .compose{min-height:3.25rem;gap:var(--s3);padding:var(--s2) var(--s3);border:1px solid var(--line);border-radius:var(--r-sm);background:var(--field);color:var(--muted);font-size:var(--t-13)}
.app[data-planner] .ap .compose .ic{width:1.25rem;height:1.25rem;color:var(--ok)}
.app[data-planner] .ap .compose .ct2{display:none;align-items:center;gap:var(--s2);color:var(--muted)}
.app[data-planner] .ap .compose .ct2 .ic{width:1rem;height:1rem;color:var(--muted)}
@container (min-width:36rem){.app[data-planner] .ap .compose .ct2{display:flex}}
.app[data-planner] .ap .compose .btn{height:2rem}
.band .ba{display:inline-flex;color:var(--muted);font-size:var(--t-xs);font-weight:500}
.band .n+.ba{margin-left:auto}
.band .ba+.ba{margin-left:var(--s4)}
.app[data-planner] .band{min-height:2rem;padding:0 var(--s2);background:var(--field);color:var(--text);font-size:var(--t-xs);font-weight:500}
.app[data-planner] .bands{gap:var(--s3)}
`

// railProjects is the rail's Projects group: every project the tasks name, with how many open tasks it holds.
func (c *mockCtx) railProjects() string {
	if !c.plannerShell() {
		return ""
	}
	type proj struct {
		name string
		n    int
	}
	var order []string
	count := map[string]int{}
	known := map[string]bool{}
	total := map[string]int{}
	seen := map[string]bool{}
	for _, s := range c.spec.Screens {
		if layoutOf(s) != layoutList && layoutOf(s) != layoutBoard && layoutOf(s) != layoutCalendar {
			continue
		}
		for _, it := range s.Items {
			t := parseTask(it)
			key := strings.ToLower(t.project + "|" + it.Title)
			if t.project == "" || seen[key] {
				continue
			}
			seen[key] = true
			total[t.project]++
			if !known[t.project] {
				known[t.project] = true
				order = append(order, t.project)
			}
			if statusOf(it) != statusDone {
				count[t.project]++
			}
		}
	}
	shared := false
	for _, n := range total {
		shared = shared || n > 1
	}
	if len(order) == 0 || !shared {
		return ""
	}
	sort.SliceStable(order, func(a, b int) bool { return count[order[a]] > count[order[b]] })
	var b strings.Builder
	b.WriteString(`<div class="pg" data-k="projects"><span class="gl">Projects</span>`)
	for _, name := range order[:min(len(order), 5)] {
		fmt.Fprintf(&b, `<span class="pr">%s<span class="nl">%s</span><span class="ct num">%d</span></span>`, dotOf(name), esc(name), count[name])
	}
	b.WriteString(`</div>`)
	return b.String()
}

// glance is the phone's three summary cards on a day: what is next, how much is done, how much is late.
func (c *mockCtx) glance() string {
	if !c.phone() || c.playful() || !c.plannerList() {
		return ""
	}
	items := c.scr.Items
	done, late := 0, 0
	next := -1
	for i, it := range items {
		switch statusOf(it) {
		case statusDone:
			done++
			continue
		case statusBad:
			late++
		}
		if next < 0 && parseTask(it).time != "" && statusOf(it) != statusBad {
			next = i
		}
	}
	if len(items) < 3 || done+late == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<div class="gl-cards" data-k="progress">`)
	if next >= 0 && hasAny(screenWords(c.scr), "today", "now") {
		t := parseTask(items[next])
		sub := cmpStr(t.project, t.est)
		fmt.Fprintf(&b, `<div class="gc gn"><div class="gt"><span class="gk">Up next</span><b>%s</b><small>%s</small></div><div class="gb"><b>%s</b></div>%s</div>`,
			esc(t.time), esc(sub), esc(items[next].Title), icon("chev-right"))
	}
	fmt.Fprintf(&b, `<div class="gc gd"><span class="gk">Done today</span><div class="gr">%s<p><b>%d</b><span class="of">/%d</span></p></div></div>`, ringSVG(done, len(items)), done, len(items))
	if late > 0 {
		fmt.Fprintf(&b, `<div class="gc gx"><span class="gk">Late</span><div class="gr"><span class="gi">%s</span><p><b>%d</b></p>%s</div></div>`, icon("alert"), late, icon("chev-right"))
	}
	b.WriteString(`</div>`)
	return b.String()
}

// compactHeader is OpenTodo's project and calendar header: one 3rem bar with the name, a muted line, and the quiet tools at the
// right, under a hairline that runs the width of the panel.
func (c *mockCtx) compactHeader(layout string, withCta bool) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="ph cph" data-k="header"><div class="cl">`)
	if layout == layoutBoard {
		b.WriteString(dotOf(s.Name + s.Headline))
	}
	fmt.Fprintf(&b, `<h1>%s</h1>`, esc(s.Headline))
	if layout == layoutBoard {
		done := 0
		for _, it := range s.Items {
			if statusOf(it) == statusDone {
				done++
			}
		}
		if len(s.Items) > 0 && done > 0 {
			fmt.Fprintf(&b, `<span class="pct">%s<span>%d%%</span></span>`, ringSVG(done, len(s.Items)), done*100/len(s.Items))
		}
	}
	if s.Eyebrow != "" {
		fmt.Fprintf(&b, `<p class="eyb">%s</p>`, esc(s.Eyebrow))
	}
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="sub">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(`</div><div class="ph-a ph-t">`)
	if layout == layoutCalendar {
		b.WriteString(c.calendarBar())
	} else {
		b.WriteString(`<span class="vsw" aria-hidden="true">Board` + icon("chev-down") + `</span>`)
	}
	b.WriteString(`<span class="qt" aria-hidden="true">` + icon("more") + icon("help") + `</span>`)
	if withCta && s.Cta != "" {
		fmt.Fprintf(&b, `<button type="button" class="btn">%s</button>`, esc(s.Cta))
	}
	b.WriteString(`</div></header>`)
	return b.String()
}

// calendarBar is the day grid's controls: back, today, forward, and the Day / Week / Month switch.
func (c *mockCtx) calendarBar() string {
	return `<span class="cn" aria-hidden="true">` + icon("chev-left") + `<span>Today</span>` + icon("chev-right") + `</span>` +
		`<span class="cv" aria-hidden="true"><span class="on">Day</span><span>Week</span><span>Month</span></span>`
}

func (c *mockCtx) colTools() string {
	if !c.plannerShell() {
		return ""
	}
	return `<span class="ctl" aria-hidden="true">` + icon("plus") + icon("more") + `</span>`
}

// taskCard is a task on a board: the ring and title, then its date, estimate and labels under it in one muted line.
func (c *mockCtx) taskCard(it rolecontext.MockItem, st, metaText string) string {
	it.Meta = metaText
	t := parseTask(it)
	var b strings.Builder
	fmt.Fprintf(&b, `<li class="card tc row-toggle s-%s">%s%s<div class="cb"><b>%s</b>`, orNone(st), srStatus(st), ringOf(st), esc(it.Title))
	var parts []string
	when := strings.TrimSpace(t.date + " " + t.time)
	if t.time != "" && t.date == "" {
		when = t.time
	}
	if when != "" {
		cls := "dt"
		if t.late {
			cls += " late"
		}
		parts = append(parts, fmt.Sprintf(`<span class="%s">%s<span>%s</span></span>`, cls, icon("calendar"), esc(when)))
	}
	if t.est != "" {
		parts = append(parts, `<span class="es">`+icon("clock")+`<span>`+esc(t.est)+`</span></span>`)
	}
	if t.every != "" {
		parts = append(parts, `<span class="ev">`+icon("repeat")+`<span>`+esc(t.every)+`</span></span>`)
	}
	if len(parts) > 0 {
		b.WriteString(`<div class="mt">` + strings.Join(parts, "") + `</div>`)
	}
	if len(t.labels) > 0 || t.project != "" {
		b.WriteString(`<div class="mt">`)
		if t.project != "" {
			b.WriteString(`<span class="pj">` + dotOf(t.project) + `<span>` + esc(t.project) + `</span></span>`)
		}
		for _, l := range t.labels {
			b.WriteString(chip(l))
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(small(t.note) + `</div></li>`)
	return b.String()
}

// spanText is how long a block lasts: 45m, 1h, 1h 30m.
func spanText(mins int) string {
	h, m := mins/60, mins%60
	switch {
	case h == 0:
		return fmt.Sprintf("%dm", m)
	case m == 0:
		return fmt.Sprintf("%dh", h)
	}
	return fmt.Sprintf("%dh %dm", h, m)
}

// allDay is the strip above a day's grid for what has no time: a dashed well of full-width blocks, as OpenTodo draws it.
func (c *mockCtx) allDay(items []rolecontext.MockItem, loose []int) string {
	var b strings.Builder
	b.WriteString(`<div class="allday" data-k="unscheduled"><span class="al">all day</span><ul>`)
	for _, i := range loose {
		st := statusOf(items[i])
		t := parseTask(items[i])
		fmt.Fprintf(&b, `<li class="slot pl h%d row-toggle s-%s">%s<b>%s</b></li>`, hueOf(cmpStr(t.project, items[i].Title)), orNone(st), srStatus(st), esc(items[i].Title))
	}
	b.WriteString(`</ul></div>`)
	return b.String()
}

// plannerViewsCSS draws the calendar and the board the way OpenTodo does: a compact header under a hairline, blocks tinted
// by their project, columns with a dashed one to add another.
const plannerViewsCSS = `
.cph .ph-t{display:flex;align-items:center;gap:var(--s2);flex:none}
.cph h1{font-size:var(--t-md);font-weight:600;letter-spacing:-.01em;line-height:1.5}
.cph .cl{display:flex;flex:1;flex-wrap:wrap;align-items:center;gap:var(--s1) var(--s3);min-width:0}
.cph .eyb,.cph .sub{margin:0;max-width:none;font-size:var(--t-sm);color:var(--muted)}
.cph .qt{display:flex;color:var(--muted)}
.cph .qt .ic,.cn .ic{box-sizing:content-box;width:1rem;height:1rem;padding:var(--s2);border-radius:var(--r-sm)}
.cn{display:flex;align-items:center;color:var(--muted);font-size:var(--t-sm);font-weight:500}
.cn span{padding:0 var(--s2);color:var(--text)}
.cv{display:flex;gap:2px;padding:2px;border:1px solid var(--line);border-radius:var(--r-sm);background:var(--field);color:var(--muted);font-size:var(--t-xs)}
.cv span{padding:2px var(--s3);border-radius:var(--r-sm)}
.cv .on{background:var(--bg);color:var(--text);font-weight:500;box-shadow:0 0 0 1px var(--line)}
.vsw{display:inline-flex;align-items:center;gap:var(--s1);color:var(--muted);font-size:var(--t-sm)}
.vsw .ic{width:.875rem;height:.875rem}
.pct{display:inline-flex;align-items:center;gap:var(--s1);color:var(--muted);font-size:var(--t-sm)}
.pct .rg{width:1rem;height:1rem}
@media(min-width:48rem){.app[data-nav=side] .ap .cph{margin:calc(-1 * var(--s4)) calc(-1 * var(--s5)) 0;padding:var(--s2) var(--s5);border-bottom:1px solid var(--line)}}
.app[data-planner] .ap .cph{align-items:center;flex-wrap:nowrap;gap:var(--s3);padding-bottom:var(--s2);border-bottom:1px solid var(--line)}
.app[data-planner] .ap .cph h1{margin:0;font-size:var(--t-md);font-weight:600;letter-spacing:-.01em;line-height:1.5}
.app[data-planner] .ap .cph .eyb{font-size:var(--t-sm)}
.app[data-planner] .ap .cph .sub{margin:0;font-size:var(--t-sm)}
.rg{flex:none;width:3.25rem;height:3.25rem}
.rg circle{fill:none;stroke-width:5}
.rg .tr{stroke:var(--line)}
.rg .vl{stroke:var(--primary);stroke-linecap:round}
.app[data-planner] .hrs span{font:500 var(--t-11)/1.4 var(--font);font-variant-numeric:tabular-nums}
.app[data-planner] .day{background-image:repeating-linear-gradient(to bottom,var(--line) 0 1px,transparent 1px var(--hh)),repeating-linear-gradient(to bottom,var(--line2) 0 1px,transparent 1px calc(var(--hh) / 4))}
:root{--line2:transparent}
@supports(color:color-mix(in oklab,red,red)){:root{--line2:color-mix(in oklab,var(--line) 45%,transparent)}}
.slot.pl{padding:2px var(--s2);border-radius:var(--r-7);background:var(--field);box-shadow:inset 3px 0 0 var(--hue,var(--muted));gap:0}
@supports(color:color-mix(in oklab,red,red)){.slot.pl{background:color-mix(in oklab,var(--hue,var(--muted)) 13%,var(--bg))}}
.slot.pl.s-done{opacity:.7}
.slot.pl.short small{display:none}
.slot.pl b{font-size:var(--t-xs);font-weight:500;line-height:1.5}
.slot.pl small{color:var(--text);font-size:var(--t-11);font-weight:500;font-variant-numeric:tabular-nums;line-height:1.4}
.allday{display:grid;grid-template-columns:3.25rem minmax(0,1fr);gap:var(--s2);padding-bottom:var(--s3)}
.allday .al{padding-right:var(--s2);color:var(--muted);font-size:var(--t-xs);text-align:right}
.allday ul{display:flex;flex-direction:column;gap:2px;list-style:none;padding:2px;border:1px dashed var(--line);border-radius:var(--r-sm)}
.allday .slot{position:static;height:auto;min-height:1.5rem;justify-content:center}
.cbar{display:flex;align-items:center;justify-content:space-between;padding:var(--s2) 0}
.cbar .cn,.cbar .cv{font-size:var(--t-sm)}
.app[data-planner] .cols{align-items:stretch}
.app[data-planner] .col h3{justify-content:flex-start;gap:var(--s2)}
.col .ctl{display:flex;margin-left:auto;color:var(--muted)}
.col .ctl .ic{box-sizing:content-box;width:1rem;height:1rem;padding:var(--s2);border-radius:var(--r-sm)}
.ap .col.add{flex:0 1 11rem;display:flex;flex-direction:row;align-items:flex-start;gap:var(--s2);min-height:12rem;padding:var(--s3);border:1px dashed var(--line);background:none;color:var(--muted);font-size:var(--t-sm)}
.tc{display:flex;align-items:flex-start;gap:var(--s2)}
.tc .mk{width:1.25rem;height:1.25rem;margin-top:1px;border:2px solid var(--muted)}
.tc .cb b{font-size:var(--t-13);font-weight:400;line-height:1.5}
.tc .mt{display:flex;flex-wrap:wrap;align-items:center;gap:var(--s1) var(--s2);margin-top:var(--s1);color:var(--muted);font-size:var(--t-xs)}
.tc .dt,.tc .es,.tc .pj,.tc .ev{display:inline-flex;align-items:center;gap:var(--s1)}
.tc .mt .ic{width:.8125rem;height:.8125rem}
.tc .dt.late{color:var(--bad-ink)}
`

var (
	dayNameRe = regexp.MustCompile(`(?i)\b(mon|tue|wed|thu|fri|sat|sun)[a-z]*`)
	dayNumRe  = regexp.MustCompile(`\b(\d{1,2})\b`)
)

// weekStrip is OpenTodo's row of days above the upcoming list: a tile per day the list has tasks on, with a dot for each of up
// to three. It is drawn only when every band is named for a day.
func (c *mockCtx) weekStrip(labels []string, counts []int) string {
	var b strings.Builder
	b.WriteString(`<ol class="wk" data-k="week" aria-label="Days with tasks">`)
	for i, l := range labels {
		var wd, num string
		low := strings.ToLower(strings.TrimSpace(l))
		switch {
		case low == "today" || low == "tomorrow":
			d := c.now
			if low == "tomorrow" {
				d = d.AddDate(0, 0, 1)
			}
			wd, num = d.Weekday().String()[:3], fmt.Sprint(d.Day())
		default:
			m := dayNameRe.FindStringSubmatch(l)
			n := dayNumRe.FindStringSubmatch(l)
			if m == nil || n == nil {
				return ""
			}
			wd, num = capFirst(strings.ToLower(m[1])), n[1]
		}
		fmt.Fprintf(&b, `<li><span class="dw">%s</span><span class="dn">%s</span><span class="dd" aria-label="%d tasks">`, esc(wd), esc(num), counts[i])
		for k := 0; k < min(counts[i], 3); k++ {
			b.WriteString(`<i></i>`)
		}
		b.WriteString(`</span></li>`)
	}
	b.WriteString(`</ol>`)
	return b.String()
}

// plannerWrapCSS lets any word of any length break, so a long name never pushes the page wider than its screen.
const plannerWrapCSS = `
.app[data-shell] :is(h1,h2,h3,b,small,p,span,time,a){overflow-wrap:anywhere}
.app[data-shell] :is(.tt,.cb,.rt,.cl,.col,.band,.set .row,.card){min-width:0}
.app[data-nav=side] .tb nav a .nl,.app[data-nav=side] .tb .brand span{white-space:normal}
`

// plannerForcedCSS keeps every card, tile and state readable in Forced Colors Mode, where shadows and tints are dropped.
const plannerForcedCSS = `
@media(forced-colors:active){
.gc,.wk li,.hb,.pst,.area,.bubble,.ck,.slot.pl,.allday ul,.chip,.cv,.cv .on,.mw,.mw .on,.compose,.tabbar,.fab,.tc{border:1px solid CanvasText}
.mk,.mk.p1,.mk.p2,.mk.p3,.mk.pd{border-color:CanvasText;forced-color-adjust:auto}
.band,.col{border:1px solid CanvasText}
.slot.pl{box-shadow:none}
}
`
