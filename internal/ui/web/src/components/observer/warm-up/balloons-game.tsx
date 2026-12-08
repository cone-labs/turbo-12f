import { Balloon, Coins } from "@phosphor-icons/react"
import { useEffect, useRef, useState } from "react"

import { Button } from "@/components/cone-labs/button"
import { cn } from "@/lib/utils"

export type BalloonsAnswer = { pumps: number[]; popped: boolean[] }

const BALLOONS = 5
// A balloon can take between 1 and this many pumps before it pops, drawn fresh for each one.
const MOST_PUMPS = 16

function pumpLimit(): number {
  const buf = new Uint32Array(1)
  crypto.getRandomValues(buf)
  return 1 + (buf[0] ?? 0) % MOST_PUMPS
}

/**
 * Pump to earn a coin a pump, collect before it pops. How far a person pushes a balloon that might pop is a plain
 * read of how much risk they take on, and the server reads it from the pumps and pops.
 */
export function BalloonsGame({ onDone }: { onDone: (answer: BalloonsAnswer) => void }) {
  const [index, setIndex] = useState(0)
  const [pumps, setPumps] = useState(0)
  const [popped, setPopped] = useState(false)
  const [banked, setBanked] = useState(0)
  const [pumpsSoFar, setPumpsSoFar] = useState<number[]>([])
  const [poppedSoFar, setPoppedSoFar] = useState<boolean[]>([])
  const limit = useRef(pumpLimit())
  const pumpButton = useRef<HTMLButtonElement>(null)

  // Collect disables itself while it has focus: put focus back on Pump for the next balloon.
  useEffect(() => {
    if (!popped) pumpButton.current?.focus()
  }, [index, popped])

  const next = (finalPumps: number, didPop: boolean) => {
    const allPumps = [...pumpsSoFar, finalPumps]
    const allPopped = [...poppedSoFar, didPop]
    if (index + 1 === BALLOONS) {
      onDone({ pumps: allPumps, popped: allPopped })
      return
    }
    setPumpsSoFar(allPumps)
    setPoppedSoFar(allPopped)
    setIndex(index + 1)
    setPumps(0)
    setPopped(false)
    limit.current = pumpLimit()
  }

  const pump = () => {
    const n = pumps + 1
    setPumps(n)
    if (n >= limit.current) setPopped(true)
  }

  const collect = () => {
    setBanked((b) => b + pumps)
    next(pumps, false)
  }

  const scale = 0.5 + pumps * 0.05
  return (
    <div className="grid gap-4">
      <div className="text-muted-foreground flex items-center justify-between text-sm">
        <span>
          Balloon <span className="text-foreground tabular-nums">{index + 1} / {BALLOONS}</span>
        </span>
        <span className="inline-flex items-center gap-2">
          <Coins className="size-4" aria-hidden />
          Banked
          <span key={banked} className={cn("text-foreground inline-block tabular-nums", banked > 0 && "coin-bump")}>
            {banked}
          </span>
        </span>
      </div>
      <div className="bg-muted/35 relative grid h-56 place-items-center overflow-hidden rounded-xl border">
        <Balloon
          weight="fill"
          aria-hidden
          className={cn(
            "text-primary size-28 origin-bottom transition-[transform,scale,opacity] spring-spatial-default",
            popped && "scale-150 opacity-0",
          )}
          style={popped ? undefined : { transform: `scale(${scale})` }}
        />
        <p role="status" className="text-muted-foreground absolute text-sm">
          {popped ? "Popped" : pumps === 0 ? "Pump to start" : ""}
        </p>
      </div>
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
    </div>
  )
}
