package ui

import (
	"html"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func siteTemplateIDs(t *testing.T) []string {
	t.Helper()
	files, err := fs.Glob(siteTemplateFS, "sitetemplates/*.html.gz")
	if err != nil || len(files) == 0 {
		t.Fatalf("no site templates are embedded: %v", err)
	}
	ids := make([]string, 0, len(files))
	for _, f := range files {
		ids = append(ids, strings.TrimSuffix(strings.TrimPrefix(f, "sitetemplates/"), ".html.gz"))
	}
	return ids
}

// A mock frame has no network: the page may not name another site to fetch, whatever the template was cut from.
var siteNetworkRe = regexp.MustCompile(`(?i)(\bsrc|\bhref|\baction|\bposter|\bdata)\s*=\s*["']?(https?:)?//|url\(\s*["']?(https?:)?//|@import`)

func TestSiteTemplatesAreSelfContained(t *testing.T) {
	for _, id := range siteTemplateIDs(t) {
		tpl := siteTemplateByID(id)
		if tpl == nil {
			t.Errorf("%s: the template or its slots file cannot be read", id)
			continue
		}
		if len(tpl.html) > 1_400_000 {
			t.Errorf("%s: %d KB of page is too much to send for every frame", id, len(tpl.html)/1024)
		}
		for _, want := range []string{"{{theme}}", "{{title}}", "--mk-bg", "--mk-primary"} {
			if !strings.Contains(tpl.html, want) {
				t.Errorf("%s: the page lacks %q, so a project's colours cannot reach it", id, want)
			}
		}
		if m := siteNetworkRe.FindString(tpl.html); m != "" {
			t.Errorf("%s: the page reaches for the network: %q", id, m)
		}
		if strings.Contains(tpl.html, "<script") || regexp.MustCompile(`\son[a-z]+=`).MatchString(tpl.html) {
			t.Errorf("%s: the page carries script of its own", id)
		}
		for i, s := range tpl.slots {
			if s.I != i || !strings.Contains(tpl.html, "{{s"+strconv.Itoa(i)+"}}") {
				t.Errorf("%s: slot %d is not on the page", id, i)
				break
			}
		}
	}
}

var tagRe = regexp.MustCompile(`(?s)<(style|script)\b.*?</(style|script)>|<[^>]+>`)

// pageText is what a reader sees: the markup removed, runs of space made one, entities decoded.
func pageText(doc string) string {
	return strings.Join(strings.Fields(html.UnescapeString(tagRe.ReplaceAllString(doc, " "))), " ")
}

// Every screen of a spec is a page of the template: all words filled, every nav link a link to a screen of the spec.
func TestSiteTemplateDrawsEveryScreenWithTheProjectsWords(t *testing.T) {
	for name, spec := range landingSamples() {
		if siteTemplateFor(spec, spec.Screens[0], "desktop") == "" {
			continue
		}
		for _, sc := range spec.Screens {
			for _, device := range []string{"desktop", "mobile"} {
				doc := renderMockUI(spec, sc.ID, device, designBrand, "n", mockNow)
				if strings.Contains(doc, "{{") {
					t.Errorf("%s/%s/%s: a slot or placeholder is left on the page", name, sc.ID, device)
				}
				text := pageText(doc)
				if !strings.Contains(text, spec.Brand) || !strings.Contains(text, sc.Headline) {
					t.Errorf("%s/%s/%s: the brand or the headline is missing from the page", name, sc.ID, device)
				}
				if !strings.Contains(doc, `--mk-primary:`+spec.Theme.Primary) {
					t.Errorf("%s/%s/%s: the project's primary colour is not on the page", name, sc.ID, device)
				}
				for _, other := range spec.Screens {
					if !strings.Contains(doc, `data-screen="`+other.ID+`"`) {
						t.Errorf("%s/%s/%s: no link to the %q screen", name, sc.ID, device, other.ID)
					}
				}
				if !strings.Contains(doc, `aria-current="page"`) {
					t.Errorf("%s/%s/%s: the shown screen is not marked in the navigation", name, sc.ID, device)
				}
				if !strings.Contains(doc, `<script nonce="n">`) || !strings.Contains(doc, "#t12-pins") {
					t.Errorf("%s/%s/%s: the comment layer is not on the page", name, sc.ID, device)
				}
			}
		}
	}
}

// A title broken over two lines is two text nodes; the project's headline is cut over them, not repeated in each.
func TestSiteTemplateCutsOneTextOverItsLines(t *testing.T) {
	tpl := &siteTemplate{
		html: "{{s0}}<br>{{s1}}",
		slots: []siteSlot{
			{I: 0, Role: "title", Len: 27, G: 0},
			{I: 1, Role: "title", Len: 33, G: 0},
		},
		groups: [][]int{{0, 1}},
	}
	c := &mockCtx{spec: rolecontext.MockUISpec{Brand: "Marlowe", Screens: []rolecontext.MockScreen{{ID: "home", Name: "Home", Headline: "Slow bread for a long Saturday"}}}}
	c.scr = c.spec.Screens[0]
	got := tpl.fill(c)
	if strings.Join(got, " ") != "Slow bread for a long Saturday" || got[0] == "" || got[1] == "" {
		t.Errorf("headline over two lines: %q", got)
	}
}

// TestWriteSiteSamples writes every sample screen as the site-first renderer draws it, for looking at in a browser.
func TestWriteSiteSamples(t *testing.T) {
	dir := os.Getenv("T12_MOCK_HTML_DIR")
	if dir == "" {
		t.Skip("T12_MOCK_HTML_DIR names the folder the sample pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, spec := range landingSamples() {
		if siteTemplateFor(spec, spec.Screens[0], "desktop") == "" {
			continue
		}
		for _, s := range spec.Screens {
			for _, device := range []string{"desktop", "mobile"} {
				doc := renderMockUI(spec, s.ID, device, designBrand, "n", mockNow)
				if err := os.WriteFile(filepath.Join(dir, "site-landing-"+name+"__"+s.ID+"__"+device+".html"), []byte(doc), 0o644); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

// A template has dozens of boxes of one kind; with the Copywriter's lists none is shown twice until the list runs out,
// and without them the screen's few words repeat.
func TestTheCopywritersListsStopTheSameWordsRepeating(t *testing.T) {
	tpl := siteTemplateByID("tines")
	if tpl == nil {
		t.Fatal("no tines template")
	}
	headings := 0
	for _, s := range tpl.slots {
		if s.Role == "heading" {
			headings++
		}
	}
	if headings < 6 {
		t.Skipf("the template has %d heading boxes", headings)
	}
	distinct := func(spec rolecontext.MockUISpec) int {
		c := &mockCtx{spec: spec, scr: spec.Screens[0], device: "desktop"}
		seen := map[string]bool{}
		for i, w := range tpl.fill(c) {
			if tpl.slots[i].Role == "heading" {
				seen[w] = true
			}
		}
		return len(seen)
	}
	plain := tangleLanding()
	with := tangleLanding()
	list := func(prefix string, n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = prefix + strings.Repeat("x", i%5) + " " + string(rune('a'+i))
		}
		return out
	}
	with.Screens[0].Copy = &rolecontext.MockCopy{Headings: list("Heading", 12), Lines: list("Some line of text goes here", 12), Labels: list("Label", 16), Actions: list("Go", 8), Names: list("Name", 10), Values: list("$", 16)}
	if a, b := distinct(plain), distinct(with); b <= a || b < min(headings, 8) {
		t.Errorf("heading boxes show %d different texts without the lists and %d with them (%d boxes)", a, b, headings)
	}
}

func TestSiteTemplateFrameMayLoadItsOwnFonts(t *testing.T) {
	srv := &Server{}
	rec := httptest.NewRecorder()
	srv.writeMockFrame(rec, "<html></html>", "abc")
	csp := rec.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "font-src data:") || strings.Contains(csp, "font-src *") || strings.Contains(csp, "http") {
		t.Errorf("a frame may load data: fonts and nothing from the network: %q", csp)
	}
}
