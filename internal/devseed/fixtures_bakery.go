package devseed

import (
	"time"

	"github.com/cone-labs/turbo-12f/internal/access"
	"github.com/cone-labs/turbo-12f/internal/approvals"
	"github.com/cone-labs/turbo-12f/internal/metrics"
	"github.com/cone-labs/turbo-12f/internal/orchestrator"
	"github.com/cone-labs/turbo-12f/internal/record"
	rolecontext "github.com/cone-labs/turbo-12f/internal/roles/context"
	"github.com/cone-labs/turbo-12f/internal/roles/release"
	"github.com/cone-labs/turbo-12f/internal/spec"
)

func bakeryAllergenChange(req string) spec.Change {
	return spec.Change{
		ID:              "order-inquiry-allergens",
		Title:           "Order inquiry form & allergen filter",
		Project:         ProjectBakery,
		Repository:      "cone-labs/bakery-blog",
		ExistingProject: true,
		Request:         req,
		Why:             "Help regulars browse the daily bake and submit pickup inquiries without phone tag.",
		MustHaves: spec.MustHaves{
			Goal:  spec.MustHave{Text: "Order inquiry form & allergen filter"},
			Users: spec.MustHave{Text: "Regular customers and bakery staff"},
			Pages: spec.MustHave{Text: "Storefront, Menu Catalog, Inquiry Form", Quote: "Storefront, Menu Catalog, Inquiry Form", Basis: spec.BasisChose, Alternatives: []spec.Alternative{
				{Label: "One page with the menu and an inquiry form", Tradeoff: "Quickest to build, though a long menu makes the form hard to find."},
				{Label: "Menu only, with a phone number to ask", Tradeoff: "Nothing to maintain, though every question costs a call."},
			}},
			CoreJourney: spec.MustHave{Text: "Filter menu by allergen and send an inquiry", Quote: "customers with allergies find safe pastries and then ask for a box", Basis: spec.BasisSaid},
			Look:        spec.MustHave{Text: "Clean editorial bakery aesthetic", Quote: "yes", Basis: spec.BasisDefaulted},
			OutOfScope:  spec.MustHave{Text: "Online card processing"},
		},
		Outcomes: []spec.Outcome{
			{ID: "O1", Statement: "Customers with an allergy find safe pastries on their own", Persona: "customer", Task: "filters the Daily Bake by allergen", Measure: "sees only nut-free pastries after turning on the Nut-free filter"},
			{ID: "O2", Statement: "Customers reserve a custom box without phoning the bakery", Persona: "customer", Task: "sends a pickup inquiry", Measure: "sees a confirmation number after sending a valid inquiry"},
		},
		Capabilities: []spec.Capability{
			{
				Name:  "menu-catalog",
				Story: "As a customer, I want to filter the Daily Bake by allergen tag, so that I can find safe pastries quickly.",
				Requirements: []spec.Requirement{
					{
						ID:       "MENU-REQ-001",
						Serves:   []string{"O1"},
						Title:    "Allergen filtering",
						Text:     "The Daily Bake menu SHALL allow toggling nut-free, gluten-free, and vegan filters.",
						Priority: spec.Must,
						Source:   spec.Said,
						Turn:     1,
						Scenarios: []spec.Scenario{
							{
								ID:    "MENU-SC-001",
								Name:  "Filter to nut-free pastries",
								Given: []string{"The Daily Bake lists pastries with and without nuts"},
								When:  []string{"A customer toggles the Nut-free filter"},
								Then:  []string{"Only nut-free pastries remain visible with an active filter count"},
							},
							{
								ID:    "MENU-SC-002",
								Name:  "No pastries match active filters",
								Error: true,
								Given: []string{"The Daily Bake has no items that are both vegan and gluten-free"},
								When:  []string{"A customer enables both Vegan and Gluten-free filters"},
								Then:  []string{"An empty-state message explains no items match and offers a Clear filters button"},
							},
						},
					},
				},
			},
			{
				Name:  "order-inquiry",
				Story: "As a customer, I want to send a pickup inquiry form, so that bakery staff can reserve my custom box.",
				Requirements: []spec.Requirement{
					{
						ID:       "INQ-REQ-001",
						Serves:   []string{"O2"},
						Title:    "Pickup inquiry validation",
						Text:     "The inquiry form SHALL validate pickup date, contact email, and quantity before submitting.",
						Priority: spec.Must,
						Source:   spec.Said,
						Turn:     1,
						Scenarios: []spec.Scenario{
							{
								ID:    "INQ-SC-001",
								Name:  "Submit valid pickup inquiry",
								Given: []string{"The customer is on the inquiry form"},
								When:  []string{"They enter a future pickup date, valid email, and box count and submit"},
								Then:  []string{"A confirmation number appears and staff receive the inquiry"},
							},
							{
								ID:    "INQ-SC-002",
								Name:  "Reject past pickup date",
								Error: true,
								Given: []string{"The customer is on the inquiry form"},
								When:  []string{"They enter a pickup date in the past and submit"},
								Then:  []string{"Inline validation refuses submission and highlights the pickup date field"},
							},
						},
					},
				},
			},
		},
		Glossary: []spec.Term{
			{Term: "Daily Bake", Meaning: "The list of breads and pastries scheduled for the current day."},
		},
	}
}

