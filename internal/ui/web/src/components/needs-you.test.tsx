import { cleanup, render, screen } from "@testing-library/react"
import { afterEach, beforeEach, expect, test, vi } from "vite-plus/test"

import { api } from "@/api/client"
import type { Approval, Task } from "@/api/types"
import { NeedsYou, PartNeeds } from "@/components/needs-you"
import { resetAppStore } from "@/lib/store"
import { operatorUser, setupShellTestEnv, teardownShellTestEnv } from "@/lib/test-utils"

const part = (title: string): Task => ({ lane: title, title, state: "Waiting for your OK", reason: "", resumable: true })

const approval: Approval = {
  id: "a1",
  request: "r1",
  lane: "L1",
  role: "engineer",
  harness: "omp",
  command: "rm -rf build",
  cwd: "/work",
  asked_at: "2026-11-22T19:59:00Z",
  canDecide: true,
}

const props = {
  id: "r1",
  access: { editor: true, acceptor: true, run: true, signOff: true, manage: true },
  working: false,
  pending: false,
  paused: "",
  run: vi.fn(async () => true),
}

function Needs({ parts }: { parts: Task[] }) {
  return (
    <ul>
      <PartNeeds {...props} parts={parts} />
    </ul>
  )
}

const rowOf = (title: string) => screen.getByText(title).closest("li") as HTMLElement

beforeEach(() => {
  setupShellTestEnv("2026-11-22T20:00:00Z")
  vi.useRealTimers()
  resetAppStore(operatorUser)
  vi.spyOn(api, "get").mockImplementation(((path: string) => Promise.resolve(path.startsWith("/api/approvals") ? { pending: [approval] } : { questions: [] })) as typeof api.get)
})

afterEach(() => {
  cleanup()
  teardownShellTestEnv()
})

test("a part that is already waiting when the page opens is visible at once", () => {
  render(<Needs parts={[part("Menu filter")]} />)

  expect(rowOf("Menu filter").style.opacity).not.toBe("0")
})

test("a part that starts waiting while the page is open starts hidden and ends fully visible", async () => {
  const { rerender } = render(<Needs parts={[]} />)
  rerender(<Needs parts={[part("Menu filter")]} />)

  expect(rowOf("Menu filter").style.opacity).toBe("0")
  await vi.waitFor(() => expect(rowOf("Menu filter").style.opacity).toBe("1"), { timeout: 2000 })
})

test("a part that arrives while only commands are waiting also fades in", async () => {
  const lanes = (parts: Task[]) => <NeedsYou {...props} lanes={parts} />
  const { rerender } = render(lanes([]))
  await screen.findByText("Commands waiting for an OK")

  rerender(lanes([part("Menu filter")]))
  expect(rowOf("Menu filter").style.opacity).toBe("0")
  await vi.waitFor(() => expect(rowOf("Menu filter").style.opacity).toBe("1"), { timeout: 2000 })
})
