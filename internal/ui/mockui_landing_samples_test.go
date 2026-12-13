package ui

import (
	"os"
	"path/filepath"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func lpItem(title, text, meta string) rolecontext.MockItem {
	return rolecontext.MockItem{Title: title, Text: text, Meta: meta}
}

// physioLanding is a calm clinic page: it should draw as the smooth flavour.
func physioLanding() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateLanding, Mood: "calm", Font: "serif", Brand: "Maple Street Physio",
		Theme: sampleTheme("#fbfaf6", "#ffffff", "#17321f", "#4a5d4f", "#2f7d4f", "#4f7f94", "#b45f06"),
		Screens: []rolecontext.MockScreen{
			{ID: "home", Name: "Home", Eyebrow: "Physiotherapy in Leeds", Headline: "Move well again, without the waiting list", Tagline: "Book a first appointment this week with a chartered physiotherapist and leave with a plan you can follow at home.", Cta: "Book an assessment",
				Items: []rolecontext.MockItem{
					lpItem("Same-week appointments", "Most new patients are seen within five working days, in person or by video.", ""),
					lpItem("A plan you can follow", "Every session ends with a written set of exercises and what to expect next.", ""),
					lpItem("One clinician throughout", "You see the same physiotherapist at every visit, so nothing is repeated.", ""),
				}},
			{ID: "prices", Name: "Prices", Eyebrow: "No hidden fees", Headline: "Pay per visit or save with a course", Cta: "Book a visit",
				Items: []rolecontext.MockItem{
					lpItem("Assessment", "Sixty minutes, written plan included", "$65 per visit"),
					lpItem("Follow-up", "Forty-five minutes of treatment", "$55 per visit"),
					lpItem("Course of six", "Six follow-ups, paid in advance", "$270 per course"),
				}},
		},
	}
}

// relayLanding is a punchy developer product with a saturated orange: the neon flavour.
func relayLanding() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateLanding, Mood: "bold", Font: "sans", Brand: "Relay",
		Theme: sampleTheme("#ffffff", "#f6f6f4", "#262626", "#5b5b5b", "#ff5e1f", "#262626", "#f5a524"),
		Screens: []rolecontext.MockScreen{
			{ID: "home", Name: "Overview", Headline: "Ship webhooks that never get lost", Tagline: "Relay queues, retries and replays every event so your customers stop asking where their data went.", Cta: "Start sending for free",
				Items: []rolecontext.MockItem{
					lpItem("Retries with backoff", "Failed deliveries retry for three days on a schedule you can see.", ""),
					lpItem("Replay any event", "Re-send one event or a whole day from the dashboard or the API.", ""),
					lpItem("Signed payloads", "Every request carries a signature your server can verify in one line.", ""),
				}},
			{ID: "pricing", Name: "Pricing", Headline: "Pay for events, not seats", Cta: "Choose a plan",
				Items: []rolecontext.MockItem{
					lpItem("Hobby", "100,000 events a month", "$0 per month"),
					lpItem("Team", "5 million events, 30 days of history", "$49 per month"),
					lpItem("Scale", "50 million events, 90 days of history", "$299 per month"),
					lpItem("Enterprise", "Custom volume and a named engineer", "$1,200 per month"),
				}},
		},
	}
}

// quillLanding is a dark technical page: minimal, dark tokens.
func quillLanding() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateLanding, Mood: "dark", Font: "sans", Brand: "Quill",
		Theme: sampleTheme("#000000", "#0a0a0a", "#ededed", "#a1a1a1", "#3291ff", "#8e4ec6", "#f5a623"),
		Screens: []rolecontext.MockScreen{
			{ID: "home", Name: "Home", Eyebrow: "Version 2 is out", Headline: "Docs that stay true to the code", Tagline: "Quill reads your repository on every push and rewrites the pages that no longer match.", Cta: "Install the app",
				Items: []rolecontext.MockItem{
					lpItem("Reads your repository", "Every public function, flag and route is indexed on each push.", "Python, Go, TypeScript"),
					lpItem("Opens a pull request", "Stale pages are rewritten and proposed to the people who own them.", "Reviewed by you"),
					lpItem("Keeps examples compiling", "Snippets are run in CI so a copy and paste always works.", "Runs on every push"),
				}},
			{ID: "plans", Name: "Plans", Headline: "Free for open source", Cta: "Start a trial",
				Items: []rolecontext.MockItem{
					lpItem("Open source", "Public repositories, unlimited pages", "$0 per month"),
					lpItem("Team", "Private repositories and review rules", "$12 per month"),
				}},
		},
	}
}

