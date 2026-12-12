package ui

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Festival poster, drawn after design/mock-references/art-styles.md section 5 and the reference fable-25.netlify.app/frequency: a
// near-black ground, uppercase heavy type set as a wall (lines alternating cream, one saturated colour and an outline), a cobalt top
// bar, a hot band that runs on a tilt across the page, tickets with notched sides cut from a fixed bank of angles, and a loud sticker.
// Two saturated colours and cream carry everything; the project's own colours become those two, spread apart on the wheel.

func init() {
	registerStyle(artStyle{
		ID:     "festival-poster",
		Tokens: fpTokens,
		CSS:    fpCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   fpLandingHero,
			"shop":      fpShopHero,
			"countdown": fpCountdownHero,
			"blog":      fpBlogHero,
			"portfolio": fpPortfolioHero,
			"game":      fpGameHero,
		},
		Allow: map[slopRule]string{
			slopTilt:   "the recipe tilts the ticker band, the sticker, the tickets (from a fixed bank, never random, at most three in view) and one stat tag; this is the poster, and every rotated rule is one of those",
			slopArrows: "not the style's: the plain flavour a styled page is forced into draws its own chrome (accordion carets, pager, filter chevrons, nav glyphs) that the lint counts against a house look drawn in another flavour; the style puts no arrow on a button or a link",
			slopCards:  "a ticket is the style's card: the product, the point, the plan and the post are cut as tickets with a notched edge; they carry no border, only the cut",
		},
	})
}

// fpScopes are the roots the style's rules are written against, one per template, each carrying one class more than the template's own
// flavour selectors so the rule wins.
var fpScopes = map[string]string{
	"a": "@st .app",
	"s": "@st .app.shop[data-flavour]",
	"c": "@st .app.cd[data-look]",
	"b": "@st .app .bp",
	"p": "@st .app .pf",
}

var fpScopeRe = regexp.MustCompile(`@([ascbp])([ {,.:\[])`)

func fpCSS(c *mockCtx) string {
	css := fpBaseCSS + fpLandingCSS + fpShopCSS + fpCountdownCSS + fpBlogCSS + fpPortfolioCSS + fpGameCSS
	return fpScopeRe.ReplaceAllStringFunc(css, func(m string) string { return fpScopes[m[1:2]] + m[2:] })
}

// ---------- tokens ----------

func fpHueGap(a, b float64) float64 {
	d := math.Mod(math.Abs(a-b), 360)
	return min(d, 360-d)
}

// fpHues are the three hues of the poster: the project's primary, secondary and accent, each pushed to the poster's own pink, cobalt
// or lime when it has no hue of its own (a grey) or lands within fifty degrees of the one before it.
func fpHues(th rolecontext.MockTheme) [3]float64 {
	def := [3]float64{334, 232, 74}
	turn := [3]float64{0, 150, 260}
	var hues [3]float64
	for i, hex := range []string{th.Primary, th.Secondary, th.Accent} {
		h, s, _ := hslOf(hex)
		hues[i] = h * 360
		if s < .25 {
			hues[i] = def[i]
		}
	}
	for i := 1; i < 3; i++ {
		for j := range i {
			if fpHueGap(hues[i], hues[j]) < 50 {
				hues[i] = math.Mod(hues[0]+turn[i], 360)
			}
		}
	}
	return hues
}

// fpTokens is the poster's night. The ground is the project's own background pulled to a near-black of its hue; ink is cream. Hot (the
// action, the band, the outline) is the primary hue at a tone the dark label reads on, cool (the top bar, the stub) is the secondary
// at a depth cream reads on, spark (the second headline line, the link) is the accent hue as bright as the ground allows.
func fpTokens(th rolecontext.MockTheme) styleTokens {
	bh, bs, _ := hslOf(th.Background)
	bg := hexOfHSL(bh, min(bs, .32), .075)
	surface := hexOfHSL(bh, min(bs, .3), .13)
	cream := "#fff9f2"
	ink := holdOn(cream, 12, bg, surface)
	muted := holdOn(mix(ink, bg, .3), 7, bg, surface)
	dark := bg
	hues := fpHues(th)
	hsl := func(h, s, l float64) string { return hexOfHSL(math.Mod(h+360, 360)/360, s, l) }
	// hot and spark are text as well as fills (a link, a time, an outline), so each is lifted until it holds 4.5:1 on the ground and on the
	// panel, which also holds the dark label on it
	bright := func(h, s, l float64) string {
		c := hsl(h, s, l)
		for ; l < .9 && (rolecontext.Contrast(c, bg) < styleTextRatio || rolecontext.Contrast(c, surface) < styleTextRatio); l += .02 {
			c = hsl(h, s, l)
		}
		return c
	}
	hot := bright(hues[0], .92, .68)
	spark := bright(hues[2], .96, .6)
	cool := hsl(hues[1], .92, .5)
	for l := .5; l > .15 && rolecontext.Contrast(cool, cream) < 6.5; l -= .02 {
		cool = hsl(hues[1], .92, l)
	}
	t := styleTokens{Bg: bg, Surface: surface, Ink: ink, Muted: muted, Line: mix(bg, ink, .24), Action: hot, A1: hot, A2: cool, A3: spark, Link: spark}
	t = t.finish()
	t.OnAction, t.OnA1, t.OnA3 = dark, dark, dark
	t.OnA2 = holdOn(cream, styleTextRatio, cool)
	t.Link = holdOn(spark, 7, bg, surface)
	t.Extra = map[string]string{
		"ink0":   dark,
		"paper":  cream,
		"paper2": holdOn(mix(dark, cream, .34), styleTextRatio, cream),
	}
	return t
}

// ---------- the headline wall ----------

