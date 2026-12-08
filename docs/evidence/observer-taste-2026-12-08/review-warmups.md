# Observer warm-ups: cross-discipline review

Review date: 2026-12-08. Read-only review. No source file was changed. No game was finished, and no button that writes to the profile was pressed. The headless browser blocked every `POST` to `/api/observer/taste/play`, `/taste/self` and `/observer/verdict` as a second guard, and no request was blocked because none was sent.

## Scope and coverage

**Scope.** This review covers the `/observer` page tiles that teach and show taste, and all of the question content:

- **UI:** `pages/observer.tsx`, `components/observer/{portrait,trait-radar,evidence-heat}.tsx`, `components/observer/warm-up/*` (`warm-ups`, `warm-up-dialog`, `rounds-game`, `balloons-game`, `pick-game`, `mini-screen`), the journal cards and Right call / Not me taps (`components/observer-shared.tsx`), and `components/account/observer-history.tsx`.
- **Content and scoring:** `internal/access/taste_catalogue.go` (every game, round and option), `taste.go`, `taste_games.go`, `taste_habits.go`, `taste_verdict.go`, and the handlers in `internal/ui/taste.go`.

I treated this as a screen and flow review, not a change review.

**Stack.** React 19, Tailwind v4, cone-labs components (Base UI under them), Phosphor icons, and the spring utilities `spring-spatial-*` / `spring-effects-*` (`src/index.css:448-490`), which already swap spatial springs for effects springs under reduced motion. There is also a `motion/react` helper, `spring()` / `springCss()` in `src/lib/motion.ts:35-49`. Dark theme is the default.

**Project docs found.** `DESIGN.md` (§3 colour, "Colour is never alone", charts use `--chart-1..5` at `DESIGN.md:54`; §8 motion rules at `DESIGN.md:125`), `design/tokens/tokens.css`, `design/mock-templates.md`, `design/vercel-lessons.md`, `CONTRIBUTING.md`, and the `bun run design` checker (`internal/ui/web/scripts/check-design.ts`). There is no `AGENTS.md` or `CLAUDE.md` at the root or in `internal/ui/web/`.

**Global focus.** An unlayered `:focus-visible { outline: 2px solid var(--ring) }` (`src/index.css:246-250`) beats every `outline-none` utility. Controls that look ringless in source (`observer-shared.tsx:142`, `:195`, `evidence-heat.tsx:47`) do get a ring, so they are not findings.

| Domain | Evidence inspected | Result |
| --- | --- | --- |
| Accessibility | Accessibility-tree snapshots of all three tiles and of all five warm-up dialogs; keyboard walk (Tab/Enter/Escape) in each game; focus after pick, after Collect and after close; reduced-motion emulation; `aria-pressed` on every toggle | 5 findings (3 trigger) |
| Layout | Rendered at 1280, 390 and 320 px; horizontal overflow measured (none); every dialog's height against a 640 px viewport; Done reachable at 320 px | Clear (narrow-width issues fall under Typography) |
| Writing | Every catalogue string, reflection generator `noticed()`, `sentences` and portrait copy, empty and error copy, the copy that frames the games | 2 findings |
| Typography | Radar label size at 320 px measured; type round rendered in Chromium; mini-screen font stacks | 2 findings |
| Colors | Measured WCAG contrast of every mini-screen text pair and heatmap cell; token roles against `DESIGN.md:54` | 2 findings (one shared with Accessibility) |
| UI | Card, chip and counter states read from code and screenshots; Balloons counters | Folded into Accessibility #8 (coin counters) |
| Motion | Every transition in scope: spring utilities, `starting:` enters, the Balloon scale with `motion-reduce:transition-none`; computed `transition-property: none` under reduce | Clear for existing motion; animation taste is in the Improvement plan |
| Catalogue and scoring (no `better-*` owner; reported because it is in scope) | Script-parsed catalogue: every option's effects, per-axis direction counts, simulated reflections and confidence for every all-same-letter play; live `GET /api/observer/taste` | 5 findings |

## Findings

Ranked by severity, then by reach. Rows marked HIGH are escalation triggers.

