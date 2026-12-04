# ![](assets/brand/final/favicon.svg) turbo-12f

**A software factory for turning a plain-language request into a tested change you can review and release.**

Describe what you want in the web app or with `t12 ask`. Confirm the spec before agents write code, watch independent parts build in parallel, and inspect the checks and evidence before signing off.

[Try it locally](#try-it-locally) · [Run a real project](#run-a-real-project) · [Hosted app](https://app.turbo-12f.ggff.net/) · [Documentation](https://docs.turbo-12f.ggff.net/)

![Factory overview for a seeded project. The map shows three parallel build lanes, including a stopped safety check with a next step.](assets/readme/factory-overview.webp)

## Try it locally

Use the seeded demo to explore the web app without a Neon account, GitHub App, or model credentials. You need Git, the Go and Bun versions in [`mise.toml`](mise.toml), and either local PostgreSQL server tools or a running Docker daemon.

```sh
git clone https://github.com/cone-labs/turbo-12f.git
cd turbo-12f
scripts/dev.sh
```

Open [localhost:5198](http://127.0.0.1:5198/) and use the sign-in link printed by the script, or sign in as `dev@local.test` with password `dev-pass-1234`. Start with the [build overview](http://127.0.0.1:5198/c/r-20261201-090000-0003/overview), then open the [release checklist](http://127.0.0.1:5198/c/r-20261201-090000-0004/signoff). Both use seeded data.

The launcher starts Postgres, seeds `t12_dev`, and runs the Go API on port `8796` and the Vite UI on `5198`. It leaves `t12_test`, Neon, and `~/.config/t12/env` alone. `scripts/dev.sh --reset` deletes and recreates the demo database and scratch repositories.

## How it works

| Step | What happens |
| --- | --- |
| Ask | The Context creator asks what is still undecided and drafts the requirements, test scenarios, and manual acceptance checklist. |
| Confirm | You review the plan. The factory records the confirmed spec under `openspec/changes/` on the project's `staging` branch. |
| Run | Independent parts build in parallel. The factory records tests, reviews, and failures per lane, and pauses when it needs a decision. Passing work lands on the project's `staging` branch. |
| Release | Try the build, complete the bug bash, and inspect the release checks. A person signs off before the release merge to `main`. |

![Release checklist showing the test site, bug bash, review, and parts before sign-off.](assets/readme/release-signoff.webp)

The workflow follows [12-Factor Agents](https://github.com/humanlayer/12-factor-agents). Models plan and implement; scripts decide whether configured checks passed. A hash-chained event log and stored artifacts let you verify what ran. A passing check covers what it tested; it does not replace acceptance or sign-off. See the [verification boundaries](CONTEXT.md).

## Run a real project

The factory runs on Linux (amd64 or arm64) and macOS 26 or later. Building in parallel lanes requires a running Docker daemon. The [installation guide](https://docs.turbo-12f.ggff.net/docs/getting-started/installation) covers the pinned tools, Docker setup, and signing in to `agy` or `omp`.

From the repository root, run:

```sh
scripts/setup.sh
```

Add a pooled Neon connection string as `DATABASE_URL` in `~/.config/t12/env` (mode `0600`). Generate a key with `openssl rand -base64 32` and save it as `T12_PROJECT_ENV_KEY` in the same file. Keep that key backed up: losing it makes stored connections and project variables unreadable.

```sh
bin/t12 db migrate
bin/t12 ui
```

Open [localhost:8790](http://127.0.0.1:8790/) and connect your GitHub account and `agy` or `omp` under **Connections**. Hosted conversations use the requester's own connections. For team hosting, email and GitHub sign-in, or a Vercel deployment with a GitHub Actions worker, see [hosting](docs/hosting.md) and [cloud hosting](docs/cloud-hosting.md).

Postgres holds the factory's durable records. The state home (`~/t12/home` by default) contains rebuildable worktrees, caches, and cages. [ADR 0005](docs/adr/0005-neon-source-of-truth.md) explains that split.

### Use the CLI

Start with a bakery blog, then use the conversation ID printed by `t12 ask` in the remaining commands:

```sh
bin/t12 repo init --name bakery-blog --type web-blog
bin/t12 ask --project-dir ~/t12/bakery-blog "I want a blog for my bakery"

id='<conversation ID>'
bin/t12 ask --conversation "$id" --answer "..."
bin/t12 confirm --conversation "$id" --acceptor Lan --name bakery-blog
bin/t12 run --conversation "$id"
bin/t12 conversation verify --conversation "$id"
```

Answer questions until the plan is ready to confirm. If a build pauses for more input, resume with `bin/t12 run --conversation "$id" --answer "..."`. Follow the [first-project walkthrough](https://docs.turbo-12f.ggff.net/docs/getting-started/first-request) for preview, bug bash, and release.

## Build and test

The Go module uses only the standard library. The web app lives in [`internal/ui/web/`](internal/ui/web/); `scripts/build-ui.sh` builds the bundle the Go server embeds.

```sh
scripts/build-ui.sh
go build -o bin/ ./cmd/...
go test ./tests/unit/... ./internal/...

cd internal/ui/web
bun run typecheck
```

Go tests that need a database use `T12_TEST_DATABASE_URL`, not `DATABASE_URL`. Run `scripts/test-db.sh start` from the repository root for a disposable local database and the variables to export. See [contributing](CONTRIBUTING.md) for test tiers and verification rules.

Pull requests for this repository land on `staging`, the default branch, and close their issues there. Only release PRs from `staging` target `main`.

## Documentation

| If you want to… | Read |
| --- | --- |
| Learn the commands and configuration | [CLI reference](docs-site/content/docs/reference/cli.mdx) · [Configuration](docs-site/content/docs/reference/configuration.mdx) |
| Understand roles, state, and evidence | [Architecture](docs-site/content/docs/architecture/overview.mdx) · [Glossary](GLOSSARY.md) · [Architecture decisions](docs/adr/) |
| Operate the factory | [Handover](docs/handover.md) · [Metrics](docs/metrics.md) · [Connections and credentials](docs/connections-security.md) |
| Use the task-file workflow or standalone helpers | [CLI reference](docs-site/content/docs/reference/cli.mdx) · [`t12-adapter` and `t12-runner`](assets/adapters/README.md) |
| Give an agent repository context | [`llms.txt`](llms.txt) |

[Changelog](CHANGELOG.md) · [Security policy](SECURITY.md) · [License](LICENSE)
