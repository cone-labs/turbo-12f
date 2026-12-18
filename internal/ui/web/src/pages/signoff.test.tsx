import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react"
import { MemoryRouter, Route, Routes } from "react-router"
import { afterEach, beforeEach, expect, test, vi } from "vite-plus/test"

import { api } from "@/api/client"
import type { BugbashStep, ReleasePage } from "@/api/types"
import { useApp } from "@/lib/store"
import { SignoffTab } from "@/pages/release"

const access = { editor: true, acceptor: true, run: true, signOff: true, manage: true }
const base = { id: "r1", project: "bakery", access, detailed: false, title: "Comments", fullTitle: "Comments", now: "Ready for sign-off", state: "Ready", busy: false, failed: "" }

const step = (n: number, result: BugbashStep["result"]): BugbashStep => ({
  n,
  name: `Step ${n} does the thing`,
  journeyName: "Quote",
  journey: 1,
  scenario: "SC-1",
  story: "",
  checks: "",
  start: "",
  do: "Do it",
  expect: "It works",
  whenSomethingGoesWrong: false,
  result,
  note: "",
  by: "",
})

const release: ReleasePage = {
  ...base,
  delivered: "",
  notYet: "",
  gateInfo: { green: true, tree: "abc123", reasons: [], requests: [{ request: "r1", standing: "waiting for sign-off" }], checks: [{ name: "unit", verdict: "pass" }], production: "dry run" },
  needsOk: [],
  pairs: [],
  standing: "waiting for sign-off",
  inRelease: true,
  runComplete: true,
  canSignOff: true,
  canHold: true,
  canRelease: false,
}

function serve(steps: BugbashStep[], page: ReleasePage = release) {
  vi.spyOn(api, "get").mockImplementation((path: string) => {
    if (path.includes("/bugbash")) return Promise.resolve({ ...base, tester: false, canTest: false, notYet: "", summary: "", steps, backlog: [], testers: [], job: null } as never)
    if (path.includes("/acceptance"))
      return Promise.resolve({ ...base, rows: [{ lane: "t1", task: "Quote form", id: "REQ-1", name: "Rejects a zero headcount", tier: "unit", test: "quote_test", code: [], result: "tests fail" }] } as never)
    if (path.includes("/report"))
      return Promise.resolve({ ...base, asked: ["Calculate platter counts"], tasks: [{ lane: "t1", title: "Quote form part", state: "Being built" }], ready: 0, chosen: [], notDone: [], checks: [], catchRate: null, found: 0, escaped: 0, questions: 0, detail: null } as never)
    if (path.includes("/quality"))
      return Promise.resolve({ ...base, catchRate: 0.5, found: 2, questions: 0, escaped: [], roles: [], findingsBySeverity: { blocking: 0, shouldFix: 0, note: 0 }, reworkByStep: [], extraTries: { used: 1, free: 2 }, openFindings: [] } as never)
    if (path.includes("/settings")) return Promise.resolve({ canPreview: false, preview: { running: false, url: "", other: "", failed: "" } } as never)
    if (path === "/api/home") return Promise.resolve({ inbox: [], testing: [], seen: [], notifications: [], requests: [], projects: [] } as never)
    return Promise.resolve(page as never)
  })
}

async function section(name: string) {
  const heading = await screen.findByRole("heading", { level: 2, name })
  return heading.closest("section") as HTMLElement
}

function open(url: string) {
  render(
    <MemoryRouter initialEntries={[url]}>
      <Routes>
        <Route path="/c/:id/signoff" element={<SignoffTab />} />
      </Routes>
    </MemoryRouter>,
  )
}

beforeEach(() => {
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  )
  vi.stubGlobal("matchMedia", () => ({ matches: false, addEventListener() {}, removeEventListener() {} }))
  vi.stubGlobal("requestAnimationFrame", (cb: FrameRequestCallback) => {
    cb(0)
    return 0
  })
  useApp.setState({ session: { signedIn: true, mail: false, email: "op@t12.test", operator: true, hasPassword: true, csrf: "tok" } })
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
  useApp.setState({ session: null })
})

