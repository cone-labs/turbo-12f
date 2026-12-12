package ui

import (
	"html"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

var wabiTagRe = regexp.MustCompile(`<[^>]*>`)

// The headline is cut into at most three lines of near-equal length, no word is cut or lost, and only a three-line headline steps its
// middle line in.
func TestWabiSabiHeadlineLinesKeepEveryWord(t *testing.T) {
	for headline, want := range map[string]int{
		"Rye":                            1,
		"Fresh from the oven":            2,
		"Slow bread for a long Saturday": 3,
		"Identity and interface design for cultural institutions": 3,
		"Ana & Tomás": 1,
	} {
		lines := wabiLines(headline)
		if len(lines) != want {
			t.Errorf("%q is set in %d lines %q, want %d", headline, len(lines), lines, want)
		}
		if strings.Join(strings.Fields(strings.Join(lines, " ")), " ") != strings.Join(strings.Fields(headline), " ") {
			t.Errorf("%q lost a word: %q", headline, lines)
		}
		doc := wabiHeadline("ws-h1", headline)
		if got := strings.Count(doc, "ws-m"); (len(lines) == 3) != (got == 1) {
			t.Errorf("%q: %d muted lines for %d lines", headline, got, len(lines))
		}
		text := html.UnescapeString(strings.TrimSpace(wabiTagRe.ReplaceAllString(strings.ReplaceAll(doc, "</span>", " "), "")))
		if strings.Join(strings.Fields(text), " ") != strings.Join(strings.Fields(headline), " ") {
			t.Errorf("the headline %q reads %q on the page", headline, text)
		}
	}
	if doc := wabiHeadline("ws-h1", "<b>x</b> & y"); strings.Count(doc, "<h1") != 1 || strings.Contains(doc, "<b>") {
		t.Errorf("the headline is not one escaped h1: %s", doc)
	}
}

// The season colour reads on the paper and the panel, the seal label reads on the season, and the washes step up from the paper.
func TestWabiSabiSeasonAndWashesHoldOnEveryPaper(t *testing.T) {
	for name, th := range fittingPalettes("wabi-sabi", rolecontext.TemplateLanding) {
		tok := wabiTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		last := 1.0
		for _, w := range []string{"wash1", "wash2", "wash3"} {
			c := rolecontext.Contrast(tok.Extra[w], tok.Bg)
			if c <= last {
				t.Errorf("%s: %s is not darker than the wash before it (%.2f after %.2f)", name, w, c, last)
			}
			last = c
		}
		if c := rolecontext.Contrast(tok.Ink, tok.Extra["wash2"]); c < styleTextRatio {
			t.Errorf("%s: ink on the second wash is %.2f:1", name, c)
		}
		if c := rolecontext.Contrast(tok.Muted, tok.Extra["wash1"]); c < styleTextRatio {
			t.Errorf("%s: muted ink on the first wash is %.2f:1", name, c)
		}
	}
}

// The landscape follows the brand, repeats for one brand, carries only ids it defines, and has no rotation in it.
func TestWabiSabiWashFollowsTheBrandAndDefinesWhatItUses(t *testing.T) {
	wash := func(brand string) string {
		spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "wabi-sabi")
		spec.Brand = brand
		c := &mockCtx{spec: spec, scr: spec.Screens[0]}
		return c.wabiWash("")
	}
	seen := map[string]bool{}
	for _, b := range []string{"Marlowe Bakehouse", "Orchard", "Kiln", "North Table"} {
		d := wash(b)
		if d != wash(b) {
			t.Errorf("%s: two different landscapes", b)
		}
		seen[d] = true
		for _, ref := range regexp.MustCompile(`url\(#([a-z0-9-]+)\)`).FindAllStringSubmatch(d, -1) {
			if !strings.Contains(d, `id="`+ref[1]+`"`) {
				t.Errorf("%s: url(#%s) points at nothing", b, ref[1])
			}
		}
		if strings.Contains(d, "rotate(") || strings.Contains(d, "#") && !strings.Contains(d, "url(#") {
			t.Errorf("%s: a rotation or a colour literal in the landscape", b)
		}
	}
	if len(seen) != 4 {
		t.Errorf("four brands drew %d landscapes", len(seen))
	}
}

// The seal holds the brand's own initials and nothing when there are none; the vertical line is only set when the person gave words.
func TestWabiSabiSealAndVerticalLineUseOnlyTheProjectsWords(t *testing.T) {
	seal := func(brand string) string {
		c := &mockCtx{spec: rolecontext.MockUISpec{Brand: brand}}
		return c.wabiSeal()
	}
	if got := seal("Marlowe Bakehouse"); !strings.Contains(got, ">MB<") {
		t.Errorf("the seal reads %q", got)
	}
	if got := seal("kiln"); !strings.Contains(got, ">K<") {
		t.Errorf("the seal reads %q", got)
	}
	if got := seal("  "); got != "" {
		t.Errorf("a brand with no letters draws a seal: %q", got)
	}
	if got := wabiVert(""); got != "" {
		t.Errorf("no words, yet a vertical line: %q", got)
	}
	if got := wabiVert("Slow <b>"); !strings.Contains(got, "Slow &lt;b&gt;") {
		t.Errorf("the vertical line does not escape its words: %q", got)
	}
}

// A project that wrote only a headline still gets a whole opening: one h1, no empty paragraph, no empty vertical line.
func TestWabiSabiOpeningsHoldWithOnlyAHeadline(t *testing.T) {
	for _, template := range []string{rolecontext.TemplateLanding, rolecontext.TemplateEcommerce, rolecontext.TemplateCountdown, rolecontext.TemplateBlog, rolecontext.TemplatePortfolio, rolecontext.TemplateGame} {
		spec := withStyle(styleSpecs()[template], "wabi-sabi")
		first := spec.Screens[0]
		spec.Screens = []rolecontext.MockScreen{{ID: first.ID, Name: first.Name, Headline: first.Headline, Target: first.Target, Layout: first.Layout}}
		for _, device := range []string{"desktop", "mobile"} {
			doc := renderMockUI(spec, first.ID, device, designBrand, "n", mockNow)
			if !strings.Contains(doc, `data-style="wabi-sabi"`) {
				t.Fatalf("%s: the page is not drawn in the style", template)
			}
			for _, bad := range []string{`<p class="lede"></p>`, `<p class="sub"></p>`, `<p class="ws-vert"></p>`, "NaN", "%!"} {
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
