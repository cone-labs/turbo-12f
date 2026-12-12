package ui

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Swiss / International Typographic Style, drawn after design/mock-references/art-styles.md section 4.1 and its proof page swiss.html:
// an exposed 12-column grid, a flush-left lowercase grotesk set tight and huge, hairline and 2px rules in place of boxes, zero radius,
// no shadow, and one signal colour used where it means something (the last word, a square before the action, a dot, an alarm). Every gap
// is a multiple of one 8px unit. Precision is the point: the loudness is the size of the type, never decoration.
func init() {
	registerStyle(artStyle{
		ID:     "swiss",
		Tokens: swissTokens,
		CSS:    swissCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   (*mockCtx).swLandingHero,
			"shop":      (*mockCtx).swShopHero,
			"countdown": (*mockCtx).swCountdownHero,
			"blog":      (*mockCtx).swBlogHero,
			"portfolio": (*mockCtx).swPortfolioHero,
			"game":      (*mockCtx).swGameHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "not the style's: the calm shop, the paper blog and the studio portfolio draw their own chevrons, pagers and go-arrows that the house look draws in other flavours; no hero, button or link of this style adds an arrow",
			slopTilt:   "not the style's: the shop's product drawings and the blog's plate art carry rotated shapes in the template's own inline SVG; the style's CSS rotates nothing",
		},
	})
}

// ---------- tokens ----------

// swissTokens: the page is the project's own paper and ink (light or dark; the style has both). The action is the ink itself, a
// rectangle in the text colour; the project's most saturated colour that holds three to one on the page becomes the one signal (large
// type, rules, a square, a dot) and a quieter copy of it reads as small text. A project with no saturated colour gets a signal red.
func swissTokens(th rolecontext.MockTheme) styleTokens {
	t := baseTokens(th)
	t.Bg = th.Background
	t.Surface = th.Surface
	if rolecontext.Contrast(t.Surface, t.Bg) < 1.03 {
		t.Surface = mix(t.Bg, th.Text, .05)
	}
	t.Ink = holdOn(th.Text, 7, t.Bg, t.Surface)
	t.Muted = holdOn(th.Muted, styleTextRatio, t.Bg, t.Surface)
	t.Line = t.Ink
	sig := ""
	for _, c := range []string{th.Primary, th.Secondary, th.Accent} {
		if _, s, _ := hslOf(c); s >= .4 && rolecontext.Contrast(c, t.Bg) >= 3 {
			sig = c
			break
		}
	}
	if sig == "" {
		for _, c := range []string{th.Primary, th.Secondary, th.Accent} {
			if _, s, _ := hslOf(c); s >= .4 {
				sig = holdOn(c, 3, t.Bg)
				break
			}
		}
	}
	if sig == "" {
		sig = holdOn("#e4231f", 3, t.Bg)
	}
	t.Action, t.OnAction = t.Ink, t.Bg
	t.A1, t.A2, t.A3 = sig, t.Ink, mix(t.Bg, t.Ink, .14)
	t.OnA1, t.OnA2, t.OnA3 = labelOn(t.A1), labelOn(t.A2), labelOn(t.A3)
	t.Link = holdOn(sig, styleTextRatio, t.Bg, t.Surface)
	t.Extra = map[string]string{"sig": sig, "hair": mix(t.Bg, t.Ink, .22), "sunk": mix(t.Bg, t.Ink, .14)}
	return t.finish()
}

// ---------- the headline ----------

// swHeadline is the page's one h1: set as given and lowercased by the style's CSS; the last word takes the signal when there is more
// than one. The size shrinks with the longest word and with the length, so no word is wider than the column.
func swHeadline(class, text string) string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return `<h1 class="` + class + `"></h1>`
	}
	longest, total := 0, utf8.RuneCountInString(strings.Join(words, " "))
	for _, w := range words {
		longest = max(longest, utf8.RuneCountInString(w))
	}
	k := 1.0
	if longest > 11 {
		k = max(11/float64(longest), .3)
	}
	switch {
	case total > 52:
		k = min(k, .6)
	case total > 34:
		k = min(k, .78)
	case total > 22:
		k = min(k, .9)
	}
	head, last := strings.Join(words[:len(words)-1], " "), words[len(words)-1]
	if head != "" {
		head += " "
	}
	ac := esc(last)
	if len(words) > 1 {
		ac = `<span class="ac">` + esc(last) + `</span>`
	}
	if k < .6 {
		class += " sw-small"
	}
	return fmt.Sprintf(`<h1 class="%s" style="--sw-k:%.2f">%s%s</h1>`, class, k, esc(head), ac)
}

// swRow is one line of a data list: a key in 600 and a value in muted, as the proof's "Bakes / Find us / Order by".
type swRow struct{ Key, Val, Screen string }

func swList(rows []swRow, c *mockCtx) string {
	if len(rows) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<dl class="sw-data">`)
	for _, r := range rows {
		val := esc(r.Val)
		if r.Screen != "" {
			val = fmt.Sprintf(`<a href="%s" data-screen="%s">%s</a>`, esc(c.screenURL(r.Screen)), esc(r.Screen), val)
		}
		fmt.Fprintf(&b, `<div><dt>%s</dt><dd>%s</dd></div>`, esc(r.Key), val)
	}
	b.WriteString(`</dl>`)
	return b.String()
}

// swShort is the first sentence of a text, cut at a word when it is longer than n runes.
func swShort(s string, n int) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, ".!?"); i > 0 && i < len(s)-1 {
		s = s[:i]
	}
	r := []rune(s)
	if len(r) <= n {
		return strings.TrimRight(s, ".")
	}
	cut := strings.LastIndex(string(r[:n]), " ")
	if cut < n/2 {
		cut = len(string(r[:n]))
	}
	return strings.TrimRight(string(r[:n])[:cut], " ,;:") + "…"
}

// swPageRows indexes the screens of the project: the screen's name against its headline, each a link, the way a contents list reads.
func swPageRows(c *mockCtx) []swRow {
	var rows []swRow
	for _, s := range c.spec.Screens[:min(len(c.spec.Screens), 3)] {
		if s.Headline != "" {
			rows = append(rows, swRow{Key: s.Name, Val: swShort(s.Headline, 44), Screen: s.ID})
		}
	}
	if len(rows) < 2 {
		rows = nil
		for _, it := range c.scr.Items[:min(len(c.scr.Items), 3)] {
			rows = append(rows, swRow{Key: swShort(it.Title, 22), Val: swShort(firstOf(it.Meta, it.Text), 40)})
		}
	}
	return rows
}

func firstOf(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

// swSide is the right-hand block of a hero: the caption and the data list, or nothing when both are empty.
func swSide(c *mockCtx, rows []swRow) string {
	cap, list := swCaption(c), swList(rows, c)
	if cap == "" && list == "" {
		return ""
	}
	return `<div class="sw-side">` + cap + list + `</div>`
}

// swCaption is the one line of context a data list opens with: the screen's eyebrow, else nothing.
func swCaption(c *mockCtx) string {
	if e := strings.TrimSpace(c.scr.Eyebrow); e != "" {
		return `<p class="sw-cap">` + esc(e) + `</p>`
	}
	return ""
}

// ---------- heroes ----------

func (c *mockCtx) swLandingHero() string {
	s := c.scr
	rows := swPageRows(c)
	return `<header class="sw-hero" data-k="hero">` + swHeadline("sw-h1", s.Headline) +
		`<div class="sw-lede">` + pText(s.Tagline, "lede") + `</div>` + swSide(c, rows) + c.ctaButton("lg") + `</header>`
}

func (c *mockCtx) swShopHero() string {
	s := c.scr
	var low, high float64
	var lowS, highS string
	n := 0
	for _, it := range s.Items {
		if q, _, ok := priceOf(it); ok {
			head := strings.TrimSpace(priceHead.FindString(it.Meta))
			if n == 0 || q.Value < low {
				low, lowS = q.Value, head
			}
			if n == 0 || q.Value > high {
				high, highS = q.Value, head
			}
			n++
		}
	}
	rows := []swRow{{Key: "Items", Val: fmt.Sprint(len(s.Items))}}
	if n > 0 {
		rows = append(rows, swRow{Key: "From", Val: lowS})
		if high > low {
			rows = append(rows, swRow{Key: "Up to", Val: highS})
		}
	}
	link := ""
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			link = c.screenLink("link sw-go", cart, esc(s.Cta))
		} else {
			link = `<span class="link sw-go">` + esc(s.Cta) + `</span>`
		}
	}
	return `<header class="sp sw-hero sw-shead" data-k="header">` + swHeadline("sw-h1", s.Headline) +
		`<div class="sw-lede">` + pText(s.Tagline, "sub") + link + `</div><div class="sw-side">` + swList(rows, c) + `</div></header>`
}

func (c *mockCtx) swCountdownHero() string {
	s := c.scr
	t := c.countdownTarget()
	h1 := swHeadline("sw-h1 sw-h1c", s.Headline)
	if a, b, ok := splitNames(s.Headline); ok {
		h1 = swHeadline("sw-h1 sw-h1c", a+" & "+b)
	}
	rows := []swRow{{Key: "Date", Val: t.Format("2 January 2006")}}
	if place(s.Tagline) {
		rows = append(rows, swRow{Key: "Place", Val: s.Tagline})
	}
	for _, it := range s.Items {
		if m := strings.TrimSpace(it.Meta); m != "" && len([]rune(m)) <= 14 {
			rows = append(rows, swRow{Key: swShort(it.Title, 20), Val: m})
			break
		}
	}
	var b strings.Builder
	b.WriteString(`<header class="cd-mast sw-hero sw-cd" data-k="hero">` + h1 + `<div class="sw-lede">`)
	if s.Tagline != "" && !place(s.Tagline) {
		b.WriteString(pText(s.Tagline, "lede"))
	}
	b.WriteString(`</div>` + swSide(c, rows) + c.cdClock(c.cdLook(), t) + `</header>`)
	return b.String()
}

func (c *mockCtx) swBlogHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="bh sw-hero sw-bh" data-k="header">` + swHeadline("sw-h1 sw-h1m", s.Headline) + `<div class="sw-lede">` + pText(s.Tagline, "lede"))
	if len(s.Items) < 3 && s.Cta != "" {
		fmt.Fprintf(&b, `<div class="acts-row"><button type="button" class="btn ghost chip">%s</button></div>`, esc(s.Cta))
	}
	b.WriteString(`</div>` + swSide(c, nil) + `</header>`)
	return b.String()
}

