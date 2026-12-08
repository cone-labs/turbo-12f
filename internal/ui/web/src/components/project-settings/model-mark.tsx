import { AI_ICONS } from "@/components/brand-icons"
import type { AiProviderId } from "@/lib/ai-providers"
import { cn } from "@/lib/utils"

const byModel: [RegExp, AiProviderId][] = [
  [/gemini/i, "gemini"],
  [/claude|opus|sonnet|haiku/i, "claude"],
  [/gpt|codex|openai|^o\d/i, "gpt"],
]

const byHarness: Record<string, AiProviderId> = { agy: "gemini", claude: "claude" }

export function BrandMark({ model = "", harness = "", className }: { model?: string; harness?: string; className?: string }) {
  const id = byModel.find(([re]) => re.test(model))?.[1] ?? byHarness[harness]
  if (!id) return null
  const Icon = AI_ICONS[id]
  return <Icon className={cn("size-4 shrink-0", className)} />
}
