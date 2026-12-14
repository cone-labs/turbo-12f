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
// --scrub removes every word of the page that is not a slot, so no title, name or account of the website stays in the template:
// text in hidden boxes and loose text (except what --literal, --clock, --set and --replace keep), svg titles, aria-label, title,
// alt, value and name attributes, placeholders, ids with long numbers, data-* attributes that no rule selects or that carry long
// values, attributes that hold one of the original texts or a path, a URL or a platform's key, class names made of an original
// text (or of a --forbid word), logo sprites nothing draws. For a page read in a signed-in browser it is the account's guard.
// The build fails when an original text is still on the page.
const scrub = args.includes("--scrub");
// --css "rules" adds rules to the template for what only the page's scripts did (a masonry grid cut into columns at the width
// of the snapshot, a row that scrolls); they are the only CSS the template has that the website did not write
// App pages (a sidebar or tab bar of screens, rows of data), all additive:
//   --nav "sel"          the buttons or links that switch screens: numbered 0,1,2 within their parent, their first text is a nav slot,
//                        and the item that shows as current is rewritten so aria-current="page" (put on the shown screen) styles it
//   --nav-extra "a,b"    more elements that switch screens (a menu button), numbered after the nav items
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
// --role "css=>role||css=>role" gives every text inside an element that matches that role (title, heading, para, eyebrow, cta, nav,
// brand, value, text, ...), where the tool's guess from size, length and look is wrong (a product name in small capitals is not an
// eyebrow; a card's title is paired with the wrong description when only some descriptions are long). The first rule that matches a
// text wins and beats the tool's guess, but not the text of a screen link that --nav numbered. "css=>title:first" applies the rule
// only to the first element that matches. The flag may be given several times, and a preset's rules and a page's own join.
const roleRules = flagAll("--role", "||")
  .split("||")
  .filter(Boolean)
  .map((r) => {
    const role = r.slice(r.lastIndexOf("=>") + 2).trim();
    return [r.slice(0, r.lastIndexOf("=>")).trim(), role.replace(/:first$/, ""), role.endsWith(":first")];
  });
// --tiles "css" turns every matching element (a video frame, a picture drawn as a background) into a tile in the project's colours;
// --wordmarks "css" replaces every matching logo, however big, by the brand name set as one line the width of the logo
// --lens "css=N;css=N" says how long the text in a matching element may be taken to be, where the original is much shorter than the
// box (a one-word title over a wide column): the words of the project are chosen by that length
const lens = flag("--lens", "")
  .split(";")
  .filter(Boolean)
  .map((p) => [p.slice(0, p.lastIndexOf("=")), Number(p.slice(p.lastIndexOf("=") + 1))]);
