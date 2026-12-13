package ui

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

var cdDevices = []string{"desktop", "tablet", "mobile"}

// cdLooks are the palettes a sample is looked at in: its own, a dark one, and one whose primary has no hue.
func cdLooks(spec rolecontext.MockUISpec) map[string]rolecontext.MockUISpec {
	dark, grey := spec, spec
	dark.Theme = sampleTheme("#0f1115", "#171a21", "#e8e8ea", "#9a9aa3", "#7aa2ff", "#c792ea", "#f2c14e")
	grey.Theme.Primary = "#808080"
	return map[string]rolecontext.MockUISpec{"own": spec, "dark": dark, "grey": grey}
}

// cdSiteSamples are the family's samples plus the wedding told in the bold look and with a programme of its own, so that every page of
// both looks (opening, reply, schedule, facts) is on show.
func cdSiteSamples() map[string]rolecontext.MockUISpec {
	out := cdSamples()
	bold := cdWeddingSpec()
	bold.Mood, bold.Font = "bold", "sans"
	bold.Screens = append(bold.Screens, rolecontext.MockScreen{ID: "programme", Name: "Programme", Headline: "The day, hour by hour", Tagline: "Everything happens in the garden.",
		Items: []rolecontext.MockItem{{Title: "Welcome drinks", Text: "On the terrace", Meta: "15:30"}, {Title: "Ceremony", Text: "Short and sweet", Meta: "16:00"}, {Title: "Dinner", Text: "Under the pergola", Meta: "19:00"}}})
	out["countdown-boldwedding"] = bold
	elegant := cdWeddingSpec()
	elegant.Screens = append(elegant.Screens, bold.Screens[len(bold.Screens)-1])
	out["countdown-elegantwedding"] = elegant
	return out
}

