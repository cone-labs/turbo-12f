import { useEffect, useId, useMemo, useRef, useState, type FocusEvent, type KeyboardEvent, type MouseEvent } from "react"

import type { ActivityKind, ActivityPage } from "@/api/types"
import { actionsLabel, buildMonthGrid, buildRecentDays, buildWeeks, formatDayShort, formatLong, formatShort, formatWeekdayShort, kindCount, kindOrder, monthLabels, neighbour, type HeatCell } from "@/lib/heat-map"
import { cn } from "@/lib/utils"

const shades = [
  "bg-muted ring-1 ring-inset ring-border",
  "bg-[color-mix(in_oklab,var(--primary)_18%,var(--plum-rule))] ring-1 ring-inset ring-foreground/10",
  "bg-[color-mix(in_oklab,var(--primary)_45%,var(--plum-rule))] ring-1 ring-inset ring-foreground/10",
  "bg-[color-mix(in_oklab,var(--primary)_75%,var(--plum-rule))] ring-1 ring-inset ring-foreground/10",
  "bg-primary ring-1 ring-inset ring-foreground/10",
] as const

const MIN_CELL = 10
const GAP = 3
const LABEL = 32
const weekdayLabels = ["", "Mon", "", "Wed", "", "Fri", ""]

function cellLabel(cell: HeatCell) {
  const kinds = kindOrder.flatMap((k) => (cell.kinds[k] ? [kindCount(k, cell.kinds[k])] : []))
  return `${actionsLabel(cell.count)} on ${formatLong(cell.date)}${kinds.length ? `: ${kinds.join(", ")}` : ""}`
}

export function HeatLegend({ range, className }: { range?: string; className?: string }) {
  return (
    <div className={cn("text-muted-foreground flex flex-wrap items-center justify-between gap-2 text-xs", className)}>
      {range ? <span>{range}</span> : <span />}
      <div className="flex items-center gap-1.5" aria-hidden>
        <span>Less</span>
        {shades.map((s, i) => (
          <span key={i} className={cn("size-3 rounded-[3px]", s)} />
        ))}
        <span>More</span>
      </div>
    </div>
  )
}

const fullWeekdays = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"] as const

function CellTooltip({ tip, tipId }: { tip: { cell: HeatCell; left: number; top: number } | null; tipId: string }) {
  if (!tip) return null
  const kinds = kindOrder.filter((k: ActivityKind) => tip.cell.kinds[k])
  return (
    <div
      id={tipId}
      role="tooltip"
      className="bg-popover text-popover-foreground pointer-events-none absolute z-10 w-max max-w-64 -translate-x-1/2 -translate-y-full rounded-md border px-2.5 py-1.5 text-xs shadow-md"
      style={{ left: tip.left, top: tip.top }}
    >
      <div className="font-medium">{actionsLabel(tip.cell.count)}</div>
      <div className="text-muted-foreground">{formatShort(tip.cell.date)}</div>
      {kinds.length > 0 && (
        <ul className="text-muted-foreground mt-1 grid gap-0.5">
          {kinds.map((k) => (
            <li key={k}>{kindCount(k, tip.cell.kinds[k] ?? 0)}</li>
          ))}
        </ul>
      )}
    </div>
  )
}

function moveInDays(days: HeatCell[], date: string, key: string, stepRow: number): string | null {
  const index = days.findIndex((d) => d.date === date)
  if (index < 0) return null
  if (key === "ArrowLeft") return days[Math.max(0, index - 1)]?.date ?? null
  if (key === "ArrowRight") return days[Math.min(days.length - 1, index + 1)]?.date ?? null
  if (key === "ArrowUp" && stepRow > 0) return days[Math.max(0, index - stepRow)]?.date ?? null
  if (key === "ArrowDown" && stepRow > 0) return days[Math.min(days.length - 1, index + stepRow)]?.date ?? null
  if (key === "Home") return days[0]?.date ?? null
  if (key === "End") return days.at(-1)?.date ?? null
  return null
}

