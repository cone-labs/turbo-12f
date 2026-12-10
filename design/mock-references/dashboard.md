# Dashboard references: budget and planner with a side nav

Category: dashboard (personal or small-team budget, task planner, tracker, back office; `TemplateDashboard`, three or more
screens). Studied 2026-12-10 with headless Chromium at 1280 and 390, numbers from `getComputedStyle`. For taste, structure and
measurements only; no brand, copy, logo or imagery is taken.

Two picks, because the template needs two different bodies inside one shell:

| Use | Site | Why |
| :--- | :--- | :--- |
| Budget, quantities, anything `chart`-shaped (rows with `used / limit`) | **FlyBudget demo** | A real open-source budget app, public sandbox, no login. Dark side rail, one 61px page header, grouped category rows with a thin bar under each name, a 320px summary column with the total. |
| Task lists, calendar, board, planner, habit tracker | **OpenTodo demo** | A real open-source task app, public sandbox, no sign-up. Calm tinted shell with an inset white panel, a sentence under the title, 36px rows, section bands, a 48px/hour calendar, board columns, a capacity planner. |

Everything below is measured, not remembered. Where the mock already matches, it says so.

## 1. FlyBudget

- URL: https://flybudget.org/demo/ (a hash router: `#/dashboard`, `#/budget`, `#/goals`, `#/recurring`, `#/transactions`)
- Mirror: `/home/thearesia/Projects/web-mirror-studio/sites/flybudget.org` (62 assets). Offline it opens at
  **`http://127.0.0.1:<port>/demo/`** (the capture root is `/demo/`; `/` is empty). The whole app runs client side, so every
  screen works offline.
- Screenshots (`/tmp/refs/dashboard/`), full page, 1280 and 390: `fly-1280-{dashboard,accounts,transactions,budget,recurring,reports,cashflow,goals}.png`,
  `fly-390-*.png` (same names), `fly-390-drawer.png` (phone nav open), `fly-w{1920,1024,820,768,640}.png` (budget at other widths).
- Stack seen: Inter, Tailwind, Lucide icons. `md` = 768px.

### Measured: type

