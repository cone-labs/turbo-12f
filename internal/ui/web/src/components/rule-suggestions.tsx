import { ListChecks, WarningCircle } from "@phosphor-icons/react"

import type { ScorecardPage } from "@/api/types"
import { Alert, AlertDescription, AlertTitle } from "@/components/optics/alert"
import { toneClasses, type Tone } from "@/components/status"
import { plural } from "@/components/telemetry/section"
import { ClampText, CopyButton, Tile } from "@/components/ui-kit"
import { formatNumber, formatPercent } from "@/lib/format"
import { cn } from "@/lib/utils"

const proposalLook: Record<string, { label: string; tone: Tone }> = {
  proposed: { label: "Proposed", tone: "warn" },
  pending: { label: "Pending", tone: "warn" },
  approved: { label: "Approved", tone: "success" },
  applied: { label: "Applied", tone: "success" },
  rejected: { label: "Rejected", tone: "neutral" },
}

function ProposalStatus({ status }: { status: string }) {
  const look = proposalLook[status] ?? { label: status, tone: "neutral" as Tone }
  if (status === "proposed" || status === "pending") {
    return <span className={cn("rounded-full px-2 py-0.5 text-xs font-medium", toneClasses[look.tone].chip)}>{look.label}</span>
  }
  return (
    <span className="text-muted-foreground inline-flex items-center gap-1.5 text-xs">
      <span aria-hidden className={cn("size-2 rounded-full", toneClasses[look.tone].dot)} />
      {look.label}
    </span>
  )
}

export function RuleSuggestionErrors({ errors }: { errors?: string[] }) {
  if (!errors || errors.length === 0) return null
  return (
    <Alert variant="destructive" role="status">
      <WarningCircle aria-hidden />
      <AlertTitle>Rule suggestions could not be fully loaded or saved</AlertTitle>
      <AlertDescription>
        <ul className="list-disc space-y-0.5 pl-4 text-xs">
          {errors.map((e) => (
            <li key={e}>{e}</li>
          ))}
        </ul>
      </AlertDescription>
    </Alert>
  )
}

export function RuleSuggestions({ d, id = "rule-suggestions", scope }: { d: Pick<ScorecardPage, "proposals">; id?: string; scope?: string }) {
  const waiting = d.proposals.filter((p) => p.status === "proposed").length
  const meta = [scope, waiting > 0 ? `${waiting} waiting` : undefined].filter(Boolean).join(" · ") || undefined
  return (
    <Tile id={id} title="Rule suggestions" meta={meta}>
      {d.proposals.length === 0 ? (
        <p className="text-muted-foreground flex items-center gap-2 text-sm">
          <ListChecks className="size-4" aria-hidden /> Nothing to change
        </p>
      ) : (
        <ul className="divide-y">
          {d.proposals.map((p, i) => {
            const label = p.rule || p.kind
            const counts = p.kind.startsWith("guardrail-")
              ? p.bad > 0
                ? `${plural(p.bad, "finding")} in ${plural(p.count, "run")}`
                : `Seen in ${plural(p.count, "run")}`
              : `${formatNumber(p.bad)}/${formatNumber(p.count)} overturned, ${formatPercent(p.ratio)}`
            const approveCmd = p.name ? `t12 rules approve --proposal ${p.name}` : ""
            return (
              <li key={`${p.name ?? p.kind}-${p.window}-${p.rule ?? i}`} className="space-y-1 py-3 first:pt-0 last:pb-0">
                <p className="flex flex-wrap items-center gap-2 text-sm">
                  <code className="font-mono text-xs [overflow-wrap:anywhere]">{label}</code>
                  <ProposalStatus status={p.status} />
                  {p.manifesto?.map((m) => (
                    <span key={m} className="text-muted-foreground font-mono text-xs">
                      {m}
                    </span>
                  ))}
                </p>
                <ClampText text={p.propose} title={label} lines={2} className="text-sm" />
                <p className="text-muted-foreground text-sm tabular-nums">
                  {counts}
                  {p.window ? ` · Window ${p.window}` : ""}
                </p>
                {p.name &&
                  p.status === "proposed" &&
                  (p.preview ? (
                    <p className="text-muted-foreground text-sm [overflow-wrap:anywhere]">
                      Preview only: run <code className="font-mono text-xs">t12 scorecard</code> to write <code className="font-mono text-xs">{p.name}</code> before approving.
                    </p>
                  ) : (
                    <div className="flex items-center gap-1.5">
                      <code className="text-muted-foreground min-w-0 font-mono text-xs [overflow-wrap:anywhere]">{approveCmd}</code>
                      <CopyButton text={approveCmd} label={`Copy command for ${label}`} />
                    </div>
                  ))}
              </li>
            )
          })}
        </ul>
      )}
    </Tile>
  )
}