// quillLight is the same product on a light page with five things to say: minimal, ring cards.
func quillLight() rolecontext.MockUISpec {
	s := quillLanding()
	s.Brand, s.Mood = "Quill Notes", "techy"
	s.Theme = sampleTheme("#fafafa", "#ffffff", "#171717", "#4d4d4d", "#0072f5", "#7928ca", "#f5a623")
	s.Screens[0].Items = append(s.Screens[0].Items, lpItem("Works in your editor", "A command checks a page against the code before you commit.", "VS Code, Neovim"), lpItem("Speaks your style", "A short glossary keeps names and tone the same on every page.", "Set once"))
	return s
}

// loafLanding is a playful bakery page with six things to say: the cute flavour.
func loafLanding() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateLanding, Mood: "playful", Font: "rounded", Brand: "Little Loaf",
		Theme: sampleTheme("#fff8ef", "#ffffff", "#3b1f12", "#7a5543", "#c2410c", "#0f766e", "#b45309"),
		Screens: []rolecontext.MockScreen{
			{ID: "home", Name: "Bakery", Eyebrow: "Baking since 2019", Headline: "Fresh bread, warm buns and the best birthday cakes in town", Tagline: "Order by Thursday for a Saturday pick-up, or drop in before nine for whatever is still warm.", Cta: "Order for Saturday",
				Items: []rolecontext.MockItem{
					lpItem("Sourdough", "Slow-risen for two days and baked until the crust sings.", ""),
					lpItem("Cinnamon buns", "Soft, sticky and still warm at eight in the morning.", ""),
					lpItem("Birthday cakes", "Three flavours, decorated by hand with your name on top.", ""),
					lpItem("Gluten-free loaf", "Seeded, moist and baked in its own clean oven.", ""),
					lpItem("Weekend boxes", "A dozen mixed pastries for a lazy Sunday.", ""),
					lpItem("Coffee", "Roasted two streets away and poured all day.", ""),
				}},
			{ID: "menu", Name: "Prices", Headline: "Simple prices for every Saturday", Cta: "Order now",
				Items: []rolecontext.MockItem{
					lpItem("Loaf", "Sourdough or seeded", "$6 each"),
					lpItem("Bun box", "Six cinnamon buns", "$14 per box"),
					lpItem("Birthday cake", "Serves twelve", "$48 each"),
				}},
		},
	}
}

// vowsLanding is a wedding site: festive mood on a pale page, two screens, three things.
func vowsLanding() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateLanding, Mood: "festive", Font: "serif", Brand: "Ana & Tom",
		Theme: sampleTheme("#fdf7f4", "#ffffff", "#3d2230", "#6e4a5b", "#be185d", "#7c3aed", "#d97706"),
		Screens: []rolecontext.MockScreen{
			{ID: "home", Name: "Our day", Eyebrow: "14 June 2027, Lisbon", Headline: "We are getting married and want you there", Tagline: "A garden ceremony, a long lunch and dancing until the stars come out.", Cta: "Send your RSVP",
				Items: []rolecontext.MockItem{
					lpItem("Ceremony", "Four o'clock in the garden of the Quinta do Vale.", ""),
					lpItem("Lunch", "Long tables under the olive trees, vegetarian options for everyone.", ""),
					lpItem("Dancing", "A band until midnight, then a playlist until you leave.", ""),
				}},
			{ID: "rsvp", Name: "RSVP", Headline: "Will you join us?", Cta: "Send reply",
				Items: []rolecontext.MockItem{lpItem("Your name", "", "Full name"), lpItem("Guests", "", "How many of you"), lpItem("Dietary needs", "Anything we should know", "")}},
		},
	}
}

