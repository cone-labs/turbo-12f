import { expect, test } from "vite-plus/test"

import { newContent, recordBaseline, shouldAutoOpen, tokenOf, type Baseline } from "@/components/conversation/rail-seen"

const offer = (id: "plan" | "mock", contentToken: string | null, dataIsCurrent = true) => ({ id, contentToken, dataIsCurrent })

test("what a panel offered when the page opened is never new", () => {
  const baseline: Baseline = new Map()
  recordBaseline(baseline, [offer("plan", "p1")])
  expect(newContent(baseline, [offer("plan", "p1")], {})).toBeNull()
})

test("a changed or newly arrived offer is new once, in panel order, unless it was already seen", () => {
  const baseline: Baseline = new Map()
  recordBaseline(baseline, [offer("plan", "p1")])
  expect(newContent(baseline, [offer("mock", "m1"), offer("plan", "p2")], {})).toBe("mock")
  expect(newContent(baseline, [offer("mock", "m1"), offer("plan", "p2")], {})).toBeNull()
  expect(newContent(baseline, [offer("plan", "p3")], { plan: "p3" })).toBeNull()
})

test("an offer that gains content while its data loads, or loses it, does not count", () => {
  const baseline: Baseline = new Map()
  recordBaseline(baseline, [offer("plan", null, false)])
  expect(newContent(baseline, [offer("plan", "p1")], {})).toBeNull()
  expect(newContent(baseline, [offer("plan", null)], {})).toBeNull()
  expect(newContent(baseline, [offer("plan", "p1")], {})).toBe("plan")
})

test("a text keeps its token and a different text gets another", () => {
  expect(tokenOf("The plan.")).toBe(tokenOf("The plan."))
  expect(tokenOf("The plan.")).not.toBe(tokenOf("The plan!"))
})

const clear = { arrived: "plan", roomBeside: true, otherDrawerShowing: false, openPanelHasNews: false, focusInDrawer: false, overlayShowing: false } as const

test("a panel opens by itself only when something arrived and nothing else holds the space or the user's attention", () => {
  expect(shouldAutoOpen(clear)).toBe(true)
  expect(shouldAutoOpen({ ...clear, arrived: null })).toBe(false)
  expect(shouldAutoOpen({ ...clear, roomBeside: false })).toBe(false)
  expect(shouldAutoOpen({ ...clear, otherDrawerShowing: true })).toBe(false)
  expect(shouldAutoOpen({ ...clear, openPanelHasNews: true })).toBe(false)
  expect(shouldAutoOpen({ ...clear, focusInDrawer: true })).toBe(false)
  expect(shouldAutoOpen({ ...clear, overlayShowing: true })).toBe(false)
})
