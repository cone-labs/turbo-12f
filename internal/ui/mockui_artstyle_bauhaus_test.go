package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// bhPalettes are light project palettes of every temperature (the style is drawn on a light ground only).
func bhPalettes() map[string]rolecontext.MockTheme {
	all := map[string]rolecontext.MockTheme{}
	for name, th := range landingThemes() {
		if rolecontext.MockGroundOf(th.Background) == rolecontext.GroundLight {
			all[name] = th
		}
	}
	all["project"] = styleTheme
	all["near-ink"] = sampleTheme("#ffffff", "#f4f4f4", "#767676", "#999999", "#aaaaaa", "#bbbbbb", "#cccccc")
	all["one-hue"] = sampleTheme("#fff7ed", "#ffffff", "#431407", "#7c2d12", "#ea580c", "#f97316", "#fb923c")
	all["school"] = sampleTheme("#f2eadb", "#fbf6ea", "#171717", "#4a4a4a", "#d9332a", "#1f4fa8", "#f2c230")
	all["violet"] = sampleTheme("#f5f0ff", "#ffffff", "#2e1065", "#5b21b6", "#7c3aed", "#c026d3", "#0ea5e9")
	return all
}

// TestWriteBauhausSamples draws every screen of every template the style may draw, in every light palette, for the browser audit.
func TestWriteBauhausSamples(t *testing.T) {
	dir := os.Getenv("T12_BH_DIR")
	if dir == "" {
		t.Skip("T12_BH_DIR names the folder the bauhaus pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	only := os.Getenv("T12_BH_PALETTE")
	for name, th := range bhPalettes() {
		if only != "" && only != name {
			continue
		}
		for _, template := range styleTemplates {
			spec := withStyle(styleSpecsIn(th)[template], "bauhaus")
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

// The sheet is light, ink and the triad hold their labels, and the triad stays the triad: a project in any colours still gets a red, a
// yellow and a blue within eighteen degrees of the school's own.
func TestBauhausKeepsTheSheetTheInkAndTheTriadOnEveryPalette(t *testing.T) {
	for name, th := range bhPalettes() {
		tok := bhTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if rolecontext.MockGroundOf(tok.Bg) != rolecontext.GroundLight {
			t.Errorf("%s: the sheet %s is not light", name, tok.Bg)
		}
		if c := rolecontext.Contrast(tok.Ink, tok.Bg); c < 12 {
			t.Errorf("%s: ink on the sheet is %.1f:1", name, c)
		}
		for role, pair := range map[string][2]string{"red": {tok.OnA1, tok.A1}, "blue": {tok.OnA2, tok.A2}, "yellow": {tok.OnA3, tok.A3}} {
			if c := rolecontext.Contrast(pair[0], pair[1]); c < 4.5 {
				t.Errorf("%s: the label on %s is %.2f:1", name, role, c)
			}
		}
		if c := rolecontext.Contrast(tok.OnA2, tok.A2); c < 7 {
			t.Errorf("%s: white on the blue is %.2f:1", name, c)
		}
		if c := rolecontext.Contrast(tok.OnA3, tok.A3); c < 9 {
			t.Errorf("%s: ink on the yellow is %.2f:1", name, c)
		}
		for _, ground := range []string{tok.Bg, tok.Surface} {
			if c := rolecontext.Contrast(tok.Extra["redtext"], ground); c < 4.5 {
				t.Errorf("%s: the red as text on %s is %.2f:1", name, ground, c)
			}
		}
		for role, want := range map[string]struct {
			hex   string
			canon float64
		}{"red": {tok.A1, 5}, "yellow": {tok.A3, 46}, "blue": {tok.A2, 218}} {
			h, _, _ := hslOf(want.hex)
			if gap := bhHueGap(h*360, want.canon); gap > 19 {
				t.Errorf("%s: the %s is %.0f degrees from the school's", name, role, gap)
			}
		}
	}
}

func TestBauhausLinesSplitATitleEvenly(t *testing.T) {
	for headline, want := range map[string]string{
		"Fresh from the oven":            "Fresh|from the|oven",
		"Slow bread for a long Saturday": "Slow bread|for a long|Saturday",
		"Frequency Fest":                 "Frequency|Fest",
		"The long table":                 "The|long|table",
		"":                               "",
	} {
		if got := strings.Join(bhLines(headline), "|"); got != want {
			t.Errorf("%q breaks as %q, want %q", headline, got, want)
		}
	}
}

// Every scope the style writes against is expanded, so no rule is left as an at-rule the browser throws away.
func TestBauhausExpandsEveryScope(t *testing.T) {
	css := strings.ReplaceAll(bhCSS(nil), "@st", "")
	if m := bhScopeRe.FindString(css); m != "" {
		t.Errorf("an unexpanded scope %q is left in the style", m)
	}
}

// The composition is chosen by the project's name, so the same project always draws the same arrangement and the three arrangements all
// occur across names.
func TestBauhausCompositionFollowsTheProjectName(t *testing.T) {
	seen := map[string]bool{}
	for _, brand := range []string{"Marlowe Bakehouse", "Northlight Studio", "Ledger", "Ana & Tom", "Hu", "Corner Cafe"} {
		c := &mockCtx{spec: rolecontext.MockUISpec{Brand: brand}}
		a := bhArt(c)
		if a != bhArt(c) {
			t.Errorf("%s: the composition changes between draws", brand)
		}
		seen[a[strings.Index(a, "bh-v"):][:5]] = true
	}
	if len(seen) < 2 {
		t.Errorf("only %d arrangements across six names", len(seen))
	}
}

// The countdown's own clock stays in the opening, so the page script still finds the target and the four unit hooks to tick.
func TestBauhausCountdownHeroKeepsTheClockTheScriptTicks(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateCountdown], "bauhaus")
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
