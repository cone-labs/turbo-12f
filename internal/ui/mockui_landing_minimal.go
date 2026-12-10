package ui

import (
	"fmt"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Minimal is drawn after vercel.com in its dark appearance (light works the same way with the colours swapped):
// black page, ink type with very tight tracking, three columns in the hero (headline and two pills, a glowing triangle,
// three short lines), a row of wordmarks on the foot, then stories with a big dark app window each.

// lwSkin sets the colours of a drawn window; every skin names the same eleven roles.
func lwSkin(bg, side, fg, dim, line, card, canvas, wash, acc string, hues [4]string) string {
	v := fmt.Sprintf(`;--lw-bg:%s;--lw-side:%s;--lw-fg:%s;--lw-dim:%s;--lw-line:%s;--lw-card:%s;--lw-canvas:%s;--lw-wash:%s;--lw-acc:%s`, bg, side, fg, dim, line, card, canvas, wash, acc)
	for i, h := range hues {
		h, on := lwSwatch(h)
		v += fmt.Sprintf(`;--lw-c%d:%s;--lw-o%d:%s`, i, h, i, on)
	}
	return v
}

// lwSwatch returns the hue nudged until the letter on it reads at 4.6:1, and that letter's colour.
func lwSwatch(h string) (string, string) {
	on := readableOn(h)
	away := "#ffffff"
	if on == "#ffffff" {
		away = "#000000"
	}
	for i := 0; i <= 20 && rolecontext.Contrast(on, h) < 4.6; i++ {
		h = mix(h, away, .05)
	}
	return h, on
}

func (c *mockCtx) minimalVars() string {
	th := c.th
	dark := readableOn(th.Background) == "#ffffff"
	hues := [4]string{th.Primary, th.Secondary, th.Accent, mix(th.Primary, th.Background, .45)}
	var skin, tri, glow, haze string
	if dark {
		win := mix(th.Background, th.Text, .05)
		card := mix(th.Background, th.Text, .1)
		skin = lwSkin(win, th.Background, th.Text, fitOn(th.Muted, card, th.Text, 4.5), rgba(th.Text, .16), card, win, win, th.Text, hues)
		tri, glow, haze = th.Background, rgba(th.Text, .95), rgba(th.Text, .2)
	} else {
		win := th.Text
		card := mix(th.Text, th.Background, .12)
		skin = lwSkin(win, mix(th.Text, th.Background, .04), th.Background, fitOn(mix(th.Background, th.Text, .5), card, th.Background, 4.5), rgba(th.Background, .2), card, win, win, th.Background, hues)
		tri, glow, haze = th.Text, rgba(th.Text, .22), rgba(th.Text, .05)
	}
	return fmt.Sprintf(`;--tri:%s;--vglow:%s;--vhaze:%s;--vmono:%s`, tri, glow, haze, monoStack) + skin
}

func (c *mockCtx) minimalHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="lp-hero" data-k="hero">`)
	if s.Eyebrow != "" {
		chev := ""
		if c.hasNext() {
			chev = iconArrow
		}
		b.WriteString(`<p class="lp-ann"><span class="lp-dot"></span><span>` + esc(s.Eyebrow) + `</span>` + chev + `</p>`)
	}
	b.WriteString(`<div class="lp-hrow"><div class="lp-hc">`)
	fmt.Fprintf(&b, `<h1 class="display">%s</h1>%s`, esc(s.Headline), pText(s.Tagline, "lede"))
	if s.Cta != "" || c.hasNext() {
		b.WriteString(`<div class="acts-row">` + c.ctaButton("lg") + c.nextTo("link lp-ring", false) + `</div>`)
	}
	b.WriteString(`</div><div class="lp-art" aria-hidden="true"><svg class="lp-gl" viewBox="0 0 100 87"><path d="M50 0L100 87H0z"/></svg><i></i></div>`)
	if len(s.Items) > 0 {
		b.WriteString(`<ul class="lp-lines" data-k="lines">`)
		for _, it := range s.Items[:min(len(s.Items), 3)] {
			fmt.Fprintf(&b, `<li>%s</li>`, esc(it.Title))
		}
		b.WriteString(`</ul>`)
	}
	b.WriteString(`</div>`)
	if strip := c.minimalWordmarks(); strip != "" {
		b.WriteString(strip)
	}
	b.WriteString(`</header>`)
	return b.String()
}

// minimalWordmarks is the row of customer marks on the hero's foot, drawn as plain text in six different type treatments.
func (c *mockCtx) minimalWordmarks() string {
	items := c.scr.Items
	if len(items) < 3 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<ul class="lp-strip" data-k="strip">`)
	for _, it := range items[:min(len(items), 6)] {
		fmt.Fprintf(&b, `<li>%s</li>`, esc(it.Title))
	}
	b.WriteString(`</ul>`)
	return b.String()
}

