# 05 - Frame cost of what changed

Step 5 of the motion pass (skill `animation-performance`). Scope: every animation this pass changed or added.

## How it was measured

- **Build:** the production web build (`scripts/dev.sh --no-vite --rebuild-ui`, minified React) served by `t12-ui` on the seeded dev stack, opened in omp's headless Chromium (`app: "own"`). The Vite dev build was used only for first checks: its React is several times slower, so its numbers were thrown away.
- **Instruments:** per-frame `requestAnimationFrame` deltas, a Chrome trace (`devtools.timeline`, `cc`) summed per event type (`Layout`, `UpdateLayoutTree`, `Paint`, `PrePaint`, `Commit`, `Layerize`; "main-thread render" below is that sum), `RunTask` above 50 ms as a long task, and a `PerformanceObserver` for `long-animation-frame` (LoAF). CPU throttling 1x and 4x through CDP.
- **Method:** each condition alternated with its baseline inside one cell (so drift hits both), 6 to 8 trials, medians. The baselines: "instant" is the same change with `transition: none` (what the code did before), "idle" is the same window with no change at all.
- **Caveats, stated plainly:** headless Chromium uses a software rasteriser, so GPU compositing is not what a person's browser does. The host was busy with other jobs (load average 25 to 38 for the first runs, 8.5 at the end). The first runs were noisy enough to be useless (an "instant" baseline had a 467 ms frame), so only runs from the calmer period are quoted. Nothing was measured on a phone or a 120 Hz screen: on 120 Hz the budget is 8 ms, so the per-frame costs below matter twice as much. Marker, line and pin transitions were triggered by setting the same style values the app sets (`--pos`, `scale`), because the seeded run cannot advance by itself.

## Inventory (Phase 1)

| Element | Driver | Properties | Plays during |
| --- | --- | --- | --- |
| Pipeline marker | CSS transition | `translate` (composite) | a step finishing |
| Racing line | CSS transition | `scale` (composite) | a step finishing |
| Disclosure panel (archived lists, banner details) | CSS transition (Base UI `Collapsible`) | `grid-template-rows` (layout), `opacity` | a click |
| Theme swap | View Transition | snapshot opacity (composite) | a click in the account menu |
| Needs-you row arrival | `motion/react` (WAAPI) | `opacity` | polled data arriving |
| Comment pin | CSS `@starting-style` transition | `scale`, `opacity` (composite) | a click on a screenshot |
| Pulses and shimmer under Pause | none (stopped) | n/a | n/a |

## Findings (Phase 2 and 3)

**1. Pipeline marker and line: composite-only, no layout.** Cause checked: property tier. Both are `translate` / `scale` on the element, no inherited variable drives a child transform (`--pos` sits on the wrapper that owns the `translate`, and its only child is the marker).

| Production build, 700 ms window, 7 trials | frames | worst frame | frames over 33 ms | main-thread render | `Layout` events | long tasks |
| --- | --- | --- | --- | --- | --- | --- |
| 1x animated | 43 | 16.8 ms | 0 | 75.3 ms | 0 | 0 |
| 1x instant (before) | 43 | 16.8 ms | 0 | 70.9 ms | 0 | 0 |
| 1x idle | 43 | 16.8 ms | 0 | 69.6 ms | 0 | 0 |
| 4x animated | 43 | 16.8 ms | 0 | 110.8 ms | 0 | 0 |
| 4x instant (before) | 43 | 16.8 ms | 0 | 83.6 ms | 0 | 0 |
| 4x idle | 43 | 16.8 ms | 0 | 78.7 ms | 0 | 0 |

The animation adds about 5 ms of main-thread render work over 700 ms at 1x (27 ms at 4x), no layout, no dropped frame. The trace shows both transitions starting, running and ending with no composite-failure reason attached (`Animation` events); that they ran on the compositor is [INFERENCE] from the property choice and the absent failure marker, not something this trace states outright. No `will-change`: no 1 px shift was visible in the stills at the start or the end of the move.

**2. Disclosure panel: a layout-property transition, by design.** Cause: `grid-template-rows` is layout, not composite. It is the component the app already uses in 8 places and the form DESIGN.md §8 prescribes for collapsing rows (effects spring, no overshoot, short settle). Measured on the sidebar "Archived" panel, one open or close (450 ms window, 6 trials):

| | frames | worst frame | over 33 ms | main-thread render | `Layout` events (total) | long tasks |
| --- | --- | --- | --- | --- | --- | --- |
| 1x open or close | 29 | 16.8 ms | 0 | 40.5 ms | 16 (4.9 ms) | 0 |
| 1x idle | 29 | 16.8 ms | 0 | 3.8 ms | 0 | 0 |
| 4x open or close | 29 | 16.8 ms | 0 | 47.0 ms | 16 (5.9 ms) | 0 |
| 4x idle | 29 | 16.8 ms | 0 | 3.0 ms | 0 | 0 |

