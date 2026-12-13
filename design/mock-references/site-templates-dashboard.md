# Site templates: the dashboard family

A dashboard mock (`rolecontext.TemplateDashboard`) is a page of a real app shell, not a drawn imitation. `siteForDashboard`
(`internal/ui/mockui_site_dashboard.go`) picks one template per screen and device. The look is decided once per app, the way the
drawn flavours decide (`plannerShell`, `proApp`, the mood), so the shell does not change while the reader moves between screens.

| Look | When | Source | Pages (ids `dash-…`) |
| :--- | :--- | :--- | :--- |
| planner | most screens are tasks, a day, a board | OpenTodo demo snapshots (mirror `demo.open-todo.app`) | `ot-today` `ot-upcoming` `ot-inbox` `ot-anytime` `ot-list` (a project) `ot-board` `ot-week` `ot-month` `ot-views`; phone: `ot-today-m` `ot-upcoming-m` `ot-inbox-m` `ot-anytime-m` `ot-day-m` `ot-views-m` (the 390 px snapshots) |
| neon | pro app, mood `techy` | Neon console, signed in (owner's browser, read only) | `nn-projects` (usage strip over a table: also the chart page) `nn-branches` (table) `nn-project` (panel + info rail: detail) `nn-settings` (settings and form) |
| vercel | pro app, mood `dark` or `bold` | Vercel dashboard, signed in | `vc-overview` (usage panel, project cards: also the chart page) `vc-deployments` (table) `vc-detail` (one deployment) `vc-settings` (settings and form) |
| factory | any other pro app (a budget, a back office of numbers) | this factory's own UI, `scripts/dev.sh` | `fx-usage` (chart) `fx-board` `fx-logs` `fx-feedback` `fx-overview` (detail) `fx-connections` (settings) `fx-settings` (form) |
| app | every other app (a clinic, a bakery) | FlyBudget demo (mirror `flybudget.org`) | `fb-budget` (used / limit rows) `fb-transactions` `fb-goals` `fb-home` (chart) `fb-reports` `fb-accounts` (detail) `fb-settings` `fb-add` (form) `fb-recurring` (calendar) |

Layout to page, inside a look: list, chart, detail, settings, form, board, calendar. A layout a look has no page for borrows the
nearest page of another look: **board** is `fx-board` for neon, vercel and app; **calendar** is `ot-week` for neon, vercel and
factory; a planner's **chart** is `fb-reports`. Every layout of every look has a template, so the drawn flavours are never reached.
Names choose among lists and calendars: upcoming, inbox, anytime, project, month, goals, feedback, projects.

Every template carries six navigation links (a mock has at most six screens), a brand and a title box. A narrow window hides the
sidebar and shows its links as a strip of pills (`.mk-mnav`); the link of the shown screen takes the look of the page's own active
link, and the page's own active link takes the look of the others.

## How they were built

`scripts/site-snapshot/templates/dashboard.json` holds the `dash-ot-*`, `dash-fb-*` and `dash-fx-*` entries; `node build.mjs <id>` rebuilds them. The factory pages
need `scripts/dev.sh --no-vite` running and a signed-in Playwright state in `$T12_STATE` (sign in as dev@local.test). The Vercel and
Neon pages are not in `dashboard.json`: a script cannot sign in. They were read in the owner's own browser through a tab opened for
the purpose (read only, closed afterwards) by running `snapshot.mjs --print-extract` in it with `scrubAccount: true`, then
`snapshot.mjs --raw file.json - <out> --name dash-vc-… --side-nav 6 --side "<sidebar css>" --mobile-nav --unclip --forbid "<names>"`.
Fonts came from the browser's cache (`fontData`), styles blocked by CORS through the DevTools protocol. The forbidden words were every
project, team, domain, e-mail and id seen; `TestAccountTemplatesKeepNoNameFromTheAccount` checks the committed pages.

Tool flags added to `snapshot.mjs` (all off unless given; the three older templates build as before): `--side-nav N`, `--side`,
`--mobile-nav`, `--keep-svg`, `--unclip`, `--scrub-account`, `--click`, `--wait`, `--scheme`, `--storage`, `--height`, `--brand-el`,
`--brand-new`, `--app-roles`, `--nav-w`, `--nav-left` (`--css` is the shared one); `build.mjs` accepts `"url"` entries (a running app).
Three of them were renamed when the families were merged because another family uses the name differently: `--scrub-account` (was
`--scrub`, which the blog and portfolio use for every word of the page that is not a slot), `--brand-el` (was `--brand`, the phone
app's text-is-the-brand) and `--app-roles` (was `--roles`, portfolio's, which separates rules with `;`). What they do is in the header
of `snapshot.mjs`. In app mode (`--side-nav`) the tool also: groups a row's texts separately, keeps calendar days, months and hours
literal, rewrites neutrals so a dark source page works on a light project (`light-dark()`), keeps a dark panel dark on a dark project,
and recolours single-hue charts onto the primary.

## What the page cannot do any more

Scripts are gone, so: menus, popovers, tabs, sort and filter, drag, the quick-add composer, toggles and the "Calendar / List" switch
do nothing. Charts are the chart as it stood in the snapshot (shapes recoloured, axis words other than figures and dates removed): they
never reflect the project's figures; a chart that was empty in the source (Neon monitoring) was not used. A board is a board of the
source's columns; cards cannot move. The sidebar's links beyond the screens, and the filler rows around them, are words from the
Copywriter's lists. Text boxes keep the source's length: a long headline is cut at a word to fit a short title box ("Today").

## Known gaps

- Where the shell comes from another look (board, calendar, a planner's chart) the frame changes when the reader reaches that screen.
- Neon's Inter (350 KB) is over the font budget, so Neon pages draw in the fallback sans.
- `fb-home` on a phone and `fb-reports` on a tablet scroll sideways by up to 100 and 230 px (a chart wider than its box), and
  `vc-deployments` on a phone by 18 px.
- The Vercel pages are 550 to 860 KB of HTML each (a 220 KB stylesheet); `fx-overview` has 360 boxes.
- Colours the source gives its own meaning (status red and green, a violet chart) keep their hue when no project colour is near.
- Not built: a Vercel or Neon page with a real chart (the account is on a free plan and its graphs are empty), a signed-in OpenTodo
  settings page or task page (only the demo's snapshots exist).
