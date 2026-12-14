#!/usr/bin/env node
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

const drop = ["[data-dev-chrome]", "nextjs-portal", "[data-nextjs-toast]", "#__next-build-watcher", "[id*=cookie i]", "[class*=cookie-banner i]", ...flagAll("--drop", ",").split(",").filter(Boolean)].join(",");
const sections = Number(flag("--sections", 0));
const keep = flag("--keep", "").split(",").filter(Boolean).map(Number);
const list = args.includes("--list");
const unwrap = flag("--unwrap", "");
const navText = flag("--nav-text", "");
const animate = !args.includes("--pause");
const groupSel = flag("--group", "");
const paraSel = flag("--para", "");
const scrub = args.includes("--scrub");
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
const fixCss = [flagAll("--css", "\n"), flagAll("--fix", "\n")].filter(Boolean).join("\n");
const clock = flag("--clock", "");
const dedupe = args.includes("--dedupe-copies");
const set = flag("--set", "").split("|").map((p) => p.split("=>").map((s) => s.trim())).filter((p) => p.length === 2 && p[0]);
const rows = flag("--rows", "");
const rowFields = flag("--row-fields", "").split(";").map((p) => [p.slice(0, p.indexOf("=")).trim(), p.slice(p.indexOf("=") + 1).trim()]).filter((p) => p[0] && p[1]);
const enable = flag("--enable", "");
const navRow = flag("--nav-row", "");
const replace = flag("--replace", "").split("|").map((p) => p.split("=>").map((s) => s.trim())).filter((p) => p.length === 2 && p[0]);
const roleRules = flagAll("--role", "||")
  .split("||")
  .filter(Boolean)
  .map((r) => {
    const role = r.slice(r.lastIndexOf("=>") + 2).trim();
    return [r.slice(0, r.lastIndexOf("=>")).trim(), role.replace(/:first$/, ""), role.endsWith(":first")];
  });
const lens = flag("--lens", "")
  .split(";")
  .filter(Boolean)
  .map((p) => [p.slice(0, p.lastIndexOf("=")), Number(p.slice(p.lastIndexOf("=") + 1))]);
const tiles = flag("--tiles", "");
const wordmarks = flag("--wordmarks", "");
const show = flag("--show", "");
const clones = flag("--clone", "").split(";").filter(Boolean).map((p) => p.split("=>").map((s) => s.trim()));
const sideNav = Number(flag("--side-nav", 0));
const keepSvg = args.includes("--keep-svg");
const unclip = args.includes("--unclip");
const brandEl = flag("--brand-el", "");
const sideSel = flag("--side", "");
const mobileNav = args.includes("--mobile-nav");
const brandNew = flag("--brand-new", "");
const navW = Number(flag("--nav-w", 80));
const navLeft = Number(flag("--nav-left", 330));

const scrollThrough = async (stay) => {
  const h = document.documentElement.scrollHeight;
  for (let y = 0; y < h; y += 500) {
    window.scrollTo(0, y);
    await new Promise((r) => setTimeout(r, 60));
  }
  if (!stay) window.scrollTo(0, 0);
  await new Promise((r) => setTimeout(r, 400));
};

