import { ListChecks } from "@phosphor-icons/react"
import { useState } from "react"
import { Link } from "react-router"

import type { AcceptancePage } from "@/api/types"
import { Button } from "@/components/cone-labs/button"
import { EmptyState } from "@/components/empty-state"
import { PageSkeleton, Loaded } from "@/components/page"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/cone-labs/select"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/cone-labs/table"
import { SectorBar } from "@/components/signoff/sector-bar"
import { ShowAll, SignoffSection } from "@/components/signoff/section"
import { resultKind, resultTone, type CheckRow, type ResultKind } from "@/components/signoff/checks"
import { StatusDot, toneClasses, type Tone } from "@/components/status"
import { Chips, ClampText, SearchInput } from "@/components/ui-kit"
import { formatNumber, matches } from "@/lib/format"
import { conversationPath } from "@/lib/request-tabs"
import type { Page } from "@/lib/use-page"
import { cn } from "@/lib/utils"

type Filter = "all" | "attention" | ResultKind

const ROW_LIMIT = 5

function ResultMark({ result }: { result: string }) {
  const tone = resultTone(result)
  return (
    <span className={cn("inline-flex items-center gap-1.5 text-xs whitespace-nowrap", tone === "danger" && cn("font-medium", toneClasses.danger.text))}>
      <StatusDot tone={tone} />
      {result}
    </span>
  )
}

const head = "normal-case tracking-normal"

const all = "__all__"

function tally(rows: CheckRow[]) {
  const kinds = rows.map(resultKind)
  const failing = kinds.filter((k) => k === "fail").length
  const waiting = kinds.filter((k) => k === "pending").length
  return { kinds, failing, waiting, passing: kinds.length - failing - waiting }
}

function standing(d: AcceptancePage | null): { count?: string; tone: Tone; word: string } {
  if (!d || d.rows.length === 0) return { tone: "neutral", word: "Nothing planned" }
  const { passing, failing, waiting } = tally(d.rows)
  const count = `${formatNumber(passing)}/${formatNumber(d.rows.length)}`
  if (failing > 0) return { count, tone: "danger", word: `${formatNumber(failing)} failing` }
  if (waiting > 0) return { count, tone: "neutral", word: `${formatNumber(waiting)} not run yet` }
  return { count, tone: "success", word: "All pass" }
}

