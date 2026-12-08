# 04 - What was built from the opportunities

Step 4 of the motion pass (skill `animate`). Five opportunities from `03-opportunities.md` and the two corrections P1 and P2 from `02-plans.md` were built. Everything uses the existing springs (`spring-*` utilities, `spring()` from `lib/motion`), is interruptible (a CSS transition retargets; motion/react animates from the current value), and honours reduced motion and the Pause animations toggle. No new dependency, no new keyframe, no `will-change`.

Web-platform choices came from `modern-web-guidance` (`motion`, `same-document-transitions`, `animate-element-entry-exit`): View Transitions behind a feature check with the DOM update applied directly where the API is missing, `@starting-style` for insertion, `transition-behavior` not needed (nothing toggles `display`).

## Built

### 1. Pipeline marker and racing line travel to the new step

- **Gate:** occasional (a step finishes every few minutes); purpose: state indication and spatial consistency.
- **Files:** `src/components/overview/track.tsx` (`PipelineTrack`, `Marker`).
- **Ingredients:** the line is a full-width element with `scale: <position> 1` (`origin-left`, `rtl:origin-right`); the marker wrapper is full width and moves with `translate: calc(var(--pos) * 100%)` (negative in RTL). Both `transition-[scale]` / `transition-[translate]` on `spring-spatial-default` (435 ms; effects-default under reduced motion, by the utility). The track is keyed by conversation id so opening another conversation starts in place.
- **Interruptible:** yes, a new position retargets the running transition.
- **Feel-check (can only be judged by eye):** the small overshoot of `spatial-default` on a 25% step (about 3 px); slow the Animations panel to 10% and confirm the marker stays on the end of the line the whole way (stills in the PR show start, mid and end).

### 2. Disclosures animate their content as well as the caret

- **Gate:** occasional; purpose: preventing a jarring change (the caret already turned).
- **Files:** `src/components/all-projects/archived.tsx`, `src/components/shell/project-panel.tsx` (sidebar "Archived"), `src/components/page.tsx` (`RefreshErrorBanner` "Technical details").
- **Ingredients:** the repo's `Collapsible` (`grid-template-rows` 0fr to 1fr plus opacity; `spring-effects-default` in, `spring-effects-fast` out; reduced motion keeps opacity only). A closed panel leaves the DOM. The banner keeps its own button and drives `Collapsible open`, with the gap inside the panel (`pt-2.5` on a child, so the closed state has no stray margin).
- **Deferred in this family:** `pages/bugbash.tsx` step rows (their scroll-to-next-step measures on the first frame, before an animated panel could open), `overview/next-band.tsx`, `conversation-workspace.tsx`, `overview/actions/plan-card.tsx`: plan P4.

### 3. Theme swap crossfades the whole page

- **Gate:** rare (settings menu); purpose: preventing a jarring change. Before, only elements with `transition-colors` eased, so surfaces and controls changed at different moments; a swap started about 160 colour transitions (measured, `05-performance.md`).
- **Files:** `src/lib/theme.ts` (`changeScheme`), `src/lib/store.ts` (`setThemePref` uses it), `src/index.css` (`::view-transition-*(root)` on `--motion-effects-default` / `-duration`, 231 ms; no colour transitions on the live page while the transition runs).
- **Fallbacks:** applied directly under `prefers-reduced-motion: reduce`, `data-motion="paused"`, an unchanged scheme, and when `document.startViewTransition` is missing. The OS switching its scheme (`watchSystemScheme`) stays instant.
- **Feel-check:** the first frame of the swap takes longer than the rest while the browser captures both states (a 50 ms frame in the measurement); on a real GPU this should be less.

### 4. Needs-you rows fade in when a need arrives

- **Gate:** occasional; purpose: preventing a jarring change.
- **Files:** `src/components/needs-you.tsx` (`CollapseOut`: `initial` and `animate` opacity, `spring("effects-default", reduce)`), `src/components/needs-you.test.tsx` (new, 2 tests).
- **Why the test:** it pins the one thing that is easy to break by accident. A need that is already there at page load must not start hidden; one that appears while the page is open must. Removing `initial` makes the second test fail (checked).
- **Not built here:** growing the gap on arrival (`@starting-style` would fire on every page load).

### 5. Comment pins pop in

- **Gate:** occasional (a review session); purpose: feedback that the click landed.
- **Files:** `src/components/signoff/compare-pane.tsx` (`PinMarkers`): `transition-[scale,opacity] spring-spatial-fast starting:opacity-0 motion-safe:starting:scale-75`. Never `scale(0)`; reduced motion is a plain fade.

### P1 (correction). Pause animations stops the pulses and the shimmer

`src/index.css`: under `html[data-motion="paused"]`, `.animate-pulse` (except the pulse that stands in for a spinner under reduced motion) and `.shimmer` stop, and the shimmer shows plain text as it already does under reduced motion. Checked in the browser: `animate-pulse` goes from `pulse` to `none`, `shimmer` from `tw-shimmer` to `none`, and the reduced-motion spinner stand-in is untouched.

### P2 (correction). Scroll to top honours reduced motion

`src/pages/project/overview.tsx`: `behavior` is `auto` under reduced motion, as the four other scroll calls already do.

## Not built, and why

| Candidate | Why not |
| --- | --- |
| Bug-bash row disclosure, three more toggles (P4) | Per-file focus and scroll handling needed; plan written. |
| Drill slide interruptible (P5) | Needs a prototype; documented tradeoff of plan 001. |
| Board FLIP (P6) | Highest effort, needs a 100-card trace first. |
| Banner fade-in, needs-you grow-in, sliding sidebar indicator, chat message entrance | Rejected in `03-opportunities.md` Part 2. |

DESIGN.md §8 gets one bullet: Pause animations now covers pulses and the shimmer, and the theme swap is a view transition that Pause and reduced motion skip.
