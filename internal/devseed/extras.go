package devseed

import (
	"context"
	"fmt"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/board"
	"github.com/huyle-gradion/turbo-12f/internal/feedbackdb"
	"github.com/huyle-gradion/turbo-12f/internal/observer"
	"github.com/huyle-gradion/turbo-12f/internal/projectenv"
)

func seedExtras(ctx context.Context, cfg Config) (boardCount, envCount, feedbackCount int, err error) {
	boardCount, err = seedBoard(ctx, cfg)
	if err != nil {
		return 0, 0, 0, err
	}
	envCount, err = seedProjectEnv(cfg)
	if err != nil {
		return 0, 0, 0, err
	}
	if err := seedObserver(ctx, cfg); err != nil {
		return 0, 0, 0, err
	}
	feedbackCount, err = seedFeedback(ctx, cfg)
	if err != nil {
		return 0, 0, 0, err
	}
	return boardCount, envCount, feedbackCount, nil
}

func seedBoard(ctx context.Context, cfg Config) (int, error) {
	st := board.NewStore(cfg.Home.DB)
	now := cfg.Now

	type issueSpec struct {
		id         string
		title      string
		body       string
		col        board.Column
		assignee   string
		labels     []string
		requestID  string
		confidence int
		closed     bool
		age        time.Duration
		comments   []struct{ by, text string }
	}
	specs := []issueSpec{
		{
			id:         "dev-iss-1",
			title:      "Add dark-roast espresso tasting notes to menu cards",
			body:       "Regulars asked for roast notes and origin badges beside seasonal pastries.",
			col:        board.Backlog,
			assignee:   MemberEmail,
			labels:     []string{"ui", "menu"},
			confidence: 4,
			age:        4 * 24 * time.Hour,
		},
		{
			id:         "dev-iss-2",
			title:      "Support printable weekend bake sheet PDF",
			body:       "Front-of-house staff print a one-page sheet each Saturday morning.",
			col:        board.Backlog,
			assignee:   "",
			labels:     []string{"ops"},
			confidence: 3,
			age:        3 * 24 * time.Hour,
		},
		{
			id:         "dev-iss-3",
			title:      "Allergen filter chips and pickup inquiry rate guard",
			body:       "Tracks the active factory build for nut-free/gluten-free menu filtering and pickup inquiry submission.",
			col:        board.Implement,
			assignee:   OperatorEmail,
			labels:     []string{board.LabelFactory, "storefront"},
			requestID:  ConvBuilding,
			confidence: 5,
			age:        6 * time.Hour,
			comments: []struct{ by, text string }{
				{by: ClientEmail, text: "Please keep nut-free as the first filter chip — it's our most asked question."},
				{by: OperatorEmail, text: "Hero header is merged to staging; waiting on the rate-limit package approval for order-inquiry."},
			},
		},
		{
			id:         "dev-iss-4",
			title:      "Preserve selected allergen filters across page reload",
			body:       "Keep active filters in the URL query string so links can be shared.",
			col:        board.Implement,
			assignee:   MemberEmail,
			labels:     []string{"ux"},
			confidence: 4,
			age:        18 * time.Hour,
		},
		{
			id:         "dev-iss-5",
			title:      "Catering platter quote estimator",
			body:       "All lanes merged to staging and green; ready for bug bash sign-off.",
			col:        board.Verify,
			assignee:   ClientEmail,
			labels:     []string{board.LabelFactory, "catering"},
			requestID:  ConvSignoff,
			confidence: 5,
			age:        3 * time.Hour,
			comments: []struct{ by, text string }{
				{by: MemberEmail, text: "Tested 10-person and 40-person platter presets on mobile Safari — totals match."},
			},
		},
		{
			id:         "dev-iss-6",
			title:      "Accessible focus rings on navigation tabs",
			body:       "Ensured keyboard focus order and visible ring across all storefront tabs.",
			col:        board.Done,
			assignee:   MemberEmail,
			labels:     []string{"a11y"},
			confidence: 5,
			closed:     true,
			age:        7 * 24 * time.Hour,
		},
		{
			id:         "dev-iss-7",
			title:      "Optimize bakery hero photography to WebP",
			body:       "Cut landing page payload by 62% with responsive srcset.",
			col:        board.Done,
			assignee:   OperatorEmail,
			labels:     []string{"perf"},
			confidence: 5,
			closed:     true,
			age:        10 * 24 * time.Hour,
		},
	}

	for _, s := range specs {
		iss, err := st.Insert(ctx, board.NewIssue{
			ID:        s.id,
			Project:   ProjectBakery,
			Title:     s.title,
			Body:      s.body,
			Column:    s.col,
			Assignee:  s.assignee,
			Labels:    s.labels,
			RequestID: s.requestID,
			CreatedBy: OperatorEmail,
			Now:       now.Add(-s.age),
			Closed:    s.closed,
		})
		if err != nil {
			return 0, fmt.Errorf("devseed: board insert %s: %w", s.id, err)
		}
		if err := st.SetConfidence(ctx, iss.ID, s.confidence); err != nil {
			return 0, fmt.Errorf("devseed: board confidence %s: %w", s.id, err)
		}
		for i, c := range s.comments {
			if _, err := st.AddComment(ctx, iss.ID, board.Comment{
				ID:   fmt.Sprintf("%s-c-%d", s.id, i+1),
				By:   c.by,
				At:   now.Add(-s.age + time.Duration(i+1)*30*time.Minute),
				Text: c.text,
			}); err != nil {
				return 0, fmt.Errorf("devseed: board comment %s: %w", s.id, err)
			}
		}
	}
	return len(specs), nil
}

