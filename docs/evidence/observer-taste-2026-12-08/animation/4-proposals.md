# 4. Proposals (not applied)

Built from `3-opportunities.md`. Every snippet is a proposal; no source was edited. Paths are under `internal/ui/web/src` unless marked Go. Feel is not judged from code: each item ends with a feel-check. Tokens are the repo's own (`index.css:448-495`); no raw curves.

Gate summary: all are rare or occasional surfaces (one game, a few times a session); none is keyboard-triggered. Purposes: P1 Explanation, P2 Feedback, P3 Delight, P4 Feedback, P5 State indication, P6 Explanation and Delight.

Order: P1 (also the base for P6), P2, P3, P4, P5, P6. P2 and Plan 002 both edit `rounds-game.tsx`; apply Plan 002 first. P4 follows Plan 001.

---

## P1. Make the "While it loads" previews move
Tool: CSS animation (the motion repeats, so a transition cannot do it). Properties: transform and opacity. Reduced motion: the previews stay still (the label and hint under each card say what they do). Loops are finite, like `.flow-edge-active` (`index.css:316-319`): each runs three times and ends at its resting look; a loop with no end is rejected there for repaint cost, and DESIGN.md:125 says a running mark ends in a still state.

`index.css`, add after the `@keyframes flow-dash` block (about line 330):
```css
/* Warm-up previews that show motion (the loading round and Feel it). Each plays three times, then rests. */
@media (prefers-reduced-motion: no-preference) {
  .feel-sweep { animation: feel-sweep var(--motion-effects-slow-duration) linear 3; }
  .feel-pulse { animation: feel-pulse var(--motion-effects-slow-duration) var(--motion-effects-slow) 3 alternate; }
  .feel-hop { animation: feel-hop var(--motion-spatial-default-duration) var(--motion-spatial-default) 3; }
}
@keyframes feel-sweep { from { transform: translateX(-100%); } to { transform: translateX(0); } }
@keyframes feel-pulse { from { opacity: 0.5; } to { opacity: 1; } }
@keyframes feel-hop { 0% { transform: translateY(-5px); } 40%, 100% { transform: none; } }
```
`warm-up/mini-screen.tsx`, the `loading` case (lines 179-206), changes only the class names and the inline delay; the structure stays:
```diff
-              <span className="block h-full w-3/5 rounded-full" style={{ background: look.accent }} />
+              <span className="feel-sweep block h-full w-3/5 rounded-full" style={{ background: look.accent }} />
...
-            <span className="block h-4 w-1/2 rounded" style={{ background: `${look.ink}1f` }} />
-            <span className="block h-8 rounded" style={{ background: `${look.ink}14` }} />
-            <span className="block h-8 rounded" style={{ background: `${look.ink}14` }} />
+            <span className="feel-pulse block h-4 w-1/2 rounded" style={{ background: `${look.ink}1f` }} />
+            <span className="feel-pulse block h-8 rounded" style={{ background: `${look.ink}14` }} />
+            <span className="feel-pulse block h-8 rounded" style={{ background: `${look.ink}14` }} />
...
-                <span key={i} className="block rounded-full" style={{ width: s, height: s, background: look.accent }} />
+                <span key={i} className="feel-hop block rounded-full" style={{ width: s, height: s, background: look.accent, animationDelay: `calc(var(--motion-spatial-default-duration) * ${i * 0.15})` }} />
```
The "Nothing: it just appears" card stays unchanged, which is the point of the comparison.
Hazards: the bar `translateX(-100%)` sweeps inside `overflow-hidden`, so it needs the parent clip already there (line 185). None else.
Feel-check: play at reduced animation speed in the DevTools Animations panel; confirm the calm bar reads as calm and the playful one as playful, and that all rest after three runs. Reduced motion emulation: nothing moves.

---

## P2. A beat on the tapped card
Tool: CSS transition plus a timer read from the card's own computed transition time, so the beat follows the token. Purpose: Feedback. Properties: opacity. Reduced motion: effects springs are not reduced by `reduce` (index.css:478-493), and this is opacity only, so the beat stays (gentler, not zero). Interruption: a second tap during the beat is ignored; leaving the dialog clears the timer.

