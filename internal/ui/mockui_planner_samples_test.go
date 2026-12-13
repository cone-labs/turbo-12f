package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func tk(title, text, meta string) rolecontext.MockItem {
	return rolecontext.MockItem{Title: title, Text: text, Meta: meta}
}

func tkDone(title, text, meta string) rolecontext.MockItem {
	return rolecontext.MockItem{Title: title, Text: text, Meta: meta, Emoji: "✅"}
}

var plannerTheme = sampleTheme("#ffffff", "#f1f3f5", "#17191c", "#5c6169", "#047857", "#0891b2", "#7c3aed")

// plannerScreens is a small remote worker's task app: the screens OpenTodo has, with invented work in them.
func plannerScreens() []rolecontext.MockScreen {
	return []rolecontext.MockScreen{
		{ID: "inbox", Layout: "list", Name: "Inbox", Eyebrow: "2 to sort", Headline: "Inbox", Tagline: "Two things landed here. Sort them into a project when you are ready.", Cta: "Add a task",
			Items: []rolecontext.MockItem{
				tk("Email the landlord about the heating", "", "waiting"),
				tk("Set up backups for the NAS", "", "This week"),
			}},
		{ID: "today", Layout: "list", Name: "Today", Eyebrow: "Thursday, Dec 10 · 5h 15m planned", Headline: "Today", Tagline: "Two things matter today. 3 tasks are late and Sam answered about the kitchen quotes.", Cta: "Add a task",
			Items: []rolecontext.MockItem{
				tk("Renew passport", "", "Earlier · Overdue · Dec 8 · errand"),
				tk("Call the plumber about the leak", "Home renovation", "Earlier · Overdue · Yesterday 09:30 · call · waiting"),
				tk("Run club", "", "Earlier · Overdue · Yesterday 18:00 · every Monday"),
				tk("Get three quotes for the kitchen", "Home renovation", "Today · 10:00 · 1h · call · urgent"),
				tk("Review pull request #42", "Work", "Today · 11:00 · 45m · deep-work · doing"),
				tk("Write release notes for v1.0", "Work", "Today · 14:00 · 1h 30m · deep-work"),
				tk("1:1 with Chen", "Work", "Today · 16:00 · 30m · every week"),
				tk("Pick up groceries", "", "Today · 18:00 · 30m · errand"),
				tkDone("Measure the hallway", "Home renovation", "Today · 08:30 · 15m"),
				tkDone("Send the invoice to Linden", "Q4 launch", "Today · 09:00 · 15m"),
			}},
		{ID: "upcoming", Layout: "list", Name: "Upcoming", Eyebrow: "Next seven days", Headline: "Upcoming", Tagline: "13 tasks in the next seven days. Every day still has room.", Cta: "Add a task",
			Items: []rolecontext.MockItem{
				tk("Measure the hallway", "Home renovation", "Tomorrow · 08:30 · 15m"),
				tk("Draft the conference talk", "Work", "Tomorrow · 13:00 · 2h · deep-work · urgent"),
				tk("Landing page hero", "Q4 launch", "Tomorrow · urgent"),
				tk("Pick paint colours", "Home renovation", "Tomorrow · waiting"),
				tk("Launch email sequence", "Q4 launch", "Tomorrow · 1h 30m · doing"),
				tk("Plan the team offsite", "Work", "Saturday, Dec 12 · 09:00 · 2h · waiting"),
				tk("Kitchen site visit", "Home renovation", "Saturday, Dec 12 · 10:00 · 1h"),
				tk("Sketch the landing page", "Side project", "Saturday, Dec 12 · waiting"),
				tk("Pay rent", "", "Sunday, Dec 13 · every month · waiting"),
				tk("Press kit", "Q4 launch", "Sunday, Dec 13 · errand"),
			}},
		{ID: "calendar", Layout: "calendar", Name: "Calendar", Headline: "Thursday, Dec 10", Cta: "Add event",
			Items: []rolecontext.MockItem{
				tk("Status page", "Q4 launch", ""),
				tk("Water the plants", "", "every day"),
				tk("Measure the hallway", "Home renovation", "08:30 – 09:30"),
				tk("Get three quotes for the kitchen", "Home renovation", "10:00 – 11:00 · urgent"),
				tk("Review pull request #42", "Work", "11:00 – 11:45"),
				tk("Write release notes for v1.0", "Work", "14:00 – 15:30"),
				tk("1:1 with Chen", "Work", "16:00 – 16:30"),
				tk("Pick up groceries", "", "18:00 – 18:30"),
			}},
		{ID: "work", Layout: "board", Name: "Work", Eyebrow: "Board", Headline: "Work", Tagline: "Five tasks, two of them due today.", Cta: "Add a task",
			Items: []rolecontext.MockItem{
				tk("Review pull request #42", "", "Doing · Today 11:00 · 45m · deep-work"),
				tk("Write release notes for v1.0", "", "Doing · Today 14:00 · 1h 30m · deep-work"),
				tk("Plan the team offsite", "", "Next · Saturday 09:00 · 2h"),
				tk("Draft the conference talk", "", "Next · Tomorrow 13:00 · 2h · deep-work"),
				tkDone("1:1 with Chen", "", "Done · Dec 9 · 30m"),
			}},
		{ID: "settings", Layout: "settings", Name: "Settings", Headline: "Settings",
			Items: []rolecontext.MockItem{tk("Daily summary", "A morning email with what is due", "On"), tk("Default reminder", "", "10 minutes before"), tk("Dark mode", "", "Off"), tk("Week starts on", "", "Monday")}},
	}
}

func openTodoSpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{Template: rolecontext.TemplateDashboard, Mood: "calm", Font: "sans", Brand: "Quill Tasks", Theme: plannerTheme, Screens: plannerScreens()}
}

// quillPhoneSpec is the same app on a phone: four tabs and the round add button.
func quillPhoneSpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{Template: rolecontext.TemplateMobileApp, Mood: "calm", Font: "sans", Brand: "Quill Tasks", Theme: plannerTheme, Screens: plannerScreens()}
}

func plannerSamples() map[string]rolecontext.MockUISpec {
	return map[string]rolecontext.MockUISpec{"quill-desk": openTodoSpec(), "quill-phone": quillPhoneSpec(), "sprout-phone": sproutPhoneSpec(), "stress-desk": stressSpec(rolecontext.TemplateDashboard), "stress-phone": stressSpec(rolecontext.TemplateMobileApp)}
}

// TestWritePlannerSamples writes every screen of the planner samples in every design and device.
func TestWritePlannerSamples(t *testing.T) {
	dir := os.Getenv("T12_MOCK_HTML_DIR")
	if dir == "" {
		t.Skip("T12_MOCK_HTML_DIR names the folder the sample pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	only := os.Getenv("T12_MOCK_ONLY")
	for name, spec := range plannerSamples() {
		if only != "" && !strings.Contains(name, only) {
			continue
		}
		for _, s := range spec.Screens {
			for _, design := range allDesigns {
				if d := os.Getenv("T12_MOCK_DESIGN"); d != "" && d != design {
					continue
				}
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

// sproutPhoneSpec is a habit app in Finch's mood: the same habits as rewards, a scene above them and a tree that grows.
func sproutPhoneSpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateMobileApp, Mood: "playful", Font: "rounded", Brand: "Sprout",
		Theme: sampleTheme("#f1f8ec", "#ffffff", "#1f2d1c", "#4e5f4a", "#4f9a3a", "#8bd3ff", "#f2a93b"),
		Screens: []rolecontext.MockScreen{
			{ID: "today", Layout: "list", Name: "Today", Eyebrow: "Start the day", Headline: "Today", Tagline: "3 goals left today!", Cta: "Add a goal",
				Items: []rolecontext.MockItem{
					tkDone("Get out of bed", "", "5 coins"),
					tk("Brush teeth", "", "5 coins"),
					tk("Wash my face", "", "5 coins"),
					tkDone("Drink a glass of water", "", "5 coins"),
					tk("Stretch for five minutes", "", "10 coins"),
					tk("Read ten pages", "", "10 coins"),
				}},
			{ID: "progress", Layout: "chart", Name: "Progress", Eyebrow: "My self-care progress", Headline: "Progress", Tagline: "Days you kept each goal this week.", Cta: "Start a new area",
				Items: []rolecontext.MockItem{
					tk("Nutrition", "", "5 / 7 days"), tk("Movement", "", "2 / 7 days"), tk("Productivity", "", "4 / 7 days"), tk("Self-kindness", "", "7 / 7 days"),
				}},
			{ID: "friends", Layout: "list", Name: "Friends", Headline: "Friends", Tagline: "Goal buddies keep each other going.", Cta: "Invite a friend",
				Items: []rolecontext.MockItem{tk("Sam", "Drink water · Stretch", "2 of 3 today"), tk("Bagel", "Read ten pages", "1 of 2 today")}},
			{ID: "settings", Layout: "settings", Name: "Settings", Headline: "Settings",
				Items: []rolecontext.MockItem{tk("Daily reminder", "", "On"), tk("Sound", "", "Off"), tk("Week starts on", "", "Monday")}},
		},
	}
}

// stressSpec is a task app fed the worst data a person can type: long and unbreakable words, many labels, one-letter titles,
// an empty screen and a long list.
func stressSpec(template string) rolecontext.MockUISpec {
	long := strings.Repeat("Reconciliation", 6)
	var many []rolecontext.MockItem
	for i := 0; i < 40; i++ {
		many = append(many, tk(long[:20+i%30], "Project "+strings.Repeat("Z", i%9), "Today · 09:30 · 2h 30m · label-"+strings.Repeat("x", i%25)+" · another-label · yet-another-one"))
	}
	return rolecontext.MockUISpec{
		Template: template, Mood: "calm", Font: "sans", Brand: long, Theme: plannerTheme,
		Screens: []rolecontext.MockScreen{
			{ID: "today", Layout: "list", Name: long, Eyebrow: long, Headline: long, Tagline: "https://example.com/" + strings.Repeat("a", 90) + ". " + long, Cta: "Add a task",
				Items: append([]rolecontext.MockItem{tk("A", "", ""), tkDone("B", "", "Done"), tk(long, long, long+" · Overdue · "+long)}, many...)},
			{ID: "empty", Layout: "list", Name: "Inbox", Headline: "Inbox", Cta: "Add a task"},
			{ID: "calendar", Layout: "calendar", Name: "Calendar", Headline: long, Cta: "Add event", Items: []rolecontext.MockItem{tk(long, long, "09:00 – 09:15"), tk("B", "", "09:00 – 10:00"), tk(long, "", "09:10 – 18:00")}},
			{ID: "board", Layout: "board", Name: "Board", Headline: long, Cta: "Add a task", Items: []rolecontext.MockItem{tk(long, long, "Doing · "+long), tk("B", "", "Doing · Today"), tk("C", "", "Next · Tomorrow"), tk("D", "", "Done · Dec 9")}},
			{ID: "settings", Layout: "settings", Name: "Settings", Headline: "Settings", Items: []rolecontext.MockItem{tk(long, long, long)}},
		},
	}
}
