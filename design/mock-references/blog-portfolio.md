# Blog and portfolio: references for the Blog and Portfolio templates

Two templates, two parts. Blog screens: post list with a featured post, an article page. Portfolio screens: work grid, case-study page with a facts table. Each part has two picks with a different feel, plus small "donors" (a third site used for one detail only). All numbers were read with `getComputedStyle` in headless Chromium at 1280x900 and 390x800, 2026-12; colours are hex of the computed value, sizes are px with rem in brackets where it helps. Nothing here is copy, logo or photography; only structure and taste.

| Part | Feel | Pick | Entry URL |
| :--- | :--- | :--- | :--- |
| Blog | Warm paper, flat colour plates | **Anthropic Engineering** | https://www.anthropic.com/engineering (article `/research/building-effective-agents`; the old `/engineering/...` path redirects there) |
| Blog | Cool, dark, quiet cards | **Linear Now** | https://linear.app/now (article `/now/five-principles-working-with-loops`) |
| Blog donor (serif essay, elegant) | Literary, soft cards on paper | Maggie Appleton | https://maggieappleton.com/essays (article `/ai-enlightenment`) |
| Blog donor (featured row) | Light, editorial | Stripe blog | https://stripe.com/blog |
| Portfolio | Editorial studio, image-led grid | **Pentagram** | https://www.pentagram.com/work (project `/work/kyong-park-prize`) |
| Portfolio | Calm personal, one column | **Samuel Kraft** | https://samuelkraft.com/ (project `/project/bitrefill`) |
| Portfolio donor (facts row) | Loud, condensed display | Layout, Webflow template by kedd.design | https://layout-2554f9.webflow.io/ (`/projects`, `/project/syntax-co`) |

Screenshots (full page, whole document, top to bottom) are in `/tmp/refs/blog-portfolio/`: `anthropic-eng-{1280,390}.png`, `anthropic-article-{1280,390}.png`, `linear-now-{1280,390}.png`, `linear-article-{1280,390}.png`, `maggie-essays-{1280,390}.png`, `maggie-article-{1280,390}.png`, `stripe-blog-{1280,390}.png`, `pentagram-work-{1280,390}.png`, `pentagram-project-{1280,390}.png`, `samuel-home-{1280,390}.png`, `samuel-case-{1280,390}.png`, `layout-list-{1280,390}.png`, `layout-project-{1280,390}.png`. First look at every candidate (viewport shots, some mirrors): `survey/`. Lazy images were scrolled into view before each shot; the Pentagram and Stripe shots carry the cookie banner of the live site (ignore it).

Mirrors in `/home/thearesia/Projects/web-mirror-studio/sites/` (all captured, all served and checked offline). The mirror serves the page it was captured from at `/` or at its path; open the path in the second column:

| Folder | Open | Port used while studying |
| :--- | :--- | :--- |
| `www.anthropic.com` | `/engineering` | 4459 |
| `www.anthropic.com__article` | `/research/building-effective-agents` (captured after the redirect; `/engineering/...` is 404 in the mirror) | 4457 (checked: 9 images, 15,538px) |
| `linear.app` | `/now` | 4450 |
| `linear.app__article` | `/now/five-principles-working-with-loops` (the bare `/` shows a raw framework payload, use the path) | 4451 |
| `maggieappleton.com` | `/essays` | 4452 |
| `maggieappleton.com__article` | `/ai-enlightenment` | 4453 |
| `stripe.com` | `/blog` | 4455 (checked once, then shared with the Pentagram project; stop one to serve the other) |
| `www.pentagram.com` | `/work` | 4454 |
| `www.pentagram.com__project` | `/work/kyong-park-prize` | 4455 |
| `samuelkraft.com` | `/` | 4456 |
| `samuelkraft.com__project` | `/project/bitrefill` | 4457 (checked, then swapped for the Anthropic article) |
| `layout-2554f9.webflow.io` | `/projects` | 4458 (checked: 10 images, 3,383px) |
| `layout-2554f9.webflow.io__project` | `/` (it is `/project/syntax-co`) | 4458 (checked, then swapped for the list; same port) |

Serve any of them with `cd /home/thearesia/Projects/web-mirror-studio && node src/cli.js serve ./sites/<folder> --port <port>`. The Pentagram project mirror shows a "please accept cookies" veil over its video, and Webflow/Framer previews fade their content in over about 3 seconds; both are the sites' own behaviour. The mirror tool only captures the page it is given, so each article/project page is its own folder.

---

# Part 1. BLOG

## 1.1 Anthropic Engineering: warm paper, flat colour plates (primary pick)

**Why it fits.** Closest thing on the web to what our renderer already draws: one warm paper ground, near-black ink, and a grid of square flat-colour plates with a simple geometric motif (circles, bars, hatch) each in a different muted mid-tone. No photography needed, no shadows, no card boxes, no gradients. Structure is the classic blog index: statement, featured post beside its plate, then a dense uniform grid. A small bakery, a studio or a wedding journal all fit this.

**Colours.** Ground `#faf9f5`; ink `#141413`; body text `#30302e`; muted (meta) `#5e5d59`; surface (chips, pager buttons) `#f5f4ed` with border `#e8e6dc`; stronger chip fill `#e8e6dc` with border `#dedcd1`; hairline `#dedcd1`. Plate fills sampled from the tiles: sage `#7db09a`, brick `#c3655e`, mauve `#af657c`, olive `#798c5f`, sky `#72ade8`, plum `#827bbd`, teal `#4f828c`, plus a paper-coloured plate with dark shapes. Every plate is a flat mid-tone, never a gradient.

**Type** (two faces: a serif for the statement and long reading, a grotesque for everything else).

