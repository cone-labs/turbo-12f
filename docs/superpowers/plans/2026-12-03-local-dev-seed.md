# Local Dev Setup & Mock Data Seeder Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Give developers a one-command local launcher (`scripts/dev.sh`) backed by a Go mock-data seeder (`internal/devseed` + `internal/devseed/cmd`) that boots an isolated local Postgres + Neon HTTP shim, seeds realistic factory data across every major UI page, and opens `t12-ui` + Vite HMR with a one-click sign-in link in seconds.

**Architecture:** `internal/devseed` populates all factory stores through their real Go APIs (`access`, `record`, `roles/context`, `roles/release`, `board`, `projectenv`, `approvals`, `observer`, `feedbackdb`, `metrics`) plus lightweight local git repos, gated by a strict loopback-only safety guard (`CheckLocalSafe`). A tiny standalone CLI (`internal/devseed/cmd/main.go`) runs the seeder without touching any production binary (`cmd/t12`, `cmd/t12-ui`, `api/`, `container/`). `scripts/dev.sh` manages Postgres + `t12-neon-local` (reusing `scripts/test-db.sh` with a Docker `postgres:17-alpine` fallback), creates `t12_dev` and an isolated `0600` env file + `T12_PROJECT_ENV_KEY`, runs the seeder, and launches `t12-ui` + Vite HMR.

**Tech Stack:** Go stdlib only (`go.mod` has zero external dependencies), PostgreSQL + `cmd/t12-neon-local` HTTP shim, Bash (`scripts/dev.sh`), Bun / Vite+ (`internal/ui/web`).

**Spec:** [docs/superpowers/specs/2026-12-03-local-dev-seed-design.md](../../specs/2026-12-03-local-dev-seed-design.md)

## Global Constraints

- Go standard library only (`go.mod` stays dependency-free; no `require`).
- **Zero production-binary changes:** Do not modify `cmd/t12`, `cmd/t12-ui`, `internal/ui`, `api/`, `pkg/cloudapi`, `docker-compose*.yml`, `container/factory.Dockerfile`, `vercel.json`, or `.github/`. `tests/e2e/system/naming_test.go` must remain green.
- Hard loopback guard: `t12-devseed` refuses to run unless `T12_DB_ENDPOINT` is set and loopback (`http://127.0.0.1:...`, `http://localhost:...`, `http://[::1]:...`, or `unix://...`), `DATABASE_URL` host is loopback, and DB name is neither empty, `neondb`, nor `t12_test`.
- Environment isolation: `scripts/dev.sh` runs Go binaries under `env -i` with `T12_ENV_FILE="$T12_DEV_HOME/env"` (mode `0600`) and never reads `~/.config/t12/env` or `.env.local`.
- All DB tests use `dbtest.New(t)` (skip cleanly when `T12_TEST_DATABASE_URL` is unset), and non-DB unit tests pass under `go test -short` offline.
- `gofmt -l .` prints nothing and `go vet ./...` passes.
- `internal/ui/web/dist/.gitkeep` stays present if `--no-vite` builds the SPA.

## Review Focus

1. **Non-loopback / Neon / `t12_test` safety bypass** — Missing `T12_DB_ENDPOINT`, `https://` Neon URLs, remote Postgres hosts, non-loopback IPv6, `neondb`, or `t12_test` must all be rejected by `CheckLocalSafe` before opening any DB connection *(pinned in Task 1)*.
2. **Scratch repos wiped while `t12_dev` DB persists** — Re-running `Seed` after deleting `$T12_DEV_HOME/home` and sibling project dirs must recreate the local git repos cleanly without duplicating DB rows *(pinned in Task 2)*.
3. **Pending approval 30-minute timeout vs user decision preservation** — Re-running `Seed` on an already-seeded DB must refresh `asked_at` to `Now` if the seeded approval is still undecided, and must NOT overwrite or reopen it if the developer already approved or denied it *(pinned in Task 3)*.
4. **Hash-chain integrity and real `ui.Server` rendering for both Factory and Client views** — Every seeded conversation must pass `h.Verify(id)` with zero findings, and `ui.Server` must return HTTP 200 with seeded data on core endpoints for both Operator (`dev@local.test`) and Client (`sam@local.test`) *(pinned in Task 4)*.
5. **Env isolation and clean script lifecycle** — `scripts/dev.sh` must create `$T12_DEV_HOME/env` with mode `0600`, ignore any hostile `DATABASE_URL` in the caller's shell, and succeed on both `--reset --seed-only` and repeat `--seed-only` *(pinned in Task 5)*.

---

## File Map

