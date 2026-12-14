package ui

import (
	"fmt"
	"math"
	"strings"
)

func cosDeg(d int) float64 { return math.Cos(float64(d) * math.Pi / 180) }
func sinDeg(d int) float64 { return math.Sin(float64(d) * math.Pi / 180) }

// Cute is drawn after tines.com: a tinted cream page where everything is one ink (the primary): a giant centred headline,
// a serif line, a row of wordmarks, two mono pill buttons, then a lavender product window with flowers growing behind it.

func (c *mockCtx) cuteVars() string {
	th := c.th
	cb := mix(th.Background, th.Primary, .006)
	panel := mix(th.Background, th.Primary, .22)
	ink := fitOn(th.Primary, panel, th.Text, 4.5)
	hues := [4]string{th.Primary, th.Secondary, th.Accent, mix(th.Primary, th.Background, .5)}
	dim := fitOn(mix(th.Primary, th.Background, .35), panel, th.Text, 4.6)
	v := fmt.Sprintf(`;--cb:%s;--panel:%s;--ink:%s;--cmono:%s;--cserif:%s`, cb, panel, ink, monoStack, fontStacks["serif"])
	v += fmt.Sprintf(`;--fk0:%s;--fk1:%s;--fk2:%s;--fk3:%s;--fk4:%s`, th.Primary, mix(th.Primary, th.Background, .45), mix(th.Accent, th.Background, .25), th.Secondary, mix(th.Accent, th.Primary, .35))
	v += `;--lp:` + ink + `;--lt:` + fitOn(mix(th.Background, th.Primary, .5), cb, th.Text, 3.2)
	v += fmt.Sprintf(`;--lw-glint:%s`, mix(panel, th.Surface, .38))
	v += lwSkin(mix(th.Background, th.Primary, .06), "transparent", ink, dim, rgba(th.Primary, .16), th.Surface, panel, panel, th.Primary, hues)
	return v
}

