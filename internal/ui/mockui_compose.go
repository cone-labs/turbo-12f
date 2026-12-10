package ui

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func (c *mockCtx) composeScreen() string {
	s := c.scr
	layout := layoutOf(s)
	verb, what, quickAdd := creates(s.Cta)
	fab := quickAdd && c.fab()
	composer := quickAdd && layout == layoutList && !fab || layout == layoutDetail && quickAdd && commentThread(s) || quickAdd && layout == layoutBoard && c.plannerShell() && !fab
	cls := "page ap"
	if layout == layoutForm || layout == layoutSettings {
		cls += " narrow"
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="%s" data-layout="%s">`, cls, layout)
	playToday := layout == layoutList && c.playful() && taskLike(s) && len(s.Items) >= 3
	switch {
	case playToday && c.phone():
		b.WriteString(c.playHeader())
	case c.playful() && c.phone() && (layout == layoutChart || layout == layoutList) && len(s.Items) > 0:
		b.WriteString(c.playTop())
	default:
		if playToday {
			b.WriteString(c.scene())
		}
		b.WriteString(c.pageHeader(layout, !composer && !fab && layout != layoutCart))
	}
	switch layout {
	case layoutForm:
		b.WriteString(c.formBody())
	case layoutDetail:
		b.WriteString(c.detailBody())
	case layoutCalendar:
		b.WriteString(c.calendarBody())
	case layoutBoard:
		if composer {
			b.WriteString(c.composeBar(verb, what))
		}
		b.WriteString(c.boardBody())
	case layoutSettings:
		b.WriteString(c.settingsBody())
	case layoutChart:
		b.WriteString(c.chartBody())
	case layoutCart:
		b.WriteString(c.cartBody())
	default:
		b.WriteString(c.doneSummary())
		if composer {
			b.WriteString(c.composeBar(verb, what))
		}
		b.WriteString(c.listBody())
	}
	b.WriteString(`</div>`)
	return b.String()
}

// composeBar is the quick-add bar above a list or a board: a plus, what it adds, and the screen's one primary button.
func (c *mockCtx) composeBar(verb, what string) string {
	return fmt.Sprintf(`<div class="compose" data-k="compose">%s<span class="in">%s</span>%s<button type="button" class="btn">%s</button></div>`,
		iconPlus, esc(c.composerPlaceholder(verb, what)), c.composerTools(), esc(c.scr.Cta))
}

func taskLike(s rolecontext.MockScreen) bool {
	text := strings.ToLower(s.ID + " " + s.Name + " " + s.Headline + " " + s.Cta)
	return strings.Contains(text, "to-do") || strings.Contains(text, "todo") || hasAny(words(text), "task", "habit", "goal", "checklist", "streak", "chore", "routine", "reminder")
}

func (c *mockCtx) doneSummary() string {
	items := c.scr.Items
	done := 0
	for _, it := range items {
		if statusOf(it) == statusDone {
			done++
		}
	}
	if !taskLike(c.scr) || len(items) < 3 || len(items) > 14 || done == 0 {
		return ""
	}
	if g := c.glance(); g != "" {
		return g
	}
	if c.playful() && c.phone() {
		return ""
	}
	if c.phone() && !c.playful() {
		return fmt.Sprintf(`<div class="prog ring" data-k="progress">%s<div><p><b class="num">%d</b><span class="of">/%d</span></p><small>Done</small></div></div>`, ringSVG(done, len(items)), done, len(items))
	}
	return fmt.Sprintf(`<div class="prog" data-k="progress"><p><b class="num">%d of %d</b> done</p>%s</div>`, done, len(items), tally(quantity{Value: float64(done), Max: float64(len(items)), Ratio: true}, "Done"))
}

// ringSVG is the phone's progress: a ring that fills as the day is done, with the count beside it.
func ringSVG(done, total int) string {
	const circ = 2 * math.Pi * 18
	return fmt.Sprintf(`<svg class="rg" viewBox="0 0 44 44" role="img" aria-label="Done: %d of %d"><circle class="tr" cx="22" cy="22" r="18"/><circle class="vl" cx="22" cy="22" r="18" stroke-dasharray="%.1f %.1f" transform="rotate(-90 22 22)"/></svg>`,
		done, total, circ*float64(done)/float64(total), circ)
}

const (
	iconPlus  = `<svg class="ic" viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3v10M3 8h10" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`
	iconCheck = `<svg viewBox="0 0 12 12" aria-hidden="true"><path d="M2.5 6.5l2.5 2.5 4.5-5.5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/></svg>`
	iconArrow = `<svg class="ic" viewBox="0 0 16 16" aria-hidden="true"><path d="M3 8h10M9 4l4 4-4 4" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>`
	iconChev  = `<svg class="ic" viewBox="0 0 16 16" aria-hidden="true"><path d="M4 6l4 4 4-4" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>`
	iconX     = `<svg viewBox="0 0 12 12" aria-hidden="true"><path d="M3.5 3.5l5 5M8.5 3.5l-5 5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/></svg>`
)

func composerHint(verb, what string) string {
	if what == "" {
		what = verb
	}
	r := []rune(what)
	if len(r) == 0 {
		return "…"
	}
	return strings.ToUpper(string(r[:1])) + string(r[1:]) + "…"
}

func (c *mockCtx) pageHeader(layout string, withCta bool) string {
	if c.idx == 0 && slices.Contains([]string{rolecontext.TemplateDashboard, rolecontext.TemplateMobileApp, rolecontext.TemplateGame}, c.spec.Template) {
		if hero, ok := c.styleHero(heroKeyOf(c.spec.Template)); ok {
			return hero
		}
	}
	if c.plannerShell() && c.device != "mobile" && (layout == layoutCalendar || layout == layoutBoard) {
		return c.compactHeader(layout, withCta)
	}
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="ph" data-k="header"><div>`)
	eyebrow := ""
	if s.Eyebrow != "" {
		eyebrow = fmt.Sprintf(`<p class="eyb">%s</p>`, esc(s.Eyebrow))
	}
	if c.appShell() {
		fmt.Fprintf(&b, `<div class="tt"><h1>%s</h1>%s</div>`, esc(s.Headline), eyebrow)
	} else {
		fmt.Fprintf(&b, `%s<h1>%s</h1>`, eyebrow, esc(s.Headline))
	}
	if s.Tagline != "" && layout != layoutDetail {
		if c.plannerShell() && layout == layoutList {
			fmt.Fprintf(&b, `<p class="sub lede">%s</p>`, lede(s.Tagline))
		} else {
			fmt.Fprintf(&b, `<p class="sub">%s</p>`, ink(s.Tagline))
		}
	}
	b.WriteString(`</div>`)
	b.WriteString(c.headerTools(layout))
	if withCta && s.Cta != "" && layout != layoutForm {
		fmt.Fprintf(&b, `<div class="ph-a"><button type="button" class="btn">%s</button></div>`, esc(s.Cta))
	}
	b.WriteString(`</header>`)
	return b.String()
}

func statusWord(st string) string {
	switch st {
	case statusDone:
		return "Done"
	case statusNow:
		return "Needs you"
	case statusBad:
		return "Needs attention"
	case statusActive:
		return "In progress"
	}
	return ""
}

func orNone(st string) string {
	if st == "" {
		return "none"
	}
	return st
}

func small(t string) string {
	if t == "" {
		return ""
	}
	return `<small>` + esc(t) + `</small>`
}

func smallIf(ok bool, t string) string {
	if !ok {
		return ""
	}
	return small(t)
}

func meta(st, text string) string {
	if text == "" && st != statusDone {
		return ""
	}
	flag := ""
	if st == statusDone {
		flag = `<i class="flag" aria-hidden="true"></i>`
	}
	cls := "meta"
	if numeric(text) {
		cls += " num"
	}
	return `<span class="` + cls + `">` + flag + esc(text) + `</span>`
}

func srStatus(st string) string {
	if w := statusWord(st); w != "" {
		return `<span class="sr">` + w + `. </span>`
	}
	return ""
}

// markFor is what a ring holds: a tick when it is done, a cross when it failed, and nothing while it is open, so state is
// never colour alone.
func markFor(st string) string {
	switch st {
	case statusDone:
		return iconCheck
	case statusBad:
		return iconX
	}
	return ""
}

func listRow(it rolecontext.MockItem, metaText string) string {
	st := statusOf(it)
	return fmt.Sprintf(`<li class="row row-toggle s-%s tk">%s<span class="mk" aria-hidden="true">%s</span><div class="rt"><div class="tt"><b>%s</b>%s</div>%s</div></li>`,
		orNone(st), srStatus(st), markFor(st), esc(it.Title), small(it.Text), meta(st, metaText))
}

func band(label string, n int) string {
	return fmt.Sprintf(`<h2 class="band">%s<span>%s</span><span class="n">%d</span></h2>`, iconChev, esc(label), n)
}

// bandFor is a task list's band: the label and its count, and for what is late a ghost action to move it, as OpenTodo does.
func (c *mockCtx) bandFor(label string, n int) string {
	if c.plannerShell() && hasAny(words(label), "earlier", "overdue", "late", "missed") {
		more := ""
		if hasAny(words(c.scr.ID+" "+c.scr.Name), "today") {
			more = `<span class="ba" aria-hidden="true">Move all to today</span>`
		}
		return fmt.Sprintf(`<h2 class="band">%s<span>%s</span><span class="n">%d</span>%s<span class="ba bg" aria-hidden="true">Reschedule…</span></h2>`, iconChev, esc(label), n, more)
	}
	return band(label, n)
}

// listBody draws a list as bands of rows: by the group each row names in its detail, or, for a to-do list with some of it
// done, what is open and what is done. A plain list stays one run of rows.
func (c *mockCtx) listBody() string {
	items := c.scr.Items
	if len(items) == 0 {
		return ""
	}
	type group struct {
		label string
		rest  bool
		idx   []int
	}
	var gs []group
	if boardShaped(items) {
		heads, members := groups(items)
		for g, h := range heads {
			gs = append(gs, group{label: h, rest: true, idx: members[g]})
		}
	} else if taskLike(c.scr) && !c.playful() {
		var open, done []int
		for i, it := range items {
			if statusOf(it) == statusDone {
				done = append(done, i)
			} else {
				open = append(open, i)
			}
		}
		if len(done) > 0 && len(open) >= 2 {
			gs = []group{{label: c.scr.Name, idx: open}, {label: "Done", idx: done}}
		}
	}
	var b strings.Builder
	if c.playful() && c.plannerList() && gs == nil {
		idx := make([]int, len(items))
		for i := range idx {
			idx[i] = i
		}
		return c.habitList(items, idx, nil)
	}
	if gs == nil && c.plannerList() {
		idx := make([]int, len(items))
		for i := range idx {
			idx[i] = i
		}
		return c.taskList(items, idx, nil, screenCols(items, nil))
	}
	if gs == nil {
		b.WriteString(`<ul class="rows" data-k="list">`)
		for _, it := range items {
			b.WriteString(listRow(it, it.Meta))
		}
		b.WriteString(`</ul>`)
		return b.String()
	}
	if c.phone() && c.plannerList() && len(gs) >= 2 {
		labels := make([]string, len(gs))
		counts := make([]int, len(gs))
		for i, g := range gs {
			labels[i], counts[i] = g.label, len(g.idx)
		}
		b.WriteString(c.weekStrip(labels, counts))
	}
	b.WriteString(`<div class="bands" data-k="bands">`)
	for _, g := range gs {
		if c.plannerList() {
			text := func(i int) string { return items[i].Meta }
			if g.rest {
				text = func(i int) string { _, r := groupOf(items[i]); return r }
			}
			fmt.Fprintf(&b, `<section class="grp">%s%s</section>`, c.bandFor(g.label, len(g.idx)), c.taskList(items, g.idx, text, screenCols(items, text)))
			continue
		}
		fmt.Fprintf(&b, `<section class="grp">%s<ul class="rows" data-k="list">`, band(g.label, len(g.idx)))
		for _, i := range g.idx {
			text := items[i].Meta
			if g.rest {
				_, text = groupOf(items[i])
			}
			b.WriteString(listRow(items[i], text))
		}
		b.WriteString(`</ul></section>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

// card is one box on the board: a ring when the board is of tasks, then its title, its second line and its detail.
func (c *mockCtx) card(it rolecontext.MockItem, st, metaText string) string {
	if c.plannerShell() && taskLike(c.scr) {
		return c.taskCard(it, st, metaText)
	}
	ring := ""
	if taskLike(c.scr) {
		ring = `<span class="mk" aria-hidden="true">` + markFor(st) + `</span>`
	}
	return fmt.Sprintf(`<li class="card row-toggle s-%s">%s%s<div class="cb"><b>%s</b>%s%s</div></li>`, orNone(st), srStatus(st), ring, esc(it.Title), small(it.Text), meta(st, metaText))
}

func (c *mockCtx) boardBody() string {
	items := c.scr.Items
	if matrixShaped(c.scr) {
		return c.matrixBody()
	}
	if len(items) == 0 {
		return ""
	}
	heads, members := groups(items)
	if heads == nil {
		heads, members = []string{c.scr.Name}, [][]int{make([]int, len(items))}
		for i := range items {
			members[0][i] = i
		}
	}
	var b strings.Builder
	b.WriteString(`<div class="cols" data-k="board">`)
	for g, head := range heads {
		fmt.Fprintf(&b, `<section class="col"><h3><span>%s</span><span class="n">%d</span>%s</h3><ul>`, esc(head), len(members[g]), c.colTools())
		for _, i := range members[g] {
			_, rest := groupOf(items[i])
			b.WriteString(c.card(items[i], statusOf(items[i]), rest))
		}
		b.WriteString(`</ul></section>`)
	}
	if c.plannerShell() {
		b.WriteString(`<section class="col add" aria-hidden="true">` + icon("plus") + `<span>Add a section</span></section>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

func (c *mockCtx) matrixBody() string {
	items := c.scr.Items
	var names [4]string
	var in [4][]int
	for i, it := range items {
		h, _ := groupOf(it)
		q := quadrantOf(h)
		if q < 0 {
			q = 0
		}
		if names[q] == "" {
			names[q] = h
		}
		in[q] = append(in[q], i)
	}
	var b strings.Builder
	b.WriteString(`<div class="matrix" data-k="matrix">`)
	for q, def := range quadrants {
		name := cmpStr(names[q], def.Name)
		hot := ""
		if q == 0 {
			hot = " hot"
		}
		fmt.Fprintf(&b, `<section class="q%s"><h3>%s<small>%s</small></h3><ul>`, hot, esc(name), esc(def.Axes))
		for _, i := range in[q] {
			st := statusOf(items[i])
			if st == statusNow {
				st = statusNone
			}
			b.WriteString(c.card(items[i], st, ""))
		}
		b.WriteString(`</ul></section>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

const (
	hourPx    = 48
	slotGap   = 3
	minSlotPx = 22
	maxSpanHr = 14
	dayStart  = 9
	dayEnd    = 17
	roomPx    = 40
)

type placed struct {
	i           int
	sl          slot
	lane, lanes int
}

func clock(m int) string { return fmt.Sprintf("%02d:%02d", m/60%24, m%60) }

func (c *mockCtx) calendarBody() string {
	items := c.scr.Items
	if len(items) == 0 {
		return ""
	}
	var timed []placed
	var loose []int
	for i, it := range items {
		sl, ok := slotOf(it.Meta)
		if !ok {
			loose = append(loose, i)
			continue
		}
		if sl.end == 0 {
			sl.end = min(sl.start+30, 24*60)
		}
		timed = append(timed, placed{i: i, sl: sl})
	}
	if len(timed) < 2 {
		return c.agendaBody()
	}
	sort.SliceStable(timed, func(a, b int) bool { return timed[a].sl.start < timed[b].sl.start })
	first, last := timed[0].sl.start/60, 0
	for _, p := range timed {
		last = max(last, (p.sl.end+59)/60)
	}
	if last-first > maxSpanHr {
		return c.agendaBody()
	}
	first, last = min(first, dayStart), max(last, dayEnd)
	assignLanes(timed)
	var b strings.Builder
	if c.plannerShell() && c.device == "mobile" {
		b.WriteString(`<div class="cbar" aria-hidden="true">` + c.calendarBar() + `</div>`)
	}
	fmt.Fprintf(&b, `<div class="cal" data-k="calendar" style="--hh:%dpx"><div class="hrs" style="height:%dpx" aria-hidden="true">`, hourPx, (last-first)*hourPx)
	for h := first; h <= last; h++ {
		fmt.Fprintf(&b, `<span style="top:%dpx">%02d:00</span>`, (h-first)*hourPx, h%24)
	}
	fmt.Fprintf(&b, `</div><ol class="day" style="height:%dpx">`, (last-first)*hourPx)
	for _, p := range timed {
		it := items[p.i]
		top := float64(p.sl.start-first*60)/60*hourPx + slotGap/2.0
		h := math.Max(float64(p.sl.end-p.sl.start)/60*hourPx-slotGap, minSlotPx)
		st := statusOf(it)
		short := ""
		if h < roomPx {
			short = " short"
		}
		if c.plannerShell() {
			t := parseTask(it)
			fmt.Fprintf(&b, `<li class="slot pl h%d%s row-toggle s-%s" style="top:%.1fpx;height:%.1fpx;left:calc(100%% * %d / %d);width:calc(100%% / %d - %dpx)">%s<b>%s</b><small>%s</small></li>`,
				hueOf(cmpStr(t.project, it.Title)), short, orNone(st), top, h, p.lane, p.lanes, p.lanes, laneGap(p.lanes), srStatus(st), esc(it.Title),
				esc(clock(p.sl.start)+"–"+clock(p.sl.end)+" "+spanText(p.sl.end-p.sl.start)))
			continue
		}
		fmt.Fprintf(&b, `<li class="slot%s row-toggle s-%s" style="top:%.1fpx;height:%.1fpx;left:calc(100%% * %d / %d);width:calc(100%% / %d - %dpx)">%s<div class="sh"><b>%s</b><span class="meta num">%s</span></div>%s</li>`,
			short, orNone(st), top, h, p.lane, p.lanes, p.lanes, laneGap(p.lanes), srStatus(st), esc(it.Title), esc(clock(p.sl.start)+"–"+clock(p.sl.end)), smallIf(h >= roomPx, it.Text))
	}
	if now := c.now.Hour()*60 + c.now.Minute(); hasAny(words(c.scr.ID+" "+c.scr.Name+" "+c.scr.Headline), "today") && now >= first*60 && now <= last*60 {
		fmt.Fprintf(&b, `<li class="now" style="top:%.1fpx" aria-hidden="true"></li>`, float64(now-first*60)/60*hourPx)
	}
	b.WriteString(`</ol></div>`)
	if len(loose) > 0 && c.plannerShell() {
		return c.allDay(items, loose) + b.String()
	}
	if len(loose) > 0 {
		fmt.Fprintf(&b, `<section class="grp">%s<ul class="rows" data-k="unscheduled">`, band("Unscheduled", len(loose)))
		for _, i := range loose {
			it := items[i]
			fmt.Fprintf(&b, `<li class="row row-toggle tk"><span class="mk" aria-hidden="true"></span><div class="rt"><div class="tt"><b>%s</b>%s</div>%s</div></li>`, esc(it.Title), small(it.Text), meta("", it.Meta))
		}
		b.WriteString(`</ul></section>`)
	}
	return b.String()
}

func laneGap(lanes int) int {
	if lanes > 1 {
		return 6
	}
	return 0
}

func assignLanes(ps []placed) {
	var laneEnd []int
	start := 0
	for i := range ps {
		if i > start && ps[i].sl.start >= maxEnd(ps[start:i]) {
			for j := start; j < i; j++ {
				ps[j].lanes = len(laneEnd)
			}
			start, laneEnd = i, nil
		}
		lane := -1
		for l, e := range laneEnd {
			if e <= ps[i].sl.start {
				lane = l
				break
			}
		}
		if lane < 0 {
			lane = len(laneEnd)
			laneEnd = append(laneEnd, 0)
		}
		laneEnd[lane] = ps[i].sl.end
		ps[i].lane = lane
	}
	for j := start; j < len(ps); j++ {
		ps[j].lanes = len(laneEnd)
	}
}

func maxEnd(ps []placed) int {
	m := 0
	for _, p := range ps {
		m = max(m, p.sl.end)
	}
	return m
}

func (c *mockCtx) agendaBody() string {
	var b strings.Builder
	b.WriteString(`<ol class="agenda" data-k="agenda">`)
	for _, it := range c.scr.Items {
		st := statusOf(it)
		fmt.Fprintf(&b, `<li class="row-toggle s-%s">%s<time>%s</time><div class="rt"><b>%s</b>%s</div></li>`, orNone(st), srStatus(st), esc(it.Meta), esc(it.Title), small(it.Text))
	}
	b.WriteString(`</ol>`)
	return b.String()
}

func money(v float64, unit string) string {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if v >= 1000 {
		whole, frac, _ := strings.Cut(s, ".")
		var out []byte
		for i, ch := range []byte(whole) {
			if i > 0 && (len(whole)-i)%3 == 0 {
				out = append(out, ',')
			}
			out = append(out, ch)
		}
		s = string(out)
		if frac != "" {
			s += "." + frac
		}
	}
	if unit == "%" {
		return s + "%"
	}
	return unit + s
}

// bar is a gauge whose fill says where it stands: the project's colour while there is room, a warning from four fifths, settled
// at exactly all of it, and over when it is past.
func bar(pct float64, over bool, label string) string {
	cls := ""
	switch {
	case over || pct > 100:
		cls = ` class="over"`
	case pct == 100:
		cls = ` class="full"`
	case pct >= 80:
		cls = ` class="warn"`
	}
	return fmt.Sprintf(`<div class="bar" role="img" aria-label="%s: %.0f%%"><i%s style="width:%.1f%%"></i></div>`, esc(label), pct, cls, math.Min(pct, 100))
}

func wholeDays(q quantity) bool {
	return q.Ratio && q.Unit == "" && q.Max == math.Trunc(q.Max) && q.Max >= 2 && q.Max <= 14 && q.Value == math.Trunc(q.Value) && q.Value <= q.Max
}

func tally(q quantity, label string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="seg" role="img" aria-label="%s: %.0f of %.0f">`, esc(label), q.Value, q.Max)
	for i := range int(q.Max) {
		if float64(i) < q.Value {
			b.WriteString(`<i class="on"></i>`)
		} else {
			b.WriteString(`<i></i>`)
		}
	}
	b.WriteString(`</div>`)
	return b.String()
}

func (c *mockCtx) chartBody() string {
	items := c.scr.Items
	if c.playful() && habitAreas(items) {
		return c.areasBody()
	}
	t, qs, ok := sumOf(items)
	var b strings.Builder
	b.WriteString(`<div class="fin">`)
	if t.same && t.n >= 2 {
		pct := 0.0
		if t.limit > 0 {
			pct = t.used / t.limit * 100
		}
		b.WriteString(`<div class="sum" data-k="total">`)
		if isMoney(t.unit) {
			word, tone := "left", ""
			if t.used > t.limit {
				word, tone = "over", " bad"
			}
			fmt.Fprintf(&b, `<p class="lf%s"><strong class="num">%s</strong><span>%s</span></p>`, tone, esc(money(math.Abs(t.limit-t.used), t.unit)), word)
		}
		whole := money(t.limit, t.unit)
		if !isMoney(t.unit) && t.word != "" {
			whole += " " + t.word
		}
		fmt.Fprintf(&b, `<b>%s</b><span>of %s in total</span>%s</div>`, esc(money(t.used, t.unit)), esc(whole), bar(pct, t.used > t.limit, "Total"))
	}
	peak := 0.0
	for i, q := range qs {
		if ok[i] && !q.Ratio {
			peak = math.Max(peak, q.Value)
		}
	}
	b.WriteString(`<ul class="rows mtr" data-k="chart">`)
	for i, it := range items {
		q := qs[i]
		if !ok[i] {
			fmt.Fprintf(&b, `<li class="row row-toggle"><div class="rt"><b>%s</b>%s</div></li>`, esc(it.Title), small(it.Text))
			continue
		}
		whole := q.Max
		if !q.Ratio {
			whole = peak
		}
		pct := 0.0
		if whole > 0 {
			pct = q.Value / whole * 100
		}
		gauge := bar(pct, q.Ratio && q.Value > q.Max, it.Title)
		if wholeDays(q) {
			gauge = tally(q, it.Title)
		}
		if q.Ratio && isMoney(q.Unit) {
			text, tone := left(q.Max-q.Value, q.Unit)
			of := "of " + money(q.Max, q.Unit)
			if tail := ratioTail(it.Meta); tail != "" {
				of += " " + tail
			}
			fmt.Fprintf(&b, `<li class="row row-toggle mrow"><div class="rt"><b>%s</b>%s</div>%s<span class="amt num">%s</span><span class="of num">%s</span><span class="pill num %s">%s</span></li>`,
				esc(it.Title), small(it.Text), gauge, esc(money(q.Value, q.Unit)), esc(of), tone, esc(text))
			continue
		}
		fmt.Fprintf(&b, `<li class="row row-toggle grow"><div class="rt"><b>%s</b>%s</div><span class="of num">%s</span>%s</li>`, esc(it.Title), small(it.Text), esc(it.Meta), gauge)
	}
	b.WriteString(`</ul></div>`)
	return b.String()
}

func (c *mockCtx) formBody() string {
	var b strings.Builder
	b.WriteString(`<div class="form" data-k="form">`)
	items := c.scr.Items
	col := 0
	for i, it := range items {
		cls := ""
		switch {
		case tallField(it):
			cls, col = " tall", 0
		case col == 0 && (i == len(items)-1 || tallField(items[i+1])):
			cls = " wide"
		default:
			col = 1 - col
		}
		body, hint := esc(it.Meta), small(it.Text)
		if it.Meta == "" && it.Text != "" {
			body, hint = esc(it.Text), ""
		}
		fmt.Fprintf(&b, `<div class="fld%s"><span class="lbl">%s</span><div class="inp">%s</div>%s</div>`, cls, esc(it.Title), body, hint)
	}
	if c.scr.Cta != "" {
		fmt.Fprintf(&b, `<div class="acts"><button type="button" class="btn lg">%s</button></div>`, esc(c.scr.Cta))
	}
	b.WriteString(`</div>`)
	return b.String()
}

func tallField(it rolecontext.MockItem) bool {
	return hasAny(words(it.Title), "message", "note", "comment", "description", "reflection", "details", "bio", "reason")
}

func (c *mockCtx) detailBody() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<article class="detail" data-k="detail"><div class="main-col">`)
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="prose">%s</p>`, esc(s.Tagline))
	}
	if len(s.Items) == 0 && s.Cta != "" {
		fmt.Fprintf(&b, `<div class="acts"><button type="button" class="btn">%s</button></div>`, esc(s.Cta))
	}
	b.WriteString(`</div>`)
	if len(s.Items) > 0 {
		title := "Related"
		if commentThread(s) {
			title = "Comments"
		}
		fmt.Fprintf(&b, `<section class="thread"><h2>%s</h2><ul class="rows">`, title)
		for _, it := range s.Items {
			initial := "•"
			if r := []rune(strings.TrimSpace(it.Meta)); len(r) > 0 {
				initial = strings.ToUpper(string(r[:1]))
			}
			st := statusOf(it)
			fmt.Fprintf(&b, `<li class="row row-toggle s-%s">%s<span class="av" aria-hidden="true">%s</span><div class="rt"><b>%s</b>%s</div>%s</li>`,
				orNone(st), srStatus(st), esc(initial), esc(it.Title), small(it.Text), meta(st, it.Meta))
		}
		b.WriteString(`</ul>`)
		if _, what, ok := creates(s.Cta); ok && title == "Comments" {
			fmt.Fprintf(&b, `<div class="compose">%s<span class="in">%s</span><button type="button" class="btn">%s</button></div>`, iconPlus, esc(composerHint("", what)), esc(s.Cta))
		} else if s.Cta != "" {
			fmt.Fprintf(&b, `<div class="acts"><button type="button" class="btn">%s</button></div>`, esc(s.Cta))
		}
		b.WriteString(`</section>`)
	}
	b.WriteString(`</article>`)
	return b.String()
}

func commentThread(s rolecontext.MockScreen) bool {
	return len(s.Items) > 0 && hasAny(words(s.Items[0].Title+" "+s.Items[0].Meta), "comment", "reply", "review", "question")
}

func (c *mockCtx) cartBody() string {
	items := c.scr.Items
	var total float64
	unit, same := "", true
	for _, it := range items {
		q, _, ok := priceOf(it)
		if !ok {
			continue
		}
		if unit != "" && q.Unit != unit {
			same = false
		}
		unit, total = q.Unit, total+q.Value
	}
	var b strings.Builder
	b.WriteString(`<div class="cartwrap" data-k="cart"><ul class="rows">`)
	for _, it := range items {
		fmt.Fprintf(&b, `<li class="row row-toggle"><div class="rt"><b>%s</b>%s</div>%s</li>`, esc(it.Title), small(it.Text), priceTag(it, ""))
	}
	b.WriteString(`</ul><aside class="summary">`)
	if same && unit != "" {
		fmt.Fprintf(&b, `<div class="tot"><span class="lbl">Total</span><b class="num">%s</b></div>`, esc(money(total, unit)))
	}
	if cta := c.ctaButton("lg"); cta != "" {
		b.WriteString(cta)
	}
	b.WriteString(`</aside></div>`)
	return b.String()
}

func (c *mockCtx) settingsBody() string {
	var b strings.Builder
	b.WriteString(`<ul class="rows set" data-k="settings">`)
	for _, it := range c.scr.Items {
		ctl := ""
		switch strings.ToLower(strings.TrimSpace(it.Meta)) {
		case "on", "enabled", "yes", "true":
			ctl = `<span class="sw on" role="img" aria-label="On"></span>`
		case "off", "disabled", "no", "false":
			ctl = `<span class="sw" role="img" aria-label="Off"></span>`
		case "":
			ctl = `<span class="val" aria-hidden="true">›</span>`
		default:
			ctl = `<span class="val">` + esc(it.Meta) + ` ›</span>`
		}
		fmt.Fprintf(&b, `<li class="row row-toggle"><div class="rt"><b>%s</b>%s</div>%s</li>`, esc(it.Title), small(it.Text), ctl)
	}
	b.WriteString(`</ul>`)
	return b.String()
}

var numericRe = regexp.MustCompile(`^[\s$€£¥\d.,:/–\-%+]+$`)

func numeric(m string) bool {
	return numericRe.MatchString(m) && strings.ContainsAny(m, "0123456789")
}

// composerPlaceholder is what the quick-add bar says: in a planner it names the thing and for which day, as OpenTodo's
// "Add a task for today..." does. The action's own words stay on its button, so the screen says them once.
func (c *mockCtx) composerPlaceholder(verb, what string) string {
	if !c.plannerShell() {
		return composerHint(verb, what)
	}
	w := words(c.scr.ID + " " + c.scr.Name + " " + c.scr.Headline)
	suffix := ""
	switch {
	case hasAny(w, "today"):
		suffix = " for today"
	case hasAny(w, "upcoming", "tomorrow"):
		suffix = " for tomorrow"
	case layoutOf(c.scr) == layoutBoard && c.scr.Headline != "" && len([]rune(c.scr.Headline)) <= 16:
		suffix = " in " + c.scr.Headline
	}
	what = strings.TrimSpace(what)
	for _, article := range []string{"a ", "an ", "the "} {
		if strings.HasPrefix(strings.ToLower(what), article) {
			what = what[len(article):]
			break
		}
	}
	if what == "" {
		what = strings.ToLower(verb)
	}
	return capFirst(what) + suffix + "…"
}
