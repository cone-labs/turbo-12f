package ui

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// pixelPalettes are dark project palettes of every temperature the style meets: the night takes its hue from the background and the three
// lights from the three colours, so each must still read as a night with three lights.
func pixelPalettes() map[string]rolecontext.MockTheme {
	return map[string]rolecontext.MockTheme{
		"bakery":    sampleTheme("#17100d", "#241913", "#fbf1e6", "#d3bfae", "#f0a45a", "#e0715c", "#f5c86a"),
		"navy":      sampleTheme("#0b1220", "#131c2e", "#e6edf7", "#9fb0c8", "#38bdf8", "#a78bfa", "#fbbf24"),
		"neongrn":   sampleTheme("#050505", "#101010", "#f4f4f4", "#a3a3a3", "#22ff88", "#ff2bd6", "#ffe600"),
		"midnight":  sampleTheme("#1a1033", "#25194a", "#f5f0ff", "#b9a8e6", "#a855f7", "#f472b6", "#facc15"),
		"charcoal":  sampleTheme("#262626", "#303030", "#fafafa", "#bdbdbd", "#ff6a3d", "#ffd166", "#06d6a0"),
		"forest":    sampleTheme("#0c1a14", "#14281e", "#e8f5ec", "#9cbfa8", "#34d399", "#2dd4bf", "#fcd34d"),
		"ember":     sampleTheme("#1c0b0b", "#2a1212", "#fff1ee", "#e0b3ab", "#ef4444", "#f97316", "#fde047"),
		"mono":      sampleTheme("#0a0a0a", "#171717", "#fafafa", "#a3a3a3", "#e5e5e5", "#a3a3a3", "#737373"),
		"wine":      sampleTheme("#1d0a16", "#2c1223", "#fdeef7", "#d9a8c4", "#e11d74", "#9333ea", "#fb923c"),
		"pastelnt":  sampleTheme("#14121f", "#1f1c30", "#f3effc", "#bdb3d9", "#c4b5fd", "#f9a8d4", "#99f6e4"),
		"saturated": sampleTheme("#06060f", "#10101f", "#ffffff", "#c2c2e0", "#2f6bff", "#ff2f6b", "#ffd500"),
		"muted":     sampleTheme("#16191d", "#20242a", "#e9ecef", "#aeb6bf", "#7f9cb0", "#a89f91", "#9bb29a"),
	}
}

