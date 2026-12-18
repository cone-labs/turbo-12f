import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react"
import { MemoryRouter, Route, Routes, useLocation } from "react-router"
import { afterEach, beforeEach, expect, test, vi } from "vite-plus/test"

import { api, ApiError } from "@/api/client"
import type { ActivityPage, Home, TeamPage } from "@/api/types"
import { AppShell } from "@/components/app-shell"
import { emptyHome, observerOff, operatorUser, setupShellTestEnv, teardownShellTestEnv, viewerUser } from "@/lib/test-utils"
import { resetAppStore, useApp } from "@/lib/store"
import { AccessRedirect, TeamDetailPageView, TeamsRedirect } from "@/pages/team"

beforeEach(() => {
  setupShellTestEnv("2026-11-28T20:00:00Z")
  vi.useRealTimers()
  resetAppStore({ ...operatorUser, environment: "staging", stateBranch: "staging" })
})

afterEach(() => {
  cleanup()
  teardownShellTestEnv()
})

const sampleTeamPage: TeamPage = {
  slug: "core-platform",
  name: "Core Platform",
  description: "Internal platform repos",
  created: 1700000000,
  createdBy: "op@example.com",
  autoResolveTechnical: true,
  role: "admin",
  caps: { run: true, answer: true, notes: true, signOff: true, manage: true },
  canManage: true,
  mail: false,
  members: [
    { email: "lan@example.com", name: "Lan Tran", handle: "lan", role: "admin" },
    { email: "dev@example.com", role: "developer" },
    { email: "ann@example.com", role: "pm" },
  ],
  invites: [{ email: "new@example.com", role: "ba", by: "lan@example.com", created: 1700000500, invite: "invite-1", canCancel: true }],
  projects: [
    {
      name: "api-gateway",
      repository: "acme/api-gateway",
      healthy: true,
      requests: 3,
      active: 1,
      released: 2,
      criteriaMet: 5,
      criteriaTotal: 6,
      spend: { tokens: 4000, usd: 0.45, seconds: 60 },
    },
  ],
  availableProjects: ["legacy-docs"],
  requests: [{ email: "stranger@example.com", code: "ABC123", created: 1700000600 }],
  teamRoles: [
    {
      role: "engineer",
      title: "Software Engineer",
      responsibility: "Implements code changes and unit tests on feature lanes",
      runs: 2,
      passed: 2,
      failed: 0,
      blocked: 0,
      findings: 0,
      tokens: 2000,
      usd: 0.25,
      seconds: 30,
      passRate: 1,
      effectiveness: 100,
      contributionShare: 1,
    },
  ],
  contributors: [
    {
      actor: "op@example.com",
      requestsOpened: 2,
      plansConfirmed: 2,
      tasksDelivered: 3,
      criteriaShipped: 5,
      released: 2,
      decisionsAnswered: 1,
      actions: 6,
      tokens: 4000,
      usd: 0.45,
      shipRate: 1,
      score: 100,
      tags: ["Most Effective", "Most Active"],
    },
  ],
  spend: { tokens: 4000, usd: 0.45, seconds: 60 },
  totalRequests: 3,
  released: 2,
  criteriaMet: 5,
  criteriaTotal: 6,
  knownContacts: [{ email: "alice@example.com", handle: "alice", source: "member" }],
}

const sampleActivity: ActivityPage = {
  handle: "",
  year: 0,
  start: "2025-12-07",
  end: "2026-11-28",
  total: 5,
  max: 5,
  days: [{ date: "2026-11-20", count: 5, level: 4, kinds: { answer: 5 } }],
  kinds: { answer: 5 },
  years: [2026],
  feed: [],
  feedHasMore: false,
}

function mockTeamApi(page: TeamPage = sampleTeamPage) {
  return vi.spyOn(api, "get").mockImplementation(((path: string) => {
    if (path === "/api/t/core-platform") return Promise.resolve(page)
    if (path.startsWith("/api/t/core-platform/activity")) return Promise.resolve(sampleActivity)
    return Promise.resolve(emptyHome)
  }) as typeof api.get)
}

