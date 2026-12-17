package rolecontext

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/omprpc"
	"github.com/cone-labs/turbo-12f/internal/record/recordtest"
	"github.com/cone-labs/turbo-12f/internal/spec"
)

const journeyAsk = "What is the main thing a person does here?"

var journeyOptions = []QuestionOption{
	{Label: "Quick game", Value: "A grid of squares lights up and you tap each one before it fades", Tradeoff: "Instant to learn, but it is over in a minute", Recommended: true},
	{Label: "Word puzzle", Value: "A five-letter word to guess in six tries", Tradeoff: "Calm and replayable, but it needs reading"},
	{Label: "Streak tracker", Value: "A daily checklist that counts your streak", Tradeoff: "Useful every day, but nothing to play"},
}

func journeyQuestion() Question {
	return Question{ID: "q1-1", MustHave: "core_journey", Text: journeyAsk, Kind: "single_choice", Recommended: journeyOptions[0].Value, Options: slices.Clone(journeyOptions)}
}

func askedOptions(options []QuestionOption) []any {
	out := make([]any, len(options))
	for i, o := range options {
		m := map[string]any{"label": o.Label, "value": o.Value, "outcome": fmt.Sprintf("outcome-%d", i)}
		if o.Tradeoff != "" {
			m["tradeoff"] = o.Tradeoff
		}
		if o.Recommended {
			m["recommended"] = true
		}
		out[i] = m
	}
	return out
}

func askedJourney(options []QuestionOption) map[string]any {
	return map[string]any{"must_have": "core_journey", "text": journeyAsk, "kind": "single_choice", "recommended": journeyOptions[0].Value, "options": askedOptions(options)}
}

func answeredState(mode Mode, q ...Question) *state {
	return &state{
		Mode: mode, ModeAsked: true, Turns: 2, Questions: q,
		Messages: []message{
			{From: "person", Turn: 1, Text: "I want something fun, a game or a tracker, anything"},
			{From: "factory", Turn: 1, Text: "Pick one.", Questions: q},
		},
	}
}

func journeyModel(quote string, extra ...func(map[string]any)) map[string]any {
	args := validTurnArgs(false)
	args["must_haves"] = map[string]any{"core_journey": map[string]any{"text": "A person plays the tap game", "quote": quote}}
	for _, e := range extra {
		e(args)
	}
	return args
}

func checkAnswer(t *testing.T, st *state, handBack, answer string, args map[string]any) (merged, error) {
	t.Helper()
	request := st.Messages[0].Text
	return check(loadedCatalogue{}, turnCheckInput{
		State: st, Words: request + "\n" + answer, ThisTurn: answer, Request: request, HandBack: handBack, Asked: questionKeys(st.Questions),
	}, args)
}

func batchOf(q Question, answer string) string {
	return fmt.Sprintf("1. %s\nAnswer: %s", q.Text, answer)
}

func TestProductDefiningQuestionsNeedWeighedOptions(t *testing.T) {
	with := func(edit func([]QuestionOption) []QuestionOption) []QuestionOption {
		return edit(slices.Clone(journeyOptions))
	}
	for _, tc := range []struct {
		name    string
		options []QuestionOption
		want    string
	}{
		{"three weighed options pass", journeyOptions, ""},
		{"two weighed options pass", journeyOptions[:2], ""},
		{"a single option", journeyOptions[:1], "at least two distinct options"},
		{"no options at all", nil, "at least two distinct options"},
		{"labels that repeat", with(func(o []QuestionOption) []QuestionOption { o[1].Label = "quick   GAME!"; return o }), "too similar"},
		{"a label that contains the other", with(func(o []QuestionOption) []QuestionOption { o[1].Label = "Quick game with a timer"; return o }), "are not distinct"},
		{"an option without a tradeoff", with(func(o []QuestionOption) []QuestionOption { o[2].Tradeoff = "  "; return o }), `option "Streak tracker" has no `},
		{"nothing recommended", with(func(o []QuestionOption) []QuestionOption { o[0].Recommended = false; return o }), "recommended"},
		{"two recommended", with(func(o []QuestionOption) []QuestionOption { o[1].Recommended = true; return o }), "recommended"},
		{"two options and none recommended", with(func(o []QuestionOption) []QuestionOption { o[0].Recommended = false; return o[:2] }), "exactly one option"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := answeredState(ModeDaily)
			st.Questions = nil
			q := askedJourney(tc.options)
			switch {
			case len(tc.options) == 0:
				q["kind"] = "text"
			case len(tc.options) < 3:
				q["kind"] = "yes_no"
			}
			args := validTurnArgs(false)
			args["questions"] = []any{q}
			_, err := checkAnswer(t, st, "", "Surprise me", args)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want a refusal with %q, got %v", tc.want, err)
			}
		})
	}
}

