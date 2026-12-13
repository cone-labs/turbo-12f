package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/design/tokens"
	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func mkItem(title, text, meta string) rolecontext.MockItem {
	return rolecontext.MockItem{Title: title, Text: text, Meta: meta}
}

// A warm bakery journal: eight notes, so the featured row, a four-column grid and the footer all show.
func journalSpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateBlog, Mood: "warm", Font: "serif", Brand: "Flour & Finch",
		Theme: sampleTheme("#faf6f0", "#ffffff", "#1f1a17", "#6b5e55", "#9a3412", "#5b6b3d", "#d97706"),
		Screens: []rolecontext.MockScreen{
			{ID: "journal", Name: "Journal", Eyebrow: "Notes from the Elm Street bakehouse", Headline: "The Flour & Finch kitchen bakes before sunrise,", Tagline: "and writes down what it learns. Recipes, failures and the odd argument about hydration, shared by the people who shape the loaves, so the next batch is a little better than the last and the whole street can bake along.", Cta: "Read the latest note",
				Items: []rolecontext.MockItem{
					mkItem("Why our sourdough tastes different in December", "Colder flour, a slower rise, and the morning we gave up on the schedule.", "Dec 4, 2026 · 6 min read"),
					mkItem("A croissant is mostly patience", "Eleven folds, one cold kitchen and a thermometer we finally trust.", "Nov 27, 2026 · 8 min read"),
					mkItem("Rye, honestly", "What stone-milled flour does to a crumb, and why we stopped apologising for it.", "Nov 19, 2026 · 5 min read"),
					mkItem("The pear galette that took four tries", "Brown butter, thyme and a crust that stayed crisp for two days.", "Nov 11, 2026 · 4 min read"),
					mkItem("Selling out by nine", "How we decide how many loaves to bake before anyone has ordered.", "Nov 2, 2026 · 7 min read"),
					mkItem("Cardamom buns for a rainy week", "Pearl sugar, a long proof and the neighbour who queues at six.", "Oct 24, 2026 · 3 min read"),
					mkItem("Our ovens, a love letter", "Two decks, one temperamental door and a repairman named Ivo.", "Oct 15, 2026 · 6 min read"),
					mkItem("Flour, water, salt, time", "A beginner's loaf, written down for the third time.", "Oct 3, 2026 · 9 min read"),
					mkItem("Why the crust cracks", "Steam, scoring and the ten seconds after the door closes.", "Sep 22, 2026 · 5 min read"),
					mkItem("A winter of seeded loaves", "Linseed, sesame and a soaker that finally behaves.", "Sep 12, 2026 · 6 min read"),
					mkItem("What the sourdough starter remembers", "Feeding schedules, forgotten jars and a culture that outlived two ovens.", "Sep 2, 2026 · 7 min read"),
					mkItem("Cinnamon, but make it brown", "Laminated buns with browned butter and a very patient glaze.", "Aug 21, 2026 · 4 min read"),
					mkItem("Closing the shop on Mondays", "The day off that made the rest of the week better.", "Aug 9, 2026 · 3 min read"),
				}},
			{ID: "tagged", Name: "Sourdough", Eyebrow: "Tag · Sourdough", Headline: "Everything we have written about sourdough", Cta: "Back to the journal",
				Items: []rolecontext.MockItem{
					mkItem("Why our sourdough tastes different in December", "Colder flour, a slower rise, and the morning we gave up on the schedule.", "Dec 4, 2026 · Sourdough"),
					mkItem("Rye, honestly", "What stone-milled flour does to a crumb, and why we stopped apologising for it.", "Nov 19, 2026 · Sourdough"),
				}},
			{ID: "article", Name: "Article", Eyebrow: "Dec 4, 2026 · Sourdough", Headline: "Why our sourdough tastes different in December", Tagline: "Note: the hydration in this post is for our kitchen, which sits at 19 degrees in winter. Yours will behave differently.", Cta: "Back to the journal",
				Items: []rolecontext.MockItem{
					mkItem("The flour changed first", "The mill sends the same sack all year, but the grain it was made from does not. December wheat is drier and thirstier, so the dough tightens before we have touched it.", ""),
					mkItem("Then the kitchen did", "At 19 degrees the starter takes nine hours to double instead of five. We feed it at four in the afternoon now, and we have stopped pretending the morning shift can fix a late dough.", ""),
					mkItem("What we changed", "Two points more water, a warmer first mix, and an hour longer on the bench. The crumb opened up, and the crust took on the colour of strong tea.", ""),
				}},
			{ID: "post-comments", Name: "Letters", Eyebrow: "Nov 28, 2026 · Sourdough", Headline: "Sourdough morning", Tagline: "Read the full baking note and leave a comment for Lan.", Cta: "Post comment",
				Items: []rolecontext.MockItem{
					mkItem("Reader comment", "Tried this hydration ratio this morning and the crust sang.", "Maya · Approved"),
					mkItem("Reader comment", "Does the starter need a warmer spot if the flat is cold?", "Tomas · Approved"),
				}},
		},
	}
}

