# Factory UI animation plans

Audit of `internal/ui/web` motion at commit `c66bb37f`, against Emil Kowalski's animation rules. Every plan is self-contained, so you can hand any one of them to an agent with no other context. All nine were executed on branch `feat/ui-motion` (based on `origin/staging` `55c4b956`). Staging lacked two changes from PR 102, so they were ported: `reduceMotion` on the command palette, and the dialog backdrop honouring it.

| # | Plan | Severity | Status |
| --- | --- | --- | --- |
| 001 | [Add shared motion tokens; move sheet + panel stage onto them](001-motion-tokens.md) | LOW (foundation) | DONE |
| 002 | [Diagram zoom tracks the fingers; animate only deliberate camera moves](002-diagram-camera-direct-zoom.md) | HIGH | DONE |
| 003 | [Make button press feedback actually animate](003-press-feedback-scale.md) | HIGH | DONE |
| 004 | [Popovers, menus, selects, tooltips: keyframes → interruptible transitions](004-floating-popups-transitions.md) | MEDIUM | DONE |
| 005 | [Sidebar: instant on Cmd/Ctrl+B, eased on click](005-sidebar-instant-on-keyboard.md) | MEDIUM | DONE |
| 006 | [Replace every `transition-all`](006-replace-transition-all.md) | LOW | DONE |
| 007 | [Delete the dialog's unused motion presets](007-dialog-drop-dead-presets.md) | LOW | DONE |
| 008 | [Docked Observer / Ask why drawers → @starting-style transitions](008-docked-drawer-transitions.md) | LOW | DONE |
| 009 | [Jump-to-latest button: fast ease-out exit](009-scroll-button-exit-easing.md) | LOW | DONE |
| 010 | [Needs you: resolved items and the empty tile collapse](010-needs-you-resolve-exit.md) | MEDIUM | DONE |
| 011 | [Board: dropped card settles from where it was released](011-board-drop-settle.md) | MEDIUM | DONE |
| 012 | [Question stepper: direction-aware entrance on pointer steps](012-question-stepper-direction.md) | LOW | DONE |
| 013 | [Native `<details>` open/close animation (progressive)](013-details-disclosure-height.md) | LOW | DONE |
| 014 | [Chequered flag reveal on a live finish](014-finish-flag-reveal.md) | LOW | DONE |
| 015 | [Sign-up step bar fills on completion](015-onboarding-step-fill.md) | LOW | DONE |

## Execution order

1. **001** first. Every other plan uses its `--motion-*` tokens.
2. **003**, then **002**. They have the highest leverage, and each touches its own files.
3. **004**, **005**.
4. **006**, then **007**. Both edit `optics/dialog.tsx` (006 changes line 148 only, 007 changes the presets and popup). Running them in order avoids a conflict.
5. **008**, **009**.
6. Missed-opportunity plans (010–015), from the `find-animation-opportunities` sweep at `ca696fdf`. Run them in order **010 → 011 → 014**, then **012**, **013**, **015** in any order. 010, 011 and 014 each create `src/lib/motion.ts` if it is missing (same content), so whichever runs first creates it and the others skip that step. They touch separate files otherwise. Every one depends on the 001 tokens, which are already in place.

## Dependencies and shared files

```mermaid
flowchart LR
  P001[001 tokens] --> P002[002 camera]
  P001 --> P003[003 press]
  P001 --> P004[004 popups]
  P001 --> P005[005 sidebar]
  P001 --> P006[006 transition-all]
  P001 --> P007[007 dialog presets]
  P001 --> P008[008 docked drawers]
  P001 --> P009[009 scroll button]
  P006 -. same file dialog.tsx .-> P007
```

- `optics/sidebar.tsx`: 005 owns lines 26-107, 145, ~181, 191, 202, 374 and 446. 006 owns line 268. They don't overlap, but merge one before rebasing the other.
- `observer-bubble.tsx` / `explain-bubble.tsx`: 003 changes the floating button line, 008 changes the docked drawer block. They are separate lines.
- Plan 002 also benefits from 005: with Cmd+B instant, the diagram stops re-fitting during a sidebar animation.

## Cleared (checked, no plan needed)

- The command palette (`optics/command.tsx:48`) already opens with no animation (`reduceMotion`), which is correct for a Cmd+K surface.
- Reduced motion has good coverage: there is a global guard for `animate-*` and `data-starting/ending-style` (`src/index.css:191-207`), spinners slow down instead of stopping, and pings hide.
- The auth start lights (`auth-layout.tsx`) play once per session and respect reduced motion. That is a fair use of the delight budget.
- `flow-edge-active` runs 5 iterations and then stops (`index.css:293-301`). The comment documents this as deliberate.
- Sonner and vaul use their library defaults, which already follow the documented exceptions.

## Not planned

- **Board reorder** (`components/board/use-board-dnd.ts`, `withDrop`): sibling cards jump as the drop placeholder moves. FLIP on the column's cards would smooth it. This is higher effort; prototype it before writing a plan. (The drop settle itself is plan 011.)
- These were rejected by the opportunity sweep: the CopyButton icon swap (the toast already confirms), live status cells (data being read), chat message entrances (core surface), a Simple/Detailed sliding pill (decoration), and chart draw-in (data; already off).
