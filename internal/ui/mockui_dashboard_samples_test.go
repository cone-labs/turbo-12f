package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func dashItem(title, text, meta string) rolecontext.MockItem {
	return rolecontext.MockItem{Title: title, Text: text, Meta: meta}
}

func dashDone(title, text, meta string) rolecontext.MockItem {
	return rolecontext.MockItem{Title: title, Text: text, Meta: meta, Emoji: "✅"}
}

// householdSpec is a family budget with a few things around it: the shape the budget reference (FlyBudget) is for.
func householdSpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateDashboard, Mood: "calm", Font: "sans", Brand: "Fairhaven Household",
		Theme: sampleTheme("#ffffff", "#f8fafc", "#0f172a", "#475569", "#0f766e", "#1d4ed8", "#b45309"),
		Screens: []rolecontext.MockScreen{
			{ID: "budget", Name: "Budget", Eyebrow: "December 2026", Headline: "Budget", Tagline: "You have $240 left to spend this month, and Groceries is nearly used up.", Cta: "Log expense",
				Items: []rolecontext.MockItem{
					dashItem("Rent", "Landlord, due on the 1st", "$1,850 / $1,850 limit"),
					dashItem("Groceries", "Market and the corner shop", "$682 / $730 limit"),
					dashItem("Restaurants", "", "$180 / $220 limit"),
					dashItem("Coffee shops", "", "$27 / $65 limit"),
					dashItem("Gas", "", "$41 / $130 limit"),
					dashItem("Clothing", "Winter coat for Ana", "$277 / $255 limit"),
					dashItem("Electric", "", "$118 / $165 limit"),
					dashItem("Internet", "Fibre, paid in full", "$65 / $65 limit"),
				}},
			{ID: "tasks", Name: "Tasks", Eyebrow: "This week", Headline: "Household tasks", Tagline: "Four things are open and one is overdue.", Cta: "Add task",
				Items: []rolecontext.MockItem{
					dashDone("Pay the water bill", "Reference on the paper letter", "Done"),
					dashItem("Renew the car insurance", "Quote from Allianz is in the shared folder", "Overdue"),
					dashItem("Book the boiler service", "Ask for a morning slot", "Waiting for the plumber"),
					dashItem("Return the library books", "", "This week"),
					dashItem("Sort receipts for the tax return", "Folder on the desk", "Saturday"),
				}},
			{ID: "today", Name: "Today", Eyebrow: "Thursday 10 December", Headline: "Today", Tagline: "Five blocks, the plumber comes at 14:00.", Cta: "Add block",
				Items: []rolecontext.MockItem{
					dashItem("School run", "Leo and Mia", "08:15 – 09:00"),
					dashItem("Call the insurer", "About the renewal quote", "10:00 – 10:30"),
					dashItem("Groceries pickup", "Order is under Fairhaven", "12:30 – 13:15"),
					dashItem("Plumber visit", "Boiler check and a radiator bleed", "14:00 – 16:00"),
					dashItem("Dinner prep", "Lentil soup, bread from yesterday", "18:00 – 19:00"),
				}},
			{ID: "projects", Name: "Home projects", Eyebrow: "Kitchen and garden", Headline: "Home projects", Tagline: "Three jobs are in progress.", Cta: "Add project",
				Items: []rolecontext.MockItem{
					dashItem("Get three quotes for the kitchen", "Ask Sam about his fitter", "Planning · Ana"),
					dashItem("Choose the worktop", "Oak or quartz, samples arrive Friday", "Planning · Ana"),
					dashItem("Repaint the hallway", "Warm white, two coats", "Doing · Sam"),
					dashItem("Fix the garden gate", "New hinges bought", "Doing · Sam"),
					dashItem("Replace the bathroom tap", "", "Done · Sam"),
					dashItem("Clear the shed", "", "Backlog · Ana"),
				}},
			{ID: "settings", Name: "Settings", Headline: "Settings",
				Items: []rolecontext.MockItem{dashItem("Monthly rollover", "Unspent money carries to next month", "On"), dashItem("Currency", "", "US dollar"), dashItem("Weekly summary email", "", "Off"), dashItem("Export", "A CSV of every expense", "")}},
		},
	}
}