func (c *mockCtx) swPortfolioHero() string {
	s := c.scr
	return `<header class="pfh sw-hero sw-ph" data-k="header">` + swHeadline("sw-h1 sw-h1m display", s.Headline) +
		`<div class="sw-lede">` + pText(s.Tagline, "cnt") + ghostIf(s.Cta) + `</div>` + swSide(c, nil) + `</header>`
}

func (c *mockCtx) swGameHero() string {
	s := c.scr
	return `<header class="ph sw-hero sw-gh" data-k="header">` + swHeadline("sw-h1 sw-h1m", s.Headline) +
		`<div class="sw-lede">` + pText(s.Tagline, "sub") + `</div>` + swSide(c, nil) + `</header>`
}

// ---------- the stylesheet ----------

// swScopes are the roots the style's rules are written against: the page and each template's own root. Every selector starts with one of
// them, so the rule outranks the template's flavour selectors, which carry one class more than the style's scope alone.
var swScopes = map[string]string{
	"a": "@st .app",
	"l": "@st .app[data-fl]",
	"s": "@st .app.shop[data-flavour]",
	"c": "@st .app.cd[data-look]",
	"b": "@st .app .bp",
	"p": "@st .app .pf",
	"d": "@st .app[data-shell]",
	"x": "@st .app.px",
}

var swScopeRe = regexp.MustCompile(`@([alscbpdx])([ {,.:\[])`)

func swissCSS(c *mockCtx) string {
	css := swBaseCSS + swLandingCSS + swShopCSS + swCountdownCSS + swContentCSS + swAppCSS + swGameCSS
	css = swScopeRe.ReplaceAllStringFunc(css, func(m string) string { return swScopes[m[1:2]] + m[2:] })
	return strings.NewReplacer("@SANS", fontStacks["sans"]).Replace(css) + c.swPlateInks()
}

// swPlateInks hands the blog and portfolio art the style's flat plates: its grounds become the signal, the ink and the sunk paper, and its
// printed shapes the paper, the ink and the signal, so no plate brings a colour the project did not choose.
func (c *mockCtx) swPlateInks() string {
	var b strings.Builder
	b.WriteString(`@st .blog svg,@st .pf svg{`)
	grounds := []string{"sig", "ink", "sunk", "sig", "ink", "sunk", "sig", "ink", "sunk"}
	for i, g := range grounds {
		v := "var(--st-" + g + ")"
		fmt.Fprintf(&b, "--gr%d:%s;", i, v)
	}
	shapes := []string{"bg", "bg", "ink", "sig", "bg", "ink", "bg", "sig", "ink", "bg", "bg"}
	for i, s := range shapes {
		fmt.Fprintf(&b, "--sh%d:var(--st-%s);", i, s)
	}
	b.WriteString(`}`)
	return b.String()
}

// ---------- css ----------

// swBaseCSS is the grammar on every template: the 8px unit, zero radius, ink rules, the tight lowercase display, the black rectangular
// action with a signal square, the exposed grid under every opening.
const swBaseCSS = `
@st{--u:8px;--g:24px;--gutter:clamp(1rem,4.4vw,3.5rem);--wide:80rem;--r:0px;--r-sm:0px;--font:@SANS;--ui:var(--font);--sw-tint:color-mix(in oklab,var(--st-sig) 11%,transparent)}
@a,@a[data-fl],@a.shop[data-flavour]{--r:0px;--r-sm:0px;background:transparent}
@st ::selection{background:var(--st-sig);color:var(--st-on-a1)}
@a a:focus-visible,@a button:focus-visible,@a summary:focus-visible,@a input:focus-visible{outline:3px solid var(--st-sig);outline-offset:3px;border-radius:0}
@a h1,@a h2,@a h3{font-family:var(--font);font-weight:700;color:var(--st-ink)}
@a .eyb,@a .lbl,@a .lp-tag{font:600 .875rem/1.4 var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted);padding:0;background:none}
@a .btn,@a .lpb{display:inline-flex;align-items:center;justify-content:center;gap:.75rem;height:auto;min-height:3.5rem;padding:1rem 1.5rem;border:0;border-radius:0;background:var(--st-action);color:var(--st-on-action);font:600 1rem/1.2 var(--font);letter-spacing:-.01em;box-shadow:none;filter:none;text-decoration:none;transition:background .15s,color .15s}
@a .btn:not(.ghost):not(.chip)::before,@a .lpb::before{content:"";flex:none;width:.7rem;height:.7rem;background:var(--st-sig)}
@a .btn:not(.ghost):not(.chip):hover,@a .lpb:hover{background:var(--st-sig);color:var(--st-on-a1);filter:none}
@a .btn:not(.ghost):not(.chip):hover::before,@a .lpb:hover::before{background:currentColor}
@a .btn.ghost,@a .btn.chip{min-height:2.75rem;padding:.625rem 1.125rem;background:transparent;color:var(--st-ink);box-shadow:inset 0 0 0 1px var(--st-ink);font-size:.9375rem}
@a .btn.ghost:hover,@a .btn.chip:hover{background:var(--st-ink);color:var(--st-bg);filter:none}
@a .btn.lg{min-height:3.5rem;padding:1rem 1.5rem;font-size:1rem}
@a .link{color:var(--st-ink);font:600 .9375rem/1.4 var(--font);text-decoration:underline;text-decoration-thickness:2px;text-underline-offset:.25em}
@a .link:hover{color:var(--st-link)}
@a .tb{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 2rem;height:auto;min-height:4rem;padding:1rem var(--gutter);overflow:visible;mask:none;animation:none;border:0;border-bottom:1px solid var(--st-ink);background:transparent}
@a .tb .brand{gap:0}
@a .tb .brand i{order:2;flex:none;align-self:flex-end;width:.5rem;height:.5rem;margin:0 0 .2rem .15rem;padding:0;border-radius:50%;background:var(--st-sig);font-size:0;color:transparent}
@a .tb .brand span{white-space:normal;font:700 1.125rem/1 var(--font);letter-spacing:-.045em;text-transform:lowercase;color:var(--st-ink)}
@a .tb nav{margin:0 0 0 auto;gap:.5rem 2rem;flex-wrap:wrap}
@a .tb nav a{height:auto;padding:0;border:0;border-radius:0;background:none;font:400 .875rem/1.4 var(--font);color:var(--st-ink)}
@a .tb nav a:hover{color:var(--st-link)}
@a .tb nav a.on{font-weight:700;text-decoration:underline;text-decoration-thickness:2px;text-decoration-color:var(--st-sig);text-underline-offset:.5em}
@a .tb nav a.on::after,@a .tb nav a.on::before{display:none}
@a .tbr{margin-left:0}
@a .mn{padding:0 var(--gutter) 4rem}
@a .page{max-width:var(--wide)}
@a .sw-hero{position:relative;isolation:isolate;display:grid;grid-template-columns:repeat(12,minmax(0,1fr));column-gap:var(--g);row-gap:calc(var(--u)*3);align-items:start;padding:clamp(3rem,7vw,5.5rem) 0 clamp(3rem,6vw,4.5rem)}
@a .sw-hero::before{content:"";position:absolute;inset:0;z-index:-1;pointer-events:none;background:repeating-linear-gradient(90deg,var(--sw-tint) 0 1px,transparent 1px calc((100% - 11*var(--g))/12 + var(--g)))}
@a .sw-h1{grid-column:1/-1;max-width:none;margin:0;padding-bottom:.06em;font:700 calc(clamp(3.25rem,11.2vw,9.75rem)*var(--sw-k,1))/.86 var(--font);letter-spacing:-.055em;text-transform:lowercase;text-wrap:balance;overflow-wrap:anywhere;color:var(--st-ink)}
@a .sw-h1 .ac{color:var(--st-sig)}
@a .sw-small .ac{color:var(--st-link)}
@a .sw-h1m{font-size:calc(clamp(2.75rem,8vw,6.5rem)*var(--sw-k,1))}
@a .sw-h1c{font-size:calc(clamp(2.75rem,7vw,5.75rem)*var(--sw-k,1))}
@a .sw-lede{grid-column:1/6;grid-row:2;display:flex;flex-direction:column;align-items:flex-start;gap:calc(var(--u)*3);min-width:0;padding-top:calc(var(--u)*2)}
@a .sw-lede:empty{display:none}
@a .sw-lede>p{max-width:28rem;margin:0;font:400 1.25rem/1.35 var(--font);letter-spacing:-.01em;color:var(--st-ink);text-wrap:pretty}
@a .sw-hero>.btn{grid-column:1/6;grid-row:3;justify-self:start;align-self:end;margin-top:calc(var(--u)*3)}
@a .sw-side{grid-column:8/-1;grid-row:2/span 2;min-width:0;padding-top:calc(var(--u)*1.5);border-top:1px solid var(--st-ink)}
@a .sw-cap{margin:0 0 .75rem;font:400 .875rem/1.4 var(--font);color:var(--st-muted)}
@a .sw-data{display:grid;margin:0}
@a .sw-data>div{display:grid;grid-template-columns:minmax(4.5rem,28%) minmax(0,1fr);column-gap:var(--g);padding:.3rem 0}
@a .sw-data dt{font:600 .9375rem/1.4 var(--font);color:var(--st-ink)}
@a .sw-data dd{margin:0;font:400 .9375rem/1.4 var(--font);color:var(--st-muted);overflow-wrap:anywhere}
@a .sw-data dd a{color:inherit;text-decoration:none}
@a .sw-data dd a:hover{color:var(--st-link);text-decoration:underline;text-decoration-thickness:1px;text-underline-offset:.2em}
@media(max-width:52rem){
@st .app .sw-lede{grid-column:1/-1}
@st .app .sw-side{grid-column:1/-1;grid-row:auto}
@st .app .sw-hero>.btn{grid-column:1/-1;grid-row:auto}
@st .app .tb nav{gap:.5rem 1.25rem}
}
`

