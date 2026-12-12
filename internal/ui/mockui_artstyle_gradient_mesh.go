package ui

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Gradient mesh (Stripe's hero, Framer's launch pages): a clean light page with thin hairlines, a solid dark headline, and one soft
// multi-colour mesh behind the top right corner of the first screen, made of four radial gradients in the project's own hues; a white
// card with a hairline and a soft shadow floats over the mesh as the product. The mesh is the only colour field on the page and appears
// once; copy sits where the mesh has faded, and every mesh tone is light enough for the ink on it. Recipe: design/mock-references/art-styles.md
// section 5, "Dimensional".

func init() {
	registerStyle(artStyle{
		ID:     "gradient-mesh",
		Tokens: gmTokens,
		CSS:    gmCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   gmLandingHero,
			"shop":      gmShopHero,
			"countdown": gmCountdownHero,
			"blog":      gmBlogHero,
			"portfolio": gmPortfolioHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "not the style's: the plain flavours the page is forced into draw their own chevrons (accordion carets, pager, filter menu, nav glyphs); no hero, button or link of this style adds an arrow",
			slopTilt:   "not the style's: the shop's product drawings and the blog's and portfolio's plate art carry rotated shapes in the template's own inline SVG; the style's CSS rotates nothing and its own markup draws no rotated element",
		},
	})
}

// ---------- tokens ----------

// gmTokens: a clean light ground and a white panel, the project's ink as the pill button (the recipe's dark ink pill), and four mesh tones
// made of the project's three hues and one turned 50 degrees from the primary, each at the lightness where the ink reads on it at 4.5:1
// or more. Ink and Muted hold on the ground, the panel and all four tones, so any copy that sits on the mesh is readable.
func gmTokens(th rolecontext.MockTheme) styleTokens {
	var t styleTokens
	t.Bg = mix(th.Background, "#ffffff", .55)
	t.Surface = "#ffffff"
	hue := func(hex string, fallback float64) float64 {
		if h, s, _ := hslOf(hex); s >= .18 {
			return h
		}
		return fallback
	}
	// a mesh is several colours: the project's own hues in turn, and a hue within a tenth of a turn of one already in it is turned away
	// to a third, a half and a sixth of the wheel from the primary
	hues := []float64{hue(th.Primary, .72)}
	turn := []float64{.33, .62, .16}
	for i, hex := range []string{th.Secondary, th.Accent, th.Primary} {
		h := hue(hex, hues[0]+turn[i])
		if i == 2 {
			h = hues[0] + turn[2]
		}
		for _, o := range hues {
			if d := math.Abs(math.Mod(h-o+1.5, 1) - .5); d < .09 {
				h = hues[0] + turn[i]
				break
			}
		}
		hues = append(hues, h)
	}
	var mesh [4]string
	for i, h := range hues {
		mesh[i] = hexOfHSL(h-math.Floor(h), 1, .76)
	}
	grounds := []string{t.Bg, t.Surface, mesh[0], mesh[1], mesh[2], mesh[3]}
	t.Ink = holdOn(th.Text, 12, grounds...)
	t.Muted = holdOn(th.Muted, styleTextRatio, grounds...)
	t.Line = mix(t.Bg, t.Ink, .12)
	t.Action, t.OnAction = t.Ink, t.Bg
	t.A1, t.A2, t.A3 = mesh[0], mesh[1], mesh[2]
	link := th.Primary
	t.Link = holdOn(link, styleTextRatio, grounds...) // a link can sit on the mesh too
	t = t.finish()
	t.OnAction = labelOn(t.Action)
	t.Extra = map[string]string{"m1": mesh[0], "m2": mesh[1], "m3": mesh[2], "m4": mesh[3], "wash": mix(t.Bg, t.Ink, .04)}
	return t
}

// ---------- the project's own words ----------

var gmNumberRe = regexp.MustCompile(`[$€£]?\d[\d:.,]*%?`)

type gmFacts struct {
	Big, Unit, Cap string
	Rows           []string
}

// gmFactsOf is what the floating card says, taken from the screen: the first short number in the items with the word after it, captioned
// by the eyebrow or the item it came from, then up to three item titles as rows. With no number the card says the brand. Nothing is invented.
func gmFactsOf(c *mockCtx) gmFacts {
	s := c.scr
	f := gmFacts{Big: c.spec.Brand, Cap: s.Eyebrow}
	from := ""
	for _, it := range s.Items {
		for _, src := range []string{it.Meta, it.Text, it.Title} {
			m := gmNumberRe.FindStringIndex(src)
			if m == nil {
				continue
			}
			f.Big = src[m[0]:m[1]]
			if rest := strings.Fields(src[m[1]:]); len(rest) > 0 {
				if u := strings.TrimRight(rest[0], ",.;:"); utf8.RuneCountInString(u) <= 8 && !strings.ContainsAny(u, "0123456789$€£") && u != "per" {
					f.Unit = u
				}
			}
			from = it.Title
			break
		}
		if from != "" {
			break
		}
	}
	if f.Big != c.spec.Brand && f.Cap == "" {
		f.Cap = from
	}
	for _, it := range s.Items {
		if t := strings.TrimSpace(it.Title); t != "" && len(f.Rows) < 3 {
			f.Rows = append(f.Rows, t)
		}
	}
	return f
}

// gmLine is a falling line with a soft area under it, in the card; the wobble comes from the brand's seed.
func gmLine(seed uint32) string {
	var pts strings.Builder
	for i := range 9 {
		y := 44 - 28*float64(i)/8 + seedFloat(seed, fmt.Sprint("gm", i), -7, 7)
		fmt.Fprintf(&pts, "%d,%.0f ", 4+i*19, min(max(y, 6), 50))
	}
	return `<svg viewBox="0 0 160 56" preserveAspectRatio="none" aria-hidden="true"><polygon class="a" points="4,56 ` + pts.String() + `156,56"/><polyline class="l" points="` + strings.TrimSpace(pts.String()) + `"/></svg>`
}

