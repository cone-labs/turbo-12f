package ui

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

// withStyles swaps the registry for the test and puts it back.
func withStyles(t *testing.T, set ...artStyle) {
	t.Helper()
	old := styles
	styles = map[string]artStyle{}
	t.Cleanup(func() { styles = old })
	for _, s := range set {
		registerStyle(s)
	}
}

// probeStyle is the smallest style that draws: the project's own tokens, no CSS, and a marker in place of every opening.
func probeStyle(id string) artStyle {
	heroes := map[string]func(*mockCtx) string{}
	for _, k := range heroKeys {
		heroes[k] = func(c *mockCtx) string {
			return `<header class="hero" data-probe="` + k + `"><h1 class="display">` + esc(c.scr.Headline) + `</h1>` + c.ctaButton("lg") + `</header>`
		}
	}
	return artStyle{ID: id, Tokens: baseTokens, CSS: func(*mockCtx) string { return `@st .btn{text-transform:none}` }, Heroes: heroes}
}

// ---------- the registry ----------

func TestAStyleMustBeInTheCatalogueAndRegisteredOnce(t *testing.T) {
	good := func(id string) artStyle { return probeStyle(id) }
	for name, tc := range map[string]struct {
		s    artStyle
		want string
	}{
		"an id the table does not hold": {good("cubism"), "not in rolecontext.MockStyleTable"},
		"no tokens":                     {artStyle{ID: "swiss", CSS: good("swiss").CSS}, "no Tokens"},
		"no css":                        {artStyle{ID: "swiss", Tokens: baseTokens}, "no Tokens or no CSS"},
		"a hero no template reads": {func() artStyle {
			s := good("swiss")
			s.Heroes = map[string]func(*mockCtx) string{"footer": nil}
			return s
		}(), "not one of"},
	} {
		t.Run(name, func(t *testing.T) {
			withStyles(t)
			defer func() {
				if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), tc.want) {
					t.Fatalf("wanted a panic naming %q, got %v", tc.want, r)
				}
			}()
			registerStyle(tc.s)
		})
	}
	withStyles(t, good("swiss"))
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), "twice") {
			t.Fatalf("a duplicate id did not panic: %v", r)
		}
	}()
	registerStyle(good("swiss"))
}

func TestOnlyTheProjectColoursDesignOfAFittingSpecIsDrawnInAStyle(t *testing.T) {
	withStyles(t, probeStyle("swiss"), probeStyle("aurora-glass"))
	spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "swiss")
	for _, d := range mockDesigns {
		if got := styleFor(spec, d) != nil; got != d.Brand {
			t.Errorf("design %s: styled = %v", d.ID, got)
		}
	}
	for name, s := range map[string]rolecontext.MockUISpec{
		"no style":                     withStyle(spec, ""),
		"a style nobody registered":    withStyle(spec, "terminal"),
		"a dark style on a light page": withStyle(spec, "aurora-glass"),
	} {
		if styleFor(s, mockDesigns[2]) != nil {
			t.Errorf("%s: drawn in a style", name)
		}
	}
	dash := withStyle(styleSpecs()[rolecontext.TemplateDashboard], "swiss")
	if designFor(dash, "").ID != designBrand || designFor(withStyle(dash, ""), "").ID != designCircuit {
		t.Errorf("a styled dashboard opens on %s and an unstyled one on %s", designFor(dash, "").ID, designFor(withStyle(dash, ""), "").ID)
	}
}

// ---------- the house look is untouched ----------

func TestASpecWithoutAStyleDrawsExactlyTheHouseLook(t *testing.T) {
	withStyles(t, probeStyle("swiss"), probeStyle("aurora-glass"))
	for _, template := range styleTemplates {
		spec := styleSpecs()[template]
		for _, s := range spec.Screens {
			for _, design := range allDesigns {
				for _, device := range []string{"desktop", "mobile"} {
					plain := renderMockUI(spec, s.ID, device, design, "n", mockNow)
					for _, marker := range []string{"data-style", "st-grain", styleOpen, "--st-", "data-probe"} {
						if strings.Contains(plain, marker) {
							t.Fatalf("%s/%s/%s/%s: a page with no style carries %q", template, s.ID, design, device, marker)
						}
					}
					if design != designBrand {
						if got := renderMockUI(withStyle(spec, "swiss"), s.ID, device, design, "n", mockNow); got != plain {
							t.Fatalf("%s/%s/%s/%s: a style changed the factory look", template, s.ID, design, device)
						}
					} else if got := renderMockUI(withStyle(spec, "aurora-glass"), s.ID, device, design, "n", mockNow); got != plain {
						t.Fatalf("%s/%s/%s/%s: a style the page cannot carry changed the page", template, s.ID, design, device)
					}
				}
			}
		}
	}
}