func bakeryCateringChange(req string) spec.Change {
	return spec.Change{
		ID:              "catering-quote-calc",
		Title:           "Catering quote calculator",
		Project:         ProjectBakery,
		Repository:      "cone-labs/bakery-blog",
		ExistingProject: true,
		Request:         req,
		Why:             "Let office managers estimate pastry platter pricing and box counts without emailing back and forth.",
		MustHaves: spec.MustHaves{
			Goal:  spec.MustHave{Text: "Estimate office catering platter counts and total pricing instantly."},
			Users: spec.MustHave{Text: "Office coordinators and bakery catering staff."},
			Pages: spec.MustHave{Text: "Catering Quote Calculator, Printable Summary", Quote: "Catering Quote Calculator, Printable Summary", Basis: spec.BasisChose, Alternatives: []spec.Alternative{
				{Label: "A calculator page only", Tradeoff: "Simplest to build and use, though nothing can be handed to an approver."},
				{Label: "A price list to download", Tradeoff: "Nothing to build, though the manager does the sums by hand."},
			}},
			CoreJourney: spec.MustHave{Text: "Choose headcount and platter mix, review half-dozen box rounding, and copy quote.", Quote: "yes", Basis: spec.BasisDefaulted},
			Look:        spec.MustHave{Text: "Warm bakery editorial layout with clear per-person breakdown.", Quote: "yes", Basis: spec.BasisDefaulted},
			OutOfScope:  spec.MustHave{Text: "Instant credit card checkout."},
		},
		Outcomes: []spec.Outcome{
			{ID: "O1", Statement: "Office coordinators budget a catering order without emailing the bakery", Persona: "coordinator", Task: "picks a headcount and a platter mix", Measure: "sees the Platter Tray count and the total quote within 2 seconds of choosing a headcount"},
		},
		Capabilities: []spec.Capability{
			{
				Name:  "quote-calc",
				Story: "As an office coordinator, I want to calculate Platter Tray counts by guest headcount, so that I can budget office catering.",
				Requirements: []spec.Requirement{
					{
						ID:       "QUOTE-REQ-001",
						Serves:   []string{"O1"},
						Title:    "Headcount platter estimation",
						Text:     "The calculator SHALL round pastry quantities up to whole Platter Tray units and display the total quote.",
						Priority: spec.Must,
						Source:   spec.Said,
						Turn:     1,
						Scenarios: []spec.Scenario{
							{
								ID:    "QUOTE-SC-001",
								Name:  "Calculate 10-person and 40-person platter presets",
								Given: []string{"A coordinator opens the catering quote calculator"},
								When:  []string{"They choose the 10-person or 40-person platter preset"},
								Then:  []string{"Platter Tray counts round to half-dozen trays and match the per-person total"},
							},
							{
								ID:    "QUOTE-SC-002",
								Name:  "Reject zero or negative headcount",
								Error: true,
								Given: []string{"A coordinator is on the catering quote calculator"},
								When:  []string{"They enter a guest headcount of 0"},
								Then:  []string{"An inline validation message asks for at least 6 guests and disables quote copy"},
							},
						},
					},
				},
			},
		},
		Glossary: []spec.Term{
			{Term: "Platter Tray", Meaning: "A half-dozen (6-pastry) catering box packed by the morning kitchen."},
		},
	}
}

