package ui

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Bauhaus, drawn after design/mock-references/art-styles.md section 5: a cream sheet on a strict twelve-module grid, the primary triad
// (red, yellow, blue) and black, the three shapes only (circle, triangle, square) at ninety and forty-five degrees, six-pixel black
// rules, lowercase heavy geometric type, flat fills, no gradient and no shadow. The first screen is the poster of the school: the title
// on the left, a composition of the three shapes on the right, a rule under both. The project's colours move the triad by at most eighteen
// degrees toward its own hues, so the page is still its own.

func init() {
	registerStyle(artStyle{
		ID:     "bauhaus",
		Tokens: bhTokens,
		CSS:    bhCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   bhLandingHero,
			"shop":      bhShopHero,
			"countdown": bhCountdownHero,
			"blog":      bhBlogHero,
			"portfolio": bhPortfolioHero,
			"game":      bhGameHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "not the style's: the plain flavour a styled page is forced into draws its own chrome (accordion carets, pager, filter chevrons, nav glyphs) that the lint counts against a house look drawn in another flavour; the style puts no arrow on a button or a link",
			slopTilt:   "the school turns shapes by ninety and forty-five degrees only: the composition's square is turned to a diamond on two of the three layouts, and the shop's, blog's and portfolio's drawings carry rotated shapes in the template's own inline SVG",
		},
	})
}

var bhScopes = map[string]string{
	"a": "@st .app",
	"s": "@st .app.shop[data-flavour]",
	"c": "@st .app.cd[data-look]",
	"b": "@st .app .bp",
	"p": "@st .app .pf",
}

var bhScopeRe = regexp.MustCompile(`@([ascbp])([ {,.:\[])`)

func bhCSS(c *mockCtx) string {
	css := bhBaseCSS + bhLandingCSS + bhShopCSS + bhCountdownCSS + bhBlogCSS + bhPortfolioCSS + bhGameCSS
	return bhScopeRe.ReplaceAllStringFunc(css, func(m string) string { return bhScopes[m[1:2]] + m[2:] })
}

// ---------- tokens ----------

// bhHueGap is the distance between two hues on the colour wheel, 0 to 180 degrees.
func bhHueGap(a, b float64) float64 {
	d := math.Mod(math.Abs(a-b), 360)
	return min(d, 360-d)
}

// bhHueNear is the hue (degrees) of the project's own colours that lies within eighteen degrees of a triad hue, else the triad hue itself.
func bhHueNear(canon float64, own []float64) float64 {
	best, gap := canon, 19.0
	for _, h := range own {
		d := math.Mod(h-canon+540, 360) - 180
		if math.Abs(d) < gap {
			best, gap = math.Mod(canon+d+360, 360), math.Abs(d)
		}
	}
	return best
}

// bhTokens is the school's sheet: the project's background pulled toward cream, ink from its text, and a triad whose members start at
// the school's red, yellow and blue and move at most eighteen degrees toward the project's own hues. Red carries white at 4.5:1 and blue
// carries white at 7:1, yellow carries ink at 9:1; blue (the action) and red also hold as text on the sheet and the panel.
func bhTokens(th rolecontext.MockTheme) styleTokens {
	cream := "#f2eadb"
	bg := mix(th.Background, cream, .6)
	surface := mix(bg, "#ffffff", .6)
	ink := holdOn(mix(th.Text, "#171717", .65), 12, bg, surface)
	muted := holdOn(mix(ink, bg, .28), styleTextRatio, bg, surface)
	var own []float64
	for _, hex := range []string{th.Primary, th.Secondary, th.Accent} {
		if h, s, _ := hslOf(hex); s >= .25 {
			own = append(own, h*360)
		}
	}
	hsl := func(h, s, l float64) string { return hexOfHSL(math.Mod(h+360, 360)/360, s, l) }
	hr, hy, hb := bhHueNear(5, own), bhHueNear(46, own), bhHueNear(218, own)
	red := hsl(hr, .72, .52)
	for l := .52; l > .2 && rolecontext.Contrast(red, "#ffffff") < 4.6; l -= .01 {
		red = hsl(hr, .72, l)
	}
	blue := hsl(hb, .68, .4)
	for l := .4; l > .15 && rolecontext.Contrast(blue, "#ffffff") < 7; l -= .01 {
		blue = hsl(hb, .68, l)
	}
	yellow := hsl(hy, .88, .58)
	for l := .58; l < .9 && rolecontext.Contrast(yellow, ink) < 9; l += .01 {
		yellow = hsl(hy, .88, l)
	}
	t := styleTokens{Bg: bg, Surface: surface, Ink: ink, Muted: muted, Line: ink, Action: blue, A1: red, A2: blue, A3: yellow}
	t = t.finish()
	t.OnAction, t.OnA1, t.OnA2, t.OnA3 = "#ffffff", "#ffffff", "#ffffff", ink
	t.Link = holdOn(blue, 7, bg, surface)
	// red as small text is the red pulled until it holds 4.5:1 on the sheet and the panel
	t.Extra = map[string]string{"redtext": holdOn(red, styleTextRatio, bg, surface)}
	return t
}

// ---------- the title ----------

// bhLines breaks a title into at most three lines of near-equal length in letters (the narrowest width that holds it).
func bhLines(headline string) []string {
	w := strings.Fields(headline)
	k := len(w)
	switch {
	case k <= 3:
		return w
	default:
		k = 3
	}
	pack := func(width int) []string {
		var lines []string
		cur := ""
		for _, x := range w {
			if cur != "" && len([]rune(cur))+1+len([]rune(x)) > width {
				lines = append(lines, cur)
				cur = ""
			}
			if cur != "" {
				cur += " "
			}
			cur += x
		}
		return append(lines, cur)
	}
	for width := 1; ; width++ {
		if lines := pack(width); len(lines) <= k {
			return lines
		}
	}
}

// bhTitle is the h1: each line a block, the last in red. The longest line's length in letters sizes the type to its column.
func bhTitle(headline string) string {
	lines := bhLines(headline)
	longest := 1
	var b strings.Builder
	for i, l := range lines {
		longest = max(longest, len([]rune(l)))
		cls := "bh-ln"
		if i == len(lines)-1 && len(lines) > 1 {
			cls += " bh-rd"
		}
		fmt.Fprintf(&b, `<span class="%s">%s</span>`, cls, esc(l))
	}
	return fmt.Sprintf(`<h1 class="display bh-h1" style="--bh-n:%d">%s</h1>`, longest, b.String())
}

// bhNote is the quiet line above the title: the eyebrow, or the screen's name, with a small black circle.
func bhNote(c *mockCtx) string {
	t := strings.TrimSpace(c.scr.Eyebrow)
	if t == "" {
		t = strings.TrimSpace(c.scr.Name)
	}
	if t == "" {
		return ""
	}
	return `<p class="bh-note"><b aria-hidden="true"></b>` + esc(t) + `</p>`
}