// swLandingCSS draws the landing: the proof's first screen (bar, huge headline, lede, data list, black action), the points as index rows
// (number, name, note), the plans as ruled columns with one signal-topped, and the closing band as a ruled row.
const swLandingCSS = `
@l .lp-tb{min-height:4rem}
@l .lp-tb nav{margin:0 0 0 auto}
@l .lp-tb .tbr{display:none}
@media(max-width:40rem){@st .app[data-fl] .lp-tb nav{display:none}@st .app[data-fl] .lp-tb .tbr{display:block;margin-left:auto}@st .app[data-fl] .lp-tb .lp-next{display:inline;padding:0;border:0;background:none;box-shadow:none;font:600 .875rem var(--font);color:var(--st-ink);text-decoration:underline;text-decoration-thickness:2px;text-decoration-color:var(--st-sig);text-underline-offset:.4em}}
@l .lp-mn{padding:0 var(--gutter)}
@l .lp{gap:0;max-width:var(--wide)}
@l .lp>*+*{margin-top:0}
@l .lp-head{display:grid;grid-template-columns:repeat(12,minmax(0,1fr));column-gap:var(--g);row-gap:calc(var(--u)*3);padding:clamp(3rem,7vw,5.5rem) 0 clamp(2rem,4vw,3rem);align-items:start}
@l .lp-head h1{grid-column:1/-1;max-width:none;margin:0;font:700 clamp(2.75rem,8vw,6.5rem)/.88 var(--font);letter-spacing:-.055em;text-transform:lowercase;text-wrap:balance;overflow-wrap:anywhere}
@l .lp-head .lede{grid-column:1/6;max-width:28rem;margin:0;font:400 1.25rem/1.35 var(--font);letter-spacing:-.01em;color:var(--st-ink)}
@l .lp-head .btn{grid-column:1/6;justify-self:start}
@l .lp-head .lp-tag{grid-column:1/-1}
@l .points{display:block;border-top:2px solid var(--st-ink);margin-top:0}
@l .pt{display:grid;grid-template-columns:repeat(12,minmax(0,1fr));column-gap:var(--g);align-items:baseline;min-height:0;padding:1.25rem 0 1.375rem;border:0;border-bottom:1px solid var(--st-ink);border-radius:0;background:none;box-shadow:none;cursor:default}
@l .pt .idx{display:block;grid-column:1;width:auto;height:auto;margin:0;padding:0;border:0;border-radius:0;background:none;font:400 .875rem/1.4 var(--font);color:var(--st-muted);font-variant-numeric:tabular-nums}
@l .pt .idx::before,@l .pt .idx::after{display:none}
@l .pt h3{grid-column:2/8;margin:0;font:700 clamp(1.5rem,3.4vw,2.5rem)/1.05 var(--font);letter-spacing:-.045em}
@l .pt p{grid-column:8/-1;margin:0;padding:0;color:var(--st-muted);font:400 1rem/1.5 var(--font);text-wrap:pretty}
@l .plans{display:grid;grid-template-columns:repeat(var(--c,3),minmax(0,1fr));gap:var(--g);margin-top:0}
@l .plan{display:flex;flex-direction:column;align-items:flex-start;gap:.5rem;min-height:0;padding:1rem 0 0;border:0;border-top:1px solid var(--st-ink);border-radius:0;background:none;box-shadow:none;cursor:default;transform:none}
@l .plan:nth-child(2):not(:last-child){padding-top:calc(1rem - 7px);border-top:8px solid var(--st-sig)}
@l .plan h3{margin:0;font:700 1.125rem/1.2 var(--font);letter-spacing:-.02em}
@l .plan .price{margin-top:1.25rem;font:700 clamp(3.5rem,6.4vw,5.25rem)/.9 var(--font);letter-spacing:-.06em;font-variant-numeric:tabular-nums}
@l .plan .per{display:inline;margin-left:.25rem;font:400 1rem/1.2 var(--font);color:var(--st-muted)}
@l .plan p{width:100%;margin:1rem 0 0;padding:.75rem 0 1.25rem;border-top:1px solid var(--st-hair);color:var(--st-muted);font:400 1rem/1.5 var(--font)}
@l .plan .btn.ghost{margin-top:auto}
@l .lp-fw{padding:0 var(--gutter)}
@l .lp-foot{max-width:var(--wide)}
@l .lp-end{display:grid;grid-template-columns:repeat(12,minmax(0,1fr));column-gap:var(--g);align-items:end;margin-top:5rem;padding-top:1.5rem;border-top:2px solid var(--st-ink)}
@l .lp-el{grid-column:1/9;display:flex;flex-direction:column;align-items:flex-start;gap:2rem}
@l .lp-er{grid-column:9/-1;display:flex;flex-direction:column;gap:1.5rem}
@l .lp-big{padding:0;border:0;background:none}
@l .lp-big h2{max-width:none;margin:0;font:700 clamp(2.25rem,5.4vw,4.5rem)/.9 var(--font);letter-spacing:-.055em;text-transform:lowercase;text-wrap:balance;overflow-wrap:anywhere}
@l .lp-cta{display:block;padding:0;background:none;color:var(--st-ink)}
@l .lp-cta .ic,@l .lp-cta svg,@l .lp-cta .lpb::after{display:none}
@l .lp-art{display:none}
@l .lp-links,@l .lp-foot>.lp-links{display:flex;flex-direction:column;align-items:flex-start;gap:1rem;padding:0;background:none;font:400 .875rem var(--font);color:var(--st-muted)}
@l .lp-foot>.lp-links{flex-direction:row;flex-wrap:wrap;justify-content:space-between;align-items:baseline;margin-top:3rem;padding-top:1rem;border-top:1px solid var(--st-ink)}
@l .lp-links nav{display:flex;flex-wrap:wrap;gap:.5rem 1.5rem}
@l .lp-links nav a{padding:0;font:400 .875rem var(--font);color:var(--st-ink)}
@l .lp-links nav a.on{font-weight:700}
@l .lp-links .brand i{display:none}
@l .lp-links .brand span{font:700 1.125rem/1 var(--font);letter-spacing:-.045em;text-transform:lowercase;color:var(--st-ink)}
@l .lp-fine{margin:0;padding:.75rem 0 3rem;color:var(--st-muted);font:400 .875rem var(--font)}
@container (max-width:56rem){
@st .app[data-fl] .lp-end{grid-template-columns:minmax(0,1fr);row-gap:2rem}
@st .app[data-fl] .lp-el,@st .app[data-fl] .lp-er{grid-column:1/-1}
@st .app[data-fl] .pt{grid-template-columns:2.5rem minmax(0,1fr);row-gap:.5rem}
@st .app[data-fl] .pt .idx{grid-column:1;grid-row:1}
@st .app[data-fl] .pt h3,@st .app[data-fl] .pt p{grid-column:2}
@st .app[data-fl] .plans{grid-template-columns:minmax(0,1fr)}
@st .app[data-fl] .lp-head .lede,@st .app[data-fl] .lp-head .btn{grid-column:1/-1}
}
`

