package spec

import (
	"encoding/json"
	"strings"

	"github.com/cone-labs/turbo-12f/internal/integrations"
)

type Priority string

const (
	Must   Priority = "must"
	Should Priority = "should"
	Could  Priority = "could"
)

var Priorities = []Priority{Must, Should, Could}

type Source string

const (
	Said          Source = "said"
	Accepted      Source = "accepted"
	DecidedForYou Source = "decided for you"
)

var Sources = []Source{Said, Accepted, DecidedForYou}

type Basis string

const (
	BasisSaid      Basis = "said"
	BasisChose     Basis = "chose"
	BasisDefaulted Basis = "defaulted"
)

var Bases = []Basis{BasisSaid, BasisChose, BasisDefaulted}

type Alternative struct {
	Label    string `json:"label"`
	Tradeoff string `json:"tradeoff"`
}

const QualityCapability = "quality"

type Scenario struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Given    []string `json:"given"`
	When     []string `json:"when"`
	Then     []string `json:"then"`
	ReadOnly bool     `json:"readonly,omitempty"`
	Error    bool     `json:"error,omitempty"`
}

type Outcome struct {
	ID        string `json:"id"`
	Statement string `json:"statement"`
	Persona   string `json:"persona"`
	Task      string `json:"task"`
	Measure   string `json:"measure"`
}

type Requirement struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Text      string     `json:"text"`
	Priority  Priority   `json:"priority"`
	Source    Source     `json:"source"`
	Serves    []string   `json:"serves,omitempty"`
	Decision  string     `json:"decision,omitempty"`
	Turn      int        `json:"turn,omitempty"`
	Keeps     bool       `json:"keeps,omitempty"`
	Scenarios []Scenario `json:"scenarios"`
}

func GuardScenarios(c Change) []string {
	var out []string
	for _, cp := range c.Capabilities {
		for _, r := range cp.Requirements {
			if guards(cp, r) {
				for _, s := range r.Scenarios {
					out = append(out, s.ID)
				}
			}
		}
	}
	return out
}

func guards(cp Capability, r Requirement) bool { return r.Keeps || cp.Name == QualityCapability }

func GuardsOnly(c Change) bool {
	n := 0
	for _, cp := range c.Capabilities {
		for _, r := range cp.Requirements {
			if !guards(cp, r) {
				return false
			}
			n++
		}
	}
	return n > 0
}

type Capability struct {
	Name         string        `json:"name"`
	Story        string        `json:"story"`
	Type         string        `json:"type,omitempty"`
	Severity     string        `json:"severity,omitempty"`
	DependsOn    []string      `json:"depends_on,omitempty"`
	Requirements []Requirement `json:"requirements"`
}

var TaskTypes = []string{"feature", "change", "bug", "security", "devops"}

var Severities = []string{"sev-1", "sev-2", "sev-3"}

func (c Capability) TaskType() string {
	if c.Type == "" {
		return "feature"
	}
	return c.Type
}

type Term struct {
	Term    string `json:"term"`
	Meaning string `json:"meaning"`
	Screen  string `json:"screen,omitempty"`
}

type Decision struct {
	ID         string   `json:"id"`
	Question   string   `json:"question"`
	Options    []string `json:"options,omitempty"`
	Choice     string   `json:"choice"`
	Reason     string   `json:"reason"`
	Source     Source   `json:"source"`
	Changeable bool     `json:"changeable"`
}

type MustHave struct {
	Text         string        `json:"text,omitempty"`
	Quote        string        `json:"quote,omitempty"`
	Basis        Basis         `json:"basis,omitempty"`
	Alternatives []Alternative `json:"alternatives,omitempty"`
}

func (m MustHave) Given() bool { return strings.TrimSpace(m.Text) != "" }

func (m MustHave) Weighed() bool { return m.Basis == BasisSaid || m.Basis == BasisChose }

type MustHaves struct {
	Goal        MustHave `json:"goal"`
	Users       MustHave `json:"users"`
	Pages       MustHave `json:"pages"`
	CoreJourney MustHave `json:"core_journey"`
	Look        MustHave `json:"look"`
	OutOfScope  MustHave `json:"out_of_scope"`
}

