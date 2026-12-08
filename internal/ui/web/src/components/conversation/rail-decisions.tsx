import { CaretRight, MagicWand, User } from "@phosphor-icons/react"
import { useState } from "react"
import { Link } from "react-router"

import { Button } from "@/components/cone-labs/button"
import { ChangeForm, ChangeTo, PendingChanges, type Actions, type Batch } from "@/components/evidence/decisions"
import { Brief } from "@/components/evidence/frame"
import { count, decisionCounts, decisionKind, decisionsForShortList, type Decision } from "@/components/evidence/summary"
import { conversationPath } from "@/lib/request-tabs"

const SHOWN = 4

export function decisionsLine(decisions: Decision[]): string {
  const c = decisionCounts(decisions)
  const parts: string[] = []
  if (c["for-you"] > 0) parts.push(`${c["for-you"].toLocaleString("en-US")} chosen for you`)
  if (c["by-you"] > 0) parts.push(`${c["by-you"].toLocaleString("en-US")} by you`)
  return parts.length > 0 ? parts.join(", ") : `${count(c.team, "decision")} made along the way`
}

function Line({ d, a, batch }: { d: Decision; a: Actions; batch: Batch }) {
  const [changing, setChanging] = useState(false)
  const mine = decisionKind(d) === "by-you"
  const staged = batch.changes.find((c) => c.decision === d.id)
  return (
    <li className="space-y-1 py-3 first:pt-0 last:pb-0">
      <Brief text={d.question} className="text-muted-foreground text-xs leading-snug" />
      {staged ? <ChangeTo from={d.choice} to={staged.to} /> : <Brief text={d.choice} className="text-sm leading-snug font-medium" />}
      <div className="flex min-h-8 items-center justify-between gap-2">
        <span className="text-muted-foreground inline-flex items-center gap-1.5 text-xs">
          {mine ? <User className="size-4" aria-hidden /> : <MagicWand className="size-4" aria-hidden />}
          {mine ? "You" : "Chosen for you"}
        </span>
        {a.acceptor && d.changeable && !changing && (
          <Button type="button" variant="outline" size="sm" onClick={() => setChanging(true)}>
            Change
          </Button>
        )}
      </div>
      {changing && <ChangeForm d={d} staged={staged?.to ?? ""} onSave={(to) => batch.stage(d, to)} onDone={() => setChanging(false)} />}
    </li>
  )
}

/** The decisions panel of the conversation: the same decisions, change flow and pending changes as Evidence, in short. */
export function DecisionsPanel({ decisions, a, batch }: { decisions: Decision[]; a: Actions; batch: Batch }) {
  const short = decisionsForShortList(decisions).slice(0, SHOWN)
  return (
    <div className="space-y-4">
      <p className="text-sm font-medium">{decisionsLine(decisions)}</p>
      <PendingChanges decisions={decisions} batch={batch} a={a} />
      {short.length > 0 && (
        <ul aria-label="Recent decisions" className="divide-y">
          {short.map((d) => (
            <Line key={d.id} d={d} a={a} batch={batch} />
          ))}
        </ul>
      )}
      <Link
        to={conversationPath(a.conversation, "evidence/decisions", true)}
        className="text-muted-foreground hover:text-foreground inline-flex min-h-8 items-center gap-1 rounded text-sm font-medium underline-offset-4 outline-none hover:underline focus-visible:outline-2 focus-visible:outline-offset-2"
      >
        All {decisions.length.toLocaleString("en-US")} {decisions.length === 1 ? "decision" : "decisions"}
        <CaretRight className="size-3.5" aria-hidden />
      </Link>
    </div>
  )
}