const extractPage = async ({ drop, sections, keep, list, unwrap, navText, animate, groupSel, paraSel, scrub = false, nav, navExtra = [], brand: brandSel = "", brandAdd = "", brandBar = "", blank = "", merge = "", literal = "", stripAttrs = [], solo = "", placeholders = false, clock = "", dedupe = false, set = [], rows = "", rowFields = [], enable = "", navRow = "", replace = [], lens = [], tiles = "", wordmarks = "", splitGroups = false, flatten = "", fluid = false, clones = [], show = "", forbid = [], sideNav = 0, keepSvg = false, unclip = false, brandEl = "", roleRules = [], sideSel = "", mobileNav = false, navW = 80, navLeft = 330, brandNew = "" }) => {
  const tileBox = (r) => (fluid ? `width:100%;max-width:${Math.round(r.width)}px;height:auto;aspect-ratio:${Math.round(r.width)}/${Math.max(1, Math.round(r.height))}` : `width:${Math.round(r.width)}px;height:${Math.round(r.height)}px`);
  const body = document.body;
  for (const el of body.querySelectorAll(drop)) el.remove();
  const sheetText = scrub
    ? [...document.styleSheets].map((s) => { try { return [...s.cssRules].map((r) => r.cssText).join("\n"); } catch { return ""; } }).join("\n")
    : "";
  const cssAttrs = new Set([...sheetText.matchAll(/\[\s*([\w:-]+)/g)].map((m) => m[1].toLowerCase()));
  const scrubAttr = (el, name) => {
    const v = el.getAttribute(name) ?? "";
    if (cssAttrs.has(name.toLowerCase()) && v.length >= 3 && [`="${v}"`, `='${v}'`, `=${v}]`, `="${v}" `, `*="${v}`].some((s) => sheetText.includes(s))) return;
    if (cssAttrs.has(name.toLowerCase())) el.setAttribute(name, "");
    else el.removeAttribute(name);
  };
  if (flatten) for (const el of body.querySelectorAll(flatten)) el.textContent = el.textContent.replace(/\s+/g, " ").trim();
  if (tiles) for (const el of body.querySelectorAll(tiles)) el.classList.add("mk-ph");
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
  const box = clock ? body.querySelector(clock) : null;
  if (box) {
    const U = [["d", "Days"], ["h", "Hours"], ["m", "Minutes"], ["s", "Seconds"]];
    const leaf = (e) => e && !e.children.length && e.textContent.trim();
    const nums = [...box.querySelectorAll("*")].filter((e) => leaf(e) && /^\d+$/.test(e.textContent.trim()));
    if (nums.length) {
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
  const inWall = (el) => {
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
    const own = (owner && navItems.has(owner)) || (solo && el.closest(solo) && !el.closest("h1,h2,h3,h4,h5,h6,p"));
    if (own && !groups.has(el)) groups.set(el, groups.size);
    slots.push({ i: slots.length, role, text, top: Math.round(top), fs: Math.round(fs), link: !!el.closest("a"), g: own ? groups.get(el) : groupOf(el), nav, lenAs, node: n });
  }
  if (placeholders) {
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
  for (let k = 1; k < slots.length; k++) {
    const prev = slots[k - 1];
    const cur = slots[k];
    if (["title", "display", "heading", "lede"].includes(cur.role) && cur.role === prev.role && cur.fs === prev.fs && cur.top - prev.top >= 0 && cur.top - prev.top <= cur.fs * 1.8) cur.g = prev.g;
  }
  const lede = slots.find((s) => s.role === "para" && titleTop !== null && s.top >= titleTop && s.top < titleTop + 420);
  if (lede) lede.role = "lede";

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
      const pb = getComputedStyle(links[odd], "::before");
      if (pb.content !== "none" && pb.content !== "normal" && pb.position === "absolute") {
        out.push(`[data-mk-was-on]::before{display:none!important}`, `${scope}[data-screen][aria-current="page"]::before{display:block!important;content:"";position:absolute;left:${pb.left};top:${pb.top};bottom:${pb.bottom};width:${pb.width};background-color:${pb.backgroundColor};border-radius:${pb.borderRadius}}`);
      }
    }
  }

  const families = new Map();
  for (const n of textNodes) {
    const el = n.parentElement;
    if (!el) continue;
    const fam = getComputedStyle(el).fontFamily.split(",")[0].replace(/["']/g, "").trim();
    families.set(fam, (families.get(fam) ?? 0) + n.data.trim().length);
  }

  for (const el of body.querySelectorAll("script,noscript,iframe,object,embed,audio,template,link,meta,style,source,track,dialog:not([open])")) el.remove();
  slots.splice(0, slots.length, ...slots.filter((s) => body.contains(s.node)));
  slots.forEach((s, i) => (s.i = i));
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
      const d = document.createElement("div");
      d.className = pic.className;
      d.setAttribute("style", (pic.getAttribute("style") ?? "").replace(/background(-image)?:[^;]*;?/g, ""));
      d.append(...pic.childNodes);
      pic.replaceWith(d);
    } else pic.replaceWith(...pic.childNodes);
  }
  for (const svg of [...body.querySelectorAll("svg")]) {
    const r = svg.getBoundingClientRect();
    const marks = svg.querySelectorAll("path,rect,line,circle,polyline,polygon,ellipse").length;
    if (keepSvg && marks >= 3 && !svg.querySelector("image,foreignObject") && svg.outerHTML.length <= 60000 && r.width >= 60 && r.height >= 30) {
      for (const t of svg.querySelectorAll("title,desc,animate,animateTransform,set")) t.remove();
      for (const t of svg.querySelectorAll("text,tspan")) {
        for (const n of [...t.childNodes]) if (n.nodeType === 3 && !/^[\s\d.,:/$€£¥%+\-−kKmMbB]*$|^\s*(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec|Mon|Tue|Wed|Thu|Fri|Sat|Sun)[a-z]*\.?\s*\d{0,4}\s*$/.test(n.data)) n.data = "";
      }
      svg.setAttribute("data-mk-chart", "");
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
      else if (a.name.startsWith("data-") && /^\s*(https?:)?\/\//.test(a.value)) el.removeAttribute(a.name);
    }
    if (el.tagName === "A") el.setAttribute("href", "#");
    if (el.tagName === "FORM") el.setAttribute("action", "#");
    if (el.hasAttribute("style")) {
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
    const keepData = (n) => used.has(n) || cssAttrs.has(n) || n.startsWith("data-mk") || n === "data-nav" || n === "data-screen" || n === "data-u" || n === "data-target";
    for (const el of [document.documentElement, body, ...body.querySelectorAll("*")]) {
      for (const a of [...el.attributes]) {
        if (/^(aria-label|aria-description|title|alt|value|content|label)$/.test(a.name) && /[a-z]/i.test(a.value) && !/\{\{/.test(a.value)) scrubAttr(el, a.name);
        else if (a.name === "data-nav" && !/^\d+$/.test(a.value)) el.removeAttribute(a.name);
        else if (a.name.startsWith("data-") && !keepData(a.name)) scrubAttr(el, a.name);
        else if (a.name.startsWith("data-") && a.value.length > 24 && !sheetText.includes(`="${a.value}"`)) el.setAttribute(a.name, "");
      }
    }
  }
  if (scrub) {
    const own = (v) => /\{\{(?!s\d+\}\})/.test(v ?? "");
    const said = [...new Set(slots.map((s) => s.text.toLowerCase()).filter((t) => t.length >= 6))];
    const slugs = said.map((t) => t.replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "")).filter((t) => t.length >= 6);
    const leak = /^\s*[[{]|^\s*(https?:)?\/\/|(^|[\s"'(])\/[\w.-]+\/|\.(jpe?g|png|webp|gif|svg|avif)(\?|$|\s)/i;
    for (const el of [document.documentElement, body, ...body.querySelectorAll("*")]) {
      if (el === document.documentElement || el === body) {
        const kept = [...el.classList].filter((c) => !slugs.some((s) => s.includes("-") && c.toLowerCase().includes(s)) && !forbid.some((w) => c.toLowerCase().includes(w)));
        if (kept.length !== el.classList.length) el.setAttribute("class", kept.join(" "));
        continue;
      }
      for (const a of [...el.attributes]) {
        if (/^(class|id|style|href|src|srcset|viewbox|d|data-nav|data-mk|width|height)$/i.test(a.name)) continue;
        const v = a.value.toLowerCase();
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
  const ctx = await browser.newContext({ viewport: { width, height: Number(flag("--height", 900)) }, deviceScaleFactor: 1, colorScheme: flag("--scheme", "light"), ...(flag("--storage", "") ? { storageState: flag("--storage", "") } : {}) });
  if (args.includes("--no-scripts")) await ctx.route("**/*", (r) => (r.request().resourceType() === "script" ? r.abort() : r.continue()));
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
  if (flag("--dump-raw", "")) writeFileSync(flag("--dump-raw", ""), JSON.stringify(raw));
}

const toOk = (s) => {
  const c = parseColor(s);
  if (!c) return null;
  const o = okl(c);
  return { L: o.l ?? 0, C: o.c ?? 0, h: o.h ?? 0, a: o.alpha ?? 1 };
};
const hueD = (a, b) => Math.min(Math.abs(a - b), 360 - Math.abs(a - b));
const CH = 0.055;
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
  if (sideNav > 0 && bg.L < 0.5 && s >= -0.03 && s < 1.0) {
    const t = Math.min(1, Math.max(0, s));
    const f = t <= 0.4 ? 0.3 * t : 0.12 + ((t - 0.4) * 0.88) / 0.6;
    expr = `light-dark(${at(f)}, ${expr})`;
  } else if (sideNav > 0 && bg.L < 0.5 && s < -0.03) expr = "light-dark(var(--mk-surface), var(--mk-bg))";
  else if (sideNav > 0 && bg.L >= 0.5 && /^background|^--.*(bg|background|surface|panel)/i.test(curProp) && s > 0.45 && s < 1.0) {
    expr = `light-dark(${expr}, ${at(Math.min(0.3, 1 - s))})`;
  } else if (sideNav > 0 && bg.L >= 0.5 && /^(color|fill|stroke)$|^--.*(text|foreground|fg)/i.test(curProp) && s < 0.3) {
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
    const near = STRONG(o) && Math.abs(ref.L - o.L) < 0.05 && Math.abs(ref.C - o.C) < 0.05;
    const base = near ? `var(--mk-${role})` : `oklch(from var(--mk-${role}) ${num(o.L)} calc(${num(o.C)} * var(--mk-tint, 1)) h)`;
    const expr = o.a < 0.999 ? `color-mix(in oklab, ${base} ${num(o.a * 100)}%, transparent)` : base;
    return { expr, role, near };
  }
  return null;
};
const colourRe = /(#[0-9a-f]{3,8}\b|\b(?:rgba?|hsla?|hwb|lab|lch|oklab|oklch|color)\([^()]*(?:\([^()]*\)[^()]*)*\)|\b(?:white|black)\b)/gi;
const propHasColour = /^(color|background|background-color|background-image|border(-[a-z]+)*(-color)?|outline(-color)?|fill|stroke|box-shadow|text-shadow|text-decoration(-color)?|caret-color|accent-color|column-rule(-color)?|--.*)$/;

const cssText = raw.css.join("\n");
const root = postcss.parse(args.includes("--tw-opacity") ? cssText.replace(/\/\s*var\(--tw-[a-z-]*opacity\)/g, "/ 1") : cssText);
let fontBytes = 0;
const fontCss = [];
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
let css = root.toString().replace(/url\(\s*(["']?)(?!data:)[^)]*\1\s*\)/g, `url("${PLACEHOLDER_SVG(8, 8)}")`);
css = css.replace(/@import[^;]+;/g, "");
const kept = new Set([...css.matchAll(/animation(?:-name)?\s*:\s*([^;}{]+)/g)].flatMap((m) => m[1].split(/[\s,]+/)));
css = css.replace(/@keyframes\s+([\w-]+)\s*\{(?:[^{}]*\{[^{}]*\})*[^{}]*\}/g, (all, n) => (kept.has(n) ? all : ""));

const MOBILE_NAV_CSS = `.mk-mnav{display:none}
@media(max-width:860px){[data-mk-side]{display:none!important}
.mk-mnav{display:flex;gap:6px;overflow-x:auto;padding:8px 10px;position:sticky;top:0;z-index:60;flex:none;box-sizing:border-box;width:100%;background:var(--mk-surface);border-bottom:1px solid color-mix(in oklab,var(--mk-text) 12%,transparent);scrollbar-width:none}
.mk-mnav a{display:block;white-space:nowrap;padding:8px 14px;border-radius:999px;font-size:14px;font-weight:500;line-height:1.1;font-family:inherit;color:var(--mk-text);text-decoration:none;background:color-mix(in oklab,var(--mk-text) 6%,transparent)}
.mk-mnav a[aria-current=page]{background:var(--mk-primary);color:var(--mk-on-primary)}}
`;
let bodyHtml = raw.body.replace(/__PH_(\d+)_(\d+)__/g, (_, w, h) => PLACEHOLDER_SVG(Number(w), Number(h)));
if (args.includes("--inline-colours")) {
  const inline = (v) =>
    v.replace(colourRe, (tok) => {
      if (/var\(|from\s/.test(tok)) return tok;
      return mapColour(tok)?.expr ?? tok;
    });
  bodyHtml = bodyHtml.replace(/ style="([^"]*)"/g, (_, v) => ` style="${inline(v)}"`);
}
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
for (const pair of flag("--rename", "").split("||").filter(Boolean)) {
  const [from, to] = pair.split("=>");
  doc = doc.replace(new RegExp(from, "gi"), (m) => (m[0] !== m[0].toLowerCase() ? to[0].toUpperCase() + to.slice(1) : to));
}
if (scrub) {
  const page = [
    ...[...bodyHtml.matchAll(/>([^<]+)</g)].map((m) => m[1]),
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
for (const w of flag("--forbid", "").split(",").filter(Boolean)) {
  const at = doc.toLowerCase().indexOf(w.toLowerCase());
  if (at >= 0) {
    console.error(`${name}: the page still holds "${w}"${scrub ? ` (…${doc.slice(Math.max(0, at - 50), at + w.length + 30).replace(/\s+/g, " ")}…)` : ""}; nothing is written`);
    process.exit(3);
  }
}
mkdirSync(outDir, { recursive: true });
writeFileSync(path.join(outDir, `${name}.html.gz`), gzipSync(doc, { level: 9 }));
writeFileSync(path.join(outDir, `${name}.slots.json`), JSON.stringify(raw.slots.map(({ i, role, len, g, nav }) => ({ i, role, len: Math.max(len, minLen[role] ?? 0), g, ...(nav === undefined ? {} : { nav }) }))));
if (args.includes("--plain")) writeFileSync(path.join(outDir, `${name}.html`), doc);
const hex = (o) => (o ? `oklch(${num(o.L)} ${num(o.C)} ${Math.round(o.h)})` : null);
writeFileSync(
  path.join(outDir, `${name}.palette.json`),
  JSON.stringify({ source: flag("--source", url), bg: hex(bg), text: hex(fg), primary: hex(roles.primary), secondary: hex(roles.secondary), accent: hex(roles.accent), colours: stat }, null, 1),
);
console.log(`${name}: html ${(doc.length / 1024).toFixed(0)} KB (css ${(css.length / 1024).toFixed(0)} KB, fonts ${(fontBytes / 1024).toFixed(0)} KB), ${raw.slots.length} slots, colours mapped ${stat.mapped}, kept ${stat.kept}`);
console.log("palette", { bg: hex(bg), text: hex(fg), primary: hex(roles.primary), secondary: hex(roles.secondary), accent: hex(roles.accent) });
