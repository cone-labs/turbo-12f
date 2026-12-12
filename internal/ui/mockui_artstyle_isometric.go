package ui

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Isometric (the Compadre golden, isometric outline illustration on warm cream with a deep green UI): objects drawn at 30 degrees, each
// with a light top, a mid left face and a dark right face, a 2.5px ink outline and a flat shadow on the floor to the lower left; blocks,
// slabs, a monitor and a cylinder stacked on a platform. The page is cream with a faint rhombus floor, the UI is deep and square-shouldered,
// cards are slabs (an ink outline and a hard shadow to the lower left, the thickness of the slab). No perspective, no mixed angles,
// no gradients on a face. Recipe: design/mock-references/art-styles.md section 5, "Dimensional".

func init() {
	registerStyle(artStyle{
		ID:     "isometric",
		Tokens: isoTokens,
		CSS:    isoCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   isoLandingHero,
			"shop":      isoShopHero,
			"countdown": isoCountdownHero,
			"blog":      isoBlogHero,
			"portfolio": isoPortfolioHero,
		},
		Allow: map[slopRule]string{
			slopCards:  "isometric cards are slabs: every point, plan, product, post, project and row is one slab with an ink outline and a hard shadow to the lower left, which is the slab's thickness in the 30-degree drawing",
			slopArrows: "not the style's: the plain flavours the page is forced into draw their own chevrons (accordion carets, pager, filter menu, nav glyphs); no hero, button or link of this style adds an arrow",
			slopTilt:   "not the style's: the shop's product drawings and the blog's and portfolio's plate art carry rotated shapes in the template's own inline SVG; the style's CSS rotates nothing, and its scene is drawn with computed 30-degree polygons, not rotated boxes",
		},
	})
}

// ---------- tokens ----------

// isoTokens: the project's cream ground and ink, a deep tone of its primary as the UI and the right faces, a mid tone as the left faces
// and a pale tone as the top faces; the accent as a highlight chip. The three face tones keep the project's hue so the drawing is in the
// project's own colours; the deep tone carries a white label at 7:1 and the ink and muted text hold on the ground, the panel and the pale tones.
func isoTokens(th rolecontext.MockTheme) styleTokens {
	var t styleTokens
	t.Bg = th.Background
	t.Surface = mix(th.Background, "#ffffff", .6)
	h, s, _ := hslOf(th.Primary)
	if s < .15 { // a grey project draws in the recipe's greens
		h, s = .43, .5
	}
	s = min(max(s, .35), .8)
	deep := hexOfHSL(h, s, .24)
	for range 20 {
		if rolecontext.Contrast("#ffffff", deep) >= 7 {
			break
		}
		deep = mix(deep, "#000000", .1)
	}
	mid := fill(hexOfHSL(h, s*.9, .42), "#ffffff") // a mid tone is the one place neither white nor black reads: pulled until white does
	lite := hexOfHSL(h, min(s*.8, .6), .86)
	ah, as, _ := hslOf(th.Accent)
	if as < .15 {
		ah, as = h+.12, .7
	}
	accent := hexOfHSL(ah, min(max(as, .5), .9), .78)
	grounds := []string{t.Bg, t.Surface, lite, accent}
	t.Ink = holdOn(th.Text, 9, grounds...)
	t.Muted = holdOn(th.Muted, styleTextRatio, grounds...)
	t.Line = t.Ink
	t.Action, t.OnAction = deep, "#ffffff"
	t.A1, t.A2, t.A3 = lite, accent, mid
	t.Link = holdOn(deep, styleTextRatio, t.Bg, t.Surface, lite)
	t = t.finish()
	t.OnAction = labelOn(deep)
	t.Extra = map[string]string{"deep": deep, "mid": mid, "lite": lite, "accent": accent, "shade": mix(t.Bg, t.Ink, .2), "floor": mix(t.Bg, t.Ink, .1), "on-mid": labelOn(mid)}
	return t
}

// ---------- the drawing ----------

const (
	isoCos = 0.8660254037844386
	isoSin = 0.5
)

// iso is a projection: unit u in pixels, origin (ox, oy). A point (x, y, z) in floor units lands at ((x-y)cos30, (x+y)sin30 - z) times u:
// x runs to the lower right, y to the lower left, z up.
type iso struct{ u, ox, oy float64 }

func (p iso) at(x, y, z float64) string {
	return fmt.Sprintf("%.1f,%.1f", p.ox+(x-y)*isoCos*p.u, p.oy+(x+y)*isoSin*p.u-z*p.u)
}

func (p iso) xy(x, y, z float64) (float64, float64) {
	return p.ox + (x-y)*isoCos*p.u, p.oy + (x+y)*isoSin*p.u - z*p.u
}

func (p iso) poly(cls string, pts ...[3]float64) string {
	var b strings.Builder
	for i, q := range pts {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(p.at(q[0], q[1], q[2]))
	}
	return fmt.Sprintf(`<polygon class="%s" points="%s"/>`, cls, b.String())
}

// box is a block at (x, y, z) of w by d by h: its flat shadow on the floor, then the left face (the plane y+d), the right face (the plane x+w)
// and the top, so a later block draws over an earlier one.
func (p iso) box(x, y, z, w, d, h float64, shadow bool) string {
	var b strings.Builder
	if shadow {
		// the shadow is the footprint moved one unit along the floor's lower-left diagonal, joined to the block
		sx, sy := -.9, .9
		if z > 0 { // a block on the platform throws a shorter shadow, kept on the platform
			sx, sy = -.45, .45
			if x+sx < 0 || y+d+sy > 8 {
				sx, sy = 0, 0
			}
		}
		b.WriteString(p.poly("sh", [3]float64{x, y + d, z}, [3]float64{x + w, y + d, z}, [3]float64{x + w + sx, y + d + sy, z}, [3]float64{x + sx, y + d + sy, z}))
		b.WriteString(p.poly("sh", [3]float64{x, y, z}, [3]float64{x, y + d, z}, [3]float64{x + sx, y + d + sy, z}, [3]float64{x + sx, y + sy, z}))
	}
	b.WriteString(p.poly("l", [3]float64{x, y + d, z}, [3]float64{x + w, y + d, z}, [3]float64{x + w, y + d, z + h}, [3]float64{x, y + d, z + h}))
	b.WriteString(p.poly("r", [3]float64{x + w, y, z}, [3]float64{x + w, y + d, z}, [3]float64{x + w, y + d, z + h}, [3]float64{x + w, y, z + h}))
	b.WriteString(p.poly("t", [3]float64{x, y, z + h}, [3]float64{x + w, y, z + h}, [3]float64{x + w, y + d, z + h}, [3]float64{x, y + d, z + h}))
	return b.String()
}

