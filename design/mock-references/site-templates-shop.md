# Shop site templates

Family `rolecontext.TemplateEcommerce`, chosen in `internal/ui/mockui_site_shop.go` (`siteForShop`). Sources are the mirrors
of two Shopify stores in `~/Projects/web-mirror-studio/sites`: Volare Bread (a warm typewriter store) and the Shopify
Horizon demo store (a clean one). No cart or checkout page is mirrored in either.

| Template | Page it is cut from | Used for |
| :--- | :--- | :--- |
| `shop-volare-shelf` | `volarebread.com__shelf` `/collections/sourdough-breads`, first 8 cards | list with 5 to 8 priced items |
| `shop-volare-shelf4` | same page, first 4 cards | list with up to 4 priced items; every cart |
| `shop-volare-product` | `volarebread.com__product`, sections 0, 1, 3 | detail with a price |
| `shop-volare-info` | same page, sections 1, 2, 4 (text blocks) | list or detail that sells nothing, settings, calendar, board, chart |
| `shop-volare-form` | `volarebread.com__shelf`, the wholesale-enquiry slide-over shown as the page | form |
| `shop-horizon-shelf` / `-shelf4` | `theme-horizon-demo.myshopify.com__shelf` `/collections/all`, first 8 / 4 cards | as Volare |
| `shop-horizon-product` | `theme-horizon-demo.myshopify.com` `/products/michael-shaggy-wool-cardigan-324-1` | detail with a price |
| `shop-horizon-info` | Horizon home page, hero only | everything that sells nothing, and forms |

## Selection (`siteForShop`)

- Look: `shopFlavourOf` as the drawn shop chose it. warm, festive, playful, elegant: Volare. Every other mood, and a dark
  ground with no mood: Horizon (it also stands in for the calm Craft theme, which has no mirror).
- Page: `layoutOf(screen)`. cart: shelf4. list: shelf (5 to 8 items) or shelf4 (4 or fewer) when an item has a price, else
  info. detail: product when an item has a price ("$28 was $34" counts), else info. form: Volare form, Horizon info. All other
  layouts: info. The device does not change the choice; the pages are responsive.

## Flags (see `scripts/site-snapshot/templates.json`)

Existing: `--keep`, `--drop`. Added, all additive and off by default:

- `--rehost host`: the mirrors link their CSS as `//host/...`, which makes the sheet cross-origin so its rules cannot be read
  (the page came out unstyled). The document is served with those links made local.
- `--role "sel=>role||sel=>role"`: forces a text role (Volare sets product names in small capitals, which read as eyebrows and so
  never received the screen's products).
- `--clone "sel=>N"`: Horizon's menu has two links; it is repeated to six so every screen of a six-screen project has a link.
- `--show sel`: Volare's wholesale form is hidden by script until opened; it is made part of the page.
- `--css "..."`: Horizon's desktop page scrolls inside `.page-wrapper` and its menu is laid out by a script; plain CSS undoes both.
- `--tw-opacity`: Volare is Tailwind, which writes colours as `rgb(77 97 82 / var(--tw-text-opacity))`; without it none of
  its colours were recoloured (a dark project got a cream page). The opacity variable is replaced by 1.
- `--scrub`: removes attributes that carry the original's product names, slugs, paths, file names, JSON and platform keys,
  and hidden text; the build fails when an original text is left. `--forbid` adds the store names. (Before the flags were merged
  this was `--scrub-attrs`.)
- The tool now also drops slots of text inside removed dialogs (their `{{sN}}` was not on the page) and tries the next font
  format when a mirror holds only `.woff`.

## Known gaps

- No cart or checkout page exists in the mirrors. A cart is the one-row shelf: product tiles, names and prices, no quantities
  or total. A cart of fewer than four lines fills the other cards from the Copywriter's lists, or repeats lines without them.
- Horizon has no form page; its forms use the hero page (headline, button, newsletter field) and show no fields.
- Horizon's info page is a hero, not a text page: items of a story, settings or calendar screen are not shown on it. Volare's
  info page shows a few of them in its text blocks.
- Volare's shelf is two rows of four, Horizon's too; a list of more than eight items shows eight.
- Product pages show no related products (the mirrors' lists are filled by script) and no gallery art beyond tiles.
- Cart and Add buttons do nothing (no script), as before.