// bhArt is the composition of the three shapes. Which of the three arrangements it is follows the project's name.
func bhArt(c *mockCtx) string {
	v := seedPick(brandSeed(c.spec.Brand), "bauhaus-art", 3)
	return fmt.Sprintf(`<div class="bh-art bh-v%d" aria-hidden="true"><i class="bh-c"></i><i class="bh-t"></i><i class="bh-s"></i><i class="bh-r"></i><i class="bh-o"></i></div>`, v)
}

func bhLandingHero(c *mockCtx) string {
	s := c.scr
	return `<header class="bh-hero" data-k="hero"><div class="bh-copy">` + bhNote(c) + bhTitle(s.Headline) + pText(s.Tagline, "lede") + c.ctaButton("lg") + `</div>` + bhArt(c) + `</header>`
}

func bhShopHero(c *mockCtx) string {
	s := c.scr
	link := ""
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			link = c.screenLink("bh-go", cart, esc(s.Cta))
		} else {
			link = `<span class="bh-go">` + esc(s.Cta) + `</span>`
		}
	}
	return `<header class="sp bh-hero" data-k="header"><div class="bh-copy">` + bhNote(c) + bhTitle(s.Headline) + pText(s.Tagline, "sub") + link + `</div>` + bhArt(c) + `</header>`
}

// bhCountdownHero is the countdown's opening: the title and the date on the left, the shapes on the right, then the clock as four flat
// modules. The clock is the template's own (cdClock), so the script that ticks it finds the same data-target and data-u hooks.
func bhCountdownHero(c *mockCtx) string {
	s := c.scr
	t := c.countdownTarget()
	var b strings.Builder
	b.WriteString(`<header class="cd-mast bh-hero bh-cdhero" data-k="hero"><div class="bh-copy">` + bhNote(c) + bhTitle(s.Headline))
	b.WriteString(`<p class="cd-date"><span>` + esc(t.Format("2 January 2006")) + `</span>`)
	where := place(s.Tagline)
	if where {
		b.WriteString(`<em>` + esc(s.Tagline) + `</em>`)
	}
	b.WriteString(`</p>`)
	if s.Tagline != "" && !where {
		b.WriteString(pText(s.Tagline, "lede"))
	}
	b.WriteString(`</div>` + bhArt(c) + `<div class="bh-clock">` + c.cdClock(c.cdLook(), t))
	if len(s.Items) > 0 {
		b.WriteString(`<a class="cd-begin" href="#schedule">Begin</a>`)
	}
	b.WriteString(`</div></header>`)
	return b.String()
}

func bhBlogHero(c *mockCtx) string {
	s := c.scr
	cta := ""
	if len(s.Items) < 3 && s.Cta != "" {
		cta = `<div class="acts-row"><button type="button" class="btn ghost chip">` + esc(s.Cta) + `</button></div>`
	}
	return `<header class="bh bh-hero" data-k="header"><div class="bh-copy">` + bhNote(c) + bhTitle(s.Headline) + pText(s.Tagline, "lede") + cta + `</div>` + bhArt(c) + `</header>`
}

func bhPortfolioHero(c *mockCtx) string {
	s := c.scr
	return `<header class="pfh bh-hero" data-k="header"><div class="bh-copy">` + bhNote(c) + bhTitle(s.Headline) + pText(s.Tagline, "cnt") + ghostIf(s.Cta) + `</div>` + bhArt(c) + `</header>`
}

func bhGameHero(c *mockCtx) string {
	s := c.scr
	return `<header class="ph bh-hero bh-small" data-k="header"><div class="bh-copy">` + bhNote(c) + bhTitle(s.Headline) + pText(s.Tagline, "sub") + `</div></header>`
}

// ---------- the skin ----------