var MustHaveKeys = []string{"goal", "users", "pages", "core_journey", "look", "out_of_scope"}

var ProductDefiningKeys = []string{"pages", "core_journey", "look"}

var MustHaveLabels = map[string]string{
	"goal":         "Goal",
	"users":        "Users",
	"pages":        "Pages and what each shows",
	"core_journey": "Core journey",
	"look":         "How it looks",
	"out_of_scope": "What is explicitly out",
}

func (m MustHaves) Get(key string) MustHave {
	switch key {
	case "goal":
		return m.Goal
	case "users":
		return m.Users
	case "core_journey":
		return m.CoreJourney
	case "out_of_scope":
		return m.OutOfScope
	case "pages":
		return m.Pages
	case "look":
		return m.Look
	}
	return MustHave{}
}

func (m *MustHaves) Set(key string, v MustHave) {
	switch key {
	case "goal":
		m.Goal = v
	case "users":
		m.Users = v
	case "core_journey":
		m.CoreJourney = v
	case "out_of_scope":
		m.OutOfScope = v
	case "pages":
		m.Pages = v
	case "look":
		m.Look = v
	}
}

func (m MustHaves) Missing() []string {
	var out []string
	for _, k := range MustHaveKeys {
		if !m.Get(k).Given() {
			out = append(out, k)
		}
	}
	return out
}

type Attachment struct {
	Name     string `json:"name"`
	MIMEType string `json:"mime_type"`
	Path     string `json:"path"`
	SHA256   string `json:"sha256"`
	Bytes    int    `json:"bytes"`
	Turn     int    `json:"turn,omitempty"`
}

func (c *Change) UnmarshalJSON(data []byte) error {
	type plain Change
	legacy := struct {
		*plain
		Product         string `json:"product"`
		ExistingProduct bool   `json:"existing_product"`
	}{plain: (*plain)(c)}
	if err := json.Unmarshal(data, &legacy); err != nil {
		return err
	}
	if c.Project == "" {
		c.Project = legacy.Product
	}
	c.ExistingProject = c.ExistingProject || legacy.ExistingProduct
	return nil
}

type Change struct {
	ID              string                     `json:"id"`
	Title           string                     `json:"title"`
	Project         string                     `json:"project,omitempty"`
	Repository      string                     `json:"repository,omitempty"`
	ExistingProject bool                       `json:"existing_project,omitempty"`
	BuildsOn        []string                   `json:"builds_on,omitempty"`
	Request         string                     `json:"request,omitempty"`
	Why             string                     `json:"why"`
	MustHaves       MustHaves                  `json:"must_haves"`
	Capabilities    []Capability               `json:"capabilities"`
	Glossary        []Term                     `json:"glossary"`
	Decisions       []Decision                 `json:"decisions,omitempty"`
	Outcomes        []Outcome                  `json:"outcomes,omitempty"`
	Screens         []ScreenBrief              `json:"screens,omitempty"`
	GameRules       *GameRules                 `json:"game_rules,omitempty"`
	Design          string                     `json:"design,omitempty"`
	Attachments     []Attachment               `json:"attachments,omitempty"`
	Integrations    []integrations.Integration `json:"integrations,omitempty"`
}

type Problem struct {
	Rule    string
	Where   string
	Message string
	Word    string
}

func (p Problem) String() string {
	if p.Where == "" {
		return p.Rule + ": " + p.Message
	}
	return p.Rule + " (" + p.Where + "): " + p.Message
}

func (c *Change) Capability(name string) *Capability {
	for i := range c.Capabilities {
		if c.Capabilities[i].Name == name {
			return &c.Capabilities[i]
		}
	}
	return nil
}

func (c Change) Requirements() []Located {
	var out []Located
	for _, cp := range c.Capabilities {
		for _, r := range cp.Requirements {
			out = append(out, Located{Capability: cp.Name, Requirement: r})
		}
	}
	return out
}

type Located struct {
	Capability  string
	Requirement Requirement
}

func StepScreens(step string, screens []Term) []Term {
	low := strings.ToLower(oneLine(step))
	var hits []Term
	for _, t := range screens {
		if strings.Contains(low, strings.ToLower(oneLine(t.Term))) {
			hits = append(hits, t)
		}
	}
	return hits
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