// ---------- heroes ----------

func gmKick(t string) string {
	if strings.TrimSpace(t) == "" {
		return ""
	}
	return `<p class="gm-kick">` + esc(t) + `</p>`
}

// gmCard is the white floating card: the number, its caption, the line and up to three rows of the project's own item titles.
func gmCard(c *mockCtx) string {
	f := gmFactsOf(c)
	var b strings.Builder
	b.WriteString(`<div class="gm-card" aria-hidden="true"><p class="gm-brand">` + esc(c.spec.Brand) + `</p><p class="gm-big">` + esc(f.Big))
	if f.Unit != "" {
		b.WriteString(`<small>` + esc(f.Unit) + `</small>`)
	}
	b.WriteString(`</p>`)
	if f.Cap != "" {
		b.WriteString(`<p class="gm-note">` + esc(f.Cap) + `</p>`)
	}
	b.WriteString(gmLine(brandSeed(c.spec.Brand)))
	if len(f.Rows) > 0 {
		b.WriteString(`<ul class="gm-rows">`)
		for _, r := range f.Rows {
			b.WriteString(`<li><i></i>` + esc(r) + `</li>`)
		}
		b.WriteString(`</ul>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

func gmLandingHero(c *mockCtx) string {
	s := c.scr
	return `<header class="lp-hero gm-hero" data-k="hero"><div class="gm-copy">` + gmKick(s.Eyebrow) + `<h1 class="display">` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "lede") + c.ctaButton("lg") + `</div>` + gmCard(c) + `</header>`
}

// gmShopHero: the headline and its line on the mesh, the cart as a hairline link (no arrow), as the house look has it.
func gmShopHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="sp gm-sp" data-k="header"><div class="gm-copy"><h1>` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "sub"))
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(c.screenLink("link gm-go", cart, `<span>`+esc(s.Cta)+`</span>`+iconBagAdd))
		} else {
			b.WriteString(`<span class="link gm-go"><span>` + esc(s.Cta) + `</span>` + iconBagAdd + `</span>`)
		}
	}
	b.WriteString(`</div></header>`)
	return b.String()
}

// gmCountdownHero: the headline and the date on the mesh, the four units as four white cells separated by hairlines.
func gmCountdownHero(c *mockCtx) string {
	s := c.scr
	l, t := c.cdLook(), c.countdownTarget()
	h1, ledes := c.cdNames()
	var b strings.Builder
	b.WriteString(`<header class="cd-mast gm-cd" data-k="hero"><div class="gm-copy">` + gmKick(s.Eyebrow) + h1)
	for _, lede := range ledes {
		b.WriteString(pText(lede, "lede"))
	}
	b.WriteString(`<p class="gm-date">` + esc(t.Format("2 January 2006")))
	if place(s.Tagline) {
		b.WriteString(` · ` + esc(s.Tagline))
	}
	b.WriteString(`</p>`)
	if len(s.Items) > 0 {
		b.WriteString(`<a class="cd-begin gm-begin" href="#schedule">Begin</a>`)
	}
	b.WriteString(`</div>` + c.cdClock(l, t) + `</header>`)
	return b.String()
}

func gmBlogHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="bh gm-bh" data-k="header"><div class="gm-copy">` + gmKick(s.Eyebrow) + `<h1>` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "lede"))
	if featured := blogFlavour(c.spec.Mood) == flPaper && len(s.Items) >= 3; !featured && s.Cta != "" {
		b.WriteString(`<div class="acts-row"><button type="button" class="btn ghost chip">` + esc(s.Cta) + `</button></div>`)
	}
	b.WriteString(`</div></header>`)
	return b.String()
}

func gmPortfolioHero(c *mockCtx) string {
	s := c.scr
	return `<header class="pfh gm-bh" data-k="header"><div class="gm-copy">` + gmKick(s.Eyebrow) + `<h1 class="display">` + esc(s.Headline) + `</h1><div class="pfd">` + pText(s.Tagline, "cnt") + ghostIf(s.Cta) + `</div></div></header>`
}

// ---------- the stylesheet ----------

func gmCSS(c *mockCtx) string {
	css := gmBaseCSS + gmLandingCSS + gmShopCSS + gmCountdownCSS + gmContentCSS + gmToolsCSS
	return strings.NewReplacer(
		"@SANS", fontStacks["sans"],
		"@L", "@st .app[data-fl]", "@S", "@st .app.shop[data-flavour]", "@C", "@st .app.cd[data-look]",
		"@B", "@st .app .bp", "@P", "@st .app .ps", "@D", "@st .app[data-shell]", "@X", "@st .app.px", "@A", "@st .app",
	).Replace(css)
}

// gmBaseCSS holds the one mesh (drawn once, on the app's top right, under the first screen), the hairline vocabulary and the white card.
const gmBaseCSS = `
@st{--font:@SANS;--ui:@SANS;--r:.875rem;--r-sm:.5rem;--wide:72rem;--field:var(--st-wash);--glass:transparent;--on-p:var(--st-on-action);--gm-card:0 .5rem 1.5rem rgba(0,0,0,.06),0 .0625rem .1875rem rgba(0,0,0,.05);--gm-mesh:radial-gradient(at 34% 50%,var(--st-m1) 0,transparent 52%),radial-gradient(at 86% 8%,var(--st-m2) 0,transparent 50%),radial-gradient(at 62% 92%,var(--st-m3) 0,transparent 54%),radial-gradient(at 100% 56%,var(--st-m4) 0,transparent 48%);color-scheme:light}
@A{position:relative;isolation:isolate}
@A::before{content:"";position:absolute;z-index:-1;top:0;right:0;width:min(82%,68rem);height:min(100%,46rem);background:var(--gm-mesh);-webkit-mask-image:radial-gradient(ellipse 135% 106% at 100% 0,#000 56%,transparent 94%);mask-image:radial-gradient(ellipse 135% 106% at 100% 0,#000 56%,transparent 94%);pointer-events:none}
@media(max-width:52rem){@A::before{width:100%;height:32rem;-webkit-mask-image:radial-gradient(ellipse 150% 100% at 100% 0,#000 40%,transparent 88%);mask-image:radial-gradient(ellipse 150% 100% at 100% 0,#000 40%,transparent 88%)}}
@A,@A[data-fl],@A.shop[data-flavour],@A.cd[data-look]{background:transparent}
@st ::selection{background:var(--st-m1);color:var(--st-ink)}
@A a:focus-visible,@A button:focus-visible,@A summary:focus-visible{outline:2px solid var(--st-link);outline-offset:3px;border-radius:.5rem}
@A h1,@A h2,@A h3{font-family:var(--font);font-weight:600;letter-spacing:-.04em;color:var(--st-ink)}
@A .btn,@A .lpb{min-height:2.75rem;height:auto;padding:0 1.5rem;border-radius:999px;background:var(--st-ink);color:var(--st-bg);box-shadow:none;font:500 1rem/1 var(--font);letter-spacing:-.005em;filter:none}
@A .btn:hover{background:var(--st-link);color:var(--st-surface);filter:none}
@A .btn.lg{min-height:3.25rem;padding:0 1.875rem}
@A .btn.ghost{background:var(--st-surface);color:var(--st-ink);box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card)}
@A .btn.ghost:hover{background:var(--st-surface);color:var(--st-link);box-shadow:inset 0 0 0 1px var(--st-link),var(--gm-card)}
@A .link{color:var(--st-link);font-weight:600}
@A .lede,@A .sub{color:var(--st-muted)}
@A .eyb,@A .lbl{color:var(--st-muted);font-weight:500;letter-spacing:0;text-transform:none}
@A .tb{position:relative;z-index:5;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 1.25rem;width:100%;height:auto;min-height:0;padding:.875rem max(var(--gutter),calc(50% - 36rem));overflow:visible;mask:none;animation:none;border:0;border-bottom:1px solid var(--st-line);background:transparent}
@A .tb .brand i{border-radius:.5rem;background:var(--st-ink);color:var(--st-bg)}
@A .tb .brand span{white-space:normal;font-weight:600;letter-spacing:-.025em;color:var(--st-ink)}
@A .tb nav{margin-left:auto;flex:0 1 auto;min-width:0;max-width:100%;flex-wrap:wrap;gap:.25rem}
@A .tb nav a{padding:.5rem .875rem;border-radius:.5rem;color:var(--st-muted);font-size:.9375rem;font-weight:500}
@A .tb nav a:hover{color:var(--st-ink)}
@A .tb nav a.on{background:none;color:var(--st-ink)}
@A .tb nav a.on::after{display:block;left:.875rem;right:.875rem;bottom:.125rem;height:2px;border-radius:2px;background:var(--st-ink)}
@A .tbr{margin-left:0}
@A .mn{padding:1.5rem var(--gutter) 4rem}
@A .page{max-width:var(--wide);gap:1.5rem}
@A .gm-kick{align-self:flex-start;display:inline-flex;align-items:center;gap:.5rem;margin:0 0 1.5rem;padding:.3rem .875rem .3rem .625rem;border-radius:999px;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card);color:var(--st-ink);font:500 .9375rem/1.4 var(--font);letter-spacing:0;text-transform:none}
@A .gm-kick::before{content:"";flex:none;width:.625rem;height:.625rem;border-radius:50%;background:conic-gradient(var(--st-m1),var(--st-m2),var(--st-m3),var(--st-m4),var(--st-m1))}
@A .gm-copy{display:flex;flex-direction:column;align-items:flex-start;min-width:0}
@A .gm-copy h1{max-width:14ch;font-size:clamp(2.5rem,1rem + 4.6vw,4.75rem);font-weight:600;line-height:1.02;letter-spacing:-.045em;text-wrap:balance;overflow-wrap:anywhere}
@A .gm-copy .lede,@A .gm-copy .sub{max-width:30rem;margin-top:1.5rem;color:var(--st-ink);font-size:1.25rem;line-height:1.45;font-weight:400}
@A .gm-copy .btn{margin-top:2rem}
@A .gm-card{position:relative;display:flex;flex-direction:column;min-width:0;padding:1.5rem;border-radius:1rem;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line),0 1.5rem 3rem -1rem rgba(0,0,0,.18),var(--gm-card)}
@A .gm-brand{color:var(--st-muted);font:500 .9375rem/1.2 var(--font)}
@A .gm-big{display:flex;align-items:baseline;flex-wrap:wrap;gap:.5rem;margin-top:.5rem;font:600 clamp(3rem,1rem + 4.4vw,5rem)/.95 var(--font);letter-spacing:-.05em;color:var(--st-ink);font-variant-numeric:tabular-nums;overflow-wrap:anywhere}
@A .gm-big small{font:500 1.125rem/1 var(--font);letter-spacing:-.01em;color:var(--st-muted)}
@A .gm-note{margin-top:.5rem;color:var(--st-muted);font-size:1rem;line-height:1.3}
@A .gm-card svg{width:100%;height:4rem;margin-top:1rem;overflow:visible}
@A .gm-card .l{fill:none;stroke:var(--st-link);stroke-width:2.5;stroke-linejoin:round;stroke-linecap:round;vector-effect:non-scaling-stroke}
@A .gm-card .a{fill:var(--st-m1);opacity:.35}
@A .gm-rows{display:flex;flex-direction:column;margin-top:1rem;list-style:none;border-top:1px solid var(--st-line)}
@A .gm-rows li{display:flex;align-items:center;gap:.75rem;padding:.625rem 0;border-bottom:1px solid var(--st-line);color:var(--st-ink);font-size:.9375rem;font-weight:500}
@A .gm-rows li:last-child{border-bottom:0}
@A .gm-rows i{flex:none;width:.5rem;height:.5rem;border-radius:50%;background:var(--st-m2)}
@A .gm-rows li:nth-child(2) i{background:var(--st-m1)}
@A .gm-rows li:nth-child(3) i{background:var(--st-m3)}
@A .sq,@A .ctl{border:0;border-radius:.5rem;background:var(--st-surface);color:var(--st-ink);box-shadow:inset 0 0 0 1px var(--st-line)}
@A .tags li,@A .chip:not(.btn){border-radius:999px;background:var(--st-surface);color:var(--st-ink);box-shadow:inset 0 0 0 1px var(--st-line)}
`

const gmLandingCSS = `
@L .lp-tb .tbr{display:none}
@L .lp-tb nav{margin:0 0 0 auto}
@media(max-width:40rem){@L .lp-tb{flex-wrap:nowrap}@L .lp-tb .brand{flex:1 1 auto;min-width:0}@L .lp-tb .tbr{display:flex;margin-left:auto}@L .lp-tb .lp-next{padding:.5rem .875rem;border-radius:999px;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line);color:var(--st-ink)}}
@L .lp-mn{padding-bottom:0}
@L .lp{gap:0;background:linear-gradient(var(--st-line),var(--st-line)) left top/1px 100% no-repeat,linear-gradient(var(--st-line),var(--st-line)) right top/1px 100% no-repeat}
@L .lp>*+*{margin-top:0}
@L .gm-hero{display:grid;grid-template-columns:minmax(0,1.1fr) minmax(0,.9fr);gap:3rem;align-items:center;padding:4.5rem 2.5rem 4.5rem}
@media(max-width:52rem){@L .gm-hero{grid-template-columns:minmax(0,1fr);gap:2.5rem;padding:2.5rem 0 2.5rem}@L .lp{background:none}}
@L .gm-hero .gm-card{max-width:26rem;justify-self:center;width:100%}
@L .points{display:grid;grid-template-columns:repeat(auto-fit,minmax(14rem,1fr));gap:0;border-top:1px solid var(--st-line);border-bottom:1px solid var(--st-line)}
@L .pt{position:relative;display:flex;flex-direction:column;gap:.5rem;min-height:0;padding:2rem 1.75rem 2.25rem;border:0;border-left:1px solid var(--st-line);border-radius:0;background:none;cursor:default}
@L .pt:first-child{border-left:0}
@L .pt::before{content:"";width:2.25rem;height:2.25rem;margin-bottom:.75rem;border-radius:.625rem;background:var(--gm-mesh);box-shadow:inset 0 0 0 1px rgba(0,0,0,.06)}
@L .pt:nth-child(2n)::before{border-radius:50%}
@L .pt .idx{display:none}
@L .pt h3{font-size:1.25rem;line-height:1.2;letter-spacing:-.03em}
@L .pt p{margin:0;padding:0;color:var(--st-muted);font-size:1rem;line-height:1.55}
@media(max-width:52rem){@L .pt:nth-child(n){border-left:0;border-top:1px solid var(--st-line);padding:1.5rem 0}@L .pt:first-child{border-top:0}}
@L .plans{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:1.5rem;padding:3rem 0 1rem}
@L .plan{display:flex;flex-direction:column;align-items:flex-start;gap:.5rem;min-height:0;padding:1.75rem;border-radius:1rem;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card);cursor:default}
@L .plan:nth-child(3n+2){background:linear-gradient(var(--st-surface),var(--st-surface)) padding-box,var(--gm-mesh) border-box;border:1px solid transparent;box-shadow:0 1.5rem 3rem -1rem rgba(0,0,0,.16),var(--gm-card)}
@L .plan h3{font-size:1.125rem;letter-spacing:-.02em}
@L .plan .price{font:600 clamp(2.5rem,1rem + 3vw,3.5rem)/1 var(--font);letter-spacing:-.05em}
@L .plan .per{color:var(--st-muted)}
@L .plan p{margin:0;color:var(--st-muted)}
@L .plan .btn.ghost{margin-top:auto}
@media(max-width:52rem){@L .plans{grid-template-columns:minmax(0,1fr)}}
@L .lp-fw{padding:3rem var(--gutter) 0}
@L .lp-end{display:grid;grid-template-columns:minmax(0,3fr) minmax(0,2fr);gap:1.5rem;margin-top:0;padding-top:3rem;border-top:1px solid var(--st-line)}
@L .lp-el,@L .lp-er{display:flex;flex-direction:column;gap:1.5rem}
@L .lp-big{flex:1;display:flex;flex-direction:column;justify-content:flex-end;padding:2rem;border-radius:1rem;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card)}
@L .lp-big h2{max-width:16ch;font-size:clamp(1.75rem,1rem + 2.4vw,3rem);line-height:1.05;letter-spacing:-.045em}
@L .lp-cta{display:flex;padding:0;background:none}
@L .lp-cta .lpb::after,@L .lp-cta .ic,@L .lp-cta svg{display:none}
@L .lp-cta .lpb{min-height:3.25rem;padding:0 1.875rem;background:var(--st-ink);color:var(--st-bg);box-shadow:none}
@L .lp-art{flex:1;min-height:9rem;overflow:hidden;border-radius:1rem;background:var(--gm-mesh);box-shadow:inset 0 0 0 1px var(--st-line)}
@L .lp-art svg{display:none}
@L .lp-links{display:flex;flex-wrap:wrap;align-items:center;gap:.75rem 1.5rem;padding:1.25rem 0;border-top:1px solid var(--st-line);background:none}
@L .lp-foot nav a{color:var(--st-muted)}
@L .lp-foot nav a.on{color:var(--st-ink)}
@L .lp-fine{padding:.5rem 0 2.5rem;color:var(--st-muted)}
@media(max-width:52rem){@L .lp-end{grid-template-columns:minmax(0,1fr)}}
`

const gmShopCSS = `
@S .ann{min-height:0;padding:.5rem var(--gutter);background:var(--st-ink);color:var(--st-bg);font:500 .875rem/1.3 var(--font);text-align:center}
@S .ann p{color:inherit}
@S .sh{display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 1.25rem;width:100%;max-width:none;min-height:0;margin:0;padding:.875rem max(var(--gutter),calc(50% - 36rem));border-bottom:1px solid var(--st-line);background:transparent}
@S .wm{padding:0;font:600 1.25rem/1 var(--font);letter-spacing:-.04em;color:var(--st-ink)}
@S .sh nav{flex:1;display:flex;flex-wrap:wrap;justify-content:flex-end;gap:.25rem;padding:0;mask:none;animation:none;overflow:visible}
@S .sh nav a{padding:.5rem .875rem;color:var(--st-muted);font-size:.9375rem;font-weight:500}
@S .sh nav a[aria-current]{color:var(--st-ink);box-shadow:inset 0 -2px 0 var(--st-ink)}
@S .srch{color:var(--st-muted)}
@S .bag b{background:var(--st-ink);color:var(--st-bg)}
@S .mn.pg-shelf,@S .mn.pg-product,@S .mn.pg-cart{padding:0 0 4rem}
@S .sx{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-inline:auto}
@S .gm-sp{display:flex;flex-direction:column;align-items:flex-start;padding:4rem 0 3rem}
@S .gm-sp .gm-copy h1{max-width:12ch;font-size:clamp(2.5rem,1rem + 4vw,4.25rem)}
@S .gm-go{display:inline-flex;align-items:center;gap:.625rem;margin-top:1.75rem;padding:.75rem 1.5rem;border-radius:999px;background:var(--st-surface);color:var(--st-ink);box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card);font:500 1rem/1 var(--font)}
@S .gm-go svg{width:1.25rem;height:1.25rem}
@S .gm-go:hover{color:var(--st-link)}
@S .tbar{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.5rem 1rem;min-height:0;margin:0 0 1.5rem;padding:.75rem 0;border-top:1px solid var(--st-line);border-bottom:1px solid var(--st-line);font-size:.9375rem}
@S .tf{color:var(--st-ink)}
@S .cnt,@S .lb{color:var(--st-muted)}
@S .shelf{--rg:0px;display:grid;grid-template-columns:repeat(var(--c),minmax(0,1fr));gap:1.5rem}
@S .product{display:flex;flex-direction:column;min-width:0;padding:.75rem .75rem 1.25rem;overflow:hidden;border:0;border-radius:1rem;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card)}
@S .product>.plate{border-radius:.625rem;margin:0;background:var(--st-wash)}
@S .plate.pa svg{inset:8%;width:84%;height:84%}
@S .product>h3{margin:1rem .5rem 0;font:600 1.125rem/1.2 var(--font);letter-spacing:-.03em}
@S .product>.t{margin:.25rem .5rem 0;color:var(--st-muted);font-size:.9375rem;line-height:1.45}
@S .product>.cost{margin:auto .5rem 0;padding-top:1rem;font:600 1.25rem/1 var(--font);letter-spacing:-.03em}
@S .product>footer{margin:.75rem .5rem 0}
@S .product>footer .btn{width:100%}
@S .price{font-family:var(--font);font-weight:600}
@S .badge{border-radius:999px;background:var(--st-surface);color:var(--st-ink);box-shadow:inset 0 0 0 1px var(--st-line);font:500 .8125rem var(--font)}
@S .gal .plate{border-radius:1rem;background:var(--st-wash)}
@S .pdx{gap:2.5rem}
@S .info h1{font-size:clamp(2rem,1rem + 2.6vw,3rem)}
@S .pill span{border-radius:999px;border-color:var(--st-line)}
@S .pill:has(input:checked) span{background:var(--st-ink);border-color:var(--st-ink);color:var(--st-bg)}
@S .qty,@S .lq{border-radius:999px;border-color:var(--st-line)}
@S .buyrow .btn{border-radius:999px}
@S .acc,@S .accs{border-color:var(--st-line)}
@S .rc .plate{background:var(--st-wash)}
@S .cartx{gap:2rem}
@S .line{border-color:var(--st-line)}
@S .line .plate{background:var(--st-wash);border-radius:.625rem}
@S .th{border-bottom-color:var(--st-line)}
@S .sumpanel{padding:1.5rem;border:0;border-radius:1rem;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card)}
@S .sf{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin:3rem auto 0;padding:0;background:none;color:var(--st-ink)}
@S .fg{padding:2rem 0;border-top:1px solid var(--st-line)}
@S .fh{font:600 1.0625rem var(--font);letter-spacing:-.02em}
@S .fc,@S .fs,@S .em{color:var(--st-muted)}
@S .nlf{border:0;border-radius:999px;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line)}
@media(max-width:40rem){@S .sh nav{display:none}@S .sh:has(.bg[open]) nav{display:flex;flex-basis:100%;justify-content:flex-start}@S .sh .bg{display:block}@S .sh .srch{margin-left:auto}@S .shelf{grid-template-columns:repeat(2,minmax(0,1fr));gap:1rem}@S .product>h3{font-size:1.0625rem;overflow-wrap:anywhere}@S .product>footer .btn{padding:0 .75rem;font-size:.9375rem}@S .gm-sp{padding:2.5rem 0 2rem}}
`

const gmCountdownCSS = `
@st .cd-main{position:relative;isolation:isolate}
@C{--cd-pad:var(--gutter);--cd-t-cap:.875rem;--cd-track:0;--cd-t-clock:clamp(2.5rem,1.2rem + 4vw,4.5rem);background:transparent}
@C .cd-ebar{display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 1.25rem;padding:.875rem max(var(--gutter),calc(50% - 36rem));border:0;border-bottom:1px solid var(--st-line);background:transparent}
@C .cd-mono{gap:.5rem}
@C .cd-mono svg{width:1.5rem;height:1.5rem;color:var(--st-ink)}
@C .cd-mono span{font:600 1.125rem/1 var(--font);letter-spacing:-.03em;text-transform:none;color:var(--st-ink)}
@C .cd-elinks{margin-left:auto;gap:.25rem}
@C .cd-elinks a{padding:.5rem .875rem;font:500 .9375rem/1 var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted);box-shadow:none}
@C .cd-elinks a[aria-current]{color:var(--st-ink);box-shadow:inset 0 -2px 0 var(--st-ink)}
@C .cd-ebar .btn{min-height:2.5rem;padding:0 1.25rem;font-size:.9375rem}
@C .cd-dots{display:none}
@C .cd-mast.gm-cd{display:flex;flex-direction:column;align-items:flex-start;gap:2.5rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:4.5rem 0 3rem}
@C .gm-cd .gm-copy h1{max-width:12ch}
@C .gm-cd .gm-copy .lede{font-style:normal}
@C .gm-date{margin-top:1.5rem;padding:.5rem 1rem;border-radius:999px;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card);color:var(--st-ink);font:500 1rem/1.3 var(--font)}
@C .gm-begin{margin-top:1.25rem;color:var(--st-link);font:600 1rem var(--font);letter-spacing:0;text-transform:none}
@C .gm-cd .clk{width:100%;max-width:none;margin:0}
@C .gm-cd .when{order:2;margin:1rem 0 0;color:var(--st-muted);font:500 .9375rem/1.3 var(--font);font-style:normal;text-align:left}
@C .gm-cd .clock{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:0;max-width:none;padding:0;border-radius:1rem;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line),0 1.5rem 3rem -1rem rgba(0,0,0,.16),var(--gm-card)}
@C .gm-cd .clock>div{display:flex;flex-direction:column;gap:.5rem;min-width:0;padding:1.75rem 1.5rem 1.5rem}
@C .gm-cd .clock>div+div{border-left:1px solid var(--st-line)}
@C .gm-cd .clock>div::before{display:none}
@C .gm-cd .clock b{font-size:var(--cd-t-clock);font-weight:600;letter-spacing:-.05em;line-height:1;color:var(--st-ink)}
@C .gm-cd .clock span{margin:0;font:500 1rem/1 var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@media(max-width:52rem){@C .gm-cd .clock{grid-template-columns:repeat(2,minmax(0,1fr))}@C .gm-cd .clock>div:nth-child(3){border-left:0}@C .gm-cd .clock>div:nth-child(n+3){border-top:1px solid var(--st-line)}@C .cd-mast.gm-cd{padding:2.5rem 0 2rem}}
@C .cd-ch{display:grid;grid-template-columns:minmax(0,2fr) minmax(0,3fr);gap:2rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:2.5rem 0;border:0;border-top:1px solid var(--st-line)}
@C .cd-side,@C .cd-body{padding:0}
@C .cd-side .lbl{font:500 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-side h2,@C h1.cd-t{font-size:clamp(1.75rem,1rem + 2vw,2.5rem);line-height:1.05;letter-spacing:-.045em}
@C .cd-side .lede{margin-top:.75rem;font-size:1.0625rem;font-style:normal}
@C .rows{border-top:1px solid var(--st-line);display:flex;flex-direction:column}
@C .sched .row{padding:1rem 0;border-bottom:1px solid var(--st-line)}
@C .sched .t{min-width:3.5rem;font:600 1rem var(--font);letter-spacing:-.02em;color:var(--st-ink)}
@C .sched .rt b{font:600 1.125rem/1.2 var(--font);letter-spacing:-.025em}
@C .sched .rt small{color:var(--st-muted);font-size:.9375rem;font-style:normal}
@C .fld .lbl{font:500 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-ink)}
@C .inp{border:0;border-radius:.625rem;background:var(--st-surface);color:var(--st-muted);box-shadow:inset 0 0 0 1px var(--st-line)}
@C .cd-choice{border:0;border-radius:1rem;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line)}
@C .cd-choice[aria-pressed=true]{box-shadow:inset 0 0 0 2px var(--st-ink)}
@C .btn.lg{min-height:3.25rem;padding:0 1.875rem;border-radius:999px}
@C .cd-sign{width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:2.5rem 0;align-items:flex-start;border:0;border-top:1px solid var(--st-line);background:none;text-align:left}
@C .cd-sign svg{display:none}
@C .cd-sign b{font:600 clamp(1.75rem,1rem + 2vw,2.5rem)/1.05 var(--font);font-style:normal;letter-spacing:-.045em;color:var(--st-ink)}
@C .cd-sign span,@C .cd-foot{font:500 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-foot{width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:1.25rem 0 3rem}
@media(max-width:52rem){@C .cd-ch{grid-template-columns:minmax(0,1fr);padding:1.5rem 0}}
`

const gmContentCSS = `
@A:has(.bp) .tb .brand span,@A:has(.ps) .tb .brand span{font:600 1.125rem/1.1 var(--font);letter-spacing:-.03em;text-transform:none}
@A:has(.bp) .tb .brand i,@A:has(.ps) .tb .brand i{display:grid}
@B .gm-bh,@P .gm-bh{display:flex;flex-direction:column;align-items:flex-start;padding:3.5rem 0 2rem}
@B .gm-bh .lede,@P .gm-bh .cnt{max-width:32rem;margin-top:1.5rem;color:var(--st-ink);font:400 1.25rem/1.45 var(--font);letter-spacing:0}
@B .gm-bh .acts-row{margin-top:1.5rem}
@P .pfd{display:flex;flex-wrap:wrap;align-items:center;gap:1.25rem 1.5rem}
@B .copy,@B .thr,@B .fr .ft{font-family:var(--font)}
@B .fr{gap:1.5rem;margin-top:0;padding:.75rem;border-radius:1rem;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card)}
@B .fr .pl{border-radius:.625rem}
@B .fr .ft{padding:1.25rem}
@B .fr h2{max-width:none;font-size:clamp(1.5rem,1rem + 1.6vw,2.25rem);line-height:1.08;letter-spacing:-.04em}
@B .fr .deck{max-width:26rem;color:var(--st-muted);font-size:1.0625rem}
@B .mr{color:var(--st-muted);font:500 .875rem var(--font);letter-spacing:0;text-transform:none}
@B .cnt2{font:500 .875rem var(--font);letter-spacing:0;color:var(--st-muted)}
@B .idx{margin-top:1rem}
@B .stat{padding:0;border:0;font:500 1rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@B .stat b{color:var(--st-ink);font-weight:600}
@B .tools{margin:0;padding:.5rem 0;border-block:1px solid var(--st-line)}
@B .ctl{height:2.25rem;padding:0 .875rem;box-shadow:none;background:none;color:var(--st-ink);font:500 .9375rem var(--font)}
@B .cards{margin-top:1.5rem;gap:1.5rem}
@B .story{padding:.75rem .75rem 1.25rem;border:0;border-radius:1rem;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card);overflow:hidden}
@B .story .pl,@B .cards .pl{border-radius:.625rem}
@B .story :is(h2,h3){max-width:none;margin:1rem .5rem 0;font:600 1.125rem/1.2 var(--font);letter-spacing:-.03em}
@B .story .mr{margin:.75rem .5rem 0}
@B .story .deck{margin:.5rem .5rem 0;color:var(--st-muted)}
@B .bf{margin-top:2rem;padding:1.5rem 0 0;border-top:1px solid var(--st-line);background:none;color:var(--st-muted)}
@B .bf>span{color:var(--st-ink);font-weight:600}
@B .ah{align-items:flex-start;padding:2.5rem 0 1rem;text-align:left}
@B .ah h1{font-size:clamp(2rem,1rem + 3vw,3.5rem);line-height:1.03;letter-spacing:-.045em}
@B .ar>.pl{max-width:none;border-radius:1rem}
@B .bdy{gap:2rem}
@B .side{padding:1.25rem 0;border-top:1px solid var(--st-line)}
@B .copy p{font-size:1.125rem;line-height:1.65}
@B .copy .note{font-style:normal}
@B .toc{border-radius:999px;border-color:var(--st-line)}
@B .thread,@B .thr{padding:1.5rem 0;border-top:1px solid var(--st-line)}
@P .pfh{padding-top:0}
@P .work{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:1.5rem;margin-top:.5rem}
@P .tile{display:flex;flex-direction:column;padding:.75rem .75rem 1.25rem;overflow:hidden;border:0;border-radius:1rem;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card)}
@P .tile .pl{border-radius:.625rem;aspect-ratio:4/3;margin-top:0}
@P .tile h2{margin:1rem .5rem 0;font:600 1.25rem/1.15 var(--font);letter-spacing:-.03em}
@P .tile p{max-width:none;margin:.25rem .5rem 0;color:var(--st-muted);font-size:1rem}
@P .tile .stamp{margin-top:.5rem;color:var(--st-ink);font-weight:600;font-variant-numeric:tabular-nums}
@media(max-width:40rem){@P .work{grid-template-columns:minmax(0,1fr)}}
@P.cs .hero-plate .pl,@P .pair .pl{border-radius:1rem}
@P .facts{padding:0}
@P .facts>div{border-bottom-color:var(--st-line)}
@P .pff{margin:2rem 0 0;padding:1.5rem 0;border-top:1px solid var(--st-line);background:none;color:var(--st-muted)}
@P .pff .fw,@P .wd{display:none}
@P .pff a,@P .pff .fl span{color:var(--st-muted)}
@P .pff a:hover{color:var(--st-ink)}
@st .ph{padding:1.5rem 0 1rem;border:0;border-bottom:1px solid var(--st-line)}
@st .ph h1{font-size:clamp(2rem,1rem + 3vw,3.25rem);letter-spacing:-.045em}
@st .gm{gap:2rem}
@st .board{gap:.75rem}
@st .cell{border:0;border-radius:.875rem;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card)}
@st .cell:hover{box-shadow:inset 0 0 0 1px var(--st-ink),var(--gm-card)}
@st .cell.lit{background:var(--gm-mesh);box-shadow:inset 0 0 0 1px var(--st-ink)}
@st .gm .ctl{display:flex;flex-direction:column;gap:1rem}
@st .hud{border:0;display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:.75rem}
@st .hud .row{flex-direction:column;align-items:flex-start;gap:.25rem;padding:1rem;border:0;border-radius:.875rem;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card)}
@st .hud .big{font:600 2rem/1 var(--font);letter-spacing:-.05em}
@st .lbl.lbl{color:var(--st-muted)}
@st .ctl .rows:not(.hud){border-top:1px solid var(--st-line)}
@st .rank{font:600 1rem var(--font);color:var(--st-ink)}
@st .bar{height:.5rem;border-radius:999px;background:var(--st-wash);box-shadow:inset 0 0 0 1px var(--st-line)}
@st .bar i{border-radius:999px;background:var(--st-ink)}
@st .gcab{border-radius:1rem;box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card);border:0;background:var(--st-surface)}
@st .gcard{border-radius:1rem;box-shadow:inset 0 0 0 1px var(--st-line);background:var(--st-surface)}
@st .gbar{border-radius:999px;background:var(--st-wash)}
@st .gbar i{background:var(--st-ink)}
`

const gmToolsCSS = `
@D{--sel:var(--st-wash);--ok-t:var(--st-link);--warn-t:var(--st-link);--bad-t:var(--st-link)}
@D .mn{padding:1.25rem var(--gutter) 3rem}
@D .page.ap{max-width:none;gap:1.25rem}
@D .ap .ph{padding:1.25rem 0;border:0;border-bottom:1px solid var(--st-line)}
@D .ap .ph h1{font-size:clamp(1.75rem,1rem + 2vw,2.5rem);letter-spacing:-.045em}
@D .ap .compose{padding:.5rem .5rem .5rem 1.25rem;border:0;border-radius:999px;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card)}
@D .ap .rows{display:flex;flex-direction:column;padding:0;border-top:1px solid var(--st-line);background:none}
@D .ap .row{flex-direction:row;padding:1rem .25rem;border:0;border-bottom:1px solid var(--st-line);border-radius:0;background:none}
@D .ap .row::before{display:none}
@D .ap .rows .row:hover{background:var(--st-wash)}
@D .ap .rt b{font:600 1.0625rem/1.25 var(--font);letter-spacing:-.02em}
@D .ap .s-done .rt b{color:var(--st-ink)}
@D .ap .rt small{color:var(--st-muted)}
@D .ap .meta{padding:.125rem .625rem;border-radius:999px;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line);color:var(--st-ink)}
@A .meta,@A .s-done .meta,@A .s-bad .meta{color:var(--st-ink)}
@D .ap .prog,@D .ap .cal,@D .ap .col,@D .ap .matrix{border:0;border-radius:1rem;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card)}
@D .ap .sum{padding:1.5rem;border:0;border-radius:1rem;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card)}
@D .ap .sum b{font:600 2.25rem/1 var(--font);letter-spacing:-.05em}
@D .ap .sum .bar i{background:var(--gm-mesh)}
@D .ap .col{padding:.75rem}
@D .ap .col .card{padding:.75rem;border:0;border-radius:.75rem;background:var(--st-wash)}
@D .slot{border-radius:.75rem;background:var(--st-surface);box-shadow:inset 3px 0 0 var(--st-m2),inset 0 0 0 1px var(--st-line)}
@D .agenda li{padding:1rem 0;border-color:var(--st-line)}
@D .inp{border:0;border-radius:.625rem;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line)}
@D .pill{border-radius:999px}
@D .sw{border-color:var(--st-line);background:var(--st-wash)}
@D .sw.on{border-color:var(--st-ink);background:var(--st-ink)}
@D .sw.on::after{background:var(--st-surface)}
@media(min-width:64rem){
@A[data-nav=side]{grid-template-columns:16rem minmax(0,1fr)}
@A[data-nav=side] .tb{width:auto;height:100vh;padding:1.25rem 1rem;border:0;border-right:1px solid var(--st-line);flex-direction:column;align-items:stretch;flex-wrap:nowrap}
@A[data-nav=side] .tb nav{margin-left:0;flex-direction:column;gap:.125rem}
@A[data-nav=side] .tb nav a{height:2.5rem;border-radius:.5rem}
@A[data-nav=side] .tb nav a.on{background:var(--st-wash);box-shadow:none;font-weight:600}
@A[data-nav=side] .tb nav a.on::after{display:none}
@A[data-nav=side] .mn{min-height:0;padding:1.5rem 2rem 3rem}
}
@D .stage{min-height:100vh}
@D .phone{max-width:30rem;background:transparent}
@D .top{height:auto;padding:1rem 1rem .5rem}
@D .tbtn{border:0;border-radius:50%;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line)}
@D .scr{padding:.5rem 1rem 1.5rem}
@D .phone .ph{padding:1rem 0}
@D .phone .ph h1{font-size:2.25rem}
@D .phone .prog.ring,@D .wk li,@D .gc{border:0;border-radius:1rem;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card)}
@D .rg .tr{stroke:var(--st-wash)}
@D .rg .vl{stroke:var(--st-ink)}
@D .dock{background:none}
@D .tabbar{padding:.375rem;border:0;border-radius:999px;background:var(--st-surface);box-shadow:inset 0 0 0 1px var(--st-line),var(--gm-card)}
@D .tabbar a{color:var(--st-muted)}
@D .tabbar a.on{background:var(--st-wash);color:var(--st-ink)}
@D .fab{background:var(--st-ink);color:var(--st-bg);box-shadow:var(--gm-card)}
@X{--px-page:var(--st-bg);--px-card:var(--st-surface);--px-hov:var(--st-wash);--px-sel:var(--st-wash);--px-line:var(--st-line);--px-line2:var(--st-line);--px-chrome:var(--st-surface)}
@X .px-card,@X .px-c,@X .px-col{border-radius:1rem;box-shadow:var(--gm-card)}
@X .px-kpi>div:first-child{background:var(--gm-mesh)}
@X .btn,@X .px-btn,@X .px-ib,@X .px-search,@X .px-seg{border-radius:999px}
@X .px-ph h1{letter-spacing:-.045em}
@X .px-main{padding-inline:var(--gutter)}
`
