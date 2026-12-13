# Mock templates: lessons from the factory UI

The mock UI is what a person approves before anything is built. Most families are a page of a real website
(`internal/ui/mockui_site*.go`, `design/mock-references/site-templates.md`); the game family and the calm landing are drawn
by `internal/ui/mockui_*.go` and must look like the same family as the factory they are shown in. These are the rules the factory UI already follows, measured on its
own screens (`internal/ui/web/`, tokens in `design/tokens/tokens.css`), each with the screen it comes from. The renderer
shares one set of primitives (`mockui_style.go`: `--s1..s8`, `--t-*`, `--r`, `.row`, `.btn`, ...) so every template, app or
page, uses the same scale. `TestEveryTemplateSpeaksTheSharedScale` (`mockui_families_test.go`) fails when a template steps outside it.

## Type

| Role | Size / weight | Where the factory does it | Mock primitive |
| :--- | :--- | :--- | :--- |
| Page title | 36px (`text-4xl`) / 600 / -0.03em / line 1.1 | `All projects`, `Board`, `Settings` headers | `h1`, `--t-title` |
| Display (hero, timer) | 56 to 64px / 600 / -0.03em / line 1.05 | `text-56`, `text-64` utilities in `index.css`, the marketing site | `h1.display`, `--t-display` |
| Section heading | 16px / 600, count muted beside it | `Needs you 15`, `In progress 1`, `Finished 4` | `h2`, `.n` |
| Row title | 16px / 500 | Project and conversation rows on `All projects` | `.rt b` |
| Description, meta, breadcrumb | 14px / 400 / `muted-foreground` | Header description under `All projects`; `bakery-blog` above `Board` | `.sub`, `.eyb`, `.rt small` |
| Group label | 12px / 500 / muted | `Not in a team` in the project list | `h3.lbl` |

