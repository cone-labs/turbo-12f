import { Eye } from "@phosphor-icons/react"
import { useEffect, useRef, useState, type CSSProperties } from "react"

import { answerGuess, playWarmUp } from "@/api/observer"
import type { TasteGame, TasteGameKind, TasteGuess, TastePlayResult } from "@/api/types"
import { Button } from "@/components/cone-labs/button"
import { Dialog, DialogHeader, DialogPopup, DialogTitle } from "@/components/cone-labs/dialog"
import { Spinner } from "@/components/cone-labs/spinner"
import { toast } from "@/components/cone-labs/sonner"
import { BalloonsGame, type BalloonsAnswer } from "@/components/observer/warm-up/balloons-game"
import { PickGame } from "@/components/observer/warm-up/pick-game"
import { RoundsGame, type RoundsAnswer } from "@/components/observer/warm-up/rounds-game"
import { ScenarioGame } from "@/components/observer/warm-up/scenario-game"

export type WarmUpStep = { at: number; of: number; next?: TasteGame; onNext: () => void }

const widths: Record<TasteGameKind, string> = {
  duel: "sm:max-w-[min(72rem,92vw)]",
  voice: "sm:max-w-[min(72rem,92vw)]",
  scenario: "sm:max-w-[min(64rem,92vw)]",
  pick: "sm:max-w-[min(64rem,92vw)]",
  balloons: "sm:max-w-2xl",
}

function GuessAnswer({ guess }: { guess: TasteGuess }) {
  const [answer, setAnswer] = useState<boolean | null>(null)
  const [busy, setBusy] = useState(false)
  const tap = async (thatsMe: boolean) => {
    setBusy(true)
    try {
      await answerGuess(guess, thatsMe)
      setAnswer(thatsMe)
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Could not save that.")
    } finally {
      setBusy(false)
    }
  }
  return (
    <span role="group" aria-label="Is that you" className="mt-2 flex flex-wrap items-center gap-2">
      <Button type="button" size="sm" variant={answer === true ? "default" : "outline"} aria-pressed={answer === true} disabled={busy} onClick={() => void tap(true)}>
        That&apos;s me
      </Button>
      <Button type="button" size="sm" variant={answer === false ? "default" : "outline"} aria-pressed={answer === false} disabled={busy} onClick={() => void tap(false)}>
        Not really
      </Button>
      {answer !== null && (
        <span role="status" className="text-muted-foreground text-xs">
          {answer ? "Noted. I will lean on it." : "Noted. I will lean the other way."}
        </span>
      )}
    </span>
  )
}

function Reflection({ result, step, onAgain, onClose }: { result: TastePlayResult; step?: WarmUpStep; onAgain: () => void; onClose: () => void }) {
  const heading = useRef<HTMLHeadingElement>(null)

  useEffect(() => {
    heading.current?.focus({ preventScroll: true })
  }, [])

  return (
    <div className="grid gap-4 transition-opacity spring-effects-default starting:opacity-0">
      <div className="flex items-center gap-2">
        <Eye className="text-muted-foreground size-5" aria-hidden />
        <h3 ref={heading} tabIndex={-1} data-focus-contained className="text-base font-medium">
          What I noticed
        </h3>
      </div>
      <ul className="grid gap-2">
        {result.noticed.map((line, i) => {
          const guess = result.guesses.find((g) => g.text === line)
          return (
            <li
              key={line}
              className="bg-muted/35 rounded-lg border p-3 text-sm text-pretty transition-opacity spring-effects-default starting:opacity-0 [transition-delay:var(--stagger)] motion-reduce:[transition-delay:0s]"
              style={{ "--stagger": `calc(var(--motion-effects-fast-duration) * ${Math.min(i, 3) * 0.4})` } as CSSProperties}
            >
              {line}
              {guess && <GuessAnswer guess={guess} />}
            </li>
          )
        })}
      </ul>
      {result.stats.length > 0 && (
        <dl className="text-muted-foreground grid gap-1 text-xs">
          {result.stats.map((s) => (
            <div key={s.label} className="flex justify-between gap-4">
              <dt>{s.label}</dt>
              <dd className="text-foreground tabular-nums">{s.value}</dd>
            </div>
          ))}
        </dl>
      )}
      <div className="flex flex-wrap justify-end gap-2">
        <Button type="button" variant="ghost" onClick={onAgain}>
          Play again
        </Button>
        {step?.next ? (
          <Button type="button" onClick={step.onNext}>
            Next: {step.next.title}
          </Button>
        ) : (
          <Button type="button" onClick={onClose}>
            Done
          </Button>
        )}
      </div>
    </div>
  )
}

