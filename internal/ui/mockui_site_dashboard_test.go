package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// sampleCopy is what the Copywriter writes for a screen: lists for the boxes a page has beyond the screen's own words.
func sampleCopy() *rolecontext.MockCopy {
	return &rolecontext.MockCopy{
		Headings: []string{"This week at a glance", "Upcoming", "Needs attention", "Recent activity", "Quick actions", "Shared with you", "Planned and spent", "What changed", "Notes", "Reminders"},
		Lines: []string{
			"Everything due in the next seven days is here.", "Two items are waiting for someone to pick them up.", "Nothing is overdue, and the next deadline is on Friday.",
			"Add a note for the next person who looks at this.", "Totals update as soon as a new entry is saved.", "A short summary goes out every Monday morning.",
			"This list is shared with everyone in the household.", "Older entries are archived after ninety days and stay searchable.", "Pick a day to see what is planned and what is left over.",
			"Changes made here apply from the first of next month.",
		},
		Labels:  []string{"All", "Open", "Done", "Mine", "Shared", "Recent", "Starred", "Archive", "Filter", "Sort", "Today", "This week", "Monthly", "Category", "Status", "Owner"},
		Actions: []string{"Add", "Export", "Share", "Invite", "Save", "Review"},
		Names:   []string{"Ana", "Sam", "Leo", "Mia", "Bo", "Cy", "Noor", "Ravi"},
		Values:  []string{"$48", "12%", "Dec 14", "3 days", "2,480", "$1,204", "08:30", "47", "$9.50", "6 of 8", "Mon", "Dec 21", "$320", "98%"},
	}
}

// withCopy gives every screen of a spec the Copywriter's lists, as a real mock has them.
func withCopy(spec rolecontext.MockUISpec) rolecontext.MockUISpec {
	spec.Screens = append([]rolecontext.MockScreen(nil), spec.Screens...)
	for i := range spec.Screens {
		spec.Screens[i].Copy = sampleCopy()
	}
	return spec
}

// clinicSpec is a calm back office that is neither a task app nor a screen of numbers: it is drawn as FlyBudget.
func clinicSpec() rolecontext.MockUISpec {
	return withCopy(rolecontext.MockUISpec{
		Template: rolecontext.TemplateDashboard, Mood: "calm", Font: "sans", Brand: "Linden Clinic",
		Theme: sampleTheme("#ffffff", "#f8fafc", "#0f172a", "#475569", "#0369a1", "#0f766e", "#b45309"),
		Screens: []rolecontext.MockScreen{
			{ID: "patients", Name: "Patients", Headline: "Patients", Tagline: "Twelve people are booked in today.", Cta: "New patient",
				Items: []rolecontext.MockItem{dashItem("Maya Brandt", "Annual check", "Checked in"), dashItem("Owen Pike", "Follow-up", "Waiting"), dashItem("Sara Lind", "Blood test", "In room 2"), dashItem("Tom Reyes", "Vaccination", "Booked")}},
			{ID: "visits", Name: "Visits", Headline: "Visits", Layout: "calendar", Cta: "Add visit",
				Items: []rolecontext.MockItem{dashItem("Annual check", "Maya Brandt", "09:00 – 09:30"), dashItem("Follow-up", "Owen Pike", "10:00 – 10:20"), dashItem("Blood test", "Sara Lind", "11:00 – 11:15")}},
			{ID: "rooms", Name: "Rooms", Headline: "Rooms", Layout: "board", Cta: "Add room",
				Items: []rolecontext.MockItem{dashItem("Room 1", "Dr Lee", "Free · Dr Lee"), dashItem("Room 2", "Dr Okafor", "Busy · Dr Okafor"), dashItem("Room 3", "Nurse Ana", "Busy · Nurse Ana"), dashItem("Room 4", "Dr Lee", "Free · Dr Lee")}},
			{ID: "new-patient", Name: "New patient", Headline: "New patient", Layout: "form", Cta: "Save patient",
				Items: []rolecontext.MockItem{dashItem("Full name", "As on the insurance card", ""), dashItem("Date of birth", "", ""), dashItem("Phone", "", "")}},
			{ID: "record", Name: "Patient record", Headline: "Maya Brandt", Layout: "detail", Cta: "Print",
				Items: []rolecontext.MockItem{dashItem("Allergies", "Penicillin", ""), dashItem("Last visit", "Annual check, 3 June", "")}},
			{ID: "settings", Name: "Settings", Headline: "Settings", Layout: "settings",
				Items: []rolecontext.MockItem{dashItem("Reminders", "Text message the day before", "On"), dashItem("Opening hours", "", "08:00 – 17:00")}},
		},
	})
}

