import { useSyncExternalStore } from "react"

import { dismissOverlays } from "@/lib/overlays"

export type ExplainChatContext = {
  conversationId?: string
  project?: string
  lane?: string
  title?: string
  failed?: string
}

type State = {
  open: boolean
  context: ExplainChatContext | null
  sessionKey: number
}

let state: State = { open: false, context: null, sessionKey: 0 }
let hostCount = 0
const listeners = new Set<() => void>()

function emit(): void {
  for (const l of listeners) l()
}

export function registerExplainHost(): () => void {
  hostCount++
  return () => {
    hostCount = Math.max(0, hostCount - 1)
  }
}

export function hasExplainHost(): boolean {
  return hostCount > 0
}

export function openExplainDrawer(context?: ExplainChatContext): void {
  dismissOverlays("explain-chat")
  const sameContext =
    context &&
    state.context &&
    state.context.conversationId === context.conversationId &&
    state.context.lane === context.lane &&
    state.context.failed === context.failed
  state = {
    open: true,
    context: context ?? null,
    sessionKey: sameContext ? state.sessionKey : state.sessionKey + 1,
  }
  emit()
}

export function closeExplainDrawer(): void {
  if (!state.open) return
  state = { ...state, open: false }
  emit()
}

export function resetExplainDrawer(): void {
  state = { open: false, context: null, sessionKey: 0 }
  emit()
}

const subscribe = (l: () => void) => {
  listeners.add(l)
  return () => {
    listeners.delete(l)
  }
}

export function useExplainDrawer(): State {
  return useSyncExternalStore(
    subscribe,
    () => state,
    () => state,
  )
}