func TestAStyledPageNamesItsStyleCarriesItsFiltersOnceAndSkipsTheMood(t *testing.T) {
	withStyles(t, probeStyle("swiss"))
	spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "swiss")
	doc := renderMockUI(spec, "home", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{`data-style="swiss"`, `<svg width="0" height="0" aria-hidden="true"`, `id="st-grain"`, `id="st-rough"`, `id="st-torn"`, `id="st-duotone"`, styleOpen, styleClose, `body[data-style="swiss"]{--st-bg:`, `data-fl="smooth"`} {
		if !strings.Contains(doc, want) {
			t.Errorf("the styled page lacks %q", want)
		}
	}
	if strings.Count(doc, `id="st-grain"`) != 1 || strings.Count(doc, styleOpen) != 1 {
		t.Error("the filters or the style block are written more than once")
	}
	// the mood the Context creator wrote picked the neon or the cute flavour; under a style the plainest flavour is drawn
	neon := withStyle(styleSpecs()[rolecontext.TemplateLanding], "swiss")
	neon.Mood, neon.Theme = "bold", sampleTheme("#050505", "#101010", "#f4f4f4", "#a3a3a3", "#22ff88", "#ff2bd6", "#ffe600")
	neon.Style = ""
	if d := renderMockUI(neon, "home", "desktop", designBrand, "n", mockNow); !strings.Contains(d, `data-fl="neon"`) {
		t.Fatal("the control spec does not draw the neon flavour without a style")
	}
}

func TestTheStylePaletteBecomesThePageTheme(t *testing.T) {
	custom := probeStyle("swiss")
	custom.Tokens = func(th rolecontext.MockTheme) styleTokens {
		t := baseTokens(th)
		t.Bg, t.Surface = "#faf0d7", "#ffffff"
		return t.finish()
	}
	withStyles(t, custom)
	doc := renderMockUI(withStyle(styleSpecs()[rolecontext.TemplateEcommerce], "swiss"), "products", "desktop", designBrand, "n", mockNow)
	if !strings.Contains(doc, `:root{--bg:#faf0d7;--surface:#ffffff;`) || !strings.Contains(doc, `--st-bg:#faf0d7;`) {
		t.Errorf("the page does not take its colours from the style's tokens:\n%.400s", doc)
	}
}

// ---------- every hero key is wired to its template ----------

func TestEveryHeroKeyReplacesTheOpeningOfItsTemplateAndOnlyThere(t *testing.T) {
	withStyles(t, probeStyle("swiss"))
	type spot struct{ template, screen string }
	for key, sp := range map[string]spot{
		"landing": {rolecontext.TemplateLanding, "home"}, "shop": {rolecontext.TemplateEcommerce, "products"}, "countdown": {rolecontext.TemplateCountdown, "home"},
		"blog": {rolecontext.TemplateBlog, "home"}, "portfolio": {rolecontext.TemplatePortfolio, "work"}, "dashboard": {rolecontext.TemplateDashboard, "orders"},
		"mobile-app": {rolecontext.TemplateMobileApp, "today"}, "game": {rolecontext.TemplateGame, "play"},
	} {
		spec := withStyle(styleSpecs()[sp.template], "swiss")
		for _, device := range []string{"desktop", "mobile"} {
			doc := renderMockUI(spec, sp.screen, device, designBrand, "n", mockNow)
			if n := strings.Count(doc, `data-probe="`+key+`"`); n != 1 {
				t.Errorf("%s on %s: the %s hero is drawn %d times", sp.template, device, key, n)
			}
			if n := strings.Count(doc, "data-probe="); n != 1 {
				t.Errorf("%s on %s: %d heroes on one page", sp.template, device, n)
			}
			if h1 := strings.Count(doc, "<h1"); h1 != 1 {
				t.Errorf("%s on %s: %d h1 on the page, a hero must be the page's one h1", sp.template, device, h1)
			}
		}
		for _, s := range spec.Screens[1:] {
			if strings.Contains(renderMockUI(spec, s.ID, "desktop", designBrand, "n", mockNow), "data-probe=") && sp.template != rolecontext.TemplateGame {
				t.Errorf("%s/%s: a later screen got the opening", sp.template, s.ID)
			}
		}
	}
	if len(heroKeys) != 8 {
		t.Errorf("the contract names 8 hero keys, the renderer has %v", heroKeys)
	}
}

// ---------- tokens ----------

