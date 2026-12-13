package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// blogSamples are the three blog specs of the drawn renderer, one for each look, and the worst case of each.
func blogSamples() map[string]rolecontext.MockUISpec {
	return map[string]rolecontext.MockUISpec{"journal": journalSpec(), "engineering": engineeringSpec(), "essays": essaysSpec(),
		"worst-paper": worstCase(rolecontext.TemplateBlog, "warm"), "worst-dark": worstCase(rolecontext.TemplateBlog, "techy"), "worst-card": worstCase(rolecontext.TemplateBlog, "elegant")}
}

// withBlogCopy gives every screen the lists the Copywriter would write, so a long page has words to show.
func withBlogCopy(spec rolecontext.MockUISpec) rolecontext.MockUISpec {
	screens := append([]rolecontext.MockScreen(nil), spec.Screens...)
	for i := range screens {
		screens[i].Copy = &rolecontext.MockCopy{
			Headings: []string{"Start with what you can measure", "Keep the first version small", "Write down what surprised you", "The part that did not work", "What we would change next time", "A note on trade-offs", "Before you begin", "How it fits together", "Where it went wrong", "What to read next", "Questions we get asked", "Closing thoughts"},
			Lines: []string{
				"We started small, with one team and one change, and watched what happened over a few weeks before touching anything else.",
				"The result was less dramatic than we hoped, and more useful: a short list of things that were slow and a longer list of things that were fine.",
				"If you only take one thing from this note, make it the habit of writing the decision down on the day you make it.",
				"Nothing here is new, but we kept forgetting it until we had to learn it again the expensive way.",
				"Most of the work was boring. The interesting part was deciding what not to do, and sticking to that when it got hard.",
				"A few readers asked how this changes for larger groups. In short: the steps stay the same and the meetings get longer.",
				"We keep a running log of what we tried, so the next person does not have to guess why a choice was made.",
				"None of this needs special tools. A shared document, a calendar reminder and a little patience will do most of the job.",
				"It is tempting to skip the review. We did, twice, and both times the review would have caught the problem.",
				"The simplest version of the idea turned out to be the one that people actually used, which is the only test that counts.",
				"There is a longer version of this story, with more numbers and less tidy conclusions, which we will share when it is ready.",
				"Thanks to everyone who read drafts, argued with us over coffee and pointed out the mistakes we had stopped seeing.",
			},
			Labels:  []string{"Notes", "Essay", "Guide", "Field report", "5 min read", "8 min read", "Planted", "Updated", "Draft"},
			Actions: []string{"Read more", "Subscribe", "Share", "View all"},
			Names:   []string{"Maya", "Tomas", "Ines", "Kofi"},
			Values:  []string{"12", "48", "3.2k", "97%"},
		}
	}
	spec.Screens = screens
	return spec
}

// blogPalette recolours a spec the way a project would: its own colours, a dark palette, a grey primary, a vivid one, or
// a grey primary on a dark ground.
func blogPalette(spec rolecontext.MockUISpec, kind string) rolecontext.MockUISpec {
	switch kind {
	case "dark":
		spec.Theme = sampleTheme("#0f1115", "#171a21", "#eef1f6", "#9aa3b2", "#e0a458", "#6aa6d9", "#7ad0a1")
	case "grey":
		spec.Theme = sampleTheme("#f5f5f5", "#ffffff", "#1c1c1c", "#6b6b6b", "#6b7280", "#9ca3af", "#4b5563")
	case "vivid":
		spec.Theme = sampleTheme("#fffdf7", "#ffffff", "#1b1030", "#5c5470", "#e11d48", "#7c3aed", "#f59e0b")
	case "darkgrey":
		spec.Theme = sampleTheme("#111111", "#1a1a1a", "#f2f2f2", "#a3a3a3", "#9ca3af", "#6b7280", "#d4d4d4")
	}
	return spec
}

