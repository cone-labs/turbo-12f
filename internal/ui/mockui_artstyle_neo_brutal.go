package ui

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Neo-brutalism, drawn after design/mock-references/art-styles.md section 4.2 and its proof page neo-brutal.html: a cream page on a
// 32px grid, 3px near-black outlines on every object, hard 6px shadows with no blur, flat clashing fills with ink labels, a pill
// navigation, one highlighted word, a sticker star and a black ticker band. Everything is aligned on a real grid; the loudness is the
// colour and the weight of the line, never mess.

func init() {
	registerStyle(artStyle{
		ID:     "neo-brutal",
		Tokens: nbTokens,
		CSS:    nbCSS,
		Heroes: map[string]func(*mockCtx) string{
			"landing":   nbLandingHero,
			"shop":      nbShopHero,
			"countdown": nbCountdownHero,
			"blog":      nbBlogHero,
			"portfolio": nbPortfolioHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "the plain flavour a styled page is forced into draws its own chevrons and icons (accordion carets, pager, filter pill, nav glyphs), which the lint counts against a house look drawn in another flavour; the style puts no arrow on a button or a link",
			slopCards:  "neo-brutalism outlines every object that is acted on: cards, plans, tiles, rows and panels all carry the 3px line and the hard shadow",
			slopTilt:   "the recipe tilts the sticker star, the highlighted word and one emphasised tier; no more than three elements turn per page",
		},
	})
}

// nbScopes are the roots the style's rules are written against: the page, each template's own root. Every selector starts with one of
// them, so the rule outranks the template's flavour selectors, which carry one class more than the style's scope alone.
var nbScopes = map[string]string{
	"a": "@st .app",
	"s": "@st .app.shop[data-flavour]",
	"c": "@st .app.cd[data-look]",
	"b": "@st .app .bp",
	"p": "@st .app .pf",
	"d": "@st .app[data-shell]",
	"x": "@st .app.px",
}

var nbScopeRe = regexp.MustCompile(`@([asbcpdx])([ {,.:\[])`)

func nbCSS(c *mockCtx) string {
	css := nbBaseCSS + nbLandingCSS + nbShopCSS + nbCountdownCSS + nbBlogCSS + nbPortfolioCSS + nbAppCSS + nbGameCSS + nbProCSS
	return nbScopeRe.ReplaceAllStringFunc(css, func(m string) string { return nbScopes[m[1:2]] + m[2:] })
}

// nbHueGap is the circular distance between two hues, in turns (0 to .5).
func nbHueGap(a, b float64) float64 {
	d := math.Abs(a - b)
	d -= math.Floor(d)
	return math.Min(d, 1-d)
}

// nbTokens turns any palette into the neo-brutal one: a light ground, near-black ink, and four flat fills that read as four different
// hues. A dark project keeps its hues as the fills and gets the light ground the style needs (black outlines vanish on a dark page).
func nbTokens(th rolecontext.MockTheme) styleTokens {
	light := readableOn(th.Background) != "#ffffff"
	bg := th.Background
	if !light {
		h, _, _ := hslOf(th.Primary)
		bg = hexOfHSL(h, .55, .93)
	}
	surface := mix(th.Surface, "#ffffff", .7)
	if !light {
		surface = "#ffffff"
	}
	inkBase := th.Text
	if !light {
		inkBase = th.Background
	}
	ink := holdOn(mix(inkBase, "#000000", .8), 7, bg, surface)

	// the hues the person chose, kept apart: a neutral or a repeated one is replaced by a turn of the first that clashes
	chosen := []string{th.Primary, th.Secondary, th.Accent}
	p0 := .93
	for _, c := range chosen {
		if h, s, _ := hslOf(c); s >= .2 {
			p0 = h
			break
		}
	}
	hues := []float64{p0}
	for _, c := range chosen[1:] {
		h, s, _ := hslOf(c)
		if s < .2 || nbTooNear(hues, h) {
			for _, turn := range []float64{.36, .64, .5, .25, .75, .14, .86} {
				if h = math.Mod(p0+turn, 1); !nbTooNear(hues, h) {
					break
				}
			}
		}
		hues = append(hues, h)
	}
	best, bestGap := 0.0, -1.0
	for k := range 72 {
		h := float64(k) / 72
		gap := 1.0
		for _, o := range hues {
			gap = math.Min(gap, nbHueGap(h, o))
		}
		if gap > bestGap {
			best, bestGap = h, gap
		}
	}
	hues = append(hues, best)
	flat := func(i int) string { return fill(hexOfHSL(hues[i], .78, .72), ink) }
	// the first fill is the person's primary; of the other three the brightest goes where the page needs light (the sun, the logo, the
	// ticker's words on ink), the darkest where it needs weight
	a1, rest := flat(0), []string{flat(1), flat(2), flat(3)}
	sort.SliceStable(rest, func(i, j int) bool { return nbLuma(rest[i]) > nbLuma(rest[j]) })
	a3, a2, a4 := rest[0], rest[1], rest[2]

	t := styleTokens{Bg: bg, Surface: surface, Ink: ink, Line: ink, Action: a1, A1: a1, A2: a2, A3: a3, Link: ink}
	t.Muted = holdOn(mix(ink, bg, .22), styleTextRatio, bg, surface)
	t = t.finish()
	t.OnAction, t.OnA1, t.OnA2, t.OnA3 = ink, ink, ink, ink
	t.Extra = map[string]string{"a4": a4, "on-a4": ink}
	return t
}

// nbLuma is a colour's relative luminance, enough to order fills by how light they are.
func nbLuma(hex string) float64 {
	r, g, b := rgb01(hex)
	lin := func(v float64) float64 {
		if v <= .03928 {
			return v / 12.92
		}
		return math.Pow((v+.055)/1.055, 2.4)
	}
	return .2126*lin(r) + .7152*lin(g) + .0722*lin(b)
}

func nbTooNear(hues []float64, h float64) bool {
	for _, o := range hues {
		if nbHueGap(h, o) < .1 {
			return true
		}
	}
	return false
}

// ---------- heroes ----------

// nbHighlight wraps the last word of a headline in the highlighted span; one word only, as the recipe says.
func nbHighlight(headline string) string {
	f := strings.Fields(headline)
	if len(f) == 0 {
		return ""
	}
	last := f[len(f)-1]
	head := strings.Join(f[:len(f)-1], " ")
	if head != "" {
		head += " "
	}
	return esc(head) + `<span class="nb-hl">` + esc(last) + `</span>`
}

// nbWords is the ticker's words: the screen's item titles, else the brand, repeated until a group is wide enough to fill a screen.
func nbWords(c *mockCtx) []string {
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

// nbTicker is the black band of repeated words and stars. The group is written twice so the drift can loop at -50%.
func nbTicker(c *mockCtx) string {
	group := func() string {
		var b strings.Builder
		for _, w := range nbWords(c) {
			fmt.Fprintf(&b, `<span>%s</span><i></i>`, esc(w))
		}
		return b.String()
	}
	return `<div class="nb-ticker" aria-hidden="true"><div class="nb-track"><div>` + group() + `</div><div>` + group() + `</div></div></div>`
}

// nbStarWords is the sticker's words: a short eyebrow, else a short item title, else the brand's first word. A word longer than
// the star can carry is skipped, never broken.
func nbStarWords(c *mockCtx) string {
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
		if t := strings.TrimSpace(it.Title); fits(t) {
			return t
		}
	}
	for _, w := range strings.Fields(c.spec.Brand) {
		if fits(w) {
			return w
		}
	}
	return "New"
}

// nbStarSpan is the star's words with the size that fits them: the longest word sets how far the type is scaled down.
func nbStarSpan(words string) string {
	longest := 0
	for _, w := range strings.Fields(words) {
		longest = max(longest, len([]rune(w)))
	}
	return fmt.Sprintf(`<span style="--nb-fs:%.2f">%s</span>`, min(1, 7.2/(float64(max(longest, 1))*.62)/1.0625), esc(words))
}

// nbArt is the flat picture beside a headline: a sun disc with an outlined drawing on it and the sticker star. Which drawing it is
// follows the project's name.
func nbArt(c *mockCtx, words string) string {
	var shapes string
	switch seedPick(brandSeed(c.spec.Brand), "art", 3) {
	case 0:
		shapes = `<ellipse cx="190" cy="230" rx="130" ry="82" style="fill:var(--st-a4)"/><path d="M110 205q20-26 40 0M160 195q20-28 40 0M212 205q20-26 40 0" fill="none"/><path d="M68 300h250" stroke-width="6"/>`
	case 1:
		shapes = `<rect x="86" y="196" width="150" height="110" rx="14" style="fill:var(--st-a1)"/><circle cx="190" cy="150" r="58" style="fill:var(--st-a4)"/><path d="M270 306 322 214l52 92z" style="fill:#fff"/><circle cx="162" cy="146" r="7" style="fill:var(--st-line)"/><circle cx="214" cy="146" r="7" style="fill:var(--st-line)"/><path d="M160 172q30 24 60 0" fill="none"/>`
	default:
		shapes = `<rect x="70" y="244" width="62" height="70" rx="8" style="fill:var(--st-a2)"/><rect x="150" y="190" width="62" height="124" rx="8" style="fill:var(--st-a1)"/><rect x="230" y="130" width="62" height="184" rx="8" style="fill:var(--st-a4)"/><path d="M50 314h270" stroke-width="6"/>`
	}
	return `<div class="nb-art" aria-hidden="true"><div class="nb-sun"></div><svg viewBox="0 0 400 400"><g stroke="currentColor" stroke-width="5" stroke-linejoin="round" stroke-linecap="round">` + shapes + `</g></svg>` +
		`<div class="nb-star">` + nbStarSpan(words) + `</div></div>`
}

func nbLandingHero(c *mockCtx) string {
	s := c.scr
	return `<header class="nb-hero" data-k="hero"><div class="nb-copy"><h1 class="display">` + nbHighlight(s.Headline) + `</h1>` + pText(s.Tagline, "lede") + c.ctaButton("lg") + `</div>` + nbArt(c, nbShopStarWords(c)) + `</header>` + nbTicker(c)
}

// ---------- the skin ----------

