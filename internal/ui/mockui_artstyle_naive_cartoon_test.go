package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func ncPalettes() map[string]rolecontext.MockTheme {
	palettes := landingThemes()
	palettes["project"] = styleTheme
	palettes["greys"] = sampleTheme("#ffffff", "#f4f4f4", "#767676", "#999999", "#aaaaaa", "#bbbbbb", "#cccccc")
	palettes["dark-low"] = sampleTheme("#101010", "#181818", "#707070", "#505050", "#303030", "#404040", "#505050")
	palettes["one-hue"] = sampleTheme("#fff7ed", "#ffffff", "#431407", "#7c2d12", "#ea580c", "#f97316", "#fb923c")
	return palettes
}

// A naive-cartoon page promises a cream ground and an ink that holds on every fill, whatever the palette, and four fills that read as
// four different colours: a palette of one hue (or of greys) still gets the scenery's clash of sky, hill and leaves.
func TestNaiveCartoonKeepsInkOnEveryFillAndFourHuesOnEveryPalette(t *testing.T) {
	for name, th := range ncPalettes() {
		tok := ncTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if readableOn(tok.Bg) == "#ffffff" {
			t.Errorf("%s: the ground %s is dark", name, tok.Bg)
		}
		if c := rolecontext.Contrast(tok.Ink, tok.Bg); c < 9 {
			t.Errorf("%s: the outline holds only %.2f:1 on the ground", name, c)
		}
		fills := []string{tok.A1, tok.A2, tok.A3, tok.Extra["a4"]}
		for i, f := range fills {
			if c := rolecontext.Contrast(tok.Ink, f); c < styleTextRatio {
				t.Errorf("%s: ink on fill %d (%s) is %.2f:1", name, i+1, f, c)
			}
			for j := i + 1; j < len(fills); j++ {
				hi, _, _ := hslOf(f)
				hj, _, _ := hslOf(fills[j])
				if gap := ncHueGap(hi, hj); gap < .06 {
					t.Errorf("%s: fills %d and %d (%s, %s) are %.0f degrees apart", name, i+1, j+1, f, fills[j], gap*360)
				}
			}
		}
	}
}

// Every selector the style writes starts from a scope; a token that was not expanded would leave an at-rule the browser throws away.
func TestNaiveCartoonExpandsEveryScope(t *testing.T) {
	c := &mockCtx{spec: rolecontext.MockUISpec{Brand: "Marlowe Bakehouse"}}
	css := strings.ReplaceAll(ncCSS(c), "@st", "")
	if m := regexp.MustCompile(`@[asbcp][ {,.:\[]`).FindString(css); m != "" {
		t.Errorf("an unexpanded scope %q is left in the style", m)
	}
	for _, tag := range []string{"{{ROUND}}", "{{CONTOUR}}", "{{TUFTS}}"} {
		if strings.Contains(css, tag) {
			t.Errorf("the placeholder %s is left in the style", tag)
		}
	}
	for _, scope := range ncScopes {
		if !strings.Contains(ncCSS(c), scope) {
			t.Errorf("no rule is written against %q", scope)
		}
	}
}

// The scenery is the style: sky of four clouds, two trees, a hill and a crew of three, every picture hidden from a screen reader and
// painted only in the style's tokens, so the project's own colours (and nothing else) fill it.
func TestNaiveCartoonSceneryIsFlatTokenColouredAndHidden(t *testing.T) {
	for _, key := range []string{rolecontext.TemplateLanding, rolecontext.TemplateEcommerce, rolecontext.TemplateCountdown, rolecontext.TemplateBlog, rolecontext.TemplatePortfolio} {
		spec := withStyle(styleSpecs()[key], "naive-cartoon")
		doc := renderMockUI(spec, spec.Screens[0].ID, "desktop", designBrand, "n", mockNow)
		if n := strings.Count(doc, `class="nc-cloud `); n != 4 {
			t.Errorf("%s: %d clouds", key, n)
		}
		if n := strings.Count(doc, `class="nc-tree `); n != 2 {
			t.Errorf("%s: %d trees", key, n)
		}
		if n := strings.Count(doc, `class="nc-hill"`); n != 1 {
			t.Errorf("%s: %d hills", key, n)
		}
		from := strings.Index(doc, `class="nc-sky"`)
		land := doc[from : from+strings.Index(doc[from:], `</header>`)]
		if m := regexp.MustCompile(`#[0-9a-fA-F]{3,6}\b|linear-gradient|radial-gradient|blur\(`).FindString(land); m != "" {
			t.Errorf("%s: the scenery carries %q, which is not a token colour or is not flat", key, m)
		}
		if strings.Count(land, `aria-hidden="true"`) < 6 {
			t.Errorf("%s: a picture of the scenery is not hidden from a screen reader", key)
		}
	}
}

// Which way the crew looks follows the project's name: the same name draws the same crew, another name another.
func TestNaiveCartoonCrewFollowsTheProjectName(t *testing.T) {
	a, b := ncCrew(brandSeed("Marlowe Bakehouse"), ""), ncCrew(brandSeed("Marlowe Bakehouse"), "")
	if a != b {
		t.Error("the same name draws two different crews")
	}
	distinct := map[string]bool{}
	for _, name := range []string{"Marlowe Bakehouse", "Fennel St.", "Harbour Hotel", "Corner Cafe", "Tom Reid", "Bad Move"} {
		distinct[ncCrew(brandSeed(name), "")] = true
	}
	if len(distinct) < 3 {
		t.Errorf("six names give only %d different crews", len(distinct))
	}
}

// The countdown's own clock stays in the hero, so the page script still finds the target and the four unit hooks to tick.
func TestNaiveCartoonCountdownKeepsTheClockTheScriptTicks(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateCountdown], "naive-cartoon")
	doc := renderMockUI(spec, "home", "desktop", designBrand, "n", mockNow)
	if n := strings.Count(doc, `data-target="`); n != 1 {
		t.Errorf("%d clocks carry a target", n)
	}
	for _, u := range []string{"d", "h", "m", "s"} {
		if n := strings.Count(doc, fmt.Sprintf(`data-u="%s"`, u)); n != 1 {
			t.Errorf("unit %s is drawn %d times", u, n)
		}
	}
	if !strings.Contains(doc, `class="nc-tiles"`) {
		t.Error("the clock is not drawn in the tiles row")
	}
}

// sgdWritePalettes draws every page of a style on every sample palette its ground accepts, for the browser audit (contrast and overflow
// by element rectangles). T12_STYLES_D_DIR names the folder; without it the test is skipped.
func sgdWritePalettes(t *testing.T, id string) {
	t.Helper()
	dir := os.Getenv("T12_STYLES_D_DIR")
	if dir == "" {
		t.Skip("T12_STYLES_D_DIR names the folder the palette pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, template := range styleTemplates {
		palettes := fittingPalettes(id, template)
		for _, name := range sortedNames(palettes) {
			spec := withStyle(styleSpecsIn(palettes[name])[template], id)
			if rolecontext.CheckMockStyle(spec) != nil {
				continue
			}
			for _, s := range spec.Screens {
				doc := renderMockUI(spec, s.ID, "desktop", designBrand, "n", mockNow)
				file := fmt.Sprintf("%s__%s__%s__%s.html", id, template, s.ID, name)
				if err := os.WriteFile(filepath.Join(dir, file), []byte(doc), 0o644); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

func TestWriteNaiveCartoonPalettes(t *testing.T) { sgdWritePalettes(t, "naive-cartoon") }
