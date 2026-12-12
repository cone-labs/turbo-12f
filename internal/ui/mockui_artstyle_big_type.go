package ui

import (
	"fmt"
	"regexp"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Big type, drawn after design/mock-references/art-styles.md section 5, fable-25.netlify.app/unsaid and minick.studio/styles/big-type:
// one sentence at billboard scale, the lines alternating heavy (800) and light (300), the last word in the project's one accent
// colour, left-aligned on a warm off-white, with a lede and one button under it. No picture, no card: the page is the sentence, then
// plain rows. Every template draws its first screen as the statement (the countdown's numerals are the statement), and every list as
// ruled rows whose titles are set large.

func init() {
	registerStyle(artStyle{
		ID:     "big-type",
		Tokens: btTokens,
		CSS:    btCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   btLandingHero,
			"shop":      btShopHero,
			"countdown": btCountdownHero,
			"blog":      btBlogHero,
			"portfolio": btPortfolioHero,
			"game":      btGameHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "not the style's: the plain flavour a styled page is forced into draws its own chrome (accordion carets, pager, filter chevrons, nav glyphs) that the lint counts against a house look drawn in another flavour; the style puts no arrow on a button or a link",
			slopTilt:   "not the style's: the shop's, blog's and portfolio's drawings carry rotated shapes in the template's own inline SVG, which the style hides; the style's CSS rotates nothing",
		},
	})
}

var btScopes = map[string]string{
	"a": "@st .app",
	"s": "@st .app.shop[data-flavour]",
	"c": "@st .app.cd[data-look]",
	"b": "@st .app .bp",
	"p": "@st .app .pf",
}

var btScopeRe = regexp.MustCompile(`@([ascbp])([ {,.:\[])`)

func btCSS(c *mockCtx) string {
	css := btBaseCSS + btLandingCSS + btShopCSS + btCountdownCSS + btBlogCSS + btPortfolioCSS + btGameCSS
	return btScopeRe.ReplaceAllStringFunc(css, func(m string) string { return btScopes[m[1:2]] + m[2:] })
}

// ---------- tokens ----------

// btTokens is the warm sheet with near-black ink and the project's primary as the one accent, pulled until it holds 4.5:1 on the sheet and
// the panel (so it reads as a word at any size and carries a white label). The action is the black itself.
func btTokens(th rolecontext.MockTheme) styleTokens {
	bg := mix(th.Background, "#f2efe9", .55)
	surface := mix(bg, "#ffffff", .5)
	ink := holdOn(mix(th.Text, "#141414", .7), 14, bg, surface)
	muted := holdOn(mix(ink, bg, .32), styleTextRatio, bg, surface)
	accent := holdOn(th.Primary, styleTextRatio, bg, surface)
	t := styleTokens{Bg: bg, Surface: surface, Ink: ink, Muted: muted, Line: ink, Action: ink, A1: accent, A2: ink, A3: surface}
	t = t.finish()
	t.OnAction, t.OnA1, t.OnA2, t.OnA3 = bg, "#ffffff", bg, ink
	t.Link = accent
	return t
}

// ---------- the statement ----------

// btLines breaks a sentence into the lines of the statement: one word a line up to two words, then as few lines as read well (two up to
// four words, three up to eight, four after that), each as near the others in letters as it can be.
func btLines(headline string) []string {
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

// btStatement is the h1: heavy and light lines in turn, the last word of the last line in the accent, and the longest line's length in
// letters to size the type to the page. A sentence of more than twelve words is set at 4rem at most, as the recipe says.
func btStatement(headline, class string) string {
	lines := btLines(headline)
	longest := 1
	var b strings.Builder
	for i, l := range lines {
		longest = max(longest, len([]rune(l)))
		body := esc(l)
		if i == len(lines)-1 {
			if k := strings.LastIndex(l, " "); k >= 0 {
				body = esc(l[:k+1]) + `<span class="bt-ac">` + esc(l[k+1:]) + `</span>`
			} else {
				body = `<span class="bt-ac">` + body + `</span>`
			}
		}
		weight := "bt-hv"
		if i%2 == 1 {
			weight = "bt-lt"
		}
		fmt.Fprintf(&b, `<span class="bt-ln %s">%s</span>`, weight, body)
	}
	cap := ""
	if len(strings.Fields(headline)) > 12 {
		cap = " bt-long"
	}
	return fmt.Sprintf(`<h1 class="%s%s" style="--bt-n:%d">%s</h1>`, class, cap, longest, b.String())
}

// btNote is the quiet line over the statement: the eyebrow, else the screen's name.
func btNote(c *mockCtx) string {
	t := strings.TrimSpace(c.scr.Eyebrow)
	if t == "" {
		t = strings.TrimSpace(c.scr.Name)
	}
	if t == "" {
		return ""
	}
	return `<p class="bt-note">` + esc(t) + `</p>`
}

func btLandingHero(c *mockCtx) string {
	s := c.scr
	return `<header class="bt-hero" data-k="hero">` + btNote(c) + btStatement(s.Headline, "display bt-h1") + `<div class="bt-sub">` + pText(s.Tagline, "lede") + c.ctaButton("lg") + `</div></header>`
}

func btShopHero(c *mockCtx) string {
	s := c.scr
	link := ""
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			link = c.screenLink("bt-go", cart, esc(s.Cta))
		} else {
			link = `<span class="bt-go">` + esc(s.Cta) + `</span>`
		}
	}
	return `<header class="sp bt-hero" data-k="header">` + btNote(c) + btStatement(s.Headline, "display bt-h1") + `<div class="bt-sub">` + pText(s.Tagline, "sub") + link + `</div></header>`
}

