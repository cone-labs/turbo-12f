package ui

import (
	"math"
	"os"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// dcPalettes are dark project palettes of every temperature the style meets: golds, a green, a blue, a violet, neon and greys.
func dcPalettes() map[string]rolecontext.MockTheme {
	return map[string]rolecontext.MockTheme{
		"proof":     sampleTheme("#0e0c0a", "#16120d", "#f1e6c8", "#bfae82", "#c9a24a", "#ecd58f", "#6b5628"),
		"bakery":    sampleTheme("#17100d", "#241913", "#fbf1e6", "#d3bfae", "#f0a45a", "#e0715c", "#f5c86a"),
		"navy":      sampleTheme("#0b1220", "#131c2e", "#e6edf7", "#9fb0c8", "#38bdf8", "#a78bfa", "#fbbf24"),
		"neongrn":   sampleTheme("#050505", "#101010", "#f4f4f4", "#a3a3a3", "#22ff88", "#ff2bd6", "#ffe600"),
		"midnight":  sampleTheme("#1a1033", "#25194a", "#f5f0ff", "#b9a8e6", "#a855f7", "#f472b6", "#facc15"),
		"charcoal":  sampleTheme("#262626", "#303030", "#fafafa", "#bdbdbd", "#ff6a3d", "#ffd166", "#06d6a0"),
		"forest":    sampleTheme("#0c1a14", "#14281e", "#e8f5ec", "#9cbfa8", "#34d399", "#2dd4bf", "#fcd34d"),
		"ember":     sampleTheme("#1c0b0b", "#2a1212", "#fff1ee", "#e0b3ab", "#ef4444", "#f97316", "#fde047"),
		"mono":      sampleTheme("#0a0a0a", "#171717", "#fafafa", "#a3a3a3", "#e5e5e5", "#a3a3a3", "#737373"),
		"saturated": sampleTheme("#06060f", "#10101f", "#ffffff", "#c2c2e0", "#2f6bff", "#ff2f6b", "#ffd500"),
	}
}

func TestWriteArtDecoSamples(t *testing.T) {
	tmWriteSamples(t, "art-deco", "T12_SGB_DIR", dcPalettes(), strings.Fields(os.Getenv("T12_SGB_PALETTES"))...)
}

// TestArtDecoTakesItsGoldHueFromTheProject: a project with a gold keeps its own hue within the foil's range, the others get the recipe's
// 41 degrees, and the foil, the gold and the ink hold their ratios on every palette, light ones included.
func TestArtDecoTakesItsGoldHueFromTheProject(t *testing.T) {
	hue := func(hex string) float64 { h, _, _ := hslOf(hex); return h * 360 }
	if h := hue(dcTokens(dcPalettes()["proof"]).Extra["gold"]); math.Abs(h-41) > 6 {
		t.Errorf("the recipe's gold drifted to hue %.0f", h)
	}
	if h := hue(dcTokens(dcPalettes()["navy"]).Extra["gold"]); math.Abs(h-41) > 6 {
		t.Errorf("a blue project must still draw gold, got hue %.0f", h)
	}
	amber := sampleTheme("#17100d", "#241913", "#fbf1e6", "#d3bfae", "#e0a030", "#e0715c", "#5ac8fa")
	if h := hue(dcTokens(amber).Extra["gold"]); math.Abs(h-hue("#e0a030")) > 8 {
		t.Errorf("a project with an amber Primary must keep its own gold hue, got %.0f", h)
	}
}

func TestArtDecoTokensHoldTheirRatiosOnEveryPalette(t *testing.T) {
	all := dcPalettes()
	for name, th := range landingThemes() {
		all["landing-"+name] = th
	}
	all["near-ink"] = sampleTheme("#ffffff", "#f4f4f4", "#767676", "#999999", "#aaaaaa", "#bbbbbb", "#cccccc")
	for name, th := range all {
		tok := dcTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		for _, k := range []string{"gold", "gold2", "f1", "f2", "f3", "f4", "f5"} {
			for _, ground := range []string{tok.Bg, tok.Surface} {
				if c := rolecontext.Contrast(tok.Extra[k], ground); c < 4.5 {
					t.Errorf("%s: %s %s on %s is %.2f:1", name, k, tok.Extra[k], ground, c)
				}
			}
		}
		if c := rolecontext.Contrast(tok.Muted, tok.Surface); c < 7 {
			t.Errorf("%s: muted on the panel is %.2f:1, under the 7:1 the style keeps for body-size text", name, c)
		}
	}
}

// TestArtDecoKeepsItsOrnamentToTheAxisAndItsFoilToTheH1: every hero is symmetrical (a fan, a rule), the foil is on h1 only, and the
// ornament is hidden from a screen reader.
func TestArtDecoKeepsItsOrnamentToTheAxisAndItsFoilToTheH1(t *testing.T) {
	spec := withStyle(styleSpecsIn(dcPalettes()["bakery"])[rolecontext.TemplateLanding], "art-deco")
	doc := renderMockUI(spec, spec.Screens[0].ID, "desktop", designBrand, "n", mockNow)
	if !strings.Contains(doc, `class="dc-fan"`) || !strings.Contains(doc, `<div class="dc-rule" aria-hidden="true">`) || !strings.Contains(doc, `aria-hidden="true"><path`) {
		t.Errorf("the hero lacks its fan or its rule, or leaves the ornament in the accessibility tree")
	}
	block := styleBlock(doc)
	if n := strings.Count(block, "background-clip:text"); n != 2 { // the prefixed and the standard declaration of the one h1 rule
		t.Errorf("the foil is clipped to text in %d declarations, want the h1 rule's two", n)
	}
	if regexp.MustCompile(`(?:h2|h3|\.lede|\.btn)[^{}]*\{[^}]*background-clip:text`).MatchString(block) {
		t.Errorf("the foil is on something other than the h1")
	}
	for _, radius := range regexp.MustCompile(`border-radius:([^;}!]+)`).FindAllStringSubmatch(block, -1) {
		if r := strings.TrimSpace(radius[1]); r != "0" && r != "999px 999px 0 0" {
			t.Errorf("a radius of %q: only the arch is round", r)
		}
	}
}
