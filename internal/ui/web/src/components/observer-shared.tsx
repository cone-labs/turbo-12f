import {
  CaretRight,
  ChatCircleText,
  Check,
  Hammer,
  HandPalm,
  ListChecks,
  Pause,
  Rocket,
  SealCheck,
  TerminalWindow,
  ThumbsDown,
  ThumbsUp,
  WarningOctagon,
  type Icon,
} from "@phosphor-icons/react"
import { useState, type ReactNode } from "react"
import { Link } from "react-router"

import type { ObserverEntry, ObserverKind, ObserverResult, ObserverStatus } from "@/api/types"
import { useApp } from "@/lib/store"
import { sendVerdict } from "@/api/observer"
import { RequestLink } from "@/components/command-approvals"
import { toast } from "@/components/cone-labs/sonner"
import { Button } from "@/components/cone-labs/button"
import { Badge } from "@/components/cone-labs/badge"
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/cone-labs/collapsible"
import { toneClasses, type Tone } from "@/components/status"
import { formatAgoAt } from "@/lib/format"
import type { TabSlug } from "@/lib/request-tabs"
import { cn } from "@/lib/utils"
import { Tip } from "@/components/cone-labs/tooltip"

export const observerStatusLook: Record<ObserverStatus, { label: string; tone: Tone }> = {
  off: { label: "Off", tone: "neutral" },
  watching: { label: "Watching", tone: "success" },
  deciding: { label: "Deciding", tone: "info" },
}

export const observerKinds: Record<ObserverKind, { label: string; icon: Icon; tab: TabSlug }> = {
  answer: { label: "Chat answer", icon: ChatCircleText, tab: "" },
  confirm: { label: "Plan confirmation", icon: ListChecks, tab: "" },
  build: { label: "Build", icon: Hammer, tab: "" },
  "approve-part": { label: "Part approval", icon: HandPalm, tab: "" },
  command: { label: "Command", icon: TerminalWindow, tab: "" },
  stuck: { label: "Stuck part", icon: WarningOctagon, tab: "progress" },
  signoff: { label: "Sign-off", icon: SealCheck, tab: "release" },
  hold: { label: "Hold", icon: Pause, tab: "release" },
  release: { label: "Release to everyone", icon: Rocket, tab: "release" },
}

const traitNames: Record<string, string> = {
  risk: "Risk",
  pace: "Pace",
  basis: "Basis",
  autonomy: "Delegation",
  detail: "Detail",
  look: "Design",
  voice: "Voice",
  brevity: "Words",
  novelty: "Taste for new",
  structure: "Structure",
  warmth: "Warmth",
  directness: "Directness",
}

/** One tap on a decision the Observer made for you: it learns from it, and a "not me" counts for more. */
function Verdict({ entry }: { entry: ObserverEntry }) {
  const [mine, setMine] = useState(entry.verdict)
  const [busy, setBusy] = useState(false)
  const me = useApp((s) => (s.session?.signedIn ? s.session.email : ""))
  if (entry.id === undefined || entry.chosen === "" || (entry.result === "skipped" && entry.chosen !== "wait")) return null
  if (entry.for.toLowerCase() !== me.toLowerCase()) return null
  const id = entry.id
  const tap = async (verdict: "right" | "wrong") => {
    setBusy(true)
    try {
      await sendVerdict(id, verdict)
      setMine(verdict)
      toast.success(verdict === "right" ? "Noted. It will do more like this." : "Noted. It will lean the other way.")
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Could not save that.")
    } finally {
      setBusy(false)
    }
  }
  return (
    <div role="group" aria-label="Was this the call you would have made" className="flex items-center gap-1">
      <Button type="button" size="sm" variant={mine === "right" ? "default" : "ghost"} disabled={busy} aria-pressed={mine === "right"} onClick={() => void tap("right")}>
        <ThumbsUp aria-hidden weight={mine === "right" ? "fill" : "regular"} /> Right call
      </Button>
      <Button type="button" size="sm" variant={mine === "wrong" ? "default" : "ghost"} disabled={busy} aria-pressed={mine === "wrong"} onClick={() => void tap("wrong")}>
        <ThumbsDown aria-hidden weight={mine === "wrong" ? "fill" : "regular"} /> Not me
      </Button>
    </div>
  )
}

const resultLabels: Record<Exclude<ObserverResult, "done">, string> = { failed: "Failed", skipped: "Skipped" }

export function ObserverStatusDot({ status, className }: { status: ObserverStatus; className?: string }) {
  return (
    <span aria-hidden className={cn("relative inline-flex size-2.5 shrink-0", className)}>
      {status === "deciding" && (
        <span className={cn("absolute inset-0 animate-ping rounded-full opacity-60 motion-reduce:hidden", toneClasses.info.dot)} />
      )}
      <span className={cn("relative inline-flex size-full rounded-full", toneClasses[observerStatusLook[status].tone].dot)} />
    </span>
  )
}

export function ObserverProjectBadge({ project }: { project?: string }) {
  if (!project) return null
  return (
    <Badge
      variant="outline"
      className="px-1.5 py-0 font-mono text-xs"
      render={<Link to={`/p/${encodeURIComponent(project)}`} />}
    >
      {project}
    </Badge>
  )
}