function Session({ game, step, inline = false, onClose }: { game: TasteGame; step?: WarmUpStep; inline?: boolean; onClose: () => void }) {
  const [round, setRound] = useState(0)
  const [saving, setSaving] = useState(false)
  const [failed, setFailed] = useState<Record<string, string | string[]> | null>(null)
  const [result, setResult] = useState<TastePlayResult | null>(null)
  const header = useRef<HTMLDivElement>(null)
  const later = step !== undefined && step.at > 0

  useEffect(() => {
    if (later) header.current?.focus({ preventScroll: true })
  }, [later])

  const send = async (form: Record<string, string | string[]>) => {
    setSaving(true)
    setFailed(null)
    try {
      setResult(await playWarmUp(game.id, form))
    } catch {
      setFailed(form)
    } finally {
      setSaving(false)
    }
  }

  const rounds = (a: RoundsAnswer) => void send({ pick: a.picks, sample: a.sample })
  const picked = (ids: string[]) => void send({ pick: [`${game.rounds[0]?.id ?? "values"}:${ids.join(",")}`] })
  const balloons = (a: BalloonsAnswer) => void send({ pump: a.pumps.map(String), popped: a.popped.map((p) => (p ? "1" : "0")) })

  const heading = (
    <>
      {step && (
        <p role="status" className={inline ? "sr-only" : "text-muted-foreground text-sm tabular-nums"}>
          Warm-up {step.at + 1} of {step.of}
        </p>
      )}
      {inline ? <h2 className="text-2xl leading-tight font-semibold short:text-xl">{game.title}</h2> : <DialogTitle>{game.title}</DialogTitle>}
      {!result && !failed && <p className="text-muted-foreground text-sm text-pretty">{game.blurb}</p>}
    </>
  )

  return (
    <>
      {inline ? (
        <div ref={header} tabIndex={-1} data-focus-contained className="grid gap-1.5">
          {heading}
        </div>
      ) : (
        <DialogHeader ref={header} tabIndex={-1} data-focus-contained>
          {heading}
        </DialogHeader>
      )}
      {saving ? (
        <p className="text-muted-foreground flex items-center gap-2 py-8 text-sm" role="status">
          <Spinner aria-hidden /> Reading your answers
        </p>
      ) : failed ? (
        <div role="alert" className="grid gap-3 py-4">
          <p className="text-sm text-pretty">Couldn&apos;t save your answers. Check your connection and try again.</p>
          <div className="flex gap-2">
            <Button type="button" onClick={() => void send(failed)}>
              Try again
            </Button>
            <Button
              type="button"
              variant="ghost"
              onClick={() => {
                setFailed(null)
                setRound((r) => r + 1)
              }}
            >
              Start over
            </Button>
          </div>
        </div>
      ) : result ? (
        <Reflection
          result={result}
          step={step}
          onClose={onClose}
          onAgain={() => {
            setResult(null)
            setRound((r) => r + 1)
          }}
        />
      ) : game.kind === "balloons" ? (
        <BalloonsGame key={round} onDone={balloons} />
      ) : game.kind === "pick" ? (
        <PickGame key={round} game={game} onDone={picked} />
      ) : game.kind === "scenario" ? (
        <ScenarioGame key={round} game={game} onDone={rounds} />
      ) : (
        <RoundsGame key={round} game={game} onDone={rounds} />
      )}
    </>
  )
}

export function WarmUpDialog({ game, step, onClose }: { game: TasteGame; step?: WarmUpStep; onClose: () => void }) {
  const width = widths[game.kind]
  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogPopup className={width} containerClassName={`${width} gap-4 pb-6 sm:max-h-[90dvh] sm:overflow-y-auto`}>
        <Session key={game.id} game={game} step={step} onClose={onClose} />
      </DialogPopup>
    </Dialog>
  )
}

export function WarmUpInline({ game, step, onClose }: { game: TasteGame; step?: WarmUpStep; onClose: () => void }) {
  return (
    <div data-fit className="@container grid gap-4">
      <Session key={game.id} game={game} step={step} inline onClose={onClose} />
    </div>
  )
}
