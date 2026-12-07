# 010 — Let resolved "Needs you" items and the empty tile collapse instead of vanishing

- **Status**: DONE
- **Commit**: ca696fdf
- **Severity**: MEDIUM (missed opportunity, highest leverage)
- **Category**: Missed opportunities: preventing a jarring change
- **Estimated scope**: 3 files (1 new), ~45 lines

## Problem

Answering, approving or sending back a part is how people unblock the factory. On success the row disappears instantly. When it was the last one, the whole tile unmounts, and everything below jumps up by the tile's height:

```tsx
// internal/ui/web/src/components/needs-you.tsx:221-224 — current
export function NeedsYou(props: Props) {
  const { parts, commands } = useNeeds(props.id, props.lanes)
  const questions = useLaneQuestions(props.id, props.paused !== "")
  if (parts.length === 0 && commands.length === 0) return null
```

```tsx
// internal/ui/web/src/components/needs-you.tsx:201-209 — current
export function PartNeeds({ parts, ...props }: Omit<Props, "lanes"> & { parts: Task[] }) {
  return (
    <>
      {parts.map((lane) => (
        <PartNeed key={lane.lane} lane={lane} {...props} />
      ))}
    </>
  )
}
```

`PartNeed` (line 163) renders one of two `<li>` roots:

```tsx
// needs-you.tsx:170-177 — current
  if (lane.state === STUCK && !asking)
    return (
      <li>
        <StuckPart {...props} lane={lane} findings={findings} />
      </li>
    )
  return (
    <li className={cn(asking ? "grid gap-3" : "flex flex-wrap items-start justify-between gap-x-6 gap-y-3")}>
```

`PartNeeds` is also used by the conversation Overview band (`components/overview/next-band.tsx:205`), so item exits apply there too.

This is an occasional moment (a few times a day per person). Its purpose is to prevent a jarring change: the person should see that their answer landed and the item went away, and the page should not jump.

## Target

- An exiting item fades to `opacity: 0` and collapses `height`, `paddingTop` and `paddingBottom` to 0 over **200ms** with `cubic-bezier(0.23, 1, 0.32, 1)`. The padding comes from parent selectors such as `[&>li]:py-4`, so it must collapse too.
- The conversation-page tile (`NeedsYou`) does the same when it empties, also collapsing its `mb-4` (`marginBottom: 0`).
- Under reduced motion: opacity only, no height collapse.
- Nothing animates on mount (`initial={false}`). Only exits.
- Height collapse is the documented exception to "transform and opacity only" (accordion-style measured height).

## Repo conventions to follow

- `motion` 14.14 is already a dependency. The repo uses `useReducedMotion` from `"motion/react"` (`components/observer-bubble.tsx:2`).
- Motion tokens are the single source in `design/tokens/tokens.ts` (`turboTokens.motion`: `easeOut: [0.23, 1, 0.32, 1]`, `durationMs.panel: 200`). JS reads them through `src/lib/motion.ts` (created below if missing). Do not hand-type the curve.
- Tests: `src/test-setup.ts` is the global vitest setup.

## Steps

1. If `internal/ui/web/src/lib/motion.ts` does not exist, create it with exactly:
   ```ts
   import { turboTokens } from "../../../../../design/tokens/tokens"

   /** Motion tokens for JS-driven animation (Motion, WAAPI). CSS uses the matching --motion-* variables. */
   export const motionTokens = turboTokens.motion

   /** A token curve as a CSS/WAAPI easing string. */
   export const cssEase = (curve: readonly [number, number, number, number]) => `cubic-bezier(${curve.join(", ")})`
   ```
   (`index.css` already imports `design/tokens/tokens.css` by the same relative route, so Vite serves that directory.)
2. `internal/ui/web/src/test-setup.ts`: add at the top
   ```ts
   import { MotionGlobalConfig } from "motion/react"

   MotionGlobalConfig.skipAnimations = true
   ```
   This makes exits complete instantly in jsdom, so existing tests keep their meaning.