// dashboardSiteSamples are the dashboard specs the drawn flavours were built and rated on: a household budget, a studio's back
// office, a bakery, two planners, a hosting console and a dark money app, and a calm clinic. A spec has at most six screens.
func dashboardSiteSamples() map[string]rolecontext.MockUISpec {
	out := map[string]rolecontext.MockUISpec{
		"household": withCopy(householdSpec()), "studio": withCopy(studioSpec()), "bakery": withCopy(bakerySpec()), "planner": withCopy(plannerMock()), "opentodo": withCopy(openTodoSpec()),
		"relay": withCopy(relaySpec()), "ledger": withCopy(ledgerSpec()), "two": twoScreens(householdSpec()), "festive": festive(householdSpec()), "clinic": clinicSpec(),
	}
	for k, s := range out {
		if len(s.Screens) > 6 {
			s.Screens = s.Screens[:6]
			out[k] = s
		}
	}
	return out
}

var dashLooks = map[string]string{
	"household": "factory", "studio": "vercel", "bakery": "app", "planner": "planner", "opentodo": "planner",
	"relay": "neon", "ledger": "vercel", "two": "factory", "festive": "factory", "clinic": "app",
}

func dashLookOf(id string) string {
	switch {
	case strings.HasPrefix(id, "dash-ot-"):
		return "planner"
	case strings.HasPrefix(id, "dash-nn-"):
		return "neon"
	case strings.HasPrefix(id, "dash-vc-"):
		return "vercel"
	case strings.HasPrefix(id, "dash-fx-"):
		return "factory"
	case strings.HasPrefix(id, "dash-fb-"):
		return "app"
	}
	return ""
}

// Every screen of every dashboard sample is drawn from a site template on every device, with the project's words and colours,
// a link to every screen and the comment layer.
func TestEveryDashboardScreenIsASitePage(t *testing.T) {
	for name, spec := range dashboardSiteSamples() {
		for _, sc := range spec.Screens {
			for _, device := range []string{"desktop", "tablet", "mobile"} {
				tag := name + "/" + sc.ID + "/" + device
				id := siteTemplateFor(spec, sc, device)
				if id == "" || siteTemplateByID(id) == nil {
					t.Errorf("%s: no site template (%q)", tag, id)
					continue
				}
				doc := renderMockUI(spec, sc.ID, device, designBrand, "n", mockNow)
				if strings.Contains(doc, "{{") {
					t.Errorf("%s (%s): a slot or placeholder is left on the page", tag, id)
				}
				text := pageText(doc)
				// a short title box clips a long headline at a word, so its first two words must be there
				if !strings.Contains(text, spec.Brand) || !strings.Contains(text, strings.Join(strings.Fields(sc.Headline)[:min(2, len(strings.Fields(sc.Headline)))], " ")) {
					t.Errorf("%s (%s): the brand or the headline is missing from the page", tag, id)
				}
				if !strings.Contains(doc, "--mk-primary:"+safeTheme(spec.Theme).Primary) {
					t.Errorf("%s (%s): the project's primary colour is not on the page", tag, id)
				}
				for _, other := range spec.Screens {
					if !strings.Contains(doc, `data-screen="`+other.ID+`"`) {
						t.Errorf("%s (%s): no link to the %q screen", tag, id, other.ID)
					}
				}
				if !strings.Contains(doc, `aria-current="page"`) {
					t.Errorf("%s (%s): the shown screen is not marked in the navigation", tag, id)
				}
				if !strings.Contains(doc, `<script nonce="n">`) || !strings.Contains(doc, "#t12-pins") {
					t.Errorf("%s (%s): the comment layer is not on the page", tag, id)
				}
			}
		}
	}
}

// An app has one look for all its screens: the shell must not change as the reader moves between them. Which look is the same
// choice the drawn flavours make: a task app is OpenTodo, a techy one Neon, a dark or bold one Vercel, a calm one of numbers
// this factory's own UI, and any other back office FlyBudget.
func TestADashboardKeepsOneLookAcrossItsScreens(t *testing.T) {
	for name, spec := range dashboardSiteSamples() {
		want := dashLooks[name]
		for _, sc := range spec.Screens {
			for _, device := range []string{"desktop", "mobile"} {
				id := siteTemplateFor(spec, sc, device)
				got := dashLookOf(id)
				if got == want {
					continue
				}
				// a layout the look has no page for (a board, a calendar, a chart for a planner) borrows another look's page
				if borrowed := map[string]bool{"dash-fx-board": true, "dash-ot-week": true, "dash-fb-reports": true}[id]; !borrowed {
					t.Errorf("%s/%s/%s: %s is a %s page in a %s app", name, sc.ID, device, id, got, want)
				}
			}
		}
	}
}

