import { act, cleanup, fireEvent, render, screen } from "@testing-library/react"
import { afterEach, beforeEach, expect, test, vi } from "vite-plus/test"

import type { TrySite } from "@/api/types"
import { lifetime, tryBlock, TryOnline } from "@/components/project/try-online"

beforeEach(() => {
  vi.useFakeTimers({ toFake: ["setInterval", "clearInterval", "Date"] })
  vi.setSystemTime(new Date("2026-12-02T10:00:00Z"))
})

afterEach(() => {
  cleanup()
  vi.useRealTimers()
})

const base: TrySite = { state: "none", busy: false, canPublish: true, ttlMinutes: 120, intervalHours: 10 }
const minutesFromNow = (m: number) => new Date(Date.now() + m * 60_000).toISOString()

test("the control names how long the site lives and starts a publish", () => {
  const publish = vi.fn()
  render(<TryOnline ready site={base} pending={false} onPublish={publish} />)
  fireEvent.click(screen.getByRole("button", { name: "Try it online for 2 hours" }))
  expect(publish).toHaveBeenCalledOnce()
  expect(screen.queryByRole("link")).toBeNull()
  expect(lifetime(60)).toBe("1 hour")
  expect(lifetime(30)).toBe("30 minutes")
  expect(lifetime(90)).toBe("90 minutes")
})

test("a person who may not publish sees the state but no control", () => {
  render(<TryOnline ready site={{ ...base, canPublish: false, state: "refused", reason: "The factory's free test sites are all in use (3 sites live at once); the next one frees up at 12:00 UTC (in 2 h)." }} pending={false} onPublish={() => undefined} />)
  expect(screen.queryByRole("button")).toBeNull()
  expect(screen.getByText("Refused")).toBeTruthy()
  expect(screen.getByText(/free up at 12:00 UTC|frees up at 12:00 UTC/)).toBeTruthy()
})

test("a live site shows its time left, counting down while the page stays open, and its link", () => {
  render(<TryOnline ready site={{ ...base, state: "live", url: "https://try-sproutdo.vercel.app", expiresAt: minutesFromNow(102), remainingSeconds: 6120 }} pending={false} onPublish={() => undefined} />)
  expect(screen.getByText("Live")).toBeTruthy()
  expect(screen.getByText("1 h 42 min left")).toBeTruthy()
  expect(screen.getByRole("link", { name: /try-sproutdo\.vercel\.app/ }).getAttribute("href")).toBe("https://try-sproutdo.vercel.app")
  act(() => {
    vi.setSystemTime(new Date(Date.now() + 40 * 60_000))
    vi.advanceTimersByTime(30_000)
  })
  expect(screen.getByText("1 h 2 min left")).toBeTruthy()
})

test("when the time runs out the page stops linking the site without asking the server", () => {
  render(<TryOnline ready site={{ ...base, state: "live", url: "https://try-sproutdo.vercel.app", expiresAt: minutesFromNow(1), remainingSeconds: 60 }} pending={false} onPublish={() => undefined} />)
  expect(screen.getByRole("link")).toBeTruthy()
  act(() => {
    vi.setSystemTime(new Date(Date.now() + 2 * 60_000))
    vi.advanceTimersByTime(30_000)
  })
  expect(screen.getByText("Expired")).toBeTruthy()
  expect(screen.queryByRole("link")).toBeNull()
})

test("an expired site is not linked, and a publish in flight disables the control", () => {
  const { rerender } = render(<TryOnline ready site={{ ...base, state: "expired", url: "https://old.example", expiresAt: minutesFromNow(-5) }} pending={false} onPublish={() => undefined} />)
  expect(screen.getByText("Expired")).toBeTruthy()
  expect(screen.queryByRole("link")).toBeNull()
  expect((screen.getByRole("button", { name: /Try it online/ }) as HTMLButtonElement).getAttribute("aria-disabled")).not.toBe("true")
  rerender(<TryOnline ready site={{ ...base, state: "building", busy: true }} pending={false} onPublish={() => undefined} />)
  expect(screen.getByText("Publishing")).toBeTruthy()
  expect(disabled()).toBe(true)
})

test("a failed publish says why and can be tried again", () => {
  render(<TryOnline ready site={{ ...base, state: "failed", reason: "The build failed: vite exploded" }} pending={false} onPublish={() => undefined} />)
  expect(screen.getByText("Failed")).toBeTruthy()
  expect(screen.getByText("The build failed: vite exploded")).toBeTruthy()
  expect((screen.getByRole("button", { name: /Try it online/ }) as HTMLButtonElement).disabled).toBe(false)
})

const disabled = () => screen.getByRole("button", { name: /Try it online/ }).getAttribute("aria-disabled") === "true"

test("while the factory is still building there is no control, but a live site keeps its line", () => {
  render(<TryOnline ready={false} site={{ ...base, state: "live", url: "https://try-sproutdo.vercel.app", expiresAt: minutesFromNow(30), remainingSeconds: 1800 }} pending={false} onPublish={() => undefined} />)
  expect(screen.queryByRole("button")).toBeNull()
  expect(screen.getByText("Live")).toBeTruthy()
  expect(screen.getByRole("link")).toBeTruthy()
})

test("the instant it is clicked the control is disabled, so a double click publishes once", () => {
  const publish = vi.fn(() => new Promise<boolean>(() => undefined))
  render(<TryOnline ready site={base} pending={false} onPublish={publish} />)
  const button = screen.getByRole("button", { name: /Try it online/ })
  fireEvent.click(button)
  fireEvent.click(button)
  expect(publish).toHaveBeenCalledOnce()
  expect(disabled()).toBe(true)
})

test("a refused click gives the control back", async () => {
  const publish = vi.fn(() => Promise.resolve(false))
  render(<TryOnline ready site={base} pending={false} onPublish={publish} />)
  await act(async () => {
    fireEvent.click(screen.getByRole("button", { name: /Try it online/ }))
  })
  expect(disabled()).toBe(false)
})

test("the control stays disabled while the site is live and until the interval is over", () => {
  const live: TrySite = { ...base, state: "live", url: "https://try-sproutdo.vercel.app", expiresAt: minutesFromNow(118), remainingSeconds: 7080, availableAt: minutesFromNow(598) }
  const { rerender } = render(<TryOnline ready site={live} pending={false} onPublish={() => undefined} />)
  expect(disabled()).toBe(true)
  rerender(<TryOnline ready site={{ ...base, state: "expired", availableAt: minutesFromNow(60) }} pending={false} onPublish={() => undefined} />)
  expect(disabled()).toBe(true)
  rerender(<TryOnline ready site={{ ...base, state: "expired", availableAt: minutesFromNow(-1) }} pending={false} onPublish={() => undefined} />)
  expect(disabled()).toBe(false)
})

test("the reason names how long is left", () => {
  const now = Date.now()
  const at = (m: number) => new Date(now + m * 60_000).toISOString()
  expect(tryBlock({ ...base, busy: true }, now, false)).toBe("Publishing…")
  expect(tryBlock(base, now, true)).toBe("Publishing…")
  expect(tryBlock({ ...base, state: "live", expiresAt: at(118) }, now, false)).toBe("Live for 1 h 58 min")
  expect(tryBlock({ ...base, state: "expired", availableAt: at(552) }, now, false)).toBe("Available again in 9 h 12 min")
  expect(tryBlock({ ...base, state: "none" }, now, false)).toBeNull()
})