// swShopCSS draws the shop: a ruled bar, the hero as the landing's opening, flat colour plates with one geometric glyph and one dot,
// names and prices set as a table would, the product page and the cart as ruled rows. "@s" is the shop root.
const swShopCSS = `
@s .ann{display:block;justify-content:flex-start;min-height:0;padding:.5rem var(--gutter);background:none;color:var(--st-muted);font:400 .8125rem/1.4 var(--font);text-align:left;border-bottom:1px solid var(--st-hair)}
@s .ann p{margin:0;text-align:left}
@s .sh{display:grid;grid-template-columns:auto minmax(0,1fr) auto auto;grid-template-areas:"wm nav srch tools";align-items:center;column-gap:2rem;width:100%;max-width:none;min-height:4rem;margin:0;padding:1rem var(--gutter);border-bottom:1px solid var(--st-ink);background:none}
@s .wm{justify-self:start;padding:0;font:700 1.125rem/1 var(--font);letter-spacing:-.045em;text-transform:lowercase;text-align:left;color:var(--st-ink)}
@s .wm::after{content:"";display:inline-block;width:.5rem;height:.5rem;margin-left:.15rem;border-radius:50%;background:var(--st-sig)}
@s .sh nav{justify-self:end;max-width:100%;padding:0;gap:2rem;mask:none;animation:none;overflow:visible}
@s .sh nav a{padding:0;border:0;background:none;font:400 .875rem/1.4 var(--font);color:var(--st-ink)}
@s .sh nav a[aria-current]{font-weight:700;text-decoration:underline;text-decoration-thickness:2px;text-decoration-color:var(--st-sig);text-underline-offset:.5em}
@s .srch{justify-self:end;color:var(--st-ink)}
@s .tools{font:400 .875rem var(--font)}
@s .bag b{border-radius:0;background:var(--st-sig);color:var(--st-on-a1);font-family:var(--font)}
@s .mn.pg-shelf,@s .mn.pg-product,@s .mn.pg-cart{padding:0 0 4rem}
@s .sx{width:calc(100% - 2*var(--gutter));max-width:var(--wide)}
@s .sp.sw-hero{padding:clamp(2.5rem,6vw,4.5rem) 0 clamp(2.5rem,5vw,3.5rem)}
@s .sw-shead .sw-h1{font-size:calc(clamp(3rem,9.6vw,8rem)*var(--sw-k,1))}
@s .link.sw-go{display:inline-block;color:var(--st-ink);font:600 1rem/1.3 var(--font)}
@s .tbar{min-height:3rem;margin:0;padding:0;border-top:2px solid var(--st-ink);border-bottom:1px solid var(--st-ink);font:400 .875rem var(--font);gap:.75rem 1.5rem}
@s .tbar .tf{padding:0;border:0;background:none;color:var(--st-ink);font-weight:600}
@s .tbar .lb,@s .tbar .cnt{color:var(--st-muted)}
@s .shelf{gap:calc(var(--u)*5) var(--g);margin-top:calc(var(--u)*3)}
@s .product{display:flex;flex-direction:column;align-items:stretch;gap:0;grid-row:auto;padding:0;border:0;border-radius:0;background:none;box-shadow:none;overflow:visible;cursor:default;text-align:left}
@s .product>*{align-self:stretch;justify-self:stretch;text-align:left}
@s .product>.plate{position:relative;margin:0;aspect-ratio:1/1;border-radius:0;background:var(--st-sig);overflow:hidden}
@s .product:nth-child(3n+2)>.plate{background:var(--st-ink)}
@s .product:nth-child(3n+3)>.plate{background:var(--st-sunk)}
@s .plate.pa svg{display:none}
@s .product>.plate::before{content:"";position:absolute;left:50%;top:50%;width:52%;aspect-ratio:1/1;translate:-50% -50%;border-radius:50%;background:var(--st-bg)}
@s .product>.plate::after{content:"";position:absolute;left:50%;top:50%;width:11%;aspect-ratio:1/1;translate:-50% -50%;border-radius:50%;background:var(--st-sig)}
@s .product:nth-child(3n+2)>.plate::before{width:48%;height:58%;aspect-ratio:auto;translate:-50% -56%;border-radius:999px 999px 0 0}
@s .product:nth-child(3n+2)>.plate::after{translate:-50% -190%}
@s .product:nth-child(3n+3)>.plate::before{width:58%;height:50%;aspect-ratio:auto;translate:-50% -50%;border-radius:0;background:var(--st-ink);clip-path:polygon(50% 0,100% 100%,0 100%)}
@s .product:nth-child(3n+3)>.plate::after{translate:-50% 10%}
@s .product>h3{margin:1rem 0 0;font:700 1.125rem/1.2 var(--font);letter-spacing:-.02em}
@s .product>.t{margin:.25rem 0 0;color:var(--st-muted);font:400 .9375rem/1.45 var(--font)}
@s .product>.cost{margin:.75rem 0 0;font:700 1rem/1.2 var(--font);font-variant-numeric:tabular-nums}
@s .product>footer{margin:.75rem 0 0;padding-top:.5rem;border-top:1px solid var(--st-ink)}
@s .product>footer .btn{width:auto;min-height:0;padding:0;background:none;color:var(--st-ink);box-shadow:none;font:600 .9375rem/1.3 var(--font);text-decoration:underline;text-decoration-thickness:2px;text-underline-offset:.25em}
@s .product>footer .btn:hover{background:none;color:var(--st-link)}
@s .price{font-family:var(--font);font-weight:700;font-variant-numeric:tabular-nums}
@s .cost .per{color:var(--st-muted);font-weight:400}
@s .badge{top:0;left:0;bottom:auto;padding:.3rem .6rem;border-radius:0;background:var(--st-bg);color:var(--st-ink);font:600 .8125rem/1.2 var(--font)}
@s .pdx{max-width:var(--wide);gap:clamp(2rem,5vw,4rem);padding-top:3rem}
@s .gal .plate,@s .gal .plate.pa{border-radius:0;background:var(--st-sig);box-shadow:none}
@s .gal .plate:not(.main){background:var(--st-ink)}
@s .gal .plate:nth-child(3){background:var(--st-sunk)}
@s .gal .plate.pa svg{display:block;filter:none;opacity:1;--m0:var(--st-bg)!important;--m1:var(--st-bg)!important;--m2:var(--st-bg)!important;--m3:var(--st-ink)!important;--m4:var(--st-bg)!important;--m5:var(--st-bg)!important;--m6:var(--st-ink)!important;--g0:var(--st-sig)!important;--g1:var(--st-sig)!important;--g2:var(--st-sig)!important;--g3:var(--st-ink)!important}
@s .info .eyb{font:400 .875rem var(--font);letter-spacing:0;text-transform:none}
@s .info h1{font:700 clamp(2.5rem,5.6vw,4.5rem)/.9 var(--font);letter-spacing:-.055em;text-transform:lowercase;text-wrap:balance}
@s .pdx .cost{font:700 1.5rem var(--font)}
@s .price.big{font:700 3rem/1 var(--font);letter-spacing:-.04em}
@s .opt .lbl,@s .ql{font:600 .875rem var(--font);color:var(--st-ink)}
@s .pill span{border-radius:0;border:1px solid var(--st-ink);background:none;color:var(--st-ink);font-family:var(--font)}
@s .pill:has(input:checked) span{background:var(--st-ink);color:var(--st-bg)}
@s .qty,@s .lq{border-radius:0;border:1px solid var(--st-ink);background:none;color:var(--st-ink);font-family:var(--font)}
@s .buyrow .btn{border-radius:0}
@s .pdx .lede{color:var(--st-muted);font-size:1.0625rem}
@s .acc summary{font:600 1rem var(--font)}
@s .acc,@s .accs{border-color:var(--st-hair)}
@s .accs{border-top:2px solid var(--st-ink)}
@s .rel{max-width:var(--wide);margin-top:4rem}
@s .rel h2{margin-bottom:1.5rem;padding-top:1rem;border-top:2px solid var(--st-ink);font:700 1.125rem/1.2 var(--font);letter-spacing:-.02em}
@s .rc{border:0;border-radius:0;background:none;box-shadow:none}
@s .rc .plate{border-radius:0;background:var(--st-sig)}
@s .rc:nth-child(3n+2) .plate{background:var(--st-ink)}
@s .rc:nth-child(3n+3) .plate{background:var(--st-sunk)}
@s .rc h3{font:700 1rem/1.2 var(--font);letter-spacing:-.02em}
@s .cartpg .sp{padding-bottom:2rem}
@s .sp:not(.sw-hero) h1{font:700 clamp(2.5rem,7vw,5rem)/.9 var(--font);letter-spacing:-.055em;text-transform:lowercase}
@s .cartx{gap:3rem}
@s .th{border-bottom:2px solid var(--st-ink);font:600 .875rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@s .line{border:0;border-bottom:1px solid var(--st-ink);border-radius:0;background:none;box-shadow:none}
@s .line .rt b{font:700 1.25rem/1.15 var(--font);letter-spacing:-.03em}
@s .line .plate{border-radius:0;background:var(--st-sig)}
@s .line:nth-child(3n+2) .plate{background:var(--st-ink)}
@s .line:nth-child(3n+3) .plate{background:var(--st-sunk)}
@s .sumpanel{padding:1rem 0 0;border:0;border-top:2px solid var(--st-ink);border-radius:0;background:none;box-shadow:none}
@s .sumtot span,@s .sumtot b{font:700 clamp(1.75rem,3vw,2.5rem)/1 var(--font);letter-spacing:-.05em}
@s .sumpanel .btn{width:100%}
@s .sf{width:100%;max-width:none;margin:4rem 0 0;padding:0 var(--gutter) 2rem;background:none;color:var(--st-ink)}
@s .fg{width:100%;max-width:var(--wide);margin-inline:auto;padding:1.5rem 0 2rem;border-top:2px solid var(--st-ink)}
@s .fh{font:700 1.125rem/1.2 var(--font);letter-spacing:-.02em;color:var(--st-ink)}
@s .fc,@s .fs,@s .fsub{color:var(--st-muted);font:400 .875rem var(--font)}
@s .fs{width:100%;max-width:var(--wide);margin-inline:auto;border-top:1px solid var(--st-hair)}
@s .nlf{border:0;border-bottom:1px solid var(--st-ink);border-radius:0;padding:0;background:none;color:var(--st-ink)}
@media(max-width:40rem){
@st .app.shop[data-flavour] .sh{grid-template-columns:2.5rem minmax(0,1fr) auto;grid-template-areas:"bg wm tools";column-gap:.5rem;padding:.75rem var(--gutter)}
@st .app.shop[data-flavour] .sh .bg{display:block}
@st .app.shop[data-flavour] .sh nav,@st .app.shop[data-flavour] .sh .srch{display:none}
@st .app.shop[data-flavour] .sh:has(.bg[open]) nav{display:flex;flex-direction:column;gap:.75rem;border-bottom:1px solid var(--st-ink);background:var(--st-bg)}
}
`

