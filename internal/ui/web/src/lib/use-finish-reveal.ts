import { useEffect, useRef } from "react"

import { cssEase, motionTokens } from "@/lib/motion"

const REVEAL_MS = 600

/**
 * Reveals the chequered finish layer once, when `finished` turns true while the page is open. Only network (`fresh`)
 * data counts, and only for the conversation already on screen, so cached first renders and navigation never play it.
 */
export function useFinishReveal<T extends HTMLElement>(conversationId: string, finished: boolean, fresh: boolean) {
  const ref = useRef<T>(null)
  const was = useRef<{ id: string; finished: boolean } | null>(null)
  useEffect(() => {
    if (!fresh) return
    const before = was.current?.id === conversationId ? was.current.finished : true
    was.current = { id: conversationId, finished }
    const el = ref.current
    if (before || !finished || !el) return
    try {
      if (typeof Element.prototype.animate !== "function" || window.matchMedia("(prefers-reduced-motion: reduce)").matches) return
      const key = `t12.finish.${conversationId}`
      if (sessionStorage.getItem(key)) return
      sessionStorage.setItem(key, "1")
    } catch {
      return
    }
    el.animate([{ clipPath: "inset(0 100% 0 0)" }, { clipPath: "inset(0 0 0 0)" }], { duration: REVEAL_MS, easing: cssEase(motionTokens.easeOut) })
  }, [conversationId, finished, fresh])
  return ref
}
