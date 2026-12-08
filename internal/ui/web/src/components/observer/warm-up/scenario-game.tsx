import { Check, ChartBar, ChatCircleDots, CalendarCheck, Handshake, Lightbulb, ListChecks, Question, Robot, Rocket, Scales, ShieldWarning, Sparkle, type Icon } from "@phosphor-icons/react"
import { AnimatePresence, motion, useReducedMotion, usePresence } from "motion/react"
import { useEffect, useRef, useState } from "react"

import type { TasteGame, TasteOption, TasteRound } from "@/api/types"
import { Badge } from "@/components/cone-labs/badge"
import type { RoundsAnswer } from "@/components/observer/warm-up/rounds-game"
import { spring, springCss } from "@/lib/motion"
import { cn } from "@/lib/utils"

const topics: Record<string, { label: string; icon: Icon }> = {
  typo: { label: "Release", icon: Rocket },
  recommend: { label: "Delegation", icon: Robot },
  package: { label: "Risk", icon: ShieldWarning },
  wow: { label: "Design", icon: Sparkle },
  numbers: { label: "Evidence", icon: ChartBar },
  launch: { label: "Launch day", icon: CalendarCheck },
  early: { label: "Review", icon: ListChecks },
  noopinion: { label: "Delegation", icon: Robot },
  feedback: { label: "People", icon: ChatCircleDots },
  scope: { label: "Scope", icon: Scales },
  supplier: { label: "Trust", icon: Handshake },
  idea: { label: "Planning", icon: Lightbulb },
}

const LETTERS = ["A", "B", "C", "D"]
const KEYS = ["1", "2", "3", "4"]
const BEAT_MS = 520
const BEAT_STILL_MS = 260

type Flight = { dir: number; still: boolean }

const flight = {
  enter: ({ still }: Flight) => ({ opacity: 0, y: still ? 0 : 14, scale: still ? 1 : 0.97 }),
  center: { opacity: 1, y: 0, x: 0, rotate: 0, scale: 1 },
  exit: ({ dir, still }: Flight) => (still ? { opacity: 0 } : { x: dir * 560, rotate: dir * 8, opacity: 0 }),
}

function shuffled<T>(items: readonly T[]): T[] {
  const out = [...items]
  for (let i = out.length - 1; i > 0; i--) {
    const buf = new Uint32Array(1)
    crypto.getRandomValues(buf)
    const j = (buf[0] ?? 0) % (i + 1)
    ;[out[i], out[j]] = [out[j] as T, out[i] as T]
  }
  return out
}

function Perforation() {
  return (
    <span aria-hidden className="relative -mx-6 block border-t border-dashed md:-mx-8">
      <span className="bg-background absolute -top-3 -start-3 size-6 rounded-full border" />
      <span className="bg-background absolute -top-3 -end-3 size-6 rounded-full border" />
    </span>
  )
}

function Ring({ icon: Glyph, held }: { icon: Icon; held: boolean }) {
  return (
    <span className="bg-muted text-muted-foreground relative grid size-12 shrink-0 place-items-center rounded-full">
      <svg aria-hidden viewBox="0 0 40 40" className="decision-ring absolute inset-0 size-full -rotate-90" data-held={held ? "" : undefined}>
        <circle cx="20" cy="20" r="18" pathLength="100" fill="none" strokeWidth="2" className="stroke-border" />
        <circle cx="20" cy="20" r="18" pathLength="100" fill="none" strokeWidth="2" strokeLinecap="round" className="decision-ring-arc stroke-primary/60" />
      </svg>
      <Glyph aria-hidden className="size-5" />
    </span>
  )
}

function ActionTile({ option, letter, shortcut, state, onPick }: { option: TasteOption; letter: string; shortcut: string; state: "open" | "chosen" | "passed"; onPick: () => void }) {
  return (
    <button
      type="button"
      aria-disabled={state === "open" ? undefined : true}
      aria-keyshortcuts={`${shortcut} ${letter}`}
      onClick={onPick}
      className={cn(
        "focus-visible:ring-ring/50 relative flex min-h-24 w-full items-center gap-4 rounded-2xl border p-4 text-start outline-none focus-visible:ring-[3px] md:min-h-28",
        "transition-[background-color,border-color,opacity,transform] spring-spatial-fast motion-reduce:transition-[background-color,border-color,opacity]",
        state === "open" && "bg-card hover:bg-accent active:bg-accent/60 hover:border-foreground/25 active:scale-[0.985]",
        state === "chosen" && "border-primary bg-primary/10 scale-[1.015] motion-reduce:scale-100",
        state === "passed" && "bg-card opacity-40",
      )}
    >
      <span
        aria-hidden
        className={cn("grid size-11 shrink-0 place-items-center rounded-xl text-lg font-semibold transition-colors spring-effects-fast", state === "chosen" ? "bg-primary text-primary-foreground" : "bg-muted text-muted-foreground")}
      >
        {state === "chosen" ? <Check weight="bold" className="size-5" /> : letter}
      </span>
      <span className="text-lg leading-snug font-medium text-pretty">{option.title}</span>
    </button>
  )
}

