import { chromium } from '@playwright/test'

const browser = await chromium.launch()
const page = await browser.newPage({ viewport: { width: 1280, height: 800 } })
await page.goto(process.env.APP + '/', { waitUntil: 'networkidle' })
await page.waitForTimeout(500)
const r = await page.evaluate(() => {
  const vw = innerWidth, vh = innerHeight
  const heading = document.querySelector('h1') || document.querySelector('h2,[role=heading]')
  if (!heading) return { inset: false, why: 'no heading' }
  const clear = c => /^transparent$|rgba\([^)]*,\s*0\)$/.test(c)
  const framed = el => {
    const s = getComputedStyle(el)
    const border = ['Top', 'Right', 'Bottom', 'Left'].some(k =>
      parseFloat(s[`border${k}Width`]) >= 1 && s[`border${k}Style`] !== 'none' && !clear(s[`border${k}Color`]))
    return border || parseFloat(s.borderTopLeftRadius) >= 8 || s.boxShadow !== 'none'
  }
  let card = null
  for (let el = heading.parentElement; el && el !== document.body; el = el.parentElement) {
    const b = el.getBoundingClientRect()
    if (framed(el) && b.width * Math.min(b.height, vh) >= 0.25 * vw * vh && el.querySelector('button,a[href],[role=button]')) card = el
  }
  if (!card) return { inset: false, why: 'no frame around the heading and the controls' }
  const b = card.getBoundingClientRect()
  if (b.left < 16 && vw - b.right < 16) return { inset: false, why: 'the frame spans the width' }
  for (let el = card.parentElement; el; el = el.parentElement) {
    if (getComputedStyle(el).backgroundImage !== 'none') return { inset: false, why: 'a scene is painted behind the frame' }
  }
  const scene = [...document.querySelectorAll('body *')].find(el => {
    if (card.contains(el) || el.contains(card)) return false
    const s = getComputedStyle(el)
    const art = ['svg', 'canvas', 'img', 'video'].includes(el.tagName.toLowerCase()) || s.backgroundImage !== 'none'
    if (!art || s.visibility === 'hidden' || Number(s.opacity) === 0) return false
    const e = el.getBoundingClientRect()
    const w = Math.max(0, Math.min(e.right, vw) - Math.max(e.left, 0))
    const h = Math.max(0, Math.min(e.bottom, vh) - Math.max(e.top, 0))
    return w * h >= 0.05 * vw * vh
  })
  if (scene) return { inset: false, why: 'a scene is drawn outside the frame' }
  return { inset: true, box: [b.left, b.top, b.width, b.height].map(Math.round) }
})
await page.screenshot({ path: process.env.SHOTS + '/full-bleed-inset-card.png' })
await browser.close()
console.log(r.inset
  ? `INSET-CARD: the first screen sits in a framed box at x=${r.box[0]} y=${r.box[1]} ${r.box[2]}x${r.box[3]} on a plain 1280x800 page`
  : `full-bleed ok: ${r.why}`)
