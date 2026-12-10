package ui

import (
	"fmt"
	"slices"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// An art style draws the mock's Project colours design as a technique (outlines and hard shadows, a serif masthead, frosted glass)
// without changing a word of the page. One style is one file, mockui_artstyle_<id>.go, that calls registerStyle from init. The
// catalogue (ids, labels, family, ground, which styles the product templates draw) lives in rolecontext.MockStyleTable; a style
// here only says how its id is drawn. design/mock-references/art-styles.md ("How to add a style") is the checklist.
//
// What the renderer does for a styled page:
//  1. Tokens turns the project's seven colours into the style's palette. That palette, not the project's, becomes the page theme,
//     so every template (all the :root variables, the landing tiles, the shop and the blog colours) follows it with no further work.
//  2. The template draws as its plainest flavour (the mood the Context creator wrote picked a decorated one, which would fight the
//     style): landing smooth, shop calm, blog paper, portfolio studio, countdown elegant, the apps calm.
//  3. CSS is appended after the template's own CSS, scoped under body[data-style="<id>"] (write @st for that scope), inside
//     /*flavour:style*/ ... /*end:style*/ markers that the shared-scale tests skip.
//  4. Heroes may replace the opening of a template's first screen with the style's own markup.
type artStyle struct {
	// ID is a key of rolecontext.MockStyleTable: label, family, ground and the tool flag are read from there, not repeated here.
	ID string
	// Tokens derives the style's palette from the project's seven colours: never a colour that is not from the theme, unless the
	// style defines the hue (a signal red, a gold), and then through the guard helpers so every pair holds its contrast.
	Tokens func(th rolecontext.MockTheme) styleTokens
	// CSS is the style's stylesheet. It may read the tokens as --st-bg, --st-surface, --st-ink, --st-muted, --st-line, --st-action,
	// --st-on-action, --st-a1..3, --st-on-a1..3, --st-link and every key of styleTokens.Extra as --st-<key>, and the shared
	// helpers of mockui_artstyle_kit.go. Animations belong inside @media (prefers-reduced-motion: no-preference).
	CSS func(c *mockCtx) string
	// Heroes replaces the opening of a template's first screen. Keys: landing, shop, countdown, blog, portfolio, dashboard,
	// mobile-app, game. A template with no key keeps its own opening and only gets the CSS skin. The function returns the markup of
	// the opening alone (no <main>); the screen's items, plans, rows and footer stay the template's own.
	Heroes map[string]func(c *mockCtx) string
	// Allow lists the slop-lint rules this style breaks on purpose, each with the reason it is native to the style.
	Allow map[slopRule]string
}

// Info is the style's row of rolecontext.MockStyleTable.
func (s artStyle) Info() rolecontext.MockStyle {
	info, _ := rolecontext.MockStyleInfo(s.ID)
	return info
}

var heroKeys = []string{
	"landing", "shop", "countdown", "blog", "portfolio", "dashboard", "mobile-app", "game",
}

// heroKeyOf is the Heroes key of a template: the mock template id, except that a shop is "shop".
func heroKeyOf(template string) string {
	if template == rolecontext.TemplateEcommerce {
		return "shop"
	}
	return template
}

var styles = map[string]artStyle{}

// registerStyle is called from init in each style's own file. It panics on a duplicate id, an id outside the catalogue and a hero key no
// template reads, so a mistake fails the first test run, never a page.
func registerStyle(s artStyle) {
	if _, ok := rolecontext.MockStyleInfo(s.ID); !ok {
		panic("art style " + s.ID + " is not in rolecontext.MockStyleTable")
	}
	if _, dup := styles[s.ID]; dup {
		panic("art style " + s.ID + " is registered twice")
	}
	if s.Tokens == nil || s.CSS == nil {
		panic("art style " + s.ID + " has no Tokens or no CSS")
	}
	for k := range s.Heroes {
		if !slices.Contains(heroKeys, k) {
			panic("art style " + s.ID + " has a hero for " + k + ", which is not one of " + strings.Join(heroKeys, ", "))
		}
	}
	styles[s.ID] = s
}

// styleFor is the style a page is drawn in: only the Project colours design draws one, only a registered style, and only when the
// spec still passes the rule the validator applies (a spec saved before a rule changed draws as the house look).
func styleFor(spec rolecontext.MockUISpec, d mockDesign) *artStyle {
	if !d.Brand || spec.Style == "" {
		return nil
	}
	s, ok := styles[spec.Style]
	if !ok || rolecontext.CheckMockStyle(spec) != nil {
		return nil
	}
	return &s
}

// styleOnPage is the neutral spec a styled page is drawn from: the mood and font that picked a decorated flavour of the house look
// no longer apply, because the style is the look.
func styleOnPage(spec rolecontext.MockUISpec) rolecontext.MockUISpec {
	spec.Mood, spec.Font = "calm", "sans"
	return spec
}

// styleHero is the style's replacement for the opening of the current template, if it has one.
func (c *mockCtx) styleHero(key string) (string, bool) {
	if c.style == nil {
		return "", false
	}
	if hero, ok := c.style.Heroes[key]; ok {
		return hero(c), true
	}
	return "", false
}

// styleScope is what @st stands for in a style's CSS.
func styleScope(id string) string { return `body[data-style="` + id + `"]` }

const (
	styleOpen  = "/*flavour:style*/"
	styleClose = "/*end:style*/"
)

// styleSheet is the whole of a styled page's style block: the tokens as variables, the page's own variables remapped to them, the shared
// helpers, then the style's CSS, between the markers the shared tests skip.
func (c *mockCtx) styleSheet() string {
	scope := styleScope(c.style.ID)
	var b strings.Builder
	b.WriteString(styleOpen)
	b.WriteString(scope + `{` + c.tok.vars() + `}`)
	b.WriteString(strings.ReplaceAll(styleKitCSS, "@st", scope))
	b.WriteString(strings.ReplaceAll(c.style.CSS(c), "@st", scope))
	b.WriteString(styleClose)
	return b.String()
}

// ---------- tokens ----------

// styleTokens is a style's palette. Every pair the page reads is guaranteed by check: Ink and Muted on Bg and on Surface, Link on Bg
// and the label colour on each fill at 4.5:1 or more. Hex values only, lower case.
type styleTokens struct {
	Bg, Surface string // the page and the panels
	Ink, Muted  string // text and quiet text
	Line        string // outlines, rules, hairlines
	Action      string // the one primary action's fill
	OnAction    string // its label
	A1, A2, A3  string // the style's accent fills; a label on one is OnA1..OnA3
	OnA1, OnA2  string
	OnA3        string
	Link        string // an accent that reads as text on Bg
	// Extra holds roles only this style knows (a foil, a second ink); each is emitted as --st-<key>.
	Extra map[string]string
}

// theme is the page theme the template draws from.
func (t styleTokens) theme() rolecontext.MockTheme {
	return rolecontext.MockTheme{Background: t.Bg, Surface: t.Surface, Text: t.Ink, Muted: t.Muted, Primary: t.Action, Secondary: t.A2, Accent: t.A3}
}

// vars is the token declarations, in a fixed order so a page renders the same bytes every time.
func (t styleTokens) vars() string {
	var b strings.Builder
	for _, kv := range [][2]string{
		{"bg", t.Bg}, {"surface", t.Surface}, {"ink", t.Ink}, {"muted", t.Muted}, {"line", t.Line}, {"action", t.Action}, {"on-action", t.OnAction},
		{"a1", t.A1}, {"a2", t.A2}, {"a3", t.A3}, {"on-a1", t.OnA1}, {"on-a2", t.OnA2}, {"on-a3", t.OnA3}, {"link", t.Link},
	} {
		fmt.Fprintf(&b, "--st-%s:%s;", kv[0], kv[1])
	}
	keys := make([]string, 0, len(t.Extra))
	for k := range t.Extra {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "--st-%s:%s;", k, t.Extra[k])
	}
	return b.String()
}

