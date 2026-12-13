import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test"
import themeInit from "../../public/theme-init.js?raw"
import { readThemePref, resolveScheme } from "@/lib/theme"

function stubSystemScheme(isDark: boolean) {
  vi.stubGlobal("matchMedia", (query: string) => ({
    matches: query === "(prefers-color-scheme: dark)" ? isDark : false,
    addEventListener: () => {},
    removeEventListener: () => {},
  }))
}

function paintPage() {
  document.head.innerHTML = '<meta name="color-scheme" content="dark light">'
  document.documentElement.classList.add("dark")
}

describe("the scheme set before the app loads", () => {
  beforeEach(() => localStorage.clear())
  afterEach(() => vi.unstubAllGlobals())

  const saved: (string | null)[] = [null, "dark", "light", "system", "something-else"]

  for (const isDark of [true, false]) {
    for (const value of saved) {
      it(`matches resolveScheme for ${value ?? "no saved choice"} when the system is ${isDark ? "dark" : "light"}`, () => {
        stubSystemScheme(isDark)
        if (value !== null) localStorage.setItem("t12-theme", value)
        const scheme = resolveScheme(readThemePref())
        paintPage()

        new Function(themeInit)()

        expect(document.documentElement.classList.contains("dark")).toBe(scheme === "dark")
        if (scheme === "light") {
          expect(document.querySelector('meta[name="color-scheme"]')?.getAttribute("content")).toBe("light")
        }
      })
    }
  }
})
