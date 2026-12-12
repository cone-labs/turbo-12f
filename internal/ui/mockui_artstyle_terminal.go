package ui

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Terminal and CRT, drawn after design/mock-references/art-styles.md section 4.6 and its proof page terminal.html: phosphor green on a
// green-black ground, monospace everywhere, one framed window with a title bar of three outlined squares, commands as section markers
// ("$ ls -l"), tables with a permission column, a [ bracketed ] amber action, scanlines and a vignette, and one blinking caret.
//
// The project's own colours: the phosphor is the project's green when it has one (else the recipe's green), the action takes the hue of
// the project's Primary (else amber), and every colour goes through the guards. The ground is dark only; the validator refuses a light one.

func init() {
	registerStyle(artStyle{
		ID:     "terminal",
		Tokens: tmTokens,
		CSS:    tmCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   tmLandingHero,
			"shop":      tmShopHero,
			"countdown": tmCountdownHero,
			"blog":      tmBlogHero,
			"portfolio": tmPortfolioHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "not the style's: the shop's calm flavour and the blog's paper flavour draw their own chrome (pager, filter chevrons, newsletter go-arrow) that the house look draws as other flavours; the style hides what it can and adds no arrow of its own",
			slopTilt:   "not the style's: the product drawings and the plate art carry rotated shapes in the template's own inline SVG; the style's CSS tilts nothing",
		},
	})
}

var tmScopes = map[string]string{
	"a": "@st .app",
	"s": "@st .app.shop[data-flavour]",
	"c": "@st .app.cd[data-look]",
	"b": "@st .app .bp",
	"p": "@st .app .pf",
	"d": "@st .app[data-shell]",
	"x": "@st .app.px",
}

var tmScopeRe = regexp.MustCompile(`@([asbcpdx])([ {,.:\[])`)

func tmCSS(c *mockCtx) string {
	css := tmBaseCSS + tmLandingCSS + tmShopCSS + tmCountdownCSS + tmContentCSS + tmAppCSS
	css = strings.ReplaceAll(css, "{{N}}", fmt.Sprint(len(c.scr.Items)))
	css = strings.ReplaceAll(css, "{{MONO}}", fontStacks["mono"])
	css = strings.ReplaceAll(css, "{{SCAN}}", scanlines(.22))
	return tmScopeRe.ReplaceAllStringFunc(css, func(m string) string { return tmScopes[m[1:2]] + m[2:] })
}

// tmSlug is a name as a shell would write it: lower case, words joined by hyphens.
func tmSlug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r > 127 && r != '·' && r != '—' && r != '–' {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		} else {
			dash = true
		}
	}
	return b.String()
}

// ---------- tokens ----------

func tmHueOf(hex string) (h, s float64) {
	h, s, _ = hslOf(hex)
	return h * 360, s
}

// tmTokens is the CRT: a green-black ground, a phosphor from the project's green (else the recipe's), pale-green ink, an action in the
// hue of the project's Primary (else amber) and a status red for failures. Every colour is fitted to hold its ratio on both grounds.
func tmTokens(th rolecontext.MockTheme) styleTokens {
	const greenLo, greenHi = 72.0, 180.0
	ph := 135.0
	for _, hex := range []string{th.Primary, th.Secondary, th.Accent} {
		if h, s := tmHueOf(hex); s >= .3 && h >= greenLo && h <= greenHi {
			ph = h
			break
		}
	}
	act := 41.0
	if h, s := tmHueOf(th.Primary); s >= .3 && (h < greenLo || h > greenHi) {
		act = h
	}
	hsl := func(h, s, l float64) string { return hexOfHSL(math.Mod(h+360, 360)/360, s, l) }
	t := styleTokens{
		Bg:      hsl(ph, .32, .035),
		Surface: hsl(ph, .30, .065),
	}
	t.Ink = holdOn(hsl(ph, .78, .86), 9, t.Bg, t.Surface)
	t.Muted = holdOn(hsl(ph, .46, .62), 6.5, t.Bg, t.Surface)
	t.Line = holdOn(hsl(ph, .40, .50), 4.5, t.Bg, t.Surface)
	phosphor := holdOn(hsl(ph, 1, .72), 9, t.Bg, t.Surface)
	amber := holdOn(hsl(act, 1, .56), 7, t.Bg, t.Surface)
	t.Action, t.A1, t.A2, t.A3, t.Link = amber, phosphor, amber, t.Ink, phosphor
	t.Extra = map[string]string{
		"ph":  phosphor,
		"dim": holdOn(hsl(ph, .35, .20), 1.2, t.Bg),
		"bad": holdOn(hsl(4, .95, .66), 6, t.Bg, t.Surface),
	}
	t = t.finish()
	t.Extra["on-bad"] = labelOn(t.Extra["bad"])
	return t
}

// ---------- the project's own words in the hero ----------

var tmArt = [4]string{
	"    ______\n   /\\     \\\n  /  \\     \\\n /    \\_____\\\n \\    /     /\n  \\  /     /\n   \\/_____/",
	" .------------.\n | >_         |\n |            |\n |  ::::::::  |\n '------------'\n   /________\\",
	"       /\\\n      /  \\    /\\\n     /    \\  /  \\\n    /  /\\  \\/    \\\n   /  /  \\       /\\\n  /__/____\\_____/__\\",
	"  .----------.\n /          /|\n'----------' |\n|  ::::::  | '\n|          |/\n'----------'",
}

// tmCmd is a prompt line. The command is chrome made from the project's own words; a screen reader skips it.
func tmCmd(cmd string) string {
	return `<p class="tm-cmd" aria-hidden="true">` + esc(cmd) + `</p>`
}

// tmFetch is the neofetch-style plate: an ASCII drawing chosen by the project's name, and beside it the project's name, its eyebrow and
// the titles of its items, each on one line.
func tmFetch(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<div class="tm-fetch"><pre class="tm-art" aria-hidden="true">` + esc(tmArt[seedPick(brandSeed(c.spec.Brand), "art", len(tmArt))]) + `</pre><ul>`)
	slug := tmSlug(c.spec.Brand)
	fmt.Fprintf(&b, `<li class="who">%s</li><li class="rule" aria-hidden="true"></li>`, esc(slug))
	if s.Eyebrow != "" {
		fmt.Fprintf(&b, `<li>%s</li>`, esc(s.Eyebrow))
	}
	for i, it := range s.Items {
		if i == 4 {
			break
		}
		fmt.Fprintf(&b, `<li aria-hidden="true">%s</li>`, esc(it.Title))
	}
	b.WriteString(`</ul></div>`)
	return b.String()
}

func tmLandingHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="lp-hero tm-hero" data-k="hero">` + tmCmd("cat /etc/motd"))
	fmt.Fprintf(&b, `<h1 class="display">%s</h1>%s`, esc(s.Headline), pText(s.Tagline, "lede"))
	if s.Cta != "" {
		b.WriteString(tmCmd(tmSlug(c.spec.Brand) + " --" + tmSlug(s.Cta)))
	}
	b.WriteString(c.ctaButton("lg") + tmFetch(c) + `</header>`)
	if len(s.Items) > 0 {
		b.WriteString(tmCmd("ls -l"))
	}
	return b.String()
}

