import { cleanup, fireEvent, render, screen } from "@testing-library/react"
import { MemoryRouter, Route, Routes } from "react-router"
import { afterEach, beforeEach, expect, test, vi } from "vite-plus/test"

import { api } from "@/api/client"
import type { QuestionEntry } from "@/api/types"
import { invalidateCache } from "@/lib/cache"
import { FactoryTab, LogsTab, QuestionsTab } from "@/pages/evidence"

class MockResizeObserver {
  observe() {}
  unobserve() {}
  disconnect() {}
}

beforeEach(() => {
  vi.stubGlobal("ResizeObserver", MockResizeObserver)
})

afterEach(() => {
  vi.unstubAllGlobals()
  cleanup()
  invalidateCache()
  vi.restoreAllMocks()
})

const head = { id: "r1", project: "shop", access: { editor: true, acceptor: true, run: true, signOff: true, manage: true }, detailed: false, title: "Add checkout", fullTitle: "Add checkout", now: "Building", state: "running", busy: false, building: false, failed: "", failedLines: [] }

function mount(path: string, element: React.ReactElement, payload: unknown) {
  vi.spyOn(api, "get").mockResolvedValue({ ...head, ...(payload as object) } as never)
  render(
    <MemoryRouter initialEntries={[path]}>
      <Routes>
        <Route path="/c/:id/evidence/:tab" element={element} />
      </Routes>
    </MemoryRouter>,
  )
}

const question = (id: string, text: string): QuestionEntry => ({ id, asker: "context-creator", text, options: [], status: "answered", answer: "Yes" })

test("Questions never shows its empty state while the page is still loading", () => {
  vi.spyOn(api, "get").mockReturnValue(new Promise(() => {}) as never)
  render(
    <MemoryRouter initialEntries={["/c/r1/evidence/questions"]}>
      <Routes>
        <Route path="/c/:id/evidence/:tab" element={<QuestionsTab />} />
      </Routes>
    </MemoryRouter>,
  )
  expect(screen.queryByText("No questions yet")).toBeNull()
})

test("a conversation the factory has not asked anything in says what will appear and links back to the conversation", async () => {
  mount("/c/r1/evidence/questions", <QuestionsTab />, { questions: [] })
  expect(await screen.findByRole("heading", { name: "No questions yet" })).toBeTruthy()
  expect(screen.getByText("Questions the factory asks you, and your answers, are kept here.")).toBeTruthy()
  expect(screen.getByRole("link", { name: "Open the conversation" }).getAttribute("href")).toBe("/c/r1")
})

test("the full question list says when a search matches nothing and clears it in one click", async () => {
  mount("/c/r1/evidence/questions?view=detailed", <QuestionsTab />, { questions: [question("a", "Which database?"), question("b", "Which host?")] })
  fireEvent.change(await screen.findByLabelText("Search questions"), { target: { value: "zzz" } })
  expect(screen.getByRole("heading", { name: "No question matches" })).toBeTruthy()
  fireEvent.click(screen.getByRole("button", { name: "Show every question" }))
  expect(screen.getAllByText("Which database?").length).toBeGreaterThan(0)
  expect(screen.queryByRole("heading", { name: "No question matches" })).toBeNull()
})

test("a conversation with nothing logged says so", async () => {
  mount("/c/r1/evidence/logs", <LogsTab />, { events: [], lanes: [] })
  expect(await screen.findByRole("heading", { name: "Nothing logged yet" })).toBeTruthy()
})

test("a factory that has not run says so and points to the plan", async () => {
  vi.spyOn(api, "get").mockImplementation(((path: string) =>
    Promise.resolve(
      path.includes("trace") ? { ...head, lanes: [], events: [] } : { ...head, steps: [], lanes: [], roles: [], models: [], spend: { seconds: 0, usd: 0 } },
    )) as never)
  render(
    <MemoryRouter initialEntries={["/c/r1/evidence/factory"]}>
      <Routes>
        <Route path="/c/:id/evidence/:tab" element={<FactoryTab />} />
      </Routes>
    </MemoryRouter>,
  )
  expect(await screen.findByRole("heading", { name: "Nothing has run yet" })).toBeTruthy()
  expect(screen.getByRole("link", { name: "See the plan" }).getAttribute("href")).toBe("/c/r1/evidence/plan")
})
