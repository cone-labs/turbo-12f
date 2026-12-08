import { Balloon, ChatCircleDots, Heart, Layout, Rocket, type Icon } from "@phosphor-icons/react"
import { useState } from "react"

import type { ObserverTaste, TasteGame } from "@/api/types"
import { Badge } from "@/components/cone-labs/badge"
import { Button } from "@/components/cone-labs/button"
import { WarmUpDialog } from "@/components/observer/warm-up/warm-up-dialog"
import { Tile } from "@/components/ui-kit"
import { formatAgoAt } from "@/lib/format"

const icons: Record<string, Icon> = { duel: Layout, scenario: Rocket, balloons: Balloon, voice: ChatCircleDots, pick: Heart }

/** The games that teach the Observer how you decide. Each takes about half a minute and ends with what it noticed. */
export function WarmUps({ taste }: { taste: ObserverTaste }) {
  const [playing, setPlaying] = useState<TasteGame | null>(null)
  return (
    <Tile id="observer-warm-ups" title="Warm-ups">
      <ul className="grid gap-4 @3xl/main:grid-cols-2 @3xl/main:gap-x-8">
        {taste.games.map((g) => {
          const Glyph = icons[g.kind] ?? Layout
          const played = taste.plays[g.id]
          return (
            <li key={g.id} className="flex items-center gap-3">
              <span className="bg-muted text-muted-foreground grid size-9 shrink-0 place-items-center rounded-lg">
                <Glyph className="size-5" aria-hidden />
              </span>
              <div className="min-w-0 flex-1">
                <p className="flex flex-wrap items-center gap-2 text-sm font-medium">
                  {g.title}
                  <Badge variant="outline" className="px-2 py-0 text-xs font-normal">
                    {g.seconds >= 45 ? "About a minute" : "Half a minute"}
                  </Badge>
                </p>
                <p className="text-muted-foreground text-xs text-pretty">{played ? `Played ${formatAgoAt(played)}` : g.blurb}</p>
              </div>
              <Button type="button" size="sm" variant={played ? "outline" : "default"} onClick={() => setPlaying(g)}>
                {played ? "Play again" : "Play"}
              </Button>
            </li>
          )
        })}
      </ul>
      {playing && <WarmUpDialog game={playing} onClose={() => setPlaying(null)} />}
    </Tile>
  )
}