// tmShopHero opens the shelf as a shell would: the headline as output, the line, the link to the cart (the house look's one action here,
// kept as a link), and the command that lists the shelf.
func tmShopHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="sp tm-sp" data-k="header">` + tmCmd("cat motd") + `<div class="hd">`)
	fmt.Fprintf(&b, `<div class="ttl"><h1>%s</h1></div>`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="sub">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(`</div>`)
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(c.screenLink("link tm-go", cart, esc(s.Cta)))
		} else {
			fmt.Fprintf(&b, `<span class="link tm-go">%s</span>`, esc(s.Cta))
		}
	}
	b.WriteString(`</header>`)
	if len(s.Items) > 0 {
		b.WriteString(tmCmd("ls -l " + tmSlug(s.Name) + "/"))
	}
	return b.String()
}

// tmBar is a progress bar of hash marks: how much of the last year before the date has gone.
func tmBar(c *mockCtx, t time.Time) string {
	const width = 24
	days := t.Sub(c.now).Hours() / 24
	done := int(math.Round((1 - math.Min(math.Max(days, 0), 365)/365) * width))
	return `<p class="tm-bar" aria-hidden="true">[` + strings.Repeat("#", done) + strings.Repeat(".", width-done) + `]</p>`
}

// tmCountdownHero is the masthead: the date as a command, the headline as output, and the clock as large mono numerals with colons.
func tmCountdownHero(c *mockCtx) string {
	s := c.scr
	l, t := c.cdLook(), c.countdownTarget()
	h1, ledes := c.cdNames()
	date := t.Format("2 January 2006")
	var b strings.Builder
	b.WriteString(`<header class="cd-mast tm-cd" data-k="hero">` + tmCmd("date --until "+tmSlug(s.Headline)))
	if s.Eyebrow != "" {
		fmt.Fprintf(&b, `<p class="lbl tm-lbl">%s</p>`, esc(s.Eyebrow))
	}
	b.WriteString(h1)
	where := ""
	if place(s.Tagline) {
		where = ` · ` + esc(s.Tagline)
	}
	fmt.Fprintf(&b, `<p class="cd-date">%s%s</p>`, esc(date), where)
	for _, lede := range ledes {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(lede))
	}
	b.WriteString(c.cdClock(l, t) + tmBar(c, t))
	if len(s.Items) > 0 {
		b.WriteString(`<a class="cd-begin" href="#schedule">Begin</a>`)
	}
	b.WriteString(`</header>`)
	return b.String()
}

// tmBlogHero is the index opening: `ls posts/`, the headline as output and its line; the house look's one ghost action stays where it
// is drawn when no featured post carries it.
func tmBlogHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="bh tm-bh" data-k="header">` + tmCmd("cat motd"))
	if s.Eyebrow != "" {
		fmt.Fprintf(&b, `<p class="eyb tm-eyb">%s</p>`, esc(s.Eyebrow))
	}
	fmt.Fprintf(&b, `<h1>%s</h1>`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(s.Tagline))
	}
	if featured := blogFlavour(c.spec.Mood) == flPaper && len(s.Items) >= 3; !featured && s.Cta != "" {
		fmt.Fprintf(&b, `<div class="acts-row"><button type="button" class="btn ghost chip">%s</button></div>`, esc(s.Cta))
	}
	b.WriteString(`</header>`)
	return b.String()
}

