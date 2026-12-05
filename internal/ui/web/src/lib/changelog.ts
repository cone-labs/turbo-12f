import { useSyncExternalStore } from "react"

const KEY_PREFIX = "t12:seen-version:"
const listeners = new Set<() => void>()

function storageKey(email: string): string {
  return `${KEY_PREFIX}${email.trim().toLowerCase()}`
}

function emit(): void {
  for (const fn of listeners) fn()
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener)
  const onStorage = (e: StorageEvent) => {
    if (e.key === null || e.key.startsWith(KEY_PREFIX)) listener()
  }
  window.addEventListener("storage", onStorage)
  return () => {
    listeners.delete(listener)
    window.removeEventListener("storage", onStorage)
  }
}

export function getSeenVersion(email: string): string {
  if (!email) return ""
  try {
    return window.localStorage.getItem(storageKey(email)) ?? ""
  } catch {
    return ""
  }
}

export function markVersionSeen(email: string, version: string): void {
  const v = version.trim()
  if (!email || !v) return
  try {
    if (window.localStorage.getItem(storageKey(email)) === v) return
    window.localStorage.setItem(storageKey(email), v)
  } catch {
    return
  }
  emit()
}

export function useUnseenRelease(email: string, releaseVersion?: string): boolean {
  const seen = useSyncExternalStore(
    subscribe,
    () => getSeenVersion(email),
    () => "",
  )
  const current = releaseVersion?.trim() ?? ""
  return current !== "" && seen !== current
}

const releaseDateFmt = new Intl.DateTimeFormat("en-US", { month: "short", day: "numeric", year: "numeric", timeZone: "UTC" })

export function formatReleaseDate(iso: string): string {
  const parsed = new Date(`${iso}T00:00:00Z`)
  if (Number.isNaN(parsed.getTime())) return iso
  return releaseDateFmt.format(parsed)
}
