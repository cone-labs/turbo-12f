package rolecontext

import (
	"slices"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/assets"
	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

func styledMock(template, style, background string) MockUISpec {
	m := designerMock()
	m.Template, m.Style = template, style
	m.Theme.Background, m.Theme.Surface, m.Theme.Text, m.Theme.Muted = background, background, "#111111", "#444444"
	if MockGroundOf(background) == GroundDark {
		m.Theme.Text, m.Theme.Muted = "#f5f5f5", "#c2c2c2"
	}
	return m
}

func TestTheStyleTableIsTheOnlyListOfStylesAndItsFieldsAreFilledIn(t *testing.T) {
	if len(MockStyles) != 32 || MockStyles[0] != "swiss" || MockStyles[31] != "soft-illustration" {
		t.Fatalf("the catalogue is not the 32 styles of design/mock-references/art-styles.md in order: %v", MockStyles)
	}
	seen := map[string]bool{}
	for _, s := range MockStyleTable {
		switch {
		case seen[s.ID]:
			t.Errorf("%s is listed twice", s.ID)
		case s.Label == "" || s.Trait == "" || s.Family == "":
			t.Errorf("%s has an empty label, trait or family: %+v", s.ID, s)
		case !slices.Contains([]string{GroundLight, GroundDark, GroundAny}, s.Ground):
			t.Errorf("%s has ground %q", s.ID, s.Ground)
		}
		seen[s.ID] = true
	}
	if got := mustJSON(designerMock()); strings.Contains(got, `"style"`) {
		t.Errorf("a mock with no style writes one: %s", got)
	}
	if MockStyleLabel("neo-brutal") != "Neo-brutalism" || MockStyleLabel("not-a-style") != "not-a-style" {
		t.Errorf("labels: %q %q", MockStyleLabel("neo-brutal"), MockStyleLabel("not-a-style"))
	}
	if l := MockStyleList(); !strings.Contains(l, "`aurora-glass` (night sky ribbons") || strings.Count(l, "` (") != 32 {
		t.Errorf("the prompt list: %s", l)
	}
}

func TestAStyleNeedsATemplateThatDrawsItAndAPageItFits(t *testing.T) {
	for name, tc := range map[string]struct {
		mock MockUISpec
		want string
	}{
		"a style on a light page":             {styledMock(TemplateLanding, "editorial", "#f3eee4"), ""},
		"a dark style on a dark page":         {styledMock(TemplateLanding, "aurora-glass", "#0a0e1d"), ""},
		"a style with both grounds on either": {styledMock(TemplateLanding, "neo-brutal", "#0a0e1d"), ""},
		"no style at all":                     {styledMock(TemplateLanding, "", "#0a0e1d"), ""},
		"an unknown id":                       {styledMock(TemplateLanding, "cubism", "#f3eee4"), "not one of"},
		"a light style on a dark page":        {styledMock(TemplateLanding, "editorial", "#0a0e1d"), "drawn on a light page"},
		"a dark style on a light page":        {styledMock(TemplateLanding, "aurora-glass", "#f3eee4"), "drawn on a dark page"},
		"a mid-tone page": {func() MockUISpec {
			m := styledMock(TemplateLanding, "neo-brutal", "#808080")
			m.Theme.Muted = "#1a1a1a"
			return m
		}(), "mid tone"},
		"a style the dashboard does not draw":        {styledMock(TemplateDashboard, "editorial", "#f3eee4"), "not drawn for the dashboard template"},
		"a style the phone app does not draw":        {styledMock(TemplateMobileApp, "memphis", "#fff6e0"), "not drawn for the mobile-app template"},
		"a tool-safe style on the dashboard":         {styledMock(TemplateDashboard, "swiss", "#f4f2ee"), ""},
		"a tool-safe dark style on the phone app":    {styledMock(TemplateMobileApp, "terminal", "#070b08"), ""},
		"a non-tool style on a shop is fine":         {styledMock(TemplateEcommerce, "memphis", "#fff6e0"), ""},
		"a refused style names the ones that remain": {styledMock(TemplateDashboard, "pixel", "#1b1740"), "swiss"},
	} {
		t.Run(name, func(t *testing.T) {
			m := tc.mock
			err := checkMockUI(&m)
			switch {
			case tc.want == "" && err != nil:
				t.Fatalf("refused: %v", err)
			case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
				t.Fatalf("wanted a refusal naming %q, got %v", tc.want, err)
			}
		})
	}
}

func TestAPersonNamesAStyleInTheirOwnWordsOrDoesNot(t *testing.T) {
	for text, want := range map[string]string{
		"Make it feel brutalist and loud":                 "neo-brutal",
		"neo-brutalism please":                            "neo-brutal",
		"Swiss style, like Helvetica posters":             "swiss",
		"a Y2K vibe":                                      "y2k-chrome",
		"I want a hacker terminal look":                   "terminal",
		"frosted glass cards over an aurora":              "aurora-glass",
		"8-bit":                                           "pixel",
		"very Memphis, with squiggles":                    "memphis",
		"Art Deco, think Gatsby":                          "art-deco",
		"like a blueprint":                                "blueprint",
		"a zine for our band":                             "riso",
		"scrapbook feel":                                  "collage",
		"hand-drawn doodles":                              "hand-drawn",
		"calm, wabi-sabi":                                 "wabi-sabi",
		"Scandinavian and warm":                           "scandi",
		"a magazine look":                                 "editorial",
		"cyberpunk":                                       "dark-neon",
		"a big type statement":                            "big-type",
		"squiggle and then brutalist":                     "memphis",
		"Our shop sells organic bread in a grid of cards": "",
		"a terminal at the airport":                       "",
		"chrome and glass bottles":                        "",
		"warm and calm":                                   "",
		"":                                                "",
	} {
		if got := MockStyleNamed(text); got != want {
			t.Errorf("%q names %q, want %q", text, got, want)
		}
	}
	for _, s := range styleWordTable {
		if _, ok := MockStyleInfo(s.id); !ok {
			t.Errorf("the word table names %q, which is not a style", s.id)
		}
	}
}

func TestADesignerMayChooseTheStyleUnlessThePersonNamedOneOrAskedForTheChange(t *testing.T) {
	mock := styledMock(TemplateLanding, "", "#f3eee4")
	out, err := mergeDesign(mock, designPass{System: "turbo-12f", Brief: "Type: serif.", Style: "editorial"}, designLocks{}, "")
	if err != nil || out.Style != "editorial" || mock.Style != "" {
		t.Fatalf("a style was not chosen: %+v %v (the input was %+v)", out, err, mock)
	}
	if again, err := mergeDesign(out, designPass{System: "turbo-12f", Brief: "x", Style: "neo-brutal"}, designLocks{}, ""); err != nil || again.Style != "neo-brutal" {
		t.Fatalf("the creator's style was not changed: %+v %v", again, err)
	}
	for name, tc := range map[string]struct {
		mock  MockUISpec
		pass  designPass
		locks designLocks
		want  string
	}{
		"the person named a style": {out, designPass{System: "geist", Brief: "x", Style: "swiss"}, designLocks{Style: true}, "leave style out"},
		"a dark style, a light page": {mock, designPass{System: "geist", Brief: "x", Style: "aurora-glass"}, designLocks{},
			"drawn on a dark page"},
		"a style on a template that does not draw it": {styledMock(TemplateDashboard, "", "#f3eee4"), designPass{System: "geist", Brief: "x", Style: "editorial"}, designLocks{},
			"not drawn for the dashboard template"},
		"a theme that no longer fits the style": {out, designPass{System: "geist", Brief: "x", Theme: &MockTheme{Background: "#0b0f1a", Surface: "#141a2b", Text: "#f5f7ff", Muted: "#aab4d4", Primary: "#e8b84a", Secondary: "#8f9bd0", Accent: "#e8b84a"}}, designLocks{},
			"drawn on a light page"},
	} {
		t.Run(name, func(t *testing.T) {
			orig := mustJSON(tc.mock)
			got, err := mergeDesign(tc.mock, tc.pass, tc.locks, "")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("wanted a refusal naming %q, got %v", tc.want, err)
			}
			if mustJSON(got) != orig {
				t.Fatalf("a refused pass changed the mock: %s", mustJSON(got))
			}
		})
	}
}

