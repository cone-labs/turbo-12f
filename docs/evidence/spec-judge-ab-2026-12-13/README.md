# A/B: the rubric review on and off, on a local factory

Question (ADR 0003): does the review (`T12_SPEC_JUDGE=warn`, see `docs/evidence/spec-judge-2026-12-13`) make the plan better enough
to pay for what it costs? The earlier note measured the judge alone. This one measures what a person gets when they act on it.

## Design

- **Arms.** A is `off`: the plan the person confirms is the first plan that is ready, P0. B is `warn` with a person who reads the
  gaps and says "fix them" once (and "You decide." if the creator then asks something), giving P1.
- **Paired from a shared prefix.** The review never changes a plan, so P0 is exactly what `off` yields. One conversation per
  request is run with `warn`, P0 is captured when it first reads ready, and only then does the person say "fix them". This
  removes model noise before P0: the arms differ only by the fix turn. It also means arm A's cost is the conversation up to P0.
- **Requests.** Eight scripted persons, each a one-sentence request and one paragraph covering the six must-haves (bakery
  blog, wedding countdown, habit tracker, photo portfolio, flower shop, dog-walking page, recipe box, memory game).
  `requests.json`. Later turns are always "You decide.".
- **Run.** The real `rolecontext.Start` and `Answer` against a local test database, real `omp` sessions on the harness default
  (`claude-sonnet-5-5`, which also ran the judge), `T12_OMP_PROFILE=default`. Driver: `driver.go.txt`.
- **Independent scoring.** A model of another vendor (`openai-codex/gpt-6-luna`) read each plan blind, without being told about
  the review or which plan came first. `audit.py.txt`, `render.go.txt`. Per request: two audits of each plan on its own (the
  decisions the engineer would have to guess, weighted high or low; and the behaviour the plan adds beyond the person's words),
  and two pairwise comparisons with the order swapped. 6 of 48 audit calls returned no JSON and were left out.
- **Not measured.** Builds. See the last section.

## Results

Plan size and cost, per request (cost is what the harness recorded per Context turn and judge session):

| Request | Gaps found in P0 / P1 | Requirements | Scenarios | Decided-for-you requirements | Questions put to the person | Cost off | + review | + fix and re-review | Extra seconds |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | ---: | ---: |
| bakery-blog | 6 / 4 | 13 to 21 | 17 to 26 | 7 to 12 | 0 | $0.95 | $0.05 | $0.54 | 167 |
| dog-walking | 6 / 2 | 15 to 20 | 18 to 23 | 8 to 12 | 0 | $0.71 | $0.07 | $0.39 | 109 |
| flower-shop | 7 / 4 | 12 to 23 | 21 to 42 | 4 to 12 | 0 | $1.33 | $0.06 | $0.58 | 188 |
| habit-tracker | 6 / 2 | 13 to 21 | 17 to 31 | 5 to 11 | 0 | $1.06 | $0.06 | $0.41 | 116 |
| memory-game | 5 / 2 | 11 to 17 | 14 to 25 | 6 to 12 | 0 | $0.72 | $0.05 | $0.41 | 120 |
| photo-portfolio | 7 / 3 | 12 to 16 | 19 to 42 | 7 to 10 | 4 | $0.99 | $0.06 | $1.36 | 449 |
| recipe-box | 6 / 4 | 12 to 12 | 17 to 35 | 4 to 6 | 0 | $0.88 | $0.06 | $0.70 | 236 |
| wedding-countdown | 6 / 0 | 12 to 15 | 16 to 28 | 6 to 9 | 0 | $1.02 | $0.06 | $0.64 | 231 |

The blind engineer, per plan on its own (mean of up to two samples; the same plan's two samples differed by 2 guesses on average
and by up to 5):

| Request | Guesses in P0 (high weight) | Guesses in P1 (high weight) | Additions in P0 | Additions in P1 |
| :--- | :--- | :--- | ---: | ---: |
| bakery-blog | 9.0 (2.5) | 9.5 (3.5) | 13.5 | 19.0 |
| dog-walking | 5.5 (3.0) | 5.5 (2.5) | 15.0 | 15.5 |
| flower-shop | 7.0 (3.0) | 12.0 (7.0) | 18.0 | 23.0 |
| habit-tracker | 6.5 (2.5) | 6.0 (0.0) | 17.0 | 16.0 |
| memory-game | 5.0 (2.0) | 5.0 (0.5) | 17.0 | 15.5 |
| photo-portfolio | 8.0 (4.0) | 6.0 (2.0) | 12.0 | 10.0 |
| recipe-box | 9.0 (4.0) | 7.5 (3.0) | 15.0 | 13.0 |
| wedding-countdown | 4.5 (3.5) | 6.0 (2.0) | 13.0 | 13.0 |

Pairwise, 16 comparisons (2 per request, order swapped): P1 has fewer guesses in 16, P1 adds more beyond the person's words in
16, and the engineer would rather build P1 in 9 and P0 in 7.

## What it shows

- **Reading the review is cheap; acting on it is not.** The judge session is about $0.06 and 15 s (6% of the Context
  conversation). One "fix them" turn plus both reviews adds $0.69 on average ($0.46 to $1.42) and about 3.4 minutes for the
  fix turn: +72% over `off` ($0.96 per conversation).
- **Acting on it inflates the plan.** Requirements 12.5 to 18.1 (+45%), scenarios 17.4 to 31.5 (+81%), requirements the creator
  decided for the person 5.9 to 10.5. The findings ask for splits and for missing scenarios, and the creator splits and adds.
  Every requirement and scenario becomes a test and a unit of build work downstream (not measured here).
- **It decides instead of asking.** The fix turn put a question to the person in 1 of 8 conversations (4 questions). In the
  other 7 the creator closed the gaps itself and announced it, for example the wording of a wait note. The prompt says to ask
  anything only the person can say.
- **The blind audit finds no clear gain.** Mean guesses 6.8 to 7.2 (high weight 3.1 to 2.6); 6 of 8 requests went down on
  the high-weight count, 2 went up (flower-shop 3.0 to 7.0). With a 2-guess sample noise, a sign test on 8 requests cannot
  tell this from nothing. Added behaviour did not fall (15.1 to 15.6). Compared side by side, P1 settles more and adds more,
  and the engineer's preference is split.
- **The judge never reaches zero.** After one fix turn 7 of 8 plans were still flagged (6.1 to 2.6 lines on average, 0 once).
  The judge's own count falling is not evidence: it is the metric the fix was aimed at.

## Limits

- Eight requests, one run each, one scripted person who always follows the advice once. A person who ignores it costs the 6%.
- The judge, the creator and the fix turn share one model; the auditor is another vendor but still an LLM judging plans, with
  noise of about 2 guesses per audit. It measures guessing and added scope; it is not a builder.
- The plans' downstream effect is unmeasured. A build A/B cannot be run at this scale: the earlier runs' send-backs had a
  mean of 6 and a standard deviation of 6.8 (10 matched requests), so detecting a 30% change would take about 220 builds per
  arm. Builds also cannot be forked from a shared P0 today (a confirmed conversation cannot be copied).

## What follows from it

- `warn` stays the default: ignoring it costs about 6% of the Context conversation and changes nothing, and the gap lists are
  mostly concrete.
- The fix path is the weak part and is not worth promoting to `block` as it stands. Two changes to try, each measured the
  same way before it ships (ADR 0003): turn findings into questions to the person (or recommended answers they can accept)
  instead of announced decisions, and drop `singular` findings from what the creator is asked to act on, since they ask for
  splits and the splits are the inflation.
