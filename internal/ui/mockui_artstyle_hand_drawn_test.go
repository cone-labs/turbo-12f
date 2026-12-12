package ui

import (
	"html"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

var handTagRe = regexp.MustCompile(`<[^>]*>`)

// The headline keeps every word the person wrote, puts the pencil squiggle under the last one and the marker on one other, and a
// one-word headline takes the squiggle only.
func TestHandDrawnHeadlineKeepsEveryWordAndMarksTwo(t *testing.T) {
	for _, h := range []string{"Slow bread for a long Saturday", "Rye", "Ana & Tomás", "A b", "<b>x</b> & y"} {
		doc := handHeadline("hd-h1", h)
		text := html.UnescapeString(strings.TrimSpace(handTagRe.ReplaceAllString(doc, "")))
		if strings.Join(strings.Fields(text), " ") != strings.Join(strings.Fields(h), " ") {
			t.Errorf("the headline %q reads %q on the page", h, text)
		}
		if strings.Count(doc, "<h1") != 1 || strings.Contains(doc, "<b>") {
			t.Errorf("the headline %q is not one escaped h1: %s", h, doc)
		}
		if n := strings.Count(doc, `hd-ul"`); n != 1 {
			t.Errorf("the headline %q has %d squiggles, want 1", h, n)
		}
		if n := strings.Count(doc, `hd-mk"`); n > 1 || (len(strings.Fields(h)) == 1 && n != 0) {
			t.Errorf("the headline %q has %d marker words", h, n)
		}
	}
}

// The marker has to carry ink and the pen has to read on the paper on every light palette, and a doodle drawn in the deep pen has to
// stay visible on every plate.
func TestHandDrawnMarkerPenAndPlatesHoldOnEveryPaper(t *testing.T) {
	for name, th := range fittingPalettes("hand-drawn", rolecontext.TemplateLanding) {
		tok := handTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if c := rolecontext.Contrast(tok.Ink, tok.Extra["marker"]); c < 7 {
			t.Errorf("%s: ink on the marker is %.2f:1, want 7 or more", name, c)
		}
		if c := rolecontext.Contrast(tok.Muted, tok.Extra["marker"]); c < styleTextRatio {
			t.Errorf("%s: muted ink on the marker is %.2f:1", name, c)
		}
		plates := []string{tok.Extra["plate1"], tok.Extra["plate2"], tok.Extra["plate3"], tok.Extra["plate4"]}
		if c := handMinContrast(tok.Extra["deep"], plates); c < 3 {
			t.Errorf("%s: a drawing reads %.2f:1 on its plate, want 3 or more", name, c)
		}
		for _, ground := range []string{tok.Bg, tok.Surface} {
			if c := rolecontext.Contrast(tok.A2, ground); c < styleTextRatio {
				t.Errorf("%s: the pencil reads %.2f:1 on %s", name, c, ground)
			}
		}
	}
}

// Two different brands draw different sheets of doodles (three scenes, picked by the brand), and one brand draws the same sheet twice.
func TestHandDrawnSheetFollowsTheBrandAndRepeats(t *testing.T) {
	scene := func(brand string) string {
		spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "hand-drawn")
		spec.Brand = brand
		c := &mockCtx{spec: spec, scr: spec.Screens[0]}
		return c.handDoodle()
	}
	seen := map[string]bool{}
	for _, b := range []string{"Marlowe Bakehouse", "Orchard", "Kiln", "North Table", "Plume", "Ada", "Harbour Co", "Tern"} {
		d := scene(b)
		if d != scene(b) {
			t.Errorf("%s: the same brand draws two different sheets", b)
		}
		seen[d] = true
	}
	if len(seen) < 3 {
		t.Errorf("eight brands drew only %d different sheets, want all three scenes", len(seen))
	}
}

// A project that wrote only a headline still gets a whole opening: one h1, no empty paragraph, no empty note.
func TestHandDrawnOpeningsHoldWithOnlyAHeadline(t *testing.T) {
	for _, template := range []string{rolecontext.TemplateLanding, rolecontext.TemplateEcommerce, rolecontext.TemplateCountdown, rolecontext.TemplateBlog, rolecontext.TemplatePortfolio, rolecontext.TemplateGame} {
		spec := withStyle(styleSpecs()[template], "hand-drawn")
		first := spec.Screens[0]
		spec.Screens = []rolecontext.MockScreen{{ID: first.ID, Name: first.Name, Headline: first.Headline, Target: first.Target, Layout: first.Layout}}
		for _, device := range []string{"desktop", "mobile"} {
			doc := renderMockUI(spec, first.ID, device, designBrand, "n", mockNow)
			if !strings.Contains(doc, `data-style="hand-drawn"`) {
				t.Fatalf("%s: the page is not drawn in the style", template)
			}
			for _, bad := range []string{`<p class="lede"></p>`, `<p class="sub"></p>`, `<p class="hd-note"></p>`, `<figcaption></figcaption>`, "NaN", "%!"} {
				if strings.Contains(doc, bad) {
					t.Errorf("%s/%s: the page carries %q", template, device, bad)
				}
			}
			if n := strings.Count(mainOf(doc), "<h1"); n != 1 {
				t.Errorf("%s/%s: %d h1 on the page", template, device, n)
			}
		}
	}
}
