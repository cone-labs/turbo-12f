# 004 — Move popovers, menus, selects and tooltips from keyframes to interruptible transitions

- **Status**: TODO
- **Commit**: c66bb37f
- **Severity**: MEDIUM
- **Category**: Interruptibility / Easing & duration
- **Estimated scope**: 4 files, 5 class strings
- **Depends on**: 001 (uses `--motion-duration-popover`, `--motion-duration-tooltip`, `--motion-ease-out`)

## Problem

Every floating popup animates with tw-animate-css **keyframes** (`animate-in` / `animate-out`). tw-animate's keyframe shorthand is `animation: enter var(--tw-animation-duration, var(--tw-duration, .15s)) var(--tw-ease, ease) …` (`node_modules/tw-animate-css/dist/tw-animate.css`), so these run at 100ms with the bare `ease` curve:

```tsx
// internal/ui/web/src/components/optics/popover.tsx:66 — current (motion fragment)
"bg-popover text-popover-foreground data-open:animate-in data-closed:animate-out data-closed:fade-out-0 data-open:fade-in-0 data-closed:zoom-out-95 data-open:zoom-in-95 data-[side=bottom]:slide-in-from-top-2 data-[side=left]:slide-in-from-right-2 data-[side=right]:slide-in-from-left-2 data-[side=top]:slide-in-from-bottom-2 ring-foreground/10 flex flex-col gap-4 rounded-lg p-2.5 text-xs shadow-md ring-1 duration-100 z-50 w-72 origin-(--transform-origin) outline-hidden",
```

The same motion classes appear in `optics/dropdown-menu.tsx:61` (menu popup), `optics/dropdown-menu.tsx:160` (sub-menu), and `optics/select.tsx:111`. The tooltip:

```tsx
// internal/ui/web/src/components/optics/tooltip.tsx:298-302 — current
className={cn(
  "data-open:animate-in data-open:fade-in-0 data-[state=delayed-open]:animate-in data-[state=delayed-open]:fade-in-0 data-closed:animate-out data-closed:fade-out-0 rounded-md px-3 py-1.5 text-xs **:data-[slot=kbd]:rounded-md bg-background text-foreground dark:bg-sidebar z-50 w-fit",
  buttonVariants({ variant, size: "default", animation: "none" }),
  "h-auto max-h-[min(24rem,calc(100dvh-2rem))] max-w-[min(20rem,calc(100vw-1.5rem))] overflow-y-auto text-left whitespace-normal [overflow-wrap:anywhere]",
  className,
)}
```

Why this matters:

1. **Not interruptible.** Reopening a menu while it is closing restarts the enter keyframe from opacity 0 / 95%, which is a visible blink. Transitions retarget from wherever the popup currently is.
2. **Weak curve.** Bare `ease` on an entrance. Menus should start fast with the strong ease-out.
3. **Tooltips animate even when they should be instant.** `DESIGN.md:104` says "Neighbouring tooltips open at once after the first". Base UI does skip the delay and marks the popup `data-instant` (`node_modules/@base-ui/react/tooltip/popup/TooltipPopupDataAttributes.d.ts:28-31`: "Present if animations should be instant"), but the fade keyframe still plays on every one.
4. **Repo rule.** `DESIGN.md:125`: "enter and exit with `@starting-style`". Base UI's `data-starting-style` / `data-ending-style` attributes are that mechanism for its popups.
5. `data-[state=delayed-open]` is a Radix attribute. Base UI never sets it, so it is dead code.

## Target

Menus, popover, select (scale from the trigger via the existing `origin-(--transform-origin)`):

```
transition-[opacity,scale] duration-(--motion-duration-popover) ease-(--motion-ease-out)
data-starting-style:opacity-0 data-starting-style:scale-95 data-ending-style:opacity-0 data-ending-style:scale-95
```
That is 150ms, `cubic-bezier(0.23, 1, 0.32, 1)`, from `scale(0.95)` + `opacity: 0`.

Select additionally: `data-[side=none]:transition-none`. When Base UI aligns the list over the trigger (`alignItemWithTrigger`) it sets `data-side="none"`, and Base UI's own docs disable the scale there because the list should appear in place.

Tooltip (opacity only; skip the animation when Base UI says instant):

```
transition-opacity duration-(--motion-duration-tooltip) ease-(--motion-ease-out)
data-starting-style:opacity-0 data-ending-style:opacity-0 data-instant:transition-none
```
That is 125ms.

Reduced motion is already handled globally. `internal/ui/web/src/index.css:203-206` sets `scale: none; translate: none` on `[data-starting-style]`/`[data-ending-style]` under `prefers-reduced-motion: reduce`, so the result is a pure fade.

