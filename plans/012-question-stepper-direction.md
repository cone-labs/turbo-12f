# 012 — Give the question stepper a direction-aware entrance on pointer navigation

- **Status**: DONE
- **Commit**: ca696fdf
- **Severity**: LOW (missed opportunity)
- **Category**: Missed opportunities: spatial consistency
- **Estimated scope**: 1 file, ~20 lines

## Problem

The interactive question card (Ask flow: `components/interactive-question-card.tsx`) steps through questions. Picking an option advances, and so do the segment buttons, Back/Next, and Edit from the review list. Each step swaps the whole panel instantly, so consecutive questions read as one panel whose text flickers, with no sense of moving forward or back:

```tsx
// interactive-question-card.tsx:266 — current (start of the swapped region)
      {reviewing ? (
        <ul className="divide-y rounded-xl border" aria-label="Your answers">
```
```tsx
// interactive-question-card.tsx:357-359 — current (end of the swapped region)
          )}
        </>
      )}
```

The card is also driven from the keyboard. A document listener (lines 197-214) handles ArrowLeft/ArrowRight and 1-9, and the textarea's Enter (lines 348-352) advances. **Keyboard-initiated steps must stay instant**, because keyboard actions never animate.

Frequency is occasional (answering a batch of questions when a conversation starts). The purpose is spatial consistency: the motion shows the direction of travel.

## Target

When the step changes because of a **pointer** action, the incoming panel enters from:

```
opacity: 0; translate: 8px 0    (forward)   /   translate: -8px 0  (back)
→ settled, 200ms, cubic-bezier(0.23, 1, 0.32, 1), via @starting-style
```

- There is no exit animation. The old panel is replaced at once, so nothing delays the next click or typing.
- Keyboard steps and the first render: no animation.
- Reduced motion: opacity only (the translate is inside `motion-safe:`).

## Repo conventions to follow

- Tokens: `duration-(--motion-duration-panel)`, `ease-(--motion-ease-out)` (from `design/tokens/tokens.css`).
- `starting:` (Tailwind v4 `@starting-style`) entry pattern, as in `components/observer-bubble.tsx:50` (`starting:opacity-0 motion-safe:starting:translate-x-8`).
- To track the previous step, use derived state set during render, the idiom in `components/shell/panel-stage.tsx:38-43` (`if (seen.id !== id) { setX(...); setSeen(...) }`). Do not read refs during render.

## Steps

1. In `InteractiveQuestionCard`, after `const [entries, setEntries] = useState…` (line 129), add:
   ```tsx
   const [seenStep, setSeenStep] = useState(0)
   const [dir, setDir] = useState<"forward" | "back">("forward")
   const [animateSteps, setAnimateSteps] = useState(false)
   if (seenStep !== step) {
     setDir(step > seenStep ? "forward" : "back")
     setSeenStep(step)
   }
   ```
2. In the document key handler (lines 199-212), set keyboard mode before each navigation. Insert `setAnimateSteps(false)` as the first line inside each of the three branches, directly before `k.goBack()`, `k.goForward()` and `k.pick(k.at, Number(e.key) - 1)`.
3. In the textarea `onKeyDown` (lines 348-352), insert `setAnimateSteps(false)` directly before `if (answerOf(current.kind, current.entry) !== "") advance()`.
4. On the `<Card …>` (line 223), add the prop `onPointerDownCapture={() => setAnimateSteps(true)}`. Any pointer press inside the card switches back to animated steps for the step change that press causes.
5. Wrap the swapped region. Replace line 266 `      {reviewing ? (` with:
   ```tsx
         <div
           key={step}
           data-dir={dir}
           className={cn(
             "flex flex-col gap-4",
             animateSteps &&
               "transition-[opacity,translate] duration-(--motion-duration-panel) ease-(--motion-ease-out) starting:opacity-0 motion-safe:data-[dir=forward]:starting:[translate:0.5rem_0] motion-safe:data-[dir=back]:starting:[translate:-0.5rem_0]",
           )}
         >
         {reviewing ? (
   ```
   and replace the region's closing `      )}` (line 359, the line right after `        </>`) with:
   ```tsx
         )}
         </div>
   ```
   (`flex flex-col gap-4` reproduces the Card's own `gap-4` between the wrapped children. `translate-x-2` = 0.5rem = 8px.)

## Boundaries

- Do NOT add exit animations or `AnimatePresence`.
- Do NOT change the step logic, `advance`, `pick`, `submit`, keyboard bindings or focus behaviour.
- Do NOT animate the segment bar or the header above the wrapped region.
- If a step doesn't match the code you find (drift since ca696fdf), STOP and report instead of improvising.

## Verification

- **Mechanical** (from `internal/ui/web`): `bun run typecheck`; `bun run lint` has no new errors; `bunx vp test run src/pages/conversation.test.tsx` passes.
- **Feel check**: `scripts/dev.sh`, sign in as `dev@local.test` / `dev-pass-1234`, open `http://127.0.0.1:5198/c/r-20261201-090000-0001` (it is asking questions).
  - Click an option. The next question slides in 8px from the right while fading, and settles in about 200ms. Click Back: it enters from the left.
  - Press 1 / Arrow keys / Enter in the text field. Steps change instantly with no motion.
  - Click quickly through several options. Nothing lags behind the clicks (no exit animation).
  - Rendering → `prefers-reduced-motion: reduce`: a fade only.
  - Feel can't be judged from code: if the slide reads as busy on a dense batch, report it rather than changing values.
- **Done when**: pointer steps show a directional entrance, and keyboard steps and the first render are instant.
