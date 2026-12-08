import { CaretRight, Eye } from "@phosphor-icons/react"
import { useState } from "react"

import { setSelf } from "@/api/observer"
import type { ObserverTaste, TasteTrait } from "@/api/types"
import { Button } from "@/components/cone-labs/button"
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/cone-labs/collapsible"
import { toast } from "@/components/cone-labs/sonner"
import { EvidenceHeat } from "@/components/observer/evidence-heat"
import { TraitRadar } from "@/components/observer/trait-radar"
import { Tile } from "@/components/ui-kit"
import { cn } from "@/lib/utils"

const sources: Record<TasteTrait["why"][number]["source"], string> = {
  habit: "From what you do",
  game: "From a warm-up",
  verdict: "From a decision you judged",
  guess: "From a guess you answered",
  self: "From you",
}

function Pips({ confidence }: { confidence: number }) {
  const on = confidence >= 0.7 ? 3 : confidence >= 0.4 ? 2 : confidence > 0 ? 1 : 0
  return (
    <span aria-hidden className="inline-flex gap-0.5">
      {[0, 1, 2].map((i) => (
        <span key={i} className={cn("size-1.5 rounded-full", i < on ? "bg-primary" : "bg-border")} />
      ))}
    </span>
  )
}

function TraitRow({ trait }: { trait: TasteTrait }) {
  const [open, setOpen] = useState(false)
  const [busy, setBusy] = useState(false)
  const tell = async (is: "low" | "high" | "middle") => {
    setBusy(true)
    try {
      await setSelf(trait.id, is)
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Could not save that.")
    } finally {
      setBusy(false)
    }
  }
  const known = trait.signals > 0
  return (
    <li className="py-3 first:pt-0 last:pb-0">
      <Collapsible open={open} onOpenChange={setOpen}>
        <CollapsibleTrigger className="grid w-full gap-2 rounded text-start outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50">
          <span className="flex items-center justify-between gap-2 text-sm">
            <span className="flex items-center gap-1.5 font-medium">
              <CaretRight className={cn("text-muted-foreground size-3 transition-transform spring-spatial-fast", open && "rotate-90")} aria-hidden />
              {trait.label}
            </span>
            <span className="text-muted-foreground inline-flex items-center gap-2 text-xs">
              {known ? (trait.lean === "middle" ? "In between" : trait.lean === "low" ? trait.low : trait.high) : "Not known yet"}
              <Pips confidence={trait.confidence} />
            </span>
          </span>
        </CollapsibleTrigger>
        <CollapsibleContent>
          <div className="bg-muted/35 mt-2 grid gap-3 rounded-lg border p-3 text-xs">
            {trait.sentence && <p className="text-sm text-pretty">{trait.sentence}</p>}
            {trait.why.length > 0 ? (
              <ul className="grid gap-1">
                {trait.why.map((w) => (
                  <li key={`${w.source}-${w.note}`} className="flex flex-wrap justify-between gap-x-3 text-pretty">
                    <span>{w.note}</span>
                    <span className="text-muted-foreground">{sources[w.source]}</span>
                  </li>
                ))}
              </ul>
            ) : (
              <p className="text-muted-foreground">Nothing yet. A warm-up will tell it.</p>
            )}
            <div className="flex flex-wrap items-center gap-2">
              <span className="text-muted-foreground">I am more</span>
              <Button type="button" size="sm" variant={trait.said === "low" ? "default" : "outline"} aria-pressed={trait.said === "low"} disabled={busy} onClick={() => void tell("low")}>
                {trait.low}
              </Button>
              <Button type="button" size="sm" variant={trait.said === "high" ? "default" : "outline"} aria-pressed={trait.said === "high"} disabled={busy} onClick={() => void tell("high")}>
                {trait.high}
              </Button>
              <Button type="button" size="sm" variant={trait.said === "middle" ? "default" : "outline"} aria-pressed={trait.said === "middle"} disabled={busy} onClick={() => void tell("middle")}>
                In between
              </Button>
            </div>
          </div>
        </CollapsibleContent>
      </Collapsible>
    </li>
  )
}

/** The Observer's read of you in plain sentences, with the evidence under each trait and a way to correct it. */
export function Portrait({ taste }: { taste: ObserverTaste }) {
  const none = taste.portrait.length === 0
  return (
    <Tile id="observer-portrait" title="How the Observer reads you" icon={<Eye className="size-4" aria-hidden />} meta={taste.known > 0 ? `${Math.round(taste.known * 100)}% known` : undefined}>
      {none ? (
        <p className="text-muted-foreground text-sm text-pretty">It does not know you yet. Play a warm-up, or just keep working: it learns from what you answer, allow and write.</p>
      ) : (
        <ul className="grid gap-1.5 text-sm">
          {taste.portrait.map((line) => (
            <li key={line} className="text-pretty">
              {line}
            </li>
          ))}
        </ul>
      )}
      {!none && (
        <div className="grid items-start gap-6 border-t pt-4 @5xl/main:grid-cols-2">
          <div className="hidden @xl/main:block">
            <TraitRadar traits={taste.traits} />
          </div>
          <EvidenceHeat traits={taste.traits} />
        </div>
      )}
      <ul className="grid divide-y border-t pt-3 @3xl/main:grid-cols-2 @3xl/main:gap-x-8 [&>li:first-child]:pt-0">
        {taste.traits.map((t) => (
          <TraitRow key={t.id} trait={t} />
        ))}
      </ul>
    </Tile>
  )
}