func TestThePersonsWordsAndImagesLockTheStyle(t *testing.T) {
	look := func(text, quote string) spec.MustHaves {
		return spec.MustHaves{Look: spec.MustHave{Text: text, Quote: quote}}
	}
	for name, tc := range map[string]struct {
		mh   spec.MustHaves
		turn designTurn
		want bool
	}{
		"a look that names a style":            {look("Brutalist, black outlines", "brutalist"), designTurn{}, true},
		"a message that names a style":         {look("", ""), designTurn{Said: []string{"can it look like a blueprint?"}}, true},
		"a pin that names a style":             {look("", ""), designTurn{Pins: []MockComment{{N: 1, Note: "make this Memphis"}}}, true},
		"an earlier pin that names a style":    {look("", ""), designTurn{Earlier: []MockComment{{N: 1, Note: "zine feel"}}}, true},
		"a reference image":                    {look("", ""), designTurn{Images: true}, true},
		"a request for a visual change":        {look("", ""), designTurn{PersonAsked: true}, true},
		"a look with no style in it":           {look("Warm and calm", "warm"), designTurn{}, false},
		"a colour is not a style":              {look("Cream with caramel #D97706 buttons", "caramel"), designTurn{}, false},
		"the lock stays on a later quiet turn": {look("", ""), designTurn{Locked: designLocks{Style: true}}, true},
	} {
		if got := locksFor(tc.mh, tc.turn).Style; got != tc.want {
			t.Errorf("%s: style locked = %v, want %v", name, got, tc.want)
		}
	}
}

