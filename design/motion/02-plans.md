# 02 - Motion audit and hand-off plans

Step 2 of the motion pass (skill `improve-animations`). Read-only on source: nothing in this step edited code. Stamped at base commit `09ca1b43` (`origin/staging`), after the removals in `01-remove.md`. Plans P1 to P3 were then executed in step 4 (`04-built.md`); P4 to P6 are left for any agent or a cheaper model.

## Recon

- **Stack:** React 19, Tailwind v4, Base UI, `motion` 14.14 (10 importers), `@number-flow/react`, `tw-animate-css`, `sonner`, `vaul-base`, recharts (all charts `isAnimationActive={false}`).
- **Where motion lives:** `design/tokens/tokens.css:217-232` (six `--motion-*` springs as `linear()` plus settle times), `src/lib/motion.ts` (`spring()` for motion/react, `springCss()` for WAAPI and timers, `motionPauseScript`), `src/index.css:605-658` (`spring-*` utilities), `src/index.css:296-603` (keyframes: kerb, flow-dash, feel-*, coin-bump, decision-ring, scroll-fade), `components/cone-labs/*` (vendored popups, sheet, dialog, collapsible, tabs).
- **Conventions plans must extend, not replace:** name a spring, never a duration or curve (`bun run design` fails on `ease-*`, `duration-<n>`, `cubic-bezier` in components, and on a spatial spring on a layout property). Reduced motion is decided next to each animation (`motion-safe:`/`motion-reduce:`, `@media (prefers-reduced-motion: no-preference)`). The Pause animations toggle sets `html[data-motion="paused"]`.
- **Personality:** a calm control-plane dashboard with one racing motif (kerb, racing line, chequered flag). Fewer, subtler motions.
- **Baseline:** `bun run design` passes on 394 files before any change in this pass.

### Frequency map

| Tier | Surfaces |
| --- | --- |
| 100+/day | sidebar rows and panel stage (`shell/panel-stage.tsx`), tab and route changes, command palette (instant), chat scroller |
| Tens/day | button press, hover colour, `details` and collapsibles, tooltips, board cards, status dots |
| Occasional | dialogs, sheets, drawers (Observer, Ask why, Choices), toasts, Needs you, pipeline track, banners |
| Rare | onboarding steps, finish flag, auth lights, warm-up games |

## Audit table (vetted, ordered by leverage)

Every row was re-read at its file and line.

| # | Sev | Category | Location | Finding | Plan |
| --- | --- | --- | --- | --- | --- |
| 1 | MEDIUM | Accessibility | `src/index.css` (Pause hooks only at 342-354, 381, 537, 595, 848) | **Pause animations does not stop the pulses.** `animate-pulse` on kanban pips (`kanban/pips.tsx:37,60`), gantt open spans (`gantt-chart.tsx:207`), Observer bubble dot (`observer-bubble.tsx:188`) and the `shimmer` on a running trace line (`cone-labs/trace.tsx:106`, `index.css:733-766`) keep running after the user pauses. DESIGN.md §8 says anything moving more than five seconds has a pause (WCAG 2.2.2). | P1 (built) |
| 2 | MEDIUM | Accessibility | `pages/project/overview.tsx:178` | `window.scrollTo({ top: 0, behavior: "smooth" })` ignores reduced motion. Four other call sites check it (`evidence/plan.tsx:116`, `signoff/section.tsx:75`, `pages/bugbash.tsx:240`, `pages/conversation.tsx:523`). | P2 (built) |
| 3 | MEDIUM | Cohesion, missed opportunity | `all-projects/archived.tsx:45,48`, `shell/project-panel.tsx:114,116`, `page.tsx:182,188` | The caret turns on `spring-spatial-fast` but the content is `{open && ...}`: it teleports while its own arrow animates. The app already has `cone-labs/collapsible.tsx` (grid rows plus opacity on the effects springs, reduced motion keeps the opacity) and uses it in 8 other files. | P3 (built) |
| 4 | LOW | Cohesion | `overview/next-band.tsx:167`, `conversation-workspace.tsx:86`, `overview/actions/plan-card.tsx:96`, `pages/bugbash.tsx:92,94` | Same teleport on four more toggles, each with state that needs care: focus into `NeedPanel`, `logRef` autoscroll, `Markdown` mount cost, and on the bug-bash page the scroll to the next step (`bugbash.tsx:240`) is measured on the first frame of the next row's opening panel, so an animated panel would leave it off-centre. | P4 |
| 5 | LOW | Interruptibility | `shell/panel-stage.tsx:29,91,103` | The drill slide is `tw-animate` keyframes. Two drills inside 435 ms (the settle time of `spatial-default`) replace `slide.from` at once: the leaving panel vanishes instead of continuing. Rare; a documented tradeoff of plan 001. | P5 |
| 6 | LOW | Missed opportunity | `board/use-board-dnd.ts` | Sibling cards jump while the drop placeholder moves. Already listed as "not planned, prototype first" in `plans/README.md`. | P6 |
| 7 | LOW | Performance | `index.css:733-766` | `shimmer` moves `background-position` (paint on every frame) forever on a running trace line. Measured in `05-performance.md`; no plan unless the number is bad. | (05) |
| 8 | LOW | Performance | `index.css:385-397` | `decision-ring` animates `stroke-dashoffset` for 24 s in the warm-up game. Rare, optional surface; left. | none |

