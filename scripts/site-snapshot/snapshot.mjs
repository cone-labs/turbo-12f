#!/usr/bin/env node
// Turns one page of a mirrored website into a mock template.
//
//   node snapshot.mjs <url> <out-dir> [--width 1280] [--name id]
//
// Output, in <out-dir>:
//   <name>.html        self-contained page: pruned CSS, fonts as data URIs, images replaced by tiles,
//                      text replaced by {{sN}} slots, colours rewritten onto --mk-* variables
//   <name>.slots.json  every slot with its role, original text and size
//   <name>.palette.json  the colours the page was built with, and how they map onto the --mk-* roles
//
// Needs Playwright (taken from WMS_DIR, the web-mirror-studio checkout) and the postcss and culori packages here.
import { createRequire } from "node:module";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { gzipSync } from "node:zlib";
import path from "node:path";
import postcss from "postcss";
import { parse as parseColor, converter, differenceEuclidean } from "culori";

const wms = process.env.WMS_DIR ?? path.join(process.env.HOME, "Projects/web-mirror-studio");
const { chromium } = createRequire(path.join(wms, "package.json"))("playwright");

const args = process.argv.slice(2);
const flag = (n, d) => (args.includes(n) ? args[args.indexOf(n) + 1] : d);
// a flag given more than once (a preset and the page's own) is joined
const flagAll = (n, sep) => args.flatMap((a, i) => (a === n ? [args[i + 1]] : [])).join(sep);
const rawFile = flag("--raw", "");
const [url, outDir] = args.filter((a, i) => !a.startsWith("--") && !(i > 0 && args[i - 1].startsWith("--")));
if (!args.includes("--print-extract") && (!outDir || (!url && !rawFile))) {
  console.error("usage: snapshot.mjs <url> <out-dir> [--width 1280] [--name id]   (or --raw file.json <ignored> <out-dir> --name id)");
  process.exit(2);
}
const width = Number(flag("--width", 1280));
const name = flag("--name", url && url !== "-" ? new URL(url).hostname.replace(/^www\./, "").replace(/\W+/g, "-") : "page");

const okl = converter("oklch");
const FONT_BUDGET = Number(flag("--font-budget", 260_000)); // bytes of font a page may embed
const FONT_SKIP = flag("--font-skip", ""); // a regex tested against "family weight style": faces it matches are not embedded (italics a page does not need)
const PLACEHOLDER_SVG = (w, h) =>
  `data:image/svg+xml,${encodeURIComponent(
    `<svg xmlns='http://www.w3.org/2000/svg' width='${w}' height='${h}' viewBox='0 0 ${w} ${h}'><rect width='100%' height='100%' fill='%23808080' fill-opacity='.16'/></svg>`.replace(/%23/g, "#"),
  )}`;

// dev overlays and consent walls that are not part of the page's design
const drop = ["[data-dev-chrome]", "nextjs-portal", "[data-nextjs-toast]", "#__next-build-watcher", "[id*=cookie i]", "[class*=cookie-banner i]", ...flagAll("--drop", ",").split(",").filter(Boolean)].join(",");
const sections = Number(flag("--sections", 0));
// --keep 0,2,-1 keeps those sections (negative counts from the end); --list prints the sections so you can choose
const keep = flag("--keep", "").split(",").filter(Boolean).map(Number);
const list = args.includes("--list");
// --unwrap "sel" replaces every matching element by its content, so a paragraph with links and bold words is one text and not
// a dozen fragments that would be filled with unrelated words (use it on the prose of an article)
const unwrap = flag("--unwrap", "");
// --nav-text "sel" makes the text of matching elements navigation links (role nav, data-nav) even when they are buttons or drawn
// as pills; the viewer's screen switch then works on them
const navText = flag("--nav-text", "");
// the snapshot pauses the page's animations while it measures, and that rule would stay in the template: an entrance that starts at
// opacity 0 never leaves it, so the rule is left out of the output and the page's own CSS animations play (they are short).
// --pause keeps the rule, for a page whose animations loop forever and would move under a screenshot.
const animate = !args.includes("--pause");
// a text broken over several boxes is one group, and a link that holds a title, a description and a date would be one group
// too. --group "sel" names the elements that hold one text each (a card's description, its byline), so each is filled alone
const groupSel = flag("--group", "");
// a short paragraph (under 70 characters) is read as a label; --para "sel" says the text inside matching elements is body text
// whatever its length, so it takes the Copywriter's lines and not its labels
const paraSel = flag("--para", "");
// --scrub removes every word of the page that is not a slot: text in hidden boxes, svg titles, aria-label/title/placeholder
// attributes and logo sprites nothing draws, so no title, name or account of the website stays in the template
const scrub = args.includes("--scrub");
// --css "rules" adds rules to the template for what only the page's scripts did (a masonry grid cut into columns at the width
// of the snapshot, a row that scrolls); they are the only CSS the template has that the website did not write
// App pages (a sidebar or tab bar of screens, rows of data), all additive:
//   --nav "sel"          the buttons or links that switch screens: numbered 0,1,2 within their parent, their first text is a nav slot,
//                        and the item that shows as current is rewritten so aria-current="page" (put on the shown screen) styles it
//   --nav-extra "a,b"    more elements that switch screens (a menu button), numbered after the nav items
//   --role "sel->role;…" text inside sel takes this role (the first rule that matches wins)
//   --brand "sel"        text inside sel is the brand;  --brand-add "sel"  adds a brand text after the parent of sel;
//   --brand-bar "sel"    adds a brand text (div.mk-brand-bar, for --fix to style) before the first element matching sel
//   --blank "sel"        text inside sel is removed (initials of a demo account);  --merge "sel"  the element's text becomes one text
//   --literal "sel"      text inside sel stays as it is: counts, weekdays and hours, the words of the app's own chrome
//   --strip-attrs "a,b"  attributes removed from every element (tooltips and labels that name the demo's account)
//   --solo "sel"         every text inside sel is its own box, not one text over the boxes of a button (a row of an app holds a title, a time and a label)
//   --placeholders       the placeholder of an input is a text box too (role cta: "Add a task…")
//   --min-len "role:n"   boxes of this role are recorded as at least n characters long (a short title that must take a long one)
//   --fix "css"          rules added after the page's own, to turn an app shell that scrolls inside itself into a page
const pageOpts = {
  nav: flag("--nav", ""),
  navExtra: flagAll("--nav-extra", ",").split(",").filter(Boolean),
  roles: flagAll("--role", ";").split(";").filter(Boolean).map((r) => [r.slice(0, r.lastIndexOf("->")), r.slice(r.lastIndexOf("->") + 2)]),
  brand: flag("--brand", ""),
  brandAdd: flag("--brand-add", ""),
  brandBar: flag("--brand-bar", ""),
  blank: flag("--blank", ""),
  merge: flag("--merge", ""),
  literal: flagAll("--literal", ","),
  stripAttrs: flag("--strip-attrs", "").split(",").filter(Boolean),
  solo: flagAll("--solo", ","),
  placeholders: args.includes("--placeholders"),
};
const minLen = Object.fromEntries(flagAll("--min-len", ";").split(";").filter(Boolean).map((r) => [r.split(":")[0], Number(r.split(":")[1])]));
// --css and --fix both add rules after the page's own; a preset's rules and the page's own are joined
const fixCss = [flagAll("--css", "\n"), flagAll("--fix", "\n")].filter(Boolean).join("\n");
// --clock "<selector>" turns the element's figures into a live countdown (days, hours, minutes, seconds): see extractPage
const clock = flag("--clock", "");
// --dedupe-copies makes a text that a page draws twice (the second copy of a rolling hover label) one slot
const dedupe = args.includes("--dedupe-copies");
// --set "selector => text | selector => text": text the template always shows (or a {{token}} the renderer fills), not a slot
const set = flag("--set", "").split("|").map((p) => p.split("=>").map((s) => s.trim())).filter((p) => p.length === 2 && p[0]);
// --rows "selector" --row-fields "title=sel;meta=sel;text=sel": the rows the selector matches become one row that the renderer
// repeats for every item of the screen, its fields filled as {{r.title}} {{r.meta}} {{r.text}}; sel is relative to the row
const rows = flag("--rows", "");
const rowFields = flag("--row-fields", "").split(";").map((p) => [p.slice(0, p.indexOf("=")).trim(), p.slice(p.indexOf("=") + 1).trim()]).filter((p) => p[0] && p[1]);
// --enable "selector": switches a disabled control on (a form that waits for input looks dead in a mock)
const enable = flag("--enable", "");
// --nav-row "selector": the first element it matches becomes the link to one screen, which the renderer repeats for every screen
// ({{n.id}} {{n.name}} {{n.cur}}); the others are removed. For pages whose own menu is a button or has too few links.
const navRow = flag("--nav-row", "");
// --inline-colours: see below, where the body is written
// --css "rules": a few rules added to the page, for what the page's own scripts did at a width (a menu it hid on a phone)
// --replace "selector => html | selector => html": puts this markup (a {{token}} in it is filled by the renderer) in the elements
const replace = flag("--replace", "").split("|").map((p) => p.split("=>").map((s) => s.trim())).filter((p) => p.length === 2 && p[0]);
// --scrub-labels: removes aria-label and title attributes, which carry the original site's words outside the slots
const scrubLabels = args.includes("--scrub-labels");
// --roles "css=role;css=role" forces the role of every text inside an element that matches (the tool guesses by size and length,
// which pairs a card's title with the wrong description when only some descriptions are long)
// --tiles "css" turns every matching element (a video frame, a picture drawn as a background) into a tile in the project's colours;
// --wordmarks "css" replaces every matching logo, however big, by the brand name set as one line the width of the logo
// --lens "css=N;css=N" says how long the text in a matching element may be taken to be, where the original is much shorter than the
// box (a one-word title over a wide column): the words of the project are chosen by that length
const lens = flag("--lens", "")
  .split(";")
  .filter(Boolean)
  .map((p) => [p.slice(0, p.lastIndexOf("=")), Number(p.slice(p.lastIndexOf("=") + 1))]);