func TestOtherQuestionsNeedNoTradeoffs(t *testing.T) {
	st := answeredState(ModeDaily)
	st.Questions = nil
	args := validTurnArgs(false)
	args["questions"] = []any{map[string]any{"must_have": "users", "text": "Who uses it?", "kind": "yes_no", "recommended": "Just me"}}
	if _, err := checkAnswer(t, st, "", "Surprise me", args); err != nil {
		t.Fatalf("a users question without options was refused: %v", err)
	}
}

func TestAPickedOptionIsRecordedAsChoseWithTheOthersOnOffer(t *testing.T) {
	st := answeredState(ModeDaily, journeyQuestion())
	picked := journeyOptions[1]
	m, err := checkAnswer(t, st, "", batchOf(journeyQuestion(), picked.Value), journeyModel(picked.Value))
	if err != nil {
		t.Fatal(err)
	}
	got := m.MustHaves.CoreJourney
	if got.Basis != spec.BasisChose || got.Quote != picked.Value || !got.Given() || !got.Weighed() {
		t.Fatalf("core journey = %+v", got)
	}
	want := []spec.Alternative{
		{Label: "Quick game", Tradeoff: "Instant to learn, but it is over in a minute"},
		{Label: "Streak tracker", Tradeoff: "Useful every day, but nothing to play"},
	}
	if !reflect.DeepEqual(got.Alternatives, want) {
		t.Fatalf("alternatives = %+v", got.Alternatives)
	}
}

func TestAPickedLabelOrLetterAlsoCountsAsChose(t *testing.T) {
	for _, answer := range []string{"Word puzzle", "word puzzle.", "B", "option b"} {
		st := answeredState(ModeDaily, journeyQuestion())
		m, err := checkAnswer(t, st, "", batchOf(journeyQuestion(), answer), journeyModel(answer))
		if err != nil {
			t.Fatalf("%q: %v", answer, err)
		}
		if got := m.MustHaves.CoreJourney; got.Basis != spec.BasisChose || got.Quote != journeyOptions[1].Value {
			t.Fatalf("%q: core journey = %+v", answer, got)
		}
	}
}

func TestOwnWordsAreRecordedAsSaid(t *testing.T) {
	st := answeredState(ModeDaily, journeyQuestion())
	own := "A quiz where my friends guess which bakery bread is which"
	for _, answer := range []string{batchOf(journeyQuestion(), own), own} {
		m, err := checkAnswer(t, st, "", answer, journeyModel(own))
		if err != nil {
			t.Fatal(err)
		}
		if got := m.MustHaves.CoreJourney; got.Basis != spec.BasisSaid || got.Quote != own || len(got.Alternatives) != 0 {
			t.Fatalf("core journey = %+v", got)
		}
	}
}

func TestWhatTheRequestAlreadyStatesIsSaid(t *testing.T) {
	st := &state{Mode: ModeDaily, ModeAsked: true, Turns: 1, Messages: []message{{From: "person", Turn: 1, Text: "A habit tracker where I tick off water, walking and reading each day"}}}
	m, err := checkAnswer(t, st, "", st.Messages[0].Text, journeyModel("I tick off water, walking and reading each day"))
	if err != nil {
		t.Fatal(err)
	}
	if got := m.MustHaves.CoreJourney; got.Basis != spec.BasisSaid || !got.Given() {
		t.Fatalf("core journey = %+v", got)
	}
}