func seedProjectEnv(cfg Config) (int, error) {
	pe := projectenv.Open(cfg.Home)
	vars := []struct {
		name  string
		value string
		envs  []string
	}{
		{
			name:  "BAKERY_STORE_NAME",
			value: "Flour & Finch Bakery",
			envs:  []string{projectenv.Development, projectenv.Preview, projectenv.Production},
		},
		{
			name:  "SMTP_FROM",
			value: "hello@flourandfinch.local",
			envs:  []string{projectenv.Development, projectenv.Preview},
		},
		{
			name:  "STRIPE_PUBLISHABLE_KEY",
			value: "pk_test_local_dev_placeholder_0001",
			envs:  []string{projectenv.Development, projectenv.Preview},
		},
		{
			name:  "INQUIRY_RATE_LIMIT_RPM",
			value: "30",
			envs:  []string{projectenv.Production},
		},
	}
	for _, v := range vars {
		if _, err := pe.Set(ProjectBakery, v.name, v.value, v.envs, OperatorEmail); err != nil {
			return 0, fmt.Errorf("devseed: projectenv %s: %w", v.name, err)
		}
	}
	return len(vars), nil
}

func seedObserver(ctx context.Context, cfg Config) error {
	now := cfg.Now
	if err := observer.WriteSetting(cfg.Home, observer.Setting{
		On:       false,
		By:       OperatorEmail,
		Since:    now.Add(-2 * time.Hour).UTC().Format(time.RFC3339),
		Projects: []string{ProjectBakery},
	}); err != nil {
		return fmt.Errorf("devseed: observer setting: %w", err)
	}

	entries := []observer.Entry{
		{
			At:        now.Add(-90 * time.Minute).UTC().Format(time.RFC3339),
			Request:   ConvBuilding,
			Project:   ProjectBakery,
			Kind:      observer.Answer,
			Item:      "menu-catalog:url-state",
			Options:   []string{"URL query string", "Local component state"},
			Chosen:    observer.ActAnswer,
			Text:      "Keep allergen filters in the URL query string so links stay shareable.",
			Reason:    "Matches operator profile preference for linkable state and low complexity.",
			Evidence:  []string{"profile:dev@local.test"},
			Result:    observer.Done,
			By:        "observer",
			For:       OperatorEmail,
			EnabledBy: OperatorEmail,
		},
		{
			At:        now.Add(-45 * time.Minute).UTC().Format(time.RFC3339),
			Request:   ConvSignoff,
			Project:   ProjectBakery,
			Kind:      observer.Answer,
			Item:      "quote-calc:rounding",
			Options:   []string{"Round up to nearest half-dozen", "Exact per-pastry total"},
			Chosen:    observer.ActAnswer,
			Text:      "Round catering boxes to half-dozen increments.",
			Reason:    "Consistent with bakery kitchen packing trays.",
			Evidence:  []string{"spec:catering-quote-calc"},
			Result:    observer.Done,
			By:        "observer",
			For:       ClientEmail,
			EnabledBy: OperatorEmail,
		},
		{
			At:        now.Add(-15 * time.Minute).UTC().Format(time.RFC3339),
			Request:   ConvBuilding,
			Project:   ProjectBakery,
			Kind:      observer.Answer,
			Item:      "order-inquiry:rate-limit-dep",
			Options:   []string{"Allow npm install", "Wait for human"},
			Chosen:    observer.ActAnswer,
			Text:      "Deferred adding a new runtime dependency to the Operator.",
			Reason:    "New third-party packages require explicit human approval.",
			Evidence:  []string{"approval:" + SeedApprovalID},
			Result:    observer.Done,
			By:        "observer",
			For:       OperatorEmail,
			EnabledBy: OperatorEmail,
		},
	}
	for _, e := range entries {
		if _, err := cfg.Home.DB.AppendLog(ctx, observer.LogStream, e); err != nil {
			return fmt.Errorf("devseed: observer log: %w", err)
		}
	}
	return nil
}