// --scrub removes what is not a slot and still tells the original page's words: text of hidden boxes, labels, titles and data attributes
// --fluid-tiles keeps the aspect ratio of a video or illustration tile instead of its pixel size, so it narrows with the page
// --flatten "css" makes every matching element one piece of text (a sentence cut by inline links into five slots would be filled with five unrelated words)
// --split-groups stops a card that is one link from being one group: its title and its category are two texts, not one text cut in two
// --css "rules" adds rules to the page (text that stood in white on a deep shade of the brand colour must stay white on a dark project)
// --still removes the page's animations and transitions: a page whose content fades in on load is empty for a screenshot taken at once
const tiles = flag("--tiles", "");
const wordmarks = flag("--wordmarks", "");
const forcedRoles = flag("--roles", "")
  .split(";")
  .filter(Boolean)
  .map((p) => [p.slice(0, p.lastIndexOf("=")), p.slice(p.lastIndexOf("=") + 1)]);
// --role-as "sel=>role;sel=>role" gives every text inside a match that role, where the guess from its look is wrong
// (a product name set in small capitals is not an eyebrow)
// --scrub-attrs removes what the page still says outside its slots: an attribute that holds one of the original texts (a product
// name in a data attribute, an aria-label) and hidden text nodes; the build fails when an original text is still on the page
const scrubAttrs = args.includes("--scrub-attrs");
// --show "sel,sel" makes what a script hides until it is asked for (a slide-over form, a drawer) part of the page
const show = flag("--show", "");
// --clone "sel=>N" repeats the last match of sel in every parent that has fewer than N, so a menu of two links can hold the
// six screens of a project
const clones = flag("--clone", "").split(";").filter(Boolean).map((p) => p.split("=>").map((s) => s.trim()));
const shopRoles = flag("--role-as", "").split(";").filter(Boolean).map((p) => p.split("=>").map((s) => s.trim()));

// Scrolls once through the page so lazy and scroll-triggered content is in the DOM, then comes back. Runs in the page.
const scrollThrough = async (stay) => {
  const h = document.documentElement.scrollHeight;
  for (let y = 0; y < h; y += 500) {
    window.scrollTo(0, y);
    await new Promise((r) => setTimeout(r, 60));
  }
  if (!stay) window.scrollTo(0, 0);
  await new Promise((r) => setTimeout(r, 400));
};

