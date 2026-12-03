import { CaretRight, Check, Copy } from "@phosphor-icons/react"
import { useEffect, useRef, useState, type ReactNode } from "react"

import { Badge } from "@/components/optics/badge"
import { Button } from "@/components/optics/button"
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/optics/collapsible"
import { Tip } from "@/components/optics/tooltip"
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
            {g.rule && <span className="font-mono">{g.rule}</span>}
          </div>
          <Viewports list={g.viewports} />
        </li>
      ))}
    </ul>
  )
}

let lastCopyAnnouncement = ""

function CopyDetails({ text, label = "Copy" }: { text: string; label?: string }) {
  const [status, setStatus] = useState<"idle" | "copied" | "failed">("idle")
  const [announcement, setAnnouncement] = useState("")
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null)

  useEffect(() => {
    return () => {
      if (timerRef.current !== null) clearTimeout(timerRef.current)
    }
  }, [])

  const announce = (next: "copied" | "failed") => {
    if (timerRef.current !== null) clearTimeout(timerRef.current)
    setStatus(next)
    let message = next === "copied" ? "Copied" : "Copy failed"
    if (message === lastCopyAnnouncement) message += "\u00A0"
    lastCopyAnnouncement = message
    setAnnouncement(message)
    timerRef.current = setTimeout(() => {
      setStatus("idle")
      setAnnouncement("")
      timerRef.current = null
    }, 2000)
  }

  const handleCopy = async () => {
    if (!text) return
    try {
      await navigator.clipboard.writeText(text)
      announce("copied")
    } catch {
      announce("failed")
    }
  }

  return (
    <span className="inline-flex items-center">
      <Tip label="Copy for a developer">
        <Button type="button" variant="ghost" size="sm" className="min-h-7 min-w-7" onClick={() => void handleCopy()}>
          {status === "copied" ? <Check aria-hidden /> : <Copy aria-hidden />}
          {status === "copied" ? "Copied" : status === "failed" ? "Copy failed" : label}
        </Button>
      </Tip>
      <span role="status" className="sr-only">
        {announcement}
      </span>
    </span>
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
  const [open, setOpen] = useState(false)
  const hasRaw = Boolean(rawText && rawText.trim() !== "")
  const count = groups.length
  if (!hasRaw && count === 0 && reason === "") {
    return aside ? <div className="flex items-center border-t pt-2">{aside}</div> : null
  }
  const copyPayload = hasRaw ? rawText! : technicalText(title, lane, groups, reason)

  return (
    <Collapsible open={open} onOpenChange={setOpen} className="min-w-0 border-t pt-2">
      <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
        <CollapsibleTrigger className="text-muted-foreground hover:text-foreground focus-visible:outline-ring inline-flex min-h-7 items-center gap-1 rounded-md px-1 text-xs font-medium focus-visible:outline-2 focus-visible:outline-offset-2">
          <CaretRight className={cn("size-3.5 motion-safe:transition-transform", open && "rotate-90")} aria-hidden />
          Technical details
          {count > 0 && <span className="tabular-nums">· {count}</span>}
        </CollapsibleTrigger>
        {open && <CopyDetails text={copyPayload} />}
        {aside}
      </div>
      <CollapsibleContent>
        {hasRaw ? (
          <div className="mt-2">
            <pre
              role="region"
              aria-label={regionLabel}
              tabIndex={0}
              className="bg-muted/40 text-foreground max-h-48 overflow-auto rounded-lg border p-2.5 font-mono text-xs whitespace-pre-wrap break-words"
            >
              <code>{rawText}</code>
            </pre>
          </div>
        ) : (
          <div className="bg-muted/25 mt-2 grid min-w-0 gap-3 rounded-lg border p-3">
            {groups.length > 0 && (
              <ul aria-label="Findings" className="divide-y">
                {groups.map((g) => (
                  <li key={g.key} className="grid min-w-0 gap-1.5 py-2.5 text-xs [overflow-wrap:anywhere] first:pt-0 last:pb-0">
                    <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                      {g.screen && <span className="font-medium">{g.screen}</span>}
                      {g.after && <span className="text-muted-foreground">after “{g.after}”</span>}
                      {g.step && <span className="text-muted-foreground">{stepName(g)}</span>}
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
            {reason !== "" && (
              <div className={cn("grid gap-1", count > 0 && "border-t pt-3")}>
                <p className="text-muted-foreground text-xs">Other notes from the factory</p>
                <pre className="font-mono text-xs whitespace-pre-wrap [overflow-wrap:anywhere]">{reason}</pre>
              </div>
            )}
          </div>
        )}
      </CollapsibleContent>
    </Collapsible>
  )
}