func bakeryMockUIChange(req string) spec.Change {
	return spec.Change{
		ID:              "holiday-storefront-mockup",
		Title:           "Seasonal holiday storefront mockup",
		Project:         ProjectBakery,
		Repository:      "cone-labs/bakery-blog",
		ExistingProject: true,
		Request:         req,
		Why:             "Preview the seasonal holiday storefront and gift box reservation flow before building.",
		Design: "Direction: warm editorial bakehouse storefront, linen paper with terracotta accents\n" +
			"Palette: background #FAF6F0, surface #FFFFFF, text #1F1A17, muted #6B5E55, primary #9A3412, accent #D97706\n" +
			"Typography: serif headings 32 px, body 16 px serif, prices in tabular numerals\n" +
			"Composition: top navigation, 960 px content width, 8 px spacing steps, hairline dividers instead of cards\n" +
			"Art: hand-drawn wheat sprig beside the headline, product photos in warm light, steam rising once on load\n" +
			"Screens:\n" +
			"home: detail layout, holiday headline over three product rows with prices, one terracotta button\n" +
			"boxes: list layout, the pickup slot rows with slots left, a request button below",
		MustHaves: spec.MustHaves{
			Goal:  spec.MustHave{Text: "Preview a warm editorial holiday landing screen and pickup box selector."},
			Users: spec.MustHave{Text: "Holiday shoppers reserving pastry gift boxes."},
			Pages: spec.MustHave{Text: "Holiday Storefront and Gift Box Details.", Quote: "Holiday Storefront and Gift Box Details.", Basis: spec.BasisChose, Alternatives: []spec.Alternative{
				{Label: "One storefront page with the slot picker inline", Tradeoff: "Quickest to build, though the page gets long on a phone."},
				{Label: "A slot picker only, no box pages", Tradeoff: "Fastest to reserve, though shoppers cannot see what is in a box."},
			}},
			CoreJourney: spec.MustHave{Text: "Browse featured boxes, pick a morning slot, and confirm inquiry.", Quote: "yes", Basis: spec.BasisDefaulted},
			Look:        spec.MustHave{Text: "Warm linen background with deep terracotta primary CTA.", Quote: "yes", Basis: spec.BasisDefaulted},
			OutOfScope:  spec.MustHave{Text: "Shipping outside city limits."},
		},
		Outcomes: []spec.Outcome{
			{ID: "O1", Statement: "Holiday shoppers get a gift box ready at a time that suits them", Persona: "shopper", Task: "reserves a gift box in a pickup window", Measure: "sees the chosen Pickup Window on the inquiry confirmation"},
		},
		Capabilities: []spec.Capability{
			{
				Name:  "holiday-storefront",
				Story: "As a holiday shopper, I want to browse pastry boxes and pick a Pickup Window, so that my order is ready at pickup.",
				Requirements: []spec.Requirement{
					{
						ID:       "HOL-REQ-001",
						Serves:   []string{"O1"},
						Title:    "Pickup slot selection",
						Text:     "The storefront SHALL require choosing an open Pickup Window before submitting a box request.",
						Priority: spec.Must,
						Source:   spec.Said,
						Turn:     1,
						Scenarios: []spec.Scenario{
							{
								ID:    "HOL-SC-001",
								Name:  "Reserve a morning holiday box slot",
								Given: []string{"Morning Pickup Window slots have remaining capacity"},
								When:  []string{"A shopper selects the Holiday Tin and picks the 8:00-10:00 window"},
								Then:  []string{"The selected Pickup Window summary appears on the inquiry confirmation"},
							},
							{
								ID:    "HOL-SC-002",
								Name:  "Prevent selecting a full pickup window",
								Error: true,
								Given: []string{"The 8:00-10:00 Pickup Window has 0 slots left"},
								When:  []string{"A shopper tries to pick the full morning window"},
								Then:  []string{"The full slot is disabled and prompts the shopper to select another window"},
							},
						},
					},
				},
			},
		},
		Screens: []spec.ScreenBrief{
			{
				ID: "home", Title: "Holiday Storefront", Serves: []string{"O1"},
				Purpose:       "Browse the holiday products and start a box reservation.",
				PrimaryAction: spec.ScreenAction{Label: "Browse holiday boxes", LeadsTo: "boxes"},
				Hierarchy:     []string{"the headline Warm loaves & holiday pastry boxes", "three product rows with prices", "the Browse holiday boxes button"},
				States:        []spec.ScreenState{{Name: "list", Sees: "the three featured products, each with its price"}},
				Content:       spec.ScreenContent{Heading: "Warm loaves & holiday pastry boxes", Words: []string{"Baked fresh every morning on Elm Street."}},
				Controls:      []spec.ScreenControl{{Label: "Browse holiday boxes", Does: "opens the gift box details", LeadsTo: "boxes"}},
			},
			{
				ID: "boxes", Title: "Gift Box Details", Serves: []string{"O1"},
				Purpose:       "Pick a Pickup Window and send the box request.",
				PrimaryAction: spec.ScreenAction{Label: "Request a box", Effect: "sends the inquiry and shows the chosen Pickup Window on the confirmation"},
				Hierarchy:     []string{"the headline Pick your morning slot", "the Pickup Window rows with the slots left", "the Request a box button"},
				States: []spec.ScreenState{
					{Name: "open", Sees: "every Pickup Window with the number of slots left"},
					{Name: "full", Sees: "the full window disabled with a prompt to pick another"},
					{Name: "sent", Sees: "the confirmation with the chosen Pickup Window"},
				},
				Content:  spec.ScreenContent{Heading: "Pick your morning slot", Words: []string{"All boxes are packed 30 minutes before your selected pickup window."}},
				Controls: []spec.ScreenControl{{Label: "Request a box", Does: "sends the inquiry for the chosen Pickup Window"}},
			},
		},
		Glossary: []spec.Term{
			{Term: "Pickup Window", Meaning: "A two-hour morning or midday slot when reserved holiday boxes can be collected."},
		},
	}
}

func seedConvAsking(cfg Config, ri repoInfo) error {
	h := cfg.Home
	title := "Weekly pastry menu & pickup hours"
	if err := openConversation(h, ConvAsking, ClientEmail, title, ri); err != nil {
		return err
	}
	qs := []rolecontext.Question{
		{
			ID:          "q-hours",
			MustHave:    "core_journey",
			Text:        "Should holiday hours override the weekly schedule automatically, or stay manual?",
			Why:         "Decides whether we build a date-range override table or a single announcement banner.",
			Recommended: "Manual announcement banner for v1",
			Kind:        "single",
			Options: []rolecontext.QuestionOption{
				{Label: "Manual banner", Description: "Fastest to edit before holidays, zero calendar rules.", Tradeoff: "You edit it by hand before each holiday, so a forgotten edit shows the wrong hours.", Recommended: true},
				{Label: "Date-range overrides", Description: "Schedule closures weeks in advance.", Tradeoff: "Hours switch by themselves, though every closure needs a date range entered first."},
				{Label: "Seasonal schedule sets", Description: "Swap the whole week for a season.", Tradeoff: "Good for long summer hours, though it is heavy for a single holiday."},
			},
			AllowCustom: boolPtr(true),
		},
		{
			ID:          "q-soldout",
			MustHave:    "pages",
			Text:        "When a pastry sells out for the day, should it hide or show a 'Sold out' badge?",
			Why:         "Affects menu layout stability and customer expectations.",
			Recommended: "Show a muted 'Sold out' badge",
			Kind:        "single",
			Options: []rolecontext.QuestionOption{
				{Label: "Show 'Sold out' badge", Description: "Customers still see what you normally bake.", Tradeoff: "Regulars see the full menu, though a long sold-out list can look empty.", Recommended: true},
				{Label: "Hide until tomorrow", Description: "Menu only lists items available right now.", Tradeoff: "The menu stays short and tidy, though customers cannot tell a pastry is only sold out today."},
			},
			AllowCustom: boolPtr(true),
		},
	}
	if _, err := h.Append(ConvAsking, record.Event{
		Role:   rolecontext.Role,
		Type:   record.EvInput,
		Detail: map[string]any{"text": "We want a clean weekly pastry menu and pickup hours page for bakery regulars.", "by": ClientEmail},
	}); err != nil {
		return err
	}
	if _, err := h.Append(ConvAsking, record.Event{
		Role:   rolecontext.Role,
		Type:   record.EvQuestion,
		Detail: map[string]any{"text": qs[0].Text, "questions": len(qs)},
	}); err != nil {
		return err
	}
	return rolecontext.SeedState(h, ConvAsking, rolecontext.SeedInput{
		ProjectType: ri.Spec.projectType,
		Turns:       1,
		ChangeID:    "weekly-pastry-menu",
		MustHaves: spec.MustHaves{
			Goal:       spec.MustHave{Text: "Show the rotating weekly pastry lineup and daily pickup hours."},
			Users:      spec.MustHave{Text: "Neighborhood customers checking what is fresh before walking over."},
			Look:       spec.MustHave{Text: "Warm editorial typography, cream surface, high-contrast hours card."},
			OutOfScope: spec.MustHave{Text: "Online payments and delivery tracking."},
		},
		Questions: qs,
		Messages: []rolecontext.SeedMessage{
			{From: "person", Turn: 1, Text: "We want a clean weekly pastry menu and pickup hours page for bakery regulars."},
			{From: "factory", Turn: 1, Text: "Got it, a focused menu and pickup hours page without checkout. Two quick decisions before I finalize the spec:", Questions: qs},
		},
		Project: projectCtx(ri),
	})
}

