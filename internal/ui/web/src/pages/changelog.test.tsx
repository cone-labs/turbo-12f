import { cleanup, render, renderHook, screen } from "@testing-library/react"
import { MemoryRouter } from "react-router"
import { afterEach, beforeEach, expect, test, vi } from "vite-plus/test"

import { api } from "@/api/client"
import type { ChangelogPage, Session } from "@/api/types"
import { getSeenVersion, useUnseenRelease } from "@/lib/changelog"
import { resetAppStore } from "@/lib/store"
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
  resetAppStore(signedInUser)
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  window.localStorage.clear()
})

test("ChangelogPageView renders version header, highlighted latest release, dates, and marks release seen", async () => {
  vi.spyOn(api, "get").mockResolvedValue(sampleChangelog)

  const unseenBefore = renderHook(() => useUnseenRelease(signedInUser.email, signedInUser.releaseVersion))
  expect(unseenBefore.result.current).toBe(true)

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

  await vi.waitFor(() => {
    expect(getSeenVersion("alex@local.test")).toBe("0.3.1")
    expect(unseenBefore.result.current).toBe(false)
  })

  // A subsequent release becomes unseen again.
  const nextRelease = renderHook(() => useUnseenRelease(signedInUser.email, "0.3.2"))
  expect(nextRelease.result.current).toBe(true)
})
