import { FolderSimple, Plus, UsersThree } from "@phosphor-icons/react"
import { useState } from "react"
import { Link, useNavigate } from "react-router"

import type { AccountSettingsPage } from "@/api/types"
import { SettingsGroup, SettingsRow, SettingsRows } from "@/components/account/settings-group"
import { Button, buttonVariants } from "@/components/cone-labs/button"
import { EmptyState } from "@/components/empty-state"
import { roleLabel } from "@/lib/roles"
import { useApp } from "@/lib/store"
import { CreateTeamDialog } from "@/pages/team"

const shownProjects = 6

export function Memberships({ d }: { d: AccountSettingsPage }) {
  const navigate = useNavigate()
  const setActiveTeam = useApp((s) => s.setActiveTeam)
  const [createOpen, setCreateOpen] = useState(false)
  const [allProjects, setAllProjects] = useState(false)
  const projects = allProjects ? d.projects : d.projects.slice(0, shownProjects)
  const everything = d.projects.length > 0 && d.projects.every((p) => p.via === "operator")

  return (
    <>
      <CreateTeamDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        onCreated={(slug) => {
          setActiveTeam(slug)
          navigate(`/t/${encodeURIComponent(slug)}/people`)
        }}
      />
      <SettingsGroup id="teams" title="Teams" meta={d.teams.length > 0 ? d.teams.length : undefined}>
        {d.teams.length === 0 ? (
          <div className="border-t pt-4">
            <EmptyState
              variant="inline"
              icon={UsersThree}
              title="No teams yet"
              action={
                <Button type="button" size="sm" onClick={() => setCreateOpen(true)}>
                  <Plus aria-hidden /> Create a team
                </Button>
              }
            />
          </div>
        ) : (
          <>
            <SettingsRows label="Your teams">
              {d.teams.map((t) => (
                <SettingsRow
                  key={t.slug}
                  title={
                    <Link to={`/t/${encodeURIComponent(t.slug)}`} className="hover:underline">
                      {t.name}
                    </Link>
                  }
                  detail={
                    <>
                      {t.memberCount} {t.memberCount === 1 ? "person" : "people"} · {roleLabel(t.role)}
                    </>
                  }
                  action={
                    t.canManage && (
                      <Link to={`/t/${encodeURIComponent(t.slug)}/people`} className={buttonVariants({ variant: "outline", size: "sm" })}>
                        Manage people
                      </Link>
                    )
                  }
                />
              ))}
            </SettingsRows>
            <Button type="button" variant="ghost" size="sm" className="mt-2" onClick={() => setCreateOpen(true)}>
              <Plus aria-hidden /> Create another team
            </Button>
          </>
        )}
      </SettingsGroup>

      <SettingsGroup id="projects" title="Projects" meta={d.projects.length > 0 ? d.projects.length : undefined}>
        {d.projects.length === 0 ? (
          <EmptyState variant="inline" icon={FolderSimple} title="No projects yet" className="border-t pt-4" />
        ) : (
          <>
            <SettingsRows label="Your projects">
              {projects.map((p) => (
                <SettingsRow
                  key={p.name}
                  title={
                    <Link to={`/p/${encodeURIComponent(p.name)}`} className="font-mono hover:underline">
                      {p.name}
                    </Link>
                  }
                  detail={everything ? undefined : p.via === "operator" ? "Not in a team yet" : p.via === "team" && p.team ? `Through team ${p.team.name}` : "Shared with you directly"}
                  action={everything ? undefined : <span className="text-muted-foreground text-sm">{roleLabel(p.role)}</span>}
                />
              ))}
            </SettingsRows>
            {d.projects.length > shownProjects && (
              <Button type="button" variant="ghost" size="sm" className="mt-2" onClick={() => setAllProjects((v) => !v)}>
                {allProjects ? "Show fewer" : `Show all ${d.projects.length}`}
              </Button>
            )}
          </>
        )}
      </SettingsGroup>
    </>
  )
}
