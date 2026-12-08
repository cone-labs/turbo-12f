import { Balloon, Coin, Coins, SpeakerHigh, SpeakerSlash } from "@phosphor-icons/react"
import { motion, useAnimate, useReducedMotion } from "motion/react"
import type { Transition } from "motion/react"
import { useEffect, useRef, useState } from "react"

import { Button } from "@/components/cone-labs/button"
import { Tip } from "@/components/cone-labs/tooltip"
import { spring, springCss, springs } from "@/lib/motion"
import { play, setMuted, useMuted } from "@/lib/sfx"
import { cn } from "@/lib/utils"

export type BalloonsAnswer = { pumps: number[]; popped: boolean[] }

const BALLOONS = 5
const MOST_PUMPS = 16
const SHARD_COLOURS = ["bg-primary", "bg-warning", "bg-info", "bg-success"]
const SHARDS = Array.from({ length: 14 }, (_, i) => {
  const angle = (i / 14) * Math.PI * 2
  const reach = 64 + (i % 3) * 22
  return { x: Math.cos(angle) * reach, y: Math.sin(angle) * reach, turn: (i % 2 ? 1 : -1) * (90 + i * 20), colour: SHARD_COLOURS[i % SHARD_COLOURS.length] }
})
const PUFFS = [20, 55, 125, 160].map((degrees) => {
  const angle = (degrees * Math.PI) / 180
  return { x: Math.cos(angle) * 30, y: Math.sin(angle) * 30, turn: degrees }
})

function pumpLimit(): number {
  const buf = new Uint32Array(1)
  crypto.getRandomValues(buf)
  return 1 + (buf[0] ?? 0) % MOST_PUMPS
}

function motionPaused(): boolean {
  return document.documentElement.dataset.motion === "paused"
}

function tense(tension: number): Transition {
  const stiffness = springs["spatial-fast"].stiffness * (1 + tension)
  return { type: "spring", stiffness, damping: 2 * Math.sqrt(stiffness) * (springs["spatial-fast"].dampingRatio - 0.25 * tension), mass: 1 }
}

type FlyingCoin = { id: number; x0: number; y0: number; x1: number; y1: number; delay: number }

