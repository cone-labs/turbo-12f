import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react"
import { MemoryRouter, Route, Routes } from "react-router"
import { afterEach, expect, test, vi } from "vite-plus/test"

import { ApiError, api } from "@/api/client"
import type { ScopedRule, TeamPage, TeamRulesPage } from "@/api/types"
import { useApp } from "@/lib/store"
import { TeamDetailPageView } from "@/pages/team"

const bakeryTeam: TeamPage = {
  slug: "bakery",
  name: "Bakery",
  description: "Bakery team",
  created: 1700000000,
  createdBy: "op@example.com",
  role: "admin",
  caps: { run: true, answer: true, notes: true, signOff: true, manage: true },
  canManage: true,
  mail: false,
  members: [],
  invites: [],
  projects: [],
  availableProjects: [],
  requests: [],
  spend: { tokens: 0, usd: 0, seconds: 0 },
  totalRequests: 0,
  released: 0,
  criteriaMet: 0,
  criteriaTotal: 0,
  teamRoles: [],
  contributors: [],
}

const seedRule: ScopedRule = {
  id: "rule-1",
  scope: "team",
  scopeId: "bakery",
  title: "No raw SQL",
  description: "Use parameterized queries.",
  severity: "blocking",
  enabled: true,
  createdBy: "op@example.com",
  updatedBy: "op@example.com",
  createdAt: "2026-12-03T10:00:00Z",
  updatedAt: "2026-12-03T10:00:00Z",
}

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

function renderTeamRules() {
  useApp.setState({
    session: { signedIn: true, mail: false, email: "op@example.com", operator: true, hasPassword: false, csrf: "tok" },
  })
  return render(
    <MemoryRouter initialEntries={["/t/bakery/rules"]}>
      <Routes>
        <Route path="/t/:team/rules" element={<TeamDetailPageView />} />
      </Routes>
    </MemoryRouter>,
  )
}

function mockTeamRules(rules: ScopedRule[]) {
  const result: TeamRulesPage = { team: "bakery", canManage: true, rules }
  vi.spyOn(api, "get").mockImplementation((async (path: string) => {
    if (path === "/api/t/bakery") return bakeryTeam
    if (path === "/api/t/bakery/rules") return result
    throw new Error(`unexpected GET ${path}`)
  }) as typeof api.get)
}

test("Team Rules page lets an admin create, edit, toggle, and delete a team rule", async () => {
  let serverRules: ScopedRule[] = [seedRule]
  vi.spyOn(api, "get").mockImplementation((async (path: string) => {
    if (path === "/api/t/bakery") return bakeryTeam
    if (path === "/api/t/bakery/rules") return { team: "bakery", canManage: true, rules: [...serverRules] }
    throw new Error(`unexpected GET ${path}`)
  }) as typeof api.get)

  const createdRule: ScopedRule = {
    ...seedRule,
    id: "rule-2",
    title: "Small PRs",
    description: "Keep PRs focused.",
    severity: "advisory",
  }
  const postSpy = vi.spyOn(api, "postJson").mockImplementation(async () => {
    serverRules = [...serverRules, createdRule]
    return createdRule
  })
  const patchSpy = vi.spyOn(api, "patch").mockImplementation(async (_path, body) => {
    const next = { ...serverRules.find((r) => r.id === "rule-2")!, ...(body as Partial<ScopedRule>) }
    serverRules = serverRules.map((r) => (r.id === next.id ? next : r))
    return next
  })
  const delSpy = vi.spyOn(api, "del").mockImplementation(async () => {
    serverRules = serverRules.filter((r) => r.id !== "rule-2")
    return { ok: true }
  })

  renderTeamRules()
  expect(await screen.findByText("No raw SQL")).toBeTruthy()

  // Create
  fireEvent.click(screen.getByRole("button", { name: /Add rule/i }))
  fireEvent.change(screen.getByRole("textbox", { name: "Title" }), { target: { value: "Small PRs" } })
  fireEvent.change(screen.getByRole("textbox", { name: "Description" }), { target: { value: "Keep PRs focused." } })
  fireEvent.click(screen.getByRole("button", { name: "Create rule" }))
  expect(await screen.findByText("Small PRs")).toBeTruthy()
  expect(postSpy).toHaveBeenCalledWith("/api/t/bakery/rules", {
    title: "Small PRs",
    description: "Keep PRs focused.",
    severity: "advisory",
  })

  // Toggle
  const toggle = screen.getByRole("switch", { name: "Toggle Small PRs" })
  fireEvent.click(toggle)
  await waitFor(() => expect(patchSpy).toHaveBeenCalledWith("/api/t/bakery/rules/rule-2", { enabled: false }))

  // Edit
  const edit = screen.getByRole("button", { name: "Edit Small PRs" })
  fireEvent.click(edit)
  const title = screen.getByRole("textbox", { name: "Title" })
  expect(document.activeElement).toBe(title)
  fireEvent.change(title, { target: { value: "Keep PRs small" } })
  fireEvent.click(screen.getByRole("button", { name: "Save" }))
  expect(await screen.findByText("Keep PRs small")).toBeTruthy()
  expect(patchSpy).toHaveBeenLastCalledWith("/api/t/bakery/rules/rule-2", { title: "Keep PRs small" })
  expect(document.activeElement).toBe(edit)

  // Delete
  fireEvent.click(screen.getByRole("button", { name: "Delete Keep PRs small" }))
  const confirm = await screen.findByRole("alertdialog", { name: "Delete Keep PRs small?" })
  fireEvent.click(within(confirm).getByRole("button", { name: "Delete rule" }))
  await waitFor(() => expect(delSpy).toHaveBeenCalledWith("/api/t/bakery/rules/rule-2"))
  await waitFor(() => expect(screen.queryByText("Keep PRs small")).toBeNull())
})

