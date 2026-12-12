package ui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func nbPalettes() map[string]rolecontext.MockTheme {
	palettes := landingThemes()
	palettes["project"] = styleTheme
	palettes["near-ink"] = sampleTheme("#ffffff", "#f4f4f4", "#767676", "#999999", "#aaaaaa", "#bbbbbb", "#cccccc")
	palettes["dark-low"] = sampleTheme("#101010", "#181818", "#707070", "#505050", "#303030", "#404040", "#505050")
	palettes["one-hue"] = sampleTheme("#fff7ed", "#ffffff", "#431407", "#7c2d12", "#ea580c", "#f97316", "#fb923c")
	return palettes
}

// A neo-brutal page promises ink on every fill and a light ground, whatever the palette: black outlines vanish on a dark page, and a label
// on a pastel fill is never white.
func TestNeoBrutalKeepsInkOnEveryFillAndALightGroundOnEveryPalette(t *testing.T) {
	for name, th := range nbPalettes() {
		tok := nbTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if readableOn(tok.Bg) == "#ffffff" {
			t.Errorf("%s: the ground %s is dark", name, tok.Bg)
		}
		for role, fill := range map[string]string{"action": tok.Action, "a1": tok.A1, "a2": tok.A2, "a3": tok.A3, "a4": tok.Extra["a4"]} {
			if c := rolecontext.Contrast(tok.Ink, fill); c < styleTextRatio {
				t.Errorf("%s: ink on %s (%s) is %.2f:1", name, role, fill, c)
			}
		}
		if c := rolecontext.Contrast(tok.Ink, tok.Bg); c < 7 {
			t.Errorf("%s: the outline colour holds only %.2f:1 on the ground", name, c)
		}
	}
}

// The four fills must read as four colours: a palette of one hue (or of greys) still gets the clash the style is about.
func TestNeoBrutalFillsAreFourDifferentHues(t *testing.T) {
	for name, th := range nbPalettes() {
		tok := nbTokens(safeTheme(th))
		fills := []string{tok.A1, tok.A2, tok.A3, tok.Extra["a4"]}
		for i := range fills {
			for j := i + 1; j < len(fills); j++ {
				hi, _, _ := hslOf(fills[i])
				hj, _, _ := hslOf(fills[j])
				if gap := nbHueGap(hi, hj); gap < .06 {
					t.Errorf("%s: fills %d and %d (%s, %s) are %.0f degrees apart", name, i+1, j+1, fills[i], fills[j], gap*360)
				}
			}
		}
	}
}

// Every selector the style writes starts from a scope; a token that was not expanded would leave an at-rule the browser throws away,
// and the rule below it would draw as the template's own.
func TestNeoBrutalExpandsEveryScope(t *testing.T) {
	css := strings.ReplaceAll(nbCSS(nil), "@st", "")
	if m := regexp.MustCompile(`@[asbcpdx][ {,.:\[]`).FindString(css); m != "" {
		t.Errorf("an unexpanded scope %q is left in the style", m)
	}
	for _, scope := range nbScopes {
		if !strings.Contains(nbCSS(nil), scope) {
			t.Errorf("no rule is written against %q", scope)
		}
	}
}

// The sticker star never breaks a word in two: a word the star cannot carry is skipped for the next candidate.
func TestNeoBrutalStarCarriesWholeWordsOnly(t *testing.T) {
	c := &mockCtx{spec: rolecontext.MockUISpec{Brand: "Marlowe Bakehouse"}}
	for eyebrow, want := range map[string]string{
		"Baked in Leith":              "Baked in Leith",
		"Catering and collaborations": "Marlowe",
		"":                            "Marlowe",
	} {
		c.scr = rolecontext.MockScreen{Eyebrow: eyebrow, Items: []rolecontext.MockItem{{Title: "Extraordinarily long item title"}}}
		if got := nbStarWords(c); got != want {
			t.Errorf("eyebrow %q: the star says %q, want %q", eyebrow, got, want)
		}
	}
	c.spec.Brand = "Extraordinarily"
	c.scr = rolecontext.MockScreen{}
	if got := nbStarWords(c); strings.Contains(got, "Extraordinarily") {
		t.Errorf("a word of 15 letters reached the star: %q", got)
	}
	if span := nbStarSpan("Doors 18:30"); !strings.Contains(span, "--nb-fs:1.00") {
		t.Errorf("a short line is scaled down: %s", span)
	}
	if span := nbStarSpan("Collaboration"); !strings.Contains(span, "--nb-fs:0.") {
		t.Errorf("a long word is not scaled down: %s", span)
	}
}

// The countdown's own clock stays in the hero, so the page script still finds the target and the four unit hooks to tick.
func TestNeoBrutalCountdownHeroKeepsTheClockTheScriptTicks(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateCountdown], "neo-brutal")
	doc := renderMockUI(spec, "home", "desktop", designBrand, "n", mockNow)
	if n := strings.Count(doc, `data-target="`); n != 1 {
		t.Errorf("%d clocks carry a target", n)
	}
	for _, u := range []string{"d", "h", "m", "s"} {
		if n := strings.Count(doc, fmt.Sprintf(`data-u="%s"`, u)); n != 1 {
			t.Errorf("unit %s is drawn %d times", u, n)
		}
	}
	if !strings.Contains(doc, `class="nb-tiles"`) {
		t.Error("the clock is not drawn as tiles")
	}
}

// The ticker is made of the screen's own words, and a screen with none uses the brand.
func TestNeoBrutalTickerSaysTheScreensWords(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "neo-brutal")
	doc := renderMockUI(spec, "home", "desktop", designBrand, "n", mockNow)
	for _, it := range spec.Screens[0].Items {
		if !strings.Contains(doc, "<span>"+esc(it.Title)+"</span><i></i>") {
			t.Errorf("the ticker lacks %q", it.Title)
		}
	}
	empty := spec
	empty.Screens = []rolecontext.MockScreen{{ID: "home", Name: "Home", Headline: "Slow bread", Cta: "Order"}}
	doc = renderMockUI(empty, "home", "desktop", designBrand, "n", mockNow)
	if !strings.Contains(doc, "<span>"+esc(spec.Brand)+"</span><i></i>") {
		t.Error("a screen with no items does not fall back to the brand")
	}
}
