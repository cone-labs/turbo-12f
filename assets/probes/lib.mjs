import { chromium } from '@playwright/test'
import { inflateSync } from 'node:zlib'

// Shared by controls.mjs, idle-game.mjs and reach.mjs. The factory joins this file in front of a probe, so a probe has no import of it.

const APP = process.env.APP
const SHOTS = process.env.SHOTS || '/tmp'
const SIZES = [{ width: 1280, height: 800 }, { width: 375, height: 740 }]
const SETTLE = Number(process.env.T12_PROBE_SETTLE_MS || 2000)
const STEP_SETTLE = Math.min(SETTLE, 800)
const EXPECTED = (() => { try { const v = JSON.parse(process.env.T12_SCREENS || '[]'); return Array.isArray(v) ? v : [] } catch { return [] } })()
const sleep = ms => new Promise(r => setTimeout(r, ms))
const sizeName = s => `${s.width}x${s.height}`
const quoted = s => `"${s}"`

function installProbe() {
  const norm = s => (s || '').replace(/\s+/g, ' ').trim()
  const CONTROLS = 'button,a[href],[role=button],[role=link],input[type=button],input[type=submit],input[type=reset],summary'
  const shown = el => {
    const r = el.getBoundingClientRect()
    if (r.width <= 0 || r.height <= 0) return false
    return el.checkVisibility ? el.checkVisibility({ checkOpacity: true, checkVisibilityCSS: true, opacityProperty: true, visibilityProperty: true }) : true
  }
  const labelOf = el => norm(el.getAttribute('aria-label')) || norm(el.innerText) || norm(el.value) || norm(el.getAttribute('title')) || norm(el.querySelector('img[alt]')?.getAttribute('alt'))
  const pathOf = el => {
    const parts = []
    for (let e = el; e && e !== document.body; e = e.parentElement) {
      parts.push(e.tagName + (e.parentElement ? Array.prototype.indexOf.call(e.parentElement.children, e) : 0))
    }
    return parts.reverse().join('>')
  }
  const usable = () => [...document.querySelectorAll(CONTROLS)].filter(el =>
    shown(el) && !el.disabled && el.getAttribute('aria-disabled') !== 'true' && !el.closest('[inert]') && labelOf(el))
  const kindOf = el => (el.getAttribute('role') || el.tagName).toLowerCase()
  const AUDIO = /\b(mute|unmute|sound|audio|music|volume|sfx)\b/i

  const additions = [], touched = []
  const keyOf = el => el.tagName + '.' + String(el.getAttribute?.('id') || el.getAttribute?.('class') || '').slice(0, 60)
  new MutationObserver(list => {
    for (const m of list) {
      if (m.type === 'childList') {
        for (const n of m.addedNodes) {
          if (n.nodeType !== 1) continue
          const t = norm(n.textContent)
          if (t) additions.push(t.slice(0, 80))
        }
      } else if (m.type === 'attributes' && m.target.nodeType === 1) {
        touched.push(keyOf(m.target) + '@' + m.attributeName)
      }
    }
  }).observe(document, { childList: true, subtree: true, attributes: true })

  window.__t12 = {
    mark() { additions.length = 0; touched.length = 0 },
    added() { return { additions: [...additions], touched: touched.filter(t => !t.endsWith('@data-t12-probe')) } },
    scan() {
      const headingEl = [...document.querySelectorAll('h1')].find(shown) || [...document.querySelectorAll('h2,[role=heading]')].find(shown)
      const seen = new Map()
      const controls = usable().map(el => {
        const label = labelOf(el)
        const nth = seen.get(label) || 0
        seen.set(label, nth + 1)
        const anchor = el.closest('a[href]')
        let external = false, selfLink = false
        if (anchor) {
          const u = new URL(anchor.href, location.href)
          external = u.origin !== location.origin || anchor.hasAttribute('download') || (anchor.target === '_blank')
          selfLink = !external && u.pathname + u.search === location.pathname + location.search && u.hash === ''
        }
        const formInvalid = !!el.form && (el.type === 'submit' || (el.tagName === 'BUTTON' && !el.getAttribute('type'))) && !el.form.checkValidity()
        const audio = AUDIO.test(label + ' ' + (el.getAttribute('title') || ''))
        const selected = ['aria-pressed', 'aria-selected', 'aria-checked'].some(a => el.getAttribute(a) === 'true') || (el.hasAttribute('aria-current') && el.getAttribute('aria-current') !== 'false')
        return { label, nth, kind: kindOf(el), external, selfLink, formInvalid, audio, selected }
      })
      const leaves = {}
      let n = 0
      const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_ELEMENT)
      for (let el = walker.nextNode(); el && n < 400; el = walker.nextNode()) {
        if (/^(SCRIPT|STYLE|NOSCRIPT|TEMPLATE)$/.test(el.tagName)) continue
        const own = norm([...el.childNodes].filter(c => c.nodeType === 3).map(c => c.textContent).join(' '))
        if (own && shown(el)) { leaves[pathOf(el)] = own; n++ }
      }
      const states = [...document.querySelectorAll('[aria-pressed],[aria-expanded],[aria-selected],[aria-checked],[aria-current],input[type=checkbox],input[type=radio],details')].map(el =>
        pathOf(el) + ':' + ['aria-pressed', 'aria-expanded', 'aria-selected', 'aria-checked', 'aria-current'].map(a => el.getAttribute(a)).join('/') + ':' + (el.checked ?? el.open ?? ''))
      return {
        path: location.pathname + location.search + location.hash,
        heading: norm(headingEl?.innerText),
        controls,
        leaves,
        states,
        scroll: Math.round(scrollY),
        text: norm(document.body.innerText).slice(0, 6000),
        marks: [...document.querySelectorAll('[data-screen],[data-testid],[id],[aria-label]')].slice(0, 300).map(el =>
          [el.getAttribute('data-screen'), el.getAttribute('data-testid'), el.id, el.getAttribute('aria-label')].filter(Boolean).join(' ')).join(' '),
      }
    },
    tag(label, nth) {
      document.querySelectorAll('[data-t12-probe]').forEach(e => e.removeAttribute('data-t12-probe'))
      const el = usable().filter(e => labelOf(e) === label)[nth]
      if (!el) return false
      el.setAttribute('data-t12-probe', '1')
      return true
    },
    counters() {
      const out = []
      const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_ELEMENT)
      for (let el = walker.nextNode(); el; el = walker.nextNode()) {
        if (!shown(el) || el.children.length > 0) continue
        const t = norm(el.textContent)
        const own = /^(?:(.{0,30}?)\s*:\s*|((?:score|points?)\s+))?(\d{1,5})$/i.exec(t)
        if (!own) continue
        const parent = el.parentElement
        const around = parent ? norm([...parent.childNodes].filter(n => n !== el).map(n => n.textContent).join(' ')).slice(0, 40) : ''
        const before = norm(el.previousElementSibling?.textContent).slice(0, 40)
        const label = norm(own[1] || own[2]) || before || around || el.getAttribute('data-testid') || el.getAttribute('aria-label') || ''
        const context = [el.getAttribute('data-testid'), el.getAttribute('aria-label'), el.id, own[1] || own[2], before, around].filter(Boolean).join(' | ')
        out.push({ value: Number(own[3]), label, context })
      }
      return out
    },
  }
}