| Path | Responsibility |
|---|---|
| `internal/devseed/guard.go` | `CheckLocalSafe(databaseURL, endpoint string) error` |
| `internal/devseed/guard_test.go` | Offline unit tests for `CheckLocalSafe` |
| `internal/devseed/repos.go` | Create/ensure lightweight local git repos (`bakery-blog`, `billing-api`, `lab-notes`) with `.t12/config.json`, `.t12/preferences.json`, `main`, and `staging` |
| `internal/devseed/access.go` | Seed users, passwords, handles, avatars, profiles, teams, roles, pending invite, pending join request, and project registrations |
| `internal/devseed/conversations.go` | Seed 5 `reqIDRe`-valid conversations across all phases, hash-chained events, reports, decisions, evidence, mock UI spec + comment, pending approval + refresh helper, release checks/sign-off/bug bash, and metrics (`agent_spans`, `human_waits`, `sloppiness_samples`) |
| `internal/devseed/extras.go` | Seed Kanban board tickets (`internal/board`), encrypted project env vars (`internal/projectenv`), observer setting (`On: false`) + log entries (`internal/observer`), and feedback items (`internal/feedbackdb`) |
| `internal/devseed/seed.go` | Public constants, `Config`, `Result`, `Seed(ctx, cfg)`, idempotency sentinel, and `MintDevLoginLink` |
| `internal/devseed/seed_test.go` | DB-backed tests via `dbtest.New(t)` (idempotency, repo recreation, approval refresh vs decided preservation, `record.Verify`, `ui.Server` HTTP smoke checks) |
| `internal/devseed/cmd/main.go` | Standalone CLI compiled only by `scripts/dev.sh` (`--home`, `--login-url`) |
| `scripts/dev.sh` | One-command local launcher (host PG via `test-db.sh` + Docker `postgres:17-alpine` fallback, `t12_dev`, isolated `0600` env + `T12_PROJECT_ENV_KEY`, `--reset`, `--seed-only`, `--no-vite`, `--rebuild-ui`, `--stop`, startup banner) |
| `.claude/skills/factory-ui/scripts/dev.sh`, `.agents/skills/factory-ui/scripts/dev.sh` | Delegate to `scripts/dev.sh "$@"` |
| `.claude/skills/factory-ui/SKILL.md`, `.agents/skills/factory-ui/SKILL.md`, `README.md` | Document `scripts/dev.sh`, `--reset`, seeded credentials, and `r-20261201-090000-0003` |

---

### Task 1: Loopback Safety Guard (`internal/devseed/guard.go`)

**Files:**
- Create: `internal/devseed/guard.go`
- Test: `internal/devseed/guard_test.go`

**Interfaces:**
- Consumes: Go stdlib (`errors`, `fmt`, `net`, `net/url`, `strings`)
- Produces: `func CheckLocalSafe(databaseURL, endpoint string) error`

- [ ] **Step 1: Write the failing unit tests in `internal/devseed/guard_test.go`**

```go
package devseed

import "testing"

func TestCheckLocalSafe(t *testing.T) {
	t.Parallel()
	okCases := []struct {
		name, dbURL, endpoint string
	}{
		{"ipv4", "postgres://t12:t12test@127.0.0.1:54328/t12_dev", "http://127.0.0.1:54329/sql"},
		{"localhost", "postgresql://t12:t12test@localhost:54328/t12_dev?sslmode=disable", "http://localhost:54329/sql"},
		{"ipv6", "postgres://t12:t12test@[::1]:54328/t12_dev", "http://[::1]:54329/sql"},
		{"unix-endpoint", "postgres://t12:t12test@127.0.0.1:54328/t12_dev", "unix:///tmp/t12-dev.sock"},
	}
	for _, tc := range okCases {
		t.Run("ok/"+tc.name, func(t *testing.T) {
			if err := CheckLocalSafe(tc.dbURL, tc.endpoint); err != nil {
				t.Fatalf("expected nil, got %v", err)
			}
		})
	}
	badCases := []struct {
		name, dbURL, endpoint string
	}{
		{"empty-endpoint", "postgres://t12:t12test@127.0.0.1:54328/t12_dev", ""},
		{"https-neon-endpoint", "postgres://t12:t12test@127.0.0.1:54328/t12_dev", "https://ep-cool.aws.neon.tech/sql"},
		{"remote-http-endpoint", "postgres://t12:t12test@127.0.0.1:54328/t12_dev", "http://10.0.0.5:54329/sql"},
		{"empty-unix-endpoint", "postgres://t12:t12test@127.0.0.1:54328/t12_dev", "unix://"},
		{"empty-db-url", "", "http://127.0.0.1:54329/sql"},
		{"remote-db-host", "postgres://u:p@ep-cool.aws.neon.tech/t12_dev", "http://127.0.0.1:54329/sql"},
		{"remote-ipv6-db", "postgres://u:p@[2001:db8::1]:5432/t12_dev", "http://127.0.0.1:54329/sql"},
		{"neondb-name", "postgres://t12:t12test@127.0.0.1:54328/neondb", "http://127.0.0.1:54329/sql"},
		{"test-db-name", "postgres://t12:t12test@127.0.0.1:54328/t12_test", "http://127.0.0.1:54329/sql"},
		{"missing-db-name", "postgres://t12:t12test@127.0.0.1:54328/", "http://127.0.0.1:54329/sql"},
	}
	for _, tc := range badCases {
		t.Run("bad/"+tc.name, func(t *testing.T) {
			if err := CheckLocalSafe(tc.dbURL, tc.endpoint); err == nil {
				t.Fatalf("expected refusal for %s, got nil", tc.name)
			}
		})
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test -short ./internal/devseed/...`
Expected: FAIL with `undefined: CheckLocalSafe`.

