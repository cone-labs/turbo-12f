# Site templates: portfolio

The portfolio family (`rolecontext.TemplatePortfolio`) is drawn from real pages, in three looks. The choice is in
`internal/ui/mockui_site_portfolio.go` (`siteForPortfolio`); the pages are listed in `scripts/site-snapshot/templates.json`
(ids `portfolio-*`). The drawn renderer (`mockui_content_portfolio.go`) is still there for the owner's cutover; no portfolio
screen reaches it any more (see "Gaps").

## The nine templates

A look has three pages: an **index** (the work as a grid or a list), a **case** (one piece in full) and an **about** page
(who, how to reach them; also the contact and form screens).

| Look | Source (a page of the mirror in `~/Projects/web-mirror-studio/sites`) | Used for |
| :--- | :--- | :--- |
| studio | `www.pentagram.com` `/work`, `www.pentagram.com__project` `/work/kyong-park-prize` | moods bold, playful, festive and anything not named below. Loud white page, one title, a grid of 3:2 tiles (a small one beside a wide one, then rows of three), a black foot with the brand name set as one line the width of the page. |
| calm | `samuelkraft.com` `/`, `samuelkraft.com__project` `/project/bitrefill` | moods calm, elegant, warm. One narrow column: round portrait, name, two lines of bio, a row of links, pictures with a title and a line under each, a short list of writing with years. |
| web | `layout-2554f9.webflow.io` `/projects`, `layout-2554f9.webflow.io__project` `/project/syntax-co` | moods techy, dark. Condensed capitals, a two-column grid of square tiles, a ticker strip and a closing call to action; the case has the three-fact header (client, date, category) and a related-work list. |

| Template | Page | What it is |
| :--- | :--- | :--- |
| `portfolio-studio-index` | Pentagram work index | title, a line under it, the first two rows of the grid (2 + 6 = 8 tiles), "Load more", the foot (enquiries, about, giant brand name, links). |
| `portfolio-studio-about` | the same page | the same title and foot with the grid cut out; the foot is the content: news items with a tile, enquiries, open positions, about. |
| `portfolio-studio-case` | Pentagram project page | title, lede, tags, hero tile, quotes between 2-up and full-width tiles, the next project, the foot. |
| `portfolio-calm-index` | Samuel Kraft home | six project cards (two dark cards with an icon, four picture cards), the writing list with years. |
| `portfolio-calm-about` | the same page | the bio block and the writing list only (the projects cut out). |
| `portfolio-calm-case` | Samuel Kraft project page | title, meta line, lede, three wide pictures, a short column of captioned pictures, links. |
| `portfolio-web-index` | the template's projects page | six project tiles, ticker strip, closing call to action. |
| `portfolio-web-about` | the same page | the title and the closing call to action (the grid cut out): the contact page. |
| `portfolio-web-case` | the template's project page | huge title, three facts, 2-up tiles, two sections of text with lists, a wide tile, related work, the closing band. |

`j-alicia-long.github.io` is a to-do app, not a portfolio; it is not used here.

## Selection (`siteForPortfolio`)

1. **Look** by `Mood`, the same split the drawn flavour makes: calm, elegant, warm give the calm look; techy and dark the
   web look; everything else (bold, playful, festive, none) the studio look.
2. **Page** by the screen: `layoutOf` says detail (a screen named `case-study`, `profile`, `article`, `layout: detail`) is the case;
   a form, or a screen named for the person (about, bio, team, studio, story, contact, hire, press, news, writing, posts,
   journal, notes, awards, clients, services, cv, experience, approach, process) is the about page; every other screen is the
   index. A calendar, board, chart, cart, feed or settings screen (a portfolio hardly has one) is the index of work, never the
   generic app page.
3. **Device** does not change the template: all three are responsive; tablet and mobile are the same page at their width.

## What was done to the pages

Flags in `templates.json`: `--drop` the hidden mobile menu, screen-reader text, the floating filter pill, hover-only tags,
a fifth header link, grid rows past the second, the sign-up badge; `--roles` so a card's title and description are different
roles (the tool guessed by length and paired a title with another project's text), the person's name is the brand, the
footer links are navigation (every screen of the spec can be reached); `--lens` so a one-word title takes the project's
headline; `--split-groups` so a title and its category are two texts; `--flatten` so a bio cut by inline links is one text;
`--tiles` for pictures drawn as backgrounds and video frames; `--wordmarks` for the giant footer logo; `--still` for pages
that fade in (a mock is screenshotted at once); `--css` for text that must stay white on a deep shade of the brand colour on a
dark project, for secondary text (the page's grey, 3.3 to 4.4:1, becomes the project's own `--mk-muted`) and for headings that
may break an unbreakable word; `--scrub` so no hidden text, caption, title attribute or address of the source page stays in
the file (`TestPortfolioTemplatesKeepNoWordOfTheirSource` holds the embedded files to it without naming any word).

`snapshot.mjs` gained these flags (all off by default; cloudflare, vercel and tines were rebuilt and differ only by capture
noise): `--roles --lens --tiles --wordmarks --flatten --split-groups --fluid-tiles --still --css --scrub`. One change is
not behind a flag: a `data-*` attribute that holds an address (a lazy-loader's image URL) is removed.

## Looked at

Rendered with `TestWriteSitePortfolioSamples` (`T12_MOCK_HTML_DIR`) from the four portfolio samples (calm, studio, tech, florist)
each with an about and a contact screen, in the sample's own palette, a light one, a dark one and one with a grey primary,
plus the worst case (87-letter word) in each look; screenshots at 1280, 768 and 390 wide. In a browser: no horizontal
overflow in 72 pages x 3 widths; every text at least 4.5:1 (3:1 from 24 px) in those 72 pages (an automatic audit of the
rendered colours; the contact screen is the about page again and is not counted twice).

## Gaps

- **No form fields.** The mirrors hold no contact page. A form or contact screen is the look's about page: a headline, the
  words, the call to action and the links; the screen's fields (name, email, message) become text, not inputs.
- **Facts.** The studio and calm pages have no table of facts (role, team, timeline, result); the facts show as quotes
  (studio), captions and links (calm) or the three-fact header and the headings (web).
- **Navigation.** The studio and web pages have 4 links in the header and 7 to 8 in the foot, the calm page a row of 4 under
  the bio: with more screens than links the last screens are reachable from the viewer's switch only; with fewer, the menu
  repeats names.
- **Words.** Without the Copywriter's lists the web case repeats one sentence under its headings; the studio grid has eight tiles
  and the calm list six, so a spec with fewer pieces repeats titles and one with more shows the first ones.
- **The next-project band** of the studio case takes a fact's label as its heading.
- **The studio about page** is short (title, lede, foot): that is the real page without its grid.
- **The web foot's badge** is a rotated tile (the source's spinning logo, stopped).
