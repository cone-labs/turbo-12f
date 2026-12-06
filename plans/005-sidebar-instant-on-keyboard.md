# 005 — Collapse the sidebar instantly on Cmd/Ctrl+B; ease it properly on click

- **Status**: DONE
- **Commit**: c66bb37f
- **Severity**: MEDIUM
- **Category**: Purpose & frequency / Easing & duration / Performance
- **Estimated scope**: 1 file, ~20 lines
- **Depends on**: 001 (uses `--motion-duration-panel`, `--motion-ease-in-out`)

## Problem

The desktop sidebar (`<Sidebar collapsible="icon">` in `internal/ui/web/src/components/app-sidebar.tsx:230`) toggles from a keyboard shortcut:

```tsx
// internal/ui/web/src/components/optics/sidebar.tsx:83-89 — current
React.useEffect(() => {
	const handleKeyDown = (event: KeyboardEvent) => {
		if (event.key === SIDEBAR_KEYBOARD_SHORTCUT && (event.metaKey || event.ctrlKey)) {
			event.preventDefault();
			toggleSidebar();
		}
	};
```

Every toggle, including the keyboard one, animates layout properties linearly:

```tsx
// sidebar.tsx:191 (sidebar-gap) — current fragment
"transition-[width] duration-200 ease-linear relative w-(--sidebar-width) bg-transparent",
// sidebar.tsx:202 (sidebar-container) — current fragment
"fixed inset-y-0 z-10 h-svh w-(--sidebar-width) transition-[left,right,width] duration-200 ease-linear",
// sidebar.tsx:374 (group label) — current fragment
"... transition-[margin,opacity] duration-200 ease-linear group-data-[collapsible=icon]:-mt-8 group-data-[collapsible=icon]:opacity-0 ..."
// sidebar.tsx:446 (sidebarMenuButtonVariants base) — current fragment
"... text-left text-xs transition-[width,height,padding] group-has-data-[sidebar=menu-action]/menu-item:pr-8 ..."
```

Why it matters:

1. **Keyboard actions should not animate.** A shortcut is a decision already made, and a 200ms slide on every Cmd+B is pure delay.
2. **`ease-linear` on moving UI.** It starts and stops abruptly. On-screen movement should be ease-in-out.
3. **Cost.** The gap's width drives `#main`'s width, so every frame re-lays out the whole page and re-evaluates every `@container/main` query (page grids use `@xl/main:`…`@5xl/main:`). That is about 12 full relayouts per toggle. It also drags the factory diagram's camera re-fit along with it (see plan 002).
4. Menu buttons transition `width,height,padding` at Tailwind's default 150ms while the container takes 200ms, so the two drift apart.
5. No reduced-motion handling on any of these width/position changes.

The width animation itself stays for pointer toggles: rebuilding the sidebar on transforms is out of scope.

## Target

- Cmd/Ctrl+B: the sidebar snaps to its new width with no transition.
- Rail / trigger / "Expand sidebar" clicks: `duration-(--motion-duration-panel) ease-(--motion-ease-in-out)` (200ms, `cubic-bezier(0.77, 0, 0.175, 1)`) on gap, container, group label and menu buttons, all in lockstep.
- `prefers-reduced-motion: reduce`: no width/position transition at all.

Mechanism: the provider keeps `instant: boolean` in context. The keyboard handler sets it `true`. `toggleSidebar` (used by every pointer control) sets it `false`. `<Sidebar>` renders `data-instant` on its root `group` div, and children use `group-data-[instant]:transition-none`.

## Repo conventions to follow

- Context shape: `SidebarContextProps` at `sidebar.tsx:26-34`, memoised `contextValue` at `sidebar.tsx:95-107`. Add the field the same way.
- The root `<div className="group peer …" data-state=… data-collapsible=…>` (around `sidebar.tsx:180-187`) already drives children through `group-data-[collapsible=icon]:`. Use the same `group-data-[…]` idiom.
- Tokens from plan 001.

## Steps