var handBacks = []string{"yes", "Yes!", "sounds good", "use your suggestion", "you decide", "Decide for me.", "Accept all suggestions", "Not sure - pick best default", "Not sure — pick best default", "ok, you decide please"}

func TestABareHandBackIsDefaultedAndTechnicalOrBusinessAcceptItAsGiven(t *testing.T) {
	for _, mode := range []Mode{ModeTechnical, ModeBusiness} {
		for _, phrase := range handBacks {
			t.Run(string(mode)+"/"+phrase, func(t *testing.T) {
				st := answeredState(mode, journeyQuestion())
				m, err := checkAnswer(t, st, handBackPhrase(phrase), batchOf(journeyQuestion(), phrase), journeyModel(phrase))
				if err != nil {
					t.Fatal(err)
				}
				got := m.MustHaves.CoreJourney
				if !got.Given() || got.Basis != spec.BasisDefaulted || got.Weighed() {
					t.Fatalf("core journey = %+v", got)
				}
			})
		}
	}
}

func TestInDailyModeAHandBackLeavesAProductDefiningMustHaveMissingAndAsksItAgain(t *testing.T) {
	for _, phrase := range handBacks {
		for name, omitted := range map[string]bool{"the model asks it again": false, "the model forgets to": true} {
			t.Run(phrase+"/"+name, func(t *testing.T) {
				st := answeredState(ModeDaily, journeyQuestion())
				args := journeyModel(phrase)
				if !omitted {
					args["questions"] = []any{askedJourney(journeyOptions)}
				} else {
					args["questions"] = []any{map[string]any{"must_have": "users", "text": "Who uses it?", "kind": "yes_no", "recommended": "Just me"}}
				}
				m, err := checkAnswer(t, st, handBackPhrase(phrase), batchOf(journeyQuestion(), phrase), args)
				if err != nil {
					t.Fatal(err)
				}
				if m.MustHaves.CoreJourney.Given() || !slices.Contains(m.MustHaves.Missing(), "core_journey") {
					t.Fatalf("a hand-back gave the core journey: %+v", m.MustHaves.CoreJourney)
				}
				if slices.Contains(m.Refused, "core_journey") || !slices.Contains(m.Reasked, "core_journey") {
					t.Fatalf("refused %v, reasked %v", m.Refused, m.Reasked)
				}
				var again []Question
				for _, q := range m.Questions {
					if q.MustHave == "core_journey" {
						again = append(again, q)
					}
				}
				if len(again) != 1 || !reflect.DeepEqual(again[0].Options, journeyOptions) || !strings.Contains(again[0].Why, "shapes the whole product") {
					t.Fatalf("asked again = %+v", again)
				}
				msg := composeMessage(loadedCatalogue{}, ModeDaily, m.Message, m.Refused, m.Reasked, m.Questions)
				if !strings.Contains(msg, "This one shapes the whole product: pick one, or say it in your own words.") || strings.Contains(msg, "My suggestion: "+journeyOptions[0].Value) {
					t.Fatalf("message:\n%s", msg)
				}
			})
		}
	}
}

func TestInDailyModeAHandBackStillGivesTheOtherMustHaves(t *testing.T) {
	users := Question{ID: "q1-2", MustHave: "users", Text: "Who uses it?", Recommended: "Just me"}
	st := answeredState(ModeDaily, journeyQuestion(), users)
	answer := "1. " + users.Text + "\nAnswer: Accept all suggestions"
	args := journeyModel("Accept all suggestions")
	args["must_haves"].(map[string]any)["users"] = map[string]any{"text": "Just me", "quote": "Accept all suggestions"}
	m, err := checkAnswer(t, st, "", answer, args)
	if err != nil {
		t.Fatal(err)
	}
	if got := m.MustHaves.Users; !got.Given() || got.Basis != spec.BasisDefaulted {
		t.Fatalf("users = %+v", got)
	}
	if m.MustHaves.CoreJourney.Given() {
		t.Fatalf("accept all gave the core journey: %+v", m.MustHaves.CoreJourney)
	}
	if !slices.ContainsFunc(m.Questions, func(q Question) bool { return q.MustHave == "core_journey" && len(q.Options) == len(journeyOptions) }) {
		t.Fatalf("the core journey was not asked again: %+v", m.Questions)
	}
}