| Role | Face | Size / line-height | Weight | Letter-spacing | Notes |
| :--- | :--- | :--- | :--- | :--- | :--- |
| Page statement (h1) | serif | 38.4px / 48px (2.4rem, 1.25) at 1280; 25px / 32.5px at 390 | 400 | -0.01em | up to 4 lines, max width 1105px (the whole container); it is a sentence, not a title; a small inline black app tile sits in the sentence |
| Featured title (h2) | sans | 21.2px / 26.5px (1.3rem) | 700 | normal | margin-bottom 24px |
| Featured deck | sans | 14.6px / 21.9px | 400 | normal | colour `#30302e`, 2 to 4 lines |
| Card title (h3) | sans | 16.2px / 21px (1rem, 1.3) at 1280; 15px / 19.5px at 390 | 700 | normal | 2 lines |
| Meta (date, category) | sans | 13px / 20px | 400 | +0.01em | `#5e5d59`; date sits ABOVE the plate |
| Article h1 | sans | 31.4px / 35.8px at 1280; 25px / 30px at 390 | 700 | normal | centered |
| Article h2 / h3 | sans | 25.5px / 30.6px, 21.2px / 26.5px (22/27.5 at 390) | 700 | normal | margin-top 48px, margin-bottom 24px |
| Article body | serif | 16.6px / 25.4px (1.53) at 1280; 16px / 24.5px at 390 | 400 | normal | colour `#141413`; paragraphs 20px apart; links underlined in ink colour |
| Figure caption | sans | 16.6px / 25.4px | 400 | normal | |

**Spacing and geometry.** 12-column grid, container gutters 80px at 1280 (`5rem`) and 32px at 390 (`2rem`), column gap 16px, row gap 48px. Card = 3 columns = 264px; four across at 1280. Card anatomy top to bottom: meta line (13/20), 8px, plate 264x264 (1:1, square corners, no border), 16px, title. Card height 350. At 390 the grid is one column: card 326 wide, plate 326x326, card 390 tall, cards 430px apart (title + 48px gap). Featured row: top hairline 1px, padding 48px, left text column 268px (about 25% of the container) holding meta chips, title, deck, a `Read` chip (height 28px, padding 8/12/8/16, radius 8px, fill `#e8e6dc`, border 1px `#dedcd1`), and a pager (two 28px square buttons radius 8 fill `#f5f4ed`, "01 / 03" in mono between); the plate fills the remaining 895px, about 2:1, square corners. Below it a toolbar row (article count left; sort select, grid/list toggle, search field right) over a 1px hairline, then the grid, then a centered `See more` chip. Header: logo wordmark left, pill nav (radius full, border 1px) centered, 2 pills and an icon at the right; bottom of the page: a dark footer of accordion link rows.

**Anatomy top to bottom.** Header (pills) → statement (4 lines of serif) → featured split row (text 25% / plate 70%) → count + toolbar → 4x6 grid of date / plate / title → See more → "Explore work from other teams" carousel (4 columns of icon + title + count + sentence) → dark footer.

**Article page.** Three columns on a 1265px page: a numbered table of contents in the left rail (13/20 muted; its behaviour was not checked), prose centred at x=360, width 545px (about 33em, 62 characters at 16.6px), a 171px aside right (date, category tags, 13/20 muted). Above the prose: a centered h1 (31.4px), hero image 918x516 (16:9, radius 4px), then the body. Figures inside the prose are 545px wide, radius 4px, caption below at 16.6/25.4. At 390 the TOC and aside drop away; h1 25/30, body 16/24.5, gutters 32px.

**ADOPT (our terms).**
- Index grid: `gridCols` = 4 at 76rem for 8+ posts, 3 for 3 to 6, 2 on a tablet, 1 on a phone (as shown). Column gap `--s4` (1rem), row gap `--s7` (3rem). Our current `2/1` plate becomes `1/1` for this flavour (Linear below stays 16:9). That is the single biggest difference from what we draw now.
- Card order: meta line first (`.eyb`, 13px muted, includes date), plate, then title. Title is `1rem`, weight 700, `line-height 1.3`, `text-wrap: balance`, 2 lines. Drop the deck from the small cards; keep it only in the featured row.
- Featured row: top hairline (`--line`), padding `--s7` vertically, text column `minmax(16rem, 25%)`, plate the rest at `2/1`, no radius; title `1.3rem`/700; deck `0.9rem` `--text` (not muted); the action is a chip (`.btn` with `--field` fill, `--r-sm`, no primary fill) so the page keeps a single primary button.
- Page statement: serif, `2.4rem`/1.25, weight 400, `letter-spacing -0.01em`, `max-width` the full container, `text-wrap: pretty`. This replaces the centered 4rem hero a blog should not have. Use `.lede`'s colour only for the line after it.
- Plates: one flat fill per post taken from the theme palette in rotation (primary, accent, 3 muted derivatives of them), motif = 1 to 3 geometric shapes (circle, bar, ring, grid hatch at 8px pitch); the grid hatch is the only "texture" and it is a CSS repeating-linear-gradient pair. No gradient fills.
- Article: centered header (meta row, h1, byline), hero plate 16:9 radius `--r-sm`, prose column `max-width: 34em` at 1.0625rem (17px) serif/1.55; h2 1.6rem/1.2/700 with `margin-top: 3rem; margin-bottom: 1.5rem`; paragraphs `margin-top: 1.25rem`; links underlined in text colour; figures radius `--r-sm`.
- Footer: skip the 12-column footer; one row of 3 to 4 links, hairline above.

**Skip (decoration or no field in the spec).** The inline app tile in the h1, the toolbar (sort/grid/search), the carousel of other teams, the pager, the table of contents (no field), the pill header (use our existing `.tb`), icons.

