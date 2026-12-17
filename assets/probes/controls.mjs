const BACK = /^(?:go |head |take me )?(?:back|return)(?: to)?(?: the)? (.+?)[.!]*$/i
const AGAIN = /^(?:play again|try again|restart|replay|rematch|start over|new game|new round|go again|one more round)\b/i
const HOME = /^(?:home|homepage|home page|start|start screen|title|title screen|main|main menu|menu|lobby|welcome|landing|front page)$/i
const STOP = new Set(['the', 'a', 'an', 'to', 'page', 'screen', 'view'])

const wordsOf = s => s.toLowerCase().split(/[^a-z0-9]+/).filter(w => w && !STOP.has(w))
const headingSays = (x, heading) => {
  const words = wordsOf(x)
  const h = heading.toLowerCase()
  return words.length > 0 && words.every(w => h.includes(w))
}
const screenName = s => quoted(s.heading || s.path) + (s.heading ? ` (${s.path})` : '')

function mismatch(label, before, after, root) {
  const toTitle = after.sig === root.sig
  const fromTitle = before.sig === root.sig
  if (AGAIN.test(label) && toTitle && !fromTitle) {
    return `leads to the title screen ${screenName(after)}, not into a new round`
  }
  const back = BACK.exec(label) || (/^home$/i.test(label) ? [label, 'home'] : null)
  if (!back) return null
  const x = back[1].trim()
  if (headingSays(x, after.heading)) return null
  if (HOME.test(x)) return toTitle || !after.heading ? null : `leads to ${screenName(after)}, not to ${x}`
  return toTitle && !fromTitle ? `leads to the title screen ${screenName(after)}, not to ${x}` : null
}

await runProbe('controls', async (browser, size) => {
  const findings = []
  const done = new Set()
  const stats = await crawl(browser, size, {
    maxDepth: 2, budgetMs: 90000, settle: SETTLE,
    async onClick({ page, ref, before, after, changed, root }) {
      const key = before.sig + '|' + ref.label + '|' + ref.nth
      if (done.has(key)) return
      done.add(key)
      const where = `on ${screenName(before)}`
      const what = `${quoted(ref.label)} (${ref.kind})`
      const bad = mismatch(ref.label, before, after, root)
      if (bad) {
        findings.push({ code: 'label-mismatch', subject: ref.label + '@' + before.path, text: `${what} ${where} ${bad}` })
        await shotOnce(page, 'interaction-controls.png')
      } else if (!changed && !ref.audio && !ref.formInvalid && !ref.external && !ref.selfLink && !ref.selected) {
        findings.push({ code: 'dead-control', subject: ref.label + '@' + before.path, text: `${what} ${where} does nothing: no change in address, heading, text, state or picture ${SETTLE / 1000} s after the click` })
        await shotOnce(page, 'interaction-controls.png')
      }
    },
  })
  if (stats.skipped) return { skipped: stats.skipped }
  if (stats.root.controls.length === 0) return { skipped: `no buttons or links found at ${sizeName(size)}` }
  return { findings, note: `${stats.clicks} click(s) on ${stats.screens} screen(s) at ${sizeName(size)}${stats.truncated ? ', stopped at the time limit' : ''}` }
})