// fpLines breaks a headline into the lines of a wall: one word a line up to two words, then as few lines as read well, each as long as
// the others in letters (the narrowest width that holds the headline in that many lines).
func fpLines(headline string) []string {
	w := strings.Fields(headline)
	k := len(w)
	switch {
	case k <= 2:
		return w
	case k <= 4:
		k = 2
	case k <= 8:
		k = 3
	default:
		k = 4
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

// fpWall is the h1: each line a block, cream then spark then outline, with the longest line's length in letters so the type is sized to
// the page and never runs off it.
func fpWall(headline string, class string) string {
	lines := fpLines(headline)
	longest := 1
	var b strings.Builder
	tones := []string{"fp-cr", "fp-sp", "fp-ou"}
	for i, l := range lines {
		longest = max(longest, len([]rune(l)))
		fmt.Fprintf(&b, `<span class="fp-ln %s">%s</span>`, tones[i%3], esc(l))
	}
	return fmt.Sprintf(`<h1 class="%s" style="--fp-n:%d">%s</h1>`, class, longest, b.String())
}

// fpWords is the band's words: the screen's item titles, else the brand, in a run long enough to fill a screen.
func fpWords(c *mockCtx) []string {
	var w []string
	for _, it := range c.scr.Items {
		if t := strings.TrimSpace(it.Title); t != "" {
			w = append(w, t)
		}
	}
	if len(w) == 0 {
		w = []string{strings.TrimSpace(c.spec.Brand)}
	}
	w = w[:min(len(w), 8)]
	out := make([]string, 0, 12)
	for len(out) < 8 {
		out = append(out, w...)
	}
	return out
}

// fpBand is the hot band on its tilt. The group is written twice so the run can end at -50% and look the same.
func fpBand(c *mockCtx) string {
	group := func() string {
		var b strings.Builder
		for _, w := range fpWords(c) {
			fmt.Fprintf(&b, `<span>%s</span><i></i>`, esc(w))
		}
		return b.String()
	}
	return `<div class="fp-bandwrap" aria-hidden="true"><div class="fp-band"><div class="fp-run"><div>` + group() + `</div><div>` + group() + `</div></div></div></div>`
}

// fpMeta is the small row above the wall: the eyebrow on the left with a live dot, the screen's name on the right.
func fpMeta(c *mockCtx) string {
	s := c.scr
	left, right := strings.TrimSpace(s.Eyebrow), strings.TrimSpace(s.Name)
	if left == "" {
		left, right = right, ""
	}
	if left == "" {
		return ""
	}
	out := `<p class="fp-meta"><span><b aria-hidden="true"></b>` + esc(left) + `</span>`
	if right != "" && right != left {
		out += `<span>` + esc(right) + `</span>`
	}
	return out + `</p>`
}

// fpStarWords is what the lime star says: the eyebrow when a star can carry it (a short line of short words), else the first item's
// meta (a price, a time) on the same terms, else nothing. A word the star cannot hold is skipped, never broken.
func fpStarWords(c *mockCtx) string {
	fits := func(t string) bool {
		if t == "" || len([]rune(t)) > 26 {
			return false
		}
		for _, w := range strings.Fields(t) {
			if len([]rune(w)) > 11 {
				return false
			}
		}
		return true
	}
	if e := strings.TrimSpace(c.scr.Eyebrow); fits(e) {
		return e
	}
	for _, it := range c.scr.Items {
		if m := strings.TrimSpace(it.Meta); fits(m) {
			return m
		}
	}
	return ""
}

// fpStar is the star sticker with its words sized to the longest one.
func fpStar(words string) string {
	longest := 1
	for _, w := range strings.Fields(words) {
		longest = max(longest, len([]rune(w)))
	}
	return fmt.Sprintf(`<p class="fp-star"><span style="--fp-fs:%.2f">%s</span></p>`, min(1, 6.4/(float64(longest)*.7)), esc(words))
}

// fpTop is what sits above the wall: the star when the screen has words for one, else the small row.
func fpTop(c *mockCtx) string {
	if w := fpStarWords(c); w != "" {
		return fpStar(w)
	}
	return fpMeta(c)
}

func fpLandingHero(c *mockCtx) string {
	s := c.scr
	return `<header class="fp-hero" data-k="hero">` + fpTop(c) + fpWall(s.Headline, "fp-h1 display") +
		`<div class="fp-sub">` + pText(s.Tagline, "lede") + c.ctaButton("lg") + `</div></header>` + fpBand(c)
}

// fpShopHero is the shelf's opening: the wall, the line, the cart link as the one hot block, then the band of the products.
func fpShopHero(c *mockCtx) string {
	s := c.scr
	link := ""
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			link = c.screenLink("fp-go", cart, esc(s.Cta))
		} else {
			link = `<span class="fp-go">` + esc(s.Cta) + `</span>`
		}
	}
	return `<header class="sp fp-hero" data-k="header">` + fpTop(c) + fpWall(s.Headline, "fp-h1 display") + `<div class="fp-sub">` + pText(s.Tagline, "sub") + link + `</div></header>` + fpBand(c)
}

// fpCountdownHero is the countdown's opening: the wall with the date as the tilted sticker, then the clock as a wall of numerals. The
// clock is the template's own (cdClock), so the script that ticks it finds the same data-target and data-u hooks.
func fpCountdownHero(c *mockCtx) string {
	s := c.scr
	t := c.countdownTarget()
	var b strings.Builder
	b.WriteString(`<header class="cd-mast fp-hero fp-cdhero" data-k="hero">` + fpMeta(c) + fpWall(s.Headline, "fp-h1 display plain"))
	b.WriteString(`<p class="fp-date" aria-hidden="true">` + esc(t.Format("2 Jan 2006")) + `</p><p class="cd-date"><span>` + esc(t.Format("2 January 2006")) + `</span>`)
	where := place(s.Tagline)
	if where {
		b.WriteString(`<em>` + esc(s.Tagline) + `</em>`)
	}
	b.WriteString(`</p>`)
	if s.Tagline != "" && !where {
		b.WriteString(pText(s.Tagline, "lede"))
	}
	b.WriteString(c.cdClock(c.cdLook(), t))
	if len(s.Items) > 0 {
		b.WriteString(`<a class="cd-begin" href="#schedule">Begin</a>`)
	}
	b.WriteString(`</header>` + fpBand(c))
	return b.String()
}

func fpBlogHero(c *mockCtx) string {
	s := c.scr
	cta := ""
	if len(s.Items) < 3 && s.Cta != "" {
		cta = `<div class="acts-row"><button type="button" class="btn ghost chip">` + esc(s.Cta) + `</button></div>`
	}
	return `<header class="bh fp-hero" data-k="header">` + fpTop(c) + fpWall(s.Headline, "fp-h1 display") + `<div class="fp-sub">` + pText(s.Tagline, "lede") + cta + `</div></header>` + fpBand(c)
}

func fpPortfolioHero(c *mockCtx) string {
	s := c.scr
	return `<header class="pfh fp-hero" data-k="header">` + fpTop(c) + fpWall(s.Headline, "fp-h1 display") + `<div class="fp-sub">` + pText(s.Tagline, "cnt") + ghostIf(s.Cta) + `</div></header>` + fpBand(c)
}

// fpGameHero is the game's opening: the wall at half size, the line under it and the screen's own eyebrow as the tag.
func fpGameHero(c *mockCtx) string {
	s := c.scr
	return `<header class="ph fp-hero fp-small" data-k="header">` + fpTop(c) + fpWall(s.Headline, "fp-h1 display") + pText(s.Tagline, "sub") + `</header>`
}

// ---------- the skin ----------