// TestWritePixelSamples draws every screen of every template the style draws, in every dark palette, for the browser audit.
func TestWritePixelSamples(t *testing.T) {
	dir := os.Getenv("T12_PIXEL_DIR")
	if dir == "" {
		t.Skip("T12_PIXEL_DIR names the folder the pixel pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, th := range pixelPalettes() {
		for _, template := range styleTemplates {
			spec := withStyle(styleSpecsIn(th)[template], "pixel")
			if rolecontext.CheckMockStyle(spec) != nil {
				continue
			}
			for _, s := range spec.Screens {
				for _, device := range []string{"desktop", "mobile"} {
					doc := renderMockUI(spec, s.ID, device, designBrand, "n", mockNow)
					file := name + "__" + template + "__" + s.ID + "__" + device + ".html"
					if err := os.WriteFile(filepath.Join(dir, file), []byte(doc), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}

// everyPixelPalette is the dark palettes above plus every landing sample (light ones too: the tokens must hold on any theme, even though
// the validator only sends this style a dark one) and two corner cases.
func everyPixelPalette() map[string]rolecontext.MockTheme {
	all := pixelPalettes()
	for name, th := range landingThemes() {
		all["landing-"+name] = th
	}
	all["project"] = styleTheme
	all["near-ink"] = sampleTheme("#ffffff", "#f4f4f4", "#767676", "#999999", "#aaaaaa", "#bbbbbb", "#cccccc")
	all["dark-low"] = sampleTheme("#101010", "#181818", "#707070", "#505050", "#303030", "#404040", "#505050")
	return all
}

func TestPixelTokensHoldTheirPairsAndTheNightOnEveryPalette(t *testing.T) {
	for name, th := range everyPixelPalette() {
		tok := pixelTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if tok.vars() != pixelTokens(safeTheme(th)).vars() {
			t.Errorf("%s: the same palette gives different variables", name)
		}
		if rolecontext.MockGroundOf(tok.Bg) != rolecontext.GroundDark {
			t.Errorf("%s: the night page %s is not a dark ground", name, tok.Bg)
		}
		// Copy sits on the page, the panel and the sky at the horizon, which is the brightest step of the night.
		for _, ground := range []string{tok.Bg, tok.Surface, tok.Extra["sky4"]} {
			if c := rolecontext.Contrast(tok.Ink, ground); c < 4.5 {
				t.Errorf("%s: ink on %s is %.1f:1", name, ground, c)
			}
			if c := rolecontext.Contrast(tok.Muted, ground); c < 4.5 {
				t.Errorf("%s: muted on %s is %.1f:1", name, ground, c)
			}
		}
		for _, light := range [][2]string{{tok.A1, tok.OnA1}, {tok.A2, tok.OnA2}, {tok.A3, tok.OnA3}} {
			if c := rolecontext.Contrast(light[1], light[0]); c < 4.5 {
				t.Errorf("%s: the label %s on the light %s is %.2f:1", name, light[1], light[0], c)
			}
		}
		// The four steps of sky climb toward the horizon.
		last := 0.0
		for _, k := range []string{"sky1", "sky2", "sky3", "sky4"} {
			l := pixelLum(tok.Extra[k])
			if l <= last {
				t.Errorf("%s: %s is not brighter than the step above it", name, k)
			}
			last = l
		}
		// Three lights, not one: a level of one hue is no palette.
		var hues [3]float64
		for i, hex := range []string{tok.A1, tok.A2, tok.A3} {
			h, _, _ := hslOf(hex)
			hues[i] = h * 360
		}
		if name == "mono" || name == "near-ink" || name == "dark-low" {
			continue
		}
		for i := range hues {
			for j := i + 1; j < len(hues); j++ {
				if gap := pixelGap(hues[i], hues[j]); gap < 40 {
					t.Errorf("%s: lights %d and %d are %.0f degrees apart", name, i+1, j+1, gap)
				}
			}
		}
	}
}

// TestThePictureIsWholePixelsAndSaysNothing holds the scene to its two promises: every rect sits on the unit grid (so the picture is made of
// whole squares) and nothing in it is text or reaches an element the page has not defined; and the same brand draws the same level.
func TestThePictureIsWholePixelsAndSaysNothing(t *testing.T) {
	for _, tall := range []bool{true, false} {
		scene := pixelScene(brandSeed("Marlowe Bakehouse"), tall)
		if !strings.Contains(scene, `shape-rendering="crispEdges"`) || !strings.Contains(scene, `aria-hidden="true"`) {
			t.Errorf("tall=%v: the picture is not crisp or not hidden from a screen reader", tall)
		}
		if text := regexpText(scene); text != "" {
			t.Errorf("tall=%v: the picture carries text %q", tall, text)
		}
		for _, m := range regexp.MustCompile(`<rect[^>]*?(?:x|y|width|height)="(-?[\d.]+)"`).FindAllStringSubmatch(scene, -1) {
			if strings.Contains(m[1], ".") {
				t.Errorf("tall=%v: a rect sits off the grid at %s", tall, m[1])
			}
		}
		if scene != pixelScene(brandSeed("Marlowe Bakehouse"), tall) {
			t.Errorf("tall=%v: the same brand draws two levels", tall)
		}
		if scene == pixelScene(brandSeed("Northlight Studio"), tall) {
			t.Errorf("tall=%v: two brands draw the same level", tall)
		}
	}
}

// TestThePlayerCardSaysOnlyWhatTheScreenSays holds the opening to the rule that the style changes no word: every line of the card is a piece
// of the screen's own text, with and without items.
func TestThePlayerCardSaysOnlyWhatTheScreenSays(t *testing.T) {
	for _, mutate := range []func(*rolecontext.MockScreen){
		func(*rolecontext.MockScreen) {},
		func(s *rolecontext.MockScreen) { s.Eyebrow = "" },
		func(s *rolecontext.MockScreen) { s.Items = s.Items[:1] },
		func(s *rolecontext.MockScreen) { s.Items = nil },
		func(s *rolecontext.MockScreen) { s.Items[0].Meta = "$9 per week" },
	} {
		spec := withStyle(styleSpecsIn(pixelPalettes()["bakery"])[rolecontext.TemplateLanding], "pixel")
		spec.Screens = append([]rolecontext.MockScreen(nil), spec.Screens...)
		spec.Screens[0].Items = append([]rolecontext.MockItem(nil), spec.Screens[0].Items...)
		mutate(&spec.Screens[0])
		c := &mockCtx{spec: styleOnPage(spec), scr: spec.Screens[0], device: "desktop", now: mockNow}
		words := []string{spec.Brand, spec.Screens[0].Eyebrow, spec.Screens[0].Headline, spec.Screens[0].Tagline, spec.Screens[0].Cta}
		for _, it := range spec.Screens[0].Items {
			words = append(words, it.Title, it.Text, it.Meta)
		}
		f := pixelFactsOf(c)
		for _, line := range []string{f.Key, f.Big, f.Label, f.Value} {
			found := line == ""
			for _, w := range words {
				found = found || strings.Contains(w, line)
			}
			if !found {
				t.Errorf("the card says %q, which is nowhere on the screen", line)
			}
		}
	}
}

func TestTheHeadingKeepsEveryWordWhenItsLastWordIsSetApart(t *testing.T) {
	for in, want := range map[string]string{
		"Slow bread for a long Saturday": `Slow bread for a long <span class="hl">Saturday</span>`,
		"Hello":                          "Hello",
		"Fresh from the oven":            `Fresh from the <span class="hl">oven</span>`,
		"Go on":                          "Go on",
		"Tom & Ana <3":                   "Tom &amp; Ana &lt;3",
	} {
		got := pixelHeading("", in)
		if got != "<h1>"+want+"</h1>" {
			t.Errorf("%q: got %s, want %s", in, got, "<h1>"+want+"</h1>")
		}
	}
}

// TestTheInventoryIsHiddenAndKeepsTheWordsOfTheItems holds the row along the ground to the project's own words and to the accessibility
// rule: a screen reader reads the points below, not this copy of them, and a screen with no items draws no row.
func TestTheInventoryIsHiddenAndKeepsTheWordsOfTheItems(t *testing.T) {
	spec := withStyle(styleSpecsIn(pixelPalettes()["bakery"])[rolecontext.TemplateLanding], "pixel")
	c := &mockCtx{spec: styleOnPage(spec), scr: spec.Screens[0], device: "desktop", now: mockNow}
	row := pixelInventory(c)
	if !strings.Contains(row, `aria-hidden="true"`) {
		t.Errorf("the inventory is read twice: %s", row)
	}
	for _, it := range spec.Screens[0].Items {
		if !strings.Contains(row, "<li>"+esc(it.Title)+"</li>") {
			t.Errorf("%q is not in the inventory", it.Title)
		}
	}
	c.scr.Items = nil
	if got := pixelInventory(c); got != "" {
		t.Errorf("a screen with no items draws a row: %q", got)
	}
}
