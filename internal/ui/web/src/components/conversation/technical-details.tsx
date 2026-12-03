import { CaretRight, Check, Copy } from "@phosphor-icons/react"
import { useEffect, useState, type ReactNode } from "react"

import { Badge } from "@/components/optics/badge"
import { Button } from "@/components/optics/button"
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/optics/collapsible"
import { Tip } from "@/components/optics/tooltip"
import { findingHeadline, stepName, technicalText, type FindingGroup } from "@/components/conversation/blocker"
import { cn } from "@/lib/utils"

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

function CopyDetails({ text }: { text: string }) {
  const [copied, setCopied] = useState(false)
  useEffect(() => {
    if (!copied) return
    const t = setTimeout(() => setCopied(false), 2000)
    return () => clearTimeout(t)
  }, [copied])
  return (
    <Tip label="Copy for a developer">
      <Button
        variant="ghost"
        size="sm"
        onClick={() => {
          void navigator.clipboard?.writeText(text).then(() => setCopied(true))
        }}
      >
        {copied ? <Check aria-hidden /> : <Copy aria-hidden />}
        {copied ? "Copied" : "Copy"}
      </Button>
    </Tip>
  )
}

export function TechnicalDetails({
  title,
  lane,
  groups,
  reason,
  aside,
}: {
  title: string
  lane: string
  groups: FindingGroup[]
  reason: string
  aside?: ReactNode
}) {
  const [open, setOpen] = useState(false)
  if (groups.length === 0 && reason === "") return aside ? <div className="flex items-center border-t pt-1.5">{aside}</div> : null
  const count = groups.length
  return (
    <Collapsible open={open} onOpenChange={setOpen} className="min-w-0 border-t pt-1.5">
      <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
        <CollapsibleTrigger className="text-muted-foreground hover:text-foreground inline-flex min-h-7 items-center gap-1 rounded-md px-1 text-xs font-medium">
          <CaretRight className={cn("size-3.5 motion-safe:transition-transform", open && "rotate-90")} aria-hidden />
          Technical details
          {count > 0 && <span className="tabular-nums">· {count}</span>}
        </CollapsibleTrigger>
        {open && <CopyDetails text={technicalText(title, lane, groups, reason)} />}
        {aside}
      </div>
      <CollapsibleContent>
        <div className="bg-muted/25 mt-1.5 grid min-w-0 gap-3 rounded-lg border p-3">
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
      </CollapsibleContent>
    </Collapsible>
  )
}
