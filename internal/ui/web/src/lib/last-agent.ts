import type { Agent } from "@/api/types"

/** The agent a person last started a conversation with, kept in this browser so the next one begins there. */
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

/**
 * The last agent, if it still runs here: its harness is offered and connected and its model is one the factory lists
 * (an Operator may also have typed a model of their own). A model since removed from the list never comes back.
 */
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
