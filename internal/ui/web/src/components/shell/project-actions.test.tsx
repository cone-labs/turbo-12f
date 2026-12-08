import { cleanup, fireEvent, render, renderHook, screen } from "@testing-library/react"
import { MemoryRouter } from "react-router"
import { afterEach, expect, test, vi } from "vite-plus/test"

import { TooltipProvider } from "@/components/cone-labs/tooltip"
import { ProjectRowActions, useRowPerms } from "@/components/shell/project-actions"
import type { DraftEntry, ProjectEntry } from "@/components/shell/sidebar-model"
import type { ConversationActions } from "@/lib/conversation-actions"

afterEach(cleanup)

const conv = { id: "c-1", title: "T", now: "idle", updated: 1, running: false, pinned: false, needs: "", paused: false, canDelete: true }
const draft: DraftEntry = { kind: "draft", name: "one-page", conv, convs: [conv], archived: [], needs: 0 }
const project: ProjectEntry = { kind: "project", name: "acme", loose: false, convs: [], archived: [], needs: 0 }

function actionsMock(): ConversationActions {
  return { archive: vi.fn(async () => true), stop: vi.fn(), rename: vi.fn(), pin: vi.fn(), remove: vi.fn(async () => true), reload: vi.fn() } as unknown as ConversationActions
}

test("a draft row archives straight away and deletes only after the confirm step", () => {
  const actions = actionsMock()
  render(
    <MemoryRouter>
      <TooltipProvider>
        <ProjectRowActions entry={draft} perms={{ archive: true, remove: true }} actions={actions} />
      </TooltipProvider>
    </MemoryRouter>,
  )
  fireEvent.click(screen.getByRole("button", { name: "Archive one-page", hidden: true }))
  expect(actions.archive).toHaveBeenCalledWith("c-1", true)

  fireEvent.click(screen.getByRole("button", { name: "Delete one-page", hidden: true }))
  expect(actions.remove).not.toHaveBeenCalled()
  fireEvent.click(screen.getByRole("button", { name: "Delete" }))
  expect(actions.remove).toHaveBeenCalledWith("c-1", "")
})

test("only the actions the person may take are offered", () => {
  const actions = actionsMock()
  const draftPerms = renderHook(() => useRowPerms({ ...draft, conv: { ...conv, canDelete: false } }, actions)).result.current
  expect(draftPerms).toEqual({ archive: true, remove: false })
  expect(renderHook(() => useRowPerms(draft)).result.current).toEqual({ archive: false, remove: false })
  // Without a project role in the store, a project row offers neither action.
  expect(renderHook(() => useRowPerms(project, actions)).result.current).toEqual({ archive: false, remove: false })
})