const fpBaseCSS = `
@st{--wide:76rem;--fp-disp:"Avenir Next Condensed","Arial Narrow","Franklin Gothic Medium",Impact,"Trebuchet MS",system-ui,sans-serif;--fp-cut:9px;--fp-notch:radial-gradient(circle at 0 50%,transparent var(--fp-cut),#000 calc(var(--fp-cut) + .5px)) left/51% 100% no-repeat,radial-gradient(circle at 100% 50%,transparent var(--fp-cut),#000 calc(var(--fp-cut) + .5px)) right/51% 100% no-repeat;--r:0px;--r-sm:0px;--on-p:var(--st-ink0);--field:var(--st-surface);--glass:transparent;color-scheme:dark;background:var(--st-bg)}
@a{background:transparent}
@a a:focus-visible,@a button:focus-visible,@a summary:focus-visible{outline:3px solid var(--st-a3);outline-offset:3px;border-radius:0}
@a h1,@a h2,@a h3{font-family:var(--fp-disp);font-weight:900;text-transform:uppercase;letter-spacing:-.015em;color:var(--st-ink)}
@a .btn{min-height:3.5rem;height:auto;padding:0 2rem;border:0;border-radius:0;background:var(--st-action);color:var(--st-on-action);box-shadow:6px 6px 0 var(--st-ink);font:900 1.125rem/1.1 var(--fp-disp);letter-spacing:.04em;text-transform:uppercase;white-space:normal;text-align:center;transition:transform .12s,box-shadow .12s}
@a .btn:hover{filter:none;transform:translate(3px,3px);box-shadow:3px 3px 0 var(--st-ink)}
@a .btn:active{transform:translate(6px,6px);box-shadow:0 0 0 var(--st-ink)}
@a .btn.ghost{min-height:2.75rem;padding:0 1.25rem;background:transparent;color:var(--st-ink);box-shadow:inset 0 0 0 2px var(--st-ink);font-size:1rem}
@a .btn.ghost:hover{background:var(--st-a3);color:var(--st-on-a3);box-shadow:inset 0 0 0 2px var(--st-a3);transform:none}
@a .link{color:var(--st-a3);font-weight:800;text-decoration:underline;text-decoration-thickness:3px;text-underline-offset:4px}
@a .lede,@a .sub{color:var(--st-ink);font-weight:500}
@a .eyb,@a .lbl{color:var(--st-muted);font-weight:700}
@a .price{font-family:var(--fp-disp);font-weight:900;font-variant-numeric:tabular-nums}
@a .tb{position:static;display:flex;flex-wrap:wrap;align-items:center;height:auto;min-height:0;padding:.75rem max(var(--gutter),calc(50% - 38rem));overflow:visible;mask:none;animation:none;background:var(--st-a2);color:var(--st-on-a2);border-bottom:0;gap:.5rem 1.5rem}
@a .tb nav{display:flex;flex:0 1 auto;flex-wrap:wrap;gap:.25rem 1.25rem;align-items:center;min-width:0}
@a .tb nav a{display:inline-flex;align-items:center;height:auto;padding:.25rem 0;border-radius:0;background:transparent;color:var(--st-on-a2);font:900 .9375rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase;white-space:normal;text-align:center;opacity:.82}
@a .tb nav a:hover{opacity:1}
@a .tb nav a.on{opacity:1;box-shadow:0 3px 0 var(--st-a3)}
@a .tb nav a.on::after{display:none}
@a .brand{max-width:100%;min-width:0;gap:.5rem;color:var(--st-on-a2);font:900 1.375rem/1 var(--fp-disp);letter-spacing:.02em;text-transform:uppercase}
@a .brand i{display:grid;place-items:center;width:1.75rem;height:1.75rem;border-radius:0;background:var(--st-a3);color:var(--st-on-a3);font:900 1.125rem/1 var(--fp-disp);font-style:normal;clip-path:polygon(50% 0,61% 16%,79% 9%,81% 29%,100% 35%,88% 50%,100% 65%,81% 71%,79% 91%,61% 84%,50% 100%,39% 84%,21% 91%,19% 71%,0 65%,12% 50%,0 35%,19% 29%,21% 9%,39% 16%)}
@a .brand span,@a .tb .brand span{white-space:normal;font:inherit;letter-spacing:inherit;text-transform:uppercase;overflow-wrap:break-word}
@a .tb .tbr .link,@a .tb .lp-next{color:var(--st-on-a2);text-decoration:none;box-shadow:inset 0 0 0 2px var(--st-on-a2);padding:.375rem .875rem;font:900 .875rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase}

/* the wall */
@a .fp-hero::before{content:"";position:absolute;z-index:-1;right:0;top:-3rem;width:min(52vw,40rem);aspect-ratio:1;background:repeating-conic-gradient(from -90deg at 50% 50%,color-mix(in oklab,var(--st-a1) 26%,transparent) 0 2.5deg,transparent 2.5deg 15deg);-webkit-mask:radial-gradient(circle,#000 0,transparent 68%);mask:radial-gradient(circle,#000 0,transparent 68%);pointer-events:none}
@a .fp-small .fp-h1{--fp-max:5.25rem}
@a .fp-small::before{display:none}
@a .fp-hero{isolation:isolate;position:relative;display:flex;flex-direction:column;align-items:flex-start;gap:0;padding:2.5rem 0 2rem}
@a .fp-meta{display:flex;flex-wrap:wrap;justify-content:space-between;gap:.25rem 1.5rem;width:100%;margin-bottom:1.25rem;color:var(--st-ink);font:900 .875rem/1.3 var(--fp-disp);letter-spacing:.08em;text-transform:uppercase}
@a .fp-meta span{display:inline-flex;align-items:center;gap:.5rem}
@a .fp-meta b{flex:none;width:.5rem;height:.5rem;background:var(--st-a3)}
@a .fp-h1{display:flex;flex-direction:column;width:100%;max-width:none;margin:0;font:900 clamp(2rem,calc(min(100vw - 2 * var(--gutter),var(--wide)) / (var(--fp-n) * .7)),var(--fp-max,9rem))/.88 var(--fp-disp);letter-spacing:-.02em;text-transform:uppercase;overflow-wrap:anywhere;text-wrap:balance}
@a .fp-ln{display:block;max-width:100%;overflow-wrap:anywhere;-webkit-text-stroke:.012em currentColor}
@a .fp-cr{color:var(--st-ink)}
@a .fp-sp{color:var(--st-a3)}
@a .fp-ou{color:var(--st-a1);-webkit-text-fill-color:transparent;-webkit-text-stroke:max(2px,.03em) var(--st-a1)}
@a .fp-star{position:absolute;z-index:1;right:1%;top:1rem;display:grid;place-items:center;width:11rem;height:11rem;padding:2.25rem;margin:0;background:var(--st-a3);clip-path:polygon(50% 0,61% 16%,79% 9%,81% 29%,100% 35%,88% 50%,100% 65%,81% 71%,79% 91%,61% 84%,50% 100%,39% 84%,21% 91%,19% 71%,0 65%,12% 50%,0 35%,19% 29%,21% 9%,39% 16%);transform:rotate(12deg);text-align:center}
@a .fp-star span{display:block;max-width:100%;color:var(--st-on-a3);font:900 calc(1.5rem * var(--fp-fs,1))/1 var(--fp-disp);letter-spacing:.01em;text-transform:uppercase;text-wrap:balance;transform:rotate(-12deg)}
@a .fp-sub{display:flex;flex-wrap:wrap;align-items:flex-end;justify-content:space-between;gap:1.5rem 2.5rem;width:100%;margin-top:2rem}
@a .fp-sub .lede,@a .fp-sub .sub,@a .fp-sub .cnt{flex:1 1 20rem;max-width:34rem;margin:0;font-size:1.25rem;line-height:1.45;color:var(--st-ink)}
@a .fp-sub .btn,@a .fp-go{flex:0 1 auto;max-width:100%}
@a .fp-sub .acts-row{flex:none}

/* the band */
@a .fp-bandwrap{margin-inline:calc(50% - 50vw);overflow:hidden;padding-block:2.25rem}
@a .fp-band{width:112%;margin-left:-6%;overflow:hidden;background:var(--st-a1);color:var(--st-on-a1);white-space:nowrap;transform:rotate(-2.4deg)}
@a .fp-run{display:flex;width:max-content}
@a .fp-run>div{display:flex;flex:none;align-items:center}
@a .fp-band span{padding:.85rem 1.25rem .85rem 0;font:900 1.5rem/1 var(--fp-disp);letter-spacing:.03em;text-transform:uppercase}
@a .fp-band i{flex:none;width:1.1rem;height:1.1rem;margin-right:1.25rem;background:var(--st-on-a1);clip-path:polygon(50% 0,62% 38%,100% 50%,62% 62%,50% 100%,38% 62%,0 50%,38% 38%)}
@media(prefers-reduced-motion:no-preference){@st .fp-run{animation:fp-run 7s linear 1 forwards}@keyframes fp-run{to{transform:translateX(-50%)}}}
`

