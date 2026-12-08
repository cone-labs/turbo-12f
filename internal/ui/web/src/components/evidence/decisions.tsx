import { ArrowRight, MagicWand, PencilSimple, Scales, User } from "@phosphor-icons/react"
import { useState } from "react"
import { Link } from "react-router"

import { JsonBody } from "@/api/client"
import { Confirm } from "@/components/confirm"
import { useAnchor, proofPath, useCapped } from "@/components/evidence/anchor"
import { Brief, EvidenceHeadline, MoreButton, NoMatch, ProofLink, Row, Rows, Section } from "@/components/evidence/frame"
import { decider, decisionKind, decisionsForShortList, decisionsHeadline, type Decision } from "@/components/evidence/summary"
import { Button } from "@/components/cone-labs/button"
import { EmptyState } from "@/components/empty-state"
import { Input } from "@/components/cone-labs/input"
import { Label } from "@/components/cone-labs/label"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/cone-labs/table"
import { StepLabel } from "@/components/step-name"
import { SearchInput } from "@/components/ui-kit"
import { matches } from "@/lib/format"
import { stageChange, unstageChange, type PendingChange } from "@/lib/pending-changes"
import { conversationPath } from "@/lib/request-tabs"
import type { RunAction } from "@/lib/use-actions"
import { cn } from "@/lib/utils"

export type Actions = {
  acceptor: boolean
  busy: boolean
  confirmed: boolean
  pending: boolean
  run: RunAction
  conversation: string
  maxChanges: number
  onNavigate?: (newId: string) => void
}

export type Batch = { changes: PendingChange[]; stage: (d: Decision, to: string) => void; undo: (decision: string) => void; clear: () => void }

export function useBatch(): Batch {
  const [changes, setChanges] = useState<PendingChange[]>([])
  return {
    changes,
    stage: (d, to) => setChanges((list) => stageChange(list, { decision: d.id, to }, d.choice)),
    undo: (decision) => setChanges((list) => unstageChange(list, decision)),
    clear: () => setChanges([]),
  }
}

const BUSY_CHANGE_TIP = "Wait for the running step to finish before sending changes."

const changes = (n: number) => `${n.toLocaleString("en-US")} ${n === 1 ? "change" : "changes"}`

export function ChangeForm({ d, staged, onSave, onDone }: { d: Decision; staged: string; onSave: (to: string) => void; onDone: () => void }) {
  const [to, setTo] = useState(staged)
  const inputId = `change-${d.id}`
  return (
    <form
      className="mt-3 flex flex-wrap items-end gap-2"
      onSubmit={(e) => {
        e.preventDefault()
        onSave(to)
        onDone()
      }}
    >
      <div className="grid min-w-48 flex-1 gap-1.5">
        <Label htmlFor={inputId}>Change this to</Label>
        <Input id={inputId} value={to} onChange={(e) => setTo(e.target.value)} required autoComplete="off" list={`${inputId}-options`} autoFocus />
        <datalist id={`${inputId}-options`}>
          {d.options.map((o) => (
            <option key={o} value={o} />
          ))}
        </datalist>
      </div>
      <Button type="submit" variant="secondary">
        Add change
      </Button>
      <Button type="button" variant="ghost" onClick={onDone}>
        Cancel
      </Button>
    </form>
  )
}

export function ChangeTo({ from, to, className }: { from: string; to: string; className?: string }) {
  return (
    <p className={cn("flex flex-wrap items-center gap-x-1.5 text-sm [overflow-wrap:anywhere]", className)}>
      <span className="text-muted-foreground line-through">{from}</span>
      <ArrowRight className="text-muted-foreground size-3.5 shrink-0" aria-label="becomes" />
      <span className="font-medium">{to}</span>
    </p>
  )
}