func TestTokensKeepEveryPairAtFourPointFiveToOneOnEveryPalette(t *testing.T) {
	palettes := landingThemes()
	palettes["project"] = styleTheme
	palettes["near-ink"] = sampleTheme("#ffffff", "#f4f4f4", "#767676", "#999999", "#aaaaaa", "#bbbbbb", "#cccccc")
	palettes["dark-low"] = sampleTheme("#101010", "#181818", "#707070", "#505050", "#303030", "#404040", "#505050")
	for name, th := range palettes {
		tok := baseTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if tok.Action != safeTheme(th).Primary {
			t.Errorf("%s: the action colour moved from the person's primary", name)
		}
		if tok.vars() != baseTokens(safeTheme(th)).vars() {
			t.Errorf("%s: the same palette gives different variables", name)
		}
	}
	if err := (styleTokens{Bg: "#ffffff", Surface: "#ffffff", Ink: "#bbbbbb", Muted: "#000000", Link: "#000000", OnAction: "#000000", Action: "#000000", OnA1: "#000000", OnA2: "#000000", OnA3: "#000000", A1: "#ffffff", A2: "#ffffff", A3: "#ffffff"}).check(); err == nil || !strings.Contains(err.Error(), "ink on bg") {
		t.Errorf("the guard does not catch faint ink: %v", err)
	}
}

func TestTokenHelpersMoveColoursToTheContrastTheyPromise(t *testing.T) {
	if got := holdOn("#aaaaaa", 4.5, "#ffffff"); rolecontext.Contrast(got, "#ffffff") < 4.5 || got == "#aaaaaa" {
		t.Errorf("holdOn left %s", got)
	}
	if got := holdOn("#222222", 4.5, "#ffffff"); got != "#222222" {
		t.Errorf("holdOn moved a colour that already held: %s", got)
	}
	if got := holdOn("#444444", 4.5, "#101010", "#181818"); rolecontext.Contrast(got, "#101010") < 4.5 || rolecontext.Contrast(got, "#181818") < 4.5 || got <= "#444444" {
		t.Errorf("holdOn on a dark page gave %s", got)
	}
	if got := fill("#ff3b30", "#000000"); rolecontext.Contrast(got, "#000000") < 4.5 {
		t.Errorf("a pastel fill for black text is %s", got)
	}
	if got := fill("#1d4ed8", "#ffffff"); rolecontext.Contrast(got, "#ffffff") < 4.5 {
		t.Errorf("a dark fill for white text is %s", got)
	}
	if a, b := hueShift("#c026d3", 60), hueShift("#c026d3", 60); a != b || a == "#c026d3" {
		t.Errorf("hueShift: %s %s", a, b)
	}
	if h1, _, _ := hslOf(hueShift("#ff0000", 120)); int(h1*360+.5) != 120 {
		t.Errorf("a 120 degree shift of red lands on hue %.0f", h1*360)
	}
}

// ---------- the kit ----------

func balanced(s string) bool {
	return strings.Count(s, "(") == strings.Count(s, ")") && strings.Count(s, "{") == strings.Count(s, "}")
}

func TestTheKitMakesWellFormedDeterministicCSSAndSVG(t *testing.T) {
	for name, got := range map[string]string{
		"grainURI":      grainURI(.9, 2, .07, "#8a6a4a"),
		"grainLayer":    grainLayer("@st::after", .8, 3, .5, "#000000", "multiply"),
		"hardShadow":    hardShadow(6, "#000000"),
		"halftone":      halftone("#ff4fa3", 9, 34),
		"hatch":         hatch("#111111", 45, 7, 1),
		"checker":       checker("#111111", "#ffffff", 8),
		"zigzag":        zigzag("#111111", 8),
		"squigglePath":  squigglePath(40, 4, 4),
		"squiggleURI":   squiggleURI("#14121c", 3),
		"sunburst":      sunburst("rgba(201,162,74,.22)", 7.5),
		"scanlines":     scanlines(.2),
		"tornClip":      tornClip(brandSeed("Marlowe"), 12),
		"starClip":      starClip(),
		"notchClip":     notchClip(14),
		"stepClip":      stepClip(8),
		"styleDefs":     styleDefs(baseTokens(styleTheme)),
		"duotoneFilter": duotoneFilter("d", "#101010", "#f0e8d8"),
	} {
		if got == "" || !balanced(got) || strings.Contains(got, "NaN") || strings.Contains(got, "%!") {
			t.Errorf("%s is not well formed: %s", name, got)
		}
		for _, bad := range []string{"url(http", "url('http", `url("http`, "@import", "<script", "<img"} {
			if strings.Contains(got, bad) {
				t.Errorf("%s reaches for the network with %q", name, bad)
			}
		}
	}
	if hardShadow(6, "#000") != "6px 6px 0 #000" || hardShadowPressed(6, "#000") != "3px 3px 0 #000" {
		t.Errorf("shadows: %s %s", hardShadow(6, "#000"), hardShadowPressed(6, "#000"))
	}
	if !strings.HasPrefix(squigglePath(40, 4, 4), "M0 4.0 q5.0 -8.0 10.0 0 q5.0 8.0 10.0 0") {
		t.Errorf("squiggle: %s", squigglePath(40, 4, 4))
	}
	if g := grainURI(.9, 2, .07, "#8a6a4a"); !strings.Contains(g, "feTurbulence") || strings.ContainsAny(strings.TrimPrefix(g, `url("`), `<>#`) {
		t.Errorf("a data URI carries raw angle brackets or hashes: %s", g)
	}
	if grainURI(.9, 2, .07, "#8a6a4a") != grainURI(.9, 2, .07, "#8a6a4a") {
		t.Error("grain is not deterministic")
	}
}

