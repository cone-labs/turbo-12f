import { ArrowCounterClockwise, Pause, Play } from "@phosphor-icons/react"
import { useReducedMotion } from "motion/react"
import { useEffect, useRef, useState } from "react"

import type { TasteGame, TasteOption } from "@/api/types"
import { Button } from "@/components/cone-labs/button"
import { Input } from "@/components/cone-labs/input"
import { ChatPreview, MiniScreen } from "@/components/observer/warm-up/mini-screen"
import { MotionPreview } from "@/components/observer/warm-up/motion-preview"
import { cn } from "@/lib/utils"

export type RoundsAnswer = { picks: string[]; sample: string }

const SAMPLE_MAX = 200

export function shuffled<T>(items: readonly T[]): T[] {
  const out = [...items]
  for (let i = out.length - 1; i > 0; i--) {
    const buf = new Uint32Array(1)
    crypto.getRandomValues(buf)
    const j = (buf[0] ?? 0) % (i + 1)
    ;[out[i], out[j]] = [out[j] as T, out[i] as T]
  }
  return out
}

const moves = (o: TasteOption) => o.style?.layout === "motion" || o.style?.layout === "loading"

type Feel = { run: number; paused: boolean }

const roundButton =
  "bg-card/90 text-muted-foreground hover:text-foreground hover:bg-card focus-visible:ring-ring/50 grid size-9 place-items-center rounded-full border outline-none transition-colors spring-effects-fast focus-visible:ring-[3px]"

function Choice({
  option,
  prompt,
  dim,
  feel,
  previewRef,
  onPick,
}: {
  option: TasteOption
  prompt: string
  dim: boolean
  feel: Feel
  previewRef: (el: HTMLElement | null) => void
  onPick: (beatMs: number) => void
}) {
  const chat = option.style?.layout === "chat"
  return (
    <button
      type="button"
      onClick={(e) => onPick(parseFloat(getComputedStyle(e.currentTarget).transitionDuration) * 1000 || 0)}
      className={cn(
        "bg-card hover:bg-accent focus-visible:ring-ring/50 grid min-h-20 w-full content-start gap-4 rounded-2xl border p-4 text-start outline-none focus-visible:ring-[3px] fit:gap-2 fit:p-3 fit:@5xl:gap-3 short:fit:p-2",
        "active:bg-accent/60 transition-[background-color,opacity] spring-effects-fast",
        dim && "opacity-40",
      )}
    >
      {chat ? (
        <ChatPreview incoming={prompt} text={option.title} />
      ) : option.style ? (
        <span key={feel.run} ref={previewRef} className={cn("block", feel.run > 0 && "feel-now", feel.paused && "feel-paused")}>
          {option.style.layout === "motion" ? <MotionPreview style={option.style} /> : <MiniScreen style={option.style} />}
        </span>
      ) : null}
      {!chat && (
        <span className="grid gap-1 px-1">
          <span className={option.style ? "text-base font-medium text-pretty" : "text-lg text-pretty"}>{option.title}</span>
          {option.hint && <span className="text-muted-foreground text-sm text-pretty">{option.hint}</span>}
        </span>
      )}
    </button>
  )
}

