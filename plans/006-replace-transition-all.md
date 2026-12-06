# 006 — Replace every `transition-all` with the properties that actually change

- **Status**: TODO
- **Commit**: c66bb37f
- **Severity**: LOW
- **Category**: Performance
- **Estimated scope**: 7 files, 9 class edits
- **Depends on**: 001 only for step 8 (`--motion-ease-out`)

## Problem

`transition-all` transitions every property that changes, including layout, filter and anything a future class adds, often off the compositor. Each of these only means to fade, scale or recolour:

| Location | Current fragment | What actually changes |
| --- | --- | --- |
| `internal/ui/web/src/components/optics/dialog.tsx:148` (backdrop) | `fixed inset-0 bg-black/32 backdrop-blur-sm z-50 transition-all duration-150 data-ending-style:opacity-0 data-starting-style:opacity-0 …` | opacity |
| `internal/ui/web/src/components/optics/sheet.tsx:56` (backdrop) | `fixed inset-0 bg-black/32 backdrop-blur-sm z-50 transition-all duration-150 data-ending-style:opacity-0 data-starting-style:opacity-0 …` | opacity |
| `internal/ui/web/src/components/optics/alert-dialog.tsx:36` (backdrop) | `fixed inset-0 z-50 bg-black/32 backdrop-blur-sm transition-all duration-150 data-ending-style:opacity-0 data-starting-style:opacity-0` | opacity |
| `internal/ui/web/src/components/optics/alert-dialog.tsx:67` (popup) | `… shadow-lg duration-200 sm:max-w-lg transition-all data-ending-style:opacity-0 data-starting-style:opacity-0 data-ending-style:scale-95 data-starting-style:scale-95` | opacity, scale |
| `internal/ui/web/src/components/optics/badge.tsx:8` | `… font-medium transition-all has-data-[icon=inline-end]:pr-1.5 … aria-invalid:border-destructive transition-colors overflow-hidden group/badge` | colours (the string has both `transition-all` and `transition-colors`) |
| `internal/ui/web/src/components/optics/switch.tsx:21` (root) | `… peer group/switch relative inline-flex items-center transition-all outline-none …` | background, border colour, ring shadow |
| `internal/ui/web/src/components/optics/sidebar.tsx:268` (rail) | `hover:after:bg-sidebar-border absolute inset-y-0 z-20 hidden w-4 -translate-x-1/2 transition-all ease-linear …` | translate (offExamples mode), background |

And one that animates layout on a surface that changes while you scroll:

```tsx
// internal/ui/web/src/pages/conversation.tsx:249-255 — current (message-position dot; `current` changes as you scroll the conversation)
<span
  aria-hidden
  className={cn(
    "rounded-full transition-all",
    current ? "bg-foreground size-2" : "bg-muted-foreground/40 group-hover/dot:bg-muted-foreground size-1.5",
  )}
/>
```

Here `size-1.5` → `size-2` animates `width`/`height`, which re-lays out the dot column on every scroll step. Scaling the dot does the same thing visually on the compositor.

## Target

Explicit property lists. Durations and curves stay as they are, except the conversation dot, which gets the strong ease-out.

## Repo conventions to follow

- The arbitrary list form `transition-[opacity,scale]` is already used in this repo (e.g. `optics/message-scroller.tsx:109` `transition-[translate,scale,opacity]`).
- A bare `transition-[…]` / `transition-opacity` utility keeps Tailwind's default duration (150ms) and curve, exactly as `transition-all` did, so behaviour is unchanged apart from the property list.

## Steps

1. `optics/dialog.tsx:148`: `transition-all` → `transition-opacity`.
2. `optics/sheet.tsx:56`: `transition-all` → `transition-opacity`.
3. `optics/alert-dialog.tsx:36`: `transition-all` → `transition-opacity`.
4. `optics/alert-dialog.tsx:67`: `transition-all` → `transition-[opacity,scale]`.
5. `optics/badge.tsx:8`: delete the token `transition-all ` (keep the later `transition-colors`).
6. `optics/switch.tsx:21`: `transition-all` → `transition-[color,background-color,border-color,box-shadow]`. (The thumb at line 29 already uses `transition-transform`, which in Tailwind v4 covers `translate`. Leave it.)
7. `optics/sidebar.tsx:268`: `transition-all ease-linear` → `transition-[translate,background-color]`.
8. `pages/conversation.tsx:249-255`: replace the `className={cn(…)}` with:
   ```tsx
   className={cn(
     "size-2 rounded-full transition-[background-color,scale] duration-150 ease-(--motion-ease-out) motion-reduce:transition-none",
     current ? "bg-foreground" : "bg-muted-foreground/40 group-hover/dot:bg-muted-foreground scale-75",
   )}
   ```
   (`scale-75` × `size-2` (0.5rem) = 0.375rem = the old `size-1.5`.) Use `duration-150` literally. No token fits a 150ms colour/scale nudge, and the existing code uses Tailwind's default 150ms.

## Boundaries

- Do NOT change durations, opacity values, blur amounts or z-index.
- Do NOT touch other lines in `dialog.tsx` (plan 007) or `sidebar.tsx` (plan 005).
- Do NOT replace `transition-colors`, `transition-opacity`, `transition-transform` or `transition-shadow` anywhere. They are already explicit.
- If a step doesn't match the code you find (drift since c66bb37f), STOP and report instead of improvising.

## Verification

- **Mechanical** (from `internal/ui/web`): `bun run typecheck`; `bunx vp test run src/pages/conversation.test.tsx src/components/project-share-dialog.test.tsx` pass; `rg -n "transition-all" src` returns nothing.
- **Feel check**: `scripts/dev.sh`, sign in as `dev@local.test` / `dev-pass-1234`.
  - Open any dialog, alert dialog (e.g. a destructive confirm) and a sheet (open a board ticket). Backdrops fade exactly as before.
  - Toggle a Switch on a settings page. Colour change as before, thumb slides as before.
  - Open conversation `r-20261201-090000-0003` and scroll. The dot rail's current dot grows and darkens smoothly, and the dots beside it never shift position. In DevTools → Performance, scrolling shows no Layout entries attributed to the dot rail.
- **Done when**: no `transition-all` remains under `internal/ui/web/src`, and the conversation dot uses `scale-75` rather than a size change.
