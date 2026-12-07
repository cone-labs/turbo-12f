import { useMemo, useRef, useState } from "react"

import type { ActivityKind, ActivityPage } from "@/api/types"
import { Skeleton } from "@/components/cone-labs/skeleton"
import { ActivityFeed } from "@/components/person/activity-feed"
import { HeatLegend, HeatMap, MonthGrid, WeekGrid } from "@/components/person/heat-map"
import { MetricCell, MetricRow, Tile } from "@/components/ui-kit"
import { formatNumber } from "@/lib/format"
import { buildMonthGrid, buildRecentDays, formatDayShort, formatMonth, kindOrder, summarizeCells } from "@/lib/heat-map"
import { usePage } from "@/lib/use-page"
import { cn } from "@/lib/utils"

type Granularity = "week" | "month" | "year"

const granularities: { value: Granularity; label: string }[] = [
  { value: "week", label: "Week" },
  { value: "month", label: "Month" },
  { value: "year", label: "Year" },
]

function GranularitySwitcher({ value, onChange }: { value: Granularity; onChange: (g: Granularity) => void }) {
  return (
    <nav aria-label="Period" className="bg-muted/60 inline-flex shrink-0 rounded-md border p-0.5">
      {granularities.map((g) => (
        <button
          key={g.value}
          type="button"
          aria-current={g.value === value ? "true" : undefined}
          onClick={() => onChange(g.value)}
          className={cn(
            "min-h-6 shrink-0 rounded-sm px-2.5 py-1 text-xs whitespace-nowrap outline-none transition-colors",
            g.value === value ? "bg-background text-foreground font-medium shadow-xs" : "text-muted-foreground hover:text-foreground",
          )}
        >
          {g.label}
        </button>
      ))}
    </nav>
  )
}

const kindLabels: Record<ActivityKind, string> = {
  conversation: "Conversations",
  answer: "Answers",
  plan: "Plans",
  signoff: "Sign-offs",
  release: "Releases",
  ticket: "Tickets",
  comment: "Comments",
}

function YearSwitcher({ years, year, onYear }: { years: number[]; year: number; onYear: (year: number) => void }) {
  const options = [{ value: 0, label: "Last 52 weeks" }, ...years.map((y) => ({ value: y, label: String(y) }))]
  return (
    <nav aria-label="Year" className="-mx-1 flex max-w-full gap-1 overflow-x-auto px-1">
      {options.map((o) => (
        <button
          key={o.value}
          type="button"
          aria-current={o.value === year ? "true" : undefined}
          onClick={() => onYear(o.value)}
          className={cn(
            "shrink-0 rounded-md px-2.5 py-1 text-start text-xs whitespace-nowrap outline-none",
            o.value === year ? "bg-primary text-primary-foreground font-medium" : "text-muted-foreground hover:bg-accent hover:text-foreground",
          )}
        >
          {o.label}
        </button>
      ))}
    </nav>
  )
}

export function ActivitySection({ path, label, feed = true, granularitySwitch = false }: { path: string; label: string; feed?: boolean; granularitySwitch?: boolean }) {
  const [year, setYear] = useState(0)
  const [granularity, setGranularity] = useState<Granularity>("year")
  const [day, setDay] = useState<string | null>(null)
  const activeYear = granularity === "year" ? year : 0
  const page = usePage<ActivityPage>(`${path}?year=${activeYear}`, 0)
  const last = useRef<ActivityPage | null>(null)
  if (page.data) last.current = page.data
  const data = page.data ?? last.current

  const summary = useMemo(() => {
    if (!data) return { total: 0, kinds: {} as Partial<Record<ActivityKind, number>>, range: "" }
    if (granularity === "week") {
      const days = buildRecentDays(data, 7)
      const range = days.length > 0 ? `${formatDayShort(days[0]!.date)} – ${formatDayShort(days.at(-1)!.date)}` : ""
      return { ...summarizeCells(days), range }
    }
    if (granularity === "month") {
      const month = buildMonthGrid(data)
      return { ...summarizeCells(month.days), range: month.monthLabel }
    }
    const range = data.start && data.end ? `${formatMonth(data.start)} – ${formatMonth(data.end)}` : ""
    return { total: data.total, kinds: data.kinds, range }
  }, [data, granularity])

  if (!data) {
    return page.error ? null : <Skeleton className="h-44 w-full" />
  }
  const kinds = kindOrder.filter((k) => summary.kinds[k])
  const change = (y: number) => {
    setYear(y)
    setDay(null)
  }

  return (
    <div className="grid grid-cols-[minmax(0,1fr)] gap-4">
      <Tile
        id="activity"
        title="Activity"
        action={
          <div className="flex flex-wrap items-center gap-2">
            {granularitySwitch && <GranularitySwitcher value={granularity} onChange={setGranularity} />}
            {granularity === "year" && <YearSwitcher years={data.years} year={data.year} onYear={change} />}
          </div>
        }
      >
        <MetricRow label="Counts" className="[&>*]:border-b-0 sm:auto-cols-fr sm:grid-flow-col sm:grid-cols-none">
          <MetricCell label="Actions" value={formatNumber(summary.total)} />
          {kinds.map((k) => (
            <MetricCell key={k} label={kindLabels[k]} value={formatNumber(summary.kinds[k] ?? 0)} />
          ))}
        </MetricRow>
        <div>
          {granularity === "week" ? (
            <WeekGrid page={data} label={label} />
          ) : granularity === "month" ? (
            <MonthGrid page={data} label={label} />
          ) : (
            <HeatMap page={data} selected={day} onSelect={feed ? setDay : undefined} label={label} />
          )}
          <HeatLegend range={granularitySwitch ? summary.range : undefined} className="mt-2" />
        </div>
      </Tile>
      {feed && <ActivityFeed items={data.feed} day={day} onClearDay={() => setDay(null)} hasMore={data.feedHasMore} />}
    </div>
  )
}
