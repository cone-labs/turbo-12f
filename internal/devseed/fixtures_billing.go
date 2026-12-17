package devseed

import (
	"fmt"
	"time"

	"github.com/cone-labs/turbo-12f/internal/metrics"
	"github.com/cone-labs/turbo-12f/internal/orchestrator"
	"github.com/cone-labs/turbo-12f/internal/record"
	rolecontext "github.com/cone-labs/turbo-12f/internal/roles/context"
	"github.com/cone-labs/turbo-12f/internal/roles/release"
	"github.com/cone-labs/turbo-12f/internal/spec"
)

func billingWebhookChange(req string) spec.Change {
	return spec.Change{
		ID:              "stripe-invoice-webhooks",
		Title:           "Stripe invoice webhook reconciliation",
		Project:         ProjectBilling,
		Repository:      "cone-labs/billing-api",
		ExistingProject: true,
		Request:         req,
		Why:             "Reconcile Stripe invoice.paid webhooks idempotently so duplicate deliveries never double-credit invoices.",
		MustHaves: spec.MustHaves{
			Goal:        spec.MustHave{Text: "Reconcile Stripe invoice.paid webhooks idempotently."},
			Users:       spec.MustHave{Text: "Finance ops and billing backend"},
			Pages:       spec.MustHave{Text: "Webhook endpoint & reconciliation ledger"},
			CoreJourney: spec.MustHave{Text: "Verify signature, deduplicate event ID, update invoice status"},
			Look:        spec.MustHave{Text: "N/A (HTTP JSON service)"},
			OutOfScope:  spec.MustHave{Text: "Manual refund issuance"},
		},
		Outcomes: []spec.Outcome{
			{ID: "O1", Statement: "Finance never double-credits an invoice when Stripe delivers an event twice", Persona: "finance operator", Task: "reads the Reconciliation Ledger after a repeated delivery", Measure: "sees one credit per invoice and an unchanged balance after the same event is delivered twice"},
		},
		Capabilities: []spec.Capability{
			{
				Name:  "webhook-handler",
				Story: "As a finance operator, I want invoice.paid webhooks processed once in the Reconciliation Ledger, so that duplicate deliveries never double-credit invoices.",
				Requirements: []spec.Requirement{
					{
						ID:       "BILL-REQ-001",
						Serves:   []string{"O1"},
						Title:    "Idempotent event processing",
						Text:     "The webhook handler SHALL return HTTP 200 on duplicate Stripe event IDs without modifying the Reconciliation Ledger again.",
						Priority: spec.Must,
						Source:   spec.Said,
						Turn:     1,
						Scenarios: []spec.Scenario{
							{
								ID:    "BILL-SC-001",
								Name:  "Replay an already processed invoice.paid webhook",
								Given: []string{"Event evt_123 was previously recorded in the Reconciliation Ledger"},
								When:  []string{"Stripe delivers evt_123 again"},
								Then:  []string{"The handler returns 200 and leaves the Reconciliation Ledger balance unchanged"},
							},
							{
								ID:    "BILL-SC-002",
								Name:  "Reject an invalid Stripe signature",
								Error: true,
								Given: []string{"A webhook request carries a mismatched Stripe-Signature header"},
								When:  []string{"The handler verifies the webhook payload"},
								Then:  []string{"The handler returns HTTP 401 and writes nothing to the Reconciliation Ledger"},
							},
						},
					},
				},
			},
		},
		Glossary: []spec.Term{
			{Term: "Reconciliation Ledger", Meaning: "The append-only table tracking Stripe invoice.paid event IDs and settled invoice totals."},
		},
	}
}

func seedConvDelivered(cfg Config, ri repoInfo, rec *metrics.Recorder) error {
	h := cfg.Home
	now := cfg.Now
	draft := billingWebhookChange(ConvDelivered)
	if err := openConversation(h, ConvDelivered, MemberEmail, draft.Title, ri); err != nil {
		return err
	}
	if err := rolecontext.SeedState(h, ConvDelivered, rolecontext.SeedInput{
		ProjectType: ri.Spec.projectType,
		Turns:       2,
		ChangeID:    draft.ID,
		MustHaves:   draft.MustHaves,
		Draft:       &draft,
		Confirmed: &rolecontext.SeedConfirmation{
			Acceptor:         OperatorEmail,
			Commit:           ri.StagingSHA,
			Decision:         "d-confirm-005",
			CatalogueVersion: 1,
			ChangeID:         draft.ID,
		},
		Messages: []rolecontext.SeedMessage{
			{From: "person", Turn: 1, Text: "Reconcile Stripe invoice.paid webhooks with strict idempotency keys."},
			{From: "factory", Turn: 1, Text: "Delivered and merged to main after release sign-off."},
		},
		Project: projectCtx(ri),
	}); err != nil {
		return err
	}
	if err := bindProject(h, ConvDelivered, draft.ID, ri); err != nil {
		return err
	}
	if _, err := h.Append(ConvDelivered, record.Event{
		Type:   record.EvConfirmed,
		Detail: map[string]any{"by": MemberEmail, "change": draft.ID, "commit": ri.StagingSHA},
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
	if err := completeSteps(h, ConvDelivered, "webhook-handler", fullLaneSteps); err != nil {
		return err
	}
	if err := finishLane(h, ConvDelivered, "webhook-handler", ri); err != nil {
		return err
	}
	if err := h.StepDone(ConvDelivered, orchestrator.ReleaseLane, orchestrator.Release, map[string]any{
		"verdict": "pass",
		"by":      "orchestrator",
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

	histSteps := []struct {
		daysAgo int
		role    string
		step    string
		next    string
	}{
		{18, "strategist", orchestrator.Analyze, "analyzer"},
		{12, "analyzer", orchestrator.Analyze, "engineer"},
		{6, "engineer", orchestrator.Engineer, "qc"},
		{4, "qc", orchestrator.QC, "code-review"},
	}
	for i, hs := range histSteps {
		start := now.Add(-time.Duration(hs.daysAgo) * 24 * time.Hour)
		end := start.Add(9 * time.Minute)
		tokensIn := int64(22000 + i*8500)
		tokensOut := int64(3400 + i*1400)
		usd := 0.12 + float64(i)*0.06
		if _, err := h.WriteReport(record.RoleReport{
			Role:    hs.role,
			Request: ConvDelivered,
			Lane:    "webhook-handler",
			Step:    hs.step,
			Verdict: record.Pass,
			Did:     []string{"Completed " + hs.role + " pass for Stripe webhook reconciliation"},
			Done:    []string{"Verified idempotent invoice ledger updates"},
			NotDone: []string{},
			Next:    hs.next,
			Started: start,
			Ended:   end,
			Cost:    record.Cost{Harness: "agy", Model: "gemini-4-neon", Tokens: int(tokensIn + tokensOut), USD: usd, Seconds: 540},
		}); err != nil {
			return err
		}
		rec.Span(metrics.Span{
			ID:           fmt.Sprintf("devseed-span-hist-%d", i+1),
			Conversation: ConvDelivered,
			Project:      ProjectBilling,
			Lane:         "webhook-handler",
			Role:         hs.role,
			Harness:      "agy",
			Model:        "gemini-4-neon",
			Started:      start,
			Ended:        end,
			TokensIn:     tokensIn,
			TokensOut:    tokensOut,
			CacheRead:    int64(10000 + i*4000),
			CostUSD:      usd,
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
