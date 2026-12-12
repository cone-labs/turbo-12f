package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// softPalettes are light project palettes of every temperature the style meets: the page is the project's own ground, the deep panel and
// the line come from its primary, the fill from its accent, so each must still read as cream, a deep tone and a warm line.
func softPalettes() map[string]rolecontext.MockTheme {
	return map[string]rolecontext.MockTheme{
		"bakery":   sampleTheme("#f7f0e3", "#fffaf0", "#2a1d12", "#6a5846", "#b4531a", "#6f4a2a", "#d99a1e"),
		"paper":    sampleTheme("#f5f5f5", "#ffffff", "#1b2733", "#5a6672", "#23425a", "#d9772b", "#f0b36a"),
		"mint":     sampleTheme("#eef7f1", "#ffffff", "#12281d", "#4f6b5c", "#1f7a53", "#2a9d8f", "#e9c46a"),
		"sky":      sampleTheme("#edf4fb", "#ffffff", "#0f2236", "#4a6078", "#1d6fd1", "#5b8def", "#f2a541"),
		"lilac":    sampleTheme("#f4f0fb", "#ffffff", "#241a3a", "#5f5478", "#6d3fc0", "#b08be8", "#f2b6d0"),
		"peach":    sampleTheme("#fdf0e8", "#fffaf6", "#35190d", "#7a5646", "#d8542b", "#ef8f5e", "#f7c873"),
		"sand":     sampleTheme("#f3ecdc", "#fbf7ee", "#2e2819", "#6b6247", "#8a6d1f", "#b79a3c", "#c8553d"),
		"rose":     sampleTheme("#fbeff1", "#ffffff", "#3a121f", "#7b4e5b", "#c2185b", "#e57399", "#f4b942"),
		"grey":     sampleTheme("#f2f2f2", "#ffffff", "#1a1a1a", "#5c5c5c", "#444444", "#7a7a7a", "#b5b5b5"),
		"sun":      sampleTheme("#fff8dc", "#fffdf0", "#2b2300", "#6b5d1f", "#b8860b", "#d99100", "#e63946"),
		"white":    sampleTheme("#ffffff", "#f6f6f6", "#111111", "#555555", "#0a7ea4", "#f26b38", "#8ac926"),
		"contrast": sampleTheme("#fffef9", "#ffffff", "#000000", "#444444", "#0033cc", "#cc3300", "#009966"),
	}
}

