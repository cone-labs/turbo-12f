#!/usr/bin/env bun

import { readdirSync, readFileSync, statSync } from "node:fs"
import { join, relative } from "node:path"

const root = join(import.meta.dirname, "..")
const roots = ["src"]
const extensions = [".ts", ".tsx", ".css"]
const skipDirs = new Set(["node_modules", "dist"])

const rawColourAllowlist: Record<string, string> = {
  "src/index.css": "token definitions (the light/dark values the rest of the UI reads through var())",
  "src/components/language-mark.tsx": "each language's brand colour, shown as data next to its name",
  "src/components/mock/designs.ts": "palettes of the mock designs the user is choosing between (content, not chrome)",
  "src/components/signoff/annotate.ts": "pen colours painted into the user's screenshot annotation (image data)",
  "src/components/interactive-question-card.tsx": "fallback look options, swatches of the user's product palette",
}

const paletteNames =
  "slate|gray|zinc|neutral|stone|red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose"
const colourUtilities =
  "bg|text|border|ring|ring-offset|from|to|via|fill|stroke|outline|decoration|shadow|accent|caret|divide|placeholder|inset-shadow|drop-shadow"

const rules: Array<{
  id: string
  message: string
  test: RegExp
  allowlisted?: (file: string) => boolean
  skip?: (match: string) => boolean
}> = [
  {
    id: "palette",
    message: "Tailwind palette colour; use a token (bg-card, text-success, text-muted-foreground, border-border...)",
    test: new RegExp(
      `(?<![\\w-])(?:[a-z0-9-]+:)*-?(?:${colourUtilities})-(?:${paletteNames})-\\d{2,3}(?:/\\d+)?(?![\\w-])`,
    ),
  },
  {
    id: "palette-var",
    message: "Tailwind palette variable (var(--color-blue-800)); use a token",
    test: new RegExp(`--color-(?:${paletteNames})-\\d{2,3}`),
  },
  {
    id: "white-black",
    message: "Fixed white or black; use background, foreground or a token",
    test: /(?<![\w-])(?:[a-z0-9-]+:)*(?:bg|text|border|ring|fill|stroke|from|to|via)-(?:white|black)(?:\/\d+)?(?![\w-])/,
  },
  {
    id: "raw-colour",
    message: "Raw colour value; use a CSS variable from tokens.css",
    test: /(?<![&\w])#(?:[0-9a-fA-F]{8}|[0-9a-fA-F]{6}|[0-9a-fA-F]{4}|[0-9a-fA-F]{3})(?![\w-])|\b(?:rgba?|hsla?|oklch|oklab|lab|lch|hwb)\(/,
    allowlisted: (file) => file in rawColourAllowlist,
  },
  {
    id: "emoji",
    message: "Emoji; use an icon or a word",
    test: /\p{Emoji_Presentation}|\p{Extended_Pictographic}\uFE0F/u,
  },
  {
    id: "serif",
    message: "Serif face; the system is Geist Sans and Geist Mono only",
    test: /(?<![\w-])font-serif(?![\w-])|\bui-serif\b|\bGeorgia\b|\bTimes New Roman\b|font-?[Ff]amily[^;\n]*(?<!sans-)\bserif\b/,
  },
  {
    id: "weight",
    message: "Weight 700 or heavier; the system uses 400, 500 and 600",
    test: /(?<![\w-])(?:[a-z0-9-]+:)*font-(?:bold|extrabold|black)(?![\w-])/,
  },
  {
    id: "uppercase",
    message: "ALL-CAPS label; use sentence case",
    test: /(?<![\w-])(?:[a-z0-9-]+:)*(?:uppercase|text-transform:\s*uppercase)(?![\w-])/,
    skip: (match) => match.includes("first-letter:"),
  },
  {
    id: "transition-all",
    message: "transition-all; name the properties that change (transition-colors, transition-[opacity,scale])",
    test: /(?<![\w-])(?:[^\s"'`]*:)?transition-all(?![\w-])|transition:\s*all\b/,
  },
  {
    id: "tiny-text",
    message: "Text below 12px; use text-xs or larger",
    test: /(?<![\w-])(?:[^\s"'`]*:)?text-\[(?:(?:\d|1[01])px|0\.(?:[0-6]\d*|7[0-4]\d*)rem)\]/,
  },
  {
    id: "physical",
    message:
      "Physical left/right utility; use the logical one so RTL mirrors (ms-, me-, ps-, pe-, text-start, border-s, rounded-s, inset-s-)",
    // Tailwind v4 accepts `!` leading or trailing the utility.
    test: /(?<=^|[\s"'`])(?:[^\s"'`]*:)?!?-?(?:(?:m[lr]|p[lr]|scroll-[mp][lr]|border-[lr]|rounded-(?:tl|tr|bl|br|l|r)|left|right)-(?:[\d[(]|auto\b|full\b|px\b|none\b|sm\b|md\b|lg\b|xl\b|2xl\b|3xl\b|4xl\b|(?:[a-z]+-)*[a-z]+\/\d)[^\s"'`]*|(?:text-(?:left|right)|border-[lr]|rounded-[lr])!?)(?=$|[\s"'`])/,
    skip: (match) => /side=|direction=|\.line/.test(match) || /(?:left|right)-(?:1\/2|\[50%\])$/.test(match),
  },
  {
    id: "ungated-spin",
    message: "Spinner runs under reduced motion; use motion-safe:animate-spin (DESIGN.md §8 Motion)",
    test: /(?<=^|[\s"'`])(?:[^\s"'`]*:)?animate-spin(?![\w-])/,
    skip: (match) => match.includes("motion-safe:"),
  },
  {
    id: "motion-curve",
    message:
      "Hand-picked easing or duration; use a spring utility (spring-effects-fast for colour and opacity, spring-spatial-default for movement, ...; DESIGN.md §8)",
    test: /(?<![\w-])(?:[^\s"'`]*:)?(?:(?:ease-(?:out|in|in-out|drawer)|duration-(?!0(?!\d))\d+)(?![\w-])|(?:ease|duration)-[[(])/,
  },
  {
    id: "motion-transition",
    message: "Hand-picked motion/react or WAAPI timing; pass spring(name, reducedMotion) or springCss(name) from lib/motion",
    test: /\bease:\s*\[|type:\s*"spring",\s*(?:duration|bounce)|\bcubic-bezier\(/,
    allowlisted: (file) => !/\.tsx?$/.test(file),
  },
  {
    id: "spring-layout",
    message: "Spatial spring on a layout property; use spring-effects-<speed> (no overshoot, shorter), or move it with transform",
    test: /^(?=.*\bspring-spatial-).*transition-\[[^\]]*\b(?:width|height|top|left|right|bottom|margin|padding|inset[\w-]*|grid-template[\w-]*)\b/,
    allowlisted: () => false,
  },
  {
    id: "spring-spatial",
    message: "A transform transition with no spring; name spring-spatial-<speed> (position, scale and orientation are spatial motion)",
    test: /^(?!.*\bspring-)(?=.*\btransition-(?:transform|\[[^\]]*\b(?:transform|translate|scale|rotate)\b[^\]]*\]))/,
    allowlisted: (file) => file.startsWith("src/components/cone-labs/") || !/\.tsx?$/.test(file),
  },
]

function walk(dir: string, out: Array<string>): void {
  for (const name of readdirSync(dir)) {
    if (skipDirs.has(name) || /\.test\.tsx?$/.test(name) || name === "test-setup.ts") continue
    const path = join(dir, name)
    if (statSync(path).isDirectory()) walk(path, out)
    else if (extensions.some((e) => name.endsWith(e))) out.push(path)
  }
}

const files: Array<string> = []
for (const r of roots) walk(join(root, r), files)

let violations = 0
for (const path of files.sort()) {
  const file = relative(root, path)
  const lines = readFileSync(path, "utf8").split("\n")
  lines.forEach((line, i) => {
    const allowed = /design-check:\s*allow/.test(line) || /design-check:\s*allow/.test(lines[i - 1] ?? "")
    if (allowed) return
    for (const rule of rules) {
      if (rule.allowlisted?.(file)) continue
      const match = rule.skip
        ? [...line.matchAll(new RegExp(rule.test.source, `${rule.test.flags}g`))].find((m) => !rule.skip?.(m[0]))
        : rule.test.exec(line)
      if (!match) continue
      violations += 1
      console.error(`${file}:${i + 1}  [${rule.id}] ${match[0]}  ${rule.message}`)
    }
  })
}

if (violations > 0) {
  console.error(
    `\n${violations} design violation${violations === 1 ? "" : "s"}. Fix them, or mark an intentional one with "design-check: allow <reason>".`,
  )
  process.exit(1)
}
console.log(`Design check passed (${files.length} files).`)
