import { formatModelName, harnessLabel } from "@/components/agent-tile"
import { formatReasoning } from "@/lib/reasoning"

export function modelLabel(m: { harness: string; model: string; thinking: string }): string {
  const name = m.model ? formatModelName(m.model) : harnessLabel(m.harness) ? `${harnessLabel(m.harness)} default` : "Default model"
  return m.thinking ? `${name} (${formatReasoning(m.thinking)})` : name
}