const styleTextRatio = 4.5

// pairs is every foreground and ground the tokens promise a reader.
func (t styleTokens) pairs() [][3]string {
	return [][3]string{
		{"ink on bg", t.Ink, t.Bg}, {"ink on surface", t.Ink, t.Surface}, {"muted on bg", t.Muted, t.Bg}, {"muted on surface", t.Muted, t.Surface},
		{"link on bg", t.Link, t.Bg}, {"label on action", t.OnAction, t.Action},
		{"label on a1", t.OnA1, t.A1}, {"label on a2", t.OnA2, t.A2}, {"label on a3", t.OnA3, t.A3},
	}
}

// check reports the first promised pair that falls under 4.5:1, and any value that is not a #rrggbb hex.
func (t styleTokens) check() error {
	for _, p := range t.pairs() {
		if !colorRe.MatchString(p[1]) || !colorRe.MatchString(p[2]) {
			return fmt.Errorf("%s: %s on %s is not a hex pair", p[0], p[1], p[2])
		}
		if c := rolecontext.Contrast(p[1], p[2]); c < styleTextRatio {
			return fmt.Errorf("%s: %s on %s is %.2f:1", p[0], p[1], p[2], c)
		}
	}
	return nil
}

// baseTokens is the theme itself as tokens, every pair guarded: the starting point a style then tunes. Ink and Muted are fitted toward
// the page's opposite until they hold 4.5:1 on both the page and the panel; the action keeps the theme's Primary and gets the label
// that reads on it; the three accents are the theme's Primary, Secondary and Accent.
func baseTokens(th rolecontext.MockTheme) styleTokens {
	t := styleTokens{Bg: th.Background, Surface: th.Surface}
	t.Ink = holdOn(th.Text, styleTextRatio, t.Bg, t.Surface)
	t.Muted = holdOn(th.Muted, styleTextRatio, t.Bg, t.Surface)
	t.Line = t.Ink
	t.Action, t.A1, t.A2, t.A3 = th.Primary, th.Primary, th.Secondary, th.Accent
	return t.finish()
}

