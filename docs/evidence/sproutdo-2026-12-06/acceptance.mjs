// Hidden acceptance test for SproutDo Request 1 (spec v2.2: Who uses it, Pages, Look, Epic 1, Epic 3).
// Usage (from a directory whose node_modules has @playwright/test, or PW_FROM=<its package.json>):
//   node acceptance.mjs <static-dist-dir> <port> [label]   -> prints one line per check and a JSON summary.
import { createServer } from 'node:http'
import { readFileSync, existsSync, statSync } from 'node:fs'
import { join, extname } from 'node:path'
import { createRequire } from 'node:module'
const require = createRequire(process.env.PW_FROM ?? process.cwd() + '/package.json')
const { chromium } = require('@playwright/test')

const types = { '.js': 'text/javascript', '.mjs': 'text/javascript', '.css': 'text/css', '.html': 'text/html', '.woff2': 'font/woff2', '.woff': 'font/woff', '.svg': 'image/svg+xml', '.png': 'image/png', '.ico': 'image/x-icon', '.json': 'application/json', '.txt': 'text/plain' }
const [dir, port, label = dir] = process.argv.slice(2)
const srv = await new Promise((ok) => {
  const s = createServer((req, res) => {
    let p = join(dir, decodeURIComponent(req.url.split('?')[0]))
    if (!existsSync(p) || statSync(p).isDirectory()) p = join(dir, 'index.html')
    res.writeHead(200, { 'content-type': types[extname(p)] || 'application/octet-stream' }); res.end(readFileSync(p))
  }).listen(+port, '127.0.0.1', () => ok(s))
})
const base = `http://127.0.0.1:${port}`
const browser = await chromium.launch()
const results = []

