package ui

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func mobileSamples() map[string]rolecontext.MockUISpec {
	phone := todoMock()
	phone.Template = rolecontext.TemplateMobileApp
	dark, grey := quillPhoneSpec(), quillPhoneSpec()
	dark.Theme = sampleTheme("#0f1115", "#181b21", "#e8eaed", "#9aa0a8", "#34d399", "#38bdf8", "#f59e0b")
	grey.Theme = sampleTheme("#ffffff", "#f3f4f6", "#111827", "#6b7280", "#6b7280", "#9ca3af", "#4b5563")
	return map[string]rolecontext.MockUISpec{
		"quill-more": quillMoreSpec(), "quill-dark": dark, "quill-grey": grey,
		"quill-phone": quillPhoneSpec(), "sprout-phone": sproutPhoneSpec(), "stress-phone": stressSpec(rolecontext.TemplateMobileApp),
		"phone-sprout": sproutPlaySpec(), "phone-quill": quillSpec(), "sprout-calm": sproutSpec(), "todo-phone": phone,
	}
}

var mobileDevices = []string{"desktop", "tablet", "mobile"}

// quillMoreSpec has the screens the other samples lack: a month, a list of projects and a detail page.
func quillMoreSpec() rolecontext.MockUISpec {
	spec := quillPhoneSpec()
	by := map[string]rolecontext.MockScreen{}
	for _, s := range spec.Screens {
		by[s.ID] = s
	}
	month := by["calendar"]
	month.ID, month.Name, month.Headline = "month", "Month", "December 2026"
	projects := by["upcoming"]
	projects.ID, projects.Name, projects.Headline, projects.Eyebrow = "projects", "Projects", "Projects", "Four active"
	detail := by["inbox"]
	detail.ID, detail.Layout, detail.Name, detail.Headline = "task", "detail", "Task", "Call the plumber about the leak"
	spec.Screens = []rolecontext.MockScreen{by["today"], month, projects, detail, by["inbox"], by["settings"]}
	return spec
}