function sigOf(scan) {
  return scan.path + '|' + scan.heading + '|' + scan.controls.map(c => c.label).sort().join('\u0001')
}

async function api(page, name, ...args) {
  return page.evaluate(([n, a]) => window.__t12[n](...a), [name, args])
}

async function scanPage(page) {
  for (let i = 0; ; i++) {
    try {
      const s = await api(page, 'scan')
      s.sig = sigOf(s)
      return s
    } catch (e) {
      if (i >= 3) throw e
      await sleep(300)
    }
  }
}

async function pixels(page) {
  return page.screenshot({ animations: 'allow' })
}

function rawPixels(png) {
  const width = png.readUInt32BE(16), channels = png[25] === 6 ? 4 : 3
  const idat = []
  for (let at = 8; at < png.length;) {
    const len = png.readUInt32BE(at), type = png.toString('latin1', at + 4, at + 8)
    if (type === 'IDAT') idat.push(png.subarray(at + 8, at + 8 + len))
    at += 12 + len
  }
  const data = inflateSync(Buffer.concat(idat)), stride = width * channels
  const out = Buffer.alloc(data.length - data.length / (stride + 1))
  for (let y = 0, i = 0; i < data.length; y++) {
    const filter = data[i++], row = y * stride
    for (let x = 0; x < stride; x++, i++) {
      const a = x >= channels ? out[row + x - channels] : 0
      const b = y ? out[row - stride + x] : 0
      const c = y && x >= channels ? out[row - stride + x - channels] : 0
      let add = 0
      if (filter === 1) add = a
      else if (filter === 2) add = b
      else if (filter === 3) add = (a + b) >> 1
      else if (filter === 4) { const p = a + b - c, pa = Math.abs(p - a), pb = Math.abs(p - b), pc = Math.abs(p - c); add = pa <= pb && pa <= pc ? a : pb <= pc ? b : c }
      out[row + x] = (data[i] + add) & 255
    }
  }
  return { out, channels }
}

