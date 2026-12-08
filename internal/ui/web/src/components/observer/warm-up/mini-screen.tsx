import { MagnifyingGlass, Play } from "@phosphor-icons/react"
import type { CSSProperties, ReactNode } from "react"

const FONTS: Record<string, string> = {
  sans: "ui-sans-serif, system-ui, sans-serif",
  serif: "ui-serif, Georgia, serif", // design-check: allow the preview shows a typeface the person may pick, not the product type
  mono: "ui-monospace, SFMono-Regular, Menlo, monospace",
  rounded: "ui-rounded, 'SF Pro Rounded', 'Nunito', system-ui, sans-serif",
}

const SALES = [
  ["Sourdough", "42", "168"],
  ["Rolls", "36", "54"],
  ["Cinnamon bun", "28", "84"],
  ["Rye", "21", "105"],
]
const WEEK = [38, 52, 44, 61, 70, 96, 82]

type Look = { bg: string; ink: string; accent: string; radius: number; dense: boolean }

function Button({ look, children }: { look: Look; children: ReactNode }) {
  return (
    <span className="inline-block px-4 py-1.5 text-sm font-semibold" style={{ background: look.accent, color: look.bg, borderRadius: `${Math.max(2, look.radius / 2)}px` }}>
      {children}
    </span>
  )
}

function Bars({ look }: { look: Look }) {
  return (
    <span aria-hidden className="flex h-24 items-end gap-1.5">
      {WEEK.map((h, i) => (
        <span key={i} className="flex-1" style={{ height: `${h}%`, background: look.accent, borderRadius: `${Math.min(look.radius / 3, 6)}px` }} />
      ))}
    </span>
  )
}

function Lines({ look, n = 3 }: { look: Look; n?: number }) {
  return (
    <span aria-hidden className="grid gap-2">
      {Array.from({ length: n }, (_, i) => (
        <span key={i} className="block h-2.5 rounded-full opacity-15" style={{ background: look.ink, width: `${90 - i * 18}%` }} />
      ))}
    </span>
  )
}

