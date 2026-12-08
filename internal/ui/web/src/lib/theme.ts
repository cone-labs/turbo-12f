export type ThemePref = "system" | "light" | "dark"
export type ColorScheme = "light" | "dark"

const storageKey = "t12-theme"
const query = "(prefers-color-scheme: dark)"

export function readThemePref(): ThemePref {
  try {
    const v = localStorage.getItem(storageKey)
    return v === "light" || v === "system" ? v : "dark"
  } catch {
    return "dark"
  }
}

export function saveThemePref(pref: ThemePref) {
  try {
    localStorage.setItem(storageKey, pref)
  } catch {
    return
  }
}

export function systemScheme(): ColorScheme {
  return window.matchMedia(query).matches ? "dark" : "light"
}

export function resolveScheme(pref: ThemePref): ColorScheme {
  return pref === "system" ? systemScheme() : pref
}

export function applyScheme(scheme: ColorScheme) {
  document.documentElement.classList.toggle("dark", scheme === "dark")
  document.querySelector<HTMLMetaElement>('meta[name="color-scheme"]')?.setAttribute("content", scheme)
}

/**
 * Applies the scheme a person just picked. The whole page crossfades in a view transition (index.css sets its spring):
 * without it only elements that carry a colour transition ease, so surfaces and controls change at different moments.
 * It applies at once under reduced motion, under Pause animations, when the scheme does not change, and where the
 * browser has no view transitions. The OS switching its scheme stays instant (`applyScheme`).
 */
export function changeScheme(scheme: ColorScheme) {
  const root = document.documentElement
  const unchanged = root.classList.contains("dark") === (scheme === "dark")
  const still = window.matchMedia("(prefers-reduced-motion: reduce)").matches || root.dataset.motion === "paused"
  if (unchanged || still || typeof document.startViewTransition !== "function") {
    applyScheme(scheme)
    return
  }
  // A skipped transition (a hidden tab) still runs the callback; its `ready` promise rejects, which nobody awaits.
  document.startViewTransition(() => applyScheme(scheme)).ready.catch(() => undefined)
}

export function watchSystemScheme(onChange: () => void): () => void {
  const list = window.matchMedia(query)
  list.addEventListener("change", onChange)
  return () => list.removeEventListener("change", onChange)
}