export function RoundsGame({ game, onDone }: { game: TasteGame; onDone: (answer: RoundsAnswer) => void }) {
  const [index, setIndex] = useState(0)
  const [picks, setPicks] = useState<string[]>([])
  const [sample, setSample] = useState("")
  const [chosen, setChosen] = useState<string | null>(null)
  const beat = useRef(0)
  const [feels, setFeels] = useState<Record<string, Feel>>({})
  const previews = useRef(new Map<string, HTMLElement>())
  const [order] = useState(() => game.rounds.map((r) => shuffled(r.options)))
  const reduce = useReducedMotion() ?? false
  const round = game.rounds[index]
  const writing = round === undefined && game.kind === "voice"
  const showsMotion = round?.options.some(moves) ?? false
  const autoplays = !reduce && document.documentElement.dataset.motion !== "paused"
  const feelOf = (id: string): Feel => feels[id] ?? { run: 0, paused: !autoplays }

  const pick = (id: string) => {
    if (!round) return
    const next = [...picks, `${round.id}:${id}`]
    setPicks(next)
    setFeels({})
    if (index + 1 === game.rounds.length && game.kind !== "voice") onDone({ picks: next, sample: "" })
    else setIndex(index + 1)
  }

  useEffect(() => () => window.clearTimeout(beat.current), [])

  const choose = (id: string, beatMs: number) => {
    if (chosen) return
    setChosen(id)
    beat.current = window.setTimeout(() => {
      setChosen(null)
      pick(id)
    }, beatMs)
  }

  const moving = round ? round.options.filter(moves).map((o) => o.id) : []
  const alive = (id: string) => {
    const el = previews.current.get(id)
    return el?.getAnimations ? el.getAnimations({ subtree: true }).length > 0 : true
  }
  const update = (ids: string[], change: (cur: Feel, id: string) => Feel) =>
    setFeels((all) => {
      const next = { ...all }
      for (const id of ids) next[id] = change(all[id] ?? { run: 0, paused: !autoplays }, id)
      return next
    })
  const play = (ids: string[]) => update(ids, (cur, id) => ({ run: cur.run + ((autoplays || cur.run > 0) && alive(id) ? 0 : 1), paused: false }))
  const pause = (ids: string[]) => update(ids, (cur) => ({ ...cur, paused: true }))
  const replay = (ids: string[]) => update(ids, (cur) => ({ run: cur.run + 1, paused: false }))

  return (
    <div className="grid gap-5 fit:gap-3">
      <div role="progressbar" aria-label={game.title} aria-valuemin={0} aria-valuemax={game.rounds.length} aria-valuenow={Math.min(index, game.rounds.length)} className="flex gap-1.5">
        {game.rounds.map((r, i) => (
          <span key={r.id} className={cn("h-1.5 flex-1 rounded-full transition-colors spring-effects-default", i < index ? "bg-primary" : "bg-muted")} />
        ))}
      </div>
      {round ? (
        <div key={round.id} className="grid gap-4 transition-opacity spring-effects-default starting:opacity-0 fit:gap-3">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <p className="text-xl font-medium text-balance">{round.prompt}</p>
            {showsMotion && (
              <div role="group" aria-label="All animations" className="flex flex-wrap gap-2">
                <Button type="button" size="sm" variant="outline" onClick={() => play(moving)}>
                  <Play aria-hidden weight="fill" /> Play all
                </Button>
                <Button type="button" size="sm" variant="outline" onClick={() => pause(moving)}>
                  <Pause aria-hidden weight="fill" /> Pause all
                </Button>
                <Button type="button" size="sm" variant="outline" onClick={() => replay(moving)}>
                  <ArrowCounterClockwise aria-hidden /> Replay all
                </Button>
              </div>
            )}
          </div>
          {showsMotion && !autoplays && <p className="text-muted-foreground text-sm">These only move when you press Play or Replay.</p>}
          <div className="grid gap-4 fit:gap-3 md:grid-cols-2 fit:@5xl:grid-cols-4">
            {(order[index] ?? round.options).map((o) => {
              const feel = feelOf(o.id)
              return (
                <div key={o.id} className="relative">
                  <Choice
                    option={o}
                    prompt={round.prompt}
                    feel={feel}
                    dim={chosen !== null && chosen !== o.id}
                    previewRef={(el) => {
                      if (el) previews.current.set(o.id, el)
                      else previews.current.delete(o.id)
                    }}
                    onPick={(beatMs) => choose(o.id, beatMs)}
                  />
                  {moves(o) && (
                    <div className="absolute top-6 end-6 flex gap-1.5">
                      <button type="button" aria-label={`${feel.paused ? "Play" : "Pause"} ${o.title}`} onClick={() => (feel.paused ? play([o.id]) : pause([o.id]))} className={roundButton}>
                        {feel.paused ? <Play aria-hidden weight="fill" className="size-4" /> : <Pause aria-hidden weight="fill" className="size-4" />}
                      </button>
                      <button type="button" aria-label={`Replay ${o.title}`} onClick={() => replay([o.id])} className={roundButton}>
                        <ArrowCounterClockwise aria-hidden className="size-4" />
                      </button>
                    </div>
                  )}
                </div>
              )
            })}
          </div>
        </div>
      ) : writing ? (
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            onDone({ picks, sample })
          }}
        >
          <label htmlFor="warm-up-sample" className="text-xl font-medium text-balance">
            A client says the page feels slow. Reply in your own words.
          </label>
          <Input id="warm-up-sample" autoFocus value={sample} maxLength={SAMPLE_MAX} placeholder="For example: Thanks, which page was it?" onChange={(e) => setSample(e.target.value)} />
          <p className="text-muted-foreground text-xs">I keep your reply as an example of how you write.</p>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="ghost" onClick={() => onDone({ picks, sample: "" })}>
              Skip
            </Button>
            <Button type="submit" disabled={sample.trim() === ""}>
              Done
            </Button>
          </div>
        </form>
      ) : null}
    </div>
  )
}
