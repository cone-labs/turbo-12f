import { Check } from "@phosphor-icons/react"

import { cn } from "@/lib/utils"

const rows = ["w-4/5", "w-3/5", "w-2/3"]

/**
 * A tiny scene that moves the way its option says, on the product's own springs. It plays a few times when the round
 * appears, then rests. It is decorative: the title and hint under it say the same in words, and Replay plays it again.
 */
export function MotionPreview({ style }: { style: Record<string, string> }) {
  const move = cn("feel-move", `feel-${style.move ?? "none"}`)
  return (
    <span aria-hidden className="bg-muted/35 grid h-28 w-full place-items-center overflow-hidden rounded-xl border">
      {style.scene === "menu" && (
        <span className="grid w-32 gap-1.5">
          <span className="bg-primary text-primary-foreground w-fit rounded-md px-2.5 py-1 text-xs">Menu</span>
          <span className={cn("bg-card grid gap-1 rounded-lg border p-2 shadow-sm", move)}>
            {rows.map((w) => (
              <span key={w} className={cn("bg-muted h-1.5 rounded-full", w)} />
            ))}
          </span>
        </span>
      )}
      {style.scene === "row" && (
        <span className="grid w-32 gap-1.5">
          <span className={cn("bg-primary/15 border-primary/40 h-5 rounded-md border", move)} />
          <span className="bg-muted h-5 rounded-md" />
          <span className="bg-muted h-5 rounded-md" />
        </span>
      )}
      {style.scene === "press" && <span className={cn("bg-primary text-primary-foreground rounded-md px-4 py-1.5 text-sm", move)}>Order</span>}
      {style.scene === "done" && (
        <span className={cn("bg-primary text-primary-foreground grid size-10 place-items-center rounded-full", move)}>
          <Check weight="bold" className="size-5" />
        </span>
      )}
    </span>
  )
}