- **Geist Sans everywhere, Geist Mono only for numbers people compare** (`$1,120 / $1,500`, `08:30`, `#11` on a board
  card), with `tabular-nums`. Never a serif in the turbo-12f designs (the Project colours design keeps the project's own type).
- **Sentence case, never ALL-CAPS labels** (`Needs you`, not `NEEDS YOU`). No letter-spaced eyebrows.
- **Hierarchy comes from size, weight and shade, in that order.** `Reader comment` is 500 white; what it says is 14px muted.
- **Short labels wrap, they are never cut with an ellipsis.** The factory truncates only identifiers in the sidebar; a
  quadrant name or a chip does not get `Important & Urge…`.

## Space and shape

- **Spacing scale `.25 / .5 / .75 / 1 / 1.5 / 2 / 3 / 4.5rem`** (`--s1..s8`). Rows are `1rem` high above and below the
  text (`All projects` rows are 71px for two lines); page header to content `1.5rem`; section to section `2.5rem` (`space-y-10`);
  page gutter `clamp(1rem, 4vw, 2.5rem)`.
- **One radius, `--radius: .625rem`**, and one small step (`.375rem`) for things inside a control. Round controls only
  where the factory does (avatars, switches).
- **Content is centred or full width, never a narrow left column.** A reading column is `42rem` and centred; lists and grids
  use the full width (`Settings` rows run edge to edge of the content area).

## Borders versus shade

- **A hairline (`1px`, `--border`) separates rows and sections; a box is for an object you can act on.** `All projects`
  is one list with a hairline under each row, no card per row. `Settings` is key/value rows with a hairline, no card.
  Only the board draws cards, because a ticket is a thing you drag.
- **No card in a card.** If something sits inside a box, the box goes.
- **Shade, not borders, for state:** a muted row (`Finished`) is a lighter text colour on the same ground, not an outlined
  box. Fields and wells use `--muted` fill (`Search cards`), not a heavier border.
- **Signature move: the dashed plum divider** under every page header (`.turbo-plum-divider`, `2px dashed --plum-rule`).
  The mock draws it under app page headers only; hero sections do not get one.
- **No bottom trim bar, no drop shadows, no gradients on surfaces** in the factory's own designs. The factory uses a `10px` plum trim only at the
  foot of a card; a mock page has no card to hang it on.
- **A flavour drawn after a real site may use that site's decoration** (v2 rule): gradients, glows, grain, big display type,
  uppercase letter-spaced labels, pills, shadows. It stays one self-contained page: no network assets, no emoji, no script
  libraries, art drawn with CSS and inline SVG. Sizes the shared scale lacks become flavour tokens (`--t-shop-*`, `--k1..k5`, `--ls`),
  so every `font-size`, radius and spacing still names a token; `text-transform` is allowed, `text-overflow`, `backdrop-filter`,
  `background-clip`, `filter:blur` and `text-shadow` are not. Unchanged guards: validated colours only, no horizontal overflow at
  390, 820 and 1280, AA text contrast in every design, one primary action per screen.

## Building blocks

- **Header**: breadcrumb or eyebrow (14px muted) / title / one muted description, actions on the right, then the divider
  (`Board`: `bakery-blog` / `Board` / `Tickets move from Backlog to Done...` / `Settings`, `New ticket`).
- **List row**: status mark, title (500) with its muted description under it, the item's own detail on the right in
  plain text, hairline below (`Needs you` rows: title, the project in muted text, `Review` at the end).
- **Action next to the information.** One primary action per screen, in the header (`Connect or create project`); a row's
  own action is a small ghost button (`Review`, `Start`). Primary (orchid) is only the primary action, the active nav
  item and links.
- **Status is a mark, a word and a colour, never colour alone**: a ring and a check with `Done`, a warning icon with
  `... is stuck and needs you` (`Needs you` list, board cards).
- **Empty states** say one thing and offer one button. The mock never invents empty-state copy: with no items the screen
  is its header and its one button.
- **Grids match the data.** Columns on the board are the stages (`Backlog / Implement / Verify / Done`); a matrix is four
  quadrants; a day is a time column with each block placed at its start and as tall as it lasts (`Agent timeline`).

## Racing cues: only with their meanings

Used sparingly, at most one or two per screen, each as in the factory (`index.css` utilities):

| Cue | Means | Factory example | Mock use |
| :--- | :--- | :--- | :--- |
| `kerb` striped edge | Needs a person now | `Needs you` rows, `Answer 4 questions` banner | Overdue or waiting item, the first quadrant of a matrix |
| `kerb-danger` | A failed check needs action | Stuck board card | Overdue / failed item |
| `racing-line` | Progress already driven | Stage line above the board columns | Budget and level progress bars |
| `track-dots` | Not reached yet | Rest of the line on `Progress` | Days still to go on a countdown |
| `chequered` | Finished | `Finished` heading, `Done` cards | A done row, a started countdown |

Do not use a cue as decoration. No cue means nothing is wrong, nothing is being waited on, nothing is finished.

## Rules per template (second pass)

Found by rendering every template at 1280, 820 and 390 in the three designs and reading each against the factory UI, the
cone-labs and Optics components it is drawn from, and the registries' own sources (table below). Registries are patterns, not
code the mock installs. `TestEveryDesignKeepsItsTextReadable`, `TestGridsNeverLeaveAnOrphanRowWhenTheCountAllowsIt` and the tests
beside them hold these.

| Template | Rule | Why |
| :--- | :--- | :--- |
| All, Project colours | The dashed divider is the project's own primary mixed 40% into its background, never the factory plum. | A purple line under a bakery or wedding page belongs to a different brand. Dark and Light keep the factory plum. |
| All | Hero headings may run `24ch`; the hero splits into text and picture from `40rem` of page width (tablet), not `52rem`. Short copy wraps with `text-wrap: pretty`. | `We are getting / married` and a 470px picture stacked under the text at 820. |
| Dashboard, phone app, shop, countdown, blog, portfolio, landing (neon, minimal, cute) | A page of a real website, cut down to one self-contained file with the project's colours and words put into it (`design/mock-references/site-templates.md`, one note per family). The mood and the screen's layout pick the template (`siteTemplateFor`). | Drawn copies of these sites never looked like them; the pages themselves do. |
| Landing, calm flavour | Drawn after easehealth.com (`design/mock-references/landing.md`): tinted tiles, a serif display headline, three app cards in the hero, a closing band on the first screen of three items or more. It stays drawn: its reference hangs on scroll-driven sections that are empty without its scripts. | The one landing look no template stands in for. |
| Game | Drawn: a 4 x 4 board with a score and a timer, or for an action game a title cabinet, a stage select and a side-scrolling stage with a hero, a shot and a boss. | No site to take a page from. |
| Habit streaks, any ratio of 2 to 14 whole days | One pip per day, filled for the days kept; money and large totals stay a single bar. | `6 / 7 days` is seven things, and a continuous bar hides that. |
| Forms | A field with only a hint shows the hint inside the box; a field alone on its row spans it; the submit button is large, and full width in a narrow container. | An empty box with its hint under it looked broken, half rows looked unfinished, and a small left button is hard to hit on a phone. |
| Rows | The `kerb` edge on a row is 6px wide. A failed row's mark holds a cross, a done row's a tick. In a task list (a planner or the phone app) the ring also carries priority as OpenTodo draws it (failed: red ring with a 55% fill, needs you: orange with a light fill, doing: blue and empty, none: grey and empty) and has no kerb; the red date and the screen reader's status say it is late. | At 3px the slanted stripes read as noise, and a ring that only changes colour tells a colour-blind reader nothing. In OpenTodo the fill says urgency; the shape (cross or tick) keeps state from being colour alone. |
| To-do and habit lists | On a screen whose id, name, headline or action says to-do, task, habit, checklist, streak, chore, routine or reminder, with three to fourteen rows and at least one done: a line `1 of 5 done` with one pip per row above the quick add. Invoices, inboxes and other status lists do not get it. | A list should say how far along it is without counting, but `Paid` is not a task being done. |

## Where each pattern comes from

Only what was read for this pass, with what it said. Source code was read for cone-labs, Optics, React Aria, Plate, assistant-ui,
Supabase, Magic UI and the Astryx centered-hero; the other Astryx templates and the Creative Tim blocks were read as their
published descriptions and block pages. React Aria is a pattern reference only (it is not Base UI); builders have no network, so
nothing here is installed by them.

| Move | Source read | What it showed |
| :--- | :--- | :--- |
| `16rem` side nav, filled active item | cone-labs `registry/cone-labs/sidebar.tsx`; Optics `registry/optics/sidebar.tsx` | `SIDEBAR_WIDTH = "16rem"` in both; `data-active:bg-sidebar-accent`, `font-medium` |
| 2px leading edge on the active nav item | React Aria `NavigationTree.tsx`; Creative Tim sidebar blocks | State shown as a leading-edge indicator, not only a row fill; a rail carrying the navigation |
| 4px track with the racing line, label left and value right | cone-labs and Optics `progress.tsx`; React Aria `Meter.tsx` | `h-1` muted track, indicator in primary; meter row is label, then value on the right |
| `x of y` with a thin bar, pips for small wholes | assistant-ui `elements/agent-plan.tsx` | Title and `{completed} of {total}` in tabular numerals above a 3px progress bar and the steps |
| Cross for failed, tick for done | assistant-ui `elements/task-card.tsx` (`TaskStateIcon`) | Each state has its own shape: check, X, ban, hollow dot |
| Form spacing, full-width submit | Supabase `password-based-auth-react` login form; React Aria `Field.tsx`; Optics `field.tsx` | Label over input with `gap-2`, fields `gap-6`, `w-full` submit; label 14px / 500, description 12px below |
| Hero: balanced display heading, one action, one picture | Astryx `template-centered-hero`; Creative Tim hero blocks | `textWrap="balance"` display heading, paired actions, one wide picture; badge, headline, lead, action, large image |
| Shelf and product page | Astryx `template-product-gallery`, `template-product-detail`; Creative Tim product-list block | Uniform tiles of media, title, line, price; gallery beside a selection column with spec rows |
| Blog cards with a picture | Creative Tim blog blocks; then measured on Anthropic Engineering, Linear Now, Maggie Appleton | Each card: picture, date or category line, title, short text; the real sites drop the text below a four-column grid |
| Type ladder 36 / 24 / 20 / 18 / 16 | Plate `heading-node.tsx`, `paragraph-node.tsx` | h1 `text-4xl`, h2 `text-2xl`, h3 `text-xl`, h4 `text-lg`, all semibold and tight; paragraph at base size |
| Landing point titles above muted text | Magic UI `bento-grid.tsx` | Title `text-xl font-semibold` over a muted line (only the hierarchy; its shadows, icons and hover motion are not used) |
| Sticky total beside the list | Astryx `template-form-two-column`, `template-detail-page` | A persistent context panel and a totals block beside the content |

Read and not taken, on purpose: Magic UI `animated-list`, `number-ticker`, `bento-grid` shadows (motion and drop shadows, see
"What to avoid"); React Bits (text animations, animated backgrounds, cursor and carousel effects: decoration); Video.js (player
controls, no field in the mock spec); Sentry Scraps (the registry files only re-export `@sentry/scraps`, so there are no tokens
to read); a highlighted pricing tier or sale price from Creative Tim (the spec cannot say which plan to highlight or an old price);
the Optics row hover fill (rows need horizontal padding, which breaks the hairline rows above).

## What to avoid (each one was in an earlier mock)

The list below is the default. A flavour that copies a real site may use what that site uses (gradients, glow, grain, uppercase labels, big display type, pills, shadows, rotated bits) inside its own sheet, marked `/*flavour:name*/ ... /*end:name*/`; the shared scale test leaves marked sheets out, and every flavour still draws one self-contained page: no network assets, no emoji, no script libraries, artwork in CSS and inline SVG, every colour from the page's own custom properties.

- Boxes inside boxes, heavy borders everywhere, a card per row.
- Emoji as icons; every illustration drawn from the item's own picture or a plain geometric plate.
- Truncated short labels, mono-font chips, ALL-CAPS letter-spaced labels.
- Gradient text, glow, confetti and fireworks, glass blur, drop shadows.
- A chart on a screen whose items are not numbers; four key numbers and a "recent" list on every page.
- A grid that does not match the data (two columns for a four-quadrant matrix) and a large empty area under short content.
- Two primary buttons on one screen; the primary action repeated in the header and again below the list.


## The calm landing may use its site's decoration

The bans above (gradients, glow, shadows, uppercase, letter-spaced labels, a fixed type scale) describe the factory UI. The calm landing is a different brand: it may use what its reference uses (big `clamp()` display type, tinted tiles, soft radii), scoped to `.app[data-fl="smooth"]`. What does not relax: one self-contained document (no network URL, no `@import`, no image, font or script file, no emoji; art is CSS and inline SVG), colours only from the validated theme, AA contrast (4.5, 3 for large text), no horizontal overflow at 390, 820 and 1280, and one primary button per screen. `TestEveryTemplateSpeaksTheSharedScale` holds the drawn pages to the scale; `TestTheCalmLandingStaysOneSelfContainedDocument` and `TestTheCalmLandingKeepsItsTilesReadableInEveryPalette` hold the rest.
