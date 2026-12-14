package ui

import (
	"math"
	"regexp"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

var inkRe = regexp.MustCompile(`[$€£¥]?\d[\d,.:]*\d%?|[$€£¥]?\d%?`)

// ink escapes a sentence and sets the numbers in it in ink: the figure that matters reads first.
func ink(s string) string {
	var b strings.Builder
	last := 0
	for _, m := range inkRe.FindAllStringIndex(s, -1) {
		b.WriteString(esc(s[last:m[0]]))
		b.WriteString("<b>" + esc(s[m[0]:m[1]]) + "</b>")
		last = m[1]
	}
	b.WriteString(esc(s[last:]))
	return b.String()
}

// totals sums the ratio rows of a screen: what is used, what is allowed, how many rows, whether they share a unit and the
// word they all end on ("hours").
type totals struct {
	used, limit float64
	unit, word  string
	n           int
	same        bool
}

// ratioTail is what a ratio says after its numbers: "limit" in "$1,120 / $1,500 limit".
func ratioTail(meta string) string {
	return strings.TrimSpace(strings.TrimPrefix(meta, ratioRe.FindString(meta)))
}

func sumOf(items []rolecontext.MockItem) (t totals, qs []quantity, ok []bool) {
	qs, ok = quantities(items)
	t.same = true
	for i, q := range qs {
		if !ok[i] || !q.Ratio || q.Unit == "%" {
			continue
		}
		if t.n > 0 && (q.Unit != t.unit || ratioTail(items[i].Meta) != t.word) {
			t.same = t.same && q.Unit == t.unit
			t.word = ""
		} else if t.n == 0 {
			t.word = ratioTail(items[i].Meta)
		}
		t.unit, t.used, t.limit, t.n = q.Unit, t.used+q.Value, t.limit+q.Max, t.n+1
	}
	return t, qs, ok
}

func isMoney(unit string) bool { return strings.ContainsAny(unit, "$€£¥") && unit != "" }

// left says how much of the whole is still there, or how far over it is, in the words a budget uses.
func left(remaining float64, unit string) (text, tone string) {
	switch {
	case remaining < 0:
		return "-" + money(math.Abs(remaining), unit) + " over", "bad"
	case remaining == 0:
		return money(0, unit), "zero"
	}
	return money(remaining, unit) + " left", "ok"
}

const appCSS = `
:root{--p-t:var(--p-soft);--ok-t:var(--field);--bad-t:var(--field)}
@supports(color:color-mix(in oklab,red,red)){:root{--p-t:color-mix(in oklab,var(--primary) 14%,var(--bg));--ok-t:color-mix(in oklab,var(--ok) 18%,var(--bg));--bad-t:color-mix(in oklab,var(--bad) 18%,var(--bg))}}
html{scroll-padding-top:var(--s8)}
.page.ap{gap:var(--s4)}
.ph-a{flex:none}
.ap .sub b{color:var(--text);font-weight:600}
.ap .compose{min-height:3.25rem;padding:var(--s2) var(--s3);border:1px solid var(--line);border-radius:var(--r-sm);background:var(--field)}
.ap .compose .ic{color:var(--primary)}
.ap .compose .btn{height:2rem}
.ap .prog{display:flex;flex-direction:column;gap:var(--s1)}
.ap .prog .seg{margin-top:var(--s1)}
.bands{display:flex;flex-direction:column;gap:var(--s3)}
.grp>.rows{margin-top:var(--s1)}
.band{display:flex;align-items:center;gap:var(--s2);min-height:2rem;padding:0 var(--s2);border-radius:var(--r-sm);background:var(--field);font-size:var(--t-xs);font-weight:500;line-height:1.3}
.band .ic{width:.75rem;height:.75rem;color:var(--muted)}
.band .n{margin:0;padding:0 var(--s2);border-radius:999px;background:var(--bg);color:var(--muted);font-weight:500}
.ap .rows{border-top:0}
.ap .row{gap:var(--s3);padding:var(--s2);border-bottom:1px solid var(--line)}
.ap .row:last-child{border-bottom:0}
.ap .rows .row:hover{background:var(--field)}
.ap .rt b{font-size:var(--t-sm);font-weight:400;line-height:1.45}
.ap .rt small{margin-top:0;font-size:var(--t-xs);line-height:1.5}
.ap .meta{margin-top:2px;font-size:var(--t-xs);line-height:1.45}
.ap .tk{display:grid;grid-template-columns:auto minmax(0,1fr) auto;gap:0 var(--s3);align-items:start}
.ap .tk .mk{grid-column:1}
.ap .tk .rt{display:contents}
.ap .tk .tt{grid-column:2;min-width:0}
.ap .tk .meta{grid-column:3;max-width:none}
.ap .mk{width:1.25rem;height:1.25rem;margin-top:0;border-width:2px}
.ap .s-bad .mk{background:var(--bad-t)}
.ap .s-now .mk{background:var(--p-t)}
.ap .row.s-now::before,.ap .row.s-bad::before{left:calc(-1 * var(--s1))}
.ap .rows .row:is(.s-now,.s-bad)~.row:is(.s-now,.s-bad)::before{display:none}
.mtr .bar{height:3px;margin-top:0;border-radius:999px}
.mtr .bar i,.sum .bar i{border-radius:999px;background:var(--primary)}
.bar i.warn{background:var(--warn)}
.bar i.full{background:var(--ok)}
.bar i.over{background:var(--bad)}
.ap .mrow{display:grid;grid-template-columns:minmax(0,1fr) 5rem 8rem 7.5rem;grid-template-areas:"nm amt of pill" "br amt of pill";align-items:center;column-gap:var(--s3);row-gap:var(--s1);padding:var(--s2)}
.ap .mrow .rt{grid-area:nm;min-width:0}
.ap .mrow>.bar,.ap .mrow>.seg{grid-area:br;margin:0}
.ap .mrow .amt{grid-area:amt;justify-self:end;font-size:var(--t-sm);font-weight:500}
.ap .mrow .of{grid-area:of;justify-self:end;color:var(--muted);font-size:var(--t-sm)}
.ap .mrow .num,.ap .lf .num{font-family:var(--font)}
.ap .mrow .pill{grid-area:pill;justify-self:end}
.ap .grow{display:grid;grid-template-columns:minmax(0,1fr) auto;grid-template-areas:"nm of" "br br";align-items:baseline;column-gap:var(--s4);row-gap:var(--s2);padding:var(--s3) var(--s2)}
.ap .grow .rt{grid-area:nm;min-width:0}
.ap .grow .of{grid-area:of;color:var(--muted);font-size:var(--t-sm);font-variant-numeric:tabular-nums}
.ap .grow>.bar,.ap .grow>.seg{grid-area:br;margin:0}
.pill{display:inline-flex;align-items:center;padding:2px var(--s3);border-radius:999px;background:var(--field);color:var(--text);font-size:var(--t-sm);font-weight:500;white-space:nowrap;font-variant-numeric:tabular-nums}
.pill.ok{background:var(--ok-t)}
.pill.bad{background:var(--bad-t)}
.ap .sum{flex-direction:row;align-items:baseline;gap:var(--s2) var(--s3);padding:var(--s4);border:1px solid var(--line);border-radius:var(--r);background:var(--bg)}
.ap .sum b{font-family:var(--font);font-size:var(--t-md);letter-spacing:normal}
.ap .sum span{font-size:var(--t-sm)}
.ap .sum .bar{height:var(--s3);margin-top:var(--s2);border-radius:999px}
.sum .lf{display:flex;flex:1 0 100%;flex-direction:column;align-items:center;padding:var(--s3) var(--s4);border-radius:var(--r);background:var(--ok-t);text-align:center}
.sum .lf.bad{background:var(--bad-t)}
.sum .lf strong{color:var(--text);font-size:var(--t-lg);font-weight:600;font-variant-numeric:tabular-nums}
.sum .lf span{color:var(--text);font-size:var(--t-xs)}
.ap .fin{gap:var(--s4)}
@container (min-width:56rem){.ap .fin{grid-template-columns:minmax(0,1fr) 20rem;gap:var(--s5)}.ap .fin>.sum{grid-column:2;grid-row:1;position:sticky;top:var(--s4)}.ap .fin>.mtr{grid-column:1;grid-row:1}}
@container (max-width:40rem){.ap .mrow{grid-template-columns:minmax(0,1fr) auto;grid-template-areas:"nm pill" "br br" "amt of";row-gap:var(--s2)}.ap .mrow .amt{justify-self:start}}
.ap .cols{display:flex;flex-wrap:wrap;gap:var(--s3);align-items:flex-start}
.ap .col{flex:1 1 15rem;max-width:18rem;padding:var(--s2);border-radius:var(--r);background:var(--field)}
.ap .col h3{align-items:center;min-height:2.25rem;padding:0 var(--s1);border-bottom:0;font-size:var(--t-sm);font-weight:500}
.ap .col .n{padding:0 var(--s2);border-radius:999px;background:var(--bg);font-size:var(--t-xs);font-weight:500}
.ap .col ul{display:flex;flex-direction:column;gap:calc(var(--s1) + 2px)}
.ap .card{display:flex;align-items:flex-start;gap:var(--s2)}
.ap .col .card{padding:var(--s3) var(--s2);border:1px solid var(--line);border-radius:var(--r-sm);background:var(--bg)}
.ap .card .cb{flex:1;min-width:0}
.ap .card b{font-size:var(--t-sm);font-weight:400;line-height:1.45}
.ap .card small{font-size:var(--t-xs)}
.ap .card .meta{margin-top:var(--s1);font-size:var(--t-xs)}
.ap .matrix{border-radius:var(--r)}
.ap .q{min-height:12rem;padding:var(--s4)}
.ap .q h3{font-size:var(--t-sm);font-weight:600}
.ap .q h3 small{font-size:var(--t-xs)}
.ap .q .card{padding:var(--s2) 0;border-width:0 0 1px;border-style:solid;border-color:var(--line)}
.ap .cal{grid-template-columns:3.25rem minmax(0,1fr)}
.ap .hrs span{right:var(--s2);font-weight:500}
.ap .slot{padding:2px var(--s2);border-radius:var(--r-sm);background:var(--p-t);box-shadow:inset 3px 0 0 var(--primary)}
.ap .slot.s-now{box-shadow:inset 3px 0 0 var(--primary)}
.ap .slot.s-bad{box-shadow:inset 3px 0 0 var(--bad);background:var(--bad-t)}
.ap .slot.s-done{box-shadow:inset 3px 0 0 var(--ok);background:var(--field)}
.ap .slot b{font-size:var(--t-xs);font-weight:500;line-height:1.5}
.ap .slot small,.ap .slot .meta{margin:0;font-size:var(--t-xs)}
.day .now{position:absolute;left:0;right:0;height:2px;margin-top:-1px;background:var(--bad);pointer-events:none}
.day .now::before{content:"";position:absolute;left:-4px;top:-3px;width:8px;height:8px;border-radius:50%;background:var(--bad)}
.ap .agenda{border-top:0}
.ap .agenda li{grid-template-columns:4.75rem minmax(0,1fr);gap:var(--s3);padding:var(--s2)}
.ap .agenda time{font-size:var(--t-xs);font-variant-numeric:tabular-nums;line-height:1.7}
.ap .inp{min-height:2.5rem;padding:var(--s2) var(--s3);border-radius:var(--r-sm)}
.ap .tall .inp{min-height:7rem}
.ap .set .row{align-items:center;min-height:2.75rem}
.ap .prose{font-size:var(--t-lg)}
@media(forced-colors:active){.pill,.band .n,.ap .col .n{border:1px solid CanvasText}.ap .slot{border:1px solid CanvasText}.bar,.seg i{border:1px solid CanvasText}}
`