// nbBaseCSS is the style's grammar on every template. "@a" stands for the page root with its scope, so the rules outrank the
// templates' own flavour selectors (which carry one more class than the scope alone).
const nbBaseCSS = `
@st{--wide:69.5rem;--nb-bd:3px;--nb-r:12px;--nb-sh:6px 6px 0 var(--st-line);--nb-sh-sm:4px 4px 0 var(--st-line);--nb-disp:"Avenir Next Condensed","Arial Narrow","Franklin Gothic Medium",Impact,"Trebuchet MS",system-ui,sans-serif;--font:ui-sans-serif,system-ui,-apple-system,"Segoe UI",Roboto,"Helvetica Neue",Arial,sans-serif;--ui:var(--font);--r:12px;--r-sm:8px;--on-p:var(--st-ink);--field:var(--st-surface);--glass:transparent;color-scheme:light;font-weight:500;background-color:var(--st-bg);background-image:linear-gradient(rgba(0,0,0,.07) 1px,transparent 1px),linear-gradient(90deg,rgba(0,0,0,.07) 1px,transparent 1px);background-size:32px 32px}
@a{background:transparent}
@a a:focus-visible,@a button:focus-visible,@a summary:focus-visible{outline:4px solid var(--st-line);outline-offset:4px;border-radius:var(--nb-r)}
@a h1,@a h2,@a h3{font-family:var(--nb-disp);font-weight:900;letter-spacing:-.03em;color:var(--st-ink)}
@a .btn{min-height:3.5rem;height:auto;padding:0 1.75rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-action);color:var(--st-on-action);box-shadow:var(--nb-sh);font:900 1.125rem/1.1 var(--nb-disp);letter-spacing:.01em;white-space:normal;text-align:center;transition:transform .12s,box-shadow .12s}
@a .btn:hover{filter:none;transform:translate(3px,3px);box-shadow:3px 3px 0 var(--st-line)}
@a .btn:active{transform:translate(6px,6px);box-shadow:0 0 0 var(--st-line)}
@a .btn.ghost{min-height:2.75rem;padding:0 1.25rem;border-radius:999px;background:#fff;color:var(--st-ink);box-shadow:3px 3px 0 var(--st-line);font-size:1rem}
@a .btn.ghost:hover{background:var(--st-a2);transform:translate(2px,2px);box-shadow:1px 1px 0 var(--st-line)}
@a .btn.ghost:active{transform:translate(3px,3px);box-shadow:0 0 0 var(--st-line)}
@a .link:hover{text-decoration-thickness:5px}
@a .link{color:var(--st-ink);font-weight:800;text-decoration:underline;text-decoration-thickness:3px;text-underline-offset:4px}
@a .lede,@a .sub{color:var(--st-ink);font-weight:500}
@a .eyb,@a .lbl{color:var(--st-muted);font-weight:700}
@a .price{font-family:var(--nb-disp);font-weight:900;font-variant-numeric:tabular-nums}
@a .tb{position:static;display:flex;flex-wrap:wrap;align-items:center;height:auto;min-height:0;padding:1rem max(var(--gutter),calc(50% - 34.75rem));overflow:visible;mask:none;animation:none;background:transparent;border-bottom:0;gap:.75rem 1rem}
@a .tb nav{display:flex;flex:0 1 auto;flex-wrap:wrap;gap:.5rem;align-items:center;min-width:0;max-width:100%}
@a .tb nav a{display:inline-flex;align-items:center;height:auto;padding:.5rem .875rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;color:var(--st-ink);font-weight:700;font-size:.9375rem;line-height:1.2;white-space:normal;text-align:center}
@a .tb nav a:hover{background:var(--st-a2)}
@a .tb nav a.on{background:var(--st-a2);box-shadow:3px 3px 0 var(--st-line)}
@a .tb nav a.on::after{display:none}
@a .brand{max-width:100%;min-width:0;gap:0;padding:.5rem .75rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-a3);color:var(--st-ink);box-shadow:var(--nb-sh-sm);font:900 1.375rem/1 var(--nb-disp);letter-spacing:-.02em}
@a .brand i{display:none}
@a .brand span{white-space:normal;font:inherit;letter-spacing:inherit}
@a .tb .brand span{font:900 1.375rem/1 var(--nb-disp);letter-spacing:-.02em;text-transform:none;white-space:normal;overflow-wrap:break-word}
`

// nbLandingCSS draws the landing template: the proof's first screen (nav, headline with one highlight, lede, button, sun with a
// drawing and the sticker star, then the ticker), then the points as outlined cards with a coloured plate, the plans as outlined
// tiers with one raised, and the closing band.
const nbLandingCSS = `
@a .lp-tb{justify-content:space-between}
@a .lp-tb nav{margin-left:auto;margin-inline:auto 0}
@a .lp-tb .tbr{display:none}
@media(max-width:40rem){@st .app .lp-tb nav{display:none}@st .app .lp-tb .tbr{display:block;margin-left:auto}@st .app .lp-tb .lp-next{display:inline-flex;min-height:0;padding:.5rem .875rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:var(--st-a2);box-shadow:3px 3px 0 var(--st-line);color:var(--st-ink);font-weight:700;font-size:.9375rem;text-decoration:none}}
@a .lp-mn{padding-top:0}
@a .nb-hero{display:grid;grid-template-columns:minmax(0,1.15fr) minmax(0,1fr);gap:2.5rem;align-items:center;padding:3rem 0 4rem}
@a .nb-copy{display:flex;flex-direction:column;align-items:flex-start;min-width:0}
@a .nb-hero h1{max-width:none;font:900 clamp(3rem,7.6vw,6.25rem)/.95 var(--nb-disp);letter-spacing:-.035em;text-wrap:balance;overflow-wrap:anywhere}
@a .nb-hl{display:inline-block;max-width:100%;padding:0 .18em;border:var(--nb-bd) solid var(--st-line);border-radius:10px;background:var(--st-a1);box-shadow:5px 5px 0 var(--st-line);transform:rotate(-2deg)}
@a .nb-hero .lede{margin-top:1.5rem;max-width:30rem;font-size:1.25rem;line-height:1.4;color:var(--st-ink)}
@a .nb-hero .btn{margin-top:2rem}
@a .nb-art{position:relative;width:100%;max-width:30rem;aspect-ratio:1/1;margin-inline:auto;color:var(--st-line)}
@a .nb-sun{position:absolute;inset:8% 6% 14% 10%;border:var(--nb-bd) solid var(--st-line);border-radius:50%;background:var(--st-a3);box-shadow:var(--nb-sh)}
@a .nb-art svg{position:absolute;inset:0;width:100%;height:100%;max-width:none;overflow:visible}
@a .nb-star{position:absolute;right:-2%;top:2%;display:grid;place-items:center;width:9rem;height:9rem;padding:1.4rem;background:var(--st-a1);clip-path:polygon(50% 0,61% 16%,79% 9%,81% 29%,100% 35%,88% 50%,100% 65%,81% 71%,79% 91%,61% 84%,50% 100%,39% 84%,21% 91%,19% 71%,0 65%,12% 50%,0 35%,19% 29%,21% 9%,39% 16%);transform:rotate(12deg);text-align:center}
@a .nb-star span{display:block;max-width:100%;font:900 calc(1.0625rem * var(--nb-fs,1))/1.05 var(--nb-disp);color:var(--st-ink);text-wrap:balance;transform:rotate(-12deg)}
@a .nb-ticker{margin-inline:calc(50% - 50vw);overflow:hidden;background:var(--st-line);border-block:var(--nb-bd) solid var(--st-line);white-space:nowrap}
@a .nb-track{display:flex;width:max-content}
@a .nb-track>div{display:flex;flex:none;align-items:center}
@a .nb-ticker span{padding:.9rem 1rem .9rem 0;font:900 1.25rem/1 var(--nb-disp);letter-spacing:.03em;color:var(--st-a3)}
@a .nb-ticker i{flex:none;width:1.1rem;height:1.1rem;margin-right:1rem;background:var(--st-a3);clip-path:polygon(50% 0,61% 35%,98% 35%,68% 57%,79% 91%,50% 70%,21% 91%,32% 57%,2% 35%,39% 35%)}
@media(prefers-reduced-motion:no-preference){@st .nb-track{animation:nb-drift 5s linear 1}@keyframes nb-drift{to{transform:translateX(-50%)}}}
@a .lp>.nb-ticker{margin-top:0}
@a .lp>*+*{margin-top:4.5rem}
@a .lp>.nb-hero+.nb-ticker{margin-top:0}
@a .lp>.nb-ticker+*{margin-top:6rem}
@a .points,@a .plans{gap:1.75rem}
@a .pt:nth-child(n){display:flex;flex-direction:column;gap:.5rem;min-height:0;padding:0 0 1.5rem;overflow:hidden;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-surface);box-shadow:var(--nb-sh);cursor:default}
@a .pt:nth-child(n){background:var(--st-surface)}
@a .pt:nth-child(4n+1) .idx{background-color:var(--st-a1)}
@a .pt:nth-child(4n+2) .idx{background-color:var(--st-a2)}
@a .pt:nth-child(4n+3) .idx{background-color:var(--st-a4)}
@a .pt:nth-child(4n+4) .idx{background-color:var(--st-a3)}
@a .pt .idx{order:-1;display:block;height:9.5rem;margin-bottom:.75rem;border-bottom:var(--nb-bd) solid var(--st-line);font-size:0;color:transparent;background-repeat:no-repeat;background-position:center;background-size:7rem 7rem}
@a .pt:nth-child(4n+1) .idx{background-image:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 100 100'%3E%3Ccircle cx='50' cy='52' r='34' fill='%23fff' stroke='%23000' stroke-width='4'/%3E%3Cpath d='M30 46h40M28 58h44' stroke='%23000' stroke-width='4' stroke-linecap='round'/%3E%3C/svg%3E")}
@a .pt:nth-child(4n+2) .idx{background-image:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 100 100'%3E%3Cpath d='M18 78V50a32 32 0 0 1 64 0v28z' fill='%23fff' stroke='%23000' stroke-width='4' stroke-linejoin='round'/%3E%3Ccircle cx='50' cy='48' r='5' fill='%23000'/%3E%3C/svg%3E")}
@a .pt:nth-child(4n+3) .idx{background-image:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 100 100'%3E%3Cpath d='M50 18 82 76H18z' fill='%23fff' stroke='%23000' stroke-width='4' stroke-linejoin='round'/%3E%3Ccircle cx='50' cy='58' r='8' fill='none' stroke='%23000' stroke-width='4'/%3E%3C/svg%3E")}
@a .pt:nth-child(4n+4) .idx{background-image:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 100 100'%3E%3Crect x='20' y='24' width='60' height='52' rx='8' fill='%23fff' stroke='%23000' stroke-width='4'/%3E%3Cpath d='M32 44h36M32 58h24' stroke='%23000' stroke-width='4' stroke-linecap='round'/%3E%3C/svg%3E")}
@a .pt h3{padding-inline:1.25rem;font:900 1.5rem/1.1 var(--nb-disp);letter-spacing:-.02em}
@a .pt p{margin:0;padding:0 1.25rem;color:var(--st-muted);font-size:1rem}
@a .plan{display:flex;flex-direction:column;align-items:flex-start;gap:.75rem;min-height:0;padding:1.5rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-surface);box-shadow:var(--nb-sh);cursor:default}
@a .plan:nth-child(n){background:var(--st-surface)}
@a .plan:nth-child(2){background:var(--st-a3);transform:rotate(-1.5deg) translateY(-.5rem)}
@a .plan h3{font:900 1.5rem/1.1 var(--nb-disp)}
@a .plan .price{font-size:4rem;line-height:1;letter-spacing:-.04em;font-weight:900}
@a .plan .per{display:inline;color:var(--st-ink);font:700 1rem var(--font)}
@a .plan p{margin:0;color:var(--st-ink)}
@a .plan .btn.ghost,@a .lp-head .btn{margin-top:1rem;font:900 1rem/1.1 var(--nb-disp);letter-spacing:.01em}
@a .lp-end{display:grid;grid-template-columns:minmax(0,3fr) minmax(0,2fr);gap:1.75rem}
@a .lp-el,@a .lp-er{display:flex;flex-direction:column;gap:1.75rem}
@a .lp-big{flex:1;padding:2rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-a3);box-shadow:var(--nb-sh)}
@a .lp-big h2{max-width:12em;font:900 clamp(2rem,4.4vw,3.25rem)/1 var(--nb-disp);letter-spacing:-.03em}
@a .lp-cta{display:flex;align-items:center;padding:0;border:0;background:none;color:var(--st-ink)}
@a .lp-cta .lpb{min-height:3.5rem;padding:0 1.75rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-action);color:var(--st-on-action);box-shadow:var(--nb-sh);font:900 1.125rem/1.1 var(--nb-disp)}
@a .lp-cta .lpb::after{display:none}
@a .lp-cta .ic{display:none}
@a .lp-art{flex:1;min-height:9rem;overflow:hidden;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-a2) var(--st-dots);box-shadow:var(--nb-sh)}
@a .lp-art svg{display:none}
@a .lp-links{display:flex;flex-direction:column;align-items:flex-start;gap:1rem;padding:1.25rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-a1);box-shadow:var(--nb-sh)}
@a .lp-foot nav a{display:inline-flex;padding:.375rem .75rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;color:var(--st-ink);font-weight:700;font-size:.9375rem}
@a .lp-foot nav a.on{background:var(--st-a3)}
@a .lp-foot>.lp-links{flex-direction:row;align-items:center;justify-content:space-between}
@a .lp-fine{color:var(--st-ink);font-weight:700}
@container (max-width:56rem){@st .app .lp-end{grid-template-columns:minmax(0,1fr)}}
@media(max-width:52rem){@st .app .nb-hero{grid-template-columns:minmax(0,1fr);gap:2rem;padding-top:1.5rem}@st .app .nb-art{max-width:20rem}@st .app .nb-star{right:0;width:7rem;height:7rem;padding:1rem}@st .app .nb-star span{font-size:calc(.9375rem * var(--nb-fs,1))}@st .app .plan:nth-child(2){transform:none}}
`

