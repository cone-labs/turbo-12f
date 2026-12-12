# Mock templates: lessons from the factory UI

The mock UI is what a person approves before anything is built. It is drawn by `internal/ui/mockui_*.go` and must look
like the same family as the factory it is shown in. These are the rules the factory UI already follows, measured on its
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
| Dashboard | Drawn after two open-source apps with public demos (`design/mock-references/dashboard.md`): FlyBudget for budgets (a `16rem` rail, `2.25rem` items with a 2px-edge active state and counts, a key-numbers block under the first group, category rows with a 3px bar and a remaining pill, a `20rem` sticky summary column that moves above the list on a phone; the bar is the primary colour below 80%, warn from 80%, ok at exactly 100%, bad above) and OpenTodo for planners (a tinted ground behind an inset panel, a one-line header with a sentence under it, a `3.25rem` composer, section bands with count pills, `36px` rows, `18rem` board columns, `3rem` per hour on the day grid). On a phone the screens are a strip that scrolls the current tab into view and keeps a focused tab clear of the fade. | The first pass drew rules, not a product; these two show how a rail, a budget row and a task row are really built, and the spec has the data for each part. |
| Dashboard, pro | Dashboards of numbers (a budget, usage, metrics) and any techy, bold or dark dashboard are drawn as a hosted developer product (`design/mock-references/dashboard-pro.md`, `proApp`): the first screen is a chart or a list of amounts, or more than half the screens are, or the mood is techy, bold or dark; chosen per app so the shell is stable. Vercel's dashboard (a `16rem` sidebar with the team switcher, `Find` and an icon nav; a `3.5rem` bar with the screen name centred and the one primary action; `#0a0a0a` cards on `#000` with a 6px radius; a `Usage` card of rings, an `Alerts` card, a card per row with a ring at the corner; measure cells over an area chart; dot-and-word states; on a phone a floating pill and a popover drawer) for every mood but techy, Neon's console (a chrome bar with search, a sidebar with a selector and an outline button, an inset panel, a breadcrumb under the title, a 292px key/value rail, a table with a header row, a peach limit banner) for techy. Rows of different units are never added; a chart of them is each row's share of its own limit. It uses what its references use and the older bans forbade: a faded area under the chart line, a dashed limit line, one shadow under the phone's floating pill and drawer. | Both are the dashboards the owner works in all day and marked the first budget down against; one shell with a ring, a bar and a figure per row reads as a product, a rail of bordered rows reads as a form. |
| Landing | The page borrows one real site, chosen from mood, page brightness and the primary's saturation (`landingFlavourOf`), and its first viewport is drawn to look like that site at a glance (`design/mock-references/landing.md`, "Round two"): `smooth` (easehealth: tinted tiles, serif display), `neon` (cloudflare: a full-bleed rounded primary plate with a dotted texture and a pale sun, a huge centred white headline, a white pill, then a dotted map of the items and hairline cells), `minimal` (vercel dark: a three-column hero with a glowing triangle, a row of wordmarks, stories with a drawn dark app window each) or `cute` (tines: a giant centred headline in one ink on cream, a serif line, a wordmark row, two mono pills, a lavender product window with flowers, hue-outlined cards). Every design draws the project's flavour in its own colours; the primary is the plate (neon), a single accent on neutral black or white (minimal) or the one ink (cute). Product windows are HTML built from the screen's own items (sidebar, prompt box, rows, toolbar dots), never grey bars. The first screen with three or more items ends in the headline and action again; the nav's slot is a link to the next screen, so the hero stays the one primary button. | The owner scored the first round of neon, minimal and cute "didn't capture the main design": the references are a colour field, a composition and a type size before they are a section outline. A nav pill repeating the action would be a second primary action, and white on a saturated plate is under 4.5:1, so small text on the plate is ink and the lede grows to large text. |
| Phone app | Mobile draws a full-bleed phone with a top bar (menu, the app's name, more), a floating pill of four icon tabs and a round add button (OpenTodo calm, Finch playful); Desktop and Tablet draw the same app at their own width as a rail and a main panel, never a phone on a field. A calm mood draws OpenTodo's three cards on a day (up next, done today as a ring, late) and a week strip on a list of days; a playful one draws Finch's scene, status card, count sentence and goals as pills (see "Planner and phone flavours" below). | A phone frame in a 1280px window says the mock is not the product the person asked for. |
| Shop | Drawn after three real stores (`design/mock-references/shop.md`): warm, festive, playful and elegant follow Volare Bread (a typewriter page in caps, an ink announcement bar, loaves on the ground with no box, a ruled two-cell product box with a strip of facts under it, a cart that is a drawer over the dimmed shelf); techy, bold and dark follow Shopify Horizon (a filter and sort row, 4/5 plates with a round quick-add, a flush six-picture mosaic beside a sticky buy column, size pills, a quantity box beside a black Add, a summary panel); calm follows the Shopify Craft and Dawn demos (a centred wordmark over its links, boxed cards, a large picture over thumbnails, outlined pills, Add as an outline and Buy it now filled). The spec has no variants, gallery or reviews, so they are derived: a fact whose value is a few short words is a row of pills, every other fact a row (or a strip column) with its own icon, the one product is drawn in several views; no rating or review count is ever written. Pictures are drawn per product kind (loaf, jar, mug, plant, jacket, ...) from the name, in the ramp of one project colour. Four across for eight items, two across on a phone. | A shop that looks like a generic card grid says nothing about the brand; each reference keeps one button style and lets the product picture lead, and a grey plate with a circle reads as a missing image. |
| Countdown | Two flavours chosen from mood and font, each rebuilt from the live reference's first screen (`design/mock-references/countdown.md`, round two). Elegant (elegant, warm, calm, or a serif or rounded font; Aisle): a tinted sticky bar with a drawn monogram, tracked small-caps labels and the one dark action; a masthead of tracked eyebrow, names at display size (from the headline, else from the brand; sized by the longest name), `date · place`, italic lines and a quiet four-up clock; ordinal chapters (`One`, `Two`) with the label in a left column; a closing signature with a hairline ornament; festive centres the opening. Bold (bold, techy, playful, or a sans, display or mono font; Config 2027): a header in the theme's own ground with a bracketed wordmark (brand and year), nav links with dashed underlines, a mono caps tagline and a strip of date, venue and the one action; a full-bleed field in the primary with the brand set in block letters and loose shapes drawn in SVG; then a dark page of mono labels and big light lines: the clock, glance lines derived from the schedule, picture cards with the slot in block type, a dashed ticket box that links to the next screen, a giant wordmark footer. Both: the action comes before the clock, the clock has one caption naming its target and stays one row of four on a phone, later screens are chapters without a clock, and the reply screen is two answers (elegant) or one dashed register box (bold). | The first version followed the reference's outline and drew a small headline over a dense clock; the owner scored Config 10% and Aisle 60%. What a person recognises is the first screen: Config's white header over a colour field with a giant wordmark, Aisle's bar and giant names. |
| Blog | Drawn after a real site by mood (`design/mock-references/blog-portfolio.md`): warm, calm, festive, playful and bold follow Anthropic Engineering (a serif statement, a featured row from three posts, a four-column grid of square flat-colour plates with the date above and a 16px title, no deck); techy and dark follow Linear Now (hairline gutters between three columns, 16:9 outline plates, an 18px title over a 14px description over a 12px date pinned to the bottom, an archive list after the sixth post); elegant follows Maggie Appleton (bordered paper cards, a light subtitle). An article is a centred header, a hero plate and a `34em` (Linear: `39rem`) column at 16px / 1.55 to 1.7, its sections or its comment thread, and a one-row footer of screen links. Round two (live-site pass): the paper blog adds the reference's pill header, a bold-subject statement with a black inline tile, a carousel row with a 01 / 03 pager, a mono count and a Most recent / Grid view / search toolbar, hatched print-palette plates (`paperArt`: 18 compositions, nine grounds, eleven inks, multiply overlaps, a rough edge), a figure and a table-of-contents bar in the article and a dark footer; Linear adds its tab row, eight hairline thumbnails and a timeline for the archive. | A 16px title under an 18px lede reversed the hierarchy; a card grid of 2:1 pictures with a deck each read as a list, and a post page drawn as the home page had no reading column. |
| Portfolio | Warm, calm and elegant follow Samuel Kraft (one `42rem` column of 2:1 dark pictures, a name and two sentences above); the other moods follow Pentagram (an airy 64px title, a count line, and a 12-column grid whose rows are three small tiles, a small and a wide one, or a full one, 3:2 pictures with a title, a muted line and a year under each). A case study keeps the facts as a row of two to four cells over a 2px primary rule (Layout), or a list from five. Round two: Pentagram is a 60px header with a serif wordmark, a 52px title, 3:2 covers drawn as believable projects (`coverArt`: a stacked wordmark, a broken word, loose sheets, a mark on a colour field, a gradient poster, a lit dome, a type specimen, a page spread, an engraved disc, outlined initials) and a black footer with the studio name across the page; Samuel Kraft is a `598px` column of Inter-sized `14px / 500` text, `#111` 2.11:1 plates carrying a glossy app icon, and a case study whose pictures are tablets and phones on a wide pale panel. | Six small tiles in a grid said nothing about which work leads, and a 2fr/1fr sidebar of facts left the left column empty. |
| Habit streaks, any ratio of 2 to 14 whole days | One pip per day, filled for the days kept; money and large totals stay a single bar. | `6 / 7 days` is seven things, and a continuous bar hides that. |
| Forms | A field with only a hint shows the hint inside the box; a field alone on its row spans it; the submit button is large, and full width in a narrow container. | An empty box with its hint under it looked broken, half rows looked unfinished, and a small left button is hard to hit on a phone. |
| Rows | The `kerb` edge on a row is 6px wide. A failed row's mark holds a cross, a done row's a tick. In a task list (a planner or the phone app) the ring also carries priority as OpenTodo draws it (failed: red ring with a 55% fill, needs you: orange with a light fill, doing: blue and empty, none: grey and empty) and has no kerb; the red date and the screen reader's status say it is late. | At 3px the slanted stripes read as noise, and a ring that only changes colour tells a colour-blind reader nothing. In OpenTodo the fill says urgency; the shape (cross or tick) keeps state from being colour alone. |
| To-do and habit lists | On a screen whose id, name, headline or action says to-do, task, habit, checklist, streak, chore, routine or reminder, with three to fourteen rows and at least one done: a line `1 of 5 done` with one pip per row above the quick add. Invoices, inboxes and other status lists do not get it. | A list should say how far along it is without counting, but `Paid` is not a task being done. |

## Planner and phone flavours (round two)

The owner scored the planner and the phone app at 60% against OpenTodo and Finch. Round two was measured on the live demo
(`demo.open-todo.app`, 1280 and 390 at 2x) and on Finch's store screenshots, not on offline mirrors; the numbers are in
`design/mock-references/dashboard.md` and `mobile-app.md` under "Round two". What the mock changed, and why it was 60%:

| Gap | Fix |
| :--- | :--- |
| A row was a ring, a title and one grey line | A row is cells read from the task's detail (`parseTask`): a time column, the title with a repeat mark, a project dot and name, label chips, an estimate with a clock, a date with a calendar, a chevron. All bands of a screen share one set of columns. Under `44rem` of page width the cells wrap under the title as one muted line, with the tag and repeat icons, as OpenTodo does on a phone. |
| Glyphs were dots | One inline icon set in `mockui_icons.go`: 24px grid, 1.5px stroke, round caps, no emoji. Rail items, tabs, the composer's four tools, header tools, row cells and the calendar bar draw from it. |
| The rail was brand and links | A workspace head (initial, name, chevron, search, add), the Tasks well, icons and counts on every screen, a Projects group (each project the tasks name, with its open count; shown only when a project repeats), Settings pinned to the foot. The active item is a fill, with no bar. |
| The title block | Title 28/650 with the date beside it (a day above it on the phone), then a sentence: the first clause in ink, what is late in red, the rest muted. Quiet filter, display, more and help tools sit at the right when the page's action is the quick-add bar. |
| The calendar was grey boxes | A compact header under a full-width hairline with back, Today, forward and Day / Week / Month; an all-day well; blocks tinted by project with a 3px edge, a title and `10:00-11:00 1h`; 15-minute minor lines. |
| The board | Column head with a count pill, add and more; cards with a ring, a title and a muted line (date, estimate, repeat, project, chips); a dashed column to add another; the quick-add bar above it. |
| The phone had no day summary | Up next (the first open timed task, its time at 28px), Done today (a ring and `n/total`), Late (a red disc and the count, only when something is late), a week strip of the days a list is grouped by (tile per band, up to three dots), a gradient behind the top. |
| Finch was a green row with a tick | A scene (sky, sun, clouds, hills that melt into the ground, a round pet, a tree that grows with what is done), a status card (`n of m done`, the coins they paid, a dashed track from a bolt to a star), the count sentence with a calendar tile, a ruled `START THE DAY` with a chevron chip, goals as white pills with a grip, a picture tile, the reward and a chunky check with a lip. Progress is areas: a white card with a round picture and a row of day pips, tall for a kept day and hollow for a missed one, and a dashed card to start another. The ground is a tint of the primary, the sky a tint of the secondary. |

Rules this round changes, each with its reason:

- **A flavour may use what its reference uses.** Capitals with letter spacing for group labels (`Up next`, `Done today`, the rail's
  `Projects`, Finch's rule), a gradient behind the phone top, soft shadows on cards and the tab pill, and radii of `1rem`,
  `1.5rem` and `.4375rem` named as `--r-lg`, `--r-xl` and `--r-7`. `TestEveryTemplateSpeaksTheSharedScale` now accepts any
  `var(--r-` radius token, allows `text-transform` and letter spacing only in app shells, and font sizes must still come from
  a `--t-` token (`--t-11`, `--t-13` and `--t-20` were added for the measured 11.5px, 13px and 20px).
- **Still banned:** `text-overflow` (a label wraps, as `Home renovation` does in the rail), blur filters, network assets, emoji.
- **Guards kept:** one primary button per screen (the quick-add bar's, or the calendar header's), contrast of 4.5 (3 for large
  text) in Dark, Light and Project colours, no horizontal overflow at 390, 820 and 1280.
- **The week strip, the up-next card and the late card are derived, never invented:** nothing is drawn for a field the spec does
  not carry (no relative "in 53m", no avatar, no unread dots).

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


## Flavours drawn after a real site may use that site's decoration

The bans above (gradients, glow, shadows, uppercase, letter-spaced labels, a fixed type scale) describe the factory UI. A landing flavour is a different brand: neon, minimal and cute may use whatever their live reference uses (CSS gradients and glows, a dotted texture, big `clamp()` display type, container-unit type inside a drawn product window, uppercase mono labels, pill shapes, soft shadows), scoped to `.app[data-fl="..."]`. What does not relax: one self-contained document (no network URL, no `@import`, no image, font or script file, no emoji; art is CSS and inline SVG), colours only from the validated theme, AA contrast (4.5, 3 for large text), no horizontal overflow at 390, 820 and 1280, and one primary button per screen. `TestEveryTemplateSpeaksTheSharedScale` skips only those flavour stylesheets (`withoutFlavourDecor`); `TestLandingFlavourStylesheetsStaySelfContained` and `TestEveryFlavourKeepsItsTilesAndHuesReadableInEveryPalette` hold the rest.

## Art styles

A spec may carry an optional `style` (an id of `rolecontext.MockStyleTable`, catalogue and recipes in
`design/mock-references/art-styles.md`). A style draws the **Project colours** design as a technique (outlines and hard shadows,
a serif masthead, frosted glass) with the project's own words, from palette tokens derived from its seven colours. Dark and Light
stay the factory look. Without a style, nothing changes. The Context creator sets it only when the person's words or the subject
call for one, the designer may change it, and a style the person names (or a reference image) locks it. A style's stylesheet sits
between `/*flavour:style*/` markers and is exempt from the shared scale, as the real-site flavours are; the safety tests, the
slop lint and the one-primary-action rule are not.
