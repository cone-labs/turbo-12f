const GENERIC = new Set(['screen', 'page', 'view', 'the', 'a', 'an', 'of'])
const TITLE = new Set(['title', 'start', 'home', 'landing', 'menu', 'main', 'welcome', 'intro', 'splash', 'lobby', 'front'])
const PLAY = new Set(['play', 'playing', 'game', 'gameplay', 'arena', 'round', 'match', 'level', 'battle', 'board', 'field'])
const ENDS = new Set(['over', 'result', 'results', 'win', 'won', 'lose', 'lost', 'end', 'ended', 'score', 'scores', 'summary', 'final', 'gameover', 'winner', 'leaderboard', 'finish', 'finished'])

const ERROR_PAGE = /\b(?:404|403|410)\b|not ?found|forbidden|unauthori[sz]ed|no such page/i
const ERROR_STATE = /\b(?:500|502|503|error|errors|offline|failed|failure|crash|crashed|unavailable|down)\b/i
const NOT_FOUND_TEXT = /not ?found|\b404\b|doesn['\u2019]?t exist|does not exist|can['\u2019]?t find|cannot find|no such page|\bmissing\b|\bforbidden\b|\b403\b/i

const tokens = name => name.toLowerCase().split(/[^a-z0-9]+/).filter(w => w && !GENERIC.has(w))
const expected = EXPECTED.map(e => typeof e === 'string' ? { names: [e] } : { names: [e.id, e.title, e.term].filter(Boolean) })
  .map(e => ({ ...e, label: e.names[0] })).filter(e => e.names.some(n => tokens(n).length))

const asksForErrorPage = e => e.names.some(n => ERROR_PAGE.test(n))
const needsAFailure = e => !asksForErrorPage(e) && e.names.some(n => ERROR_STATE.test(n))

async function errorPageAnswers(browser, size, rootText) {
  const page = await browser.newPage({ viewport: size })
  try {
    const res = await page.goto(`${APP}/t12-no-such-page-${Date.now().toString(36)}`, { waitUntil: 'load', timeout: 20000 }).catch(() => null)
    if (!res) return false
    await page.waitForLoadState('networkidle', { timeout: 4000 }).catch(() => {})
    const text = (await page.evaluate(() => document.body.innerText).catch(() => '')).replace(/\s+/g, ' ').trim()
    if (!text || text === rootText) return false
    return res.status() >= 400 || NOT_FOUND_TEXT.test(text)
  } finally {
    await page.close()
  }
}

function reached(e, screens) {
  const named = e.names.map(tokens).filter(t => t.length)
  const evidence = screens.map(s => `${s.heading} ${s.path} ${s.text} ${s.marks}`.toLowerCase())
  if (named.some(ws => evidence.some(ev => ws.every(w => ev.includes(w))))) return 'yes'
  if (named.some(ws => ws.every(w => TITLE.has(w)))) return 'yes'
  if (named.some(ws => ws.every(w => PLAY.has(w) || TITLE.has(w))) && screens.length > 1) return 'yes'
  if (named.some(ws => ws.some(w => ENDS.has(w)))) return 'needs a played round'
  return 'no'
}

await runProbe('reach', async (browser, size) => {
  const screens = new Map()
  const stats = await crawl(browser, size, {
    maxDepth: 3, budgetMs: 45000, light: true, settle: Math.min(SETTLE, 1000),
    async onScreen({ page, scan }) {
      if (!screens.has(scan.sig)) screens.set(scan.sig, scan)
      if (screens.size === 1) await shotOnce(page, 'interaction-reach.png')
    },
  })
  if (stats.skipped) return { skipped: stats.skipped }
  if (stats.root.controls.length === 0) return { skipped: `no buttons or links found at ${sizeName(size)}` }
  const all = [...screens.values()]
  const names = [...new Set(all.map(s => `${quoted(s.heading || s.path)} at ${s.path.split('?')[0]}`))].join(', ')
  const note = `${all.length} screen(s) reached at ${sizeName(size)}: ${names}`
  let missing = expected.filter(e => reached(e, all) === 'no' && !needsAFailure(e))
  if (missing.some(asksForErrorPage)) {
    const answers = await errorPageAnswers(browser, size, stats.root.text.replace(/\s+/g, ' ').trim())
    if (answers) missing = missing.filter(e => !asksForErrorPage(e))
  }
  if (missing.length && stats.truncated) return { skipped: `stopped at the time limit before every control was tried at ${sizeName(size)}` }
  return {
    note,
    findings: missing.map(e => ({
      code: 'screen-unreachable', subject: e.label,
      text: `the spec names the screen ${quoted(e.label)}, but clicking every control up to 3 deep from the first screen never reached a screen with that name; it reached ${names}`,
    })),
  }
})