func TestTheRotationBankAndTheSeedGiveTheSameVariationEveryTime(t *testing.T) {
	for i := -8; i < 24; i++ {
		got := rotation(i)
		found := false
		for _, a := range rotationBank {
			found = found || got == fmt.Sprintf("rotate(%gdeg)", a)
		}
		if !found {
			t.Fatalf("rotation(%d) = %s is not in the bank", i, got)
		}
	}
	if rotation(1) != rotation(9) || rotation(-1) != rotation(7) {
		t.Error("the bank is not indexed by position")
	}
	a, b := brandSeed("Marlowe Bakehouse"), brandSeed("  marlowe bakehouse ")
	if a != b || a == brandSeed("Corner Bakery") {
		t.Errorf("seeds: %d %d %d", a, b, brandSeed("Corner Bakery"))
	}
	spread := map[int]bool{}
	for _, name := range []string{"Ana", "Bo", "Cy", "Di", "Ed", "Flo", "Gus", "Hal", "Ivy", "Jo"} {
		v := seedPick(brandSeed(name), "hill", 5)
		if v < 0 || v >= 5 {
			t.Fatalf("seedPick out of range: %d", v)
		}
		spread[v] = true
	}
	if len(spread) < 3 {
		t.Errorf("ten brands pick only %d of 5 variants", len(spread))
	}
	if f := seedFloat(a, "angle", -2, 2); f < -2 || f > 2 || f != seedFloat(a, "angle", -2, 2) {
		t.Errorf("seedFloat: %v", f)
	}
	if tc := tornClip(a, 10); tc != tornClip(a, 10) || tc == tornClip(brandSeed("other"), 10) || !strings.HasPrefix(tc, "polygon(0 0,100% 0,100% 100%,100.0% ") {
		t.Errorf("tornClip: %s", tc)
	}
}

// ---------- the safety rules every style is held to ----------

var (
	networkRe  = regexp.MustCompile(`(?i)url\(\s*["']?\s*(?:https?:|//)|@import|@font-face|<img\b|<link\b|<iframe\b|\bsrc=["']?(?:https?:|//)|\bhref=["']?(?:https?:|//)`)
	urlRefRe   = regexp.MustCompile(`url\(#([A-Za-z][\w-]*)\)`)
	idRe       = regexp.MustCompile(`\bid="([A-Za-z][\w-]*)"`)
	tokenVarRe = regexp.MustCompile(`--st-([a-z0-9-]+):(#[0-9a-f]{6});`)
)

func styleBlock(doc string) string {
	i, j := strings.Index(doc, styleOpen), strings.Index(doc, styleClose)
	if i < 0 || j < i {
		return ""
	}
	return doc[i : j+len(styleClose)]
}

// withoutFrameScript drops the one script every mock page carries, which names postMessage and is not the style's.
func withoutFrameScript(doc string) string {
	i := strings.Index(doc, "<script")
	if i < 0 {
		return doc
	}
	return doc[:i]
}

// outsideReducedMotion returns the animation declarations of a stylesheet that sit outside @media (prefers-reduced-motion: no-preference).
func outsideReducedMotion(css string) []string {
	var out []string
	type ctx struct{ opted bool }
	stack := []ctx{{}}
	start := 0
	for i := range len(css) {
		switch css[i] {
		case '{':
			head := strings.ReplaceAll(strings.TrimSpace(css[start:i]), " ", "")
			parent := stack[len(stack)-1]
			stack = append(stack, ctx{opted: parent.opted || strings.HasPrefix(head, "@media") && strings.Contains(head, "prefers-reduced-motion:no-preference")})
			start = i + 1
		case '}':
			body := css[start:i]
			if len(stack) > 0 && !stack[len(stack)-1].opted {
				for _, decl := range strings.Split(body, ";") {
					d := strings.TrimSpace(decl)
					if strings.HasPrefix(d, "animation") && !strings.HasPrefix(d, "animation:none") && d != "animation-timeline:auto" {
						out = append(out, d)
					}
				}
			}
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
			start = i + 1
		}
	}
	return out
}

