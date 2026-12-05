import { Sparkle } from "@phosphor-icons/react"
import { useEffect } from "react"

import type { ChangelogPage } from "@/api/types"
import { Badge } from "@/components/optics/badge"
import { Loaded, PageBody, PageHeader, PageSkeleton } from "@/components/page"
import { Tile } from "@/components/ui-kit"
import { formatReleaseDate, markVersionSeen } from "@/lib/changelog"
import { useApp } from "@/lib/store"
import { usePage } from "@/lib/use-page"
import { cn } from "@/lib/utils"

export function ChangelogPageView() {
  const email = useApp((s) => (s.session?.signedIn ? s.session.email : ""))
  const page = usePage<ChangelogPage>("/api/changelog")

  useEffect(() => {
    if (email && page.data?.version) {
      markVersionSeen(email, page.data.version)
    }
  }, [email, page.data?.version])

  return (
    <PageBody narrow>
      <PageHeader
        title="Changelog"
        description={
          page.data ? (
            <span className="font-mono tabular-nums">
              v{page.data.version}
              {page.data.build ? ` · ${page.data.build}` : ""}
            </span>
          ) : undefined
        }
      />
      <Loaded page={page} skeleton={<PageSkeleton rows={2} />}>
        {(d) => (
          <div className="space-y-4">
            {d.releases.map((release, index) => {
              const isLatest = index === 0
              return (
                <Tile
                  key={release.version}
                  id={`release-${release.version}`}
                  title={`v${release.version}`}
                  meta={<time dateTime={release.date}>{formatReleaseDate(release.date)}</time>}
                  className={cn(isLatest && "border-primary/40 bg-primary/[0.03]")}
                  action={
                    isLatest ? (
                      <Badge variant="secondary" className="border-primary/40 bg-primary/10 text-foreground gap-1">
                        <Sparkle className="text-primary size-3" aria-hidden />
                        Latest
                      </Badge>
                    ) : undefined
                  }
                >
                  <div className="space-y-3 border-t pt-3">
                    <div className="space-y-1">
                      <h3 className="text-sm font-semibold">{release.title}</h3>
                      {release.summary && <p className="text-muted-foreground max-w-[68ch] text-sm text-pretty">{release.summary}</p>}
                    </div>
                    <ul className="text-foreground/90 divide-y border-t pt-3 text-sm leading-relaxed">
                      {release.changes.map((item) => (
                        <li key={item} className="flex items-start gap-2 py-3 first:pt-0 last:pb-0 text-pretty">
                          <span aria-hidden className="bg-primary mt-2 size-1.5 shrink-0 rounded-full" />
                          <span className="max-w-[68ch]">{item}</span>
                        </li>
                      ))}
                    </ul>
                  </div>
                </Tile>
              )
            })}
          </div>
        )}
      </Loaded>
    </PageBody>
  )
}