Cleared with evidence: easing and duration (no hand-picked value outside `.css`, checked by `bun run design`), origin (`cone-labs/popover.tsx:68`, `dropdown-menu.tsx:61`, `select.tsx:111` scale from the trigger; dialogs stay centred), reduced motion for `animate-in/out` and `data-starting/ending-style` (`index.css:196-212`), press feedback (`cone-labs/button.tsx:52,57` 0.97; the 44 px round Observer and Ask why buttons use 0.95 on purpose, `observer-bubble.tsx:239`), spinner reduced motion (`index.css:236-240`).

Missed opportunities are in `03-opportunities.md`.

---

## P1 - Pause animations stops every long loop

- **Status:** DONE in step 4 (see `04-built.md`); the first version of the shimmer selector and the gantt class were wrong and were corrected after review
- **Commit:** 09ca1b43
- **Severity:** MEDIUM
- **Category:** Accessibility
- **Estimated scope:** 1 file, about 25 lines of CSS

### Problem

`index.css` hooks the Pause setting only for the kerb, `feel-*`, `decision-ring` and the skeleton. These keep moving after a user pauses:

```tsx
// src/components/kanban/pips.tsx:37 - current
state === "run" && "animate-pulse motion-reduce:animate-none"
// src/components/gantt-chart.tsx:207 - current
i.endMs === null && "motion-safe:animate-pulse",
// src/components/observer-bubble.tsx:188 - current
status === "deciding" && "animate-pulse motion-reduce:animate-none",
```

and the shimmer: `@utility shimmer` (`src/index.css:733`) runs `animation: tw-shimmer var(--shimmer-duration, 2s) linear infinite`, but no element has a bare `shimmer` class. `cone-labs/trace.tsx:71` applies it from the running line to its title (`data-[status=running]:*:data-[slot=trace-title]:shimmer`), so the Pause rule has to select that title. The gantt class `motion-safe:animate-pulse` is not matched by `.animate-pulse` either.

### Target

One block in `src/index.css`, next to the existing Pause hooks, mirroring what reduced motion already does for the shimmer:

```css
/* Pause animations also stops the pulses and the text shimmer. A spinner that reduced motion swaps for a
   pulse is a loading cue, not decoration, so it keeps its pulse. */
:root[data-motion="paused"] .animate-pulse:not([class*="motion-reduce:animate-pulse"]) {
  animation: none;
}
:root[data-motion="paused"] [data-slot="trace-line"][data-status="running"] > [data-slot="trace-title"] {
  animation: none;
  background-image: none;
  -webkit-text-fill-color: currentColor;
}
```

and in `src/components/gantt-chart.tsx:207`, `i.endMs === null && "animate-pulse motion-reduce:animate-none"` (the kanban pips pattern).

### Repo conventions to follow

Exemplar: `src/index.css:848-850`, `:root[data-motion="paused"] .flow-loading [data-slot="skeleton"] { animation: none; }`.

### Steps

1. Add the block above directly after the `.flow-loading` Pause rule at the end of `src/index.css`.
2. Add a test in `src/lib/motion.test.ts` only if it can assert the CSS text; otherwise verify in the browser (below).

### Boundaries

- Do NOT edit components other than the one gantt class above.
- Do NOT touch `animate-spin` (a loading cue that ends within seconds).
- Do NOT add a new dependency.

### Verification

- **Mechanical:** from `internal/ui/web`, `bun run typecheck && bun run design`.
- **Feel check:** open the board with a running card, press Pause animations in the top bar, confirm the "working" pip stops pulsing and shows its filled colour; press again and the pulse returns. Repeat with a running trace line (conversation page) and the shimmer.
- **Done when:** `getComputedStyle(pip).animationName === "none"` with `data-motion="paused"` on `html`, and `"pulse"` without it; the same for a gantt open span and for the title of a `[data-slot="trace-line"][data-status="running"]` line (`tw-shimmer` without Pause).