func (c *mockCtx) cuteHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="lp-hero" data-k="hero">`)
	if s.Eyebrow != "" {
		next := ""
		if c.hasNext() {
			n := c.spec.Screens[c.idx+1]
			next = fmt.Sprintf(`<a class="lp-annl" href="%s" data-screen="%s">%s%s</a>`, esc(c.screenURL(n.ID)), esc(n.ID), esc(n.Name), iconArrow)
		}
		b.WriteString(`<p class="lp-ann"><span>` + esc(s.Eyebrow) + `</span>` + next + `</p>`)
	}
	b.WriteString(`<div class="lp-hl"><div class="lp-mas" aria-hidden="true">` + lpMascot() + `</div>`)
	fmt.Fprintf(&b, `<h1 class="display">%s</h1></div>%s`, esc(s.Headline), pText(s.Tagline, "lede"))
	if len(s.Items) > 0 {
		b.WriteString(cuteWordmarks(c))
	}
	if s.Cta != "" || c.hasNext() {
		b.WriteString(`<div class="acts-row">` + c.ctaButton("lg") + c.nextTo("link lp-ring", false) + `</div>`)
	}
	b.WriteString(`<div class="lp-bed"><svg class="lp-flw a" viewBox="0 0 560 220" preserveAspectRatio="xMaxYMax meet" aria-hidden="true">` + lpFlowerDefs() + lpCluster(0) + `</svg>` +
		`<div class="lp-vbar" aria-hidden="true"><span class="lp-vtag">` + esc(c.spec.Brand) + `</span><i class="lp-play"></i><em class="lp-trk"><i></i><i></i><i></i><i></i><i></i></em><time>0:01 / 2:23</time></div>` +
		`<div class="lp-win">` + c.lpWindow(0) + `</div>` +
		`<svg class="lp-flw b" viewBox="0 0 560 220" preserveAspectRatio="xMinYMin meet" aria-hidden="true">` + lpCluster(1) + `</svg></div></header>`)
	return b.String()
}

func cuteWordmarks(c *mockCtx) string {
	var b strings.Builder
	b.WriteString(`<ul class="lp-strip" data-k="strip">`)
	for _, it := range c.scr.Items[:min(len(c.scr.Items), 9)] {
		fmt.Fprintf(&b, `<li>%s</li>`, esc(it.Title))
	}
	b.WriteString(`</ul>`)
	return b.String()
}

// lpMascot is a small propeller bulb with a tangle of ink beneath it, the hero's little character.
func lpMascot() string {
	return `<svg viewBox="0 0 110 120" aria-hidden="true">` +
		`<path d="M55 8v16" style="fill:none;stroke:var(--ink);stroke-width:3;stroke-linecap:round"/><ellipse cx="38" cy="10" rx="20" ry="5" style="fill:var(--h1);stroke:var(--ink);stroke-width:2"/><ellipse cx="74" cy="10" rx="18" ry="4" style="fill:var(--h1);stroke:var(--ink);stroke-width:2"/>` +
		`<path d="M30 70c0-26 11-44 25-44s25 18 25 44z" style="fill:var(--surface);stroke:var(--ink);stroke-width:3;stroke-linejoin:round"/>` +
		`<circle cx="46" cy="54" r="5" style="fill:var(--ink)"/><circle cx="66" cy="54" r="5" style="fill:var(--ink)"/><path d="M48 66q8 7 16 0" style="fill:none;stroke:var(--ink);stroke-width:2.5;stroke-linecap:round"/>` +
		`<path d="M18 92c8-26 22-24 38-18s34-8 40 16c4 14-8 22-26 20s-20 8-36 6-22-6-16-24z" style="fill:var(--h0);stroke:var(--ink);stroke-width:2.5;stroke-linejoin:round"/>` +
		`<path d="M30 96c10-8 18 4 28-4M64 88c8-6 16 2 22 8" style="fill:none;stroke:var(--surface);stroke-width:2;stroke-linecap:round;opacity:.7"/></svg>`
}

// lpFlowerDefs are three flowers in a 100 unit box: petals take --fa, the heart --fb, every edge the ink.
func lpFlowerDefs() string {
	var daisy, pom, scallop strings.Builder
	for k := range 8 {
		fmt.Fprintf(&daisy, `<ellipse cx="50" cy="22" rx="11" ry="20" transform="rotate(%d 50 50)"/>`, k*45)
	}
	for k := range 12 {
		fmt.Fprintf(&pom, `<circle cx="%.1f" cy="%.1f" r="10"/>`, 50+38*cosDeg(k*30), 50+38*sinDeg(k*30))
	}
	for k := range 10 {
		fmt.Fprintf(&scallop, `<circle cx="%.1f" cy="%.1f" r="14"/>`, 50+33*cosDeg(k*36), 50+33*sinDeg(k*36))
	}
	st := `style="fill:var(--fa);stroke:var(--ink);stroke-width:2"`
	hb := `style="fill:var(--fb);stroke:var(--ink);stroke-width:2"`
	return `<defs>` +
		`<symbol id="lpf-daisy" viewBox="0 0 100 100"><g ` + st + `>` + daisy.String() + `</g><circle cx="50" cy="50" r="13" ` + hb + `/></symbol>` +
		`<symbol id="lpf-pom" viewBox="0 0 100 100"><g ` + st + `>` + pom.String() + `</g><circle cx="50" cy="50" r="24" ` + hb + `/><circle cx="50" cy="50" r="9" ` + st + `/></symbol>` +
		`<symbol id="lpf-scallop" viewBox="0 0 100 100"><g ` + st + `>` + scallop.String() + `</g><circle cx="50" cy="50" r="27" ` + hb + `/><circle cx="50" cy="50" r="11" ` + st + `/></symbol></defs>`
}

type lpBloom struct {
	sym     string
	x, y, s int
	a, b    int
}

// lpClusters place flowers on a 560 by 220 field: x, y of the centre, size, and the petal and heart colours (--fk0..4).
var lpClusters = [2][]lpBloom{
	{
		{"lpf-daisy", 120, 190, 70, 4, 1}, {"lpf-pom", 190, 176, 84, 1, 4}, {"lpf-scallop", 262, 196, 70, 0, 2}, {"lpf-pom", 330, 150, 88, 0, 4},
		{"lpf-daisy", 280, 120, 64, 2, 0}, {"lpf-scallop", 392, 120, 86, 1, 0}, {"lpf-daisy", 452, 168, 80, 4, 1}, {"lpf-pom", 512, 124, 80, 3, 0},
		{"lpf-scallop", 548, 186, 70, 0, 4}, {"lpf-daisy", 380, 196, 70, 2, 4}, {"lpf-pom", 430, 80, 64, 4, 2}, {"lpf-daisy", 340, 70, 54, 3, 1},
		{"lpf-scallop", 490, 60, 56, 2, 0}, {"lpf-daisy", 220, 212, 56, 0, 4},
	},
	{
		{"lpf-daisy", 40, 30, 60, 0, 2}, {"lpf-pom", 100, 50, 70, 1, 0}, {"lpf-scallop", 170, 34, 56, 4, 1}, {"lpf-daisy", 230, 52, 50, 3, 0},
		{"lpf-pom", 290, 30, 46, 0, 4}, {"lpf-scallop", 22, 90, 48, 1, 4}, {"lpf-daisy", 130, 100, 42, 2, 1},
	},
}

func lpCluster(i int) string {
	var b strings.Builder
	for _, f := range lpClusters[i] {
		fmt.Fprintf(&b, `<use href="#%s" x="%d" y="%d" width="%d" height="%d" style="--fa:var(--fk%d);--fb:var(--fk%d)"/>`, f.sym, f.x-f.s/2, f.y-f.s/2, f.s, f.s, f.a, f.b)
	}
	return b.String()
}

// cuteArt is the card's outline picture: three objects in the card's own hue.
func cuteArt(i int) string {
	var body string
	switch i % 3 {
	case 0:
		body = `<rect x="14" y="14" width="60" height="78" rx="6" style="fill:var(--hue);fill-opacity:.18"/><rect x="26" y="8" width="36" height="12" rx="6"/><path d="M24 36l28 14-14 26M24 62l20-26M50 30l-8 34" /><circle cx="24" cy="36" r="3"/><circle cx="52" cy="50" r="3"/><circle cx="38" cy="76" r="3"/>`
	case 1:
		body = `<ellipse cx="44" cy="52" rx="32" ry="38" style="fill:var(--hue);fill-opacity:.2"/><ellipse cx="44" cy="52" rx="22" ry="28"/><ellipse cx="44" cy="52" rx="10" ry="16"/><path d="M44 14V4M36 92l-6 14M52 92l6 14M24 106h40"/>`
	default:
		body = `<ellipse cx="30" cy="48" rx="20" ry="36" style="fill:var(--hue);fill-opacity:.18"/><ellipse cx="58" cy="48" rx="20" ry="36" style="fill:var(--hue);fill-opacity:.18"/><ellipse cx="30" cy="48" rx="10" ry="24"/><ellipse cx="58" cy="48" rx="10" ry="24"/><circle cx="44" cy="40" r="4"/><circle cx="44" cy="58" r="4"/>`
	}
	return `<svg viewBox="0 0 88 112" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">` + body + `</svg>`
}

