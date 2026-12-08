---
name: factory-ui
description: Use when changing the factory web UI (internal/ui/web): a page, tile, chart, status, tooltip, colour or copy, a redesign, or when asked to screenshot or check the UI.
---

# Factory web UI

React 19 + Tailwind v4 + Base UI components from the turbo-12f design system, `@cone-labs` (copied into
`src/components/cone-labs`; last taken: 0.3.1, current release 0.3.2), bun and `vp` (Vite+). Not Next.js.
The visual, interaction, spacing and layout rules live in `DESIGN.md` (tokens, §5 racing cues, §7 Interaction, §8 Web
Platform Baseline, §9 Spacing & Layout Composition), the information-design rules in `design/vercel-lessons.md`, and
shared card-vs-hairline rules in `design/mock-templates.md`. Read them before a redesign; this skill is how to apply them.
The design system's own site, `https://design.turbo-12f.ggff.net` (repo `~/Projects/turbo-12f-design`), documents the
same rules with live specimens: Foundations (`/foundations/colour|typography|spacing|motion|racing|web-platform|iconography`)
and Patterns (`/patterns/page-layout|page-widths|simple-detailed|urgent-first|action-next-to-info|information-design|empty-states|conversation-layout|sidebar-drill-in|mock-ui-templates`).
Where the two disagree, this repo's `DESIGN.md` and `design/tokens/` win for the factory UI; fix the other side.

## Steps

1. **See it first.** Screenshot the surface as it is today, every tile on its own (recipe under Verify). Name each
   complaint against a tile before touching code.
2. **Find the single source.** Every concept below has one home. Extend that home; a second palette, label map,
   status icon or tooltip wrapper is the bug this skill exists to prevent.
3. **Design by subtraction.** For each tile ask: does another tile already say this? Fold it in (requirements went
   into Release, spend into the Timeline, parts into Progress). A tile earns its place with a number or a decision
   nobody else shows.
4. **Edit, then check once.** From `internal/ui/web`: `bun run typecheck`, `bun run design` (the design-system rules:
   palette colours, hand-picked easing or duration, a spatial spring on a layout property, physical left/right, text
   under 12px, ...), then `bunx vp test run <the tests of every file you touched>`.
   Update assertions on renamed titles and copy in the same pass. `design-check: allow <reason>` opts one line out, only
   with a real reason.
5. **Prove it on screen** with the Verify recipe, on a conversation that has real lanes. Done = every tile you
   changed screenshotted and looked at, cursors checked on one tooltip trigger, one button and one disabled control.

## Single sources