// finish fills what follows from the rest: the label on the action and on each fill, and a Link that reads on the page.
func (t styleTokens) finish() styleTokens {
	t.OnAction, t.OnA1, t.OnA2, t.OnA3 = labelOn(t.Action), labelOn(t.A1), labelOn(t.A2), labelOn(t.A3)
	if t.Link == "" {
		t.Link = holdOn(t.Action, styleTextRatio, t.Bg)
	}
	return t
}

// labelOn is the text colour that reads on a fill: white or near-black, whichever holds more contrast (never under 4.58:1).
func labelOn(fill string) string { return readableOn(fill) }

// holdOn moves fg toward the opposite of the first ground (white on a dark page, near-black on a light one) until it holds the ratio on
// every ground, and returns it unchanged when it already does.
func holdOn(fg string, ratio float64, grounds ...string) string {
	ok := func(c string) bool {
		for _, g := range grounds {
			if rolecontext.Contrast(c, g) < ratio {
				return false
			}
		}
		return true
	}
	if ok(fg) {
		return fg
	}
	toward := "#0b0b12"
	if readableOn(grounds[0]) == "#ffffff" {
		toward = "#ffffff"
	}
	for i := 1; i <= 40; i++ {
		if c := mix(fg, toward, float64(i)/40); ok(c) {
			return c
		}
	}
	return toward
}

// hueShift turns a colour's hue by deg degrees and keeps its saturation and lightness: how a style gets a second and a third hue from
// one the person chose.
func hueShift(hex string, deg float64) string {
	h, s, l := hslOf(hex)
	return hexOfHSL(h+deg/360, s, l)
}

// withLight returns the colour at lightness l (0 to 1), its hue and saturation kept: a fill pulled to a tone a label can sit on.
func withLight(hex string, l float64) string {
	h, s, _ := hslOf(hex)
	return hexOfHSL(h, s, l)
}

// withSat returns the colour at saturation s, hue and lightness kept.
func withSat(hex string, s float64) string {
	h, _, l := hslOf(hex)
	return hexOfHSL(h, s, l)
}

// fill is an accent pulled to a flat tone that carries a label at 4.5:1 and stays as near the accent as it can: ink-on-pastel styles use
// it so a person's saturated brand colour becomes a fill the black label still reads on.
func fill(accent, label string) string {
	if rolecontext.Contrast(accent, label) >= styleTextRatio {
		return accent
	}
	h, s, l := hslOf(accent)
	step := 0.02
	if rolecontext.Contrast(label, "#000000") > rolecontext.Contrast(label, "#ffffff") {
		step = -0.02
	}
	for range 50 {
		l = min(max(l+step, 0), 1)
		if c := hexOfHSL(h, s, l); rolecontext.Contrast(c, label) >= styleTextRatio {
			return c
		}
	}
	return mix(accent, label, .9)
}

// stylePage is what renderMockUI needs from a style once per page.
func (c *mockCtx) stylePage(th rolecontext.MockTheme) rolecontext.MockTheme {
	c.tok = c.style.Tokens(th)
	return c.tok.theme()
}