## 1.2 Linear Now: cool, dark, quiet cards (second pick)

**Why it fits.** The most restrained card grid found: no card box, no shadow, a lifted-surface plate, a title, two lines of muted text, and one meta line pinned to the bottom of every card so the bottoms align. Hairline dividers sit in the column gutters. The mock's `techy` and `dark` moods have no better precedent. Our geometric plates map to its line-art thumbnails (outlined shapes on a lifted surface).

**Colours** (dark only). Ground `#08090a`; column-divider and lifted surface `#18191a` (read from the divider element); text `#f7f8f8`; body text in articles `#d0d6e0`; muted `#8a8f98`; subtle meta `#62666d`; hairline `rgba(255,255,255,0.08)` (archive rows `0.05`); primary button inverted `#e5e5e6` on ground; link accent (skip link only) `#5e6ad2`.

**Type** (one family, Inter variable; weights 510 / 590 are variable-font values, use 500 / 600).

| Role | Size / line-height | Weight | Letter-spacing | Notes |
| :--- | :--- | :--- | :--- | :--- |
| Page h1 `Now` | 48px / 48px (3rem, 1.0) at 1280 and 390 | 510 | -0.022em | no tagline at all |
| Section h2 (`Changelog`, `Press`) | 40px / 44px | 510 | -0.022em | `Archive` 48/48 |
| Card title (h3) | 20px / 26.6px (1.25rem, 1.33) | 510 | -0.012em | 1 to 2 lines |
| Card description | 15px / 24px (0.9375rem, 1.6) | 400 | normal | `#8a8f98`, 2 to 3 lines |
| Card meta | 13px / 19.5px | 400 | normal | `#62666d`, `Author · Date`, arrow right |
| Category tabs | 16px / 24px | 400 | normal | active `#f7f8f8`, rest `#8a8f98`, gap 16px |
| Nav, footer links | 13px / 19.5px | 400 | normal | `#8a8f98` |
| Archive row | 14px / 21px | 510 title, 400 meta | normal | |
| Article h1 | 48px / 48px at 1280; 32px / 36px at 390 | 590 | -0.022em | centered, max 900px |
| Article h3 (section) | 24px / 31.9px at 1280; 20px / 26.6px at 390 | 590 | -0.012em | margin-top 56px |
| Article h4 (`In practice`) | 17px / 23.8px | 590 | -0.012em | margin-top 28px |
| Article body | 17px / 27.2px (1.6) at 1280; 15px / 24px at 390 | 400 | normal / -0.011em at 390 | `#d0d6e0`; paragraphs 20px apart |
| Byline | 15px / 24px at 1280, 14px / 21px at 390 | 400 | -0.011em | `#8a8f98`, centered, `Author · date` |

**Spacing and geometry.** Container 1196px (42px gutters, `2.6rem`) at 1280, 24px gutters at 390. Header 72px tall, hairline below. Page header: 80px top, 40px bottom, h1, 18px gap, tab row 40px tall with an RSS icon right; the grid starts 40px after the tabs. Grid: 3 columns of 356px, column gap 64px with a 1px full-height divider centered in every gutter (`rgb(24,25,26)`), row gap 64px. Card: plate 356x200 (16:9) radius 5px (card radius 6px), then 24px, title, 8px, description, then meta pinned to the bottom (card height 401 with a 3-line description, 377 with 2: rows stretch to the tallest). At 390: one column, card 342 wide, plate 342x192, column gap 32px, row gap 48px, the tab row scrolls sideways (content 588px in a 390px box); h1 stays 48px. `Changelog` strip: 3 columns of a 32px dot on a vertical hairline with a dated link. `Archive`: 56px tall rows (padding 17px 0), title left, `Author · Date` right at `#8a8f98`, 1px top border `rgba(255,255,255,0.05)`, arrow only below 768px; a `Load more` pill (40px high, fill `rgba(255,255,255,0.05)`, radius full) ends the list. Footer: 5 link columns, 13px.

**Article page.** Centered: breadcrumb (`Now / From the team`, 13px muted), h1 48px up to 900px wide, hero image 976x440 (2.2:1, radius 16px), centered byline, then the prose column at x=328, width 624px (36.7em, about 70 characters at 17px). Opening italic note, body paragraphs, 56px-top section heads, `In practice` sub-heads with 28px top margin, link underlined 1px `#62666d` in `#f7f8f8`. Footer row: author · date left, `Copy link` right. At 390: gutters 24px, h1 32/36, hero 342x186, body 15/24, sections 20px.

**ADOPT (our terms).**
- Index: 3 columns at 76rem (`--wide` 1216px content), 2 at 60rem, 1 at 36rem; column gap `--s7` with a `1px` `--line` pseudo-divider in the middle, row gap `--s7`; this is the `gridCols` rule we already have, plus the dividers.
- Card = plate (16:9, radius `--r-sm`, fill `--field`; the thumbnails on the site read as a slightly lifted surface, border not measured), `--s5` gap, title `1.25rem`/1.33/600, `--s2` gap, text `.9375rem`/1.6 `--muted` clamped to 3 lines, meta `.8125rem` `--muted` at 70% opacity pinned bottom (`margin-top: auto`, card is a flex column, grid `align-items: stretch`). The meta line is `meta` ("Date · 5 min read") and an arrow that only shows on hover/focus.
- Past 6 posts: remaining posts as an archive list: 56px rows, title left (14px/500), meta right muted, 1px hairline. Our feed currently makes a card per item; this is the density relief for long lists.
- Header: `h1` 3rem/1/500, `letter-spacing -0.022em`, `padding-top 5rem; padding-bottom 2.5rem`, no lede. Category tabs only when at least 3 distinct meta heads exist; otherwise omit.
- Article: centered h1 at `--t-display` capped at 3rem, byline line, hero plate 2.2:1 radius `1rem`, prose `max-width: 39rem`, body `1.0625rem`/1.6 `--text` at 85% (`#d0d6e0` on `#f7f8f8`), paragraph gap `1.25rem`, h2 1.5rem/1.33/600 with `margin-top: 3.5rem`, sub-head 1.0625rem/600 `margin-top: 1.75rem`.
- Hierarchy rule from this site, and our "16px title under an 18px lede" bug: title 20px / description 15px / meta 13px. Three sizes, step ratio about 1.33 then 1.15.