// A dark engineering blog: eight posts, six cards and two archive rows.
func engineeringSpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateBlog, Mood: "techy", Font: "sans", Brand: "Lantern Engineering",
		Theme: sampleTheme("#08090a", "#101113", "#f7f8f8", "#9a9fa8", "#8b93ff", "#5e6ad2", "#4ade80"),
		Screens: []rolecontext.MockScreen{
			{ID: "posts", Name: "Posts", Headline: "Engineering at Lantern", Tagline: "How a small team ships a payments API that never wakes anyone up.", Cta: "Subscribe by RSS",
				Items: []rolecontext.MockItem{
					mkItem("Moving our ledger to append-only tables", "Why we stopped updating rows and what it did to our incident count.", "Dec 3, 2026"),
					mkItem("Retries without the thundering herd", "Jitter, budgets and one dashboard that finally told the truth.", "Nov 26, 2026"),
					mkItem("Zero-downtime schema changes in practice", "A boring checklist that has survived forty migrations.", "Nov 18, 2026"),
					mkItem("What a good on-call handover looks like", "Four paragraphs, one link and no surprises.", "Nov 9, 2026"),
					mkItem("Testing money with property tests", "Generating ten thousand invoices before breakfast.", "Oct 30, 2026"),
					mkItem("Our status page is a pull request", "Incident updates reviewed like code, and why that helps.", "Oct 21, 2026"),
					mkItem("Cutting p99 by deleting a cache", "A story about a layer nobody remembered adding.", "Oct 12, 2026"),
					mkItem("A year of design docs", "What we kept, what we deleted and what we would skip.", "Oct 1, 2026"),
				}},
			{ID: "article", Name: "Article", Eyebrow: "Dec 3, 2026 · Platform", Headline: "Moving our ledger to append-only tables", Tagline: "Since this post was published we have moved the remaining reporting tables too. The reasoning below still holds.", Cta: "Back to posts",
				Items: []rolecontext.MockItem{
					mkItem("The problem with updating a balance", "Every update to a balance row was a small lie about the past. When two writers raced, the last one won and the audit trail disagreed with the total.", ""),
					mkItem("Append only, then derive", "We now write one immutable entry per movement of money and compute balances from them. Reads are slower by design, so we cache the sums and rebuild them from the log whenever we doubt them.", ""),
					mkItem("What it cost us", "A month of migration, a new class of bug in the cache, and one very long argument about naming. Incidents tied to balances dropped from eleven a quarter to one.", ""),
				}},
		},
	}
}

