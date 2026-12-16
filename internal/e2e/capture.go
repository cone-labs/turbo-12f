package e2e

import (
	"encoding/json"
	"fmt"

	"github.com/cone-labs/turbo-12f/internal/spec"
)

const (
	FactoryDir    = Root + "/t12"
	CapturePath   = FactoryDir + "/capture.ts"
	ShotsDir      = "reports/ui-shots"
	ShotsIndex    = ShotsDir + "/shots.jsonl"
	FrozenTime    = "2026-01-01T09:00:00Z"
	SettleSeconds = 5
)

type Viewport struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

var Viewports = []Viewport{{375, 812}, {768, 1024}, {1280, 800}}

type Shot struct {
	Scenario string         `json:"scenario"`
	Step     string         `json:"step"`
	Screen   string         `json:"screen"`
	Viewport string         `json:"viewport"`
	File     string         `json:"file"`
	SHA256   string         `json:"sha256"`
	Stable   bool           `json:"stable"`
	Masked   bool           `json:"masked,omitempty"`
	Unstyled bool           `json:"unstyled,omitempty"`
	Overflow bool           `json:"overflow,omitempty"`
	Axe      map[string]int `json:"axe,omitempty"`
}

func Screens(c spec.Change) []spec.Term {
	var out []spec.Term
	for _, t := range c.Glossary {
		if t.Screen != "" {
			out = append(out, t)
		}
	}
	return out
}

func Support(c spec.Change) map[string]string {
	type screen struct {
		ID   string `json:"id"`
		Term string `json:"term"`
	}
	screens := []screen{}
	for _, t := range Screens(c) {
		screens = append(screens, screen{t.Screen, oneLine(t.Term)})
	}
	sj, _ := json.Marshal(screens)
	vj, _ := json.Marshal(Viewports)
	return map[string]string{CapturePath: fmt.Sprintf(captureTS, sj, vj, FrozenTime, ShotsDir, SettleSeconds*1000)}
}

