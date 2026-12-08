# 2. Improve plan (Observer page and warm-ups only)

Commit surveyed: a7db9e1f. Nothing applied. Read-only survey; feel and frame rate are not measured (that is step 5).

## Recon
- Stack: React 19, Tailwind v4, cone-labs components on Base UI, Phosphor icons. No motion library in scope.
- Tokens: `spring-spatial-{fast,default,slow}` and `spring-effects-{fast,default,slow}` in `internal/ui/web/src/index.css:448-495`. Under reduced motion a spatial token becomes the effects token of the same speed (index.css:453,463,473). So spatial transitions still run under reduce, as a non-bouncing fade-speed move.
- Rules: DESIGN.md:125 (transform and opacity only, `@starting-style` for enter, reduced motion decided next to each animation).
- Personality: calm product UI, with one playful corner (warm-up games). Games are the place for more motion.
- Frequency: Observer page is visited rarely and warm-ups are played occasionally. Disclosure carets and the ping are the most-seen motions. Round fades are seen a few times per game.
- Motion map: see `1-remove.md` (ten motions; page tiles `portrait`, `trait-radar`, `evidence-heat` have none besides the portrait caret).

## Audit result by category
1. Purpose and frequency: clean (see 1-remove.md for the ping).
2. Easing and duration: clean; all token-driven, no raw curves.
3. Physicality and origin: balloon `origin-bottom` is right. Finding F1.
4. Interruptibility: transitions only, no keyframes except `animate-ping`; clean.
5. Performance: all transform, opacity or colour; step 5 will measure.
6. Accessibility: F2.
7. Cohesion: `animate-ping` is the one non-token motion (observer-shared.tsx:102).
8. Missed opportunities: M1 to M3.

## Findings, ordered by leverage

| # | Severity | Category | Location | Finding | Fix |
|---|---|---|---|---|---|
| F1 | HIGH | Physicality | `warm-up/balloons-game.tsx:75-79` | The pop is `scale-150`. In Tailwind v4 that sets the CSS `scale` property, but the transition lists only `transform` and `opacity`, so the scale part of the pop cannot animate; only the fade does. The pump growth is an inline `transform: scale()` and does animate. [INFERENCE from Tailwind v4 behaviour; not observed in the browser] | List `scale` in the transition property or move the pop onto `transform` |
| F2 | MEDIUM | Accessibility | `balloons-game.tsx:76` | `motion-reduce:transition-none` kills the pump growth for reduced motion users, which is the only way the game shows risk building. Elsewhere in the repo the rule is "spatial becomes the effects spring", not "none" (index.css:447). | Drop `motion-reduce:transition-none`; the token already tones it down |
| F3 | LOW | Cohesion | `observer-shared.tsx:102` | `animate-ping` is a stock keyframe; see 1-remove.md #1 | Remove, or confirm dot alone reads |
| F4 | LOW | Purpose | `rounds-game.tsx:72` | Duplicate fade; see 1-remove.md #2 | Delete |

Settled, not reported: disclosure content (`CollapsibleContent`) comes from the shared cone-labs component and is outside this scope.

## Missed opportunities (additive)
- M1. Picked card in a round: the card you tap gives only a colour change (rounds-game.tsx:21), then the whole round is replaced. A short held beat (the chosen card stays, others fade) would feel like being heard. Small, rare. Detail in step 3.
- M2. "Reading your answers" to the reflection (warm-up-dialog.tsx:81-83): spinner replaced by the reflection with a fade only on the new content; the "noticed" lines arrive all at once. A short stagger of the noticed lines (token delay, opacity only) would make the reading feel like thinking. Rare moment, so allowed.
- M3. Trait radar and evidence heat have no motion on first paint (grep empty). Not recommended to add: functional data.

## Plans

### Plan 001. Make the balloon pop animate (F1 and F2). Severity HIGH
Goal: the pop scales up and fades as one spring, and reduced motion users still see the balloon grow.
File: `internal/ui/web/src/components/observer/warm-up/balloons-game.tsx`, the `<Balloon>` element (about lines 72-80).
Current:
```tsx
className={cn(
  "text-primary size-28 origin-bottom transition-[transform,opacity] spring-spatial-default motion-reduce:transition-none",
  popped && "scale-150 opacity-0",
)}
style={popped ? undefined : { transform: `scale(${scale})` }}
```
Target (single source of scale, so the transition covers it):
```tsx
className={cn(
  "text-primary size-28 origin-bottom transition-[transform,opacity] spring-spatial-default",
  popped && "opacity-0",
)}
style={{ transform: `scale(${popped ? 1.5 : scale})` }}
```
Steps: 1. Replace the two lines as above. 2. Delete the `scale-150` class and `motion-reduce:transition-none`. 3. Do not touch any other element, the game logic or the dialog.
Scope: this file only. No new tokens, no raw curves.
Verification: open Warm-ups, play Balloons, pump until pop, slow animations in the browser's Animations panel: the balloon should scale to 1.5 while fading in one move. Check next balloon starts at the small size without a jump. With reduced motion emulated, the pump still grows (soft, no bounce). Frame check: `document.getAnimations()` during a pop lists one transition with `transform` and `opacity` only. Do not finish a game on the dev profile while checking.
Risk: the next balloon resets `popped` and `pumps`; the transform goes from 1.5 to 0.5 with opacity 0 to 1, so it shrinks in. If that looks wrong, key the Balloon by `index` so it remounts without a transition (feel-check needed).

### Plan 002. Delete the repeat fade and the ping (F3, F4). Severity LOW
Files: `rounds-game.tsx:72` (remove `transition-opacity spring-effects-default starting:opacity-0` from the form className) and `observer-shared.tsx:100-104` (remove the ping span and its condition; keep the dot span). Do the ping removal only after a human confirms the dot alone reads as working. No other edits. Verify: `bun run design`, then view a deciding entry and the voice game text step.

### Plan 003. Beat on tap in rounds (M1). Severity LOW, additive
File `rounds-game.tsx`. Idea: on pick, hold the chosen card for one effects-fast beat, fading the others to opacity 0.4, then advance. Opacity only, effects springs only, honour reduced motion by skipping the hold. Needs an interruptible state (a second tap during the beat must be ignored, not queued). Exact diff is written in step 4 (`4-proposals.md`).

### Plan 004. Stagger the reflection lines (M2). Severity LOW, additive
File `warm-up-dialog.tsx:22-27`. Give each noticed `<li>` the existing `starting:opacity-0` with `transition-opacity spring-effects-default` and a per-item `transition-delay` of at most three items' worth, via inline style. No height or position animation. Under reduced motion drop the delay. Diff in step 4.

## Order and dependencies
001, then 002, then 003 and 004 (independent of each other). Only 003 and 004 touch the same file as nothing else; 002 touches rounds-game.tsx, as does 003, so do 002 before 003.