type draftTurn struct {
	by      string
	request string
	reply   string
	trace   *rolecontext.Trace
}

func seedConvDrafting(cfg Config, ri repoInfo) error {
	h := cfg.Home
	if err := openConversation(h, ConvDrafting, OperatorEmail, "Birthday cake pre-orders page", ri); err != nil {
		return err
	}
	turns := []draftTurn{
		{
			by:      OperatorEmail,
			request: "We want a page where regulars can pre-order a birthday cake. Pick a size, a flavour, a pickup day, and leave a short message for the icing.",
			reply: "Got it: a pre-order page for birthday cakes, with no online payment. A customer picks:\n\n" +
				"- **Size**: 6, 8 or 10 inch\n" +
				"- **Flavour**: from the cakes you already bake\n" +
				"- **Pickup day**: a day at least 48 hours ahead\n" +
				"- **Icing message**: up to 40 characters\n\n" +
				"You get an email for every order. Is that the right shape?",
		},
		{
			by:      MemberEmail,
			request: "Yes. Also the bakery is closed on Mondays, so no pickup then.",
			reply: "Noted: **Monday is never offered** as a pickup day, and the 48 hour rule counts from the order.\n\n" +
				"One more thing I would add, tell me if you disagree: when a day already has **five cakes**, it shows as full so the kitchen is not overbooked.",
			trace: &rolecontext.Trace{
				Worked: 6,
				Steps: []rolecontext.TraceStep{{
					Kind:    rolecontext.TraceThought,
					Seconds: 6,
					Text:    "The bakery is closed on Mondays, so a 48 hour rule alone could still land on a Monday. The rule has to skip closed days when it counts, and the page must never offer one.\n\nA per-day limit is the usual way to keep a small kitchen from being overbooked, so I will suggest one instead of asking an open question.",
				}},
			},
		},
		{
			by:      OperatorEmail,
			request: "Five is too low for weekends, make it eight on Saturday and Sunday. Weekdays stay at five.\n\nCustomers should also get a confirmation page with the order number, and we want to be able to see all open orders in one list.",
			reply: "Updated. The limits are now:\n\n" +
				"| Day | Cakes per day |\n| --- | --- |\n| Tuesday to Friday | 5 |\n| Saturday and Sunday | 8 |\n| Monday | closed |\n\n" +
				"After sending, the customer lands on a confirmation page with the **order number** and the pickup day. You get an **orders list** with the newest first, and an order can be marked as picked up.\n\n" +
				"Left out for now: payment, delivery and accounts.",
			trace: &rolecontext.Trace{
				Worked: 62,
				Todo: []rolecontext.TodoItem{
					{Text: "Check what the page already offers for weekends", Status: rolecontext.TodoDone},
					{Text: "Change the daily limits and write them down", Status: rolecontext.TodoDone},
					{Text: "Add the confirmation page and the orders list to the plan", Status: rolecontext.TodoDone},
				},
				Steps: []rolecontext.TraceStep{
					{
						Kind:    rolecontext.TraceThought,
						Seconds: 9,
						Text:    "Two limits are needed now: weekdays and weekends. Saturday and Sunday are the busy days for birthdays, so they get a higher cap. Monday stays closed from the previous turn.",
					},
					{
						Kind:    rolecontext.TraceTool,
						Title:   "Opening days search",
						Command: "rg -n \"closed|opening|pickup\" src/pages src/content",
						Output:  "src/pages/hours.tsx:14:  { day: \"Monday\", closed: true },\nsrc/pages/hours.tsx:15:  { day: \"Tuesday\", opens: \"07:00\", closes: \"17:00\" },\nsrc/content/hours.json:3:  \"pickup\": \"Weekends 08:00 to 14:00\"\n3 matches in 2 files",
					},
					{
						Kind:    rolecontext.TraceThought,
						Seconds: 5,
						Text:    "The orders list needs a way to mark an order as picked up, otherwise it only grows. Newest first is the least surprising order for staff.",
					},
					{
						Kind:    rolecontext.TraceTool,
						Title:   "Plan",
						Command: "t12 spec write --section limits --section confirmation --section orders",
						Output:  "limits: 3 rows\nconfirmation: order number, pickup day\norders: list, mark as picked up\nplan written (3 sections)",
					},
				},
			},
		},
		{
			by:      OperatorEmail,
			request: "Can we also show allergens on each flavour? Some regulars ask every time.",
			reply: "Yes. Each flavour gets a short allergen line, for example *Contains gluten, eggs and milk*. It shows on the flavour picker and again on the confirmation page.\n\n" +
				"I need the allergen list for each flavour from you. Send it here in any format and I will add it to the spec.",
			trace: &rolecontext.Trace{
				Worked: 35,
				Todo: []rolecontext.TodoItem{
					{Text: "Add the allergen line to the flavour picker", Status: rolecontext.TodoDone},
					{Text: "Show it again on the confirmation page", Status: rolecontext.TodoDone},
					{Text: "Get the allergen list for each flavour", Status: rolecontext.TodoActive},
				},
				Steps: []rolecontext.TraceStep{
					{
						Kind:    rolecontext.TraceThought,
						Seconds: 9,
						Text:    "Allergens are a safety detail, so a guess is not acceptable. I can describe where they show, but the list itself has to come from the bakery.",
					},
					{
						Kind:    rolecontext.TraceTool,
						Title:   "Allergen search",
						Command: "rg -il \"allergen|gluten|nuts\" .",
						Output:  "no matches",
						Failed:  true,
					},
				},
			},
		},
	}
	for i, t := range turns {
		turn := i + 1
		if _, err := h.Append(ConvDrafting, record.Event{
			Role:   rolecontext.Role,
			Type:   record.EvInput,
			Detail: map[string]any{"text": t.request, "by": t.by, "turn": turn},
		}); err != nil {
			return err
		}
		if _, err := h.Append(ConvDrafting, record.Event{
			Role:   rolecontext.Role,
			Type:   record.EvSpecWritten,
			Detail: map[string]any{"draft": true, "turn": turn},
		}); err != nil {
			return err
		}
	}
	msgs := make([]rolecontext.SeedMessage, 0, 2*len(turns))
	for i, t := range turns {
		msgs = append(msgs,
			rolecontext.SeedMessage{From: "person", Turn: i + 1, Text: t.request},
			rolecontext.SeedMessage{From: "factory", Turn: i + 1, Text: t.reply, Trace: t.trace},
		)
	}
	return rolecontext.SeedState(h, ConvDrafting, rolecontext.SeedInput{
		ProjectType: ri.Spec.projectType,
		Turns:       len(turns),
		ChangeID:    "birthday-cake-preorders",
		MustHaves: spec.MustHaves{
			Goal:       spec.MustHave{Text: "Let regulars pre-order a birthday cake for a pickup day."},
			Users:      spec.MustHave{Text: "Bakery regulars and the staff who bake and hand over the cakes."},
			OutOfScope: spec.MustHave{Text: "Online payment, delivery and customer accounts."},
		},
		Messages: msgs,
		Project:  projectCtx(ri),
	})
}

