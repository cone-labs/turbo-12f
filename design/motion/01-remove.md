# 01 - What the factory UI does not need to animate

Step 1 of the motion pass (skill `remove-animations`). It only subtracts. Line numbers are at the base commit (`origin/staging`), before the edits.

## Why this pass is small

`plans/001-015` already moved the app onto six springs, killed `transition-all`, made the command palette instant, capped charts (`isAnimationActive={false}` in `charts.tsx`, `team-metrics.tsx`, `client-charts.tsx`) and gave the kerb a pause. A sweep of `internal/ui/web/src` finds no `whileInView`, no hover `scale` on cards, no route transition, no scroll-reveal and no `transition-all`. What is left is a class of loops: **things that never stop moving on a surface that is always on screen.**

## Sweep results (every hunt class)

| Hunt class | Result |
| --- | --- |
| Keyboard-triggered motion | Cleared: `cone-labs/command.tsx` opens with no animation, sidebar is instant on Ctrl/Cmd+B (plan 005), list navigation uses `scrollIntoView({ block: "nearest" })` with no smooth behaviour. |
| High-frequency navigation | One candidate kept: `shell/panel-stage.tsx` slide (see Kept). Sidebar rows had two infinite pulses (removed, R4, R5). |
| Decoration, scroll reveals | None found. |
| Infinite loops | 3 `animate-ping` rings (R1-R3), 1 sidebar `animate-pulse` per running conversation (R4), 1 sidebar `animate-pulse` on the Observer row (R5), `DotWord pulse` in 6 places (R6). |
| Functional data (charts, numbers) | Charts already static. NumberFlow only rolls on a real change of value. One dead animated component found (R7). |
| Over-engineering | No `transition-all`, no spinner on a fast path (skeleton waits 350 ms: `index.css:287-291`). |

## Part 1 - Removed

| # | Location | Was | Verdict | Deciding branch and evidence |
| --- | --- | --- | --- | --- |
| R1 | `components/status.tsx:88` (`RunningMark`) | Infinite `animate-ping` ring behind a mark that already holds a spinning `CircleNotch` | Deleted | Two infinite loops for one meaning ("running"). The spinner stays. The ping was also hidden under reduced motion but not under Pause animations. |
| R2 | `components/overview/track.tsx:85` (`Marker`) | Infinite `animate-ping` ring behind the pipeline marker whose icon is the same spinning `CircleNotch` (`moodLook.working.iconClass`, line 15) | Deleted | Same as R1. This is the headline tile of every conversation. |
| R3 | `components/observer-shared.tsx:85-94` (`ObserverStatusDot`) | Infinite `animate-ping` ring when the Observer is "deciding" | Deleted, dot is now one element | Both call sites (`observer/panel.tsx:74`, `pages/observer.tsx:49`) put the word "Deciding" next to the dot, so the ring repeated the label. |
| R4 | `components/shell/conversation-node.tsx:106` | `animate-pulse` on the status dot of every running conversation in the sidebar. No `motion-reduce` guard at all | Deleted | Always-on-screen core navigation: every page, every day. N running conversations meant N dots pulsing forever, and the pulse ignored reduced motion and Pause. The conversation page itself keeps its spinner. |
| R5 | `components/shell/nav-rows.tsx:35` | `animate-pulse` on the Observer rail dot when deciding | Deleted | Same surface as R4, ungated. Colour (info vs success) and the row's own label stay. |
| R6 | `components/project/standing.tsx:9-12` (`DotWord` prop `pulse`) and its 6 call sites: `board/board-toolbar.tsx:125`, `project/detail.tsx:124`, `views/factory-project.tsx:156`, `pages/project/ci.tsx:150`, `pages/project/deployments.tsx:416`, `project/try-online.tsx:46` | Dot beside a word ("Updating live", "Acting on", "Building", "Running", "Publishing") pulsed forever | Prop and loop deleted; dot stays, word stays | A dot that sits beside the word for its own state does not need to blink to say it. List rows (CI runs, deployments, factory rows) repeated the pulse per row. "Colour is never alone" (DESIGN.md §3) is met by the word. |
| R7 | `components/ui-kit.tsx:181-220` (`StatTile`) | Exported card that rolled its number with `NumberFlow` | Deleted with its `NumberFlow` and `formatDuration` imports | No importer: `grep -rn StatTile src` returns only the definition. An animated component nothing renders. |

Hazards checked: none of R1-R7 had a hidden start state (`opacity-0` / `initial`), a wait (`onAnimationEnd`, `setTimeout`) or a test selector. `grep -rn "animate-ping" src` is empty after the edit; `grep -rn "pulse" src | grep -v animate-pulse` leaves only the warm-up game's own `feel-pulse` class.

## Part 2 - Kept, with the reason

- `shell/panel-stage.tsx` slide between sidebar panels (`animate-in slide-in-from-right-full`, `spring-spatial-default`). Core navigation, so the gate says delete, but it carries drill-down direction (forward / back) and plan 001 documents it; it already collapses to a fade under reduced motion. Kept as a documented decision. Not changed.
- `kanban/pips.tsx:37,60` pulse on the "working" pip and part. Kept: it is the only non-colour cue that tells a working step from a waiting one (the word is `sr-only`), and the tooltip words are not visible at rest.
- `gantt-chart.tsx:207` `motion-safe:animate-pulse` on spans with no end yet. Kept: state indication on the one bar still growing.
- `observer-bubble.tsx:188` pulse on the floating bubble's dot while deciding. Kept: the bubble has no word beside the dot.
- `kerb` / `kerb-danger` stripes (`index.css:518-603`). Kept: the racing motif is a documented decision (DESIGN.md §5.4) and it already pauses on hover, focus, Pause and reduced motion.
- `flow-edge-active` marching ants. Kept: it runs five iterations then stops (`index.css:322-327`).
- NumberFlow in `timeline-tile.tsx`, `pages/bugbash.tsx`, `pages/report.tsx`. Kept: it rolls only when the value really changes.
- Warm-up games (`observer/warm-up/*`, `feel-*`, `coin-bump`): rare, optional, the "delight budget".

Badly built, left for `02-plans.md` (not touched here):

- Pause animations does not stop `animate-pulse` (pips, gantt, observer bubble, `flow-edge-active`, `spinner`-less pulses). `index.css` only hooks Pause for kerb, `feel-*`, `decision-ring` and the skeleton.
- `pages/project/overview.tsx:178` `window.scrollTo({ behavior: "smooth" })` ignores reduced motion; `evidence/plan.tsx:116`, `signoff/section.tsx:75`, `pages/bugbash.tsx:240`, `pages/conversation.tsx:523` check it individually.
- `conversation-node.tsx` had no reduced-motion guard (gone with R4).

## Part 3 - Cleanup and verdict

Orphans removed: the `pulse` prop type on `DotWord`, `StatTile`, `NumberFlow` and `formatDuration` imports in `ui-kit.tsx`, the wrapper `<span class="relative">` around the Observer dot. No keyframes, no `motion.*` element, no dependency became unused (`@number-flow/react` still has four importers, `motion` still has ten).

Verdict: the interface was not over-animated in the usual way (no reveals, no hover lifts). It was over-looped: up to a dozen things pulsing at once on a busy day, mostly in the sidebar and in lists. Now only things that carry a cue nothing else carries keep moving. Needs a real device check: whether "working" still reads at a glance in the sidebar without the pulse; the dot colour and the row label are the only cues left there.
