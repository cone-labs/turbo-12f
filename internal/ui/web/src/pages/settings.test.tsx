import { act, fireEvent, render, screen, within } from "@testing-library/react"
import { MemoryRouter, Route, Routes } from "react-router"
import { afterEach, beforeEach, expect, test, vi } from "vite-plus/test"

import { api, ApiError } from "@/api/client"
import type { PrefsPage, SettingsPage } from "@/api/types"
import { setDetailedPreference } from "@/components/view-switch"
import { useApp } from "@/lib/store"
import { operatorUser, setupShellTestEnv, teardownShellTestEnv, viewerUser, type SignedIn } from "@/lib/test-utils"
import { SettingsTab } from "@/pages/settings"

const baseSettings: SettingsPage = {
  id: "r-20261126-100000-aaaa",
  project: "shop",
  access: { editor: true, acceptor: true, run: true, signOff: true, manage: true },
  detailed: false,
  title: "Add customer reviews",
  fullTitle: "Add customer reviews to storefront",
  now: "Waiting for build",
  state: "confirmed",
  busy: false,
  failed: "",
  opener: "lan@example.com",
  created: 1700000000,
  repo: "acme/shop",
  bound: true,
  delivered: false,
  building: false,
  preview: { url: "", running: false, other: "", failed: "" },
  testers: [],
  canBuild: true,
  canDelete: true,
  canPreview: true,
  canInviteTesters: true,
  runComplete: true,
}

const basePrefs: PrefsPage = {
  busy: false,
  failed: "",
  project: "shop",
  detailed: false,
  fixed: ["All changes merge through staging first."],
  waiting: [],
  soleOperator: true,
  canManage: true,
  editableFile: ".t12/preferences.json",
  fields: [
    {
      key: "tools.docs",
      file: ".t12/preferences.json",
      kind: "choice",
      help: "Allow web documentation lookups",
      enum: ["on", "off"],
      min: 0,
      max: 0,
      safety: false,
      required: false,
      value: "on",
      set: true,
    },
    {
      key: "budgets.retry_tokens_per_task",
      file: ".t12/preferences.json",
      kind: "number",
      help: "Retry token budget per task",
      enum: [],
      min: 0,
      max: 100000,
      safety: true,
      required: false,
      value: "4000",
      set: true,
    },
  ],
}

function mountSettings(initialEntry = "/c/r-20261126-100000-aaaa/settings/preferences", user: SignedIn = operatorUser) {
  useApp.setState({ session: user })
  return render(
    <MemoryRouter initialEntries={[initialEntry]}>
      <Routes>
        <Route path="/c/:id/settings/:section" element={<SettingsTab />} />
      </Routes>
    </MemoryRouter>,
  )
}

beforeEach(() => {
  setupShellTestEnv("2026-11-26T10:00:00Z")
  vi.useRealTimers()
})

afterEach(() => {
  setDetailedPreference(false)
  teardownShellTestEnv()
})

test("renders project preferences on the Preferences settings page and saves edits", async () => {
  let prefsState = structuredClone(basePrefs)
  const getSpy = vi.spyOn(api, "get").mockImplementation(async (path: string) => {
    if (path === "/api/c/r-20261126-100000-aaaa/settings") return baseSettings as never
    if (path === "/api/p/shop/preferences") return prefsState as never
    return Promise.reject(new Error(`unexpected GET ${path}`))
  })
  const postSpy = vi.spyOn(api, "post").mockImplementation(async (path: string, form) => {
    if (path === "/api/p/shop/preferences" && form && !(form instanceof FormData)) {
      prefsState = {
        ...prefsState,
        fields: prefsState.fields.map((f) => (f.key === form.key ? { ...f, value: String(form.value) } : f)),
      }
      return {} as never
    }
    return {} as never
  })

  mountSettings()

  expect(await screen.findByText("Library docs lookup")).toBeTruthy()
  expect(screen.queryByText("Preferences for shop")).toBeNull()
  expect(screen.queryByRole("heading", { name: "Conversation" })).toBeNull()
  expect(screen.getByRole("link", { name: /Open full page/ }).getAttribute("href")).toBe("/p/shop/settings/preferences")

  expect(screen.getByRole("button", { name: "About: Extra tries" })).toBeTruthy()
  const retryInput = await screen.findByRole<HTMLInputElement>("spinbutton", { name: "Extra tries" })
  fireEvent.change(retryInput, { target: { value: "8000" } })
  fireEvent.change(screen.getByLabelText("Why"), { target: { value: "complex build" } })
  await act(async () => {
    fireEvent.click(screen.getByRole("button", { name: "Save" }))
  })

  expect(postSpy).toHaveBeenCalledWith("/api/p/shop/preferences", {
    key: "budgets.retry_tokens_per_task",
    value: "8000",
    why: "complex build",
  })
  expect(getSpy.mock.calls.filter(([p]) => p === "/api/p/shop/preferences").length).toBeGreaterThanOrEqual(2)
})

