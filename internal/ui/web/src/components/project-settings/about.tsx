import type { ReactNode } from "react"
import { Link } from "react-router"

import type { ProjectPage } from "@/api/types"
import { StatusDot } from "@/components/status"
import { CopyButton, Tile } from "@/components/ui-kit"
import { formatTime } from "@/lib/format"
import { safeGitHubRepoURL } from "@/lib/github-repo"
import { roleLabel } from "@/lib/roles"

function Fact({ label, children, copy }: { label: string; children: ReactNode; copy?: string }) {
  return (
    <div className="grid gap-0.5 py-3 @xl/main:grid-cols-[12rem_minmax(0,1fr)] @xl/main:gap-4">
      <dt className="text-muted-foreground text-sm">{label}</dt>
      <dd className="flex min-w-0 items-center gap-1.5 text-sm [overflow-wrap:anywhere]">
        <div className="min-w-0">{children}</div>
        {copy && <CopyButton text={copy} label={`Copy ${label.toLowerCase()}`} />}
      </dd>
    </div>
  )
}

const none = (text: string) => <span className="text-muted-foreground">{text}</span>

export function AboutProject({ d }: { d: ProjectPage }) {
  const repo = d.repository
  const repoUrl = repo.slug ? safeGitHubRepoURL({ slug: repo.slug, url: repo.url }) : undefined
  return (
    <Tile id="general" title="General">
      <dl className="divide-y border-t">
        <Fact label="Name" copy={d.project}>
          <span className="font-mono text-[0.8125rem]">{d.project}</span>
        </Fact>
        <Fact label="Type">{repo.stack || repo.projectType ? repo.stack || repo.projectType : none("Not detected")}</Fact>
        <Fact label="Repository" copy={repo.slug || undefined}>
          {repo.slug ? (
            <span className="inline-flex flex-wrap items-center gap-x-3 gap-y-1">
              {repoUrl ? (
                <a href={repoUrl} target="_blank" rel="noopener noreferrer" className="font-mono text-[0.8125rem] underline underline-offset-4">
                  {repo.slug}
                </a>
              ) : (
                <span className="font-mono text-[0.8125rem]">{repo.slug}</span>
              )}
              <span className="text-muted-foreground inline-flex items-center gap-1.5 text-xs">
                <StatusDot tone={repo.healthy ? "success" : "danger"} />
                {repo.healthy ? "Healthy" : "Needs attention"}
              </span>
            </span>
          ) : (
            none("Not on GitHub yet")
          )}
          {!repo.healthy && repo.diagnostic && <p className="text-danger mt-1 text-xs text-pretty">{repo.diagnostic}</p>}
        </Fact>
        <Fact label="Changes land on">{repo.stagingBranch ? <span className="font-mono text-[0.8125rem]">{repo.stagingBranch}</span> : none("No test branch")}</Fact>
        <Fact label="Releases go to">{repo.defaultBranch ? <span className="font-mono text-[0.8125rem]">{repo.defaultBranch}</span> : none("No live branch")}</Fact>
        <Fact label="Team">
          {d.team ? (
            <Link to={`/t/${encodeURIComponent(d.team.slug)}`} className="underline underline-offset-4">
              {d.team.name}
            </Link>
          ) : (
            none("No team")
          )}
        </Fact>
        <Fact label="Your access">{roleLabel(d.role)}</Fact>
        {d.started > 0 && <Fact label="First conversation">{formatTime(d.started)}</Fact>}
        {d.archived && <Fact label="Status">Archived{d.archivedAt ? ` ${d.archivedAt}` : ""}</Fact>}
      </dl>
    </Tile>
  )
}
