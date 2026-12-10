---
name: design-taste
description: Choose a project's look and write it so builders can build it offline: which design system, which already-installed components, the type, space, colour and motion rules, and what makes a page look generated.
---

> **Factory note (written for the Designer and the Engineer).** SOURCE: written for the factory from the `better-interface` skill (and its colour, type, layout, UI and motion parts), the `impeccable` craft floor, the `emil-design-eng` and `apple-design` skills, the turbo-12f design system (https://design.turbo-12f.ggff.net, repository cone-labs/turbo-12f-design) and the shadcn registries named in section 2, whose indexes were read on 2026-12-09. The person's own words about the look always win over this skill. You work with no network: nothing below is installed from a registry; section 2 maps each source to what the starter already holds.

## 1. Choose the design system

Decide in this order and stop at the first that applies.

1. **What the person said.** Colours, fonts, a site or app they like, "calm", "bold". It is binding: keep it and refine only what it leaves open.
2. **A client brand or a named reference.** Take its colours, type, radius and density, and write them as tokens in `index.css`.
3. **The default: the turbo-12f design system.** Obsidian, plum and electric orchid tokens, dark and light; Geist Sans for text and Geist Mono for numbers; `0.625rem` radius; hairlines instead of boxes; one primary action per screen; the racing cues only when they mean something (`kerb`: needs a person now, `racing-line`: progress made, `track-dots`: not reached yet, `chequered`: finished). It fits tools people use daily (dashboards, planners, back offices, mobile apps). For a bakery, a wedding or a shop, keep its structure (spacing, hairlines, type scale) and take the colours from the person.

The delivered project is always built from the starter's Optics components (Base UI and Tailwind). A design system supplies colours, radius, type scale and spacing, not a second component set. Name one source, and a second only if it fixes one clear gap; never three. The sources are: turbo-12f design, the client's brand, Vercel Geist, Optics, shadcn/ui. shadcn/ui is used in its Base UI flavour only, and only as a shape to copy by hand: never its Radix flavour, never `shadcn add`.

## 2. From a need to a source

A registry is a taste source and a pointer to what is installed. It is never a dependency: a builder cannot reach the network, so nothing here is installed from a registry.

| Need | Use (installed) | Taste source (read, never installed) |
| --- | --- | --- |
| Buttons, cards, dialogs, drawers, command menu, toasts, empty state, badges, skeletons | Optics components | `@cone-labs` (turbo-12f design) for tokens and page patterns |
| Dense product UI: status marks, description lists, hotkeys, spare surfaces | Optics `badge`, `kbd`, `empty`, hairline rows | `@sentry` (Scraps, Sentry's design system) |
| App shell, page templates, bottom sheet, composer layouts | `SiteLayout`, Tailwind grid, Optics `drawer` | `@astryx` (Meta's design system, 50+ page templates; it installs as re-exports of its package, so reference only) |
| Text reveal, hero polish, backgrounds | `blur-fade`, `grid-pattern`, `text-animate`, `motion` | `@magicui` (those three came from it) and `@react-bits` (many text, background and cursor effects, most need `gsap`, `three` or `ogl`, which are not installed: borrow the idea, one calm effect, never the dependency) |
| Changing numbers, counters, prices | `@number-flow/react` | `@magicui` number-ticker, `@react-bits` counter |
| Chat, assistant, streaming text, tool calls | Optics plus `@base-ui/react` and `motion` | `@assistant-ui` (thread, composer, message actions, reasoning panel, tool-call card) |
| Sign in, sign up, social buttons, avatar, upload drop zone, infinite list, presence | `react-hook-form`, `input-otp`, `@base-ui/react` field and input | `@supabase` blocks: copy the page structure and the states; the Supabase client is not installed, so build against stand-ins as the `integrations` skill says |
| Rich text | none installed: a `textarea` with a Base UI toolbar, and say so in the brief | `@plate` (toolbar, floating toolbar, block drag, comments); adding an editor means adding it to the starter first |
| Video and audio | a native `<video controls>` with `poster` and a `<track>` for captions | `@videojs` (skins and controls: play, time slider, volume, quality, captions); add to the starter first |
| Date, colour and list fields, comboboxes, keyboard and announcement behaviour | Base UI primitives, `react-day-picker`, `react-hook-form` | `@react-aria` (Adobe's React Spectrum): built on React Aria, not Base UI, so patterns only, never imported |
| Marketing blocks: hero, pricing, navbar, banner, testimonial, footer | Optics and Tailwind, composed by hand | `@creative-tim` (435+ blocks, the Pro ones need a paid key): layout and copy structure only |
| Charts, tables, dates | the `pick-ui-library` list | |

When a need has no installed answer, build it from Base UI and say in the brief what was built by hand, so the owner can add the library to the starter later.

## 3. The taste

**Type.** Two families at most (a sans, plus a mono for numbers people compare); Geist is the default and every font in the catalogue's `fonts` entry ships. A serif heading over a sans body reads as deliberate, two near-identical sans read as a mistake. Scale of 12, 14, 16, 20, 24, 32, 48, 64 px, written in `rem` so the reader's text size holds; body 16 px at line height 1.5 to 1.6 (unitless), headings 1.2, display 1.1; weights 400, 500, 600 (nothing under 400 below 18 px); headings track -0.01 to -0.03em; 60 to 75 characters per line; `text-wrap: balance` on headings and `pretty` on paragraphs, never on `*`; `tabular-nums` on every changing number; no fixed height on anything holding text, so 200% zoom reflows. Sentence case, never letter-spaced capitals.

**Space.** One scale: 4, 8, 12, 16, 24, 32, 48, 72 px. Related things sit close, groups sit far apart, with more space above a heading than below it. Content is centred or full width, never a narrow column on the left. Short pages are not padded to look full.

**Density.** A tool people live in is compact: 48 px rows, 14 px secondary text, tables with hairlines. A page people visit is airy: 72 to 96 px between sections. Tap targets are at least 40 px high on phones. Cards are for things a person acts on or drags; rows and settings are hairlines. No card inside a card.

**Colour.** Roles, not hues: about 60% background, 30% surface and text, 10% accent. One accent. It fills the one primary action, marks the active item and colours links; nothing else. Contrast is measured, never guessed: body text at least 4.5:1 (AA) and 7:1 (AAA) when the palette allows, large text (24 px, or 19 px bold) and every control edge, icon and focus ring at least 3:1. Quiet text that carries information is 4.5:1 too. Status colours (success, warning, danger, info) are for status only and always sit beside a word and an icon. Derive both themes from the same tokens, and retune the accent for each so it keeps its ratio; a dark theme uses an off-black ground and off-white text, never `#000` on `#fff`.

**Look at 375, 768 and 1280 px, light and dark.** Nothing wider than the screen, a visible focus ring on every control, a label on every input.

**States.** Every list has an empty state (one icon, one line, the next step); every fetch has a skeleton and an error that names the way back; a finished action says so.

**Motion.** One moment per page, not an entrance on every section. Under 300 ms; only `transform` and `opacity`; off under `prefers-reduced-motion`. No motion on keyboard actions or on things people repeat all day. Numbers animate with NumberFlow, never by re-rendering text.

**What makes a page look generated.** Avoid, unless the chosen art style (section 4) names it as native: an indigo or purple accent nobody asked for; gradient washes and gradient text; glow, glass blur and drop shadows as decoration; the same card with the same shadow on everything; a row of identical icon, heading and text cards as the page; the "big number, small label" strip on every page; a letter-spaced capital label above every heading; emoji standing in for icons; a coloured stripe down one side of a card; an arrow on every link; two primary buttons; stock phrases ("Unlock the power of", "Seamless"). Use the project's own words from the glossary instead. A style lifts only what its own recipe uses (glow in `terminal` and `dark-neon`, glass in `aurora-glass`, hard shadows in `neo-brutal`, tracked capitals in `art-deco`), and then on one element, not on every section. These stay banned in every style: one italic or serif word inside a headline, a blurred glow with nothing behind it to refract, an arrow on every button, numbered section titles (numbers belong to rows that are data), everything in a card, tilted cards (rotation only on stickers, tags and one emphasised tier where the style is built on it), centred headings (only `art-deco` and `big-type`).

## 4. Art styles

A style draws the mock's Project colours page as a technique, never as a palette: the person's own colours, words and font still lead. It is an optional `style` on the mock; the factory's Dark and Light pages ignore it. Leave it out (the house look) unless one of these applies, deciding in this order and stopping at the first.

1. **The person's words** (or a reference image) name a style: it wins and is locked. Brutalist `neo-brutal`; Swiss, Helvetica `swiss`; Y2K `y2k-chrome`; terminal look, command line `terminal`; glass, frosted, aurora `aurora-glass`; 8-bit `pixel`; Memphis, 80s `memphis`; art deco, Gatsby `art-deco`; blueprint `blueprint`; zine, risograph `riso`; collage `collage`; paper craft `paper-cut`; hand-drawn `hand-drawn`; botanical, earthy `botanical`; clay `clay`; bento `bento`; neon, cyberpunk `dark-neon`; vaporwave `vaporwave`; wabi-sabi, zen `wabi-sabi`; Scandinavian, Nordic `scandi`; magazine, editorial `editorial`; Bauhaus `bauhaus`; isometric `isometric`.
2. **A client brand** the person supplied: leave `style` out unless the brand's own look is in the table; its colours drive the theme.
3. **The subject.** Bakery, cafe, craft: `riso`, `botanical`, `paper-cut`, `hand-drawn`. Fashion, studio, agency: `editorial`, `big-type`, `swiss`. Kids and families: `clay`, `naive-cartoon`, `friendly-chunky`, `paper-cut`. Music, events: `festival-poster`, `memphis`, `vaporwave`, `y2k-chrome`. Wedding, spa, hotel: `editorial`, `art-deco`, `wabi-sabi`, `scandi`. Developer tools, security: `terminal`, `blueprint`, `dark-neon`, `aurora-glass`, `dark-organic`. Fintech, B2B: `swiss`, `bento`, `isometric`, `gradient-mesh`. Games, retro: `pixel`, `y2k-chrome`, `vaporwave`. Outdoors, sustainability: `botanical`, `scandi`, `wabi-sabi`, `dark-organic`. Zines, collectives: `riso`, `collage`, `neo-brutal`. When several fit, take the first whose mood agrees.
4. **The mood**: festive `memphis`, `festival-poster`, `paper-cut`; playful `neo-brutal`, `naive-cartoon`, `clay`, `memphis`; calm `editorial`, `wabi-sabi`, `scandi`, `botanical`, `soft-illustration`; bold `swiss`, `neo-brutal`, `big-type`, `constructivism`; elegant `editorial`, `art-deco`, `dark-organic`, `wabi-sabi`; techy `terminal`, `blueprint`, `aurora-glass`, `bento`, `isometric`; warm `riso`, `botanical`, `paper-cut`, `hand-drawn`, `scandi`; dark `aurora-glass`, `terminal`, `dark-neon`, `art-deco`.
5. **The font breaks a tie**, only among what the mood allows. `serif`: editorial, art-deco, wabi-sabi, botanical, paper-cut. `mono`: terminal, blueprint, pixel. `rounded`: clay, friendly-chunky, naive-cartoon, hand-drawn. `display`: neo-brutal, riso, memphis, festival-poster, constructivism, big-type. `sans`: swiss, bento, scandi, aurora-glass, gradient-mesh.
6. **The template limits it.** `dashboard` and `mobile-app` take only `swiss`, `neo-brutal`, `aurora-glass`, `clay`, `neumorphism`, `bento`, `gradient-mesh`, `isometric`, `terminal`, `blueprint`, `dark-neon`, `dark-organic`; a tool people use daily keeps the house look unless they asked.
7. **The ground must agree.** A dark-ground style needs a theme background darker than 0.2 relative luminance, a light-ground style lighter than 0.6. Dark ground: `festival-poster`, `aurora-glass`, `terminal`, `y2k-chrome`, `vaporwave`, `pixel`, `dark-neon`, `art-deco`, `dark-organic`. Either: `swiss`, `neo-brutal`, `bento`, `blueprint`. Light ground: all the rest. When a locked theme disagrees, take the next style in the mood row.

| Id | What it is | Suits |
| --- | --- | --- |
| `swiss` | exposed 12-column grid, huge tight lowercase grotesk, one signal red, no radius | tools, agencies, tables |
| `editorial` | warm paper, big light serif with staggered lines, hairline catalogue, drop cap | magazines, studios, weddings |
| `big-type` | one sentence at billboard scale, no pictures, one accent word | statements, launches |
| `festival-poster` | heavy uppercase on near-black, two saturated colours, tilted tickets | events, music |
| `neo-brutal` | 3px black outlines, hard offset shadows, flat clashing fills | playful products, zines |
| `memphis` | cream ground, terrazzo and squiggles, four loud hues | festive, kids |
| `bauhaus` | circle, triangle, square, primary colours, strict modules | design schools, studios |
| `constructivism` | diagonal beam, red and black, condensed uppercase | campaigns, bold launches |
| `naive-cartoon` | thick-inked cartoon scenery, plum on cream, hard shadows | families, board games |
| `friendly-chunky` | rounded display type, yellow and navy, tall radii, pills | consumer services |
| `riso` | two or three spot inks overprinting, halftone, paper grain | bakeries, zines, prints |
| `collage` | torn paper, tape, polaroids at angles | scrapbooks, collectives |
| `paper-cut` | layered cut paper in warm hues, torn edges | children, storytelling |
| `hand-drawn` | wobbly underlines, marker highlights, dashed borders | sketchy tools, workshops |
| `botanical` | cream paper, forest and terracotta, wobbly plants, serif | gardens, food, wellness |
| `aurora-glass` | night-sky ribbons, saturated spheres, frosted dark glass | developer tools, AI |
| `clay` | inflated soft-3D shapes, pastel violet, rounded type | wellness and kids' apps |
| `neumorphism` | one base colour, paired light and dark shadows | a focused control screen |
| `bento` | rounded tiles of unequal size, one fact each | product pages, dashboards |
| `gradient-mesh` | light ground, soft colour mesh behind a clean headline | SaaS, fintech |
| `isometric` | 30-degree outlined blocks in two greens | B2B portals, onboarding |
| `terminal` | phosphor green on black, mono everywhere, prompt lines | developer tools, dashboards |
| `y2k-chrome` | navy dither, chrome headline, aqua jelly buttons | nostalgic launches |
| `vaporwave` | pink, teal and violet dusk, checker floor | music, retro shops |
| `pixel` | chunky pixels, tight game palette, stepped borders | games |
| `blueprint` | cobalt drawing sheet, white linework, title block, one orange note | hardware, engineering |
| `dark-neon` | near-black, cyan and magenta glow, clipped corners, HUD | gaming, security |
| `art-deco` | warm black and gold foil, sunburst, double borders, symmetry | hotels, galas |
| `wabi-sabi` | washi paper, ink greys, huge margins, one season colour | ceramics, tea, retreats |
| `scandi` | warm white, sage and oak, soft radii, calm product grids | homeware, furniture |
| `dark-organic` | olive and charcoal, soft blobs, grain, one lime action | security, sustainability |
| `soft-illustration` | cream and navy panels, warm line-art figures, light headline | clinics, care |

## 5. Put the decision in the brief

Write it into the `design` text so a builder who has never seen the conversation can act on it offline: a `## Design direction` section of at most 900 characters, one short line each.

- `System:` the one or two sources and why, in a sentence from the person's words.
- `Type:` the families and the sizes of body and headings.
- `Style:` the art style, when the mock has one, and why in the person's words or the subject.
- `Colour:` background, surface, text, muted and accent as hex values, each text colour with its ratio on its ground, light and dark.
- `Shape:` radius, spacing steps, hairlines or cards.
- `Use:` the installed Optics components, effects and libraries the screens need, by name.
- `By hand:` anything the table says is not installed.

Those lines replace "make it modern". Never repeat what the person's look already says; add only what a builder would otherwise guess.