// studioSpec is a small design studio's back office: invoices, hours against a plan and a pipeline.
func studioSpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateDashboard, Mood: "bold", Font: "sans", Brand: "Northwind Studio",
		Theme: sampleTheme("#f7f7f2", "#ffffff", "#1a1a17", "#55554d", "#c2410c", "#0e7490", "#a16207"),
		Screens: []rolecontext.MockScreen{
			{ID: "hours", Name: "Hours", Eyebrow: "Week 50", Headline: "Hours this week", Tagline: "The team has booked 112 of 160 planned hours.", Cta: "Log hours",
				Items: []rolecontext.MockItem{
					dashItem("Harbour Café identity", "Logo, menu and signage", "34 / 40 hours"),
					dashItem("Linden Clinic website", "Booking flow and content", "28 / 60 hours"),
					dashItem("Ostrava Rail annual report", "Layout and charts", "36 / 36 hours"),
					dashItem("Studio admin", "", "14 / 24 hours"),
				}},
			{ID: "invoices", Name: "Invoices", Eyebrow: "Autumn", Headline: "Invoices", Tagline: "Two invoices are waiting for payment.", Cta: "New invoice",
				Items: []rolecontext.MockItem{
					dashItem("INV-1042 · Harbour Café", "Deposit, 50%", "Paid"),
					dashItem("INV-1043 · Linden Clinic", "Discovery workshop", "Overdue"),
					dashItem("INV-1044 · Ostrava Rail", "Annual report, milestone two", "Sent"),
					dashItem("INV-1045 · Harbour Café", "Signage artwork", "Draft"),
				}},
			{ID: "pipeline", Name: "Pipeline", Eyebrow: "Q1", Headline: "Pipeline", Tagline: "Six enquiries, two proposals out.", Cta: "Add lead",
				Items: []rolecontext.MockItem{
					dashItem("Greenway Cycles", "Brand refresh", "Enquiry · Ana"),
					dashItem("Pellet & Co", "Packaging", "Enquiry · Bo"),
					dashItem("Harlow Council", "Wayfinding", "Proposal · Ana"),
					dashItem("Mossop Books", "Website", "Proposal · Cy"),
					dashItem("Ostrava Rail", "Annual report", "Won · Bo"),
					dashItem("Linden Clinic", "Website", "Won · Cy"),
				}},
		},
	}
}

// bakerySpec is a bakery's back office: what is in the oven, the morning's deliveries and the stock in the pantry.
func bakerySpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateDashboard, Mood: "warm", Font: "serif", Brand: "Corner Bakery",
		Theme: sampleTheme("#fffbf5", "#ffffff", "#1c1917", "#57534e", "#9a3412", "#78350f", "#d97706"),
		Screens: []rolecontext.MockScreen{
			{ID: "orders", Name: "Orders", Eyebrow: "Friday", Headline: "Orders", Tagline: "Eleven orders for tomorrow, three are packed.", Cta: "New order",
				Items: []rolecontext.MockItem{
					dashItem("Sourdough x4", "Hollis Café", "Baking · 06:30"),
					dashItem("Croissants x24", "Hollis Café", "Baking · 06:30"),
					dashItem("Rye loaf x2", "Mrs Okafor", "Packed · 07:15"),
					dashItem("Birthday cake", "Order for Saturday 14:00", "Packed · 07:15"),
					dashItem("Seeded baguettes x10", "Riverside School", "Delivered · 07:45"),
				}},
			{ID: "deliveries", Name: "Deliveries", Eyebrow: "Friday 11 December", Headline: "Deliveries", Cta: "Add stop",
				Items: []rolecontext.MockItem{
					dashItem("Hollis Café", "Back door, ring twice", "06:45 – 07:15"),
					dashItem("Riverside School", "Reception", "07:30 – 08:00"),
					dashItem("Mrs Okafor", "Leave on the porch", "07:45 – 08:15"),
					dashItem("Harbour Hotel", "Kitchen entrance", "08:30 – 09:15"),
				}},
			{ID: "pantry", Name: "Pantry", Eyebrow: "Stock", Headline: "Pantry", Tagline: "Flour is running low.", Cta: "Order stock",
				Items: []rolecontext.MockItem{
					dashItem("Wheat flour", "Order more before Monday", "18 / 25 kg"),
					dashItem("Rye flour", "", "6 / 10 kg"),
					dashItem("Butter", "", "9 / 12 kg"),
					dashItem("Yeast", "", "2 / 4 kg"),
				}},
		},
	}
}

// sproutPlaySpec is the phone app in its playful flavour: the same habits, rows as rewards and a tree that grows.
func sproutPlaySpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateMobileApp, Mood: "playful", Font: "rounded", Brand: "SproutDo",
		Theme: sampleTheme("#f4faf2", "#ffffff", "#17301f", "#4a6a54", "#2e7d32", "#38bdf8", "#e08a00"),
		Screens: []rolecontext.MockScreen{
			{ID: "today", Name: "Today", Eyebrow: "Tuesday 9 December", Headline: "Today", Tagline: "3 goals left today!", Cta: "Add habit",
				Items: []rolecontext.MockItem{
					dashDone("Drink two litres of water", "", "5 coins"),
					dashDone("Get out of bed before eight", "", "5 coins"),
					dashItem("Read ten pages", "Before bed", "5 coins"),
					dashItem("Stretch for five minutes", "", "5 coins"),
					dashItem("Water the basil", "Window shelf", "10 coins"),
				}},
			{ID: "streaks", Name: "Streaks", Eyebrow: "Last 7 days", Headline: "Streaks", Tagline: "Days you kept each habit this week.",
				Items: []rolecontext.MockItem{dashItem("Water", "", "6 / 7 days"), dashItem("Reading", "", "4 / 7 days"), dashItem("Stretching", "", "2 / 7 days"), dashItem("Walking", "", "7 / 7 days")}},
			{ID: "new-habit", Name: "New habit", Headline: "New habit", Cta: "Save habit",
				Items: []rolecontext.MockItem{dashItem("Name", "What do you want to keep doing", ""), dashItem("Repeat", "", "Every day"), dashItem("Reminder", "", "08:00"), dashItem("Notes", "", "")}},
			{ID: "settings", Name: "Settings", Headline: "Settings",
				Items: []rolecontext.MockItem{dashItem("Daily reminder", "", "On"), dashItem("Week starts on", "", "Monday"), dashItem("Sound", "", "Off"), dashItem("Export data", "A CSV of every habit and day", "")}},
		},
	}
}

