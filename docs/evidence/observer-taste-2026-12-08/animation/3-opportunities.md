# 3. Animation opportunities (Observer page and warm-ups only)

Builds on `1-remove.md` and `2-improve-plan.md`. Nothing applied; feel not measured. Recon: Tailwind v4 and spring tokens at `internal/ui/web/src/index.css:448-495`, DESIGN.md:125 (transform and opacity only, reduced motion decided beside each animation). Sweep classes: feedback gaps, teleporting state, spatial story, group entrance, gesture seams (none: no drags on this surface), delight budget.

## Part 1: Opportunities (ordered by leverage)

| # | Location | Today | Purpose | Frequency | Suggested motion |
|---|---|---|---|---|---|
| 1 | `warm-up/mini-screen.tsx:179-206` ("While it loads" round, `taste_catalogue.go:78`) | The round asks "A calm bar / A skeleton / Something playful / Nothing" but all four previews are still pictures: the bar sits at a fixed width, the skeleton does not shimmer, the dots do not move. The person picks a motion style without seeing motion. | Explanation (the answer is only honest if they can see it) | Rare, once per game | Make each preview move with tokens only. Bar: inner span `translateX` from -100% to 100% on loop. A transition cannot loop, so this needs one keyframe in `index.css`, timed with `var(--motion-effects-slow-duration)` and `var(--motion-effects-slow)`, inside `@media (prefers-reduced-motion: no-preference)`. Skeleton: opacity 1 to 0.5 pulse, same duration. Playful: three dots `translateY(-4px)` offset by a third of the duration each. None: stays still. Reduced motion: all four render still, plus the existing text, since the choice is about taste and the label carries it |
| 2 | `warm-up/rounds-game.tsx:21` (`Choice`) | Chosen card gets colour only, then the round swaps at once | Feedback and preventing a jarring change | Few per game | On pick, mark the card `data-chosen`, fade the others to `opacity-40` on `spring-effects-fast`, advance on a timer of the same token duration (read from `--motion-effects-fast-duration`), ignore taps during the beat. Reduced motion: advance at once |
| 3 | `warm-up/warm-up-dialog.tsx:20-27` (reflection lines) | "What I noticed" lines all appear together | Delight (rare moment, the Observer "reading you") | Rare | Each `<li>`: `starting:opacity-0 transition-opacity spring-effects-default`, `style={{ transitionDelay: ... }}` capped at the third line; no movement; reduced motion: no delay |
| 4 | `warm-up/balloons-game.tsx` | Pump growth springs (spatial), pop is broken (see plan 001), nothing marks banking a coin | Feedback | Occasional | After plan 001: on Collect, the coin count (`tabular-nums` span) does a quick `scale` 1 to 1.15 and back via `spring-spatial-fast`. Transform only. Reduced motion: no scale |
| 5 | `warm-up/pick-game.tsx:60-72` ("What matters") | Selected card swaps border and glyph weight instantly; icon fill jumps | State indication | One game, twelve toggles | Glyph `scale` 1 to 1.12 on select, `spring-spatial-fast`, only on turning on. Reduced motion: none |
| 6 | New: animation-taste warm-up | The Observer collects no signal about motion taste, though the person asked for it | Explanation and delight (rare, opt-in) | Rare | See Part 4 |

## Part 2: Rejected

- `observer/trait-radar.tsx` polygon draw-in on load: **Rejected: functional data the person reads (Function).**
- `observer/evidence-heat.tsx` cell fade-in: **Rejected: functional data (Function).**
- Page tile reveal on scroll: **Rejected: no purpose; occasional visit does not earn it.**
- Right call / Not me result: **Rejected: a tap that writes is already confirmed by the entry changing; a celebratory animation would be decoration on a repeated judgement.**
- Disclosure open/close (`portrait.tsx:52-65`, `observer-shared.tsx:135-140`): panels come from the shared collapsible, outside scope. Caret already rotates.

## Part 3: Verdict
This surface needs very little. The one gap that matters: a warm-up whose subject is motion ("While it loads") shows nothing moving. Highest leverage: #1. Then #2 and #3. Hand off with `improve-animations plan <row>`; exact diffs follow in step 4.

## Part 4: A warm-up that collects taste in animation (proposal only)

Name: **Feel it** (about forty seconds). Blurb: "Four moves for the same thing. Tap the one that feels right."

Why this fits the surface: the rounds game already draws whatever the server sends (`style` map on each option: `taste_catalogue.go:7-10`, `api/types.ts` `TasteOption.style`; `mini-screen.tsx` switches on `style.layout`). A new `layout` value, `motion`, needs no new game kind and no new component beyond one preview case, so scoring, serving (`internal/ui/taste.go:87`) and the dialog stay as they are.

How a round works. Each round shows three or four cards. Every card is a small real preview that moves on loop, using the repo's own springs, so what they pick is what the product could actually do:
- Round "A menu opens": scale-and-fade from the trigger (spatial-default, a little bounce), plain fade (effects-default), slide from the edge (spatial-fast), no motion (instant).
- Round "A row is added to a list": slides in with a push (spatial), fades in place, grows open, just appears.
- Round "You press a button": squeezes (scale 0.97), glows (opacity), springs back with bounce, nothing.
- Round "Something finishes": a settle with overshoot, a quiet tick, a burst of confetti-like dots, nothing.
- Round "A panel closes": quick, same as opening, slow and soft, instant.
Each preview loops with a still pause so it reads as a cycle, runs only while the card is on screen, and stops while the tab is hidden. Only transform and opacity animate. Under `prefers-reduced-motion: reduce` the previews do not loop: each shows its end state, and a one-line caption under the card says what it does in words ("Grows from the button", "Fades in"), so the person can still choose by description. The caption is shown always; it also keeps the screen readable by assistive tech.

What each choice means. New axes would be added in `internal/access/taste.go` (current list at taste.go:20-33 has none for motion). Suggested two, written in the same two-ended form:
- `motion` "Motion", low "Still", high "Lively": no motion and plain fades lean low; bounce, overshoot, bursts lean high.
- `tempo` "Pace of motion", low "Unhurried", high "Snappy": instant and quick lean high; slow and soft lean low.
Each option gets one or two effects (`fx("motion", -0.6), fx("tempo", 0.5)`), exactly as other options do, and a `tag` such as `"snappy motion"` so the portrait sentence in `taste.go:141-148` style has a phrase. Existing axes `look` and `novelty` can also take a small effect from the bouncy and burst options, because they are the same taste.

Making it not feel like a form. The cards move, there is no scale or question text beyond the one prompt, one tap per round, and a short reflection afterwards: "You pick the quick ones and skip the bounce." The reflection uses plain words and no numbers.

Open points (not verified): whether the loop needs a shared timer so four previews stay in step; whether the server catalogue test counts options per round (check `internal/access` tests before adding a layout value). Exact snippets are in `4-proposals.md`.
