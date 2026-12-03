import { ChatCircleDots, Hammer, PauseCircle, WarningOctagon } from "@phosphor-icons/react"
import { useId, useMemo, useState, type ReactNode } from "react"

import type { OpenFinding, ReqAccess, Task } from "@/api/types"
import { findingsFromReason, groupFindings, plainBlocker } from "@/components/conversation/blocker"
import { ExplainChat } from "@/components/conversation/explain-chat"
import { TechnicalDetails } from "@/components/conversation/technical-details"
import { ReportProblemLink } from "@/components/feedback/feedback-dialog"
import { Button } from "@/components/optics/button"
import { Label } from "@/components/optics/label"
import { Textarea } from "@/components/optics/textarea"
import { Tip } from "@/components/optics/tooltip"
import { toneClasses } from "@/components/status"
import type { RunAction } from "@/lib/use-actions"
import { roleLabel } from "@/lib/roles"
import { cn } from "@/lib/utils"

type Props = {
  id: string
  lane: Task
  findings: OpenFinding[]
  access: ReqAccess
  working: boolean
  pending: boolean
  run: RunAction
  paused: string
}

function Retry({ id, lane, disabled, run, aside }: { id: string; lane: string; disabled: boolean; run: RunAction; aside: ReactNode }) {
  const [note, setNote] = useState(false)
  const [text, setText] = useState("")
  const fieldId = useId()
  const hasNote = text.trim() !== ""
  return (
    <div className="grid w-full min-w-0 gap-3.5">
      {note && (
        <div className="grid gap-2">
          <Label htmlFor={fieldId} className="text-muted-foreground text-xs font-medium">
            How should the factory fix it?
          </Label>
          <Textarea id={fieldId} value={text} onChange={(e) => setText(e.target.value)} rows={3} autoFocus placeholder="For example: stop the 3D animation while a screenshot is taken." />
        </div>
      )}
      <div className="flex flex-wrap items-center gap-2">
        <Button
          size="sm"
          disabled={disabled}
          onClick={() =>
            void run(`/api/c/${id}/build`, { text: text.trim(), lane }, hasNote ? "The factory is trying again with your note." : "The factory is trying again.").then((ok) => {
              if (ok) {
                setText("")
                setNote(false)
              }
            })
          }
        >
          <Hammer aria-hidden /> {hasNote ? "Try again with your note" : "Try again"}
        </Button>
        {!note && (
          <Button size="sm" variant="ghost" onClick={() => setNote(true)}>
            Tell the factory how to fix it
          </Button>
        )}
        {aside}
      </div>
    </div>
  )
}

function whoCanAct(lane: Task, access: ReqAccess): string {
  if (!lane.resumable) return "This part waits for the factory. Try again from the conversation when it stops."
  if (!access.run) return `Your role (${roleLabel(access.role)}) can't try again. Ask an admin for Developer.`
  return ""
}

/** A part that stopped: one plain sentence and the button to press first, then the way to ask why, then the details for a developer. */
export function StuckPart({ id, lane, findings, access, working, pending, run, paused }: Props) {
  const [asking, setAsking] = useState(false)
  const panelId = useId()
  const structured = useMemo(() => findings.filter((f) => f.lane === lane.lane), [findings, lane.lane])
  const groups = useMemo(() => groupFindings(structured.length > 0 ? structured : findingsFromReason(lane.reason, lane.lane, lane.title)), [structured, lane])
  const plain = plainBlocker(lane.title, groups, lane.reason)
  const quiet = paused !== ""
  const blocked = whoCanAct(lane, access)
  const showEyebrow = !plain.what.includes(lane.title)
  const askWhy = (
    <Button size="sm" variant="outline" aria-expanded={asking} aria-controls={panelId} onClick={() => setAsking((v) => !v)}>
      <ChatCircleDots aria-hidden /> Ask why
    </Button>
  )
  return (
    <div className="grid min-w-0 gap-4">
      <div className="flex min-w-0 items-start gap-3">
        <span className={cn("mt-0.5 grid size-8 shrink-0 place-items-center rounded-full", toneClasses[quiet ? "neutral" : "danger"].chip)}>
          {quiet ? <PauseCircle className="size-4.5" weight="bold" aria-hidden /> : <WarningOctagon className="size-4.5" weight="bold" aria-hidden />}
        </span>
        <div className="min-w-0">
          {showEyebrow && (
            <p className="text-muted-foreground mb-0.5 text-xs font-medium">
              <Tip label={lane.title}>
                <span className="line-clamp-1 break-words">{lane.title}</span>
              </Tip>
            </p>
          )}
          <p className="max-w-[60ch] text-sm leading-snug font-medium text-pretty break-words">{plain.what}</p>
          <p className="text-muted-foreground mt-1 max-w-[60ch] text-xs leading-relaxed text-pretty">{plain.todo}</p>
        </div>
      </div>
      <div className="grid gap-3.5 sm:pl-11">
        {blocked ? (
          <>
            <p className="text-muted-foreground max-w-prose text-xs leading-relaxed text-pretty">{blocked}</p>
            <div className="flex flex-wrap items-center gap-2">{askWhy}</div>
          </>
        ) : (
          <Retry id={id} lane={lane.lane} disabled={working || pending} run={run} aside={askWhy} />
        )}
        {!blocked && working && <p className="text-muted-foreground text-xs">You can try again once the parts being built stop.</p>}
        {asking && (
          <div id={panelId}>
            <ExplainChat id={id} lane={lane.lane} laneTitle={lane.title} />
          </div>
        )}
        <TechnicalDetails
          title={lane.title}
          lane={lane.lane}
          groups={groups}
          reason={structured.length > 0 ? lane.reason : ""}
          aside={<ReportProblemLink detail={`${lane.title}: ${plain.what}`} />}
          className="pt-0.5"
        />
      </div>
    </div>
  )
}