const fpLandingCSS = `
@a .lp-tb{justify-content:space-between}
@a .lp-tb nav{margin-inline:auto 0}
@a .lp-tb .tbr{display:block}
@media(max-width:40rem){@st .app .lp-tb nav{display:none}@st .app .lp-tb .tbr{margin-left:auto}@st .app .tb .brand,@st .app .tb .brand span{font-size:1.0625rem}@st .app .tb .tbr .link,@st .app .tb .lp-next{padding:.25rem .625rem;font-size:.8125rem}@st .app .fp-meta span+span{display:none}}
@a .lp-mn{padding-top:0}
@a .lp>*+*{margin-top:0}
@a .lp>.fp-bandwrap+*{margin-top:1.5rem}
@a .points,@a .plans{gap:2rem 1.5rem}
@a .pt:nth-child(n){position:relative;display:flex;flex-direction:column;gap:.75rem;min-height:12rem;padding:1.5rem 4.5rem 1.5rem 1.5rem;border:0;border-radius:0;background:var(--st-paper);color:var(--st-ink0);box-shadow:none;cursor:default;-webkit-mask:var(--fp-notch);mask:var(--fp-notch)}
@a .pt:nth-child(1){transform:rotate(-3deg)}
@a .pt:nth-child(2){transform:rotate(2deg)}
@a .pt:nth-child(3){transform:rotate(-1.5deg)}
@a .pt .idx{position:absolute;inset:0 0 0 auto;display:grid;place-items:center;width:3.5rem;background:var(--st-a1);color:var(--st-on-a1);border-left:2px dashed var(--st-ink0);font:900 1.5rem/1 var(--fp-disp);writing-mode:vertical-rl;letter-spacing:.08em}
@a .pt:nth-child(4n+2) .idx{background:var(--st-a2);color:var(--st-on-a2)}
@a .pt:nth-child(4n+3) .idx{background:var(--st-a3);color:var(--st-on-a3)}
@a .pt h3{color:var(--st-ink0);font:900 clamp(1.25rem,1.9vw,1.75rem)/.95 var(--fp-disp);letter-spacing:-.01em;overflow-wrap:break-word}
@a .pt p{margin:0;color:var(--st-paper2);font-size:1rem}
@a .plan{position:relative;display:flex;flex-direction:column;align-items:flex-start;gap:.75rem;min-height:0;padding:1.75rem;border:0;border-radius:0;background:var(--st-paper);color:var(--st-ink0);box-shadow:none;cursor:default;-webkit-mask:var(--fp-notch);mask:var(--fp-notch)}
@a .plan:nth-child(n){background:var(--st-paper)}
@a .plan:nth-child(1){transform:rotate(-1.5deg)}
@a .plan:nth-child(2){transform:rotate(2deg);background:var(--st-a1);color:var(--st-on-a1)}
@a .plan:nth-child(3){transform:rotate(-1deg)}
@a .plan h3{color:inherit;font:900 1.75rem/1 var(--fp-disp)}
@a .plan .price{font-size:4rem;line-height:.95;letter-spacing:-.03em;font-weight:900;color:inherit}
@a .plan .per{display:inline;color:inherit;font:800 1rem var(--font)}
@a .plan p{margin:0;color:inherit}
@a .plan .btn.ghost{margin-top:.75rem;color:inherit;box-shadow:inset 0 0 0 2px currentColor}
@a .plan .btn.ghost:hover{background:var(--st-ink0);color:var(--st-ink);box-shadow:none}
@a .lp-head{padding:2.5rem 0 1.5rem}
@a .lp-head h1{font:900 clamp(2.5rem,6vw,5.5rem)/.9 var(--fp-disp);text-wrap:balance}
@a .lp-head .lede{font-size:1.25rem}
@a .lp-fw{margin-top:3rem}
@a .lp-end{display:grid;grid-template-columns:minmax(0,3fr) minmax(0,2fr);gap:1.5rem}
@a .lp-el,@a .lp-er{display:flex;flex-direction:column;gap:1.5rem}
@a .lp-big{flex:1;padding:2rem;border-radius:0;background:var(--st-a1);color:var(--st-on-a1)}
@a .lp-big h2{max-width:12em;color:var(--st-on-a1);font:900 clamp(2rem,4.6vw,4rem)/.92 var(--fp-disp);letter-spacing:-.02em}
@a .lp-cta{display:flex;align-items:center;padding:0;border:0;background:none;color:var(--st-ink)}
@a .lp-cta .lpb{min-height:3.5rem;padding:0 2rem;border-radius:0;background:var(--st-a3);color:var(--st-on-a3);box-shadow:6px 6px 0 var(--st-ink);font:900 1.125rem/1.1 var(--fp-disp);letter-spacing:.04em;text-transform:uppercase}
@a .lp-cta .lpb::after,@a .lp-cta .ic{display:none}
@a .lp-art{flex:1;min-height:9rem;overflow:hidden;border-radius:0;background:var(--st-a2);background-image:repeating-linear-gradient(-45deg,transparent 0 14px,var(--st-a3) 14px 28px)}
@a .lp-art svg{display:none}
@a .lp-links{display:flex;flex-direction:column;align-items:flex-start;gap:1rem;padding:1.25rem;border-radius:0;background:var(--st-surface)}
@a .lp-foot .lp-links .brand{color:var(--st-ink)}
@a .lp-foot nav{display:flex;flex-wrap:wrap;gap:.25rem 1.25rem}
@a .lp-foot nav a{color:var(--st-ink);font:900 .9375rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase}
@a .lp-foot nav a.on{color:var(--st-a3)}
@a .lp-fine{color:var(--st-muted)}
@container (max-width:56rem){@st .app .lp-end{grid-template-columns:minmax(0,1fr)}}
@media(max-width:52rem){@st .app .fp-star{position:static;align-self:flex-end;width:6.75rem;height:6.75rem;margin:0 0 .25rem;padding:1.25rem}@st .app .fp-star span{font-size:calc(.9375rem * var(--fp-fs,1))}}
`

