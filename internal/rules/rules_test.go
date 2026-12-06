package rules

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/access"
	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/db/dbtest"
	"github.com/huyle-gradion/turbo-12f/internal/record"
)

func TestForProjectReturnsEnabledTeamThenProjectRules(t *testing.T) {
	ctx := context.Background()
	h, err := record.Open(dbtest.New(t), filepath.Join(t.TempDir(), "home"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"shop", "other"} {
		if err := h.RegisterProject(record.ConnectedProject{Name: name, RepoDir: t.TempDir()}); err != nil {
			t.Fatal(err)
		}
	}
	acc := access.Open(h.DB)
	boot, err := acc.Bootstrap()
	if err != nil {
		t.Fatal(err)
	}
	_, op, err := acc.Redeem(boot, "op@example.com", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := acc.CreateTeam(op, "bakery", "Bakery", "Bakery team"); err != nil {
		t.Fatal(err)
	}
	if err := acc.AssignProjectToTeam(op, "shop", "bakery"); err != nil {
		t.Fatal(err)
	}
	put := func(id, scope, scopeID string, enabled bool, at string) {
		t.Helper()
		r := Rule{ID: id, Scope: scope, ScopeID: scopeID, Title: id + " title", Description: id + " why", Severity: SeverityAdvisory, Enabled: enabled, CreatedAt: at}
		if _, err := Put(ctx, h.DB, r, db.Absent); err != nil {
			t.Fatal(err)
		}
	}
	put("project-on", ScopeProject, "shop", true, "2026-12-01T00:00:00Z")
	put("project-off", ScopeProject, "shop", false, "2026-12-01T00:00:01Z")
	put("team-on", ScopeTeam, "bakery", true, "2026-12-02T00:00:00Z")
	put("team-off", ScopeTeam, "bakery", false, "2026-12-02T00:00:01Z")
	put("other-project", ScopeProject, "other", true, "2026-12-01T00:00:00Z")
	put("other-team", ScopeTeam, "other-team", true, "2026-12-01T00:00:00Z")

	got, err := ForProject(ctx, h.DB, "shop")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, r := range got {
		ids = append(ids, r.ID)
	}
	if strings.Join(ids, ",") != "team-on,project-on" {
		t.Fatalf("active rules = %v, want team-on then project-on", ids)
	}
	brief := Brief(got)
	if !strings.Contains(brief, "team-on title: team-on why") || !strings.Contains(brief, "project-on title") || strings.Contains(brief, "off") {
		t.Fatalf("brief does not list exactly the active rules:\n%s", brief)
	}

	noTeam, err := ForProject(ctx, h.DB, "other")
	if err != nil {
		t.Fatal(err)
	}
	if len(noTeam) != 1 || noTeam[0].ID != "other-project" {
		t.Fatalf("project without team = %+v, want only its own rule", noTeam)
	}
	if Brief(nil) != "" {
		t.Fatal("no rules must render no brief")
	}
}
