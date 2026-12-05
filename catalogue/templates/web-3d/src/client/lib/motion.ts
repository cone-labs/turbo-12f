import { useState, useSyncExternalStore } from "react"

export type MotionInputs = {
  reducedMotion: boolean
  hidden: boolean
  automated: boolean
  choice: "play" | "pause" | null
}

export function shouldAnimate({ reducedMotion, hidden, automated, choice }: MotionInputs): boolean {
  if (hidden) return false
  if (choice !== null) return choice === "play"
  return !reducedMotion && !automated
}

const reducedQuery = "(prefers-reduced-motion: reduce)"

function subscribeReduced(onChange: () => void): () => void {
  const list = window.matchMedia(reducedQuery)
  list.addEventListener("change", onChange)
  return () => list.removeEventListener("change", onChange)
}

function subscribeVisibility(onChange: () => void): () => void {
  document.addEventListener("visibilitychange", onChange)
  return () => document.removeEventListener("visibilitychange", onChange)
}

const reducedNow = () => window.matchMedia(reducedQuery).matches
const hiddenNow = () => document.visibilityState === "hidden"
const automatedNow = () => navigator.webdriver === true && !new URLSearchParams(window.location.search).has("animate")

export function useSceneMotion() {
  const reducedMotion = useSyncExternalStore(subscribeReduced, reducedNow, () => false)
  const hidden = useSyncExternalStore(subscribeVisibility, hiddenNow, () => false)
  const automated = automatedNow()
  const [choice, setChoice] = useState<MotionInputs["choice"]>(null)
  const animating = shouldAnimate({ reducedMotion, hidden, automated, choice })
  const toggle = () => setChoice(animating ? "pause" : "play")
  return { animating, reducedMotion, toggle }
}
