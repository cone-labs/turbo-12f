package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// fpPalettes are dark project palettes of every temperature the style meets (it is drawn on a dark ground only).
func fpPalettes() map[string]rolecontext.MockTheme {
	return map[string]rolecontext.MockTheme{
		"proof":    sampleTheme("#151318", "#211d27", "#fff9f2", "#c9c1cf", "#f7b6d9", "#0828f5", "#c8ff00"),
		"bakery":   sampleTheme("#17100d", "#241913", "#fbf1e6", "#d3bfae", "#f0a45a", "#e0715c", "#f5c86a"),
		"navy":     sampleTheme("#0b1220", "#131c2e", "#e6edf7", "#9fb0c8", "#38bdf8", "#a78bfa", "#fbbf24"),
		"neongrn":  sampleTheme("#050505", "#101010", "#f4f4f4", "#a3a3a3", "#22ff88", "#ff2bd6", "#ffe600"),
		"midnight": sampleTheme("#1a1033", "#25194a", "#f5f0ff", "#b9a8e6", "#a855f7", "#f472b6", "#facc15"),
		"charcoal": sampleTheme("#262626", "#303030", "#fafafa", "#bdbdbd", "#ff6a3d", "#ffd166", "#06d6a0"),
		"forest":   sampleTheme("#0c1a14", "#14281e", "#e8f5ec", "#9cbfa8", "#34d399", "#2dd4bf", "#fcd34d"),
		"mono":     sampleTheme("#0a0a0a", "#171717", "#fafafa", "#a3a3a3", "#e5e5e5", "#a3a3a3", "#737373"),
		"one-hue":  sampleTheme("#0b1a2b", "#12263d", "#eaf3ff", "#a6bfdc", "#3b82f6", "#60a5fa", "#93c5fd"),
		"dark-low": sampleTheme("#101010", "#181818", "#707070", "#505050", "#303030", "#404040", "#505050"),
		"ember":    sampleTheme("#1c0b0b", "#2a1212", "#fff1ee", "#e0b3ab", "#ef4444", "#f97316", "#fde047"),
	}
}

// TestWriteFestivalPosterSamples draws every screen of every template the style may draw, in every dark palette, for the browser audit
// (the generic sample writer uses a light palette, which this style refuses).
func TestWriteFestivalPosterSamples(t *testing.T) {
	dir := os.Getenv("T12_FP_DIR")
	if dir == "" {
		t.Skip("T12_FP_DIR names the folder the festival poster pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	only := os.Getenv("T12_FP_PALETTE")
	for name, th := range fpPalettes() {
		if only != "" && only != name {
			continue
		}
		for _, template := range styleTemplates {
			spec := withStyle(styleSpecsIn(th)[template], "festival-poster")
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

func TestFestivalPosterLinesSplitHeadlinesEvenly(t *testing.T) {
	for headline, want := range map[string]string{
		"Fresh from the oven":            "Fresh from|the oven",
		"Slow bread for a long Saturday": "Slow bread|for a long|Saturday",
		"Frequency":                      "Frequency",
		"Frequency Fest":                 "Frequency|Fest",
		"The long table":                 "The long|table",
		"":                               "",
		"one two three four five six seven eight nine ten": "one two three|four five six|seven eight|nine ten",
	} {
		if got := strings.Join(fpLines(headline), "|"); got != want {
			t.Errorf("%q breaks as %q, want %q", headline, got, want)
		}
	}
}

// A dark ground with cream ink and three hues the label reads on, on every dark palette, including the greys and the one-hue ones.
func TestFestivalPosterKeepsItsGroundItsInkAndThreeHues(t *testing.T) {
	for name, th := range fpPalettes() {
		tok := fpTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if rolecontext.MockGroundOf(tok.Bg) != rolecontext.GroundDark {
			t.Errorf("%s: the ground %s is not dark", name, tok.Bg)
		}
		for _, ground := range []string{tok.Bg, tok.Surface} {
			if c := rolecontext.Contrast(tok.Ink, ground); c < 12 {
				t.Errorf("%s: cream on %s is %.1f:1", name, ground, c)
			}
		}
		// a ticket is cream paper with the ground's own colour for ink
		if c := rolecontext.Contrast(tok.Extra["ink0"], tok.Extra["paper"]); c < 12 {
			t.Errorf("%s: ticket ink on paper is %.1f:1", name, c)
		}
		if c := rolecontext.Contrast(tok.Extra["paper2"], tok.Extra["paper"]); c < 4.5 {
			t.Errorf("%s: the ticket's quiet ink on paper is %.2f:1", name, c)
		}
		// the stub and the sticker are the hot and the cool fills with their labels
		for fill, label := range map[string]string{tok.A1: tok.OnA1, tok.A2: tok.OnA2, tok.A3: tok.OnA3} {
			if c := rolecontext.Contrast(label, fill); c < 4.5 {
				t.Errorf("%s: %s on %s is %.2f:1", name, label, fill, c)
			}
		}
		// hot and spark are also text (a link, a time, an outline): they hold 4.5:1 on the ground and on the panel
		for role, hex := range map[string]string{"hot": tok.A1, "spark": tok.A3} {
			for _, ground := range []string{tok.Bg, tok.Surface} {
				if c := rolecontext.Contrast(hex, ground); c < styleTextRatio {
					t.Errorf("%s: %s %s on %s is %.2f:1", name, role, hex, ground, c)
				}
			}
		}
		// the three fills are three colours
		hs := make([]float64, 3)
		for i, hex := range []string{tok.A1, tok.A2, tok.A3} {
			h, _, _ := hslOf(hex)
			hs[i] = h * 360
		}
		for i := range hs {
			for j := i + 1; j < len(hs); j++ {
				if gap := fpHueGap(hs[i], hs[j]); gap < 45 {
					t.Errorf("%s: fills %d and %d are %.0f degrees apart", name, i+1, j+1, gap)
				}
			}
		}
	}
}

// Every scope the style writes against is expanded, so no rule is left as an at-rule the browser throws away.
func TestFestivalPosterExpandsEveryScope(t *testing.T) {
	css := strings.ReplaceAll(fpCSS(nil), "@st", "")
	if m := fpScopeRe.FindString(css); m != "" {
		t.Errorf("an unexpanded scope %q is left in the style", m)
	}
}

// The countdown's own clock stays in the opening, so the page script still finds the target and the four unit hooks to tick.
func TestFestivalPosterCountdownHeroKeepsTheClockTheScriptTicks(t *testing.T) {
	spec := withStyle(styleSpecsIn(fpPalettes()["proof"])[rolecontext.TemplateCountdown], "festival-poster")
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
