package ui

import (
	"fmt"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// A drawn product window: toolbar dots, a sidebar of the spec's own item titles, a prompt box or a table of rows.
// It is HTML, not a picture, so every label is real text; every size is in container units (--u) so the window
// scales with the picture it sits in. Skins (the three flavours) only set the --lw-* colours.

var lwKinds = [3]string{"chat", "list", "board"}

// firstWord keeps a wordmark short: "Reads your repository" is drawn as "Reads".
func firstWord(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return strings.TrimRight(f[0], ",.;:")
	}
	return s
}

func initialOf(s string) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) == 0 {
		return "·"
	}
	return strings.ToUpper(string(r[:1]))
}

// lpWindow draws the screen's own items as an app: variant 0 a prompt box over a table, 1 a table under tabs, 2 a board of cards.
func (c *mockCtx) lpWindow(variant int) string {
	s := c.scr
	items := s.Items
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="lw" data-v="%s" aria-hidden="true">`, lwKinds[variant%3])
	fmt.Fprintf(&b, `<div class="lw-bar"><i></i><i></i><i></i><span class="lw-t">%s</span></div><div class="lw-body">`, esc(c.spec.Brand))
	b.WriteString(c.lwSide(items))
	b.WriteString(`<div class="lw-main">`)
	switch variant % 3 {
	case 0:
		b.WriteString(c.lwPrompt())
		b.WriteString(c.lwTable(items, 6))
	case 1:
		b.WriteString(c.lwTabs(items))
		b.WriteString(c.lwTable(items, 6))
	default:
		b.WriteString(c.lwBoard(items))
	}
	b.WriteString(`</div></div></div>`)
	return b.String()
}

func (c *mockCtx) lwSide(items []rolecontext.MockItem) string {
	var b strings.Builder
	b.WriteString(`<div class="lw-side"><div class="lw-seg">`)
	names := []string{c.scr.Name}
	for _, o := range c.spec.Screens {
		if o.ID != c.scr.ID && len(names) < 2 {
			names = append(names, o.Name)
		}
	}
	for i, n := range names {
		if i == 0 {
			fmt.Fprintf(&b, `<b>%s</b>`, esc(n))
		} else {
			fmt.Fprintf(&b, `<span>%s</span>`, esc(n))
		}
	}
	b.WriteString(`</div><ul class="lw-nav">`)
	for i, it := range items[:min(len(items), 7)] {
		cls := ""
		if i == 0 {
			cls = ` class="on"`
		}
		if i == 2 {
			fmt.Fprintf(&b, `</ul><span class="lw-lbl">%s</span><ul class="lw-nav sm">`, esc(c.scr.Name))
		}
		fmt.Fprintf(&b, `<li%s><i></i><span>%s</span></li>`, cls, esc(it.Title))
	}
	b.WriteString(`</ul></div>`)
	return b.String()
}

func (c *mockCtx) lwPrompt() string {
	s := c.scr
	head := s.Cta
	if head == "" {
		head = s.Name
	}
	body := s.Tagline
	if body == "" && len(s.Items) > 0 {
		body = s.Items[0].Text
	}
	chip := ""
	if len(s.Items) > 0 {
		chip = firstWord(s.Items[0].Title)
	}
	return `<div class="lw-hero"><div class="lw-art"><i></i><i></i><i></i><i></i><i></i><i></i></div>` +
		`<div class="lw-prompt"><div class="lw-ph"><i></i><b>` + esc(head) + `</b><span class="lw-pill">` + esc(c.spec.Brand) + `</span></div>` +
		`<span class="lw-pt">` + esc(body) + `</span>` +
		`<div class="lw-pf"><span class="lw-chip">` + esc(chip) + `</span><em></em><u></u><s></s></div></div></div>`
}

func (c *mockCtx) lwTabs(items []rolecontext.MockItem) string {
	n := len(items)
	second := ""
	if len(c.spec.Screens) > 1 {
		for _, o := range c.spec.Screens {
			if o.ID != c.scr.ID {
				second = o.Name
				break
			}
		}
	}
	out := fmt.Sprintf(`<div class="lw-tabs"><b>%s<em>%d</em></b>`, esc(c.scr.Name), n)
	if second != "" {
		out += `<span>` + esc(second) + `</span>`
	}
	return out + `</div>`
}

func (c *mockCtx) lwTable(items []rolecontext.MockItem, rows int) string {
	var b strings.Builder
	b.WriteString(`<div class="lw-table"><div class="lw-th"><span>` + esc(c.scr.Name) + `</span><span>` + esc(c.spec.Brand) + `</span></div>`)
	for i, it := range items[:min(len(items), rows)] {
		sub := it.Meta
		if sub == "" {
			sub = it.Text
		}
		chip := firstWord(it.Meta)
		if chip == "" {
			chip = firstWord(it.Title)
		}
		fmt.Fprintf(&b, `<div class="lw-row"><span class="lw-sw" data-c="%d"></span><div><b>%s</b><small>%s</small></div><span class="lw-chip">%s</span><span class="lw-av" data-c="%d">%s</span></div>`,
			i%4, esc(it.Title), esc(sub), esc(chip), (i+1)%4, esc(initialOf(it.Title)))
	}
	b.WriteString(`</div>`)
	return b.String()
}

func (c *mockCtx) lwBoard(items []rolecontext.MockItem) string {
	var b strings.Builder
	b.WriteString(`<div class="lw-cards">`)
	for i, it := range items[:min(len(items), 6)] {
		fmt.Fprintf(&b, `<div class="lw-card"><span class="lw-sw" data-c="%d"></span><b>%s</b><small>%s</small><em><i style="width:%d%%"></i></em></div>`, i%4, esc(it.Title), esc(it.Text), 38+(i*17)%56)
	}
	b.WriteString(`</div>`)
	return b.String()
}

// landingWindowCSS is one set of rules for every flavour; a skin only sets the colours.
const landingWindowCSS = `
.lp-win{container-type:inline-size;width:100%}
.lw{--u:1cqw;display:flex;flex-direction:column;width:100%;overflow:hidden;border-radius:calc(var(--u)*2.2);background:var(--lw-bg);color:var(--lw-fg);font-size:calc(var(--u)*1.15);line-height:1.3;text-align:left}
.lw :is(b,span,small,p,em,i,u,s){display:block;font-style:normal;font-weight:inherit;text-decoration:none}
.lw-bar{display:flex;align-items:center;gap:calc(var(--u)*.7);padding:calc(var(--u)*1.1) calc(var(--u)*1.6);border-bottom:1px solid var(--lw-line)}
.lw-bar i{width:calc(var(--u)*1);height:calc(var(--u)*1);border-radius:50%;background:var(--lw-dim);opacity:.55}
.lw-t{margin-left:calc(var(--u)*1);color:var(--lw-dim);font-size:calc(var(--u)*1)}
.lw-body{display:grid;grid-template-columns:calc(var(--u)*19) minmax(0,1fr);flex:1;min-height:0}
.lw-side{display:flex;flex-direction:column;gap:calc(var(--u)*.7);padding:calc(var(--u)*1.4);border-right:1px solid var(--lw-line);background:var(--lw-side);min-width:0}
.lw-seg{display:flex;padding:calc(var(--u)*.3);border-radius:999px;background:var(--lw-card);margin-bottom:calc(var(--u)*.6)}
.lw-seg b,.lw-seg span{flex:1;padding:calc(var(--u)*.5) calc(var(--u)*.8);border-radius:999px;text-align:center;overflow:hidden;white-space:nowrap}
.lw-seg b{background:var(--lw-bg);box-shadow:0 0 0 1px var(--lw-line)}
.lw-seg span{color:var(--lw-dim)}
.lw-nav{list-style:none;display:flex;flex-direction:column;gap:calc(var(--u)*.3)}
.lw-nav li{display:flex;align-items:center;gap:calc(var(--u)*.8);padding:calc(var(--u)*.7) calc(var(--u)*.8);border-radius:calc(var(--u)*.8);color:var(--lw-fg);white-space:nowrap;overflow:hidden}
.lw-nav li.on{background:var(--lw-card)}
.lw-nav li i{flex:none;width:calc(var(--u)*1.2);height:calc(var(--u)*1.2);border-radius:50%;box-shadow:inset 0 0 0 1.5px var(--lw-dim)}
.lw-nav.sm li i{box-shadow:none;background:none;width:auto}
.lw-nav.sm li i::before{content:"#";color:var(--lw-dim)}
.lw-lbl{margin-top:calc(var(--u)*.8);padding:calc(var(--u)*.8) calc(var(--u)*.8) 0;border-top:1px solid var(--lw-line);color:var(--lw-dim);font-size:calc(var(--u)*.95)}
.lw-main{display:flex;flex-direction:column;gap:calc(var(--u)*1.4);min-width:0;padding:calc(var(--u)*1.4);background:var(--lw-canvas)}
.lw-hero{position:relative;display:grid;place-items:center;overflow:hidden;min-height:calc(var(--u)*22);padding:calc(var(--u)*2.4) calc(var(--u)*3);border-radius:calc(var(--u)*1.8);background:var(--lw-wash)}
.lw-art{position:absolute;inset:auto 0 0;display:flex;justify-content:space-around;align-items:flex-end}
.lw-art i{width:calc(var(--u)*8.5);height:calc(var(--u)*8.5);margin-bottom:calc(var(--u)*-4);border-radius:50%;background:var(--lw-c0)}
.lw-art i:nth-child(2){background:var(--lw-c3);margin-bottom:calc(var(--u)*-5)}
.lw-art i:nth-child(3){background:var(--lw-c1)}
.lw-art i:nth-child(4){background:var(--lw-c2);margin-bottom:calc(var(--u)*-3)}
.lw-art i:nth-child(5){background:var(--lw-c0);margin-bottom:calc(var(--u)*-5)}
.lw-art i:nth-child(6){background:var(--lw-c1);margin-bottom:calc(var(--u)*-4)}
.lw-prompt{position:relative;width:min(100%,calc(var(--u)*40));padding:calc(var(--u)*1.2) calc(var(--u)*1.6);border-radius:calc(var(--u)*1.4);background:var(--lw-card);box-shadow:0 0 0 1px var(--lw-line)}
.lw-ph{display:flex;align-items:center;gap:calc(var(--u)*.8);font-size:calc(var(--u)*1)}
.lw-ph i{flex:none;width:calc(var(--u)*1.6);height:calc(var(--u)*1.6);border-radius:50%;background:var(--lw-acc);box-shadow:inset 0 0 0 calc(var(--u)*.4) var(--lw-card)}
.lw-ph b{flex:1;overflow:hidden;white-space:nowrap}
.lw-pill{flex:none;max-width:40%;overflow:hidden;white-space:nowrap;padding:calc(var(--u)*.3) calc(var(--u)*.9);border-radius:999px;box-shadow:0 0 0 1px var(--lw-line);color:var(--lw-dim)}
.lw-pt{display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden;margin:calc(var(--u)*1.2) 0;color:var(--lw-dim)}
.lw-pf{display:flex;align-items:center;gap:calc(var(--u)*.8)}
.lw-pf em{flex:1}
.lw-pf u{width:calc(var(--u)*1.6);height:calc(var(--u)*1.6);border-radius:50%;box-shadow:inset 0 0 0 1.5px var(--lw-dim)}
.lw-pf s{width:calc(var(--u)*2.2);height:calc(var(--u)*2.2);border-radius:50%;background:var(--lw-acc)}
.lw-chip{flex:none;max-width:42%;overflow:hidden;white-space:nowrap;padding:calc(var(--u)*.4) calc(var(--u)*1);border-radius:999px;background:var(--lw-card);box-shadow:0 0 0 1px var(--lw-line);color:var(--lw-dim)}
.lw-tabs{display:flex;gap:calc(var(--u)*.8)}
.lw-tabs b,.lw-tabs span{display:flex;align-items:center;gap:calc(var(--u)*.8);padding:calc(var(--u)*.7) calc(var(--u)*1.4);border-radius:999px;color:var(--lw-dim)}
.lw-tabs b{background:var(--lw-card);color:var(--lw-fg)}
.lw-tabs em{padding:0 calc(var(--u)*.7);border-radius:999px;background:var(--lw-line);font-size:calc(var(--u)*.9)}
.lw-table{display:flex;flex-direction:column;overflow:hidden;border-radius:calc(var(--u)*1.4);background:var(--lw-card);box-shadow:0 0 0 1px var(--lw-line)}
.lw-th{display:grid;grid-template-columns:minmax(0,1fr) 30%;padding:calc(var(--u)*1.1) calc(var(--u)*1.6);border-bottom:1px solid var(--lw-line);color:var(--lw-dim);font-size:calc(var(--u)*.95)}
.lw-row{display:grid;grid-template-columns:calc(var(--u)*3) minmax(0,1fr) auto calc(var(--u)*2.2);align-items:center;gap:calc(var(--u)*1.1);padding:calc(var(--u)*1.1) calc(var(--u)*1.6);border-bottom:1px solid var(--lw-line)}
.lw-row:last-child{border-bottom:0}
.lw-row div{min-width:0}
.lw-row b{overflow:hidden;white-space:nowrap}
.lw-row small{overflow:hidden;white-space:nowrap;color:var(--lw-dim);font-size:calc(var(--u)*.95)}
.lw-row .lw-chip{max-width:none}
.lw-sw{width:calc(var(--u)*3);height:calc(var(--u)*3);border-radius:calc(var(--u)*.8);background:var(--lw-c0)}
.lw-sw[data-c="1"]{background:var(--lw-c1)}
.lw-sw[data-c="2"]{background:var(--lw-c2)}
.lw-sw[data-c="3"]{background:var(--lw-c3)}
.lw-av{display:grid!important;place-items:center;width:calc(var(--u)*2.2);height:calc(var(--u)*2.2);border-radius:50%;background:var(--lw-c0);color:var(--lw-o0);font-size:calc(var(--u)*.95)}
.lw-av[data-c="1"]{background:var(--lw-c1);color:var(--lw-o1)}
.lw-av[data-c="2"]{background:var(--lw-c2);color:var(--lw-o2)}
.lw-av[data-c="3"]{background:var(--lw-c3);color:var(--lw-o3)}
.lw-cards{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:calc(var(--u)*1.2)}
.lw-card{display:flex;flex-direction:column;gap:calc(var(--u)*.7);padding:calc(var(--u)*1.4);border-radius:calc(var(--u)*1.4);background:var(--lw-card);box-shadow:0 0 0 1px var(--lw-line);overflow:hidden;min-width:0}
.lw-card b,.lw-card small{display:-webkit-box!important;-webkit-box-orient:vertical;-webkit-line-clamp:2;overflow:hidden}
.lw-card small{color:var(--lw-dim);font-size:calc(var(--u)*.95)}
.lw-card em{height:calc(var(--u)*.5);margin-top:calc(var(--u)*.6);border-radius:999px;background:var(--lw-line)}
.lw-card em i{height:100%;border-radius:inherit;background:var(--lw-acc)}
@container (max-width:44rem){.lw{--u:2.1cqw}.lw-body{grid-template-columns:minmax(0,1fr)}.lw-side{display:none}.lw-cards{grid-template-columns:repeat(2,minmax(0,1fr))}.lw-card:nth-child(n+5){display:none}}
`
