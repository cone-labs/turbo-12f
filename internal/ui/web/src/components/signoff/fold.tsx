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
    <Collapsible open={open} onOpenChange={onOpenChange} id={id} className="bg-card scroll-mt-20 rounded-xl border">
      <CollapsibleTrigger className="group flex w-full items-center gap-3 rounded-xl px-4 py-3 text-start outline-none">
        <CaretRight aria-hidden className={cn("text-muted-foreground size-4 shrink-0 transition-transform spring-spatial-fast motion-reduce:transition-none", open && "rotate-90")} />
        <span className="text-sm font-medium">{title}</span>
        {summary && <span className="text-muted-foreground min-w-0 flex-1 truncate text-end text-xs">{summary}</span>}
      </CollapsibleTrigger>
      <CollapsibleContent>
        <div className="space-y-4 border-t px-4 py-4">{children}</div>
      </CollapsibleContent>
    </Collapsible>
  )
}
