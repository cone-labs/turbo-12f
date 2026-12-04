package ui

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/access"
	"github.com/huyle-gradion/turbo-12f/internal/db/dbtest"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/roles/deslop"
	"github.com/huyle-gradion/turbo-12f/internal/rollup"
)

type rulesTestHarness struct {
	t         *testing.T
	srv       *Server
	handler   http.Handler
	opCookie  string
	devCookie string
	cliCookie string
	opEmail   string
}

func newRulesTestHarness(t *testing.T) *rulesTestHarness {
	t.Helper()
	prevDiscover := discoverProjects
	t.Cleanup(func() { discoverProjects = prevDiscover })
	discoverProjects = func(*Server) (map[string]string, error) {
		return map[string]string{
			"shop":  "/tmp/shop",
			"other": "/tmp/other",
		}, nil
	}

	h, err := record.Open(dbtest.New(t), filepath.Join(t.TempDir(), "home"))
	if err != nil {
		t.Fatal(err)
	}
	if err := h.RegisterProject(record.ConnectedProject{Name: "shop", RepoDir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	if err := h.RegisterProject(record.ConnectedProject{Name: "other", RepoDir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	acc := access.Store{DB: h.DB, Now: func() time.Time { return now }}
	boot, err := acc.Bootstrap()
	if err != nil {
		t.Fatal(err)
	}
	opSess, op, err := acc.Redeem(boot, "op@example.com", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := acc.CreateTeam(op, "bakery", "Bakery", "Bakery team"); err != nil {
		t.Fatal(err)
	}
	if _, err := acc.CreateTeam(op, "other-team", "Other Team", "Other"); err != nil {
		t.Fatal(err)
	}
	if err := acc.AssignProjectToTeam(op, "shop", "bakery"); err != nil {
		t.Fatal(err)
	}
	if err := acc.AssignProjectToTeam(op, "other", "other-team"); err != nil {
		t.Fatal(err)
	}

	devInv, err := acc.Invite(op, "shop", "dev@example.com", access.TeamDeveloper, access.InviteOptions{})
	if err != nil {
		t.Fatal(err)
	}
	devSess, dev, err := acc.Redeem(devInv, "dev@example.com", "")
	if err != nil {
		t.Fatal(err)
	}
	_, teamInv, err := acc.InviteTeamMember(op, "bakery", dev.Email, access.TeamDeveloper, access.InviteOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := acc.RespondToTeamInvite(dev, "bakery", teamInv.ID, true); err != nil {
		t.Fatal(err)
	}

	cliInv, err := acc.Invite(op, "shop", "client@example.com", access.TeamClient, access.InviteOptions{})
	if err != nil {
		t.Fatal(err)
	}
	cliSess, cli, err := acc.Redeem(cliInv, "client@example.com", "")
	if err != nil {
		t.Fatal(err)
	}
	_, cliTeamInv, err := acc.InviteTeamMember(op, "bakery", cli.Email, access.TeamClient, access.InviteOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := acc.RespondToTeamInvite(cli, "bakery", cliTeamInv.ID, true); err != nil {
		t.Fatal(err)
	}

	var log strings.Builder
	srv := &Server{Home: h, Access: acc, BaseURL: "http://t12.test", Log: &log}
	return &rulesTestHarness{
		t:         t,
		srv:       srv,
		handler:   srv.Handler(),
		opCookie:  opSess,
		devCookie: devSess,
		cliCookie: cliSess,
		opEmail:   op.Email,
	}
}

func (h *rulesTestHarness) do(method, path, sess string, body any) *httptest.ResponseRecorder {
	h.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			h.t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, "http://t12.test"+path, &buf)
	req.Header.Set("Origin", "http://t12.test")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if sess != "" {
		req.AddCookie(&http.Cookie{Name: CookieName, Value: sess})
		if isWriteMethod(method) {
			req.Header.Set("X-CSRF-Token", csrf(sess))
		}
	}
	rec := httptest.NewRecorder()
	h.handler.ServeHTTP(rec, req)
	return rec
}

func TestScopedRulesCRUDAndInheritance(t *testing.T) {
	h := newRulesTestHarness(t)

	// Create two team rules on bakery.
	r1Rec := h.do(http.MethodPost, "/api/t/bakery/rules", h.opCookie, map[string]any{
		"title":       "No raw SQL",
		"description": "Always use parameterized queries.",
		"severity":    "blocking",
	})
	if r1Rec.Code != http.StatusCreated {
		t.Fatalf("POST team rule 1: %d %s", r1Rec.Code, r1Rec.Body.String())
	}
	var r1 scopedRule
	if err := json.Unmarshal(r1Rec.Body.Bytes(), &r1); err != nil {
		t.Fatal(err)
	}
	if r1.Scope != ruleScopeTeam || r1.ScopeID != "bakery" || !r1.Enabled || r1.CreatedBy != h.opEmail || r1.UpdatedBy != h.opEmail {
		t.Fatalf("unexpected created team rule: %+v", r1)
	}

	r2Rec := h.do(http.MethodPost, "/api/t/bakery/rules", h.opCookie, map[string]any{
		"title":       "Prefer small PRs",
		"description": "Keep diffs focused on one feature.",
	})
	if r2Rec.Code != http.StatusCreated {
		t.Fatalf("POST team rule 2: %d %s", r2Rec.Code, r2Rec.Body.String())
	}
	var r2 scopedRule
	if err := json.Unmarshal(r2Rec.Body.Bytes(), &r2); err != nil {
		t.Fatal(err)
	}
	if r2.Severity != ruleSeverityAdvisory {
		t.Fatalf("default severity = %q, want advisory", r2.Severity)
	}

	// Update team rule 1.
	patchRec := h.do(http.MethodPatch, "/api/t/bakery/rules/"+r1.ID, h.opCookie, map[string]any{
		"title":   "No raw SQL anywhere",
		"enabled": false,
	})
	if patchRec.Code != http.StatusOK {
		t.Fatalf("PATCH team rule 1: %d %s", patchRec.Code, patchRec.Body.String())
	}
	var r1Updated scopedRule
	if err := json.Unmarshal(patchRec.Body.Bytes(), &r1Updated); err != nil {
		t.Fatal(err)
	}
	if r1Updated.Title != "No raw SQL anywhere" || r1Updated.Enabled {
		t.Fatalf("patched team rule = %+v", r1Updated)
	}

	// Create one project rule on shop.
	p1Rec := h.do(http.MethodPost, "/api/p/shop/rules", h.opCookie, map[string]any{
		"title":       "Check checkout latency",
		"description": "Keep checkout handler p95 under 200ms.",
		"severity":    "blocking",
	})
	if p1Rec.Code != http.StatusCreated {
		t.Fatalf("POST project rule: %d %s", p1Rec.Code, p1Rec.Body.String())
	}
	var p1 scopedRule
	if err := json.Unmarshal(p1Rec.Body.Bytes(), &p1); err != nil {
		t.Fatal(err)
	}

	// Non-client project member reads GET /api/p/shop/rules and sees inherited team rules + project rule.
	getProj := h.do(http.MethodGet, "/api/p/shop/rules", h.devCookie, nil)
	if getProj.Code != http.StatusOK {
		t.Fatalf("GET project rules as dev: %d %s", getProj.Code, getProj.Body.String())
	}
	var projResp projectRulesPage
	if err := json.Unmarshal(getProj.Body.Bytes(), &projResp); err != nil {
		t.Fatal(err)
	}
	if projResp.CanManage {
		t.Fatalf("dev should not have canManage=true")
	}
	if projResp.TeamSlug != "bakery" || len(projResp.InheritedRules) != 2 || len(projResp.Rules) != 1 {
		t.Fatalf("unexpected project rules response: %+v", projResp)
	}

	// Delete project rule and confirm it disappears.
	delProj := h.do(http.MethodDelete, "/api/p/shop/rules/"+p1.ID, h.opCookie, nil)
	if delProj.Code != http.StatusOK {
		t.Fatalf("DELETE project rule: %d %s", delProj.Code, delProj.Body.String())
	}
	getProjAfter := h.do(http.MethodGet, "/api/p/shop/rules", h.opCookie, nil)
	if err := json.Unmarshal(getProjAfter.Body.Bytes(), &projResp); err != nil {
		t.Fatal(err)
	}
	if len(projResp.Rules) != 0 {
		t.Fatalf("expected 0 project rules after delete, got %d", len(projResp.Rules))
	}

	// Delete team rule 2 and confirm 1 remains.
	delTeam := h.do(http.MethodDelete, "/api/t/bakery/rules/"+r2.ID, h.opCookie, nil)
	if delTeam.Code != http.StatusOK {
		t.Fatalf("DELETE team rule: %d %s", delTeam.Code, delTeam.Body.String())
	}
	getTeamAfter := h.do(http.MethodGet, "/api/t/bakery/rules", h.opCookie, nil)
	var teamResp teamRulesPage
	if err := json.Unmarshal(getTeamAfter.Body.Bytes(), &teamResp); err != nil {
		t.Fatal(err)
	}
	if len(teamResp.Rules) != 1 || teamResp.Rules[0].ID != r1.ID {
		t.Fatalf("unexpected team rules after delete: %+v", teamResp.Rules)
	}
}

func TestScopedRulesPermissionsValidationAndCrossScope(t *testing.T) {
	h := newRulesTestHarness(t)

	// Seed one rule in bakery and one in other-team.
	seed := h.do(http.MethodPost, "/api/t/bakery/rules", h.opCookie, map[string]any{
		"title":       "Bakery rule",
		"description": "Only in bakery.",
	})
	if seed.Code != http.StatusCreated {
		t.Fatalf("seed bakery rule: %d %s", seed.Code, seed.Body.String())
	}
	var bakeryRule scopedRule
	if err := json.Unmarshal(seed.Body.Bytes(), &bakeryRule); err != nil {
		t.Fatal(err)
	}

	// Permissions: dev (non-admin) cannot mutate team or project rules.
	if rec := h.do(http.MethodPost, "/api/t/bakery/rules", h.devCookie, map[string]any{"title": "X", "description": "Y"}); rec.Code != http.StatusForbidden {
		t.Fatalf("dev POST team rule = %d, want 403", rec.Code)
	}
	if rec := h.do(http.MethodPatch, "/api/t/bakery/rules/"+bakeryRule.ID, h.devCookie, map[string]any{"enabled": false}); rec.Code != http.StatusForbidden {
		t.Fatalf("dev PATCH team rule = %d, want 403", rec.Code)
	}
	if rec := h.do(http.MethodDelete, "/api/t/bakery/rules/"+bakeryRule.ID, h.devCookie, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("dev DELETE team rule = %d, want 403", rec.Code)
	}
	if rec := h.do(http.MethodPost, "/api/p/shop/rules", h.devCookie, map[string]any{"title": "X", "description": "Y"}); rec.Code != http.StatusForbidden {
		t.Fatalf("dev POST project rule = %d, want 403", rec.Code)
	}

	// Client cannot read GET /api/p/shop/rules or GET /api/t/bakery/rules.
	if rec := h.do(http.MethodGet, "/api/p/shop/rules", h.cliCookie, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("client GET project rules = %d, want 403", rec.Code)
	}
	if rec := h.do(http.MethodGet, "/api/t/bakery/rules", h.cliCookie, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("client GET team rules = %d, want 403", rec.Code)
	}

	// Validation: empty title, empty description, invalid severity -> 400.
	badPayloads := []map[string]any{
		{"title": "   ", "description": "Valid desc", "severity": "advisory"},
		{"title": "Valid title", "description": "", "severity": "advisory"},
		{"title": "Valid title", "description": "Valid desc", "severity": "critical"},
	}
	for _, p := range badPayloads {
		if rec := h.do(http.MethodPost, "/api/t/bakery/rules", h.opCookie, p); rec.Code != http.StatusBadRequest {
			t.Fatalf("POST invalid payload %v = %d, want 400", p, rec.Code)
		}
	}
	if rec := h.do(http.MethodPatch, "/api/t/bakery/rules/"+bakeryRule.ID, h.opCookie, map[string]any{"severity": "nope"}); rec.Code != http.StatusBadRequest {
		t.Fatalf("PATCH invalid severity = %d, want 400", rec.Code)
	}

	// Edge: non-existent ID or cross-scope ID returns 404 and leaves bakeryRule intact.
	if rec := h.do(http.MethodPatch, "/api/t/bakery/rules/rule-doesnotexist", h.opCookie, map[string]any{"enabled": false}); rec.Code != http.StatusNotFound {
		t.Fatalf("PATCH missing id = %d, want 404", rec.Code)
	}
	if rec := h.do(http.MethodDelete, "/api/t/other-team/rules/"+bakeryRule.ID, h.opCookie, nil); rec.Code != http.StatusNotFound {
		t.Fatalf("DELETE cross-team id = %d, want 404", rec.Code)
	}
	if rec := h.do(http.MethodPatch, "/api/p/shop/rules/"+bakeryRule.ID, h.opCookie, map[string]any{"enabled": false}); rec.Code != http.StatusNotFound {
		t.Fatalf("PATCH cross-scope (team id on project) = %d, want 404", rec.Code)
	}

	// Verify bakeryRule is still intact.
	getTeam := h.do(http.MethodGet, "/api/t/bakery/rules", h.opCookie, nil)
	var teamResp teamRulesPage
	if err := json.Unmarshal(getTeam.Body.Bytes(), &teamResp); err != nil {
		t.Fatal(err)
	}
	if len(teamResp.Rules) != 1 || !teamResp.Rules[0].Enabled || teamResp.Rules[0].Title != "Bakery rule" {
		t.Fatalf("bakery rule mutated unexpectedly: %+v", teamResp.Rules)
	}
}

func TestScopedRulesPatchRejectsOverlappingWrites(t *testing.T) {
	for _, method := range []string{http.MethodPatch, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			h := newRulesTestHarness(t)
			const base = "/api/t/bakery/rules"
			created := h.do(http.MethodPost, base, h.opCookie, map[string]string{
				"title": "Original title", "description": "Keep it short.",
			})
			if created.Code != http.StatusCreated {
				t.Fatalf("create rule: %d %s", created.Code, created.Body)
			}
			var rule scopedRule
			if err := json.Unmarshal(created.Body.Bytes(), &rule); err != nil {
				t.Fatal(err)
			}
			path := base + "/" + rule.ID
			now := h.srv.Access.Now()
			clockCalls := 0
			var winner *httptest.ResponseRecorder
			h.srv.Access.Now = func() time.Time {
				clockCalls++
				// Session and team scope use the clock before PATCH reads and stamps the rule.
				if clockCalls == 3 {
					if method == http.MethodPatch {
						winner = h.do(method, path, h.opCookie, map[string]bool{"enabled": false})
					} else {
						winner = h.do(method, path, h.opCookie, nil)
					}
				}
				return now
			}
			stale := h.do(http.MethodPatch, path, h.opCookie, map[string]string{"title": "Stale edit"})
			if winner == nil || winner.Code != http.StatusOK {
				t.Fatalf("interleaved %s did not succeed: %+v", method, winner)
			}
			if stale.Code != http.StatusConflict {
				t.Errorf("stale PATCH = %d, want 409: %s", stale.Code, stale.Body)
			}
			list := h.do(http.MethodGet, base, h.opCookie, nil)
			var page teamRulesPage
			if list.Code != http.StatusOK {
				t.Fatalf("list rules: %d %s", list.Code, list.Body)
			}
			if err := json.Unmarshal(list.Body.Bytes(), &page); err != nil {
				t.Fatal(err)
			}
			if method == http.MethodDelete {
				if len(page.Rules) != 0 {
					t.Errorf("a stale PATCH recreated the deleted rule: %+v", page.Rules)
				}
			} else if len(page.Rules) != 1 || page.Rules[0].Enabled || page.Rules[0].Title != rule.Title {
				t.Errorf("a stale PATCH overwrote the winning change: %+v", page.Rules)
			}
		})
	}
}

func TestRejectRuleSuggestion(t *testing.T) {
	h := newRulesTestHarness(t)
	const name = "guardrail-promote-blocking-no-console"
	if err := deslop.SaveGuardrailProposal(h.srv.Home, name, deslop.GuardrailProposal{
		Name:   name,
		Rule:   "no-console",
		Action: deslop.ActionPromote,
		Status: deslop.StatusProposed,
	}); err != nil {
		t.Fatal(err)
	}
	path := "/api/p/shop/rule-suggestions/" + name + "/reject"

	if rec := h.do(http.MethodPost, path, h.devCookie, map[string]string{"why": "not needed"}); rec.Code != http.StatusForbidden {
		t.Fatalf("dev reject = %d, want 403", rec.Code)
	}
	if rec := h.do(http.MethodPost, "/api/p/shop/rule-suggestions/missing/reject", h.opCookie, map[string]string{}); rec.Code != http.StatusConflict {
		t.Fatalf("missing suggestion reject = %d, want 409", rec.Code)
	}
	if rec := h.do(http.MethodPost, path, h.opCookie, map[string]string{"why": "false positive"}); rec.Code != http.StatusOK {
		t.Fatalf("operator reject = %d, want 200: %s", rec.Code, rec.Body)
	}
	all, _, err := deslop.GuardrailProposals(h.srv.Home)
	if err != nil {
		t.Fatal(err)
	}
	got := all[name]
	if got.Status != deslop.StatusRejected || got.Why != "false positive" || got.RejectedBy != h.opEmail {
		t.Fatalf("unexpected rejected proposal: %+v", got)
	}
}

func TestMarkAppliedProposals(t *testing.T) {
	proposals := []rollup.ProposalRow{
		{Name: "guardrail-a.json", Rule: "rule-a", Status: "proposed"},
		{Name: "guardrail-b.json", Rule: "rule-b", Status: "pending"},
		{Name: "guardrail-c.json", Rule: "rule-c", Status: "proposed"},
		{Name: "guardrail-d.json", Rule: "rule-d", Status: "rejected"},
	}
	markAppliedProposals(
		proposals,
		[]scopedRule{{SourceProposal: "guardrail-a.json"}},
		[]scopedRule{{SourceProposal: "guardrail-b.json"}, {SourceProposal: "guardrail-d.json"}},
	)
	want := []string{"applied", "applied", "proposed", "rejected"}
	for i, w := range want {
		if proposals[i].Status != w {
			t.Fatalf("proposal %d status = %q, want %q", i, proposals[i].Status, w)
		}
	}
}