const bhBaseCSS = `
@st{--wide:76rem;--bh-disp:"Futura","Century Gothic","Avenir Next","Trebuchet MS",system-ui,sans-serif;--bh-rule:6px;--r:0px;--r-sm:0px;--on-p:#fff;--field:var(--st-surface);--glass:transparent;color-scheme:light;background:var(--st-bg)}
@a{background:transparent}
@a a:focus-visible,@a button:focus-visible,@a summary:focus-visible{outline:4px solid var(--st-ink);outline-offset:3px;border-radius:0}
@a h1,@a h2,@a h3{font-family:var(--bh-disp);font-weight:800;text-transform:lowercase;letter-spacing:-.02em;color:var(--st-ink)}
@a .btn{min-height:3.5rem;height:auto;padding:0 2.25rem;border:0;border-radius:999px;background:var(--st-action);color:var(--st-on-action);box-shadow:none;font:800 1.125rem/1.1 var(--bh-disp);letter-spacing:-.01em;text-transform:lowercase;white-space:normal;text-align:center;transition:background .12s,color .12s}
@a .btn:hover{filter:none;background:var(--st-a3);color:var(--st-on-a3)}
@a .btn.ghost{min-height:2.75rem;padding:0 1.5rem;background:transparent;color:var(--st-ink);box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink);font-size:1rem}
@a .btn.ghost:hover{background:var(--st-a3);color:var(--st-on-a3)}
@a .link{color:var(--st-link);font-weight:800;text-decoration:underline;text-decoration-thickness:var(--bh-rule);text-underline-offset:4px}
@a .lede,@a .sub{color:var(--st-ink);font-weight:500}
@a .eyb,@a .lbl{color:var(--st-muted);font-weight:800}
@a .price{font-family:var(--bh-disp);font-weight:800;font-variant-numeric:tabular-nums}
@a .tb{position:static;display:flex;flex-wrap:wrap;align-items:center;height:auto;min-height:0;padding:1rem max(var(--gutter),calc(50% - 38rem));overflow:visible;mask:none;animation:none;background:transparent;border-bottom:var(--bh-rule) solid var(--st-ink);gap:.5rem 2rem}
@a .tb nav{display:flex;flex:0 1 auto;flex-wrap:wrap;gap:.25rem 1.5rem;align-items:center;min-width:0}
@a .tb nav a{display:inline-flex;align-items:center;height:auto;padding:.25rem 0;border-radius:0;background:transparent;color:var(--st-ink);font:800 1rem/1.2 var(--bh-disp);letter-spacing:-.01em;text-transform:lowercase;white-space:normal;text-align:center}
@a .tb nav a:hover{box-shadow:0 4px 0 var(--st-a3)}
@a .tb nav a.on{box-shadow:0 var(--bh-rule) 0 var(--st-a1)}
@a .tb nav a.on::after{display:none}
@a .brand{max-width:100%;min-width:0;gap:.625rem;color:var(--st-ink);font:800 1.375rem/1 var(--bh-disp);letter-spacing:-.02em;text-transform:lowercase}
@a .brand i{display:grid;place-items:center;width:2rem;height:2rem;border-radius:50%;background:var(--st-a3);color:var(--st-on-a3);font:800 1.125rem/1 var(--bh-disp);font-style:normal;text-transform:lowercase}
@a .brand span,@a .tb .brand span{white-space:normal;font:inherit;letter-spacing:inherit;text-transform:lowercase;overflow-wrap:break-word}
@a .tb .tbr .link,@a .tb .lp-next{color:var(--st-ink);text-decoration:none;padding:.375rem 1rem;border-radius:999px;box-shadow:inset 0 0 0 4px var(--st-ink);font:800 .9375rem/1.2 var(--bh-disp);text-transform:lowercase}

/* the poster: title left, the three shapes right, a rule under both */
@a .bh-hero{display:grid;grid-template-columns:minmax(0,7fr) minmax(0,5fr);align-items:center;gap:3rem;padding:3rem 0;border-bottom:var(--bh-rule) solid var(--st-ink)}
@a .bh-copy{container-type:inline-size;display:flex;flex-direction:column;align-items:flex-start;min-width:0}
@a .bh-note{display:flex;align-items:center;gap:.625rem;margin:0 0 1.5rem;color:var(--st-ink);font:800 1rem/1.3 var(--bh-disp);text-transform:lowercase}
@a .bh-note b{flex:none;width:1rem;height:1rem;border-radius:50%;background:var(--st-a1)}
@a .bh-h1{display:flex;flex-direction:column;width:100%;max-width:none;margin:0;font:800 clamp(2.25rem,calc(100cqi / (var(--bh-n) * .62)),7rem)/1 var(--bh-disp);letter-spacing:-.03em;text-transform:lowercase;overflow-wrap:anywhere}
@a .bh-ln{display:block;max-width:100%;overflow-wrap:anywhere}
@a .bh-rd{color:var(--st-a1)}
@a .bh-copy .lede,@a .bh-copy .sub,@a .bh-copy .cnt{max-width:30rem;margin:1.5rem 0 0;font-size:1.25rem;line-height:1.45}
@a .bh-copy .btn,@a .bh-go{margin-top:2rem}
@a .bh-copy .acts-row{margin-top:2rem}
@a .bh-go{display:inline-flex;align-items:center;justify-content:center;min-height:3.5rem;padding:0 2.25rem;border-radius:999px;background:var(--st-action);color:var(--st-on-action);font:800 1.125rem/1.1 var(--bh-disp);text-decoration:none;text-transform:lowercase;transition:background .12s,color .12s}
@a a.bh-go:hover{background:var(--st-a3);color:var(--st-on-a3)}
@a .bh-art{position:relative;width:100%;max-width:30rem;aspect-ratio:1/1;margin-inline:auto}
@a .bh-art i{position:absolute;display:block}
@a .bh-v0 .bh-c{left:0;top:0;width:66%;height:66%;border-radius:50%;background:var(--st-a3)}
@a .bh-v0 .bh-s{right:0;bottom:0;width:42%;height:42%;background:var(--st-a2)}
@a .bh-v0 .bh-t{left:10%;bottom:0;width:48%;height:42%;background:var(--st-a1);clip-path:polygon(50% 0,100% 100%,0 100%)}
@a .bh-v0 .bh-r{left:0;right:0;top:58%;height:var(--bh-rule);background:var(--st-ink)}
@a .bh-v0 .bh-o{right:8%;top:10%;width:26%;height:26%;border-radius:50%;box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink)}
@a .bh-v1 .bh-c{right:0;top:0;width:60%;height:60%;border-radius:50%;background:var(--st-a1)}
@a .bh-v1 .bh-s{left:9%;top:16%;width:36%;height:36%;background:var(--st-a3);transform:rotate(45deg)}
@a .bh-v1 .bh-t{left:12%;bottom:0;width:52%;height:46%;background:var(--st-a2);clip-path:polygon(50% 0,100% 100%,0 100%)}
@a .bh-v1 .bh-r{left:50%;top:0;bottom:0;width:var(--bh-rule);background:var(--st-ink)}
@a .bh-v1 .bh-o{right:6%;bottom:6%;width:34%;height:34%;border-radius:50%;box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink)}
@a .bh-v2 .bh-c{left:0;bottom:0;width:62%;height:62%;border-radius:50%;background:var(--st-a2)}
@a .bh-v2 .bh-t{right:0;top:0;width:50%;height:44%;background:var(--st-a3);clip-path:polygon(50% 0,100% 100%,0 100%)}
@a .bh-v2 .bh-s{left:4%;top:4%;width:38%;height:38%;background:var(--st-a1)}
@a .bh-v2 .bh-r{left:0;right:0;bottom:30%;height:var(--bh-rule);background:var(--st-ink)}
@a .bh-v2 .bh-o{right:10%;bottom:6%;width:28%;height:28%;transform:rotate(45deg);box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink)}
@media(max-width:52rem){@st .app .bh-hero{grid-template-columns:minmax(0,1fr);gap:2rem;padding:2rem 0}@st .app .bh-art{max-width:15rem;margin-inline:0}}
`

