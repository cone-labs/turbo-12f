import { beforeEach, expect, test } from "vite-plus/test"

import type { Agent } from "@/api/types"
import { usableLastAgent, writeLastAgent } from "@/lib/last-agent"

const agent: Agent = {
  harness: "agy",
  model: "gemini-4-neon",
  thinking: "medium",
  set: true,
  error: "",
  harnesses: ["agy", "omp"],
  models: { agy: ["gemini-4-neon", "gemini-4-hydrogen", "gemini-3.8-flash"], omp: ["anthropic/claude-sonnet-5-5"] },
  thinkingLevels: { agy: ["low", "medium", "high"], omp: ["off", "low", "high"] },
  availability: { agy: { connected: true, installed: true }, omp: { connected: false, installed: true } },
}

beforeEach(() => window.localStorage.clear())

test("the last agent comes back while its model is listed and its harness is connected", () => {
  writeLastAgent({ harness: "agy", model: "gemini-3.8-flash", thinking: "high" })
  expect(usableLastAgent(agent, false)).toEqual({ harness: "agy", model: "gemini-3.8-flash", thinking: "high" })
})

test("a model the factory stopped listing never comes back, whoever asks", () => {
  writeLastAgent({ harness: "agy", model: "gemini-2.5-pro", thinking: "high" })
  expect(usableLastAgent(agent, false)).toBeNull()
  expect(usableLastAgent(agent, true)).toBeNull()
})

test("an Operator's own model name is kept, a space in it is not", () => {
  writeLastAgent({ harness: "agy", model: "gemini-9-lab", thinking: "low" })
  expect(usableLastAgent(agent, true)?.model).toBe("gemini-9-lab")
  expect(usableLastAgent(agent, false)).toBeNull()
  writeLastAgent({ harness: "agy", model: "two words", thinking: "low" })
  expect(usableLastAgent(agent, true)).toBeNull()
})

test("an agent whose harness is not connected is not remembered, and an unknown reasoning level is dropped", () => {
  writeLastAgent({ harness: "omp", model: "anthropic/claude-sonnet-5-5", thinking: "off" })
  expect(usableLastAgent(agent, true)).toBeNull()
  writeLastAgent({ harness: "agy", model: "gemini-4-neon", thinking: "max" })
  expect(usableLastAgent(agent, true)?.thinking).toBe("")
})

test("nothing stored, or a broken value, is no last agent", () => {
  expect(usableLastAgent(agent, true)).toBeNull()
  window.localStorage.setItem("t12.last-agent", "{not json")
  expect(usableLastAgent(agent, true)).toBeNull()
})
