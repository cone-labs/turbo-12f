package ui

import (
	"html"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// tmPalettes are dark project palettes of every temperature the style meets: a green project, a warm one, a blue one, a violet one and
// the stress cases (neon, near-black grey, saturated).
func tmPalettes() map[string]rolecontext.MockTheme {
	return map[string]rolecontext.MockTheme{
		"proof":     sampleTheme("#070b08", "#0d140e", "#c8f7d2", "#6fbf84", "#6dff8c", "#ffb000", "#6dff8c"),
		"bakery":    sampleTheme("#17100d", "#241913", "#fbf1e6", "#d3bfae", "#f0a45a", "#e0715c", "#f5c86a"),
		"navy":      sampleTheme("#0b1220", "#131c2e", "#e6edf7", "#9fb0c8", "#38bdf8", "#a78bfa", "#fbbf24"),
		"neongrn":   sampleTheme("#050505", "#101010", "#f4f4f4", "#a3a3a3", "#22ff88", "#ff2bd6", "#ffe600"),
		"midnight":  sampleTheme("#1a1033", "#25194a", "#f5f0ff", "#b9a8e6", "#a855f7", "#f472b6", "#facc15"),
		"charcoal":  sampleTheme("#262626", "#303030", "#fafafa", "#bdbdbd", "#ff6a3d", "#ffd166", "#06d6a0"),
		"forest":    sampleTheme("#0c1a14", "#14281e", "#e8f5ec", "#9cbfa8", "#34d399", "#2dd4bf", "#fcd34d"),
		"ember":     sampleTheme("#1c0b0b", "#2a1212", "#fff1ee", "#e0b3ab", "#ef4444", "#f97316", "#fde047"),
		"mono":      sampleTheme("#0a0a0a", "#171717", "#fafafa", "#a3a3a3", "#e5e5e5", "#a3a3a3", "#737373"),
		"saturated": sampleTheme("#06060f", "#10101f", "#ffffff", "#c2c2e0", "#2f6bff", "#ff2f6b", "#ffd500"),
		"muted":     sampleTheme("#16191d", "#20242a", "#e9ecef", "#aeb6bf", "#7f9cb0", "#a89f91", "#9bb29a"),
		"yellow":    sampleTheme("#121004", "#1d1a08", "#fdf7d0", "#cbbf7a", "#facc15", "#f97316", "#fde047"),
	}
}

// tmWriteSamples draws every screen of every template the style may draw, in every palette given, for the browser audit.
func tmWriteSamples(t *testing.T, id, dirEnv string, palettes map[string]rolecontext.MockTheme, only ...string) {
	dir := os.Getenv(dirEnv)
	if dir == "" {
		t.Skip(dirEnv + " names the folder the pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, th := range palettes {
		if len(only) > 0 && !tmContains(only, name) {
			continue
		}
		for _, template := range styleTemplates {
			spec := withStyle(styleSpecsIn(th)[template], id)
			if rolecontext.CheckMockStyle(spec) != nil {
				continue
			}
			for _, s := range spec.Screens {
				for _, device := range []string{"desktop", "mobile"} {
					doc := renderMockUI(spec, s.ID, device, designBrand, "n", mockNow)
					file := id + "@" + name + "__" + template + "__" + s.ID + "__" + device + ".html"
					if err := os.WriteFile(filepath.Join(dir, file), []byte(doc), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}

func tmContains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func TestWriteTerminalSamples(t *testing.T) {
	tmWriteSamples(t, "terminal", "T12_SGB_DIR", tmPalettes(), strings.Fields(os.Getenv("T12_SGB_PALETTES"))...)
}

func tmHue(hex string) float64 { h, _, _ := hslOf(hex); return h * 360 }

func tmHueGap(a, b float64) float64 {
	d := math.Abs(a - b)
	return math.Min(d, 360-d)
}

// TestTerminalTakesItsPhosphorFromAGreenProjectAndItsActionFromPrimary: a project that has a green keeps it as the phosphor, the action
// takes the hue of a Primary that is not green, and a green Primary leaves the action amber.
func TestTerminalTakesItsPhosphorFromAGreenProjectAndItsActionFromPrimary(t *testing.T) {
	forest := tmTokens(tmPalettes()["forest"])
	if gap := tmHueGap(tmHue(forest.Extra["ph"]), tmHue("#34d399")); gap > 12 {
		t.Errorf("a project with a green draws a phosphor %s, %.0f degrees from its green", forest.Extra["ph"], gap)
	}
	bakery := tmTokens(tmPalettes()["bakery"])
	if h := tmHue(bakery.Extra["ph"]); h < 120 || h > 150 {
		t.Errorf("a project with no green draws a phosphor of hue %.0f, not the recipe's green", h)
	}
	if gap := tmHueGap(tmHue(bakery.Action), tmHue("#f0a45a")); gap > 14 {
		t.Errorf("the action %s is %.0f degrees from the project's Primary", bakery.Action, gap)
	}
	proof := tmTokens(tmPalettes()["proof"])
	if h := tmHue(proof.Action); h < 30 || h > 52 {
		t.Errorf("a green Primary must leave the action amber, got hue %.0f (%s)", h, proof.Action)
	}
}

// TestTerminalTokensHoldTheirRatiosOnEveryPalette is the guard for the hues the style defines itself: the phosphor, the action and the
// status red hold 6:1 or better on the ground and on the panel, whatever the project's colours are, light ones included.
func TestTerminalTokensHoldTheirRatiosOnEveryPalette(t *testing.T) {
	all := tmPalettes()
	for name, th := range landingThemes() {
		all["landing-"+name] = th
	}
	all["near-ink"] = sampleTheme("#ffffff", "#f4f4f4", "#767676", "#999999", "#aaaaaa", "#bbbbbb", "#cccccc")
	for name, th := range all {
		tok := tmTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		for _, k := range []string{"ph", "bad"} {
			for _, ground := range []string{tok.Bg, tok.Surface} {
				if c := rolecontext.Contrast(tok.Extra[k], ground); c < 6 {
					t.Errorf("%s: %s %s on %s is %.2f:1", name, k, tok.Extra[k], ground, c)
				}
			}
		}
		if c := rolecontext.Contrast(tok.Action, tok.Bg); c < 6 {
			t.Errorf("%s: the action %s on the ground is %.2f:1", name, tok.Action, c)
		}
	}
}

// TestTerminalHeroSaysOnlyTheScreensWords: the headline is the h1 as written (the lower case is CSS), the neofetch plate's lines are the
// project's name, the eyebrow and the item titles, and every prompt line is hidden from a screen reader.
func TestTerminalHeroSaysOnlyTheScreensWords(t *testing.T) {
	th := tmPalettes()["bakery"]
	spec := withStyle(styleSpecsIn(th)[rolecontext.TemplateLanding], "terminal")
	s := spec.Screens[0]
	doc := renderMockUI(spec, s.ID, "desktop", designBrand, "n", mockNow)
	if !strings.Contains(doc, `<h1 class="display">`+esc(s.Headline)+`</h1>`) {
		t.Errorf("the h1 does not carry the headline as written")
	}
	allowed := map[string]bool{tmSlug(spec.Brand): true, s.Eyebrow: true}
	for _, it := range s.Items {
		allowed[it.Title] = true
	}
	fetch := doc[strings.Index(doc, `class="tm-fetch"`):]
	fetch = fetch[:strings.Index(fetch, `</ul>`)]
	for _, m := range regexp.MustCompile(`<li[^>]*>([^<]+)</li>`).FindAllStringSubmatch(fetch, -1) {
		if !allowed[html.UnescapeString(m[1])] {
			t.Errorf("the plate says %q, which is not the project's own words", m[1])
		}
	}
	for _, m := range regexp.MustCompile(`<p class="tm-cmd"([^>]*)>`).FindAllStringSubmatch(doc, -1) {
		if !strings.Contains(m[1], `aria-hidden="true"`) {
			t.Errorf("a prompt line is not hidden from a screen reader: %s", m[0])
		}
	}
	if strings.Contains(doc, `$ `+s.Headline) {
		t.Errorf("a prompt prefix is written into the markup instead of generated")
	}
}

// TestTerminalScanlinesStayLegible: the scanline layer is the kit's CRT screen at an alpha of .25 or less, drawn over the page without
// catching a click, and the glow goes off when the person asks for more contrast.
func TestTerminalScanlinesStayLegible(t *testing.T) {
	spec := withStyle(styleSpecsIn(tmPalettes()["navy"])[rolecontext.TemplateLanding], "terminal")
	block := styleBlock(renderMockUI(spec, spec.Screens[0].ID, "desktop", designBrand, "n", mockNow))
	m := regexp.MustCompile(`body\[data-style="terminal"\]::before\{[^}]*repeating-linear-gradient\(180deg,rgba\(0,0,0,([.\d]+)\)`).FindStringSubmatch(block)
	if m == nil {
		t.Fatal("the page has no scanline layer")
	}
	if a, _ := strconv.ParseFloat(m[1], 64); a > .25 {
		t.Errorf("the scanlines are alpha %v, over the .25 the recipe allows", a)
	}
	if !strings.Contains(block, "pointer-events:none") || !strings.Contains(block, "prefers-contrast:more") {
		t.Errorf("the layer must not catch clicks and must switch off under prefers-contrast: more")
	}
}
