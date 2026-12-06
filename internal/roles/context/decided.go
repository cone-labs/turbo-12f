package rolecontext

import (
	"cmp"
	"crypto/sha256"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/schema"
	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

// ContextDecisionKind is the record.Decision kind of a choice the Context creator
// made itself, because the person's mode does not ask about it, and announced.
const ContextDecisionKind = "context-decision"

// EvModeRequested records a mode switch sent while the factory could not take the turn
// (a queued chat message); the next turn applies it.
const EvModeRequested = "context-mode-requested"

const maxDecided = 16

var decidedAreas = []string{"product", "ui", "technical", "business", "quality", "data", "risk"}

var decidedSchema = schema.Object(map[string]any{
	"area":     schema.Enum(decidedAreas...),
	"concern":  schema.Described(schema.Text(), "what had to be decided, as a short question; re-send an earlier concern in the same words to change it"),
	"decision": schema.Described(schema.Text(), "what you decided"),
	"why":      schema.Described(schema.Text(), "why, in one plain sentence fitted to this project"),
	"options":  schema.Described(schema.Array(schema.Text(), 6), "the other answers the person can switch to; your decision is added first"),
}, "area", "concern", "decision", "why")

type askedDecision struct {
	Area     string   `json:"area"`
	Concern  string   `json:"concern"`
	Decision string   `json:"decision"`
	Why      string   `json:"why"`
	Options  []string `json:"options"`
}

type contextDecision struct {
	ID       string   `json:"id"`
	Area     string   `json:"area"`
	Concern  string   `json:"concern"`
	Decision string   `json:"decision"`
	Why      string   `json:"why"`
	Options  []string `json:"options,omitempty"`
}

func (d contextDecision) same(o contextDecision) bool {
	return d.Area == o.Area && d.Concern == o.Concern && d.Decision == o.Decision && d.Why == o.Why && slices.Equal(d.Options, o.Options)
}

func (d contextDecision) spec() spec.Decision {
	return spec.Decision{ID: d.ID, Question: d.Concern, Options: d.Options, Choice: d.Decision, Reason: d.Why, Source: spec.DecidedForYou, Changeable: true}
}

func (d contextDecision) record(req string) record.Decision {
	return record.Decision{
		ID: d.ID, Request: req, Kind: ContextDecisionKind, Question: d.Concern, Options: d.Options, Choice: d.Decision,
		Reason: d.Why, By: factoryBy, DecidedForYou: true, Changeable: true,
	}
}

var (
	concernEndRe = regexp.MustCompile(`[\s.?!:;,]+$`)
	slugCutRe    = regexp.MustCompile(`[^a-z0-9]+`)
)

func concernKey(concern string) string {
	return concernEndRe.ReplaceAllString(normalize(concern), "")
}

// contextDecisionID is stable per concern: the same concern, whatever its case,
// spacing or end punctuation, keeps its id across turns.
func contextDecisionID(concern string) string {
	key := concernKey(concern)
	slug := strings.Trim(slugCutRe.ReplaceAllString(key, "-"), "-")
	if len(slug) > 32 {
		slug = strings.TrimRight(slug[:32], "-")
	}
	sum := sha256.Sum256([]byte(key))
	if slug == "" {
		return fmt.Sprintf("cd-%x", sum[:4])
	}
	return fmt.Sprintf("cd-%s-%x", slug, sum[:3])
}

// mergeDecided checks this turn's decided list and folds it into the earlier ones:
// a re-sent concern replaces its earlier entry in place, a new one is appended.
func mergeDecided(cat loadedCatalogue, earlier []contextDecision, asked []askedDecision) ([]contextDecision, error) {
	catalogueQuestions := map[string]string{}
	for _, d := range cat.Defaults {
		catalogueQuestions[concernKey(d.Question)] = d.ID
	}
	out := slices.Clone(earlier)
	at := make(map[string]int, len(out))
	for i, d := range out {
		at[d.ID] = i
	}
	seen := map[string]bool{}
	for _, a := range asked {
		d := contextDecision{
			Area: a.Area, Concern: strings.TrimSpace(a.Concern), Decision: strings.TrimSpace(a.Decision), Why: strings.TrimSpace(a.Why),
		}
		if d.Concern == "" || d.Decision == "" || d.Why == "" {
			return nil, fmt.Errorf("decided: every entry needs a concern, a decision and a why")
		}
		if id, ok := catalogueQuestions[concernKey(d.Concern)]; ok {
			return nil, fmt.Errorf("decided: %q is the catalogue entry %q; put its id in defaults_used instead", d.Concern, id)
		}
		d.ID = contextDecisionID(d.Concern)
		if seen[d.ID] {
			return nil, fmt.Errorf("decided: the concern %q appears twice; send each concern once", d.Concern)
		}
		seen[d.ID] = true
		d.Options = []string{d.Decision}
		for _, o := range a.Options {
			if o = strings.TrimSpace(o); o != "" && !slices.ContainsFunc(d.Options, func(have string) bool { return normalize(have) == normalize(o) }) {
				d.Options = append(d.Options, o)
			}
		}
		if len(d.Options) == 1 {
			d.Options = nil
		}
		if i, ok := at[d.ID]; ok {
			out[i] = d
			continue
		}
		at[d.ID] = len(out)
		out = append(out, d)
	}
	return out, nil
}

func (st *state) mode() Mode { return cmp.Or(st.Mode, ModeDaily) }

// Topics are what each non-daily mode asks beyond the must-haves; a question names its topic.
var modeTopics = map[Mode][]string{
	ModeTechnical: {"architecture", "stack", "performance", "scale", "deploy", "testing", "maintainability", "security", "observability", "data"},
	ModeBusiness:  {"kpi", "stakeholders", "measurement", "risk", "process", "rollout", "compliance"},
}

// minModeTopics is how many distinct topics the first round of a technical or business conversation asks.
const minModeTopics = 3

func allTopics() []string {
	return slices.Concat(modeTopics[ModeTechnical], modeTopics[ModeBusiness])
}

func maxQuestionsIn(m Mode) int {
	if m == ModeDaily {
		return maxDailyQuestions
	}
	return maxQuestions
}

// modeNotAsked names what a mode leaves to the Context creator to decide and announce.
var modeNotAsked = map[Mode]string{
	ModeTechnical: "the product and business defaults the person is not asked: empty, loading and error screens, list order and paging, wording on buttons and messages, limits, and what success looks like",
	ModeBusiness:  "the technical choices the person is not asked: where data is kept and for how long, sign-in, speed and page-size targets, hosting, backups and testing",
}

// checkModeRound enforces the first round of a technical or business conversation:
// at least minModeTopics distinct topics of the mode when it asks anything, and at least one decided entry.
func checkModeRound(st *state, qs []Question, decided int, handBack string) error {
	m := st.mode()
	if m == ModeDaily || st.ModeAsked {
		return nil
	}
	topics := modeTopics[m]
	if len(qs) > 0 && handBack == "" {
		var got []string
		for _, q := range qs {
			if q.Topic != "" && !slices.Contains(got, q.Topic) {
				got = append(got, q.Topic)
			}
		}
		if len(got) < minModeTopics {
			return fmt.Errorf("this is the first round in %s mode: besides the must-haves, ask at least %d questions on different %s topics, each an open_point with `topic` set to one of: %s. "+
				"You sent %d (%s). Up to %d questions fit in the batch", m, minModeTopics, m, strings.Join(topics, ", "), len(got), strings.Join(got, ", "), maxQuestionsIn(m))
		}
	}
	if decided == 0 {
		return fmt.Errorf("in %s mode you decide %s: send at least one such choice in `decided` (area, concern, decision, why) and name it in message", m, modeNotAsked[m])
	}
	return nil
}

// checkTopic refuses a topic the conversation's mode does not ask.
func checkTopic(m Mode, q askedQuestion) error {
	if q.Topic == "" {
		return nil
	}
	if slices.Contains(modeTopics[m], q.Topic) {
		return nil
	}
	if m == ModeDaily {
		return fmt.Errorf("question %q: daily mode has no topics; leave `topic` out", q.Text)
	}
	return fmt.Errorf("question %q: topic %q is not a %s topic; %s mode asks: %s", q.Text, q.Topic, m, m, strings.Join(modeTopics[m], ", "))
}
func modePromptFile(m Mode) string { return "prompts/context-modes/" + string(m) + ".md" }

// RequestMode records a mode switch for the next turn of req, for an answer that waits in a queue.
func RequestMode(home record.Home, req string, mode Mode, by string) error {
	_, err := home.Append(req, record.Event{Role: Role, Type: EvModeRequested, Detail: map[string]any{"mode": string(mode), "by": by}})
	return err
}

// requestedMode is the mode switch recorded after the person's last input, if any.
func requestedMode(events []record.Event) Mode {
	var m Mode
	for _, ev := range events {
		switch ev.Type {
		case record.EvInput:
			m = ""
		case EvModeRequested:
			raw, _ := ev.Detail["mode"].(string)
			if parsed, err := ParseMode(raw); err == nil && raw != "" {
				m = parsed
			}
		}
	}
	return m
}