| Role | Value |
| :--- | :--- |
| Page title (`h1` "Goals", "December 2026") | **18px / 28px / 600**, `#111827`. Small on purpose: the page is the product, not a poster |
| Hero number (net worth) | 30px / 36px / 600, tabular; label above it 12px / 500 muted, uppercase +0.3px; delta below 14px / 20px green |
| Key number in a tile | 18px (dashboard) or 20px (goals) / 28px / 600 tabular; label 12px/500 muted above, or 14px muted below plus a 12px caption |
| Row name | 14px / 20px / 400 (group name 14px / **700**) |
| Row numbers | 14px / 20px, tabular; money in a group row 14px/**600** |
| Section band label | 12px / 16px / 600, uppercase +0.3px, `#9ca3af` (we do not uppercase) |
| Column heads | 12px / 600 `#9ca3af` (current column `#111827`/700) |
| Caption under a bar, "planned" | 12px / 16px, `#9ca3af`; "$x planned" in the card variant 14px |
| Nav item | **13px** / 19.5px / 500, icon 18px, gap 10px |
| Brand in the rail | 14px / 20px / 600, letter-spacing -0.35px (-0.025em) |
| Buttons, tabs, selects | 12px / 500 (`Today`, `Add Goal`); selects 14px |

### Measured: space and shape

- **Shell**: `display:flex; height:100vh`. Rail **208px (13rem)**, content takes the rest and is **not** capped (at 1920 the table is
  1392px wide and the summary column sits at the far right). Content scrolls inside `main`; the rail does not.
- Page header: **61 to 63px** high, padding **16px 24px**, `1px #e5e7eb` underline, title left, actions right.
- Content padding: **20px 24px 24px** on card screens; the budget table runs edge to edge of its column.
- Row rhythm in the budget table: category row **42px** (name 20 + 3px bar + 6px top / 8px bottom padding, bar 4px under the name),
  group row **37px**, section band **33px**, total row **37px**; an **8px** gap row between sections. Child rows indent **40px**.
  Dividers: `1px #f3f4f6` between rows, `1px #e5e7eb` around groups and totals.
- Columns (752px table): name flexible (text + bar 313px), Planned 112.8, Actual 111.9, Remaining 127; numbers right aligned, cell
  padding 6-8px / 12px (last column 24px right).
- Right column: **320px (20rem)** wide, padding 16px, `1px #e5e7eb` on its left edge; below 768 it moves **above** the list and
  becomes full width.
- Radius: cards **10px** (key tiles 10 to 14px), nav items **8px**, small inputs **4px**, pills **full**. Cards: `1px #f3f4f6` plus a
  very soft shadow (`0 1px 3px .04`); key tiles on the dashboard are a flat `#f3f4f6` fill with no border.
- Grids: four key tiles in `grid`, gap **12px** (dashboard) or **16px** (goals); two columns of cards below, gap 24px.

### Measured: colour

page `#f9fafb`, surface `#ffffff`, rail `#1f2937`, rail text `#9ca3af`, rail active text `#f9fafb`, rail hairlines `#ffffff0f`,
brand blue `#2563eb` (button) / `#3b82f6` (active rail), text `#111827`, secondary `#6b7280`, faint `#9ca3af`, border `#e5e7eb`,
hairline `#f3f4f6`, **ok `#059669`**, **warn `#ca8a04`**, **bad `#dc2626`**, ok tint = `#059669` at 20%, "left to budget" tile `#ecfdf5`,
info banner `#eff6ff` / border `#bfdbfe`.

### Anatomy: side nav (1280)

1. Brand row 53px: 28px mark, name 14/600, two small icon buttons right (help, pin).
2. Nav group: 8 items, **32px high** (padding 6px 12px), gap **2px** (`space-y-0.5`), radius 8px, padding of the group 12px sides.
3. **Active item**: fill `#2563eb` at 15% **plus a 3px bar on the left edge**, inset 4px top and bottom, rounded on its right
   end; text goes from `#9ca3af` to `#f9fafb`. Hover only changes the fill.
4. A user-data block, not a user: `All accounts $79,318.04` (13px/700 and the sum right), then two collapsible rows with a bottom
   hairline (`For budget`, `Off budget`, 13px/600, amount 12px/600), then `+ Add account`. This is the rail's *key numbers*.
5. Secondary nav pinned to the bottom (`Payees`, `Rules`, `Settings`) under a `1px #ffffff0f` line; last row is a 43px status line
   (green 8px dot, `Demo in this browser`, 12px).
6. Above the content, a full-width banner row 57px high on `#eff6ff` (14px text, outline buttons 26px high at right).

### Anatomy: budget page (the `chart` template)

1. Header: `December 2026` (18/600) left; `<` `>` icon buttons (30x30, radius 8) and `Today` (12/500, `1px #e5e7eb`) right.
2. Two columns: the table (flex 1) and the 320px summary.
3. Table, top to bottom: section band `Income  Planned  Actual  Remaining` -> group row (`Income  $5,892  $1,531.10  $4,360.90`,
   remaining in green text) -> category rows -> `Total Income` row -> section band `Expenses` -> groups `Fixed`, `Flexible`,
   `Non-Monthly` each with the same shape -> `Total Expenses`.
4. **Category row**: name (14px) over a **3px bar** the width of the name column (track `#f3f4f6`, fill ok/warn/bad), then the
   planned amount, the actual (14px, `#6b7280`), and the **remaining as a rounded pill** (`pad 2px 10px`, 14/500; ok-tint when
   money is left, `#f3f4f6` at zero, red tint and a minus sign when over).
5. **Bar rule seen in the data**: fill is ok green below ~80% (26, 31, 41, 47, 50, 74%), **amber `#ca8a04` at 82%**, **green again
   at exactly 100% (paid in full)**, **red above 100%**. Over-spend also flips the pill to red with `-$22.21`.
6. Summary column: a card (radius 10, `1px #f3f4f6`) holding (a) a `#ecfdf5` tile, radius 10, padding 12px 16px: `$1,531.10`
   18/600 green, `Left to budget` 12px green, centred; (b) three text tabs (`Summary / Income / Expenses`, 12px; active 600 +
   **2px underline `#111827`**, gap 16px); (c) two blocks, each: label 14/500 + `$x planned` muted right, a **12px bar**, then
   `$1,531.10 / earned` left and `$4,360.90 / remaining` right (14px value over a 12px caption).
7. Dashboard variant of a budget row: label left + `$2,826 planned` right (14px), **10px bar**, then `$2,004.49 spent` muted
   left and `$821.51 remaining` right (14/500 green); rows divided by `1px #f3f4f6`, 16px between.
8. Goals row: 36px tile (radius 10) with the icon, name 14/500 + caption 12px muted, amount right 14/500 + `of $25,000` 12px,
   then a **6px bar** indented 48px to the text edge, `$3,793.71 to go` left, `84%` right (12px). A done goal says `Goal reached` in green.
9. Recurring: a card whose top is two halves (`Income $4,055.90 remaining` / `Expenses $820 remaining`, each with a bar and a
   12px caption `$1,531.10 received of $5,587`), then a table with status pills (`Paid`, `Upcoming`, `Scheduled`, `Missed`) and
   `2 days overdue` in red under the date; rows 61px, past rows dimmed to muted.

### Phone (390): what collapses how

- Below **768px** the 208px rail leaves the layout and becomes a **full-screen off-canvas drawer** opened by a 44x44 hamburger in a
  **48px top bar** (`#1f2937`, hamburger, 24px mark, brand 14/600). The drawer shows the same nav at 15px with `min-height:44px` rows.
- The demo banner wraps to 73px. The page title bar stays; the summary column goes **above** the list at full width.
- Each table row becomes a **card row** (padding 12px 16px, `1px #f3f4f6` top): name 15/500 + remaining pill right, a **6px bar**,
  then a 2-column grid of two 44px tap targets, `Planned $730` and `Spent $299.82` (12px muted label over 14/500 value).
- Section and group bands become one line with the group totals muted at the right (`$2,004.49 of $2,826`).
- There is no top tab strip and no bottom bar in either reference.

### Not taken from FlyBudget

emoji beside every name; uppercase letter-spaced band labels; the planned amount drawn as an input box; a card (border + shadow)
per section on the dashboard and four grey key tiles; the chart pair (cash flow bars, spending line); the sticky download banner;
blue as the brand colour (the mock uses the project's `primary`).

## 2. OpenTodo

- URL: https://demo.open-todo.app/ (press `Try the demo`: a private sandbox with sample data, deleted after 2h idle; routes
  `/today`, `/upcoming`, `/anytime`, `/day`, `/views`, `/project/<id>`; no sign-up)
- Mirror: `/home/thearesia/Projects/web-mirror-studio/sites/demo.open-todo.app`. **The capture tool only gets the entry gate**
  (the sandbox is created by a server call, so the app screens are not reachable by a crawler). To still give you something to open
  offline I wrote **static DOM snapshots with the page's own CSS inlined** into `sites/demo.open-todo.app/snapshots/`; serve the
  mirror and open `http://127.0.0.1:<port>/snapshots/otd-today.html`. They are inert (no JS) but fully responsive CSS:
  `otd-{today,inbox,upcoming,anytime,calendar-day,calendar-week,calendar-month,views,project-list,project-board}.html` at
  desktop and `otd-{today,inbox,upcoming,anytime,calendar-day,views}-390.html` for the phone DOM (the phone app renders different
  components, so it needs its own snapshot; the layout menu was not reachable on the phone, so there is no 390 project or week/month).
- Screenshots (`/tmp/refs/dashboard/`), full page: 1280 `otd-1280-{today,inbox,upcoming,anytime,calendar-day,calendar-week,calendar-month,calendar-plan,views,weekly-review,project-work,project-board,project-timeline,project-calendar}.png`,
  390 `otd-390-{today,upcoming,inbox,anytime,calendar-day,views,project-work}.png`, `otd-390-drawer.png`, `otd-390-today-viewport.png`
  (with the floating nav), widths `otd-w{1920,1024,820,640}.png`, `otd-viewmenu.png` (the layout menu: List, Board, Timeline, Calendar).
- Stack seen: Inter (variable, self hosted), Tailwind, OKLCH colours (converted to hex below). Breakpoint near 768px.

### Measured: type

| Role | Value |
| :--- | :--- |
| Page title (`h1` "Today", "Upcoming") | **28px / 34px / 650**, letter-spacing **-0.7px (-0.025em)**, `#17191c` |
| Date beside the title | 15px / 24px / 400, `#5c6169`, same line, 12px gap |
| **Summary sentence under the title** | 15px / 24px `#5c6169`, ink words 600/500; *late* `#bd2f2a`, *warning* `#8a5200`. One or two lines, max ~680px wide |
| Task title | **13px / 20px / 400** (15px / 24px on the phone) |
| Row meta (project, time, estimate, date) | **12.5px / 18px**, `#5c6169`, tabular |
| Section label | 12.5px / 18px / 500; count in a **11.5px / 16px / 500** pill |
| Sidebar item | 13px / 20px / 500 active, 400 otherwise; count 12.5px / 18px tabular |
| Sidebar group label | 11.5px / 16px / 600, +0.2875px, uppercase, `#62686f` (we do not uppercase) |
| Calendar hour | 11.5px / 16px / 500 tabular `#62686f`; event title 12.5px/500; event time 11.5px/500 |
| Segmented control | 12.5px / 18px, 26px tall, active 500 on `#f1f3f5` |
| Phone top-bar title | 16px / 24px / 600, -0.08px |

### Measured: space and shape

- **Shell**: `#eef0f2`, rail **252px + a 4px resize edge = 256px (16rem)** with *no border*, the content is a **white panel,
  `1px #dee0e3`, radius 10px, inset 8px** from the top, right and bottom of the window. At 1920 the panel is 1656px wide, the
  column inside 1606px: **no max-width** either.
- Panel gutter **24px**; header `padding 8px 24px 4px`; the title row is 40px; the summary sentence follows 8px below.
- **Composer** (`+ Add a task for today...`): 52px, `#f1f3f5` fill, `1px #e1e3e6`, radius 7px, padding 6px 12px, a 20px green `+`,
  four 16px icon buttons at the right; sits 12px below the summary.
- **Section band**: **32px** high, `#f7f7f7`, radius 6px, padding 0 8px, a 12px chevron, label, count pill; at the right
  small ghost actions (`Move all to today`, `Reschedule...`, 12.5/500). **12px between sections.**
- **Task row**: **36px** (padding 8px, content 20px), radius 7px, gap 8px, **no hairline** at desktop (hover fill only).
  Left to right: 20px ring checkbox, a **76px time column** (12.5px, tabular; green `#047857` when it is the current block),
  the title with an inline meta cluster (project dot 10px + name, label chip, estimate with a clock), and a 20px chevron at the far right.
  Wide meta (project, chips, estimate) aligns in columns at 1280, wraps under the title at 640.
- **Priority ring**: 20px circle, **2px border**; urgent `#dc2626` with a 55% fill, high `#ea580c` with 25% fill, medium `#2563eb`
  empty, none `#7c8799` empty. Status is the ring's colour *and* fill; done is a tick (not shown in the sample).
- **Board column**: **288px (18rem)** wide, `#f1f3f5`, radius 8px, padding 6px; header 36px (`No section` 12.5/500 + count pill + 2
  icon buttons); cards **white, `1px #dee0e3`, radius 7px, padding 10px 8px**, ring + 13px title + a 12.5px meta line (red date,
  grey estimate, label chip); **6px between cards**; a dashed `Add a section` column follows.
- **Day / week calendar**: hour = **48px** (3rem), hour labels right-aligned in a ~50px gutter, 1px grid lines, the current time
  a red line with a dot; event = radius 7px, **3px left border in the project colour**, tint fill (`#e2f0f4` for `#0891b2`), padding 2px 6px,
  title 12.5/500 over `13:00 - 15:00  2h`. All-day strip above the grid in the same style, `3h 30m / 8h` load at its right.
- **Month**: 7 equal columns (about 138px at 1280), day number top left, one-line tinted events, `+2 more`, today's number in a filled circle.
- **Plan** (14 days): a 7-column week grid where each day has a **capacity bar** (done+planned vs 8h) over its tasks.
- Controls: icon buttons **32x32**, radius 7px; a text tab `Tasks` in a segmented well (`#f1f3f5`, `1px #dee0e3`, radius 7).

### Measured: colour

shell `#eef0f2`, panel `#ffffff`, field `#f1f3f5`, band `#f7f7f7`, chip `#e7e9ec`, active nav fill `#e7e9ec`, border `#dee0e3`,
inner hairline `#e1e3e6`, text `#17191c`, secondary `#5c6169`, faint `#62686f`, accent **`#047857`** (button, current time, `+`),
late `#bd2f2a`/`#dc2626`, warn text `#8a5200`, project dots `#0891b2` and `#7c3aed` (measured; the orange one is in the screenshots only).

### Anatomy: side nav (1280)

1. Top row 56px: workspace switcher (28px avatar letter + `Personal` + chevron), search and add icon buttons (32px).
2. A mode well `Tasks | (notes icon)`: 30px high segmented control.
3. **Primary list**: `Inbox 2`, `Today 14`, `Upcoming`, `Anytime`, `Calendar`, `Views`, each **36px** (padding 6px 8px), gap 2px,
   radius 7px, icon 16px, label 13px, **count right** in 12.5px tabular. **Active = `#e7e9ec` fill, text 500 ink, no rail and no colour.**
4. `More` disclosure, then `Favourites` (label, 3 saved views with a 16px coloured icon), `Projects` (label, `All`, search, add;
   rows with a **10px colour dot**, name, count, `...` on hover), `Labels`, `Schedule`. Group labels 20px above, 4px below.
5. Footer under a hairline: a 36px row with the 24px avatar initials, `Alex Demo`, a bell; a status link `OpenTodo dev`.

### Anatomy: pages top to bottom

- **Today / Upcoming**: title + date, one sentence of state (what is late, how loaded the day is), composer, `Earlier 10` band
  (collapsed), `Today 4` band with rows, a quiet `Close the day` ghost action centred under a hairline.
  Upcoming groups by day (`Tomorrow 3`, `Saturday, Dec 12 2`), later days collapsed to one line with the first task's name.
- **Project (list)**: a 10px colour dot + name + `29%` ring in the header, `Share`, a `List v` display menu; composer; `Sub-projects`
  and `Tasks 5` bands; a muted `2 completed tasks hidden`.
- **Project (board / timeline / calendar)**: the same header and a layout switch (`List`, `Board`, `Timeline`, `Calendar`) in
  a popover; the board is described above, the timeline is a table of tasks with day columns and a green today line.
- **Views**: three grouped lists (`Built-in views 3`, `Saved views 3`, `Dashboards 1`), each row 36px with a count at the right.
  **Weekly review** (a dashboard) is two columns of white cards titled by a query (`Due this week 22`), `Open view`, and rows with
  the date and project under the title.
- **Anytime**: bands per project (`Inbox`, `Q4 launch`, ...) of plain rows, a muted 12px second line for sub-text.

### Phone (390): what collapses how

- Below ~768px the **256px rail leaves** and becomes a **320px off-canvas drawer** (hamburger, 44x44, top left; `...` top right).
  The 49px top bar has no fill; the 28px page title and date sit under it on a very light gradient.
- **Rows become white inset cards**: 16px side margin, radius 16px, rows **60px** (title 15/24 over 12.5/18 meta), a **48x48 tap
  area** around a 24px ring, hairline between rows inside the card; band label 44px high.
- A **floating bottom pill** replaces the rail for the four primary places: `Inbox`, `Today`, `Upcoming`, `Search`
  (294x66, radius full, 1px border, 90% white, shadow, tabs 69.5x56: icon 20px over a **11.5px/500 label**, the **active tab a
  `#e7e9ec` pill**), next to a **64px round primary action** (`#047857`, 24px plus). Both float 12px above the bottom.
- Upcoming gets a **week strip**: seven 46x74 buttons, radius 16px, `Fri` 11.5px over `11` 16/600 and 1-3 dots for how many tasks.
- Today adds two summary cards (`UP NEXT 13:00 ...`, `DONE TODAY 4/8` ring and a red `LATE 10`).
- Calendar day: the day name as the large title, then a `<  Today  >  Day v` row; events full width, hour labels left.

### Not taken from OpenTodo

the gradient behind the phone header, drop shadows on the floating nav and week strip, the demo banner, the resize handle,
uppercase 11.5px group labels, the avatar and bell row, hover-only row actions, the colour-coded project dots as *brand* colours
(they are data colours: only use as many as the spec's theme gives).

## 3. What to ADOPT (in the renderer's terms)

Rules, each from a measurement above.

**Shell and side nav** (`.app[data-nav=side]`, `.tb`)
1. Rail **16rem** (OpenTodo 256px; FlyBudget 13rem is the narrow case): keep `16rem`. Items **2.25rem** high, **2px** gap, radius
   `--r-sm`, padding `0 var(--s3)`, text **0.8125rem / 500 when active, 400 otherwise** (both refs use 13px; we may stay on `--t-sm`).
   The mock is already right; change only: **active weight 500 not 600**; active fill alone is enough (OpenTodo), the 2px edge
   may stay as the factory's own signature but make it **inset 4px top and bottom and rounded** (FlyBudget) so it does not touch the row corners.
2. Put a **count on the right of each nav item** when the screen's items give one (`Inbox 2`, `Today 14`: tabular 0.78rem muted).
3. Brand row **3.25rem** high (FlyBudget 53px, OpenTodo 56px): 1.75rem mark + name 14px/600/-0.025em.
4. Under the nav, one **key-numbers block in the rail** only when a quantity screen exists (`For budget $29,530`): label 13px/600,
   amount 12px/600 tabular, hairline under each; this is where a budget's *left to spend* lives on every screen.
5. Rail has **no border** against a tinted ground in OpenTodo; FlyBudget is dark against light. Keep the factory's `1px` hairline
   right border (already there); do not add shadows.

**Page**
6. **Gutter 1.5rem (24px) on side-nav pages**; both refs use 24px. Content is **fluid, not capped** at 1920 (the mock's `--wide:76rem`
   is acceptable up to 1280; above it OpenTodo and FlyBudget keep growing).
7. App-page title **1.75rem / 650 / -0.025em / line 1.2** (OpenTodo 28px) instead of 2.25rem; FlyBudget goes to 1.125rem.
   Use the 36px `--t-title` only for hero pages. Put the **date or period muted on the same line** (15px) and **one summary sentence below** (the screen `tagline`, 15px/1.6 muted, 42rem max, bold ink for the number that matters).
8. Header band: padding `.5rem 0 .25rem` then the dashed plum divider (the factory's signature stays; neither ref has a rule, FlyBudget has a 1px).
   Primary action top right, icon actions 2rem square, radius `--r-sm`.
9. Section to section **12px** (`--s3`) between bands, **24px** (`--s5`) between blocks; header to composer 12px.

**Rows and bands (list / planner)**
10. Row **2.25rem** high at 13px, or `.5rem` padding on 20px content; OpenTodo draws **no card and no hairline at desktop** (hover fill only) and keeps
    hairlines only inside its phone cards. The factory's hairline row stays; inside a band the band gives the structure, so drop the hairline there.
11. Row anatomy left to right: **ring 1.25rem** (2px border: urgent = fill 55%, high = fill 25%, normal = empty primary, none = muted),
    **time column 4.75rem** (0.78rem tabular), title, a meta cluster (**10px dot + project, chip, estimate**) and a trailing
    chevron. Meta wraps under the title below 40rem.
12. **Section band**: `2rem`, field-tint fill (`--field`), radius `--r-sm`, label 12.5px/500, **count pill** 11.5px/500, ghost actions right (12.5px).
13. A list that can be late says it in the sentence under the title, not with a stripe on every row; the mock's `kerb` stays for the first overdue.

**Quantities (chart / budget)**
14. Group row: name 700, totals 600; **category row**: name 14px, a **3px bar** under the name (`--bar` track, fill primary), the amounts right
    in `--mono` tabular, the **remaining as a text-plus-tint pill** (`pad .125rem .625rem`, radius full; positive = ok tint, zero = field, negative =
    bad tint and minus). Rows `2.6rem`, group `2.3rem`, bands `2rem`.
15. **Bar colour by state**: ok below 80%, **warn from 80% to just under 100%**, **ok at exactly 100%** (settled), **bad above 100%** (FlyBudget data).
    Bar thickness by context: **3px inside a row, 6px in a goal row, 10px in a summary card, 12px in the summary column**.
16. The **summary column** is **20rem**, hairline on its left edge, padding 1rem, and holds: a tinted `left to X` tile (radius `--r`, padding
    `.75rem 1rem`, number 18/600, caption 12px), a 3-tab text switch (active: 600 + 2px ink underline), then `label + planned` / 12px bar /
    `value + caption` blocks. This is the mock's sticky `.sum`; give it the tile and the underline tabs.
17. A key-number row of 3 to 4 (net worth, left to spend, saved): **no boxes**; label 12px/500 muted over number **1.25rem/600 mono**, a hairline
    between, delta line 14px with sign and word (`+$1,554 (2.0%) this month`). FlyBudget's grey tiles (`#f3f4f6`, radius 10) are the box version; skip.
18. Goal / habit-with-target row: icon tile 2.25rem (radius `--r`, `--field`), name 14/500 + caption 12px muted, amount right + `of $25,000`,
    **6px bar indented 3rem**, `to go` left and `84%` right (12px). Done: `Goal reached` in ok.

**Calendar, board**
19. Calendar: hour **3rem**, hour label 11.5px/500 mono right aligned in a **3.25rem** gutter (the mock has 3.5rem), event radius `--r-sm`,
    **3px left edge in the item colour**, tint fill, padding `2px 6px`, title 12.5/500, time 11.5/500. A red now-line only when the screen says today.
    Month = 7 columns, today's number in a filled circle; **plan** = a 7-column grid with a capacity bar per day.
20. Board: column **18rem**, `--field` fill, radius `.5rem`, padding 6px, header 2.25rem with count pill; card white `1px` hairline, radius `--r-sm`, padding
    `10px 8px`, ring + title (13px) + meta line (12.5px); 6px between cards; the last column dashed `Add a section`.
    (The mock draws board cards as hairline rows without a box; OpenTodo boxes them because a card is dragged. Keep the mock's rule: box only on the board.)

**Phone**
21. Below 48rem both refs drop the rail; so does the mock (to a scrolling top strip). Adopt from the refs: top bar **3rem**, **44px minimum tap
    targets**, row = ring in a 48px hit area + title 15/24 over meta 12.5/18, bands 44px, rows as an **inset white group** (radius 1rem, 1rem side
    margin) on the tinted ground; the budget row becomes **name + remaining pill, 6px bar, a 2-up `Planned | Spent` pair**; the summary column goes **above** the list.
    If the owner wants fidelity to OpenTodo: a **bottom pill of the first 4 screens** (CSS only, `position:sticky;bottom:.75rem`, 66px, tabs 56px high,
    11.5px labels, active tab on `--field`) plus a 64px round primary action; this replaces the top strip and removes the fade-mask code.

**Decoration we skip because the mock draws none**: emoji and photos, gradients, shadows, uppercase labels, avatars, charts, the demo banners.

## 4. Translation

Spec fields -> parts (for `Template: dashboard`, three or more screens):

| Spec | Becomes |
| :--- | :--- |
| `brand` | brand row: mark + name |
| `screens[].name`, order | nav items (counts from `len(items)` of that screen when it is a list) |
| `screens[].eyebrow` | breadcrumb / period muted above the `h1` (`December 2026`) |
| `screens[].headline` | page `h1` (1.75rem) |
| `screens[].tagline` | the one sentence under the title (15px muted) |
| `screens[].cta` | the one primary action, header right; its verb (`Add`, `New`) also labels the composer row |
| `screens[].items[].title` | row name |
| `screens[].items[].meta` | `used / limit` (bar + remaining pill), a time (`09:00` -> time column or calendar slot), a first part before the middle dot (board column) |
| `screens[].items[].text` | the muted second line (12.5px) |
| `screens[].items[].emoji` | not drawn |
| `screens[].layout` | `chart` -> FlyBudget rows + summary column; `list` -> OpenTodo bands and rows; `calendar` -> OpenTodo hour grid; `board` -> OpenTodo columns; `form` / `settings` -> hairline rows already in the mock |
| `theme.primary` | active-nav edge and fill tint (15%), bar fill, primary button, focus ring, current-time line |
| `theme.secondary`, `theme.accent` | the second and third item colours (event left edges, ring fills, bar warn tint) |
| `theme.background`, `surface`, `muted`, `text` | shell ground, panel, band / field tint, secondary text |

Which site each flavour follows:

| Screen kind | Follow | Notes |
| :--- | :--- | :--- |
| Budget, spending, usage, targets (`chart`) | FlyBudget | rows with a 3px bar, remaining pill, 20rem summary column, rail key numbers |
| Task list, to-do, chores, reminders (`list`) | OpenTodo | bands, 36px rows, rings, composer, sentence under the title |
| Habit tracker | OpenTodo rows + FlyBudget goal row | a streak is a goal row (6px bar indented, `to go` left, `%` right); the `pips` rule already in the mock stays |
| Calendar, schedule, timeline | OpenTodo | day grid 48px/hour; week and month for 3 or more days; plan for capacity |
| Board, backlog, pipeline | OpenTodo | 18rem columns; the only place a box per item is right |
| Invoices, status tables (back office) | FlyBudget recurring | table with status pills and a 61px row, past rows muted, `2 days overdue` in bad under the date |

Which flavour for each mood (the renderer's `Dark` / `Light` / `Project colours` designs carry the palette; moods change the shape only):

| Mood | Shell | Follow | What changes |
| :--- | :--- | :--- | :--- |
| calm, elegant | light shell, panel inset 8px, rail with no border (hairline stays) | OpenTodo | neutral active fill, 7px radius, no colour on the nav except the count; ring fills at 25% |
| warm | same, tint the shell with `theme.background` mixed 6% into `--field` | OpenTodo | project dots and ring fills use `secondary`/`accent`; radius `--r`; phone rows radius 1rem |
| techy | dark rail on a light page (FlyBudget `#1f2937` / `#f9fafb`), only if the Light design is chosen | FlyBudget | active = primary at 15% + inset 3px edge, rail text two-tone (`#9ca3af`, `#f9fafb`), content stays light, mono for every number |
| dark | full dark: rail, page and rows from `tokens.Dark`; the Dark design as it is | FlyBudget rail, OpenTodo rows | hairlines at `#ffffff0f` (FlyBudget's rail value), bar track a faint white, tints at 15% (FlyBudget's rail active fill) |
| bold | as calm, with the primary used on the active nav fill (100%, `--on-p` text) and on the page header action only | FlyBudget numbers | title 650, key numbers 1.5rem/700; still no gradients |
| playful, festive | as warm | OpenTodo phone | ring and event colours rotate `primary, secondary, accent`; week strip with dots; round 1rem phone cards; the count pill uses `primary` at 12% |

Open items for the implementation phase (neither reference decides them): the mock keeps a scrolling top strip on phones for a
static, no-JS file; both references use a drawer, OpenTodo adds a bottom pill. Streak pips (our rule) have no counterpart; OpenTodo's
nearest is the week strip's dots and the plan view's capacity bar.

## 5. Candidates not picked

- **shadcn/ui `examples/dashboard`, `blocks/dashboard-01`, `examples/tasks`**: the factory's own DNA (it already uses the same sidebar), analytics cards with trend badges and a chart; nothing new to learn for a budget or planner.
- **Cruip Mosaic (mosaic.cruip.com)**: public demo, but sparkline cards and charts first, a 64px icon rail and tab headers; reads as a template.
- **TailAdmin demo, shadcnuikit finance dashboard, Kiranism shadcn-dashboard, Tremor blocks**: chart and KPI-card templates with decorative pastel icon tiles; the "AI template" look the owner rejected.
- **Kestral Budget live demo**: good left nav, but monospace UPPERCASE eyebrows and a card inside a card for every group.
- **Actual Budget demo**: honest spreadsheet density and the best budgeted / spent / balance table, but dated chrome (purple, nested boxes) and no bars.
- **Monarch, Copilot Money, YNAB, Mercury, Ramp, Brex**: product pages show the app only as photography or screenshots, no DOM to measure, the real apps are login only.
- **Linear, Todoist, Things, Sunsama, Notion Calendar**: app shown as images or lazy animated mocks (Linear's hero is real DOM but dark and decorative); cookie walls; app login only.
- **Super Productivity**: Material look, empty on first open. **Will Be Done**: dark weekly board, needs sync server. **Vikunja demo**: only behind a shared demo login. **Jotty**: notes first, purple. **Tellor**: kanban only. **Plane, Fizzy, Trello public board**: screenshots or dated chrome behind a dialog.
- **Notion public template pages**: real DOM, but a database UI (properties, views) that the mock's spec cannot fill.

## 6. Not checked

- Hover, focus, drag and every transition; keyboard shortcuts; FlyBudget's dark mode and OpenTodo's dark theme (neither opened).
- OpenTodo's sandbox expires after 2h idle: the live screens above were taken in one session; the snapshots do not have its JS.
- 768 to 1023px for the budget at fine detail (screenshots `fly-w768/820/1024.png` and `otd-w820/1024.png` are there; the FlyBudget summary column overflows at 768 to 820 in the demo and was not copied).
- Right-to-left, long names, and 6+ nav items (the demo has 11 nav rows in the rail and none scroll at 900px).

## Round two: OpenTodo measured on the live demo (planner flavour)

Taken 2026-12-10 on `demo.open-todo.app` (a fresh sandbox, headless Chromium, 1280x800 and 1280x1500, `getComputedStyle` and
screenshots), not on the offline snapshots. Shots: `~/.cache/mock-refs/planner/otd-1280-*.png`. Why the round-one mock read 60%
and what it drew instead:

| Seen live (computed) | Round one drew | Round two draws |
| :--- | :--- | :--- |
| Task row 966x38, padding 8px, radius 7px, no border, title 13px, meta 12.5px | ring, title, one grey line | a grid of cells (below) |
| Cells left to right: ring 20px (2px border, priority fill), time 12.5px (green now, red late), title with a repeat mark, project dot 10px + name 13px, label chips (12.5px, a tint of the label's hue behind text of the same hue), estimate with a clock, date with a calendar (red when late), a chevron | not there | `parseTask` reads each from the task's detail text; the grid keeps only the columns some row has, and all bands share them |
| Ring: urgent red with a 55% fill, high orange with 25%, medium blue empty, none grey empty | a cross for failed | the same four, by status, and the tick or cross stays so state is never colour alone |
| Header: `Today` 28px/650 -0.7px, `Thursday, Dec 10 - 5h 15m planned` 15px beside it, four 32px icon buttons at the right, a sentence of 15px/24px with the first clause in ink and `3 tasks are late` in red | title, date, one muted sentence | the same, `lede()` sets the first clause in ink and `N ... late` in red |
| Quick add: 52px, a green plus, `Add a task for today...`, four 16px icons (date, priority, project, label) | plus and a hint | the same, with the page's one primary button at its right end |
| Band: 32px, radius 6px, `Earlier 3`, ghost actions `Move all to today` and `Reschedule...` at the right | band with a count | the same actions on a late band |
| Rail: workspace switcher (28px letter, name, chevron, search, add), a Tasks well, 36px items with a 16px icon and a count, Favourites, Projects (10px dot, name, count), Labels, Schedule, a user row | brand and links | head, well, icons and counts, Projects derived from the tasks; no favourites or user row (nothing in the spec) |
| Calendar: header 49px with a hairline, `Thursday, Dec 10`, `4 blocks behind - Re-plan`, back / Today / forward and Day / Week / Month / Quarter / Plan, an all-day well with a dashed edge, 48px hours, 15-minute minor lines, blocks tinted by project with a 3px left edge, title 12.5px/500 over `10:00-11:00 1h` 11.5px/500, a red now line | mono hours, grey boxes | the same, drawn from `calendarBody` |
| Project board: 49px header (`Work` with a dot and a percent ring), quick add under it, a 288px column of cards (ring, title, date + clock + repeat line, chips), a dashed `Add a section` column | columns without tools | head with count, add and more; cards with the muted line; a dashed column |

Not taken: the demo banner and update toast, favourites, labels, schedule and view groups, the avatar and bell row, the
`1/3` subtask ring and comment counts, the priority bars beside titles, `Close the day`, hover-only actions.
