import { ChatCircleText, FlagCheckered, Funnel, GitMerge, GithubLogo, Hammer, Lightbulb, MagnifyingGlass, Plus, Robot, ShieldCheck, Tray, Warning, type Icon } from "@phosphor-icons/react"
import { useState, type KeyboardEvent, type PointerEvent } from "react"

import type { BoardAssignee, BoardAutomation, BoardCard, BoardColumn, BoardColumnId, BoardNeed } from "@/api/types"
import type { BoardView } from "@/components/board/card-state"
import { Button } from "@/components/cone-labs/button"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/cone-labs/popover"
import { Switch } from "@/components/cone-labs/switch"
import { Tip } from "@/components/cone-labs/tooltip"
import { EmptyState } from "@/components/empty-state"
import { KanbanCard, type CardMode } from "@/components/kanban/card"
import { formatAgo } from "@/lib/format"
import { cn } from "@/lib/utils"

export const automationIcons: Record<string, Icon> = {
  github: GithubLogo,
  plan: Lightbulb,
  agent: Robot,
  comments: ChatCircleText,
  checks: ShieldCheck,
  merge: GitMerge,
}

export function AutomationRow({ automation, canEdit, busy, onToggle }: { automation: BoardAutomation; canEdit: boolean; busy: boolean; onToggle: (key: string, on: boolean) => void }) {
  const Glyph = automationIcons[automation.icon] ?? Robot
  const detail = !automation.available ? automation.reason : automation.lastNote ? `${automation.lastNote}${automation.lastRun ? `, ${formatAgo(automation.lastRun)}` : ""}` : ""
  return (
    <li className="flex min-h-10 items-center gap-3 py-2">
      <Glyph className={cn("size-4 shrink-0", automation.enabled ? "text-foreground" : "text-muted-foreground")} aria-hidden />
      <div className="min-w-0 flex-1">
        <p className={cn("text-sm text-pretty", !automation.enabled && "text-muted-foreground")}>{automation.label}</p>
        {detail && <p className="text-muted-foreground text-xs text-pretty">{detail}</p>}
      </div>
      <Switch
        checked={automation.enabled}
        disabled={!canEdit || !automation.available || busy}
        onCheckedChange={(on) => onToggle(automation.key, on)}
        aria-label={`${automation.label}: ${automation.enabled ? "on" : "off"}`}
        data-no-drag
      />
    </li>
  )
}

function AutomationMenu({ column, canEdit, busyKey, onToggle, onSettings }: { column: BoardColumn; canEdit: boolean; busyKey: string; onToggle: (key: string, on: boolean) => void; onSettings: () => void }) {
  const [open, setOpen] = useState(false)
  const running = column.automations.filter((a) => a.enabled && a.available)
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <Tip label={running.length > 0 ? `Automation: ${running.map((a) => a.label).join(", ")}` : "Automation: none on"}>
        <PopoverTrigger render={<Button type="button" variant="ghost" aria-label={`${column.name} automation, ${running.length} on`} />}>
          <Robot className={cn(running.length === 0 && "text-muted-foreground")} aria-hidden />
          <span className="text-muted-foreground tabular-nums">{running.length}</span>
        </PopoverTrigger>
      </Tip>
      <PopoverContent align="end" className="w-80 max-w-[calc(100vw-2rem)] gap-2 p-3">
        <p className="text-sm font-medium">{column.name} automation</p>
        <ul aria-label={`${column.name} automations`} className="divide-foreground/8 divide-y">
          {column.automations.map((a) => (
            <AutomationRow key={a.key} automation={a} canEdit={canEdit} busy={busyKey === a.key} onToggle={onToggle} />
          ))}
        </ul>
        <Button
          type="button"
          variant="ghost"
          className="justify-start"
          onClick={() => {
            setOpen(false)
            onSettings()
          }}
        >
          All settings
        </Button>
      </PopoverContent>
    </Popover>
  )
}

type Props = {
  column: BoardColumn
  detailed: boolean
  view: BoardView
  assignees: BoardAssignee[]
  canEdit: boolean
  canCreate: boolean
  modeOf: (id: string) => CardMode
  busyAutomation: string
  busyCard: string
  filtered: boolean
  githubUnread: boolean
  onOpen: (card: BoardCard) => void
  onStart: (card: BoardCard) => void
  onAct: (card: BoardCard, need: BoardNeed) => void
  onReady: (card: BoardCard, ready: boolean) => void
  onCreate: () => void
  onSettings: () => void
  onToggle: (key: string, on: boolean) => void
  onPointerDown: (card: BoardCard, e: PointerEvent<HTMLElement>) => void
  onKeyDown: (card: BoardCard, e: KeyboardEvent<HTMLElement>) => void
  consumeClick: () => boolean
}

