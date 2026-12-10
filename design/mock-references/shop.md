# Shop shelf: references for the Ecommerce template

Template: small e-commerce (bakery, ceramics or craft shop, plant or coffee seller). Screens: shelf of about 6 products, a product page, a cart. Two picks with different feel:

| Feel | Pick | URL |
| :--- | :--- | :--- |
| Warm, food and craft | **Volare Bread** (Shopify, NZ bakery) | https://volarebread.com/ (shelf `/collections/sourdough-breads`, product `/products/volare-grain-sourdough`) |
| Clean, minimal | **Shopify Horizon**, first-party reference theme demo | https://theme-horizon-demo.myshopify.com/ (shelf `/collections/all`, product `/products/allied-down-hooded-blouson-424`, `/cart`) |

All numbers below were read with `getComputedStyle` in headless Chromium at 1280x900 and 390x844, 2026-12. Colours are hex of the computed value. Font sizes are px with rem in brackets. Nothing here is copy, logo or photography; only structure and taste.

Screenshots (full page, whole document, top to bottom) are in `/tmp/refs/shop/`:

- Volare: `volare-home-{1280,390}.png`, `volare-shelf-{1280,390}.png`, `volare-pdp-{1280,390}.png`, cart drawer `volare-cart-drawer-1280.png` and `volare-cart-390-vp.png` (a drawer is fixed, so these two are one viewport), viewport crops `volare-pdp-1280-vp.png`, `volare-pdp-390-vp.png`, `volare-shelf-390-vp.png`. The Volare full-page shots show a grey tint over the first window height: that is a fixed scrim of the page's slide-over panels stretched by the capture, not the design (computed ground is `#f6f6ef`).
- Horizon: `horizon-{home,shelf,pdp,cart}-{1280,390}.png`, plus `horizon-cart-drawer-1280.png` (viewport, the "added" state of the Add button).
- First look at all candidates: `survey/` (viewport shots of the home pages, full pages of the Shopify theme demos).

Horizon's page scrolls inside `.page-wrapper` (body is `overflow:hidden`), so its full-page shots were taken with the viewport set as tall as the document.

---

## 1. Volare Bread: warm, food and craft

**Why it fits.** A real small bakery on Shopify: one cream ground, one ink colour (a sage green) used for text, lines, the announcement bar and the main button; no card boxes, no shadows, no gradients; the product picture floats on the ground; the product page is a bordered grid like a ledger. It is exactly the shape a bakery, ceramics or coffee client wants, and it is nearly free to draw with our primitives (hairlines, one colour, a plate). Typeface is a typewriter mono ("quadrant"), which maps to our `mono` font choice; the structure works in any of our fonts.

**Mirror.** `/home/thearesia/Projects/web-mirror-studio/sites/volarebread.com` (home), `volarebread.com__shelf`, `volarebread.com__product` (see the end of this file for the capture result).

### Measured

Colours: ground `#f6f6ef`, ink (text, lines, button border, announcement fill) `#4d6152`, inverse text on the bar `#f6f6ef`, button fill on the cart and product page `#4d6152` with `#ffffff` text, outline button fill `#ffffff`. One ink, one ground, white only inside the outline button. Hairlines are the full ink colour at 1px, not a muted grey.

Type (one family, weight 400 everywhere; hierarchy is size and ALL-CAPS only):

| Role | 1280 | 390 |
| :--- | :--- | :--- |
| Collection h1 | 35px (2.2rem) / 49px, uppercase, centred, mb 15 | 30px / 42px |
| Card title (`p.h5`) | 20px (1.25rem) / 28px, uppercase, centred, max 220px wide | 19px / 26.6px |
| Price | 14px (.875rem) / 21px, lowercase digits, centred | same |
| Body, intro, nav, button | 14px (.875rem) / 21px (19.6px in descriptions) | same |
| Product page h1 | 22px (1.375rem) / 30.8px uppercase, centred | 20px / 28px |
| Section h2 on home | 20px / 28px uppercase | same |
| Button | 14px / w500 uppercase | same |

Layout and rhythm:

- Announcement bar: 40px high, ink fill, cream text 14px, one sentence, centred (wraps to 79px at 390).
- Header: 72px high on the cream ground, with a 1px ink line under the nav row inside the 40px gutters (`.main-nav__border`; the header itself has no border). Left: wordmark 14px. Centre: 8 nav items 14px uppercase, gap about 30px. Right: search and account icons (about 14px), then the text `CART(0)` 14px uppercase (no bag icon, no bubble). At 390: wordmark left, icons, `CART(1)`, then a two-line burger; the nav is a drawer.
- Page gutter 40px (2.5rem) at 1280, 30px at 390. No max-width: the grid is `1200px` inside the 1280 viewport.
- Shelf head: 60px top padding, h1, intro in a 500px column (14px, centred), then 30px.
- **Shelf grid: 4 columns at 1280** (`w-3/12`): card 278px wide, column gap about 30px (`x` = 40, 348, 655, 963), row gap 40px (card 469 high, row step 509). At 390 it is **one** column of 330px (`xs:w-6/12` is off below the `xs` breakpoint); the mock keeps two across on a phone instead, see Translation.
- **Product card (no box):** picture area is a square (`pb-square`, 278x278 at 1280, 330x330 at 390) with a transparent cut-out photo `object-fit: contain` on the ground; 15px gap; title (up to 3 lines, centred, uppercase 20px, the block is bottom-aligned so prices line up across a row); price 14px; then the add button, `160x42px`, white fill, 1px ink border, **radius 10px**, uppercase 14px, text "Add to cart". No badge, no description on the card, no quick-view.
- The card carries a hover image layer (`card__hover-img`) that swaps the picture; the mock skips it.
- **Product page (1280):** an 18-column hairline grid, 1200px wide at x=40: a full-width title row is not used; the left cell is the picture (600px wide, picture 500x600 centred, two dots under it), the right cell (600px) has a **bordered stack**: title + stars row (98px, border-bottom 1px), then a centred column of `max-width: 500px; padding: 0 40px` holding price (14px, py 30), the description (14px, 20px lines, centred), then a `50px` quantity row (minus, 1, plus, centred, border-bottom 1px), a `50px` row `Price: $9.50`, and the **add-to-cart as a full-width block, 64px high, ink fill, white 14px uppercase text, radius 0**. The cells share 1px ink borders, so the whole product is one ruled box. At 390 the cells stack: title row, square-ish picture row 400px, then content, all with the same 1px borders, button 328x64.
- After the product box: a 3-column strip (icon, 14px caps title, 2-3 lines of 14px text), a full-bleed photo band with centred white text, a split image/text, an ingredients list with a nutrition table (hairline rows), reviews, "Might we suggest" 3 cards. The mock only needs the first box and, at most, the strip.
- **Cart:** a right drawer, 500px wide at 1280 (full screen at 390), cream, `40px` side padding, sections separated by 1px ink lines: `CART` and `CLOSE` (14px caps) in a 71px head; a boxed delivery note (14px, centred, fill `#f4f1ea` on the `#f6f6ef` drawer, hairlines above and below); the line item: thumbnail about 90px, name caps 14px, price right, quantity stepper (minus 2 plus) and line total, a small muted `Remove`; "You may also like" 2 rows (thumb, name, price, outline add button right); then right-aligned `Subtotal: $9.50` and a 2-line shipping note (14px), a **full-width ink button, 420x65, `CHECKOUT`**, and a centred `CONTINUE SHOPPING` text link. There is no separate cart page used.
- Footer: 361px high, cream, no fill change, 4 text columns of 14px links, an email field with an underline and an arrow, one outline button (216x42, radius 10px); a 1px ink rule above and at the very bottom.
- Home: hero is 900px (viewport) with a darkened full-bleed photo, white 35px uppercase title, white outline button (267x38, radius 10px). Then sections 515 to 530px high alternating a text block (left, 20px caps h2, 14px text, outline button) with a picture, a 3-up shelf with the same card, a quote band, a 4-up location strip. Sections are separated only by space plus a 1px ink line.

### Adopt (in our renderer's terms)