// tmPortfolioHero is the work page's opening: `tree` as the command, the headline, the line and the house look's ghost action.
func tmPortfolioHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="pfh tm-pfh" data-k="header">` + tmCmd("cat motd"))
	if s.Eyebrow != "" {
		fmt.Fprintf(&b, `<p class="eyb tm-eyb">%s</p>`, esc(s.Eyebrow))
	}
	fmt.Fprintf(&b, `<h1 class="display">%s</h1><div class="pfd">`, esc(s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="cnt">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(ghostIf(s.Cta) + `</div></header>`)
	return b.String()
}

// ---------- the skin ----------

const tmBaseCSS = `
@st{--font:{{MONO}};--ui:var(--font);--r:0;--r-sm:0;--on-p:var(--st-on-action);--field:var(--st-bg);--glass:transparent;--tm-glow:0 0 8px color-mix(in srgb,var(--st-ph) 35%,transparent);--tm-glow-a:0 0 8px color-mix(in srgb,var(--st-action) 35%,transparent);--tm-dash:1px dashed var(--st-dim);color-scheme:dark;background:var(--st-bg);color:var(--st-ink);font:400 1rem/1.6 var(--font);text-shadow:var(--tm-glow);-webkit-font-smoothing:antialiased}
@st::before{content:"";position:fixed;inset:0;z-index:60;pointer-events:none;background:{{SCAN}}}
@st *,@st *::before,@st *::after{border-radius:0!important}
@a{position:relative;width:calc(100% - 2rem);max-width:72rem;min-height:0;margin:1rem auto 2rem;border:1px solid var(--st-line);background:var(--st-surface);box-shadow:0 0 0 1px #000,0 0 18px color-mix(in srgb,var(--st-ph) 16%,transparent);overflow:clip}
@a a:focus-visible,@a button:focus-visible,@a summary:focus-visible,@a input:focus-visible{outline:2px dashed var(--st-ph);outline-offset:3px}
@a h1,@a h2,@a h3{font-family:var(--font);font-weight:700;color:var(--st-ph);text-wrap:balance}
@a h1{font-size:clamp(2.25rem,1rem + 5.4vw,5rem);line-height:1;letter-spacing:-.04em;text-transform:lowercase;overflow-wrap:anywhere}
@a h1::after{content:"_"}
@a h2{letter-spacing:-.02em}
@a h2::before{content:"## ";color:var(--st-muted)}
@a h3{color:var(--st-ink);letter-spacing:-.01em}
@a .lede,@a .sub,@a .cnt{color:var(--st-ink);font-family:var(--font);font-style:normal}
@a .eyb,@a .lbl{color:var(--st-muted);font-family:var(--font);font-weight:400;font-style:normal;letter-spacing:0;text-transform:none}
@a a{text-decoration-thickness:1px;text-underline-offset:3px}
@a .price,@a .num{font-family:var(--font);font-weight:700;font-variant-numeric:tabular-nums}
@a .tm-cmd{margin:1.5rem 0 0;padding:0;min-height:0;color:var(--st-ink);font-size:1rem;line-height:1.5}
@a .tm-cmd::before{content:"$ ";color:var(--st-ph)}
@a .tb{position:static;display:flex;flex-wrap:wrap;align-items:center;gap:.25rem 1rem;height:auto;min-height:0;padding:.5rem 1rem;overflow:visible;mask:none;animation:none;border:0;border-bottom:1px solid var(--st-line);background:transparent;color:var(--st-muted);font-size:.875rem}
@a .tb::before{content:"";flex:none;width:.65rem;height:.65rem;margin-right:2.5rem;border:1px solid var(--st-muted);box-shadow:1.15rem 0 0 -1px var(--st-surface),1.15rem 0 0 0 var(--st-muted),2.3rem 0 0 -1px var(--st-surface),2.3rem 0 0 0 var(--st-muted);order:-2}
@a .tb .brand,@a .brand{order:-1;gap:0;padding:0;background:none;color:var(--st-muted);font:400 .875rem/1.4 var(--font);letter-spacing:0}
@a .brand i{display:none}
@a .brand span,@a .tb .brand span{font:400 .875rem/1.4 var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@a .brand span::after{content:":~";color:var(--st-muted)}
@a .tb nav{display:flex;flex:1;flex-wrap:wrap;gap:.25rem 1rem;justify-content:flex-end;min-width:0;overflow:visible;mask:none}
@a .tb nav a{height:auto;padding:0;border:0;background:none;color:var(--st-muted);font:400 .875rem/1.4 var(--font);text-decoration:none;box-shadow:none}
@a .tb nav a:hover{color:var(--st-ink);text-decoration:underline}
@a .tb nav a.on{color:var(--st-ph)}
@a .tb nav a.on::before,@a .tb nav a.on::after{display:inline;position:static;width:auto;height:auto;background:none;opacity:1;transform:none}
@a .tb nav a.on::before{content:"["}
@a .tb nav a.on::after{content:"]"}
@a .btn{display:inline-flex;align-items:center;justify-content:center;height:auto;min-height:0;padding:.7rem 1.25rem;border:1px solid var(--st-action);background:transparent;color:var(--st-action);font:700 1rem/1.3 var(--font);letter-spacing:0;text-transform:none;text-shadow:var(--tm-glow-a);box-shadow:none;white-space:normal;text-align:center;transition:none}
@a .btn::before{content:"[\00a0"}
@a .btn::after{content:"\00a0]"}
@a .btn svg,@a .link svg{display:none}
@a .btn:hover{background:var(--st-action);color:var(--st-on-action);filter:none;text-shadow:none}
@a .btn.ghost,@a .btn.chip{border-color:var(--st-muted);color:var(--st-ink);text-shadow:var(--tm-glow)}
@a .btn.ghost:hover,@a .btn.chip:hover{background:var(--st-muted);color:var(--st-bg)}
@a .link{color:var(--st-ink);font-weight:400;text-decoration:underline}
@a .link:hover{color:var(--st-ph)}
@a .sq,@a .ctl,@a .tf,@a .inp,@a .qty,@a .lq,@a .nlf,@a .pill span{border:1px solid var(--st-line);background:var(--st-bg);color:var(--st-ink);font-family:var(--font);box-shadow:none}
@a ::selection{background:var(--st-ph);color:var(--st-bg);text-shadow:none}
@media (prefers-reduced-motion:no-preference){
@st .tm-hero h1::after,@st .tm-sp h1::after,@st .tm-cd h1::after,@st .tm-bh h1::after,@st .tm-pfh h1::after{animation:tm-blink 1.1s steps(1) infinite}
@keyframes tm-blink{50%{opacity:0}}
}
@media (prefers-contrast:more){@st{text-shadow:none}@st *{text-shadow:none!important}@st::before{display:none}}
@media (forced-colors:active){@a .btn{border:1px solid ButtonText}}
`

const tmLandingCSS = `
@a .lp-mn{padding:0}
@a .lp{max-width:none}
@a .lp>*{margin-left:0;margin-right:0}
@a .tm-hero{display:flex;flex-direction:column;align-items:flex-start;gap:0;padding:.5rem 0 1rem}
@a .tm-hero .tm-cmd:first-child{margin-top:1.25rem}
@a .tm-hero h1{margin:1.25rem 0 .75rem;max-width:20ch;font-size:clamp(2.5rem,1rem + 6.6vw,5.25rem)}
@a .tm-hero .lede{max-width:40rem;font-size:1.0625rem}
@a .tm-hero .btn{margin-top:1.25rem}
@a .tm-fetch{display:flex;align-items:center;gap:1.5rem;max-width:100%;margin-top:1.5rem;color:var(--st-ph)}
@a .tm-art{margin:0;overflow:hidden;color:var(--st-ph);font:400 clamp(.6875rem,1.6vw,.875rem)/1.15 var(--font);white-space:pre}
@a .tm-fetch ul{min-width:0;list-style:none;color:var(--st-muted);font-size:.875rem;line-height:1.5}
@a .tm-fetch li{overflow:hidden;white-space:nowrap;text-overflow:ellipsis}
@a .tm-fetch .who{color:var(--st-ph);font-weight:700}
@a .tm-fetch .rule{height:0;margin:.2rem 0 .3rem;border-top:var(--tm-dash)}
@a .lp>.tm-cmd{margin-top:2rem}
@a .points{display:block;margin-top:.75rem}
@a .points::before{content:"total {{N}}";display:block;color:var(--st-muted);font-size:.875rem;padding-bottom:.25rem}
@a .pt:nth-child(n){display:grid;grid-template-columns:8ch minmax(0,1fr);gap:0 1.5rem;align-items:baseline;min-height:0;padding:.6rem 0;border:0;border-bottom:var(--tm-dash);background:transparent;box-shadow:none;cursor:default}
@a .pt:first-child{border-top:var(--tm-dash)}
@a .pt .idx{grid-row:1/3;color:var(--st-muted);font-size:0;line-height:0}
@a .pt .idx::before{content:"-rw-r--";font-size:.875rem;line-height:1.6;color:var(--st-muted)}
@a .pt h3{grid-column:2;margin:0;color:var(--st-ink);font-size:1rem;font-weight:700}
@a .pt p{grid-column:2;margin:0;padding:0;color:var(--st-muted);font-size:.9375rem}
@a .plans{margin-top:.75rem;gap:1.25rem}
@a .plan{position:relative;display:flex;flex-direction:column;align-items:flex-start;gap:.5rem;min-height:0;padding:1rem 1.125rem;border:1px solid var(--st-line);background:transparent;box-shadow:none;cursor:default}
@a .plan:nth-child(n){background:transparent}
@a .plan h3{color:var(--st-ph);font-size:1rem}
@a .plan .price{margin-top:.25rem;color:var(--st-ink);font-size:2.25rem;line-height:1.1;letter-spacing:-.03em}
@a .plan .per{display:inline;color:var(--st-muted);font-size:.9375rem}
@a .plan p{margin:0 0 auto;color:var(--st-muted)}
@a .plan .btn{margin-top:.75rem}
@a .plans .plan:nth-child(2):nth-last-child(2){border-color:var(--st-action);box-shadow:inset 0 0 0 1px var(--st-action)}
@a .plans .plan:nth-child(2):nth-last-child(2) h3{color:var(--st-action)}
@a .lp-head{padding:1rem 0 .5rem}
@a .lp-head h1{margin-top:.5rem}
@a .lp-head .lede{max-width:40rem}
@a .lp-fw{padding:0}
@a .lp-foot{max-width:none}
@a .lp-end{display:grid;grid-template-columns:minmax(0,3fr) minmax(0,2fr);gap:1.25rem;margin-top:2rem}
@a .lp-el,@a .lp-er{display:flex;flex-direction:column;gap:1.25rem}
@a .lp-big{padding:0;border:0;background:none}
@a .lp-big h2{max-width:16ch;font-size:clamp(1.5rem,2vw + 1rem,2.5rem);line-height:1.1}
@a .lp-big h2::before{content:"$ ";color:var(--st-ph)}
@a .lp-cta{padding:0;border:0;background:none}
@a .lp-cta .lpb{position:static;display:inline-flex;min-height:0;padding:.7rem 1.25rem;border:1px solid var(--st-action);background:transparent;color:var(--st-action);font:700 1rem/1.3 var(--font);text-shadow:var(--tm-glow-a)}
@a .lp-cta .lpb::before{content:"[\00a0"}
@a .lp-cta .lpb::after{content:"\00a0]";position:static;width:auto;height:auto;background:none;border:0}
@a .lp-cta .lpb:hover{background:var(--st-action);color:var(--st-on-action);text-shadow:none}
@a .lp-cta svg,@a .lp-art,@a .lp-cta .ic{display:none}
@a .lp-links{display:flex;flex-direction:column;gap:.75rem;padding:1rem 0 0;border:0;border-top:var(--tm-dash);background:none}
@a .lp-links nav{display:flex;flex-wrap:wrap;gap:.25rem 1.25rem}
@a .lp-links nav a,@a .lp-foot nav a{color:var(--st-muted);font-size:.9375rem;text-decoration:none;padding:0;border:0;background:none}
@a .lp-links nav a.on,@a .lp-foot nav a.on{color:var(--st-ph)}
@a .lp-foot>.lp-links{flex-direction:row;align-items:center;justify-content:space-between;margin-top:2rem}
@a .lp-fine{margin:0;padding:.75rem 0 0;color:var(--st-muted);font-size:.875rem}
@a .lp-tb .tbr{margin-left:0}
@a .lp-tb .tbr{display:none}
@a .lp-tb .lp-next{padding:0;min-height:0;border:0;box-shadow:none;background:none;color:var(--st-action);font:700 .875rem/1.4 var(--font);text-decoration:none}
@a .lp-tb .lp-next::before{content:"[\00a0"}
@a .lp-tb .lp-next::after{content:"\00a0]"}
@a .lp-mn,@a .lp-fw,@a .tm-hero{padding-left:clamp(1rem,3vw,1.75rem);padding-right:clamp(1rem,3vw,1.75rem)}
@a .lp-mn .lp>.tm-cmd,@a .lp-mn .lp>.points,@a .lp-mn .lp>.plans,@a .lp-mn .lp>.lp-head{margin-left:clamp(1rem,3vw,1.75rem);margin-right:clamp(1rem,3vw,1.75rem)}
@a .lp-mn{padding-left:0;padding-right:0}
@a .lp-mn .lp>.tm-hero{padding-left:clamp(1rem,3vw,1.75rem);padding-right:clamp(1rem,3vw,1.75rem)}
@a .lp-foot{padding-bottom:1rem}
@container (max-width:50rem){@st .app .lp-end{grid-template-columns:minmax(0,1fr)}@st .app .pt{grid-template-columns:minmax(0,1fr)}@st .app .pt .idx{display:none}@st .app .pt h3,@st .app .pt p{grid-column:1}}
@media (max-width:40rem){@st .app .tm-fetch{gap:1rem}@st .app .tm-art{font-size:.5625rem}@st .app .lp-tb nav{display:none}@st .app .lp-tb .tbr{display:block;margin-left:auto}}
`

const tmShopCSS = `
@s .ann{min-height:0;padding:.25rem 1rem;background:transparent;color:var(--st-muted);border-bottom:1px solid var(--st-dim);font-size:.875rem;text-align:left}
@s .ann p{margin:0}
@s .ann p::before{content:"# ";color:var(--st-ph)}
@s .sh{display:flex;flex-wrap:wrap;align-items:center;gap:.25rem 1rem;width:auto;max-width:none;min-height:0;margin:0;padding:.5rem 1rem;border:0;border-bottom:1px solid var(--st-line);background:transparent;position:static}
@s .sh::before{content:"";flex:none;width:.65rem;height:.65rem;margin-right:2.5rem;border:1px solid var(--st-muted);box-shadow:1.15rem 0 0 -1px var(--st-surface),1.15rem 0 0 0 var(--st-muted),2.3rem 0 0 -1px var(--st-surface),2.3rem 0 0 0 var(--st-muted)}
@s .bg,@s .sh .srch,@s .sh .ico{display:none}
@s .wm{order:0;padding:0;color:var(--st-muted);font:400 .875rem/1.4 var(--font);letter-spacing:0;text-transform:none;text-align:left}
@s .wm::after{content:":~"}
@s .sh nav{flex:1;margin:0;padding:0;justify-content:flex-end;gap:.25rem 1rem;max-width:none;overflow:visible;mask:none;animation:none}
@s .sh nav a{padding:0;color:var(--st-muted);font:400 .875rem/1.4 var(--font);letter-spacing:0;text-transform:none;text-decoration:none}
@s .sh nav a:hover{color:var(--st-ink);text-decoration:underline}
@s .sh nav a[aria-current]{color:var(--st-ph)}
@s .sh nav a[aria-current]::before{content:"["}
@s .sh nav a[aria-current]::after{content:"]"}
@s .tools{margin:0}
@s .cartl{padding:0;color:var(--st-action);font:700 .875rem/1.4 var(--font);text-decoration:none}
@s .bag{width:auto;height:auto;display:inline-flex;gap:.25rem;align-items:center}
@s .bag svg{display:none}
@s .bag::before{content:"cart"}
@s .bag b{position:static;display:inline;min-width:0;width:auto;height:auto;padding:0;background:none;color:var(--st-action);font-weight:700}
@s .bag b::before{content:"("}
@s .bag b::after{content:")"}
@s .cartl .sr{position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0 0 0 0)}
@s .sx{width:auto;max-width:none;padding:0 clamp(1rem,3vw,1.75rem)}
@s .tm-sp{display:flex;flex-direction:column;align-items:flex-start;gap:0;padding:.5rem 0 0;text-align:left}
@s .tm-sp .tm-cmd:first-child{margin-top:1.25rem}
@s .tm-sp .hd{max-width:46rem;margin-top:1.25rem}
@s .sp h1{font-weight:700;max-width:16ch;font-size:clamp(2.25rem,1rem + 5vw,4.5rem)}
@s .sp .sub{max-width:40rem;margin:.5rem 0 0;color:var(--st-ink);font-size:1.0625rem}
@s .tm-go{display:inline-flex;margin-top:1.25rem;padding:.7rem 1.25rem;border:1px solid var(--st-action);color:var(--st-action);font:700 1rem/1.3 var(--font);text-decoration:none;text-shadow:var(--tm-glow-a)}
@s .tm-go::before{content:"[\00a0"}
@s .tm-go::after{content:"\00a0]"}
@s a.tm-go:hover{background:var(--st-action);color:var(--st-on-action);text-shadow:none}
@s .tbar{min-height:0;margin:1.25rem 0 .75rem;padding:.5rem 0;gap:.5rem 1rem;border-block:var(--tm-dash);color:var(--st-muted);font-size:.875rem}
@s .tf{padding:.25rem .75rem;font-size:.875rem}
@s .lb,@s .cnt{color:var(--st-muted)}
@s{display:flex;flex-direction:column}
@s .ann{order:1}
@s>.mn{order:2}
@s>.sf{order:3}
@s .shelf{display:block;margin-top:.5rem}
@s .product{position:relative;display:grid;grid-template-rows:none;grid-row:auto;justify-self:stretch;width:auto;grid-template-columns:8ch minmax(0,14rem) minmax(0,1fr) 5rem 11rem;align-items:baseline;gap:.25rem 1.5rem;padding:.7rem 0;border:0;border-bottom:var(--tm-dash);background:transparent;overflow:visible;box-shadow:none;text-align:left;cursor:default}
@s .product::before{content:"-rw-r--";color:var(--st-muted);font-size:.875rem}
@s .product>*{grid-row:auto;margin-inline:0}
@s .product>.plate{display:none}
@s .product>h3{margin:0;max-width:none;color:var(--st-ph);font-size:1rem;font-weight:700;letter-spacing:0;text-transform:none}
@s .product>.t{display:block;margin:0;color:var(--st-muted);font-size:.9375rem}
@s .product>.cost{margin:0;text-align:right;font-size:1rem}
@s .product>footer{margin:0;padding:0}
@s .product>footer .btn{width:100%;min-height:0;padding:.2rem .5rem;font-size:.875rem}
@s .badge{position:static;order:5;padding:0 .5rem;border:1px solid var(--st-action);background:transparent;color:var(--st-action);font-size:.75rem;font-weight:700}
@s .cost .price{font-size:1rem;color:var(--st-ink)}
@s .cost .per,@s .cost .was{color:var(--st-muted);font-size:.875rem}
@s .qa{display:none}
@s .sf{width:auto;max-width:none;margin:2rem 0 0;padding:0 clamp(1rem,3vw,1.75rem) 1rem;border-top:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@s .fg{padding:1.5rem 0;gap:1.5rem;border:0}
@s .fh{margin:0 0 .5rem;color:var(--st-ph);font:700 1rem/1.4 var(--font);letter-spacing:0;text-transform:none}
@s .fh::before{content:"## ";color:var(--st-muted)}
@s .fc,@s .fs,@s .fsub{color:var(--st-muted);font-size:.9375rem}
@s .fc a{color:var(--st-muted)}
@s .fs{border-top:var(--tm-dash);padding-top:.75rem}
@s .nl,@s .nlf{letter-spacing:0;text-transform:none}
@s .nlf{padding:.5rem .75rem;color:var(--st-muted)}
@s .nlf .go{display:none}
@s .pdx{max-width:none;padding:.5rem 0 0;gap:1.5rem}
@s .gal{padding:0;border:0;gap:.75rem}
@s .gal .plate,@s .gal .plate.pa{border:1px solid var(--st-line);background:var(--st-bg);overflow:hidden}
@s .plate svg{filter:url(#st-duotone) brightness(.6)}
@s .info{padding:0;gap:.75rem;border:0;background:none}
@s .info h1{font-size:clamp(2rem,1rem + 3.4vw,3.25rem)}
@s .info .eyb{color:var(--st-muted);font-size:.9375rem}
@s .pdx .cost{font-size:1.5rem}
@s .price.big{font-size:2rem}
@s .opt .lbl,@s .ql{color:var(--st-muted)}
@s .pill span{min-height:0;padding:.25rem .75rem}
@s .pill:has(input:checked) span{background:var(--st-ph);border-color:var(--st-ph);color:var(--st-bg);text-shadow:none}
@s .qty,@s .lq{min-height:0}
@s .buyrow{gap:1rem}
@s .buyrow .btn.ghost{border-color:var(--st-muted)}
@s .accs{border-top:var(--tm-dash)}
@s .acc{border-color:var(--st-dim)}
@s .acc summary{font-weight:700}
@s .acc p{color:var(--st-muted)}
@s .dv{border-color:var(--st-dim)}
@s .rel{max-width:none}
@s .rel h2{font-size:1.25rem}
@s .rcs{gap:1rem}
@s .rc{padding:.5rem;border:1px solid var(--st-dim);background:transparent;box-shadow:none}
@s .rc h3{margin:.5rem 0 0;font-size:1rem}
@s .cartpg .sp{padding:.5rem 0 0}
@s .cartx{gap:1.5rem}
@s .lines{display:block;margin:0;padding:0;border:0}
@s .th{border-bottom:1px solid var(--st-line);color:var(--st-muted);font-size:.875rem;letter-spacing:0;text-transform:none}
@s .line{padding:.75rem 0;border:0;border-bottom:var(--tm-dash);background:transparent;box-shadow:none}
@s .line:last-child{border-bottom:var(--tm-dash)}
@s .line .plate{border:1px solid var(--st-line);background:var(--st-bg)}
@s .line .rt b{color:var(--st-ph);font-size:1rem}
@s .line .lu,@s .line .lu .price{color:var(--st-muted)}
@s .rm{border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@s .sumpanel{position:static;width:auto;justify-self:stretch;align-self:start;gap:.75rem;padding:1rem 1.125rem;border:1px solid var(--st-line);background:var(--st-bg);text-align:left}
@s .sumtot{justify-content:space-between}
@s .sumtot span,@s .sumtot b{font-size:1.125rem;font-weight:700;color:var(--st-ink)}
@s .sumpanel .btn{width:100%}
@s .note{color:var(--st-muted);font-size:.875rem}
@media (max-width:48rem){@st .app.shop[data-flavour] .product{grid-template-columns:minmax(0,1fr) auto;gap:.125rem 1rem}@st .app.shop[data-flavour] .product::before{display:none}@st .app.shop[data-flavour] .product>.t{grid-column:1/-1;order:3}@st .app.shop[data-flavour] .product>footer{grid-column:1/-1;order:4;margin-top:.375rem}@st .app.shop[data-flavour] .sh nav{display:none}}
`

const tmCountdownCSS = `
@c{--cd-pad:clamp(1rem,3vw,1.75rem);background:var(--st-surface)}
@c .cd-dots{display:none}
@c .cd-ebar{position:static;display:flex;flex-wrap:wrap;align-items:center;gap:.25rem 1rem;width:auto;max-width:none;margin:0;padding:.5rem 1rem;border:0;border-bottom:1px solid var(--st-line);background:transparent}
@c .cd-ebar::before{content:"";flex:none;width:.65rem;height:.65rem;margin-right:2.5rem;border:1px solid var(--st-muted);box-shadow:1.15rem 0 0 -1px var(--st-surface),1.15rem 0 0 0 var(--st-muted),2.3rem 0 0 -1px var(--st-surface),2.3rem 0 0 0 var(--st-muted)}
@c .cd-mono{gap:0;color:var(--st-muted)}
@c .cd-mono svg{display:none}
@c .cd-mono span{color:var(--st-muted);font:400 .875rem/1.4 var(--font);letter-spacing:0;text-transform:none}
@c .cd-mono span::after{content:":~"}
@c .cd-elinks{display:flex;flex:1;flex-wrap:wrap;gap:.25rem 1rem;justify-content:flex-end}
@c .cd-elinks a{padding:0;border:0;background:none;color:var(--st-muted);font:400 .875rem/1.4 var(--font);letter-spacing:0;text-transform:none;box-shadow:none}
@c .cd-elinks a.on,@c .cd-elinks a[aria-current]{color:var(--st-ph)}
@c .cd-elinks a.on::before{content:"["}
@c .cd-elinks a.on::after{content:"]"}
@c .cd-ebar .btn{min-height:0;padding:.1rem .625rem;font-size:.875rem}
@c .tm-cd{display:flex;flex-direction:column;align-items:flex-start;gap:0;width:auto;max-width:none;margin:0;padding:.5rem var(--cd-pad) 1rem;text-align:left}
@c .tm-cd>.tm-cmd:first-child{margin-top:1.25rem}
@c .tm-lbl{margin:1rem 0 0;color:var(--st-muted);font-size:.9375rem}
@c .tm-cd h1.display,@c .tm-cd h1.display.plain,@c .tm-cd h1.display.long{max-width:16ch;margin:.75rem 0 0;font-size:clamp(2.25rem,1rem + 5.2vw,4.75rem);letter-spacing:-.04em;line-height:1}
@c .tm-cd h1 .nm{display:inline;font-size:1em;font-style:normal;letter-spacing:inherit;margin:0}
@c .tm-cd h1 .nm.j{margin:0 .15em;font-size:.6em;color:var(--st-muted)}
@c .cd-date{margin:.75rem 0 0;color:var(--st-ink);font:700 1.125rem/1.4 var(--font);letter-spacing:0}
@c .cd-date i{display:none}
@c .tm-cd .lede{max-width:40rem;margin:.5rem 0 0;font-size:1.0625rem}
@c .clk{width:100%;margin-top:1.75rem}
@c .when{margin:0 0 .5rem;color:var(--st-muted);font:400 .9375rem/1.4 var(--font);font-style:normal}
@c .when::before{content:"# "}
@c .clock{display:flex;justify-content:flex-start;gap:0;max-width:none;padding:0;border:0;background:none}
@c .clock>div{position:relative;flex:none;display:flex;flex-direction:column;align-items:flex-start;padding:0 clamp(.25rem,1.6vw,1.25rem) 0 0;min-width:0;background:none}
@c .clock>div+div{padding-left:clamp(.25rem,1.6vw,1.25rem)}
@c .clock>div+div::before{content:":";position:absolute;left:0;top:0;width:auto;height:auto;transform:translateX(-50%);background:none;border:0;color:var(--st-muted);font:700 min(7rem,12vw)/1 var(--font)}
@c .clock b{color:var(--st-ph);font:700 min(7rem,12vw)/1 var(--font);letter-spacing:-.04em;font-variant-numeric:tabular-nums;text-shadow:0 0 14px color-mix(in srgb,var(--st-ph) 40%,transparent)}
@c .clock span{margin-top:.5rem;color:var(--st-muted);font:400 .875rem/1.2 var(--font);letter-spacing:0;text-transform:none}
@c .tm-bar{margin:1.25rem 0 0;color:var(--st-ph);font:400 clamp(.75rem,2.6vw,1rem)/1.2 var(--font);white-space:pre;overflow:hidden;max-width:100%}
@c .cd-begin{margin-top:1.25rem;padding:0;border:0;background:none;color:var(--st-action);font:700 1rem/1.3 var(--font);letter-spacing:0;text-transform:none;text-decoration:none;text-shadow:var(--tm-glow-a)}
@c .cd-begin::before{content:"[\00a0"}
@c .cd-begin::after{content:"\00a0]"}
@c .cd-begin svg{display:none}
@c .cd-ch{display:grid;grid-template-columns:minmax(0,13rem) minmax(0,1fr);gap:1rem 2.5rem;width:auto;max-width:none;margin:0;padding:1.5rem var(--cd-pad) 0;border:0;background:none}
@c .cd-ch.first{padding-top:1.5rem}
@c .cd-side .lbl{display:none}
@c .cd-side .lbl:last-child{display:block;color:var(--st-muted);font-size:.875rem}
@c .cd-side h2,@c h1.cd-t{font-size:1.5rem;line-height:1.2}
@c h1.cd-t{font-size:clamp(1.75rem,1rem + 3vw,3rem)}
@c .sched{display:block}
@c .sched .row{display:grid;grid-template-columns:6ch minmax(0,1fr) auto;gap:.25rem 1.25rem;align-items:baseline;padding:.6rem 0;border:0;border-bottom:var(--tm-dash);background:transparent;cursor:default}
@c .sched .row:first-child{border-top:var(--tm-dash)}
@c .sched .t{color:var(--st-action);font:700 .9375rem/1.4 var(--font);letter-spacing:0;text-transform:none}
@c .sched .rt b{color:var(--st-ink);font-size:1rem}
@c .sched .rt small{display:block;color:var(--st-muted);font-size:.9375rem;font-style:normal}
@c .sched .meta{color:var(--st-muted);font:400 .875rem/1.4 var(--font);letter-spacing:0;text-transform:none}
@c .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
@c .cd-sign{display:flex;flex-direction:column;align-items:flex-start;gap:.25rem;margin:1.5rem var(--cd-pad) 0;padding:1rem 0 0;border:0;border-top:var(--tm-dash);background:none;text-align:left}
@c .cd-sign svg{display:none}
@c .cd-sign b{color:var(--st-ph);font:700 1.5rem/1.2 var(--font);font-style:normal;letter-spacing:-.02em}
@c .cd-sign span{color:var(--st-muted);font:400 .9375rem/1.4 var(--font);letter-spacing:0;text-transform:none}
@c .cd-foot{width:auto;max-width:none;margin:1.5rem 0 0;padding:.75rem var(--cd-pad);border-top:1px solid var(--st-line);background:transparent;color:var(--st-muted);font:400 .875rem/1.4 var(--font);letter-spacing:0;text-transform:none}
@c .cd-choices{gap:1rem}
@c .cd-choice{padding:.75rem 1rem;border:1px solid var(--st-line);background:transparent;box-shadow:none;color:var(--st-ink)}
@c .cd-choice b{color:var(--st-ink);font-size:1rem}
@c .cd-choice span{color:var(--st-muted)}
@c .cd-choice[aria-pressed=true]{border-color:var(--st-ph);box-shadow:inset 0 0 0 1px var(--st-ph)}
@c .fld .lbl{color:var(--st-ink);font-size:.9375rem}
@c .fld .lbl::before{content:"> ";color:var(--st-ph)}
@c .inp{min-height:0;padding:.6rem .75rem;border:1px solid var(--st-line);background:var(--st-bg);color:var(--st-ink)}
@c .acts .btn,@c .btn.lg{width:auto;border:1px solid var(--st-action);background:transparent;color:var(--st-action)}
@c .acts .btn:hover,@c .btn.lg:hover{background:var(--st-action);color:var(--st-on-action)}
@container (max-width:50rem){@st .app.cd[data-look] .cd-ch{grid-template-columns:minmax(0,1fr)}@st .app.cd[data-look] .sched .row{grid-template-columns:5ch minmax(0,1fr)}@st .app.cd[data-look] .sched .meta{grid-column:2}@st .app.cd[data-look] .cd-elinks{display:none}}
`

const tmContentCSS = `
@st .app:has(.bp) .mn,@st .app:has(.pf) .mn{padding:0 clamp(1rem,3vw,1.75rem)}
@st .app .tbi{margin-left:0}
@a .sq{width:auto;height:auto;padding:.1rem .5rem;color:var(--st-muted)}
@a .sq svg{width:.875rem;height:.875rem}
@b,@p{max-width:none}
@b .tm-bh{display:flex;flex-direction:column;align-items:flex-start;padding:.5rem 0 1rem;gap:0}
@b .bh h1{display:block;max-width:24ch;margin:.75rem 0 0;color:var(--st-ph);font:700 clamp(2.25rem,1rem + 5.2vw,4.75rem)/1 var(--font);letter-spacing:-.04em}
@b .bh .lede{display:block;max-width:40rem;margin:.5rem 0 0;color:var(--st-ink);font:400 1.0625rem/1.6 var(--font);letter-spacing:0}
@b .tm-eyb{margin:.75rem 0 0;color:var(--st-muted);font-size:.9375rem}
@b .bh .acts-row{margin-top:1.25rem}
@b .tm-bh .tm-cmd:first-child{margin-top:1.25rem}
@b .fr{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.4fr);gap:1.5rem;margin-top:1.5rem;padding:1rem;border:1px solid var(--st-line);background:transparent;box-shadow:none}
@b .fr .ft{padding:0;border:0;background:none;font-family:var(--font)}
@b .fr h2{max-width:none;font-size:clamp(1.25rem,.8rem + 1.6vw,1.875rem);line-height:1.15}
@b .fr .deck{max-width:none;color:var(--st-muted);font-size:1rem}
@b .pl,@p .pl,@p .tile>svg,@p .hero-plate,@p .pair>svg,@p .pair>.pl{border:1px solid var(--st-line);background:var(--st-bg)}
@b .pl svg,@b svg.pl,@p .tile>svg,@p .hero-plate svg,@p .pair>svg,@p .pl svg{filter:url(#st-duotone) brightness(.6)}
@b .mr{display:flex;align-items:center;gap:.75rem;margin-bottom:.5rem;color:var(--st-muted);font:400 .875rem/1.4 var(--font)}
@b .mr .more{display:none}
@b .pg{padding-top:1rem}
@b .cnt2{color:var(--st-muted);font:400 .875rem var(--font)}
@b .idx{margin-top:2rem}
@b .idx::before{content:"$ ls posts/";display:block;margin-bottom:.5rem;color:var(--st-ink);font-size:1rem}
@b .stat{padding-bottom:.5rem;border-bottom:var(--tm-dash);color:var(--st-muted);font:400 .875rem/1.4 var(--font);letter-spacing:0;text-transform:none}
@b .stat b{color:var(--st-ph);font-size:1rem}
@b .ctl{min-height:0;padding:.2rem .75rem;font-size:.875rem}
@b .ctl svg{display:none}
@b .cards{display:block;margin-top:.5rem}
@b .story{position:relative;display:grid;grid-template-columns:7rem minmax(0,1fr);gap:.125rem 1.5rem;align-items:baseline;padding:.7rem 0;border:0;border-bottom:var(--tm-dash);background:transparent;box-shadow:none;cursor:default}
@b .story .pl,@b .story>svg{display:none}
@b .story .mr{grid-row:1/3;margin:0;font-size:.875rem}
@b .story :is(h2,h3){grid-column:2;margin:0;max-width:none;color:var(--st-ph);font:700 1.0625rem/1.3 var(--font);letter-spacing:0;text-transform:none}
@b .story .deck{grid-column:2;margin:0;color:var(--st-muted);font-size:.9375rem}
@b .bf{margin:2rem 0 0;padding:.75rem 0;border:0;border-top:1px solid var(--st-line);background:transparent;color:var(--st-muted);font:400 .875rem/1.4 var(--font);letter-spacing:0;text-transform:none}
@b .bf>span{color:var(--st-ph)}
@b .bf a{color:var(--st-muted)}
@b .toc{position:static;height:auto;margin:1rem 0;padding:.5rem 0;border:0;border-block:var(--tm-dash);background:transparent;color:var(--st-muted);font:400 .9375rem var(--font);box-shadow:none}
@b .ah{padding:.5rem 0 0;align-items:flex-start;text-align:left}
@b .ah h1{max-width:20ch;font-size:clamp(2rem,1rem + 4.2vw,3.75rem)}
@b .ah .eyb{color:var(--st-muted)}
@b .ar{gap:1.5rem;padding:0;border:0;background:none}
@b .bdy .copy,@b .copy{max-width:70ch;padding:0;border:0;background:none;font-family:var(--font)}
@b .copy p{color:var(--st-ink);font-size:1rem;line-height:1.7}
@b .copy p a{text-decoration:underline}
@b .copy h2{font-size:1.375rem}
@b .copy .note{color:var(--st-muted);font-style:normal}
@b .side{font-family:var(--font);color:var(--st-muted)}
@b .side>div{padding:.25rem 0;border:0;border-bottom:var(--tm-dash);background:none}
@b .side dt{color:var(--st-ph);font-weight:700}
@b .side dd{color:var(--st-muted)}
@b .thr{max-width:none;margin-top:1.5rem;border-color:var(--st-dim)}
@p .tm-pfh{display:flex;flex-direction:column;align-items:flex-start;gap:0;padding:.5rem 0 1rem}
@p .tm-pfh .tm-cmd:first-child{margin-top:1.25rem}
@p .pfh h1{max-width:24ch;margin:.75rem 0 0;font-size:clamp(2.25rem,1rem + 5.2vw,4.75rem)}
@p .tm-eyb{margin:.75rem 0 0;color:var(--st-muted);font-size:.9375rem}
@p .pfd{display:flex;flex-wrap:wrap;align-items:center;justify-content:flex-start;gap:1rem 2rem;margin-top:.5rem}
@p .pfd .cnt{max-width:40rem;margin:0;color:var(--st-ink);font-size:1.0625rem}
@p .work{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:1.25rem;margin-top:1.5rem}
@p .work::before{content:"$ tree";grid-column:1/-1;color:var(--st-ink)}
@p .tile{display:flex;flex-direction:column;padding:.75rem;border:1px solid var(--st-line);background:transparent;box-shadow:none;transition:none}
@p .tile:hover{border-color:var(--st-ph)}
@p .tile>svg,@p .tile .pl{width:100%;height:auto;aspect-ratio:16/10}
@p .tile h2{margin:.75rem 0 0;color:var(--st-ph);font-size:1.125rem;line-height:1.25}
@p .tile h2::before{content:"+-- ";color:var(--st-muted)}
@p .tile p{margin:.25rem 0 0;color:var(--st-muted);font-size:.9375rem}
@p .tile .stamp{align-self:flex-start;margin:.5rem 0 0;padding:0;border:0;background:none;color:var(--st-action);font-weight:700;font-size:.875rem}
@p .wd{position:static;display:flex;flex-wrap:wrap;align-self:flex-start;gap:.25rem .5rem;margin:1.5rem 0 0;padding:.4rem .75rem;border:1px solid var(--st-line);background:var(--st-bg);color:var(--st-muted);transform:none;box-shadow:none}
@p .wd b{color:var(--st-ph)}
@p .wd svg{display:none}
@p .pff{margin:1.5rem 0 0;padding:.75rem 0;border:0;border-top:1px solid var(--st-line);background:transparent;color:var(--st-muted)}
@p .pff .fw{display:none}
@p .pff a,@p .pff .fl span{color:var(--st-muted)}
@p .facts{gap:.25rem 2rem;padding:0;border:0;background:none}
@p .facts>div{padding:.4rem 0;border:0;border-bottom:var(--tm-dash);background:none}
@p .facts dt{color:var(--st-muted)}
@p .facts dd{color:var(--st-ink);font-weight:700}
@p .tags li{padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-muted)}
@p .pair{gap:1rem}
@p .dsc .cnt{color:var(--st-ink)}
@container (max-width:48rem){@st .app .bp .fr{grid-template-columns:minmax(0,1fr)}@st .app .pf .work{grid-template-columns:minmax(0,1fr)}@st .app .bp .story{grid-template-columns:minmax(0,1fr)}@st .app .bp .story .mr{grid-row:auto}@st .app .bp .story :is(h2,h3),@st .app .bp .story .deck{grid-column:1}}
`

const tmAppCSS = `
@d{--sel:var(--st-ph);--p-t:var(--st-ph);--ok-t:var(--st-ph);--warn-t:var(--st-action);--bad-t:var(--st-bad);--bad-t2:var(--st-bad);--ground:transparent;--ok-ink:var(--st-ph);--bad-ink:var(--st-bad);--ok:var(--st-ph);--warn:var(--st-action);--bad:var(--st-bad);--info:var(--st-muted)}
@d,@d .phone,@d .stage{background:transparent}
@d .mn{padding:1.25rem clamp(1rem,3vw,1.75rem) 2rem;background:transparent}
@d .page.ap{max-width:none;gap:1.25rem}
@d .ap .ph{padding:0 0 .75rem;border-bottom:1px solid var(--st-line)}
@d .ap .ph h1{font-size:clamp(1.75rem,1rem + 2.6vw,2.75rem)}
@d .ap .ph .eyb{display:block;color:var(--st-muted);font-size:.9375rem}
@d .ap .ph .sub{color:var(--st-ink);font-size:1rem}
@d .ap .sub b,@d .px-ph .sub b{color:var(--st-ph)}
@d .ap .cph h1{font-size:1.5rem;overflow-wrap:normal}
@d .ap .cph{flex-wrap:wrap;gap:.5rem 1rem}
@d .ap .cph .ph-t{flex:0 1 auto;flex-wrap:wrap;min-width:0;max-width:100%}
@d .ap .compose{min-height:0;padding:.5rem .75rem;border:1px solid var(--st-line);background:var(--st-bg);color:var(--st-muted);box-shadow:none}
@d .ap .compose .ic{color:var(--st-ph)}
@d .ap .compose .btn{min-height:0;padding:.25rem .75rem;font-size:.9375rem}
@d .ap .rows{display:block;padding:0;border:0;background:transparent}
@d .ap .row{padding:.6rem 0;border:0;border-bottom:var(--tm-dash);background:transparent;box-shadow:none;gap:1rem}
@d .ap .row:first-child{border-top:var(--tm-dash)}
@d .ap .row::before{display:none}
@d .ap .rows .row:hover{background:color-mix(in srgb,var(--st-ph) 7%,transparent)}
@d .ap .rt b,@d .ap .tt b{color:var(--st-ink);font:700 1rem/1.35 var(--font);letter-spacing:0}
@d .ap .rt small{color:var(--st-muted);font-size:.9375rem}
@d .ap .mk{width:1.25rem;height:1.25rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ph)}
@d .ap .s-done .mk{background:var(--st-ph);color:var(--st-bg)}
@d .ap .s-now .mk,@d .ap .s-active .mk{border-color:var(--st-action);color:var(--st-action)}
@d .ap .s-bad .mk{border-color:var(--st-bad);color:var(--st-bad)}
@d .ap .meta{display:inline-flex;align-items:center;gap:.375rem;margin:0;padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-muted);font:700 .8125rem/1.5 var(--font);text-transform:uppercase}
@d .ap .s-done .meta{border-color:var(--st-ph);color:var(--st-ph)}
@d .ap .s-now .meta,@d .ap .s-active .meta{border-color:var(--st-action);color:var(--st-action)}
@d .ap .s-bad .meta{border-color:var(--st-bad);color:var(--st-bad)}
@d .flag{border-color:var(--st-line)}
@d .ap .prog{padding:.75rem 1rem;border:1px solid var(--st-line);background:var(--st-bg);box-shadow:none;color:var(--st-ink)}
@d .ap .prog .seg i{border:1px solid var(--st-line);background:transparent}
@d .ap .prog .seg i.on{background:var(--st-ph)}
@d .bar{height:.875rem;border:1px solid var(--st-line);background:var(--st-bg)}
@d .bar i,@d .mtr .bar i,@d .sum .bar i{background:var(--st-ph)}
@d .bar i.over{background:var(--st-bad)}
@d .bar i.full{background:var(--st-ph)}
@d .bar i.warn{background:var(--st-action)}
@d .seg i{background:transparent;border:1px solid var(--st-line)}
@d .seg i.on{background:var(--st-ph)}
@d .ap .mrow,@d .ap .grow{padding:.6rem 0}
@d .ap .mrow .amt,@d .ap .grow .of,@d .ap .mrow .of{color:var(--st-ink);font:700 1rem/1.2 var(--font)}
@d .pill{padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@d .pill.ok{border-color:var(--st-ph);color:var(--st-ph)}
@d .pill.bad{border-color:var(--st-bad);color:var(--st-bad)}
@d .ap .sum{padding:.75rem 1rem;border:1px solid var(--st-line);background:var(--st-bg);box-shadow:none;color:var(--st-ink)}
@d .ap .sum b{color:var(--st-ph);font:700 1.75rem/1.1 var(--font);letter-spacing:-.03em}
@d .sum .lf{border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@d .sum .lf.bad{border-color:var(--st-bad)}
@d .sum .lf strong,@d .sum .lf span{color:var(--st-ink)}
@a .col{padding:.75rem;border:1px solid var(--st-line);background:var(--st-bg);box-shadow:none}
@a .col h3{color:var(--st-ph);font-size:1rem}
@a .col .n{border:1px solid var(--st-line);background:transparent;color:var(--st-muted)}
@a .col .card{padding:.5rem .75rem;border:1px solid var(--st-dim);background:var(--st-surface);box-shadow:none}
@a .slot{padding:.25rem .625rem;border:1px solid var(--st-ph);background:transparent;box-shadow:none;color:var(--st-ink)}
@a .slot b{color:var(--st-ph);font:700 1rem/1.25 var(--font)}
@a .slot.s-now{border-color:var(--st-action)}
@a .slot.s-bad{border-color:var(--st-bad)}
@a .slot small,@a .slot .meta{color:var(--st-muted)}
@a .matrix{border:1px solid var(--st-line);background:var(--st-dim);box-shadow:none}
@a .q{background:var(--st-bg)}
@a .q h3{color:var(--st-ph)}
@a .cal{border:1px solid var(--st-line);background:var(--st-bg);box-shadow:none}
@a .hrs span{color:var(--st-muted)}
@a .agenda li{padding:.6rem 0;border:0;border-bottom:var(--tm-dash);background:none;margin:0;box-shadow:none}
@a .agenda time{color:var(--st-action);font-weight:700}
@a .chip:not(.btn),@a .tl .chip{padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-muted)}
@d .ap .inp{min-height:0;padding:.6rem .75rem;border:1px solid var(--st-line);background:var(--st-bg);color:var(--st-ink);box-shadow:none}
@d .fld .lbl{color:var(--st-ink);font-size:.9375rem}
@d .sw{width:2.5rem;height:1.25rem;border:1px solid var(--st-line);background:var(--st-bg)}
@d .sw::after{background:var(--st-muted)}
@d .sw.on{border-color:var(--st-ph);background:var(--st-bg)}
@d .sw.on::after{background:var(--st-ph)}
@d .ap .prose{color:var(--st-ink)}
@a .band{border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@a .band .n{border:1px solid var(--st-line);background:transparent;color:var(--st-ph)}
@d .tb .ct{margin-left:.5rem;padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ph)}
@d .tb .ni{color:var(--st-muted)}
@d .tb .rk{border-top:1px solid var(--st-line);color:var(--st-muted)}
@d .tb .rk b{color:var(--st-ph)}
@media (min-width:48rem){
@st .app[data-nav=side]{display:grid;grid-template-columns:15rem minmax(0,1fr)}
@st .app[data-nav=side] .tb{position:sticky;top:0;flex-direction:column;align-items:stretch;flex-wrap:nowrap;gap:.75rem;height:auto;min-height:100%;padding:.75rem 1rem;overflow:hidden auto;border:0;border-right:1px solid var(--st-line);background:var(--st-bg)}
@st .app[data-nav=side] .tb::before{margin-bottom:.25rem}
@st .app[data-nav=side] .tb nav{flex:1;flex-direction:column;flex-wrap:nowrap;align-items:stretch;gap:.125rem;justify-content:flex-start}
@st .app[data-nav=side] .tb nav a{display:flex;align-items:center;justify-content:space-between;gap:.5rem;height:auto;padding:.3rem .5rem;font-size:.9375rem;text-align:left}
@st .app[data-nav=side] .tb nav a.on{background:color-mix(in srgb,var(--st-ph) 12%,transparent);color:var(--st-ph)}
@st .app[data-nav=side] .tb nav a.on::before{content:">";margin-right:.25rem}
@st .app[data-nav=side] .tb nav a.on::after{content:none}
@st .app[data-nav=side] .mn{margin:0;min-height:0;padding:1.25rem clamp(1rem,3vw,1.75rem) 2rem;border:0;background:transparent}
}
@d .stage{min-height:0}
@d .phone{max-width:none;width:100%;background:transparent}
@d .top{height:auto;padding:.75rem 1rem .25rem;background:transparent;border:0}
@d .top .brand{position:static;max-width:calc(100% - 7rem);transform:none}
@d .top::before{content:"";flex:none;order:-2;width:.65rem;height:.65rem;margin-right:2.5rem;border:1px solid var(--st-muted);box-shadow:1.15rem 0 0 -1px var(--st-surface),1.15rem 0 0 0 var(--st-muted),2.3rem 0 0 -1px var(--st-surface),2.3rem 0 0 0 var(--st-muted)}
@d .tbtn{width:auto;height:auto;padding:.1rem .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ink);box-shadow:none}
@d .scr{padding:.5rem 1rem 1.5rem}
@d .phone .ph{padding:.5rem 0;border:0}
@d .phone .ph h1{font-size:clamp(2rem,1rem + 3vw,2.5rem)}
@d .phone .prog.ring{border:1px solid var(--st-line);background:var(--st-bg);box-shadow:none}
@d .rg .tr{stroke:var(--st-dim)}
@d .rg .vl{stroke:var(--st-ph)}
@d .dock{background:linear-gradient(transparent,var(--st-surface) 65%);padding-top:1.5rem}
@d .tabbar{padding:0;border:1px solid var(--st-line);background:var(--st-bg);box-shadow:none;gap:0}
@d .tabbar a{height:2.75rem;color:var(--st-muted);font:400 .875rem var(--font)}
@d .tabbar a.on{background:color-mix(in srgb,var(--st-ph) 12%,transparent);color:var(--st-ph);box-shadow:none}
@d .fab{width:3.25rem;height:3.25rem;border:1px solid var(--st-action);background:var(--st-bg);color:var(--st-action);box-shadow:none}
@d .wk li,@d .gc{border:1px solid var(--st-line);background:transparent;box-shadow:none}
@d .gk{color:var(--st-muted)}
@d .gi{background:transparent;color:var(--st-ph)}
@d .gx{background:var(--st-bad)}
@a .page[data-layout^=game] .ph{padding-bottom:.75rem;border-bottom:1px solid var(--st-line)}
@a .page[data-layout^=game] .ph h1{font-size:clamp(1.75rem,1rem + 2.6vw,2.75rem)}
@a .page[data-layout^=game] .ph .eyb{display:block;color:var(--st-muted)}
@a .page[data-layout^=game] .ph .sub{color:var(--st-ink)}
@a .bar{height:1rem;border:1px solid var(--st-line);background:var(--st-bg)}
@a .bar i{background:var(--st-ph)}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-muted)}
@a .gm .board{gap:.5rem}
@a .cell{border:1px solid var(--st-line);background:var(--st-bg);box-shadow:none;transition:none}
@a .cell:hover{border-color:var(--st-ph)}
@a .cell.lit{background:var(--st-ph);border-color:var(--st-ph)}
@a .hud .row,@a .ctl .rows .row{padding:.5rem 0;border:0;border-bottom:var(--tm-dash);background:none;box-shadow:none}
@a .ctl .rows{display:block;border-top:0}
@a .hud .big{color:var(--st-ph);font:700 2rem/1 var(--font);letter-spacing:-.03em}
@a .rank{color:var(--st-action);font-weight:700}
@a .gcab{border:1px solid var(--st-line);background:var(--st-bg);box-shadow:none}
@a .gbg,@a .ghud,@a .gstage{border-color:var(--st-line);background:var(--st-bg)}
@a .gbar{border:1px solid var(--st-line);background:var(--st-bg)}
@a .gbar i{background:var(--st-ph)}
@a .gtit h1{font-size:2.25rem}
@x{--px-page:var(--st-surface);--px-card:var(--st-bg);--px-hov:color-mix(in srgb,var(--st-ph) 8%,transparent);--px-sel:var(--st-ph);--px-line:var(--st-line);--px-line2:var(--st-dim);--px-chrome:var(--st-surface);--ok-t:var(--st-ph);--warn-t:var(--st-action);--bad-t:var(--st-bad);--inf-t:var(--st-muted);--ok-x:var(--st-ph);--warn-x:var(--st-action);--bad-x:var(--st-bad);--inf-x:var(--st-muted);--ok:var(--st-ph);--warn:var(--st-action);--bad:var(--st-bad);--info:var(--st-muted);background:transparent}
@x .px-top{min-height:0;padding:.25rem clamp(1rem,3vw,1.75rem);border-bottom:1px solid var(--st-line);background:transparent}
@x .px-crumb{color:var(--st-muted);font-weight:400}
@x .btn{min-height:0;padding:.25rem .875rem}
@x .px-side{border-right:1px solid var(--st-line);background:var(--st-bg)}
@x .px-side nav a{justify-content:flex-start;gap:.5rem;text-align:left}
@x .px-side nav a.on{background:color-mix(in srgb,var(--st-ph) 12%,transparent);color:var(--st-ph)}
@x .px-side .ct{margin-left:auto;padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ph)}
@x .px-team,@x .px-foot{color:var(--st-muted)}
@x .px-find{min-height:0;border:1px solid var(--st-line);background:var(--st-bg);color:var(--st-muted);box-shadow:none}
@x kbd,@x .px-find kbd{border:1px solid var(--st-line);background:transparent;color:var(--st-muted)}
@x .rk{margin-top:.5rem;padding:.5rem .75rem;border:1px solid var(--st-line);background:transparent;box-shadow:none;color:var(--st-ink)}
@x .px-ph h1{font-size:clamp(1.75rem,1rem + 2.6vw,2.75rem)}
@x .px-ph .sub,@x .px-uh,@x .px-c small,@x .px-c-v span{color:var(--st-muted)}
@x .px-chip{height:auto;padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@x .px-card,@x .px-c{border:1px solid var(--st-line);background:var(--st-bg);box-shadow:none}
@x .px-c b,@x .px-sec>h2{color:var(--st-ph);font:700 1.0625rem/1.3 var(--font)}
@x .px-ib,@x .px-btn,@x .px-search,@x .px-seg{border:1px solid var(--st-line);background:transparent;color:var(--st-ink);box-shadow:none}
@x .px-seg button.on{background:var(--st-ph);color:var(--st-bg)}
@x .px-tile,@x .px-av{border:1px solid var(--st-line);background:transparent;color:var(--st-ph)}
@x .pxp{min-height:0;padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ink)}
@x .pxp.ok{border-color:var(--st-ph);color:var(--st-ph)}
@x .pxp.warn{border-color:var(--st-action);color:var(--st-action)}
@x .pxp.bad{border-color:var(--st-bad);color:var(--st-bad)}
@x .pxp.info{color:var(--st-muted)}
@x .pxp i,@x .pxs i{background:currentColor}
@x .px-c-v strong,@x .px-kpi strong{color:var(--st-ph);font-family:var(--font);font-weight:700}
@x .px-kpi{border-bottom:1px solid var(--st-line)}
@x .px-kpi>div{border-right:1px solid var(--st-line)}
@x .px-kpi .lbl{color:var(--st-muted)}
@x .pxr .t{stroke:var(--st-dim)}
@x .pxr .v{stroke:var(--st-ph)}
@x .px-c .bar{height:.75rem;border:1px solid var(--st-line);background:var(--st-bg)}
@x .px-c .bar i{background:var(--st-ph)}
@x .px-c .bar i.full{background:var(--st-ph)}
@x .px-c .bar i.over{background:var(--st-bad)}
@x .px-plot .g{stroke:var(--st-dim);opacity:1}
@x .px-plot .ln{stroke:var(--st-ph);stroke-width:2}
@x .px-plot .lim{stroke:var(--st-bad)}
@x .px-plot .s0{stop-color:var(--st-ph);stop-opacity:.25}
@x .px-plot .s1{stop-color:var(--st-ph);stop-opacity:0}
@x .px-plot circle{fill:var(--st-bg);stroke:var(--st-ph)}
@x .px-yl span{color:var(--st-muted)}
@x .n{padding:0 .5rem;border:1px solid var(--st-line);background:transparent;color:var(--st-ph)}
@x .px-col{border:1px solid var(--st-line);background:var(--st-bg);box-shadow:none}
@x .px-uh{border-bottom:1px solid var(--st-line)}
@x .px-al{color:var(--st-ink)}
@x .px-main{padding-inline:clamp(1rem,3vw,1.75rem)}
`