- [ ] **Step 3: Implement `CheckLocalSafe(databaseURL, endpoint string) error` in `internal/devseed/guard.go`**

Validate:
1. `endpoint` trimmed is non-empty: either `unix://<non-empty-path>`, or `http://` whose `u.Hostname()` is loopback (`localhost` case-insensitive or `net.ParseIP(host).IsLoopback()`). Refuse `https://` and non-loopback hosts.
2. `databaseURL` trimmed parses as `postgres://` or `postgresql://` with a loopback `u.Hostname()`.
3. Database name (`strings.TrimPrefix(u.Path, "/")`, stripped of any trailing `/`) is non-empty, not `neondb` (case-insensitive), and not `t12_test` (case-insensitive).

- [ ] **Step 4: Run test to verify it passes**

Run: `go test -v -short ./internal/devseed/...`
Expected: PASS (`TestCheckLocalSafe` and all subtests pass in <100ms, no Postgres needed).

- [ ] **Step 5: Commit**

```bash
git add internal/devseed/guard.go internal/devseed/guard_test.go
git commit -m "feat(devseed): add loopback safety guard for local database seeding"
```

---

### Task 2: Local Git Repos, Access/Teams/Projects Seeder & Idempotency Scaffold

**Files:**
- Create: `internal/devseed/seed.go`
- Create: `internal/devseed/repos.go`
- Create: `internal/devseed/access.go`
- Create: `internal/devseed/seed_test.go`

**Interfaces:**
- Consumes: `internal/access`, `internal/db`, `internal/feedbackdb`, `internal/project`, `internal/record`, `internal/db/dbtest` (in tests)
- Produces:
  - Constants in `internal/devseed/seed.go`:
    - `DevPassword = "dev-pass-1234"`
    - `OperatorEmail = "dev@local.test"`, `MemberEmail = "alex@local.test"`, `ClientEmail = "sam@local.test"`, `RequesterEmail = "casey@local.test"`, `InviteeEmail = "jordan@local.test"`
    - `TeamConeStudio = "cone-studio"`, `TeamSandboxLabs = "sandbox-labs"`
    - `ProjectBakery = "bakery-blog"`, `ProjectBilling = "billing-api"`, `ProjectLabNotes = "lab-notes"`
    - `ConvAsking = "r-20261201-090000-0001"`, `ConvMockUI = "r-20261201-090000-0002"`, `ConvBuilding = "r-20261201-090000-0003"`, `ConvSignoff = "r-20261201-090000-0004"`, `ConvDelivered = "r-20261201-090000-0005"`
    - `SeedApprovalID = "devseed-approval-1"`
  - `type Config struct { Home record.Home; Access access.Store; Feedback *feedbackdb.Store; Now time.Time }`
  - `type Result struct { AlreadySeeded bool; Users int; Teams int; Projects int; Conversations int; BoardIssues int; EnvVars int; FeedbackItems int }`
  - `type repoInfo struct { Slug, Dir, MainSHA, StagingSHA, StagingTree string }`
  - `func Seed(ctx context.Context, cfg Config) (Result, error)`
  - `func MintDevLoginLink(acc access.Store, baseURL string) (string, error)`
  - `func ensureProjectRepos(homeDir string) (map[string]repoInfo, error)`

- [ ] **Step 1: Write the failing DB tests in `internal/devseed/seed_test.go`**

