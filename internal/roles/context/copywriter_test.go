package rolecontext

import (
	"fmt"
	"strings"
	"testing"
)

func pool(prefix string, n, words int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = prefix + fmt.Sprint(i) + strings.Repeat(" word", words-1)
	}
	return out
}

func goodCopy(screen string) copyScreen {
	return copyScreen{Screen: screen, MockCopy: MockCopy{
		Headings: pool("Heading", 9, 3), Lines: pool("Line", 9, 12), Labels: pool("Label", 13, 2),
		Actions: pool("Act", 6, 2), Names: pool("Name", 9, 1), Values: pool("Value", 13, 1),
	}}
}

func TestACopyPassFillsEveryScreenAndOnlyAddsLists(t *testing.T) {
	before := designerMock()
	out, err := mergeCopy(before, copyPass{Screens: []copyScreen{goodCopy("today"), goodCopy("settings")}})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range out.Screens {
		if s.Copy == nil || len(s.Copy.Headings) != 9 || len(s.Copy.Values) != 13 {
			t.Fatalf("screen %s lacks its lists: %+v", s.ID, s.Copy)
		}
	}
	if mustJSON(withoutCopy(&out)) != mustJSON(before) {
		t.Fatalf("the copy pass changed more than the lists:\n%s\n%s", mustJSON(withoutCopy(&out)), mustJSON(before))
	}
	if before.Screens[0].Copy != nil {
		t.Fatal("the pass edited the mock it was given instead of a copy")
	}
}

func TestACopyPassThatBreaksARuleIsRefusedAndSaysWhich(t *testing.T) {
	for name, tc := range map[string]struct {
		edit func(*copyScreen)
		drop string
		want string
	}{
		"a link":           {func(c *copyScreen) { c.Lines[0] = "Visit https://example.com for more words here today" }, "", "link"},
		"an address":       {func(c *copyScreen) { c.Labels[0] = "mail@us" }, "", "address"},
		"a colour":         {func(c *copyScreen) { c.Actions[0] = "Use #ff00aa" }, "", "colour"},
		"filler":           {func(c *copyScreen) { c.Headings[0] = "Lorem ipsum dolor" }, "", "filler"},
		"too long a label": {func(c *copyScreen) { c.Labels[0] = "one two three four five six" }, "", "too long"},
		"too short a line": {func(c *copyScreen) { c.Lines[0] = "Short line" }, "", "too short"},
		"too few names":    {func(c *copyScreen) { c.Names = c.Names[:3] }, "", "at least 8"},
		"repeats count once": {func(c *copyScreen) {
			for i := range c.Values {
				c.Values[i] = "Same"
			}
		}, "", "at least 12"},
		"a missing screen": {func(*copyScreen) {}, "settings", "no words"},
	} {
		t.Run(name, func(t *testing.T) {
			mock := designerMock()
			orig := mustJSON(mock)
			today := goodCopy("today")
			tc.edit(&today)
			screens := []copyScreen{today, goodCopy("settings")}
			if tc.drop != "" {
				screens = screens[:1]
			}
			out, err := mergeCopy(mock, copyPass{Screens: screens})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("wanted a refusal naming %q, got %v", tc.want, err)
			}
			if mustJSON(out) != orig || mustJSON(mock) != orig {
				t.Fatal("a refused pass changed the mock")
			}
		})
	}
}

func TestTheCreatorNeverSeesTheCopywritersLists(t *testing.T) {
	mock := designerMock()
	withCopy, err := mergeCopy(mock, copyPass{Screens: []copyScreen{goodCopy("today"), goodCopy("settings")}})
	if err != nil {
		t.Fatal(err)
	}
	if p := mockPrompt(&withCopy, nil, false); strings.Contains(p, "Heading0") || strings.Contains(p, `"copy"`) {
		t.Fatalf("the Context creator was shown the lists:\n%s", p)
	}
}
