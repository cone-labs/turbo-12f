import { Browsers, ClipboardText } from "@phosphor-icons/react"
import { act, cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react"
import { afterEach, expect, test } from "vite-plus/test"

import { ConversationRail, type RailPanel } from "@/components/conversation/rail"
import { setObserverDrawerOpen, setObserverDrawerSlot, setObserverRoom, setRailDrawerOpen, setRailSlot } from "@/components/conversation/observer-slot"

afterEach(() => {
  cleanup()
  setRailDrawerOpen(null)
  setObserverDrawerOpen(false)
  setObserverRoom(false)
  window.localStorage.clear()
})

const mock = (contentToken: string | null): RailPanel => ({
  id: "mock",
  title: "Mock UI",
  sub: "Needs your OK",
  icon: Browsers,
  description: "The mock.",
  contentToken,
  children: <p>mock body</p>,
})

const plan = (contentToken: string | null): RailPanel => ({
  id: "plan",
  title: "Plan",
  sub: "Needs your OK",
  icon: ClipboardText,
  description: "The plan.",
  contentToken,
  children: <p>plan body</p>,
})

function View({ panels, live = true }: { panels: RailPanel[]; live?: boolean }) {
  return (
    <>
      <div ref={setRailSlot} />
      <div ref={setObserverDrawerSlot} />
      <input aria-label="Composer" />
      <ConversationRail conversation="r1" live={live} panels={panels} />
    </>
  )
}

async function mount(panels: RailPanel[], live = true) {
  setObserverRoom(true)
  const view = render(<View panels={panels} live={live} />)
  await act(async () => {})
  return async (next: RailPanel[], nowLive = true) => {
    view.rerender(<View panels={next} live={nowLive} />)
    await act(async () => {})
  }
}

const button = (name: RegExp | string) => screen.getByRole("button", { name })

test("content that was there when the page opened stays shut and is marked new until it is opened", async () => {
  await mount([mock("m1")])
  expect(screen.queryByText("mock body")).toBeNull()
  expect(button("Mock UI, Needs your OK, new")).toBeTruthy()
  expect(document.querySelector('[data-slot="rail-dot"]')).not.toBeNull()

  fireEvent.click(button(/^Mock UI/))
  expect(screen.getByText("mock body")).toBeTruthy()
  expect(JSON.parse(window.localStorage.getItem("t12.rail-seen.r1") ?? "{}")).toEqual({ mock: "m1" })

  fireEvent.keyDown(document.body, { key: "Escape" })
  await waitFor(() => expect(button("Mock UI, Needs your OK")).toBeTruthy())
  expect(screen.queryByText("mock body")).toBeNull()
  expect(document.querySelector('[data-slot="rail-dot"]')).toBeNull()
})

test("new content opens its panel by itself, once, and leaves the composer's focus alone", async () => {
  const update = await mount([])
  const composer = screen.getByLabelText("Composer")
  composer.focus()

  await update([mock("m1")])
  expect(screen.getByText("mock body")).toBeTruthy()
  expect(document.activeElement).toBe(composer)

  fireEvent.keyDown(composer, { key: "Escape" })
  await waitFor(() => expect(button("Mock UI, Needs your OK")).toBeTruthy())

  await update([mock("m1")])
  expect(screen.queryByText("mock body")).toBeNull()

  await update([mock("m2")])
  expect(screen.getByText("mock body")).toBeTruthy()
})

test("a saved copy of the data being replaced by the server's is not new content", async () => {
  const update = await mount([mock("m1")], false)
  await update([mock("m2")], true)
  expect(screen.queryByText("mock body")).toBeNull()
  expect(button("Mock UI, Needs your OK, new")).toBeTruthy()

  await update([mock("m3")], true)
  expect(screen.getByText("mock body")).toBeTruthy()
})

test("a panel whose own data is still the saved copy is not opened by the fresh data", async () => {
  const update = await mount([{ ...mock("m1"), dataIsCurrent: false }])
  await update([mock("m2")])
  expect(screen.queryByText("mock body")).toBeNull()
  expect(button("Mock UI, Needs your OK, new")).toBeTruthy()
})

test("it never opens over the Observer or another drawer, and the button says what arrived", async () => {
  const update = await mount([])
  act(() => setObserverDrawerOpen(true))

  await update([mock("m1")])
  expect(screen.queryByText("mock body")).toBeNull()

  act(() => setObserverDrawerOpen(false))
  await act(async () => {})
  expect(button("Mock UI, Needs your OK, new")).toBeTruthy()
})

test("one panel is open at a time: a later step takes over only when the open one has nothing left to do", async () => {
  const update = await mount([mock("m1")])
  fireEvent.click(button(/^Mock UI/))

  await update([mock("m1"), plan("p1")])
  expect(screen.getByText("mock body")).toBeTruthy()
  expect(screen.queryByText("plan body")).toBeNull()

  await update([mock(null), plan("p2")])
  expect(screen.getByText("plan body")).toBeTruthy()
  expect(screen.queryByText("mock body")).toBeNull()
})

test("without room beside the transcript a new panel only shows its dot", async () => {
  const update = await mount([])
  act(() => setObserverRoom(false))

  await update([mock("m1")])
  expect(screen.queryByText("mock body")).toBeNull()
  expect(button("Mock UI, Needs your OK, new")).toBeTruthy()
})