1. **One ink, one ground.** Page ground = the theme background; text, hairlines, the announcement fill and the primary button fill are the same colour (theme `primary` / text). The only third colour is the card or button white. No muted greys for lines.
2. **Shelf card has no box.** `.product` = plate, `1.25rem`/`1.125rem` title centred, price `.875rem`, one ghost button below. Keep our `.buy` with `margin-top: auto` so prices and buttons align when titles wrap to 2 lines (Volare does the same with a bottom-aligned title block).
3. **Plate square (1/1) for food and craft**, not `5/4`; the picture sits on the ground with no frame. Cards 3 across at 1280 for 6 items (we already do this), gap `--s6` (2rem) across, `--s6` down.
4. **Header** `4.5rem` (72px) with a 1px ink line under it, wordmark left, nav centre, `Cart 0` text right; keep the text cart (we have `Cart <b data-cart>0</b>`), upper-case only in the mono/elegant moods.
5. **Announcement bar** `2.5rem` high, theme-ink fill, background-colour text, `.875rem`, centred, one sentence. Only when the spec gives text for it (see Translation).
6. **Product page as a ruled box (warm flavour):** picture cell and info cell side by side at `>= 40rem`, each cell 1px hairline, info stack = title (1.375rem), price (`.875rem`), 1 paragraph, a quantity row (minus, 1, plus), then the **add button full width of the info column, `4rem` high, ink fill, no radius**. This is the one place radius is 0; elsewhere keep our `.625rem`. Stack below `40rem`.
7. **Cart (warm flavour):** a single column list or right drawer at `500px`: hairline rows, thumb plate, name, price right, stepper, then a right-aligned subtotal and a full-width ink `Checkout` button `4rem` high, then a text link `Continue shopping`.
8. **Outline button:** white fill, 1px ink border, radius `.625rem`, `.875rem` / 500, `0.625rem 2.5rem` padding. Our `.btn.ghost` is the same thing; give it a white fill in the warm flavour.

### Do not take

Hover-swap second photo; the stars/reviews widget; the 20px caps product titles at 6 characters per line (we keep `.rt b` weight 500, sentence case in the non-mono moods); the 3-col icon strip; full-bleed photo bands and the quote band (the mock draws no photography); the cookie and region banners; the mono font itself (that is a mood choice, not a structure rule); the one-column mobile shelf (a 330px square per loaf is a full screen; two across reads better).

---

## 2. Shopify Horizon (demo theme): clean and minimal

**Why it fits.** Shopify's newest first-party reference theme: white ground, one near-black text colour, 14px body, a 4/5 picture grid with the title and price in 14/12px under it, no boxes, no shadows, one rounded black button style (`14px` radius) for add, check out and the pills, one hairline weight. Product page: a flush 2-column picture mosaic on the left (two thirds) and a sticky narrow info column on the right (one third). It is the plainest well-made shop there is and it is the same restraint as the factory's own pages.

**Mirror.** `/home/thearesia/Projects/web-mirror-studio/sites/theme-horizon-demo.myshopify.com` (home) and `...__shelf` (see the end of the file for the capture result). It is a demo store with men's clothing; take the structure, not the stock.

### Measured

Colours: ground `#ffffff`, text `#333333` (titles, h1) and `#000000` (price, body, button text on white), button fill `#000000` with `#ffffff` text, secondary hairline/border `#dfdfdf` (quantity box; computed border is black at low alpha), cart summary panel `#f5f5f5`, picture backdrop comes from the photo (`#e8e7e0` warm light grey). Accent: none; the only colour is the "Buy with Shop Pay" button (`#5a31f4`), which we skip.

Type (Inter; headings are Inter bold, only the home hero uses a display face):

| Role | 1280 | 390 |
| :--- | :--- | :--- |
| Collection h1 | 48px (3rem) / 48px, w700, left | 36px / 36px |
| Home hero h2 | 56px (3.5rem) / 56px, w700, white on photo, centred, hero 519px high at a 900px window | not measured |
| Section h2 ("Featured products", "You may also like", "Join the club") | 24px (1.5rem) / 24px, w700 | 24px |
| Product page h1 | 32px (2rem) / 35.2px, w700 | 32px / 35.2px |
| Cart h1 | 24px / 24px w700 with a round count chip | same |
| Card title (`h4`) | 14px (.875rem) / 22.4px, w400, `#333` | same |
| Card price | **12px (.75rem) / 14.4px, w500, `#333`** | same |
| Body / paragraph | 14px (.875rem) / 22.4px | same |
| Cart line title | 16px (1rem) / 25.6px | 16px |
| Button label | 14px / 22.4px, w400 | same |

Layout and rhythm:

- Header: **66px** at 1280 (60px at 390). Left: wordmark 16px w600 + `Shop`, `Contact` 14px (gap about 28px). Right: search, account, bag icons (24px hit area), and a **20px circle count bubble** (`#333` fill, white 12px number) on the bag at top-right. At 390: burger, search left; wordmark centred; account and bag right. No announcement bar in the demo.
- Page gutter 40px at 1280, 16px at 390; content spans the whole 1200px (`--page-width: narrow` sets a 1200px cap, nothing narrower).
- **Shelf grid: 4 columns at 1280**, items 288px wide, **column gap 16px (12px on home), row gap 24px**; **2 columns at 390**, items 189px, gap 12px/12px, flush to the screen edge on the collection page (16px margin on the home and recommendation rows), with 8px inside padding for the text there. Collection toolbar above the grid: `Availability`, `Color` filters left, `176 items`, `Sort`, and a 4-up/6-up toggle right (60px row). The h1 starts 48px under the header, with 48px to the toolbar row, which is 60px high.
- **Product card:** picture **4/5** (288x360 at 1280, 189x236 at 390), no radius, no border; 8px gap; title (14px, left, up to two lines); 4px; price 12px/500. Card height 409. A **36px round "quick add" button** (2px black/15% ring, bag-plus icon) sits about 12px from the picture's bottom-right corner (it is also the theme's hover state; the demo ships a swipeable second image). No add button below the card, no badge in this view (the theme's badge is a small rounded label on the picture's top-left, see the Craft appendix).
- **Product page (1280):** a 3-column grid with 48px gap; the picture column (`media-gallery`, 803px wide, edge to edge from x=0) holds a 2-up mosaic of 6 pictures with a 2px white gutter; the info column (`product-details`, 413px, `padding-left: 24px`, sticky) holds: h1 (32px/700), price (14px/500), a 1px divider, the option label (`Size`, 14px), pills `56x46px`, radius 14px, 1px border, 14px text, the selected pill filled black with white text, a row `quantity box 126x52 (radius 14px, 1px #dfdfdf) + Add to cart (flex 1, 52px high, black, white 14px, radius 14px)`, the accelerated checkout button (52px, skipped), a 1px divider, a muted italic note. Then "You may also like" at 24px with a 4-up shelf using the same card, a newsletter row (h2 left, field right: 540x58, radius 4px, arrow), and the footer (222px, 12px links, social icons, a darker rule above the copyright line). At 390 it is one column: the gallery is a one-picture swipe at 390x488 (4/5) with dots, then h1 (32px/35.2px, 16px side padding), price, divider, pills (63x47, wrapping to 2 rows), then the same row of quantity box (126x52) and a full-width black Add, the express checkout, and `You may also like` in 2 columns.
- **Cart page:** `grid 792px 400px` at 1280. Left (792px): h1 `Cart` + a round count chip (muted fill), one row per line: **thumbnail 120x150 (4/5)**, title 16px, the variant muted 14px, the unit price muted, the quantity box (105x36, radius 4px) with a trash icon, the line total right (14px/500). Right (400px): panel `#f5f5f5`, padding `12.8px 40px 32px`, a collapsible `Discount` row between hairlines, `Estimated total` + amount (16px / 500), `Taxes and shipping calculated at checkout.` (12-14px), **`Check out` full width 320x52, black, radius 14px**, then express buttons (skipped). Below: "You may also like" 4-up. At 390: the panel drops under the lines, full width, 358x52 button, thumb 54x67.
- Footer: 222px, one row `© 2026 Horizon, Powered by Shopify` left and 5 social icons right, above it "Join the club" with a 1px light rule; the copyright line has a darker rule above it.

### Adopt