func seedConvMockUI(cfg Config, ri repoInfo) error {
	h := cfg.Home
	title := "Seasonal holiday storefront mockup"
	if err := openConversation(h, ConvMockUI, OperatorEmail, title, ri); err != nil {
		return err
	}
	if _, err := h.Append(ConvMockUI, record.Event{
		Role:   rolecontext.Role,
		Type:   record.EvInput,
		Detail: map[string]any{"text": "Draft a seasonal holiday storefront landing screen and gift box showcase before we confirm.", "by": OperatorEmail},
	}); err != nil {
		return err
	}
	draft := bakeryMockUIChange(ConvMockUI)
	mock := &rolecontext.MockUISpec{
		Template: rolecontext.TemplateBlog,
		Mood:     "warm",
		Font:     "serif",
		Brand:    "Flour & Finch Bakery",
		Theme: rolecontext.MockTheme{
			Background: "#FAF6F0",
			Surface:    "#FFFFFF",
			Text:       "#1F1A17",
			Muted:      "#6B5E55",
			Primary:    "#9A3412",
			Secondary:  "#E7D8C9",
			Accent:     "#D97706",
		},
		Screens: []rolecontext.MockScreen{
			{
				ID:       "home",
				Name:     "Holiday Storefront",
				Eyebrow:  "WINTER BAKEHOUSE · DEC 12-24",
				Headline: "Warm loaves & holiday pastry boxes",
				Tagline:  "Baked fresh every morning on Elm Street. Reserve your holiday box for morning pickup.",
				Cta:      "Browse holiday boxes",
				Layout:   "detail",
				Items: []rolecontext.MockItem{
					{Title: "Cardamom Morning Buns", Text: "Laminated brioche rolled with freshly ground cardamom.", Meta: "$5.50", Emoji: "🥐"},
					{Title: "Winter Citrus Galette", Text: "Blood orange and almond frangipane in flaky rye crust.", Meta: "$7.00", Emoji: "🍊"},
					{Title: "Holiday Tin (12-piece)", Text: "Assorted shortbread, ginger molasses, and hazelnut sablés.", Meta: "$38.00", Emoji: "🎁"},
				},
			},
			{
				ID:       "boxes",
				Name:     "Gift Box Details",
				Eyebrow:  "PRE-ORDER MENU",
				Headline: "Pick your morning slot",
				Tagline:  "All boxes are packed 30 minutes before your selected pickup window.",
				Cta:      "Request a box",
				Layout:   "list",
				Items: []rolecontext.MockItem{
					{Title: "Morning Slot (8:00-10:00)", Text: "Best for warm viennoiserie.", Meta: "14 slots left"},
					{Title: "Midday Slot (11:00-14:00)", Text: "Includes sourdough boules and galettes.", Meta: "9 slots left"},
				},
			},
		},
	}
	if err := rolecontext.SeedState(h, ConvMockUI, rolecontext.SeedInput{
		ProjectType: ri.Spec.projectType,
		Turns:       2,
		ChangeID:    draft.ID,
		MustHaves:   draft.MustHaves,
		Draft:       &draft,
		Messages: []rolecontext.SeedMessage{
			{From: "person", Turn: 1, Text: "Draft a seasonal holiday storefront landing screen and gift box showcase before we confirm."},
			{From: "factory", Turn: 1, Text: "I've put together a two-screen visual mockup (Holiday Storefront and Gift Box Details). Leave inline pins on anything you'd like adjusted before confirming."},
		},
		MockUI:  mock,
		MockRev: 1,
		Project: projectCtx(ri),
	}); err != nil {
		return err
	}
	_, err := rolecontext.AddMockComment(h, ConvMockUI, rolecontext.MockComment{
		Screen:   "home",
		Device:   "desktop",
		Selector: "h1",
		Label:    "Hero headline",
		X:        0.35,
		Y:        0.22,
		PageX:    0.35,
		PageY:    0.22,
		ViewW:    1280,
		ViewH:    800,
		Note:     "Bump contrast on the pickup date eyebrow and mention weekend hours.",
		By:       OperatorEmail,
		At:       cfg.Now.Add(-20 * time.Minute).Unix(),
	})
	return err
}

