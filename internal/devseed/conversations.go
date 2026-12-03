package devseed

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/approvals"
	"github.com/huyle-gradion/turbo-12f/internal/metrics"
	"github.com/huyle-gradion/turbo-12f/internal/orchestrator"
	"github.com/huyle-gradion/turbo-12f/internal/project"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
	"github.com/huyle-gradion/turbo-12f/internal/roles/release"
	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

type seedContextState struct {
	Version          int                     `json:"version"`
	ProjectType      string                  `json:"project_type"`
	TypeGiven        bool                    `json:"type_given,omitempty"`
	CatalogueVersion int                     `json:"catalogue_version"`
	Turns            int                     `json:"turns"`
	Pending          bool                    `json:"pending"`
	ChangeID         string                  `json:"change_id,omitempty"`
	MustHaves        spec.MustHaves          `json:"must_haves"`
	Questions        []rolecontext.Question  `json:"questions,omitempty"`
	Messages         []seedContextMessage    `json:"messages"`
	Draft            *spec.Change            `json:"draft,omitempty"`
	MockUI           *rolecontext.MockUISpec `json:"mock_ui,omitempty"`
	MockRev          int                     `json:"mock_rev,omitempty"`
	Confirmed        *seedConfirmation       `json:"confirmed,omitempty"`
	Project          *seedProjectContext     `json:"project,omitempty"`
}

type seedContextMessage struct {
	From      string                 `json:"from"`
	Text      string                 `json:"text"`
	Turn      int                    `json:"turn"`
	Questions []rolecontext.Question `json:"questions,omitempty"`
}

type seedConfirmation struct {
	Acceptor         string `json:"acceptor"`
	Commit           string `json:"commit"`
	Decision         string `json:"decision"`
	CatalogueVersion int    `json:"catalogue_version"`
	ChangeID         string `json:"change_id"`
}

type seedProjectContext struct {
	Name          string         `json:"name"`
	Type          string         `json:"type"`
	Dir           string         `json:"dir"`
	Repository    string         `json:"repository,omitempty"`
	DefaultBranch string         `json:"default_branch,omitempty"`
	StagingBranch string         `json:"staging_branch,omitempty"`
	Stack         string         `json:"stack,omitempty"`
	Changes       []string       `json:"changes"`
	IDs           []string       `json:"ids"`
	Summary       string         `json:"summary"`
	MustHaves     spec.MustHaves `json:"must_haves"`
}

func seedConversations(ctx context.Context, cfg Config, repos map[string]repoInfo) (int, error) {
	rec := metrics.New(cfg.Home.DB, metrics.Options{})
	defer rec.Close(5 * time.Second)

	if err := seedConvAsking(ctx, cfg, repos[ProjectBakery]); err != nil {
		return 0, fmt.Errorf("devseed: %s: %w", ConvAsking, err)
	}
	if err := seedConvMockUI(ctx, cfg, repos[ProjectBakery]); err != nil {
		return 0, fmt.Errorf("devseed: %s: %w", ConvMockUI, err)
	}
	if err := seedConvBuilding(ctx, cfg, repos[ProjectBakery], rec); err != nil {
		return 0, fmt.Errorf("devseed: %s: %w", ConvBuilding, err)
	}
	if err := seedConvSignoff(ctx, cfg, repos[ProjectBakery], rec); err != nil {
		return 0, fmt.Errorf("devseed: %s: %w", ConvSignoff, err)
	}
	if err := seedConvDelivered(ctx, cfg, repos[ProjectBilling], rec); err != nil {
		return 0, fmt.Errorf("devseed: %s: %w", ConvDelivered, err)
	}
	if err := rec.Flush(ctx); err != nil {
		return 0, fmt.Errorf("devseed: flush metrics: %w", err)
	}
	return 5, nil
}

func refreshUndecidedApproval(ctx context.Context, cfg Config) error {
	now := cfg.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	askedStr := now.UTC().Format(time.RFC3339)
	_, err := cfg.Home.DB.ExecIdem(ctx, `
UPDATE approvals
   SET asked_at = $1,
       doc = jsonb_set(doc, '{asked_at}', to_jsonb($2::text), true)
 WHERE id = $3 AND decided_at IS NULL`, now.UTC(), askedStr, SeedApprovalID)
	if err != nil {
		return fmt.Errorf("devseed: refresh approval: %w", err)
	}
	return nil
}

func projectCtx(ri repoInfo, projectType, stack, repoSlug string) *seedProjectContext {
	return &seedProjectContext{
		Name:          ri.Slug,
		Type:          projectType,
		Dir:           ri.Dir,
		Repository:    repoSlug,
		DefaultBranch: project.DefaultMainBranch,
		StagingBranch: project.DefaultStagingBranch,
		Stack:         stack,
		Changes:       []string{},
		IDs:           []string{},
		Summary:       "Local development project repository.",
	}
}

