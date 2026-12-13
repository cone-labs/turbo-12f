import type { Transition } from "motion/react"
import { turboTokens } from "../../../../../design/tokens/tokens"

export const springs = {
  "spatial-fast": { dampingRatio: 0.6, stiffness: 800 },
  "spatial-default": { dampingRatio: 0.8, stiffness: 380 },
  "spatial-slow": { dampingRatio: 0.8, stiffness: 200 },
  "effects-fast": { dampingRatio: 1, stiffness: 3800 },
  "effects-default": { dampingRatio: 1, stiffness: 1600 },
  "effects-slow": { dampingRatio: 1, stiffness: 800 },
} as const

export const overlaySpringClasses = { enter: "spring-spatial-default", exit: "data-ending-style:spring-spatial-fast" } as const

export type SpringName = keyof typeof springs

const reducedSprings: Record<SpringName, SpringName> = {
  "spatial-fast": "effects-fast",
  "spatial-default": "effects-default",
  "spatial-slow": "effects-slow",
  "effects-fast": "effects-fast",
  "effects-default": "effects-default",
  "effects-slow": "effects-slow",
}

export function spring(name: SpringName, reducedMotion = false): Transition {
  const { dampingRatio, stiffness } = springs[reducedMotion ? reducedSprings[name] : name]
  // motion takes a damping coefficient; with mass 1 that is ratio * 2 * sqrt(stiffness).
  return { type: "spring", stiffness, damping: dampingRatio * 2 * Math.sqrt(stiffness), mass: 1 }
}

export function springCss(name: SpringName, reducedMotion = false): { easing: string; duration: number } {
  const { easing, durationMs } = turboTokens.motion[reducedMotion ? reducedSprings[name] : name]
  return { easing, duration: durationMs }
}

export const motionPauseStorageKey = "motion"

export const motionPauseScript = `try{if(localStorage.getItem("${motionPauseStorageKey}")==="paused")document.documentElement.dataset.motion="paused"}catch{}`
