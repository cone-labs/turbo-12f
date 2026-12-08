import { CheckCircle, XCircle } from "@phosphor-icons/react"
import type { ReactNode } from "react"

import type { TimelineSpan } from "@/api/types"
import { EmptyState } from "@/components/empty-state"
import { formatNumber } from "@/lib/format"
import type { Page } from "@/lib/use-page"
import { stepLabel } from "@/lib/steps"

export function PanelState<T>({ page, children }: { page: Page<T>; children: (data: T) => ReactNode }) {
  if (page.data) return <>{children(page.data)}</>
  if (page.error) return <p className="text-muted-foreground text-sm">These numbers are not available right now: {page.error.message}</p>
  return <p className="text-muted-foreground text-sm">Loading numbers…</p>
}

export function failureRate(calls: number, failures: number): number {
  return calls > 0 ? failures / calls : 0
}

export function roleName(key: string): string {
  return key ? stepLabel(key) : "Unknown"
}

export function failingSpans(spans: TimelineSpan[]): TimelineSpan[] {
  return spans.filter((s) => s.toolFailures > 0 || s.error !== "")
}

export function FailingSpans({ spans, none }: { spans: TimelineSpan[]; none: string }) {
  const bad = failingSpans(spans)
  if (bad.length === 0) return <EmptyState variant="inline" icon={CheckCircle} tone="success" title={none} />
  return (
    <ul className="divide-y">
      {bad.slice(0, 8).map((s) => (
        <li key={s.id} className="flex items-start gap-3 py-2 first:pt-0 last:pb-0">
          <XCircle className="text-danger mt-0.5 size-4 shrink-0" weight="fill" aria-hidden />
          <div className="min-w-0 flex-1">
            <p className="text-sm font-medium">
              {roleName(s.role)} <span className="text-muted-foreground font-normal">on {s.lane || "the whole job"}</span>
            </p>
            <p className="text-muted-foreground line-clamp-2 text-xs text-pretty">{s.error || `${formatNumber(s.toolFailures)} of ${formatNumber(s.toolCalls)} tool calls failed.`}</p>
          </div>
          <span className="text-muted-foreground shrink-0 text-xs">{s.harness}/{s.model}</span>
        </li>
      ))}
      {bad.length > 8 && <li className="text-muted-foreground pt-2 text-xs">and {formatNumber(bad.length - 8)} more</li>}
    </ul>
  )
}