**Skip.** The changelog strip, the press cards, the footer, the RSS icon, the gradient CTA band, anything with video thumbnails, the animated arrow.

## 1.3 Donors for the blog

**Maggie Appleton (elegant serif; also the best long-form article typography).** https://maggieappleton.com/essays, mirror `maggieappleton.com` and `maggieappleton.com__article`.
- Palette: paper `#f6f5f1`, card `#fcfbf7`, card border `#e6e3e1`, text `#353534`, text 2 `#4a4a46`, meta `#8e8f94` (and `#73706d`), link `#960462`, deep accent `#5f023e`, teal numeral `#04a5bb`.
- Faces: Canela Deck / Canela Text serif for headings and prose (commercial, not available to us; our `serif` stack), Lato for UI and meta.
- Index head: a row with a teal serif numeral `18` (19px) and `BACK TO GARDEN` (15px/22.5, 700, +0.05em, uppercase, `#73706d`), h1 `Essays` 81.8px / 90px weight 400 at 1280 (about 6.4vw; 47.6px at 390), subtitle 36.7px / 51.3px weight **100** (light) `#4a4a46`. Page margin 76px; masonry of 3 columns, gap 8px plus a 5.5px card margin.
- Card: fill `#fcfbf7`, border 1px `#e6e3e1`, radius 6.4px, padding 22px, nearly no shadow (0.2px offsets at 2% alpha), illustration plate 314x314 (1:1) without its own fill, title serif 22px / 28.6px weight 400 (margin 11px above and below), description 15px / 22.5px `#8e8f94` (margin 4px), meta row `Essay` + teal icon + `over 1 year ago` 15px/22.5 `#8e8f94`; card height 545. At 390: one column 350 wide, title 20.2/26.2, h1 47.6/52.4.
- Article: column 800px (x=240), h1 56px / 61.6px weight 600; h2 44px / 61.6px weight **100** (light), margin 66px above and 33px below; body 22px / **44px (line-height 2.0)** in 792px (36em), paragraph gap 33px, color `#353534`, link `#960462` with no underline; figures 768x551 with top radius 6.4px. At 390: h1 39.5/43.4, body 20.2/32.3 (1.6), h2 39.5/55.2, gutters 15px. Total length 22,006px at 1280.
- ADOPT for the `elegant` and `serif` combination only: bordered card on paper (`--field` fill, 1px `--line`, `--r` radius 0.4rem, padding 1.4rem, no shadow); light-weight (200 to 300) large subtitle; serif titles 1.375rem/1.3; meta row pairing a type tag with a relative date. DO NOT take: 2.0 line height (use 1.6 to 1.7), 36em measure at 22px (use 34em at 17px), masonry (our rows are even), the numeral and uppercase label (no field).

**Stripe blog (the featured row).** https://stripe.com/blog (mirror `stripe.com`).
- Palette: white ground, text `#0a2540`, muted `#425466`, accent `#635bff`, hairlines dashed `rgba(0,0,0,0.06)`. Face: a licensed grotesque at weight 425 (use 400 or 500).
- Featured card 1080x556 at x=100: radius 8px, padding 32px 24px, two columns; left: category 15/24 accent (+0.01em), title 38px / 48px weight 425 (-0.005em, 4 lines), author row (avatar 56px, name 15/24 `#0a2540`, role 15/24 `#425466` weight 300), deck 18px / 28px weight 300 `#425466` (5 lines), `Read more ›` link in accent; right: a tinted pane holding one giant stat `84%` in accent at about 120px, with a 32px caption beneath. Its drop shadow (`0 50px 100px -20px rgba(50,50,93,0.25)`) is decoration to skip.
- List rows after it: a 4-column grid of 270px (gap 16px), row gap 112px, each row: left tick `|` plus category (accent), title 38/48 across three columns, deck 18/28 up to 730px, `Read more ›`; right column: date + author. At 390 the title stays 38px in a 255px column (bad; do not copy, we step down to 1.75rem).
- ADOPT: the order category → title → deck → `Read more ›` for the featured post and the large stat as the "picture" (our plate, drawn as one big numeral or shape in the primary colour on a tinted pane); a vertical tick before the category as the only ornament.

## 1.4 Translation: blog

Spec fields that drive it: `headline` (page statement or h1), `tagline` (the one sentence under it; Anthropic: none, Maggie: light subtitle, Linear: none), `items[0]` (featured when 3 or more items), `items[i].title`, `.meta` (date and reading time, "Nov 25, 2026 · 6 min read"; first segment before ` · ` is the date), `.text` (one-sentence deck), `cta` (label for the featured link, default "Read post"; no second button), `font`, `mood`, the 7 theme colours (plates cycle primary, accent and their tints). No author, avatar or category field exists, so none is drawn (the Stripe author row is skipped; the Linear author · date line shows the date only).

