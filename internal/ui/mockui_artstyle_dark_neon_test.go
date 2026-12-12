package ui

import (
	"math"
	"os"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// nnPalettes are dark project palettes of every temperature the style meets, including the stress cases (a single neon, greys, a pale one).
func nnPalettes() map[string]rolecontext.MockTheme {
	return map[string]rolecontext.MockTheme{
		"proof":     sampleTheme("#070a18", "#0d1126", "#e8f3ff", "#9fb4d6", "#00e5ff", "#ff2bd6", "#ffe600"),
		"bakery":    sampleTheme("#17100d", "#241913", "#fbf1e6", "#d3bfae", "#f0a45a", "#e0715c", "#f5c86a"),
		"navy":      sampleTheme("#0b1220", "#131c2e", "#e6edf7", "#9fb0c8", "#38bdf8", "#a78bfa", "#fbbf24"),
		"neongrn":   sampleTheme("#050505", "#101010", "#f4f4f4", "#a3a3a3", "#22ff88", "#ff2bd6", "#ffe600"),
		"midnight":  sampleTheme("#1a1033", "#25194a", "#f5f0ff", "#b9a8e6", "#a855f7", "#f472b6", "#facc15"),
		"charcoal":  sampleTheme("#262626", "#303030", "#fafafa", "#bdbdbd", "#ff6a3d", "#ffd166", "#06d6a0"),
		"forest":    sampleTheme("#0c1a14", "#14281e", "#e8f5ec", "#9cbfa8", "#34d399", "#2dd4bf", "#fcd34d"),
		"ember":     sampleTheme("#1c0b0b", "#2a1212", "#fff1ee", "#e0b3ab", "#ef4444", "#f97316", "#fde047"),
		"mono":      sampleTheme("#0a0a0a", "#171717", "#fafafa", "#a3a3a3", "#e5e5e5", "#a3a3a3", "#737373"),
		"pastelnt":  sampleTheme("#14121f", "#1f1c30", "#f3effc", "#bdb3d9", "#c4b5fd", "#f9a8d4", "#99f6e4"),
		"saturated": sampleTheme("#06060f", "#10101f", "#ffffff", "#c2c2e0", "#2f6bff", "#ff2f6b", "#ffd500"),
	}
}

func TestWriteDarkNeonSamples(t *testing.T) {
	tmWriteSamples(t, "dark-neon", "T12_SGB_DIR", nnPalettes(), strings.Fields(os.Getenv("T12_SGB_PALETTES"))...)
}

func nnHueOf(hex string) float64 { h, _, _ := hslOf(hex); return h * 360 }

// TestDarkNeonTakesItsFirstNeonFromPrimaryAndKeepsTheSecondApart: the first neon is the project's Primary hue when saturated (else
// cyan), the second is at least 60 degrees from the first, and a project with no second colour still gets two distinct neons.
func TestDarkNeonTakesItsFirstNeonFromPrimaryAndKeepsTheSecondApart(t *testing.T) {
	for name, th := range nnPalettes() {
		tok := nnTokens(th)
		gap := math.Abs(nnHueOf(tok.Extra["n1"]) - nnHueOf(tok.Extra["n2"]))
		gap = math.Min(gap, 360-gap)
		if _, s, _ := hslOf(th.Primary); name != "mono" && s >= .35 && gap < 55 {
			t.Errorf("%s: the two neons are %.0f degrees apart", name, gap)
		}
	}
	if h := nnHueOf(nnTokens(nnPalettes()["mono"]).Extra["n1"]); math.Abs(h-186) > 6 {
		t.Errorf("a project with no colour must draw the recipe's cyan, got hue %.0f", h)
	}
	if h := nnHueOf(nnTokens(nnPalettes()["bakery"]).Extra["n1"]); math.Abs(h-nnHueOf("#f0a45a")) > 10 {
		t.Errorf("the first neon is hue %.0f, not the project's Primary", h)
	}
}

func TestDarkNeonTokensHoldTheirRatiosOnEveryPalette(t *testing.T) {
	all := nnPalettes()
	for name, th := range landingThemes() {
		all["landing-"+name] = th
	}
	all["near-ink"] = sampleTheme("#ffffff", "#f4f4f4", "#767676", "#999999", "#aaaaaa", "#bbbbbb", "#cccccc")
	for name, th := range all {
		tok := nnTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		for _, k := range []string{"n1", "n2"} {
			for _, ground := range []string{tok.Bg, tok.Surface} {
				if c := rolecontext.Contrast(tok.Extra[k], ground); c < 6 {
					t.Errorf("%s: %s %s on %s is %.2f:1", name, k, tok.Extra[k], ground, c)
				}
			}
		}
		if c := rolecontext.Contrast(tok.Ink, tok.Surface); c < 12 {
			t.Errorf("%s: ink on the panel is %.2f:1", name, c)
		}
	}
}

// TestDarkNeonPanelsDrawTheirEdgeWithoutAShadow: a clip-path cuts an element's own box-shadow and border at the corner, so no rule that
// clips may carry one; the edge is a background with an inset panel over it, and the glow sits on the group.
func TestDarkNeonPanelsDrawTheirEdgeWithoutAShadow(t *testing.T) {
	spec := withStyle(styleSpecsIn(nnPalettes()["proof"])[rolecontext.TemplateLanding], "dark-neon")
	block := styleBlock(renderMockUI(spec, spec.Screens[0].ID, "desktop", designBrand, "n", mockNow))
	n := 0
	for _, m := range regexp.MustCompile(`([^{}]+)\{([^{}]*clip-path:polygon[^{}]*)\}`).FindAllStringSubmatch(block, -1) {
		n++
		if regexp.MustCompile(`box-shadow:(?:[^;}]*[^n;}]|[^n;}])`).MatchString(m[2]) && !strings.Contains(m[2], "box-shadow:none") {
			t.Errorf("%s clips and carries a box-shadow: %s", strings.TrimSpace(m[1]), m[2])
		}
		if regexp.MustCompile(`(?:^|;)border:[1-9]`).MatchString(m[2]) {
			t.Errorf("%s clips and carries a border, which the diagonal corners would cut", strings.TrimSpace(m[1]))
		}
	}
	if n < 6 {
		t.Errorf("only %d clipped rules, the style draws its panels clipped", n)
	}
	if !strings.Contains(block, "filter:drop-shadow(") {
		t.Errorf("the group's glow is not a drop-shadow")
	}
}

// TestDarkNeonReadoutSaysOnlyTheProjectsWords: the chip above a headline is the screen's place among the project's screens and the
// eyebrow (else the brand), and the floor is hidden from a screen reader.
func TestDarkNeonReadoutSaysOnlyTheProjectsWords(t *testing.T) {
	spec := withStyle(styleSpecsIn(nnPalettes()["bakery"])[rolecontext.TemplateLanding], "dark-neon")
	doc := renderMockUI(spec, spec.Screens[0].ID, "desktop", designBrand, "n", mockNow)
	if !strings.Contains(doc, `<p class="nn-hud"><b>01/02</b><span>Baked in Leith since 2014</span></p>`) {
		t.Errorf("the readout is not the screen's place and eyebrow")
	}
	if !strings.Contains(doc, `<div class="nn-floor" aria-hidden="true"></div>`) {
		t.Errorf("the grid floor is in the accessibility tree")
	}
	spec.Screens[0].Eyebrow = ""
	doc = renderMockUI(spec, spec.Screens[0].ID, "desktop", designBrand, "n", mockNow)
	if !strings.Contains(doc, `<span>Marlowe Bakehouse</span></p>`) {
		t.Errorf("without an eyebrow the readout must say the brand")
	}
}