// An elegant essay journal: five essays in bordered cards.
func essaysSpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateBlog, Mood: "elegant", Font: "serif", Brand: "Slow Garden",
		Theme: sampleTheme("#f6f5f1", "#fcfbf7", "#353534", "#5f5c58", "#960462", "#5f023e", "#047c8c"),
		Screens: []rolecontext.MockScreen{
			{ID: "essays", Name: "Essays", Eyebrow: "A garden of long-form writing", Headline: "Essays", Tagline: "Opinionated writing about attention, tools and the gardens we keep.", Cta: "Read the newest essay",
				Items: []rolecontext.MockItem{
					mkItem("A treatise on tending slowly", "On patience as a working method, and the case for fewer, better beds.", "Essay · Over 1 year ago"),
					mkItem("Growing a habit: the first thirty weeks", "Reflections on starting something small without a plan for how it ends.", "Essay · Almost 2 years ago"),
					mkItem("Why you own a spade and still cannot dig", "The failure of tools that were never made for our hands.", "Essay · Almost 3 years ago"),
					mkItem("Tools for thought as cultural practice", "On seeing the notebook through a historical lens.", "Essay · About 4 years ago"),
					mkItem("The compost heap and generative waste", "Proving you are a person in a yard flooded with clippings.", "Essay · Almost 4 years ago"),
				}},
			{ID: "essay-post", Name: "Essay", Eyebrow: "Essay · Over 1 year ago", Headline: "A treatise on tending slowly", Tagline: "I have been told that a garden is a place for doing, and I have found that it is mostly a place for waiting.", Cta: "Back to essays",
				Items: []rolecontext.MockItem{
					mkItem("The case for fewer beds", "Every bed you add is a promise to a Saturday you do not yet have. I counted mine in winter, when promises are cheap, and cut the number in half.", ""),
					mkItem("What waiting is for", "Seeds do not respond to urgency. What they respond to is warmth, water and being left alone, which is also what most people want from a colleague.", ""),
				}},
		},
	}
}

// A calm personal portfolio: five pieces stacked in one column.
func calmPortfolioSpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplatePortfolio, Mood: "calm", Font: "sans", Brand: "Noor Halvorsen",
		Theme: sampleTheme("#fdfdfc", "#ffffff", "#1b1b18", "#62615d", "#2f5d50", "#1f3d34", "#b45309"),
		Screens: []rolecontext.MockScreen{
			{ID: "work", Name: "Work", Eyebrow: "Product designer in Oslo", Headline: "I design calm software for health, travel and small shops.", Tagline: "Eight years at a clinic software company, now freelancing with a handful of teams a year.", Cta: "Say hello",
				Items: []rolecontext.MockItem{
					mkItem("Clinic booking", "A booking flow that cut phone calls to the front desk by half.", "2025"),
					mkItem("Rail companion", "Journey planning for a regional railway, built around late trains.", "2024"),
					mkItem("Shopkeeper", "Inventory and orders for independent bakeries.", "2024"),
					mkItem("Field notes", "A reading app for naturalists, offline first.", "2022"),
					mkItem("Tide tables", "A quiet widget for people who live by the sea.", "2021"),
				}},
			{ID: "case-study", Name: "Clinic booking", Eyebrow: "Case study · 2025", Headline: "Clinic booking", Tagline: "Patients booked by phone and the front desk spent most of the day on it. We rebuilt the flow around the three questions people actually ask.", Cta: "Visit the live site",
				Items: []rolecontext.MockItem{mkItem("Role", "Lead designer", ""), mkItem("Team", "Two designers, three engineers", ""), mkItem("Timeline", "Four months", ""), mkItem("Result", "Phone bookings down 52%", "")}},
		},
	}
}

// An architecture studio: eight projects, so the grid opens on a wide tile.
func studioPortfolioSpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplatePortfolio, Mood: "bold", Font: "display", Brand: "Atelier Brandt",
		Theme: sampleTheme("#ffffff", "#f5f5f4", "#1a1a1a", "#5c5c5c", "#c2410c", "#1d4ed8", "#ca8a04"),
		Screens: []rolecontext.MockScreen{
			{ID: "work", Name: "Work", Eyebrow: "Architecture and interiors", Headline: "Buildings people keep using", Tagline: "Showing the latest eight projects", Cta: "Start a project",
				Items: []rolecontext.MockItem{
					mkItem("Harbour Library", "A reading room cantilevered over a working quay.", "Public, 2026"),
					mkItem("Villa Sorrel", "A family house that follows the path of the sun.", "Residential, 2026"),
					mkItem("Mill Street Lofts", "Forty flats inside a former textile mill.", "Housing, 2025"),
					mkItem("The Long Table", "A restaurant built around one 14 metre table.", "Hospitality, 2025"),
					mkItem("Birch Pavilion", "A timber shelter for a school garden.", "Education, 2025"),
					mkItem("Kiln House", "A ceramics studio with a south-facing roof.", "Workplace, 2024"),
					mkItem("Station Annexe", "A quiet addition to a listed railway station.", "Public, 2024"),
					mkItem("Pine Ridge Cabin", "Two rooms and a stove above the tree line.", "Residential, 2023"),
				}},
			{ID: "case-study", Name: "Harbour Library", Eyebrow: "Public · Libraries", Headline: "Harbour Library", Tagline: "The reading room hangs eleven metres over the working quay, so readers watch the cranes while the city hears nothing of them.", Cta: "Next project",
				Items: []rolecontext.MockItem{mkItem("Client", "City of Aalvik", ""), mkItem("Completed", "March 2026", ""), mkItem("Floor area", "4,200 square metres", "")}},
		},
	}
}

