package rolecontext

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/schema"
	"github.com/cone-labs/turbo-12f/internal/spec"
)

const (
	designerPromptFile     = "prompts/designer.md"
	DesignerToolName       = "design_pass"
	DesignerSkillRole      = "designer"
	DesignerOffEnv         = "T12_DESIGNER"
	DefaultDesignerTimeout = 90 * time.Second

	designerModelTurns = 4
	maxDesignBrief     = 900
	maxSaidForDesigner = 8
	designHeading      = "## Design direction"
)

var designSystems = []string{"turbo-12f", "client-brand", "geist", "optics", "shadcn-base-ui"}

var designSystemNames = map[string]string{
	"turbo-12f":      "the turbo-12f design system",
	"client-brand":   "the client's own brand",
	"geist":          "Vercel Geist",
	"optics":         "Optics (Base UI)",
	"shadcn-base-ui": "shadcn/ui, Base UI flavour",
}

var designLayoutTemplates = []string{TemplateDashboard, TemplateMobileApp}

var (
	hexAnywhere   = regexp.MustCompile(`#(?:[0-9a-fA-F]{3}){1,2}\b`)
	headingPrefix = regexp.MustCompile(`^#{1,6}\s+`)
)

type designScreen struct {
	ID      string  `json:"id"`
	Layout  string  `json:"layout,omitempty"`
	Eyebrow *string `json:"eyebrow,omitempty"`
}

type designPass struct {
	System  string         `json:"system"`
	Second  string         `json:"second,omitempty"`
	Brief   string         `json:"brief"`
	Mood    string         `json:"mood,omitempty"`
	Font    string         `json:"font,omitempty"`
	Theme   *MockTheme     `json:"theme,omitempty"`
	Screens []designScreen `json:"screens,omitempty"`
}

type designTurn struct {
	Pins        []MockComment
	Earlier     []MockComment
	PersonAsked bool
	Images      bool
	Said        []string
	Locked      designLocks
	Spent       float64
}

type designLocks struct {
	Theme   bool `json:"theme,omitempty"`
	Mood    bool `json:"mood,omitempty"`
	Font    bool `json:"font,omitempty"`
	Screens bool `json:"screens,omitempty"`
}

