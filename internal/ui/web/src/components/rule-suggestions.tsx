import { CheckCircle, Copy, DotsThree, ListChecks, Plus, UsersThree, WarningCircle, XCircle, type Icon } from "@phosphor-icons/react"
import { useEffect, useRef, useState } from "react"
import { Link } from "react-router"

import { api } from "@/api/client"

import type { ProposalRow, ScopedRule, ScorecardPage } from "@/api/types"
import { Alert, AlertDescription, AlertTitle } from "@/components/cone-labs/alert"
import { Button } from "@/components/cone-labs/button"
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from "@/components/cone-labs/dropdown-menu"
import { Tip } from "@/components/cone-labs/tooltip"
import { toneClasses, type Tone } from "@/components/status"
import { plural } from "@/components/telemetry/section"
import { ClampText, CopyButton, copyText, Tile } from "@/components/ui-kit"
import { formatNumber, formatPercent } from "@/lib/format"
import { cn } from "@/lib/utils"

const proposalLook: Record<string, { label: string; tone: Tone }> = {
  proposed: { label: "Proposed", tone: "warn" },
  pending: { label: "Pending", tone: "warn" },
  approved: { label: "Approved", tone: "success" },
  applied: { label: "Applied", tone: "success" },
  rejected: { label: "Rejected", tone: "neutral" },
}

export function isWaitingProposal(status: string) {
  return status === "proposed" || status === "pending"
}

