package ui

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

var swissTagRe = regexp.MustCompile(`<[^>]*>`)

// swissPalettes are project palettes of both grounds and every temperature the style meets: the signal comes from the theme's own
// saturated colour, or is a red of the style's when the theme has none.
func swissPalettes() map[string]rolecontext.MockTheme {
	all := map[string]rolecontext.MockTheme{
		"project":  styleTheme,
		"proof":    sampleTheme("#f4f2ee", "#ffffff", "#111111", "#58554f", "#e4231f", "#111111", "#e4231f"),
		"mono":     sampleTheme("#ffffff", "#f4f4f5", "#18181b", "#52525b", "#18181b", "#71717a", "#a1a1aa"),
		"pale-sig": sampleTheme("#ffffff", "#f5f5f4", "#1c1917", "#57534e", "#facc15", "#fde68a", "#fef08a"),
		"dark-red": sampleTheme("#0d0d0d", "#1a1a1a", "#f2f0ec", "#a8a49c", "#ff3b30", "#f2f0ec", "#ff3b30"),
		"dark-dim": sampleTheme("#14161a", "#1d2026", "#e8e8e8", "#9aa0a6", "#3b4a63", "#4a5568", "#556070"),
	}
	for name, th := range landingThemes() {
		all["landing-"+name] = th
	}
	return all
}

// swissOtherSpecs are invented projects besides the bakery, with words as long as a real brief can make them, and a dashboard whose mood
// draws the pro shell.
func swissOtherSpecs(th rolecontext.MockTheme) map[string]rolecontext.MockUISpec {
	out := map[string]rolecontext.MockUISpec{}
	for k, s := range auroraOtherSpecs(th) {
		out[k] = s
	}
	pro := out["budget"]
	pro.Mood = "techy"
	out["pro-budget"] = pro
	return out
}

// TestWriteSwissSamples draws every screen of every template in every palette and on three devices, for the browser audit.
func TestWriteSwissSamples(t *testing.T) {
	dir := os.Getenv("T12_SWISS_DIR")
	if dir == "" {
		t.Skip("T12_SWISS_DIR names the folder the swiss pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(spec rolecontext.MockUISpec, tag string) {
		spec.Style = "swiss"
		if err := rolecontext.CheckMockStyle(spec); err != nil {
			t.Fatalf("%s: %v", tag, err)
		}
		for _, s := range spec.Screens {
			for _, device := range []string{"desktop", "tablet", "mobile"} {
				doc := renderMockUI(spec, s.ID, device, designBrand, "n", mockNow)
				file := tag + "__" + spec.Template + "__" + s.ID + "__" + device + ".html"
				if err := os.WriteFile(filepath.Join(dir, file), []byte(doc), 0o644); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	for name, th := range swissPalettes() {
		for _, template := range styleTemplates {
			write(styleSpecsIn(th)[template], name)
		}
		if name == "project" || name == "dark-red" || name == "mono" {
			for kind, spec := range swissOtherSpecs(th) {
				write(spec, name+"@"+kind)
			}
		}
	}
}

func TestSwissHeadlineKeepsEveryWordAndEscapesIt(t *testing.T) {
	for _, h := range []string{"Bread that keeps its word.", "Rye", "Congratulations", "Ana & Tomás", "<b>x</b> & y", "A  b   c d e f g h i j k l m n o p q r s t u v w x y z"} {
		doc := swHeadline("sw-h1", h)
		text := html.UnescapeString(strings.TrimSpace(swissTagRe.ReplaceAllString(doc, "")))
		if strings.Join(strings.Fields(text), " ") != strings.Join(strings.Fields(h), " ") {
			t.Errorf("the headline %q reads %q on the page", h, text)
		}
		if strings.Count(doc, "<h1") != 1 || strings.Contains(doc, "<b>") {
			t.Errorf("the headline %q is not one escaped h1: %s", h, doc)
		}
	}
}

func TestSwissHeadlineScalesDownForLongWordsAndLongSentences(t *testing.T) {
	scale := func(h string) float64 {
		var k float64
		fmt.Sscanf(regexp.MustCompile(`--sw-k:([\d.]+)`).FindString(swHeadline("c", h)), "--sw-k:%f", &k)
		return k
	}
	if k := scale("Bread that keeps"); k != 1 {
		t.Errorf("a short headline is scaled to %v, want 1", k)
	}
	if k := scale("Supercalifragilisticexpialidocious"); k > .4 {
		t.Errorf("a 34-letter word is scaled to %v, want .4 or less so it fits a phone", k)
	}
	if long, short := scale("We design identities that last longer than the launch and then some more"), scale("We design identities"); long >= short {
		t.Errorf("a long sentence (%v) is not set smaller than a short one (%v)", long, short)
	}
}

func TestSwissSignalHoldsThreeToOneAndEveryPairHoldsOnBothGrounds(t *testing.T) {
	grounds := map[string]bool{}
	for name, th := range swissPalettes() {
		tok := swissTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if c := rolecontext.Contrast(tok.Extra["sig"], tok.Bg); c < 3 {
			t.Errorf("%s: the signal reads %.2f:1 on the page, want 3 or more (it is only ever large type, a rule or a square)", name, c)
		}
		if tok.Action != tok.Ink {
			t.Errorf("%s: the action is not the ink", name)
		}
		for _, plate := range []string{tok.A1, tok.A2, tok.A3} {
			if rolecontext.Contrast(plate, tok.Bg) < 1.2 {
				t.Errorf("%s: a flat plate (%s) vanishes into the page (%s)", name, plate, tok.Bg)
			}
		}
		grounds[readableOn(tok.Bg)] = true
	}
	if len(grounds) != 2 {
		t.Errorf("the palettes covered %d grounds, want a light and a dark one", len(grounds))
	}
}

func TestSwissDrawsEveryHeadlineLowercaseInCSSOnlySoTheWordsAreNotChanged(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "swiss")
	doc := renderMockUI(spec, spec.Screens[0].ID, "desktop", designBrand, "n", mockNow)
	if !strings.Contains(doc, "Slow bread for a long ") || !strings.Contains(doc, `<span class="ac">Saturday</span>`) {
		t.Errorf("the headline's words are not on the page as written")
	}
	if !strings.Contains(styleBlock(doc), "text-transform:lowercase") {
		t.Errorf("the headline is not lowercased by the style's CSS")
	}
}