// TestWriteSiteCountdownSamples writes every sample screen as the site-first renderer draws it, in three palettes and on three
// devices, for looking at in a browser.
func TestWriteSiteCountdownSamples(t *testing.T) {
	dir := os.Getenv("T12_MOCK_HTML_DIR")
	if dir == "" {
		t.Skip("T12_MOCK_HTML_DIR names the folder the sample pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, base := range cdSiteSamples() {
		for look, spec := range cdLooks(base) {
			for _, s := range spec.Screens {
				for _, device := range cdDevices {
					doc := renderMockUI(spec, s.ID, device, designBrand, "n", mockNow)
					if err := os.WriteFile(filepath.Join(dir, "site-"+name+"-"+look+"__"+s.ID+"__"+device+".html"), []byte(doc), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}

// Every sample screen of the family is a page of a site template on every device, filled with the project's words.
func TestSiteCountdownEveryScreenIsATemplate(t *testing.T) {
	for name, spec := range cdSiteSamples() {
		for _, sc := range spec.Screens {
			for _, device := range cdDevices {
				id := siteTemplateFor(spec, sc, device)
				if id == "" || siteTemplateByID(id) == nil {
					t.Errorf("%s/%s/%s: no site template (%q), so the drawn flavour would be shown", name, sc.ID, device, id)
					continue
				}
				doc := renderMockUI(spec, sc.ID, device, designBrand, "n", mockNow)
				if strings.Contains(doc, "{{") {
					t.Errorf("%s/%s/%s (%s): a slot or token is left on the page", name, sc.ID, device, id)
				}
				text := pageText(doc)
				if !strings.Contains(text, spec.Brand) || !strings.Contains(text, sc.Headline) {
					t.Errorf("%s/%s/%s (%s): the brand or the headline is not on the page", name, sc.ID, device, id)
				}
				for _, other := range spec.Screens {
					if !strings.Contains(doc, `data-screen="`+other.ID+`"`) {
						t.Errorf("%s/%s/%s (%s): no link to the %q screen", name, sc.ID, device, id, other.ID)
					}
				}
				if strings.Count(doc, `aria-current="page"`) != 1 {
					t.Errorf("%s/%s/%s (%s): the shown screen is not the one marked in the navigation", name, sc.ID, device, id)
				}
				if !strings.Contains(doc, `<script nonce="n">`) || !strings.Contains(doc, "#t12-pins") {
					t.Errorf("%s/%s/%s (%s): the comment layer is not on the page", name, sc.ID, device, id)
				}
			}
		}
	}
}

// The look is the drawn pages' choice (cdLook): calm, warm and elegant moods, and serif or rounded type, follow the Aisle wedding
// page; bold, techy and playful moods, and any other type, the Config page. The page of a screen is chosen by what it is.
func TestSiteCountdownChoosesALookAndAPagePerScreen(t *testing.T) {
	timed := rolecontext.MockScreen{ID: "programme", Name: "Programme", Headline: "The day", Items: []rolecontext.MockItem{{Title: "Welcome", Meta: "10:00"}, {Title: "Lunch", Meta: "12:30"}, {Title: "Talk", Meta: "14:00"}}}
	facts := rolecontext.MockScreen{ID: "travel", Name: "Travel", Headline: "Getting there", Items: []rolecontext.MockItem{{Title: "Train", Text: "From the station", Meta: "20 min"}}}
	reply := rolecontext.MockScreen{ID: "rsvp", Name: "RSVP", Headline: "Will you come?", Cta: "Send", Items: []rolecontext.MockItem{{Title: "Full name", Meta: "Your name"}, {Title: "Guests", Meta: "2"}}}
	home := rolecontext.MockScreen{ID: "home", Name: "Event", Headline: "Our day", Target: "2027-06-12T16:00:00", Items: []rolecontext.MockItem{{Title: "Ceremony", Meta: "16:00"}}}
	cases := []struct {
		name, mood, font string
		want             map[string]string // screen id -> template
	}{
		{"elegant", "elegant", "sans", map[string]string{"home": "countdown-aisle-home", "rsvp": "countdown-aisle-rsvp", "programme": "countdown-aisle-schedule", "travel": "countdown-aisle-list"}},
		{"warm", "warm", "sans", map[string]string{"home": "countdown-aisle-home", "rsvp": "countdown-aisle-rsvp"}},
		{"no mood, serif", "", "serif", map[string]string{"home": "countdown-aisle-home", "programme": "countdown-aisle-schedule"}},
		{"no mood, rounded", "", "rounded", map[string]string{"home": "countdown-aisle-home"}},
		{"festive and rounded", "festive", "rounded", map[string]string{"home": "countdown-aisle-home", "travel": "countdown-aisle-list"}},
		{"bold", "bold", "serif", map[string]string{"home": "countdown-config-home", "rsvp": "countdown-config-register", "programme": "countdown-config-schedule", "travel": "countdown-config-info"}},
		{"playful", "playful", "rounded", map[string]string{"home": "countdown-config-home", "rsvp": "countdown-config-register"}},
		{"techy", "techy", "serif", map[string]string{"home": "countdown-config-home", "programme": "countdown-config-schedule"}},
		{"no mood, sans", "", "sans", map[string]string{"home": "countdown-config-home", "travel": "countdown-config-info"}},
		{"festive and display", "festive", "display", map[string]string{"home": "countdown-config-home"}},
	}
	for _, c := range cases {
		spec := rolecontext.MockUISpec{Template: rolecontext.TemplateCountdown, Mood: c.mood, Font: c.font, Brand: "Brand", Theme: sampleTheme("#ffffff", "#f5f5f5", "#111111", "#595959", "#12c76f", "#ff5a1f", "#7b61ff"),
			Screens: []rolecontext.MockScreen{home, reply, timed, facts}}
		for id, want := range c.want {
			var scr rolecontext.MockScreen
			for _, s := range spec.Screens {
				if s.ID == id {
					scr = s
				}
			}
			for _, device := range cdDevices {
				if got := siteTemplateFor(spec, scr, device); got != want {
					t.Errorf("%s: screen %q on %s is drawn from %q, want %q", c.name, id, device, got, want)
				}
			}
		}
	}
}

// The first screen of a spec without a target still has the opening (the drawn pages do the same), and a later screen with a
// target is an opening too.
func TestSiteCountdownTheOpeningIsTheFirstScreenOrOneWithATarget(t *testing.T) {
	spec := cdWeddingSpec()
	spec.Screens[0].Target = ""
	if got := siteTemplateFor(spec, spec.Screens[0], "desktop"); got != "countdown-aisle-home" {
		t.Errorf("first screen without a target: %q", got)
	}
	spec = cdWeddingSpec()
	spec.Screens[2].Target = "2027-06-13T10:00:00"
	if got := siteTemplateFor(spec, spec.Screens[2], "desktop"); got != "countdown-aisle-home" {
		t.Errorf("a later screen with a target: %q", got)
	}
}

var cdUnitRe = regexp.MustCompile(`data-u="([dhms])"`)

// The clock counts down to the screen's target: the viewer's script fills every element with data-target and its data-u units.
func TestSiteCountdownClockCountsDownToTheTarget(t *testing.T) {
	for name, want := range map[string]string{"countdown-wedding": "2027-06-12T16:00:00", "countdown-launch": "2027-05-25T09:00:00", "countdown-birthday": "2027-03-20T18:00:00", "countdown-newyear": "2027-01-01T00:00:00"} {
		spec := cdSamples()[name]
		for _, device := range cdDevices {
			doc := renderMockUI(spec, spec.Screens[0].ID, device, designBrand, "n", mockNow)
			if strings.Count(doc, `data-target="`+want+`"`) != 1 {
				t.Errorf("%s/%s: the clock does not count down to %s", name, device, want)
			}
			var units []string
			for _, m := range cdUnitRe.FindAllStringSubmatch(doc, -1) {
				units = append(units, m[1])
			}
			if strings.Join(units, "") != "dhms" {
				t.Errorf("%s/%s: the clock shows %v, want days, hours, minutes and seconds in that order", name, device, units)
			}
		}
	}
	// a screen that does not count down has no clock
	spec := cdWeddingSpec()
	for _, id := range []string{"rsvp", "travel"} {
		if doc := renderMockUI(spec, id, "desktop", designBrand, "n", mockNow); strings.Contains(doc, `data-target="`) || cdUnitRe.MatchString(doc) {
			t.Errorf("%s: a screen with no target has a clock", id)
		}
	}
	// the page's script ticks the clock: the figures in the markup are only what shows before it runs
	if !strings.Contains(frameScript, "[data-target]") || !strings.Contains(frameScript, `[data-u="'+k+'"]`) {
		t.Fatal("the viewer script no longer drives data-target and data-u, so a template clock would not count")
	}
}

// Every item of a schedule is a row, in the order the Copywriter wrote them, with its time and its words; not the pool of the page's
// boxes, which would put the words of one item beside the time of another.
func TestSiteCountdownScheduleRowsAreTheItemsInOrder(t *testing.T) {
	for name, spec := range cdSiteSamples() {
		for _, scr := range spec.Screens {
			if kind := cdKindOf(spec, scr); kind != cdHome && kind != cdSchedule {
				continue
			}
			t.Run(name+"/"+scr.ID, func(t *testing.T) { cdRowsInOrder(t, spec, scr) })
		}
	}
	// a screen with no items has no rows left over, whichever page it is
	for _, spec := range []rolecontext.MockUISpec{cdWeddingSpec(), cdLaunchSpec()} {
		for i := range spec.Screens {
			spec.Screens[i].Items = nil
		}
		for _, sc := range spec.Screens {
			if doc := renderMockUI(spec, sc.ID, "desktop", designBrand, "n", mockNow); strings.Contains(doc, "{{") || strings.Contains(doc, "mk-row") {
				t.Errorf("%s/%s: a row prototype is left on a screen without items", spec.Brand, sc.ID)
			}
		}
	}
}

func cdRowsInOrder(t *testing.T, spec rolecontext.MockUISpec, scr rolecontext.MockScreen) {
	t.Helper()
	for _, device := range cdDevices {
		text := pageText(renderMockUI(spec, scr.ID, device, designBrand, "n", mockNow))
		at, atMeta := -1, max(0, strings.Index(text, scr.Items[0].Title)-40)
		for _, it := range scr.Items {
			row := strings.Index(text, it.Title)
			if row <= at {
				t.Errorf("%s/%s: %q is not after the item before it", scr.ID, device, it.Title)
				continue
			}
			at = row
			m := strings.Index(text[atMeta:], it.Meta)
			if m < 0 {
				t.Errorf("%s/%s: the time %q of %q is not on the page after the item before it", scr.ID, device, it.Meta, it.Title)
				continue
			}
			atMeta += m + len(it.Meta)
		}
	}
}

// What every screen says of the event comes from the opening screen: its date, its place.
func TestSiteCountdownEveryScreenSpeaksOfTheEvent(t *testing.T) {
	spec := cdWeddingSpec()
	spec.Screens = append(spec.Screens, rolecontext.MockScreen{ID: "programme", Name: "Programme", Headline: "The day", Items: []rolecontext.MockItem{{Title: "Welcome", Meta: "10:00"}, {Title: "Lunch", Meta: "12:30"}}})
	for _, id := range []string{"home", "programme"} {
		text := pageText(renderMockUI(spec, id, "desktop", designBrand, "n", mockNow))
		if !strings.Contains(text, "12 June 2027") {
			t.Errorf("%s: the date of the event is not on the page", id)
		}
	}
	if text := pageText(renderMockUI(spec, "home", "desktop", designBrand, "n", mockNow)); !strings.Contains(text, "Quinta do Vale, Porto") {
		t.Error("the place the tagline names is not on the opening")
	}
	launch := cdLaunchSpec()
	text := pageText(renderMockUI(launch, "home", "desktop", designBrand, "n", mockNow))
	for _, want := range []string{"25 May 2027", "09:00", "Fish Market Hall, Bergen", "Early tickets on sale now", "Get tickets"} {
		if !strings.Contains(text, want) {
			t.Errorf("launch opening lacks %q", want)
		}
	}
}

// The menu has a link for every screen, however many a spec has, and marks the shown one.
func TestSiteCountdownMenuHasALinkPerScreen(t *testing.T) {
	for _, base := range []rolecontext.MockUISpec{cdWeddingSpec(), cdLaunchSpec()} {
		spec := base
		for _, extra := range []string{"gifts", "faq", "stay"} {
			spec.Screens = append(spec.Screens, rolecontext.MockScreen{ID: extra, Name: strings.ToUpper(extra[:1]) + extra[1:], Headline: "More about " + extra})
		}
		for i, sc := range spec.Screens {
			doc := renderMockUI(spec, sc.ID, "mobile", designBrand, "n", mockNow)
			for _, other := range spec.Screens {
				if !strings.Contains(doc, `data-screen="`+other.ID+`"`) {
					t.Errorf("%s/%s: no link to %q among %d screens", spec.Brand, sc.ID, other.ID, len(spec.Screens))
				}
			}
			if !strings.Contains(doc, `data-screen="`+spec.Screens[i].ID+`" aria-current="page"`) {
				t.Errorf("%s/%s: the shown screen is not marked", spec.Brand, sc.ID)
			}
		}
	}
}

// A reply is a choice and the fields to fill; the page does not wait, disabled, for an answer the mock cannot give.
func TestSiteCountdownReplyPageIsLive(t *testing.T) {
	doc := renderMockUI(cdWeddingSpec(), "rsvp", "desktop", designBrand, "n", mockNow)
	text := pageText(doc)
	for _, want := range []string{"Yes, I will be there", "Not able to", "Send reply", "Full name", "Dietary needs", "Anything the kitchen should know"} {
		if !strings.Contains(text, want) {
			t.Errorf("reply page lacks %q", want)
		}
	}
	if regexp.MustCompile(`\sdisabled[=>\s]`).MatchString(doc) {
		t.Error("a control of the reply page is disabled")
	}
}

// Nothing of the sites the templates were cut from is left in what a reader sees: their names, their couple, their conference.
func TestSiteCountdownTemplatesKeepNoWordOfTheirSources(t *testing.T) {
	forbidden := []string{"figma", "config 20", "aisle", "ingrid", "matteo", "copenhagen", "kanalhuset", "pier 80", "san francisco", "early bird", "leadership collective"}
	n := 0
	for _, id := range siteTemplateIDs(t) {
		if !strings.HasPrefix(id, "countdown-") {
			continue
		}
		n++
		text := strings.ToLower(pageText(siteTemplateByID(id).html))
		for _, w := range forbidden {
			if strings.Contains(text, w) {
				t.Errorf("%s: the page text still holds %q", id, w)
			}
		}
	}
	if n != 8 {
		t.Errorf("%d countdown templates are embedded, want 8", n)
	}
}

// A palette with no hue (a grey primary) and a dark one still give a page where the text on the primary fill reads.
func TestSiteCountdownTextOnThePrimaryReads(t *testing.T) {
	for name, base := range cdSamples() {
		for look, spec := range cdLooks(base) {
			doc := renderMockUI(spec, spec.Screens[0].ID, "desktop", designBrand, "n", mockNow)
			on := regexp.MustCompile(`--mk-on-primary:(#[0-9a-f]{6})`).FindStringSubmatch(doc)
			if on == nil {
				t.Fatalf("%s/%s: the page has no --mk-on-primary", name, look)
			}
			if c := rolecontext.Contrast(on[1], spec.Theme.Primary); c < 4.5 {
				t.Errorf("%s/%s: text on the primary %s is %s, %.1f:1", name, look, spec.Theme.Primary, on[1], c)
			}
		}
	}
}
