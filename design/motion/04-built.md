# 04 - What was built from the opportunities

Step 4 of the motion pass (skill `animate`). Five opportunities from `03-opportunities.md` and the two corrections P1 and P2 from `02-plans.md` were built, then corrected after an independent review (the "Review corrections" section lists what had been wrong). Everything uses the existing springs (`spring-*` utilities, `spring()` from `lib/motion`) and is interruptible (a CSS transition retargets; motion/react animates from the current value). Reduced motion and Pause are handled per item below; the one-shot moves are not stopped by Pause, only the loops are. No new dependency, no new keyframe, no `will-change`.

Web-platform choices came from `modern-web-guidance` (`motion`, `same-document-transitions`, `animate-element-entry-exit`): View Transitions behind a feature check with the DOM update applied directly where the API is missing, `@starting-style` for insertion, `transition-behavior` not needed (nothing toggles `display`).

## Built

### 1. Pipeline marker and racing line travel to the new step

- **Gate:** occasional (a step finishes every few minutes); purpose: state indication and spatial consistency.
- **Files:** `src/components/overview/track.tsx` (`PipelineTrack`, `Marker`).
- **Ingredients:** the line is a full-width element with `scale: <position> 1` (`origin-left`, `rtl:origin-right`); the marker wrapper is full width and moves with `translate: calc(var(--pos) * 100%)` (negative in RTL). Both `transition-[scale]` / `transition-[translate]` on `spring-spatial-default` (435 ms) with `motion-reduce:transition-none`: under reduced motion the marker and line jump, as before this pass. (The first version used `motion-safe:` and still slid, because the `spring-*` utility sets a duration and the default `transition-property` is `all`; checked in the browser, reduced: no transitions started, marker at its final x on the first frame.) The track is keyed by conversation id so opening another conversation starts in place.
- **Interruptible:** yes, a new position retargets the running transition.
- **Feel-check (can only be judged by eye):** the small overshoot of `spatial-default` on a 25% step (about 3 px); slow the Animations panel to 10% and confirm the marker stays on the end of the line the whole way (stills in the PR show start, mid and end).

### 2. Disclosures animate their content as well as the caret

- **Gate:** occasional; purpose: preventing a jarring change (the caret already turned).
- **Files:** `src/components/all-projects/archived.tsx`, `src/components/shell/project-panel.tsx` (sidebar "Archived"), `src/components/page.tsx` (`RefreshErrorBanner` "Technical details").
- **Ingredients:** the repo's `Collapsible` (`grid-template-rows` 0fr to 1fr plus opacity; `spring-effects-default` in, `spring-effects-fast` out; reduced motion keeps opacity only). A closed panel leaves the DOM. The banner keeps its own button and drives `Collapsible open`, with the gap inside the panel (`pt-2.5` on a child, so the closed state has no stray margin). Each panel gets `-my-1 py-1` on the clip box so the focus outline of the first and last item is not cut (in the browser on the sidebar list: outline room top/bottom +1/0 px with it, -3/-4 px without).
- **Deferred in this family:** `pages/bugbash.tsx` step rows (their scroll-to-next-step measures on the first frame, before an animated panel could open), `overview/next-band.tsx`, `conversation-workspace.tsx`, `overview/actions/plan-card.tsx`: plan P4.

### 3. Theme swap crossfades the whole page

- **Gate:** rare (settings menu); purpose: preventing a jarring change. Before, only elements with `transition-colors` eased, so surfaces and controls changed at different moments; a swap started about 160 colour transitions (measured, `05-performance.md`).
- **Files:** `src/lib/theme.ts` (`changeScheme`), `src/lib/store.ts` (`setThemePref` uses it), `src/index.css` (`::view-transition-*(root)` on `--motion-effects-default` / `-duration`, 231 ms; no colour transitions on the live page while the transition runs).
- **Fallbacks:** applied directly under `prefers-reduced-motion: reduce`, `data-motion="paused"`, an unchanged scheme, and when `document.startViewTransition` is missing. The OS switching its scheme (`watchSystemScheme`) stays instant.
- **Feel-check:** the first frame of the swap takes longer than the rest while the browser captures both states: 50 ms against 25 ms for the old instant swap in the `requestAnimationFrame` measurement (the two instruments disagree on the worst frame; see `05-performance.md`). On a real GPU this should be less, but it was not measured.

