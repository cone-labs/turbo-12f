import { FlagCheckered } from "@phosphor-icons/react"

import { PageHeader } from "@/components/page"
import { Skeleton } from "@/components/cone-labs/skeleton"
import { cn } from "@/lib/utils"

export const boardGrid =
  "grid grid-cols-[repeat(4,minmax(16rem,82%))] snap-x snap-mandatory gap-x-4 gap-y-3 overflow-x-auto pb-2 @2xl/main:grid-cols-[repeat(4,minmax(16rem,46%))] @4xl/main:snap-none @4xl/main:grid-cols-4 @4xl/main:overflow-visible"

export function BoardTrack({ count, furthest }: { count: number; furthest: number }) {
  const last = count - 1
  return (
    <div aria-hidden data-board-track className="col-span-full grid grid-cols-subgrid items-center">
      {Array.from({ length: count }, (_, i) => {
        const reached = i <= furthest
        const driven = i < furthest || (i === last && furthest === last)
        return (
          <div key={i} className="relative h-5">
            <span className={cn("absolute top-1/2 inset-s-1.5 h-[3px] -translate-y-1/2", i === last ? "inset-e-7" : "-inset-e-4", driven ? "racing-line" : "track-dots h-1")} />
            <span className={cn("absolute top-1/2 inset-s-0 size-3 -translate-y-1/2 rounded-full", reached ? "bg-primary" : "bg-border")} />
            {i === last && <FlagCheckered className={cn("absolute top-1/2 inset-e-0 size-5 -translate-y-1/2", reached ? "text-foreground" : "text-muted-foreground/60")} weight={reached ? "fill" : "regular"} />}
          </div>
        )
      })}
    </div>
  )
}

export function BoardSkeleton({ project }: { project: string }) {
  return (
    <div aria-busy="true" aria-label="Loading board">
      <PageHeader title="Board" eyebrow={project} />
      <Skeleton className="mb-4 h-8 w-full max-w-md" />
      <div className={cn(boardGrid, "overflow-hidden")}>
        <Skeleton className="col-span-full h-5" />
        {Array.from({ length: 4 }, (_, i) => (
          <div key={i} className="flex min-w-0 flex-col gap-3">
            <Skeleton className="h-8 w-2/5" />
            <div className="bg-muted/40 space-y-2 rounded-xl p-2">
              <Skeleton className="h-32" />
              <Skeleton className="h-32" />
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}
