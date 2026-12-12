package ui

import (
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

var dkTagRe = regexp.MustCompile(`<[^>]*>`)

// darkOrganicPalettes are dark project palettes of every temperature the style meets: the recipe's own olive and charcoal, a warm bakery
// at night, cold navy, violet, a neon green (whose primary is already lime), a wine red and a grey with no hue at all.
func darkOrganicPalettes() map[string]rolecontext.MockTheme {
	return map[string]rolecontext.MockTheme{
		"olive":    sampleTheme("#0f120e", "#20241e", "#f2edde", "#a9ae9d", "#d4ef47", "#4e583c", "#e8a54b"),
		"bakery":   sampleTheme("#17100d", "#241913", "#fbf1e6", "#d3bfae", "#f0a45a", "#e0715c", "#f5c86a"),
		"navy":     sampleTheme("#0b1220", "#131c2e", "#e6edf7", "#9fb0c8", "#38bdf8", "#a78bfa", "#fbbf24"),
		"neongrn":  sampleTheme("#050505", "#101010", "#f4f4f4", "#a3a3a3", "#22ff88", "#ff2bd6", "#ffe600"),
		"midnight": sampleTheme("#1a1033", "#25194a", "#f5f0ff", "#b9a8e6", "#a855f7", "#f472b6", "#facc15"),
		"charcoal": sampleTheme("#262626", "#303030", "#fafafa", "#bdbdbd", "#ff6a3d", "#ffd166", "#06d6a0"),
		"ember":    sampleTheme("#1c0b0b", "#2a1212", "#fff1ee", "#e0b3ab", "#ef4444", "#f97316", "#fde047"),
		"mono":     sampleTheme("#0a0a0a", "#171717", "#fafafa", "#a3a3a3", "#e5e5e5", "#a3a3a3", "#737373"),
		"wine":     sampleTheme("#1d0a16", "#2c1223", "#fdeef7", "#d9a8c4", "#e11d74", "#9333ea", "#fb923c"),
		"dimblue":  sampleTheme("#0d1117", "#161b22", "#c9d1d9", "#8b949e", "#1f6feb", "#8957e5", "#d29922"),
	}
}

// TestWriteDarkOrganicSamples draws every screen of every template in every dark palette, for the browser audit. The shared sample writer
// draws only the light project, which a dark style refuses.
func TestWriteDarkOrganicSamples(t *testing.T) {
	dir := os.Getenv("T12_DKORGANIC_DIR")
	if dir == "" {
		t.Skip("T12_DKORGANIC_DIR names the folder the dark-organic pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	only := os.Getenv("T12_DKORGANIC_PALETTE")
	for name, th := range darkOrganicPalettes() {
		if only != "" && only != name {
			continue
		}
		for _, template := range styleTemplates {
			spec := withStyle(styleSpecsIn(th)[template], "dark-organic")
			if err := rolecontext.CheckMockStyle(spec); err != nil {
				t.Fatalf("%s/%s: %v", name, template, err)
			}
			for _, s := range spec.Screens {
				for _, device := range []string{"desktop", "mobile"} {
					doc := renderMockUI(spec, s.ID, device, designBrand, "n", mockNow)
					file := name + "@dark-organic__" + template + "__" + s.ID + "__" + device + ".html"
					if err := os.WriteFile(filepath.Join(dir, file), []byte(doc), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}

// The ground carries the olive, the cream reads at 8:1 on ground, panel and blob, the muted ink at 5:1 on all three, and the cream reads
// on the olive blobs at 6:1 on every dark palette.
func TestDarkOrganicInkHoldsOnGroundPanelAndBlob(t *testing.T) {
	for name, th := range darkOrganicPalettes() {
		tok := darkOrganicTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		for _, ground := range []string{tok.Bg, tok.Surface, tok.Extra["olive"]} {
			if c := rolecontext.Contrast(tok.Ink, ground); c < 6 {
				t.Errorf("%s: ink on %s is %.2f:1, want 6 or more", name, ground, c)
			}
			if c := rolecontext.Contrast(tok.Muted, ground); c < styleTextRatio {
				t.Errorf("%s: muted ink on %s is %.2f:1", name, ground, c)
			}
		}
		if h, s, _ := hslOf(tok.Bg); s < .1 || h*360 < 35 || h*360 > 125 {
			t.Errorf("%s: the ground is hsl(%.0f, %.2f), want an olive hue of 35 to 125 degrees", name, h*360, s)
		}
		if c := rolecontext.Contrast(tok.Extra["on3"], tok.Extra["olive3"]); c < styleTextRatio {
			t.Errorf("%s: the label on the contour olive is %.2f:1", name, c)
		}
		if c := rolecontext.Contrast(tok.Extra["olive3"], tok.Extra["olive"]); c < 1.8 {
			t.Errorf("%s: the contour-weight olive reads %.2f:1 on the blob", name, c)
		}
	}
}

// The action is the project's primary when it carries on the ground and the recipe's lime when it does not; the label always reads on it.
func TestDarkOrganicActionIsTheProjectsOrTheLime(t *testing.T) {
	pale := sampleTheme("#0f120e", "#20241e", "#f2edde", "#a9ae9d", "#2a2f26", "#4e583c", "#e8a54b")
	if got := darkOrganicTokens(safeTheme(pale)).Action; got != "#d4ef47" {
		t.Errorf("a primary that is dark on a dark ground falls back to %s, want the lime", got)
	}
	bright := sampleTheme("#0b1220", "#131c2e", "#e6edf7", "#9fb0c8", "#38bdf8", "#a78bfa", "#fbbf24")
	if got := darkOrganicTokens(safeTheme(bright)).Action; got != "#38bdf8" {
		t.Errorf("a primary that carries keeps its own colour, got %s", got)
	}
	for name, th := range darkOrganicPalettes() {
		tok := darkOrganicTokens(safeTheme(th))
		if c := rolecontext.Contrast(tok.OnAction, tok.Action); c < styleTextRatio {
			t.Errorf("%s: the label on the action is %.2f:1", name, c)
		}
	}
}

// The survey map follows the brand, repeats for one brand and is a single well-formed path.
func TestDarkOrganicContoursFollowTheBrand(t *testing.T) {
	seen := map[string]bool{}
	for _, b := range []string{"Marlowe Bakehouse", "Orchard", "Kiln", "North Table"} {
		d := dkTopo(brandSeed(b))
		if d != dkTopo(brandSeed(b)) {
			t.Errorf("%s: the map changes between draws", b)
		}
		if strings.Count(d, "M") != 15 || strings.Count(d, "Z") != 15 || strings.Contains(d, "NaN") {
			t.Errorf("%s: want 15 closed contours, got M=%d Z=%d", b, strings.Count(d, "M"), strings.Count(d, "Z"))
		}
		seen[d] = true
	}
	if len(seen) != 4 {
		t.Errorf("four brands drew %d maps", len(seen))
	}
}

// The chips are the project's own item titles, escaped, never more than three.
func TestDarkOrganicChipsAreTheItemTitles(t *testing.T) {
	c := &mockCtx{scr: rolecontext.MockScreen{Items: []rolecontext.MockItem{{Title: "One"}, {Title: "Two <b>"}, {Title: "Three"}, {Title: "Four"}}}}
	got := c.dkChips()
	if strings.Count(got, "dk-chip") != 3 || strings.Contains(got, "Four") || strings.Contains(got, "<b>") || !strings.Contains(got, "Two &lt;b&gt;") {
		t.Errorf("the chips are %s", got)
	}
	if (&mockCtx{}).dkChips() != "" {
		t.Errorf("a screen with no items draws chips")
	}
}

// Every word of the headline stays on the page in one escaped h1.
func TestDarkOrganicHeadlineKeepsWords(t *testing.T) {
	for _, h := range []string{"Slow bread for a long Saturday", "Rye", "<b>x</b> & y"} {
		doc := dkHeadline("dk-h1", h)
		if text := html.UnescapeString(dkTagRe.ReplaceAllString(doc, "")); text != h || strings.Count(doc, "<h1") != 1 {
			t.Errorf("the headline %q reads %q", h, text)
		}
	}
}

// A project that wrote only a headline still gets a whole opening on every template the style draws, the product screens included.
func TestDarkOrganicOpeningsHoldWithOnlyAHeadline(t *testing.T) {
	th := darkOrganicPalettes()["olive"]
	for _, template := range styleTemplates {
		spec := withStyle(styleSpecsIn(th)[template], "dark-organic")
		first := spec.Screens[0]
		spec.Screens = []rolecontext.MockScreen{{ID: first.ID, Name: first.Name, Headline: first.Headline, Target: first.Target, Layout: first.Layout}}
		for _, device := range []string{"desktop", "mobile"} {
			doc := renderMockUI(spec, first.ID, device, designBrand, "n", mockNow)
			if !strings.Contains(doc, `data-style="dark-organic"`) {
				t.Fatalf("%s: the page is not drawn in the style", template)
			}
			for _, bad := range []string{`<p class="lede"></p>`, `<p class="sub"></p>`, `<p class="dk-tag"></p>`, "NaN", "%!"} {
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
