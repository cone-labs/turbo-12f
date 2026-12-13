# Site templates: countdown (wedding, launch, party, New Year)

The countdown family draws its pages from two real sites, one for each look the drawn flavours had
(`siteForCountdown`, `internal/ui/mockui_site_countdown.go`). The drawn flavours stay for the owner's cutover; no screen of
this family reaches them any more.

## Looks and pages

The look is the drawn pages' own choice (`cdLook`): moods `elegant`, `warm`, `calm`, and `festive` with a serif or rounded font,
and an unnamed mood with a serif or rounded font, are the **elegant** look; `bold`, `techy`, `playful`, and every other mood on a
sans or display font, the **bold** look. A screen is read as the drawn pages read it (`cdKindOf`): a screen with a target date
(or the first screen) is the **opening**, a screen without a target that lays out as a form is the **reply**, any other screen is
a **schedule** when half of its items have a time, and **facts** otherwise. Desktop, tablet and mobile take the same template; all
four are responsive.

| Template | Look | Page it is cut from | Used for |
| :--- | :--- | :--- | :--- |
| `countdown-aisle-home` | elegant | Aisle example wedding: masthead (names in three lines, date, place, clock) and the itinerary | the opening: the names, the clock to the target, the schedule |
| `countdown-aisle-schedule` | elegant | same page: the itinerary chapter | a later screen whose items have times |
| `countdown-aisle-list` | elegant | same page: the "where to stay" chapter (name, address line, note) | a later screen of facts: travel, hotels, dress |
| `countdown-aisle-rsvp` | elegant | same page: the reply chapter (two answers, send button) and the questions list | a form screen: the two answers, then the fields as a list |
| `countdown-config-home` | bold | Figma Config 2027 landing page: header and facts strip, early-bird band, "at a glance" list, highlights | the opening: brand block, facts strip, call to action, clock, the schedule as tickets with the time on them |
| `countdown-config-schedule` | bold | same page without the picture: header, strip, highlights | a later screen whose items have times |
| `countdown-config-info` | bold | same page without the picture: header, strip, "why attend" (heading and paragraph blocks) | a later screen of facts |
| `countdown-config-register` | bold | same page without the picture: header, strip, "select your ticket" (dashed boxes with a button) | a form screen: one box per field |

The mirrors hold one page of each site, so the other pages come from other chapters of the same page. The mirror of the Config page
holds no other page that renders (its register and FAQ pages are only a payload for the site's script).

## What the renderer adds

A countdown page says things a pool of words cannot say (the date of the event, the time of each item), so a template carries
markers that `cdSiteTokens` (`mockui_site_countdown.go`, called once from `siteDoc`) fills:

- **The clock.** `data-target="{{target}}"` on the clock and `data-u="d|h|m|s"` on its four figures; the viewer's `frameScript`
  fills and ticks them, so the page counts down to the screen's `Target` (checked in a headless browser: the seconds fall
  by two in two seconds, and each spec's page shows its own days). Aisle shows days and hours only; the template adds minutes and
  seconds.
  Config has no clock; its "75+ speakers, 50+ sessions" list is the clock (days, hours, minutes, seconds in the same type).
- **Rows.** The tool keeps one row of a list (an itinerary row, a ticket card, a question) between `<!--mk-row-->` markers; the
  renderer repeats it for every item of the screen with `{{r.title}}`, `{{r.meta}}`, `{{r.text}}`, `{{r.hint}}` (text, else
  meta) and `{{r.line}}`. A schedule therefore shows each item once, in order, with its own time.
- **Menu.** `--nav-row` turns one element (the Aisle "Chapters" button; the Config header link) into the link to a screen and
  repeats it for every screen, with `aria-current` on the shown one. Aisle's own menu is a button and Config's has three links.
- **Event words.** `{{date}}` (the opening's target day), `{{place}}` (its tagline when that reads as a place, else the time),
  `{{time}}`, `{{count}}` ("6 events"), `{{brand}}`, `{{name}}`, `{{headline}}`, `{{tagline}}`, `{{eyebrow}}`, `{{cta}}`,
  `{{subhead}}`. Every screen speaks of the one event, so a later screen takes the date and place of the opening.

## Tool flags added (`scripts/site-snapshot/snapshot.mjs`, all additive; without them the output is unchanged)

`--clock sel`, `--rows sel --row-fields "title=sel;meta=sel;text=sel;hint=sel;line=sel"`, `--nav-row sel`, `--set "sel => text | …"`
(text that is not a slot, or a `{{token}}`), `--replace "sel => html | …"`, `--enable sel`, `--drop` (existing), `--css rules`,
`--dedupe-copies` (a rolling hover label drawn twice is one slot, not two halves of the text), `--scrub` (removes
`aria-label` and `title`, which carry the original site's words, and every other word that is not a slot; the clock's labels, `--set`
and `--replace` text and `{{tokens}}` stay), `--inline-colours` (maps colours written in `style="--x:#hex"`
attributes: Aisle sets its whole palette that way, so without it the page ignored the project's colours), `--fonts "A,B"`
(embeds exactly these families, one file once for all the weights it serves: an Aisle page carries 120 KB of fonts instead of 240 KB,
and its serif, which the default budget never reached, now draws the names). Rebuilding `cloudflare` with the changed tool
gives identical slots and a page that differs only in an animation `will-change` style (page timing noise); `tines` and `vercel`
rebuilt differ by one byte and by the palette file's `source` path.

## Made the project's

- Aisle: the page's neutrals follow the project (a dark project gives a dark page); the one accent (the `&`) and the two dark
  buttons take the project's primary (`--css` in the entry). The names come from the headline (a title cut over three lines).
- Config: the picture is a field in the primary with the brand as block letters (the real page's picture is the word in
  pixels), the footer logo the same; the images of the highlights become the time of the item in block figures.
- Words kept static: the two answers "Yes, I will be there" / "Not able to", the clock labels, a few chapter labels ("Schedule",
  "Time left", "Details"). No word of either site is in a template: `TestSiteCountdownTemplatesKeepNoWordOfTheirSources`.

## Looked at

Every sample (`cdSamples` plus a bold wedding with a programme), in its own colours, a dark palette and a grey primary, at 1280,
768 and 390 wide: `T12_MOCK_HTML_DIR=/tmp/site-countdown/html go test ./internal/ui -run TestWriteSiteCountdownSamples`, then the
pages in a headless browser. No horizontal overflow at any width; text on the primary is `readableOn` it (at least 4.5:1,
`TestSiteCountdownTextOnThePrimaryReads`).

## Known gaps

- The drawn centred variant for `festive` and the rounded corners for `playful` (`cdLook.centre`, `.round`) have no template;
  festive uses the left-aligned Aisle page, playful the square Config page.
- One look has one page per kind of screen. A form screen's fields become list rows (Aisle) or boxes with a button each (Config),
  not inputs; the templates have none.
- Config's facts template shows the item's title and text, not its meta (the "why attend" blocks have no third line); Aisle's
  list shows title, meta and text.
- Config's footer keeps the brand block and the row of screen names; its two columns of links are dropped, because a screen
  has no words for them.
- Aisle's bar lists the screens as small capitals between the brand and the button; on a phone the brand is hidden and the links
  wrap onto a second line when a spec has more than about three screens.
- Aisle has a second template on its site (Letterpress); only the Quaderno page is in the mirror.
