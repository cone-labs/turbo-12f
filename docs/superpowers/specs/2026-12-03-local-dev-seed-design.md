# Local Dev Setup & Mock Data Seeder Design

## Intent & Why

Setting up `turbo-12f` locally to test UI and features currently requires ~30 minutes of manual wrangling:
- Every binary refuses to start without a Neon `DATABASE_URL` (or a manually started local Postgres + `t12-neon-local` HTTP shim with `T12_DB_ENDPOINT`).
- `.claude/skills/factory-ui/scripts/dev.sh` assumes `scripts/test-db.sh` is already running, points at an uncreated `t12_ui` database, omits `T12_PROJECT_ENV_KEY` (breaking encrypted env vars and connections), and assumes data restored from a personal Neon dump (`shots@example.com`, `r-20261125-212436-7ecd`).
- `scripts/setup.sh` is built for full production/cage host provisioning rather than fast local UI/feature testing.

We want a **one-command local dev startup (`scripts/dev.sh`)** that brings up an isolated local Postgres + Neon shim, applies migrations, seeds rich realistic mock data across the factory's domain stores, and launches the existing web UI (`t12-ui` + Vite HMR) so a developer can sign in and test features and UI pages within seconds.

## Goals, Non-Goals, Anti-Goals

### Goals
1. **One command from a clean checkout:** `scripts/dev.sh` starts everything needed for local UI & feature testing with zero Neon account, zero GitHub App, and zero edits to `~/.config/t12/env`.
2. **Works with or without host PostgreSQL:** Reuses `scripts/test-db.sh`'s local Postgres + `t12-neon-local` shim when `initdb`/`pg_ctl`/`psql` exist on the host, and automatically falls back to a local Docker `postgres:17-alpine` container + `t12-neon-local` when host PostgreSQL is not installed.
3. **Rich, realistic, valid mock data (`internal/devseed`):** Populates every major UI surface through the factory's own Go store APIs (so hash chains verify cleanly, passwords work, sealed env vars decrypt, and schema changes fail to compile instead of silently drifting).
4. **Fast iterative workflow:**
   - Default `scripts/dev.sh` starts `t12-ui` (`:8796`) + Vite HMR (`:5198` proxying `/api`), seeds idempotently if empty (preserving your local edits across restarts), and prints ready-to-use credentials and URLs.
   - `--reset` drops and recreates the dev database and scratch repos, then re-seeds cleanly.
   - `--seed-only` ensures the DB is running, builds, migrates, and seeds (respecting `--reset`), then exits without starting servers.
   - `--no-vite` serves the embedded built SPA directly from `t12-ui` (building `internal/ui/web/dist` if missing or with `--rebuild-ui`).
   - `--stop` stops any Docker Postgres container and shim managed by `scripts/dev.sh`.
5. **Single source of truth for humans and agents:** `.claude/skills/factory-ui/scripts/dev.sh` delegates to `scripts/dev.sh`, and `factory-ui` skill docs + `README.md` document the same command and seeded accounts/conversation IDs.

### Non-Goals
- Simulating real AI/agent execution (`agy`/`omp`), GitHub API calls, or Docker lane cages when clicking "Start", "Send", or "Build it". (Real credentials still work if explicitly configured, but fake LLM playback is out of scope.)
- Changing production or team hosting flows (`scripts/setup.sh`, `docker-compose.yml`, Vercel/cloud worker).
- Seeding remote or Neon databases.

### Anti-Goals
- **Never touch Neon or real user config:** `scripts/dev.sh` and `t12-ui --seed` must never read `~/.config/t12/env`, must never touch `neondb` or any non-loopback database, and must never collide with the unit-test database `t12_test`.
- **Never break the core network-free invariant:** `cmd/t12`, `cmd/t12-cage`, and `cmd/t12-container` must not gain any `net/http` dependency (`tests/e2e/system/naming_test.go`).
- **No static raw SQL fixture dumps:** Seed data must be produced in Go through real store constructors/helpers (or typed domain inserts where no helper exists) so `record.Verify` passes on every seeded conversation and tests enforce schema compatibility.

## Constraints

