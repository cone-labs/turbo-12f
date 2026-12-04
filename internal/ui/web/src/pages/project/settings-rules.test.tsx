import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react"
import { MemoryRouter, Route, Routes } from "react-router"
import { afterEach, expect, test, vi } from "vite-plus/test"

import { ApiError, api } from "@/api/client"
import type { ProjectRulesPage, ScopedRule } from "@/api/types"
import { useApp } from "@/lib/store"
import { ProjectSettingsPage } from "@/pages/project/settings"

const shopPage = {
  project: "shop",
  level: "operator",
  archived: false,
  started: 1700000000,
  memberCount: 2,
  canStart: true,
  canManageAccess: true,
  repository: { slug: "acme/shop", stagingBranch: "staging", defaultBranch: "main", stack: "Hono on Cloudflare Workers", healthy: true },
}

const teamRule: ScopedRule = {
  id: "rule-team-1",
  scope: "team",
  scopeId: "bakery",
  title: "No raw SQL",
  description: "Always parameterize queries.",
  severity: "blocking",
  enabled: true,
  createdBy: "op@example.com",
  updatedBy: "op@example.com",
  createdAt: "2026-12-03T09:00:00Z",
  updatedAt: "2026-12-03T09:00:00Z",
}

const projectRule: ScopedRule = {
  id: "rule-proj-1",
  scope: "project",
  scopeId: "shop",
  title: "Checkout latency",
  description: "Keep p95 under 200ms.",
  severity: "advisory",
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

function renderProjectRules(project = "shop") {
  useApp.setState({
    session: { signedIn: true, mail: false, email: "op@example.com", operator: true, hasPassword: false, csrf: "tok" },
  })
  return render(
    <MemoryRouter initialEntries={[`/p/${project}/settings/rules`]}>
      <Routes>
        <Route path="/p/:project/settings/:section" element={<ProjectSettingsPage />} />
      </Routes>
    </MemoryRouter>,
  )
}

test("Project Rules page lets an admin manage project rules and shows read-only inherited team rules", async () => {
  let serverRules: ScopedRule[] = [projectRule]
  vi.spyOn(api, "get").mockImplementation((async (path: string) => {
    if (path === "/api/p/shop") return shopPage
    if (path === "/api/p/shop/rules") {
      return {
        project: "shop",
        teamSlug: "bakery",
        teamName: "Bakery",
        canManage: true,
        inheritedRules: [teamRule],
        rules: [...serverRules],
      } satisfies ProjectRulesPage
    }
    throw new Error(`unexpected GET ${path}`)
  }) as typeof api.get)

  const created: ScopedRule = {
    ...projectRule,
    id: "rule-proj-2",
    title: "Log checkout errors",
    description: "Include order ID on failure.",
  }
  const postSpy = vi.spyOn(api, "postJson").mockImplementation(async () => {
    serverRules = [...serverRules, created]
    return created
  })
  const patchSpy = vi.spyOn(api, "patch").mockImplementation(async (_p, body) => {
    const next = { ...serverRules.find((r) => r.id === "rule-proj-2")!, ...(body as Partial<ScopedRule>) }
    serverRules = serverRules.map((r) => (r.id === next.id ? next : r))
    return next
  })
  const delSpy = vi.spyOn(api, "del")
    .mockRejectedValueOnce(new ApiError(409, "Could not delete this rule."))
    .mockImplementation(async () => {
      serverRules = serverRules.filter((r) => r.id !== "rule-proj-2")
      return { ok: true }
    })

  renderProjectRules("shop")
  expect(await screen.findByText("Checkout latency")).toBeTruthy()

  // Inherited team rules section is read-only with link to /t/bakery/rules.
  const inherited = screen.getByText("Inherited from team").closest("section")!
  expect(inherited).toBeTruthy()
  expect(within(inherited).getByText("No raw SQL")).toBeTruthy()
  expect(within(inherited).getByRole("link", { name: /Manage in Bakery/i }).getAttribute("href")).toBe("/t/bakery/rules")
  expect(within(inherited).queryByRole("button", { name: /^Edit/ })).toBeNull()
  expect(within(inherited).queryByRole("button", { name: /^Delete/ })).toBeNull()
  expect(within(inherited).queryByRole("switch")).toBeNull()

  // Create, toggle, edit, delete project rule.
  fireEvent.click(screen.getByRole("button", { name: /Add rule/i }))
  fireEvent.change(screen.getByRole("textbox", { name: "Title" }), { target: { value: "Log checkout errors" } })
  fireEvent.change(screen.getByRole("textbox", { name: "Description" }), { target: { value: "Include order ID on failure." } })
  fireEvent.click(screen.getByRole("button", { name: "Create rule" }))
  expect(await screen.findByText("Log checkout errors")).toBeTruthy()
  expect(postSpy).toHaveBeenCalledWith("/api/p/shop/rules", {
    title: "Log checkout errors",
    description: "Include order ID on failure.",
    severity: "advisory",
  })

  fireEvent.click(screen.getByRole("switch", { name: "Toggle Log checkout errors" }))
  await waitFor(() => expect(patchSpy).toHaveBeenCalledWith("/api/p/shop/rules/rule-proj-2", { enabled: false }))

  const projSection = screen.getByRole("region", { name: "Project rules" })
  const remove = within(projSection).getByRole("button", { name: "Delete Log checkout errors" })
  fireEvent.click(remove)
  const dialog = await screen.findByRole("alertdialog", { name: "Delete Log checkout errors?" })
  const cancel = within(dialog).getByRole("button", { name: "Cancel" })
  await waitFor(() => expect(document.activeElement).toBe(cancel))
  fireEvent.click(cancel)
  await waitFor(() => expect(document.activeElement).toBe(remove))
  expect(delSpy).not.toHaveBeenCalled()

  fireEvent.click(remove)
  const reopened = await screen.findByRole("alertdialog", { name: "Delete Log checkout errors?" })
  const confirm = within(reopened).getByRole("button", { name: "Delete rule" })
  fireEvent.click(confirm)
  expect((await within(reopened).findByRole("alert")).textContent).toBe("Could not delete this rule.")
  fireEvent.click(confirm)
  await waitFor(() => expect(delSpy).toHaveBeenCalledWith("/api/p/shop/rules/rule-proj-2"))
  await waitFor(() => expect(screen.queryByText("Log checkout errors")).toBeNull())
})

test("Project Rules page blocks client-role viewers and shows team-only boundary", async () => {
  vi.spyOn(api, "get").mockImplementation((async (path: string) => {
    if (path === "/api/p/shop-client") return { ...shopPage, project: "shop-client", level: "client" }
    if (path === "/api/p/shop-client/rules") throw new ApiError(403, "team members only")
    throw new Error(`unexpected GET ${path}`)
  }) as typeof api.get)

  renderProjectRules("shop-client")
  expect(await screen.findByText(/team members only/i)).toBeTruthy()
  expect(screen.queryByText("No raw SQL")).toBeNull()
  expect(screen.queryByText("Checkout latency")).toBeNull()
})

test("Project Rules page hides Inherited from team when unassigned and shows empty state", async () => {
  vi.spyOn(api, "get").mockImplementation((async (path: string) => {
    if (path === "/api/p/shop-unassigned") return { ...shopPage, project: "shop-unassigned" }
    if (path === "/api/p/shop-unassigned/rules") {
      return {
        project: "shop-unassigned",
        canManage: true,
        inheritedRules: [],
        rules: [],
      } satisfies ProjectRulesPage
    }
    throw new Error(`unexpected GET ${path}`)
  }) as typeof api.get)

  renderProjectRules("shop-unassigned")
  expect(await screen.findByText("No project rules yet")).toBeTruthy()
  expect(screen.queryByText("Inherited from team")).toBeNull()
})
