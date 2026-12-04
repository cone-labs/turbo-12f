import { Navigate, useParams } from "react-router"

import type { ProjectPage, ProjectRulesPage } from "@/api/types"
import { Loaded, PageBody, PageSkeleton } from "@/components/page"
import { AboutProject } from "@/components/project-settings/about"
import { DangerZone } from "@/components/project-settings/danger-zone"
import { ProjectPreferencesPanel } from "@/components/project-preferences"
import { ProjectAccessPanel } from "@/components/project-share-dialog"
import { InheritedTeamRules, RulesManager } from "@/components/rules-manager"
import { useDetailed, useTopBarViewSwitch } from "@/components/view-switch"
import { useProjectRole } from "@/components/shell/project-role"
import { projectPath, projectSettingsLinks } from "@/lib/request-tabs"
import { usePage } from "@/lib/use-page"
import { ProjectPageFrame, projectApi, useProjectName } from "@/pages/project/shared"
import { isTeamOnly, TeamOnlyPage } from "@/components/team-only"

function ProjectRulesSection({ project }: { project: string }) {
  const path = `/api/p/${encodeURIComponent(project)}/rules`
  const rulesPage = usePage<ProjectRulesPage>(path)
  if (isTeamOnly(rulesPage)) return <TeamOnlyPage project={project} />
  return (
    <Loaded page={rulesPage} skeleton={<PageSkeleton rows={2} />} errorTitle="Could not load project rules">
      {(r) => (
        <div className="space-y-4">
          <RulesManager
            scope="project"
            basePath={path}
            rules={r.rules}
            canManage={r.canManage}
            onChanged={rulesPage.refetch}
          />
          {r.teamSlug && <InheritedTeamRules teamSlug={r.teamSlug} teamName={r.teamName} rules={r.inheritedRules} />}
        </div>
      )}
    </Loaded>
  )
}

export function ProjectSettingsPage() {
  useTopBarViewSwitch()
  const project = useProjectName()
  const detailed = useDetailed()
  const { section = "" } = useParams()
  const storeRole = useProjectRole(project)
  const page = usePage<ProjectPage>(projectApi(project))
  const isAdmin = (page.data?.role || storeRole) === "admin"
  const rawLink = projectSettingsLinks.find((l) => l.section === section)
  const link = rawLink && (!rawLink.adminOnly || isAdmin || page.loading) ? rawLink : undefined

  if (!link) return <Navigate replace to={projectPath(project, "settings/general")} />
  if (isTeamOnly(page)) return <TeamOnlyPage project={project} />

  return (
    <PageBody>
      <ProjectPageFrame project={project} title={link.label}>
        <div className="min-w-0">
          <Loaded page={page} skeleton={<PageSkeleton rows={2} />}>
            {(d) =>
              link.section === "rules" ? (
                <ProjectRulesSection key={project} project={project} />
              ) : (
                <>
                  {link.section === "general" && <AboutProject d={d} />}
                  {link.section === "preferences" && <ProjectPreferencesPanel key={project} project={project} detailed={detailed} />}
                  {link.section === "access" && <ProjectAccessPanel key={project} project={project} surface="page" />}
                  {link.section === "danger" && <DangerZone project={project} archived={Boolean(d.archived)} archivedAt={d.archivedAt} onChanged={page.refetch} />}
                </>
              )
            }
          </Loaded>
        </div>
      </ProjectPageFrame>
    </PageBody>
  )
}
