package ui

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// styleTheme is the project's own palette the samples start from: cream, ink, caramel.
var styleTheme = sampleTheme("#f7f0e3", "#fffaf0", "#2a1d12", "#6a5846", "#b4531a", "#6f4a2a", "#d99a1e")

func it(title, text, meta string) rolecontext.MockItem {
	return rolecontext.MockItem{Title: title, Text: text, Meta: meta}
}

// styleSpecs is one invented bakery drawn in every template, with realistic copy and every screen kind the templates draw, so a style
// is judged on what a person would really see. The key is the template.
func styleSpecs() map[string]rolecontext.MockUISpec { return styleSpecsIn(styleTheme) }

func styleSpecsIn(th rolecontext.MockTheme) map[string]rolecontext.MockUISpec {
	const brand = "Marlowe Bakehouse"
	mk := func(template, mood, font string, screens ...rolecontext.MockScreen) rolecontext.MockUISpec {
		return rolecontext.MockUISpec{Template: template, Mood: mood, Font: font, Brand: brand, Theme: th, Screens: screens}
	}
	return map[string]rolecontext.MockUISpec{
		rolecontext.TemplateLanding: mk(rolecontext.TemplateLanding, "warm", "serif",
			rolecontext.MockScreen{ID: "home", Name: "Home", Eyebrow: "Baked in Leith since 2014", Headline: "Slow bread for a long Saturday", Tagline: "Sourdough, rye and laminated pastry, fermented for two days and baked before sunrise.", Cta: "Order for Saturday",
				Items: []rolecontext.MockItem{
					it("Two-day ferment", "Every loaf rests in the cold for 40 hours, which is where the flavour comes from.", ""),
					it("Local flour", "Stone-milled in Fife by a family we have known for ten years.", ""),
					it("Saturday pickup", "Order by Thursday and collect warm from the counter between 8 and 11.", ""),
					it("Bread subscription", "A loaf a week, held for you, paused when you travel.", ""),
				}},
			rolecontext.MockScreen{ID: "plans", Name: "Plans", Headline: "A loaf a week, or three", Tagline: "Pick how much bread your house needs.", Cta: "Start a plan",
				Items: []rolecontext.MockItem{
					it("Single", "One country loaf every Saturday", "$9 per week"),
					it("Household", "Two loaves and a pastry box", "$24 per week"),
					it("Table", "Four loaves, pastry and rolls for guests", "$46 per week"),
				}}),
		rolecontext.TemplateEcommerce: mk(rolecontext.TemplateEcommerce, "warm", "serif",
			rolecontext.MockScreen{ID: "products", Name: "Bakes", Eyebrow: "Free pickup over $20", Headline: "Fresh from the oven", Tagline: "Order by 6pm for the next morning.", Cta: "View cart",
				Items: []rolecontext.MockItem{
					it("Country sourdough", "Long ferment, crisp crust, open crumb", "$8"),
					it("Butter croissant", "Laminated by hand with six folds", "$4"),
					it("Seeded rye", "Dense, sweet and dark with toasted seeds", "$9"),
					it("Pear galette", "Orchard pears and brown butter", "$14"),
					it("Cardamom bun", "Swedish style with pearl sugar", "$5"),
					it("Seeded baguette", "Baked twice a day", "$6"),
				}},
			rolecontext.MockScreen{ID: "product", Name: "Product", Eyebrow: "Bread", Headline: "Country sourdough", Tagline: "A slow-fermented loaf with an open crumb and a crackling crust, baked every morning before seven.", Cta: "Add to cart",
				Items: []rolecontext.MockItem{
					it("Price", "", "$8"), it("Weight", "800 g", ""), it("Ingredients", "Flour, water, salt, sourdough starter", ""), it("Pickup", "Ready from 7:30 tomorrow", ""),
				}},
			rolecontext.MockScreen{ID: "cart", Name: "Cart", Headline: "Your cart", Cta: "Check out",
				Items: []rolecontext.MockItem{
					it("Country sourdough", "1 loaf", "$8"), it("Butter croissant", "2 pieces", "$8"), it("Pear galette", "1 tart", "$14"),
				}}),
		rolecontext.TemplateCountdown: mk(rolecontext.TemplateCountdown, "festive", "display",
			rolecontext.MockScreen{ID: "home", Name: "Supper", Eyebrow: "Harvest supper at the bakehouse", Headline: "The long table", Tagline: "Seventy seats, one loaf per guest, and the oven door open.", Cta: "Reserve a seat", Target: "2027-10-02T18:30:00",
				Items: []rolecontext.MockItem{
					it("Doors", "Warm cider by the oven", "18:30"),
					it("First course", "Bread, butter and the three soups", "19:15"),
					it("The big roast", "Squash, barley and bone-in pork", "20:15"),
					it("Pudding", "Pear galette with cream", "21:30"),
				}},
			rolecontext.MockScreen{ID: "rsvp", Name: "Reserve", Headline: "Reserve your seat", Tagline: "Tell us who is coming.", Cta: "Send reservation", Layout: "form",
				Items: []rolecontext.MockItem{it("Name", "", "Ana Silva"), it("Seats", "", "2"), it("Allergies", "Anything the kitchen should know", "")}}),
		rolecontext.TemplateBlog: mk(rolecontext.TemplateBlog, "elegant", "serif",
			rolecontext.MockScreen{ID: "home", Name: "Notes", Eyebrow: "Notes from the oven", Headline: "What the dough told us this autumn", Tagline: "Recipes, mistakes and the odd argument about hydration.", Cta: "Read the latest", Layout: "list",
				Items: []rolecontext.MockItem{
					it("The Morning Sourdough", "How we adjust hydration when the autumn rain rolls in.", "28 Nov · 4 min read"),
					it("A weekend of croissants", "Cold butter, patient folds, and a crisp honey glaze.", "24 Nov · 3 min read"),
					it("Pear galette, twice", "Roasting orchard pears with thyme and brown butter.", "19 Nov · 5 min read"),
					it("Why we stopped selling bagels", "A short story about a bad oven and a good decision.", "12 Nov · 6 min read"),
					it("Rye, slowly", "Testing stone-milled rye in the country loaf.", "05 Nov · 4 min read"),
					it("Flour from Fife", "A visit to the mill that grows our wheat.", "29 Oct · 7 min read"),
				}},
			rolecontext.MockScreen{ID: "post", Name: "Post", Eyebrow: "28 Nov · Sourdough", Headline: "The Morning Sourdough", Cta: "Post comment", Layout: "detail",
				Tagline: "Autumn rain changes the dough overnight. Here is how we adjust the water, the salt and the patience.",
				Items:   []rolecontext.MockItem{it("Maya", "Tried this hydration this morning and the crust sang.", "Approved")}}),
		rolecontext.TemplatePortfolio: mk(rolecontext.TemplatePortfolio, "elegant", "serif",
			rolecontext.MockScreen{ID: "work", Name: "Work", Eyebrow: "Catering and collaborations", Headline: "Bread for rooms where people gather", Tagline: "A few of the tables, weddings and cafes we have baked for.", Cta: "Book the bakehouse", Layout: "list",
				Items: []rolecontext.MockItem{
					it("Harbour weddings", "Three-tier loaf towers for forty guests", "2026"),
					it("Corner Cafe supply", "Daily bread for a neighbourhood cafe", "2025"),
					it("The long table", "A supper club, monthly, seventy seats", "2025"),
					it("Studio lunches", "Fresh rolls for a design studio", "2024"),
				}},
			rolecontext.MockScreen{ID: "case", Name: "Harbour weddings", Eyebrow: "Case study · 2026", Headline: "Harbour weddings", Tagline: "Three couples wanted bread instead of cake. We built towers of loaves in the shapes of their families' own recipes.", Cta: "Next project", Layout: "detail",
				Items: []rolecontext.MockItem{it("Role", "Head baker and designer", ""), it("Team", "Four bakers, one florist", ""), it("Timeline", "Six weeks", ""), it("Result", "Three weddings, zero leftover loaves", "")}}),
		rolecontext.TemplateDashboard: mk(rolecontext.TemplateDashboard, "calm", "sans",
			rolecontext.MockScreen{ID: "orders", Name: "Orders", Eyebrow: "Saturday 6 December", Headline: "Orders for Saturday", Tagline: "Thirty-one orders, four still to confirm.", Cta: "New order", Layout: "list",
				Items: []rolecontext.MockItem{
					it("Ana Silva — 2 sourdough", "Pickup 08:30", "Confirmed"),
					it("Corner Cafe — 12 baguettes", "Delivery 06:45", "Confirmed"),
					it("Tom Reid — pear galette", "Pickup 10:00", "Waiting for payment"),
					it("Harbour Hotel — 40 rolls", "Delivery 07:15", "Overdue"),
					it("Ines Costa — bread box", "Pickup 09:15", "Confirmed"),
				}},
			rolecontext.MockScreen{ID: "bakes", Name: "Bake plan", Headline: "Saturday bake plan", Cta: "Add a batch", Layout: "calendar",
				Items: []rolecontext.MockItem{
					it("Levain build", "Feed the starter", "02:00 – 02:30"), it("Mix and fold", "Sourdough, rye", "02:30 – 04:30"),
					it("First bake", "Twelve loaves", "04:30 – 06:00"), it("Pastry lamination", "Croissants", "05:00 – 07:00"),
				}},
			rolecontext.MockScreen{ID: "stock", Name: "Stock", Headline: "Flour used this week", Tagline: "Kilos against the weekly limit.", Layout: "chart",
				Items: []rolecontext.MockItem{it("Bread flour", "", "82 / 120 kg"), it("Rye flour", "", "34 / 40 kg"), it("Butter", "", "18 / 20 kg"), it("Sugar", "", "6 / 25 kg")}},
			rolecontext.MockScreen{ID: "settings", Name: "Settings", Headline: "Settings", Layout: "settings",
				Items: []rolecontext.MockItem{it("Order cut-off", "", "Thursday 18:00"), it("Pickup window", "", "08:00 – 11:00"), it("Send confirmations", "", "On"), it("Print labels", "A4 sheet of 24", "")}}),
		rolecontext.TemplateMobileApp: mk(rolecontext.TemplateMobileApp, "playful", "rounded",
			rolecontext.MockScreen{ID: "today", Name: "Today", Eyebrow: "Saturday 6 December", Headline: "Today's bakes", Tagline: "Three of five batches left.", Cta: "Add batch", Layout: "list",
				Items: []rolecontext.MockItem{
					it("Sourdough, 12 loaves", "Out at 06:00", "Done"), it("Croissants, 40", "Laminate, proof, bake", "In the oven"),
					it("Rye, 6 loaves", "Out at 07:30", "Waiting for the oven"), it("Cardamom buns, 24", "After the croissants", "Overdue"), it("Baguettes, 30", "Second bake", "This morning"),
				}},
			rolecontext.MockScreen{ID: "batch", Name: "New batch", Headline: "New batch", Cta: "Save batch", Layout: "form",
				Items: []rolecontext.MockItem{it("Bake", "What are you making", ""), it("Quantity", "", "12"), it("Out of the oven", "", "06:00"), it("Notes", "Anything the next shift should know", "")}},
			rolecontext.MockScreen{ID: "settings", Name: "Settings", Headline: "Settings", Layout: "settings",
				Items: []rolecontext.MockItem{it("Oven alarms", "", "On"), it("Units", "", "Kilograms"), it("Sound", "", "Off")}}),
		rolecontext.TemplateGame: mk(rolecontext.TemplateGame, "playful", "rounded",
			rolecontext.MockScreen{ID: "play", Name: "Play", Eyebrow: "Level 1", Headline: "Catch the warm loaf", Tagline: "Twenty seconds. Every loaf you tap scores one point.", Cta: "Start",
				Items: []rolecontext.MockItem{it("Ana", "Best this week", "42"), it("Bo", "", "38"), it("Cy", "", "31"), it("Di", "", "27")}},
			rolecontext.MockScreen{ID: "levels", Name: "Levels", Headline: "Choose a level", Cta: "Play level", Layout: "list",
				Items: []rolecontext.MockItem{it("Warm-up", "Slow loaves, no penalty", ""), it("Rush", "Faster every five hits", ""), it("Marathon", "Sixty seconds", "")}}),
	}
}

