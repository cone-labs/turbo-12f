package devseed

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/rules"
)

func seedScopedRules(ctx context.Context, cfg Config) (int, error) {
	existing, err := cfg.Home.DB.ListDocs(ctx, rules.DocKind, rules.Prefix(rules.ScopeTeam, TeamConeStudio))
	if err != nil {
		return 0, fmt.Errorf("devseed: list team rules: %w", err)
	}
	if len(existing) > 0 {
		return 0, nil
	}
	specs := []struct {
		id, scope, scopeID, title, description, severity string
		enabled                                          bool
		age                                              time.Duration
	}{
		{
			id:          "rule-seed-tests",
			scope:       rules.ScopeTeam,
			scopeID:     TeamConeStudio,
			title:       "Require tests for every behavior change",
			description: "Add or update unit or integration tests whenever a change alters user-facing behavior or API responses.",
			severity:    rules.SeverityBlocking,
			enabled:     true,
			age:         4 * 24 * time.Hour,
		},
		{
			id:          "rule-seed-secrets",
			scope:       rules.ScopeTeam,
			scopeID:     TeamConeStudio,
			title:       "Never commit secrets or live credentials",
			description: "Keep API keys, tokens, and private certificates in environment variables instead of repository files.",
			severity:    rules.SeverityBlocking,
			enabled:     true,
			age:         3 * 24 * time.Hour,
		},
		{
			id:          "rule-seed-small-prs",
			scope:       rules.ScopeTeam,
			scopeID:     TeamConeStudio,
			title:       "Prefer small single-purpose pull requests",
			description: "Split unrelated refactors from feature work so reviewers can verify each change independently.",
			severity:    rules.SeverityAdvisory,
			enabled:     false,
			age:         2 * 24 * time.Hour,
		},
		{
			id:          "rule-seed-bakery-a11y",
			scope:       rules.ScopeProject,
			scopeID:     ProjectBakery,
			title:       "Keep storefront pages keyboard navigable",
			description: "Every interactive control on the bakery storefront must have a visible focus indicator and work without a mouse.",
			severity:    rules.SeverityAdvisory,
			enabled:     true,
			age:         24 * time.Hour,
		},
	}
	for _, s := range specs {
		ts := cfg.Now.Add(-s.age).UTC().Format(time.RFC3339)
		r := rules.Rule{
			ID:          s.id,
			Scope:       s.scope,
			ScopeID:     s.scopeID,
			Title:       s.title,
			Description: s.description,
			Severity:    s.severity,
			Enabled:     s.enabled,
			CreatedBy:   OperatorEmail,
			UpdatedBy:   OperatorEmail,
			CreatedAt:   ts,
			UpdatedAt:   ts,
		}
		if _, err := rules.Put(ctx, cfg.Home.DB, r, db.Absent); err != nil && !errors.Is(err, db.ErrRevMismatch) {
			return 0, fmt.Errorf("devseed: seed rule %s: %w", rules.Key(r.Scope, r.ScopeID, r.ID), err)
		}
	}
	return len(specs), nil
}