const bhLandingCSS = `
@a .lp-tb{justify-content:space-between}
@a .lp-tb nav{margin-inline:auto 0}
@a .lp-tb .tbr{display:block}
@media(max-width:40rem){@st .app .lp-tb nav{display:none}@st .app .lp-tb .tbr{margin-left:auto}@st .app .tb .brand,@st .app .tb .brand span{font-size:1.125rem}@st .app .tb .tbr .link,@st .app .tb .lp-next{padding:.25rem .75rem;font-size:.875rem}}
@a .lp-mn{padding-top:0}
@a .lp>*+*{margin-top:0}
@a .lp>.bh-hero+*{margin-top:3.5rem}
@a .points,@a .plans{gap:3rem 1.5rem}
@a .pt:nth-child(n){position:relative;display:flex;flex-direction:column;gap:.75rem;min-height:0;padding:1.5rem 0 0;border:0;border-top:var(--bh-rule) solid var(--st-ink);border-radius:0;background:transparent;box-shadow:none;cursor:default}
@a .pt .idx{order:-1;display:grid;place-items:center;width:4.5rem;height:4.5rem;margin-bottom:.5rem;background:var(--st-a3);color:var(--st-on-a3);font:800 1.5rem/1 var(--bh-disp);letter-spacing:0}
@a .pt:nth-child(4n+1) .idx{border-radius:50%}
@a .pt:nth-child(4n+2) .idx{background:var(--st-a2);color:var(--st-on-a2)}
@a .pt:nth-child(4n+3) .idx{background:var(--st-a1);color:var(--st-on-a1);clip-path:polygon(50% 0,100% 100%,0 100%);place-items:end center;padding-bottom:.4rem}
@a .pt:nth-child(4n+4) .idx{border-radius:50%;background:var(--st-ink);color:var(--st-bg)}
@a .pt h3{color:var(--st-ink);font:800 1.5rem/1.05 var(--bh-disp);letter-spacing:-.02em}
@a .pt p{margin:0;color:var(--st-muted);font-size:1rem}
@a .plan{display:flex;flex-direction:column;align-items:flex-start;gap:.75rem;min-height:0;padding:1.75rem;border:0;border-radius:0;background:var(--st-surface);color:var(--st-ink);box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink);cursor:default}
@a .plan:nth-child(n){background:var(--st-surface)}
@a .plan:nth-child(2){background:var(--st-a3);color:var(--st-on-a3)}
@a .plan:nth-child(3){background:var(--st-a2);color:var(--st-on-a2)}
@a .plan h3{color:inherit;font:800 1.75rem/1 var(--bh-disp)}
@a .plan .price{font-size:4rem;line-height:.95;letter-spacing:-.04em;color:inherit}
@a .plan .per{display:inline;color:inherit;font:700 1rem var(--font)}
@a .plan p{margin:0;color:inherit}
@a .plan .btn.ghost{margin-top:.75rem;color:inherit;box-shadow:inset 0 0 0 var(--bh-rule) currentColor}
@a .plan .btn.ghost:hover{background:var(--st-ink);color:var(--st-bg);box-shadow:none}
@a .lp-head{padding:3rem 0 1.5rem;border-bottom:var(--bh-rule) solid var(--st-ink)}
@a .lp-head h1{font:800 clamp(2.5rem,6vw,5.5rem)/1 var(--bh-disp);letter-spacing:-.03em;text-wrap:balance}
@a .lp-head .lede{font-size:1.25rem}
@a .lp-fw{margin-top:3.5rem}
@a .lp-end{display:grid;grid-template-columns:minmax(0,7fr) minmax(0,5fr);gap:1.5rem}
@a .lp-el,@a .lp-er{display:flex;flex-direction:column;gap:1.5rem}
@a .lp-big{flex:1;padding:2.5rem;border-radius:0;background:var(--st-a2);color:var(--st-on-a2)}
@a .lp-big h2{max-width:12em;color:var(--st-on-a2);font:800 clamp(2rem,4.6vw,4rem)/1 var(--bh-disp);letter-spacing:-.03em}
@a .lp-cta{display:flex;align-items:center;padding:0;border:0;background:none;color:var(--st-ink)}
@a .lp-cta .lpb{min-height:3.5rem;padding:0 2.25rem;border-radius:999px;background:var(--st-a1);color:var(--st-on-a1);font:800 1.125rem/1.1 var(--bh-disp);text-transform:lowercase}
@a .lp-cta .lpb::after,@a .lp-cta .ic{display:none}
@a .lp-art{flex:1;min-height:9rem;overflow:hidden;border-radius:0;background:var(--st-a3)}
@a .lp-art svg{display:none}
@a .lp-links{display:flex;flex-direction:column;align-items:flex-start;gap:1rem;padding:1.5rem;border-radius:0;border-top:var(--bh-rule) solid var(--st-ink);background:transparent}
@a .lp-foot nav{display:flex;flex-wrap:wrap;gap:.25rem 1.5rem}
@a .lp-foot nav a{color:var(--st-ink);font:800 1rem/1.2 var(--bh-disp);text-transform:lowercase}
@a .lp-foot nav a.on{box-shadow:0 var(--bh-rule) 0 var(--st-a1)}
@a .lp-fine{color:var(--st-muted)}
@container (max-width:56rem){@st .app .lp-end{grid-template-columns:minmax(0,1fr)}}
`

