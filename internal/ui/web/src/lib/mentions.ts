/** A mention is `@` followed by a label the page knows; it is one block, so editing treats it as one. */
export type Range = readonly [start: number, end: number]
export type Segment = { text: string; mention: boolean }

const wordChar = /[\p{L}\p{N}_]/u

const isWord = (ch: string | undefined): boolean => ch !== undefined && wordChar.test(ch)

/** Where the mentions sit in `text`, left to right. A label counts only as a whole word and not inside an address. */
export function mentionRanges(text: string, labels: readonly string[]): Range[] {
  const tokens = labels.map((label) => `@${label}`).sort((a, b) => b.length - a.length)
  const out: Range[] = []
  let i = 0
  while (i < text.length) {
    if (text[i] === "@" && !isWord(text[i - 1])) {
      const hit = tokens.find((token) => text.startsWith(token, i) && !isWord(text[i + token.length]))
      if (hit) {
        out.push([i, i + hit.length])
        i += hit.length
        continue
      }
    }
    i++
  }
  return out
}

export function mentionSegments(text: string, ranges: readonly Range[]): Segment[] {
  const out: Segment[] = []
  let at = 0
  for (const [start, end] of ranges) {
    if (start > at) out.push({ text: text.slice(at, start), mention: false })
    out.push({ text: text.slice(start, end), mention: true })
    at = end
  }
  if (at < text.length) out.push({ text: text.slice(at), mention: false })
  return out
}

/** Backspace or Delete next to a mention takes the whole block. Null when the caret is not touching one. */
export function deleteMention(text: string, caret: number, key: "Backspace" | "Delete", ranges: readonly Range[]): { text: string; caret: number } | null {
  const hit = ranges.find(([start, end]) => (key === "Backspace" ? end === caret : start === caret))
  return hit ? { text: text.slice(0, hit[0]) + text.slice(hit[1]), caret: hit[0] } : null
}

/** An arrow key next to a mention steps over the whole block. Null when the caret is not touching one. */
export function stepOverMention(caret: number, dir: "left" | "right", ranges: readonly Range[]): number | null {
  const hit = ranges.find(([start, end]) => (dir === "left" ? end === caret : start === caret))
  return hit ? (dir === "left" ? hit[0] : hit[1]) : null
}

/** A caret inside a mention moves to its nearer edge. Null when it is already outside. */
export function snapOutOfMention(caret: number, ranges: readonly Range[]): number | null {
  const hit = ranges.find(([start, end]) => caret > start && caret < end)
  return hit ? (caret - hit[0] < hit[1] - caret ? hit[0] : hit[1]) : null
}
