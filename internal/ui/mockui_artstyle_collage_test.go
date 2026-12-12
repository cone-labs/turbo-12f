package ui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// A collage page promises paper of the page's own warmth and an ink that holds on every strip, and three strips that read as three
// colours, on every palette; a dark project keeps its hues and gets the paper the strips need.
func TestCollageKeepsInkOnEveryStripAndThreeHuesOnEveryPalette(t *testing.T) {
	for name, th := range ncPalettes() {
		tok := clTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if readableOn(tok.Bg) == "#ffffff" {
			t.Errorf("%s: the paper %s is dark", name, tok.Bg)
		}
		if c := rolecontext.Contrast(tok.Ink, tok.Bg); c < 12 {
			t.Errorf("%s: the ink holds only %.2f:1 on the paper", name, c)
		}
		strips := []string{tok.A1, tok.A2, tok.A3}
		for i, f := range strips {
			if c := rolecontext.Contrast(tok.Ink, f); c < styleTextRatio {
				t.Errorf("%s: ink on strip %d (%s) is %.2f:1", name, i+1, f, c)
			}
			for j := i + 1; j < len(strips); j++ {
				hi, _, _ := hslOf(f)
				hj, _, _ := hslOf(strips[j])
				if gap := clHueGap(hi, hj); gap < .06 {
					t.Errorf("%s: strips %d and %d (%s, %s) are %.0f degrees apart", name, i+1, j+1, f, strips[j], gap*360)
				}
			}
		}
		if c := rolecontext.Contrast(tok.Extra["on-a4"], tok.Extra["a4"]); c < 7 {
			t.Errorf("%s: paper on the black strip holds only %.2f:1", name, c)
		}
	}
}

func TestCollageExpandsEveryScope(t *testing.T) {
	c := &mockCtx{spec: rolecontext.MockUISpec{Brand: "Marlowe Bakehouse"}}
	css := clCSS(c)
	if m := regexp.MustCompile(`@[asbcp][ {,.:\[]`).FindString(strings.ReplaceAll(css, "@st", "")); m != "" {
		t.Errorf("an unexpanded scope %q is left in the style", m)
	}
	if m := regexp.MustCompile(`\{\{[A-Z0-9]+\}\}`).FindString(css); m != "" {
		t.Errorf("the placeholder %s is left in the style", m)
	}
	for _, scope := range clScopes {
		if !strings.Contains(css, scope) {
			t.Errorf("no rule is written against %q", scope)
		}
	}
}

// A tear is a polygon that stays on its box, is the same every time for one project and one piece, and differs between pieces and
// between projects.
func TestCollageTearsStayOnThePaperAndFollowTheNameAndThePiece(t *testing.T) {
	seed := brandSeed("Marlowe Bakehouse")
	a := clTorn(seed, "w0", 6, 5)
	if a != clTorn(seed, "w0", 6, 5) {
		t.Error("the same piece tears two ways")
	}
	if a == clTorn(seed, "w1", 6, 5) || a == clTorn(brandSeed("Fennel St."), "w0", 6, 5) {
		t.Error("two pieces tear the same way")
	}
	for _, m := range regexp.MustCompile(`(\d+\.\d)% (\d+\.\d)%`).FindAllStringSubmatch(a, -1) {
		var x, y float64
		fmt.Sscan(m[1], &x)
		fmt.Sscan(m[2], &y)
		if x < 0 || x > 100 || y < 0 || y > 100 {
			t.Errorf("a tear point (%s, %s) leaves the box", m[1], m[2])
		}
	}
	if got := strings.Count(a, "%") / 2; got != 4*6 {
		t.Errorf("a tear with 6 points per edge has %d points, want %d", got, 4*6)
	}
}

// The headline stays one h1 whose every word is its own strip, in the fixed order of faces; only the first four words turn, so a long
// headline never fills the page with tilted paper.
func TestCollageHeadlineIsOneH1OfStripsAndOnlyTheFirstFourTurn(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "collage")
	spec.Screens[0].Headline = "One two three four five six seven eight"
	doc := renderMockUI(spec, "home", "desktop", designBrand, "n", mockNow)
	h1 := doc[strings.Index(doc, "<h1"):strings.Index(doc, "</h1>")]
	if n := strings.Count(h1, `class="cl-w `); n != 8 {
		t.Errorf("%d strips for 8 words", n)
	}
	if n := strings.Count(h1, "rotate("); n != 4 {
		t.Errorf("%d words turn, want 4", n)
	}
	for i, want := range []string{"r0", "r1", "r2", "r3", "r4", "r0", "r1", "r2"} {
		if !strings.Contains(h1, `class="cl-w `+want+`"`) {
			t.Errorf("word %d is not drawn in the face %s", i, want)
		}
	}
	if strings.Contains(h1, "<em") || strings.Contains(h1, "<i>") {
		t.Error("an italic word in the headline")
	}
}

// The polaroids' captions are the screen's own item titles, and a screen with no items captions them with the project's name.
func TestCollagePolaroidsCaptionWithTheScreensWords(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "collage")
	doc := renderMockUI(spec, "home", "desktop", designBrand, "n", mockNow)
	for i := range 2 {
		if want := "<figcaption>" + esc(spec.Screens[0].Items[i].Title) + "</figcaption>"; !strings.Contains(doc, want) {
			t.Errorf("polaroid %d lacks the caption %q", i, want)
		}
	}
	empty := spec
	empty.Screens = []rolecontext.MockScreen{{ID: "home", Name: "Home", Headline: "Slow bread", Cta: "Order"}}
	doc = renderMockUI(empty, "home", "desktop", designBrand, "n", mockNow)
	if !strings.Contains(doc, "<figcaption>"+esc(spec.Brand)+"</figcaption>") {
		t.Error("a screen with no items does not caption with the name")
	}
}

// The countdown's own clock stays in the hero, so the page script still finds the target and the four unit hooks to tick.
func TestCollageCountdownKeepsTheClockTheScriptTicks(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateCountdown], "collage")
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

func TestWriteCollagePalettes(t *testing.T) { sgdWritePalettes(t, "collage") }