// --fluid-tiles keeps the aspect ratio of a video or illustration tile instead of its pixel size, so it narrows with the page
// --flatten "css" makes every matching element one piece of text (a sentence cut by inline links into five slots would be filled with five unrelated words)
// --split-groups stops a card that is one link from being one group: its title and its category are two texts, not one text cut in two
// --css "rules" adds rules to the page (text that stood in white on a deep shade of the brand colour must stay white on a dark project)
// --still removes the page's animations and transitions: a page whose content fades in on load is empty for a screenshot taken at once
const tiles = flag("--tiles", "");
const wordmarks = flag("--wordmarks", "");
// --show "sel,sel" makes what a script hides until it is asked for (a slide-over form, a drawer) part of the page
const show = flag("--show", "");
// --clone "sel=>N" repeats the last match of sel in every parent that has fewer than N, so a menu of two links can hold the
// six screens of a project
const clones = flag("--clone", "").split(";").filter(Boolean).map((p) => p.split("=>").map((s) => s.trim()));
// App shells (a dashboard: a sidebar of screens, charts, rows of data); all off unless asked for. Rules of the family files above are
// not repeated; what is here is what the dashboard family added:
//   --side-nav N       the first N short links of a sidebar (or a phone's tab bar) are navigation (role nav, data-nav), and the page is
//                      read as an app: rows are grouped by their own text, calendar days and hours stay literal, figures are values
//   --side "css"       the sidebar; with --mobile-nav it is hidden on narrow windows and its navigation links are a strip of pills
//   --mobile-nav       the strip of pills (see --side); the link of the shown screen is styled like the page's own active link
//   --keep-svg         chart-like inline svg stays (recoloured onto --mk-*; axis words other than figures and dates are removed)
//   --unclip           scroll containers as tall as the window grow to their content, so the page scrolls as a whole
//   --click "a||b"     clicks these (css, or text=Words) in turn before the page is read; --wait ms waits afterwards
//   --scheme dark      the colour scheme the browser asks for; --storage file a Playwright storage state (a signed-in session)
//   --height 800       the window's height (100vh)
//   --brand-el "css"   the element that holds the logo (when it is not a link); its content becomes the brand name
//   --brand-new "css"  a page with no logo of its own (a phone's top bar): a brand is added after the first child of this element
//   --nav-w 40 --nav-left 420  size and place a navigation link may have (a phone's tab bar has narrow links, anywhere across the width)
const sideNav = Number(flag("--side-nav", 0));
const keepSvg = args.includes("--keep-svg");
const unclip = args.includes("--unclip");
const brandEl = flag("--brand-el", "");
const sideSel = flag("--side", "");
const mobileNav = args.includes("--mobile-nav");
const brandNew = flag("--brand-new", "");
const navW = Number(flag("--nav-w", 80));
const navLeft = Number(flag("--nav-left", 330));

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
const extractPage = async ({ drop, sections, keep, list, unwrap, navText, animate, groupSel, paraSel, scrub = false, nav, navExtra = [], brand: brandSel = "", brandAdd = "", brandBar = "", blank = "", merge = "", literal = "", stripAttrs = [], solo = "", placeholders = false, clock = "", dedupe = false, set = [], rows = "", rowFields = [], enable = "", navRow = "", replace = [], lens = [], tiles = "", wordmarks = "", splitGroups = false, flatten = "", fluid = false, clones = [], show = "", forbid = [], sideNav = 0, keepSvg = false, unclip = false, brandEl = "", roleRules = [], sideSel = "", mobileNav = false, navW = 80, navLeft = 330, brandNew = "" }) => {
  const tileBox = (r) => (fluid ? `width:100%;max-width:${Math.round(r.width)}px;height:auto;aspect-ratio:${Math.round(r.width)}/${Math.max(1, Math.round(r.height))}` : `width:${Math.round(r.width)}px;height:${Math.round(r.height)}px`);
  const body = document.body;
  for (const el of body.querySelectorAll(drop)) el.remove();
  // scrub empties an attribute the page's own style sheets select on (a variant picker styled by [data-option-available], a field by
  // [name]) and removes every other one, so layout survives and the words do not
  const sheetText = scrub
    ? [...document.styleSheets].map((s) => { try { return [...s.cssRules].map((r) => r.cssText).join("\n"); } catch { return ""; } }).join("\n")
    : "";
  const cssAttrs = new Set([...sheetText.matchAll(/\[\s*([\w:-]+)/g)].map((m) => m[1].toLowerCase()));
  // a rule like [data-option-id="template-1-size"] names its value: that value stays (it is in the template's CSS anyway)
  const scrubAttr = (el, name) => {
    const v = el.getAttribute(name) ?? "";
    if (cssAttrs.has(name.toLowerCase()) && v.length >= 3 && [`="${v}"`, `='${v}'`, `=${v}]`, `="${v}" `, `*="${v}`].some((s) => sheetText.includes(s))) return;
    if (cssAttrs.has(name.toLowerCase())) el.setAttribute(name, "");
    else el.removeAttribute(name);
  };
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

  // an app shell fills the window and scrolls inside: let its scroll containers grow, so the page scrolls as a whole
  if (unclip) {
    const wh = innerHeight;
    for (const el of body.querySelectorAll("*")) {
      const cs = getComputedStyle(el);
      if (/auto|scroll|hidden|clip/.test(cs.overflowY) && el !== body) {
        const h = el.getBoundingClientRect().height;
        if (h >= wh * 0.55 && (el.scrollHeight > el.clientHeight + 2 || Math.abs(h - wh) < 4 || cs.height === `${wh}px`)) el.setAttribute("data-mk-unclip", "");
      } else if (el.getBoundingClientRect().height >= wh - 4 && (cs.height === `${wh}px` || /vh|dvh|svh/.test(el.style.height) || /^100(d|s)?vh$/.test(cs.minHeight))) el.setAttribute("data-mk-unclip", "h");
    }
  }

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
  if (scrub) for (const el of body.querySelectorAll("[aria-label],[title]")) for (const a of ["aria-label", "title"]) if (!/\{\{/.test(el.getAttribute(a))) scrubAttr(el, a);
  const slots = [];
  let titleTop = null;
  let navCount = 0;
  // the brand: the first link near the top left that holds a logo, or is named like one. Its content becomes the brand name.
  if (brandNew) {
    const host = body.querySelector(brandNew);
    if (host) {
      const s = document.createElement("span");
      s.className = "mk-brandnew";
      s.textContent = "Brand";
      s.setAttribute("style", "flex:1;text-align:center;font-weight:700;font-size:15px;letter-spacing:-.01em;white-space:nowrap");
      if (host.firstElementChild) host.firstElementChild.after(s);
      else host.append(s);
    }
  }
  const brand = (brandNew && body.querySelector(".mk-brandnew")) || (brandEl && body.querySelector(brandEl)) || [...body.querySelectorAll("a")].find((a) => {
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
    // in an app a row is one big link or button holding many texts: each text stays its own
    const g = (groupSel ? el.closest(groupSel) : null) ?? el.closest("h1,h2,h3,h4,h5,h6,p,blockquote,figcaption") ?? (sideNav > 0 ? el : el.closest("a,button") ?? el);
    if (!groups.has(g)) groups.set(g, groups.size);
    return groups.get(g);
  };
  for (const n of textNodes) {
    const el = n.parentElement;
    if (!el || el.closest("script,style,noscript,svg,textarea,select,option,template,head")) continue;
    if ((box && box.contains(el)) || fixedNodes.has(n)) continue;
    const text = n.data.trim();
    if (!text) continue;
    if (literal && el.closest(literal)) {
      fixedNodes.add(n);
      continue;
    }
    // in an app, the days, months, hours and day numbers of a calendar are not words to replace
    if (sideNav > 0 && /^(\d{1,2}(:\d{2})?(\s?[ap]m)?|(Mon|Tue|Wed|Thu|Fri|Sat|Sun)[a-z]*\.?|(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)[a-z]*\.?)$/i.test(text) && text.length <= 9 && !n.parentElement?.closest("a,button")) {
      fixedNodes.add(n);
      continue;
    }
    const cs = getComputedStyle(el);
    if (isHidden(cs) && !el.closest("nav,header")) continue;
    const r = el.getBoundingClientRect();
    const top = r.top + scrollY;
    const fs = parseFloat(cs.fontSize);
    const inHead = !!el.closest("header,nav,[role=navigation]") && top < 160;
    const linkBox = el.closest("a,button,[role=link],[role=menuitem],[role=tab]");
    const lb = linkBox && getComputedStyle(linkBox).backgroundColor.match(/[\d.]+/g)?.map(Number);
    const filled = !!lb && (lb[3] ?? 1) >= 0.9 && Math.max(lb[0], lb[1], lb[2]) - Math.min(lb[0], lb[1], lb[2]) >= 40 && !(linkBox.getAttribute("aria-current") === "page" || linkBox.getAttribute("data-active") === "true");
    const inSide = sideNav > 0 && !!linkBox && !filled && (!!sideSel || !el.closest("main,[role=main]")) && !!el.closest(sideSel || "aside,nav,[role=navigation],[data-sidebar],[class*=sidebar i]") && r.left < navLeft && linkBox.getBoundingClientRect().width >= navW && linkBox.getBoundingClientRect().height >= 20 && fs <= 17 && text.length <= 30 && (linkBox.hasAttribute("data-nav") || navCount < sideNav);
    const figure = /\d/.test(text) && text.length <= 24 && (text.match(/\d/g) ?? []).length >= text.replace(/[\d\W_]/g, "").length * 0.5;
    let role;
    const owner = navItems.size ? el.closest("[data-nav]") : null;
    const label = owner && navItems.has(owner) && !navLabelled.has(owner) && /[A-Za-z]/.test(text) && !el.closest(".sr-only");
    const ruled = label ? null : roleRules.find(([sel, , first]) => (first ? body.querySelector(sel)?.contains(el) : el.closest(sel)));
    if (ruled) role = ruled[1];
    else if (label) role = "nav";
    else if (brandSel && el.closest(brandSel)) role = "brand";
    else if (el.closest(".mk-brand-add,.mk-brand-bar")) role = "brand";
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
      if (inSide) role = "nav";
      else if (sideNav > 0 && figure && !el.closest("h1,h2,h3")) role = "value";
      else if (btnLike) role = "cta";
      else if (inHead && fs <= 22 && sideNav === 0) role = "nav";
      else if (el.closest("h1")) role = "title";
      else if (el.closest("h2,h3,h4,h5,h6")) role = "heading";
      else if (paraSel && el.closest(paraSel)) role = "para";
      else if (fs >= 30) role = "display";
      else if (figure) role = "value";
      else if ((cs.textTransform === "uppercase" || parseFloat(cs.letterSpacing) > 0.8) && text.length < 40) role = "eyebrow";
      else if (text.length > 70) role = "para";
      else role = "text";
    }
    if (role === "title" && titleTop === null) titleTop = top;
    let nav;
    if (label) {
      navLabelled.add(owner);
      nav = Number(owner.getAttribute("data-nav"));
    } else if (role === "nav") {
      const a = (navText && el.closest(navText)) || el.closest("a") || (sideNav > 0 ? linkBox : null);
      if (a) {
        if (!a.hasAttribute("data-nav")) a.setAttribute("data-nav", String(navCount++));
        nav = Number(a.getAttribute("data-nav"));
      }
    }
    if (sideNav > 0 && role === "value") el.setAttribute("data-mk-v", "");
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
    if (top && top.fs >= (sideNav > 0 ? 18 : 28)) {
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
  // the active link of a sidebar: the shown screen takes its look, and the page's own active link takes the look of the others
  if (sideNav > 0) {
    const links = [...body.querySelectorAll("[data-nav]")];
    const look = (a) => {
      const cs = getComputedStyle(a);
      return { "background-color": cs.backgroundColor, color: cs.color, "font-weight": cs.fontWeight, "box-shadow": cs.boxShadow, "border-left-color": cs.borderLeftColor, "border-left-width": cs.borderLeftWidth };
    };
    const looks = links.map(look);
    const key = (l) => JSON.stringify(l);
    const counts = new Map();
    for (const l of looks) counts.set(key(l), (counts.get(key(l)) ?? 0) + 1);
    const common = [...counts.entries()].sort((a, b) => b[1] - a[1])[0];
    const marked = links.findIndex((a) => a.getAttribute("aria-current") === "page" || a.getAttribute("data-active") === "true" || a.getAttribute("data-state") === "active" || a.getAttribute("aria-selected") === "true");
    const odd = marked >= 0 ? marked : looks.findIndex((l) => key(l) !== common?.[0]);
    if (common && odd >= 0 && (marked >= 0 ? key(looks[odd]) !== common[0] : counts.get(key(looks[odd])) === 1)) {
      const decl = (l, keys) => keys.map((k) => `${k}:${l[k]}!important`).join(";");
      const base = JSON.parse(common[0]);
      const on = looks[odd];
      const diff = Object.keys(base).filter((k) => base[k] !== on[k]);
      links[odd].setAttribute("data-mk-was-on", "");
      const scope = sideSel ? `${sideSel} ` : "";
      out.push(`${scope}[data-screen]{${decl(base, diff)}}`, `${scope}[data-screen][aria-current="page"]{${decl(on, diff)}}`);
      // an accent bar drawn with ::before moves with it
      const pb = getComputedStyle(links[odd], "::before");
      if (pb.content !== "none" && pb.content !== "normal" && pb.position === "absolute") {
        out.push(`[data-mk-was-on]::before{display:none!important}`, `${scope}[data-screen][aria-current="page"]::before{display:block!important;content:"";position:absolute;left:${pb.left};top:${pb.top};bottom:${pb.bottom};width:${pb.width};background-color:${pb.backgroundColor};border-radius:${pb.borderRadius}}`);
      }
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
    // what the tool itself keeps as it is (a clock's labels, --literal text, a {{token}} the renderer fills) is not loose text; an svg
    // chart kept by --keep-svg keeps its axis words
    for (const n of rest) {
      if (!n.data.trim() || /\{\{/.test(n.data) || fixedNodes.has(n) || (box && box.contains(n))) continue;
      if (n.parentElement?.closest(keepSvg ? "svg,style,textarea,option" : "style,textarea,option")) continue;
      n.data = "";
    }
    for (const el of body.querySelectorAll("[aria-label],[aria-description],[aria-roledescription],[title],[alt]")) {
      for (const a of ["aria-label", "aria-description", "aria-roledescription", "title", "alt"]) if (el.hasAttribute(a) && !/\{\{/.test(el.getAttribute(a))) scrubAttr(el, a);
    }
    const used = new Set([...body.querySelectorAll("use")].map((u) => (u.getAttribute("href") ?? u.getAttribute("xlink:href") ?? "").replace(/^#/, "")));
    for (const sym of body.querySelectorAll("symbol")) if (!used.has(sym.id)) sym.remove();
  }
  // a narrow window has no room for a sidebar: its links become a strip of pills above the page
  if (mobileNav && sideSel) {
    const side = body.querySelector(sideSel);
    if (side) {
      side.setAttribute("data-mk-side", "");
      const strip = document.createElement("nav");
      strip.className = "mk-mnav";
      const seen = new Set();
      for (const a of body.querySelectorAll("a[data-nav]")) {
        if (seen.has(a.getAttribute("data-nav")) || !side.contains(a)) continue;
        seen.add(a.getAttribute("data-nav"));
        const c = a.cloneNode(true);
        for (const x of c.querySelectorAll("svg,img")) x.remove();
        c.removeAttribute("class");
        c.removeAttribute("style");
        strip.append(c);
      }
      side.parentElement.before(strip);
    }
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
    const marks = svg.querySelectorAll("path,rect,line,circle,polyline,polygon,ellipse").length;
    if (keepSvg && marks >= 3 && !svg.querySelector("image,foreignObject") && svg.outerHTML.length <= 60000 && r.width >= 60 && r.height >= 30) {
      // a chart: it keeps its shapes; the words on its axes become generic ticks (figures and dates stay, every other word goes)
      for (const t of svg.querySelectorAll("title,desc,animate,animateTransform,set")) t.remove();
      for (const t of svg.querySelectorAll("text,tspan")) {
        for (const n of [...t.childNodes]) if (n.nodeType === 3 && !/^[\s\d.,:/$€£¥%+\-−kKmMbB]*$|^\s*(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec|Mon|Tue|Wed|Thu|Fri|Sat|Sun)[a-z]*\.?\s*\d{0,4}\s*$/.test(n.data)) n.data = "";
      }
      svg.setAttribute("data-mk-chart", "");
      // it draws at the width it had here; on a narrower window it shrinks with its box instead of overflowing
      if (!svg.getAttribute("viewBox")) svg.setAttribute("viewBox", `0 0 ${Math.round(r.width)} ${Math.round(r.height)}`);
      svg.removeAttribute("width");
      svg.removeAttribute("height");
      svg.setAttribute("style", `${svg.getAttribute("style") ?? ""};width:100%;height:auto;max-width:100%`.replace(/^;/, ""));
      if (svg.parentElement && Math.abs(svg.parentElement.getBoundingClientRect().width - r.width) < 4) svg.parentElement.setAttribute("data-mk-chartbox", "");
    } else if (!svg.hasAttribute("data-mk-wordmark") && (svg.outerHTML.length > 40000 || (r.width >= 200 && r.height >= 120))) {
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
    if (sideNav > 0) el.removeAttribute("aria-current");
    if (scrub) {
      const own = (v) => /\{\{(?!s\d+\}\})/.test(v ?? "");
      for (const a of ["title", "aria-label", "aria-description", "aria-valuetext", "alt", "value", "name", "aria-roledescription"]) if (el.hasAttribute(a) && !own(el.getAttribute(a))) scrubAttr(el, a);
      for (const a of ["id", "for", "aria-labelledby", "aria-describedby", "aria-controls", "aria-owns", "data-key", "data-id", "headers"]) if (/\d{4,}/.test(el.getAttribute(a) ?? "") && !sheetText.includes(`#${el.getAttribute(a)}`)) scrubAttr(el, a);
      if (el.hasAttribute("placeholder") && !/\{\{s\d+\}\}/.test(el.getAttribute("placeholder"))) el.removeAttribute("placeholder");
      for (const a of [...el.attributes]) if (a.name.startsWith("data-") && a.name !== "data-nav" && !a.name.startsWith("data-mk") && !own(a.value) && !/^[\w-]{1,14}$/.test(a.value)) scrubAttr(el, a.name);
    }
  }
  if (scrub) {
    const used = new Set((out.join("\n").match(/\[(data-[\w-]+)/g) ?? []).map((m) => m.slice(1)));
    // the tool's own markers (a screen link, a clock's units and target) are no word of the page
    const keepData = (n) => used.has(n) || cssAttrs.has(n) || n.startsWith("data-mk") || n === "data-nav" || n === "data-screen" || n === "data-u" || n === "data-target";
    for (const el of [document.documentElement, body, ...body.querySelectorAll("*")]) {
      for (const a of [...el.attributes]) {
        if (/^(aria-label|aria-description|title|alt|value|content|label)$/.test(a.name) && /[a-z]/i.test(a.value) && !/\{\{/.test(a.value)) scrubAttr(el, a.name);
        // the screen links the tool numbered are data-nav="0", "1", ...; a page's own data-nav="products" is its words
        else if (a.name === "data-nav" && !/^\d+$/.test(a.value)) el.removeAttribute(a.name);
        else if (a.name.startsWith("data-") && !keepData(a.name)) scrubAttr(el, a.name);
        // a style rule may select on the attribute, so it stays, without what it carried (an iframe's markup, a caption)
        else if (a.name.startsWith("data-") && a.value.length > 24 && !sheetText.includes(`="${a.value}"`)) el.setAttribute(a.name, "");
      }
    }
  }
  if (scrub) {
    const own = (v) => /\{\{(?!s\d+\}\})/.test(v ?? "");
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
        if (own(a.value)) continue;
        if (/shopify|token|instance|pixel/i.test(a.name)) scrubAttr(el, a.name);
        else if (said.some((t) => v.includes(t)) || slugs.some((t) => v.includes(t)) || leak.test(a.value) || /\{\{s\d+\}\}/.test(a.value)) scrubAttr(el, a.name);
      }
    }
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
  const ctx = await browser.newContext({ viewport: { width, height: Number(flag("--height", 900)) }, deviceScaleFactor: 1, colorScheme: flag("--scheme", "light"), ...(flag("--storage", "") ? { storageState: flag("--storage", "") } : {}) });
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
  for (const step of flag("--click", "").split("||").filter(Boolean)) {
    await page.locator(step).first().click({ timeout: 10_000 }).catch((e) => console.error(`click ${step}: ${e.message.split("\n")[0]}`));
    await page.waitForTimeout(500);
  }
  if (flag("--wait", "")) await page.waitForTimeout(Number(flag("--wait", 0)));
  await page.evaluate(scrollThrough, args.includes("--stay-bottom"));
  raw = await page.evaluate(extractPage, { drop, sections, keep, list, unwrap, navText, animate, groupSel, paraSel, scrub, ...pageOpts, clock, dedupe, set, rows, rowFields, enable, navRow, replace, lens, tiles, wordmarks, splitGroups: args.includes("--split-groups"), flatten: flag("--flatten", ""), fluid: args.includes("--fluid-tiles"), clones, show, forbid: flag("--forbid", "").toLowerCase().split(",").filter(Boolean), sideNav, keepSvg, unclip, brandEl, roleRules, sideSel, mobileNav, navW, navLeft, brandNew });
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
// an app paints its ground on an inner container, not on body: the ground is the biggest filled area
if (sideNav > 0) {
  const ground = raw.samples
    .filter((s) => s.k === "bg" && (toOk(s.c)?.a ?? 0) >= 0.9)
    .sort((a, b) => b.w - a.w)[0];
  if (ground) raw.bodyBg = ground.c;
}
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
let curProp = ""; // the declaration being mapped: a dark panel and light text on it need the property to be told apart
const mixNeutral = (o) => {
  const span = fg.L - bg.L || 1;
  const s = (o.L - bg.L) / span;
  const at = (t) => (t < 0.015 ? "var(--mk-bg)" : t > 0.985 ? "var(--mk-text)" : `color-mix(in oklab, var(--mk-bg) ${num((1 - t) * 100)}%, var(--mk-text))`);
  let expr;
  if (s < -0.03) expr = bg.L > 0.5 ? "var(--mk-surface)" : "var(--mk-bg)";
  else if (s >= 1.0) expr = "var(--mk-text)";
  else expr = at(Math.min(1, Math.max(0, s)));
  // A dark page's panels are a few steps lighter than its ground; on a light project they need only a whisper of ink, so
  // the steps are compressed there (an app has many panels and lines). The project's own colour scheme picks.
  if (sideNav > 0 && bg.L < 0.5 && s >= -0.03 && s < 1.0) {
    const t = Math.min(1, Math.max(0, s));
    const f = t <= 0.4 ? 0.3 * t : 0.12 + ((t - 0.4) * 0.88) / 0.6;
    expr = `light-dark(${at(f)}, ${expr})`;
  } else if (sideNav > 0 && bg.L < 0.5 && s < -0.03) expr = "light-dark(var(--mk-surface), var(--mk-bg))";
  else if (sideNav > 0 && bg.L >= 0.5 && /^background|^--.*(bg|background|surface|panel)/i.test(curProp) && s > 0.45 && s < 1.0) {
    // a dark panel of a light page (a sidebar) stays a dark panel on a dark project
    expr = `light-dark(${expr}, ${at(Math.min(0.3, 1 - s))})`;
  } else if (sideNav > 0 && bg.L >= 0.5 && /^(color|fill|stroke)$|^--.*(text|foreground|fg)/i.test(curProp) && s < 0.3) {
    // and the light text on it stays light
    expr = `light-dark(${expr}, var(--mk-text))`;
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
    let data = null; // a page read in a signed-in browser brings the font bytes it already loaded (fontData: url -> base64); no request is made
    for (const u of urls) {
      const bytes = raw.fontData?.[new URL(u, f.base).href];
      if (bytes) {
        data = Buffer.from(bytes, "base64");
        got = u;
        break;
      }
      res = await fetch(new URL(u, f.base)).catch(() => null);
      if (res?.ok) {
        got = u;
        break;
      }
    }
    if (!data && !res?.ok) continue;
    const buf = data ?? Buffer.from(await res.arrayBuffer());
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
// the project's colour scheme (set on :root by the mock) decides light-dark(); the page's own would override it
if (sideNav > 0) root.walkDecls("color-scheme", (d) => void d.remove());
const stat = { mapped: 0, kept: 0 };
root.walkDecls((d) => {
  if (!propHasColour.test(d.prop)) return;
  if (d.prop.startsWith("--") && !/^(#|rgb|hsl|oklch|oklab|lab|lch|color\()/.test(d.value.trim()) && !colourRe.test(d.value)) return;
  colourRe.lastIndex = 0;
  let changed = false;
  const next = d.value.replace(colourRe, (tok) => {
    if (/var\(|from\s/.test(tok)) return tok;
    curProp = d.prop;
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
const MOBILE_NAV_CSS = `.mk-mnav{display:none}
@media(max-width:860px){[data-mk-side]{display:none!important}
.mk-mnav{display:flex;gap:6px;overflow-x:auto;padding:8px 10px;position:sticky;top:0;z-index:60;flex:none;box-sizing:border-box;width:100%;background:var(--mk-surface);border-bottom:1px solid color-mix(in oklab,var(--mk-text) 12%,transparent);scrollbar-width:none}
.mk-mnav a{display:block;white-space:nowrap;padding:8px 14px;border-radius:999px;font-size:14px;font-weight:500;line-height:1.1;font-family:inherit;color:var(--mk-text);text-decoration:none;background:color-mix(in oklab,var(--mk-text) 6%,transparent)}
.mk-mnav a[aria-current=page]{background:var(--mk-primary);color:var(--mk-on-primary)}}
`;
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
// A kept chart: colours in svg attributes cannot hold var(), so they move into the style attribute, mapped like the css.
// a chart drawn in one hue (a bar chart of one series) takes the project's primary colour, whatever hue it was made in
const chartHue = (svg) => {
  const hues = new Set();
  for (const [, v] of svg.matchAll(/\s(?:fill|stroke|stop-color)="([^"]*)"/g)) {
    const o = toOk(v.trim());
    if (o && o.a > 0.5 && o.C >= CH) hues.add(Math.round(o.h / 40));
  }
  return hues.size === 1 ? [...hues][0] : null;
};
const mapInline = (v) => v.replace(colourRe, (tok) => (/var\(|from\s/.test(tok) ? tok : (mapColour(tok)?.expr ?? tok)));
bodyHtml = bodyHtml.replace(/<svg\b[^>]*\bdata-mk-chart\b[\s\S]*?<\/svg>/g, (svg) => {
  const oneHue = chartHue(svg) !== null;
  const chartColour = (val) => {
    const m = mapColour(val);
    if (m || !oneHue) return m;
    const o = toOk(val);
    return o && o.a > 0.5 && o.C >= CH ? { expr: `oklch(from var(--mk-primary) ${num(o.L)} calc(${num(o.C)} * var(--mk-tint, 1)) h)` } : null;
  };
  return svg.replace(/<([a-zA-Z]+)\b([^>]*?)(\/?)>/g, (all, tag, attrs, close) => {
    if (/^(style|title|desc)$/i.test(tag)) return all;
    let style = (attrs.match(/\sstyle="([^"]*)"/) ?? [])[1] ?? "";
    let rest = attrs.replace(/\sstyle="[^"]*"/, "");
    let moved = false;
    rest = rest.replace(/\s(fill|stroke|stop-color|flood-color|color)="([^"]*)"/g, (a, prop, val) => {
      if (/^(none|currentColor|inherit|transparent)$/i.test(val.trim()) || /url\(/.test(val)) return a;
      const m = chartColour(val.trim());
      if (!m) return a;
      moved = true;
      style = `${prop}:${m.expr};${style}`;
      return "";
    });
    if (style) style = mapInline(style);
    if (!moved && style === ((attrs.match(/\sstyle="([^"]*)"/) ?? [])[1] ?? "")) return all;
    return `<${tag}${rest}${style ? ` style="${style.replace(/"/g, "'")}"` : ""}${close}>`;
  });
});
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
.mk-wm{color:var(--mk-text)}${keepSvg ? "\n[data-mk-chartbox]{width:100%!important;max-width:100%!important;height:auto!important}" : ""}${sideNav > 0 ? "\n[data-mk-v]{white-space:nowrap;max-width:100%;overflow:hidden;text-overflow:ellipsis}" : ""}${unclip ? "\n[data-mk-unclip]{height:auto!important;max-height:none!important;overflow:visible!important}\n[data-mk-unclip=h]{height:auto!important;min-height:100vh}" : ""}${mobileNav ? `\n${MOBILE_NAV_CSS}` : ""}${fixCss ? `\n${fixCss}` : ""}${args.includes("--still") ? "\n*,*::before,*::after{animation:none!important;transition:none!important}" : ""}</style>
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
if (scrub) {
  // text between tags and the values of attributes that are not ids or addresses (an attribute's own name is no text of the page)
  const page = [
    ...[...bodyHtml.matchAll(/>([^<]+)</g)].map((m) => m[1]),
    // a value that one of the template's own CSS selectors names ([data-kind="security"]) is in the repository already
    ...[...bodyHtml.matchAll(/\s(?!(?:class|id|style|for|href|src|srcset|aria-controls|aria-labelledby|aria-describedby)=)[\w:-]+="([^"]*)"/g)]
      .map((m) => m[1])
      .filter((v) => !css.includes(`="${v}"`) && !css.includes(`='${v}'`) && !css.includes(`=${v}]`)),
  ]
    .join(" \n ")
    .toLowerCase();
  const said = raw.slots.map((s) => s.text.toLowerCase()).filter((t) => t.length >= 6);
  const left = said.filter((t) => page.includes(t) || page.includes(t.replace(/&/g, "&amp;")));
  if (left.length) {
    const where = (t) => {
      const at = Math.max(page.indexOf(t), page.indexOf(t.replace(/&/g, "&amp;")));
      return `${JSON.stringify(t)} in …${page.slice(Math.max(0, at - 40), at + t.length + 20)}…`;
    };
    console.error(`${name}: the page still holds original text: ${[...new Set(left)].slice(0, 4).map(where).join(" | ")}; nothing is written`);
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