const bhShopCSS = `
@s .ann{min-height:0;padding:.5rem var(--gutter);background:var(--st-ink);color:var(--st-bg)}
@s .ann p{color:var(--st-bg);font:800 .9375rem/1.2 var(--bh-disp);text-transform:lowercase}
@s .sh{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 1.5rem;width:calc(100% - 2 * var(--gutter));max-width:76rem;min-height:0;padding:1.25rem 0;border:0;border-bottom:var(--bh-rule) solid var(--st-ink);background:transparent}
@s .wm{justify-self:auto;color:var(--st-ink);font:800 1.5rem/1 var(--bh-disp);letter-spacing:-.02em;text-align:left;text-transform:lowercase}
@s .sh nav{display:flex;flex:1;flex-wrap:wrap;gap:.25rem 1.5rem;justify-content:flex-end;max-width:none;padding:0;overflow:visible;mask:none;animation:none}
@s .sh nav a{padding:.25rem 0;color:var(--st-ink);font:800 1rem/1.2 var(--bh-disp);text-decoration:none;text-transform:lowercase}
@s .sh nav a:hover{box-shadow:0 4px 0 var(--st-a3)}
@s .sh nav a[aria-current]{box-shadow:0 var(--bh-rule) 0 var(--st-a1)}
@s .sh .srch{display:none}
@s .tools{margin-left:0}
@s .cartl{gap:.5rem;color:var(--st-ink)}
@s .bag{width:auto;height:auto;display:inline-flex;gap:.375rem;align-items:center}
@s .bag b{position:static;min-width:1.5rem;height:1.5rem;border-radius:50%;background:var(--st-a1);color:var(--st-on-a1);font-weight:800}
@s .sx{width:calc(100% - 2 * var(--gutter));max-width:76rem}
@s .bh-hero{padding:2.5rem 0}
@s .tbar{min-height:0;margin:2rem 0 1.5rem;gap:.75rem 1.25rem}
@s .tbar .tf{padding:.375rem 1rem;border:0;border-radius:999px;background:transparent;box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink);color:var(--st-ink);font:800 .9375rem/1.2 var(--bh-disp);text-transform:lowercase}
@s .tbar .lb,@s .tbar .cnt{color:var(--st-ink);font:800 .9375rem/1.2 var(--bh-disp);text-transform:lowercase}
@s .shelf{gap:3rem 1.5rem}
@s .product{display:flex;flex-direction:column;gap:0;grid-row:auto;padding:0 0 1.25rem;overflow:hidden;border:0;border-top:var(--bh-rule) solid var(--st-ink);border-radius:0;background:transparent;box-shadow:none;cursor:default}
@s .product>.plate{position:relative;margin:1rem 0 0;aspect-ratio:4/3;overflow:hidden;border-radius:0;background:var(--st-a3)}
@s .product:nth-child(4n+2)>.plate{background:var(--st-a2)}
@s .product:nth-child(4n+3)>.plate{background:var(--st-a1)}
@s .product:nth-child(4n+4)>.plate{background:var(--st-surface);box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink)}
@s .product>.plate svg{display:none}
@s .product>.plate::before{content:"";position:absolute;left:50%;top:50%;width:46%;aspect-ratio:1;translate:-50% -50%;border-radius:50%;background:var(--st-a2)}
@s .product:nth-child(4n+2)>.plate::before{border-radius:0;background:var(--st-a3);clip-path:polygon(50% 0,100% 100%,0 100%)}
@s .product:nth-child(4n+3)>.plate::before{border-radius:0;background:var(--st-surface)}
@s .product:nth-child(4n+4)>.plate::before{background:var(--st-a1)}
@s .product>*{align-self:stretch}
@s .product>h3{margin:1rem 0 0;color:var(--st-ink);font:800 1.5rem/1.05 var(--bh-disp);letter-spacing:-.02em}
@s .product>.t{margin:.5rem 0 0;color:var(--st-muted);font-size:1rem}
@s .product>.cost{margin:.75rem 0 0;color:var(--st-ink)}
@s .product .price{font-size:2rem;line-height:1;letter-spacing:-.03em;color:var(--st-ink)}
@s .cost .per{color:var(--st-muted);font-size:.875rem;font-weight:700}
@s .cost .was{color:var(--st-muted)}
@s .product>footer{margin:auto 0 0;padding-top:.75rem}
@s .product>footer .btn{width:100%;min-height:2.75rem;font-size:1rem}
@s .badge{top:.75rem;left:.75rem;bottom:auto;padding:.25rem .875rem;border-radius:999px;background:var(--st-ink);color:var(--st-bg);font:800 .875rem/1.2 var(--bh-disp);text-transform:lowercase;box-shadow:none}
@s .sf{width:100%;max-width:none;margin:5rem 0 0;padding:0 var(--gutter) 1.25rem;border-top:var(--bh-rule) solid var(--st-ink);background:var(--st-a3);color:var(--st-on-a3)}
@s .fg{max-width:76rem;padding:2.5rem 0;border:0}
@s .fh{color:var(--st-on-a3);font:800 1.25rem/1.1 var(--bh-disp);text-transform:lowercase}
@s .fc,@s .fs,@s .fsub,@s .fc a{color:var(--st-on-a3);font-weight:700}
@s .fs{max-width:76rem;border-top:var(--bh-rule) solid var(--st-ink)}
@s .nlf{border:0;border-radius:999px;background:var(--st-surface);color:var(--st-ink);box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink)}
@s .nlf .em{color:var(--st-muted)}
@s .pdx{max-width:none;padding-top:2rem;gap:2.5rem}
@s .gal .plate.pa{position:relative;overflow:hidden;border-radius:0;background:var(--st-a3)}
@s .gal .plate.pa:nth-child(4n+2){background:var(--st-a2)}
@s .gal .plate.pa:nth-child(4n+3){background:var(--st-a1)}
@s .gal .plate.pa:nth-child(4n+4){background:var(--st-surface);box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink)}
@s .gal .plate.pa svg{display:none}
@s .gal .plate.pa::before{content:"";position:absolute;left:50%;top:50%;width:46%;aspect-ratio:1;translate:-50% -50%;border-radius:50%;background:var(--st-a2)}
@s .gal .plate.pa:nth-child(4n+2)::before{border-radius:0;background:var(--st-a3);clip-path:polygon(50% 0,100% 100%,0 100%)}
@s .gal .plate.pa:nth-child(4n+3)::before{border-radius:0;background:var(--st-surface)}
@s .gal .plate.pa:nth-child(4n+4)::before{background:var(--st-a1)}
@s .info h1{color:var(--st-ink);font:800 clamp(2.5rem,5.4vw,4.5rem)/1 var(--bh-disp);letter-spacing:-.03em}
@s .info .eyb{display:inline-block;align-self:flex-start;padding:.25rem .875rem;border-radius:999px;background:var(--st-a3);color:var(--st-on-a3);font:800 .9375rem/1.2 var(--bh-disp);letter-spacing:0;text-transform:lowercase}
@s .info .cost,@s .pdx .cost{color:var(--st-ink)}
@s .pdx .cost .price,@s .price.big{font-size:3.25rem;line-height:1;color:var(--st-ink)}
@s .opt .lbl,@s .ql{color:var(--st-ink);font:800 1rem/1.2 var(--bh-disp);text-transform:lowercase}
@s .pill span{min-height:2.75rem;padding:0 1.25rem;border:0;border-radius:999px;background:transparent;box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink);color:var(--st-ink);font:800 1rem/1 var(--bh-disp);text-transform:lowercase}
@s .pill:has(input:checked) span{background:var(--st-a3);color:var(--st-on-a3)}
@s .pill:has(input:focus-visible) span{outline:4px solid var(--st-ink);outline-offset:3px}
@s .qty{border:0;border-radius:999px;background:transparent;box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink);color:var(--st-ink);font-weight:800;min-height:3.5rem}
@s .buyrow{gap:1rem}
@s .buyrow .btn{min-height:3.5rem}
@s .accs{border-top:0;display:flex;flex-direction:column;gap:.5rem}
@s .acc{border:0;border-top:var(--bh-rule) solid var(--st-ink);border-radius:0;background:transparent}
@s .acc summary{padding:.875rem 0;color:var(--st-ink);font:800 1.125rem/1.2 var(--bh-disp);text-transform:lowercase}
@s .acc p{padding:0 0 1rem;color:var(--st-ink)}
@s .rel{max-width:76rem}
@s .rel h2{margin-bottom:1.5rem;font:800 clamp(2rem,4.6vw,3.75rem)/1 var(--bh-disp)}
@s .rcs{gap:1.5rem}
@s .rc{padding-bottom:1rem;overflow:hidden;border:0;border-top:var(--bh-rule) solid var(--st-ink);border-radius:0;background:transparent}
@s .rc .plate{border-radius:0;background:var(--st-a3)}
@s .rc:nth-child(4n+2) .plate{background:var(--st-a2)}
@s .rc:nth-child(4n+3) .plate{background:var(--st-a1)}
@s .rc h3,@s .rc .cost{margin-inline:0;color:var(--st-ink)}
@s .rc h3{margin-top:.75rem;font:800 1.125rem/1.05 var(--bh-disp)}
@s .cartpg .sp{padding:2rem 0 1.5rem}
@s .th{border-bottom:var(--bh-rule) solid var(--st-ink);color:var(--st-ink);font:800 .9375rem/1.2 var(--bh-disp);text-transform:lowercase}
@s .lines{display:flex;flex-direction:column;gap:1rem;margin-top:0}
@s .line{padding:1rem 0;border:0;border-bottom:var(--bh-rule) solid var(--st-ink);border-radius:0;background:transparent}
@s .line .plate{border-radius:0;background:var(--st-a3)}
@s .line:nth-child(4n+2) .plate{background:var(--st-a2)}
@s .line:nth-child(4n+3) .plate{background:var(--st-a1)}
@s .line .rt b{color:var(--st-ink);font:800 1.25rem/1.05 var(--bh-disp);text-transform:lowercase}
@s .line .lu,@s .line .lu .price,@s .line .rt small{color:var(--st-muted)}
@s .lq{min-height:2.75rem;border:0;border-radius:999px;background:transparent;box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink);color:var(--st-ink);font-weight:800}
@s .rm{border:0;border-radius:50%;background:var(--st-ink);color:var(--st-bg)}
@s .sumpanel{position:static;width:min(100%,24rem);justify-self:end;align-self:end;gap:1rem;padding:1.5rem;border:0;border-radius:0;background:var(--st-a3);color:var(--st-on-a3);text-align:left}
@s .sumtot{justify-content:space-between}
@s .sumtot span,@s .sumtot b{color:var(--st-on-a3);font:800 1.75rem/1 var(--bh-disp);text-transform:lowercase}
@s .note{color:var(--st-on-a3);font-weight:700;font-size:.875rem}
@s .sumpanel .btn{width:100%;background:var(--st-action);color:var(--st-on-action);min-height:3.5rem}
@media(max-width:40rem){@st .app.shop[data-flavour] .sh .bg{display:none}@st .app.shop[data-flavour] .sh nav{display:none}@st .app.shop[data-flavour] .product>h3{font-size:1.125rem}@st .app.shop[data-flavour] .product>footer .btn{padding:0 .5rem;font-size:.9375rem}@st .app.shop[data-flavour] .product .price{font-size:1.5rem}}
`