// nbShopHero is the shelf's opening: the proof's hero at shop size (a headline with one highlighted word, the line, the link to the
// cart as a sticker button, the sun with the sticker star), then the ticker of the products. The cart link keeps the house look's
// rule that the shelf has no primary button of its own.
func nbShopHero(c *mockCtx) string {
	s := c.scr
	link := ""
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			link = c.screenLink("nb-go", cart, esc(s.Cta))
		} else {
			link = `<span class="nb-go">` + esc(s.Cta) + `</span>`
		}
	}
	return `<header class="sp nb-hero" data-k="header"><div class="nb-copy"><h1>` + nbHighlight(s.Headline) + `</h1>` + pText(s.Tagline, "sub") + link + `</div>` + nbArt(c, nbShopStarWords(c)) + `</header>` + nbTicker(c)
}

// nbShopCSS draws the shop template: an ink announcement band, a sticker wordmark with pill links, the hero, outlined product
// cards with a coloured plate and a pill "Add", and the cart as an outlined box with a hard shadow. "@s" is the shop root.
const nbShopCSS = `
@s .ann{min-height:0;padding:.5rem var(--gutter);background:var(--st-line);color:var(--st-a3);font:900 .9375rem/1.2 var(--nb-disp);letter-spacing:.03em}
@s .sh{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 1rem;width:calc(100% - 2 * var(--gutter));max-width:69.5rem;min-height:0;padding:1rem 0;border:0}
@s .wm{justify-self:auto;padding:.5rem .75rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-a3);box-shadow:var(--nb-sh-sm);font:900 1.375rem/1 var(--nb-disp);letter-spacing:-.02em;text-align:left}
@s .sh nav{display:flex;flex:1;flex-wrap:wrap;gap:.5rem;justify-content:flex-end;max-width:none;padding:0;overflow:visible;mask:none;animation:none}
@s .sh nav a{padding:.5rem .875rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;font-weight:700;font-size:.9375rem;line-height:1.2;text-decoration:none}
@s .sh nav a:hover,@s .sh nav a[aria-current]{background:var(--st-a2)}
@s .sh .srch{display:none}
@s .tools{gap:.5rem;margin-left:0}
@s .cartl{gap:.5rem;padding:.5rem .875rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:var(--st-a1);box-shadow:3px 3px 0 var(--st-line);font-weight:800;font-size:.9375rem;line-height:1.2;text-decoration:none}
@s .bag b{position:static;min-width:1.5rem;height:1.5rem;border:var(--nb-bd) solid var(--st-line);background:#fff;color:var(--st-ink);font-weight:800}
@s .bag{width:auto;height:auto;display:inline-flex;gap:.375rem;align-items:center}
@s .sx{width:calc(100% - 2 * var(--gutter));max-width:69.5rem}
@s .nb-hero{padding:2.5rem 0 3.5rem;gap:2rem}
@s .nb-hero h1{font:900 clamp(2.5rem,6vw,4.75rem)/.95 var(--nb-disp);letter-spacing:-.035em}
@s .nb-hero .sub{margin-top:1.25rem;max-width:30rem;font-size:1.25rem;line-height:1.4}
@s .nb-go{display:inline-flex;align-items:center;justify-content:center;min-height:3.5rem;margin-top:2rem;padding:0 1.75rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-a2);color:var(--st-ink);box-shadow:var(--nb-sh);font:900 1.125rem/1.1 var(--nb-disp);letter-spacing:.01em;text-decoration:none;transition:transform .12s,box-shadow .12s}
@s a.nb-go:hover{transform:translate(3px,3px);box-shadow:3px 3px 0 var(--st-line)}
@s .nb-art{max-width:24rem}
@s .nb-ticker{margin-bottom:0}
@s .tbar{min-height:0;margin:2.5rem 0 1.5rem;gap:.75rem 1.25rem}
@s .tbar .tf{padding:.375rem .875rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;font-weight:700}
@s .tbar .lb,@s .tbar .cnt{color:var(--st-ink);font-weight:700}
@s .tbar .cv svg{width:.875rem;height:.875rem}
@s .shelf{gap:1.75rem}
@s .product{display:flex;flex-direction:column;gap:0;grid-row:auto;padding:0 0 1.25rem;overflow:hidden;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-surface);box-shadow:var(--nb-sh);cursor:default}
@s .product>.plate{margin:0;border-bottom:var(--nb-bd) solid var(--st-line);aspect-ratio:4/3;border-radius:0}
@s .product:nth-child(4n+1)>.plate{background:var(--st-a1)}
@s .product:nth-child(4n+2)>.plate{background:var(--st-a2)}
@s .product:nth-child(4n+3)>.plate{background:var(--st-a4)}
@s .product:nth-child(4n+4)>.plate{background:var(--st-a3)}
@s .plate.pa svg{inset:8%;width:84%;height:84%;--m0:var(--st-surface)!important;--m1:var(--st-surface)!important;--m2:var(--st-surface)!important;--m3:var(--st-line)!important;--m4:var(--st-surface)!important;--m5:var(--st-surface)!important;--m6:var(--st-line)!important;--g0:var(--st-a4)!important;--g1:var(--st-a4)!important;--g2:var(--st-a4)!important;--g3:var(--st-line)!important}
@s .plate.pa svg [fill^="url("]{stroke:var(--st-line);stroke-width:3px;vector-effect:non-scaling-stroke;stroke-linejoin:round}
@s .plate.pa svg ellipse[cy="89"],@s .plate.pa svg ellipse[style*="fill:var(--m3)"]{display:none}
@s .product>*{align-self:stretch;justify-self:stretch}
@s .product>h3{margin:1rem 1.25rem 0;font:900 1.5rem/1.1 var(--nb-disp);letter-spacing:-.02em}
@s .product>.t{margin:.5rem 1.25rem 0;color:var(--st-muted);font-size:1rem}
@s .product>.cost{margin:.75rem 1.25rem 0;font-size:1.5rem}
@s .product>footer{margin:auto 1.25rem 0;padding-top:.75rem}
@s .product>footer .btn{width:auto}
@s .product>footer .btn.ghost{min-height:2.5rem;background:var(--st-a3);font-size:.9375rem;font-weight:800}
@s .product>footer .btn.ghost:hover{background:var(--st-a2)}
@s .badge{top:.75rem;left:.75rem;bottom:auto;padding:.25rem .75rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;color:var(--st-ink);font-weight:800;box-shadow:3px 3px 0 var(--st-line)}
@s .cost .price{font-size:1.5rem}
@s .cost .per{font-size:.875rem;font-weight:700;color:var(--st-ink)}
@s .cost .was{color:var(--st-muted)}
@s .sf{width:100%;max-width:none;margin:5rem 0 0;padding:0 var(--gutter) 1.25rem;border-top:var(--nb-bd) solid var(--st-line);background:var(--st-a1);color:var(--st-ink)}
@s .fg{max-width:69.5rem;padding:2.5rem 0;border:0}
@s .fh{font:900 1.375rem/1.1 var(--nb-disp);color:var(--st-ink)}
@s .fc,@s .fs,@s .fsub{color:var(--st-ink);font-weight:700}
@s .fs{max-width:69.5rem;border-top:var(--nb-bd) solid var(--st-line)}
@s .nlf{border:var(--nb-bd) solid var(--st-line);background:#fff;color:var(--st-ink);box-shadow:var(--nb-sh-sm)}
@s .pdx{max-width:none;padding-top:2.5rem;gap:2.5rem}
@s .gal .plate.pa{border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-a1);box-shadow:var(--nb-sh-sm)}
@s .gal .plate.pa:nth-child(4n+2){background:var(--st-a2)}
@s .gal .plate.pa:nth-child(4n+3){background:var(--st-a4)}
@s .gal .plate.pa:nth-child(4n+4){background:var(--st-a3)}
@s .gal .main{box-shadow:var(--nb-sh)}
@s .gal .plate:not(.main){box-shadow:var(--nb-sh-sm)}
@s .gal .plate:nth-child(2){box-shadow:var(--nb-sh-sm)}
@s .info h1,@s .info .cost{color:var(--st-ink)}
@s .info h1{font:900 clamp(2.5rem,5vw,3.75rem)/.98 var(--nb-disp);letter-spacing:-.035em}
@s .info .eyb{display:inline-block;align-self:flex-start;padding:.25rem .75rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:var(--st-a4);color:var(--st-ink);font-size:.875rem;font-weight:800;letter-spacing:0;text-transform:none}
@s .pdx .cost{font-size:2rem}
@s .price.big{font-size:3rem;line-height:1}
@s .opt .lbl,@s .ql{color:var(--st-ink);font-weight:800}
@s .pill span{min-height:2.75rem;padding:0 1.125rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;font-weight:700}
@s .pill:has(input:checked) span{background:var(--st-a3);color:var(--st-ink);box-shadow:3px 3px 0 var(--st-line)}
@s .pill:has(input:focus-visible) span{outline:4px solid var(--st-line);outline-offset:3px}
@s .qty{border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:#fff;font-weight:800;min-height:3.5rem}
@s .buyrow{gap:1rem}
@s .buyrow .btn{min-height:3.5rem}
@s .buyrow .btn.ghost{background:#fff;font-weight:800}
@s .accs{border-top:0;display:flex;flex-direction:column;gap:.75rem}
@s .acc{border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-surface);box-shadow:var(--nb-sh-sm)}
@s .acc summary{padding:.875rem 1rem;font-weight:800}
@s .acc p{padding:0 1rem 1rem calc(1rem + 1.25rem + .75rem);color:var(--st-ink)}
@s .rel{max-width:69.5rem}
@s .rel h2{font:900 clamp(2rem,4.4vw,3.25rem)/1 var(--nb-disp);letter-spacing:-.03em;margin-bottom:1.75rem}
@s .rcs{gap:1.5rem}
@s .rc{padding-bottom:1rem;overflow:hidden;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-surface);box-shadow:var(--nb-sh-sm)}
@s .rc .plate{border-bottom:var(--nb-bd) solid var(--st-line);border-radius:0;background:var(--st-a1)}
@s .rc:nth-child(4n+2) .plate{background:var(--st-a2)}
@s .rc:nth-child(4n+3) .plate{background:var(--st-a4)}
@s .rc:nth-child(4n+4) .plate{background:var(--st-a3)}
@s .rc h3,@s .rc .cost{margin-inline:1rem}
@s .rc h3{margin-top:.75rem;font:900 1.125rem/1.15 var(--nb-disp)}
@s .cartpg .sp{padding:2rem 0 1.5rem;gap:1rem 2rem}
@s .cartpg .sp h1{font:900 clamp(2.5rem,6vw,4.5rem)/.95 var(--nb-disp)}
@s .sp .link{display:inline-flex;padding:.5rem 1rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;font-weight:800;text-decoration:none;box-shadow:3px 3px 0 var(--st-line)}
@s .th{border-bottom:var(--nb-bd) solid var(--st-line);color:var(--st-ink);font-weight:800;letter-spacing:.04em}
@s .lines{display:flex;flex-direction:column;gap:1.25rem;margin-top:0}
@s .line{padding:1rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-surface);box-shadow:var(--nb-sh-sm)}
@s .line .plate{border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-a1)}
@s .line:nth-child(4n+2) .plate{background:var(--st-a2)}
@s .line:nth-child(4n+3) .plate{background:var(--st-a4)}
@s .line .rt b{font:900 1.25rem/1.15 var(--nb-disp)}
@s .line .lu,@s .line .lu .price{color:var(--st-muted)}
@s .lq{min-height:2.75rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;font-weight:800}
@s .rm{border:var(--nb-bd) solid var(--st-line);border-radius:50%;background:#fff;color:var(--st-ink)}
@s .sumpanel{position:static;width:min(100%,24rem);justify-self:end;align-self:end;gap:1rem;padding:1.5rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-a3);box-shadow:var(--nb-sh);text-align:left}
@s .sumtot{justify-content:space-between}
@s .sumtot span,@s .sumtot b{font:900 1.5rem/1.1 var(--nb-disp)}
@s .note{color:var(--st-ink);font-weight:600;font-size:.875rem}
@s .sumpanel .btn{width:100%;background:var(--st-action);min-height:3.5rem}
@media(max-width:40rem){@st .app.shop[data-flavour] .sh{display:flex}@st .app.shop[data-flavour] .sh .bg{display:none}@st .app.shop[data-flavour] .sh nav{display:none}@st .app.shop[data-flavour] .wm{text-align:left}}
`

