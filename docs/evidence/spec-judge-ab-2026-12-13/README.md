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

## Results, round 1 (the first prompt)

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

## Round 2: ask instead of decide, and leave `singular` out

Two changes, made after round 1 and measured the same way (same eight scripts, new conversations, `out2`, 47 of 48 audit calls parsed):

1. The turn after the findings tells the creator, for each finding, either to put in the draft what the person's words or the
   catalogue already give (changing only what the finding names, adding no other requirement or scenario, no split), or to ask
   the person an `open_point` with a recommended answer (at most 5 a turn); it may not settle a finding in `decided`.
2. The live review tells the judge not to judge `singular` or ask for splits in the set verdict, and drops any `singular`
   finding that still comes back.

The prefix is a new conversation per request, so P0 differs from round 1. Compare the change from P0 to P1, not the levels.

| Request | Gaps in P0 / P1 | Requirements | Scenarios | Decided-for-you | Questions put to the person | Turns after P0 | Cost off | + review | + fix turns and re-review | Guesses P0 to P1 (high) |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | ---: | ---: | :--- |
| bakery-blog | 5 / 3 | 12 to 12 | 19 to 27 | 5 to 5 | 5 | 2 | $0.65 | $0.06 | $0.80 | 5.5 to 10.5 (2.0 to 4.0) |
| dog-walking | 2 / 3 | 14 to 14 | 17 to 18 | 6 to 6 | 1 | 2 | $0.55 | $0.06 | $0.59 | 6.0 to 4.0 (4.0 to 2.0) |
| flower-shop | 4 / 2 | 12 to 14 | 26 to 32 | 4 to 6 | 1 | 2 | $1.19 | $0.07 | $0.71 | 6.0 to 8.0 (4.0 to 4.0) |
| habit-tracker | 2 / 0 | 17 to 18 | 20 to 23 | 8 to 8 | 2 | 2 | $1.06 | $0.07 | $0.58 | 7.0 to 7.0 (3.0 to 1.5) |
| memory-game | 2 / 0 | 10 to 13 | 16 to 20 | 4 to 4 | 3 | 2 | $0.78 | $0.07 | $0.42 | 5.0 to 5.0 (0.5 to 1.0) |
| photo-portfolio | 3 / 4 | 13 to 16 | 19 to 27 | 8 to 9 | 3 | 2 | $1.18 | $0.06 | $0.68 | 6.5 to 7.5 (3.0 to 3.5) |
| recipe-box | 6 / 3 | 12 to 12 | 20 to 33 | 5 to 5 | 5 | 2 | $1.03 | $0.06 | $0.64 | 9.5 to 8.5 (3.5 to 2.5) |
| wedding-countdown | 5 / 3 | 14 to 14 | 22 to 35 | 6 to 6 | 5 | 2 | $0.92 | $0.07 | $0.89 | 4.0 to 6.0 (2.0 to 2.5) |

| Mean over the eight | Round 1 (P0 to P1) | Round 2 (P0 to P1) |
| :--- | :--- | :--- |
| Requirements | 12.5 to 18.1 (+45%) | 13.0 to 14.1 (+8%) |
| Scenarios | 17.4 to 31.5 (+81%) | 19.9 to 26.9 (+35%) |
| Decided-for-you requirements | 5.9 to 10.5 | 5.8 to 6.1 |
| Requirements the person accepted | 4.2 to 5.1 | 5.0 to 5.8 |
| Gaps listed | 6.1 to 2.6 | 3.6 to 2.2 |
| Questions put to the person | 0.5 | 3.1 |
| Turns after P0 | 1.1 | 2.0 |
| Extra cost per conversation | $0.69 | $0.73 |
| Extra fix-turn seconds | 202 | 197 |
| Blind guesses (high weight) | 6.8 to 7.2 (3.1 to 2.6) | 6.2 to 7.1 (2.8 to 2.6) |
| Blind additions beyond the words | 15.1 to 15.6 | 13.2 to 15.6 |
| Pairwise: fewer guesses / more additions / rather build | P1 16 of 16 / P1 16 of 16 / P1 9, P0 7 | P1 16 of 16 / P1 16 of 16 / P1 11, P0 5 |