const bhCountdownCSS = `
@c{--cd-pad:var(--gutter);background:transparent}
@c .cd-ebar{position:static;display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.5rem 1.5rem;width:100%;max-width:none;margin:0;padding:1rem max(var(--gutter),calc(50% - 38rem));border:0;border-bottom:var(--bh-rule) solid var(--st-ink);background:transparent;color:var(--st-ink)}
@c .cd-mono{display:flex;align-items:center;gap:.5rem;color:var(--st-ink)}
@c .cd-mono svg{display:none}
@c .cd-mono span{color:var(--st-ink);font:800 1.375rem/1 var(--bh-disp);letter-spacing:-.02em;text-transform:lowercase}
@c .cd-elinks{display:flex;flex-wrap:wrap;gap:.25rem 1.5rem;margin-left:auto}
@c .cd-elinks a{color:var(--st-ink);font:800 1rem/1.2 var(--bh-disp);letter-spacing:-.01em;text-transform:lowercase}
@c .cd-elinks a.on,@c .cd-elinks a[aria-current]{box-shadow:0 var(--bh-rule) 0 var(--st-a1)}
@c .cd-ebar .btn{min-height:2.75rem;padding:0 1.5rem;font-size:1rem}
@c .cd-dots{display:none}
@c .cd-mast.bh-hero{width:calc(100% - 2 * var(--gutter));max-width:76rem;margin-inline:auto;padding:3rem 0;grid-template-rows:auto auto}
@c .cd-date{display:flex;flex-wrap:wrap;gap:.25rem 1rem;margin-top:1.5rem;color:var(--st-ink);font:800 1.25rem/1.3 var(--bh-disp);text-transform:lowercase}
@c .cd-date em{font-style:normal;color:var(--st-redtext)}
@c .cd-mast .lede{margin-top:1rem;max-width:30rem;font-size:1.25rem;font-style:normal;color:var(--st-ink)}
@c .bh-clock{grid-column:1/-1;margin-top:1rem}
@c .clk{width:100%}
@c .clock{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:0;max-width:none;padding:0;border:0}
@c .clock>div{display:flex;flex-direction:column;align-items:flex-start;justify-content:space-between;gap:.75rem;min-width:0;min-height:11rem;padding:1.25rem 1.5rem;background:var(--st-a3);color:var(--st-on-a3)}
@c .clock>div::before{display:none}
@c .clock>div:nth-child(2){background:var(--st-a2);color:var(--st-on-a2)}
@c .clock>div:nth-child(3){background:var(--st-a1);color:var(--st-on-a1)}
@c .clock>div:nth-child(4){background:var(--st-surface);color:var(--st-ink);box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink)}
@c .clock b{color:inherit;font:800 clamp(3rem,8vw,7rem)/.9 var(--bh-disp);letter-spacing:-.05em;font-variant-numeric:tabular-nums}
@c .clock span{margin:0;color:inherit;font:800 1rem/1 var(--bh-disp);letter-spacing:0;text-transform:lowercase}
@c .when{color:var(--st-muted);font:700 .9375rem/1.3 var(--font);font-style:normal}
@c .cd-begin{display:inline-block;margin-top:1.5rem;color:var(--st-link);font:800 1rem/1 var(--bh-disp);text-transform:lowercase;text-decoration:underline;text-decoration-thickness:var(--bh-rule);text-underline-offset:5px}
@c .cd-ch{display:grid;grid-template-columns:minmax(0,18rem) minmax(0,1fr);gap:2rem 3rem;width:calc(100% - 2 * var(--gutter));max-width:76rem;margin-inline:auto;padding:3.5rem 0 0;border:0}
@c .cd-ch.first{padding-top:2rem}
@c .cd-side{gap:.75rem}
@c .cd-side .lbl{display:inline-block;align-self:flex-start;padding:.25rem .875rem;border-radius:999px;background:var(--st-a3);color:var(--st-on-a3);font:800 .9375rem/1.2 var(--bh-disp);letter-spacing:0;text-transform:lowercase}
@c .cd-side h2,@c h1.cd-t{font:800 clamp(2.25rem,3.4vw,3rem)/1 var(--bh-disp);letter-spacing:-.03em;overflow-wrap:anywhere}
@c .cd-side .lede{font-size:1.125rem;font-style:normal;color:var(--st-ink)}
@c .sched{display:flex;flex-direction:column;gap:0}
@c .sched .row{display:grid;grid-template-columns:8.5rem minmax(0,1fr);align-items:center;gap:1rem 1.5rem;padding:1.25rem 0;border:0;border-top:var(--bh-rule) solid var(--st-ink);background:transparent;cursor:default}
@c .sched .row:last-child{border-bottom:var(--bh-rule) solid var(--st-ink)}
@c .sched .t{justify-self:start;display:grid;place-items:center;min-width:5.5rem;padding:.5rem .75rem;border-radius:50%;background:var(--st-a3);color:var(--st-on-a3);font:800 1.25rem/1 var(--bh-disp);letter-spacing:-.01em;font-variant-numeric:tabular-nums;text-transform:none}
@c .sched .row:nth-child(3n+2) .t{border-radius:0;background:var(--st-a2);color:var(--st-on-a2)}
@c .sched .row:nth-child(3n+3) .t{border-radius:0;background:var(--st-a1);color:var(--st-on-a1)}
@c .sched .rt b{color:var(--st-ink);font:800 clamp(1.5rem,2.6vw,2.25rem)/1 var(--bh-disp);letter-spacing:-.02em;text-transform:lowercase}
@c .sched .rt small{display:block;margin-top:.375rem;color:var(--st-muted);font-size:1rem;font-style:normal}
@c .sched .meta{color:var(--st-ink);font:800 1rem/1.2 var(--bh-disp);text-transform:lowercase}
@c .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
@c .cd-sign{display:flex;flex-direction:column;align-items:flex-start;gap:.75rem;width:100%;max-width:none;margin:4rem 0 0;padding:3rem max(var(--gutter),calc(50% - 38rem));background:var(--st-a2);color:var(--st-on-a2);text-align:left}
@c .cd-sign svg{display:none}
@c .cd-sign b{color:var(--st-on-a2);font:800 clamp(2.5rem,8vw,6.5rem)/.95 var(--bh-disp);font-style:normal;letter-spacing:-.04em;text-transform:lowercase;overflow-wrap:anywhere}
@c .cd-sign span{color:var(--st-on-a2);font:800 1.125rem/1.2 var(--bh-disp);text-transform:lowercase}
@c .cd-foot{width:100%;max-width:none;margin:0;padding:1.1rem max(var(--gutter),calc(50% - 38rem));background:var(--st-ink);color:var(--st-bg);font:800 1rem/1.2 var(--bh-disp);text-transform:lowercase}
@c .cd-choices{gap:1rem}
@c .cd-choice{padding:1.25rem;border:0;border-radius:0;background:transparent;box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink);color:var(--st-ink)}
@c .cd-choice b{color:var(--st-ink);font:800 1.375rem/1 var(--bh-disp);text-transform:lowercase}
@c .cd-choice span{color:var(--st-muted)}
@c .cd-choice[aria-pressed=true]{background:var(--st-a3);box-shadow:none}
@c .cd-choice[aria-pressed=true] b,@c .cd-choice[aria-pressed=true] span{color:var(--st-on-a3)}
@c .fld .lbl{color:var(--st-ink);font:800 1rem/1.2 var(--bh-disp);letter-spacing:0;text-transform:lowercase}
@c .inp{min-height:3.25rem;border:0;border-radius:0;background:var(--st-surface);box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink);color:var(--st-ink);font-weight:600}
@c .acts .btn,@c .btn.lg{width:auto;min-height:3.5rem;padding:0 2.25rem}
@container (max-width:40rem){@st .app.cd[data-look] .cd-elinks{display:none}@st .app.cd[data-look] .cd-mono span{font-size:1.125rem}}
@container (max-width:56rem){@st .app.cd[data-look] .cd-ch{grid-template-columns:minmax(0,1fr);gap:1.5rem;padding-top:2.5rem}@st .app.cd[data-look] .clock>div{min-height:8rem}}
@container (max-width:36rem){@st .app.cd[data-look] .sched .row{grid-template-columns:minmax(0,1fr);gap:.5rem}@st .app.cd[data-look] .clock{grid-template-columns:repeat(2,minmax(0,1fr))}@st .app.cd[data-look] .clock b{font-size:clamp(3rem,18vw,5rem)}}
`