// tangleLanding is an automation product on a cream page with one purple ink: the cute flavour, drawn after tines.com.
func tangleLanding() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateLanding, Mood: "playful", Font: "sans", Brand: "Tangle",
		Theme: sampleTheme("#fcf9f5", "#ffffff", "#2b1d57", "#5d4f86", "#714bd0", "#0b8a5f", "#d9610f"),
		Screens: []rolecontext.MockScreen{
			{ID: "home", Name: "Product", Layout: "list", Eyebrow: "Watch the series", Headline: "Everyone has an idea. Now give them somewhere to ship it.", Tagline: "Workflows, agents and approvals, in one calm workspace for every team in the company.", Cta: "Book a demo",
				Items: []rolecontext.MockItem{
					lpItem("Build", "Describe what you need, then build, test and refine it with a teammate.", "Workflow builder"),
					lpItem("Deploy", "Connect what you build to the systems and data it needs, with credentials protected.", "Secure connectivity"),
					lpItem("Operate", "Know what is live, who is accountable and where to improve.", "Governance and monitoring"),
					lpItem("Connectors", "Slack, Jira, Okta and a hundred more, ready to use.", "Open library"),
					lpItem("Approvals", "A person signs off before anything risky runs.", "Human in the loop"),
					lpItem("Audit trail", "Every run is kept, searchable and exportable.", "Always on"),
				}},
			{ID: "pricing", Name: "Pricing", Layout: "list", Headline: "Start free, pay when teams join", Cta: "Start free",
				Items: []rolecontext.MockItem{
					lpItem("Starter", "One team, ten workflows", "$0 per month"),
					lpItem("Team", "Unlimited workflows and approvals", "$199 per month"),
					lpItem("Company", "Single sign-on and audit export", "$899 per month"),
				}},
		},
	}
}

func landingSamples() map[string]rolecontext.MockUISpec {
	return map[string]rolecontext.MockUISpec{"physio": physioLanding(), "relay": relayLanding(), "quill": quillLanding(), "quill-light": quillLight(), "loaf": loafLanding(), "tangle": tangleLanding(), "vows": vowsLanding()}
}

