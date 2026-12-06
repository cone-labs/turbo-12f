import { UserCircle } from "@phosphor-icons/react"

import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/optics/select"
import { Tip } from "@/components/optics/tooltip"
import { CONTEXT_MODES, contextModeOf, type ContextMode } from "@/lib/context-mode"
import { cn } from "@/lib/utils"

const items = CONTEXT_MODES.map((m) => ({ value: m.value, label: m.label }))

export const CONTEXT_MODE_LOCKED = "The plan is confirmed, so who you are stays as it was."

// ContextModeSelect picks who is talking to the factory (daily, technical or business user). One control for every chat box.
export function ContextModeSelect({
  value,
  onChange,
  disabled = false,
  lockedReason,
  inline = false,
}: {
  value: ContextMode
  onChange: (next: ContextMode) => void
  disabled?: boolean
  lockedReason?: string
  inline?: boolean
}) {
  // A confirmed plan locks the mode as read-only, not disabled: the trigger keeps focus, so keyboard users reach the
  // tooltip that says why.
  const trigger = (
    <SelectTrigger
      aria-label="Who you are"
      size="sm"
      className={cn(
        "gap-1.5",
        inline && "text-muted-foreground hover:text-foreground hover:bg-muted/70 min-h-8 rounded-lg border-0 bg-transparent px-2 text-xs font-medium shadow-none dark:bg-transparent",
      )}
    >
      <UserCircle className="size-4 shrink-0" aria-hidden />
      <SelectValue />
    </SelectTrigger>
  )
  return (
    <Select value={value} onValueChange={(v) => onChange(contextModeOf(String(v)))} items={items} disabled={disabled} readOnly={Boolean(lockedReason)}>
      {lockedReason ? <Tip label={lockedReason}>{trigger}</Tip> : trigger}
      <SelectContent align="start" className="w-72 max-w-[calc(100vw-2rem)]">
        {CONTEXT_MODES.map((m) => (
          <SelectItem key={m.value} value={m.value} className="items-start py-1.5">
            <span className="block font-medium">{m.label}</span>
            <span className="text-muted-foreground block text-xs whitespace-normal">{m.description}</span>
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}