| Mood (and font) | Follow | Index | Plates | Article |
| :--- | :--- | :--- | :--- | :--- |
| festive, playful, bold | Anthropic | statement in `font` (display/rounded), featured split row, 4 (or 3) columns, meta above plate, title 700 | 1:1 flat fills, one saturated primary tile in every 4th | centered header, 34em prose, h2 1.6rem/700 |
| warm, calm | Anthropic | same, paper ground (`--bg` warm), title 600, statement serif if `font` is serif | 1:1 muted fills (theme tints at 70% saturation) | same; serif body |
| elegant (serif or display) | Maggie card + Anthropic grid | 3 columns, each a bordered paper card (padding 1.4rem), serif title 1.375rem/400, light 2.25rem subtitle, meta row type tag + date | 1:1 on the card, no fill | left-aligned header, light h2 (weight 300), prose 34em at 1.0625rem/1.7 |
| techy, dark (sans or mono) | Linear | 3 columns with hairline gutters, 16:9 plates with a 1px border, title 1.25rem/500, 3 sizes only, archive rows after 6 posts | 16:9 outline motifs (stroke `--line`, fill `--field`), no solid fills | centered header, 39rem prose, `1.0625rem`/1.6 at 85% text colour, sub-heads 600 |

Rules common to all: featured row when 3 or more items (Anthropic row for the first four, Stripe order category/title/deck/link inside it); 2 posts or fewer: no featured row, a 2-column grid with 2:1 plates; no `Subscribe` form (no field for it); one primary button maximum; at 390 one column, plate full width, title one step smaller (1.25rem → 1.0625rem for the Linear flavour, 16 → 15px for Anthropic), gutter `--gutter` (1rem). The tab row scrolls sideways like our existing `.tb` rather than wrapping.

---

# Part 2. PORTFOLIO

## 2.1 Pentagram: editorial studio, image-led grid (primary pick)

**Why it fits.** A studio's work page reduced to its skeleton: a big plain title, one muted line, then images in a tight 12px grid with a title and one line of description under each. Square corners, no borders, no shadows, no overlays, no hover chrome. The case page is the same restraint: a title, one summary sentence, two tags, one big picture, and prose set larger than a body. It suits a design studio, an architect, a photographer or a bakery's lookbook, and our plates are enough to fill the tiles.

**Colours.** Ground `#ffffff`; text `#1a1a1a`; muted `#767676`; tag fill `rgba(0,0,0,0.07)`, tag text `rgba(0,0,0,0.56)`; footer `#000000` with `#8c8c8c` text and a giant wordmark. Nothing coloured on the page except the work.

**Type** (one grotesque, Plain, plus a serif wordmark in the header).

| Role | Size / line-height | Weight | Letter-spacing | Notes |
| :--- | :--- | :--- | :--- | :--- |
| Page / project title (h1) | 52px / 54.6px (3.25rem, 1.05) at 1280; 36px / 37.8px at 390 | 400 | -0.02em | 4 words max |
| Count line | 16px / 20px | 400 | normal | `#767676`, "Showing the latest 40 projects", 96px below the title |
| Tile title | 16px / 20px | 400 | normal | `#1a1a1a` |
| Tile description | 16px / 20px | 400 | normal | `#767676`, 1 to 2 lines |
| Nav | 16px / 20px | 400 | normal | active `#1a1a1a`, rest `#767676`; wordmark 19px / 25px weight 500 (17px at 390) |
| Project summary | 16px / 20px | 400 | normal | max 578px (36 characters per line) |
| Tag | 13px / 16.25px | 400 | normal | radius 4px, padding 4px 8px |
| Prose / pull text | 32px / 38.4px (2rem, 1.2) at 1280; 24px / 28.8px at 390 | 400 | -0.01em | in the right half only (x=646, width 593) |
| `Next Project` label | 16px / 20px | 400 | normal | `#767676`, then an h2 at 52/54.6 |

**Spacing and geometry.** Header 60px, no border, wordmark left, 5 nav items right gap 24px. Page gutters 24px at 1280 and 12px at 390. Title top at y=124 (64px under the header). Grid starts 44px under the count line. Three columns of 403px, column gap 12px (a 12-column grid underneath: tiles are 4 columns, 8 columns (817px, "wide") or 12 (1232px, "full") wide); aspect about 3:2 (403x268, 817x545); caption block 68px (8px gap above, 20px title, 20px text, room for 2 lines of description; 88px when the title wraps); about 48px between a caption and the next row's picture. No radius, no border. Rhythm: row of 3 small tiles, a wide tile paired with 1 small, a full-width tile, repeating; every project shows its title, never overlays it. At 390: one column, tile 366 wide (gutter 12), caption 68 to 88px, h1 36/37.8, page is 16,654px tall for 40 projects.

**Project page (top to bottom).** Header → h1 (52px) → split row: left summary (16/20, 578px) with two tags (gap 8px) under it; right an `About the project +` button (light grey fill, radius 4px, 16/20; fill and padding not measured) → hero picture full width 1232 (video or still, no radius) → pull text 32/38.4 in the right half, the left half empty → image pairs 610 + 610 (gap 12) and full-width images alternating, each separated by about 12px → more prose → `Next Project` block (label, h2 52/54.6, summary, tags) → black footer with offices and a wordmark taller than the viewport. At 390 everything is one column: h1 36/37.8, summary 16/20, tags, hero 366 wide, prose 24/28.8, figures 366 wide stacked.

