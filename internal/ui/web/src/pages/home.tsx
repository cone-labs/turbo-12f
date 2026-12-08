import { useMemo, useState } from "react"
import { useSearchParams } from "react-router"

import { api } from "@/api/client"
import type { CreateProjectResponse, Home } from "@/api/types"
import { useOnConnectionsChanged } from "@/lib/connect-ai"
import { type Agent } from "@/components/agent-tile"
import { toast } from "@/components/cone-labs/sonner"
import { Loaded, PageSkeleton } from "@/components/page"
import { PromptBar } from "@/components/prompt-bar"
import { type RepoTarget } from "@/components/repo-picker"
import { fetchHome } from "@/lib/home"
import { useSendGate } from "@/components/connect-gate"
import { useApp } from "@/lib/store"
import { refreshProjects } from "@/lib/projects"
import { useTeamScope } from "@/lib/team-scope"
import { usePage } from "@/lib/use-page"

export function HomePage() {
  const cachedHome = useApp((s) => s.home)
  const fetched = usePage<Home>("/api/home", 15000, { initial: cachedHome, load: fetchHome })
  const seen = useApp((s) => s.seen)
  const early = useMemo<Home | null>(() => (seen.length > 0 ? { requests: [], projects: seen, seen, inbox: [], testing: [], projectStats: [] } : null), [seen])
  const page = { ...fetched, data: cachedHome ?? fetched.data ?? early }
  const agent = usePage<Agent>("/api/agent")
  useOnConnectionsChanged(agent.refetch)
  const operator = useApp((s) => s.session?.signedIn === true && s.session.operator)
  const [params] = useSearchParams()
  const initialProject = params.get("project") ?? undefined
  const scope = useTeamScope()
  const sendReason = useSendGate(scope.current?.slug)
  const [createdTarget, setCreatedTarget] = useState<RepoTarget | null>(null)

  const createProject = async (name: string) => {
    try {
      const team = scope.current?.slug
      const res = await api.post<CreateProjectResponse>("/api/projects", { name, type: "web-app", ...(team ? { team } : {}) })
      await refreshProjects()
      toast.success(`Created ${res.project.name}.`)
      setCreatedTarget({ kind: "project", project: res.project.name })
      page.refetch()
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Could not create the project.")
    }
  }

  return (
    <div className="flex min-h-full flex-col px-4 py-8 @3xl/main:px-6">
      <div className="mx-auto my-auto w-full max-w-3xl">
        <Loaded page={page} skeleton={<PageSkeleton rows={3} />}>
          {(d) => {
            return (
              <div className="w-full space-y-6">
                <h1 className="text-3xl leading-tight font-semibold text-balance @3xl/main:text-4xl">What would you like to build?</h1>

                <PromptBar
                  key={initialProject ?? ""}
                  mode="new"
                  projects={d.projects}
                  team={scope.current?.slug}
                  projectRepos={d.projectRepos}
                  projectMaxIssues={d.projectMaxIssues}
                  maxIssues={d.maxIssues}
                  operator={operator}
                  disabled={Boolean(sendReason)}
                  disabledReason={sendReason}
                  agent={agent.data}
                  onAgentSaved={() => agent.refetch()}
                  initialProject={initialProject}
                  targetOverride={createdTarget}
                  onTargetOverrideConsumed={() => setCreatedTarget(null)}
                  onCreateProject={(name) => void createProject(name)}
                />
              </div>
            )
          }}
        </Loaded>
      </div>
    </div>
  )
}