const bhBlogCSS = `
@st .app:has(.bp) .mn{padding:0 var(--gutter)}
@st .app .sq{width:2.5rem;height:2.5rem;border:0;border-radius:50%;background:transparent;box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink);color:var(--st-ink)}
@st .app .sq:hover{background:var(--st-a3);color:var(--st-on-a3)}
@st .app .tbi{margin-left:auto}
@b{max-width:76rem}
@b .bh.bh-hero{padding:3rem 0}
@b .fr{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.5fr);gap:1.5rem;margin-top:3rem}
@b .pl [fill^="url(#h"]{display:none}
@b .pl g[filter]{filter:none}
@b .pl [class^="g"]{stroke:none}
@b .pl .g0,@b .pl .g4,@b .pl .g8{fill:var(--st-a3)}
@b .pl .g1,@b .pl .g5{fill:var(--st-a2)}
@b .pl .g2,@b .pl .g6{fill:var(--st-a1)}
@b .pl .g3,@b .pl .g7{fill:var(--st-surface)}
@b .pl [class^="s"]{stroke:none;mix-blend-mode:normal}
@b .pl .s0,@b .pl .s2,@b .pl .s4,@b .pl .s6,@b .pl .s8,@b .pl .s10{fill:var(--st-ink)}
@b .pl .s1,@b .pl .s3,@b .pl .s5,@b .pl .s7,@b .pl .s9{fill:var(--st-surface)}
@b .fr .ft{padding:1.75rem;background:var(--st-a3);color:var(--st-on-a3);font-family:var(--font)}
@b .fr h2{max-width:none;color:var(--st-on-a3);font:800 clamp(1.75rem,3.4vw,3rem)/1 var(--bh-disp);letter-spacing:-.03em}
@b .fr .deck{max-width:none;margin-top:1rem;color:var(--st-on-a3);font-size:1.125rem}
@b .fr .mr,@b .fr .mr *,@b .fr .cnt2{color:var(--st-on-a3)}
@b .fr .btn.chip{margin-top:1.5rem;min-height:2.75rem;background:var(--st-ink);color:var(--st-bg);font-size:1rem}
@b .fr .sq{box-shadow:inset 0 0 0 var(--bh-rule) var(--st-on-a3);color:var(--st-on-a3)}
@b .mr{display:flex;align-items:center;gap:.75rem;margin-bottom:.75rem;color:var(--st-ink);font:700 .9375rem/1.2 var(--font)}
@b .mr .more{display:none}
@b .pg{padding-top:1.5rem}
@b .cnt2{color:var(--st-ink);font:800 .9375rem/1.2 var(--bh-disp);text-transform:lowercase}
@b .idx{margin-top:4rem}
@b .stat{padding-bottom:1rem;border-bottom:var(--bh-rule) solid var(--st-ink);color:var(--st-ink);font:800 1rem/1.2 var(--bh-disp);letter-spacing:0;text-transform:lowercase}
@b .stat b{font:800 1.5rem/1 var(--bh-disp);color:var(--st-redtext)}
@b .ctl{min-height:2.5rem;padding:0 1.25rem;border:0;border-radius:999px;background:transparent;box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink);color:var(--st-ink);font:800 .9375rem var(--bh-disp);text-transform:lowercase}
@b .cards{margin-top:2rem;gap:3rem 1.5rem;align-items:stretch}
@b .story{overflow:hidden;border:0;border-top:var(--bh-rule) solid var(--st-ink);border-radius:0;background:transparent;cursor:default}
@b .story .pl{order:-1;margin-top:1rem;border:0;border-radius:0}
@b .story .mr{order:0;margin:1rem 0 0;color:var(--st-muted)}
@b .story .mr *{color:var(--st-muted)}
@b .story :is(h2,h3){order:1;max-width:none;margin:.5rem 0 0;padding-bottom:1rem;color:var(--st-ink);font:800 1.5rem/1.05 var(--bh-disp);letter-spacing:-.02em}
@b .story .deck{order:2;margin:0 0 1.25rem;color:var(--st-muted)}
@b .bf{margin:5rem calc(50% - 50vw) 0;padding:1.5rem max(var(--gutter),calc(50vw - 38rem));border:0;background:var(--st-ink);color:var(--st-bg);font:800 1.125rem/1.2 var(--bh-disp);text-transform:lowercase}
@b .bf>span,@b .bf a{color:var(--st-bg);font-weight:800}
@b .toc{position:static;height:auto;margin:1.5rem 0 2.5rem;padding:.75rem 1.25rem;border:0;background:var(--st-a3);color:var(--st-on-a3);font:800 1rem var(--bh-disp);text-transform:lowercase}
@b .toc *{color:var(--st-on-a3)}
@b .ah{padding-top:0}
@b .ah h1{font:800 clamp(2.5rem,6vw,5.5rem)/1 var(--bh-disp);letter-spacing:-.03em}
@b .ah .eyb{display:inline-block;padding:.25rem .875rem;border-radius:999px;background:var(--st-a3);color:var(--st-on-a3);font:800 .9375rem/1.2 var(--bh-disp);letter-spacing:0;text-transform:lowercase}
@b .ar{gap:2.5rem}
@b .copy p{font-size:1.125rem;line-height:1.6;color:var(--st-ink)}
@b .copy h2{font:800 clamp(1.75rem,3.4vw,2.75rem)/1 var(--bh-disp);letter-spacing:-.02em}
@b .side>div{margin-bottom:1rem;padding:.75rem 0;border-top:var(--bh-rule) solid var(--st-ink)}
@b .side dt{font:800 1rem/1.2 var(--bh-disp);text-transform:lowercase;color:var(--st-ink)}
@b .side dd{color:var(--st-ink)}
@b .thr{max-width:none;margin-top:2rem}
@container (max-width:48rem){@st .app .bp .fr{grid-template-columns:minmax(0,1fr)}@st .app .bp .fr .ft{order:2}}
`

