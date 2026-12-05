package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/access"
	"github.com/huyle-gradion/turbo-12f/internal/record"
)

func TestDraftAndStateVisibilityMatchesHighLevelAndDetail(t *testing.T) {
	f := newAccountFixture(t)
	wt, err := f.srv.Access.CreateTeam(f.op, "duong-vu", "Duong Vu", "")
	if err != nil {
		t.Fatalf("CreateTeam: %v", err)
	}
	mkMember := func(email, role string) access.User {
		t.Helper()
		joinTeamForTest(t, f.srv.Access, f.op, wt.Slug, email, role, access.InviteOptions{Password: "member-pass-123"})
		return access.User{Email: email}
	}
	teamAdmin := mkMember("admin@example.com", access.TeamAdmin)
	pm := mkMember("pm@example.com", access.TeamPM)
	ba := mkMember("ba@example.com", access.TeamBA)
	dev := mkMember("dev@example.com", access.TeamDeveloper)
	client := mkMember("client@example.com", access.TeamClient)

	if err := f.srv.Home.RegisterProject(record.ConnectedProject{
		Name:       "game-nuoi-duong",
		Repository: "namduongvu/game-nuoi-duong",
	}); err != nil {
		t.Fatalf("RegisterProject: %v", err)
	}
	if err := f.srv.Access.AssignProjectToTeam(f.op, "game-nuoi-duong", wt.Slug); err != nil {
		t.Fatalf("AssignProjectToTeam: %v", err)
	}

	projDraftID := "r-20261204-042412-f6a9"
	if _, err := f.srv.Home.Create(projDraftID, map[string]any{"title": "Game draft", "opened_by": "person:" + dev.Email}); err != nil {
		t.Fatalf("Create project draft: %v", err)
	}
	if _, err := f.srv.Home.Append(projDraftID, record.Event{
		Type:   record.EvProjectBound,
		Detail: map[string]any{"repo": "/nonexistent/game-nuoi-duong", "repository": map[string]any{"slug": "namduongvu/game-nuoi-duong"}},
	}); err != nil {
		t.Fatalf("Append EvProjectBound: %v", err)
	}

	teamDraftID := "r-20261204-050000-abcd"
	if _, err := f.srv.Home.Create(teamDraftID, map[string]any{"title": "Unbound draft", "opened_by": "person:" + dev.Email}); err != nil {
		t.Fatalf("Create team draft: %v", err)
	}
	if _, err := f.srv.Home.DB.Exec(f.srv.ctx(), `UPDATE conversations SET team = $1 WHERE request_id = $2`, wt.Slug, teamDraftID); err != nil {
		t.Fatalf("set draft team: %v", err)
	}

	homeIDs := func(u access.User) map[string]bool {
		req := httptest.NewRequest(http.MethodGet, "/api/home", nil)
		rec := httptest.NewRecorder()
		f.srv.home(rec, req, viewer{User: u})
		if rec.Code != http.StatusOK {
			t.Fatalf("home(%s) = %d %s", u.Email, rec.Code, rec.Body.String())
		}
		var page homePage
		if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
			t.Fatalf("decode homePage: %v", err)
		}
		out := map[string]bool{}
		for _, r := range page.Requests {
			out[r.ID] = true
		}
		return out
	}

	canDetail := func(u access.User, id string) bool {
		_, err := f.srv.accessTo(id, viewer{User: u})
		return err == nil
	}

	for _, tc := range []struct {
		u    access.User
		want bool
	}{
		{teamAdmin, true},
		{pm, true},
		{ba, true},
		{dev, true},
		{client, false},
	} {
		high := homeIDs(tc.u)
		for _, id := range []string{projDraftID, teamDraftID} {
			if high[id] != tc.want {
				t.Errorf("%s high-level %s = %v, want %v", tc.u.Email, id, high[id], tc.want)
			}
			if got := canDetail(tc.u, id); got != tc.want {
				t.Errorf("%s detail %s = %v, want %v", tc.u.Email, id, got, tc.want)
			}
		}
	}

	form := url.Values{
		"draft":    {"admin,ba,client"},
		"building": {"admin,pm,ba,developer,client"},
		"done":     {"admin,pm,ba,developer,client"},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/p/game-nuoi-duong/access/visibility", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetPathValue("project", "game-nuoi-duong")
	rec := httptest.NewRecorder()
	f.srv.projectSetVisibility(rec, req, viewer{User: teamAdmin})
	if rec.Code != http.StatusOK {
		t.Fatalf("projectSetVisibility = %d %s", rec.Code, rec.Body.String())
	}

	if !homeIDs(client)[projDraftID] || !canDetail(client, projDraftID) {
		t.Fatalf("client should see %s in both high-level and detail after enabling draft visibility", projDraftID)
	}
	if homeIDs(pm)[projDraftID] || canDetail(pm, projDraftID) {
		t.Fatalf("pm should NOT see %s in high-level or detail after removing pm from draft visibility", projDraftID)
	}

	st, err := f.srv.Access.Read()
	if err != nil {
		t.Fatalf("Access.Read: %v", err)
	}
	pmSeen, err := f.srv.seenBy(st, pm, false)
	if err != nil {
		t.Fatalf("seenBy(pm): %v", err)
	}
	if pmSeen("release", projDraftID, "game-nuoi-duong", "person:"+dev.Email) {
		t.Fatalf("pm should NOT see release activity for hidden conversation %s", projDraftID)
	}
	if pmSeen("release", "r-missing", "game-nuoi-duong", "person:"+dev.Email) {
		t.Fatalf("seenBy should fail closed when release ref is missing")
	}

	qReq := httptest.NewRequest(http.MethodGet, "/api/c/"+projDraftID+"/quality", nil)
	qReq.SetPathValue("id", projDraftID)
	qRec := httptest.NewRecorder()
	f.srv.qualityPage(qRec, qReq, viewer{User: client})
	if qRec.Code != http.StatusForbidden {
		t.Fatalf("qualityPage(client) = %d, want 403", qRec.Code)
	}

	if err := f.srv.replanRequest(viewer{User: client}, projDraftID, "re-plan"); actionStatusOf(err) != http.StatusForbidden {
		t.Fatalf("replanRequest(client) status = %d (%v), want 403", actionStatusOf(err), err)
	}

	if err := f.srv.Access.RemoveProjectTeam(teamAdmin, "game-nuoi-duong"); err != nil {
		t.Fatalf("RemoveProjectTeam by non-Operator teamAdmin failed: %v", err)
	}
	if err := f.srv.Access.DeleteProjectVisibility("game-nuoi-duong"); err != nil {
		t.Fatalf("DeleteProjectVisibility failed: %v", err)
	}
	gotVis, err := f.srv.Access.ProjectVisibility("game-nuoi-duong")
	if err != nil {
		t.Fatalf("ProjectVisibility after delete: %v", err)
	}
	if !gotVis.Allows(access.StageDraft, access.TeamPM) {
		t.Fatalf("visibility after delete should fall back to default (pm allowed on draft), got %+v", gotVis)
	}
}