`warm-up/rounds-game.tsx`:
```diff
-import { useState } from "react"
+import { useEffect, useState } from "react"
...
-function Choice({ option, prompt, onPick }: { option: TasteOption; prompt: string; onPick: () => void }) {
+function Choice({ option, prompt, dim, onPick }: { option: TasteOption; prompt: string; dim: boolean; onPick: (beatMs: number) => void }) {
   const chat = option.style?.layout === "chat"
   return (
     <button
       type="button"
-      onClick={onPick}
+      onClick={(e) => onPick(parseFloat(getComputedStyle(e.currentTarget).transitionDuration) * 1000 || 0)}
       className={cn(
         "bg-card hover:bg-accent focus-visible:ring-ring/50 grid min-h-16 content-start gap-3 rounded-xl border p-3 text-start outline-none focus-visible:ring-[3px]",
-        "active:bg-accent/60 transition-colors spring-effects-fast",
+        "active:bg-accent/60 transition-[background-color,opacity] spring-effects-fast",
+        dim && "opacity-40",
       )}
     >
...
-  const pick = (letter: string) => {
-    if (!round) return
+  const [chosen, setChosen] = useState<{ letter: string; beatMs: number } | null>(null)
+  const pick = (letter: string) => {
+    if (!round) return
     const next = [...picks, `${round.id}:${letter}`]
     setPicks(next)
     if (index + 1 === game.rounds.length && game.kind !== "voice") onDone({ picks: next, sample: "" })
     else setIndex(index + 1)
   }
+  useEffect(() => {
+    if (!chosen) return
+    const t = window.setTimeout(() => {
+      setChosen(null)
+      pick(chosen.letter)
+    }, chosen.beatMs)
+    return () => window.clearTimeout(t)
+  }, [chosen]) // eslint-disable-line react-hooks/exhaustive-deps -- pick reads fresh state when the timer fires
...
-              <Choice key={o.id} option={o} prompt={round.prompt} onPick={() => pick(o.id)} />
+              <Choice key={o.id} option={o} prompt={round.prompt} dim={chosen !== null && chosen.letter !== o.id} onPick={(beatMs) => !chosen && setChosen({ letter: o.id, beatMs })} />
```
Hazard: `pick` captured by the timer is the render that set `chosen`; the state it reads (`picks`, `index`) cannot change during the beat because taps are ignored, so it is current. If the repo's lint rejects the disable comment, move `pick` inside the effect.
Feel-check: tap fast on several rounds; the beat should read as the card being "heard", not as lag. If it feels slow, use `spring-effects-fast` already minimal; the next lever is dropping the dim to a lighter 60% opacity, not shortening. Real device: confirm a tap on touch does not double fire.

---

## P3. Reflection lines settle in one after another
Tool: `@starting-style` via Tailwind `starting:` (the page already uses it). Purpose: Delight (the rare moment the Observer says what it noticed). Properties: opacity. Delay is derived from the fast token and capped, so six lines do not take long.

`warm-up/warm-up-dialog.tsx` lines 22-27:
```diff
-        {result.noticed.map((line) => (
-          <li key={line} className="bg-muted/35 rounded-lg border p-3 text-sm text-pretty">
+        {result.noticed.map((line, i) => (
+          <li
+            key={line}
+            className="bg-muted/35 rounded-lg border p-3 text-sm text-pretty transition-opacity spring-effects-default starting:opacity-0 [transition-delay:var(--stagger)] motion-reduce:[transition-delay:0s]"
+            style={{ "--stagger": `calc(var(--motion-effects-fast-duration) * ${Math.min(i, 3) * 0.4})` } as React.CSSProperties}
+          >
```
Add `import type { CSSProperties } from "react"` and use `CSSProperties` instead of `React.CSSProperties` if the file has no React namespace import (it has none at the top, from the earlier read).
Hazards: the wrapper at line 16 already fades the whole reflection; the lines fade inside it, so the first line shows as the wrapper settles. Feel-check: the stagger is the thing to judge; play at slow speed, and if the lines feel like a list loading, reduce the multiplier.

---

## P4. Coin pulse when you collect (balloons)
Tool: CSS keyframe replayed by remounting on the new value (`key`). Purpose: Feedback. Properties: transform. Fires once per balloon, not rapidly, so a keyframe is acceptable. Apply after Plan 001.