| # | Severity | Domain | Location | Before | After | Why |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | HIGH | Accessibility | `warm-up/rounds-game.tsx:24-25`, `warm-up/mini-screen.tsx:250` | For chat rounds the card renders only `<ChatPreview>`, whose root is `aria-hidden`, and the `{!chat && …}` label is skipped. The tree shows `button`, `button`, `button`, `button` with no names in every Say it your way round (observed). | Move `aria-hidden` from the `ChatPreview` root to the incoming bubble only. The reply bubble's text then becomes the button's name ("Yep, ship it."). | All twenty reply choices are unnamed controls, so a screen-reader user cannot play the game (4.1.2). |
| 2 | HIGH | Colors / Accessibility | `evidence-heat.tsx:11-14`, `:45`, `:58-65` | Direction is `--info` for "low" and `--primary` for "high". The legend reads "First word of the pair / Second word of the pair", but the pair words never appear in the table (row header is only "Risk"). Weak cells measure 2.13:1 (`--info` at 40%) and 2.50:1 (`--primary` at 40%) on `#131014`. | Show the lean in position, not hue. Render each cell as a diverging bar from the middle: left for the Low word, right for the High word. Use one chart token (`--chart-1`), and put the pair words in the row header ("Risk · Careful – Bold"). Delete the two-colour legend. | Meaning is carried by colour alone (1.4.1). Graphics fall below 3:1 (1.4.11). Using a status token for data breaks `DESIGN.md:54`. The legend points at words the reader cannot see. |
| 3 | HIGH | Accessibility | `internal/ui/taste.go:115-120`, `portrait.tsx:78-86` | `Said = 1` is set for any self signal, so "In between" (value `0`) comes back as `said: 1`. The UI then fills the **High** button, and the `said === 0 && …` branch can never be true. None of the three buttons has `aria-pressed`. | Send `said` as `"low" \| "high" \| "middle" \| ""` from the server and select on it. Add `aria-pressed` to the three buttons, as the journal's Verdict already does (`observer-shared.tsx:86-91`). | After a person says "In between", the screen shows the opposite end as their own claim, and a screen reader hears no state. |
| 4 | HIGH | Writing / Accessibility | `warm-up/warm-up-dialog.tsx:58-63`, `pages/observer.tsx:130` | A failed save shows a toast with the server's raw message and then calls `setRound(r+1)`, which remounts the game from round one and drops every pick. If `/taste` fails to load, `{taste && …}` renders neither tile and says nothing. | Keep `form` in state. On failure, show inline text in the dialog, "Couldn't save your answers. Check your connection and try again.", with a **Try again** button that resends the same `form`. On the page, render the Warm-ups tile with the load error and a **Reload** button. | The error names no recovery, and the person loses a minute of answers. The tile vanishes without explanation. |
| 5 | MEDIUM | Catalogue | `internal/access/taste.go:111-112`, `:126-136`, `taste_games.go:125-130` | Every effect of every option is a separate weight-1 signal (1.5 in What matters), and confidence = W/(W+3). Picks that disagree still add weight. Measured: one play of each game gives `known: 0.92` (11 of 12 traits "trusted"). One "Control" card gives an autonomy score of −0.36 at confidence 0.33, which is enough for the portrait sentence "You want to be asked on anything that matters." | Weight per **round**, not per effect: split weight `1` across an option's effects. Multiply confidence by agreement, `|Σ v·w| / Σ |v|·w`, so evidence that goes both ways lowers trust. Cap the game source's share so habits and verdicts are needed before "trusted". | The Observer acts for the person on readings it calls trusted after about five minutes of play. Mixed evidence looks like certainty. |
| 6 | MEDIUM | Catalogue | `taste_catalogue.go:37,40,43-44,51-52,58,76,82,93-94` | Pure taste picks write personality traits: Cool palette → Warmth "Reserved"; Rounded type → "Warm"; Mono → Basis "Evidence"; Experimental page → Risk "Bold"; Quiet page → Detail "Big picture"; "Whatever my phone says" → Delegation "Just handle it"; "Nothing: it just appears" → Risk "Bold". | Delete these effects and keep the favourite tags (see Improvement plan §1). Teach aesthetics on their own axes or as tags, never on personality axes. | Simulated: choosing system theme alone makes the reflection say "You would rather it was handled, and told afterwards." The person reads that as being judged on a colour choice. |
| 7 | MEDIUM | Catalogue | `taste_catalogue.go` (all packs); counts below | Directions are lopsided. Basis has 13 positive and 1 negative effect, Warmth 24 and 2, Structure 21 and 2, Detail 18 and 5. The hedge option in Ship it? usually adds Structure (an all-"c" play reads "Planned" from eight values). The only route to "Gut feel" is "Trust my taste". | Rebalance with the round and option changes in Improvement plan §6: low-pole cards in What matters, and two new Ship it? rounds. Remove structure bonuses from hedges. | Everyone drifts to Evidence, Warm and Planned, whoever they are, so the Observer copies the catalogue's bias, not the person. |
| 8 | MEDIUM | Accessibility / UI | `warm-up/balloons-game.tsx:97-100`, `:66-67`, `:87-89` | Collect disables itself (`pumps === 0`) while it has focus. Focus falls to `<body>` (observed) and only returns on the next Tab. Two identical coin icons show banked and at-stake numbers, and the labels exist only as `sr-only`. | Move focus to Pump when the next balloon starts (a ref plus `focus()` in `next`). Give the counters visible words: "Banked" and "This balloon". | A keyboard or screen-reader player loses their place on every Collect. Sighted players cannot tell which number is safe. |
| 9 | MEDIUM | Accessibility | `warm-up/pick-game.tsx:43`, `:76` | Once three cards are picked, a fourth tap does nothing and says nothing. Done stays `disabled` until exactly three are picked. | When three are picked, let a new tap replace the oldest pick, so a tap always does something. Keep Done enabled and, with fewer than three, show "Pick three to finish" in the existing status. | A silent no-op and a disabled submit hide what the person must do. This is the "disabled until valid" pattern. |
| 10 | MEDIUM | Writing | `taste_games.go:246-272`, `:143` | One value at or above 0.3 prints a full trait sentence. Pick your screen can print up to ten sentences plus a favourites list (simulated all-"d" play). Axis labels make odd sentences: "On taste for new you went both ways", "On words you went both ways". The free line is stored (`profile.go:247-248`) and nothing says so. | Print a sentence only when at least two picks from different rounds agree. Cap it at three lines, strongest first. Phrase each line as a guess that cites the pick ("You chose Buy now and A price and a button. I'd guess you like getting to the point."). Add a line: "I kept your reply as an example of how you write." | Over-claiming from one tap makes the game feel like a personality test, which is what makes people defensive. |
| 11 | MEDIUM | Catalogue | `taste_games.go:182-186`, `:194-199`, `taste_habits.go:49` | `casualness()` matches substrings, so "hey" matches "they", "ok " matches "look " and "book ", and "cool" matches "uncool". Any rune above U+2600 counts as an emoji, which includes all of Chinese, Japanese and Korean script. | Match whole words (`strings.FieldsFunc`, then lower-case word equality). Detect emoji with `unicode.Is(unicode.So, r)` or the emoji ranges, not `> 0x2600`. | Everyday words and whole writing systems are read as "Casual". Habits feed the same function, so the error keeps coming back. |
| 12 | MEDIUM | Catalogue | `internal/access/taste.go:310-320`, `:361-366`, `:376` | `ClearGame` clears signals but not favourites, so a replay appends new tags next to the old ones. The live profile holds "words-led pages" **and** "video pages" (both from the hero round), and "playful motion" **and** "instant pages" (both from the loading round). These go to the Observer as `favourites` (`profile.go:250-251`). | Key favourites by `game:round` (a map, or a `Signal`-like key) so a replay replaces that round's tag. | The Observer is told the person likes opposite things, and old picks outlive the person's change of mind. |
| 13 | MEDIUM | Typography | `warm-up/mini-screen.tsx:8`, `taste_catalogue.go:49-52` | `ui-rounded, 'SF Pro Rounded', 'Nunito'` falls back to the system sans in Chromium (screenshot: "Rounded" uses the same face as "Clean sans"; only the radius and orange accent differ). The type round also changes accent colour per option (red Serif, orange Rounded, black for the others). | Replace "Rounded" with a face every platform renders from the existing stacks, such as "Display: big and tight" (sans, larger, tracking `-0.02em`). Hold accent, radius and colour constant across the round so the face is the only thing that changes. | The option contradicts its label for Chrome, Edge and Firefox users, and the pick measures colour, not type. |
| 14 | MEDIUM | Colors | `warm-up/mini-screen.tsx:23`, `:123`, `:89`, `:97`, `:150`, `:184`; colours in `taste_catalogue.go:38,43,45,52,61,63,68,75,88` | Measured: Lively "Grab a loaf", the "NEW" tag, "Let's get baking!" and Light "Try again" are 3.30:1. Rounded "Visit" and the bottom-bar tab are 3.68. Warm "See today" is 3.50. Earthy is 4.39. "Buy now" and "Order" are 4.28. The `opacity-60` captions are 3.78–3.84. | Darken the accents, keeping each hue: `#E4572E`→`#C2410C` (4.64), `#C4622D`→`#A34F22` (4.86), `#5C6B3C`→`#4F5C33` (5.46), `#D92D20`→`#B42318` (5.82). Change `opacity-60` to `opacity-75` (5.85–5.99). | The previews are pictures, so 1.4.3 arguably does not apply. But every failing pair is on the lively or warm side, so those options look worse, the picks tilt toward "Quiet", and the Observer learns taste from designs that fail the project's own bar. |
| 15 | MEDIUM | Typography | `trait-radar.tsx:35`, `:52` | The SVG is `viewBox 0 0 460 360` with `text-xs` labels. At 320 px the SVG renders 254 px wide, so 12 px labels draw at about 6.6 px (measured). | Below a container width where labels fall under 12 px, hide the radar (`hidden @md/main:block` on the wrapper). The trait rows below carry the same words. Otherwise draw the labels as HTML around the SVG. | The labels are unreadable on phones, and the rows already say the same thing. |

