# Reference study: mobile habit / to-do / tracker app

Template: `mobile-app` (phone with a tab bar on Mobile; the same app at desktop width on Desktop and Tablet).
Example spec: SproutDo, a daily to-do list plus a virtual tree watered with coins.
Study notes for design taste only. No text, logo, mascot or image is copied. Studied 2026-12-10.

Two picks with different feel:

| | Calm productivity | Playful, game-like |
| :-- | :-- | :-- |
| Site | OpenTodo, <https://demo.open-todo.app/> (live app, no login, "Try the demo" gives a private sandbox) and <https://open-todo.app/> (marketing) | Finch, <https://finchcare.com/> and <https://finchcare.com/about-finch> (marketing, exact CSS) plus the app's own store screenshots (images) |
| Measured how | Computed styles of the live app at 1280, 820 and 390 | Computed styles of the website; the app screens are pixel measurements of the Google Play screenshots, scaled to a 390pt phone (marked "~") |
| Mirror | `web-mirror-studio/sites/open-todo.app` (marketing, serves offline) and `sites/demo.open-todo.app` (captured, but offline it shows only the "Try the demo" gate: the app needs its backend, study it from the screenshots) | `web-mirror-studio/sites/finchcare.com` (serves offline, hero and sections render) |
| Screenshots | `/tmp/refs/mobile-app/opentodo-*.png` | `/tmp/refs/mobile-app/finch-*.png`, `/tmp/refs/mobile-app/finch-store/*` |

Both mirrors above were served on 4460-4462 to check they render and are stopped. A third mirror, `sites/j-alicia-long.github.io` (Todo Now, runner-up below), was captured and not served.

---

## 1. OpenTodo (calm)

URL: <https://demo.open-todo.app/today> (app), <https://open-todo.app/> (site). Open source (AGPL), "A calm task list for your day, your home and your team."

### Why it fits

A real working app with exactly our screens: a Today list with a date header, a progress ring, rows with a check circle, a floating bottom tab bar and an add button on a phone, and a sidebar app on a desktop. It is quiet (one green accent, grey canvas, white surfaces, hairlines) and its list rows are the cleanest anatomy found for a to-do. It matches the factory's own rules (sentence case body, hairlines, no heavy borders), so a mock drawn like it sits in the same family. It is the right model for a small client's plain task or habit list.

### Screenshots (`/tmp/refs/mobile-app/`)

| File | What |
| :-- | :-- |
| `opentodo-1280-today.png` | Desktop, 1280x800, full page. Sidebar 256 + main panel |
| `opentodo-820-today.png` | Tablet, 820x1100, full page. Same sidebar, rows wrap to two lines |
| `opentodo-390-today-top.png` / `-mid.png` / `-end.png` | Phone, 390x844 at 2x, Today scrolled top, middle, end (the app scrolls an inner container, so a "full page" shot is one viewport; these three cover the page top to bottom) |
| `opentodo-390-complete.png` | The moment after checking a task: toast "Task completed, Undo", ring 3/8 to 4/8, header collapsed to a compact bar |
| `opentodo-390-today-4of8.png` | Same screen after the change: Up next moved on, Done today 4/8 |
| `opentodo-390-add.png` | Add sheet from the plus button |
| `opentodo-site-1280-full.png` | Marketing page, full |
| `scout/ot-sheet.png` | The five phone states side by side |

