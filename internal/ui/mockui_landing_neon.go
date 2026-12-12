package ui

import (
	"fmt"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Neon is drawn after cloudflare.com (design/mock-references/landing.md): a white page and a plain nav, then ONE full-bleed
// rounded plate in the primary colour: a dotted texture over it, a pale sun on its foot, a huge centred headline, a pill.

func lpMark(i int) string {
	var shape string
	switch i % 4 {
	case 0:
		shape = `<circle cx="14" cy="14" r="10"/><circle cx="14" cy="14" r="4"/>`
	case 1:
		shape = `<rect x="4" y="4" width="20" height="20" rx="4"/><path d="M4 12h20"/>`
	case 2:
		shape = `<path d="M14 4l11 20H3z"/>`
	default:
		shape = `<path d="M14 3l10 6v10l-10 6-10-6V9z"/>`
	}
	return `<svg viewBox="0 0 28 28" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round" aria-hidden="true">` + shape + `</svg>`
}

func (c *mockCtx) neonHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="lp-plate lp-hero" data-k="hero">` + c.eyebrowTag())
	fmt.Fprintf(&b, `<h1 class="display">%s</h1>%s`, esc(s.Headline), pText(s.Tagline, "lede"))
	if s.Cta != "" {
		b.WriteString(`<div class="acts-row">` + c.ctaButton("lg") + `</div>`)
	}
	b.WriteString(`</header>`)
	return b.String()
}

// neonMap is the brand at the centre of a dotted field and the screen's own items around it: the reference's diagram band.
func (c *mockCtx) neonMap() string {
	items := c.scr.Items
	if len(items) < 2 {
		return ""
	}
	var l, r strings.Builder
	for i, it := range items[:min(len(items), 6)] {
		dst := &l
		if i%2 == 1 {
			dst = &r
		}
		fmt.Fprintf(dst, `<li><span class="lpm">%s</span><b>%s</b></li>`, lpMark(i), esc(it.Title))
	}
	return `<section class="lp-map" data-k="map" aria-hidden="true">` + lpHandles +
		`<ul class="nm-col">` + l.String() + `</ul><div class="nm-hub"><i></i><b>` + esc(c.spec.Brand) + `</b></div><ul class="nm-col r">` + r.String() + `</ul></section>`
}

func (c *mockCtx) neonClosing() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<section class="lp-plate lp-close" data-k="closing"><div class="lp-ct">`)
	fmt.Fprintf(&b, `<h2>%s</h2>%s<div class="acts-row">%s%s</div></div>`, esc(s.Headline), pText(s.Tagline, "lede"), c.closingCta(), c.nextTo("link lp-ring", false))
	b.WriteString(`<ul class="lp-fs">`)
	for _, it := range s.Items[:min(len(s.Items), 4)] {
		fmt.Fprintf(&b, `<li>%s</li>`, esc(it.Title))
	}
	b.WriteString(`</ul></section>`)
	return b.String()
}

// neonVars: the plate's text colour is white where white reads at 3:1 (a 56px headline is large text) and the lede then grows
// to large text too; otherwise it is ink. The sun is the primary washed almost to white.
func (c *mockCtx) neonVars() string {
	th := c.th
	fg, lede := readableOn(th.Primary), "var(--t-lg)"
	if wc := contrastWhite(th.Primary); wc >= 3 {
		fg = "#ffffff"
		if wc < 4.5 {
			lede = "var(--t-xl)"
		}
	}
	sun := mix(th.Primary, "#ffefb0", .97)
	return fmt.Sprintf(`;--nfg:%s;--nlede:%s;--sun:%s;--sun-a:%s;--sun-b:%s;--dot:%s;--glow:%s;--ln:%s`,
		fg, lede, sun, rgba(sun, .62), rgba(sun, 0), rgba(mix(th.Primary, "#ffffff", .75), .7), rgba(mix(th.Primary, "#ffffff", .5), .32), rgba(readableOn(th.Primary), .6))
}

func contrastWhite(hex string) float64 { return rolecontext.Contrast("#ffffff", hex) }

