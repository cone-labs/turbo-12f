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

export function PickGame({ game, onDone }: { game: TasteGame; onDone: (picks: string[]) => void }) {
  const round = game.rounds[0]
  const want = game.pick ?? 3
  const [chosen, setChosen] = useState<string[]>([])
  if (!round) return null
  const toggle = (id: string) => setChosen((c) => (c.includes(id) ? c.filter((x) => x !== id) : c.length < want ? [...c, id] : [...c.slice(1), id]))
  return (
    <div className="grid gap-5 fit:gap-3">
      <div className="flex items-center justify-between gap-2">
        <p className="text-xl font-medium">{round.prompt}</p>
        <span className="text-muted-foreground text-base tabular-nums" role="status" aria-label="Picked so far">
          {chosen.length} / {want}
        </span>
      </div>
      <div className="grid grid-cols-2 gap-3 md:grid-cols-3 lg:grid-cols-4">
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
                "focus-visible:ring-ring/50 grid min-h-32 content-start gap-1.5 rounded-2xl border p-4 text-start outline-none focus-visible:ring-[3px] fit:min-h-24 fit:grid-cols-[auto_1fr] fit:items-center fit:gap-x-2 fit:gap-y-1 fit:p-3 short:fit:min-h-20",
                "transition-colors spring-effects-fast",
                on ? "border-primary bg-primary/10" : "bg-card hover:bg-accent",
              )}
            >
              <Glyph aria-hidden weight={on ? "fill" : "regular"} className={cn("size-7 fit:size-6 transition-transform spring-spatial-fast motion-reduce:scale-100", on ? "text-primary scale-110" : "text-muted-foreground")} />
              <span className="text-base font-medium">{o.title}</span>
              <span className="text-muted-foreground text-sm text-pretty fit:col-span-2">{o.hint}</span>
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
