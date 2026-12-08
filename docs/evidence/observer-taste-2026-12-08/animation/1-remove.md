# 1. Animations to remove (Observer page and warm-ups only)

Method: grep for transition, animate-, keyframes, motion, duration, animation across the in-scope files under `internal/ui/web/src`. `observer.tsx`, `trait-radar.tsx`, `evidence-heat.tsx`, `warm-ups.tsx`, `mini-screen.tsx`, `observer-history.tsx` have no motion at all (grep empty). No motion library, no `@keyframes`, no `AnimatePresence` in scope. Every motion is a Tailwind transition on a spring token, or one `animate-ping`. Nothing applied; proposals only. Not verified in the browser; feel needs a human.

## Part 1: Removed / reduced (proposed)

| # | Location | Was | Verdict | Deciding branch |
|---|---|---|---|---|
| 1 | `components/observer-shared.tsx:102` | `animate-ping` (infinite) ring on the status dot while an entry is "deciding" | Reduce: delete the ping, keep the info-coloured dot (line 104). Human check first: only do it if the dot alone reads as "working" | Infinite loop on a persistent element; the dot colour already carries the state |
| 2 | `warm-up/rounds-game.tsx:72` | Fade-in of the free-text step (`transition-opacity ... starting:opacity-0`) directly after a round fade | Delete (remove `transition-opacity spring-effects-default starting:opacity-0`). Hazard: `starting:opacity-0` is the hidden start state, remove it with the transition | Same purpose as the round fade at line 62; the step swap is the same container change, so the second fade is repeat decoration |

Hazards: #1 none (no `animationend` handlers; `motion-reduce:hidden` goes with it). #2 none (no transitionend listeners found in scope).

## Part 2: Kept

- `rounds-game.tsx:62` round fade (`starting:opacity-0`, effects-default): **Kept: stops the prompt and options swapping in a single frame; opacity only; a few times per game.**
- `warm-up-dialog.tsx:16` "What I noticed" fade: **Kept: rare reveal moment.**
- `balloons-game.tsx:76` pump scale and pop (scale-150 plus fade, spatial-default, `motion-reduce:transition-none`): **Kept: it is the game's feedback; the balloon size is the state.**
- `portrait.tsx:52`, `observer-shared.tsx:143` caret rotate (spatial-fast): **Kept: state indication on disclosure.**
- `rounds-game.tsx:21`, `pick-game.tsx:64` press/selected colour (effects-fast) and `rounds-game.tsx:58` progress segment colour: **Kept: press feedback; colour only; cheap.**

Kept but badly built, for `/improve-animations`:
- `balloons-game.tsx:76-79`: the pump scale is an inline `style transform` while the pop is a class `scale-150`, on one `transition-[transform,opacity]`. Unpop reset between balloons likely snaps or springs from 150 (not verified). Also `starting:` fade-ins at rounds-game.tsx:62,72 and warm-up-dialog.tsx:16 have no `motion-reduce:` guard (not verified whether the spring tokens already handle reduced motion; check `index.css`).
- `observer-shared.tsx:102` uses `animate-ping`, a stock Tailwind keyframe (scale plus opacity), not a spring token. It is transform and opacity only, but it is the only non-token motion in scope.

## Part 3: Cleanup and verdict

Orphans if both changes land: only the `toneClasses.info.dot` ping span and its `motion-reduce:hidden`; no keyframes, imports or wrappers to remove. No dependency to drop.

This surface is already restrained: ten motions, all transform, opacity or colour, all on tokens, mostly on rare moments. Little to remove. The one real finding is the permanent ping on live entries. The Observer page can show many entries, and a pulsing ring on each deciding entry draws the eye in a list people scan. Needs a human on a real screen to judge whether the dot alone is readable.
