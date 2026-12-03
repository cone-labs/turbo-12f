import { CheckCircle, CircleNotch, Clock, Plus, Tray } from "@phosphor-icons/react"
import { useState } from "react"
import { Link } from "react-router"

import type { ProjectPage } from "@/api/types"
import { Button } from "@/components/optics/button"
import { Tip } from "@/components/optics/tooltip"
import { inProgress, isFinished } from "@/components/project/needs"
import { requestStage, stages } from "@/lib/client-view"
import { formatAgo } from "@/lib/format"
import { useLanding } from "@/lib/landing"
import { plainTitle } from "@/lib/text"
import { cn } from "@/lib/utils"

type Row = ProjectPage["requests"][number]

export function StageTrack({ stage, className }: { stage: number; className?: string }) {
  const last = stages.length - 1
  const at = `${(Math.min(stage, last) / last) * 100}%`
  return (
    <div className={cn("relative mx-1.5 h-3", className)} aria-hidden>
      <span className="track-dots absolute inset-x-0 top-1/2 h-1 -translate-y-1/2" />
      <span className="racing-line absolute top-1/2 left-0 h-[3px] -translate-y-1/2 rounded-full" style={{ width: at }} />
      <span className="bg-primary ring-background absolute top-1/2 size-2.5 -translate-x-1/2 -translate-y-1/2 rounded-full ring-2" style={{ left: at }} />
    </div>
  )
}

function WorkRow({ r }: { r: Row }) {
  const landing = useLanding()
  const stage = requestStage(r)
  const label = stages[Math.min(stage, stages.length - 1)]?.label ?? ""
  return (
    <li className="hover:bg-muted/40 relative flex flex-col gap-2.5 py-3.5 pr-5 pl-7 transition-colors sm:flex-row sm:items-center sm:justify-between sm:gap-6">
      <div className="flex min-w-0 flex-1 items-center gap-3">
        {r.building ? (
          <CircleNotch className="text-info size-4 shrink-0 animate-spin motion-reduce:animate-none" weight="bold" aria-hidden />
        ) : (
          <Clock className="text-muted-foreground size-4 shrink-0" aria-hidden />
        )}
        <div className="min-w-0 flex-1">
          <Link to={landing(r.id)} className="focus-visible:ring-ring/50 line-clamp-1 rounded font-medium outline-none after:absolute after:inset-0 focus-visible:ring-2">
            {plainTitle(r.title)}
          </Link>
          <p className="text-muted-foreground line-clamp-1 text-sm">{r.now || formatAgo(r.updated)}</p>
        </div>
      </div>
      <div className="flex shrink-0 flex-col justify-center gap-1.5 pl-7 sm:w-44 sm:pl-0">
        <div className="flex items-center justify-between gap-2 text-xs">
          <span className="text-muted-foreground font-medium">{label}</span>
          {r.lanes > 0 && (
            <Tip label="Parts finished">
              <span className="text-muted-foreground relative tabular-nums">{`${r.lanesDone}/${r.lanes}`}</span>
            </Tip>
          )}
        </div>
        <StageTrack stage={stage} />
      </div>
    </li>
  )
}

export function InProgressBand({ d, canStart, onStart }: { d: Pick<ProjectPage, "inbox" | "requests">; canStart: boolean; onStart: () => void }) {
  const rows = inProgress(d)

  if (d.requests.length === 0) {
    return (
      <section aria-labelledby="in-progress">
        <h2 id="in-progress" className="text-muted-foreground flex items-baseline gap-2 px-5 pt-4 pb-1 text-sm font-semibold">
          In progress
        </h2>
        <div className="flex flex-wrap items-center gap-x-4 gap-y-2 py-3.5 pr-5 pl-7">
          <p className="text-muted-foreground flex items-center gap-2 text-sm">
            <Tray className="size-4" aria-hidden /> No conversations yet
          </p>
          {canStart && (
            <Button type="button" size="sm" onClick={onStart}>
              <Plus aria-hidden /> Start first conversation
            </Button>
          )}
        </div>
      </section>
    )
  }

  if (rows.length === 0) return null

  return (
    <section aria-labelledby="in-progress">
      <h2 id="in-progress" className="text-muted-foreground flex items-baseline gap-2 px-5 pt-4 pb-1 text-sm font-semibold">
        In progress
        <span className="text-xs font-normal tabular-nums">{rows.length}</span>
      </h2>
      <ul className="divide-y">
        {rows.map((r) => (
          <WorkRow key={r.id} r={r} />
        ))}
      </ul>
    </section>
  )
}

const DONE_VISIBLE = 3

export function DoneBand({ d }: { d: Pick<ProjectPage, "requests"> }) {
  const landing = useLanding()
  const [all, setAll] = useState(false)
  const done = d.requests.filter(isFinished).toSorted((a, b) => b.updated - a.updated || a.id.localeCompare(b.id))
  if (done.length === 0) return null
  const shown = all ? done : done.slice(0, DONE_VISIBLE)
  return (
    <section aria-labelledby="done-work">
      <h2 id="done-work" className="text-muted-foreground flex items-baseline gap-2 px-5 pt-4 pb-1 text-sm font-semibold">
        Done
        <span className="text-xs font-normal tabular-nums">{done.length}</span>
      </h2>
      <ul className="divide-y">
        {shown.map((r) => (
          <li key={r.id} className="chequered relative flex items-center gap-3 py-3.5 pr-5 pl-7">
            <CheckCircle className="text-success size-4 shrink-0" aria-hidden />
            <div className="min-w-0 flex-1">
              <Link to={landing(r.id)} className="focus-visible:ring-ring/50 line-clamp-1 rounded font-medium outline-none after:absolute after:inset-0 hover:underline focus-visible:ring-2">
                {plainTitle(r.title)}
              </Link>
              <p className="text-muted-foreground text-sm">Done{r.updated > 0 ? ` · ${formatAgo(r.updated)}` : ""}</p>
            </div>
          </li>
        ))}
      </ul>
      {done.length > DONE_VISIBLE && (
        <div className="border-t px-5 py-2">
          <Button type="button" variant="ghost" size="sm" className="text-muted-foreground" aria-expanded={all} onClick={() => setAll((v) => !v)}>
            {all ? "Show fewer" : `Show ${done.length - DONE_VISIBLE} more`}
          </Button>
        </div>
      )}
    </section>
  )
}
