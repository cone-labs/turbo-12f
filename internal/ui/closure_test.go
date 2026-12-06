package ui

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/closure"
	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/rules"
)

func TestClosureReportAndPromote(t *testing.T) {
	h := newRulesTestHarness(t)
	ctx := context.Background()
	const id = "r-20261206-110000-beef"
	if _, err := h.srv.Home.Create(id, map[string]any{"project": "shop", "opened_by": "person:dev@example.com"}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.srv.Home.DB.PutDoc(ctx, "context-state", id, map[string]any{"project": map[string]any{"name": "shop"}}, db.Any); err != nil {
		t.Fatal(err)
	}
	base := "/api/c/" + id + "/closure"
	if rec := h.do(http.MethodGet, base, h.opCookie, nil); rec.Code != http.StatusNotFound {
		t.Fatalf("no report: status %d, want 404: %s", rec.Code, rec.Body)
	}
	rep := closure.Report{Request: id, Project: "shop", Answer: closure.Answer{
		Summary: "Built checkout.", WentWell: []string{"merged"}, Failures: []closure.Failure{{What: "qc", HowOvercome: "fixed"}}, Improvements: []string{},
		ProjectRules:   []closure.Item{{Title: "Ask for keys up front", Description: "The run blocked on a key."}},
		FactoryLessons: []closure.Item{{Title: "Context creator asks for keys", Description: "Keys block runs."}},
	}}
	if _, err := h.srv.Home.DB.PutDoc(ctx, closure.DocKind, id, rep, db.Any); err != nil {
		t.Fatal(err)
	}

	var page map[string]any
	rec := h.do(http.MethodGet, base, h.opCookie, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET closure: %d %s", rec.Code, rec.Body)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"summary", "went_well", "failures", "improvements", "project_rules", "factory_lessons", "can_promote"} {
		if _, ok := page[k]; !ok {
			t.Fatalf("closure page lacks %q: %s", k, rec.Body)
		}
	}
	if page["can_promote"] != true {
		t.Fatalf("a team admin can promote: %s", rec.Body)
	}
	rec = h.do(http.MethodGet, base, h.devCookie, nil)
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &page) != nil || page["can_promote"] != false {
		t.Fatalf("a team developer reads but cannot promote: %d %s", rec.Code, rec.Body)
	}

	promote := base + "/promote"
	lesson := map[string]any{"kind": "factory_lesson", "title": "Context creator asks for keys"}
	if rec := h.do(http.MethodPost, promote, h.devCookie, lesson); rec.Code != http.StatusForbidden {
		t.Fatalf("developer promote: %d, want 403", rec.Code)
	}
	if rec := h.do(http.MethodPost, promote, h.cliCookie, lesson); rec.Code != http.StatusForbidden && rec.Code != http.StatusNotFound {
		t.Fatalf("client promote: %d, want 403 or 404", rec.Code)
	}
	if rec := h.do(http.MethodPost, promote, h.opCookie, map[string]any{"kind": "nope", "title": "x"}); rec.Code != http.StatusBadRequest {
		t.Fatalf("promote with a bad kind: %d, want 400", rec.Code)
	}
	// The tile was loaded before the report was rewritten: the title it shows is gone, so nothing is saved.
	for _, gone := range []map[string]any{{"kind": "factory_lesson", "title": "A lesson from an older report"}, {"kind": "project_rule"}} {
		if rec := h.do(http.MethodPost, promote, h.opCookie, gone); rec.Code != http.StatusConflict {
			t.Fatalf("promote %v: %d, want 409", gone, rec.Code)
		}
	}
	rec = h.do(http.MethodPost, promote, h.opCookie, map[string]any{"kind": "factory_lesson", "title": "context creator asks for keys."})
	if rec.Code != http.StatusCreated {
		t.Fatalf("admin promote: %d %s", rec.Code, rec.Body)
	}
	list, err := rules.List(ctx, h.srv.Home.DB, rules.ScopeTeam, "bakery")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Title != "Context creator asks for keys" || !list[0].Enabled || list[0].SourceProposal != "closure:"+id || list[0].CreatedBy != h.opEmail {
		t.Fatalf("team rules = %+v", list)
	}
	if rec := h.do(http.MethodPost, promote, h.opCookie, lesson); rec.Code != http.StatusConflict {
		t.Fatalf("second promote: %d, want 409", rec.Code)
	}
}
