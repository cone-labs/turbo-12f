import { useEffect, useRef, useState, type ReactNode } from "react"
import { useLocation, useSearchParams } from "react-router"

import { Button } from "@/components/cone-labs/button"
import { DotWord } from "@/components/project/standing"
import type { Tone } from "@/components/status"
import { Tile } from "@/components/ui-kit"
import { formatNumber } from "@/lib/format"
import { cn } from "@/lib/utils"

export function SignoffSection({
  anchor,
  title,
  count,
  tone = "neutral",
  word,
  action,
  after,
  children,
}: {
  anchor: string
  title: string
  count?: ReactNode
  tone?: Tone
  word?: string
  action?: ReactNode
  after?: ReactNode
  children: ReactNode
}) {
  const meta = (count !== undefined || word) && (
    <span className="inline-flex items-center gap-2">
      {count !== undefined && <span>{count}</span>}
      {word && (
        <DotWord tone={tone} className="text-xs">
          {word}
        </DotWord>
      )}
    </span>
  )
  return (
    <div id={anchor} tabIndex={-1} className="flex min-w-0 scroll-mt-14 flex-col gap-4 outline-none">
      <Tile id={anchor} title={title} meta={meta || undefined} action={action} className="flex-1">
        {children}
      </Tile>
      {after}
    </div>
  )
}

export function ShowAll({ total, noun, onClick }: { total: number; noun: string; onClick: () => void }) {
  return (
    <Button variant="ghost" className="-ms-3 self-start" onClick={onClick}>
      Show all {formatNumber(total)} {noun}
    </Button>
  )
}

export function Limited<T>({ items, noun, limit = 5, children }: { items: T[]; noun: string; limit?: number; children: (rows: T[]) => ReactNode }) {
  const [all, setAll] = useState(false)
  return (
    <>
      {children(all ? items : items.slice(0, limit))}
      {!all && items.length > limit && <ShowAll total={items.length} noun={noun} onClick={() => setAll(true)} />}
    </>
  )
}

export function PairRow({ detailed, children }: { detailed: boolean; children: ReactNode }) {
  return <div className={cn("grid items-stretch gap-4", !detailed && "@4xl/main:grid-cols-2 @4xl/main:[&>*:only-child]:col-span-2")}>{children}</div>
}

export function scrollToSection(id: string) {
  const el = document.getElementById(id)
  if (!el) return
  el.scrollIntoView({ block: "start", behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth" })
  el.focus({ preventScroll: true })
}

export function JumpList({ items }: { items: { id: string; label: string }[] }) {
  return (
    <nav aria-label="On this page" className="bg-background/90 sticky top-0 z-10 -mx-4 border-b px-4 backdrop-blur @3xl/main:-mx-6 @3xl/main:px-6 @5xl/main:-mx-8 @5xl/main:px-8">
      <ul className="scroll-fade-x flex gap-1 overflow-x-auto py-1">
        {items.map((i) => (
          <li key={i.id} className="shrink-0">
            <a
              href={`#${i.id}`}
              onClick={(e) => {
                e.preventDefault()
                scrollToSection(i.id)
              }}
              className="text-muted-foreground hover:text-foreground hover:bg-accent inline-flex min-h-8 items-center rounded-md px-3 text-sm whitespace-nowrap outline-none"
            >
              {i.label}
            </a>
          </li>
        ))}
      </ul>
    </nav>
  )
}

const linked: Record<string, true> = { bugbash: true, checks: true, report: true, quality: true }

export function useScrollToSection(ready: boolean) {
  const [params] = useSearchParams()
  const { key } = useLocation()
  const section = params.get("section")
  const done = useRef("")
  useEffect(() => {
    const stamp = `${key}:${section}`
    if (!ready || !section || !linked[section] || done.current === stamp) return
    done.current = stamp
    requestAnimationFrame(() => scrollToSection(section))
  }, [ready, section, key])
}