### 4. Needs-you rows fade in when a need arrives

- **Gate:** occasional; purpose: preventing a jarring change.
- **Files:** `src/components/needs-you.tsx` (`CollapseOut`: `initial` and `animate` opacity, `spring("effects-default", reduce)`; the parts `<ul>` is now always mounted and `empty:hidden`), `src/components/needs-you.test.tsx` (new, 3 tests).
- **What it does and does not do:** a need or part that appears while the page is open fades in, including a part that arrives while only commands show (the first version missed that: the parts list mounted fresh with its own `AnimatePresence initial={false}`, so the part skipped its fade). A need already there at first render does not fade. A commands-only card still fades in on a page load when the approvals list arrives after the first render, because that is indistinguishable from a need arriving; the CHANGELOG line says "appears" for that reason.
- **Tests:** a part present at first render is visible at once; one added later starts at opacity 0 and reaches 1; a part arriving beside commands does the same. Removing `initial` fails the last two; putting the conditional `ul` back fails the last one (both checked).
- **Not built here:** growing the gap on arrival (`@starting-style` would fire on every page load).

### 5. Comment pins pop in

- **Gate:** occasional (a review session); purpose: feedback that the click landed.
- **Files:** `src/components/signoff/compare-pane.tsx` (`PinMarkers`), `src/components/signoff/pins.ts` (`placedAt`): `transition-[scale,opacity] spring-spatial-fast starting:opacity-0 motion-safe:starting:scale-75`, applied only to the draft `+` and to a pin placed in the last 1.5 s. A pin the viewer shows again later (reopen, other layout, other pair) does not pop; the first version popped on every mount. Never `scale(0)`; reduced motion is a plain fade. Tests in `compare-pane.test.tsx`.

### P1 (correction). Pause animations stops the pulses and the shimmer

`src/index.css`: under `html[data-motion="paused"]`, `.animate-pulse` (except the pulse that stands in for a spinner under reduced motion) and the running trace line's title stop; the shimmer then shows plain text, as it already does under reduced motion. The first shimmer selector (`.shimmer`) matched nothing, because `cone-labs/trace.tsx` applies the shimmer from the line to its title (`data-[status=running]:*:data-[slot=trace-title]:shimmer`); it is now `[data-slot="trace-line"][data-status="running"] > [data-slot="trace-title"]`. The gantt open-span pulse was `motion-safe:animate-pulse`, which the rule did not match, and is now `animate-pulse motion-reduce:animate-none`.

Checked in the browser: the real gantt span goes from `pulse` to `none` under Pause; a fixture built from the exact classes `trace.tsx` puts on a running line and its title goes from `tw-shimmer` to `none` and its text fill from transparent to the text colour. No seeded page has a running trace line, so the real component was not seen running.

## Review corrections

| Was wrong | Now |
| --- | --- |
| Shimmer Pause rule matched no element; its "checked" result used a synthetic `.shimmer` element | Selector matches the real markup, verified on a fixture with the real classes |
| Gantt pulse unreachable by the Pause rule | `animate-pulse motion-reduce:animate-none`, verified under Pause |
| Observer row pulse deleted: deciding became colour only | Pulse restored (`animate-pulse motion-reduce:animate-none`), test added |
| Running conversations lost their only cue | "Running" line under the title, test added |
| Track moved under reduced motion despite the claim | `motion-reduce:transition-none`, verified |
| Collapsible clipped focus outlines | `-my-1 py-1`, measured |
| Needs-you: late part skipped its fade; test only checked the first frame | list always mounted; tests reach opacity 1 and cover the late part |
| Pins popped on every mount | only for a pin placed in the last 1.5 s, tests added |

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
