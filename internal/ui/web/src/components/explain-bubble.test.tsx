import { act, cleanup, fireEvent, render, screen } from "@testing-library/react"
import { MemoryRouter } from "react-router"
import { afterEach, beforeEach, expect, test, vi } from "vite-plus/test"

import { api } from "@/api/client"
import { FailedBanner } from "@/components/banners"
import { setExplainSlot, setObserverDrawerOpen, setObserverDrawerSlot, setObserverRoom, setObserverSlot } from "@/components/conversation/observer-slot"
import { ExplainBubble } from "@/components/explain-bubble"
import { ObserverBubble } from "@/components/observer-bubble"
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/cone-labs/dropdown-menu"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/cone-labs/popover"
import { openExplainDrawer, resetExplainDrawer } from "@/lib/explain-chat-store"
import { operatorUser, setupShellTestEnv, teardownShellTestEnv } from "@/lib/test-utils"

beforeEach(() => {
  setupShellTestEnv("2026-12-03T10:00:00Z")
  vi.useRealTimers()
  resetExplainDrawer()
  setObserverDrawerOpen(false)
  setObserverRoom(false)
  setObserverSlot(null)
  setExplainSlot(null)
  setObserverDrawerSlot(null)
})

afterEach(() => {
  cleanup()
  resetExplainDrawer()
  setObserverDrawerOpen(false)
  setObserverRoom(false)
  setObserverSlot(null)
  setExplainSlot(null)
  setObserverDrawerSlot(null)
  teardownShellTestEnv()
})

function mockObserverApis() {
  vi.spyOn(api, "get").mockImplementation(((path: string) => {
    if (path === "/api/observer") {
      return Promise.resolve({
        on: false,
        by: "",
        since: "",
        status: "off",
        current: null,
        projects: [],
        conversations: [],
        availableProjects: [],
        availableConversations: [],
        profileReady: true,
        log: [],
      })
    }
    if (path === "/api/observer/taste") {
      return Promise.resolve({ traits: [], portrait: [], known: 0, games: [], plays: {}, voice: [], favourites: [] })
    }
    if (path === "/api/approvals") {
      return Promise.resolve({ pending: [], recent: [] })
    }
    return Promise.resolve({})
  }) as typeof api.get)
}

test("escalating Ask why from FailedBanner opens the side chatbot, closes Observer, popover, and dropdown menu, and displays cheap model reply", async () => {
  mockObserverApis()
  const post = vi.spyOn(api, "post").mockResolvedValue({
    answer: "Tests failed in CheckoutSpec because of a 1-cent rounding diff.",
    harness: "agy",
    model: "gemini-4-hydrogen",
    durationMs: 410,
  })

  render(
    <MemoryRouter initialEntries={["/c/r1"]}>
      <div>
        <Popover>
          <PopoverTrigger render={<button type="button">Open popover</button>} />
          <PopoverContent>
            <div>Popover body</div>
          </PopoverContent>
        </Popover>
        <DropdownMenu>
          <DropdownMenuTrigger render={<button type="button">Open menu</button>} />
          <DropdownMenuContent>
            <DropdownMenuItem>Menu action</DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
        <FailedBanner conversationId="r1" failed="Worker exited with status 1: CheckoutSpec failed" />
        <div ref={setObserverSlot} />
        <div ref={setObserverDrawerSlot} />
        <ExplainBubble />
        <ObserverBubble operator={operatorUser.operator} />
      </div>
    </MemoryRouter>,
  )

  act(() => {
    setObserverRoom(true)
    setObserverDrawerOpen(true)
  })
  expect(await screen.findByRole("button", { name: "Close the Observer" })).toBeTruthy()

  fireEvent.click(screen.getByRole("button", { name: "Open popover" }))
  expect(await screen.findByText("Popover body")).toBeTruthy()

  fireEvent.click(screen.getByRole("button", { name: "Ask why" }))
  expect(await screen.findByRole("button", { name: "Close Ask why" })).toBeTruthy()
  expect(screen.queryByRole("button", { name: "Close the Observer" })).toBeNull()
  expect(screen.queryByText("Popover body")).toBeNull()

  fireEvent.click(screen.getByRole("button", { name: "Why did this fail?" }))
  expect(await screen.findByText("Tests failed in CheckoutSpec because of a 1-cent rounding diff.")).toBeTruthy()
  expect(screen.getByText("Gemini 4 Hydrogen")).toBeTruthy()
  expect(post).toHaveBeenCalledWith("/api/c/r1/explain", {
    lane: "",
    question: "Why did this fail?",
    history: "[]",
  })

  fireEvent.click(screen.getByRole("button", { name: "Close Ask why" }))
  fireEvent.click(screen.getByRole("button", { name: "Open menu" }))
  expect(await screen.findByText("Menu action")).toBeTruthy()
  fireEvent.click(screen.getByRole("button", { name: "Ask why" }))
  expect(await screen.findByRole("button", { name: "Close Ask why" })).toBeTruthy()
  expect(screen.queryByText("Menu action")).toBeNull()
})