3. `internal/ui/web/src/components/needs-you.tsx` imports:
   - after line 2 (`import { useId, useState, type ReactNode } from "react"`) add `import { AnimatePresence, motion, useIsPresent, useReducedMotion } from "motion/react"`;
   - after `import { roleLabel } from "@/lib/roles"` add `import { motionTokens } from "@/lib/motion"`.
4. Same file, directly above `function PartNeed(` (line 163), add:
   ```tsx
   function CollapseOut({ as = "div", className, children }: { as?: "div" | "li"; className?: string; children: ReactNode }) {
     const reduce = useReducedMotion() ?? false
     const present = useIsPresent()
     const transition = { duration: motionTokens.durationMs.panel / 1000, ease: motionTokens.easeOut }
     const exit = reduce ? { opacity: 0, transition } : { opacity: 0, height: 0, paddingTop: 0, paddingBottom: 0, marginBottom: 0, transition }
     const cls = cn(className, !present && "overflow-hidden")
     return as === "li" ? (
       <motion.li className={cls} exit={exit}>
         {children}
       </motion.li>
     ) : (
       <motion.div className={cls} exit={exit}>
         {children}
       </motion.div>
     )
   }
   ```
   (`overflow-hidden` only while leaving, so focus outlines are never clipped at rest.)
5. In `PartNeed`, replace both `<li` roots:
   - `<li>` / `</li>` around `<StuckPart … />` (lines 172-174) → `<CollapseOut as="li">` / `</CollapseOut>`;
   - `<li className={cn(asking ? … )}>` (line 177) → `<CollapseOut as="li" className={cn(asking ? "grid gap-3" : "flex flex-wrap items-start justify-between gap-x-6 gap-y-3")}>`, and its matching closing `</li>` (the last line of the component's JSX, ~line 197) → `</CollapseOut>`.
6. `PartNeeds`: replace the `<>`…`</>` fragment with `<AnimatePresence initial={false}>`…`</AnimatePresence>`. The `.map` inside is unchanged.
7. `NeedsYou`: delete the line `if (parts.length === 0 && commands.length === 0) return null`. Keep the `const failing`, `label` and `total` lines. Change the returned JSX so its outer element is wrapped:
   ```tsx
   return (
     <AnimatePresence initial={false}>
       {(parts.length > 0 || commands.length > 0) && (
         <CollapseOut key="needs-you" className="mb-4">
           <NeedsFrame label={label} danger={failing} quiet={props.paused !== ""}>
             {/* …existing NeedsFrame children unchanged… */}
           </NeedsFrame>
         </CollapseOut>
       )}
     </AnimatePresence>
   )
   ```
   The old `<div className="mb-4">` wrapper is replaced by `<CollapseOut key="needs-you" className="mb-4">`.

## Boundaries

- Do NOT add `layout` / `layoutId` props. Layout animations run on the main thread.
- Do NOT touch `components/overview/next-band.tsx`. When its last row resolves, it swaps to `CalmBand`, which is a content swap and out of scope.
- Do NOT animate `CommandApprovals` rows or the `<ul>`/commands section mounting and unmounting.
- Do NOT change copy, actions, `run(...)` calls or data hooks.
- If a step doesn't match the code you find (drift since ca696fdf), STOP and report instead of improvising.

## Verification

- **Mechanical** (from `internal/ui/web`): `bun run typecheck`; `bunx vp test run src/pages/conversation.test.tsx src/components/overview/detail-tiles.test.tsx src/pages/overview.test.tsx`. If an assertion fails only because an element now leaves one tick later, wrap that assertion in `await waitFor(...)` without changing what it asserts.
- **Feel check**: `scripts/dev.sh`, sign in as `dev@local.test` / `dev-pass-1234`, open `http://127.0.0.1:5198/c/r-20261201-090000-0003` (it has parts waiting for an OK).
  - Approve one part. Its row fades and folds away in about 200ms, and the rows below slide up smoothly rather than jumping.
  - Resolve the last item. The whole "We need you" tile folds away, and the content below glides up.
  - DevTools → Animations at 10%: `height` and `opacity` run together, with no overflow spill while collapsing.
  - Rendering → `prefers-reduced-motion: reduce`: rows fade only, then the space closes at the end.
- **Done when**: resolving items no longer makes the page jump, and nothing animates when the page first loads.