---

## P2 - Scroll to top respects reduced motion

- **Status:** DONE in step 4
- **Severity:** MEDIUM
- **Category:** Accessibility
- **Estimated scope:** 1 file, 1 line

### Problem

```tsx
// src/pages/project/overview.tsx:178 - current
window.scrollTo({ top: 0, behavior: "smooth" })
```

### Target

The same check the other four call sites use (`src/pages/bugbash.tsx:240`):

```tsx
window.scrollTo({ top: 0, behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth" })
```

### Steps

1. Replace line 178 of `src/pages/project/overview.tsx` with the line above.

### Boundaries

Do NOT change the other four scroll calls (they already check) or the scroll target.

### Verification

- **Mechanical:** `bun run typecheck && bun run design`.
- **Feel check:** in DevTools Rendering set "Emulate prefers-reduced-motion: reduce", press "Work on this issue" on a GitHub issue: the page jumps to the top instead of gliding.

---

## P3 - Disclosures animate their content as well as their caret

- **Status:** DONE in step 4
- **Severity:** MEDIUM
- **Category:** Cohesion
- **Estimated scope:** 3 files, about 10 lines each

### Problem

Each of these turns a caret on `transition-transform spring-spatial-fast` and then mounts the content with `{open && ...}`:

```tsx
// src/components/all-projects/archived.tsx:45,48 - current
<CaretRight className={cn("... transition-transform spring-spatial-fast", open && "rotate-90")} aria-hidden />
...
{open && (<ul className="mt-1 divide-y">...</ul>)}
```

Same shape at `src/components/shell/project-panel.tsx:114,116` and `src/components/page.tsx:182,188`. The fourth caret site, `src/pages/bugbash.tsx:92,94`, is in P4: it needs its scroll handled first.

### Target

Wrap the toggled block in the repo's `Collapsible` (`src/components/cone-labs/collapsible.tsx`): trigger = the existing button, panel = the existing block. The panel animates `grid-template-rows` and `opacity` on `spring-effects-default` in and `spring-effects-fast` out, and under reduced motion only the opacity (`motion-reduce:transition-opacity`). Keep each button's own `aria-expanded` semantics: `CollapsibleTrigger` sets `aria-expanded` and `aria-controls` itself.

```tsx
<Collapsible open={open} onOpenChange={setOpen}>
  <CollapsibleTrigger className="...same classes as the old button...">
    ...label...
    <CaretRight className={cn("... transition-transform spring-spatial-fast", open && "rotate-90")} aria-hidden />
  </CollapsibleTrigger>
  <CollapsibleContent>...old block...</CollapsibleContent>
</Collapsible>
```

### Repo conventions to follow

Exemplar: `src/components/qa-history.tsx:95-115` (trigger with a turning caret, `CollapsibleContent` below).

### Steps

1. One file at a time, replace the `button` + `{open && ...}` pair with the shape above, keeping `open` state where it already lives.
2. Remove `aria-expanded` and `onClick` from the old buttons (the trigger owns them).
3. Run the touched components' tests.

### Boundaries

- Do NOT change what is shown, the copy, or the state that decides `open`.
- Do NOT use `forceMount`; a closed panel must leave the tree.
- Do NOT add a new keyframe or a duration.

### Verification

- **Mechanical:** `bun run typecheck && bun run design`, then `bunx vp test run` on the tests of each touched file.
- **Feel check:** toggle each disclosure quickly three times: the panel retargets from where it is, no restart from zero. Slow the animations panel to 10%: height and opacity move together. With reduced motion emulated: opacity only, no height change.
- **Done when:** the closed panel is not in the DOM and `getByRole("button", { expanded })` still finds the trigger.

---

## P4 - Four more toggles that teleport

- **Status:** TODO
- **Severity:** LOW
- **Category:** Cohesion
- **Estimated scope:** 4 files

### Problem

`src/components/overview/next-band.tsx:167` (`{open && <div id={panelId} className="basis-full pt-1 md:ps-12"><NeedPanel .../></div>}`), `src/components/conversation-workspace.tsx:86` (`{open && <div ref={logRef} ...>`), `src/components/overview/actions/plan-card.tsx:96` (`{showFull && <div ...><Markdown>...`) and `src/pages/bugbash.tsx:92,94` (a `CaretDown` that turns while `{open && <div id={panelId} ...>}` appears). Each reveals a block with no bridge.