// TestWriteSoftIllustrationSamples draws every screen of every template the style draws, in every light palette, for the browser audit.
func TestWriteSoftIllustrationSamples(t *testing.T) {
	dir := os.Getenv("T12_SOFT_DIR")
	if dir == "" {
		t.Skip("T12_SOFT_DIR names the folder the soft-illustration pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, th := range softPalettes() {
		for _, template := range styleTemplates {
			spec := withStyle(styleSpecsIn(th)[template], "soft-illustration")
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

// everySoftPalette is the light palettes above plus every landing sample (dark ones too: the tokens must hold on any theme, even though the
// validator only sends this style a light one) and two corner cases.
func everySoftPalette() map[string]rolecontext.MockTheme {
	all := softPalettes()
	for name, th := range landingThemes() {
		all["landing-"+name] = th
	}
	all["project"] = styleTheme
	all["near-white"] = sampleTheme("#ffffff", "#ffffff", "#777777", "#999999", "#aaaaaa", "#bbbbbb", "#cccccc")
	all["pale-low"] = sampleTheme("#efefef", "#e8e8e8", "#8a8a8a", "#a0a0a0", "#c0c0c0", "#b0b0b0", "#d0d0d0")
	return all
}

func TestSoftTokensHoldTheirPairsAndTheDeepPanelOnEveryPalette(t *testing.T) {
	for name, th := range everySoftPalette() {
		tok := softTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if tok.vars() != softTokens(safeTheme(th)).vars() {
			t.Errorf("%s: the same palette gives different variables", name)
		}
		// Copy sits on the page, the card, and the cream plate behind the arch.
		for _, ground := range []string{tok.Bg, tok.Surface, tok.Extra["cream"]} {
			if c := rolecontext.Contrast(tok.Ink, ground); c < 7 {
				t.Errorf("%s: ink on %s is %.1f:1", name, ground, c)
			}
			if c := rolecontext.Contrast(tok.Muted, ground); c < 4.5 {
				t.Errorf("%s: muted on %s is %.1f:1", name, ground, c)
			}
		}
		// White text on the deep panel, and the action is the panel.
		if c := rolecontext.Contrast(tok.OnA2, tok.Extra["panel"]); c < 7 {
			t.Errorf("%s: the label on the deep panel is %.1f:1", name, c)
		}
		if tok.Action != tok.Extra["panel"] {
			t.Errorf("%s: the action %s is not the deep panel %s", name, tok.Action, tok.Extra["panel"])
		}
		// The drawings' line is a graphic, so on a light ground (the only one the validator sends this style) it holds 3:1 on the cream and
		// on the page.
		if rolecontext.MockGroundOf(tok.Bg) == rolecontext.GroundLight {
			for _, ground := range []string{tok.Extra["cream"], tok.Bg} {
				if c := rolecontext.Contrast(tok.Extra["line2"], ground); c < 3 {
					t.Errorf("%s: the line of the drawings is %.1f:1 on %s", name, c, ground)
				}
			}
		}
		// The fill is a step paler than the cream's line, so the stroke reads over it.
		if c := rolecontext.Contrast(tok.Extra["line2"], tok.Extra["soft"]); c < 3 {
			t.Errorf("%s: the line over the soft fill is %.1f:1", name, c)
		}
		// The card is never darker than the page.
		if softLum(tok.Surface) < softLum(tok.Bg) {
			t.Errorf("%s: the card %s is darker than the page %s", name, tok.Surface, tok.Bg)
		}
	}
}

// TestTheCardsSayOnlyWhatTheScreenSays holds the opening to the rule that the style changes no word: every title and line of the floating
// cards is a piece of an item of the screen, three cards at most, and a screen with no items draws none.
func TestTheCardsSayOnlyWhatTheScreenSays(t *testing.T) {
	spec := withStyle(styleSpecsIn(softPalettes()["bakery"])[rolecontext.TemplateLanding], "soft-illustration")
	c := &mockCtx{spec: styleOnPage(spec), scr: spec.Screens[0], device: "desktop", now: mockNow}
	cards := softCardsOf(c)
	if len(cards) != 3 {
		t.Fatalf("the landing has %d items and draws %d cards, want 3", len(spec.Screens[0].Items), len(cards))
	}
	for i, f := range cards {
		it := spec.Screens[0].Items[i]
		if f.Title != it.Title || (f.Text != it.Text && f.Text != it.Meta) {
			t.Errorf("card %d says %q / %q, the item says %q / %q", i, f.Title, f.Text, it.Title, it.Text)
		}
	}
	c.scr.Items = nil
	if got := softCardsOf(c); len(got) != 0 {
		t.Errorf("a screen with no items draws %d cards", len(got))
	}
	if strings.Contains(softStage(c), `class="sl-cards"`) {
		t.Errorf("a screen with no items draws an empty list of cards")
	}
	c.scr.Items = []rolecontext.MockItem{{Title: "Only", Meta: "$9"}}
	if got := softCardsOf(c); len(got) != 1 || got[0].Text != "$9" {
		t.Errorf("an item with no text shows its meta: %+v", got)
	}
}

// TestTheDrawingsAreOneStrokeAndHiddenFromAScreenReader holds the illustration to its promises: every shape is drawn in the stroke and
// the soft fill of the tokens (no colour of its own, no gradient), and every svg of the style is hidden from a screen reader.
func TestTheDrawingsAreOneStrokeAndHiddenFromAScreenReader(t *testing.T) {
	for name, markup := range map[string]string{"stage art": softArt(), "banner": softBanner(), "glyph clock": softGlyph(0), "glyph heart": softGlyph(1), "glyph check": softGlyph(2)} {
		if !strings.Contains(markup, `aria-hidden="true"`) {
			t.Errorf("%s is not hidden from a screen reader", name)
		}
		for _, bad := range []string{"#", "rgb(", "gradient", "<image", "<text"} {
			if strings.Contains(markup, bad) {
				t.Errorf("%s carries %q: a drawing takes its colour from the tokens and says nothing", name, bad)
			}
		}
		if text := regexpText(markup); text != "" {
			t.Errorf("%s carries text %q", name, text)
		}
	}
	if softSparkle(10, 10, 16) != softSparkle(10, 10, 16) {
		t.Errorf("a sparkle is not the same every time")
	}
}
