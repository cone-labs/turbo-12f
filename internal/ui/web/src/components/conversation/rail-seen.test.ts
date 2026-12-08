import { expect, test } from "vite-plus/test"

import { newContent, tokenOf, type Baseline } from "@/components/conversation/rail-seen"

const offer = (id: "plan" | "mock", fresh: string | null, ready = true) => ({ id, fresh, ready })

test("what a panel offered when the page opened is never new", () => {
  const baseline: Baseline = new Map()
  expect(newContent(baseline, [offer("plan", "p1")], {}, true)).toBeNull()
  expect(newContent(baseline, [offer("plan", "p1")], {}, false)).toBeNull()
})

test("a changed or newly arrived offer is new once, in panel order, unless it was already seen", () => {
  const baseline: Baseline = new Map()
  newContent(baseline, [offer("plan", "p1")], {}, true)
  expect(newContent(baseline, [offer("mock", "m1"), offer("plan", "p2")], {}, false)).toBe("mock")
  expect(newContent(baseline, [offer("mock", "m1"), offer("plan", "p2")], {}, false)).toBeNull()
  expect(newContent(baseline, [offer("plan", "p3")], { plan: "p3" }, false)).toBeNull()
})

test("an offer that gains content while its data loads, or loses it, does not count", () => {
  const baseline: Baseline = new Map()
  newContent(baseline, [offer("plan", null, false)], {}, true)
  expect(newContent(baseline, [offer("plan", "p1")], {}, false)).toBeNull()
  expect(newContent(baseline, [offer("plan", null)], {}, false)).toBeNull()
  expect(newContent(baseline, [offer("plan", "p1")], {}, false)).toBe("plan")
})

test("a text keeps its token and a different text gets another", () => {
  expect(tokenOf("The plan.")).toBe(tokenOf("The plan."))
  expect(tokenOf("The plan.")).not.toBe(tokenOf("The plan!"))
})