// quillSpec is a calm task app with five screens: the pill shows four of them at a time.
func quillSpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateMobileApp, Mood: "calm", Font: "sans", Brand: "Quill Tasks",
		Theme: sampleTheme("#ffffff", "#f8fafc", "#17191c", "#5c6169", "#047857", "#0891b2", "#8a5200"),
		Screens: []rolecontext.MockScreen{
			{ID: "today", Name: "Today", Eyebrow: "Thursday, Dec 10 · 9h planned", Headline: "Today", Tagline: "Three things matter today. 10 tasks are late and today holds 8h 45m of work.", Cta: "Add a task",
				Items: []rolecontext.MockItem{
					dashDone("Measure the hallway", "Home renovation", "20m"),
					dashDone("Send the invoice to Linden", "Q4 launch", "15m"),
					dashItem("Draft the conference talk", "Work · deep-work", "2h"),
					dashItem("Landing page hero", "Q4 launch", "Overdue"),
					dashItem("Pick paint colours", "Home renovation", "This week"),
					dashItem("Launch email sequence", "Q4 launch", "1h 30m"),
				}},
			{ID: "calendar", Name: "Calendar", Headline: "Thursday, Dec 10", Cta: "Add event",
				Items: []rolecontext.MockItem{dashItem("Measure the hallway", "Home renovation", "08:30 – 09:30"), dashItem("Team standup", "", "10:00 – 10:15"), dashItem("Draft the conference talk", "Work", "13:00 – 15:00"), dashItem("1:1 with Chen", "", "16:00 – 16:30")}},
			{ID: "projects", Name: "Projects", Eyebrow: "Work", Headline: "Work", Cta: "Add a task",
				Items: []rolecontext.MockItem{dashItem("Review pull request #42", "", "Doing · Dec 9"), dashItem("Write release notes for v1.0", "", "Doing · Dec 9"), dashItem("Plan the team offsite", "", "Next · Tomorrow"), dashItem("Draft the conference talk", "", "Next · Today"), dashItem("1:1 with Chen", "", "Done · Dec 9")}},
			{ID: "stats", Name: "Hours", Eyebrow: "This week", Headline: "Hours planned", Tagline: "The week holds 31 of 40 hours.",
				Items: []rolecontext.MockItem{dashItem("Work", "", "18 / 20 hours"), dashItem("Home renovation", "", "9 / 12 hours"), dashItem("Side project", "", "4 / 8 hours")}},
			{ID: "settings", Name: "Settings", Headline: "Settings",
				Items: []rolecontext.MockItem{dashItem("Daily summary", "", "On"), dashItem("Default reminder", "", "10 minutes before"), dashItem("Dark mode", "", "Off")}},
		},
	}
}

func dashboardSamples() map[string]rolecontext.MockUISpec {
	return map[string]rolecontext.MockUISpec{
		"dash-household": householdSpec(), "dash-studio": studioSpec(), "dash-bakery": bakerySpec(), "dash-planner": plannerMock(), "dash-two": twoScreens(householdSpec()), "dash-festive": festive(householdSpec()),
		"phone-sprout": sproutPlaySpec(), "phone-quill": quillSpec(),
	}
}

// TestWriteDashboardSamples writes every screen of the dashboard and phone-app samples in every design and device.
func TestWriteDashboardSamples(t *testing.T) {
	dir := os.Getenv("T12_MOCK_HTML_DIR")
	if dir == "" {
		t.Skip("T12_MOCK_HTML_DIR names the folder the sample pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, spec := range dashboardSamples() {
		for _, s := range spec.Screens {
			for _, design := range allDesigns {
				for _, device := range []string{"desktop", "tablet", "mobile"} {
					doc := renderDrawnMockUI(spec, s.ID, device, design, "n", mockNow)
					if err := os.WriteFile(filepath.Join(dir, name+"__"+s.ID+"__"+design+"__"+device+".html"), []byte(doc), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}

func TestEveryDashboardSampleIsAWholePage(t *testing.T) {
	for name, spec := range dashboardSamples() {
		for _, s := range spec.Screens {
			doc := renderDrawnMockUI(spec, s.ID, "desktop", designBrand, "n", mockNow)
			if !strings.Contains(doc, "<h1>") || strings.Contains(doc, "%!") {
				t.Errorf("%s/%s is not a whole page", name, s.ID)
			}
		}
	}
}

func twoScreens(s rolecontext.MockUISpec) rolecontext.MockUISpec {
	s.Screens = s.Screens[:2]
	return s
}

func festive(s rolecontext.MockUISpec) rolecontext.MockUISpec {
	s.Mood = "festive"
	return s
}