const fpShopCSS = `
@s .ann{min-height:0;padding:.5rem var(--gutter);background:var(--st-a2);color:var(--st-on-a2)}
@s .ann p{color:var(--st-on-a2);font:900 .875rem/1.2 var(--fp-disp);letter-spacing:.1em;text-transform:uppercase}
@s .sh{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 1.5rem;width:calc(100% - 2 * var(--gutter));max-width:76rem;min-height:0;padding:1.25rem 0;border:0;background:transparent}
@s .wm{justify-self:auto;color:var(--st-ink);font:900 1.75rem/1 var(--fp-disp);letter-spacing:.01em;text-align:left;text-transform:uppercase}
@s .sh nav{display:flex;flex:1;flex-wrap:wrap;gap:.25rem 1.5rem;justify-content:flex-end;max-width:none;padding:0;overflow:visible;mask:none;animation:none}
@s .sh nav a{padding:.25rem 0;color:var(--st-ink);font:900 .9375rem/1.2 var(--fp-disp);letter-spacing:.08em;text-decoration:none;text-transform:uppercase;opacity:.8}
@s .sh nav a:hover,@s .sh nav a[aria-current]{opacity:1;box-shadow:0 3px 0 var(--st-a3)}
@s .sh .srch{display:none}
@s .tools{margin-left:0}
@s .cartl{gap:.5rem;color:var(--st-ink)}
@s .bag{width:auto;height:auto;display:inline-flex;gap:.375rem;align-items:center}
@s .bag b{position:static;min-width:1.5rem;height:1.5rem;background:var(--st-a1);color:var(--st-on-a1);font-weight:900}
@s .sx{width:calc(100% - 2 * var(--gutter));max-width:76rem}
@s .fp-hero{padding-top:2rem}
@s .fp-go{display:inline-flex;align-items:center;justify-content:center;min-height:3.5rem;padding:0 2rem;background:var(--st-a1);color:var(--st-on-a1);box-shadow:6px 6px 0 var(--st-ink);font:900 1.125rem/1.1 var(--fp-disp);letter-spacing:.04em;text-decoration:none;text-transform:uppercase;transition:transform .12s,box-shadow .12s}
@s a.fp-go:hover{transform:translate(3px,3px);box-shadow:3px 3px 0 var(--st-ink)}
@s .tbar{min-height:0;margin:1.5rem 0;gap:.75rem 1.25rem}
@s .tbar .tf{padding:.375rem .875rem;border:0;border-radius:0;background:transparent;box-shadow:inset 0 0 0 2px var(--st-ink);color:var(--st-ink);font:900 .875rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase}
@s .tbar .lb,@s .tbar .cnt{color:var(--st-ink);font:900 .875rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase}
@s .shelf{gap:2rem 1.5rem}
@s .product{position:relative;display:flex;flex-direction:column;gap:0;grid-row:auto;padding:0 0 1.25rem;overflow:hidden;border:0;border-radius:0;background:var(--st-paper);color:var(--st-ink0);box-shadow:none;cursor:default;-webkit-mask:var(--fp-notch);mask:var(--fp-notch)}
@s .product:nth-child(1){transform:rotate(-1.5deg)}
@s .product:nth-child(2){transform:rotate(2deg)}
@s .product:nth-child(3){transform:rotate(-1deg)}
@s .product>.plate{margin:0;aspect-ratio:4/3;border-radius:0;border-bottom:2px dashed var(--st-ink0)}
@s .product>*{align-self:stretch}
@s .product>h3{margin:1rem 1.25rem 0;color:var(--st-ink0);font:900 1.5rem/.95 var(--fp-disp);letter-spacing:-.01em}
@s .product>.t{margin:.5rem 1.25rem 0;color:var(--st-paper2);font-size:1rem}
@s .product>.cost{margin:.75rem 1.25rem 0;color:var(--st-ink0)}
@s .product .price{font-size:2rem;line-height:1;letter-spacing:-.02em;color:var(--st-ink0)}
@s .cost .per{color:var(--st-paper2);font-size:.875rem;font-weight:700}
@s .cost .was{color:var(--st-paper2)}
@s .product>footer{margin:auto 1.25rem 0;padding-top:.75rem}
@s .product>footer .btn{width:100%;min-height:2.75rem;background:var(--st-a1);color:var(--st-on-a1);box-shadow:none;font-size:1rem}
@s .product>footer .btn:hover{background:var(--st-ink0);color:var(--st-ink);transform:none}
@s .badge{top:.75rem;left:.75rem;bottom:auto;padding:.25rem .75rem;border-radius:0;background:var(--st-a3);color:var(--st-on-a3);font:900 .875rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase;box-shadow:3px 3px 0 var(--st-ink0)}
@s .sf{width:100%;max-width:none;margin:5rem 0 0;padding:0 var(--gutter) 1.25rem;border-top:0;background:var(--st-a2);color:var(--st-on-a2)}
@s .fg{max-width:76rem;padding:2.5rem 0;border:0}
@s .fh{color:var(--st-on-a2);font:900 1.25rem/1.1 var(--fp-disp);letter-spacing:.02em;text-transform:uppercase}
@s .fc,@s .fs,@s .fsub,@s .fc a{color:var(--st-on-a2);font-weight:700}
@s .fs{max-width:76rem;border-top:2px solid var(--st-on-a2)}
@s .nlf{border:0;border-radius:0;background:var(--st-paper);color:var(--st-ink0);box-shadow:5px 5px 0 var(--st-ink0)}
@s .nlf .em{color:var(--st-paper2)}
@s .nlf .go svg{color:var(--st-ink0)}
@s .pdx{max-width:none;padding-top:2rem;gap:2.5rem}
@s .gal .plate.pa{border-radius:0;background:var(--st-ink0);box-shadow:0 0 0 2px var(--st-ink)}
@s .info h1{color:var(--st-ink);font:900 clamp(2.5rem,5.4vw,4.5rem)/.9 var(--fp-disp);letter-spacing:-.02em}
@s .info .eyb{display:inline-block;align-self:flex-start;padding:.25rem .75rem;border:0;border-radius:0;background:var(--st-a3);color:var(--st-on-a3);font:900 .875rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase}
@s .info .cost,@s .pdx .cost{color:var(--st-ink)}
@s .pdx .cost .price,@s .price.big{color:var(--st-a3);font-size:3.25rem;line-height:1}
@s .opt .lbl,@s .ql{color:var(--st-ink);font:900 .875rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase}
@s .pill span{min-height:2.75rem;padding:0 1.125rem;border:0;border-radius:0;background:transparent;box-shadow:inset 0 0 0 2px var(--st-ink);color:var(--st-ink);font:900 1rem/1 var(--fp-disp);letter-spacing:.04em;text-transform:uppercase}
@s .pill:has(input:checked) span{background:var(--st-a3);color:var(--st-on-a3);box-shadow:inset 0 0 0 2px var(--st-a3)}
@s .pill:has(input:focus-visible) span{outline:3px solid var(--st-a3);outline-offset:3px}
@s .qty{border:0;border-radius:0;background:transparent;box-shadow:inset 0 0 0 2px var(--st-ink);color:var(--st-ink);font-weight:900;min-height:3.5rem}
@s .buyrow{gap:1rem}
@s .buyrow .btn{min-height:3.5rem}
@s .buyrow .btn.ghost{background:transparent;color:var(--st-ink)}
@s .accs{border-top:0;display:flex;flex-direction:column;gap:.5rem}
@s .acc{border:0;border-top:2px solid var(--st-line);border-radius:0;background:transparent}
@s .acc summary{padding:.875rem 0;color:var(--st-ink);font:900 1.125rem/1.2 var(--fp-disp);letter-spacing:.02em;text-transform:uppercase}
@s .acc p{padding:0 0 1rem;color:var(--st-ink)}
@s .rel{max-width:76rem}
@s .rel h2{margin-bottom:1.5rem;font:900 clamp(2rem,4.6vw,3.75rem)/.92 var(--fp-disp)}
@s .rcs{gap:1.5rem}
@s .rc{padding-bottom:1rem;overflow:hidden;border:0;border-radius:0;background:var(--st-paper);color:var(--st-ink0)}
@s .rc .plate{border-radius:0;background:var(--st-ink0)}
@s .rc h3,@s .rc .cost{margin-inline:1rem;color:var(--st-ink0)}
@s .rc h3{margin-top:.75rem;font:900 1.125rem/1 var(--fp-disp)}
@s .cartpg .sp{padding:2rem 0 1.5rem}
@s .th{border-bottom:2px solid var(--st-ink);color:var(--st-ink);font:900 .875rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase}
@s .lines{display:flex;flex-direction:column;gap:1rem;margin-top:0}
@s .line{padding:1rem;border:0;border-radius:0;background:var(--st-paper);color:var(--st-ink0)}
@s .line .plate{border-radius:0;background:var(--st-ink0)}
@s .line .rt b{color:var(--st-ink0);font:900 1.25rem/1 var(--fp-disp);text-transform:uppercase}
@s .line .lu,@s .line .lu .price,@s .line .rt small{color:var(--st-paper2)}
@s .line .price{color:var(--st-ink0)}
@s .lq{min-height:2.75rem;border:0;border-radius:0;background:transparent;box-shadow:inset 0 0 0 2px var(--st-ink0);color:var(--st-ink0);font-weight:900}
@s .rm{border:0;border-radius:0;background:var(--st-ink0);color:var(--st-paper)}
@s .sumpanel{position:static;width:min(100%,24rem);justify-self:end;align-self:end;gap:1rem;padding:1.5rem;border:0;border-radius:0;background:var(--st-a1);color:var(--st-on-a1);text-align:left}
@s .sumtot{justify-content:space-between}
@s .sumtot span,@s .sumtot b{color:var(--st-on-a1);font:900 1.75rem/1 var(--fp-disp);text-transform:uppercase}
@s .note{color:var(--st-on-a1);font-weight:700;font-size:.875rem}
@s .sumpanel .btn{width:100%;background:var(--st-ink0);color:var(--st-ink);min-height:3.5rem}
@media(max-width:40rem){@st .app.shop[data-flavour] .sh .bg{display:none}@st .app.shop[data-flavour] .sh nav{display:none}@st .app.shop[data-flavour] .sh{justify-content:space-between}}
@media(max-width:52rem){@st .app.shop[data-flavour] .shelf .product:nth-child(n){transform:none}}
@media(max-width:40rem){@st .app.shop[data-flavour] .product>h3{margin-inline:1rem;font-size:1.125rem}@st .app.shop[data-flavour] .product>.t,@st .app.shop[data-flavour] .product>.cost{margin-inline:1rem}@st .app.shop[data-flavour] .product>footer{margin-inline:1rem}@st .app.shop[data-flavour] .product>footer .btn{padding:0 .5rem;font-size:.875rem}@st .app.shop[data-flavour] .product .price{font-size:1.5rem}}
`

