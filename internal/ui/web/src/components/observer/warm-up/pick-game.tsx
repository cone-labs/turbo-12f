import {
  CalendarCheck,
  Compass,
  Handshake,
  Heart,
  Lightning,
  ListNumbers,
  Megaphone,
  Scales,
  ShieldCheck,
  Sparkle,
  Wrench,
  Eraser,
  type Icon,
} from "@phosphor-icons/react"
import { useState } from "react"

import type { TasteGame } from "@/api/types"
import { Button } from "@/components/cone-labs/button"
import { cn } from "@/lib/utils"

const icons: Record<string, Icon> = {
  speed: Lightning,
  quality: Scales,
  safety: ShieldCheck,
  delight: Sparkle,
  learning: Compass,
  simplicity: Eraser,
  control: Wrench,
  proof: ListNumbers,
  craft: Heart,
  people: Handshake,
  order: CalendarCheck,
  candour: Megaphone,
}

/** Pick a few of many cards. What a person protects first says more than what they rank in a list. */
export function PickGame({ game, onDone }: { game: TasteGame; onDone: (picks: string[]) => void }) {
  const round = game.rounds[0]
  const want = game.pick ?? 3
  const [chosen, setChosen] = useState<string[]>([])
  if (!round) return null
  // A tap always does something: with the picks full, a new card replaces the oldest.
  const toggle = (id: string) => setChosen((c) => (c.includes(id) ? c.filter((x) => x !== id) : c.length < want ? [...c, id] : [...c.slice(1), id]))
  return (
    <div className="grid gap-4">
      <div className="flex items-center justify-between gap-2">
        <p className="text-base font-medium">{round.prompt}</p>
        <span className="text-muted-foreground text-sm tabular-nums" role="status" aria-label="Picked so far">
          {chosen.length} / {want}
        </span>
      </div>
      <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
        {round.options.map((o) => {
          const on = chosen.includes(o.id)
          const Glyph = icons[o.id] ?? Sparkle
          return (
            <button
              key={o.id}
              type="button"
              aria-pressed={on}
              onClick={() => toggle(o.id)}
              className={cn(
                "focus-visible:ring-ring/50 grid min-h-24 content-start gap-1 rounded-xl border p-3 text-start outline-none focus-visible:ring-[3px]",
                "transition-colors spring-effects-fast",
                on ? "border-primary bg-primary/10" : "bg-card hover:bg-accent",
              )}
            >
              <Glyph aria-hidden weight={on ? "fill" : "regular"} className={cn("size-5 transition-transform spring-spatial-fast motion-reduce:scale-100", on ? "text-primary scale-110" : "text-muted-foreground")} />
              <span className="text-sm font-medium">{o.title}</span>
              <span className="text-muted-foreground text-xs text-pretty">{o.hint}</span>
            </button>
          )
        })}
      </div>
      <div className="flex items-center justify-end gap-3">
        {chosen.length !== want && (
          <p id="pick-hint" className="text-muted-foreground text-sm">
            Pick {want === 3 ? "three" : want} to finish
          </p>
        )}
        <Button type="button" disabled={chosen.length !== want} aria-describedby={chosen.length !== want ? "pick-hint" : undefined} onClick={() => onDone(chosen)}>
          Done
        </Button>
      </div>
    </div>
  )
}