func openConversation(h record.Home, reqID, proj, team, opener, title string, ri repoInfo) error {
	_, err := h.Create(reqID, map[string]any{
		"project":     proj,
		"team":        team,
		"created_by":  opener,
		"opened_by":   "person:" + opener,
		"title":       title,
		"project_dir": ri.Dir,
	})
	if err != nil {
		return err
	}
	return h.SetProject(reqID, proj)
}

func putContextState(ctx context.Context, h record.Home, reqID string, st seedContextState) error {
	_, err := h.DB.PutDoc(ctx, rolecontext.StateKind, reqID, st, 0)
	return err
}

func boolPtr(v bool) *bool { return &v }

func seedConvAsking(ctx context.Context, cfg Config, ri repoInfo) error {
	h := cfg.Home
	title := "Weekly pastry menu & pickup hours"
	if err := openConversation(h, ConvAsking, ProjectBakery, TeamConeStudio, ClientEmail, title, ri); err != nil {
		return err
	}
	qs := []rolecontext.Question{
		{
			ID:          "q-hours",
			MustHave:    "core_journey",
			Text:        "Should holiday hours override the weekly schedule automatically, or stay manual?",
			Why:         "Decides whether we build a date-range override table or a single announcement banner.",
			Recommended: "Manual announcement banner for v1",
			Kind:        "single",
			Options: []rolecontext.QuestionOption{
				{Label: "Manual banner", Description: "Fastest to edit before holidays, zero calendar rules.", Recommended: true},
				{Label: "Date-range overrides", Description: "Schedule closures weeks in advance."},
			},
			AllowCustom: boolPtr(true),
		},
		{
			ID:          "q-soldout",
			MustHave:    "pages",
			Text:        "When a pastry sells out for the day, should it hide or show a 'Sold out' badge?",
			Why:         "Affects menu layout stability and customer expectations.",
			Recommended: "Show a muted 'Sold out' badge",
			Kind:        "single",
			Options: []rolecontext.QuestionOption{
				{Label: "Show 'Sold out' badge", Description: "Customers still see what you normally bake.", Recommended: true},
				{Label: "Hide until tomorrow", Description: "Menu only lists items available right now."},
			},
			AllowCustom: boolPtr(true),
		},
	}
	if _, err := h.Append(ConvAsking, record.Event{
		Role:   rolecontext.Role,
		Type:   record.EvInput,
		Detail: map[string]any{"text": "We want a clean weekly pastry menu and pickup hours page for bakery regulars.", "by": ClientEmail},
	}); err != nil {
		return err
	}
	if _, err := h.Append(ConvAsking, record.Event{
		Role:   rolecontext.Role,
		Type:   record.EvQuestion,
		Detail: map[string]any{"text": qs[0].Text, "questions": len(qs)},
	}); err != nil {
		return err
	}
	st := seedContextState{
		Version:          1,
		ProjectType:      "web-blog",
		TypeGiven:        true,
		CatalogueVersion: 1,
		Turns:            1,
		Pending:          true,
		ChangeID:         "weekly-pastry-menu",
		MustHaves: spec.MustHaves{
			Goal:       spec.MustHave{Text: "Show the rotating weekly pastry lineup and daily pickup hours."},
			Users:      spec.MustHave{Text: "Neighborhood customers checking what is fresh before walking over."},
			Look:       spec.MustHave{Text: "Warm editorial typography, cream surface, high-contrast hours card."},
			OutOfScope: spec.MustHave{Text: "Online payments and delivery tracking."},
		},
		Questions: qs,
		Messages: []seedContextMessage{
			{From: "user", Turn: 1, Text: "We want a clean weekly pastry menu and pickup hours page for bakery regulars."},
			{From: "assistant", Turn: 1, Text: "Got it — a focused menu and pickup hours page without checkout. Two quick decisions before I finalize the spec:", Questions: qs},
		},
		Project: projectCtx(ri, "web-blog", "react-vite", "cone-labs/bakery-blog"),
	}
	return putContextState(ctx, h, ConvAsking, st)
}

