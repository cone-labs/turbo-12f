package ui

import (
	"html"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

var editorialTagRe = regexp.MustCompile(`<[^>]*>`)

func TestEditorialHeadlineStepsDownAndKeepsEveryWord(t *testing.T) {
	for headline, want := range map[string][]string{
		"Bread that keeps its word.":     {"Bread that", "keeps its", "word."},
		"Slow bread for a long Saturday": {"Slow bread", "for a long", "Saturday"},
		"Rye":                            {"Rye"},
		"Fresh from the oven":            {"Fresh from", "the oven"},
		"Identity and interface design for cultural institutions": {"Identity and", "interface design", "for cultural", "institutions"},
	} {
		got := edLines(headline)
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Errorf("%q is set as %q, want %q", headline, got, want)
		}
	}
	for _, h := range []string{"Congratulations", "A  b   c d e f g h i j k l m n o p q r s t u v w x y z", "Ana & Tomás", "<b>x</b> & y"} {
		doc := edHeadline("ed-h1", h)
		text := html.UnescapeString(strings.TrimSpace(editorialTagRe.ReplaceAllString(doc, "")))
		if strings.Join(strings.Fields(text), " ") != strings.Join(strings.Fields(h), " ") {
			t.Errorf("the headline %q reads %q on the page", h, text)
		}
		if strings.Count(doc, "<h1") != 1 || strings.Contains(doc, "<b>") {
			t.Errorf("the headline %q is not one escaped h1: %s", h, doc)
		}
	}
}

func TestEditorialPlatesHoldTheirContrastOnEveryPaperPalette(t *testing.T) {
	for name, th := range fittingPalettes("editorial", rolecontext.TemplateLanding) {
		tok := editorialTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		plates := []string{tok.Extra["p1"], tok.Extra["p2"], tok.Extra["p3"], tok.Extra["p4"]}
		if c := minContrast(tok.Extra["deep"], plates); c < 2.6 {
			t.Errorf("%s: a still life reads %.2f:1 on its plate, want 2.6 or more", name, c)
		}
		for _, ground := range []string{tok.Bg, tok.Surface} {
			if c := rolecontext.Contrast(tok.A1, ground); c < styleTextRatio {
				t.Errorf("%s: the accent reads %.2f:1 on %s", name, c, ground)
			}
		}
		if tok.Action != tok.Ink || rolecontext.Contrast(tok.Bg, tok.Action) < styleTextRatio {
			t.Errorf("%s: the button is not the ink with a paper label that reads (%s on %s)", name, tok.Bg, tok.Action)
		}
	}
}

// The style may only ever put its accent on the last line of a headline, one drop cap and the pull rule, so a page never carries
// more than a handful of accent-coloured elements.
func TestEditorialAccentIsOnlyOnTheLastHeadlineLine(t *testing.T) {
	doc := edHeadline("ed-h1", "Slow bread for a long Saturday")
	if strings.Count(doc, `class="ac"`) != 1 || !strings.HasSuffix(doc, `<span class="ac">Saturday</span></h1>`) {
		t.Errorf("the accent is not on the last line only: %s", doc)
	}
	if one := edHeadline("ed-h1", "Rye"); strings.Contains(one, `class="ac"`) {
		t.Errorf("a one-line headline takes the accent: %s", one)
	}
}

// A project that wrote only a headline still gets a whole opening: one h1, no empty paragraph, no empty button.
func TestEditorialOpeningsHoldWithOnlyAHeadline(t *testing.T) {
	for _, template := range []string{rolecontext.TemplateLanding, rolecontext.TemplateEcommerce, rolecontext.TemplateCountdown, rolecontext.TemplateBlog, rolecontext.TemplatePortfolio, rolecontext.TemplateGame} {
		spec := withStyle(styleSpecs()[template], "editorial")
		first := spec.Screens[0]
		spec.Screens = []rolecontext.MockScreen{{ID: first.ID, Name: first.Name, Headline: first.Headline, Target: first.Target, Layout: first.Layout}}
		for _, device := range []string{"desktop", "mobile"} {
			doc := renderMockUI(spec, first.ID, device, designBrand, "n", mockNow)
			if !strings.Contains(doc, `data-style="editorial"`) {
				t.Fatalf("%s: the page is not drawn in the style", template)
			}
			for _, bad := range []string{"<p class=\"lede\"></p>", "<p class=\"sub\"></p>", "<figcaption></figcaption>", "NaN", "%!"} {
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