// Each layout of a look is its own page, and a phone gets OpenTodo's phone pages.
func TestDashboardLayoutsChooseTheirPage(t *testing.T) {
	scr := func(layout, name string) rolecontext.MockScreen {
		items := []rolecontext.MockItem{dashItem("A", "", "09:00 – 10:00"), dashItem("B", "", "10:00 – 11:00"), dashItem("C", "", "Doing · x"), dashItem("D", "", "Done · y")}
		if layout == "chart" { // a chart needs figures of used and limit
			items = []rolecontext.MockItem{dashItem("A", "", "$10 / $20 limit"), dashItem("B", "", "$5 / $20 limit"), dashItem("C", "", "$15 / $20 limit")}
		}
		return rolecontext.MockScreen{ID: strings.ToLower(name), Name: name, Headline: name, Layout: layout, Items: items}
	}
	planner, relay, studio, household, clinic := openTodoSpec(), relaySpec(), studioSpec(), householdSpec(), clinicSpec()
	for _, c := range []struct {
		spec   rolecontext.MockUISpec
		layout string
		name   string
		device string
		want   string
	}{
		{planner, "list", "Today", "desktop", "dash-ot-today"},
		{planner, "list", "Upcoming", "desktop", "dash-ot-upcoming"},
		{planner, "list", "Inbox", "tablet", "dash-ot-inbox"},
		{planner, "list", "Anytime", "desktop", "dash-ot-anytime"},
		{planner, "calendar", "Schedule", "desktop", "dash-ot-week"},
		{planner, "calendar", "Month", "desktop", "dash-ot-month"},
		{planner, "board", "Work board", "desktop", "dash-ot-board"},
		{planner, "settings", "Settings", "desktop", "dash-ot-views"},
		{planner, "list", "Today", "mobile", "dash-ot-today-m"},
		{planner, "list", "Upcoming", "mobile", "dash-ot-upcoming-m"},
		{planner, "calendar", "Schedule", "mobile", "dash-ot-day-m"},
		{planner, "settings", "Settings", "mobile", "dash-ot-views-m"},
		{relay, "detail", "Deployment detail", "desktop", "dash-nn-project"},
		{relay, "settings", "Settings", "desktop", "dash-nn-settings"},
		{relay, "board", "Pipeline", "desktop", "dash-fx-board"},
		{studio, "detail", "Invoice", "desktop", "dash-vc-detail"},
		{studio, "settings", "Settings", "mobile", "dash-vc-settings"},
		{studio, "list", "Deployments", "desktop", "dash-vc-deployments"},
		{household, "chart", "Budget", "desktop", "dash-fx-usage"},
		{household, "settings", "Settings", "desktop", "dash-fx-connections"},
		{household, "form", "New expense", "desktop", "dash-fx-settings"},
		{clinic, "list", "Patients", "desktop", "dash-fb-transactions"},
		{clinic, "list", "Goals", "desktop", "dash-fb-goals"},
		{clinic, "detail", "Record", "desktop", "dash-fb-accounts"},
		{clinic, "form", "New patient", "mobile", "dash-fb-add"},
		{clinic, "settings", "Settings", "desktop", "dash-fb-settings"},
		{clinic, "calendar", "Visits", "tablet", "dash-fb-recurring"},
	} {
		sc := scr(c.layout, c.name)
		if got := siteTemplateFor(c.spec, sc, c.device); got != c.want {
			t.Errorf("%s %s %s (%s): %q, want %q", c.spec.Brand, c.layout, c.name, c.device, got, c.want)
		}
	}
}

