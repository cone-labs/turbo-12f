# 007 — Delete the dialog's unused motion presets and put the one in use on tokens

- **Status**: TODO
- **Commit**: c66bb37f
- **Severity**: LOW
- **Category**: Cohesion & tokens
- **Estimated scope**: 1 file, about −90 / +10 lines
- **Depends on**: 001 (uses `--motion-duration-overlay`, `--motion-ease-out`). Run after 006 if both are in flight, since 006 edits `dialog.tsx:148`.

## Problem

`internal/ui/web/src/components/optics/dialog.tsx` ships a motion catalogue that nothing uses:

- `cssAnimationPresets` (lines 11-68): 12 presets (`none`, `scale`, `fade`, `topFlip`, `bottomFlip`, `rightFlip`, `leftFlip`, `topSlide`, `bottomSlide`, `leftSlide`, `rightSlide`, `wipe`).
- `cssTransitionPresets` (lines 70-99): 28 curves, among them several `ease-in` curves (`inExpo` `cubic-bezier(0.95,0.05,0.795,0.035)`, `inCubic`, `inQuart`, …) and an `anticipate` curve with negative overshoot. All are hand-typed and none are tokens.

No caller passes `animationPreset` or `transitionPreset`. `rg -n "animationPreset|transitionPreset" internal/ui/web/src --glob '*.tsx'` matches only `dialog.tsx`. The only paths in use are:

- the defaults `animationPreset = "scale"` / `transitionPreset = "outCubic"` (lines 160-161), meaning `duration-[0.35s] ease-[cubic-bezier(0.215,0.61,0.355,1)]`;
- `reduceMotion` (passed by `optics/command.tsx:48` for the command palette, which correctly does not animate).

```tsx
// dialog.tsx:177-195 — current
const cssAnimationConfig = useMemo(() => {
	if (reduceMotion) return "none";

	if (animationPreset) {
		return cssAnimationPresets[animationPreset];
	}

	return cssAnimationPresets.scale;
}, [animationPreset, reduceMotion]);

const cssTransitionConfig = useMemo(() => {
	if (reduceMotion) return "none";

	if (transitionPreset) {
		return cssTransitionPresets[transitionPreset];
	}

	return cssTransitionPresets.snappyOut;
}, [transitionPreset, reduceMotion]);
```

The popup also carries `duration-200` (line 208), which tailwind-merge drops in favour of the preset's `duration-[0.35s]`. It's misleading noise. The dead catalogue invites someone to pick `inExpo` for a modal one day.

## Target

- Keep `cssAnimationPresets` with only `none` and `scale` (the `scale` entry unchanged, character for character).
- Replace `cssTransitionPresets` with one constant: `const modalTransition = "duration-(--motion-duration-overlay) ease-(--motion-ease-out)";`. That is 300ms with `cubic-bezier(0.23, 1, 0.32, 1)`, inside the modal budget of 200–500ms, and the strong ease-out replaces the weaker easeOutCubic at 350ms.
- Remove the `transitionPreset` prop. Keep `animationPreset` (now `"none" | "scale"`) and `reduceMotion`.

## Repo conventions to follow

- Tokens from plan 001, used as `duration-(--…)` / `ease-(--…)`.
- Keep the component's existing tab indentation and prop-destructuring style.

## Steps

1. Lines 11-68: replace the whole `cssAnimationPresets` object with one containing only the `none` entry and the existing `scale` entry (copy the `scale` array exactly as it is now, lines 13-17).
2. Lines 70-99: replace the whole `cssTransitionPresets` object with:
   ```tsx
   const modalTransition = "duration-(--motion-duration-overlay) ease-(--motion-ease-out)";
   ```
3. `DialogPopup` signature: delete `transitionPreset = "outCubic",` (line 161) and `transitionPreset?: keyof typeof cssTransitionPresets;` (line 170).
4. Replace lines 177-195 with:
   ```tsx
   const cssAnimationConfig = reduceMotion ? cssAnimationPresets.none : cssAnimationPresets[animationPreset];
   const cssTransitionConfig = reduceMotion ? "" : modalTransition;
   ```
5. Line 4: `useMemo` is now unused, so change the import to `import { createContext, useContext } from "react";`.
6. Line 208: delete the trailing ` duration-200` from `"relative row-start-2 grid w-full min-w-0 gap-4 border bg-muted p-2 shadow-lg duration-200"`. (Leave line 218's inner container alone. It has no transition-property, so its duration is inert, and it is out of scope.)

## Boundaries

- Do NOT change the `scale` preset's classes, the nested-dialog maths, the backdrop, or the close button.
- Do NOT change `optics/command.tsx`. It keeps passing `reduceMotion`.
- Do NOT touch `optics/sheet.tsx` or `optics/alert-dialog.tsx`.
- If a step doesn't match the code you find (drift since c66bb37f), STOP and report instead of improvising.

## Verification

- **Mechanical** (from `internal/ui/web`): `bun run typecheck` passes (this proves no caller passed the removed prop); `bunx vp test run src/components/project-share-dialog.test.tsx src/components/mock/overlays-keyboard.test.tsx` pass.
- **Feel check**: `scripts/dev.sh`, sign in as `dev@local.test` / `dev-pass-1234`.
  - Open the project share dialog (project page → Share). It scales up from 98% and is settled noticeably sooner than before; closing mirrors it.
  - Press Cmd+K. The command palette still appears and disappears instantly.
  - DevTools → Animations at 10%: the dialog popup transition reads 300ms `cubic-bezier(0.23, 1, 0.32, 1)` on `scale, opacity, translate`.
  - At a phone width (390px), open the same dialog. It rises from the bottom (`translate-y-4` + `scale-98`) as before.
- **Done when**: `rg -c "cubic-bezier" internal/ui/web/src/components/optics/dialog.tsx` prints nothing (0 matches), and the dialog and palette behave as above.