export function BalloonsGame({ onDone }: { onDone: (answer: BalloonsAnswer) => void }) {
  const [index, setIndex] = useState(0)
  const [pumps, setPumps] = useState(0)
  const [popped, setPopped] = useState(false)
  const [banked, setBanked] = useState(0)
  const [shown, setShown] = useState(0)
  const [coins, setCoins] = useState<FlyingCoin[]>([])
  const [final, setFinal] = useState<BalloonsAnswer | null>(null)
  const [pumpsSoFar, setPumpsSoFar] = useState<number[]>([])
  const [poppedSoFar, setPoppedSoFar] = useState<boolean[]>([])
  const limit = useRef(pumpLimit())
  const pumpButton = useRef<HTMLButtonElement>(null)
  const root = useRef<HTMLDivElement>(null)
  const balloon = useRef<HTMLDivElement>(null)
  const counter = useRef<HTMLSpanElement>(null)
  const coinId = useRef(0)
  const latestDone = useRef(onDone)
  const [stage, animateIn] = useAnimate<HTMLDivElement>()
  const reduce = useReducedMotion() ?? false
  const muted = useMuted()
  const quiet = () => reduce || motionPaused()
  const calm = quiet()

  useEffect(() => {
    latestDone.current = onDone
  })

  useEffect(() => {
    if (!popped) pumpButton.current?.focus()
  }, [index, popped])

  useEffect(() => {
    if (!final) return
    const t = window.setTimeout(() => latestDone.current(final), springCss("spatial-slow").duration)
    return () => window.clearTimeout(t)
  }, [final])

  const next = (finalPumps: number, didPop: boolean) => {
    const allPumps = [...pumpsSoFar, finalPumps]
    const allPopped = [...poppedSoFar, didPop]
    if (index + 1 === BALLOONS) {
      const answer = { pumps: allPumps, popped: allPopped }
      if (quiet()) {
        onDone(answer)
        return
      }
      play("done")
      setFinal(answer)
      return
    }
    play("next")
    setPumpsSoFar(allPumps)
    setPoppedSoFar(allPopped)
    setIndex(index + 1)
    setPumps(0)
    setPopped(false)
    limit.current = pumpLimit()
  }

  const wobble = (tension: number) => {
    if (quiet() || !stage.current) return
    const squash = 0.14 + 0.1 * tension
    void animateIn("[data-squash]", { scaleX: [1 + squash, 1], scaleY: [1 - squash, 1] }, tense(tension))
  }

  const shake = () => {
    if (quiet() || !stage.current) return
    void animateIn(stage.current, { x: [10, 0], y: [-5, 0] }, spring("spatial-fast"))
  }

  const pump = () => {
    const n = pumps + 1
    setPumps(n)
    if (n >= limit.current) {
      setPopped(true)
      play("pop")
      shake()
      return
    }
    play("pump", n)
    wobble(n / MOST_PUMPS)
  }

  const flyCoins = (count: number) => {
    const frame = root.current?.getBoundingClientRect()
    const from = balloon.current?.getBoundingClientRect()
    const to = counter.current?.getBoundingClientRect()
    if (!frame || !from || !to) {
      setShown((s) => s + count)
      return
    }
    const x0 = from.left + from.width / 2 - frame.left
    const y0 = from.top + from.height / 2 - frame.top
    const x1 = to.left + to.width / 2 - frame.left
    const y1 = to.top + to.height / 2 - frame.top
    const flying = Array.from({ length: count }, (_, i) => ({ id: coinId.current++, x0, y0, x1, y1, delay: i * 0.04 }))
    setCoins((c) => [...c, ...flying])
  }

  const landed = (id: number) => {
    setShown((s) => s + 1)
    setCoins((c) => c.filter((coin) => coin.id !== id))
  }

  const collect = () => {
    play("collect")
    setBanked((b) => b + pumps)
    if (quiet()) setShown((s) => s + pumps)
    else flyCoins(pumps)
    next(pumps, false)
  }

  const tension = Math.min(pumps / MOST_PUMPS, 1)
  const warn = Math.round(tension * 100)
  const scale = 0.5 + pumps * 0.05
  const label = muted ? "Unmute sounds" : "Mute sounds"
  const poppedCount = final?.popped.filter(Boolean).length ?? 0

  return (
    <div ref={root} className="relative grid gap-4">
      <div className="text-muted-foreground flex items-center justify-between text-sm">
        <span>
          Balloon <span className="text-foreground tabular-nums">{index + 1} / {BALLOONS}</span>
        </span>
        <span className="inline-flex items-center gap-2">
          <Coins className="size-4" aria-hidden />
          Banked
          <span ref={counter} key={shown} className={cn("text-foreground inline-block tabular-nums", shown > 0 && "coin-bump")}>
            {shown}
          </span>
          <Tip label={label}>
            <Button
              type="button"
              variant="ghost"
              size="icon"
              aria-label={label}
              aria-pressed={muted}
              onClick={() => {
                setMuted(!muted)
                if (muted) play("collect")
              }}
            >
              {muted ? <SpeakerSlash aria-hidden /> : <SpeakerHigh aria-hidden />}
            </Button>
          </Tip>
        </span>
      </div>
      <div ref={stage} className="bg-muted/35 relative grid h-56 place-items-center overflow-hidden rounded-xl border">
        <motion.div
          key={index}
          ref={balloon}
          className="origin-bottom"
          initial={calm ? false : { y: 72, opacity: 0, scale: 0.5 }}
          animate={popped ? { y: 0, opacity: 0, scale: 1.35 } : { y: 0, opacity: 1, scale }}
          transition={{ default: spring(popped ? "spatial-fast" : "spatial-default", calm), opacity: spring("effects-default", calm) }}
        >
          <div data-squash className="origin-bottom">
            <Balloon
              weight="fill"
              aria-hidden
              className="size-28 transition-colors spring-effects-default"
              style={{ color: `color-mix(in oklab, var(--primary) ${100 - warn}%, var(--warning) ${warn}%)` }}
            />
          </div>
        </motion.div>
        {!calm && !popped && pumps > 0 && (
          <div key={pumps} aria-hidden className="pointer-events-none absolute bottom-14 grid size-0 place-items-center">
            {PUFFS.map((p) => (
              <motion.span
                key={p.turn}
                className="bg-muted-foreground col-start-1 row-start-1 h-0.5 w-4 rounded-full"
                initial={{ x: 0, y: 0, opacity: 0.9, rotate: p.turn }}
                animate={{ x: p.x, y: p.y, opacity: 0 }}
                transition={{ default: spring("spatial-default"), opacity: spring("effects-slow") }}
              />
            ))}
          </div>
        )}
        {!calm && popped && (
          <div key={`pop-${index}`} aria-hidden className="pointer-events-none absolute grid size-0 place-items-center">
            <motion.span
              className="border-warning col-start-1 row-start-1 size-16 rounded-full border-2"
              initial={{ scale: 0.3, opacity: 0.9 }}
              animate={{ scale: 2.4, opacity: 0 }}
              transition={{ default: spring("spatial-slow"), opacity: spring("effects-slow") }}
            />
            {SHARDS.map((s, i) => (
              <motion.span
                key={i}
                className={cn("col-start-1 row-start-1 size-2 rounded-sm", s.colour)}
                initial={{ x: 0, y: 0, scale: 1, rotate: 0, opacity: 1 }}
                animate={{ x: s.x, y: s.y, scale: 0.4, rotate: s.turn, opacity: 0 }}
                transition={{ default: spring("spatial-slow"), opacity: spring("effects-slow") }}
              />
            ))}
            <motion.span
              className="text-warning col-start-1 row-start-1 text-3xl font-semibold tracking-wide"
              initial={{ scale: 0.4, opacity: 0 }}
              animate={{ scale: [0.4, 1.25, 1.4], opacity: [0, 1, 0] }}
              transition={{ duration: springCss("spatial-default").duration / 1000, times: [0, 0.25, 1] }}
            >
              POP
            </motion.span>
          </div>
        )}
        {!final && (
          <p role="status" className="text-muted-foreground absolute inset-x-0 bottom-3 text-center text-sm">
            {popped ? "Popped" : pumps === 0 ? "Pump to start" : ""}
          </p>
        )}
        {final && (
          <motion.div
            role="status"
            className="bg-card/90 absolute inset-0 grid place-content-center gap-1 text-center"
            initial={{ opacity: 0, scale: 0.92 }}
            animate={{ opacity: 1, scale: 1 }}
            transition={{ default: spring("spatial-default", calm), opacity: spring("effects-default") }}
          >
            <span className="text-lg font-medium">All five done</span>
            <span className="text-muted-foreground inline-flex items-center justify-center gap-2 text-sm tabular-nums">
              <Coins className="size-4" aria-hidden />
              {banked} banked, {poppedCount} of {BALLOONS} popped
            </span>
          </motion.div>
        )}
      </div>
      {!final && (
        <div className="flex items-center justify-between gap-2">
          <span className="text-muted-foreground inline-flex items-center gap-2 text-sm">
            <Coins className="size-4" aria-hidden />
            This balloon
            <span className={cn("tabular-nums", popped ? "line-through" : "text-foreground")}>{pumps}</span>
          </span>
          {popped ? (
            <Button type="button" autoFocus onClick={() => next(pumps, true)}>
              Next balloon
            </Button>
          ) : (
            <div className="flex gap-2">
              <Button type="button" variant="outline" disabled={pumps === 0} onClick={collect}>
                Collect
              </Button>
              <Button ref={pumpButton} type="button" onClick={pump}>
                Pump
              </Button>
            </div>
          )}
        </div>
      )}
      <div dir="ltr" aria-hidden className="pointer-events-none absolute inset-0">
        {coins.map((c) => (
          <motion.span
            key={c.id}
            className="text-warning absolute start-0 top-0 grid size-0 place-items-center"
            initial={{ x: c.x0, y: c.y0, scale: 0.6, opacity: 1 }}
            animate={{ x: c.x1, y: c.y1, scale: 1, opacity: 1 }}
            transition={{ delay: c.delay, x: spring("spatial-slow"), y: spring("spatial-default"), scale: spring("spatial-default") }}
            onAnimationComplete={() => landed(c.id)}
          >
            <Coin weight="fill" className="size-5 shrink-0" />
          </motion.span>
        ))}
      </div>
    </div>
  )
}
