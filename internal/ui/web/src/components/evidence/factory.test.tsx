import { act, cleanup, render, screen, within } from "@testing-library/react"
import { MemoryRouter } from "react-router"
import { afterEach, beforeEach, expect, test, vi } from "vite-plus/test"

import { api } from "@/api/client"
import type { FlowGraphPage, ProgressPage } from "@/api/types"
import { FactoryView } from "@/components/evidence/factory"

class MockEventSource {
  static latest: MockEventSource | null = null
  onopen: ((ev: Event) => void) | null = null
  onerror: ((ev: Event) => void) | null = null
  listeners = new Map<string, ((ev: MessageEvent) => void)[]>()

  constructor() {
    MockEventSource.latest = this
  }

  addEventListener(type: string, fn: EventListenerOrEventListenerObject) {
    if (typeof fn !== "function") return
    this.listeners.set(type, [...(this.listeners.get(type) ?? []), fn as (ev: MessageEvent) => void])
  }

  emitGraph(payload: FlowGraphPage) {
    const ev = new MessageEvent("graph", { data: JSON.stringify(payload) })
    for (const fn of this.listeners.get("graph") ?? []) fn(ev)
  }

  close() {}
}

class MockResizeObserver {
  observe() {}
  unobserve() {}
  disconnect() {}
}

const progress = {
  steps: [],
  lanes: [],
  spend: { seconds: 0, usd: 0 },
  roles: [],
  models: [],
  busy: false,
  building: false,
} as unknown as ProgressPage

const graph = {
  id: "r1",
  detailed: true,
  title: "Basket",
  job: "run",
  working: false,
  paused: null,
  stopped: null,
  lastSeq: 1,
  active: false,
  steps: ["analyze", "engineer"],
  pre: [{ id: "human", role: "human", label: "Request", status: "done", detail: "Confirmed", seconds: 0, usd: 0, tokens: 0 }],
  lanes: [
    {
      id: "t1",
      title: "Basket page",
      type: "feature",
      state: "Being built",
      reason: "",
      merged: false,
      dependsOn: [],
      splitInto: [],
      steps: ["analyze", "engineer"].map((id) => ({
        id,
        role: id,
        status: id === "analyze" ? "done" : "pending",
        attempts: id === "analyze" ? 1 : 0,
        done: [],
        notDone: [],
        findings: [],
        findingCount: 0,
        seconds: 0,
        usd: 0,
        tokens: 0,
        started: 0,
        ended: 0,
      })),
      rework: [],
      cost: { tokens: 0, usd: 0, seconds: 0 },
    },
  ],
  post: [],
} as unknown as FlowGraphPage

beforeEach(() => {
  vi.stubGlobal("ResizeObserver", MockResizeObserver)
  vi.stubGlobal("EventSource", MockEventSource)
  vi.spyOn(api, "get").mockResolvedValue({ spans: [] } as never)
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

test("the detailed Factory page shows the same map as the Overview, loading first and then the round step blocks and the status legend", async () => {
  render(
    <MemoryRouter>
      <FactoryView conversation="r1" detailed data={{ progress, trace: null }} active="" onSeqAdvance={() => {}} />
    </MemoryRouter>,
  )
  const section = screen.getByRole("heading", { name: "Pipeline map" }).closest("section")!
  expect(within(section).getByRole("status", { name: "Loading live pipeline" }).getAttribute("aria-busy")).toBe("true")

  await act(async () => {
    MockEventSource.latest?.emitGraph(graph)
  })
  expect(within(section).queryByRole("status", { name: "Loading live pipeline" })).toBeNull()
  expect(within(section).getByRole("region", { name: "Live factory pipeline diagram" })).toBeTruthy()
  expect(within(section).getByRole("button", { name: "Plan: done" })).toBeTruthy()
  expect(within(section).getByRole("button", { name: "Build: not reached" })).toBeTruthy()
  expect(within(section).getByRole("button", { name: "Zoom in" })).toBeTruthy()
  expect(within(section).getByText("Stopped")).toBeTruthy()
})

test("the simple Factory page leaves the map to the Overview", () => {
  render(
    <MemoryRouter>
      <FactoryView conversation="r1" detailed={false} data={{ progress, trace: null }} active="" onSeqAdvance={() => {}} />
    </MemoryRouter>,
  )
  expect(screen.queryByRole("heading", { name: "Pipeline map" })).toBeNull()
})