1. **Go standard library only:** `go.mod` has zero external dependencies; `internal/devseed` uses only Go stdlib and existing `internal/*` packages.
2. **CLI placement (`internal/devseed/cmd/main.go`, zero production-binary edits):** `internal/board` imports `net/http`, which `cmd/t12` is forbidden from linking (`TestTheCoreAndTheCageProgramsLinkNoNetworkCodeButTheDatabaseClient`), and production `cmd/t12-ui` should not ship dev-only mock code or flags. Therefore the seeder entrypoint lives at `internal/devseed/cmd/main.go` — compiled only by `scripts/dev.sh` into `$T12_DEV_HOME/bin/t12-devseed`, with **zero edits** to `cmd/t12`, `cmd/t12-ui`, `internal/ui`, `api/`, or any production Dockerfile/hosting config.
3. **Hard loopback safety guard on `t12-devseed`:** Before opening or writing to the database, `devseed.CheckLocalSafe` MUST verify all three conditions and refuse with a clear error if any fail:
   - `T12_DB_ENDPOINT` is non-empty and targets loopback (`http://127.0.0.1:...`, `http://localhost:...`, `http://[::1]:...`, or `unix://...`).
   - `DATABASE_URL` parses as `postgres://`/`postgresql://` with a loopback host (`127.0.0.1`, `localhost`, or `::1`).
   - The database name in `DATABASE_URL` is neither empty nor `neondb` (and refuses `t12_test` to avoid clobbering unit tests; recommends `t12_dev`).