func seedConvBuilding(cfg Config, ri repoInfo, rec *metrics.Recorder) error {
	h := cfg.Home
	now := cfg.Now
	draft := bakeryAllergenChange(ConvBuilding)
	if err := openConversation(h, ConvBuilding, OperatorEmail, draft.Title, ri); err != nil {
		return err
	}
	if err := rolecontext.SeedState(h, ConvBuilding, rolecontext.SeedInput{
		ProjectType: ri.Spec.projectType,
		Turns:       2,
		ChangeID:    draft.ID,
		MustHaves:   draft.MustHaves,
		Draft:       &draft,
		Confirmed: &rolecontext.SeedConfirmation{
			Acceptor:         OperatorEmail,
			Commit:           ri.StagingSHA,
			Decision:         "d-confirm-003",
			CatalogueVersion: 1,
			ChangeID:         draft.ID,
		},
		Messages: []rolecontext.SeedMessage{
			{From: "person", Turn: 1, Text: "Add an allergen filter to the menu and a pickup order inquiry form."},
			{From: "factory", Turn: 1, Text: "Spec confirmed on staging. Splitting into three lanes: hero-header, menu-catalog, and order-inquiry."},
		},
		Project: projectCtx(ri),
	}); err != nil {
		return err
	}
	if err := bindProject(h, ConvBuilding, draft.ID, ri); err != nil {
		return err
	}
	if _, err := h.Append(ConvBuilding, record.Event{
		Type:   record.EvConfirmed,
		Detail: map[string]any{"by": OperatorEmail, "change": draft.ID, "commit": ri.StagingSHA},
	}); err != nil {
		return err
	}
	if _, err := h.Append(ConvBuilding, record.Event{
		Type:   orchestrator.EvFlowChosen,
		Detail: map[string]any{"flow": "team"},
	}); err != nil {
		return err
	}

	lanes := []struct{ id, title string }{
		{"hero-header", "Storefront header & hours strip"},
		{"menu-catalog", "Allergen filter & menu cards"},
		{"order-inquiry", "Pickup inquiry form & rate guard"},
	}
	for _, l := range lanes {
		if _, err := h.Append(ConvBuilding, record.Event{
			Lane:   l.id,
			Type:   orchestrator.EvTaskAdded,
			Detail: map[string]any{"id": l.id, "title": l.title},
		}); err != nil {
			return err
		}
	}

	evRef, err := h.Evidence(ConvBuilding, "hero-header", "qc", "unit-test.log", []byte("PASS src/header.test.tsx (6 tests, 42ms)\n"))
	if err != nil {
		return err
	}
	if err := completeSteps(h, ConvBuilding, "hero-header", fullLaneSteps); err != nil {
		return err
	}
	if _, err := h.WriteReport(record.RoleReport{
		Role:     "qc",
		Request:  ConvBuilding,
		Lane:     "hero-header",
		Step:     orchestrator.QC,
		Verdict:  record.Pass,
		Did:      []string{"Ran unit, typecheck, and lint tiers for hero-header"},
		Done:     []string{"All 6 header tests pass in 42ms"},
		NotDone:  []string{},
		Next:     "code-review",
		Evidence: []record.Ref{evRef},
		Checks:   []record.CheckResult{{Name: "unit", Status: "pass", Coverage: record.CoverageRan, Detail: "6 tests in 42ms"}},
		Started:  now.Add(-55 * time.Minute),
		Ended:    now.Add(-52 * time.Minute),
		Cost:     record.Cost{Harness: "agy", Model: "gemini-4-neon", Tokens: 20500, USD: 0.09, Seconds: 180},
	}); err != nil {
		return err
	}
	if err := finishLane(h, ConvBuilding, "hero-header", ri); err != nil {
		return err
	}

	if err := completeSteps(h, ConvBuilding, "menu-catalog", []string{orchestrator.Analyze, orchestrator.Engineer, orchestrator.QC}); err != nil {
		return err
	}
	if err := h.StepStarted(ConvBuilding, "menu-catalog", orchestrator.CodeReview); err != nil {
		return err
	}
	if _, err := h.WriteReport(record.RoleReport{
		Role:    "engineer",
		Request: ConvBuilding,
		Lane:    "menu-catalog",
		Step:    orchestrator.Engineer,
		Verdict: record.Pass,
		Did:     []string{"Implemented nut-free, gluten-free, and vegan filter chips"},
		Done:    []string{"Added unit tests covering multi-filter intersection"},
		NotDone: []string{},
		Next:    "qc",
		Started: now.Add(-45 * time.Minute),
		Ended:   now.Add(-34 * time.Minute),
		Cost:    record.Cost{Harness: "omp", Model: "anthropic/claude-sonnet-5-5", Tokens: 64000, USD: 0.31, Seconds: 660},
	}); err != nil {
		return err
	}

	if err := completeSteps(h, ConvBuilding, "order-inquiry", []string{orchestrator.Analyze, orchestrator.Engineer}); err != nil {
		return err
	}
	if err := h.StepStarted(ConvBuilding, "order-inquiry", orchestrator.RedTeam); err != nil {
		return err
	}
	if _, err := h.WriteReport(record.RoleReport{
		Role:    "red-team",
		Request: ConvBuilding,
		Lane:    "order-inquiry",
		Step:    orchestrator.RedTeam,
		Verdict: record.Fail,
		Did:     []string{"Replayed inquiry POST endpoint with missing rate-limit header"},
		Done:    []string{"Verified XSS escaping on customer note field"},
		NotDone: []string{"Rate limit guard on /api/inquiries"},
		Next:    "engineer",
		Findings: []record.Finding{
			{
				ID:       "RT-01",
				Severity: record.Blocking,
				Path:     "src/api/inquiries.ts",
				Line:     44,
				Message:  "POST /api/inquiries accepts unbounded burst requests without per-IP throttling.",
			},
		},
		Started: now.Add(-22 * time.Minute),
		Ended:   now.Add(-17 * time.Minute),
		Cost:    record.Cost{Harness: "agy", Model: "gemini-4-neon", Tokens: 35400, USD: 0.17, Seconds: 300},
	}); err != nil {
		return err
	}
	if _, err := h.Append(ConvBuilding, record.Event{
		Lane:   "order-inquiry",
		Step:   orchestrator.RedTeam,
		Type:   record.EvProblem,
		Detail: map[string]any{"reason": "[blocking] POST /api/inquiries accepts unbounded burst requests without per-IP throttling."},
	}); err != nil {
		return err
	}
	if _, err := h.WriteDecision(record.Decision{
		ID:         "d-allergen-url-state",
		Request:    ConvBuilding,
		Lane:       "menu-catalog",
		Kind:       "design",
		Question:   "Keep selected allergen filters in the URL query string or local component state?",
		Options:    []string{"URL query string (?allergen=nut-free)", "Component state only"},
		Choice:     "URL query string (?allergen=nut-free)",
		Reason:     "Lets customers bookmark or share a filtered menu link with family.",
		By:         OperatorEmail,
		Changeable: true,
		Time:       now.Add(-40 * time.Minute),
	}); err != nil {
		return err
	}

	if err := approvals.AskWithID(h, approvals.Approval{
		ID:      SeedApprovalID,
		Request: ConvBuilding,
		Lane:    "order-inquiry",
		Role:    "engineer",
		Harness: "agy",
		Command: "npm install express-rate-limit@7.5.0 --save-exact",
		Cwd:     ri.Dir,
		AskedAt: now.UTC().Format(time.RFC3339),
	}); err != nil {
		return err
	}

	spans := []metrics.Span{
		{
			ID: "devseed-span-1", Conversation: ConvBuilding, Project: ProjectBakery, Lane: "", Role: "strategist",
			Harness: "agy", Model: "gemini-4-neon", Started: now.Add(-75 * time.Minute), Ended: now.Add(-68 * time.Minute),
			TokensIn: 24500, TokensOut: 3800, CacheRead: 9000, CostUSD: 0.14, CostSource: "seed", ToolCalls: 6, Exit: "ok",
		},
		{
			ID: "devseed-span-2", Conversation: ConvBuilding, Project: ProjectBakery, Lane: "hero-header", Role: "analyzer",
			Harness: "agy", Model: "gemini-4-neon", Started: now.Add(-67 * time.Minute), Ended: now.Add(-63 * time.Minute),
			TokensIn: 19200, TokensOut: 2600, CacheRead: 11000, CostUSD: 0.10, CostSource: "seed", ToolCalls: 5, Exit: "ok",
		},
		{
			ID: "devseed-span-3", Conversation: ConvBuilding, Project: ProjectBakery, Lane: "hero-header", Role: "engineer",
			Harness: "agy", Model: "gemini-4-neon", Started: now.Add(-63 * time.Minute), Ended: now.Add(-55 * time.Minute),
			TokensIn: 48600, TokensOut: 8900, CacheRead: 22000, CostUSD: 0.27, CostSource: "seed", ToolCalls: 14, Exit: "ok",
		},
		{
			ID: "devseed-span-4", Conversation: ConvBuilding, Project: ProjectBakery, Lane: "menu-catalog", Role: "engineer",
			Harness: "omp", Model: "anthropic/claude-sonnet-5-5", Started: now.Add(-54 * time.Minute), Ended: now.Add(-41 * time.Minute),
			TokensIn: 61000, TokensOut: 11400, CacheRead: 28000, CostUSD: 0.42, CostSource: "seed", ToolCalls: 19, ToolFailures: 1, Exit: "ok",
		},
		{
			ID: "devseed-span-5", Conversation: ConvBuilding, Project: ProjectBakery, Lane: "order-inquiry", Role: "red-team",
			Harness: "agy", Model: "gemini-4-neon", Started: now.Add(-22 * time.Minute), Ended: now.Add(-17 * time.Minute),
			TokensIn: 31000, TokensOut: 4400, CacheRead: 12000, CostUSD: 0.17, CostSource: "seed", ToolCalls: 8, ToolFailures: 1, Exit: "fail",
		},
	}
	for _, s := range spans {
		rec.Span(s)
	}
	rec.Wait(metrics.Wait{
		ID: "devseed-wait-1", Conversation: ConvBuilding, Project: ProjectBakery, Lane: "order-inquiry",
		Kind: "approval", WaitingOn: OperatorEmail, Asked: now.Add(-10 * time.Minute),
	})
	rec.Samples(
		metrics.Sample{
			Key: "devseed-s-mut-1", Scope: "code", Metric: metrics.CodeMutationScore, Value: 88.5, Unit: "%",
			Project: ProjectBakery, Conversation: ConvBuilding, At: now.Add(-50 * time.Minute), Source: "seed",
		},
		metrics.Sample{
			Key: "devseed-s-axe-1", Scope: metrics.ScopeUI, Metric: metrics.UIAxeViolations, Value: 0, Unit: "count",
			Project: ProjectBakery, Conversation: ConvBuilding, At: now.Add(-48 * time.Minute), Source: "seed",
		},
		metrics.Sample{
			Key: "devseed-s-q-1", Scope: "questions", Metric: metrics.QuestionsAsked, Value: 2, Unit: "count",
			Project: ProjectBakery, Conversation: ConvBuilding, At: now.Add(-78 * time.Minute), Source: "seed",
		},
	)
	return nil
}

