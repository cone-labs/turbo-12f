# 002 — Make diagram zoom track the fingers; animate only deliberate camera moves

- **Status**: TODO
- **Commit**: c66bb37f
- **Severity**: HIGH
- **Category**: Interruptibility (direct manipulation)
- **Estimated scope**: 2 files, ~20 lines
- **Depends on**: 001 (uses `--motion-duration-move`, `--motion-ease-in-out`)

## Problem

The factory diagram's camera layer keeps a 300ms CSS transform transition on for everything except drag-panning:

```tsx
// internal/ui/web/src/components/factory-diagram.tsx:234-244 — current
<div
  className={cn(
    "absolute top-0 left-0 will-change-transform",
    !camera.dragging && "transition-transform duration-300 ease-out motion-reduce:transition-none",
  )}
  style={{
    width: layout.width,
    height: layout.height,
    transform: `translate(${camera.transform.x}px, ${camera.transform.y}px) scale(${camera.transform.scale})`,
    transformOrigin: "0 0",
  }}
>
```

`dragging` is only true during a pointer drag (`internal/ui/web/src/lib/use-diagram-camera.ts:183-191`). Three other transform sources still go through the 300ms transition:

1. **Pinch / ctrl-wheel zoom** (`use-diagram-camera.ts:121-140`). Every wheel event sets a new transform, and each one restarts a 300ms ease. The diagram trails 300ms behind the trackpad and keeps drifting after the fingers stop, so it never feels attached to the hand. This is the main bug.
2. **First fit on mount** (`use-diagram-camera.ts:91-116`). State starts at `{ x: 0, y: 0, scale: 1 }`, and the rAF `apply()` then sets the fitted transform. The camera swoops from the top-left corner on every visit to the overview.
3. **Viewport resizes** (the same effect's `ResizeObserver`). While the sidebar animates its width, the camera re-fits every frame, and each re-fit gets eased for 300ms. The diagram wobbles behind the layout.

Only deliberate, discrete moves benefit from motion: the Zoom in/out buttons, **Fit**, **Focus on work**, and an automatic pan when the work moves to a new step. Those explain where the camera went. Note also that `ease-out` here is Tailwind's weak `cubic-bezier(0, 0, 0.2, 1)`. Camera movement is on-screen movement, so it should use the strong ease-in-out.

## Target

- The hook exposes `instant: boolean`. The transition class is applied only when `!dragging && !instant`.
- `instant = true` for wheel zoom, for the first fit of a given `id|mode|fullscreen`, and for re-fits caused only by a viewport size change.
- `instant = false` for `zoomBy`, `fitToView`, `focusOnWork`, and for an automatic re-focus because the focus target/box changed.
- Transition when animating: `transition-transform duration-(--motion-duration-move) ease-(--motion-ease-in-out) motion-reduce:transition-none` (300ms, `cubic-bezier(0.77, 0, 0.175, 1)`).

## Repo conventions to follow

- Motion tokens come from plan 001 (`design/tokens/tokens.css`) and are used as `duration-(--motion-duration-move)` / `ease-(--motion-ease-in-out)`.
- The hook already tracks camera state with `useState` + refs (`dragging`, `isManual`, `cameraModeRef`). Add `instant` the same way, with no timers.
- `appliedFocusRef` stores `${id}|${mode}|${fullscreen}|${targetKey}|${boxKey}|${vpW}x${vpH}` (lines 86 and 98). The "only resized" check reuses that format.

## Steps

1. `internal/ui/web/src/lib/use-diagram-camera.ts`, after line 50 (`const [transform, setTransform] = …`), add:
   ```ts
   const [instant, setInstant] = useState(true)
   ```
2. In `fitToView` (line 71), insert `setInstant(false)` directly before `setTransform(computeFit(…))` (line 76).
3. In `focusOnWork` (line 79), insert `setInstant(false)` directly before `setTransform(computeFocusTransform(…))` (line 87).
4. In the effect's `apply` (lines 95-106), replace the body after the `if (rect.width <= 0 || rect.height <= 0) return` line so that it reads:
   ```ts
   const apply = () => {
     const rect = vp.getBoundingClientRect()
     if (rect.width <= 0 || rect.height <= 0) return
     const fullSignature = `${baseSignature}|${focus.targetKey}|${boxKey}|${Math.round(rect.width)}x${Math.round(rect.height)}`
     const firstForBase = baseSignatureRef.current !== baseSignature
     if (firstForBase) {
       baseSignatureRef.current = baseSignature
       setCameraMode("auto")
     }
     if (cameraModeRef.current === "auto" && appliedFocusRef.current !== fullSignature) {
       const onlyResized = appliedFocusRef.current.startsWith(`${baseSignature}|${focus.targetKey}|${boxKey}|`)
       setInstant(firstForBase || onlyResized)
       appliedFocusRef.current = fullSignature
       setTransform(computeFocusTransform(rect.width, rect.height, focus))
     }
   }
   ```
5. In `onWheel` (line 121), insert `setInstant(true)` directly after `setCameraMode("manual")` (line 124).
6. In `zoomBy` (line 143), insert `setInstant(false)` directly after `setCameraMode("manual")` (line 147).
7. In the returned object (line 224), add `instant,` on the line after `dragging,`.
8. `internal/ui/web/src/components/factory-diagram.tsx:237` becomes:
   ```tsx
   !camera.dragging && !camera.instant && "transition-transform duration-(--motion-duration-move) ease-(--motion-ease-in-out) motion-reduce:transition-none",
   ```

## Boundaries

- Do NOT change the drag code (`onPointerDown`/`onPointerMove`/`endDrag`), the zoom math, `MIN_SCALE`/`MAX_SCALE`, or the wheel gating (`!fullscreen && !e.ctrlKey && !e.metaKey`).
- Do NOT add timers or rAF loops. `instant` is set in the same event as the transform, so React batches them into one render.
- Do NOT touch other diagrams or `flow-edge-active` CSS.
- If a step doesn't match the code you find (drift since c66bb37f), STOP and report instead of improvising.

## Verification

- **Mechanical** (from `internal/ui/web`): `bun run typecheck` passes; `bunx vp test run src/components/factory-diagram.test.tsx` passes.
- **Feel check**: `scripts/dev.sh`, sign in as `dev@local.test` / `dev-pass-1234`, open conversation `r-20261201-090000-0003` (Overview → Map tile), then press **Fullscreen**.
  - Pinch-zoom on a trackpad (or ctrl + scroll wheel). The diagram scales under the cursor with zero lag and stops the instant your fingers stop. No drift after release.
  - Reload the page. The diagram appears already fitted, with no swoop from the top-left corner.
  - Toggle the sidebar (click the rail, not Cmd+B). The diagram re-centres in lockstep with the layout and doesn't wobble behind it.
  - Click **Zoom in** three times quickly. Each click glides (300ms) and retargets smoothly from wherever it is, with no jump back to the start. Click **Fit** and **Focus on work**: both glide.
  - If rapid Zoom clicks feel sluggish to start, note it in the PR. Strong ease-in-out starts slow by design; do not swap the curve yourself.
  - DevTools → Rendering → emulate `prefers-reduced-motion: reduce`. Buttons now jump instantly.
- **Done when**: wheel zoom and first paint produce no CSS transition on the camera layer (in DevTools the `transition` computed value is `none`/absent during a wheel gesture), and button-driven moves show a 300ms `cubic-bezier(0.77, 0, 0.175, 1)` transition.