test("floating Ask why button beside Observer works on project pages via /api/explain and closes Observer sheet", async () => {
  mockObserverApis()
  const post = vi.spyOn(api, "post").mockResolvedValue({
    answer: "Open the conversation logs tab to inspect the last step.",
    harness: "omp",
    model: "claude-sonnet-4-5",
    durationMs: 320,
  })

  render(
    <MemoryRouter initialEntries={["/p/bakery-blog"]}>
      <ExplainBubble />
      <ObserverBubble operator={operatorUser.operator} />
    </MemoryRouter>,
  )

  fireEvent.click(screen.getByRole("button", { name: /Observer:/ }))
  expect(await screen.findByText("Observer")).toBeTruthy()
  act(() => {
    openExplainDrawer({ project: "bakery-blog" })
  })
  expect(await screen.findByText("Ask about a failed run.")).toBeTruthy()
  expect(screen.queryByText("Observer")).toBeNull()

  fireEvent.click(screen.getByRole("button", { name: "How do I debug a failed run?" }))
  expect(await screen.findByText("Open the conversation logs tab to inspect the last step.")).toBeTruthy()
  expect(screen.getByText("Claude Sonnet 4 5")).toBeTruthy()
  expect(post).toHaveBeenCalledWith("/api/explain", {
    question: "How do I debug a failed run?",
    history: "[]",
    project: "bakery-blog",
    page: "/p/bakery-blog",
  })

  fireEvent.click(screen.getByRole("button", { name: "Close" }))
  const floatingTrigger = await screen.findByRole("button", { name: "Ask why" })
  fireEvent.click(floatingTrigger)
  expect(await screen.findByText("Ask about a failed run.")).toBeTruthy()
})

test("Ask why on a cloud worker shows the answer once the poll returns it, not the first reply that only holds a key", async () => {
  mockObserverApis()
  vi.useFakeTimers()
  const post = vi.spyOn(api, "post").mockResolvedValue({ pending: "explain-1-ab", harness: "agy", model: "gemini-4-hydrogen" })
  const get = vi.spyOn(api, "get").mockImplementation(((path: string) => {
    if (path === "/api/explain/explain-1-ab") {
      const asks = get.mock.calls.filter(([p]) => p === path).length
      return Promise.resolve(asks < 2 ? { pending: "explain-1-ab" } : { answer: "The review blocked the part twice.", harness: "agy", model: "gemini-4-hydrogen" })
    }
    return Promise.resolve({})
  }) as typeof api.get)

  render(
    <MemoryRouter initialEntries={["/c/r1"]}>
      <ExplainBubble />
    </MemoryRouter>,
  )
  act(() => {
    openExplainDrawer({ conversationId: "r1", lane: "t6" })
  })
  fireEvent.click(screen.getByRole("button", { name: "Why did it stop?" }))
  await act(async () => {
    await vi.advanceTimersByTimeAsync(0)
  })
  expect(post).toHaveBeenCalledTimes(1)
  expect(screen.queryByText("The review blocked the part twice.")).toBeNull()
  await act(async () => {
    await vi.advanceTimersByTimeAsync(2000)
  })
  expect(screen.queryByText("The review blocked the part twice.")).toBeNull()
  await act(async () => {
    await vi.advanceTimersByTimeAsync(2000)
  })
  expect(screen.getByText("The review blocked the part twice.")).toBeTruthy()
  expect(get.mock.calls.filter(([p]) => p === "/api/explain/explain-1-ab")).toHaveLength(2)
})

