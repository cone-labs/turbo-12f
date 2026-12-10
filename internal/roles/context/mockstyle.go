package rolecontext

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// An art style is a way to draw the mock's Project colours design: a technique (outlines and hard shadows, a serif masthead, frosted
// glass), not a palette. MockStyleTable is the one list of them: the schema enum, the Context creator's and the designer's prompts, the
// validator and the viewer's label all read it, and the renderer (internal/ui) registers one drawing for each id and takes its label,
// family, ground and tool flag from here. Absent style = the house look. Research and recipes: design/mock-references/art-styles.md.
const (
	GroundLight = "light"
	GroundDark  = "dark"
	GroundAny   = "any"
)

const (
	darkGroundMax   = 0.2
	lightGroundMin  = 0.6
	styleFamilyType = "type and grid"
	styleFamilyLoud = "graphic and loud"
	styleFamilyInk  = "tactile print"
	styleFamilyDim  = "dimensional"
	styleFamilyNost = "digital nostalgia"
	styleFamilyLuxe = "quiet and luxe"
)

type MockStyle struct {
	ID     string
	Label  string
	Family string
	Trait  string
	// Ground is the page the style is drawn on: light, dark or any (the style has both variants). The theme's background must agree.
	Ground string
	// Tools marks the styles that are safe on the product templates (dashboard, mobile-app); the others are refused there.
	Tools bool
}

var MockStyleTable = []MockStyle{
	{"swiss", "Swiss", styleFamilyType, "exposed 12-column grid, huge tight lowercase grotesk, one signal red, zero radius", GroundAny, true},
	{"editorial", "Editorial", styleFamilyType, "warm paper, big light serif with staggered lines, hairline catalogue, drop cap, pull quote", GroundLight, false},
	{"big-type", "Big type", styleFamilyType, "one sentence at billboard scale, no pictures, one accent word colour", GroundLight, false},
	{"festival-poster", "Festival poster", styleFamilyType, "uppercase heavy grotesk on near-black, two saturated colours, diagonal ticker, tilted tickets", GroundDark, false},
	{"neo-brutal", "Neo-brutalism", styleFamilyLoud, "3px black outlines, hard offset shadows, flat clashing fills, sticker star", GroundAny, true},
	{"memphis", "Memphis", styleFamilyLoud, "cream ground, terrazzo and squiggle patterns, ringed shapes, four loud hues", GroundLight, false},
	{"bauhaus", "Bauhaus", styleFamilyLoud, "circle, triangle, square, primary triad on cream, strict modules, no ornament", GroundLight, false},
	{"constructivism", "Constructivism", styleFamilyLoud, "diagonal beam, red and black, uppercase condensed, slanted bands", GroundLight, false},
	{"naive-cartoon", "Naive cartoon", styleFamilyLoud, "thick-inked cartoon scenery, plum ink on cream, lime and pink, hard 4px shadows", GroundLight, false},
	{"friendly-chunky", "Friendly chunky", styleFamilyLoud, "rounded display type, yellow and navy, tall radii, soft shadows, pill chips", GroundLight, false},
	{"riso", "Risograph", styleFamilyInk, "two or three spot inks overprinting, halftone dots, paper grain, misregistration", GroundLight, false},
	{"collage", "Collage", styleFamilyInk, "torn paper strips, tape, polaroids at angles, ransom-note label", GroundLight, false},
	{"paper-cut", "Paper cut", styleFamilyInk, "layered cut paper in warm hues, torn edges, soft offset shadows", GroundLight, false},
	{"hand-drawn", "Hand-drawn", styleFamilyInk, "wobbly underlines, marker highlights, dashed borders, a handwriting accent", GroundLight, false},
	{"botanical", "Botanical", styleFamilyInk, "cream paper, forest and terracotta, wobbly plants, blob shapes, serif", GroundLight, false},
	{"aurora-glass", "Aurora glass", styleFamilyDim, "night sky ribbons, saturated spheres, frosted dark glass panels", GroundDark, true},
	{"clay", "Clay", styleFamilyDim, "inflated soft-3D shapes, double inner shadows, pastel violet, rounded display", GroundLight, true},
	{"neumorphism", "Neumorphism", styleFamilyDim, "one base colour, paired light and dark shadows, pressed controls", GroundLight, true},
	{"bento", "Bento", styleFamilyDim, "rounded modular tiles of unequal size, each one fact", GroundAny, true},
	{"gradient-mesh", "Gradient mesh", styleFamilyDim, "light ground, soft multi-colour mesh behind a clean headline, thin rules", GroundLight, true},
	{"isometric", "Isometric", styleFamilyDim, "30-degree outlined blocks in two greens on cream; fits tool and B2B", GroundLight, true},
	{"terminal", "Terminal", styleFamilyNost, "phosphor green on black, mono everywhere, prompt lines, scanlines", GroundDark, true},
	{"y2k-chrome", "Y2K chrome", styleFamilyNost, "navy dither, liquid-chrome headline, aqua jelly buttons, aluminium panels", GroundDark, false},
	{"vaporwave", "Vaporwave", styleFamilyNost, "pink, teal and violet dusk, checker floor, columns and palms on a grid", GroundDark, false},
	{"pixel", "Pixel", styleFamilyNost, "chunky nearest-neighbour pixels, a bitmap-style display face, tight game palette", GroundDark, false},
	{"blueprint", "Blueprint", styleFamilyNost, "cobalt drawing sheet, white linework, dimension lines, title block, one orange note", GroundAny, true},
	{"dark-neon", "Dark neon", styleFamilyNost, "near-black, cyan and magenta glow, clipped corners, HUD readouts", GroundDark, true},
	{"art-deco", "Art deco", styleFamilyLuxe, "warm black and gold foil, sunburst, stepped corners, double borders, symmetry", GroundDark, false},
	{"wabi-sabi", "Wabi-sabi", styleFamilyLuxe, "washi paper, ink greys, a vertical line of type, huge margins, one season colour", GroundLight, false},
	{"scandi", "Scandinavian", styleFamilyLuxe, "light warm white, sage and oak neutrals, soft radii, calm product-first grids", GroundLight, false},
	{"dark-organic", "Dark organic", styleFamilyLuxe, "olive and charcoal, soft blob shapes, grain, one lime action", GroundDark, true},
	{"soft-illustration", "Soft illustration", styleFamilyLuxe, "cream and navy panels with warm line-art figures, light headline weight", GroundLight, false},
}

