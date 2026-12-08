import { useEffect, useRef, type ReactNode } from "react"

import { cn } from "@/lib/utils"

export function BubbleDrawer({
  slot,
  phase,
  focusOnMount,
  className,
  children,
}: {
  slot: string
  phase: "in" | "idle" | "out"
  focusOnMount: boolean
  className?: string
  children: ReactNode
}) {
  const ref = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (focusOnMount) ref.current?.focus()
  }, [focusOnMount])
  return (
    <div
      ref={ref}
      tabIndex={-1}
      data-slot={slot}
      data-phase={phase}
      className={cn(
        // design-check: allow the spring is chosen by phase on the next line
        "bg-card flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border outline-none transition-[opacity,translate] starting:opacity-0 motion-safe:starting:[translate:2rem_0]",
        phase === "out" ? "spring-spatial-fast opacity-0 motion-safe:translate-x-8 pointer-events-none" : "spring-spatial-default",
        className,
      )}
    >
      {children}
    </div>
  )
}