`index.css`:
```css
@media (prefers-reduced-motion: no-preference) {
  .coin-bump { animation: coin-bump var(--motion-spatial-fast-duration) var(--motion-spatial-fast); }
}
@keyframes coin-bump { from { transform: scale(1.15); } to { transform: none; } }
```
`warm-up/balloons-game.tsx`, the header coin count (line 63):
```diff
-          <span className="text-foreground tabular-nums">{banked}</span>
+          <span key={banked} className={cn("text-foreground inline-block tabular-nums", banked > 0 && "coin-bump")}>{banked}</span>
```
Feel-check: collect several balloons in a row; the pulse should be felt, not seen. Not measured.

---

## P5. Glyph lift on "What matters"
Tool: CSS transition. Purpose: State indication. Properties: `scale` (Tailwind v4 `transition-transform` covers transform, translate, scale and rotate; confirm in the built CSS). Reduced motion: no scale.

`warm-up/pick-game.tsx` line 69:
```diff
-              <Glyph aria-hidden weight={on ? "fill" : "regular"} className={cn("size-5", on ? "text-primary" : "text-muted-foreground")} />
+              <Glyph aria-hidden weight={on ? "fill" : "regular"} className={cn("size-5 transition-transform spring-spatial-fast motion-reduce:scale-100", on ? "text-primary scale-110" : "text-muted-foreground")} />
```
Feel-check: toggle twelve cards quickly; it must keep up with fast taps (transitions retarget). The fill/regular weight swap still snaps; that is a glyph change and not animated here.

---

## P6. New warm-up "Feel it" (animation taste)
Reuses `RoundsGame`: kind `duel`, style layout `motion`. Moving previews use the same spring tokens as the product, so a pick means "this is how I want the product to move". Four rounds, four options each.

### Server (Go)
`internal/access/taste.go`, append two axes after `directness` (line 32) and sentences after line 151:
```go
	{"motion", "Motion", "Still", "Lively"},
	{"tempo", "Pace of motion", "Unhurried", "Snappy"},
```
```go
	"motion": {"You like it still: change that just happens, nothing that moves for show.", "You like it alive: things that ease, spring and settle."},
	"tempo":  {"You like motion slow and soft, with room to be seen.", "You like motion quick and out of the way."},
```
(`sentences[axis]` is indexed with no guard, so the entries are required; a missing entry would return an empty slice and panic.)
`internal/access/taste_games.go` const block: `GameFeelIt = "feel-it"`.
`internal/access/taste_catalogue.go`, append a game to `games` after "What matters":
```go
	{
		ID: GameFeelIt, Kind: "duel", Title: "Feel it", Seconds: 40,
		Blurb: "Four ways for the same thing to move. Tap the one that feels right.",
		Rounds: []Round{
			{ID: "menu", Prompt: "A menu opens", Options: []Option{
				o("a", "Grows from the button", "Eases out of where you pressed.", "growing menus", mv("menu", "grow"), fx("motion", 0.4), fx("tempo", 0.2)),
				o("b", "Fades in", "Just gets clearer.", "quiet menus", mv("menu", "fade"), fx("motion", -0.3), fx("tempo", -0.2)),
				o("c", "Slides in from the side", "Comes from the edge.", "sliding menus", mv("menu", "slide"), fx("motion", 0.3), fx("tempo", 0.5)),
				o("d", "Just appears", "No movement at all.", "instant menus", mv("menu", "none"), fx("motion", -0.8), fx("tempo", 0.6)),
			}},
			{ID: "row", Prompt: "A new row joins a list", Options: []Option{
				o("a", "Pushes in", "Drops into place.", "pushed-in rows", mv("row", "push"), fx("motion", 0.3), fx("tempo", 0.3)),
				o("b", "Springs in", "A little bounce on arrival.", "springy lists", mv("row", "spring"), fx("motion", 0.8), fx("tempo", -0.3), fx("novelty", 0.3)),
				o("c", "Fades in", "Appears where it belongs.", "fading rows", mv("row", "fade"), fx("motion", -0.3), fx("tempo", -0.1)),
				o("d", "Just appears", "No movement at all.", "instant lists", mv("row", "none"), fx("motion", -0.8), fx("tempo", 0.6)),
			}},
			{ID: "press", Prompt: "You press a button", Options: []Option{
				o("a", "A small squeeze", "It dips and comes back.", "press squeeze", mv("press", "squeeze"), fx("motion", 0.2), fx("tempo", 0.5)),
				o("b", "A glow", "It brightens.", "press glow", mv("press", "glow"), fx("motion", -0.2), fx("tempo", 0.3)),
				o("c", "A springy return", "It dips and bounces back.", "springy buttons", mv("press", "bounce"), fx("motion", 0.7), fx("tempo", -0.3)),
				o("d", "Nothing", "The label changes, that is all.", "plain buttons", mv("press", "none"), fx("motion", -0.8), fx("tempo", 0.5)),
			}},
			{ID: "done", Prompt: "Something finishes", Options: []Option{
				o("a", "A settle", "A little overshoot, then still.", "settling finishes", mv("done", "settle"), fx("motion", 0.4), fx("tempo", 0.0)),
				o("b", "A quiet tick", "It appears and stays.", "quiet finishes", mv("done", "fade"), fx("motion", -0.4), fx("tempo", 0.2)),
				o("c", "A pop", "It bursts in with some bounce.", "popping finishes", mv("done", "pop"), fx("motion", 0.9), fx("tempo", -0.2), fx("look", 0.3)),
				o("d", "Nothing", "It is just there.", "plain finishes", mv("done", "none"), fx("motion", -0.8), fx("tempo", 0.5)),
			}},
		},
	},
```
Helper beside `screen` (about line 29): 
```go
// mv is a small moving preview: the scene it happens in and how it moves.
func mv(scene, move string) map[string]string { return st("layout", "motion", "scene", scene, "move", move) }
```
Constraints checked against `taste_test.go`: every round has four options (test at line 255-259 allows three or four); each option has effects (line 267); both new axes are reached by effects (test at 280). `fx("tempo", 0.0)` is a zero effect; replace it with `fx("motion", 0.4)` only if the test or `noticed` treats zero as empty (not verified; simplest is to drop that `fx`).
Signal cap: `MaxSignals` (test at taste_test.go:176) limits stored signals. Sixteen more picks per play add to it; check whether older game signals are evicted (not verified).
Observer prompt: `traitsForPrompt` (taste.go:334) will start including the two new axes; that is the Observer's decision prompt, out of scope. Noted only.
`taste_games.go` Play: kind `duel` takes the generic path, so no change.

