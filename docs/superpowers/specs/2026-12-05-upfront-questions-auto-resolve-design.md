# Upfront Questions & Auto-Resolve Technical Decisions — Design

Date: 2026-12-05
Status: Approved

## Intent and Why

When the factory is running (from Strategist onward), it should execute autonomously without locking the user to the screen answering technical questions. Today:
- Both **Analyzer** (`assets/prompts/analyzer-v2.md`) and **Engineer** (`assets/prompts/engineer-v2.md`) have an `escalate` tool, and under `default` autonomy `AnswerQuestions` is `0`, so every `escalate` immediately pauses the lane with `"Waiting for your answer"`.
- Workers sometimes escalate minor/mechanical technical dilemmas—such as a pre-existing `npm run typecheck` error on `e2e/t12/capture.ts` conflicting with `qc-scenario-text`—instead of resolving them or having the baseline checked upfront.
- The **conversation phase** (`assets/prompts/context-creator-v2.md`, `assets/prompts/spec-judge.md`) does not explicitly treat "zero mid-run questions" as its exit contract, and nothing checks baseline repo health (`build`, `typecheck`, `lint`) before Strategist fans out lanes.

Pushing all clarifying questions upfront into the conversation phase produces richer input context (better output) and lets the user step away once execution starts.

## Goals, Non-Goals, and Anti-Goals

### Goals
- Push all product, scope, edge-case, and existing-repo clarifying questions into the **conversation phase** before confirmation.
- Catch broken baseline repos (`build`, `typecheck`, `lint` on staging tip) **once upfront before Strategist plans lanes**, rather than mid-lane.
- Forbid Analyzer and Engineer from escalating small/mechanical technical issues (typecheck errors, lint failures, build wiring, routine implementation details).
- Provide an **Auto-resolve technical questions** switch at both **Team Settings** (on/off, default `on`) and **Project Settings** (`inherit` / `on` / `off`, default `inherit` so team setting governs unless overridden on a project).
- When auto-resolve is effective `on`, deterministically auto-resolve mid-run `technical` escalations in the orchestrator using the worker's recommended option (with fallback guidance) and record a `Decision` (`decided_for_you: true`), while still pausing for truly `unrecoverable` errors (missing credentials/access, protected-file contradictions, exhausted retries).
- Fix the `as const` typecheck bug in `internal/e2e/capture.go` (`mask: [page.locator(MOTION)]`) that breaks strict TypeScript `typecheck` on factory-generated capture files.

### Non-Goals
- Removing the `escalate` tool completely from Analyzer or Engineer (unrecoverable errors still need a structured pause).
- Introducing a new LLM call inside the orchestrator to triage escalations (violates the deterministic-orchestrator rule).
- Changing how `autonomy.level` (`review`, `default`, `auto`, `turbo`) governs merge policies, retry tokens, or release sign-offs.

### Anti-Goals
- Silently swallowing unrecoverable errors (infinite retry loops, broken protected files, missing external secrets) or masking them as technical auto-answers.
- Asking technical stack/tooling questions during the conversation phase (conversation stays strictly in plain product language).
- Re-running slow baseline preflight on every lane or on resumed runs that already have queued tasks.

## Constraints

- **Deterministic orchestrator:** Every orchestrator routing/auto-answer decision is plain Go code; the orchestrator never calls a model (`internal/project/schema.go` fixed rule).
- **Backward compatibility:** Existing `.t12/preferences.json` files (without `autonomy.auto_resolve_technical`) and existing `workspaces` JSONB rows (without `auto_resolve_technical`) must continue to load cleanly and default to `inherit` (project) and `on` (team).
- **Standalone / non-cloud CLI:** When `record.Home.DB` is nil (local CLI without team DB), project `inherit` resolves to the default (`on`).
- **Loop safety:** Auto-resolving technical escalations in a lane must remain bounded (cap per lane) so a worker that keeps escalating the same technical issue eventually pauses as unrecoverable instead of looping forever.

## Approaches Considered

### Approach 1: Structured escalation rules + deterministic orchestrator switch (Selected)
- Deepen conversation prompts (`context-creator-v2.md`, `spec-judge.md`) to close gaps upfront.
- Add a pre-Strategist baseline preflight check (`build`, `typecheck`, `lint`) in `cmdRun` on fresh runs.
- Tighten Analyzer/Engineer prompts + `escalate` schema to forbid small technical escalations and classify remaining ones as `technical` vs `unrecoverable`.
- Add Team (`on`/`off`, default `on`) and Project (`inherit`/`on`/`off`, default `inherit`) switches, resolved deterministically in `orchestrator.go`.
- Fix `internal/e2e/capture.go` `as const` bug.

**Why selected:** Fast, deterministic, zero extra LLM calls, respects the factory's fixed rules, and gives teams and projects explicit control.