## Repo conventions to follow

- Exemplar of the Base UI transition pattern already in this repo: `internal/ui/web/src/components/optics/alert-dialog.tsx:67` (`data-ending-style:opacity-0 data-starting-style:opacity-0 data-ending-style:scale-95 data-starting-style:scale-95`).
- Tokens from plan 001, used as `duration-(--…)` / `ease-(--…)`.
- Keep `origin-(--transform-origin)` exactly where it is.

## Steps

1. `internal/ui/web/src/components/optics/popover.tsx:66`: delete these classes: `data-open:animate-in data-closed:animate-out data-closed:fade-out-0 data-open:fade-in-0 data-closed:zoom-out-95 data-open:zoom-in-95 data-[side=bottom]:slide-in-from-top-2 data-[side=left]:slide-in-from-right-2 data-[side=right]:slide-in-from-left-2 data-[side=top]:slide-in-from-bottom-2` and `duration-100`. Then prepend `transition-[opacity,scale] duration-(--motion-duration-popover) ease-(--motion-ease-out) data-starting-style:opacity-0 data-starting-style:scale-95 data-ending-style:opacity-0 data-ending-style:scale-95 ` to the string. Every other class stays.
2. `internal/ui/web/src/components/optics/dropdown-menu.tsx:61`: the identical edit as step 1.
3. `internal/ui/web/src/components/optics/dropdown-menu.tsx:160` (sub-content, which renders `DropdownMenuContent` and so inherits step 2): only delete the same animate/fade/zoom/slide classes and `duration-100`. Add nothing.
4. `internal/ui/web/src/components/optics/select.tsx:111`: the identical edit as step 1, and also prepend `data-[side=none]:transition-none `.
5. `internal/ui/web/src/components/optics/tooltip.tsx:299`: delete `data-open:animate-in data-open:fade-in-0 data-[state=delayed-open]:animate-in data-[state=delayed-open]:fade-in-0 data-closed:animate-out data-closed:fade-out-0 ` from the first string. Then insert a new argument **after** the `buttonVariants(…)` line (so a variant's own `duration-*`/`transition-*` cannot override it through tailwind-merge):
   ```tsx
   "transition-opacity duration-(--motion-duration-tooltip) ease-(--motion-ease-out) data-starting-style:opacity-0 data-ending-style:opacity-0 data-instant:transition-none",
   ```
   The `cn(...)` call then has five arguments in this order: base string, `buttonVariants(...)`, the new motion string, the size string, `className`.

## Boundaries

- Do NOT touch `TOOLTIP_DELAY`, the provider, or tooltip touch/long-press logic.
- Do NOT change `origin-(--transform-origin)`, positioning props, sizes or colours.
- Do NOT touch `optics/drawer.tsx`, `optics/dialog.tsx`, `optics/sheet.tsx`, `optics/command.tsx`.
- Do NOT remove the `tw-animate-css` import. Other components (panel stage, bubbles, drawer) still use it.
- If a step doesn't match the code you find (drift since c66bb37f), STOP and report instead of improvising.

## Verification

- **Mechanical** (from `internal/ui/web`): `bun run typecheck`; `bunx vp test run src/components/usage-popover.test.tsx src/components/app-shell.test.tsx` pass; `rg "animate-in|animate-out|delayed-open" src/components/optics/{popover,dropdown-menu,select,tooltip}.tsx` returns nothing.
- **Feel check**: `scripts/dev.sh`, sign in as `dev@local.test` / `dev-pass-1234`.
  - Open the user menu (sidebar footer) and a conversation row's "…" menu. Each scales from the trigger corner, not the centre, and is fully readable almost immediately.
  - Click the same menu trigger rapidly (open, close, open within ~100ms). The menu never blinks back to transparent. It reverses from where it is.
  - Hover one icon button in a toolbar, wait for its tooltip, then slide across its neighbours. The first tooltip fades in (125ms), and the neighbours appear with **no** fade. Tab with the keyboard onto a tooltip trigger: no fade either (`data-instant="focus"`).
  - Open a Select whose list overlays the trigger (`alignItemWithTrigger`). It appears in place with no scale.
  - DevTools → Animations at 10%: menu entries show a `transition` on `opacity, scale`, 150ms, `cubic-bezier(0.23, 1, 0.32, 1)`, and no `enter`/`exit` keyframes.
  - Rendering → `prefers-reduced-motion: reduce`: menus fade with no scale.
- **Done when**: the four files contain no tw-animate keyframe classes, and the instant-tooltip behaviour above is observed.