### Web
`warm-up/rounds-game.tsx` `Choice`, one added branch before the `MiniScreen` branch:
```diff
-      {chat ? <ChatPreview incoming={prompt} text={option.title} /> : option.style ? <MiniScreen style={option.style} /> : null}
+      {chat ? <ChatPreview incoming={prompt} text={option.title} /> : option.style?.layout === "motion" ? <MotionPreview style={option.style} /> : option.style ? <MiniScreen style={option.style} /> : null}
```
and `import { MotionPreview } from "@/components/observer/warm-up/motion-preview"`. The caption under each card already comes from `option.title` and `option.hint` (the `!chat` block, lines 32-37), so the word description is always shown, with or without motion.

New file `warm-up/motion-preview.tsx`:
```tsx
import { Check } from "@phosphor-icons/react"

import { cn } from "@/lib/utils"

const rows = ["w-4/5", "w-3/5", "w-2/3"]

/** A tiny scene that moves the way the option says. Decorative: the title and hint under it say the same in words. */
export function MotionPreview({ style }: { style: Record<string, string> }) {
  const move = cn("feel-move", `feel-${style.move ?? "none"}`)
  return (
    <span aria-hidden className="bg-muted/35 grid h-28 w-full place-items-center overflow-hidden rounded-xl border">
      {style.scene === "menu" && (
        <span className="grid w-32 gap-1.5">
          <span className="bg-primary text-primary-foreground w-fit rounded-md px-2.5 py-1 text-xs">Menu</span>
          <span className={cn("bg-card grid gap-1 rounded-lg border p-2 shadow-sm", move)}>
            {rows.map((w) => <span key={w} className={cn("bg-muted h-1.5 rounded-full", w)} />)}
          </span>
        </span>
      )}
      {style.scene === "row" && (
        <span className="grid w-32 gap-1.5">
          <span className={cn("bg-primary/15 border-primary/40 h-5 rounded-md border", move)} />
          <span className="bg-muted h-5 rounded-md" />
          <span className="bg-muted h-5 rounded-md" />
        </span>
      )}
      {style.scene === "press" && (
        <span className={cn("bg-primary text-primary-foreground rounded-md px-4 py-1.5 text-sm", move)}>Order</span>
      )}
      {style.scene === "done" && (
        <span className={cn("bg-primary text-primary-foreground grid size-10 place-items-center rounded-full", move)}>
          <Check weight="bold" className="size-5" />
        </span>
      )}
    </span>
  )
}
```
`index.css`, the shared move classes (one mechanism, one keyframe; settle time of a token spans the first part of each cycle, so the cycle is that time divided by the share; each move plays three times, then rests, then matches the product's own end state; reduced motion plays none):
```css
.feel-none { animation: none; }
@media (prefers-reduced-motion: no-preference) {
  .feel-move { animation: feel calc(var(--feel-dur) / 0.4) var(--feel-ease) 3; }
}
@keyframes feel {
  0% { transform: var(--feel-from, none); opacity: var(--feel-opacity, 1); }
  40%, 100% { transform: none; opacity: 1; }
}
.feel-grow   { --feel-from: scale(0.95); --feel-opacity: 0; --feel-dur: var(--motion-spatial-default-duration); --feel-ease: var(--motion-spatial-default); transform-origin: top left; }
.feel-fade   { --feel-opacity: 0; --feel-dur: var(--motion-effects-default-duration); --feel-ease: var(--motion-effects-default); }
.feel-slide  { --feel-from: translateX(-12px); --feel-opacity: 0; --feel-dur: var(--motion-spatial-fast-duration); --feel-ease: var(--motion-spatial-fast); }
.feel-push   { --feel-from: translateY(-10px); --feel-opacity: 0; --feel-dur: var(--motion-spatial-default-duration); --feel-ease: var(--motion-spatial-default); }
.feel-spring { --feel-from: translateY(-10px) scale(0.9); --feel-opacity: 0; --feel-dur: var(--motion-spatial-slow-duration); --feel-ease: var(--motion-spatial-slow); }
.feel-squeeze{ --feel-from: scale(0.97); --feel-dur: var(--motion-spatial-fast-duration); --feel-ease: var(--motion-spatial-fast); }
.feel-glow   { --feel-opacity: 0.5; --feel-dur: var(--motion-effects-fast-duration); --feel-ease: var(--motion-effects-fast); }
.feel-bounce { --feel-from: scale(0.9); --feel-dur: var(--motion-spatial-slow-duration); --feel-ease: var(--motion-spatial-slow); }
.feel-settle { --feel-from: scale(1.08); --feel-dur: var(--motion-spatial-default-duration); --feel-ease: var(--motion-spatial-default); }
.feel-pop    { --feel-from: scale(0.6); --feel-opacity: 0; --feel-dur: var(--motion-spatial-slow-duration); --feel-ease: var(--motion-spatial-slow); }
```
Why these properties and tokens: only transform and opacity; spatial springs for movement (they may overshoot, which is what "springy" and "pop" options are showing, and the repo's rule is that only spatial springs bounce), effects springs for fades and glow. Whether the spatial token overshoots visibly at these small distances is not measured; if "springs in" and "slides in" look the same, enlarge the starting offset of the lively moves, not the duration.
Honouring reduced motion: no preview animates; each shows its end state and the caption states the move in words. The game stays playable and keeps its meaning.
Frame cost: four small elements per card on the compositor. Step 5 measures what it can.

Hazards and open points (not verified):
- The spring tokens are used as animation timing functions, not as transition ones. If they are `linear(...)` strings they work in both; confirm by reading `--motion-*` in the design-system `tokens.css` or in the running page, `getComputedStyle(document.documentElement).getPropertyValue("--motion-spatial-default")`.
- `calc(var(--feel-dur) / 0.4)` needs `--feel-dur` to be a time (a number plus ms or s); same check.
- Previews on four cards start together because the dialog mounts them together; no shared timer is needed. Cards for the next round remount, so they replay.
- Playing it twice in one session: the previews play on mount only; there is no replay on hover (hover is rejected for this surface).
Feel-check: judge the game at slow speed and at real speed; the check is whether a person can tell the four options apart at a glance. If two read the same, change the starting offsets before changing anything else.

---

## Amendment to step 3
`3-opportunities.md` row 2 said reduced motion should advance at once. P2 changes this: the beat is opacity only on an effects spring, which reduced motion keeps (gentler, not zero), so it is kept.