// btCountdownHero is the countdown's opening: the sentence, the date, then the numerals of the clock as the statement. The clock is the
// template's own (cdClock), so the script that ticks it finds the same data-target and data-u hooks.
func btCountdownHero(c *mockCtx) string {
	s := c.scr
	t := c.countdownTarget()
	var b strings.Builder
	b.WriteString(`<header class="cd-mast bt-hero bt-cdhero" data-k="hero">` + btNote(c) + btStatement(s.Headline, "display bt-h1 bt-mid"))
	b.WriteString(`<div class="bt-clock">` + c.cdClock(c.cdLook(), t))
	if len(s.Items) > 0 {
		b.WriteString(`<a class="cd-begin" href="#schedule">Begin</a>`)
	}
	b.WriteString(`</div><div class="bt-sub"><p class="cd-date"><span>` + esc(t.Format("2 January 2006")) + `</span>`)
	where := place(s.Tagline)
	if where {
		b.WriteString(`<em>` + esc(s.Tagline) + `</em>`)
	}
	b.WriteString(`</p>`)
	if s.Tagline != "" && !where {
		b.WriteString(pText(s.Tagline, "lede"))
	}
	b.WriteString(`</div></header>`)
	return b.String()
}

func btBlogHero(c *mockCtx) string {
	s := c.scr
	cta := ""
	if len(s.Items) < 3 && s.Cta != "" {
		cta = `<div class="acts-row"><button type="button" class="btn ghost chip">` + esc(s.Cta) + `</button></div>`
	}
	return `<header class="bh bt-hero" data-k="header">` + btNote(c) + btStatement(s.Headline, "display bt-h1 bt-mid") + `<div class="bt-sub">` + pText(s.Tagline, "lede") + cta + `</div></header>`
}

func btPortfolioHero(c *mockCtx) string {
	s := c.scr
	return `<header class="pfh bt-hero" data-k="header">` + btNote(c) + btStatement(s.Headline, "display bt-h1 bt-mid") + `<div class="bt-sub">` + pText(s.Tagline, "cnt") + ghostIf(s.Cta) + `</div></header>`
}

func btGameHero(c *mockCtx) string {
	s := c.scr
	return `<header class="ph bt-hero bt-small" data-k="header">` + btNote(c) + btStatement(s.Headline, "display bt-h1 bt-mid") + pText(s.Tagline, "sub") + `</header>`
}

// ---------- the skin ----------

const btBaseCSS = `
@st{--wide:76rem;--bt-disp:ui-sans-serif,system-ui,-apple-system,"Segoe UI",Roboto,"Helvetica Neue","Liberation Sans",Arial,sans-serif;--r:8px;--r-sm:6px;--on-p:var(--st-bg);--field:var(--st-surface);--glass:transparent;color-scheme:light;background:var(--st-bg)}
@a{background:transparent}
@a a:focus-visible,@a button:focus-visible,@a summary:focus-visible{outline:3px solid var(--st-ink);outline-offset:3px;border-radius:8px}
@a h1,@a h2,@a h3{font-family:var(--bt-disp);font-weight:800;text-transform:uppercase;letter-spacing:-.04em;color:var(--st-ink)}
@a .btn{min-height:3.5rem;height:auto;padding:0 2rem;border:0;border-radius:8px;background:var(--st-action);color:var(--st-on-action);box-shadow:none;font:800 1rem/1.1 var(--bt-disp);letter-spacing:.08em;text-transform:uppercase;white-space:normal;text-align:center;transition:background .12s,color .12s}
@a .btn:hover{filter:none;background:var(--st-a1);color:var(--st-on-a1)}
@a .btn.ghost{min-height:2.75rem;padding:0 1.25rem;background:transparent;color:var(--st-ink);box-shadow:inset 0 0 0 2px var(--st-ink);font-size:.875rem}
@a .btn.ghost:hover{background:var(--st-ink);color:var(--st-bg)}
@a .link{color:var(--st-link);font-weight:700;text-decoration:underline;text-decoration-thickness:2px;text-underline-offset:4px}
@a .lede,@a .sub{color:var(--st-ink);font-weight:400}
@a .eyb,@a .lbl{color:var(--st-muted);font-weight:500}
@a .price{font-family:var(--bt-disp);font-weight:800;font-variant-numeric:tabular-nums;letter-spacing:-.03em}
@a .tb{position:static;display:flex;flex-wrap:wrap;align-items:center;height:auto;min-height:0;padding:1.25rem max(var(--gutter),calc(50% - 38rem));overflow:visible;mask:none;animation:none;background:transparent;border-bottom:0;gap:.5rem 2rem}
@a .tb nav{display:flex;flex:0 1 auto;flex-wrap:wrap;gap:.25rem 1.5rem;align-items:center;min-width:0}
@a .tb nav a{display:inline-flex;align-items:center;height:auto;padding:.25rem 0;border-radius:0;background:transparent;color:var(--st-ink);font:300 1rem/1.2 var(--bt-disp);letter-spacing:.06em;text-transform:uppercase;white-space:normal;text-align:center}
@a .tb nav a:hover{font-weight:800}
@a .tb nav a.on{font-weight:800;box-shadow:0 2px 0 var(--st-a1)}
@a .tb nav a.on::after{display:none}
@a .brand{max-width:100%;min-width:0;gap:.5rem;color:var(--st-ink);font:800 1.125rem/1 var(--bt-disp);letter-spacing:-.02em;text-transform:uppercase}
@a .brand i{display:grid;place-items:center;width:1.75rem;height:1.75rem;border-radius:0;background:transparent;color:var(--st-a1);font:800 1.5rem/1 var(--bt-disp);font-style:normal}
@a .brand span,@a .tb .brand span{white-space:normal;font:inherit;letter-spacing:inherit;text-transform:uppercase;overflow-wrap:break-word}
@a .tb .tbr .link,@a .tb .lp-next{color:var(--st-ink);text-decoration:none;padding:.375rem 0;border-radius:0;font:800 .875rem/1.2 var(--bt-disp);letter-spacing:.08em;text-transform:uppercase;box-shadow:0 2px 0 var(--st-a1)}

/* the statement */
@a .bt-hero{container-type:inline-size;display:flex;flex-direction:column;align-items:flex-start;padding:2.5rem 0 3rem}
@a .bt-note{margin:0 0 1.25rem;color:var(--st-muted);font:400 .875rem/1.4 var(--bt-disp);letter-spacing:.18em;text-transform:uppercase}
@a .bt-h1{display:flex;flex-direction:column;width:100%;max-width:none;margin:0;font:800 clamp(2.5rem,calc(100cqi / (var(--bt-n) * .68)),10.5rem)/.9 var(--bt-disp);letter-spacing:-.05em;text-transform:uppercase;overflow-wrap:anywhere}
@a .bt-long{font-size:clamp(2rem,calc(100cqi / (var(--bt-n) * .68)),4rem)}
@a .bt-mid{font-size:clamp(2.25rem,calc(100cqi / (var(--bt-n) * .68)),8rem)}
@a .bt-ln{display:block;max-width:100%;overflow-wrap:anywhere}
@a .bt-hv{font-weight:800;color:var(--st-ink)}
@a .bt-lt{font-weight:300;color:var(--st-ink)}
@a .bt-ac{font-weight:800;color:var(--st-a1)}
@a .bt-sub{display:flex;flex-direction:column;align-items:flex-start;gap:1.5rem;width:100%;margin-top:2rem;padding-top:1.5rem;border-top:2px solid var(--st-ink)}
@container (min-width:44rem){@st .app .bt-sub{flex-direction:row;align-items:center;justify-content:space-between;gap:1.5rem 3rem}}
@a .bt-sub .lede,@a .bt-sub .sub,@a .bt-sub .cnt{max-width:34rem;margin:0;font-size:1.125rem;line-height:1.5;color:var(--st-ink)}
@a .bt-go{display:inline-flex;align-items:center;justify-content:center;min-height:3.5rem;padding:0 2rem;border-radius:8px;background:var(--st-action);color:var(--st-on-action);font:800 1rem/1.1 var(--bt-disp);letter-spacing:.08em;text-decoration:none;text-transform:uppercase;transition:background .12s,color .12s}
@a a.bt-go:hover{background:var(--st-a1);color:var(--st-on-a1)}
@a .bt-small{padding:2.5rem 0 1.5rem}
@a .bt-small .bt-h1{font-size:clamp(2rem,calc(100cqi / (var(--bt-n) * .68)),5rem)}
@a .bt-small .sub{max-width:34rem;margin:1.25rem 0 0;font-size:1.125rem}
`

