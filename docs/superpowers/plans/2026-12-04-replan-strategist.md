# Send Back to Strategist (Re-Plan Map / Lanes) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let users with build permission send a conversation back to the Strategist from the `Map` tile to re-plan all unfinished lanes while preserving already-merged lanes, behind an explicit confirmation dialog.

**Architecture:** Introduce an append-only `EvLaneSuperseded` (`"lane-superseded"`) event handled alongside `EvLaneSplit` across `orchestrator`, `rollup`, `observer`, and `release`. Extend `strategist.Plan` to accept user feedback, already-completed lanes, and a starting task number (`StartID`), and wire `t12 run --replan --note ...` through both local CLI and `cmd/t12-cloud-worker`, exposed via `POST /api/c/{id}/replan` and a confirmation dialog in `MapTile`.

**Tech Stack:** Go (`internal/orchestrator`, `internal/rollup`, `internal/roles/strategist`, `internal/cli`, `internal/ui`, `cmd/t12-cloud-worker`), React 19 + TypeScript + Tailwind v4 + Base UI Optics (`internal/ui/web`), Vitest (`bunx vp test run`), `go test`.

**Spec:** [docs/superpowers/specs/2026-12-04-replan-strategist-design.md](../specs/2026-12-04-replan-strategist-design.md)

## Global Constraints

- Append-only event log: never delete or mutate prior `EvTaskAdded` events; supersede unfinished lanes with `EvLaneSuperseded = "lane-superseded"`.
- Atomic on failure: validate the Strategist's new plan *before* appending `EvLaneSuperseded` or `EvTaskAdded`, so a planner error leaves the current Map untouched.
- Never revert or re-plan already-merged lanes (`EvLaneDone`); their criteria stay satisfied.
- Never allow re-plan while `buildBusy(id) || actionBusy(id)` is true (`409 Conflict`) or after release (`d.release.state === "delivered"`).
- Pause after updating the Map so the user reviews the new lanes before clicking **Build it**.
- Disabled button with a reason uses `focusableWhenDisabled` inside a `Tip` (`DESIGN.md` §7); commits carry DCO sign-off (`git commit -s`).

## Review Focus

1. **Strategist failure leaves existing Map intact:** If `strategist.Plan` errors or returns invalid JSON during `--replan`, zero `EvLaneSuperseded` events are appended and all existing lanes remain active.
2. **Repeated re-plans keep non-colliding IDs:** Re-planning twice (`t1..t3` → `t4..t5` → `t6..t7`) computes `NextTaskNumber` from *all* historical `EvTaskAdded` events (including superseded ones), never reusing `t1..t5`.
3. **All lanes already merged:** Calling `POST /api/c/{id}/replan` or `t12 run --replan` when every active lane has `EvLaneDone` returns `409 Conflict` (`"all lanes are already merged"`).
4. **Paused / stuck lane cleared on supersede:** When a lane in `EvProblem` (stuck/paused) is superseded, `orchestrator.Paused` and `laneReducer` no longer report it as stuck or needing attention.
5. **Active build conflict:** `POST /api/c/{id}/replan` rejects with `409 Conflict` when `buildBusy` or `actionBusy` is true, and the UI button stays disabled with a tooltip reason.

---

### Task 1: Supersede event in `orchestrator`, `rollup`, `observer`, and `release`

**Files:**
- Modify: `internal/orchestrator/orchestrator.go:38-45,547-582,875-925,1045-1085`
- Modify: `internal/rollup/lane_reducer.go:77-125,234-245`
- Modify: `internal/rollup/reviewfocus.go:305-315`
- Modify: `internal/observer/kinds.go:380-385`
- Modify: `internal/roles/release/gatefor.go:65-75`
- Test: `internal/orchestrator/replan_event_test.go`, `internal/rollup/lane_reducer_test.go`

**Interfaces:**
- Consumes: `record.Home`, `record.Event`, `strategist.Task`
- Produces:
  - `orchestrator.EvLaneSuperseded = "lane-superseded"`
  - `orchestrator.Tasks(h record.Home, req string) ([]strategist.Task, error)` (skips superseded lanes)
  - `orchestrator.NextTaskNumber(h record.Home, req string) (int, error)` (1 + max numeric `t<N>` across all historical `EvTaskAdded` events, including superseded)
  - `orchestrator.SupersedeLanes(h record.Home, req string, lanes []string, reason, by string) error`
  - `orchestrator.AppendTasks(h record.Home, req string, tasks []strategist.Task) error` (appends `EvTaskAdded` even when prior tasks exist)

