---
name: design-taste
description: Choose a project's look and write it so builders can build it offline: which design system, which already-installed components, the type, space, colour and motion rules, and what makes a page look generated.
---

> **Factory note (written for the Designer and the Engineer).** SOURCE: written for the factory from the `better-interface` skill (and its colour, type, layout, UI and motion parts), the `impeccable` craft floor, the `emil-design-eng` and `apple-design` skills, the turbo-12f design system (https://design.turbo-12f.ggff.net, repository cone-labs/turbo-12f-design) and the shadcn registries named in section 2, whose indexes were read on 2026-12-09, and Taste Skill 2.5.1 (Leon Lin, MIT, github.com/Leonxlnx/taste-skill) for the words and first-screen rules in section 3. The person's own words about the look always win over this skill. You work with no network: nothing below is installed from a registry; section 2 maps each source to what the starter already holds.

## 1. Choose the design system

Decide in this order and stop at the first that applies.

1. **What the person said.** Colours, fonts, a site or app they like, "calm", "bold". It is binding: keep it and refine only what it leaves open.
2. **A client brand or a named reference.** Take its colours, type, radius and density, and write them as tokens in `index.css`.
3. **An expressive project: a game, an event, a festive or seasonal site, a toy.** The look is the art, not a design system. Optics still supplies the controls (buttons, dialogs), but the scene, the characters, the background and the title are drawn by hand in SVG, canvas or CSS, and the brief's `Art:` line names them. Set the title in an installed display face (Fraunces or Playfair Display in every starter; Pacifico, Great Vibes, Caveat and Dancing Script only in the web starter), the rest in the sans. The main screen is the scene with the controls on it, never a centred card on a plain page.
4. **The default: the turbo-12f design system.** Obsidian, plum and electric orchid tokens, dark and light; Geist Sans for text and Geist Mono for numbers; `0.625rem` radius; hairlines instead of boxes; one primary action per screen; the racing cues only when they mean something (`kerb`: needs a person now, `racing-line`: progress made, `track-dots`: not reached yet, `chequered`: finished). It fits tools people use daily (dashboards, planners, back offices, mobile apps). For a bakery, a wedding or a shop, keep its structure (spacing, hairlines, type scale) and take the colours from the person.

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

**Words.** Write the copy before the layout, from the facts the person gave; never invent a detail to look specific (a batch number, "6:12 a.m.", "38% fewer", "10,000+ teams", a testimonial with a number and a punchline). Pick one voice for this client from who buys and what it costs, and keep it: not the voice every model has (warm, wry, a little literary, a dry joke closing each paragraph). Headings are a name with a claim, a verb and its object, or a plain sentence, never two fragments ("Twelve rooms. Three ways to stay.") or a number pair. Let sections differ in length: leave out what has nothing true to say. Names fit the project's town and trade, never Priya, Okafor, Fieldnote or Acme. Say a limit once (what it does not do, when it is closed); a page that calls itself honest, calm or quiet is not.

**First screen and sections.** The first screen says what is sold and to whom, with one hard fact (a price, an hour, a count), and holds its one main action inside it. Every section has one idea and its heading first. Everything sits on the same content edges or the grid's columns; nothing is pushed to one side or scrolls sideways.

**What makes a page look generated.** Avoid: an indigo or purple accent nobody asked for; gradient washes and gradient text; glow, glass blur and drop shadows as decoration; the same card with the same shadow on everything; a row of identical icon, heading and text cards as the page; the "big number, small label" strip on every page; a letter-spaced capital label above every heading; emoji standing in for icons; a coloured stripe down one side of a card; an arrow on every link; two primary buttons; stock phrases ("Unlock the power of", "Seamless", "Whether you're A or B", "Say goodbye to"); "not X but Y" and its substitutes; "No X. No Y."; em dashes in body text; testimonials that are always three small stories; "Most popular" on the middle plan; the same eyebrow, heading, lede and three cards in every section; a footer sign-off joke. Use the project's own words from the glossary instead.

## 4. Put the decision in the brief

Write it into the `design` text so a builder who has never seen the conversation can act on it offline: a `## Design direction` section of at most 1200 characters, one labelled line each. The factory refuses a UI project without these lines, and the release reviewer holds the built screens to them.

- `Direction:` the look in one specific sentence, from the person's words, and the one or two sources.
- `Palette:` background, surface, text, muted and accent as hex values, each text colour with its ratio on its ground, light and dark.
- `Typography:` the families and the sizes of body and headings.
- `Composition:` radius, spacing steps, hairlines or cards, the installed Optics components, effects and libraries the screens need, and what is built by hand.
- `Art:` the scene, characters, title treatment and the one moment of motion, or for a tool what little it has.
- `Screens:` one line per screen id: its layout, what sits at the top, the words it shows.

Those lines replace "make it modern". Never repeat what the person's look already says; add only what a builder would otherwise guess.
