# Art styles for the mock UI

The first round of mock templates leaned minimalist and corporate (`design/mock-templates.md`, `design/mock-references/*.md`).
This note is the research that lets the renderer offer a range: a catalogue of 32 web art styles, each written as a recipe
in the renderer's own terms (the spec's mood, font and seven-colour theme, system font stacks, CSS and inline SVG only),
how a style is chosen, and what to build first. Ten of the styles are proven: a standalone page for each was drawn
with hand-written CSS and SVG only and checked at 1280 and 390 pixels (paths in "Proofs").

Everything here is study of public pages. We take structure, proportion, palette and technique; we never copy text, logos
or imagery. Nothing from the studied sites is in the repository.

## 1. What contralabs.com/frontierdesign is, and what it taught us

### What it is

It is not a gallery of clones. It is **the Frontier Design Benchmark**, run by Contra Labs with BenchFlow: a benchmark
that measures how good AI models are at real website briefs by comparing them with professional human designers.

- **Tasks.** 33 briefs: 27 taken from real design jobs on Contra's marketplace and rewritten for fictional clients, and 6 from
  startup partners with their own brand assets. 12 are published (Bad Move, Bandstand, Basin, Broomwagon, Carafe, Compadre,
  Good Creature, NovaraAI, Off You Go, Ruckus, Threatlane, Vellum). Deliverables are working sites checked at 390, 768 and
  1440 px.
- **The human work.** A designer recruited from Contra first draws a moodboard of three directions, gets feedback, builds the
  site with their own tools, then iterates once more. These "golden designs" are the reference. The models receive the
  brief, never the human design, so nothing is cloned. Each job page shows the human site first, with 21 to 22 model outputs
  beside it.
- **Judging.** Three measures: expert pairwise preference (blind votes, Bradley-Terry Elo; the methodology page says 50 designers
  and 5,454 votes over eight rounds), a **Design Critique Rubric** of 35 aspects, and an **AI Slop Detector** (0 to 100, how
  close a page is to AI-made pages; human golden designs read 0.9, models 1.2 to 66). The rubric correlates with Elo at
  r = 0.88 on the methodology page (0.94 in the launch post). Designers still chose the golden designs in 74% of votes
  (427 of 577) although the rubric scored them lower, because the rubric counts mistakes (a button label too dark to read,
  a wordmark cut off) and not taste.
- **Sections of the site.** Home, Gallery (12 jobs), Leaderboard (Elo, Design critique, Slop detector tabs), Vote
  (blind A/B pairs, login with Contra), Methodology, Rubric, Dataset, Blog. The site itself was designed by Heed Collective:
  warm grey ground, a thin visible grid with monospace data overlays, a black pill menu, a serif wordmark.

### What we could and could not reach

| Reached (public, no login) | Not reached |
| :--- | :--- |
| All eight pages and the 12 job pages (text, scores, partial prompts, metadata). | Voting: the Vote page shows blind A/B pairs and a Sign in link to Contra's login; we never signed in or voted. |
| The 12 human golden sites, live (`frontierdesign.contralabs.com/frontierdesign/o/<id>/index.html`), screenshotted at 1280 and 390 in slices; computed fonts, colours, radii and shadows read from them. | The dataset ("by request", research@contralabs.com): briefs' input files, model rollouts, pairwise rationales, the full slop list. |
| The published figures: rubric wheel, "AI slop patterns", "model family quirks". | Slop habits 5 to 8 on the "Eight habits" figure (blurred by the site). The full 35 rubric aspect texts (only their names show). |
| Thumbnails of the model outputs on one job page (Bad Move); for every job we looked at the human work, the style source we need. | A licence for the gallery content. The site states none; `contralabs.com/robots.txt` allows all and `frontierdesign.contralabs.com/robots.txt` holds only a content-signals comment with no rule set. Contra's marketplace terms (contra.com/policies/terms, updated 9 April 2026) govern the marketplace, not this benchmark. |

We treated the gallery as view-only study. We used it for measured design facts (font roles, hex values, radii, shadows,
proportions), which are not assets. Rule for the team: do not re-host, copy or imitate a specific brand's mark, copy or
imagery; the proofs and recipes use invented content.

### The twelve human golden designs, measured

Computed styles at 1280 px. Their webfonts cannot ship (no network assets), so the last column says what our stacks do instead.

| Site (brief) | Look | Palette (measured) | Type (measured) | Shape and depth | Our stack instead |
| :--- | :--- | :--- | :--- | :--- | :--- |
| Bad Move (party card game, crowdfunding) | Naive cartoon: hand-inked trees, clouds, black sheep; contour map texture | cream `#f3e6d1`, plum `#312747`, lime `#d6e652`, pink, orange `#ff6b3c` | Whyte Inktrap 700 headline 68px, tracking -0.01em; K Stabil 500 body | pills 999px; hard shadow `0 5px 0 plum`; avatars 50% | `display` or `rounded` stack at 800, plum ink |
| Bandstand (music festival) | Festival poster: huge uppercase grotesk, tilted cards on cobalt, ticker strip | near-black `#111`, cream `#fff9f2`, cobalt `#0828f5`, pastel pink | BDO 900 uppercase 94px, line 0.87, tracking -0.018em; Space Grotesk body | radius 6 to 9px; soft shadow only under cards | `display` stack 900 uppercase |
| Basin (aquaculture leases) | Photo plate with glass pill nav and glass cards | forest `#26382d`, white, `rgba(249,250,248,.76)` glass | Instrument Sans 400/500; headline 102px | pills 999; cards 25px; layered 3-step shadow | a gradient plate, never a photo; `sans` |
| Broomwagon (bike workshop menus) | Cobalt blueprint: white line drawings, dot-matrix numerals, serif accent | cobalt `#0f39c1`, cream `#f5f1e8`, ink `#121317`, orange | Archivo 850 headline, Newsreader 500 serif accent, Perfograma dots | cards 16px, pills 999 | `sans` 800 plus `serif`; dots drawn as SVG circles |
| Carafe (restaurant design studio) | Quiet luxury editorial: airy asymmetric grid, hairlines, no boxes | `#eee6d9`, white, ink `#1a1a1a`, muted `#6e665d` | Display serif 400 at 59px, tracking -0.015em; small sans labels | radius 0, no shadow | `serif` 400 |
| Compadre (partner portal) | Isometric outline illustration on warm cream, deep green UI | `#f5efe7`, deep green `#16463f`, white panel | Instrument Sans 500 40px; Poppins | inputs 12px, panel 20px | `sans`; the illustration is inline SVG |
| Good Creature (vet practice) | Soft cream, line-art mascots, navy panels | `#f5f5f5`, cream `#f8f1de`, navy `#23425a`, orange | Neue Montreal 400/500 with a serif accent | pills, 8 to 12px, no shadow | `sans` 400, headline weight light |
| NovaraAI (AI companion) | Calm serif on forest; lime highlighter; soft product cards | forest `#182a26`, off-white, lime highlight, peach glow | Cactus Classical Serif 400 54px, tracking -3px; Inter | pills; 12 to 40px | `serif` 400 on dark green |
| Off You Go (car covers) | Friendly chunky: rounded display, yellow and navy, tall radii | `#edf1f6`, yellow `#f5c443`, navy `#1d2650`, tan | Paytone One 69px; Rubik | 20 to 28px; `0 4px 12px` and `0 12px 32px` navy shadows | `rounded` or `display` 800 |
| Ruckus (guided expeditions) | Photo-led dark editorial with a brick-red action pill | `#121211`, white, brick red | Schibsted Grotesk 400 to 570 | radius 5px; floating pill nav | photos not possible; layout lesson only |
| Threatlane (security SaaS) | Dark organic: olive blobs, grain, lime action | `#0f120e`, panel `#20241e`, olive `#4e583c`, cream `#f2edde` | Geist 400 to 600 | 16px, 999 | `sans` on dark; blobs are `border-radius` shapes |
| Vellum (lighting studio) | Photo-led restraint: tiny nav, big light headline, hairline buttons | black, `#f6f6f6`, charcoal `#1a1a1a`, navy `#0e1421` | Geist 400, headline 67px, tracking -0.035em | radius 4 and 12; 1px `rgba(255,255,255,.3)` outlines | `sans` 400 |

Three of the twelve are photography-led (Basin, Ruckus, Vellum) and one leans on photos (Carafe), so they gave us layout and
proportion, not styles. The other eight became the styles `naive-cartoon`, `festival-poster`, `blueprint`,
`editorial`, `isometric`, `soft-illustration`, `friendly-chunky` and `dark-organic`. Screenshots:
`~/.cache/mock-refs/styles/overview-<job>-d.png` (contact grid), `slice-<job>-d-NN-Y.png` and `slice-<job>-m-NN-Y.png`
(viewport slices at 1280 and 390), `<job>-human-d-view.png`.

### The slop list, taken as our anti-pattern checklist

The benchmark publishes what designers call out as AI-looking. Each item below is a pattern the style library must not
produce by default; a style may use one only when it is native to that style, and then once, not on every section.

