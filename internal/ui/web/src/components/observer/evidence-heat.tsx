import type { TasteSource, TasteTrait } from "@/api/types"

// Readings are averages of picks worth less than one; a bar is full at this much.
const FULL = 0.8

const columns: { source: TasteSource; label: string }[] = [
  { source: "game", label: "Warm-ups" },
  { source: "habit", label: "What you do" },
  { source: "verdict", label: "Your taps" },
  { source: "guess", label: "Your answers" },
  { source: "self", label: "You said" },
]

/**
 * Where each reading comes from, and where the sources disagree: one cell per trait and kind of evidence. A cell is a
 * bar from the middle, to the left for the first word of the pair and to the right for the second, so direction is
 * position and never colour alone.
 */
export function EvidenceHeat({ traits }: { traits: TasteTrait[] }) {
  return (
    <div className="min-w-0 overflow-x-auto">
      <table className="w-full border-separate border-spacing-x-1 border-spacing-y-1 text-xs">
        <caption className="sr-only">Evidence for each trait, by where it came from. A bar to the left leans to the first word, to the right to the second.</caption>
        <thead>
          <tr>
            <th scope="col" className="sr-only">
              Trait
            </th>
            {columns.map((c) => (
              <th key={c.source} scope="col" className="text-muted-foreground px-1 pb-1 text-start font-normal">
                {c.label}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {traits.map((t) => (
            <tr key={t.id}>
              <th scope="row" className="py-0.5 pe-2 text-start font-normal">
                <span className="block">{t.label}</span>
                <span className="text-muted-foreground block whitespace-nowrap">
                  {t.low} – {t.high}
                </span>
              </th>
              {columns.map((c) => {
                const s = t.sources.find((x) => x.source === c.source)
                if (!s) return <td key={c.source} className="bg-muted/35 h-6 min-w-12 rounded-sm" />
                const strength = Math.min(1, Math.abs(s.value) / FULL)
                const end = s.value === 0 ? "In between" : s.value < 0 ? t.low : t.high
                return (
                  <td key={c.source} className="bg-muted/35 relative h-6 min-w-12 rounded-sm">
                    <span aria-hidden className="bg-chart-1 absolute inset-y-1 rounded-sm" style={{ width: `${strength * 50}%`, insetInlineStart: s.value < 0 ? `${50 - strength * 50}%` : "50%" }} />
                    <span aria-hidden className="bg-foreground/40 absolute inset-y-0 start-1/2 w-px" />
                    <span className="sr-only">{`${end}, ${strength >= 0.5 ? "strongly" : "slightly"}`}</span>
                  </td>
                )
              })}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
