# 013 — Animate native `<details>` open/close like the optics Collapsible (progressive)

- **Status**: DONE
- **Commit**: ca696fdf
- **Severity**: LOW (missed opportunity)
- **Category**: Missed opportunities: state indication / cohesion
- **Estimated scope**: 1 file, ~20 lines of CSS

## Problem

The app uses native `<details>` for disclosures in 11 places, and they snap open and shut. Examples:

```tsx
// internal/ui/web/src/components/gantt-chart.tsx:185 — current
<details className="group rounded-lg border">
// internal/ui/web/src/pages/project/ci.tsx:34 — current
<details open={!c.pass} className="group">
// internal/ui/web/src/components/conversation/technical-details.tsx:95 — current
<details className="group/details min-w-0">
// internal/ui/web/src/pages/conversation.tsx:396 — current
<details className="group/choices min-w-0 border-y py-2">
```

Meanwhile the optics `Collapsible` (`components/optics/collapsible.tsx:57-60`) animates its panel open and closed, so the two disclosure styles behave differently. `DESIGN.md` §7 says "native `<dialog>` / `popover` and `<details>` before a scripted overlay". Keep the native element and give it one shared CSS rule.

Frequency is occasional. The purpose is state indication: the panel visibly grows out of its summary.

## Target

Only where the browser supports `interpolate-size` (progressive enhancement per `DESIGN.md` §8; elsewhere the snap stays):

```css
@supports (interpolate-size: allow-keywords) {
  details {
    interpolate-size: allow-keywords;
  }
  details::details-content {
    block-size: 0;
    overflow: clip;
    overflow-clip-margin: 0.25rem;
    transition:
      block-size var(--motion-duration-panel) var(--motion-ease-out),
      content-visibility var(--motion-duration-panel) allow-discrete;
  }
  details[open]::details-content {
    block-size: auto;
  }
  @media (prefers-reduced-motion: reduce) {
    details::details-content {
      transition: none;
    }
  }
}
```

That is 200ms with `cubic-bezier(0.23, 1, 0.32, 1)`. `overflow-clip-margin` keeps 2px focus outlines (`DESIGN.md` §7 Focus) from being cut off at the panel edge. Measured height is the documented exception to transform/opacity-only.

## Repo conventions to follow

- Element defaults live in the `@layer base` block of `internal/ui/web/src/index.css` (it starts at line 208 and ends at line 297, just after the reduced-motion `:is([data-starting-style], [data-ending-style])` rule).
- Tokens `--motion-duration-panel` and `--motion-ease-out` come from `design/tokens/tokens.css`.

## Steps

1. `internal/ui/web/src/index.css`: inside `@layer base`, directly before its closing `}` (line 297), insert the whole `@supports (interpolate-size: allow-keywords) { … }` block from **Target**, indented two spaces like its neighbours.

## Boundaries

- Do NOT add classes to any `<details>` in components. The rule is global on purpose, for one consistent behaviour.
- Do NOT touch `optics/collapsible.tsx`.
- Do NOT polyfill or add JS for browsers without `interpolate-size`.
- If a step doesn't match the code you find (drift since ca696fdf), STOP and report instead of improvising.

## Verification

- **Mechanical** (from `internal/ui/web`): `bun run typecheck`; `bunx vp test run src/pages/conversation.test.tsx` passes (jsdom ignores the rule).
- **Feel check** in a Chromium browser (Chrome 131+): `scripts/dev.sh`, sign in as `dev@local.test` / `dev-pass-1234`.
  - On a project's CI page (`/p/bakery-blog/ci`), open and close a run's details. The body grows out of the summary in about 200ms and shrinks back. The caret rotation (already a `transition-transform`) moves with it.
  - On `http://127.0.0.1:5198/c/r-20261201-090000-0003/overview`, open the Timeline's details (gantt) and a question's "technical details": same behaviour.
  - Tab into a link or button at the very top or bottom edge of an open panel. Its focus outline is not clipped.
  - Safari / Firefox (no `interpolate-size`): details still open instantly with no glitch.
  - Rendering → `prefers-reduced-motion: reduce`: instant.
- **Done when**: every `<details>` animates in supporting browsers and behaves exactly as before elsewhere.
