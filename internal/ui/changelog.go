package ui

import "net/http"

const CurrentVersion = "0.3.2"

type changelogRelease struct {
	Version string   `json:"version"`
	Date    string   `json:"date"`
	Title   string   `json:"title"`
	Summary string   `json:"summary,omitempty"`
	Changes []string `json:"changes"`
}

type changelogPage struct {
	Version  string             `json:"version"`
	Build    string             `json:"build,omitempty"`
	Releases []changelogRelease `json:"releases"`
}

var factoryReleases = []changelogRelease{
	{
		Version: "0.3.2",
		Date:    "2026-12-05",
		Title:   "Re-plan lanes, upfront questions, baseline preflight, and auto-resolve",
		Summary: "Adds Strategist lane re-planning, an in-app changelog and version badge, upfront clarifying questions, pre-build baseline preflight, and a toggle to auto-resolve technical questions.",
		Changes: []string{
			"Added a factory version badge, /changelog page, and non-blocking What's new sidebar indicator for each new release.",
			"Added Re-plan lanes on the Map tile (and t12 run --replan) to send unfinished lanes back to the Strategist while keeping already-merged lanes intact.",
			"Allowed answering blocked lanes while parallel sibling lanes are still running, kept approved and pre-deploy steps in Running state, and eliminated Overview main-thread stalls.",
			"Pushed product, edge-case, boundary, and existing-repo clarifying questions into the conversation phase before confirmation so runs execute with complete context.",
			"Added a pre-Strategist baseline preflight check (build, typecheck, lint on staging) that catches broken base commits upfront and recovers cleanly once fixed.",
			"Added an Auto-resolve technical questions switch in Team Settings (on by default) and Project Settings (inherit, on, or off) so the factory resolves non-trivial technical choices automatically while always pausing for unrecoverable errors.",
			"Prevented Analyzer and Engineer from pausing runs for minor mechanical errors like typecheck or lint failures, classifying remaining escalations as technical or unrecoverable.",
			"Fixed non-Operator Team Admin project deletion, stage-visibility filtering in activity and inbox feeds, replanned lane status and Kanban cleanup, and strict TypeScript mask types in e2e/t12/capture.ts.",
		},
	},
	{
		Version: "0.3.1",
		Date:    "2026-12-04",
		Title:   "Ask why, visibility rules, and team permissions",
		Summary: "Hotfix release resolving cloud Ask why, project visibility controls, image attachments for agy, and team-role permissions.",
		Changes: []string{
			"Added a cheap-model selector to Ask why and cloud fallback when signed in with agy Google OAuth.",
			"Fixed local Ask why runs failing with a transcript directory error.",
			"Opened Usage to all signed-in team members, scoped to projects and conversations they can see.",
			"Added per-project Visibility by state settings (Draft, Building, Review & Done) under Project Settings → Access.",
			"Unified conversation visibility across the sidebar, detail pages, and member activity feeds so drafts no longer 404.",
			"Added Delete controls for draft projects and Conversation Settings → General, respecting released-conversation rules.",
			"Switched factory project controls (Danger zone, archived project restore, safety preferences, rule suggestions, and quality view) to team-based roles instead of Operator.",
			"Enabled image attachments when running on the agy harness via read-only staged files.",
			"Stopped cloud workers from marking clean human-approval pauses (exit status 4) as failed runs.",
			"Split escalation questions into plain-language summaries with collapsible Technical details.",
		},
	},
	{
		Version: "0.3.0",
		Date:    "2026-12-03",
		Title:   "Team workspaces, roles, and cloud factory",
		Summary: "Team-scoped workspaces, role-based access, and Postgres-backed cloud execution.",
		Changes: []string{
			"Introduced team roles (Admin, PM, BA, Developer, Client) and per-team workspaces.",
			"Made GitHub, agy, and omp connections personal to each signed-in member.",
			"Moved factory state, runs, evidence, and conversations to Postgres for cloud and local parity.",
			"Added visual release checklists, parallel build lane overviews, and interactive Observer approvals.",
		},
	},
}

func (s *Server) changelogPage(w http.ResponseWriter, _ *http.Request, _ viewer) {
	writeJSON(w, http.StatusOK, changelogPage{
		Version:  CurrentVersion,
		Build:    s.appVersion(),
		Releases: factoryReleases,
	})
}