var MockStyles = func() []string {
	ids := make([]string, len(MockStyleTable))
	for i, s := range MockStyleTable {
		ids[i] = s.ID
	}
	return ids
}()

func MockStyleInfo(id string) (MockStyle, bool) {
	i := slices.IndexFunc(MockStyleTable, func(s MockStyle) bool { return s.ID == id })
	if i < 0 {
		return MockStyle{}, false
	}
	return MockStyleTable[i], true
}

// MockStyleLabel is the words the viewer shows for a style id; an id the table does not hold shows as itself.
func MockStyleLabel(id string) string {
	if s, ok := MockStyleInfo(id); ok {
		return s.Label
	}
	return id
}

// MockStyleList is the compact `id: trait` list the designer's prompt and the Context creator's prompt carry.
func MockStyleList() string {
	lines := make([]string, len(MockStyleTable))
	for i, s := range MockStyleTable {
		lines[i] = fmt.Sprintf("`%s` (%s)", s.ID, s.Trait)
	}
	return strings.Join(lines, "; ")
}

func mockToolStyles() []string {
	var ids []string
	for _, s := range MockStyleTable {
		if s.Tools {
			ids = append(ids, s.ID)
		}
	}
	return ids
}

func productTemplate(template string) bool {
	return template == TemplateDashboard || template == TemplateMobileApp
}

// MockGroundOf says how light the theme's page is: dark below 0.2 relative luminance, light above 0.6, otherwise a mid tone no style is drawn on.
func MockGroundOf(background string) string {
	switch l := luminance(background); {
	case l < darkGroundMax:
		return GroundDark
	case l > lightGroundMin:
		return GroundLight
	}
	return ""
}

