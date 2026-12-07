import { cn } from "@/lib/utils"
import { Tip } from "@/components/cone-labs/tooltip"

export function RowEdge({ active, needs }: { active: boolean; needs: boolean }) {
  if (!needs && !active) return null
  return <span aria-hidden className={cn("absolute inset-y-1.5 inset-s-0 w-[3px] rounded-full", needs ? "kerb" : "bg-primary")} />
}

export function NeedsCount({ count, label }: { count: number; label: string }) {
  return (
    <Tip label={`${count} ${label}`}>
      <span className="bg-primary/15 text-primary inline-flex h-[1.125rem] min-w-[1.125rem] shrink-0 items-center justify-center rounded-full px-1.5 text-xs leading-none font-semibold tabular-nums">
        {count}
        <span className="sr-only"> {label}</span>
      </span>
    </Tip>
  )
}

export function DraftMark({ className }: { className?: string }) {
  return <span className={cn("text-muted-foreground shrink-0 text-xs", className)}>Draft</span>
}
