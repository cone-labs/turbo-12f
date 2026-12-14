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

// smoothLandings are the landing samples whose mood and colours pick the calm flavour, the one landing page still drawn.
func smoothLandings() map[string]rolecontext.MockUISpec {
	out := map[string]rolecontext.MockUISpec{}
	for name, spec := range landingSamples() {
		if landingFlavourOf(spec) == flavourSmooth {
			out[name] = spec
		}
	}
	return out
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

// Only the calm landing is drawn here; every other flavour is a page of a real website.
func TestOnlyTheCalmLandingIsDrawnAndEveryOtherFlavourIsAWebsitePage(t *testing.T) {
	if len(smoothLandings()) == 0 {
		t.Fatal("no landing sample takes the calm flavour")
	}
	for name, spec := range landingSamples() {
		want := landingFlavourOf(spec)
		for _, s := range spec.Screens {
			for _, design := range allDesigns {
				doc := renderMockUI(spec, s.ID, "desktop", design, "n", mockNow)
				drawn := strings.Contains(doc, `data-layout="landing"`)
				if drawn != (want == flavourSmooth) {
					t.Errorf("%s/%s/%s: the %s flavour is drawn=%v", name, s.ID, design, want, drawn)
					continue
				}
				if drawn {
					if got := landingFlavourOfSample(t, doc); got != want {
						t.Errorf("%s/%s/%s: drew %s, the brief is %s", name, s.ID, design, got, want)
					}
				} else if !strings.Contains(doc, "--mk-primary:") {
					t.Errorf("%s/%s/%s: neither drawn nor a site template", name, s.ID, design)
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
	for name, spec := range smoothLandings() {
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
	two := physioLanding()
	two.Screens[0].Items = two.Screens[0].Items[:2]
	if doc := renderMockUI(two, "home", "desktop", designBrand, "n", mockNow); strings.Contains(doc, `data-k="closing"`) || strings.Contains(doc, `class="lpb"`) {
		t.Error("two items are not enough to have scrolled past: no closing band")
	}
}

func TestTheCalmLandingBuildsItsHeroAndFeatureGrid(t *testing.T) {
	d := renderMockUI(physioLanding(), "home", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{`class="lp-tile"`, `class="lp-cta"`, `class="idx num">01`, `class="lp-end"`, `class="lp-strip"`} {
		if !strings.Contains(d, want) {
			t.Errorf("the calm landing lacks %s", want)
		}
	}
	if n := countOf(d, `class="lp-card"`); n != 3 {
		t.Errorf("the hero draws %d app cards, want 3", n)
	}
}

func TestTheCalmLandingStaysOneSelfContainedDocument(t *testing.T) {
	for name, spec := range smoothLandings() {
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

func TestTheCalmLandingKeepsItsTilesReadableInEveryPalette(t *testing.T) {
	var1 := regexp.MustCompile(`--([a-z0-9-]+):(#[0-9a-f]{6})`)
	for tn, th := range landingThemes() {
		for _, mood := range []string{"calm", "elegant", "warm", ""} {
			spec := physioLanding()
			spec.Theme, spec.Mood = th, mood
			if landingFlavourOf(spec) != flavourSmooth {
				continue
			}
			for _, design := range allDesigns {
				doc := renderMockUI(spec, "home", "desktop", design, "n", mockNow)
				at := strings.Index(doc, `.app[data-fl="smooth"]{--lm:`)
				if at < 0 {
					t.Fatalf("%s/%s/%s: no palette for the calm landing", tn, mood, design)
				}
				rule := doc[at : at+strings.Index(doc[at:], "}")]
				v := map[string]string{}
				for _, m := range var1.FindAllStringSubmatch(rule, -1) {
					v[m[1]] = m[2]
				}
				root := rootColours(doc)
				id := tn + "/" + mood + "/" + design
				check := func(what, fg, bg string, min float64) {
					a, b := v[fg], v[bg]
					if a == "" {
						a = root[fg]
					}
					if b == "" {
						b = root[bg]
					}
					if a == "" || b == "" {
						t.Fatalf("%s: no %s", id, what)
					}
					if got := rolecontext.Contrast(a, b); got < min {
						t.Errorf("%s: %s is %.2f:1 (%s on %s), needs %.1f", id, what, got, a, b, min)
					}
				}
				check("muted text", "lm", "bg", 4.5)
				check("primary as a link colour", "lp", "bg", 4.5)
				check("primary as a line mark", "lg", "bg", 3)
				for _, tile := range []string{"t1", "t2", "t3", "plate"} {
					check("text on tile "+tile, "text", tile, 4.5)
				}
			}
		}
	}
}

func TestTheCalmLandingPricesKeepTheirShape(t *testing.T) {
	for name, spec := range smoothLandings() {
		prices := spec.Screens[1]
		if pricedCount(prices.Items) < 2 {
			continue
		}
		doc := renderMockUI(spec, prices.ID, "mobile", designBrand, "n", mockNow)
		if n := countOf(doc, `class="plan row-toggle"`); n != len(prices.Items) {
			t.Errorf("%s: %d plans for %d priced items", name, n, len(prices.Items))
		}
		if primaryButtons(doc) != 0 || strings.Contains(doc, `data-k="hero"`) {
			t.Errorf("%s: a price screen is a heading and its plans; the hero and the one primary button stay on the first screen", name)
		}
	}
}
