import { CaretRight } from "@phosphor-icons/react"
import type { ReactNode } from "react"

import { Badge } from "@/components/optics/badge"
import { CopyButton } from "@/components/ui-kit"
import { findingHeadline, stepName, technicalText, type FindingGroup } from "@/components/conversation/blocker"
import { cn } from "@/lib/utils"

/** User-facing tier shared by FailedBanner and StuckPart: What happened, Why it happened, What you can do right now. */
export function ProblemSummaryList({
  what,
  why,
  nextAction,
  className,
}: {
  what: string
  why: string
  nextAction: string
  className?: string
}) {
  return (
    <dl className={cn("grid max-w-prose gap-2 text-sm", className)}>
      <div className="grid gap-0.5">
        <dt className="text-muted-foreground text-xs font-medium">What happened</dt>
        <dd className="text-foreground leading-relaxed text-pretty [overflow-wrap:anywhere]">{what}</dd>
      </div>
      <div className="grid gap-0.5">
        <dt className="text-muted-foreground text-xs font-medium">Why it happened</dt>
        <dd className="text-muted-foreground leading-relaxed text-pretty [overflow-wrap:anywhere]">{why}</dd>
      </div>
      <div className="grid gap-0.5">
        <dt className="text-muted-foreground text-xs font-medium">What you can do right now</dt>
        <dd className="text-muted-foreground leading-relaxed text-pretty [overflow-wrap:anywhere]">{nextAction}</dd>
      </div>
    </dl>
  )
}

function Viewports({ list }: { list: string[] }) {
  if (list.length === 0) return null
  return (
    <ul aria-label="Viewports" className="flex flex-wrap gap-1">
      {list.map((v) => (
        <li key={v}>
          <Badge variant="outline" className="font-mono">
            {v}
          </Badge>
        </li>
      ))}
    </ul>
  )
}

/** The short rows of the Blockers tile: what is wrong in a few words, where, and on which viewports. */
export function FindingGroupList({ groups }: { groups: FindingGroup[] }) {
  return (
    <ul className="divide-y">
      {groups.map((g) => (
        <li key={g.key} className="grid gap-1.5 py-2.5 first:pt-0 last:pb-0">
          <p className="line-clamp-2 text-sm text-pretty break-words">{findingHeadline(g)}</p>
          <div className="text-muted-foreground flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
            <span>{g.laneTitle || g.lane}</span>
            {g.step && <span>{stepName(g)}</span>}
          </div>
          <Viewports list={g.viewports} />
        </li>
      ))}
    </ul>
  )
}

export function TechnicalDetails({
  title = "",
  lane = "",
  groups = [],
  reason = "",
  rawText,
  regionLabel = "Technical error details",
  aside,
}: {
  title?: string
  lane?: string
  groups?: FindingGroup[]
  reason?: string
  rawText?: string
  regionLabel?: string
  aside?: ReactNode
}) {
  const raw = rawText?.trim() ? rawText : undefined
  const count = groups.length
  if (raw === undefined && count === 0 && reason.trim() === "") {
    return aside ? <div className="flex items-center border-t pt-2">{aside}</div> : null
  }
  const copyPayload = raw ?? technicalText(title, lane, groups, reason)

  const disclosure = (
    <details className="group/details min-w-0">
      <summary className="text-muted-foreground hover:text-foreground inline-flex min-h-7 items-center gap-1 rounded-md px-1 text-xs font-medium [&::-webkit-details-marker]:hidden">
        <CaretRight className="size-3.5 group-open/details:rotate-90" aria-hidden />
        Technical details
        {count > 0 && <span className="tabular-nums">· {count}</span>}
      </summary>
      <div className="mt-2 grid min-w-0 gap-3">
        <div className="flex flex-wrap items-center gap-2">
          <CopyButton text={copyPayload} label="Copy technical details">Copy</CopyButton>
        </div>
        {raw !== undefined ? (
          <pre
            role="region"
            aria-label={regionLabel}
            tabIndex={0}
            className="bg-muted/40 text-foreground max-h-48 overflow-auto rounded-lg border p-3 font-mono text-xs whitespace-pre-wrap [overflow-wrap:anywhere]"
          >
            <code>{raw}</code>
          </pre>
        ) : (
          <div className="grid min-w-0 gap-3">
            {groups.length > 0 && (
              <ul aria-label="Findings" className="divide-y">
                {groups.map((g) => (
                  <li key={g.key} className="grid min-w-0 gap-1.5 py-2.5 text-xs [overflow-wrap:anywhere] first:pt-0 last:pb-0">
                    <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                      {g.screen && <span className="font-medium">{g.screen}</span>}
                      {g.after && <span className="text-muted-foreground">after “{g.after}”</span>}
                      {g.step && <code className="text-muted-foreground">{g.step}</code>}
                      {g.rule && <span className="text-muted-foreground font-mono">{g.rule}</span>}
                      {g.path && (
                        <span className="text-muted-foreground font-mono">
                          {g.path}
                          {g.line > 0 && `:${g.line}`}
                        </span>
                      )}
                    </div>
                    <Viewports list={g.viewports} />
                    <p className="font-mono break-words whitespace-pre-wrap">{g.message}</p>
                  </li>
                ))}
              </ul>
            )}
            {reason.trim() !== "" && (
              <div className={cn("grid gap-1", count > 0 && "border-t pt-3")}>
                <p className="text-muted-foreground text-xs">Other notes from the factory</p>
                <pre className="font-mono text-xs whitespace-pre-wrap [overflow-wrap:anywhere]"><code>{reason}</code></pre>
              </div>
            )}
          </div>
        )}
      </div>
    </details>
  )
  return <div className="min-w-0 border-t pt-2">{aside}{disclosure}</div>
}
