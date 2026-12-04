import { act, cleanup, fireEvent, render, screen } from "@testing-library/react"
import { MemoryRouter } from "react-router"
import { afterEach, beforeEach, expect, test, vi } from "vite-plus/test"

import { api } from "@/api/client"
import type { ChangelogPage, Session } from "@/api/types"
import { WhatsNewDialog } from "@/components/whats-new-dialog"
import { getSeenVersion } from "@/lib/changelog"
import { ChangelogPageView } from "@/pages/changelog"

const sampleChangelog: ChangelogPage = {
  version: "0.3.1",
  build: "6b3383c",
  releases: [
    {
      version: "0.3.1",
      date: "2026-12-04",
      title: "Ask why, visibility rules, and team permissions",
      summary: "Hotfix release resolving cloud Ask why and visibility controls.",
      changes: ["Added a cheap-model selector to Ask why.", "Opened Usage to all signed-in team members."],
    },
    {
      version: "0.3.0",
      date: "2026-12-03",
      title: "Team workspaces, roles, and cloud factory",
      changes: ["Introduced team roles and per-team workspaces."],
    },
  ],
}

const signedInUser: Extract<Session, { signedIn: true }> = {
  signedIn: true,
  mail: false,
  email: "alex@local.test",
  operator: false,
  hasPassword: true,
  csrf: "csrf-token",
  releaseVersion: "0.3.1",
}

beforeEach(() => {
  window.localStorage.clear()
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  window.localStorage.clear()
})

test("ChangelogPageView renders version header, highlighted latest release, dates, and changes", async () => {
  vi.spyOn(api, "get").mockResolvedValue(sampleChangelog)

  render(
    <MemoryRouter initialEntries={["/changelog"]}>
      <ChangelogPageView />
    </MemoryRouter>,
  )

  expect(await screen.findByText("v0.3.1 · 6b3383c")).toBeTruthy()
  expect(screen.getByText("Latest")).toBeTruthy()
  expect(screen.getByText("Ask why, visibility rules, and team permissions")).toBeTruthy()
  expect(screen.getByText("Added a cheap-model selector to Ask why.")).toBeTruthy()
  expect(screen.getByText("Dec 4, 2026")).toBeTruthy()
  expect(screen.getByText("Team workspaces, roles, and cloud factory")).toBeTruthy()
})

test("WhatsNewDialog opens automatically on first visit for a new release, remembers dismissal, and re-opens on next release", async () => {
  const getSpy = vi.spyOn(api, "get").mockResolvedValue(sampleChangelog)

  const first = render(
    <MemoryRouter initialEntries={["/projects"]}>
      <WhatsNewDialog user={signedInUser} />
    </MemoryRouter>,
  )

  expect(await screen.findByText("New in v0.3.1")).toBeTruthy()
  expect(screen.getByText("Ask why, visibility rules, and team permissions")).toBeTruthy()
  expect(screen.getByText("Added a cheap-model selector to Ask why.")).toBeTruthy()

  await act(async () => {
    fireEvent.click(screen.getByRole("button", { name: "Got it" }))
  })
  expect(getSeenVersion("alex@local.test")).toBe("0.3.1")
  first.unmount()

  // Second visit on the same version stays closed and does not fetch.
  getSpy.mockClear()
  const second = render(
    <MemoryRouter initialEntries={["/projects"]}>
      <WhatsNewDialog user={signedInUser} />
    </MemoryRouter>,
  )
  expect(screen.queryByText("New in v0.3.1")).toBeNull()
  expect(getSpy).not.toHaveBeenCalled()
  second.unmount()

  // Next release (0.3.2) automatically opens again.
  getSpy.mockResolvedValue({
    version: "0.3.2",
    releases: [{ version: "0.3.2", date: "2026-12-05", title: "Next release", changes: ["Faster builds."] }],
  })
  render(
    <MemoryRouter initialEntries={["/projects"]}>
      <WhatsNewDialog user={{ ...signedInUser, releaseVersion: "0.3.2" }} />
    </MemoryRouter>,
  )
  expect(await screen.findByText("New in v0.3.2")).toBeTruthy()
  expect(screen.getByText("Faster builds.")).toBeTruthy()
})