### Approach 2: LLM Strategist triage on every mid-run escalation (Rejected)
- Same upfront deepening, preflight, and toggles, but routes every mid-run escalation through an extra Strategist LLM call to synthesize a custom answer.
- **Why rejected:** Adds latency and token cost on every escalation and violates the fixed rule that the orchestrator never calls a model.

## Design

### 1. Conversation Phase: Push All Questions Upfront
- **`assets/prompts/context-creator-v2.md`:**
  - Add an explicit upfront-completeness rule: once the person confirms, the factory executes without interrupting them for product or behavior decisions. Walk every journey, screen, state transition, empty/error state, boundary value, and existing-repo interaction upfront and batch all open points before offering confirmation.
  - Keep the strict rule: never ask about frameworks, languages, build tools, or compiler/lint details—only product behavior, scope boundaries, and user-visible edge cases.
- **`assets/prompts/spec-judge.md`:**
  - Strengthen the `complete` and `unambiguous` checks: explicitly `fail` any requirement or scenario that leaves a product decision open that would force an Analyzer or Engineer to guess or escalate mid-run.

### 2. Pre-Strategist Repo Baseline Preflight
- **When it runs:** In `internal/cli/factory.go` (`cmdRun`), only on a fresh run (when `orchestrator.Tasks` is empty and not `*releaseOnly` and not `*replan`), right before `strategist.Route(...)`.
- **Skip condition (our call):** Skip preflight only when `*skipReview` is set or when all three static commands (`Build`, `Typecheck`, `Lint`) are empty in `project.json`. Even freshly scaffolded repos have working starter templates whose configured `Build`/`Typecheck`/`Lint` must pass before Strategist fans out lanes.
- **What it checks:** Checks out the staging tip in a temporary detached worktree and runs the project's configured non-empty baseline static checks (`Build`, `Typecheck`, `Lint`) in the verification sandbox.
- **On failure & recovery (our call):** Records a `record.EvRequestBlocked` event (with `Step: "preflight"` and structured failing command + sanitized output) and returns an actionable error explaining that the repository's base commit fails baseline checks and must be fixed before the factory starts lanes. When the user fixes `staging` and re-runs `t12 run` on the same request, preflight runs again; on pass it records `record.EvStepDone` (`Step: "preflight"`) and proceeds to Strategist. Update `internal/rollup/outcomes.go` so a subsequent `EvStepDone` (`Step: "preflight"`) or `orchestrator.EvTasks` clears a prior preflight `requestBlocked` flag, making preflight blocks cleanly recoverable on the same request.
- **`internal/e2e/capture.go` fix:** Change line 141 from:
  ```ts
  const cover = { ...options, mask: [page.locator(MOTION)] } as const;
  ```
  to:
  ```ts
  const cover = { ...options, mask: [page.locator(MOTION)] };
  ```
  so `mask` has type `Locator[]` instead of `readonly [Locator]`, eliminating the pre-existing strict TypeScript failure shown in the screenshot.

### 3. Execution Phase: Forbid Tiny Technical Escalations & Classify Remaining Ones
- **Prompt updates (`assets/prompts/analyzer-v2.md`, `assets/prompts/engineer-v2.md`):**
  - State clearly that the spec was finalized in the conversation phase and execution must not interrupt the user with technical or mechanical questions.
  - Explicitly forbid calling `escalate` for small/mechanical issues: typecheck errors, lint failures, build/test configuration, minor refactors, or routine implementation choices. Workers must fix these themselves or let the factory's fix/retry loop handle them.
  - Restrict `escalate` to two categories via a new required `category` field:
    - `"technical"`: a non-trivial architectural/technical tradeoff or repo-level constraint that cannot be settled mechanically from the spec alone.
    - `"unrecoverable"`: an error the worker genuinely cannot handle—such as a protected-file contradiction it is forbidden to edit, missing external credentials/access, an impossible/contradictory spec requirement, or a broken external dependency.
- **Tool schema & Go plumbing (`internal/roles/analyzer/analyzer.go`, `internal/roles/engineer/final.go`, `internal/roles/engineer/session.go`, `internal/orchestrator/orchestrator.go`):**
  - Add optional-with-default (or required in schema, defaulting to `"technical"` if omitted by a model) `category` (`"technical"` | `"unrecoverable"`) to `escalateArgs()` in both Analyzer and Engineer.
  - Propagate `EscalationCategory` (e.g., `Category string`) on `analyzer.Result`, `engineer.Result`, and `orchestrator.Outcome`.

