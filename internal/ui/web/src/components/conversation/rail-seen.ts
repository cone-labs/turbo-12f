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

export type RailOffer = { id: RailId; contentToken: string | null; dataIsCurrent: boolean }

const baselineOf = ({ contentToken, dataIsCurrent }: RailOffer) => (dataIsCurrent ? contentToken : PENDING)

export function recordBaseline(baseline: Baseline, offers: RailOffer[]): void {
  for (const offer of offers) baseline.set(offer.id, baselineOf(offer))
}

export function newContent(baseline: Baseline, offers: RailOffer[], seen: Seen): RailId | null {
  let found: RailId | null = null
  for (const offer of offers) {
    const before = baseline.get(offer.id)
    baseline.set(offer.id, baselineOf(offer))
    if (!offer.dataIsCurrent || before === PENDING) continue
    const { id, contentToken } = offer
    if (contentToken !== null && contentToken !== before && contentToken !== seen[id]) found ??= id
  }
  return found
}

export type AutoOpenSituation = {
  arrived: RailId | null
  roomBeside: boolean
  otherDrawerShowing: boolean
  openPanelHasNews: boolean
  focusInDrawer: boolean
  overlayShowing: boolean
}

export function shouldAutoOpen(s: AutoOpenSituation): boolean {
  return s.arrived !== null && s.roomBeside && !s.otherDrawerShowing && !s.openPanelHasNews && !s.focusInDrawer && !s.overlayShowing
}

export function tokenOf(text: string): string {
  let h = 5381
  for (let i = 0; i < text.length; i++) h = ((h << 5) + h + text.charCodeAt(i)) | 0
  return `${text.length}:${(h >>> 0).toString(36)}`
}