func (l designLocks) names() []string {
	var out []string
	for name, on := range map[string]bool{"theme": l.Theme, "mood": l.Mood, "font": l.Font, "screens": l.Screens} {
		if on {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

func locksFor(mh spec.MustHaves, dt designTurn) designLocks {
	l := dt.Locked
	if dt.PersonAsked || len(dt.Pins) > 0 {
		l = designLocks{Theme: true, Mood: true, Font: true, Screens: true}
	}
	if dt.Images {
		l.Theme, l.Mood, l.Font = true, true, true
	}
	named := hexAnywhere.MatchString(mh.Look.Text + " " + mh.Look.Quote)
	for _, s := range dt.Said {
		named = named || hexAnywhere.MatchString(s)
	}
	for _, c := range slices.Concat(dt.Pins, dt.Earlier) {
		named = named || hexAnywhere.MatchString(c.Note)
	}
	l.Theme = l.Theme || named
	return l
}

func (o Options) designerOn() bool {
	if !o.Designer {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(os.Getenv(DesignerOffEnv))) {
	case "off", "0", "false":
		return false
	}
	return true
}

func (o Options) designerTimeout() time.Duration {
	if o.DesignerTimeout > 0 {
		return o.DesignerTimeout
	}
	return DefaultDesignerTimeout
}

func designerSession() sessionKind {
	screen := schema.Object(map[string]any{
		"id":      schema.Described(schema.Pattern(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`), "a screen id from the mock"),
		"layout":  schema.Described(schema.Enum(MockLayouts...), "dashboard and mobile-app templates only"),
		"eyebrow": schema.Described(schema.String(), "only an empty string, which removes decorative words above the headline; never new words"),
	}, "id")
	return sessionKind{prompt: designerPromptFile, skills: DesignerSkillRole, tool: DesignerToolName,
		description: "Hand back the design pass: the design system chosen, a design brief for the builders and, only where the mock needs it, a new mood, font, theme or per-screen layout, or an eyebrow removed. Call it exactly once.",
		args: schema.Object(map[string]any{
			"system":  schema.Described(schema.Enum(designSystems...), "the design system the look is taken from"),
			"second":  schema.Described(schema.Enum(designSystems...), "a second source, only when it fixes one clear gap"),
			"brief":   schema.Described(schema.Text(), fmt.Sprintf("the design direction for the builders, at most %d characters", maxDesignBrief)),
			"mood":    schema.Described(schema.Enum(MockMoods...), "only when the Context creator's mood does not fit"),
			"font":    schema.Described(schema.Enum(MockFonts...), "only when the Context creator's font does not fit"),
			"theme":   schema.Described(mockThemeSchema, "all seven colours, only when the palette needs fixing"),
			"screens": schema.Array(screen, maxMockScreens),
		}, "system", "brief")}
}

func mergeDesign(mock MockUISpec, p designPass, locks designLocks, words string) (MockUISpec, error) {
	if p.Second == p.System {
		return mock, fmt.Errorf("second: %q is already the system; leave second out or name another source", p.Second)
	}
	brief := strings.TrimSpace(p.Brief)
	if brief == "" || len([]rune(brief)) > maxDesignBrief {
		return mock, fmt.Errorf("brief: write between 1 and %d characters", maxDesignBrief)
	}
	for field, set := range map[string]bool{"theme": p.Theme != nil && locks.Theme, "mood": p.Mood != "" && locks.Mood, "font": p.Font != "" && locks.Font, "screens": len(p.Screens) > 0 && locks.Screens} {
		if set {
			return mock, fmt.Errorf("%s: the person named it or asked for a visual change; leave %s out and keep it as it is", field, field)
		}
	}
	out := mock
	out.Screens = slices.Clone(mock.Screens)
	if p.Mood != "" {
		out.Mood = p.Mood
	}
	if p.Font != "" {
		out.Font = p.Font
	}
	if p.Theme != nil {
		out.Theme = *p.Theme
	}
	seen := map[string]bool{}
	for _, ds := range p.Screens {
		i := slices.IndexFunc(out.Screens, func(s MockScreen) bool { return s.ID == ds.ID })
		switch {
		case i < 0:
			return mock, fmt.Errorf("screens: %q is not a screen of the mock", ds.ID)
		case seen[ds.ID]:
			return mock, fmt.Errorf("screens: %q appears twice", ds.ID)
		case ds.Layout != "" && !slices.Contains(designLayoutTemplates, mock.Template):
			return mock, fmt.Errorf("screens[%s].layout: only the %s templates take a layout; leave it out", ds.ID, strings.Join(designLayoutTemplates, " and "))
		case ds.Eyebrow != nil && *ds.Eyebrow != "":
			return mock, fmt.Errorf("screens[%s].eyebrow: the words are the Context creator's; send an empty string to remove them, or leave eyebrow out", ds.ID)
		case ds.Eyebrow != nil && said(words, out.Screens[i].Eyebrow):
			return mock, fmt.Errorf("screens[%s].eyebrow: the person said these words; keep them", ds.ID)
		}
		seen[ds.ID] = true
		if ds.Layout != "" {
			out.Screens[i].Layout = ds.Layout
		}
		if ds.Eyebrow != nil {
			out.Screens[i].Eyebrow = *ds.Eyebrow
		}
	}
	if p.Theme != nil {
		t := out.Theme
		if c := Contrast(t.Muted, t.Background); c < 4.5 {
			return mock, fmt.Errorf("theme: quiet text on the background has contrast %.1f:1; pick at least 4.5:1", c)
		}
		for role, color := range map[string]string{"primary": t.Primary, "accent": t.Accent} {
			if c := Contrast(color, t.Background); c < 3 {
				return mock, fmt.Errorf("theme: the %s color on the background has contrast %.1f:1; pick at least 3:1", role, c)
			}
		}
	}
	if err := checkMockUI(&out); err != nil {
		return mock, err
	}
	return out, nil
}

func designBlock(p designPass, before, after MockUISpec) string {
	source := designSystemNames[p.System]
	if p.Second != "" {
		source += ", with " + designSystemNames[p.Second] + " as the second source"
	}
	var b strings.Builder
	b.WriteString(designHeading + "\n\nSource: " + source + ".\n")
	var changed []string
	if t := after.Theme; t != before.Theme {
		changed = append(changed, fmt.Sprintf("Colour: background %s, surface %s, text %s, muted %s, primary %s, secondary %s, accent %s.",
			t.Background, t.Surface, t.Text, t.Muted, t.Primary, t.Secondary, t.Accent))
	}
	if after.Mood != before.Mood {
		changed = append(changed, "Mood: "+after.Mood+".")
	}
	if after.Font != before.Font {
		changed = append(changed, "Font style: "+after.Font+".")
	}
	for i, s := range after.Screens {
		if i < len(before.Screens) && s.Layout != before.Screens[i].Layout {
			changed = append(changed, fmt.Sprintf("Layout of %s: %s.", s.ID, s.Layout))
		}
	}
	if len(changed) > 0 {
		b.WriteString("These values replace any colour, mood, font style or layout named in the notes above:\n" + strings.Join(changed, "\n") + "\n")
	}
	for line := range strings.SplitSeq(strings.TrimSpace(p.Brief), "\n") {
		if line = strings.TrimSpace(headingPrefix.ReplaceAllString(strings.TrimSpace(line), "")); line != "" {
			b.WriteString(line + "\n")
		}
	}
	return strings.TrimSpace(b.String())
}

func stripDesignBlock(design string) string {
	var kept []string
	skipping := false
	for _, line := range strings.Split(design, "\n") {
		switch {
		case strings.HasPrefix(line, designHeading):
			skipping = true
		case skipping && strings.HasPrefix(line, "## "):
			skipping = false
			kept = append(kept, line)
		case !skipping:
			kept = append(kept, line)
		}
	}
	return strings.TrimSpace(strings.Join(kept, "\n"))
}

func withDesignBlock(design, block string) string {
	if base := stripDesignBlock(design); base != "" {
		return base + "\n\n" + block
	}
	return block
}

func mockHash(m *MockUISpec) string {
	sum := sha256.Sum256([]byte(mustJSON(m)))
	return hex.EncodeToString(sum[:])
}

func commentLines(cs []MockComment) string {
	var b strings.Builder
	for _, p := range cs {
		fmt.Fprintf(&b, "- Pin %d on screen %q: %s\n", p.N, p.Screen, p.Note)
	}
	return b.String()
}

func designerPrompt(c spec.Change, mh spec.MustHaves, projectType string, mock MockUISpec, dt designTurn, locks designLocks) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<project>\n%s (%s): %s\n</project>\n\n", c.Project, projectType, c.Why)
	fmt.Fprintf(&b, "<look>\n%s\nThe person said: %q\n</look>\n\n", strings.TrimSpace(mh.Look.Text), mh.Look.Quote)
	fmt.Fprintf(&b, "<pages>\n%s\n</pages>\n\n", strings.TrimSpace(mh.Pages.Text))
	if said := dt.Said[max(0, len(dt.Said)-maxSaidForDesigner):]; len(said) > 0 {
		b.WriteString("<person_said>\n")
		for _, s := range said {
			fmt.Fprintf(&b, "- %s\n", clip(s, 300))
		}
		b.WriteString("</person_said>\n\n")
	}
	if len(dt.Earlier) > 0 {
		fmt.Fprintf(&b, "<earlier_pins>\n%s</earlier_pins>\n\n", commentLines(dt.Earlier))
	}
	if len(dt.Pins) > 0 {
		fmt.Fprintf(&b, "<pins>\n%s</pins>\n\n", commentLines(dt.Pins))
	}
	fmt.Fprintf(&b, "<mock_ui>\n%s\n</mock_ui>\n\n", mustJSON(mock))
	if notes := stripDesignBlock(c.Design); notes != "" {
		fmt.Fprintf(&b, "<design_notes>\n%s\n</design_notes>\n\n", notes)
	}
	if names := locks.names(); len(names) > 0 {
		fmt.Fprintf(&b, "<locked>\nLeave out: %s. The person named them or asked for a visual change.\n</locked>\n\n", strings.Join(names, ", "))
	}
	fmt.Fprintf(&b, "Call the `%s` tool once.", DesignerToolName)
	return b.String()
}

type designed struct {
	Mock  MockUISpec
	Block string
}

func runDesigner(home record.Home, req string, st *state, o Options, c spec.Change, mh spec.MustHaves, mock MockUISpec, dt designTurn, locks designLocks) (designed, error) {
	d := o
	d.Timeout = o.designerTimeout()
	d.ModelTurns = min(o.modelTurns(), designerModelTurns)
	if o.MaxCost != nil {
		left := *o.MaxCost - dt.Spent
		if left <= 0 {
			return designed{}, errors.New("the turn has used its cost cap")
		}
		d.MaxCost = &left
	}
	id, err := nextSessionID(home, req, fmt.Sprintf("%03d-designer", st.Turns))
	if err != nil {
		return designed{}, err
	}
	words := strings.Join(dt.Said, "\n")
	var out MockUISpec
	pass, _, err := runChecked(d, logAt{home, req, fmt.Sprintf("designer-%d", st.Turns)}, designerSession(), id+"/designer",
		designerPrompt(c, mh, st.ProjectType, mock, dt, locks),
		func(p designPass) error {
			merged, err := mergeDesign(mock, p, locks, words)
			out = merged
			return err
		})
	if err != nil {
		return designed{}, err
	}
	return designed{Mock: out, Block: designBlock(pass, mock, out)}, nil
}

func applyDesigner(home record.Home, req string, st *state, o Options, m *merged, dt designTurn) {
	dt.Locked = st.DesignLocks
	locks := locksFor(m.MustHaves, dt)
	st.DesignLocks = locks
	current := m.MockUI
	if current == nil {
		current = st.MockUI
	}
	if current == nil {
		return
	}
	hash := mockHash(current)
	if m.MockUI == nil || st.MockUI != nil && mockHash(st.MockUI) == hash {
		if st.DesignBlock != "" && st.DesignFor == hash {
			m.Change.Design = withDesignBlock(m.Change.Design, st.DesignBlock)
		} else {
			m.Change.Design = stripDesignBlock(m.Change.Design)
		}
		return
	}
	st.DesignFor, st.DesignBlock = "", ""
	m.Change.Design = stripDesignBlock(m.Change.Design)
	if !o.designerOn() {
		return
	}
	uiProgress("context: designing the look (turn %d)...", st.Turns)
	res, err := runDesigner(home, req, st, o, m.Change, m.MustHaves, *m.MockUI, dt, locks)
	if err != nil {
		slog.Warn("context: the designer pass failed; keeping the Context creator's mock", "request", req, "error", err)
		addCopy(home, req, st, o, m, dt.Spent)
		return
	}
	m.MockUI = &res.Mock
	m.Change.Design = withDesignBlock(m.Change.Design, res.Block)
	addCopy(home, req, st, o, m, dt.Spent)
	st.DesignFor, st.DesignBlock = mockHash(m.MockUI), res.Block
}

func earlierMockComments(events []record.Event) []MockComment {
	all := FoldMockComments(events)
	pending := PendingMockComments(all)
	return slices.DeleteFunc(slices.Clone(all), func(c MockComment) bool {
		return !c.Submitted || slices.ContainsFunc(pending, func(p MockComment) bool { return p.ID == c.ID })
	})
}

var visualBriefLabels = []string{"direction", "palette", "typography", "composition", "screens"}

var (
	briefLabelRe = regexp.MustCompile(`(?i)^\s*(?:[-*]\s+)?(?:\*\*)?(direction|palette|typography|composition|screens)(?:\*\*)?\s*:(?:\*\*)?\s*(.*)$`)
	colourWordRe = regexp.MustCompile(`(?i)\b(black|white|ivory|cream|beige|sand|grey|gray|slate|charcoal|ink|red|crimson|scarlet|burgundy|maroon|rose|pink|coral|orange|amber|gold|yellow|mustard|green|forest|emerald|olive|sage|mint|teal|cyan|blue|navy|indigo|violet|purple|plum|lavender|brown|caramel|copper|bronze|silver|snow|midnight)\b`)
	genericWords = map[string]bool{"modern": true, "clean": true, "simple": true, "minimal": true, "minimalist": true, "professional": true, "sleek": true, "nice": true, "beautiful": true, "elegant": true, "responsive": true, "user-friendly": true, "friendly": true, "good": true, "great": true, "attractive": true, "polished": true, "intuitive": true,
		"a": true, "an": true, "the": true, "and": true, "or": true, "with": true, "for": true, "of": true, "look": true, "looking": true, "feel": true, "design": true, "style": true, "app": true, "website": true, "site": true, "page": true, "ui": true, "layout": true, "theme": true, "is": true, "to": true, "very": true, "that": true}
)

const visualBriefForm = "write the design text as these lines, each starting with its label:\n" +
	"Direction: the look in a sentence a builder can act on (what it is and the mood, from the person's own words where they gave them)\n" +
	"Palette: the colours as hex values with their roles (background, surface, text, accent)\n" +
	"Typography: the font families and the sizes of body and headings\n" +
	"Composition: the shared frame (header, navigation, footer), the grid or column widths, spacing and shape (radius, hairlines or cards)\n" +
	"Screens: then one line per screen, `<screen-id>: layout, what sits at the top and the words it shows`"

func (st *state) visualBriefGap(mock *MockUISpec, design string) string {
	if mock == nil && st.Project != nil {
		return ""
	}
	return visualBriefGap(st.ProjectType, mock, design)
}

func isUIProject(projectType string, mock *MockUISpec) bool {
	return mock != nil || projectType != "" && projectType != "freeform"
}

func briefSections(design string) (sections map[string]string, lines []string) {
	sections = map[string]string{}
	current := ""
	for _, line := range strings.Split(design, "\n") {
		lines = append(lines, line)
		switch m := briefLabelRe.FindStringSubmatch(line); {
		case m != nil:
			current = strings.ToLower(m[1])
			sections[current] += m[2] + "\n"
		case strings.HasPrefix(strings.TrimSpace(line), "#"):
			current = ""
		case current != "":
			sections[current] += line + "\n"
		}
	}
	return sections, lines
}

func contentWords(s string) int {
	n := 0
	for _, w := range strings.Fields(strings.ToLower(s)) {
		if w = strings.Trim(w, ".,;:!?()\"'`*-"); w != "" && !genericWords[w] {
			n++
		}
	}
	return n
}

func screenGuided(lines []string, id string) bool {
	re := regexp.MustCompile("(?i)^\\s*(?:[-*]\\s+)?(?:\\*\\*)?`?" + regexp.QuoteMeta(id) + "`?(?:\\*\\*)?\\s*:\\s*(.*)$")
	for _, line := range lines {
		if m := re.FindStringSubmatch(line); m != nil && contentWords(m[1]) >= 3 {
			return true
		}
	}
	return false
}

func visualBriefGaps(design string, mock *MockUISpec) []string {
	sections, lines := briefSections(design)
	var gaps []string
	if s, ok := sections["direction"]; !ok || contentWords(s) < 3 {
		gaps = append(gaps, "direction: a Direction line naming the look in at least three specific words, not only \"modern\" or \"clean\"")
	}
	if s := sections["palette"]; !hexAnywhere.MatchString(s) && len(uniqueColourWords(s)) < 2 {
		gaps = append(gaps, "palette: a Palette line with colours as hex values (for example #0c0c0c) or at least two named colours, with their roles")
	}
	if s, ok := sections["typography"]; !ok || contentWords(s) < 2 {
		gaps = append(gaps, "typography: a Typography line with the font families and the body and heading sizes")
	}
	if s, ok := sections["composition"]; !ok || contentWords(s) < 3 {
		gaps = append(gaps, "composition: a Composition line with the shared frame, the grid or widths, spacing and shape")
	}
	if mock != nil && len(mock.Screens) > 0 {
		var missing []string
		for _, s := range mock.Screens {
			if !screenGuided(lines, s.ID) {
				missing = append(missing, s.ID)
			}
		}
		if len(missing) > 0 {
			gaps = append(gaps, "screens: a line `<screen-id>: layout, what sits at the top, the words it shows` for each of: "+strings.Join(missing, ", "))
		}
	} else if s, ok := sections["screens"]; !ok || contentWords(s) < 3 {
		gaps = append(gaps, "screens: a Screens line, then one line per screen with its layout, what sits at the top and the words it shows")
	}
	return gaps
}

func uniqueColourWords(s string) []string {
	var out []string
	for _, w := range colourWordRe.FindAllString(s, -1) {
		if w = strings.ToLower(w); !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	return out
}

func visualBriefGap(projectType string, mock *MockUISpec, design string) string {
	if !isUIProject(projectType, mock) {
		return ""
	}
	gaps := visualBriefGaps(design, mock)
	if len(gaps) == 0 {
		return ""
	}
	return "a UI project needs a concrete visual brief in change.design before it can start, and these fields are missing or too generic:\n- " + strings.Join(gaps, "\n- ") + "\nKeep every look the person named; " + visualBriefForm
}