| Concept | Home | Use |
|---|---|---|
| Page frame, header, section, loading & error | `src/components/page.tsx` | `PageBody` (pass `narrow` for `max-w-4xl` settings/reading pages), `PageHeader` (owns `.turbo-plum-divider`), `Section`, `PageSkeleton`, `ErrorState`, `Loaded`. |
| Team member and colour of a step or role | `src/lib/owners.ts` | `ownerOf(stepOrRoleOrName)` → `name`, `bg`, `text`, `fill`, `border`. Classic checks belong to QA, ship steps to DevOps, so one colour means one person in both flows. Colours are `--role-*` in `design/tokens/tokens.css`. A step's colour is a thin `border`, never a thick stripe. |
| Step label, icon, one-line description | `src/lib/steps.ts` | `stepInfo(id)`, `stepLabel(id)`; `StepLabel`/`StepHead` in `step-name.tsx`. The tooltip is the description only. |
| Step & item state | `src/components/status.tsx`, `src/components/project/standing.tsx` | `CellIcon` (done, running, sent back, stopped, not reached); `RunningMark` is the one running look, used by Progress and every grid. Part states: `StateChip`, `stateInfo`, `VerdictBadge`. Inline dot + word status: `DotWord` in `project/standing.tsx`. |
| Card, grids, metrics & controls | `src/components/ui-kit.tsx` | `Tile` (`title` 1-2 nouns, `meta` muted count, `to` chevron link, `info` toggletip via `InfoTip` only when a number needs a sentence), `BentoGrid`, `MetricRow` + `MetricCell` (tabs with `onSelect`, links with `to`, plain with `tip`), `StatTile`, `Chips` (one scrolling row), `SearchInput`, `ClampText`, `CopyButton`, `Meter`. |
| Ranked bar list & settings rows | `src/components/rank-row.tsx`, `src/components/account/settings-group.tsx` | `RankRow` for label-left / value-right lists with a faint share bar behind the row; `SettingsGroup` for hairline key/value settings bands. |
| Empty state | `src/components/empty-state.tsx` | `EmptyState({icon, title, description?, action?, variant, tone?, tip?, level?})` for every empty, no-match and all-clear state. `variant="page"` (default) for a whole page or tab, `card` inside a `Tile`/list/table, `inline` for one muted line in dense UI; one icon, one short title, at most one sentence, at most one action. `NoMatch` in `components/evidence/frame.tsx` is the filter-matched-nothing card. Never `<Empty>` by hand, never a bare muted `<p>`. |
| Tooltip | `Tip` / `Tooltip` in `cone-labs/tooltip.tsx` | One provider at the root, `TOOLTIP_DELAY` (150 ms). `TitleTip` (`src/components/title-tip.tsx`) for truncated text. A hand-drawn tooltip (the Gantt) waits the same delay and marks its trigger `data-slot="tooltip-trigger"`. Native `title=` only on iframes. |
| Cursor | `@layer base` in `src/index.css` | pointer, help, not-allowed, progress, wait are derived from the element. Components set only grab, zoom-in and resize. A disabled button with a reason uses `focusableWhenDisabled` so its tooltip still opens. |
| Page width | `@container/main` on `#main` in `app-shell.tsx` | Page grids, headers, gutters and stacked tables use `@xl/main:`…`@5xl/main:` (never `sm:`/`md:`/`lg:`/`xl:`): the sidebar takes 18rem, so the window is not the page. Viewport breakpoints stay only for the shell, dialogs and standalone auth/profile pages. A bare `grid` gets one `minmax(0,1fr)` track from `@layer base`, so a wide child can't widen the page. A table with long cells stacks its rows below `@2xl/main` (`@max-2xl/main:` + `data-label`, as in `components/team-metrics.tsx` / `pages/project/deployments.tsx`); a row of chips or tabs is `Chips`: one row that scrolls (`scroll-fade-x`), never wrapped. Check every page at 390 with Detailed on. |
| Racing cues | `kerb`, `kerb-danger`, `racing-line`, `track-dots`, `chequered` in `index.css` | One meaning each (`DESIGN.md` §5). The chequered tile is the goal: merged. The kerb runs without end and stops while the pointer or focus is on it or its row, under Pause animations and under reduced motion; it always sits beside a word or icon (forced colours erase gradients). |
| Motion | Springs in `src/lib/motion.ts`, `--motion-*` in `design/tokens/tokens.css`, `spring-*` utilities in `index.css` | Six Material 3 Expressive springs: `spatial` (position, size, shape; may overshoot) and `effects` (colour, opacity; never bounce) at `fast`, `default`, `slow`. CSS: `transition-transform spring-spatial-fast`; motion/react: `transition={spring("spatial-default", reduceMotion)}` with `useReducedMotion()`; WAAPI and timers: `springCss(name)`. A transition with no spring utility uses `effects-fast`. Layout properties (width, height, margin, top, grid tracks) take the **effects** spring of their speed, never a spatial one: move with `transform` instead. Never `ease-*`, `duration-*`, `cubic-bezier()` or `ease: [...]` (`bun run design` rejects them). Pause animations is `useMotionPause` in `cone-labs/motion-pause.tsx` (account menu and settings); `public/motion-init.js` applies the saved choice before paint and `motion.test.ts` keeps it equal to `motionPauseScript`. |

## Spacing & layout

- **Scale & rhythm (`DESIGN.md` §9):** `0.25 / 0.5 / 0.75 / 1 / 1.5 / 2 / 3 / 4.5rem`. `PageHeader` leaves `mb-6` after `.turbo-plum-divider`; sibling tiles use `gap-4` (`space-y-4`); major page bands (`People`, `Settings`) use `gap-6` (`space-y-6`); `Tile` uses `p-4 gap-3` with `-mx-4` for full-bleed `MetricRow` or `divide-y` lists.
- **Arrangement:** Default to **one tile per row**. Use a 2-column grid (`@4xl/main:` / `@5xl/main:`) or a main-list + side-rail split (`grid-cols-[minmax(0,1fr)_16rem|18rem|22rem]`) only for peer summaries or a compact reference rail beside a list (`Members | Roles`). Never nest a card inside a card; use `divide-y` hairlines for rows inside a `Tile` or `SettingsGroup`.
- **Overview order:** Keep one order in both Simple and Detailed views: `Progress → Map → Needs you → Parts → Release (| Activity) → Closure → Tool errors → Blockers → Timeline → Models`. `Blockers` and `Needs you` never share a row.
- **Text controls:** Use `min-h-*` (`min-block-size`) + padding, never a fixed `h-*`, on buttons, chips, tabs and badges so WCAG 1.4.12 text spacing never clips. Use `dvh`, never `vh`, for viewport-height offsets.

## Copy and colour

- Red is for act-now only (a blocker, a stopped step). Something that slows work down is amber; history is muted.
- Status is a dot or icon plus one word. Labels are nouns; a number never sits inside a sentence.
- Say "project", plain words, no fake data. Write for a capable reader: one line, or none when the picture says it.
- Every new colour, size or token goes into `design/tokens/` (css, json, ts) and `DESIGN.md`, never one component.

## Verify

Local, against the current server code (the dev server proxies `/api` to `T12_API`):

