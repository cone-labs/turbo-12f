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

var risoTagRe = regexp.MustCompile(`<[^>]*>`)

// risoPalettes are light project palettes of every temperature the style meets, and a few it should survive though the validator would
// refuse them: the paper is always the project's ground warmed toward cream, so a dark theme still gets paper.
func risoPalettes() map[string]rolecontext.MockTheme {
	all := map[string]rolecontext.MockTheme{
		"project":  styleTheme,
		"proof":    sampleTheme("#f3ead8", "#f8f1e2", "#231f20", "#4d4540", "#1458c4", "#ff4fa3", "#ffd21f"),
		"mono":     sampleTheme("#ffffff", "#f4f4f5", "#18181b", "#52525b", "#18181b", "#71717a", "#a1a1aa"),
		"pink":     sampleTheme("#fff7f7", "#ffffff", "#2b0a0a", "#6b2c2c", "#ff4fa3", "#7f1d1d", "#f59e0b"),
		"yellow":   sampleTheme("#ffffff", "#f5f5f4", "#1c1917", "#57534e", "#facc15", "#1c1917", "#f97316"),
		"green":    sampleTheme("#f3f7f2", "#ffffff", "#14301f", "#3f5b49", "#166534", "#0f766e", "#a16207"),
		"dark-low": sampleTheme("#101010", "#181818", "#707070", "#505050", "#303030", "#404040", "#505050"),
	}
	for name, th := range landingThemes() {
		all["landing-"+name] = th
	}
	return all
}

// TestWriteRisoSamples draws every screen of every template in every palette the validator lets through, on three devices.
func TestWriteRisoSamples(t *testing.T) {
	dir := os.Getenv("T12_RISO_DIR")
	if dir == "" {
		t.Skip("T12_RISO_DIR names the folder the riso pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(spec rolecontext.MockUISpec, tag string) {
		spec.Style = "riso"
		if rolecontext.CheckMockStyle(spec) != nil {
			return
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
	for name, th := range risoPalettes() {
		for _, template := range styleTemplates {
			write(styleSpecsIn(th)[template], name)
		}
		if name == "project" || name == "proof" || name == "pink" {
			for kind, spec := range auroraOtherSpecs(th) {
				write(spec, name+"@"+kind)
			}
		}
	}
}

func TestRisoHeadlineKeepsEveryWordEscapesItAndPutsTheSecondInkInTheMiddle(t *testing.T) {
	for _, h := range []string{"Bread that keeps its word.", "Rye", "Congratulations", "Ana & Tomás", "<b>x</b> & y", "A  b   c d e f g h i j k l m n o p q r s t u v w x y z"} {
		doc := riHeadline("ri-h1", h)
		text := html.UnescapeString(strings.TrimSpace(risoTagRe.ReplaceAllString(doc, "")))
		if strings.Join(strings.Fields(text), " ") != strings.Join(strings.Fields(h), " ") {
			t.Errorf("the headline %q reads %q on the page", h, text)
		}
		if strings.Count(doc, "<h1") != 1 || strings.Contains(doc, "<b>") {
			t.Errorf("the headline %q is not one escaped h1: %s", h, doc)
		}
	}
	if doc := riHeadline("ri-h1", "Bread that keeps its word"); strings.Count(doc, `class="p"`) != 1 {
		t.Errorf("a headline of several lines prints exactly one line in the second ink: %s", doc)
	}
	if doc := riHeadline("ri-h1", "Rye"); strings.Contains(doc, `class="p"`) {
		t.Errorf("a one-line headline stays in the first ink: %s", doc)
	}
	for _, h := range []string{"Slow bread for a long Saturday", "A sentence that is long enough to need four or five stacked lines of display type"} {
		for _, l := range riLines(h) {
			if len([]rune(l)) > 16 {
				t.Errorf("%q is stacked as %q: line %q is wider than the display holds", h, riLines(h), l)
			}
		}
	}
}

func TestRisoInksAreThreeApartHuesAndEveryLabelAndTextInkReadsOnPaper(t *testing.T) {
	for name, th := range risoPalettes() {
		tok := risoTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		for _, ground := range []string{tok.Bg, tok.Surface} {
			if c := rolecontext.Contrast(tok.Extra["pinkt"], ground); c < 3 {
				t.Errorf("%s: the second ink as headline text reads %.2f:1 on %s, want 3 or more (the headline is always 36px or larger)", name, c, ground)
			}
		}
		if c := rolecontext.Contrast(tok.Extra["num"], tok.A3); c < styleTextRatio {
			t.Errorf("%s: the clock numerals read %.2f:1 on the band", name, c)
		}
		if riGap(riHue(tok.A2), riHue(tok.A1)) < .09 && tok.A2 != tok.A1 {
			t.Errorf("%s: the first two inks are %v apart in hue, so overlaps would not make a new colour", name, riGap(riHue(tok.A2), riHue(tok.A1)))
		}
		if tok.A3 == tok.A2 || tok.A3 == tok.A1 {
			t.Errorf("%s: the third ink repeats another", name)
		}
		if readableOn(tok.Bg) == "#ffffff" {
			t.Errorf("%s: the paper (%s) is dark", name, tok.Bg)
		}
	}
}

func TestRisoNeverMultipliesBodyTextOrDrawsAGradient(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "riso")
	block := styleBlock(renderMockUI(spec, spec.Screens[0].ID, "desktop", designBrand, "n", mockNow))
	own := regexp.MustCompile(`url\("[^"]*"\)`).ReplaceAllString(block[strings.Index(block, styleKitEnd):], "url(data)")
	for _, m := range regexp.MustCompile(`([^{}]+)\{[^{}]*mix-blend-mode:multiply`).FindAllStringSubmatch(own, -1) {
		if !regexp.MustCompile(`ri-|::after|\.pl|svg`).MatchString(m[1]) {
			t.Errorf("%q multiplies something that is not a print shape", strings.TrimSpace(m[1]))
		}
	}
	if regexp.MustCompile(`(?:repeating-)?linear-gradient\([^)]*var\(--st-`).MatchString(own) {
		t.Errorf("a colour gradient on the page: spot inks print flat")
	}
}
