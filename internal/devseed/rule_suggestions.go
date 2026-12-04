package devseed

import (
	"fmt"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/roles/deslop"
)

// seedRuleSuggestions writes guardrail proposals scoped to the bakery project, so Project Overview
// shows Rule suggestions in every status.
func seedRuleSuggestions(cfg Config) (int, error) {
	specs := []struct {
		rule, propose, status, why string
		hits                       int
		evidence                   []string
		age                        time.Duration
	}{
		{
			rule:     "DS-A3-swallowed-error",
			propose:  "Promote DS-A3-swallowed-error across 3 runs: fail the check when a caught error is dropped without a log or a return.",
			status:   deslop.StatusProposed,
			hits:     4,
			evidence: []string{ConvAsking, ConvMockUI, ConvBuilding},
			age:      2 * 24 * time.Hour,
		},
		{
			rule:     "slop:dead-code",
			propose:  "Guard against dead code left behind in generated menu templates.",
			status:   deslop.StatusProposed,
			hits:     0,
			evidence: []string{ConvBuilding},
			age:      24 * time.Hour,
		},
		{
			rule:     "DS-B1-todo-left",
			propose:  "Block release when a TODO marker is left in customer-facing copy.",
			status:   deslop.StatusProposed,
			hits:     7,
			evidence: []string{ConvMockUI, ConvBuilding, ConvSignoff},
			age:      3 * time.Hour,
		},
		{
			rule:     "DS-C2-unpinned-image",
			propose:  "Require pinned image versions in the bakery storefront Dockerfile.",
			status:   deslop.StatusApproved,
			hits:     2,
			evidence: []string{ConvAsking, ConvSignoff},
			age:      5 * 24 * time.Hour,
		},
		{
			rule:     "slop:comment-noise",
			propose:  "Flag comments that restate the next line of code.",
			status:   deslop.StatusRejected,
			why:      "Too noisy for the menu templates.",
			hits:     1,
			evidence: []string{ConvAsking},
			age:      6 * 24 * time.Hour,
		},
	}
	for _, s := range specs {
		name := deslop.GuardrailName(deslop.ActionAddGuard, s.rule)
		p := deslop.GuardrailProposal{
			Kind:      "guardrail-slop",
			Rule:      s.rule,
			Action:    deslop.ActionAddGuard,
			Manifesto: []string{"#21"},
			Hits:      s.hits,
			Runs:      len(s.evidence),
			Propose:   s.propose,
			Status:    s.status,
			Written:   cfg.Now.Add(-s.age),
			Evidence:  s.evidence,
			Why:       s.why,
		}
		switch s.status {
		case deslop.StatusApproved:
			p.ApprovedBy = OperatorEmail
		case deslop.StatusRejected:
			p.RejectedBy = OperatorEmail
		}
		if err := deslop.SaveGuardrailProposal(cfg.Home, name, p); err != nil {
			return 0, fmt.Errorf("devseed: rule suggestion %s: %w", s.rule, err)
		}
	}
	return len(specs), nil
}
