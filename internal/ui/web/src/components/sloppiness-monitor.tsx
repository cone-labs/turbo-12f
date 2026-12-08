import { ArrowDown, ArrowUp, CheckCircle, Equals, Gauge as GaugeIcon, WarningCircle } from "@phosphor-icons/react"
import { useState } from "react"
import { Link } from "react-router"

import type { SloppinessMetric, SloppinessOffender, SloppinessPage } from "@/api/types"
import { Badge } from "@/components/cone-labs/badge"
import { Skeleton } from "@/components/cone-labs/skeleton"
import { EmptyState } from "@/components/empty-state"
import { TitleTip } from "@/components/title-tip"
import { Chips, InfoTip, Tile } from "@/components/ui-kit"
import { conversationPath } from "@/lib/request-tabs"
import { breachedNow, compare, formatValue, ranges, scopes, trendGeometry, type Range, type Scope } from "@/lib/sloppiness"
import { plainTitle } from "@/lib/text"
import { usePage } from "@/lib/use-page"
import { cn } from "@/lib/utils"

const W = 260
const H = 72

export function TrendLine({ metric, fromMs, toMs, range }: { metric: SloppinessMetric; fromMs: number; toMs: number; range: string }) {
  const g = trendGeometry(metric, fromMs, toMs, W, H)
  const label =
    metric.points.length === 0
      ? `${metric.title}: no measurements in the last ${range}`
      : `${metric.title} over the last ${range}: ${metric.points.length} day${metric.points.length === 1 ? "" : "s"} measured, latest ${formatValue(metric.unit, metric.points[metric.points.length - 1]?.value ?? 0)}, limit ${formatValue(metric.unit, metric.limit)}`
  return (
    <svg viewBox={`0 0 ${W} ${H}`} role="img" aria-label={label} className="h-[4.5rem] w-full overflow-visible">
      <rect x={0} y={g.badFrom} width={W} height={Math.max(g.badTo - g.badFrom, 0)} className="fill-destructive/5" />
      <line x1={0} x2={W} y1={g.limitY} y2={g.limitY} className="stroke-warning" strokeWidth={1} strokeDasharray="4 3" />
      {g.dots.length > 1 && <path d={g.path} fill="none" className="stroke-foreground" strokeWidth={1.5} strokeLinejoin="round" />}
      {g.dots.map((d) => (
        <circle key={d.point.day} cx={d.x} cy={d.y} r={2.75} className="fill-foreground stroke-card" strokeWidth={1.5}>
          <title>{`${d.point.day}: ${formatValue(metric.unit, d.point.value)} (${d.point.n} conversation${d.point.n === 1 ? "" : "s"})`}</title>
        </circle>
      ))}
    </svg>
  )
}

function Change({ metric }: { metric: SloppinessMetric }) {
  const c = compare(metric)
  if (!c) return <span className="text-muted-foreground text-xs">No earlier period to compare with</span>
  if (c.verdict === "same") {
    return (
      <span className="text-muted-foreground inline-flex items-center gap-1 text-xs">
        <Equals className="size-3" aria-hidden /> Steady
      </span>
    )
  }
  const Arrow = c.delta > 0 ? ArrowUp : ArrowDown
  return (
    <span className={cn("inline-flex items-center gap-1 text-xs font-medium", c.verdict === "better" ? "text-success" : "text-destructive")}>
      <Arrow className="size-3" aria-hidden />
      {formatValue(metric.unit, Math.abs(c.delta))} {c.verdict === "better" ? "better" : "worse"} than before
    </span>
  )
}

function MetricCard({ metric, fromMs, toMs, range }: { metric: SloppinessMetric; fromMs: number; toMs: number; range: string }) {
  const over = breachedNow(metric)
  const limitText = `${metric.direction === "higher" ? "at least" : "at most"} ${formatValue(metric.unit, metric.limit)}`
  return (
    <li className="flex min-w-0 flex-col gap-2 border-t pt-4">
      <div className="flex items-start justify-between gap-2">
        <div className="flex min-w-0 items-center gap-1">
          <h3 className="truncate text-sm font-medium">{metric.title}</h3>
          <InfoTip label={metric.title}>
            {metric.definition} Aim for {limitText}.
          </InfoTip>
        </div>
        {metric.samples === 0 ? null : over ? (
          <Badge variant="destructive">Past the limit</Badge>
        ) : (
          <Badge variant="outline">Within the limit</Badge>
        )}
      </div>
      <div className="flex items-baseline justify-between gap-3">
        <p className="text-2xl font-semibold tabular-nums">{metric.latest === null ? "–" : formatValue(metric.unit, metric.latest)}</p>
        <Change metric={metric} />
      </div>
      <TrendLine metric={metric} fromMs={fromMs} toMs={toMs} range={range} />
      <p className="text-muted-foreground text-xs">
        {metric.samples === 0
          ? "Nothing measured yet in this range."
          : `${metric.samples} conversation${metric.samples === 1 ? "" : "s"} measured${metric.breaches > 0 ? `, ${metric.breaches} past the limit` : ""}.`}{" "}
        Dashed line: {limitText}.
      </p>
    </li>
  )
}