// colourLiteralsOutsideTokens lists hex and rgba colours written in a style's CSS that are neither black or white nor one of the style's
// own token values (the fixed hues a style defines live in Tokens, passed through the guards, never in the stylesheet).
func colourLiteralsOutsideTokens(css string, tokens map[string]bool) []string {
	var out []string
	for _, h := range regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`).FindAllString(css, -1) {
		l := strings.ToLower(h)
		switch l {
		case "#000", "#fff", "#000000", "#ffffff", "#0000", "#ffff":
			continue
		}
		if !tokens[l] {
			out = append(out, h)
		}
	}
	for _, m := range regexp.MustCompile(`rgba?\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)`).FindAllStringSubmatch(css, -1) {
		isBW := func(s string) bool { return s == "0" || s == "255" }
		if !(isBW(m[1]) && isBW(m[2]) && isBW(m[3])) && !(m[1] == m[2] && m[2] == m[3] && (m[1] == "0" || m[1] == "255")) {
			if !tokens[fmt.Sprintf("#%02x%02x%02x", atoi(m[1]), atoi(m[2]), atoi(m[3]))] {
				out = append(out, m[0])
			}
		}
	}
	return out
}

func atoi(s string) int {
	n := 0
	fmt.Sscanf(s, "%d", &n)
	return n
}

// styleProblems is everything wrong with one styled page, as sentences. base is the same screen drawn with no style.
func styleProblems(st artStyle, doc, base string, tokens map[string]bool) []string {
	var p []string
	page := withoutFrameScript(doc)
	noURIs := regexp.MustCompile(`url\("data:image/svg\+xml,[^"]*"\)`).ReplaceAllString(page, `url(data)`)
	noURIs = regexp.MustCompile(`xmlns=["'][^"']*["']`).ReplaceAllString(noURIs, "")
	if m := networkRe.FindString(noURIs); m != "" {
		p = append(p, "reaches for the network or an image: "+m)
	}
	if strings.Count(doc, "<script") != 1 || strings.Contains(page, "<script") {
		p = append(p, "carries a script of its own")
	}
	if !strings.Contains(doc, `data-style="`+st.ID+`"`) || strings.Count(doc, styleOpen) != 1 {
		p = append(p, "does not name its style or carries the style block more than once")
	}
	defined := map[string]bool{}
	for _, m := range idRe.FindAllStringSubmatch(page, -1) {
		defined[m[1]] = true
	}
	for _, m := range urlRefRe.FindAllStringSubmatch(page, -1) {
		if !defined[m[1]] {
			p = append(p, "url(#"+m[1]+") points at no filter or gradient on the page")
		}
	}
	block := styleBlock(doc)
	for _, decl := range outsideReducedMotion(block) {
		p = append(p, "animates outside prefers-reduced-motion: no-preference: "+decl)
	}
	if !strings.Contains(block, "html{overflow-x:clip}") {
		p = append(p, "does not keep decoration from adding a scroll bar")
	}
	got := map[string]string{}
	for _, m := range tokenVarRe.FindAllStringSubmatch(block, -1) {
		got[m[1]] = m[2]
	}
	for _, pair := range [][3]string{
		{"ink on bg", "ink", "bg"}, {"ink on surface", "ink", "surface"}, {"muted on bg", "muted", "bg"}, {"muted on surface", "muted", "surface"},
		{"link on bg", "link", "bg"}, {"label on action", "on-action", "action"}, {"label on a1", "on-a1", "a1"}, {"label on a2", "on-a2", "a2"}, {"label on a3", "on-a3", "a3"},
	} {
		fg, bg := got[pair[1]], got[pair[2]]
		if fg == "" || bg == "" {
			p = append(p, "emits no "+pair[0])
		} else if c := rolecontext.Contrast(fg, bg); c < 4.5 {
			p = append(p, fmt.Sprintf("%s is %.2f:1 (%s on %s)", pair[0], c, fg, bg))
		}
	}
	own := block
	if i := strings.Index(block, styleKitEnd); i >= 0 {
		own = block[i:]
	}
	for _, lit := range colourLiteralsOutsideTokens(own, tokens) {
		p = append(p, "writes the colour "+lit+" outside its tokens")
	}
	if n, want := primaryButtons(doc), primaryButtons(base); n != want {
		p = append(p, fmt.Sprintf("has %d primary buttons where the house look has %d", n, want))
	}
	if m := regexp.MustCompile(`[\x{1F300}-\x{1FAFF}\x{2600}-\x{27BF}]`).FindString(mainOf(doc)); m != "" {
		p = append(p, "draws the emoji "+m)
	}
	for rule, evidence := range slopFindings(doc, base, block) {
		if _, ok := st.Allow[rule]; !ok {
			p = append(p, "shows the slop pattern "+string(rule)+": "+evidence)
		}
	}
	return p
}

// ---------- the slop lint ----------

