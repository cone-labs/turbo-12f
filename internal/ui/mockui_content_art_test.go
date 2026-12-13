package ui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// The same item always draws the same picture, and the pictures of neighbouring items differ: a grid of plates must not
// read as one picture repeated.
func TestPlateArtIsDeterministicAndDistinct(t *testing.T) {
	for name, draw := range map[string]func(i int) string{
		"paper":  func(i int) string { return paperArt(i, artSquare) },
		"cover":  func(i int) string { return coverArt(i, "Harbour Library") },
		"line":   func(i int) string { return lineArt(i, "Moving the ledger") },
		"icon":   func(i int) string { return iconArt(i) },
		"device": func(i int) string { return deviceArt(i) },
	} {
		seen := map[string]bool{}
		for i := range 24 {
			if draw(i) != draw(i) {
				t.Errorf("%s %d: two draws differ", name, i)
			}
			if i > 0 && draw(i) == draw(i-1) {
				t.Errorf("%s %d: draws the same picture as its neighbour", name, i)
			}
			seen[draw(i)] = true
		}
		want := map[string]int{"paper": 20, "cover": 10, "line": 8, "icon": 4, "device": 2}[name]
		if len(seen) < want {
			t.Errorf("%s: %d different pictures in 24 items, want at least %d", name, len(seen), want)
		}
	}
}

// Eight neighbours in a four-column grid share no composition, and every composition is hatched or dithered: the grid is
// what makes the paper plates read as the reference's.
func TestPaperPlatesAreHatchedAndNeverRepeatAcrossARow(t *testing.T) {
	for i := range len(compositions) {
		svg := paperArt(i, artSquare)
		if !strings.Contains(svg, `url(#hx)`) && !strings.Contains(svg, `class="s`) {
			t.Errorf("plate %d draws neither hatch nor cells", i)
		}
		if strings.Count(svg, `<rect class="g`) != 1 {
			t.Errorf("plate %d has no single ground", i)
		}
	}
	pick := func(i int) int { return (i*5 + i/len(compositions)) % len(compositions) }
	for i := range 40 {
		for j := i + 1; j < i+8 && j < 40; j++ {
			if pick(i) == pick(j) {
				t.Errorf("plates %d and %d, neighbours in a grid, draw composition %d", i, j, pick(i))
			}
		}
	}
	if !strings.Contains(paperArt(0, artDouble), `url(#hw)`) || !strings.Contains(paperArt(0, artCrop), `url(#hc)`) {
		t.Error("a wide plate hatches at its own pitch")
	}
}

// A project cover names its project: the wordmark covers set the title, and no cover draws a network asset.
func TestACoverCarriesItsProjectsName(t *testing.T) {
	if svg := coverOfKind(0, 0, "Harbour Library"); !strings.Contains(svg, ">HARBOUR<") || !strings.Contains(svg, ">LIBRARY<") {
		t.Error("the wordmark cover sets the title in two lines")
	}
	if svg := coverOfKind(1, 0, "Harbour Library"); !strings.Contains(svg, ">Har<") {
		t.Error("the broken-word cover chops the first word")
	}
	for kind := range covers {
		svg := coverOfKind(kind, kind, `A <b>"title"</b> & more`)
		if strings.Contains(svg, "<b>") || strings.Contains(svg, `"title"`) {
			t.Errorf("cover %d does not escape the title", kind)
		}
	}
}

func TestTheStatementOpensOnABoldSubject(t *testing.T) {
	for in, want := range map[string]string{
		"The Engineering team builds the infrastructure":  "The Engineering team",
		"The Flour & Finch kitchen bakes before sunrise,": "The Flour & Finch",
		"We bake, then write down what we learned":        "We bake,",
		"Slow bread":              "Slow bread",
		"One two three four five": "One two three",
	} {
		lead, rest := leadIn(in)
		if lead != want || lead+rest != in {
			t.Errorf("%q: lead %q and rest %q, want lead %q", in, lead, rest, want)
		}
	}
}

// The flavour sheets are measured from their sites and may use their sizes and decoration, but they stay inside the
// page: no network, no imports, and every colour but plain white and black comes from the page's custom properties.
func TestContentFlavourCSSStaysSafe(t *testing.T) {
	hex := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`)
	for _, name := range []string{"blog-journal", "blog-engineering", "blog-essays", "folio-calm", "folio-studio"} {
		spec := contentSpecs()[name]
		for _, s := range spec.Screens {
			for _, design := range allDesigns {
				doc := renderDrawnMockUI(spec, s.ID, "desktop", design, "n", mockNow)
				id := name + "/" + s.ID + "/" + design
				for _, sheet := range contentFlavourRe.FindAllString(styleOf(doc), -1) {
					for _, bad := range []string{"@import", "http://", "https://", "url(data", "url(\"", "url('"} {
						if strings.Contains(sheet, bad) {
							t.Errorf("%s: a flavour sheet uses %s", id, bad)
						}
					}
					for _, h := range hex.FindAllString(sheet, -1) {
						if h != "#fff" && h != "#000" {
							t.Errorf("%s: a flavour sheet hard-codes the colour %s", id, h)
						}
					}
				}
				main := mainOf(doc)
				for _, bad := range []string{"<img", "<image", "<script", "<iframe", "src=", "xlink:href", `href="http`, "url(http"} {
					if strings.Contains(main, bad) {
						t.Errorf("%s: the page body uses %s", id, bad)
					}
				}
				if m := regexp.MustCompile(`url\((?:#[a-z0-9]+)?[^)]*\)`).FindAllString(main, -1); len(m) > 0 {
					for _, u := range m {
						if !strings.HasPrefix(u, "url(#") {
							t.Errorf("%s: a picture refers to %s", id, u)
						}
					}
				}
			}
		}
	}
}

// Every gradient, pattern and filter a plate refers to is defined once on the page.
func TestEveryPlateReferenceIsDefined(t *testing.T) {
	ref := regexp.MustCompile(`url\(#([a-z0-9]+)\)`)
	for name, spec := range contentSpecs() {
		for _, s := range spec.Screens {
			doc := mainOf(renderDrawnMockUI(spec, s.ID, "desktop", designBrand, "n", mockNow))
			for _, m := range ref.FindAllStringSubmatch(doc, -1) {
				if n := strings.Count(doc, fmt.Sprintf(`id="%s"`, m[1])); n != 1 {
					t.Errorf("%s/%s: url(#%s) is defined %d times", name, s.ID, m[1], n)
				}
			}
		}
	}
}

// The paper statement keeps the headline's own words in order, whatever it is split into.
func TestThePaperStatementKeepsTheHeadlineText(t *testing.T) {
	doc := renderDrawnMockUI(journalSpec(), "journal", "desktop", designBrand, "n", mockNow)
	h1 := regexp.MustCompile(`(?s)<h1[^>]*>(.*?)</h1>`).FindStringSubmatch(doc)
	if h1 == nil {
		t.Fatal("no title")
	}
	text := regexp.MustCompile(`<[^>]+>`).ReplaceAllString(regexp.MustCompile(`(?s)<span class="tile-mk".*?</span>`).ReplaceAllString(h1[1], " "), "")
	want := "The Flour &amp; Finch kitchen bakes before sunrise,"
	if strings.Join(strings.Fields(text), " ") != want {
		t.Errorf("the statement reads %q, want %q", strings.Join(strings.Fields(text), " "), want)
	}
}
