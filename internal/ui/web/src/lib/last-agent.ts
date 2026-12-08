import type { Agent } from "@/api/types"

export type LastAgent = { harness: string; model: string; thinking: string }

const KEY = "t12.last-agent"

export function writeLastAgent(agent: LastAgent): void {
  try {
    window.localStorage.setItem(KEY, JSON.stringify(agent))
  } catch {
    // Private mode or a full store: the default stays the factory's.
  }
}

function readLastAgent(): LastAgent | null {
  try {
    const raw = window.localStorage.getItem(KEY)
    if (!raw) return null
    const v: unknown = JSON.parse(raw)
    if (!v || typeof v !== "object") return null
    const { harness, model, thinking } = v as Record<string, unknown>
    if (typeof harness !== "string" || typeof model !== "string" || typeof thinking !== "string") return null
    return { harness, model, thinking }
  } catch {
    return null
  }
}

export function usableLastAgent(agent: Agent, operator: boolean): LastAgent | null {
  const last = readLastAgent()
  if (!last || !agent.harnesses.includes(last.harness)) return null
  if (agent.availability && agent.availability[last.harness]?.connected === false) return null
  const listed = agent.models[last.harness]?.includes(last.model) ?? false
  const own = operator && last.model.trim() !== "" && !/\s/.test(last.model) && !last.model.startsWith("gemini-2.")
  if (!listed && !own) return null
  const levels = agent.thinkingLevels[last.harness] ?? []
  if (last.thinking !== "" && !levels.includes(last.thinking)) return { ...last, thinking: "" }
  return last
}