- [ ] **Step 1: Write failing tests for `EvLaneSuperseded` in `internal/rollup/lane_reducer_test.go` and `internal/orchestrator/replan_event_test.go`**

In `internal/rollup/lane_reducer_test.go`, add `TestSupersededLaneIsExcludedFromActiveTasksAndClearsRunning`:
```go
func TestSupersededLaneIsExcludedFromActiveTasksAndClearsRunning(t *testing.T) {
	events := []record.Event{
		{Lane: "t1", Type: orchestrator.EvTaskAdded, Detail: map[string]any{"id": "t1", "title": "Merged"}},
		{Lane: "t1", Step: orchestrator.Merge, Type: record.EvLaneDone, TS: 1000},
		{Lane: "t2", Type: orchestrator.EvTaskAdded, Detail: map[string]any{"id": "t2", "title": "Stuck"}},
		{Lane: "t2", Step: orchestrator.Engineer, Type: record.EvProblem, Detail: map[string]any{"reason": "blocked"}, TS: 1010},
		{Lane: "t2", Type: orchestrator.EvLaneSuperseded, Detail: map[string]any{"reason": "re-plan", "by": "ada@example.com"}, TS: 1020},
		{Lane: "t3", Type: orchestrator.EvTaskAdded, Detail: map[string]any{"id": "t3", "title": "Replacement"}},
	}
	lr := reduceLanes(events)
	tasks := lr.tasks()
	if len(tasks) != 2 || tasks[0].Lane != "t1" || tasks[1].Lane != "t3" {
		t.Fatalf("tasks = %+v, want [t1, t3]", tasks)
	}
}
```
In `internal/orchestrator/replan_event_test.go`, add `TestNextTaskNumberAndSupersedeFilter` verifying:
- `NextTaskNumber` returns `4` after `t1`, `t2`, `t3` (even after `t2`, `t3` are superseded) and `6` after `t4`, `t5` are added and superseded (covers Review Focus #2).
- `Tasks` excludes superseded lanes and includes newly appended ones via `AppendTasks`.
- `Paused` excludes a lane that had `EvProblem` followed by `EvLaneSuperseded` (covers Review Focus #4).

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/rollup ./internal/orchestrator -run "TestSupersededLane|TestNextTaskNumber"`
Expected: FAIL (`EvLaneSuperseded` undefined)

- [ ] **Step 3: Implement `EvLaneSuperseded`, `NextTaskNumber`, `SupersedeLanes`, `AppendTasks`, and consumer filters**

- In `internal/orchestrator/orchestrator.go`:
  - Add `EvLaneSuperseded = "lane-superseded"`.
  - Update `Tasks` to collect superseded lane IDs first and skip them.
  - Add `NextTaskNumber(h, req)` scanning all `EvTaskAdded` lane IDs matching `t<digits>` and returning `max + 1` (minimum `1`).
  - Add `SupersedeLanes(h, req, lanes, reason, by)` appending `EvLaneSuperseded` for each lane, and `AppendTasks(h, req, tasks)` appending `EvTaskAdded` for each task.
  - Update `Paused` and `AnswerLane` so `EvLaneSuperseded` clears `stuck[e.Lane]` / `waiting[e.Lane]` / `sentBack`.
- In `internal/rollup/lane_reducer.go`:
  - Add `superseded bool` to `reducedLane`, handle `case e.Type == orchestrator.EvLaneSuperseded:` (setting `l.superseded = true`, closing any `NodeRunning` step timestamp), and skip `l.superseded` alongside `l.split` in `tasks()`.
- In `internal/rollup/reviewfocus.go`, `internal/observer/kinds.go`, and `internal/roles/release/gatefor.go`:
  - Include `orchestrator.EvLaneSuperseded` alongside `orchestrator.EvLaneSplit`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test -count=1 ./internal/rollup ./internal/orchestrator ./internal/roles/release ./internal/observer`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/orchestrator/ internal/rollup/ internal/observer/ internal/roles/release/
git commit -s -m "feat(orchestrator): add EvLaneSuperseded event and active-task filtering"
```

---

### Task 2: Strategist partial-scope re-planning (`Feedback`, `CompletedTasks`, `StartID`)

**Files:**
- Modify: `internal/roles/strategist/plan.go:29-165,245-424`
- Modify: `assets/prompts/strategist-plan.md:1-22`
- Test: `internal/roles/strategist/replan_test.go`

**Interfaces:**
- Consumes: `spec.Change`, `strategist.Task`
- Produces:
  - Extended `strategist.PlanInput` and `strategist.RouteInput` fields: `Feedback string`, `CompletedTasks []Task`, `StartID int`
  - `validatePlan(c spec.Change, ans planAnswer, completed []Task, startID int) ([]Task, string)`

- [ ] **Step 1: Write failing tests in `internal/roles/strategist/replan_test.go`**

Test `validatePlan` with a 2-capability change (`R1`/`S1` and `R2`/`S2`):
- When `completed` covers `R1`/`S1` and `startID = 5`, a plan covering only `R2`/`S2` succeeds and assigns ID `"t5"`.
- If the plan duplicates an already-completed criterion (`R1`), `validatePlan` rejects it with a clear message naming `R1`.
- If the plan omits an uncovered criterion (`R2`), `validatePlan` rejects it naming `R2`.
- When `completed` is empty and `startID = 0`, existing behavior (`t1`, `t2`, … covering all criteria) is unchanged.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/roles/strategist -run TestValidatePlanReplan`
Expected: FAIL (signature mismatch on `validatePlan`)

- [ ] **Step 3: Implement `Feedback`, `CompletedTasks`, `StartID` in `plan.go` and update `strategist-plan.md`**

- Add `Feedback string`, `CompletedTasks []Task`, `StartID int` to `PlanInput` and `RouteInput` (forwarding them in `tryPlan`).
- In `Plan`, include `user_feedback` (when non-empty) and `completed_lanes` (when non-empty) in the canonical JSON context sent to the agent.
- Update `validatePlan` to:
  - Build `completedCrits` from `completed` tasks' `Criteria`.
  - Reject any `pt.Criteria` already in `completedCrits`.
  - Require every criterion in `allCrits` *not* in `completedCrits` to appear in `seenCrit`, and keep each remaining requirement's scenarios in the same task as its requirement.
  - Number canonical IDs with `fmt.Sprintf("t%d", max(startID, 1)+n)`.
- In `assets/prompts/strategist-plan.md`, add one bullet under `How to plan the lane DAG`: when `user_feedback` or `completed_lanes` is present in the context, leave `completed_lanes` untouched, plan only the remaining uncovered requirements/scenarios, and follow `user_feedback`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test -count=1 ./internal/roles/strategist`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/roles/strategist/ assets/prompts/strategist-plan.md
git commit -s -m "feat(strategist): support re-planning remaining scope with user feedback"
```

---

### Task 3: CLI `t12 run --replan` and Cloud Worker wiring

**Files:**
- Modify: `internal/cli/factory.go:220-325`
- Modify: `cmd/t12-cloud-worker/main.go:990-1035`
- Test: `internal/cli/replan_test.go`

**Interfaces:**
- Consumes: `orchestrator.Tasks`, `orchestrator.NextTaskNumber`, `orchestrator.SupersedeLanes`, `orchestrator.AppendTasks`, `strategist.Plan`
- Produces:
  - `t12 run --home <dir> --conversation <id> --replan --note <text> [--by <email>]`
  - Cloud worker `case "run":` / `case "replan":` forwarding `--replan`, `--note`, `--by`

- [ ] **Step 1: Write failing tests in `internal/cli/replan_test.go`**

Add unit tests for the extracted `replanLanes(h record.Home, req, by, note string, planFn func(completed []strategist.Task, startID int) ([]strategist.Task, error)) ([]strategist.Task, error)` helper:
- **All lanes already merged:** returns conflict error `"all lanes are already merged"` and never calls `planFn` (covers Review Focus #3).
- **Planner fails:** `planFn` returns an error → zero `EvLaneSuperseded` events appended, unfinished lanes remain intact (covers Review Focus #1).
- **Partial completion:** `t1` has `EvLaneDone`, `t2` and `t3` are unfinished → `planFn` receives `completed = [t1]`, `startID = 4`; on success `t2` and `t3` get `EvLaneSuperseded` and new `t4` gets `EvTaskAdded`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/cli -run TestReplanLanes`
Expected: FAIL (`replanLanes` undefined)

- [ ] **Step 3: Implement `replanLanes`, `--replan`/`--note` flags in `internal/cli/factory.go`, and cloud worker handling in `cmd/t12-cloud-worker/main.go`**

- In `internal/cli/factory.go`:
  - Add `--replan` (bool) and `--note` (string) flags to `cmdRun`.
  - Extract `replanLanes` so the partitioning (`EvLaneDone` → merged, rest → unfinished), atomic `planFn` invocation before mutating events, `SupersedeLanes`, and `AppendTasks` are cleanly unit-tested.
  - When `*replan` is set: require non-empty `*note`, call `replanLanes` using `strategist.Plan` in a detached checkout at `s.p.Branches.Staging` (returning planner errors instead of falling back to defaults), remove stale cages/worktrees for superseded lanes, print `"strategist: re-planned %d lane(s) (kept %d merged)\n"`, and return `nil` **without** calling `orchestrator.Run`.
- In `cmd/t12-cloud-worker/main.go`:
  - Handle `case "replan":` alongside `case "run":` (or fall through into `case "run":` setting `--replan`, `--note`, `--by`), reusing `prepareProjectRepo`, `runT12Live`, and `syncKanbanAndLanePRs`.

- [ ] **Step 4: Run tests and build to verify**

Run: `go test -count=1 ./internal/cli && go build ./cmd/t12 ./cmd/t12-cloud-worker`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/cli/ cmd/t12-cloud-worker/main.go
git commit -s -m "feat(cli): add --replan mode to t12 run and cloud worker"
```

---

### Task 4: HTTP API `POST /api/c/{id}/replan`

**Files:**
- Modify: `internal/ui/server.go:257-305`
- Modify: `internal/ui/request_actions.go:530-600`
- Test: `internal/ui/replan_test.go`

**Interfaces:**
- Consumes: `s.accessTo`, `s.requireAI`, `s.buildBusy`, `s.actionBusy`, `s.Cloud.Dispatch`, `s.start`
- Produces: `POST /api/c/{id}/replan` and `POST /api/r/{id}/replan` accepting form field `note`

- [ ] **Step 1: Write failing tests in `internal/ui/replan_test.go`**

Test `replanRequest`:
- Missing/blank `note` returns `400 Bad Request`.
- User without `Caps.Run` (e.g., Client) returns `403 Forbidden`.
- Active build (`buildBusy(id) == true`) returns `409 Conflict` (covers Review Focus #5).
- Conversation with all lanes merged returns `409 Conflict` (covers Review Focus #3).
- Valid request dispatches `"replan"` with `note` and `by` (verified via stub cloud backend).

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/ui -run TestReplanRequest`
Expected: FAIL (`replanRequest` undefined)

- [ ] **Step 3: Implement `replan` handler and route in `internal/ui/server.go` and `internal/ui/request_actions.go`**

- Register `mux.HandleFunc("POST "+prefix+"/replan", s.signedIn(s.replan))` in `registerConversationRoutes`.
- Implement `replanRequest(v viewer, id, note string) error`:
  - Check `s.accessTo(id, v)` and `a.Caps.Run`.
  - Validate `strings.TrimSpace(note) != ""` (`badRequest("say what the Strategist should change")`).
  - Check `s.bound(a.ID)`, not already released (`EvDelivered`), and `s.buildBusy(a.ID) || s.actionBusy(a.ID)` (`conflictErr`).
  - Check `orchestrator.Tasks` has at least one lane without `EvLaneDone` (`conflictErr(errors.New("all lanes are already merged"))`).
  - Check `s.requireAI(v.User.Email)`.
  - Dispatch `s.Cloud.Dispatch(s.Home, runJob(a.ID), a.ID, "replan", prodName, repoSlug, v.User.Email, map[string]string{"note": note, "by": v.User.Email})` in cloud mode, or `s.start(buildSlot(a.ID).as(v.User.Email), "", actionSlot(a.ID), "run", "--home", s.Home.Dir, "--request", a.ID, "--replan", "--note", note, "--by", v.User.Email)` locally.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test -count=1 ./internal/ui -run TestReplanRequest && go build ./...`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/ui/server.go internal/ui/request_actions.go internal/ui/replan_test.go
git commit -s -m "feat(ui): add POST /api/c/{id}/replan endpoint"
```

---

### Task 5: `MapTile` Re-plan action and confirmation dialog in Web UI

**Files:**
- Modify: `internal/ui/web/src/components/overview/detail-tiles.tsx:255-262`
- Modify: `internal/ui/web/src/pages/overview.tsx:190-200`
- Test: `internal/ui/web/src/pages/overview.test.tsx`

**Interfaces:**
- Consumes: `Confirm` (`@/components/confirm`), `Button` (`@/components/optics/button`), `Tip` (`@/components/optics/tooltip`), `isMerged` (`@/components/lane-grid`), `POST /api/c/${id}/replan`
- Produces: `MapTile` optional `replan` prop rendering **Re-plan lanes** in `Tile`'s `action` slot

- [ ] **Step 1: Write failing tests in `internal/ui/web/src/pages/overview.test.tsx`**

Add two tests:
1. `"Map tile offers Re-plan lanes with upfront confirmation showing unfinished and merged counts and posts to /replan"`:
   - Renders `OverviewTab` with 1 merged lane + 2 unfinished lanes, `busy: false`, `access.run: true`.
   - Clicks `Re-plan lanes` → asserts dialog title `"Send back to Strategist?"` and description mentioning `"2 unfinished lanes"` and `"1 merged lane"`.
   - Fills `"What should the Strategist change?"` with `"Split API and UI lanes"`, clicks confirm `"Re-plan lanes"`, and asserts `api.post` was called with `"/api/c/r1/replan"` and `{ note: "Split API and UI lanes" }`.
2. `"Map tile disables Re-plan lanes with focusableWhenDisabled while a build is running"` (covers Review Focus #5):
   - Renders with `busy: true` and unfinished lanes → asserts `"Re-plan lanes"` button has `aria-disabled="true"` (focusable for tooltip).

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd internal/ui/web && bunx vp test run src/pages/overview.test.tsx`
Expected: FAIL (`Unable to find role="button" with name /Re-plan lanes/`)

- [ ] **Step 3: Implement `ReplanAction` in `MapTile` (`detail-tiles.tsx`) and wire it in `overview.tsx`**

- In `detail-tiles.tsx`, extend `MapTile` props with `action?: ReactNode` (passing through to `Tile`'s `action` prop), or pass `replan?: { busy: boolean; pending: boolean; merged: number; unfinished: number; onReplan: (note: string) => Promise<boolean> }` and render:
  - When `replan.busy`: `<Tip label="Stop or wait for the current build to finish before re-planning."><Button type="button" variant="outline" size="xs" disabled focusableWhenDisabled>Re-plan lanes</Button></Tip>`
  - Otherwise: `<Confirm trigger={<Button type="button" variant="outline" size="xs" disabled={replan.pending}>Re-plan lanes</Button>} title="Send back to Strategist?" description={...} confirmLabel="Re-plan lanes" field={{ label: "What should the Strategist change?" }} onConfirm={replan.onReplan} />`
- In `overview.tsx`, compute `mergedCount` and `unfinishedCount` from `d.lanes`, and pass `replan` to `MapTile` when `d.access.run && unfinishedCount > 0 && d.release.state !== "delivered"`.

- [ ] **Step 4: Run typecheck and tests to verify they pass**

Run: `cd internal/ui/web && bun run typecheck && bunx vp test run src/pages/overview.test.tsx`
Expected: PASS (0 type errors, all tests pass)

- [ ] **Step 5: Commit**

```bash
git add internal/ui/web/src/components/overview/detail-tiles.tsx internal/ui/web/src/pages/overview.tsx internal/ui/web/src/pages/overview.test.tsx
git commit -s -m "feat(ui): add Re-plan lanes action with confirmation dialog in Map tile"
```