// A dev-tools consultancy: seven projects (a wide tile twice) and a case study with six facts.
func techPortfolioSpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplatePortfolio, Mood: "techy", Font: "mono", Brand: "Kestrel Labs",
		Theme: sampleTheme("#0b0d10", "#14171c", "#e8eaed", "#9aa0a8", "#7dd3fc", "#a78bfa", "#fbbf24"),
		Screens: []rolecontext.MockScreen{
			{ID: "work", Name: "Work", Eyebrow: "Developer tools studio", Headline: "Tools that disappear into the work", Tagline: "Seven recent projects for compilers, databases and build systems.", Cta: "Book a call",
				Items: []rolecontext.MockItem{
					mkItem("Quill", "A query planner explainer for a columnar database.", "2026"),
					mkItem("Forge CLI", "A build tool with a progress view you can read.", "2026"),
					mkItem("Beacon", "Tracing for a distributed queue.", "2025"),
					mkItem("Lattice", "A schema editor with real diffs.", "2025"),
					mkItem("Parsley", "A language server for a config format.", "2024"),
					mkItem("Tern", "Release notes generated from merged pull requests.", "2024"),
					mkItem("Gantry", "A deploy dashboard for a team of six.", "2023"),
				}},
			{ID: "case-study", Name: "Quill", Eyebrow: "Database · Tooling", Headline: "Quill", Tagline: "Engineers could not tell why a query was slow, so we drew the plan the way they already think about it: as a tree with real costs.", Cta: "Next project",
				Items: []rolecontext.MockItem{mkItem("Client", "Parallax DB", ""), mkItem("Role", "Product design and front end", ""), mkItem("Stack", "TypeScript, WebGL", ""), mkItem("Timeline", "Five months", ""), mkItem("Team", "Two designers, four engineers", ""), mkItem("Result", "Median time to a diagnosis down from 31 to 9 minutes", "")}},
		},
	}
}

// A festive florist: six pieces of work in the project's colours.
func floristPortfolioSpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplatePortfolio, Mood: "festive", Font: "rounded", Brand: "Loom & Lantern",
		Theme: sampleTheme("#fff8f1", "#ffffff", "#2a1710", "#6b4a3a", "#be123c", "#7c3aed", "#d97706"),
		Screens: []rolecontext.MockScreen{
			{ID: "work", Name: "Weddings", Eyebrow: "Wedding florist · Lisbon", Headline: "Flowers for the loudest, happiest days", Tagline: "Six weddings and two long tables from the last season.", Cta: "Ask about your date",
				Items: []rolecontext.MockItem{
					mkItem("Ana and Tomas", "Garden ceremony, dahlias and long tables.", "June"),
					mkItem("Marta and Ruben", "A quinta wedding in forty shades of pink.", "July"),
					mkItem("Joana and Beatriz", "A rooftop dinner in yellows and greens.", "August"),
					mkItem("Inês and Miguel", "A winter wedding with dried grasses.", "November"),
					mkItem("Casa Verde launch", "A hundred stems on a staircase.", "September"),
					mkItem("Mariana's 40th", "A garden party in orange and plum.", "October"),
				}},
			{ID: "case-study", Name: "Ana and Tomas", Eyebrow: "Wedding · June", Headline: "Ana and Tomas", Tagline: "A garden ceremony for ninety guests, with dahlias grown on the quinta itself and two long tables under the pergola.", Cta: "Next wedding",
				Items: []rolecontext.MockItem{mkItem("Venue", "Quinta do Vale", ""), mkItem("Guests", "Ninety", ""), mkItem("Flowers", "Dahlias, zinnias, sweet peas", "")}},
		},
	}
}

