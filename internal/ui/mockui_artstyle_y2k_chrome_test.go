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

// y2kPalettes are dark project palettes of every temperature the style meets, and a few light ones it should survive though the
// validator would refuse them: the ground is always the project's own pulled toward navy.
func y2kPalettes() map[string]rolecontext.MockTheme {
	all := map[string]rolecontext.MockTheme{
		"proof":    sampleTheme("#06173a", "#0d2a5c", "#eaf4ff", "#b4cdf0", "#0a70d2", "#ff8a1f", "#b6ff3b"),
		"bakery":   sampleTheme("#17100d", "#241913", "#fbf1e6", "#d3bfae", "#f0a45a", "#e0715c", "#f5c86a"),
		"mono":     sampleTheme("#0a0a0a", "#171717", "#fafafa", "#a3a3a3", "#e5e5e5", "#a3a3a3", "#737373"),
		"wine":     sampleTheme("#1d0a16", "#2c1223", "#fdeef7", "#d9a8c4", "#e11d74", "#9333ea", "#fb923c"),
		"forest":   sampleTheme("#0c1a14", "#14281e", "#e8f5ec", "#9cbfa8", "#34d399", "#2dd4bf", "#fcd34d"),
		"dark-low": sampleTheme("#101010", "#181818", "#707070", "#505050", "#303030", "#404040", "#505050"),
		"project":  sampleTheme("#17100d", "#241913", "#f7f0e3", "#cdbfae", "#b4531a", "#6f4a2a", "#d99a1e"),
		"light":    styleTheme,
	}
	for name, th := range landingThemes() {
		all["landing-"+name] = th
	}
	return all
}

// TestWriteY2kSamples draws every screen of every template in every palette the validator lets through, on three devices.
func TestWriteY2kSamples(t *testing.T) {
	dir := os.Getenv("T12_Y2K_DIR")
	if dir == "" {
		t.Skip("T12_Y2K_DIR names the folder the y2k pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(spec rolecontext.MockUISpec, tag string) {
		spec.Style = "y2k-chrome"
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
	for name, th := range y2kPalettes() {
		for _, template := range styleTemplates {
			write(styleSpecsIn(th)[template], name)
		}
		if name == "proof" || name == "bakery" || name == "mono" {
			for kind, spec := range auroraOtherSpecs(th) {
				write(spec, name+"@"+kind)
			}
		}
	}
}

func TestY2kHeadlineKeepsEveryWordEscapesItAndSetsOneMiddleBand(t *testing.T) {
	tag := regexp.MustCompile(`<[^>]*>`)
	for _, h := range []string{"Bread that keeps its word.", "Rye", "Congratulations", "Ana & Tomás", "<b>x</b> & y", "A  b   c d e f g h i j k l m n o p q r s t u v w x y z"} {
		doc := y2Headline("y2-h1", h)
		text := html.UnescapeString(strings.TrimSpace(tag.ReplaceAllString(doc, "")))
		if strings.Join(strings.Fields(text), " ") != strings.Join(strings.Fields(h), " ") {
			t.Errorf("the headline %q reads %q on the page", h, text)
		}
		if strings.Count(doc, "<h1") != 1 || strings.Contains(doc, "<b>") {
			t.Errorf("the headline %q is not one escaped h1: %s", h, doc)
		}
	}
	if doc := y2Headline("y2-h1", "Rye"); strings.Contains(doc, "y2-m") {
		t.Errorf("a one-line headline has no darker middle line: %s", doc)
	}
	if doc := y2Headline("y2-h1", "Bread that keeps its word"); strings.Count(doc, "y2-m") != 1 {
		t.Errorf("a headline of several lines has exactly one darker middle line: %s", doc)
	}
}

func TestY2kChromeAndLabelsHoldTheirContrastOnEveryGround(t *testing.T) {
	for name, th := range y2kPalettes() {
		tok := y2kTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		for _, stop := range []string{"ch1", "ch2", "ch3", "ch4", "ch5", "ch6", "ch7"} {
			if c := rolecontext.Contrast(tok.Extra[stop], tok.Bg); c < 3 {
				t.Errorf("%s: chrome stop %s (%s) reads %.2f:1 on the ground, want 3 or more (chrome is display type only)", name, stop, tok.Extra[stop], c)
			}
		}
		for _, ground := range []string{tok.Extra["al1"], tok.Extra["al2"], tok.Extra["al3"]} {
			for _, k := range []string{"alink", "almuted"} {
				if c := rolecontext.Contrast(tok.Extra[k], ground); c < styleTextRatio {
					t.Errorf("%s: %s reads %.2f:1 on aluminium %s", name, k, c, ground)
				}
			}
		}
		for _, ground := range []string{tok.Bg, tok.Surface, tok.Extra["screen"]} {
			if c := rolecontext.Contrast(tok.Extra["lime"], ground); c < styleTextRatio {
				t.Errorf("%s: the lime status text reads %.2f:1 on %s", name, c, ground)
			}
		}
		if c := rolecontext.Contrast("#ffffff", tok.A1); c < styleTextRatio {
			t.Errorf("%s: the white label on the middle jelly stop reads %.2f:1", name, c)
		}
		if readableOn(tok.Bg) != "#ffffff" {
			t.Errorf("%s: the ground (%s) is light", name, tok.Bg)
		}
	}
}

func TestY2kShowsNoMoreThanTwoSparklesAndNoGradientOnBodyText(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "y2k-chrome")
	spec.Theme = y2kPalettes()["proof"]
	doc := renderMockUI(spec, spec.Screens[0].ID, "desktop", designBrand, "n", mockNow)
	if n := strings.Count(doc, `class="y2-spark`); n > 3 {
		t.Errorf("%d sparkles on the first screen, want three at most", n)
	}
	own := styleBlock(doc)
	own = own[strings.Index(own, styleKitEnd):]
	for _, m := range regexp.MustCompile(`([^{}]+)\{[^{}]*background-clip:text`).FindAllStringSubmatch(own, -1) {
		if !regexp.MustCompile(`h1|\.y2-h1|\.lp-head`).MatchString(m[1]) {
			t.Errorf("%q clips a gradient to text: only the display headline may be chrome", strings.TrimSpace(m[1]))
		}
	}
}
