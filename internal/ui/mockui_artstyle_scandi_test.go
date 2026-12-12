package ui

import (
	"html"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

var scTagRe = regexp.MustCompile(`<[^>]*>`)

// The sage carries a label at 4.5:1, the three plates carry ink at 7:1 and the muted ink at 4.5:1, and the furniture reads against
// every plate at 1.5:1 or more (a shape, not text).
func TestScandiSageAndPlatesHoldOnEveryPaper(t *testing.T) {
	for name, th := range fittingPalettes("scandi", rolecontext.TemplateLanding) {
		tok := scandiTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		for _, plate := range []string{"plate1", "plate2", "plate3"} {
			if c := rolecontext.Contrast(tok.Ink, tok.Extra[plate]); c < 7 {
				t.Errorf("%s: ink on %s is %.2f:1, want 7 or more", name, plate, c)
			}
			if c := rolecontext.Contrast(tok.Muted, tok.Extra[plate]); c < styleTextRatio {
				t.Errorf("%s: muted ink on %s is %.2f:1", name, plate, c)
			}
			for _, tone := range []string{"deep", "oak"} {
				if c := rolecontext.Contrast(tok.Extra[tone], tok.Extra[plate]); c < 1.5 {
					t.Errorf("%s: the %s furniture on %s is %.2f:1, want 1.5 or more", name, tone, plate, c)
				}
			}
		}
		if c := rolecontext.Contrast(tok.OnAction, tok.Action); c < 4.5 {
			t.Errorf("%s: the label on the sage is %.2f:1", name, c)
		}
	}
}

// The room follows the brand across three arrangements, repeats for one brand, and carries no rotation or colour literal.
func TestScandiRoomFollowsTheBrand(t *testing.T) {
	room := func(brand string) string {
		spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "scandi")
		spec.Brand = brand
		c := &mockCtx{spec: spec, scr: spec.Screens[0]}
		return c.scRoom()
	}
	seen := map[string]bool{}
	for _, b := range []string{"Marlowe Bakehouse", "Orchard", "Kiln", "North Table", "Plume", "Ada", "Harbour Co", "Tern", "Moss", "Fern & Flint", "Quill", "Saffron"} {
		d := room(b)
		if d != room(b) {
			t.Errorf("%s: two different rooms", b)
		}
		if strings.Contains(d, "rotate(") || strings.Contains(d, "#") {
			t.Errorf("%s: a rotation or a colour literal in the room", b)
		}
		seen[d] = true
	}
	if len(seen) != 3 {
		t.Errorf("twelve brands drew %d rooms, want all three", len(seen))
	}
}

// Every word of the headline stays on the page in one escaped h1, and a long one is set smaller.
func TestScandiHeadlineKeepsWordsAndShrinksWhenLong(t *testing.T) {
	for _, h := range []string{"Slow bread for a long Saturday", "Rye", "<b>x</b> & y"} {
		doc := scHeadline("sc-h1", h)
		text := html.UnescapeString(strings.TrimSpace(scTagRe.ReplaceAllString(doc, "")))
		if text != h || strings.Count(doc, "<h1") != 1 || strings.Contains(doc, "<b>") {
			t.Errorf("the headline %q reads %q: %s", h, text, doc)
		}
	}
	short, long := scHeadline("x", "Rye"), scHeadline("x", strings.Repeat("word ", 18))
	if !strings.Contains(short, "--sc-k:1") || strings.Contains(long, "--sc-k:1\"") {
		t.Errorf("sizes: %s / %s", short, long)
	}
}

// A project that wrote only a headline still gets a whole opening: one h1, no empty paragraph or tag.
func TestScandiOpeningsHoldWithOnlyAHeadline(t *testing.T) {
	for _, template := range []string{rolecontext.TemplateLanding, rolecontext.TemplateEcommerce, rolecontext.TemplateCountdown, rolecontext.TemplateBlog, rolecontext.TemplatePortfolio, rolecontext.TemplateGame} {
		spec := withStyle(styleSpecs()[template], "scandi")
		first := spec.Screens[0]
		spec.Screens = []rolecontext.MockScreen{{ID: first.ID, Name: first.Name, Headline: first.Headline, Target: first.Target, Layout: first.Layout}}
		for _, device := range []string{"desktop", "mobile"} {
			doc := renderMockUI(spec, first.ID, device, designBrand, "n", mockNow)
			if !strings.Contains(doc, `data-style="scandi"`) {
				t.Fatalf("%s: the page is not drawn in the style", template)
			}
			for _, bad := range []string{`<p class="lede"></p>`, `<p class="sub"></p>`, `<p class="sc-tag"></p>`, "NaN", "%!"} {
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