const quietEmpty: Record<BoardColumnId, { icon: Icon; title: string }> = {
  backlog: { icon: Tray, title: "No tickets yet" },
  implement: { icon: Hammer, title: "Nothing in progress" },
  verify: { icon: MagnifyingGlass, title: "Nothing being checked" },
  done: { icon: FlagCheckered, title: "Nothing done yet" },
}

function EmptyColumn({ id, filtered, client, githubUnread, canCreate, onCreate }: { id: BoardColumnId; filtered: boolean; client: boolean; githubUnread: boolean; canCreate: boolean; onCreate: () => void }) {
  if (filtered) return <EmptyState variant="inline" icon={Funnel} title="No cards match the filters." />
  if (id !== "backlog") return <EmptyState variant="inline" icon={quietEmpty[id].icon} title={quietEmpty[id].title} />
  const create = canCreate ? (
    <Button type="button" variant="outline" onClick={onCreate}>
      <Plus weight="bold" aria-hidden /> New ticket
    </Button>
  ) : undefined
  if (githubUnread && !client) return <EmptyState variant="card" icon={Warning} title="GitHub issues could not be read" action={create} />
  if (client) return <EmptyState variant="card" icon={Tray} title="Nothing filed yet" description="Send the team your first ticket." action={create} />
  return create ? <EmptyState variant="card" icon={Tray} title="No tickets yet" action={create} /> : <EmptyState variant="inline" icon={Tray} title="No tickets yet" />
}

export function BoardColumnView({ column, detailed, view, assignees, canEdit, canCreate, modeOf, busyAutomation, busyCard, filtered, githubUnread, onOpen, onStart, onAct, onReady, onCreate, onSettings, onToggle, onPointerDown, onKeyDown, consumeClick }: Props) {
  const heading = `board-column-${column.id}`
  const client = view === "client"
  const last = column.id === "done"
  return (
    <section data-board-column={column.id} aria-labelledby={heading} className="flex min-w-0 snap-start flex-col gap-2">
      <header className="flex min-h-8 items-center gap-2 ps-1">
        <h2 id={heading} className="text-sm font-medium">
          {column.name}
        </h2>
        <span className="text-muted-foreground text-xs tabular-nums">
          {column.cards.length}
          <span className="sr-only"> cards</span>
        </span>
        <div className="ms-auto flex items-center gap-1">
          {column.id === "backlog" && canCreate && (
            <Tip label="New ticket (N)">
              <Button type="button" variant="ghost" size="icon" aria-label="New ticket in Backlog" onClick={onCreate}>
                <Plus weight="bold" aria-hidden />
              </Button>
            </Tip>
          )}
          {!client && <AutomationMenu column={column} canEdit={canEdit} busyKey={busyAutomation} onToggle={onToggle} onSettings={onSettings} />}
        </div>
      </header>
      <div className="bg-muted/40 relative flex min-h-24 flex-1 flex-col rounded-xl p-2">
        {last && <span aria-hidden className="chequered pointer-events-none absolute inset-x-0 top-0 h-24 rounded-t-xl [mask-image:linear-gradient(to_bottom,black,transparent)]" />}
        <ul aria-label={`${column.name} cards`} className="relative flex flex-1 flex-col gap-2">
          {column.cards.map((card) => (
            <KanbanCard
              key={card.id}
              card={card}
              assignees={assignees}
              view={view}
              mode={modeOf(card.id)}
              draggable={canEdit}
              canEdit={canEdit}
              detailed={detailed}
              busy={busyCard === card.id}
              onOpen={onOpen}
              onStart={onStart}
              onAct={onAct}
              onReady={onReady}
              onPointerDown={onPointerDown}
              onKeyDown={onKeyDown}
              consumeClick={consumeClick}
            />
          ))}
          {column.cards.length === 0 && (
            <li className="flex flex-1 flex-col justify-center">
              <EmptyColumn id={column.id} filtered={filtered} client={client} githubUnread={githubUnread} canCreate={canCreate} onCreate={onCreate} />
            </li>
          )}
        </ul>
      </div>
    </section>
  )
}