Use `dbtest.New(t)` (which auto-skips if `T12_TEST_DATABASE_URL` is unset), `t.TempDir()` for `home.Dir`, and `projectenv.GenerateKey()` in `t.Setenv("T12_PROJECT_ENV_KEY", ...)`. Assert:
- `TestSeedAccessReposAndIdempotency`:
  1. `Seed` returns `AlreadySeeded == false`, `Users >= 4`, `Teams == 2`, `Projects == 3`.
  2. `acc.SignInPassword(OperatorEmail, DevPassword)` succeeds with `u.Operator == true`, `u.Handle == "dev"`, `u.OnboardingDone == true`; same for `MemberEmail` and `ClientEmail` (`Operator == false`, `OnboardingDone == true`).
  3. `acc.Read()` shows `cone-studio` (3 members: `dev` owner, `alex` member, `sam` client; 1 pending invite `jordan@local.test`; 1 pending join request `casey@local.test`) and `sandbox-labs` (`dev` owner, `alex` owner).
  4. `h.ConnectedProjects()` contains `bakery-blog`, `billing-api`, `lab-notes`, and `project.LoadRepo(record.ProjectDir(h.Dir, "bakery-blog"))` succeeds.
  5. `MintDevLoginLink(acc, "http://127.0.0.1:5198")` returns a URL starting with `http://127.0.0.1:5198/link?t=`.
  6. Deleting `record.ProjectDir(h.Dir, "bakery-blog")` and calling `Seed` a second time returns `AlreadySeeded == true`, recreates the deleted git repo on disk, and does not overwrite a user edit (e.g., changing `dev@local.test`'s bio via `SavePublicProfile`).

- [ ] **Step 2: Run test to verify it fails**

Run: `scripts/test-db.sh start >/dev/null && eval "$(scripts/test-db.sh env)" && go test -v ./internal/devseed/...`
Expected: FAIL with undefined `Seed` / `Config`.

- [ ] **Step 3: Implement `repos.go`, `access.go`, and `seed.go` scaffold**

- `internal/devseed/repos.go`: `ensureProjectRepos(homeDir string) (map[string]repoInfo, error)` creates (if `.git` missing) git repos at `record.ProjectDir(homeDir, slug)` for `bakery-blog` (kind `web`), `billing-api` (kind `go` / API), and `lab-notes` (kind `web`) with deterministic git author/committer (`Dev Seed <dev@local.test>`), `.t12/config.json` (valid `project.Config`), `.t12/preferences.json` (valid `project.Preferences`), a short `README.md`, an initial commit on `main`, and a `staging` branch with one additional commit (so `main` and `staging` exist and `StagingTree` is real `git rev-parse staging^{tree}`). If `.git` already exists, just read `MainSHA`, `StagingSHA`, `StagingTree`.
- `internal/devseed/access.go`: `seedAccess(cfg Config, repos map[string]repoInfo) error`:
  - Uses `cfg.Access` (`SignUp` / `SetPasswordFromShell` / `SetOperator` / `SetHandle` / `SetAvatar` / `SaveProfile` / `SavePublicProfile` / `CreateTeam` / `InviteTeamMember` / `RespondToTeamInvite` / `RequestTeamAccess` / `AssignProjectToTeam`) — inspect `internal/access/signup.go`, `workspaces.go`, `requests.go` before coding to match exact validation rules (e.g., `SignUpOptions{Local: true, Password: DevPassword, Name: ...}` and `AvatarPresets[i]`).
  - Creates `dev@local.test` (Operator, `@dev`, bio + pinned `bakery-blog`, `billing-api`), `alex@local.test` (`@alex`, bio + pinned `billing-api`), `sam@local.test` (`@sam`, bio), and `casey@local.test` (`@casey`).
  - Creates teams `cone-studio` ("Cone Studio") and `sandbox-labs` ("Sandbox Labs"), adds `alex` (`member`) & `sam` (`client`) to `cone-studio`, invites `jordan@local.test` (`member`) to `cone-studio` (leaving pending), adds `alex` (`owner`) to `sandbox-labs`, and submits a pending `RequestTeamAccess` from `casey` to `cone-studio`.
  - Registers `bakery-blog`, `billing-api`, `lab-notes` via `cfg.Home.RegisterProject(...)` and assigns them to `cone-studio` / `sandbox-labs` via `cfg.Access.AssignProjectToTeam(...)`.
- `internal/devseed/seed.go`:
  - Sentinel document in `documents` table (`kind = 'devseed'`, `key = 'v1'`) via `cfg.Home.DB.PutDoc`.
  - If sentinel exists and `dev@local.test` exists in `cfg.Access.Read()`: call `ensureProjectRepos(cfg.Home.Dir)`, call `refreshUndecidedApproval(ctx, cfg)` (stubbed no-op until Task 3), and return `Result{AlreadySeeded: true}, nil`.
  - Otherwise run `ensureProjectRepos`, `seedAccess`, `seedConversations` (stub until Task 3), `seedExtras` (stub until Task 4), write sentinel doc, and return populated `Result`.
  - Implement `MintDevLoginLink(acc access.Store, baseURL string) (string, error)` using `acc.SignInLink(OperatorEmail)` and formatting `<trimmed baseURL>/link?t=<token>`.

- [ ] **Step 4: Run test to verify it passes**

Run: `eval "$(scripts/test-db.sh env)" && go test -v ./internal/devseed/...`
Expected: PASS (`TestCheckLocalSafe` and `TestSeedAccessReposAndIdempotency` pass).

- [ ] **Step 5: Commit**

```bash
git add internal/devseed/seed.go internal/devseed/repos.go internal/devseed/access.go internal/devseed/seed_test.go
git commit -m "feat(devseed): seed local repos, accounts, teams, projects, and idempotency sentinel"
```

---

### Task 3: Conversations, Lanes, Mock UI, Approvals, Release/Bug Bash & Metrics Seeder

**Files:**
- Create: `internal/devseed/conversations.go`
- Modify: `internal/devseed/seed.go` (wire `seedConversations` and `refreshUndecidedApproval`)
- Modify: `internal/devseed/seed_test.go` (add verification tests)

**Interfaces:**
- Consumes: `internal/record`, `internal/roles/context`, `internal/roles/release`, `internal/approvals`, `internal/metrics`, `internal/access`, `repoInfo` + constants from Task 2
- Produces:
  - `func seedConversations(ctx context.Context, cfg Config, repos map[string]repoInfo) error`
  - `func refreshUndecidedApproval(ctx context.Context, cfg Config) error`

- [ ] **Step 1: Inspect exact event/state shapes before writing tests**

Read the relevant structs/event constants in `internal/record/record.go`, `internal/roles/context/` (`state.go` / `mockui.go`), `internal/roles/release/`, `internal/approvals/approvals.go`, and `internal/ui/bugbash.go` so every seeded event matches what `internal/rollup` and `internal/ui` decode.

- [ ] **Step 2: Write the failing DB tests in `internal/devseed/seed_test.go`**

Add `TestSeedConversationsVerifyAndApprovalRefresh`:
1. Calls `Seed(ctx, cfg)` with `Now = baseNow`.
2. For every ID in `[ConvAsking, ConvMockUI, ConvBuilding, ConvSignoff, ConvDelivered]`:
   - Asserts `h.RequestExists(id)` is true and `errs := h.Verify(id); len(errs) == 0`.
3. Checks `rolecontext.View(h, ConvAsking)` has >= 2 open questions; `rolecontext.View(h, ConvMockUI)` has non-empty `MockUI.Screens` and >= 1 `rolecontext.MockComments(h, ConvMockUI)`.
4. Checks `approvals.Pending(h)` contains `SeedApprovalID`; `metrics.NewStore(h.DB).Timeline(ctx, ConvBuilding, baseNow)` has >= 3 spans; `release.LedgerOf(h, ProjectBakery).LoadChecks(repos[ProjectBakery].StagingTree)` returns `ok == true`.
5. Simulates 2 hours passing (`later := baseNow.Add(2 * time.Hour)`): backdates `approvals.asked_at` to 2h ago, calls `Seed` again with `Now: later`, asserts `AlreadySeeded == true` and `approvals.Pending(h)` STILL returns `SeedApprovalID` (refreshed).
6. Calls `approvals.Decide(h, SeedApprovalID, approvals.Decision{Verdict: approvals.Allow, By: OperatorEmail})`, calls `Seed` again, asserts `SeedApprovalID` stays decided (NOT reopened in `approvals.Pending(h)`).

- [ ] **Step 3: Run test to verify it fails**

Run: `eval "$(scripts/test-db.sh env)" && go test -v -run TestSeedConversations ./internal/devseed/...`
Expected: FAIL (conversations not seeded yet).

- [ ] **Step 4: Implement `internal/devseed/conversations.go` and wire into `seed.go`**

Seed all 5 conversations through `cfg.Home.Append`, `WriteReport`, `WriteDecision`, `Evidence`/`Blob`, `rolecontext`, `approvals`, `release`, and `metrics.New(cfg.Home.DB, ...)` (calling `rec.Flush(ctx)` before returning):
1. **`ConvAsking` (`r-20261201-090000-0001`, `bakery-blog`, opened by `sam@local.test`):**
   - `request-opened` event + `context-state` document with 2 user/assistant turns, 2 open `rolecontext.Question`s (with options), and a draft summary.
2. **`ConvMockUI` (`r-20261201-090000-0002`, `bakery-blog`, opened by `dev@local.test`):**
   - `request-opened` event + `context-state` document with a valid `rolecontext.MockUISpec` (2 screens, theme, items) + 1 comment via `rolecontext.AddMockComment`.
3. **`ConvBuilding` (`r-20261201-090000-0003`, `bakery-blog`, opened by `dev@local.test`):**
   - Confirmed spec + Strategist plan splitting into 3 lanes (`hero-header`, `menu-catalog`, `order-inquiry`):
     - `hero-header`: all steps passed and merged to `staging` (`RoleReport`s + evidence blob).
     - `menu-catalog`: Analyzer, Engineer, QC passed; Code Review recorded.
     - `order-inquiry`: Engineer done, QC/Red team finding recorded (`blocking`), plus 1 `record.Decision` and 1 pending approval (`SeedApprovalID`) via `approvals.Ask` (updated with explicit `id = SeedApprovalID` or inserted with `SeedApprovalID`).
   - Record realistic `metrics.Span`s across roles (`strategist`, `analyzer`, `engineer`, `qc`, `codereview`, `redteam`) with token counts & USD costs, 1 `metrics.Wait`, and `metrics.Sample`s (`code.mutation_score`, `ui.axe_violations`, `questions.asked`) via `metrics.Recorder` + `Flush`.
4. **`ConvSignoff` (`r-20261201-090000-0004`, `bakery-blog`, opened by `sam@local.test`):**
   - Confirmed spec, all lanes passed & merged into `staging` (referencing `repos[ProjectBakery].StagingSHA` / `StagingTree`), green `release.Checks` saved via `release.LedgerOf(cfg.Home, ProjectBakery).SaveChecks`, plus bug-bash tester invite (`cfg.Access.InviteTester`) and bug-bash check events so `/c/.../signoff` and `/c/.../bugbash` render populated.
5. **`ConvDelivered` (`r-20261201-090000-0005`, `billing-api`, opened by `alex@local.test`):**
   - Completed conversation with backdated timestamps (spread over the past 21 days at insert time), `release.LedgerOf(cfg.Home, ProjectBilling).SignOff`, historical `metrics.Span`s + `metrics.Sample`s across multiple days so `/scorecard`, `/usage`, and `/u/dev` + `/u/alex` activity heat maps have multi-week data.
6. Implement `refreshUndecidedApproval(ctx, cfg)`: executes `UPDATE approvals SET asked_at = $1 WHERE id = $2 AND decided_at IS NULL` (using `cfg.Home.DB.ExecIdem`).

- [ ] **Step 5: Run tests to verify they pass**

Run: `eval "$(scripts/test-db.sh env)" && go test -v ./internal/devseed/...`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/devseed/conversations.go internal/devseed/seed.go internal/devseed/seed_test.go
git commit -m "feat(devseed): seed conversations across all lifecycle stages, approvals, release, and metrics"
```

---

### Task 4: Board, Project Env, Observer, Feedback & End-to-End `ui.Server` Smoke Test

**Files:**
- Create: `internal/devseed/extras.go`
- Modify: `internal/devseed/seed.go` (wire `seedExtras`)
- Modify: `internal/devseed/seed_test.go` (add extras + `ui.Server` HTTP smoke test)

**Interfaces:**
- Consumes: `internal/board`, `internal/projectenv`, `internal/observer`, `internal/feedbackdb`, `internal/ui` (in `seed_test.go` only!)
- Produces:
  - `func seedExtras(ctx context.Context, cfg Config) error`

- [ ] **Step 1: Write the failing DB & `ui.Server` HTTP smoke tests in `internal/devseed/seed_test.go`**

Add `TestSeedExtrasAndUIServerSmoke`:
1. Calls `Seed(ctx, cfg)` with `T12_PROJECT_ENV_KEY` set via `projectenv.GenerateKey()`.
2. Asserts:
   - `board.NewStore(h.DB).List(ctx, ProjectBakery)` returns >= 6 issues spanning all 4 columns (`backlog`, `implement`, `verify`, `done`), and at least one issue has `RequestID == ConvBuilding` and >= 1 comment.
   - `projectenv.Open(h).Resolve(ProjectBakery, projectenv.Development)` decrypts cleanly and returns >= 2 variables; `Preview` and `Production` each have >= 1 variable.
   - `observer.ReadSetting(h)` returns `On == false`, and `observer.ReadLog(h)` returns >= 3 entries.
   - `cfg.Feedback.List(ctx, "", 20)` returns >= 3 items across distinct statuses (`new` and at least one triaged/resolved status).
3. Spins up an in-memory `ui.Server{Home: h, Access: acc, Feedback: fb, BaseURL: "http://127.0.0.1:8796"}` and exercises `httptest` requests:
   - Signs in via `POST /api/signin` as `OperatorEmail` / `DevPassword` (cookie captured).
   - Verifies HTTP 200 JSON responses on: `/api/session`, `/api/home`, `/api/projects`, `/api/teams/cone-studio`, `/api/people/dev`, `/api/requests/r-20261201-090000-0001`, `/api/requests/r-20261201-090000-0002`, `/api/requests/r-20261201-090000-0003`, `/api/requests/r-20261201-090000-0003/overview`, `/api/requests/r-20261201-090000-0004/release`, `/api/projects/bakery-blog/board`, `/api/projects/bakery-blog/env`, `/api/observer`, `/api/feedback`, `/api/approvals`, `/api/scorecard`.
   - Signs in as `ClientEmail` / `DevPassword` and verifies HTTP 200 on `/api/session`, `/api/home`, `/api/requests/r-20261201-090000-0003/overview` (confirming client-view renders cleanly with seeded data).

- [ ] **Step 2: Run test to verify it fails**

Run: `eval "$(scripts/test-db.sh env)" && go test -v -run TestSeedExtras ./internal/devseed/...`
Expected: FAIL (board/env/observer/feedback not seeded yet).

- [ ] **Step 3: Implement `internal/devseed/extras.go` and wire into `seed.go`**

- **Kanban Board (`board.NewStore(cfg.Home.DB)`):** Insert 7 realistic issues on `bakery-blog` across `board.Backlog` (2), `board.Implement` (2, one linked to `ConvBuilding`), `board.Verify` (1, linked to `ConvSignoff`), and `board.Done` (2), with confidence scores, assignees, labels, and 2–3 comments via `AddComment`.
- **Project Env Vars (`projectenv.Open(cfg.Home)`):** Set 4 sample non-secret dev values on `bakery-blog` covering `projectenv.Development`, `projectenv.Preview`, and `projectenv.Production` (e.g., `BAKERY_STORE_NAME`, `SMTP_FROM`, `STRIPE_PUBLISHABLE_KEY`, `WEBHOOK_SIGNING_SECRET`).
- **Observer (`internal/observer`):** Call `observer.WriteSetting(cfg.Home, observer.Setting{On: false, UpdatedBy: OperatorEmail, UpdatedAt: ...})` and append 3 historical `observer.Entry` rows to `log_entries` (`stream = 'observer'`) with backdated timestamps.
- **Feedback (`cfg.Feedback`):** If `cfg.Feedback != nil`, ensure `cfg.Feedback.Migrate(ctx)` has run, then `Post` 3 realistic reports from `alex@local.test` and `sam@local.test`, and mark 2 of them via `SetStatus` (`triaged` / `fixed` or whatever exact constants `feedbackdb.Statuses` defines).

- [ ] **Step 4: Run all `internal/devseed` tests**

Run: `eval "$(scripts/test-db.sh env)" && go test -v ./internal/devseed/...`
Expected: PASS (every unit, DB, and `ui.Server` HTTP smoke test passes; verify any path corrections against real `internal/ui/server.go` routes if an endpoint URL differs).

- [ ] **Step 5: Commit**

```bash
git add internal/devseed/extras.go internal/devseed/seed.go internal/devseed/seed_test.go
git commit -m "feat(devseed): seed board, project env, observer, feedback, and add UI smoke tests"
```

---

### Task 5: Standalone CLI (`internal/devseed/cmd`), `scripts/dev.sh`, and Docs Alignment

**Files:**
- Create: `internal/devseed/cmd/main.go`
- Create: `scripts/dev.sh`
- Modify: `.claude/skills/factory-ui/scripts/dev.sh`
- Modify: `.agents/skills/factory-ui/scripts/dev.sh`
- Modify: `.claude/skills/factory-ui/SKILL.md`
- Modify: `.agents/skills/factory-ui/SKILL.md`
- Modify: `README.md`

**Interfaces:**
- Consumes: `internal/devseed` (`CheckLocalSafe`, `Seed`, `MintDevLoginLink`), `internal/db/schema.Open`, `internal/record.Open`, `internal/access.Open`, `internal/feedbackdb.Open`, `scripts/test-db.sh`, `scripts/build-ui.sh`, `cmd/t12-neon-local`, `cmd/t12-ui`, `cmd/t12`
- Produces: Executable `scripts/dev.sh` (`[--reset] [--seed-only] [--no-vite] [--rebuild-ui] [--stop] [--help]`)

- [ ] **Step 1: Implement `internal/devseed/cmd/main.go`**

Flags: `--home DIR` (default `$T12_HOME`), `--login-url BASE` (optional; prints `login_url=<url>` line on stdout).
Flow:
1. Run `devseed.CheckLocalSafe(os.Getenv("DATABASE_URL"), os.Getenv("T12_DB_ENDPOINT"))` BEFORE opening DB; exit 1 with clear stderr message on error.
2. Resolve home via `record.ResolveHome(*home)`, open DB via `schema.Open(ctx)`, open `record.Home`, `access.Store`, `feedbackdb.Open(os.Getenv, h.DB)`.
3. Run `res, err := devseed.Seed(ctx, ...)`.
4. Print concise status (`already seeded` vs counts). If `*loginURL != ""`, call `devseed.MintDevLoginLink(acc, *loginURL)` and print `login_url=<url>`.

- [ ] **Step 2: Implement `scripts/dev.sh` (`chmod +x`)**

Exact behavior:
- Dev root: `T12_DEV_HOME="${T12_DEV_HOME:-${XDG_DATA_HOME:-$HOME/.local/share}/t12/dev}"` (`home/`, `bin/`, `project-env.key`, `env`, `pg-backend`, `shim.pid`).
- Ports: `T12_DEV_API_PORT` (default `8796`), `T12_DEV_WEB_PORT` (default `5198`), `T12_DEV_PG_PORT` (default `54338`, Docker fallback only), `T12_DEV_SHIM_PORT` (default `54339`, Docker fallback only).
- Flags: `--reset`, `--seed-only`, `--no-vite`, `--rebuild-ui`, `--stop`, `-h|--help`.
- **DB backend selection:**
  - Detect host PostgreSQL (`initdb`, `pg_ctl`, `psql` using the same search paths as `scripts/test-db.sh`).
  - If present: call `scripts/test-db.sh start >/dev/null`, use `PG_PORT=${T12_TEST_PG_PORT:-54328}`, `SHIM_PORT=${T12_TEST_SHIM_PORT:-54329}`, ensure `t12_dev` exists (or drop & recreate on `--reset`) via `psql` on `postgres://t12:t12test@127.0.0.1:$PG_PORT/postgres`, record `test-db` in `pg-backend`.
  - Else if `docker info` succeeds: start/reuse container `t12-dev-pg` (`postgres:17-alpine`, volume `t12-dev-pgdata`, `-p 127.0.0.1:$PG_PORT:5432`, user `t12`, password `t12test`, db `t12_dev`), wait for `pg_isready`, drop/recreate `t12_dev` on `--reset` via `docker exec`, build & start `$bin/t12-neon-local -listen 127.0.0.1:$SHIM_PORT -pg-addr 127.0.0.1:$PG_PORT` with `$T12_DEV_HOME/shim.pid`, verify `/healthz`, record `docker` in `pg-backend`.
  - Else: exit 1 with a clear message naming both `postgresql` and `docker`.
- **`--stop`:** stops `$T12_DEV_HOME/shim.pid` and `docker stop t12-dev-pg` if running; prints note that `scripts/test-db.sh stop` stops host test Postgres if desired; exits 0.
- **Env & key isolation:**
  - Generate `$T12_DEV_HOME/project-env.key` (mode `0600`) once via `openssl rand -base64 32` (fallback `head -c 32 /dev/urandom | base64 | tr -d '\n'`).
  - Write `$T12_DEV_HOME/env` (mode `0600`) containing `DATABASE_URL`, `T12_DB_ENDPOINT`, `T12_HOME`, `T12_PROJECT_ENV_KEY`.
  - Invoke `t12-devseed` and `t12-ui` with `env -i HOME="$HOME" PATH="$PATH" T12_ENV_FILE="$T12_DEV_HOME/env" DATABASE_URL=... T12_DB_ENDPOINT=... T12_HOME=... T12_PROJECT_ENV_KEY=...`.
- **`--reset`:** drops & recreates `t12_dev`, removes `$T12_DEV_HOME/home`, `$T12_DEV_HOME/bakery-blog`, `$T12_DEV_HOME/billing-api`, `$T12_DEV_HOME/lab-notes` before seeding.
- **Builds:** If `--no-vite` is set and either `internal/ui/web/dist/index.html` is missing or `--rebuild-ui` is passed, run `scripts/build-ui.sh` **first** (since `t12-ui` embeds `internal/ui/web/dist` at compile time). Then run `go build -buildvcs=false -o "$bin/" ./cmd/t12-ui ./cmd/t12` and `go build -buildvcs=false -o "$bin/t12-devseed" ./internal/devseed/cmd`.
- **Seed & login link:** Run `t12-devseed --home "$home" --login-url "$BROWSER_URL"` (where `BROWSER_URL` is `http://127.0.0.1:$WEB_PORT` or `http://127.0.0.1:$API_PORT` when `--no-vite`), capturing `login_url=...`.
- **If `--seed-only`:** print banner (accounts + DB info) and exit 0.
- **Run servers:**
  - If `--no-vite`: print banner and `exec` `t12-ui --home "$home" --addr "127.0.0.1:$API_PORT"`.
  - Default (Vite HMR): ensure `internal/ui/web/node_modules` exists (run `bun install --frozen-lockfile` if missing), start `t12-ui --home "$home" --addr "127.0.0.1:$API_PORT"` in background with `trap 'kill $ui 2>/dev/null || true' EXIT INT TERM`, wait until `http://127.0.0.1:$API_PORT/api/session` answers, print startup banner (Web URL, One-click login URL, API URL, all 3 accounts, seeded conversation URLs), and run `T12_API="http://127.0.0.1:$API_PORT" bunx vp dev --port "$WEB_PORT" --strictPort --host 127.0.0.1`.

- [ ] **Step 3: Align skill scripts, skill docs, and `README.md`**

- Update both `.claude/skills/factory-ui/scripts/dev.sh` and `.agents/skills/factory-ui/scripts/dev.sh` to exec `$(git rev-parse --show-toplevel)/scripts/dev.sh "$@"`.
- Update both `.claude/skills/factory-ui/SKILL.md` and `.agents/skills/factory-ui/SKILL.md` Verify sections to reference `scripts/dev.sh`, `dev@local.test` / `dev-pass-1234`, and `r-20261201-090000-0003`.
- Add a concise **Local UI & feature dev (with mock data)** subsection in `README.md` showing `scripts/dev.sh`, `--reset`, `--no-vite`, and the seeded login accounts.

- [ ] **Step 4: Run end-to-end verification checks**

Run:
1. `DATABASE_URL="postgres://bad:bad@ep-fake.neon.tech/neondb" scripts/dev.sh --reset --seed-only` — Expected: exits 0, ignores hostile `DATABASE_URL`, prints `t12_dev` seeded summary & `dev@local.test` credentials, creates `$T12_DEV_HOME/env` with mode `600`.
2. `scripts/dev.sh --seed-only` — Expected: exits 0, prints `already seeded` (idempotent).
3. `gofmt -l internal/devseed` — Expected: empty output.
4. `go vet ./...` — Expected: exits 0.
5. `go test -short ./cmd/... ./internal/devseed/...` — Expected: PASS offline (unit tests pass without DB).
6. `eval "$(scripts/test-db.sh env)" && go test -v ./internal/devseed/...` — Expected: PASS (all DB + `ui.Server` smoke tests pass).
7. `go test -v ./tests/e2e/system -run TestTheCoreAndTheCageProgramsLinkNoNetworkCodeButTheDatabaseClient` — Expected: PASS (core remains `net/http`-free).
8. `git status -s` — Expected: zero edits to `cmd/t12`, `cmd/t12-ui`, `internal/ui`, `api/`, `docker-compose*.yml`, `container/`, `vercel.json`, `.github/`, and `internal/ui/web/dist/.gitkeep` intact.

- [ ] **Step 5: Commit**

```bash
git add internal/devseed/cmd/main.go scripts/dev.sh \
  .claude/skills/factory-ui/scripts/dev.sh .agents/skills/factory-ui/scripts/dev.sh \
  .claude/skills/factory-ui/SKILL.md .agents/skills/factory-ui/SKILL.md README.md \
  docs/superpowers/specs/2026-12-03-local-dev-seed-design.md \
  docs/superpowers/plans/2026-12-03-local-dev-seed.md
git commit -m "feat(dev): add one-command local launcher scripts/dev.sh and standalone devseed CLI"
```
