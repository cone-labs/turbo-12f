package rolecontext

import (
	"slices"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/omprpc"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/record/recordtest"
)

func TestParseMode(t *testing.T) {
	for in, want := range map[string]Mode{"": ModeDaily, "daily": ModeDaily, " Technical ": ModeTechnical, "BUSINESS": ModeBusiness} {
		if got, err := ParseMode(in); err != nil || got != want {
			t.Errorf("ParseMode(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if got, err := ParseMode("expert"); err == nil || got != ModeDaily {
		t.Fatalf("ParseMode(expert) = %q, %v; want daily and an error", got, err)
	}
}

// modeTurn answers one turn with args and keeps the instructions and the turn prompt the model saw.
func modeTurn(t *testing.T, args map[string]any, prompt *string) func(omprpc.Spec) omprpc.Outcome {
	return func(model omprpc.Spec) omprpc.Outcome {
		*prompt = model.SystemPrompt + "\n" + model.Prompt
		if ok, reason, _ := model.OnCall(ToolName, args); !ok {
			t.Fatalf("turn rejected: %s", reason)
		}
		return omprpc.Outcome{Status: omprpc.StatusAccepted}
	}
}

func TestModeIsKeptSwitchedAndShapesThePrompt(t *testing.T) {
	home := recordtest.New(t)
	const req = "r-20261206-090000-mode"
	var prompt string
	if _, err := Start(home, req, "build a calm planner app", Options{Mode: ModeTechnical, DirectSession: true, Session: modeTurn(t, validTurnArgs(false), &prompt)}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(prompt, "## Mode: technical") || !strings.Contains(prompt, "p95") {
		t.Fatalf("first turn prompt lacks the technical mode section:\n%s", prompt)
	}
	steps := []struct {
		name      string
		mode      Mode
		requested Mode
		want      Mode
		section   string
	}{
		{name: "an answer without a mode keeps it", want: ModeTechnical, section: "p95"},
		{name: "a queued switch applies on the next turn", requested: ModeBusiness, want: ModeBusiness, section: "KPIs with targets"},
		{name: "an answer with a mode switches it", mode: ModeDaily, want: ModeDaily, section: "fewest questions"},
		{name: "a queued switch is used once", want: ModeDaily, section: "fewest questions"},
	}
	for _, step := range steps {
		if step.requested != "" {
			if err := RequestMode(home, req, step.requested, "alice@example.com"); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := Answer(home, req, "yes", Options{Mode: step.mode, DirectSession: true, Session: modeTurn(t, validTurnArgs(false), &prompt)}); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		view, err := View(home, req)
		if err != nil {
			t.Fatal(err)
		}
		if view.Mode != step.want {
			t.Fatalf("%s: mode %q, want %q", step.name, view.Mode, step.want)
		}
		if strings.Count(prompt, "## Mode: "+string(step.want)) != 2 || strings.Count(prompt, "## Mode: ") != 2 || !strings.Contains(prompt, step.section) {
			t.Fatalf("%s: prompt lacks the %s mode section", step.name, step.want)
		}
	}
	if _, err := Answer(home, req, "yes", Options{Mode: "expert", DirectSession: true}); err == nil {
		t.Fatal("an unknown mode was accepted")
	}
}

func TestCheckAcceptsToolNamesInQuestionsOnlyInTechnicalMode(t *testing.T) {
	args := validTurnArgs(false)
	args["questions"] = []any{map[string]any{
		"must_have": OpenPoint, "text": "Which framework renders the pages?", "kind": "single_choice", "recommended": "React with server rendering",
		"options": []any{
			map[string]any{"label": "React", "value": "React with server rendering", "outcome": "react-ssr", "recommended": true},
			map[string]any{"label": "Svelte", "value": "Svelte with static pages", "outcome": "svelte-static"},
			map[string]any{"label": "Plain pages", "value": "Hand-written HTML pages with no framework", "outcome": "no-framework"},
		},
	}}
	for _, mode := range []Mode{"", ModeDaily, ModeBusiness, ModeTechnical} {
		st := &state{Mode: mode, Turns: 1, Messages: []message{{From: "person", Turn: 1, Text: "build a calm planner app"}}}
		_, err := check(loadedCatalogue{}, turnCheckInput{State: st, Words: "build a calm planner app", Request: "planner"}, args)
		if mode == ModeTechnical && err != nil {
			t.Fatalf("technical mode refused a tool name: %v", err)
		}
		if mode != ModeTechnical && (err == nil || !strings.Contains(err.Error(), "technical tool")) {
			t.Fatalf("mode %q: want the tool-name refusal, got %v", mode, err)
		}
	}
}

func TestDecidedBecomesOneChangeableDecisionPerConcernAcrossTurns(t *testing.T) {
	home := recordtest.New(t)
	const req = "r-20261206-090000-dcde"
	const storage = "Where are the tasks kept?"
	decided := func(entries ...map[string]any) map[string]any {
		args := validTurnArgs(false)
		list := make([]any, len(entries))
		for i, e := range entries {
			list[i] = e
		}
		args["decided"] = list
		rq := args["change"].(map[string]any)["capabilities"].([]any)[0].(map[string]any)["requirements"].([]any)[0].(map[string]any)
		rq["source"], rq["decision"] = "decided for you", strings.ToLower(storage)
		delete(rq, "turn")
		return args
	}
	device := map[string]any{"area": "data", "concern": storage, "decision": "On this device only", "why": "You did not mention sharing.", "options": []any{"In an account", "on this device only"}}
	sorting := map[string]any{"area": "ui", "concern": "How is the list ordered?", "decision": "Newest first", "why": "New tasks matter most."}
	account := map[string]any{"area": "data", "concern": "where are the tasks kept", "decision": "In an account", "why": "You asked to use it on two phones."}

	var prompt string
	res, err := Start(home, req, "build a calm planner app", Options{DirectSession: true, Session: modeTurn(t, decided(device), &prompt)})
	if err != nil {
		t.Fatal(err)
	}
	id := contextDecisionID(storage)
	if !slices.Contains(res.Decisions, id) || !strings.Contains(res.Plain, "On this device only") {
		t.Fatalf("first turn: decisions %v, plain view:\n%s", res.Decisions, res.Plain)
	}
	if _, err := Answer(home, req, "yes", Options{DirectSession: true, Session: modeTurn(t, decided(device, sorting), &prompt)}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(prompt, storage+" → On this device only") {
		t.Fatalf("the second turn prompt does not show the earlier decision:\n%s", prompt)
	}
	res, err = Answer(home, req, "I want it on two phones", Options{DirectSession: true, Session: modeTurn(t, decided(account), &prompt)})
	if err != nil {
		t.Fatal(err)
	}

	if want := []string{id, contextDecisionID("How is the list ordered?")}; !slices.Equal(res.Decisions, want) {
		t.Fatalf("result decisions %v, want %v", res.Decisions, want)
	}
	ds, err := home.Decisions(req)
	if err != nil {
		t.Fatal(err)
	}
	var mine []record.Decision
	for _, d := range ds {
		if d.Kind == ContextDecisionKind {
			mine = append(mine, d)
		}
	}
	if len(mine) != 2 || mine[0].ID != id || mine[0].Choice != "In an account" || mine[0].Question != "where are the tasks kept" ||
		!mine[0].DecidedForYou || !mine[0].Changeable || mine[0].By != factoryBy || mine[1].Choice != "Newest first" {
		t.Fatalf("context decisions: %+v", mine)
	}
	view, err := View(home, req)
	if err != nil {
		t.Fatal(err)
	}
	r := view.Draft.Capabilities[0].Requirements[0]
	if r.Decision != id || !strings.Contains(view.Plain, "In an account") || strings.Contains(view.Plain, "On this device only") {
		t.Fatalf("draft decision %q, plain view:\n%s", r.Decision, view.Plain)
	}
}

func TestDecidedRefusesARepeatedConcernAndACatalogueEntry(t *testing.T) {
	cat, err := loadCatalogue(Options{ProjectType: DefaultProjectType})
	if err != nil {
		t.Fatal(err)
	}
	entry := map[string]any{"area": "ui", "concern": "How is the list ordered?", "decision": "Newest first", "why": "New tasks matter most."}
	for name, tc := range map[string]struct {
		decided []any
		want    string
	}{
		"repeated concern": {decided: []any{entry, map[string]any{"area": "ui", "concern": "how is the list ordered", "decision": "Oldest first", "why": "x"}}, want: "appears twice"},
		"catalogue entry":  {decided: []any{map[string]any{"area": "ui", "concern": cat.Defaults[0].Question, "decision": "x", "why": "y"}}, want: "defaults_used"},
	} {
		args := validTurnArgs(false)
		args["decided"] = tc.decided
		st := &state{Turns: 1, Messages: []message{{From: "person", Turn: 1, Text: "build a calm planner app"}}}
		if _, err := check(cat, turnCheckInput{State: st, Words: "build a calm planner app", Request: "planner"}, args); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: want %q, got %v", name, tc.want, err)
		}
	}
}