- **The two harms are fixed.** Requirement growth fell from +45% to +8%, scenario growth from +81% to +35%, and the creator no
  longer decides for the person: decided-for-you requirements stay at 5.8 to 6.1. It now asks 3.1 questions per conversation
  (up to 5), and the scripted person answers "You decide.", which takes the recommended answer as accepted.
- **It costs the same.** Asking takes a second turn, so the extra cost ($0.73) and time (197 s) match round 1.
- **The benefit is still not shown.** Blind guesses 6.2 to 7.1, high weight 2.8 to 2.6 (3 requests down, 4 up, 1 same; noise
  is about 2 per audit). Behaviour beyond the person's words rose by 2.4, which is what accepted recommendations are. In
  the pairwise comparison the engineer rather builds P1 in 11 of 16 (9 of 16 in round 1); that is not significant either.
- **The absolute and pairwise audits disagree**, P1 has fewer guesses in 16 of 16 comparisons but not in the counts, so this
  audit cannot separate the arms at this noise.

## Round 3: the Analyzer on both plans, counting escalations

The Analyzer is the first builder in a lane. When the plan leaves a decision it cannot take, it calls `escalate` with a question
instead of planning; that is the "builder had to guess or ask" event, and it is the cheapest one to measure.

- **Run.** The factory's own `analyzer.Run` (`analyzer.go.txt`) on the round-2 P0 and P1 of every request. For each plan a
  scratch project of the conversation's type (`t12 repo init`), the change committed to `staging`, one lane for each
  capability (`strategist.Tasks`, the deterministic split), the Analyzer input built as `stepAnalyze` builds it, model
  `claude-sonnet-5-5`, 3 runs of every lane. 276 lane runs, about $10 a pass.
- **Variant.** No cage: the session has `read`, `grep` and `glob` only, so it cannot run a command or write. Production
  gives it a cage with a shell. The lane split is the deterministic one, not the Strategist's, so lanes have no dependency order.
- **Two passes.** Pass A recorded the verdict and the question. Pass B, a full rerun, also recorded the plan's estimated lines,
  files, test changes and criteria by tier (`analyzer-pass-a.json`, `analyzer-pass-b.json`).

**Escalations: no signal.** 1 escalation in 552 lane runs (pass A, one run: recipe-box P1, `add-recipe` asked how to handle
sign-in not being built yet, which is lane ordering, not the spec). Pass B: none. Verdicts were `pass` on the other 551. P0 and P1
both sit at the floor, so this measure cannot show a benefit from the review at this size of spec.

**Planned build effort (pass B, mean over the 3 runs, per request):**

| Request | Lanes | Estimated lines P0 to P1 | e2e criteria | Files | Analyzer cost |
| :--- | :--- | :--- | :--- | :--- | :--- |
| bakery-blog | 6 to 6 | 1238 to 1715 | 11 to 14 | 44 to 46 | $0.41 to $0.43 |
| dog-walking | 4 to 4 | 653 to 717 | 7 to 6 | 24 to 22 | $0.28 to $0.27 |
| flower-shop | 7 to 8 | 2035 to 2246 | 11 to 17 | 62 to 67 | $0.49 to $0.59 |
| habit-tracker | 5 to 6 | 1040 to 1383 | 12 to 11 | 39 to 49 | $0.35 to $0.39 |
| memory-game | 4 to 4 | 930 to 837 | 9 to 13 | 31 to 28 | $0.29 to $0.23 |
| photo-portfolio | 7 to 7 | 1393 to 1633 | 16 to 19 | 57 to 59 | $0.46 to $0.46 |
| recipe-box | 6 to 6 | 1350 to 1637 | 13 to 16 | 51 to 54 | $0.43 to $0.52 |
| wedding-countdown | 6 to 6 | 1244 to 1515 | 4 to 9 | 36 to 35 | $0.42 to $0.44 |
| **Mean** | | **1236 to 1460 (+18%)** | **10.5 to 13.1 (+25%)** | **43 to 45 (+5%)** | **+7%** |

- Estimated lines rose in 7 of 8 requests and e2e criteria in 6 of 8. A sign test on 7 of 8 is p about 0.07. A lane's estimate
  varies by about 13% between runs of the same lane. These are the Analyzer's estimates, not built code.
- So the plan the person gets after acting on the review asks the builders for roughly a fifth more code and a quarter more
  end-to-end tests, and in return no builder question disappeared, because none was being asked.