**ADOPT (our terms).**
- Work grid: `3` columns at 76rem, `2` at 60rem, `1` at 36rem; gutter `1.5rem` at 76rem and `0.75rem` (12px) at 36rem; column gap `--s3` (0.75rem), row gap `--s7` (3rem); the plates `3/2`, radius 0, no border, no fill beyond the plate's own. Under each plate: title `1rem`/1.25 `--text`, text `1rem`/1.25 `--muted`, 8px gap (`--s2`). Today's `.tile .tl` row with the meta on the right (`justify-content: space-between`) goes: put the meta (year) as a third muted line or in the title line after a ` · ` and keep the title row left aligned.
- Wide tile: when 5 or more items and `gridCols` is 3, item 1 spans 2 columns at `3/2` (817x545 equivalent: `aspect-ratio: 3/2; grid-column: span 2`) and the next item sits beside it (the "2/3 + 1/3" opening row of Pentagram's page); with 4 or fewer items all tiles are equal.
- Title row: h1 `3.25rem`/1.05/400 `letter-spacing -0.02em`, `margin-top: 4rem`; below it the tagline as the count-line equivalent (`1rem`/1.25 `--muted`, `margin-top: 6rem` from the title, `margin-bottom: 2.75rem`). A tall, airy opening is the entire personality of this page; no hero picture, no CTA band, only the action as a small `.btn` in the header.
- Case page: header row `grid-template-columns: minmax(0,36rem) 1fr`: left tagline (`1rem`/1.25) + tags; right the `cta` as `.btn.ghost`; `.plate.wide` at `21/9` (current) directly under; prose `2rem`/1.2/400 `letter-spacing -0.01em` in the right half (`margin-left: 50%`, `max-width` 37rem); at 36rem: prose `1.5rem`/1.2, one column.
- Tags (13px, radius 4px, fill `rgba(0,0,0,0.07)`): a good way to show the `meta` of the case page (kind of work) without a mono-font chip; use `color-mix(in srgb, var(--text) 7%, transparent)`.

**Skip.** The offices footer, the wordmark, the cookie veil, the `Archive` page, the animated tagline in the work page ("We design Everything for Everyone"), the `Customise` modal, the video (we draw a plate).

## 2.2 Samuel Kraft: calm personal portfolio, one column (second pick)

**Why it fits.** The smallest credible personal portfolio: a 640px column, one size of type (14px, weight 500), grey for everything secondary, then projects as stacked 2:1 dark pictures with a title and one sentence beneath, and posts as dated rows. It is what a designer, a photographer or a tiny studio with three to six projects should look like on a phone and a desktop alike. The "pictures" are dark rounded rectangles in our mock.

**Colours.** Ground `#fdfdfc`; text `#1b1b18`; muted `#706f6c`; picture fill (until the image loads) `#101010`; No border or rule anywhere; the hover surface carries the state. One typeface (Inter), weights 500 and 600 only.

**Type.** Everything is 14px / 21px (0.875rem, 1.5) weight 500: name, bio, links, headings, project titles, dates. Hierarchy is colour (text vs muted) and position only. Section labels (`Projects`, `Posts`) are muted 14px/21px. Case page: h1 21px / 28px weight 600, meta line 14/21 muted (`2021 - 2024`) with `Visit Live ↗` in text colour beside it, h2 captions 15.75px / 24.5px weight 600 with margin 31.5px above and 7px below, closing h3 17.5px / 24.5px weight 500 over a muted line.

**Spacing and geometry.** `main` max-width 640px, padding 70px 21px 154px (container 598px); at 390 the padding is 70px 14px 84px (container 362). Base unit 7px (3.5, 7, 10.5, 14, 21, 28...). Order: 28px round avatar (y=112), name, then bio paragraphs 14px apart, social links row, then an 84px gap to `Projects`. Project item (a `li`, gap 14px between items): a link block with radius 14px and 14px padding (it only paints a surface on hover), inside it the picture 598x283 (2.1:1) radius 10.5px, 14px, then title (14/21, weight 500) and 3.5px under it the muted sentence (up to 3 lines); item heights 371 to 413. At 390 the picture is 362x283 (it keeps its height and crops to about 1.28:1). Posts: rows 49px tall (14 + 21 + 14), title left (flex, gap 10.5px), date right muted, hover surface radius 14px. No header bar, no footer beyond the social links row. Page height 5,167px for 6 projects + 4 posts at 1280.

**Case page.** Same 598px column for the header: `Bitrefill` (h1 21/28), `2021 - 2024` and `Visit Live ↗` on one line, a one-sentence description, then the gallery breaks OUT of the column: figures 1200px wide (40px gutters on a 1280 page; 1200x738, about 1.63:1) stacked 80px apart, each with an optional caption (h2 15.75/24.5, 600), no radius. Closing block back in the 598px column: `Want a deeper dive?` (17.5/24.5) over a muted line, the social row, then `← Back home`. At 390 the gallery is full width. 8,141px tall at 1280.

**ADOPT (our terms).**
- For 1 to 4 items: stack them in one `--measure` (42rem) column instead of a grid: plate `2/1` radius `0.75rem` (10.5px), caption below `--s3` (0.75rem), title 1rem/1.5/600, text `--muted` 0.875rem/1.5. A hover surface (`--field`) with `0.875rem` radius and `0.875rem` padding is the only state treatment. Gap between items `--s5` (1.5rem).
- Intro: avatar tile (a plain plate disc, 1.75rem), name 1rem/600, tagline 1rem `--muted`, link row (the `cta` and up to 3 links from `meta`), `--s8` (4.5rem) before the first project.
- Case page: header in `--measure`; gallery plates `16/10` full container (`--wide`) with `--s8` between them; `facts` below the header as the Layout row (2.3); closing `← Back` link. Phone: one column, plates full bleed at `--gutter`.
- Type: the page may run entirely at 1rem with 500 and 600 only; do not add a second size for the project titles.

**Skip.** Posts list (no field; keep only when the spec has a second `items` group), the avatar photo (we draw a disc), the hover scale and the text-link fade.

## 2.3 Donor: Layout (kedd.design Webflow template), the facts row

https://layout-2554f9.webflow.io/project/syntax-co (mirror `layout-2554f9.webflow.io__project`, list `layout-2554f9.webflow.io`). A free, public Webflow template; the only real case-study page found with a literal facts table. Taken for that one component. Everything else (200px uppercase condensed headline, the green) is loud and not ours.
- Facts row: 3 columns of 380px, gap 20px in a 1180 container (gutters 50px), each: label `Client` / `Data` / `Category` 18px / 25.2px weight 500 `#2a2626`, value below it in the display face 40px / 44px uppercase (20.8px at 390), then a 2px solid rule `#1d623c` under each cell (about 87px tall in total). Starts about 50px under a centered 18px intro line. At 390 the three cells stack, gap 16px.
- Case page order: header nav (logo left, links right, one filled CTA right `LET'S WORK` 14/15.4 white on `#1d623c`, no radius, padding 15px 20px) → giant project title → one centered 18px sentence → facts row → two 585x585 pictures side by side (gap 20) then a 1180x1180 picture → 18/25.2 prose in a 1180 column with 32px paragraph gaps → next project. List page: 2 columns of 580x655 (0.885:1), gap 20px, label (name over category, uppercase display) under each; at 390 one column 358x412.
- ADOPT: in `caseMain`, when `Items` has 2 to 4 entries render `.facts` as a row: `display: grid; grid-template-columns: repeat(N, minmax(0,1fr)); gap: var(--s5) var(--s5)`, each cell `border-bottom: 2px solid var(--primary)` with `padding-bottom: var(--s3)`, label `1rem`/1.4/500 `--muted`, value `1.5rem`/1.2/600 `--text` (the template's 40px display value would shout in our fonts), cells stack at `max-width: 36rem`. With 5 or more entries keep the current narrow sidebar list (`.facts` rows with 1px hairlines).

## 2.4 Translation: portfolio

Spec fields: `headline` (h1 or project name), `tagline` (intro sentence; on a case page the summary), `items[].title` (project name; on a case page the fact label), `.meta` (year or kind of work), `.text` (one-line description; on a case page the fact value), `cta` (the single action: "Start a project", "Get in touch"), `font`, `mood`, theme colours (plates). No image, no client logos, no author fields exist.

| Mood (and font) | Follow | Work screen | Case screen |
| :--- | :--- | :--- | :--- |
| calm, elegant, warm (serif/sans) | Samuel Kraft | 1 column in 42rem, plates `2/1` radius 0.75rem, title 1rem/600 + text muted under; hover `--field` surface; items 1 to 4 (5 or 6 → 2 columns of `3/2` plates at 76rem, 1 on a phone) | narrow header, facts row (Layout), gallery plates `16/10` at full container width, `--s8` apart |
| bold, playful, festive (display/rounded/sans) | Pentagram | 3 columns, gap 12px, `3/2` plates radius 0, first item spans 2 columns when 5 or more items, 52px h1 `-0.02em`, count-line tagline | split header (summary + tags left, ghost button right), `21/9` plate, 2rem prose right half, facts row under the header |
| techy, dark (mono/sans) | Pentagram on `--bg` dark, hairline `--line` on plates | same grid; plates carry a 1px `--line` border (dark ground needs it, Pentagram's white page does not) | facts row with the 2px primary rule; values `1.25rem` mono |

Rules common to all: no hero picture and no CTA band on the work screen, only the single `.btn` in the header; the tagline is one line; facts row replaces the current 2fr/1fr sidebar when there are 2 to 4 facts; the `meta` field shows a year or kind as a tag (7% text fill, radius 4px, 13px) on the case page and as a third muted line on tiles; at 390: gutters `--gutter` (12 to 16px), one column, h1 `2.25rem`/1.05, plates full width, caption two lines.

---

# Rejected candidates (one line each)

Blog: **Ghost Casper** demo (https://demo.ghost.io): full-height purple gradient hero, 3.5rem 700 headline, heavy; not measured. **Ghost Source "News Wave"** (https://source.ghost.io): newsroom density (hero 2/3 + 2 stacked posts + "Featured" thumbnail rail + 5 sizes), too busy for a small client site. **Ghost Taste** (https://taste.ghost.io, a food theme: cream ground, EB Garamond, pink button): lovely, but the index is a subscribe hero and I saw only the first screen; not measured. **Ghost Edition / Dawn / Journal** (edition, dawn, journal .ghost.io): photo-led hero, orange pill and a 72px 700 lead respectively; seen only above the fold. **Smitten Kitchen** (food blog): a 2/3 column plus 1/3 sidebar, photo-dependent, ALL-CAPS tracked nav, nothing our plates can fill. **Every** (https://every.to): black ground, 4 typefaces, art-directed halftone illustration; too much. **Overreacted** (https://overreacted.io): a text list in pink 700 Montserrat; no plate, no featured post. **Josh Comeau** blog: shadowed text cards with emoji, no pictures. **Lee Robinson / Paco Coursey / Emil Kowalski** (personal sites): bio with link lists, not a post grid. **Resend blog** (https://resend.com/blog): black ground, pill filters and glow art, 2-up feature of photographic render; the screenshot timed out and I did not measure it. **A List Apart** (https://alistapart.com): good reading typography but a centered list with a sponsor card and a gigantic masthead; seen only above the fold. **Smashing Magazine** and **Substack** publications: loaded, not studied (ad-heavy / subscribe-first).

Portfolio: **Brittany Chiang** (https://brittanychiang.com): dark single-page developer résumé (about / experience / projects with a sticky left rail); no work grid, no case page. **Rauno Freiberg** (https://rauno.me): horizontal canvas gallery with a yellow circle; a gimmick, not a structure we can render. **Paco Coursey / Emil Kowalski**: text link lists, no pictures. **Metalab**: full-bleed video; lost in a headless screenshot. **Sol Suarez** (Framer): decorative (vertical Japanese text, tinted portrait, "Made in Framer" chip). **Folio** (Webflow, Deni Bozo): blue gradient hero and template promo. **Studio Dumbar**: black ground, huge images that did not load in headless; **Instrument** and **Ueno**: lazy images and a loader; blank above the fold. **Henna** and **Hugo** (Framer templates): tilted polaroid hero / blank grey while loading. **Jordan Gilroy**: an empty lavender screen while loading. **Cosmos**: a product, not a portfolio.

---

# Not checked

- Hover states, focus rings, transitions and dark/light switching on all seven sites; only the default state was measured. Anthropic and Linear were studied in their default light/dark respectively.
- Anthropic's plates' motifs were read from the screenshots, not from source; the colours are sampled dominant fills of 20 tiles. Anthropic's featured row is a carousel of 3 posts (`01 / 03`); only the first slide is described.
- Fonts: Canela (Maggie), Plain (Pentagram), Anthropic Sans/Serif, sohne-var (Stripe) are commercial and not available to our renderer; all the "serif/sans" mappings use our `font` stacks. Linear and Samuel Kraft use Inter (available).
- Pentagram's project page images and video hid behind a cookie veil, so image heights on that page were not measured in the live probe; the layout (610 + 610, 1232) is from the widths of the `figure` boxes and the screenshots. The project page mirror serves with the veil.
- Layout (Webflow): measured the facts row on the project page only; the 200px headline and display type are the template's own and were not studied beyond their sizes.
- Reading-time, category and author fields: none of the specs carries them; the translations assume `meta` is a free line of text ("date · reading time").
- Stripe's mobile layout keeps a 38px title in a 255px column (measured), which looks broken; it is listed as a "do not copy".


---

# Round two: the live sites (2026-12-10)

Round one measured offline mirrors; the owner scored the four content flavours 50 / 80 / 50 / 70. Round two re-measured the live pages in headless Chromium (1280x800 and 390x844, first viewport and scroll steps) and found these first-screen differences. Shots are in `/home/thearesia/.cache/mock-refs/content/` (`anth`, `lin`, `pen`, `sam`, each with `-art` for an article or project page).

**Anthropic Engineering.** Header is 84px: the extended wordmark left, pill nav centred (28px pills, 13px, fill `#f5f4ed`, border `#e8e6dc`, active `#e8e6dc`), two 28px square icon buttons right. The statement is 38px / 48px: bold sans for the subject, serif for the rest, a black 40px tile inline after the subject. The carousel row is a hairline-topped text column (date chip of three dots, section, date, 21px title, 14.6px deck, two 28px arrow buttons and `01 / 03` in 11px mono) beside a 12:7 plate that is one composition scaled to cover. Under it: `30 ARTICLES` in 13px mono, a hairline, then right-aligned controls (`Most recent`, `Grid view`, a 284px search field, all 28px high, radius 8). The grid is four columns, 16px gutters, 56px between rows; each card is date row, 1:1 plate (radius 4), 16px bold title. Plates are flat print-colour grounds (sage `#7db09a`, olive, sky `#72ade8`, mauve, purple, brick, sand, steel, ochre) carrying saturated shapes (green, blue, red, amber, pink, violet, slate, cyan, butter, lilac) each filled with a dark hatch grid of about 12px cells; where two shapes overlap the colours multiply into a dark lens; edges are slightly rough. Compositions seen: scattered discs, tilted slabs, half discs, a disc with a stub, Venn discs, a U of blocks, crossing bands, dot grids, offset bars, columns, a chain of discs, stacked squares, panels of squares, a square field, pale discs with a segment, arches, concentric discs, ribbons, dither. The article has a 52px sticky table-of-contents bar under the header (`01`, first section, chevron), a centred 31px bold title, a 918x516 hero (two copies of the same composition), a 545px serif column and a figure panel (pale panel, white card, column chart). The footer is full-bleed `#141413`.

**Linear Now.** Adds, to what round one kept: a tab row under the title (`All`, categories at 16px, the RSS icon far right), thumbnails that are not one idea (three cards, a logo in a rounded square, ascii dots with `+` and `-`, spiral loops, vertical hairlines, a dither of white squares, tree diagrams) on a lifted surface with a 1px hairline and radius 5, a `Changelog` strip (a hairline with one dot per column, red for the newest) and, on an article, a centred `Now / From the team` crumb with the art floating on the page.

**Pentagram.** Header is 60px, the serif wordmark left and a 16px nav right (current `#1a1a1a`, others `#767676`), not sticky. `Work` is 52px / 54.6px at -0.02em. `Showing the latest 40 projects` is 16px `#767676`, 96px under the title. The grid is 12 columns with 12px gutters on 24px margins; tiles are 3:2; a caption is a 16px / 20px title over a `#767676` description, 8px under the picture; rows are about 48px apart. A pill reading `We design Everything for Everyone` floats at the bottom centre. The covers are wordmarks on black, a broken word, loose sheets, a colour poster, a lit object. The footer is black with the name set across the page in a serif. A project page opens with the 52px name, a 16px line, grey 13px tags and an `About the project +` button, then a full-width cover; its pictures sit in halves. (A cookie notice covers the video on some visits and is not drawn.)

**Samuel Kraft.** One 598px column on `#fdfdfc`; every text is Inter 14px / 500 (ink `#1b1b18`, secondary `#706f6c`), links are dotted underlines, the avatar is 28px, `Projects` is the same size. Plates are `#111`, 2.11:1, radius 12, with a glossy app icon (a hexagon in a dark squircle, an icon row); the tile has 16px padding and a 14px-radius hover fill. A case page is the name at 20px, years and `Visit Live`, a 16px line, and then panels 1200px wide on `#f4f4f4` with a tablet and a phone.