function renderTeam(path: string) {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <Routes>
        <Route path="/t/:team" element={<TeamDetailPageView />} />
        <Route path="/t/:team/people" element={<TeamDetailPageView />} />
        <Route path="/t/:team/permissions" element={<TeamDetailPageView />} />
        <Route path="/t/:team/settings" element={<TeamDetailPageView />} />
      </Routes>
    </MemoryRouter>,
  )
}

function Where() {
  return <div data-testid="where">{useLocation().pathname}</div>
}

const homeWith = (slugs: string[]): Home => ({
  ...emptyHome,
  teams: slugs.map((slug) => ({ slug, name: slug, role: "admin" as const, caps: { run: true, answer: true, notes: true, signOff: true, manage: true }, canManage: true, memberCount: 1, projectCount: 0, projects: [] })),
})

function renderRedirect(path: string, home: Home) {
  vi.spyOn(api, "get").mockResolvedValue(home as never)
  useApp.getState().setHome(home)
  return render(
    <MemoryRouter initialEntries={[path]}>
      <Routes>
        <Route path="/teams" element={<TeamsRedirect />} />
        <Route path="/access" element={<AccessRedirect />} />
        <Route path="*" element={<Where />} />
      </Routes>
    </MemoryRouter>,
  )
}

test("/teams and /access redirect to the current team, or to team setup when there is none", async () => {
  renderRedirect("/teams", homeWith(["core-platform", "labs"]))
  expect((await screen.findByTestId("where")).textContent).toBe("/t/core-platform")
  cleanup()

  useApp.getState().setActiveTeam("labs")
  renderRedirect("/access", homeWith(["core-platform", "labs"]))
  expect((await screen.findByTestId("where")).textContent).toBe("/t/labs/people")
  cleanup()

  useApp.getState().setActiveTeam(null)
  renderRedirect("/teams", homeWith([]))
  expect((await screen.findByTestId("where")).textContent).toBe("/welcome/team")
})

test("Overview shows the team, its projects with their health, Activity Week/Month/Year views, and no edit form", async () => {
  mockTeamApi()
  renderTeam("/t/core-platform")

  expect(await screen.findByText("api-gateway")).toBeTruthy()
  expect(screen.getByRole("heading", { name: "Core Platform" })).toBeTruthy()
  expect(screen.getByRole("heading", { name: "Contributions by person" })).toBeTruthy()
  expect(screen.getByRole("img", { name: "Contributions by person comparison chart by Score" })).toBeTruthy()
  expect(within(screen.getByRole("list", { name: "Team projects" })).getByText("Ready")).toBeTruthy()
  expect(screen.queryByLabelText("Team name")).toBeNull()
  expect(screen.queryByRole("button", { name: "Delete team" })).toBeNull()
  expect(screen.queryByText("Software Engineer")).toBeNull()
  expect(screen.queryByText(/All teams/i)).toBeNull()
  expect(await screen.findByRole("heading", { name: "Activity" })).toBeTruthy()
  expect(within(screen.getByRole("list", { name: "Counts" })).getByText("Answers")).toBeTruthy()
  expect(screen.getByRole("grid", { name: "Activity of Core Platform" })).toBeTruthy()
  expect(screen.queryByRole("region", { name: "Recent activity" })).toBeNull()
  const activityGrid = screen.getByRole("grid", { name: "Activity of Core Platform" })
  const cells = within(activityGrid).getAllByRole("gridcell")
  expect(cells.length).toBeGreaterThan(0)
  expect(activityGrid.querySelectorAll("button")).toHaveLength(0)
  const activeDay = within(activityGrid).getByRole("gridcell", { name: /5 actions on/ })
  expect(activeDay.tagName).toBe("DIV")
  expect(activeDay.getAttribute("data-slot")).toBe("tooltip-trigger")
  act(() => activeDay.focus())
  expect(screen.getByRole("tooltip").textContent).toContain("5 actions")

  const periodNav = screen.getByRole("navigation", { name: "Period" })
  fireEvent.click(within(periodNav).getByRole("button", { name: "Month" }))
  expect(screen.getByText("November 2026")).toBeTruthy()
  const monthGrid = screen.getByRole("grid", { name: "Activity of Core Platform" })
  expect(within(monthGrid).getAllByRole("columnheader")).toHaveLength(7)
  const monthCells = within(monthGrid).getAllByRole("gridcell")
  const monthDays = monthCells.filter((c) => c.hasAttribute("data-date"))
  expect(monthDays.filter((c) => c.getAttribute("tabindex") === "0")).toHaveLength(1)
  const lastMonthCell = monthDays.at(-1)!
  act(() => lastMonthCell.focus())
  fireEvent.keyDown(lastMonthCell, { key: "ArrowLeft" })
  expect(document.activeElement).toBe(monthDays.at(-2))

  fireEvent.click(within(periodNav).getByRole("button", { name: "Week" }))
  const weekGrid = screen.getByRole("grid", { name: "Activity of Core Platform" })
  const weekCells = within(weekGrid).getAllByRole("gridcell")
  expect(weekCells).toHaveLength(7)
  expect(weekCells.filter((c) => c.getAttribute("tabindex") === "0")).toHaveLength(1)
  const lastWeekCell = weekCells.at(-1)!
  act(() => lastWeekCell.focus())
  fireEvent.keyDown(lastWeekCell, { key: "ArrowLeft" })
  expect(document.activeElement).toBe(weekCells.at(-2))
})

