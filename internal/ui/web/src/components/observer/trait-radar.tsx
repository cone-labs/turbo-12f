import type { TasteTrait } from "@/api/types"
import { cn } from "@/lib/utils"

const W = 460
const H = 360
const CX = W / 2
const CY = H / 2
const R = 112
const LABEL = R + 14
// Readings are pulled towards the middle, so a lean of this much already fills a spoke.
const FULL = 0.6

function pole(t: TasteTrait): string {
  return t.confidence >= 0.25 && t.lean !== "middle" ? (t.lean === "low" ? t.low : t.high) : t.label
}

function at(i: number, n: number, r: number): [number, number] {
  const a = -Math.PI / 2 + (i / n) * Math.PI * 2
  return [CX + Math.cos(a) * r, CY + Math.sin(a) * r]
}

/**
 * Every trait is a spoke; the further out, the stronger the lean (a spoke is full at 0.6), and the label is the end it leans to. A shape
 * says at a glance what stands out about a person, which a column of two-ended bars cannot.
 */
export function TraitRadar({ traits }: { traits: TasteTrait[] }) {
  const n = traits.length
  const points = traits.map((t, i) => at(i, n, R * (t.signals === 0 ? 0 : Math.max(0.05, Math.min(1, Math.abs(t.score) / FULL)))))
  const strongest = [...traits]
    .filter((t) => t.confidence >= 0.25 && t.lean !== "middle")
    .sort((a, b) => Math.abs(b.score) * b.confidence - Math.abs(a.score) * a.confidence)
    .slice(0, 3)
    .map(pole)
  return (
    <svg viewBox={`0 0 ${W} ${H}`} role="img" aria-label={strongest.length ? `What stands out: ${strongest.join(", ")}` : "Nothing stands out yet"} className="h-auto w-full max-w-xl justify-self-center">
      {[1 / 3, 2 / 3, 1].map((k) => (
        <polygon key={k} points={traits.map((_, i) => at(i, n, R * k).join(",")).join(" ")} className="fill-none stroke-border" strokeWidth={1} strokeDasharray={k === 1 / 3 ? "2 3" : undefined} />
      ))}
      {traits.map((_, i) => {
        const [x, y] = at(i, n, R)
        return <line key={i} x1={CX} y1={CY} x2={x} y2={y} className="stroke-border" strokeWidth={1} />
      })}
      <polygon points={points.map((p) => p.join(",")).join(" ")} className="fill-primary/20 stroke-primary" strokeWidth={2} strokeLinejoin="round" />
      {traits.map((t, i) => {
        const [x, y] = points[i] ?? [CX, CY]
        const [lx, ly] = at(i, n, LABEL)
        const cos = Math.cos(-Math.PI / 2 + (i / n) * Math.PI * 2)
        const strong = t.confidence >= 0.25 && t.lean !== "middle"
        return (
          <g key={t.id}>
            {t.signals > 0 && <circle cx={x} cy={y} r={3.5} className="fill-primary" opacity={0.35 + 0.65 * t.confidence} />}
            <text x={lx} y={ly} dy="0.32em" textAnchor={cos > 0.3 ? "start" : cos < -0.3 ? "end" : "middle"} className={cn("fill-current text-xs", strong ? "text-foreground font-medium" : "text-muted-foreground")}>
              {pole(t)}
            </text>
          </g>
        )
      })}
    </svg>
  )
}