// TestWriteBlogSamples writes every sample screen as the site-first renderer draws it, for looking at in a browser.
func TestWriteBlogSamples(t *testing.T) {
	dir := os.Getenv("T12_MOCK_HTML_DIR")
	if dir == "" {
		t.Skip("T12_MOCK_HTML_DIR names the folder the sample pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, base := range blogSamples() {
		for _, kind := range []string{"own", "dark", "grey", "vivid", "darkgrey"} {
			for _, copied := range []bool{true, false} {
				spec := blogPalette(base, kind)
				tag := name + "-" + kind
				if copied {
					spec = withBlogCopy(spec)
					tag += "-copy"
				}
				for _, s := range spec.Screens {
					for _, device := range []string{"desktop", "tablet", "mobile"} {
						doc := renderMockUI(spec, s.ID, device, designBrand, "n", mockNow)
						if err := os.WriteFile(filepath.Join(dir, tag+"__"+s.ID+"__"+device+".html"), []byte(doc), 0o644); err != nil {
							t.Fatal(err)
						}
					}
				}
			}
		}
	}
}

// The look is the drawn flavour's choice: the mood decides, so a project that asks for a techy blog gets the dark
// editorial page and not the paper one, whatever its colours.
func TestTheMoodPicksTheBlogLook(t *testing.T) {
	post := rolecontext.MockScreen{ID: "posts", Name: "Posts", Headline: "All posts"}
	for mood, want := range map[string]string{
		"warm": "blog-paper-index", "calm": "blog-paper-index", "festive": "blog-paper-index", "bold": "blog-paper-index", "": "blog-paper-index",
		"techy": "blog-dark-index", "dark": "blog-dark-index",
		"elegant": "blog-card-index",
	} {
		spec := rolecontext.MockUISpec{Template: rolecontext.TemplateBlog, Mood: mood, Screens: []rolecontext.MockScreen{post}}
		if got := siteTemplateFor(spec, post, "desktop"); got != want {
			t.Errorf("mood %q: the list of posts is drawn from %q, want %q", mood, got, want)
		}
	}
}

// A list of posts is an index page, an article is an article page, and so is a screen that is a page of reading: the
// drawn blog has no form or settings page, so an "About" or a "Subscribe" screen is text, not a grid of cards.
func TestTheScreensLayoutPicksTheBlogPage(t *testing.T) {
	for _, c := range []struct {
		scr  rolecontext.MockScreen
		page string
	}{
		{rolecontext.MockScreen{ID: "home", Name: "Journal", Items: []rolecontext.MockItem{{Title: "A post"}}}, "index"},
		{rolecontext.MockScreen{ID: "tagged", Name: "Sourdough"}, "index"},
		{rolecontext.MockScreen{ID: "article", Name: "Article"}, "article"},
		{rolecontext.MockScreen{ID: "essay-post", Name: "Essay"}, "article"},
		{rolecontext.MockScreen{ID: "x", Name: "X", Layout: layoutDetail}, "article"},
		{rolecontext.MockScreen{ID: "subscribe", Name: "Subscribe", Layout: layoutForm, Items: []rolecontext.MockItem{{Title: "Email"}}}, "article"},
		{rolecontext.MockScreen{ID: "prefs", Name: "Preferences", Layout: layoutSettings, Items: []rolecontext.MockItem{{Title: "Digest"}}}, "article"},
		{rolecontext.MockScreen{ID: "x", Name: "X", Layout: layoutBoard}, "index"},
	} {
		for _, mood := range []string{"warm", "techy", "elegant"} {
			spec := rolecontext.MockUISpec{Template: rolecontext.TemplateBlog, Mood: mood, Screens: []rolecontext.MockScreen{c.scr}}
			got := siteTemplateFor(spec, c.scr, "desktop")
			if !strings.HasSuffix(got, "-"+c.page) {
				t.Errorf("%s screen %q (layout %s), mood %s: drawn from %q, want an %s page", c.scr.ID, c.scr.Name, layoutOf(c.scr), mood, got, c.page)
			}
			if siteTemplateByID(got) == nil {
				t.Errorf("%s: the template %q is not embedded", c.scr.ID, got)
			}
		}
	}
}

// Every screen of every blog sample comes from a template on every device, whatever the palette: the drawn blog is never
// reached, the project's words and colours are on the page, nothing is left unfilled, and each screen can be switched to.
func TestEveryBlogScreenIsDrawnFromATemplate(t *testing.T) {
	for name, base := range blogSamples() {
		worst := strings.HasPrefix(name, "worst-")
		for _, kind := range []string{"own", "dark", "grey"} {
			for _, copied := range []bool{false, true} {
				spec := blogPalette(base, kind)
				if copied {
					spec = withBlogCopy(spec)
				}
				for _, sc := range spec.Screens {
					for _, device := range []string{"desktop", "tablet", "mobile"} {
						where := fmt.Sprintf("%s/%s/%s/%s copy=%v", name, kind, sc.ID, device, copied)
						if id := siteTemplateFor(spec, sc, device); id == "" || siteTemplateByID(id) == nil {
							t.Errorf("%s: no template (%q)", where, id)
							continue
						}
						doc := renderMockUI(spec, sc.ID, device, designBrand, "n", mockNow)
						if strings.Contains(doc, "{{") {
							t.Errorf("%s: a slot or placeholder is left on the page", where)
						}
						text := pageText(doc)
						if !strings.Contains(text, spec.Brand) {
							t.Errorf("%s: the brand %q is missing from the page", where, spec.Brand)
						}
						if !worst && !strings.Contains(text, sc.Headline) {
							t.Errorf("%s: the headline %q is missing from the page", where, sc.Headline)
						}
						if !strings.Contains(doc, `--mk-primary:`+spec.Theme.Primary) {
							t.Errorf("%s: the project's primary colour is not on the page", where)
						}
						for _, other := range spec.Screens {
							if !strings.Contains(doc, `data-screen="`+other.ID+`"`) {
								t.Errorf("%s: no link to the %q screen", where, other.ID)
							}
						}
						if !strings.Contains(doc, `aria-current="page"`) {
							t.Errorf("%s: the shown screen is not marked in the navigation", where)
						}
						if !strings.Contains(doc, `<script nonce="n">`) || !strings.Contains(doc, "#t12-pins") {
							t.Errorf("%s: the comment layer is not on the page", where)
						}
					}
				}
			}
		}
	}
}

// A blog can have six screens (an index, an article, a tag, an about page, ...). Each look must have six navigation
// links on both of its pages, or the sixth screen cannot be reached from the page.
func TestEveryLookHasALinkForEverySixScreens(t *testing.T) {
	var screens []rolecontext.MockScreen
	for i := range 6 {
		id := fmt.Sprintf("s%d", i)
		screens = append(screens, rolecontext.MockScreen{ID: id, Name: "Screen " + id, Headline: "Headline " + id, Items: []rolecontext.MockItem{{Title: "A post", Text: "Some words about it."}}})
	}
	screens[1].Layout = layoutDetail
	for _, mood := range []string{"warm", "techy", "elegant"} {
		spec := rolecontext.MockUISpec{Template: rolecontext.TemplateBlog, Mood: mood, Brand: "Test Brand", Theme: sampleTheme("#faf6f0", "#ffffff", "#1f1a17", "#6b5e55", "#9a3412", "#5b6b3d", "#d97706"), Screens: screens}
		for _, sc := range screens[:2] {
			doc := renderMockUI(spec, sc.ID, "desktop", designBrand, "n", mockNow)
			for _, other := range screens {
				if !strings.Contains(doc, `data-screen="`+other.ID+`"`) {
					t.Errorf("mood %s, page %s: the page has no link to %s", mood, sc.ID, other.ID)
				}
			}
		}
	}
}

var blogParagraphRe = regexp.MustCompile(`(?s)<p\b[^>]*>(.*?)</p>`)

// An article page is long. With the Copywriter's lines every paragraph is a different text; without them the screen's own
// few words repeat, and the page must still be whole.
func TestTheCopywritersLinesFillAnArticle(t *testing.T) {
	distinct := func(doc string) int {
		seen := map[string]bool{}
		for _, m := range blogParagraphRe.FindAllStringSubmatch(doc, -1) {
			if s := pageText(m[1]); len(s) > 40 {
				seen[s] = true
			}
		}
		return len(seen)
	}
	for name, base := range map[string]rolecontext.MockUISpec{"journal": journalSpec(), "engineering": engineeringSpec(), "essays": essaysSpec()} {
		article := ""
		for _, s := range base.Screens {
			if layoutOf(s) == layoutDetail {
				article = s.ID
				break
			}
		}
		plain := renderMockUI(base, article, "desktop", designBrand, "n", mockNow)
		with := renderMockUI(withBlogCopy(base), article, "desktop", designBrand, "n", mockNow)
		a, b := distinct(plain), distinct(with)
		if b < 10 || b <= a {
			t.Errorf("%s: the article shows %d different paragraphs without the lists and %d with them", name, a, b)
		}
		if a == 0 {
			t.Errorf("%s: the article has no paragraph without the lists", name)
		}
	}
}

// Nothing of the website a template was cut from may stay in it: its name, its articles' titles, its authors. The build
// refuses to write such a page (--forbid); this keeps a rebuild without the flag from sneaking one in.
func TestBlogTemplatesCarryNoWordOfTheirSources(t *testing.T) {
	sources := regexp.MustCompile(`(?i)anthropic|claude|maggie|appleton|enlightenment|moedinger|saarinen|linear logo|--color-linear|linear\.app`)
	for _, look := range []string{"paper", "dark", "card"} {
		for _, page := range []string{"index", "article"} {
			id := "blog-" + look + "-" + page
			tpl := siteTemplateByID(id)
			if tpl == nil {
				t.Errorf("%s: not embedded", id)
				continue
			}
			if m := sources.FindString(tpl.html); m != "" {
				t.Errorf("%s: the page still holds %q", id, m)
			}
		}
	}
}