// The worst case: unbreakable words, very long titles and one-word pieces, in every flavour.
func worstCase(template, mood string) rolecontext.MockUISpec {
	long := "Internationalisation-considerations-for-multicurrency-reconciliation-pipelines-at-scale"
	items := []rolecontext.MockItem{
		mkItem(long, "A sentence that keeps going far beyond what a card can hold so that it has to wrap onto many lines and still never push the grid wider than the page, whatever the width.", "Published 28 November 2026 in the Archive of long reads · 14 min read"),
		mkItem("Ai", "", ""),
		mkItem("annual-report-2026-final-FINAL-v7-reviewed-by-legal-and-finance@example-company-with-a-long-name.example.com", "short", "2026"),
		mkItem("Eight", "Text", "Jan 1"),
		mkItem("Nine", "Text", "Jan 2"),
	}
	screens := []rolecontext.MockScreen{
		{ID: "home", Name: "Home", Eyebrow: "Everything we have ever written, shipped or regretted since the company was founded", Headline: "Extraordinarily-long-unbreakable-headline-without-any-spaces-whatsoever-to-test-wrapping and some words", Tagline: long + " " + long, Cta: "A call to action with a rather long label", Items: items},
		{ID: "article-page", Name: "An article with a very long name indeed", Eyebrow: "Nov 28 · Sourdough · Baking · Winter · Notes", Headline: long, Tagline: long, Cta: "Back", Items: items[:3]},
	}
	if template == rolecontext.TemplatePortfolio {
		screens[1].ID = "case-study"
		screens[1].Items = append(items, mkItem("Sixth", "Value", ""))
	}
	return rolecontext.MockUISpec{Template: template, Mood: mood, Font: "serif", Brand: "A Brand With An Impossibly Long Name Indeed", Theme: sampleTheme("#faf6f0", "#ffffff", "#1f1a17", "#6b5e55", "#9a3412", "#5b6b3d", "#d97706"), Screens: screens}
}

func contentSpecs() map[string]rolecontext.MockUISpec {
	return map[string]rolecontext.MockUISpec{
		"worst-paper": worstCase(rolecontext.TemplateBlog, "warm"), "worst-linear": worstCase(rolecontext.TemplateBlog, "techy"), "worst-card": worstCase(rolecontext.TemplateBlog, "elegant"),
		"worst-calm": worstCase(rolecontext.TemplatePortfolio, "calm"), "worst-studio": worstCase(rolecontext.TemplatePortfolio, "bold"),
		"blog-journal": journalSpec(), "blog-engineering": engineeringSpec(), "blog-essays": essaysSpec(),
		"folio-calm": calmPortfolioSpec(), "folio-studio": studioPortfolioSpec(), "folio-tech": techPortfolioSpec(), "folio-florist": floristPortfolioSpec(),
	}
}

