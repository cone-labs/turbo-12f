const START = /^(?:start|play|begin|go|new game|let'?s|fight|launch|race|ready|single player)\b/i
const OPPONENT = /computer|opponent|cpu|rival|enemy|\bbot\b|\bai\b|player\s*(?:2|two)|\bp2\b|score-p2/i
const PLAYER = /\byou\b|\byour\b|\bme\b|\bplayer\b|\bp1\b|score-p1|\bhero\b/i
const NOT_A_SCORE = /time|timer|clock|remaining|seconds|countdown|\bround\b|level|lives|health|ammo|wave|best|high/i
const ENDED = /game over|round over|time'?s up|final score|you (?:win|won|lose|lost)|winner|it'?s a (?:tie|draw)/i
const AGAIN = /^(?:play again|try again|restart|replay|rematch|start over|new game|new round|go again)\b/i
const GAP = 5
const IDLE_MS = Number(process.env.T12_PROBE_IDLE_MS || 10000)

function pairOf(counters) {
  const scores = counters.filter(c => !NOT_A_SCORE.test(c.context) || /score|point/i.test(c.context))
  const other = scores.find(c => OPPONENT.test(c.context))
  if (other) {
    const player = scores.find(c => c !== other && PLAYER.test(c.context)) || scores.filter(c => c !== other && /score|point/i.test(c.context))[0]
    return player ? { player, other } : null
  }
  const labelled = scores.filter(c => /score|point/i.test(c.context))
  return labelled.length === 2 ? { player: labelled[0], other: labelled[1] } : null
}

await runProbe('idle-game', async (browser, size) => {
  const page = await openPage(browser, size)
  if (!page) return { skipped: `the page did not load at ${sizeName(size)}` }
  let pair = null
  for (let step = 0; step < 2 && !pair; step++) {
    const here = await scanPage(page)
    const start = here.controls.find(c => START.test(c.label))
    if (!start) break
    if ((await press(page, start)) !== 'clicked') break
    await sleep(1000)
    pair = pairOf(await api(page, 'counters'))
  }
  if (!pair) {
    await page.close()
    return { skipped: `no score pair found at ${sizeName(size)}` }
  }
  const began = await scanPage(page)
  const at = Date.now()
  const findings = []
  let last = pair
  while (Date.now() - at < IDLE_MS && !findings.length) {
    await sleep(500)
    const secs = ((Date.now() - at) / 1000).toFixed(1)
    const now = await scanPage(page)
    const read = pairOf(await api(page, 'counters'))
    if (read) last = read
    const ended = ENDED.test(now.text) && !ENDED.test(began.text) || now.controls.some(c => AGAIN.test(c.label) && !began.controls.some(b => b.label === c.label))
    if (ended) {
      findings.push({ code: 'opponent-scores-while-idle', subject: 'round-ended', text: `the round ended ${secs} s after it began with nobody pressing anything (${quoted(last.player.label)} ${last.player.value}, ${quoted(last.other.label)} ${last.other.value})` })
    } else if (read && read.other.value >= read.player.value + GAP) {
      findings.push({ code: 'opponent-scores-while-idle', subject: read.other.label, text: `${quoted(read.other.label)} reached ${read.other.value} ${read.other.value === 1 ? 'point' : 'points'} ${secs} s into a round while nobody pressed anything, and ${quoted(read.player.label)} had ${read.player.value}` })
    }
  }
  if (findings.length) await shotOnce(page, 'interaction-idle.png')
  await page.close()
  return { findings, note: `${quoted(last.player.label)} ${last.player.value}, ${quoted(last.other.label)} ${last.other.value} after ${Math.round((Date.now() - at) / 1000)} s idle at ${sizeName(size)}` }
})
