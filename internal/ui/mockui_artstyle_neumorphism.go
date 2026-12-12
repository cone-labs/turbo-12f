package ui

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Neumorphism (soft UI): one base colour for the page and every object, a dark shadow to the lower right and a light one to the upper left
// make a shape rise out of the surface, the reverse inside makes a well; a control is pressed by turning its shadow inward. The look fails an
// accessibility check when it is done carelessly, so this one is guarded three ways: every control carries a 1px edge that holds 3:1 on the
// base (shadows alone are invisible to a low-contrast eye), a focus ring is always drawn, and a state is never shadow alone (a pressed or
// selected control also takes the action colour, a mark or a heavier weight). Whole sites in this look are tiring, so it is used on a
// focused composition: the hero is one device (a dial with its two buttons), the rest is plain surface. Recipe: design/mock-references/art-styles.md
// section 5, "Dimensional"; minick.studio/styles/neumorphism.

func init() {
	registerStyle(artStyle{
		ID:     "neumorphism",
		Tokens: nmTokens,
		CSS:    nmCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   nmLandingHero,
			"shop":      nmShopHero,
			"countdown": nmCountdownHero,
			"blog":      nmBlogHero,
			"portfolio": nmPortfolioHero,
		},
		Allow: map[slopRule]string{
			slopCards:  "neumorphism makes every object out of the same surface: points, plans, products, posts, projects and rows are all raised or sunk shapes with an edge, by definition of the style; the edge is also what keeps a shape visible at 3:1",
			slopArrows: "not the style's: the plain flavours the page is forced into draw their own chevrons (accordion carets, pager, filter menu, nav glyphs); no hero, button or link of this style adds an arrow",
			slopTilt:   "not the style's: the shop's product drawings and the blog's and portfolio's plate art carry rotated shapes in the template's own inline SVG; the style's CSS rotates nothing and its dial is drawn with a conic gradient, not a rotated element",
		},
	})
}

// ---------- tokens ----------

// nmTokens: the project's own ground made into a mid-light base (a soft shadow needs room to go darker and lighter than the surface),
// the dark shadow the base turned toward its ink, the light shadow the base turned toward white, an edge that holds 3:1 on the base, the
// project's primary as the one flat action (deepened until it holds 3:1 on the base and its label 4.5:1) and the other two hues as the dial's
// arcs. Ink and Muted hold on the base.
func nmTokens(th rolecontext.MockTheme) styleTokens {
	var t styleTokens
	h, s, l := hslOf(th.Background)
	t.Bg = hexOfHSL(h, min(s, .3), min(max(l, .84), .91))
	t.Surface = t.Bg
	_, _, bl := hslOf(t.Bg)
	bh, bs, _ := hslOf(t.Bg)
	shd := hexOfHSL(bh, min(bs*1.1, .4), max(bl-.17, .4))
	// text inside a well sits where the dark shadow falls inward, so it must hold there too
	well := mix(t.Bg, shd, .95)
	t.Ink = holdOn(th.Text, 9, t.Bg, well)
	t.Muted = holdOn(th.Muted, styleTextRatio, t.Bg, well)
	hil := mix(t.Bg, "#ffffff", .85)
	edge := t.Bg
	for i := 1; i <= 40 && rolecontext.Contrast(edge, t.Bg) < 3; i++ {
		edge = mix(t.Bg, t.Ink, float64(i)/40)
	}
	shape := func(hex string) string {
		if rolecontext.Contrast(hex, t.Bg) >= 3 {
			return hex
		}
		hh, ss, ll := hslOf(hex)
		for range 40 {
			if ll = max(ll-.02, .08); rolecontext.Contrast(hexOfHSL(hh, ss, ll), t.Bg) >= 3 {
				break
			}
		}
		return hexOfHSL(hh, ss, ll)
	}
	action := shape(th.Primary)
	for range 20 {
		if rolecontext.Contrast(labelOn(action), action) >= 6.5 {
			break
		}
		action = mix(action, "#000000", .06)
	}
	t.Line = edge
	t.Action, t.A1, t.A2, t.A3 = action, action, shape(th.Secondary), shape(th.Accent)
	t.Link = holdOn(action, styleTextRatio, t.Bg, well)
	t = t.finish()
	t.Extra = map[string]string{"shd": shd, "hil": hil, "edge": edge, "faint": mix(t.Bg, t.Ink, .1)}
	return t
}

// ---------- the project's own words ----------

var nmNumberRe = regexp.MustCompile(`[$€£]?\d[\d:.,]*%?`)

type nmFacts struct{ Big, Unit, Cap string }