const btLandingCSS = `
@a .lp-tb{justify-content:space-between}
@a .lp-tb nav{margin-inline:auto 0}
@a .lp-tb .tbr{display:block}
@media(max-width:40rem){@st .app .lp-tb nav{display:none}@st .app .lp-tb .tbr{margin-left:auto}@st .app .tb .brand,@st .app .tb .brand span{font-size:1.0625rem}@st .app .tb .tbr .link,@st .app .tb .lp-next{font-size:.8125rem}}
@a .lp-mn{padding-top:0}
@a .lp>*+*{margin-top:0}
@a .lp>.bt-hero+*{margin-top:2rem}
@a .points,@a .plans{display:flex;flex-direction:column;gap:0}
@a .pt:nth-child(n){display:grid;grid-template-columns:5.5rem minmax(0,1.3fr) minmax(0,1fr);align-items:baseline;gap:1rem 2rem;min-height:0;padding:1.75rem 0;border:0;border-top:2px solid var(--st-ink);border-radius:0;background:transparent;box-shadow:none;cursor:default}
@a .pt:last-child{border-bottom:2px solid var(--st-ink)}
@a .pt .idx{order:0;color:var(--st-a1);font:300 2.5rem/1 var(--bt-disp);letter-spacing:-.04em}
@a .pt h3{color:var(--st-ink);font:800 clamp(1.75rem,3.6vw,3rem)/.95 var(--bt-disp);letter-spacing:-.04em;overflow-wrap:anywhere}
@a .pt p{margin:0;color:var(--st-muted);font-size:1.0625rem}
@a .plan{display:grid;grid-template-columns:minmax(0,1.3fr) auto minmax(0,1fr) auto;align-items:center;gap:1rem 2rem;min-height:0;padding:1.75rem 0;border:0;border-top:2px solid var(--st-ink);border-radius:0;background:transparent;color:var(--st-ink);box-shadow:none;cursor:default}
@a .plan:nth-child(n){background:transparent}
@a .plan:last-child{border-bottom:2px solid var(--st-ink)}
@a .plan h3{grid-column:1;color:var(--st-ink);font:800 clamp(1.75rem,3.6vw,3rem)/.95 var(--bt-disp)}
@a .plan .price{grid-column:2;font-size:clamp(2.5rem,6vw,5rem);line-height:.9;letter-spacing:-.05em;color:var(--st-ink)}
@a .plan:nth-child(2) .price{color:var(--st-a1)}
@a .plan .per{display:inline;color:var(--st-muted);font:400 1rem var(--font);letter-spacing:0}
@a .plan p{grid-column:3;margin:0;color:var(--st-muted)}
@a .plan .btn.ghost{grid-column:4}
@a .lp-head{padding:3rem 0 1.5rem}
@a .lp-head h1{font:800 clamp(2.5rem,8vw,7rem)/.9 var(--bt-disp);letter-spacing:-.05em;text-wrap:balance}
@a .lp-head .lede{font-size:1.125rem}
@a .lp-fw{margin-top:4rem}
@a .lp-end{display:flex;flex-direction:column;gap:2rem}
@a .lp-el,@a .lp-er{display:flex;flex-direction:column;gap:1.5rem}
@a .lp-big{padding:0;border-radius:0;background:transparent;color:var(--st-ink)}
@a .lp-big h2{max-width:none;color:var(--st-ink);font:800 clamp(2.5rem,9vw,8rem)/.9 var(--bt-disp);letter-spacing:-.05em}
@a .lp-cta{display:flex;align-items:center;padding:0;border:0;background:none;color:var(--st-ink)}
@a .lp-cta .lpb{min-height:3.5rem;padding:0 2rem;border-radius:8px;background:var(--st-action);color:var(--st-on-action);font:800 1rem/1.1 var(--bt-disp);letter-spacing:.08em;text-transform:uppercase}
@a .lp-cta .lpb::after,@a .lp-cta .ic{display:none}
@a .lp-art{display:none}
@a .lp-links{display:flex;flex-direction:row;flex-wrap:wrap;align-items:center;gap:1rem 2rem;padding:1.5rem 0 0;border-radius:0;border-top:2px solid var(--st-ink);background:transparent}
@a .lp-foot nav{display:flex;flex-wrap:wrap;gap:.25rem 1.5rem}
@a .lp-foot nav a{color:var(--st-ink);font:300 1rem/1.2 var(--bt-disp);letter-spacing:.06em;text-transform:uppercase}
@a .lp-foot nav a.on{font-weight:800;box-shadow:0 2px 0 var(--st-a1)}
@a .lp-fine{color:var(--st-muted)}
@container (max-width:56rem){@st .app .pt:nth-child(n){grid-template-columns:3.5rem minmax(0,1fr)}@st .app .pt p{grid-column:2}@st .app .plan{grid-template-columns:minmax(0,1fr) auto}@st .app .plan p,@st .app .plan .btn.ghost{grid-column:1/-1}}
`