function Offenders({ offenders }: { offenders: SloppinessOffender[] }) {
  if (offenders.length === 0) return <EmptyState variant="inline" icon={CheckCircle} tone="success" title="Nothing is past its limit in this range" />
  return (
    <ol className="divide-y border-y">
      {offenders.map((o) => {
        const title = plainTitle(o.title)
        return (
          <li key={o.conversation} className="grid min-w-0 gap-1.5 py-3">
            <TitleTip
              shown={title || o.conversation}
              clamped
              render={<Link to={conversationPath(o.conversation, "overview")} />}
              className={cn("block w-fit max-w-full truncate rounded-sm text-sm font-medium hover:underline", !title && "font-mono")}
            >
              {title || o.conversation}
            </TitleTip>
            <p className="text-muted-foreground flex flex-wrap items-baseline gap-x-2 gap-y-1 text-xs [overflow-wrap:anywhere]">
              {o.project && <span>{o.project}</span>}
              {title && <span className="font-mono">{o.conversation}</span>}
              <Badge variant="outline" className="text-warning tabular-nums">{o.breaches} past the limit</Badge>
            </p>
            <ul className="flex flex-wrap gap-1.5">
              {o.offences.map((f) => (
                <li key={f.metric} className="min-w-0 max-w-full">
                  <Badge variant="outline" className="h-auto max-w-full whitespace-normal [overflow-wrap:anywhere]">
                    <span>{f.title} {formatValue(f.unit, f.value)} <span className="text-muted-foreground font-normal">(limit {formatValue(f.unit, f.limit)})</span></span>
                  </Badge>
                </li>
              ))}
            </ul>
          </li>
        )
      })}
    </ol>
  )
}

export function SloppinessMonitor({ project, id = "sloppiness", className }: { project?: string; id?: string; className?: string }) {
  const [scope, setScope] = useState<Scope>("code")
  const [range, setRange] = useState<Range>("30d")
  const query = new URLSearchParams({ scope, range })
  if (project) query.set("project", project)
  const page = usePage<SloppinessPage>(`/api/metrics/sloppiness?${query.toString()}`, 60_000)
  const blurb = scopes.find((s) => s.value === scope)?.blurb ?? ""
  const d = page.data

  return (
    <Tile
      id={id}
      title={project ? "Sloppiness in this project" : "Sloppiness across the factory"}
      info="How far what the factory made falls short of its own bar: screens, code and the questions it asks. Each line is the daily average over the conversations measured that day; the dashed line is the limit we aim to stay inside."
      icon={<GaugeIcon aria-hidden />}
      className={className}
    >
      <div className="flex flex-wrap items-center justify-between gap-3">
        <Chips label="What to look at" value={scope} onChange={setScope} options={scopes.map((s) => ({ value: s.value, label: s.label }))} />
        <Chips label="Time range" value={range} onChange={setRange} options={ranges.map((r) => ({ value: r, label: `Last ${r.replace("d", " days")}` }))} />
      </div>
      <p className="text-muted-foreground text-sm">{blurb}</p>

      {d === null ? (
        page.error ? (
          <p className="text-muted-foreground flex items-center gap-2 text-sm" role="status">
            <WarningCircle className="size-4" aria-hidden /> The sloppiness trends could not be loaded: {page.error.message}
          </p>
        ) : (
          <Skeleton className="h-48 w-full" />
        )
      ) : (
        <div className="space-y-5">
          <ul className="grid gap-x-8 gap-y-5 @3xl/main:grid-cols-2 @5xl/main:grid-cols-3" aria-label={`${scopes.find((s) => s.value === scope)?.label} metrics`}>
            {d.metrics.map((m) => (
              <MetricCard key={m.metric} metric={m} fromMs={d.fromMs} toMs={d.toMs} range={d.range} />
            ))}
          </ul>
          <div className="space-y-2">
            <h3 className="text-sm font-medium">Worst offenders</h3>
            <Offenders offenders={d.offenders} />
          </div>
        </div>
      )}
    </Tile>
  )
}
