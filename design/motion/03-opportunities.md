# 03 - Where animation would actually help

Step 3 of the motion pass (skill `find-animation-opportunities`). Read-only on source. Values use this app's springs, not hand-typed curves (`bun run design` rejects those): `--motion-<family>-<speed>` easing with `--motion-<family>-<speed>-duration` settle time, from `design/tokens/tokens.css:217-232`:

| Spring | Settle | Use |
| --- | --- | --- |
| `spatial-fast` | 360 ms | pop, press, popover |
| `spatial-default` | 435 ms | panels and moves that use `transform` |
| `effects-fast` | 150 ms | hover and focus colour |
| `effects-default` | 231 ms | content fading, overlays |
| `effects-slow` | 327 ms | large surfaces |

Under reduced motion each `spring-spatial-*` utility already runs as the effects spring of its speed. Under Pause animations the new motions here are one-shot transitions (not loops), so they are allowed to finish; nothing below loops.

Frequency tiers come from the map in `02-plans.md`. Gate answers (frequency, purpose, speed, function) are in each row.

## Part 1 - Opportunities that survived

| # | Location | Today | Purpose | Frequency | Suggested motion |
| --- | --- | --- | --- | --- | --- |
| 1 | `components/overview/track.tsx:109,114` (`PipelineTrack`) | When a run advances a step, the racing line's `width` and the marker's `inset-inline-start` jump to the new `position`. This is the headline of every conversation page. | State indication, spatial consistency | Occasional (a step finishes every few minutes) | Make the line a full-width element scaled on X (`origin-left`, `rtl:origin-right`, `scale: <position> 1`) and the marker a full-width wrapper moved with `translate` (`calc(var(--pos) * 100%)`, negative in RTL). Both `transition-[scale]` / `transition-[translate]` on `spring-spatial-default` (435 ms) with `motion-reduce:transition-none`, so under reduced motion they jump. Composite only. Re-key the track by conversation id so switching conversations does not slide. |
| 2 | `all-projects/archived.tsx:48`, `shell/project-panel.tsx:116`, `page.tsx:188` | Caret turns on `spring-spatial-fast`; the content below teleports | Preventing a jarring change | Occasional | Wrap in the existing `Collapsible`: `grid-template-rows 0fr to 1fr` plus `opacity`, `spring-effects-default` in (231 ms), `spring-effects-fast` out (150 ms). Layout property on the effects spring, as DESIGN.md §8 requires. Plan P3 in `02-plans.md`. The bug-bash step rows have the same seam and are left to plan P4 (their scroll-to-next-step runs before a panel could finish opening). |
| 3 | `lib/store.ts:143-148` (`setThemePref`), `lib/theme.ts:32` | The theme swap changes every colour in one frame; only elements that carry `transition-colors` ease (150 ms), so surfaces and buttons change at different moments | Preventing a jarring change | Rare (settings, auth page) | Wrap the user's own choice in `document.startViewTransition(() => applyScheme(scheme))`, crossfade `::view-transition-old(root)` and `::view-transition-new(root)` on `--motion-effects-default` (231 ms). Skip it (apply directly) when `prefers-reduced-motion: reduce`, when `data-motion="paused"`, when the scheme does not change, and when the API is missing. The OS switching scheme stays instant. |
| 4 | `components/needs-you.tsx:166-190` (`CollapseOut`), `needs-you.tsx:229-285` | "We need you" and each part need leave with a collapse and fade (plan 010), but one that arrives while the person is looking at the page pops in | Preventing a jarring change | Occasional | `initial={{ opacity: 0 }}` and `animate={{ opacity: 1, transition: spring("effects-default", reduce) }}` on the two `motion.*` elements. `AnimatePresence initial={false}` skips the first render of what it already holds, so a need present at first render does not fade; one that appears later does. Caveats found in review: the parts list must stay mounted (otherwise a part arriving beside commands skips its fade), and a commands-only card whose approvals load after the first render also fades, since that looks like an arrival. Opacity only: the page below still shifts at once (see Part 2). |
| 5 | `components/signoff/compare-pane.tsx:146-173` (`PinMarkers`) | A comment pin, and the draft `+` pin under the pointer, appear in the frame of the click | Feedback (the click landed here) | Occasional (a review session) | `transition-[scale,opacity] spring-spatial-fast starting:opacity-0 motion-safe:starting:scale-75`: `scale(0.75)` to 1 with the 360 ms spring's small overshoot, never `scale(0)`. Reduced motion: opacity only. Only for the draft `+` and a pin placed in the last 1.5 s (`placedAt`), because `@starting-style` fires on every mount and a pin shown again later must not pop. The pin keeps `-translate-x-1/2 -translate-y-1/2` (separate `translate` property), so centring is unaffected. |

Items 1 to 5 were chosen to be built in step 4. Alongside them step 4 also executes the two accessibility fixes P1 and P2 from `02-plans.md` (they are corrections, not opportunities).

## Part 2 - Rejected candidates

- **Chat messages arriving** (`conversation/*`, `cone-labs/message*.tsx`). Rejected at the frequency gate: 100+ a day, the core reading surface. `plans/README.md` rejected the same.
- **Tab and route content swaps, skeleton to content fade** (`app-shell.tsx`, every `useLive` page). Rejected: core navigation; at that frequency any duration reads as delay.
- **Sliding active-row indicator in the sidebar** (`index.css:304-317`). Rejected at purpose: decoration at 100+ a day. The bar appears with the row's colour change, which is enough.
- **Copy button icon swap** (`CopyButton`). Rejected at purpose: the toast already confirms (earlier plans reached the same).
- **Live numbers and status cells** (`timeline-tile.tsx`, metric rows). Rejected at function: data the person is reading; NumberFlow already rolls only on a real change.
- **Banner fade-in** (`banners.tsx` `FailedBanner`, `BusyBanner`). Rejected at function: the jarring part is the content below shifting, and a fade does not fix that. A fix would reserve space or use `@starting-style` on `grid-template-rows`, which fires on every page load of a failed conversation.
- **Needs-you grow-in** (rows 0fr to 1fr on arrival). Rejected: CSS `@starting-style` fires on first render too, so every page load would grow the tile. JS gating costs more than it gives. Opacity only (row 4 above).
- **Sticky header shadow on scroll** (scroll-driven animation). Rejected at purpose: the top bar already has a permanent hairline (`border-b`, visible in a screenshot of `/c/<id>/overview`).
- **Chart draw-in, number count-up on mount.** Rejected at function: all charts are `isAnimationActive={false}` on purpose.
- **Board card FLIP on reorder.** Not rejected on principle but too large to build safely tonight; kept as plan P6 (prototype first).

## Part 3 - Verdict

The interface needs very little more motion; it already has springs, press feedback, drawers, details, the finish flag and step-bar fill. The seams left are about teleporting state, not about missing flourish. The highest-leverage one is row 1: the pipeline marker is the hero object of the page, and it is the one thing that moves nowhere when the run moves. Hand any row to an agent as `improve-animations plan <row>`.
