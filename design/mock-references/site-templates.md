# Site templates

A mock page can be a real website, taken as it is drawn and made the project's own: its layout, type, spacing, borders and
shadows stay; its colours, words and images change. This replaces drawing a look from measurements (the notes next to this
one), which scored 10 to 80 % against the sites it copied. Decision (2026-12-13, the owner): the factory takes other
sites as templates and redesigns them a little (colours, text, borders); it does not draw its own imitation.

## How a page becomes a template

`scripts/site-snapshot/snapshot.mjs` reads one page of a Web Mirror Studio mirror in a headless browser and writes three
files into `internal/ui/sitetemplates/`:

| File | What it holds |
| :--- | :--- |
| `<id>.html.gz` | One page: the CSS that matches this page, fonts the page draws (as data URIs), no script, no network. |
| `<id>.slots.json` | Every piece of text: `i` (its slot), `role`, the original `text`, `g` (the group it is cut over), `nav` (which navigation link). |
| `<id>.palette.json` | The colours the page was built from, for the person reviewing the template. |

What the tool changes on the way:

- **Colours** are written onto `--mk-bg --mk-surface --mk-text --mk-primary --mk-secondary --mk-accent --mk-on-primary`.
  A neutral becomes a mix of `--mk-bg` and `--mk-text` at the same lightness step; a colour near the page's main brand
  colour becomes `--mk-primary` (or a lighter or darker `oklch(from …)` of it); a colour that belongs to neither (status red,
  a decorative hue) is kept. Light and dark projects therefore both work on one template.
- **Text** becomes `{{sN}}` slots with a role: `brand title lede display heading para eyebrow cta nav footer wordmark text`.
  The brand link is rewritten to the brand name; a logo wall becomes a row of wordmark slots.
- **Images** become tiles in the project's colours (`.mk-ph`, `img[data-mk]`); big illustrations and videos become tiles;
  canvases are left empty; small icons stay.
- **Dropped:** scripts, trackers, iframes, dev overlays, cookie banners, every `href` (they become `#`).
- `--sections N` keeps the first N sections, the closing band and a short footer, because a page has far more text than a
  project has to say. `--no-scripts` reads the server-rendered page for sites whose own scripts redirect or blank it.

## How a spec uses one

`siteTemplateFor` (in `internal/ui/mockui_site.go`) asks the family: `siteForLanding`, `siteForDashboard`, … one small file
each. `siteDoc` fills the slots from the screen being shown (headline to the title, tagline to the lede, items to the
headings and paragraphs, screen names to the navigation, the brand to the brand), puts the project's colours on the
variables, and adds the comment layer. Every navigation link carries `data-screen`, so the viewer's screen switch works.
A family with no template for a spec falls back to the drawn flavours, so the two can live side by side while templates
are added.

## Adding a template

1. Mirror the site (`node src/cli.js capture <url>`), serve it (`node src/cli.js serve sites/<host> --port 4201`).
2. `node scripts/site-snapshot/snapshot.mjs http://127.0.0.1:4201/<page> internal/ui/sitetemplates --name <id> --sections 3`
   (`WMS_DIR` names the web-mirror-studio checkout; `npm install` once in `scripts/site-snapshot`).
3. Look at it at 1280 and 390 wide, in the project's colours and in a dark one. Fix what the tool cannot: `--drop` takes
   CSS selectors for things to remove.
4. Name it in the family's `siteFor…` function, and add a sample spec to that family's test.

Limits, so nobody is surprised: a template's own scripts are gone, so menus do not open and sliders do not slide; fonts
are embedded up to 250 KB a page, past that the fallback face draws; the words are the screen's, so a page with many
sections repeats them (a model-written copy per slot is the next step, not done).
