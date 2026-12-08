package rolecontext

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/schema"
	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

const (
	DesignerPromptFile     = "prompts/designer.md"
	DesignerToolName       = "design_pass"
	DesignerSkillRole      = "designer"
	DesignerOffEnv         = "T12_DESIGNER"
	DefaultDesignerTimeout = 90 * time.Second

	designerModelTurns = 4
	maxDesignBrief     = 900
	designHeading      = "## Design direction"
)

var DesignSystems = []string{"turbo-12f", "client-brand", "geist", "optics", "shadcn-base-ui"}

var designSystemNames = map[string]string{
	"turbo-12f":      "the turbo-12f design system",
	"client-brand":   "the client's own brand",
	"geist":          "Vercel Geist",
	"optics":         "Optics (Base UI)",
	"shadcn-base-ui": "shadcn/ui, Base UI flavour",
}

var designLayoutTemplates = []string{TemplateDashboard, TemplateMobileApp}

var hexAnywhere = regexp.MustCompile(`#[0-9a-fA-F]{6}\b`)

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
	PersonAsked bool
}

type designLocks struct{ Theme, Mood, Font, Screens bool }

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
	all := dt.PersonAsked || len(dt.Pins) > 0
	return designLocks{
		Theme:   all || hexAnywhere.MatchString(mh.Look.Text+" "+mh.Look.Quote),
		Mood:    all,
		Font:    all,
		Screens: all,
	}
}

func (o Options) designerOn() bool {
	return o.Designer && os.Getenv(DesignerOffEnv) != "off"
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
		"eyebrow": schema.Described(schema.String(), "a few words above the headline; an empty string removes it"),
	}, "id")
	return sessionKind{prompt: DesignerPromptFile, skills: DesignerSkillRole, tool: DesignerToolName,
		description: "Hand back the design pass: the design system chosen, a design brief for the builders and, only where the mock needs it, a new mood, font, theme or per-screen layout and eyebrow. Call it exactly once.",
		args: schema.Object(map[string]any{
			"system":  schema.Described(schema.Enum(DesignSystems...), "the design system the look is taken from"),
			"second":  schema.Described(schema.Enum(DesignSystems...), "a second source, only when it fixes one clear gap"),
			"brief":   schema.Described(schema.Text(), fmt.Sprintf("the design direction for the builders, at most %d characters", maxDesignBrief)),
			"mood":    schema.Described(schema.Enum(MockMoods...), "only when the Context creator's mood does not fit"),
			"font":    schema.Described(schema.Enum(MockFonts...), "only when the Context creator's font does not fit"),
			"theme":   schema.Described(mockThemeSchema, "all seven colours, only when the palette needs fixing"),
			"screens": schema.Array(screen, maxMockScreens),
		}, "system", "brief")}
}

func mergeDesign(mock MockUISpec, p designPass, locks designLocks) (MockUISpec, error) {
	if p.Second == p.System {
		return mock, fmt.Errorf("second: %q is already the system; leave second out or name another source", p.Second)
	}
	brief := strings.TrimSpace(p.Brief)
	if brief == "" || len([]rune(brief)) > maxDesignBrief {
		return mock, fmt.Errorf("brief: write between 1 and %d characters", maxDesignBrief)
	}
	for field, set := range map[string]bool{"theme": p.Theme != nil && locks.Theme, "mood": p.Mood != "" && locks.Mood, "font": p.Font != "" && locks.Font, "screens": len(p.Screens) > 0 && locks.Screens} {
		if set {
			return mock, fmt.Errorf("%s: the person named it or asked for a visual change this turn; leave %s out and keep it as it is", field, field)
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
		if c := Contrast(t.Primary, t.Background); c < 3 {
			return mock, fmt.Errorf("theme: the accent on the background has contrast %.1f:1; pick at least 3:1", c)
		}
	}
	if err := checkMockUI(&out); err != nil {
		return mock, err
	}
	return out, nil
}

func designBlock(p designPass) string {
	source := designSystemNames[p.System]
	if p.Second != "" {
		source += ", with " + designSystemNames[p.Second] + " as the second source"
	}
	var b strings.Builder
	b.WriteString(designHeading + "\n\nSource: " + source + ".\n")
	for line := range strings.SplitSeq(strings.TrimSpace(p.Brief), "\n") {
		if line = strings.TrimSpace(strings.TrimLeft(line, "# ")); line != "" {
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

func designerPrompt(c spec.Change, mh spec.MustHaves, projectType string, mock MockUISpec, dt designTurn, locks designLocks) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<project>\n%s (%s): %s\n</project>\n\n", c.Project, projectType, c.Why)
	fmt.Fprintf(&b, "<look>\n%s\nThe person said: %q\n</look>\n\n", strings.TrimSpace(mh.Look.Text), mh.Look.Quote)
	fmt.Fprintf(&b, "<pages>\n%s\n</pages>\n\n", strings.TrimSpace(mh.Pages.Text))
	if len(dt.Pins) > 0 {
		b.WriteString("<pins>\n")
		for _, p := range dt.Pins {
			fmt.Fprintf(&b, "- Pin %d on screen %q: %s\n", p.N, p.Screen, p.Note)
		}
		b.WriteString("</pins>\n\n")
	}
	fmt.Fprintf(&b, "<mock_ui>\n%s\n</mock_ui>\n\n", mustJSON(mock))
	if notes := stripDesignBlock(c.Design); notes != "" {
		fmt.Fprintf(&b, "<design_notes>\n%s\n</design_notes>\n\n", notes)
	}
	if names := locks.names(); len(names) > 0 {
		fmt.Fprintf(&b, "<locked>\nLeave out: %s. The person named them or asked for a visual change this turn.\n</locked>\n\n", strings.Join(names, ", "))
	}
	fmt.Fprintf(&b, "Call the `%s` tool once.", DesignerToolName)
	return b.String()
}

type designed struct {
	Mock  MockUISpec
	Block string
}

func runDesigner(home record.Home, req string, st *state, o Options, c spec.Change, mh spec.MustHaves, mock MockUISpec, dt designTurn) (designed, error) {
	locks := locksFor(mh, dt)
	id, err := nextSessionID(home, req, fmt.Sprintf("%03d-designer", st.Turns))
	if err != nil {
		return designed{}, err
	}
	d := o
	d.Timeout = o.designerTimeout()
	d.ModelTurns = min(o.modelTurns(), designerModelTurns)
	var out MockUISpec
	pass, _, err := runChecked(d, logAt{home, req, fmt.Sprintf("designer-%d", st.Turns)}, designerSession(), id+"/designer",
		designerPrompt(c, mh, st.ProjectType, mock, dt, locks),
		func(p designPass) error {
			merged, err := mergeDesign(mock, p, locks)
			out = merged
			return err
		})
	if err != nil {
		return designed{}, err
	}
	return designed{Mock: out, Block: designBlock(pass)}, nil
}

func applyDesigner(home record.Home, req string, st *state, o Options, m *merged, dt designTurn) {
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
		}
		return
	}
	st.DesignFor, st.DesignBlock = "", ""
	if !o.designerOn() {
		return
	}
	uiProgress("context: designing the look (turn %d)...", st.Turns)
	res, err := runDesigner(home, req, st, o, m.Change, m.MustHaves, *m.MockUI, dt)
	if err != nil {
		slog.Warn("context: the designer pass failed; keeping the Context creator's mock", "request", req, "error", err)
		return
	}
	m.MockUI = &res.Mock
	m.Change.Design = withDesignBlock(m.Change.Design, res.Block)
	st.DesignFor, st.DesignBlock = mockHash(&res.Mock), res.Block
}