// cylinder is a round block of radius r centred on (cx, cy): a circle on the floor is an ellipse of 1.2247r by 0.7071r.
func (p iso) cylinder(cx, cy, z, r, h float64) string {
	tx, ty := p.xy(cx, cy, z+h)
	rx, ry := r*1.2247449*p.u, r*0.7071068*p.u
	hu := h * p.u
	var b strings.Builder
	fmt.Fprintf(&b, `<path class="l" d="M%.1f %.1fL%.1f %.1fA%.1f %.1f 0 0 0 %.1f %.1fL%.1f %.1fZ"/>`, tx-rx, ty, tx-rx, ty+hu, rx, ry, tx+rx, ty+hu, tx+rx, ty)
	fmt.Fprintf(&b, `<path class="r" d="M%.1f %.1fA%.1f %.1f 0 0 0 %.1f %.1fL%.1f %.1fL%.1f %.1fZ"/>`, tx, ty+hu+ry, rx, ry, tx+rx, ty+hu, tx+rx, ty, tx, ty)
	fmt.Fprintf(&b, `<ellipse class="t" cx="%.1f" cy="%.1f" rx="%.1f" ry="%.1f"/>`, tx, ty, rx, ry)
	return b.String()
}

// screen is the monitor's face: a pale inset on the left plane of a block, with lines of text-like bars in the ink.
func (p iso) screen(x, y, w, z, h float64) string {
	var b strings.Builder
	b.WriteString(p.poly("scr", [3]float64{x + .25, y, z + .2}, [3]float64{x + w - .25, y, z + .2}, [3]float64{x + w - .25, y, z + h - .25}, [3]float64{x + .25, y, z + h - .25}))
	for i := range 3 {
		zz := z + h - .65 - float64(i)*.5
		ww := w - 1.1 - float64(i)*.5
		b.WriteString(p.poly("bar", [3]float64{x + .55, y, zz}, [3]float64{x + .55 + ww, y, zz}, [3]float64{x + .55 + ww, y, zz + .18}, [3]float64{x + .55, y, zz + .18}))
	}
	return b.String()
}

// isoScene is the picture: a platform with a stack of slabs, a cylinder, a monitor and a cube. The brand's seed moves the cylinder and the
// cube between two places and sets the height of the stack, so two projects do not draw the same table. Everything is drawn back to front.
// big adds the second stack and the small cube; a small scene is the platform, the stack and the monitor.
func isoScene(brand string, big bool) string {
	seed := brandSeed(brand)
	u := 34.0
	if !big {
		u = 28
	}
	// the frame: the platform's shadow reaches 8.5 units left of the origin, the monitor 1.2 units above it
	p := iso{u: u, ox: 8.7 * u, oy: 1.7 * u}
	flip := seedPick(seed, "iso-flip", 2) == 1
	stack := 2 + seedPick(seed, "iso-stack", 2)
	var b strings.Builder
	w, hgt := int(p.ox+8*isoCos*u+8), int(p.oy+8*u+8)
	fmt.Fprintf(&b, `<svg class="is-scene" viewBox="0 0 %d %d" preserveAspectRatio="xMidYMax meet" aria-hidden="true">`, w, hgt)
	b.WriteString(`<g>`)
	b.WriteString(p.box(0, 0, 0, 8, 8, .7, true)) // the platform
	type item struct {
		z, order float64
		svg      string
	}
	var items []item
	add := func(order, z float64, svg string) { items = append(items, item{z, order, svg}) }
	// the stack of slabs on the left, each a little smaller than the one under it
	for i := range stack {
		in := float64(i) * .35
		add(1.2+float64(i)*.01, .7+float64(i)*.5, p.box(.8+in, 3.9+in, .7+float64(i)*.5, 3.4-2*in, 3.2-2*in, .5, i == 0))
	}
	// the monitor at the back right, on a stand
	add(.5, .7, p.box(5.15, .9, .7, .9, .5, .6, true)+p.box(4.2, .9, 1.3, 3.4, .5, 2.4, false)+p.screen(4.2, 1.4, 3.4, 1.3, 2.4))
	cx, cy, cr := 2.2, 1.9, 1.15
	bx, by := 6.2, 5.3
	if flip {
		cx, cy, bx, by = 6.0, 5.3, 1.6, 1.4
	}
	add(cx+cy, .7, p.cylinder(cx, cy, .7, cr, 1.7))
	if big {
		add(bx+by+1.4, .7, p.box(bx, by, .7, 1.5, 1.5, 1.5, true))
		add(bx+by+1.5, 2.2, p.box(bx+.3, by+.3, 2.2, .9, .9, .9, false))
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].order < items[j].order })
	for _, it := range items {
		b.WriteString(it.svg)
	}
	b.WriteString(`</g></svg>`)
	return b.String()
}

// ---------- the project's own words ----------

var isoNumberRe = regexp.MustCompile(`[$€£]?\d[\d:.,]*%?`)

type isoFacts struct{ Big, Unit, Cap string }