// styleTemplates is the order the templates are drawn in.
var styleTemplates = []string{
	rolecontext.TemplateLanding, rolecontext.TemplateEcommerce, rolecontext.TemplateCountdown, rolecontext.TemplateBlog,
	rolecontext.TemplatePortfolio, rolecontext.TemplateDashboard, rolecontext.TemplateMobileApp, rolecontext.TemplateGame,
}

// withStyle is the spec drawn in a style.
func withStyle(spec rolecontext.MockUISpec, style string) rolecontext.MockUISpec {
	spec.Style = style
	return spec
}

// registeredStyles lists the ids of every registered style in the table's order.
func registeredStyles() []string {
	var ids []string
	for _, id := range rolecontext.MockStyles {
		if _, ok := styles[id]; ok {
			ids = append(ids, id)
		}
	}
	return ids
}

// fittingPalettes are the sample palettes a style may be drawn on: the ones its ground and template accept, as the validator decides.
func fittingPalettes(style, template string) map[string]rolecontext.MockTheme {
	out := map[string]rolecontext.MockTheme{"project": styleTheme}
	for name, th := range landingThemes() {
		out[name] = th
	}
	for name, th := range out {
		spec := styleSpecsIn(th)[template]
		spec.Style = style
		if rolecontext.CheckMockStyle(spec) != nil {
			delete(out, name)
		}
	}
	return out
}

func sortedNames[V any](m map[string]V) []string {
	names := make([]string, 0, len(m))
	for k := range m {
		names = append(names, k)
	}
	slices.Sort(names)
	return names
}

func TestWriteStyleSamples(t *testing.T) {
	dir := os.Getenv("T12_MOCK_HTML_DIR")
	if dir == "" {
		t.Skip("T12_MOCK_HTML_DIR names the folder the sample pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	only := os.Getenv("T12_MOCK_STYLE")
	for _, id := range registeredStyles() {
		if only != "" && only != id {
			continue
		}
		for _, template := range styleTemplates {
			spec := withStyle(styleSpecs()[template], id)
			if rolecontext.CheckMockStyle(spec) != nil {
				continue
			}
			for _, s := range spec.Screens {
				for _, device := range []string{"desktop", "mobile"} {
					doc := renderMockUI(spec, s.ID, device, designBrand, "n", mockNow)
					name := id + "__" + template + "__" + s.ID + "__" + device + ".html"
					if err := os.WriteFile(filepath.Join(dir, name), []byte(doc), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}
