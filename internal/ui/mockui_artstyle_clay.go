package ui

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Clay (Duolingo's chunky 3D buttons, Headspace's round characters, the "lightweight 3D" of product sites): soft inflated shapes that read
// as objects made of modelling clay: a lilac ground, pastel pillows with a pale highlight on top and a deeper tone underneath, a drop
// shadow tinted with the shape's own colour, 28 to 36px radii, rounded display type, an action button that stands off the page. No outline,
// no white label on a pastel. Recipe: design/mock-references/art-styles.md section 5, "Dimensional".

func init() {
	registerStyle(artStyle{
		ID:     "clay",
		Tokens: clayTokens,
		CSS:    clayCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   clayLandingHero,
			"shop":      clayShopHero,
			"countdown": clayCountdownHero,
			"blog":      clayBlogHero,
			"portfolio": clayPortfolioHero,
		},
		Allow: map[slopRule]string{
			slopCards:  "clay is made of pillows: every point, plan, product, post, project and row is one inflated shape with an inner shadow, by definition of the style; there is no outline, only the inflated body",
			slopArrows: "not the style's: the plain flavours the page is forced into draw their own chevrons (accordion carets, pager, filter menu, nav glyphs); no hero, button or link of this style adds an arrow",
			slopTilt:   "not the style's: the shop's product drawings and the blog's and portfolio's plate art carry rotated shapes in the template's own inline SVG; the style's CSS rotates nothing and its own markup draws no rotated element",
		},
	})
}

// ---------- tokens ----------

// clayTokens: a light ground carried a little toward the primary's hue (lilac for a violet, peach for a caramel), a lighter panel, three
// pastel fills made of the project's three hues (a hue with no colour in it gets a violet, a pink or a mint), and the primary as the one
// deep action. Ink and Muted hold on the ground, the panel and all three pastels; the action is deepened until it stands off the panel at 3:1.
func clayTokens(th rolecontext.MockTheme) styleTokens {
	fallback := [3]float64{.72, .94, .42}
	var hues [3]float64
	for i, hex := range []string{th.Primary, th.Secondary, th.Accent} {
		h, s, _ := hslOf(hex)
		hues[i] = h
		if s < .15 {
			hues[i] = fallback[i]
		}
	}
	var t styleTokens
	t.Bg = mix(th.Background, hexOfHSL(hues[0], .6, .93), .6)
	t.Surface = mix(t.Bg, "#ffffff", .62)
	var pastel [3]string
	for i, l := range []float64{.86, .87, .89} {
		pastel[i] = hexOfHSL(hues[i], .78, l)
	}
	grounds := []string{t.Bg, t.Surface, pastel[0], pastel[1], pastel[2]}
	t.Ink = holdOn(th.Text, 7, grounds...)
	t.Muted = holdOn(th.Muted, styleTextRatio, grounds...)
	t.Line = mix(t.Bg, t.Ink, .12)
	action := th.Primary
	if h, s, l := hslOf(action); rolecontext.Contrast(action, t.Surface) < 3 {
		for range 40 {
			if l = max(l-.02, .05); rolecontext.Contrast(hexOfHSL(h, s, l), t.Surface) >= 3 {
				break
			}
		}
		action = hexOfHSL(h, s, l)
	}
	// the button's pale top light must still carry its label
	for range 30 {
		if rolecontext.Contrast(labelOn(action), mix(action, "#ffffff", .12)) >= styleTextRatio {
			break
		}
		action = mix(action, "#000000", .06)
	}
	t.Action, t.A1, t.A2, t.A3 = action, pastel[0], pastel[1], pastel[2]
	t.Link = holdOn(action, styleTextRatio, grounds...)
	t = t.finish()
	t.Extra = map[string]string{"deep": mix(action, "#000000", .4), "pill": mix(t.Bg, t.Ink, .06)}
	return t
}

// ---------- the project's own words ----------

var clayNumberRe = regexp.MustCompile(`[$€£]?\d[\d:.,]*%?`)

type clayFacts struct{ Big, Unit, Cap string }

// clayFactsOf is what the hero's card says, from the screen's own words: the first short number in the items with the word after it,
// captioned by the eyebrow or the item it came from; with no number the card says the brand. Nothing is invented.
func clayFactsOf(c *mockCtx) clayFacts {
	s := c.scr
	f := clayFacts{Big: c.spec.Brand, Cap: s.Eyebrow}
	from := ""
	for _, it := range s.Items {
		for _, src := range []string{it.Meta, it.Text, it.Title} {
			m := clayNumberRe.FindStringIndex(src)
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

// clayKick is the eyebrow as a small pillow of the project's own words in the page's own type, not a tracked-capital label.
func clayKick(t string) string {
	if strings.TrimSpace(t) == "" {
		return ""
	}
	return `<p class="cl-kick">` + esc(t) + `</p>`
}

// clayStage is the picture of inflated shapes: a big sphere in the action colour, a ring, a block and a capsule in the three pastels, and
// two small beads. The brand's seed picks which pastel each shape takes, so two projects do not draw the same scene.
func clayStage(c *mockCtx, card string) string {
	o := seedPick(brandSeed(c.spec.Brand), "clay", 3)
	return fmt.Sprintf(`<div class="cl-stage" aria-hidden="true"><i class="cl-orb"></i><i class="cl-ring" style="--cl-c:var(--st-a%d)"><b></b></i><i class="cl-block" style="--cl-c:var(--st-a%d)"></i><i class="cl-cap" style="--cl-c:var(--st-a%d)"></i><i class="cl-bead b1" style="--cl-c:var(--st-a%d)"></i><i class="cl-bead b2" style="--cl-c:var(--st-a%d)"></i>%s</div>`,
		o%3+1, (o+1)%3+1, (o+2)%3+1, (o+1)%3+1, o%3+1, card)
}

func clayLandingHero(c *mockCtx) string {
	s := c.scr
	f := clayFactsOf(c)
	card := `<div class="cl-card"><p class="cl-big">` + esc(f.Big)
	if f.Unit != "" {
		card += `<small>` + esc(f.Unit) + `</small>`
	}
	card += `</p>`
	if f.Cap != "" {
		card += `<p class="cl-note">` + esc(f.Cap) + `</p>`
	}
	card += `</div>`
	return `<header class="lp-hero cl-hero" data-k="hero"><div class="cl-copy">` + clayKick(s.Eyebrow) + `<h1 class="display">` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "lede") + c.ctaButton("lg") + `</div>` + clayStage(c, card) + `</header>`
}

// clayShopHero: the headline and its line on the left, the cart as a standing pillow button (a link, as in the house look, no arrow), a
// smaller scene on the right.
func clayShopHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="sp cl-sp" data-k="header"><div class="cl-copy"><h1>` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "sub"))
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(c.screenLink("link cl-go", cart, `<span>`+esc(s.Cta)+`</span>`+iconBagAdd))
		} else {
			b.WriteString(`<span class="link cl-go"><span>` + esc(s.Cta) + `</span>` + iconBagAdd + `</span>`)
		}
	}
	b.WriteString(`</div>` + clayStage(c, "") + `</header>`)
	return b.String()
}

// clayCountdownHero: the headline and the project's lines, the date as a standing pillow, and the four units as four pastel pillows. The
// clock keeps the data attributes the page's script ticks.
func clayCountdownHero(c *mockCtx) string {
	s := c.scr
	l, t := c.cdLook(), c.countdownTarget()
	h1, ledes := c.cdNames()
	var b strings.Builder
	b.WriteString(`<header class="cd-mast cl-cd" data-k="hero"><div class="cl-copy">` + clayKick(s.Eyebrow) + h1)
	for _, lede := range ledes {
		b.WriteString(pText(lede, "lede"))
	}
	b.WriteString(`<p class="cl-date">` + esc(t.Format("2 January 2006")))
	if place(s.Tagline) {
		b.WriteString(` · ` + esc(s.Tagline))
	}
	b.WriteString(`</p>`)
	if len(s.Items) > 0 {
		b.WriteString(`<a class="cd-begin cl-begin" href="#schedule">Begin</a>`)
	}
	b.WriteString(`</div>` + clayStage(c, "") + c.cdClock(l, t) + `</header>`)
	return b.String()
}

// clayBlogHero is the index opening: the headline and its line beside a small scene; the house look's one ghost action stays when no
// featured post carries it.
func clayBlogHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="bh cl-bh" data-k="header"><div class="cl-copy">` + clayKick(s.Eyebrow) + `<h1>` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "lede"))
	if featured := blogFlavour(c.spec.Mood) == flPaper && len(s.Items) >= 3; !featured && s.Cta != "" {
		b.WriteString(`<div class="acts-row"><button type="button" class="btn ghost chip">` + esc(s.Cta) + `</button></div>`)
	}
	b.WriteString(`</div>` + clayStage(c, "") + `</header>`)
	return b.String()
}

func clayPortfolioHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="pfh cl-bh" data-k="header"><div class="cl-copy">` + clayKick(s.Eyebrow) + `<h1 class="display">` + esc(s.Headline) + `</h1><div class="pfd">` + pText(s.Tagline, "cnt") + ghostIf(s.Cta) + `</div></div>` + clayStage(c, "") + `</header>`)
	return b.String()
}

// ---------- the stylesheet ----------

func clayCSS(c *mockCtx) string {
	css := clayBaseCSS + clayLandingCSS + clayShopCSS + clayCountdownCSS + clayContentCSS + clayToolsCSS
	return strings.NewReplacer(
		"@ROUNDED", fontStacks["rounded"],
		"@L", "@st .app[data-fl]", "@S", "@st .app.shop[data-flavour]", "@C", "@st .app.cd[data-look]",
		"@B", "@st .app .bp", "@P", "@st .app .ps", "@D", "@st .app[data-shell]", "@X", "@st .app.px", "@A", "@st .app",
	).Replace(css)
}

// clayBaseCSS holds the clay vocabulary every template shares. A pillow is any shape with --cl-c set: a pale top light, the colour, a deeper
// underside, and a drop shadow in its own tone (color-mix of its colour with black), never grey.
const clayBaseCSS = `
@st{--font:@ROUNDED;--ui:@ROUNDED;--r:1.75rem;--r-sm:1rem;--wide:72rem;--cl-r:2rem;--field:var(--st-pill);--glass:transparent;--on-p:var(--st-on-action);--cl-c:var(--st-surface);color-scheme:light}
@st{background-image:radial-gradient(70rem 36rem at 105% -8%,color-mix(in oklab,var(--st-a1) 55%,transparent),transparent 65%),radial-gradient(60rem 34rem at -10% 40%,color-mix(in oklab,var(--st-a3) 40%,transparent),transparent 62%);background-repeat:no-repeat}
@A,@A[data-fl],@A.shop[data-flavour],@A.cd[data-look]{background:transparent}
@st ::selection{background:var(--st-a1);color:var(--st-ink)}
@A a:focus-visible,@A button:focus-visible,@A summary:focus-visible{outline:3px solid var(--st-link);outline-offset:3px;border-radius:1.25rem}
@A h1,@A h2,@A h3{font-family:var(--font);font-weight:800;letter-spacing:-.03em;color:var(--st-ink)}
@A .pillow,@A .cl-card,@A .cl-block,@A .cl-cap,@A .cl-bead,@A .cl-ring{background:linear-gradient(165deg,color-mix(in oklab,var(--cl-c) var(--cl-hi,78%),#fff),var(--cl-c) 55%);box-shadow:0 1.1rem 1.6rem -.9rem color-mix(in oklab,var(--cl-c) 55%,#000),inset 0 -.6rem .9rem color-mix(in oklab,var(--cl-c) 80%,#000),inset 0 .5rem .8rem rgba(255,255,255,.8)}
@A .btn,@A .lpb{min-height:3rem;height:auto;padding:0 1.625rem;border-radius:999px;background:linear-gradient(170deg,color-mix(in oklab,var(--st-action) 88%,#fff),var(--st-action) 60%);color:var(--st-on-action);box-shadow:0 .55rem 0 var(--st-deep),0 1.2rem 1.4rem -.6rem color-mix(in oklab,var(--st-action) 55%,transparent),inset 0 .3rem .5rem rgba(255,255,255,.3);font:800 1.0625rem/1 var(--font);letter-spacing:-.01em;filter:none;margin-bottom:.55rem;transition:transform .12s ease-out,box-shadow .12s ease-out}
@A .btn:hover{filter:none;background:linear-gradient(170deg,color-mix(in oklab,var(--st-action) 88%,#fff),var(--st-action) 60%);transform:translateY(2px);box-shadow:0 .35rem 0 var(--st-deep),0 .9rem 1.2rem -.6rem color-mix(in oklab,var(--st-action) 55%,transparent),inset 0 .3rem .5rem rgba(255,255,255,.3)}
@A .btn:active{transform:translateY(.55rem);box-shadow:0 0 0 var(--st-deep),inset 0 .4rem .6rem rgba(255,255,255,.3)}
@A .btn.lg{min-height:3.5rem;padding:0 2rem;font-size:1.1875rem}
@A .btn.ghost{background:linear-gradient(170deg,var(--st-surface),color-mix(in oklab,var(--st-surface) 88%,var(--st-ink)));color:var(--st-ink);box-shadow:0 .4rem 0 color-mix(in oklab,var(--st-bg) 78%,var(--st-ink)),inset 0 .3rem .5rem rgba(255,255,255,.9)}
@A .btn.ghost:hover{background:linear-gradient(170deg,var(--st-surface),color-mix(in oklab,var(--st-surface) 88%,var(--st-ink)));color:var(--st-ink);box-shadow:0 .25rem 0 color-mix(in oklab,var(--st-bg) 78%,var(--st-ink)),inset 0 .3rem .5rem rgba(255,255,255,.9)}
@A .link{color:var(--st-link);font-weight:800}
@A .lede,@A .sub{color:var(--st-muted)}
@A .eyb,@A .lbl{color:var(--st-muted);font-weight:700;letter-spacing:0;text-transform:none}
@A .tb{position:static;z-index:5;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 1rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);height:auto;min-height:0;margin:1.25rem auto 0;padding:.625rem .75rem .625rem 1.25rem;overflow:visible;mask:none;animation:none;border:0;border-radius:999px;background:var(--st-surface);box-shadow:0 1rem 1.6rem -1rem color-mix(in oklab,var(--st-action) 40%,transparent),inset 0 -.35rem .6rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .35rem .6rem rgba(255,255,255,.9)}
@A .tb .brand i{border-radius:50%;background:var(--st-action);color:var(--st-on-action);box-shadow:inset 0 -.2rem .35rem var(--st-deep)}
@A .tb .brand span{white-space:normal;font-weight:800;letter-spacing:-.02em;color:var(--st-ink)}
@A .tb nav{margin-left:auto;flex:0 1 auto;min-width:0;max-width:100%;flex-wrap:wrap;gap:.25rem}
@A .tb nav a{padding:.5rem 1rem;border-radius:999px;color:var(--st-muted);font-size:.9375rem;font-weight:700}
@A .tb nav a:hover{color:var(--st-ink)}
@A .tb nav a.on{background:var(--st-a1);color:var(--st-ink);box-shadow:inset 0 -.25rem .4rem color-mix(in oklab,var(--st-a1) 80%,#000),inset 0 .25rem .4rem rgba(255,255,255,.7)}
@A .tb nav a.on::after{display:none}
@A .tbr{margin-left:0}
@A .mn{padding:1.5rem var(--gutter) 5rem}
@A .page{max-width:var(--wide);gap:1.5rem}
@A .cl-kick{align-self:flex-start;margin:0 0 1.25rem;padding:.4rem 1rem;border-radius:999px;background:linear-gradient(170deg,color-mix(in oklab,var(--st-a1) 70%,#fff),var(--st-a1));color:var(--st-ink);box-shadow:0 .3rem 0 color-mix(in oklab,var(--st-a1) 75%,#000),inset 0 .25rem .4rem rgba(255,255,255,.6);font:800 .9375rem/1.3 var(--font);letter-spacing:0;text-transform:none}
@A .cl-copy{display:flex;flex-direction:column;align-items:flex-start;min-width:0}
@A .cl-copy h1{max-width:13ch;font-size:clamp(2.5rem,1rem + 4.6vw,4.75rem);line-height:1;letter-spacing:-.045em;text-wrap:balance;overflow-wrap:anywhere}
@A .cl-copy .lede,@A .cl-copy .sub{max-width:28rem;margin-top:1.25rem;color:var(--st-muted);font-size:1.1875rem;font-weight:600;line-height:1.45}
@A .cl-copy .btn{margin-top:1.75rem}
@A .cl-stage{position:relative;width:100%;max-width:32rem;aspect-ratio:1/1;margin-inline:auto}
@A .cl-stage i{position:absolute;display:block}
@A .cl-orb{left:2%;top:12%;width:60%;aspect-ratio:1/1;border-radius:50%;background:radial-gradient(circle at 30% 24%,rgba(255,255,255,.75) 0,rgba(255,255,255,0) 32%),radial-gradient(circle at 50% 50%,var(--st-action),color-mix(in oklab,var(--st-action) 70%,#000));box-shadow:0 2.4rem 2.6rem -1.4rem color-mix(in oklab,var(--st-action) 60%,#000),inset 0 -1.6rem 2rem color-mix(in oklab,var(--st-action) 55%,#000),inset 0 1.2rem 1.6rem rgba(255,255,255,.35)}
@A .cl-ring{right:0;top:0;width:40%;aspect-ratio:1/1;border-radius:50%;display:grid!important;place-items:center}
@A .cl-ring b{width:46%;aspect-ratio:1/1;border-radius:50%;background:var(--st-bg);box-shadow:inset 0 .5rem .8rem color-mix(in oklab,var(--cl-c) 55%,#000),inset 0 -.3rem .5rem rgba(255,255,255,.9)}
@A .cl-block{left:8%;bottom:2%;width:28%;aspect-ratio:1/1;border-radius:32%}
@A .cl-cap{left:34%;top:0;width:30%;height:12%;border-radius:999px}
@A .cl-bead{border-radius:50%}
@A .cl-bead.b1{left:0;top:2%;width:9%;aspect-ratio:1/1}
@A .cl-bead.b2{right:30%;bottom:0;width:7%;aspect-ratio:1/1}
@A .cl-card{--cl-c:var(--st-surface);position:absolute;right:0;bottom:8%;width:54%;padding:1.25rem 1.5rem;border-radius:2rem}
@A .cl-big{display:flex;align-items:baseline;flex-wrap:wrap;gap:.375rem;font:800 clamp(2.5rem,1rem + 3.4vw,4rem)/.95 var(--font);letter-spacing:-.05em;color:var(--st-ink);font-variant-numeric:tabular-nums;overflow-wrap:anywhere}
@A .cl-big small{font:800 1.125rem/1 var(--font);letter-spacing:-.01em;color:var(--st-muted)}
@A .cl-note{margin-top:.5rem;color:var(--st-muted);font-size:.9375rem;font-weight:700;line-height:1.3}
@A .sq,@A .ctl{border:0;border-radius:999px;background:var(--st-surface);color:var(--st-ink);box-shadow:inset 0 -.25rem .4rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .25rem .4rem rgba(255,255,255,.9)}
@A .tags li,@A .chip:not(.btn){border-radius:999px;background:var(--st-a1);color:var(--st-ink)}
@media(max-width:52rem){@A .tb{padding:.5rem .75rem}}
`

const clayLandingCSS = `
@L .lp-tb .tbr{display:none}
@L .lp-tb nav{margin:0 0 0 auto}
@media(max-width:40rem){@L .lp-tb{flex-wrap:nowrap}@L .lp-tb .brand{flex:1 1 auto;min-width:0}@L .lp-tb .brand span{font-size:1.0625rem}@L .lp-tb .tbr{display:flex;margin-left:auto}@L .lp-tb .lp-next{padding:.5rem 1rem;border-radius:999px;background:var(--st-a1);color:var(--st-ink);box-shadow:none}}
@L .lp-mn{padding-bottom:0}
@L .lp{gap:2rem}
@L .lp>*+*{margin-top:0}
@L .cl-hero{display:grid;grid-template-columns:minmax(0,1.05fr) minmax(0,1fr);gap:3rem;align-items:center;padding:3rem 0 2rem}
@media(max-width:52rem){@L .cl-hero{grid-template-columns:minmax(0,1fr);gap:2rem;padding-top:1.5rem}@L .cl-stage{max-width:22rem}}
@L .points{display:grid;grid-template-columns:repeat(auto-fit,minmax(15rem,1fr));gap:1.5rem}
@L .pt{position:relative;display:flex;flex-direction:column;gap:.5rem;min-height:0;padding:5.25rem 1.75rem 1.75rem;overflow:hidden;border:0;border-radius:2.25rem;background:linear-gradient(165deg,color-mix(in oklab,var(--cl-c) var(--cl-hi,78%),#fff),var(--cl-c) 55%);box-shadow:0 1.4rem 1.8rem -1.1rem color-mix(in oklab,var(--cl-c) 55%,#000),inset 0 -.7rem 1.1rem color-mix(in oklab,var(--cl-c) 80%,#000),inset 0 .6rem .9rem rgba(255,255,255,.8);cursor:default}
@L .pt:nth-child(3n+1){--cl-c:var(--st-a1)}
@L .pt:nth-child(3n+2){--cl-c:var(--st-a2)}
@L .pt:nth-child(3n+3){--cl-c:var(--st-a3)}
@L .pt::before{content:"";position:absolute;left:1.75rem;top:1.5rem;width:2.75rem;height:2.75rem;border-radius:50%;background:radial-gradient(circle at 30% 24%,rgba(255,255,255,.8) 0,rgba(255,255,255,0) 40%),var(--st-action);box-shadow:inset 0 -.35rem .55rem var(--st-deep),0 .5rem .8rem -.3rem color-mix(in oklab,var(--st-action) 60%,transparent)}
@L .pt:nth-child(3n+2)::before{border-radius:34%}
@L .pt:nth-child(3n+3)::before{border-radius:50% 50% 50% 20%}
@L .pt .idx{display:none}
@L .pt h3{font-size:1.5rem;line-height:1.1;letter-spacing:-.035em}
@L .pt p{margin:0;padding:0;color:var(--st-ink);font-size:1.0625rem;font-weight:600;line-height:1.45}
@L .plans{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:1.5rem}
@L .plan{display:flex;flex-direction:column;align-items:flex-start;gap:.5rem;min-height:0;padding:2rem;border:0;border-radius:2.25rem;background:linear-gradient(165deg,color-mix(in oklab,var(--cl-c) var(--cl-hi,78%),#fff),var(--cl-c) 55%);box-shadow:0 1.4rem 1.8rem -1.1rem color-mix(in oklab,var(--cl-c) 55%,#000),inset 0 -.7rem 1.1rem color-mix(in oklab,var(--cl-c) 80%,#000),inset 0 .6rem .9rem rgba(255,255,255,.8);cursor:default}
@L .plan:nth-child(3n+1){--cl-c:var(--st-a1)}
@L .plan:nth-child(3n+2){--cl-c:var(--st-action);--cl-hi:90%;color:var(--st-on-action)}
@L .plan:nth-child(3n+3){--cl-c:var(--st-a3)}
@L .plan h3{font-size:1.375rem}
@L .plan:nth-child(3n+2) h3,@L .plan:nth-child(3n+2) .price{color:var(--st-on-action)}
@L .plan:nth-child(3n+2) p,@L .plan:nth-child(3n+2) .per{color:var(--st-on-action)}
@L .plan .price{font:800 clamp(2.5rem,1rem + 3vw,3.5rem)/1 var(--font);letter-spacing:-.05em}
@L .plan .per{color:var(--st-ink);font-weight:700}
@L .plan p{margin:0;color:var(--st-ink);font-weight:600}
@L .plan .btn.ghost{margin-top:auto}
@L .plan:nth-child(3n+2) .btn.ghost{background:var(--st-surface);color:var(--st-ink)}
@media(max-width:52rem){@L .plans{grid-template-columns:minmax(0,1fr)}}
@L .lp-fw{padding:2rem var(--gutter) 0}
@L .lp-end{display:grid;grid-template-columns:minmax(0,3fr) minmax(0,2fr);gap:1.5rem;margin-top:0}
@L .lp-el,@L .lp-er{display:flex;flex-direction:column;gap:1.5rem}
@L .lp-big{flex:1;display:flex;flex-direction:column;justify-content:flex-end;padding:2.25rem;border:0;border-radius:2.25rem;background:var(--st-action);color:var(--st-on-action);box-shadow:0 1.6rem 2rem -1.2rem color-mix(in oklab,var(--st-action) 60%,#000),inset 0 -.8rem 1.2rem var(--st-deep),inset 0 .5rem .8rem rgba(255,255,255,.22)}
@L .lp-big h2{max-width:14ch;color:var(--st-on-action);font-size:clamp(1.75rem,1rem + 2.4vw,3rem);line-height:1.05;letter-spacing:-.04em}
@L .lp-cta{display:flex;padding:0;background:none}
@L .lp-cta .lpb::after,@L .lp-cta .ic,@L .lp-cta svg{display:none}
@L .lp-cta .lpb{min-height:3.5rem;background:linear-gradient(170deg,color-mix(in oklab,var(--st-action) 88%,#fff),var(--st-action) 60%);color:var(--st-on-action);box-shadow:0 .55rem 0 var(--st-deep),0 1.2rem 1.4rem -.6rem color-mix(in oklab,var(--st-action) 55%,transparent),inset 0 .3rem .5rem rgba(255,255,255,.3)}
@L .lp-art{flex:1;min-height:9rem;overflow:hidden;border:0;border-radius:2.25rem;--cl-c:var(--st-a2);background:linear-gradient(165deg,color-mix(in oklab,var(--cl-c) var(--cl-hi,78%),#fff),var(--cl-c) 55%);box-shadow:0 1.4rem 1.8rem -1.1rem color-mix(in oklab,var(--cl-c) 55%,#000),inset 0 -.7rem 1.1rem color-mix(in oklab,var(--cl-c) 80%,#000),inset 0 .6rem .9rem rgba(255,255,255,.8)}
@L .lp-art svg{display:none}
@L .lp-links{display:flex;flex-wrap:wrap;align-items:center;gap:.75rem 1.5rem;padding:1.5rem;border-radius:2rem;background:var(--st-surface);box-shadow:inset 0 -.4rem .6rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .4rem .6rem rgba(255,255,255,.9)}
@L .lp-foot nav a{color:var(--st-muted);font-weight:700}
@L .lp-foot nav a.on{color:var(--st-ink)}
@L .lp-fine{padding:.5rem 0 2.5rem;color:var(--st-muted)}
@media(max-width:52rem){@L .lp-end{grid-template-columns:minmax(0,1fr)}}
`

const clayShopCSS = `
@S .ann{min-height:0;margin:1.25rem auto 0;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:.625rem 1.25rem;border-radius:999px;background:var(--st-a1);color:var(--st-ink);font:800 .9375rem/1.3 var(--font);text-align:left;box-shadow:0 .3rem 0 color-mix(in oklab,var(--st-a1) 75%,#000),inset 0 .25rem .4rem rgba(255,255,255,.6)}
@S .ann p{color:inherit}
@S .sh{display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 1rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);min-height:0;margin:1.25rem auto 0;padding:.625rem .75rem .625rem 1.5rem;border-radius:999px;background:var(--st-surface);box-shadow:0 1rem 1.6rem -1rem color-mix(in oklab,var(--st-action) 40%,transparent),inset 0 -.35rem .6rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .35rem .6rem rgba(255,255,255,.9)}
@S .wm{padding:0;font:800 1.375rem/1 var(--font);letter-spacing:-.04em;color:var(--st-ink)}
@S .sh nav{flex:1;display:flex;flex-wrap:wrap;justify-content:flex-end;gap:.25rem;padding:0;mask:none;animation:none;overflow:visible}
@S .sh nav a{padding:.5rem 1rem;border-radius:999px;color:var(--st-muted);font-size:.9375rem;font-weight:700}
@S .sh nav a[aria-current]{background:var(--st-a1);color:var(--st-ink)}
@S .srch{color:var(--st-muted)}
@S .bag b{background:var(--st-action);color:var(--st-on-action)}
@S .mn.pg-shelf,@S .mn.pg-product,@S .mn.pg-cart{padding:1rem 0 4rem}
@S .sx{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-inline:auto}
@S .cl-sp{display:grid;grid-template-columns:minmax(0,1.2fr) minmax(0,1fr);gap:2rem;align-items:center;padding:2.5rem 0 1.5rem}
@S .cl-sp .cl-copy h1{font-size:clamp(2.5rem,1rem + 4vw,4.25rem)}
@S .cl-sp .cl-stage{max-width:21rem}
@S .cl-go{display:inline-flex;align-items:center;gap:.75rem;margin-top:1.75rem;margin-bottom:.55rem;padding:.875rem 1.5rem;border-radius:999px;background:linear-gradient(170deg,color-mix(in oklab,var(--st-action) 88%,#fff),var(--st-action) 60%);color:var(--st-on-action);box-shadow:0 .55rem 0 var(--st-deep),0 1.2rem 1.4rem -.6rem color-mix(in oklab,var(--st-action) 55%,transparent),inset 0 .3rem .5rem rgba(255,255,255,.3);font:800 1.125rem/1 var(--font)}
@S .cl-go svg{width:1.5rem;height:1.5rem}
@S .cl-go:hover{transform:translateY(2px)}
@media(max-width:52rem){@S .cl-sp{grid-template-columns:minmax(0,1fr)}@S .cl-sp .cl-stage{display:none}}
@S .tbar{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.5rem 1rem;min-height:0;margin:0 0 1.25rem;padding:.625rem 1.25rem;border-radius:999px;background:var(--st-surface);font-size:.9375rem;font-weight:700;box-shadow:inset 0 -.3rem .5rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .3rem .5rem rgba(255,255,255,.9)}
@S .tf{color:var(--st-ink)}
@S .cnt,@S .lb{color:var(--st-muted)}
@S .shelf{--rg:0px;display:grid;grid-template-columns:repeat(var(--c),minmax(0,1fr));gap:1.5rem}
@S .product{display:flex;flex-direction:column;min-width:0;padding:1rem 1rem 1.5rem;overflow:hidden;border:0;border-radius:2.25rem;background:linear-gradient(165deg,color-mix(in oklab,var(--cl-c) var(--cl-hi,78%),#fff),var(--cl-c) 55%);box-shadow:0 1.4rem 1.8rem -1.1rem color-mix(in oklab,var(--cl-c) 55%,#000),inset 0 -.7rem 1.1rem color-mix(in oklab,var(--cl-c) 80%,#000),inset 0 .6rem .9rem rgba(255,255,255,.8)}
@S .product:nth-child(3n+1){--cl-c:var(--st-a1)}
@S .product:nth-child(3n+2){--cl-c:var(--st-a2)}
@S .product:nth-child(3n+3){--cl-c:var(--st-a3)}
@S .product>.plate{border-radius:1.75rem;margin:0;background:var(--st-surface);box-shadow:inset 0 .5rem .8rem color-mix(in oklab,var(--cl-c) 65%,#000),inset 0 -.3rem .5rem rgba(255,255,255,.9)}
@S .plate.pa svg{inset:8%;width:84%;height:84%}
@S .product>h3{margin:1.125rem .5rem 0;font:800 1.25rem/1.15 var(--font);letter-spacing:-.03em}
@S .product>.t{margin:.375rem .5rem 0;color:var(--st-ink);font-size:.9375rem;font-weight:600;line-height:1.4}
@S .product>.cost{margin:auto .5rem 0;padding-top:1rem;font:800 1.375rem/1 var(--font);letter-spacing:-.03em}
@S .product>footer{margin:.75rem .5rem 0}
@S .product>footer .btn{width:100%}
@S .price{font-family:var(--font);font-weight:800}
@S .badge{border-radius:999px;background:var(--st-action);color:var(--st-on-action);font:800 .8125rem var(--font)}
@S .gal .plate{border-radius:2rem;background:var(--st-a1);box-shadow:inset 0 .5rem .8rem color-mix(in oklab,var(--st-a1) 65%,#000),inset 0 -.3rem .5rem rgba(255,255,255,.7)}
@S .gal .plate:not(.main){background:var(--st-a2)}
@S .pdx{gap:2rem}
@S .info{padding:2rem;border-radius:2.25rem;background:var(--st-surface);box-shadow:0 1.4rem 1.8rem -1.1rem color-mix(in oklab,var(--st-action) 35%,transparent),inset 0 -.6rem 1rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .6rem .9rem rgba(255,255,255,.9)}
@S .info h1{font-size:clamp(2rem,1rem + 2.6vw,3rem)}
@S .pill span{border-radius:999px;border-color:transparent;background:var(--st-pill)}
@S .pill:has(input:checked) span{background:var(--st-action);color:var(--st-on-action)}
@S .qty,@S .lq{border-radius:999px;border-color:transparent;background:var(--st-pill)}
@S .buyrow .btn{border-radius:999px}
@S .acc,@S .accs{border-color:var(--st-line)}
@S .rc .plate{background:var(--st-a3)}
@S .cartx{gap:1.5rem}
@S .line{padding:1rem 1.25rem;border:0;border-radius:2rem;background:var(--st-surface);box-shadow:inset 0 -.4rem .6rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .4rem .6rem rgba(255,255,255,.9)}
@S .line .plate{background:var(--st-a1);border-radius:1.25rem}
@S .th{border-bottom-color:var(--st-line)}
@S .sumpanel{padding:1.75rem;border:0;border-radius:2.25rem;background:var(--st-action);color:var(--st-on-action);box-shadow:0 1.4rem 1.8rem -1.1rem color-mix(in oklab,var(--st-action) 60%,#000),inset 0 -.8rem 1.2rem var(--st-deep),inset 0 .5rem .8rem rgba(255,255,255,.22)}
@S .sumpanel *{color:inherit}
@S .sumpanel .btn{background:var(--st-surface);color:var(--st-ink)}
@S .sf{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin:2rem auto 0;padding:0;background:none;color:var(--st-ink)}
@S .fg{padding:2rem;border-radius:2.25rem;background:var(--st-surface);box-shadow:inset 0 -.6rem 1rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .6rem .9rem rgba(255,255,255,.9)}
@S .fh{font:800 1.125rem var(--font);letter-spacing:-.02em}
@S .fc,@S .fs,@S .em{color:var(--st-muted)}
@S .nlf{border:0;border-radius:999px;background:var(--st-pill)}
@media(max-width:40rem){@S .sh nav{display:none}@S .sh:has(.bg[open]) nav{display:flex;flex-basis:100%;justify-content:flex-start}@S .sh .bg{display:block}@S .sh .srch{margin-left:auto}@S .shelf{grid-template-columns:repeat(2,minmax(0,1fr));gap:1rem}@S .product{padding:.75rem .75rem 1.25rem;border-radius:1.75rem}@S .product>h3{font-size:1.0625rem;overflow-wrap:anywhere}@S .product>footer .btn{padding:0 .75rem;font-size:.9375rem}}
`

const clayCountdownCSS = `
@C{--cd-pad:var(--gutter);--cd-t-cap:.875rem;--cd-track:0;--cd-t-clock:clamp(2.5rem,1.2rem + 4vw,4.75rem);background:transparent}
@C .cd-ebar{display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 1rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin:1.25rem auto 0;padding:.625rem .75rem .625rem 1.25rem;border-radius:999px;background:var(--st-surface);box-shadow:0 1rem 1.6rem -1rem color-mix(in oklab,var(--st-action) 40%,transparent),inset 0 -.35rem .6rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .35rem .6rem rgba(255,255,255,.9)}
@C .cd-mono{gap:.5rem}
@C .cd-mono svg{width:1.5rem;height:1.5rem;color:var(--st-action)}
@C .cd-mono span{font:800 1.125rem/1 var(--font);letter-spacing:-.03em;text-transform:none;color:var(--st-ink)}
@C .cd-elinks{margin-left:auto;gap:.25rem}
@C .cd-elinks a{padding:.5rem 1rem;border-radius:999px;font:700 .9375rem/1 var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted);box-shadow:none}
@C .cd-elinks a[aria-current]{background:var(--st-a1);color:var(--st-ink)}
@C .cd-ebar .btn{min-height:2.5rem;padding:0 1.25rem;font-size:.9375rem;margin-bottom:.4rem}
@C .cd-dots{display:none}
@C .cd-mast.cl-cd{display:grid;grid-template-columns:minmax(0,1.1fr) minmax(0,1fr);gap:2rem 3rem;align-items:center;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:3rem 0 1rem}
@C .cl-cd .cl-copy h1{max-width:12ch}
@C .cl-cd .cl-copy .lede{font-style:normal}
@C .cl-date{margin-top:1.5rem;padding:.625rem 1.25rem;border-radius:999px;background:linear-gradient(170deg,color-mix(in oklab,var(--st-action) 88%,#fff),var(--st-action) 60%);color:var(--st-on-action);box-shadow:0 .45rem 0 var(--st-deep),inset 0 .3rem .45rem rgba(255,255,255,.3);font:800 1.0625rem/1.3 var(--font);margin-bottom:.45rem}
@C .cl-begin{margin-top:1.25rem;color:var(--st-link);font:800 1rem var(--font);letter-spacing:0;text-transform:none}
@C .cl-cd .cl-stage{max-width:24rem}
@C .cl-cd .clk{grid-column:1/-1;width:100%;max-width:none;margin:1rem 0 0}
@C .cl-cd .when{order:2;margin:1rem 0 0;color:var(--st-muted);font:700 .9375rem/1.3 var(--font);font-style:normal;text-align:left}
@C .cl-cd .clock{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:1.25rem;max-width:none;padding:0;border:0}
@C .cl-cd .clock>div{display:flex;flex-direction:column;gap:.5rem;min-width:0;padding:1.5rem 1.25rem 1.25rem;border-radius:2.25rem;background:linear-gradient(165deg,color-mix(in oklab,var(--cl-c) var(--cl-hi,78%),#fff),var(--cl-c) 55%);box-shadow:0 1.4rem 1.8rem -1.1rem color-mix(in oklab,var(--cl-c) 55%,#000),inset 0 -.7rem 1.1rem color-mix(in oklab,var(--cl-c) 80%,#000),inset 0 .6rem .9rem rgba(255,255,255,.8)}
@C .cl-cd .clock>div::before{display:none}
@C .cl-cd .clock>div:nth-child(4n+1){--cl-c:var(--st-a1)}
@C .cl-cd .clock>div:nth-child(4n+2){--cl-c:var(--st-a2)}
@C .cl-cd .clock>div:nth-child(4n+3){--cl-c:var(--st-a3)}
@C .cl-cd .clock>div:nth-child(4n+4){--cl-c:var(--st-a1)}
@C .cl-cd .clock b{font-size:var(--cd-t-clock);font-weight:800;letter-spacing:-.05em;line-height:1;color:var(--st-ink)}
@C .cl-cd .clock span{margin:0;font:800 1rem/1 var(--font);letter-spacing:0;text-transform:none;color:var(--st-ink)}
@media(max-width:52rem){@C .cd-mast.cl-cd{grid-template-columns:minmax(0,1fr)}@C .cl-cd .cl-stage{display:none}@C .cl-cd .clock{grid-template-columns:repeat(2,minmax(0,1fr));gap:1rem}}
@C .cd-ch{display:grid;grid-template-columns:minmax(0,2fr) minmax(0,3fr);gap:1.5rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:1.5rem 0 0;border:0}
@C .cd-side,@C .cd-body{padding:1.75rem;border-radius:2.25rem;background:var(--st-surface);box-shadow:inset 0 -.6rem 1rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .6rem .9rem rgba(255,255,255,.9)}
@C .cd-side{--cl-c:var(--st-a2);background:linear-gradient(165deg,color-mix(in oklab,var(--cl-c) var(--cl-hi,78%),#fff),var(--cl-c) 55%);box-shadow:0 1.4rem 1.8rem -1.1rem color-mix(in oklab,var(--cl-c) 55%,#000),inset 0 -.7rem 1.1rem color-mix(in oklab,var(--cl-c) 80%,#000),inset 0 .6rem .9rem rgba(255,255,255,.8)}
@C .cd-side .lbl{font:800 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-ink)}
@C .cd-side h2,@C h1.cd-t{font-size:clamp(1.75rem,1rem + 2vw,2.5rem);line-height:1.05;letter-spacing:-.04em}
@C .cd-side .lede{margin-top:.75rem;color:var(--st-ink);font-size:1.0625rem;font-weight:600;font-style:normal}
@C .rows{border-top:0}
@C .sched .row{padding:.875rem 0;border-bottom:1px solid var(--st-line)}
@C .sched .row:last-child{border-bottom:0}
@C .sched .t{min-width:3.5rem;font:800 1rem var(--font);letter-spacing:-.02em;color:var(--st-ink)}
@C .sched .rt b{font:800 1.125rem/1.2 var(--font);letter-spacing:-.025em}
@C .sched .rt small{color:var(--st-muted);font-size:.9375rem;font-style:normal}
@C .fld .lbl{font:800 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-ink)}
@C .inp{border:0;border-radius:1.25rem;background:var(--st-pill);color:var(--st-muted);box-shadow:inset 0 .3rem .5rem color-mix(in oklab,var(--st-bg) 70%,var(--st-ink))}
@C .cd-choice{border:0;border-radius:1.75rem;background:var(--st-pill);box-shadow:inset 0 -.3rem .5rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .3rem .5rem rgba(255,255,255,.9)}
@C .cd-choice[aria-pressed=true]{background:var(--st-a1);box-shadow:inset 0 0 0 3px var(--st-action)}
@C .btn.lg{min-height:3.5rem;padding:0 2rem;border-radius:999px}
@C .cd-sign{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-top:1.5rem;padding:2.25rem 1.75rem;align-items:flex-start;border:0;border-radius:2.25rem;--cl-c:var(--st-a3);background:linear-gradient(165deg,color-mix(in oklab,var(--cl-c) var(--cl-hi,78%),#fff),var(--cl-c) 55%);box-shadow:0 1.4rem 1.8rem -1.1rem color-mix(in oklab,var(--cl-c) 55%,#000),inset 0 -.7rem 1.1rem color-mix(in oklab,var(--cl-c) 80%,#000),inset 0 .6rem .9rem rgba(255,255,255,.8);text-align:left}
@C .cd-sign svg{display:none}
@C .cd-sign b{font:800 clamp(1.75rem,1rem + 2vw,2.5rem)/1.05 var(--font);font-style:normal;letter-spacing:-.04em;color:var(--st-ink)}
@C .cd-sign span,@C .cd-foot{font:700 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-ink)}
@C .cd-foot{width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:1.25rem 0 3rem;color:var(--st-muted)}
@media(max-width:52rem){@C .cd-ch{grid-template-columns:minmax(0,1fr)}}
`

const clayContentCSS = `
@A:has(.bp) .tb .brand span,@A:has(.ps) .tb .brand span{font:800 1.125rem/1.1 var(--font);letter-spacing:-.03em;text-transform:none}
@A:has(.bp) .tb .brand i,@A:has(.ps) .tb .brand i{display:grid}
@B .cl-bh,@P .cl-bh{display:grid;grid-template-columns:minmax(0,1.3fr) minmax(0,1fr);gap:2rem;align-items:center;padding:2.5rem 0 1rem}
@B .cl-bh .cl-stage,@P .cl-bh .cl-stage{max-width:19rem}
@B .cl-bh .lede,@P .cl-bh .cnt{max-width:32rem;margin-top:1.25rem;color:var(--st-muted);font:600 1.1875rem/1.45 var(--font);letter-spacing:0}
@B .cl-bh .acts-row{margin-top:1.25rem}
@P .pfd{display:flex;flex-wrap:wrap;align-items:center;gap:1.25rem 1.5rem}
@media(max-width:52rem){@B .cl-bh,@P .cl-bh{grid-template-columns:minmax(0,1fr)}@B .cl-bh .cl-stage,@P .cl-bh .cl-stage{display:none}}
@B .copy,@B .thr,@B .fr .ft{font-family:var(--font)}
@B .fr{gap:1.5rem;margin-top:0;padding:1rem;border:0;border-radius:2.25rem;--cl-c:var(--st-a1);background:linear-gradient(165deg,color-mix(in oklab,var(--cl-c) var(--cl-hi,78%),#fff),var(--cl-c) 55%);box-shadow:0 1.4rem 1.8rem -1.1rem color-mix(in oklab,var(--cl-c) 55%,#000),inset 0 -.7rem 1.1rem color-mix(in oklab,var(--cl-c) 80%,#000),inset 0 .6rem .9rem rgba(255,255,255,.8)}
@B .fr .pl{border-radius:1.75rem}
@B .fr .ft{padding:1.25rem}
@B .fr h2{max-width:none;font-size:clamp(1.5rem,1rem + 1.6vw,2.25rem);line-height:1.08;letter-spacing:-.04em}
@B .fr .deck{max-width:26rem;color:var(--st-ink);font-size:1.0625rem;font-weight:600}
@B .mr{color:var(--st-muted);font:700 .875rem var(--font);letter-spacing:0;text-transform:none}
@B .fr .mr,@B .fr .cnt2{color:var(--st-ink)}
@B .cnt2{font:800 .875rem var(--font);letter-spacing:0;color:var(--st-muted)}
@B .idx{margin-top:.5rem}
@B .stat{padding:0;border:0;font:700 1rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@B .stat b{color:var(--st-ink);font-weight:800}
@B .tools{margin:0;padding:.375rem;border-radius:999px;background:var(--st-surface);box-shadow:inset 0 -.3rem .5rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .3rem .5rem rgba(255,255,255,.9)}
@B .ctl{height:2.25rem;padding:0 1rem;box-shadow:none;background:none;color:var(--st-ink);font:700 .9375rem var(--font)}
@B .cards{margin-top:1.25rem;gap:1.5rem}
@B .story{padding:1rem 1rem 1.5rem;border:0;border-radius:2.25rem;background:linear-gradient(165deg,color-mix(in oklab,var(--cl-c) var(--cl-hi,78%),#fff),var(--cl-c) 55%);box-shadow:0 1.4rem 1.8rem -1.1rem color-mix(in oklab,var(--cl-c) 55%,#000),inset 0 -.7rem 1.1rem color-mix(in oklab,var(--cl-c) 80%,#000),inset 0 .6rem .9rem rgba(255,255,255,.8);overflow:hidden}
@B .story:nth-child(3n+1){--cl-c:var(--st-a2)}
@B .story:nth-child(3n+2){--cl-c:var(--st-a3)}
@B .story:nth-child(3n+3){--cl-c:var(--st-a1)}
@B .story .pl,@B .cards .pl{border-radius:1.75rem}
@B .story :is(h2,h3){max-width:none;margin:1rem .5rem 0;font:800 1.25rem/1.15 var(--font);letter-spacing:-.03em}
@B .story .mr{margin:.75rem .5rem 0;color:var(--st-ink)}
@B .story .deck{margin:.5rem .5rem 0;color:var(--st-ink);font-weight:600}
@B .bf{margin-top:1.5rem;padding:1.5rem 2rem;border-radius:2rem;background:var(--st-surface);color:var(--st-muted);box-shadow:inset 0 -.4rem .6rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .4rem .6rem rgba(255,255,255,.9)}
@B .bf>span{color:var(--st-ink);font-weight:800}
@B .ah{align-items:flex-start;padding:2rem;border-radius:2.25rem;--cl-c:var(--st-a1);background:linear-gradient(165deg,color-mix(in oklab,var(--cl-c) var(--cl-hi,78%),#fff),var(--cl-c) 55%);box-shadow:0 1.4rem 1.8rem -1.1rem color-mix(in oklab,var(--cl-c) 55%,#000),inset 0 -.7rem 1.1rem color-mix(in oklab,var(--cl-c) 80%,#000),inset 0 .6rem .9rem rgba(255,255,255,.8);text-align:left}
@B .ah h1{font-size:clamp(2rem,1rem + 3vw,3.5rem);line-height:1.03;letter-spacing:-.045em}
@B .ah .eyb{color:var(--st-ink)}
@B .ar>.pl{max-width:none;border-radius:2.25rem}
@B .bdy{gap:1.5rem}
@B .side{padding:1.5rem;border-radius:2rem;background:var(--st-surface);box-shadow:inset 0 -.4rem .6rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .4rem .6rem rgba(255,255,255,.9)}
@B .copy{padding:1.75rem;border-radius:2.25rem;background:var(--st-surface);box-shadow:inset 0 -.5rem .8rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .5rem .8rem rgba(255,255,255,.9)}
@B .copy p{font-size:1.125rem;line-height:1.6}
@B .copy .note{font-style:normal}
@B .toc{border-radius:999px;border-color:transparent;background:var(--st-pill)}
@B .thread,@B .thr{padding:1.75rem;border-radius:2.25rem;background:var(--st-surface)}
@P .pfh{padding-top:2.5rem}
@P .work{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:1.5rem;margin-top:.5rem}
@P .tile{display:flex;flex-direction:column;padding:1rem 1rem 1.5rem;overflow:hidden;border:0;border-radius:2.25rem;background:linear-gradient(165deg,color-mix(in oklab,var(--cl-c) var(--cl-hi,78%),#fff),var(--cl-c) 55%);box-shadow:0 1.4rem 1.8rem -1.1rem color-mix(in oklab,var(--cl-c) 55%,#000),inset 0 -.7rem 1.1rem color-mix(in oklab,var(--cl-c) 80%,#000),inset 0 .6rem .9rem rgba(255,255,255,.8)}
@P .tile:nth-child(3n+1){--cl-c:var(--st-a1)}
@P .tile:nth-child(3n+2){--cl-c:var(--st-a2)}
@P .tile:nth-child(3n+3){--cl-c:var(--st-a3)}
@P .tile .pl{border-radius:1.75rem;aspect-ratio:4/3;margin-top:0}
@P .tile h2{margin:1.125rem .5rem 0;font:800 1.375rem/1.15 var(--font);letter-spacing:-.03em}
@P .tile p{max-width:none;margin:.375rem .5rem 0;color:var(--st-ink);font-size:1rem;font-weight:600}
@P .tile .stamp{margin-top:.5rem;color:var(--st-ink);font-weight:800;font-variant-numeric:tabular-nums}
@media(max-width:40rem){@P .work{grid-template-columns:minmax(0,1fr)}}
@P.cs .hero-plate .pl,@P .pair .pl{border-radius:2.25rem}
@P .facts{padding:1.5rem;border-radius:2rem;background:var(--st-surface);box-shadow:inset 0 -.4rem .6rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .4rem .6rem rgba(255,255,255,.9)}
@P .facts>div{border-bottom-color:var(--st-line)}
@P .pff{margin:1.5rem 0 0;padding:1.5rem 2rem;border-radius:2rem;background:var(--st-surface);color:var(--st-muted);box-shadow:inset 0 -.4rem .6rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .4rem .6rem rgba(255,255,255,.9)}
@P .pff .fw,@P .wd{display:none}
@P .pff a,@P .pff .fl span{color:var(--st-muted)}
@P .pff a:hover{color:var(--st-ink)}
@st .ph{padding:1.5rem 0 .5rem;border:0}
@st .ph h1{font-size:clamp(2rem,1rem + 3vw,3.25rem);letter-spacing:-.045em}
@st .gm{gap:1.5rem}
@st .board{gap:1rem}
@st .cell{border:0;border-radius:1.75rem;background:linear-gradient(165deg,color-mix(in oklab,var(--cl-c) var(--cl-hi,78%),#fff),var(--cl-c) 55%);box-shadow:0 .9rem 1.2rem -.8rem color-mix(in oklab,var(--cl-c) 55%,#000),inset 0 -.5rem .8rem color-mix(in oklab,var(--cl-c) 80%,#000),inset 0 .5rem .7rem rgba(255,255,255,.8)}
@st .cell:nth-child(3n+1){--cl-c:var(--st-a1)}
@st .cell:nth-child(3n+2){--cl-c:var(--st-a2)}
@st .cell:nth-child(3n+3){--cl-c:var(--st-a3)}
@st .cell.lit{--cl-c:var(--st-action)}
@st .gm .ctl{display:flex;flex-direction:column;gap:1rem}
@st .hud{border:0;display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:1rem}
@st .hud .row{flex-direction:column;align-items:flex-start;gap:.25rem;padding:1rem 1.25rem;border:0;border-radius:1.75rem;background:var(--st-surface);box-shadow:inset 0 -.4rem .6rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .4rem .6rem rgba(255,255,255,.9)}
@st .hud .big{font:800 2rem/1 var(--font);letter-spacing:-.05em}
@st .lbl.lbl{color:var(--st-muted)}
@st .ctl .rows:not(.hud){border-top:0}
@st .ctl .rows:not(.hud) .row{padding:.75rem 1.25rem;border:0;border-radius:1.5rem;background:var(--st-surface);margin-bottom:.625rem;box-shadow:inset 0 -.3rem .5rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .3rem .5rem rgba(255,255,255,.9)}
@st .rank{font:800 1rem var(--font);color:var(--st-ink)}
@st .bar{height:.875rem;border-radius:999px;background:var(--st-pill);box-shadow:inset 0 .25rem .4rem color-mix(in oklab,var(--st-bg) 65%,var(--st-ink))}
@st .bar i{border-radius:999px;background:linear-gradient(170deg,color-mix(in oklab,var(--st-action) 80%,#fff),var(--st-action))}
@st .gcab{border-radius:2.25rem;box-shadow:inset 0 -.5rem .8rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink));border:0;background:var(--st-surface)}
@st .gcard{border-radius:2rem;box-shadow:inset 0 -.4rem .6rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink));background:var(--st-surface)}
@st .gbar{border-radius:999px;background:var(--st-pill)}
@st .gbar i{background:var(--st-action)}
`

const clayToolsCSS = `
@D{--sel:var(--st-a1);--ok-t:var(--st-a2);--warn-t:var(--st-a3);--bad-t:var(--st-a1)}
@D .mn{padding:1.25rem var(--gutter) 3rem}
@D .page.ap{max-width:none;gap:1.25rem}
@D .ap .ph{padding:1.5rem 1.75rem;border-radius:2.25rem;--cl-c:var(--st-a1);background:linear-gradient(165deg,color-mix(in oklab,var(--cl-c) var(--cl-hi,78%),#fff),var(--cl-c) 55%);box-shadow:0 1.4rem 1.8rem -1.1rem color-mix(in oklab,var(--cl-c) 55%,#000),inset 0 -.7rem 1.1rem color-mix(in oklab,var(--cl-c) 80%,#000),inset 0 .6rem .9rem rgba(255,255,255,.8)}
@D .ap .ph h1{font-size:clamp(1.75rem,1rem + 2vw,2.5rem);letter-spacing:-.045em}
@D .ap .ph .eyb,@D .ap .ph .sub{color:var(--st-ink)}
@D .ap .compose{padding:.5rem .5rem .5rem 1.5rem;border:0;border-radius:999px;background:var(--st-surface);box-shadow:inset 0 -.35rem .55rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .35rem .55rem rgba(255,255,255,.9)}
@D .ap .rows{display:flex;flex-direction:column;gap:1rem;padding:0;border:0;background:none}
@D .ap .row{flex-direction:row;padding:1.125rem 1.5rem;border:0;border-radius:1.75rem;background:var(--st-surface);box-shadow:0 .9rem 1.2rem -.9rem color-mix(in oklab,var(--st-action) 35%,transparent),inset 0 -.4rem .6rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .4rem .6rem rgba(255,255,255,.9)}
@D .ap .row::before{display:none}
@D .ap .rows .row:hover{background:var(--st-surface)}
@D .ap .rt b{font:800 1.0625rem/1.25 var(--font);letter-spacing:-.02em}
@D .ap .s-done .rt b{color:var(--st-ink)}
@D .ap .rt small{color:var(--st-muted)}
@D .ap .meta{padding:.125rem .75rem;border-radius:999px;background:var(--st-a1);color:var(--st-ink)}
@A .meta,@A .s-done .meta,@A .s-bad .meta{color:var(--st-ink)}
@D .ap .prog,@D .ap .cal,@D .ap .col,@D .ap .matrix{border:0;border-radius:2rem;background:var(--st-surface);box-shadow:inset 0 -.4rem .6rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .4rem .6rem rgba(255,255,255,.9)}
@D .ap .cal{padding-block:.75rem;box-shadow:0 .9rem 1.2rem -.9rem color-mix(in oklab,var(--st-action) 35%,transparent)}
@D .ap .sum{padding:1.5rem;border:0;border-radius:2.25rem;background:var(--st-action);color:var(--st-on-action);box-shadow:0 1.4rem 1.8rem -1.1rem color-mix(in oklab,var(--st-action) 60%,#000),inset 0 -.8rem 1.2rem var(--st-deep),inset 0 .5rem .8rem rgba(255,255,255,.22)}
@D .ap .sum,@D .ap .sum span{color:var(--st-on-action)}
@D .ap .sum b{font:800 2.25rem/1 var(--font);letter-spacing:-.05em;color:var(--st-on-action)}
@D .ap .sum .bar{background:var(--st-deep)}
@D .ap .sum .bar i{background:var(--st-surface)}
@D .ap .col{padding:.75rem}
@D .ap .col .card{padding:.75rem;border:0;border-radius:1.25rem;background:var(--st-pill)}
@D .slot{border-radius:1.25rem;background:var(--st-a1);box-shadow:none;color:var(--st-ink)}
@D .agenda li{padding:1rem 1.25rem;margin-bottom:1rem;border:0;border-radius:1.75rem;background:var(--st-surface);box-shadow:inset 0 -.4rem .6rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .4rem .6rem rgba(255,255,255,.9)}
@D .inp{border:0;border-radius:1.25rem;background:var(--st-pill);box-shadow:inset 0 .3rem .5rem color-mix(in oklab,var(--st-bg) 70%,var(--st-ink))}
@D .pill{border-radius:999px}
@D .sw{border:0;background:var(--st-pill);box-shadow:inset 0 .25rem .4rem color-mix(in oklab,var(--st-bg) 65%,var(--st-ink))}
@D .sw.on{background:var(--st-action)}
@D .sw.on::after{background:var(--st-surface)}
@media(min-width:64rem){
@A[data-nav=side]{grid-template-columns:16.5rem minmax(0,1fr)}
@A[data-nav=side] .tb{width:auto;max-width:none;height:calc(100vh - 2.5rem);margin:1.25rem 0 1.25rem 1.25rem;padding:1.25rem .875rem;border-radius:2.25rem;flex-direction:column;align-items:stretch;flex-wrap:nowrap}
@A[data-nav=side] .tb nav{margin-left:0;flex-direction:column;gap:.375rem}
@A[data-nav=side] .tb nav a{height:2.75rem;border-radius:999px}
@A[data-nav=side] .tb nav a.on{box-shadow:none;font-weight:800}
@A[data-nav=side] .mn{min-height:0;padding:1.25rem 1.25rem 3rem}
}
@D .stage{min-height:100vh}
@D .phone{max-width:30rem;background:transparent}
@D .top{height:auto;padding:1rem 1rem .5rem}
@D .tbtn{border:0;border-radius:50%;background:var(--st-surface);box-shadow:inset 0 -.3rem .5rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .3rem .5rem rgba(255,255,255,.9)}
@D .scr{padding:.5rem 1rem 1.5rem}
@D .phone .ph{padding:1.25rem 1.5rem}
@D .phone .ph h1{font-size:2.25rem}
@D .phone .prog.ring,@D .wk li,@D .gc{border:0;border-radius:2rem;background:var(--st-surface);box-shadow:inset 0 -.4rem .6rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .4rem .6rem rgba(255,255,255,.9)}
@D .rg .tr{stroke:var(--st-pill)}
@D .rg .vl{stroke:var(--st-action)}
@D .dock{background:none}
@D .tabbar{padding:.375rem;border:0;border-radius:999px;background:var(--st-surface);box-shadow:0 1rem 1.6rem -1rem color-mix(in oklab,var(--st-action) 40%,transparent),inset 0 -.35rem .6rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .35rem .6rem rgba(255,255,255,.9)}
@D .tabbar a{color:var(--st-muted)}
@D .tabbar a.on{background:var(--st-a1);color:var(--st-ink)}
@D .fab{background:radial-gradient(circle at 30% 24%,color-mix(in oklab,var(--st-action) 55%,#fff),var(--st-action) 60%);color:var(--st-on-action);box-shadow:0 .6rem 0 var(--st-deep),inset 0 .4rem .6rem rgba(255,255,255,.4)}
@X{--px-page:var(--st-bg);--px-card:var(--st-surface);--px-hov:var(--st-pill);--px-sel:var(--st-a1);--px-line:var(--st-line);--px-line2:var(--st-line);--px-chrome:var(--st-surface);--ok-t:var(--st-a2);--warn-t:var(--st-a3);--bad-t:var(--st-a1)}
@X .px-card,@X .px-c,@X .px-col{border:0;border-radius:2rem;background:var(--st-surface);box-shadow:inset 0 -.4rem .6rem color-mix(in oklab,var(--st-bg) 80%,var(--st-ink)),inset 0 .4rem .6rem rgba(255,255,255,.9)}
@X .px-kpi>div:first-child{background:var(--st-action);color:var(--st-on-action)}
@X .btn,@X .px-btn,@X .px-ib,@X .px-search,@X .px-seg{border-radius:999px}
@X .px-ph h1{letter-spacing:-.045em}
@X .px-main{padding-inline:var(--gutter)}
`