var (
	eyebrowRe   = regexp.MustCompile(`(?s)<(?:p|span|div)[^>]*class="[^"]*\b(?:eyb|lbl|lp-tag|kicker|tag|cd-lbl)\b[^"]*"[^>]*>[^<]{1,48}</(?:p|span|div)>\s*<h[123][ >]`)
	headingRe   = regexp.MustCompile(`<h[123][ >]`)
	italicRe    = regexp.MustCompile(`(?s)<h[12][^>]*>[^<]*<(?:i|em)\b`)
	numberedRe  = regexp.MustCompile(`<h[12][^>]*>\s*0\d`)
	arrowRe     = regexp.MustCompile(`&rarr;|→|<svg[^>]*viewBox="0 0 (?:16|20|24) (?:10|16|20|24)"[^>]*><path d="M[^"]*(?:l|L)`)
	tiltRe      = regexp.MustCompile(`rotate\(\s*-?(?:[1-9]|0?\.\d)`)
	centredRe   = regexp.MustCompile(`(?s)(?:^|[},])\s*[^{}]*\bh[1-3]\b[^{}]*\{[^}]*text-align:\s*center`)
	glowRe      = regexp.MustCompile(`filter:\s*blur\(|box-shadow:\s*[^;}]*0 0 (?:[2-9]\d|\d{3})px`)
	capsCSSRe   = regexp.MustCompile(`(?s)\.(?:eyb|lbl|lp-tag|kicker|cd-lbl)\b[^{}]*\{[^}]*(?:text-transform:\s*uppercase[^}]*letter-spacing:\s*[.\d]|letter-spacing:\s*[.\d][^}]*text-transform:\s*uppercase)`)
	boxedRuleRe = regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`)
	containers  = []string{".pt", ".plan", ".product", ".tile", ".card", ".post", ".q", ".gcard", ".slot", ".cd-ch", ".lp-tile", ".lp-big", ".lp-links", ".lp-card", ".sp", ".row"}
)

// slopFindings is the Contra checklist (art-styles.md section 1) read off a styled page: which patterns it shows, with the evidence.
// It is a lint, not a proof: the patterns are counted in the emitted markup and in the style block, never judged by eye.
func slopFindings(doc, base, block string) map[slopRule]string {
	out := map[slopRule]string{}
	main := mainOf(doc)
	if n, total := len(eyebrowRe.FindAllString(main, -1)), len(headingRe.FindAllString(main, -1)); capsCSSRe.MatchString(block) && n >= 2 && n*2 >= total {
		out[slopEyebrow] = fmt.Sprintf("%d of %d headings sit under a tracked capital label", n, total)
	}
	if m := italicRe.FindString(main); m != "" || regexp.MustCompile(`h[12][^{}]*\{[^}]*font-style:\s*italic`).MatchString(block) {
		out[slopItalic] = "an italic word in a headline"
	}
	if m := glowRe.FindString(block); m != "" {
		out[slopGlow] = m
	}
	if n, was := len(arrowRe.FindAllString(main, -1)), len(arrowRe.FindAllString(mainOf(base), -1)); n > max(was, 1) {
		out[slopArrows] = fmt.Sprintf("%d arrows where the house look has %d", n, was)
	}
	if m := numberedRe.FindString(main); m != "" {
		out[slopNumbered] = "a section title that starts with a number"
	}
	if n := len(tiltRe.FindAllString(block, -1)) + len(tiltRe.FindAllString(main, -1)); n > 3 {
		out[slopTilt] = fmt.Sprintf("%d rotated rules or elements", n)
	}
	if m := centredRe.FindString(block); m != "" {
		out[slopCentred] = "a heading rule with text-align:center"
	}
	boxed := map[string]bool{}
	for _, m := range boxedRuleRe.FindAllStringSubmatch(block, -1) {
		body := m[2]
		fullBorder := regexp.MustCompile(`(?:^|;)\s*border:\s*(?:[1-9]|var\(--bd)`).MatchString(body)
		hardShadow := regexp.MustCompile(`box-shadow:\s*(?:var\(--st-hard|-?\d+px -?\d+px 0)`).MatchString(body)
		if !fullBorder && !hardShadow && !strings.Contains(body, "backdrop-filter") {
			continue
		}
		for _, c := range containers {
			if regexp.MustCompile(`(?:^|[\s,>+~)])` + regexp.QuoteMeta(c) + `(?:[\s,:.\[>+~{]|$)`).MatchString(m[1]) {
				boxed[c] = true
			}
		}
	}
	if len(boxed) > 4 {
		out[slopCards] = fmt.Sprintf("%d container types are boxed", len(boxed))
	}
	return out
}

func TestTheSlopLintCatchesEachPatternAndPassesAPlainPage(t *testing.T) {
	plain := `<main><h1>Slow bread</h1><p class="lede">x</p></main>`
	if got := slopFindings(`<body>`+plain+`<script`, `<body>`+plain+`<script`, `@st .btn{height:2.5rem}`); len(got) != 0 {
		t.Fatalf("a plain page shows slop: %v", got)
	}
	for rule, tc := range map[slopRule]struct{ main, css string }{
		slopEyebrow:  {`<p class="eyb">Baked daily</p><h2>One</h2><p class="eyb">Local</p><h2>Two</h2><p class="eyb">Warm</p><h2>Three</h2>`, `@st .eyb{text-transform:uppercase;letter-spacing:.2em}`},
		slopItalic:   {`<h1>Slow <em>bread</em></h1>`, ``},
		slopGlow:     {`<h1>x</h1>`, `@st .hero::before{filter:blur(80px)}`},
		slopArrows:   {`<a>One &rarr;</a><a>Two &rarr;</a>`, ``},
		slopNumbered: {`<h2>01 Our bread</h2>`, ``},
		slopTilt:     {`<h1>x</h1>`, `@st .a{transform:rotate(-2deg)}@st .b{transform:rotate(3deg)}@st .c{transform:rotate(2deg)}@st .d{transform:rotate(-3deg)}`},
		slopCentred:  {`<h1>x</h1>`, `@st h2{text-align:center}`},
		slopCards:    {`<h1>x</h1>`, `@st .pt,@st .plan,@st .product,@st .tile,@st .card{border:3px solid #000}`},
	} {
		got := slopFindings(`<body><main>`+tc.main+`</main><script`, `<body><main><h1>x</h1></main><script`, tc.css)
		if _, ok := got[rule]; !ok {
			t.Errorf("%s: not found in %v", rule, got)
		}
	}
}

func TestTheSafetyRulesCatchWhatTheyAreMeantToCatch(t *testing.T) {
	st := probeStyle("swiss")
	withStyles(t, st)
	spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "swiss")
	base := renderMockUI(withStyle(styleOnPage(spec), ""), "home", "desktop", designBrand, "n", mockNow)
	doc := renderMockUI(spec, "home", "desktop", designBrand, "n", mockNow)
	if got := styleProblems(st, doc, base, nil); len(got) != 0 {
		t.Fatalf("the probe style has problems: %v", got)
	}
	for name, tc := range map[string]struct{ from, to, want string }{
		"an import":               {"</style>", "@import url(x.css);</style>", "network"},
		"a remote image":          {"</main>", `<img src="https://x/y.png"></main>`, "network"},
		"a remote background":     {"</style>", `a{background:url(https://x/y.png)}</style>`, "network"},
		"a web font":              {"</style>", `@font-face{font-family:x;src:local(x)}</style>`, "network"},
		"a second script":         {"</main>", `<script>1</script></main>`, "script"},
		"a missing filter":        {"</style>", `a{filter:url(#st-nope)}</style>`, "points at no filter"},
		"an animation":            {styleClose, `@st .x{animation:spin 1s}` + styleClose, "animates outside"},
		"an unknown colour":       {styleClose, `@st .x{color:#12ab34}` + styleClose, "outside its tokens"},
		"a second primary":        {"</main>", `<button type="button" class="btn">Buy</button></main>`, "primary buttons"},
		"an emoji":                {"</main>", "<p>\U0001F35E</p></main>", "emoji"},
		"a missing overflow rule": {"html{overflow-x:clip}", "", "scroll bar"},
	} {
		if !strings.Contains(doc, tc.from) {
			t.Fatalf("%s: the page has no %q to break", name, tc.from)
		}
		broken := strings.Replace(doc, tc.from, tc.to, 1)
		found := false
		for _, p := range styleProblems(st, broken, base, nil) {
			found = found || strings.Contains(p, tc.want)
		}
		if !found {
			t.Errorf("%s: no problem names %q", name, tc.want)
		}
	}
	allowed := st
	allowed.Allow = map[slopRule]string{slopItalic: "the style sets one word in italic"}
	broken := strings.Replace(doc, `<h1 class="display">`, `<h1 class="display"><em>x</em>`, 1)
	if len(styleProblems(st, broken, base, nil)) == 0 || len(styleProblems(allowed, broken, base, nil)) != 0 {
		t.Error("an exemption does not lift exactly the rule it names")
	}
	if got := outsideReducedMotion(`@media(prefers-reduced-motion:no-preference){@st .a{animation:x 1s}@keyframes x{to{opacity:0}}}@st .b{animation:none}@st .c{animation-name:y}`); len(got) != 1 || got[0] != "animation-name:y" {
		t.Errorf("the reduced-motion scan: %v", got)
	}
}

// TestEveryStyleIsSafe holds every registered style to the rules the moment it registers: on every template, screen and device, on
// every sample palette its ground and template accept.
func TestEveryStyleIsSafe(t *testing.T) {
	for _, id := range registeredStyles() {
		st := styles[id]
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			for rule, why := range st.Allow {
				if !slicesContainsRule(rule) || strings.TrimSpace(why) == "" {
					t.Errorf("exemption %q needs a known rule and a reason", rule)
				}
			}
			for _, template := range styleTemplates {
				palettes := fittingPalettes(id, template)
				for _, name := range sortedNames(palettes) {
					spec := withStyle(styleSpecsIn(palettes[name])[template], id)
					if rolecontext.CheckMockStyle(spec) != nil {
						continue
					}
					tok := st.Tokens(safeTheme(spec.Theme))
					if err := tok.check(); err != nil {
						t.Errorf("%s/%s: tokens: %v", template, name, err)
					}
					tokenValues := map[string]bool{}
					for _, kv := range tokenVarRe.FindAllStringSubmatch(tok.vars()+"", -1) {
						tokenValues[kv[2]] = true
					}
					for _, s := range spec.Screens {
						for _, device := range []string{"desktop", "mobile"} {
							where := fmt.Sprintf("%s/%s/%s/%s", template, name, s.ID, device)
							doc := renderMockUI(spec, s.ID, device, designBrand, "n", mockNow)
							base := renderMockUI(withStyle(styleOnPage(spec), ""), s.ID, device, designBrand, "n", mockNow)
							for _, p := range styleProblems(st, doc, base, tokenValues) {
								t.Errorf("%s: %s", where, p)
							}
							if again := renderMockUI(spec, s.ID, device, designBrand, "n", mockNow); again != doc {
								t.Errorf("%s: the same spec renders different bytes", where)
							}
						}
					}
				}
			}
		})
	}
}

