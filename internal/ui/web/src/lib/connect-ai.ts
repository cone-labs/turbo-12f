import { useEffect, useSyncExternalStore } from "react"

import type { AiProviderId } from "@/lib/ai-providers"

/** Whether the Connect an AI dialog is open, and which AI it opened on. One dialog, shared by every Connect button. */
type State = { open: boolean; provider: AiProviderId | null }

let state: State = { open: false, provider: null }
const listeners = new Set<() => void>()
const changed = new Set<() => void>()

const emit = () => {
  for (const l of listeners) l()
}

export function openConnectAI(provider: AiProviderId | null = null): void {
  state = { open: true, provider }
  emit()
}

export function closeConnectAI(): void {
  if (!state.open) return
  state = { open: false, provider: null }
  emit()
}

export function useConnectAI(): State {
  return useSyncExternalStore(
    (l) => {
      listeners.add(l)
      return () => listeners.delete(l)
    },
    () => state,
    () => state,
  )
}

/** Something that connected or disconnected an AI: pages that show connections or capabilities read them again. */
export function notifyConnectionsChanged(): void {
  for (const l of [...changed]) l()
}

export function useOnConnectionsChanged(fn: () => void): void {
  useEffect(() => {
    changed.add(fn)
    return () => void changed.delete(fn)
  }, [fn])
}