1. `sidebar.tsx:26-34`: add `instant: boolean;` to `SidebarContextProps` (after `toggleSidebar: () => void;`).
2. In `SidebarProvider`, after `const [_open, _setOpen] = React.useState(defaultOpen);` (line 63), add:
   ```tsx
   const [instant, setInstant] = React.useState(false);
   ```
3. Replace `toggleSidebar` (lines 79-81) with:
   ```tsx
   const toggleSidebar = React.useCallback(() => {
   	setInstant(false);
   	return isMobile ? setOpenMobile((open) => !open) : setOpen((open) => !open);
   }, [isMobile, setOpen, setOpenMobile]);
   ```
4. In `handleKeyDown` (lines 84-89), replace `toggleSidebar();` with:
   ```tsx
   toggleSidebar();
   setInstant(true);
   ```
   Both run in one event, so React batches them and the render sees `instant === true`.
5. Add `instant,` to the `contextValue` object (after `toggleSidebar,`) and `instant` to its dependency array (line 106).
6. In `Sidebar` (line 145): `const { isMobile, state, openMobile, setOpenMobile, instant } = useSidebar();`
7. On the root desktop `<div className={cn("group peer text-sidebar-foreground", …)}` (around line 181), add the attribute `data-instant={instant ? "" : undefined}` next to `data-state={state}`.
8. Line 191 (gap): replace `transition-[width] duration-200 ease-linear` with `transition-[width] duration-(--motion-duration-panel) ease-(--motion-ease-in-out) group-data-[instant]:transition-none motion-reduce:transition-none`.
9. Line 202 (container): replace `transition-[left,right,width] duration-200 ease-linear` with `transition-[left,right,width] duration-(--motion-duration-panel) ease-(--motion-ease-in-out) group-data-[instant]:transition-none motion-reduce:transition-none`.
10. Line 374 (group label): replace `transition-[margin,opacity] duration-200 ease-linear` with `transition-[margin,opacity] duration-(--motion-duration-panel) ease-(--motion-ease-in-out) group-data-[instant]:transition-none motion-reduce:transition-none`.
11. Line 446 (`sidebarMenuButtonVariants` base string): replace `transition-[width,height,padding]` with `transition-[width,height,padding] duration-(--motion-duration-panel) ease-(--motion-ease-in-out) group-data-[instant]:transition-none motion-reduce:transition-none`.

## Boundaries

- Do NOT change the mobile path (the `Drawer` branch), widths, the cookie, `SIDEBAR_KEYBOARD_SHORTCUT`, or `collapsible` modes.
- Do NOT touch `SidebarRail`'s `transition-all` at line 268. Plan 006 owns it.
- Do NOT convert the width animation to transforms or restructure markup.
- If a step doesn't match the code you find (drift since c66bb37f), STOP and report instead of improvising.

## Verification

- **Mechanical** (from `internal/ui/web`): `bun run typecheck`; `bunx vp test run src/components/app-shell.test.tsx` passes.
- **Feel check**: `scripts/dev.sh`, sign in as `dev@local.test` / `dev-pass-1234`, desktop width ≥ 1024px, open conversation `r-20261201-090000-0003`.
  - Press Cmd+B (Ctrl+B on Linux/Windows) repeatedly. The sidebar flips between full and icon width instantly, with no slide.
  - Click the sidebar rail / collapse button. It now glides (200ms) with a soft start and soft stop, and labels and menu buttons move in lockstep with the panel edge.
  - Press Cmd+B, then click the rail. The click animates again (the instant flag resets).
  - DevTools → Animations at 10% on a click toggle: the width transition reads 200ms `cubic-bezier(0.77, 0, 0.175, 1)`. Performance panel: a Cmd+B toggle shows one layout, not ~12.
  - If the strong ease-in-out feels slow to start on click, note it in the PR. Do not change the curve.
  - Rendering → `prefers-reduced-motion: reduce`: click toggles also snap.
- **Done when**: `rg "ease-linear" internal/ui/web/src/components/optics/sidebar.tsx` matches only the rail (line ~268, owned by plan 006), and the keyboard/click behaviour above is observed.