test("renders waiting safety-group proposals on the Preferences settings page and posts approval decision", async () => {
  let prefsState: PrefsPage = {
    ...basePrefs,
    waiting: [
      {
        name: "config-budgets-retry_tokens_per_task-1.json",
        key: "budgets.retry_tokens_per_task",
        value: "12000",
        by: operatorUser.email,
        why: "more headroom",
      },
    ],
  }
  vi.spyOn(api, "get").mockImplementation(async (path: string) => {
    if (path === "/api/c/r-20261126-100000-aaaa/settings") return baseSettings as never
    if (path === "/api/p/shop/preferences") return prefsState as never
    return Promise.reject(new Error(`unexpected GET ${path}`))
  })
  const postSpy = vi.spyOn(api, "post").mockImplementation(async (path: string) => {
    if (path === "/api/p/shop/preferences/decide") {
      prefsState = { ...prefsState, waiting: [] }
    }
    return {} as never
  })

  mountSettings()

  expect(await screen.findByText("Waiting for an Admin")).toBeTruthy()
  const approveTrigger = screen.getByRole("button", { name: "Approve" }) as HTMLButtonElement
  expect(approveTrigger.disabled).toBe(true)

  fireEvent.click(screen.getByRole("checkbox"))
  expect(approveTrigger.disabled).toBe(false)
  fireEvent.click(approveTrigger)

  const dialog = await screen.findByRole("alertdialog")
  fireEvent.change(within(dialog).getByLabelText("Why"), { target: { value: "approved inline" } })
  await act(async () => {
    fireEvent.click(within(dialog).getByRole("button", { name: "Approve" }))
  })

  expect(postSpy).toHaveBeenCalledWith("/api/p/shop/preferences/decide", {
    proposal: "config-budgets-retry_tokens_per_task-1.json",
    decision: "approve",
    why: "approved inline",
    confirm: "1",
  })
})

test("fetches detailed preferences and renders fixed rules when detailed view is active", async () => {
  const detailedPrefs: PrefsPage = {
    ...basePrefs,
    detailed: true,
    fields: [
      ...basePrefs.fields,
      {
        key: "commands.unit",
        file: ".t12/config.json",
        kind: "string",
        help: "Unit test command",
        enum: [],
        min: 0,
        max: 0,
        safety: false,
        required: true,
        value: "go test ./...",
        set: true,
      },
    ],
  }
  const getSpy = vi.spyOn(api, "get").mockImplementation(async (path: string) => {
    if (path === "/api/c/r-20261126-100000-aaaa/settings?view=detailed") return { ...baseSettings, detailed: true } as never
    if (path === "/api/p/shop/preferences?view=detailed") return detailedPrefs as never
    return Promise.reject(new Error(`unexpected GET ${path}`))
  })

  mountSettings("/c/r-20261126-100000-aaaa/settings/preferences?view=detailed")

  expect(await screen.findByText("Fixed rules")).toBeTruthy()
  expect(screen.getByText("All changes merge through staging first.")).toBeTruthy()
  expect(screen.getByText("Project configuration")).toBeTruthy()
  expect(screen.getByRole("img", { name: "Set by DevOps in the repository" })).toBeTruthy()
  expect(getSpy).toHaveBeenCalledWith("/api/p/shop/preferences?view=detailed", expect.any(AbortSignal))
})