func seedFeedback(ctx context.Context, cfg Config) (int, error) {
	if cfg.Feedback == nil {
		return 0, nil
	}
	if _, err := cfg.Feedback.Migrate(ctx); err != nil {
		return 0, fmt.Errorf("devseed: feedback migrate: %w", err)
	}
	now := cfg.Now
	reports := []struct {
		draft  feedbackdb.Draft
		status string
	}{
		{
			draft: feedbackdb.Draft{
				Key:          "devseed-fb-1",
				Email:        ClientEmail,
				Name:         "Sam Chen",
				Team:         TeamConeStudio,
				Page:         "/c/" + ConvBuilding + "/overview",
				Conversation: ConvBuilding,
				Project:      ProjectBakery,
				Version:      "dev",
				Browser:      "Chrome 132",
				ClientTime:   now.Add(-25 * time.Minute),
				WentWrong:    "The blockers card scrolls horizontally on a narrow phone viewport when the file path is long.",
				Goal:         "Read the blocking finding cleanly on mobile without side scrolling.",
				Suggestion:   "Wrap long file paths with break-all inside the finding badge.",
			},
			status: feedbackdb.StatusNew,
		},
		{
			draft: feedbackdb.Draft{
				Key:          "devseed-fb-2",
				Email:        MemberEmail,
				Name:         "Alex Rivera",
				Team:         TeamConeStudio,
				Page:         "/p/" + ProjectBakery + "/board",
				Project:      ProjectBakery,
				Version:      "dev",
				Browser:      "Firefox 134",
				ClientTime:   now.Add(-6 * time.Hour),
				WentWrong:    "Keyboard navigation from the board search box into the first column takes three tab presses.",
				Goal:         "Jump straight to the first filtered ticket from search.",
				Suggestion:   "Move focus to the first visible card on Enter.",
			},
			status: feedbackdb.StatusSeen,
		},
		{
			draft: feedbackdb.Draft{
				Key:          "devseed-fb-3",
				Email:        MemberEmail,
				Name:         "Alex Rivera",
				Team:         TeamConeStudio,
				Page:         "/p/" + ProjectBilling,
				Conversation: ConvDelivered,
				Project:      ProjectBilling,
				Version:      "dev",
				Browser:      "Safari 18",
				ClientTime:   now.Add(-3 * 24 * time.Hour),
				WentWrong:    "Release PR summary showed UTC timestamp instead of relative age.",
				Goal:         "Quickly see how long ago staging was promoted.",
				Suggestion:   "Show relative time with full UTC timestamp in the tooltip.",
			},
			status: feedbackdb.StatusDone,
		},
	}
	for _, r := range reports {
		item, err := cfg.Feedback.Post(ctx, r.draft, nil)
		if err != nil {
			return 0, fmt.Errorf("devseed: feedback post %s: %w", r.draft.Key, err)
		}
		if r.status != feedbackdb.StatusNew {
			if _, err := cfg.Feedback.SetStatus(ctx, item.ID, r.status, OperatorEmail); err != nil {
				return 0, fmt.Errorf("devseed: feedback status %s: %w", r.draft.Key, err)
			}
		}
	}
	return len(reports), nil
}