// nmFactsOf is what the dial says: the first short number in the items with the word after it, captioned by the eyebrow or the item it
// came from; with no number the dial says the brand. Nothing is invented.
func nmFactsOf(c *mockCtx) nmFacts {
	s := c.scr
	f := nmFacts{Big: c.spec.Brand, Cap: s.Eyebrow}
	from := ""
	for _, it := range s.Items {
		for _, src := range []string{it.Meta, it.Text, it.Title} {
			m := nmNumberRe.FindStringIndex(src)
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

func nmKick(t string) string {
	if strings.TrimSpace(t) == "" {
		return ""
	}
	return `<p class="nm-kick">` + esc(t) + `</p>`
}

// nmDial is the device: a raised disc with a groove, an arc in the action colour whose length comes from the brand's seed, a raised core
// that carries the number, and the two round buttons under it. It is a picture of a control, not a control: aria-hidden, no state of its own.
func nmDial(c *mockCtx, words bool) string {
	f := nmFactsOf(c)
	seed := brandSeed(c.spec.Brand)
	arc := 52 + seedPick(seed, "nm-arc", 34)
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="nm-device" aria-hidden="true"><div class="nm-dial" style="--nm-p:%d%%"><i class="nm-groove"></i><i class="nm-arc"></i><div class="nm-core">`, arc)
	if words {
		b.WriteString(`<p class="nm-big">` + esc(f.Big))
		if f.Unit != "" {
			b.WriteString(`<small>` + esc(f.Unit) + `</small>`)
		}
		b.WriteString(`</p>`)
		if f.Cap != "" {
			b.WriteString(`<p class="nm-note">` + esc(f.Cap) + `</p>`)
		}
	}
	b.WriteString(`</div></div><div class="nm-pair"><i class="nm-pm">`)
	b.WriteString(`<svg viewBox="0 0 24 24"><path d="M6 12h12" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round"/></svg></i><i class="nm-pm"><svg viewBox="0 0 24 24"><path d="M6 12h12M12 6v12" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round"/></svg></i></div></div>`)
	return b.String()
}

func nmLandingHero(c *mockCtx) string {
	s := c.scr
	return `<header class="lp-hero nm-hero" data-k="hero"><div class="nm-copy">` + nmKick(s.Eyebrow) + `<h1 class="display">` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "lede") + c.ctaButton("lg") + `</div>` + nmDial(c, true) + `</header>`
}

// nmShopHero: the headline and its line, the cart as a raised link (no arrow, as in the house look), beside a small dial that says how many
// things the shelf holds, the one number the page really has.
func nmShopHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="sp nm-sp" data-k="header"><div class="nm-copy"><h1>` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "sub"))
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(c.screenLink("link nm-go", cart, `<span>`+esc(s.Cta)+`</span>`+iconBagAdd))
		} else {
			b.WriteString(`<span class="link nm-go"><span>` + esc(s.Cta) + `</span>` + iconBagAdd + `</span>`)
		}
	}
	b.WriteString(`</div>`)
	if n := len(s.Items); n > 0 {
		fmt.Fprintf(&b, `<div class="nm-device nm-mini" aria-hidden="true"><div class="nm-dial" style="--nm-p:%d%%"><i class="nm-groove"></i><i class="nm-arc"></i><div class="nm-core"><p class="nm-big">%d</p><p class="nm-note">products</p></div></div></div>`, 62+seedPick(brandSeed(c.spec.Brand), "nm-arc", 30), n)
	}
	b.WriteString(`</header>`)
	return b.String()
}

// nmCountdownHero: the headline and the date, and the four units as four wells in one raised panel; the clock keeps its tick attributes.
func nmCountdownHero(c *mockCtx) string {
	s := c.scr
	l, t := c.cdLook(), c.countdownTarget()
	h1, ledes := c.cdNames()
	var b strings.Builder
	b.WriteString(`<header class="cd-mast nm-cd" data-k="hero"><div class="nm-copy">` + nmKick(s.Eyebrow) + h1)
	for _, lede := range ledes {
		b.WriteString(pText(lede, "lede"))
	}
	b.WriteString(`<p class="nm-date">` + esc(t.Format("2 January 2006")))
	if place(s.Tagline) {
		b.WriteString(` · ` + esc(s.Tagline))
	}
	b.WriteString(`</p>`)
	if len(s.Items) > 0 {
		b.WriteString(`<a class="cd-begin nm-begin" href="#schedule">Begin</a>`)
	}
	b.WriteString(`</div>` + c.cdClock(l, t) + `</header>`)
	return b.String()
}

func nmBlogHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="bh nm-bh" data-k="header"><div class="nm-copy">` + nmKick(s.Eyebrow) + `<h1>` + esc(s.Headline) + `</h1>` + pText(s.Tagline, "lede"))
	if featured := blogFlavour(c.spec.Mood) == flPaper && len(s.Items) >= 3; !featured && s.Cta != "" {
		b.WriteString(`<div class="acts-row"><button type="button" class="btn ghost chip">` + esc(s.Cta) + `</button></div>`)
	}
	b.WriteString(`</div></header>`)
	return b.String()
}

func nmPortfolioHero(c *mockCtx) string {
	s := c.scr
	return `<header class="pfh nm-bh" data-k="header"><div class="nm-copy">` + nmKick(s.Eyebrow) + `<h1 class="display">` + esc(s.Headline) + `</h1><div class="pfd">` + pText(s.Tagline, "cnt") + ghostIf(s.Cta) + `</div></div></header>`
}

// ---------- the stylesheet ----------

func nmCSS(c *mockCtx) string {
	css := nmBaseCSS + nmLandingCSS + nmShopCSS + nmCountdownCSS + nmContentCSS + nmToolsCSS
	return strings.NewReplacer(
		"@ROUNDED", fontStacks["rounded"],
		"@L", "@st .app[data-fl]", "@S", "@st .app.shop[data-flavour]", "@C", "@st .app.cd[data-look]",
		"@B", "@st .app .bp", "@P", "@st .app .ps", "@D", "@st .app[data-shell]", "@X", "@st .app.px", "@A", "@st .app",
	).Replace(css)
}

// nmBaseCSS holds the three depths (raised, small raised, well), the edge every control carries, the focus ring and the pressed state.
const nmBaseCSS = `
@st{--font:@ROUNDED;--ui:@ROUNDED;--r:1.25rem;--r-sm:.75rem;--wide:72rem;--nm-up:.625rem .625rem 1.375rem var(--st-shd),-.625rem -.625rem 1.375rem var(--st-hil);--nm-up-s:.3125rem .3125rem .75rem var(--st-shd),-.3125rem -.3125rem .75rem var(--st-hil);--nm-in:inset .375rem .375rem .75rem var(--st-shd),inset -.375rem -.375rem .75rem var(--st-hil);--field:var(--st-faint);--glass:transparent;--on-p:var(--st-on-action);color-scheme:light}
@A,@A[data-fl],@A.shop[data-flavour],@A.cd[data-look]{background:transparent}
@st ::selection{background:var(--st-action);color:var(--st-on-action)}
@A a:focus-visible,@A button:focus-visible,@A summary:focus-visible{outline:3px solid var(--st-link);outline-offset:4px;border-radius:1rem}
@A h1,@A h2,@A h3{font-family:var(--font);font-weight:700;letter-spacing:-.035em;color:var(--st-ink)}
@A .btn,@A .lpb{min-height:3rem;height:auto;padding:0 1.625rem;border:1px solid var(--st-edge);border-radius:1rem;background:var(--st-action);color:var(--st-on-action);box-shadow:var(--nm-up-s);font:700 1rem/1 var(--font);letter-spacing:-.005em;filter:none;transition:box-shadow .14s ease-out,transform .14s ease-out}
@A .btn:hover{background:var(--st-action);filter:none;box-shadow:.1875rem .1875rem .5rem var(--st-shd),-.1875rem -.1875rem .5rem var(--st-hil)}
@A .btn:active{transform:translateY(1px);box-shadow:inset .25rem .25rem .5rem rgba(0,0,0,.28),inset -.25rem -.25rem .5rem rgba(255,255,255,.16)}
@A .btn.lg{min-height:3.5rem;padding:0 2rem;font-size:1.0625rem}
@A .btn.ghost{background:var(--st-bg);color:var(--st-ink)}
@A .btn.ghost:hover{background:var(--st-bg);color:var(--st-ink)}
@A .btn.ghost:active{box-shadow:var(--nm-in)}
@A .link{color:var(--st-link);font-weight:700}
@A .lede,@A .sub{color:var(--st-muted)}
@A .eyb,@A .lbl{color:var(--st-muted);font-weight:600;letter-spacing:0;text-transform:none}
@A .tb{position:static;z-index:5;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 1rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);height:auto;min-height:0;margin:1.5rem auto 0;padding:.625rem .75rem .625rem 1.25rem;overflow:visible;mask:none;animation:none;border:0;border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-up-s)}
@A .tb .brand i{border-radius:.875rem;background:var(--st-action);color:var(--st-on-action);box-shadow:var(--nm-up-s)}
@A .tb .brand span{white-space:normal;font-weight:700;letter-spacing:-.025em;color:var(--st-ink)}
@A .tb nav{margin-left:auto;flex:0 1 auto;min-width:0;max-width:100%;flex-wrap:wrap;gap:.375rem}
@A .tb nav a{padding:.5rem 1rem;border:1px solid transparent;border-radius:.875rem;color:var(--st-muted);font-size:.9375rem;font-weight:600}
@A .tb nav a:hover{color:var(--st-ink)}
@A .tb nav a.on{border-color:var(--st-edge);background:var(--st-bg);color:var(--st-ink);font-weight:700;box-shadow:var(--nm-in)}
@A .tb nav a.on::after{display:block;left:50%;right:auto;bottom:.1875rem;width:.375rem;height:.375rem;margin-left:-.1875rem;border-radius:50%;background:var(--st-link)}
@A .tbr{margin-left:0}
@A .mn{padding:1.5rem var(--gutter) 5rem}
@A .page{max-width:var(--wide);gap:2rem}
@A .nm-kick{align-self:flex-start;margin:0 0 1.25rem;padding:.4rem 1.125rem;border:1px solid var(--st-edge);border-radius:999px;background:var(--st-bg);box-shadow:var(--nm-in);color:var(--st-ink);font:700 .9375rem/1.3 var(--font);letter-spacing:0;text-transform:none}
@A .nm-copy{display:flex;flex-direction:column;align-items:flex-start;min-width:0}
@A .nm-copy h1{max-width:13ch;font-size:clamp(2.5rem,1rem + 4.4vw,4.5rem);line-height:1.02;letter-spacing:-.045em;text-wrap:balance;overflow-wrap:anywhere}
@A .nm-copy .lede,@A .nm-copy .sub{max-width:29rem;margin-top:1.25rem;color:var(--st-muted);font-size:1.1875rem;font-weight:500;line-height:1.5}
@A .nm-copy .btn{margin-top:2rem}
@A .nm-device{display:flex;flex-direction:column;align-items:center;gap:2rem;width:100%;max-width:25rem;margin-inline:auto}
@A .nm-dial{position:relative;width:100%;aspect-ratio:1/1;border-radius:50%;background:var(--st-bg);box-shadow:1.25rem 1.25rem 2.5rem var(--st-shd),-1.25rem -1.25rem 2.5rem var(--st-hil)}
@A .nm-groove{position:absolute;inset:8%;border-radius:50%;box-shadow:var(--nm-in)}
@A .nm-arc{position:absolute;inset:11%;border-radius:50%;background:conic-gradient(from 200deg,var(--st-action) 0,var(--st-a2) var(--nm-p),transparent var(--nm-p));-webkit-mask:radial-gradient(farthest-side,transparent calc(100% - 1rem),#000 calc(100% - .9rem));mask:radial-gradient(farthest-side,transparent calc(100% - 1rem),#000 calc(100% - .9rem))}
@A .nm-core{position:absolute;inset:25%;display:flex;flex-direction:column;align-items:center;justify-content:center;padding:.5rem;border:1px solid var(--st-edge);border-radius:50%;background:var(--st-bg);box-shadow:var(--nm-up-s);text-align:center}
@A .nm-big{display:flex;align-items:baseline;justify-content:center;flex-wrap:wrap;gap:.25rem;font:800 clamp(2.5rem,1rem + 3.4vw,3.75rem)/.95 var(--font);letter-spacing:-.05em;color:var(--st-ink);font-variant-numeric:tabular-nums;overflow-wrap:anywhere}
@A .nm-big small{font:700 1rem/1 var(--font);letter-spacing:0;color:var(--st-muted)}
@A .nm-note{margin-top:.375rem;max-width:9rem;color:var(--st-muted);font-size:.8125rem;font-weight:600;line-height:1.25}
@A .nm-pair{display:flex;gap:1.5rem}
@A .nm-pm{display:grid;place-items:center;width:3.5rem;height:3.5rem;border:1px solid var(--st-edge);border-radius:50%;background:var(--st-bg);box-shadow:var(--nm-up-s);color:var(--st-ink)}
@A .nm-pm svg{width:1.5rem;height:1.5rem}
@A .sq,@A .ctl{border:1px solid var(--st-edge);border-radius:.875rem;background:var(--st-bg);color:var(--st-ink);box-shadow:var(--nm-up-s)}
@A .tags li,@A .chip:not(.btn){border:1px solid var(--st-edge);border-radius:999px;background:var(--st-bg);color:var(--st-ink);box-shadow:var(--nm-in)}
`

const nmLandingCSS = `
@L .lp-tb .tbr{display:none}
@L .lp-tb nav{margin:0 0 0 auto}
@media(max-width:40rem){@L .lp-tb{flex-wrap:nowrap}@L .lp-tb .brand{flex:1 1 auto;min-width:0}@L .lp-tb .brand span{font-size:1.0625rem}@L .lp-tb .tbr{display:flex;margin-left:auto}@L .lp-tb .lp-next{padding:.5rem 1rem;border:1px solid var(--st-edge);border-radius:.875rem;background:var(--st-bg);color:var(--st-ink);box-shadow:var(--nm-up-s)}}
@L .lp-mn{padding-bottom:0}
@L .lp{gap:3rem}
@L .lp>*+*{margin-top:0}
@L .nm-hero{display:grid;grid-template-columns:minmax(0,1.1fr) minmax(0,1fr);gap:3rem;align-items:center;padding:3rem 0 1.5rem}
@media(max-width:52rem){@L .nm-hero{grid-template-columns:minmax(0,1fr);gap:3rem;padding-top:1.5rem}@L .nm-device{max-width:20rem}}
@L .points{display:grid;grid-template-columns:repeat(auto-fit,minmax(14.5rem,1fr));gap:1.75rem}
@L .pt{position:relative;display:flex;flex-direction:column;gap:.5rem;min-height:0;padding:5.5rem 1.5rem 1.75rem;border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-in);cursor:default}
@L .pt::before{content:"";position:absolute;left:1.5rem;top:1.25rem;width:3.25rem;height:3.25rem;border:1px solid var(--st-edge);border-radius:50%;background:var(--st-bg);box-shadow:var(--nm-up-s)}
@L .pt::after{content:"";position:absolute;left:2.5rem;top:2.25rem;width:1.25rem;height:1.25rem;border-radius:50%;background:var(--st-action)}
@L .pt:nth-child(3n+2)::after{border-radius:.375rem;background:var(--st-a2)}
@L .pt:nth-child(3n+3)::after{border-radius:50% 50% 50% .25rem;background:var(--st-a3)}
@L .pt .idx{display:none}
@L .pt h3{font-size:1.3125rem;line-height:1.15;letter-spacing:-.03em}
@L .pt p{margin:0;padding:0;color:var(--st-muted);font-size:1rem;line-height:1.5}
@L .plans{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:2rem}
@L .plan{display:flex;flex-direction:column;align-items:flex-start;gap:.5rem;min-height:0;padding:1.875rem;border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-up);cursor:default}
@L .plan:nth-child(3n+2){border-color:var(--st-edge);background:var(--st-action);color:var(--st-on-action)}
@L .plan:nth-child(3n+2) h3,@L .plan:nth-child(3n+2) .price{color:var(--st-on-action)}
@L .plan:nth-child(3n+2) p,@L .plan:nth-child(3n+2) .per{color:var(--st-on-action)}
@L .plan h3{font-size:1.25rem}
@L .plan .price{font:800 clamp(2.5rem,1rem + 3vw,3.5rem)/1 var(--font);letter-spacing:-.05em}
@L .plan .per{color:var(--st-muted)}
@L .plan p{margin:0;color:var(--st-muted)}
@L .plan .btn.ghost{margin-top:auto}
@L .plan:nth-child(3n+2) .btn.ghost{background:var(--st-bg);color:var(--st-ink)}
@media(max-width:52rem){@L .plans{grid-template-columns:minmax(0,1fr)}}
@L .lp-fw{padding:3rem var(--gutter) 0}
@L .lp-end{display:grid;grid-template-columns:minmax(0,3fr) minmax(0,2fr);gap:2rem;margin-top:0}
@L .lp-el,@L .lp-er{display:flex;flex-direction:column;gap:2rem}
@L .lp-big{flex:1;display:flex;flex-direction:column;justify-content:flex-end;padding:2.25rem;border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-up)}
@L .lp-big h2{max-width:14ch;color:var(--st-ink);font-size:clamp(1.75rem,1rem + 2.4vw,3rem);line-height:1.05;letter-spacing:-.04em}
@L .lp-cta{display:flex;padding:0;background:none}
@L .lp-cta .lpb::after,@L .lp-cta .ic,@L .lp-cta svg{display:none}
@L .lp-cta .lpb{min-height:3.5rem;padding:0 2rem;border:1px solid var(--st-edge);background:var(--st-action);color:var(--st-on-action);box-shadow:var(--nm-up-s)}
@L .lp-art{flex:1;min-height:9rem;overflow:hidden;border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-in)}
@L .lp-art svg{display:none}
@L .lp-links{display:flex;flex-wrap:wrap;align-items:center;gap:.75rem 1.5rem;padding:1.25rem 1.5rem;border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-up-s)}
@L .lp-foot nav a{color:var(--st-muted);font-weight:600}
@L .lp-foot nav a.on{color:var(--st-ink)}
@L .lp-fine{padding:.5rem 0 2.5rem;color:var(--st-muted)}
@media(max-width:52rem){@L .lp-end{grid-template-columns:minmax(0,1fr)}}
`

const nmShopCSS = `
@S .ann{min-height:0;margin:1.5rem auto 0;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:.625rem 1.25rem;border:1px solid var(--st-edge);border-radius:999px;background:var(--st-bg);box-shadow:var(--nm-in);color:var(--st-ink);font:700 .9375rem/1.3 var(--font);text-align:center}
@S .ann p{color:inherit}
@S .sh{display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 1rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);min-height:0;margin:1.5rem auto 0;padding:.625rem .75rem .625rem 1.5rem;border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-up-s)}
@S .wm{padding:0;font:800 1.375rem/1 var(--font);letter-spacing:-.04em;color:var(--st-ink)}
@S .sh nav{flex:1;display:flex;flex-wrap:wrap;justify-content:flex-end;gap:.375rem;padding:0;mask:none;animation:none;overflow:visible}
@S .sh nav a{padding:.5rem 1rem;border:1px solid transparent;border-radius:.875rem;color:var(--st-muted);font-size:.9375rem;font-weight:600}
@S .sh nav a[aria-current]{border-color:var(--st-edge);color:var(--st-link);font-weight:700;box-shadow:var(--nm-in)}
@S .srch{color:var(--st-muted)}
@S .bag b{background:var(--st-action);color:var(--st-on-action)}
@S .mn.pg-shelf,@S .mn.pg-product,@S .mn.pg-cart{padding:1rem 0 4rem}
@S .sx{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-inline:auto}
@S .nm-sp{display:grid;grid-template-columns:minmax(0,1.3fr) minmax(0,1fr);gap:2rem;align-items:center;padding:2.5rem 0 2rem}
@S .nm-sp .nm-copy h1{max-width:12ch;font-size:clamp(2.5rem,1rem + 4vw,4rem)}
@S .nm-sp .nm-mini{max-width:15rem}
@S .nm-sp .nm-big{font-size:clamp(2rem,1rem + 2vw,3rem)}
@S .nm-go{display:inline-flex;align-items:center;gap:.625rem;margin-top:1.75rem;padding:.875rem 1.5rem;border:1px solid var(--st-edge);border-radius:1rem;background:var(--st-action);color:var(--st-on-action);box-shadow:var(--nm-up-s);font:700 1rem/1 var(--font)}
@S .nm-go svg{width:1.25rem;height:1.25rem}
@media(max-width:52rem){@S .nm-sp{grid-template-columns:minmax(0,1fr)}@S .nm-sp .nm-mini{display:none}}
@S .tbar{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.5rem 1rem;min-height:0;margin:0 0 2rem;padding:.625rem 1.25rem;border:1px solid var(--st-edge);border-radius:999px;background:var(--st-bg);box-shadow:var(--nm-in);font-size:.9375rem;font-weight:600}
@S .tf{color:var(--st-ink)}
@S .cnt,@S .lb{color:var(--st-muted)}
@S .shelf{--rg:0px;display:grid;grid-template-columns:repeat(var(--c),minmax(0,1fr));gap:2rem}
@S .product{display:flex;flex-direction:column;min-width:0;padding:1rem 1rem 1.5rem;border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-up);overflow:visible}
@S .product>.plate{border:1px solid var(--st-faint);border-radius:1.125rem;margin:0;background:var(--st-bg);box-shadow:var(--nm-in)}
@S .plate.pa svg{inset:8%;width:84%;height:84%}
@S .product>h3{margin:1.25rem .5rem 0;font:800 1.1875rem/1.2 var(--font);letter-spacing:-.03em}
@S .product>.t{margin:.375rem .5rem 0;color:var(--st-muted);font-size:.9375rem;line-height:1.45}
@S .product>.cost{margin:auto .5rem 0;padding-top:1rem;font:800 1.25rem/1 var(--font);letter-spacing:-.03em}
@S .product>footer{margin:.75rem .5rem 0}
@S .product>footer .btn{width:100%}
@S .price{font-family:var(--font);font-weight:800}
@S .badge{border:1px solid var(--st-edge);border-radius:999px;background:var(--st-bg);color:var(--st-ink);font:800 .8125rem var(--font);box-shadow:var(--nm-up-s)}
@S .gal .plate{border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-in)}
@S .pdx{gap:3rem}
@S .info{padding:2rem;border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-up)}
@S .info h1{font-size:clamp(2rem,1rem + 2.6vw,3rem)}
@S .pill span{border:1px solid var(--st-edge);border-radius:.875rem;background:var(--st-bg);box-shadow:var(--nm-up-s)}
@S .pill:has(input:checked) span{background:var(--st-action);color:var(--st-on-action);font-weight:800;box-shadow:var(--nm-in)}
@S .qty,@S .lq{border:1px solid var(--st-edge);border-radius:.875rem;background:var(--st-bg);box-shadow:var(--nm-in)}
@S .buyrow .btn{border-radius:1rem}
@S .acc,@S .accs{border-color:var(--st-edge)}
@S .rc .plate{background:var(--st-bg);box-shadow:var(--nm-in)}
@S .cartx{gap:2rem}
@S .line{padding:1rem 1.25rem;margin-bottom:1.25rem;border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-up-s)}
@S .line .plate{border-radius:1rem;background:var(--st-bg);box-shadow:var(--nm-in)}
@S .th{border-bottom-color:var(--st-edge)}
@S .sumpanel{padding:1.75rem;border:1px solid var(--st-edge);border-radius:1.5rem;background:var(--st-action);color:var(--st-on-action);box-shadow:var(--nm-up)}
@S .sumpanel *{color:inherit}
@S .sumpanel .btn{background:var(--st-bg);color:var(--st-ink)}
@S .sf{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin:3rem auto 0;padding:0;background:none;color:var(--st-ink)}
@S .fg{padding:2rem;border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-in)}
@S .fh{font:800 1.125rem var(--font);letter-spacing:-.02em}
@S .fc,@S .fs,@S .em{color:var(--st-muted)}
@S .nlf{border:1px solid var(--st-edge);border-radius:999px;background:var(--st-bg);box-shadow:var(--nm-in)}
@media(max-width:40rem){@S .sh nav{display:none}@S .sh:has(.bg[open]) nav{display:flex;flex-basis:100%;justify-content:flex-start}@S .sh .bg{display:block}@S .sh .srch{margin-left:auto}@S .shelf{grid-template-columns:repeat(2,minmax(0,1fr));gap:1.25rem}@S .product{padding:.75rem .75rem 1.25rem;border-radius:1.25rem}@S .product>h3{font-size:1.0625rem;overflow-wrap:anywhere}@S .product>footer .btn{padding:0 .75rem;font-size:.9375rem}}
`

const nmCountdownCSS = `
@C{--cd-pad:var(--gutter);--cd-t-cap:.875rem;--cd-track:0;--cd-t-clock:clamp(2.5rem,1.2rem + 4vw,4.5rem);background:transparent}
@C .cd-ebar{display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 1rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin:1.5rem auto 0;padding:.625rem .75rem .625rem 1.25rem;border:0;border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-up-s)}
@C .cd-mono{gap:.5rem}
@C .cd-mono svg{width:1.5rem;height:1.5rem;color:var(--st-action)}
@C .cd-mono span{font:800 1.125rem/1 var(--font);letter-spacing:-.03em;text-transform:none;color:var(--st-ink)}
@C .cd-elinks{margin-left:auto;gap:.375rem}
@C .cd-elinks a{padding:.5rem 1rem;border:1px solid transparent;border-radius:.875rem;font:600 .9375rem/1 var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted);box-shadow:none}
@C .cd-elinks a[aria-current]{border-color:var(--st-edge);color:var(--st-link);font-weight:700;box-shadow:var(--nm-in)}
@C .cd-ebar .btn{min-height:2.5rem;padding:0 1.25rem;font-size:.9375rem}
@C .cd-dots{display:none}
@C .cd-mast.nm-cd{display:flex;flex-direction:column;align-items:flex-start;gap:2.5rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:3.5rem 0 2rem}
@C .nm-cd .nm-copy h1{max-width:12ch}
@C .nm-cd .nm-copy .lede{font-style:normal}
@C .nm-date{margin-top:1.5rem;padding:.5rem 1.25rem;border:1px solid var(--st-edge);border-radius:1rem;background:var(--st-action);color:var(--st-on-action);box-shadow:var(--nm-up-s);font:700 1rem/1.3 var(--font)}
@C .nm-begin{margin-top:1.25rem;color:var(--st-link);font:700 1rem var(--font);letter-spacing:0;text-transform:none}
@C .nm-cd .clk{width:100%;max-width:none;margin:0;padding:1.5rem;border:1px solid var(--st-faint);border-radius:1.75rem;background:var(--st-bg);box-shadow:var(--nm-up)}
@C .nm-cd .when{order:2;margin:1.25rem 0 0;color:var(--st-muted);font:600 .9375rem/1.3 var(--font);font-style:normal;text-align:left}
@C .nm-cd .clock{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:1.5rem;max-width:none;padding:0;border:0}
@C .nm-cd .clock>div{display:flex;flex-direction:column;gap:.5rem;min-width:0;padding:1.5rem 1.25rem 1.25rem;border:1px solid var(--st-faint);border-radius:1.25rem;background:var(--st-bg);box-shadow:var(--nm-in)}
@C .nm-cd .clock>div::before{display:none}
@C .nm-cd .clock b{font-size:var(--cd-t-clock);font-weight:800;letter-spacing:-.05em;line-height:1;color:var(--st-ink)}
@C .nm-cd .clock span{margin:0;font:700 1rem/1 var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@media(max-width:52rem){@C .nm-cd .clock{grid-template-columns:repeat(2,minmax(0,1fr));gap:1.25rem}@C .cd-mast.nm-cd{padding:2rem 0 1rem}}
@C .cd-ch{display:grid;grid-template-columns:minmax(0,2fr) minmax(0,3fr);gap:2rem;width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:1.5rem 0 0;border:0}
@C .cd-side,@C .cd-body{padding:1.75rem;border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-up)}
@C .cd-side{box-shadow:var(--nm-in)}
@C .cd-side .lbl{font:700 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-side h2,@C h1.cd-t{font-size:clamp(1.75rem,1rem + 2vw,2.5rem);line-height:1.05;letter-spacing:-.04em}
@C .cd-side .lede{margin-top:.75rem;color:var(--st-muted);font-size:1.0625rem;font-style:normal}
@C .rows{border-top:0;display:flex;flex-direction:column}
@C .sched .row{padding:.875rem 0;border-bottom:1px solid var(--st-edge)}
@C .sched .row:last-child{border-bottom:0}
@C .sched .t{min-width:3.5rem;font:800 1rem var(--font);letter-spacing:-.02em;color:var(--st-ink)}
@C .sched .rt b{font:800 1.125rem/1.2 var(--font);letter-spacing:-.025em}
@C .sched .rt small{color:var(--st-muted);font-size:.9375rem;font-style:normal}
@C .fld .lbl{font:700 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-ink)}
@C .inp{border:1px solid var(--st-edge);border-radius:1rem;background:var(--st-bg);color:var(--st-muted);box-shadow:var(--nm-in)}
@C .cd-choice{border:1px solid var(--st-edge);border-radius:1.25rem;background:var(--st-bg);box-shadow:var(--nm-up-s)}
@C .cd-choice[aria-pressed=true]{border-color:var(--st-link);border-width:2px;box-shadow:var(--nm-in)}
@C .btn.lg{min-height:3.5rem;padding:0 2rem}
@C .cd-sign{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-top:2rem;padding:2.25rem 1.75rem;align-items:flex-start;border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-in);text-align:left}
@C .cd-sign svg{display:none}
@C .cd-sign b{font:800 clamp(1.75rem,1rem + 2vw,2.5rem)/1.05 var(--font);font-style:normal;letter-spacing:-.04em;color:var(--st-ink)}
@C .cd-sign span,@C .cd-foot{font:600 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@C .cd-foot{width:calc(100% - 2*var(--gutter));max-width:var(--wide);padding:1.25rem 0 3rem}
@media(max-width:52rem){@C .cd-ch{grid-template-columns:minmax(0,1fr)}}
`

const nmContentCSS = `
@A:has(.bp) .tb .brand span,@A:has(.ps) .tb .brand span{font:800 1.125rem/1.1 var(--font);letter-spacing:-.03em;text-transform:none}
@A:has(.bp) .tb .brand i,@A:has(.ps) .tb .brand i{display:grid}
@B .nm-bh,@P .nm-bh{display:flex;flex-direction:column;align-items:flex-start;padding:3rem 0 1rem}
@B .nm-bh .lede,@P .nm-bh .cnt{max-width:32rem;margin-top:1.25rem;color:var(--st-muted);font:500 1.1875rem/1.5 var(--font);letter-spacing:0}
@B .nm-bh .acts-row{margin-top:1.25rem}
@P .pfd{display:flex;flex-wrap:wrap;align-items:center;gap:1.25rem 1.5rem}
@B .copy,@B .thr,@B .fr .ft{font-family:var(--font)}
@B .fr{gap:1.5rem;margin-top:0;padding:1rem;border:1px solid var(--st-faint);border-radius:1.75rem;background:var(--st-bg);box-shadow:var(--nm-up)}
@B .fr .pl{border-radius:1.25rem;box-shadow:var(--nm-in)}
@B .fr .ft{padding:1.25rem}
@B .fr h2{max-width:none;font-size:clamp(1.5rem,1rem + 1.6vw,2.25rem);line-height:1.08;letter-spacing:-.04em}
@B .fr .deck{max-width:26rem;color:var(--st-muted);font-size:1.0625rem}
@B .mr{color:var(--st-muted);font:600 .875rem var(--font);letter-spacing:0;text-transform:none}
@B .cnt2{font:800 .875rem var(--font);letter-spacing:0;color:var(--st-muted)}
@B .idx{margin-top:1rem}
@B .stat{padding:0;border:0;font:600 1rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@B .stat b{color:var(--st-ink);font-weight:800}
@B .tools{margin:0;padding:.375rem;border:1px solid var(--st-edge);border-radius:999px;background:var(--st-bg);box-shadow:var(--nm-in)}
@B .ctl{height:2.25rem;padding:0 1rem;font:700 .9375rem var(--font)}
@B .cards{margin-top:1.5rem;gap:2rem}
@B .story{padding:1rem 1rem 1.5rem;border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-up)}
@B .story .pl,@B .cards .pl{border-radius:1.125rem;box-shadow:var(--nm-in)}
@B .story :is(h2,h3){max-width:none;margin:1.125rem .5rem 0;font:800 1.125rem/1.2 var(--font);letter-spacing:-.03em}
@B .story .mr{margin:.75rem .5rem 0}
@B .story .deck{margin:.5rem .5rem 0;color:var(--st-muted)}
@B .bf{margin-top:2rem;padding:1.25rem 1.75rem;border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-in);color:var(--st-muted)}
@B .bf>span{color:var(--st-ink);font-weight:800}
@B .ah{align-items:flex-start;padding:2rem;border:1px solid var(--st-faint);border-radius:1.75rem;background:var(--st-bg);box-shadow:var(--nm-in);text-align:left}
@B .ah h1{font-size:clamp(2rem,1rem + 3vw,3.5rem);line-height:1.03;letter-spacing:-.045em}
@B .ar>.pl{max-width:none;border-radius:1.75rem;box-shadow:var(--nm-in)}
@B .bdy{gap:2rem}
@B .side{padding:1.5rem;border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-in)}
@B .copy{padding:2rem;border:1px solid var(--st-faint);border-radius:1.75rem;background:var(--st-bg);box-shadow:var(--nm-up)}
@B .copy p{font-size:1.125rem;line-height:1.65}
@B .copy .note{font-style:normal}
@B .toc{border-radius:999px;border-color:var(--st-edge);box-shadow:var(--nm-in)}
@B .thread,@B .thr{padding:1.75rem;border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-in)}
@P .pfh{padding-top:3rem}
@P .work{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:2rem;margin-top:.5rem}
@P .tile{display:flex;flex-direction:column;padding:1rem 1rem 1.5rem;border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-up)}
@P .tile .pl{border-radius:1.125rem;aspect-ratio:4/3;margin-top:0;box-shadow:var(--nm-in)}
@P .tile h2{margin:1.125rem .5rem 0;font:800 1.25rem/1.15 var(--font);letter-spacing:-.03em}
@P .tile p{max-width:none;margin:.375rem .5rem 0;color:var(--st-muted);font-size:1rem}
@P .tile .stamp{margin-top:.5rem;color:var(--st-ink);font-weight:800;font-variant-numeric:tabular-nums}
@media(max-width:40rem){@P .work{grid-template-columns:minmax(0,1fr)}}
@P.cs .hero-plate .pl,@P .pair .pl{border-radius:1.75rem;box-shadow:var(--nm-in)}
@P .facts{padding:1.5rem;border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-in)}
@P .facts>div{border-bottom-color:var(--st-edge)}
@P .pff{margin:2rem 0 0;padding:1.5rem 1.75rem;border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-in);color:var(--st-muted)}
@P .pff .fw,@P .wd{display:none}
@P .pff a,@P .pff .fl span{color:var(--st-muted)}
@P .pff a:hover{color:var(--st-ink)}
@st .ph{padding:1.5rem 0 .5rem;border:0}
@st .ph h1{font-size:clamp(2rem,1rem + 3vw,3.25rem);letter-spacing:-.045em}
@st .gm{gap:2.5rem}
@st .board{gap:1.125rem}
@st .cell{border:1px solid var(--st-edge);border-radius:1.25rem;background:var(--st-bg);box-shadow:var(--nm-up-s)}
@st .cell:hover{box-shadow:.1875rem .1875rem .5rem var(--st-shd),-.1875rem -.1875rem .5rem var(--st-hil)}
@st .cell:active{box-shadow:var(--nm-in)}
@st .cell.lit{border-color:var(--st-action);background:var(--st-action);box-shadow:var(--nm-in)}
@st .gm .ctl{display:flex;flex-direction:column;gap:1.25rem}
@st .hud{border:0;display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:1rem}
@st .hud .row{flex-direction:column;align-items:flex-start;gap:.25rem;padding:1rem 1.125rem;border:1px solid var(--st-faint);border-radius:1.25rem;background:var(--st-bg);box-shadow:var(--nm-in)}
@st .hud .big{font:800 2rem/1 var(--font);letter-spacing:-.05em}
@st .lbl.lbl{color:var(--st-muted)}
@st .ctl .rows:not(.hud){border-top:0}
@st .ctl .rows:not(.hud) .row{padding:.75rem 1.25rem;border:1px solid var(--st-faint);border-radius:1.25rem;background:var(--st-bg);margin-bottom:.75rem;box-shadow:var(--nm-up-s)}
@st .rank{font:800 1rem var(--font);color:var(--st-ink)}
@st .bar{height:1rem;border:1px solid var(--st-edge);border-radius:999px;background:var(--st-bg);box-shadow:var(--nm-in)}
@st .bar i{border-radius:999px;background:var(--st-action)}
@st .gcab{border:1px solid var(--st-faint);border-radius:1.75rem;background:var(--st-bg);box-shadow:var(--nm-up)}
@st .gcard{border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-up-s)}
@st .gbar{border:1px solid var(--st-edge);border-radius:999px;background:var(--st-bg);box-shadow:var(--nm-in)}
@st .gbar i{background:var(--st-action)}
`

const nmToolsCSS = `
@D{--sel:var(--st-faint);--ok-t:var(--st-a2);--warn-t:var(--st-a3);--bad-t:var(--st-link)}
@D .mn{padding:1.5rem var(--gutter) 3rem}
@D .page.ap{max-width:none;gap:1.5rem}
@D .ap .ph{padding:1.5rem 1.75rem;border:1px solid var(--st-faint);border-radius:1.75rem;background:var(--st-bg);box-shadow:var(--nm-in)}
@D .ap .ph h1{font-size:clamp(1.75rem,1rem + 2vw,2.5rem);letter-spacing:-.045em}
@D .ap .compose{padding:.5rem .5rem .5rem 1.5rem;border:1px solid var(--st-edge);border-radius:1.25rem;background:var(--st-bg);box-shadow:var(--nm-in)}
@D .ap .rows{display:flex;flex-direction:column;gap:1.25rem;padding:0;border:0;background:none}
@D .ap .row{flex-direction:row;padding:1.125rem 1.5rem;border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-up-s)}
@D .ap .row::before{display:none}
@D .ap .rows .row:hover{background:var(--st-bg)}
@D .ap .rt b{font:800 1.0625rem/1.25 var(--font);letter-spacing:-.02em}
@D .ap .s-done .rt b{color:var(--st-ink)}
@D .ap .rt small{color:var(--st-muted)}
@D .ap .meta{padding:.125rem .75rem;border:1px solid var(--st-edge);border-radius:999px;background:var(--st-bg);color:var(--st-ink);box-shadow:var(--nm-in)}
@A .meta,@A .s-done .meta,@A .s-bad .meta{color:var(--st-ink)}
@D .ap .mk{border-color:var(--st-edge);background:var(--st-bg);color:var(--st-ink)}
@D .ap .s-done .mk{border-color:var(--st-action);background:var(--st-action);color:var(--st-on-action)}
@D .ap .prog,@D .ap .cal,@D .ap .col,@D .ap .matrix{border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-in)}
@D .ap .cal{padding-block:.75rem;box-shadow:none;border-color:var(--st-edge)}
@D .ap .sum{padding:1.75rem;border:1px solid var(--st-edge);border-radius:1.75rem;background:var(--st-action);color:var(--st-on-action);box-shadow:var(--nm-up)}
@D .ap .sum,@D .ap .sum span{color:var(--st-on-action)}
@D .ap .sum b{font:800 2.25rem/1 var(--font);letter-spacing:-.05em;color:var(--st-on-action)}
@D .ap .sum .bar{background:var(--st-bg);border-color:var(--st-bg)}
@D .ap .sum .bar i{background:var(--st-a2)}
@D .ap .col{padding:.875rem}
@D .ap .col .card{padding:.75rem;border:1px solid var(--st-faint);border-radius:1.125rem;background:var(--st-bg);box-shadow:var(--nm-up-s)}
@D .slot{border:1px solid var(--st-edge);border-radius:1rem;background:var(--st-bg);box-shadow:var(--nm-up-s);color:var(--st-ink)}
@D .slot small,@D .slot .meta{color:var(--st-ink)}
@D .agenda li{padding:1rem 1.25rem;margin-bottom:1.25rem;border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-up-s)}
@D .inp{border:1px solid var(--st-edge);border-radius:1rem;background:var(--st-bg);box-shadow:var(--nm-in)}
@D .pill{border:1px solid var(--st-edge);border-radius:999px}
@D .sw{border:1px solid var(--st-edge);background:var(--st-bg);box-shadow:var(--nm-in)}
@D .sw::after{background:var(--st-muted)}
@D .sw.on{border-color:var(--st-action);background:var(--st-action)}
@D .sw.on::after{background:var(--st-on-action)}
@media(min-width:64rem){
@A[data-nav=side]{grid-template-columns:16.5rem minmax(0,1fr)}
@A[data-nav=side] .tb{width:auto;max-width:none;height:calc(100vh - 3rem);margin:1.5rem 0 1.5rem 1.5rem;padding:1.25rem 1rem;border-radius:1.75rem;flex-direction:column;align-items:stretch;flex-wrap:nowrap}
@A[data-nav=side] .tb nav{margin-left:0;flex-direction:column;gap:.5rem}
@A[data-nav=side] .tb nav a{height:2.75rem;border-radius:1rem}
@A[data-nav=side] .tb nav a.on{color:var(--st-ink);box-shadow:var(--nm-in)}
@A[data-nav=side] .tb nav a.on::after{display:none}
@A[data-nav=side] .mn{min-height:0;padding:1.5rem 1.5rem 3rem}
}
@D .stage{min-height:100vh}
@D .phone{max-width:30rem;background:transparent}
@D .top{height:auto;padding:1rem 1rem .5rem}
@D .tbtn{border:1px solid var(--st-edge);border-radius:50%;background:var(--st-bg);box-shadow:var(--nm-up-s)}
@D .scr{padding:.5rem 1rem 1.5rem}
@D .phone .ph{padding:1.25rem 1.5rem}
@D .phone .ph h1{font-size:2.25rem}
@D .phone .prog.ring,@D .wk li,@D .gc{border:1px solid var(--st-faint);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-up-s)}
@D .rg .tr{stroke:var(--st-faint)}
@D .rg .vl{stroke:var(--st-action)}
@D .dock{background:none}
@D .tabbar{padding:.375rem;border:1px solid var(--st-edge);border-radius:1.5rem;background:var(--st-bg);box-shadow:var(--nm-up-s)}
@D .tabbar a{color:var(--st-muted);font-weight:600}
@D .tabbar a.on{border-radius:1.125rem;color:var(--st-link);font-weight:800;box-shadow:var(--nm-in)}
@D .fab{border:1px solid var(--st-edge);background:var(--st-action);color:var(--st-on-action);box-shadow:var(--nm-up-s)}
@X{--px-page:var(--st-bg);--px-card:var(--st-bg);--px-hov:var(--st-faint);--px-sel:var(--st-faint);--px-line:var(--st-edge);--px-line2:var(--st-edge);--px-chrome:var(--st-bg);--ok-t:var(--st-a2);--warn-t:var(--st-a3);--bad-t:var(--st-link)}
@X .px-card,@X .px-c,@X .px-col{border-radius:1.5rem;box-shadow:var(--nm-up-s)}
@X .px-kpi>div:first-child{background:var(--st-action);color:var(--st-on-action)}
@X .btn,@X .px-btn,@X .px-ib,@X .px-search,@X .px-seg{border-radius:1rem}
@X .px-ph h1{letter-spacing:-.045em}
@X .px-main{padding-inline:var(--gutter)}
`
