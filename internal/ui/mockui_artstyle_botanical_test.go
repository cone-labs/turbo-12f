package ui

import (
	"html"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

var botTagRe = regexp.MustCompile(`<[^>]*>`)

// The accent colours only the last word of a headline, and a one-word headline takes none; every word stays on the page.
func TestBotanicalAccentIsOnlyOnTheLastWord(t *testing.T) {
	for _, h := range []string{"Slow bread for a long Saturday", "Rye", "Ana & Tomás", "<b>x</b> & y"} {
		doc := botHeadline("bt-h1", h)
		text := html.UnescapeString(strings.TrimSpace(botTagRe.ReplaceAllString(doc, "")))
		if strings.Join(strings.Fields(text), " ") != strings.Join(strings.Fields(h), " ") {
			t.Errorf("the headline %q reads %q on the page", h, text)
		}
		if strings.Count(doc, "<h1") != 1 || strings.Contains(doc, "<b>") {
			t.Errorf("the headline %q is not one escaped h1: %s", h, doc)
		}
		want := 1
		if len(strings.Fields(h)) == 1 {
			want = 0
		}
		if n := strings.Count(doc, `class="ac"`); n != want {
			t.Errorf("the headline %q has %d accent words, want %d", h, n, want)
		}
	}
}

// Every leaf is a leaf: whatever the project's colours, the foliage is a green and the forest band carries the paper at 8:1 and the
// gold at 4.5:1.
func TestBotanicalFoliageIsGreenAndTheForestBandHolds(t *testing.T) {
	for name, th := range fittingPalettes("botanical", rolecontext.TemplateLanding) {
		tok := botanicalTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		h, s, _ := hslOf(tok.Extra["forest"])
		if s > .02 && (h*360 < 60 || h*360 > 180) {
			t.Errorf("%s: the forest is at hue %.0f, want a green", name, h*360)
		}
		if c := rolecontext.Contrast(tok.Bg, tok.Extra["forest"]); c < 8 {
			t.Errorf("%s: paper on the forest band is %.2f:1, want 8 or more", name, c)
		}
		for _, pair := range [][2]string{{tok.Extra["gold"], tok.Extra["forest"]}, {tok.Extra["on-for2"], tok.Extra["forest"]}} {
			if c := rolecontext.Contrast(pair[0], pair[1]); c < styleTextRatio {
				t.Errorf("%s: %s on the forest band is %.2f:1", name, pair[0], c)
			}
		}
		for _, plate := range []string{"sage", "peach", "sand"} {
			if c := rolecontext.Contrast(tok.Ink, tok.Extra[plate]); c < 7 {
				t.Errorf("%s: ink on the %s plate is %.2f:1, want 7 or more", name, plate, c)
			}
			if c := rolecontext.Contrast(tok.Muted, tok.Extra[plate]); c < styleTextRatio {
				t.Errorf("%s: muted ink on the %s plate is %.2f:1", name, plate, c)
			}
		}
	}
}

// The specimen is drawn with no rotate() (the slop lint counts those in the page), differs by brand across the three kinds, and is the
// same sheet every time for one brand.
func TestBotanicalSpecimenFollowsTheBrandAndNeverRotates(t *testing.T) {
	plant := func(brand string) string {
		spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "botanical")
		spec.Brand = brand
		c := &mockCtx{spec: spec, scr: spec.Screens[0]}
		return c.botSpecimen()
	}
	kinds := map[string]bool{}
	for _, b := range []string{"Marlowe Bakehouse", "Orchard", "Kiln", "North Table", "Plume", "Ada", "Harbour Co", "Tern", "Moss", "Fern & Flint", "Quill", "Saffron", "Birch", "Lantern", "Ostrich", "Pine Street", "Wren", "Yarrow", "Zinc", "Cobalt"} {
		d := plant(b)
		if d != plant(b) {
			t.Errorf("%s: the same brand draws two different plants", b)
		}
		if strings.Contains(d, "rotate(") || strings.Contains(d, "#") {
			t.Errorf("%s: the plant carries a rotation or a colour literal", b)
		}
		switch {
		case strings.Contains(d, `class="ct"`):
			kinds["flower"] = true
		case strings.Count(d, `class="fr" cx=`) > 0:
			kinds["berry"] = true
		default:
			kinds["ear"] = true
		}
	}
	if len(kinds) < 3 {
		t.Errorf("twenty brands drew only %v, want all three kinds", kinds)
	}
}

// A project that wrote only a headline still gets a whole opening: one h1, no empty paragraph, no empty tag.
func TestBotanicalOpeningsHoldWithOnlyAHeadline(t *testing.T) {
	for _, template := range []string{rolecontext.TemplateLanding, rolecontext.TemplateEcommerce, rolecontext.TemplateCountdown, rolecontext.TemplateBlog, rolecontext.TemplatePortfolio, rolecontext.TemplateGame} {
		spec := withStyle(styleSpecs()[template], "botanical")
		first := spec.Screens[0]
		spec.Screens = []rolecontext.MockScreen{{ID: first.ID, Name: first.Name, Headline: first.Headline, Target: first.Target, Layout: first.Layout}}
		for _, device := range []string{"desktop", "mobile"} {
			doc := renderMockUI(spec, first.ID, device, designBrand, "n", mockNow)
			if !strings.Contains(doc, `data-style="botanical"`) {
				t.Fatalf("%s: the page is not drawn in the style", template)
			}
			for _, bad := range []string{`<p class="lede"></p>`, `<p class="sub"></p>`, `<p class="bt-kick"></p>`, `<figcaption class="bt-tag"></figcaption>`, "NaN", "%!"} {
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
