import type { ContextMode } from "@/api/types"

export type { ContextMode }

export const CONTEXT_MODES: readonly { value: ContextMode; label: string; description: string }[] = [
  { value: "daily", label: "Daily user", description: "Quick questions about features and screens." },
  { value: "technical", label: "Technical user", description: "Architecture, stack, performance and scale, with numbers." },
  { value: "business", label: "Business user", description: "Goals, KPIs, stakeholders, data and rollout." },
]

export const DEFAULT_CONTEXT_MODE: ContextMode = "daily"

export function contextModeOf(value: string | null | undefined): ContextMode {
  return CONTEXT_MODES.find((m) => m.value === value)?.value ?? DEFAULT_CONTEXT_MODE
}
