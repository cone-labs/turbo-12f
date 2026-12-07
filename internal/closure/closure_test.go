package closure

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/db/dbtest"
	"github.com/huyle-gradion/turbo-12f/internal/omprpc"
	"github.com/huyle-gradion/turbo-12f/internal/orchestrator"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/roles/strategist"
	"github.com/huyle-gradion/turbo-12f/internal/rules"
)

const req = "r-20261206-100000-abcd"

func runHome(t *testing.T) record.Home {
	t.Helper()
	h, err := record.Open(dbtest.New(t), filepath.Join(t.TempDir(), "home"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.Create(req, map[string]any{"project": "shop"}); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.AppendTasks(h, req, []strategist.Task{{ID: "t1", Type: "feature", Title: "Checkout form"}}); err != nil {
		t.Fatal(err)
	}
	for _, e := range []record.Event{
		{Type: record.EvConfirmed},
		{Lane: "t1", Step: orchestrator.Engineer, Type: orchestrator.EvSendBack, Detail: map[string]any{"from": "qc", "to": "engineer", "kind": "fix-attempt", "resume": "unit test checkout_total fails"}},
		{Lane: "t1", Step: "qc", Type: record.EvProblem, Detail: map[string]any{"reason": "the price API key is missing"}},
		{Lane: "t1", Step: orchestrator.Engineer, Type: record.EvAnswer, Detail: map[string]any{"text": "use the sandbox key", "by": "ann@example.com"}},
		{Lane: "t1", Role: "orchestrator", Step: "merge", Type: record.EvMerged},
	} {
		if _, err := h.Append(req, e); err != nil {
			t.Fatal(err)
		}
	}
	return h
}

func args(t *testing.T, raw string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestRunValidatesStoresReportAndDedupesRules(t *testing.T) {
	ctx := context.Background()
	h := runHome(t)
	if _, err := rules.Put(ctx, h.DB, rules.Rule{ID: "rule-old", Scope: rules.ScopeProject, ScopeID: "shop", Title: "Keep the sandbox key in .env", Description: "x", Severity: rules.SeverityAdvisory}, db.Absent); err != nil {
		t.Fatal(err)
	}
	noFailures := `{"summary": "Built checkout.", "went_well": ["merged"], "failures": [], "improvements": [], "project_rules": [], "factory_lessons": []}`
	good := `{
		"summary": "Built the checkout form; one fix round and one block on a missing key.",
		"went_well": ["the lane merged after one fix"],
		"failures": [{"what": "QC failed checkout_total", "how_overcome": "engineer fixed it after a send-back"}],
		"improvements": ["ask for API keys before the run"],
		"project_rules": [
			{"title": "keep the sandbox key in .env.", "description": "duplicate of a known rule"},
			{"title": "Ask for third-party keys up front", "description": "The run blocked on a missing price API key."}
		],
		"factory_lessons": [{"title": "Context creator asks for keys", "description": "Keys block runs mid-way."}]
	}`
	var rejections []string
	var prompt string
	session := func(spec omprpc.Spec) omprpc.Outcome {
		prompt = spec.Prompt
		for _, call := range []map[string]any{args(t, noFailures), args(t, good)} {
			ok, msg, final := spec.OnCall(ToolName, call)
			if !ok {
				rejections = append(rejections, msg)
				continue
			}
			if final {
				return omprpc.Outcome{Status: omprpc.StatusAccepted, Turns: 2}
			}
		}
		return omprpc.Outcome{Status: omprpc.StatusRejected}
	}
	now := func() time.Time { return time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC) }
	res, err := Run(h, req, Options{Project: "shop", Harness: "omp", Model: "fake", Session: session, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if len(rejections) != 1 || !strings.Contains(rejections[0], "failures") {
		t.Fatalf("a hard run without failures must be refused, got %q", rejections)
	}
	for _, want := range []string{"Checkout form", "unit test checkout_total fails", "the price API key is missing", "answered: use the sandbox key", "Keep the sandbox key in .env"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt lacks %q:\n%s", want, prompt)
		}
	}

	stored, ok, err := Load(ctx, h.DB, req)
	if err != nil || !ok {
		t.Fatalf("Load = %v, %v", ok, err)
	}
	if stored.Summary != res.Report.Summary || len(stored.FactoryLessons) != 1 || len(stored.ProjectRules) != 2 || stored.Project != "shop" {
		t.Fatalf("stored report = %+v", stored)
	}

	if len(res.RulesAdded) != 1 {
		t.Fatalf("rules added = %+v, want only the new one", res.RulesAdded)
	}
	list, err := rules.List(ctx, h.DB, rules.ScopeProject, "shop")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("project rules = %+v, want the old one and one new", list)
	}
	added := res.RulesAdded[0]
	if added.Title != "Ask for third-party keys up front" || !added.Enabled || added.Severity != rules.SeverityAdvisory || added.SourceProposal != "closure:"+req {
		t.Fatalf("added rule = %+v", added)
	}

	events, err := h.Events(req)
	if err != nil {
		t.Fatal(err)
	}
	closures := 0
	for _, e := range events {
		if e.Type == EvClosure {
			closures++
		}
	}
	if closures != 1 {
		t.Fatalf("closure events = %d, want 1", closures)
	}

	again, err := Run(h, req, Options{Project: "shop", Harness: "omp", Session: session, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if len(again.RulesAdded) != 0 {
		t.Fatalf("a rerun must not duplicate rules, added %+v", again.RulesAdded)
	}
}

func TestCheckAnswerRefusesBadItems(t *testing.T) {
	long := strings.Repeat("x", rules.MaxTitleLen+1)
	raw := `{"summary": "s", "went_well": [], "failures": [], "improvements": [],
		"project_rules": [{"title": "Same", "description": "a"}, {"title": " same ", "description": "b"}],
		"factory_lessons": [{"title": "` + long + `", "description": "c"}]}`
	if _, problem := checkAnswer(ToolName, args(t, raw), Facts{}); !strings.Contains(problem, "repeats an earlier title") || !strings.Contains(problem, "longer than") {
		t.Fatalf("problem = %q", problem)
	}
	if _, problem := checkAnswer("other", args(t, raw), Facts{}); !strings.Contains(problem, "the only answer") {
		t.Fatalf("wrong tool problem = %q", problem)
	}
	if _, problem := checkAnswer(ToolName, map[string]any{"summary": "s"}, Facts{}); !strings.Contains(problem, "schema") {
		t.Fatalf("schema problem = %q", problem)
	}
}
