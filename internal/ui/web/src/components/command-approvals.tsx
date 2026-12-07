import { Check, Prohibit, TerminalWindow } from "@phosphor-icons/react"
import { useId, useState, type FormEvent } from "react"
import { Link } from "react-router"

import { decideCommand } from "@/api/observer"
import type { Approval, CommandDecision } from "@/api/types"
import { Button } from "@/components/cone-labs/button"
import { Input } from "@/components/cone-labs/input"
import { Label } from "@/components/cone-labs/label"
import { toast } from "@/components/cone-labs/sonner"
import { formatAgoAt } from "@/lib/format"
import { requestPath, type TabSlug } from "@/lib/request-tabs"
import { useApp } from "@/lib/store"
import { plainTitle } from "@/lib/text"
import { cn } from "@/lib/utils"
import { Tip } from "@/components/cone-labs/tooltip"

const decidedText: Record<CommandDecision, (reason: string) => string> = {
  allow: () => "Approved. The command runs now.",
  deny: (reason) => (reason ? "Denied. The agent gets your reason." : "Denied. The agent does not run it."),
}

export function RequestLink({ id, tab = "", className }: { id: string; tab?: TabSlug; className?: string }) {
  const known = useApp((s) => s.home?.requests.find((r) => r.id === id))
  const title = known ? plainTitle(known.title) : id
  return (
    <Tip label={known?.fullTitle ?? id}>
      <Link to={requestPath(id, tab)} className={cn("text-foreground font-medium underline-offset-4 hover:underline", className)}>
        {title}
      </Link>
    </Tip>
  )
}

function shortCwd(cwd: string): string {
  const parts = cwd.split("/").filter(Boolean)
  return parts.length <= 2 ? cwd : `…/${parts.slice(-2).join("/")}`
}

function CommandRow({ approval: a, showRequest, edge, flush, compact }: { approval: Approval; showRequest: boolean; edge: boolean; flush: boolean; compact: boolean }) {
  const [denying, setDenying] = useState(false)
  const [reason, setReason] = useState("")
  const [busy, setBusy] = useState(false)
  const reasonId = useId()

  const decide = async (decision: CommandDecision) => {
    const why = decision === "deny" ? reason.trim() : ""
    setBusy(true)
    try {
      await decideCommand(a.id, decision, why)
      toast.success(decidedText[decision](why))
      setDenying(false)
      setReason("")
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "The decision did not go through.")
    } finally {
      setBusy(false)
    }
  }

  const deny = (e: FormEvent) => {
    e.preventDefault()
    void decide("deny")
  }

  return (
    <li className={cn("relative grid gap-2.5", flush ? "py-3.5 pe-5 ps-7" : edge && "ps-4")}>
      {edge && !flush && (
        <span aria-hidden className="kerb absolute inset-y-0 inset-s-0 w-1 rounded-full" />
      )}
      <div className={cn("grid min-w-0 gap-2.5", !compact && "w-full")}>
        <p className="text-muted-foreground flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs">
          <TerminalWindow className="size-3.5 shrink-0" aria-hidden />
          <span className="text-foreground text-sm font-medium">{a.role || "An agent"}</span>
          {a.lane && (
            <>
              <span aria-hidden>·</span>
              <span className="font-mono">{a.lane}</span>
            </>
          )}
          {showRequest && (
            <>
              <span aria-hidden>·</span>
              <RequestLink id={a.request} className="max-w-64 truncate" />
            </>
          )}
          <span aria-hidden>·</span>
          <span className="tabular-nums">{formatAgoAt(a.asked_at)}</span>
        </p>
        <pre className="bg-background/80 border-border/70 max-h-36 overflow-auto rounded-lg border px-3 py-2.5 font-mono text-xs leading-relaxed break-all whitespace-pre-wrap">
          <code>{a.command}</code>
        </pre>
        {a.cwd && (
          <Tip label={a.cwd}>
            <p className="text-muted-foreground w-fit max-w-full truncate font-mono text-xs">{shortCwd(a.cwd)}</p>
          </Tip>
        )}
        {a.canDecide && !denying && (
          <div className="flex flex-wrap items-center gap-2 pt-0.5">
            <Button size="sm" disabled={busy} onClick={() => void decide("allow")}>
              <Check aria-hidden /> Approve
            </Button>
            <Button size="sm" variant="outline" disabled={busy} onClick={() => setDenying(true)}>
              <Prohibit aria-hidden /> Deny
            </Button>
          </div>
        )}
      </div>
      {!a.canDecide ? (
        <p className="text-muted-foreground text-sm">Waiting for an admin, PM, BA or Developer of the team to decide.</p>
      ) : (
        denying && (
          <form onSubmit={deny} className="grid gap-2">
            <Label htmlFor={reasonId} className="text-sm">
              Reason the agent sees (optional)
            </Label>
            <Input id={reasonId} value={reason} onChange={(e) => setReason(e.target.value)} autoComplete="off" autoFocus className="h-9 max-w-xl" />
            <div className="flex items-center gap-2">
              <Button type="submit" size="sm" variant="destructive" disabled={busy}>
                <Prohibit aria-hidden /> Deny
              </Button>
              <Button type="button" size="sm" variant="ghost" disabled={busy} onClick={() => setDenying(false)}>
                Cancel
              </Button>
            </div>
          </form>
        )
      )}
    </li>
  )
}

export function CommandApprovals({
  items,
  showRequest = false,
  edge = false,
  flush = false,
  compact = false,
  className,
}: {
  items: Approval[]
  showRequest?: boolean
  edge?: boolean
  flush?: boolean
  compact?: boolean
  className?: string
}) {
  return (
    <ul className={cn(flush ? "divide-y" : "grid gap-5 divide-y [&>li]:pt-5 [&>li:first-child]:pt-0", className)}>
      {items.map((a) => (
        <CommandRow key={a.id} approval={a} showRequest={showRequest} edge={edge} flush={flush} compact={compact} />
      ))}
    </ul>
  )
}
