import { Check } from "@phosphor-icons/react"

import { cn } from "@/lib/utils"

const rows = ["w-4/5", "w-3/5", "w-2/3"]

export function MotionPreview({ style }: { style: Record<string, string> }) {
  const move = cn("feel-move", `feel-${style.move ?? "none"}`)
  return (
    <span aria-hidden className="bg-muted/35 grid min-h-44 w-full place-items-center overflow-hidden rounded-xl border p-4 fit:min-h-28 fit:p-3 fit:@5xl:min-h-44 short:fit:min-h-24">
      {style.scene === "menu" && (
        <span className="grid w-48 gap-2">
          <span className="bg-primary text-primary-foreground w-fit rounded-md px-3.5 py-1.5 text-sm">Menu</span>
          <span className={cn("bg-card grid gap-2 rounded-lg border p-3 shadow-sm", move)}>
            {rows.map((w) => (
              <span key={w} className={cn("bg-muted h-2.5 rounded-full", w)} />
            ))}
          </span>
        </span>
      )}
      {style.scene === "row" && (
        <span className="grid w-48 gap-2">
          <span className={cn("bg-primary/15 border-primary/40 h-8 rounded-md border", move)} />
          <span className="bg-muted h-8 rounded-md" />
          <span className="bg-muted h-8 rounded-md" />
        </span>
      )}
      {style.scene === "press" && <span className={cn("bg-primary text-primary-foreground rounded-lg px-7 py-3 text-lg", move)}>Order</span>}
      {style.scene === "done" && (
        <span className={cn("bg-primary text-primary-foreground grid size-16 place-items-center rounded-full", move)}>
          <Check weight="bold" className="size-8" />
        </span>
      )}
    </span>
  )
}
