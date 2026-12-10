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
- **No bottom trim bar, no drop shadows, no gradients on surfaces.** The factory uses a `10px` plum trim only at the
  foot of a card; a mock page has no card to hang it on.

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
| Phone app | Mobile draws a full-bleed phone with a floating pill tab bar and a round add button (OpenTodo, Finch); Desktop and Tablet draw the same app at their own width as a rail and a main panel, never a phone on a field. A calm mood draws a progress ring card, a playful one round pips and a reward moment. | A phone frame in a 1280px window says the mock is not the product the person asked for. |
| Landing | The page borrows one real site, chosen from mood, page brightness and the primary's saturation (`landingFlavourOf`), and its first viewport is drawn to look like that site at a glance (`design/mock-references/landing.md`, "Round two"): `smooth` (easehealth: tinted tiles, serif display), `neon` (cloudflare: a full-bleed rounded primary plate with a dotted texture and a pale sun, a huge centred white headline, a white pill, then a dotted map of the items and hairline cells), `minimal` (vercel dark: a three-column hero with a glowing triangle, a row of wordmarks, stories with a drawn dark app window each) or `cute` (tines: a giant centred headline in one ink on cream, a serif line, a wordmark row, two mono pills, a lavender product window with flowers, hue-outlined cards). Every design draws the project's flavour in its own colours; the primary is the plate (neon), a single accent on neutral black or white (minimal) or the one ink (cute). Product windows are HTML built from the screen's own items (sidebar, prompt box, rows, toolbar dots), never grey bars. The first screen with three or more items ends in the headline and action again; the nav's slot is a link to the next screen, so the hero stays the one primary button. | The owner scored the first round of neon, minimal and cute "didn't capture the main design": the references are a colour field, a composition and a type size before they are a section outline. A nav pill repeating the action would be a second primary action, and white on a saturated plate is under 4.5:1, so small text on the plate is ink and the lede grows to large text. |
| Shop | Drawn after two real stores (`design/mock-references/shop.md`): warm, festive, playful and elegant follow Volare Bread (one ink on cream, an announcement bar, cards with no box, a ruled product box, a hairline cart column); techy, bold and dark follow Shopify Horizon (4/5 plates, left-aligned title and price, a quantity box beside Add, a summary panel); calm takes Horizon's layout with Volare's text cart. Three columns on a shelf, two across on a phone. | A shop that looks like a generic card grid says nothing about the brand; both references keep one button style and let the product picture lead. |
| Countdown | Two flavours chosen from mood and font (`design/mock-references/countdown.md`). Elegant (elegant, warm, calm, or a serif or rounded font): the headline as names at display size, `date · place` on one line, one large square action, a quiet four-up clock, hairline chapters with the label in a left column; festive centres the opening and stacks the chapters. Bold (bold, techy, playful, or a sans, display or mono font): a strip of date, place and the action above a statement, then a dense clock. Both: the action sits before the clock, the clock has one caption naming its target and stays one row of four on a phone, later screens are chapters without a clock, and the reply screen is two answers (elegant) or one dashed register box (bold) with the fields. | The spec has no place field: a short tagline that is not a sentence is the place, a longer one is the line under the date. The reader should reach the action before the numbers, and the schedule's key fact is its time. |
| Blog | Drawn after a real site by mood (`design/mock-references/blog-portfolio.md`): warm, calm, festive, playful and bold follow Anthropic Engineering (a serif statement, a featured row from three posts, a four-column grid of square flat-colour plates with the date above and a 16px title, no deck); techy and dark follow Linear Now (hairline gutters between three columns, 16:9 outline plates, an 18px title over a 14px description over a 12px date pinned to the bottom, an archive list after the sixth post); elegant follows Maggie Appleton (bordered paper cards, a light subtitle). An article is a centred header, a hero plate and a `34em` (Linear: `39rem`) column at 16px / 1.55 to 1.7, its sections or its comment thread, and a one-row footer of screen links. | A 16px title under an 18px lede reversed the hierarchy; a card grid of 2:1 pictures with a deck each read as a list, and a post page drawn as the home page had no reading column. |
| Portfolio | Warm, calm and elegant follow Samuel Kraft (one `42rem` column of 2:1 dark pictures, a name and two sentences above); the other moods follow Pentagram (an airy 64px title, a count line, and a 12-column grid whose rows are three small tiles, a small and a wide one, or a full one, 3:2 pictures with a title, a muted line and a year under each). A case study keeps the facts as a row of two to four cells over a 2px primary rule (Layout), or a list from five. | Six small tiles in a grid said nothing about which work leads, and a 2fr/1fr sidebar of facts left the left column empty. |
| Habit streaks, any ratio of 2 to 14 whole days | One pip per day, filled for the days kept; money and large totals stay a single bar. | `6 / 7 days` is seven things, and a continuous bar hides that. |
| Forms | A field with only a hint shows the hint inside the box; a field alone on its row spans it; the submit button is large, and full width in a narrow container. | An empty box with its hint under it looked broken, half rows looked unfinished, and a small left button is hard to hit on a phone. |
| Rows | The `kerb` edge on a row is 6px wide. A failed row's mark holds a cross, a done row's a tick. | At 3px the slanted stripes read as noise, and a ring that only changes colour tells a colour-blind reader nothing. |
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

- Boxes inside boxes, heavy borders everywhere, a card per row.
- Emoji as icons; every illustration drawn from the item's own picture or a plain geometric plate.
- Truncated short labels, mono-font chips, ALL-CAPS letter-spaced labels.
- Gradient text, glow, confetti and fireworks, glass blur, drop shadows.
- A chart on a screen whose items are not numbers; four key numbers and a "recent" list on every page.
- A grid that does not match the data (two columns for a four-quadrant matrix) and a large empty area under short content.
- Two primary buttons on one screen; the primary action repeated in the header and again below the list.


## Flavours drawn after a real site may use that site's decoration

The bans above (gradients, glow, shadows, uppercase, letter-spaced labels, a fixed type scale) describe the factory UI. A landing flavour is a different brand: neon, minimal and cute may use whatever their live reference uses (CSS gradients and glows, a dotted texture, big `clamp()` display type, container-unit type inside a drawn product window, uppercase mono labels, pill shapes, soft shadows), scoped to `.app[data-fl="..."]`. What does not relax: one self-contained document (no network URL, no `@import`, no image, font or script file, no emoji; art is CSS and inline SVG), colours only from the validated theme, AA contrast (4.5, 3 for large text), no horizontal overflow at 390, 820 and 1280, and one primary button per screen. `TestEveryTemplateSpeaksTheSharedScale` skips only those flavour stylesheets (`withoutFlavourDecor`); `TestLandingFlavourStylesheetsStaySelfContained` and `TestEveryFlavourKeepsItsTilesAndHuesReadableInEveryPalette` hold the rest.