func slicesContainsRule(r slopRule) bool {
	for _, k := range slopRules {
		if k == r {
			return true
		}
	}
	return false
}

// TestEveryHeroIsOneH1WithOnePrimaryAction holds the opening a style draws to the page's two invariants, drawn directly.
func TestEveryHeroIsOneH1WithOnePrimaryAction(t *testing.T) {
	for _, id := range registeredStyles() {
		st := styles[id]
		for key, hero := range st.Heroes {
			template := map[string]string{"shop": rolecontext.TemplateEcommerce}[key]
			if template == "" {
				template = key
			}
			spec := withStyle(styleSpecs()[template], id)
			if rolecontext.CheckMockStyle(spec) != nil {
				continue
			}
			c := &mockCtx{spec: styleOnPage(spec), scr: spec.Screens[0], device: "desktop", now: mockNow, design: mockDesigns[2], style: &st}
			c.th = c.stylePage(safeTheme(spec.Theme))
			markup := hero(c)
			if n := strings.Count(markup, "<h1"); n != 1 {
				t.Errorf("%s/%s: %d h1 in the hero", id, key, n)
			}
			if n := strings.Count(markup, `class="btn`); n > 1 {
				t.Errorf("%s/%s: %d buttons in the hero", id, key, n)
			}
			if networkRe.MatchString(markup) || strings.Contains(markup, "<script") {
				t.Errorf("%s/%s: the hero reaches for the network or runs a script", id, key)
			}
			if arrows := len(arrowRe.FindAllString(markup, -1)); arrows > 1 {
				t.Errorf("%s/%s: %d arrows in the hero", id, key, arrows)
			}
		}
	}
}

