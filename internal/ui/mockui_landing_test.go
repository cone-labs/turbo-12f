package ui

import (
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func landingFlavourOfSample(t *testing.T, doc string) landingFlavour {
	t.Helper()
	m := regexp.MustCompile(`<div class="app" data-fl="([a-z]+)"`).FindStringSubmatch(doc)
	if m == nil {
		t.Fatal("the landing page names no flavour")
	}
	return landingFlavour(m[1])
}

// withoutFlavourDecor drops the stylesheet of a flavour that is drawn after a real site and so uses what the site uses: fluid and
// container-unit type, pill radii, uppercase mono labels, gradients and glows. The shared scale still holds for the smooth flavour
// and for every rule the flavours share; TestLandingFlavourStylesheetsStaySelfContained holds the safety rules for all of them.
func withoutFlavourDecor(doc, css string) string {
	m := regexp.MustCompile(`<div class="app" data-fl="([a-z]+)"`).FindStringSubmatch(doc)
	if m == nil || landingFlavour(m[1]) == flavourSmooth {
		return css
	}
	fl := landingFlavour(m[1])
	css = strings.Replace(css, windowCSSFor(fl), "", 1)
	return strings.Replace(css, strings.ReplaceAll(landingFlavourCSS[fl], "@fl", `.app[data-fl="`+string(fl)+`"]`), "", 1)
}

func TestTheLandingFlavourFollowsMoodPageBrightnessAndPrimarySaturation(t *testing.T) {
	light := sampleTheme("#ffffff", "#f4f4f5", "#111111", "#555555", "#999999", "#777777", "#bbbbbb")
	dark := sampleTheme("#0a0a0a", "#141414", "#f4f4f4", "#a3a3a3", "#999999", "#777777", "#bbbbbb")
	with := func(th rolecontext.MockTheme, primary string) rolecontext.MockTheme { th.Primary = primary; return th }
	vivid, soft := "#e8501a", "#b09484"
	for _, c := range []struct {
		name  string
		mood  string
		theme rolecontext.MockTheme
		want  landingFlavour
	}{
		{"dark page, techy and vivid: a primary plate on the dark page", "techy", with(dark, vivid), flavourNeon},
		{"dark page, playful and vivid", "playful", with(dark, vivid), flavourNeon},
		{"dark page, techy but muted primary", "techy", with(dark, soft), flavourMinimal},
		{"dark page, calm", "calm", with(dark, vivid), flavourMinimal},
		{"dark page, unknown mood falls to minimal", "no-such-mood", with(dark, vivid), flavourMinimal},
		{"light page, techy", "techy", with(light, vivid), flavourMinimal},
		{"light page, dark mood", "dark", with(light, vivid), flavourMinimal},
		{"light page, bold and vivid", "bold", with(light, vivid), flavourNeon},
		{"light page, bold but muted", "bold", with(light, soft), flavourMinimal},
		{"light page, playful", "playful", with(light, soft), flavourCute},
		{"light page, festive", "festive", with(light, vivid), flavourCute},
		{"light page, warm and saturated", "warm", with(light, vivid), flavourCute},
		{"light page, warm and muted", "warm", with(light, soft), flavourSmooth},
		{"light page, calm", "calm", with(light, vivid), flavourSmooth},
		{"light page, elegant", "elegant", with(light, vivid), flavourSmooth},
		{"light page, unknown mood falls to smooth", "no-such-mood", with(light, vivid), flavourSmooth},
		{"mood is read whatever its case", " TECHY ", with(light, vivid), flavourMinimal},
	} {
		spec := landingSpec()
		spec.Mood, spec.Theme = c.mood, c.theme
		if got := landingFlavourOf(spec); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

func TestEveryDesignOfAProjectDrawsTheSameFlavourAndAPricePageFollowsIt(t *testing.T) {
	for name, spec := range landingSamples() {
		want := landingFlavourOf(spec)
		for _, s := range spec.Screens {
			for _, design := range allDesigns {
				doc := renderMockUI(spec, s.ID, "desktop", design, "n", mockNow)
				if !strings.Contains(doc, `data-layout="landing"`) {
					continue
				}
				if got := landingFlavourOfSample(t, doc); got != want {
					t.Errorf("%s/%s/%s: drew %s, the brief is %s", name, s.ID, design, got, want)
				}
			}
		}
	}
	for want, spec := range map[landingFlavour]rolecontext.MockUISpec{flavourSmooth: physioLanding(), flavourNeon: relayLanding(), flavourMinimal: quillLanding(), flavourCute: loafLanding()} {
		if got := landingFlavourOf(spec); got != want {
			t.Errorf("%s sample is %s", spec.Brand, got)
		}
	}
}

func TestTheClosingBandIsOnlyOnTheFirstScreenWithThreeItemsAndTheActionStaysOnePrimaryButton(t *testing.T) {
	for name, spec := range landingSamples() {
		for _, design := range allDesigns {
			home := renderMockUI(spec, spec.Screens[0].ID, "desktop", design, "n", mockNow)
			enough := len(spec.Screens[0].Items) >= 3
			if got := strings.Contains(home, `data-k="closing"`); got != enough {
				t.Errorf("%s/%s: closing band is %v with %d items", name, design, got, len(spec.Screens[0].Items))
			}
			if enough && countOf(home, `class="lpb"`) != 1 {
				t.Errorf("%s/%s: the band says the action once, as %d buttons", name, design, countOf(home, `class="lpb"`))
			}
			if primaryButtons(home) != 1 {
				t.Errorf("%s/%s: %d primary buttons on the first screen, want the hero's one", name, design, primaryButtons(home))
			}
			if head := home[:strings.Index(home, "<main")]; strings.Contains(head, "<button") {
				t.Errorf("%s/%s: the nav carries a button: its slot is a link to the next screen", name, design)
			}
			if !strings.Contains(home[:strings.Index(home, "<main")], `class="tbr"><a class="link lp-next"`) {
				t.Errorf("%s/%s: the nav has no link to the next screen", name, design)
			}
			for _, s := range spec.Screens[1:] {
				if strings.Contains(renderMockUI(spec, s.ID, "desktop", design, "n", mockNow), `data-k="closing"`) {
					t.Errorf("%s/%s/%s: a later screen repeats the closing band", name, s.ID, design)
				}
			}
		}
	}
	two := landingSpec()
	two.Screens[0].Items = two.Screens[0].Items[:2]
	if doc := renderMockUI(two, "home", "desktop", designBrand, "n", mockNow); strings.Contains(doc, `data-k="closing"`) || strings.Contains(doc, `class="lpb"`) {
		t.Error("two items are not enough to have scrolled past: no closing band")
	}
}

func TestEachFlavourBuildsItsOwnHeroAndFeatureGrid(t *testing.T) {
	doc := func(spec rolecontext.MockUISpec) string {
		return renderMockUI(spec, spec.Screens[0].ID, "desktop", designBrand, "n", mockNow)
	}
	for _, c := range []struct {
		name string
		spec rolecontext.MockUISpec
		want []string
		not  []string
	}{
		{"smooth", physioLanding(), []string{`class="lp-tile"`, `class="lp-cta"`, `countCards3`, `class="idx num">01`, `class="lp-end"`}, []string{`class="lp-art" aria-hidden="true"><i>`, `class="lp-bed"`, `class="lw"`}},
		{"neon", relayLanding(), []string{`class="lp-plate lp-hero"`, `class="lp-map"`, `class="lp-cells"`, `class="lpm"`, `class="lp-plate lp-close"`}, []string{`class="idx num"`, `class="lp-bed"`, `class="lp-strip"`}},
		{"minimal", quillLanding(), []string{`class="lp-art" aria-hidden="true"><i>`, `class="lp-lines"`, `class="lp-strip"`, `class="points story"`, `class="pt st row-toggle"`, `class="lp-pic lp-win"`, `class="lw"`}, []string{`class="idx num"`, `class="lp-plate`}},
		{"cute", loafLanding(), []string{`class="lp-bed"`, `class="lp-vbar"`, `class="lw-prompt"`, `class="lp-strip"`, `data-dense`, `id="lpf-daisy"`, `class="lpm"`}, []string{`class="idx num"`, `class="lp-cells"`, `class="lp-plate`}},
	} {
		d := doc(c.spec)
		for _, want := range c.want {
			if want == "countCards3" {
				if countOf(d, `class="lp-card"`) != 3 {
					t.Errorf("%s: the hero draws %d app cards, want 3", c.name, countOf(d, `class="lp-card"`))
				}
				continue
			}
			if !strings.Contains(d, want) {
				t.Errorf("%s lacks %s", c.name, want)
			}
		}
		for _, not := range c.not {
			if strings.Contains(d, not) {
				t.Errorf("%s draws %s, which belongs to another flavour", c.name, not)
			}
		}
	}
}

func TestTheDrawnProductWindowIsBuiltFromTheScreensOwnItems(t *testing.T) {
	spec := quillLight()
	doc := renderMockUI(spec, "home", "desktop", designBrand, "n", mockNow)
	windows := regexp.MustCompile(`(?s)<div class="lw" data-v="[a-z]+" aria-hidden="true">.*?</div></div></div>`).FindAllString(doc, -1)
	if len(windows) < 3 {
		t.Fatalf("the minimal page draws %d windows for %d items", len(windows), len(spec.Screens[0].Items))
	}
	for i, w := range windows {
		it := spec.Screens[0].Items[i]
		for _, want := range []string{`class="lw-bar"`, `class="lw-side"`, `<li class="on"><i></i><span>` + spec.Screens[0].Items[0].Title + `</span></li>`, esc(it.Title)} {
			if !strings.Contains(w, want) {
				t.Errorf("window %d lacks %q", i, want)
			}
		}
		if strings.Contains(w, "<h1") || strings.Contains(w, "<h2") || strings.Contains(w, "<h3") || strings.Contains(w, "<button") || strings.Contains(w, "<a ") {
			t.Errorf("window %d carries a heading, a button or a link: it is a picture", i)
		}
	}
	kinds := map[string]bool{}
	for _, m := range regexp.MustCompile(`class="lw" data-v="([a-z]+)"`).FindAllStringSubmatch(doc, -1) {
		kinds[m[1]] = true
	}
	if len(kinds) < 3 {
		t.Errorf("a row of windows should not repeat: kinds %v", kinds)
	}
}

func TestTheMinimalFlavourTurnsFourOrMoreItemsIntoCardsAndAlwaysNamesThemInTheWordmarkRow(t *testing.T) {
	spec := quillLight()
	spec.Screens[0].Items = spec.Screens[0].Items[:4]
	four := renderMockUI(spec, "home", "desktop", designBrand, "n", mockNow)
	if strings.Contains(four, `points story`) || countOf(four, `class="pt row-toggle"`) != 4 || countOf(four, `class="lp-pic lp-win"`) != 4 {
		t.Error("four items are four ring cards, each with a window")
	}
	spec.Screens[0].Items = append(spec.Screens[0].Items, lpItem("Fifth", "", ""), lpItem("Sixth", "", ""), lpItem("Seventh", "", ""))
	seven := renderMockUI(spec, "home", "desktop", designBrand, "n", mockNow)
	strip := seven[strings.Index(seven, `class="lp-strip"`):]
	strip = strip[:strings.Index(strip, `</ul>`)]
	if countOf(strip, "<li>") != 6 || !strings.HasPrefix(strip, `class="lp-strip" data-k="strip"><li>`+spec.Screens[0].Items[0].Title) {
		t.Errorf("the wordmark row is the first six titles: %s", strip)
	}
	two := quillLanding()
	two.Screens[0].Items = two.Screens[0].Items[:2]
	if strings.Contains(renderMockUI(two, "home", "desktop", designBrand, "n", mockNow), `class="lp-strip"`) {
		t.Error("two items are not a row of marks")
	}
}

func TestLandingFlavourStylesheetsStaySelfContained(t *testing.T) {
	for name, spec := range landingSamples() {
		for _, design := range allDesigns {
			for _, s := range spec.Screens {
				doc := renderMockUI(spec, s.ID, "desktop", design, "n", mockNow)
				css := styleOf(doc)
				for _, banned := range []string{"url(", "@import", "http:", "https:", "//cdn", "<script src", "<img", "<link", "<iframe"} {
					if strings.Contains(css, banned) || strings.Contains(mainOf(doc), banned) {
						t.Errorf("%s/%s/%s: the page reaches for %q: every landing page is one self-contained document", name, s.ID, design, banned)
					}
				}
				for _, m := range regexp.MustCompile(`--[a-z0-9-]+:(#[^;}]*)`).FindAllStringSubmatch(css, -1) {
					if !regexp.MustCompile(`^#[0-9a-f]{6}$`).MatchString(m[1]) {
						t.Errorf("%s/%s/%s: colour %q did not come through the validated theme", name, s.ID, design, m[1])
					}
				}
			}
		}
	}
}

func TestEveryFlavourKeepsItsTilesAndHuesReadableInEveryPalette(t *testing.T) {
	var1 := regexp.MustCompile(`--([a-z0-9-]+):(#[0-9a-f]{6})`)
	for tn, th := range landingThemes() {
		for _, mood := range rolecontext.MockMoods {
			spec := loafLanding()
			spec.Theme, spec.Mood = th, mood
			for _, design := range allDesigns {
				doc := renderMockUI(spec, "home", "desktop", design, "n", mockNow)
				fl := landingFlavourOfSample(t, doc)
				at := strings.Index(doc, `.app[data-fl="`+string(fl)+`"]{--lm:`)
				if at < 0 {
					t.Fatalf("%s/%s/%s: no palette for %s", tn, mood, design, fl)
				}
				rule := doc[at : at+strings.Index(doc[at:], "}")]
				v := map[string]string{}
				for _, m := range var1.FindAllStringSubmatch(rule, -1) {
					v[m[1]] = m[2]
				}
				root := rootColours(doc)
				id := tn + "/" + mood + "/" + design + "/" + string(fl)
				check := func(what, fg, bg string, min float64) {
					if v[fg] == "" && root[fg] == "" {
						t.Fatalf("%s: no %s", id, fg)
					}
					a, b := v[fg], v[bg]
					if a == "" {
						a = root[fg]
					}
					if b == "" {
						b = root[bg]
					}
					if got := rolecontext.Contrast(a, b); got < min {
						t.Errorf("%s: %s is %.2f:1 (%s on %s), needs %.1f", id, what, got, a, b, min)
					}
				}
				check("muted text", "lm", "bg", 4.5)
				check("primary as a link colour", "lp", "bg", 4.5)
				check("primary as a line mark", "lg", "bg", 3)
				window := func() {
					for i := range 4 {
						n := string(rune('0' + i))
						check("text on window colour "+n, "lw-o"+n, "lw-c"+n, 4.5)
					}
					check("window text", "lw-fg", "lw-bg", 4.5)
					check("window text on its cards", "lw-fg", "lw-card", 4.5)
					check("window muted text on its cards", "lw-dim", "lw-card", 4.5)
				}
				switch fl {
				case flavourSmooth:
					for _, tile := range []string{"t1", "t2", "t3", "plate"} {
						check("text on tile "+tile, "text", tile, 4.5)
					}
				case flavourNeon:
					check("headline on the primary plate", "nfg", "primary", 3)
					if rolecontext.Contrast(v["nfg"], root["primary"]) < 4.5 && !strings.Contains(rule, "--nlede:var(--t-xl)") {
						t.Errorf("%s: the lede on the plate is under 4.5:1 and not large text", id)
					}
					check("pill text on the page colour", "text", "bg", 4.5)
				case flavourMinimal:
					window()
				case flavourCute:
					for _, h := range []string{"h0", "h1", "h2", "h3", "h4", "h5"} {
						check("card text in hue "+h, h, "bg", 4.5)
					}
					check("the giant headline", "lt", "bg", 3)
					check("ink on the cream page", "ink", "cb", 4.5)
					check("ink on the lavender panel", "ink", "panel", 4.5)
					window()
				}
			}
		}
	}
}

func TestLandingCardsAreNeverEmptyAndPricesKeepTheirShape(t *testing.T) {
	for name, spec := range landingSamples() {
		prices := spec.Screens[1]
		if pricedCount(prices.Items) < 2 {
			continue
		}
		doc := renderMockUI(spec, prices.ID, "mobile", designBrand, "n", mockNow)
		if n := countOf(doc, `class="plan row-toggle"`); n != len(prices.Items) {
			t.Errorf("%s: %d plans for %d priced items", name, n, len(prices.Items))
		}
		if primaryButtons(doc) != 0 || strings.Contains(doc, `class="lp-plate lp-hero"`) || strings.Contains(doc, `data-k="hero"`) {
			t.Errorf("%s: a price screen is a heading and its plans; the hero and the one primary button stay on the first screen", name)
		}
	}
}