const btShopCSS = `
@s .ann{min-height:0;padding:.5rem var(--gutter);background:var(--st-ink);color:var(--st-bg)}
@s .ann p{color:var(--st-bg);font:400 .8125rem/1.2 var(--bt-disp);letter-spacing:.16em;text-transform:uppercase}
@s .sh{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 1.5rem;width:calc(100% - 2 * var(--gutter));max-width:76rem;min-height:0;padding:1.25rem 0;border:0;background:transparent}
@s .wm{justify-self:auto;color:var(--st-ink);font:800 1.25rem/1 var(--bt-disp);letter-spacing:-.03em;text-align:left;text-transform:uppercase}
@s .sh nav{display:flex;flex:1;flex-wrap:wrap;gap:.25rem 1.5rem;justify-content:flex-end;max-width:none;padding:0;overflow:visible;mask:none;animation:none}
@s .sh nav a{padding:.25rem 0;color:var(--st-ink);font:300 1rem/1.2 var(--bt-disp);letter-spacing:.06em;text-decoration:none;text-transform:uppercase}
@s .sh nav a[aria-current]{font-weight:800;box-shadow:0 2px 0 var(--st-a1)}
@s .sh .srch{display:none}
@s .tools{margin-left:0}
@s .cartl{gap:.5rem;color:var(--st-ink)}
@s .bag{width:auto;height:auto;display:inline-flex;gap:.375rem;align-items:center}
@s .bag b{position:static;min-width:1.5rem;height:1.5rem;border-radius:50%;background:var(--st-a1);color:var(--st-on-a1);font-weight:800}
@s .sx{width:calc(100% - 2 * var(--gutter));max-width:76rem}
@s .tbar{min-height:0;margin:1.5rem 0 0;gap:.75rem 1.25rem}
@s .tbar .tf{padding:.25rem 0;border:0;border-radius:0;background:transparent;box-shadow:0 2px 0 var(--st-ink);color:var(--st-ink);font:800 .8125rem/1.2 var(--bt-disp);letter-spacing:.1em;text-transform:uppercase}
@s .tbar .lb,@s .tbar .cnt{color:var(--st-muted);font:400 .8125rem/1.2 var(--bt-disp);letter-spacing:.1em;text-transform:uppercase}
@s .shelf{display:flex;flex-direction:column;gap:0;margin-top:1rem}
@s .product{display:grid;grid-template-columns:minmax(0,1.6fr) minmax(0,1fr) auto auto;align-items:center;gap:.5rem 2rem;grid-row:auto;padding:1.5rem 0;overflow:visible;border:0;border-top:2px solid var(--st-ink);border-radius:0;background:transparent;box-shadow:none;cursor:default}
@s .product:last-child{border-bottom:2px solid var(--st-ink)}
@s .product>.plate{display:none}
@s .product>h3{grid-column:1;grid-row:1;margin:0;color:var(--st-ink);font:800 clamp(1.75rem,4vw,3.5rem)/.95 var(--bt-disp);letter-spacing:-.04em;overflow-wrap:anywhere}
@s .product>.t{grid-column:2;grid-row:1;margin:0;color:var(--st-muted);font-size:1rem}
@s .product>.cost{grid-column:3;grid-row:1;margin:0;color:var(--st-ink)}
@s .product .price{font-size:clamp(1.75rem,3vw,2.5rem);line-height:1;color:var(--st-ink)}
@s .cost .per{color:var(--st-muted);font-size:.875rem;font-weight:400}
@s .cost .was{color:var(--st-muted)}
@s .product>footer{grid-column:4;grid-row:1;margin:0;padding:0}
@s .product>footer .btn{width:auto;min-height:2.75rem;padding:0 1.25rem;font-size:.8125rem}
@s .badge{position:static;display:inline-block;margin:0;padding:.125rem .625rem;border-radius:999px;background:var(--st-a1);color:var(--st-on-a1);font:800 .75rem/1.4 var(--bt-disp);letter-spacing:.08em;text-transform:uppercase;box-shadow:none}
@s .sf{width:100%;max-width:none;margin:5rem 0 0;padding:0 var(--gutter) 1.25rem;border-top:2px solid var(--st-ink);background:transparent;color:var(--st-ink)}
@s .fg{max-width:76rem;padding:2.5rem 0;border:0}
@s .fh{color:var(--st-ink);font:800 1.125rem/1.1 var(--bt-disp);letter-spacing:-.02em;text-transform:uppercase}
@s .fc,@s .fs,@s .fsub,@s .fc a{color:var(--st-ink);font-weight:400}
@s .fs{max-width:76rem;border-top:2px solid var(--st-ink)}
@s .nlf{border:0;border-radius:8px;background:var(--st-surface);color:var(--st-ink);box-shadow:inset 0 0 0 2px var(--st-ink)}
@s .nlf .em{color:var(--st-muted)}
@s .pdx{max-width:none;padding-top:2rem;gap:2.5rem}
@s .gal .plate.pa{display:none}
@s .gal{display:none}
@s .info h1{color:var(--st-ink);font:800 clamp(3rem,9vw,8rem)/.9 var(--bt-disp);letter-spacing:-.05em}
@s .info .eyb{display:inline-block;color:var(--st-muted);font:400 .875rem/1.4 var(--bt-disp);letter-spacing:.18em;text-transform:uppercase}
@s .info .cost,@s .pdx .cost{color:var(--st-ink)}
@s .pdx .cost .price,@s .price.big{font-size:clamp(2.5rem,6vw,5rem);line-height:.9;color:var(--st-a1)}
@s .opt .lbl,@s .ql{color:var(--st-muted);font:400 .8125rem/1.2 var(--bt-disp);letter-spacing:.14em;text-transform:uppercase}
@s .pill span{min-height:2.75rem;padding:0 1.25rem;border:0;border-radius:8px;background:transparent;box-shadow:inset 0 0 0 2px var(--st-ink);color:var(--st-ink);font:800 .9375rem/1 var(--bt-disp);letter-spacing:.06em;text-transform:uppercase}
@s .pill:has(input:checked) span{background:var(--st-ink);color:var(--st-bg)}
@s .pill:has(input:focus-visible) span{outline:3px solid var(--st-a1);outline-offset:3px}
@s .qty{border:0;border-radius:8px;background:transparent;box-shadow:inset 0 0 0 2px var(--st-ink);color:var(--st-ink);font-weight:800;min-height:3.5rem}
@s .buyrow{gap:1rem}
@s .buyrow .btn{min-height:3.5rem}
@s .accs{border-top:0;display:flex;flex-direction:column;gap:0}
@s .acc{border:0;border-top:2px solid var(--st-ink);border-radius:0;background:transparent}
@s .acc summary{padding:1rem 0;color:var(--st-ink);font:800 1.25rem/1.2 var(--bt-disp);letter-spacing:-.02em;text-transform:uppercase}
@s .acc p{padding:0 0 1rem;color:var(--st-ink)}
@s .rel{max-width:76rem}
@s .rel h2{margin-bottom:1rem;font:800 clamp(2.5rem,6vw,5rem)/.9 var(--bt-disp);letter-spacing:-.05em}
@s .rcs{display:flex;flex-direction:column;gap:0}
@s .rc{display:grid;grid-template-columns:minmax(0,1fr) auto;align-items:center;gap:.5rem 2rem;padding:1rem 0;border:0;border-top:2px solid var(--st-ink);border-radius:0;background:transparent}
@s .rc .plate{display:none}
@s .rc h3,@s .rc .cost{margin:0;color:var(--st-ink)}
@s .rc h3{font:800 clamp(1.5rem,3vw,2.5rem)/.95 var(--bt-disp)}
@s .cartpg .sp{padding:2rem 0 1.5rem}
@s .th{border-bottom:2px solid var(--st-ink);color:var(--st-muted);font:400 .8125rem/1.2 var(--bt-disp);letter-spacing:.14em;text-transform:uppercase}
@s .lines{display:flex;flex-direction:column;gap:0;margin-top:0}
@s .line{padding:1.25rem 0;border:0;border-bottom:2px solid var(--st-ink);border-radius:0;background:transparent}
@s .line .plate{display:none}
@s .line .rt b{color:var(--st-ink);font:800 clamp(1.5rem,3vw,2.25rem)/.95 var(--bt-disp);letter-spacing:-.03em;text-transform:uppercase}
@s .line .lu,@s .line .lu .price,@s .line .rt small{color:var(--st-muted)}
@s .lq{min-height:2.75rem;border:0;border-radius:8px;background:transparent;box-shadow:inset 0 0 0 2px var(--st-ink);color:var(--st-ink);font-weight:800}
@s .rm{border:0;border-radius:50%;background:var(--st-ink);color:var(--st-bg)}
@s .sumpanel{position:static;width:min(100%,26rem);justify-self:end;align-self:end;gap:1rem;padding:1.25rem 0 0;border:0;border-top:2px solid var(--st-ink);border-radius:0;background:transparent;color:var(--st-ink);text-align:left}
@s .sumtot{justify-content:space-between}
@s .sumtot span,@s .sumtot b{color:var(--st-ink);font:800 2.25rem/1 var(--bt-disp);letter-spacing:-.04em;text-transform:uppercase}
@s .note{color:var(--st-muted);font-weight:400;font-size:.875rem}
@s .sumpanel .btn{width:100%;min-height:3.5rem}
@media(max-width:40rem){@st .app.shop[data-flavour] .sh .bg{display:none}@st .app.shop[data-flavour] .sh nav{display:none}}
@container (max-width:52rem){@st .app.shop[data-flavour] .product{grid-template-columns:minmax(0,1fr) auto}@st .app.shop[data-flavour] .product>.t{grid-column:1;grid-row:2}@st .app.shop[data-flavour] .product>.cost{grid-column:2;grid-row:1}@st .app.shop[data-flavour] .product>footer{grid-column:1/-1;grid-row:3}}
`