// TestWriteMobileSiteSamples writes every screen of the phone-app samples as the site-first renderer draws it.
func TestWriteMobileSiteSamples(t *testing.T) {
	dir := os.Getenv("T12_MOCK_HTML_DIR")
	if dir == "" {
		t.Skip("T12_MOCK_HTML_DIR names the folder the sample pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, spec := range mobileSamples() {
		for _, s := range spec.Screens {
			for _, device := range mobileDevices {
				doc := renderMockUI(spec, s.ID, device, designBrand, "n", mockNow)
				if err := os.WriteFile(filepath.Join(dir, name+"__"+s.ID+"__"+device+".html"), []byte(doc), 0o644); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

var mobileCurrentRe = regexp.MustCompile(`data-screen="([^"]+)" aria-current="page"`)

// Every screen of every phone-app sample is a page of the demo app on every device, with the project's brand and words in it,
// a link to every screen of the spec, and the shown screen (and only it) marked as the current one.
func TestMobileAppEveryScreenIsASiteTemplate(t *testing.T) {
	for name, spec := range mobileSamples() {
		for i, sc := range spec.Screens {
			for _, device := range mobileDevices {
				id := siteTemplateFor(spec, sc, device)
				if !strings.HasPrefix(id, "app-") {
					t.Errorf("%s/%s/%s: the screen is drawn from %q, not a phone-app template", name, sc.ID, device, id)
					continue
				}
				doc := renderMockUI(spec, sc.ID, device, designBrand, "n", mockNow)
				if strings.Contains(doc, "{{") {
					t.Errorf("%s/%s/%s: a slot or placeholder is left on the page", name, sc.ID, device)
				}
				text := pageText(doc)
				if !strings.Contains(text, spec.Brand) {
					t.Errorf("%s/%s/%s: the brand %q is not on the page", name, sc.ID, device, spec.Brand)
				}
				if name != "stress-phone" && !strings.Contains(text, sc.Headline) {
					t.Errorf("%s/%s/%s: the headline %q is not on the page", name, sc.ID, device, sc.Headline)
				}
				if !strings.Contains(doc, `--mk-primary:`+safeTheme(spec.Theme).Primary) {
					t.Errorf("%s/%s/%s: the project's primary colour is not on the page", name, sc.ID, device)
				}
				for _, other := range spec.Screens {
					if !strings.Contains(doc, `data-screen="`+other.ID+`"`) {
						t.Errorf("%s/%s/%s (%s): no link to the %q screen", name, sc.ID, device, id, other.ID)
					}
				}
				current := mobileCurrentRe.FindAllStringSubmatch(doc, -1)
				if len(current) == 0 {
					t.Errorf("%s/%s/%s: the shown screen (%d) is not marked as current", name, sc.ID, device, i)
				}
				for _, m := range current {
					if m[1] != sc.ID {
						t.Errorf("%s/%s/%s: the %q link is marked as current", name, sc.ID, device, m[1])
					}
				}
				if !strings.Contains(doc, `<script nonce="n">`) || !strings.Contains(doc, "#t12-pins") {
					t.Errorf("%s/%s/%s: the comment layer is not on the page", name, sc.ID, device)
				}
			}
		}
	}
}

// The words of a screen reach the rows of the app: its list items are the tasks on the page, in the tab bar the screens' own
// names are the labels, and the page is not the demo's own data.
func TestMobileAppShowsTheScreensOwnWords(t *testing.T) {
	spec := quillPhoneSpec()
	var today rolecontext.MockScreen
	for _, s := range spec.Screens {
		if s.ID == "today" {
			today = s
		}
	}
	for _, device := range mobileDevices {
		text := pageText(renderMockUI(spec, "today", device, designBrand, "n", mockNow))
		shown := 0
		for _, it := range today.Items {
			if strings.Contains(text, it.Title) {
				shown++
			}
		}
		if shown < 3 {
			t.Errorf("%s: only %d of the %d tasks are on the page", device, shown, len(today.Items))
		}
		for _, s := range spec.Screens[:4] {
			if !strings.Contains(text, s.Name) {
				t.Errorf("%s: %q is not a label in the navigation", device, s.Name)
			}
		}
	}
}

func TestMobileAppPicksThePageByLayoutAndDevice(t *testing.T) {
	item := func(title, meta string) rolecontext.MockItem { return rolecontext.MockItem{Title: title, Meta: meta} }
	items := []rolecontext.MockItem{item("A", "09:00 – 10:00"), item("B", "10:00 – 11:00"), item("C", "")}
	many := make([]rolecontext.MockItem, 8)
	for i := range many {
		many[i] = item("Task", "")
	}
	quantities := []rolecontext.MockItem{item("Water", "5 / 7 days"), item("Reading", "4 / 7 days"), item("Walking", "7 / 7 days")}
	screen := func(id, layout, name string) rolecontext.MockScreen {
		if layout == "chart" {
			return rolecontext.MockScreen{ID: id, Layout: layout, Name: name, Items: quantities}
		}
		if layout == "list" && (id == "upcoming" || id == "plan" || id == "projects" || id == "friends") {
			return rolecontext.MockScreen{ID: id, Layout: layout, Name: name, Items: many}
		}
		return rolecontext.MockScreen{ID: id, Layout: layout, Name: name, Items: items}
	}
	calm := rolecontext.MockUISpec{Template: rolecontext.TemplateMobileApp, Mood: "calm"}
	playful := rolecontext.MockUISpec{Template: rolecontext.TemplateMobileApp, Mood: "playful"}
	for _, c := range []struct {
		name   string
		spec   rolecontext.MockUISpec
		scr    rolecontext.MockScreen
		device string
		want   string
	}{
		{"today on a desktop", calm, screen("today", "list", "Today"), "desktop", "app-today"},
		{"today on a tablet", calm, screen("today", "list", "Today"), "tablet", "app-today"},
		{"today on a phone has the cards", calm, screen("today", "list", "Today"), "mobile", "app-today-m"},
		{"an unnamed list is Today", calm, screen("goals", "list", "Goals"), "desktop", "app-today"},
		{"inbox", calm, screen("inbox", "list", "Inbox"), "desktop", "app-inbox"},
		{"inbox on a phone", calm, screen("inbox", "list", "Inbox"), "mobile", "app-inbox-m"},
		{"messages are an inbox", calm, screen("chat", "list", "Messages"), "mobile", "app-inbox-m"},
		{"upcoming", calm, screen("upcoming", "list", "Upcoming"), "desktop", "app-upcoming"},
		{"a week plan is upcoming", calm, screen("plan", "list", "This week"), "mobile", "app-upcoming-m"},
		{"projects", calm, screen("projects", "list", "Projects"), "desktop", "app-anytime"},
		{"friends on a phone", calm, screen("friends", "list", "Friends"), "mobile", "app-anytime-m"},
		{"a short list of friends is the short page", calm, rolecontext.MockScreen{ID: "friends", Layout: "list", Name: "Friends", Items: items[:2]}, "mobile", "app-inbox-m"},
		{"a short upcoming list is Today", calm, rolecontext.MockScreen{ID: "upcoming", Layout: "list", Name: "Upcoming", Items: items[:3]}, "desktop", "app-today"},
		{"a day calendar on a phone", calm, screen("calendar", "calendar", "Calendar"), "mobile", "app-calendar-m"},
		{"a week calendar on a desktop", calm, screen("calendar", "calendar", "Calendar"), "desktop", "app-week"},
		{"a month calendar on a desktop", calm, screen("month", "calendar", "Month"), "desktop", "app-month"},
		{"a month calendar on a tablet is the week", calm, screen("month", "calendar", "Month"), "tablet", "app-week"},
		{"a month calendar on a phone is the day", calm, screen("month", "calendar", "Month"), "mobile", "app-calendar-m"},
		{"a board on a phone", calm, screen("work", "board", "Work"), "mobile", "app-board"},
		{"a board on a tablet", calm, screen("work", "board", "Work"), "tablet", "app-board"},
		{"settings on a desktop", calm, screen("settings", "settings", "Settings"), "desktop", "app-views"},
		{"settings on a phone", calm, screen("settings", "settings", "Settings"), "mobile", "app-views-m"},
		{"a form is rows of settings", calm, screen("new", "form", "New habit"), "mobile", "app-views-m"},
		{"a detail is a project page", calm, screen("thread", "detail", "Thread"), "desktop", "app-project"},
		{"a chart on a phone is the card page", calm, screen("progress", "chart", "Progress"), "mobile", "app-today-m"},
		{"a playful app uses the same pages", playful, screen("today", "list", "Today"), "mobile", "app-today-m"},
	} {
		if got := siteForMobileApp(c.spec, c.scr, c.device); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// What a template keeps of the demo it was cut from is generic chrome: numbers, times, weekdays and the app's section names.
// Any other word is a word of the demo's data (a task, a person, a project) that the cut should have made a slot.
var mobileChromeRe = regexp.MustCompile(`^((Mon|Tue|Wed|Thu|Fri|Sat|Sun|Today|Tomorrow|Dec)\b ?)*[\d:–/ hm.%+?]*$`)

var mobileChromeWords = map[string]bool{
	"All": true, "Day": true, "Week": true, "Month": true, "Quarter": true, "Plan": true, "Favourites": true, "Labels": true, "More": true,
	"Projects": true, "Schedule": true, "Views": true, "Tasks": true, "Unscheduled": true, "all day": true, "repeats": true, "{{title}}": true,
}

func TestMobileAppTemplatesKeepNoWordsOfTheirSource(t *testing.T) {
	n := 0
	for _, id := range siteTemplateIDs(t) {
		if !strings.HasPrefix(id, "app-") {
			continue
		}
		n++
		tpl := siteTemplateByID(id)
		page := siteSlotRe.ReplaceAllString(tpl.html, " ")
		page = regexp.MustCompile(`(?s)<(style|script)\b.*?</(style|script)>`).ReplaceAllString(page, " ")
		for _, node := range regexp.MustCompile(`>([^<>]+)<`).FindAllStringSubmatch(page, -1) {
			text := strings.TrimSpace(node[1])
			if text != "" && !mobileChromeWords[text] && !mobileChromeRe.MatchString(text) {
				t.Errorf("%s: the page keeps the words %q of its source", id, text)
			}
		}
	}
	if n < 14 {
		t.Errorf("%d phone-app templates are embedded, want 15", n)
	}
}
