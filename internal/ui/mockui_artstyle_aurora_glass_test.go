package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// auroraPalettes are dark project palettes of every temperature the style meets: the sky takes its hue from the background and the
// spheres and ribbons from the three colours, so each must still read as a night sky with three distinct lights.
func auroraPalettes() map[string]rolecontext.MockTheme {
	return map[string]rolecontext.MockTheme{
		"proof":     sampleTheme("#0a0e1d", "#161b32", "#f5f7ff", "#bcc4e0", "#9b8cff", "#2ed3c6", "#ff74b8"),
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

// auroraOtherSpecs are three more invented projects and a stress case, so the style is judged on more than the bakery: a wedding (names,
// a place, a timetable and a reply form), a design studio (long headline, prices), a budget app (a list, a chart, settings) and a shop and
// a landing page whose words are as long as a real brief can make them.
func auroraOtherSpecs(th rolecontext.MockTheme) map[string]rolecontext.MockUISpec {
	mk := func(template, brand string, screens ...rolecontext.MockScreen) rolecontext.MockUISpec {
		return rolecontext.MockUISpec{Template: template, Mood: "elegant", Font: "serif", Brand: brand, Theme: th, Screens: screens}
	}
	return map[string]rolecontext.MockUISpec{
		"wedding": mk(rolecontext.TemplateCountdown, "Ana & Tom",
			rolecontext.MockScreen{ID: "home", Name: "Wedding", Eyebrow: "We are getting married", Headline: "Ana & Tom", Tagline: "Quinta do Lago, Algarve", Cta: "RSVP", Target: "2027-06-12T16:00:00",
				Items: []rolecontext.MockItem{it("Ceremony", "In the olive grove", "16:00"), it("Drinks", "On the terrace", "17:30"), it("Dinner", "Long tables under the pines", "19:00"), it("Dancing", "Until the band gives up", "21:30")}},
			rolecontext.MockScreen{ID: "rsvp", Name: "RSVP", Headline: "Will you come?", Tagline: "Reply before the first of May.", Cta: "Send reply", Layout: "form",
				Items: []rolecontext.MockItem{it("Name", "", "Maria Santos"), it("Guests", "", "2"), it("Dietary needs", "Anything the kitchen should know", "")}}),
		"studio": mk(rolecontext.TemplateLanding, "Northlight Studio",
			rolecontext.MockScreen{ID: "home", Name: "Studio", Eyebrow: "Brand and web studio in Bristol", Headline: "We design identities that last longer than the launch", Tagline: "Strategy, identity and websites for independent makers.", Cta: "Start a project",
				Items: []rolecontext.MockItem{it("Strategy", "Two weeks of listening before a single logo.", ""), it("Identity", "A mark, a palette and a voice you can run for ten years.", ""), it("Web", "Fast, accessible sites you can edit yourself.", ""), it("Print", "Cards, menus and packaging, printed locally.", "")}},
			rolecontext.MockScreen{ID: "plans", Name: "Work with us", Headline: "Three ways to start", Tagline: "Fixed prices, no surprises.", Cta: "Book a call",
				Items: []rolecontext.MockItem{it("Sprint", "Five days, one problem", "£4,200"), it("Identity", "Name, mark, palette and guidelines", "£9,800"), it("Retainer", "A designer on call each month", "£2,400 per month")}}),
		"budget": mk(rolecontext.TemplateDashboard, "Ledger",
			rolecontext.MockScreen{ID: "spend", Name: "Spending", Eyebrow: "December", Headline: "Where the money went", Tagline: "You are 12% under last month.", Cta: "Add expense", Layout: "list",
				Items: []rolecontext.MockItem{it("Rent", "Standing order", "Done"), it("Groceries", "Corner shop and market", "Done"), it("Electricity", "Bill is due on Friday", "Waiting for payment"), it("Train pass", "Renewal missed", "Overdue")}},
			rolecontext.MockScreen{ID: "cats", Name: "Categories", Headline: "Spent against budget", Layout: "chart",
				Items: []rolecontext.MockItem{it("Housing", "", "820 / 900"), it("Food", "", "310 / 400"), it("Travel", "", "190 / 150"), it("Fun", "", "60 / 200")}},
			rolecontext.MockScreen{ID: "set", Name: "Settings", Headline: "Settings", Layout: "settings",
				Items: []rolecontext.MockItem{it("Currency", "", "Pound sterling"), it("Monthly reminder", "", "On"), it("Export", "A CSV of every month", "")}}),
		"long-shop": mk(rolecontext.TemplateEcommerce, "The Extraordinarily Long-Named Artisanal Preserves and Pickles Company of Little Wittering",
			rolecontext.MockScreen{ID: "products", Name: "Preserves", Eyebrow: "Free delivery on orders over forty pounds within the United Kingdom mainland", Headline: "Small-batch jams, chutneys and pickles made from the surplus of three neighbouring orchards", Tagline: "Every jar is numbered and every batch is written down in a notebook that has not left the kitchen since 1987.", Cta: "Open the basket",
				Items: []rolecontext.MockItem{
					it("Bramley apple and blackberry preserve with a hint of clove", "Thick, dark and not too sweet", "£6.50"), it("Spiced plum chutney", "For cheese, cold meats and sandwiches", "£5.00"),
					it("Pickled red cabbage with caraway", "Crisp, sharp and bright", "£4.50"), it("Seville orange marmalade, thick cut", "January only", "£7.00"),
					it("Damson gin jelly", "A spoonful on the roast", "£6.00"), it("Tomato and chilli relish", "Medium heat", "£5.50")}},
			rolecontext.MockScreen{ID: "cart", Name: "Basket", Headline: "Your basket", Cta: "Check out",
				Items: []rolecontext.MockItem{it("Spiced plum chutney", "2 jars", "£10.00"), it("Damson gin jelly", "1 jar", "£6.00")}}),
		"long-landing": mk(rolecontext.TemplateLanding, "Hu",
			rolecontext.MockScreen{ID: "home", Name: "Home", Headline: "Supercalifragilisticexpialidocious infrastructure for teams that ship internationalisation-ready software every single week", Cta: "Begin the onboarding conversation with our solutions team today",
				Items: []rolecontext.MockItem{it("Fast", "Under a second.", "")}}),
	}
}

// TestWriteAuroraSamples draws every screen of every template in every dark palette, for the browser audit.
func TestWriteAuroraSamples(t *testing.T) {
	dir := os.Getenv("T12_AURORA_DIR")
	if dir == "" {
		t.Skip("T12_AURORA_DIR names the folder the aurora pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, th := range auroraPalettes() {
		if name == "proof" || name == "neongrn" || name == "mono" || name == "bakery" {
			for kind, spec := range auroraOtherSpecs(th) {
				spec.Style = "aurora-glass"
				if err := rolecontext.CheckMockStyle(spec); err != nil {
					t.Fatalf("%s/%s: %v", name, kind, err)
				}
				for _, s := range spec.Screens {
					for _, device := range []string{"desktop", "mobile"} {
						doc := renderMockUI(spec, s.ID, device, designBrand, "n", mockNow)
						file := name + "@" + kind + "__" + spec.Template + "__" + s.ID + "__" + device + ".html"
						if err := os.WriteFile(filepath.Join(dir, file), []byte(doc), 0o644); err != nil {
							t.Fatal(err)
						}
					}
				}
			}
		}
		for _, template := range styleTemplates {
			spec := withStyle(styleSpecsIn(th)[template], "aurora-glass")
			if err := rolecontext.CheckMockStyle(spec); err != nil {
				t.Fatalf("%s/%s: %v", name, template, err)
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

// everyAuroraPalette is the dark palettes above plus every landing sample (light ones too: the tokens must hold on any theme, even though
// the validator only sends this style a dark one) and two corner cases.
func everyAuroraPalette() map[string]rolecontext.MockTheme {
	all := auroraPalettes()
	for name, th := range landingThemes() {
		all["landing-"+name] = th
	}
	all["project"] = styleTheme
	all["near-ink"] = sampleTheme("#ffffff", "#f4f4f4", "#767676", "#999999", "#aaaaaa", "#bbbbbb", "#cccccc")
	all["dark-low"] = sampleTheme("#101010", "#181818", "#707070", "#505050", "#303030", "#404040", "#505050")
	return all
}

// compositeOver is the colour a panel of tint alpha shows over a backdrop: the glass over the body of a sphere.
func compositeOver(glass, backdrop string, alpha float64) string { return mix(backdrop, glass, alpha) }

func TestAuroraTokensHoldTheirPairsAndTheNightSkyOnEveryPalette(t *testing.T) {
	for name, th := range everyAuroraPalette() {
		tok := auroraTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if tok.vars() != auroraTokens(safeTheme(th)).vars() {
			t.Errorf("%s: the same palette gives different variables", name)
		}
		if rolecontext.MockGroundOf(tok.Bg) != rolecontext.GroundDark {
			t.Errorf("%s: the sky %s is not a dark ground", name, tok.Bg)
		}
		for _, ground := range []string{tok.Bg, tok.Surface, tok.Extra["glass"], tok.Extra["row"]} {
			if c := rolecontext.Contrast(tok.Ink, ground); c < 7 {
				t.Errorf("%s: ink on %s is %.1f:1", name, ground, c)
			}
		}
		// Muted holds 7:1 on the sky and the solid panel, which is what keeps it at 4.5:1 and better where a ribbon lifts the sky.
		for _, ground := range []string{tok.Bg, tok.Surface} {
			if c := rolecontext.Contrast(tok.Muted, ground); c < 7 {
				t.Errorf("%s: muted on %s is %.1f:1", name, ground, c)
			}
		}
		// The action is a gradient from the first light to the second, and the dark label reads on both ends.
		for _, light := range []string{tok.A1, tok.A2, tok.A3} {
			if c := rolecontext.Contrast(tok.OnAction, light); c < 4.5 {
				t.Errorf("%s: the label %s on the light %s is %.2f:1", name, tok.OnAction, light, c)
			}
		}
		// Copy on a panel over the body of a sphere: the glass at its .74 tint over each sphere's mid tone still holds ink at 7:1 and muted at 4.5:1.
		for _, n := range []string{"1", "2", "3"} {
			over := compositeOver(tok.Extra["glass"], tok.Extra["s"+n], .74)
			if c := rolecontext.Contrast(tok.Ink, over); c < 7 {
				t.Errorf("%s: ink on glass over sphere %s is %.2f:1", name, n, c)
			}
			if c := rolecontext.Contrast(tok.Muted, over); c < 4.5 {
				t.Errorf("%s: muted on glass over sphere %s is %.2f:1", name, n, c)
			}
		}
		// Three distinct lights: a sky of one hue is no aurora.
		var hues [3]float64
		for i, hex := range []string{tok.Extra["s1"], tok.Extra["s2"], tok.Extra["s3"]} {
			h, _, _ := hslOf(hex)
			hues[i] = h * 360
		}
		for i := range hues {
			for j := i + 1; j < len(hues); j++ {
				if gap := auroraHueGap(hues[i], hues[j]); gap < 40 {
					t.Errorf("%s: spheres %d and %d are %.0f degrees apart", name, i+1, j+1, gap)
				}
			}
		}
	}
}

func TestAuroraHueGapWrapsAroundTheWheel(t *testing.T) {
	for _, c := range []struct{ a, b, want float64 }{{10, 350, 20}, {0, 180, 180}, {90, 90, 0}, {350, 10, 20}, {120, 300, 180}} {
		if got := auroraHueGap(c.a, c.b); got != c.want {
			t.Errorf("auroraHueGap(%v,%v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
	// A background that is a plain violet pulls the sky no more than 30 degrees from the night blue.
	for _, h := range []float64{0, 60, 120, 180, 232, 300, 359} {
		if d := auroraHueGap(auroraSkyHue(h), 232); d > 30.0001 {
			t.Errorf("the sky for a project hue %v is %.0f degrees from the night", h, d)
		}
	}
}

// TestTheHeroTicketSaysOnlyWhatTheScreenSays holds the hero to the rule that the style changes no word: every line of the ticket and the
// chip is a piece of the screen's own text, on every template that draws one and with and without items.
func TestTheHeroTicketSaysOnlyWhatTheScreenSays(t *testing.T) {
	for _, template := range []string{rolecontext.TemplateLanding} {
		for _, mutate := range []func(*rolecontext.MockScreen){
			func(*rolecontext.MockScreen) {},
			func(s *rolecontext.MockScreen) { s.Eyebrow = "" },
			func(s *rolecontext.MockScreen) { s.Items = s.Items[:1] },
			func(s *rolecontext.MockScreen) { s.Items = nil },
			func(s *rolecontext.MockScreen) { s.Items[0].Meta = "$9 per week" },
		} {
			spec := withStyle(styleSpecsIn(auroraPalettes()["proof"])[template], "aurora-glass")
			spec.Screens = append([]rolecontext.MockScreen(nil), spec.Screens...)
			spec.Screens[0].Items = append([]rolecontext.MockItem(nil), spec.Screens[0].Items...)
			mutate(&spec.Screens[0])
			c := &mockCtx{spec: styleOnPage(spec), scr: spec.Screens[0], device: "desktop", now: mockNow}
			words := []string{spec.Brand, spec.Screens[0].Eyebrow, spec.Screens[0].Headline, spec.Screens[0].Tagline, spec.Screens[0].Cta}
			for _, it := range spec.Screens[0].Items {
				words = append(words, it.Title, it.Text, it.Meta)
			}
			f := auroraFactsOf(c)
			for _, line := range []string{f.Key, f.Big, f.Label, f.Value, f.Chip} {
				found := line == ""
				for _, w := range words {
					found = found || strings.Contains(w, line)
				}
				if !found {
					t.Errorf("the ticket says %q, which is nowhere on the screen", line)
				}
			}
		}
	}
}

func TestAuroraGlassKeepsItsTintAndItsFallbacks(t *testing.T) {
	css := auroraCSS(nil)
	m := regexp.MustCompile(`--st-glassbg:color-mix\(in oklab,var\(--st-glass\) (\d+)%`).FindStringSubmatch(css)
	if m == nil {
		t.Fatal("the glass tint is not declared")
	}
	if atoi(m[1]) < 74 {
		t.Errorf("the glass tint is %s%%: under 74%% copy over a sphere drops under 4.5:1", m[1])
	}
	for _, want := range []string{"@supports not (backdrop-filter:blur(1px))", "prefers-reduced-transparency:reduce", "prefers-reduced-motion:no-preference"} {
		if !strings.Contains(css, want) {
			t.Errorf("the stylesheet lacks %s", want)
		}
	}
	if n := strings.Count(css, "backdrop-filter:blur(22px)"); n == 0 {
		t.Error("no panel blurs what is behind it")
	}
	// The drift is a one-shot settle of at most five seconds that ends in the resting state (WCAG 2.2.2: nothing starts by itself and goes on).
	if strings.Contains(css, "infinite") {
		t.Error("an animation loops forever")
	}
	for _, m := range regexp.MustCompile(`animation:st-drift-[ab] ([\d.]+)s`).FindAllStringSubmatch(css, -1) {
		var sec float64
		fmt.Sscanf(m[1], "%g", &sec)
		if sec > 5 {
			t.Errorf("the ribbon drift runs %.1fs", sec)
		}
	}
	// Nothing but the drift moves, and it moves only the ribbons.
	for _, m := range regexp.MustCompile(`animation:\s*([^;}]+)`).FindAllStringSubmatch(css, -1) {
		if m[1] != "none" && !strings.Contains(m[1], "st-drift") {
			t.Errorf("an animation other than the ribbon drift: %s", m[1])
		}
	}
}
