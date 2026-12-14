package ui

import (
	"fmt"
	"math"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// The playful flavour is Finch: a sky and a pet above, a status card, a bold count sentence, and goals as white pills with a
// picture tile, a reward and a chunky check. It changes shape, weight and surface, not the structure of the app.

// scene is the plate at the top of the playful Today: sky, sun, clouds, a hill that melts into the ground, a round pet and a tree
// that grows with what has been done. It is drawn in the project's own colours and holds no text.
func (c *mockCtx) scene() string {
	done, total := 0, len(c.scr.Items)
	for _, it := range c.scr.Items {
		if statusOf(it) == statusDone {
			done++
		}
	}
	f := float64(done) / float64(max(total, 1))
	trunk := 22 + 34*f
	top := 214 - trunk
	r := 16 + 16*f
	return fmt.Sprintf(`<div class="scene" data-k="scene" role="img" aria-label="A tree grown to %d of %d"><svg viewBox="0 0 390 250" preserveAspectRatio="xMidYMax slice" aria-hidden="true">`+
		`<rect width="390" height="250" style="fill:var(--sky)"/>`+
		`<g class="sun"><circle cx="332" cy="108" r="22" style="fill:var(--accent);opacity:.9"/><circle cx="332" cy="108" r="34" style="fill:var(--accent);opacity:.18"/></g>`+
		`<g style="fill:#fff;opacity:.85"><ellipse cx="76" cy="84" rx="36" ry="12"/><ellipse cx="102" cy="74" rx="24" ry="13"/><ellipse cx="250" cy="118" rx="30" ry="10"/><ellipse cx="270" cy="110" rx="18" ry="10"/></g>`+
		`<ellipse cx="90" cy="262" rx="190" ry="86" style="fill:var(--primary);opacity:.45"/>`+
		`<ellipse cx="330" cy="268" rx="190" ry="76" style="fill:var(--primary);opacity:.6"/>`+
		`<ellipse cx="195" cy="300" rx="320" ry="110" style="fill:var(--grass)"/>`+
		`<rect x="278" y="%.0f" width="12" height="%.0f" rx="3" style="fill:var(--text);opacity:.45"/>`+
		`<circle cx="%.0f" cy="%.0f" r="%.0f" style="fill:var(--primary);opacity:.8"/>`+
		`<circle cx="%.0f" cy="%.0f" r="%.0f" style="fill:var(--accent);opacity:.75"/>`+
		`<circle cx="284" cy="%.0f" r="%.0f" style="fill:var(--primary)"/>`+
		`<ellipse cx="120" cy="226" rx="34" ry="7" style="fill:var(--text);opacity:.12"/>`+
		`<g><ellipse cx="120" cy="196" rx="30" ry="30" style="fill:var(--accent)"/><ellipse cx="120" cy="206" rx="19" ry="20" style="fill:#fff;opacity:.55"/>`+
		`<circle cx="110" cy="188" r="3.2" style="fill:var(--text)"/><circle cx="130" cy="188" r="3.2" style="fill:var(--text)"/><path d="M116 196l4 5 4-5z" style="fill:var(--warn)"/>`+
		`<circle cx="102" cy="198" r="5" style="fill:var(--bad);opacity:.35"/><circle cx="138" cy="198" r="5" style="fill:var(--bad);opacity:.35"/></g>`+
		`</svg></div>`,
		done, total, top, trunk+6,
		284-r*.9, top+8, r*.7, 284+r*.9, top+6, r*.65,
		top-8, r)
}

// sceneBubble is the pet's speech on screens other than Today: the page's own line of copy, in a bubble over the scene.
func (c *mockCtx) sceneBubble() string {
	if c.scr.Tagline == "" {
		return ""
	}
	return `<p class="bubble">` + esc(c.scr.Tagline) + `</p>`
}

// playTop is the top of a playful screen that is not Today: the scene with the page's line in a bubble, and the page title.
func (c *mockCtx) playTop() string {
	return `<div class="sc">` + c.scene() + c.sceneBubble() + `</div><header class="ph play ttl" data-k="header"><h1>` + esc(c.scr.Headline) + `</h1></header>`
}

// rewardOf is the number in a goal's reward ("5 coins" gives 5).
func rewardOf(t taskCells) (n int, ok bool) {
	if t.reward == "" {
		return 0, false
	}
	return atoiSafe(t.reward), true
}

// playStatus is the card above the goals: how many are done and the coins they paid, on a dashed track that fills as the day goes.
func (c *mockCtx) playStatus() string {
	items := c.scr.Items
	done, coins := 0, 0
	for _, it := range items {
		if statusOf(it) != statusDone {
			continue
		}
		done++
		if n, ok := rewardOf(parseTask(it)); ok {
			coins += n
		}
	}
	right := ""
	if coins > 0 {
		right = fmt.Sprintf(`<span class="gk">%d coins</span>`, coins)
	}
	return fmt.Sprintf(`<div class="pst" data-k="progress"><div class="pt"><b>%d of %d done</b>%s</div><div class="trk" role="img" aria-label="%d of %d done"><span class="dsc">%s</span><span class="dash"><i style="width:%.0f%%"></i></span><span class="dsc end">%s</span></div></div>`,
		done, len(items), right, done, len(items), icon("bolt"), float64(done)/float64(max(len(items), 1))*100, icon("star"))
}

// playHeader is the playful Today's top: the scene, the status card, the count sentence and the rule that opens the day. The
// title stays in the page for a screen reader but is not drawn.
func (c *mockCtx) playHeader() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(c.scene())
	b.WriteString(c.playStatus())
	b.WriteString(`<header class="ph play" data-k="header">`)
	fmt.Fprintf(&b, `<h1 class="sr">%s</h1>`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="cnt"><span class="cg">%s</span>%s</p>`, icon("calendar"), esc(s.Tagline))
	}
	label := cmpStr(s.Eyebrow, s.Name)
	fmt.Fprintf(&b, `<div class="rule"><span>%s</span><hr><span class="chev" aria-hidden="true">%s</span></div>`, esc(label), icon("chev-down"))
	b.WriteString(`</header>`)
	return b.String()
}

// habitRow is a goal as Finch draws it: a grip, a picture tile, the title, what it pays, and the check.
func (c *mockCtx) habitRow(it rolecontext.MockItem, t taskCells) string {
	st := statusOf(it)
	rw := ""
	if n, ok := rewardOf(t); ok {
		rw = fmt.Sprintf(`<span class="rw"><b>%d</b>%s<span class="sr">coins</span></span>`, n, icon("bolt"))
	} else if t.date != "" || t.time != "" || t.est != "" {
		rw = fmt.Sprintf(`<span class="rw"><b>%s</b></span>`, esc(strings.TrimSpace(cmpStr(t.time, cmpStr(t.est, t.date)))))
	}
	return fmt.Sprintf(`<li class="row row-toggle hb s-%s">%s<span class="gp" aria-hidden="true"><i></i><i></i><i></i></span><span class="tile h%d" aria-hidden="true">%s</span><div class="tt"><b>%s</b>%s</div>%s<span class="ck" aria-hidden="true">%s</span></li>`,
		orNone(st), srStatus(st), hueOf(it.Title), icon(glyphFor(it.Title)), esc(it.Title), small(cmpStr(t.note, t.project)), rw, iconCheck)
}

func (c *mockCtx) habitList(items []rolecontext.MockItem, idx []int, text func(i int) string) string {
	var b strings.Builder
	b.WriteString(`<ul class="rows hl" data-k="list">`)
	for _, i := range idx {
		b.WriteString(c.habitRow(items[i], parseTask(withMeta(items[i], text, i))))
	}
	b.WriteString(`</ul>`)
	return b.String()
}

// habitAreas is whether every row of a chart screen is a count of days out of a few, the shape of a habit area.
func habitAreas(items []rolecontext.MockItem) bool {
	qs, ok := quantities(items)
	if len(items) == 0 {
		return false
	}
	for i, q := range qs {
		if !ok[i] || !wholeDays(q) {
			return false
		}
	}
	return true
}

// areasBody is Finch's progress screen: each area a white card with a round picture and a row of day pips, tall for a day kept and
// hollow for one that was not, and a dashed card to start another.
func (c *mockCtx) areasBody() string {
	items := c.scr.Items
	qs, _ := quantities(items)
	pattern := []float64{.45, .8, .6, 1, .7, .9, .55}
	var b strings.Builder
	b.WriteString(`<ul class="areas" data-k="chart">`)
	for i, it := range items {
		q := qs[i]
		fmt.Fprintf(&b, `<li class="area row-toggle"><span class="disc h%d" aria-hidden="true">%s</span><div class="tt"><b>%s</b>%s</div><span class="pips" role="img" aria-label="%s: %.0f of %.0f days">`,
			hueOf(it.Title), icon(glyphFor(it.Title)), esc(it.Title), small(it.Text), esc(it.Title), q.Value, q.Max)
		for k := 0; k < int(q.Max); k++ {
			if float64(k) < q.Value {
				fmt.Fprintf(&b, `<i class="on" style="height:%.2frem"></i>`, .4+.9*pattern[(k+hueOf(it.Title))%len(pattern)]*math.Min(1, .5+q.Value/q.Max))
			} else {
				b.WriteString(`<i></i>`)
			}
		}
		b.WriteString(`</span></li>`)
	}
	if _, _, ok := creates(c.scr.Cta); ok {
		fmt.Fprintf(&b, `<li class="area new" aria-hidden="true"><span class="disc">%s</span><b>%s</b></li>`, icon("plus"), esc(strings.TrimSpace(c.scr.Cta)))
	}
	b.WriteString(`</ul>`)
	return b.String()
}

// playCSS is the playful flavour of the phone app, drawn at every width.
const playCSS = `
.app[data-flavour=play]{--grass:var(--gnd);--sky:var(--gnd)}
@supports(color:color-mix(in oklab,red,red)){.app[data-flavour=play]{--grass:color-mix(in oklab,var(--primary) 58%,var(--bg));--sky:color-mix(in oklab,var(--secondary) 70%,var(--bg))}}
.app[data-flavour=play] .phone{background:var(--grass)}
.app[data-flavour=play] .phone{--ground:var(--field)}
.app[data-flavour=play] .phone:has(.scene){--ground:var(--grass)}
.app[data-flavour=play] .phone:has(.scene){background:var(--grass)}
.app[data-flavour=play] .phone:not(:has(.scene)){background:var(--field)}
.app[data-flavour=play] .phone:has(.scene) .top{position:absolute;z-index:3;inset:0 0 auto}
.app[data-flavour=play] .phone .scr{padding-top:0}
.sc{position:relative;margin:0 calc(-1 * var(--s4))}
.sc .scene{--grass:var(--field);aspect-ratio:390/205;margin:0}
.sc .sun{display:none}
.app[data-flavour=play] .phone:has(.sc){--ground:var(--field);background:var(--field)}
.bubble{position:absolute;left:var(--s4);right:30%;top:3.75rem;padding:var(--s2) var(--s3);border-radius:var(--r-lg);background:var(--surface);font-size:var(--t-sm);font-weight:700;line-height:1.3}
.app[data-flavour=play] .ph.ttl{padding:var(--s2) 0 0;text-align:center}
.app[data-flavour=play] .ph.ttl h1{font-size:var(--t-lg)}
.app[data-flavour=play] .page.ap{max-width:44rem;margin-inline:0}
.app[data-flavour=play] .phone .page.ap{max-width:none}
.app[data-flavour=play][data-nav=side] .mn{background:var(--ground)}
.scene{aspect-ratio:390/250;max-height:16rem;overflow:hidden;background:var(--sky)}
.scene svg{width:100%;height:100%}
.phone .ap>.scene{margin:0 calc(-1 * var(--s4))}
.app[data-flavour=play] .ap{gap:var(--s3)}
.pst{padding:var(--s3) var(--s4);border-radius:var(--r-xl);background:var(--surface);box-shadow:0 2px 0 rgba(0,0,0,.06)}
.pst .pt{display:flex;align-items:baseline;justify-content:space-between;gap:var(--s3)}
.pst .pt b{font-size:var(--t-lg);font-weight:700}
.pst .gk{text-transform:none;letter-spacing:0;font-size:var(--t-sm);font-weight:500}
.trk{display:flex;align-items:center;gap:var(--s2);margin-top:var(--s2)}
.dsc{display:grid;place-items:center;flex:none;width:1.75rem;height:1.75rem;border-radius:50%;background:var(--accent);color:#fff}
.dsc.end{background:var(--field);color:var(--muted)}
.dsc .ic{width:.875rem;height:.875rem}
.dash{position:relative;flex:1;height:.375rem;overflow:hidden;background:repeating-linear-gradient(90deg,var(--line) 0 .5rem,transparent .5rem .875rem)}
.dash i{position:absolute;inset:0 auto 0 0;background:repeating-linear-gradient(90deg,var(--primary) 0 .5rem,transparent .5rem .875rem)}
.app[data-flavour=play] .ph.play{display:flex;flex-direction:column;gap:var(--s2);padding:0;border:0}
.cnt{display:flex;align-items:center;gap:var(--s3);color:var(--text);font-size:var(--t-20);font-weight:700;line-height:1.2}
.cg{display:grid;place-items:center;flex:none;width:1.75rem;height:1.75rem;border-radius:var(--r-sm);background:var(--surface);color:var(--primary)}
.cg .ic{width:1rem;height:1rem}
.rule{display:flex;align-items:center;gap:var(--s3);color:var(--text);font-size:var(--t-xs);font-weight:700;letter-spacing:.06em;text-transform:uppercase}
.rule hr{flex:1;height:0;border:0;border-top:1px solid var(--text);opacity:.3}
.rule .chev{display:grid;place-items:center;width:1.5rem;height:1.25rem;border-radius:var(--r-sm);background:var(--surface)}
.rule .chev .ic{width:.875rem;height:.875rem}
.app[data-flavour=play] .ap .ph h1{font-weight:700}
.app[data-flavour=play] .ap .ph .sub{color:var(--text);font-size:var(--t-lg);font-weight:700}
.app[data-flavour=play] .ap .rows.hl,.app[data-flavour=play] .areas{display:flex;flex-direction:column;gap:var(--s2);padding:0;border:0;background:none;list-style:none}
.app[data-flavour=play] .ap .rows:not(.hl):not(.tl){display:flex;flex-direction:column;gap:var(--s2);padding:0;border:0;background:none}
.app[data-flavour=play] .ap .rows:not(.hl):not(.tl) .row{align-items:center;min-height:4.25rem;padding:var(--s2) var(--s4);border:0;border-radius:var(--r-xl);background:var(--surface);background-image:none;box-shadow:0 2px 0 rgba(0,0,0,.06)}
.app[data-flavour=play] .ap .rows:not(.hl):not(.tl) .row b{font-size:var(--t-lg);font-weight:700}
.hb{display:flex;align-items:center;gap:var(--s3);min-height:4.75rem;padding:0 var(--s4) 0 var(--s2);border-radius:var(--r-xl);background:var(--surface);box-shadow:0 2px 0 rgba(0,0,0,.06)}
.app[data-flavour=play] .ap .rows .hb{padding:0 var(--s4) 0 var(--s2);border-bottom:0;background-image:none}
.app[data-flavour=play] .ap .rows .hb:hover{background:var(--surface)}
.gp{display:grid;gap:3px;flex:none;width:.25rem}
.gp i{width:3px;height:3px;border-radius:50%;background:var(--line)}
.tile{display:grid;place-items:center;flex:none;width:3.25rem;height:3.25rem;border-radius:50%;background:var(--field);color:var(--hue,var(--primary))}
.tile .ic{width:1.5rem;height:1.5rem}
.hb .tt{flex:1;min-width:0}
.hb .tt b{display:block;font-size:var(--t-lg);font-weight:700;line-height:1.3}
.hb .tt small{font-size:var(--t-xs)}
.rw{display:inline-flex;align-items:center;gap:2px;color:var(--muted);font-size:var(--t-sm);font-weight:500}
.rw .ic{width:.875rem;height:.875rem;color:var(--accent)}
.ck{display:grid;place-items:center;flex:none;width:2.875rem;height:2.375rem;border-radius:var(--r);background:var(--field);box-shadow:0 3px 0 var(--line);color:var(--primary)}
.ck svg{width:1.125rem;height:1.125rem;stroke-width:2.4}
.hb:not(.s-done) .ck svg{opacity:.55}
.hb.s-done .ck{background:var(--primary);box-shadow:0 3px 0 var(--sel);color:var(--on-p)}
.hb.s-done .tt b{color:var(--muted)}
.app[data-flavour=play] .areas .area{display:flex;align-items:center;gap:var(--s3);min-height:5.25rem;padding:var(--s3) var(--s4);border-radius:var(--r-lg);background:var(--surface);box-shadow:0 1px 0 rgba(0,0,0,.05)}
.disc{display:grid;place-items:center;flex:none;width:3.75rem;height:3.75rem;border-radius:50%;background:var(--hue,var(--primary));color:#fff}
.disc .ic{width:1.75rem;height:1.75rem}
.area .tt{flex:1;min-width:0}
.area .tt b{font-size:var(--t-lg);font-weight:700}
.pips{display:flex;align-items:flex-end;gap:5px;height:2.25rem;flex:none}
.pips i{width:.375rem;height:.375rem;border-radius:999px;border:1.5px solid var(--line)}
.pips i.on{border:0;background:var(--hue,var(--primary));width:.5rem}
.area .pips{color:inherit}
.area.new{border:2px dashed var(--line);background:none;box-shadow:none;color:var(--muted)}
.area.new .disc{background:none;border:2px dashed var(--line);color:var(--muted)}
.area.new b{font-weight:600}
.app[data-flavour=play] .ap .mrow,.app[data-flavour=play] .ap .grow{min-height:0;padding:var(--s3) var(--s4);border-radius:var(--r)}
.app[data-flavour=play] .band{background:var(--surface)}
.app[data-flavour=play] .band .n{background:var(--field)}
.app[data-flavour=play] .seg{display:flex;flex-wrap:wrap;gap:var(--s2);height:auto}
.app[data-flavour=play] .seg i{width:var(--s3);height:var(--s3);border:2px solid var(--line);border-radius:50%;background:none}
.app[data-flavour=play] .seg i.on{border-color:var(--primary);background:var(--primary)}
`