func TestTheMockViewNamesTheStyleOnlyWhenThePageIsReallyDrawnInIt(t *testing.T) {
	withStyles(t, probeStyle("swiss"))
	view := func(style string, edit func(*rolecontext.MockUISpec)) *mockUIView {
		m := withStyle(styleSpecs()[rolecontext.TemplateLanding], style)
		if edit != nil {
			edit(&m)
		}
		return buildMockUIView(rolecontext.Conversation{Draft: &spec.Change{Title: "Bakehouse"}, MockUI: &m}, nil)
	}
	if v := view("swiss", nil); v.Style != "swiss" || v.StyleLabel != "Swiss" {
		t.Errorf("a styled mock reports %q (%q)", v.Style, v.StyleLabel)
	}
	for name, v := range map[string]*mockUIView{
		"no style":                     view("", nil),
		"a style nobody drew":          view("terminal", nil),
		"a style the page rejects":     view("swiss", func(m *rolecontext.MockUISpec) { m.Theme.Background = "#808080" }),
		"a dark style on a light page": view("aurora-glass", nil),
	} {
		if v.Style != "" || v.StyleLabel != "" {
			t.Errorf("%s: reports the style %q", name, v.Style)
		}
	}
	raw, _ := json.Marshal(view("", nil))
	if strings.Contains(string(raw), `"style`) {
		t.Errorf("a mock with no style writes one: %s", raw)
	}
}