func seedConvSignoff(cfg Config, ri repoInfo, op access.User, rec *metrics.Recorder) error {
	h := cfg.Home
	now := cfg.Now
	draft := bakeryCateringChange(ConvSignoff)
	if err := openConversation(h, ConvSignoff, ClientEmail, draft.Title, ri); err != nil {
		return err
	}
	if err := rolecontext.SeedState(h, ConvSignoff, rolecontext.SeedInput{
		ProjectType: ri.Spec.projectType,
		Turns:       2,
		ChangeID:    draft.ID,
		MustHaves:   draft.MustHaves,
		Draft:       &draft,
		Confirmed: &rolecontext.SeedConfirmation{
			Acceptor:         ClientEmail,
			Commit:           ri.StagingSHA,
			Decision:         "d-confirm-004",
			CatalogueVersion: 1,
			ChangeID:         draft.ID,
		},
		Messages: []rolecontext.SeedMessage{
			{From: "person", Turn: 1, Text: "Add a catering quote calculator for office pastry platters."},
			{From: "factory", Turn: 1, Text: "All lanes are green on staging and release checks passed. Ready for bug bash and sign-off."},
		},
		Project: projectCtx(ri),
	}); err != nil {
		return err
	}
	if err := bindProject(h, ConvSignoff, draft.ID, ri); err != nil {
		return err
	}
	if _, err := h.Append(ConvSignoff, record.Event{
		Type:   record.EvConfirmed,
		Detail: map[string]any{"by": ClientEmail, "change": draft.ID, "commit": ri.StagingSHA},
	}); err != nil {
		return err
	}
	if _, err := h.Append(ConvSignoff, record.Event{
		Lane:   "quote-calc",
		Type:   orchestrator.EvTaskAdded,
		Detail: map[string]any{"id": "quote-calc", "title": "Catering quote estimator"},
	}); err != nil {
		return err
	}
	if err := completeSteps(h, ConvSignoff, "quote-calc", fullLaneSteps); err != nil {
		return err
	}
	if err := finishLane(h, ConvSignoff, "quote-calc", ri); err != nil {
		return err
	}
	if _, err := h.Append(ConvSignoff, record.Event{
		Type: record.EvUATResult,
		Detail: map[string]any{
			"step":   1,
			"result": "pass",
			"note":   "Verified platter headcount totals on mobile and desktop.",
			"by":     ClientEmail,
		},
	}); err != nil {
		return err
	}
	if err := release.LedgerOf(h, ProjectBakery).SaveChecks(release.Checks{
		Tree:   ri.StagingTree,
		Commit: ri.StagingSHA,
		At:     record.Unix(now.Add(-15 * time.Minute)),
		Checks: []release.Check{
			{Name: "unit", Verdict: "pass", Findings: 0},
			{Name: "e2e", Verdict: "pass", Findings: 0},
			{Name: "red-team", Verdict: "pass", Findings: 0},
			{Name: "ui-check", Verdict: "pass", Findings: 0},
		},
	}); err != nil {
		return err
	}
	if _, err := cfg.Access.InviteTester(h, op, ConvSignoff, MemberEmail); err != nil {
		return err
	}
	rec.Span(metrics.Span{
		ID: "devseed-span-signoff-1", Conversation: ConvSignoff, Project: ProjectBakery, Lane: "quote-calc", Role: "engineer",
		Harness: "agy", Model: "gemini-4-neon", Started: now.Add(-3 * time.Hour), Ended: now.Add(-165 * time.Minute),
		TokensIn: 38200, TokensOut: 7200, CacheRead: 16000, CostUSD: 0.21, CostSource: "seed", ToolCalls: 11, Exit: "ok",
	})
	return nil
}