// nbShopStarWords is the shelf's sticker: the lowest price on it ("From $4"), else the words any hero's star takes. The announcement
// bar above already says the eyebrow, so the star does not say it twice.
func nbShopStarWords(c *mockCtx) string {
	low, unit, found := 0.0, "", false
	for _, it := range c.scr.Items {
		if q, _, ok := priceOf(it); ok && (!found || q.Value < low) {
			low, unit, found = q.Value, q.Unit, true
		}
	}
	if !found {
		return nbStarWords(c)
	}
	return "From " + money(low, unit)
}

// nbCountdownHero is the countdown's opening: the headline with one highlighted word and the date as a highlighted tag on the left;
// on the right the clock as four outlined number tiles, each a different fill, with the sticker star. The clock is the template's
// own (cdClock), so the script that ticks it finds the same data-target and data-u hooks.
func nbCountdownHero(c *mockCtx) string {
	s := c.scr
	t := c.countdownTarget()
	var b strings.Builder
	b.WriteString(`<header class="cd-mast nb-cdhero" data-k="hero"><div class="nb-copy">`)
	if s.Eyebrow != "" {
		b.WriteString(`<p class="lbl nb-tag">` + esc(s.Eyebrow) + `</p>`)
	}
	b.WriteString(`<h1 class="display plain">` + nbHighlight(s.Headline) + `</h1><p class="cd-date"><span class="nb-date">` + esc(t.Format("2 January 2006")) + `</span>`)
	where := place(s.Tagline)
	if where {
		b.WriteString(`<em>` + esc(s.Tagline) + `</em>`)
	}
	b.WriteString(`</p>`)
	if s.Tagline != "" && !where {
		b.WriteString(pText(s.Tagline, "lede"))
	}
	if len(s.Items) > 0 {
		b.WriteString(`<a class="cd-begin" href="#schedule">Begin</a>`)
	}
	b.WriteString(`</div><div class="nb-tiles">` + c.cdClock(c.cdLook(), t) + `<div class="nb-star" aria-hidden="true">` + nbStarSpan(nbCountStar(c, t)) + `</div></div></header>` + nbTicker(c))
	return b.String()
}

// nbCountStar is the star's words on a countdown: the place when the line is one, else the first schedule time, else the year.
func nbCountStar(c *mockCtx, t time.Time) string {
	if place(c.scr.Tagline) {
		return c.scr.Tagline
	}
	for _, it := range c.scr.Items {
		if m := strings.TrimSpace(it.Meta); m != "" && len([]rune(m)) <= 12 {
			return "Doors " + m
		}
	}
	return t.Format("2006")
}

