package ui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// A paper-cut page promises butter paper, a brown ink that holds on every sheet colour, a night that carries the foot's words, and three
// sheet colours that read as three hues, whatever the palette: a dark project keeps its hues and gets the butter the paper needs.
func TestPaperCutKeepsInkOnEverySheetAndThreeHuesOnEveryPalette(t *testing.T) {
	for name, th := range ncPalettes() {
		tok := pcTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if readableOn(tok.Bg) == "#ffffff" {
			t.Errorf("%s: the butter %s is dark", name, tok.Bg)
		}
		if tok.Ink == "#000000" || tok.Ink == "#0b0b12" {
			t.Errorf("%s: the ink is %s, paper cut never uses black", name, tok.Ink)
		}
		sheets := []string{tok.A1, tok.A2, tok.A3, tok.Extra["sky"]}
		for i, f := range sheets {
			if c := rolecontext.Contrast(tok.Ink, f); c < styleTextRatio {
				t.Errorf("%s: ink on sheet %d (%s) is %.2f:1", name, i+1, f, c)
			}
		}
		for i, f := range sheets[:3] {
			for j := i + 1; j < 3; j++ {
				hi, _, _ := hslOf(f)
				hj, _, _ := hslOf(sheets[j])
				if gap := pcHueGap(hi, hj); gap < .06 {
					t.Errorf("%s: sheets %d and %d (%s, %s) are %.0f degrees apart", name, i+1, j+1, f, sheets[j], gap*360)
				}
			}
		}
		if c := rolecontext.Contrast(tok.Extra["on-night"], tok.Extra["night"]); c < 9 {
			t.Errorf("%s: the foot's words hold only %.2f:1 on the night", name, c)
		}
		for _, ground := range []string{tok.Bg, tok.Extra["sky"]} {
			if c := rolecontext.Contrast(tok.Extra["coral-ink"], ground); c < 3 {
				t.Errorf("%s: the headline's accent word holds only %.2f:1 on %s, large text needs 3", name, c, ground)
			}
		}
	}
}

func TestPaperCutExpandsEveryScope(t *testing.T) {
	c := &mockCtx{spec: rolecontext.MockUISpec{Brand: "Marlowe Bakehouse"}}
	css := pcCSS(c)
	if m := regexp.MustCompile(`@[asbcp][ {,.:\[]`).FindString(strings.ReplaceAll(css, "@st", "")); m != "" {
		t.Errorf("an unexpanded scope %q is left in the style", m)
	}
	if m := regexp.MustCompile(`\{\{[A-Z0-9]+\}\}`).FindString(css); m != "" {
		t.Errorf("the placeholder %s is left in the style", m)
	}
	for _, scope := range pcScopes {
		if !strings.Contains(css, scope) {
			t.Errorf("no rule is written against %q", scope)
		}
	}
}

// A torn edge is the same every time for one project and one sheet, differs between sheets and between projects, stays inside its strip,
// and the foot's edge is the top's turned over.
func TestPaperCutTearsAreStableDifferentAndInsideTheirStrip(t *testing.T) {
	seed := brandSeed("Marlowe Bakehouse")
	a := pcTear(seed, "@a .points", true)
	if a != pcTear(seed, "@a .points", true) {
		t.Error("the same sheet tears two ways")
	}
	if a == pcTear(seed, "@a .plans", true) || a == pcTear(brandSeed("Fennel St."), "@a .points", true) {
		t.Error("two sheets tear the same way")
	}
	if a == pcTear(seed, "@a .points", false) {
		t.Error("the top and the foot tear the same way")
	}
	for _, top := range []bool{true, false} {
		raw := pcTear(seed, "@s .sf", top)
		ys := regexp.MustCompile(`L\d+ (\d+\.\d)`).FindAllStringSubmatch(raw, -1)
		if len(ys) < 90 {
			t.Fatalf("top=%v: only %d points on the edge", top, len(ys))
		}
		for _, m := range ys {
			var y float64
			fmt.Sscan(m[1], &y)
			if y < 0 || y > 48 {
				t.Errorf("top=%v: an edge point at y=%v leaves the 48-unit strip", top, y)
			}
		}
	}
}

// The scene is a sky of cut paper: one moon whose mask is defined on the page, three stars, a cloud, three waves and a boat; hidden from a
// screen reader and painted only in the style's tokens.
func TestPaperCutSceneIsPaperAndTokenColouredAndHidden(t *testing.T) {
	for _, key := range []string{rolecontext.TemplateLanding, rolecontext.TemplateEcommerce, rolecontext.TemplateCountdown, rolecontext.TemplateBlog, rolecontext.TemplatePortfolio} {
		spec := withStyle(styleSpecs()[key], "paper-cut")
		doc := renderMockUI(spec, spec.Screens[0].ID, "desktop", designBrand, "n", mockNow)
		from := strings.Index(doc, `class="pc-sky"`)
		land := doc[from : from+strings.Index(doc[from:], `</header>`)]
		for want, n := range map[string]int{`class="pc-hang `: 4, `class="pc-wave `: 3, `class="pc-boat"`: 1, `class="pc-cloud"`: 1, `id="pc-moon-cut"`: 1} {
			if got := strings.Count(land, want); got != n {
				t.Errorf("%s: %d of %s, want %d", key, got, want, n)
			}
		}
		if m := regexp.MustCompile(`linear-gradient|radial-gradient|blur\(`).FindString(land); m != "" {
			t.Errorf("%s: the paper carries %q, and paper has no gradient", key, m)
		}
		if strings.Count(land, `aria-hidden="true"`) < 9 {
			t.Errorf("%s: a part of the scene is not hidden from a screen reader", key)
		}
	}
}

// Only the last word of a headline takes the accent colour, and only when there is more than one word.
func TestPaperCutAccentsOnlyTheLastWordOfALongHeadline(t *testing.T) {
	if got := pcAccent("Slow bread for a long Saturday"); got != `Slow bread for a long <span class="pc-hl">Saturday</span>` {
		t.Errorf("got %s", got)
	}
	if got := pcAccent("Saturday"); got != "Saturday" {
		t.Errorf("a one-word headline is accented: %s", got)
	}
	if got := pcAccent("A <b> & c"); strings.Contains(got, "<b>") {
		t.Errorf("a headline is not escaped: %s", got)
	}
}

// The countdown's own clock stays in the hero, so the page script still finds the target and the four unit hooks to tick.
func TestPaperCutCountdownKeepsTheClockTheScriptTicks(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateCountdown], "paper-cut")
	doc := renderMockUI(spec, "home", "desktop", designBrand, "n", mockNow)
	if n := strings.Count(doc, `data-target="`); n != 1 {
		t.Errorf("%d clocks carry a target", n)
	}
	for _, u := range []string{"d", "h", "m", "s"} {
		if n := strings.Count(doc, fmt.Sprintf(`data-u="%s"`, u)); n != 1 {
			t.Errorf("unit %s is drawn %d times", u, n)
		}
	}
}

func TestWritePaperCutPalettes(t *testing.T) { sgdWritePalettes(t, "paper-cut") }
