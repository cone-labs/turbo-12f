package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// btPalettes are light project palettes of every temperature (the style is drawn on a light ground only), with a yellow and a grey primary
// that cannot be the accent as they are.
func btPalettes() map[string]rolecontext.MockTheme {
	all := map[string]rolecontext.MockTheme{}
	for name, th := range landingThemes() {
		if rolecontext.MockGroundOf(th.Background) == rolecontext.GroundLight {
			all[name] = th
		}
	}
	all["project"] = styleTheme
	all["near-ink"] = sampleTheme("#ffffff", "#f4f4f4", "#767676", "#999999", "#aaaaaa", "#bbbbbb", "#cccccc")
	all["lemon"] = sampleTheme("#fffdf0", "#ffffff", "#2b2a0b", "#5c5a1d", "#facc15", "#eab308", "#a16207")
	all["unsaid"] = sampleTheme("#f2efe9", "#ffffff", "#141414", "#4a4640", "#c2410c", "#141414", "#c2410c")
	all["violet"] = sampleTheme("#f5f0ff", "#ffffff", "#2e1065", "#5b21b6", "#7c3aed", "#c026d3", "#0ea5e9")
	return all
}

// TestWriteBigTypeSamples draws every screen of every template the style may draw, in every light palette, for the browser audit.
func TestWriteBigTypeSamples(t *testing.T) {
	dir := os.Getenv("T12_BT_DIR")
	if dir == "" {
		t.Skip("T12_BT_DIR names the folder the big type pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	only := os.Getenv("T12_BT_PALETTE")
	for name, th := range btPalettes() {
		if only != "" && only != name {
			continue
		}
		for _, template := range styleTemplates {
			spec := withStyle(styleSpecsIn(th)[template], "big-type")
			if rolecontext.CheckMockStyle(spec) != nil {
				continue
			}
			for _, s := range spec.Screens {
				for _, device := range []string{"desktop", "tablet", "mobile"} {
					doc := renderMockUI(spec, s.ID, device, designBrand, "n", mockNow)
					file := name + "__" + template + "__" + s.ID + "__" + device + ".html"
					if err := os.WriteFile(filepath.Join(dir, file), []byte(doc), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}

// The accent is the project's primary pulled until it holds 4.5:1 on the sheet and the panel and carries a white label, so the accent
// word reads at any size and a yellow project still gets a word it can read; ink is near-black and the action is the black itself.
func TestBigTypeKeepsTheSheetTheInkAndTheAccentOnEveryPalette(t *testing.T) {
	for name, th := range btPalettes() {
		tok := btTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if rolecontext.MockGroundOf(tok.Bg) != rolecontext.GroundLight {
			t.Errorf("%s: the sheet %s is not light", name, tok.Bg)
		}
		if c := rolecontext.Contrast(tok.Ink, tok.Bg); c < 14 {
			t.Errorf("%s: ink on the sheet is %.1f:1", name, c)
		}
		for _, ground := range []string{tok.Bg, tok.Surface} {
			if c := rolecontext.Contrast(tok.A1, ground); c < 4.5 {
				t.Errorf("%s: the accent %s on %s is %.2f:1", name, tok.A1, ground, c)
			}
		}
		if c := rolecontext.Contrast(tok.OnA1, tok.A1); c < 4.5 {
			t.Errorf("%s: white on the accent %s is %.2f:1", name, tok.A1, c)
		}
	}
	// a primary that already holds is the accent as it is
	if got := btTokens(safeTheme(btPalettes()["unsaid"])).A1; got != "#c2410c" {
		t.Errorf("the accent of a primary that already reads is %s, want #c2410c", got)
	}
}

func TestBigTypeBreaksASentenceIntoHeavyAndLightLinesWithOneAccentWord(t *testing.T) {
	for headline, want := range map[string]string{
		"Fresh from the oven":            "Fresh from|the oven",
		"Slow bread for a long Saturday": "Slow bread|for a long|Saturday",
		"Frequency":                      "Frequency",
		"The long table":                 "The long|table",
		"":                               "",
	} {
		if got := strings.Join(btLines(headline), "|"); got != want {
			t.Errorf("%q breaks as %q, want %q", headline, got, want)
		}
		if headline == "" {
			continue
		}
		html := btStatement(headline, "display bt-h1")
		if n := strings.Count(html, "bt-ac"); n != 1 {
			t.Errorf("%q has %d accent words: %s", headline, n, html)
		}
		if n := strings.Count(html, "<h1"); n != 1 {
			t.Errorf("%q draws %d h1", headline, n)
		}
		lines := btLines(headline)
		if len(lines) > 1 && !strings.Contains(html, "bt-lt") {
			t.Errorf("%q has no light line: %s", headline, html)
		}
	}
	long := btStatement("one two three four five six seven eight nine ten eleven twelve thirteen", "display bt-h1")
	if !strings.Contains(long, "bt-long") {
		t.Error("a sentence of more than twelve words is not marked to fall back to 4rem")
	}
	if strings.Contains(btStatement("Fresh from the oven", "display bt-h1"), "bt-long") {
		t.Error("a short sentence is marked as long")
	}
}

// The accent word is the last word of the sentence, with the rest of its line unaccented.
func TestBigTypeAccentIsTheLastWordOfTheSentence(t *testing.T) {
	html := btStatement("Slow bread for a long Saturday", "display bt-h1")
	if !strings.Contains(html, `<span class="bt-ac">Saturday</span>`) {
		t.Errorf("the accent is not the last word: %s", html)
	}
	html = btStatement("Slow bread for a long Saturday night", "x")
	if !strings.Contains(html, `<span class="bt-ac">night</span>`) || !strings.Contains(html, "Saturday <span") {
		t.Errorf("the accent leaves the rest of its line: %s", html)
	}
}

// Every scope the style writes against is expanded, so no rule is left as an at-rule the browser throws away.
func TestBigTypeExpandsEveryScope(t *testing.T) {
	css := strings.ReplaceAll(btCSS(nil), "@st", "")
	if m := btScopeRe.FindString(css); m != "" {
		t.Errorf("an unexpanded scope %q is left in the style", m)
	}
}

// The style draws no picture: no <img>, no <svg> of its own in the first screen, and the template's plates are hidden by the style's CSS.
func TestBigTypeDrawsNoPictureInItsOwnMarkup(t *testing.T) {
	for _, template := range []string{rolecontext.TemplateLanding, rolecontext.TemplateEcommerce, rolecontext.TemplateCountdown, rolecontext.TemplateBlog, rolecontext.TemplatePortfolio} {
		spec := withStyle(styleSpecs()[template], "big-type")
		st := styles["big-type"]
		c := &mockCtx{spec: styleOnPage(spec), scr: spec.Screens[0], device: "desktop", now: mockNow, design: mockDesigns[2], style: &st}
		c.th = c.stylePage(safeTheme(spec.Theme))
		hero, _ := c.styleHero(heroKeyOf(template))
		if strings.Contains(hero, "<svg") || strings.Contains(hero, "<img") {
			t.Errorf("%s: the opening draws a picture: %s", template, hero)
		}
	}
}

// The countdown's own clock stays in the opening, so the page script still finds the target and the four unit hooks to tick.
func TestBigTypeCountdownHeroKeepsTheClockTheScriptTicks(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateCountdown], "big-type")
	doc := renderMockUI(spec, "home", "desktop", designBrand, "n", mockNow)
	if n := strings.Count(doc, `data-target="`); n != 1 {
		t.Errorf("%d clocks carry a target", n)
	}
	for _, u := range []string{"d", "h", "m", "s"} {
		if n := strings.Count(doc, `data-u="`+u+`"`); n != 1 {
			t.Errorf("unit %s is drawn %d times", u, n)
		}
	}
}
