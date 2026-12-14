package ui

import (
	"fmt"
	"math"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// pxRow is an item with its number read: how much of the whole it has used, and the state that says where that stands.
type pxRow struct {
	it    rolecontext.MockItem
	q     quantity
	ok    bool
	pct   float64
	state string
}

func pxState(q quantity) (pct float64, state string) {
	if !q.Ratio || q.Max <= 0 {
		return 0, ""
	}
	pct = q.Value / q.Max * 100
	switch {
	case q.Value > q.Max:
		return pct, "over"
	case pct == 100:
		return pct, "full"
	case pct >= 80:
		return pct, "warn"
	}
	return pct, ""
}

func (c *mockCtx) pxRows() []pxRow {
	items := c.scr.Items
	qs, ok := quantities(items)
	rows := make([]pxRow, len(items))
	for i, it := range items {
		rows[i] = pxRow{it: it, q: qs[i], ok: ok[i]}
		if ok[i] {
			rows[i].pct, rows[i].state = pxState(qs[i])
		}
	}
	return rows
}

var pxStatusWords = func() []string {
	var all []string
	for _, l := range [][]string{doneWords, nowWords, badWords, activeWords} {
		all = append(all, l...)
	}
	return all
}()

// A console's own state words, besides the ones every list knows: a build is Ready, a domain Verified, a worker Offline.
var pxExtraStates = []struct {
	tone  string
	words []string
}{
	{"ok", []string{"ready", "verified", "live", "online", "healthy", "connected", "passing", "active", "success", "succeeded"}},
	{"info", []string{"building", "testing", "running", "queued", "review", "deploying", "syncing", "preview"}},
	{"warn", []string{"canceled", "cancelled", "paused", "degraded", "warning", "expiring", "stale"}},
	{"bad", []string{"offline", "down", "crashed", "denied"}},
}

// pxState is statusOf with those words: the tone a row's state wears, or none.
func pxStateOf(it rolecontext.MockItem) string {
	switch statusOf(it) {
	case statusDone:
		return "ok"
	case statusBad:
		return "bad"
	case statusNow:
		return "warn"
	case statusActive:
		return "info"
	}
	head, _, _ := strings.Cut(it.Meta, "·")
	hw := words(head)
	for _, g := range pxExtraStates {
		if hasAny(hw, g.words...) {
			return g.tone
		}
	}
	return ""
}

// pxStatus reads a row's state as a tone, the word that names it and what else its meta says: "Overdue" is its own word,
// "Doing · Sam" names the state first, and a score on a done row stays beside a plain "Done".
func pxStatus(it rolecontext.MockItem) (tone, word, rest string) {
	tone = pxStateOf(it)
	meta := strings.TrimSpace(it.Meta)
	if tone == "" {
		return "", "", meta
	}
	all := pxStatusWords
	for _, g := range pxExtraStates {
		all = append(all[:len(all):len(all)], g.words...)
	}
	head, tail, found := strings.Cut(meta, "·")
	head = strings.TrimSpace(head)
	named := func(s string) bool { return s != "" && hasAny(words(s), all...) }
	switch {
	case found && named(head):
		return tone, head, strings.TrimSpace(tail)
	case named(meta):
		return tone, meta, ""
	}
	word = map[string]string{"ok": "Done", "bad": "Needs attention", "warn": "Needs you", "info": "In progress"}[tone]
	return tone, word, meta
}

func pxPill(tone, text string) string {
	return `<span class="pxp ` + tone + `"><i aria-hidden="true"></i>` + esc(text) + `</span>`
}

// pxMark is how a row's state is worn in a list: a dot and a word when things are fine or moving, a tinted pill when it needs a person
// (Vercel keeps the tint for what needs attention).
func pxMark(tone, text string) string {
	if tone == "warn" || tone == "bad" {
		return pxPill(tone, text)
	}
	return `<span class="pxs ` + tone + `"><i aria-hidden="true"></i>` + esc(text) + `</span>`
}

func pxRing(r pxRow, class string) string {
	const circ = 2 * math.Pi * 8
	pct := math.Min(math.Max(r.pct, 0), 100)
	return fmt.Sprintf(`<svg class="%s" viewBox="0 0 20 20" role="img" aria-label="%s: %.0f%%"><circle class="t" cx="10" cy="10" r="8"/><circle class="v" cx="10" cy="10" r="8" stroke-dasharray="%.1f %.1f" transform="rotate(-90 10 10)"/></svg>`,
		strings.Join(strings.Fields("pxr "+class+" "+r.state), " "), esc(r.it.Title), r.pct, circ*pct/100, circ)
}

// pxAmount writes a number the way the row did: money in full, a bare count compacted from ten thousand, a word after it ("8 GB").
func pxAmount(v float64, unit, tail string) string {
	v = math.Round(v*100) / 100
	s := money(v, unit)
	if unit == "" {
		s = pxCompact(v, "")
		if tail != "" && !pxLimitWord(tail) {
			s += " " + tail
		}
	}
	return s
}

func pxLimitWord(w string) bool {
	switch strings.ToLower(w) {
	case "limit", "target", "budget", "total", "cap", "goal", "planned":
		return true
	}
	return false
}

// pxPair is a row's two numbers as written: "92 GB" and "100 GB" out of "92 / 100 GB", "$682" and "$730" out of "$682 / $730 limit".
func pxPair(r pxRow) (used, limit string) {
	m := ratioRe.FindString(r.it.Meta)
	if m == "" {
		return money(r.q.Value, r.q.Unit), money(r.q.Max, r.q.Unit)
	}
	sep := "/"
	if !strings.Contains(m, "/") {
		sep = "of"
	}
	a, b, _ := strings.Cut(m, sep)
	used, limit = strings.TrimSpace(a), strings.TrimSpace(b)
	if tail := ratioTail(r.it.Meta); tail != "" && !pxLimitWord(strings.Fields(tail)[0]) {
		w := strings.Fields(tail)[0]
		limit += " " + w
		if !strings.ContainsAny(used, "$€£¥%") {
			used += " " + w
		}
	}
	return used, limit
}

// pxTotal says whether a screen's rows add up to one number: they share a unit, and a bare count shares its word ("hours").
func pxTotal(t totals) bool {
	return t.same && t.n >= 2 && t.limit > 0 && (isMoney(t.unit) || t.word != "")
}

func pxLeft(r pxRow) (tone, text string) {
	tail := ratioTail(r.it.Meta)
	diff := math.Round((r.q.Max-r.q.Value)*100) / 100
	switch r.state {
	case "over":
		return "bad", pxAmount(-diff, r.q.Unit, tail) + " over"
	case "full":
		return "ok", pxAmount(0, r.q.Unit, tail) + " left"
	case "warn":
		return "warn", pxAmount(diff, r.q.Unit, tail) + " left"
	}
	return "", pxAmount(diff, r.q.Unit, tail) + " left"
}

func pxCompact(v float64, unit string) string {
	switch {
	case v >= 1e6:
		return money(math.Round(v/1e5)/10, unit) + "M"
	case v >= 1e4:
		return money(math.Round(v/1e3), unit) + "k"
	case v >= 1e3:
		return money(math.Round(v/100)/10, unit) + "k"
	}
	return money(math.Round(v*10)/10, unit)
}

func (c *mockCtx) pxHeader(layout string) string {
	s := c.scr
	var b strings.Builder
	style := c.proStyle()
	b.WriteString(`<header class="px-ph" data-k="header"><div>`)
	chip := ""
	if s.Eyebrow != "" && style == proVercel {
		chip = `<span class="px-chip">` + esc(s.Eyebrow) + `</span>`
	}
	ham := ""
	if style == proNeon {
		ham = `<button type="button" class="px-ham" popovertarget="px-menu" aria-label="Menu">` + pxIcon("rows") + `</button>`
	}
	fmt.Fprintf(&b, `<div class="px-tt">%s<h1>%s</h1>%s</div>`, ham, esc(s.Headline), chip)
	if style == proNeon {
		crumb := ""
		if s.Eyebrow != "" {
			crumb = `<span class="px-chip">` + esc(s.Eyebrow) + `</span>`
		}
		fmt.Fprintf(&b, `<p class="px-bc"><a href="%s" data-screen="%s">%s</a><span aria-hidden="true">/</span><span>%s</span>%s</p>`,
			esc(c.screenURL(c.spec.Screens[0].ID)), esc(c.spec.Screens[0].ID), esc(c.spec.Brand), esc(s.Name), crumb)
	}
	if s.Tagline != "" && layout != layoutDetail {
		fmt.Fprintf(&b, `<p class="sub">%s</p>`, ink(s.Tagline))
	}
	b.WriteString(`</div><div class="px-ph-a">`)
	if style == proNeon && c.pxCtaOnTop(layout) {
		b.WriteString(c.pxCta())
	}
	fmt.Fprintf(&b, `<button type="button" class="px-ib" aria-label="More">%s</button></div></header>`, pxIcon("dots"))
	return b.String()
}

func (c *mockCtx) proMain() string {
	layout := layoutOf(c.scr)
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page px-page" data-layout="%s">`, layout)
	b.WriteString(c.pxHeader(layout))
	switch layout {
	case layoutChart:
		if c.proStyle() == proNeon {
			b.WriteString(c.pxChartNeon())
		} else {
			b.WriteString(c.pxChartVercel())
		}
	case layoutForm:
		fmt.Fprintf(&b, `<section class="px-card px-form">%s</section>`, c.formBody())
	case layoutDetail:
		b.WriteString(c.pxDetail())
	case layoutCalendar:
		fmt.Fprintf(&b, `<section class="px-card px-pad">%s</section>`, c.calendarBody())
	case layoutBoard:
		b.WriteString(c.pxBoard())
	case layoutSettings:
		fmt.Fprintf(&b, `<section class="px-card">%s</section>`, c.settingsBody())
	default:
		b.WriteString(c.pxList())
	}
	b.WriteString(`</div>`)
	return b.String()
}

// pxToolbar is the search row over a Vercel list: a field with its shortcut, a filter, and the grid and list switch.
func (c *mockCtx) pxToolbar() string {
	return fmt.Sprintf(`<div class="px-tool" data-k="toolbar"><div class="px-search">%s<span>Search %s</span><kbd>/</kbd></div><button type="button" class="px-ib" aria-label="Filter">%s</button><div class="px-seg" role="group" aria-label="View"><button type="button" class="on" aria-label="Grid" aria-pressed="true">%s</button><button type="button" aria-label="List" aria-pressed="false">%s</button></div></div>`,
		pxIcon("search"), esc(strings.ToLower(c.scr.Name)), pxIcon("filter"), pxIcon("grid"), pxIcon("rows"))
}

func (c *mockCtx) pxChartTotals() (totals, []quantity, []bool) { return sumOf(c.scr.Items) }

// pxUsage is the card of rings: every row's name and what it has used out of what it may, the way Vercel lists a plan's limits.
func (c *mockCtx) pxUsage(rows []pxRow) string {
	t, _, _ := c.pxChartTotals()
	title := "Usage"
	if pxTotal(t) && isMoney(t.unit) {
		title = "Spending"
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<section class="px-sec"><h2>%s</h2><div class="px-card" data-k="usage"><div class="px-uh"><span>%s%s</span>`, title, pxIcon("cal"), esc(cmpStr(c.scr.Eyebrow, "This period")))
	if pxTotal(t) {
		pct := t.used / t.limit * 100
		tone := ""
		switch {
		case t.used > t.limit:
			tone = "bad"
		case pct >= 80:
			tone = "warn"
		}
		b.WriteString(pxPill(tone, fmt.Sprintf("%.0f%% used", pct)))
	}
	b.WriteString(`</div><ul class="px-ur">`)
	peak := 0.0
	for _, r := range rows {
		if r.ok && !r.q.Ratio {
			peak = math.Max(peak, r.q.Value)
		}
	}
	shown := 0
	for _, r := range rows {
		if shown == 10 {
			break
		}
		shown++
		switch {
		case r.ok && r.q.Ratio:
			used, lim := pxPair(r)
			fmt.Fprintf(&b, `<li>%s<b>%s</b><span class="v num"><em>%s</em> / %s</span></li>`, pxRing(r, ""), esc(r.it.Title), esc(used), esc(lim))
		case r.ok:
			w := 0.0
			if peak > 0 {
				w = r.q.Value / peak * 100
			}
			fmt.Fprintf(&b, `<li class="rk"><i class="rkb" style="width:%.1f%%"></i><b>%s</b><span class="v num"><em>%s</em></span></li>`, w, esc(r.it.Title), esc(strings.TrimSpace(r.it.Meta)))
		default:
			fmt.Fprintf(&b, `<li><b>%s</b></li>`, esc(r.it.Title))
		}
	}
	b.WriteString(`</ul></div></section>`)
	return b.String()
}

// pxAlerts says what needs a look in plain words drawn from the numbers: which row is past its limit, which is close, or that all is well.
func (c *mockCtx) pxAlerts(rows []pxRow) string {
	var over, warn []pxRow
	for _, r := range rows {
		switch r.state {
		case "over":
			over = append(over, r)
		case "warn":
			warn = append(warn, r)
		}
	}
	icon, msg, review := pxIcon("bell"), "Everything is within its limit.", false
	switch {
	case len(over) == 1:
		r := over[0]
		msg, review = fmt.Sprintf("%s is %s past its limit.", r.it.Title, pxAmount(r.q.Value-r.q.Max, r.q.Unit, ratioTail(r.it.Meta))), true
	case len(over) > 1:
		msg, review = fmt.Sprintf("%s and %d more are past their limits.", over[0].it.Title, len(over)-1), true
	case len(warn) >= 1:
		msg, review = fmt.Sprintf("%s is at %.0f%% of its limit.", warn[0].it.Title, warn[0].pct), true
		if len(warn) > 1 {
			msg = fmt.Sprintf("%s and %d more are close to their limits.", warn[0].it.Title, len(warn)-1)
		}
	default:
		icon = pxIcon("check")
	}
	btn := ""
	if review {
		btn = `<button type="button" class="px-btn">Review</button>`
	}
	return fmt.Sprintf(`<section class="px-sec"><h2>Alerts</h2><div class="px-card px-al" data-k="alerts"><span class="px-tile">%s</span><p>%s</p>%s</div></section>`, icon, esc(msg), btn)
}

// pxCards are the breakdown: one card per row after Vercel's project card, an avatar and two lines, a ring at the right, and what is left.
func (c *mockCtx) pxCards(rows []pxRow) string {
	var b strings.Builder
	b.WriteString(`<section class="px-sec"><h2>Breakdown</h2><ul class="px-cards" data-k="chart">`)
	for _, r := range rows {
		initial := "·"
		if t := []rune(strings.TrimSpace(r.it.Title)); len(t) > 0 {
			initial = strings.ToUpper(string(t[:1]))
		}
		ring := ""
		if r.ok && r.q.Ratio {
			ring = pxRing(r, "lg")
		}
		fmt.Fprintf(&b, `<li class="px-c row-toggle"><div class="px-c-h"><span class="px-av" aria-hidden="true">%s</span><div><b>%s</b>%s</div>%s</div>`, esc(initial), esc(r.it.Title), small(r.it.Text), ring)
		switch {
		case r.ok && r.q.Ratio:
			tone, text := pxLeft(r)
			used, lim := pxPair(r)
			fmt.Fprintf(&b, `<p class="px-c-v num"><strong>%s</strong><span>of %s</span></p>%s<div class="px-c-f">%s<span class="num">%.0f%%</span></div>`,
				esc(used), esc(lim), bar(r.pct, r.state == "over", r.it.Title), pxPill(tone, text), r.pct)
		case r.ok:
			fmt.Fprintf(&b, `<p class="px-c-v num"><strong>%s</strong></p>`, esc(strings.TrimSpace(r.it.Meta)))
		default:
			tone, word, rest := pxStatus(r.it)
			if word != "" {
				fmt.Fprintf(&b, `<div class="px-c-f">%s<span>%s</span></div>`, pxPill(tone, word), esc(rest))
			} else if rest != "" {
				fmt.Fprintf(&b, `<p class="px-c-v"><span>%s</span></p>`, esc(rest))
			}
		}
		b.WriteString(`</li>`)
	}
	b.WriteString(`</ul></section>`)
	return b.String()
}

type pxKPI struct{ label, value, pill, tone string }

// pxKPIs are the three measures over the chart, each a label, a number and one pill, split by hairlines like Vercel's analytics tabs.
func (c *mockCtx) pxKPIs(rows []pxRow) []pxKPI {
	t, _, _ := c.pxChartTotals()
	over, warn := 0, 0
	for _, r := range rows {
		switch r.state {
		case "over":
			over++
		case "warn", "full":
			warn++
		}
	}
	var out []pxKPI
	if pxTotal(t) {
		pct := t.used / t.limit * 100
		unit := func(v float64) string { return pxAmount(v, t.unit, t.word) }
		tone := ""
		if t.used > t.limit {
			tone = "bad"
		} else if pct >= 80 {
			tone = "warn"
		}
		label, rest, rtone := "Left", unit(math.Abs(t.limit-t.used)), "ok"
		if t.used > t.limit {
			label, rtone = "Over", "bad"
		}
		out = append(out, pxKPI{"Used", unit(t.used), fmt.Sprintf("%.0f%%", pct), tone}, pxKPI{label, rest, "of " + pxAmount(t.limit, t.unit, ""), rtone})
		third := pxKPI{"Rows past limit", fmt.Sprint(over), "", ""}
		switch {
		case over > 0:
			third.tone, third.pill = "bad", "over"
		case warn > 0:
			third.label, third.value, third.tone, third.pill = "Close to limit", fmt.Sprint(warn), "warn", "watch"
		default:
			third.tone, third.pill = "ok", "none"
		}
		return append(out, third)
	}
	ratios := 0
	for _, r := range rows {
		if r.ok && r.q.Ratio {
			ratios++
		}
	}
	if ratios >= 2 {
		close, past := pxKPI{"Close to limit", fmt.Sprint(warn), "", ""}, pxKPI{"Past limit", fmt.Sprint(over), "", ""}
		if warn > 0 {
			close.pill, close.tone = "watch", "warn"
		}
		if over > 0 {
			past.pill, past.tone = "over", "bad"
		}
		return []pxKPI{{"Within limit", fmt.Sprint(ratios - over - warn), "", ""}, close, past}
	}
	hi, lo, n := math.Inf(-1), math.Inf(1), 0
	var hiName string
	for _, r := range rows {
		if !r.ok {
			continue
		}
		n++
		if r.q.Value > hi {
			hi, hiName = r.q.Value, r.it.Title
		}
		lo = math.Min(lo, r.q.Value)
	}
	if n == 0 {
		return nil
	}
	return []pxKPI{{"Highest", pxCompact(hi, ""), hiName, ""}, {"Lowest", pxCompact(lo, ""), "", ""}, {"Rows", fmt.Sprint(n), "", ""}}
}

// pxChart draws the rows as an area over the grid: one slot per row, its own x label, and a dashed limit where the rows have one. Rows that
// share a unit are drawn in it; rows in different units are drawn as a share of their own limit, so one scale never mixes hours with bytes.
func (c *mockCtx) pxChart(rows []pxRow, id string) string {
	var pts []pxRow
	for _, r := range rows {
		if r.ok {
			pts = append(pts, r)
		}
	}
	n := len(pts)
	if n < 2 {
		return ""
	}
	unit, tail := pts[0].q.Unit, ratioTail(pts[0].it.Meta)
	ratio, share := true, false
	for _, r := range pts {
		if !r.q.Ratio {
			ratio = false
		}
		if r.q.Unit != unit || ratioTail(r.it.Meta) != tail {
			share = true
		}
	}
	if share && !ratio {
		return ""
	}
	val := func(r pxRow) float64 { return r.q.Value }
	capOf := func(r pxRow) float64 { return r.q.Max }
	if share {
		val = func(r pxRow) float64 { return r.pct }
		capOf = func(pxRow) float64 { return 100 }
		unit = "%"
	}
	hi := 0.0
	for _, r := range pts {
		hi = math.Max(hi, math.Max(val(r), capOf(r)))
	}
	step := pxNiceStep(hi / 4)
	ticks := int(math.Ceil(hi/step - 1e-9))
	ticks = max(ticks, 2)
	top := step * float64(ticks)
	xs := func(i int) float64 { return (float64(i) + .5) / float64(n) * 100 }
	ys := func(v float64) float64 { return 100 - math.Min(v, top)/top*100 }
	var line, lim strings.Builder
	for i, r := range pts {
		cmd := "L"
		if i == 0 {
			cmd = "M"
		}
		fmt.Fprintf(&line, "%s%.2f,%.2f ", cmd, xs(i), ys(val(r)))
		if ratio {
			fmt.Fprintf(&lim, "%s%.2f,%.2f ", cmd, xs(i), ys(capOf(r)))
		}
	}
	area := fmt.Sprintf("%sL%.2f,100 L%.2f,100Z", line.String(), xs(n-1), xs(0))
	var b strings.Builder
	b.WriteString(`<div class="px-ch" data-k="graph"><div class="px-yl" aria-hidden="true">`)
	for k := 0; k <= ticks; k++ {
		v := pxCompact(step*float64(k), unitFor(unit, ratio))
		if unit == "%" {
			v += "%"
		}
		fmt.Fprintf(&b, `<span style="top:%.2f%%">%s</span>`, 100-float64(k)*100/float64(ticks), esc(v))
	}
	label := "Used by row"
	switch {
	case share:
		label = "Share of each limit used, by row"
	case ratio:
		label = "Used and limit by row"
	}
	fmt.Fprintf(&b, `</div><div class="px-plot" role="img" aria-label="%s"><svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true"><defs><linearGradient id="%s" x1="0" y1="0" x2="0" y2="1"><stop offset="0" class="s0"/><stop offset="1" class="s1"/></linearGradient></defs>`, esc(label), id)
	for k := 0; k <= ticks; k++ {
		y := float64(k) * 100 / float64(ticks)
		fmt.Fprintf(&b, `<line class="g" x1="0" x2="100" y1="%.2f" y2="%.2f"/>`, y, y)
	}
	fmt.Fprintf(&b, `<path class="a" d="%s" fill="url(#%s)"/>`, area, id)
	if ratio {
		fmt.Fprintf(&b, `<path class="lim" d="%s"/>`, strings.TrimSpace(lim.String()))
	}
	fmt.Fprintf(&b, `<path class="ln" d="%s"/></svg>`, strings.TrimSpace(line.String()))
	for i, r := range pts {
		cls := ""
		if r.state == "over" {
			cls = ` class="bad"`
		}
		fmt.Fprintf(&b, `<i%s style="left:%.2f%%;top:%.2f%%"></i>`, cls, xs(i), ys(val(r)))
	}
	b.WriteString(`</div><div class="px-xl" aria-hidden="true">`)
	keep := (n + 2) / 3
	for i, r := range pts {
		cls := ""
		if i%keep == 0 {
			cls = ` class="k"`
		}
		fmt.Fprintf(&b, `<span%s>%s</span>`, cls, esc(r.it.Title))
	}
	b.WriteString(`</div></div>`)
	legend := `<span class="u">Used</span>`
	if ratio {
		legend += `<span class="l">Limit</span>`
	}
	fmt.Fprintf(&b, `<p class="px-lg">%s</p>`, legend)
	return b.String()
}

func unitFor(unit string, ratio bool) string {
	if ratio && isMoney(unit) {
		return unit
	}
	return ""
}

func pxNiceStep(raw float64) float64 {
	if raw <= 0 {
		return 1
	}
	exp := math.Pow(10, math.Floor(math.Log10(raw)))
	for _, m := range []float64{1, 2, 2.5, 5, 10} {
		if raw <= m*exp {
			return m * exp
		}
	}
	return 10 * exp
}

func (c *mockCtx) pxAnalytics(rows []pxRow) string {
	graph := c.pxChart(rows, "pxg")
	kpis := c.pxKPIs(rows)
	if graph == "" && len(kpis) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<section class="px-sec"><h2>Overview</h2><div class="px-card px-an" data-k="overview">`)
	if len(kpis) > 0 {
		b.WriteString(`<div class="px-kpi">`)
		for _, k := range kpis {
			pill := ""
			if k.pill != "" {
				pill = pxPill(k.tone, k.pill)
			}
			fmt.Fprintf(&b, `<div><span class="lbl">%s</span><p><strong class="num">%s</strong>%s</p></div>`, esc(k.label), esc(k.value), pill)
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(graph + `</div></section>`)
	return b.String()
}

// pxRecent is the activity list under Vercel's home: the rows of the other screens that have a state, newest screen first, each with its status pill.
func (c *mockCtx) pxRecent() string {
	var b strings.Builder
	n := 0
	for i, s := range c.spec.Screens {
		if i == c.idx || layoutOf(s) == layoutSettings || layoutOf(s) == layoutForm {
			continue
		}
		for _, it := range s.Items {
			tone, word, _ := pxStatus(it)
			if word == "" || n == 5 {
				continue
			}
			if n == 0 {
				b.WriteString(`<section class="px-sec"><h2>Recent activity</h2><ul class="px-card px-act" data-k="activity">`)
			}
			n++
			fmt.Fprintf(&b, `<li><span class="px-tile">%s</span><div><b>%s</b><small>%s</small></div>%s</li>`,
				strings.Replace(tabIcon(layoutOf(s)), "<svg ", `<svg class="ni" `, 1), esc(it.Title), esc(s.Name), pxMark(tone, word))
		}
	}
	if n == 0 {
		return ""
	}
	b.WriteString(`</ul></section>`)
	return b.String()
}

func (c *mockCtx) pxChartVercel() string {
	rows := c.pxRows()
	var b strings.Builder
	b.WriteString(c.pxToolbar())
	b.WriteString(`<div class="px-home"><div class="px-lc">`)
	b.WriteString(c.pxUsage(rows))
	b.WriteString(c.pxAlerts(rows))
	b.WriteString(`</div>`)
	b.WriteString(c.pxCards(rows))
	b.WriteString(`</div>`)
	b.WriteString(c.pxAnalytics(rows))
	b.WriteString(c.pxRecent())
	return b.String()
}

// pxTable is a row table in the console's style: a header row, names in 500, a pill for state and the item's detail in muted text.
func (c *mockCtx) pxList() string {
	items := c.scr.Items
	var b strings.Builder
	if c.proStyle() == proVercel {
		fmt.Fprintf(&b, `<div class="px-chips" data-k="filters"><span class="px-fc on">%s<span>Add Filter</span></span><span class="px-fc"><span>Status</span><b>All</b></span></div>`, pxIcon("filter"))
	}
	if len(items) == 0 {
		return b.String()
	}
	hasStatus, hasMeta := false, false
	for _, it := range items {
		_, word, rest := pxStatus(it)
		hasStatus = hasStatus || word != ""
		hasMeta = hasMeta || rest != ""
	}
	b.WriteString(`<div class="px-tw" data-k="list"><table class="px-tbl"><thead><tr><th scope="col">Name</th>`)
	if hasStatus {
		b.WriteString(`<th scope="col">Status</th>`)
	}
	if hasMeta {
		b.WriteString(`<th scope="col">Details</th>`)
	}
	b.WriteString(`</tr></thead><tbody>`)
	for _, it := range items {
		tone, word, rest := pxStatus(it)
		fmt.Fprintf(&b, `<tr class="row-toggle"><td class="nm"><b>%s</b>%s</td>`, esc(it.Title), small(it.Text))
		if hasStatus {
			cell := ""
			if word != "" {
				cell = pxMark(tone, word)
			}
			fmt.Fprintf(&b, `<td class="st" data-l="Status">%s</td>`, cell)
		}
		if hasMeta {
			cls := ""
			if numeric(rest) {
				cls = ` class="num"`
			}
			fmt.Fprintf(&b, `<td data-l="Details"%s>%s</td>`, cls, esc(rest))
		}
		b.WriteString(`</tr>`)
	}
	b.WriteString(`</tbody></table></div>`)
	return b.String()
}

func (c *mockCtx) pxBoard() string {
	items := c.scr.Items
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
	b.WriteString(`<div class="px-cols" data-k="board">`)
	for g, head := range heads {
		fmt.Fprintf(&b, `<section class="px-col"><h3><span>%s</span><span class="n num">%d</span></h3><ul>`, esc(head), len(members[g]))
		for _, i := range members[g] {
			it := items[i]
			_, rest := groupOf(it)
			it.Meta = rest
			tone, word, more := pxStatus(it)
			foot := ""
			switch {
			case word != "":
				foot = pxPill(tone, word) + small(more)
			case more != "":
				foot = small(more)
			}
			if foot != "" {
				foot = `<div class="px-c-f">` + foot + `</div>`
			}
			fmt.Fprintf(&b, `<li class="px-c row-toggle"><div><b>%s</b>%s</div>%s</li>`, esc(it.Title), small(it.Text), foot)
		}
		b.WriteString(`</ul></section>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

// pxChartNeon is Neon's overview: the summary card and a table of the rows on the left, a chart card under them, and the rail of key and value groups at the right.
func (c *mockCtx) pxChartNeon() string {
	rows := c.pxRows()
	t, _, _ := c.pxChartTotals()
	var b strings.Builder
	b.WriteString(`<div class="px-two"><div class="px-mc">`)
	b.WriteString(c.pxInfoCard(rows, t))
	b.WriteString(c.pxCatTable(rows))
	if g := c.pxChart(rows, "pxn"); g != "" {
		fmt.Fprintf(&b, `<section class="px-card"><h2 class="px-ct">Used by row</h2>%s</section>`, g)
	}
	b.WriteString(`</div>`)
	b.WriteString(c.pxRail(rows, t))
	b.WriteString(`</div>`)
	return b.String()
}

func pxVerdict(rows []pxRow) (tone, word string) {
	tone, word = "ok", "On track"
	for _, r := range rows {
		switch {
		case r.state == "over":
			return "bad", "Over limit"
		case r.state == "warn":
			tone, word = "warn", "Near limit"
		}
	}
	return tone, word
}

func (c *mockCtx) pxInfoCard(rows []pxRow, t totals) string {
	tone, word := pxVerdict(rows)
	close := 0
	for _, r := range rows {
		if r.state == "warn" || r.state == "over" {
			close++
		}
	}
	sum := fmt.Sprintf("%d rows are tracked and %d are at or past four fifths of their limit.", len(rows), close)
	if pxTotal(t) {
		sum = fmt.Sprintf("%s of %s used across %d rows.", pxAmount(t.used, t.unit, t.word), pxAmount(t.limit, t.unit, t.word), t.n)
	}
	gauge := ""
	if pxTotal(t) {
		gauge = bar(t.used/t.limit*100, t.used > t.limit, "Total")
	}
	return fmt.Sprintf(`<section class="px-card px-info" data-k="total"><div class="px-ih"><i class="px-av" aria-hidden="true">%s</i><h2>%s</h2>%s</div><p>%s</p>%s</section>`,
		esc(c.brandInitial()), esc(c.scr.Name), pxPill(tone, word), esc(sum), gauge)
}

func (c *mockCtx) pxCatTable(rows []pxRow) string {
	var b strings.Builder
	b.WriteString(`<div class="px-tw" data-k="list"><table class="px-tbl"><thead><tr><th scope="col">Name</th><th scope="col">Used</th><th scope="col">Limit</th><th scope="col">Remaining</th></tr></thead><tbody>`)
	for _, r := range rows {
		initial := "·"
		if t := []rune(strings.TrimSpace(r.it.Title)); len(t) > 0 {
			initial = strings.ToUpper(string(t[:1]))
		}
		fmt.Fprintf(&b, `<tr class="row-toggle"><td class="nm"><div class="nmw"><span class="px-tile" aria-hidden="true">%s</span><div><b>%s</b>%s</div></div></td>`, esc(initial), esc(r.it.Title), small(r.it.Text))
		if r.ok && r.q.Ratio {
			tone, text := pxLeft(r)
			used, lim := pxPair(r)
			fmt.Fprintf(&b, `<td class="num" data-l="Used">%s</td><td class="num" data-l="Limit">%s</td><td data-l="Remaining">%s%s</td>`,
				esc(used), esc(lim), pxPill(tone, text), bar(r.pct, r.state == "over", r.it.Title))
		} else {
			fmt.Fprintf(&b, `<td class="num" data-l="Used">%s</td><td data-l="Limit">–</td><td data-l="Remaining">–</td>`, esc(strings.TrimSpace(r.it.Meta)))
		}
		b.WriteString(`</tr>`)
	}
	b.WriteString(`</tbody></table></div>`)
	return b.String()
}

func (c *mockCtx) pxRail(rows []pxRow, t totals) string {
	over, warn, ok := 0, 0, 0
	for _, r := range rows {
		switch r.state {
		case "over":
			over++
		case "warn", "full":
			warn++
		default:
			ok++
		}
	}
	kv := func(k, v string) string { return `<div><dt>` + esc(k) + `</dt><dd>` + esc(v) + `</dd></div>` }
	var sum strings.Builder
	if pxTotal(t) {
		sum.WriteString(kv("Used", pxAmount(t.used, t.unit, t.word)))
		sum.WriteString(kv("Limit", pxAmount(t.limit, t.unit, t.word)))
		label, v := "Left", t.limit-t.used
		if v < 0 {
			label, v = "Over", -v
		}
		sum.WriteString(kv(label, pxAmount(v, t.unit, t.word)))
	}
	sum.WriteString(kv("Rows", fmt.Sprint(len(rows))))
	hi, lo := -1, -1
	for i, r := range rows {
		if !r.ok || !r.q.Ratio {
			continue
		}
		if hi < 0 || r.pct > rows[hi].pct {
			hi = i
		}
		if lo < 0 || r.pct < rows[lo].pct {
			lo = i
		}
	}
	if hi >= 0 && hi != lo {
		sum.WriteString(kv("Most used", fmt.Sprintf("%s, %.0f%%", rows[hi].it.Title, rows[hi].pct)))
		sum.WriteString(kv("Least used", fmt.Sprintf("%s, %.0f%%", rows[lo].it.Title, rows[lo].pct)))
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<aside class="px-rail" data-k="rail"><section><h3>Summary</h3><dl>%s</dl></section><section><h3>Status</h3><dl>%s%s%s</dl></section>`, sum.String(), kv("Past limit", fmt.Sprint(over)), kv("Close to limit", fmt.Sprint(warn)), kv("Within limit", fmt.Sprint(ok)))
	if c.scr.Eyebrow != "" {
		fmt.Fprintf(&b, `<section><h3>Period</h3><dl>%s</dl></section>`, kv("Showing", c.scr.Eyebrow))
	}
	b.WriteString(`</aside>`)
	return b.String()
}

// pxDetail is a record page: the sentence and the rows that belong to it in the main column, and a rail of key and value pairs beside them,
// the way Vercel's project page and Neon's branch page lay out one object.
func (c *mockCtx) pxDetail() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<div class="px-two" data-k="detail"><div class="px-mc">`)
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<section class="px-card px-info"><div class="px-ih"><i class="px-av" aria-hidden="true">%s</i><h2>%s</h2></div><p class="px-lede">%s</p></section>`, esc(c.brandInitial()), esc(cmpStr(s.Eyebrow, s.Name)), esc(s.Tagline))
	}
	comments := commentThread(s)
	if len(s.Items) > 0 {
		title := "Related"
		if comments {
			title = "Comments"
		}
		fmt.Fprintf(&b, `<section class="px-sec"><h2>%s</h2><ul class="px-card px-act">`, title)
		for _, it := range s.Items {
			tone, word, rest := pxStatus(it)
			lead := "·"
			if r := []rune(strings.TrimSpace(it.Meta)); len(r) > 0 && comments {
				lead = strings.ToUpper(string(r[:1]))
			} else if r := []rune(strings.TrimSpace(it.Title)); len(r) > 0 {
				lead = strings.ToUpper(string(r[:1]))
			}
			tail := ""
			switch {
			case word != "":
				tail = pxMark(tone, word)
				if rest != "" {
					tail += `<span class="px-mt">` + esc(rest) + `</span>`
				}
			case rest != "":
				tail = `<span class="px-mt">` + esc(rest) + `</span>`
			}
			fmt.Fprintf(&b, `<li class="row-toggle"><span class="px-tile" aria-hidden="true">%s</span><div><b>%s</b>%s</div><div class="px-tl">%s</div></li>`, esc(lead), esc(it.Title), small(it.Text), tail)
		}
		b.WriteString(`</ul></section>`)
	}
	if _, what, ok := creates(s.Cta); ok && comments {
		fmt.Fprintf(&b, `<div class="compose" data-k="compose">%s<span class="in">%s</span><button type="button" class="btn">%s</button></div>`, iconPlus, esc(composerHint("", what)), esc(s.Cta))
	} else if s.Cta != "" {
		fmt.Fprintf(&b, `<div class="acts"><button type="button" class="btn">%s</button></div>`, esc(s.Cta))
	}
	b.WriteString(`</div><aside class="px-rail" data-k="rail"><section><h3>Details</h3><dl>`)
	kv := func(k, v string) { fmt.Fprintf(&b, `<div><dt>%s</dt><dd>%s</dd></div>`, esc(k), esc(v)) }
	kv("Screen", s.Name)
	if s.Eyebrow != "" {
		kv("Context", s.Eyebrow)
	}
	if len(s.Items) > 0 {
		label := "Related"
		if comments {
			label = "Comments"
		}
		kv(label, fmt.Sprint(len(s.Items)))
	}
	b.WriteString(`</dl></section></aside></div>`)
	return b.String()
}