export function WeekGrid({ page, label }: { page: ActivityPage; label: string }) {
  const days = useMemo(() => buildRecentDays(page, 7), [page])
  const [stop, setStop] = useState(days.at(-1)?.date ?? "")
  const [tip, setTip] = useState<{ cell: HeatCell; left: number; top: number } | null>(null)
  const root = useRef<HTMLDivElement>(null)
  const tipId = useId()
  const activeStop = days.some((d) => d.date === stop) ? stop : (days.at(-1)?.date ?? "")

  const show = (cell: HeatCell, el: HTMLElement) => {
    const box = root.current?.getBoundingClientRect()
    const at = el.getBoundingClientRect()
    if (!box) return
    const middle = at.left - box.left + at.width / 2
    setTip({ cell, left: Math.min(Math.max(middle, 80), Math.max(box.width - 80, 80)), top: at.top - box.top - 4 })
  }

  const move = (e: KeyboardEvent<HTMLElement>, date: string) => {
    if (e.key === "Escape") {
      setTip(null)
      return
    }
    const next = moveInDays(days, date, e.key, 0)
    if (!next || next === date) return
    e.preventDefault()
    setStop(next)
    root.current?.querySelector<HTMLElement>(`[data-date="${next}"]`)?.focus()
  }

  return (
    <div ref={root} className="relative pt-1">
      <div role="grid" aria-label={label} aria-describedby={tip ? tipId : undefined}>
        <div role="row" className="grid grid-cols-2 gap-2 @md/main:grid-cols-4 @2xl/main:grid-cols-7">
          {days.map((cell) => (
            <div
              key={cell.date}
              role="gridcell"
              tabIndex={activeStop === cell.date ? 0 : -1}
              data-slot="tooltip-trigger"
              data-date={cell.date}
              data-level={cell.level}
              aria-label={cellLabel(cell)}
              onKeyDown={(e) => move(e, cell.date)}
              onFocus={(e) => {
                setStop(cell.date)
                show(cell, e.currentTarget)
              }}
              onBlur={() => setTip(null)}
              onMouseEnter={(e) => show(cell, e.currentTarget)}
              onMouseLeave={() => setTip(null)}
              className={cn(
                "flex min-w-0 flex-col gap-1.5 rounded-lg border p-2.5 outline-none",
                "focus-visible:outline-ring focus-visible:outline-2 focus-visible:outline-offset-2",
                cell.level === 0 ? "bg-muted/40" : "bg-card",
              )}
            >
              <div className="flex items-center justify-between gap-1 text-xs">
                <span className="font-medium">{formatWeekdayShort(cell.date)}</span>
                <span className="text-muted-foreground tabular-nums">{formatDayShort(cell.date)}</span>
              </div>
              <div className="flex items-center justify-between gap-2">
                <span className="text-lg font-semibold tabular-nums">{cell.count}</span>
                <span aria-hidden className={cn("size-3 shrink-0 rounded-[3px]", shades[cell.level])} />
              </div>
              <span className="text-muted-foreground text-[0.6875rem]">{cell.count === 1 ? "action" : "actions"}</span>
            </div>
          ))}
        </div>
      </div>
      <CellTooltip tip={tip} tipId={tipId} />
    </div>
  )
}

