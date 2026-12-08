import { CaretRight } from "@phosphor-icons/react"
import { useCallback, useState, type ReactNode } from "react"

import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/cone-labs/collapsible"
import { cn } from "@/lib/utils"

export function useFolds(detailed: boolean): { isOpen: (id: string) => boolean; set: (id: string, open: boolean) => void } {
  const [changed, setChanged] = useState<Record<string, boolean>>({})
  const isOpen = useCallback((id: string) => changed[id] ?? detailed, [changed, detailed])
  const set = useCallback((id: string, open: boolean) => setChanged((c) => ({ ...c, [id]: open })), [])
  return { isOpen, set }
}

function Caret({ open }: { open: boolean }) {
  return <CaretRight aria-hidden className={cn("text-muted-foreground size-4 shrink-0 transition-transform spring-spatial-fast motion-reduce:transition-none", open && "rotate-90")} />
}

export function Fold({
  id,
  title,
  summary,
  open,
  onOpenChange,
  children,
}: {
  id: string
  title: string
  summary?: ReactNode
  open: boolean
  onOpenChange: (open: boolean) => void
  children: ReactNode
}) {
  return (
    <Collapsible open={open} onOpenChange={onOpenChange} id={id} className="bg-card scroll-mt-14 rounded-xl border shadow-xs">
      <h2 className="text-sm font-medium">
        <CollapsibleTrigger className="group flex min-h-11 w-full items-center gap-3 rounded-xl px-4 py-2.5 text-start outline-none">
          <Caret open={open} />
          <span>{title}</span>
          {summary && <span className="text-muted-foreground min-w-0 flex-1 truncate text-end text-xs font-normal">{summary}</span>}
        </CollapsibleTrigger>
      </h2>
      <CollapsibleContent>
        <div className="space-y-4 border-t px-4 py-4">{children}</div>
      </CollapsibleContent>
    </Collapsible>
  )
}

export function Disclose({ title, summary, open, onOpenChange, children }: { title: string; summary?: ReactNode; open: boolean; onOpenChange: (open: boolean) => void; children: ReactNode }) {
  return (
    <Collapsible open={open} onOpenChange={onOpenChange} className="border-t pt-1">
      <h3 className="text-sm font-medium">
        <CollapsibleTrigger className="group flex min-h-9 w-full items-center gap-2 rounded-md text-start outline-none">
          <Caret open={open} />
          <span>{title}</span>
          {summary && <span className="text-muted-foreground ms-auto text-xs font-normal tabular-nums">{summary}</span>}
        </CollapsibleTrigger>
      </h3>
      <CollapsibleContent>
        <div className="space-y-3 pt-2 pb-1">{children}</div>
      </CollapsibleContent>
    </Collapsible>
  )
}
