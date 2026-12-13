# Site templates

A mock page is a real website, taken as it is drawn and made the project's own: its layout, type, spacing, borders and
shadows stay; its colours, words and images change. This replaces drawing a look from measurements (the notes next to this
one), which scored 10 to 80 % against the sites it copied. Decision (2026-12-13, the owner): the factory takes other
sites as templates and redesigns them a little (colours, text, borders); it does not draw its own imitation.

## How a page becomes a template

`scripts/site-snapshot/snapshot.mjs` reads one page of a Web Mirror Studio mirror in a headless browser and writes three
files into `internal/ui/sitetemplates/`:

| File | What it holds |
| :--- | :--- |
| `<id>.html.gz` | One page: the CSS that matches this page, fonts the page draws (as data URIs), no script, no network. |
| `<id>.slots.json` | Every piece of text as `i` (its slot), `role`, `len` (how long the original was; the original is not kept), `g` (the group it is cut over), `nav` (which navigation link). |
| `<id>.palette.json` | The colours the page was built from, for the person reviewing the template. |

What the tool changes on the way:

- **Colours** are written onto `--mk-bg --mk-surface --mk-text --mk-primary --mk-secondary --mk-accent --mk-on-primary`.
  A neutral becomes a mix of `--mk-bg` and `--mk-text` at the same lightness step; a strong mid-tone brand colour becomes
  `--mk-primary`, a tint or a deep shade of it keeps its lightness and takes the project's hue
  (`oklch(from var(--mk-primary) …)`); a colour that belongs to neither (status red, a decorative hue) is kept. Light and
  dark projects therefore both work on one template.
- **Text** becomes `{{sN}}` slots with a role: `brand title lede display heading para eyebrow cta nav footer wordmark value text`.
  The brand link is rewritten to the brand name; a logo wall becomes a row of wordmark slots; figures are `value`.
- **Images** become tiles in the project's colours (`.mk-ph`, `img[data-mk]`); big illustrations and videos become tiles;
  canvases are left empty; small icons stay.
- **Dropped:** scripts, trackers, iframes, dev overlays, cookie banners, every `href` (they become `#`), inline opacity
  that a scroll-reveal script left at 0.

Common options: `--sections N` keeps the first N sections, the closing band and a short footer; `--keep 0,3,-1` names the
sections (`--list` prints them); `--no-scripts` reads the server-rendered page for sites whose own scripts redirect or blank it;
`--drop "sel,sel"` removes elements; `--forbid "word,word"` refuses to write a page that still holds a word (use it for the
site's own name and for anything taken from a signed-in account); `--rename "regex=>word"` renames the site's name inside class
names and variables; `--scrub` removes every word that is not a slot (hidden text, svg titles, aria-labels, logo sprites);
`--stay-bottom` stops the scroll pass at the bottom, for pages whose reveal resets when scrolled back. The page's own CSS
animations play (the tool pauses them only while it measures; `--pause` keeps that rule in the output).

Each family needed more options (app shells, rows of data, a live clock, grids a script laid out, hydrated shops). They are
listed with the pages that use them in the family notes, and every one is off unless a manifest entry names it:

| Family | Note | Templates |
| :--- | :--- | :--- |
| Landing | this note | `cloudflare`, `vercel`, `tines` |
| Dashboard | `site-templates-dashboard.md` | `dash-*` (OpenTodo, FlyBudget, the factory's own UI, Vercel and Neon dashboards) |
| Phone app | `site-templates-mobile.md` | `app-*` (OpenTodo, desktop and 390 px) |
| Shop | `site-templates-shop.md` | `shop-volare-*`, `shop-horizon-*` |
| Countdown | `site-templates-countdown.md` | `countdown-aisle-*`, `countdown-config-*` |
| Blog | `site-templates-blog.md` | `blog-paper-*`, `blog-dark-*`, `blog-card-*` |
| Portfolio | `site-templates-portfolio.md` | `portfolio-studio-*`, `portfolio-calm-*`, `portfolio-web-*` |

`--scrub` is one flag for everything of the original page that is not a slot: loose and hidden text, svg titles, labels, alt and
title, `value` and `name`, ids with long numbers, `data-*` values, attributes that hold an original text, a path, a URL or a
platform's key, class names made of an original text, unused logo sprites. What the tool keeps on purpose (`--literal`, a clock's
labels, `--set` and `--replace` text, `{{tokens}}`) stays, and so does an attribute the page's own CSS selects on (it is emptied
unless a selector names its value). The build fails when an original text is left, and `--forbid` adds names to refuse. `--role
"css=>role||css=>role"` forces the role of the text inside an element; the first matching rule wins, it beats the tool's guess but not
a numbered screen link, and `css=>title:first` applies it to the first match only.

`scripts/site-snapshot/templates/*.json` lists every template, one file per family (an array of entries, or
`{ presets, templates }`: id, mirror folder, path, options; a `@name` option expands a preset). `node build.mjs [id…]` serves
each mirror and rebuilds them. Add an entry to the family's file and nowhere else. An entry with `url` takes a running app
instead of a mirror (the factory's own UI).

## How a spec uses one

`siteTemplateFor(spec, screen)` (in `internal/ui/mockui_site.go`) asks the family: `siteForLanding`, `siteForDashboard`, …
one small file each, and may choose a different template for each screen, by its layout. `siteDoc` fills the slots from the
screen being shown, puts the project's colours on the variables, and adds the comment layer. Every navigation link carries
`data-screen`, so the viewer's screen switch works. Two things are still drawn by Go code, because no website page exists for
them: the `game` template, and the calm (smooth) landing, whose reference page is empty without its scroll scripts
(`TestOnlyTheCalmLandingIsDrawnAndEveryOtherFlavourIsAWebsitePage` keeps that list honest).

**The words.** A page has far more text boxes than a screen has words. The screen's own words (headline, tagline, items,
button) go to the boxes they belong to, in order. The Copywriter, a pass after the Designer
(`internal/roles/context/copywriter.go`, `assets/prompts/copywriter.md`), writes six lists for each screen: `headings`,
`lines`, `labels`, `actions`, `names`, `values`. Every other box takes the unused entry nearest its original in length
(`internal/ui/mockui_site_copy.go`). The Context creator never sees the lists. When the pass fails the mock has none and a
long page repeats the screen's words; nothing else breaks.

## Adding a template

1. Add an entry to the family's file in `templates/`; `npm install` once in `scripts/site-snapshot`; `node build.mjs <id>`.
   (`WMS_DIR` names the web-mirror-studio checkout whose `sites/<host>` folders are the mirrors.)
2. Look at it at 1280, 768 and 390 wide, in the project's colours, in a dark palette and with a grey primary. Fix what the
   tool cannot with `--drop`, `--keep` and `--no-scripts`.
3. Choose it in the family's `siteFor…` function and add a sample spec to that family's test.

## A page behind a sign-in

The tool cannot sign in. Run its page function in a browser that is, then build offline:

1. `node scripts/site-snapshot/snapshot.mjs --print-extract` prints the page function.
2. In the signed-in tab, scroll through the page, then run that function with
   `{ drop: "", sections: 0, keep: [], list: false }` and save what it returns as JSON.
3. `node scripts/site-snapshot/snapshot.mjs --raw file.json - internal/ui/sitetemplates --name <id> --forbid "<names from the account>"`.

The build refuses to write the page while an account name is on it, and the slot file keeps only lengths, so none of the
page's words reach the repository.

Limits: a template's own scripts are gone, so menus do not open and sliders do not slide; fonts are embedded up to 250 KB a
page, past that the fallback face draws; charts drawn as big images become tiles.