test("renders read-only preferences for non-operators without mutation controls", async () => {
  vi.spyOn(api, "get").mockImplementation(async (path: string) => {
    if (path === "/api/c/r-20261126-100000-aaaa/settings") {
      return { ...baseSettings, access: { editor: false, acceptor: false, run: false, signOff: false, manage: false }, canBuild: false, canInviteTesters: false } as never
    }
    if (path === "/api/p/shop/preferences") return { ...basePrefs, canManage: false } as never
    return Promise.reject(new Error(`unexpected GET ${path}`))
  })

  mountSettings("/c/r-20261126-100000-aaaa/settings/preferences", viewerUser)

  expect(await screen.findByText("Only a project Admin changes these settings; you see them as they are on staging.")).toBeTruthy()
  expect(screen.queryByRole("button", { name: "Save" })).toBeNull()
  expect(screen.queryByRole("button", { name: "Approve" })).toBeNull()
})

test("shows localized preferences error with retry, while General and Actions stay separate pages", async () => {
  let failPrefs = true
  vi.spyOn(api, "get").mockImplementation(async (path: string) => {
    if (path === "/api/c/r-20261126-100000-aaaa/settings") return baseSettings as never
    if (path === "/api/p/shop/preferences") {
      if (failPrefs) throw new ApiError(500, "staging's settings fail their check: invalid JSON")
      return basePrefs as never
    }
    return Promise.reject(new Error(`unexpected GET ${path}`))
  })

  mountSettings()

  expect(await screen.findByText("Could not load preferences for shop")).toBeTruthy()
  expect(screen.getByText(/staging's settings fail their check/)).toBeTruthy()
  expect(screen.queryByRole("heading", { name: "Conversation" })).toBeNull()

  failPrefs = false
  await act(async () => {
    fireEvent.click(screen.getByRole("button", { name: "Try again" }))
  })
  expect(await screen.findByText("Allow web documentation lookups")).toBeTruthy()
})

test("General shows the conversation facts and its project link; Actions shows the build controls", async () => {
  vi.spyOn(api, "get").mockImplementation(async (path: string) => {
    if (path === "/api/c/r-20261126-100000-aaaa/settings") return baseSettings as never
    return Promise.reject(new Error(`unexpected GET ${path}`))
  })

  const general = mountSettings("/c/r-20261126-100000-aaaa/settings/general")
  expect(await screen.findByRole("heading", { name: "Conversation" })).toBeTruthy()
  expect(screen.getByRole("link", { name: /Open shop workspace/ }).getAttribute("href")).toBe("/p/shop")
  expect(screen.queryByText("State")).toBeNull()
  expect(screen.queryByRole("heading", { name: "Actions" })).toBeNull()
  expect(screen.queryByText("Preferences for shop")).toBeNull()
  general.unmount()

  mountSettings("/c/r-20261126-100000-aaaa/settings/actions")
  expect(await screen.findByText("Build")).toBeTruthy()
  expect(screen.getByText("Test site")).toBeTruthy()
  expect(screen.getByRole("button", { name: "Start the test site" })).toBeTruthy()
  expect(screen.queryByRole("heading", { name: "Conversation" })).toBeNull()
})

test("Actions sends testers to the bug bash and counts who is invited", async () => {
  vi.spyOn(api, "get").mockImplementation(async (path: string) => {
    if (path === "/api/c/r-20261126-100000-aaaa/settings") return { ...baseSettings, testers: ["a@example.com", "b@example.com"] } as never
    return Promise.reject(new Error(`unexpected GET ${path}`))
  })

  mountSettings("/c/r-20261126-100000-aaaa/settings/actions")
  expect(await screen.findByText("2 invited")).toBeTruthy()
  expect(screen.getByRole("link", { name: /Open bug bash/ }).getAttribute("href")).toBe("/c/r-20261126-100000-aaaa/signoff?section=bugbash")
  expect(screen.queryByLabelText("Email")).toBeNull()
})

test("shows a running test site as a link to its address", async () => {
  vi.spyOn(api, "get").mockImplementation(async (path: string) => {
    if (path === "/api/c/r-20261126-100000-aaaa/settings") return { ...baseSettings, preview: { url: "http://127.0.0.1:4100", running: true, other: "", failed: "" } } as never
    return Promise.reject(new Error(`unexpected GET ${path}`))
  })

  mountSettings("/c/r-20261126-100000-aaaa/settings/actions")
  expect((await screen.findByRole("link", { name: /Open the test site/ })).getAttribute("href")).toBe("http://127.0.0.1:4100")
  expect(screen.getByText("None yet")).toBeTruthy()
})

test("omits preferences editor for legacy conversations not yet bound to a project", async () => {
  const getSpy = vi.spyOn(api, "get").mockImplementation(async (path: string) => {
    if (path === "/api/c/r-legacy-1/settings") {
      return { ...baseSettings, id: "r-legacy-1", project: "", repo: "", bound: false, canBuild: false, canPreview: false } as never
    }
    return Promise.reject(new Error(`unexpected GET ${path}`))
  })

  mountSettings("/c/r-legacy-1/settings/preferences")

  expect(await screen.findByText("Preferences need a project")).toBeTruthy()
  expect(getSpy.mock.calls.filter(([p]) => p.includes("/preferences"))).toHaveLength(0)
})

test("shows the role models as one table and opens the form for the cell an Operator picks", async () => {
  const roleField = (key: string, value: string, kind = "text") => ({
    key,
    file: ".t12/preferences.json",
    kind,
    help: "what the role uses",
    enum: [],
    min: 0,
    max: 0,
    safety: true,
    required: false,
    value,
    set: value !== "",
  })
  const rolePrefs: PrefsPage = {
    ...basePrefs,
    fields: [roleField("roles.default.model", '"gpt-5"'), roleField("roles.review.model", ""), roleField("roles.review.harness", "")],
  }
  vi.spyOn(api, "get").mockImplementation(async (path: string) => {
    if (path === "/api/c/r-20261126-100000-aaaa/settings") return baseSettings as never
    if (path === "/api/p/shop/preferences") return rolePrefs as never
    return Promise.reject(new Error(`unexpected GET ${path}`))
  })
  const postSpy = vi.spyOn(api, "post").mockResolvedValue({} as never)

  mountSettings()

  expect(await screen.findByRole("region", { name: "Model and reasoning settings by step" })).toBeTruthy()
  expect(screen.getByRole("columnheader", { name: "Agent" })).toBeTruthy()
  expect(screen.queryByRole("columnheader", { name: "Reasoning" })).toBeNull()
  expect(screen.getByRole("rowheader", { name: "Review" })).toBeTruthy()
  expect(screen.getByRole("button", { name: "Change Every step: model" }).textContent).toBe("gpt-5")
  const inherited = screen.getByRole("button", { name: "Change Review steps: model" })
  expect(inherited.textContent).toBe("gpt-5")
  expect(inherited.getAttribute("aria-description")).toBe("Same as every step")
  expect(screen.getByRole("button", { name: "Change Every step: model" }).getAttribute("aria-description")).toBeNull()

  fireEvent.click(screen.getByRole("button", { name: "Change Review steps: model" }))
  const input = (await screen.findByLabelText("New value", { selector: "input" })) as HTMLInputElement
  fireEvent.change(input, { target: { value: "claude-opus" } })
  fireEvent.change(screen.getByLabelText("Why"), { target: { value: "stronger review" } })
  await act(async () => {
    fireEvent.click(screen.getByRole("button", { name: "Save" }))
  })
  expect(postSpy).toHaveBeenCalledWith("/api/p/shop/preferences", { key: "roles.review.model", value: "claude-opus", why: "stronger review" })
})

test("a rejected preference edit keeps the draft and describes only the rejected field", async () => {
  vi.spyOn(api, "get").mockImplementation(async (path: string) => {
    if (path === "/api/c/r-20261126-100000-aaaa/settings") return baseSettings as never
    if (path === "/api/p/shop/preferences") return basePrefs as never
    throw new Error(`unexpected GET ${path}`)
  })
  const message = "This budget is not available."
  vi.spyOn(api, "post").mockRejectedValue(new ApiError(422, "Could not save the setting.", { value: message }))
  mountSettings()
  const value = await screen.findByRole<HTMLInputElement>("spinbutton", { name: "Extra tries" })
  fireEvent.change(value, { target: { value: "5000" } })
  const why = screen.getByLabelText<HTMLInputElement>("Why")
  fireEvent.change(why, { target: { value: "More retries" } })
  fireEvent.click(screen.getByRole("button", { name: "Save" }))
  const alert = await screen.findByRole("alert")
  expect(alert.textContent).toBe(message)
  expect(value.getAttribute("aria-invalid")).toBe("true")
  expect(value.getAttribute("aria-describedby")?.split(" ")).toContain(alert.id)
  expect(why.getAttribute("aria-invalid")).toBeNull()
  expect([value.value, why.value]).toEqual(["5000", "More retries"])
  fireEvent.change(value, { target: { value: "6000" } })
  expect(screen.queryByRole("alert")).toBeNull()
})

test("a number setting steps with plus and minus, shows its unit and asks why before saving", async () => {
  const slots: PrefsPage = {
    ...basePrefs,
    fields: [
      { key: "capacity.agent_slots", file: ".t12/preferences.json", kind: "number", help: "agent sessions that run at once", enum: null as never, min: 1, max: 16, safety: false, required: false, value: "4", set: true },
      { key: "merge_policy.mode", file: ".t12/preferences.json", kind: "choice", help: "rules: a rule match waits", enum: ["rules", "auto"], min: 0, max: 0, safety: true, required: false, value: '"rules"', set: true },
    ],
  }
  vi.spyOn(api, "get").mockImplementation(async (path: string) => {
    if (path === "/api/c/r-20261126-100000-aaaa/settings") return baseSettings as never
    if (path === "/api/p/shop/preferences") return slots as never
    throw new Error(`unexpected GET ${path}`)
  })
  const postSpy = vi.spyOn(api, "post").mockResolvedValue({} as never)
  mountSettings()

  const input = await screen.findByRole<HTMLInputElement>("spinbutton", { name: "Agents at once" })
  expect(input.value).toBe("4")
  expect(screen.getByText("at once")).toBeTruthy()
  expect(screen.queryByLabelText("Why")).toBeNull()

  fireEvent.click(screen.getByRole("button", { name: "Increase Agents at once" }))
  fireEvent.click(screen.getByRole("button", { name: "Increase Agents at once" }))
  fireEvent.click(screen.getByRole("button", { name: "Decrease Agents at once" }))
  expect(input.value).toBe("5")
  const why = screen.getByLabelText("Why")
  expect(postSpy).not.toHaveBeenCalled()
  expect(screen.queryByText("An Admin approves a change first", { selector: "p" })).toBeNull()
  fireEvent.change(why, { target: { value: "more parallel lanes" } })
  await act(async () => {
    fireEvent.click(screen.getByRole("button", { name: "Save" }))
  })
  expect(postSpy).toHaveBeenCalledWith("/api/p/shop/preferences", { key: "capacity.agent_slots", value: "5", why: "more parallel lanes" })

  fireEvent.click(screen.getByRole("button", { name: "Auto" }))
  expect(screen.getByText("An Admin approves a change first", { selector: "p" })).toBeTruthy()
  expect(screen.getAllByLabelText("Why")).toHaveLength(1)
})

test("the number stepper stops at the limits", async () => {
  const tries: PrefsPage = {
    ...basePrefs,
    fields: [{ key: "capacity.agent_slots", file: ".t12/preferences.json", kind: "number", help: "agent sessions", enum: null as never, min: 1, max: 16, safety: false, required: false, value: "16", set: false }],
  }
  vi.spyOn(api, "get").mockImplementation(async (path: string) => {
    if (path === "/api/c/r-20261126-100000-aaaa/settings") return baseSettings as never
    if (path === "/api/p/shop/preferences") return tries as never
    throw new Error(`unexpected GET ${path}`)
  })
  mountSettings()
  const more = await screen.findByRole<HTMLButtonElement>("button", { name: "Increase Agents at once" })
  expect(more.disabled).toBe(true)
  expect(screen.getByRole<HTMLButtonElement>("button", { name: "Decrease Agents at once" }).disabled).toBe(false)
})

test("a number draft that is empty, fractional or out of range asks nothing and cannot be saved", async () => {
  const slots: PrefsPage = {
    ...basePrefs,
    fields: [{ key: "capacity.agent_slots", file: ".t12/preferences.json", kind: "number", help: "agent sessions", enum: null as never, min: 1, max: 16, safety: false, required: false, value: "4", set: true }],
  }
  vi.spyOn(api, "get").mockImplementation(async (path: string) => {
    if (path === "/api/c/r-20261126-100000-aaaa/settings") return baseSettings as never
    if (path === "/api/p/shop/preferences") return slots as never
    throw new Error(`unexpected GET ${path}`)
  })
  mountSettings()
  const input = await screen.findByRole<HTMLInputElement>("spinbutton", { name: "Agents at once" })

  for (const bad of ["", "4.5", "17", "0"]) {
    fireEvent.change(input, { target: { value: bad } })
    expect(screen.queryByLabelText("Why"), bad).toBeNull()
    expect(screen.queryByRole("button", { name: "Save" }), bad).toBeNull()
    expect(input.getAttribute("aria-invalid"), bad).toBe("true")
  }

  fireEvent.change(input, { target: { value: "6" } })
  expect(screen.getByLabelText("Why")).toBeTruthy()
  expect(screen.getByRole("button", { name: "Save" })).toBeTruthy()
  expect(input.getAttribute("aria-invalid")).toBeNull()
})

test("Customised only counts and keeps only what the editable file sets, not every set field of the repository", async () => {
  let state: PrefsPage = {
    ...basePrefs,
    detailed: true,
    fields: [
      { key: "capacity.agent_slots", file: ".t12/preferences.json", kind: "number", help: "agent sessions", enum: null as never, min: 1, max: 16, safety: false, required: false, value: "4", set: true },
      { key: "repository", file: ".t12/config.json", kind: "text", help: "where the code lives", enum: null as never, min: 0, max: 0, safety: false, required: false, value: '"acme/shop"', set: true },
    ],
  }
  vi.spyOn(api, "get").mockImplementation(async (path: string) => {
    if (path.startsWith("/api/c/r-20261126-100000-aaaa/settings")) return { ...baseSettings, detailed: true } as never
    if (path.startsWith("/api/p/shop/preferences")) return state as never
    throw new Error(`unexpected GET ${path}`)
  })
  vi.spyOn(api, "post").mockImplementation(async () => {
    state = { ...state, fields: state.fields.map((f) => ({ ...f, set: false })) }
    return {} as never
  })
  mountSettings("/c/r-20261126-100000-aaaa/settings/preferences?view=detailed")

  expect(await screen.findByText("GitHub repository")).toBeTruthy()
  const chip = screen.getByRole("button", { name: /Customised only/ })
  expect(chip.textContent).toContain("1")
  fireEvent.click(chip)
  expect(screen.getByRole("spinbutton", { name: "Agents at once" })).toBeTruthy()
  expect(screen.queryByText("GitHub repository")).toBeNull()

  fireEvent.change(screen.getByRole("spinbutton", { name: "Agents at once" }), { target: { value: "5" } })
  fireEvent.change(screen.getByLabelText("Why"), { target: { value: "reset" } })
  await act(async () => {
    fireEvent.click(screen.getByRole("button", { name: "Save" }))
  })
  expect(await screen.findByText("Nothing is customised yet")).toBeTruthy()
  expect(screen.queryByText("GitHub repository")).toBeNull()
})

test("searching for one step still shows the model it inherits from Every step", async () => {
  const field = (key: string, value: string, set: boolean, kind = "number", extra: Partial<PrefsPage["fields"][number]> = {}) => ({
    key,
    file: ".t12/preferences.json",
    kind,
    help: "what it does",
    enum: null as never,
    min: 1,
    max: 16,
    safety: false,
    required: false,
    value,
    set,
    ...extra,
  })
  const roles: PrefsPage = {
    ...basePrefs,
    fields: [
      field("roles.default.model", '"gpt-5"', true, "text", { min: 0, max: 0 }),
      field("roles.review.model", "", false, "text", { min: 0, max: 0 }),
      field("capacity.agent_slots", "4", true),
      field("capacity.check_slots", "8", false),
      field("budgets.fix_attempts_per_lane", "3", false),
      field("context.max_issue_inputs", "5", false),
      field("qc.unit_timeout_s", "60", false, "number", { min: 0, max: 600 }),
    ],
  }
  vi.spyOn(api, "get").mockImplementation(async (path: string) => {
    if (path === "/api/c/r-20261126-100000-aaaa/settings") return baseSettings as never
    if (path === "/api/p/shop/preferences") return roles as never
    throw new Error(`unexpected GET ${path}`)
  })
  mountSettings()

  fireEvent.change(await screen.findByRole("searchbox", { name: "Search preferences" }), { target: { value: "review" } })
  expect(screen.queryByRole("spinbutton", { name: "Agents at once" })).toBeNull()
  expect(screen.getByRole("button", { name: "Change Review steps: model" }).textContent).toBe("gpt-5")
})

test("Customised only hides the settings left at their default, and the search finds a setting by its words", async () => {
  const field = (key: string, value: string, set: boolean, kind = "number", extra: Partial<PrefsPage["fields"][number]> = {}) => ({
    key,
    file: ".t12/preferences.json",
    kind,
    help: "what it does",
    enum: null as never,
    min: 1,
    max: 16,
    safety: false,
    required: false,
    value,
    set,
    ...extra,
  })
  const many: PrefsPage = {
    ...basePrefs,
    fields: [
      field("capacity.agent_slots", "4", true),
      field("capacity.check_slots", "8", false),
      field("budgets.fix_attempts_per_lane", "3", false),
      field("context.max_issue_inputs", "5", false),
      field("budgets.retry_tokens_per_task", "2", true, "number", { min: 0, max: 5 }),
      field("qc.unit_timeout_s", "60", false, "number", { min: 0, max: 600 }),
      field("tools.docs", '"context7"', false, "choice", { enum: ["context7", "off"] }),
    ],
  }
  vi.spyOn(api, "get").mockImplementation(async (path: string) => {
    if (path === "/api/c/r-20261126-100000-aaaa/settings") return baseSettings as never
    if (path === "/api/p/shop/preferences") return many as never
    throw new Error(`unexpected GET ${path}`)
  })
  mountSettings()

  expect(await screen.findByRole("spinbutton", { name: "Checks at once" })).toBeTruthy()
  expect(screen.getAllByRole("img", { name: "Changed from the default" })).toHaveLength(2)

  fireEvent.click(screen.getByRole("button", { name: /Customised only/ }))
  expect(screen.getByRole("spinbutton", { name: "Agents at once" })).toBeTruthy()
  expect(screen.getByRole("group", { name: "Extra tries" })).toBeTruthy()
  expect(screen.queryByRole("spinbutton", { name: "Checks at once" })).toBeNull()
  expect(screen.queryByRole("group", { name: "Library docs lookup" })).toBeNull()
  expect(screen.queryByRole("heading", { name: "Waiting and pauses" })).toBeNull()

  fireEvent.click(screen.getByRole("button", { name: "All" }))
  fireEvent.change(screen.getByRole("searchbox", { name: "Search preferences" }), { target: { value: "unit test" } })
  expect(screen.getByRole("spinbutton", { name: "Unit test limit" })).toBeTruthy()
  expect(screen.queryByRole("spinbutton", { name: "Agents at once" })).toBeNull()

  fireEvent.change(screen.getByRole("searchbox", { name: "Search preferences" }), { target: { value: "zzz" } })
  expect(screen.getByText("No setting matches “zzz”")).toBeTruthy()
  fireEvent.click(screen.getByRole("button", { name: "Show all" }))
  expect(screen.getByRole("spinbutton", { name: "Agents at once" })).toBeTruthy()
})

test("Danger zone delete button respects canDelete, busy, and delivered states", async () => {
  const cases = [
    { name: "disabled without canDelete", patch: { canDelete: false }, disabled: true },
    { name: "disabled while busy", patch: { canDelete: true, busy: true }, disabled: true },
    { name: "disabled when delivered", patch: { canDelete: true, delivered: true }, disabled: true },
    { name: "enabled when deletable", patch: { canDelete: true, busy: false, delivered: false }, disabled: false },
  ]
  for (const tc of cases) {
    vi.spyOn(api, "get").mockResolvedValue({ ...baseSettings, ...tc.patch } as never)
    const { unmount } = mountSettings("/c/r-20261126-100000-aaaa/settings/general")
    await screen.findByRole("heading", { name: "Conversation" })
    const btn = screen.getByRole("button", { name: "Delete conversation" })
    const isDisabled = btn.hasAttribute("disabled") || btn.getAttribute("aria-disabled") === "true"
    expect(isDisabled, tc.name).toBe(tc.disabled)
    unmount()
  }
})