4. **Environment isolation in `scripts/dev.sh`:** Writes an isolated `$T12_DEV_HOME/env` (mode `0600`) and passes `T12_ENV_FILE="$T12_DEV_HOME/env"` alongside explicit `DATABASE_URL`, `T12_DB_ENDPOINT`, `T12_HOME`, and `T12_PROJECT_ENV_KEY` so `~/.config/t12/env` is never loaded (and `envfile.Load`'s `0600` permission check always passes — never `/dev/null`, which is `0666`).
5. **`.gitkeep` hygiene:** If `--no-vite` invokes `scripts/build-ui.sh`, `internal/ui/web/dist/.gitkeep` stays intact (`scripts/build-ui.sh` already runs `touch dist/.gitkeep`).
6. **Code quality & test standards (`CONTRIBUTING.md`):** `gofmt -l .` clean, `go vet ./...` clean, tests in `internal/devseed` use `dbtest.New(t)` (skip cleanly when `T12_TEST_DATABASE_URL` is unset), and verify idempotency, `record.Verify` hash-chain integrity, safety guard refusal, and UI endpoint rendering.

## Approaches Considered

### Approach 1: Go seeder (`internal/devseed` + `internal/devseed/cmd`) + one-command `scripts/dev.sh` *(Picked)*
- **Sketch:** A Go package `internal/devseed` populates all stores via existing Go APIs and creates lightweight local git repos for seeded projects. A tiny standalone CLI at `internal/devseed/cmd/main.go` invokes it behind a strict loopback safety guard (never compiled into production binaries). `scripts/dev.sh` handles Postgres + `t12-neon-local` (reusing `scripts/test-db.sh` or falling back to Docker `postgres:17-alpine`), creates `t12_dev`, generates a persistent local `T12_PROJECT_ENV_KEY`, builds `t12`, `t12-ui`, and `t12-devseed`, seeds idempotently, and starts `t12-ui` + Vite HMR with a one-click sign-in link in the banner.
- **Trade-offs:** Fast (~3–5s restart after initial build), instant Vite HMR, zero Neon/GitHub setup, compile-time and CI-testable seed integrity. Requires local `go` + `bun` (already in `mise.toml`) plus either host `postgresql` or `docker`.

### Approach 2: Self-contained Docker Compose local stack (`docker-compose.local.yml`)
- **Sketch:** Add `postgres`, `t12-neon-local`, and a one-shot `seed` service to `docker-compose.local.yml`, running the compiled `factory` image against them.
- **Trade-offs:** Needs only Docker (no host Go/Bun/Postgres). Slow edit/rebuild loop for UI and Go work unless extra bind-mount dev containers are maintained; heavier laptop CPU/RAM footprint.

### Dropped: Static raw SQL dump
- **Why dropped:** Fails hash-chain verification (`record.Verify`) when event formats evolve, cannot seal `project_env_vars` cleanly against a generated local key, and silently drifts from migrations.

**Why Approach 1 won:** The developer already has the local toolchain (`go`, `bun`, `postgresql`, `docker`) and specifically wants fast local feature/UI testing against the existing UI with HMR and reliable seed data.

## Detailed Design

### 1. Local State Layout & Database Backend (`scripts/dev.sh`)

- **Dev state root:** `T12_DEV_HOME="${T12_DEV_HOME:-${XDG_DATA_HOME:-$HOME/.local/share}/t12/dev}"`
  - `$T12_DEV_HOME/home` — `T12_HOME` passed to `t12-ui` (and sibling project repos under `$T12_DEV_HOME/<project-slug>` via `record.ProjectDir`).
  - `$T12_DEV_HOME/bin` — compiled `t12`, `t12-ui`, and (when using Docker PG fallback) `t12-neon-local` binaries, so `scripts/dev.sh` never overwrites the repo's `./bin/` binaries while another process uses them.
  - `$T12_DEV_HOME/project-env.key` (mode `0600`) — persistent 32-byte base64 key for `T12_PROJECT_ENV_KEY`, generated once via `openssl rand -base64 32` (or `/dev/urandom` + `base64` fallback). Regenerated only if missing.
  - `$T12_DEV_HOME/pg-backend` — tracks whether Postgres is managed via `test-db` or `docker` (for `--stop`).
- **Database & Shim:**
  - **Primary (host PostgreSQL present):** Runs `scripts/test-db.sh start` (reusing Postgres on `127.0.0.1:${T12_TEST_PG_PORT:-54328}` and `t12-neon-local` on `127.0.0.1:${T12_TEST_SHIM_PORT:-54329}`), then ensures database `t12_dev` exists (`CREATE DATABASE t12_dev` if missing; on `--reset`, `DROP DATABASE IF EXISTS t12_dev WITH (FORCE)` + `CREATE DATABASE t12_dev`).
  - **Fallback (no host `initdb`/`pg_ctl`, Docker available):** Starts a named container `t12-dev-pg` (`postgres:17-alpine`, `POSTGRES_USER=t12`, `POSTGRES_PASSWORD=t12test`, `POSTGRES_DB=t12_dev`, bound strictly to `127.0.0.1:${T12_DEV_PG_PORT:-54338}:5432` with persistent volume `t12-dev-pgdata`), builds/starts `t12-neon-local -listen 127.0.0.1:${T12_DEV_SHIM_PORT:-54339} -pg-addr 127.0.0.1:${T12_DEV_PG_PORT:-54338}` with pidfile under `$T12_DEV_HOME/shim.pid`. On `--reset`, drops and recreates `t12_dev` via `docker exec t12-dev-pg psql ...`.
  - **Neither installed:** Exits with a clear, actionable one-line error naming both options (`postgresql` package or Docker).
- **Ports & Modes:**
  - API (`t12-ui`): `127.0.0.1:${T12_DEV_API_PORT:-8796}`
  - Web (Vite HMR): `127.0.0.1:${T12_DEV_WEB_PORT:-5198}` (with `T12_API=http://127.0.0.1:$API_PORT` and `t12-ui --url http://127.0.0.1:$WEB_PORT` when Vite is running so OAuth/links/origin checks align with the browser URL; wait: verify Vite proxy `origin` header in `vite.config.ts` — `vite.config.ts` rewrites `origin` to `api`, so `t12-ui --url` should match `http://127.0.0.1:$API_PORT` as existing `.claude/skills/factory-ui/scripts/dev.sh` does; see builder verification note below).
  - Flags:
    - `--reset`: drop & recreate `t12_dev`, wipe `$T12_DEV_HOME/home` and seeded local project dirs under `$T12_DEV_HOME`, then re-seed.
    - `--seed-only`: ensure DB, build binaries, run `t12-ui --seed`, print credentials, and exit `0`.
    - `--no-vite`: run `t12-ui` directly on `127.0.0.1:$API_PORT` without starting Vite; builds `internal/ui/web/dist` via `scripts/build-ui.sh` if `dist/index.html` is absent (or if `--rebuild-ui` is passed).
    - `--stop`: stops the dev shim and `t12-dev-pg` container if running (does not stop `scripts/test-db.sh`'s shared test Postgres unless `--stop-pg` is also passed, or prints a note about `scripts/test-db.sh stop`).
- **Startup Banner:** Prints the URL to open, a one-click sign-in URL (`http://127.0.0.1:<web-or-api-port>/link?t=...` minted for `dev@local.test` by `t12-devseed` via `access.Store`), API URL, all 3 ready-to-use accounts (email, password, role), and direct links to each seeded conversation & project so the user never has to hunt for IDs or passwords.
- **Clean Shutdown:** `trap` on `EXIT`/`INT`/`TERM` terminates `t12-ui` (and Vite if backgrounded) cleanly without leaving orphan listeners on `:8796` or `:5198`.

### 2. Seeder Architecture (`internal/devseed` + `internal/devseed/cmd`)

- **Standalone CLI in `internal/devseed/cmd/main.go`:**
  - Built only by `scripts/dev.sh` into `$T12_DEV_HOME/bin/t12-devseed` (never part of `./cmd/...` or production images).
  - Accepts `--home DIR` (required or `$T12_HOME`) and optional `--login-url BASE_URL` (when set, mints a one-time sign-in link for `dev@local.test` and prints it in the output so `scripts/dev.sh` can display a one-click login URL).
  - Before calling `schema.Open`, runs `devseed.CheckLocalSafe(os.Getenv("DATABASE_URL"), os.Getenv("T12_DB_ENDPOINT"))`. If it returns an error, prints it to stderr and exits `1`.
  - Opens DB via `schema.Open(ctx)`, opens `record.Home`, `access.Store`, `feedbackdb.Store`, and calls `devseed.Seed(ctx, devseed.Config{Home: h, Access: acc, Feedback: fb, Now: time.Now().UTC()})`.
  - Prints a concise summary of seeded accounts/conversations/projects (or "already seeded, skipped") and the optional one-click login link to stdout, then exits `0`.
- **Idempotency:**
  - `devseed.Seed` checks a sentinel (`documents` marker `kind = 'devseed'`, `key = 'v1'`, plus verifying the primary operator `dev@local.test` exists).
  - If already seeded, it:
    1. Ensures the local scratch git repos exist on disk under `record.ProjectDir(h.Dir, slug)` (in case `$T12_DEV_HOME` was wiped while the DB persisted),
    2. Refreshes `asked_at` to `Now` on the seeded pending approval **only if it is still undecided (`decided_at IS NULL`)**, so the 30-minute `approvals.WaitTimeout` doesn't hide the pending approval after a next-day restart while preserving any approval/denial decision the developer actually made *(design call)*, and
    3. Returns `Result{AlreadySeeded: true}` without duplicating any rows or clobbering user edits.
  - Full clean re-seed is triggered by `scripts/dev.sh --reset` (which drops & recreates `t12_dev`).
- **Mock Dataset Specification (all timestamps relative to `Now` and set at insert time since `events` has an append-only trigger, so heat maps, timelines, and relative dates always look fresh):**
  1. **Users & Onboarding-Complete Profiles (`internal/access`):**
     - `dev@local.test` / `dev-pass-1234` — Name: `Dev Operator`, Handle: `dev`, Factory Operator (`operator = true`), bio + pinned projects (`bakery-blog`, `billing-api`), owner of `cone-studio` and `sandbox-labs`.
     - `alex@local.test` / `dev-pass-1234` — Name: `Alex Rivera`, Handle: `alex`, member of `cone-studio`, owner of `sandbox-labs`, bio + pinned project.
     - `sam@local.test` / `dev-pass-1234` — Name: `Sam Chen`, Handle: `sam`, `client` role in `cone-studio` (exercises Client View vs Factory View on `bakery-blog` and `billing-api`).
     - Pending invitee `jordan@local.test` invited to `cone-studio` as `member`, plus a pending team join request from `casey@local.test` (signed-up user outside `cone-studio`) so `/t/cone-studio/people` shows active members, pending invites, and join requests.
     - No users trigger `/onboarding` (display names, handles, generated avatar IDs, and workspace memberships are already complete).
  2. **Teams & Projects (`internal/access`, `internal/record`, local git repos):**
     - Team `cone-studio` ("Cone Studio") owns:
       - `bakery-blog` — web project (`kind: web`, `.t12/config.json` + `.t12/preferences.json`), real local git repo at `record.ProjectDir(h.Dir, "bakery-blog")` with `main` and `staging` branches and sample commits.
       - `billing-api` — API/service project in `cone-studio`, real local git repo with `main` and `staging` branches.
     - Team `sandbox-labs` ("Sandbox Labs") owns:
       - `lab-notes` — small project so switching teams in the sidebar visibly switches projects and conversations.
  3. **Conversations across all lifecycle phases (`internal/record`, `internal/roles/context`, `internal/roles/release`, `internal/metrics`, `internal/approvals`):**
     *(Design call: use deterministic IDs matching production `reqIDRe` `^r-[0-9]{8}-[0-9]{6}-[0-9a-f]{4}$` so production route validation in `internal/ui/requests.go` stays untouched.)*
     - **`r-20261201-090000-0001`** (`bakery-blog`, opened by `sam@local.test` — *"Weekly pastry menu & pickup hours"*): Active Context Creator phase with 2 user/assistant turns, 2 open clarifying questions, and a draft summary. Exercises Conversation tab, answering form, and Questions evidence tab.
     - **`r-20261201-090000-0002`** (`bakery-blog`, opened by `dev@local.test` — *"Seasonal holiday storefront mockup"*): Context Creator state with structured `MockUISpec` screens and an inline review comment. Exercises Mock UI preview/review controls.
     - **`r-20261201-090000-0003`** (`bakery-blog`, opened by `dev@local.test` — *"Order inquiry form & allergen filter"*): Confirmed spec, Strategist plan splitting into 3 lanes (`hero-header`, `menu-catalog`, `order-inquiry`):
       - `hero-header`: all steps passed and merged into `staging`.
       - `menu-catalog`: Analyzer + Engineer + QC passed; Code Review in progress/passed.
       - `order-inquiry`: Engineer done, QC/Red team hit a finding + waiting on a pending approval (`internal/approvals`) so Blockers, Approvals, and Action-needed banners light up.
       - Includes `RoleReport`s, `Decision`s, evidence blobs (verified via `record.Verify`), `agent_spans` (multiple roles/models with realistic token counts & costs for Gantt/Timeline & Spend tiles), `human_waits`, and `sloppiness_samples`.
     - **`r-20261201-090000-0004`** (`bakery-blog`, opened by `sam@local.test` — *"Catering quote calculator"*): All lanes passed and merged to `staging`, release gate checks recorded & green (`internal/roles/release`), plus bug-bash tester entries and findings so Sign-off (`/c/r-20261201-090000-0004/signoff`) and Bug Bash (`/c/r-20261201-090000-0004/bugbash`) pages are richly populated.
     - **`r-20261201-090000-0005`** (`billing-api`, opened by `alex@local.test` — *"Stripe invoice webhook reconciliation"*): Completed and released conversation with sign-off, promotion record, and historical `agent_spans` distributed over the past 3 weeks so `/scorecard`, `/usage`, `/p/billing-api`, and `/u/dev` / `/u/alex` activity heat maps have real trend data.
  4. **Project & Cross-Cutting Features:**
     - **Kanban Board (`internal/board`):** 6–8 issues on `bakery-blog` across `backlog`, `implement`, `verify`, `done` columns with labels, confidence scores, assignees, and links to `r-20261201-090000-0003` / `r-20261201-090000-0004`.
     - **Project Env Vars (`internal/projectenv`):** 3–4 sample variables on `bakery-blog` across `development`, `preview`, `production` environments, encrypted using the active `T12_PROJECT_ENV_KEY`.
     - **Observer (`internal/observer`):** `observer.Setting{On: false}` plus 3–4 seeded historical log entries showing prior autonomous triage/decisions *(design call: keeping `On: false` prevents `t12-ui`'s live 10-second `observer.Loop` from burning tokens or resolving seeded blockers right after startup, while still populating `/observer` and letting the developer toggle it on manually)*.
     - **Feedback (`internal/feedbackdb`):** 3 sample reports (open, in-progress, resolved) submitted by `alex@local.test` and `sam@local.test` so Operator `/feedback` triage works immediately.
     - **Notifications:** Unread items naturally driven by pending approval / join request / open questions so the sidebar notification bell has live entries.

### 3. Skill & Docs Alignment

- Replace the body of `.claude/skills/factory-ui/scripts/dev.sh` (and `.agents/skills/factory-ui/scripts/dev.sh` if present — check whether `.agents` and `.claude` are symlinks or copies) so it delegates directly to `scripts/dev.sh "$@"`.
- Update `.agents/skills/factory-ui/SKILL.md` (and `.claude/skills/factory-ui/SKILL.md` if separate) Verify section to point to `scripts/dev.sh`, `dev@local.test` / `dev-pass-1234`, and `r-20261201-090000-0003` instead of the dead personal dump `shots@example.com` / `r-20261125-212436-7ecd`.
- Add a concise **Local UI & feature dev (with mock data)** subsection to `README.md` showing `scripts/dev.sh` and `--reset`.

## What's Left to the Builder

- Exact Go file decomposition inside `internal/devseed/` (e.g. `seed.go`, `guard.go`, `access.go`, `conversations.go`, `projects.go`, `seed_test.go`).
- Exact prose of mock conversation messages, board ticket descriptions, decision summaries, and feedback reports (keep them plain, realistic, and free of placeholder lorem ipsum).
- Exact local git repo contents for `bakery-blog`, `billing-api`, and `lab-notes` (minimal valid `.t12/config.json`, `.t12/preferences.json`, README, and 1–2 commits on `main` + `staging`).
- Exact verification of Vite proxy `Origin` header interaction with `t12-ui --url` so POST requests through `:5198/api/...` pass CSRF/origin checks cleanly.
- Checking whether `.claude/skills/factory-ui` and `.agents/skills/factory-ui` are symlinked or separate files before editing.
- Ensuring `scripts/dev.sh` gracefully handles `bun install` if `internal/ui/web/node_modules` is missing on a fresh clone.