// isoFactsOf is what the hero's plate says: the first short number in the items with the word after it, captioned by the eyebrow or the
// item it came from; with no number the plate says the brand. Nothing is invented.
func isoFactsOf(c *mockCtx) isoFacts {
	s := c.scr
	f := isoFacts{Big: c.spec.Brand, Cap: s.Eyebrow}
	from := ""
	for _, it := range s.Items {
		for _, src := range []string{it.Meta, it.Text, it.Title} {
			m := isoNumberRe.FindStringIndex(src)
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
	return f
}

// ---------- heroes ----------

func isoKick(t string) string {
	if strings.TrimSpace(t) == "" {
		return ""
	}
	return `<p class="is-kick">` + esc(t) + `</p>`
}

func isoStage(c *mockCtx, big, chip bool) string {
	var b strings.Builder
	b.WriteString(`<div class="is-stage" aria-hidden="true">` + isoScene(c.spec.Brand, big))
	if chip {
		f := isoFactsOf(c)
		b.WriteString(`<div class="is-chip"><p class="is-big">` + esc(f.Big))
		if f.Unit != "" {
			b.WriteString(`<small>` + esc(f.Unit) + `</small>`)
		}
		b.WriteString(`</p>`)
		if f.Cap != "" {
			b.WriteString(`<p class="is-note">` + esc(f.Cap) + `</p>`)
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

func isoLandingHero(c *mockCtx) string {
	s := c.scr
	return `<header class="lp-hero is-hero" data-k="hero"><div class="is-copy">` + isoKick(s.Eyebrow) + `<h1 class="display">` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "lede") + c.ctaButton("lg") + `</div>` + isoStage(c, true, true) + `</header>`
}

// isoShopHero: the headline and its line with the cart as a slab-edged link (no arrow, as in the house look) beside a small scene.
func isoShopHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="sp is-sp" data-k="header"><div class="is-copy"><h1>` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "sub"))
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(c.screenLink("link is-go", cart, `<span>`+esc(s.Cta)+`</span>`+iconBagAdd))
		} else {
			b.WriteString(`<span class="link is-go"><span>` + esc(s.Cta) + `</span>` + iconBagAdd + `</span>`)
		}
	}
	b.WriteString(`</div>` + isoStage(c, false, false) + `</header>`)
	return b.String()
}

// isoCountdownHero: the headline and the date beside a scene, the four units as four slabs; the clock keeps its tick attributes.
func isoCountdownHero(c *mockCtx) string {
	s := c.scr
	l, t := c.cdLook(), c.countdownTarget()
	h1, ledes := c.cdNames()
	var b strings.Builder
	b.WriteString(`<header class="cd-mast is-cd" data-k="hero"><div class="is-copy">` + isoKick(s.Eyebrow) + h1)
	for _, lede := range ledes {
		b.WriteString(pText(lede, "lede"))
	}
	b.WriteString(`<p class="is-date">` + esc(t.Format("2 January 2006")))
	if place(s.Tagline) {
		b.WriteString(` · ` + esc(s.Tagline))
	}
	b.WriteString(`</p>`)
	if len(s.Items) > 0 {
		b.WriteString(`<a class="cd-begin is-begin" href="#schedule">Begin</a>`)
	}
	b.WriteString(`</div>` + isoStage(c, false, false) + c.cdClock(l, t) + `</header>`)
	return b.String()
}

func isoBlogHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="bh is-bh" data-k="header"><div class="is-copy">` + isoKick(s.Eyebrow) + `<h1>` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "lede"))
	if featured := blogFlavour(c.spec.Mood) == flPaper && len(s.Items) >= 3; !featured && s.Cta != "" {
		b.WriteString(`<div class="acts-row"><button type="button" class="btn ghost chip">` + esc(s.Cta) + `</button></div>`)
	}
	b.WriteString(`</div>` + isoStage(c, false, false) + `</header>`)
	return b.String()
}

func isoPortfolioHero(c *mockCtx) string {
	s := c.scr
	return `<header class="pfh is-bh" data-k="header"><div class="is-copy">` + isoKick(s.Eyebrow) + `<h1 class="display">` + esc(s.Headline) + `</h1><div class="pfd">` + pText(s.Tagline, "cnt") + ghostIf(s.Cta) + `</div></div>` + isoStage(c, false, false) + `</header>`
}

// ---------- the stylesheet ----------

func isoCSS(c *mockCtx) string {
	css := isoBaseCSS + isoLandingCSS + isoShopCSS + isoCountdownCSS + isoContentCSS + isoToolsCSS
	t := c.tok
	icon := func(shapes string) string {
		return dataURI(fmt.Sprintf(`<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 48 48'><g stroke='%s' stroke-width='2.2' stroke-linejoin='round'>%s</g></svg>`, t.Ink, shapes))
	}
	// three little solids in the three face tones: a cube, a slab and a cylinder, each at 30 degrees
	cube := icon(fmt.Sprintf(`<polygon fill='%[3]s' points='24,6 40,15 24,24 8,15'/><polygon fill='%[2]s' points='8,15 24,24 24,42 8,33'/><polygon fill='%[1]s' points='24,24 40,15 40,33 24,42'/>`, t.Extra["deep"], t.Extra["mid"], t.Extra["lite"]))
	slab := icon(fmt.Sprintf(`<polygon fill='%[3]s' points='24,14 42,23 24,32 6,23'/><polygon fill='%[2]s' points='6,23 24,32 24,40 6,31'/><polygon fill='%[1]s' points='24,32 42,23 42,31 24,40'/>`, t.Extra["deep"], t.Extra["mid"], t.Extra["lite"]))
	cyl := icon(fmt.Sprintf(`<path fill='%[2]s' d='M10 14V34A14 7 0 0 0 38 34V14Z'/><path fill='%[1]s' d='M24 41A14 7 0 0 0 38 34V14H24Z'/><ellipse fill='%[3]s' cx='24' cy='14' rx='14' ry='7'/>`, t.Extra["deep"], t.Extra["mid"], t.Extra["lite"]))
	return strings.NewReplacer(
		"@CUBE", cube, "@SLAB", slab, "@CYL", cyl,
		"@SANS", fontStacks["sans"],
		"@L", "@st .app[data-fl]", "@S", "@st .app.shop[data-flavour]", "@C", "@st .app.cd[data-look]",
		"@B", "@st .app .bp", "@P", "@st .app .ps", "@D", "@st .app[data-shell]", "@X", "@st .app.px", "@A", "@st .app",
	).Replace(css)
}

// isoBaseCSS: the ground (cream with a faint rhombus floor under the first screen), the slab (an ink outline and a hard shadow to the lower
// left), the deep square-shouldered UI and the scene's three faces.
const isoBaseCSS = `
@st{--font:@SANS;--ui:@SANS;--r:.75rem;--r-sm:.5rem;--wide:72rem;--is-bd:2.5px;--is-slab:-.5rem .5rem 0 var(--st-ink);--is-slab-s:-.3rem .3rem 0 var(--st-ink);--field:var(--st-surface);--glass:transparent;--on-p:var(--st-on-action);color-scheme:light}
@A,@A[data-fl],@A.shop[data-flavour],@A.cd[data-look]{background:transparent}
@A::before{content:"";position:absolute;z-index:-1;inset:0 0 auto 0;height:min(100%,44rem);background:repeating-linear-gradient(30deg,var(--st-floor) 0 1px,transparent 1px 3.1rem),repeating-linear-gradient(150deg,var(--st-floor) 0 1px,transparent 1px 3.1rem);-webkit-mask-image:linear-gradient(#000 40%,transparent);mask-image:linear-gradient(#000 40%,transparent);pointer-events:none}
@A{position:relative;isolation:isolate}
@st ::selection{background:var(--st-accent);color:var(--st-ink)}
@A a:focus-visible,@A button:focus-visible,@A summary:focus-visible{outline:3px solid var(--st-ink);outline-offset:3px;border-radius:.5rem}
@A h1,@A h2,@A h3{font-family:var(--font);font-weight:700;letter-spacing:-.035em;color:var(--st-ink)}
@A .btn,@A .lpb{min-height:3rem;height:auto;padding:0 1.5rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-deep);color:var(--st-on-action);box-shadow:var(--is-slab-s);font:600 1rem/1 var(--font);letter-spacing:-.005em;filter:none;transition:transform .12s ease-out,box-shadow .12s ease-out}
@A .btn:hover{background:var(--st-deep);filter:none;transform:translate(-.15rem,.15rem);box-shadow:-.15rem .15rem 0 var(--st-ink)}
@A .btn:active{transform:translate(-.3rem,.3rem);box-shadow:0 0 0 var(--st-ink)}
@A .btn.lg{min-height:3.5rem;padding:0 1.875rem;font-size:1.0625rem}
@A .btn.ghost{background:var(--st-surface);color:var(--st-ink)}
@A .btn.ghost:hover{background:var(--st-lite);color:var(--st-ink)}
@A .link{color:var(--st-link);font-weight:600}
@A .lede,@A .sub{color:var(--st-muted)}
@A .eyb,@A .lbl{color:var(--st-muted);font-weight:500;letter-spacing:0;text-transform:none}
@A .tb{position:relative;z-index:5;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 1.25rem;width:100%;height:auto;min-height:0;padding:.875rem max(var(--gutter),calc(50% - 36rem));overflow:visible;mask:none;animation:none;border:0;border-bottom:var(--is-bd) solid var(--st-ink);background:var(--st-surface)}
@A .tb .brand i{border:2px solid var(--st-ink);border-radius:.375rem;background:var(--st-deep);color:var(--st-on-action)}
@A .tb .brand span{white-space:normal;font-weight:700;letter-spacing:-.03em;color:var(--st-ink)}
@A .tb nav{margin-left:auto;flex:0 1 auto;min-width:0;max-width:100%;flex-wrap:wrap;gap:.25rem}
@A .tb nav a{padding:.5rem .875rem;border-radius:.5rem;color:var(--st-muted);font-size:.9375rem;font-weight:600}
@A .tb nav a:hover{color:var(--st-ink)}
@A .tb nav a.on{background:var(--st-lite);color:var(--st-ink);box-shadow:inset 0 0 0 2px var(--st-ink)}
@A .tb nav a.on::after{display:none}
@A .tbr{margin-left:0}
@A .mn{padding:1.5rem var(--gutter) 4rem}
@A .page{max-width:var(--wide);gap:1.5rem}
@A .is-kick{align-self:flex-start;margin:0 0 1.25rem;padding:.3rem .875rem;border:2px solid var(--st-ink);border-radius:.5rem;background:var(--st-accent);color:var(--st-ink);box-shadow:-.2rem .2rem 0 var(--st-ink);font:700 .9375rem/1.4 var(--font);letter-spacing:0;text-transform:none}
@A .is-copy{display:flex;flex-direction:column;align-items:flex-start;min-width:0}
@A .is-copy h1{max-width:14ch;font-size:clamp(2.5rem,1rem + 4.4vw,4.5rem);line-height:1.02;letter-spacing:-.045em;text-wrap:balance;overflow-wrap:anywhere}
@A .is-copy .lede,@A .is-copy .sub{max-width:30rem;margin-top:1.25rem;color:var(--st-muted);font-size:1.1875rem;font-weight:500;line-height:1.5}
@A .is-copy .btn{margin-top:1.75rem}
@A .is-stage{position:relative;display:flex;align-items:flex-end;justify-content:center;width:100%;max-width:34rem;margin-inline:auto}
@A .is-scene{display:block;width:100%;height:auto;max-height:26rem}
@A .is-scene polygon,@A .is-scene path,@A .is-scene ellipse{stroke:var(--st-ink);stroke-width:2.5px;stroke-linejoin:round;vector-effect:non-scaling-stroke}
@A .is-scene .t{fill:var(--st-lite)}
@A .is-scene .l{fill:var(--st-mid)}
@A .is-scene .r{fill:var(--st-deep)}
@A .is-scene .sh{fill:var(--st-shade);stroke:none}
@A .is-scene .scr{fill:var(--st-lite)}
@A .is-scene .bar{fill:var(--st-accent)}
@A .is-chip{position:absolute;left:0;top:6%;max-width:60%;padding:.875rem 1.125rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-surface);box-shadow:var(--is-slab-s)}
@A .is-big{display:flex;align-items:baseline;flex-wrap:wrap;gap:.375rem;font:700 clamp(2.25rem,1rem + 2.6vw,3.5rem)/.95 var(--font);letter-spacing:-.05em;color:var(--st-ink);font-variant-numeric:tabular-nums;overflow-wrap:anywhere}
@A .is-big small{font:600 1rem/1 var(--font);letter-spacing:-.01em;color:var(--st-muted)}
@A .is-note{margin-top:.375rem;color:var(--st-muted);font-size:.9375rem;font-weight:500;line-height:1.3}
@A .sq,@A .ctl{border:2px solid var(--st-ink);border-radius:.5rem;background:var(--st-surface);color:var(--st-ink)}
@A .tags li,@A .chip:not(.btn){border:2px solid var(--st-ink);border-radius:.5rem;background:var(--st-lite);color:var(--st-ink)}
`

const isoLandingCSS = `
@L .lp-tb .tbr{display:none}
@L .lp-tb nav{margin:0 0 0 auto}
@media(max-width:40rem){@L .lp-tb{flex-wrap:nowrap}@L .lp-tb .brand{flex:1 1 auto;min-width:0}@L .lp-tb .brand span{font-size:1.0625rem}@L .lp-tb .tbr{display:flex;margin-left:auto}@L .lp-tb .lp-next{padding:.5rem .75rem;border:2px solid var(--st-ink);border-radius:.5rem;background:var(--st-lite);color:var(--st-ink);box-shadow:none}}
@L .lp-mn{padding-bottom:0}
@L .lp{gap:2.5rem}
@L .lp>*+*{margin-top:0}
@L .is-hero{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.05fr);gap:2rem;align-items:center;padding:2.5rem 0 1rem}
@media(max-width:52rem){@L .is-hero{grid-template-columns:minmax(0,1fr);gap:1.5rem;padding-top:1.5rem}@L .is-chip{position:relative;top:auto;max-width:none;margin-bottom:1rem}@L .is-stage{flex-direction:column-reverse;align-items:stretch}}
@L .points{display:grid;grid-template-columns:repeat(auto-fit,minmax(14.5rem,1fr));gap:1.75rem}
@L .pt{position:relative;display:flex;flex-direction:column;gap:.5rem;min-height:0;padding:5.5rem 1.5rem 1.5rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-surface);box-shadow:var(--is-slab);cursor:default}
@L .pt:nth-child(3n+2){background:var(--st-lite)}
@L .pt::before{content:"";position:absolute;left:1.5rem;top:1.25rem;width:3.5rem;height:3.5rem;background:@CUBE center/contain no-repeat}
@L .pt:nth-child(3n+2)::before{background-image:@SLAB}
@L .pt:nth-child(3n+3)::before{background-image:@CYL}
@L .pt .idx{display:none}
@L .pt h3{font-size:1.3125rem;line-height:1.15;letter-spacing:-.03em}
@L .pt p{margin:0;padding:0;color:var(--st-muted);font-size:1rem;line-height:1.5}
@L .plans{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:1.75rem}
@L .plan{display:flex;flex-direction:column;align-items:flex-start;gap:.5rem;min-height:0;padding:1.75rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-surface);box-shadow:var(--is-slab);cursor:default}
@L .plan:nth-child(3n+2){background:var(--st-deep);color:var(--st-on-action)}
@L .plan:nth-child(3n+2) h3,@L .plan:nth-child(3n+2) .price{color:var(--st-on-action)}
@L .plan:nth-child(3n+2) p,@L .plan:nth-child(3n+2) .per{color:var(--st-on-action)}
@L .plan h3{font-size:1.25rem}
@L .plan .price{font:700 clamp(2.5rem,1rem + 3vw,3.5rem)/1 var(--font);letter-spacing:-.05em}
@L .plan .per{color:var(--st-muted)}
@L .plan p{margin:0;color:var(--st-muted)}
@L .plan .btn.ghost{margin-top:auto}
@L .plan:nth-child(3n+2) .btn.ghost{background:var(--st-surface);color:var(--st-ink)}
@media(max-width:52rem){@L .plans{grid-template-columns:minmax(0,1fr)}}
@L .lp-fw{padding:2.5rem var(--gutter) 0}
@L .lp-end{display:grid;grid-template-columns:minmax(0,3fr) minmax(0,2fr);gap:1.75rem;margin-top:0}
@L .lp-el,@L .lp-er{display:flex;flex-direction:column;gap:1.75rem}
@L .lp-big{flex:1;display:flex;flex-direction:column;justify-content:flex-end;padding:2rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-deep);color:var(--st-on-action);box-shadow:var(--is-slab)}
@L .lp-big h2{max-width:14ch;color:var(--st-on-action);font-size:clamp(1.75rem,1rem + 2.4vw,3rem);line-height:1.05;letter-spacing:-.04em}
@L .lp-cta{display:flex;padding:0;background:none}
@L .lp-cta .lpb::after,@L .lp-cta .ic,@L .lp-cta svg{display:none}
@L .lp-cta .lpb{min-height:3.5rem;padding:0 1.875rem;background:var(--st-surface);color:var(--st-ink);box-shadow:var(--is-slab-s)}
@L .lp-art{flex:1;min-height:9rem;overflow:hidden;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-lite);box-shadow:var(--is-slab)}
@L .lp-art svg{display:none}
@L .lp-links{display:flex;flex-wrap:wrap;align-items:center;gap:.75rem 1.5rem;padding:1.25rem 0;border-top:var(--is-bd) solid var(--st-ink);background:none}
@L .lp-foot nav a{color:var(--st-muted);font-weight:600}
@L .lp-foot nav a.on{color:var(--st-ink)}
@L .lp-fine{padding:.5rem 0 2.5rem;color:var(--st-muted)}
@media(max-width:52rem){@L .lp-end{grid-template-columns:minmax(0,1fr)}}
`

const isoShopCSS = `
@S .ann{min-height:0;padding:.5rem var(--gutter);background:var(--st-deep);color:var(--st-on-action);font:600 .875rem/1.3 var(--font);text-align:center}
@S .ann p{color:inherit}
@S .sh{display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 1.25rem;width:100%;max-width:none;min-height:0;margin:0;padding:.875rem max(var(--gutter),calc(50% - 36rem));border-bottom:var(--is-bd) solid var(--st-ink);background:var(--st-surface)}
@S .wm{padding:0;font:700 1.25rem/1 var(--font);letter-spacing:-.04em;color:var(--st-ink)}
@S .sh nav{flex:1;display:flex;flex-wrap:wrap;justify-content:flex-end;gap:.25rem;padding:0;mask:none;animation:none;overflow:visible}
@S .sh nav a{padding:.5rem .875rem;border-radius:.5rem;color:var(--st-muted);font-size:.9375rem;font-weight:600}
@S .sh nav a[aria-current]{background:var(--st-lite);color:var(--st-ink);box-shadow:inset 0 0 0 2px var(--st-ink)}
@S .srch{color:var(--st-muted)}
@S .bag b{border:2px solid var(--st-ink);background:var(--st-accent);color:var(--st-ink)}
@S .mn.pg-shelf,@S .mn.pg-product,@S .mn.pg-cart{padding:0 0 4rem}
@S .sx{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-inline:auto}
@S .is-sp{display:grid;grid-template-columns:minmax(0,1.1fr) minmax(0,1fr);gap:2rem;align-items:center;padding:2.5rem 0 1.5rem}
@S .is-sp .is-copy h1{max-width:12ch;font-size:clamp(2.5rem,1rem + 4vw,4rem)}
@S .is-go{display:inline-flex;align-items:center;gap:.625rem;margin-top:1.75rem;padding:.75rem 1.25rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-deep);color:var(--st-on-action);box-shadow:var(--is-slab-s);font:600 1rem/1 var(--font)}
@S .is-go svg{width:1.25rem;height:1.25rem}
@S .is-go:hover{transform:translate(-.15rem,.15rem);box-shadow:-.15rem .15rem 0 var(--st-ink)}
@media(max-width:52rem){@S .is-sp{grid-template-columns:minmax(0,1fr)}@S .is-sp .is-stage{max-width:20rem}}
@S .tbar{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.5rem 1rem;min-height:0;margin:0 0 1.75rem;padding:.625rem 1rem;border:2px solid var(--st-ink);border-radius:.75rem;background:var(--st-surface);font-size:.9375rem}
@S .tf{color:var(--st-ink)}
@S .cnt,@S .lb{color:var(--st-muted)}
@S .shelf{--rg:0px;display:grid;grid-template-columns:repeat(var(--c),minmax(0,1fr));gap:1.75rem}
@S .product{display:flex;flex-direction:column;min-width:0;padding:.75rem .75rem 1.25rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-surface);box-shadow:var(--is-slab);overflow:visible}
@S .product:nth-child(3n+2){background:var(--st-lite)}
@S .product>.plate{border:2px solid var(--st-ink);border-radius:.5rem;margin:0;background:var(--st-bg) repeating-linear-gradient(30deg,var(--st-floor) 0 1px,transparent 1px 1.6rem),repeating-linear-gradient(150deg,var(--st-floor) 0 1px,transparent 1px 1.6rem)}
@S .plate.pa svg{inset:8%;width:84%;height:84%}
@S .product>h3{margin:1rem .5rem 0;font:700 1.125rem/1.2 var(--font);letter-spacing:-.03em}
@S .product>.t{margin:.25rem .5rem 0;color:var(--st-muted);font-size:.9375rem;line-height:1.45}
@S .product>.cost{margin:auto .5rem 0;padding-top:1rem;font:700 1.25rem/1 var(--font);letter-spacing:-.03em}
@S .product>footer{margin:.75rem .5rem 0}
@S .product>footer .btn{width:100%}
@S .price{font-family:var(--font);font-weight:700}
@S .badge{border:2px solid var(--st-ink);border-radius:.375rem;background:var(--st-accent);color:var(--st-ink);font:700 .8125rem var(--font)}
@S .gal .plate{border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-lite)}
@S .pdx{gap:2.5rem}
@S .info h1{font-size:clamp(2rem,1rem + 2.6vw,3rem)}
@S .pill span{border:2px solid var(--st-ink);border-radius:.5rem}
@S .pill:has(input:checked) span{background:var(--st-deep);color:var(--st-on-action)}
@S .qty,@S .lq{border:2px solid var(--st-ink);border-radius:.5rem}
@S .buyrow .btn{border-radius:.75rem}
@S .acc,@S .accs{border-color:var(--st-ink)}
@S .rc .plate{background:var(--st-lite)}
@S .cartx{gap:2rem}
@S .line{border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-surface);box-shadow:var(--is-slab-s);padding:.75rem 1rem;margin-bottom:1rem}
@S .line .plate{border:2px solid var(--st-ink);background:var(--st-lite);border-radius:.375rem}
@S .th{border-bottom-color:var(--st-ink)}
@S .sumpanel{padding:1.5rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-deep);color:var(--st-on-action);box-shadow:var(--is-slab)}
@S .sumpanel *{color:inherit}
@S .sumpanel .btn{background:var(--st-surface);color:var(--st-ink)}
@S .sf{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin:3rem auto 0;padding:0;background:none;color:var(--st-ink)}
@S .fg{padding:2rem 0;border-top:var(--is-bd) solid var(--st-ink)}
@S .fh{font:700 1.0625rem var(--font);letter-spacing:-.02em}
@S .fc,@S .fs,@S .em{color:var(--st-muted)}
@S .nlf{border:2px solid var(--st-ink);border-radius:.5rem;background:var(--st-surface)}
@media(max-width:40rem){@S .sh nav{display:none}@S .sh:has(.bg[open]) nav{display:flex;flex-basis:100%;justify-content:flex-start}@S .sh .bg{display:block}@S .sh .srch{margin-left:auto}@S .shelf{grid-template-columns:repeat(2,minmax(0,1fr));gap:1.25rem}@S .product>h3{font-size:1.0625rem;overflow-wrap:anywhere}@S .product>footer .btn{padding:0 .75rem;font-size:.9375rem}@S .is-sp .is-stage{display:none}}
`

const isoCountdownCSS = `
@st .cd-main{position:relative;isolation:isolate}
@C{--cd-pad:var(--gutter);--cd-t-cap:.875rem;--cd-track:0;--cd-t-clock:clamp(2.5rem,1.2rem + 4vw,4.5rem);background:transparent}
@C .cd-ebar{display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 1.25rem;padding:.875rem max(var(--gutter),calc(50% - 36rem));border:0;border-bottom:var(--is-bd) solid var(--st-ink);background:var(--st-surface)}
@C .cd-mono{gap:.5rem}
@C .cd-mono svg{width:1.5rem;height:1.5rem;color:var(--st-deep)}
@C .cd-mono span{font:700 1.125rem/1 var(--font);letter-spacing:-.03em;text-transform:none;color:var(--st-ink)}
@C .cd-elinks{margin-left:auto;gap:.25rem}
@C .cd-elinks a{padding:.5rem .875rem;border-radius:.5rem;font:600 .9375rem/1 var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted);box-shadow:none}
@C .cd-elinks a[aria-current]{background:var(--st-lite);color:var(--st-ink);box-shadow:inset 0 0 0 2px var(--st-ink)}
@C .cd-ebar .btn{min-height:2.5rem;padding:0 1.25rem;font-size:.9375rem}
@C .cd-dots{display:none}
@C .cd-mast.is-cd{display:grid;grid-template-columns:minmax(0,1.1fr) minmax(0,1fr);gap:1.5rem 2rem;align-items:center;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:3rem 0 1.5rem}
@C .is-cd .is-copy h1{max-width:12ch}
@C .is-cd .is-copy .lede{font-style:normal}
@C .is-date{margin-top:1.5rem;padding:.5rem 1rem;border:var(--is-bd) solid var(--st-ink);border-radius:.5rem;background:var(--st-accent);box-shadow:var(--is-slab-s);color:var(--st-ink);font:700 1rem/1.3 var(--font)}
@C .is-begin{margin-top:1.5rem;color:var(--st-link);font:700 1rem var(--font);letter-spacing:0;text-transform:none}
@C .is-cd .is-stage{max-width:28rem}
@C .is-cd .clk{grid-column:1/-1;width:100%;max-width:none;margin:1rem 0 0}
@C .is-cd .when{order:2;margin:1.25rem 0 0;color:var(--st-muted);font:600 .9375rem/1.3 var(--font);font-style:normal;text-align:left}
@C .is-cd .clock{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:1.5rem;max-width:none;padding:0;border:0}
@C .is-cd .clock>div{display:flex;flex-direction:column;gap:.5rem;min-width:0;padding:1.5rem 1.25rem 1.25rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-surface);box-shadow:var(--is-slab)}
@C .is-cd .clock>div::before{display:none}
@C .is-cd .clock>div:nth-child(2){background:var(--st-lite)}
@C .is-cd .clock>div:nth-child(3){background:var(--st-accent)}
@C .is-cd .clock>div:nth-child(4){background:var(--st-deep)}
@C .is-cd .clock>div:nth-child(4) b,@C .is-cd .clock>div:nth-child(4) span{color:var(--st-on-action)}
@C .is-cd .clock b{font-size:var(--cd-t-clock);font-weight:700;letter-spacing:-.05em;line-height:1;color:var(--st-ink)}
@C .is-cd .clock span{margin:0;font:600 1rem/1 var(--font);letter-spacing:0;text-transform:none;color:var(--st-ink)}
@media(max-width:52rem){@C .cd-mast.is-cd{grid-template-columns:minmax(0,1fr)}@C .is-cd .is-stage{display:none}@C .is-cd .clock{grid-template-columns:repeat(2,minmax(0,1fr));gap:1.25rem}}
@C .cd-ch{display:grid;grid-template-columns:minmax(0,2fr) minmax(0,3fr);gap:1.75rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:1.75rem 0 0;border:0}
@C .cd-side,@C .cd-body{padding:1.5rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-surface);box-shadow:var(--is-slab)}
@C .cd-side{background:var(--st-lite)}
@C .cd-side .lbl{font:600 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-side h2,@C h1.cd-t{font-size:clamp(1.75rem,1rem + 2vw,2.5rem);line-height:1.05;letter-spacing:-.04em}
@C .cd-side .lede{margin-top:.75rem;color:var(--st-ink);font-size:1.0625rem;font-style:normal}
@C .rows{border-top:0;display:flex;flex-direction:column}
@C .sched .row{padding:.875rem 0;border-bottom:2px solid var(--st-ink)}
@C .sched .row:last-child{border-bottom:0}
@C .sched .t{min-width:3.5rem;font:700 1rem var(--font);letter-spacing:-.02em;color:var(--st-ink)}
@C .sched .rt b{font:700 1.125rem/1.2 var(--font);letter-spacing:-.025em}
@C .sched .rt small{color:var(--st-muted);font-size:.9375rem;font-style:normal}
@C .fld .lbl{font:600 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-ink)}
@C .inp{border:2px solid var(--st-ink);border-radius:.5rem;background:var(--st-surface);color:var(--st-muted)}
@C .cd-choice{border:2px solid var(--st-ink);border-radius:.75rem;background:var(--st-surface)}
@C .cd-choice[aria-pressed=true]{background:var(--st-lite);box-shadow:var(--is-slab-s)}
@C .btn.lg{min-height:3.5rem;padding:0 1.875rem}
@C .cd-sign{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-top:1.75rem;padding:2rem 1.5rem;align-items:flex-start;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-accent);box-shadow:var(--is-slab);text-align:left}
@C .cd-sign svg{display:none}
@C .cd-sign b{font:700 clamp(1.75rem,1rem + 2vw,2.5rem)/1.05 var(--font);font-style:normal;letter-spacing:-.04em;color:var(--st-ink)}
@C .cd-sign span,@C .cd-foot{font:600 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-ink)}
@C .cd-foot{width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:1.25rem 0 3rem;color:var(--st-muted)}
@media(max-width:52rem){@C .cd-ch{grid-template-columns:minmax(0,1fr)}}
`

const isoContentCSS = `
@A:has(.bp) .tb .brand span,@A:has(.ps) .tb .brand span{font:700 1.125rem/1.1 var(--font);letter-spacing:-.03em;text-transform:none}
@A:has(.bp) .tb .brand i,@A:has(.ps) .tb .brand i{display:grid}
@B .is-bh,@P .is-bh{display:grid;grid-template-columns:minmax(0,1.3fr) minmax(0,1fr);gap:2rem;align-items:center;padding:2rem 0 1rem}
@B .is-bh .is-stage,@P .is-bh .is-stage{max-width:22rem}
@B .is-bh .lede,@P .is-bh .cnt{max-width:32rem;margin-top:1.25rem;color:var(--st-muted);font:500 1.1875rem/1.5 var(--font);letter-spacing:0}
@B .is-bh .acts-row{margin-top:1.25rem}
@P .pfd{display:flex;flex-wrap:wrap;align-items:center;gap:1.25rem 1.5rem}
@media(max-width:52rem){@B .is-bh,@P .is-bh{grid-template-columns:minmax(0,1fr)}@B .is-bh .is-stage,@P .is-bh .is-stage{display:none}}
@B .copy,@B .thr,@B .fr .ft{font-family:var(--font)}
@B .fr{gap:1.5rem;margin-top:0;padding:.75rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-lite);box-shadow:var(--is-slab)}
@B .fr .pl{border:2px solid var(--st-ink);border-radius:.5rem}
@B .fr .ft{padding:1.25rem}
@B .fr h2{max-width:none;font-size:clamp(1.5rem,1rem + 1.6vw,2.25rem);line-height:1.08;letter-spacing:-.04em}
@B .fr .deck{max-width:26rem;color:var(--st-ink);font-size:1.0625rem}
@B .mr{color:var(--st-muted);font:600 .875rem var(--font);letter-spacing:0;text-transform:none}
@B .fr .mr,@B .fr .cnt2{color:var(--st-ink)}
@B .cnt2{font:700 .875rem var(--font);letter-spacing:0;color:var(--st-muted)}
@B .idx{margin-top:1rem}
@B .stat{padding:0;border:0;font:600 1rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@B .stat b{color:var(--st-ink);font-weight:700}
@B .tools{margin:0;padding:.5rem 0;border-block:var(--is-bd) solid var(--st-ink)}
@B .ctl{height:2.25rem;padding:0 .875rem;font:600 .9375rem var(--font)}
@B .cards{margin-top:1.5rem;gap:1.75rem}
@B .story{padding:.75rem .75rem 1.25rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-surface);box-shadow:var(--is-slab)}
@B .story:nth-child(3n+2){background:var(--st-lite)}
@B .story .pl,@B .cards .pl{border:2px solid var(--st-ink);border-radius:.5rem}
@B .story :is(h2,h3){max-width:none;margin:1rem .5rem 0;font:700 1.125rem/1.2 var(--font);letter-spacing:-.03em}
@B .story .mr{margin:.75rem .5rem 0}
@B .story .deck{margin:.5rem .5rem 0;color:var(--st-muted)}
@B .bf{margin-top:2rem;padding:1.5rem 0 0;border-top:var(--is-bd) solid var(--st-ink);background:none;color:var(--st-muted)}
@B .bf>span{color:var(--st-ink);font-weight:700}
@B .ah{align-items:flex-start;padding:2rem 1.5rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-lite);box-shadow:var(--is-slab);text-align:left}
@B .ah h1{font-size:clamp(2rem,1rem + 3vw,3.5rem);line-height:1.03;letter-spacing:-.045em}
@B .ah .eyb{color:var(--st-ink)}
@B .ar>.pl{max-width:none;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem}
@B .bdy{gap:1.75rem}
@B .side{padding:1.25rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-surface);box-shadow:var(--is-slab-s)}
@B .copy p{font-size:1.125rem;line-height:1.65}
@B .copy .note{font-style:normal}
@B .toc{border-radius:.5rem;border-color:var(--st-ink)}
@B .thread,@B .thr{padding:1.5rem 0;border-top:var(--is-bd) solid var(--st-ink)}
@P .pfh{padding-top:2rem}
@P .work{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:1.75rem;margin-top:.5rem}
@P .tile{display:flex;flex-direction:column;padding:.75rem .75rem 1.25rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-surface);box-shadow:var(--is-slab)}
@P .tile:nth-child(3n+2){background:var(--st-lite)}
@P .tile .pl{border:2px solid var(--st-ink);border-radius:.5rem;aspect-ratio:4/3;margin-top:0}
@P .tile h2{margin:1rem .5rem 0;font:700 1.25rem/1.15 var(--font);letter-spacing:-.03em}
@P .tile p{max-width:none;margin:.25rem .5rem 0;color:var(--st-muted);font-size:1rem}
@P .tile .stamp{margin-top:.5rem;color:var(--st-ink);font-weight:700;font-variant-numeric:tabular-nums}
@media(max-width:40rem){@P .work{grid-template-columns:minmax(0,1fr)}}
@P.cs .hero-plate .pl,@P .pair .pl{border:var(--is-bd) solid var(--st-ink);border-radius:.75rem}
@P .facts{padding:1.25rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-lite);box-shadow:var(--is-slab-s)}
@P .facts>div{border-bottom-color:var(--st-ink)}
@P .pff{margin:2rem 0 0;padding:1.5rem 0;border-top:var(--is-bd) solid var(--st-ink);background:none;color:var(--st-muted)}
@P .pff .fw,@P .wd{display:none}
@P .pff a,@P .pff .fl span{color:var(--st-muted)}
@P .pff a:hover{color:var(--st-ink)}
@st .ph{padding:1.5rem 0 1rem;border:0;border-bottom:var(--is-bd) solid var(--st-ink)}
@st .ph h1{font-size:clamp(2rem,1rem + 3vw,3.25rem);letter-spacing:-.045em}
@st .gm{gap:2rem}
@st .board{gap:.875rem}
@st .cell{border:var(--is-bd) solid var(--st-ink);border-radius:.625rem;background:var(--st-surface);box-shadow:var(--is-slab-s)}
@st .cell:nth-child(3n+2){background:var(--st-lite)}
@st .cell:hover{background:var(--st-accent)}
@st .cell.lit{background:var(--st-deep)}
@st .gm .ctl{display:flex;flex-direction:column;gap:1rem}
@st .hud{border:0;display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:.875rem}
@st .hud .row{flex-direction:column;align-items:flex-start;gap:.25rem;padding:1rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-surface);box-shadow:var(--is-slab-s)}
@st .hud .big{font:700 2rem/1 var(--font);letter-spacing:-.05em}
@st .lbl.lbl{color:var(--st-muted)}
@st .ctl .rows:not(.hud){border-top:var(--is-bd) solid var(--st-ink)}
@st .rank{font:700 1rem var(--font);color:var(--st-ink)}
@st .bar{height:.875rem;border:2px solid var(--st-ink);border-radius:.375rem;background:var(--st-surface)}
@st .bar i{border-radius:0;background:var(--st-deep)}
@st .gcab{border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;box-shadow:var(--is-slab);background:var(--st-surface)}
@st .gcard{border:2px solid var(--st-ink);border-radius:.75rem;background:var(--st-surface)}
@st .gbar{border:2px solid var(--st-ink);border-radius:.375rem;background:var(--st-surface)}
@st .gbar i{background:var(--st-deep)}
`

const isoToolsCSS = `
@D{--sel:var(--st-lite);--ok-t:var(--st-mid);--warn-t:var(--st-accent);--bad-t:var(--st-deep)}
@D .mn{padding:1.25rem var(--gutter) 3rem}
@D .page.ap{max-width:none;gap:1.25rem}
@D .ap .ph{padding:1.25rem 0;border:0;border-bottom:var(--is-bd) solid var(--st-ink)}
@D .ap .ph h1{font-size:clamp(1.75rem,1rem + 2vw,2.5rem);letter-spacing:-.045em}
@D .ap .compose{padding:.5rem .5rem .5rem 1.25rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-surface);box-shadow:var(--is-slab-s)}
@D .ap .rows{display:flex;flex-direction:column;gap:1.125rem;padding:0;border:0;background:none}
@D .ap .row{flex-direction:row;padding:1rem 1.25rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-surface);box-shadow:var(--is-slab-s)}
@D .ap .row::before{display:none}
@D .ap .rows .row:hover{background:var(--st-lite)}
@D .ap .rt b{font:700 1.0625rem/1.25 var(--font);letter-spacing:-.02em}
@D .ap .s-done .rt b{color:var(--st-ink)}
@D .ap .rt small{color:var(--st-muted)}
@D .ap .meta{padding:.125rem .625rem;border:2px solid var(--st-ink);border-radius:.375rem;background:var(--st-lite);color:var(--st-ink)}
@A .meta,@A .s-done .meta,@A .s-bad .meta{color:var(--st-ink)}
@D .ap .mk{border-color:var(--st-ink);background:var(--st-surface);color:var(--st-ink)}
@D .ap .s-done .mk{background:var(--st-accent)}
@D .ap .prog,@D .ap .cal,@D .ap .col,@D .ap .matrix{border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-surface);box-shadow:var(--is-slab-s)}
@D .ap .sum{padding:1.5rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-deep);color:var(--st-on-action);box-shadow:var(--is-slab)}
@D .ap .sum,@D .ap .sum span{color:var(--st-on-action)}
@D .ap .sum b{font:700 2.25rem/1 var(--font);letter-spacing:-.05em;color:var(--st-on-action)}
@D .ap .sum .bar{background:var(--st-surface)}
@D .ap .sum .bar i{background:var(--st-mid)}
@D .ap .cal,@D .ap .matrix{box-shadow:none}
@D .ap .cal{padding-block:.75rem}
@D .ap .col{padding:.75rem}
@D .ap .col .card{padding:.75rem;border:2px solid var(--st-ink);border-radius:.5rem;background:var(--st-bg)}
@D .slot{border:2px solid var(--st-ink);border-radius:.5rem;background:var(--st-lite);box-shadow:none;color:var(--st-ink)}
@D .slot small,@D .slot .meta{color:var(--st-ink)}
@D .agenda li{padding:1rem 1.25rem;margin-bottom:1rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-surface);box-shadow:var(--is-slab-s)}
@D .inp{border:2px solid var(--st-ink);border-radius:.5rem;background:var(--st-surface)}
@D .pill{border:2px solid var(--st-ink);border-radius:.375rem}
@D .sw{border:2px solid var(--st-ink);background:var(--st-surface)}
@D .sw::after{background:var(--st-ink)}
@D .sw.on{background:var(--st-deep)}
@D .sw.on::after{background:var(--st-surface)}
@media(min-width:64rem){
@A[data-nav=side]{grid-template-columns:16rem minmax(0,1fr)}
@A[data-nav=side] .tb{width:auto;height:100vh;padding:1.25rem 1rem;border:0;border-right:var(--is-bd) solid var(--st-ink);background:var(--st-deep);flex-direction:column;align-items:stretch;flex-wrap:nowrap}
@A[data-nav=side] .tb .brand span,@A[data-nav=side] .tb .ct,@A[data-nav=side] .tb .nl,@A[data-nav=side] .tb nav a svg,@A[data-nav=side] .tb .rk,@A[data-nav=side] .tb .rk b{color:var(--st-on-action)}
@A[data-nav=side] .tb nav a.on .ct,@A[data-nav=side] .tb nav a.on .nl,@A[data-nav=side] .tb nav a.on svg{color:var(--st-ink)}
@A[data-nav=side] .tb nav{margin-left:0;flex-direction:column;gap:.375rem}
@A[data-nav=side] .tb nav a{height:2.5rem;border-radius:.5rem;color:var(--st-on-action)}
@A[data-nav=side] .tb nav a:hover{color:var(--st-on-action);background:var(--st-mid)}
@A[data-nav=side] .tb nav a.on{background:var(--st-surface);color:var(--st-ink);box-shadow:none}
@A[data-nav=side] .mn{min-height:0;padding:1.5rem 2rem 3rem}
}
@D .stage{min-height:100vh}
@D .phone{max-width:30rem;background:transparent}
@D .top{height:auto;padding:1rem 1rem .5rem}
@D .tbtn{border:2px solid var(--st-ink);border-radius:.5rem;background:var(--st-surface)}
@D .scr{padding:.5rem 1rem 1.5rem}
@D .phone .ph{padding:1rem 0}
@D .phone .ph h1{font-size:2.25rem}
@D .phone .prog.ring,@D .wk li,@D .gc{border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-surface);box-shadow:var(--is-slab-s)}
@D .rg .tr{stroke:var(--st-lite)}
@D .rg .vl{stroke:var(--st-deep)}
@D .dock{background:none}
@D .tabbar{padding:.375rem;border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-surface);box-shadow:var(--is-slab-s)}
@D .tabbar a{color:var(--st-muted)}
@D .tabbar a.on{background:var(--st-lite);color:var(--st-ink)}
@D .fab{border:var(--is-bd) solid var(--st-ink);border-radius:.75rem;background:var(--st-deep);color:var(--st-on-action);box-shadow:var(--is-slab-s)}
@X{--px-page:var(--st-bg);--px-card:var(--st-surface);--px-hov:var(--st-lite);--px-sel:var(--st-lite);--px-line:var(--st-ink);--px-line2:var(--st-ink);--px-chrome:var(--st-surface);--ok-t:var(--st-mid);--warn-t:var(--st-accent);--bad-t:var(--st-deep)}
@X .px-card,@X .px-c,@X .px-col{border-radius:.75rem;box-shadow:var(--is-slab-s)}
@X .px-kpi>div:first-child{background:var(--st-deep);color:var(--st-on-action)}
@X .btn,@X .px-btn,@X .px-ib,@X .px-search,@X .px-seg{border-radius:.5rem}
@X .px-ph h1{letter-spacing:-.045em}
@X .px-main{padding-inline:var(--gutter)}
`