func seedConvMockUI(ctx context.Context, cfg Config, ri repoInfo) error {
	h := cfg.Home
	title := "Seasonal holiday storefront mockup"
	if err := openConversation(h, ConvMockUI, ProjectBakery, TeamConeStudio, OperatorEmail, title, ri); err != nil {
		return err
	}
	if _, err := h.Append(ConvMockUI, record.Event{
		Role:   rolecontext.Role,
		Type:   record.EvInput,
		Detail: map[string]any{"text": "Draft a seasonal holiday storefront landing screen and gift box showcase before we confirm.", "by": OperatorEmail},
	}); err != nil {
		return err
	}
	mock := &rolecontext.MockUISpec{
		Template: "editorial",
		Mood:     "warm-bakery",
		Font:     "serif",
		Brand:    "Flour & Finch Bakery",
		Theme: rolecontext.MockTheme{
			Background: "#FAF6F0",
			Surface:    "#FFFFFF",
			Text:       "#1F1A17",
			Muted:      "#6B5E55",
			Primary:    "#9A3412",
			Secondary:  "#E7D8C9",
			Accent:     "#D97706",
		},
		Screens: []rolecontext.MockScreen{
			{
				ID:       "home",
				Name:     "Holiday Storefront",
				Eyebrow:  "WINTER BAKEHOUSE · DEC 12–24",
				Headline: "Warm loaves & holiday pastry boxes",
				Tagline:  "Baked fresh every morning on Elm Street. Reserve your holiday box for morning pickup.",
				Cta:      "Browse holiday boxes",
				Layout:   "hero-grid",
				Items: []rolecontext.MockItem{
					{Title: "Cardamom Morning Buns", Text: "Laminated brioche rolled with freshly ground cardamom.", Meta: "$5.50", Emoji: "🥐"},
					{Title: "Winter Citrus Galette", Text: "Blood orange and almond frangipane in flaky rye crust.", Meta: "$7.00", Emoji: "🍊"},
					{Title: "Holiday Tin (12-piece)", Text: "Assorted shortbread, ginger molasses, and hazelnut sablés.", Meta: "$38.00", Emoji: "🎁"},
				},
			},
			{
				ID:       "boxes",
				Name:     "Gift Box Details",
				Eyebrow:  "PRE-ORDER MENU",
				Headline: "Pick your morning slot",
				Tagline:  "All boxes are packed 30 minutes before your selected pickup window.",
				Cta:      "Request a box",
				Layout:   "list",
				Items: []rolecontext.MockItem{
					{Title: "Morning Slot (8:00–10:00)", Text: "Best for warm viennoiserie.", Meta: "14 slots left"},
					{Title: "Midday Slot (11:00–14:00)", Text: "Includes sourdough boules and galettes.", Meta: "9 slots left"},
				},
			},
		},
	}
	st := seedContextState{
		Version:          1,
		ProjectType:      "web-blog",
		TypeGiven:        true,
		CatalogueVersion: 1,
		Turns:            2,
		Pending:          false,
		ChangeID:         "holiday-storefront-mockup",
		MustHaves: spec.MustHaves{
			Goal:        spec.MustHave{Text: "Preview a warm editorial holiday landing screen and pickup box selector."},
			Users:       spec.MustHave{Text: "Holiday shoppers reserving pastry gift boxes."},
			Pages:       spec.MustHave{Text: "Holiday Storefront and Gift Box Details."},
			CoreJourney: spec.MustHave{Text: "Browse featured boxes, pick a morning slot, and confirm inquiry."},
			Look:        spec.MustHave{Text: "Warm linen background with deep terracotta primary CTA."},
			OutOfScope:  spec.MustHave{Text: "Shipping outside city limits."},
		},
		Messages: []seedContextMessage{
			{From: "user", Turn: 1, Text: "Draft a seasonal holiday storefront landing screen and gift box showcase before we confirm."},
			{From: "assistant", Turn: 1, Text: "I've put together a two-screen visual mockup (Holiday Storefront and Gift Box Details). Leave inline pins on anything you'd like adjusted before confirming."},
		},
		MockUI:  mock,
		MockRev: 1,
		Project: projectCtx(ri, "web-blog", "react-vite", "cone-labs/bakery-blog"),
	}
	if err := putContextState(ctx, h, ConvMockUI, st); err != nil {
		return err
	}
	_, err := rolecontext.AddMockComment(h, ConvMockUI, rolecontext.MockComment{
		Screen:   "home",
		Device:   "desktop",
		Selector: "h1",
		Label:    "Hero headline",
		X:        0.35,
		Y:        0.22,
		PageX:    420,
		PageY:    180,
		ViewW:    1280,
		ViewH:    800,
		Note:     "Bump contrast on the pickup date eyebrow and mention weekend hours.",
		By:       OperatorEmail,
		At:       cfg.Now.Add(-20 * time.Minute).Unix(),
	})
	return err
}

func makeBakeryChange(id, req, title string) *spec.Change {
	return &spec.Change{
		ID:      id,
		Title:   title,
		Project: ProjectBakery,
		Request: req,
		Why:     "Help regulars browse the daily bake and submit pickup inquiries without phone tag.",
		MustHaves: spec.MustHaves{
			Goal:        spec.MustHave{Text: title},
			Users:       spec.MustHave{Text: "Regular customers and bakery staff"},
			Pages:       spec.MustHave{Text: "Storefront, Menu Catalog, Inquiry Form"},
			CoreJourney: spec.MustHave{Text: "Filter menu by allergen and send an inquiry"},
			Look:        spec.MustHave{Text: "Clean editorial bakery aesthetic"},
			OutOfScope:  spec.MustHave{Text: "Online card processing"},
		},
		Capabilities: []spec.Capability{
			{
				Name:  "menu-catalog",
				Story: "Customers filter daily bakes by allergen and dietary tag.",
				Requirements: []spec.Requirement{
					{
						ID:       "REQ-01",
						Title:    "Allergen filtering",
						Text:     "Customers can toggle nut-free, gluten-free, and vegan filters on the daily menu.",
						Priority: spec.Must,
						Source:   spec.Said,
						Scenarios: []spec.Scenario{
							{
								ID:    "SC-01",
								Name:  "Filter to nut-free pastries",
								Given: []string{"The daily menu lists pastries with and without nuts"},
								When:  []string{"A customer toggles the Nut-free filter"},
								Then:  []string{"Only nut-free pastries remain visible with an active filter count"},
							},
						},
					},
				},
			},
			{
				Name:  "order-inquiry",
				Story: "Customers send a custom cake or box inquiry for morning pickup.",
				Requirements: []spec.Requirement{
					{
						ID:       "REQ-02",
						Title:    "Pickup inquiry validation",
						Text:     "The inquiry form validates pickup date, contact email, and quantity before submitting.",
						Priority: spec.Must,
						Source:   spec.Said,
						Scenarios: []spec.Scenario{
							{
								ID:    "SC-02",
								Name:  "Submit valid pickup inquiry",
								Given: []string{"The customer is on the inquiry form"},
								When:  []string{"They enter a future pickup date, valid email, and box count and submit"},
								Then:  []string{"A confirmation number appears and staff receive the inquiry"},
							},
						},
					},
				},
			},
		},
		Glossary: []spec.Term{
			{Term: "Daily Bake", Meaning: "The list of breads and pastries scheduled for the current day."},
		},
	}
}