// Two screen shots differ when more than a hair of the picture changed, so a one-pixel caret or edge does not count as a reaction.
function pictureMoved(a, b) {
  if (a.equals(b)) return false
  const x = rawPixels(a), y = rawPixels(b)
  if (x.out.length !== y.out.length) return true
  let n = 0
  for (let i = 0; i < x.out.length; i += x.channels) {
    if (Math.abs(x.out[i] - y.out[i]) + Math.abs(x.out[i + 1] - y.out[i + 1]) + Math.abs(x.out[i + 2] - y.out[i + 2]) > 48 && ++n > 40) return true
  }
  return false
}

async function press(page, ref) {
  if (!(await api(page, 'tag', ref.label, ref.nth))) return 'gone'
  try {
    await page.click('[data-t12-probe]', { timeout: 3000 })
  } catch {
    return 'blocked'
  }
  return 'clicked'
}

async function openPage(browser, size, steps = []) {
  const page = await browser.newPage({ viewport: size })
  page.reacted = false
  page.on('dialog', d => { page.reacted = true; d.dismiss().catch(() => {}) })
  page.on('download', () => { page.reacted = true })
  page.on('popup', p => { page.reacted = true; p.close().catch(() => {}) })
  await page.addInitScript(installProbe)
  try {
    await page.goto(APP + '/', { waitUntil: 'load', timeout: 20000 })
  } catch {
    await page.close()
    return null
  }
  await page.waitForLoadState('networkidle', { timeout: 4000 }).catch(() => {})
  await sleep(STEP_SETTLE)
  for (const step of steps) {
    if ((await press(page, step)) !== 'clicked') { await page.close(); return null }
    await sleep(STEP_SETTLE)
  }
  return page
}

function diffKeys(a, b) {
  const out = new Set()
  for (const k of new Set([...Object.keys(a), ...Object.keys(b)])) if (a[k] !== b[k]) out.add(k)
  return out
}

function changed(before, after, ambient, adds, ambientAdds, pixelsMoved) {
  if (before.path !== after.path || before.heading !== after.heading) return true
  if (before.controls.map(c => c.label).join('\u0001') !== after.controls.map(c => c.label).join('\u0001')) return true
  if (before.states.join('\n') !== after.states.join('\n')) return true
  if (before.scroll !== after.scroll) return true
  for (const k of diffKeys(before.leaves, after.leaves)) if (!ambient.has(k)) return true
  if (adds.additions.some(t => !ambientAdds.additions.includes(t))) return true
  if (adds.touched.some(t => !ambientAdds.touched.includes(t))) return true
  return pixelsMoved
}