const captureTS = `// Written by the factory from the confirmed spec's screens (UI check capture). Do not edit it:
import { createHash } from 'node:crypto';
import { appendFileSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { createBdd } from 'playwright-bdd';

const SCREENS: { id: string; term: string }[] = %s;
const VIEWPORTS: { width: number; height: number }[] = %s;
const FROZEN_TIME = new Date('%s');
const OUT = '%s';
const SETTLE_MS = %d;
const MOTION = 'canvas, video';
const LIVE = 'data-t12-live';
const TICK_MS = 1000;
const LIVE_ROUNDS = 4;
// Sonner, Radix and react-toastify toast containers.
const TOAST_CSS = '[data-sonner-toaster], [data-radix-toast-viewport], .Toastify { visibility: hidden !important; }';

const AXE_SOURCE: string | null = (() => {
  try {
    return readFileSync(createRequire(process.cwd() + '/package.json').resolve('axe-core/axe.min.js'), 'utf8');
  } catch {
    return null;
  }
})();

// Records every element's own text, attributes and box, then on the second call marks what changed, appeared, or draws
// frames. Runs in the page, so it closes over nothing.
function scanLive({ mark, motion, live }: { mark: boolean; motion: string; live: string }): void {
  const sign = (el: Element) =>
    Array.from(el.childNodes, (n) => (n.nodeType === Node.TEXT_NODE ? (n.textContent ?? '') : '')).join('') +
    Array.from(el.attributes, (a) => (a.name === live ? '' : ' ' + a.name + '=' + a.value)).join('');
  const box = (el: Element) => {
    const r = el.getBoundingClientRect();
    return [r.x, r.y, r.width, r.height].map(Math.round).join(',');
  };
  const store = globalThis as unknown as { t12Signs?: WeakMap<Element, string>; t12Boxes?: WeakMap<Element, string> };
  if (!mark) {
    const signs = new WeakMap<Element, string>();
    const boxes = new WeakMap<Element, string>();
    for (const el of document.querySelectorAll('body *')) {
      signs.set(el, sign(el));
      boxes.set(el, box(el));
    }
    store.t12Signs = signs;
    store.t12Boxes = boxes;
    return;
  }
  for (const el of document.querySelectorAll('body *')) {
    const was = store.t12Signs?.get(el);
    if (was !== undefined && was === sign(el) && !el.matches(motion)) continue;
    // A mask covers an element where it is now, so a moving elf was covered at a different place in every shot and the
    // shots never matched. Cover the nearest ancestor that stayed where it was instead: the arena, not the elf in it.
    let target: Element | null = el;
    while (target && store.t12Boxes?.get(target) !== box(target)) target = target.parentElement;
    (target ?? el).setAttribute(live, '');
  }
}

const { Before, AfterStep } = createBdd();
const capturePoints = new Map<string, number>();

// setFixedTime alone holds Date but keeps timers running, so a countdown ticked between the two shots of one screen
// and failed the byte compare. The installed clock lets the capture pause every timer and frame for its shots.
Before(async ({ page }) => {
  await page.clock.install({ time: FROZEN_TIME });
  await page.clock.setFixedTime(FROZEN_TIME);
});

AfterStep(async ({ page, $step, $testInfo }) => {
  const title = $step.title.toLowerCase();
  const hits = SCREENS.filter((s) => title.includes(s.term.toLowerCase()));
  // A step that names several screens ("the nav shows Task Inbox, Eisenhower Matrix, ...") shows only one of them, so
  // each name would label the same page as another screen and fail UI check on screens the change never touched.
  if (hits.length !== 1) {
    return;
  }
  // A step can name a screen while another one is open ("daily tasks come first, in their Settings order" on Today's
  // Garden). When the page's title or main heading names a different screen and not this one, the step is not a
  // picture of this screen.
  const heading = (await page.evaluate(() => document.title + ' ' + Array.from(document.querySelectorAll('h1'), (h) => h.textContent ?? '').join(' ')).catch(() => '')).toLowerCase();
  const shown = SCREENS.filter((s) => heading.includes(s.term.toLowerCase()));
  if (shown.length > 0 && !shown.some((s) => hits.includes(s))) {
    return;
  }
  const scenario = $testInfo.tags.map((t) => t.replace(/^@/, '')).find((t) => /-SC-\d+$/.test(t)) ?? 'unknown';
  const point = (capturePoints.get($testInfo.testId) ?? 0) + 1;
  capturePoints.set($testInfo.testId, point);
  const original = page.viewportSize();
  mkdirSync(OUT, { recursive: true });
  $testInfo.setTimeout($testInfo.timeout + hits.length * VIEWPORTS.length * SETTLE_MS);
  for (const screen of hits) {
    for (const vp of VIEWPORTS) {
      await page.setViewportSize(vp);
      await page.evaluate(() => {
        const { promise, resolve } = Promise.withResolvers<void>();
        requestAnimationFrame(() => requestAnimationFrame(() => resolve()));
        return promise;
      });
      await page.clock.pauseAt(FROZEN_TIME);
      let layout: { unstyled: boolean; overflow: boolean };
      let first: Buffer;
      let second: Buffer;
      let masked = false;
      try {
        layout = await page.evaluate(async () => {
          await document.fonts.ready;
          return {
            unstyled: document.styleSheets.length === 0,
            overflow: document.documentElement.scrollWidth > window.innerWidth,
          };
        });
        // A toast comes and goes on its own timers, so the same screen showed a different toast frame run to run and
        // failed the byte compare. Shots hide toasts; the screen behind them stays.
        const options = { fullPage: true, animations: 'disabled', caret: 'hide', style: TOAST_CSS } as const;
        first = await page.screenshot(options);
        second = await page.screenshot(options);
        const settleBy = Date.now() + SETTLE_MS;
        while (!first.equals(second) && Date.now() < settleBy) {
          first = second;
          second = await page.screenshot(options);
        }
        // A playing video, or a canvas drawn off its own timing, repaints without the paused clock, so no two shots of
        // it are byte-identical; it is covered with a solid box and the rest is compared.
        if (!first.equals(second) && (await page.locator(MOTION).count()) > 0) {
          const cover = { ...options, mask: [page.locator(MOTION)] };
          const a = await page.screenshot(cover);
          const b = await page.screenshot(cover);
          if (a.equals(b)) {
            first = a;
            second = b;
            masked = true;
          }
        }
        // A countdown or a game loop shows whatever second its run had reached, so the baseline and this run pictured
        // the same screen differently and UI check called it an unpredicted change. One tick of the paused clock shows
        // which parts move with time; they are covered in every run and the rest is compared. The tick moves the app
        // on by a second, as the real clock would have.
        await page.evaluate(scanLive, { mark: false, motion: MOTION, live: LIVE });
        await page.clock.runFor(TICK_MS);
        const moved = !(await page.screenshot(options)).equals(first);
        // Each round covers what changed since the last tick, so a part that only starts moving later (a snowball a
        // rival throws after a cooldown) is covered too.
        for (let round = 0; moved && !masked && round < LIVE_ROUNDS; round++) {
          await page.evaluate(scanLive, { mark: true, motion: MOTION, live: LIVE });
          const cover = { ...options, mask: [page.locator(` + "`[${LIVE}]`" + `)] };
          const a = await page.screenshot(cover);
          await page.evaluate(scanLive, { mark: false, motion: MOTION, live: LIVE });
          await page.clock.runFor(TICK_MS);
          const b = await page.screenshot(cover);
          if (a.equals(b)) {
            first = a;
            second = b;
            masked = true;
          }
        }
      } finally {
        await page.clock.resume();
      }
      let axe: Record<string, number> | undefined;
      if (AXE_SOURCE !== null) {
        try {
          await page.addScriptTag({ content: AXE_SOURCE });
          axe = await page.evaluate(async () => {
            const runner = (globalThis as unknown as { axe: { run: (c: Document, o: object) => Promise<{ violations: { impact?: string | null; nodes: unknown[] }[] }> } }).axe;
            const results = await runner.run(document, { resultTypes: ['violations'] });
            const counts: Record<string, number> = { critical: 0, serious: 0, moderate: 0, minor: 0 };
            for (const v of results.violations) {
              const impact = v.impact ?? 'minor';
              counts[impact] = (counts[impact] ?? 0) + v.nodes.length;
            }
            return counts;
          });
        } catch {
          axe = undefined;
        }
      }
      const file = ` + "`${scenario}--${String(point)}-${screen.id}--${String(vp.width)}x${String(vp.height)}.png`" + `;
      writeFileSync(` + "`${OUT}/${file}`" + `, first);
      const shot = {
        scenario,
        step: $step.title,
        screen: screen.id,
        viewport: ` + "`${String(vp.width)}x${String(vp.height)}`" + `,
        file,
        sha256: createHash('sha256').update(first).digest('hex'),
        stable: first.equals(second),
        masked: masked || undefined,
        unstyled: layout.unstyled,
        overflow: layout.overflow,
        axe,
      };
      appendFileSync(` + "`${OUT}/shots.jsonl`" + `, JSON.stringify(shot) + '\n');
    }
  }
  if (original) {
    await page.setViewportSize(original);
  }
});
`
