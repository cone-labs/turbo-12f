import { CheckCircle, HandPalm, Key, Rocket, WarningOctagon } from "@phosphor-icons/react"
import { Link } from "react-router"

import type { Approval, InboxItem, ProjectPage } from "@/api/types"
import { CommandApprovals } from "@/components/command-approvals"
import { Confirm } from "@/components/confirm"
import { Button } from "@/components/cone-labs/button"
import { projectNeeds, type Need } from "@/components/project/needs"
import { EmptyLine } from "@/components/project/standing"
import { useLanding } from "@/lib/landing"
import { plainTitle } from "@/lib/text"
import { useActions } from "@/lib/use-actions"
import { cn } from "@/lib/utils"

const rowClass = "relative flex flex-wrap items-center justify-between gap-x-6 gap-y-2 py-3.5 pe-5 ps-7"

function Edge({ danger, warn }: { danger?: boolean; warn?: boolean }) {
  return <span aria-hidden className={cn("absolute inset-y-0 inset-s-0 w-1", danger ? "kerb-danger" : warn ? "bg-warning" : "kerb")} />
}

function KeyRow({ item }: { item: InboxItem }) {
  return (
    <li className={rowClass}>
      <Edge warn />
      <div className="flex min-w-0 flex-1 basis-64 items-center gap-3">
        <Key className="text-warning size-4 shrink-0" aria-hidden />
        <div className="min-w-0 flex-1">
          <p className="truncate font-medium">{item.what}</p>
          <p className="text-muted-foreground font-mono text-xs break-all">{(item.vars ?? []).join(", ")}</p>
        </div>
      </div>
      <Button size="sm" render={<Link to={item.link ?? "/"} />} nativeButton={false}>
        Add key
      </Button>
    </li>
  )
}

function DecisionRow({ need, run, pending }: { need: Extract<Need, { kind: "decision" }>; run: ReturnType<typeof useActions>["run"]; pending: boolean }) {
  const { item } = need
  const landing = useLanding()
  const KindIcon = item.kind === "signoff" ? Rocket : HandPalm
  return (
    <li className={rowClass}>
      <Edge />
      <div className="flex min-w-0 flex-1 basis-64 items-center gap-3">
        <KindIcon className="size-4 shrink-0" aria-hidden />
        <div className="min-w-0 flex-1">
          <Link to={landing(item.request)} className="block truncate font-medium underline-offset-4 hover:underline">
            {plainTitle(item.title)}
          </Link>
          <p className="text-muted-foreground truncate text-sm">{item.kind === "part" ? item.what : "Ready to sign off"}</p>
        </div>
      </div>
      {item.kind === "part" ? (
        <div className="flex items-center gap-2">
          <Button size="sm" disabled={pending} onClick={() => void run(`/api/c/${item.request}/approve`, { lane: item.lane }, "Approved.")}>
            Approve
          </Button>
          <Confirm
            trigger={
              <Button size="sm" variant="outline" disabled={pending}>
                Ask for a change
              </Button>
            }
            title="Ask for a change"
            description="This part goes back for another try with your note."
            confirmLabel="Send back"
            field={{ label: "What should change?" }}
            onConfirm={(note) => run(`/api/c/${item.request}/approve`, { lane: item.lane, sendBack: note }, "Sent back with your note.")}
          />
        </div>
      ) : (
        <Button size="sm" render={<Link to={`/c/${item.request}/signoff`} />} nativeButton={false}>
          Review
        </Button>
      )}
    </li>
  )
}

function StoppedRow({ need }: { need: Extract<Need, { kind: "stopped" }> }) {
  const r = need.request
  const landing = useLanding()
  return (
    <li className={rowClass}>
      <Edge danger />
      <div className="flex min-w-0 flex-1 basis-64 items-center gap-3">
        <WarningOctagon weight="fill" className="text-danger size-4 shrink-0" aria-hidden />
        <div className="min-w-0 flex-1">
          <p className="truncate font-medium">{plainTitle(r.title)}</p>
          <p className="text-muted-foreground line-clamp-1 text-sm text-pretty">{r.now}</p>
        </div>
      </div>
      <Button size="sm" variant="outline" render={<Link to={landing(r.id)} />} nativeButton={false}>
        See what stopped
      </Button>
    </li>
  )
}

export function NeedsYouBand({
  d,
  approvals,
  canStart,
  onChanged,
}: {
  d: Pick<ProjectPage, "inbox" | "requests">
  approvals: Approval[]
  canStart: boolean
  onChanged: () => void
}) {
  const { pending, run } = useActions(onChanged)
  const needs = projectNeeds(d)
  const total = needs.length + approvals.length
  const decisions = needs.filter((n) => n.kind === "decision")
  const stopped = needs.filter((n) => n.kind === "stopped")

  return (
    <section aria-labelledby="needs-you">
      <h2 id="needs-you" className="text-muted-foreground flex items-baseline gap-2 px-5 pt-4 pb-1 text-sm font-semibold">
        Needs you
        {total > 0 && <span className="text-xs font-normal tabular-nums">{total}</span>}
      </h2>
      {total === 0 ? (
        <div className="py-3.5 pe-5 ps-7">
          <EmptyLine icon={CheckCircle} tone="success">
            {d.requests.length === 0 && canStart ? "Nothing yet" : "Nothing is waiting for you"}
          </EmptyLine>
        </div>
      ) : (
        <div className="divide-y">
          {stopped.length > 0 && (
            <ul className="divide-y">
              {stopped.map((need) => (
                <StoppedRow key={need.key} need={need} />
              ))}
            </ul>
          )}
          {decisions.length > 0 && (
            <ul className="divide-y">
              {decisions.map((need) =>
                need.item.kind === "key" ? (
                  <KeyRow key={need.key} item={need.item} />
                ) : (
                  <DecisionRow key={need.key} need={need} run={run} pending={pending} />
                ),
              )}
            </ul>
          )}
          {approvals.length > 0 && (
            <div className="relative">
              <Edge />
              {decisions.length + stopped.length > 0 && (
                <h3 className="text-muted-foreground flex items-baseline gap-2 pt-3 pe-5 pb-1 ps-7 text-xs font-medium">
                  Commands
                  <span className="tabular-nums">{approvals.length}</span>
                </h3>
              )}
              <CommandApprovals items={approvals} showRequest flush />
            </div>
          )}
        </div>
      )}
    </section>
  )
}

export function NeedsYou(props: {
  d: Pick<ProjectPage, "inbox" | "requests">
  approvals: Approval[]
  canStart: boolean
  onChanged: () => void
}) {
  return (
    <div className="bg-card overflow-hidden rounded-xl border shadow-xs">
      <NeedsYouBand {...props} />
    </div>
  )
}
