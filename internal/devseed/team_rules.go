package devseed

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/db"
)

type seededRuleDoc struct {
	ID          string `json:"id"`
	Scope       string `json:"scope"`
	ScopeID     string `json:"scopeId"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
	Enabled     bool   `json:"enabled"`
	CreatedBy   string `json:"createdBy"`
	UpdatedBy   string `json:"updatedBy"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

// seedScopedRules seeds team rules for Cone Studio (leaving Sandbox Labs empty so the empty state can be exercised)
// plus one project rule on bakery-blog.
func seedScopedRules(ctx context.Context, cfg Config) (int, error) {
	existing, err := cfg.Home.DB.ListDocs(ctx, "rule", "team/"+TeamConeStudio+"/")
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
			scope:       "team",
			scopeID:     TeamConeStudio,
			title:       "Require tests for every behavior change",
			description: "Add or update unit or integration tests whenever a change alters user-facing behavior or API responses.",
			severity:    "blocking",
			enabled:     true,
			age:         4 * 24 * time.Hour,
		},
		{
			id:          "rule-seed-secrets",
			scope:       "team",
			scopeID:     TeamConeStudio,
			title:       "Never commit secrets or live credentials",
			description: "Keep API keys, tokens, and private certificates in environment variables instead of repository files.",
			severity:    "blocking",
			enabled:     true,
			age:         3 * 24 * time.Hour,
		},
		{
			id:          "rule-seed-small-prs",
			scope:       "team",
			scopeID:     TeamConeStudio,
			title:       "Prefer small single-purpose pull requests",
			description: "Split unrelated refactors from feature work so reviewers can verify each change independently.",
			severity:    "advisory",
			enabled:     false,
			age:         2 * 24 * time.Hour,
		},
		{
			id:          "rule-seed-bakery-a11y",
			scope:       "project",
			scopeID:     ProjectBakery,
			title:       "Keep storefront pages keyboard navigable",
			description: "Every interactive control on the bakery storefront must have a visible focus indicator and work without a mouse.",
			severity:    "advisory",
			enabled:     true,
			age:         24 * time.Hour,
		},
	}
	for _, s := range specs {
		ts := cfg.Now.Add(-s.age).UTC().Format(time.RFC3339)
		doc := seededRuleDoc{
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
		key := s.scope + "/" + s.scopeID + "/" + s.id
		if _, err := cfg.Home.DB.PutDoc(ctx, "rule", key, doc, 0); err != nil && !errors.Is(err, db.ErrRevMismatch) {
			return 0, fmt.Errorf("devseed: seed rule %s: %w", key, err)
		}
	}
	return len(specs), nil
}
