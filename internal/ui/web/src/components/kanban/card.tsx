import { ArrowRight, Check, DotsSixVertical, GithubLogo, HandWaving, Hammer } from "@phosphor-icons/react"
import type { KeyboardEvent, PointerEvent } from "react"
import { Link } from "react-router"

import type { BoardAssignee, BoardCard, BoardNeed } from "@/api/types"
import { AssigneeAvatar } from "@/components/board/assignee-avatar"
import { PersonLink } from "@/components/person/person-link"
import { cardState, type BoardView } from "@/components/board/card-state"
import { ConfidenceMeter } from "@/components/board/confidence-meter"
import { PartPips, RolePips } from "@/components/kanban/pips"
import { Button } from "@/components/cone-labs/button"
import { DotWord } from "@/components/project/standing"
import { assigneeView, kindOf, safeGitHubURL, visibleLabels } from "@/lib/board"
import { useCan } from "@/components/connect-gate"
import { formatAgo } from "@/lib/format"
import { useLanding } from "@/lib/landing"
import { cn } from "@/lib/utils"
import { Tip } from "@/components/cone-labs/tooltip"
import type { Tone } from "@/components/status"

export type CardMode = "idle" | "placeholder" | "lifted"

type Props = {
  card: BoardCard
  assignees: BoardAssignee[]
  view: BoardView
  mode: CardMode
  draggable: boolean
  canEdit: boolean
  detailed?: boolean
  busy?: boolean
  onOpen: (card: BoardCard) => void
  onStart: (card: BoardCard) => void
  onAct: (card: BoardCard, need: BoardNeed) => void
  onReady: (card: BoardCard, ready: boolean) => void
  onPointerDown: (card: BoardCard, e: PointerEvent<HTMLElement>) => void
  onKeyDown: (card: BoardCard, e: KeyboardEvent<HTMLElement>) => void
  consumeClick: () => boolean
}

const asks: Record<BoardNeed, { text: string; action: string }> = {
  reply: { text: "Needs your answer", action: "Answer" },
  ok: { text: "Needs your OK", action: "Review" },
  build: { text: "Ready to build", action: "Build it" },
  retry: { text: "Stopped, needs a restart", action: "Try again" },
  signoff: { text: "Needs your sign-off", action: "Review and sign off" },
}

const quiet = "text-muted-foreground hover:text-foreground inline-flex min-h-8 items-center rounded underline-offset-2 outline-none hover:underline"

const tones = { success: "success", danger: "danger", warning: "warn", info: "info", neutral: "neutral" } as const satisfies Record<string, Tone>