func seedConvBuilding(ctx context.Context, cfg Config, ri repoInfo, rec *metrics.Recorder) error {
	h := cfg.Home
	now := cfg.Now
	title := "Order inquiry form & allergen filter"
	if err := openConversation(h, ConvBuilding, ProjectBakery, TeamConeStudio, OperatorEmail, title, ri); err != nil {
		return err
	}
	draft := makeBakeryChange("order-inquiry-allergens", ConvBuilding, title)
	st := seedContextState{
		Version:          1,
		ProjectType:      "web-blog",
		TypeGiven:        true,
		CatalogueVersion: 1,
		Turns:            2,
		ChangeID:         draft.ID,
		MustHaves:        draft.MustHaves,
		Draft:            draft,
		Confirmed: &seedConfirmation{
			Acceptor:         OperatorEmail,
			Commit:           ri.StagingSHA,
			Decision:         "d-confirm-003",
			CatalogueVersion: 1,
			ChangeID:         draft.ID,
		},
		Messages: []seedContextMessage{
			{From: "user", Turn: 1, Text: "Add an allergen filter to the menu and a pickup order inquiry form."},
			{From: "assistant", Turn: 1, Text: "Spec confirmed on staging. Splitting into three lanes: hero-header, menu-catalog, and order-inquiry."},
		},
		Project: projectCtx(ri, "web-blog", "react-vite", "cone-labs/bakery-blog"),
	}
	if err := putContextState(ctx, h, ConvBuilding, st); err != nil {
		return err
	}

	if _, err := h.Append(ConvBuilding, record.Event{
		Type:   record.EvConfirmed,
		Detail: map[string]any{"by": OperatorEmail, "change": draft.ID, "commit": ri.StagingSHA},
	}); err != nil {
		return err
	}
	if _, err := h.Append(ConvBuilding, record.Event{
		Type:   orchestrator.EvFlowChosen,
		Detail: map[string]any{"flow": "classic"},
	}); err != nil {
		return err
	}

	// Declare 3 parallel lanes.
	lanes := []struct {
		id, title string
	}{
		{"hero-header", "Storefront header & hours strip"},
		{"menu-catalog", "Allergen filter & menu cards"},
		{"order-inquiry", "Pickup inquiry form & rate guard"},
	}
	for _, l := range lanes {
		if _, err := h.Append(ConvBuilding, record.Event{
			Lane:   l.id,
			Type:   orchestrator.EvTaskAdded,
			Detail: map[string]any{"id": l.id, "title": l.title},
		}); err != nil {
			return err
		}
	}

	// Evidence log blob verified by record.Verify.
	evRef, err := h.Evidence(ConvBuilding, "hero-header", "qc", "unit-test.log", []byte("PASS src/header.test.tsx (6 tests, 42ms)\n"))
	if err != nil {
		return err
	}

	// Lane 1: hero-header — completed & merged.
	for _, step := range []string{orchestrator.Analyze, orchestrator.Engineer, orchestrator.QC, orchestrator.CodeReview, orchestrator.Merge} {
		if err := h.StepStarted(ConvBuilding, "hero-header", step); err != nil {
			return err
		}
		if err := h.StepDone(ConvBuilding, "hero-header", step, map[string]any{"verdict": "pass"}); err != nil {
			return err
		}
	}
	if _, err := h.WriteReport(record.RoleReport{
		Role:     "qc",
		Request:  ConvBuilding,
		Lane:     "hero-header",
		Step:     orchestrator.QC,
		Verdict:  record.Pass,
		Did:      []string{"Ran unit, typecheck, and lint tiers for hero-header"},
		Done:     []string{"All 6 header tests pass in 42ms"},
		NotDone:  []string{},
		Next:     "code-review",
		Evidence: []record.Ref{evRef},
		Checks:   []record.CheckResult{{Name: "unit", Status: "pass", Coverage: record.CoverageRan, Detail: "6 tests in 42ms"}},
		Started:  now.Add(-55 * time.Minute),
		Ended:    now.Add(-52 * time.Minute),
		Cost:     record.Cost{Harness: "agy", Model: "gemini-4-neon", Tokens: 20500, USD: 0.09, Seconds: 180},
	}); err != nil {
		return err
	}
	if _, err := h.Append(ConvBuilding, record.Event{
		Lane:   "hero-header",
		Type:   record.EvMerged,
		Detail: map[string]any{"commit": ri.StagingSHA, "branch": project.DefaultStagingBranch},
	}); err != nil {
		return err
	}
	if _, err := h.Append(ConvBuilding, record.Event{
		Lane:   "hero-header",
		Type:   record.EvLaneDone,
		Detail: map[string]any{"status": "merged"},
	}); err != nil {
		return err
	}

	// Lane 2: menu-catalog — Analyzer, Engineer, QC passed; Code Review active.
	for _, step := range []string{orchestrator.Analyze, orchestrator.Engineer, orchestrator.QC} {
		if err := h.StepStarted(ConvBuilding, "menu-catalog", step); err != nil {
			return err
		}
		if err := h.StepDone(ConvBuilding, "menu-catalog", step, map[string]any{"verdict": "pass"}); err != nil {
			return err
		}
	}
	if err := h.StepStarted(ConvBuilding, "menu-catalog", orchestrator.CodeReview); err != nil {
		return err
	}
	if _, err := h.WriteReport(record.RoleReport{
		Role:    "engineer",
		Request: ConvBuilding,
		Lane:    "menu-catalog",
		Step:    orchestrator.Engineer,
		Verdict: record.Pass,
		Did:     []string{"Implemented nut-free, gluten-free, and vegan filter chips"},
		Done:    []string{"Added unit tests covering multi-filter intersection"},
		NotDone: []string{},
		Next:    "qc",
		Started: now.Add(-45 * time.Minute),
		Ended:   now.Add(-34 * time.Minute),
		Cost:    record.Cost{Harness: "omp", Model: "anthropic/claude-sonnet-5-5", Tokens: 64000, USD: 0.31, Seconds: 660},
	}); err != nil {
		return err
	}

	// Lane 3: order-inquiry — Red team finding + pending approval + recorded decision.
	for _, step := range []string{orchestrator.Analyze, orchestrator.Engineer} {
		if err := h.StepStarted(ConvBuilding, "order-inquiry", step); err != nil {
			return err
		}
		if err := h.StepDone(ConvBuilding, "order-inquiry", step, map[string]any{"verdict": "pass"}); err != nil {
			return err
		}
	}
	if err := h.StepStarted(ConvBuilding, "order-inquiry", orchestrator.RedTeam); err != nil {
		return err
	}
	if _, err := h.WriteReport(record.RoleReport{
		Role:    "red-team",
		Request: ConvBuilding,
		Lane:    "order-inquiry",
		Step:    orchestrator.RedTeam,
		Verdict: record.Fail,
		Did:     []string{"Replayed inquiry POST endpoint with missing rate-limit header"},
		Done:    []string{"Verified XSS escaping on customer note field"},
		NotDone: []string{"Rate limit guard on /api/inquiries"},
		Next:    "engineer",
		Findings: []record.Finding{
			{
				ID:       "RT-01",
				Severity: record.Blocking,
				Path:     "src/api/inquiries.ts",
				Line:     44,
				Message:  "POST /api/inquiries accepts unbounded burst requests without per-IP throttling.",
			},
		},
		Started: now.Add(-22 * time.Minute),
		Ended:   now.Add(-17 * time.Minute),
		Cost:    record.Cost{Harness: "agy", Model: "gemini-4-neon", Tokens: 35400, USD: 0.17, Seconds: 300},
	}); err != nil {
		return err
	}
	if _, err := h.Append(ConvBuilding, record.Event{
		Lane:   "order-inquiry",
		Step:   orchestrator.RedTeam,
		Type:   record.EvProblem,
		Detail: map[string]any{"reason": "[blocking] POST /api/inquiries accepts unbounded burst requests without per-IP throttling."},
	}); err != nil {
		return err
	}
	if _, err := h.WriteDecision(record.Decision{
		ID:         "d-allergen-url-state",
		Request:    ConvBuilding,
		Lane:       "menu-catalog",
		Kind:       "design",
		Question:   "Keep selected allergen filters in the URL query string or local component state?",
		Options:    []string{"URL query string (?allergen=nut-free)", "Component state only"},
		Choice:     "URL query string (?allergen=nut-free)",
		Reason:     "Lets customers bookmark or share a filtered menu link with family.",
		By:         OperatorEmail,
		Changeable: true,
		Time:       now.Add(-40 * time.Minute),
	}); err != nil {
		return err
	}

	// Insert deterministic pending approval with validID format.
	appr := approvals.Approval{
		ID:      SeedApprovalID,
		Request: ConvBuilding,
		Lane:    "order-inquiry",
		Role:    "engineer",
		Harness: "agy",
		Command: "npm install express-rate-limit@7.5.0 --save-exact",
		Cwd:     ri.Dir,
		AskedAt: now.UTC().Format(time.RFC3339),
	}
	docBytes, err := json.Marshal(appr)
	if err != nil {
		return err
	}
	if _, err := h.DB.ExecIdem(ctx, `
INSERT INTO approvals (id, request_id, lane, role, doc, asked_at)
VALUES ($1, $2, $3, $4, $5::jsonb, $6)
ON CONFLICT (id) DO NOTHING`, appr.ID, appr.Request, appr.Lane, appr.Role, json.RawMessage(docBytes), now.UTC()); err != nil {
		return fmt.Errorf("insert approval: %w", err)
	}

	// Spans, waits, and quality samples for Timeline/Gantt, Spend, and Quality tiles.
	spans := []metrics.Span{
		{
			ID: "devseed-span-1", Conversation: ConvBuilding, Project: ProjectBakery, Lane: "", Role: "strategist",
			Harness: "agy", Model: "gemini-4-neon", Started: now.Add(-75 * time.Minute), Ended: now.Add(-68 * time.Minute),
			TokensIn: 24500, TokensOut: 3800, CacheRead: 9000, CostUSD: 0.14, CostSource: "seed", ToolCalls: 6, Exit: "ok",
		},
		{
			ID: "devseed-span-2", Conversation: ConvBuilding, Project: ProjectBakery, Lane: "hero-header", Role: "analyzer",
			Harness: "agy", Model: "gemini-4-neon", Started: now.Add(-67 * time.Minute), Ended: now.Add(-63 * time.Minute),
			TokensIn: 19200, TokensOut: 2600, CacheRead: 11000, CostUSD: 0.10, CostSource: "seed", ToolCalls: 5, Exit: "ok",
		},
		{
			ID: "devseed-span-3", Conversation: ConvBuilding, Project: ProjectBakery, Lane: "hero-header", Role: "engineer",
			Harness: "agy", Model: "gemini-4-neon", Started: now.Add(-63 * time.Minute), Ended: now.Add(-55 * time.Minute),
			TokensIn: 48600, TokensOut: 8900, CacheRead: 22000, CostUSD: 0.27, CostSource: "seed", ToolCalls: 14, Exit: "ok",
		},
		{
			ID: "devseed-span-4", Conversation: ConvBuilding, Project: ProjectBakery, Lane: "menu-catalog", Role: "engineer",
			Harness: "omp", Model: "anthropic/claude-sonnet-5-5", Started: now.Add(-54 * time.Minute), Ended: now.Add(-41 * time.Minute),
			TokensIn: 61000, TokensOut: 11400, CacheRead: 28000, CostUSD: 0.42, CostSource: "seed", ToolCalls: 19, ToolFailures: 1, Exit: "ok",
		},
		{
			ID: "devseed-span-5", Conversation: ConvBuilding, Project: ProjectBakery, Lane: "order-inquiry", Role: "red-team",
			Harness: "agy", Model: "gemini-4-neon", Started: now.Add(-22 * time.Minute), Ended: now.Add(-17 * time.Minute),
			TokensIn: 31000, TokensOut: 4400, CacheRead: 12000, CostUSD: 0.17, CostSource: "seed", ToolCalls: 8, ToolFailures: 1, Exit: "fail",
		},
	}
	for _, s := range spans {
		rec.Span(s)
	}
	rec.Wait(metrics.Wait{
		ID: "devseed-wait-1", Conversation: ConvBuilding, Project: ProjectBakery, Lane: "order-inquiry",
		Kind: "approval", WaitingOn: OperatorEmail, Asked: now.Add(-10 * time.Minute),
	})
	rec.Samples(
		metrics.Sample{
			Key: "devseed-s-mut-1", Scope: "code", Metric: metrics.CodeMutationScore, Value: 88.5, Unit: "%",
			Project: ProjectBakery, Conversation: ConvBuilding, At: now.Add(-50 * time.Minute), Source: "seed",
		},
		metrics.Sample{
			Key: "devseed-s-axe-1", Scope: metrics.ScopeUI, Metric: metrics.UIAxeViolations, Value: 0, Unit: "count",
			Project: ProjectBakery, Conversation: ConvBuilding, At: now.Add(-48 * time.Minute), Source: "seed",
		},
		metrics.Sample{
			Key: "devseed-s-q-1", Scope: "questions", Metric: metrics.QuestionsAsked, Value: 2, Unit: "count",
			Project: ProjectBakery, Conversation: ConvBuilding, At: now.Add(-78 * time.Minute), Source: "seed",
		},
	)
	return nil
}

