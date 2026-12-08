import { expect, test } from "vite-plus/test"

import type { ConnectionView } from "@/api/types"
import { aiProvider, guessProvider, providerHeld } from "@/lib/ai-providers"

const omp = (fields: string[]): ConnectionView => ({ kind: "omp", name: "Claude and GPT", connected: true, provides: fields.map((field) => ({ field, title: field })) })

test("a pasted key is told apart by how it looks", () => {
  expect(guessProvider("AIzaSyExample")?.id).toBe("gemini")
  expect(guessProvider("  sk-ant-api03-example")?.id).toBe("claude")
  expect(guessProvider("sk-proj-example")?.id).toBe("gpt")
  expect(guessProvider("not a key")).toBeNull()
  expect(guessProvider("   ")).toBeNull()
})

test("Claude and GPT are held by their own key, or by a sign-in file that holds both", () => {
  const claude = aiProvider("claude")
  const gpt = aiProvider("gpt")
  expect(providerHeld(claude, [omp(["anthropic_api_key"])])).toBe(true)
  expect(providerHeld(gpt, [omp(["anthropic_api_key"])])).toBe(false)
  expect(providerHeld(gpt, [omp(["auth_json"])])).toBe(true)
  expect(providerHeld(claude, [{ ...omp(["anthropic_api_key"]), connected: false }])).toBe(false)
  expect(providerHeld(aiProvider("gemini"), [{ kind: "agy", name: "Gemini", connected: true, provides: [{ field: "gcp_project", title: "Google Cloud project" }] }])).toBe(true)
})
