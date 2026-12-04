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
		if _, _, err := f.srv.Access.InviteTeamMember(f.op, wt.Slug, email, role, access.InviteOptions{}); err != nil {
			t.Fatalf("InviteTeamMember %s: %v", email, err)
		}
		if err := f.srv.Access.SetTeamMemberRole(f.op, wt.Slug, email, role); err != nil {
			t.Fatalf("SetTeamMemberRole %s: %v", email, err)
		}
		return access.User{Email: email}
	}
	teamAdmin := mkMember("admin@example.com", access.TeamAdmin)
	pm := mkMember("pm@example.com", access.TeamPM)
	ba := mkMember("ba@example.com", access.TeamBA)
	dev := mkMember("dev@example.com", access.TeamDeveloper)
	client := mkMember("client@example.com", access.TeamClient)

	// Register a connected project owned by the team (cloud-style: no local RepoDir on disk).
	if err := f.srv.Home.RegisterProject(record.ConnectedProject{
		Name:       "game-nuoi-duong",
		Repository: "namduongvu/game-nuoi-duong",
	}); err != nil {
		t.Fatalf("RegisterProject: %v", err)
	}
	if err := f.srv.Access.AssignProjectToTeam(f.op, "game-nuoi-duong", wt.Slug); err != nil {
		t.Fatalf("AssignProjectToTeam: %v", err)
	}

	// 1) A project-bound conversation in "asking" state opened by dev (with repo slug in EvProjectBound/repository).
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

	// 2) An unbound draft project in the team opened by dev.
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

	// Default policy: Admin, PM, BA, and opener (dev) see BOTH drafts in high-level AND detail.
	// Client sees NEITHER in high-level NOR detail.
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

	// Update project visibility so Client CAN see Draft on game-nuoi-duong, and PM CANNOT.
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

	// Now Client sees projDraftID in both high-level and detail; PM sees it in neither.
	if !homeIDs(client)[projDraftID] || !canDetail(client, projDraftID) {
		t.Fatalf("client should see %s in both high-level and detail after enabling draft visibility", projDraftID)
	}
	if homeIDs(pm)[projDraftID] || canDetail(pm, projDraftID) {
		t.Fatalf("pm should NOT see %s in high-level or detail after removing pm from draft visibility", projDraftID)
	}
}