test("Team Rules page renders read-only for non-admin team members", async () => {
  vi.spyOn(api, "get").mockImplementation((async (path: string) => {
    if (path === "/api/t/bakery") return { ...bakeryTeam, role: "developer", canManage: false }
    if (path === "/api/t/bakery/rules") return { team: "bakery", canManage: false, rules: [seedRule] }
    throw new Error(`unexpected GET ${path}`)
  }) as typeof api.get)

  renderTeamRules()
  expect(await screen.findByText("No raw SQL")).toBeTruthy()
  expect(screen.getByText(/Team admins manage team rules/i)).toBeTruthy()
  expect(screen.queryByRole("button", { name: /Add rule/i })).toBeNull()
  expect(screen.queryByRole("button", { name: /^Edit/ })).toBeNull()
  expect(screen.queryByRole("button", { name: /^Delete/ })).toBeNull()
  expect(screen.queryByRole("switch")).toBeNull()
})

test("Team Rules page surfaces API errors without losing form input", async () => {
  mockTeamRules([])
  vi.spyOn(api, "postJson").mockRejectedValue(new ApiError(400, "title is required"))

  renderTeamRules()
  expect(await screen.findByText("No team rules yet")).toBeTruthy()

  fireEvent.click(screen.getByRole("button", { name: /Add rule/i }))
  const titleInput = screen.getByRole("textbox", { name: "Title" })
  fireEvent.change(titleInput, { target: { value: "Draft rule" } })
  fireEvent.change(screen.getByRole("textbox", { name: "Description" }), { target: { value: "Draft desc" } })
  fireEvent.click(screen.getByRole("button", { name: "Create rule" }))

  expect((await screen.findByRole("alert")).textContent).toContain("title is required")
  expect(titleInput).toHaveProperty("value", "Draft rule")
})

test("empty Team Rules has one Add rule action", async () => {
  mockTeamRules([])
  renderTeamRules()
  await screen.findByText("No team rules yet")
  expect(screen.getAllByRole("button", { name: "Add rule" })).toHaveLength(1)
})

test("Team Rules focuses Title when adding and restores Add rule on cancel", async () => {
  mockTeamRules([seedRule])
  renderTeamRules()
  await screen.findByText(seedRule.title)
  const add = screen.getByRole("button", { name: "Add rule" })
  fireEvent.click(add)
  expect(document.activeElement).toBe(screen.getByRole("textbox", { name: "Title" }))
  fireEvent.click(screen.getByRole("button", { name: "Cancel" }))
  expect(document.activeElement).toBe(add)
})

test("Team Rules shows required errors for blank and whitespace-only fields and submits the corrected values", async () => {
  mockTeamRules([seedRule])
  const post = vi.spyOn(api, "postJson").mockResolvedValue({ ...seedRule, id: "rule-2", title: "New rule" })
  renderTeamRules()
  await screen.findByText(seedRule.title)
  fireEvent.click(screen.getByRole("button", { name: "Add rule" }))
  const title = screen.getByRole("textbox", { name: "Title" })
  const description = screen.getByRole("textbox", { name: "Description" })
  const submit = screen.getByRole("button", { name: "Create rule" })
  expect(screen.queryByText("Enter a title.")).toBeNull()
  expect(submit).toHaveProperty("disabled", false)

  fireEvent.change(description, { target: { value: "   " } })
  fireEvent.click(submit)
  expect(screen.getByRole("textbox", { name: "Title", description: "Enter a title." })).toBe(title)
  expect(screen.getByRole("textbox", { name: "Description", description: "Enter a description." })).toBe(description)
  expect(post).not.toHaveBeenCalled()

  fireEvent.change(title, { target: { value: " New rule " } })
  fireEvent.change(description, { target: { value: " Follow it. " } })
  fireEvent.click(submit)
  expect(await screen.findByText("New rule")).toBeTruthy()
  expect(post).toHaveBeenCalledWith("/api/t/bakery/rules", {
    title: "New rule", description: "Follow it.", severity: "advisory",
  })
})
