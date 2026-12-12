package ui

import (
	"math"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func gmCtx(spec rolecontext.MockUISpec) *mockCtx {
	st := styles["gradient-mesh"]
	c := &mockCtx{spec: styleOnPage(spec), scr: spec.Screens[0], device: "desktop", now: mockNow, design: mockDesigns[2], style: &st}
	c.th = c.stylePage(safeTheme(spec.Theme))
	return c
}

func TestTheMeshIsSeveralColoursAndEveryToneCarriesTheInk(t *testing.T) {
	palettes := landingThemes()
	palettes["project"] = styleTheme
	for name, th := range palettes {
		if readableOn(th.Background) == "#ffffff" {
			continue // a light style: the validator refuses a dark page
		}
		tok := gmTokens(safeTheme(th))
		tones := []string{tok.Extra["m1"], tok.Extra["m2"], tok.Extra["m3"], tok.Extra["m4"]}
		for _, tone := range tones {
			for role, fg := range map[string]string{"ink": tok.Ink, "muted": tok.Muted, "link": tok.Link} {
				if c := rolecontext.Contrast(fg, tone); c < styleTextRatio {
					t.Errorf("%s: %s on the mesh tone %s is %.2f:1", name, role, tone, c)
				}
			}
		}
		var hues []float64
		for _, tone := range tones {
			h, _, _ := hslOf(tone)
			hues = append(hues, h)
		}
		for i := range hues {
			for j := i + 1; j < len(hues); j++ {
				if d := math.Abs(math.Mod(hues[i]-hues[j]+1.5, 1) - .5); d < .05 {
					t.Errorf("%s: mesh tones %d and %d share a hue (%s, %s)", name, i+1, j+1, tones[i], tones[j])
				}
			}
		}
	}
}

func TestTheFloatingCardSaysOnlyWhatTheProjectSaid(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "gradient-mesh")
	f := gmFactsOf(gmCtx(spec))
	if f.Big != "40" || f.Unit != "hours" || f.Cap != "Baked in Leith since 2014" || len(f.Rows) != 3 || f.Rows[0] != "Two-day ferment" {
		t.Errorf("the card says %+v, want the 40 hours of the first point under the eyebrow and the first three titles", f)
	}
	spec.Screens[0].Items = nil
	f = gmFactsOf(gmCtx(spec))
	if f.Big != spec.Brand || len(f.Rows) != 0 {
		t.Errorf("with no items the card says %+v, want the brand alone", f)
	}
	if hero := gmLandingHero(gmCtx(spec)); strings.Count(hero, `class="gm-rows"`) != 0 {
		t.Error("an empty row list is drawn")
	}
}
