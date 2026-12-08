import { ArrowLeft, HandWaving, UsersThree } from "@phosphor-icons/react"
import { useCallback, useEffect, useState } from "react"
import { Link } from "react-router"

import { api, ApiError } from "@/api/client"
import type { TeamAskPage } from "@/api/types"
import { Button } from "@/components/cone-labs/button"
import { EmptyState } from "@/components/empty-state"
import { toast } from "@/components/cone-labs/sonner"
import { Spinner } from "@/components/cone-labs/spinner"
import { PageHeader, PageSkeleton } from "@/components/page"
import { pollUnlessAway } from "@/lib/away"

const POLL_MS = 4000

export function AskAccess({ slug, onJoined }: { slug: string; onJoined: () => void }) {
  const path = `/api/t/${encodeURIComponent(slug)}/request`
  const [page, setPage] = useState<TeamAskPage | null>(null)
  const [missing, setMissing] = useState(false)
  const [busy, setBusy] = useState(false)

  const load = useCallback(
    async (signal?: AbortSignal) => {
      try {
        const next = await api.get<TeamAskPage>(path, signal)
        setPage(next)
        setMissing(false)
      } catch (err) {
        if (signal?.aborted) return
        if (err instanceof ApiError && err.status === 409) onJoined()
        else if (err instanceof ApiError && err.status === 404) setMissing(true)
      }
    },
    [path, onJoined],
  )

  const state = page?.state
  useEffect(() => {
    const ctl = new AbortController()
    void load(ctl.signal)
    const stopPolling = state === "asked" ? pollUnlessAway(() => void load(ctl.signal), POLL_MS) : undefined
    return () => {
      ctl.abort()
      stopPolling?.()
    }
  }, [load, state])

  const act = async (what: "ask" | "withdraw") => {
    setBusy(true)
    try {
      await api.post(what === "ask" ? path : `${path}/cancel`)
      await load()
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "That did not go through.")
    } finally {
      setBusy(false)
    }
  }

  if (missing) {
    return (
      <div className="mx-auto max-w-xl pt-4 @3xl/main:pt-[8dvh]">
        <EmptyState
          level={1}
          icon={UsersThree}
          title="No team here"
          description="It does not exist, or you cannot see it."
          action={
            <Button render={<Link to="/" />} variant="outline">
              <ArrowLeft aria-hidden /> Back to your workspace
            </Button>
          }
        />
      </div>
    )
  }
  if (!page) return <PageSkeleton rows={2} />

  return (
    <div className="mx-auto max-w-xl pt-4 @3xl/main:pt-[8dvh]">
      <PageHeader title={page.name} description={page.description} />
      {page.state === "none" ? (
        <Button disabled={busy} onClick={() => void act("ask")}>
          <HandWaving aria-hidden /> Ask for access
        </Button>
      ) : (
        <div className="space-y-5">
          <div className="border-y py-5">
            <p className="text-muted-foreground text-sm">Your check code</p>
            <p aria-label={`Your check code is ${page.code}`} className="mt-1 font-mono text-4xl font-semibold tracking-[0.3em] tabular-nums">
              {page.code}
            </p>
            <p className="mt-3 text-sm">Tell a team admin this code.</p>
          </div>
          <div role="status" className="text-muted-foreground flex items-center gap-2 text-sm">
            <Spinner size="size-4" aria-hidden /> Waiting for an admin
          </div>
          <Button variant="ghost" className="-ms-3" disabled={busy} onClick={() => void act("withdraw")}>
            <ArrowLeft aria-hidden /> Withdraw my request
          </Button>
        </div>
      )}
    </div>
  )
}