function Ticket({ round, options, chosenId, held, fly, onPick }: { round: TasteRound; options: TasteOption[]; chosenId: string | null; held: boolean; fly: Flight; onPick: (id: string, position: number) => void }) {
  const [present] = usePresence()
  const prompt = useRef<HTMLParagraphElement>(null)
  const topic = topics[round.id] ?? { label: "Dilemma", icon: Question }
  useEffect(() => {
    prompt.current?.focus({ preventScroll: true })
  }, [])
  return (
    <motion.section
      variants={flight}
      custom={fly}
      initial="enter"
      animate="center"
      exit="exit"
      transition={{ default: spring("spatial-default"), opacity: spring("effects-default") }}
      inert={!present}
      aria-hidden={present ? undefined : true}
      aria-labelledby={`scenario-${round.id}`}
      className="bg-card relative z-10 col-start-1 row-start-1 grid content-start gap-5 overflow-hidden rounded-3xl border p-6 shadow-md md:p-8"
    >
      <div className="flex items-center gap-3">
        <Ring icon={topic.icon} held={held} />
        <Badge variant="outline" className="px-2.5 py-0.5 text-sm font-normal">
          {topic.label}
        </Badge>
      </div>
      <p id={`scenario-${round.id}`} ref={prompt} tabIndex={-1} data-focus-contained className="text-2xl leading-tight font-semibold tracking-tight text-balance md:text-3xl">
        {round.prompt}
      </p>
      <Perforation />
      <div className="grid gap-3 md:grid-cols-2">
        {options.map((o, i) => (
          <ActionTile key={o.id} option={o} letter={LETTERS[i] ?? ""} shortcut={KEYS[i] ?? ""} state={chosenId === null ? "open" : chosenId === o.id ? "chosen" : "passed"} onPick={() => onPick(o.id, i)} />
        ))}
      </div>
    </motion.section>
  )
}

export function ScenarioGame({ game, onDone }: { game: TasteGame; onDone: (answer: RoundsAnswer) => void }) {
  const total = game.rounds.length
  const [index, setIndex] = useState(0)
  const [picks, setPicks] = useState<string[]>([])
  const [chosen, setChosen] = useState<string | null>(null)
  const [dir, setDir] = useState(1)
  const [order] = useState(() => game.rounds.map((r) => shuffled(r.options)))
  const timers = useRef<number[]>([])
  const reduce = useReducedMotion() ?? false
  const still = reduce || document.documentElement.dataset.motion === "paused"
  const round = game.rounds[index]
  const options = order[index] ?? round?.options ?? []

  useEffect(() => {
    const pending = timers.current
    return () => pending.forEach((t) => window.clearTimeout(t))
  }, [])

  const choose = (id: string, position: number) => {
    if (!round || chosen !== null) return
    setChosen(id)
    timers.current.push(
      window.setTimeout(
        () => {
          const next = [...picks, `${round.id}:${id}`]
          setPicks(next)
          setChosen(null)
          setDir(position % 2 === 0 ? -1 : 1)
          setIndex(index + 1)
          if (index + 1 === total) timers.current.push(window.setTimeout(() => onDone({ picks: next, sample: "" }), still ? 0 : springCss("spatial-default").duration))
        },
        still ? BEAT_STILL_MS : BEAT_MS,
      ),
    )
  }

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.metaKey || e.ctrlKey || e.altKey || e.repeat) return
      const key = e.key.toLowerCase()
      const position = KEYS.includes(key) ? KEYS.indexOf(key) : LETTERS.map((l) => l.toLowerCase()).indexOf(key)
      const option = options[position]
      if (option) choose(option.id, position)
    }
    document.addEventListener("keydown", onKey)
    return () => document.removeEventListener("keydown", onKey)
  })

  const remaining = total - index - 1
  const fly: Flight = { dir, still }

  return (
    <div className="grid gap-4">
      <div className="grid gap-3">
        <div className="flex items-baseline justify-between gap-3">
          <p role="status" className="text-muted-foreground text-sm tabular-nums">
            Card {Math.min(index + 1, total)} of {total}
          </p>
          <p className="text-muted-foreground hidden text-sm md:block">Press 1 to 4, or A to D.</p>
        </div>
        <div role="progressbar" aria-label={game.title} aria-valuemin={0} aria-valuemax={total} aria-valuenow={Math.min(index, total)} className="flex gap-1.5">
          {game.rounds.map((r, i) => (
            <span key={r.id} className={cn("h-1.5 flex-1 rounded-full transition-colors spring-effects-default", i < index ? "bg-primary" : "bg-muted")} />
          ))}
        </div>
      </div>
      <div className="relative mx-auto grid w-full max-w-4xl pb-7">
        <span aria-hidden className={cn("bg-card absolute inset-x-0 top-0 bottom-7 translate-y-3.5 scale-[0.97] rounded-3xl border shadow-sm transition-[opacity,translate,scale] spring-effects-default", remaining > 0 ? "opacity-100" : "opacity-0")} />
        <span aria-hidden className={cn("bg-muted absolute inset-x-0 top-0 bottom-7 translate-y-7 scale-[0.94] rounded-3xl border transition-[opacity,translate,scale] spring-effects-default", remaining > 1 ? "opacity-100" : "opacity-0")} />
        <AnimatePresence initial={false} custom={fly}>
          {round && <Ticket key={round.id} round={round} options={options} chosenId={chosen} held={chosen !== null} fly={fly} onPick={choose} />}
        </AnimatePresence>
      </div>
    </div>
  )
}
