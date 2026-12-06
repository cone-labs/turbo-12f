# SproutDo: the factory against one agent on the same input (2026-12-06)

The question: is the factory worth its time and model fees, compared with one coding agent given the same input? Every
row below built SproutDo Request 1 (a daily to-do list with a coin reward and a Settings page, no sign-in, data in the
browser). One hidden acceptance test, which no worker saw, scored each output.

## How it was measured

- **Inputs** (in this folder): `input-vague.txt` is the vague idea. `input-answers.txt` is the one set of answers the
  person gave, word for word the same to the factory's Context creator and to the single agent. `input-detailed.md` is the
  detailed request (the SproutDo spec v2.2, Request 1 scope; the client's name line is removed here).
- **Single agent**: one `agy` session per input, `gemini-4-hydrogen` at medium effort, run in an empty folder with the
  person's normal agy setup (skills included), all tool permissions granted. The agent asked before building in the vague
  runs; it got the same answers file (Q&A) or "Just dive in and build it." (one-shot), and "Yes, build it." once to
  approve its own design. Cost is the token usage agy reported, priced with the factory's table (`internal/omprpc/pricing.go`).
- **Factory**: `t12 ask` → `t12 confirm` → `t12 run`, team flow, Docker sandbox, on an isolated database and state home.
  Cost is the sum of `agent_spans.cost_usd`; agent time is the sum of session durations (wall time is longer: the runs
  were stopped by factory bugs and resumed by hand, see below).
- **Acceptance**: `acceptance.mjs`, 17 browser checks taken word for word from the spec (titles, headings, copy,
  validation, the once-a-day reward, persistence, Settings editing, the 404 page, the phone layout, the midnight
  rollover). It serves each built site statically with a fallback to `index.html`.

## Results

| Input | Who built it | Model | Acceptance | Agent time | Model fees | Tokens |
|---|---|---|---|---|---|---|
| vague idea, no answers | one agent | hydrogen | 1 / 17 | 4 min | $0.54 | 1.4 M |
| vague idea + answers | one agent | hydrogen | **17 / 17** | 8 min | $1.06 | 2.6 M |
| vague idea + answers | factory | hydrogen | 16 / 17 | 2 h 55 min | $7.19 | 20.5 M |
| detailed request | one agent | hydrogen | **17 / 17** | 6 min | $0.66 | 1.8 M |
| detailed request | factory | neon | 16 / 17 | 3 h 25 min | $15.55 | 17.5 M |

What the factory delivers that the single agent does not, per run: a confirmed spec and test scenarios in
`openspec/changes/`, a browser scenario per requirement run on every part, screenshots of every screen compared against
staging, secret and dependency scans, an independent code review, a deploy dry-run of every merge, a hash-chained event
log, a release report and a sign-off gate. The acceptance test does not score any of that; it scores what the client sees.

## Reading it

- **On a small, well-specified app the factory does not pay for itself yet.** The single agent scored as well or better
  for about a seventh of the fees and a twentieth of the agent time. The factory's extra checks found nothing the client
  would see that the agent missed. Its one miss, in both runs, was the same: the Context creator wrote the Settings field
  as `("New default task" + "Add")`, the Engineer made the words a label, and the placeholder the client asked for was
  gone. That is fixed (`de668e63`); a fresh Context creator turn on the same answers now keeps both placeholders.
- **The answers carry the value, not who asks.** Both vague runs with answers scored the same as the detailed request;
  without answers the agent guessed and scored 1 / 17. The Context creator's three questions drew out the same
  information the single agent got from the same answers.
- **Where the fees go**: Engineer sessions are about 60 % of the factory's fees. Each of the five parts runs its own
  Analyzer, Engineer, checks, review and deploy dry-run, so a five-part plan for a 1,500-line app pays that overhead
  five times.
- One run per row: evidence, not proof (ADR 0003). The neon factory run and the hydrogen rows use different models;
  compare the hydrogen rows with each other.

## Errors met in the two factory runs, and what changed

Every stop below needed a person to resume the run. "PR" means PR #102 caused it.

| # | Run | What happened | Why | Fix (commit) | Proof |
|---|---|---|---|---|---|
| 1 | neon | Every new project failed its project gate at confirm | PR: `actionTimeout: … \|\| undefined` in the catalogue Playwright configs does not typecheck under `exactOptionalPropertyTypes` | `\|\| 0`, Playwright's default (`8fd29f23`); CI now typechecks and lints the three templates (`3bcd8ea2`) | gate passed on the next project; CI green |
| 2 | neon | Code review of one part died 4 times: `agy exited -9` | agy fails any stream-json input line over about 64 KB with a misleading startup error; the review prompt was 85 KB | a prompt over 40 KB goes to `prompt.md` in the attachment dir (`ede646b8`) | bisected by hand (45 k chars pass, 70 k fail); review and Engineer then ran; unit test |
| 3 | neon | The Engineer could not read that file | the guard hook only lets `read_file` into the attachment dir | the prompt file lives in that dir (`ede646b8`) | Engineer session passed |
| 4 | neon | UI check blocked a part on 6 pixels nobody changed | Chromium's partial raster drew a focused input's edge 3 ways on the same build | Chromium launches with `--disable-partial-raster` (`0215f0b6`) | 18 of 18 renders byte-identical; the part merged |
| 5 | both | A part blocked on `failed to construct executor … context deadline exceeded` or `authentication failed or timed out` (5 times) | agy's own backend or sign-in timing out on a slow network | startup failures retried with backoff over about 5 minutes (`63528e5e`, `68fe70f1`); a used-up quota is not retried | unit tests for both |
| 6 | neon | agy's quota ran out mid-run (resets in 121 h) and nothing could move the run to another harness | bootstrap wrote the host's harness into the project's preferences, pinning it | `roles.default` is written only when the project chose it (`384e14d9`) | unit test: a bootstrapped project follows the host after it switches |
| 7 | neon | The Strategist planner timed out (3 min) and fell back to one part per capability | neon was slow; hydrogen planned in 56 s | none: the fallback works and hydrogen fits | hydrogen run planned 5 parts |
| 8 | both | The progress line priced agy sessions about 6× too high (`est. $3.27` for a $0.56 session) | agy reports no cost, so every token was priced at the input rate | sessions add the cache-aware estimate (`53ccc923`) | later lines match `agent_spans` |
| 9 | hydrogen | The Settings part stopped to ask a person: its scenario needed Today's Garden, which a sibling part had just merged | a resumed Engineer did not pick up sibling merges, and it may not edit the sibling's files | a resume syncs the lane onto staging when that applies cleanly (`05c8e0c4`) | orchestrator test; the part's next check passed and merged |
| 10 | hydrogen | The quality part stopped twice on a wanted change (a contrast fix the review asked for changed the 404 screen) | the UI check's "unpredicted screen" went to the Engineer, who cannot edit the plan | those findings go to the Analyzer, as the routing rules say (`e4fd0f97`, `00cd59a1`) | orchestrator test; the Analyzer predicted the screen and the part merged |
| 11 | hydrogen | The Settings placeholder was lost (acceptance 16 / 17) | the Context creator dropped the role of quoted words | quoted words keep their role (`de668e63`) | fresh Context creator turn keeps both placeholders |
| 12 | — | 16 orchestrator tests failed, unseen | PR: removing the classic flow left them injecting failures into steps that no longer run; they skip without a database | ported to the team flow (`34903811`); CI runs them with a database | CI `orchestrator-db` green |

Not changed: the Context creator on `omp` with Claude Sonnet 4.6 timed out at 600 s while three baseline sessions ran on
the same subscription (a rate limit, not a factory bug), and the single-agent baselines asked before building even when
told nothing more (their skills do that).

## What the factory proved

The hydrogen run went from the vague idea, one round of answers and a confirmation to five merged parts, green release
checks (full E2E and build, every screen, red team), a sign-off and a release merge to `main`
(`7ba84ff Release 2026-12-06`). Production stayed a dry run because no hosting account was connected.