test("an issue in a project says so with its reason, and only admins can remove a project", async () => {
  mockTeamApi({ ...sampleTeamPage, projects: [{ ...sampleTeamPage.projects[0]!, healthy: false, diagnostic: "Repository is not reachable" }] })
  const postSpy = vi.spyOn(api, "post").mockResolvedValue({ ok: true } as never)
  renderTeam("/t/core-platform")

  expect(await screen.findByText("Issue")).toBeTruthy()
  expect(screen.getByText("Repository is not reachable")).toBeTruthy()
  await act(async () => {
    fireEvent.click(screen.getByRole("button", { name: "Remove" }))
  })
  expect(postSpy).toHaveBeenCalledWith("/api/t/core-platform/projects", { project: "api-gateway", action: "remove" })
})

test("the detailed view adds the work behind the numbers", async () => {
  mockTeamApi()
  renderTeam("/t/core-platform?view=detailed")

  expect(await screen.findByText("Software Engineer")).toBeTruthy()
  expect(screen.getByText("Most Effective")).toBeTruthy()
})

test("Contributions by person compares people across Score, Tokens, Spend, and Released in both chart and table", async () => {
  mockTeamApi({
    ...sampleTeamPage,
    contributors: [
      { ...sampleTeamPage.contributors[0]!, actor: "lan@example.com", score: 92, tokens: 12000, usd: 1.2, released: 4 },
      { ...sampleTeamPage.contributors[0]!, actor: "dev@example.com", score: 65, tokens: 85000, usd: 4.5, released: 2, tags: [] },
    ],
  })
  renderTeam("/t/core-platform")

  const table = within(await screen.findByRole("region", { name: "Contributions by person table" })).getByRole("table")
  const rows = () => Array.from(table.querySelectorAll("tbody tr")).map((tr) => tr.querySelector("td")?.textContent ?? "")
  expect(rows()[0]).toContain("lan@example.com")
  expect(within(table).getByText("85k")).toBeTruthy()

  fireEvent.click(screen.getByRole("tab", { name: /Tokens/ }))
  expect(screen.getByRole("img", { name: "Contributions by person comparison chart by Tokens" })).toBeTruthy()
  expect(rows()[0]).toContain("dev@example.com")

  fireEvent.click(screen.getByRole("tab", { name: /Spend/ }))
  expect(screen.getByRole("img", { name: "Contributions by person comparison chart by Spend" })).toBeTruthy()
  expect(rows()[0]).toContain("dev@example.com")

  fireEvent.click(screen.getByRole("tab", { name: /Released/ }))
  expect(screen.getByRole("img", { name: "Contributions by person comparison chart by Released" })).toBeTruthy()
  expect(rows()[0]).toContain("lan@example.com")
})

