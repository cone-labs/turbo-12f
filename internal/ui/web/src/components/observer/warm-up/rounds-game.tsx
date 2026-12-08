import { ArrowCounterClockwise } from "@phosphor-icons/react"
import { useReducedMotion } from "motion/react"
import { useEffect, useState } from "react"

import type { TasteGame, TasteOption } from "@/api/types"
import { Button } from "@/components/cone-labs/button"
import { Input } from "@/components/cone-labs/input"
import { ChatPreview, MiniScreen } from "@/components/observer/warm-up/mini-screen"
import { MotionPreview } from "@/components/observer/warm-up/motion-preview"
import { cn } from "@/lib/utils"

export type RoundsAnswer = { picks: string[]; sample: string }

const SAMPLE_MAX = 200

// The server lists options in a fixed order; a person who always sees the same one first leans towards it.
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

const moves = (o: TasteOption) => o.style?.layout === "motion" || o.style?.layout === "loading"

function Choice({ option, prompt, dim, replay, onPick }: { option: TasteOption; prompt: string; dim: boolean; replay: number; onPick: (beatMs: number) => void }) {
  const chat = option.style?.layout === "chat"
  return (
    <button
      type="button"
      onClick={(e) => onPick(parseFloat(getComputedStyle(e.currentTarget).transitionDuration) * 1000 || 0)}
      className={cn(
        "bg-card hover:bg-accent focus-visible:ring-ring/50 grid min-h-16 w-full content-start gap-3 rounded-xl border p-3 text-start outline-none focus-visible:ring-[3px]",
        "active:bg-accent/60 transition-[background-color,opacity] spring-effects-fast",
        dim && "opacity-40",
      )}
    >
      {chat ? (
        <ChatPreview incoming={prompt} text={option.title} />
      ) : option.style ? (
        // A new key restarts the preview's animation; feel-now lets a person who asked to see it play it once, even when
        // their device asks for less motion.
        <span key={replay} className={cn("block", replay > 0 && "feel-now")}>
          {option.style.layout === "motion" ? <MotionPreview style={option.style} /> : <MiniScreen style={option.style} />}
        </span>
      ) : null}
      {!chat && (
        <span className="grid gap-1 px-1">
          <span className={option.style ? "text-sm font-medium text-pretty" : "text-base text-pretty"}>{option.title}</span>
          {option.hint && <span className="text-muted-foreground text-xs text-pretty">{option.hint}</span>}
        </span>
      )}
    </button>
  )
}

/**
 * Three or four cards a round, one tap each. Used by Pick your screen, Feel it, Ship it? and Say it your way: the page
 * only draws the rounds the server sent and returns what was picked; the server decides what a pick means.
 */
export function RoundsGame({ game, onDone }: { game: TasteGame; onDone: (answer: RoundsAnswer) => void }) {
  const [index, setIndex] = useState(0)
  const [picks, setPicks] = useState<string[]>([])
  const [sample, setSample] = useState("")
  const [chosen, setChosen] = useState<{ id: string; beatMs: number } | null>(null)
  const [replays, setReplays] = useState<Record<string, number>>({})
  const [order] = useState(() => game.rounds.map((r) => shuffled(r.options)))
  const reduce = useReducedMotion() ?? false
  const round = game.rounds[index]
  const writing = round === undefined && game.kind === "voice"
  const showsMotion = round?.options.some(moves) ?? false

  const pick = (id: string) => {
    if (!round) return
    const next = [...picks, `${round.id}:${id}`]
    setPicks(next)
    setReplays({})
    if (index + 1 === game.rounds.length && game.kind !== "voice") onDone({ picks: next, sample: "" })
    else setIndex(index + 1)
  }

  // A short beat on the card you tapped, then on to the next round. The others dim; taps during the beat are ignored.
  useEffect(() => {
    if (!chosen) return
    const t = window.setTimeout(() => {
      setChosen(null)
      pick(chosen.id)
    }, chosen.beatMs)
    return () => window.clearTimeout(t)
  }, [chosen]) // eslint-disable-line react-hooks/exhaustive-deps -- pick reads the state the beat froze

  return (
    <div className="grid gap-4">
      <div role="progressbar" aria-label={game.title} aria-valuemin={0} aria-valuemax={game.rounds.length} aria-valuenow={Math.min(index, game.rounds.length)} className="flex gap-1">
        {game.rounds.map((r, i) => (
          <span key={r.id} className={cn("h-1 flex-1 rounded-full transition-colors spring-effects-default", i < index ? "bg-primary" : "bg-muted")} />
        ))}
      </div>
      {round ? (
        <div key={round.id} className="grid gap-3 transition-opacity spring-effects-default starting:opacity-0">
          <p className="text-base font-medium text-balance">{round.prompt}</p>
          {showsMotion && reduce && <p className="text-muted-foreground text-sm">These only move when you press Replay.</p>}
          <div className="grid gap-3 sm:grid-cols-2">
            {(order[index] ?? round.options).map((o) => (
              <div key={o.id} className="relative">
                <Choice option={o} prompt={round.prompt} replay={replays[o.id] ?? 0} dim={chosen !== null && chosen.id !== o.id} onPick={(beatMs) => !chosen && setChosen({ id: o.id, beatMs })} />
                {moves(o) && (
                  <button
                    type="button"
                    aria-label={`Replay ${o.title}`}
                    onClick={() => setReplays((r) => ({ ...r, [o.id]: (r[o.id] ?? 0) + 1 }))}
                    className="bg-card/80 text-muted-foreground hover:text-foreground focus-visible:ring-ring/50 absolute top-5 end-5 grid size-8 place-items-center rounded-full border outline-none focus-visible:ring-[3px]"
                  >
                    <ArrowCounterClockwise aria-hidden className="size-4" />
                  </button>
                )}
              </div>
            ))}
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
          <label htmlFor="warm-up-sample" className="text-base font-medium text-balance">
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
