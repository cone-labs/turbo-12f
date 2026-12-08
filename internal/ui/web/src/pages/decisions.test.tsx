import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react"
import { MemoryRouter, Route, Routes, useLocation, useNavigate } from "react-router"
import { afterEach, expect, test, vi } from "vite-plus/test"

import { api } from "@/api/client"
import type { DecisionsPage } from "@/api/types"
import { invalidateCache } from "@/lib/cache"
import { DecisionsTab } from "@/pages/decisions"

afterEach(() => {
  cleanup()
  invalidateCache()
  vi.restoreAllMocks()
})

const basePage: DecisionsPage = {
  id: "r1",
  project: "shop",
  access: { editor: true, acceptor: true, run: true, signOff: true, manage: true },
  detailed: false,
  title: "Add checkout",
  fullTitle: "Add checkout",
  now: "Building",
  state: "running",
  busy: false,
  failed: "",
  confirmed: "alice@example.com",
  maxChanges: 20,
  decisions: [
    {
      id: "d-db",
      question: "Which database should store orders?",
      options: ["SQLite", "PostgreSQL"],
      choice: "SQLite",
      reason: "Simple default",
      by: "factory:context-creator",
      decidedForYou: true,
      changeable: true,
    },
    {
      id: "d-auth",
      question: "How do people sign in?",
      options: ["Passwords", "Passkeys"],
      choice: "Passwords",
      reason: "Most people know it",
      by: "factory:context-creator",
      decidedForYou: true,
      changeable: true,
    },
  ],
}

function LocationProbe() {
  const loc = useLocation()
  return <div data-testid="location">{loc.pathname}</div>
}

function renderDecisions(page: DecisionsPage) {
  vi.spyOn(api, "get").mockResolvedValue(page as never)
  render(
    <MemoryRouter initialEntries={["/c/r1/decisions"]}>
      <LocationProbe />
      <Routes>
        <Route path="/c/:id/decisions" element={<DecisionsTab />} />
        <Route path="/c/:id" element={<div data-testid="conversation-view">Conversation</div>} />
      </Routes>
    </MemoryRouter>,
  )
}

async function stage(question: string, to: string) {
  const row = within(await screen.findByRole("list", { name: "Decisions" })).getByText(question).closest("li")!
  fireEvent.click(within(row).getByRole("button", { name: "Change" }))
  fireEvent.change(within(row).getByLabelText("Change this to"), { target: { value: to } })
  fireEvent.click(within(row).getByRole("button", { name: "Add change" }))
}

test("changes collect in a pending list with undo, and one confirm sends them all at once and opens the follow-up", async () => {
  const get = vi.spyOn(api, "get").mockResolvedValue(basePage as never)
  const post = vi.spyOn(api, "postJson").mockResolvedValue({ ok: true, new_request: "r-followup-1" } as never)
  renderDecisions(basePage)

  await stage("Which database should store orders?", "PostgreSQL")
  await stage("How do people sign in?", "Passkeys")
  await stage("Which database should store orders?", "MySQL")
  const pending = screen.getByRole("list", { name: "Pending changes" })
  expect(within(pending).getAllByRole("listitem")).toHaveLength(2)

  fireEvent.click(within(pending).getByRole("button", { name: "Undo change: How do people sign in?" }))
  expect(within(pending).getAllByRole("listitem")).toHaveLength(1)
  expect(post).not.toHaveBeenCalled()

  fireEvent.click(screen.getByRole("button", { name: "Review 1 change" }))
  const dialog = await screen.findByRole("alertdialog")
  expect(within(dialog).getByText(/One new run starts after you confirm it there/)).toBeTruthy()
  expect(within(within(dialog).getByRole("list", { name: "Changes to send" })).getByText("MySQL")).toBeTruthy()
  await act(async () => {
    fireEvent.click(within(dialog).getByRole("button", { name: "Send 1 change" }))
  })

  expect(post).toHaveBeenCalledTimes(1)
  expect(post.mock.calls[0]?.[0]).toBe("/api/c/r1/changes")
  expect(post.mock.calls[0]?.[1]).toEqual({ changes: [{ decision: "d-db", to: "MySQL" }] })
  await waitFor(() => {
    expect(screen.getByTestId("location").textContent).toBe("/c/r-followup-1")
  })
  expect(get.mock.calls.filter(([path]) => String(path).includes("/decisions"))).toHaveLength(1)
})

function DetailedLink() {
  const navigate = useNavigate()
  return (
    <button type="button" onClick={() => void navigate("/c/r1/decisions?view=detailed")}>
      Open the full list
    </button>
  )
}

test("staged changes stay when the short list switches to the full list", async () => {
  vi.spyOn(api, "get").mockResolvedValue(basePage as never)
  render(
    <MemoryRouter initialEntries={["/c/r1/decisions"]}>
      <DetailedLink />
      <Routes>
        <Route path="/c/:id/decisions" element={<DecisionsTab />} />
      </Routes>
    </MemoryRouter>,
  )
  await stage("Which database should store orders?", "PostgreSQL")
  expect(within(screen.getByRole("list", { name: "Pending changes" })).getAllByRole("listitem")).toHaveLength(1)
  await act(async () => {
    fireEvent.click(screen.getByRole("button", { name: "Open the full list" }))
  })
  const pending = await screen.findByRole("list", { name: "Pending changes" })
  expect(within(pending).getByText("PostgreSQL")).toBeTruthy()
})

test("while the conversation is busy changes can be staged but Review stays focusable and does not send", async () => {
  const post = vi.spyOn(api, "postJson")
  renderDecisions({ ...basePage, busy: true })

  await stage("Which database should store orders?", "PostgreSQL")
  const review = screen.getByRole("button", { name: "Review 1 change" })
  expect(review.getAttribute("aria-disabled")).toBe("true")
  expect(review.hasAttribute("disabled")).toBe(false)
  fireEvent.click(review)
  expect(screen.queryByRole("alertdialog")).toBeNull()
  expect(post).not.toHaveBeenCalled()
})

test("on an unconfirmed draft the changes go into the same conversation and the pending list empties", async () => {
  const post = vi.spyOn(api, "postJson").mockResolvedValue({ ok: true } as never)
  renderDecisions({ ...basePage, confirmed: "" })

  await stage("Which database should store orders?", "PostgreSQL")
  fireEvent.click(screen.getByRole("button", { name: "Review 1 change" }))
  const dialog = await screen.findByRole("alertdialog")
  expect(within(dialog).getByText("The factory reworks the plan with every change in one turn.")).toBeTruthy()
  await act(async () => {
    fireEvent.click(within(dialog).getByRole("button", { name: "Send 1 change" }))
  })

  expect(post).toHaveBeenCalledTimes(1)
  expect(post.mock.calls[0]?.[1]).toEqual({ changes: [{ decision: "d-db", to: "PostgreSQL" }] })
  expect(screen.getByTestId("location").textContent).toBe("/c/r1/decisions")
  await waitFor(() => expect(screen.queryByRole("list", { name: "Pending changes" })).toBeNull())
})

test("a conversation with no decisions says so under its heading and points to the plan", async () => {
  renderDecisions({ ...basePage, decisions: [] })

  expect(await screen.findByRole("heading", { name: "No decisions yet" })).toBeTruthy()
  expect(screen.getByRole("link", { name: "See the plan" }).getAttribute("href")).toBe("/c/r1/evidence/plan")
  expect(screen.queryByRole("list", { name: "Decisions" })).toBeNull()
})
