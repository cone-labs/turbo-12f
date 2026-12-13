# site-snapshot

Turns one page of a mirrored website into a mock template. Needs Playwright (taken from `WMS_DIR`, the web-mirror-studio checkout) and the `postcss` and `culori` packages installed here.

```
node snapshot.mjs <url> <out-dir> [--width 1280] [--name id]
```

Output, in `<out-dir>`:

- `<name>.html`: self-contained page: pruned CSS, fonts as data URIs, images replaced by tiles, text replaced by `{{sN}}` slots, colours rewritten onto `--mk-*` variables
- `<name>.slots.json`: every slot with its role, original text and size
- `<name>.palette.json`: the colours the page was built with, and how they map onto the `--mk-*` roles

`--print-extract` prints the in-page extractor so a signed-in browser can run it (see `design/mock-references/site-templates.md`).

## Flags

```
--keep 0,2,-1 keeps those sections (negative counts from the end); --list prints the sections so you can choose
--unwrap "sel" replaces every matching element by its content, so a paragraph with links and bold words is one text and not
a dozen fragments that would be filled with unrelated words (use it on the prose of an article)
--nav-text "sel" makes the text of matching elements navigation links (role nav, data-nav) even when they are buttons or drawn
as pills; the viewer's screen switch then works on them
the snapshot pauses the page's animations while it measures, and that rule would stay in the template: an entrance that starts at
opacity 0 never leaves it, so the rule is left out of the output and the page's own CSS animations play (they are short).
--pause keeps the rule, for a page whose animations loop forever and would move under a screenshot.
a text broken over several boxes is one group, and a link that holds a title, a description and a date would be one group
too. --group "sel" names the elements that hold one text each (a card's description, its byline), so each is filled alone
a short paragraph (under 70 characters) is read as a label; --para "sel" says the text inside matching elements is body text
whatever its length, so it takes the Copywriter's lines and not its labels
--scrub removes every word of the page that is not a slot, so no title, name or account of the website stays in the template:
text in hidden boxes and loose text (except what --literal, --clock, --set and --replace keep), svg titles, aria-label, title,
alt, value and name attributes, placeholders, ids with long numbers, data-* attributes that no rule selects or that carry long
values, attributes that hold one of the original texts or a path, a URL or a platform's key, class names made of an original
text (or of a --forbid word), logo sprites nothing draws. For a page read in a signed-in browser it is the account's guard.
The build fails when an original text is still on the page.
--css "rules" adds rules to the template for what only the page's scripts did (a masonry grid cut into columns at the width
of the snapshot, a row that scrolls); they are the only CSS the template has that the website did not write
App pages (a sidebar or tab bar of screens, rows of data), all additive:
  --nav "sel"          the buttons or links that switch screens: numbered 0,1,2 within their parent, their first text is a nav slot,
                       and the item that shows as current is rewritten so aria-current="page" (put on the shown screen) styles it
  --nav-extra "a,b"    more elements that switch screens (a menu button), numbered after the nav items
  --role "css=>role||css=>role" gives every text inside an element that matches that role (title, heading, para, eyebrow, cta, nav,
                       brand, value, text, ...), where the tool's guess from size, length and look is wrong (a product name in small
                       capitals is not an eyebrow; a card's title is paired with the wrong description when only some descriptions
                       are long). The first rule that matches a text wins and beats the tool's guess, but not the text of a screen
                       link that --nav numbered. "css=>title:first" applies the rule only to the first element that matches. The
                       flag may be given several times, and a preset's rules and a page's own join.
  --brand "sel"        text inside sel is the brand;  --brand-add "sel"  adds a brand text after the parent of sel;
  --brand-bar "sel"    adds a brand text (div.mk-brand-bar, for --fix to style) before the first element matching sel
  --blank "sel"        text inside sel is removed (initials of a demo account);  --merge "sel"  the element's text becomes one text
  --literal "sel"      text inside sel stays as it is: counts, weekdays and hours, the words of the app's own chrome
  --strip-attrs "a,b"  attributes removed from every element (tooltips and labels that name the demo's account)
  --solo "sel"         every text inside sel is its own box, not one text over the boxes of a button (a row of an app holds a title, a time and a label)
  --placeholders       the placeholder of an input is a text box too (role cta: "Add a task…")
  --min-len "role:n"   boxes of this role are recorded as at least n characters long (a short title that must take a long one)
  --fix "css"          rules added after the page's own, to turn an app shell that scrolls inside itself into a page
--css and --fix both add rules after the page's own; a preset's rules and the page's own are joined
--clock "<selector>" turns the element's figures into a live countdown (days, hours, minutes, seconds): see extractPage
--dedupe-copies makes a text that a page draws twice (the second copy of a rolling hover label) one slot
--set "selector => text | selector => text": text the template always shows (or a {{token}} the renderer fills), not a slot
--rows "selector" --row-fields "title=sel;meta=sel;text=sel": the rows the selector matches become one row that the renderer
repeats for every item of the screen, its fields filled as {{r.title}} {{r.meta}} {{r.text}}; sel is relative to the row
--enable "selector": switches a disabled control on (a form that waits for input looks dead in a mock)
--nav-row "selector": the first element it matches becomes the link to one screen, which the renderer repeats for every screen
({{n.id}} {{n.name}} {{n.cur}}); the others are removed. For pages whose own menu is a button or has too few links.
--inline-colours: see below, where the body is written
--css "rules": a few rules added to the page, for what the page's own scripts did at a width (a menu it hid on a phone)
--replace "selector => html | selector => html": puts this markup (a {{token}} in it is filled by the renderer) in the elements
--tiles "css" turns every matching element (a video frame, a picture drawn as a background) into a tile in the project's colours;
--wordmarks "css" replaces every matching logo, however big, by the brand name set as one line the width of the logo
--lens "css=N;css=N" says how long the text in a matching element may be taken to be, where the original is much shorter than the
box (a one-word title over a wide column): the words of the project are chosen by that length
--fluid-tiles keeps the aspect ratio of a video or illustration tile instead of its pixel size, so it narrows with the page
--flatten "css" makes every matching element one piece of text (a sentence cut by inline links into five slots would be filled with five unrelated words)
--split-groups stops a card that is one link from being one group: its title and its category are two texts, not one text cut in two
--css "rules" adds rules to the page (text that stood in white on a deep shade of the brand colour must stay white on a dark project)
--still removes the page's animations and transitions: a page whose content fades in on load is empty for a screenshot taken at once
--show "sel,sel" makes what a script hides until it is asked for (a slide-over form, a drawer) part of the page
--clone "sel=>N" repeats the last match of sel in every parent that has fewer than N, so a menu of two links can hold the
six screens of a project
App shells (a dashboard: a sidebar of screens, charts, rows of data); all off unless asked for. Rules of the family files above are
not repeated; what is here is what the dashboard family added:
  --side-nav N       the first N short links of a sidebar (or a phone's tab bar) are navigation (role nav, data-nav), and the page is
                     read as an app: rows are grouped by their own text, calendar days and hours stay literal, figures are values
  --side "css"       the sidebar; with --mobile-nav it is hidden on narrow windows and its navigation links are a strip of pills
  --mobile-nav       the strip of pills (see --side); the link of the shown screen is styled like the page's own active link
  --keep-svg         chart-like inline svg stays (recoloured onto --mk-*; axis words other than figures and dates are removed)
  --unclip           scroll containers as tall as the window grow to their content, so the page scrolls as a whole
  --click "a||b"     clicks these (css, or text=Words) in turn before the page is read; --wait ms waits afterwards
  --scheme dark      the colour scheme the browser asks for; --storage file a Playwright storage state (a signed-in session)
  --height 800       the window's height (100vh)
  --brand-el "css"   the element that holds the logo (when it is not a link); its content becomes the brand name
  --brand-new "css"  a page with no logo of its own (a phone's top bar): a brand is added after the first child of this element
  --nav-w 40 --nav-left 420  size and place a navigation link may have (a phone's tab bar has narrow links, anywhere across the width)
```
