import { useSyncExternalStore } from "react"

type Dock = {
  trigger: HTMLElement | null
  explainTrigger: HTMLElement | null
  choicesTrigger: HTMLElement | null
  railTrigger: HTMLElement | null
  drawer: HTMLElement | null
  room: boolean
}

let dock: Dock = { trigger: null, explainTrigger: null, choicesTrigger: null, railTrigger: null, drawer: null, room: false }
const dockListeners = new Set<() => void>()

function patchDock(next: Partial<Dock>): void {
  const merged = { ...dock, ...next }
  if (
    merged.trigger === dock.trigger &&
    merged.explainTrigger === dock.explainTrigger &&
    merged.choicesTrigger === dock.choicesTrigger &&
    merged.railTrigger === dock.railTrigger &&
    merged.drawer === dock.drawer &&
    merged.room === dock.room
  )
    return
  dock = merged
  for (const l of dockListeners) l()
}

export const setObserverSlot = (el: HTMLElement | null): void => patchDock({ trigger: el })
export const setExplainSlot = (el: HTMLElement | null): void => patchDock({ explainTrigger: el })
export const setChoicesSlot = (el: HTMLElement | null): void => patchDock({ choicesTrigger: el })
export const setRailSlot = (el: HTMLElement | null): void => patchDock({ railTrigger: el })
export const setObserverDrawerSlot = (el: HTMLElement | null): void => patchDock({ drawer: el })
export const setObserverRoom = (room: boolean): void => patchDock({ room })

const subscribeDock = (l: () => void) => {
  dockListeners.add(l)
  return () => dockListeners.delete(l)
}

export function useObserverDock(): Dock {
  return useSyncExternalStore(
    subscribeDock,
    () => dock,
    () => dock,
  )
}

const OPEN_KEY = "t12.observer-drawer"

function readOpen(): boolean {
  try {
    return window.sessionStorage.getItem(OPEN_KEY) === "1"
  } catch {
    return false
  }
}

let open = readOpen()
const openListeners = new Set<() => void>()

export function setObserverDrawerOpen(next: boolean): void {
  if (open === next) return
  open = next
  try {
    if (next) window.sessionStorage.setItem(OPEN_KEY, "1")
    else window.sessionStorage.removeItem(OPEN_KEY)
  } catch {
  }
  for (const l of openListeners) l()
}

const subscribeOpen = (l: () => void) => {
  openListeners.add(l)
  return () => openListeners.delete(l)
}

export function useObserverDrawerOpen(): boolean {
  return useSyncExternalStore(
    subscribeOpen,
    () => open,
    () => false,
  )
}

let choicesOpen = false
const choicesListeners = new Set<() => void>()

export function setChoicesDrawerOpen(next: boolean): void {
  if (choicesOpen === next) return
  choicesOpen = next
  for (const l of choicesListeners) l()
}

const subscribeChoices = (l: () => void) => {
  choicesListeners.add(l)
  return () => choicesListeners.delete(l)
}

export function useChoicesDrawerOpen(): boolean {
  return useSyncExternalStore(
    subscribeChoices,
    () => choicesOpen,
    () => false,
  )
}

export type RailId = "project" | "mock" | "plan" | "decisions"

let railOpen: RailId | null = null
const railListeners = new Set<() => void>()

export function setRailDrawerOpen(next: RailId | null): void {
  if (railOpen === next) return
  railOpen = next
  for (const l of railListeners) l()
}

const subscribeRail = (l: () => void) => {
  railListeners.add(l)
  return () => railListeners.delete(l)
}

export function useRailDrawer(): RailId | null {
  return useSyncExternalStore(
    subscribeRail,
    () => railOpen,
    () => null,
  )
}

const leavingIds = new Set<string>()
const leavingListeners = new Set<() => void>()
let anyLeaving = false

export function setDrawerLeaving(id: string, on: boolean): void {
  if (on === leavingIds.has(id)) return
  if (on) leavingIds.add(id)
  else leavingIds.delete(id)
  anyLeaving = leavingIds.size > 0
  for (const l of leavingListeners) l()
}

const subscribeLeaving = (l: () => void) => {
  leavingListeners.add(l)
  return () => leavingListeners.delete(l)
}

export function useAnyDrawerLeaving(): boolean {
  return useSyncExternalStore(
    subscribeLeaving,
    () => anyLeaving,
    () => false,
  )
}