// swCountdownCSS draws the countdown: the bar as the landing's bar, the clock as four numerals split by rules (the numerals are the
// display), the schedule as ruled rows with the time in its own column, the signature as a lowercase line. "@c" is the countdown root.
const swCountdownCSS = `
@c{--cd-pad:var(--gutter);background:transparent}
@c .cd-ebar{position:relative;display:flex;flex-wrap:wrap;align-items:center;gap:.5rem 2rem;min-height:4rem;padding:1rem var(--gutter);border:0;border-bottom:1px solid var(--st-ink);background:transparent}
@c .cd-mono{gap:0}
@c .cd-mono svg{display:none}
@c .cd-mono span{font:700 1.125rem/1 var(--font);letter-spacing:-.045em;text-transform:lowercase;color:var(--st-ink)}
@c .cd-mono::after{content:"";width:.5rem;height:.5rem;margin:0 0 .15rem .15rem;align-self:flex-end;border-radius:50%;background:var(--st-sig)}
@c .cd-elinks{margin-left:auto;gap:.5rem 2rem}
@c .cd-elinks a{padding:0;border:0;box-shadow:none;background:none;font:400 .875rem/1.4 var(--font);letter-spacing:0;text-transform:none;color:var(--st-ink)}
@c .cd-elinks a[aria-current]{font-weight:700;text-decoration:underline;text-decoration-thickness:2px;text-decoration-color:var(--st-sig);text-underline-offset:.5em}
@c .cd-ebar .btn{min-height:2.5rem;padding:.5rem 1rem;font-size:.875rem}
@c .cd-dots{display:none}
@c .cd-mast{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-inline:auto;padding-inline:0;padding-top:clamp(2.5rem,6vw,4.5rem);padding-bottom:clamp(2.5rem,5vw,4rem);align-items:start}
@media(min-width:52.01rem){
@c .sw-cd .sw-h1{grid-row:1}
@c .sw-cd .clk{grid-column:1/-1;grid-row:3;width:100%;max-width:none;margin-top:calc(var(--u)*4)}
@c .sw-cd .sw-side{grid-row:2}
@c .sw-cd .sw-lede{grid-row:2}
}
@c .sw-cd .clk{grid-column:1/-1;width:100%;max-width:none;margin-top:calc(var(--u)*2)}
@c .when{margin:0 0 .75rem;color:var(--st-muted);font:400 .875rem/1.4 var(--font);font-style:normal;order:-1}
@c .clock{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:0;max-width:none;padding:0;border:0;border-top:2px solid var(--st-ink)}
@c .clock>div{display:flex;flex-direction:column;padding:1rem 0 0 var(--g);border:0;background:none;box-shadow:none;border-radius:0}
@c .clock>div:first-child{padding-left:0}
@c .clock>div+div{border-left:1px solid var(--st-ink)}
@c .clock>div::before,@c .clock>div::after{display:none}
@c .clock b{font:700 clamp(2.25rem,11.5vw,10.5rem)/.9 var(--font);letter-spacing:-.06em;font-variant-numeric:tabular-nums;color:var(--st-ink)}
@c .clock span{margin-top:.75rem;color:var(--st-muted);font:400 .875rem/1.2 var(--font);letter-spacing:0;text-transform:none}
@c .cd-begin{display:none}
@c .cd-ch{display:grid;grid-template-columns:repeat(12,minmax(0,1fr));column-gap:var(--g);width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-inline:auto;padding:1.25rem 0 3rem;border:0;border-top:2px solid var(--st-ink)}
@c .cd-ch.first{padding-top:1.25rem}
@c .cd-side{grid-column:1/5;gap:.25rem}
@c .cd-body{grid-column:5/-1;min-width:0}
@c .cd-side .lbl:first-child{display:none}
@c .cd-side h2,@c h1.cd-t{margin:0;font:700 1.125rem/1.2 var(--font);letter-spacing:-.02em}
@c .cd-side .lede{margin-top:.5rem;font:400 1rem/1.5 var(--font);font-style:normal;color:var(--st-muted)}
@c .rows{border:0}
@c .sched .row{display:grid;grid-template-columns:6rem minmax(0,1fr) auto;align-items:baseline;column-gap:var(--g);padding:1rem 0;border:0;border-bottom:1px solid var(--st-ink);border-radius:0;background:none;cursor:default;transition:background .15s}
@c .sched .row:first-child{padding-top:0}
@c .sched .row:last-child{padding-bottom:1rem;border-bottom:1px solid var(--st-ink)}
@c .sched .t{padding:0;border:0;background:none;font:400 .9375rem/1.3 var(--font);letter-spacing:0;text-transform:none;font-variant-numeric:tabular-nums;color:var(--st-muted)}
@c .sched .rt b{font:700 clamp(1.375rem,2.4vw,2rem)/1.1 var(--font);letter-spacing:-.04em}
@c .sched .rt small{margin-top:.25rem;color:var(--st-muted);font:400 1rem/1.4 var(--font);font-style:normal}
@c .sched .meta{font:400 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@c .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
@c .sched .row:hover{background:var(--st-ink);box-shadow:-.75rem 0 0 var(--st-ink),.75rem 0 0 var(--st-ink)}
@c .sched .row:hover :is(.t,.rt b,.rt small,.meta){color:var(--st-bg)}
@c .cd-sign{display:block;width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-inline:auto;padding:1.25rem 0 3rem;border:0;border-top:2px solid var(--st-ink);text-align:left}
@c .cd-sign svg{display:none}
@c .cd-sign b{display:block;font:700 clamp(2.25rem,6vw,5rem)/.9 var(--font);font-style:normal;letter-spacing:-.055em;text-transform:lowercase}
@c .cd-sign span{display:block;margin-top:.75rem;color:var(--st-muted);font:400 .9375rem var(--font);letter-spacing:0;text-transform:none}
@c .cd-foot{width:calc(100% - 2*var(--gutter));max-width:var(--wide);margin-inline:auto;padding:1rem 0 3rem;border-top:1px solid var(--st-ink);color:var(--st-muted);font:400 .875rem var(--font);letter-spacing:0;text-transform:none}
@c .cd-choices{gap:var(--g)}
@c .cd-choice{padding:1rem 0;border:0;border-top:1px solid var(--st-ink);border-radius:0;background:none;box-shadow:none}
@c .cd-choice b{font:700 1.5rem/1.1 var(--font);letter-spacing:-.04em}
@c .cd-choice[aria-pressed=true]{border-top:8px solid var(--st-sig);padding-top:calc(1rem - 7px)}
@c .fld .lbl{font:600 .875rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-ink)}
@c .inp{min-height:3rem;border:0;border-bottom:1px solid var(--st-ink);border-radius:0;background:none;padding-inline:0;color:var(--st-ink);box-shadow:none}
@c .acts .btn,@c .btn.lg{width:auto;min-height:3.5rem;padding:1rem 1.5rem}
@container (max-width:48rem){
@st .app.cd[data-look] .cd-ch{grid-template-columns:minmax(0,1fr);row-gap:1.5rem}
@st .app.cd[data-look] .cd-side,@st .app.cd[data-look] .cd-body{grid-column:1/-1}
@st .app.cd[data-look] .clock>div{padding-left:.75rem}
@st .app.cd[data-look] .sched .row{grid-template-columns:4.5rem minmax(0,1fr)}
@st .app.cd[data-look] .sched .meta{grid-column:2}
@st .app.cd[data-look] .cd-elinks{display:none}
}
`