// nbCountdownCSS draws the countdown: the bar as a sticker and pills, the clock as four outlined tiles, the schedule as outlined rows
// with a coloured time chip, the signature as one sticker box and the foot as the ticker's ink band. "@c" is the countdown root.
const nbCountdownCSS = `
@c{--cd-pad:var(--gutter);background:transparent}
@c .cd-ebar,@c .cd-mast,@c .cd-ch,@c .cd-sign{width:calc(100% - 2 * var(--gutter));max-width:69.5rem;margin-inline:auto;padding-inline:0}
@c .cd-ebar{position:static;display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem 1rem;padding-block:1rem;border:0;background:transparent}
@c .cd-mono{padding:.5rem .75rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-a3);box-shadow:var(--nb-sh-sm);color:var(--st-ink)}
@c .cd-mono svg{display:none}
@c .cd-mono span{color:var(--st-ink);font:900 1.375rem/1 var(--nb-disp);letter-spacing:-.02em;text-transform:none}
@c .cd-elinks{display:flex;flex-wrap:wrap;gap:.5rem;margin-left:auto}
@c .cd-elinks a{padding:.5rem .875rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;color:var(--st-ink);font:700 .9375rem/1.2 var(--font);letter-spacing:0;text-transform:none;box-shadow:none}
@c .cd-elinks a.on,@c .cd-elinks a[aria-current]{background:var(--st-a2);box-shadow:3px 3px 0 var(--st-line)}
@c .cd-ebar .btn{min-height:2.75rem;padding:0 1.25rem;border-radius:999px;background:var(--st-action);color:var(--st-on-action);box-shadow:3px 3px 0 var(--st-line);font:900 1rem/1.1 var(--nb-disp);letter-spacing:.01em}
@c .cd-ebar .btn:hover{transform:translate(2px,2px);box-shadow:1px 1px 0 var(--st-line)}
@c .cd-dots{display:none}
@c .cd-mast{display:grid;grid-template-columns:minmax(0,1.15fr) minmax(0,1fr);align-items:center;gap:2.5rem;padding-block:3rem 4rem}
@c .nb-cdhero .nb-copy{align-items:flex-start}
@c .nb-tag{display:inline-block;margin-bottom:1.25rem;padding:.375rem .875rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;color:var(--st-ink);font:800 .9375rem/1.2 var(--font);letter-spacing:0;text-transform:none;box-shadow:3px 3px 0 var(--st-line)}
@c .nb-cdhero h1.display.plain{max-width:none;font:900 clamp(2.75rem,7vw,6.25rem)/.95 var(--nb-disp);letter-spacing:-.035em;overflow-wrap:anywhere}
@c .cd-date{margin-top:1.75rem;gap:.75rem 1rem;font:700 1.25rem/1.3 var(--font);color:var(--st-ink)}
@c .nb-date{display:inline-block;padding:.25rem .75rem;border:var(--nb-bd) solid var(--st-line);border-radius:10px;background:var(--st-a2);box-shadow:var(--nb-sh-sm);font:900 1.375rem/1.2 var(--nb-disp)}
@c .cd-date em{font-style:normal;font-weight:700}
@c .nb-cdhero .lede{margin-top:1.25rem;max-width:30rem;font-size:1.25rem;font-style:normal;line-height:1.4;color:var(--st-ink)}
@c .cd-begin{margin-top:1.75rem;padding:0 1.25rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;color:var(--st-ink);font:800 1rem/1 var(--font);letter-spacing:0;text-transform:none;box-shadow:3px 3px 0 var(--st-line)}
@c .nb-tiles{position:relative;width:100%}
@c .clk{gap:1.25rem}
@c .clock{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:1.25rem;max-width:none;padding:0;border:0}
@c .clock>div{display:flex;flex-direction:column;align-items:flex-start;justify-content:space-between;gap:.5rem;min-height:9rem;padding:1rem 1.25rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-a1);box-shadow:var(--nb-sh);color:var(--st-ink)}
@c .clock>div:nth-child(2){background:var(--st-a2)}
@c .clock>div:nth-child(3){background:var(--st-a4)}
@c .clock>div:nth-child(4){background:var(--st-a3)}
@c .clock>div::before{display:none}
@c .clock b{font:900 clamp(3rem,6vw,5rem)/.95 var(--nb-disp);letter-spacing:-.04em;font-variant-numeric:tabular-nums;color:var(--st-ink)}
@c .clock span{margin:0;color:var(--st-ink);font:800 1rem/1 var(--font);letter-spacing:0;text-transform:none}
@c .when{color:var(--st-ink);font:700 .9375rem/1.3 var(--font);font-style:normal}
@c .nb-tiles .nb-star{top:-2.75rem;right:-2rem;width:8rem;height:8rem;padding:1.2rem}
@c .nb-tiles .nb-star span{font-size:calc(.9375rem * var(--nb-fs,1))}
@c .nb-ticker{margin-bottom:0}
@c .cd-ch{display:grid;grid-template-columns:minmax(0,15rem) minmax(0,1fr);gap:2rem 3rem;padding-block:4rem 0;border:0}
@c .cd-ch.first{padding-top:1.5rem}
@c .cd-side{gap:.75rem}
@c .cd-side .lbl{display:inline-block;padding:.25rem .75rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;color:var(--st-ink);font:800 .875rem/1.2 var(--font);letter-spacing:0;text-transform:none}
@c .cd-side h2,@c h1.cd-t{font:900 clamp(2rem,4.4vw,3.25rem)/1 var(--nb-disp);letter-spacing:-.03em}
@c .cd-side .lede{font-size:1.125rem;font-style:normal;color:var(--st-ink)}
@c .sched{display:flex;flex-direction:column;gap:1.25rem}
@c .sched .row{display:grid;grid-template-columns:7rem minmax(0,1fr);align-items:center;gap:1rem;padding:1rem 1.25rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-surface);box-shadow:var(--nb-sh-sm);cursor:default}
@c .sched .row:first-child{padding-top:1rem}
@c .sched .row:last-child{padding-bottom:1rem;border-bottom:var(--nb-bd) solid var(--st-line)}
@c .sched .t{justify-self:start;padding:.375rem .75rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:var(--st-a1);color:var(--st-ink);font:800 1rem/1 var(--font);letter-spacing:0;text-transform:none}
@c .sched .row:nth-child(4n+2) .t{background:var(--st-a2)}
@c .sched .row:nth-child(4n+3) .t{background:var(--st-a4)}
@c .sched .row:nth-child(4n+4) .t{background:var(--st-a3)}
@c .sched .rt b{font:900 1.375rem/1.15 var(--nb-disp);letter-spacing:-.02em}
@c .sched .rt small{margin-top:.25rem;color:var(--st-muted);font-size:1rem;font-style:normal}
@c .sched .meta{color:var(--st-ink);font:800 .9375rem/1.2 var(--font);letter-spacing:0;text-transform:none}
@c .sched.flat .row{grid-template-columns:minmax(0,1fr) auto}
@c .cd-sign{display:flex;flex-direction:column;align-items:center;gap:.75rem;margin-block:4rem 0;padding:2rem 1.5rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-a3);box-shadow:var(--nb-sh);text-align:center}
@c .cd-sign svg{display:none}
@c .cd-sign b{font:900 clamp(2rem,4.4vw,3.25rem)/1 var(--nb-disp);font-style:normal;letter-spacing:-.03em;color:var(--st-ink)}
@c .cd-sign span{color:var(--st-ink);font:800 1rem/1.2 var(--font);letter-spacing:0;text-transform:none}
@c .cd-foot{width:100%;max-width:none;margin:4rem 0 0;padding:1.1rem var(--gutter);background:var(--st-line);color:var(--st-a3);font:900 1.125rem/1.2 var(--nb-disp);letter-spacing:.03em;text-transform:none}
@c .cd-choices{gap:1.25rem}
@c .cd-choice{padding:1.25rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-surface);box-shadow:var(--nb-sh-sm)}
@c .cd-choice b{font:900 1.375rem/1.15 var(--nb-disp);color:var(--st-ink)}
@c .cd-choice span{color:var(--st-muted)}
@c .cd-choice[aria-pressed=true]{background:var(--st-a4);box-shadow:var(--nb-sh)}
@c .cd-choice[aria-pressed=true] span{color:var(--st-ink)}
@c .fld .lbl{color:var(--st-ink);font:800 1rem/1.2 var(--font);letter-spacing:0;text-transform:none}
@c .inp{min-height:3.25rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:#fff;color:var(--st-ink);font-weight:600;box-shadow:var(--nb-sh-sm)}
@c .acts .btn,@c .btn.lg{width:auto;min-height:3.5rem;padding:0 1.75rem;border-radius:var(--nb-r);background:var(--st-action);color:var(--st-on-action);font:900 1.125rem/1.1 var(--nb-disp);letter-spacing:.01em}

@container (max-width:40rem){@st .app.cd[data-look] .cd-elinks{display:none}@st .app.cd[data-look] .cd-mono span{font-size:1rem}@st .app.cd[data-look] .cd-ebar .btn{min-height:2.5rem;padding:0 1rem;font-size:.9375rem}@st .app.cd[data-look] .when{padding-right:6.5rem}@st .app.cd[data-look] .nb-tiles .nb-star{top:-1.75rem;right:-.25rem}}
@container (max-width:56rem){@st .app.cd[data-look] .nb-tiles .nb-star{right:0}@st .app.cd[data-look] .cd-mast{grid-template-columns:minmax(0,1fr);gap:2rem;padding-top:1.5rem}@st .app.cd[data-look] .cd-ch{grid-template-columns:minmax(0,1fr);gap:1.5rem;padding-top:3rem}@st .app.cd[data-look] .nb-tiles{margin-top:1.5rem}}
@container (max-width:36rem){@st .app.cd[data-look] .sched .row{grid-template-columns:minmax(0,1fr);gap:.5rem}@st .app.cd[data-look] .clock>div{min-height:7rem}@st .app.cd[data-look] .nb-tiles .nb-star{right:0;width:6.5rem;height:6.5rem;padding:1rem}}`

// nbBlogHero is the feed's opening: the headline with one highlighted word, the line under it and the sticker picture, then the
// posts. The house look's ghost button is kept only where the house look draws it (no featured post to carry the action).
func nbBlogHero(c *mockCtx) string {
	s := c.scr
	cta := ""
	if len(s.Items) < 3 && s.Cta != "" {
		cta = `<div class="acts-row"><button type="button" class="btn ghost chip">` + esc(s.Cta) + `</button></div>`
	}
	return `<header class="bh nb-hero" data-k="header"><div class="nb-copy"><h1>` + nbHighlight(s.Headline) + `</h1>` + pText(s.Tagline, "lede") + cta + `</div>` + nbArt(c, nbStarWords(c)) + `</header>`
}

// nbPortfolioHero is the work page's opening: the headline with one highlighted word, the line and the ghost action the house look
// draws, beside the sticker picture; the tiles follow.
func nbPortfolioHero(c *mockCtx) string {
	s := c.scr
	return `<header class="pfh nb-hero" data-k="header"><div class="nb-copy"><h1 class="display">` + nbHighlight(s.Headline) + `</h1>` + pText(s.Tagline, "cnt") + ghostIf(s.Cta) + `</div>` + nbArt(c, nbStarWords(c)) + `</header>`
}