test("Ask why supports attaching an image, sends multipart FormData, and previews sent thumbnails", async () => {
  mockObserverApis()
  const post = vi.spyOn(api, "post").mockResolvedValue({
    answer: "The screenshot shows a 502 error from the staging proxy.",
    harness: "agy",
    model: "gemini-4-hydrogen",
    durationMs: 280,
  })

  render(
    <MemoryRouter initialEntries={["/c/r1"]}>
      <ExplainBubble />
    </MemoryRouter>,
  )

  act(() => {
    openExplainDrawer({ conversationId: "r1", lane: "", title: "Failed action" })
  })

  const fileInput = await screen.findByLabelText("Choose image files")
  const pngFile = new File([new Uint8Array([137, 80, 78, 71, 13, 10, 26, 10])], "error-shot.png", { type: "image/png" })
  fireEvent.change(fileInput, { target: { files: [pngFile] } })

  expect(await screen.findByText("error-shot.png")).toBeTruthy()
  fireEvent.change(screen.getByPlaceholderText("Ask why this stopped…"), {
    target: { value: "What does this error mean?" },
  })
  fireEvent.click(screen.getByRole("button", { name: "Send question" }))

  expect(await screen.findByText("The screenshot shows a 502 error from the staging proxy.")).toBeTruthy()
  expect(post).toHaveBeenCalledTimes(1)
  const firstCall = post.mock.calls[0]
  expect(firstCall).toBeDefined()
  const [endpoint, body] = firstCall!
  expect(endpoint).toBe("/api/c/r1/explain")
  expect(body).toBeInstanceOf(FormData)
  const fd = body as FormData
  expect(fd.get("question")).toBe("What does this error mean?")
  expect(fd.getAll("images")).toHaveLength(1)
  expect(screen.queryByRole("list", { name: "Attached images" })).toBeNull()
  expect(screen.getByRole("button", { name: "View error-shot.png full size" })).toBeTruthy()
})

test("Ask why model selector sends selected cheap harness and model", async () => {
  const post = vi.spyOn(api, "post").mockResolvedValue({
    answer: "Answered with Gemini 3.8 Flash.",
    harness: "agy",
    model: "gemini-3.8-flash",
    durationMs: 120,
  })

  render(
    <MemoryRouter initialEntries={["/c/r1"]}>
      <ExplainBubble />
    </MemoryRouter>,
  )

  act(() => {
    openExplainDrawer({ conversationId: "r1", lane: "", title: "Failed action" })
  })

  const trigger = await screen.findByRole("combobox", { name: "Model" })
  await act(async () => {
    fireEvent.mouseDown(trigger)
    fireEvent.click(trigger)
  })
  const flashOption = await screen.findByRole("option", { name: /Gemini 3\.8 Flash/ })
  await act(async () => {
    fireEvent.pointerDown(flashOption, { pointerType: "mouse" })
    fireEvent.click(flashOption)
  })
  await act(async () => {
    fireEvent.click(screen.getByRole("button", { name: "Why did this fail?" }))
  })

  expect(await screen.findByText("Answered with Gemini 3.8 Flash.")).toBeTruthy()
  expect(post).toHaveBeenCalledWith("/api/c/r1/explain", {
    lane: "",
    question: "Why did this fail?",
    history: "[]",
    harness: "agy",
    model: "gemini-3.8-flash",
  })
})

test("Observer stays ahead of Ask why in the docked rail regardless of component mount order", async () => {
  mockObserverApis()
  const { container } = render(
    <MemoryRouter initialEntries={["/c/r1"]}>
      <div>
        <div data-testid="rail">
          <div ref={setObserverSlot} className="contents" />
          <div ref={setExplainSlot} className="contents" />
        </div>
        <ExplainBubble />
        <ObserverBubble operator={operatorUser.operator} />
      </div>
    </MemoryRouter>,
  )

  const rail = container.querySelector('[data-testid="rail"]')!
  const buttons = Array.from(rail.querySelectorAll("button"))
  expect(buttons.length).toBe(2)
  expect(buttons[0]?.textContent).toContain("Observer")
  expect(buttons[1]?.textContent).toContain("Ask why")
})
