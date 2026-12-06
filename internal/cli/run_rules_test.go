package cli

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/access"
	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/db/dbtest"
	"github.com/huyle-gradion/turbo-12f/internal/project"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/rules"
)

func TestEngineerBriefCarriesActiveRules(t *testing.T) {
	ctx := context.Background()
	h, err := record.Open(dbtest.New(t), filepath.Join(t.TempDir(), "home"))
	if err != nil {
		t.Fatal(err)
	}
	if err := h.RegisterProject(record.ConnectedProject{Name: "shop", RepoDir: t.TempDir()}); err != nil {
		t.Fatal(err)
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
	for _, r := range []rules.Rule{
		{ID: "team-rule", Scope: rules.ScopeTeam, ScopeID: "bakery", Title: "Never commit secrets", Description: "Keys live in env vars.", Severity: rules.SeverityBlocking, Enabled: true},
		{ID: "project-rule", Scope: rules.ScopeProject, ScopeID: "shop", Title: "Ask for keys up front", Description: "A run blocked on a key.", Severity: rules.SeverityAdvisory, Enabled: true},
		{ID: "off-rule", Scope: rules.ScopeProject, ScopeID: "shop", Title: "Disabled rule", Description: "Off.", Severity: rules.SeverityAdvisory},
	} {
		if _, err := rules.Put(ctx, h.DB, r, db.Absent); err != nil {
			t.Fatal(err)
		}
	}
	s := &runSession{h: h, p: project.Project{Name: "shop"}}
	teamRules, err := s.rulesBrief()
	if err != nil {
		t.Fatal(err)
	}
	brief := joinBrief("spec", teamRules)
	for _, want := range []string{"Never commit secrets: Keys live in env vars.", "Ask for keys up front"} {
		if !strings.Contains(brief, want) {
			t.Fatalf("engineer brief lacks %q:\n%s", want, brief)
		}
	}
	if strings.Contains(brief, "Disabled rule") {
		t.Fatalf("engineer brief carries a disabled rule:\n%s", brief)
	}
}
