import type { Transition } from "motion/react"
import { turboTokens } from "../../../../../design/tokens/tokens"

/**
 * The motion system: Material 3 Expressive springs (androidx ExpressiveMotionTokens), two families at three speeds.
 * Spatial springs move position, size, orientation and shape and may overshoot. Effects springs change colour,
 * opacity and elevation and never bounce. CSS gets the same springs as `spring-<family>-<speed>` utilities built
 * from tokens.css. Same table as the design system's lib/motion.ts.
 */
export const springs = {
  "spatial-fast": { dampingRatio: 0.6, stiffness: 800 },
  "spatial-default": { dampingRatio: 0.8, stiffness: 380 },
  "spatial-slow": { dampingRatio: 0.8, stiffness: 200 },
  "effects-fast": { dampingRatio: 1, stiffness: 3800 },
  "effects-default": { dampingRatio: 1, stiffness: 1600 },
  "effects-slow": { dampingRatio: 1, stiffness: 800 },
} as const

export type SpringName = keyof typeof springs

/** The spring a reduced-motion setting swaps in: spatial springs travel without overshoot as effects springs. */
const reducedSprings: Record<SpringName, SpringName> = {
  "spatial-fast": "effects-fast",
  "spatial-default": "effects-default",
  "spatial-slow": "effects-slow",
  "effects-fast": "effects-fast",
  "effects-default": "effects-default",
  "effects-slow": "effects-slow",
}

/**
 * A `motion` transition for a spring. Under reduced motion a spatial spring becomes the effects spring of the same
 * speed: the change still happens, without travel overshoot.
 */
export function spring(name: SpringName, reducedMotion = false): Transition {
  const { dampingRatio, stiffness } = springs[reducedMotion ? reducedSprings[name] : name]
  // motion takes a damping coefficient; with mass 1 that is ratio * 2 * sqrt(stiffness).
  return { type: "spring", stiffness, damping: dampingRatio * 2 * Math.sqrt(stiffness), mass: 1 }
}

/**
 * A spring for WAAPI (`el.animate`) and for timers that wait out a CSS transition: the `linear()` easing and settle
 * time in ms behind `--motion-<name>` and `--motion-<name>-duration`. WAAPI cannot read CSS variables, so these are
 * the literal token values. Reduced motion swaps spatial for effects, as `spring()` and the spring-* utilities do.
 */
export function springCss(name: SpringName, reducedMotion = false): { easing: string; duration: number } {
  const { easing, durationMs } = turboTokens.motion[reducedMotion ? reducedSprings[name] : name]
  return { easing, duration: durationMs }
}

export const motionPauseStorageKey = "motion"

/**
 * Applies a saved "Pause animations" choice from MotionPauseToggle before first paint. The factory's CSP allows no
 * inline script, so public/motion-init.js carries this same code (motion.test.ts keeps the two in step).
 */
export const motionPauseScript = `try{if(localStorage.getItem("${motionPauseStorageKey}")==="paused")document.documentElement.dataset.motion="paused"}catch{}`
