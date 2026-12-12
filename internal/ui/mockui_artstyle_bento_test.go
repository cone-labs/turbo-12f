package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func bentoCtx(spec rolecontext.MockUISpec) *mockCtx {
	st := styles["bento"]
	c := &mockCtx{spec: styleOnPage(spec), scr: spec.Screens[0], device: "desktop", now: mockNow, design: mockDesigns[2], style: &st}
	c.th = c.stylePage(safeTheme(spec.Theme))
	return c
}

func TestBentoTilesSayOnlyWhatTheProjectSaid(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "bento")
	f := bentoFactsOf(bentoCtx(spec))
	if f.Big != "40" || f.Unit != "hours" || f.Cap != "Baked in Leith since 2014" {
		t.Errorf("the number tile says %q %q under %q, want the 40 hours of the first point under the eyebrow", f.Big, f.Unit, f.Cap)
	}
	if f.Cap2 == "Two-day ferment" || f.Cap2 == "Local flour" {
		t.Errorf("a small tile repeats the point drawn right below it: %q", f.Cap2)
	}

	spec.Screens[0].Items = []rolecontext.MockItem{{Title: "Local flour", Text: "Stone-milled in Fife"}, {Title: "Warm counter", Text: "Collect between eight and eleven"}}
	spec.Screens[0].Eyebrow = ""
	f = bentoFactsOf(bentoCtx(spec))
	if f.Big != spec.Brand || f.Unit != "" {
		t.Errorf("with no number in the words the tile says %q %q, want the brand %q", f.Big, f.Unit, spec.Brand)
	}
	said := spec.Brand + " " + spec.Screens[0].Headline + " " + spec.Screens[0].Tagline + " " + spec.Screens[0].Cta
	for _, it := range spec.Screens[0].Items {
		said += " " + it.Title + " " + it.Text + " " + it.Meta
	}
	for _, got := range []string{f.Big, f.Unit, f.Cap, f.Cap2, f.Cap3} {
		if got != "" && !strings.Contains(said, got) {
			t.Errorf("a tile says %q, which is nowhere in the project's words", got)
		}
	}
}

func TestBentoTilesAreLighterThanTheGroundOnBothGroundsAndTheTextHoldsOnEveryTint(t *testing.T) {
	for name, th := range map[string]rolecontext.MockTheme{
		"light": styleTheme, "dark": landingThemes()["midnight"], "neon": landingThemes()["neongrn"], "mono": landingThemes()["mono"],
	} {
		tok := bentoTokens(safeTheme(th))
		if rolecontext.Contrast(tok.Surface, "#ffffff") >= rolecontext.Contrast(tok.Bg, "#ffffff") {
			t.Errorf("%s: the tile is not lighter than the ground (bg %s, tile %s)", name, tok.Bg, tok.Surface)
		}
		for _, tint := range []string{tok.Extra["tint-a"], tok.Extra["tint-b"]} {
			for role, fg := range map[string]string{"ink": tok.Ink, "muted": tok.Muted} {
				if c := rolecontext.Contrast(fg, tint); c < styleTextRatio {
					t.Errorf("%s: %s on the tint %s is %.2f:1", name, role, tint, c)
				}
			}
		}
		if c := rolecontext.Contrast(tok.Extra["on-action-soft"], tok.Action); c < styleTextRatio {
			t.Errorf("%s: the caption on the filled tile is %.2f:1", name, c)
		}
		for _, shape := range []string{tok.A1, tok.A2, tok.A3} {
			if c := rolecontext.Contrast(shape, tok.Surface); c < 3 {
				t.Errorf("%s: a chart stroke %s is %.2f:1 on the tile", name, shape, c)
			}
		}
	}
}

// TestWriteGroupFSamples writes the group's styles on every palette they accept, plus a techy dashboard (the pro shell), for the browser
// audit: T12_MOCK_PALETTES_DIR is the folder, T12_MOCK_STYLE a comma list of ids.
func TestWriteGroupFSamples(t *testing.T) {
	dir := os.Getenv("T12_MOCK_PALETTES_DIR")
	if dir == "" {
		t.Skip("T12_MOCK_PALETTES_DIR names the folder the palette samples are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, id := range strings.Split(os.Getenv("T12_MOCK_STYLE"), ",") {
		for _, template := range styleTemplates {
			for name, th := range fittingPalettes(id, template) {
				spec := withStyle(styleSpecsIn(th)[template], id)
				if rolecontext.CheckMockStyle(spec) != nil {
					continue
				}
				if template == rolecontext.TemplateDashboard {
					pro := spec
					pro.Mood = "techy"
					for _, s := range pro.Screens {
						for _, device := range []string{"desktop", "mobile"} {
							write := fmt.Sprintf("%s__%s__%s__pro-%s__%s.html", id, name, template, s.ID, device)
							doc := renderMockUI(pro, s.ID, device, designBrand, "n", mockNow)
							if err := os.WriteFile(filepath.Join(dir, write), []byte(doc), 0o644); err != nil {
								t.Fatal(err)
							}
						}
					}
				}
				for _, s := range spec.Screens {
					for _, device := range []string{"desktop", "mobile"} {
						doc := renderMockUI(spec, s.ID, device, designBrand, "n", mockNow)
						file := fmt.Sprintf("%s__%s__%s__%s__%s.html", id, name, template, s.ID, device)
						if err := os.WriteFile(filepath.Join(dir, file), []byte(doc), 0o644); err != nil {
							t.Fatal(err)
						}
					}
				}
			}
		}
	}
}
