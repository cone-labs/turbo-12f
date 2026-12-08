package devseed

import (
	"context"
	"fmt"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/access"
	"github.com/huyle-gradion/turbo-12f/internal/approvals"
	"github.com/huyle-gradion/turbo-12f/internal/metrics"
	"github.com/huyle-gradion/turbo-12f/internal/orchestrator"
	"github.com/huyle-gradion/turbo-12f/internal/project"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

var fullLaneSteps = []string{
	orchestrator.Analyze,
	orchestrator.Engineer,
	orchestrator.QC,
	orchestrator.CodeReview,
	orchestrator.Merge,
}

func seedConversations(ctx context.Context, cfg Config, repos map[string]repoInfo, op access.User) (int, error) {
	rec := metrics.New(cfg.Home.DB, metrics.Options{})
	defer rec.Close(5 * time.Second)

	seeders := []struct {
		id string
		fn func() error
	}{
		{ConvAsking, func() error { return seedConvAsking(cfg, repos[ProjectBakery]) }},
		{ConvDrafting, func() error { return seedConvDrafting(cfg, repos[ProjectBakery]) }},
		{ConvMockUI, func() error { return seedConvMockUI(cfg, repos[ProjectBakery]) }},
		{ConvBuilding, func() error { return seedConvBuilding(cfg, repos[ProjectBakery], rec) }},
		{ConvSignoff, func() error { return seedConvSignoff(cfg, repos[ProjectBakery], op, rec) }},
		{ConvDelivered, func() error { return seedConvDelivered(cfg, repos[ProjectBilling], rec) }},
	}
	for _, s := range seeders {
		if err := s.fn(); err != nil {
			return 0, fmt.Errorf("devseed: %s: %w", s.id, err)
		}
	}
	if err := rec.Flush(ctx); err != nil {
		return 0, fmt.Errorf("devseed: flush metrics: %w", err)
	}
	return len(seeders), nil
}

func refreshUndecidedApproval(cfg Config) error {
	now := cfg.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if err := approvals.RefreshPendingAskedAt(cfg.Home, SeedApprovalID, now); err != nil {
		return fmt.Errorf("devseed: refresh approval: %w", err)
	}
	return nil
}

func projectCtx(ri repoInfo) *rolecontext.SeedProject {
	return &rolecontext.SeedProject{
		Name:          ri.Spec.slug,
		Type:          ri.Spec.projectType,
		Dir:           ri.Dir,
		Repository:    ri.Spec.repository,
		DefaultBranch: project.DefaultMainBranch,
		StagingBranch: project.DefaultStagingBranch,
		Stack:         ri.Spec.stack,
		Summary:       "Local development project repository.",
	}
}

func openConversation(h record.Home, reqID, opener, title string, ri repoInfo) error {
	_, err := h.Create(reqID, map[string]any{
		"project":     ri.Spec.slug,
		"team":        ri.Spec.team,
		"created_by":  opener,
		"opened_by":   "person:" + opener,
		"title":       title,
		"project_dir": ri.Dir,
	})
	if err != nil {
		return err
	}
	return h.SetProject(reqID, ri.Spec.slug)
}

func bindProject(h record.Home, reqID, changeID string, ri repoInfo) error {
	_, err := h.Append(reqID, record.Event{
		Type: record.EvProjectBound,
		Detail: map[string]any{
			"repo":    ri.Dir,
			"project": ri.Spec.slug,
			"github":  ri.Spec.repository,
			"change":  changeID,
		},
	})
	return err
}

func completeSteps(h record.Home, reqID, lane string, steps []string) error {
	for _, step := range steps {
		if err := h.StepStarted(reqID, lane, step); err != nil {
			return err
		}
		if err := h.StepDone(reqID, lane, step, map[string]any{
			"verdict": "pass",
			"by":      "orchestrator",
		}); err != nil {
			return err
		}
	}
	return nil
}

func finishLane(h record.Home, reqID, lane string, ri repoInfo) error {
	if _, err := h.Append(reqID, record.Event{
		Lane:   lane,
		Type:   record.EvMerged,
		Detail: map[string]any{"commit": ri.StagingSHA, "branch": project.DefaultStagingBranch},
	}); err != nil {
		return err
	}
	_, err := h.Append(reqID, record.Event{
		Lane:   lane,
		Type:   record.EvLaneDone,
		Detail: map[string]any{"status": "merged"},
	})
	return err
}

func boolPtr(v bool) *bool { return &v }
