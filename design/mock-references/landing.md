# Landing: real references and what the mock takes from them

Status: only the smooth flavour (easehealth) is still drawn (`internal/ui/mockui_landing.go`). Neon, minimal and cute are pages of
cloudflare.com, vercel.com and tines.com now (`siteForLanding`, `site-templates.md`); the sections on them below are the measurements
of the drawn pages they replaced. `landingFlavourOf` still picks the flavour from the mood.

Study only. Nothing here is copied: no text, logo, photo or illustration; only structure, scale, rhythm and colour roles. The four sites were picked by the owner and mirrored with Web Mirror Studio (`/home/thearesia/Projects/web-mirror-studio/sites/<host>/`); no new capture, no candidate hunt (rejected candidates: none, the set is the owner's).

Measured in headless Chromium from `getComputedStyle`, home page only, at viewport 1280 and 390. Hex values are sRGB (Tines uses display-p3; converted through a canvas). Screenshots are in `/tmp/refs/landing/` at device scale 1.25 (a 1280 page is 1600px wide): `<site>-1280.png`, `<site>-390.png` (full page, `fullPage:true`), `<site>-hero-1280.png`, `<site>-hero-390.png`, and `<site>-y-<section>.png` (viewport shots at scroll positions). Reading the full-page images of ease, cloudflare and tines: they blank out where sections are pinned or revealed on scroll, so use the `-y-` shots for those bands.

Mirror caveat for vercel: `home.html` is the marketing home but its JS redirects to `/login` (the capture started at a team dashboard). It was studied with JavaScript off (server-rendered HTML): numbers are exact, the hero image and app-window pictures are missing (broken `img`), the bottom of the page is just the footer. The dark theme was previewed by adding the site's own `dark-theme` class to `<html>`, with token values read from its CSS (`--ds-*`).

Sizes below are px at 1280, then 390 after `→`. 1rem = 16px except ease (see below).

---

## Round two: the live sites (neon, minimal, cute)

Round one was measured from broken mirrors and followed the section outline; the owner scored neon, minimal and cute at "didn't capture the main design". Round two measures the LIVE sites (headless Chromium, 1280x800 and 390x844, first viewport first), and the first viewport is the design: what you see in the first screen decides the flavour, the sections under it come second. Shots: `~/.cache/mock-refs/landing/` (`cf-*`, `vc-*`/`vcd-*` light and dark, `tn-*`). Where this section disagrees with sections 2 to 4 below, this section wins; smooth (section 1) is unchanged.

Decoration is allowed again where the reference uses it (gradients, glows, dotted texture, big clamp() display type, uppercase mono labels, pills, a soft shadow), as long as the page stays one self-contained document drawn with CSS and inline SVG.

### Neon: cloudflare.com first viewport
- White page, 72px plain nav (brand left in wide-tracked caps, links centre, outlined pills right), dashed hairline under it. Then ONE plate: `rgb(255,94,31)`, 1264x720 inset 8px, radius 16 (12 at 390), bottom edge on the viewport's bottom. Inside, a dotted texture (about 5px pitch, pale dots, strongest in the lower middle), a lighter glow in the middle, a pale-yellow dome on the bottom edge (about 400x100px core, soft halo), an inset white highlight along the top edge.
- Content is centred in the plate (left aligned at 390): h1 56/55 w500 -0.025em white, max 1080; lede 19.2 white, 457 wide, 40px under; white pill 202x50 with ink text 40px under that. At 390: h1 40, lede 20.8, the pill is a 12px-radius full-width bar.
- White on `#ff5e1f` is 3.06:1 (the site itself fails AA for the lede). The mock keeps the plate colour and the white 56px headline (large text) and grows the lede to 1.5rem (large) when white is under 4.5:1; every smaller text on the plate uses `--on-p` (ink on orange, 6.9:1).
- Under the plate: a hairline field with the brand at the centre and the items around it joined by dashed primary lines (the "Region: Earth" diagram band), then the 3-cell strip with corner handles; the pricing row is 4 hairline cells; the closing is the plate again with a strip of values on its foot.

### Minimal: vercel.com in its dark appearance
- Live page honours `prefers-color-scheme: dark` (it does not need the mirror's class): body `#000`, ink `#ededed`, muted `#a1a1a1`, hairline `#ffffff24` (ring `#2e2e2e`).
- Hero is 100svh minus the 64px nav: announcement pill centred under the nav; then three columns: h1 64/64 w400 -0.06em with two 40px pills under it (filled ink `#ededed` on black text, ring pill) at the left, a black triangle with a soft white rim glow and a faint wide haze in the centre (about 190px wide, the glow is brightest along its upper edges), three 16px lines (w450, ink) at the right starting x=900; a row of six greyscale wordmarks 44px high on the foot, evenly spread. At 390: art, h1 48/56 centred, one mono tagline, two full-width stacked pills, wordmarks scrolling.
- Below: stories (h2 56 over an 8-column dark app window, 3-column aside with a lead and a features list, alternating), then ring cards.

### Cute: tines.com first viewport
- Cream `#fcf9f5` page; EVERYTHING is one purple `#714bd0`: nav 14px w600, h1 64/67 w400 -0.03em centred (960 wide, two lines; the brief's "96px" was a guess, measured is 64), serif (Reckless) 24px line, nine wordmarks 20px edge to edge, two 36px pills in Roobert Mono 13px w700 uppercase (filled, outlined).
- Above the h1 an outlined two-segment pill (mono caps label, sans label with an arrow); a small propeller-bulb mascot overlaps the left of the h1.
- Below the pills: a video bar (mono tag `YOUR WORKSPACE`, play, segmented scrubber, `0:01 / 2:23`) over a lavender window 1200 wide: a 192px sidebar (Home/Chat toggle, Recents, Favorites, Monitoring, Spaces list), a lavender canvas of big circles with a white prompt card at the top ("What do you want to do?", textarea, Plan chip, mic, send) and a row of orange, mint, purple, peach and green domes behind the table (workflows with swatch, name, live status, space chip, connector icons, avatar). Flower clusters (purple, pink, orange, teal blooms with dark outlines) grow behind the video bar at the right and under the window at the left.
- Under the fold: serif h2 left with a lantern line-art right, three hue-outlined cards (purple, orange, green; line art 96px, serif title 38, hairline, mono bold label, body), a lavender panel, pastel quote tiles, giant lavender "Start today" with a tagline and two pills.

### What the mock draws from the spec for these three
- Product windows are HTML, built from the screen's own items: sidebar = item titles (the first is active), a Home/Chat toggle from the screen names, a prompt card whose heading is the action and whose text is the tagline, rows = items (title, meta or text, a chip from the meta's first word, an avatar from the title's initial), or a board of cards. They are `aria-hidden` pictures with no headings, buttons or links.
- Customer logos become plain text wordmarks of the item titles in six type treatments; there are no quotes, logos or testimonials in the spec so none are drawn.
- Palette roles: neon = primary is the plate and the diagram hub, page colour is the pill; minimal = neutral black or white with the primary only on the announcement dot and window marks; cute = the primary is the one ink on a page that is the theme background with 0.6% of the primary mixed in.

---

## 1. easehealth.com (clean, smooth)

- URL `https://easehealth.com/`; mirror `sites/easehealth.com/` (served 4410, stopped). Fits: a calm light page made only of tinted tiles of one hue, serif display, one dark button colour. This is the closest of the four to a small client site (a studio, a clinic, a bakery) and it needs no photography to look finished.
- Screenshots: `ease-1280.png`, `ease-390.png`, `ease-hero-1280.png`, `ease-hero-390.png`, `ease-y-{support,why,callout,scroll1,case,foot}.png`.

### Measured

- **Fluid root**: `html` font-size is a fixed 14.08px at every width (0.88 of 16), so the site's rem is 14.08px (values below are px unless marked rem). Page gutter 35.2px (2.5rem); container 1194px at 1280 (at 390 the layout width is 375 with a 14.08 gutter, content 346); grid gap 21.12px (1.5rem). Text sections use a 1041px container (112px side margins).
- **Type**: display **Faire Octave** (serif) weight 300 everywhere, tracking -0.03em; text **Suisse Intl** (grotesk) 400.
  - h1 67.2/70.56 → 35.2/36.96, ls -2.0px (-0.03em)
  - h2 56.32/67.58 → 29.04/34.85, ls -0.03em
  - statement h3 (serif) 40.48/54.65 → 22/29.7 (cards) and 73.92/77.6 for the closing tile (40.48/42.5 at 390)
  - card title (sans) 28.16/36.6 w400, ls normal
  - body 14.08/21.12 w400; hero lead 17.6/26.4; button 14.08 w400; big CTA tile label 22.88/34.3 → 15.84/23.8
  - eyebrow tag 17.6/17.6 w400, padding 10.56 all round, radius 7.04
  - chips 14.08, padding 8.8 × 14.08, radius 999
- **Colour**: page `#fffefc`; ink `#0f3e17` (deep green, also the button fill and the nav button); tile ramp `#e1f4df`, `#cfe7d3`, `#b1dbb8` (three greens, light to strong); accent plate `#b6ced5` (blue-grey); white `#ffffff` only for the app cards and chips. Muted text does not exist: everything is ink. Contrast ink on strongest tile 7.95, on page 12.1.
- **Shape**: radius 14.08 (1rem) on every tile, button and plate; 7.04 on the eyebrow tag; 999 on chips. No shadows anywhere. No borders except 1px ink on the buttons. Separation is gap (21.12) between flat tinted tiles, never a line.
- **Nav**: fixed, 84.5px, padding 0 35.2: logo left, five 14.08 links centered (padding 7.04 × 10.56), pill-ish button right (152×44, radius 14.08, ink fill, white text, padding 14.08 × 21.12). → 390: logo + button (116×38, 12.32 text) + burger.
- **Hero** (902 tall): `hero-grid` 469 + 704 (= 2fr 3fr), gap 21.12, top padding 84.5 (nav). Left column = [mint text tile 469×542, pad 42.24 (3rem), h1 then 70.4 gap then lead] over [ink CTA tile 469×122, pad 42.24, label 22.88 left, arrow 42×38 right, radius 14.08]. Right = one blue plate 704×686, pad 42.24, holding the app picture. Logo strip below: 96.75 tall, label 14.08 centered, a row of greyscale logos (28px high at 390, gap 49).
  - 390: the grid is one column, gap 14.08: mint tile (pad 35.2 × 28.2, h1 35.2) → ink CTA tile (346×72, label 15.84, arrow shown) → blue plate collapses to a 56px stub (art hidden) → logo label + a horizontally scrolling logo row.
- **Cards ("why")**: 3 columns 333 each, gap 21.12, each 333×401, pad 42.24, inner gap 28.16; ramp light → strong across the three; icon 70×59 (line drawing, ink), title 28.16/36.6, then body 14.08 with ~28 gap. → 390: one column, gap 14.08, cards pad 35.2 × 28.16, 304 tall.
- **Eyebrow tag + h2** group: tag (101×38) → margin → h2 56.32; section top padding 98.56 (7rem) large, 140.8 (10rem) xxhuge, 70.4 (5rem) medium.
- **Bento ("case studies")**: 3 columns of ~380, same gap: a tall sage quote tile (serif quote, attribution at the foot), a photo tile, a column of two pale stat tiles (title 40.48 sans, text 17.6) and an ink CTA tile below. Same radius and gap.
- **Closing / footer** is one composite grid 704 + 469, gap 21.12: left pale-mint CTA tile (h 73.92, pad 42.24) + below it the footer bottom row; right column = blue art tile 469×234 over a sage link tile (3 link columns, 14.08, headings underlined) with the logo. → 390: CTA tile (h 40.48) → ink button tile → blue stub → sage link tile; the footer is the same tiles stacked.
- **Rhythm**: sections are separated by 5–10rem (70–140px) of bare page, never a rule.

### Anatomy top to bottom
nav · [mint headline tile | blue app plate] with ink CTA tile under the headline · logo strip · tall tinted word-list tile + statement (pinned scroll) · eyebrow tag + h2 + 3 tinted benefit cards · line-art statement band · horizontal strip of 3 tinted feature panels, each: title, text, chips, dark button, white app card · eyebrow + h2 + bento (quote, photo, 2 stats, CTA) · compliance · about · investor logo strip · closing composite (CTA tile + art tile + link tile) · bottom bar.

### Adopt (renderer terms)
- Flavour root: `--r:.875rem` (≈14px) on every tile and button; no `box-shadow`, no hairlines between sections; page background = theme background; ink = theme text.
- Tiles are flat tints of the theme: `tint1 = mix(bg, primary, .15)`, `tint2 = mix(bg, primary, .25)`, `tint3 = mix(bg, primary, .45)` and `plate = mix(bg, secondary, .35)` [INFERENCE for the ratios: the site's hue is unknown; they reproduce the lightness steps of `#e1f4df/#cfe7d3/#b1dbb8` for a mid green]. Text on a tile = `--text`; verify 4.5:1 and step the tile back toward bg if not.
- Hero = 2 columns `2fr 3fr`, gap `--s5`(1.5rem): left a tint3 tile (padding `--s7` 3rem) with eyebrow tag, `h1.display`, lede; the CTA as its own ink tile directly under it (full tile width, label 1.4rem, arrow right) instead of a small `.btn`; right column the plate with the app picture. At 390 stack: text tile, CTA tile, then plate at `aspect-ratio 4/3` (ease hides it, the mock keeps it small).
- Benefit cards: `gridCols` columns, each a tint (light → strong left to right, cycle), padding `--s7`, icon slot replaced by the index numeral in `--t-xl` (or a 2rem geometric mark), title 1.75rem/1.3 w400, text `--t-md` w400; no border.
- Headings: tracking -0.03em on h1/h2, line-height 1.05 (h1) / 1.2 (h2); weight 400 (the site uses 300; system serif and sans have no true 300).
- Eyebrow = a small filled tag (`plate` colour, padding `--s3`, radius `--r-sm`, `--t-sm`/`--t-md`), not plain muted text.
- Section spacing: 5rem to 8rem of empty page between bands; tile gap 1.5rem (1rem at 390).

### Do not take
Scroll-pinned horizontal scroller and rotating word list (JS), concentric line-art arcs, the Lottie icons, photography, the photo avatar and the connecting dashed lines are decoration the mock does not draw (see hero-art list in section 6). The 300 weight, the mixed sans/serif titles, logo walls. Headings never go ALL-CAPS here either.

---

## 2. www.cloudflare.com (enterprise orange neon)

- URL `https://www.cloudflare.com/`; mirror `sites/www.cloudflare.com/` (served 4411, stopped). Fits: one saturated colour used as a full-bleed rounded plate, everything else white and hairline; a strong "product company" feel for bold or techy briefs with a punchy primary.
- Screenshots: `cf-1280.png`, `cf-390.png`, `cf-hero-1280.png`, `cf-hero-390.png`, `cf-pricing-row.png`, `cf-y-{s2,s3,s4,pricing,s6,cta,foot}.png`.

### Measured
- **Type**: STK Bureau Sans (grotesk) only, weights 400/500, tracking -0.025em on display and body (h1 -1.4px at 56, body 19.2 → -0.48px), -0.0025em on 16px.
  - h1 56/55.4 w500 → 40/39.6 (w600 on the hero), ls -1.4 → -1
  - h2 56/56 (sections) or 48/48 (first sections) w500 → 32/32, ls -1.4/-1.2/-0.8
  - h3 feature title 18/21.6 w500 ls -0.45; story title 48/48; quote 32/32
  - plan price h4 32/32 w500 ls -0.8; its caption 14/16.1 `#707070`
  - lede 19.2/23 w400 (white on plate, 70% ink elsewhere) → 20.8/25; body 16/19.2; nav 16 w500
- **Colour**: page `#ffffff` (a few bands `#fdfdfc`); ink `#262626`; muted = ink at 70% alpha (≈`#6f6f6f`) and `#707070`; accent `#ff5e1f` (plate, primary pill, icons, outlines); accent tints are accent at 5/10/30/50% alpha (pale orange boxes, dashed boxes); hairline `#f0f0f0` (149 uses, every divider and card edge); alert text `#b52831`. Contrast: white on `#ff5e1f` is only 3.06 (fine for 56px, not for body), ink on it 4.95.
- **Shape**: plate radius 16 (12 at 390, 4px inset); pills radius 999 (buttons 38px high, padding 6×12 nav, 12×24 hero CTA 202×50); small controls 6 and 4; 1px `#f0f0f0` borders; no real shadows (only an inset white highlight on the plate). Dotted/dashed orange outlines with corner squares are the "neon" signature: a 1px dashed accent border with 8px corner handles around call-outs and the highlighted plan.
- **Layout**: content container 1200 (`px-section` 32px gutter) inside a 1280 page; vertical gap between sections 80px (`gap-section`). Nav 72px fixed and transparent over white: logo left, right side `Under attack?` (accent-red text), Login and Contact sales as 38px outlined pills, search circle. → 390: 54px bar: logo, Login pill, search, burger.
- **Hero**: white page, then ONE accent plate 1264×720, inset 8px from the viewport, 80px below the top (72 nav + 8), radius 16, content centered: h1 (max 1080, white) · lede (457 wide, white) · 202×50 white pill CTA with ink text; content block gap 40, plate padding 64×32. Behind it: a dithered dot texture and a pale-yellow glow at the bottom edge (an image + video). → 390: plate 382×~600, radius 12, content LEFT-aligned (h1 40, lede 20.8), CTA a full-width white button, the glow stays at the foot.
- **Feature strip** ("Region: Earth"): centered h2 48 + 19.2 sub (gap 16) → big diagram (500px high) → a 3-cell strip, each cell 399 wide, padding 32, separated by 1px `#f0f0f0` lines on all sides with small square corner handles: line icon 28×28 (ink), h3 18, text 16 at 70% ink. → 390: cells stack, text left.
- **Pricing row**: 4 columns 299.5 (hairline dividers), cell padding 32, gap 24: plan name (18–20), price `h4` 32/32 + caption 14, one-line features. → 390: one column, divider between cells.
- **Two-up tiles** ("Why choose"): one white tile with hairline + one full accent tile (white h3 48, a chip with check icon on a darker accent) side by side 8/8 columns.
- **Closing**: same accent plate (about 1264 wide, height read off the shot, roughly 650): h1 56 + 19.2 lede + two pills (white filled `Start building for free`, accent-tinted `View docs`), and a strip at the foot of the plate (about 66px, read off the shot) with 4 short value statements (icon + 19.2) scrolling sideways. Footer: wordmark, then 4-column link groups, 16px links, group labels 14px muted.

### Anatomy top to bottom
nav · accent hero plate (h1, lede, white pill) · centered h2 + sub + diagram + 3-cell hairline strip · "trusted by" h2 + logo wall + quote · "Why choose" h2 + two half tiles (white / accent) · "Pay only…" h2 + tab pill + (explainer + diagram) + 4-column hairline pricing row (Free $0 · Pro $20 · Business $200 · Custom) · "Tailored" tabs + bento · closing accent plate with value strip · link footer.

### Adopt
- Primary is a full-bleed plate: `--primary` fill, radius `--r` × 1.5 (1rem), inset `--s2`(.5rem) from the page edge at every width, min-height 40rem at 1280 (36rem at 390), content centered at 1280 and left at 390.
- Hero stack inside the plate: `h1.display` (3.5rem/1, w500, -0.025em) · lede 1.2rem · pill CTA (`border-radius:999px`, height 3rem, padding 0 1.5rem, fill = page background, text = `--text`), gap `--s6` between the three; `--on-p` (readableOn primary) for the heading, and below 24px size never white-on-accent unless 4.5:1.
- Cells: hairline grid (`1px --line`) of N columns by `gridCols`, padding `--s6`, line icon 1.75rem in `--primary`, title 1.125rem w500, text 1rem muted; the neon accent is a dashed `1px` outline in `--primary` (alpha .5) on ONE highlighted element only (the first plan or the callout), with the `5%` accent tint as its fill.
- Pricing row: columns = number of plans (≤4), hairline dividers, name · big price (2rem w500, tabular) · caption (`.per`, .875rem muted) · button. Never highlight a tier unless the spec says (see notes in `mock-templates.md`: spec cannot say it).
- Section heading pair: centered h2 3rem/1 (3.5rem for key bands), -0.025em, then one 1.2rem muted line; 5rem between sections.
- Closing band = the hero plate again with the CTA pair and, on its foot, a one-line strip of item titles.

### Do not take
(Round two now draws the dotted texture, the glow and the sun; still not: gradient text on "when your code runs", Lottie icons, the globe, the tab segmented control (no JS), marquee scrolling, logo wall, the orange alert link, the `Under attack?` link.)

---

## 3. vercel.com (enterprise minimal, light and dark)

- URL `https://vercel.com/` (mirror file `home.html`); mirror `sites/vercel.com/` (served 4412, stopped). Fits: a no-colour grid of black, white and one grey; all identity is type and whitespace. Dark tokens exist (preview taken); it is the flavour for "techy" and "dark".
- Screenshots: `vercel-1280.png`, `vercel-390.png` (light, JS off), `vercel-1280-dark.png`, `vercel-390-dark.png`, `vercel-hero-{1280,390}.png`, `vercel-hero-1280-dark.png`, `vercel-y-{s2,ship,built}.png`.

### Measured
- **Type**: Geist Sans, weights 400 / 450 (variable) / 500, very tight tracking, always -0.06em on display, -0.04/-0.05em on subheads, normal on UI text.
  - h1 64/64 w400 ls -3.84 (-0.06em) → 48/56 ls -2.88
  - h2 56/56 w450 ls -3.36 → 32/40 ls -1.6
  - story lead (24/32 w450, -0.04em, muted `#4d4d4d`; the customer's name in ink, the rest muted) at both sizes
  - card title 24/26.4 w450 ls -1.2; card text 14/20 w400 `#4d4d4d`
  - nav and footer 14/20 (links 400 `#4d4d4d`, group labels 500 `#171717`); buttons 16/24 w500 (nav buttons 14 w500)
  - Mono (Geist Mono 16/24 `#4d4d4d`) for the three hero taglines on mobile.
- **Colour (light)**: page `#fafafa`; surface `#ffffff`; ink `#171717`; muted `#4d4d4d` (8.1:1 on page); hairline `#ebebeb`, drawn as `box-shadow: 0 0 0 1px #ebebeb` (a ring, not a border); link blue `#0072f5` (skip-link only); primary button `#171717` with white text. The dark app windows (`#000`) are the only strong colour on the page.
- **Colour (dark, from CSS tokens + a preview)**: page `#000000` (body) / `#0a0a0a` (`--ds-background-100`, hsl 0 0% 4%), ink `#ededed` (measured), muted `#a1a1a1` (hsl 63%), hairline/gray-300–400 `#292929`–`#2e2e2e`, surface raised `#1a1a1a`–`#1f1f1f`. Buttons invert: primary = ink fill (`#ededed`) with black text, secondary = black with the ring. [INFERENCE: the dark button ring colour is the token, not measured.]
- **Shape**: buttons are pills (height 40, padding 0 12 + 6 inside the label, 16/24 w500; nav buttons 32 high radius 6); cards radius 8 (computed 6 on the grid cell, 8 on the visual) with the 1px ring; no real shadows; inset 24px/14% shadow only inside app pictures.
- **Layout**: page max-width 1280, gutter 24px, `12` columns, gap 20; the vertical rhythm is huge and fixed: section margin 160 → 208 (`mt-40 @md:mt-52`), 256 between stories (80 at 390), heading-to-content 44, h2 to lead 20. Nav 64px sticky, transparent: triangle mark left, `Products ▾ Resources ▾ Enterprise Pricing` (14, `#4d4d4d`), right: ghost pills `Get a Demo`, `Log In`, filled `Sign Up`, `Ask AI`, `Dashboard`. → 390: 64px bar with mark and burger only.
- **Hero** (min-height `100svh − 64` = 836 at 900): `section` with a 728 row: header (444 wide: h1, then 32 gap, then two pills 123×40 and 130×40, gap 12) pinned left and vertically centred, a centered 840×560 frame (hairline ring, the art), and 3 short taglines on the right (16/32 spacing, ink). Logo row at the foot: 6 across, 44px high, greyscale. → 390: single centered column: art (≈240 high) → h1 48/56 centered → one mono tagline → two full-width pills (stacked, gap 12) → logo row.
- **Story rows** (3 of them): 12-col grid, `h2` spanning 8 columns (alternating start 1 / 5), the picture 8 columns × 407 high (a black app window on the light page, bottom fading out), and a 3-column aside (260–292 high): lead 24/32, then the label `Features` (14 muted) and 4 feature lines (14/20 ink, gap 8). Alternate the picture side each row. → 390: h2, picture, aside stacked.
- **Card grid** ("Recently shipped"): `h2` then a 12-col grid gap 20: one tall card 605×580 (spans 2 rows) and two stacked 605×280; each card: ring, picture area, title 24 and text 14 at the bottom-left (padding ~24). → 390: one column.
- **Closing**: centered h2 56 (max 638) + two pills (`Deploy now` filled ink, a secondary pill with a muted action). Footer: 6 columns, labels 14/500, links 14/20 `#4d4d4d`, `New` as a tiny grey chip; padding 40×24.

### Anatomy top to bottom
nav · hero (headline + two pills left, framed art centre, 3 taglines right) · logo row · 3 story rows (h2 + app window + lead/features aside, alternating) · "Recently shipped" h2 + 3-card ring grid · centered closing h2 + pills · 6-column footer.

### Adopt
- No tints, no tile colours: `--bg` page, `--surface` for rings/windows, hairline as a 1px ring (`box-shadow:0 0 0 1px var(--line)`), `--primary` only for the single link colour and the one small mark; all emphasis comes from size and the muted step.
- Display type: tracking -0.06em on h1/h2 (`--t-display` 4rem / 3rem at 390 with line-height 1.0–1.17), weight 400 (450 is fine where the font supports it); never bold headings.
- Buttons are pills: primary = inverted (`background:var(--text);color:var(--bg)`), secondary = surface with ring; height 2.5rem, padding 0 .75rem + label padding 0 .375rem. At 390 buttons are full width and stack.
- Hero: heading + two actions left (max 28rem), a framed square-ish art block centered, three short lines of `items[].title` on the right (muted→ink on hover only); collapses to a centered column at 390.
- Story row: `h2` (3.5rem) at 8/12, picture 8/12 with 1:1.4 aspect, aside 3/12 with a 1.5rem lead and a `Features` list; alternate; one row per item up to three. Spec items past three go into the card grid.
- Card grid: ring cards, title 1.5rem w450 -0.05em, text .875rem muted, picture area on top (a plate), content bottom-left; one tall card + two short when n=3.
- Spacing: 6–10rem between bands; 2.75rem heading to content; gutter 1.5rem.

### Do not take
(Round two now draws the glow around the triangle, the mono tagline on a phone, the announcement pill and the wordmark row of item titles; still not: the `Features` pixel font, customer logos, the nav full of pills, real UI screenshots.)

---

## 4. www.tines.com (beautiful, cute)

- URL `https://www.tines.com/`; mirror `sites/www.tines.com/` (served 4413, stopped). Fits: warm cream page, a single hue per card (border, title and text in the same colour), big pastel panels, serif ledes; the one that carries personality for a bakery, a wedding or a kids' product.
- Screenshots: `tines-1280.png`, `tines-390.png`, `tines-hero-1280.png`, `tines-hero-390.png`, `tines-y-{a,cards,env,quotes,teams,start,foot}.png`.

### Measured
- **Type**: Roobert (geometric sans) for display and UI, Reckless (serif) for ledes, section statements and quotes, Roobert Mono for small labels, buttons and card item titles. Tracking -0.03em on display.
  - h1 64/67.2 w400 ls -1.92 → 42/44.1 ls -1.26
  - byline: Reckless 24/31.2 w400 (max 801) → Roobert 18/23.4 w500
  - statement h2: Reckless 48/52.8–55.2 w400 ls -0.02/-0.03em → 32/35.2–36.8
  - panel h2: Roobert 56/58.8 w400 → 36/39.6 w500
  - card title (3 big cards) Roobert 38/39.9 w400 ls -0.76 → 32/33.6; team card title Roobert 32/33.6 → same
  - point title (panel) Reckless 24/26.4 **w700** → Roobert 16/22.4 w700
  - card item title Roobert Mono 16/22.4 w600; item body Roobert 16/23.2 w500; team card body 16/22.4 w500
  - quote: Reckless 32/38.4 (small card) and 42/50.4 (wide card) → 24/28.8; person 16/22.4 w600 / w500
  - lead 20/29 w500 (Roobert) / 20/28 (Reckless); eyebrow and buttons: Roobert Mono 13/13 w700 UPPERCASE ls 0.65
- **Colour** (sRGB): page `#fcf9f5` (cream); primary and body ink `#714bd0` (purple; 5.5:1 on cream); panel lavender `#ebe8fc` with border `#dbd7ff`; peach `#ffe0cb`; mint `#e1f0eb`; hue set for cards: purple `#714bd0`, orange `#c64b0d` (4.5:1 on cream, 3.2:1 on peach), green `#007f4a`, teal `#007c7b`, blue `#3565cc`, amber `#aa6716`; deep green `#11352e` (small text). The whole palette ramps (`--purple50…900`, `--orange…`, `--green…`, `--pink…`) in the CSS. Every card is monochrome: border, title and text share ONE hue; the panel behind is the 12% tint of it.
- **Shape**: cards radius 14 (12 at 390), with 6 on the three inner corners of the team cards (a 'ticket' notch: one corner 14, the rest 6); big panel radius 48 (24 at 390); pills 9990; quote mark tile 48×48 radius 8 on cream; 1px borders in the card hue (or hue at 12% alpha on neutrals); no shadows except a soft 6/32px one on the product window.
- **Layout**: gutter 40px (18 at 390), container 1200; nav 68 (62) sticky: logo left, `Product ▾ Solutions ▾ Customers Discover ▾ Pricing` 16 w600 purple, right `Log in`, `Sign up free`, filled pill `Book a demo` (130×34, padding 10×20), round search. Section gaps 90–140px; hero top padding 44.
- **Hero**: announcement chip `WATCH THE SERIES | Let them build it →` (293×30, split pill: mono label then sans label) → h1 centered 2 lines (960 wide) → byline → logo marquee (≈24–32 high marks, gap 35) → two 140×35 pills (filled purple `BOOK A DEMO`, outlined `SIGN UP FREE`, gap 8) → the product window 1200×600 (lavender bed, orange/green/purple circles behind it, an app window: sidebar + composer + list). → 390: chip, h1 42 (4 lines), byline 18, pills side by side, window 354×520.
- **Three outlined cards** (Build / Deploy / Operationalize): grid 3×384, gap 24, each 384×480, padding 24, a 1px hue border, radius 14; inside: an illustration (96px) at the top, title 38, then a list of two items separated by 1px hue hairlines (item: mono title 16 over 16 body, padding 12). → 390: one column, gap 16, cards 354×460.
- **Panel**: lavender panel 1200×646 (radius 48, padding 45): left column h2 56 + 20 lead; right a 2×2 grid of points (229 wide, gap 45/32.5) with Reckless 700 titles over 16 body; decorative flower field at the bottom. → 390: stacked, padding 45×18×35, radius 24.
- **Quotes**: grid 392 + 784 (gap 24), each ~447 high, mint (teal text) and peach (orange text); quote mark tile top-left, quote in serif, a hue hairline, then name/role left and a logo right.
- **Team grid**: statement h2 (Reckless 48, centered) + 20 sub + outlined pill, then 3×2 cards 394×246 gap 8 (padding 24): 32px icon, title 32, text 16, `LEARN MORE →` mono link at the foot; each card its own hue (green, purple, teal, orange, blue, amber). → 390: 2 columns (173 wide, padding 16), gap 8.
- **Closing**: giant patterned wordmark text `Start today` (≈260px high, 6-per-line display, lavender fill), tagline 24/30 w500 centered, two pills. Footer: 5 columns, mono UPPERCASE 14 labels, 18px links, hairline groups, a pill `ASK AI ABOUT TINES`.

### Anatomy top to bottom
nav · announcement chip · h1 · serif byline · logo marquee · 2 pills · product window on a lavender bed · mono eyebrow + serif h2 + lede with an illustration · 3 hue-outlined cards + outlined pill · lavender panel (h2 + 2×2 points) · two pastel quote tiles (mint, peach) · illustration + serif h2 + sub + pill + 3×2 hue cards · giant "Start today" + tagline + pills · 5-column footer.

### Adopt
- Page = cream: use `--bg`; panels = `mix(bg, primary, .12)`, secondary panel = `mix(bg, accent, .22)`, third = `mix(bg, secondary, .14)`.
- Hue cards: cycle hues `[primary, secondary, accent, mix(primary,secondary,.5), …]`; each card: `1px solid hue`, `color: hue` for border, title AND text, radius `--r`, padding `--s5`, no fill (background = page). Darken the hue toward `--text` (`mix(hue, text, .25)`) until 4.5:1 against the card ground.
- Notch: radius `--r` on one corner (alternating) and `--r-sm` on the other three: the "cute" move; keep it to the card grid.
- Type pair: display and body in the spec font; a serif lede + quote only when `font` is `serif` (or `elegant`); otherwise one family. Weights 400 display / 500 body.
- Hero: eyebrow chip (outlined pill, 1.5rem high) → centered h1 (4rem, -0.03em, max 18ch) → tagline in the lede style → CTA pair (filled + outlined pill, 2.25rem high, padding 0 1.25rem) → a plate: lavender bed with 4–5 overlapping solid circles (primary, secondary, accent at the page's tints) and an app window drawn from theme colours sitting over its lower half.
- Quote band: two panels 1 : 2, small serif quote + hairline + attribution; only if the spec supplies quotes in `items[].text`; otherwise skip (never invent).
- Rhythm: 5.5–8.5rem between bands, gutter `clamp(1.125rem, 3vw, 2.5rem)`, grid gap 1.5rem (0.5rem on the team grid, 0.25–0.5rem for a 6-up).

### Do not take
(Round two now draws the uppercase mono pills and labels, the video bar, a mascot, flower clusters, a drawn outline picture per card and the wordmark row; still not: the pink chat bubble, the cursor, the pattern-filled wordmark, the gradient-ring outline on the secondary pill, copied illustrations.)

---

## 5. What the four share (use as the landing baseline)

- A hero is **headline + one lede + one pill/tile CTA + one picture**, in under 1000px at 1280, with the picture an app window or a plate and never a stock photo.
- Display type is -0.03em to -0.06em tight, 56–74px at 1280 and 35–48 at 390 (a ratio of 0.5–0.75), weight 300–500; text 14–16px (ease 14.08, cf 16, vercel 14/16, tines 16), lede 17.6–24.
- One radius per site (ease 14, cf 16/999, vercel 8/999, tines 14/6/999); only buttons are pills in three of four; no shadows on surfaces.
- Section spacing is generous and constant: 70–140px (ease, tines), 80px (cf), 160–256px (vercel); gutter 24–40 (18–35 at 390); content width 1194–1232.
- Mobile = single column, tiles stack with gap 14–16, CTAs go full width, the picture stays but shrinks (ease hides it to a 56px stub, tines keeps 354×520, cf keeps nothing but the plate, vercel keeps a 240px art block), nav = logo + burger (+ one pill).
- Item grids by count: 3 → 3 across (ease why-cards, cf feature strip, tines 3 cards), 4 → 4 across (cf pricing), 6 → 3×2 (tines teams; 2 across at 390), 2 → 2 across.

---

## 6. Translation

### 6.1 Four landing flavours (one per site)

| Flavour | From | Page ground | Surface | Emphasis | Radius | Buttons |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `smooth` | easehealth.com | `--bg` | flat tints of primary/secondary (no border) | tint steps + serif display | 14px everywhere | ink tile or ink pill, 14px radius |
| `neon` | cloudflare.com | `--bg` (white-ish) | hairline (`--line`) cells | one full-bleed primary plate, dashed primary outline once | plate 16px, pills 999 | white pill on the plate, primary pill in the nav |
| `minimal` | vercel.com | `--bg`, dark allowed | `--surface` ring cards | tight type only; primary = link colour | 8px, pills 999 | inverted pill (ink fill) + ring pill |
| `cute` | tines.com | cream `--bg` | pastel panels + hue-outlined cards | per-card hue, serif lede | 14px with a 6px notch, panel 48px | filled + outlined pills |

### 6.2 Which flavour a spec gets

Inputs: `spec.mood`, brightness of `theme.background` (the renderer already has `readableOn(bg) == "#ffffff"` for dark), saturation `sat` of `theme.primary` (HSL S, 0–1). Evaluate in order; first match wins:

1. `bg` is dark:
   a. mood in {techy, bold, festive, playful} and `sat ≥ .70` → `neon` (primary plate on a dark page; hairline `--line`)
   b. otherwise → `minimal` (dark tokens)
2. `bg` is light:
   a. mood in {techy, dark} → `minimal` (light tokens)
   b. mood = bold: `sat ≥ .60` → `neon`, else `minimal`
   c. mood in {playful, festive} → `cute`
   d. mood = warm: `sat ≥ .45` → `cute`, else `smooth`
   e. mood in {calm, elegant} → `smooth`
3. Fallback (unknown mood, anything unmatched) → `smooth`; if the background is dark it falls to `minimal`.

So: calm/warm (muted) → clean smooth; bold/techy with a neon or dark theme → orange neon; dark/techy minimal → minimal dark; playful/festive/warm light → cute. Font only picks the family inside the flavour (`serif` → serif display in `smooth`, serif lede and quotes in `cute`; `mono` → mono for prices and indices only; `rounded` fits `cute`; `display` fits `neon`); it never changes the flavour. The Project colours design is the one this decides for; in the Dark and Light factory designs the rule is not applied (those keep the factory palette and the existing `windowPlate` hero).

### 6.3 Spec fields to sections (landing screen 0)

`eyebrow` (≤ a few words), `headline`, `tagline`, `cta`, `items[]` = `{title, text, meta}`, `screens[].name` for nav and the next link. Plans mode: `pricedCount(items) ≥ 2` (meta parses as a price, as `priceOf` does); else points mode. Spec has no logo, image, quote, testimonial or plan highlight: do not invent them.

| Slot | smooth | neon | minimal | cute |
| :--- | :--- | :--- | :--- | :--- |
| Nav (screen names + cta) | fixed 3.5rem bar: brand left, screen names centered (`--t-sm`), `cta` as 14px-radius ink pill right | brand left, names, outlined pill; no plate colour in the bar | 3.5rem: brand left, names muted, right ghost pill (`Next screen`) + inverted pill (`cta`) | brand left, names `--t-md` w600 in primary, right filled pill (`cta`) |
| Hero | 2 cols 2fr/3fr: tint3 tile (`eyebrow` tag, `headline`, `tagline`) + ink CTA tile (`cta`) under it; right plate with app window | primary plate (inset .5rem): `headline` h1 centered, `tagline` lede, `cta` white pill; no art inside | left: `headline` + `cta` pill + next link; centre: framed art; right: first three `items[].title` as plain lines | chip (`eyebrow`) → centered `headline` → `tagline` → CTA pair (`cta` filled + next link outlined) → bed plate with circles + app window |
| Logo strip substitute | one row of `items[].title`, plain text, `--t-md` w400 muted, gap 3rem, label above = `eyebrow` only if it exists, else none | single static row, titles `--t-lg` w500 `--muted`, hairline top and bottom, gap 2.5rem | 6-across (or n) row of titles `--t-lg` w450 -0.03em in muted ink, no separators | row of titles in primary, `--t-lg` w600, gap 2rem; at 390 wraps to two lines |
| Feature grid (points mode) | `gridCols(n)` tinted cards (tint1→tint3), numeral `NN` as icon, title 1.75rem w400, text 1rem | hairline cell strip (`gridCols`), line mark 1.75rem in primary, title 1.125rem w500, text muted | alternating rows, or ring cards when n ≥ 4: title 1.5rem w450 -0.05em, text .875rem muted | hue-outlined cards (`1px hue`, all text in hue), notch corner, title 2rem w400, text 1rem w500, 2-up at 390 |
| Pricing row (plans mode, `meta` = price) | tinted columns (tint1, tint2, tint3), name, price 2.25rem w400 serif, `.per` small, ghost `cta` | hairline columns, name, price 2rem w500 tabular, caption, ghost pill; no highlighted tier | ring columns, price 2rem w450 -0.05em, caption muted, ring pill | hue-outlined cards: name, price 2rem w400, caption, outlined pill |
| Closing CTA | pale tint tile with `headline` repeated at 4rem + `cta` ink tile | the hero plate again: `headline`, `cta` pill, and on its foot a static strip of item titles | centered `headline` (3.5rem) + inverted pill | giant `headline` in tint (no pattern) + `tagline` + CTA pair |
| Footer | tile row: brand tile + screen names as links (tint3) | wordmark + names in one column row (hairline top) | one row: brand left, names, `© brand` | 5-up becomes one row of screen names + `© brand` |

The closing CTA and the repeated `cta` break the existing "no primary action repeated in the header and again below the list" rule in `mock-templates.md`; every one of the four real pages does it at the bottom. Recommendation: render it only on screen 0 and only when `len(items) ≥ 3`, replace the header pill with a plain link to the next screen then, and keep one primary button per viewport. Decision for Main.

### 6.4 Hero art the mock must replace (draw geometric plates, never copy the picture)

| Site | What the hero art is | Replace with (theme colours only) | Skip (decoration) |
| :--- | :--- | :--- | :--- |
| ease | Blue plate with three white app cards (CRM / EHR / RCM), photo avatar, form chip, mini invoice with a line chart, dashed connectors, white label pills | `plate` (secondary tint) with three surface cards (title bar, two text bars, one primary chip, one 3-bar chart on the third) captioned by the first three `items[].title` in pills, linked by dashed `--text` lines at .4 | avatar photo, line chart curves, shadows, scroll-pinned panels |
| cloudflare | Orange plate with dither dots, glow at the base, background video; below, a globe diagram with orange circle icons and dashed-corner callouts | flat `--primary` plate (no texture, no glow); for the diagram: three outlined circles joined by one primary line plus two boxes with dashed primary outline carrying item titles | dots, glow, video, globe, marquee animation, the Lottie icons |
| vercel | Framed 840×560 art with a black triangle (logo), three taglines; story pictures are black app windows (a chat UI) with a bottom fade | one ringed frame (`--line`) with a single solid primary geometric (circle, triangle or square, by `items` count) centred; story picture = `windowPlate()` inverted (window fill `--text`, bars `--bg` at .16, primary chip) on the light page | triangle logo, bottom fade, customer logos, real UI screenshots |
| tines | Full-width product window (sidebar, chat composer, workflow list) over a lavender bed with orange/green/purple circles and a video scrubber with `0:01/2:23`; a pink chat bubble; illustrated icons | lavender bed (`mix(bg, primary, .15)`), 4–5 overlapping solid circles in primary/secondary/accent (two sizes), an app window in `--surface` with a sidebar of 3 bars, a composer line and 2 list rows (the existing window plate, wider) over the lower half | cursor, scrubber, video time, chat bubble, stamp/lantern/robot illustrations, flower fields, patterned wordmark |

### 6.5 Numbers to start from (rem, 16px base) per flavour

| | smooth | neon | minimal | cute |
| :--- | :--- | :--- | :--- | :--- |
| h1 at 1280 / 390 | 4.2rem / 2.2rem, lh 1.05, -0.03em, w400 | 3.5rem / 2.5rem, lh 1, -0.025em, w500 | 4rem / 3rem, lh 1 / 1.17, -0.06em, w400 | 4rem / 2.6rem, lh 1.05, -0.03em, w400 |
| h2 | 3.5rem / 1.8rem | 3rem (3.5 key) / 2rem | 3.5rem / 2rem w450 | 3rem serif or 3.5rem / 2rem |
| card title | 1.75rem w400 | 1.125rem w500 | 1.5rem w450 | 2rem w400 |
| text / lede | 1rem (.88 of 16 on the site) / 1.1rem | 1rem / 1.2rem | .875rem / 1.5rem | 1rem w500 / 1.25rem |
| tile / card padding | 3rem (2.2rem at 390) | 2rem | 1.5rem | 1.5rem (1rem in a 6-up on mobile) |
| grid gap | 1.5rem (1rem) | 0 (hairlines) | 1.25rem | 1.5rem (.5rem for the 6-up) |
| section spacing | 5–8rem | 5rem | 10–16rem (cap 8rem in the mock) | 5.5–8.5rem |
| container | 74rem | 75rem | 80rem | 75rem |
| hero min-height | 55rem | 45rem plate | 52rem | content height |

(The mock's `--wide` is 76rem and `.mn` bottom padding is `--s8`: all four fit inside it; the vercel spacing is capped because the mock has fewer sections.)

### 6.6 Responsive rules read off the four, in the renderer's terms
`@container (max-width:40rem)`: hero columns → 1, hero art kept after the text, CTA full width, `gridCols` mid at 60rem and small at 36rem as today; points ≥ 4 → 2 across at 390 for `cute` (6-up), 1 across for the other three; hairline strip (`neon`) becomes stacked cells; nav keeps brand + one pill; plate radius 16 → 12.

## 7. Not checked
- Dark appearance of vercel beyond body colours and tokens (the mirror JS is off); dark button ring colour is inferred.
- Real behaviour of ease, cloudflare and tines scroll-driven sections (pinned scroller, reveals); only static states at scroll positions.
- Hover, focus, motion, and the vercel hero picture (missing in the mirror). Fonts were whatever the mirror served; no check that the licensed families actually loaded in every case (they render distinct from the fallback in the shots).
- Ease and cloudflare mobile hero at widths between 390 and 1280 (only 1280 and 390 were measured).