test("every former tab is a section of the one page, readable without a click", async () => {
  Element.prototype.scrollIntoView = () => undefined
  serve([step(1, "pass"), step(2, ""), step(3, "")])
  open("/c/r1/signoff")
  await act(async () => {})

  expect(await screen.findByRole("heading", { name: "Waiting for your sign-off." })).toBeTruthy()
  expect(screen.queryByRole("group", { name: "Sign-off section" })).toBeNull()
  expect(screen.queryAllByRole("tab")).toHaveLength(0)

  const bugbash = await section("Bug bash")
  expect(within(bugbash).getByText("1/3")).toBeTruthy()
  expect(within(bugbash).getByText("Step 2 does the thing")).toBeTruthy()

  const checks = await section("Checks")
  expect(within(checks).getByText("Rejects a zero headcount")).toBeTruthy()
  expect(within(checks).getByText("1 failing")).toBeTruthy()

  const report = await section("Report")
  expect(within(report).getByText("Calculate platter counts")).toBeTruthy()
  expect(within(report).getByText("Quote form part")).toBeTruthy()

  const quality = await section("Quality")
  expect(within(quality).getByText("Caught")).toBeTruthy()
  expect(within(quality).getAllByText("50%").length).toBeGreaterThan(0)

  const jump = screen.getByRole("navigation", { name: "On this page" })
  expect(within(jump).getAllByRole("link").map((l) => l.textContent)).toEqual(expect.arrayContaining(["Bug bash", "Checks", "Report", "Quality"]))
})

test("a long bug bash shows five steps and the rest on request", async () => {
  Element.prototype.scrollIntoView = () => undefined
  serve(Array.from({ length: 8 }, (_, i) => step(i + 1, "")))
  open("/c/r1/signoff")
  await act(async () => {})

  const bugbash = await section("Bug bash")
  expect(within(bugbash).getAllByText(/does the thing/)).toHaveLength(5)
  fireEvent.click(within(bugbash).getByRole("button", { name: "Show all 8 steps" }))
  expect(within(bugbash).getAllByText(/does the thing/)).toHaveLength(8)
})

test("an old ?section= link scrolls to that section", async () => {
  const scrolled: string[] = []
  Element.prototype.scrollIntoView = function (this: Element) {
    scrolled.push(this.id)
  }
  serve([step(1, "")])
  open("/c/r1/signoff?section=checks")
  await act(async () => {})
  await section("Checks")
  await act(async () => {})
  expect(scrolled).toContain("checks")
})

test("while the factory is still building the page offers no sign-off, hold back or checklist", async () => {
  Element.prototype.scrollIntoView = () => undefined
  serve([step(1, "")], { ...release, busy: true, runComplete: false, canSignOff: false, canHold: false, canRelease: false })
  open("/c/r1/signoff")
  await act(async () => {})

  expect(await screen.findByRole("heading", { name: "Still building." })).toBeTruthy()
  expect(screen.queryByRole("button", { name: "Sign off" })).toBeNull()
  expect(screen.queryByRole("button", { name: "Hold back" })).toBeNull()
  expect(screen.queryByRole("heading", { name: "Waiting for your sign-off." })).toBeNull()
  expect(screen.queryByRole("heading", { level: 2, name: "Checklist" })).toBeNull()
})

test("signing off asks the server for the notification list again, so the sign-off notification goes", async () => {
  Element.prototype.scrollIntoView = () => undefined
  serve([step(1, "pass")])
  const post = vi.spyOn(api, "post").mockResolvedValue({})
  open("/c/r1/signoff")
  await act(async () => {})

  fireEvent.click(await screen.findByRole("button", { name: "Sign off" }))
  await vi.waitFor(() => expect(post).toHaveBeenCalledWith("/api/c/r1/signoff", {}))
  await vi.waitFor(() => expect(vi.mocked(api.get).mock.calls.some(([path]) => path === "/api/home")).toBe(true))
})

test("a failed release check shows in the checklist, and another conversation's request id keeps its case", async () => {
  Element.prototype.scrollIntoView = () => undefined
  const gateInfo = {
    green: false,
    tree: "57b84f0aa94c",
    reasons: [
      "release checks failed on tree 57b84f0aa94c: full E2E and the build (9 finding(s)), explorer (1 finding(s))",
      "r-20261217-000434-3242 is not signed off",
      "r1 is not signed off",
    ],
    requests: [{ request: "r1", standing: "waiting for sign-off" }],
    checks: [
      { name: "every screen", verdict: "pass" },
      { name: "full E2E and the build", verdict: "fail" },
      { name: "explorer", verdict: "fail" },
    ],
    production: "dry run",
  }
  serve([step(1, "pass")], { ...release, gateInfo })
  open("/c/r1/signoff")
  await act(async () => {})

  const checklist = await section("Checklist")
  const row = within(checklist).getByText("Release checks").closest("li") as HTMLElement
  expect(within(row).getByText("1/3")).toBeTruthy()
  expect(within(row).getByText("full E2E and the build, explorer failed")).toBeTruthy()
  expect(within(row).getByLabelText("Problem")).toBeTruthy()

  expect(screen.getByText("Another conversation (r-20261217-000434-3242) is not signed off.")).toBeTruthy()
  expect(screen.queryByText(/^R-2026/)).toBeNull()
})