The cap excluded no findings. Lower-priority notes are in the Improvement plan.

## Verification

Passed or observed:

- `bun scripts/check-design.ts` in `internal/ui/web`: "Design check passed (379 files)".
- Headless Chromium 1255 through `playwright-core` (throwaway scripts in `/tmp/obsrev`, outside the repo; that folder, including the screenshots named in this report such as `duel-r8` and `observer-portrait-w320.png`, was deleted afterwards, so rerun the walk to see them again). Signed in as dev@local.test, opened `/observer` at 1280×900, 390×900 and 320×900, with reduced motion off and on.
  - `document.documentElement.scrollWidth` equalled the viewport at all three widths, so there is no horizontal overflow.
  - Accessibility tree of the Warm-ups, Portrait and Decisions regions and of all five dialogs: Say it your way has four unnamed buttons per round. What matters names each card with title and hint. Pick your screen and Ship it? choices are named by their titles.
  - Keyboard: after a pick in a rounds game, focus goes to the dialog and the next Tab reaches the first choice. After Collect in Balloons, focus goes to `BODY`. Escape closes every dialog and returns focus to "Play again".
  - The heatmap has 15 tab stops in the dev profile.
  - Reduced motion: the balloon's `transition-property` computes to `none`.
  - At 320×640, What matters' Done button can be scrolled into view (y 599–632).
  - Radar text: font-size 12px in an SVG rendered 254 px wide.
  - Type round screenshot: "Rounded" renders in the same face as "Clean sans".
  - Pick your screen rounds 1–9 visited (picks of option a on rounds 1–8; the tenth round was never shown, so nothing was sent). Balloons: on balloon one, pumped three times and pressed Collect (balloon one of five, so nothing was sent); in a second run, pumped balloon one until it popped, then closed. What matters: four cards tapped, three stayed pressed, then closed with Escape.
