package rolecontext

import (
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/schema"
	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

// The Copywriter fills a mock's template pages. A page taken from a real website has dozens of text boxes (card titles,
// paragraphs, table headers, figures, a row of partner names); the screen's own words fill a handful. So after the
// Designer, the Copywriter writes lists of words for each screen, and the renderer picks from them by role and length.

const (
	CopywriterPromptFile = "prompts/copywriter.md"
	CopywriterToolName   = "copy_pass"
	copywriterModelTurns = 3
	maxCopyPool          = 30
)

type copyRule struct {
	name               string
	min                int
	minWords, maxWords int
	maxChars           int
	get                func(*MockCopy) *[]string
}

var copyRules = []copyRule{
	{"headings", 8, 1, 9, 64, func(c *MockCopy) *[]string { return &c.Headings }},
	{"lines", 8, 7, 42, 240, func(c *MockCopy) *[]string { return &c.Lines }},
	{"labels", 12, 1, 4, 30, func(c *MockCopy) *[]string { return &c.Labels }},
	{"actions", 5, 1, 4, 24, func(c *MockCopy) *[]string { return &c.Actions }},
	{"names", 8, 1, 2, 18, func(c *MockCopy) *[]string { return &c.Names }},
	{"values", 12, 1, 3, 18, func(c *MockCopy) *[]string { return &c.Values }},
}

var (
	copyLink   = regexp.MustCompile(`(?i)https?://|www\.|@|<|>|#[0-9a-f]{3,8}\b`)
	copyFiller = regexp.MustCompile(`(?i)lorem|ipsum|placeholder|your (text|title|company) here`)
)

type copyScreen struct {
	Screen string `json:"screen"`
	MockCopy
}

type copyPass struct {
	Screens []copyScreen `json:"screens"`
}

func copywriterSession() sessionKind {
	list := func(what string) schema.S {
		return schema.Described(schema.Array(schema.Text(), maxCopyPool), what)
	}
	screen := schema.Object(map[string]any{
		"screen":   schema.Described(schema.Pattern(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`), "a screen id from the mock"),
		"headings": list("section and card titles, 1 to 9 words, no full stop"),
		"lines":    list("paragraphs and card text, 7 to 42 words"),
		"labels":   list("short link, tag, table header, menu and caption text, 1 to 4 words"),
		"actions":  list("button labels, 1 to 4 words"),
		"names":    list("single invented names for a row of partners or customers, 1 or 2 words; never real companies"),
		"values":   list("figures, prices, dates, times, percentages and counts as they would show in a table or card"),
	}, "screen", "headings", "lines", "labels", "actions", "names", "values")
	return sessionKind{prompt: CopywriterPromptFile, tool: CopywriterToolName,
		description: "Hand back the words for each screen of the mock: lists the page's text boxes are filled from. Call it exactly once.",
		args:        schema.Object(map[string]any{"screens": schema.Array(screen, maxMockScreens)}, "screens")}
}

func cleanPool(rule copyRule, in []string) ([]string, error) {
	var out, tells []string
	seen := map[string]bool{}
	for _, raw := range in {
		s := strings.Join(strings.Fields(raw), " ")
		if s == "" || seen[strings.ToLower(s)] {
			continue
		}
		words := len(strings.Fields(s))
		switch {
		case copyLink.MatchString(s):
			return nil, fmt.Errorf("%s: %q holds a link, an address, markup or a colour; write words only", rule.name, s)
		case copyFiller.MatchString(s):
			return nil, fmt.Errorf("%s: %q is filler; write the words a real page would have", rule.name, s)
		case utf8.RuneCountInString(s) > rule.maxChars || words > rule.maxWords:
			return nil, fmt.Errorf("%s: %q is too long; at most %d words and %d characters", rule.name, s, rule.maxWords, rule.maxChars)
		case words < rule.minWords:
			return nil, fmt.Errorf("%s: %q is too short; at least %d words", rule.name, s, rule.minWords)
		}
		seen[strings.ToLower(s)] = true
		// an entry that reads as model-written costs the mock nothing but itself: the pool keeps the rest
		if why := copyTellOf(s); why != "" {
			if len(tells) < 4 {
				tells = append(tells, fmt.Sprintf("%q (%s)", s, why))
			}
			continue
		}
		out = append(out, s)
	}
	if len(out) < rule.min && len(tells) > 0 {
		return nil, fmt.Errorf("%s: %d usable entries, because these read as written by a model: %s; write at least %d without such habits", rule.name, len(out), strings.Join(tells, "; "), rule.min)
	}
	if len(out) < rule.min {
		return nil, fmt.Errorf("%s: %d usable entries; write at least %d, all different", rule.name, len(out), rule.min)
	}
	return out, nil
}

// mergeCopy puts the pass's lists on a copy of the mock. Every screen needs its lists; none may be added or repeated.
func mergeCopy(mock MockUISpec, p copyPass) (MockUISpec, error) {
	out := mock
	out.Screens = slices.Clone(mock.Screens)
	seen := map[string]bool{}
	for _, cs := range p.Screens {
		i := slices.IndexFunc(out.Screens, func(s MockScreen) bool { return s.ID == cs.Screen })
		switch {
		case i < 0:
			return mock, fmt.Errorf("screens: %q is not a screen of the mock", cs.Screen)
		case seen[cs.Screen]:
			return mock, fmt.Errorf("screens: %q appears twice", cs.Screen)
		}
		seen[cs.Screen] = true
		var c MockCopy
		for _, rule := range copyRules {
			pool, err := cleanPool(rule, *rule.get(&cs.MockCopy))
			if err != nil {
				return mock, fmt.Errorf("screens[%s].%w", cs.Screen, err)
			}
			*rule.get(&c) = pool
		}
		out.Screens[i].Copy = &c
	}
	for _, s := range mock.Screens {
		if !seen[s.ID] {
			return mock, fmt.Errorf("screens: %q has no words; write the lists for every screen", s.ID)
		}
	}
	return out, nil
}

func withoutCopy(m *MockUISpec) *MockUISpec {
	if m == nil {
		return nil
	}
	out := *m
	out.Screens = slices.Clone(m.Screens)
	for i := range out.Screens {
		out.Screens[i].Copy = nil
	}
	return &out
}

func copywriterPrompt(c spec.Change, mh spec.MustHaves, projectType string, mock MockUISpec) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<project>\n%s (%s): %s\n</project>\n\n", c.Project, projectType, c.Why)
	fmt.Fprintf(&b, "<look>\n%s\nThe person said: %q\n</look>\n\n", strings.TrimSpace(mh.Look.Text), mh.Look.Quote)
	fmt.Fprintf(&b, "<pages>\n%s\n</pages>\n\n", strings.TrimSpace(mh.Pages.Text))
	fmt.Fprintf(&b, "<mock_ui>\n%s\n</mock_ui>\n\n", mustJSON(withoutCopy(&mock)))
	fmt.Fprintf(&b, "Call the `%s` tool once.", CopywriterToolName)
	return b.String()
}

func runCopywriter(home record.Home, req string, st *state, o Options, c spec.Change, mh spec.MustHaves, mock MockUISpec, spent float64) (MockUISpec, error) {
	d := o
	d.Timeout = o.designerTimeout()
	d.ModelTurns = min(o.modelTurns(), copywriterModelTurns)
	if o.MaxCost != nil {
		left := *o.MaxCost - spent
		if left <= 0 {
			return mock, errors.New("the turn has used its cost cap")
		}
		d.MaxCost = &left
	}
	id, err := nextSessionID(home, req, fmt.Sprintf("%03d-copywriter", st.Turns))
	if err != nil {
		return mock, err
	}
	var out MockUISpec
	_, _, err = runChecked(d, logAt{home, req, fmt.Sprintf("copywriter-%d", st.Turns)}, copywriterSession(), id+"/copywriter",
		copywriterPrompt(c, mh, st.ProjectType, mock),
		func(p copyPass) error {
			merged, err := mergeCopy(mock, p)
			out = merged
			return err
		})
	if err != nil {
		return mock, err
	}
	return out, nil
}

// addCopy writes the lists for the mock a turn drew. A failed pass keeps the mock without them: the renderer then fills a
// page from the screen's own words.
func addCopy(home record.Home, req string, st *state, o Options, m *merged, spent float64) {
	if m.MockUI == nil || !o.designerOn() {
		return
	}
	started := time.Now()
	uiProgress("context: writing the page copy (turn %d)...", st.Turns)
	res, err := runCopywriter(home, req, st, o, m.Change, m.MustHaves, *m.MockUI, spent)
	if err != nil {
		slog.Warn("context: the copywriter pass failed; the mock keeps the screens' own words", "request", req, "error", err, "after", time.Since(started).Round(time.Second))
		return
	}
	m.MockUI = &res
}