// swContentCSS draws the blog and the portfolio: the hero as the landing's opening, posts and projects as ruled index rows that invert on
// hover, flat colour plates, the article as a six-column measure with its notes in the margin. "@b" is the blog page, "@p" the portfolio.
const swContentCSS = `
@st .pl [fill^="url(#h"]{display:none}
@st .pl .mu{mix-blend-mode:normal}
@st .pl g[filter]{filter:none}
@st .pl .wm{font-family:var(--font);font-weight:700;letter-spacing:-.04em;text-transform:lowercase}
@a .tbi{margin-left:0}
@a .sq{width:2.5rem;height:2.5rem;border:1px solid var(--st-ink);border-radius:0;background:none;color:var(--st-ink)}
@a .sq:hover{background:var(--st-ink);color:var(--st-bg)}
@b{max-width:var(--wide)}
@b .bh.sw-hero{padding-bottom:clamp(2.5rem,5vw,4rem)}
@b .sw-bh .acts-row{margin:0}
@b .fr{display:grid;grid-template-columns:repeat(12,minmax(0,1fr));column-gap:var(--g);align-items:start;margin-top:0;padding-top:1.5rem;border:0;border-top:2px solid var(--st-ink)}
@b .fr>.pl{grid-column:1/8;width:100%;height:auto;aspect-ratio:12/7;border-radius:0}
@b .fr .ft{grid-column:8/-1;padding:0;border:0;font-family:var(--font)}
@b .fr h2{max-width:none;margin:0;font:700 clamp(1.75rem,3.4vw,2.75rem)/1 var(--font);letter-spacing:-.05em}
@b .fr .deck{max-width:24rem;margin-top:1rem;color:var(--st-muted);font:400 1.125rem/1.45 var(--font)}
@b .fr .btn.chip{margin-top:1.5rem}
@b .mr{display:flex;align-items:center;gap:.5rem;margin-bottom:.75rem;color:var(--st-muted);font:400 .875rem/1.4 var(--font);letter-spacing:0;text-transform:none;font-variant-numeric:tabular-nums}
@b .mr .more{display:none}
@b .pg{display:flex;align-items:center;gap:.75rem;padding-top:1.5rem}
@b .cnt2{color:var(--st-muted);font:400 .875rem var(--font);font-variant-numeric:tabular-nums}
@b .idx{margin-top:4rem}
@b .stat{padding:0 0 1rem;border:0;font:400 .9375rem var(--font);letter-spacing:0;text-transform:none;color:var(--st-muted)}
@b .stat b{color:var(--st-ink);font-weight:700}
@b .tools{margin-top:0;padding:.75rem 0;border:0;border-top:2px solid var(--st-ink);border-bottom:1px solid var(--st-ink);justify-content:flex-start;gap:.5rem 1.5rem}
@b .ctl{height:auto;padding:0;border:0;border-radius:0;background:none;color:var(--st-ink);font:600 .875rem var(--font)}
@b .ctl.srch{width:auto;min-width:0;margin-left:auto;color:var(--st-muted);font-weight:400}
@b .cards{display:block;margin-top:0}
@b .story{display:grid;grid-template-columns:repeat(12,minmax(0,1fr));column-gap:var(--g);align-items:center;padding:1.25rem 0;border:0;border-bottom:1px solid var(--st-ink);border-radius:0;background:none;box-shadow:none;cursor:default;transition:background .15s}
@b .story .mr{grid-column:1/4;grid-row:1;margin:0}
@b .story :is(h2,h3){grid-column:4/10;grid-row:1;max-width:none;margin:0;font:700 clamp(1.375rem,2.8vw,2.125rem)/1.08 var(--font);letter-spacing:-.045em}
@b .story .deck{grid-column:4/10;grid-row:2;margin:.5rem 0 0;color:var(--st-muted);font:400 1rem/1.5 var(--font)}
@b .story>.pl{grid-column:11/-1;grid-row:1/span 2;justify-self:end;width:4.5rem;height:3rem;border-radius:0;background:var(--st-sig)}
@b .story:nth-child(3n+2)>.pl{background:var(--st-ink)}
@b .story:nth-child(3n+3)>.pl{background:var(--st-sunk)}
@b .story>.pl>*{display:none}
@b .story:hover{background:var(--st-ink);box-shadow:-.75rem 0 0 var(--st-ink),.75rem 0 0 var(--st-ink)}
@b .story:hover :is(.mr,h2,h3,.deck){color:var(--st-bg)}
@b .bf{display:flex;flex-wrap:wrap;justify-content:space-between;gap:.75rem 2rem;margin:4rem 0 0;padding:1.25rem 0 0;border:0;border-top:2px solid var(--st-ink);background:none;color:var(--st-muted);font:400 .875rem var(--font)}
@b .bf>span{color:var(--st-ink);font:700 1.125rem var(--font);letter-spacing:-.045em;text-transform:lowercase}
@b .bf nav{display:flex;gap:1.5rem}
@b .bf a{color:var(--st-ink)}
@b .bf a:hover{color:var(--st-link)}
@b .ah{align-items:flex-start;padding:clamp(3rem,7vw,5rem) 0 2rem;text-align:left}
@b .ah h1{max-width:none;font:700 clamp(2.75rem,8vw,6.5rem)/.88 var(--font);letter-spacing:-.055em;text-transform:lowercase;text-wrap:balance;overflow-wrap:anywhere}
@b .ah .eyb{font:400 .875rem var(--font);letter-spacing:0;text-transform:none}
@b .ar>.pl{max-width:none;aspect-ratio:16/7;border-radius:0}
@b .bdy{display:grid;grid-template-columns:repeat(12,minmax(0,1fr));column-gap:var(--g);margin-top:2rem}
@b .side{grid-column:1/4;justify-self:start;width:100%;max-width:14rem;font:400 .875rem var(--font)}
@b .side>div{padding:.5rem 0;border-top:1px solid var(--st-ink)}
@b .side dt{font-weight:600;color:var(--st-ink)}
@b .side dd{margin:0;color:var(--st-muted)}
@b .copy,@b .thr{font-family:var(--font)}
@b .copy{grid-column:4/10}
@b .copy p{margin-top:1.25rem;font-size:1.125rem;line-height:1.55;text-wrap:pretty}
@b .copy .note{font:400 1.375rem/1.35 var(--font);letter-spacing:-.02em;font-style:normal;color:var(--st-ink)}
@b .copy h2{margin-top:3rem;margin-bottom:.75rem;font:700 clamp(1.5rem,3vw,2.25rem)/1.05 var(--font);letter-spacing:-.045em}
@b .fig .pl{border-radius:0}
@b .fig figcaption{font:400 .875rem var(--font);font-style:normal;color:var(--st-muted)}
@b .toc{height:auto;margin:0;padding:.75rem 0;border:0;border-top:1px solid var(--st-ink);border-bottom:1px solid var(--st-ink);border-radius:0;background:none;font:400 .875rem var(--font)}
@b .thread h2{font:700 1.5rem var(--font);letter-spacing:-.04em}
@p{max-width:var(--wide)}
@p .pfh.sw-hero{padding-bottom:clamp(2.5rem,5vw,4rem)}
@p .pfh:not(.sw-hero) h1.display{max-width:none;font:700 clamp(2.5rem,7vw,5.5rem)/.9 var(--font);letter-spacing:-.055em;text-transform:lowercase;text-wrap:balance;overflow-wrap:anywhere}
@p .pfh:not(.sw-hero){padding-top:clamp(2.5rem,6vw,4.5rem)}
@p .pfh:not(.sw-hero) .pfd{margin-top:1.5rem}
@p .sw-ph .btn{align-self:flex-start}
@p .work{display:block;margin-top:0;padding:0;border-top:2px solid var(--st-ink)}
@p .tile{display:grid;grid-template-columns:repeat(12,minmax(0,1fr));column-gap:var(--g);align-items:center;margin:0;padding:1.25rem 0;border:0;border-bottom:1px solid var(--st-ink);border-radius:0;background:none;box-shadow:none;transition:background .15s}
@p .tile>.stamp{grid-column:1/3;grid-row:1;margin:0;padding:0;border:0;background:none;color:var(--st-muted);font:400 .875rem/1.4 var(--font);font-variant-numeric:tabular-nums}
@p .tile>h2{grid-column:3/8;grid-row:1;margin:0;font:700 clamp(1.5rem,3.2vw,2.5rem)/1.05 var(--font);letter-spacing:-.045em}
@p .tile>p:not(.stamp){grid-column:8/12;grid-row:1;max-width:none;margin:0;color:var(--st-muted);font:400 1rem/1.45 var(--font)}
@p .tile>.pl,@p .tile>svg{grid-column:12;grid-row:1;justify-self:end;width:3.5rem;height:3.5rem;border:0;border-radius:0;background:var(--st-sig)}
@p .tile:nth-child(3n+2)>svg{background:var(--st-ink)}
@p .tile:nth-child(3n+3)>svg{background:var(--st-sunk)}
@p .tile>svg>*{display:none}
@p .tile:hover{background:var(--st-ink);box-shadow:-.75rem 0 0 var(--st-ink),.75rem 0 0 var(--st-ink)}
@p .tile:hover :is(h2,p){color:var(--st-bg)}
@p .wd{display:none}
@p .pff{margin:4rem 0 0;padding:1.25rem 0 3rem;background:none;color:var(--st-muted);border:0;border-top:2px solid var(--st-ink)}
@p .pff .fw{display:none}
@p .pff .fl{margin-top:0;font:400 .875rem var(--font)}
@p .pff .fl span{color:var(--st-muted)}
@p .pff a{color:var(--st-ink)}
@p .pff a:hover{color:var(--st-link)}
@p .hero-plate,@p .pair>.pl,@p .pair>svg{border-radius:0;box-shadow:none;overflow:hidden}
@p .facts{display:grid;grid-template-columns:repeat(var(--nm,2),minmax(0,1fr));gap:var(--g)}
@p .facts>div{padding:.75rem 0 0;border:0;border-top:2px solid var(--st-ink);border-radius:0;background:none;box-shadow:none}
@p .facts dt{font:400 .875rem var(--font);color:var(--st-muted)}
@p .facts dd{margin:.25rem 0 0;font:700 1.25rem/1.2 var(--font);letter-spacing:-.03em}
@p .tags li{border-radius:0;background:none;box-shadow:inset 0 0 0 1px var(--st-ink);color:var(--st-ink);font-family:var(--font)}
@p .pair{gap:var(--g)}
@p .dsc .cnt,@p .pfd .cnt{max-width:34rem;color:var(--st-ink);font-size:1.125rem}
@media(max-width:52rem){
@st .app .bp .fr>.pl,@st .app .bp .fr .ft{grid-column:1/-1}
@st .app .bp .fr .ft{margin-top:1.5rem}
@st .app .bp .story{grid-template-columns:minmax(0,1fr) auto;row-gap:.5rem}
@st .app .bp .story .mr{grid-column:1;grid-row:1}
@st .app .bp .story :is(h2,h3){grid-column:1;grid-row:2}
@st .app .bp .story .deck{grid-column:1;grid-row:3}
@st .app .bp .story>.pl{grid-column:2;grid-row:1/span 2}
@st .app .bp .bdy{display:flex;flex-direction:column}
@st .app .bp .bdy .side,@st .app .bp .bdy .copy{max-width:none}
@st .app .bp .bdy .side{margin-bottom:1.5rem}
@st .app .pf .tile{grid-template-columns:minmax(0,1fr) auto;row-gap:.25rem}
@st .app .pf .tile>.stamp{grid-column:1;grid-row:1}
@st .app .pf .tile>h2{grid-column:1;grid-row:2}
@st .app .pf .tile>p:not(.stamp){grid-column:1;grid-row:3}
@st .app .pf .tile>.pl,@st .app .pf .tile>svg{grid-column:2;grid-row:1/span 3;align-self:start}
@st .app .pf .facts{grid-template-columns:minmax(0,1fr)}
}
`

