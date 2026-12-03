import { Navigate, useParams } from "react-router"

import type { ProjectPage, ProjectRulesPage } from "@/api/types"
import { Alert, AlertDescription } from "@/components/optics/alert"
import { Loaded, PageBody, PageSkeleton } from "@/components/page"
import { AboutProject } from "@/components/project-settings/about"
import { DangerZone } from "@/components/project-settings/danger-zone"
import { GarageSection } from "@/components/project-settings/section"
import { ProjectPreferencesPanel } from "@/components/project-preferences"
import { ProjectAccessPanel } from "@/components/project-share-dialog"
import { InheritedTeamRules, RulesManager } from "@/components/rules-manager"
import { useDetailed, useTopBarViewSwitch } from "@/components/view-switch"
import { projectPath, projectSettingsLinks } from "@/lib/request-tabs"
import { useApp } from "@/lib/store"
import { usePage } from "@/lib/use-page"
import { ProjectPageFrame, projectApi, useProjectName } from "@/pages/project/shared"
import { isTeamOnly, TeamOnlyPage } from "@/components/team-only"

function ProjectRulesSection({ project }: { project: string }) {
  const path = `/api/p/${encodeURIComponent(project)}/rules`
  const rulesPage = usePage<ProjectRulesPage>(path)
  if (isTeamOnly(rulesPage)) return <TeamOnlyPage project={project} />
  if (rulesPage.error && !rulesPage.data) {
    return (
      <Alert variant="destructive" role="alert">
        <AlertDescription>{rulesPage.error.message}</AlertDescription>
      </Alert>
    )
  }
  return (
    <Loaded page={rulesPage} skeleton={<PageSkeleton rows={2} />}>
      {(r) => (
        <div className="space-y-4">
          <RulesManager
            scope="project"
            basePath={path}
            rules={r.rules}
            canManage={r.canManage}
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
  const operator = useApp((s) => s.session?.signedIn === true && s.session.operator)
  const page = usePage<ProjectPage>(projectApi(project))
  const link = projectSettingsLinks.find((l) => l.section === section && (operator || !l.operatorOnly))

  if (!link) return <Navigate replace to={projectPath(project, "settings/general")} />
  if (isTeamOnly(page)) return <TeamOnlyPage project={project} />

  return (
    <PageBody>
      <ProjectPageFrame project={project} title="Settings">
        <div className="max-w-4xl min-w-0">
          <Loaded page={page} skeleton={<PageSkeleton rows={2} />}>
            {(d) =>
              link.section === "rules" ? (
                <ProjectRulesSection key={project} project={project} />
              ) : (
                <GarageSection id={link.section} title={link.label} tone={link.section === "danger" ? "danger" : "default"}>
                  {link.section === "general" && <AboutProject d={d} />}
                  {link.section === "preferences" && <ProjectPreferencesPanel key={project} project={project} detailed={detailed} />}
                  {link.section === "access" && (
                    <div className="max-w-3xl">
                      <ProjectAccessPanel key={project} project={project} />
                    </div>
                  )}
                  {link.section === "danger" && <DangerZone project={project} archived={Boolean(d.archived)} archivedAt={d.archivedAt} onChanged={page.refetch} />}
                </GarageSection>
              )
            }
          </Loaded>
        </div>
      </ProjectPageFrame>
    </PageBody>
  )
}
