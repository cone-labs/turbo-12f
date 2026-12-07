import { FileText } from "@phosphor-icons/react"
import { Link } from "react-router"

import type { Lane, MustHaveStatus } from "@/api/types"
import { findingsFromReason } from "@/components/conversation/blocker"
import { proofPath, useCapped } from "@/components/evidence/anchor"
import { MoreButton, ProofLink, Row } from "@/components/evidence/frame"
import { planHeadline } from "@/components/evidence/summary"
import { Markdown } from "@/components/markdown"
import { Badge } from "@/components/cone-labs/badge"
import { Button } from "@/components/cone-labs/button"
import { Tip } from "@/components/cone-labs/tooltip"
import { stateInfo, StatusDot, toneClasses } from "@/components/status"
import { TitleTip } from "@/components/title-tip"
import { Tile } from "@/components/ui-kit"
import { conversationPath } from "@/lib/request-tabs"
import { cn } from "@/lib/utils"

export type PlanData = { confirmed: boolean; text: string | null; understood: MustHaveStatus[]; lanes: Lane[] }

function PartLine({ lane, conversation, detailed }: { lane: Lane; conversation: string; detailed: boolean }) {
  const info = stateInfo(lane.state)
  const attention = info.tone === "danger" ? "failed" : lane.state === "Waiting for your OK" ? "needs-you" : undefined
  const ready = info.tone === "success"
  const reason = !ready && lane.reason ? findingsFromReason(lane.reason, lane.lane, lane.title)[0]?.message : undefined
  return (
    <Row
      edge={attention}
      icon={<info.icon className={cn("size-4", toneClasses[info.tone].text)} weight={ready ? "fill" : "bold"} aria-label={lane.state} />}
      trailing={attention || detailed ? <ProofLink to={proofPath(conversation, "factory", `part-${lane.lane}`)}>{attention ? "See why" : "Steps"}</ProofLink> : null}
    >
      <p className="text-sm leading-snug font-medium [overflow-wrap:anywhere]">{lane.title}</p>
      {(!ready || detailed) && (
        <p className="text-muted-foreground mt-0.5 flex flex-wrap items-baseline gap-x-2 text-xs">
          {!ready && <span className={cn("font-medium", toneClasses[info.tone].text)}>{lane.state}</span>}
          {detailed && (
            <Tip label="Part id">
              <span className="font-mono [overflow-wrap:anywhere]">{lane.lane}</span>
            </Tip>
          )}
        </p>
      )}
      {reason && (
        <TitleTip shown={reason} clamped className="text-muted-foreground mt-0.5 line-clamp-2 rounded-sm text-xs [overflow-wrap:anywhere]">
          {reason}
        </TitleTip>
      )}
    </Row>
  )
}

function PlanText({ text }: { text: string | null }) {
  return (
    <Tile id="written-plan" title="The plan in plain words" icon={<FileText className="size-4" aria-hidden />}>
      {text?.trim() ? (
        <details className="min-w-0">
          <summary className="min-h-7 w-fit rounded-sm py-2 text-sm font-medium">Read the whole plan</summary>
          <div className="border-t pt-3">
            <Markdown className="mx-auto max-w-[68ch] text-sm [overflow-wrap:anywhere] [&_h1]:text-xl [&_h2]:text-base [&_li]:leading-6 [&_p]:my-1.5 [&_p]:leading-6">{text}</Markdown>
          </div>
        </details>
      ) : <p className="text-muted-foreground text-sm">There is no written plan.</p>}
    </Tile>
  )
}

function Understood({ items }: { items: MustHaveStatus[] }) {
  return (
    <Tile id="plan-understood" title="What the factory understood" meta={items.length}>
      <dl className="grid divide-y">
        {items.map((m) => (
          <div key={m.key} className="grid gap-0.5 py-2 first:pt-0 last:pb-0">
            <dt className="text-muted-foreground text-xs [overflow-wrap:anywhere]">{m.label}</dt>
            <dd className="text-sm [overflow-wrap:anywhere]">{m.summary || "Given"}</dd>
          </div>
        ))}
      </dl>
    </Tile>
  )
}

export function PlanView({ conversation, detailed, plan }: { conversation: string; detailed: boolean; plan: PlanData }) {
  const head = planHeadline(plan.lanes, plan.confirmed)
  const lanes = plan.lanes.toSorted((a, b) => stateInfo(a.state).rank - stateInfo(b.state).rank)
  const { visible, hidden, open, toggle } = useCapped(lanes, detailed ? lanes.length : 5)
  const confirm = !plan.confirmed && plan.lanes.length === 0
  return (
    <div className="grid gap-4">
      <Tile
        id="plan-summary"
        title="Summary"
        action={<Badge variant="outline"><StatusDot tone={plan.confirmed ? "success" : "warn"} />{plan.confirmed ? "Confirmed" : "Draft"}</Badge>}
      >
        {lanes.length > 0 && <p className="text-base font-medium text-pretty">{head.headline}</p>}
        {head.sub && <p className="text-muted-foreground text-sm text-pretty">{head.sub}</p>}
        {confirm && (
          <div>
            <Button render={<Link to={conversationPath(conversation, "")} />} size="lg">
              Review and confirm
            </Button>
          </div>
        )}
      </Tile>
      {lanes.length > 0 && (
        <Tile id="plan-parts" title="Parts" meta={lanes.length}>
          <ul aria-label="Parts" className={cn("-mx-4 divide-y", (detailed || (!hidden && !open)) && "-mb-4")}>
            {visible.map((l) => (
              <PartLine key={l.lane} lane={l} conversation={conversation} detailed={detailed} />
            ))}
          </ul>
          {!detailed && <MoreButton hidden={hidden} open={open} noun={hidden === 1 ? "part" : "parts"} onClick={toggle} />}
        </Tile>
      )}
      {detailed && plan.understood.length > 0 ? (
        <div className="grid items-start gap-4 @5xl/main:grid-cols-[minmax(0,1fr)_22rem]">
          <PlanText text={plan.text} />
          <Understood items={plan.understood} />
        </div>
      ) : <PlanText text={plan.text} />}
    </div>
  )
}
