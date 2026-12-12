package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// cvPalettes are light project palettes of every temperature (the style is drawn on a light ground only), with the corner cases of a
// red-less project: greys, a green, a blue and a yellow primary.
func cvPalettes() map[string]rolecontext.MockTheme {
	all := map[string]rolecontext.MockTheme{}
	for name, th := range landingThemes() {
		if rolecontext.MockGroundOf(th.Background) == rolecontext.GroundLight {
			all[name] = th
		}
	}
	all["project"] = styleTheme
	all["near-ink"] = sampleTheme("#ffffff", "#f4f4f4", "#767676", "#999999", "#aaaaaa", "#bbbbbb", "#cccccc")
	all["school"] = sampleTheme("#f0ece4", "#fbf8f2", "#111111", "#444444", "#d4261c", "#111111", "#d4261c")
	all["lemon"] = sampleTheme("#fffdf0", "#ffffff", "#2b2a0b", "#5c5a1d", "#facc15", "#eab308", "#a16207")
	all["cobalt"] = sampleTheme("#f1f5ff", "#ffffff", "#0b1b4d", "#3a4a86", "#1d4ed8", "#2563eb", "#0ea5e9")
	return all
}

// TestWriteConstructivismSamples draws every screen of every template the style may draw, in every light palette, for the browser audit.
func TestWriteConstructivismSamples(t *testing.T) {
	dir := os.Getenv("T12_CV_DIR")
	if dir == "" {
		t.Skip("T12_CV_DIR names the folder the constructivism pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	only := os.Getenv("T12_CV_PALETTE")
	for name, th := range cvPalettes() {
		if only != "" && only != name {
			continue
		}
		for _, template := range styleTemplates {
			spec := withStyle(styleSpecsIn(th)[template], "constructivism")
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

// One sheet, one black and one red, on every palette: the red carries white as a label (4.6:1) and the black as display type (3.2:1),
// the black holds 14:1 on the sheet, and the red as small text holds 4.5:1 on the sheet and the panel.
func TestConstructivismKeepsTheSheetTheBlackAndTheRedOnEveryPalette(t *testing.T) {
	for name, th := range cvPalettes() {
		tok := cvTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if rolecontext.MockGroundOf(tok.Bg) != rolecontext.GroundLight {
			t.Errorf("%s: the sheet %s is not light", name, tok.Bg)
		}
		if c := rolecontext.Contrast(tok.Ink, tok.Bg); c < 14 {
			t.Errorf("%s: black on the sheet is %.1f:1", name, c)
		}
		if c := rolecontext.Contrast("#ffffff", tok.A1); c < 4.6 {
			t.Errorf("%s: white on the red %s is %.2f:1", name, tok.A1, c)
		}
		if c := rolecontext.Contrast(tok.Ink, tok.A1); c < 3.2 {
			t.Errorf("%s: the title's black on the red %s is %.2f:1", name, tok.A1, c)
		}
		if c := rolecontext.Contrast(tok.OnAction, tok.Action); c < 14 {
			t.Errorf("%s: the cream label on the black action is %.1f:1", name, c)
		}
		if h, s, _ := hslOf(tok.A1); s < .5 {
			t.Errorf("%s: the red %s is washed out (saturation %.2f, hue %.0f)", name, tok.A1, s, h*360)
		}
	}
}

// A project with a hue lends it to the red; a project with none (greys) gets the poster's own red.
func TestConstructivismRedTakesTheProjectsHueOrTheSchoolsOwn(t *testing.T) {
	hueOf := func(th rolecontext.MockTheme) float64 {
		h, _, _ := hslOf(cvTokens(safeTheme(th)).A1)
		return h * 360
	}
	if got := hueOf(cvPalettes()["cobalt"]); got < 200 || got > 235 {
		t.Errorf("a blue project draws a red of hue %.0f", got)
	}
	if got := hueOf(cvPalettes()["near-ink"]); got > 15 && got < 345 {
		t.Errorf("a grey project draws a red of hue %.0f, not the poster's own", got)
	}
}

func TestConstructivismReversesOneLineOfTheTitleAndNeverTheOnlyLine(t *testing.T) {
	for headline, want := range map[string]int{
		"Frequency":                      0,
		"Frequency Fest":                 1,
		"The long table":                 1,
		"Slow bread for a long Saturday": 1,
	} {
		html := cvTitle(headline)
		if n := strings.Count(html, "cv-rv"); n != want {
			t.Errorf("%q reverses %d lines, want %d: %s", headline, n, want, html)
		}
		if n := strings.Count(html, "<h1"); n != 1 {
			t.Errorf("%q draws %d h1", headline, n)
		}
	}
}

// Every scope the style writes against is expanded, so no rule is left as an at-rule the browser throws away.
func TestConstructivismExpandsEveryScope(t *testing.T) {
	css := strings.ReplaceAll(cvCSS(nil), "@st", "")
	if m := cvScopeRe.FindString(css); m != "" {
		t.Errorf("an unexpanded scope %q is left in the style", m)
	}
}

// The ticker says the screen's own words and falls back to the brand.
func TestConstructivismTickerSaysTheScreensWords(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "constructivism")
	doc := renderMockUI(spec, "home", "desktop", designBrand, "n", mockNow)
	for _, it := range spec.Screens[0].Items {
		if !strings.Contains(doc, "<span>"+esc(it.Title)+"</span><i></i>") {
			t.Errorf("the ticker lacks %q", it.Title)
		}
	}
	empty := spec
	empty.Screens = []rolecontext.MockScreen{{ID: "home", Name: "Home", Headline: "Slow bread", Cta: "Order"}}
	doc = renderMockUI(empty, "home", "desktop", designBrand, "n", mockNow)
	if !strings.Contains(doc, "<span>"+esc(spec.Brand)+"</span><i></i>") {
		t.Error("a screen with no items does not fall back to the brand")
	}
}

// The countdown's own clock stays in the opening, so the page script still finds the target and the four unit hooks to tick.
func TestConstructivismCountdownHeroKeepsTheClockTheScriptTicks(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateCountdown], "constructivism")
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