func (c *mockCtx) cuteClosing() string {
	s := c.scr
	size := ""
	if len([]rune(s.Headline)) > 24 {
		size = " long"
	}
	return `<section class="lp-close` + size + `" data-k="closing"><h2>` + esc(s.Headline) + `</h2>` + pText(s.Tagline, "lede") + `<div class="acts-row">` + c.closingCta() + c.nextTo("link lp-ring", false) + `</div></section>`
}

const landingCuteCSS = `
@fl{--r:.75rem;--r-sm:.75rem;--r-phone:1.75rem;--t-h1:clamp(2.75rem,1.6rem + 3.6vw,4rem);--t-h2:clamp(2rem,1.2rem + 2.6vw,3rem);--t-card:clamp(1.75rem,1.2rem + 1.8vw,2.5rem);--t-lede:clamp(1.25rem,1rem + .8vw,1.5rem);--t-giant:clamp(3.5rem,1.5rem + 9vw,9rem);--sec:clamp(4.5rem,8vw,7rem);--tp:var(--s5);background:var(--cb);color:var(--ink)}
@fl .lp-tb{min-height:4.25rem;background:var(--cb)}
@fl .brand i{border-radius:50%;background:none;box-shadow:inset 0 0 0 2px var(--lp);color:var(--lp)}
@fl .brand span{color:var(--lp);font-size:var(--t-xl);font-weight:600;letter-spacing:-.04em}
@fl .lp-tb nav a,@fl .lp-next{color:var(--lp);font-size:var(--t-sm);font-weight:600}
@fl .lp-tb nav{margin-left:var(--s4)}
@fl .lp-next{padding:var(--s2) var(--s3);border-radius:999px}
@fl .lp-mn{padding-top:var(--s5)}
@fl h1,@fl h2{font-weight:400;letter-spacing:-.03em}
@fl .lp-hero{position:relative;display:flex;flex-direction:column;align-items:center;gap:var(--s4);text-align:center}
@fl .lp-ann{display:inline-flex;align-items:stretch;overflow:hidden;border-radius:999px;box-shadow:inset 0 0 0 1px var(--lp);background:var(--cb);color:var(--lp);font-size:var(--t-sm);font-weight:600}
@fl .lp-ann span{display:block;padding:var(--s2) var(--s3);font-family:var(--cmono);font-size:var(--t-xs);font-weight:700;letter-spacing:.1em;text-transform:uppercase}
@fl .lp-annl{display:inline-flex;align-items:center;gap:var(--s2);padding:var(--s2) var(--s3);border-left:1px solid var(--lp);color:var(--lp)}
@fl .lp-annl .ic{width:.75rem;height:.75rem}
@fl .lp-hl{position:relative;width:100%;margin-top:var(--s5)}
@fl .lp-mas{position:absolute;left:5%;top:-1.5rem;width:5.5rem;pointer-events:none}
@fl .lp-mas svg{display:block;width:100%;height:auto}
@fl h1.display{max-width:min(100%,60rem);margin:0 auto;font-size:var(--t-h1);line-height:1.05;color:var(--lp)}
@fl .lede{max-width:50rem;margin-top:var(--s2);color:var(--lp);font-family:var(--cserif);font-size:var(--t-lede);line-height:1.3;font-weight:400}
@fl .lp-strip{width:calc(100% + var(--gutter) * 2);margin-inline:calc(var(--gutter) * -1);padding-inline:var(--gutter);flex-wrap:nowrap;align-items:center;justify-content:space-between;gap:var(--s7);margin-top:var(--s4);overflow:hidden;mask-image:linear-gradient(90deg,transparent,#000 6%,#000 94%,transparent)}
@fl .lp-strip li{flex:none;max-width:12rem;color:var(--lp);font-size:var(--t-xl);font-weight:700;letter-spacing:-.04em;line-height:1}
@fl .lp-strip li:nth-child(2n){font-family:var(--cserif);font-style:italic;font-weight:400;letter-spacing:-.02em}
@fl .lp-strip li:nth-child(3n){font-family:var(--cmono);font-size:var(--t-md);font-weight:700;letter-spacing:.04em;text-transform:uppercase}
@fl .lp-strip li:nth-child(4n){font-weight:800;letter-spacing:-.05em}
@fl .acts-row{justify-content:center;gap:var(--s3);margin-top:var(--s2)}
@fl .lp-hero .btn,@fl .lp-head .btn,@fl .lpb{height:auto;min-height:2.25rem;padding:var(--s2) var(--s5);border-radius:999px;background:var(--primary);color:var(--on-p);font-family:var(--cmono);font-size:var(--t-sm);font-weight:700;letter-spacing:.04em;text-transform:uppercase}
@fl .lp-ring{min-height:2.25rem;padding:var(--s2) var(--s5);font-family:var(--cmono);font-size:var(--t-sm);font-weight:700;letter-spacing:.04em;text-transform:uppercase;box-shadow:inset 0 0 0 2px var(--lp)}
@fl .lp-bed{position:relative;width:100%;margin-top:var(--s5)}
@fl .lp-flw{position:absolute;z-index:0;pointer-events:none;overflow:visible}
@fl .lp-flw.a{right:6%;bottom:calc(100% - 2.75rem);width:40%;height:auto;aspect-ratio:560/220}
@fl .lp-flw.b{left:2%;bottom:-3.5rem;width:28%;height:auto;aspect-ratio:560/220;z-index:2}
@fl .lp-vbar{position:relative;z-index:1;display:flex;align-items:center;gap:var(--s4);margin-inline:var(--s5);padding:var(--s3) var(--s4);border-radius:var(--r) var(--r) 0 0;background:var(--lw-bg);box-shadow:inset 0 0 0 1px var(--lw-line);color:var(--ink);font-family:var(--cmono);font-size:var(--t-xs)}
@fl .lp-vtag{position:absolute;left:var(--s4);top:calc(var(--s3) * -1);max-width:70%;overflow:hidden;white-space:nowrap;padding:var(--s1) var(--s3);border-radius:999px;background:var(--primary);color:var(--on-p);font-weight:700;letter-spacing:.1em;text-transform:uppercase}
@fl .lp-play{width:0;height:0;margin-top:var(--s2);border-left:.5rem solid var(--ink);border-block:.3rem solid transparent}
@fl .lp-trk{flex:1;display:flex;gap:2px;margin-top:var(--s2)}
@fl .lp-trk i{flex:1;height:4px;border-radius:2px;background:var(--lw-line)}
@fl .lp-trk i:first-child{background:var(--lw-c3)}
@fl .lp-bed time{margin-top:var(--s2)}
@fl .lp-win{position:relative;z-index:1}
@fl .lp-win .lw{--u:1cqw;min-height:46cqw;padding:calc(var(--u)*.9);border-radius:calc(var(--u)*2.4);background:var(--lw-bg);box-shadow:0 0 0 1px var(--lw-line),0 1.5rem 3rem -1rem var(--lw-line)}
@fl .lp-win .lw-bar{order:2;border:0;padding:calc(var(--u)*1) calc(var(--u)*1.6);flex-direction:row-reverse}
@fl .lp-win .lw-bar i{width:calc(var(--u)*2);height:calc(var(--u)*2);background:var(--lw-c3);opacity:.5}
@fl .lp-win .lw-bar i:last-of-type{background:var(--lw-c1);opacity:1}
@fl .lp-win .lw-t{margin-right:auto;margin-left:0;color:var(--lw-fg);font-size:calc(var(--u)*1.2);font-weight:600}
@fl .lp-win .lw-bar{position:absolute;top:calc(var(--u)*1);left:calc(var(--u)*17);right:calc(var(--u)*1.6);z-index:2}
@fl .lp-win .lw-body{border-radius:inherit}
@fl .lp-win .lw-side{border:0;padding:calc(var(--u)*1.2) calc(var(--u)*1)}
@fl .lp-win .lw-body{grid-template-columns:calc(var(--u)*16) minmax(0,1fr)}
@fl .lp-win .lw-main{border-radius:calc(var(--u)*1.6);overflow:hidden}
@fl .lp-win .lw-seg{background:var(--lw-card);box-shadow:0 0 0 1px var(--lw-line)}
@fl .lp-win .lw-seg b{background:var(--lw-card);box-shadow:none}
@fl .lp-win .lw-nav li{font-size:calc(var(--u)*1.15)}
@fl .lp-win .lw-nav li.on{background:var(--lw-line)}
@fl .lp-win .lw-hero{place-items:start center;min-height:calc(var(--u)*25);margin:calc(var(--u)*-1.4) calc(var(--u)*-1.4) 0;border-radius:0;padding-top:calc(var(--u)*4);background:radial-gradient(circle calc(var(--u)*9) at 9% 46%,var(--lw-glint) 0 99%,transparent 100%),radial-gradient(circle calc(var(--u)*9) at 30% 8%,var(--lw-glint) 0 99%,transparent 100%),radial-gradient(circle calc(var(--u)*9) at 70% 12%,var(--lw-glint) 0 99%,transparent 100%),radial-gradient(circle calc(var(--u)*9) at 94% 50%,var(--lw-glint) 0 99%,transparent 100%),var(--lw-wash)}
@fl .lp-win .lw-art i{width:calc(var(--u)*11);height:calc(var(--u)*11);margin-bottom:calc(var(--u)*-5)}
@fl .lp-win .lw-art i:nth-child(odd){width:calc(var(--u)*9)}
@fl .lp-win .lw-table{margin-top:calc(var(--u)*-3);position:relative}
@fl .lp-win .lw-th{display:none}
@fl .points,@fl .plans{gap:var(--s5)}
@fl .pt,@fl .plan{--hue:var(--h0);display:flex;flex-direction:column;gap:var(--s3);padding:var(--tp);border:1px solid var(--hue);border-radius:var(--r);color:var(--hue);text-align:left}
@fl .pt:nth-child(6n+2),@fl .plan:nth-child(6n+2){--hue:var(--h1)}
@fl .pt:nth-child(6n+3),@fl .plan:nth-child(6n+3){--hue:var(--h2)}
@fl .pt:nth-child(6n+4),@fl .plan:nth-child(6n+4){--hue:var(--h3)}
@fl .pt:nth-child(6n+5),@fl .plan:nth-child(6n+5){--hue:var(--h4)}
@fl .pt:nth-child(6n+6),@fl .plan:nth-child(6n+6){--hue:var(--h5)}
@fl .pt{min-height:20rem}
@fl .lpm{display:block;width:4rem;margin-bottom:var(--s5);color:var(--hue)}
@fl .lpm svg{display:block;width:100%;height:auto}
@fl .pt h3{margin-top:auto;font-family:var(--cserif);font-size:var(--t-card);font-weight:400;line-height:1;letter-spacing:-.02em}
@fl .pt .lp-meta{padding-top:var(--s3);border-top:1px solid var(--hue);font-family:var(--cmono);font-size:var(--t-sm);font-weight:700}
@fl .pt p:not(.lp-meta){padding-top:var(--s3);color:var(--hue);font-size:var(--t-md);font-weight:500;line-height:1.4}
@fl .pt p:first-of-type:not(.lp-meta){border-top:1px solid var(--hue)}
@fl .plan h3{font-family:var(--cserif);font-size:var(--t-xl);font-weight:400}
@fl .price{font-family:var(--cserif);font-size:var(--t-title);font-weight:400}
@fl .per,@fl .plan p{color:var(--hue);font-size:var(--t-md);font-weight:500}
@fl .plan .btn.ghost{height:auto;min-height:2.25rem;margin-top:var(--s3);padding:var(--s2) var(--s4);border-radius:999px;box-shadow:inset 0 0 0 1px var(--hue);color:var(--hue);font-family:var(--cmono);font-size:var(--t-sm);font-weight:700;text-transform:uppercase}
@fl .lp-head{align-items:center;text-align:center}
@fl .lp-head h1{color:var(--lp);font-weight:400}
@fl .lp-head .lede{color:var(--lp);font-family:var(--cserif);font-size:var(--t-lede);font-weight:400}
@fl .lp-close{display:flex;flex-direction:column;align-items:center;gap:var(--s5);text-align:center}
@fl .lp-close h2{max-width:11ch;font-size:var(--t-giant);line-height:.95;color:var(--lt)}
@fl .lp-close.long h2{max-width:16ch;font-size:var(--t-h1);line-height:1.02}
@fl .lp-close .lede{color:var(--lp);font-family:var(--cserif)}
@fl .lp-foot{padding-top:var(--s6);border-top:1px solid var(--line)}
@fl .lp-foot .lp-links{justify-content:space-between}
@fl .lp-foot nav a{color:var(--lp);font-weight:600}
@fl .lp-fine{margin-top:var(--s5)}
@container (max-width:56rem){@fl .lp-mas{display:none}@fl .lp-bed{width:100%}@fl .lp-flw.a{right:0;width:44%;bottom:calc(100% - 3rem)}@fl .lp-flw.b{display:none}}
@container (max-width:44rem){@fl .lp-win .lw-body{grid-template-columns:minmax(0,1fr)}@fl .lp-win .lw-bar{left:calc(var(--u)*2)}}
@container (max-width:40rem){@fl .pt{min-height:0}@fl .lp-hero .btn,@fl .lp-ring{padding-inline:var(--s4)}@fl .acts-row{flex-wrap:nowrap}@fl .lp-vbar{margin-inline:var(--s3)}@fl .lp-win .lw-bar{left:calc(var(--u)*2)}@fl .lp-win .lw{--u:2.4cqw;min-height:0}@fl .lp-win .lw-hero{min-height:calc(var(--u)*24)}@fl .lp-foot .lp-links{flex-direction:column;align-items:flex-start}}
`