const bhPortfolioCSS = `
@p{max-width:76rem}
@st .app:has(.pf) .mn{padding:0 var(--gutter)}
@p .pfh.bh-hero{padding:3rem 0}
@p .pfh .bh-copy .cnt{margin:1.5rem 0 0;max-width:30rem;color:var(--st-ink);font:500 1.25rem/1.45 var(--font)}
@p .work{gap:3rem 1.5rem;margin-top:3rem}
@p .tile{display:flex;flex-direction:column;overflow:hidden;border:0;border-top:var(--bh-rule) solid var(--st-ink);border-radius:0;background:transparent;box-shadow:none}
@p .tile .pl,@p .tile>svg{margin-top:1rem;border:0;border-radius:0}
@p .tile h2{margin:1rem 0 0;color:var(--st-ink);font:800 1.5rem/1.05 var(--bh-disp);letter-spacing:-.02em}
@p .tile p{margin:.25rem 0 0;color:var(--st-muted);font-size:1rem}
@p .tile .stamp{align-self:flex-start;margin:.75rem 0 1.25rem;padding:.25rem .875rem;border-radius:999px;background:var(--st-a3);color:var(--st-on-a3);font:800 .9375rem/1.2 var(--bh-disp);text-transform:lowercase}
@p .tile:nth-child(3n+2) .stamp{background:var(--st-a2);color:var(--st-on-a2)}
@p .tile:nth-child(3n+3) .stamp{background:var(--st-a1);color:var(--st-on-a1)}
@p .wd{padding:.5rem 1.25rem;border:0;border-radius:999px;background:var(--st-ink);color:var(--st-bg);font:800 .9375rem/1.2 var(--bh-disp);text-transform:lowercase}
@p .wd b{font-weight:800}
@p .pff{margin:3rem calc(50% - 50vw) 0;padding:2rem max(var(--gutter),calc(50vw - 38rem)) 1.5rem;border:0;background:var(--st-a2);color:var(--st-on-a2)}
@p .pff .fw text{fill:var(--st-on-a2);font-family:var(--bh-disp);font-weight:800;text-transform:lowercase}
@p .pff .fl{color:var(--st-on-a2);font:800 1rem var(--bh-disp);text-transform:lowercase}
@p .pff :is(a,p,span,small,div){color:var(--st-on-a2)}
@p .hero-plate,@p .pair>.pl,@p .pair>svg{overflow:hidden;border:0;border-radius:0}
@p .facts{gap:1rem}
@p .facts>div{padding:1rem 0;border:0;border-top:var(--bh-rule) solid var(--st-ink);border-radius:0;background:transparent}
@p .facts dt{color:var(--st-ink);font:800 1rem/1.2 var(--bh-disp);text-transform:lowercase}
@p .facts dd{color:var(--st-ink);font:800 1.375rem/1.1 var(--bh-disp);text-transform:lowercase}
@p .tags li{padding:.25rem .875rem;border:0;border-radius:999px;background:var(--st-a3);color:var(--st-on-a3);font:800 .9375rem/1.2 var(--bh-disp);text-transform:lowercase}
@p .pair{gap:1.5rem}
@p .dsc .cnt{color:var(--st-ink)}
`

const bhGameCSS = `
@a .page[data-layout^=game] .ph{padding-bottom:1.25rem;border-bottom:var(--bh-rule) solid var(--st-ink)}
@a .page[data-layout^=game] .ph h1{font:800 clamp(2.25rem,5vw,4.5rem)/1 var(--bh-disp);letter-spacing:-.03em}
@a .bh-small{display:block;padding:2rem 0}
@a .bh-small .bh-h1{font-size:clamp(2.25rem,calc(100cqi / (var(--bh-n) * .62)),4.5rem)}
@a .bar{height:1rem;border-radius:999px;background:var(--st-surface);box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink)}
@a .bar i{border-radius:999px;background:var(--st-a1)}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-ink);font:800 1rem/1.2 var(--bh-disp);letter-spacing:0;text-transform:lowercase}
@a .gm .board{gap:.75rem}
@a .cell{border:0;border-radius:0;background:var(--st-surface);box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink)}
@a .cell:nth-child(3n+2){border-radius:50%}
@a .cell:hover{background:var(--st-a3)}
@a .cell.lit{background:var(--st-a1);box-shadow:none}
@a .hud .row,@a .ctl .rows .row{padding:.75rem 0;border:0;border-top:var(--bh-rule) solid var(--st-ink);background:transparent}
@a .hud .big{font:800 clamp(2.5rem,5vw,4rem)/.9 var(--bh-disp);letter-spacing:-.04em;color:var(--st-ink)}
@a .rank{color:var(--st-redtext);font:800 1.125rem/1 var(--bh-disp)}
@a .gcab{border:0;background:var(--st-surface);box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink)}
@a .gbg,@a .ghud,@a .gstage{border-color:var(--st-line);background:var(--st-surface)}
@a .gbar{border:0;background:var(--st-surface);box-shadow:inset 0 0 0 var(--bh-rule) var(--st-ink)}
@a .gbar i{background:var(--st-a1)}
@a .gtit h1{font:800 2.5rem/1 var(--bh-disp)}
`