func (c *mockCtx) minimalStories() string {
	s := c.scr
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="points story" data-k="points" style="%s">`, gridStyle(len(s.Items), 1))
	for i, it := range s.Items {
		feat := ""
		if parts := splitList(it.Meta); len(parts) > 0 {
			feat = `<ul class="lp-feat">`
			for _, p := range parts[:min(len(parts), 4)] {
				feat += `<li>` + esc(p) + `</li>`
			}
			feat += `</ul>`
		}
		fmt.Fprintf(&b, `<article class="pt st row-toggle"><h2>%s</h2><div class="lp-pic lp-win">%s</div><aside>%s%s</aside></article>`, esc(it.Title), c.lpWindow(i), pText(it.Text, "lead"), feat)
	}
	b.WriteString(`</div>`)
	return b.String()
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func (c *mockCtx) minimalClosing() string {
	s := c.scr
	return `<section class="lp-close" data-k="closing"><h2>` + esc(s.Headline) + `</h2><div class="acts-row">` + c.closingCta() + c.nextTo("link lp-ring", false) + `</div></section>`
}

const landingMinimalCSS = `
@fl{--r:.5rem;--r-sm:.375rem;--t-h1:clamp(3rem,2rem + 3.2vw,4rem);--t-h2:clamp(2.25rem,1.2rem + 3.4vw,3.5rem);--t-card:var(--t-xl);--t-lede:var(--t-lg);--sec:clamp(5rem,12vw,8rem)}
@fl{--gutter:clamp(1rem,3vw,1.5rem)}
@fl .lp-tb{min-height:4rem;border-bottom:0}
@fl .brand i{width:1.25rem;height:1.1rem;border-radius:0;background:var(--text);color:transparent;font-size:0;clip-path:polygon(50% 0,100% 100%,0 100%)}
@fl .brand span{font-size:var(--t-md);font-weight:500;letter-spacing:-.04em}
@fl .lp-tb nav a{color:var(--lm);font-size:var(--t-sm);font-weight:400}
@fl .lp-tb nav a.on{color:var(--text)}
@media(hover:hover){@fl .lp-tb nav a:hover{color:var(--text)}}
@fl .lp-next{min-height:2rem;padding:var(--s1) var(--s3);border-radius:var(--r-sm);background:var(--bg);box-shadow:0 0 0 1px var(--line);color:var(--text);font-size:var(--t-sm);font-weight:500}
@fl .lp-mn{padding-top:0}
@fl .page{max-width:80rem}
@fl h1,@fl h2{font-weight:400;letter-spacing:-.06em}
@fl .lp-hero{position:relative;display:flex;flex-direction:column;overflow-x:clip;min-height:clamp(34rem,calc(100svh - 4rem),52rem)}
@fl .lp-ann{align-self:center;display:inline-flex;align-items:center;gap:var(--s2);margin-top:var(--s2);padding:var(--s1) var(--s3);border-radius:999px;box-shadow:0 0 0 1px var(--line);color:var(--text);font-size:var(--t-sm);font-weight:500}
@fl .lp-dot{width:.5rem;height:.5rem;border-radius:50%;background:var(--primary)}
@fl .lp-ann .ic{width:.875rem;height:.875rem;color:var(--lm)}
@fl .lp-hrow{flex:1;display:grid;grid-template-columns:minmax(0,1.25fr) minmax(0,1fr) minmax(0,1.25fr);align-items:center;gap:var(--s6);padding-block:var(--s7)}
@fl .lp-hc{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s4)}
@fl h1.display{max-width:none;margin:0;font-size:var(--t-h1);line-height:1;color:var(--text)}
@fl .lede{max-width:24rem;color:var(--lm);font-size:var(--t-lede);letter-spacing:-.02em}
@fl .acts-row{gap:var(--s3);margin-top:var(--s2)}
@fl .lp-hero .btn,@fl .lp-head .btn,@fl .lpb{height:auto;min-height:2.5rem;padding:var(--s2) var(--s4);border-radius:999px;background:var(--text);color:var(--bg);font-size:var(--t-md);font-weight:500}
@fl .lp-ring{padding:var(--s2) var(--s4);background:var(--bg);box-shadow:0 0 0 1px var(--line);color:var(--text)}
@fl .lp-art{position:relative;display:grid;place-items:center;justify-self:center;width:min(100%,19rem);aspect-ratio:1}
@fl .lp-art::before{content:"";position:absolute;inset:-60%;background:radial-gradient(circle at 50% 44%,var(--vhaze) 0,transparent 46%);pointer-events:none}
@fl .lp-gl{position:absolute;left:19%;top:23%;width:62%;height:auto;fill:var(--vglow);filter:blur(1.1rem);transform:translateY(-3%) scale(1.1);transform-origin:50% 62%}
@fl .lp-art i{position:relative;z-index:1;display:block;width:62%;aspect-ratio:1.15;background:var(--tri);clip-path:polygon(50% 0,100% 100%,0 100%)}
@fl .lp-lines{list-style:none;display:flex;flex-direction:column;gap:var(--s3);justify-self:start;padding-left:min(30%,var(--s8))}
@fl .lp-lines li{color:var(--text);font-size:var(--t-md);font-weight:450;letter-spacing:-.02em}
@fl .lp-strip{display:flex;flex-wrap:nowrap;align-items:center;justify-content:space-between;gap:var(--s6);padding-bottom:var(--s6);overflow:hidden;list-style:none}
@fl .lp-strip li{flex:none;max-width:12rem;color:var(--text);font-size:var(--t-lg);font-weight:600;letter-spacing:-.04em;line-height:1.05}
@fl .lp-strip li:nth-child(2){font-size:var(--t-md);font-weight:800;letter-spacing:.12em;text-transform:uppercase}
@fl .lp-strip li:nth-child(3){font-size:var(--t-xl);font-weight:500;letter-spacing:-.05em}
@fl .lp-strip li:nth-child(4){font-size:var(--t-sm);font-weight:400;letter-spacing:.28em;text-transform:uppercase}
@fl .lp-strip li:nth-child(5){font-size:var(--t-md);font-weight:700;letter-spacing:-.03em}
@fl .lp-strip li:nth-child(6){font-size:var(--t-lg);font-weight:500;font-style:italic;letter-spacing:-.03em}
@fl .points.story{display:flex;flex-direction:column;gap:var(--sec)}
@fl .st{display:grid;grid-template-columns:repeat(12,minmax(0,1fr));gap:var(--s6) var(--s5);align-items:start}
@fl .st h2{grid-column:1/9;font-size:var(--t-h2);line-height:1}
@fl .st .lp-pic{grid-column:1/9;grid-row:2}
@fl .st aside{grid-column:10/13;grid-row:2;align-self:center}
@fl .st:nth-child(even) h2,@fl .st:nth-child(even) .lp-pic{grid-column:5/13}
@fl .st:nth-child(even) aside{grid-column:1/4}
@fl .lp-pic{aspect-ratio:2/1;overflow:hidden;border-radius:var(--r);background:var(--lw-bg);box-shadow:0 0 0 1px var(--line)}
@fl .lp-pic .lw{--u:1cqw;height:100%;border-radius:0}
@fl .lead{max-width:none;color:var(--lm);font-size:var(--t-xl);line-height:1.35;letter-spacing:-.04em}
@fl .lp-feat{list-style:none;display:flex;flex-direction:column;gap:var(--s2);margin-top:var(--s5);padding-top:var(--s4);border-top:1px solid var(--line);color:var(--text);font-size:var(--t-sm);line-height:1.4}
@fl .points:not(.story),@fl .plans{gap:var(--s5)}
@fl .points:not(.story) .pt{display:flex;flex-direction:column;gap:var(--s3);overflow:hidden;border-radius:var(--r);background:var(--bg);box-shadow:0 0 0 1px var(--line)}
@fl .points:not(.story) .pt .lp-pic{border-radius:0;box-shadow:none}
@fl .points:not(.story) .pt h3{padding-inline:var(--s5);font-size:var(--t-card);font-weight:400;letter-spacing:-.05em}
@fl .points:not(.story) .pt p{padding:0 var(--s5) var(--s5);color:var(--lm);font-size:var(--t-sm)}
@fl .points:not(.story) .pt h3:last-child{padding-bottom:var(--s5)}
@fl .plan{padding:var(--s5);border-radius:var(--r);background:var(--bg);box-shadow:0 0 0 1px var(--line)}
@fl .plan h3{font-size:var(--t-lg);font-weight:500;letter-spacing:-.02em}
@fl .price{font-size:var(--t-title);font-weight:400;letter-spacing:-.05em}
@fl .per,@fl .plan p{color:var(--lm);font-size:var(--t-sm)}
@fl .plan .btn.ghost{height:auto;min-height:2.5rem;margin-top:var(--s4);padding:var(--s2) var(--s4);border-radius:999px;font-size:var(--t-md);font-weight:500}
@fl .lp-head{padding-top:var(--s7)}
@fl .lp-head .lede{font-size:var(--t-lede)}
@fl .lp-close{display:flex;flex-direction:column;align-items:center;gap:var(--s6);text-align:center}
@fl .lp-close h2{max-width:14ch;font-size:var(--t-h2);line-height:1}
@fl .lp-foot{padding-top:var(--s6);border-top:1px solid var(--line)}
@fl .lp-foot .lp-links{justify-content:space-between}
@fl .lp-fine{margin-top:var(--s5)}
@container (max-width:56rem){@fl .lp-hrow{grid-template-columns:minmax(0,1fr);gap:var(--s5);padding-block:var(--s5);text-align:center}@fl .lp-hc{align-items:center}@fl .lp-art{order:-1;width:min(70%,16rem)}@fl .lp-lines{display:none}@fl .lede{max-width:28rem}@fl .st{grid-template-columns:minmax(0,1fr)}@fl .st h2,@fl .st .lp-pic,@fl .st aside,@fl .st:nth-child(even) h2,@fl .st:nth-child(even) .lp-pic,@fl .st:nth-child(even) aside{grid-column:1/-1;grid-row:auto}@fl .lp-pic .lw{--u:2.1cqw}}
@container (max-width:40rem){@fl .acts-row{flex-direction:column;align-items:stretch;width:100%}@fl .lp-hero .btn,@fl .lp-ring,@fl .lpb{width:100%;min-height:3rem}@fl .lp-hero .lede{font-family:var(--vmono);font-size:var(--t-md);letter-spacing:0}@fl .lp-foot .lp-links{flex-direction:column;align-items:flex-start}@fl .lp-strip{mask-image:linear-gradient(90deg,transparent,#000 8%,#000 92%,transparent)}}
`
