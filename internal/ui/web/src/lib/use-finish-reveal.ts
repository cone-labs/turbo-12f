import { useEffect, useRef } from "react"

import { springCss } from "@/lib/motion"

export function useFinishReveal<T extends HTMLElement>(conversationId: string, finished: boolean, { isFresh }: { isFresh: boolean }) {
  const ref = useRef<T>(null)
  const was = useRef<{ id: string; finished: boolean } | null>(null)
  useEffect(() => {
    if (!isFresh) return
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
    el.animate([{ clipPath: "inset(0 100% 0 0)" }, { clipPath: "inset(0 0 0 0)" }], springCss("spatial-slow"))
  }, [conversationId, finished, isFresh])
  return ref
}
