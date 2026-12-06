# 011 — Settle a dropped board card from where the pointer let go

- **Status**: DONE
- **Commit**: ca696fdf
- **Severity**: MEDIUM (missed opportunity)
- **Category**: Missed opportunities: spatial consistency (gesture)
- **Estimated scope**: 2 files (1 maybe new), ~30 lines

## Problem

Dragging a kanban card shows a tilted ghost that follows the pointer:

```tsx
// internal/ui/web/src/pages/project/board.tsx:280-281 — current
{dnd.drag?.ghost && createPortal(
  <ul className="pointer-events-none fixed top-0 left-0 z-50 rotate-1" style={{ width: dnd.drag.ghost.width, transform: `translate(${dnd.drag.ghost.x - dnd.drag.ghost.offsetX}px, ${dnd.drag.ghost.y - dnd.drag.ghost.offsetY}px)` }}>
```

When the pointer is released, `finish` clears the drag state (`components/board/use-board-dnd.ts:64-87`):

```ts
// use-board-dnd.ts:64-70 — current (start of finish)
const finish = useCallback(
  (commit: boolean) => {
    const cur = dragRef.current
    pending.current = null
    detach.current?.()
    update(null)
    if (!cur) return
```

The ghost disappears and the real card (`<li data-board-card={card.id}>`, `components/kanban/card.tsx:66-67`) is just there in its slot. Nothing shows where the card landed. This happens on drop and also on cancel (Escape returns the card to its original place).

Frequency is occasional, since people move cards a few times a session. The purpose is spatial consistency: the motion bridges the pointer's last position and the card's resting place.

## Target

After a **pointer** drag ends (commit or cancel), the real card animates from the ghost's last screen position (with the ghost's 1° tilt) to its slot:

```
transform: translate(dx, dy) rotate(1deg) → none
200ms, cubic-bezier(0.23, 1, 0.32, 1), z-index held at 10 for the flight
```

- Keyboard drags (`mode === "keyboard"`) do not animate. Keyboard-initiated moves never animate.
- Under `prefers-reduced-motion: reduce`, no animation.
- Skip when `Element.prototype.animate` is unavailable (jsdom).
- Use WAAPI: it is interruptible, off the main thread, and leaves no inline styles behind.

## Repo conventions to follow

- Exemplar of guarded WAAPI in this repo: `components/auth-layout.tsx:21-38` (`typeof Element.prototype.animate !== "function"` and `matchMedia("(prefers-reduced-motion: reduce)")` checks, then `dot.animate(…)`).
- Motion tokens for JS live in `design/tokens/tokens.ts` (`turboTokens.motion.easeOut`, `durationMs.panel`) and are read through `src/lib/motion.ts`.

## Steps

1. If `internal/ui/web/src/lib/motion.ts` does not exist, create it with exactly:
   ```ts
   import { turboTokens } from "../../../../../design/tokens/tokens"

   /** Motion tokens for JS-driven animation (Motion, WAAPI). CSS uses the matching --motion-* variables. */
   export const motionTokens = turboTokens.motion

   /** A token curve as a CSS/WAAPI easing string. */
   export const cssEase = (curve: readonly [number, number, number, number]) => `cubic-bezier(${curve.join(", ")})`
   ```
2. `internal/ui/web/src/components/board/use-board-dnd.ts`:
   - line 1: add `useLayoutEffect` to the React import list.
   - add `import { cssEase, motionTokens } from "@/lib/motion"` after the `@/lib/board` import.
   - after `const pending = useRef<…>(null)` (line ~58), add:
     ```ts
     const settle = useRef<{ id: string; left: number; top: number } | null>(null)
     ```
   - in `finish`, directly after `const cur = dragRef.current` add:
     ```ts
     if (cur?.mode === "pointer" && cur.ghost) settle.current = { id: cur.drop.id, left: cur.ghost.x - cur.ghost.offsetX, top: cur.ghost.y - cur.ghost.offsetY }
     ```
   - after the `finish` `useCallback` (after its closing `[update],\n  )`), add:
     ```ts
     useLayoutEffect(() => {
       const s = settle.current
       if (drag || !s) return
       settle.current = null
       if (typeof Element.prototype.animate !== "function" || window.matchMedia("(prefers-reduced-motion: reduce)").matches) return
       const el = Array.from(boardRef.current?.querySelectorAll<HTMLElement>("[data-board-card]") ?? []).find((c) => c.dataset.boardCard === s.id)
       if (!el) return
       const r = el.getBoundingClientRect()
       const dx = s.left - r.left
       const dy = s.top - r.top
       if (Math.abs(dx) < 1 && Math.abs(dy) < 1) return
       el.animate(
         [
           { transform: `translate(${dx}px, ${dy}px) rotate(1deg)`, zIndex: 10 },
           { transform: "none", zIndex: 10 },
         ],
         { duration: motionTokens.durationMs.panel, easing: cssEase(motionTokens.easeOut) },
       )
     }, [drag, boardRef])
     ```
   `useLayoutEffect` runs after the commit that places the card in its new slot (the page's optimistic `board.setData` in `pages/project/board.tsx:71-72` is batched with `update(null)`), before paint, so there is no one-frame flash in the slot.

## Boundaries

- Do NOT animate sibling cards making room (that would need FLIP across the column; out of scope).
- Do NOT change the ghost, `dropAt`, keyboard drag logic, announcements or `onMove`.
- Do NOT touch `components/kanban/card.tsx` (it is already `relative`, so `zIndex` applies).
- If a step doesn't match the code you find (drift since ca696fdf), STOP and report instead of improvising.

## Verification

- **Mechanical** (from `internal/ui/web`): `bun run typecheck`; `bunx vp test run src/pages/project/board.test.tsx` passes (jsdom has no `animate`, so the guard returns early).
- **Feel check**: `scripts/dev.sh`, sign in as `dev@local.test` / `dev-pass-1234`, open `http://127.0.0.1:5198/p/bakery-blog/board`.
  - Drag a card to another column and let go away from the slot. The card flies from where you released it into its slot, losing its tilt, in about 200ms. No jump, no flash in the slot first.
  - Drag, then press Escape. The card flies back home the same way.
  - Pick a card with Space and move it with arrows, then Space. No animation.
  - DevTools → Animations at 10%: one `transform` animation, 200ms, `cubic-bezier(0.23, 1, 0.32, 1)`, and the card stays above its neighbours during flight.
  - Rendering → `prefers-reduced-motion: reduce`: no flight.
  - On a touch device (drag handle), the flight should also feel attached. Check on a real phone if one is available.
- **Done when**: pointer drops and cancels settle visibly, keyboard moves stay instant, and board tests pass.