func TestTheBriefNamesTheArtStyleAndSaysWhenTheDesignerChangedIt(t *testing.T) {
	before := styledMock(TemplateLanding, "", "#f3eee4")
	after := before
	after.Style = "editorial"
	changed := designBlock(designPass{System: "turbo-12f", Brief: "Serif headline because the person asked for a magazine."}, before, after)
	for _, want := range []string{"replace any colour, mood, font style, art style or layout", "Art style: Editorial (warm paper, big light serif"} {
		if !strings.Contains(changed, want) {
			t.Errorf("the block lacks %q:\n%s", want, changed)
		}
	}
	kept := designBlock(designPass{System: "turbo-12f", Brief: "x"}, after, after)
	if !strings.Contains(kept, "Art style: Editorial") || strings.Contains(kept, "replace any") {
		t.Errorf("a style the creator chose is not named, or is claimed as a change:\n%s", kept)
	}
	if none := designBlock(designPass{System: "turbo-12f", Brief: "x"}, before, before); strings.Contains(none, "Art style") {
		t.Errorf("a mock with no style names one:\n%s", none)
	}
}

func idsWhere(keep func(MockStyle) bool) []string {
	var ids []string
	for _, s := range MockStyleTable {
		if keep(s) {
			ids = append(ids, s.ID)
		}
	}
	return ids
}

func TestThePromptsAndTheSkillCarryTheSameStylesAsTheTable(t *testing.T) {
	creator, err := assets.Files.ReadFile(PromptFile)
	if err != nil {
		t.Fatal(err)
	}
	skill, err := assets.Files.ReadFile("skills/design-taste/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	groups := map[string][]string{
		"every id, in order":       MockStyles,
		"the tool-safe styles":     idsWhere(func(s MockStyle) bool { return s.Tools }),
		"the dark-ground styles":   idsWhere(func(s MockStyle) bool { return s.Ground == GroundDark }),
		"the either-ground styles": idsWhere(func(s MockStyle) bool { return s.Ground == GroundAny }),
	}
	for what, ids := range groups {
		if plain := strings.Join(ids, ", "); !strings.Contains(string(creator), plain) {
			t.Errorf("%s: the Context creator's prompt lacks %q", what, plain)
		}
		if what == "every id, in order" {
			continue
		}
		if ticked := "`" + strings.Join(ids, "`, `") + "`"; what != "the either-ground styles" && !strings.Contains(string(skill), ticked) {
			t.Errorf("%s: the design-taste skill lacks %s", what, ticked)
		}
	}
	for _, s := range MockStyleTable {
		if !strings.Contains(string(skill), "| `"+s.ID+"` |") {
			t.Errorf("the design-taste skill has no row for %s", s.ID)
		}
	}
	designer, err := assets.Files.ReadFile(DesignerPromptFile)
	if err != nil || !strings.Contains(string(designer), "- `style`:") {
		t.Errorf("the designer's prompt does not describe style: %v", err)
	}
}
