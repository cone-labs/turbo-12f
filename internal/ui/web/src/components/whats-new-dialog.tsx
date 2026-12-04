import { ArrowRight, Sparkle } from "@phosphor-icons/react"
import { useEffect, useState } from "react"
import { useLocation, useNavigate } from "react-router"

import { api } from "@/api/client"
import type { ChangelogPage, Session } from "@/api/types"
import { Badge } from "@/components/optics/badge"
import { Button } from "@/components/optics/button"
import { Dialog, DialogDescription, DialogFooter, DialogHeader, DialogPopup, DialogTitle } from "@/components/optics/dialog"
import { formatReleaseDate, markVersionSeen, useUnseenRelease } from "@/lib/changelog"

type SignedIn = Extract<Session, { signedIn: true }>

export function WhatsNewDialog({ user }: { user: SignedIn }) {
  const { pathname } = useLocation()
  const navigate = useNavigate()
  const unseen = useUnseenRelease(user.email, user.releaseVersion)
  const [data, setData] = useState<ChangelogPage | null>(null)
  const [dismissed, setDismissed] = useState(false)

  const shouldShow = unseen && !dismissed && pathname !== "/changelog"

  useEffect(() => {
    setDismissed(false)
  }, [user.email, user.releaseVersion])

  useEffect(() => {
    if (!shouldShow) return
    const ctl = new AbortController()
    api
      .get<ChangelogPage>("/api/changelog", ctl.signal)
      .then((res) => {
        if (!ctl.signal.aborted) setData(res)
      })
      .catch(() => undefined)
    return () => ctl.abort()
  }, [shouldShow])

  const latest = data?.releases[0]
  const open = shouldShow && Boolean(latest)

  const acknowledge = () => {
    setDismissed(true)
    const v = latest?.version || user.releaseVersion
    if (v) markVersionSeen(user.email, v)
  }

  const openFullChangelog = () => {
    acknowledge()
    void navigate("/changelog")
  }

  if (!latest) return null

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next) acknowledge()
      }}
    >
      <DialogPopup containerClassName="sm:max-w-lg">
        <DialogHeader>
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant="secondary" className="border-primary/40 bg-primary/10 text-foreground gap-1 font-mono tabular-nums">
              <Sparkle className="text-primary size-3" aria-hidden />
              New in v{latest.version}
            </Badge>
            <time dateTime={latest.date} className="text-muted-foreground text-xs">
              {formatReleaseDate(latest.date)}
            </time>
          </div>
          <DialogTitle className="mt-1">{latest.title}</DialogTitle>
          {latest.summary && <DialogDescription>{latest.summary}</DialogDescription>}
        </DialogHeader>

        <div className="bg-primary/[0.04] border-primary/25 max-h-[50dvh] overflow-y-auto rounded-lg border px-4 py-3">
          <ul className="text-foreground/90 list-disc space-y-1.5 pl-4 text-sm leading-relaxed">
            {latest.changes.map((item) => (
              <li key={item} className="text-pretty">
                {item}
              </li>
            ))}
          </ul>
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" onClick={openFullChangelog}>
            Full changelog <ArrowRight className="size-3.5" aria-hidden />
          </Button>
          <Button type="button" onClick={acknowledge}>
            Got it
          </Button>
        </DialogFooter>
      </DialogPopup>
    </Dialog>
  )
}
