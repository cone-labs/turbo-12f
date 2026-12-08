import type { RailId } from "@/components/conversation/observer-slot"

/** What the person has already looked at in one conversation: the token of the newest content each panel showed them. */
export type Seen = Partial<Record<RailId, string>>

const seenKey = (conversation: string) => `t12.rail-seen.${conversation}`

export function readSeen(conversation: string): Seen {
  try {
    const parsed: unknown = JSON.parse(window.localStorage.getItem(seenKey(conversation)) ?? "{}")
    return parsed && typeof parsed === "object" ? (parsed as Seen) : {}
  } catch {
    return {}
  }
}

export function writeSeen(conversation: string, seen: Seen): void {
  try {
    window.localStorage.setItem(seenKey(conversation), JSON.stringify(seen))
  } catch {
    // Private mode or a full disk: the dots just come back on the next visit.
  }
}

const PENDING = Symbol("pending")

/** What each panel offered the last time we looked; `PENDING` while its data is still loading. */
export type Baseline = Map<RailId, string | null | typeof PENDING>

export type RailOffer = { id: RailId; fresh: string | null; ready: boolean }

/**
 * Compares what the panels offer now with what they offered last time and names the first one whose content is new
 * and unseen, in panel order. The first call (`first`) only records the baseline, so content that was already there
 * when the page opened never counts as new. Content a panel gains while its data is loading is part of that baseline
 * too.
 */
export function newContent(baseline: Baseline, offers: RailOffer[], seen: Seen, first: boolean): RailId | null {
  let found: RailId | null = null
  for (const { id, fresh, ready } of offers) {
    const before = baseline.get(id)
    baseline.set(id, ready ? fresh : PENDING)
    if (first || !ready || before === PENDING) continue
    if (fresh !== null && fresh !== before && fresh !== seen[id]) found ??= id
  }
  return found
}

/** A short, stable token for a long text, so a rewritten plan counts as new and an unchanged one does not. */
export function tokenOf(text: string): string {
  let h = 5381
  for (let i = 0; i < text.length; i++) h = ((h << 5) + h + text.charCodeAt(i)) | 0
  return `${text.length}:${(h >>> 0).toString(36)}`
}