func seedConvSignoff(ctx context.Context, cfg Config, ri repoInfo, rec *metrics.Recorder) error {
	h := cfg.Home
	now := cfg.Now
	title := "Catering quote calculator"
	if err := openConversation(h, ConvSignoff, ProjectBakery, TeamConeStudio, ClientEmail, title, ri); err != nil {
		return err
	}
	draft := makeBakeryChange("catering-quote-calc", ConvSignoff, title)
	st := seedContextState{
		Version:          1,
		ProjectType:      "web-blog",
		TypeGiven:        true,
		CatalogueVersion: 1,
		Turns:            2,
		ChangeID:         draft.ID,
		MustHaves:        draft.MustHaves,
		Draft:            draft,
		Confirmed: &seedConfirmation{
			Acceptor:         ClientEmail,
			Commit:           ri.StagingSHA,
			Decision:         "d-confirm-004",
			CatalogueVersion: 1,
			ChangeID:         draft.ID,
		},
		Messages: []seedContextMessage{
			{From: "user", Turn: 1, Text: "Add a catering quote calculator for office pastry platters."},
			{From: "assistant", Turn: 1, Text: "All lanes are green on staging and release checks passed. Ready for bug bash and sign-off."},
		},
		Project: projectCtx(ri, "web-blog", "react-vite", "cone-labs/bakery-blog"),
	}
	if err := putContextState(ctx, h, ConvSignoff, st); err != nil {
		return err
	}
	if _, err := h.Append(ConvSignoff, record.Event{
		Type:   record.EvConfirmed,
		Detail: map[string]any{"by": ClientEmail, "change": draft.ID, "commit": ri.StagingSHA},
	}); err != nil {
		return err
	}
	if _, err := h.Append(ConvSignoff, record.Event{
		Lane:   "quote-calc",
		Type:   orchestrator.EvTaskAdded,
		Detail: map[string]any{"id": "quote-calc", "title": "Catering quote estimator"},
	}); err != nil {
		return err
	}
	for _, step := range []string{orchestrator.Analyze, orchestrator.Engineer, orchestrator.QC, orchestrator.CodeReview, orchestrator.Merge} {
		if err := h.StepDone(ConvSignoff, "quote-calc", step, map[string]any{"verdict": "pass"}); err != nil {
			return err
		}
	}
	if _, err := h.Append(ConvSignoff, record.Event{
		Lane:   "quote-calc",
		Type:   record.EvMerged,
		Detail: map[string]any{"commit": ri.StagingSHA, "branch": project.DefaultStagingBranch},
	}); err != nil {
		return err
	}
	if _, err := h.Append(ConvSignoff, record.Event{
		Lane:   "quote-calc",
		Type:   record.EvLaneDone,
		Detail: map[string]any{"status": "merged"},
	}); err != nil {
		return err
	}
	if _, err := h.Append(ConvSignoff, record.Event{
		Type: record.EvUATResult,
		Detail: map[string]any{
			"scenario": "SC-01",
			"result":   "pass",
			"note":     "Verified platter headcount totals on mobile and desktop.",
			"by":       ClientEmail,
		},
	}); err != nil {
		return err
	}
	if err := release.LedgerOf(h, ProjectBakery).SaveChecks(release.Checks{
		Tree:   ri.StagingTree,
		Commit: ri.StagingSHA,
		At:     record.Unix(now.Add(-15 * time.Minute)),
		Checks: []release.Check{
			{Name: "unit", Verdict: "pass", Findings: 0},
			{Name: "e2e", Verdict: "pass", Findings: 0},
			{Name: "red-team", Verdict: "pass", Findings: 0},
			{Name: "ui-check", Verdict: "pass", Findings: 0},
		},
	}); err != nil {
		return err
	}
	_, op, err := cfg.Access.SignInPassword(OperatorEmail, DevPassword)
	if err != nil {
		return err
	}
	if _, err := cfg.Access.InviteTester(h, op, ConvSignoff, MemberEmail); err != nil {
		return err
	}
	rec.Span(metrics.Span{
		ID: "devseed-span-signoff-1", Conversation: ConvSignoff, Project: ProjectBakery, Lane: "quote-calc", Role: "engineer",
		Harness: "agy", Model: "gemini-4-neon", Started: now.Add(-3 * time.Hour), Ended: now.Add(-165 * time.Minute),
		TokensIn: 38200, TokensOut: 7200, CacheRead: 16000, CostUSD: 0.21, CostSource: "seed", ToolCalls: 11, Exit: "ok",
	})
	return nil
}