// Whatever the look, layout, name and device, the template chosen exists and can carry a project's words: it has a brand, a title
// and a navigation link for every screen a mock can have.
func TestEveryDashboardTemplateCanBeChosenAndFilled(t *testing.T) {
	moods := []string{"calm", "techy", "dark", "bold", "warm"}
	names := []string{"Today", "Upcoming", "Inbox", "Anytime", "Month", "Work", "Goals", "Feedback", "Projects", "Pipeline", "Plain"}
	used := map[string]bool{}
	for _, base := range []rolecontext.MockUISpec{openTodoSpec(), householdSpec(), clinicSpec(), relaySpec()} {
		for _, mood := range moods {
			spec := base
			spec.Mood = mood
			for _, layout := range rolecontext.MockLayouts {
				for _, name := range names {
					for _, device := range []string{"desktop", "mobile"} {
						sc := rolecontext.MockScreen{ID: strings.ToLower(name), Name: name, Headline: name, Layout: layout, Items: spec.Screens[0].Items}
						if id := siteTemplateFor(spec, sc, device); id != "" {
							used[id] = true
						}
					}
				}
			}
		}
	}
	if len(used) < 30 {
		t.Errorf("only %d dashboard templates can be chosen", len(used))
	}
	for id := range used {
		tpl := siteTemplateByID(id)
		if tpl == nil {
			t.Errorf("%s is chosen but not embedded", id)
			continue
		}
		roles := map[string]int{}
		navs := map[int]bool{}
		for _, s := range tpl.slots {
			roles[s.Role]++
			if s.Nav != nil {
				navs[*s.Nav] = true
			}
		}
		if roles["brand"] == 0 || roles["title"] == 0 || len(navs) < 6 {
			t.Errorf("%s: brand %d, title %d, %d navigation links (six screens need six)", id, roles["brand"], roles["title"], len(navs))
		}
	}
}

// A template built from an account (Vercel, Neon) keeps no name from it: no project, domain, e-mail or person.
func TestAccountTemplatesKeepNoNameFromTheAccount(t *testing.T) {
	for _, id := range siteTemplateIDs(t) {
		if !strings.HasPrefix(id, "dash-vc-") && !strings.HasPrefix(id, "dash-nn-") {
			continue
		}
		tpl := siteTemplateByID(id)
		low := strings.ToLower(tpl.html)
		for _, w := range []string{"turbo-12f", "cone-labs", "cone-orgs", "ggff", "huyle", "gradion", "conelabs", "harness", "purple-pond", "wild-lab", "quiet-mouse", "proton.me", "@"} {
			if i := strings.Index(low, w); i >= 0 && !strings.Contains(low[max(0, i-40):i], "base64") && w != "@" {
				t.Errorf("%s still holds %q", id, w)
			}
		}
		if strings.Contains(strings.ToLower(pageText(tpl.html)), "@") {
			t.Errorf("%s shows an address", id)
		}
	}
}

// renderSiteAs draws a screen as the website template id, whatever siteForDashboard would choose.
func renderSiteAs(t *testing.T, spec rolecontext.MockUISpec, screenID, device, id string) string {
	t.Helper()
	idx := 0
	for i, s := range spec.Screens {
		if s.ID == screenID {
			idx = i
		}
	}
	d := designFor(spec, designBrand)
	c := &mockCtx{spec: spec, scr: spec.Screens[idx], idx: idx, device: device, now: mockNow, th: d.theme(spec.Theme), design: d, designAsked: designBrand}
	doc, ok := c.siteDoc(id, "n")
	if !ok {
		t.Fatalf("no template %q", id)
	}
	return doc
}

// TestWriteDashboardSiteSamples writes the dashboard samples as site templates for looking at in a browser: every screen of
// every sample on every device as siteForDashboard chooses, or all as the template named by T12_DASH_TPL.
func TestWriteDashboardSiteSamples(t *testing.T) {
	dir := os.Getenv("T12_MOCK_HTML_DIR")
	if dir == "" {
		t.Skip("T12_MOCK_HTML_DIR names the folder the sample pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	only := strings.Split(os.Getenv("T12_DASH_TPL"), ",") // template ids; empty: as siteForDashboard chooses
	sample := os.Getenv("T12_DASH_ONLY")                  // sample/screen, as household/budget; empty: all
	for name, spec := range dashboardSiteSamples() {
		switch os.Getenv("T12_DASH_THEME") { // look at the pages in a dark palette, or with a grey primary
		case "dark":
			spec.Theme = sampleTheme("#0b0f14", "#141a22", "#e6edf3", "#8b98a5", "#34d399", "#60a5fa", "#fbbf24")
		case "grey":
			spec.Theme.Primary, spec.Theme.Secondary = "#6b7280", "#9ca3af"
		}
		for _, s := range spec.Screens {
			if sample != "" && sample != name+"/"+s.ID {
				continue
			}
			for _, device := range []string{"desktop", "tablet", "mobile"} {
				ids := only
				if only[0] == "" {
					ids = []string{siteTemplateFor(spec, s, device)}
				}
				for _, id := range ids {
					if id == "" {
						continue
					}
					doc := renderSiteAs(t, spec, s.ID, device, id)
					if err := os.WriteFile(filepath.Join(dir, strings.Join([]string{id, name, s.ID, device}, "__")+".html"), []byte(doc), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}
