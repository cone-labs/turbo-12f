# 008 — Move the docked Observer / Ask why drawers from keyframes to @starting-style transitions

- **Status**: TODO
- **Commit**: c66bb37f
- **Severity**: LOW
- **Category**: Interruptibility / Cohesion
- **Estimated scope**: 2 files, 2 class blocks
- **Depends on**: 001 (uses `--motion-duration-panel`, `--motion-ease-out`)

## Problem

On wide conversation pages the Observer and Ask why drawers dock beside the transcript. They slide with tw-animate **keyframes**, switched by a JS `phase`:

```tsx
// internal/ui/web/src/components/observer-bubble.tsx:49-53 — current
className={cn(
  "bg-card flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border outline-none duration-200 ease-out motion-reduce:animate-none",
  phase === "in" && "animate-in fade-in slide-in-from-right-8",
  phase === "out" && "animate-out fade-out slide-out-to-right-8 fill-mode-forwards pointer-events-none",
)}
```

```tsx
// internal/ui/web/src/components/explain-bubble.tsx:148-152 — current
className={cn(
  "bg-background text-foreground flex min-h-0 flex-1 flex-col overflow-hidden border-l outline-none duration-200 ease-out motion-reduce:animate-none",
  phase === "in" && "animate-in fade-in slide-in-from-right-8",
  phase === "out" && "animate-out fade-out slide-out-to-right-8 fill-mode-forwards pointer-events-none",
)}
```

`phase` is `"in"` only when opened from the docked trigger, `"idle"` otherwise, and `"out"` for the 200ms (`SLIDE_MS`, line 36 / line 26) before unmount.

- **Interruption flash.** If Ask why is reopened programmatically while it is leaving (`openExplainDrawer(…)` in `internal/ui/web/src/lib/explain-chat-store.ts:38`, called from the failure banner at `components/banners.tsx:66`; the docked trigger itself is hidden while the drawer is mounted), `phase` jumps from `"out"` to `"idle"`. The keyframe is removed, and the panel snaps from half-faded to fully visible. A transition reverses from where it is instead.
- **Inconsistent entry.** Opening through any path other than the trigger (`phase === "idle"` on mount) shows no entrance at all.
- **Repo rule.** `DESIGN.md:125`: "enter and exit with `@starting-style`". `ease-out` here is Tailwind's weak `cubic-bezier(0, 0, 0.2, 1)`.

Honest scope note: the flash needs a programmatic reopen within 200ms, so it is rare. The main value is consistency with the repo rule and the shared curve.

## Target

```
transition-[opacity,translate] duration-(--motion-duration-panel) ease-(--motion-ease-out)
starting:opacity-0 motion-safe:starting:translate-x-8          (entry on mount, via @starting-style)
phase "out": opacity-0 motion-safe:translate-x-8 pointer-events-none   (exit; transition reverses if phase changes back)
```
That is 200ms with `cubic-bezier(0.23, 1, 0.32, 1)`, and `translate-x-8` (2rem) is the same distance as `slide-*-right-8`. Under reduced motion only the fade remains, and the components already skip the leave phase (`setLeaving(!reduceMotion)`).

## Repo conventions to follow

- Tailwind v4's `starting:` variant compiles to `@starting-style`. Variants stack (`motion-safe:starting:…`).
- Keep `data-phase={phase}`: `observer-bubble.test.tsx:332` asserts `data-phase="out"` after Escape.
- Do not touch the `entering` / `leaving` state machines or the `SLIDE_MS` timers. Only the class names change.

## Steps

1. `internal/ui/web/src/components/observer-bubble.tsx:49-53`: replace the `className={cn(…)}` with:
   ```tsx
   className={cn(
     "bg-card flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border outline-none transition-[opacity,translate] duration-(--motion-duration-panel) ease-(--motion-ease-out) starting:opacity-0 motion-safe:starting:translate-x-8",
     phase === "out" && "opacity-0 motion-safe:translate-x-8 pointer-events-none",
   )}
   ```
2. `internal/ui/web/src/components/explain-bubble.tsx:148-152`: replace the `className={cn(…)}` with:
   ```tsx
   className={cn(
     "bg-background text-foreground flex min-h-0 flex-1 flex-col overflow-hidden border-l outline-none transition-[opacity,translate] duration-(--motion-duration-panel) ease-(--motion-ease-out) starting:opacity-0 motion-safe:starting:translate-x-8",
     phase === "out" && "opacity-0 motion-safe:translate-x-8 pointer-events-none",
   )}
   ```

## Boundaries

- Do NOT change the `phase` prop type, `SLIDE_MS`, focus handling, Escape handling or portals.
- Do NOT touch the floating bubble buttons (plan 003) or `conversation/columns.tsx`'s grid transition.
- Do NOT touch the non-docked (dialog/sheet) drawer variants of these components.
- If a step doesn't match the code you find (drift since c66bb37f), STOP and report instead of improvising.

## Verification

- **Mechanical** (from `internal/ui/web`): `bun run typecheck`; `bunx vp test run src/components/observer-bubble.test.tsx src/components/explain-bubble.test.tsx` pass.
- **Feel check**: `scripts/dev.sh`, sign in as `dev@local.test` / `dev-pass-1234`, open conversation `r-20261201-090000-0003` at a wide window (≥ 1280px) so the drawers dock.
  - Click the docked Observer trigger. The drawer slides 2rem in from the right while fading, arriving fast and settling. Press Escape: it slides back out and unmounts.
  - Same for Ask why.
  - Reload with the Observer drawer open (it persists in sessionStorage). It now fades/slides in on mount instead of popping in. If that feels like noise on every page load, report it rather than changing the code.
  - DevTools → Animations at 10%: entry and exit are CSS transitions on `opacity, translate`, 200ms `cubic-bezier(0.23, 1, 0.32, 1)`, with no `enter`/`exit` keyframes.
  - Rendering → `prefers-reduced-motion: reduce`: open shows a fade only (no slide), and close is immediate.
- **Done when**: neither file contains `animate-in`, `animate-out` or `slide-in-from-right-8`, and the behaviour above is observed.
