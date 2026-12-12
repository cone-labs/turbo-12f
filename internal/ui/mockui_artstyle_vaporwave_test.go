package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// vaporwavePalettes are dark project palettes of every temperature the style meets: the dusk takes its hue from the background and the
// sun, the grid and the window chrome from the three colours, so each must still read as a dusk with a sun, a floor and a window.
func vaporwavePalettes() map[string]rolecontext.MockTheme {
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

// TestWriteVaporwaveSamples draws every screen of every template the style draws, in every dark palette, for the browser audit.
func TestWriteVaporwaveSamples(t *testing.T) {
	dir := os.Getenv("T12_VAPORWAVE_DIR")
	if dir == "" {
		t.Skip("T12_VAPORWAVE_DIR names the folder the vaporwave pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, th := range vaporwavePalettes() {
		for _, template := range styleTemplates {
			spec := withStyle(styleSpecsIn(th)[template], "vaporwave")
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

// everyVaporwavePalette is the dark palettes above plus every landing sample (light ones too: the tokens must hold on any theme, even
// though the validator only sends this style a dark one) and two corner cases.
func everyVaporwavePalette() map[string]rolecontext.MockTheme {
	all := vaporwavePalettes()
	for name, th := range landingThemes() {
		all["landing-"+name] = th
	}
	all["project"] = styleTheme
	all["near-ink"] = sampleTheme("#ffffff", "#f4f4f4", "#767676", "#999999", "#aaaaaa", "#bbbbbb", "#cccccc")
	all["dark-low"] = sampleTheme("#101010", "#181818", "#707070", "#505050", "#303030", "#404040", "#505050")
	return all
}

func TestVaporwaveTokensHoldTheirPairsAndTheDuskOnEveryPalette(t *testing.T) {
	for name, th := range everyVaporwavePalette() {
		tok := vaporwaveTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if tok.vars() != vaporwaveTokens(safeTheme(th)).vars() {
			t.Errorf("%s: the same palette gives different variables", name)
		}
		if rolecontext.MockGroundOf(tok.Bg) != rolecontext.GroundDark {
			t.Errorf("%s: the dusk page %s is not a dark ground", name, tok.Bg)
		}
		// Copy sits on the page, the panel and the glow at the horizon, which is the brightest the sky gets.
		for _, ground := range []string{tok.Bg, tok.Surface, tok.Extra["sky3"]} {
			if c := rolecontext.Contrast(tok.Ink, ground); c < 4.5 {
				t.Errorf("%s: ink on %s is %.1f:1", name, ground, c)
			}
			if c := rolecontext.Contrast(tok.Muted, ground); c < 4.5 {
				t.Errorf("%s: muted on %s is %.1f:1", name, ground, c)
			}
		}
		// The title bars and the ticker carry the dark label on each light.
		for _, light := range [][2]string{{tok.A1, tok.OnA1}, {tok.A2, tok.OnA2}, {tok.A3, tok.OnA3}} {
			if c := rolecontext.Contrast(light[1], light[0]); c < 4.5 {
				t.Errorf("%s: the label %s on the light %s is %.2f:1", name, light[1], light[0], c)
			}
		}
		// Pink and teal are two lights: a dusk of one hue is no vaporwave.
		ph, _, _ := hslOf(tok.A1)
		th2, _, _ := hslOf(tok.A2)
		if gap := vaporwaveGap(ph*360, th2*360); gap < 60 {
			t.Errorf("%s: the pink and the teal light are %.0f degrees apart", name, gap)
		}
	}
}

func TestVaporwaveHueGapAndTurnWrapAroundTheWheel(t *testing.T) {
	if g := vaporwaveGap(350, 10); g != 20 {
		t.Errorf("gap(350,10) = %v, want 20", g)
	}
	if h := vaporwaveToward(20, 272, 45); h < 334 || h > 336 {
		t.Errorf("a warm hue is drawn toward violet the short way, through red: got %.0f, want 335", h)
	}
	if h := vaporwaveToward(260, 272, 45); h != 272 {
		t.Errorf("a hue within reach of violet lands on it: got %.0f", h)
	}
}

// TestTheWindowSaysOnlyWhatTheScreenSays holds the opening to the rule that the style changes no word: every line of the window is a piece
// of the screen's own text, with and without items, and the whole of the scene is hidden from a screen reader.
func TestTheWindowSaysOnlyWhatTheScreenSays(t *testing.T) {
	for _, mutate := range []func(*rolecontext.MockScreen){
		func(*rolecontext.MockScreen) {},
		func(s *rolecontext.MockScreen) { s.Eyebrow = "" },
		func(s *rolecontext.MockScreen) { s.Items = s.Items[:1] },
		func(s *rolecontext.MockScreen) { s.Items = nil },
		func(s *rolecontext.MockScreen) { s.Items[0].Meta = "$9 per week" },
	} {
		spec := withStyle(styleSpecsIn(vaporwavePalettes()["bakery"])[rolecontext.TemplateLanding], "vaporwave")
		spec.Screens = append([]rolecontext.MockScreen(nil), spec.Screens...)
		spec.Screens[0].Items = append([]rolecontext.MockItem(nil), spec.Screens[0].Items...)
		mutate(&spec.Screens[0])
		c := &mockCtx{spec: styleOnPage(spec), scr: spec.Screens[0], device: "desktop", now: mockNow}
		words := []string{spec.Brand, spec.Screens[0].Eyebrow, spec.Screens[0].Headline, spec.Screens[0].Tagline, spec.Screens[0].Cta}
		for _, it := range spec.Screens[0].Items {
			words = append(words, it.Title, it.Text, it.Meta)
		}
		f := vaporwaveFactsOf(c)
		for _, line := range []string{f.Key, f.Big, f.Label, f.Value} {
			found := line == ""
			for _, w := range words {
				found = found || strings.Contains(w, line)
			}
			if !found {
				t.Errorf("the window says %q, which is nowhere on the screen", line)
			}
		}
	}
	for _, full := range []bool{true, false} {
		scene := vaporwaveScene(full)
		if !strings.HasPrefix(scene, `<div class="vw-scene`) || !strings.Contains(scene, `aria-hidden="true"`) {
			t.Errorf("the scene (full=%v) is not hidden from a screen reader", full)
		}
		if text := regexpText(scene); text != "" {
			t.Errorf("the scene (full=%v) carries text: %q", full, text)
		}
	}
}

// regexpText is the text between the tags of a markup string.
func regexpText(markup string) string {
	var out strings.Builder
	in := false
	for _, r := range markup {
		switch {
		case r == '<':
			in = true
		case r == '>':
			in = false
		case !in:
			out.WriteRune(r)
		}
	}
	return strings.TrimSpace(out.String())
}

// TestTheTickerIsReadOnceAndKeepsTheWordsOfTheItems holds the strip along the floor to the project's own words: the three runs carry the same
// item titles, only the first is in the accessibility tree, and a screen with no items draws no strip.
func TestTheTickerIsReadOnceAndKeepsTheWordsOfTheItems(t *testing.T) {
	spec := withStyle(styleSpecsIn(vaporwavePalettes()["bakery"])[rolecontext.TemplateLanding], "vaporwave")
	c := &mockCtx{spec: styleOnPage(spec), scr: spec.Screens[0], device: "desktop", now: mockNow}
	strip := vaporwaveTicker(c)
	for _, it := range spec.Screens[0].Items {
		if n := strings.Count(strip, "<li>"+esc(it.Title)+"</li>"); n != 3 {
			t.Errorf("%q appears %d times in the strip, want once per run", it.Title, n)
		}
	}
	if n := strings.Count(strip, `aria-hidden="true"`); n != 2 {
		t.Errorf("%d runs are hidden from a screen reader, want 2 of 3", n)
	}
	c.scr.Items = nil
	if got := vaporwaveTicker(c); got != "" {
		t.Errorf("a screen with no items draws a strip: %q", got)
	}
}