// Visits the screens reachable by clicking, breadth first, each click on a fresh page load that replays the path to its screen.
async function crawl(browser, size, { maxDepth, budgetMs, settle, light = false, onClick, onScreen }) {
  const deadline = Date.now() + budgetMs
  const first = await openPage(browser, size)
  if (!first) return { skipped: `the page did not load at ${sizeName(size)}` }
  const root = await scanPage(first)
  const seen = new Set([root.sig])
  const queue = [{ steps: [], depth: 0, scan: root, page: first }]
  const stats = { screens: 0, clicks: 0, truncated: false, root }
  while (queue.length) {
    const node = queue.shift()
    let page = node.page || await openPage(browser, size, node.steps)
    if (!page) continue
    const here = await scanPage(page)
    stats.screens++
    if (onScreen) await onScreen({ page, scan: here, depth: node.depth, steps: node.steps })
    const quota = new Map()
    const todo = here.controls.filter(c => {
      const k = c.label + '|' + c.kind
      quota.set(k, (quota.get(k) || 0) + 1)
      return quota.get(k) <= 2 && !c.external
    }).slice(0, 25)
    let fresh = page
    for (const ref of todo) {
      if (Date.now() > deadline || stats.clicks >= 60) { stats.truncated = true; break }
      if (!fresh) fresh = await openPage(browser, size, node.steps)
      if (!fresh) continue
      if (!(await api(fresh, 'tag', ref.label, ref.nth))) { await fresh.close(); fresh = null; continue }
      let before = null, ambient = null, ambientAdds = null, p1 = null, pixelStable = false
      if (!light) {
        await fresh.hover('[data-t12-probe]', { timeout: 2000 }).catch(() => {})
        await sleep(200)
        const a = await scanPage(fresh)
        const p0 = await pixels(fresh)
        await api(fresh, 'mark')
        await sleep(500)
        before = await scanPage(fresh)
        ambientAdds = await api(fresh, 'added')
        p1 = await pixels(fresh)
        ambient = diffKeys(a.leaves, before.leaves)
        pixelStable = !pictureMoved(p0, p1)
        await api(fresh, 'mark')
      } else {
        before = await scanPage(fresh)
      }
      fresh.reacted = false
      const result = await press(fresh, ref)
      stats.clicks++
      if (result !== 'clicked') { await fresh.close(); fresh = null; continue }
      await sleep(settle)
      const after = await scanPage(fresh)
      let didChange = true
      if (!light) {
        const adds = await api(fresh, 'added')
        const p2 = pixelStable ? await pixels(fresh) : p1
        didChange = changed(before, after, ambient, adds, ambientAdds, fresh.reacted || (pixelStable && pictureMoved(p1, p2)))
      }
      if (onClick) await onClick({ page: fresh, ref, before, after, steps: node.steps, depth: node.depth, changed: didChange, root })
      if (!seen.has(after.sig)) {
        seen.add(after.sig)
        const next = { steps: [...node.steps, ref], depth: node.depth + 1, scan: after }
        if (next.depth < maxDepth) queue.push(next)
        else if (onScreen) await onScreen({ page: fresh, scan: after, depth: next.depth, steps: next.steps })
      }
      await fresh.close()
      fresh = null
    }
    if (fresh) await fresh.close()
    if (stats.truncated) break
  }
  return stats
}

let shotTaken = false
async function shotOnce(page, name) {
  if (shotTaken) return
  shotTaken = true
  await page.screenshot({ path: `${SHOTS}/${name}` }).catch(() => {})
}

async function runProbe(name, perSize) {
  let browser
  try {
    browser = await chromium.launch()
    const results = await Promise.all(SIZES.map(size => perSize(browser, size).catch(e => ({ skipped: `${name} failed at ${sizeName(size)}: ${String(e.message).split('\n')[0].slice(0, 160)}` }))))
    const live = results.filter(r => !r.skipped)
    if (!live.length) {
      console.log(`${name} skipped: ${results.map(r => r.skipped).join('; ')}`)
      return
    }
    const merged = new Map()
    results.forEach((r, i) => {
      for (const f of r.findings || []) {
        const key = f.code + '|' + f.subject
        const m = merged.get(key) || { ...f, sizes: [] }
        m.sizes.push(sizeName(SIZES[i]))
        merged.set(key, m)
      }
    })
    const all = [...merged.values()]
    for (const f of all) console.log(`FINDING ${f.code}: ${f.text} (${f.sizes.join(' and ')})`)
    console.log('T12-FINDINGS ' + JSON.stringify(all.map(({ code, subject, text, sizes }) => ({ code, subject, text, sizes }))))
    const notes = live.map(r => r.note).filter(Boolean).join('; ')
    const skipped = results.filter(r => r.skipped).map(r => r.skipped).join('; ')
    console.log(`${name}${all.length ? `: ${all.length} finding(s)` : ' ok'} (${notes}${skipped ? `; skipped: ${skipped}` : ''})`)
  } catch (e) {
    console.log(`${name} skipped: ${String(e.message).split('\n')[0].slice(0, 200)}`)
  } finally {
    await browser?.close()
  }
}
