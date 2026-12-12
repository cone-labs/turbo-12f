package ui

import (
	"math"
	"os"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// bpPalettes are project palettes of both grounds the style meets: dark themes draw the cobalt sheet, light ones the paper variant.
func bpPalettes() map[string]rolecontext.MockTheme {
	all := map[string]rolecontext.MockTheme{
		"proof":     sampleTheme("#0f39c1", "#0b2c9a", "#ffffff", "#cfdbff", "#ff7a3d", "#cfdbff", "#ffffff"),
		"bakery":    sampleTheme("#17100d", "#241913", "#fbf1e6", "#d3bfae", "#f0a45a", "#e0715c", "#f5c86a"),
		"neongrn":   sampleTheme("#050505", "#101010", "#f4f4f4", "#a3a3a3", "#22ff88", "#ff2bd6", "#ffe600"),
		"midnight":  sampleTheme("#1a1033", "#25194a", "#f5f0ff", "#b9a8e6", "#a855f7", "#f472b6", "#facc15"),
		"paper":     sampleTheme("#f4f1ea", "#ffffff", "#0f39c1", "#3b4d99", "#ff7a3d", "#0f39c1", "#ffffff"),
		"saturated": sampleTheme("#06060f", "#10101f", "#ffffff", "#c2c2e0", "#2f6bff", "#ff2f6b", "#ffd500"),
	}
	for name, th := range landingThemes() {
		all["landing-"+name] = th
	}
	return all
}

func TestWriteBlueprintSamples(t *testing.T) {
	tmWriteSamples(t, "blueprint", "T12_SGB_DIR", bpPalettes(), strings.Fields(os.Getenv("T12_SGB_PALETTES"))...)
}

func bpHue(hex string) float64 { h, _, _ := hslOf(hex); return h * 360 }

// TestBlueprintDrawsCobaltOnDarkAndPaperOnLightAndKeepsTheProjectsOrange: a dark theme gets a cobalt sheet with white ink, a light one warm
// paper with blue ink; a Primary that is not a blue is the one orange annotation, a blue Primary leaves the recipe's.
func TestBlueprintDrawsCobaltOnDarkAndPaperOnLightAndKeepsTheProjectsOrange(t *testing.T) {
	dark := bpTokens(bpPalettes()["bakery"])
	if dark.Ink != "#ffffff" || math.Abs(bpHue(dark.Bg)-224) > 6 {
		t.Errorf("a dark theme must draw white ink on cobalt, got ink %s on %s", dark.Ink, dark.Bg)
	}
	light := bpTokens(bpPalettes()["landing-sand"])
	if rolecontext.Contrast(light.Bg, "#ffffff") > 1.3 || rolecontext.Contrast(light.Ink, light.Bg) < 8 || math.Abs(bpHue(light.Ink)-224) > 8 {
		t.Errorf("a light theme must draw blue ink on paper, got ink %s on %s", light.Ink, light.Bg)
	}
	if got := bpHue(bpTokens(bpPalettes()["bakery"]).Action); math.Abs(got-bpHue("#f0a45a")) > 12 {
		t.Errorf("the annotation hue is %.0f, not the project's Primary", got)
	}
	if got := bpHue(bpTokens(bpPalettes()["saturated"]).Action); math.Abs(got-19) > 12 {
		t.Errorf("a blue Primary must leave the recipe's orange, got hue %.0f", got)
	}
	navy := sampleTheme("#0b1220", "#131c2e", "#e6edf7", "#9fb0c8", "#38bdf8", "#4361ee", "#fbbf24")
	if h := bpHue(bpTokens(navy).Bg); math.Abs(h-bpHue("#4361ee")) > 8 {
		t.Errorf("a project with a blue keeps its blue: sheet hue %.0f", h)
	}
}

// TestBlueprintTokensHoldTheirRatiosOnEveryPalette: the ink, the muted tone, the annotation as a stroke (3:1) and the inverted row.
func TestBlueprintTokensHoldTheirRatiosOnEveryPalette(t *testing.T) {
	all := bpPalettes()
	all["near-ink"] = sampleTheme("#ffffff", "#f4f4f4", "#767676", "#999999", "#aaaaaa", "#bbbbbb", "#cccccc")
	all["dark-low"] = sampleTheme("#101010", "#181818", "#707070", "#505050", "#303030", "#404040", "#505050")
	for name, th := range all {
		tok := bpTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if c := rolecontext.Contrast(tok.Action, tok.Bg); c < 3 {
			t.Errorf("%s: the annotation %s on the sheet is %.2f:1, under the 3:1 a stroke needs", name, tok.Action, c)
		}
		if c := rolecontext.Contrast(tok.Extra["on-hl"], tok.Extra["hl"]); c < 7 {
			t.Errorf("%s: the inverted row is %.2f:1", name, c)
		}
		if c := rolecontext.Contrast(tok.Ink, tok.Bg); c < 8 {
			t.Errorf("%s: ink on the sheet is %.2f:1, under the 8:1 the recipe keeps", name, c)
		}
	}
}

// TestBlueprintDrawingNamesItsDimensionsAndKeepsOneOrangeStroke: the hero's SVG is an image with a label that says what it shows, its
// notation is lettered, never numbered with invented measures, and exactly one group of strokes is the annotation colour.
func TestBlueprintDrawingNamesItsDimensionsAndKeepsOneOrangeStroke(t *testing.T) {
	for _, brand := range []string{"Marlowe Bakehouse", "Hu", "Northlight Studio"} {
		svg := bpDrawing(brandSeed(brand), "Technical drawing for "+brand)
		if !strings.Contains(svg, `role="img" aria-label="Technical drawing for `+brand+`"`) {
			t.Errorf("%s: the drawing is not an image with a label", brand)
		}
		if n := strings.Count(svg, `class="o"`); n != 1 {
			t.Errorf("%s: %d annotation elements, want one", brand, n)
		}
		for _, text := range []string{">A<", ">B<", ">C<"} {
			if !strings.Contains(svg, text) {
				t.Errorf("%s: the drawing lacks the callout %s", brand, text)
			}
		}
	}
}

// TestBlueprintSheetSaysOnlyTheProjectsWords: the drawing number is the project's capitals and the screen's place in its sheets; the
// caption is the eyebrow or the brand.
func TestBlueprintSheetSaysOnlyTheProjectsWords(t *testing.T) {
	spec := withStyle(styleSpecsIn(bpPalettes()["bakery"])[rolecontext.TemplateLanding], "blueprint")
	doc := renderMockUI(spec, spec.Screens[0].ID, "desktop", designBrand, "n", mockNow)
	for _, want := range []string{`Drawing MB-01 · Rev A`, `<span>Baked in Leith since 2014</span><span>Sheet 1 of 2</span>`} {
		if !strings.Contains(doc, want) {
			t.Errorf("the hero lacks %q", want)
		}
	}
	if bpInitials("northlight studio & co") != "NSC" || bpInitials("") != "DW" {
		t.Errorf("the initials are %q and %q", bpInitials("northlight studio & co"), bpInitials(""))
	}
}
