import { Funnel } from "@phosphor-icons/react"

import type { BoardAssignee } from "@/api/types"
import { AssigneeSelect } from "@/components/board/assignee-select"
import { Badge } from "@/components/cone-labs/badge"
import { Button } from "@/components/cone-labs/button"
import { Label } from "@/components/cone-labs/label"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/cone-labs/popover"
import { ToggleGroup, ToggleGroupItem } from "@/components/cone-labs/toggle-group"
import { Tip } from "@/components/cone-labs/tooltip"
import { DotWord } from "@/components/project/standing"
import { Chips, SearchInput } from "@/components/ui-kit"
import { activeFilterCount, confidenceLabels, noFilters, type BoardFilters, type BoardScope } from "@/lib/board"

const factoryScopes: { value: BoardScope; label: string }[] = [
  { value: "all", label: "All" },
  { value: "mine", label: "Mine" },
  { value: "needs", label: "Needs you" },
  { value: "unassigned", label: "Unassigned" },
]

const clientScopes: { value: BoardScope; label: string }[] = [
  { value: "all", label: "All" },
  { value: "mine", label: "My tickets" },
  { value: "needs", label: "Needs you" },
]

export function FilterMenu({ filters, onChange, labels, assignees }: { filters: BoardFilters; onChange: (f: BoardFilters) => void; labels: string[]; assignees: BoardAssignee[] }) {
  const count = activeFilterCount(filters)
  return (
    <Popover>
      <PopoverTrigger
        render={
          <Button type="button" variant="outline" aria-label={count > 0 ? `Filter, ${count} active` : "Filter"}>
            <Funnel aria-hidden /> Filter
            {count > 0 && (
              <Badge variant="secondary" className="min-h-4 min-w-4 px-1 text-xs tabular-nums">
                {count}
              </Badge>
            )}
          </Button>
        }
      />
      <PopoverContent align="start" className="w-80 max-w-[calc(100vw-2rem)] gap-4">
        <div className="grid gap-1.5">
          <Label>Labels</Label>
          {labels.length === 0 ? (
            <p className="text-muted-foreground text-xs">No issue has a label yet.</p>
          ) : (
            <ToggleGroup
              aria-label="Labels"
              multiple
              variant="outline"
              size="default"
              spacing={1.5}
              className="flex-wrap"
              value={filters.labels}
              onValueChange={(next) => onChange({ ...filters, labels: next })}
            >
              {labels.map((l) => (
                <ToggleGroupItem key={l} value={l} className="rounded-full px-2.5">
                  {l}
                </ToggleGroupItem>
              ))}
            </ToggleGroup>
          )}
        </div>
        <div className="grid gap-1.5">
          <Label>Assignee</Label>
          <AssigneeSelect value={filters.assignee} assignees={assignees} onChange={(id) => onChange({ ...filters, assignee: id })} label="Filter by assignee" className="w-full" />
        </div>
        <div className="grid gap-1.5">
          <Label>Confidence at least</Label>
          <ToggleGroup
            aria-label="Minimum confidence"
            variant="outline"
            spacing={1}
            className="w-full"
            value={[String(filters.minConfidence)]}
            onValueChange={(next) => next[0] !== undefined && onChange({ ...filters, minConfidence: Number(next[0]) })}
          >
            {[0, 1, 2, 3, 4, 5].map((n) => (
              <Tip key={n} label={confidenceLabels[n]}>
                <ToggleGroupItem value={String(n)} className="flex-1 tabular-nums">
                  {n}
                </ToggleGroupItem>
              </Tip>
            ))}
          </ToggleGroup>
        </div>
        <Button type="button" variant="ghost" disabled={count === 0} onClick={() => onChange({ ...noFilters, scope: filters.scope, query: filters.query })} className="justify-self-start">
          Clear filters
        </Button>
      </PopoverContent>
    </Popover>
  )
}

export function BoardToolbar({
  view,
  live,
  filters,
  onChange,
  labels,
  assignees,
  counts,
}: {
  view: "client" | "factory"
  live: boolean
  filters: BoardFilters
  onChange: (f: BoardFilters) => void
  labels: string[]
  assignees: BoardAssignee[]
  counts: Record<BoardScope, number>
}) {
  const client = view === "client"
  const scopes = client ? clientScopes : factoryScopes
  return (
    <div className="mb-4 flex flex-wrap items-center gap-2">
      <Chips label="Which cards" value={filters.scope} onChange={(scope) => onChange({ ...filters, scope })} options={scopes.map((s) => ({ ...s, count: counts[s.value] }))} />
      {!client && <FilterMenu filters={filters} onChange={onChange} labels={labels} assignees={assignees} />}
      <SearchInput value={filters.query} onChange={(query) => onChange({ ...filters, query })} label="Search cards" placeholder="Search cards" className="w-full @2xl/main:w-64 [&_input]:min-h-8" />
      {live && (
        <span role="status" className="ms-auto">
          <DotWord tone="info" pulse className="text-muted-foreground text-xs">
            Updating live
          </DotWord>
        </span>
      )}
    </div>
  )
}
