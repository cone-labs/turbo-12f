import { cleanup, render } from "@testing-library/react"
import { afterEach, expect, test } from "vite-plus/test"

import { AI_ICONS } from "@/components/brand-icons"
import { AI_PROVIDERS } from "@/lib/ai-providers"

afterEach(cleanup)

test("every AI provider shows its own decorative brand mark", () => {
  const marks = AI_PROVIDERS.map((p) => {
    const Icon = AI_ICONS[p.id]
    const { container, unmount } = render(<Icon className="size-5" />)
    const svg = container.querySelector("svg")
    const d = svg?.querySelector("path")?.getAttribute("d")
    expect(svg?.getAttribute("aria-hidden")).toBe("true")
    expect(svg?.getAttribute("fill")).toBe("currentColor")
    expect(svg?.getAttribute("class")).toBe("size-5")
    unmount()
    return d
  })
  expect(marks.every((d) => d && d.length > 100)).toBe(true)
  expect(new Set(marks).size).toBe(AI_PROVIDERS.length)
})
