import { CheckCircle, CloudArrowUp, GithubLogo, Spinner, Triangle, XCircle } from "@phosphor-icons/react"
import type { ComponentType, ReactNode } from "react"

import type { ConnectionKind, ConnectionTestResult, ConnectionView } from "@/api/types"
import { ago, usedFor, when } from "@/components/account/connections/model"
import { AI_ICONS, ClaudeIcon, GeminiIcon } from "@/components/brand-icons"
import { StatusDot, type Tone } from "@/components/status"
import { InfoTip } from "@/components/ui-kit"
import type { AiProviderId } from "@/lib/ai-providers"
import { cn } from "@/lib/utils"

const glyph: Record<ConnectionKind, ComponentType<{ className?: string }>> = { github: GithubLogo, agy: GeminiIcon, omp: ClaudeIcon, cloudflare: CloudArrowUp, vercel: Triangle }

type State = "connected" | "expired" | "idle" | "unavailable"

function stateOf(c: ConnectionView, unavailable: boolean): State {
  if (c.reconnect) return "expired"
  if (c.connected) return "connected"
  return unavailable ? "unavailable" : "idle"
}

const status: Record<State, { tone: Tone; word: string }> = {
  connected: { tone: "success", word: "Connected" },
  expired: { tone: "danger", word: "Expired" },
  idle: { tone: "neutral", word: "Not connected" },
  unavailable: { tone: "warn", word: "Not set up" },
}

export const connectionListClass = "divide-y border-t"
export const connectionItemClass = "relative flex items-start gap-3 py-4"

export function TestOutcome({ results, testing }: { results?: ConnectionTestResult[]; testing: boolean }) {
  if (testing) {
    return (
      <p role="status" className="text-muted-foreground mt-2 flex items-center gap-1.5 text-xs">
        <Spinner className="size-3.5 motion-safe:animate-spin motion-reduce:animate-pulse" aria-hidden /> Asking the provider…
      </p>
    )
  }
  if (!results) return null
  return (
    <ul aria-label="Test results" className="mt-2 grid gap-1 text-xs">
      {results.map((r) => (
        <li key={r.field} className={cn("flex items-start gap-1.5", r.ok ? "text-success" : "text-danger")}>
          {r.ok ? <CheckCircle className="mt-0.5 size-3.5 shrink-0" weight="fill" aria-hidden /> : <XCircle className="mt-0.5 size-3.5 shrink-0" weight="fill" aria-hidden />}
          <span className="text-foreground text-pretty">
            <span className="font-medium">{r.title}:</span> {r.message}
          </span>
        </li>
      ))}
    </ul>
  )
}

export function ConnectionRow({
  connection,
  unavailable = false,
  detailed,
  action,
  outcome,
  provider,
  description,
}: {
  connection: ConnectionView
  unavailable?: boolean
  detailed: boolean
  action: ReactNode
  outcome?: ReactNode
  description?: string
  provider?: AiProviderId
}) {
  const state = stateOf(connection, unavailable)
  const Glyph = provider ? AI_ICONS[provider] : glyph[connection.kind]
  const held = connection.connected && connection.kind !== "github" ? (connection.provides ?? []).map((p) => p.title) : []
  const facts: ReactNode[] = []
  if (connection.connected && connection.kind === "github" && connection.label) facts.push(<span key="as">@{connection.label}</span>)
  if (connection.connected && connection.licence) facts.push(<span key="licence">Licence: {connection.licence}</span>)
  if (held.length > 0) facts.push(<span key="held">{held.join(" · ")}</span>)
  if (connection.connected && connection.lastUsedAt) facts.push(<span key="used">Last used {ago(connection.lastUsedAt)}</span>)
  const dates: { label: string; value: string }[] = connection.connected
    ? [
        { label: "Added or changed", value: when(connection.updatedAt) },
        ...(connection.lastUsedAt ? [{ label: "Last used by a run", value: when(connection.lastUsedAt) }] : []),
        ...(connection.expiresAt ? [{ label: "Token renews", value: when(connection.expiresAt) }] : []),
      ]
    : []
  const { tone, word } = status[state]
  return (
    <li className={cn(connectionItemClass, state === "expired" && "ps-4")}>
      {state === "expired" && <span className="kerb-danger absolute inset-y-3 inset-s-0 w-1 rounded-full" aria-hidden />}
      <span className="text-muted-foreground mt-0.5 shrink-0" aria-hidden>
        <Glyph className="size-5" aria-hidden />
      </span>
      <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-4 gap-y-3">
        <div className="min-w-0 flex-1 basis-72">
          <div className="flex flex-wrap items-center gap-x-2.5 gap-y-0.5">
            <h3 className="text-sm font-medium">{connection.name}</h3>
            <span className={cn("inline-flex items-center gap-1.5 text-xs", state === "expired" ? "text-danger font-medium" : "text-muted-foreground")}>
              <StatusDot tone={tone} />
              {word}
            </span>
            {state === "unavailable" && <InfoTip label={`${connection.name} status`}>GitHub sign-in is not set up on this factory.</InfoTip>}
          </div>
          <p className="text-muted-foreground mt-0.5 text-xs text-pretty">{description ?? usedFor[connection.kind]}</p>
          {facts.length > 0 && <p className="text-muted-foreground mt-1 flex flex-wrap gap-x-3 text-xs">{facts}</p>}
          {outcome}
          {detailed && dates.length > 0 && (
            <dl className="mt-3 grid gap-x-10 text-xs @4xl/main:grid-cols-2">
              {dates.map((r) => (
                <div key={r.label} className="flex min-w-0 items-baseline justify-between gap-4 border-b py-1.5">
                  <dt className="text-muted-foreground shrink-0">{r.label}</dt>
                  <dd className="min-w-0 text-end text-pretty">{r.value}</dd>
                </div>
              ))}
            </dl>
          )}
        </div>
        {action && <div className="flex shrink-0 flex-wrap items-center gap-2">{action}</div>}
      </div>
    </li>
  )
}