// nbBlogCSS draws the blog template: sticker bar, the hero, the featured post as an outlined text box beside an outlined plate, the
// posts as outlined cards with the plate on top, and the article as a white outlined column. "@b" is the blog page.
const nbBlogCSS = `
@st .app:has(.bp) .tb{height:auto;padding:1rem max(var(--gutter),calc(50% - 34.75rem));gap:.75rem 1rem}
@st .app:has(.bp) .tb .brand span{font:900 1.375rem/1 var(--nb-disp);letter-spacing:-.02em;text-transform:none}
@st .app:has(.bp) .tb nav{margin-inline:0 auto}
@st .app:has(.bp) .tb nav a{height:auto;padding:.5rem .875rem;border:var(--nb-bd) solid var(--st-line);background:#fff;color:var(--st-ink);font-size:.9375rem;font-weight:700}
@st .app:has(.bp) .tb nav a.on{background:var(--st-a2);border-color:var(--st-line)}
@st .app:has(.bp) .mn{padding:0 var(--gutter) 0}
@st .app .tbi{margin-left:auto}
@st .app .sq{width:2.5rem;height:2.5rem;border:var(--nb-bd) solid var(--st-line);border-radius:10px;background:#fff;color:var(--st-ink);box-shadow:3px 3px 0 var(--st-line)}
@st .app .sq:hover{background:var(--st-a2)}
@b{max-width:69.5rem}
@b .bh.nb-hero{display:grid;padding:3rem 0 4rem}
@b .bh h1{display:block;margin:0;color:var(--st-ink);font:900 clamp(2.75rem,6.4vw,5.25rem)/.95 var(--nb-disp);letter-spacing:-.035em;overflow-wrap:anywhere}
@b .bh .nb-hl{display:inline-block}
@b .bh .lede{display:block;margin-top:1.5rem;max-width:30rem;color:var(--st-ink);font:500 1.25rem/1.4 var(--font);letter-spacing:0}
@b .bh .btn{margin-top:2rem}
@b .fr{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.6fr);gap:1.75rem;margin-top:0}
@b .fr .pl,@b .cards .pl,@b .ar>.pl,@b .fig .pl{border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);box-shadow:var(--nb-sh)}
@b .pl g[filter]{filter:none}
@b .pl [fill^="url(#h"]{display:none}
@b .pl [class^="g"]{stroke:none}
@b .pl .g0,@b .pl .g4,@b .pl .g8{fill:var(--st-a1)}
@b .pl .g1,@b .pl .g5{fill:var(--st-a2)}
@b .pl .g2,@b .pl .g6{fill:var(--st-a4)}
@b .pl .g3,@b .pl .g7{fill:var(--st-a3)}
@b .pl [class^="s"]{stroke:var(--st-line);stroke-width:3px;vector-effect:non-scaling-stroke;mix-blend-mode:normal}
@b .pl .s0,@b .pl .s2,@b .pl .s4,@b .pl .s6,@b .pl .s8,@b .pl .s10{fill:var(--st-line)}
@b .pl .s1,@b .pl .s3,@b .pl .s5,@b .pl .s7,@b .pl .s9{fill:#fff}
@b .fr .ft{padding:1.5rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-surface);box-shadow:var(--nb-sh);font-family:var(--font)}
@b .fr h2{max-width:none;font:900 clamp(1.75rem,3vw,2.5rem)/1 var(--nb-disp);letter-spacing:-.03em}
@b .fr .deck{max-width:none;margin-top:1rem;color:var(--st-ink);font-size:1.125rem}
@b .fr .btn.chip{margin-top:1.5rem;min-height:2.75rem;background:var(--st-a3);border-radius:999px;font-size:1rem}
@b .mr{display:flex;align-items:center;gap:.75rem;margin-bottom:.75rem;color:var(--st-ink);font:800 .9375rem/1.2 var(--font)}
@b .mr .more{display:none}
@b .pg{padding-top:1.5rem}
@b .cnt2{color:var(--st-ink);font:800 .9375rem var(--font)}
@b .idx{margin-top:4.5rem}
@b .stat{padding-bottom:1rem;border-bottom:var(--nb-bd) solid var(--st-line);color:var(--st-ink);font:800 1rem/1.2 var(--font);letter-spacing:0;text-transform:none}
@b .stat b{font:900 1.5rem/1 var(--nb-disp)}
@b .ctl{min-height:2.5rem;padding:0 1rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;color:var(--st-ink);font:700 .9375rem var(--font)}
@b .ctl.srch{min-width:14rem}
@b .cards{margin-top:2.5rem;gap:1.75rem}
@b .story{overflow:hidden;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-surface);box-shadow:var(--nb-sh);cursor:default}
@b .story .pl{order:-1;border:0;border-bottom:var(--nb-bd) solid var(--st-line);border-radius:0;box-shadow:none}
@b .story .mr{order:0;margin:1rem 1.25rem 0}
@b .story :is(h2,h3){order:1;max-width:none;margin:.5rem 1.25rem 0;padding-bottom:1.25rem;font:900 1.5rem/1.1 var(--nb-disp);letter-spacing:-.02em}
@b .story .deck{order:2;margin:0 1.25rem 1.25rem;color:var(--st-muted)}
@b .cards{align-items:stretch}
@b .bf{margin:5rem calc(50% - 50vw) 0;padding:1.5rem max(var(--gutter),calc(50vw - 34.75rem));border:0;border-top:var(--nb-bd) solid var(--st-line);background:var(--st-line);color:var(--st-a3);font:900 1.125rem/1.2 var(--nb-disp);letter-spacing:.03em}
@b .bf>span{color:var(--st-a3);font-weight:900}
@b .bf a{color:var(--st-a3)}
@b .bf a:hover{color:#fff}
@b.art .bf{margin-top:5rem}
@b .toc{position:static;height:auto;margin:1.5rem 0 2.5rem;padding:.75rem 1.25rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-a3);box-shadow:var(--nb-sh-sm);font:800 1rem var(--font)}
@b .ah{padding-top:0}
@b .ah h1{font:900 clamp(2.5rem,5.6vw,4.5rem)/.98 var(--nb-disp);letter-spacing:-.035em}
@b .ah .eyb{display:inline-block;padding:.25rem .75rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;color:var(--st-ink);font:800 .9375rem var(--font);letter-spacing:0;text-transform:none}
@b .ar{gap:2.5rem}
@b .bdy .copy{padding:2rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-surface);box-shadow:var(--nb-sh);font-family:var(--font)}
@b .copy p{font-size:1.125rem;line-height:1.55;color:var(--st-ink)}
@b .copy h2{font:900 clamp(1.75rem,3vw,2.25rem)/1.05 var(--nb-disp);letter-spacing:-.03em}
@b .side{font-family:var(--font)}
@b .side>div{margin-bottom:1rem;padding:.75rem 1rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:#fff;box-shadow:var(--nb-sh-sm)}
@b .side dt{font-weight:900;color:var(--st-ink)}
@b .side dd{color:var(--st-ink)}
@b .thr{max-width:none;margin-top:2rem}
@container (max-width:48rem){@st .app .bp .fr{grid-template-columns:minmax(0,1fr)}@st .app .bp .fr .ft{order:2}@st .app .bp .bh.nb-hero{padding-top:1.5rem}}
`

// nbPortfolioCSS draws the portfolio template: the hero, the tiles as outlined boxes with the cover on top, the floating filter as a
// pill, the contact line as a sticker and the foot as an ink band. "@p" is the portfolio page.
const nbPortfolioCSS = `
@p{max-width:69.5rem}
@st .app:has(.pf) .mn{padding:0 var(--gutter)}
@p .pfh.nb-hero{display:grid;padding:3rem 0 4rem}
@p .pfh h1{max-width:none;font:900 clamp(2.75rem,6.4vw,5.25rem)/.95 var(--nb-disp);letter-spacing:-.035em;overflow-wrap:anywhere}
@p .pfh .cnt{margin-top:1.5rem;max-width:30rem;color:var(--st-ink);font:500 1.25rem/1.4 var(--font)}
@p .pfh .btn{margin-top:2rem}
@p .work{gap:1.75rem}
@p .tile{display:flex;flex-direction:column;overflow:hidden;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-surface);box-shadow:var(--nb-sh);transition:transform .12s,box-shadow .12s}
@p .tile:hover{transform:translate(3px,3px);box-shadow:3px 3px 0 var(--st-line)}
@p .tile .pl,@p .tile>svg{border-bottom:var(--nb-bd) solid var(--st-line);border-radius:0}
@p .tile h2{margin:1rem 1.25rem 0;font:900 1.5rem/1.1 var(--nb-disp);letter-spacing:-.02em}
@p .tile p{margin:.25rem 1.25rem 0;color:var(--st-muted);font-size:1rem}
@p .tile .stamp{align-self:flex-start;margin:.75rem 1.25rem 1.25rem;padding:.25rem .75rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:var(--st-a3);color:var(--st-ink);font-weight:800;font-size:.875rem}
@p .tile:nth-child(4n+2) .stamp{background:var(--st-a2)}
@p .tile:nth-child(4n+3) .stamp{background:var(--st-a4)}
@p .tile:nth-child(4n+4) .stamp{background:var(--st-a1)}
@p .wd{position:static;align-self:flex-start;margin:2.5rem 0 0;padding:.5rem 1rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;color:var(--st-ink);box-shadow:var(--nb-sh-sm);font-weight:700;transform:none}
@p .wd b{font-weight:900}
@p .pff{margin:3rem calc(50% - 50vw) 0;padding:2rem max(var(--gutter),calc(50vw - 34.75rem)) 1.5rem;border-top:var(--nb-bd) solid var(--st-line);background:var(--st-line);color:var(--st-a3)}
@p .pff .fw text{fill:var(--st-a3);font-family:var(--nb-disp);font-weight:900}
@p .pff .fl{color:var(--st-a3);font:800 1rem var(--font)}
@p .pff a{color:var(--st-a3)}
@p .hero-plate,@p .pair>.pl,@p .pair>svg{overflow:hidden;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);box-shadow:var(--nb-sh)}
@p .facts{gap:1.25rem}
@p .facts>div{padding:1rem 1.25rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-surface);box-shadow:var(--nb-sh-sm)}
@p .facts dt{color:var(--st-ink);font-weight:800}
@p .facts dd{font:900 1.25rem/1.2 var(--nb-disp);color:var(--st-ink)}
@p .tags li{padding:.25rem .75rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:var(--st-a3);color:var(--st-ink);font-weight:800}
@p .pair{gap:1.75rem}
@p .dsc .cnt{color:var(--st-ink)}
`