function Body({ look, style }: { look: Look; style: Record<string, string> }) {
  const { layout = "page" } = style
  switch (layout) {
    case "hero": {
      const kind = style.hero
      return (
        <span className="grid gap-3">
          {(kind === "photo" || kind === "video") && (
            <span
              aria-hidden
              className="grid h-24 place-items-center"
              style={{ background: kind === "photo" ? `linear-gradient(135deg, ${look.accent}, ${look.bg})` : look.ink, borderRadius: `${look.radius}px`, color: look.accent }}
            >
              {kind === "video" && <Play weight="fill" className="size-9" />}
            </span>
          )}
          <span className={kind === "words" ? "text-2xl leading-tight font-semibold" : "text-lg font-semibold"}>{style.headline}</span>
          {(kind === "price" || kind === "words") && (
            <span>
              <Button look={look}>{kind === "price" ? "Order" : "See the menu"}</Button>
            </span>
          )}
        </span>
      )
    }
    case "toast":
      return (
        <span className="grid gap-3 border p-5" style={{ borderRadius: `${look.radius}px`, borderColor: `${look.ink}33` }}>
          <span className="text-base leading-snug">{style.body}</span>
          <span>
            <Button look={look}>{style.cta}</Button>
          </span>
        </span>
      )
    case "stats":
      return (
        <span className="grid grid-cols-3 gap-3">
          {[
            ["142", "Loaves"],
            ["38", "Orders"],
            ["\u00A3912", "Sales"],
          ].map(([n, l]) => (
            <span key={l} className="grid gap-1">
              <span className="text-3xl leading-none font-semibold">{n}</span>
              <span className="text-sm opacity-75">{l}</span>
            </span>
          ))}
        </span>
      )
    case "chart":
      return (
        <span className="grid gap-2">
          <span className="text-sm opacity-75">Loaves sold this week</span>
          <Bars look={look} />
        </span>
      )
    case "table":
      return (
        <span className="grid text-sm">
          <span className="grid grid-cols-[1fr_3rem_3.5rem] gap-2 border-b pb-1.5 opacity-75" style={{ borderColor: `${look.ink}33` }}>
            <span>Item</span>
            <span className="text-end">Qty</span>
            <span className="text-end">{"\u00A3"}</span>
          </span>
          {SALES.map(([item, qty, total]) => (
            <span key={item} className="grid grid-cols-[1fr_3rem_3.5rem] gap-2 py-1">
              <span className="truncate">{item}</span>
              <span className="text-end tabular-nums">{qty}</span>
              <span className="text-end tabular-nums">{total}</span>
            </span>
          ))}
        </span>
      )
    case "sentence":
      return <span className="text-xl leading-snug">{style.body}</span>
    case "button":
      return (
        <span className="grid place-items-center py-6">
          <span className="px-6 py-3 text-lg font-semibold" style={{ background: look.accent, color: look.bg, borderRadius: `${look.radius}px` }}>
            {style.cta}
          </span>
        </span>
      )
    case "nav": {
      const tabs = ["Orders", "Menu", "Shop"]
      const nav = style.nav
      if (nav === "side")
        return (
          <span className="grid grid-cols-[6.5rem_1fr] gap-4">
            <span className="grid content-start gap-1.5 text-sm">
              {["Orders", "Menu", "Stock", "Shop"].map((t, i) => (
                <span key={t} className="px-2 py-1" style={i === 0 ? { background: look.accent, color: look.bg, borderRadius: `${look.radius / 2}px` } : { opacity: 0.6 }}>
                  {t}
                </span>
              ))}
            </span>
            <Lines look={look} n={4} />
          </span>
        )
      if (nav === "bottom")
        return (
          <span className="grid gap-4">
            <Lines look={look} n={2} />
            <span className="flex justify-around border-t pt-3 text-sm" style={{ borderColor: `${look.ink}33` }}>
              {tabs.map((t, i) => (
                <span key={t} style={{ color: i === 0 ? look.accent : undefined, opacity: i === 0 ? 1 : 0.6 }}>
                  {t}
                </span>
              ))}
            </span>
          </span>
        )
      if (nav === "search")
        return (
          <span className="grid gap-3">
            <span className="flex items-center gap-2 border px-3 py-2 text-sm" style={{ borderRadius: `${look.radius}px`, borderColor: look.accent }}>
              <MagnifyingGlass aria-hidden className="size-5 shrink-0" /> Go to orders, menu, anything
            </span>
            <Lines look={look} n={3} />
          </span>
        )
      return (
        <span className="grid gap-4">
          <span className="flex gap-4 border-b text-sm" style={{ borderColor: `${look.ink}33` }}>
            {tabs.map((t, i) => (
              <span key={t} className="pb-1.5" style={i === 0 ? { borderBottom: `2px solid ${look.accent}` } : { opacity: 0.6 }}>
                {t}
              </span>
            ))}
          </span>
          <Lines look={look} n={3} />
        </span>
      )
    }
    case "loading": {
      const kind = style.loading
      if (kind === "bar")
        return (
          <span className="grid gap-3 py-3">
            <span className="text-sm opacity-75">Loading orders</span>
            <span className="h-2.5 overflow-hidden rounded-full" style={{ background: `${look.ink}22` }}>
              <span className="feel-sweep block h-full w-3/5 rounded-full" style={{ background: look.accent }} />
            </span>
          </span>
        )
      if (kind === "skeleton")
        return (
          <span aria-hidden className="grid gap-3">
            <span className="feel-pulse block h-6 w-1/2 rounded" style={{ background: `${look.ink}1f` }} />
            <span className="feel-pulse block h-12 rounded" style={{ background: `${look.ink}14` }} />
            <span className="feel-pulse block h-12 rounded" style={{ background: `${look.ink}14` }} />
          </span>
        )
      if (kind === "playful")
        return (
          <span className="grid justify-items-center gap-3 py-3 text-sm">
            <span aria-hidden className="flex items-end gap-2">
              {[16, 24, 18].map((s, i) => (
                <span key={i} className="feel-hop block rounded-full" style={{ width: s, height: s, background: look.accent, animationDelay: `calc(var(--motion-spatial-default-duration) * ${i * 0.15})` }} />
              ))}
            </span>
            Proving the dough
          </span>
        )
      return (
        <span className="grid gap-2 text-sm">
          <span className="text-lg font-semibold">Orders</span>
          {SALES.slice(0, 3).map(([item]) => (
            <span key={item}>{item}</span>
          ))}
        </span>
      )
    }
    default:
      return (
        <span className="grid gap-2">
          <span className={style.big ? "text-5xl leading-none font-semibold tracking-tight" : "text-2xl leading-tight font-semibold"}>{style.headline}</span>
          <span className="text-base opacity-80">{style.body}</span>
          <span className="flex items-center gap-3">
            <Button look={look}>{style.cta}</Button>
            {style.tag && (
              <span className="px-2 text-sm font-semibold" style={{ border: `1px solid ${look.accent}`, color: look.accent, borderRadius: `${look.radius}px` }}>
                {style.tag}
              </span>
            )}
          </span>
        </span>
      )
  }
}

export function MiniScreen({ style }: { style: Record<string, string> }) {
  const look: Look = { bg: style.bg ?? "var(--card)", ink: style.ink ?? "var(--foreground)", accent: style.accent ?? "var(--foreground)", radius: Number(style.radius ?? "8"), dense: style.density === "dense" }
  const box: CSSProperties = { background: look.bg, color: look.ink, borderRadius: `${look.radius}px`, fontFamily: FONTS[style.font ?? "sans"] ?? FONTS.sans }
  return (
    <span aria-hidden className={look.dense ? "grid min-h-44 w-full content-center gap-3 overflow-hidden border p-5 fit:min-h-28 fit:p-4 fit:@5xl:min-h-44 short:fit:min-h-24" : "grid min-h-44 w-full content-center gap-4 overflow-hidden border p-6 fit:min-h-28 fit:gap-3 fit:p-4 fit:@5xl:min-h-44 short:fit:min-h-24"} style={box}>
      <Body look={look} style={style} />
    </span>
  )
}

export function ChatPreview({ incoming, text }: { incoming: string; text: string }) {
  return (
    <span className="bg-muted/35 grid min-h-44 w-full content-center gap-3 rounded-xl border p-5 text-base fit:min-h-28 fit:p-4 fit:@5xl:min-h-44 short:fit:min-h-24">
      <span aria-hidden className="bg-muted border max-w-[85%] justify-self-start rounded-2xl rounded-es-sm px-4 py-2.5 text-pretty">{incoming}</span>
      <span className="bg-primary text-primary-foreground max-w-[90%] justify-self-end rounded-2xl rounded-ee-sm px-4 py-2.5 text-pretty">{text}</span>
    </span>
  )
}