async function openMenu(who: string) {
  const trigger = await screen.findByRole("button", { name: `Actions for ${who}` })
  fireEvent.pointerDown(trigger)
  fireEvent.mouseDown(trigger)
  fireEvent.click(trigger)
}

test("People separates pending invitations from members and the sender can cancel one", async () => {
  mockTeamApi()
  const postSpy = vi.spyOn(api, "post").mockResolvedValue({ ok: true, notice: "Done." } as never)
  renderTeam("/t/core-platform/people")

  expect(await screen.findByText("Lan Tran")).toBeTruthy()
  expect(screen.queryByRole("tablist")).toBeNull()
  expect(screen.getByText("@lan")).toBeTruthy()
  const people = screen.getByRole("list", { name: "People" })
  expect(people.textContent).toContain("dev@example.com")
  expect(people.textContent).not.toContain("Operator")
  expect(within(people).queryByText("new@example.com")).toBeNull()
  const invited = screen.getByRole("list", { name: "Pending invitations" })
  expect(within(invited).getByText("new@example.com")).toBeTruthy()
  expect(within(invited).getByText("Pending")).toBeTruthy()

  fireEvent.change(screen.getByPlaceholderText("teammate@example.com or @handle"), { target: { value: "@alice" } })
  await act(async () => {
    fireEvent.click(screen.getByRole("button", { name: "Invite" }))
  })
  expect(postSpy).toHaveBeenCalledWith("/api/t/core-platform/members/invite", { email: "@alice", role: "developer" })

  await openMenu("dev@example.com")
  fireEvent.click(await screen.findByRole("menuitem", { name: "Remove from team" }))
  await act(async () => {
    fireEvent.click(await screen.findByRole("button", { name: "Remove member" }))
  })
  expect(postSpy).toHaveBeenCalledWith("/api/t/core-platform/members/remove", { email: "dev@example.com" })

  fireEvent.click(screen.getByRole("button", { name: /^Cancel invite/ }))
  await act(async () => {
    fireEvent.click(await screen.findByRole("button", { name: "Cancel invitation" }))
  })
  expect(postSpy).toHaveBeenCalledWith("/api/t/core-platform/invites/revoke", { email: "new@example.com", invite: "invite-1" })
})

test("a team admin sees who asks to join with the check code, first on the page, and approves with a role", async () => {
  mockTeamApi()
  const postSpy = vi.spyOn(api, "post").mockResolvedValue({ ok: true, notice: "Done." } as never)
  renderTeam("/t/core-platform/people")

  expect(await screen.findByText("stranger@example.com")).toBeTruthy()
  expect(screen.getByText("ABC123")).toBeTruthy()
  await act(async () => {
    fireEvent.click(screen.getByRole("button", { name: "Approve" }))
  })
  expect(postSpy).toHaveBeenCalledWith("/api/t/core-platform/requests/approve", { email: "stranger@example.com", code: "ABC123", role: "pm" })
})

test("a team admin can turn a request down", async () => {
  mockTeamApi()
  const postSpy = vi.spyOn(api, "post").mockResolvedValue({ ok: true, notice: "Done." } as never)
  renderTeam("/t/core-platform/people")

  await screen.findByText("stranger@example.com")
  fireEvent.click(screen.getByRole("button", { name: "Deny" }))
  await act(async () => {
    fireEvent.click(await screen.findByRole("button", { name: "Deny", hidden: false }))
  })
  expect(postSpy).toHaveBeenCalledWith("/api/t/core-platform/requests/deny", { email: "stranger@example.com" })
})

test("an admin changes a member's role from the list", async () => {
  mockTeamApi()
  const postSpy = vi.spyOn(api, "post").mockResolvedValue({ ok: true, notice: "Done." } as never)
  renderTeam("/t/core-platform/people")

  await screen.findByText("Lan Tran")
  const people = screen.getByRole("list", { name: "People" })
  for (const chip of ["Admin", "Developer", "PM"]) expect(within(people).getAllByText(chip).length).toBeGreaterThan(0)
  expect(screen.queryByLabelText("What each role can do")).toBeNull()

  const trigger = screen.getByRole("combobox", { name: "Role for ann@example.com" })
  await act(async () => {
    fireEvent.mouseDown(trigger)
    fireEvent.click(trigger)
  })
  const option = await screen.findByRole("option", { name: /Developer/ })
  await act(async () => {
    fireEvent.pointerDown(option, { pointerType: "mouse" })
    fireEvent.click(option)
  })
  expect(postSpy).toHaveBeenCalledWith("/api/t/core-platform/members/role", { email: "ann@example.com", role: "developer" })
})

