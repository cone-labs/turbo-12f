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
      <ol className="flex gap-2 lg:flex-col lg:gap-0">
        {steps.map((s, i) => {
          const here = i === current
          const done = i < current
          return (
            <li key={s.id} className="min-w-0 flex-1 lg:flex-none">
              <button
                type="button"
                aria-current={here ? "step" : undefined}
                onClick={() => onSelect(i)}
                className={cn(
                  "group block w-full rounded-md pb-1 text-start outline-none lg:rounded-none lg:border-s-2 lg:py-1.5 lg:ps-3",
                  "focus-visible:outline-ring focus-visible:outline-2 focus-visible:outline-offset-2 lg:focus-visible:outline-offset-[-2px]",
                  done || here ? "lg:border-primary" : "lg:border-border",
                )}
              >
                <span
                  key={done ? "done" : here ? "here" : "todo"}
                  aria-hidden
                  className={cn(
                    "block h-1 rounded-full lg:hidden",
                    done ? "racing-line" : here ? "bg-primary" : "track-dots",
                    moved && done && "origin-left transition-[scale] spring-spatial-default motion-safe:starting:[scale:0_1]",
                  )}
                />
                <span
                  className={cn(
                    "mt-2 flex items-center gap-1.5 text-xs transition-colors lg:mt-0 lg:text-sm",
                    here ? "text-foreground font-semibold" : s.problem ? "text-danger font-medium" : "text-muted-foreground group-hover:text-foreground",
                  )}
                >
                  {done && !s.problem ? <Check className="text-primary size-3 shrink-0" weight="bold" aria-hidden /> : <span className="tabular-nums">{i + 1}</span>}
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
