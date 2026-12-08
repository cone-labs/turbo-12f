import { CircleDashed, Rocket } from "@phosphor-icons/react"
import { Link } from "react-router"

import type { ProjectPage } from "@/api/types"
import { Tip } from "@/components/cone-labs/tooltip"
import { checksStanding, DotWord, releaseStanding } from "@/components/project/standing"
import { EmptyState } from "@/components/empty-state"
import { Tile } from "@/components/ui-kit"
import { formatAgo } from "@/lib/format"
import { plainTitle } from "@/lib/text"
import { projectPath } from "@/pages/project/shared"
import { cn } from "@/lib/utils"

export function LatestRelease({ project, release }: { project: string; release: ProjectPage["release"] }) {
  const latest = release.delivered[0]
  const standing = releaseStanding(release)
  return (
    <Tile id="latest-release" title="Release" to={projectPath(project, "deployments")}>
      {latest ? (
        <div className="relative overflow-hidden rounded-lg border p-3">
          <span aria-hidden className="chequered pointer-events-none absolute inset-y-0 inset-e-0 w-24 [mask-image:linear-gradient(to_left,black,transparent)]" />
          <div className="relative space-y-1.5">
            <Link to={`/c/${latest.request}/signoff`} className="line-clamp-2 font-medium text-pretty underline-offset-4 hover:underline">
              {plainTitle(latest.title)}
            </Link>
            <div className="flex items-center justify-between gap-3">
              <DotWord tone="success">Live</DotWord>
              <Tip label={latest.by ? `Released by ${latest.by}` : ""}>
                <span className="text-muted-foreground text-xs tabular-nums">{latest.at > 0 ? formatAgo(latest.at) : "–"}</span>
              </Tip>
            </div>
          </div>
        </div>
      ) : (
        <EmptyState variant="inline" icon={Rocket} title="Nothing live yet" />
      )}
      {release.state !== "idle" && <DotWord tone={standing.tone} tip={standing.why}>{standing.word}</DotWord>}
    </Tile>
  )
}

export function ChecksHealth({ project, release, showChecks = true }: { project: string; release: ProjectPage["release"]; showChecks?: boolean }) {
  const checks = checksStanding(release.checks)
  const failing = checks.failing.length > 0
  return (
    <Tile id="checks-health" title="Checks" to={showChecks ? projectPath(project, "ci") : undefined} className={cn("relative overflow-hidden", failing && "border-s-destructive/60 ps-5")}>
      {failing && <span aria-hidden className="kerb-danger absolute inset-y-0 inset-s-0 w-1" />}
      {release.checks.length === 0 ? (
        <EmptyState variant="inline" icon={CircleDashed} title="No checks yet" />
      ) : (
        <>
          <div className="flex items-center justify-between gap-3">
            <DotWord tone={checks.tone} tip={failing ? undefined : release.checks.map((c) => c.name).join(", ")}>
              {checks.word}
            </DotWord>
            <span className="text-muted-foreground text-xs tabular-nums">{checks.ratio}</span>
          </div>
          {failing && (
            <ul className="text-muted-foreground -mt-1 font-mono text-xs">
              {checks.failing.slice(0, 4).map((name) => (
                <li key={name}>{name}</li>
              ))}
            </ul>
          )}
        </>
      )}
    </Tile>
  )
}
