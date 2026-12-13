package ui

import (
	"os"
	"path/filepath"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// relaySpec is a hosting platform's console, a techy data app: the shape Neon's console is for. Invented sample data.
func relaySpec() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateDashboard, Mood: "techy", Font: "sans", Brand: "Relay Cloud",
		Theme: sampleTheme("#ffffff", "#f4f4f5", "#0a0a0a", "#52525b", "#0f766e", "#4f46e5", "#b45309"),
		Screens: []rolecontext.MockScreen{
			{ID: "usage", Name: "Usage", Eyebrow: "Since Dec 1", Headline: "Usage this month", Tagline: "You have used 71% of the Pro plan allowance and Bandwidth is close to its limit.", Cta: "Upgrade plan",
				Items: []rolecontext.MockItem{
					dashItem("Requests", "Edge and function calls", "3.4M / 5M"),
					dashItem("Bandwidth", "Transfer to end users", "92 / 100 GB"),
					dashItem("Storage", "Objects and backups", "6.4 / 10 GB"),
					dashItem("Compute", "Function runtime", "71 / 100 hours"),
					dashItem("Build minutes", "", "410 / 600 minutes"),
					dashItem("Email sends", "Transactional", "9.1k / 10k"),
				}},
			{ID: "deployments", Name: "Deployments", Eyebrow: "Production", Headline: "Deployments", Tagline: "Six builds in the last day, one failed.", Cta: "Deploy", Layout: "list",
				Items: []rolecontext.MockItem{
					dashItem("Merge pull request #212 from billing-v2", "main · a95b05c", "Ready · 2m ago"),
					dashItem("Fix retry loop in the webhook worker", "main · 3f9d0e1", "Ready · 41m ago"),
					dashItem("Bump the image resizer to 4.2", "preview · e85e196", "Building · 1m 12s"),
					dashItem("Rewrite the invoice PDF template", "preview · 8c20b7d", "Failed · 3h ago"),
					dashItem("Add the audit log export", "main · 1d44a9f", "Ready · yesterday"),
					dashItem("Drop the legacy login route", "main · 6be2f30", "Canceled · yesterday"),
				}},
			{ID: "domains", Name: "Domains", Headline: "Domains", Tagline: "Three domains point at this project.", Cta: "Add domain",
				Items: []rolecontext.MockItem{
					dashItem("app.relaycloud.dev", "Production", "Verified"),
					dashItem("staging.relaycloud.dev", "Preview branch", "Verified"),
					dashItem("status.relaycloud.dev", "Status page", "Pending DNS"),
				}},
			{ID: "deploy-detail", Name: "Deployment detail", Eyebrow: "Preview", Headline: "Rewrite the invoice PDF template", Tagline: "The build failed at step 3 after 41 seconds. The font file for the invoice template could not be found.", Cta: "Redeploy",
				Items: []rolecontext.MockItem{
					dashItem("Build started", "Triggered by a push to preview", "3h ago"),
					dashItem("Install dependencies", "412 packages in 11 seconds", "Done · 3h ago"),
					dashItem("Compile the invoice template", "Font file not found: Inter-Variable.ttf", "Failed · 3h ago"),
					dashItem("Upload the output", "Skipped because the build failed", "Canceled"),
				}},
			{ID: "pipeline", Name: "Pipeline", Eyebrow: "This sprint", Headline: "Release pipeline", Tagline: "Seven changes, two waiting for review.", Cta: "Add change",
				Items: []rolecontext.MockItem{
					dashItem("Audit log export", "Compliance request", "Review · Maya"),
					dashItem("Billing v2 invoices", "", "Review · Jon"),
					dashItem("Webhook retry fix", "", "Testing · Maya"),
					dashItem("Image resizer 4.2", "", "Testing · Ana"),
					dashItem("Rate limit headers", "", "Shipped · Jon"),
					dashItem("Legacy login removal", "", "Shipped · Ana"),
				}},
			{ID: "new-token", Name: "New token", Headline: "New access token", Cta: "Create token",
				Items: []rolecontext.MockItem{dashItem("Name", "A label you will recognise", ""), dashItem("Scope", "", "Read and write"), dashItem("Expires", "", "In 90 days"), dashItem("Notes", "", "")}},
			{ID: "settings", Name: "Settings", Headline: "Settings",
				Items: []rolecontext.MockItem{dashItem("Usage alerts", "Email at 80% of any limit", "On"), dashItem("Region", "", "Frankfurt"), dashItem("Two-factor sign in", "", "On"), dashItem("Weekly report", "", "Off")}},
		},
	}
}

// ledgerSpec is a dark money app: the owner's Vercel dashboard is the reference for it.
func ledgerSpec() rolecontext.MockUISpec {
	s := householdSpec()
	s.Mood, s.Brand = "dark", "Fairhaven Household"
	return s
}

func proSamples() map[string]rolecontext.MockUISpec {
	return map[string]rolecontext.MockUISpec{
		"pro-budget": householdSpec(), "pro-studio": studioSpec(), "pro-relay": relaySpec(), "pro-ledger": ledgerSpec(),
	}
}

// TestWriteProSamples writes every screen of the pro samples in every design and device.
func TestWriteProSamples(t *testing.T) {
	dir := os.Getenv("T12_MOCK_HTML_DIR")
	if dir == "" {
		t.Skip("T12_MOCK_HTML_DIR names the folder the sample pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, spec := range proSamples() {
		for _, s := range spec.Screens {
			for _, design := range allDesigns {
				for _, device := range []string{"desktop", "tablet", "mobile"} {
					doc := renderDrawnMockUI(spec, s.ID, device, design, "n", mockNow)
					if err := os.WriteFile(filepath.Join(dir, name+"__"+s.ID+"__"+design+"__"+device+".html"), []byte(doc), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}

// plannerView is an app as the planner flavour draws it: a calm mood and a first screen that is not a screen of numbers, so a test of the
// planner's rail, rows and day grid does not land on the pro shell.
func plannerView(s rolecontext.MockUISpec) rolecontext.MockUISpec {
	s.Mood = "calm"
	s.Screens = append([]rolecontext.MockScreen(nil), s.Screens...)
	for range s.Screens {
		if !proApp(s) {
			break
		}
		s.Screens = append(s.Screens[1:len(s.Screens):len(s.Screens)], s.Screens[0])
	}
	return s
}