const btCountdownCSS = `
@c{--cd-pad:var(--gutter);background:transparent}
@c .cd-ebar{position:static;display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.5rem 1.5rem;width:100%;max-width:none;margin:0;padding:1.25rem max(var(--gutter),calc(50% - 38rem));border:0;background:transparent;color:var(--st-ink)}
@c .cd-mono{display:flex;align-items:center;gap:.5rem;color:var(--st-ink)}
@c .cd-mono svg{display:none}
@c .cd-mono span{color:var(--st-ink);font:800 1.125rem/1 var(--bt-disp);letter-spacing:-.02em;text-transform:uppercase}
@c .cd-elinks{display:flex;flex-wrap:wrap;gap:.25rem 1.5rem;margin-left:auto}
@c .cd-elinks a{color:var(--st-ink);font:300 1rem/1.2 var(--bt-disp);letter-spacing:.06em;text-transform:uppercase}
@c .cd-elinks a.on,@c .cd-elinks a[aria-current]{font-weight:800;box-shadow:0 2px 0 var(--st-a1)}
@c .cd-ebar .btn{min-height:2.75rem;padding:0 1.25rem;font-size:.8125rem}
@c .cd-dots{display:none}
@c .cd-mast.bt-hero{width:calc(100% - 2 * var(--gutter));max-width:76rem;margin-inline:auto}
@c .bt-sub{margin-top:1.5rem;padding-top:1.25rem;gap:1rem}
@c .cd-date{display:flex;flex-wrap:wrap;gap:.25rem 1rem;color:var(--st-ink);font:800 1.25rem/1.2 var(--bt-disp);letter-spacing:-.02em;text-transform:uppercase}
@c .cd-date em{font-style:normal;color:var(--st-link);font-weight:400}
@c .bt-sub .lede{max-width:34rem;font-size:1.125rem;font-style:normal;color:var(--st-ink)}
@c .bt-clock{width:100%;margin-top:2rem}
@c .clk{width:100%}
@c .clock{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:.5rem 2rem;max-width:none;padding:0;border:0}
@c .clock>div{display:flex;flex-direction:column;align-items:flex-start;gap:.25rem;padding:0;min-width:0;border-top:2px solid var(--st-ink)}
@c .clock>div::before{display:none}
@c .clock b{padding-top:.5rem;color:var(--st-ink);font:800 clamp(4rem,17vw,16rem)/.82 var(--bt-disp);letter-spacing:-.06em;font-variant-numeric:tabular-nums}
@c .clock>div:nth-child(2n) b{font-weight:300}
@c .clock>div:nth-child(3) b{color:var(--st-a1)}
@c .bt-cdhero .bt-h1{font-size:clamp(2.25rem,calc(100cqi / (var(--bt-n) * .68)),6rem)}
@container (min-width:56rem){@st .app.cd[data-look] .clock{grid-template-columns:repeat(4,minmax(0,1fr));gap:.5rem 1.5rem}@st .app.cd[data-look] .clock b{font-size:clamp(4rem,11.5vw,11rem)}}
@c .clock span{margin:0;color:var(--st-muted);font:400 .875rem/1 var(--bt-disp);letter-spacing:.18em;text-transform:uppercase}
@c .when{color:var(--st-muted);font:400 .9375rem/1.3 var(--font);font-style:normal}
@c .cd-begin{display:inline-block;margin-top:1.5rem;color:var(--st-link);font:800 .875rem/1 var(--bt-disp);letter-spacing:.14em;text-transform:uppercase;text-decoration:underline;text-decoration-thickness:2px;text-underline-offset:5px}
@c .cd-ch{display:grid;grid-template-columns:minmax(0,18rem) minmax(0,1fr);gap:2rem 3rem;width:calc(100% - 2 * var(--gutter));max-width:76rem;margin-inline:auto;padding:3.5rem 0 0;border:0}
@c .cd-ch.first{padding-top:2rem}
@c .cd-side{gap:.75rem}
@c .cd-side .lbl{display:block;color:var(--st-muted);font:400 .8125rem/1.2 var(--bt-disp);letter-spacing:.18em;text-transform:uppercase}
@c .cd-side h2,@c h1.cd-t{font:800 clamp(2rem,3.2vw,2.75rem)/.9 var(--bt-disp);letter-spacing:-.05em;overflow-wrap:anywhere}
@c .cd-side .lede{font-size:1.125rem;font-style:normal;color:var(--st-ink)}
@c .sched{display:flex;flex-direction:column;gap:0}
@c .sched .row{display:grid;grid-template-columns:7rem minmax(0,1fr);align-items:baseline;gap:1rem 1.5rem;padding:1.25rem 0;border:0;border-top:2px solid var(--st-ink);background:transparent;cursor:default}
@c .sched .row:last-child{border-bottom:2px solid var(--st-ink)}
@c .sched .t{justify-self:start;padding:0;background:transparent;color:var(--st-a1);font:300 clamp(1.75rem,3vw,2.5rem)/1 var(--bt-disp);letter-spacing:-.04em;font-variant-numeric:tabular-nums;text-transform:none}
@c .sched .rt b{color:var(--st-ink);font:800 clamp(1.75rem,3.4vw,3rem)/.95 var(--bt-disp);letter-spacing:-.04em;text-transform:uppercase}
@c .sched .rt small{display:block;margin-top:.375rem;color:var(--st-muted);font-size:1rem;font-style:normal}
@c .sched .meta{color:var(--st-ink);font:400 .875rem/1.2 var(--bt-disp);letter-spacing:.1em;text-transform:uppercase}
@c .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
@c .cd-sign{display:flex;flex-direction:column;align-items:flex-start;gap:.75rem;width:calc(100% - 2 * var(--gutter));max-width:76rem;margin:4rem auto 0;padding:2rem 0 0;border-top:2px solid var(--st-ink);background:transparent;color:var(--st-ink);text-align:left}
@c .cd-sign svg{display:none}
@c .cd-sign b{color:var(--st-ink);font:800 clamp(2.5rem,9vw,8rem)/.9 var(--bt-disp);font-style:normal;letter-spacing:-.05em;text-transform:uppercase;overflow-wrap:anywhere}
@c .cd-sign span{color:var(--st-muted);font:400 .875rem/1.2 var(--bt-disp);letter-spacing:.18em;text-transform:uppercase}
@c .cd-foot{width:100%;max-width:none;margin:3rem 0 0;padding:1.25rem max(var(--gutter),calc(50% - 38rem));background:transparent;color:var(--st-muted);font:400 .8125rem/1.2 var(--bt-disp);letter-spacing:.14em;text-transform:uppercase}
@c .cd-choices{gap:1rem}
@c .cd-choice{padding:1.25rem;border:0;border-radius:8px;background:transparent;box-shadow:inset 0 0 0 2px var(--st-ink);color:var(--st-ink)}
@c .cd-choice b{color:var(--st-ink);font:800 1.5rem/.95 var(--bt-disp);letter-spacing:-.03em;text-transform:uppercase}
@c .cd-choice span{color:var(--st-muted)}
@c .cd-choice[aria-pressed=true]{background:var(--st-ink);box-shadow:none}
@c .cd-choice[aria-pressed=true] b,@c .cd-choice[aria-pressed=true] span{color:var(--st-bg)}
@c .fld .lbl{color:var(--st-muted);font:400 .8125rem/1.2 var(--bt-disp);letter-spacing:.14em;text-transform:uppercase}
@c .inp{min-height:3.25rem;border:0;border-radius:8px;background:var(--st-surface);box-shadow:inset 0 0 0 2px var(--st-ink);color:var(--st-ink);font-weight:500}
@c .acts .btn,@c .btn.lg{width:auto;min-height:3.5rem;padding:0 2rem}
@container (max-width:40rem){@st .app.cd[data-look] .cd-elinks{display:none}}
@container (max-width:56rem){@st .app.cd[data-look] .cd-ch{grid-template-columns:minmax(0,1fr);gap:1.5rem;padding-top:2.5rem}}
@container (max-width:36rem){@st .app.cd[data-look] .sched .row{grid-template-columns:minmax(0,1fr);gap:.5rem}}
`