| Published pattern (and how often) | Our rule |
| :--- | :--- |
| A tiny letter-spaced capital label above every heading (93% of AI pages on at least half of their sections, 11% of human pages) | No eyebrow label above sections by default. Native to: `terminal`, `blueprint`, `art-deco`, `swiss` captions, as data (a drawing number, a prompt), never a restatement of the heading. |
| One italic or serif word in the headline | Never. Italics only in captions and pull quotes (`editorial`). |
| A blurred glow behind the hero | Only in `aurora-glass` and `dark-neon`, and there it must have an object to refract (see the aurora recipe). |
| An arrow on every button and link (Claude: horizontal, GPT: diagonal) | At most one arrow per screen, and the primary action carries none. |
| Numbered sections `01 02 03` (0 of the human pages in the detector's training set, 17% of AI pages) | Only for rows that are data (a project index, a parts list, a menu), never for section titles. |
| Everything in a bordered or filled card (88 to 92% of some models' pages) | Rows are hairlines; cards only for things a person acts on; one container type per screen. |
| Tilted cards, phones and stickers (a Kimi quirk) | Rotation only on stickers, tags and one emphasised tier, in styles where it is native (`neo-brutal`, `collage`, `festival-poster`, `memphis`). |
| Centred section headings everywhere (DeepSeek: 1 in 322 elsewhere) | Left-aligned by default; centred only in `art-deco` and `big-type`. |
| Slogans of two or three parallel phrases ("Less paperwork. More possibility.") | Copy rule, enforced by the Context creator's words, not by CSS. |
| Spec-sheet decoration on ordinary sections (figure numbers, status labels) | Only in `blueprint` and `terminal`. |
| Execution mistakes the rubric catches: a button label too dark for its background, a wordmark cut by the section above, anything not rendering whole | Covered by the test plan (section 6). |

The 35 rubric aspects group into structure (hierarchy and emphasis; composition and layout, with grid, alignment, spacing,
density, scale, section order, grouping), visual craft (typography, colour, consistency and polish, imagery and icons, brand
fit) and content and use (usability, copy, accessibility: contrast, readable size, touch targets). Our test plan covers the ones a
renderer can measure.

## 2. The catalogue

Thirty-two styles in six families. `Proof` means a standalone page exists in `~/.cache/mock-out/styles/`. Reference sites were
opened and screenshotted in this pass (`~/.cache/mock-refs/styles/ref/`, file names in the appendix); the cookie-wall sites
(hay.com, muuto.com) are listed because their ground, type and spacing are visible behind the banner.

| id | Family | Trait in one line | Live references |
| :--- | :--- | :--- | :--- |
| `swiss` | type and grid | Exposed 12-column grid, huge tight lowercase grotesk, one signal red, zero radius. Proof. | grillitype.com; fable-25.netlify.app/buro/ |
| `editorial` | type and grid | Warm paper, big light serif with staggered lines, hairline catalogue, drop cap, pull quote. Proof. | kinfolk.com; fable-25.netlify.app/kiln/; Carafe golden |
| `big-type` | type and grid | One sentence at billboard scale, no pictures, one accent word colour. | fable-25.netlify.app/unsaid/; minick.studio/styles/big-type |
| `festival-poster` | type and grid | Uppercase heavy grotesk on near-black, two saturated colours, diagonal ticker, tilted tickets. | fable-25.netlify.app/frequency/; Bandstand golden |
| `neo-brutal` | graphic and loud | 3px black outlines, hard offset shadows, flat clashing fills, sticker star. Proof. | gumroad.com; neobrutalism.dev |
| `memphis` | graphic and loud | Cream ground, terrazzo and squiggle patterns, ringed shapes, four loud hues. Proof. | memphis-milano.com; palettedesk.com/en/styles/memphis |
| `bauhaus` | graphic and loud | Circle, triangle, square, primary triad on cream, strict modules, no ornament. | bauhaus-dessau.de/en/; digitalheroesco.com/styles/bauhaus-revival/ |
| `constructivism` | graphic and loud | Diagonal beam, red and black, uppercase condensed, slanted bands. | minick.studio/styles/constructivism; palettedesk.com/en/styles/constructivism |
| `naive-cartoon` | graphic and loud | Thick-inked cartoon scenery, plum ink on cream, lime and pink, hard 4px shadows. | Bad Move golden |
| `friendly-chunky` | graphic and loud | Rounded display type, yellow and navy, tall radii, soft shadows, pill chips. | Off You Go golden |
| `riso` | tactile print | Two or three spot inks overprinting with multiply, halftone dots, paper grain, misregistration. Proof. | fable-25.netlify.app/bindery/; minick.studio/styles/riso-print |
| `collage` | tactile print | Torn paper strips, tape, polaroids at angles, ransom-note label. | minick.studio/styles/collage |
| `paper-cut` | tactile print | Layered cut paper in warm hues, torn edges from SVG noise, soft offset shadows. | fable-25.netlify.app/papermoon/ |
| `hand-drawn` | tactile print | Wobbly underlines, marker highlights, dashed borders, a handwriting accent. | excalidraw.com; minick.studio/styles/hand-drawn |
| `botanical` | tactile print | Cream paper, forest and terracotta, wobbly SVG plants, blob shapes, serif. | fable-25.netlify.app/mycelium/; aesop.com |
| `aurora-glass` | dimensional | Night sky ribbons, saturated spheres, frosted dark glass panels. Proof. | linear.app; raycast.com; palettedesk.com/en/styles/glassmorphism |
| `clay` | dimensional | Inflated soft-3D shapes, double inner shadows, pastel violet, rounded display. | duolingo.com; headspace.com; palettedesk.com/en/styles/lightweight-3d |
| `neumorphism` | dimensional | One base colour, paired light and dark shadows, pressed controls. Needs care. | minick.studio/styles/neumorphism |
| `bento` | dimensional | Rounded modular tiles of unequal size, each one fact. | bentogrids.com; minick.studio/styles/bento |
| `gradient-mesh` | dimensional | Light ground, soft multi-colour mesh behind a clean headline, thin rules. | stripe.com; framer.com |
| `isometric` | dimensional | 30-degree outlined blocks in two greens on cream; fits tool and B2B. | Compadre golden; chrislemke.github.io/website_designs/examples/Isometric_Design.html |
| `terminal` | digital nostalgia | Phosphor green on black, mono everywhere, prompt lines, scanlines. Proof. | terminal.shop; fable-25.netlify.app/shell/; ghostty.org |
| `y2k-chrome` | digital nostalgia | Navy dither, liquid-chrome headline, aqua jelly buttons, aluminium panels. Proof. | fable-25.netlify.app/y2k/; poolsuite.net |
| `vaporwave` | digital nostalgia | Pink, teal and violet dusk, checker floor, bust-and-palm cliches on a grid. | fable-25.netlify.app/newsincerity/; remember.style/vaporwave |
| `pixel` | digital nostalgia | Chunky nearest-neighbour pixels, a bitmap-style display face, tight game palette. | nostalgic-css.github.io/NES.css/; fable-25.netlify.app/sprite/ |
| `blueprint` | digital nostalgia | Cobalt drawing sheet, white linework, dimension lines, title block, one orange note. Proof. | Broomwagon golden; chrislemke.github.io/website_designs/examples/Blueprint_Technical.html |
| `dark-neon` | digital nostalgia | Near-black, cyan and magenta glow, clipped corners, HUD readouts. | synthwave.fm; minick.studio/styles/retrofuturism |
| `art-deco` | quiet and luxe | Warm black and gold foil, sunburst, stepped corners, double borders, symmetry. Proof. | fable-25.netlify.app/meridian/; palettedesk.com/en/styles/art-deco |
| `wabi-sabi` | quiet and luxe | Washi paper, ink greys, a vertical line of type, huge margins, one season colour. | fable-25.netlify.app/yamanaka/; kitamura1923.com |
| `scandi` | quiet and luxe | Light warm white, sage and oak neutrals, soft radii, calm product-first grids. | hay.com; muuto.com |
| `dark-organic` | quiet and luxe | Olive and charcoal, soft blob shapes, grain, one lime action. | Threatlane golden |
| `soft-illustration` | quiet and luxe | Cream and navy panels with warm line-art figures, light headline weight. | Good Creature golden; NovaraAI golden |

Cut and why: photo-led styles (Basin, Ruckus, Vellum goldens, cinematic hero video) need imagery we cannot ship;
WebGL, raymarching and particle sites in the Fable 25 set are outside the CSS-and-SVG rule; dark academia, cottagecore and
the dozens of "-core" aesthetics in the larger libraries are colour-and-photo moods without a distinct layout technique,
and mostly fold into `botanical`, `editorial` or `scandi`.

## 3. How to read a recipe

**Colour roles.** The spec's seven colours are `Background`, `Surface`, `Text`, `Muted`, `Primary`, `Secondary`, `Accent`
(`MockTheme`). In every recipe: Background is the page ground, Surface is plates and panels, Text is ink, Muted is secondary
text, **Primary is the one action** (button fill and link colour), Secondary is a second ink for shapes and the highlighted
tier, Accent is the sticker, badge or status colour. Where a recipe needs more, it names **extra tokens** (for example
`--rule`, `--gold`, `--spot2`) and says how to derive each from the seven with `color-mix(in oklab, ...)` so a person's own
theme still drives the page.

**Palette mode.** Each style declares one of three modes:

- `theme`: uses the spec theme as is (a style like `editorial`, `swiss`, `neo-brutal`, `memphis`, `riso`).
- `ground`: the style fixes the ground family (dark or light) because the look fails otherwise (`terminal`, `aurora-glass`,
  `art-deco`, `blueprint`, `y2k-chrome`, `vaporwave`, `pixel`, `dark-neon`). It keeps the theme's Primary as the action colour
  when that colour reaches 4.5:1 on the style's ground, otherwise it uses its own.
- `own`: the style ships a closed palette (`riso`, `bauhaus`, `memphis` use theirs as defaults) and takes only Primary and Text
  from the theme.

If the person named colours (the designer's `theme` lock is on), `theme` mode wins in every style and the ground styles shift
to the nearest of their light or dark variants (the recipe lists the fallback).

**Type.** The renderer has five stacks (`fontStacks`): `sans`, `serif`, `mono`, `rounded`, `display`. A recipe states the
display and body stack, the display size as a `clamp()`, weight, tracking, line height and case. Sizes are in `rem`; all display
type is `text-wrap: balance`. Fonts differ by operating system: the proofs were drawn here with Liberation Sans and Serif
(`display` falls through `Impact` to Liberation Sans), and every recipe holds with those plainer faces; do not rely on
a face being present.

**Space and shape.** Spacing uses the renderer's scale `--s1..--s8` unless the recipe says its own unit (`swiss` uses an 8px
unit). Radius, border width and shadow are given as numbers.

**Texture.** Each technique is exact CSS or SVG; grain is one `feTurbulence` data URI, patterns are gradients with hard stops.

**Hero per template.** One line per template the renderer draws: landing, shop, countdown, blog, portfolio, dashboard and
phone app (mobile-app). `game` follows `landing`.

**Accessibility note.** Contrast ratios were computed (WCAG relative luminance) for the pairs listed; anything under 4.5:1
is limited to display text of at least 24px (or 19px bold), or to a non-text shape.

## 4. Recipes for the ten proven styles

Proofs: `~/.cache/mock-out/styles/<name>.html` (`<name>` is the id, except `deco`, `aurora` and `y2k` for `art-deco`, `aurora-glass` and `y2k-chrome`; one landing hero, three plates, three tiers; the same invented bakery brief in
all ten so only the style changes), `<name>-1280x800.png`, `<name>-390x844.png`, full-page `<name>-1280-full.png` and
`<name>-390-full.png`, and `contact-sheet.png` (all ten) with `mobile-sheet.png`. Tokens below are the values used in the
proofs; ratios are computed.

### 4.1 `swiss`: Swiss / International

- **Traits.** Visible 12-column grid, flush-left lowercase display set tight and huge, hairline and 2px rules, no radius, no shadow,
  one signal colour used where it means something, numerals tabular. Precision is the whole point: every gap is a multiple of one unit.
- **Palette (`theme`).** Background `#f4f2ee` (warm paper, never `#fff`), Surface `#ffffff` (rarely used), Text `#111111`
  (16.9:1), Muted `#58554f` (6.6:1), Primary and Accent `#e4231f` (4.6:1 under white text; 4.1:1 on the ground, so large
  text, rules and squares only), Secondary = Text. Extra: `--rule: var(--text)`; the grid tint is `color-mix(in oklab, var(--primary) 9%, transparent)`.
- **Type.** `sans` only. Display 700, `clamp(3.25rem, 11.2vw, 9.75rem)`, tracking -0.055em, line 0.86, lowercase. Section title 18px/700/-0.02em.
  Body 16/1.5. Lede 20/1.35/-0.01em, max 28rem. Metadata 14px muted, key in 600. Numerals `tabular-nums`.
- **Grid and shape.** `--u: 8px`, gutter `3u`, 12 columns, max `76rem`. Every padding and margin is `calc(var(--u) * n)`. Radius 0.
  Section opens with a 2px rule and a title in columns 1 to 4 and a muted sentence in columns 5 to 12. Index rows: 1px rule, number
  in column 1, name 2 to 7 at `clamp(1.5rem,3.4vw,2.5rem)`, note 8 to 10, price 11 to 12 right-aligned.
- **Texture.** The exposed grid: `.hero::before { background: repeating-linear-gradient(90deg, tint 0 1px, transparent 1px calc((100% - 11*var(--gutter))/12 + var(--gutter))) }`.
  Highlighted tier: an 8px primary rule on top, not a fill. Hover on a row inverts it (text colour background, white text).
  Plates are flat Primary / Text / paper-dark rectangles with one white or ink geometric glyph (circle, arch, triangle) and one red dot.
- **Hero per template.**
  - landing: headline spanning 12 columns, lede in 1 to 5, a 3-row data list in 8 to 12 under a rule, a black rectangular button with a red square before the label.
  - shop: ruled product rows first (number, name, note, price), then 4-column flat plates; the cart is a table.
  - countdown: the numerals are the display (`clamp(4rem,16vw,14rem)`, -0.06em), four columns split by hairlines, date and place in a ruled row.
  - blog: ruled post list (date 1 to 2, title 3 to 9, tag 10 to 12); article body 6 columns at 18/1.55 with notes in the margin columns.
  - portfolio: project index rows with year and role; hover inverts the row; flat-colour 4:5 plates.
  - dashboard: hairline tables, tabular numbers, a 2-column rule-separated rail, red only for alerts.
  - phone app: 4-column grid, lowercase 40px title, hairline list rows, text-only tab bar.
- **Not.** Rounded corners, gradients, drop shadows, icons or emoji, centred text, a card per item, numbered section titles
  (index numbers belong to rows only), red on small text.
- **Accessibility.** Focus ring is a 3px primary outline with 3px offset. Keep body at 16px; the huge display is `text-wrap: balance`
  and clamps down to 3.25rem so no 320px overflow.
- **Proof / refs.** `swiss.html`; refs `ref/swiss-0.png` (grillitype), `ref/swiss-1.png` (experimentaljetset), `ref/fa-0.png` (Buro Otto, whose build note gives the 8pt-unit method).

### 4.2 `neo-brutal`: neo-brutalism

- **Traits.** 3px black outlines on every object, hard offset shadows with zero blur, flat clashing fills, oversized controls, pill
  navigation, a sticker star and a ticker band. Loud on purpose, but aligned on a real grid.
- **Palette (`theme` with extras).** Background `#fff4d6` plus a 32px grid of `rgba(0,0,0,.07)` lines, Surface `#ffffff`,
  Text `#000000`, Muted `#2b2b2b`, Primary `#ff8fc7` (pink; black text on it 10.0:1), Secondary `#7ad7f0`, Accent `#ffd23f`
  (black on it 14.5:1). Extra: `--lime #9df0a7` (black 15.5:1). Rule: **ink on a colour, never white on a pastel**; every fill takes Text colour for its label.
  The extras ship with the style (`--lime #9df0a7`); for a person's theme take Secondary and Accent from the theme and derive the third fill as `color-mix(in oklab, var(--secondary), var(--accent))`.
- **Type.** `display` stack, 900, `clamp(3rem,7.6vw,6.25rem)`, tracking -0.035em, line 0.95, sentence case. Body `sans` 500 16 to 20px.
  Buttons 900 18px. Prices `display` 900 tabular. Never all caps for sentences (caps only in the ticker and the tag).
- **Shape.** `--bd: 3px`, radius 12px, shadow `6px 6px 0 #000` (small items `4px 4px 0` or `3px 3px 0`). Pressed state: `translate(3px,3px)` with shadow `3px 3px 0`;
  active `translate(6px,6px)` with none. Nav and filters are pills (`999px`).
- **Texture and decoration.**
  - Highlight span: `display:inline-block; background:var(--primary); border:3px solid #000; border-radius:10px; transform:rotate(-2deg); box-shadow:5px 5px 0 #000`. One per page.
  - Sticker star: `clip-path: polygon(50% 0,61% 16%,79% 9%,81% 29%,100% 35%,88% 50%,100% 65%,81% 71%,79% 91%,61% 84%,50% 100%,39% 84%,21% 91%,19% 71%,0 65%,12% 50%,0 35%,19% 29%,21% 9%,39% 16%)` on a primary square with a counter-rotated label.
  - Ticker: black band, Accent display text, repeated words; no animation needed (if animated, `translateX(-50%)` loop under `prefers-reduced-motion: no-preference`).
  - Plates: a flat colour field with an outlined SVG glyph (`stroke:#000; stroke-width:4`).
- **Hero per template.**
  - landing: left headline with one highlighted word, lede, a lime button with hard shadow; right a flat sun circle with an outlined illustration, a sticker star and a ticker band under the fold.
  - shop: 3 bordered cards, a coloured top plate, name, one line, price and a pill "Add"; cart is a bordered box with a hard shadow.
  - countdown: four bordered number tiles, each a different fill, the numerals in `display` 900; the date as a highlighted span.
  - blog: bordered post cards with a coloured category pill, a 6px shadow; article header is a bordered box, body in a white bordered column.
  - portfolio: tiles with an outlined cover, hover shifts the shadow; the contact box is a sticker.
  - dashboard: bordered panels, 4px shadows, status pills in Accent / lime / pink with words, bold numerals; one primary.
  - phone app: bordered phone-width cards, a pill tab bar, a 56px button with the hard shadow.
- **Not.** Gradients, blur, soft shadows, 1px borders, more than four fills in a viewport, rotation on more than the sticker, the highlight span and the pop tier.
- **Accessibility.** Contrast is high by construction. Keep focus as a 4px black outline at 4px offset (the shadow can hide a 2px ring). Hover motion is 120ms and off for reduced motion.
- **Proof / refs.** `neo-brutal.html`; `ref/neobrutal-0.png` (Gumroad), `ref/neobrutal-1.png` (neobrutalism.dev), `ref/ma-1.png` (Minick demo).

### 4.3 `editorial`: quiet editorial serif (Kinfolk, Kiln, Carafe)

- **Traits.** Warm paper with faint grain, a big light serif headline whose lines step diagonally, a masthead rule, hairline grids
  instead of boxes, flat colour plates with a simple still life, a drop cap and one pull quote with a clay rule. Slow and expensive.
- **Palette (`theme`).** Background `#f3eee4`, Surface `#ebe4d5`, Text `#1c1a17` (15.0:1), Muted `#5f584b` (6.1:1),
  Primary `#a2502c` clay (4.9:1 on the ground, white text on it 5.4:1), Secondary = Text, Accent = Primary. Extra: `--line #cfc6b2`
  (`color-mix(in oklab, var(--text) 18%, var(--bg))`). The accent appears about five times per page.
- **Type.** Display and body both `serif`. Display 400, `clamp(3.5rem,9.4vw,8.5rem)`, tracking -0.035em, line 0.94, lines 2 and 3 indented by `clamp(1.5rem,9vw,8rem)` and `clamp(.5rem,3vw,3rem)`.
  Section title 400 `clamp(2rem,4.4vw,3.5rem)`. Body 17/1.6, measure about 60ch, two columns on desktop with `columns:2`. Labels and prices `sans` 14px, `tabular-nums`, sentence case.
  Drop cap `float:left; font-size:4.5rem; line-height:.82` in Primary. Italic only in figure captions and pull quotes, never in the headline.
- **Grid and shape.** Container `80rem`, gutter `clamp(1.25rem,4vw,3rem)`; hero 7fr / 4fr; catalogue 3 columns where each cell draws only a right and
  bottom hairline; price table `2fr 3fr 1fr`. Radius 0, no shadow. Buttons are square, Text fill with ground-coloured label.
- **Texture.** Grain: SVG `feTurbulence baseFrequency=.9 numOctaves=2` with `feColorMatrix` alpha .07 in warm brown, as a data-URI background on `body`.
  Plates are flat tones (`#d9c7a8`, `#c9b38e`, `#dad2c0`, `#b9a089`) with one object drawn in two to three browns: a loaf, a half-dome with seeds, three buns.
- **Hero per template.**
  - landing: staggered statement left, small paragraph and square button above a plate with a caption right, then the story with drop cap and pull quote.
  - shop: hairline catalogue grid, square plates, name in 28px serif, line and price in 15px sans; no add-to-cart button on the card, one on the product page.
  - countdown: names or title at display size on two staggered lines, `date · place` in one sans line, four quiet numerals in serif separated by hairlines.
  - blog: masthead, featured post as a large serif title over a plate, then a hairline list with date and read time; article body in a 34em column with a drop cap.
  - portfolio: asymmetric two-column plate layout with different heights, titles in serif under each, year in sans.
  - dashboard: not a fit; use only the serif titles and hairline tables if forced.
  - phone app: one large serif title, hairline rows, a text tab bar.
- **Not.** Italic word in the headline, letter-spaced caps eyebrows, boxed cards, drop shadows, more than one accent, stock-photo grids.
- **Accessibility.** Keep body at 17px or more; the grain stays under .08 alpha. Print-like justified text only above 60ch, otherwise ragged.
- **Proof / refs.** `editorial.html`; `ref/editorial-0.png` (Kinfolk), `ref/fc-0.png` (Kiln, whose build note gives the hairline grid), `overview-carafe-d.png`.

### 4.4 `riso`: risograph zine

- **Traits.** Two or three fluorescent or spot inks printed over each other so overlaps make new colours, halftone dot screens,
  paper grain, a one to five pixel misregistration, heavy condensed uppercase display, cream paper.
- **Palette (`own`, Primary from theme).** Paper `#f3ead8` (ground), Surface `#f8f1e2`, Ink `#231f20` (13.6:1), Muted `#4d4540` (8.3:1 on surface),
  Primary blue `#1458c4` (5.5:1 on paper; white on it 6.5:1), Secondary fluorescent pink `#ff4fa3` (fills only; as headline text use the darker
  `#d81b78`, 4.0:1, and only at 24px or larger), Accent yellow `#ffd21f` (ink on it 12.7:1). Rule: **no more than three inks in a viewport**.
  Derive Secondary as `color-mix(in oklab, var(--primary), #ff4fa3 70%)` when the theme is not blue.
- **Type.** `display` 900 uppercase, `clamp(3.25rem,9vw,7.5rem)`, tracking -0.025em, line 0.9, three lines in blue, pink, blue with the pink one offset `translate(5px,3px)` and `mix-blend-mode: multiply`.
  Body `sans` 17/1.55. Buttons `display` 900 uppercase 17px.
- **Shape.** Border 2px Ink, radius 0, shadow `5px 5px 0` in a spot colour (blue, pink or yellow, rotating by card). The featured tier is a blue plate with white text and a pink shadow.
- **Texture.**
  - Overprint: `mix-blend-mode: multiply` on the three circles and on the band; **never on body text** (it lowers contrast).
  - Halftone: `radial-gradient(circle at center, var(--pink) 0 34%, transparent 36%) 0 0/9px 9px`, faded with `mask-image: linear-gradient(90deg,#000,transparent)`.
  - Paper grain: fixed `body::after` with a `feTurbulence baseFrequency=.8 numOctaves=3` data URI, `mix-blend-mode:multiply; opacity:.55; pointer-events:none`.
  - Misregistration: a 3 to 5px translate on the second ink layer of the headline and on button shadows.
- **Hero per template.**
  - landing: three overprinting circles (pink, yellow, blue) with a dot screen and a round black stamp ("Baked at 6:30"); stacked three-colour headline left; a yellow band under the fold.
  - shop: grid of print cards, a halftone plate with a two-colour product glyph, price in a yellow tag.
  - countdown: numerals 900 at 9rem in blue with a pink offset copy; four cells on a yellow band, a stamp for the date.
  - blog: zine contents list with a coloured number block per row; article header a three-ink plate; body in ink on paper at 18px.
  - portfolio: print tiles with offset colour shadows, halftone overlays on the covers.
  - dashboard: not a fit; if forced, ink tables with one spot colour for state, no overprint.
  - phone app: single column cards with a spot shadow, a round stamp button.
- **Not.** Gradients, smooth drop shadows, more than three inks, grain above .6, pink body text, overprint on text.
- **Accessibility.** The band words and stamps are `aria-hidden`; the real headline stays one `h1`. Pink as text only large.
- **Proof / refs.** `riso.html`; `ref/fb-4.png` (The Bindery), `ref/mc-1.png` (Minick riso), the guide `chrislemke.github.io/website_designs/examples/Risograph.html` for the ink swatches.

### 4.5 `aurora-glass`: aurora and frosted glass

- **Traits.** A night sky with soft curtain ribbons, a few saturated spheres, and frosted dark panels that visibly blur what sits behind
  them. Thin 1px light edges, a 1px inner highlight, large radii, a gradient pill button. The look fails when nothing saturated sits behind the glass:
  it reads as a dark card (round one of the proof was exactly that).
- **Palette (`ground`, dark).** Background `#0a0e1d` over a vertical sky gradient (`#0a1024`, `#0b1230` at 38%, `#0c1a3a` at 70%, `#0a0e1d`),
  Surface = glass `rgba(14,18,42,.68)` on panels that carry copy (`.5` is enough for the nav and small chips), Text `#f5f7ff` (18.0:1), Muted `#bcc4e0` (11.1:1), Primary gradient `#a89bff` to `#38e0d2`
  with ink `#0a0e1d` (8.1:1 and 11.7:1), Secondary `#2ed3c6`, Accent `#ff74b8`. Derive the ribbon and sphere colours from Primary, Secondary and Accent. A light-theme person gets the
  `gradient-mesh` style instead (this one has no light variant).
- **Type.** `sans` 650, display `clamp(3.25rem,7vw,5.5rem)`, tracking -0.045em, line 0.98, **solid white** (no gradient text). Body 17/1.6 Muted.
- **Shape.** Radius 22px panels, 999px pills, 14px inner art. Panel: `background: rgba(14,18,42,.68); border:1px solid rgba(255,255,255,.18); box-shadow: inset 0 1px 0 rgba(255,255,255,.22), 0 24px 60px -24px rgba(0,0,0,.6); backdrop-filter: blur(22px) saturate(1.35)`.
  `@supports not (backdrop-filter: blur(1px)) { background:#161b32 }`.
- **Texture.**
  - Ribbons: three absolutely positioned bands, `filter: blur(14px); mix-blend-mode: screen`, each `repeating-linear-gradient(90deg, transparent 0 14px, rgba(255,255,255,.05) 14px 16px, transparent 16px 40px)` over a vertical fade, masked with `radial-gradient(ellipse 60% 55% at var(--x) 40%, #000 25%, transparent 72%)`, skewed ±3 to 6deg.
  - Spheres: `radial-gradient(circle at 32% 30%, light, mid 45%, dark)` on a 50% radius box, sized 12 to 22rem, placed **partly behind** a panel.
  - Gradient-border panel (featured tier): `background: linear-gradient(#131838,#131838) padding-box, linear-gradient(135deg,#a89bff,#38e0d2,#ff74b8) border-box; border:1px solid transparent` (the padding layer must be opaque).
  - Stars: eight 1px radial dots. Page grain: `feTurbulence` alpha .05.
- **Hero per template.**
  - landing: left headline, lede and pill; right a sphere pair with a tilted glass "ticket" (pickup time) and a small glass status chip.
  - shop: glass product cards over two spheres, art plate with a gradient and a glyph, price below, "Add" as a pill.
  - countdown: a large glass slab with four numerals over a sphere, the date on a chip.
  - blog: glass post cards over a ribbon sky, article body on one wide panel.
  - portfolio: glass tiles with gradient covers.
  - dashboard: glass panels on the sky; keep tables on opaque `#0f1430` rows; charts in Primary and Secondary.
  - phone app: a full-bleed sky, glass bottom sheet, round primary button.
- **Not.** Gradient text, a glow with nothing to refract, pure-white borders brighter than .2 alpha, text over a sphere with a tint below .6, more than three spheres.
- **Accessibility.** The tint is what keeps text readable. Measured with the glass over the average colour of a blurred sphere: at `.5` white text is 7.5:1 over pink, 6.0:1 over teal and 9.2:1 over violet, but Muted text drops to 4.3:1, 3.5:1 and 5.3:1 (it fails on teal); at `.68` Muted is at least 5.8:1 on pink, 4.9:1 on teal and 6.6:1 on violet at the sphere's body (the pale highlight near the top-left of a sphere is lighter, so keep copy off it). Rule: copy that sits over a sphere uses the `.68` glass, and the sphere's highlight stays outside the text area. Respect `prefers-reduced-transparency` by switching panels to `#161b32`. `overflow-x: clip` on `html` and `body` or the offset spheres add a horizontal scroll bar.
- **Proof / refs.** `aurora.html` (three iteration rounds); `ref/glass-1.png` (Linear), `ref/glass-2.png` (Raycast), `ref/glass-0.png` (Stripe, the light mesh variant).

### 4.6 `terminal`: terminal and CRT

- **Traits.** Everything monospace; phosphor on black; a window frame with three squares; commands as section markers (`$ ls -l loaves/`);
  tables with permission columns; ASCII art in a `pre`; scanlines and a vignette; amber for the one action.
- **Palette (`ground`, dark; theme Primary kept if it passes 4.5:1 on `#070b08`).** Background `#070b08`, Surface `#0d140e`, Text `#c8f7d2`
  (16.7:1), Muted `#6fbf84` (8.4:1 on surface), Primary phosphor `#6dff8c` (15.4:1), Accent amber `#ffb000` (10.8:1, the action). Theme variants: ice
  `#cfe8ff` or amber-only `#ffb000` as Primary on `#0a0700`. A light theme falls back to this dark ground; the style has no light variant.
- **Type.** `mono` everywhere; weights 400 and 700 only. H1 `clamp(2.5rem,7vw,5rem)`, 700, tracking -0.04em, lowercase, with a `::after` caret `_` blinking `steps(1)` (off under reduced motion).
  Body 16/1.6. Glow `text-shadow: 0 0 8px rgba(109,255,140,.35)` on text; remove it on buttons in hover.
- **Shape.** 1px borders in Muted, radius 0. Window: `border:1px solid var(--muted); box-shadow: 0 0 0 1px #000, 0 0 28px rgba(109,255,140,.12)`; title bar with three 10px outlined squares.
  Buttons render as `[ Label ]` with `::before`/`::after` text, amber 1px border.
- **Texture.** Scanlines: `body::before { content:""; position:fixed; inset:0; pointer-events:none; background: repeating-linear-gradient(180deg, rgba(0,0,0,.22) 0 1px, transparent 1px 3px), radial-gradient(ellipse at center, transparent 55%, rgba(0,0,0,.55) 100%) }`. Keep scanline alpha at .25 or less.
- **Hero per template.**
  - landing: `$ cat /etc/motd`, the headline as output, `$ bake --order saturday` and the amber button, an ASCII mark, then `ls -l` table and `box --list` cards.
  - shop: `ls -l shop/` table with permission, name, note, price; `cart` as a code block; checkout as a one-line command with a button.
  - countdown: `$ date --until event`, numerals in 7rem mono with a `:` separator; a progress bar of `#` characters.
  - blog: `ls posts/` list, `cat post.md` article in a 70ch column, links underlined.
  - portfolio: `tree projects/` with the active project expanded; a screenshot slot is a bordered plate with a coordinate caption.
  - dashboard: the natural home of this style: monospace tables, `htop`-style bars from `█` characters or SVG rects, status words (`OK`, `WARN`, `FAIL`) with colour and word.
  - phone app: a prompt line at the top, list rows as `ls -l`, a bottom command bar.
- **Not.** Scanlines over .25 alpha, a second glow colour, curved corners, more than one blinking element, mono at 12px for body.
- **Accessibility.** Glow is decoration and is off for `prefers-contrast: more`. The ASCII art is `aria-hidden`; the prompt prefixes `$ ` are generated content so screen readers skip them.
- **Proof / refs.** `terminal.html`; `ref/neon-0.png` (terminal.shop), `ref/fa-3.png` (Fable shell), `ref/re-4.png` (Ghostty).

### 4.7 `y2k-chrome`: Y2K chrome

- **Traits.** Navy dither ground, liquid-chrome display text, aqua jelly buttons, brushed-aluminium bars and panels with screws,
  translucent plastic cards, a status pill in lime, four-point sparkles, a progress bar in every panel.
- **Palette (`ground`, dark navy).** Background `#06173a`, Surface `#0d2a5c`, Text `#eaf4ff` (15.9:1), Muted `#b4cdf0` (10.9:1), Primary aqua stops
  `#3aa3f2`, `#0a70d2` (52%), `#064f9e` with white text (4.9:1 at the middle stop, which is where the label sits), Accent orange `#ff8a1f` with ink `#2a1200`, lime `#b6ff3b`
  (14.6:1) for status. Aluminium `#f4f7fb`/`#c7d1de`/`#aab6c6` with ink `#10213f` (11.1:1). Round one of the proof used a lighter aqua whose white label measured 3.85:1; the stops above fix it.
- **Type.** `display` 900 uppercase for headlines (`clamp(3.25rem,10.5vw,8.25rem)`, line 0.95), `sans` for body, `mono` for tags and prices. Section titles `display` 900 uppercase with `0 2px 0 #031030` shadow.
- **Shape.** Pills (999px) for buttons and the nav; 22px plastic cards; 16px aluminium panels with 2px light borders; screws are 7px radial-gradient dots.
- **Texture.**
  - Chrome text: `background: linear-gradient(180deg, #fff 0%, #b9d3f2 40%, #5c86bd 49%, #2f5a96 50%, #6fa2dc 53%, #e9f4ff 86%, #9fc3ee 100%); -webkit-background-clip: text; background-clip: text; color: transparent; filter: drop-shadow(0 2px 0 #031030) drop-shadow(0 0 14px #4fa8ff66)`. The hard dark band at 49 to 50% is the horizon; keep it mid-tone so the text stays readable on navy. Always one real `h1` text node.
  - Jelly button: `box-shadow: inset 0 2px 3px #ffffffe6, inset 0 -6px 10px #003c7a88, 0 6px 16px #0a84e688` plus a `::before` gloss at the top 34% (`linear-gradient(180deg,#ffffff99,#ffffff1a)`).
  - Dither: `repeating-conic-gradient(#0a1f4a 0 25%, #071a40 0 50%) 0 0/4px 4px`, with `radial-gradient(60rem 30rem at 50% -10%, #1b5fcf55, transparent 70%)` on top.
  - Plastic card: `linear-gradient(160deg,#ffffff24,#78b4ff10)`, `border:1px solid #a0d2ff55`, `backdrop-filter: blur(3px)`, a top highlight pseudo-element.
  - Sparkle: a four-point star path, two or three per page, `filter: drop-shadow(0 0 6px #9fd8ff)`.
- **Hero per template.**
  - landing: aluminium title bar, lime version pill, chrome headline centred, an aqua and an orange pill, sparkles; plastic cards and aluminium price panels below.
  - shop: plastic product cards with a glossy colour plate, mono prices in lime, an aqua "Add"; cart as an aluminium panel with a progress bar.
  - countdown: chrome numerals with a glass reflection, four aluminium LED cells; the date on a lime pill.
  - blog: aluminium window frames as post cards, a "buddy list" sidebar of recent posts.
  - portfolio: window-chrome tiles (title bar with three dots) around covers.
  - dashboard: aluminium panels with inset gauges and lime status LEDs.
  - phone app: jelly tab bar, plastic list rows.
- **Not.** A dark mid-band darker than `#2f5a96` in chrome text, white labels on the light aqua stop, more than three sparkles, gradients on body text, auto-playing cursor effects.
- **Accessibility.** Chrome text is large display only. Buttons are 52px tall, labels 19px bold. Decorations are `aria-hidden`.
- **Proof / refs.** `y2k.html`; `ref/fa-2.png` (Millennium 2000, its build note documents the three tricks), `ref/mb-3.png` (Minick Y2K), `ref/y2k-0.png` (Poolsuite).

### 4.8 `memphis`: Memphis pop

- **Traits.** Cream ground, black 3px outlines, four loud hues (pink, teal, yellow, blue), terrazzo, squiggles and zigzags as patterns,
  ringed circles, triangles and half-discs as the artwork, asymmetric corners, uppercase display.
- **Palette (`own`, Primary from theme).** Cream `#fff6e0`, Surface `#ffffff`, Ink `#14121c` (17.2:1), Muted `#3b3748` (11.5:1 on white), Primary blue `#2c45f2`
  (white 6.5:1), pink `#ff5fa8` (ink 6.6:1), teal `#19c6ae` (ink 8.6:1), yellow `#ffd21f`. Text on a loud fill is Ink, except white on blue. If the theme's Primary is not blue, keep blue as Secondary and use Primary for the pill action.
- **Type.** `display` 900 uppercase, `clamp(3.25rem,8.2vw,6.75rem)`, tracking -0.03em, line 0.92; body `sans` 500 17/1.55. Prices `display` 900.
- **Shape.** Border 3px ink; radii `26px 26px 26px 0` (cards), `0 26px 0 26px` (tiers), pills 999. No blur shadows.
- **Texture.**
  - Zigzag band: `repeating-linear-gradient(135deg, #14121c 0 6px, transparent 6px 12px)` over yellow, 2.25rem high with 3px ink rules.
  - Squiggle underline/divider: an SVG data-URI `<path d='M0 6 q5-8 10 0 t10 0 t10 0 t10 0' stroke-width='4' stroke-linecap='round'>` repeated with `repeat-x`.
  - Terrazzo tile: a 120x120 SVG of small circles, rectangles and triangles in ink, pink and teal, used as a tier header (`background: url(...) 0 0/120px 120px, cream`).
  - Hero art: inline SVG with a blue half-disc, a ringed yellow circle, a teal triangle, a pink wave and three slanted lines, all `stroke:#14121c; stroke-width:4; stroke-linejoin:round`.
- **Hero per template.**
  - landing: uppercase headline with a squiggle-underlined word, pill action with a ringed dot, shape composition right, zigzag band under the fold.
  - shop: cards with a coloured plate, price in a 4.25rem rotated yellow disc, pink triangle bullets in the details.
  - countdown: numerals in four colour blocks with different corner shapes, squiggle divider, date on a yellow pill.
  - blog: coloured-plate posts with a terrazzo strip; article in a white panel with a ringed drop initial.
  - portfolio: tiles in four colours with shape glyphs; project page header a half-disc.
  - dashboard: not a fit; use only for onboarding screens.
  - phone app: ringed round buttons, terrazzo header strip, big pill tab bar.
- **Not.** Patterned fills behind text, more than four hues, blur shadows, thin lines, gradients.
- **Accessibility.** All text sits on solid fills; shapes are `aria-hidden`. Keep the zigzag band under 3rem tall so it does not read as a hazard strip near a form.
- **Proof / refs.** `memphis.html`; `ref/bauhaus-1.png` (Memphis Milano), palettedesk.com/en/styles/memphis, `chrislemke.github.io/website_designs/examples/Memphis_Design.html`.

### 4.9 `art-deco`: Art Deco

- **Traits.** Warm black and gold only, symmetry, a sunburst rising behind an arch fan, stepped corners and ziggurat tiers, double-line
  borders, wide-tracked serif capitals, hairline ornament, centred composition.
- **Palette (`ground`, dark).** Background `#0e0c0a`, Surface `#16120d`, Text `#f1e6c8` (15.7:1), Muted `#bfae82` (8.9:1), Primary gold `#c9a24a` (8.1:1;
  ink `#14100a` on it 7.9:1), Accent `#ecd58f` (13.5:1), line `#6b5628`. Foil gradient `linear-gradient(100deg,#8e6d24,#e6cf86 28%,#b8903a 50%,#f3e3a8 72%,#9b7a2c)` is allowed on the H1 only (display size). Derive gold from Primary: `color-mix(in oklab, var(--primary) 70%, #ecd58f)`. A light-theme person gets `editorial` instead.
- **Type.** `serif` caps. H1 400 `clamp(2.5rem,7vw,5.25rem)`, tracking 0.08em, line 1.05, uppercase, `text-wrap: balance`. Section titles 400 `clamp(1.5rem,3.4vw,2.25rem)`, tracking 0.2em, centred (the one style where centred headings are native). Labels `sans` 600 12 to 13px, tracking 0.24em, uppercase. Prices `serif` lining numerals.
- **Shape.** Radius 0 except arches (`999px 999px 0 0`). Double border: a 1px gold border plus a pseudo-element inset 6px with a 1px `#6b5628` line, both clipped with the same notched `clip-path: polygon(0 18px,18px 0,calc(100% - 18px) 0,100% 18px,100% 100%,0 100%)` (corner cut 14px inside).
  Featured tier: stepped top `clip-path: polygon(0 36px,22px 36px,22px 18px,44px 18px,44px 0,calc(100% - 44px) 0,calc(100% - 44px) 18px,calc(100% - 22px) 18px,calc(100% - 22px) 36px,100% 36px,100% 100%,0 100%)`.
- **Texture.**
  - Sunburst: `.hero::before { width:64rem; height:64rem; background: repeating-conic-gradient(from -90deg at 50% 50%, rgba(201,162,74,.22) 0 1deg, transparent 1deg 7.5deg); mask-image: radial-gradient(circle at 50% 50%, #000 0, transparent 62%) }`.
  - Arch fan: inline SVG of four concentric half-ellipses and five radii, `stroke:#c9a24a; stroke-width:1.5`.
  - Divider: two lines with a rotated gold square between (`::before`/`::after` rules `border-block:1px solid gold; height:3px`).
  - Gold glyphs for plates: outlined shapes in `stroke:#c9a24a; stroke-width:2` inside an arch window with a gold radial glow at its base.
- **Hero per template.**
  - landing: arch fan SVG, foil H1, divider, one paragraph, a notched outlined button; plates as arch windows; tiers as a ziggurat row.
  - shop: arch-window product frames with gold outline glyphs, name in tracked caps, price tracked in gold; cart as a double-bordered panel.
  - countdown: four numerals inside four arch windows, gold hairline separators, event name in foil caps; the sunburst behind.
  - blog: centred masthead, hairline-separated post list with tracked caps categories, article in a centred 36em column with a gold drop cap.
  - portfolio: framed plates with double borders; project names tracked caps.
  - dashboard: not a fit; reserve for a members' or hospitality back office with gold hairline tables.
  - phone app: centred title with the fan, double-bordered rows, a gold hairline tab bar.
- **Not.** A third hue, rounded cards, shadows, gradient fills other than the foil on H1, ornament thicker than 2px, left-aligned section titles, body text below 17px.
- **Accessibility.** Gold on black passes at all sizes used. Tracked caps are limited to titles and labels under 40 characters. Ornaments are `aria-hidden`.
- **Proof / refs.** `deco.html`; `ref/fb-0.png` (The Meridian), palettedesk.com/en/styles/art-deco.

### 4.10 `blueprint`: blueprint and technical drawing

- **Traits.** Cobalt sheet with a two-level grid (24px faint, 120px stronger), white linework, a drawing frame with `+` registration marks, dimension lines with
  arrowheads, monospace uppercase labels as data, a title block, one orange annotation, a bill-of-materials table, serif display.
- **Palette (`ground`, blue).** Background `#0f39c1`, Surface `rgba(8,28,120,.42)`, Text `#ffffff` (8.8:1), Muted `#cfdbff` (6.4:1), Primary orange `#ff7a3d`
  as a fill (ink `#101010` on it 7.3:1) and as 2 to 3px strokes (3.4:1, non-text), highlighted row white with `#0a2a94` text (11.9:1). Derive the blue from Secondary when the person's theme has a blue; a theme without one uses the proof's blue and keeps its own Primary as the orange.
  Light variant: paper `#f4f1ea` with ink-blue `#0f39c1` linework, same layout. Sample pairs use the same ratios mirrored.
- **Type.** Display `serif` 500, `clamp(3rem,7vw,5.75rem)`, tracking -0.03em, line 0.98; section titles `serif` 500 `clamp(1.75rem,3.8vw,2.75rem)`; body `sans` 17/1.6; labels and values `mono` 13px uppercase, tracking 0.04em, tabular figures. Spec labels are native here, as data (drawing number, revision, scale), never as a restatement of the heading.
- **Shape.** 1px `rgba(255,255,255,.55)` lines, radius 0 (the button 4px), no shadows. Frame corners: `+` glyphs positioned at two opposite corners. Part cards are a drawing window (16:10 with 20px ruled lines) over a spec list with dashed rules.
- **Texture.** Grid: `background-image: linear-gradient(rgba(255,255,255,.16) 1px, transparent 1px), linear-gradient(90deg, rgba(255,255,255,.16) 1px, transparent 1px), linear-gradient(rgba(255,255,255,.07) 1px, transparent 1px), linear-gradient(90deg, rgba(255,255,255,.07) 1px, transparent 1px); background-size: 120px 120px, 120px 120px, 24px 24px, 24px 24px`.
  Linework: inline SVG, `fill:none; stroke:#fff; stroke-width:1.6`, centrelines `stroke-dasharray:6 5; stroke-opacity:.5`, dimension lines `1.2` with filled arrowheads, the single orange stroke at `3`. The object is drawn from the item's own shape (a loaf section, an arch, three circles).
- **Hero per template.**
  - landing: `Drawing FS-01 · Rev C` tag, serif headline, a lede and an orange button left; a framed sheet with the object's section drawing and dimensions right; parts list; BOM table; title block at the end.
  - shop: parts-list cards (drawing window over a spec list), a BOM table as the cart with the total row inverted.
  - countdown: a dial or sheet with four dimensioned readouts (`D 042 · H 07 · M 31 · S 09` in mono), scale bar and title block with the event.
  - blog: article as a drawing sheet with revision table, figure frames with captions `FIG. 2`.
  - portfolio: sheets in a grid, each with a title block (project, year, role).
  - dashboard: the best non-landing use: grid-ruled panels, mono readouts, orange only for the alerting item.
  - phone app: single sheet, list rows with dashed rules and mono values, an orange bottom action.
- **Not.** Photographs, more than one orange element per viewport, gradients, spec-sheet decoration on sections that are not data, grid lines brighter than .16.
- **Accessibility.** White on cobalt 8.8:1; orange is never body text. SVG drawings need `role="img"` and an `aria-label` that states the dimensions in words.
- **Proof / refs.** `blueprint.html`; `overview-broomwagon-d.png` (Broomwagon golden, the "Find a repair by bike part" panel), `ref/fa-0.png` for the 8-point system, `chrislemke.github.io/website_designs/examples/Blueprint_Technical.html`.

## 5. Recipes for the other twenty-two styles

Same shape as section 4, shorter. Each lists palette (ratios computed), type, the defining CSS or SVG, heroes for the templates it suits,
what not to do, and references. None has a proof page yet; the techniques are taken from the cited pages and the Fable 25 build notes
(`fable-25.netlify.app/<site>/guide/`) and are the first thing to prove when the style is built. "Skin" means the style works by token override on any template;
"composed" means it needs its own hero.

### Type and grid

**`big-type`.** Palette `theme`: ground `#f2efe9`, Text `#141414`, one accent word in Primary. Display `sans` mixing 300 and 800 in one statement, `clamp(3.5rem,13vw,12rem)`, line 0.9, tracking -0.05em, at most eight words, left-aligned, 12 columns;
below it a 18px lede and one button. No pictures, no cards. Landing: the statement is the hero. Countdown: the numerals are the statement. Blog: titles at 6rem with plain rows. Not: images, more than one accent word, centred. `text-wrap: balance`; a headline over 12 words falls back to 4rem. Refs: `ref/fc-4.png` (Unsaid), `ref/mb-0.png` (Minick big type).

**`festival-poster`.** Palette `ground`, dark: `#151318` ground, cream `#fff9f2` (17.7:1), pink `#f7b6d9` (11.1:1, ink on it 11.4:1), cobalt `#0828f5` (white 8.0:1). Display `display` 900 uppercase, `clamp(3.5rem,10vw,9rem)`, line 0.87, tracking -0.02em, lines alternating cream and pink.
A ticker band rotated `-2.4deg` and scaled 1.06, content duplicated and translated `-50%` (slow, paused for reduced motion). Ticket cards cream with a notched stub (`radial-gradient(circle at 0 50%, transparent 8px, #000 8.5px)` as a mask), rotated from a **fixed bank** of eight angles `[-3,-1.5,0,2,-2,3,1,-1]` indexed by position, never random. Landing: headline over three tilted tickets. Shop: ticket products. Countdown: a type wall. Not: more than three tilted cards in view, random rotation, body copy in uppercase. Refs: `ref/fc-2.png` (Frequency Fest), `overview-bandstand-d.png` (Bandstand golden).

### Graphic and loud

**`bauhaus`.** Palette `own`: cream `#f2eadb`, Ink `#171717` (15.0:1), red `#d9332a` (3.9:1: shapes and display only), blue `#1f4fa8` (white 7.7:1), yellow `#f2c230` (ink 10.7:1). Circle, triangle and square only: `border-radius:50%`, `clip-path: polygon(50% 0,100% 100%,0 100%)`, plain boxes; 90 and 45 degree rotations only; 6px black rules; strict 12-column modules.
Type `sans` 800 lowercase, tracking -0.02em, line 1. Landing: a three-shape composition beside the title and one blue pill. Not: ornament, gradients, shadows, more than three primaries plus black. Refs: `ref/bauhaus-0.png` (Bauhaus Dessau, a weak live reference since it uses photo and gradient), digitalheroesco.com/styles/bauhaus-revival/, palettedesk.com/en/styles/bauhaus.

**`constructivism`.** Palette `own`: ground `#f0ece4`, Ink `#111111` (16.0:1), red `#d4261c` (white on red 5.1:1; red on black 5.7:1; red on the ground 4.35:1, large only). A diagonal beam `clip-path: polygon(0 18%,100% 0,100% 82%,0 100%)` in red under the headline, stripes `repeating-linear-gradient(-45deg,#111 0 14px,#d4261c 14px 28px)`, a ringed circle.
Type `display` 900 uppercase, `transform: rotate(-4deg)` on one title only, line 0.9. Landing and countdown suit it. Not: photos, more than three colours, tilted body text. Refs: minick.studio/styles/constructivism (`ref/ma-2.png`), palettedesk.com/en/styles/constructivism.

**`naive-cartoon`.** Palette `own`: cream `#f3e6d1`, plum Ink `#312747` (11.3:1), lime `#d6e652` (plum on it 10.1:1), pink `#ff6b9d` (plum 5.2:1), orange `#ff6b3c` (plum 4.9:1). Everything has a 3px plum outline and `stroke-linejoin: round`; lines are made hand-inked with one SVG filter `feTurbulence baseFrequency=.02 numOctaves=2` into `feDisplacementMap scale=3`;
a big lime hill `border-radius: 50% 50% 0 0 / 100% 100% 0 0`, trees as blob paths, clouds from three circles, characters from two or three circles. Buttons pills with `box-shadow: 0 4px 0 #312747`. Type `rounded` or `display` 800 -0.01em. Landing: centred title, scenery either side, a character group on the hill. Not: gradients, soft shadows, realistic proportions. Ref: Bad Move golden (`overview-bad-move-d.png`).

**`friendly-chunky`.** Palette `theme`: ground `#edf1f6`, Text navy `#1d2650` (12.8:1 on the ground), Primary yellow `#f5c443` (navy 8.9:1), alternative orange action `#c2410c` with white text (5.2:1; plain `#e8590c` with white is only 3.6:1). `rounded` 800, `clamp(3rem,7vw,5.5rem)`, tracking -0.01em, line 1.
Radii 20 to 28px, pills for chips and filters, shadows `0 4px 12px rgba(29,38,80,.25), 0 12px 32px rgba(29,38,80,.16)`, sections as big rounded panels alternating yellow, ice and navy, a giant ghost word behind the hero at 12% alpha. Shop: product tiles with chips for size and season; countdown: a chunky pill clock. Not: thin type, sharp corners. Ref: Off You Go golden.

### Tactile print

**`collage`.** Palette `own`: paper `#efe6d3`, Ink `#2a2622` (12.1:1), tape yellow `#f3d95a` (ink 10.6:1), marker red `#c0392b` (4.4:1: large only). Torn strips from `clip-path` zigzags or an SVG displacement filter; tape = a translucent `rgba(243,217,90,.8)` rectangle rotated with notched ends; polaroids white with `padding:12px 12px 36px` and `box-shadow: 0 6px 14px rgba(0,0,0,.25)`, rotated from a bank `[-4,-2,1,3,-1]`.
A ransom-note headline: each word in a different stack (`serif`, `display`, `mono`, `rounded`) on its own coloured chip, one `h1` with spans. Not: more than five rotated items, rotated paragraphs, random angles. Ref: minick.studio/styles/collage (`ref/mc-0.png`), chrislemke.github.io/website_designs/examples/Scrapbook.html.

**`paper-cut`.** Palette `own`: butter `#f4ecd6`, coral `#f0a878`, teal `#3a9aa0`, moon yellow `#f2d55c`, night `#1d2a4a`, warm brown Ink `#4a3b2e` (9.1:1 on butter; never black), butter on night 12.0:1, night on yellow 9.8:1. Sections are sheets whose top edge is torn: an SVG filter `feTurbulence baseFrequency="0.012 0.11" numOctaves="3"` into `feDisplacementMap scale="19"` applied to the divider path, the divider filled with the *next* section's colour, so the colours journey down the page (cream, coral, teal, night).
Shadows `0 2px 0 rgba(0,0,0,.08), 0 10px 22px rgba(74,59,46,.25)`, a page grain over everything, slow `bob` and `drift` loops at odd tempos under `prefers-reduced-motion: no-preference`. Type `serif` 600 display, `rounded` body. Landing: layered hills with a boat and moon cut from paper. Not: gradients on paper, straight dividers, black text. Ref: `ref/fc-3.png` and its build note (`fable-25.netlify.app/papermoon/guide/`).

**`hand-drawn`.** Palette `theme`: paper `#fffdf5`, Ink `#222222` (15.6:1), blue pen `#2b4bb0` (7.5:1), marker `#ffe66d` (ink 12.7:1), red pencil `#c0392b` (5.3:1). Wobbly boxes: `border:2px solid #222; border-radius: 255px 15px 225px 15px / 15px 225px 15px 255px`; squiggle underline as a repeated SVG path; highlighter `linear-gradient(transparent 55%, #ffe66d 55% 90%, transparent 90%)`;
dashed borders, `rotate(-1deg)` on two items. No handwriting font ships in our stacks: use `rounded` 700 for accents and draw the signature move (underline, arrow, circle) in SVG. Not: perfect geometry, more than two rotated items. Refs: excalidraw.com (`ref/rf-0.png`), minick.studio/styles/hand-drawn (`ref/mb-1.png`).

**`botanical`.** Palette `theme`: cream `#f1ecdc`, forest `#26301f` (11.7:1), terracotta `#a4502f` (4.7:1), moss `#5b6b3a` (4.9:1), a forest section with cream text. Blob plates `border-radius: 63% 37% 54% 46% / 55% 48% 52% 45%`, wobbly SVG plants (refuse perfect geometry: add a faint second pen stroke at 55% alpha), multiply grain. `serif` 400 display, `sans` body.
A dark section inverts to forest with gold branching lines. Landing: a blob plate with a drawn plant and a plain headline. Not: stock leaves, gradients on leaves, centred text. Refs: `ref/fb-1.png` (Mycelium), `ref/re-0.png` (Aesop), digitalheroesco.com/styles/organic-earthy/.

### Dimensional

**`clay`.** Palette `theme`: ground `#f3eefc`, Text `#2b2540` (12.8:1), Muted `#5b5575` (6.2:1), Primary violet `#6b4ce6` (white 5.5:1), pastels pink `#ffb3d1`, mint `#b8f0d8`, butter `#ffe9a8` (ink on each, never white). Clay depth: `box-shadow: 0 18px 30px -10px rgba(107,76,230,.35), inset 0 -8px 14px rgba(43,37,64,.18), inset 0 8px 14px rgba(255,255,255,.7)`, radius 28 to 36px; inflated shapes from stacked `radial-gradient(circle at 30% 25%, #fff8, transparent 40%)`.
`rounded` 800. Phone app and landing for kids, wellness, onboarding. Not: black outlines, white text on pastels. Refs: duolingo.com (`ref/clay-2.png`), headspace.com (`ref/clay-1.png`), palettedesk.com/en/styles/lightweight-3d.

**`neumorphism`.** Palette `theme`: base `#e4e9f2` for page and cards, Text `#2f3447` (10.1:1), Muted `#5a6078` (5.1:1), Primary `#4a5dd6` as a flat button (white 5.5:1). Shadows `8px 8px 16px #c3c9d6, -8px -8px 16px #ffffff`, pressed `inset` the same. Controls need a 1px border `rgba(47,52,71,.35)` or they fail 3:1 non-text contrast. Use for focused screens (a thermostat, a player, a habit ring), not whole sites; `rounded`. Not: stacked raised cards, light text on the base. Ref: minick.studio/styles/neumorphism (`ref/mc-3.png`).

**`bento`.** Palette `theme`, dark or light: dark ground `#0f1013`, tile `#1a1b20`, Text `#f4f4f6` (17.3:1), Muted `#a6a8b2` (7.3:1 on tile); light tile `#f3f3f5` with `#16171a` (16.2:1). `display: grid; grid-template-columns: repeat(4,1fr); grid-auto-rows: 11rem; gap: 14px`, tiles `span 2x2`, `2x1`, `1x1`, radius 24px, padding 22px, 1px `rgba(255,255,255,.08)` border, **one fact per tile** (a number, a sparkline SVG, a glyph, one line). The headline lives in the largest tile.
Natural for landing, dashboard and the phone app (two columns). Not: a card grid of equal tiles, a tile with three facts. Refs: bentogrids.com (`ref/bento-1.png`), minick.studio/styles/bento (`ref/mc-2.png`).

**`gradient-mesh`.** Palette `theme`, light: `#f6f7fb`, Text `#0b1220` (17.5:1), Muted `#4a5468` (7.1:1), Primary `#5b3df5` (white 6.1:1). Mesh behind the hero only (60vh): `radial-gradient(at 20% 20%, #ffb3d9 0, transparent 50%), radial-gradient(at 80% 10%, #b3d4ff 0, transparent 50%), radial-gradient(at 60% 80%, #ffe1b3 0, transparent 55%)` over the ground; interpolate with `in oklab`.
Headline solid ink `sans` 600 -0.04em; cards white with 1px `rgba(11,18,32,.1)` border and `0 8px 24px rgba(11,18,32,.06)`; dark ink pill button. Not: gradient text, mesh behind copy under 4.5:1, more than one mesh per page. Refs: stripe.com (`ref/glass-0.png`), framer.com (`ref/rf-2.png`).

**`isometric`.** Palette `theme`: cream `#f5efe7`, Ink `#141414` (16.1:1), deep green `#16463f` (white 10.6:1), mid green `#229070`, white. Draw with SVG polygons at 30 degrees (`tan 30 = 0.577`): a lighter top face, a mid left face, a dark right face, a 2.5px ink outline, a hard ink shadow polygon offset to the lower left; stacked slab, monitor and cylinder objects. `sans` 500 UI, radius 12 and 20px. Fits portals, B2B, onboarding, login. Not: perspective, mixed angles, gradients on faces. Ref: Compadre golden (`slice-compadre-d-00-0.png`), chrislemke.github.io/website_designs/examples/Isometric_Design.html.

### Digital nostalgia and tech

**`vaporwave`.** Palette `ground`, dark: violet `#2b1055` into `#7a2a9a` and pink at the horizon, Text `#fff2fb` (14.8:1), teal `#38f2e0` (11.4:1), pink `#ff6ad5` (6.3:1, ink on it 7.2:1). Sun: a circle filled `linear-gradient(#ffe36e,#ff6ad5)` with horizontal gaps cut by a mask `repeating-linear-gradient(180deg,#000 0 6px,transparent 6px 9px)` on the lower half;
floor: `repeating-conic-gradient(rgba(24,12,36,.78) 0 25%, transparent 0 50%) 0 0/9vh 9vh` under `perspective(34vh) rotateX(68deg)` with `background-position` animated by one tile (`animation: floor 3.2s linear infinite`, off under reduced motion). Chromatic text: `text-shadow: 2px 0 rgba(255,0,120,.55), -2px 0 rgba(0,229,209,.55)` on one headline. Marble busts are photos: draw a column or arch in SVG instead. `serif` caps display, `mono` labels. Not: invented Japanese text, gradient text. Refs: `ref/fb-2.png` (New Sincerity), `ref/rf-4.png` (remember.style/vaporwave).

**`pixel`.** Palette `ground`, dark: `#1b1740`, Text `#f6f1ff` (15.2:1), gold `#ffd166` (11.7:1; ink on it 11.7:1), cyan `#5ee6ff` (11.5:1), pink `#ff5fa0`. Stepped borders by shadow: `box-shadow: 0 -4px 0 0 var(--ink), 0 4px 0 0 var(--ink), -4px 0 0 0 var(--ink), 4px 0 0 0 var(--ink)` (NES.css); sprites as inline SVG `<rect>`s with `shape-rendering="crispEdges"` on an 8x8 grid scaled by `viewBox`; stepped corners `clip-path: polygon(...)`; HUD hearts and coins from rects.
Type `mono` 700 uppercase, tracking 0.04em, `text-shadow: 2px 2px 0 #000`; body `sans`. No bitmap face ships, so keep pixel text at 16px or more. Not: smoothed edges on sprites, pixel body text, gradients. Refs: `ref/pixel-0.png` (NES.css), `ref/fb-3.png` (Spriteworks).

**`dark-neon`.** Palette `ground`, dark: `#070a18`, Text `#e8f3ff` (17.5:1), cyan `#00e5ff` (12.8:1, ink on it 12.8:1), magenta `#ff2bd6` (6.2:1). Glow `box-shadow: 0 0 0 1px #00e5ff, 0 0 18px rgba(0,229,255,.45), inset 0 0 12px rgba(0,229,255,.18)`; clipped corners `clip-path: polygon(0 0,calc(100% - 14px) 0,100% 14px,100% 100%,14px 100%,0 calc(100% - 14px))` with the glow on a wrapper via `filter: drop-shadow` (a clip-path removes the element's own shadow); grid floor of thin lines; HUD readouts in `mono`. `display` 900 uppercase, tracking 0.02em.
One neon colour per element. Not: both neons on one element, glow on body text, more than one glowing panel behind copy. Refs: `ref/neon-2.png` (synthwave.fm), `ref/mb-4.png` (Minick retrofuturism).

### Quiet and luxe

**`wabi-sabi`.** Palette `theme`, light: washi `#efe7d7`, Ink `#2c2a26` (11.7:1), Muted `#6a6358` (4.8:1), moss `#5e6a4f` (4.7:1) or rust `#9a5a3c` (4.4:1: large and the seal only), the season colour is one `--accent` variable the whole page reads. `serif` 300 display `clamp(3.2rem,9vw,8.2rem)`, tracking -0.03em; section padding 12 to 20vh; hairlines only.
Ink wash: a soft shape revealed by `mask-image: radial-gradient(circle at 50% 60%, #000 0, #000 var(--r), transparent calc(var(--r) + 14%))`; hanko seal: a 2rem rust square, `border-radius:3px`, with a short word; one slow 34s mist gradient drift. A vertical line of type (`writing-mode: vertical-rl; letter-spacing: .5em`) only when the person supplies the words (never invent non-Latin copy). Fibres: `feTurbulence baseFrequency=.04`. Refs: `ref/fa-4.png` (Yamanaka), `ref/re-3.png` (Kitamura).

**`scandi`.** Palette `theme`, light: warm white `#f6f4ef`, Text `#23262b` (13.8:1), Muted `#5f646c` (5.4:1), sage `#4d6b5a` (white on it 5.9:1; the lighter `#6f8a79` is 3.4:1, non-text only), oak `#c9a77c`. `sans` 500, tracking -0.02em; radius 14px; 96px between sections; plates in soft tones (`#e9e2d6`, `#dfe6df`, `#e8dcd6`) with a simple furniture glyph (arch, circle, rounded rectangle) in two tones; hairlines `#e4e0d6`; buttons 52px, radius 12px.
Product-first grids of 3 or 4. Not: black full-width bars, icon rows, heavy shadows. Refs: hay.com (`ref/re-1.png`), muuto.com (`ref/re-2.png`), both behind a cookie banner in the screenshots.

**`dark-organic`.** Palette `ground`, dark: `#0f120e`, panel `#20241e`, olive `#4e583c` (cream text on it 6.5:1), cream `#f2edde` (16.2:1), Muted `#a9ae9d` (8.3:1), lime action `#d4ef47` (14.6:1). Soft blobs `border-radius: 60% 40% 55% 45% / 50% 60% 40% 50%` filled olive, a grain overlay `mix-blend-mode: overlay; opacity: .12`, faint topographic line SVG, radius 16px and pills, `sans` 450/500. A dark band can flip to a cream section for rhythm. Not: neon glow, more than one lime action per screen. Ref: Threatlane golden (`overview-threatlane-d.png`).

**`soft-illustration`.** Palette `theme`, light: ground `#f5f5f5`, cream `#f8f1de`, navy `#23425a` (white 10.5:1; on cream 9.3:1), orange line `#d9772b`. `sans` 300 headline, tracking -0.02em; white cards radius 12px with `0 8px 24px rgba(35,66,90,.08)`; navy panels with white text; figures as inline SVG line art (2px orange strokes, soft `#fde7c9` fills, rounded caps), built from two or three shapes; three floating info cards around one illustration panel. Refs: Good Creature and NovaraAI goldens (`overview-good-creature-d.png`, `overview-novaraai-d.png`).

## 6. How a style is chosen

### The new spec field

Add one optional field to the mock spec (`rolecontext.MockUISpec`):

```go
type MockUISpec struct {
    Template string `json:"template"`
    Mood     string `json:"mood"`
    Font     string `json:"font"`
    Style    string `json:"style,omitempty"` // one of MockStyles; empty = the house look
    ...
}
var MockStyles = []string{"swiss","editorial","big-type","festival-poster","neo-brutal","memphis","bauhaus","constructivism",
  "naive-cartoon","friendly-chunky","riso","collage","paper-cut","hand-drawn","botanical","aurora-glass","clay","neumorphism",
  "bento","gradient-mesh","isometric","terminal","y2k-chrome","vaporwave","pixel","blueprint","dark-neon","art-deco",
  "wabi-sabi","scandi","dark-organic","soft-illustration"}
```

`mockUISchema` gets `"style": schema.Described(schema.Enum(MockStyles...), "the art style the page is drawn in; leave out for the house look")`.
Validation is the same as for mood and font: an unknown id is rejected with the list of valid ids.

**Default when absent: the house look, unchanged.** A spec without `style` renders exactly as it does today (every existing flavour rule, `landingFlavourOf`, the shop and countdown flavours, the three designs), so no existing sample or test moves. Style is a new axis, not a replacement: the person still sees the three designs (Dark, Light, Project colours). Recommended: a style applies to the **Project colours** design (the page as the person's brand would look); Dark and Light stay the factory look as the comparison, exactly as the factory UI keeps its own identity.

**Where `style` is set.** The Context creator sets it when it first builds the mock (from the person's words, then the table below), and the Designer pass may change it with the same lock rules as mood, font and theme. In `designer.go` that means: `designPass.Style string`, `"style": schema.Described(schema.Enum(MockStyles...), "only when the person's words or the brand call for a look beyond the mood")` in `designerSession()`, `designLocks.Style` (set when the person named a style or a reference site, when `PersonAsked`, or when pins exist), `mergeDesign` copies it and returns an error naming the lock like the others (`style: the person named it; leave style out and keep it as it is`), and an error `style: %q is not drawn for the %s template; choose one of ...` for a combination the matrix (section 7) does not support, which the model can correct in its next turn.

### The selection rule (for the Context creator, the Designer and `design-taste`)

Decide in this order and stop at the first that applies.

1. **The person's words.** A style or reference they named wins and locks `style`. Keywords: brutalist, neo-brutalist -> `neo-brutal`; Swiss, Helvetica, grid -> `swiss`; Y2K, chrome, 2000s -> `y2k-chrome`; terminal, CLI, hacker -> `terminal`; glass, frosted, aurora -> `aurora-glass`; pixel, 8-bit, arcade -> `pixel`; Memphis, 80s, squiggle -> `memphis`; art deco, Gatsby, 1920s -> `art-deco`; blueprint, technical drawing -> `blueprint`; zine, risograph -> `riso`; collage, scrapbook -> `collage`; paper craft -> `paper-cut`; hand-drawn, doodle -> `hand-drawn`; organic, botanical, earthy -> `botanical`; clay, soft 3D -> `clay`; bento -> `bento`; neon, cyberpunk -> `dark-neon`; vaporwave -> `vaporwave`; Japanese, wabi-sabi, zen -> `wabi-sabi`; Scandinavian, Nordic -> `scandi`; magazine, editorial -> `editorial`; festival poster -> `festival-poster`; Bauhaus -> `bauhaus`; isometric -> `isometric`; big typography -> `big-type`. A named site (a URL or brand) maps to the nearest recipe through the reference column of section 2.
2. **A client brand.** If the person supplied a brand (logo, colours, a site), keep `style` empty unless the brand's own look is one of the catalogue; the brand's colours then drive `theme` (palette mode `theme`).
3. **The subject.** Bakery, cafe, craft: `riso`, `botanical`, `paper-cut`, `hand-drawn`. Fashion, studio, agency: `editorial`, `big-type`, `swiss`. Kids and families: `clay`, `naive-cartoon`, `friendly-chunky`, `paper-cut`. Music, events, festivals: `festival-poster`, `memphis`, `vaporwave`, `y2k-chrome`. Wedding, spa, hotel: `editorial`, `art-deco`, `wabi-sabi`, `scandi`. Developer tools, infrastructure, security: `terminal`, `blueprint`, `dark-neon`, `aurora-glass`, `dark-organic`. Fintech and B2B: `swiss`, `bento`, `isometric`, `gradient-mesh`. Games and retro: `pixel`, `y2k-chrome`, `vaporwave`. Outdoors and sustainability: `botanical`, `scandi`, `wabi-sabi`, `dark-organic`. Zines and collectives: `riso`, `collage`, `neo-brutal`. Several fit: take the first whose mood agrees.
4. **The mood**, when nothing above decides:

| Mood | Styles in order |
| :--- | :--- |
| festive | `memphis`, `festival-poster`, `paper-cut`, `collage`, `friendly-chunky` |
| playful | `neo-brutal`, `naive-cartoon`, `clay`, `memphis`, `hand-drawn`, `friendly-chunky` |
| calm | `editorial`, `wabi-sabi`, `scandi`, `botanical`, `soft-illustration`, `gradient-mesh` |
| bold | `swiss`, `neo-brutal`, `big-type`, `constructivism`, `festival-poster`, `bauhaus` |
| elegant | `editorial`, `art-deco`, `dark-organic`, `wabi-sabi` |
| techy | `terminal`, `blueprint`, `aurora-glass`, `bento`, `isometric`, `dark-neon`, `swiss` |
| warm | `riso`, `botanical`, `paper-cut`, `hand-drawn`, `naive-cartoon`, `scandi` |
| dark | `aurora-glass`, `terminal`, `dark-neon`, `art-deco`, `dark-organic`, `vaporwave` |

5. **The font breaks a tie.** `serif`: `editorial`, `art-deco`, `wabi-sabi`, `botanical`, `paper-cut`. `mono`: `terminal`, `blueprint`, `pixel`. `rounded`: `clay`, `friendly-chunky`, `naive-cartoon`, `hand-drawn`. `display`: `neo-brutal`, `riso`, `memphis`, `festival-poster`, `constructivism`, `big-type`. `sans`: `swiss`, `bento`, `scandi`, `aurora-glass`, `gradient-mesh`. When mood and font disagree (a `calm` mood with a `mono` font), the font only chooses among the styles the mood allows.
6. **The template limits it.** The product templates (dashboard, mobile-app) draw only the tool-safe styles in section 7; for them, "no style" stays the factory look unless a person asked.
7. **The ground must agree.** A dark-ground style needs a theme whose Background has relative luminance below 0.2, a light-ground style above 0.6. If the person locked a theme that disagrees, use the style's other variant when it has one (`blueprint`, `swiss`, `bento`, `neo-brutal`) or pick the next style in the mood row.

Keep the line in the brief short: `Style: riso, two inks (blue, pink), paper grain; the person said "like a print shop zine".` The Designer's `Look:` text stays the person's words; the catalogue id is only the technique.

`design-taste` needs two edits: (a) section 3's "What makes a page look generated" lists glow, glass, gradient washes, drop shadows and letter-spaced labels as always wrong, but the recipes lift specific ones per style (glow in `terminal` and `dark-neon`, glass in `aurora-glass`, hard shadows in `neo-brutal`, tracked caps in `art-deco`), so rewrite it as "unless the chosen style's recipe names it as native", and keep the Contra list in section 1 as the permanent bans; (b) a new section "Art styles" holding the 32-row table (id, trait, when) from section 2, and the selection rule above.

The rules in `design/mock-templates.md` ("No gradients, no glow, no drop shadows, sentence case, never ALL-CAPS labels") describe the house look and stay as they are for a spec without `style`. A chosen style's recipe overrides them for that style only, and says which of them it lifts.

### What the renderer does with a style

Three layers, each cheap on its own:

1. **Tokens.** A style is a `mockStyle{ID, Family, Mode, Fonts, Tokens, Allow, CSS}`; the renderer overrides the existing primitives (`--r`, `--r-sm`, `--t-display`, `--font`, `--line`, `.btn`) from it and derives extras from the seven theme colours with `mix` and `readableOn` (both exist in `mockui_style.go` and `mockui_design.go`). Every template already reads `var(--...)`, so a token override reskins all seven templates in one step.
2. **A style-scoped CSS block**, emitted once and scoped under `html[data-style="riso"]`, for the defining techniques (overprint, scanlines, sunburst) written as strings from shared helpers.
3. **Composed heroes** for the templates where the style needs its own layout (section 7).

## 7. Build order, shared pieces, test plan

### First ten styles, in order

Ranked by visible variety on the mood list, risk (how near it is to what exists), and CSS-only feasibility. All ten have proofs.

| # | Style | Why now | Moods it opens |
| :--- | :--- | :--- | :--- |
| 1 | `neo-brutal` | Most visible change per line of CSS; token-only; strong for bold and playful. | bold, playful |
| 2 | `editorial` | Nearest to today's `elegant` flavour, so low risk; opens calm and warm with a serif. | calm, elegant, warm |
| 3 | `swiss` | The tool-safe style: dashboards, tables, portfolios; also tests the 8px unit approach. | bold, techy |
| 4 | `riso` | The warm, handmade look the owner is missing; needs `mix-blend-mode` and grain helpers. | warm, playful, festive |
| 5 | `memphis` | The loudest festive look; SVG patterns only. | festive, playful |
| 6 | `terminal` | Gives techy and dark a real identity; dashboards and landing. | techy, dark |
| 7 | `aurora-glass` | The look people expect from "modern dark"; needs the glass helper and sphere art. | dark, techy |
| 8 | `art-deco` | The elegant dark look; sunburst and clip-path helpers. | elegant, dark |
| 9 | `blueprint` | Technical products and portfolios; drawn from the item's own shape. | techy |
| 10 | `y2k-chrome` | The most recognisable nostalgia; chrome-text and jelly helpers. | festive, playful |

Second wave: `bento`, `clay`, `paper-cut`, `festival-poster`, `botanical`, `wabi-sabi`, `scandi`, `dark-organic`, `hand-drawn`, `pixel`, `vaporwave`.
Third wave: `collage`, `naive-cartoon`, `friendly-chunky`, `isometric`, `constructivism`, `bauhaus`, `big-type`, `gradient-mesh`, `dark-neon`, `neumorphism`, `soft-illustration`.

### Template x style: where variety shows most

`C` = composed hero drawn for it; `S` = skin only (tokens and the scoped block); `-` = not drawn (the validator refuses it).

| Template | neo-brutal | editorial | swiss | riso | memphis | terminal | aurora-glass | art-deco | blueprint | y2k-chrome |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| landing | C | C | C | C | C | C | C | C | C | C |
| shop | C | C | C | C | C | S | C | C | S | S |
| countdown | C | C | C | C | C | C | C | C | S | C |
| blog | S | C | C | S | S | C | S | S | S | - |
| portfolio | S | C | C | S | S | S | S | S | C | - |
| dashboard | S | - | C | - | - | C | C | - | C | - |
| mobile-app | C | S | S | - | C | S | C | - | - | - |

First delivery: `landing` composed in all ten, `shop` and `countdown` composed in the styles marked `C`, everything else a skin. That is 10 landing heroes, 7 shops and 9 countdowns: enough that a person sees a different page for almost every mood and font without a new layout per template.

### Shared renderer pieces

Build these once (`mockui_style_fx.go`), each returning a CSS string; the style recipes call them.

| Piece | Used by | Technique |
| :--- | :--- | :--- |
| `grain(freq, octaves, alpha, rgb)` | editorial, riso, paper-cut, botanical, dark-organic, aurora-glass, wabi-sabi | one `feTurbulence` + `feColorMatrix` SVG data URI; cached per call |
| `hardShadow(n, color)` | neo-brutal, riso, naive-cartoon, memphis | `Npx Npx 0 color`, plus a pressed variant |
| `dotScreen(color, size, stop)` | riso, pop styles | `radial-gradient(circle, color 0 34%, transparent 36%) 0 0/size` |
| `zigzag`, `squiggle`, `checker`, `terrazzo` | memphis, vaporwave, neo-brutal | repeating gradients and 40x14 / 120x120 SVG tiles |
| `gridLines(minor, major)` | blueprint, neo-brutal, swiss | four stacked `linear-gradient`s |
| `sunburst(color, deg)` | art-deco, vaporwave, constructivism | `repeating-conic-gradient` plus a radial mask |
| `glass(tint, blur)` | aurora-glass, y2k-chrome | `backdrop-filter` with a solid `@supports not` fallback |
| `chromeText(stops)` | y2k-chrome | clipped gradient with the horizon band and drop-shadows |
| `scanlines(alpha)` | terminal, dark-neon | `repeating-linear-gradient(180deg, ...)` plus vignette |
| `stepClip`, `notchClip`, `starClip` | art-deco, pixel, neo-brutal, dark-neon | `clip-path: polygon(...)` generators |
| `tornEdge(seed, scale)` | paper-cut, collage | SVG `feTurbulence` + `feDisplacementMap` filter, reused |
| `rotationBank(i)` | festival-poster, collage, neo-brutal | fixed angle list indexed by position, never random |
| token derivation | all | `--line`, `--p-soft`, `--ink-on-*` from the seven colours with `mix`/`readableOn` |

Type scale per style is data, not code: `{display clamp, weight, tracking, line, case, stack}`, emitted as `--t-display`, `--w-display`, `--ls-display`, `--lh-display`, `--tt-display`.
Every animation is emitted inside `@media (prefers-reduced-motion: no-preference)`.

### Test plan

Extend the existing tests (`TestEveryDesignKeepsItsTextReadable`, `TestEveryTemplateSpeaksTheSharedScale`, the `*_samples_test.go` family) so they range over styles.

| Check | How | Pass |
| :--- | :--- | :--- |
| Contrast | For each style, for its default palette and for three sample themes (pastel, saturated, dark), compute from the emitted custom properties the text pairs the recipe lists (Text/Background, Muted/Surface, on-Primary/Primary, each fill's label colour, foil and chrome stops against the ground) | at least 4.5:1, 3:1 only for tokens flagged `display` (24px, or 19px bold) |
| Glass and gradient text | the same, using the darkest and lightest stop under text | the pairs in the aurora and chrome recipes |
| Overflow | render at 320, 390, 768 and 1280 in headless Chromium; assert `documentElement.scrollWidth <= clientWidth`, no clipped `h1` | zero overflow; every decorative absolute element sits inside an `overflow-x: clip` ancestor |
| One primary action | count elements with the primary fill and `.btn` not `.ghost` per screen | at most 1 (a second pill is drawn as the `.link` next-screen, never a second fill) |
| Slop lint on the emitted HTML | an `h2` preceded by a short uppercase element on more than half of sections; `i` or `em` inside an `h1`; `h2` text starting `0\d`; more than one arrow glyph per screen; rotation outside the style's allowance; `text-align:center` on an `h2` outside `art-deco` and `big-type` | none, except where the recipe names it native |
| No network | no `http`, `https`, `//` or `@import` outside `xmlns` and `data:` URIs; no `<img src>` | none |
| No emoji | existing test | none |
| Reduced motion | every `animation` is inside `prefers-reduced-motion: no-preference` or the global kill rule applies | all |
| Determinism | render a style twice | byte-identical (rotations from a bank) |
| Distinct | a look signature per style (ground luminance band, radius, border width, display weight and case, family) | no two styles share a signature |
| Theme respect | with a person's locked theme, each style uses that Primary for the action and still passes contrast | yes |
| Samples | extend the sample tests to write one HTML per style x template into the cache for the owner to look at | files exist; reviewed by eye at 390 and 1280 |

The owner-facing check stays visual: open each sample at 1280 and 390 and look, as was done for the ten proofs.

### Gaps and risks

- Every proof was checked in headless Chromium on Linux with Liberation fonts. Not checked: Safari and Firefox (backdrop-filter, `mask-image`, `clip-path` polygons, `text-box`), macOS and Windows font fallbacks (the `display` stack resolves to Impact there, which is wider than Liberation Sans Bold), a screen reader, forced-colors mode.
- The 22 compact recipes have no proof page yet; their contrast figures are computed, their layouts are not drawn.
- `hay.com` and `muuto.com` loaded behind cookie banners, `vitra.com` and `pixilart.com` sat behind a bot check, `nothing.tech` behind a locale dialog: those references are cited for what is visible, not drawn from.
- `bauhaus` has the weakest live reference (Bauhaus Dessau's site is photo and gradient led); the recipe rests on the typographic canon and the Digital Heroes and PaletteDesk guides.
- The Fable 25 sites are model-made demonstrations (their pages say so), used for their build notes' techniques, not as proof that humans like them.
- The benchmark's dataset, full slop list and the 22 model outputs per job were not read in depth; we did not log in or vote.

## Appendix: where the evidence is

All paths are on the machine that ran this study.

- Benchmark pages as text: `~/.cache/mock-refs/styles/page-{home,gallery,leaderboard,vote,methodology,rubric,dataset,blog}.txt`; job metadata `jobs.json`; measured tokens `tokens.json`; figures `blog-fdb-08-ai-slop-habits.png`, `blog-fdb-13-ai-slop-patterns.png`, `blog-fdb-15-model-quirk-sketches.png`, `blog-fdb-14-model-family-quirks.png`, `blog-fdb-09-example-task.png`, `blog-fdb-07-rubric-wheel.png`; the benchmark's own look `contralabs-*-{d,m}.png`.
- Human golden sites: `<job>-human-{d,m}-view.png` (first viewport), `slice-<job>-{d,m}-NN-Y.png` (scroll slices), `overview-<job>-{d,m}.png` (contact grids). Jobs: bad-move, bandstand, basin, broomwagon, carafe, compadre (single sign-in screen), good-creature, novaraai, off-you-go, ruckus, threatlane, vellum.
- Reference sites, 1280x800 viewport, in `~/.cache/mock-refs/styles/ref/`: `swiss-0` grillitype, `swiss-1` experimentaljetset, `swiss-2` lineto; `neobrutal-0` gumroad, `-1` neobrutalism.dev, `-2` brutalistwebsites; `editorial-0` kinfolk, `-1` dezeen, `-2` monocle; `bauhaus-0` bauhaus-dessau, `-1` memphis-milano, `-2` vitra (bot check); `y2k-0` poolsuite, `-1` nothing.tech (locale dialog), `-2` teenage.engineering; `glass-0` stripe, `-1` linear, `-2` raycast; `bento-0` apple macbook air, `-1` bentogrids, `-2` notion; `neon-0` terminal.shop, `-1` cyberpunk.net (cookie wall), `-2` synthwave.fm; `clay-0` spline, `-1` headspace, `-2` duolingo; `pixel-0` NES.css, `-1` itch.io, `-2` pixilart (bot check).
  `fa-0..4` fable-25 buro, rawmatter, y2k, shell, yamanaka; `fb-0..4` meridian, mycelium, newsincerity, sprite, bindery; `fc-0..4` kiln, keepers, frequency, papermoon, unsaid.
  `ma-0..4` minick swiss-style, neobrutalism, constructivism, anti-design, maximalism; `mb-0..4` big-type, hand-drawn, retro, y2k, retrofuturism; `mc-0..4` collage, riso-print, bento, neumorphism, editorial-design; `md-0..4` flat-design, studio-commerce, 3d-immersive, minimalism, sustainable-web-design.
  `re-0..4` aesop, hay, muuto, kitamura1923, ghostty; `rf-0..4` excalidraw, liquiddeath, framer, are.na, remember.style/vaporwave.
- Technique sources read: `fable-25.netlify.app/<site>/guide/` (buro, rawmatter, y2k, shell, yamanaka, meridian, newsincerity, papermoon, sprite, kiln, frequency, mycelium, keepers; text in `fable/*.txt`), `chrislemke.github.io/website_designs/` (349 aesthetic guides, 40 downloaded to `guides/`), minick.studio/styles, palettedesk.com/en/styles, digitalheroesco.com/styles.
- Proofs: `~/.cache/mock-out/styles/{swiss,neo-brutal,editorial,riso,aurora,terminal,y2k,memphis,deco,blueprint}.html`, their `-1280x800.png`, `-390x844.png`, `-1280-full.png`, `-390-full.png`, `contact-sheet.png`, `mobile-sheet.png`, and `decision-log.tsv`.

## 8. How to add a style (the contract and the checklist)

A style is one file, `internal/ui/mockui_artstyle_<id>.go` (dashes in the id become underscores), that calls `registerStyle`
from `init()`. Nothing else is edited: the catalogue row (id, label, family, ground, tool flag) already exists in
`rolecontext.MockStyleTable`, and the generic tests pick the new style up the moment it registers.

```go
type artStyle struct {
	ID     string                                      // a key of rolecontext.MockStyleTable
	Tokens func(th rolecontext.MockTheme) styleTokens  // the style's palette from the project's seven colours
	CSS    func(c *mockCtx) string                     // the skin, written under @st (the style's scope), all templates
	Heroes map[string]func(c *mockCtx) string          // optional openings: landing, shop, countdown, blog, portfolio, dashboard, mobile-app, game
	Allow  map[slopRule]string                         // slop-lint rules the style breaks on purpose, each with its reason
}
```

What the renderer does: only the **Project colours** design draws a style (Dark and Light stay the house look); a spec
without `style` renders byte for byte as before; a styled page's palette is the style's `Tokens`, so every template follows it;
templates draw their plainest flavour underneath; the CSS lands between `/*flavour:style*/` markers that the shared-scale
tests skip.

Checklist:

1. Read the recipe (sections 4 and 5), the proof page in `~/.cache/mock-out/styles/` and its screenshots.
2. `Tokens`: derive every colour from the theme; use the guard helpers (`holdOn`, `labelOn`, `fill`, `withLight`, `hueShift`) so
   Ink, Muted and every label colour hold 4.5:1 on 12 different palettes. A hue the style defines (a signal red, a gold) goes
   through a guard.
3. `CSS`: skin **every** template the style may draw (landing, shop, countdown, blog, portfolio, game; dashboard and mobile-app
   only when `Tools`). Use the kit (`mockui_artstyle_kit.go`): grain, hard shadows, halftone, hatch, checker, zigzag, squiggle,
   sunburst, scanlines, clip paths, the rotation bank and the brand seed. No network URLs, no images, no emoji; animations only
   inside `prefers-reduced-motion: no-preference`.
4. `Heroes`: replace the opening of landing, shop and countdown at least (the first viewport is what the person judges).
   Keep one `h1` and one primary action.
5. Run `go test ./internal/ui`: `TestEveryStyleIsSafe`, the slop lint and the hero rules run on the new style by themselves.
6. Generate samples (`T12_MOCK_HTML_DIR=... T12_MOCK_STYLE=<id> go test ./internal/ui -run TestWriteStyleSamples`), screenshot
   the first viewport at 1280x800 and 390x844 beside the proof, and iterate until it reads as the style at a glance; then run
   the browser audit (no horizontal overflow, AA contrast, with a negative control).
