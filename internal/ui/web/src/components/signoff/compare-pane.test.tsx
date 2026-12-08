import { cleanup, render, screen } from "@testing-library/react"
import { act, renderHook } from "@testing-library/react"
import { afterEach, expect, test } from "vite-plus/test"

import { PinMarkers } from "./compare-pane"
import { usePins, type Pin } from "./pins"

const view = { s: 1, x: 0, y: 0 }
const pin = (n: number, placedAt?: number): Pin => ({ id: `pin-${n}`, n, side: "after", x: 10 * n, y: 10, note: `note ${n}`, placedAt })
const pops = (el: HTMLElement) => el.className.includes("starting:opacity-0")

afterEach(cleanup)

test("a pin placed just now pops in; one the viewer shows again later does not", () => {
  render(<PinMarkers pins={[pin(1, Date.now()), pin(2, Date.now() - 60_000), pin(3)]} view={view} activeId="" draft={null} onPick={() => {}} />)

  expect(pops(screen.getByRole("button", { name: /Comment 1/ }))).toBe(true)
  expect(pops(screen.getByRole("button", { name: /Comment 2/ }))).toBe(false)
  expect(pops(screen.getByRole("button", { name: /Comment 3/ }))).toBe(false)
})

test("the draft marker under the pointer always pops, because a click just made it", () => {
  const { container } = render(<PinMarkers pins={[]} view={view} activeId="" draft={{ x: 5, y: 5 }} onPick={() => {}} />)

  expect(pops(container.querySelector("span") as HTMLElement)).toBe(true)
})

test("adding a pin stamps when it was placed", () => {
  const { result } = renderHook(() => usePins())
  const pair = { screen: "home", width: 375, height: 812 } as Parameters<typeof result.current.add>[0]
  const before = Date.now()
  act(() => result.current.add(pair, { side: "after", x: 1, y: 2, note: "n" }))

  const [added] = result.current.of(pair)
  expect(added?.placedAt).toBeGreaterThanOrEqual(before)
})
