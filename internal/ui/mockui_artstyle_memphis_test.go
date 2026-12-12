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

// memphisPalettes are light project palettes of every temperature the style meets, and one it should survive though the validator would
// refuse it. The cream is always the project's ground warmed toward a yolk.
func memphisPalettes() map[string]rolecontext.MockTheme {
	all := map[string]rolecontext.MockTheme{
		"project":  styleTheme,
		"proof":    sampleTheme("#fff6e0", "#ffffff", "#14121c", "#3b3748", "#2c45f2", "#ff5fa8", "#ffd21f"),
		"mono":     sampleTheme("#ffffff", "#f4f4f5", "#18181b", "#52525b", "#18181b", "#71717a", "#a1a1aa"),
		"pink":     sampleTheme("#fff7f7", "#ffffff", "#2b0a0a", "#6b2c2c", "#ff4fa3", "#7f1d1d", "#f59e0b"),
		"teal":     sampleTheme("#f0fdfa", "#ffffff", "#042f2e", "#115e59", "#0f766e", "#0891b2", "#f59e0b"),
		"yellow":   sampleTheme("#ffffff", "#f5f5f4", "#1c1917", "#57534e", "#facc15", "#1c1917", "#f97316"),
		"dark-low": sampleTheme("#101010", "#181818", "#707070", "#505050", "#303030", "#404040", "#505050"),
	}
	for name, th := range landingThemes() {
		all["landing-"+name] = th
	}
	return all
}

// TestWriteMemphisSamples draws every screen of every template in every palette the validator lets through, on three devices.
func TestWriteMemphisSamples(t *testing.T) {
	dir := os.Getenv("T12_MEMPHIS_DIR")
	if dir == "" {
		t.Skip("T12_MEMPHIS_DIR names the folder the memphis pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(spec rolecontext.MockUISpec, tag string) {
		spec.Style = "memphis"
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
	for name, th := range memphisPalettes() {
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

func TestMemphisHeadlineKeepsEveryWordEscapesItAndUnderlinesTheLastOne(t *testing.T) {
	tag := regexp.MustCompile(`<[^>]*>`)
	for _, h := range []string{"Bread that keeps its word.", "Rye", "Congratulations", "Ana & Tomás", "<b>x</b> & y", "A  b   c d e f g h i j k l m n o p q r s t u v w x y z"} {
		doc := mmHeadline("mm-h1", h)
		text := html.UnescapeString(strings.TrimSpace(tag.ReplaceAllString(doc, "")))
		if strings.Join(strings.Fields(text), " ") != strings.Join(strings.Fields(h), " ") {
			t.Errorf("the headline %q reads %q on the page", h, text)
		}
		if strings.Count(doc, "<h1") != 1 || strings.Contains(doc, "<b>") {
			t.Errorf("the headline %q is not one escaped h1: %s", h, doc)
		}
		if strings.Count(doc, `class="mm-ul"`) != 1 {
			t.Errorf("the headline %q underlines %d words, want exactly one: %s", h, strings.Count(doc, `class="mm-ul"`), doc)
		}
	}
}

func TestMemphisKeepsFourDistinctLoudHuesAndEveryLabelReads(t *testing.T) {
	for name, th := range memphisPalettes() {
		tok := memphisTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		fills := []string{tok.A1, tok.A2, tok.A3, tok.Extra["teal"]}
		for i := range fills {
			for j := i + 1; j < len(fills); j++ {
				if fills[i] == fills[j] {
					t.Errorf("%s: two of the four loud hues are the same (%s)", name, fills[i])
				}
			}
		}
		if c := rolecontext.Contrast(tok.Extra["on-teal"], tok.Extra["teal"]); c < styleTextRatio {
			t.Errorf("%s: the label on teal reads %.2f:1", name, c)
		}
		if c := rolecontext.Contrast(tok.Line, tok.Bg); c < 10 {
			t.Errorf("%s: the 3px outline (%s) reads %.2f:1 on the cream, want 10 or more: it is what draws every shape", name, tok.Line, c)
		}
		if readableOn(tok.Bg) == "#ffffff" {
			t.Errorf("%s: the cream (%s) is dark", name, tok.Bg)
		}
	}
}

func TestMemphisPutsNoTextOnAPatternAndNoBlurOnAShadow(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "memphis")
	block := styleBlock(renderMockUI(spec, spec.Screens[0].ID, "desktop", designBrand, "n", mockNow))
	own := regexp.MustCompile(`url\("[^"]*"\)`).ReplaceAllString(block[strings.Index(block, styleKitEnd):], "url(data)")
	for _, m := range regexp.MustCompile(`([^{}]+)\{([^{}]*background:[^;}]*url\(data\)[^{}]*)\}`).FindAllStringSubmatch(own, -1) {
		underline := strings.Contains(m[2], "left bottom")
		if regexp.MustCompile(`\bh[1-3]\b|\.lede|\.pt p|\.plan p|\.deck`).MatchString(m[1]) && !underline && !strings.Contains(m[1], "::") {
			t.Errorf("%q draws a pattern behind text", strings.TrimSpace(m[1]))
		}
	}
	if regexp.MustCompile(`box-shadow:[^;}]*\d+px \d+px [1-9]\d*px`).MatchString(own) {
		t.Errorf("a blurred box shadow: memphis shadows are hard or absent")
	}
}
