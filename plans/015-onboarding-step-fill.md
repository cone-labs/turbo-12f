# 015 — Fill the sign-up step bar as each step is completed

- **Status**: DONE
- **Commit**: ca696fdf
- **Severity**: LOW (missed opportunity)
- **Category**: Missed opportunities: state indication, first-run
- **Estimated scope**: 1 file, ~10 lines

## Problem

The sign-up setup track (`pages/profile.tsx:89`, "Sign-up setup steps") shows one bar segment per step. When a step completes, its segment switches from the solid "here" bar to the racing-line gradient instantly, so finishing a step is not felt:

```tsx
// internal/ui/web/src/components/onboarding/steps-track.tsx:7-22 — current (excerpt)
export function StepsTrack({ label, steps, current, onSelect }: { label: string; steps: TrackStep[]; current: number; onSelect: (index: number) => void }) {
  const crowded = steps.length > 3
  return (
    <nav aria-label={label}>
      <ol className="flex gap-2">
        {steps.map((s, i) => {
          const here = i === current
          return (
            <li key={s.id} className="min-w-0 flex-1">
              <button …>
                <span aria-hidden className={cn("block h-1 rounded-full", i < current ? "racing-line" : here ? "bg-primary" : "track-dots")} />
```

This is a rare, first-run surface, so a small delight beat is allowed. The purpose is state indication: the bar fills as you progress.

## Target

Only for a segment that **becomes completed after the first render**, fill it left to right on mount:

```
scale: 0 1 → 1 1, transform-origin: left, 300ms, cubic-bezier(0.23, 1, 0.32, 1), via @starting-style
```

- No animation on first render (segments already done at load stay still).
- Going back does not animate (only the "completed" state animates in).
- Reduced motion: no fill animation (inside `motion-safe:`).

## Repo conventions to follow

- Tokens: `duration-(--motion-duration-move)` (300ms), `ease-(--motion-ease-out)`.
- `starting:` entry pattern: `components/observer-bubble.tsx:50`.
- Derived "has the step changed since mount" state set during render: `components/shell/panel-stage.tsx:38-43`.

## Steps

1. `internal/ui/web/src/components/onboarding/steps-track.tsx` line 1 area: add `import { useState } from "react"` after the phosphor import.
2. At the top of `StepsTrack`'s body (before `const crowded`), add:
   ```tsx
   const [seen, setSeen] = useState(current)
   const [moved, setMoved] = useState(false)
   if (seen !== current) {
     setSeen(current)
     setMoved(true)
   }
   ```
3. Replace the bar `<span …>` (line 22) with:
   ```tsx
   <span
     key={i < current ? "done" : here ? "here" : "todo"}
     aria-hidden
     className={cn(
       "block h-1 rounded-full",
       i < current ? "racing-line" : here ? "bg-primary" : "track-dots",
      moved && i < current && "origin-left transition-[scale] duration-(--motion-duration-move) ease-(--motion-ease-out) motion-safe:starting:[scale:0_1]",
     )}
   />
   ```
   The `key` remounts the span when its state changes, so `@starting-style` runs only for the segment that just became done. Segments that were already done keep their key and do not remount.

## Boundaries

- Do NOT change step labels, `onSelect`, or the check icon.
- Do NOT animate the text row or the "here" segment.
- If a step doesn't match the code you find (drift since ca696fdf), STOP and report instead of improvising.

## Verification

- **Mechanical** (from `internal/ui/web`): `bun run typecheck`; `bunx vp test run src/pages/profile.test.tsx` passes.
- **Feel check**: `scripts/dev.sh`, then create a new account from "No account? Create one" on `http://127.0.0.1:5198/signin` and continue to `http://127.0.0.1:5198/onboarding`, where the "Sign-up setup steps" track shows (`pages/profile.tsx:87-89`, `activePhase === "connections"`).
  - Complete the first step. Its segment fills left to right in about 300ms. Others don't move.
  - Reload mid-setup. Completed segments are already full, with no animation.
  - Click back to an earlier step. Nothing animates.
  - Rendering → `prefers-reduced-motion: reduce`: segments change instantly.
- **Done when**: only a newly completed segment fills, and only after the first render.