export function MonthGrid({ page, label }: { page: ActivityPage; label: string }) {
  const { days, weeks } = useMemo(() => buildMonthGrid(page), [page])
  const [stop, setStop] = useState(days.at(-1)?.date ?? "")
  const [tip, setTip] = useState<{ cell: HeatCell; left: number; top: number } | null>(null)
  const root = useRef<HTMLDivElement>(null)
  const tipId = useId()
  const activeStop = days.some((d) => d.date === stop) ? stop : (days.at(-1)?.date ?? "")

  const show = (cell: HeatCell, el: HTMLElement) => {
    const box = root.current?.getBoundingClientRect()
    const at = el.getBoundingClientRect()
    if (!box) return
    const middle = at.left - box.left + at.width / 2
    setTip({ cell, left: Math.min(Math.max(middle, 80), Math.max(box.width - 80, 80)), top: at.top - box.top - 4 })
  }

  const move = (e: KeyboardEvent<HTMLElement>, date: string) => {
    if (e.key === "Escape") {
      setTip(null)
      return
    }
    const next = moveInDays(days, date, e.key, 7)
    if (!next || next === date) return
    e.preventDefault()
    setStop(next)
    root.current?.querySelector<HTMLElement>(`[data-date="${next}"]`)?.focus()
  }

  return (
    <div ref={root} className="relative pt-1">
      <div role="grid" aria-label={label} aria-describedby={tip ? tipId : undefined} className="grid gap-1.5">
        <div role="row" className="grid grid-cols-7 gap-1.5">
          {fullWeekdays.map((day) => (
            <span key={day} role="columnheader" className="text-muted-foreground text-center text-xs font-medium">
              {day}
            </span>
          ))}
        </div>
        {weeks.map((week, row) => (
          <div key={row} role="row" className="grid grid-cols-7 gap-1.5">
            {week.map((cell, col) => {
              if (!cell) return <span key={col} role="presentation" className="min-h-11 rounded-md" />
              const dayNum = Number(cell.date.slice(8, 10))
              return (
                <div
                  key={cell.date}
                  role="gridcell"
                  tabIndex={activeStop === cell.date ? 0 : -1}
                  data-slot="tooltip-trigger"
                  data-date={cell.date}
                  data-level={cell.level}
                  aria-label={cellLabel(cell)}
                  onKeyDown={(e) => move(e, cell.date)}
                  onFocus={(e) => {
                    setStop(cell.date)
                    show(cell, e.currentTarget)
                  }}
                  onBlur={() => setTip(null)}
                  onMouseEnter={(e) => show(cell, e.currentTarget)}
                  onMouseLeave={() => setTip(null)}
                  className={cn(
                    "flex min-h-11 flex-col justify-between rounded-md p-1.5 text-xs outline-none",
                    "focus-visible:outline-ring focus-visible:outline-2 focus-visible:outline-offset-2",
                    shades[cell.level],
                    cell.level >= 3 ? "text-primary-foreground" : "text-foreground",
                  )}
                >
                  <span className="font-medium tabular-nums">{dayNum}</span>
                  {cell.count > 0 && <span className="self-end text-[0.6875rem] font-semibold tabular-nums">{cell.count}</span>}
                </div>
              )
            })}
          </div>
        ))}
      </div>
      <CellTooltip tip={tip} tipId={tipId} />
    </div>
  )
}