1. **Shelf card is the card:** plate `4/5` (`aspect-ratio: 4/5`), title `.875rem`/400 left aligned, price `.75rem`/500 under it, 8px (`--s2`) and 4px (`--s1`) gaps; no box. 4 across at 1280, 3 across for 6 items by our `gridCols` rule, 2 across at 390 with `--s3` (.75rem) gap, row gap `--s5` (1.5rem).
2. **One button shape.** Black (theme `primary`) fill, `on-p` text, `.875rem`, `3.25rem` (52px) high on the product page and cart, radius `.875rem`. Pills for options (56x46, radius `.875rem`, 1px hairline, selected = filled). Our default `.btn` is `2rem` high, `.625rem` radius; make the product-page `Add` and the cart `Check out` `.btn.lg` at `3.25rem` in this flavour.
3. **Quantity box + Add on one row** on the product page: `7.875rem` (126px) box, radius `.875rem`, 1px hairline `#dfdfdf` equivalent, then the Add button taking the rest. At 390 the same row.
4. **Product page = picture left (two thirds), sticky info right (one third, `max-width: 26rem`)**, divider under the price, options, then the row. At `< 40rem` stack picture then info. For one product picture: use one plate at `4/5` (not a 6-picture mosaic).
5. **Cart:** left list of lines (thumb plate `120x150`, title 1rem, muted variant/price, quantity box, line total right), right summary panel (`#f5f5f5` equivalent = `--field`), padding `.8rem 2.5rem 2rem`, total row, muted note, black full width `Check out`. Sticky on desktop (we already have `.fin > .sum` sticky).
6. **Header** 66px, wordmark left, links next to it, icons right with a 20px count bubble instead of our `Cart 0` text for the clean flavour. Inline SVG only (bag, search, account); no emoji.
7. **Section header row:** `h2` 24px/700 left and a plain `View all` text link `.875rem` at the right on the same baseline, about 24px above the grid; keep our `--s7` (3rem) between sections.
8. **Dividers:** 1px, black at about 12% opacity (`--line`), under the price, between the summary rows, above the footer line; the rule above the copyright line is darker.

### Do not take

Quick-add circle on the picture (a second control for the same action; the mock needs one visible `Add` and it is a ghost button below the card in the warm flavour; in the clean flavour the circle is acceptable but we skip it for touch parity); the filter and sort toolbar; the 6-picture mosaic; Shop Pay / Google Pay buttons; the discount row; the sticky mobile add bar; the 56px display font hero; men's-clothing photography; Inter at weight 700 for every heading is heavier than the factory's 600 (use 600).

---

## Also measured (supporting evidence, not picked)

**Shopify Craft** (`https://theme-craft-demo.myshopify.com`, ceramics demo), measured at 1280 on `/collections/all`, screenshot `survey/theme-craft.png`: shows the **boxed card** version of the same shelf and a dark announcement bar, useful when a mood wants a card.

- Announcement bar 39px, fill `#2c332f`, text `#efecec`, 16px / ls .6px.
- Ground `#efecec`, text `#252525`, accent `#3f5147`; headings in a light serif (Trirong 300, 44px / 56px collection h1, 19.8px card title), body Quattrocento Sans 16px.
- Card: 1px border `#252525` at 20%, **radius 6px**, picture 258x323 (**4/5**) with the top corners rounded to 5px, content padding 10px, 4 columns at 1100px, gap 20px, sale badge `#3f5147` fill, 12px text, radius 6px, padding `6px 13px`, bottom-left of the picture.
- Header 3-column grid (nav, centred logo, icons), 148px with the menu row below it; footer fill `#2c332f` (the same as the bar), 386px.

---

## Rejected candidates (one line each)

- **Shopify Dawn** demo: right bones, but it fades sections in on scroll (full-page capture shows blank bands) and the look is generic; Horizon replaces it.
- **Shopify Sense** demo: gradient hero card with a drop shadow and soft pastel; fails the no-gradient rule.
- **Shopify Refresh** demo: heavy navy with outlined cards; busy for a 6-product shop.
- **East Fork** (ceramics): beautiful pictures and the best product page content, but a loud handwritten button face, a rail of badges and lazy blank cells; too much for a mock.
- **SEY coffee** (`seycoffee.com`): ideal minimal flat grid of identical tiles, but every tile is a saturated gradient pack shot; no structure to reuse beyond "tile, caps name, origin line".
- **Partners Coffee**: playful and friendly (cyan ground, yellow pill buttons) but it is a marketing wall (sale banner, press logos, quiz); fails restraint.
- **Blue Bottle**: refined, but a cookie wall, a full-bleed carousel hero and wide-tracked caps nav; not a shelf at the first screen.
- **Aesop**: gorgeous, but a country modal over everything on first load, tracked caps and a dark photographic nav; luxury, not a small client shop.
- **Rhode**: all-caps heavy nav over a full-bleed video, cookie wall; structure is fine, taste is not what a bakery wants.
- **Ninety Degrees** (listed by a Shopify bakery directory): its page is a legal-aid site, not a shop.

---

## Translation

### Structure of each screen (both flavours)

