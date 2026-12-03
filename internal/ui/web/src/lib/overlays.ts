import { useEffect, useRef } from "react"

type DismissListener = (except?: string) => void

const listeners = new Set<DismissListener>()

/** Closes every open drawer, sheet, popover, dropdown menu, and global dialog except the one matching `except`. */
export function dismissOverlays(except?: string): void {
  for (const listener of [...listeners]) {
    listener(except)
  }
}

export function subscribeOverlayDismiss(listener: DismissListener): () => void {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

export function useOverlayDismiss(id: string | undefined, onDismiss: () => void): void {
  const cb = useRef(onDismiss)
  useEffect(() => {
    cb.current = onDismiss
  })
  useEffect(() => {
    return subscribeOverlayDismiss((except) => {
      if (id && except === id) return
      cb.current()
    })
  }, [id])
}