const REASON_PREVIEW = 100

function Part({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="grid gap-1">
      <p className="text-muted-foreground font-medium">{title}</p>
      {children}
    </div>
  )
}

function Considered({ entry }: { entry: ObserverEntry }) {
  const [open, setOpen] = useState(false)
  const options = entry.options ?? []
  const evidence = entry.evidence ?? []
  const longReason = entry.reason.length > REASON_PREVIEW
  const weighed = options.length > 0 || evidence.length > 0
  if (!weighed && !longReason && !entry.text) return null
  return (
    <Collapsible open={open} onOpenChange={setOpen}>
      <CollapsibleTrigger className="text-muted-foreground hover:text-foreground inline-flex items-center gap-1 rounded text-xs outline-none">
        <CaretRight className={cn("size-3 transition-transform spring-spatial-fast", open && "rotate-90")} aria-hidden />
        {weighed ? "Options and evidence" : "Details"}
      </CollapsibleTrigger>
      <CollapsibleContent>
        <div className="bg-muted/35 mt-2 grid gap-2 rounded-lg border p-2.5 text-xs">
          {longReason && (
            <Part title="Why">
              <p className="text-pretty break-words whitespace-pre-wrap">{entry.reason}</p>
            </Part>
          )}
          {entry.text && (
            <Part title="Sent">
              <p className="text-pretty break-words whitespace-pre-wrap">{entry.text}</p>
            </Part>
          )}
          {options.length > 0 && (
            <Part title="Options it weighed">
              <ul className="grid gap-1">
                {options.map((o, i) => (
                  <li key={`${i}-${o}`} className={cn("flex items-start gap-1.5", o !== entry.chosen && "text-muted-foreground")}>
                    {o === entry.chosen ? (
                      <Check className="mt-0.5 size-3 shrink-0" weight="bold" aria-label="Chosen" />
                    ) : (
                      <span aria-hidden className="size-3 shrink-0" />
                    )}
                    <span className="text-pretty break-words">{o}</span>
                  </li>
                ))}
              </ul>
            </Part>
          )}
          {evidence.length > 0 && (
            <Part title="Evidence">
              <ul className="grid list-disc gap-1 ps-4">
                {evidence.map((e, i) => (
                  <li key={`${i}-${e}`} className="text-pretty break-words">
                    {e}
                  </li>
                ))}
              </ul>
            </Part>
          )}
        </div>
      </CollapsibleContent>
    </Collapsible>
  )
}

function ResultMark({ entry }: { entry: ObserverEntry }) {
  if (entry.result === "done") return null
  return (
    <Tip label={entry.error || undefined}>
      <span tabIndex={entry.error ? 0 : undefined} className="text-muted-foreground inline-flex items-center gap-1.5 rounded text-xs outline-none">
        <span aria-hidden className="bg-muted-foreground/60 size-2 rounded-full" />
        {resultLabels[entry.result]}
      </span>
    </Tip>
  )
}

export function ObserverEntryCard({ entry, showRequest = true, showProject = true }: { entry: ObserverEntry; showRequest?: boolean; showProject?: boolean }) {
  const kind = observerKinds[entry.kind]
  return (
    <li className="grid gap-1">
      <div className="flex min-w-0 flex-wrap items-center gap-x-1.5 gap-y-0.5 text-sm">
        <kind.icon className="text-muted-foreground size-4 shrink-0" aria-hidden />
        <span className="min-w-0 truncate">
          <span className="font-medium">{kind.label}</span>
          {entry.chosen && (
            <>
              <span className="text-muted-foreground"> · chose </span>
              <span className="font-medium">{entry.chosen}</span>
            </>
          )}
        </span>
        <span className="text-muted-foreground flex min-w-0 basis-full items-center gap-2 ps-[1.375rem] text-xs @xl/main:ms-auto @xl/main:max-w-[60%] @xl/main:basis-auto @xl/main:ps-0">
          <ResultMark entry={entry} />
          {showRequest && <RequestLink id={entry.request} tab={kind.tab} className="text-muted-foreground hover:text-foreground min-w-0 truncate font-normal" />}
          {showRequest && showProject && entry.project && <span className="shrink-0 font-mono">{entry.project}</span>}
          <time dateTime={entry.at} className="shrink-0 tabular-nums">
            {formatAgoAt(entry.at)}
          </time>
        </span>
      </div>
      <div className="grid gap-1 ps-[1.375rem]">
        {entry.question && <p className="line-clamp-2 text-xs text-pretty break-words">{entry.question}</p>}
        {entry.reason && <p className="text-muted-foreground line-clamp-1 text-xs break-words">{entry.reason}</p>}
        {(entry.leaned_on?.length ?? 0) > 0 && (
          <p className="text-muted-foreground flex flex-wrap items-center gap-1 text-xs">
            Leaned on
            {entry.leaned_on?.map((t) => (
              <Badge key={t} variant="outline" className="px-1.5 py-0 text-xs font-normal">
                {traitNames[t] ?? t}
              </Badge>
            ))}
          </p>
        )}
        <Considered entry={entry} />
        <Verdict entry={entry} />
      </div>
    </li>
  )
}