### Target

Same `Collapsible` pattern as P3. Extra care per file:

- `next-band.tsx`: `NeedAction` receives `panel` (`open`, `toggle`, `id`) and renders its own button. Keep that button; make `Collapsible` controlled by `panel.open` with `onOpenChange={() => panel.toggle()}` and render the panel with `CollapsibleContent`. Focus must stay on the toggle (do not move it).
- `conversation-workspace.tsx`: the log autoscrolls via `logRef`. Attach `logRef` to the inner scroller inside `CollapsibleContent`, not to the panel, and keep the effect keyed on `open` and `lines.length`.
- `plan-card.tsx`: `Markdown` mounts only when open today; keep that by leaving the Markdown inside the panel (not `forceMount`).
- `bugbash.tsx`: after a step is marked, the next step opens and `requestAnimationFrame(() => ...scrollIntoView({ block: "center", ... }))` (line 240) runs on the first frame, when the animated panel is still closed. Scroll after the panel has opened: wait for `transitionend` on the panel (or `springCss("effects-default").duration` ms), then centre the row; with reduced motion call it at once.

### Steps

1. Do each file separately, run its tests after each.

### Boundaries

Do NOT change the `NeedPanel` contents, the log lines, or the plan text. Do NOT add a dependency.

### Verification

- **Mechanical:** `bun run typecheck && bun run design && bunx vp test run src/components/overview src/components/conversation-workspace`.
- **Feel check:** with a live log, open details: the log scrolls to the newest line after the panel has opened; close and open again quickly: no jump.
- **Done when:** the three toggles open and close with the same motion as `qa-history`.

---

## P5 - Drill slide continues when interrupted

- **Status:** TODO (prototype first)
- **Severity:** LOW
- **Category:** Interruptibility
- **Estimated scope:** 1 file, `shell/panel-stage.tsx`

### Problem

```tsx
// src/components/shell/panel-stage.tsx:29,91,103 - current
const motion = "spring-spatial-default [animation-fill-mode:both] motion-reduce:animate-none"
... "animate-in slide-in-from-right-full z-10" ... "animate-out slide-out-to-left-1/4 fade-out-0 z-0"
```

`tw-animate` classes are keyframes. A second navigation inside 435 ms (`springCss("spatial-default").duration`) calls `setSlide` with the panel just seen as `from`; the old leaving copy is dropped.

### Target

Prototype: drive the two layers with `translate` transitions (not keyframes) toggled by a `data-phase` attribute, `transition-[translate,opacity] spring-spatial-default`, so a second drill retargets from the current translate. Accept the plan only if it is smaller than the current file and passes `src/components/app-shell.test.tsx`. If the prototype needs more than about 30 lines, keep the keyframes and close this plan as "not worth it".

### Boundaries

Do NOT change focus landing (`landingTarget`, `focusInStage`) or the `Direction` contract. Do NOT change the springs.

### Verification

- **Mechanical:** `bun run typecheck && bun run design && bunx vp test run src/components/app-shell.test.tsx`.
- **Feel check:** click two drill rows within 300 ms; slow the Animations panel to 10%: the panel continues from where it was.
- **Done when:** no frame shows a panel vanishing mid-slide.

---

## P6 - Board cards glide when their column changes

- **Status:** TODO (prototype first, highest effort)
- **Severity:** LOW
- **Category:** Missed opportunity
- **Estimated scope:** `components/board/*`

### Problem

When a card moves between columns (live updates, or a drop) siblings jump. `plans/README.md` lists this as "not planned, higher effort".

### Target

Prototype with the View Transitions API on the state update that moves a card: `document.startViewTransition(() => flushSync(() => setBoard(next)))` with `view-transition-name: card-<id>` on cards, and `::view-transition-group(*)` using `--motion-spatial-default` and `--motion-spatial-default-duration`. Gate on `startViewTransition` support, reduced motion and `data-motion="paused"`. Measure a board of 100 cards in a performance trace before accepting; reject if a single frame exceeds 50 ms.

### Boundaries

Do NOT add a library. Do NOT change drag handling (`use-board-dnd.ts`).

### Verification

Performance trace on 100 cards (`long-animation-frame` entries under 50 ms), reduced motion emulated: no gliding.

---

## Execution order

1. P1, P2, P3 (done in this pass).
2. P4 after P3 (reuses the pattern).
3. P5, P6 only after a prototype proves them small and cheap.

No plan depends on another except P4 on P3.