// Reads the page: its text slots, palette samples, pruned CSS and cleaned markup. Runs in the page, so it uses nothing outside
// itself; `--print-extract` prints it so a signed-in browser can run it (see design/mock-references/site-templates.md).
const extractPage = async ({ drop, sections, keep, list, unwrap, navText, animate, groupSel, paraSel, scrub = false, nav, navExtra = [], roles = [], brand: brandSel = "", brandAdd = "", brandBar = "", blank = "", merge = "", literal = "", stripAttrs = [], solo = "", placeholders = false, clock = "", dedupe = false, set = [], rows = "", rowFields = [], enable = "", navRow = "", scrubLabels = false, replace = [], forcedRoles = [], lens = [], tiles = "", wordmarks = "", splitGroups = false, flatten = "", fluid = false, shopRoles = [], scrubAttrs = false, clones = [], show = "", forbid = [] }) => {
  const tileBox = (r) => (fluid ? `width:100%;max-width:${Math.round(r.width)}px;height:auto;aspect-ratio:${Math.round(r.width)}/${Math.max(1, Math.round(r.height))}` : `width:${Math.round(r.width)}px;height:${Math.round(r.height)}px`);
  const body = document.body;
  for (const el of body.querySelectorAll(drop)) el.remove();
  if (flatten) for (const el of body.querySelectorAll(flatten)) el.textContent = el.textContent.replace(/\s+/g, " ").trim();
  if (tiles) for (const el of body.querySelectorAll(tiles)) el.classList.add("mk-ph");
  // ---- 0. app pages: screen switches, brand, text to clear or join (see the flags above) ----
  const navItems = new Set();
  const navLabelled = new Set();
  const navRules = [];
  if (nav) {
    const byParent = new Map();
    for (const el of body.querySelectorAll(nav)) {
      if (!byParent.has(el.parentElement)) byParent.set(el.parentElement, []);
      byParent.get(el.parentElement).push(el);
    }
    let width = 0;
    for (const items of byParent.values()) {
      items.forEach((el, i) => {
        el.setAttribute("data-nav", String(i));
        navItems.add(el);
      });
      width = Math.max(width, items.length);
      const cur = items.find((el) => el.getAttribute("aria-current") === "page" || el.getAttribute("aria-selected") === "true");
      const rest = items.find((el) => el !== cur && !el.hasAttribute("aria-current"));
      if (cur && rest) {
        const a = getComputedStyle(cur);
        const b = getComputedStyle(rest);
        const props = ["background-color", "color", "font-weight", "box-shadow", "border-top-color", "border-top-width", "border-top-style"];
        const decl = props.filter((p) => a.getPropertyValue(p) !== b.getPropertyValue(p)).map((p) => `${p}:${a.getPropertyValue(p)}!important`);
        if (decl.length) navRules.push(`[data-screen][aria-current="page"]{${decl.join(";")}}`);
        cur.className = rest.className;
        for (const n of ["data-tone"]) if (rest.hasAttribute(n)) cur.setAttribute(n, rest.getAttribute(n));
        cur.removeAttribute("aria-current");
      }
    }
    navExtra.forEach((s, k) => body.querySelector(s)?.setAttribute("data-nav", String(width + k)));
  }
  if (brandAdd) {
    const at = body.querySelector(brandAdd)?.parentElement;
    if (at) {
      const s = document.createElement("span");
      s.className = "mk-brand-add";
      s.textContent = "Brand";
      at.after(s);
    }
  }
  if (brandBar) {
    const at = body.querySelector(brandBar);
    if (at) {
      const d = document.createElement("div");
      d.className = "mk-brand-bar";
      d.textContent = "Brand";
      at.before(d);
    }
  }
  if (merge) for (const el of body.querySelectorAll(merge)) el.textContent = el.textContent.replace(/\s+/g, " ").trim();
  if (blank) {
    for (const el of body.querySelectorAll(blank)) {
      const w = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
      while (w.nextNode()) w.currentNode.data = "";
    }
  }
  if (show) {
    for (const root of body.querySelectorAll(show)) {
      for (const el of [root, ...root.querySelectorAll("*")]) if (getComputedStyle(el).visibility === "hidden") el.style.setProperty("visibility", "visible", "important");
    }
  }
  for (const [sel, n] of clones) {
    const byParent = new Map();
    for (const el of body.querySelectorAll(sel)) byParent.set(el.parentElement, [...(byParent.get(el.parentElement) ?? []), el]);
    for (const els of byParent.values()) {
      let last = els.at(-1);
      for (let k = els.length; k < Number(n); k++) {
        const copy = last.cloneNode(true);
        last.after(copy);
        last = copy;
      }
    }
  }
  const docH = document.documentElement.scrollHeight;
  const vw = innerWidth;
  const isHidden = (cs) => cs.display === "none" || cs.visibility === "hidden";

  // ---- 1. palette samples and slots, read before anything is touched ----
  const samples = [];
  const all = [...body.querySelectorAll("*")];
  for (const el of all) {
    if (/^(SCRIPT|STYLE|NOSCRIPT|LINK|META|HEAD|TEMPLATE)$/.test(el.tagName)) continue;
    const cs = getComputedStyle(el);
    if (isHidden(cs)) continue;
    const r = el.getBoundingClientRect();
    const area = Math.max(0, Math.min(r.width, vw)) * Math.max(0, Math.min(r.height, docH));
    const interactive = !!el.closest("a,button");
    if (cs.backgroundColor && !/rgba?\(\s*0,\s*0,\s*0,\s*0\)|transparent/.test(cs.backgroundColor)) {
      samples.push({ k: "bg", c: cs.backgroundColor, w: area * (interactive ? 4 : 1), top: r.top + scrollY });
    }
    const own = [...el.childNodes].filter((n) => n.nodeType === 3 && n.data.trim()).reduce((a, n) => a + n.data.trim().length, 0);
    if (own) samples.push({ k: "fg", c: cs.color, w: own * parseFloat(cs.fontSize), link: !!el.closest("a") });
  }
  const bodyBg = (() => {
    for (const el of [body, document.documentElement]) {
      const c = getComputedStyle(el).backgroundColor;
      if (c && !/rgba?\(\s*0,\s*0,\s*0,\s*0\)|transparent/.test(c)) return c;
    }
    return "rgb(255,255,255)";
  })();
  const bodyFg = getComputedStyle(body).color;

  // A page has far more text than a project has to say. Keep the first sections, the closing band and a short footer.
  if (sections > 0 || keep.length || list) {
    const big = (k) => k.getBoundingClientRect().height > 80 && !/^(SCRIPT|STYLE|LINK|TEMPLATE)$/.test(k.tagName);
    const cands = [...body.querySelectorAll("main,[role=main],body>*,body>*>*,body>*>*>*")];
    let root = null;
    let best = 0;
    for (const c of cands) {
      const n = [...c.children].filter(big).length;
      const h = c.getBoundingClientRect().height;
      if (n >= 4 && n * Math.min(h, 12000) > best) {
        best = n * Math.min(h, 12000);
        root = c;
      }
    }
    if (root) {
      const content = [...root.children].filter(big).filter((k) => !(k.matches("footer") || k.querySelector("footer")));
      if (list) console.log(content.map((k, i) => `${i}\t${Math.round(k.getBoundingClientRect().height)}px\t${(k.innerText || "").replace(/\s+/g, " ").slice(0, 70)}`).join("\n"));
      const kept = new Set(keep.length ? keep.map((i) => content.at(i)).filter(Boolean) : content.slice(0, sections));
      if (!keep.length && content.length > sections + 1) kept.add(content[content.length - 1]);
      if (!list) for (const k of content) if (!kept.has(k)) k.remove();
    }
    for (const ul of body.querySelectorAll("footer ul, footer ol")) [...ul.children].slice(6).forEach((li) => li.remove());
  }
  if (unwrap) {
    for (const el of [...body.querySelectorAll(unwrap)].reverse()) el.replaceWith(...el.childNodes);
    body.normalize();
  }
  // A countdown clock: the figures inside `clock` get data-u="d|h|m|s" and the box data-target="{{target}}", which the mock
  // viewer fills with the screen's target date and ticks; the labels and figures are fixed text, not slots. A clock that shows
  // fewer than four units gets the missing ones as copies of its last pair (or line).
  const box = clock ? body.querySelector(clock) : null;
  if (box) {
    const U = [["d", "Days"], ["h", "Hours"], ["m", "Minutes"], ["s", "Seconds"]];
    const leaf = (e) => e && !e.children.length && e.textContent.trim();
    const nums = [...box.querySelectorAll("*")].filter((e) => leaf(e) && /^\d+$/.test(e.textContent.trim()));
    if (nums.length) {
      // a label sits before or after its figure; copies go after the last pair
      const before = leaf(nums[0].previousElementSibling) && !/\d/.test(nums[0].previousElementSibling.textContent);
      const labelOf = (n) => (before ? n.previousElementSibling : n.nextElementSibling);
      let last = nums[Math.min(nums.length, 4) - 1];
      for (let i = 0; i < 4; i++) {
        let n = nums[i];
        if (!n) {
          const l = labelOf(last);
          const nl = l?.cloneNode(true);
          const nn = last.cloneNode(true);
          const tail = before ? last : l ?? last;
          if (before) {
            if (nl) tail.after(nl);
            (nl ?? tail).after(nn);
          } else {
            tail.after(nn);
            if (nl) nn.after(nl);
          }
          n = nn;
          last = nn;
        }
        n.setAttribute("data-u", U[i][0]);
        n.textContent = "00";
        const l = labelOf(n);
        if (l && leaf(l)) l.textContent = U[i][1];
      }
      for (const n of nums.slice(4)) n.remove();
    } else {
      const lines = [...box.querySelectorAll("*")].filter((e) => leaf(e) && /^\d[\d.,]*[+kKmM%]*\s+\S/.test(e.textContent.trim()));
      // a line in a list item is copied with its item
      const wrap = (e) => (e.parentElement !== box && e.parentElement.children.length === 1 ? e.parentElement : e);
      const src = lines[lines.length - 1];
      for (let i = lines.length; i < 4 && src; i++) {
        const c = wrap(src).cloneNode(true);
        wrap(lines[i - 1]).after(c);
        lines.push(wrap(src) === src ? c : c.querySelector("*:not(:has(*))") ?? c);
      }
      lines.slice(0, 4).forEach((l, i) => (l.innerHTML = `<span data-u="${U[i][0]}">00</span> <span>${U[i][1]}</span>`));
      for (const l of lines.slice(4)) wrap(l).remove();
    }
    box.setAttribute("data-target", "{{target}}");
    box.setAttribute("role", "timer");
  }
  // Text that is not a slot: what --set and --rows write. Its nodes are skipped when slots are read.
  const fixedNodes = new Set();
  const setText = (el, text) => {
    const w = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
    const own = [];
    while (w.nextNode()) if (w.currentNode.data.trim()) own.push(w.currentNode);
    if (!own.length) {
      el.textContent = text;
      own.push(el.firstChild);
    }
    own[0].data = text;
    own.slice(1).forEach((n) => (n.data = ""));
    fixedNodes.add(own[0]);
  };
  for (const [sel, text] of set) for (const el of body.querySelectorAll(sel)) setText(el, text);
  for (const [sel, html] of replace) {
    for (const el of body.querySelectorAll(sel)) {
      el.innerHTML = html;
      const w = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
      while (w.nextNode()) fixedNodes.add(w.currentNode);
    }
  }
  if (rows) {
    const els = [...body.querySelectorAll(rows)];
    if (els.length) {
      const proto = els[0];
      for (const [name, sel] of rowFields) {
        const f = proto.querySelector(sel);
        if (f) setText(f, `{{r.${name}}}`);
      }
      els.slice(1).forEach((e) => e.remove());
      proto.before(document.createComment("mk-row"));
      proto.after(document.createComment("/mk-row"));
    }
  }
  if (navRow) {
    const els = [...body.querySelectorAll(navRow)];
    if (els.length) {
      const proto = els[0];
      setText(proto, "{{n.name}}");
      proto.setAttribute("data-screen", "{{n.id}}");
      proto.setAttribute("aria-current", "{{n.cur}}");
      for (const a of ["aria-label", "aria-expanded"]) proto.removeAttribute(a);
      els.slice(1).forEach((e) => e.remove());
      proto.before(document.createComment("mk-nav"));
      proto.after(document.createComment("/mk-nav"));
    }
  }
  if (enable) for (const el of body.querySelectorAll(enable)) el.removeAttribute("disabled");
  if (scrubLabels) for (const el of body.querySelectorAll("[aria-label],[title]")) for (const a of ["aria-label", "title"]) el.removeAttribute(a);
  const slots = [];
  let titleTop = null;
  let navCount = 0;
  // the brand: the first link near the top left that holds a logo, or is named like one. Its content becomes the brand name.
  const brand = [...body.querySelectorAll("a")].find((a) => {
    const r = a.getBoundingClientRect();
    return r.top < 140 && r.left < 360 && r.width > 0 && (/logo|brand/i.test(a.className + a.getAttribute("aria-label")) || a.querySelector("svg,img"));
  });
  if (brand) {
    const fs = Math.min(26, Math.max(16, Math.round(brand.getBoundingClientRect().height * 0.5)));
    brand.innerHTML = `<span style="font-weight:700;font-size:${fs}px;letter-spacing:-.02em;white-space:nowrap;line-height:1.1">Brand</span>`;
  }
  // logos of other companies (wide, short, drawn as svg or img) become a wordmark slot
  const inWall = (el) => {
    // a row of four or more logos: the parent of the logo's cell holds that many cells with an svg or img in each
    let cell = el;
    for (let k = 0; k < 3 && cell.parentElement; k++) {
      const row = cell.parentElement;
      const kin = [...row.children].filter((c) => c.querySelector("svg,img") || /^(svg|img)$/i.test(c.tagName));
      if (kin.length >= 4 && kin.length >= row.children.length * 0.6) return true;
      cell = row;
    }
    return false;
  };
  for (const el of [...body.querySelectorAll("svg,img")]) {
    if (brand && brand.contains(el)) continue;
    if (el.parentElement?.closest("svg")) continue;
    const r = el.getBoundingClientRect();
    const wide = r.width / r.height >= 2.2;
    if (r.width < 40 || r.width > 260 || r.height > 90 || r.height < 8) continue;
    if (!(wide || inWall(el))) continue;
    if (!wide && r.height < 24) continue;
    if (el.tagName === "svg" && el.querySelector("text")) continue;
    const s = document.createElement("span");
    s.className = "mk-wm";
    s.setAttribute("style", `font-weight:700;font-size:${Math.max(12, Math.round(r.height * 0.62))}px;letter-spacing:-.02em;white-space:nowrap;line-height:${Math.round(r.height)}px;opacity:.78;display:inline-block;min-width:${Math.round(r.width * 0.7)}px`);
    s.textContent = "Wordmark";
    el.replaceWith(s);
  }
  const walker = document.createTreeWalker(body, NodeFilter.SHOW_TEXT);
  const textNodes = [];
  while (walker.nextNode()) textNodes.push(walker.currentNode);
  const groups = new Map();
  const groupOf = (el) => {
    const g = (groupSel ? el.closest(groupSel) : null) ?? el.closest("h1,h2,h3,h4,h5,h6,p,blockquote,figcaption") ?? el.closest("a,button") ?? el;
    if (!groups.has(g)) groups.set(g, groups.size);
    return groups.get(g);
  };
  for (const n of textNodes) {
    const el = n.parentElement;
    if (!el || el.closest("script,style,noscript,svg,textarea,select,option,template,head")) continue;
    if ((box && box.contains(el)) || fixedNodes.has(n)) continue;
    const text = n.data.trim();
    if (!text) continue;
    if (literal && el.closest(literal)) continue;
    const cs = getComputedStyle(el);
    if (isHidden(cs) && !el.closest("nav,header")) continue;
    const r = el.getBoundingClientRect();
    const top = r.top + scrollY;
    const fs = parseFloat(cs.fontSize);
    const inHead = !!el.closest("header,nav,[role=navigation]") && top < 160;
    let role;
    const owner = navItems.size ? el.closest("[data-nav]") : null;
    const forced = shopRoles.find(([sel]) => el.closest(sel));
    const label = owner && navItems.has(owner) && !navLabelled.has(owner) && /[A-Za-z]/.test(text) && !el.closest(".sr-only");
    const ruled = roles.find(([sel]) => el.closest(sel));
    if (forced) role = forced[1];
    else if (label) role = "nav";
    else if (brandSel && el.closest(brandSel)) role = "brand";
    else if (el.closest(".mk-brand-add,.mk-brand-bar")) role = "brand";
    else if (ruled) role = ruled[1];
    else if (brand && brand.contains(el)) role = "brand";
    else if (el.closest(".mk-wm")) role = "wordmark";
    else if (navText && el.closest(navText)) role = "nav";
    else if (el.closest("footer")) role = "footer";
    else {
      const btn = el.closest("a,button");
      const btnLike = btn && (() => {
        const b = getComputedStyle(btn);
        const hasBg = b.backgroundColor && !/rgba?\(\s*0,\s*0,\s*0,\s*0\)|transparent/.test(b.backgroundColor);
        const hasBorder = parseFloat(b.borderTopWidth) > 0 && b.borderTopStyle !== "none";
        return (hasBg || hasBorder) && parseFloat(b.paddingLeft) >= 8;
      })();
      if (btnLike) role = "cta";
      else if (inHead && fs <= 22) role = "nav";
      else if (el.closest("h1")) role = "title";
      else if (el.closest("h2,h3,h4,h5,h6")) role = "heading";
      else if (paraSel && el.closest(paraSel)) role = "para";
      else if (fs >= 30) role = "display";
      else if (/\d/.test(text) && text.length <= 24 && (text.match(/\d/g) ?? []).length >= text.replace(/[\d\W_]/g, "").length * 0.5) role = "value";
      else if ((cs.textTransform === "uppercase" || parseFloat(cs.letterSpacing) > 0.8) && text.length < 40) role = "eyebrow";
      else if (text.length > 70) role = "para";
      else role = "text";
    }
    if (role !== "brand" && role !== "wordmark" && role !== "nav") for (const [sel, forced] of forcedRoles) if (el.closest(sel)) role = forced;
    if (role === "title" && titleTop === null) titleTop = top;
    let nav;
    if (label) {
      navLabelled.add(owner);
      nav = Number(owner.getAttribute("data-nav"));
    } else if (role === "nav") {
      const a = (navText && el.closest(navText)) || el.closest("a");
      if (a) {
        if (!a.hasAttribute("data-nav")) a.setAttribute("data-nav", String(navCount++));
        nav = Number(a.getAttribute("data-nav"));
      }
    }
    const lenAs = lens.find(([sel]) => el.closest(sel))?.[1];
    // each text of a screen switch is its own box: the label becomes the screen's name, a count stays a count
    const own = (owner && navItems.has(owner)) || (solo && el.closest(solo) && !el.closest("h1,h2,h3,h4,h5,h6,p"));
    if (own && !groups.has(el)) groups.set(el, groups.size);
    slots.push({ i: slots.length, role, text, top: Math.round(top), fs: Math.round(fs), link: !!el.closest("a"), g: own ? groups.get(el) : groupOf(el), nav, lenAs, node: n });
  }
  if (placeholders) {
    // first in the list, so the screen's own add button is the word they take
    const fields = [];
    for (const el of body.querySelectorAll("input[placeholder],textarea[placeholder]")) {
      const text = el.getAttribute("placeholder").trim();
      if (text) fields.push({ i: 0, role: "cta", text, top: Math.round(el.getBoundingClientRect().top + scrollY), fs: 15, link: false, g: 100000 + fields.length, attr: [el, "placeholder"] });
    }
    slots.unshift(...fields);
    slots.forEach((s, k) => (s.i = k));
  }
  if (wordmarks) {
    for (const el of [...body.querySelectorAll(wordmarks)]) {
      const r = el.getBoundingClientRect();
      const w = Math.max(1, Math.round(r.width)),
        h = Math.max(1, Math.round(r.height));
      const ns = "http://www.w3.org/2000/svg";
      const svg = document.createElementNS(ns, "svg");
      svg.setAttribute("viewBox", `0 0 ${w} ${h}`);
      svg.setAttribute("data-mk-wordmark", "");
      if (el.getAttribute("class")) svg.setAttribute("class", el.getAttribute("class"));
      svg.setAttribute("style", "display:block;width:100%;height:auto;overflow:hidden");
      const t = document.createElementNS(ns, "text");
      for (const [k, v] of Object.entries({ x: 0, y: Math.round(h * 0.8), "font-size": Math.round(h * 0.95), "font-weight": 700, "letter-spacing": "-0.02em", textLength: w, lengthAdjust: "spacingAndGlyphs", fill: "currentColor" })) t.setAttribute(k, String(v));
      const node = document.createTextNode("Brand");
      t.appendChild(node);
      svg.appendChild(t);
      el.replaceWith(svg);
      groups.set(svg, groups.size);
      slots.push({ i: slots.length, role: "brand", text: "Brand", top: Math.round(r.top + scrollY), fs: Math.round(h * 0.95), link: false, g: groups.get(svg), nav: undefined, node });
    }
  }
  // a page without an h1 still has a headline: the biggest text near the top
  if (!slots.some((s) => s.role === "title")) {
    const top = slots.filter((s) => s.top < 900 && ["display", "heading", "text"].includes(s.role)).sort((a, b) => b.fs - a.fs)[0];
    if (top && top.fs >= 28) {
      top.role = "title";
      titleTop = top.top;
    }
  }
  if (splitGroups) {
    const byRole = new Map();
    for (const s of slots) {
      const key = `${s.g}/${s.role}`;
      if (!byRole.has(key)) byRole.set(key, byRole.size + 1000);
      s.g = byRole.get(key);
    }
  }
  // lines of one headline or paragraph are separate text nodes; they share a group so the new text is cut over them
  for (let k = 1; k < slots.length; k++) {
    const prev = slots[k - 1];
    const cur = slots[k];
    if (["title", "display", "heading", "lede"].includes(cur.role) && cur.role === prev.role && cur.fs === prev.fs && cur.top - prev.top >= 0 && cur.top - prev.top <= cur.fs * 1.8) cur.g = prev.g;
  }
  // the first paragraph after the main title is the lede
  const lede = slots.find((s) => s.role === "para" && titleTop !== null && s.top >= titleTop && s.top < titleTop + 420);
  if (lede) lede.role = "lede";

  // ---- 2. external svg sprites: inline the symbols that are used ----
  const sprites = new Map();
  for (const use of body.querySelectorAll("use")) {
    const href = use.getAttribute("href") ?? use.getAttribute("xlink:href") ?? "";
    if (!href || href.startsWith("#")) continue;
    const [file, id] = href.split("#");
    if (!sprites.has(file)) {
      try {
        const t = await (await fetch(file)).text();
        sprites.set(file, new DOMParser().parseFromString(t, "image/svg+xml"));
      } catch {
        sprites.set(file, null);
      }
    }
    const doc = sprites.get(file);
    const sym = doc && doc.getElementById(id);
    const svg = use.closest("svg");
    if (sym && svg) {
      if (!svg.getAttribute("viewBox") && sym.getAttribute("viewBox")) svg.setAttribute("viewBox", sym.getAttribute("viewBox"));
      const g = document.createElementNS("http://www.w3.org/2000/svg", "g");
      g.innerHTML = sym.innerHTML;
      use.replaceWith(g);
    } else use.remove();
  }

  // ---- 3. the CSS that matters, pruned against this page ----
  const pseudo = /::?(hover|focus|focus-visible|focus-within|active|visited|link|any-link|target|checked|disabled|enabled|placeholder-shown|indeterminate|autofill|selection|before|after|placeholder|marker|backdrop|first-line|first-letter|file-selector-button|-webkit-[\w-]+|-moz-[\w-]+|-ms-[\w-]+|scroll-marker[\w-]*|view-transition[\w-]*(\([^)]*\))?)/g;
  const matches = (sel) => {
    const s = sel.replace(pseudo, "").replace(/\(\s*\)/g, "").trim();
    if (!s || /[>+~]\s*$/.test(s)) return true;
    try {
      return !!document.querySelector(s);
    } catch {
      return true;
    }
  };
  const fonts = [];
  const out = [];
  const walk = (rules, into) => {
    for (const r of rules) {
      const t = r.constructor.name;
      if (t === "CSSStyleRule") {
        const parts = r.selectorText.split(/,(?![^(]*\))/);
        if (parts.some(matches)) into.push(r.cssText);
      } else if (t === "CSSFontFaceRule") {
        fonts.push({
          family: r.style.getPropertyValue("font-family").replace(/["']/g, "").trim(),
          weight: r.style.getPropertyValue("font-weight") || "400",
          style: r.style.getPropertyValue("font-style") || "normal",
          src: r.style.getPropertyValue("src"),
          range: r.style.getPropertyValue("unicode-range"),
          base: r.parentStyleSheet.href || location.href,
        });
      } else if (t === "CSSKeyframesRule" || t === "CSSPropertyRule") into.push(r.cssText);
      else if (t === "CSSMediaRule" || t === "CSSSupportsRule" || t === "CSSLayerBlockRule" || t === "CSSContainerRule") {
        const inner = [];
        walk(r.cssRules, inner);
        if (inner.length) {
          const head = r.cssText.slice(0, r.cssText.indexOf("{")).trim();
          into.push(`${head}{${inner.join("\n")}}`);
        }
      } else if (t === "CSSLayerStatementRule") into.push(r.cssText);
    }
  };
  for (const sheet of document.styleSheets) {
    if (animate && sheet.ownerNode?.hasAttribute?.("data-mk-pause")) continue;
    try {
      walk(sheet.cssRules, out);
    } catch {
      /* cross-origin sheet: nothing to read */
    }
  }
  // font families the page really draws
  const families = new Map();
  for (const n of textNodes) {
    const el = n.parentElement;
    if (!el) continue;
    const fam = getComputedStyle(el).fontFamily.split(",")[0].replace(/["']/g, "").trim();
    families.set(fam, (families.get(fam) ?? 0) + n.data.trim().length);
  }

  // ---- 4. strip the page down and mark the slots ----
  for (const el of body.querySelectorAll("script,noscript,iframe,object,embed,audio,template,link,meta,style,source,track,dialog:not([open])")) el.remove();
  // text inside what was just removed (a closed dialog) has no place on the page, so it gets no slot
  slots.splice(0, slots.length, ...slots.filter((s) => body.contains(s.node)));
  slots.forEach((s, i) => (s.i = i));
  // a rolling hover label is drawn twice in a link; the copy shows what its first draws: one slot, two places
  const dupOf = new Map();
  if (dedupe) {
    const seen = new Map();
    for (const s of slots) {
      const key = `${s.g}|${s.text}`;
      if (seen.has(key)) dupOf.set(s, seen.get(key));
      else seen.set(key, s);
    }
  }
  const kept = slots.filter((s) => !dupOf.has(s));
  kept.forEach((s, i) => (s.n = i));
  for (const s of slots) {
    if (s.attr) {
      s.attr[0].setAttribute(s.attr[1], `{{s${s.i}}}`);
      delete s.attr;
      continue;
    }
    const lead = s.node.data.match(/^\s*/)[0];
    const trail = s.node.data.match(/\s*$/)[0];
    s.node.data = `${lead}{{s${(dupOf.get(s) ?? s).n}}}${trail}`;
    delete s.node;
  }
  slots.splice(0, slots.length, ...kept.map((s) => ((s.i = s.n), delete s.n, s)));
  if (scrub) {
    for (const el of body.querySelectorAll("svg title,svg desc")) el.remove();
    const walk = document.createTreeWalker(body, NodeFilter.SHOW_TEXT);
    const rest = [];
    while (walk.nextNode()) rest.push(walk.currentNode);
    for (const n of rest) if (n.data.trim() && !/^\s*\{\{s\d+\}\}\s*$/.test(n.data)) n.data = "";
    for (const el of body.querySelectorAll("[aria-label],[aria-description],[aria-roledescription],[title],[placeholder],[alt]")) {
      for (const a of ["aria-label", "aria-description", "aria-roledescription", "title", "placeholder", "alt"]) el.removeAttribute(a);
    }
    const used = new Set([...body.querySelectorAll("use")].map((u) => (u.getAttribute("href") ?? u.getAttribute("xlink:href") ?? "").replace(/^#/, "")));
    for (const sym of body.querySelectorAll("symbol")) if (!used.has(sym.id)) sym.remove();
  }
  for (const el of [...body.querySelectorAll("video,canvas")]) {
    const r = el.getBoundingClientRect();
    const d = document.createElement("div");
    d.className = `${el.getAttribute("class") ?? ""}${el.tagName === "VIDEO" ? " mk-ph" : ""}`.trim();
    d.setAttribute("style", `${tileBox(r)}${el.tagName === "VIDEO" ? "" : ";visibility:hidden"}`);
    el.replaceWith(d);
  }
  const imgs = [];
  for (const img of body.querySelectorAll("img")) {
    const r = img.getBoundingClientRect();
    const w = Math.max(1, Math.round(r.width)),
      h = Math.max(1, Math.round(r.height));
    imgs.push({ w, h });
    img.removeAttribute("srcset");
    img.removeAttribute("sizes");
    img.removeAttribute("loading");
    img.setAttribute("alt", "");
    img.setAttribute("data-mk", "");
    img.setAttribute("src", `__PH_${w}_${h}__`);
    if (!img.getAttribute("width") && r.width) img.setAttribute("width", String(w));
    if (!img.getAttribute("height") && r.height) img.setAttribute("height", String(h));
  }
  for (const pic of body.querySelectorAll("picture")) {
    if (pic.classList.contains("mk-ph")) {
      // a picture drawn as a tile keeps its box (the padding that holds its aspect ratio)
      const d = document.createElement("div");
      d.className = pic.className;
      d.setAttribute("style", (pic.getAttribute("style") ?? "").replace(/background(-image)?:[^;]*;?/g, ""));
      d.append(...pic.childNodes);
      pic.replaceWith(d);
    } else pic.replaceWith(...pic.childNodes);
  }
  for (const svg of [...body.querySelectorAll("svg")]) {
    const r = svg.getBoundingClientRect();
    // illustrations: big, or heavy markup. Icons stay.
    if (!svg.hasAttribute("data-mk-wordmark") && (svg.outerHTML.length > 40000 || (r.width >= 200 && r.height >= 120))) {
      const d = document.createElement("div");
      d.className = `${svg.getAttribute("class") ?? ""} mk-ph`.trim();
      d.setAttribute("style", tileBox(r));
      svg.replaceWith(d);
    }
  }
  for (const el of body.querySelectorAll("*")) {
    for (const a of [...el.attributes]) {
      if (/^on/i.test(a.name) || a.name === "nonce" || a.name === "integrity" || a.name === "target" || a.name === "rel" || a.name === "ping" || stripAttrs.includes(a.name)) el.removeAttribute(a.name);
      // lazy-loading scripts keep the picture's address in a data attribute: it names the site's own image
      else if (a.name.startsWith("data-") && /^\s*(https?:)?\/\//.test(a.value)) el.removeAttribute(a.name);
    }
    if (el.tagName === "A") el.setAttribute("href", "#");
    if (el.tagName === "FORM") el.setAttribute("action", "#");
    if (el.hasAttribute("style")) {
      // scroll-reveal scripts leave elements invisible until they are scrolled to; the template has no script to reveal them
      for (const p of ["opacity", "visibility", "filter"]) {
        const v = el.style.getPropertyValue(p);
        if ((p === "opacity" && parseFloat(v) < 1) || (p === "visibility" && v === "hidden") || (p === "filter" && /blur/.test(v))) el.style.removeProperty(p);
      }
      el.setAttribute("style", el.getAttribute("style").replace(/url\([^)]*\)/g, "none"));
    }
  }
  if (scrub) {
    const used = new Set((out.join("\n").match(/\[(data-[\w-]+)/g) ?? []).map((m) => m.slice(1)));
    const keepData = (n) => used.has(n) || n === "data-nav" || n === "data-mk" || n === "data-mk-wordmark";
    const textWalker = document.createTreeWalker(body, NodeFilter.SHOW_TEXT);
    const dead = [];
    while (textWalker.nextNode()) if (textWalker.currentNode.data.trim() && !/\{\{s\d+\}\}/.test(textWalker.currentNode.data)) dead.push(textWalker.currentNode);
    for (const n of dead) n.remove();
    for (const el of [document.documentElement, body, ...body.querySelectorAll("*")]) {
      for (const a of [...el.attributes]) {
        if (/^(aria-label|aria-description|title|alt|placeholder|value|content|label)$/.test(a.name) && /[a-z]/i.test(a.value)) el.removeAttribute(a.name);
        else if (a.name.startsWith("data-") && !keepData(a.name)) el.removeAttribute(a.name);
        // a style rule may select on the attribute, so it stays, without what it carried (an iframe's markup, a caption)
        else if (a.name.startsWith("data-") && a.value.length > 24) el.setAttribute(a.name, "");
      }
    }
  }
  if (scrubAttrs) {
    const said = [...new Set(slots.map((s) => s.text.toLowerCase()).filter((t) => t.length >= 6))];
    const slugs = said.map((t) => t.replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "")).filter((t) => t.length >= 6);
    // a path, a URL, a file name or a JSON blob in an attribute names the original's products, files and vendor
    const leak = /^\s*[[{]|^\s*(https?:)?\/\/|(^|[\s"'(])\/[\w.-]+\/|\.(jpe?g|png|webp|gif|svg|avif)(\?|$|\s)/i;
    for (const el of [document.documentElement, body, ...body.querySelectorAll("*")]) {
      if (el === document.documentElement || el === body) {
        // the page's own class can be a product's handle (<body class="product volare-grain-sourdough">)
        const kept = [...el.classList].filter((c) => !slugs.some((s) => s.includes("-") && c.toLowerCase().includes(s)) && !forbid.some((w) => c.toLowerCase().includes(w)));
        if (kept.length !== el.classList.length) el.setAttribute("class", kept.join(" "));
        continue;
      }
      for (const a of [...el.attributes]) {
        if (/^(class|id|style|href|src|srcset|viewbox|d|data-nav|data-mk|width|height)$/i.test(a.name)) continue;
        const v = a.value.toLowerCase();
        // the platform's own names and keys: they say whose page this was and are no use without its scripts
        if (/shopify|token|instance|pixel/i.test(a.name)) el.removeAttribute(a.name);
        else if (said.some((t) => v.includes(t)) || slugs.some((t) => v.includes(t)) || leak.test(a.value) || a.value.includes("{{")) el.removeAttribute(a.name);
      }
    }
    const left = document.createTreeWalker(body, NodeFilter.SHOW_TEXT);
    const spare = [];
    while (left.nextNode()) if (left.currentNode.data.trim() && !left.currentNode.data.includes("{{s") && !left.currentNode.parentElement?.closest("script,style,svg,template")) spare.push(left.currentNode);
    for (const n of spare) n.data = "";
  }
  const attrs = (el) => [...el.attributes].filter((a) => !/^(on|style$)/.test(a.name)).map((a) => `${a.name}="${a.value.replace(/"/g, "&quot;")}"`).join(" ");
  return {
    title: document.title,
    htmlAttrs: attrs(document.documentElement),
    bodyAttrs: attrs(body),
    bodyStyle: body.getAttribute("style") ?? "",
    body: body.innerHTML,
    css: [...out, ...navRules],
    fonts,
    families: [...families.entries()],
    samples,
    bodyBg,
    bodyFg,
    slots: slots.map(({ i, role, text, top, fs, link, g, nav, lenAs }) => ({ i, role, text, len: lenAs ?? text.length, top, fs, link, g, nav })),
    docH,
  };
};

if (args.includes("--print-extract")) {
  console.log(`(${extractPage.toString()})`);
  process.exit(0);
}
let raw;
if (rawFile) {
  raw = JSON.parse(readFileSync(rawFile, "utf8"));
} else {
  const browser = await chromium.launch();
  // --no-scripts: take the server-rendered page only (for sites whose own scripts redirect or blank the page)
  const ctx = await browser.newContext({ viewport: { width, height: 900 }, deviceScaleFactor: 1 });
  if (args.includes("--no-scripts")) await ctx.route("**/*", (r) => (r.request().resourceType() === "script" ? r.abort() : r.continue()));
  // --rehost host: a stylesheet linked as //host/... is cross-origin to the mirror and its rules cannot be read; the
  // mirror holds the file, so the page is served with those links made local
  const rehost = flag("--rehost", "");
  if (rehost) {
    const own = new RegExp(`(https?:)?//${rehost.replace(/\./g, "\\.")}/`, "g");
    await ctx.route("**/*", async (r) => {
      if (r.request().resourceType() !== "document") return r.fallback();
      const res = await r.fetch();
      await r.fulfill({ response: res, body: (await res.text()).replace(own, "/") });
    });
  }
  const page = await ctx.newPage();
  if (list) page.on("console", (m) => console.log(m.text()));
  await page.goto(url, { waitUntil: "networkidle", timeout: 60_000 }).catch(() => {});
  const pause = await page.addStyleTag({ content: "*,*::before,*::after{animation-play-state:paused!important}" }).catch(() => null);
  await pause?.evaluate((e) => e.setAttribute("data-mk-pause", ""));
  await page.evaluate(scrollThrough, args.includes("--stay-bottom"));
  raw = await page.evaluate(extractPage, { drop, sections, keep, list, unwrap, navText, animate, groupSel, paraSel, scrub, ...pageOpts, clock, dedupe, set, rows, rowFields, enable, navRow, scrubLabels, replace, forcedRoles, lens, tiles, wordmarks, splitGroups: args.includes("--split-groups"), flatten: flag("--flatten", ""), fluid: args.includes("--fluid-tiles"), shopRoles, scrubAttrs, clones, show, forbid: flag("--forbid", "").toLowerCase().split(",").filter(Boolean) });
  await browser.close();
  // --dump-raw file keeps what the page gave, so the build step can be run again without the browser
  if (flag("--dump-raw", "")) writeFileSync(flag("--dump-raw", ""), JSON.stringify(raw));
}

// ---------------------------------------------------------------- palette
const toOk = (s) => {
  const c = parseColor(s);
  if (!c) return null;
  const o = okl(c);
  return { L: o.l ?? 0, C: o.c ?? 0, h: o.h ?? 0, a: o.alpha ?? 1 };
};
const hueD = (a, b) => Math.min(Math.abs(a - b), 360 - Math.abs(a - b));
const CH = 0.055;
const bg = toOk(raw.bodyBg) ?? { L: 1, C: 0, h: 0, a: 1 };
const fg = toOk(raw.bodyFg) ?? { L: 0, C: 0, h: 0, a: 1 };
const dOk = differenceEuclidean("oklab");
const fgColour = parseColor(raw.bodyFg);
const bgColour = parseColor(raw.bodyBg);
// a brand colour that is also the page's ink (a dark green on a pale page) is the text colour, not a brand colour to swap
const isInk = (c) => !!fgColour && dOk(c, fgColour) < 0.06;
const tally = new Map();
for (const s of raw.samples) {
  const o = toOk(s.c);
  if (!o || o.a < 0.5 || o.C < CH) continue;
  if (isInk(parseColor(s.c))) continue;
  const key = `${o.L.toFixed(2)}|${o.C.toFixed(2)}|${Math.round(o.h / 6)}`;
  const e = tally.get(key) ?? { o, w: 0 };
  e.w += s.k === "bg" ? s.w : s.link ? s.w * 40 : s.w * 4;
  tally.set(key, e);
}
const ranked = [...tally.values()].sort((a, b) => b.w - a.w);
const pick = [];
for (const e of ranked) {
  if (pick.every((p) => hueD(p.o.h, e.o.h) > 35 || Math.abs(p.o.L - e.o.L) > 0.35)) pick.push(e);
  if (pick.length === 3) break;
}
const roles = { primary: pick[0]?.o ?? null, secondary: pick[1]?.o ?? null, accent: pick[2]?.o ?? null };

// ---------------------------------------------------------------- css
const num = (n) => +n.toFixed(4);
const mixNeutral = (o) => {
  const span = fg.L - bg.L || 1;
  const s = (o.L - bg.L) / span;
  let expr;
  if (s < -0.03) expr = bg.L > 0.5 ? "var(--mk-surface)" : "var(--mk-bg)";
  else if (s >= 1.0) expr = "var(--mk-text)";
  else {
    const t = Math.min(1, Math.max(0, s));
    expr = t < 0.015 ? "var(--mk-bg)" : t > 0.985 ? "var(--mk-text)" : `color-mix(in oklab, var(--mk-bg) ${num((1 - t) * 100)}%, var(--mk-text))`;
  }
  return o.a < 0.999 ? `color-mix(in oklab, ${expr} ${num(o.a * 100)}%, transparent)` : expr;
};
const STRONG = (o) => o.L >= 0.3 && o.L <= 0.8 && o.C >= 0.1;
const mapColour = (str) => {
  const o = toOk(str);
  if (!o) return null;
  const parsed = parseColor(str);
  if (o.C < CH) return { expr: mixNeutral(o), neutral: true };
  if (isInk(parsed)) return { expr: o.a < 0.999 ? `color-mix(in oklab, var(--mk-text) ${num(o.a * 100)}%, transparent)` : "var(--mk-text)", neutral: true };
  if (bgColour && dOk(parsed, bgColour) < 0.03) return { expr: mixNeutral({ ...o, L: bg.L, C: 0 }), neutral: true };
  for (const [role, ref] of Object.entries(roles)) {
    if (!ref || hueD(ref.h, o.h) > 28) continue;
    // a strong mid-tone brand colour is the project's own colour; a tint or a deep shade keeps its lightness and takes the project's hue
    const near = STRONG(o) && Math.abs(ref.L - o.L) < 0.05 && Math.abs(ref.C - o.C) < 0.05;
    const base = near ? `var(--mk-${role})` : `oklch(from var(--mk-${role}) ${num(o.L)} calc(${num(o.C)} * var(--mk-tint, 1)) h)`;
    const expr = o.a < 0.999 ? `color-mix(in oklab, ${base} ${num(o.a * 100)}%, transparent)` : base;
    return { expr, role, near };
  }
  return null;
};
const colourRe = /(#[0-9a-f]{3,8}\b|\b(?:rgba?|hsla?|hwb|lab|lch|oklab|oklch|color)\([^()]*(?:\([^()]*\)[^()]*)*\)|\b(?:white|black)\b)/gi;
const propHasColour = /^(color|background|background-color|background-image|border(-[a-z]+)*(-color)?|outline(-color)?|fill|stroke|box-shadow|text-shadow|text-decoration(-color)?|caret-color|accent-color|column-rule(-color)?|--.*)$/;

// --tw-opacity: Tailwind writes colours as rgb(77 97 82 / var(--tw-text-opacity)); the colour rewriter reads whole colours,
// so the opacity variable (1 unless a utility changes it) becomes its default
const cssText = raw.css.join("\n");
const root = postcss.parse(args.includes("--tw-opacity") ? cssText.replace(/\/\s*var\(--tw-[a-z-]*opacity\)/g, "/ 1") : cssText);
// fonts: keep only faces the page draws, as data URIs, within a budget
let fontBytes = 0;
const fontCss = [];
// --fonts "A,B" embeds exactly these families, in this order (a page that names a font it never draws can spend the budget on it),
// and a file that serves several weights once, as one face over the range of weights
const onlyFonts = flag("--fonts", "").split(",").filter(Boolean);
const wanted = onlyFonts.length ? new Set(onlyFonts) : new Set(raw.families.filter(([, n]) => n > 0).map(([f]) => f));
let fontFaces = raw.fonts;
if (onlyFonts.length) {
  const byFile = new Map();
  for (const f of raw.fonts) {
    if (!wanted.has(f.family)) continue;
    const key = `${f.family}|${f.style}|${f.src}|${f.range}`;
    const w = String(f.weight).split(/\s+/).map(Number).filter((n) => n > 0);
    const at = byFile.get(key);
    if (at) at.ws.push(...w);
    else byFile.set(key, { ...f, ws: [...w] });
  }
  fontFaces = [...byFile.values()]
    .map((f) => ({ ...f, weight: Math.min(...f.ws) === Math.max(...f.ws) ? String(f.ws[0]) : `${Math.min(...f.ws)} ${Math.max(...f.ws)}` }))
    .sort((a, b) => onlyFonts.indexOf(a.family) - onlyFonts.indexOf(b.family));
}
for (const f of fontFaces) {
  if (!wanted.has(f.family)) continue;
  if (FONT_SKIP && new RegExp(FONT_SKIP, "i").test(`${f.family} ${f.weight} ${f.style}`)) continue;
  if (f.range && !/U\+0(000|020)?-?/i.test(f.range) && !/U\+0000-00FF/i.test(f.range)) continue;
  // woff2 first; a mirror may hold only the older formats, so the next one is tried when a file is missing
  const urls = [...f.src.matchAll(/url\(["']?([^"')]+\.(?:woff2|woff|ttf|otf))[^)]*\)/gi)].map((u) => u[1]).sort((a, b) => /woff2/i.test(b) - /woff2/i.test(a));
  if (!urls.length) continue;
  try {
    let res = null;
    let got = "";
    for (const u of urls) {
      res = await fetch(new URL(u, f.base)).catch(() => null);
      if (res?.ok) {
        got = u;
        break;
      }
    }
    if (!res?.ok) continue;
    const buf = Buffer.from(await res.arrayBuffer());
    if (fontBytes + buf.length > FONT_BUDGET || buf.length > 190_000) continue;
    fontBytes += buf.length;
    const fmt = /woff2/i.test(got) ? "woff2" : /woff/i.test(got) ? "woff" : "truetype";
    fontCss.push(`@font-face{font-family:"${f.family}";font-weight:${f.weight};font-style:${f.style};font-display:block;src:url(data:font/${fmt};base64,${buf.toString("base64")}) format("${fmt}")}`);
  } catch {
    /* font unavailable: the fallback face draws instead */
  }
}
// Colours kept as channels (--x-value: 210, 20%, 98% used as hsla(var(--x-value), 1)) become whole colours first.
const channelRe = /^\s*(-?[\d.]+)(?:deg)?[,\s]+([\d.]+)%[,\s]+([\d.]+)%\s*$/;
const channelVars = new Set();
root.walkDecls(/^--/, (d) => {
  const m = d.value.match(channelRe);
  if (m) {
    channelVars.add(d.prop);
    d.value = `hsl(${m[1]} ${m[2]}% ${m[3]}%)`;
  }
});
if (channelVars.size) {
  root.walkDecls((d) => {
    if (!/hsla?\(\s*var\(/.test(d.value)) return;
    d.value = d.value.replace(/hsla?\(\s*var\((--[\w-]+)\)\s*(?:[,/]\s*([\d.]+%?))?\s*\)/g, (all, v, a) => {
      if (!channelVars.has(v)) return all;
      const alpha = a === undefined ? 1 : a.endsWith("%") ? parseFloat(a) / 100 : parseFloat(a);
      return alpha >= 0.999 ? `var(${v})` : `color-mix(in oklab, var(${v}) ${num(alpha * 100)}%, transparent)`;
    });
  });
}
const stat = { mapped: 0, kept: 0 };
root.walkDecls((d) => {
  if (!propHasColour.test(d.prop)) return;
  if (d.prop.startsWith("--") && !/^(#|rgb|hsl|oklch|oklab|lab|lch|color\()/.test(d.value.trim()) && !colourRe.test(d.value)) return;
  colourRe.lastIndex = 0;
  let changed = false;
  const next = d.value.replace(colourRe, (tok) => {
    if (/var\(|from\s/.test(tok)) return tok;
    const m = mapColour(tok);
    if (!m) {
      stat.kept++;
      return tok;
    }
    stat.mapped++;
    changed = true;
    return m.expr;
  });
  if (!changed) return;
  // readable ink on a primary fill: when one rule fills with the primary and sets a neutral ink, the ink follows
  if (!d.prop.startsWith("--")) d.cloneBefore();
  d.value = next;
});
root.walkRules((r) => {
  let fillsPrimary = false;
  r.walkDecls(/^background(-color)?$/, (d) => {
    if (/^var\(--mk-primary\)$/.test(d.value.trim())) fillsPrimary = true;
  });
  if (!fillsPrimary) return;
  r.walkDecls(/^color$/, (d) => {
    if (/mk-bg|mk-text|mk-surface/.test(d.value) && !d.value.includes("oklch(from")) d.value = "var(--mk-on-primary)";
  });
});
// url() in css: fonts are handled, every other file becomes a tile
let css = root.toString().replace(/url\(\s*(["']?)(?!data:)[^)]*\1\s*\)/g, `url("${PLACEHOLDER_SVG(8, 8)}")`);
css = css.replace(/@import[^;]+;/g, "");
// keyframes nobody references
const kept = new Set([...css.matchAll(/animation(?:-name)?\s*:\s*([^;}{]+)/g)].flatMap((m) => m[1].split(/[\s,]+/)));
css = css.replace(/@keyframes\s+([\w-]+)\s*\{(?:[^{}]*\{[^{}]*\})*[^{}]*\}/g, (all, n) => (kept.has(n) ? all : ""));

// ---------------------------------------------------------------- output
let bodyHtml = raw.body.replace(/__PH_(\d+)_(\d+)__/g, (_, w, h) => PLACEHOLDER_SVG(Number(w), Number(h)));
// --inline-colours: a page that sets its colour variables in a style attribute (a theme written by script) gets them mapped too
if (args.includes("--inline-colours")) {
  const inline = (v) =>
    v.replace(colourRe, (tok) => {
      if (/var\(|from\s/.test(tok)) return tok;
      return mapColour(tok)?.expr ?? tok;
    });
  bodyHtml = bodyHtml.replace(/ style="([^"]*)"/g, (_, v) => ` style="${inline(v)}"`);
}
let doc = `<!doctype html>
<html ${raw.htmlAttrs}>
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{title}}</title>
<style>${fontCss.join("\n")}</style>
<style data-mk-theme>{{theme}}</style>
<style>${css}</style>
<style data-mk-fix>html,body{overflow:visible!important;height:auto!important}
.mk-ph,img[data-mk]{background:radial-gradient(120% 90% at 18% 8%,color-mix(in oklab,var(--mk-primary) 34%,var(--mk-surface)),transparent 62%),radial-gradient(90% 90% at 92% 94%,color-mix(in oklab,var(--mk-secondary) 26%,var(--mk-surface)),transparent 58%),color-mix(in oklab,var(--mk-primary) 7%,var(--mk-surface))}
.mk-ph{border-radius:inherit;box-sizing:border-box;border:1px solid color-mix(in oklab,var(--mk-text) 10%,transparent)}
img[data-mk]{object-fit:cover}
.mk-wm{color:var(--mk-text)}${fixCss ? `\n${fixCss}` : ""}${args.includes("--still") ? "\n*,*::before,*::after{animation:none!important;transition:none!important}" : ""}</style>
</head>
<body ${raw.bodyAttrs}${raw.bodyStyle ? ` style="${raw.bodyStyle.replace(/"/g, "&quot;")}"` : ""}>
${bodyHtml}
</body>
</html>
`;
// --rename "regex=>word||regex=>word": the website's own name in class names, font families and variables (anthropicSans,
// --color-<site>-plan) becomes another word everywhere at once, keeping the capital of each match, so the names stay consistent
for (const pair of flag("--rename", "").split("||").filter(Boolean)) {
  const [from, to] = pair.split("=>");
  doc = doc.replace(new RegExp(from, "gi"), (m) => (m[0] !== m[0].toLowerCase() ? to[0].toUpperCase() + to.slice(1) : to));
}
if (scrubAttrs) {
  const page = bodyHtml.replace(/<\/?[\w-]+/g, "<").replace(/\s(class|id|style|for|href|src|srcset|aria-controls|aria-labelledby|aria-describedby)="[^"]*"/g, "").toLowerCase();
  const said = raw.slots.map((s) => s.text.toLowerCase()).filter((t) => t.length >= 6);
  const left = said.filter((t) => page.includes(t) || page.includes(t.replace(/&/g, "&amp;")));
  if (left.length) {
    console.error(`${name}: the page still holds original text: ${[...new Set(left)].slice(0, 8).join(" | ")}; nothing is written`);
    process.exit(4);
  }
}
// --forbid a,b: words that must not be in the page (a signed-in account's names); nothing is written when one is
for (const w of flag("--forbid", "").split(",").filter(Boolean)) {
  const at = doc.toLowerCase().indexOf(w.toLowerCase());
  if (at >= 0) {
    console.error(`${name}: the page still holds "${w}"${scrub ? ` (…${doc.slice(Math.max(0, at - 50), at + w.length + 30).replace(/\s+/g, " ")}…)` : ""}; nothing is written`);
    process.exit(3);
  }
}
mkdirSync(outDir, { recursive: true });
writeFileSync(path.join(outDir, `${name}.html.gz`), gzipSync(doc, { level: 9 }));
// the repository keeps no word of the original page: a slot is its role and the length of what stood there
writeFileSync(path.join(outDir, `${name}.slots.json`), JSON.stringify(raw.slots.map(({ i, role, len, g, nav }) => ({ i, role, len: Math.max(len, minLen[role] ?? 0), g, ...(nav === undefined ? {} : { nav }) }))));
if (args.includes("--plain")) writeFileSync(path.join(outDir, `${name}.html`), doc);
const hex = (o) => (o ? `oklch(${num(o.L)} ${num(o.C)} ${Math.round(o.h)})` : null);
writeFileSync(
  path.join(outDir, `${name}.palette.json`),
  JSON.stringify({ source: flag("--source", url), bg: hex(bg), text: hex(fg), primary: hex(roles.primary), secondary: hex(roles.secondary), accent: hex(roles.accent), colours: stat }, null, 1),
);
console.log(`${name}: html ${(doc.length / 1024).toFixed(0)} KB (css ${(css.length / 1024).toFixed(0)} KB, fonts ${(fontBytes / 1024).toFixed(0)} KB), ${raw.slots.length} slots, colours mapped ${stat.mapped}, kept ${stat.kept}`);
console.log("palette", { bg: hex(bg), text: hex(fg), primary: hex(roles.primary), secondary: hex(roles.secondary), accent: hex(roles.accent) });