func TestHelpMeChooseRecordsNothingAndAsksTheModelToExplainTheOptions(t *testing.T) {
	st := answeredState(ModeDaily, journeyQuestion())
	help := batchOf(journeyQuestion(), "Help me choose")
	st.Messages = append(st.Messages, message{From: "person", Turn: 2, Text: help})
	prompt := buildPrompt(st, loadedCatalogue{}, help, false, "", nil, false, nil, "")
	if !strings.Contains(prompt, "The person asked for help choosing") || !strings.Contains(prompt, "core_journey: "+journeyAsk) {
		t.Fatalf("the prompt does not ask for an explanation:\n%s", prompt)
	}

	args := journeyModel("Help me choose", func(a map[string]any) { a["questions"] = []any{askedJourney(journeyOptions)} })
	m, err := checkAnswer(t, st, "", help, args)
	if err != nil {
		t.Fatal(err)
	}
	if m.MustHaves.CoreJourney.Given() || len(m.Reasked) != 0 {
		t.Fatalf("help counted as an answer: %+v, reasked %v", m.MustHaves.CoreJourney, m.Reasked)
	}
	if !slices.ContainsFunc(m.Questions, func(q Question) bool { return q.MustHave == "core_journey" && len(q.Options) == len(journeyOptions) }) {
		t.Fatalf("the question was not kept: %+v", m.Questions)
	}

	st.Questions = m.Questions
	pick := journeyOptions[2].Value
	after, err := checkAnswer(t, st, "", batchOf(st.Questions[0], pick), journeyModel(pick))
	if err != nil {
		t.Fatal(err)
	}
	if got := after.MustHaves.CoreJourney; got.Basis != spec.BasisChose || got.Quote != pick {
		t.Fatalf("the pick after help = %+v", got)
	}
}

func TestADailyHandBackIsNotOfferedAsADecisionForProductDefiningQuestions(t *testing.T) {
	st := answeredState(ModeDaily, journeyQuestion())
	canDecide, hasSuggestions := conversationActions(st)
	if canDecide || hasSuggestions {
		t.Fatalf("daily mode offers to decide or accept a product-defining question: %v %v", canDecide, hasSuggestions)
	}
	st.Mode = ModeTechnical
	if _, hasSuggestions := conversationActions(st); !hasSuggestions {
		t.Fatal("technical mode lost Accept suggestions")
	}
}

func scriptedTurns(t *testing.T, prompts *[]string, turns ...map[string]any) func(omprpc.Spec) omprpc.Outcome {
	n := 0
	return func(model omprpc.Spec) omprpc.Outcome {
		if prompts != nil {
			*prompts = append(*prompts, model.Prompt)
		}
		if n >= len(turns) {
			t.Fatalf("session %d was not expected", n+1)
		}
		args := turns[n]
		n++
		if ok, reason, _ := model.OnCall(ToolName, args); !ok {
			t.Fatalf("turn %d rejected: %s", n, reason)
		}
		return omprpc.Outcome{Status: omprpc.StatusAccepted}
	}
}