```sh
scripts/dev.sh   # starts local Postgres + shim, seeds mock data into t12_dev, serves t12-ui on :8796 and Vite HMR on :5198
```

Sign in at `http://127.0.0.1:5198/signin` as `dev@local.test` / `dev-pass-1234` (or click the one-time login link printed on startup; `alex@local.test` is a developer and `sam@local.test` is a client). A seeded conversation with parallel lanes, blockers, decisions, and timeline spans is `r-20261201-090000-0003` (classic flow; run `scripts/dev.sh --reset` for a fresh database). Then screenshot each tile with the eval `browser`:

```js
// every top-level tile of the page, one PNG each
const kids = await tab.evaluate(() => [...document.querySelector("main").querySelectorAll("section,[data-slot=card]")]
  .filter(e => e.getBoundingClientRect().height > 60 && !e.parentElement.closest("section,[data-slot=card]"))
  .map((e, i) => (e.setAttribute("data-shot", i), e.querySelector("h2,h3")?.textContent)))
for (const i of kids.keys()) {
  await tab.evaluate(i => document.querySelector(`[data-shot="${i}"]`).scrollIntoView({ block: "start" }), i)
  await tab.screenshot({ selector: `[data-shot="${i}"]`, path: `/tmp/tile-${i}.png` })
}
// cursors: getComputedStyle(el).cursor on a [data-slot=tooltip-trigger], a button, a :disabled control
```

Gotchas, each one cost a round:

- **Production API is older than your web code** until you deploy. Proxying the dev server to production renders new
  components against old JSON and crashes ("reading 'length'"). Look at production only after deploying both.
- **Vite HMR goes stale** after many edits ("does not provide an export named"): restart the dev server.
- **A tall tile screenshots badly** past the viewport; take a viewport shot after `scrollIntoView` instead.
- **Edit with the edit tool, not sed or scripts**: unrecorded edits make `commit.draft` leave lines behind and the
  committed tree stops building. Before pushing, check the committed tree alone: `git worktree add /tmp/t12-head HEAD`,
  link `node_modules`, `bun run typecheck`, `go build ./...`.
- `bun run build` deletes `internal/ui/web/dist/.gitkeep`: restore it, never commit the deletion.

## Deploy and look

Merge/fast-forward to `main` (Vercel deploys production from `main` only; staging branch deploys are disabled), then deploy (the server migrates the schema itself on start):

```sh
git worktree add /tmp/t12-main origin/main && mkdir -p /tmp/t12-main/.vercel && cp .vercel/project.json /tmp/t12-main/.vercel/
(cd /tmp/t12-main && vercel deploy --prod --scope cone-labs --yes); git worktree remove --force /tmp/t12-main
```

Then sign in on `https://app.turbo-12f.ggff.net` and run the same tile screenshots on the conversation in question.

## Design system updates

The design system repo (`~/Projects/turbo-12f-design`, versions in its `CHANGELOG.md`) is the source of the components in
`src/components/cone-labs`, the spring table in `src/lib/motion.ts`, and the `spring-utilities` block in `index.css`.
`design/tokens/tokens.css` goes the other way: the product owns it and the design repo copies it, so change colours here.

1. **Read what changed.** The design repo's `CHANGELOG.md`, from the version last taken (top of this file). Before 1.0 a
   breaking change bumps the minor number. Update "last taken" here when you finish.
2. **Merge, never overwrite.** The local copies are forked on purpose: imports are `@/components/cone-labs/…` and
   `@/lib/utils` (the design repo uses `@/registry/cone-labs/…`), the tooltip has the factory's `TOOLTIP_DELAY` and
   `Tip`, and the formatting is `vp fmt`'s. Diff after normalising the path, then port only the real change:
   `diff <(sed 's#@/registry/cone-labs#@/components/cone-labs#g' ~/Projects/turbo-12f-design/registry/cone-labs/<name>.tsx) src/components/cone-labs/<name>.tsx`.
3. **A new component** is copied from `registry/cone-labs/<name>.tsx` into `src/components/cone-labs/` with the same
   import rewrite; add the npm dependencies its `registry.json` item pins to `package.json` at those versions. Take it
   only when a factory page needs it, and prefer it to a hand-built control (Tabs, Command, Empty, Progress).
4. **Motion changes** come as one generated block: the `lib/motion.ts` springs, the `--motion-*` tokens (`motion:start`…
   `motion:end` in `tokens.css`) and the `spring-utilities:start`…`:end` block in `index.css`. Copy all three together,
   then run `bun run design` and `bunx vp test run src/lib/motion.test.ts`.
5. **Mirror a new rule** from the design repo's `scripts/check-design.ts` into this repo's, and into `DESIGN.md` (§7
   Interaction, §8 Web Platform Baseline), so the repo keeps one statement of it.
6. Note the taken version in `CHANGELOG.md` under Unreleased, in user terms.