func seedConvDelivered(ctx context.Context, cfg Config, ri repoInfo, rec *metrics.Recorder) error {
	h := cfg.Home
	now := cfg.Now
	title := "Stripe invoice webhook reconciliation"
	if err := openConversation(h, ConvDelivered, ProjectBilling, TeamConeStudio, MemberEmail, title, ri); err != nil {
		return err
	}
	st := seedContextState{
		Version:          1,
		ProjectType:      "freeform",
		TypeGiven:        true,
		CatalogueVersion: 1,
		Turns:            2,
		ChangeID:         "stripe-invoice-webhooks",
		MustHaves: spec.MustHaves{
			Goal:        spec.MustHave{Text: "Reconcile Stripe invoice.paid webhooks idempotently."},
			Users:       spec.MustHave{Text: "Finance ops and billing backend"},
			Pages:       spec.MustHave{Text: "Webhook endpoint & reconciliation ledger"},
			CoreJourney: spec.MustHave{Text: "Verify signature, deduplicate event ID, update invoice status"},
			Look:        spec.MustHave{Text: "N/A (HTTP JSON service)"},
			OutOfScope:  spec.MustHave{Text: "Manual refund issuance"},
		},
		Confirmed: &seedConfirmation{
			Acceptor:         OperatorEmail,
			Commit:           ri.StagingSHA,
			Decision:         "d-confirm-005",
			CatalogueVersion: 1,
			ChangeID:         "stripe-invoice-webhooks",
		},
		Messages: []seedContextMessage{
			{From: "user", Turn: 1, Text: "Reconcile Stripe invoice.paid webhooks with strict idempotency keys."},
			{From: "assistant", Turn: 1, Text: "Delivered and merged to main after release sign-off."},
		},
		Project: projectCtx(ri, "freeform", "go", "cone-labs/billing-api"),
	}
	if err := putContextState(ctx, h, ConvDelivered, st); err != nil {
		return err
	}
	if _, err := h.Append(ConvDelivered, record.Event{
		Type:   record.EvConfirmed,
		Detail: map[string]any{"by": MemberEmail, "change": "stripe-invoice-webhooks", "commit": ri.StagingSHA},
	}); err != nil {
		return err
	}
	if _, err := h.Append(ConvDelivered, record.Event{
		Lane:   "webhook-handler",
		Type:   orchestrator.EvTaskAdded,
		Detail: map[string]any{"id": "webhook-handler", "title": "Idempotent Stripe webhook handler"},
	}); err != nil {
		return err
	}
	for _, step := range []string{orchestrator.Analyze, orchestrator.Engineer, orchestrator.QC, orchestrator.CodeReview, orchestrator.Merge} {
		if err := h.StepDone(ConvDelivered, "webhook-handler", step, map[string]any{"verdict": "pass"}); err != nil {
			return err
		}
	}
	if _, err := h.Append(ConvDelivered, record.Event{
		Lane:   "webhook-handler",
		Type:   record.EvMerged,
		Detail: map[string]any{"commit": ri.StagingSHA, "branch": project.DefaultStagingBranch},
	}); err != nil {
		return err
	}
	if _, err := h.Append(ConvDelivered, record.Event{
		Type:   record.EvDelivered,
		Detail: map[string]any{"by": OperatorEmail, "commit": ri.MainSHA, "promotion": "merged"},
	}); err != nil {
		return err
	}

	ledger := release.LedgerOf(h, ProjectBilling)
	if err := ledger.SaveChecks(release.Checks{
		Tree:   ri.StagingTree,
		Commit: ri.StagingSHA,
		At:     record.Unix(now.Add(-5 * 24 * time.Hour)),
		Checks: []release.Check{
			{Name: "unit", Verdict: "pass", Findings: 0},
			{Name: "e2e", Verdict: "pass", Findings: 0},
			{Name: "code-review", Verdict: "pass", Findings: 0},
		},
	}); err != nil {
		return err
	}
	if err := ledger.SignOff(release.SignOff{
		Request: ConvDelivered,
		Tree:    ri.StagingTree,
		By:      OperatorEmail,
		At:      record.Unix(now.Add(-4 * 24 * time.Hour)),
	}); err != nil {
		return err
	}

	// Historical spans and samples spread over 18 days for scorecard, usage, and heat maps.
	for i, daysAgo := range []int{18, 12, 6, 4} {
		start := now.Add(-time.Duration(daysAgo) * 24 * time.Hour)
		rec.Span(metrics.Span{
			ID:           fmt.Sprintf("devseed-span-hist-%d", i+1),
			Conversation: ConvDelivered,
			Project:      ProjectBilling,
			Lane:         "webhook-handler",
			Role:         []string{"strategist", "analyzer", "engineer", "qc"}[i],
			Harness:      "agy",
			Model:        "gemini-4-neon",
			Started:      start,
			Ended:        start.Add(9 * time.Minute),
			TokensIn:     int64(22000 + i*8500),
			TokensOut:    int64(3400 + i*1400),
			CacheRead:    int64(10000 + i*4000),
			CostUSD:      0.12 + float64(i)*0.06,
			CostSource:   "seed",
			ToolCalls:    6 + i*3,
			Exit:         "ok",
		})
	}
	rec.Samples(
		metrics.Sample{
			Key: "devseed-s-billing-mut", Scope: "code", Metric: metrics.CodeMutationScore, Value: 93.2, Unit: "%",
			Project: ProjectBilling, Conversation: ConvDelivered, At: now.Add(-4 * 24 * time.Hour), Source: "seed",
		},
		metrics.Sample{
			Key: "devseed-s-billing-q", Scope: "questions", Metric: metrics.QuestionsAsked, Value: 1, Unit: "count",
			Project: ProjectBilling, Conversation: ConvDelivered, At: now.Add(-18 * 24 * time.Hour), Source: "seed",
		},
	)
	return nil
}
