# Site templates: the phone app family

Family `mobile-app` (`rolecontext.TemplateMobileApp`), chosen in `internal/ui/mockui_site_mobile.go` (`siteForMobileApp`).
Source: the OpenTodo demo app, mirror `demo.open-todo.app`. The mirror holds static DOM snapshots of the signed-in demo
(`/snapshots/otd-*.html`: Today, Inbox, Upcoming, Anytime, Calendar day, week and month, Views, a project as list and as board),
six of them also captured at 390 wide. These are the pages the owner rated 60 % when they were drawn by hand, and they are
the app the drawn phone flavour copied.

One page covers all three devices where the app is responsive: the 1280 capture carries both the sidebar layout (from 768 px)
and the phone layout (tab bar, round add button), so a tablet, a desktop and a phone all see the app as it draws itself at
that width. The six pages that have their own phone DOM (the cards above Today, the phone calendar) are captured at 390 and
used on a phone only.

## Templates

| id | page of the demo | used for |
| :-- | :-- | :-- |
| `app-today-m` | Today at 390 | phone: a list (default), a chart (the cards Up next, Done today, Late stand for progress) |
| `app-inbox-m` | Inbox at 390 | phone: an Inbox, messages, or a list of up to two items |
| `app-upcoming-m` | Upcoming at 390 | phone: a list named upcoming, week, plan, agenda with five or more items |
| `app-anytime-m` | Anytime at 390 | phone: a list named projects, friends, backlog, library with seven or more items |
| `app-calendar-m` | Calendar, day, at 390 | phone: every calendar (week and month are too wide for a phone) |
| `app-views-m` | Views at 390 | phone: settings and forms (rows of a name and a value) |
| `app-today` | Today at 1280 | tablet, desktop: a list (default) |
| `app-inbox` | Inbox | an Inbox, messages, a list of up to two items |
| `app-upcoming` | Upcoming | as `app-upcoming-m` |
| `app-anytime` | Anytime | as `app-anytime-m` |
| `app-week` | Calendar, week | tablet, desktop: every calendar |
| `app-month` | Calendar, month | desktop: a calendar named month (a tablet is too narrow for it and gets the week) |
| `app-board` | a project as board | every device: a board |
| `app-project` | a project as list | tablet, desktop: a detail page and a chart |
| `app-views` | Views | tablet, desktop: settings and forms |

A list takes the page its name says (`hasAny(screenWords, …)`) when it has the rows to fill it, otherwise the page nearest in
size, so a two-item list is not drawn ten times over. The pages hold 2 (Inbox), 4 (Today), 6 (Upcoming) and 10 (Anytime) rows.

Every layout of the family has a page; the drawn flavour is never reached. Nearest-page choices, in short: a form is the Views
page (rows of a label and a value), a detail is a project page, a chart on a tablet or desktop is the project page and on a
phone the Today page with its cards.

## What was done to the pages

Flags are shared in `scripts/site-snapshot/presets.json` (`@opentodo-desktop`, `@opentodo-phone`), the tool's new flags are
described at the top of `snapshot.mjs`. All are additive; rebuilding the Cloudflare, Vercel and Tines templates gives the same
files as before (Vercel was compared byte for byte).

- `--nav`: the sidebar and the tab bar are the screen switch. Items are numbered within their parent (so a sidebar and a hidden
  tab bar both start at 0), the first text of each is the screen's name, and the item the page shows as current is rewritten so
  `aria-current="page"` (put on the shown screen) styles it: the highlight follows the screen.
- `--nav-extra` (phone only): the menu and more buttons also switch screens, so a spec with five or six screens has a link to
  every one although the tab bar holds four.
- `--brand`, `--brand-add`, `--brand-bar`: the workspace name and the version line (desktop) are the brand; on a phone the brand
  is a title between the menu and more buttons, and above the header on the pages that have no menu button.
- `--literal`: counts, times, weekdays, hours, the month grid's header, the view switch (Day, Week, Month) and the sidebar's
  section names stay as they are. They are numbers and chrome. Every other word is a slot (`TestMobileAppTemplatesKeepNoWordsOfTheirSource`).
- `--role` and `--solo`: row titles are `heading` (the screen's items, in order), the date line is `eyebrow`, the briefing is
  `lede`, section names are `eyebrow`, buttons are `cta`; every text of a row is its own box, not one text cut over the row.
- `--placeholders`: the quick-add field's placeholder is a slot (`cta`), so it reads the screen's own add button.
- `--merge`: the briefing's coloured spans are one text.
- `--drop`: the demo banner, sr-only text, invisible measuring spans, and (phone) the closed sidebar drawer.
- `--strip-attrs`, `--forbid`: tooltips, labels and avatar initials that name the demo account are removed; the build refuses a
  page that still holds the account's names. The files keep only slot lengths.
- `--fix`: sticky offsets the app's scripts measured (`pins:sticky`) are made static, because the briefing now has another
  height; the timeline of a day or week starts at 08:00 instead of 01:00 (the page ends up with empty hours otherwise);
  event titles take the text colour (a dark hue on a dark palette was unreadable).
- `--min-len title:32`: a long headline is not cut to the length of "Work".

## Known gaps

- **No playful look.** The Finch site (`finchcare.com`) is one hero whose scene (sky, sun, clouds, pets) is CSS backgrounds
  and cut-out pictures; as a template it is a blank sky with a circle, so it is not used. A playful, festive or warm mood
  changes the colours only (the drawn Sprout flavour is not reproduced). The only playful-looking page is the phone Today page
  with its cards, which is also the phone default.
- **Tablet week** shows four of seven days (the app scrolls sideways at that width; so does the original). Tablet month is
  not used for this reason, and a phone never gets week or month.
- **A short list repeats its words** when the page has more rows than the spec has items; the Copywriter's lists fill the rest.
  The page is picked by item count to keep this small.
- **Sidebar of a spec with fewer than six screens** repeats screen names in the last entries (the sidebar has six).
- **Dark palette**: a few hue-coloured labels the tool keeps (a project's colour dot, the tag chips) stay in their original
  hue; the event titles that were unreadable now take the text colour, two small labels in the narrowest week blocks do not.
- **Sample pages are demo data**: the page shows a briefing, due dates and effort estimates (`2h`, `13:00`) of the demo; these
  numbers are not filled.
