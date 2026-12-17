package rolecontext

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/cone-labs/turbo-12f/internal/integrations"
	"github.com/cone-labs/turbo-12f/internal/project"
	"github.com/cone-labs/turbo-12f/internal/schema"
	"github.com/cone-labs/turbo-12f/internal/spec"
)

const ToolName = "context_turn"

const (
	maxQuestions      = 10
	maxDailyQuestions = 8
)

var (
	mustHaveSchema = schema.Object(map[string]any{
		"text":  schema.Described(schema.Text(), "a short summary of what the person gave"),
		"quote": schema.Described(schema.Text(), "the person's own words, copied exactly from what they said"),
	}, "text", "quote")

	scenarioSchema = schema.Object(map[string]any{
		"id":    schema.Described(schema.Text(), "<PREFIX>-SC-NNN"),
		"name":  schema.Text(),
		"given": schema.NonEmptyArray(schema.Text()),
		"when":  schema.NonEmptyArray(schema.Text()),
		"then":  schema.NonEmptyArray(schema.Text()),
		"readonly": schema.Described(schema.Bool(),
			"true only when the scenario neither signs in nor writes anything (it only reads pages), so it may also run against the live site"),
		"error": schema.Described(schema.Bool(), "true when the scenario is what the person sees when something goes wrong: a wrong input, a missing thing, a refusal"),
	}, "id", "name", "given", "when", "then")

	requirementSchema = schema.Object(map[string]any{
		"id":       schema.Described(schema.Text(), "<PREFIX>-REQ-NNN"),
		"title":    schema.Text(),
		"text":     schema.Described(schema.Text(), "one sentence with SHALL"),
		"priority": schema.Enum("must", "should", "could"),
		"source":   schema.Enum("said", "accepted", "decided for you"),
		"decision": schema.Described(schema.String(), "for source decided for you: the catalogue entry's id"),
		"turn":     schema.Described(schema.Int(1), "for source said: the turn in which the person said it"),
		"keeps": schema.Described(schema.Bool(),
			"true only on a change to an existing project, when the requirement guards behavior the project already has (the change must not break it); its scenarios pass before the change"),
		"serves": schema.Described(schema.Array(schema.Pattern(`^O\d+$`), 0),
			"ids of the change's outcomes (O1, O2) this requirement delivers; every must and should requirement names at least one, except one that only keeps existing behavior (keeps) and quality requirements"),
		"scenarios": schema.Array(scenarioSchema, 0),
	}, "id", "title", "text", "priority", "source", "scenarios")

	outcomeSchema = schema.Object(map[string]any{
		"id":        schema.Described(schema.Pattern(`^O\d+$`), "O1, O2, ... in order"),
		"statement": schema.Described(schema.Text(), "what changes for the person, in plain words"),
		"persona":   schema.Described(schema.Text(), "one of the users the users must-have names"),
		"task":      schema.Described(schema.Text(), "what that persona does to get the outcome"),
		"measure":   schema.Described(schema.Text(), "a number with a unit (under 10 seconds, at most 3 taps) or something the person sees (sees the final score and a Play Again button); never quickly, easy, intuitive or nice"),
	}, "id", "statement", "persona", "task", "measure")

	screenActionSchema = schema.Object(map[string]any{
		"label":    schema.Described(schema.String(), "the words on the control"),
		"leads_to": schema.Described(schema.String(), "the id of the screen it opens; leave out when it does something on the same screen"),
		"effect":   schema.Described(schema.String(), "what happens when it does not open another screen, such as starts a new 60-second round"),
	})

	screenStateSchema = schema.Object(map[string]any{
		"name": schema.Described(schema.String(), "empty, loading, error, success, playing, paused, game over ...: only states that apply"),
		"sees": schema.Described(schema.String(), "what the person sees in that state, in their words"),
	})

	screenControlSchema = schema.Object(map[string]any{
		"label":    schema.Described(schema.String(), "the words on the control"),
		"does":     schema.Described(schema.String(), "what happens when the person uses it"),
		"leads_to": schema.Described(schema.String(), "the id of the screen it opens; leave out when it stays on this screen"),
		"game":     schema.Described(schema.Bool(), "true for a control the person plays with: moving, tapping, catching, throwing, pausing a round"),
	})

	screenSchema = schema.Object(map[string]any{
		"id":             schema.Described(schema.Pattern(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`), "the screen's id; the same as its glossary screen id and its mock screen id"),
		"title":          schema.Described(schema.Text(), "the screen's name as the person sees it, such as Game"),
		"serves":         schema.Described(schema.Array(schema.Pattern(`^O\d+$`), 0), "ids of the outcomes the person gets on this screen; at least one, or leave empty for a system screen and fill no_outcome"),
		"no_outcome":     schema.Described(schema.String(), "only for a system screen that serves no outcome (not found, error): why it exists"),
		"purpose":        schema.Described(schema.String(), "one sentence: what the person does here"),
		"primary_action": schema.Described(screenActionSchema, "the one control that matters most on this screen and where it leads"),
		"hierarchy":      schema.Described(schema.Array(schema.Text(), 0), "what the person sees first, second and third"),
		"states":         schema.Described(schema.Array(screenStateSchema, 0), "the states the screen can be in, each with what the person sees; only those that apply"),
		"content": schema.Described(schema.Object(map[string]any{
			"heading": schema.Described(schema.String(), "the real words of the heading"),
			"words":   schema.Described(schema.Array(schema.Text(), 0), "the other real words the person reads: subtitle, instructions, empty-state message"),
		}), "the real words, never lorem ipsum or a placeholder"),
		"controls": schema.Described(schema.Array(screenControlSchema, 0), "for a screen the person interacts with, a game included: every control with its label and what it does"),
	}, "id", "title")

	gameRulesSchema = schema.Object(map[string]any{
		"start":    schema.Described(schema.String(), "how a round starts"),
		"scoring":  schema.Described(schema.String(), "how points are scored, with the numbers"),
		"ending":   schema.Described(schema.String(), "what ends a round"),
		"opponent": schema.Described(schema.String(), "what the opponent can do and when, or none"),
	})

	capabilitySchema = schema.Object(map[string]any{
		"name":         schema.Described(schema.Text(), "lower-case words joined by dashes"),
		"story":        schema.Described(schema.Text(), "As a <user>, I want <goal>, so that <reason>."),
		"type":         schema.Described(schema.Enum(spec.TaskTypes...), "feature: new; change: changes what exists; bug: something that works wrongly; security; devops"),
		"severity":     schema.Described(schema.Enum(spec.Severities...), "bugs only: sev-1 blocks the main use or loses data; sev-2 breaks a major feature with a workaround; sev-3 anything else"),
		"depends_on":   schema.Described(schema.Array(schema.Text(), 0), "names of capabilities of this change that must be built first; list only real prerequisites so independent capabilities run at the same time, with no cycles"),
		"requirements": schema.NonEmptyArray(requirementSchema),
	}, "name", "story", "type", "requirements")

	integrationSchema = schema.Object(map[string]any{
		"provider":      schema.Described(schema.Pattern(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`), "google, github, linkedin, slack, stripe or rest-api; any other service by its own lower-case name"),
		"name":          schema.Described(schema.String(), "the name the person knows it by, such as Google"),
		"use":           schema.Described(schema.Text(), "one plain line: what the project uses it for"),
		"auth":          schema.Described(schema.Enum(integrations.AuthNames()...), "oauth_app: the project signs people in or acts for them through the provider's app; api_key: the project calls the provider with its own key or token; webhook_secret: the provider calls the project and the project checks a signing secret"),
		"env_vars":      schema.Described(schema.NonEmptyArray(schema.Text()), "upper-case names of the environment variables the code reads, such as GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET"),
		"callback_path": schema.Described(schema.String(), "only when the provider needs a callback or webhook address: the path on the project's own site; leave out to use the default /api/auth/<provider>/callback (oauth_app) or /api/webhooks/<provider> (webhook_secret)"),
	}, "provider", "use", "auth", "env_vars")
	changeSchema = schema.Object(map[string]any{
		"id":      schema.Described(schema.Text(), "lower-case words joined by dashes; keep the earlier draft's id"),
		"title":   schema.Text(),
		"project": schema.Described(schema.String(), "the project's name"),
		"why":     schema.Described(schema.Text(), "one or two plain sentences"),
		"outcomes": schema.Described(schema.Array(outcomeSchema, 0),
			"the measurable results the project exists for, derived from the goal, the users and the core journey: at least one per persona and task; leave out only for a change that merely guards existing behavior"),
		"screens": schema.Described(schema.Array(screenSchema, 0),
			"the brief of every screen of the product, derived from the outcomes and from the pages and core_journey must-haves: one entry per page or screen, each saying what it serves, what the person does there, its one primary action, what they see first, second and third, its states, its real words and every control; leave out only for a project with no screens"),
		"game_rules":   schema.Described(gameRulesSchema, "only for a game or a screen with game controls: how a round starts, how points are scored, what ends it and what the opponent can do and when"),
		"capabilities": schema.NonEmptyArray(capabilitySchema),
		"glossary": schema.NonEmptyArray(schema.Object(map[string]any{
			"term": schema.Text(), "meaning": schema.Text(),
			"screen": schema.Described(schema.Pattern(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`), "only for a page or form a person sees: its id"),
		}, "term", "meaning")),
		"design": schema.Described(schema.String(), "once look is given, for a project with screens: the visual brief as lines starting Direction:, Palette: (colors in hex with their roles), Typography: (families and sizes), Composition: (shared frame, grid, spacing, shape), Art: (scene, characters, title treatment, motion; for a tool what little it has) and Screens: (then one `<screen-id>: layout, top, words` line per screen); plus technical choices that matter"),
		"integrations": schema.Described(schema.Array(integrationSchema, integrations.MaxIntegrations),
			"every third-party service the project connects to (sign-in with Google, GitHub, LinkedIn; Slack; Stripe; a REST API or webhook): one entry per provider, with the environment variables the code will read; leave out when the project connects to nothing"),
	}, "id", "title", "why", "capabilities", "glossary")
)

func argsSchema() schema.S {
	return schema.Object(map[string]any{
		"message": schema.Described(schema.Text(), "exactly what the person sees next"),
		"must_haves": schema.Described(schema.Object(map[string]any{
			"goal": mustHaveSchema, "users": mustHaveSchema, "pages": mustHaveSchema, "core_journey": mustHaveSchema,
			"look": mustHaveSchema, "out_of_scope": mustHaveSchema,
		}), "the whole current state: every must-have the person has given so far"),
		"refused": schema.Array(schema.Enum(spec.MustHaveKeys...), 0),
		"questions": schema.Described(schema.Array(questionSchema, maxQuestions),
			"this round's batch of questions, in the order the person answers them: one per must-have still missing, one per open_point their words leave open, and in technical or business mode the mode's topic questions; up to eight in daily mode, ten in technical and business; the person sees them one at a time and sends all the answers together; several may ask about pages or look, one per page"),
		"defaults_used": schema.Described(schema.Array(schema.Text(), 0), "ids of the catalogue entries used"),
		"decided": schema.Described(schema.Array(decidedSchema, maxDecided),
			"what you decided yourself because the person's mode does not ask about it (the catalogue does not cover it): one entry per concern; the message names each new or changed one, what you chose and why"),
		"change":       changeSchema,
		"project_type": schema.Described(schema.Enum(project.ProjectTypes...), "a new project only, on its first turn: the kind of project that fits the request"),
		"mock_ui": schema.Described(mockUISchema,
			"the picture of the project the person approves before building: pick the template that fits their request, give it its own palette and the words each page shows; send it every turn once pages and look are known, and send a new one whenever the person pins change requests, asks to edit the mock/layout/colors, or shares a reference image"),
	}, "message", "must_haves", "questions", "defaults_used", "change")
}

const OpenPoint = "open_point"

var questionOptionSchema = schema.Object(map[string]any{
	"label":       schema.Text(),
	"value":       schema.String(),
	"description": schema.String(),
	"tradeoff": schema.Described(schema.String(),
		"one plain sentence: what the person gains and what they give up by picking this option; required on every option of a pages, core_journey or look question"),
	"outcome": schema.Described(schema.Pattern(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`),
		"short key for the actual behavior, not the wording; equivalent choices must use the same key; preserve direction, e.g. switch-to-sms vs switch-to-email"),
	"recommended": schema.Bool(),
	"colors":      schema.Array(schema.String(), 6),
}, "label", "outcome")

var questionSchema = schema.Object(map[string]any{
	"must_have":    schema.Described(schema.Enum(append(slices.Clone(spec.MustHaveKeys), OpenPoint)...), "the must-have the question fills, or open_point"),
	"text":         schema.Text(),
	"recommended":  schema.Described(schema.String(), "the answer itself, as the plan would say it (never starting with Yes or No); the person takes it by saying yes; required for an open_point"),
	"kind":         schema.Described(schema.Enum("single_choice", "multi_select", "style_palette", "yes_no", "text"), "how the UI should render this question for easy interaction"),
	"options":      schema.Described(schema.Array(questionOptionSchema, 4), "3 or 4 distinct project-specific choices for single_choice, multi_select and style_palette; one or two for yes_no, none for text"),
	"allow_custom": schema.Described(schema.Bool(), "true (the default) lets the person type their own answer next to the options; false only when the options are the whole answer space"),
	"topic": schema.Described(schema.Enum(allTopics()...),
		"technical or business mode only: the mode topic the question covers (technical: architecture, stack, performance, scale, deploy, testing, maintainability, security, observability, data; business: kpi, stakeholders, measurement, risk, process, rollout, compliance); leave out in daily mode"),
}, "must_have", "text")

func choiceKey(value string) string {
	words := strings.FieldsFunc(strings.ToLower(value), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	return strings.Join(words, " ")
}

func checkQuestionOptions(kind, recommendation string, options []askedOption) ([]QuestionOption, error) {
	switch kind {
	case "single_choice", "multi_select", "style_palette":
		if len(options) < 3 || len(options) > 4 {
			return nil, fmt.Errorf("%s needs three or four distinct choices", kind)
		}
	case "yes_no":
		if len(options) > 2 {
			return nil, fmt.Errorf("yes_no can offer at most two choices")
		}
	case "text":
		if len(options) > 0 {
			return nil, fmt.Errorf("text takes a written answer without choices")
		}
	}
	if len(options) == 0 {
		return nil, nil
	}
	choices := make([]QuestionOption, len(options))
	outcomes := make(map[string]string, len(options))
	seen := make(map[string]int, len(options)*2)
	var recommended string
	for i, option := range options {
		label := strings.TrimSpace(option.Label)
		value := strings.TrimSpace(option.Value)
		if value == "" {
			value = label
		}
		for _, text := range []string{label, value} {
			key := choiceKey(text)
			if key == "" {
				return nil, fmt.Errorf("choice %d needs a name and an answer that describe its outcome", i+1)
			}
			if prev, ok := seen[key]; ok && prev != i {
				return nil, fmt.Errorf("choices %q and %q are too similar; replace one with a different outcome", options[prev].Label, label)
			}
			seen[key] = i
		}
		if prev, ok := outcomes[option.Outcome]; ok {
			return nil, fmt.Errorf("choices %q and %q have the same outcome %q; replace one with a different outcome", prev, label, option.Outcome)
		}
		outcomes[option.Outcome] = label
		choices[i] = option.QuestionOption
		if option.Recommended {
			if recommended != "" {
				return nil, fmt.Errorf("mark only one option recommended")
			}
			recommended = value
		}
	}
	if len(options) >= 3 || recommended != "" {
		if recommended == "" || !strings.EqualFold(strings.TrimSpace(recommendation), recommended) {
			return nil, fmt.Errorf("mark one distinct choice recommended and copy its answer value into recommended")
		}
	}
	return choices, nil
}

const ToolDescription = "Hand back this turn's answer: what the person sees (message), the must-haves they have given (each with their own words as the quote), " +
	"the ones they refused, this round's questions about the must-haves still missing and the open points their words leave open (each with a recommended answer), the catalogue entries you used, " +
	"what you decided yourself and announce (decided), and the draft change. Call it exactly once. " +
	"The factory refuses the call, saying why, when it breaks a rule."

type sessionKind struct {
	prompt, skills, tool, description string
	args                              schema.S
	rejections                        int
	mode                              Mode
	shouldStreamSteps                 bool
}

func turnSession() sessionKind {
	return sessionKind{prompt: PromptFile, skills: "context-creator", tool: ToolName, description: ToolDescription, args: argsSchema(), shouldStreamSteps: true}
}

func (k sessionKind) hostTool() map[string]any {
	return map[string]any{"name": k.tool, "label": k.tool, "description": k.description, "parameters": k.args}
}

func (k sessionKind) agySchema() schema.S {
	return schema.Object(map[string]any{
		"tool": schema.Enum(k.tool),
		"args": k.args,
	}, "tool", "args")
}

type askedOption struct {
	QuestionOption
	Outcome string `json:"outcome"`
}

type askedQuestion struct {
	MustHave    string        `json:"must_have"`
	Text        string        `json:"text"`
	Recommended string        `json:"recommended"`
	Kind        string        `json:"kind"`
	Options     []askedOption `json:"options"`
	AllowCustom *bool         `json:"allow_custom"`
	Topic       string        `json:"topic"`
}

type draftChange struct {
	ID           string                     `json:"id"`
	Title        string                     `json:"title"`
	Project      string                     `json:"project"`
	Why          string                     `json:"why"`
	Outcomes     []spec.Outcome             `json:"outcomes,omitempty"`
	Screens      []spec.ScreenBrief         `json:"screens,omitempty"`
	GameRules    *spec.GameRules            `json:"game_rules,omitempty"`
	Capabilities []spec.Capability          `json:"capabilities"`
	Glossary     []spec.Term                `json:"glossary"`
	Design       string                     `json:"design"`
	Integrations []integrations.Integration `json:"integrations,omitempty"`
}

type answer struct {
	Message      string                   `json:"message"`
	MustHaves    map[string]spec.MustHave `json:"must_haves"`
	Refused      []string                 `json:"refused"`
	Questions    []askedQuestion          `json:"questions"`
	DefaultsUsed []string                 `json:"defaults_used"`
	Decided      []askedDecision          `json:"decided"`
	Change       draftChange              `json:"change"`
	MockUI       *MockUISpec              `json:"mock_ui"`
}

func decodeAnswer(args map[string]any) (answer, error) {
	raw, err := json.Marshal(args)
	if err != nil {
		return answer{}, err
	}
	var a answer
	if err := json.Unmarshal(raw, &a); err != nil {
		return answer{}, err
	}
	return a, nil
}

var (
	spaceRe         = regexp.MustCompile(`\s+`)
	refusalRe       = regexp.MustCompile(`(?i)\b(you decide|you choose|you pick|up to you|your call|you tell me|whatever you (think|want|like|prefer)|i (really )?(don'?t|do not) care|doesn'?t matter|does not matter|surprise me|skip (it|this|that|them|everything)|(decide|pick|choose)( (it|them))? for me)\b`)
	techQuestionRe  = regexp.MustCompile(`(?i)\b(react|vite|webpack|tailwind|hono|cloudflare|d1|postgres(?:ql)?|mysql|sqlite|mongodb|graphql|typescript|javascript|vitest|playwright|stryker|docker|kubernetes|nextjs|next\.js|svelte|vue|angular)\b`)
	jargonRe        = regexp.MustCompile(`(?i)\b(react|vite|webpack|tailwind|hono|cloudflare|postgres(?:ql)?|mysql|sqlite|mongodb|graphql|typescript|javascript|vitest|playwright|stryker|docker|kubernetes|nextjs|next\.js|svelte|vue|angular|localstorage|sessionstorage|indexeddb|json|api|spa|cdn|ssr|oauth|jwt|sql|lcp|inp|p95|gzip(?:ped)?|backend|frontend|endpoint|schema)\b`)
	explicitMockRe  = regexp.MustCompile(`(?i)\b(mock(?:\s+ui)?|mockup|wireframe|re-?draw|redesign|dark\s+mode|light\s+mode|colou?r\s+palette|palette|visual\s+preview|ui\s+preview)\b`)
	visualEditRe    = regexp.MustCompile(`(?i)\b(change|update|make|switch|turn|use|adjust|tweak|move|swap|replace|try|more|less|bigger|smaller|darker|lighter|brighter|warmer|cooler|softer|bolder)\b(?:\W+\w+){0,5}\W+\b(colou?rs?|fonts?|typography|layout|minimal|modern|spacious|compact|playful|calm|clean|warm|cool|pastel|navy|blue|green|red|purple|orange|pink|yellow|teal|black|white|gr[ae]y|darker|lighter|brighter|warmer|cooler|softer|bolder|hero|headers?|sidebar|nav(?:bar)?|footer|logo|spacing|text|headings?|headlines?)\b`)
	visualAdjNounRe = regexp.MustCompile(`(?i)\b(darker|lighter|brighter|warmer|cooler|bigger|smaller|cleaner|simpler|minimal|modern|spacious|compact|pastel|navy|blue|green|purple)\b(?:\W+\w+){0,3}\W+\b(look|feel|design|layout|theme|hero|header|footer|sidebar|text|fonts?|headings?|headlines?|colou?rs?|ui|page|screen)\b`)
)

func mockRedrawReason(st *state, thisTurn string, turnImages, pinned int, redrawRequested, mockApproved bool) string {
	if pinned > 0 {
		return fmt.Sprintf("the person pinned %d change requests on the mock UI (see your prompt); send a new mock_ui that answers them", pinned)
	}
	if st == nil || st.MockUI == nil {
		return ""
	}
	if redrawRequested {
		return "the person requested a change from the mock preview panel; send an updated mock_ui that reflects their request"
	}
	if turnImages > 0 {
		return "the person attached a reference image while a mock UI already exists; send an updated mock_ui reflecting their visual direction (layout, colors, and copy)"
	}
	if explicitMockRe.MatchString(thisTurn) {
		return "the person asked to update the mock preview; send an updated mock_ui that reflects their request"
	}
	if !mockApproved && (visualEditRe.MatchString(thisTurn) || visualAdjNounRe.MatchString(thisTurn)) {
		return "the person asked for a visual or layout change while a mock UI already exists; send an updated mock_ui that reflects their request"
	}
	return ""
}

func questionTechTerm(aq askedQuestion) string {
	if m := techQuestionRe.FindString(aq.Text); m != "" {
		return m
	}
	for _, opt := range aq.Options {
		if m := techQuestionRe.FindString(opt.Label); m != "" {
			return m
		}
		if m := techQuestionRe.FindString(opt.Description); m != "" {
			return m
		}
	}
	return ""
}

func normalize(s string) string {
	return strings.ToLower(spaceRe.ReplaceAllString(strings.TrimSpace(s), " "))
}

func said(words, quote string) bool {
	q := normalize(quote)
	return q != "" && strings.Contains(normalize(words), q)
}

func saidWord(words, word string) bool {
	return word != "" && regexp.MustCompile(`(?i)\b`+regexp.QuoteMeta(word)+`\b`).MatchString(words)
}

func reusedID(pc *projectContext, change spec.Change) error {
	if slices.Contains(pc.Changes, change.ID) {
		return fmt.Errorf("change.id: %q is an earlier change of %s; give this request a new id", change.ID, pc.Name)
	}
	for _, l := range change.Requirements() {
		ids := []string{l.Requirement.ID}
		for _, s := range l.Requirement.Scenarios {
			ids = append(ids, s.ID)
		}
		for _, id := range ids {
			if slices.Contains(pc.IDs, id) {
				return fmt.Errorf("%s is already used by an earlier change of %s; give it a new id (continue the numbering)", id, pc.Name)
			}
		}
	}
	return nil
}

func handBackPhrase(text string) string { return refusalRe.FindString(text) }

type merged struct {
	Message   string
	Change    spec.Change
	MustHaves spec.MustHaves
	Refused   []string
	Questions []Question
	Used      []string
	Decided   []contextDecision
	Warnings  []spec.Problem
	MockUI    *MockUISpec
	Reasked   []string
}

type turnCheckInput struct {
	State        *state
	Words        string
	ThisTurn     string
	Request      string
	Asked        []string
	HandBack     string
	RedrawReason string
}

func check(cat loadedCatalogue, in turnCheckInput, args map[string]any) (merged, error) {
	st, words, request, asked, handBack := in.State, in.Words, in.Request, in.Asked, in.HandBack
	if vs := schema.Validate(argsSchema(), args); len(vs) > 0 {
		return merged{}, fmt.Errorf("the call does not match the schema of %s:\n%s", ToolName, schema.Message(vs))
	}
	a, err := decodeAnswer(args)
	if err != nil {
		return merged{}, err
	}
	out := merged{Message: strings.TrimSpace(a.Message)}
	if a.MockUI != nil {
		if err := checkMockUI(a.MockUI); err != nil {
			return merged{}, err
		}
		out.MockUI = a.MockUI
	} else if in.RedrawReason != "" {
		return merged{}, fmt.Errorf("%s", in.RedrawReason)
	}

	mh := st.MustHaves
	reasked := map[string]string{}
	for _, key := range spec.MustHaveKeys {
		given, ok := a.MustHaves[key]
		if !ok {
			continue
		}
		prev := mh.Get(key)
		if prev.Given() && prev.Text == given.Text && prev.Quote == given.Quote {
			continue
		}
		if !said(words, given.Quote) && !(prev.Given() && given.Quote == prev.Quote) {
			return merged{}, fmt.Errorf("must_haves.%s: the quote %q is not in what the person said. Quote their own words exactly, or leave %s out if they have not given it", key, given.Quote, key)
		}
		v := basisOf(st, in, key, given, prev)
		if !countsAsGiven(st.mode(), key, v) {
			reasked[key] = reaskWhy(v)
			continue
		}
		mh.Set(key, mustHaveWith(given, v))
	}

	refused := map[string]bool{}
	for _, k := range a.Refused {
		refused[k] = true
		if _, filled := a.MustHaves[k]; filled {
			return merged{}, fmt.Errorf("%s is in both refused and must_haves; the person cannot have both given and refused it", k)
		}
	}
	if handBack != "" {
		for _, k := range asked {
			if !mh.Get(k).Given() {
				refused[k] = true
			}
		}
	}
	for _, k := range spec.MustHaveKeys {
		if !refused[k] || mh.Get(k).Given() {
			continue
		}
		if st.mode() == ModeDaily && isProductDefining(k) {
			reasked[k] = productChoiceWhy
			continue
		}
		if cat.suggested(k) || (isProductDefining(k) && lastRecommended(cat, st, k) != "") {
			mh.Set(k, spec.MustHave{Text: lastRecommended(cat, st, k), Quote: handBack, Basis: spec.BasisDefaulted})
			continue
		}
		out.Refused = append(out.Refused, k)
	}

	if n, most := len(a.Questions), maxQuestionsIn(st.mode()); n > most {
		return merged{}, fmt.Errorf("questions: %d is more than the %d a round holds in %s mode; keep the ones that matter most", n, most, st.mode())
	}
	whyGiven := map[string]bool{}
	var bad []string
	for _, aq := range a.Questions {
		if err := checkTopic(st.mode(), aq); err != nil {
			bad = append(bad, err.Error())
			continue
		}
		options, err := checkQuestionOptions(aq.Kind, aq.Recommended, aq.Options)
		if err != nil {
			bad = append(bad, fmt.Sprintf("question %q: %v", aq.Text, err))
			continue
		}
		if aq.MustHave != OpenPoint && !mh.Get(aq.MustHave).Given() {
			if err := checkProductDefiningOptions(aq.MustHave, options); err != nil {
				bad = append(bad, fmt.Sprintf("question %q: %v", aq.Text, err))
				continue
			}
		}
		if term := questionTechTerm(aq); term != "" && st.mode() != ModeTechnical && !saidWord(words, term) {
			bad = append(bad, fmt.Sprintf("question %q asks about technical tool %q that the person did not mention; pick technical choices from the catalogue instead and ask only plain project questions", aq.Text, term))
			continue
		}
		k := aq.MustHave
		if k == OpenPoint {
			if handBack != "" {
				return merged{}, fmt.Errorf("the person asked you to decide this turn (they said %q): write your recommended answer to %q in the change with source accepted, and ask no open_point", handBack, aq.Text)
			}
			r := strings.TrimSpace(aq.Recommended)
			if r == "" {
				bad = append(bad, fmt.Sprintf("the open point %q has no recommended answer; give one the person can accept by saying yes", aq.Text))
				continue
			}
			out.Questions = append(out.Questions, Question{MustHave: OpenPoint, Text: strings.TrimSpace(aq.Text), Recommended: r, Kind: aq.Kind, Options: options, AllowCustom: aq.AllowCustom, Topic: aq.Topic})
			continue
		}
		if mh.Get(k).Given() {
			continue
		}
		q := cat.stockQuestion(k)
		q.Text = strings.TrimSpace(aq.Text)
		q.Kind = aq.Kind
		q.Options = options
		q.AllowCustom = aq.AllowCustom
		q.Topic = aq.Topic
		if r := strings.TrimSpace(aq.Recommended); r != "" {
			q.Recommended = r
		} else if handBack != "" {
			q.Recommended = lastRecommended(cat, st, k)
		}
		if whyGiven[k] {
			q.Why = ""
		}
		if why := reasked[k]; why != "" && !whyGiven[k] {
			q.Why = why
		}
		whyGiven[k] = true
		out.Questions = append(out.Questions, q)
	}
	if len(bad) == 1 {
		return merged{}, errors.New(bad[0])
	}
	if len(bad) > 1 {
		return merged{}, fmt.Errorf("fix every one of these questions:\n- %s", strings.Join(bad, "\n- "))
	}
	modelAsked := slices.ContainsFunc(out.Questions, func(q Question) bool { return q.MustHave != OpenPoint })
	asks := func(k string) bool {
		return slices.ContainsFunc(out.Questions, func(q Question) bool { return q.MustHave == k })
	}
	for _, k := range mh.Missing() {
		why, again := reasked[k]
		switch {
		case asks(k):
		case again || (isProductDefining(k) && len(questionsFor(st.Questions, k)) > 0):
			out.Questions = append(out.Questions, askAgain(cat, st, k, why)...)
		case !modelAsked:
			q := cat.stockQuestion(k)
			if handBack != "" && q.Recommended == "" {
				q.Recommended = lastRecommended(cat, st, k)
			}
			out.Questions = append(out.Questions, q)
		}
		if why != "" {
			out.Reasked = append(out.Reasked, k)
		}
	}
	if err := checkModeRound(st, out.Questions, len(a.Decided), handBack); err != nil {
		return merged{}, err
	}

	used := map[string]bool{}
	for _, id := range a.DefaultsUsed {
		if _, ok := cat.defaultFor(id); !ok {
			return merged{}, fmt.Errorf("defaults_used: %q is not an entry of the catalogue; use only the ids it lists", id)
		}
		used[id] = true
	}
	for _, id := range st.Used {
		used[id] = true
	}
	decided, err := mergeDecided(cat, st.Decided, a.Decided)
	if err != nil {
		return merged{}, err
	}
	decidedIDs := make(map[string]string, 2*len(decided))
	for _, d := range decided {
		decidedIDs[d.ID], decidedIDs[concernKey(d.Concern)] = d.ID, d.ID
	}
	for i, cp := range a.Change.Capabilities {
		for j, r := range cp.Requirements {
			if r.Decision == "" {
				continue
			}
			if id, ok := decidedIDs[concernKey(r.Decision)]; ok {
				a.Change.Capabilities[i].Requirements[j].Decision = id
				continue
			}
			entry := strings.TrimPrefix(r.Decision, "dy-")
			if _, ok := cat.defaultFor(entry); !ok {
				return merged{}, fmt.Errorf("change.capabilities[%d].requirements[%d].decision: %q is neither an entry of the catalogue nor the concern of one of your decided entries", i, j, r.Decision)
			}
			if !used[entry] {
				return merged{}, fmt.Errorf("requirement %s rests on the catalogue entry %q, which is missing from defaults_used", r.ID, entry)
			}
			a.Change.Capabilities[i].Requirements[j].Decision = decisionID(entry)
		}
	}

	change := spec.Change{
		ID: a.Change.ID, Title: a.Change.Title, Project: a.Change.Project, Request: request, Why: a.Change.Why,
		MustHaves: mh, Outcomes: a.Change.Outcomes, Screens: a.Change.Screens, GameRules: a.Change.GameRules,
		Capabilities: a.Change.Capabilities, Glossary: a.Change.Glossary,
		Design: strings.TrimSpace(a.Change.Design), Integrations: a.Change.Integrations,
	}
	if st.ChangeID != "" && (st.Project == nil || !slices.Contains(st.Project.Changes, st.ChangeID)) {
		change.ID = st.ChangeID
	}
	if pc := st.Project; pc != nil {
		change.Project, change.BuildsOn, change.ExistingProject, change.Repository = pc.Name, pc.Changes, true, pc.Repository
		if err := reusedID(pc, change); err != nil {
			return merged{}, err
		}
	}
	for _, id := range sortedUsed(cat, used) {
		d, _ := cat.defaultFor(id)
		change.Decisions = append(change.Decisions, spec.Decision{
			ID: decisionID(id), Question: d.Question, Options: d.options(), Choice: d.Default, Reason: d.Reason,
			Source: spec.DecidedForYou, Changeable: true,
		})
	}
	for _, d := range decided {
		change.Decisions = append(change.Decisions, d.spec())
	}
	for _, l := range change.Requirements() {
		if r := l.Requirement; r.Source == spec.Said && r.Turn > 0 && !personSpokeIn(st, r.Turn) {
			return merged{}, fmt.Errorf("%s: the person said nothing in turn %d; name the turn in which they said it (this is turn %d)", r.ID, r.Turn, st.Turns)
		}
	}
	if problems := spec.Lint(change); len(problems) > 0 {
		return merged{}, fmt.Errorf("the draft change breaks the spec contract; fix these and call again:\n%s", problemList(problems))
	}
	mock := out.MockUI
	if mock == nil {
		mock = st.MockUI
	}
	if mh.Look.Given() {
		if gap := st.visualBriefGap(mock, change.Design); gap != "" {
			return merged{}, errors.New(gap)
		}
	}
	if gap := st.screenBriefGap(mock, change, mh); gap != "" {
		return merged{}, errors.New(gap)
	}
	if missing := missingRoledCopy(change, []string{words}); len(missing) > 0 {
		return merged{}, fmt.Errorf("the person quoted these words for the screen, but no requirement or scenario carries them with their role named; put each one, exactly and in quotes, into the requirement or scenario of its screen (for example `a field with the placeholder \"New default task\"`):\n- %s", strings.Join(missing, "\n- "))
	}
	var plainWords []spec.Problem
	plainView := change
	plainView.Decisions = nil
	for _, p := range spec.LintPlain(spec.Plain(plainView)) {
		if p.Rule == spec.RulePlainWord && !saidWord(words, p.Word) {
			plainWords = append(plainWords, p)
		} else {
			out.Warnings = append(out.Warnings, p)
		}
	}
	if len(plainWords) > 0 {
		return merged{}, fmt.Errorf("the plain view the person reads uses words it must not; reword the requirements and scenarios:\n%s", problemList(plainWords))
	}
	if msg := spaceRe.ReplaceAllString(a.Message, " "); strings.TrimSpace(msg) == "" {
		return merged{}, fmt.Errorf("message is empty")
	}
	if ps := spec.LintPlain(a.Message); len(ps) > 0 {
		for _, p := range ps {
			if p.Rule == spec.RulePlainWord && !saidWord(words, p.Word) {
				return merged{}, fmt.Errorf("message: %s (%s). The person reads this message in plain words", p.Message, p.Where)
			}
		}
	}
	if st.mode() != ModeTechnical {
		texts := []string{a.Message}
		for _, d := range a.Decided {
			texts = append(texts, d.Concern, d.Decision, d.Why)
		}
		for _, t := range texts {
			if m := jargonRe.FindString(t); m != "" && !saidWord(words, m) {
				return merged{}, fmt.Errorf("%q uses the technical word %q the person did not use; in %s mode say it in everyday words (for example \"saved in this browser on this device\")", snippet(t, 80), m, st.mode())
			}
		}
	}
	out.Change, out.MustHaves, out.Used, out.Decided = change, mh, sortedUsed(cat, used), decided
	return out, nil
}

func lastRecommended(cat loadedCatalogue, st *state, key string) string {
	var offered []string
	for _, q := range st.Questions {
		if r := strings.TrimSpace(q.Recommended); q.MustHave == key && r != "" {
			offered = append(offered, r)
		}
	}
	if len(offered) == 0 {
		return cat.stockQuestion(key).Recommended
	}
	return strings.Join(offered, "; ")
}

func openPoints(qs []Question) []Question {
	var out []Question
	for _, q := range qs {
		if q.MustHave == OpenPoint {
			out = append(out, q)
		}
	}
	return out
}

func personSpokeIn(st *state, turn int) bool {
	if turn == st.Turns {
		return true
	}
	for _, m := range st.Messages {
		if m.From == "person" && m.Turn == turn {
			return true
		}
	}
	return false
}

func sortedUsed(cat loadedCatalogue, used map[string]bool) []string {
	var out []string
	for _, d := range cat.Defaults {
		if used[d.ID] {
			out = append(out, d.ID)
		}
	}
	return out
}

func problemList(ps []spec.Problem) string {
	const most = 12
	var b strings.Builder
	for i, p := range ps {
		if i == most {
			fmt.Fprintf(&b, "- ... and %d more\n", len(ps)-most)
			break
		}
		fmt.Fprintf(&b, "- %s\n", p)
	}
	return strings.TrimRight(b.String(), "\n")
}
