# 5. Animation performance (Observer page and warm-ups only)

Scope: the motion that exists on this surface now (see `1-remove.md`), and what proposals P1 to P6 in `4-proposals.md` would add. No source was changed, so "the animations we changed" means the proposals; they are checked on paper only.

## How it was checked
- Code: read every transition and keyframe in scope.
- Running page: `/observer` at http://127.0.0.1:5198 in omp's headless WebKit browser, using `document.getAnimations()` and `getComputedStyle`. I opened "Pick your screen" and walked its rounds (stopped before the last round, closed with Escape), opened Balloons, pumped until a pop (did not press Next balloon), closed with Escape. No game finished; nothing written.
- **Not measured:** frame time, dropped frames, long tasks, GPU memory, any real phone or 120Hz screen. Headless WebKit gave no Performance panel, and a fast desktop hides jank. Everything marked "code" below is a reading, not a recording. A recording on a mid-range phone is still needed.

## What animates now (Phase 1)
| Element | Driver | Properties (measured where "page") | Plays during |
|---|---|---|---|
| Round swap fade (`rounds-game.tsx:62,72`, `warm-up-dialog.tsx:16`) | CSS transition via `starting:` | opacity, 231ms (page) | a tap |
| Progress segment (`rounds-game.tsx:58`) | CSS transition | background-color, 231ms (page) | a tap |
| Choice and pick cards (`rounds-game.tsx:21`, `pick-game.tsx:64`) | CSS transition (`transition-colors`) | colour list incl. fill, stroke, gradient vars, 150ms (page) | hover, press |
| Balloon (`balloons-game.tsx:76`) | CSS transition | transform and opacity, 435ms (page) | each pump, the pop |
| Carets (`portrait.tsx:52`, `observer-shared.tsx:143`) | CSS transition | transform, translate, scale, rotate (page) | disclosure |
| Status ping (`observer-shared.tsx:102`) | CSS keyframes (stock `ping`) | transform and opacity (page stylesheet) | while an entry is deciding; none on the page now |

Spring token durations on this page (page): spatial fast 360ms, default 435ms, slow 599ms; effects fast 150ms, default 231ms, slow 327ms. All are `linear(...)` curves. This matters: spatial fast alone is above the usual 300ms UI budget, so anything on a spatial token feels longer than its name says.

## Findings, ordered by cost

**1. Balloon pop animates the wrong property** `balloons-game.tsx:76-77`
Cause: wrong property for the transition list (not a frame cost). `scale-150` sets the CSS `scale` property; the transition lists `transform, opacity`.
Measured (page, after a pop): computed `scale` was 1.5 at once while `transform` animated from about 0.64 toward `none`; `getAnimations` listed only `opacity` and `transform`. So the balloon jumps in size on the first frame, then eases, then fades. This confirms finding F1 in `2-improve-plan.md`. It is a visual jump, not jank.
Before: `transition-[transform,opacity]` with `scale-150`. After: Plan 001 (single `transform: scale()` source). Verified: on the page (WebKit).

**2. Balloon pump uses a long spatial token for a tap that repeats** `balloons-game.tsx:76`
Cause: duration, not property. Pump growth is one transform step per tap on a 435ms spring; fast tapping retargets (page: one `transform` transition after a pump), so no frames are dropped, but growth lags the tap.
Fix to consider: `spring-spatial-fast` (360ms) for the pump. Verified: from page values; feel needs a human.

**3. The remaining existing motion is composite or cheap** (code and page)
- Fades: opacity only. Carets: transform. Balloon: transform and opacity. Ping: transform and opacity.
- Colour transitions on cards and progress (paint, no layout) are small: four cards at most, plus a four-pixel bar.
- `will-change`: zero elements on the page use it (page count 0). None needed; do not add any.
- No `transition: all`; no layout properties; no React state per frame (the balloon sets state per tap, not per frame); no CSS variable animated; no blur.

**4. Proposals, by risk (paper only)**
- P1 (loading previews): `translateX` and `opacity` animations, three runs, small and clipped by `overflow-hidden`. Composite only; no layout. Risk: low. One caution: the bar sweep and skeleton pulse sit inside a dialog that is itself animating in; both end quickly.
- P2 (tap beat): opacity on up to three cards that contain a rendered mini screen. Opacity on a subtree makes the browser composite it as one layer; four small layers during a 150ms beat. Risk: low. It also reads `getComputedStyle` once per tap (not per frame); not a cost. Verified: duration reads as 0.15s on the page.
- P3 (reflection stagger): opacity on up to six small list items, delayed by at most 180ms (150ms token times 0.4 times 3 capped). Risk: none.
- P4 (coin bump): transform on one small inline-block, remounted by `key` per balloon. Spatial fast is 360ms (page), a little above the budget; fires once per balloon. Risk: low; check text edges do not blur while scaled.
- P5 (glyph lift): `transition-transform` on a small SVG. Verified on the page that this utility resolves to `transform, translate, scale, rotate` here, so `scale-110` animates (this closes an open point in `4-proposals.md`). Risk: none. Spatial fast is 360ms; consider the effects token if toggling twelve cards quickly feels slow.
- P6 (Feel it): sixteen small animated elements per round, all transform and opacity, three runs each, then still. Longest cycle: spatial slow 599ms divided by 0.4 is about 1.5s, so 4.5s total per card, and previews end still. Risks, both **not verified**: (a) keyframes that read `var(--feel-from)` for `transform` may not run on the compositor in every browser; if a recording shows main-thread work, replace the variable with one explicit keyframe per move (the 10 classes become 10 small `@keyframes`), which is cleaner for this check anyway; (b) `calc(var(--feel-dur) / 0.4)` relies on the token being a time (page shows "435ms" style values, so it is).
No proposal adds `will-change`, blur, shadow animation, layout properties or per-frame state.

## Out of scope, noticed
The page also runs `kerb-run` (1100ms, on the sidebar/entries edge), `skeleton-wait` and `pulse` skeleton animations and the sidebar `scroll-fade` animations at the moment I looked (page). These belong to other parts of the app and were not analysed.

## What still needs a person
Record the dialog on a mid-range phone (DevTools remote debugging) while: tapping through a rounds game, pumping and popping a balloon, and (after P6 is built) opening "Feel it" with four previews playing. Read the Performance panel for dropped frames and any main-thread work during the previews. Also check the Animations panel at slow speed for the balloon pop after Plan 001.
