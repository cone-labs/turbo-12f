# 003 — Make button press feedback actually animate

- **Status**: TODO
- **Commit**: c66bb37f
- **Severity**: HIGH (every Button in the app, hundreds of presses a day; one-line fix)
- **Category**: Physicality & origin / Easing & duration
- **Estimated scope**: 3 files, 4 lines
- **Depends on**: 001 (uses `--motion-duration-press`, `--motion-ease-out`)

## Problem

Tailwind v4's `scale-*` utilities write the CSS **`scale`** property, not `transform`. The optics Button's transition list includes `transform` but not `scale`. So `active:scale-[0.97]` snaps to 97% on press and snaps back on release with no easing, which reads as a jolt rather than a press:

```tsx
// internal/ui/web/src/components/optics/button.tsx:49-56 — current
animation: {
  all: "active:scale-[0.97] duration-150 [transition-property:color,background-color,border-color,text-decoration-color,fill,stroke,opacity,box-shadow,transform,filter,backdrop-filter,outline-color,--tw-gradient-from,--tw-gradient-to] [transition-timing-function:cubic-bezier(0.4,0,0.2,1)]",
  colors:
    "duration-150 [transition-property:color,background-color,border-color,text-decoration-color,fill,stroke,--tw-gradient-from,--tw-gradient-to] [transition-timing-function:cubic-bezier(0.4,0,0.2,1)]",
  none: "",
  "only-scale":
    "active:scale-[0.97] duration-150 [transition-property:transform] [transition-timing-function:cubic-bezier(0.4,0,0.2,1)]",
},
```

The two floating bubble buttons have the same bug:

```tsx
// internal/ui/web/src/components/observer-bubble.tsx:233 — fragment, current
"... shadow-lg outline-none transition-[transform,background-color] active:scale-95 motion-reduce:transition-none",
// internal/ui/web/src/components/explain-bubble.tsx:318 — fragment, current
"... shadow-lg outline-none transition-[transform,background-color] focus-visible:outline-2 focus-visible:outline-offset-2 active:scale-95 motion-reduce:transition-none",
```

(Evidence that `scale` is separate: Tailwind's own `transition-transform` expands to `transform, translate, scale, rotate` in `node_modules/tailwindcss/dist/lib.js`.)

The curve is also Material's `cubic-bezier(0.4,0,0.2,1)` at 150ms. Press feedback should use the strong ease-out at 160ms.

## Target

```
press: transform/scale over 160ms, cubic-bezier(0.23, 1, 0.32, 1); active scale stays 0.97 (Button) / 0.95 (bubbles)
```

## Repo conventions to follow

- Motion tokens from plan 001: `duration-(--motion-duration-press)` (160ms), `ease-(--motion-ease-out)`.
- Keep the existing `[transition-property:…]` arbitrary-property style in `button.tsx`. Only add `scale` and swap the duration/curve.

## Steps

1. `internal/ui/web/src/components/optics/button.tsx:50`, replace the `all:` value with:
   ```ts
   all: "active:scale-[0.97] duration-(--motion-duration-press) [transition-property:color,background-color,border-color,text-decoration-color,fill,stroke,opacity,box-shadow,transform,scale,filter,backdrop-filter,outline-color,--tw-gradient-from,--tw-gradient-to] ease-(--motion-ease-out)",
   ```
2. Same file, lines 52 and 55-56. Replace `colors` and `only-scale`:
   ```ts
   colors:
     "duration-(--motion-duration-press) [transition-property:color,background-color,border-color,text-decoration-color,fill,stroke,--tw-gradient-from,--tw-gradient-to] ease-(--motion-ease-out)",
   ```
   ```ts
   "only-scale":
     "active:scale-[0.97] duration-(--motion-duration-press) [transition-property:transform,scale] ease-(--motion-ease-out)",
   ```
3. `internal/ui/web/src/components/observer-bubble.tsx:233`: replace `transition-[transform,background-color]` with `transition-[scale,background-color] duration-(--motion-duration-press) ease-(--motion-ease-out)`. Keep `active:scale-95` and `motion-reduce:transition-none`.
4. `internal/ui/web/src/components/explain-bubble.tsx:318`: the same replacement as step 3.

## Boundaries

- Do NOT change the scale amounts (0.97 / 0.95), the variants, or the `muted` variant's `duration-200` (cva puts `animation` after `variant`, so `cn`/tailwind-merge already lets the animation duration win).
- Do NOT add hover scale or any new motion.
- Do NOT touch `tooltip.tsx` (it uses `animation: "none"`).
- If a step doesn't match the code you find (drift since c66bb37f), STOP and report instead of improvising.

## Verification

- **Mechanical** (from `internal/ui/web`): `bun run typecheck`; `bunx vp test run src/components/observer-bubble.test.tsx src/components/explain-bubble.test.tsx` pass.
- **Feel check**: `scripts/dev.sh`, sign in as `dev@local.test` / `dev-pass-1234`.
  - Press and hold any optics `Button`, e.g. **Share** on a project's overview page or **Approve** on a Needs you row. It eases down to 97% instead of jumping. Release, and it eases back.
  - DevTools → Animations at 10%: a press shows a transition on `scale`, 160ms, `cubic-bezier(0.23, 1, 0.32, 1)`.
  - Open a conversation and press the round Observer / Ask why bubble buttons (bottom-right, on narrow widths). Same eased press.
  - Click rapidly on one button 5 times. The scale never restarts from 100% mid-press; it retargets.
- **Done when**: `rg "\[transition-property:[^\]]*transform[^\]]*\]" internal/ui/web/src/components/optics/button.tsx` shows `scale` beside every `transform`, and the computed `transition-property` of a `[data-slot=button]` includes `scale`.