func TestADailyHandBackKeepsTheGateClosedUntilThePersonPicksAnOption(t *testing.T) {
	home := recordtest.New(t)
	const req = "r-20261217-090000-gate"
	first := validTurnArgs(false)
	first["questions"] = []any{askedJourney(journeyOptions)}
	second := journeyModel("yes", func(a map[string]any) { a["questions"] = []any{askedJourney(journeyOptions)} })
	pick := journeyOptions[0].Value
	third := journeyModel(pick)
	opts := Options{Mode: ModeDaily, DirectSession: true, Session: scriptedTurns(t, nil, first, second, third)}

	if _, err := Start(home, req, "I want something fun, a game or a tracker, anything", opts); err != nil {
		t.Fatal(err)
	}
	asked, err := View(home, req)
	if err != nil || len(asked.Questions) != 1 || len(asked.Questions[0].Options) != 3 {
		t.Fatalf("first round: %+v, %v", asked.Questions, err)
	}

	res, err := Answer(home, req, batchOf(asked.Questions[0], "yes"), opts)
	if err != nil {
		t.Fatal(err)
	}
	gate, err := Gate(home, req)
	if err != nil || !gate.Open || !slices.Contains(gate.Missing, "core_journey") {
		t.Fatalf("a bare yes opened the gate: %+v, %v", gate, err)
	}
	view, _ := View(home, req)
	if view.MustHaves.CoreJourney.Given() || len(view.Questions) == 0 || view.Questions[0].MustHave != "core_journey" || len(view.Questions[0].Options) != 3 {
		t.Fatalf("the question was not asked again with its options: %+v", view.Questions)
	}
	if !strings.Contains(res.Message, "This one shapes the whole product: pick one, or say it in your own words.") {
		t.Fatalf("message:\n%s", res.Message)
	}

	if _, err := Answer(home, req, batchOf(view.Questions[0], pick), opts); err != nil {
		t.Fatal(err)
	}
	view, _ = View(home, req)
	if got := view.MustHaves.CoreJourney; got.Basis != spec.BasisChose || got.Quote != pick || len(got.Alternatives) != 2 {
		t.Fatalf("after the pick: %+v", got)
	}
}

func TestInTechnicalAndBusinessModeAHandBackIsAcceptedAsGivenButFlaggedDefaulted(t *testing.T) {
	for mode, topics := range map[Mode][]string{ModeTechnical: {"architecture", "performance", "testing"}, ModeBusiness: {"kpi", "stakeholders", "measurement"}} {
		t.Run(string(mode), func(t *testing.T) {
			home := recordtest.New(t)
			const req = "r-20261217-090000-hand"
			first := modeArgs(mode, true, topics...)
			first["questions"] = append(first["questions"].([]any), askedJourney(journeyOptions))
			opts := Options{Mode: mode, DirectSession: true, Session: scriptedTurns(t, nil, first, modeArgs(mode, false))}
			if _, err := Start(home, req, "I want something fun, a game or a tracker, anything", opts); err != nil {
				t.Fatal(err)
			}
			if _, err := Answer(home, req, "you decide", opts); err != nil {
				t.Fatal(err)
			}
			view, err := View(home, req)
			if err != nil {
				t.Fatal(err)
			}
			got := view.MustHaves.CoreJourney
			if !got.Given() || got.Basis != spec.BasisDefaulted || got.Text != journeyOptions[0].Value || got.Weighed() {
				t.Fatalf("core journey = %+v", got)
			}
		})
	}
}

func TestAnAcceptAllThatNeverMentionsAProductDefiningQuestionStillAsksItAgainWithItsOptions(t *testing.T) {
	users := Question{ID: "q1-2", MustHave: "users", Text: "Who uses it?", Recommended: "Just me"}
	st := answeredState(ModeDaily, journeyQuestion(), users)
	answer := "1. " + users.Text + "\nAnswer: Accept all suggestions"
	args := validTurnArgs(false)
	args["must_haves"] = map[string]any{"users": map[string]any{"text": "Just me", "quote": "Accept all suggestions"}}
	m, err := checkAnswer(t, st, "", answer, args)
	if err != nil {
		t.Fatal(err)
	}
	if m.MustHaves.CoreJourney.Given() || len(m.Reasked) != 0 {
		t.Fatalf("core journey = %+v, reasked %v", m.MustHaves.CoreJourney, m.Reasked)
	}
	if !slices.ContainsFunc(m.Questions, func(q Question) bool {
		return q.MustHave == "core_journey" && reflect.DeepEqual(q.Options, journeyOptions)
	}) {
		t.Fatalf("the unanswered question was dropped: %+v", m.Questions)
	}
}
