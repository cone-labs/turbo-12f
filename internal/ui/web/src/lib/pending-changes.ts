export type PendingChange = { decision: string; to: string }

export const MAX_CHANGES = 20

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