const btBlogCSS = `
@st .app:has(.bp) .mn{padding:0 var(--gutter)}
@st .app .sq{width:2.5rem;height:2.5rem;border:0;border-radius:50%;background:transparent;box-shadow:inset 0 0 0 2px var(--st-ink);color:var(--st-ink)}
@st .app .sq:hover{background:var(--st-ink);color:var(--st-bg)}
@st .app .tbi{margin-left:auto}
@b{max-width:76rem}
@b .bh.bt-hero{display:flex;padding:3.5rem 0 2.5rem}
@b .bh .bt-sub .lede{display:block;margin:0;max-width:34rem;color:var(--st-ink);font:400 1.125rem/1.5 var(--font);letter-spacing:0}
@b .pl{display:none}
@b .fr{display:block;margin-top:2rem}
@b .fr .ft{padding:1.5rem 0;border-top:2px solid var(--st-ink);background:transparent;color:var(--st-ink);font-family:var(--font)}
@b .fr h2{max-width:none;color:var(--st-ink);font:800 clamp(2.5rem,7vw,6rem)/.9 var(--bt-disp);letter-spacing:-.05em}
@b .fr .deck{max-width:34rem;margin-top:1rem;color:var(--st-ink);font-size:1.125rem}
@b .fr .mr,@b .fr .mr *,@b .fr .cnt2{color:var(--st-muted)}
@b .fr .btn.chip{margin-top:1.5rem;min-height:2.75rem;font-size:.8125rem}
@b .fr .sq{box-shadow:inset 0 0 0 2px var(--st-ink);color:var(--st-ink)}
@b .mr{display:flex;align-items:center;gap:.75rem;margin-bottom:.75rem;color:var(--st-muted);font:400 .875rem/1.2 var(--bt-disp);letter-spacing:.1em;text-transform:uppercase}
@b .mr .more{display:none}
@b .pg{padding-top:1rem}
@b .cnt2{color:var(--st-muted);font:400 .8125rem/1.2 var(--bt-disp);letter-spacing:.14em;text-transform:uppercase}
@b .idx{margin-top:3rem}
@b .stat{padding-bottom:1rem;border-bottom:2px solid var(--st-ink);color:var(--st-muted);font:400 .8125rem/1.2 var(--bt-disp);letter-spacing:.14em;text-transform:uppercase}
@b .stat b{font:800 1.5rem/1 var(--bt-disp);color:var(--st-a1)}
@b .ctl{min-height:2.5rem;padding:0 1.25rem;border:0;border-radius:8px;background:transparent;box-shadow:inset 0 0 0 2px var(--st-ink);color:var(--st-ink);font:800 .8125rem var(--bt-disp);letter-spacing:.08em;text-transform:uppercase}
@b .cards{display:flex;flex-direction:column;gap:0;margin-top:1rem}
@b .story{display:flex;flex-direction:column;gap:.5rem;padding:1.5rem 0 1.75rem;overflow:visible;border:0;border-top:2px solid var(--st-ink);border-radius:0;background:transparent;cursor:default}
@b .story:last-child{border-bottom:2px solid var(--st-ink)}
@b .story .mr{order:0;margin:0}
@b .story .mr *{color:var(--st-muted)}
@b .story :is(h2,h3){order:1;max-width:none;margin:0;padding:0;color:var(--st-ink);font:800 clamp(2.25rem,6.2vw,6rem)/.92 var(--bt-disp);letter-spacing:-.05em;overflow-wrap:anywhere}
@b .story .deck{order:2;max-width:38rem;margin:.5rem 0 0;color:var(--st-muted);font-size:1.0625rem}
@b .bf{margin:4rem calc(50% - 50vw) 0;padding:1.5rem max(var(--gutter),calc(50vw - 38rem));border:0;border-top:2px solid var(--st-ink);background:transparent;color:var(--st-ink);font:400 .8125rem/1.2 var(--bt-disp);letter-spacing:.14em;text-transform:uppercase}
@b .bf>span,@b .bf a{color:var(--st-ink);font-weight:800}
@b .toc{position:static;height:auto;margin:1.5rem 0 2.5rem;padding:.75rem 0;border:0;border-top:2px solid var(--st-ink);background:transparent;color:var(--st-ink);font:800 .875rem var(--bt-disp);letter-spacing:.08em;text-transform:uppercase}
@b .toc *{color:var(--st-ink)}
@b .ah{padding-top:0}
@b .ah h1{font:800 clamp(3rem,10vw,9rem)/.88 var(--bt-disp);letter-spacing:-.05em}
@b .ah .eyb{display:inline-block;color:var(--st-muted);font:400 .875rem/1.4 var(--bt-disp);letter-spacing:.18em;text-transform:uppercase}
@b .ar{gap:2.5rem}
@b .copy p{font-size:1.125rem;line-height:1.65;color:var(--st-ink)}
@b .copy h2{font:800 clamp(2rem,4vw,3.25rem)/.92 var(--bt-disp);letter-spacing:-.04em}
@b .side>div{margin-bottom:1rem;padding:.75rem 0;border-top:2px solid var(--st-ink)}
@b .side dt{font:400 .8125rem/1.2 var(--bt-disp);letter-spacing:.14em;text-transform:uppercase;color:var(--st-muted)}
@b .side dd{color:var(--st-ink)}
@b .thr{max-width:none;margin-top:2rem}
`