| Screen | Spec fields | Structure |
| :--- | :--- | :--- |
| Shelf (`layoutList`) | headline = h1, tagline = one muted line under it, cta = optional link at the right of the header row (`View all`), `items[]` = products: `title` = name, `meta` = price (`priceTag` parses it), `text` = one muted line (omit on the card if empty, never invent), screen `eyebrow` = announcement bar text if set | optional announcement bar (2.5rem) / header (wordmark, nav = screen names, cart) / page head (h1, lede) / grid of `.product` / footer-less (the mock has none) |
| Product (`layoutDetail`) | headline = product name, tagline = description paragraph, cta = Add label (default `Add to cart`), items with a price in the title or meta (`price`, `cost`) = price; the remaining items = fact rows (weight, ingredients, size, delivery) in the hairline rows we already draw | picture + info, quantity row, Add, fact rows |
| Cart (the `composeScreen` fallback of this template, or a screen whose id says cart or basket) | headline = `Cart` (or the screen's), items = lines (`title` = product, `meta` = line price, `text` = variant or note), cta = `Checkout` | lines list with thumb plate, summary panel or drawer, total, one primary button |

The renderer today draws the product plate `5/4` and the product-page plate `1/1`; both references use portrait (`4/5`) or square (`1/1`) pictures. Change `5/4` to the flavour's ratio (below). The product-page layout we have (picture and info side by side, centred vertical alignment) matches Horizon; Volare's ruled box is the warm variant.

### Flavours by mood and theme

Pick by the spec's `mood` first, then the theme's own colours (never by the brand): two flavours, both use `--s*`, `--t-*` and the tokens already in `mockui_style.go`.

| Mood | Follow | Shelf card | Product page | Cart | Cart affordance, bar |
| :--- | :--- | :--- | :--- | :--- | :--- |
| warm, festive, playful, elegant | **Volare** | plate `1/1`, title centred 1.125rem (`.75rem` caps only in mono/display), price `.875rem`, white-fill ghost Add, gap `--s6`, no box | ruled box (1px lines), full width Add 4rem, radius 0 | drawer-like single column, hairline rows, `Checkout` 4rem ink block | `Cart 0` text, announcement bar in ink fill when the spec has an eyebrow |
| calm (food, plant) | **Volare** structure, **Horizon** type | plate `4/5`, title left `.875rem`, price below, ghost Add | plate left, info right, no outer box, Add 3.25rem radius `.625rem` | Horizon list + summary panel | `Cart 0` text, no bar |
| techy, bold, dark | **Horizon** | plate `4/5`, title left `.875rem`/400, price `.75rem`/500, Add ghost below (not the round quick-add) | picture left, info right, pills for options, quantity box + black Add row `3.25rem`, radius `.875rem` | Horizon summary panel (`--field`), black `Check out` | bag icon + 20px count bubble, no bar |
| serif / display fonts | any of the above | the title takes the display font at 1.125rem/400; price stays the body font | h1 at `--t-title` | same | same |

Font choice only changes the face, not the structure: Volare's caps titles are for `mono` and `display`; with `sans`, `serif`, `rounded` keep sentence case.

### Rules that apply in every flavour

- Shelf columns follow the item count (`gridCols`); 6 items are 3 across at 1280, 2 across at 820, 2 across at 390 (Horizon, 12px gap) not Volare's one-up.
- A card is a hairline-free object: plate, title, price, button; never a box, never a card in a card. The one box allowed is the warm product page's ruled grid and the cart summary panel (an object you act on).
- Price is plain text (`.875rem`/500 on the card, `1.5rem`/600 on the product page, already `.price.big`), never a pill, never a strike-through unless the spec carries both prices.
- One primary action per screen: Add on the product page, `Checkout` in the cart; on the shelf the Add buttons are ghost, the primary is the header's `Cart`.
- Announcement bar only when the screen has text for it; the mock never invents promo copy.
- Badges ("Sale", "New"): a small label on the picture's top-left, `.75rem`, `--r-sm`, theme accent fill; only when `meta` or `text` carries that word, otherwise none (neither Volare nor Horizon shows one in the normal state).
- Section dividers: 1px `--line` between header and page, under the price on the product page, between summary rows; the dashed plum divider stays for app headers only and is not used in the shop.
- Responsive: product pictures never exceed one full-width card at 390; the product page stacks (picture, then info) below 40rem; the Add row stays on one line (quantity box fixed, Add `flex: 1`); the cart summary moves under the lines; the header keeps wordmark and cart only and scrolls the nav sideways like our `.tb`.

### Spec fields that drive it

`template` = ecommerce selects the family; `mood` picks the flavour row; `font` picks the title face; the theme's 7 colours give ground, ink, accent, field (summary panel), line; `screens[i].layout` selects shelf, product or cart; `headline`, `tagline`, `cta`, `eyebrow` (bar and the small line above the product name), `items[].title/text/meta` as in the table; there is no field for stock, variants, images or reviews, so none of those are drawn.

---

## v2: measured again on the live pages (the "Do not take" lists above are superseded where this section says so)

Ground truth is the live sites at 1280x800 and 390x844, first viewport first (shots in `~/.cache/mock-refs/shop/`): Volare shelf, product and cart drawer; Horizon shelf, product and cart; and the Shopify Dawn, Craft, Sense and Refresh product pages (`/products/art-deco-cyclamen`, `/products/ceramic-carafe-set`, `/products/algae-peel-off-mask-antioxidant`, `/products/body-duo`).

Why the round-one Horizon product page failed: it drew one grey plate with a circle and two bars (a loading skeleton) with an inset gap, where Horizon's first screen is a flush two-up mosaic of photographs touching the header and the left edge (`1.68fr` of the width, 2px gutters), then a sticky 389px column: 32px/700 two-line title, 14px price, a divider, `Size` over `56x46` radius-14 pills (selected black), a `126x52` quantity box beside a black `52px` Add with a bag-plus icon, a second full-width purchase button, a muted note. Below: `You may also like` (4-up), a newsletter row, a footer. The facts table that round one put in that column is not on Horizon's first screen at all.

Taken in v2 (was "do not take"): the round quick-add on the picture (Horizon's hover state, drawn always, it is the shelf's Add), the filter and sort toolbar, the six-picture mosaic (six drawn views), caps everywhere on the warm shelf and product box (Volare uppercases nav, titles, buttons and footer), Volare's cart drawer over the dimmed shelf (full screen on a phone), the facts strip under the box (derived from the spec's facts), the footer with a newsletter field.

