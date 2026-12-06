# 001 — Add shared motion tokens and move the sheet and panel stage onto them

- **Status**: DONE
- **Commit**: c66bb37f
- **Severity**: LOW (foundation: plans 002–009 use these tokens)
- **Category**: Cohesion & tokens
- **Estimated scope**: 6 files, ~40 lines

## Problem

`DESIGN.md:120` says: "no literal colour, size or duration in a component". The factory UI has no motion tokens at all (`design/tokens/tokens.css` defines no `--ease-*`/`--duration-*`). Every component types its own curve, and they almost match:

```tsx
// internal/ui/web/src/components/optics/sheet.tsx:74, 79, 84, 89 — fragment of each side's popup string, current
"... duration-300 ease-[cubic-bezier(0.215,0.61,0.355,1)] ..."
```

```tsx
// internal/ui/web/src/components/shell/panel-stage.tsx:5 and :28 — current
const SLIDE_MS = 190
const motion = "[animation-duration:190ms] [animation-timing-function:cubic-bezier(0,0,0.2,1)] [animation-fill-mode:both] motion-reduce:animate-none"
```

Others: `optics/button.tsx:50` `cubic-bezier(0.4,0,0.2,1)`, `optics/message-scroller.tsx:109` `cubic-bezier(0.7,0,0.84,0)` / `cubic-bezier(0.23,1,0.32,1)`, and 28 presets in `optics/dialog.tsx:70-99`. Plans 003, 007 and 009 fix those. This plan adds the tokens and moves the two surfaces that no other plan covers: the sheet and the sidebar panel stage. Both currently use weak curves (`easeOutCubic`, Tailwind's `ease-out`) for motion the user watches.

## Target

Add these tokens, theme-independent, to `design/tokens/tokens.css`:

```css
/* Motion (DESIGN.md §8 Motion). Curves: strong ease-out for anything entering or responding, strong ease-in-out
   for things that move on screen, iOS drawer curve for sheets. */
:root {
  --motion-ease-out: cubic-bezier(0.23, 1, 0.32, 1);
  --motion-ease-in-out: cubic-bezier(0.77, 0, 0.175, 1);
  --motion-ease-drawer: cubic-bezier(0.32, 0.72, 0, 1);
  --motion-duration-press: 160ms;
  --motion-duration-tooltip: 125ms;
  --motion-duration-popover: 150ms;
  --motion-duration-panel: 200ms;
  --motion-duration-move: 300ms;
  --motion-duration-overlay: 300ms;
}
```

Components use them through Tailwind v4's CSS-variable shorthand: `duration-(--motion-duration-popover)` and `ease-(--motion-ease-out)`. Do NOT add them to `@theme`. Redefining Tailwind's own `--ease-out` would silently change every existing `ease-out` class.

Sheet popup (all four sides): `duration-(--motion-duration-overlay) ease-(--motion-ease-drawer)`.

Panel stage: `SLIDE_MS = 200`, `[animation-duration:var(--motion-duration-panel)] [animation-timing-function:var(--motion-ease-out)]`.

## Repo conventions to follow

- Tokens go into `design/tokens/` in **three** files (css, json, ts) plus a line in `DESIGN.md` (`.claude/skills/factory-ui/SKILL.md`: "Every new colour, size or token goes into `design/tokens/` (css, json, ts) and `DESIGN.md`, never one component"). `tokens.go` is the CLI palette only, so leave it alone.
- `internal/ui/web/src/index.css:5` already imports `design/tokens/tokens.css`, so the variables exist at runtime with no extra wiring.
- Exemplar for the json shape: `design/tokens/tokens.json:153-156` (`"radius": { "base": { "$value": "0.625rem", "$type": "dimension" }, … }`).
- Exemplar for the ts shape: `design/tokens/tokens.ts:53-58` (`signature: { … radiusBaseRem: 0.625 }`).

## Steps

1. `design/tokens/tokens.css`: insert the whole `:root { --motion-… }` block from **Target** (with its comment) on its own, directly above the existing `:root {` block whose first line is `accent-color: var(--primary);` (currently line 227).
2. `design/tokens/tokens.json`: after the `"radius": { … },` object (lines 153-156), add:
   ```json
   "motion": {
     "easeOut": { "$value": [0.23, 1, 0.32, 1], "$type": "cubicBezier", "$description": "Entering, exiting, press and popover responses" },
     "easeInOut": { "$value": [0.77, 0, 0.175, 1], "$type": "cubicBezier", "$description": "Things that move on screen: sidebar width, diagram camera" },
     "easeDrawer": { "$value": [0.32, 0.72, 0, 1], "$type": "cubicBezier", "$description": "Sheets and drawers" },
     "durationPress": { "$value": "160ms", "$type": "duration" },
     "durationTooltip": { "$value": "125ms", "$type": "duration" },
     "durationPopover": { "$value": "150ms", "$type": "duration" },
     "durationPanel": { "$value": "200ms", "$type": "duration" },
     "durationMove": { "$value": "300ms", "$type": "duration" },
     "durationOverlay": { "$value": "300ms", "$type": "duration" }
   },
   ```
   Keep the file valid JSON (trailing comma after `radius`'s closing brace, none after `motion`'s if it were last; here `signature` follows, so `motion` keeps its trailing comma).
3. `design/tokens/tokens.ts`: inside `turboTokens`, after the `signature: { … },` object (ends line 58), add:
   ```ts
     motion: {
       easeOut: [0.23, 1, 0.32, 1],
       easeInOut: [0.77, 0, 0.175, 1],
       easeDrawer: [0.32, 0.72, 0, 1],
       durationMs: { press: 160, tooltip: 125, popover: 150, panel: 200, move: 300, overlay: 300 },
     },
   ```
4. `DESIGN.md` §8, the `- **Motion:**` bullet (line 125): append this sentence to the end of the bullet: `Curves and durations are the `--motion-*` tokens in `tokens.css` (`ease-(--motion-ease-out)`, `duration-(--motion-duration-popover)`); never a literal `cubic-bezier` or millisecond value in a component.`
5. `internal/ui/web/src/components/optics/sheet.tsx` lines 74, 79, 84, 89: in each of the four `popup:` strings replace exactly `duration-300 ease-[cubic-bezier(0.215,0.61,0.355,1)]` with `duration-(--motion-duration-overlay) ease-(--motion-ease-drawer)`. Leave the rest of each string unchanged.
6. `internal/ui/web/src/components/shell/panel-stage.tsx`:
   - line 5: `const SLIDE_MS = 190` → `const SLIDE_MS = 200` (the cleanup timer at line 47 must outlast the animation, and the token is 200ms)
   - line 28 becomes:
     ```ts
     const motion = "[animation-duration:var(--motion-duration-panel)] [animation-timing-function:var(--motion-ease-out)] [animation-fill-mode:both] motion-reduce:animate-none"
     ```

## Boundaries

- Do NOT touch `optics/button.tsx`, `optics/dialog.tsx`, `optics/message-scroller.tsx`, popups, tooltip, sidebar or diagram files. Other plans own them.
- Do NOT add the tokens to `@theme` in `index.css`, and do NOT override Tailwind's built-in `--ease-*`.
- Do NOT edit `design/tokens/tokens.go`.
- Do NOT change markup or structure.
- If a step doesn't match the code you find (drift since c66bb37f), STOP and report instead of improvising.

## Verification

- **Mechanical** (from `internal/ui/web`): `bun run typecheck` passes; `bun run lint` passes; `node -e "JSON.parse(require('fs').readFileSync('../../../design/tokens/tokens.json','utf8'))"` exits 0.
- **Feel check**: run `scripts/dev.sh` and sign in at `http://127.0.0.1:5198/signin` as `dev@local.test` / `dev-pass-1234`.
  - Open a kanban ticket (Board page → click a card; it opens `ticket-sheet`). The sheet should arrive fast and settle softly, with no linear-feeling glide at the end.
  - In the sidebar, drill into a project and back. The forward panel should snap in quickly and settle, not crawl for its last third.
  - In DevTools → Animations, set playback to 10%. On the sheet, confirm the timing function reads `cubic-bezier(0.32, 0.72, 0, 1)` and the duration reads 300ms. On the panel stage, confirm `cubic-bezier(0.23, 1, 0.32, 1)` and 200ms.
  - Elements panel → `:root` computed styles list all nine `--motion-*` variables.
- **Done when**: the three token files and DESIGN.md contain the motion tokens, and `rg "cubic-bezier\(0.215,0.61,0.355,1\)|cubic-bezier\(0,0,0.2,1\)" internal/ui/web/src/components/optics/sheet.tsx internal/ui/web/src/components/shell/panel-stage.tsx` returns nothing.