About 1.4 ms of main-thread render per frame and 0.3 ms per layout: inside a 16.7 ms frame with room to spare, over 8 ms (120 Hz) with less room. The subtree is a short list; the banner's `pre` keeps its width while the height changes, so its text is not re-wrapped per frame ([INFERENCE]; not traced). Kept. A first set of numbers from the loaded host showed 100 to 150 ms frames at 4x: they came from the host and from the dev build's React (167 ms of `react-dom` work in one click), not from layout, and did not repeat on the production build.

**3. Theme swap: one real problem found and fixed, and one cost that stays.** **Headline: the first frame of the shipped swap is slower than before, 50 ms against 25 ms in the `requestAnimationFrame` measurement (medians of 8 alternating swaps).** The lower render total further down does not cancel that: a person sees the first frame, not the sum. Most likely cause of the extra (not isolated): the browser captures the old and new page into snapshots at the start of a view transition. Cause of the fix: the live page starts a colour transition on every element that has `transition-colors` when `.dark` changes. Counted in the browser: 163 transitions (26 background, 25 each for four border sides, 37 `color`) across 1798 elements. Under a view transition they run behind the snapshot where nobody sees them. The fix is one rule in `index.css`: `:root:active-view-transition *, ::before, ::after { transition: none !important }`, so none start (verified 163 to 0).

| Production build, one swap, 8 alternating trials | frames in 700 ms | worst frame (rAF) | colour transitions started | main-thread render | long tasks (RunTask over 50 ms) |
| --- | --- | --- | --- | --- | --- |
| Shipped (view transition, rule applied) | 39 | 50 ms | 0 | 135.6 ms | 0 |
| Before (instant swap, 163 transitions) | 42 | 25.1 ms | 163 | 248.9 ms | 0 |

| LoAF, 8 alternating swaps each | entries | median | worst | worst `blockingDuration` | entries blocking over 50 ms |
| --- | --- | --- | --- | --- | --- |
| Shipped | 19 | 77 ms | 186 ms | 70 ms | 1 |
| Before (instant) | 15 | 127 ms | 621 ms | 544 ms | 11 |

The two instruments disagree on the worst single frame: rAF deltas show the shipped swap with one 50 ms frame against 25 ms (most likely the snapshot capture; not isolated), while LoAF shows the old instant swap with several frames that block for 400 to 550 ms against at most 70 ms. I could not reconcile the two in the time available; neither shows the transition costing more in total, and the render sum is lower (135.6 against 248.9 ms). On the loaded host, before the rule was in the build, a stylesheet injected through `adoptedStyleSheets` (the factory's CSP blocks inline `<style>`) read 305.5 against 425.7 ms of render over 6 trials. Not measured: how the crossfade itself composites on a real GPU. The first frame is the one to watch on hardware.

**4. Needs-you row arrival: opacity through `motion/react`.** Cause checked: motion hands `opacity` to WAAPI, so it can run off the main thread. [NOT MEASURED] in the browser: the seeded data cannot make a need arrive on a page that is already open. Covered by `needs-you.test.tsx` for behaviour (not for timing).

**5. Comment pin pop-in: `scale` and `opacity` only.** [NOT MEASURED] in the browser (no pin was placed on a real screenshot comparison). Property tier checked from code: `transition-[scale,opacity]`, centring on the separate `translate` property, so nothing animates layout.

**6. Removed loops.** Each deleted loop was an infinite animation on a long-lived element: 3 `animate-ping` rings (scale and opacity), the sidebar pulse on every running conversation (replaced by a static "Running" line), and `DotWord pulse` in 6 places (a list of CI runs or deployments carried one per running row). The Observer rail pulse was removed and then restored after review, so it is not part of the saving. All were composite (`opacity`, `scale`); the saving is compositor and style bookkeeping, not frames. Not measured against a "before" build.

## Fixes made

| Cause | Where | Fix |
| --- | --- | --- |
| Invisible work: 163 live colour transitions behind a snapshot | `src/index.css` | `transition: none` while a view transition is active |

Nothing else needed a fix: no layout property outside the disclosure panel, no animated blur, no `transition: all` (`bun run design` rejects it), no per-frame React state (the marker and line take their values from one render and the browser does the rest), no `will-change`.

## After the review

- The track's `motion-safe:` gate did not work (the `spring-*` utility sets a duration and the default `transition-property` is `all`), so the marker still slid under reduced motion. It is `motion-reduce:transition-none` now. In the browser (Vite dev build, `prefers-reduced-motion` emulated): normal, `translate` over 0.435 s with 2 transitions running; reduced, transition-property `none`, 0 transitions, marker at its final x on the first sampled frame. The production-build tables above were taken without reduced motion and are unchanged by this.
- The disclosure panels got `-my-1 py-1` for focus outlines. That adds 8 px of padding and -8 px of margin on the clip box (net layout size unchanged). Not re-traced; the per-frame cost above was measured before it.
- The Pause rule for the trace shimmer and the gantt pulse were fixed in `index.css` and `gantt-chart.tsx`; those stop animations, so they cannot add frame cost.

## Still to check on a device

- The first frame of the theme swap on a real GPU and on a phone.
- Disclosure panels on a phone at 120 Hz.
- Marker overshoot feel at 10% playback speed.
- A real running trace line under Pause (no seeded page has one; a fixture with the component's classes was used).
