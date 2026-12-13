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
const rawFile = flag("--raw", "");
const [url, outDir] = args.filter((a, i) => !a.startsWith("--") && !(i > 0 && args[i - 1].startsWith("--")));
if (!args.includes("--print-extract") && (!outDir || (!url && !rawFile))) {
  console.error("usage: snapshot.mjs <url> <out-dir> [--width 1280] [--name id]   (or --raw file.json <ignored> <out-dir> --name id)");
  process.exit(2);
}
const width = Number(flag("--width", 1280));
const name = flag("--name", url && url !== "-" ? new URL(url).hostname.replace(/^www\./, "").replace(/\W+/g, "-") : "page");

const okl = converter("oklch");
const FONT_BUDGET = 260_000;
const PLACEHOLDER_SVG = (w, h) =>
  `data:image/svg+xml,${encodeURIComponent(
    `<svg xmlns='http://www.w3.org/2000/svg' width='${w}' height='${h}' viewBox='0 0 ${w} ${h}'><rect width='100%' height='100%' fill='%23808080' fill-opacity='.16'/></svg>`.replace(/%23/g, "#"),
  )}`;

// dev overlays and consent walls that are not part of the page's design
const drop = ["[data-dev-chrome]", "nextjs-portal", "[data-nextjs-toast]", "#__next-build-watcher", "[id*=cookie i]", "[class*=cookie-banner i]", ...flag("--drop", "").split(",").filter(Boolean)].join(",");
const sections = Number(flag("--sections", 0));
// --keep 0,2,-1 keeps those sections (negative counts from the end); --list prints the sections so you can choose
const keep = flag("--keep", "").split(",").filter(Boolean).map(Number);
const list = args.includes("--list");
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
const extractPage = async ({ drop, sections, keep, list, forcedRoles = [], lens = [], tiles = "", wordmarks = "", splitGroups = false, flatten = "", fluid = false, scrub = false }) => {
  const tileBox = (r) => (fluid ? `width:100%;max-width:${Math.round(r.width)}px;height:auto;aspect-ratio:${Math.round(r.width)}/${Math.max(1, Math.round(r.height))}` : `width:${Math.round(r.width)}px;height:${Math.round(r.height)}px`);
  const body = document.body;
  for (const el of body.querySelectorAll(drop)) el.remove();
  if (flatten) for (const el of body.querySelectorAll(flatten)) el.textContent = el.textContent.replace(/\s+/g, " ").trim();
  if (tiles) for (const el of body.querySelectorAll(tiles)) el.classList.add("mk-ph");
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
    const g = el.closest("h1,h2,h3,h4,h5,h6,p,blockquote,figcaption") ?? el.closest("a,button") ?? el;
    if (!groups.has(g)) groups.set(g, groups.size);
    return groups.get(g);
  };
  for (const n of textNodes) {
    const el = n.parentElement;
    if (!el || el.closest("script,style,noscript,svg,textarea,select,option,template,head")) continue;
    const text = n.data.trim();
    if (!text) continue;
    const cs = getComputedStyle(el);
    if (isHidden(cs) && !el.closest("nav,header")) continue;
    const r = el.getBoundingClientRect();
    const top = r.top + scrollY;
    const fs = parseFloat(cs.fontSize);
    const inHead = !!el.closest("header,nav,[role=navigation]") && top < 160;
    let role;
    if (brand && brand.contains(el)) role = "brand";
    else if (el.closest(".mk-wm")) role = "wordmark";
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
      else if (fs >= 30) role = "display";
      else if (/\d/.test(text) && text.length <= 24 && (text.match(/\d/g) ?? []).length >= text.replace(/[\d\W_]/g, "").length * 0.5) role = "value";
      else if ((cs.textTransform === "uppercase" || parseFloat(cs.letterSpacing) > 0.8) && text.length < 40) role = "eyebrow";
      else if (text.length > 70) role = "para";
      else role = "text";
    }
    if (role !== "brand" && role !== "wordmark" && role !== "nav") for (const [sel, forced] of forcedRoles) if (el.closest(sel)) role = forced;
    if (role === "title" && titleTop === null) titleTop = top;
    let nav;
    if (role === "nav") {
      const a = el.closest("a");
      if (a) {
        if (!a.hasAttribute("data-nav")) a.setAttribute("data-nav", String(navCount++));
        nav = Number(a.getAttribute("data-nav"));
      }
    }
    const lenAs = lens.find(([sel]) => el.closest(sel))?.[1];
    slots.push({ i: slots.length, role, text, top: Math.round(top), fs: Math.round(fs), link: !!el.closest("a"), g: groupOf(el), nav, lenAs, node: n });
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
  for (const s of slots) {
    const lead = s.node.data.match(/^\s*/)[0];
    const trail = s.node.data.match(/\s*$/)[0];
    s.node.data = `${lead}{{s${s.i}}}${trail}`;
    delete s.node;
  }
  for (const el of body.querySelectorAll("script,noscript,iframe,object,embed,audio,template,link,meta,style,source,track,dialog:not([open])")) el.remove();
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
      if (/^on/i.test(a.name) || a.name === "nonce" || a.name === "integrity" || a.name === "target" || a.name === "rel" || a.name === "ping") el.removeAttribute(a.name);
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
  const attrs = (el) => [...el.attributes].filter((a) => !/^(on|style$)/.test(a.name)).map((a) => `${a.name}="${a.value.replace(/"/g, "&quot;")}"`).join(" ");
  return {
    title: document.title,
    htmlAttrs: attrs(document.documentElement),
    bodyAttrs: attrs(body),
    bodyStyle: body.getAttribute("style") ?? "",
    body: body.innerHTML,
    css: out,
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
  const page = await ctx.newPage();
  if (list) page.on("console", (m) => console.log(m.text()));
  await page.goto(url, { waitUntil: "networkidle", timeout: 60_000 }).catch(() => {});
  await page.addStyleTag({ content: "*,*::before,*::after{animation-play-state:paused!important}" }).catch(() => {});
  await page.evaluate(scrollThrough, args.includes("--stay-bottom"));
  raw = await page.evaluate(extractPage, { drop, sections, keep, list, forcedRoles, lens, tiles, wordmarks, splitGroups: args.includes("--split-groups"), flatten: flag("--flatten", ""), fluid: args.includes("--fluid-tiles"), scrub: args.includes("--scrub") });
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

const root = postcss.parse(raw.css.join("\n"));
// fonts: keep only faces the page draws, as data URIs, within a budget
let fontBytes = 0;
const fontCss = [];
const wanted = new Set(raw.families.filter(([, n]) => n > 0).map(([f]) => f));
for (const f of raw.fonts) {
  if (!wanted.has(f.family)) continue;
  if (f.range && !/U\+0(000|020)?-?/i.test(f.range) && !/U\+0000-00FF/i.test(f.range)) continue;
  const m = f.src.match(/url\(["']?([^"')]+\.woff2)[^)]*\)/i) ?? f.src.match(/url\(["']?([^"')]+\.(?:woff|ttf|otf))[^)]*\)/i);
  if (!m) continue;
  try {
    const res = await fetch(new URL(m[1], f.base));
    if (!res.ok) continue;
    const buf = Buffer.from(await res.arrayBuffer());
    if (fontBytes + buf.length > FONT_BUDGET || buf.length > 190_000) continue;
    fontBytes += buf.length;
    const fmt = /woff2/i.test(m[1]) ? "woff2" : /woff/i.test(m[1]) ? "woff" : "truetype";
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
const doc = `<!doctype html>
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
.mk-wm{color:var(--mk-text)}${flag("--css", "") ? "\n" + flag("--css", "") : ""}${args.includes("--still") ? "\n*,*::before,*::after{animation:none!important;transition:none!important}" : ""}</style>
</head>
<body ${raw.bodyAttrs}${raw.bodyStyle ? ` style="${raw.bodyStyle.replace(/"/g, "&quot;")}"` : ""}>
${bodyHtml}
</body>
</html>
`;
// --forbid a,b: words that must not be in the page (a signed-in account's names); nothing is written when one is
for (const w of flag("--forbid", "").split(",").filter(Boolean)) {
  if (doc.toLowerCase().includes(w.toLowerCase())) {
    console.error(`${name}: the page still holds "${w}"; nothing is written`);
    process.exit(3);
  }
}
mkdirSync(outDir, { recursive: true });
writeFileSync(path.join(outDir, `${name}.html.gz`), gzipSync(doc, { level: 9 }));
// the repository keeps no word of the original page: a slot is its role and the length of what stood there
writeFileSync(path.join(outDir, `${name}.slots.json`), JSON.stringify(raw.slots.map(({ i, role, len, g, nav }) => ({ i, role, len, g, ...(nav === undefined ? {} : { nav }) }))));
if (args.includes("--plain")) writeFileSync(path.join(outDir, `${name}.html`), doc);
const hex = (o) => (o ? `oklch(${num(o.L)} ${num(o.C)} ${Math.round(o.h)})` : null);
writeFileSync(
  path.join(outDir, `${name}.palette.json`),
  JSON.stringify({ source: flag("--source", url), bg: hex(bg), text: hex(fg), primary: hex(roles.primary), secondary: hex(roles.secondary), accent: hex(roles.accent), colours: stat }, null, 1),
);
console.log(`${name}: html ${(doc.length / 1024).toFixed(0)} KB (css ${(css.length / 1024).toFixed(0)} KB, fonts ${(fontBytes / 1024).toFixed(0)} KB), ${raw.slots.length} slots, colours mapped ${stat.mapped}, kept ${stat.kept}`);
console.log("palette", { bg: hex(bg), text: hex(fg), primary: hex(roles.primary), secondary: hex(roles.secondary), accent: hex(roles.accent) });