test("Permissions page lists roles, capability matrix, and shows read-only notice for non-admins", async () => {
  mockTeamApi()
  const adminView = renderTeam("/t/core-platform/permissions")

  const legend = await screen.findByLabelText("What each role can do")
  expect(within(legend).getByText(/Walk-through only/)).toBeTruthy()
  expect(Array.from(legend.querySelectorAll("dt")).map((t) => t.textContent)).toEqual(["Admin", "PM", "BA", "Developer", "Client"])
  const permissionsRegion = screen.getByRole("region", { name: "Role permissions" })
  expect(permissionsRegion).toBeTruthy()
  expect(permissionsRegion.querySelector("span[aria-label]")).toBeNull()
  expect(within(permissionsRegion).getAllByText("Not allowed").length).toBeGreaterThan(0)
  expect(screen.getByRole("link", { name: "Manage people" }).getAttribute("href")).toBe("/t/core-platform/people")
  adminView.unmount()

  resetAppStore({ ...viewerUser })
  mockTeamApi({ ...sampleTeamPage, canManage: false, role: "pm" })
  renderTeam("/t/core-platform/permissions")
  expect(await screen.findByText(/Only team admins can change member roles/)).toBeTruthy()
  expect(screen.queryByRole("link", { name: "Manage people" })).toBeNull()
})

test("Settings page lets an admin edit and delete the team, and stays read-only for non-admins", async () => {
  mockTeamApi()
  const postSpy = vi.spyOn(api, "post").mockResolvedValue({ ok: true, notice: "Saved." } as never)
  const adminView = renderTeam("/t/core-platform/settings")

  const nameInput = await screen.findByLabelText("Team name")
  fireEvent.change(nameInput, { target: { value: "Platform" } })
  await act(async () => {
    fireEvent.click(screen.getByRole("button", { name: "Save changes" }))
  })
  expect(postSpy).toHaveBeenCalledWith("/api/t/core-platform", { name: "Platform", description: "Internal platform repos", auto_resolve_technical: "true" })
  expect(screen.getByRole("button", { name: "Delete team" })).toBeTruthy()
  adminView.unmount()

  resetAppStore({ ...viewerUser })
  mockTeamApi({ ...sampleTeamPage, canManage: false, role: "pm" })
  renderTeam("/t/core-platform/settings")
  expect(await screen.findByText(/Only team admins can edit team settings or delete this team/)).toBeTruthy()
  expect(screen.queryByLabelText("Team name")).toBeNull()
  expect(screen.queryByRole("button", { name: "Delete team" })).toBeNull()
})

test("opening a team the person is not on shows the request page instead of an error", async () => {
  vi.spyOn(api, "get").mockImplementation(((path: string) => {
    if (path === "/api/t/core-platform") return Promise.reject(new ApiError(404, "not found"))
    if (path === "/api/t/core-platform/request") return Promise.resolve({ slug: "core-platform", name: "Core Platform", state: "none" })
    return Promise.resolve(emptyHome)
  }) as typeof api.get)
  renderTeam("/t/core-platform")

  expect(await screen.findByRole("button", { name: "Ask for access" })).toBeTruthy()
  expect(screen.getByRole("heading", { name: "Core Platform" })).toBeTruthy()
})