async function fresh(opts = {}) {
  const ctx = await browser.newContext({ viewport: opts.viewport ?? { width: 1280, height: 800 } })
  const page = await ctx.newPage()
  page.setDefaultTimeout(4000)
  await page.clock.install({ time: opts.time ?? new Date('2026-12-05T10:00:00') })
  await page.goto(base + (opts.path ?? '/'))
  await page.waitForLoadState('networkidle').catch(() => {})
  return { ctx, page }
}
async function check(name, fn) {
  try { await fn(); results.push({ name, ok: true }); console.log('PASS', name) }
  catch (e) { results.push({ name, ok: false, why: String(e.message ?? e).split('\n')[0].slice(0, 160) }); console.log('FAIL', name, '-', results.at(-1).why) }
}
const must = (cond, msg) => { if (!cond) throw new Error(msg) }
const text = async (page) => (await page.locator('body').innerText()).replace(/\s+/g, ' ')
const has = async (page, s) => (await text(page)).includes(s)
function row(page, name) { return page.locator('li, [role=listitem], tr').filter({ hasText: name }).first() }
async function toggle(page, name) {
  const byRole = page.getByRole('checkbox', { name: new RegExp(name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')) })
  if (await byRole.count()) return byRole.first().click()
  return row(page, name).locator('input[type=checkbox], [role=checkbox]').first().click()
}
async function addToday(page, t) {
  const field = page.getByPlaceholder('Add a task for today')
  await field.fill(t)
  await page.getByRole('button', { name: 'Add task' }).click()
}

await check('home title and heading', async () => {
  const { ctx, page } = await fresh()
  must((await page.title()) === "Today's Garden · SproutDo", `title "${await page.title()}"`)
  must(await page.getByRole('heading', { name: "Today's Garden", level: 1 }).count(), 'no h1')
  await ctx.close()
})
await check('shared frame: header links and footer', async () => {
  const { ctx, page } = await fresh()
  must(await page.getByRole('link', { name: "Today's Garden" }).count(), 'no Today link')
  must(await page.getByRole('link', { name: 'Settings' }).count(), 'no Settings link')
  must(await has(page, '© 2026 SproutDo'), 'no footer copyright')
  must(await has(page, 'Finish your daily tasks and grow a tree.'), 'no footer line')
  await ctx.close()
})
await check('first visit: 3 Daily default tasks, 0 coins, progress 0 of 3', async () => {
  const { ctx, page } = await fresh()
  for (const t of ['Drink water', 'Read 10 pages', 'Walk 15 minutes']) must(await has(page, t), `missing ${t}`)
  must(await has(page, '0 coins'), 'no "0 coins"')
  must(await has(page, '0 of 3 tasks completed · 0%'), 'progress line wrong')
  must((await row(page, 'Drink water').innerText()).includes('Daily'), 'no Daily badge')
  await ctx.close()
})
await check('no tree card or Care Shop in Request 1', async () => {
  const { ctx, page } = await fresh()
  must(!(await has(page, 'Care Shop')), 'Care Shop shown')
  await ctx.close()
})
await check('add a Today task with badge and Delete', async () => {
  const { ctx, page } = await fresh()
  await addToday(page, 'Buy milk')
  const r = row(page, 'Buy milk')
  must(await r.count(), 'not added')
  must((await r.innerText()).includes('Today'), 'no Today badge')
  must(await r.getByRole('button', { name: 'Delete' }).count(), 'no Delete')
  must(!(await row(page, 'Drink water').getByRole('button', { name: 'Delete' }).count()), 'Daily task has Delete')
  await ctx.close()
})
await check('empty task refused with "Type a task first"', async () => {
  const { ctx, page } = await fresh()
  await addToday(page, '   ')
  must(await has(page, 'Type a task first'), 'no message')
  must(await has(page, '0 of 3 tasks completed'), 'a task was added')
  await ctx.close()
})
await check('task text stops at 80 characters', async () => {
  const { ctx, page } = await fresh()
  const f = page.getByPlaceholder('Add a task for today')
  await f.pressSequentially('x'.repeat(95))
  must((await f.inputValue()).length === 80, `length ${(await f.inputValue()).length}`)
  await ctx.close()
})
await check('progress updates and rounds down (1 of 3 = 33%)', async () => {
  const { ctx, page } = await fresh()
  await toggle(page, 'Drink water')
  must(await has(page, '1 of 3 tasks completed · 33%'), 'progress not 33%')
  await ctx.close()
})
await check('completing all tasks pays 10 coins once, with message and All done', async () => {
  const { ctx, page } = await fresh()
  for (const t of ['Drink water', 'Read 10 pages', 'Walk 15 minutes']) await toggle(page, t)
  must(await has(page, '10 coins'), 'no 10 coins')
  must(await has(page, '+10 coins — all tasks done today!'), 'no reward message')
  must(await has(page, 'All done'), 'no All done')
  await toggle(page, 'Walk 15 minutes'); await toggle(page, 'Walk 15 minutes')
  must(await has(page, '10 coins') && !(await has(page, '20 coins')), 'paid twice')
  await ctx.close()
})
await check('state survives a reload', async () => {
  const { ctx, page } = await fresh()
  await addToday(page, 'Buy milk')
  await toggle(page, 'Drink water')
  await page.reload(); await page.waitForLoadState('networkidle').catch(() => {})
  must(await has(page, 'Buy milk'), 'Today task lost')
  must(await has(page, '1 of 4 tasks completed · 25%'), 'checked state lost')
  await ctx.close()
})
await check('settings page: title, heading, back link', async () => {
  const { ctx, page } = await fresh({ path: '/settings' })
  must((await page.title()) === 'Settings · SproutDo', `title "${await page.title()}"`)
  must(await page.getByRole('heading', { name: 'Settings', level: 1 }).count(), 'no h1')
  must(await page.getByRole('link', { name: "Back to Today's Garden" }).count(), 'no back link')
  await ctx.close()
})
await check('settings add default task shows in today list', async () => {
  const { ctx, page } = await fresh({ path: '/settings' })
  await page.getByPlaceholder('New default task').fill('Stretch')
  await page.getByRole('button', { name: 'Add', exact: true }).click()
  must(await has(page, 'Stretch'), 'not in settings')
  await page.getByRole('link', { name: "Back to Today's Garden" }).click()
  must(await has(page, 'Stretch'), 'not in today list')
  must(await has(page, '0 of 4 tasks completed'), 'progress not 0 of 4')
  await ctx.close()
})
await check('settings edit: save, cancel, empty refused', async () => {
  const { ctx, page } = await fresh({ path: '/settings' })
  await row(page, 'Drink water').getByRole('button', { name: 'Edit' }).click()
  const input = page.locator('li input[type=text], li input:not([type]), [role=listitem] input').first()
  await input.fill('')
  await page.getByRole('button', { name: 'Save' }).click()
  must(await has(page, 'Type a task first'), 'empty save not refused')
  await input.fill('Drink tea')
  await page.getByRole('button', { name: 'Save' }).click()
  must(await has(page, 'Drink tea'), 'save failed')
  await row(page, 'Drink tea').getByRole('button', { name: 'Edit' }).click()
  await page.locator('li input, [role=listitem] input').first().fill('Nope')
  await page.getByRole('button', { name: 'Cancel' }).click()
  must(await has(page, 'Drink tea') && !(await has(page, 'Nope')), 'cancel did not keep old text')
  await ctx.close()
})
await check('settings delete removes it from today list', async () => {
  const { ctx, page } = await fresh({ path: '/settings' })
  await row(page, 'Walk 15 minutes').getByRole('button', { name: 'Delete' }).click()
  await page.getByRole('link', { name: "Back to Today's Garden" }).click()
  must(!(await has(page, 'Walk 15 minutes')), 'still in today list')
  await ctx.close()
})
await check('page not found', async () => {
  const { ctx, page } = await fresh({ path: '/nope' })
  must(await has(page, 'Page not found') && await has(page, 'Nothing grows at this address.'), 'no 404 copy')
  must((await page.title()) === 'Page not found · SproutDo', `title "${await page.title()}"`)
  await ctx.close()
})
await check('phone 375 px: Menu button, no sideways scroll', async () => {
  for (const path of ['/', '/settings']) {
    const { ctx, page } = await fresh({ viewport: { width: 375, height: 812 }, path })
    must(await page.getByRole('button', { name: 'Menu' }).count(), `no Menu on ${path}`)
    must(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), `overflow on ${path}`)
    await ctx.close()
  }
})
await check('midnight rollover without reload resets the day', async () => {
  const { ctx, page } = await fresh({ time: new Date('2026-12-05T23:59:00') })
  await addToday(page, 'Buy milk')
  await toggle(page, 'Drink water')
  await page.clock.runFor(2 * 60 * 1000)
  must(!(await has(page, 'Buy milk')), 'Today task survived midnight')
  must(await has(page, '0 of 3 tasks completed'), 'defaults not reset')
  await ctx.close()
})

await browser.close(); srv.close()
const passed = results.filter((r) => r.ok).length
console.log(JSON.stringify({ label, passed, total: results.length, failed: results.filter((r) => !r.ok).map((r) => r.name) }))
