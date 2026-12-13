import type { RailId } from "@/components/conversation/observer-slot"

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
  }
}

const PENDING = Symbol("pending")

export type Baseline = Map<RailId, string | null | typeof PENDING>

export type RailOffer = { id: RailId; fresh: string | null; ready: boolean }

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

export function tokenOf(text: string): string {
  let h = 5381
  for (let i = 0; i < text.length; i++) h = ((h << 5) + h + text.charCodeAt(i)) | 0
  return `${text.length}:${(h >>> 0).toString(36)}`
}