test("the invite form offers the client role next to the factory roles", async () => {
  mockTeamApi()
  const postSpy = vi.spyOn(api, "post").mockResolvedValue({ ok: true, notice: "Invited." } as never)
  renderTeam("/t/core-platform/people")

  fireEvent.change(await screen.findByPlaceholderText("teammate@example.com or @handle"), { target: { value: "client@example.com" } })
  const trigger = screen.getByRole("combobox", { name: "Role" })
  await act(async () => {
    fireEvent.mouseDown(trigger)
    fireEvent.click(trigger)
  })
  const option = await screen.findByRole("option", { name: /Client/ })
  await act(async () => {
    fireEvent.pointerDown(option, { pointerType: "mouse" })
    fireEvent.click(option)
  })
  await act(async () => {
    fireEvent.click(screen.getByRole("button", { name: "Invite" }))
  })
  expect(postSpy).toHaveBeenCalledWith("/api/t/core-platform/members/invite", { email: "client@example.com", role: "client" })
})

test("non-admins see the roster with role chips, no role controls and no invite form", async () => {
  resetAppStore({ ...viewerUser })
  mockTeamApi({ ...sampleTeamPage, invites: [], canManage: false, role: "pm", caps: { run: false, answer: true, notes: true, signOff: true, manage: false } })
  renderTeam("/t/core-platform/people")

  expect(await screen.findByText("Lan Tran")).toBeTruthy()
  expect(screen.queryByPlaceholderText("teammate@example.com or @handle")).toBeNull()
  expect(screen.queryByRole("combobox", { name: /Role for/ })).toBeNull()
  expect(within(screen.getByRole("list", { name: "People" })).getByText("Developer")).toBeTruthy()
  expect(screen.queryByRole("button", { name: /Actions for/ })).toBeNull()
  expect(screen.queryByRole("button", { name: /^Cancel invite/ })).toBeNull()
  expect(screen.queryByRole("button", { name: "Edit name and description" })).toBeNull()
  expect(screen.queryByText("stranger@example.com")).toBeNull()
})

test("renders STAGING SANDBOX banner inside AppShell when environment is staging", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn((input: RequestInfo | URL) => {
      const u = String(input)
      if (u.endsWith("/api/observer")) return Promise.resolve(new Response(JSON.stringify(observerOff), { status: 200 }))
      if (u.endsWith("/api/approvals")) return Promise.resolve(new Response(JSON.stringify({ pending: [], recent: [] }), { status: 200 }))
      return Promise.resolve(new Response(JSON.stringify(emptyHome), { status: 200 }))
    }),
  )

  render(
    <MemoryRouter initialEntries={["/"]}>
      <Routes>
        <Route element={<AppShell user={{ ...operatorUser, environment: "staging", stateBranch: "staging" }} />}>
          <Route index element={<div>Workspace Home</div>} />
        </Route>
      </Routes>
    </MemoryRouter>,
  )

  expect(await screen.findByText("Staging sandbox")).toBeTruthy()
  expect(screen.getByText(/production projects are isolated/i)).toBeTruthy()
})

test("TeamSettings toggles auto-resolve technical questions and submits explicit false", async () => {
  const { TeamSettings } = await import("@/components/account/team/settings")
  const { prefLabel } = await import("@/components/project-settings/pref-labels")
  expect(prefLabel("autonomy.auto_resolve_technical")).toBe("Auto-resolve technical questions")

  const postSpy = vi.spyOn(api, "post").mockResolvedValue({ notice: "Updated team Core Platform." })
  const sync = vi.fn().mockResolvedValue(undefined)
  render(
    <MemoryRouter>
      <TeamSettings d={{ ...sampleTeamPage, autoResolveTechnical: true }} syncAfterMutation={sync} />
    </MemoryRouter>,
  )

  const toggle = screen.getByRole("switch", { name: /Auto-resolve technical questions/i })
  expect(toggle.getAttribute("aria-checked")).toBe("true")
  expect(toggle.getAttribute("aria-describedby")).toBe("team-auto-resolve-help")
  const saveBtn = screen.getByRole("button", { name: "Save changes" }) as HTMLButtonElement
  expect(saveBtn.disabled).toBe(true)

  fireEvent.click(toggle)
  expect(toggle.getAttribute("aria-checked")).toBe("false")
  expect(saveBtn.disabled).toBe(false)

  await act(async () => {
    fireEvent.click(saveBtn)
  })
  expect(postSpy).toHaveBeenCalledWith("/api/t/core-platform", {
    name: "Core Platform",
    description: "Internal platform repos",
    auto_resolve_technical: "false",
  })
})