### 4. Team & Project Settings Switch (`auto_resolve_technical`)
- **Team setting (`internal/access/`):**
  - Add `AutoResolveTechnical *bool` (`json:"auto_resolve_technical,omitempty"`) to `WorkspaceTeam` in `internal/access/workspaces.go` and `wsDoc` in `internal/access/db.go`.
  - Helper method `(wt WorkspaceTeam) AutoResolveTechnicalEnabled() bool` returning `true` when `wt.AutoResolveTechnical == nil` or `*wt.AutoResolveTechnical == true`.
  - Update `Store.UpdateTeam` (or add a clean options struct / parameter) and `/api/t/{slug}` handler in `internal/ui/server.go` so team admins can toggle `auto_resolve_technical` on/off.
  - Update `TeamPage` API type and `internal/ui/web/src/components/account/team/settings.tsx` to render a clear toggle switch ("Auto-resolve technical questions") with plain-language description.
- **Project setting (`internal/project/`):**
  - Add `AutoResolveTechnical string` (`json:"auto_resolve_technical,omitempty"`) to `AutonomyPrefs` in `internal/project/project.go`.
  - Valid values: `"inherit"` (default), `"on"`, `"off"`.
  - Register `"autonomy.auto_resolve_technical"` in `internal/project/schema.go` (kind `kEnum`, enum `["inherit", "on", "off"]`, `safety: false` — our call: an immediate on/off switch matching Team Settings and `qc.explorer`, without requiring a two-admin approval queue).
  - Expose `"autonomy.auto_resolve_technical"` in `plainKeys` (`internal/ui/prefs.go`) and add plain-language labels/descriptions in `internal/ui/web/src/components/project-settings/pref-labels.ts`.
- **Resolution precedence (`internal/project/autonomy.go` + `internal/cli/factory.go`):**
  - If `autonomy.level == "review"` (our call): always pause (`AutoResolveTechnical = false`), because `review` explicitly means every part waits for human OK.
  - Otherwise (`default`, `auto`, `turbo`):
    - Project `"on"` -> `true`
    - Project `"off"` -> `false`
    - Project `"inherit"` (or empty) -> Team's `AutoResolveTechnicalEnabled()` (default `true` if no team/DB).
  - Interaction with `autonomy.level`'s `AnswerQuestions` (our call): `auto_resolve_technical` becomes the explicit switch controlling technical question auto-resolution across `default`, `auto`, and `turbo`. When effective `on`, the lane auto-resolves up to `AutoResolveCap` (`3`, or `max(3, au.AnswerQuestions)`) technical escalations; when effective `off`, technical escalations are never auto-resolved (`0`), even on `auto`/`turbo`. Update `autonomy.level` help text in `internal/project/schema.go` accordingly.

### 5. Orchestrator Auto-Resolve Behavior (`internal/orchestrator/orchestrator.go`)
- Add `AutoResolveTechnical bool` and `AutoResolveCap int` (default `3` per lane when `AutoResolveTechnical` is true and `AutoResolveCap == 0`) to `orchestrator.Config`.
- When a step returns `out.Question != ""`:
  1. **Unrecoverable escalation (`out.Category == "unrecoverable"`):** Always pauses the lane and asks the user (never auto-resolved, regardless of switch or autonomy level).
  2. **Technical escalation (`out.Category == ""` or `"technical"`):**
     - If `cfg.AutoResolveTechnical` is `true` and `state.answers < effectiveCap`:
       - Auto-answer using the worker's `out.Recommended` option if non-empty (framed clearly as: `"Auto-resolved technical question: proceed with the recommended option: <recommended>. Record what you chose and why in your report."`), otherwise fall back to `AnswerForYou`.
       - Record a `record.Decision` with `Kind: "auto-resolved-technical"`, `DecidedForYou: true`, `Changeable: true`, `Question: out.Question`, `Choice: <chosen>`, `Reason: "Auto-resolve technical questions is enabled; took the recommended technical path without pausing the run."`.
       - Increment `state.answers` and resume the step immediately without emitting `EvQuestion` or pausing the lane.
     - Otherwise (switch is `off`, `autonomy.level == "review"`, or auto-resolve cap reached): emit `EvQuestion` and pause the lane for the user as today.

## What's Left to the Builder

- Exact UI styling/layout of the Team Settings toggle (following existing `Tile`, `Label`, `Switch`/checkbox patterns in `internal/ui/web/`).
- Exact wording of the preflight error message and event detail fields so they render cleanly in the existing Blocked/Needs-You UI.
- Unit tests covering:
  - Team + Project setting precedence (`inherit`/`on`/`off`, nil DB fallback, backward-compatible JSON loading).
  - Orchestrator auto-resolve on `technical` vs pause on `unrecoverable`, cap enforcement, and switch-off behavior.
  - `escalate` category validation in Analyzer and Engineer.
  - Pre-Strategist baseline preflight pass/fail/skip behavior.
  - `internal/e2e/capture.go` generated TypeScript no longer uses `as const` on `cover`.
  - Team & Project settings UI tests.
