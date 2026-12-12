package ui

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

var isoPointsRe = regexp.MustCompile(`points="([^"]+)"`)
var isoViewBoxRe = regexp.MustCompile(`viewBox="0 0 (\d+) (\d+)"`)

func TestTheIsometricSceneStaysInsideItsFrameForEveryBrandAndSize(t *testing.T) {
	for _, brand := range []string{"Marlowe Bakehouse", "Harbour Hotel", "Corner Cafe", "Studio Lunches", "Ana Silva", "X"} {
		for _, big := range []bool{true, false} {
			svg := isoScene(brand, big)
			vb := isoViewBoxRe.FindStringSubmatch(svg)
			if vb == nil {
				t.Fatalf("%s: no viewBox", brand)
			}
			w, _ := strconv.Atoi(vb[1])
			h, _ := strconv.Atoi(vb[2])
			for _, m := range isoPointsRe.FindAllStringSubmatch(svg, -1) {
				for _, pt := range strings.Fields(m[1]) {
					var x, y float64
					if _, err := fmt.Sscanf(pt, "%f,%f", &x, &y); err != nil {
						t.Fatalf("%s: bad point %q", brand, pt)
					}
					if x < 0 || x > float64(w) || y < 0 || y > float64(h) {
						t.Errorf("%s (big %v): the point %q is outside the %dx%d frame", brand, big, pt, w, h)
					}
				}
			}
		}
	}
}

func TestEveryBlockIsDrawnAtThirtyDegreesWithThreeFacesBackToFront(t *testing.T) {
	p := iso{u: 10, ox: 0, oy: 0}
	box := p.box(0, 0, 0, 2, 3, 1, false)
	if got := strings.Count(box, "<polygon"); got != 3 {
		t.Fatalf("a block has %d faces, want 3", got)
	}
	if l, r, top := strings.Index(box, `class="l"`), strings.Index(box, `class="r"`), strings.Index(box, `class="t"`); !(l < r && r < top) {
		t.Errorf("the faces are not drawn left, right, top: %d %d %d", l, r, top)
	}
	// the top face's front edge runs along x at 30 degrees below the horizontal: dy/dx = tan 30
	x0, y0 := p.xy(0, 0, 1)
	x1, y1 := p.xy(2, 0, 1)
	if got := (y1 - y0) / (x1 - x0); got < .5773 || got > .5774 {
		t.Errorf("the edge runs at slope %.4f, want tan 30 = 0.5774", got)
	}
	// the right face's vertical edges are vertical
	ax, _ := p.xy(2, 0, 0)
	bx, _ := p.xy(2, 0, 1)
	if ax != bx {
		t.Errorf("a vertical edge leans: %.2f to %.2f", ax, bx)
	}
}

func TestIsometricFacesKeepTheProjectsHueAndTheDeepToneCarriesWhite(t *testing.T) {
	palettes := landingThemes()
	palettes["project"] = styleTheme
	for name, th := range palettes {
		if readableOn(th.Background) == "#ffffff" {
			continue // a light style: the validator refuses a dark page
		}
		tok := isoTokens(safeTheme(th))
		if c := rolecontext.Contrast("#ffffff", tok.Extra["deep"]); c < 7 {
			t.Errorf("%s: white on the deep tone %s is %.2f:1", name, tok.Extra["deep"], c)
		}
		if rolecontext.Contrast(tok.Extra["deep"], "#ffffff") <= rolecontext.Contrast(tok.Extra["mid"], "#ffffff") ||
			rolecontext.Contrast(tok.Extra["mid"], "#ffffff") <= rolecontext.Contrast(tok.Extra["lite"], "#ffffff") {
			t.Errorf("%s: the faces are not dark, mid, light in order (%s %s %s)", name, tok.Extra["deep"], tok.Extra["mid"], tok.Extra["lite"])
		}
		for role, fg := range map[string]string{"ink": tok.Ink, "muted": tok.Muted} {
			for _, ground := range []string{tok.Bg, tok.Surface, tok.Extra["lite"], tok.Extra["accent"]} {
				if c := rolecontext.Contrast(fg, ground); c < styleTextRatio {
					t.Errorf("%s: %s on %s is %.2f:1", name, role, ground, c)
				}
			}
		}
	}
}

func TestIsometricPlateSaysOnlyWhatTheProjectSaidAndTheTableFollowsTheBrand(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "isometric")
	st := styles["isometric"]
	c := &mockCtx{spec: styleOnPage(spec), scr: spec.Screens[0], device: "desktop", now: mockNow, design: mockDesigns[2], style: &st}
	c.th = c.stylePage(safeTheme(spec.Theme))
	if f := isoFactsOf(c); f.Big != "40" || f.Unit != "hours" || f.Cap != "Baked in Leith since 2014" {
		t.Errorf("the plate says %+v, want the 40 hours of the first point under the eyebrow", f)
	}
	scenes := map[string]bool{}
	for _, brand := range []string{"Marlowe Bakehouse", "Harbour Hotel", "Corner Cafe", "Studio Lunches", "Ana Silva", "Rye Co"} {
		scenes[isoScene(brand, true)] = true
	}
	if len(scenes) < 2 {
		t.Error("six brands draw the same table")
	}
	if strings.Contains(isoScene("x", true), "rotate(") || strings.Contains(isoScene("x", true), "skew") {
		t.Error("the scene is drawn with a rotation, not computed 30-degree polygons")
	}
}
