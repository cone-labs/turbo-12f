# Reference study: event / wedding countdown

Category: one-page occasion (wedding with clock, RSVP and schedule; New Year, launch, birthday). Studied 2026-12-10 with headless
Chromium. Numbers are `getComputedStyle` at 1280x900 and 390x844 (mobile emulation). Structure and taste only; no copy, logos or imagery
is taken. Screenshots (full page, `fullPage: true`): `/tmp/refs/countdown/`. Candidate and clock close-ups: `/tmp/refs/countdown/cand/`.

Picks (different feel on purpose):

| | Site | Feel | Why it fits a small client project |
| :--- | :--- | :--- | :--- |
| A | **Aisle** example wedding, `aisle.wedding` (template "Quaderno", sibling "Letterpress") | Elegant, serif, calm, paper | The page works with no photograph: two huge serif names, one date line, hairline chapters, a left label column. That is exactly what the mock can draw. |
| B | **Figma Config 2027**, `config.figma.com` | Bold, techy, dark, grid | Date, place, price and the register button share one strip above the picture; one display size, dashed ticket boxes, no ornament. Photo becomes our plate. |

Clock detail (neither pick has a big clock) is taken from Wedvite, Times Square NYE and Third League, section "Clock", because the owner
asked how the clock is drawn and captioned.

---

## A. Aisle: `https://aisle.wedding/example-wedding/ingrid-and-matteo` (Quaderno) and `/example-wedding/grace-and-oliver` (Letterpress)

- Mirror: `/home/thearesia/Projects/web-mirror-studio/sites/aisle.wedding` (Quaderno page, 203 assets; serves and renders on port 4440, checked, then stopped).
- Screenshots: `aisle-quaderno-1280.png`, `aisle-quaderno-390.png`, `aisle-letterpress-1280.png`, `aisle-letterpress-390.png`.
- Page heights: Quaderno 5024 (1280) / 5904 (390); Letterpress 8146 / 9255. No horizontal overflow at 390 (`scrollWidth` 390).

### Type (Quaderno, 1280 / 390)

Fonts: Instrument Serif (display and headings), Instrument Sans (body), small caps-style labels in the sans.

| Role | 1280 | 390 | Weight / tracking / colour |
| :--- | :--- | :--- | :--- |
| Names h1 (`Ingrid` / `&` / `Matteo.` as three block lines) | 224px (14rem), line 206 (0.92) | 89.6px (5.6rem), line 82.4 | 400, -0.025em, #1a1a1a. `&` italic at 0.45x (100.8px / 44.8px), 4px margin above and below. |
| Section title h2 | 28px, line 32.2 | same | 500, -0.015em, #1a1a1a |
| Subhead (day name) | 24px italic, line 36 | same | 400 |
| Date / place line | 22px, line 33; place in italic; separator `·` #d3d2cd | same | 400, #2c2c2b |
| Row title (event, hotel) | 22px, line 26.4 | same | 400 |
| Tagline under the date | 18px italic sans, line 27 | same | #474745, max-width 560px |
| Body | 18px sans, line 30.6 (1.7) | same | #2c2c2b |
| Row description | 15px italic sans, line 23.25 | same | #474745 |
| Clock numerals | 22px serif, tabular | same | #1a1a1a |
| Eyebrow / labels | 10 to 12.5px sans, uppercase, +0.14 to +0.24em | same | #6c6b69 (faint #a4a29f for clock labels) |
| Button | 13px / 500 / +0.04em | same | #fbfbf8 on #1a1a1a |
| Big airport code `CPH` | 88px serif, line 88 | | 400, -0.03em |

### Colour (hex)

Page `#f7f5f0` (masthead) over `#fcfbf8` (body); ink `#1a1a1a`; text `#2c2c2b`; secondary `#474745`; muted `#6c6b69`; faint `#a4a29f`;
hairline `#e8e6e1`; card fill `#fbfbf8` with a `#e8e6e1` border; sticky bar `#f5efe4` at 82% with a `#e8e0d0` hairline.
Letterpress variant (cool): bg `#eef1f2`, ink `#131c26`, text `#252d36`, secondary `#40474f`, accent `#27405a` (used for `CHS`, the `&`, the pull line), muted `#646b71`, hairline `#dfe2e4`.
Single accent only; it carries the one big glyph, never a button.

