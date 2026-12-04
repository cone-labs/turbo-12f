import type { InboxItem, ProjectPage } from "@/api/types"
import { nowTone } from "@/components/status"

type Row = ProjectPage["requests"][number]

export const isFinished = (r: Pick<Row, "state">) => r.state.startsWith("done")

export const isStopped = (r: Pick<Row, "state" | "now">) => !isFinished(r) && nowTone(r.now ?? "") === "danger"

export function urgentRank(r: Pick<Row, "state" | "now" | "needsYou">): number {
  if (isFinished(r)) return 3
  if (isStopped(r)) return 0
  if (r.needsYou) return 1
  return 2
}

export function sortUrgentFirst<T extends Pick<Row, "id" | "state" | "now" | "needsYou" | "updated">>(rows: readonly T[]): T[] {
  return rows.toSorted((a, b) => urgentRank(a) - urgentRank(b) || b.updated - a.updated || a.id.localeCompare(b.id))
}

export type Need =
  | { kind: "decision"; key: string; item: InboxItem }
  | { kind: "stopped"; key: string; request: Row }

export function projectNeeds(d: Pick<ProjectPage, "inbox" | "requests">): Need[] {
  const asked = new Set(d.inbox.map((i) => i.request))
  return [
    ...d.requests
      .filter((r) => isStopped(r) && !asked.has(r.id))
      .toSorted((a, b) => b.updated - a.updated || a.id.localeCompare(b.id))
      .map((request): Need => ({ kind: "stopped", key: `stopped-${request.id}`, request })),
    ...d.inbox.map((item): Need => ({ kind: "decision", key: `${item.request}-${item.kind}-${item.lane}`, item })),
  ]
}

export function inProgress(d: Pick<ProjectPage, "inbox" | "requests">): Row[] {
  const listed = new Set(projectNeeds(d).map((n) => (n.kind === "decision" ? n.item.request : n.request.id)))
  return d.requests.filter((r) => !isFinished(r) && !listed.has(r.id)).toSorted((a, b) => b.updated - a.updated || a.id.localeCompare(b.id))
}
