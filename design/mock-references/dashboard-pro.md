# Dashboard references, pro flavour: Vercel's dashboard and Neon's console

Category: dashboard for budgets, metrics, usage and data apps, and any dashboard whose mood is techy, bold or dark
(`TemplateDashboard`; `proApp` in `internal/ui/mockui_pro.go`). Measured 2026-12-10 from two logged-in products on the
owner's own accounts (`getComputedStyle` dumps at 1845x987) and re-captured in the live pages at 1280x800 and 390x844.
Structure, proportion, colour roles and component anatomy only: no account name, project, domain, repo or data from those
accounts is used anywhere, the samples are invented.

Why these two: the first round drew a budget after FlyBudget (a rail and bordered rows) and the owner marked it down
against the dashboards they use every day. A hosted developer product has one shell for data, and the factory's own
dashboard (`DESIGN.md`, `design/vercel-lessons.md`) is the same family.

## When it is drawn

`proApp(spec)`: the template is Dashboard and (the mood is `techy`, `bold` or `dark`, or the first screen is a screen of
numbers, or more than half the screens are). A screen of numbers is a `chart` layout, or a list where at least 60% of the
rows read as `used / limit`, a money amount or a percentage. It is decided per app, so the shell does not change as the
reader moves between screens, and a planner with one budget screen among tasks and a day stays the planner flavour.
`techy` draws Neon's console, every other mood Vercel's dashboard.

## Vercel dashboard (budget, usage, analytics, list)

| Part | Measured | Built |
| :--- | :--- | :--- |
| Sidebar | 256px, `#000`, 1px edge; team row 56px (24px gradient dot, 14/500 name, 11px plan pill, up/down chevron); `Find` field 36px, 6px radius, `F` key cap; nav items 36px at a 37px pitch, 16px icons, 14/500, `#a1a1a1`, active `#1f1f1f` and `#ededed`; a hairline group break; the user row at the foot with two 24px round buttons (one with a blue dot) | `px-side`: 16rem, `px-team`, `px-find`, `nav`, `.gap`, `px-foot`; the screens, counts as small pills on lists, the key-numbers block under the first group |
| Top bar | 56px, 1px bottom edge, project switcher at the left, the section name centred, `Create New` at the right | `px-top`: brand switcher, `px-ttl`, the screen's one primary action as a filled inverse button |
| Ground and cards | page `#000`, card `#0a0a0a`, 1px `#1f1f1f` (`#2e2e2e` stronger), radius 6px, 24px page padding, 24px between sections | `--px-page/-card/-line/-line2/-sel` mixed from the design's ground and ink, so Light recolours to a `#fafafa` page with white cards |
| Page title | 24/600 (`Deployments`), no sentence under it | `h1` 24/600 with the eyebrow as an outline chip and the tagline in muted 14px |
| Home | a search field with a `/` key cap, a filter and a grid/list switch; a 404px `Usage` card (a header row with the period, rows 32px: 16px ring, name, `used / limit`), an `Alerts` card (icon tile, one line, a ghost button), `Projects` as 3-up 355px cards (32px avatar, name 14/500, muted line, ring 32px at the right) | `px-tool`, `px-uh` and `px-ur`, `px-al`, `px-cards` of `px-c`: the rows of the budget; the ring is the usage donut, the bar and the remaining pill sit under the numbers |
| Analytics | three equal measure cells split by hairlines (label 14 muted, 36px number, delta pill), the first underlined; an area chart: 1px grid at four steps, y labels left, x labels under, 1.5px line, a 6% area, a dashed tail | `px-kpi`, `px-ch`: one slot per row, the line and area drawn in an SVG over a `preserveAspectRatio=none` grid, labels in HTML so they stay 12px |
| Deployments | a filter chip row (a solid `Add Filter` pill, dashed pills for applied filters), a bordered table, rows 48px, a dot and a word for state, a muted age at the right | `px-chips`, `px-tw`/`px-tbl`: dot and word for fine or moving, a tinted pill only when a row needs a person |
| Phone | a 56px bar, a segmented control inside the page, rows as separate bordered cards, a floating pill at the bottom with `Find` and a menu button; the menu is a rounded panel listing the nav, 48px items, over a dimmed page | `px-pill` and `px-pop`: a popover opened by `popovertarget`, no script, light dismiss and Escape from the browser |

## Neon console (techy: usage, tables, branches)

| Part | Measured | Built |
| :--- | :--- | :--- |
| Chrome | a 56px top bar `#131313` (logo, a 250px search with `Ctrl K`, the account at the right) over a 220px sidebar `#131313`; the content is a black inset panel with 4px corners; an optional peach banner (`#ffd69d`, a 20px brown pill `Approaching limit`) above everything | `px-top` (logo mark, `px-gs`, `px-user`), `px-side`, `px-main` inset; `px-banner` only when a row is at four fifths of its limit or past it |
| Sidebar | a 56px selector (12px muted project, 13/600 branch with a branch icon, up/down), a 32px `Connect` button in the accent, nav items 28px at a 32px pitch, 13px, active `#313233`, accent icon; a hairline, a second group; `Feedback` and `Collapse menu` at the foot | `px-sel`, `px-conn` (an outline button in the accent, not the primary), `nav`, `px-foot` |
| Page | `h1` 24/600, a breadcrumb row (underlined link, muted crumb, an outline `Default` chip), the page's buttons at the right (a white primary and outlined ones); a 1216px column with a 292px info rail | `px-ph`, `px-bc`, `px-two`: a main column and `px-rail` (a 12px key/value list in groups, hairlines between, 104px keys); the rail drops under the main column below 56rem of page width |
| Cards and tables | 3px radius, 1px `#313233`; a summary card (title, status pill, one line); a table with a 36px `#131313` header row and 40px rows, a 28px icon tile and a 600 name, a muted detail | `px-info`, `px-tw` with a header row (`th` scope col), `px-tile` |
| Phone | the chrome bar keeps the logo and puts search and the account as icons; the page opens with a bordered menu button, the title and a square add button; a drawer for the nav | `px-ham` in the header opens the same popover, laid out as a left drawer |

## What was adopted, what not

Adopted: the shells above, the ladder of greys, 6px and 3px (2px here) radii, 14/500 labels, 24/600 titles, ring plus
`used / limit` rows, bordered cards with a ring at the corner, measure cells over an area chart, dot-and-word states, the
rail of key and value pairs, the floating pill and the drawer on a phone.

Not copied: logos, the Vercel/Neon wordmarks, the plan upsell card and promo cards, the agent button, the `Onboard Your
Agent` strip, the hatched "no data" chart, deployment hashes and the owner's names. The accent is the design's primary, not
Neon green or Vercel blue; status colours are the design's.

## Translation rules

- One primary action per screen: Vercel's sits in the bar, Neon's in the page header; a form or a record page brings its own in
  the body and the bar draws none. Neon's sidebar button is an outline in the accent and labelled `Share`.
- Rows are never summed across units: totals appear only when the rows share a unit (or a bare count shares its word), a chart of
  mixed units is each row's share of its own limit with a dashed 100% line, and the kpi cells count rows within, close to and
  past their limit instead.
- Numbers are shown as the row wrote them (`3.4M / 5M`, `92 GB / 100 GB`, `$682 / $730`); remaining amounts are rounded to two
  decimals and compacted from ten thousand.
- Alerts and the banner are written from the numbers: `Clothing is $22 past its limit.`
