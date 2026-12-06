import { useEffect, useRef } from "react"

import { cssEase, motionTokens } from "@/lib/motion"

const REVEAL_MS = 600

/** Reveals the chequered finish layer once, when `finished` turns true while the page is open. */
export function useFinishReveal<T extends HTMLElement>(conversationId: string, finished: boolean) {
  const ref = useRef<T>(null)
  const was = useRef(finished)
  useEffect(() => {
    const before = was.current
    was.current = finished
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
  }, [conversationId, finished])
  return ref
}