function ProposalStatus({ status }: { status: string }) {
  const look = proposalLook[status] ?? { label: status, tone: "neutral" as Tone }
  if (isWaitingProposal(status)) {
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
        <ul className="list-disc space-y-0.5 ps-4 text-xs">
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

const primaryActionMeta: Record<Decision, { label: string; icon: Icon; variant: "default" | "outline" }> = {
  project: { label: "Add as project rule", icon: Plus, variant: "default" },
  team: { label: "Add as team rule", icon: UsersThree, variant: "default" },
  rejected: { label: "Reject", icon: XCircle, variant: "outline" },
}

function proposalKey(p: ProposalRow, i: number) {
  return `${p.name ?? p.kind}-${p.window}-${p.rule ?? i}`
}

function CommandFallback({ cmd, label }: { cmd: string; label: string }) {
  return (
    <div className="flex items-center gap-1.5">
      <code className="text-muted-foreground min-w-0 font-mono text-xs [overflow-wrap:anywhere]">{cmd}</code>
      <CopyButton text={cmd} label={`Copy command for ${label}`} />
    </div>
  )
}

function SuggestionActionRow({ actions, proposal, label, approveCmd }: { actions: SuggestionActions; proposal: ProposalRow; label: string; approveCmd: string }) {
  const [pending, setPending] = useState<Decision | null>(null)
  const [decided, setDecided] = useState<Decision | null>(null)
  const [error, setError] = useState<string | null>(null)
  const statusRef = useRef<HTMLParagraphElement>(null)
  const manageLinkRef = useRef<HTMLAnchorElement>(null)
  const wasDecided = useRef(false)
  const { project, team } = actions
  const projectPath = `/api/p/${encodeURIComponent(project)}`
  const canAddProject = actions.canManage
  const canAddTeam = actions.canManageTeam === true && team !== undefined
  const canReject = actions.canReject === true && Boolean(proposal.name)
  const hasCommand = Boolean(proposal.name && !proposal.preview)
  const primary: Decision | null = canAddProject ? "project" : canAddTeam ? "team" : canReject ? "rejected" : null

  useEffect(() => {
    if (decided && !wasDecided.current) {
      if (manageLinkRef.current) manageLinkRef.current.focus()
      else statusRef.current?.focus()
    }
    wasDecided.current = decided !== null
  }, [decided])

  if (decided) {
    const manage = decided === "project" ? `/p/${encodeURIComponent(project)}/settings/rules` : decided === "team" && team ? `/t/${encodeURIComponent(team.slug)}/rules` : undefined
    return (
      <p ref={statusRef} tabIndex={manage ? undefined : -1} className="flex flex-wrap items-center gap-x-3 gap-y-1 pt-1 text-sm" role="status">
        <span className="inline-flex items-center gap-1.5">
          {decided === "rejected" ? <XCircle aria-hidden className="text-muted-foreground size-4" /> : <CheckCircle aria-hidden weight="fill" className="text-success size-4" />}
          {decisionLabel[decided]}
        </span>
        {manage && (
          <Link ref={manageLinkRef} to={manage} className="text-muted-foreground hover:text-foreground rounded-xs text-xs underline underline-offset-4">
            Manage rules
          </Link>
        )}
      </p>
    )
  }

  if (primary === null) {
    return hasCommand ? <CommandFallback cmd={approveCmd} label={label} /> : null
  }

  async function decide(kind: Decision) {
    setError(null)
    setPending(kind)
    try {
      if (kind === "rejected") {
        await api.postJson(`${projectPath}/rule-suggestions/${encodeURIComponent(proposal.name ?? "")}/reject`, {})
      } else {
        const base = kind === "team" && team ? `/api/t/${encodeURIComponent(team.slug)}` : projectPath
        await api.postJson<ScopedRule>(`${base}/rules`, {
          title: label,
          description: proposal.propose,
          severity: "advisory",
          sourceProposal: proposal.name || proposal.rule || proposal.kind,
        })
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
  const primaryMeta = primaryActionMeta[primary]
  const showTeamMenuItem = canAddTeam && primary !== "team"
  const showRejectMenuItem = canReject && primary !== "rejected"
  const hasMenu = showTeamMenuItem || hasCommand || showRejectMenuItem

  const primaryText = pending === primary ? "Working…" : primaryMeta.label

  return (
    <div className="space-y-2 pt-1">
      <div className="flex flex-wrap items-center gap-2">
        <Button
          type="button"
          variant={primaryMeta.variant}
          size="sm"
          aria-label={`${primaryText} for ${label}`}
          disabled={busy}
          focusableWhenDisabled
          aria-busy={pending === primary}
          onClick={() => void decide(primary)}
        >
          <primaryMeta.icon aria-hidden />
          {primaryText}
        </Button>
        {hasMenu && (
          <DropdownMenu>
            <Tip label={pending && pending !== primary ? "Working…" : `More actions for ${label}`}>
              <DropdownMenuTrigger
                render={
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    aria-label={`More actions for ${label}`}
                    disabled={busy}
                    focusableWhenDisabled
                    aria-busy={pending !== null && pending !== primary}
                  >
                    <DotsThree weight="bold" aria-hidden />
                  </Button>
                }
              />
            </Tip>
            <DropdownMenuContent align="end" className="min-w-48">
              {showTeamMenuItem && (
                <DropdownMenuItem onClick={() => void decide("team")}>
                  <UsersThree aria-hidden />
                  Add as team rule
                </DropdownMenuItem>
              )}
              {hasCommand && (
                <DropdownMenuItem onClick={() => copyText(approveCmd)}>
                  <Copy aria-hidden />
                  Copy command
                </DropdownMenuItem>
              )}
              {showRejectMenuItem && (
                <>
                  {(showTeamMenuItem || hasCommand) && <DropdownMenuSeparator />}
                  <DropdownMenuItem variant="destructive" onClick={() => void decide("rejected")}>
                    <XCircle aria-hidden />
                    Reject
                  </DropdownMenuItem>
                </>
              )}
            </DropdownMenuContent>
          </DropdownMenu>
        )}
      </div>
      {error && (
        <p role="alert" className="text-danger flex items-center gap-1.5 text-sm">
          <WarningCircle aria-hidden className="size-4 shrink-0" />
          <span>{error}</span>
        </p>
      )}
    </div>
  )
}

const proposalRank: Record<string, number> = {
  proposed: 0,
  pending: 0,
  approved: 1,
  applied: 1,
  rejected: 2,
}

export function RuleSuggestions({ d, id = "rule-suggestions", scope, actions }: { d: Pick<ScorecardPage, "proposals">; id?: string; scope?: string; actions?: SuggestionActions }) {
  const proposals = d.proposals.toSorted((a, b) => (proposalRank[a.status] ?? 2) - (proposalRank[b.status] ?? 2))
  const waiting = proposals.filter((p) => isWaitingProposal(p.status)).length
  const meta = [scope, waiting > 0 ? `${waiting} waiting` : undefined].filter(Boolean).join(" · ") || undefined
  return (
    <Tile id={id} title="Rule suggestions" meta={meta}>
      {proposals.length === 0 ? (
        <p className="text-muted-foreground flex items-center gap-2 text-sm">
          <ListChecks className="size-4" aria-hidden /> Nothing to change
        </p>
      ) : (
        <ul className="divide-y">
          {proposals.map((p, i) => {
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
                {p.name && isWaitingProposal(p.status) && p.preview && (
                  <p className="text-muted-foreground text-sm [overflow-wrap:anywhere]">
                    Preview only: run <code className="font-mono text-xs">t12 scorecard</code> to write <code className="font-mono text-xs">{p.name}</code> before approving.
                  </p>
                )}
                {isWaitingProposal(p.status) &&
                  !p.preview &&
                  (actions ? (
                    <SuggestionActionRow actions={actions} proposal={p} label={label} approveCmd={approveCmd} />
                  ) : (
                    p.name && <CommandFallback cmd={approveCmd} label={label} />
                  ))}
              </li>
            )
          })}
        </ul>
      )}
    </Tile>
  )
}
