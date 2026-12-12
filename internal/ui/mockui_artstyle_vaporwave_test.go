package ui

import (
	"os"
	"path/filepath"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// vaporwavePalettes are dark project palettes of every temperature the style meets: the dusk takes its hue from the background and the
// sun, the grid and the window chrome from the three colours, so each must still read as a dusk with a sun, a floor and a window.
func vaporwavePalettes() map[string]rolecontext.MockTheme {
	return map[string]rolecontext.MockTheme{
		"bakery":    sampleTheme("#17100d", "#241913", "#fbf1e6", "#d3bfae", "#f0a45a", "#e0715c", "#f5c86a"),
		"navy":      sampleTheme("#0b1220", "#131c2e", "#e6edf7", "#9fb0c8", "#38bdf8", "#a78bfa", "#fbbf24"),
		"neongrn":   sampleTheme("#050505", "#101010", "#f4f4f4", "#a3a3a3", "#22ff88", "#ff2bd6", "#ffe600"),
		"midnight":  sampleTheme("#1a1033", "#25194a", "#f5f0ff", "#b9a8e6", "#a855f7", "#f472b6", "#facc15"),
		"charcoal":  sampleTheme("#262626", "#303030", "#fafafa", "#bdbdbd", "#ff6a3d", "#ffd166", "#06d6a0"),
		"forest":    sampleTheme("#0c1a14", "#14281e", "#e8f5ec", "#9cbfa8", "#34d399", "#2dd4bf", "#fcd34d"),
		"ember":     sampleTheme("#1c0b0b", "#2a1212", "#fff1ee", "#e0b3ab", "#ef4444", "#f97316", "#fde047"),
		"mono":      sampleTheme("#0a0a0a", "#171717", "#fafafa", "#a3a3a3", "#e5e5e5", "#a3a3a3", "#737373"),
		"wine":      sampleTheme("#1d0a16", "#2c1223", "#fdeef7", "#d9a8c4", "#e11d74", "#9333ea", "#fb923c"),
		"pastelnt":  sampleTheme("#14121f", "#1f1c30", "#f3effc", "#bdb3d9", "#c4b5fd", "#f9a8d4", "#99f6e4"),
		"saturated": sampleTheme("#06060f", "#10101f", "#ffffff", "#c2c2e0", "#2f6bff", "#ff2f6b", "#ffd500"),
		"muted":     sampleTheme("#16191d", "#20242a", "#e9ecef", "#aeb6bf", "#7f9cb0", "#a89f91", "#9bb29a"),
	}
}

// TestWriteVaporwaveSamples draws every screen of every template the style draws, in every dark palette, for the browser audit.
func TestWriteVaporwaveSamples(t *testing.T) {
	dir := os.Getenv("T12_VAPORWAVE_DIR")
	if dir == "" {
		t.Skip("T12_VAPORWAVE_DIR names the folder the vaporwave pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, th := range vaporwavePalettes() {
		for _, template := range styleTemplates {
			spec := withStyle(styleSpecsIn(th)[template], "vaporwave")
			if rolecontext.CheckMockStyle(spec) != nil {
				continue
			}
			for _, s := range spec.Screens {
				for _, device := range []string{"desktop", "mobile"} {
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