func TestWriteContentSamples(t *testing.T) {
	dir := os.Getenv("T12_MOCK_HTML_DIR")
	if dir == "" {
		t.Skip("T12_MOCK_HTML_DIR names the folder the sample pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, spec := range contentSpecs() {
		for _, s := range spec.Screens {
			for _, design := range []string{designCircuit, designPaddock, designBrand} {
				for _, device := range []string{"desktop", "mobile"} {
					f := filepath.Join(dir, name+"__"+s.ID+"__"+design+"__"+device+".html")
					if err := os.WriteFile(f, []byte(renderDrawnMockUI(spec, s.ID, device, design, "n", mockNow)), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}

func headingLevels(doc string) []int {
	var out []int
	for _, m := range regexp.MustCompile(`<h([1-6])[ >]`).FindAllStringSubmatch(doc, -1) {
		out = append(out, int(m[1][0]-'0'))
	}
	return out
}

func contentItems(n int) []rolecontext.MockItem {
	var items []rolecontext.MockItem
	for i := range n {
		items = append(items, mkItem(fmt.Sprintf("Title number %d", i+1), fmt.Sprintf("Deck number %d", i+1), fmt.Sprintf("Nov %d, 2026 · 4 min read", i+1)))
	}
	return items
}

func contentSpec(template, mood string, n int) rolecontext.MockUISpec {
	spec := journalSpec()
	spec.Template, spec.Mood = template, mood
	spec.Screens = []rolecontext.MockScreen{{ID: "home", Name: "Home", Headline: "A headline", Tagline: "A tagline", Cta: "Read more", Items: contentItems(n)}}
	return spec
}

// Every post and every project is drawn once, whatever its flavour and however many there are.
func TestEveryItemIsDrawnOnceInEveryFlavour(t *testing.T) {
	for _, tc := range []struct{ template, mood string }{
		{rolecontext.TemplateBlog, "warm"}, {rolecontext.TemplateBlog, "techy"}, {rolecontext.TemplateBlog, "elegant"},
		{rolecontext.TemplatePortfolio, "calm"}, {rolecontext.TemplatePortfolio, "bold"},
	} {
		for n := 0; n <= 8; n++ {
			spec := contentSpec(tc.template, tc.mood, n)
			doc := mainOf(renderDrawnMockUI(spec, "home", "desktop", designBrand, "n", mockNow))
			for i := 1; i <= n; i++ {
				if got := countOf(doc, fmt.Sprintf(">Title number %d<", i)); got != 1 {
					t.Errorf("%s/%s with %d items: item %d is drawn %d times", tc.template, tc.mood, n, i, got)
				}
			}
			if levels := headingLevels(doc); len(levels) == 0 || levels[0] != 1 {
				t.Errorf("%s/%s with %d items: the page does not open with its h1 (%v)", tc.template, tc.mood, n, levels)
			} else {
				for k := 1; k < len(levels); k++ {
					if levels[k] > levels[k-1]+1 {
						t.Errorf("%s/%s with %d items: heading levels skip %v", tc.template, tc.mood, n, levels)
						break
					}
				}
			}
		}
	}
}

func TestTheMoodPicksTheFlavour(t *testing.T) {
	for template, want := range map[string]map[string]string{
		rolecontext.TemplateBlog:      {"warm": flPaper, "calm": flPaper, "festive": flPaper, "bold": flPaper, "": flPaper, "techy": flLinear, "dark": flLinear, "elegant": flCard},
		rolecontext.TemplatePortfolio: {"calm": flCalm, "elegant": flCalm, "warm": flCalm, "bold": flStudio, "playful": flStudio, "festive": flStudio, "techy": flStudio, "dark": flStudio, "": flStudio},
	} {
		for mood, flavour := range want {
			doc := renderDrawnMockUI(contentSpec(template, mood, 4), "home", "desktop", designBrand, "n", mockNow)
			if !strings.Contains(doc, `data-flavour="`+flavour+`"`) {
				t.Errorf("%s with mood %q should be drawn as %s", template, mood, flavour)
			}
		}
	}
}

// A paper blog leads with a featured post from three posts; a Linear one has no featured row and sends posts past the
// sixth to an archive list.
func TestAFeaturedPostNeedsThreePostsAndAnArchiveNeedsSeven(t *testing.T) {
	for n := 1; n <= 8; n++ {
		paper := renderDrawnMockUI(contentSpec(rolecontext.TemplateBlog, "warm", n), "home", "desktop", designBrand, "n", mockNow)
		if got, want := strings.Contains(paper, `data-k="featured"`), n >= 3; got != want {
			t.Errorf("%d posts: featured row %v, want %v", n, got, want)
		}
		if want := n - map[bool]int{true: 1, false: 0}[n >= 3]; countOf(paper, `<article class="story`) != want {
			t.Errorf("%d posts: %d cards, want %d", n, countOf(paper, `<article class="story`), want)
		}
		linear := renderDrawnMockUI(contentSpec(rolecontext.TemplateBlog, "techy", n), "home", "desktop", designBrand, "n", mockNow)
		if strings.Contains(linear, `data-k="featured"`) {
			t.Errorf("%d posts: a Linear blog has no featured row", n)
		}
		if got, want := countOf(linear, `<li class="row-toggle"><span class="dot"`), max(n-6, 0); got != want || strings.Contains(linear, `data-k="archive"`) != (n > 6) {
			t.Errorf("%d posts: %d archive rows, want %d", n, got, want)
		}
	}
}

// Rows of twelve: the grid never ends a row short, so a work grid has no hole in it.
func TestStudioTilesFillEveryRowOfTwelve(t *testing.T) {
	for n := 1; n <= 8; n++ {
		spans := studioSpans(n)
		if len(spans) != n {
			t.Fatalf("%d projects get %d tiles", n, len(spans))
		}
		row := 0
		for _, sp := range spans {
			row += sp
			if row > 12 {
				t.Errorf("%d projects: %v overflows a row", n, spans)
			}
			if row == 12 {
				row = 0
			}
		}
		if row != 0 {
			t.Errorf("%d projects: %v leaves a row short", n, spans)
		}
	}
	doc := renderDrawnMockUI(contentSpec(rolecontext.TemplatePortfolio, "bold", 5), "home", "desktop", designBrand, "n", mockNow)
	if !strings.Contains(doc, `data-odd`) || countOf(doc, ` s4"`) != 4 || countOf(doc, ` s8"`) != 1 {
		t.Error("five projects open on a small tile and a wide one, then a row of three, and an odd count says so for the tablet grid")
	}
}

func TestTwoToFourFactsAreARowAndMoreAreAList(t *testing.T) {
	for n := 0; n <= 8; n++ {
		spec := calmPortfolioSpec()
		spec.Screens[1].Items = nil
		for i := range n {
			spec.Screens[1].Items = append(spec.Screens[1].Items, mkItem(fmt.Sprintf("Label %d", i), fmt.Sprintf("Value %d", i), ""))
		}
		for _, mood := range []string{"calm", "bold"} {
			spec.Mood = mood
			doc := renderDrawnMockUI(spec, "case-study", "desktop", designBrand, "n", mockNow)
			if countOf(doc, `<dt>`) != n {
				t.Errorf("%s, %d facts: %d drawn", mood, n, countOf(doc, `<dt>`))
			}
			if got, want := strings.Contains(doc, `class="facts list"`), n > 4; got != want {
				t.Errorf("%s, %d facts: list %v, want %v", mood, n, got, want)
			}
			if row := strings.Contains(doc, fmt.Sprintf(`class="facts" data-k="case" style="--n:%d;`, n)); row != (n >= 1 && n <= 4) {
				t.Errorf("%s, %d facts: row %v", mood, n, row)
			}
		}
	}
}

func TestAnArticleIsItsSectionsOrItsThread(t *testing.T) {
	sections := renderDrawnMockUI(journalSpec(), "article", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{`class="note">Note: the hydration`, `<h2>The flour changed first</h2><p>The mill sends`, `<h2>What we changed</h2>`, `>Back to the journal<`} {
		if !strings.Contains(sections, want) {
			t.Errorf("the article lacks %q", want)
		}
	}
	if strings.Contains(sections, `class="thread`) || strings.Contains(sections, `class="compose"`) {
		t.Error("an article of sections has no comment thread")
	}
	thread := renderDrawnMockUI(journalSpec(), "post-comments", "desktop", designBrand, "n", mockNow)
	if countOf(thread, `<li class="row row-toggle"><span class="av"`) != 2 || countOf(thread, `class="compose"`) != 1 || countOf(thread, ">Post comment<") != 1 || strings.Contains(thread, `<h2>Reader`) {
		t.Error("comments are a thread with one composer")
	}
}

// The ink tile of a studio grid is dark, and its shapes light, whichever design it is shown in.
func TestStudioInkTileStaysDarkInEveryDesign(t *testing.T) {
	spec := studioPortfolioSpec()
	for design, want := range map[string]struct{ light, dark string }{
		designPaddock: {tokens.Light.Background, ""}, designCircuit: {tokens.Dark.Foreground, ""},
	} {
		doc := renderDrawnMockUI(spec, "work", "desktop", design, "n", mockNow)
		if !strings.Contains(doc, `--ql:`+want.light+`;`) {
			t.Errorf("%s: the light of the page is not %s", design, want.light)
		}
	}
	doc := renderDrawnMockUI(spec, "work", "desktop", designBrand, "n", mockNow)
	if !strings.Contains(doc, `--ql:`+spec.Theme.Background+`;`) {
		t.Error("a light project keeps its own paper as the light of its tiles")
	}
}

// stripContentFlavourCSS drops the content flavours' own stylesheets from a page's CSS: they are measured from their
// sites, so the shared scale test does not hold them to it (TestContentFlavourCSSStaysSafe does hold them to the rest).
var contentFlavourRe = regexp.MustCompile(`(?s)/\*flavour:(?:content|art)\*/.*?/\*end:(?:content|art)\*/`)

func stripContentFlavourCSS(css string) string { return contentFlavourRe.ReplaceAllString(css, "") }
