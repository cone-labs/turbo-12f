import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react"
import { afterEach, beforeEach, expect, test, vi } from "vite-plus/test"

import { BalloonsGame } from "@/components/observer/warm-up/balloons-game"
import type { BalloonsAnswer } from "@/components/observer/warm-up/balloons-game"

function popAt(limit: number) {
  vi.spyOn(crypto, "getRandomValues").mockImplementation(((a: Uint32Array) => {
    a[0] = limit - 1
    return a
  }) as typeof crypto.getRandomValues)
}

const click = (name: string) => fireEvent.click(screen.getByRole("button", { name }))
const bankedCoins = () => screen.getByText("Banked").parentElement?.textContent ?? ""

beforeEach(() => {
  window.localStorage.clear()
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  delete document.documentElement.dataset.motion
})

test("each pump adds a coin to this balloon", () => {
  popAt(16)
  render(<BalloonsGame onDone={() => undefined} />)
  expect(screen.getByText("Pump to start")).toBeTruthy()
  click("Pump")
  click("Pump")
  click("Pump")
  expect(screen.getByText("This balloon").lastElementChild?.textContent).toBe("3")
  expect(screen.queryByText("Pump to start")).toBeNull()
})

test("collecting banks the coins and brings the next balloon", async () => {
  popAt(16)
  render(<BalloonsGame onDone={() => undefined} />)
  click("Pump")
  click("Pump")
  click("Collect")
  expect(screen.getByText("2 / 5")).toBeTruthy()
  expect(screen.getByText("This balloon").lastElementChild?.textContent).toBe("0")
  await waitFor(() => expect(bankedCoins()).toContain("2"))
})

test("a popped balloon says so, cannot be collected, and banks nothing", () => {
  popAt(2)
  render(<BalloonsGame onDone={() => undefined} />)
  click("Pump")
  click("Pump")
  expect(screen.getByText("Popped")).toBeTruthy()
  expect(screen.queryByRole("button", { name: "Collect" })).toBeNull()
  click("Next balloon")
  expect(screen.getByText("2 / 5")).toBeTruthy()
  expect(bankedCoins()).toContain("0")
})

test("five balloons end with a tally and then the answer", async () => {
  popAt(16)
  const onDone = vi.fn<(a: BalloonsAnswer) => void>()
  render(<BalloonsGame onDone={onDone} />)
  for (let i = 0; i < 5; i++) {
    click("Pump")
    click("Collect")
  }
  expect(screen.getByText("All five done")).toBeTruthy()
  await waitFor(() => expect(onDone).toHaveBeenCalledTimes(1))
  expect(onDone).toHaveBeenCalledWith({ pumps: [1, 1, 1, 1, 1], popped: [false, false, false, false, false] })
})

test("with animations paused the answer comes straight away", () => {
  popAt(2)
  document.documentElement.dataset.motion = "paused"
  const onDone = vi.fn<(a: BalloonsAnswer) => void>()
  render(<BalloonsGame onDone={onDone} />)
  for (let i = 0; i < 5; i++) {
    click("Pump")
    click("Pump")
    click("Next balloon")
  }
  expect(onDone).toHaveBeenCalledWith({ pumps: [2, 2, 2, 2, 2], popped: [true, true, true, true, true] })
  expect(screen.queryByText("All five done")).toBeNull()
})

test("the sound button mutes and unmutes, and remembers", () => {
  popAt(16)
  render(<BalloonsGame onDone={() => undefined} />)
  const mute = screen.getByRole("button", { name: "Mute sounds" })
  expect(mute.getAttribute("aria-pressed")).toBe("false")
  fireEvent.click(mute)
  const unmute = screen.getByRole("button", { name: "Unmute sounds" })
  expect(unmute.getAttribute("aria-pressed")).toBe("true")
  cleanup()
  render(<BalloonsGame onDone={() => undefined} />)
  expect(screen.getByRole("button", { name: "Unmute sounds" }).getAttribute("aria-pressed")).toBe("true")
  fireEvent.click(screen.getByRole("button", { name: "Unmute sounds" }))
  expect(screen.getByRole("button", { name: "Mute sounds" }).getAttribute("aria-pressed")).toBe("false")
})
