import { CheckCircle, ListChecks, Plus, UsersThree, WarningCircle, XCircle } from "@phosphor-icons/react"
import { useState } from "react"
import { Link } from "react-router"

import { api } from "@/api/client"

import type { ProposalRow, ScopedRule, ScorecardPage } from "@/api/types"
import { Alert, AlertDescription, AlertTitle } from "@/components/optics/alert"
import { Button } from "@/components/optics/button"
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

export type SuggestionActions = {
  project: string
  canManage: boolean
  team?: { slug: string; name: string }
  canManageTeam?: boolean
  canReject?: boolean
  onRejected?: () => void
}

type Decision = "project" | "team" | "rejected"

const decisionLabel: Record<Decision, string> = {
  project: "Added as project rule",
  team: "Added as team rule",
  rejected: "Rejected",
}

function proposalKey(p: ProposalRow, i: number) {
  return `${p.name ?? p.kind}-${p.window}-${p.rule ?? i}`
}

function SuggestionActionRow({ actions, proposal, label, approveCmd }: { actions: SuggestionActions; proposal: ProposalRow; label: string; approveCmd: string }) {
  const [pending, setPending] = useState<Decision | null>(null)
  const [decided, setDecided] = useState<Decision | null>(null)
  const [error, setError] = useState<string | null>(null)
  const { project, team } = actions
  const projectPath = `/api/p/${encodeURIComponent(project)}`
  const canAddProject = actions.canManage
  const canAddTeam = actions.canManageTeam === true && team !== undefined
  const canReject = actions.canReject === true && Boolean(proposal.name)

  if (decided) {
    const manage = decided === "project" ? `/p/${encodeURIComponent(project)}/settings/rules` : decided === "team" && team ? `/t/${encodeURIComponent(team.slug)}/rules` : undefined
    return (
      <p className="flex flex-wrap items-center gap-x-3 gap-y-1 pt-1 text-sm" role="status">
        <span className="inline-flex items-center gap-1.5">
          {decided === "rejected" ? <XCircle aria-hidden className="text-muted-foreground size-4" /> : <CheckCircle aria-hidden weight="fill" className="text-success size-4" />}
          {decisionLabel[decided]}
        </span>
        {manage && (
          <Link to={manage} className="text-muted-foreground hover:text-foreground text-xs underline underline-offset-4">
            Manage rules
          </Link>
        )}
      </p>
    )
  }

  async function decide(kind: Decision) {
    setError(null)
    setPending(kind)
    try {
      if (kind === "rejected") {
        await api.postJson(`${projectPath}/rule-suggestions/${encodeURIComponent(proposal.name ?? "")}/reject`, {})
      } else {
        const base = kind === "team" && team ? `/api/t/${encodeURIComponent(team.slug)}` : projectPath
        await api.postJson<ScopedRule>(`${base}/rules`, { title: label, description: proposal.propose, severity: "advisory" })
      }
      setDecided(kind)
      if (kind === "rejected") actions.onRejected?.()
    } catch (err) {
      setError(err instanceof Error && err.message ? err.message : "Could not save. Try again.")
    } finally {
      setPending(null)
    }
  }

  const busy = pending !== null
  const busyLabel = (kind: Decision, idle: string) => (pending === kind ? "Working…" : idle)

  return (
    <div className="space-y-2 pt-1">
      <div className="flex flex-wrap items-center gap-2">
        {canAddProject && (
          <Button type="button" size="sm" disabled={busy} aria-busy={pending === "project"} onClick={() => void decide("project")}>
            <Plus aria-hidden />
            {busyLabel("project", "Add as project rule")}
          </Button>
        )}
        {canAddTeam && (
          <Button type="button" variant="outline" size="sm" disabled={busy} aria-busy={pending === "team"} onClick={() => void decide("team")}>
            <UsersThree aria-hidden />
            {busyLabel("team", "Add as team rule")}
          </Button>
        )}
        {canReject && (
          <Button type="button" variant="ghost" size="sm" disabled={busy} aria-busy={pending === "rejected"} onClick={() => void decide("rejected")}>
            <XCircle aria-hidden />
            {busyLabel("rejected", "Reject")}
          </Button>
        )}
        {proposal.name && !proposal.preview && <CopyButton text={approveCmd} label={`Copy command for ${label}`} />}
      </div>
      {error && (
        <p role="alert" className="text-danger text-sm">
          {error}
        </p>
      )}
    </div>
  )
}

export function RuleSuggestions({ d, id = "rule-suggestions", scope, actions }: { d: Pick<ScorecardPage, "proposals">; id?: string; scope?: string; actions?: SuggestionActions }) {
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
              <li key={proposalKey(p, i)} className="space-y-1 py-4 first:pt-0 last:pb-0">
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
                {p.name && p.status === "proposed" && p.preview && (
                  <p className="text-muted-foreground text-sm [overflow-wrap:anywhere]">
                    Preview only: run <code className="font-mono text-xs">t12 scorecard</code> to write <code className="font-mono text-xs">{p.name}</code> before approving.
                  </p>
                )}
                {p.status === "proposed" &&
                  !p.preview &&
                  (actions ? (
                    <SuggestionActionRow actions={actions} proposal={p} label={label} approveCmd={approveCmd} />
                  ) : (
                    p.name && (
                      <div className="flex items-center gap-1.5">
                        <code className="text-muted-foreground min-w-0 font-mono text-xs [overflow-wrap:anywhere]">{approveCmd}</code>
                        <CopyButton text={approveCmd} label={`Copy command for ${label}`} />
                      </div>
                    )
                  ))}
              </li>
            )
          })}
        </ul>
      )}
    </Tile>
  )
}