### Space and shape

- Container `max-width: 1100px`, side padding `48px` (24px at 390). Content column starts at x=138 on 1280.
- Every chapter after the masthead: `padding: 134.4px 48px`, a `1px #e8e6e1` rule at the top of the chapter content, then a two-column grid
  `304px | 800px`, gap `80px` (label column | content). Closing chapter `96px` vertical. At 390 the grid is one column (342px) and the label sits above the content.
- Masthead: `min-height: 62dvh`, inner padding `112px 48px 96px` (`80px 24px 64px` at 390) under a `59px` sticky bar. Stack, top to bottom with gaps:
  eyebrow (`You are invited`) / 24px / names / 40px / date line / 24px / tagline / clock / 48px / `Begin ↓` link.
- Radius 0 everywhere except the floating chapter pill on a phone (999px). No shadows on content; the pill has a faint one. No gradients.
- Sticky bar 59px: `Example <names>` left, `Chapters` centre, dark `Make your own` button right (12px/500). Chapter dots `00..07` fixed right at 1280; on 390 a dark pill `01 / 07  Chapters` (160x44, bottom right).

### Section order and anatomy

1. **Masthead**: eyebrow, names, date `·` place, one italic line, clock (two stacked rows `Days 149`, `Hours 1`: label 10px uppercase left, numeral 22px serif, `dl` grid `42px | auto`, gap `4px 24px`), `Begin ↓`.
2. **One, letter**: label column `One  From the couple` + serif title; right column two paragraphs and a signature in italic. 
3. **Two, itinerary**: day heading (italic 24px, `3 events` as 10px uppercase) with a `1px` bottom rule, then rows.
   Row = `li` grid `110px | 1fr | auto`, gap `8px 24px`, padding `20px 0`, hairline bottom: time (12.5px sans uppercase, +0.14em, #6c6b69) | title 22px serif over a 15px italic place line | optional right meta (10px uppercase, `Smart +`). At 390 the row is one column: time, title, place.
4. **Three, reply**: title `Yes, or no.` plus one 15px line; right column label `Replying as guest`, two choice cards side by side (`354 x 96`, padding 24px, `#fbfbf8`, 1px border, radius 0, gap 12px; title 22px serif + 10px uppercase sub `We will save you a seat` / `We will miss you`), then `Send reply` (133 x 48, padding `0 32px`, #1a1a1a, disabled grey until a card is picked). At 390 the cards stack full width, the button stays 133px wide.
5. **Four, attire**: italic dress-code word (28px) with a 10px uppercase occasion beneath, a plain sentence to its right.
6. **Five, arrival**: huge airport code 88px serif accent colour, place (26px, country in italic muted), then a transport row (label / route / duration).
7. **Six, stay**: two stay names (24px serif), place in italic 15px muted, one description line.
8. **Seven, closing**: `See you there.`, a `dl` of questions (17px serif `dt`, 14px sans `dd`, column 560px), signature in italic, tiny footer 11px.

Reply sits in the middle of the page (third of seven), after the story and the schedule, never in the masthead. The clock is a quiet caption of the date, not the centre of the page.

### Adopt (our terms)

- **Hero = names, not a picture.** `h1` display at `--t-numeral` scale for the wedding flavour: about `clamp(3.5rem, 1rem + 11vw, 8.75rem)`, serif 400, line-height `.92`, tracking `-.025em`, one name per line, the joiner (`&`) at `.45em` italic. Left aligned inside a `76rem` container, not centred (Quaderno), or centred (Letterpress variant, same sizes).
- **Date and place under the names as one line**: 1.375rem serif, separator `·` in `--line` colour, place in italic. Then one italic tagline `1.125rem` max `35rem`.
- **Chapters**: `padding-block: var(--s8)` (72px) for a page this size (Aisle's 134px is for a long scroll), a `1px` hairline at the top of each, then a grid `19rem | 1fr`, gap `5rem` (`--s7`+); below `48rem` a single column. Left column = small label + 1.75rem title (the factory's `.lbl` + `h2`, upsized).
- **Schedule row**: time column `6.875rem`, title `1.375rem` (serif flavour) or `1rem/500` (sans flavour), place `.9375rem` muted, hairline between rows, row padding `1.25rem 0`. One column at 390.
- **Reply as two choices plus one button**, choices `1px --line` bordered, `--field` fill, radius `0` (serif flavour) or `--r` (others); the button large, square, `--text` fill. Place it after the schedule, and add the same button once in the opening (see Translation).
- Hairlines (`1px`) instead of cards for chapters; the only boxes are the two reply choices (they are things you act on).

### Do not take

- Chapter-dot rail and `01 / 07 Chapters` pill (JS, fixed overlays).
- Uppercase tracked 10 to 12.5px labels: the mock bans ALL-CAPS and letter-spaced eyebrows (`mock-templates.md`). Keep the position and the size step, set them sentence-case in `.lbl` (.875rem muted).
- Script display (Great Vibes) in Letterpress: not in our five font stacks. Use the serif stack.
- Photograph in the letter chapter; stay/travel/dress/gift sections (the spec has `items`, not those chapters).
- Scroll-reveal and fade animations, backdrop blur on the bar.

---

## B. Figma Config 2027: `https://config.figma.com/`

- Mirror: `/home/thearesia/Projects/web-mirror-studio/sites/config.figma.com` (150 assets, capture OK). **Replay fails**: served on port 4441 the page shows `Application error: a client-side exception has occurred` (Next.js hydration), blank render. Study from the live URL and the screenshots; the tool was not changed.
- Screenshots: `config-1280.png`, `config-390.png` (6068 / 6945 tall; no horizontal overflow at 390). The first section is dim in the 1280 full-page shot because the intro overlay was fading in.

### Type (1280 / 390), fonts: Figma Sans (weights 300 and 400) and Figma Mono

| Role | 1280 | 390 | Notes |
| :--- | :--- | :--- | :--- |
| Big statement (`Early bird tickets`, `Get tickets →`) | 67px, line 73.7 | 48px, line 52.8 | 400, -0.02em, white |
| Price `$600` / struck `$1,200` | 56px / struck #a1a1a1 | 48px | same row as the statement |
| Sub statement (`Virtual is always free.`, stats `75+ speakers`) | 40px, line 46 | 36px, line 41.4 (measured on `Virtual is always free.`; stat lines read from the screenshot) | 400, -0.03em |
| Card / row titles | 24px, line 30 | same | 400, -0.03em |
| FAQ question | 20px, line 25 | same | 400 |
| Body, nav, strip, buttons | 16px, line 21.6, weight 300, -0.01em | same | white on dark, black on light |
| Section label (`Register now and save`, `Why attend`) | Figma Mono 16px uppercase, line 20 | same | sits in the left column |

### Colour (hex)

Top block `#ffffff` with `#000000` text; everything under it `#131313` with `#ffffff` text; muted `#a1a1a1` (struck price), footer grey `#697485`;
buttons are black on white (top strip) and white on black (ticket boxes). Only one hue exists on the page and it lives in the photography. 
No accent colour for UI; emphasis is size and an underline.

### Space and shape

- Page padding `27px` at 1280 (about `2.1vw`), `24px` at 390. Chapters `padding: 120px 0`; the register chapter `0 0 120px`.
- **Top strip** (the useful part): grid `240px | 585px | 214px | 107px`, gap `26.7px` = `date + format` | `place + city` | `price note + price` | `Get tickets` button, all aligned on one baseline row 45px tall, sitting directly under the logo and above the picture (y=256). The button is black, `8px 16px`, 36px high, radius 0, 16px/300. 
  At 390 the strip stacks: date block, place block, price block, then the button full width (342 x 36).
- Every chapter below: grid `186.7px | 960px`, gap `80px` (mono label | content); one column at 390 with `32px` gap, label above.
- Two-up text blocks: grid `453px 453px`, gap `64px 53px`; the video grid `453px 453px`, gap `40px 53px`. At 390 one column, gap `40px`.
- FAQ rows: 80px tall at 390 (`24px 0` padding), `1px` bottom rule, question 20px, arrow icon right.
- **Ticket boxes**: two `2px dashed #fff` boxes, `453 x 401` (side by side at 1280, gap 54px), padding `24px`, radius 0, no fill; inside: title 24px, place lines 16px, price, a 12px legal line, and a white `Select` button (`8px 16px`, 36px high, full width of the box). At 390 they stack (342 wide).
- Links use a dashed underline, not colour. Radius `0`, shadows none, gradients none.

### Section order and anatomy

1. Light header: wordmark top-left, mono one-line description under it, three text links top-right (dashed underline).
2. **Strip**: date / place / price / `Get tickets` (the action is on the first screen, next to the facts).
3. Full-bleed picture (video loop) under the strip.
4. Dark block: mono label `Register now and save` left; right: 67px statement with the underlined action `Get tickets →` and the price `$600 ~~$1,200~~`; below `Virtual is always free.` (the second option as plain text).
5. Photo strip carousel (skip).
6. **At a glance**: three lines `75+ speakers / 50+ sessions / 8k+ attendees` at 40px, one per line.
7. Why attend: two blocks of title 24px + 16px/300 text.
8. Highlights (video cards: skip).
9. FAQ: three rows.
10. **Register**: mono label `Register`, `Select your ticket`, the two dashed boxes (In person, Virtual).
11. Footer: the wordmark very large (`Config 2027`), link columns with dashed underlines, small legal line.

The action appears three times (strip button, big text link, ticket box), always in words (`Get tickets`, `Select in person`) with the price beside it. No clock.

### Adopt (our terms)

- **Opening strip row** for bold flavours: `date | place | action` as a four-column grid `1fr 2.4fr 1fr auto` (gap `--s5`) above the hero, `1rem` text, the primary button large at the right end; at `<40rem` stack the three and make the button full width. This matches the repo rule "action next to the information" and puts the action above the clock.
- **Display scale**: statement `clamp(2.25rem, 1.4rem + 3.6vw, 4.2rem)` (67px at 1280, 48px at 390), 400 weight, `-.02em`, line `1.1`. Existing `--t-display` is right; for this flavour use weight 400 or 500 instead of 600.
- **Left label column** `11.5rem` + content, gap `5rem`, for every chapter under the hero (at-a-glance, schedule, register); one column below `48rem`.
- **At a glance** = items as a stack of 2.5rem lines (`75+ speakers`), no boxes, no icons.
- **Register block**: items become 2 dashed boxes (`2px dashed var(--text)`, padding `1.5rem`, radius 0) each with title 1.5rem, two muted lines, and one full-width `.btn`; stacks at `<48rem`.
- Hairline `1px` FAQ-like rows for the schedule; dark flavour = `--bg #131313`-like on `--surface` equal to `--bg` (no panels).
- Underline links dashed (`text-decoration: underline dashed; text-underline-offset: .25em`) as the one signature move; no other ornament.

### Do not take

- Picture/video hero, carousel, highlight videos, sponsor strip, the giant footer wordmark.
- Mono uppercase section labels (see ban above): use `.lbl` sentence case.
- A struck-through old price (the spec cannot say which price).
- The light header over a dark body: the mock has one `--bg` (dark mood = whole page dark).

---

## Clock (days, hours, minutes, seconds): how real pages draw and caption it

| Source | Where the clock sits | Drawing | Caption |
| :--- | :--- | :--- | :--- |
| Aisle (measured) | In the masthead after the tagline, before the `Begin ↓` link; the action is not in the masthead | Two stacked rows only (`Days`, `Hours`), numerals 22px serif tabular, labels 10px uppercase +0.24em #a4a29f; label left, number right, grid `42px | auto` gap `4px 24px`, row height 22px | The labels only; the date is the line above it |
| Wedvite `wedvite.net/demo-royal` (measured, after the envelope; AI images, emoji popup and an upsell bar: structure only) | Section two, directly after the hero, no button in it | Four cells in a row, padding `0 28px`, `1px x 32px` hairlines between (`rgba(1,0,0,.2)`), numerals 60px italic script (36px at 390; still 4 across), labels 10px uppercase +0.25em at 50% ink | Title `Countdown` in script 72px (36px at 390) with `Until 22 November 2026` 14px uppercase +0.25em 60% ink beneath, above the numerals |
| Times Square NYE `timessquarenyc.org/nye/nye-landing` (measured) | Header utility bar, top right, before weather and local time; the hero CTA is a white pill `Explore New Year's Eve` bottom-left | One string `021:20:48:37` (`ddd:hh:mm:ss`) 13px / 700 sans, tabular, no unit labels | Prefix `New Years Eve:` in the same 13px |
| Third League `thirdleague.framer.website` (measured) | Above the headline, centred; CTAs sit under the sub copy, i.e. the clock is before the action | `00:00:00:00` 16px display font, one line | `until launch date` 12px grey underneath |
| Zola public sites (search text only; 403 for headless Chromium, not measured) | Hero | Text pairs per unit `209 days / 209 d`, `19 hours / 19 h`, `59 minutes / 59 min`, `13 seconds / 13 s`: long label on wide screens, short on phones [INFERENCE from the text, not seen rendered] | |

What these say for the mock:

- On the wedding flavour the clock is small and quiet (Aisle) or one calm row with a caption (Wedvite); on the bold flavour it is one dense string or a four-up row (Times Square, Third League). In neither flavour is it the loudest element above the action.
- The caption always states the target: `Until 22 November 2026` (above) or the date line right above (Aisle). The current `Counting down to <date>` is the same idea; keep it attached to the clock.
- Phone: units stay in one row of four with the numeral at 60% of desktop size (Wedvite 60px to 36px); Zola shortens the labels instead of wrapping. The mock's current `2 x 2` below `36rem` is heavier than any reference; prefer one row of four at `2.25rem` numerals with short labels (`d`, `h`, `min`, `s` or `Days` at 0.75rem) down to 360px.
- No boxes around cells: hairline dividers (`1px x 2rem`) between the numbers, optionally one rule above and below the row (the mock has this already).

---

## Translation: mock spec to template

Spec fields (from `MockScreen`): `eyebrow`, `headline`, `tagline`, `cta`, `target` (date and time), `items[] {title, text, meta}`, `layout`; theme 7 colours; mood; font.
There is no place field. Use `tagline` for `place` or occasion (Aisle shows `City hall at noon, dinner for twenty-five`; Config shows `Pier 80, San Francisco`), or put the place in `eyebrow`. Decide once in the renderer; do not add a field without asking.

Shared order (both flavours): opening (eyebrow, headline, date line, tagline, action) / clock with caption / schedule (`items`) / reply or register (same action again, once) / quiet footer. Everything else the references have (travel, stay, FAQ, gifts, photos) is out.

| Mood / font | Follow | Opening | Clock | Schedule | Reply / action |
| :--- | :--- | :--- | :--- | :--- | :--- |
| elegant, warm, calm, festive + serif or rounded | **Aisle Quaderno** (left) or **Letterpress** (centred when `festive`) | eyebrow as a small `.lbl` line (`You are invited`), `headline` as names at the numeral scale, 400 serif, `target` formatted `8 May 2027` + `·` + tagline in italic, then the action (see below) | Quiet row under the tagline: 4 cells, numerals `3.75rem` serif 400 tabular, labels `.75rem` muted, `1px x 2rem` dividers, caption `Until 8 May 2027` above, at 390 the row stays four across at `2.25rem` | Left label column + rows `6.875rem | 1fr | auto`: `meta` = time (text colour, 500, tabular), `title` 1.375rem serif, `text` .9375rem muted italic | Opening: one large `--text`-fill button (`cta`, e.g. `Say you are coming`) before the clock. Reply chapter: two bordered choices (`Yes, I will be there` / `Not able to`) and `Send reply`; only on `layout` form or when `cta` mentions rsvp/reply |
| bold, techy, dark, playful + sans, display or mono | **Config 2027** | headline at 4.2rem max, weight 400/500; strip row `date | tagline (place) | cta button` above everything; eyebrow stays a `.lbl` | One row of four, numerals `--t-numeral` capped at `5rem`, weight 400, labels `.875rem` muted, caption `Counting down to 8 May 2027` below the row, no cell boxes, top and bottom hairline | Label column `11.5rem` + hairline rows; `meta` = time left, in `--font` mono only if font=mono | Strip button is the one primary action; below the schedule a register block of one dashed box (`2px dashed`) with the `cta` text and a full-width button only if `items` has a ticket-like item; otherwise no second button |
| bold + festive (New Year) | **Config** structure, Times Square for the clock string | as Config | Optionally the one-line `ddd:hh:mm:ss` string at 2rem tabular in the strip, prefix `New Year's Eve:` | as Config | as Config |
| elegant + dark | **Aisle** structure, dark palette (`--bg`, `--text`) | as Aisle | as Aisle | as Aisle | as Aisle |

Theme roles to map (7 colours): `bg` page; `text` ink and the large button fill; `muted` for labels, captions, row text and the clock labels; `line` for hairlines and dividers; `primary` only for the action when the mood is bold (Aisle uses none, Config none): elegant flavours keep the button `--text`, bold flavours may use `--primary`; `field` for the choice cards.

Rules that fall out of the measurements (rem at 16px):

- Names / display: `clamp(3.5rem, 1rem + 11vw, 8.75rem)` elegant; `clamp(2.25rem, 1.4rem + 3.6vw, 4.2rem)` bold.
- Section title: 1.75rem; row title 1.375rem (serif) or 1rem/500 (sans); body 1.125rem / 1.7 serif flavour, 1rem sans.
- Gaps: masthead stack `--s5` (24px) between eyebrow/names and tagline, `--s6` above the date line, `--s7` before the clock; chapters `--s8` block padding, `--s7`+ column gap (5rem), `--s5` between rows' inner text.
- Container `68.75rem` (1100px) for the wedding flavour, `76rem` (`--wide`) for the bold flavour; page gutter stays `clamp(1rem, 4vw, 2.5rem)`.
- Corners: serif flavour radius `0` on the choice cards and button; bold flavour `0` as in Config; other moods keep `--r`.

---

## Candidates not picked (one line each)

- **Wedvite demos** (`wedvite.net/demo-royal`, `-sakura`, `-fjord`): AI-generated photography, envelope gate, emoji dialog and an upsell bar; only the clock caption and the RSVP field list (attending yes/no, names, phone, guest count stepper, message) were useful.
- **Zola public wedding sites** (`zola.com/wedding/...`): CloudFront 403 for headless Chromium, could not measure; only the long/short unit labels are known from search text.
- **Joy sample** (`withjoy.com/sample`): photo-led centred script wordmark, seven-tab multi-page nav and botanical side art; no countdown visible; not a one-page structure.
- **Aisle photo templates** (Villa, Heirloom): the cover is a full-width photograph; the page below is the same as Quaderno.
- **Stripe Sessions 2027** (`stripe.com/sessions`): excellent restraint (huge light display, date | place two-column, `Register` as a nav pill) but no clock and no ticket step; structure is covered by Config, not measured.
- **Vercel Ship** (`vercel.com/ship`) and **GitHub Universe 2026**: both post-event now (recaps, speaker grids), black tile grids; no countdown state to learn from.
- **Next.js Conf 25**: keynote video hero with portraits; past event.
- **Supabase Launch Week 16** (live, 7 to 11 December): animated pixel wordmark and a day-by-day timeline strip; heavy canvas and motion, no clock.
- **Third League** (Framer): only its clock-above-headline placement was kept; dated styling.
- **Times Square NYE**: photo-led, colour-block tiles (cyan, orange, violet, blue, yellow); only the `ddd:hh:mm:ss` header string was kept.
- **Valio Con**, **Webflow Conf**, **React Summit**, **AI Engineer**: photo or video backgrounds, loader splash, or dense dark conference listing; none give a countdown or a calm structure.
- **timeanddate.com New Year**: Cloudflare challenge page, not reachable.
- **Webflow "Watch Party" template**: demo broken (clipped heading, unstyled nav).

## Not checked

- Zola and Joy wedding pages beyond their top (blocked or gated); The Knot, Minted, Appy Couple, Squarespace wedding templates (not opened).
- Aisle `Letterpress` was measured for type and colour only, not spacing at 390 beyond the screenshot.
- Config at 390 text sizes for stat lines and ticket box internals were read from the screenshot only.
- No live ticking clock was measured on a page in its running state with a future target (Aisle, Wedvite and Times Square show real counts; Wedvite's demo date is past, so it shows zeros).
- Fonts used (Instrument Serif/Sans, Figma Sans/Mono, Lora, Great Vibes) were read from computed styles; licensing was not checked and none is to be shipped.


---

## Round two (live sites, first screen first)

Round one followed the outline of mirrors. The owner scored Config 10% and Aisle 60%, so round two started from the first viewport of the live sites,
screenshots at 1280x800 and 390x844 in `~/.cache/mock-refs/countdown/` (`config-*`, `aisle-*`, `ours-*`), and this section replaces the
"Do not take" lists and the Config "Adopt" list above.

### Config 2027, live (`https://config.figma.com/`, headless Chromium, the page loads without a block)

First viewport, 1280x800: a white header 325px high; wordmark `Config` and `2027` each in a bracket box (corner ticks, 56px high, 24px text) top left; three
text links top right with 2px dashed underlines; a 16px mono caps tagline (two lines, about 24ch); a strip at the foot of the header (y=256) of `date / format`
(x=27), `venue / city` (x=293, the same x as the content column below), and `price note / price` plus a black 107x36 `Get tickets` button at the right end.
Under it a full-bleed media field (a rotating video: in one load flat bright green `#12cc72` with black shapes, in another a crowd photo with the block wordmark
`CONFIG`): chunky black block letters and loose tilted squares and ellipse rosettes, the lower part of the composition starting about 245px into the field and
cropped by the fold. 390x844: the same order stacked at 27px padding, the button full width, the media 195px tall, a hamburger instead of the links.

Below the fold (`#131313`, white text, weight 300 body): a mono caps label column (`Register now and save`) at x=27 and the content at x=293: a 67px/-0.02em line
(`Early bird tickets`), the action as a 40px dashed-underline line (`Get tickets ->`), a stats stack (`75+ speakers` at 67px), two-column text blocks with 40px
titles, a two-column grid of video cards (16:9 picture, 24px title, 16px line), FAQ rows with a white rule and a down arrow, `Select your ticket` over two
`2px dashed #fff` boxes with a white full-width button, and a footer with the wordmark very large next to link columns in mono caps. No clock on the page.

### What the mock now draws from it

- Header in the theme's own ground (white for a light theme), the dark page the darker end of the theme's ground and text (a dark theme keeps its ground).
- Wordmark: brand in a box open to the right and the year in a four-corner box, corners drawn with gradients so they scale with the type.
- Field: the primary colour, full width, `50cqw` tall, the brand set in 5x7 block letters (inline SVG paths, no font) bottom aligned with seeded blocks and rosettes in the margins.
- Clock where the reference has its big price line (`--cd-t-big`, 67px at 1280, one row of four at every width), the dashed link to the next screen under it.
- Glance lines derived from the schedule (count, first to last time, venue); schedule as two-column cards whose picture is the slot in block type on one of the theme's three colours; the ticket box is a dashed box with a link to the next screen, not a second primary button.
- Not taken: price, FAQ, photos and video (the spec has no such fields), the carousel, the hamburger (the links wrap under the wordmark on a phone).

### Aisle, live (`aisle.wedding/example-wedding/ingrid-and-matteo`, `/grace-and-oliver`)

First viewport: a 59px bar tinted warm over the paper with tracked uppercase 10px labels (`EXAMPLE INGRID & MATTEO`, `CHAPTERS`) and a dark `Make your own` button;
a tracked eyebrow; the names at 224px in a condensed serif filling the screen, the `&` small and italic; the date line (22px serif, place in italic) at the fold; an italic line;
two stacked clock rows; `BEGIN` with an arrow; chapter dots (`00` to `07`) fixed at the right on desktop. At 390 the bar is one row (name, `CHAPTERS`, button), the names 89px.
Zola's sites answer 403 to headless Chromium and Joy's demo is not a wedding site, so Aisle stays the only wedding reference; Stripe Sessions and Vercel Ship were looked at as event neighbours only.

### What the mock now draws from it

- Bar (sticky, tinted from the project's own primary mixed 6% into its ground): drawn monogram (initials in a hairline circle), brand and the screens in tracked small caps, the page's one action as a dark square button. The button leaves the masthead; later screens have no bar button.
- Masthead: tracked eyebrow, names `clamp(4rem, 1rem + 18vw, 14rem)` capped by the longest name (`--n`), `date · place`, italic lines for a headline that is not the names and a tagline that is not a place, the clock, `Begin` with an arrow to the first chapter.
- Chapters: ordinal (`One`, `Two`) as a tracked label over the title in a `19rem` column; a closing signature with a hairline ornament; chapter index at the right from `80rem`.
- Not taken: the photographs, scroll reveals, the sticky `01 / 07` pill on a phone, the narrower condensed face (the mock has only system serifs, so the names are capped to fit).