const fpCountdownCSS = `
@c{--cd-pad:var(--gutter);background:transparent}
@c .cd-ebar{position:static;display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.5rem 1.5rem;width:100%;max-width:none;margin:0;padding:.75rem max(var(--gutter),calc(50% - 38rem));border:0;background:var(--st-a2);color:var(--st-on-a2)}
@c .cd-mono{display:flex;align-items:center;gap:.5rem;color:var(--st-on-a2)}
@c .cd-mono svg{display:none}
@c .cd-mono span{color:var(--st-on-a2);font:900 1.375rem/1 var(--fp-disp);letter-spacing:.02em;text-transform:uppercase}
@c .cd-elinks{display:flex;flex-wrap:wrap;gap:.25rem 1.25rem;margin-left:auto}
@c .cd-elinks a{color:var(--st-on-a2);font:900 .9375rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase;opacity:.82}
@c .cd-elinks a.on,@c .cd-elinks a[aria-current]{opacity:1;box-shadow:0 3px 0 var(--st-a3)}
@c .cd-ebar .btn{min-height:2.75rem;padding:0 1.25rem;background:var(--st-a1);color:var(--st-on-a1);box-shadow:4px 4px 0 var(--st-ink0);font-size:1rem}
@c .cd-dots{display:none}
@c .cd-mast{display:flex;flex-direction:column;align-items:flex-start;width:calc(100% - 2 * var(--gutter));max-width:76rem;margin-inline:auto;padding:2.5rem 0 2rem}
@c .fp-date{position:absolute;right:0;top:4.75rem;padding:.5rem 1rem;background:var(--st-a1);color:var(--st-on-a1);box-shadow:5px 5px 0 var(--st-a2);font:900 clamp(1rem,2vw,1.5rem)/1.1 var(--fp-disp);letter-spacing:.04em;text-transform:uppercase;transform:rotate(6deg)}
@c .cd-date{display:flex;flex-wrap:wrap;gap:.25rem 1rem;margin-top:1.5rem;color:var(--st-ink);font:900 1.125rem/1.3 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase}
@c .cd-date em{font-style:normal;color:var(--st-a3)}
@c .cd-mast .lede{margin-top:1rem;max-width:34rem;font-size:1.25rem;font-style:normal;color:var(--st-ink)}
@c .clk{width:100%;margin-top:1.5rem}
@c .clock{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:.5rem 1rem;max-width:none;padding:0;border:0}
@c .clock>div{display:flex;flex-direction:column;align-items:flex-start;gap:.5rem;padding:0;min-width:0}
@c .clock>div::before{display:none}
@c .clock b{font:900 clamp(3rem,11.5vw,10.5rem)/.85 var(--fp-disp);letter-spacing:-.03em;font-variant-numeric:tabular-nums;color:var(--st-ink);-webkit-text-stroke:.012em currentColor}
@c .clock>div:nth-child(2) b{color:var(--st-a3)}
@c .clock>div:nth-child(3) b{color:var(--st-a1);-webkit-text-fill-color:transparent;-webkit-text-stroke:max(2px,.03em) var(--st-a1)}
@c .clock span{margin:0;color:var(--st-ink);font:900 .875rem/1 var(--fp-disp);letter-spacing:.1em;text-transform:uppercase}
@c .when{color:var(--st-muted);font:700 .9375rem/1.3 var(--font);font-style:normal}
@c .cd-begin{margin-top:1.5rem;color:var(--st-a3);font:900 .9375rem/1 var(--fp-disp);letter-spacing:.1em;text-transform:uppercase;text-decoration:underline;text-decoration-thickness:3px;text-underline-offset:5px}
@c .cd-ch{display:grid;grid-template-columns:minmax(0,18rem) minmax(0,1fr);gap:2rem 3rem;width:calc(100% - 2 * var(--gutter));max-width:76rem;margin-inline:auto;padding:3.5rem 0 0;border:0}
@c .cd-ch.first{padding-top:2rem}
@c .cd-side{gap:.75rem}
@c .cd-side .lbl{display:inline-block;align-self:flex-start;padding:.25rem .75rem;background:var(--st-a3);color:var(--st-on-a3);font:900 .875rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase}
@c .cd-side h2,@c h1.cd-t{font:900 clamp(2.25rem,3.4vw,3rem)/.9 var(--fp-disp);letter-spacing:-.02em;overflow-wrap:anywhere}
@c .cd-side .lede{font-size:1.125rem;font-style:normal;color:var(--st-ink)}
@c .sched{display:flex;flex-direction:column;gap:0}
@c .sched .row{display:grid;grid-template-columns:8.5rem minmax(0,1fr);align-items:center;gap:1rem 1.5rem;padding:1.25rem 0;border:0;border-top:2px solid var(--st-ink);background:transparent;cursor:default}
@c .sched .row:first-child{padding-top:1.25rem}
@c .sched .row:last-child{padding-bottom:1.25rem;border-bottom:2px solid var(--st-ink)}
@c .sched .t{justify-self:start;padding:0;background:transparent;color:var(--st-a3);font:900 clamp(1.75rem,3vw,2.5rem)/1 var(--fp-disp);letter-spacing:-.01em;font-variant-numeric:tabular-nums}
@c .sched .row:nth-child(2n) .t{color:var(--st-a1)}
@c .sched .rt b{color:var(--st-ink);font:900 clamp(1.5rem,3vw,2.5rem)/.95 var(--fp-disp);letter-spacing:-.01em;text-transform:uppercase}
@c .sched .rt small{display:block;margin-top:.375rem;color:var(--st-muted);font-size:1rem;font-style:normal}
@c .sched .meta{color:var(--st-ink);font:900 .9375rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase}
@c .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
@c .cd-sign{display:flex;flex-direction:column;align-items:flex-start;gap:.75rem;width:100%;max-width:none;margin:4rem 0 0;padding:3rem max(var(--gutter),calc(50% - 38rem));background:var(--st-a1);color:var(--st-on-a1);text-align:left}
@c .cd-sign svg{display:none}
@c .cd-sign b{color:var(--st-on-a1);font:900 clamp(2.5rem,8vw,7rem)/.88 var(--fp-disp);font-style:normal;letter-spacing:-.025em;text-transform:uppercase;overflow-wrap:anywhere}
@c .cd-sign span{color:var(--st-on-a1);font:900 1rem/1.2 var(--fp-disp);letter-spacing:.08em;text-transform:uppercase}
@c .cd-foot{width:100%;max-width:none;margin:0;padding:1.1rem max(var(--gutter),calc(50% - 38rem));background:var(--st-a2);color:var(--st-on-a2);font:900 1rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase}
@c .cd-choices{gap:1rem}
@c .cd-choice{padding:1.25rem;border:0;border-radius:0;background:transparent;box-shadow:inset 0 0 0 2px var(--st-ink);color:var(--st-ink)}
@c .cd-choice b{color:var(--st-ink);font:900 1.375rem/1 var(--fp-disp);text-transform:uppercase}
@c .cd-choice span{color:var(--st-muted)}
@c .cd-choice[aria-pressed=true]{background:var(--st-a3);box-shadow:none}
@c .cd-choice[aria-pressed=true] b,@c .cd-choice[aria-pressed=true] span{color:var(--st-on-a3)}
@c .fld .lbl{color:var(--st-ink);font:900 .9375rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase}
@c .inp{min-height:3.25rem;border:0;border-radius:0;background:var(--st-surface);box-shadow:inset 0 0 0 2px var(--st-ink);color:var(--st-ink);font-weight:600}
@c .acts .btn,@c .btn.lg{width:auto;min-height:3.5rem;padding:0 2rem}
@container (max-width:40rem){@st .app.cd[data-look] .cd-elinks{display:none}@st .app.cd[data-look] .cd-mono span{font-size:1.125rem}@st .app.cd[data-look] .fp-date{position:static;margin-top:1rem;transform:rotate(-2deg)}}
@container (max-width:56rem){@st .app.cd[data-look] .cd-ch{grid-template-columns:minmax(0,1fr);gap:1.5rem;padding-top:2.5rem}}
@container (max-width:36rem){@st .app.cd[data-look] .sched .row{grid-template-columns:minmax(0,1fr);gap:.5rem}@st .app.cd[data-look] .clock{grid-template-columns:repeat(2,minmax(0,1fr))}@st .app.cd[data-look] .clock b{font-size:clamp(3.5rem,22vw,6rem)}}
`