(Banner at the top of every app shot is the demo's own chrome, ignore it.)

### Measured: type (Inter-style sans, "OpenTodo Inter", system fallback)

| Role | Desktop 1280 | Phone 390 | Colour |
| :-- | :-- | :-- | :-- |
| Page title (`Today`) | 28/34, 650, -0.7px (-0.025em) | same | text `#17191c` |
| Date after the title (`Thursday, Dec 10 · 9h planned`) | 15/24, 400, inline to the right of the title, baseline aligned | 15/24, under the title | muted `#5c6169` |
| Lede sentence (`Three things matter today. 10 tasks are late, ...`) | 15/24, 400, max 72ch; key words 600 in text colour, clauses coloured (late = danger `#bd2f2a`, overload = warning `#8a5200`) | same, wraps to 3 lines | muted + status colours |
| Group header (`Today 5`, `Earlier 10`) | 12.5/18, 500; count chip 11.5/16, 500, tabular, muted `#5c6169` on `#e7e9ec`-ish pill | same | |
| Row title | 13/20, 400 | 15/24, 400 | text |
| Row meta (project, time, duration, tags) | 12.5/18, 400, tabular numerals | 12.5/18, 400 | muted `#5c6169`; time `#047857` (green) when it is the next thing, danger when overdue |
| Tab label | n/a | 11.5/12.65, 500 | inactive muted `#5c6169`, active text `#17191c` |
| Small card label (`UP NEXT`, `DONE TODAY`, `LATE`) | n/a | 11.5/16, 600, +0.2875px (0.025em), **upper case** | accent `#047857` / muted / danger. Our rule says no ALL-CAPS: use sentence case, 12px, 500 |
| Card numeral (`08:30`, `3`, `10`) | n/a | 28/34, 650, -0.7px; the `/8` after it 16px muted | |
| Nav item (sidebar) | 13/20, 500 active, 400 rest | n/a | |
| Marketing H1 / H2 / H3 / lede | 72/74.88 w650 -2.88px; 41.6/47.84 w650 -1.248px; 18/20.7 w600; 20.8/33.28 muted | | |

Ratio: 28 title, 15 body, 12.5 meta. Three sizes carry the whole app; hierarchy is size, then weight 650/600/500/400, then shade (text, muted, status colour).

### Measured: space, shape

- Mobile gutter 16 (list `x=16`, width 358 on 390). Desktop main content starts 25px from the sidebar edge (24 padding + 1 border).
- Phone Today stack, top to bottom (y at 390x844): compact top bar (menu left, more right) 44 / title 28/34 / date 15 / lede 3 lines / **Up next card** 358x98 / **two half cards** 174x112 each with a 10 gap / group header `Earlier 10` plus a pink `Reschedule` chip / group header `Today 5` / list card.
- Card: radius 16, padding 16, white `#fff` on canvas `#eef0f2`, no border, a very soft shadow; the Up next card and the Late card carry a faint top-to-bottom tint (`#f2f5f4`-ish to white; `#fef2f2` to white). We draw these as a flat tint.
- List on the phone is one white card, radius 16, rows 60 high (two lines: title 24 + meta 18 + ~9 padding each), hairline `#dee0e3` between rows that **starts at the title, not at the circle** (inset 48px).
- Desktop row: `li` 36 high, padding 8 8, gap 8, radius 6 on hover. Columns: check 20 | time 76 (right edge of the time column aligns titles) | title (flex) | project | chip | duration | chevron. When the main column is narrow (820: 556 wide) the same row becomes two lines: title, then project / chip / duration under it. It is a container query on the row, not a media query.
- Check circle: 24 on the phone, 20 on desktop, border 2px `#7c8799`, empty. Priority rows tint the circle: border and ~45% fill in p1 `#dc2626`, p2 `#ea580c`, p3 `#2563eb`. The checked circle itself was not captured (the row left the list at once and the toast appeared); our done mark stays the factory's filled `--ok` circle with a tick.
- Desktop frame: canvas `#eef0f2`; sidebar 256 wide, same canvas colour, no border; main panel is a white card with margin 8 8 8 0, radius 10, 1px `#dee0e3`, no shadow. Nav item: height 36, radius 7, padding 6 8, gap 8, 13px; active fill `#e7e9ec` and weight 500; rest transparent and muted. Count at the right, tabular, muted.
- Group header bar on desktop: 32 high, radius 6, fill `#f7f7f7`, chevron + label + count chip, actions (`Move all to today`, `Reschedule...`) ghost 12.5px 500 on the right, 32 high.
- Composer bar: 52 high (y 166 to 217), radius 8, fill `#f1f3f5`, a green plus, placeholder muted, four small tool icons right (date, flag, folder, tag). Under the header and the lede, above the groups.
- Section rhythm on desktop: header block 24 from the top, lede 8 below, composer 16 below the lede, groups 8 apart, 24 before the closing action.

### Measured: bottom tab bar (the part we need most)

- **A floating pill, not a full-width bar.** `position: fixed`, left 12, bottom 8, width 294 (4 items), height 66, radius full, fill white at 90% (backdrop blur, we skip it), 1px border `#e1e3e6`, padding 4, gap 2, a soft shadow.
- Item: 70 wide x 56 high, radius full, icon 20, label 11.5/12.65 weight 500, gap 2 between icon and label. All four are the same size.
- Active item: a filled pill `#e7e9ec`, text `#17191c`. Inactive: no fill, muted `#5c6169`. No accent colour on the tab bar, no underline.
- A 6px green dot at the top right of an icon marks "something here" (Inbox, Today).
- **Add button** beside the pill, not in it: circle 64, fill accent `#047857`, white plus, at x=314, same bottom as the pill (gap 8 between pill and button).
- A gradient scrim of height `5rem + 1.5rem` under both so rows fade out behind them (we can use a flat `--bg` strip instead).
- Labels: Inbox, Today, Upcoming, Search. Four tabs and a button; the left menu button in the header opens the full list of places.

### Measured: header, progress, reward, done, empty

- **Header (phone):** top bar is menu glyph left, ellipsis right, 24px glyphs, no title. The title `Today` is large, below it. After a scroll of ~120px the big title collapses to a centred compact bar: `Today` 16/24 600 plus a 14px ring with `3/8` (12.5 600 muted). The primary action is the circle at the bottom, not in the header. On desktop the actions (filter, view options, more, help) are 4 ghost icon buttons right-aligned on the title row; the main action is the composer bar below.
- **Progress / streak:** a ring card (`DONE TODAY`, ring ~50 diameter, stroke ~6, blue-green `#1d6fa5`-ish track fill on `#e7e9ec`, `3` 28 w650 then `/8` 16 muted). Numbers, not a bar. There is also a sentence under the date: "9h planned". No streak or reward.
- **Reward / done moment (plain):** checking a circle fills it, a bottom toast slides in above the tab bar (`Task completed` text left, green `Undo` right, close glyph, white, radius 12), the ring goes 3/8 to 4/8, the Up next card moves to the next task and the row leaves. Nothing else. No confetti. This is the calm baseline for a "done" state.
- **Late state:** a tinted card (`#fef2f2`) with a solid red circle 56 holding `!`, the number `10` 28 w650 `#bd2f2a`, a chevron; `Reschedule` is a pink pill (`#fef2f2`-ish fill, red text 12.5 500, chevron-down).
- **Empty state:** in the sibling calm reference (Super Productivity, `/tmp/refs/mobile-app/scout/superprod-1280.png`) Today with no tasks shows one line `No tasks planned`, one muted sentence and a single outlined button `Add more`, centred. OpenTodo's own empty state was not reached (its Today never emptied in the sandbox). Matches the factory rule: say one thing, offer one button.

### Anatomy outline, top to bottom (phone, Today)

1. Top bar: menu glyph left, ellipsis right (44 high, safe area above).
2. Title `Today`, then date and planned time in muted 15.
3. One sentence of lede with the facts coloured.
4. Up next card: label, big time `08:30` / "in 5h 28m" on the left, a vertical hairline, the task title 16/24 600 and a chevron on the right.
5. Two half cards, 10 gap: Done today (ring + `3/8`) and Late (red disc + `10`).
6. Group bar `Earlier 10` (collapsed) with the pink `Reschedule` chip right.
7. Group bar `Today 5` (expanded), then the list card with rows.
8. After the list: `Close the day` ghost action with a moon glyph (desktop and phone), then empty canvas.
9. Floating tab pill (4) + add button, fixed.

Desktop: sidebar (workspace switcher, search, add, a Tasks / Notes switch, Inbox, Today (active), Upcoming, Anytime, Calendar, Views, a `MORE` fold, Favourites, Projects with coloured dots and counts, user at the foot) + main panel (title row with the date, lede, composer, groups). The sidebar appears at **768px** and up; below it the sidebar is a drawer behind the menu glyph and the bottom pill takes over.

### Responsive behaviour

| Width | Behaviour |
| :-- | :-- |
| 1280 | Sidebar 256 + main (1016, content 966). Rows single line with columns. |
| 820 | Same sidebar, main 556 wide, rows two lines (title, then meta), composer bar keeps its tools. |
| 768 and up | Sidebar docked (width 256, `x=0`). |
| below 768 | Sidebar becomes a drawer (320 wide, off screen), the main panel loses its card frame and radius (canvas shows), page gutter 16, tab pill + add button appear, the list becomes a white radius-16 card, hero sentence wraps to 3 lines, the two half cards sit side by side down to 390. |
| **There is no phone frame on a field at any width.** The desktop app is a sidebar app; the phone is not drawn around it. | |

### ADOPT (renderer terms)

- Two-up frame by width: below `48rem` render the phone layout full bleed (no frame, no status bar 9:41, no rounded device corners); from `48rem` up render a **16rem side nav + main panel**, as the dashboard template already does (`.app[data-nav=side]`). Keep the phone-on-a-field frame only as the Landing hero picture, never as the Desktop view of the app. The same `composeScreen()` fills both.
- Tab bar: floating pill, `bottom: .5rem`, `left: .75rem`, height `4.125rem` (66), padding `.25rem`, gap 2px, radius full, `1px --line` border, bg `--bg`. Items `4.375rem x 3.5rem`, icon `1.25rem`, label `.71875rem`/500, active = `--field` fill + `--text`, rest = `--muted`. The primary action is a `4rem` round `--primary` button on its own, right of the pill. Replace the 3px bar indicator in `.tabbar i` with a drawn icon (circle, calendar rectangle, sun ring: plain geometric SVG, no emoji) and a fill for the active item. Four items max next to the button.
- Header: title `1.75rem`/650/-0.025em (matches `--t-title` at 28), date or eyebrow `.9375rem` muted on the same line at desktop, stacked on the phone; `tagline` as a 15/24 muted lede with the numbers in `--text` 600. Skip the dashed plum divider under this header on the phone (OpenTodo has none; the factory rule says only app page headers get it, keep it on desktop).
- Row: check circle `1.5rem` (phone) or `1.25rem` (desktop), 2px `--muted` border; title `.9375rem` phone / `.8125rem` desktop, weight 400; meta line `.78rem` muted under the title; hairline starts at the title edge (`margin-left: 3rem`); rows `3.75rem` high on the phone with a meta line, `2.25rem` high without. The item's `Meta` goes right as muted tabular text on desktop, and moves into the meta line on the phone.
- Group header bar: `2rem` high, radius `.375rem`, `--field` fill, label 500 `.78rem`, count chip muted.
- Progress: one card with a ring and `n/m` (`28px/650` numeral, `/m` muted 16), replacing the `1 of 5 done` pip line on the phone, or sitting beside the Up next card. Keep the pip line on desktop.
- Done moment: ring and count change, the row greys, a toast above the tab bar with `Undo`. No confetti.
- Cards `1rem` radius, `1rem` padding, `.625rem` gap, flat tint instead of a gradient.
- Colour roles (light): canvas `#eef0f2`, surface `#fff`, text `#17191c`, muted `#5c6169`, border `#dee0e3`, selected fill `#e7e9ec`, accent `#047857`, accent soft `#e9f1ed`, danger `#bd2f2a` on `#fef2f2`, warning `#8a5200` on `#fffbeb`, success `#047857` on `#ecfdf5`. Map to our 7 theme colours: Background = canvas, Surface = card, Text, Muted, Primary = accent, Secondary = info, Accent = warning.

### NOT to take

- Upper-case card labels with letter-spacing; the backdrop blur; the gradient tints; the project dots / labels / filters / favourites (the spec has none); the Tasks / Notes switch; the shortcuts hint, `Process` inbox button and demo banner; the animated kerb stripe is ours, not theirs.
- Priority tinted circles are only useful when the spec marks a row `bad` or `now`.

---

## 2. Finch (playful, game-like)

URL: <https://finchcare.com/> (home), <https://finchcare.com/about-finch>, plus store images from <https://play.google.com/store/apps/details?id=com.finch.finch> (screenshots at 1000x1778).

### Why it fits

SproutDo is Finch's loop: do small things, feed a creature or plant, see it grow. Finch is the best-known "to-do list as a game": a scene on top, your goals as big white pill cards with a chunky check button, a per-goal reward number, a count sentence, a progress screen made of round icon rows. Its site is the same system: Rubik, round, chunky 4px-lip buttons, mint and sky. It shows how playful stays tidy (white cards, one accent per screen, big radius) instead of busy. The app UI is not public, so the in-app numbers below come from the store screenshots (images) and are marked "~".

### Screenshots

| File | What |
| :-- | :-- |
| `finch-store/s4-goals-today.jpg` | Home: scene, Adventuring card, `3 goals left today!`, goal rows with reward and check button |
| `finch-store/s2-goal-buddies.jpg` | Shared list: two people, two check columns (violet, blue, green states) |
| `finch-store/s5-progress.jpg` | `My Self-Care Progress`: icon, name, a dot and bar sparkline per row, dashed `Start a new area` row |
| `finch-store/s1-hero.jpg`, `s3-valentine.jpg` | Hero art and the reward/social sheet |
| `finch-store/crop-goals-and-progress.png` | Zoomed crops of s4 and s5 used for measuring |
| `finch-home-1280-full.png`, `finch-home-390-full.png` | Marketing home (hero is one 100vh scene; the page scrolls an inner container, 1216 tall) |
| `finch-about-1280-full.png`, `finch-about-390-full.png` | About page, full, 1280x5384 and 390 (780x17616 at 2x) |
| `scout/finch-sheet.png` | About page at 1280 and 390 side by side |

### Measured: website CSS (exact)

Font **Rubik** everywhere (weights 400/500/700). Colours: text `#313131`, muted `#66757f`, mint `#eaf6ea`, card grey `#f8f8f8`, button yellow `#ffc954`, button lip `#f1b712`, hero stroke and subtitle blue `#386d84`.

| Role | Size / line / weight | Notes |
| :-- | :-- | :-- |
| Home H1 | 52/58.5, 700, white | `-webkit-text-stroke 13px #386d84` plus `text-shadow 0 2px 0 #386d84`: an outlined sticker. We do not draw stroked text (see NOT). |
| Home subtitle | 28/33.6, 500, `#386d84` | |
| About H1 | 48/57.6, 700, `#313131` | max 591 wide, two lines |
| H2 | 32/38.4, 700 | centred sections |
| H3 (card title) | 24/28.8, 700 (3-step titles 20/24, 700) | |
| Intro / body | 18/26.1 text; 16/23.2 muted `#66757f` | |
| Eyebrow | 12/14.4, 500, +0.8px (0.067em), upper case | `GET TO KNOW FINCH` (we use sentence case 12px 500 muted) |
| Small print | 12/17.4, 400, muted | |
| Nav | 14/20.3, 400 | in-page anchor row under the hero |
| Button | 16/23.2, 500, padding 8 16, radius 12, fill `#ffc954`, **bottom lip `box-shadow: 0 4px 0 #f1b712`**, height 44 | `Get Finch ↗`; the physical, pressable look |

Layout: header `24 32` padding, container 1200 (`40..1240`), hero padding `64 32`, two columns (text 591 | art 480), section padding `64 32`, section title block max 700 centred, step row 3 columns (357 each, gap 32), step number a 32 circle mint `#eaf6ea` weight 700, feature cards **radius 24, padding 24, fill `#f8f8f8`** in a 2x2 grid (342 wide on a phone, one column), a free-vs-plus pair where the paid card is `#fff8e1`-ish with a 2px `#f0f0f0` border, a story panel `#eaf6ea` radius 36 padding 64, footer band `#eaf6ea` padding `64 24`. Sections breathe 64 apart, no hairlines, no shadows except the button lip.

At 390: single column, header logo left + yellow button right, hero art under the text (scaled to 376 wide), store badges stacked side by side, nav links wrap to two rows, step columns become a vertical list with art on top of each, cards stack full width (342). Nothing is hidden; order stays.

### Measured: app screens (store images; "~" = scaled to a 390pt phone, factor 0.62)

- **Scene on top:** sky `#9DDDFF` / `#A8E1FF`, or grass `#7CB75D`, a creature drawn flat with a soft ground shadow; the scene takes roughly the top 40% of the screen and the list slides over it (the list sits on the grass, so the page background is the scene's own colour). A speech bubble carries the one-line voice (`Nourish what matters to you, cheep!`).
- **Status card** (`Adventuring`, `back in 7:36`): white `#fff`/`#f5f9fa`, radius ~24, height ~86, margin 16, title bold ~17 left, time right muted ~15, below it a dashed track (round dashes) from a yellow bolt disc ~28 to a yellow `?` disc ~28.
- **Count sentence:** `3 goals left today!` bold ~20pt, white on the grass, with a small calendar glyph. Under it a rule line with `START THE DAY` (12pt, 600, letter-spaced, white) and a ~24pt rounded chevron button at the right end: a collapsible group header.
- **Goal row (the playful row):** white `#fff`, radius ~24 (a pill with big corners), height ~76, left margin 16 right margin 16, **gap between rows ~8**. Left: a drag grip of 3 dots (muted, ~3pt), then a ~52pt round tile `#F0F0F0` holding the goal's picture, then the title **bold ~17-18pt `#292929`**, then at the right the **reward `5 ⚡`** (number ~15pt `#676D72`, a 14pt amber bolt `#F5AF43`), then the **check button**: ~46x38pt, radius ~10-12, fill `#F0F0F0`-light grey, a green tick `#5BAF57`-ish, with a ~2-3pt darker bottom lip (the same chunky lip as the website button). When done, the tick button turns solid green with a white tick (see the Goal Buddies screen: violet / blue / green round checks per person).
- **Shared list (Goal Buddies):** one white card, radius ~16, rows divided by hairlines, two avatar discs at the top right of the card, two check columns, one per person, a filled coloured disc with a tick = done, a hollow ring = not yet.
- **Progress screen:** page `#F8F8F8`; each area is a white card (1px `#EEE`, soft shadow), radius ~16, height ~86, gap ~10, left a ~62pt solid coloured disc with the area's picture (blue, yellow, green, orange), the name 17pt 600, and at the right a **sparkline of day pips**: a dot for a tiny day, a pill whose height grows with the effort, a hollow ring for an empty day, a trailing dot for today. A dashed-outline `Start a new area` row at the end with a dashed plus circle, muted.
- **Rewards:** every goal row advertises its reward (`5 ⚡`), completing fills the check, the creature reacts in the scene (the bubble speaks). Streak and friends sit on separate screens. The tab bar is not visible in these screens (not observed); do not infer.

### Anatomy outline, top to bottom

App home: scene (sky or grass, creature, speech bubble, a heart-flower being watered) / status card / `3 goals left today!` / `START THE DAY` group header / goal rows (grip, picture tile, title, reward, check) / more groups.
Marketing home: logo left, one yellow button right / outlined H1 / subtitle / two store badges / rating `5.0` with five stars / a looping scene of cloud, hills, a bush and the creatures.
About page: header / hero (eyebrow, H1, intro, muted line, store badges, small print | art in a mint blob) / anchor nav / `How does Finch work?` 3 steps with number discs / `Self-care tools` 2x2 grey cards (picture panel, eyebrow, title, text) / a lone line with a small art / free vs Plus pair / mint story panel / FAQ accordion (title left, rows right) / mint footer band with badges.

### ADOPT (renderer terms)

- Playful flavour changes **shape, weight and surface**, not structure: row radius `1.5rem` (not `.625rem`), row height `4.75rem` (76), row gap `.5rem` and **no hairline** (each row is its own white card on a tinted ground), title 17/700 in the rounded font, the reward `5 coins` in 15 muted before the check, the check as a `2.875rem x 2.375rem` rounded square with a 3px lip (`box-shadow: 0 3px 0 <primary darker>`), done = filled primary + white tick. Page ground is the theme's Secondary/Background tint (mint or sky), cards `--surface`.
- A **scene plate** at the top of the Today screen (our mock draws geometric plates): `~40%` of the phone height, a flat sky or grass colour with a ground ellipse and one simple geometric figure (tree = trunk rectangle + 3 circles that grow with the count; pet = circle body). Keep it one colour family. It stays a plate; no image.
- A count sentence as the group title: `3 goals left today!` / `Three of five habits left.` (our tagline), bold 20 in the rounded font, then a rule with a small `Start the day` label and a chevron chip on the right end.
- A status card above the list, radius `1.5rem`, with a title, a time and a dashed track: use it for the streak or the watering progress (pips already exist: `.seg`).
- Chunky button: `.btn` gets `height 2.75rem`, radius `.75rem`, `box-shadow: 0 4px 0 <primary 20% darker>`, weight 500, for the playful designs only (`Get Finch` button is `#ffc954` with lip `#f1b712`).
- Cards on the marketing/landing side: radius `1.5rem`, padding `1.5rem`, `#f8f8f8`, 2x2 grid, one column at 390; sections `4rem` apart, no hairlines.
- Colour roles: ground sky `#9DDDFF` or grass `#7CB75D`; card `#fff`; text `#292929` (app) / `#313131` (site); muted `#676D72` / `#66757f`; accent one: yellow `#ffc954` (lip `#f1b712`) or green; mint `#eaf6ea`; reward bolt amber `#F5AF43`.
- Font roles for `rounded`: Rubik-like geometry, weights 500 and 700 only; the title row is 700, the meta 400-500.

### NOT to take

- Outlined sticker headings (13px stroke): gradient/glow-like decoration, hurts legibility; mascots, emoji reward faces, confetti, bubbles with copy; the Valentine and adventure scenes; the 12px upper-case eyebrow; text over a photo-like scene without a plate; coloured text stroke on titles; the cookie banner and badges.
- The rating row with stars; store badges; per-person check columns (the spec has one person).
- A scene taller than 40% of the phone: our rows must stay on the first screen.

---

## Translation

### Template structure (what the mock draws)

Same data, two frames, chosen by width (Desktop/Tablet vs Mobile) and two flavours, chosen by mood:

```
Mobile (< 48rem, full bleed)          Desktop / Tablet (>= 48rem)
-----------------------------------   ---------------------------------------
[safe area]                           side nav 16rem (brand, screens, active
[menu]                    [more]        item filled, count right)  | main panel
Headline (28/650)                       Headline  Eyebrow (inline, muted)
Eyebrow / date (15 muted)               Tagline (15 muted lede)
Tagline (lede, numbers in ink)          Composer bar: Cta (primary) beside field
[progress card(s)]                      [progress: ring card + pips]
[group bar] [list card of rows]         [group bar] [rows with columns]
                  [tab pill][Cta FAB]
```

- **Tablet** (48rem to 64rem): same side nav but 14rem and the rows wrap to two lines (OpenTodo at 820). At 64rem+ use `16rem` (the dashboard rule).
- **Mobile**: the page is the phone. No 9:41 status strip, no `--r-phone` frame, no `.stage` field. Where the mock must show a phone (a Landing hero picture, or the owner viewing the template in a wide window), the frame is a landing-style picture, not the app's desktop view.

### Which site each flavour follows

| Mood | Follows | Frame details |
| :-- | :-- | :-- |
| calm, elegant, bold, techy | OpenTodo | Flat hairlines, radius `.625rem`/`1rem`, weight 400/500 rows, 650 title, accent only on the add button, a ring + numeral for progress. `elegant` = same structure with the serif title at weight 600 and no tint on cards. `techy` = same, with Mono for numerals (time, counts, coins), already a factory habit. `bold` = same, title 36 and the accent fill on the active tab pill. |
| dark | OpenTodo | Dark tokens: canvas lowest, card one step up, hairline `--line`, pill fill one step lighter; tab pill and FAB stay as drawn. OpenTodo's dark theme itself was not measured. |
| playful, festive, warm | Finch | Rows become separate white cards radius `1.5rem` height `4.75rem` gap `.5rem`, no hairline; ground tinted (mint, sky or warm); scene plate on top; chunky check button with lip; reward in the row; count sentence as group title; tab pill becomes a white pill with a `--primary` active fill and a 2px lip. `festive` adds a second accent for the reward bolt/coin; `warm` uses cream ground and cocoa text (Todo Now, runner-up). |

Font: `sans` = Inter-like 15 body; `rounded` = Rubik/Nunito-like, weights 500 and 700 only, strongly recommended for the playful flavour; `serif` / `display` for titles only, never in rows; `mono` for numerals only.

### Spec fields to drive each part

| Spec field | Drives |
| :-- | :-- |
| `template = mobile-app`, `mood`, `font`, `theme` (7 colours) | Flavour (table above), type family, colour roles (Background = canvas, Surface = card, Text, Muted, Primary = add button / active mark / tick, Secondary = ground tint in the playful flavour, Accent = reward / warning) |
| `screens[]` (`id`, `name`) | Tab pill items (use `name`, up to 4 plus the add button; a fifth screen goes in a sidebar-only list or behind the header menu [INFERENCE: no reference showed a fifth tab]); side nav items on Desktop/Tablet; the active screen is `on`/`aria-current` |
| `screens[].eyebrow` | The date line beside the title (OpenTodo `Thursday, Dec 10 · 9h planned`); Finch's `START THE DAY` rule label if the mood is playful and no items carry groups |
| `screens[].headline` | `h1`, 28/650 phone, same on desktop |
| `screens[].tagline` | The lede under the header (OpenTodo's sentence) or Finch's count sentence (`3 goals left today!`, bold 20 on the ground) |
| `screens[].cta` | Mobile: the round add button beside the tab pill (label becomes `aria-label`). Desktop: the composer bar's placeholder/label and its primary button (one primary per screen; never both the FAB and a header button) |
| `screens[].items[].title` | Row title; for a check-list screen the check circle is drawn |
| `items[].text` | Second line of the row (muted 12.5) |
| `items[].meta` | The right detail on desktop (time, duration, reward `5 coins`); on the phone, appended to the meta line, except in the playful flavour where it stays right of the title as the reward before the check button |
| `items[].status` / done, now, bad | Circle state: open ring / accent ring / red / filled + tick; done rows grey and strike nothing (muted text only, as in factory rules) |
| `layout` (list vs grid vs form) | A `list` screen is the Today stack; a `streaks` screen (pip rows) copies Finch's progress row (round icon disc, name, day pips right); a `form` screen (New habit) is the add sheet: a bottom sheet with a grabber, `Add a task` title and close, a field, two rows of dashed chips, a round send button (OpenTodo `opentodo-390-add.png`) |
| Habit/to-do detection (3 to 14 rows, one done) | The progress block: calm = ring card (`3/8`) on the phone and pips on desktop; playful = the count sentence plus the dashed track card |
| SproutDo specifically | Coins = `items[].meta` (`5 coins`); the tree = the scene plate (grows with the done count); watering = the primary action on the plate card; the daily to-do list = the Today rows |

### Empty and done (consistent with the factory rule: say one thing, offer one button)

- No items: header, one muted line from the tagline if present, the one primary button, centred (no invented copy). Ring card and group bars are omitted.
- All done: ring card shows `n/n`, the count sentence reads from `tagline` (never invented), the done rows stay listed greyed, the toast is not drawn (it is a transient state).

---

## Rejected candidates (one line each)

- **Things** (culturedcode.com/things): beautiful and calm, but the page is Mac/iPhone screenshot images (8598px of pictures), nothing to measure; its structure (Today with a star, list on white card, large rounded sheet) is covered better by OpenTodo.
- **Todoist** (todoist.com): marketing with the product only inside animated images; the web app needs a login; red `#e44332` accent and 64px display type measured nothing we need.
- **TickTick**: web app behind login; marketing shows a blurred app window.
- **Habitica**: sign-up wall on the home page, app behind login, pixel avatars (art we cannot draw).
- **Streaks** (streaksapp.com): orange `#ff6f4c`-style page, condensed all-caps display type, the phone shows a ring grid as an image; the ring grid is the one idea worth keeping (round icon + ring per habit) and Finch's progress screen gives the same without the shouting.
- **Forest**: single dark-green hero with one plant, no product UI on the page.
- **Structured**: full-screen video hero, nothing static to study.
- **Tiimo**: cookie wall blocked the page at capture; not studied.
- **Duolingo**: landing is illustration only; the learn UI needs a login.
- **Habitify** (screenrove gallery): quiet and good but images only, and Mac-style sidebar like OpenTodo's.
- **HabitTrove** (demo.habittrove.com): coins and rewards fit SproutDo, but the demo is a shared multi-user sandbox (public names, other people's data), the dashboard is empty, and the UI is a plain dark-sidebar shadcn dashboard.
- **HabitFlow** (habit-flow-mauve.vercel.app): live and tidy, but a generic stats-card dashboard with no phone idiom.
- **Super Productivity** (app.super-productivity.com): real app, side nav, good empty state (one line, one button); too much desktop chrome (Projects, Tags, Planner) for a client mock; used only for the empty state.
- **Habitotchi**: live pet-on-a-screen demo, but a dark purple pixel-font novelty; too far from a small client's app.
- **Todo Now** (j-alicia-long.github.io/todo-now, mirrored, runner-up for `warm`): cozy cream and cocoa, a seedling mark, pastel tags, white cards on a tinted column; it uses upper-case column labels and a card per task, which our rules forbid; numbers not measured.
- **Flux, EndyList, Sleek habit template, DailyPaw**: glass blur, gradients, or a waitlist page; no better than the picks.

## What could not be checked

- OpenTodo: dark theme not measured; its own empty state and a fully done day not reached (the sandbox kept re-sorting); the Upcoming, Search and project screens only seen once at 390; no real device, only emulated 390x844 at 2x.
- Finch: the in-app screens exist only as store images (cropped, JPEG), so row sizes, radius and colours are estimates scaled to 390pt, not computed styles; the in-app bottom tab bar and settings were not visible in any public image; the home page animation was not recorded.
- The `demo.open-todo.app` mirror does not run offline past the gate (backend).
- Colours given as hex were converted from the sites' oklch / colour-mix values through a canvas, so mixes (tints) are within a few units of the originals.

## Round two: OpenTodo and Finch measured again (phone flavours)

OpenTodo was taken on the live sandbox at 390x844 with 2x pixel ratio (`~/.cache/mock-refs/planner/otd-390-*.png`), Finch on its
site at 1280 and 390 and the App Store screenshots (`finch-*.png`, `finch-app-4-6.jpg`). The round-one phone had the pill, the
FAB and a ring card; the owner's 60% came from what was missing:

| Seen on OpenTodo's phone | Round two draws |
| :--- | :--- |
| A 49px bar: a menu at the left, a more at the right, nothing else; a soft green-to-blue wash behind the top 20rem | menu, the app's name centred, more; two radial washes of the primary and the secondary |
| Title 28px/650 and the date line under it (15px muted), then the sentence (15px/24px, first clause in ink) | the same, the date under the title |
| Up next: a white card, radius 16, `UP NEXT` 12px/600 capitals in green, `18:00` 28px/650, `in 53m` 12.5px, a 2px divider, the task in 17px/600, a chevron | the first open timed task: time and project (or estimate), no relative time because the spec has no clock |
| Done today: a ring and `3/10` 28px; Late: a pink card, a red disc with an alert, `3` | the same; Late only when a task is late; Done spans the width when alone |
| Bands: no fill, a chevron, `Earlier 3`, a pink `Reschedule` pill at the right | the same; `Move all to today` stays on the wide page only |
| Rows: white card radius 16, 60px rows, ring 24px in a 48px target, title 15px/24px, one meta line: date and time together (`Yesterday 09:30`, red), project dot and name, tag icon and comma list of labels, repeat icon | the same cells in one wrapping line |
| Week strip: seven 46x74 tiles, radius 16, weekday, number, up to three green dots | one tile per band that is a day, same tile |
| Tab pill 294x66: Inbox, Today (sun), Upcoming, Search with 11.5px labels, the active one a grey pill, next to a 64px FAB, both with a soft shadow | four screens at a time with icons from the screen's name; Today is a sun, as there |

Finch, the playful flavour: the home is a scene (sky, hills, the pet, a bubble) over a grass ground that continues behind the
list; a status card (`Adventuring`, `back in 7:36`, a dashed track between two round badges); `3 goals left today!` bold with a
calendar tile; `START THE DAY` in capitals with a rule and a chevron chip; goals as white pills (grip, a round picture tile,
17px/700 title, `5` and a bolt, a 46x38 check with a 3px lip). Progress is a light page under a sky with a speech bubble; each
area a white card with a 62px solid disc, the name in 17px/600 and day pips (a dot for a light day, a taller pill for a heavy
one, a ring for none), then a dashed `Start a new area` card. Not taken: the mascots, the city and the park, the stickers, the
store badges, the rating row, per-person check columns.
