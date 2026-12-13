package ui

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// portfolioSamples are the four portfolio samples of the drawn renderer, each with the about and contact screens a
// Designer may add to the work and the case study.
func portfolioSamples() map[string]rolecontext.MockUISpec {
	out := map[string]rolecontext.MockUISpec{}
	for name, spec := range map[string]rolecontext.MockUISpec{"calm": calmPortfolioSpec(), "studio": studioPortfolioSpec(), "tech": techPortfolioSpec(), "florist": floristPortfolioSpec()} {
		spec.Screens = append(append([]rolecontext.MockScreen{}, spec.Screens...),
			rolecontext.MockScreen{ID: "about", Name: "About", Eyebrow: "Who we are", Headline: "A small team that likes finishing things", Tagline: "Six people, one table and a long list of clients who came back.", Cta: "Read our story",
				Items: []rolecontext.MockItem{mkItem("Founded", "Twelve years ago in a spare room.", "2014"), mkItem("Team", "Six designers and makers.", ""), mkItem("Clients", "Forty and counting.", "")}},
			rolecontext.MockScreen{ID: "contact", Name: "Contact", Eyebrow: "Say hello", Headline: "Tell us about the thing you want made", Tagline: "We answer within two working days.", Cta: "Send the brief",
				Items: []rolecontext.MockItem{mkItem("Name", "Your name", ""), mkItem("Email", "you@example.com", ""), mkItem("Message", "What are you making?", "")}})
		out[name] = spec
	}
	return out
}

// portfolioVariants repaints a sample in a light palette, a dark one and one with a grey primary: the cases where a
// recoloured template goes wrong first.
func portfolioVariants(name string, spec rolecontext.MockUISpec) map[string]rolecontext.MockUISpec {
	light, dark, grey := spec, spec, spec
	light.Theme = sampleTheme("#fffaf3", "#ffffff", "#2a1710", "#6b4a3a", "#be123c", "#7c3aed", "#d97706")
	dark.Theme = sampleTheme("#0b0d10", "#14171c", "#e8eaed", "#9aa0a8", "#7dd3fc", "#a78bfa", "#fbbf24")
	grey.Theme = sampleTheme("#f4f4f4", "#ffffff", "#222222", "#6b6b6b", "#777777", "#999999", "#555555")
	return map[string]rolecontext.MockUISpec{name: spec, name + "-light": light, name + "-dark": dark, name + "-grey": grey}
}

