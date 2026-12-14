# The spec judge on 21 confirmed changes

Question: if the spec judge (`assets/prompts/spec-judge.md`, `rolecontext.JudgeChange`) were part of the live gate, what would it
flag, how steady is it, and do its flags predict builder trouble? The judge had no caller outside `t12 eval`.

## Method

- **Corpus.** Every change committed on `main` or `staging` in the local project repos from earlier runs (`~/t12/*`, the dev
  seed projects): 21 distinct changes (bakery blog 9, billing API 1, SproutDo 11), 186 requirements. Loaded with `spec.Load`,
  deduplicated by content. No living specs exist for any of them, so the judge ran without them.
- **Controls.** The two shipped eval fixtures, `spec-judge-ambiguous` (should fail) and `spec-judge-clear` (should pass).
- **Runs.** `t12 eval run --role spec-judge --harness omp` three times over all 23 cases, one session each, with the default
  `omp` profile (`T12_OMP_PROFILE=default`). The model was the harness default; the eval summary does not record it or the cost.
  Tokens: 738,473 over 69 sessions, about 10,700 per session.
- **Trouble.** From each original request's event log, the number of `send-back` events. Only changes whose id is unique to
  one project could be matched to a request: 10 of 21.

## Results

| Change (project / id) | Requirements | Verdicts, runs 1-3 | Findings, runs 1-3 | Send-backs in the original run |
| :--- | ---: | :--- | :--- | ---: |
| bakery-blog-bakery-blog | 11 | fail / fail / fail | 4 / 3 / 4 | n/a |
| bakery-blog-catering-quote-calc | 1 | fail / fail / fail | 2 / 2 / 2 | n/a |
| bakery-blog-comment-back-button-guard-fix | 2 | pass / pass / pass | 0 / 0 / 0 | 0 |
| bakery-blog-comments-and-formatting-fix | 7 | fail / fail / fail | 3 / 2 / 3 | 11 |
| bakery-blog-finish-reader-comments | 8 | fail / fail / fail | 3 / 3 / 2 | 6 |
| bakery-blog-fix-comment-back-button | 2 | fail / fail / fail | 1 / 2 / 2 | 0 |
| bakery-blog-omarchy-bakery-blog | 10 | fail / fail / fail | 4 / 6 / 6 | n/a |
| bakery-blog-order-inquiry-allergens | 2 | fail / fail / fail | 2 / 2 / 2 | n/a |
| bakery-blog-tags-rss-and-post-editor | 6 | fail / fail / fail | 3 / 3 / 3 | 2 |
| billing-api-stripe-invoice-webhooks | 1 | fail / fail / fail | 2 / 2 / 2 | n/a |
| do-sprout-sproutdo-tasks-and-settings | 11 | fail / fail / fail | 3 / 3 / 3 | 0 |
| dosprout-sproutdo-daily-tasks-settings | 12 | fail / fail / fail | 6 / 7 / 7 | 0 |
| sproutdo-app-sproutdo-first-draft | 16 | fail / pass / pass | 1 / 0 / 0 | 13 |
| sproutdo-omarchy-sproutdo-daily-tasks-and-settings | 12 | fail / fail / fail | 5 / 6 / 5 | 19 |
| sproutdo-run1-sproutdo-finish-navigation-quality | 10 | fail / pass / pass | 2 / 0 / 0 | n/a |
| sproutdo-run1-sproutdo-focus-outline | 10 | fail / fail / pass | 1 / 1 / 0 | n/a |
| sproutdo-run1-sproutdo-quality-finish | 9 | fail / fail / fail | 2 / 3 / 2 | n/a |
| sproutdo-run1-sproutdo-v2 | 20 | pass / fail / fail | 0 / 1 / 1 | n/a |
| sproutdo-run1-sproutdo-wcag-aa | 11 | pass / pass / fail | 0 / 0 / 1 | n/a |
| sproutdo-sproutdo-v2 | 13 | fail / pass / pass | 2 / 0 / 0 | n/a |
| tokyo-garden-sproutdo-core-tasks | 12 | fail / fail / fail | 4 / 6 / 6 | 9 |

- **It fails nearly everything.** Run 1 failed 18 of 21 (86%). Across the three runs, 14 changes failed every time, 1 passed
  every time (a two-requirement fix), and 6 changed verdict. A blocking gate would have held most of these confirmed changes,
  and held some of them on one run but not the next.
- **The controls disagree with their own labels.** `spec-judge-ambiguous` failed all three runs, as intended.
  `spec-judge-clear` also failed all three, with the same kind of gaps (no empty-list or fewer-than-20-posts scenario, no
  article page requirement). Either the fixture is thinner than its name or the judge is strict.
- **What it flags.** Per run, about 35 of the 186 requirements: `singular` 14 to 16 findings, `complete` 8 to 10, `unambiguous`
  6 to 9, `correct` 2 to 4, `verifiable` or `conforming` at most 2, plus 15 whole-set findings in each run.
  Most are concrete and checkable: a price or count the requirement never states (`catering-quote-calc`: no pastries per
  person or price per tray), a term outside the glossary (`stripe-invoice-webhooks`: "ledger balance"), a stated limit with
  no scenario (`tags-rss-and-post-editor`: the 20-post feed). `singular` is a style call: it asks to split a requirement.
- **It does not predict builder trouble in this sample.** Spearman rank correlation of mean findings with send-backs is
  0.09 over the 10 matched changes. `sproutdo-first-draft` had 13 send-backs and 0.3 findings; `sproutdo-daily-tasks-settings`
  had 6.7 findings and none. Requirement count correlates better with send-backs (0.55). Ten changes cannot rule out a
  weak link, and size confounds both.

## What it does not show

- Whether a flagged gap, if closed, would have saved a send-back. That needs a run with and without the review on the same
  request, which this note does not have.
- Anything about the Context creator reacting to the findings; the live wiring was added after these runs.
- The model: the harness default was used and not recorded.
- The matching is by change id in the request log; ids that exist in two projects were left out.

## Decision

The judge is wired into the live gate as `T12_SPEC_JUDGE=warn` (advise, never hold). `block` exists, holds at most two failing
reviews in a row, and is not the default. To promote it, rerun this with the review on and off for the same requests and
compare send-backs and cost (ADR 0003).