export function PendingChanges({ decisions, batch, a }: { decisions: Decision[]; batch: Batch; a: Actions }) {
  const n = batch.changes.length
  if (n === 0) return null
  const byId = new Map(decisions.map((d) => [d.id, d]))
  const over = n > a.maxChanges
  const tip = a.busy ? BUSY_CHANGE_TIP : over ? `Send at most ${a.maxChanges} changes at once.` : undefined
  const send = () =>
    a.run(
      `/api/c/${a.conversation}/changes`,
      new JsonBody({ changes: batch.changes }),
      a.confirmed ? "Follow-up conversation started. Confirm it there and one new run builds every change." : "Changes sent.",
      (res) => {
        batch.clear()
        if (res.new_request) {
          a.onNavigate?.(res.new_request)
          return false
        }
      },
    )
  return (
    <Section
      title="Pending changes"
      count={n}
      action={
        <Confirm
          trigger={
            <Button type="button" disabled={a.busy || a.pending || over} focusableWhenDisabled={Boolean(tip)}>
              Review {changes(n)}
            </Button>
          }
          triggerTip={tip}
          disabled={a.busy || a.pending || over}
          title={`Send ${changes(n)}?`}
          description={
            a.confirmed
              ? "The plan is already confirmed, so this starts one follow-up conversation with every change. One new run starts after you confirm it there."
              : "The factory reworks the plan with every change in one turn."
          }
          confirmLabel={`Send ${changes(n)}`}
          onConfirm={send}
        >
          <ul aria-label="Changes to send" className="max-h-[50dvh] divide-y overflow-y-auto rounded-lg border">
            {batch.changes.map((c) => {
              const d = byId.get(c.decision)
              return (
                <li key={c.decision} className="space-y-0.5 px-3 py-2">
                  <p className="text-muted-foreground text-xs [overflow-wrap:anywhere]">{d?.question ?? c.decision}</p>
                  <ChangeTo from={d?.choice ?? ""} to={c.to} />
                </li>
              )
            })}
          </ul>
        </Confirm>
      }
    >
      <Rows label="Pending changes">
        {batch.changes.map((c) => {
          const d = byId.get(c.decision)
          const question = d?.question ?? c.decision
          return (
            <Row
              key={c.decision}
              icon={<PencilSimple className="text-muted-foreground size-4" aria-hidden />}
              trailing={
                <Button type="button" variant="ghost" size="sm" aria-label={`Undo change: ${question}`} onClick={() => batch.undo(c.decision)}>
                  Undo
                </Button>
              }
            >
              <Brief text={question} lines={1} className="text-muted-foreground text-xs" />
              <ChangeTo from={d?.choice ?? ""} to={c.to} className="mt-0.5" />
            </Row>
          )
        })}
      </Rows>
    </Section>
  )
}

function Decider({ by, me }: { by: string; me: string }) {
  const who = decider(by)
  if (who.kind === "role") return <StepLabel id={who.name} className="text-xs" />
  if (who.kind === "person")
    return (
      <span className="inline-flex items-center gap-1.5 text-xs">
        <User className="size-4" aria-hidden />
        {who.name === me ? "You" : who.name.split("@")[0]}
      </span>
    )
  return <span className="text-xs capitalize">{who.name}</span>
}

function DecisionLine({ d, a, batch }: { d: Decision; a: Actions; batch: Batch }) {
  const [changing, setChanging] = useState(false)
  const mine = decisionKind(d) === "by-you"
  const staged = batch.changes.find((c) => c.decision === d.id)
  return (
    <Row
      icon={mine ? <User className="size-4" aria-label="You decided" /> : <MagicWand className="text-muted-foreground size-4" aria-label="Chosen for you" />}
      trailing={
        <>
          {a.acceptor && d.changeable && !changing && (
            <Button type="button" variant="outline" size="sm" onClick={() => setChanging(true)}>
              Change
            </Button>
          )}
          <ProofLink to={proofPath(a.conversation, "decisions", `d-${d.id}`)} />
        </>
      }
    >
      <Brief text={d.question} className="text-sm leading-snug font-medium" />
      {staged ? <ChangeTo from={d.choice} to={staged.to} className="mt-0.5" /> : <Brief text={d.choice} className="mt-0.5 text-sm leading-snug" />}
      {d.reason && <Brief text={d.reason} className="text-muted-foreground mt-1 text-xs" />}
      {changing && <ChangeForm d={d} staged={staged?.to ?? ""} onSave={(to) => batch.stage(d, to)} onDone={() => setChanging(false)} />}
    </Row>
  )
}

function NoDecisions({ conversation }: { conversation: string }) {
  return (
    <EmptyState
      icon={Scales}
      title="No decisions yet"
      description="When a choice is made for you, it is kept here with the reason."
      action={
        <Button render={<Link to={conversationPath(conversation, "evidence/plan")} />} variant="outline">
          See the plan
        </Button>
      }
    />
  )
}

export function DecisionsSimple({ decisions, a, team, batch }: { decisions: Decision[]; a: Actions; team: number; batch: Batch }) {
  const head = decisionsHeadline(decisions)
  const { visible, hidden, open, toggle } = useCapped(decisionsForShortList(decisions), 5)
  if (decisions.length === 0) return <NoDecisions conversation={a.conversation} />
  return (
    <div className="mx-auto max-w-4xl space-y-4">
      <EvidenceHeadline
        {...head}
        action={
          team > 0 && (
            <Button render={<Link to={conversationPath(a.conversation, "evidence/decisions", true)} />} variant="outline">
              All {decisions.length.toLocaleString("en-US")} decisions
            </Button>
          )
        }
      />
      <PendingChanges decisions={decisions} batch={batch} a={a} />
      {visible.length > 0 && (
        <>
          <Rows label="Decisions">
            {visible.map((d) => (
              <DecisionLine key={d.id} d={d} a={a} batch={batch} />
            ))}
          </Rows>
          <MoreButton hidden={hidden} open={open} noun={hidden === 1 ? "decision" : "decisions"} onClick={toggle} />
        </>
      )}
    </div>
  )
}

