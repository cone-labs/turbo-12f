# 009 — Give the chat's jump-to-latest button a fast ease-out exit

- **Status**: DONE
- **Commit**: c66bb37f
- **Severity**: LOW
- **Category**: Easing & duration
- **Estimated scope**: 1 file, 1 class string
- **Depends on**: 001 (uses `--motion-duration-panel`, `--motion-duration-popover`, `--motion-ease-out`)

## Problem

The jump-to-latest button in chat surfaces (`optics/ai-elements/chat.tsx`, used by Ask why / Observer chats) exits with a 400ms **ease-in** curve:

```tsx
// internal/ui/web/src/components/optics/message-scroller.tsx:109 — current (full string)
"absolute inset-s-1/2 -translate-x-1/2 border-border bg-background text-foreground transition-[translate,scale,opacity] duration-200 hover:bg-muted hover:text-foreground data-[active=false]:pointer-events-none data-[active=false]:scale-95 data-[active=false]:opacity-0 data-[active=false]:duration-400 data-[active=false]:ease-[cubic-bezier(0.7,0,0.84,0)] data-[active=true]:translate-y-0 data-[active=true]:scale-100 data-[active=true]:opacity-100 data-[active=true]:ease-[cubic-bezier(0.23,1,0.32,1)] data-[direction=end]:bottom-4 data-[direction=end]:data-[active=false]:translate-y-full data-[direction=start]:top-4 data-[direction=start]:data-[active=false]:-translate-y-full rtl:translate-x-1/2 data-[direction=start]:[&_svg]:rotate-180",
```

`cubic-bezier(0.7,0,0.84,0)` (easeInExpo) barely moves for the first ~200ms. After the user reaches the bottom, the button hangs there visibly before dropping away. Ease-in on UI delays the very moment the eye is on, and 400ms is over the 300ms UI budget. The entry curve is already the right one (`0.23,1,0.32,1`), but it is a literal.

## Target

```
enter: 200ms cubic-bezier(0.23, 1, 0.32, 1)   → duration-(--motion-duration-panel) ease-(--motion-ease-out)
exit:  150ms cubic-bezier(0.23, 1, 0.32, 1)   → data-[active=false]:duration-(--motion-duration-popover), same curve
```

## Repo conventions to follow

- Tokens from plan 001 (`--motion-ease-out` is exactly `cubic-bezier(0.23, 1, 0.32, 1)`).

## Steps

1. `internal/ui/web/src/components/optics/message-scroller.tsx:109`, in that one string:
   - replace `duration-200` with `duration-(--motion-duration-panel) ease-(--motion-ease-out)`;
   - replace `data-[active=false]:duration-400` with `data-[active=false]:duration-(--motion-duration-popover)`;
   - delete `data-[active=false]:ease-[cubic-bezier(0.7,0,0.84,0)]`;
   - delete `data-[active=true]:ease-[cubic-bezier(0.23,1,0.32,1)]`.
   Every other class stays, in the same order.

## Boundaries

- Do NOT change translate/scale/opacity values, positioning or the RTL rule.
- Do NOT touch other parts of `message-scroller.tsx` or `ai-elements/chat.tsx`.
- If a step doesn't match the code you find (drift since c66bb37f), STOP and report instead of improvising.

## Verification

- **Mechanical** (from `internal/ui/web`): `bun run typecheck`; `rg "cubic-bezier" src/components/optics/message-scroller.tsx` returns nothing.
- **Feel check**: `scripts/dev.sh`, sign in as `dev@local.test` / `dev-pass-1234`, open conversation `r-20261201-090000-0003`, open Ask why and send enough messages to scroll (or open an existing long chat).
  - Scroll up: the jump button rises in quickly (200ms).
  - Scroll back to the bottom: the button leaves immediately and is gone within 150ms, with no hang.
  - Scroll up and down rapidly across the threshold. The button reverses mid-flight without restarting.
  - DevTools → Animations at 10%: exit is 150ms with `cubic-bezier(0.23, 1, 0.32, 1)`.
- **Done when**: the string contains no literal `cubic-bezier`/`duration-400`, and the exit feels immediate.
