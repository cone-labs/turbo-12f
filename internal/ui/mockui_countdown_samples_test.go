package ui

import (
	"os"
	"path/filepath"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Wedding page: serif, elegant (the Aisle flavour), names as the hero, place in the tagline.
func cdWeddingSpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateCountdown, Mood: "elegant", Font: "serif", Brand: "Ines & Rafael",
		Theme: sampleTheme("#f7f5f0", "#fbfbf8", "#1a1a1a", "#5f5e5a", "#7a3b2e", "#a8754f", "#b08d57"),
		Screens: []rolecontext.MockScreen{
			{ID: "home", Name: "Wedding", Eyebrow: "You are invited", Headline: "Ines & Rafael", Tagline: "Quinta do Vale, Porto", Cta: "Say you are coming", Target: "2027-06-12T16:00:00",
				Items: []rolecontext.MockItem{
					{Title: "Ceremony in the garden", Text: "Seats from 15:30, the ceremony is short", Meta: "16:00"},
					{Title: "Drinks on the terrace", Text: "Music and canapés while we take photographs", Meta: "17:00"},
					{Title: "Dinner under the pergola", Text: "Long tables, tell us about allergies when you reply", Meta: "19:00"},
					{Title: "First dance", Text: "Then the floor is yours", Meta: "21:30"},
					{Title: "Cake and coffee", Text: "Bolo de noiva from the quinta's own kitchen", Meta: "22:30"},
					{Title: "Last bus to the hotel", Text: "Leaves from the gate, back at midnight", Meta: "00:00"},
				}},
			{ID: "rsvp", Name: "RSVP", Eyebrow: "Your reply", Headline: "Will you join us?", Tagline: "Please reply by 1 May so we can plan the tables.", Cta: "Send reply",
				Items: []rolecontext.MockItem{{Title: "Full name", Meta: "Your name"}, {Title: "Guests", Meta: "2"}, {Title: "Dietary needs", Text: "Anything the kitchen should know"}, {Title: "Message", Text: "A note for the couple"}}},
			{ID: "travel", Name: "Travel", Headline: "Getting there", Tagline: "Porto airport is 25 minutes from the quinta.",
				Items: []rolecontext.MockItem{{Title: "Airport", Text: "Francisco Sá Carneiro, taxis wait outside arrivals", Meta: "25 min"}, {Title: "Hotel block", Text: "Quote Ines & Rafael at the Hotel Infante", Meta: "€120 a night"}, {Title: "Shuttle", Text: "Leaves the hotel at 14:45 and returns at midnight", Meta: "Free"}}},
		},
	}
}

// Conference launch: sans, bold (the Config flavour), date, place and action in one strip.
func cdLaunchSpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateCountdown, Mood: "bold", Font: "sans", Brand: "Harbour Day",
		Theme: sampleTheme("#ffffff", "#f5f5f5", "#111111", "#595959", "#12c76f", "#ff5a1f", "#7b61ff"),
		Screens: []rolecontext.MockScreen{
			{ID: "home", Name: "Event", Eyebrow: "Early tickets on sale now", Headline: "Seven talks about running a small shop well", Tagline: "Fish Market Hall, Bergen", Cta: "Get tickets", Target: "2027-05-25T09:00:00",
				Items: []rolecontext.MockItem{
					{Title: "Doors and coffee", Text: "Registration opens in the foyer", Meta: "08:30"},
					{Title: "Opening talk", Text: "Why small shops win on service", Meta: "09:30"},
					{Title: "Window displays that sell", Text: "Three shopfronts, rebuilt in twenty minutes", Meta: "11:00"},
					{Title: "Lunch", Text: "Local fish and vegetarian plates", Meta: "12:30"},
					{Title: "Pricing without fear", Text: "What a baker, a florist and a bike shop charge", Meta: "14:00"},
					{Title: "Hiring your first employee", Text: "Contracts, trial days and the first month", Meta: "15:00"},
					{Title: "Closing panel", Text: "Four owners, one hard question each", Meta: "16:00"},
				}},
			{ID: "register", Name: "Register", Headline: "Reserve your ticket", Tagline: "Tickets include lunch and coffee all day.", Cta: "Reserve ticket",
				Items: []rolecontext.MockItem{{Title: "Full name", Meta: "Your name"}, {Title: "Email", Meta: "you@example.com"}, {Title: "Ticket", Meta: "One day pass"}, {Title: "Dietary needs", Text: "Anything the kitchen should know"}}},
		},
	}
}

// Birthday: festive and rounded, so the centred elegant page with a warm project palette.
func cdBirthdaySpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateCountdown, Mood: "festive", Font: "rounded", Brand: "Leila turns 40",
		Theme: sampleTheme("#fff8ef", "#ffffff", "#2b1b12", "#6f5646", "#c2410c", "#be185d", "#ca8a04"),
		Screens: []rolecontext.MockScreen{
			{ID: "home", Name: "Party", Eyebrow: "A party for", Headline: "Leila turns forty", Tagline: "Rooftop of the Brickworks, Leeds", Cta: "Count me in", Target: "2027-03-20T18:00:00",
				Items: []rolecontext.MockItem{
					{Title: "Arrivals and spritz", Text: "Coats go in the cloakroom on the third floor", Meta: "18:00"},
					{Title: "Speeches", Text: "Three minutes each, no more", Meta: "19:30"},
					{Title: "Cake", Text: "Lemon and pistachio", Meta: "20:15"},
					{Title: "Dancing", Text: "The playlist is crowd sourced", Meta: "21:00"},
				}},
			{ID: "rsvp", Name: "RSVP", Headline: "Are you coming?", Tagline: "Reply by 1 March.", Cta: "Send reply",
				Items: []rolecontext.MockItem{{Title: "Name", Meta: "Your name"}, {Title: "Plus one", Meta: "Yes"}, {Title: "Message", Text: "A birthday wish for Leila"}}},
		},
	}
}

// New Year: festive and display, so the bold page on the project's dark palette.
func cdNewYearSpec() rolecontext.MockUISpec {
	s := countdownSpec()
	s.Screens[0].Eyebrow = "Midnight 2027, the harbour party"
	s.Screens[0].Tagline = "Pier 9, Gothenburg"
	return s
}

func cdSamples() map[string]rolecontext.MockUISpec {
	return map[string]rolecontext.MockUISpec{
		"countdown-wedding": cdWeddingSpec(), "countdown-launch": cdLaunchSpec(), "countdown-birthday": cdBirthdaySpec(), "countdown-newyear": cdNewYearSpec(),
	}
}

func TestWriteCountdownSamples(t *testing.T) {
	dir := os.Getenv("T12_MOCK_HTML_DIR")
	if dir == "" {
		t.Skip("T12_MOCK_HTML_DIR names the folder the sample pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, spec := range cdSamples() {
		for _, s := range spec.Screens {
			for _, design := range []string{designCircuit, designPaddock, designBrand} {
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
