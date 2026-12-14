# Site templates: blog

The blog family (`rolecontext.TemplateBlog`) is drawn from three real pages, one for each look the drawn flavours had, each in
two page types: an index (a list of posts) and an article. `siteForBlog` (`internal/ui/mockui_site_blog.go`) chooses; the
drawn renderer (`mockui_content*.go`) stays as the fallback and for the cutover the owner does later.

## The six templates

| Id | Source page | Used for |
| :--- | :--- | :--- |
| `blog-paper-index` | Anthropic Engineering index (`/engineering`): a statement, a featured post with a carousel frame, a filter row, twelve square plates | mood `warm`, `calm`, `festive`, `bold`, anything else (the drawn `paper` flavour); a list of posts |
| `blog-paper-article` | Anthropic article (`/research/building-effective-agents`): sticky contents bar, centred title, cover, 720 px serif column, side facts, related card, closing band | the same looks; an article, a form or a settings screen |
| `blog-dark-index` | Linear Now (`/now`): title, tab row, two grids of six cards with hairline gutters, an archive list | mood `techy`, `dark` (the drawn `linear` flavour); a list of posts |
| `blog-dark-article` | Linear article (`/now/five-principles-working-with-loops`): breadcrumb, centred title, cover, narrow column with sub-headings | the same looks; an article |
| `blog-card-index` | Maggie Appleton essays (`/essays`): large serif title, subtitle, masonry of bordered cards | mood `elegant` (the drawn `card` flavour); a list of posts |
| `blog-card-article` | Maggie Appleton essay (`/ai-enlightenment`): growth-stage tag, large serif title, subtitle, tags row, assumed-audience box, prose with a link card and quote cards | the same look; an article |

## Selection (`siteForBlog`)

- **Look** is `blogFlavour(spec.Mood)`, the drawn flavours' own choice: `techy`/`dark` are dark, `elegant` is card, every other
  mood is paper. Colours do not choose: a dark palette on the paper page is a dark paper page.
- **Page** is `layoutOf(screen)`: `detail` (a screen named or id'd article, post, entry, essay ...), `form` and `settings` are
  article pages (the drawn blog had no form or settings page, so an About or Subscribe screen reads as text); every other
  layout, `list` first, is an index page.
- The device does not choose: all three pages are responsive (checked at 1280, 768 and 390).
- There is no layout of the family left to the drawn renderer.

## Flags and what they fix (`scripts/site-snapshot/templates.json`)

Existing flags: `--keep 0,1,2` (paper index: statement, featured, grid; not the "other teams" strip), `--drop` to cut long pages
(twelve cards, a 30-block article body, the related-articles illustration, heading anchor icons, mentions), `--font-budget`
and `--font-skip italic` (the paper pages need both the sans and the serif face, 287 KB; the italics are not drawn).

New, additive flags in `snapshot.mjs` (a build without them is what it was: `vercel` was rebuilt and its page and slots are identical; `cloudflare` differs from run to run by itself, its hero is live):

| Flag | Why the blogs needed it |
| :--- | :--- |
| `--unwrap "sel"` | An article paragraph with links, bold words and notes was a dozen text nodes, each filled with unrelated words. Unwrapped, a paragraph is one text. |
| `--nav-text "sel"` | The paper bar and the card footer are buttons and plain links; they become navigation (`data-nav`) so every screen (up to six) has a link on the page, and `--nav` wins over the `footer` role. |
| `--group "sel"` | A Linear card is one link holding title, description and byline: one group, so the description was cut over all three boxes. Each now holds its own text. |
| `--para "sel"` | A body paragraph shorter than 70 characters was read as a label and got "Field report". With `--para` it takes the Copywriter's lines. |
| `--animate` | The snapshot pauses animations while it measures and that rule stayed in the page, so every `opacity:0` entrance (Maggie Appleton: the whole page) never ran and the template was blank. Needs the page's own CSS animations (all under 0.3 s). |
| `--css "rules"` | What the page's scripts did: the masonry became CSS columns (a 3-column DOM at snapshot width), the tab row scrolls, long names are cut with an ellipsis, text that the original paints too pale (2.5 to 3.5 : 1) uses `--mk-muted`, an unbreakable word wraps. |
| `--scrub` | Removes every word that is not a slot: hidden text, svg titles, `aria-label`/`title`/`alt`, unused logo sprites. Before it, article titles and customers' logos were in the committed file. |
| `--rename "re=>word"` | The site's own name in class names, font families and variables (`anthropicSans`, `--color-<site>-plan`). |
| `--forbid` | (existing) every build refuses a page that still holds the source's name or an author. |

`TestBlogTemplatesCarryNoWordOfTheirSources` fails if a rebuild without `--scrub`/`--forbid` lets a name through.

## Looked at

Rendered through `renderMockUI` (samples from `mockui_content_samples_test.go`: Flour and Finch, Lantern Engineering, Slow
Garden, plus the worst case of each) at 1280, 768 and 390 wide, in the sample's colours, a dark palette, a grey primary, a vivid
palette and a grey primary on dark, with and without the Copywriter's lists; compared against the source pages. Text contrast
and horizontal overflow were measured on 210 renders (the with-lists half of the samples, all devices): no overflow; no text under 4.5 : 1 except a few that sit at 4.4 to 4.5 (the project's grey primary as the brand name,
the original's own muted greys). Pale text the originals paint at 2.5 to 3.5 : 1 was moved to `--mk-muted` with `--css`.
Screenshots: `/tmp/site-blog/final/`.

## Known gaps

- **Images are tiles.** Covers, plates and link cards are gradient tiles in the project's colours, as for every template.
- **Linear's face is not embedded.** Inter Variable is 352 KB; the dark pages draw in the system sans. Proportions follow the
  original closely but not letter for letter.
- **A statement is one headline.** The paper index's four-line statement takes the screen's headline, so it is shorter than the
  original; the featured post and its blurb repeat the first item.
- **Navigation on a phone.** The paper and dark bars collapse as on the real sites; their menus need script, so on a phone the
  links that remain (a filter pill, "Read more", the footer on the card look) are what switches screens; a screen selector in the viewer is the other way.
- **Words are filled by length.** Without the Copywriter's lists an article repeats the screen's few paragraphs; with them every
  paragraph is a different text until the list runs out (12 to 15 in the samples, whose list has twelve lines). The side facts of
  the paper article and the byline boxes take labels; the "12 / 48" style values come from the Copywriter's `values`.
- **Drop caps, footnotes, code blocks and link-preview figures were cut or flattened** (`--unwrap`, `--drop`), so the card article
  has quote cards and a link card but no drop cap and no footnote marks.
- **No scroll or carousel behaviour.** Carousels show their first slide; the sticky contents bar of the paper article stays at the top.
- **Page weight.** The paper pair is 310 KB gzipped each (two embedded faces, 287 KB), the card pair 237 KB, the dark pair 18 KB.
