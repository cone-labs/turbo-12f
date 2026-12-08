import { cleanup, render, screen } from "@testing-library/react"
import { afterEach, beforeEach, expect, test, vi } from "vite-plus/test"

import { api } from "@/api/client"
import type { Task } from "@/api/types"
import { PartNeeds } from "@/components/needs-you"
import { resetAppStore } from "@/lib/store"
import { operatorUser, setupShellTestEnv, teardownShellTestEnv } from "@/lib/test-utils"

const part = (title: string): Task => ({ lane: title, title, state: "Waiting for your OK", reason: "", resumable: true })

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

beforeEach(() => {
  setupShellTestEnv("2026-11-22T20:00:00Z")
  resetAppStore(operatorUser)
  vi.spyOn(api, "get").mockResolvedValue({ questions: [] })
})

afterEach(() => {
  cleanup()
  teardownShellTestEnv()
})

test("a part that is already waiting when the page opens is visible at once", () => {
  render(<Needs parts={[part("Menu filter")]} />)

  expect(screen.getByText("Menu filter").closest("li")?.style.opacity).not.toBe("0")
})

test("a part that starts waiting while the page is open fades in instead of popping in", () => {
  const { rerender } = render(<Needs parts={[]} />)
  rerender(<Needs parts={[part("Menu filter")]} />)

  expect(screen.getByText("Menu filter").closest("li")?.style.opacity).toBe("0")
})