function DecisionRow({ d, a, me, active, batch }: { d: Decision; a: Actions; me: string; active: boolean; batch: Batch }) {
  const [changing, setChanging] = useState(false)
  const kind = decisionKind(d)
  const staged = batch.changes.find((c) => c.decision === d.id)
  return (
    <TableRow
      id={`d-${d.id}`}
      className={cn(
        "scroll-mt-4",
        active && "bg-accent/50",
        "@max-2xl/main:grid @max-2xl/main:grid-cols-[minmax(0,1fr)_auto] @max-2xl/main:items-center @max-2xl/main:gap-x-3 @max-2xl/main:gap-y-1.5 @max-2xl/main:px-4 @max-2xl/main:py-3",
      )}
    >
      <TableCell className="min-w-40 align-top whitespace-normal @max-2xl/main:contents">
        <p className="text-sm leading-snug [overflow-wrap:anywhere] @max-2xl/main:text-muted-foreground @max-2xl/main:order-1 @max-2xl/main:col-span-2 @max-2xl/main:text-xs">{d.question}</p>
        {d.options.length > 0 && (
          <details className="text-muted-foreground mt-1.5 text-xs @max-2xl/main:order-6 @max-2xl/main:col-span-2 @max-2xl/main:mt-0">
            <summary className="hover:text-foreground select-none">{d.options.length} options</summary>
            <ul className="mt-1 list-disc space-y-0.5 ps-4">
              {d.options.map((o) => (
                <li key={o} className={cn("break-words", o === d.choice && "text-foreground font-medium")}>
                  {o}
                </li>
              ))}
            </ul>
          </details>
        )}
      </TableCell>
      <TableCell className="min-w-48 align-top font-medium whitespace-normal @max-2xl/main:contents">
        {staged ? (
          <ChangeTo from={d.choice} to={staged.to} className="font-normal @max-2xl/main:order-2 @max-2xl/main:col-span-2" />
        ) : (
          <p className="[overflow-wrap:anywhere] @max-2xl/main:order-2 @max-2xl/main:col-span-2">{d.choice}</p>
        )}
        {a.acceptor && d.changeable && !changing && (
          <Button type="button" variant="outline" size="sm" className="mt-2 @max-2xl/main:order-5 @max-2xl/main:mt-0" onClick={() => setChanging(true)}>
            Change
          </Button>
        )}
        {changing && (
          <div className="@max-2xl/main:order-7 @max-2xl/main:col-span-2">
            <ChangeForm d={d} staged={staged?.to ?? ""} onSave={(to) => batch.stage(d, to)} onDone={() => setChanging(false)} />
          </div>
        )}
      </TableCell>
      <TableCell className="text-muted-foreground min-w-48 align-top text-sm whitespace-normal [overflow-wrap:anywhere] @max-2xl/main:order-3 @max-2xl/main:col-span-2 @max-2xl/main:block @max-2xl/main:min-w-0 @max-2xl/main:p-0 @max-2xl/main:text-xs">
        {d.reason}
      </TableCell>
      <TableCell className="min-w-32 align-top whitespace-normal @max-2xl/main:order-4 @max-2xl/main:min-w-0 @max-2xl/main:p-0">
        <Decider by={d.by} me={me} />
        {kind === "for-you" && <p className="text-muted-foreground mt-1 text-xs @max-2xl/main:mt-0.5">Chosen for you</p>}
      </TableCell>
    </TableRow>
  )
}

export function DecisionsDetailed({ decisions, a, me, batch }: { decisions: Decision[]; a: Actions; me: string; batch: Batch }) {
  const head = decisionsHeadline(decisions)
  const [text, setText] = useState("")
  const active = useAnchor(true)
  const rows = decisions.filter((d) => matches(text, d.question, d.choice, d.reason, d.by, ...d.options))
  if (decisions.length === 0) return <NoDecisions conversation={a.conversation} />
  return (
    <div className="space-y-4">
      <EvidenceHeadline {...head} />
      <PendingChanges decisions={decisions} batch={batch} a={a} />
      <div className="flex flex-wrap items-center gap-3">
        <SearchInput value={text} onChange={setText} label="Search decisions" placeholder="Search decisions" className="w-full @2xl/main:w-72" />
        <span className="text-muted-foreground text-sm tabular-nums" aria-live="polite">
          {rows.length.toLocaleString("en-US")} of {decisions.length.toLocaleString("en-US")}
        </span>
      </div>
      {rows.length === 0 ? (
        <NoMatch noun="decision" onClear={() => setText("")} />
      ) : (
        <div className="overflow-hidden rounded-xl border">
          <Table containerLabel="Decisions">
            <TableHeader className="@max-2xl/main:hidden">
              <TableRow>
                <TableHead>Question</TableHead>
                <TableHead>Chosen</TableHead>
                <TableHead>Why</TableHead>
                <TableHead>Decided by</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {rows.map((d) => (
                <DecisionRow key={d.id} d={d} a={a} me={me} active={active === `d-${d.id}`} batch={batch} />
              ))}
            </TableBody>
          </Table>
        </div>
      )}
    </div>
  )
}
