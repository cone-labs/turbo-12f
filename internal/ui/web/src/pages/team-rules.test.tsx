import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react"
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

test("Team Rules page lets an admin create, edit, toggle, and delete a team rule", async () => {
  const rulesResp: TeamRulesPage = { team: "bakery", canManage: true, rules: [seedRule] }
  vi.spyOn(api, "get").mockImplementation((async (path: string) => {
    if (path === "/api/t/bakery") return bakeryTeam
    if (path === "/api/t/bakery/rules") return rulesResp
    throw new Error(`unexpected GET ${path}`)
  }) as typeof api.get)

  const createdRule: ScopedRule = {
    ...seedRule,
    id: "rule-2",
    title: "Small PRs",
    description: "Keep PRs focused.",
    severity: "advisory",
  }
  const postSpy = vi.spyOn(api, "postJson").mockResolvedValue(createdRule)
  const patchSpy = vi.spyOn(api, "patch").mockImplementation(async (_path, body) => ({
    ...createdRule,
    ...(body as Partial<ScopedRule>),
  }))
  const delSpy = vi.spyOn(api, "del").mockResolvedValue({ ok: true })

  renderTeamRules()
  expect(await screen.findByText("No raw SQL")).toBeTruthy()

  // Create
  fireEvent.click(screen.getByRole("button", { name: /Add rule/i }))
  fireEvent.change(screen.getByLabelText("Title"), { target: { value: "Small PRs" } })
  fireEvent.change(screen.getByLabelText("Description"), { target: { value: "Keep PRs focused." } })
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
  const editButtons = screen.getAllByRole("button", { name: "Edit" })
  fireEvent.click(editButtons[1]!)
  fireEvent.change(screen.getByLabelText("Title"), { target: { value: "Keep PRs small" } })
  fireEvent.click(screen.getByRole("button", { name: "Save" }))
  expect(await screen.findByText("Keep PRs small")).toBeTruthy()

  // Delete
  const deleteButtons = screen.getAllByRole("button", { name: "Delete" })
  fireEvent.click(deleteButtons[1]!)
  fireEvent.click(screen.getByRole("button", { name: "Confirm delete" }))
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
  expect(screen.queryByRole("button", { name: "Edit" })).toBeNull()
  expect(screen.queryByRole("button", { name: "Delete" })).toBeNull()
  expect(screen.queryByRole("switch")).toBeNull()
})

test("Team Rules page surfaces API errors without losing form input", async () => {
  vi.spyOn(api, "get").mockImplementation((async (path: string) => {
    if (path === "/api/t/bakery") return bakeryTeam
    if (path === "/api/t/bakery/rules") return { team: "bakery", canManage: true, rules: [] }
    throw new Error(`unexpected GET ${path}`)
  }) as typeof api.get)
  vi.spyOn(api, "postJson").mockRejectedValue(new ApiError(400, "title is required"))

  renderTeamRules()
  expect(await screen.findByText("No team rules yet")).toBeTruthy()

  fireEvent.click(screen.getAllByRole("button", { name: /Add rule/i })[0]!)
  const titleInput = screen.getByLabelText("Title") as HTMLInputElement
  fireEvent.change(titleInput, { target: { value: "Draft rule" } })
  fireEvent.change(screen.getByLabelText("Description"), { target: { value: "Draft desc" } })
  fireEvent.click(screen.getByRole("button", { name: "Create rule" }))

  expect((await screen.findByRole("alert")).textContent).toContain("title is required")
  expect((screen.getByLabelText("Title") as HTMLInputElement).value).toBe("Draft rule")
})
