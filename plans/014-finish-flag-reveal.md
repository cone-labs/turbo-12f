# 014 — Wave the chequered flag once when a conversation finishes while you watch

- **Status**: DONE
- **Commit**: ca696fdf
- **Severity**: LOW (missed opportunity, delight)
- **Category**: Missed opportunities: rare, high-emotion moment
- **Estimated scope**: 4 files (1 new), ~40 lines

## Problem

Delivery is the moment the whole product builds toward. The design marks it with the chequered texture (`DESIGN.md` §5: "The chequered tile is the goal: merged"), but the texture is simply present whenever the data says finished. When a conversation crosses the line while someone is watching (a live update on the Overview, or right after they release on the sign-off page), nothing happens:

```tsx
// internal/ui/web/src/components/overview/track.tsx:92-97 — current
export function PipelineTrack({ reading, lanes, detailed, title, actions, status }: { reading: Reading; lanes: Lane[]; detailed: boolean; title: string; actions?: ReactNode; status?: ReactNode }) {
  const { sectors, here, position, finished, mood } = reading
  const driven = `${position * 100}%`
  return (
    <section aria-labelledby="track-title" className="bg-card relative overflow-hidden rounded-xl border p-4 shadow-xs md:p-5">
      {finished && <span aria-hidden className="chequered pointer-events-none absolute inset-y-0 right-0 w-40 [mask-image:linear-gradient(to_left,black,transparent)]" />}
```

```tsx
// internal/ui/web/src/components/signoff/verdict-card.tsx:64-71 — current
export function VerdictCard({ verdict, d, id, pending, run, children }: { … }) {
  …
  return (
    <section
      aria-labelledby="verdict-title"
      className={cn("bg-card relative overflow-hidden rounded-xl border p-5 shadow-xs sm:pl-7", verdict.finished && "chequered", verdict.failedCheck && "border-danger/40")}
    >
```

This is rare (once per conversation, ever), so the delight budget applies.

## Target

- Only when `finished` flips `false → true` **during this mount**, and only once per conversation per browser session: reveal the chequered layer left to right.
  ```
  clip-path: inset(0 100% 0 0) → inset(0 0 0 0), 600ms, cubic-bezier(0.23, 1, 0.32, 1)
  ```
- Opening an already-finished conversation shows the texture still, as today.
- Reduced motion: no reveal.
- WAAPI only (no state, no re-render), guarded for environments without `Element.prototype.animate` (jsdom).
- The verdict card's chequer moves from the section's own background to an overlay span behind the content, so the reveal can clip it without clipping the card.

## Repo conventions to follow

- Once-per-session delight precedent: `components/auth-layout.tsx:17-38` (`sessionStorage` key `t12.lights`, guard for `animate` and reduced motion, `dot.animate(…)`). Copy its guard style.
- JS motion tokens via `src/lib/motion.ts`, which reads `design/tokens/tokens.ts` (`turboTokens.motion.easeOut`).

## Steps

1. If `internal/ui/web/src/lib/motion.ts` does not exist, create it with exactly:
   ```ts
   import { turboTokens } from "../../../../../design/tokens/tokens"

   /** Motion tokens for JS-driven animation (Motion, WAAPI). CSS uses the matching --motion-* variables. */
   export const motionTokens = turboTokens.motion

   /** A token curve as a CSS/WAAPI easing string. */
   export const cssEase = (curve: readonly [number, number, number, number]) => `cubic-bezier(${curve.join(", ")})`
   ```
2. Create `internal/ui/web/src/lib/use-finish-reveal.ts`:
   ```ts
   import { useEffect, useRef } from "react"

   import { cssEase, motionTokens } from "@/lib/motion"

   const REVEAL_MS = 600

   /** Reveals the chequered finish layer once, when `finished` turns true while the page is open. */
   export function useFinishReveal<T extends HTMLElement>(conversationId: string, finished: boolean) {
     const ref = useRef<T>(null)
     const was = useRef(finished)
     useEffect(() => {
       const before = was.current
       was.current = finished
       const el = ref.current
       if (before || !finished || !el) return
       try {
         if (typeof Element.prototype.animate !== "function" || window.matchMedia("(prefers-reduced-motion: reduce)").matches) return
         const key = `t12.finish.${conversationId}`
         if (sessionStorage.getItem(key)) return
         sessionStorage.setItem(key, "1")
       } catch {
         return
       }
       el.animate([{ clipPath: "inset(0 100% 0 0)" }, { clipPath: "inset(0 0 0 0)" }], { duration: REVEAL_MS, easing: cssEase(motionTokens.easeOut) })
     }, [conversationId, finished])
     return ref
   }
   ```
3. `internal/ui/web/src/components/overview/track.tsx`:
   - add `import { useFinishReveal } from "@/lib/use-finish-reveal"` with the other `@/lib` imports;
   - add `id: string` to `PipelineTrack`'s props: destructure `{ id, reading, … }` and add `id: string;` to the inline type;
   - after `const driven = …` add `const flag = useFinishReveal<HTMLSpanElement>(id, finished)`;
   - add `ref={flag}` to the chequered `<span …>` at line 97.
4. `internal/ui/web/src/pages/overview.tsx:149`: add `id={id}` to `<PipelineTrack …>`.
5. `internal/ui/web/src/components/signoff/verdict-card.tsx`:
   - add `import { useFinishReveal } from "@/lib/use-finish-reveal"`;
   - at the top of `VerdictCard`'s body add `const flag = useFinishReveal<HTMLSpanElement>(id, verdict.finished)`;
   - in the `<section>` className, replace `verdict.finished && "chequered"` with nothing (remove that argument) and add `isolate` to the base class string;
   - as the **first** child of the `<section>`, add:
     ```tsx
     {verdict.finished && <span ref={flag} aria-hidden className="chequered pointer-events-none absolute inset-0 -z-10" />}
     ```
   (Inside an `isolate` stacking context, `-z-10` paints above the card's `bg-card` and below its content. That matches the old background.)

## Boundaries

- Do NOT add the reveal anywhere else (kanban cards, project lists, pit rail). Those are list contexts seen repeatedly.
- Do NOT change what "finished" means or the chequered utility.
- Do NOT add confetti, bounce or sound.
- If a step doesn't match the code you find (drift since ca696fdf), STOP and report instead of improvising.

## Verification

- **Mechanical** (from `internal/ui/web`): `bun run typecheck`; `bunx vp test run src/pages/overview.test.tsx src/pages/conversation.test.tsx` pass.
- **Visual parity**: open `http://127.0.0.1:5198/c/r-20261201-090000-0005/signoff` (Delivered) and the same conversation's overview. The chequered textures look exactly as before, with no reveal (already finished on load).
- **Feel check**: run the release flow on a conversation reaching the end (or, in DevTools, toggle the data so `finished` flips while the page is open):
  - The flag wipes in from the left over 600ms, once. Reload: no wipe. Same conversation in the same tab session: no wipe.
  - DevTools → Animations at 10%: a single `clip-path` animation with `cubic-bezier(0.23, 1, 0.32, 1)`.
  - Rendering → `prefers-reduced-motion: reduce`: the texture just appears.
- **Done when**: the reveal plays only on a live finish, once per conversation per session, and finished pages look unchanged.
