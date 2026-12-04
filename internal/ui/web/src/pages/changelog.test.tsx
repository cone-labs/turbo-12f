import { render, screen } from "@testing-library/react"
import { MemoryRouter } from "react-router"
import { afterEach, expect, test, vi } from "vite-plus/test"

import { api } from "@/api/client"
import { ChangelogPageView } from "@/pages/changelog"

afterEach(() => {
  vi.restoreAllMocks()
})

test("ChangelogPageView renders version header, release dates, and changes for every signed-in user", async () => {
  vi.spyOn(api, "get").mockResolvedValue({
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
  })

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
