import { ChatCircleDots, Hammer, PauseCircle } from "@phosphor-icons/react"
import { useId, useMemo, useRef, useState, type ReactNode } from "react"

import type { OpenFinding, ReqAccess, Task } from "@/api/types"
import { findingsFromReason, groupFindings, plainBlocker } from "@/components/conversation/blocker"
import { ExplainChat } from "@/components/conversation/explain-chat"
import { TechnicalDetails } from "@/components/conversation/technical-details"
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

function Retry({ id, lane, disabled, run, aside }: { id: string; lane: string; disabled: boolean; run: RunAction; aside: ReactNode }) {
  const [note, setNote] = useState(false)
  const [text, setText] = useState("")
  const fieldId = useId()
  const noteId = useId()
  const noteToggle = useRef<HTMLButtonElement>(null)
  const notePanel = useRef<HTMLDivElement>(null)
  const hasNote = text.trim() !== ""
  const retry = (
    <Button
      size="sm"
      disabled={disabled || (note && !hasNote)}
      focusableWhenDisabled={note}
      onClick={() =>
        void run(`/api/c/${id}/build`, { text: note ? text.trim() : "", lane }, note ? "The factory is trying again with your note." : "The factory is trying again.").then((ok) => {
          if (ok) {
            if (notePanel.current?.contains(document.activeElement)) noteToggle.current?.focus()
            setText("")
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
        <Button ref={noteToggle} size="sm" variant="ghost" aria-expanded={note} aria-controls={noteId} onClick={() => setNote(!note)}>
          Tell the factory how to fix it
        </Button>
        {aside}
      </div>
      <div ref={notePanel} id={noteId} hidden={!note}>
        {note && (
          <div className="bg-muted/25 grid max-w-prose gap-2 rounded-lg border p-3">
            <Label htmlFor={fieldId} className="text-muted-foreground text-xs font-medium">
              How should the factory fix it?
            </Label>
            <Textarea id={fieldId} value={text} onChange={(e) => setText(e.target.value)} rows={3} autoFocus placeholder="For example: stop the 3D animation while a screenshot is taken." />
            <div>{retry}</div>
          </div>
        )}
      </div>
    </div>
  )
}

function whoCanAct(lane: Task, access: ReqAccess): string {
  if (!access.run) return `Your role (${roleLabel(access.role)}) can't try again. Ask an admin for Developer.`
  if (!lane.resumable) return "This part waits for the factory. Try again from the conversation when it stops."
  return ""
}

/** A part that stopped: one plain sentence and the button to press first, then the way to ask why, then the details for a developer. */
export function StuckPart({ id, lane, findings, access, working, pending, run, paused }: Props) {
  const [asking, setAsking] = useState(false)
  const panelId = useId()
  const { groups, otherNotes } = useMemo(() => {
    const structured = findings.filter((f) => f.lane === lane.lane)
    const recorded = findingsFromReason(lane.reason, lane.lane, lane.title)
    if (structured.length === 0) return { groups: groupFindings(recorded), otherNotes: "" }
    const messages = new Set(structured.map((f) => f.message.trim()))
    return {
      groups: groupFindings(structured),
      otherNotes: recorded.map((f) => f.message).filter((message) => !messages.has(message)).join("\n"),
    }
  }, [findings, lane])
  const plain = plainBlocker(lane.title, groups, lane.reason)
  const summaryIsTitle = plain.what.includes(lane.title)
  const blocked = paused ? "Resume the conversation before trying again." : whoCanAct(lane, access)
  const askWhy = (
    <Button size="sm" variant="ghost" aria-expanded={asking} aria-controls={panelId} onClick={() => setAsking((v) => !v)}>
      <ChatCircleDots aria-hidden /> Ask why
    </Button>
  )
  return (
    <div className="grid min-w-0 gap-3">
      <div className="grid min-w-0 gap-1">
        <div className="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
          <Tip label={summaryIsTitle ? plain.what : lane.title}>
            <h3 tabIndex={0} className="line-clamp-2 min-w-0 max-w-prose rounded-sm text-sm font-medium [overflow-wrap:anywhere]">{summaryIsTitle ? plain.what : lane.title}</h3>
          </Tip>
          {paused ? (
            <span className="bg-muted text-muted-foreground inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-xs font-medium">
              <PauseCircle className="size-3.5" aria-hidden /> Paused
            </span>
          ) : <StateChip state={lane.state} />}
        </div>
        {!summaryIsTitle && (
          <Tip label={plain.what}>
            <p tabIndex={0} className="text-muted-foreground line-clamp-2 max-w-prose rounded-sm text-sm [overflow-wrap:anywhere]">{plain.what}</p>
          </Tip>
        )}
        {!blocked && <p className="text-muted-foreground max-w-prose text-xs leading-relaxed text-pretty">{plain.todo}</p>}
      </div>
      {blocked ? (
        <div className="grid justify-items-start gap-1">
          <p className="text-muted-foreground max-w-prose text-xs text-pretty">{blocked}</p>
          {askWhy}
        </div>
      ) : (
        <Retry id={id} lane={lane.lane} disabled={working || pending} run={run} aside={askWhy} />
      )}
      {!blocked && working && <p className="text-muted-foreground text-xs">You can try again once the parts being built stop.</p>}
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