const fpBlogCSS = `
@st .app:has(.bp) .mn{padding:0 var(--gutter)}
@st .app:has(.bp) .tb nav a{font:900 .9375rem/1.2 var(--fp-disp)}
@st .app .sq{width:2.5rem;height:2.5rem;border:0;border-radius:0;background:transparent;box-shadow:inset 0 0 0 2px var(--st-on-a2);color:var(--st-on-a2)}
@st .app .sq:hover{background:var(--st-a3);color:var(--st-on-a3)}
@st .app .tbi{margin-left:auto}
@b{max-width:76rem}
@b .bh.fp-hero{display:flex;padding:2.5rem 0 2rem}
@b .bh .fp-sub .lede{display:block;margin:0;max-width:34rem;color:var(--st-ink);font:500 1.25rem/1.45 var(--font);letter-spacing:0}
@b .fr{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.5fr);gap:1.5rem;margin-top:0}
@b .fr .pl,@b .cards .pl,@b .ar>.pl,@b .fig .pl{border-radius:0}
@b .fr .ft{padding:1.75rem;background:var(--st-paper);color:var(--st-ink0);font-family:var(--font)}
@b .fr h2{max-width:none;color:var(--st-ink0);font:900 clamp(1.75rem,3.4vw,3rem)/.92 var(--fp-disp);letter-spacing:-.02em}
@b .fr .deck{max-width:none;margin-top:1rem;color:var(--st-paper2);font-size:1.125rem}
@b .fr .mr,@b .fr .mr *{color:var(--st-paper2)}
@b .fr .btn.chip{margin-top:1.5rem;min-height:2.75rem;background:var(--st-a1);color:var(--st-on-a1);box-shadow:none;font-size:1rem}
@b .mr{display:flex;align-items:center;gap:.75rem;margin-bottom:.75rem;color:var(--st-ink);font:800 .9375rem/1.2 var(--font)}
@b .mr .more{display:none}
@b .pg{padding-top:1.5rem}
@b .cnt2{color:var(--st-paper2);font:900 .875rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase}
@b .fr .sq{box-shadow:inset 0 0 0 2px var(--st-ink0);color:var(--st-ink0)}
@b .fr .sq:hover{background:var(--st-ink0);color:var(--st-paper)}
@b .idx{margin-top:4rem}
@b .stat{padding-bottom:1rem;border-bottom:2px solid var(--st-ink);color:var(--st-ink);font:900 .9375rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase}
@b .stat b{font:900 1.5rem/1 var(--fp-disp);color:var(--st-a3)}
@b .ctl{min-height:2.5rem;padding:0 1rem;border:0;border-radius:0;background:transparent;box-shadow:inset 0 0 0 2px var(--st-ink);color:var(--st-ink);font:900 .875rem var(--fp-disp);letter-spacing:.04em;text-transform:uppercase}
@b .cards{margin-top:2rem;gap:2rem 1.5rem;align-items:stretch}
@b .story{position:relative;overflow:hidden;border:0;border-radius:0;background:var(--st-paper);color:var(--st-ink0);cursor:default;-webkit-mask:var(--fp-notch);mask:var(--fp-notch)}
@b .story:nth-child(1){transform:rotate(-1.5deg)}
@b .story:nth-child(2){transform:rotate(2deg)}
@b .story:nth-child(3){transform:rotate(-1deg)}
@b .story .pl{order:-1;border:0;border-bottom:2px dashed var(--st-ink0);border-radius:0}
@b .story .mr{order:0;margin:1rem 1.25rem 0;color:var(--st-paper2)}
@b .story .mr *{color:var(--st-paper2)}
@b .story :is(h2,h3){order:1;max-width:none;margin:.5rem 1.25rem 0;padding-bottom:1.25rem;color:var(--st-ink0);font:900 1.5rem/.95 var(--fp-disp);letter-spacing:-.01em}
@b .story .deck{order:2;margin:0 1.25rem 1.25rem;color:var(--st-paper2)}
@b .bf{margin:5rem calc(50% - 50vw) 0;padding:1.5rem max(var(--gutter),calc(50vw - 38rem));border:0;background:var(--st-a1);color:var(--st-on-a1);font:900 1.125rem/1.2 var(--fp-disp);letter-spacing:.04em;text-transform:uppercase}
@b .bf>span,@b .bf a{color:var(--st-on-a1);font-weight:900}
@b.art .bf{margin-top:5rem}
@b .toc{position:static;height:auto;margin:1.5rem 0 2.5rem;padding:.75rem 1.25rem;border:0;background:var(--st-a3);color:var(--st-on-a3);font:900 .9375rem var(--fp-disp);letter-spacing:.04em;text-transform:uppercase}
@b .toc *{color:var(--st-on-a3)}
@b .ah{padding-top:0}
@b .ah h1{font:900 clamp(2.5rem,6vw,5.5rem)/.9 var(--fp-disp);letter-spacing:-.02em}
@b .ah .eyb{display:inline-block;padding:.25rem .75rem;border:0;background:var(--st-a3);color:var(--st-on-a3);font:900 .875rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase}
@b .ar{gap:2.5rem}
@b .copy p{font-size:1.125rem;line-height:1.6;color:var(--st-ink)}
@b .copy h2{font:900 clamp(1.75rem,3.4vw,2.75rem)/.95 var(--fp-disp);letter-spacing:-.015em}
@b .side>div{margin-bottom:1rem;padding:.75rem 0;border-top:2px solid var(--st-ink)}
@b .side dt{font:900 .875rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase;color:var(--st-ink)}
@b .side dd{color:var(--st-ink)}
@b .thr{max-width:none;margin-top:2rem}
@container (max-width:48rem){@st .app .bp .fr{grid-template-columns:minmax(0,1fr)}@st .app .bp .fr .ft{order:2}@st .app .bp .story:nth-child(n){transform:none}}
`

