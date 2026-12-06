// A pending decision change the person staged on the decisions page; all of them go out in one POST /api/c/{id}/changes.
export type PendingChange = { decision: string; to: string }

// The server takes at most this many changes in one call.
export const MAX_CHANGES = 20

// stageChange adds a change or replaces the one staged for the same decision; a blank or unchanged `to` unstages it.
export function stageChange(list: readonly PendingChange[], change: PendingChange, current: string): PendingChange[] {
  const to = change.to.trim()
  const rest = list.filter((c) => c.decision !== change.decision)
  if (!to || to === current.trim()) return rest
  const at = list.findIndex((c) => c.decision === change.decision)
  const next = { decision: change.decision, to }
  if (at < 0) return [...rest, next]
  return [...list.slice(0, at), next, ...list.slice(at + 1)]
}

export function unstageChange(list: readonly PendingChange[], decision: string): PendingChange[] {
  return list.filter((c) => c.decision !== decision)
}
