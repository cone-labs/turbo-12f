import { Check } from "@phosphor-icons/react"
import { useState } from "react"

import { cn } from "@/lib/utils"

export type TrackStep = { id: string; title: string; problem?: boolean }

export function StepsTrack({ label, steps, current, onSelect }: { label: string; steps: TrackStep[]; current: number; onSelect: (index: number) => void }) {
  const [seen, setSeen] = useState(current)
  const [moved, setMoved] = useState(false)
  if (seen !== current) {
    setSeen(current)
    setMoved(true)
  }
  const crowded = steps.length > 3
  return (
    <nav aria-label={label}>
      <ol className="flex gap-2">
        {steps.map((s, i) => {
          const here = i === current
          return (
            <li key={s.id} className="min-w-0 flex-1">
              <button
                type="button"
                aria-current={here ? "step" : undefined}
                onClick={() => onSelect(i)}
                className="group block w-full rounded-md pb-1 text-start outline-none"
              >
                <span
                  key={i < current ? "done" : here ? "here" : "todo"}
                  aria-hidden
                  className={cn(
                    "block h-1 rounded-full",
                    i < current ? "racing-line" : here ? "bg-primary" : "track-dots",
                    moved && i < current && "origin-left transition-[scale] duration-(--motion-duration-move) ease-(--motion-ease-out) motion-safe:starting:[scale:0_1]",
                  )}
                />
                <span
                  className={cn(
                    "mt-2 flex items-center gap-1.5 text-xs transition-colors",
                    here ? "text-foreground font-semibold" : s.problem ? "text-danger font-medium" : "text-muted-foreground group-hover:text-foreground",
                  )}
                >
                  {i < current && !s.problem ? <Check className="text-primary size-3 shrink-0" weight="bold" aria-hidden /> : <span className="tabular-nums">{i + 1}</span>}
                  <span className={cn("truncate", crowded && !here && "max-sm:sr-only")}>{s.title}</span>
                  {s.problem && !here && <span className="sr-only"> needs fixing</span>}
                </span>
              </button>
            </li>
          )
        })}
      </ol>
    </nav>
  )
}
