package ui

import (
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func clayCtx(spec rolecontext.MockUISpec) *mockCtx {
	st := styles["clay"]
	c := &mockCtx{spec: styleOnPage(spec), scr: spec.Screens[0], device: "desktop", now: mockNow, design: mockDesigns[2], style: &st}
	c.th = c.stylePage(safeTheme(spec.Theme))
	return c
}

func TestClayPastelsCarryTheInkAndTheActionStandsOffThePanel(t *testing.T) {
	palettes := landingThemes()
	palettes["project"] = styleTheme
	for name, th := range palettes {
		if readableOn(th.Background) == "#ffffff" {
			continue // a light style: the validator refuses a dark page
		}
		tok := clayTokens(safeTheme(th))
		for _, pastel := range []string{tok.A1, tok.A2, tok.A3} {
			for role, fg := range map[string]string{"ink": tok.Ink, "muted": tok.Muted} {
				if c := rolecontext.Contrast(fg, pastel); c < styleTextRatio {
					t.Errorf("%s: %s on the pastel %s is %.2f:1", name, role, pastel, c)
				}
			}
		}
		if c := rolecontext.Contrast(tok.Action, tok.Surface); c < 3 {
			t.Errorf("%s: the action %s is %.2f:1 on the panel, so the button does not stand off the page", name, tok.Action, c)
		}
		if c := rolecontext.Contrast(tok.OnAction, mix(tok.Action, "#ffffff", .12)); c < styleTextRatio {
			t.Errorf("%s: the button label is %.2f:1 under the pale top light of the button", name, c)
		}
		if rolecontext.Contrast(tok.Surface, "#ffffff") >= rolecontext.Contrast(tok.Bg, "#ffffff") {
			t.Errorf("%s: the panel (%s) is not lighter than the ground (%s)", name, tok.Surface, tok.Bg)
		}
	}
}

func TestAClayPaletteWithNoColourInItStillGetsThreeDifferentPastels(t *testing.T) {
	tok := clayTokens(safeTheme(landingThemes()["mono"]))
	seen := map[string]bool{tok.A1: true, tok.A2: true, tok.A3: true}
	if len(seen) != 3 {
		t.Errorf("a grey palette draws %v, want three different pastels", seen)
	}
	h := func(hex string) float64 { v, _, _ := hslOf(hex); return v }
	if d := h(tok.A1) - h(tok.A2); d > -.05 && d < .05 {
		t.Errorf("the first two pastels share a hue: %.2f and %.2f", h(tok.A1), h(tok.A2))
	}
}

func TestClayCardSaysOnlyWhatTheProjectSaidAndTheSceneFollowsTheBrand(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "clay")
	f := clayFactsOf(clayCtx(spec))
	if f.Big != "40" || f.Unit != "hours" || f.Cap != "Baked in Leith since 2014" {
		t.Errorf("the card says %q %q under %q, want the 40 hours of the first point under the eyebrow", f.Big, f.Unit, f.Cap)
	}
	spec.Screens[0].Items = []rolecontext.MockItem{{Title: "Local flour", Text: "Stone-milled in Fife"}}
	if f = clayFactsOf(clayCtx(spec)); f.Big != spec.Brand || f.Unit != "" {
		t.Errorf("with no number in the words the card says %q %q, want the brand", f.Big, f.Unit)
	}
	scenes := map[string]bool{}
	for _, brand := range []string{"Marlowe Bakehouse", "Harbour Hotel", "Corner Cafe", "Studio Lunches", "Ana Silva"} {
		spec.Brand = brand
		scenes[clayStage(clayCtx(spec), "")] = true
	}
	if len(scenes) < 2 {
		t.Error("five brands draw the same scene")
	}
	if strings.Contains(clayStage(clayCtx(spec), ""), "rotate(") {
		t.Error("the scene tilts a shape")
	}
}