// swAppCSS draws the dashboard and the phone app (the calm app shell): hairline tables, tabular numbers, a rail of plain links, a status
// as a word with a square, the signal only for what is late. "@d" is the app shell.
const swAppCSS = `
@d{--sel:var(--st-sunk);--p-t:var(--st-sunk);--ok-t:transparent;--warn-t:transparent;--bad-t:transparent;--bad-t2:transparent;--ground:transparent;--ok-ink:var(--st-ink);--bad-ink:var(--st-link);--ok:var(--st-ink);--warn:var(--st-muted);--bad:var(--st-sig);--info:var(--st-ink)}
@d,@d .phone{background:transparent}
@d .mn{padding:1.5rem var(--gutter) 3rem}
@d .page.ap{max-width:none;gap:1.5rem}
@d .ap .ph.sw-hero{padding:clamp(1.5rem,4vw,3rem) 0 clamp(1.5rem,3vw,2.5rem)}
@d .ap .ph{padding-bottom:1.25rem;border-bottom:2px solid var(--st-ink)}
@d .ap .ph h1{font:700 clamp(2rem,4.4vw,3.5rem)/.95 var(--font);letter-spacing:-.055em;text-transform:lowercase}
@d .ap .ph .eyb{font:400 .875rem var(--font)}
@d .ap .ph .sub{color:var(--st-ink);font-size:1.0625rem}
@d .ap .sub b,@d .px-ph .sub b{color:var(--st-ink);font-weight:700}
@d .ap .cph{flex-wrap:wrap;gap:.5rem 1rem;padding-bottom:1rem}
@d .ap .cph h1{font:700 1.5rem/1.1 var(--font);letter-spacing:-.04em}
@d .ap .cph .btn{min-height:2.5rem;padding:.5rem 1rem;font-size:.9375rem}
@d .ap .compose{min-height:3.5rem;padding:.5rem 0;border:0;border-bottom:1px solid var(--st-ink);border-radius:0;background:none;box-shadow:none;color:var(--st-ink)}
@d .ap .compose .btn{min-height:2.5rem;padding:.5rem 1rem;font-size:.9375rem}
@d .ap .rows{display:block;padding:0;border:0;border-top:2px solid var(--st-ink);background:transparent}
@d .ap .row{padding:1rem 0;border:0;border-bottom:1px solid var(--st-ink);border-radius:0;background:none;box-shadow:none;gap:1rem}
@d .ap .rows .row:hover{background:var(--st-ink);box-shadow:-.75rem 0 0 var(--st-ink),.75rem 0 0 var(--st-ink)}
@d .ap .rows .row:hover :is(.rt b,.rt small,.meta,.mk,.tt b){color:var(--st-bg)}
@d .ap .row::before{display:none}
@d .ap .rt b,@d .ap .tt b{font:700 1.125rem/1.25 var(--font);letter-spacing:-.025em;color:var(--st-ink)}
@d .ap .rt small{color:var(--st-muted);font-size:.9375rem}
@d .ap .mk{width:1.25rem;height:1.25rem;margin-top:.1rem;border:1px solid var(--st-ink);border-radius:0;background:none;color:var(--st-ink)}
@d .ap .mk svg{width:.875rem;height:.875rem}
@d .ap .s-done .mk{background:var(--st-ink);color:var(--st-bg)}
@d .ap .s-bad .mk{border-color:var(--st-sig);background:var(--st-sig);color:var(--st-on-a1)}
@d .ap .meta{display:inline-flex;align-items:center;gap:.5rem;margin-top:0;padding:0;border:0;border-radius:0;background:none;color:var(--st-muted);font:400 .875rem/1.4 var(--font)}
@a .chip:not(.btn),@a .tl .chip{padding:0;border:0;border-radius:0;background:none;color:var(--st-muted);font:400 .875rem/1.4 var(--font)}
@a .chip:not(.btn) svg{color:var(--st-muted)}
@d .ap .meta::before{content:"";flex:none;width:.5rem;height:.5rem;background:currentColor}
@d .ap .s-done .meta{color:var(--st-ink)}
@d .ap .s-bad .meta{color:var(--st-link);font-weight:700}
@d .ap .s-bad .meta::before{background:var(--st-sig)}
@d .ap .s-none .meta::before{display:none}
@d .flag{display:none}
@d .ap .prog{padding:1rem 0;border:0;border-top:1px solid var(--st-ink);border-radius:0;background:none;box-shadow:none;color:var(--st-ink)}
@d .ap .prog .seg i{border:1px solid var(--st-ink);border-radius:0;background:none}
@d .ap .prog .seg i.on{background:var(--st-ink)}
@d .bar{height:.5rem;border:0;border-radius:0;background:var(--st-hair)}
@d .bar i,@d .mtr .bar i,@d .sum .bar i{border-radius:0;background:var(--st-ink)}
@d .bar i.over{background:var(--st-sig)}
@d .bar i.full{background:var(--st-ink)}
@d .mtr .bar,@d .ap .sum .bar{height:.5rem}
@d .seg i{border-radius:0}
@d .seg i.on{background:var(--st-ink)}
@d .ap .mrow,@d .ap .grow{padding:1rem 0}
@d .ap .mrow .amt,@d .ap .grow .of,@d .ap .mrow .of{color:var(--st-ink);font:700 1rem/1.2 var(--font);font-variant-numeric:tabular-nums}
@d .pill{padding:0;border:0;border-radius:0;background:none;color:var(--st-ink);font:600 .875rem var(--font)}
@d .pill.bad{color:var(--st-link)}
@d .ap .sum{padding:1rem 0;border:0;border-top:2px solid var(--st-ink);border-radius:0;background:none;box-shadow:none;color:var(--st-ink)}
@d .ap .sum b{font:700 clamp(2rem,4vw,3rem)/1 var(--font);letter-spacing:-.06em;font-variant-numeric:tabular-nums;color:var(--st-ink)}
@d .sum .lf{border:0;border-top:1px solid var(--st-ink);border-radius:0;background:none}
@d .sum .lf.bad strong{color:var(--st-link)}
@d .sum .lf strong,@d .sum .lf span{color:var(--st-ink)}
@a .col{padding:.75rem 0;border:0;border-top:2px solid var(--st-ink);border-radius:0;background:none;box-shadow:none}
@a .col h3{font:700 1rem/1.2 var(--font);letter-spacing:-.02em;color:var(--st-ink)}
@a .col .n{border:0;border-radius:0;background:none;color:var(--st-muted);font-weight:400}
@a .col .card{padding:.75rem 0;border:0;border-top:1px solid var(--st-ink);border-radius:0;background:none}
@d .ap .card b,@a .slot.short{padding-block:0;line-height:1.1}
@a .slot b{font:700 .9375rem/1.25 var(--font);color:var(--st-ink)}
@a .matrix{border:1px solid var(--st-ink);background:var(--st-ink);box-shadow:none}
@a .q{background:var(--st-bg)}
@a .q h3{font:700 1rem/1.2 var(--font)}
@a .cal{border:1px solid var(--st-ink);border-radius:0;background:none;box-shadow:none}
@a .slot{padding:.25rem .625rem;border:0;border-left:4px solid var(--st-ink);border-radius:0;background:var(--st-sunk);box-shadow:none}
@a .slot.s-now{border-left-color:var(--st-sig)}
@a .slot.s-bad{border-left-color:var(--st-sig)}
@a .slot.s-done{background:none}
@a .slot small,@a .slot .meta{color:var(--st-muted)}
@a .slot .meta{border:0;padding:0;background:none}
@a .hrs span{color:var(--st-muted);font-weight:400}
@a .day .now,@a .day .now::before{background:var(--st-sig)}
@a .agenda li{padding:.75rem 0;border:0;border-bottom:1px solid var(--st-ink);border-radius:0;background:none;box-shadow:none}
@a .agenda time{color:var(--st-muted);font-weight:400;font-variant-numeric:tabular-nums}
@d .ap .inp{min-height:3rem;border:0;border-bottom:1px solid var(--st-ink);border-radius:0;background:none;padding-inline:0;color:var(--st-ink);box-shadow:none}
@d .fld .lbl{color:var(--st-ink);font:600 .875rem var(--font)}
@d .ap .set .row{min-height:3.25rem}
@d .sw{width:3rem;height:1.5rem;border:1px solid var(--st-ink);border-radius:0;background:none}
@d .sw::after{top:2px;left:2px;width:1rem;height:1rem;border-radius:0;background:var(--st-ink)}
@d .sw.on{background:var(--st-ink);border-color:var(--st-ink)}
@d .sw.on::after{right:2px;background:var(--st-bg)}
@d .ap .prose{color:var(--st-ink)}
@a .band{border:0;border-top:1px solid var(--st-ink);border-radius:0;background:none;color:var(--st-ink);font-weight:600}
@a .band .n{border:0;background:none;color:var(--st-muted)}
@a .band .ic{color:var(--st-ink)}
@d .tb .ct{margin-left:.5rem;padding:0;border:0;background:none;color:var(--st-muted);font-weight:400;font-variant-numeric:tabular-nums}
@d .tb .ni{color:var(--st-ink)}
@d .tb .rk{border-top:1px solid var(--st-ink);color:var(--st-ink);font-weight:600}
@d .tb .rk b{color:var(--st-ink)}
@media(min-width:48rem){
@st .app[data-nav=side]{grid-template-columns:15rem minmax(0,1fr)}
@st .app[data-nav=side] .tb{position:sticky;top:0;flex-direction:column;align-items:stretch;flex-wrap:nowrap;gap:1rem;height:100vh;padding:1.25rem 1.25rem;overflow:hidden auto;border:0;border-right:1px solid var(--st-ink);background:none}
@st .app[data-nav=side] .tb .brand{align-self:flex-start;height:auto;padding:0}
@st .app[data-nav=side] .tb nav{flex:1;flex-direction:column;flex-wrap:nowrap;align-items:stretch;gap:.25rem;margin:0}
@st .app[data-nav=side] .tb nav a{display:flex;height:auto;justify-content:space-between;gap:.5rem;padding:.5rem 0;border-radius:0;font-size:.9375rem;text-align:left;border-bottom:1px solid var(--st-hair)}
@st .app[data-nav=side] .tb nav a.on{background:none;box-shadow:none;font-weight:700;text-decoration:none}
@st .app[data-nav=side] .tb nav a.on::before{content:"";display:inline-block;flex:none;width:.5rem;height:.5rem;margin:.45rem .25rem 0 0;background:var(--st-sig)}
@st .app[data-nav=side] .tb nav a:hover{background:none;color:var(--st-link)}
@st .app[data-nav=side] .tb .nl{text-align:left}
@st .app[data-nav=side] .mn{margin:0;min-height:100vh;padding:2rem var(--gutter) 3rem;border:0;border-radius:0;background:transparent}
}
@media(max-width:47.99rem){
@d .ap .rows{padding:0}
@d .ap .row{padding:1rem 0;background:none}
@d .ap .tk .meta{display:inline-flex}
}
@st .app[data-planner][data-nav=side] .bh{height:auto;align-items:center;gap:.5rem}
@st .app[data-planner][data-nav=side] .bh .brand{height:auto;padding:0;font-size:1.125rem}
@st .app[data-planner][data-nav=side] .mw{border:1px solid var(--st-ink);border-radius:0;background:none;color:var(--st-ink);font-weight:600}
@st .app[data-planner][data-nav=side] .mw .on{background:var(--st-ink);box-shadow:none;color:var(--st-bg)}
@d .stage{min-height:100vh}
@d .phone{max-width:30rem}
@d .top{height:auto;padding:1rem 1rem .5rem}
@d .top .brand{position:static;max-width:calc(100% - 7rem);transform:none;padding:0;gap:0}
@d .top .brand i{order:2;flex:none;align-self:flex-end;width:.5rem;height:.5rem;margin:0 0 .2rem .15rem;padding:0;border-radius:50%;background:var(--st-sig);font-size:0;color:transparent}
@d .top .brand span{font:700 1.125rem/1 var(--font);letter-spacing:-.045em;text-transform:lowercase;color:var(--st-ink)}
@d .tbtn{width:2.75rem;height:2.75rem;border:1px solid var(--st-ink);border-radius:0;background:none;color:var(--st-ink);box-shadow:none}
@d .scr{padding:.5rem 1rem 1.5rem}
@d .phone .ph{padding-top:1.25rem;border-bottom:2px solid var(--st-ink)}
@d .phone .ph h1{font:700 2.5rem/.95 var(--font);letter-spacing:-.055em;text-transform:lowercase}
@d .phone .tl .row{padding:.875rem 0}
@d .phone .prog.ring{border:0;border-radius:0;background:none;box-shadow:none}
@d .rg .tr{stroke:var(--st-hair)}
@d .rg .vl{stroke:var(--st-ink)}
@d .dock{background:none;padding-top:2.5rem}
@d .tabbar{padding:0;border:0;border-top:2px solid var(--st-ink);border-radius:0;background:var(--st-bg);box-shadow:none;gap:0}
@d .tabbar a{height:3.25rem;border-radius:0;color:var(--st-ink);font-weight:600}
@d .tabbar a.on{background:none;box-shadow:inset 0 -4px 0 var(--st-sig)}
@d .fab{width:4rem;height:4rem;border:0;border-radius:0;background:var(--st-action);color:var(--st-on-action);box-shadow:none}
@d .wk li,@d .gc{border:0;border-top:1px solid var(--st-ink);border-radius:0;background:none;box-shadow:none}
@d .gk{color:var(--st-ink);font-weight:600}
@d .gi{background:var(--st-sig);color:var(--st-on-a1)}
@d .gx{background:var(--st-sig)}
@x{--px-page:var(--st-bg);--px-card:var(--st-bg);--px-hov:var(--st-sunk);--px-sel:var(--st-sunk);--px-line:var(--st-ink);--px-line2:var(--st-hair);--px-chrome:var(--st-bg);--ok-t:transparent;--warn-t:transparent;--bad-t:transparent;--inf-t:transparent;--ok-x:var(--st-ink);--warn-x:var(--st-muted);--bad-x:var(--st-link);--inf-x:var(--st-ink);--ok:var(--st-ink);--warn:var(--st-muted);--bad:var(--st-sig);--info:var(--st-ink);background:transparent}
@x .px-top{min-height:3.5rem;padding:.25rem var(--gutter);border-bottom:1px solid var(--st-ink);background:var(--st-bg)}
@x .px-crumb{font-weight:700}
@x .btn{min-height:2.5rem;height:auto;padding:.5rem 1rem;font-size:.9375rem}
@x .px-side.tb{display:none}
@x .px-side{border-right:1px solid var(--st-ink);background:var(--st-bg)}
@media(min-width:64rem){@st .app.px .px-side.tb{display:flex}}
@x .px-side nav{display:flex;flex-direction:column;flex-wrap:nowrap;align-items:stretch;gap:.25rem}
@x .px-side nav a{justify-content:flex-start;gap:.625rem;text-align:left}
@x .px-side nav a .nl{flex:1;text-align:left}
@x .px-side nav a.on{background:none;box-shadow:none;font-weight:700}
@x .px-side .ct{margin-left:auto;padding:0;border:0;background:none;color:var(--st-muted);font-weight:400}
@x .px-team,@x .px-foot{color:var(--st-ink);font-weight:600}
@x .px-find{min-height:2.5rem;border:0;border-bottom:1px solid var(--st-ink);border-radius:0;background:none;color:var(--st-ink);box-shadow:none}
@x .px-find kbd,@x kbd{border:1px solid var(--st-ink);background:none;color:var(--st-ink);font-weight:600}
@x .rk{margin-top:.5rem;padding:.625rem 0;border:0;border-top:1px solid var(--st-ink);border-radius:0;background:none;box-shadow:none;color:var(--st-ink)}
@x .px-ph h1{font:700 clamp(2rem,4vw,3rem)/.95 var(--font);letter-spacing:-.055em;text-transform:lowercase}
@x .px-ph .sub,@x .px-uh,@x .px-c small,@x .px-c-v span{color:var(--st-muted)}
@x .px-chip{height:auto;padding:0;border:0;background:none;color:var(--st-ink);font-weight:600}
@x .px-card,@x .px-c{border:0;border-top:2px solid var(--st-ink);border-radius:0;background:none;box-shadow:none}
@x .px-c b,@x .px-sec>h2{font:700 1.125rem/1.25 var(--font);letter-spacing:-.02em;color:var(--st-ink)}
@x .px-sec>h2{font-size:1.375rem}
@x .px-ib,@x .px-btn,@x .px-search,@x .px-seg{border:1px solid var(--st-ink);border-radius:0;background:none;color:var(--st-ink);font-weight:600;box-shadow:none}
@x .px-btn{min-height:2.25rem;height:auto}
@x .px-seg button.on{background:var(--st-ink);color:var(--st-bg)}
@x .px-search{color:var(--st-ink)}
@x .px-tile,@x .px-av{border:0;border-radius:0;background:var(--st-ink);color:var(--st-bg);font-weight:700}
@x .px-av.sm{background:var(--st-sunk);color:var(--st-ink)}
@x .pxp{min-height:0;padding:0;border:0;background:none;color:var(--st-ink);font-weight:600}
@x .pxp.bad{color:var(--st-link)}
@x .pxs i,@x .pxp i{border-radius:0;background:currentColor}
@x .px-c-v strong,@x .px-kpi strong{font-family:var(--font);font-weight:700;letter-spacing:-.06em;font-variant-numeric:tabular-nums;color:var(--st-ink)}
@x .px-kpi{border-bottom:1px solid var(--st-ink)}
@x .px-kpi>div{border-right:1px solid var(--st-ink)}
@x .px-kpi>div:first-child{box-shadow:none;background:none}
@x .px-kpi .lbl{color:var(--st-muted);font-weight:400}
@x .pxr .t{stroke:var(--st-hair)}
@x .pxr .v{stroke:var(--st-ink)}
@x .px-c .bar{height:.5rem;border:0;border-radius:0;background:var(--st-hair)}
@x .px-c .bar i{border-radius:0;background:var(--st-ink)}
@x .px-c .bar i.over{background:var(--st-sig)}
@x .px-plot .g{stroke:var(--st-ink);opacity:.14}
@x .px-plot .ln{stroke:var(--st-ink);stroke-width:2}
@x .px-plot .lim{stroke:var(--st-sig);stroke-width:2}
@x .px-plot .s0{stop-color:var(--st-ink);stop-opacity:.12}
@x .px-plot .s1{stop-color:var(--st-ink);stop-opacity:0}
@x .px-plot circle{fill:var(--st-bg);stroke:var(--st-ink);stroke-width:2px;vector-effect:non-scaling-stroke}
@x .px-yl span{color:var(--st-muted);font-weight:400}
@x .n{padding:0;border:0;background:none;color:var(--st-muted);font-weight:400}
@x .px-col{border:0;border-top:2px solid var(--st-ink);border-radius:0;background:none;box-shadow:none}
@x .px-uh{border-bottom:1px solid var(--st-ink)}
@x .px-al{color:var(--st-ink)}
@x .px-main{padding-inline:var(--gutter)}
`

