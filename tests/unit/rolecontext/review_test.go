package rolecontext_test

import (
	"os"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/record"
	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

const judgeFinding = "say how many posts the page shows"

// reviewHarness is the two-turn bakery conversation that ends ready, plus turns that send the same plan again.
func reviewHarness(t *testing.T, extraTurns int) *fakeHarness {
	t.Helper()
	ready := func() map[string]any {
		return args(t, turn1, withMustHaves(t, turn2Musts), set("message", "Thank you. The plan is ready for you to read."))
	}
	turns := [][]map[string]any{{args(t, turn1)}, {ready()}}
	for range extraTurns {
		turns = append(turns, []map[string]any{ready()})
	}
	return &fakeHarness{t: t, turns: turns}
}

func reviewOpts(f *fakeHarness, setting string) rolecontext.Options {
	o := f.opts("omp")
	o.Environ = os.Environ()
	if setting != "" {
		o.Environ = append(o.Environ, rolecontext.ReviewEnv+"="+setting)
	}
	return o
}

func reviewTurns(t *testing.T, h record.Home, f *fakeHarness, setting string) rolecontext.Result {
	t.Helper()
	if _, err := rolecontext.Start(h, "r-1", request, reviewOpts(f, setting)); err != nil {
		t.Fatal(err)
	}
	res, err := rolecontext.Answer(h, "r-1", answerText, reviewOpts(f, setting))
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestAFlaggedReadyPlanStaysConfirmableAndTheGapsGoToThePerson(t *testing.T) {
	h := newHome(t)
	f := reviewHarness(t, 0)
	f.judgeFails = 1
	res := reviewTurns(t, h, f, "")
	if !res.Ready {
		t.Fatalf("a plan the judge flagged is held in the default mode: %+v", res)
	}
	for _, want := range []string{"The plan is ready.", "found gaps that whoever builds it would have to guess at:", "List posts: " + judgeFinding, "Answer any of these in your own words", "Or confirm the plan as it is."} {
		if !strings.Contains(res.Message, want) {
			t.Errorf("message lacks %q:\n%s", want, res.Message)
		}
	}
	if strings.Contains(res.Message, "fix them") {
		t.Errorf("the note still invites the person to say \"fix them\":\n%s", res.Message)
	}
	g, err := rolecontext.Gate(h, "r-1")
	if err != nil || g.Open || len(g.Review) != 1 || !strings.Contains(g.Review[0], judgeFinding) {
		t.Fatalf("gate = %+v, %v", g, err)
	}
	reports, err := h.Reports("r-1")
	if err != nil {
		t.Fatal(err)
	}
	var gate *record.RoleReport
	for i := range reports {
		if reports[i].Step == "spec-gate-2" {
			gate = &reports[i]
		}
	}
	if gate == nil || gate.Verdict != record.Pass || len(gate.Findings) != 1 || gate.Findings[0].Severity != record.Note {
		t.Fatalf("the advisory review is not recorded as a pass with a note: %+v", gate)
	}
	if _, err := rolecontext.Confirm(h, "r-1", "Rosa", projectRepo(t, "staging")); err != nil {
		t.Fatalf("confirm of a flagged plan in the default mode: %v", err)
	}
}

func TestAFindingOnOneRequirementStatingTwoThingsIsNotRaised(t *testing.T) {
	h := newHome(t)
	f := reviewHarness(t, 0)
	f.judgeFails, f.judgeKind = 1, "singular"
	res := reviewTurns(t, h, f, "")
	if !res.Ready || strings.Contains(res.Message, "reviewer") {
		t.Fatalf("a singular finding reached the person: %+v", res)
	}
	g, err := rolecontext.Gate(h, "r-1")
	if err != nil || len(g.Review) != 0 {
		t.Fatalf("gate = %+v, %v", g, err)
	}
	if len(f.gatePrompts) != 1 || !strings.Contains(f.gatePrompts[0], "Do not judge `singular`") {
		t.Fatalf("the live review did not tell the judge to leave singular out: %q", f.gatePrompts)
	}
}

func TestTheFindingsTellTheCreatorToUseTheAnswerAndOnlyAskWhenAsked(t *testing.T) {
	h := newHome(t)
	f := reviewHarness(t, 1)
	f.judgeFails = 1
	reviewTurns(t, h, f, "")
	if _, err := rolecontext.Answer(h, "r-1", "Posts are listed newest first, ten to a page.", reviewOpts(f, "")); err != nil {
		t.Fatal(err)
	}
	p := f.specs[2].Prompt
	for _, want := range []string{"The person has been shown them and may answer some in their own words", "put their words in the draft", "The person asks you to close the gaps", "an `open_point` question with a recommended answer", "Ask at most 5 this turn", "do not split a requirement", "do not ask about it and do not guess", "Do not settle a finding yourself in `decided`"} {
		if !strings.Contains(p, want) {
			t.Errorf("the turn after the findings lacks %q:\n%s", want, p)
		}
	}
	if strings.Contains(p, "decide it out loud") {
		t.Errorf("the turn after the findings still tells the creator to decide for the person:\n%s", p)
	}
}

func TestAPlanThatPassesTheJudgeSaysNothingMore(t *testing.T) {
	h := newHome(t)
	f := reviewHarness(t, 0)
	res := reviewTurns(t, h, f, "")
	if strings.Contains(res.Message, "reviewer") || !res.Ready {
		t.Fatalf("a passing review changed the message or the gate: %+v", res)
	}
	if len(f.gate) != 1 {
		t.Fatalf("the judge ran %d times, want once on the ready turn only: %v", len(f.gate), f.gate)
	}
}

func TestBlockModeHoldsAFlaggedPlanAndHandsTheGapsToTheNextTurn(t *testing.T) {
	h := newHome(t)
	f := reviewHarness(t, 1)
	f.judgeFails = 1
	res := reviewTurns(t, h, f, "block")
	if res.Ready || !strings.Contains(res.Waiting, "a reviewer found gaps in the plan: List posts: "+judgeFinding) {
		t.Fatalf("block mode did not hold the flagged plan: %+v", res)
	}
	if strings.Contains(res.Message, "The plan is ready.") || !strings.Contains(res.Message, "so it is not ready yet") || strings.Contains(res.Message, "confirm the plan as it is") {
		t.Errorf("message:\n%s", res.Message)
	}
	if _, err := rolecontext.Confirm(h, "r-1", "Rosa", projectRepo(t, "staging")); err == nil || !strings.Contains(err.Error(), "a reviewer found gaps") {
		t.Fatalf("confirm of a held plan: %v", err)
	}
	if _, err := rolecontext.Answer(h, "r-1", "Newest first.", reviewOpts(f, "block")); err != nil {
		t.Fatal(err)
	}
	if p := f.specs[2].Prompt; !strings.Contains(p, "## A reviewer's findings on your last draft") || !strings.Contains(p, judgeFinding) {
		t.Fatalf("the turn after the findings does not show them:\n%s", p)
	}
}

func TestBlockModeNeverHoldsAPersonForMoreThanTwoFailingReviewsInARow(t *testing.T) {
	h := newHome(t)
	f := reviewHarness(t, 2)
	f.judgeFails = 1
	if res := reviewTurns(t, h, f, "block"); res.Ready {
		t.Fatalf("round 1 was not held: %+v", res)
	}
	res, err := rolecontext.Answer(h, "r-1", "Newest first.", reviewOpts(f, "block"))
	if err != nil || res.Ready {
		t.Fatalf("round 2 was not held: %+v, %v", res, err)
	}
	res, err = rolecontext.Answer(h, "r-1", "Newest first.", reviewOpts(f, "block"))
	if err != nil || !res.Ready || !strings.Contains(res.Message, "confirm the plan as it is") {
		t.Fatalf("round 3 still held the person: %+v, %v", res, err)
	}
	if len(f.gate) != 1 {
		t.Fatalf("the same plan was paid for %d times: %v", len(f.gate), f.gate)
	}
	if _, err := rolecontext.Confirm(h, "r-1", "Rosa", projectRepo(t, "staging")); err != nil {
		t.Fatalf("confirm after the cap: %v", err)
	}
}

func TestAJudgeThatCannotFinishNeverHoldsThePlan(t *testing.T) {
	for _, setting := range []string{"", "block"} {
		h := newHome(t)
		f := reviewHarness(t, 0)
		f.gateFailWith = "judge crashed"
		res := reviewTurns(t, h, f, setting)
		if !res.Ready || strings.Contains(res.Message, "reviewer") {
			t.Fatalf("mode %q: a judge that crashed held or changed the plan: %+v", setting, res)
		}
		reports, err := h.Reports("r-1")
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range reports {
			if strings.HasPrefix(r.Step, "spec-gate") && r.Verdict != record.Pass {
				t.Errorf("mode %q: the crashed review blocks the request graph: %+v", setting, r)
			}
		}
	}
}

func TestTheJudgeCanBeSwitchedOffAndAnUnknownSettingIsRefused(t *testing.T) {
	h := newHome(t)
	f := reviewHarness(t, 0)
	res := reviewTurns(t, h, f, "off")
	if !res.Ready || len(f.gate) != 0 {
		t.Fatalf("off still ran the judge: %+v, %v", res, f.gate)
	}
	_, err := rolecontext.Start(newHome(t), "r-2", request, reviewOpts(reviewHarness(t, 0), "sometimes"))
	if err == nil || !strings.Contains(err.Error(), "use off, warn or block") {
		t.Fatalf("an unknown setting: %v", err)
	}
}