export function HeatMap({ page, selected, onSelect, label }: { page: ActivityPage; selected?: string | null; onSelect?: (date: string | null) => void; label: string }) {
  const weeks = useMemo(() => buildWeeks(page), [page])
  const months = useMemo(() => monthLabels(weeks), [weeks])
  const home = page.year === 0 ? page.end : (page.days.at(-1)?.date ?? page.start)
  const [stop, setStop] = useState(home)
  const [tip, setTip] = useState<{ cell: HeatCell; left: number; top: number } | null>(null)
  const root = useRef<HTMLDivElement>(null)
  const scroller = useRef<HTMLDivElement>(null)
  const tipId = useId()

  useEffect(() => {
    setStop(home)
    setTip(null)
    if (scroller.current) scroller.current.scrollLeft = page.year === 0 ? scroller.current.scrollWidth : 0
  }, [home, page.year, page.start])

  const move = (e: KeyboardEvent<HTMLElement>, date: string) => {
    const next = neighbour(date, e.key, page)
    if (e.key === "Escape") {
      setTip(null)
      return
    }
    if (!next) return
    e.preventDefault()
    setStop(next)
    root.current?.querySelector<HTMLElement>(`[data-date="${next}"]`)?.focus()
  }

  const show = (cell: HeatCell, el: HTMLElement) => {
    const box = root.current?.getBoundingClientRect()
    const at = el.getBoundingClientRect()
    if (!box) return
    const middle = at.left - box.left + at.width / 2
    setTip({ cell, left: Math.min(Math.max(middle, 80), Math.max(box.width - 80, 80)), top: at.top - box.top - 4 })
  }
  const kinds = tip ? kindOrder.filter((k: ActivityKind) => tip.cell.kinds[k]) : []
  const columns = `${LABEL}px repeat(${weeks.length}, minmax(${MIN_CELL}px, 1fr))`

  return (
    <div ref={root} className="relative">
      <div ref={scroller} className="overflow-x-auto pt-1 pb-2">
        <div style={{ minWidth: LABEL + weeks.length * (MIN_CELL + GAP) }}>
          <div aria-hidden className="text-muted-foreground grid h-4 text-xs" style={{ gridTemplateColumns: columns, columnGap: GAP }}>
            <span />
            {months.map((m, i) => (
              <span key={i} className="relative">
                <span className="absolute top-0 left-0 whitespace-nowrap">{m}</span>
              </span>
            ))}
          </div>
          <div role="grid" aria-label={label} aria-describedby={tip ? tipId : undefined} className="grid" style={{ rowGap: GAP }}>
            {weekdayLabels.map((day, row) => (
              <div key={row} role="row" className="grid items-center" style={{ gridTemplateColumns: columns, columnGap: GAP }}>
                <span role="rowheader" aria-hidden={!day} className="text-muted-foreground text-xs">
                  {day}
                </span>
                {weeks.map((week, col) => {
                  const cell = week[row]
                  if (!cell) return <span key={col} role="presentation" />
                  const cellClassName = cn(
                    "aspect-square w-full rounded-[3px] outline-none",
                    "focus-visible:outline-ring focus-visible:outline-2 focus-visible:outline-offset-2",
                    onSelect && "aria-selected:outline-foreground aria-selected:outline-2 aria-selected:outline-offset-1",
                    shades[cell.level],
                  )
                  const sharedProps = {
                    role: "gridcell" as const,
                    "data-date": cell.date,
                    "data-level": cell.level,
                    tabIndex: stop === cell.date ? 0 : -1,
                    "aria-label": cellLabel(cell),
                    onKeyDown: (e: KeyboardEvent<HTMLElement>) => move(e, cell.date),
                    onFocus: (e: FocusEvent<HTMLElement>) => {
                      setStop(cell.date)
                      show(cell, e.currentTarget)
                    },
                    onBlur: () => setTip(null),
                    onMouseEnter: (e: MouseEvent<HTMLElement>) => show(cell, e.currentTarget),
                    onMouseLeave: () => setTip(null),
                    className: cellClassName,
                  }
                  if (!onSelect) {
                    return <div key={col} data-slot="tooltip-trigger" {...sharedProps} />
                  }
                  return (
                    <button
                      key={col}
                      type="button"
                      aria-selected={selected === cell.date}
                      onClick={() => onSelect(selected === cell.date ? null : cell.date)}
                      {...sharedProps}
                    />
                  )
                })}
              </div>
            ))}
          </div>
        </div>
      </div>
      {tip && (
        <div
          id={tipId}
          role="tooltip"
          className="bg-popover text-popover-foreground pointer-events-none absolute z-10 w-max max-w-64 -translate-x-1/2 -translate-y-full rounded-md border px-2.5 py-1.5 text-xs shadow-md"
          style={{ left: tip.left, top: tip.top }}
        >
          <div className="font-medium">{actionsLabel(tip.cell.count)}</div>
          <div className="text-muted-foreground">{formatShort(tip.cell.date)}</div>
          {kinds.length > 0 && (
            <ul className="text-muted-foreground mt-1 grid gap-0.5">
              {kinds.map((k) => (
                <li key={k}>{kindCount(k, tip.cell.kinds[k] ?? 0)}</li>
              ))}
            </ul>
          )}
        </div>
      )}
    </div>
  )
}