const fpPortfolioCSS = `
@p{max-width:76rem}
@st .app:has(.pf) .mn{padding:0 var(--gutter)}
@p .pfh.fp-hero{display:flex;padding:2.5rem 0 2rem}
@p .pfh .fp-sub .cnt{margin:0;max-width:34rem;color:var(--st-ink);font:500 1.25rem/1.45 var(--font)}
@p .work{gap:2rem 1.5rem}
@p .tile{display:flex;flex-direction:column;overflow:hidden;border:0;border-radius:0;background:var(--st-paper);color:var(--st-ink0);box-shadow:none;transition:transform .12s}
@p .tile:hover{transform:translate(0,-4px)}
@p .tile .pl,@p .tile>svg{border:0;border-bottom:2px dashed var(--st-ink0);border-radius:0}
@p .tile h2{margin:1rem 1.25rem 0;color:var(--st-ink0);font:900 1.5rem/.95 var(--fp-disp);letter-spacing:-.01em}
@p .tile p{margin:.25rem 1.25rem 0;color:var(--st-paper2);font-size:1rem}
@p .tile .stamp{align-self:flex-start;margin:.75rem 1.25rem 1.25rem;padding:.25rem .75rem;background:var(--st-a1);color:var(--st-on-a1);font:900 .875rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase}
@p .tile:nth-child(3n+2) .stamp{background:var(--st-a2);color:var(--st-on-a2)}
@p .tile:nth-child(3n+3) .stamp{background:var(--st-a3);color:var(--st-on-a3)}
@p .wd{padding:.5rem 1rem;border:0;border-radius:0;background:var(--st-a2);color:var(--st-on-a2);box-shadow:5px 5px 0 var(--st-ink);font:900 .9375rem/1.2 var(--fp-disp);letter-spacing:.04em;text-transform:uppercase}
@p .wd b{font-weight:900}
@p .pff{margin:3rem calc(50% - 50vw) 0;padding:2rem max(var(--gutter),calc(50vw - 38rem)) 1.5rem;border:0;background:var(--st-a1);color:var(--st-on-a1)}
@p .pff .fw text{fill:var(--st-on-a1);font-family:var(--fp-disp);font-weight:900;text-transform:uppercase}
@p .pff .fl{color:var(--st-on-a1);font:900 1rem var(--fp-disp);letter-spacing:.04em;text-transform:uppercase}
@p .pff :is(a,p,span,small,div){color:var(--st-on-a1)}
@p .hero-plate,@p .pair>.pl,@p .pair>svg{overflow:hidden;border:0;border-radius:0}
@p .facts{gap:1rem}
@p .facts>div{padding:1rem 0;border:0;border-top:2px solid var(--st-ink);border-radius:0;background:transparent}
@p .facts dt{color:var(--st-ink);font:900 .875rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase}
@p .facts dd{color:var(--st-ink);font:900 1.375rem/1.1 var(--fp-disp);text-transform:uppercase}
@p .tags li{padding:.25rem .75rem;border:0;border-radius:0;background:var(--st-a3);color:var(--st-on-a3);font:900 .875rem/1.2 var(--fp-disp);letter-spacing:.04em;text-transform:uppercase}
@p .pair{gap:1.5rem}
@p .dsc .cnt{color:var(--st-ink)}
`

const fpGameCSS = `
@a .page[data-layout^=game] .ph{padding-bottom:1.25rem;border-bottom:2px solid var(--st-ink)}
@a .page[data-layout^=game] .ph h1{font:900 clamp(2.25rem,5vw,4.5rem)/.9 var(--fp-disp);letter-spacing:-.02em}
@a .page[data-layout^=game] .ph .eyb{display:inline-block;padding:.25rem .75rem;background:var(--st-a3);color:var(--st-on-a3);font:900 .875rem/1.2 var(--fp-disp);letter-spacing:.06em;text-transform:uppercase}
@a .page[data-layout^=game] .ph .sub{color:var(--st-ink);font-size:1.125rem}
@a .bar{height:1rem;border-radius:0;background:var(--st-surface);box-shadow:inset 0 0 0 2px var(--st-ink)}
@a .bar i{border-radius:0;background:var(--st-a1)}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-ink);font:900 .875rem/1.2 var(--fp-disp);letter-spacing:.08em;text-transform:uppercase}
@a .gm .board{gap:.75rem}
@a .cell{border:0;border-radius:0;background:var(--st-surface);box-shadow:inset 0 0 0 2px var(--st-ink);transition:transform .12s}
@a .cell:hover{background:var(--st-a2)}
@a .cell:active{transform:translate(3px,3px)}
@a .cell.lit{background:var(--st-a1);box-shadow:5px 5px 0 var(--st-ink)}
@a .hud .row,@a .ctl .rows .row{padding:.75rem 0;border:0;border-top:2px solid var(--st-ink);background:transparent}
@a .hud .big{font:900 clamp(2.5rem,5vw,4rem)/.9 var(--fp-disp);letter-spacing:-.03em;color:var(--st-a3)}
@a .rank{color:var(--st-a1);font:900 1.125rem/1 var(--fp-disp)}
@a .gcab{border:0;background:var(--st-surface);box-shadow:inset 0 0 0 2px var(--st-ink)}
@a .gbg,@a .ghud,@a .gstage{border-color:var(--st-line);background:var(--st-surface)}
@a .gbar{border:0;background:var(--st-surface);box-shadow:inset 0 0 0 2px var(--st-ink)}
@a .gbar i{background:var(--st-a1)}
@a .gtit h1{font:900 2.5rem/.9 var(--fp-disp)}
`