func TestWriteLandingSamples(t *testing.T) {
	dir := os.Getenv("T12_MOCK_HTML_DIR")
	if dir == "" {
		t.Skip("T12_MOCK_HTML_DIR names the folder the sample pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, spec := range landingSamples() {
		for _, s := range spec.Screens {
			for _, design := range []string{designCircuit, designPaddock, designBrand} {
				for _, device := range []string{"desktop", "tablet", "mobile"} {
					doc := renderDrawnMockUI(spec, s.ID, device, design, "n", mockNow)
					if err := os.WriteFile(filepath.Join(dir, "landing-"+name+"__"+s.ID+"__"+design+"__"+device+".html"), []byte(doc), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}

// landingThemes are palettes a person might choose: pastel, dark, a yellow primary on white, greys, neon on black.
func landingThemes() map[string]rolecontext.MockTheme {
	return map[string]rolecontext.MockTheme{
		"pastel":   sampleTheme("#fdf2f8", "#ffffff", "#4a044e", "#86198f", "#c026d3", "#0891b2", "#ea580c"),
		"navy":     sampleTheme("#0b1220", "#131c2e", "#e6edf7", "#9fb0c8", "#38bdf8", "#a78bfa", "#fbbf24"),
		"yellow":   sampleTheme("#ffffff", "#f5f5f4", "#1c1917", "#57534e", "#facc15", "#1c1917", "#f97316"),
		"mono":     sampleTheme("#ffffff", "#f4f4f5", "#18181b", "#52525b", "#18181b", "#71717a", "#a1a1aa"),
		"neongrn":  sampleTheme("#050505", "#101010", "#f4f4f4", "#a3a3a3", "#22ff88", "#ff2bd6", "#ffe600"),
		"forest":   sampleTheme("#f3f7f2", "#ffffff", "#14301f", "#3f5b49", "#166534", "#0f766e", "#a16207"),
		"sand":     sampleTheme("#f6efe4", "#fffaf2", "#3a2a1a", "#6b5a47", "#b45309", "#92400e", "#be123c"),
		"slate":    sampleTheme("#f8fafc", "#ffffff", "#0f172a", "#475569", "#64748b", "#94a3b8", "#cbd5e1"),
		"red":      sampleTheme("#fff7f7", "#ffffff", "#2b0a0a", "#6b2c2c", "#dc2626", "#7f1d1d", "#f59e0b"),
		"midnight": sampleTheme("#1a1033", "#25194a", "#f5f0ff", "#b9a8e6", "#a855f7", "#f472b6", "#facc15"),
		"charcoal": sampleTheme("#262626", "#303030", "#fafafa", "#bdbdbd", "#ff6a3d", "#ffd166", "#06d6a0"),
		"ice":      sampleTheme("#eef6fb", "#ffffff", "#0b2540", "#3b5a78", "#2563eb", "#0ea5e9", "#d97706"),
	}
}

// landingStress draws the loaf page in many palettes and every mood, so a browser can check each flavour keeps its text readable.
func TestWriteLandingStress(t *testing.T) {
	dir := os.Getenv("T12_MOCK_STRESS_DIR")
	if dir == "" {
		t.Skip("T12_MOCK_STRESS_DIR names the folder the stress pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	themes := landingThemes()
	for tn, th := range themes {
		for _, mood := range rolecontext.MockMoods {
			for _, n := range []int{3, 6} {
				spec := loafLanding()
				spec.Theme, spec.Mood = th, mood
				spec.Screens[0].Items = spec.Screens[0].Items[:n]
				for _, s := range spec.Screens {
					for _, design := range []string{designCircuit, designBrand} {
						for _, device := range []string{"desktop", "tablet", "mobile"} {
							doc := renderDrawnMockUI(spec, s.ID, device, design, "n", mockNow)
							name := tn + "-" + mood + "-" + string(rune('0'+n)) + "__" + s.ID + "__" + design + "__" + device + ".html"
							if err := os.WriteFile(filepath.Join(dir, name), []byte(doc), 0o644); err != nil {
								t.Fatal(err)
							}
						}
					}
				}
			}
		}
	}
}

// TestWriteLandingEdges draws the awkward shapes of a spec (long words, no items, many items, no tagline, no action) in every flavour.
func TestWriteLandingEdges(t *testing.T) {
	dir := os.Getenv("T12_MOCK_EDGE_DIR")
	if dir == "" {
		t.Skip("T12_MOCK_EDGE_DIR names the folder the edge pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	long := "Pneumonoultramicroscopicsilicovolcanoconiosis-appointments-and-more"
	shapes := map[string]func(s *rolecontext.MockUISpec){
		"long": func(s *rolecontext.MockUISpec) {
			s.Brand = "Maple Street Physiotherapy and Wellbeing Co"
			s.Screens[0].Headline = "Physiotherapy-without-the-waiting-" + long
			s.Screens[0].Cta = "Book your very first assessment appointment with us today"
			s.Screens[0].Eyebrow = "Physiotherapy in the heart of Leeds city centre since 1998"
		},
		"none": func(s *rolecontext.MockUISpec) { s.Screens[0].Items = nil; s.Screens[1].Items = nil },
		"many": func(s *rolecontext.MockUISpec) {
			s.Screens[0].Items = append(s.Screens[0].Items, s.Screens[0].Items...)
			s.Screens[0].Items = append(s.Screens[0].Items, s.Screens[0].Items[:5]...)
		},
		"bare": func(s *rolecontext.MockUISpec) {
			s.Screens[0].Tagline, s.Screens[0].Eyebrow, s.Screens[0].Cta = "", "", ""
			s.Screens = s.Screens[:1]
		},
		"longnav": func(s *rolecontext.MockUISpec) {
			s.Screens[1].Name = "Prices and packages for every course of treatment"
			s.Screens[1].Headline = long
		},
	}
	for sn, shape := range shapes {
		for _, base := range []string{"physio", "relay", "quill-light", "loaf"} {
			spec := landingSamples()[base]
			spec.Screens = append([]rolecontext.MockScreen(nil), spec.Screens...)
			shape(&spec)
			for _, s := range spec.Screens {
				for _, device := range []string{"desktop", "tablet", "mobile"} {
					doc := renderDrawnMockUI(spec, s.ID, device, designBrand, "n", mockNow)
					if err := os.WriteFile(filepath.Join(dir, sn+"-"+base+"__"+s.ID+"__"+device+".html"), []byte(doc), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}
