# Upfront Questions & Auto-Resolve Technical Decisions Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Push all clarifying questions upfront into the conversation phase, catch broken repo baselines before Strategist starts, forbid small technical escalations mid-run, and add a Team + Project on/off switch for auto-resolving remaining technical questions in the orchestrator.

**Architecture:** Seven focused, independently testable tasks across prompts, `e2e/capture.go`, role escalation schemas, `access`/`project` settings, `orchestrator` auto-resolve, `cli` pre-Strategist preflight + rollup recovery, and Team/Project settings UI. All orchestrator routing stays 100% deterministic in Go with zero extra LLM calls.

**Tech Stack:** Go 1.24+, TypeScript/React/Vitest (`internal/ui/web`), PostgreSQL JSONB (`workspaces.doc`), `.t12/preferences.json`, embedded Markdown prompts (`assets/prompts/`).

**Spec:** [2026-12-05-upfront-questions-auto-resolve-design.md](file:///home/thearesia/Projects/turbo-12f-cloud/docs/superpowers/specs/2026-12-05-upfront-questions-auto-resolve-design.md)

## Global Constraints

- **Deterministic orchestrator:** Every orchestrator routing/auto-answer decision is plain Go code; the orchestrator never calls a model (`internal/project/schema.go`).
- **Backward compatibility:** Existing `.t12/preferences.json` files without `autonomy.auto_resolve_technical` load cleanly as `"inherit"`; existing `workspaces` JSONB rows without `auto_resolve_technical` load cleanly as `true` (`on`).
- **Standalone CLI:** When `record.Home.DB` is nil, project `"inherit"` resolves to `true` (`on`).
- **`review` autonomy always pauses:** When `autonomy.level == "review"`, `AutoResolveTechnical` resolves to `false`.
- **Unrecoverable always pauses:** Escalations with `category == "unrecoverable"` are never auto-resolved in any mode.
- **No code comments** on added lines in production code unless matching existing repo conventions; follow existing Go/TS style in this repo.

## Review Focus

1. **Omitted or unknown `category` from a model's `escalate` call:** A worker model may omit `category` or pass an unexpected string; validation must default empty to `"technical"` and reject invalid values with a clear error message. (Pinned in Task 3.)
2. **Explicit `auto_resolve_technical = "off"` combined with `autonomy.level = "auto"` or `"turbo"`:** Turning the switch off must suppress technical auto-resolution completely (cap `0`), rather than falling back to `AnswerQuestions`. (Pinned in Task 4 & Task 5.)
3. **Auto-resolve loop cap:** If a worker keeps escalating technical questions in the same lane, auto-resolution must stop at `AutoResolveCap` (`3`) and surface the question to a human instead of looping forever. (Pinned in Task 5.)
4. **Recovering a preflight-blocked request:** Fixing `staging` and re-running `t12 run` on the same request after a preflight `EvRequestBlocked` must run preflight again, emit `EvStepDone` (`Step: "preflight"`), clear `r.requestBlocked` in `internal/rollup/outcomes.go`, and queue Strategist tasks. (Pinned in Task 6.)
5. **Team admin toggling `auto_resolve_technical` without changing name/description:** `TeamSettings` dirty-state check and `POST /api/t/{slug}` must persist `auto_resolve_technical=false` explicitly (distinguishing explicit `false` from omitted/nil). (Pinned in Task 4 & Task 7.)

---

### Task 1: Fix `e2e/t12/capture.ts` `as const` TypeScript bug

**Files:**
- Modify: `internal/e2e/capture.go:140-143`
- Test: `internal/e2e/capture_test.go` (create or add to existing test file in `internal/e2e/`)

**Interfaces:**
- Consumes: `e2e.Support(c spec.Change) map[string]string`
- Produces: Generated `e2e/t12/capture.ts` where `cover` does not use `as const` on the `mask` array.

- [ ] **Step 1: Write the failing test**

Add a test `TestSupportCaptureMaskIsMutableArray` in `internal/e2e/capture_test.go` calling `Support(spec.Change{})`, reading `files[CapturePath]`, and asserting it contains `const cover = { ...options, mask: [page.locator(MOTION)] };` and does NOT contain `mask: [page.locator(MOTION)] } as const`.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/e2e/... -run TestSupportCaptureMaskIsMutableArray -v`
Expected: FAIL because `capture.go:141` still has `as const`.

- [ ] **Step 3: Fix line 141 in `internal/e2e/capture.go`**

Remove ` as const` from `const cover = { ...options, mask: [page.locator(MOTION)] } as const;` so `mask` is typed as `Locator[]` instead of `readonly [Locator]`.

- [ ] **Step 4: Run tests to verify pass**

Run: `go test ./internal/e2e/... -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/e2e/capture.go internal/e2e/capture_test.go
git commit -m "fix(e2e): remove as const from capture.ts screenshot mask options"
```

---

### Task 2: Deepen conversation phase and spec-judge prompts

**Files:**
- Modify: `assets/prompts/context-creator-v2.md`
- Modify: `assets/prompts/spec-judge.md`
- Test: `tests/unit/ctx_prompt_test.go` (or existing prompt/context tests)

**Interfaces:**
- Consumes: Embedded prompt assets loaded by `internal/roles/context/`
- Produces: Stronger upfront-questioning contract in `context-creator-v2.md` and `spec-judge.md`.

- [ ] **Step 1: Write a test checking the prompt contract**

In `internal/roles/context/` (e.g., `prompt_contract_test.go`), read `assets/prompts/context-creator-v2.md` and `assets/prompts/spec-judge.md` via `assets.ReadFile` (or repo path) and assert:
- `context-creator-v2.md` states that once confirmed, execution runs without interrupting the person for product/behavior decisions, and instructs probing all state transitions, empty/error states, boundary values, and existing-repo interactions upfront.
- `spec-judge.md` states that any requirement or scenario leaving an open product decision that would force an Analyzer or Engineer to guess or escalate mid-run must `fail`.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/roles/context/... -run TestUpfrontPromptContract -v`
Expected: FAIL

- [ ] **Step 3: Update `assets/prompts/context-creator-v2.md` and `assets/prompts/spec-judge.md`**

- In `assets/prompts/context-creator-v2.md` under `## Open points`: state that once the person confirms, the factory executes without interrupting them for product or behavior decisions, so every open product question (journey steps, state transitions, empty/loading/error states, boundary values, existing-repo interactions, and scope limits) must be asked upfront in batches before confirmation, while still never asking about frameworks, languages, build tools, or compiler/lint details.
- In `assets/prompts/spec-judge.md`: clarify under `unambiguous` / `complete` and the final `fail` paragraph that any requirement or scenario leaving a product decision open that would force an Analyzer or Engineer to guess or ask the person mid-run must `fail`.

- [ ] **Step 4: Run tests to verify pass**

Run: `go test ./internal/roles/context/... -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add assets/prompts/context-creator-v2.md assets/prompts/spec-judge.md internal/roles/context/prompt_contract_test.go
git commit -m "feat(context): push all clarifying questions upfront before execution"
```

---

### Task 3: Forbid small technical escalations and add `category` to Analyzer & Engineer `escalate`

**Files:**
- Modify: `assets/prompts/analyzer-v2.md`
- Modify: `assets/prompts/engineer-v2.md`
- Modify: `internal/roles/analyzer/analyzer.go`
- Modify: `internal/roles/engineer/final.go`
- Modify: `internal/roles/engineer/session.go`
- Modify: `internal/roles/engineer/engineer.go`
- Modify: `internal/orchestrator/orchestrator.go` (add `Category string` to `Outcome`)
- Modify: `internal/cli/run_steps.go` (wire `Category` from Analyzer and Engineer into `orchestrator.Outcome`)
- Test: `tests/unit/analyzer/analyzer_test.go` and `internal/roles/engineer/` tests

**Interfaces:**
- Consumes: `escalate` tool call arguments `{question, options, recommended, technical, category}`
- Produces:
  - Constants `EscalationTechnical = "technical"`, `EscalationUnrecoverable = "unrecoverable"` (in `orchestrator` or `record`, reused across roles)
  - `analyzer.Result.QuestionCategory string`
  - `engineer.Result.QuestionCategory string`
  - `orchestrator.Outcome.Category string`

- [ ] **Step 1: Write failing tests for escalation `category` parsing and validation**

Add tests in `tests/unit/analyzer/analyzer_test.go` (and engineer unit tests) verifying:
1. `escalate` with `category: "technical"` populates `QuestionCategory == "technical"`.
2. `escalate` with `category: "unrecoverable"` populates `QuestionCategory == "unrecoverable"`.
3. `escalate` omitting `category` defaults `QuestionCategory` to `"technical"` (Review Focus #1).
4. `escalate` with an invalid `category` (e.g. `"maybe"`) is rejected with a clear validation error naming `"technical"` and `"unrecoverable"` (Review Focus #1).

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./tests/unit/analyzer/... ./internal/roles/engineer/... -v`
Expected: FAIL (`QuestionCategory` does not exist yet).

- [ ] **Step 3: Update prompts, schemas, result structs, and `run_steps.go`**

- Add `EscalationTechnical = "technical"` and `EscalationUnrecoverable = "unrecoverable"` in `internal/orchestrator/orchestrator.go` (and `Category string` on `Outcome`).
- In `internal/roles/analyzer/analyzer.go`:
  - Add `"category"` (`schema.Enum("technical", "unrecoverable")`) to `escalateArgs()`.
  - Validate `category` in `ToolEscalate` handler: empty defaults to `"technical"`, anything other than `"technical"` or `"unrecoverable"` returns `false, "escalate category must be \"technical\" or \"unrecoverable\"", false`.
  - Store `escalCategory` and expose `Result.QuestionCategory`.
- In `internal/roles/engineer/final.go`, `session.go`, `engineer.go`:
  - Same `"category"` property in `escalateArgs()`, same validation/defaulting in `session.go`, expose `Result.QuestionCategory`.
- In `internal/cli/run_steps.go`:
  - Pass `Category: r.QuestionCategory` in both Analyzer (`~line 115`) and Engineer (`~line 204`) `orchestrator.Outcome` literals.
- In `assets/prompts/analyzer-v2.md` and `assets/prompts/engineer-v2.md`:
  - Under `## Finishing` (`escalate`): state clearly that the spec was finalized in the conversation phase, **forbid** calling `escalate` for small/mechanical issues (typecheck errors, lint failures, build/test wiring, routine implementation choices), and document `category: "technical" | "unrecoverable"` with concrete examples of each.

- [ ] **Step 4: Run tests to verify pass**

Run: `go test ./tests/unit/analyzer/... ./internal/roles/engineer/... ./internal/cli/... -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add assets/prompts/analyzer-v2.md assets/prompts/engineer-v2.md internal/roles/analyzer/ internal/roles/engineer/ internal/orchestrator/orchestrator.go internal/cli/run_steps.go tests/unit/analyzer/
git commit -m "feat(roles): classify escalations as technical or unrecoverable and forbid minor technical escalations"
```

---

### Task 4: Add `auto_resolve_technical` setting to Team and Project with precedence resolution

**Files:**
- Modify: `internal/access/workspaces.go`
- Modify: `internal/access/db.go`
- Modify: `internal/project/project.go`
- Modify: `internal/project/schema.go`
- Modify: `internal/project/autonomy.go`
- Test: `internal/access/workspaces_test.go`, `internal/project/autonomy_test.go` (or existing project tests)

**Interfaces:**
- Consumes: `access.WorkspaceTeam`, `project.Preferences`, `project.Autonomy`
- Produces:
  - `WorkspaceTeam.AutoResolveTechnical *bool` (`json:"auto_resolve_technical,omitempty"`)
  - `(wt WorkspaceTeam) AutoResolveTechnicalEnabled() bool` (returns `true` when nil or `*wt.AutoResolveTechnical`)
  - `(s Store) UpdateTeamSettings(by User, slug, name, description string, autoResolveTechnical *bool) (WorkspaceTeam, error)` (or update `UpdateTeam` keeping existing callers clean)
  - Constants `AutoResolveInherit = "inherit"`, `AutoResolveOn = "on"`, `AutoResolveOff = "off"` and `AutoResolveModes = []string{AutoResolveInherit, AutoResolveOn, AutoResolveOff}` in `internal/project`
  - `AutonomyPrefs.AutoResolveTechnical string` (`json:"auto_resolve_technical,omitempty"`)
  - `Autonomy.AutoResolveTechnical bool` and `Autonomy.AutoResolveCap int`
  - `(p Preferences) ResolveAutonomyWithTeam(override string, teamAutoResolve bool) Autonomy` (with `ResolveAutonomy(override string)` delegating with `teamAutoResolve = true`)

- [ ] **Step 1: Write failing unit tests for Team and Project settings + precedence**

In `internal/access/workspaces_test.go`:
- Verify a newly created or legacy `WorkspaceTeam` (nil `AutoResolveTechnical`) returns `AutoResolveTechnicalEnabled() == true`.
- Verify updating a team with `autoResolveTechnical = false` persists `false` across DB round-trip (`rows()` / reload) and `AutoResolveTechnicalEnabled() == false` (Review Focus #5).
- Verify toggling back to `true` persists `true`.

In `internal/project/` test file:
- Verify `DefaultPreferences()` sets `Autonomy.AutoResolveTechnical == "inherit"`.
- Verify legacy JSON without `auto_resolve_technical` loads cleanly and validates.
- Verify precedence matrix for `ResolveAutonomyWithTeam`:
  - `review` level -> `AutoResolveTechnical == false` regardless of project `"on"` or team `true`.
  - `default`/`auto`/`turbo` + project `"inherit"` + team `true` -> `true` (cap `3`).
  - `default`/`auto`/`turbo` + project `"inherit"` + team `false` -> `false` (cap `0`).
  - `default`/`auto`/`turbo` + project `"on"` + team `false` -> `true` (cap `3`).
  - `default`/`auto`/`turbo` + project `"off"` + team `true` -> `false` (cap `0`, even on `auto`/`turbo`, Review Focus #2).
- Verify `autonomy.auto_resolve_technical` is registered in `preferenceSettings` with `Safety == false`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/access/... ./internal/project/... -v`
Expected: FAIL

- [ ] **Step 3: Implement Team & Project settings and precedence resolution**

- In `internal/access/workspaces.go`: add `AutoResolveTechnical *bool` to `WorkspaceTeam`, add `AutoResolveTechnicalEnabled() bool`, and update `UpdateTeam` (or add `UpdateTeamSettings` and have `UpdateTeam` call it with `nil` to preserve existing value).
- In `internal/access/db.go`: add `AutoResolveTechnical *bool` to `wsDoc` and copy it both when reading from DB (`readState`) and writing (`rows()`).
- In `internal/project/project.go`: add `AutoResolveTechnical string` to `AutonomyPrefs`, default to `AutoResolveInherit` in `DefaultPreferences()` and when empty during load/normalize.
- In `internal/project/schema.go`: register `autonomy.auto_resolve_technical` (`kEnum`, `AutoResolveModes`, `safety: false`) and update `autonomy.level` help text.
- In `internal/project/autonomy.go`: implement `ResolveAutonomyWithTeam(override string, teamAutoResolve bool) Autonomy` with the exact precedence matrix above (`DefaultAutoResolveCap = 3`), and have `ResolveAutonomy(override string)` call `p.ResolveAutonomyWithTeam(override, true)`.

- [ ] **Step 4: Run tests to verify pass**

Run: `go test ./internal/access/... ./internal/project/... -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/access/ internal/project/
git commit -m "feat(settings): add team and project auto_resolve_technical switch with precedence"
```

---

### Task 5: Deterministic auto-resolve in Orchestrator & `cmdRun` wiring

**Files:**
- Modify: `internal/orchestrator/orchestrator.go`
- Modify: `internal/cli/factory.go`
- Test: `tests/unit/orchestrator/autonomy_test.go`

**Interfaces:**
- Consumes: `Outcome.Category`, `Autonomy.AutoResolveTechnical`, `Autonomy.AutoResolveCap`, `access.State.TeamOfProject(project string)`
- Produces:
  - `orchestrator.Config.AutoResolveTechnical bool`
  - `orchestrator.Config.AutoResolveCap int`
  - Deterministic auto-answer using `out.Recommended` (or `AnswerForYou` fallback) with `Decision{Kind: "auto-resolved-technical", DecidedForYou: true, Changeable: true}`

- [ ] **Step 1: Write failing orchestrator tests**

In `tests/unit/orchestrator/autonomy_test.go`, add tests verifying:
1. `AutoResolveTechnical: true` + `Outcome{Question: "...", Recommended: "Use option A", Category: "technical"}`: does NOT emit `EvQuestion`, writes a `Decision` with `Kind == "auto-resolved-technical"` and `Choice` containing `"Use option A"`, passes `"Use option A"` in `ctx.Resume`, and completes the lane.
2. `AutoResolveTechnical: true` + `Outcome{Question: "...", Category: "unrecoverable"}`: NEVER auto-resolves; emits `EvQuestion` and pauses the lane.
3. `AutoResolveTechnical: false` (even if `AnswerQuestions > 0`) + `Outcome{Question: "...", Category: "technical"}`: emits `EvQuestion` and pauses the lane (Review Focus #2).
4. `AutoResolveTechnical: true` + `AutoResolveCap: 3`: auto-resolves the first 3 technical escalations in a lane, then pauses with `EvQuestion` on the 4th (Review Focus #3).

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./tests/unit/orchestrator/... -v`
Expected: FAIL

- [ ] **Step 3: Implement Orchestrator auto-resolve and `cmdRun` team lookup**

- In `internal/orchestrator/orchestrator.go`:
  - Add `AutoResolveTechnical bool` and `AutoResolveCap int` to `Config`.
  - In the `if out.Question != ""` block (`~lines 695-722`):
    - Only auto-resolve when `out.Category != EscalationUnrecoverable && cfg.AutoResolveTechnical`.
    - Compute `cap := cfg.AutoResolveCap; if cap <= 0 { cap = 3 }`.
    - If `state.answers < cap`, call `autoResolveTechnical(cfg, id, step, out)` which picks `out.Recommended` (or falls back to `AnswerForYou`), records `record.Decision{Kind: "auto-resolved-technical", ...}`, appends `EvAnswer` with `by: answeredByFactory`, increments `state.answers`, appends the answer to `ctx.Resume`, and retries (`i--; continue`).
    - Otherwise emit `EvQuestion` (including `"category": out.Category` in `qDetail` when non-empty) and pause the lane.
- In `internal/cli/factory.go`:
  - Resolve `teamAutoResolve := true`; when `s.h.DB != nil`, read `access.Open(s.h.DB).Read()`, look up `wt, ok := st.TeamOfProject(s.p.Name)`, and if `ok`, set `teamAutoResolve = wt.AutoResolveTechnicalEnabled()`.
  - Call `s.au = s.prefs.ResolveAutonomyWithTeam(os.Getenv(project.AutonomyEnv), teamAutoResolve)`.
  - Pass `AutoResolveTechnical: s.au.AutoResolveTechnical, AutoResolveCap: s.au.AutoResolveCap` into `orchestrator.Config`.

- [ ] **Step 4: Run tests to verify pass**

Run: `go test ./tests/unit/orchestrator/... ./internal/cli/... -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/orchestrator/orchestrator.go internal/cli/factory.go tests/unit/orchestrator/autonomy_test.go
git commit -m "feat(orchestrator): auto-resolve technical escalations when switch is enabled"
```

---

### Task 6: Pre-Strategist repo baseline preflight check & recoverable preflight block

**Files:**
- Create: `internal/cli/preflight.go`
- Modify: `internal/cli/factory.go`
- Modify: `internal/rollup/outcomes.go`
- Test: `internal/cli/preflight_test.go`, `internal/rollup/outcomes_test.go` (or existing rollup test)

**Interfaces:**
- Consumes: `s.cmds` (`Build`, `Typecheck`, `Lint`), `gitio.Exec.DetachedCheckout`, `runner.Run` / sandbox execution
- Produces:
  - `runBaselinePreflight(in preflightInput) error` in `internal/cli/preflight.go`
  - Emits `EvRequestBlocked` (`Step: "preflight"`) on baseline failure and `EvStepDone` (`Step: "preflight"`) on pass
  - `internal/rollup/outcomes.go`: clears `r.requestBlocked` when `EvStepDone` (`Step == "preflight"`) or `orchestrator.EvTasks` occurs after a preflight block

- [ ] **Step 1: Write failing tests for preflight and rollup recovery**

In `internal/cli/preflight_test.go`:
1. Skips cleanly (no exec calls) when `Build`, `Typecheck`, and `Lint` are all empty.
2. Runs non-empty static commands in order (`build`, `typecheck`, `lint`), records `EvStepDone` (`Step: "preflight"`) when all pass.
3. Stops on first failing command, records `EvRequestBlocked` (`Step: "preflight"`, `Detail["command"]`, `Detail["reason"]`), and returns an error naming the failing step and advising to fix `staging` before running.
4. Re-running preflight after fixing `staging` records `EvStepDone` (`Step: "preflight"`) and succeeds (Review Focus #4).

In `internal/rollup/`:
5. Verify a request event stream containing `EvRequestBlocked (Step: "preflight")` followed by `EvStepDone (Step: "preflight")` and `EvTasks` is NOT marked as `requestBlocked` in `outcomes.go` (Review Focus #4).

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/cli/... -run TestBaselinePreflight -v && go test ./internal/rollup/... -v`
Expected: FAIL

- [ ] **Step 3: Implement `internal/cli/preflight.go`, wire into `cmdRun`, and update `outcomes.go`**

- Create `internal/cli/preflight.go` with `preflightInput` (injectable `Exec func(runner.Spec) (runner.Observation, error)` for fast deterministic unit tests) and `runBaselinePreflight`.
- In `internal/cli/factory.go`: right before `strategist.Route(...)` (when `len(existing) == 0 && !*releaseOnly && !*skipReview`), call `s.runPreflight(*req, b.repo)`.
- In `internal/rollup/outcomes.go`: track whether `r.requestBlocked` came from `"preflight"` (or clear `r.requestBlocked = false` when `e.Type == record.EvStepDone && e.Step == "preflight"` or `e.Type == orchestrator.EvTasks`).

- [ ] **Step 4: Run tests to verify pass**

Run: `go test ./internal/cli/... ./internal/rollup/... -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/cli/preflight.go internal/cli/preflight_test.go internal/cli/factory.go internal/rollup/outcomes.go
git commit -m "feat(cli): add pre-Strategist baseline preflight check with clean recovery"
```

---

### Task 7: Team Settings & Project Settings UI switches

**Files:**
- Modify: `internal/ui/teams.go`
- Modify: `internal/ui/prefs.go`
- Modify: `internal/ui/web/src/api/types.ts`
- Modify: `internal/ui/web/src/components/account/team/settings.tsx`
- Modify: `internal/ui/web/src/components/project-settings/pref-labels.ts`
- Test: `internal/ui/account_test.go` (or team handler test), `internal/ui/web/src/pages/team.test.tsx`, `internal/ui/web/src/pages/settings.test.tsx`

**Interfaces:**
- Consumes: `WorkspaceTeam.AutoResolveTechnicalEnabled()`, `Store.UpdateTeamSettings(...)`, `autonomy.auto_resolve_technical` project preference
- Produces:
  - `teamDetailPage.AutoResolveTechnical bool` (`json:"autoResolveTechnical"`)
  - `POST /api/t/{team}` accepts optional `auto_resolve_technical` (`"true"` / `"false"`)
  - `TeamPage.autoResolveTechnical: boolean` in TypeScript
  - Toggle control in `TeamSettings` (`settings.tsx`) and labeled preference in `ProjectSettings` (`pref-labels.ts` + `plainKeys`)

- [ ] **Step 1: Write failing backend & frontend tests**

- In Go (`internal/ui/`): test `GET /api/t/{team}` returns `autoResolveTechnical: true` by default, and `POST /api/t/{team}` with `auto_resolve_technical=false` persists and returns `autoResolveTechnical: false` on subsequent `GET` (Review Focus #5).
- In `internal/ui/web/src/pages/team.test.tsx`: test that `TeamSettings` renders the "Auto-resolve technical questions" toggle, toggling it enables Save even when name/description are unchanged, and submitting sends `auto_resolve_technical: "false"` (Review Focus #5).
- In `internal/ui/web/src/pages/settings.test.tsx` (or `pref-labels` test): verify `prefLabel("autonomy.auto_resolve_technical")` returns `"Auto-resolve technical questions"` and `plainKeys` includes it.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/ui/... -run TestTeam -v` and `npm --prefix internal/ui/web test -- --run src/pages/team.test.tsx`
Expected: FAIL

- [ ] **Step 3: Implement Team & Project UI switches**

- In `internal/ui/teams.go`:
  - Add `AutoResolveTechnical bool` (`json:"autoResolveTechnical"`) to `teamDetailPage` and populate it from `wt.AutoResolveTechnicalEnabled()`.
  - In `updateTeam`: parse `r.PostFormValue("auto_resolve_technical")` when present (`"true"` / `"false"`) into `*bool` and pass to `s.Access.UpdateTeamSettings(...)`.
- In `internal/ui/prefs.go`:
  - Add `"autonomy.auto_resolve_technical"` to `plainKeys`.
- In `internal/ui/web/src/api/types.ts`:
  - Add `autoResolveTechnical?: boolean` to `TeamPage`.
- In `internal/ui/web/src/components/account/team/settings.tsx`:
  - Add checkbox/switch state `autoResolve` initialized from `d.autoResolveTechnical ?? true`, include `autoResolve !== (d.autoResolveTechnical ?? true)` in `dirty`, send `auto_resolve_technical: autoResolve ? "true" : "false"` in `POST /api/t/{slug}`, and show read-only status for non-admins.
- In `internal/ui/web/src/components/project-settings/pref-labels.ts`:
  - Add `"autonomy.auto_resolve_technical": "Auto-resolve technical questions"` to `labels`.

- [ ] **Step 4: Run Go tests, frontend tests, and frontend typecheck/build**

Run:
```bash
go test ./internal/ui/... -v
npm --prefix internal/ui/web test -- --run src/pages/team.test.tsx src/pages/settings.test.tsx
npm --prefix internal/ui/web run typecheck
```
Expected: All PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/ui/
git commit -m "feat(ui): add auto-resolve technical questions toggle to team and project settings"
```