- `GET /api/observer/taste` (read only): `known: 0.92`; favourites include both hero-round tags and both loading-round tags.
- Python parse of `taste_catalogue.go`: per-axis counts, a replica of `noticed()`, and the confidence formula for every all-same-letter play (numbers quoted in the content section).
- WCAG contrast computed for every mini-screen text pair and both heatmap colours (sRGB relative luminance).

**Not verified**

- The reflection screen and the saving state were not rendered, because both need a finished game. They were reviewed from source only (`warm-up-dialog.tsx:14-48`).
- No screen-reader run (VoiceOver or NVDA). Names and roles come from Chromium's accessibility tree.
- Light theme contrast.
- 200% zoom.
- Windows and Linux font fallback for the mini-screens (the Chromium result on macOS stands for the fallback chain).
- The journal "Right call / Not me" taps were inspected in code and in the tree only; they were not pressed.

## Verdict

**Block.** Four HIGH findings remain: unnamed reply buttons (#1), colour-only heatmap (#2), the wrong selected state after "In between" (#3), and a failed save that wipes the game (#4). Every domain was inspected. The catalogue and scoring rows are outside the `better-*` skills and are reported as content findings.

---

## Content review: every pack, round and option

Key: **D** distinct on the one thing the round asks · **B** balanced (no right answer, nothing silly or loaded) · **G** readable at a glance · **I** inclusive (not culture, age or ability specific; emoji or colour not the only carrier) · **E** effects believable. ✓ = fine, ~ = weak, ✗ = fails.

### Pick your screen (`taste_catalogue.go:33-96`)

| Round | D | B | G | I | E | Notes per option |
| --- | --- | --- | --- | --- | --- | --- |
| calm, "A page for the bakery" (36-41) | ✓ | ~ | ✓ | ~ | ✗ | Quiet: detail −0.3 is not believable (minimalists are often detail people). Lively: look +0.8 fine. Editorial: look +0.1 teaches nothing; voice +0.5 from a page style is a stretch. Experimental: `> loaf.exe` and "run" are a developer in-joke, and risk +0.3 mixes style with risk. Lively CTA contrast is 3.30. |
| palette, "Pick a mood" (42-47) | ✓ | ✓ | ✓ | ✓ (named, not colour-only) | ✗ | Same copy on every card isolates colour well. Warm +0.5 and Cool −0.4 on **Warmth** (a people trait) are not believable. Earthy novelty −0.3 and look −0.2 are doubtful. Loud fine. Warm 3.50, Earthy 4.39. |
| type, "Pick a typeface" (48-53) | ✗ | ✓ | ✓ | ✗ | ✗ | Rounded renders as sans outside Safari (Finding 13). Accent and radius change with the face. Mono → basis +0.3 and detail +0.4, and Rounded → warmth +0.6, are not believable. Clean sans look −0.2 is all it teaches. |
| dash, "Your shop's numbers, today" (54-59) | ✓ | ✓ | ✓ | ✓ | ~ | The four formats are well chosen. Font and palette also change (mono table, serif sentence). Sentence → warmth +0.3 is doubtful. The table on detail, basis and structure is plausible. |
| hello, "The order button says" (60-65) | ✗ | ~ | ✓ | ✓ | ~ | "Reserve for tomorrow" is a different action, not a different voice. "Buy now" is on a red danger-like fill (`#D92D20`), which loads it. Each card has a different accent. "Let's get baking!" is 3.30. |
| oops, "When a payment fails" (66-71) | ✓ | ✗ | ✓ | ~ | ✗ | "Kind and full" is the obvious right answer by the project's own writing rules. "Short and plain" uses "Something went wrong", which the same rules call bad copy. "Exact" relies on "code 402", a developer detail. "Short and plain" → directness −0.2 (Gentle) contradicts its label. It is the only Brevity route in this pack (+0.6). "Light" uses emoji, but the words carry the meaning too. |
| nav, "Finding your way around" (72-77) | ✓ | ✓ | ✓ | ✓ | ~ | Only "Just search" is on black with a neon accent, which is a confound. Search detail +0.3 and top tabs look −0.3 are doubtful. |
| loading, "While it loads" (78-83) | ✗ | ✓ | ~ | ✓ | ✗ | The previews are still images (screenshot `duel-r8`), so "calm motion" and "playful motion" cannot be judged. "Nothing: it just appears" → risk +0.4 is not believable. Move this round to the animation warm-up. |
| hero, "The first thing a visitor sees" (84-89) | ✓ | ✓ | ✓ | ~ | ✓ | Fine. "£38" is GBP-specific. "A short film" is only a play icon. |
| light, "Late at night, you want" (90-95) | ✓ | ✓ | ✓ | ✓ | ✗ | Dark and Light carry no effect (tag only), which is fine but should be stated. "Whatever my phone says" → autonomy +0.3 and structure −0.3 is not believable. "Warm and dim" → warmth +0.4 conflates. |

### Ship it? (`taste_catalogue.go:98-163`)

| Round | D | B | G | I | E | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| typo (102-107) | ✓ | ✓ | ✓ | ~ (Friday-to-Monday work week) | ✓ | d: pace +0.1 teaches nothing. |
| recommend (108-113) | ✓ | ✓ | ~ ("the factory" is jargon) | ✓ | ✓ | The best Delegation round, because it is the Observer's own job. |
| package (114-119) | ✓ | ✓ | ✓ | ✓ | ✓ | c: risk +0.1 teaches nothing. |
| wow (120-125) | ✓ | ✗ | ✓ | ✓ | ~ | d, "safe layout with one wow detail", is a compromise that pulls most people. Its effects (0.1/0.2/0.1) teach almost nothing. Only round in the pack for Design and Taste for new. |
| numbers (126-131) | ✓ | ✓ | ✓ | ✓ | ~ | d, "Ask a few customers", → warmth +0.5 should be basis-low (qualitative), not Warmth. This round holds the only Gut-feel option in the whole catalogue. |
| launch (132-137) | ✓ | ~ | ✓ | ✓ | ~ | c is the conditional hedge again, and gets structure +0.5. |
| early (138-143) | ✓ | ✓ | ✓ | ✓ | ✓ | c gets structure +0.4 for "book for later", which is plausible. |
| noopinion (144-149) | ✓ | ✓ | ✓ | ✓ | ✓ | Strong, and directly useful to the Observer. |
| feedback (150-155) | ✓ | ✓ | ✓ | ✓ | ~ | d, "Let whoever runs the shop answer", is ambiguous when the person runs the shop. b → voice +0.3 is the only Voice route in this pack. |
| scope (156-161) | ✓ | ✓ | ✓ | ✓ | ~ | a is one of only two Flexible (structure-low) routes in the catalogue. d, "price the extras", → directness +0.7 is commerce, not bluntness. |

Pattern: in seven of ten rounds the c option is a hedge that adds Structure, Basis or both. A careful person reads as "Planned" and "Evidence" because they are careful, not because they plan.

### Balloons (`taste_catalogue.go:164-167`, `taste_games.go:206-243`)

There is one axis (Risk) at weight 3. The BART-style scoring is sound: a pop limit drawn uniformly from 1 to 16, best expected value at eight pumps (`balloonsBest = 8`), and popped balloons left out of the average. The reflection says "about as far as the odds allow", but the odds are never shown. It is the most game-like warm-up, but it never changes: same five balloons, same flat balloon, no tension cue.

### Say it your way (`taste_catalogue.go:168-203`)

| Round | D | B | G | I | E | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| ready (172-177) | ~ | ✓ | ✓ | ✓ (emoji plus words) | ✓ | d changes the facts (says it is not ready), not just the voice. |
| failed (178-183) | ✓ | ~ | ✓ | ~ ("line 44") | ✓ | a, "Nope, redo it.", reads rude, so few will pick it. |
| thanks (184-189) | ✓ | ✗ | ✓ | ✓ | ~ | d, "Good.", is curt to the point of loaded. It is one of only two Reserved (warmth-low) routes in the catalogue. |
| disagree (190-195) | ✓ | ✓ | ✓ | ✓ | ✓ | Good spread. |
| deadline (196-201) | ✓ | ✗ | ✓ | ✓ | ~ | b adds self-blame ("I should have said sooner"). d, "Things are a bit stuck 😬", reads evasive. Both load the round. |
| free line (`rounds-game.tsx:78-81`) | n/a | ✓ | ✓ | ✗ | ✗ | Scoring is English-only and has substring bugs (Finding 11). The placeholder "One line" is an instruction, not an example. The reply is stored without saying so. |

### What matters (`taste_catalogue.go:204-222`)

Twelve cards, pick three: quick, values-first and not defensive. All twelve speak for **High** poles or for caution, and no card speaks for Gut feel, Just handle it, Flexible or Familiar. Single-card axes: Basis (Proof), Taste for new (Learning), Delegation (Control), Directness (Candour, plus People −0.2). Icons are decorative and every card has words. "Craft" uses a heart and "Delight" a sparkle, which is fine.

### Signals per trait

Counted from the catalogue. "Effects" = option-effects that touch the trait. "Other sources" = non-game evidence from `taste_habits.go` and `taste_verdict.go`.

| Trait | Effects (+/−) | Rounds | Games | Other sources | Weak spots |
| --- | --- | --- | --- | --- | --- |
| Risk | 18 (+11/−7) | 10 | Screen, Ship it?, Matters, **Balloons** | habits (commands), verdicts | Healthy. Pick your screen reaches it only through style picks. |
| Pace | 20 (+14/−6) | 11 | Screen, Ship it?, Matters | verdicts | Healthy. |
| Basis | 14 (**+13/−1**) | 10 | Screen, Ship it?, Matters | **none** | Gut feel rests on one option. No second source. |
| Delegation | 15 (+7/−8) | 9 | Screen, Ship it?, Matters | habits (recommendations), verdicts | In Pick your screen it rests on one option (light c). |
| Detail | 23 (+18/−5) | 15 | all four round games | verdicts | Skewed high. |
| Design (look) | 22 (+13/−9) | 9 | Screen, Ship it?, Matters | **none** | Ship it? touches it in one round only (wow). |
| Voice | 22 (+12/−10) | 11 | Screen, Ship it?, Say it | habits (messages) | Ship it? touches it in one option only. |
| Words (brevity) | 15 (+6/−9) | 6 | Screen, Say it | habits (messages) | In Pick your screen it rests on one option (oops d). |
| Taste for new | 12 (+9/−3) | 8 | Screen, Ship it?, Matters | **none** | Ship it? (wow) and Matters (Learning) reach it through one round each. |
| Structure | 23 (**+21/−2**) | 17 | all four round games | **none** | Flexible rests on two options. |
| Warmth | 26 (**+24/−2**) | 18 | all four round games | **none** | Reserved rests on two options (Cool palette, "Good."). |
| Directness | 21 (+14/−7) | 12 | all four round games | **none** | Fine in direction. No second source. |

**No trait rests on one round overall**, but four low poles nearly do (Basis, Structure, Warmth, and Brevity inside Pick your screen). Six traits are never reached by anything but games: Basis, Design, Taste for new, Structure, Warmth and Directness. Only "I am more" can confirm them.

**What the confidence formula does with this** (`taste.go:111-112`): score = Σv·w / (W+1) and confidence = W / (W+3), where W counts option-effects. A trait touched by three picks reaches 0.5 ("trusted", which counts toward `Known`) whatever direction they point. The weak prior lets one 0.7 effect read as a High lean (0.35), and at confidence 0.25 that lean already prints a portrait sentence. Lopsided axes plus effect-counting confidence give confident, mostly-High portraits. The live dev profile is 92% known after one play of each game.

## Judging the collection method

**What works.** People react to real artifacts, not Likert scales: bakery mini-screens, chat replies and dilemmas, which is the right instinct. Balloons is a real behaviour measure, not a self-report. What matters is quick and values-led. The reflection is immediate, first-person, and ends with "Play again". The portrait lets people correct the Observer ("I am more", "In between"), and the journal ties readings to real decisions (Right call / Not me). The blurbs ("No right answer; I only want yours") set a friendly tone.

**Where it feels like a test or a form**

- Duration badges ("60s", "90s") look like a timer, but nothing is timed (`warm-ups.tsx:30-31`).
- The progress bar has ten identical segments, and every round is a grid of four cards in a fixed order. Option a is always first. With a mouse, the next round's first card appears highlighted under the pointer (screenshot `duel-r2`), which nudges toward a.
- Ship it? rounds have a socially safe answer (hedges). Say it rounds have curt or self-blaming strawmen, so people pick the "nice" one and the reading reflects self-presentation.
- The reflection prints verdict sentences about the person ("You put people first and let it show.") from one or two taps, and up to ten of them at once. That turns play into a personality test result, which is what makes people defensive.
- Numbers in Balloons' stats ("Average pumps before collecting") read as a score.

**Boring by the third play.** It is the same ten rounds in the same order with the same pictures. A replay **overwrites** the last play (`ClearGame`), so nothing new is learned and nothing shows progress. The reflection repeats the same 24 template sentences as the portrait. Balloons is identical every time. There is no surprise, no comparison with last time, and no sense that the Observer is getting better at guessing you.

---

## Improvement plan

Ranked cheapest first: delete, use the platform, reuse, correct a value, then add.

### Delete

1. **Personality effects on taste picks** (Finding 6). Remove these and keep the tags:
   - `calm a` detail −0.3; `calm c` look +0.1; `calm d` risk +0.3
   - `palette a/b` warmth
   - `type c` detail and basis; `type d` warmth and voice
   - `dash d` warmth
   - `nav d` detail
   - `loading d` risk
   - `light c` autonomy and structure; `light d` warmth
   - Ship it? effects at 0.1: `typo d` pace, `package c` risk, `wow d` risk and look
2. **Structure bonuses on hedges**: `typo c`, `package c`, `wow c`, `numbers c`, `launch c` (keep its basis), `noopinion c`. Hedging is not planning.
3. **The "Rounded" option**. Replace it as in Finding 13 rather than fixing the fallback chain.
4. **The two-colour heatmap legend** (Finding 2).
5. **The radar at narrow widths** (Finding 15).

### Use the platform

6. Move `aria-hidden` to the incoming chat bubble only (Finding 1).
7. Use `aria-pressed` on "I am more" (Finding 3).
8. Use a native `<input type="range">` for any slider in the new games, so keyboard and assistive tech come for free.

### Reuse what the project has

9. Reuse the journal's `aria-pressed` toggle pattern (`observer-shared.tsx:86-91`) for the self buttons. Reuse the same Right / Not me pattern for "Is that you?" taps on the reflection (item 15).
10. Use `--chart-1` with a diverging, position-coded bar for the heatmap.
11. Use `spring()` / `springCss()` (`lib/motion.ts:35-49`) and the `spring-*` utilities for the animation warm-up. Honour `data-motion="paused"` (the existing Pause animations switch, `lib/motion.ts`) as well as the media query.

### Correct the value

12. **Scoring** (Finding 5):
    - Weight `1/len(effects)` per effect, so each round counts once.
    - Confidence = W/(W+3) × agreement.
    - `noticed()` needs two agreeing rounds before a sentence.
    - `Known` should need a source other than games before an axis counts as trusted.
13. **Said** as a string enum; **favourites** keyed by round; **`casualness()`** with whole-word matching and real emoji detection (Findings 3, 12, 11).
14. **Preview colours**: `#C2410C`, `#A34F22`, `#4F5C33`, `#B42318`, and `opacity-75` (Finding 14). Hold accent and radius constant inside the type and hello rounds. Keep the error UI (Finding 4), the pick-replaces-oldest behaviour (Finding 9) and the Balloons focus fix (Finding 8).

### Add

15. **Reflection as guesses the person can answer.** At most three lines. Each line cites the picks, ends with a question, and has two taps:

    > "You went for Buy now and A price and a button. I'd guess you like getting to the point. **That's me** · **Not really**"

    "That's me" adds a self signal at weight 3, not 10, so play still counts. "Not really" flips it at the same weight. This turns the reflection into a short conversation and gives the Observer real confirmation.

16. **Round pools and shuffled order.** Each game draws six of twelve or more rounds per play, and option order is shuffled on the client. Keys stay per round, so a replay **adds** rounds it has not asked yet, instead of overwriting. The badge copy changes from seconds to "About a minute" / "Half a minute".

17. **Rebalanced and new content** (all copy number-free):

    - **What matters**, four new cards for the empty poles:

      | Card | Hint | Effect |
      | --- | --- | --- |
      | Instinct | Go with what feels right. | basis −0.7 |
      | Trust | Let the team run with it. | autonomy +0.6 |
      | Room to change | Plans bend when they should. | structure −0.6 |
      | Proven | What already works, done well. | novelty −0.6 |

    - **Ship it?**, new round "A supplier's quote looks fine on paper, but something feels off.":

      | Option | Effects |
      | --- | --- |
      | Walk away, the feeling is enough | basis −0.7 |
      | Check their references first | basis +0.5 |
      | Sign it, the paper is what counts | basis +0.3, risk +0.3 |
      | Ask someone who has worked with them | basis −0.3, warmth +0.3 |

    - **Ship it?**, new round "Halfway through the week, a better idea turns up.":

      | Option | Effects |
      | --- | --- |
      | Switch to it now | structure −0.7, novelty +0.3 |
      | Note it for the next round | structure +0.6 |
      | Try it in one small corner first | structure −0.2, risk −0.2 |
      | Ask the team what they think | autonomy −0.2, warmth +0.3 |

    - **Ship it? `numbers d`**: change to basis −0.3, warmth +0.2.
    - **Ship it? `scope d`**: change to structure +0.4, directness +0.3.
    - **Say it `thanks d`**: "Looks right. Merged." (warmth −0.4, brevity −0.6). Reserved but not curt.
    - **Say it `deadline b`**: "Sorry, we need one more day. Here's what's left." **`deadline d`**: "Running a little behind 😬 nearly there!"
    - **Pick your screen `oops a`**: "Payment didn't go through. Try again." **`oops c`**: "Your bank declined the card. Try another card." Keep the effects; drop the error code.
    - **Pick your screen `hello d`**: "Get my bread" (voice −0.2, warmth +0.2), same accent as the other cards.
    - **Pick your screen `calm d`**: an experimental page that is not a programming joke, e.g. a huge single word "RISE" over a split grid.

18. **New warm-up: "Feel it move"** (animation taste). Kind `motion`, about a minute, six rounds drawn from the pool below.

    **Rendering.** Add a `MotionPreview` beside `MiniScreen`, picked when `style.layout === "motion"`. Each preview is a small bakery element whose state flips through a `data-state` attribute. Transitions use only `transform` and `opacity`, with the tokens' springs: `spring-spatial-fast/default/slow` for travel and scale, and `spring-effects-*` for fades. Multi-step sequences (the basket fly) use WAAPI with `springCss(name)`.

    **Playback.**
    - When a round appears, each card plays once in turn, A then B then C then D. The whole sequence is shorter than five seconds, so no pause control is needed (2.2.2).
    - Each card has a sibling **Replay** button (not nested in the pick button), named "Replay *option title*".
    - The pick button's visible title describes the motion in words ("Slides down, settles softly"), so the option can be chosen without watching.

    **Reduced motion, or Pause animations on.**
    - Nothing autoplays. Each card shows its end frame and a **Play** button. Pressed, it plays the authored motion once, because the person asked to see it. The swap from spatial to effects springs would otherwise erase the difference being asked about. Under reduce, call `springCss(name)` without the reduced flag only for this user-started playback.
    - A line at the top says "These only move when you press Play."
    - The device setting is never recorded as taste or sent anywhere.

    **New axes** (added to `Axes`, so the radar, heatmap, rows and prompt pick them up):
    - `motion`: label "Motion", Low "Still", High "Lively". How much should move.
    - `tempo`: label "Tempo", Low "Unhurried", High "Snappy". How fast it should feel.

    Bounce and playfulness go into **favourite tags** ("springy pops", "no bounce", "fades over slides"), because they are style, not a decision lean. The `look` and `novelty` personality axes are not touched.

    **Rounds and options** (title, then preview, then effects):

    | Round | a | b | c | d |
    | --- | --- | --- | --- | --- |
    | A menu opens | "Just appears" (instant) → motion −0.8 | "Fades in" (`spring-effects-fast` opacity) → motion −0.3, tag "fades" | "Slides down, settles softly" (translateY 8px, `spring-spatial-default`) → motion +0.3 | "Pops open with a bounce" (scale from 0.9, `spring-spatial-fast` overshoot) → motion +0.7, tag "springy pops" |
    | The same slide at three speeds | "Snappy" (`spatial-fast`) → tempo +0.7 | "Even" (`spatial-default`) → tempo 0 | "Unhurried" (`spatial-slow`) → tempo −0.7 | "Don't move it" → motion −0.7 |
    | Something lands in the basket | "The number changes" → motion −0.6 | "The number rolls over" (translateY swap) → motion +0.2 | "The loaf flies to the basket" (WAAPI path) → motion +0.6 | "The basket gives a little wiggle" (rotate ±4°) → motion +0.5, tag "playful details" |
    | Switching tabs | "Cuts straight over" → motion −0.6, tempo +0.3 | "Cross-fades" → motion −0.2, tag "fades over slides" | "Underline glides across" → motion +0.3 | "Whole page slides sideways" → motion +0.6 |
    | Payment went through | "A tick appears" → motion −0.5 | "A tick draws itself" (`clip-path`/scale) → motion +0.2 | "A tick with a little burst" → motion +0.7, tag "celebrations" | "Just says 'Paid, thank you'" (no motion) → motion −0.7 |
    | While it loads (moved from Pick your screen, now really moving) | "A calm bar" → motion −0.3 | "A shimmering outline of the page" → motion +0.1 | "Bouncing dots" → motion +0.6, tag "playful loading" | "Nothing, it just appears" → motion −0.6, tempo +0.3 |
    | Tune it (bonus round) | One live preview and a native range slider from Still to Lively. Dragging changes the spring (effects → spatial-slow → default → fast) and the travel distance. The settled position is the answer: motion = slider value, tempo from the chosen spring. Keyboard uses the arrow keys. |  |  |  |

    **How the reading reaches the Observer.**
    - The two axes appear in `traitsForPrompt` ("motion: leans lively", "tempo: leans snappy"), and the tags join `favourites`.
    - When the Observer answers a chat question about an interface ("Should the dropdown animate?") or judges a built part, it leans toward the person's motion and tempo.
    - It must still honour the end user's reduced-motion setting in anything it builds. The prompt should say so beside the reading, so a "Lively" person never yields motion that ignores `prefers-reduced-motion`.
    - New sentences: motion Low "You like interfaces that stay still and get out of the way." / High "You like interfaces that move and feel alive." Tempo Low "You like motion that takes its time." / High "You like motion that is quick and crisp."

19. **More fun**
    - **"Guess me"**: before each round's reveal, the Observer quietly makes its own pick. After the person picks, the card flips to show "I guessed this one" or "You surprised me". The hit rate across a play is a far better "known" than the confidence formula, and it makes the Observer a playful opponent.
    - **"Who wrote it?"**: show two replies to a new message, one in the person's saved voice (from `Voice`) and one the Observer wrote as them. The person spots their own. If they can't tell, the Observer has their voice.
    - **"Neither" link** under every round: skips with no signal. Being able to refuse a forced choice lowers defensiveness.
    - **"Last time"** line on replay: "Last time you picked Quiet; today Lively. I'll weigh the newer one." This shows learning and change over time.
    - **Balloons**: a slight wobble that grows with pumps (spatial spring, rotate only, removed under reduce), a visible "Banked" pot, and a best-of-day line. Same scoring.

## Out of scope, noticed

- The Observer bubble (`observer-bubble.tsx`) floats over the portrait's trait rows at 320 px and hides part of the "Basis" lean text (screenshot `observer-portrait-w320.png`).
