import { ChatCircleDots, Hammer, PauseCircle } from "@phosphor-icons/react"
import { useId, useMemo, useRef, useState, type ReactNode } from "react"

import type { OpenFinding, ReqAccess, Task } from "@/api/types"
import { blockerDiagnostics, plainBlocker } from "@/components/conversation/blocker"
import { ExplainChat } from "@/components/conversation/explain-chat"
import { ProblemSummaryList, TechnicalDetails } from "@/components/conversation/technical-details"
import { ReportProblemLink } from "@/components/feedback/feedback-dialog"
import { Button } from "@/components/optics/button"
import { Label } from "@/components/optics/label"
import { Textarea } from "@/components/optics/textarea"
import { Tip } from "@/components/optics/tooltip"
import { StateChip } from "@/components/status"
import type { RunAction } from "@/lib/use-actions"
import { roleLabel } from "@/lib/roles"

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

function Retry({ id, lane, disabled, run, aside, suggestedNote, describedBy }: { id: string; lane: string; disabled: boolean; run: RunAction; aside: ReactNode; suggestedNote?: string; describedBy: string }) {
  const [note, setNote] = useState(false)
  const [draft, setDraft] = useState<string | null>(null)
  const text = draft ?? suggestedNote ?? ""
  const fieldId = useId()
  const noteId = useId()
  const noteToggle = useRef<HTMLButtonElement>(null)
  const notePanel = useRef<HTMLDivElement>(null)
  const hasNote = text.trim() !== ""
  const retry = (
    <Button
      size="sm"
      aria-describedby={describedBy}
      disabled={disabled || (note && !hasNote)}
      focusableWhenDisabled={note}
      onClick={() =>
        void run(`/api/c/${id}/build`, { text: note ? text.trim() : "", lane }, note ? "The factory is trying again with your note." : "The factory is trying again.").then((ok) => {
          if (ok) {
            if (notePanel.current?.contains(document.activeElement)) noteToggle.current?.focus()
            setDraft(null)
            setNote(false)
          }
        })
      }
    >
      <Hammer aria-hidden /> {note ? "Try again with your note" : "Try again"}
    </Button>
  )
  return (
    <div className="grid min-w-0 gap-3">
      <div className="flex flex-wrap items-center gap-2">
        {!note && retry}
        <Button ref={noteToggle} size="sm" variant="ghost" aria-describedby={describedBy} aria-expanded={note} aria-controls={noteId} onClick={() => setNote(!note)}>
          {suggestedNote ? "Use suggested note" : "Tell the factory how to fix it"}
        </Button>
        {aside}
      </div>
      <div ref={notePanel} id={noteId} hidden={!note}>
        {note && (
          <div className="grid max-w-prose gap-2 border-t pt-3">
            <Label htmlFor={fieldId} className="text-muted-foreground text-xs font-medium">
              How should the factory fix it?
            </Label>
            <Textarea id={fieldId} value={text} onChange={(e) => setDraft(e.target.value)} rows={3} autoFocus placeholder="For example: check that the form shows a confirmation after sending." />
            <div>{retry}</div>
          </div>
        )}
      </div>
    </div>
  )
}

function whoCanAct(lane: Task, access: ReqAccess): string {
  if (!access.run) return `Your role (${roleLabel(access.role)}) can't try again. Ask a project admin for permission to restart this part.`
  if (!lane.resumable) return "This part waits for the factory. Try again from the conversation when it stops."
  return ""
}

/** A part that stopped: one plain sentence and the button to press first, then the way to ask why, then the details for a developer. */
export function StuckPart({ id, lane, findings, access, working, pending, run, paused }: Props) {
  const [asking, setAsking] = useState(false)
  const panelId = useId()
  const titleId = useId()
  const { groups, otherNotes } = useMemo(
    () => blockerDiagnostics(findings.filter((f) => f.lane === lane.lane), lane.reason, lane.lane, lane.title),
    [findings, lane],
  )
  const plain = plainBlocker(lane.title, groups, lane.reason)
  const blocked = paused ? "Resume the conversation before trying again." : whoCanAct(lane, access)
  const nextAction = blocked || (working ? "Wait for the parts currently being built to finish, then try again." : plain.nextAction)
  const askWhy = (
    <Button size="sm" variant="ghost" aria-describedby={titleId} aria-expanded={asking} aria-controls={panelId} onClick={() => setAsking((v) => !v)}>
      <ChatCircleDots aria-hidden /> Ask why
    </Button>
  )
  return (
    <div className="grid min-w-0 gap-3">
      <div className="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
        <Tip label={lane.title}>
          <h3 id={titleId} tabIndex={0} className="line-clamp-2 min-w-0 max-w-prose rounded-sm text-sm font-medium [overflow-wrap:anywhere]">{lane.title}</h3>
        </Tip>
        {paused ? (
          <span className="bg-muted text-muted-foreground inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-xs font-medium">
            <PauseCircle className="size-3.5" aria-hidden /> Paused
          </span>
        ) : <StateChip state={lane.state} />}
      </div>
      <ProblemSummaryList what={plain.what} why={plain.why} nextAction={nextAction} />
      {blocked ? (
        <div className="flex flex-wrap items-center gap-2">{askWhy}</div>
      ) : (
        <Retry id={id} lane={lane.lane} disabled={working || pending} run={run} aside={askWhy} suggestedNote={plain.suggestedNote} describedBy={titleId} />
      )}
      <div id={panelId} hidden={!asking}>
        {asking && <ExplainChat id={id} lane={lane.lane} laneTitle={lane.title} />}
      </div>
      <TechnicalDetails
        title={lane.title}
        lane={lane.lane}
        groups={groups}
        reason={otherNotes}
        aside={<ReportProblemLink detail={`${lane.title}: ${plain.what}`} className="text-muted-foreground" />}
      />
    </div>
  )
}