function Checks({ d, detailed }: { d: AcceptancePage; detailed: boolean }) {
  const [q, setQ] = useState("")
  const [chosen, setChosen] = useState<Filter | null>(null)
  const [lane, setLane] = useState(all)
  const [tier, setTier] = useState(all)
  const [listed, setListed] = useState(false)

  const { kinds, passing, failing, waiting } = tally(d.rows)
  const attention = failing + waiting
  const filter: Filter = chosen ?? (!detailed && attention > 0 ? "attention" : "all")
  const hidden = !detailed && attention === 0 && filter === "all" && !listed

  const lanes = [...new Map(d.rows.map((r) => [r.lane, r.task])).entries()]
  const tiers = [...new Set(d.rows.map((r) => r.tier))].sort()
  const laneItems = [{ value: all, label: "All parts" }, ...lanes.map(([v, t]) => ({ value: v, label: t.slice(0, 60) }))]
  const tierItems = [{ value: all, label: "All kinds" }, ...tiers.map((t) => ({ value: t, label: t }))]

  const inFilter = (r: CheckRow) => {
    const k = resultKind(r)
    return filter === "all" || (filter === "attention" ? k !== "pass" : k === filter)
  }
  const shown = d.rows.filter((r) => inFilter(r) && (lane === all || r.lane === lane) && (tier === all || r.tier === tier) && matches(q, r.id, r.name, r.task, r.test, r.code.join(" ")))
  const rows = listed ? shown : shown.slice(0, ROW_LIMIT)

  const options: { value: Filter; label: string; count: number }[] = detailed
    ? [
        { value: "all", label: "All", count: d.rows.length },
        { value: "pass", label: "Passing", count: passing },
        { value: "fail", label: "Failing", count: failing },
        { value: "pending", label: "Not checked yet", count: waiting },
      ]
    : [
        ...(attention > 0 ? [{ value: "attention" as const, label: "Needs attention", count: attention }] : []),
        { value: "all", label: "All", count: d.rows.length },
      ]

  return (
    <>
      <SectorBar sectors={kinds.map((k) => (k === "pass" ? "pass" : k === "fail" ? "fail" : "todo"))} label={`${passing}/${d.rows.length} pass`} />

      {hidden ? (
        <ShowAll total={d.rows.length} noun="checks" onClick={() => setListed(true)} />
      ) : (
        <>
          <div className="flex flex-wrap items-center gap-2">
            {options.length > 1 && <Chips label="Result" value={filter} onChange={setChosen} options={options} />}
            {detailed && (
              <>
                <SearchInput value={q} onChange={setQ} label="Search checks" placeholder="Search checks, tests, files" className="w-full @2xl/main:ms-auto @2xl/main:w-72" />
                <Select value={lane} onValueChange={(v) => setLane(String(v))} items={laneItems}>
                  <SelectTrigger aria-label="Part" className="w-full @2xl/main:w-56">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {laneItems.map((i) => (
                      <SelectItem key={i.value} value={i.value}>
                        {i.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <Select value={tier} onValueChange={(v) => setTier(String(v))} items={tierItems}>
                  <SelectTrigger aria-label="Kind of test" className="w-full @2xl/main:w-40">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {tierItems.map((i) => (
                      <SelectItem key={i.value} value={i.value}>
                        {i.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </>
            )}
          </div>

          {rows.length === 0 ? (
            <EmptyState variant="inline" icon={ListChecks} title="No check matches." />
          ) : (
            <div className="-mx-4 overflow-hidden border-y">
              <Table containerLabel="Checks" className={detailed ? "table-fixed" : undefined}>
                <TableHeader>
                  <TableRow>
                    {detailed && <TableHead className={cn("w-32", head)}>Id</TableHead>}
                    <TableHead className={cn(detailed && "w-[30%]", head)}>What</TableHead>
                    {detailed && <TableHead className={cn("w-[22%]", head)}>Test</TableHead>}
                    {detailed && <TableHead className={cn("w-[22%]", head)}>Code</TableHead>}
                    <TableHead className={cn("w-40", head)}>Result</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {rows.map((r) => (
                    <TableRow key={`${r.lane}-${r.id}`}>
                      {detailed && <TableCell className="min-w-28 align-top font-mono text-xs break-all whitespace-normal">{r.id}</TableCell>}
                      <TableCell className="min-w-56 align-top whitespace-normal">
                        <ClampText text={r.name} title={r.id} lines={2} />
                        <p className="text-muted-foreground mt-1 line-clamp-1 text-xs">{r.task}</p>
                      </TableCell>
                      {detailed && (
                        <TableCell className="min-w-40 align-top whitespace-normal">
                          <ClampText text={r.test} title="Test" lines={2} className="font-mono text-xs" />
                          <p className="text-muted-foreground mt-1 text-xs">{r.tier}</p>
                        </TableCell>
                      )}
                      {detailed && (
                        <TableCell className="min-w-44 align-top whitespace-normal">
                          {r.code.length === 0 ? <span className="text-muted-foreground text-xs">none</span> : <ClampText text={r.code.join("\n")} title={`Code for ${r.id}`} lines={2} className="font-mono text-xs" />}
                        </TableCell>
                      )}
                      <TableCell className="align-top">
                        <ResultMark result={r.result} />
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </div>
          )}
          {!listed && shown.length > ROW_LIMIT && <ShowAll total={shown.length} noun="checks" onClick={() => setListed(true)} />}
          {(detailed || filter !== "all") && (
            <p className="text-muted-foreground text-xs tabular-nums" aria-live="polite">
              {formatNumber(rows.length)} of {formatNumber(d.rows.length)} checks shown
            </p>
          )}
        </>
      )}
    </>
  )
}

export function ChecksSection({ id, detailed, page }: { id: string; detailed: boolean; page: Page<AcceptancePage> }) {
  const st = standing(page.data)
  return (
    <SignoffSection anchor="checks" title="Checks" count={st.count} tone={st.tone} word={st.word}>
      <Loaded page={page} skeleton={<PageSkeleton rows={1} />}>
        {(d) =>
          d.rows.length === 0 ? (
            <EmptyState
              variant="card"
              icon={ListChecks}
              title="Nothing is planned yet"
              description="The Analyzer maps each requirement to its test when a task starts."
              action={
                <Button variant="outline" render={<Link to={conversationPath(id, "evidence/plan", detailed)} />}>
                  Open the plan
                </Button>
              }
            />
          ) : (
            <Checks d={d} detailed={detailed} />
          )
        }
      </Loaded>
    </SignoffSection>
  )
}