const btPortfolioCSS = `
@p{max-width:76rem}
@st .app:has(.pf) .mn{padding:0 var(--gutter)}
@p .pfh.bt-hero{display:flex;padding:3.5rem 0 2.5rem}
@p .pfh .bt-sub .cnt{margin:0;max-width:34rem;color:var(--st-ink);font:400 1.125rem/1.5 var(--font)}
@p .work{display:flex;flex-direction:column;gap:0;margin-top:1rem}
@p .tile{display:grid;grid-template-columns:minmax(0,1.6fr) minmax(0,1fr) auto;align-items:baseline;gap:.5rem 2rem;padding:1.5rem 0;overflow:visible;border:0;border-top:2px solid var(--st-ink);border-radius:0;background:transparent;box-shadow:none}
@p .tile:last-child{border-bottom:2px solid var(--st-ink)}
@p .tile .pl,@p .tile>svg{display:none}
@p .tile h2{grid-column:1;margin:0;color:var(--st-ink);font:800 clamp(2rem,5vw,4.5rem)/.92 var(--bt-disp);letter-spacing:-.05em;overflow-wrap:anywhere}
@p .tile p{grid-column:2;margin:0;color:var(--st-muted);font-size:1rem}
@p .tile .stamp{grid-column:3;margin:0;padding:0;background:transparent;color:var(--st-a1);font:300 clamp(1.5rem,3vw,2.25rem)/1 var(--bt-disp);letter-spacing:-.04em}
@p .wd{padding:.5rem 1rem;border:0;border-radius:8px;background:var(--st-ink);color:var(--st-bg);font:800 .8125rem/1.2 var(--bt-disp);letter-spacing:.08em;text-transform:uppercase}
@p .wd b{font-weight:800}
@p .pff{margin:3rem calc(50% - 50vw) 0;padding:2rem max(var(--gutter),calc(50vw - 38rem)) 1.5rem;border:0;border-top:2px solid var(--st-ink);background:transparent;color:var(--st-ink)}
@p .pff .fw text{fill:var(--st-ink);font-family:var(--bt-disp);font-weight:800;text-transform:uppercase}
@p .pff .fl{color:var(--st-ink);font:400 .875rem var(--bt-disp);letter-spacing:.1em;text-transform:uppercase}
@p .pff :is(a,p,span,small,div){color:var(--st-ink)}
@p .hero-plate,@p .pair{display:none}
@p .facts{gap:1rem}
@p .facts>div{padding:1rem 0;border:0;border-top:2px solid var(--st-ink);border-radius:0;background:transparent}
@p .facts dt{color:var(--st-muted);font:400 .8125rem/1.2 var(--bt-disp);letter-spacing:.14em;text-transform:uppercase}
@p .facts dd{color:var(--st-ink);font:800 1.5rem/1 var(--bt-disp);letter-spacing:-.03em;text-transform:uppercase}
@p .tags li{padding:.25rem .75rem;border:0;border-radius:999px;background:transparent;box-shadow:inset 0 0 0 2px var(--st-ink);color:var(--st-ink);font:800 .8125rem/1.2 var(--bt-disp);letter-spacing:.08em;text-transform:uppercase}
@p .dsc .cnt{color:var(--st-ink)}
@container (max-width:48rem){@st .app .pf .tile{grid-template-columns:minmax(0,1fr) auto}@st .app .pf .tile p{grid-column:1;grid-row:2}}
`