// nbAppCSS draws the dashboard and the phone app (the calm app shell): a rail of outlined pills, outlined panels and rows, status
// pills that carry their word and a fill (lime done, yellow waiting, pink late), bold numerals, the one primary action. "@d" is the
// app shell.
const nbAppCSS = `
@d{--sel:var(--st-a3);--p-t:var(--st-a3);--ok-t:var(--st-a4);--warn-t:var(--st-a3);--bad-t:var(--st-a1);--bad-t2:var(--st-a1);--ground:transparent;--ok-ink:var(--st-ink);--bad-ink:var(--st-ink);--ok:var(--st-line);--warn:var(--st-line);--bad:var(--st-line);--info:var(--st-line)}
@d,@d .phone{background:transparent}
@d .mn{padding:1.5rem var(--gutter) 3rem}
@d .page.ap{max-width:none;gap:1.5rem}
@d .ap .ph{padding-bottom:1.25rem;border-bottom:var(--nb-bd) solid var(--st-line)}
@d .ap .ph h1{font:900 clamp(2rem,4vw,3rem)/1 var(--nb-disp);letter-spacing:-.035em}
@d .ap .ph .eyb{display:inline-block;padding:.25rem .75rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;color:var(--st-ink);font:800 .9375rem/1.2 var(--font)}
@d .ap .ph .sub{color:var(--st-ink);font-size:1.125rem}
@d .ap .sub b,@d .px-ph .sub b{color:var(--st-ink);font-weight:900}
@st .app[data-planner][data-nav=side] .bh{height:auto;align-items:center;gap:.5rem}
@st .app[data-planner][data-nav=side] .bh .brand{height:auto;padding:.375rem .625rem;border-radius:var(--nb-r);font-size:1.125rem}
@st .app[data-planner][data-nav=side] .bh .brand .ic{color:var(--st-ink)}
@st .app[data-planner][data-nav=side] .bi{color:var(--st-ink)}
@st .app[data-planner][data-nav=side] .mw{border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:#fff;color:var(--st-ink);font-weight:800}
@st .app[data-planner][data-nav=side] .mw .on{background:var(--st-a3);box-shadow:none;color:var(--st-ink)}
@st .app[data-planner][data-nav=side] .tb nav a{height:auto}
@a .chip:not(.btn),@a .tl .chip{padding:0 .5rem;border:2px solid var(--st-line);border-radius:999px;background:var(--st-a3);color:var(--st-ink);font-weight:800;white-space:nowrap}
@a .tl .chip::after{content:none}
@a .tl .pj,@a .tl .lb,@a .tl .es,@a .tl .dt{color:var(--st-ink);font-weight:600}
@d .ap .cph{flex-wrap:wrap;gap:.5rem 1rem;padding-bottom:1rem}
@d .ap .cph h1{font:900 1.5rem/1.1 var(--nb-disp);letter-spacing:-.02em}
@d .ap .cph .btn{min-height:2.5rem;padding:0 1rem;font-size:1rem;box-shadow:3px 3px 0 var(--st-line)}
@d .ap .cph .ph-t{flex:0 1 auto;flex-wrap:wrap;min-width:0;max-width:100%}
@d .ap .compose{min-height:3.5rem;padding:.5rem .75rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:#fff;box-shadow:var(--nb-sh-sm);color:var(--st-ink)}
@d .ap .compose .ic{color:var(--st-ink)}
@d .ap .compose .btn{min-height:2.5rem;padding:0 1.25rem;font-size:1rem;box-shadow:3px 3px 0 var(--st-line);border-radius:999px}
@d .ap .rows{display:flex;flex-direction:column;gap:1rem;padding:0;background:transparent}
@d .ap .row{padding:1rem 1.25rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:#fff;box-shadow:var(--nb-sh-sm);gap:1rem}
@d .ap .row:last-child{border-bottom:var(--nb-bd) solid var(--st-line)}
@d .ap .rows .row:hover{background:#fff}
@d .ap .row::before{display:none}
@d .ap .rt b,@d .ap .tt b{font:900 1.125rem/1.25 var(--nb-disp);letter-spacing:-.01em;color:var(--st-ink)}
@d .ap .rt small{color:var(--st-muted);font-size:.9375rem}
@d .ap .s-done .rt b{color:var(--st-ink)}
@d .ap .mk{width:1.75rem;height:1.75rem;margin-top:0;border:var(--nb-bd) solid var(--st-line);border-radius:8px;background:#fff;color:var(--st-ink)}
@d .ap .mk svg{width:1rem;height:1rem}
@d .ap .s-done .mk{background:var(--st-a4)}
@d .ap .s-now .mk,@d .ap .s-active .mk{background:var(--st-a3)}
@d .ap .s-bad .mk{background:var(--st-a1)}
@d .ap .meta{display:inline-flex;align-items:center;gap:.375rem;margin-top:0;padding:.125rem .75rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;color:var(--st-ink);font:800 .875rem/1.4 var(--font)}
@d .ap .s-done .meta{background:var(--st-a4);color:var(--st-ink)}
@d .ap .s-now .meta,@d .ap .s-active .meta{background:var(--st-a3)}
@d .ap .s-bad .meta{background:var(--st-a1);color:var(--st-ink)}
@d .ap .s-none .meta{background:#fff}
@d .flag{border-color:var(--st-line);background-image:conic-gradient(var(--st-line) 25%,transparent 0 50%,var(--st-line) 0 75%,transparent 0)}
@d .ap .tk .meta{grid-column:3}
@d .ap .prog{padding:1rem 1.25rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:#fff;box-shadow:var(--nb-sh-sm);color:var(--st-ink)}
@d .ap .prog .seg i{border:var(--nb-bd) solid var(--st-line);border-radius:4px;background:#fff}
@d .ap .prog .seg i.on{background:var(--st-a4)}
@d .bar{height:1rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff}
@d .bar i,@d .mtr .bar i,@d .sum .bar i{border-radius:999px;background:var(--st-a3)}
@d .bar i.over{background:var(--st-a1)}
@d .bar i.full{background:var(--st-a4)}
@d .mtr .bar,@d .ap .sum .bar{height:1rem}
@d .seg i{border-radius:4px}
@d .seg i.on{background:var(--st-a3)}
@d .ap .mrow,@d .ap .grow{padding:1rem 1.25rem}
@d .ap .mrow .amt,@d .ap .grow .of,@d .ap .mrow .of{color:var(--st-ink);font:900 1rem/1.2 var(--nb-disp)}
@d .pill{padding:.125rem .75rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;color:var(--st-ink);font-weight:800}
@d .pill.ok{background:var(--st-a4)}
@d .pill.bad{background:var(--st-a1)}
@d .ap .sum{padding:1.25rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-a3);box-shadow:var(--nb-sh);color:var(--st-ink)}
@d .ap .sum b{font:900 2rem/1 var(--nb-disp);letter-spacing:-.03em;color:var(--st-ink)}
@d .sum .lf{border:var(--nb-bd) solid var(--st-line);background:var(--st-a4)}
@d .sum .lf.bad{background:var(--st-a1)}
@d .sum .lf strong,@d .sum .lf span{color:var(--st-ink)}
@a .col{padding:.75rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-surface);box-shadow:var(--nb-sh-sm)}
@a .col h3{font:900 1.125rem/1.2 var(--nb-disp);color:var(--st-ink)}
@a .col .n{border:var(--nb-bd) solid var(--st-line);background:var(--st-a3);color:var(--st-ink);font-weight:800}
@a .col .card{padding:.75rem;border:var(--nb-bd) solid var(--st-line);border-radius:10px;background:#fff}
@d .ap .card b,@a .slot.short{padding-block:0;border-width:2px;line-height:1.1}
@a .slot b{font:900 1rem/1.25 var(--nb-disp);color:var(--st-ink)}
@a .matrix{border:var(--nb-bd) solid var(--st-line);background:var(--st-line);box-shadow:var(--nb-sh-sm)}
@a .q{background:#fff}
@a .q h3{font:900 1.125rem/1.2 var(--nb-disp)}
@a .cal{border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:#fff;box-shadow:var(--nb-sh-sm)}
@a .slot{padding:.25rem .625rem;border:var(--nb-bd) solid var(--st-line);border-radius:10px;background:var(--st-a3);box-shadow:none}
@a .slot.s-now{background:var(--st-a2);box-shadow:none}
@a .slot.s-bad{background:var(--st-a1);box-shadow:none}
@a .slot.s-done{background:var(--st-a4);box-shadow:none}
@a .slot small,@a .slot .meta{color:var(--st-ink)}
@a .slot .meta{border:0;padding:0;background:none}
@a .hrs span{color:var(--st-ink);font-weight:800}
@a .day .now{background:var(--st-line)}
@a .day .now::before{background:var(--st-line)}
@a .agenda li{padding:.75rem 1rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:#fff;margin-bottom:.75rem;box-shadow:var(--nb-sh-sm)}
@a .agenda time{color:var(--st-ink);font-weight:800}
@d .ap .inp{min-height:3rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:#fff;color:var(--st-ink);font-weight:600;box-shadow:var(--nb-sh-sm)}
@d .fld .lbl{color:var(--st-ink);font:800 1rem/1.2 var(--font)}
@d .ap .set .row{min-height:3.25rem}
@d .sw{width:3rem;height:1.75rem;border:var(--nb-bd) solid var(--st-line);background:#fff}
@d .sw::after{top:2px;left:2px;width:1.1rem;height:1.1rem;background:var(--st-line)}
@d .sw.on{background:var(--st-a4);border-color:var(--st-line)}
@d .sw.on::after{right:2px;background:var(--st-line)}
@d .ap .prose{color:var(--st-ink)}
@a .band{border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;color:var(--st-ink);font-weight:800}
@a .band .n{border:var(--nb-bd) solid var(--st-line);background:var(--st-a3);color:var(--st-ink)}
@a .band .ic{color:var(--st-ink)}
@d .tb .ct{margin-left:.5rem;padding:0 .5rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:var(--st-a3);color:var(--st-ink);font-weight:800}
@d .tb .ni{color:var(--st-ink)}
@d .tb .rk{border-top:var(--nb-bd) solid var(--st-line);color:var(--st-ink);font-weight:800}
@d .tb .rk b{color:var(--st-ink)}
@media(min-width:48rem){
@st .app[data-nav=side]{grid-template-columns:16rem minmax(0,1fr)}
@st .app[data-nav=side] .tb{position:sticky;top:0;flex-direction:column;align-items:stretch;flex-wrap:nowrap;gap:1rem;height:100vh;padding:1.25rem 1rem;overflow:hidden auto;border:0;border-right:var(--nb-bd) solid var(--st-line);background:var(--st-surface)}
@st .app[data-nav=side] .tb .brand{align-self:flex-start;height:auto;padding:.5rem .75rem}
@st .app[data-nav=side] .tb nav{flex:1;flex-direction:column;flex-wrap:nowrap;align-items:stretch;gap:.625rem}
@st .app[data-nav=side] .tb nav a{height:auto;justify-content:space-between;gap:.5rem;padding:.5rem .875rem;border-radius:var(--nb-r);font-size:1rem;text-align:left}
@st .app[data-nav=side] .tb nav a.on{background:var(--st-a2);box-shadow:var(--nb-sh-sm);font-weight:800}
@st .app[data-nav=side] .tb nav a.on::before{display:none}
@st .app[data-nav=side] .tb nav a:hover{background:var(--st-a2)}
@st .app[data-nav=side] .tb .nl{text-align:left}
@st .app[data-nav=side] .mn{margin:0;min-height:100vh;padding:2rem var(--gutter) 3rem;border:0;border-radius:0;background:transparent}
}
@media(max-width:47.99rem){
@d .ap .rows{padding:0;border-radius:0;background:transparent}
@d .ap .row{padding:1rem;background:#fff;background-image:none}
@d .ap .tk .meta{display:inline-flex}
@d .ap .rt b,@d .ap .tt b{font-size:1.125rem}
}
@d .stage{min-height:100vh}
@d .phone{max-width:30rem}
@d .top{height:auto;padding:1rem 1rem .5rem}
@d .top .brand{position:static;max-width:calc(100% - 7rem);transform:none;padding:.375rem .625rem}
@d .top .brand span{font-size:1.125rem}
@d .tbtn{width:2.75rem;height:2.75rem;border:var(--nb-bd) solid var(--st-line);border-radius:12px;background:#fff;color:var(--st-ink);box-shadow:3px 3px 0 var(--st-line)}
@d .scr{padding:.5rem 1rem 1.5rem}
@d .phone .ph{padding-top:1.25rem;border-bottom:0}
@d .phone .ph h1{font:900 2.5rem/.98 var(--nb-disp)}
@d .phone .ph .eyb{margin-top:.75rem}
@d .phone .tl .row{padding:.875rem 1rem}
@d .phone .prog.ring{border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:#fff;box-shadow:var(--nb-sh-sm)}
@d .rg .tr{stroke:var(--st-surface)}
@d .rg .vl{stroke:var(--st-line)}
@d .dock{background:none;padding-top:2.5rem}
@d .tabbar{padding:.25rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;box-shadow:var(--nb-sh-sm);gap:.25rem}
@d .tabbar a{height:3.25rem;color:var(--st-ink);font-weight:800}
@d .tabbar a.on{background:var(--st-a3);box-shadow:inset 0 0 0 var(--nb-bd) var(--st-line)}
@d .fab{width:4rem;height:4rem;border:var(--nb-bd) solid var(--st-line);background:var(--st-action);color:var(--st-on-action);box-shadow:var(--nb-sh-sm)}
@d .wk li,@d .gc{border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:#fff;box-shadow:var(--nb-sh-sm)}
@d .gk{color:var(--st-ink);font-weight:800}
@d .gi{background:var(--st-a1);color:var(--st-ink)}
@d .gx{background:var(--st-a1)}
`

