import { Archive, ArrowCounterClockwise, CaretRight } from "@phosphor-icons/react"
import { useState } from "react"
import { Link } from "react-router"

import { api } from "@/api/client"
import { Button } from "@/components/cone-labs/button"
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/cone-labs/collapsible"
import { toast } from "@/components/cone-labs/sonner"
import { fetchHome } from "@/lib/home"
import { refreshProjects } from "@/lib/projects"
import { useApp } from "@/lib/store"
import { cn } from "@/lib/utils"

export function ArchivedProjects() {
  const archived = useApp((s) => s.home?.archivedProjects)
  const [open, setOpen] = useState(false)
  const [restoring, setRestoring] = useState<string | null>(null)
  const list = archived ?? []
  if (list.length === 0) return null

  const restore = async (name: string) => {
    setRestoring(name)
    try {
      const res = await api.post<{ notice?: string }>(`/api/p/${encodeURIComponent(name)}/archive`, { archived: "0" })
      await Promise.all([fetchHome().catch(() => undefined), refreshProjects()])
      toast.success(res.notice ?? `Restored ${name}.`)
    } catch (err) {
      toast.error(err instanceof Error ? err.message : `Could not restore ${name}.`)
    } finally {
      setRestoring(null)
    }
  }

  return (
    <Collapsible render={<section aria-labelledby="all-projects-archived" />} open={open} onOpenChange={setOpen}>
      <h2 id="all-projects-archived" className="text-base font-semibold">
        <CollapsibleTrigger className="-ms-1 flex items-center gap-2 rounded-md px-1 py-0.5 outline-none">
          <Archive className="text-muted-foreground size-4" aria-hidden />
          Archived
          <span className="text-muted-foreground text-sm font-normal tabular-nums">{list.length}</span>
          <CaretRight className={cn("text-muted-foreground size-3.5 transition-transform spring-spatial-fast", open && "rotate-90")} aria-hidden />
        </CollapsibleTrigger>
      </h2>
      <CollapsibleContent className="-my-1 py-1">
        <ul className="mt-1 divide-y">
          {list.map((p) => (
            <li key={p.name} className="flex items-center gap-3 py-2">
              <Link to={`/p/${encodeURIComponent(p.name)}`} className="min-w-0 flex-1 truncate rounded-sm font-mono text-[0.8125rem] outline-none hover:underline">
                {p.name}
              </Link>
              <Button type="button" variant="outline" size="sm" disabled={restoring === p.name} aria-label={`Restore ${p.name}`} onClick={() => void restore(p.name)}>
                <ArrowCounterClockwise aria-hidden /> Restore
              </Button>
            </li>
          ))}
        </ul>
      </CollapsibleContent>
    </Collapsible>
  )
}