Still not taken: photographs, star ratings and review counts (there is no field for them; inventing one is inventing data), Shop Pay and Google Pay buttons, hover-swap images, cookie and region banners, Volare's story band, nutrition table and reviews wall, the one-column phone shelf (two across stays).

Craft and Dawn give the calm flavour its anatomy: a centred wordmark over its links, a dark announcement bar when the shelf has text for it, boxed cards (radius 6, 4/5 picture with the top corners rounded, a Sale pill on the picture), `Filter:` and `Sort by:` as a bar, a large picture over four thumbnails, outlined radius-999 pills (selected filled), a `Quantity` label over a bordered stepper, `Add to cart` outlined over `Buy it now` filled, a dark footer.

---

## Mirrors (Web Mirror Studio, `/home/thearesia/Projects/web-mirror-studio/sites/`)

All five captured with `node src/cli.js capture <url> --out ./sites/<folder>` (each took 1 to 3 minutes); the tool was not changed. Serve one with `node src/cli.js serve ./sites/<folder> --port <port>`.

| Folder | Captured page | Check |
| :--- | :--- | :--- |
| `volarebread.com` | home `/` (347 assets) | captured, not served |
| `volarebread.com__shelf` | `/collections/sourdough-breads` (348 assets) | served on 4430: 15 cards, 30/30 images |
| `volarebread.com__product` | `/products/volare-grain-sourdough` (345 assets) | captured, not served |
| `theme-horizon-demo.myshopify.com` | home `/` (446 assets) | captured, not served |
| `theme-horizon-demo.myshopify.com__shelf` | `/collections/all` (461 assets) | served on 4431: 24 cards render; 24 of 119 images loaded in the first window (the rest are lazy images below the fold; whether the mirror holds them was not checked) |

The cart of either shop is a drawer or a client-rendered page that the mirror does not reproduce (Shopify cart calls are not replayed); use the screenshots `volare-cart-drawer-1280.png`, `volare-cart-390-vp.png`, `horizon-cart-{1280,390}.png` for that screen. The mirror folders suffixed `__shelf` and `__product` are extra to the host-named ones so the home capture stays as the tool names it.