// nbGameCSS draws the game template: the board of outlined cells, the lit cell in the action fill, the hud as outlined numerals.
const nbGameCSS = `
@a .page[data-layout^=game] .ph{padding-bottom:1.25rem;border-bottom:var(--nb-bd) solid var(--st-line)}
@a .page[data-layout^=game] .ph h1{font:900 clamp(2rem,4vw,3rem)/1 var(--nb-disp);letter-spacing:-.035em}
@a .page[data-layout^=game] .ph .eyb{display:inline-block;padding:.25rem .75rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff;color:var(--st-ink);font:800 .9375rem/1.2 var(--font)}
@a .page[data-layout^=game] .ph .sub{color:var(--st-ink);font-size:1.125rem}
@a .bar{height:1.25rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff}
@a .bar i{border-radius:999px;background:var(--st-a4)}
@a .hud .lbl,@a .ghud .lbl,@a .gctrl .lbl,@a .gstat .lbl{color:var(--st-ink);font-weight:800}
@a .gm .board{gap:.75rem}
@a .cell{border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:#fff;box-shadow:var(--nb-sh-sm);transition:transform .12s,box-shadow .12s}
@a .cell:hover{background:var(--st-a2)}
@a .cell:active{transform:translate(3px,3px);box-shadow:0 0 0 var(--st-line)}
@a .cell.lit{background:var(--st-a3);box-shadow:var(--nb-sh)}
@a .hud .row,@a .ctl .rows .row{padding:.75rem 1rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:#fff;box-shadow:var(--nb-sh-sm)}
@a .ctl .rows{display:flex;flex-direction:column;gap:1rem;border-top:0}
@a .hud .big{font:900 2rem/1 var(--nb-disp);letter-spacing:-.03em;color:var(--st-ink)}
@a .rank{color:var(--st-ink);font-weight:900}
@a .gcab{border:var(--nb-bd) solid var(--st-line);background:#fff;box-shadow:var(--nb-sh)}
@a .gbg,@a .ghud,@a .gstage{border-color:var(--st-line);background:var(--st-a2)}
@a .gbar{border:var(--nb-bd) solid var(--st-line);background:#fff}
@a .gbar i{background:var(--st-a3)}
@a .gtit h1{font:900 2.5rem/1 var(--nb-disp)}
`

// nbProCSS draws the dashboard when its app is about numbers (the pro shell): the page greys become the style's ground, surface and
// ink, and its bars, cards, pills and tiles take the line and the hard shadow. "@x" is the pro shell.
const nbProCSS = `
@x{--px-page:var(--st-bg);--px-card:var(--st-surface);--px-hov:var(--st-a2);--px-sel:var(--st-a3);--px-line:var(--st-line);--px-line2:var(--st-line);--px-chrome:var(--st-surface);--ok-t:var(--st-a4);--warn-t:var(--st-a3);--bad-t:var(--st-a1);--inf-t:var(--st-a2);--ok-x:var(--st-ink);--warn-x:var(--st-ink);--bad-x:var(--st-ink);--inf-x:var(--st-ink);--ok:var(--st-line);--warn:var(--st-line);--bad:var(--st-line);--info:var(--st-line);background:transparent}
@x .px-top{min-height:3.5rem;padding:.25rem var(--gutter);border-bottom:var(--nb-bd) solid var(--st-line);background:var(--st-surface)}
@x .px-crumb{font-weight:800}
@x .btn{min-height:2.5rem;height:auto;padding:0 1.25rem;border-radius:999px;background:var(--st-action);color:var(--st-on-action);box-shadow:3px 3px 0 var(--st-line);font:900 1rem/1.1 var(--nb-disp)}
@x .btn:hover{background:var(--st-action);transform:translate(2px,2px);box-shadow:1px 1px 0 var(--st-line)}
@x .px-side.tb{display:none}
@x .px-side{border-right:var(--nb-bd) solid var(--st-line);background:var(--st-surface)}
@media(min-width:64rem){@st .app.px .px-side.tb{display:flex}}
@x .px-side nav{display:flex;flex-direction:column;flex-wrap:nowrap;align-items:stretch;gap:.625rem}
@x .px-side nav a{justify-content:flex-start;gap:.625rem;text-align:left}
@x .px-side nav a .nl{flex:1;text-align:left}
@x .px-side nav a.on{background:var(--st-a2);box-shadow:var(--nb-sh-sm)}
@x .px-side .ct{margin-left:auto;padding:0 .5rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:var(--st-a3);color:var(--st-ink);font-weight:800}
@x .px-team,@x .px-foot{color:var(--st-ink);font-weight:800}
@x .px-find{min-height:2.5rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:#fff;color:var(--st-ink);box-shadow:var(--nb-sh-sm);font-weight:700}
@x .px-find kbd,@x kbd{border:var(--nb-bd) solid var(--st-line);background:var(--st-a3);color:var(--st-ink);font-weight:800}
@x .rk{margin-top:.5rem;padding:.625rem .875rem;border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-a3);box-shadow:var(--nb-sh-sm);color:var(--st-ink)}
@x .px-ph h1{font:900 clamp(2rem,4vw,3rem)/1 var(--nb-disp);letter-spacing:-.035em}
@x .px-ph .sub,@x .px-uh,@x .px-c small,@x .px-c-v span{color:var(--st-ink)}
@x .px-chip{height:auto;padding:.125rem .75rem;border:var(--nb-bd) solid var(--st-line);background:#fff;color:var(--st-ink);font-weight:800}
@x .px-card,@x .px-c{border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-surface);box-shadow:var(--nb-sh-sm)}
@x .px-card{overflow:hidden}
@x .px-c b,@x .px-sec>h2{font:900 1.125rem/1.25 var(--nb-disp);color:var(--st-ink)}
@x .px-sec>h2{font-size:1.375rem}
@x .px-ib,@x .px-btn,@x .px-search,@x .px-seg{border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:#fff;color:var(--st-ink);font-weight:800}
@x .px-ib,@x .px-btn{box-shadow:3px 3px 0 var(--st-line)}
@x .px-btn{min-height:2.25rem;height:auto}
@x .px-seg button.on{background:var(--st-a3);color:var(--st-ink)}
@x .px-search{color:var(--st-ink)}
@x .px-tile,@x .px-av{border:var(--nb-bd) solid var(--st-line);background:var(--st-a3);color:var(--st-ink);font-weight:900}
@x .px-av.sm{border-width:2px;background:var(--st-a4)}
@x .pxp{min-height:0;padding:.125rem .625rem;border:var(--nb-bd) solid var(--st-line);background:var(--st-surface);color:var(--st-ink);font-weight:800}
@x .pxp.ok{background:var(--st-a4)}
@x .pxp.warn{background:var(--st-a3)}
@x .pxp.bad{background:var(--st-a1)}
@x .pxp.info{background:var(--st-a2)}
@x .pxs i,@x .pxp i{background:var(--st-line)}
@x .px-c-v strong,@x .px-kpi strong{font-family:var(--nb-disp);font-weight:900;color:var(--st-ink)}
@x .px-kpi{border-bottom:var(--nb-bd) solid var(--st-line)}
@x .px-kpi>div{border-right:var(--nb-bd) solid var(--st-line)}
@x .px-kpi>div:first-child{box-shadow:none;background:var(--st-a3)}
@x .px-kpi .lbl{color:var(--st-ink);font-weight:800}
@x .pxr .t{stroke:var(--st-bg)}
@x .pxr .v{stroke:var(--st-line)}
@x .pxr circle{stroke-width:4}
@x .px-c .bar{height:.875rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:#fff}
@x .px-c .bar i{border-radius:999px;background:var(--st-a3)}
@x .px-c .bar i.full{background:var(--st-a4)}
@x .px-c .bar i.over{background:var(--st-a1)}
@x .px-plot .g{stroke:var(--st-line);opacity:.18}
@x .px-plot .ln{stroke:var(--st-line);stroke-width:3}
@x .px-plot .lim{stroke:var(--st-line);stroke-width:2}
@x .px-plot .s0{stop-color:var(--st-a3);stop-opacity:.9}
@x .px-plot .s1{stop-color:var(--st-a3);stop-opacity:.2}
@x .px-plot circle{fill:#fff;stroke:var(--st-line);stroke-width:3px;vector-effect:non-scaling-stroke}
@x .px-yl span{color:var(--st-ink);font-weight:800}
@x .n{padding:0 .5rem;border:var(--nb-bd) solid var(--st-line);border-radius:999px;background:var(--st-a3);color:var(--st-ink);font-weight:800}
@x .px-col{border:var(--nb-bd) solid var(--st-line);border-radius:var(--nb-r);background:var(--st-surface);box-shadow:var(--nb-sh-sm)}
@x .px-uh{border-bottom:var(--nb-bd) solid var(--st-line)}
@x .px-al{color:var(--st-ink)}
@x .px-main{padding-inline:var(--gutter)}
`
