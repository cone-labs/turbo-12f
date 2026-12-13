# check-design

Fails when the factory web UI drifts from the turbo-12f design system (`DESIGN.md` §4, §7, §8). Ported from the design repo's `scripts/check-design.ts` (v0.2.0) with the same rules.

```
bun scripts/check-design.ts
```

A line, or the line after a `design-check: allow <reason>` comment, can opt out on purpose. The script greps for that marker, so keep it.

## Rules

- Tailwind palette colour classes (use the tokens: `bg-card`, `text-success`, `border-border`, ...)
- raw hex / `rgb()` / `hsl()` / `oklch()` colours outside the allowlist
- emoji
- serif faces
- ALL-CAPS labels (`uppercase`)
- weights above 600 (`font-bold`, `font-extrabold`, `font-black`)
- `transition-all` (name the properties that change)
- text below 12px
- physical left/right utilities (use `ms-`, `pe-`, `text-start`, `inset-s-`, ...)
- a spinner without `motion-safe:` (`DESIGN.md` §8 Motion: reduced motion is decided per animation, next to it)
- hand-picked easing and duration (`ease-out`, `ease-[...]`, `duration-150`, `duration-(--x)`, `cubic-bezier()`, motion's `ease: [...]`): motion uses the springs, the `spring-*` utilities in CSS, `spring()` from `lib/motion` in `motion/react` and `springCss()` for WAAPI
- a spatial spring on a layout property (`width`, `height`, `margin`, `grid-template-rows`, ...): its overshoot and longer settle re-lay out the page for longer; layout transitions use the effects spring of the same speed

## Raw-colour allowlist

Files whose raw colours are token definitions or user-visible data, not styling:

- `src/index.css`: token definitions (the light/dark values the rest of the UI reads through `var()`)
- `src/components/language-mark.tsx`: each language's brand colour, shown as data next to its name
- `src/components/mock/designs.ts`: palettes of the mock designs the user is choosing between (content, not chrome)
- `src/components/signoff/annotate.ts`: pen colours painted into the user's screenshot annotation (image data)
- `src/components/interactive-question-card.tsx`: fallback look options, swatches of the user's product palette