const landingNeonCSS = `
@fl{--r:1rem;--r-sm:.375rem;--t-h1:clamp(2.5rem,1.5rem + 3.2vw,4rem);--t-h2:clamp(2rem,1.4rem + 2vw,3rem);--t-card:var(--t-lg);--t-lede:var(--nlede);--sec:clamp(4rem,8vw,5rem)}
@fl .lp-tb{min-height:4.5rem;border-bottom:1px dashed var(--line)}
@fl .brand i{width:1.9rem;height:1.15rem;border-radius:999px 999px .125rem .125rem;background:var(--primary);color:transparent;font-size:0}
@fl .brand span{font-size:var(--t-md);font-weight:800;letter-spacing:.2em;text-transform:uppercase}
@fl .lp-tb nav{margin-inline:auto}
@fl .lp-tb nav a{color:var(--lm);font-size:var(--t-md);font-weight:400}
@fl .lp-tb nav a.on{color:var(--text)}
@fl .lp-next{min-height:2.375rem;padding:var(--s2) var(--s4);border-radius:999px;box-shadow:inset 0 0 0 1px var(--line);color:var(--text);font-weight:500}
@fl .lp-mn{padding-top:var(--s2)}
@fl h1,@fl h2{font-weight:500;letter-spacing:-.025em}
@fl .lp-plate{position:relative;isolation:isolate;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:var(--s5);min-height:clamp(34rem,calc(100svh - 5rem),52rem);margin-inline:calc(var(--gutter) * -1 + var(--s2));padding:var(--s8) var(--gutter);border-radius:var(--r);background:radial-gradient(ellipse 17rem 6rem at 50% 101%,var(--sun) 0,var(--sun) 66%,var(--sun-b) 100%),radial-gradient(ellipse 36rem 14rem at 50% 102%,var(--sun-a) 0,var(--sun-b) 100%),radial-gradient(ellipse 60% 55% at 50% 52%,var(--glow) 0,transparent 75%),var(--primary);box-shadow:inset 1px 6px 6px rgba(255,255,255,.2);color:var(--nfg);text-align:center;overflow:hidden}
@fl .lp-plate::before{content:"";position:absolute;inset:0;z-index:-1;background:radial-gradient(var(--dot) .55px,transparent 1.1px) 0 0/5px 5px;mask-image:radial-gradient(ellipse 80% 75% at 50% 62%,#000 15%,transparent 80%)}
@fl h1.display{max-width:19ch;margin:0;font-size:var(--t-h1);line-height:.99}
@fl .lede{max-width:36rem;color:inherit;font-size:var(--t-lede);line-height:1.2}
@fl .lp-plate .lp-tag{padding:var(--s1) var(--s3);border-radius:999px;box-shadow:inset 0 0 0 1px var(--on-p);color:var(--on-p)}
@fl .lp-plate .acts-row{justify-content:center;gap:var(--s2);margin-top:var(--s4)}
@fl .lp-plate .btn,@fl .lp-plate .lpb{height:auto;min-height:3.125rem;padding:var(--s3) var(--s5);border-radius:999px;background:var(--bg);color:var(--text);font-size:var(--t-md);font-weight:500}
@fl .lp-plate .lp-ring{min-height:3.125rem;padding:var(--s3) var(--s5);color:var(--on-p);box-shadow:inset 0 0 0 1px var(--ln)}
@fl .lp-map{position:relative;display:grid;grid-template-columns:minmax(0,1fr) auto minmax(0,1fr);align-items:center;gap:var(--s7);padding:var(--s8) var(--s7);border:1px solid var(--line);background:var(--surface) radial-gradient(var(--line) 1px,transparent 1.4px) 0 0/16px 16px}
@fl .nm-col{list-style:none;display:flex;flex-direction:column;align-items:flex-end;gap:var(--s5)}
@fl .nm-col.r{align-items:flex-start}
@fl .nm-col li{position:relative;display:flex;align-items:center;gap:var(--s3);padding:var(--s3) var(--s4);border-radius:var(--r-sm);background:var(--bg);box-shadow:0 0 0 1px var(--line);font-size:var(--t-md);font-weight:500}
@fl .nm-col.r li{flex-direction:row-reverse;justify-content:flex-end;text-align:right}
@fl .nm-col li::after{content:"";position:absolute;top:50%;left:100%;width:var(--s7);border-top:1px dashed var(--primary)}
@fl .nm-col.r li::after{left:auto;right:100%}
@fl .nm-col .lpm{flex:none;color:var(--lg)}
@fl .nm-col .lpm svg{width:1.25rem;height:1.25rem;display:block}
@fl .nm-hub{display:flex;flex-direction:column;align-items:center;gap:var(--s3);padding:var(--s5) var(--s6);border-radius:var(--r);background:var(--primary);color:var(--on-p);box-shadow:0 0 0 .5rem var(--bg),0 0 0 calc(.5rem + 1px) var(--primary);text-align:center}
@fl .nm-hub i{width:2.5rem;height:1.5rem;border-radius:999px 999px .125rem .125rem;background:var(--on-p)}
@fl .nm-hub b{font-size:var(--t-lg);font-weight:500}
@fl .lp-cells{position:relative}
@fl .lp-hd{position:absolute;z-index:1;width:var(--s2);height:var(--s2);background:var(--bg);border:1px solid var(--line)}
@fl .lp-hd.a{top:-4px;left:-4px}
@fl .lp-hd.b{top:-4px;right:-4px}
@fl .lp-hd.c{bottom:-4px;left:-4px}
@fl .lp-hd.d{right:-4px;bottom:-4px}
@fl .lp-map>.lp-hd.a{top:-4px;left:-4px}
@fl .points,@fl .plans{gap:0;border-right:1px solid var(--line);border-bottom:1px solid var(--line)}
@fl .pt,@fl .plan{display:flex;flex-direction:column;align-items:flex-start;gap:var(--s3);padding:var(--s6);border-top:1px solid var(--line);border-left:1px solid var(--line)}
@fl .lpm{color:var(--lg)}
@fl .lpm svg{width:1.75rem;height:1.75rem}
@fl .pt h3,@fl .plan h3{font-size:var(--t-card);font-weight:500;line-height:1.2;letter-spacing:-.025em}
@fl .pt p,@fl .plan p{color:var(--lm);font-size:var(--t-md)}
@fl .price{font-size:var(--t-title);font-weight:500;letter-spacing:-.025em}
@fl .per{color:var(--lm);font-size:var(--t-sm)}
@fl .plan .btn.ghost{height:auto;min-height:2.375rem;margin-top:var(--s4);padding:var(--s2) var(--s4);border-radius:999px;font-size:var(--t-md);font-weight:500}
@fl .lp-head{align-items:center;padding-top:var(--s7);text-align:center}
@fl .lp-head .lede{color:var(--lm);font-size:var(--t-lg)}
@fl .lp-head .lp-tag{padding:var(--s1) var(--s3);border-radius:999px;box-shadow:inset 0 0 0 1px var(--line);color:var(--lm)}
@fl .lp-head .btn{height:auto;min-height:3.125rem;padding:var(--s3) var(--s5);border-radius:999px;font-size:var(--t-md);font-weight:500}
@fl .lp-close{justify-content:space-between;gap:var(--s7);min-height:34rem;padding:var(--s8) 0 0}
@fl .lp-ct{flex:1;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:var(--s5);padding:0 var(--gutter)}
@fl .lp-close h2{max-width:20ch;font-size:var(--t-h1);line-height:1}
@fl .lp-fs{list-style:none;display:flex;flex-wrap:wrap;justify-content:center;gap:var(--s2) var(--s7);width:100%;padding:var(--s4) var(--gutter);border-top:1px solid var(--ln);color:var(--on-p);font-size:var(--t-lg)}
@fl .lp-foot{padding-top:var(--s6);border-top:1px dashed var(--line)}
@fl .lp-foot .lp-links{justify-content:space-between}
@fl .lp-fine{margin-top:var(--s5)}
@container (max-width:56rem){@fl .lp-map{grid-template-columns:minmax(0,1fr);gap:var(--s5);padding:var(--s6) var(--s5)}@fl .nm-col li::after{display:none}@fl .nm-hub{order:-1;justify-self:center}@fl .nm-col,@fl .nm-col.r{align-items:stretch}@fl .nm-col.r li{flex-direction:row;justify-content:flex-start;text-align:left}}
@container (max-width:40rem){@fl .lp-plate{align-items:flex-start;gap:var(--s5);min-height:min(38rem,calc(100svh - 5rem));margin-inline:calc(var(--gutter) * -1 + var(--s1));padding:var(--s7) var(--s5) var(--s8);border-radius:.75rem;text-align:left}@fl h1.display{font-size:var(--t-h1);font-weight:600;line-height:.99}@fl .lp-plate .acts-row{align-self:stretch;flex-direction:column;align-items:stretch;margin-top:var(--s4)}@fl .lp-plate .btn,@fl .lp-plate .lpb,@fl .lp-plate .lp-ring{width:100%;border-radius:.75rem}@fl .lp-close{padding-top:var(--s7)}@fl .lp-ct{align-items:flex-start;padding-inline:var(--s5)}@fl .lp-fs{justify-content:flex-start;padding-inline:var(--s5)}@fl .lp-head{align-items:flex-start;text-align:left}}
`