// swGameCSS draws the game: a ruled header, the board as hairline squares, the lit cell in the signal, the hud as large numerals.
const swGameCSS = `
@a .ph.sw-gh{padding-bottom:clamp(2rem,4vw,3rem)}
@a .page[data-layout^=game] .ph:not(.sw-hero){padding-bottom:1.25rem;border-bottom:2px solid var(--st-ink)}
@a .page[data-layout^=game] .ph:not(.sw-hero) h1{font:700 clamp(2rem,4.4vw,3.5rem)/.95 var(--font);letter-spacing:-.055em;text-transform:lowercase}
@a .page[data-layout^=game] .ph .sub{color:var(--st-ink);font-size:1.0625rem}
@a .bar{height:.5rem;border:0;border-radius:0;background:var(--st-hair)}
@a .bar i{border-radius:0;background:var(--st-ink)}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-muted);font-weight:400}
@a .gm{gap:var(--g)}
@a .gm .board{gap:var(--u)}
@a .cell{border:1px solid var(--st-ink);border-radius:0;background:var(--st-bg);box-shadow:none;transition:background .15s}
@a .cell:hover{background:var(--st-sunk)}
@a .cell.lit{background:var(--st-sig);border-color:var(--st-sig)}
@a .hud,@a .ctl .rows{border-top:2px solid var(--st-ink)}
@a .hud .row,@a .ctl .rows .row{padding:.75rem 0;border:0;border-bottom:1px solid var(--st-ink);border-radius:0;background:none;box-shadow:none}
@a .hud .big{font:700 clamp(2rem,4vw,3rem)/1 var(--font);letter-spacing:-.06em;font-variant-numeric:tabular-nums;color:var(--st-ink)}
@a .rank{color:var(--st-muted);font-weight:400}
@a .row .rt b{font:700 1.25rem/1.15 var(--font);letter-spacing:-.03em}
@a .gcab{border:1px solid var(--st-ink);border-radius:0;background:none;box-shadow:none}
@a .gbg,@a .ghud,@a .gstage{border-color:var(--st-ink);background:var(--st-sunk)}
@a .gbar{border:0;border-radius:0;background:var(--st-hair)}
@a .gbar i{border-radius:0;background:var(--st-ink)}
@a .gcard{border:0;border-top:1px solid var(--st-ink);border-radius:0;background:none;box-shadow:none}
@a .gtit h1{font:700 2.5rem/.95 var(--font);letter-spacing:-.055em;text-transform:lowercase}
`