## Round 4: the note asks for the person's own words, and the SproutDo spec

The note under a flagged plan no longer says "fix them". It lists the gaps and says the person can answer any of them in their own
words or confirm the plan as it is. The turn after it uses the person's words where they answer a finding, asks only when the
person asks it to close the gaps, and otherwise leaves the finding alone (`review.go`, `reviewPrompt`).

Then the same checks on the SproutDo specification (`sproutdo_product_specification_v2_1.md`, 13 KB, whole file as the first
turn), the larger spec the earlier note asked for. Driver: `driver-sproutdo.go.txt`; outcomes and Analyzer rows: `sproutdo/`.

- **Arms.** Two conversations, each to its first ready plan P0 (both were ready on the first turn, 0 open points), then:
  `fix`: the person says "fix them" (the old path); `own`: a model of another vendor (`openai-codex/gpt-6-luna`) plays the client,
  reads the specification and the gaps, and answers in its own words, or says "Confirm as it is". The two P0s are different
  conversations, so compare each P0 to its own P1.
- **Analyzer.** Same harness as round 3 (`analyzer.go.txt`), project type `web-app`, 3 runs of every lane, 60 lane runs, no cage.

| | Gaps listed | Requirements | Scenarios | Lanes | Estimated lines | e2e criteria | Files | Escalations |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| fix, P0 to P1 | 3 to 1 | 12 to 15 | 36 to 42 | 6 to 6 | 1656 to 2163 (+31%) | 10.0 to 11.3 | 29 to 46 | 0 of 18, 0 of 18 |
| own words, P0 to P1 | 2 to 3 | 12 to 17 | 33 to 41 | 4 to 4 | 1440 to 1770 (+23%) | 8.0 to 11.3 | 41 to 46 | 0 of 12, 0 of 12 |

- **Escalations: none again.** 0 in 60 runs. The builder's first session never asked, so this measure still cannot show a benefit.
- **A real gap was found, in both conversations.** Both P0s were flagged "as a whole" because the look was in no requirement. Counting
  18 concrete values from the spec (the five hex colours, the three fonts, 12 px, 16 px, 4.5:1, 375 px, `Menu`, "focus",
  `Escape`, `00:00`, and the two not-found strings) in the requirements and scenarios: P0 had 8 and 11 of 18, P1 had 18 of 18
  in both arms. The Look line in the plan summary named only "cream and green" and no hex value. So the plan after the review
  gives a builder the values the plan before it left out.
- **That is not a measured benefit.** The full spec text is also committed in the change folder (`proposal.md`, `srs.md`), which
  an Analyzer can read, and none of them asked. The values were reachable without the review; it is a plan-completeness gain, not
  a drop in questions.
- **It still grows the plan.** +31% and +23% estimated lines, +3 and +5 requirements. In the `own` arm the client's one
  paragraph answered the "look is not covered" gap, and the creator wrote the requirements from it. A single run per arm cannot
  say how much of the growth is the values and how much is the creator adding.
- **The judge is not stable.** The `own` arm went from 2 gaps to 3 after the answer, with different gaps each time (a "1 coin"
  singular wording, a disabled-button check with no disabled button). One conversation per arm does not settle whether answering in
  words lowers the count; the earlier rounds already showed the count is a noisy measure.
- **Cost.** The second turn cost $0.30 and 85 s (`fix`), $0.68 and 188 s (`own`, which wrote more); the review sessions $0.10 each.
  The Analyzer for a plan was $0.31 to $0.43.

Limits: two conversations, one spec, one run each, a simulated client, and the Analyzer without its cage.

## What follows from it

- `warn` stays the default: ignoring it costs about 6% of the Context conversation and changes nothing, and the gap lists are
  mostly concrete.
- The round-2 prompt and the `singular` skip ship: they remove the inflation and the deciding at no extra cost. They do not
  prove a gain, so nothing here supports `block`.
- Acting on the review has a measured cost (the extra Context turns and 18% to 31% more planned lines downstream) and no measured
  drop in builder questions. The note no longer invites "fix them": it asks for the person's own words, and the creator leaves
  the gaps the person does not answer.
- On a detailed spec the review found plan content the plan had dropped (the look's values), which the eight small requests could
  not show. A drop in builder questions would still need real builds with enough repeats to see a send-back change.