func TestWriteSitePortfolioSamples(t *testing.T) {
	dir := os.Getenv("T12_MOCK_HTML_DIR")
	if dir == "" {
		t.Skip("T12_MOCK_HTML_DIR names the folder the sample pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	samples := portfolioSamples()
	for _, mood := range []string{"calm", "bold", "techy"} {
		samples["worst-"+mood] = worstCase(rolecontext.TemplatePortfolio, mood)
	}
	for name, spec := range samples {
		for vname, v := range portfolioVariants(name, spec) {
			for _, s := range v.Screens {
				doc := renderMockUI(v, s.ID, "desktop", designBrand, "n", mockNow)
				if err := os.WriteFile(filepath.Join(dir, "portfolio-"+vname+"__"+s.ID+".html"), []byte(doc), 0o644); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

// portfolioLookOfID is the look a template id names: portfolio-<look>-<page>.
func portfolioLookOfID(id string) string {
	parts := strings.Split(id, "-")
	if len(parts) != 3 || parts[0] != "portfolio" {
		return ""
	}
	return parts[1]
}

// Every screen of every portfolio sample, in every palette, is drawn from a site template on all three devices: the
// drawn flavour is never reached. The page carries the project's brand and the screen's headline as text, no slot is
// left empty-handed, and the comment layer is on it.
func TestPortfolioSamplesAreDrawnFromSiteTemplatesOnEveryDevice(t *testing.T) {
	for name, spec := range portfolioSamples() {
		for vname, v := range portfolioVariants(name, spec) {
			for _, sc := range v.Screens {
				for _, device := range []string{"desktop", "tablet", "mobile"} {
					id := siteTemplateFor(v, sc, device)
					if id == "" || siteTemplateByID(id) == nil {
						t.Errorf("%s/%s/%s: no site template (%q)", vname, sc.ID, device, id)
						continue
					}
					doc := renderMockUI(v, sc.ID, device, designBrand, "n", mockNow)
					if strings.Contains(doc, "{{") {
						t.Errorf("%s/%s/%s: a slot or placeholder is left on the page", vname, sc.ID, device)
					}
					text := pageText(doc)
					if !strings.Contains(text, v.Brand) || !strings.Contains(text, sc.Headline) {
						t.Errorf("%s/%s/%s (%s): the brand or the headline is missing from the page", vname, sc.ID, device, id)
					}
					if !strings.Contains(doc, `--mk-primary:`+v.Theme.Primary) || !strings.Contains(doc, `--mk-bg:`+v.Theme.Background) {
						t.Errorf("%s/%s/%s: the project's colours are not on the page", vname, sc.ID, device)
					}
					if !strings.Contains(doc, `<script nonce="n">`) || !strings.Contains(doc, "#t12-pins") {
						t.Errorf("%s/%s/%s: the comment layer is not on the page", vname, sc.ID, device)
					}
				}
			}
		}
	}
}

// A navigation link is a link to a screen of the spec, and the page links as many different screens as the template has
// links (the studio and the capitals page have a header and a footer menu, the quiet page a row of links under the bio).
func TestPortfolioPagesLinkTheScreensOfTheSpec(t *testing.T) {
	for name, spec := range portfolioSamples() {
		for _, sc := range spec.Screens {
			id := siteTemplateFor(spec, sc, "desktop")
			links := 0
			for _, s := range siteTemplateByID(id).slots {
				if s.Nav != nil {
					links++
				}
			}
			if links < 3 {
				t.Errorf("%s/%s: the template %s has %d navigation links; a viewer cannot leave the page", name, sc.ID, id, links)
			}
			doc := renderMockUI(spec, sc.ID, "desktop", designBrand, "n", mockNow)
			seen := map[string]bool{}
			known := map[string]bool{}
			for _, s := range spec.Screens {
				known[s.ID] = true
			}
			for _, m := range regexp.MustCompile(`data-screen="([^"]*)"`).FindAllStringSubmatch(doc, -1) {
				seen[m[1]] = true
				if !known[m[1]] {
					t.Errorf("%s/%s: a link goes to the unknown screen %q", name, sc.ID, m[1])
				}
			}
			if want := min(links, len(spec.Screens)); len(seen) < want {
				t.Errorf("%s/%s (%s): %d screens are linked, want %d", name, sc.ID, id, len(seen), want)
			}
		}
	}
}

// The work screen shows the pieces of work the project listed, each with its own title, in the order it gave them.
func TestPortfolioIndexShowsTheProjectsWork(t *testing.T) {
	for name, spec := range portfolioSamples() {
		work := spec.Screens[0]
		text := pageText(renderMockUI(spec, work.ID, "desktop", designBrand, "n", mockNow))
		last := -1
		for _, it := range work.Items[:min(len(work.Items), 5)] {
			at := strings.Index(text, it.Title)
			if at < 0 {
				t.Errorf("%s: %q is not on the work page", name, it.Title)
				continue
			}
			if at < last {
				t.Errorf("%s: %q comes before the piece the project listed ahead of it", name, it.Title)
			}
			last = at
		}
	}
}

// A case study shows one piece in full: its facts (client, role, result) are on the page, not only its title.
func TestPortfolioCaseShowsTheFacts(t *testing.T) {
	for name, spec := range portfolioSamples() {
		for _, sc := range spec.Screens {
			if layoutOf(sc) != layoutDetail {
				continue
			}
			text := pageText(renderMockUI(spec, sc.ID, "desktop", designBrand, "n", mockNow))
			shown := 0
			for _, it := range sc.Items {
				if strings.Contains(text, it.Text) || strings.Contains(text, it.Title) {
					shown++
				}
			}
			if shown < 2 {
				t.Errorf("%s/%s: %d of %d facts are on the page", name, sc.ID, shown, len(sc.Items))
			}
		}
	}
}

func TestPortfolioLookFollowsTheMood(t *testing.T) {
	want := map[string]string{
		"calm": portfolioCalm, "elegant": portfolioCalm, "warm": portfolioCalm,
		"techy": portfolioWeb, "dark": portfolioWeb,
		"bold": portfolioStudio, "playful": portfolioStudio, "festive": portfolioStudio, "": portfolioStudio,
	}
	for mood, look := range want {
		spec := studioPortfolioSpec()
		spec.Mood = mood
		for _, sc := range spec.Screens {
			if got := portfolioLookOfID(siteTemplateFor(spec, sc, "desktop")); got != look {
				t.Errorf("mood %q, screen %s: drawn as the %q look, want %q", mood, sc.ID, got, look)
			}
		}
	}
}

func TestPortfolioPageTypeFollowsTheScreen(t *testing.T) {
	items := []rolecontext.MockItem{mkItem("One", "A thing", "2026"), mkItem("Two", "Another", "2025")}
	for _, c := range []struct {
		scr  rolecontext.MockScreen
		want string
	}{
		{rolecontext.MockScreen{ID: "work", Name: "Work", Items: items}, "index"},
		{rolecontext.MockScreen{ID: "projects", Name: "Selected projects", Items: items}, "index"},
		{rolecontext.MockScreen{ID: "case-study", Name: "Clinic booking", Items: items}, "case"},
		{rolecontext.MockScreen{ID: "piece", Name: "Piece", Layout: "detail", Items: items}, "case"},
		{rolecontext.MockScreen{ID: "profile", Name: "Profile", Items: items}, "case"},
		{rolecontext.MockScreen{ID: "about", Name: "About me", Items: items}, "about"},
		{rolecontext.MockScreen{ID: "contact", Name: "Contact", Items: items}, "about"},
		{rolecontext.MockScreen{ID: "contact", Name: "Contact"}, "about"},
		{rolecontext.MockScreen{ID: "hire", Name: "Hire us", Layout: "form", Items: items}, "about"},
		{rolecontext.MockScreen{ID: "writing", Name: "Writing", Items: items}, "about"},
		// a layout a portfolio hardly has still shows the work, never the generic app page
		{rolecontext.MockScreen{ID: "schedule", Name: "Schedule", Layout: "calendar", Items: items}, "index"},
		{rolecontext.MockScreen{ID: "board", Name: "Board", Layout: "board", Items: items}, "index"},
		{rolecontext.MockScreen{ID: "stats", Name: "Numbers", Layout: "chart", Items: items}, "index"},
		{rolecontext.MockScreen{ID: "prefs", Name: "Preferences", Layout: "settings", Items: items}, "index"},
	} {
		spec := calmPortfolioSpec()
		spec.Screens = []rolecontext.MockScreen{c.scr}
		for _, device := range []string{"desktop", "tablet", "mobile"} {
			if got, want := siteTemplateFor(spec, c.scr, device), "portfolio-calm-"+c.want; got != want {
				t.Errorf("%s on %s: %q, want %q", c.scr.ID, device, got, want)
			}
		}
	}
}

// Every template the family can name exists, is cut from a page with a way out, and is not the old drawn flavour.
func TestPortfolioTemplatesExist(t *testing.T) {
	for _, look := range []string{portfolioStudio, portfolioCalm, portfolioWeb} {
		for _, page := range []string{"index", "case", "about"} {
			id := "portfolio-" + look + "-" + page
			if siteTemplateByID(id) == nil {
				t.Errorf("%s is not embedded", id)
			}
		}
	}
}

// The worst case of the drawn pages (an unbreakable 87-letter word, one-word pieces, a brand twice as long as a line) is
// still drawn from a template in each look: no slot is left, the long brand is on every page, and a case study keeps its
// long headline (cut where the box ends, not dropped for the screen's name).
func TestPortfolioWorstCaseIsStillDrawnFromTemplates(t *testing.T) {
	for _, mood := range []string{"calm", "bold", "techy"} {
		spec := worstCase(rolecontext.TemplatePortfolio, mood)
		for _, sc := range spec.Screens {
			id := siteTemplateFor(spec, sc, "mobile")
			if id == "" {
				t.Errorf("%s/%s: drawn by the old flavour", mood, sc.ID)
				continue
			}
			doc := renderMockUI(spec, sc.ID, "mobile", designBrand, "n", mockNow)
			text := pageText(doc)
			if strings.Contains(doc, "{{") || !strings.Contains(text, spec.Brand) {
				t.Errorf("%s/%s (%s): slots are left or the brand is missing", mood, sc.ID, id)
			}
			if layoutOf(sc) == layoutDetail && !strings.Contains(text, "Internationalisation-considerations") {
				t.Errorf("%s/%s (%s): the long headline is missing from the case study", mood, sc.ID, id)
			}
		}
	}
}

var portfolioLabelAttrRe = regexp.MustCompile(`(?i)\b(aria-label|title|alt|placeholder|value|content)="[^"]*[a-z][^"]*"`)

// A template keeps no word of the page it was cut from: every text of the page is a slot, and no label, title or alt
// attribute carries a sentence. (The build step enforces it with --scrub; this holds the embedded files to it.)
func TestPortfolioTemplatesKeepNoWordOfTheirSource(t *testing.T) {
	slot := regexp.MustCompile(`\{\{[a-z0-9]+\}\}`)
	letters := regexp.MustCompile(`\p{L}`)
	for _, look := range []string{portfolioStudio, portfolioCalm, portfolioWeb} {
		for _, page := range []string{"index", "case", "about"} {
			id := "portfolio-" + look + "-" + page
			tpl := siteTemplateByID(id)
			if tpl == nil {
				t.Errorf("%s is not embedded", id)
				continue
			}
			body := tpl.html[strings.Index(tpl.html, "<body"):]
			if left := slot.ReplaceAllString(pageText(body), ""); letters.MatchString(left) {
				t.Errorf("%s: words of the source page are still on it: %.80q", id, strings.TrimSpace(left))
			}
			if m := portfolioLabelAttrRe.FindString(body); m != "" {
				t.Errorf("%s: an attribute still carries the source's words: %.80s", id, m)
			}
		}
	}
}