// CheckMockStyle is the one rule for a style on a spec: the id exists, the template draws it, and the page background agrees with the
// style's ground. Both the validator and the renderer use it, so a spec saved before a rule changed still draws as the house look.
func CheckMockStyle(m MockUISpec) error {
	if m.Style == "" {
		return nil
	}
	st, ok := MockStyleInfo(m.Style)
	if !ok {
		return fmt.Errorf("mock_ui.style: %q is not one of %s; leave style out for the house look", m.Style, strings.Join(MockStyles, ", "))
	}
	if productTemplate(m.Template) && !st.Tools {
		return fmt.Errorf("mock_ui.style: %s is not drawn for the %s template; choose one of %s, or leave style out", st.ID, m.Template, strings.Join(mockToolStyles(), ", "))
	}
	ground := MockGroundOf(m.Theme.Background)
	switch {
	case !hexColorRe.MatchString(m.Theme.Background):
		return nil
	case ground == "":
		return fmt.Errorf("mock_ui.style: the theme background %s is a mid tone; with a style, make it clearly light or clearly dark", m.Theme.Background)
	case st.Ground != GroundAny && st.Ground != ground:
		return fmt.Errorf("mock_ui.style: %s is drawn on a %s page, but the theme background %s is %s; change the background or choose another style", st.ID, st.Ground, m.Theme.Background, ground)
	}
	return nil
}

type styleWord struct {
	re *regexp.Regexp
	id string
}

func styleWords(id string, patterns ...string) []styleWord {
	out := make([]styleWord, len(patterns))
	for i, p := range patterns {
		out[i] = styleWord{regexp.MustCompile(`(?i)\b(?:` + p + `)\b`), id}
	}
	return out
}

// styleWordTable is how a person names a style. Bare words that mean something else in a brief (grid, terminal, organic, chrome,
// glass, clay) name a style only in a phrase that says "look" or "style".
var styleWordTable = slices.Concat(
	styleWords("neo-brutal", `neo-?brutal\w*`, `brutalis[mt]`),
	styleWords("swiss", `swiss`, `helvetica`, `international typographic style`),
	styleWords("y2k-chrome", `y2k`, `2000s`, `liquid chrome`, `chrome (?:look|style|effect|text)`),
	styleWords("terminal", `hacker`, `terminal (?:look|style|ui|vibe|aesthetic|theme|feel)`, `cli (?:look|style|vibe|aesthetic)`, `(?:like|as) a terminal`, `crt`),
	styleWords("aurora-glass", `glassmorphi\w*`, `frosted`, `aurora`, `glass (?:look|style|effect|panels|cards)`),
	styleWords("pixel", `8-?bit`, `16-?bit`, `pixel(?:ated)? (?:art|look|style)`, `arcade (?:look|style|vibe)`),
	styleWords("memphis", `memphis`, `squiggles?`, `80s`),
	styleWords("art-deco", `art[- ]?deco`, `gatsby`, `1920s`),
	styleWords("blueprint", `blueprints?`, `technical drawings?`),
	styleWords("riso", `riso(?:graph)?`, `zines?`),
	styleWords("collage", `collage`, `scrapbook`),
	styleWords("paper-cut", `paper[- ]?cut`, `paper craft`),
	styleWords("hand-drawn", `hand[- ]?drawn`, `doodles?`),
	styleWords("botanical", `botanical`, `earthy`, `organic (?:look|style|feel)`),
	styleWords("clay", `claymorphism`, `soft 3d`, `clay (?:look|style)`),
	styleWords("bento", `bento`),
	styleWords("dark-neon", `neon`, `cyberpunk`),
	styleWords("vaporwave", `vaporwave`),
	styleWords("wabi-sabi", `wabi[- ]?sabi`, `zen`, `japanese (?:look|style|minimal\w*)`),
	styleWords("scandi", `scandi\w*`, `nordic`),
	styleWords("editorial", `editorial`, `magazine (?:look|style|feel)`),
	styleWords("festival-poster", `festival poster`),
	styleWords("bauhaus", `bauhaus`),
	styleWords("isometric", `isometric`),
	styleWords("big-type", `big typography`, `big type`),
	styleWords("constructivism", `constructivis[mt]`),
	styleWords("neumorphism", `neumorphi\w*`),
	styleWords("gradient-mesh", `gradient mesh`),
	styleWords("naive-cartoon", `naive cartoon`),
	styleWords("friendly-chunky", `friendly chunky`),
	styleWords("soft-illustration", `soft illustration`),
	styleWords("dark-organic", `dark organic`),
)

// MockStyleNamed returns the style a person's words name: the one whose word comes first in the text, or "" when they name none.
func MockStyleNamed(text string) string {
	best, at := "", len(text)+1
	for _, w := range styleWordTable {
		if loc := w.re.FindStringIndex(text); loc != nil && loc[0] < at {
			best, at = w.id, loc[0]
		}
	}
	return best
}