const btGameCSS = `
@a .page[data-layout^=game] .ph{padding-bottom:1rem}
@a .bar{height:.75rem;border-radius:999px;background:transparent;box-shadow:inset 0 0 0 2px var(--st-ink)}
@a .bar i{border-radius:999px;background:var(--st-a1)}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-muted);font:400 .8125rem/1.2 var(--bt-disp);letter-spacing:.14em;text-transform:uppercase}
@a .gm .board{gap:.75rem}
@a .cell{border:0;border-radius:8px;background:transparent;box-shadow:inset 0 0 0 2px var(--st-ink)}
@a .cell:hover{background:var(--st-surface)}
@a .cell.lit{background:var(--st-a1);box-shadow:none}
@a .hud .row,@a .ctl .rows .row{padding:.75rem 0;border:0;border-top:2px solid var(--st-ink);background:transparent}
@a .hud .big{font:800 clamp(3rem,7vw,6rem)/.85 var(--bt-disp);letter-spacing:-.06em;color:var(--st-ink)}
@a .rank{color:var(--st-a1);font:800 1.125rem/1 var(--bt-disp)}
@a .gcab{border:0;background:transparent;box-shadow:inset 0 0 0 2px var(--st-ink)}
@a .gbg,@a .ghud,@a .gstage{border-color:var(--st-line);background:var(--st-surface)}
@a .gbar{border:0;background:transparent;box-shadow:inset 0 0 0 2px var(--st-ink)}
@a .gbar i{background:var(--st-a1)}
@a .gtit h1{font:800 2.5rem/.9 var(--bt-disp);letter-spacing:-.05em}
`
