import { expect, test } from "vite-plus/test"

import { stageChange, unstageChange, type PendingChange } from "@/lib/pending-changes"

test("staging the same decision again replaces its change in place, so the list keeps one entry per decision", () => {
  let list: PendingChange[] = []
  list = stageChange(list, { decision: "db", to: "PostgreSQL" }, "SQLite")
  list = stageChange(list, { decision: "auth", to: " Passkeys " }, "Passwords")
  list = stageChange(list, { decision: "db", to: "MySQL" }, "SQLite")
  expect(list).toEqual([
    { decision: "db", to: "MySQL" },
    { decision: "auth", to: "Passkeys" },
  ])
})

test("a blank change or one back to the current choice unstages the decision", () => {
  const list: PendingChange[] = [
    { decision: "db", to: "PostgreSQL" },
    { decision: "auth", to: "Passkeys" },
  ]
  expect(stageChange(list, { decision: "db", to: "  " }, "SQLite")).toEqual([{ decision: "auth", to: "Passkeys" }])
  expect(stageChange(list, { decision: "auth", to: "Passwords " }, "Passwords")).toEqual([{ decision: "db", to: "PostgreSQL" }])
  expect(stageChange([], { decision: "db", to: "SQLite" }, "SQLite")).toEqual([])
})

test("undo drops only that decision's change", () => {
  const list: PendingChange[] = [
    { decision: "db", to: "PostgreSQL" },
    { decision: "auth", to: "Passkeys" },
  ]
  expect(unstageChange(list, "db")).toEqual([{ decision: "auth", to: "Passkeys" }])
})