export function KanbanCard({ card, assignees, view, mode, draggable, canEdit, detailed = false, busy = false, onOpen, onStart, onAct, onReady, onPointerDown, onKeyDown, consumeClick }: Props) {
  const landing = useLanding()
  const github = card.github ? safeGitHubURL(card.github.url) : undefined
  const pr = card.prUrl ? safeGitHubURL(card.prUrl) : undefined
  const state = cardState(card, view)
  const who = assigneeView(card.assignee, assignees)
  const run = card.run
  const need = run?.needs
  const can = useCan().startConversation
  const kind = kindOf(card.labels)
  const labels = visibleLabels(card.labels)
  const blocked = card.labels.includes("status:blocked")
  const stuck = run?.stuck === true && !run.running
  const finished = card.column === "done"
  return (
    <li
      data-board-card={card.id}
      data-needs={need ?? undefined}
      onPointerDown={(e) => onPointerDown(card, e)}
      className={cn(
        "bg-card group/card relative flex flex-col gap-2 overflow-hidden rounded-xl border p-4 shadow-xs transition-shadow select-none",
        draggable && "cursor-grab",
        mode === "placeholder" && "border-foreground/30 bg-transparent opacity-50 shadow-none [&>*]:invisible",
        mode === "lifted" && "ring-ring shadow-lg ring-2",
        mode === "idle" && "hover:shadow-sm",
      )}
    >
      {need && <span aria-hidden className={cn("absolute inset-y-0 inset-s-0 w-1", stuck ? "kerb-danger" : "kerb")} />}
      {finished && <span aria-hidden className="chequered pointer-events-none absolute top-0 inset-e-0 h-12 w-24 [mask-image:linear-gradient(to_bottom_left,black,transparent)]" />}
      <div className="text-muted-foreground relative flex min-h-5 items-center gap-1.5 text-xs">
        <span className="font-mono tabular-nums">#{card.number}</span>
        <span aria-hidden>·</span>
        <Tip label={new Date(card.createdAt * 1000).toLocaleString()}>
          <span>{formatAgo(card.createdAt)}</span>
        </Tip>
        {kind && (
          <>
            <span aria-hidden>·</span>
            <span>{kind}</span>
          </>
        )}
        {card.factory && (
          <Tip label="The factory opened this issue and moves it as it works">
            <span>{card.lane ? `Factory · ${card.lane}` : "Factory"}</span>
          </Tip>
        )}
        {card.github && github ? (
          <Tip label={`GitHub #${card.github.number}`}>
            <a
              data-no-drag
              href={github}
              target="_blank"
              rel="noreferrer"
              aria-label={`Open GitHub issue #${card.github.number}`}
              className="hover:text-foreground hover:bg-accent -my-1.5 grid size-8 place-items-center rounded-md outline-none"
            >
              <GithubLogo className="size-4" weight="fill" aria-hidden />
            </a>
          </Tip>
        ) : null}
        {draggable && (
          <span data-drag-handle aria-hidden className="-my-1.5 -me-2 ms-auto grid size-8 touch-none place-items-center rounded-md opacity-0 transition-opacity group-hover/card:opacity-60 [@media(pointer:coarse)]:opacity-60">
            <DotsSixVertical className="size-4" weight="bold" />
          </span>
        )}
      </div>
      <button
        type="button"
        data-card-open
        aria-roledescription={draggable ? "draggable card" : undefined}
        aria-describedby={draggable ? "board-drag-help" : undefined}
        onClick={() => {
          if (!consumeClick()) onOpen(card)
        }}
        onKeyDown={(e) => onKeyDown(card, e)}
        className="relative block min-h-8 w-full rounded text-start text-sm leading-snug font-medium text-pretty outline-none"
      >
        {card.title}
      </button>
      {(labels.length > 0 || blocked) && (
        <ul className="relative flex flex-wrap items-center gap-1.5 text-xs" aria-label="Labels">
          {blocked && (
            <li>
              <DotWord tone="warn" className="text-xs">
                Blocked
              </DotWord>
            </li>
          )}
          {labels.slice(0, 3).map((l) => (
            <li key={l} className="bg-muted text-muted-foreground rounded-md px-1.5 py-0.5">
              {l}
            </li>
          ))}
          {labels.length > 3 && <li className="text-muted-foreground">+{labels.length - 3}</li>}
        </ul>
      )}
      <DotWord tone={finished ? "neutral" : tones[state.tone]} className="relative max-w-full min-w-0 items-start text-xs whitespace-normal [&>span:first-child]:mt-1">
        <span className="line-clamp-2 min-w-0 text-pretty">{state.label}</span>
      </DotWord>
      {run && !finished && (
        <div className="relative grid gap-2">
          <RolePips run={run} />
          {detailed && <PartPips parts={run.parts} />}
        </div>
      )}
      {detailed && view === "factory" && <ConfidenceMeter value={card.confidence} className="relative" />}
      {need && (
        <div data-no-drag className="relative flex flex-wrap items-center justify-between gap-x-3 gap-y-2">
          <p className="flex items-center gap-1.5 text-xs leading-snug font-medium">
            <HandWaving className="text-primary size-4 shrink-0" weight="fill" aria-hidden />
            {asks[need].text}
          </p>
          <Tip label={(need === "build" || need === "retry") && !can.allowed ? can.reason : undefined}>
            <Button
              type="button"
              disabled={busy || ((need === "build" || need === "retry") && !can.allowed)}
              focusableWhenDisabled={(need === "build" || need === "retry") && !can.allowed}
              onClick={() => (need === "build" || need === "retry" ? onAct(card, need) : onOpen(card))}
              aria-label={`${asks[need].action}: ${card.title}`}
            >
              {(need === "build" || need === "retry") && <Hammer aria-hidden />}
              {asks[need].action}
            </Button>
          </Tip>
        </div>
      )}
      {card.column === "backlog" && canEdit && !card.requestId && !card.factory && (
        <div data-no-drag className="relative flex flex-wrap items-center gap-2">
          <Tip label={can.allowed ? undefined : can.reason}>
            <Button type="button" variant="outline" disabled={busy || !can.allowed} focusableWhenDisabled={!can.allowed} onClick={() => onStart(card)} aria-label={`Start work on ${card.title}`}>
              Start <ArrowRight aria-hidden />
            </Button>
          </Tip>
          {card.ready ? (
            <>
              <span className="text-muted-foreground inline-flex items-center gap-1 text-xs">
                <Check aria-hidden /> Ready for the factory
              </span>
              <button type="button" disabled={busy} onClick={() => onReady(card, false)} aria-label={`Take ${card.title} off the factory's list`} className={quiet}>
                Not ready
              </button>
            </>
          ) : (
            <Button type="button" variant="ghost" disabled={busy} onClick={() => onReady(card, true)} aria-label={`Mark ${card.title} ready for the factory`}>
              Mark ready
            </Button>
          )}
        </div>
      )}
      <div className="relative flex min-h-8 flex-wrap items-center justify-between gap-x-3 gap-y-1 border-t pt-2 text-xs">
        {view === "factory" ? (
          <span className="text-muted-foreground flex min-w-0 items-center gap-1.5">
            <AssigneeAvatar id={card.assignee} assignees={assignees} />
            {who.kind === "person" && who.id.includes("@") ? (
              <PersonLink email={who.id} data-no-drag className="truncate leading-8">
                {who.name}
              </PersonLink>
            ) : (
              <span className="truncate">{who.name}</span>
            )}
          </span>
        ) : (
          <span className="text-muted-foreground min-w-0 truncate">{card.factory ? "Opened by the factory" : card.mine ? "Filed by you" : card.createdBy ? `Filed by ${card.createdBy}` : "Filed on GitHub"}</span>
        )}
        <span className="flex shrink-0 items-center gap-3">
          {card.requestId && view === "factory" && (
            <Link data-no-drag to={landing(card.requestId)} className="text-primary inline-flex min-h-8 items-center rounded font-medium underline-offset-2 outline-none hover:underline">
              Open conversation
            </Link>
          )}
          {pr && (
            <a data-no-drag href={pr} target="_blank" rel="noreferrer" className={quiet}>
              Pull request
            </a>
          )}
        </span>
      </div>
    </li>
  )
}
