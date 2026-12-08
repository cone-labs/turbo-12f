import { Buildings, ChatCircleDots, Eye, Gauge, GearSix, ListChecks, PlugsConnected, ShieldCheck, SquaresFour, UsersThree } from "@phosphor-icons/react"
import { Link, useLocation } from "react-router"

import { useApprovals, useObserver } from "@/api/observer"
import type { Session } from "@/api/types"
import { SidebarMenu, SidebarMenuButton, SidebarMenuItem } from "@/components/cone-labs/sidebar"
import { Tip } from "@/components/cone-labs/tooltip"
import { NeedsCount } from "@/components/shell/marks"
import { BackHeader, DrillRow, NavLink, Panel, rail } from "@/components/shell/nav-rows"
import { ProjectRowActions, hideOnRowAction, useRowPerms } from "@/components/shell/project-actions"
import type { DraftEntry, ProjectEntry, Scope } from "@/components/shell/sidebar-model"
import type { ConversationActions } from "@/lib/conversation-actions"
import { cn } from "@/lib/utils"

type SignedIn = Extract<Session, { signedIn: true }>
type Shared = { collapsed: boolean; onNavigate: () => void }

export function inTeam(pathname: string): boolean {
  return pathname.startsWith("/t/")
}

function ProjectRow({ entry, pathname, collapsed, actions, onNavigate }: Shared & { entry: Scope; pathname: string; actions?: ConversationActions }) {
  const draft = entry.kind === "draft"
  const perms = useRowPerms(entry, actions)
  const acts = !collapsed && (perms.archive || perms.remove)
  const base = draft ? `/c/${entry.conv.id}` : `/p/${encodeURIComponent(entry.name)}`
  const active = pathname === base || pathname.startsWith(`${base}/`) || (!draft && entry.convs.some((c) => pathname.startsWith(`/c/${c.id}`)))
  const label = draft ? `${entry.name} (draft)` : entry.name
  return (
    <SidebarMenuItem className="group/project-row">
      <SidebarMenuButton
        isActive={active}
        tooltip={{ children: label, hidden: false }}
        className={cn(rail, "h-9 gap-2.5 px-2.5 text-sm")}
        render={<Link to={base} aria-label={collapsed ? label : undefined} aria-current={active ? "page" : undefined} onClick={onNavigate} />}
      >
        <span
          aria-hidden
          className={cn(
            "grid size-5 shrink-0 place-items-center rounded-md border font-mono text-xs font-semibold group-data-[collapsible=icon]:size-6",
            draft && "border-dashed",
            active ? "border-primary/50 bg-primary/15 text-primary" : "border-sidebar-border bg-sidebar-accent/60 text-sidebar-foreground/80",
          )}
        >
          {entry.name.slice(0, 1).toUpperCase()}
        </span>
        {!collapsed && (
          <>
            <span className="min-w-0 flex-1 truncate font-mono text-[0.8125rem]">
              {entry.name}
              {draft && <span className="sr-only"> (draft)</span>}
            </span>
            {entry.needs > 0 && (
              <span className={cn("shrink-0", acts && hideOnRowAction)}>
                <NeedsCount count={entry.needs} label="waiting on you" />
              </span>
            )}
          </>
        )}
      </SidebarMenuButton>
      {draft && !collapsed && (
        <Tip label="Draft" side="right">
          <span aria-hidden className="border-muted-foreground absolute inset-y-1.5 inset-s-0 w-1.5 border-s-3 border-dashed" />
        </Tip>
      )}
      {acts && <ProjectRowActions entry={entry} perms={perms} actions={actions} />}
    </SidebarMenuItem>
  )
}

export function TeamRoot({ user, drafts, projects, needs, hasTeam, pathname, collapsed, actions, onNavigate, onOpenTeam }: Shared & { user: SignedIn; drafts: DraftEntry[]; projects: ProjectEntry[]; needs: number; hasTeam: boolean; pathname: string; actions?: ConversationActions; onOpenTeam: () => void }) {
  const observer = useObserver()
  const approvals = useApprovals()
  const link = { collapsed, onNavigate }
  const own = projects.filter((p) => !p.loose)
  const loose = projects.filter((p) => p.loose)
  const list = (label: string, entries: Scope[]) =>
    entries.length > 0 && (
      <div className="px-2 pt-4 group-data-[collapsible=icon]:px-1.5 group-data-[collapsible=icon]:pt-2">
        <h2 className="text-muted-foreground mb-1 ps-2.5 text-xs font-medium group-data-[collapsible=icon]:hidden">{label}</h2>
        <SidebarMenu className="gap-0.5">
          {entries.map((e) => (
            <ProjectRow key={e.kind === "draft" ? `draft:${e.conv.id}` : e.name} entry={e} pathname={pathname} actions={actions} {...link} />
          ))}
        </SidebarMenu>
      </div>
    )
  return (
    <>
      <SidebarMenu className="gap-0.5 px-2 pt-2 group-data-[collapsible=icon]:px-1.5">
        <NavLink {...link} to="/projects" label="All projects" icon={SquaresFour} active={pathname === "/projects"} needs={needs} />
        {hasTeam && <DrillRow collapsed={collapsed} label="Team" icon={Buildings} active={inTeam(pathname)} onOpen={onOpenTeam} />}
        <NavLink {...link} to="/usage" label="Usage" icon={Gauge} active={pathname.startsWith("/usage") || pathname.startsWith("/scorecard")} />
        {user.operator && <NavLink {...link} to="/feedback" label="Feedback" icon={ChatCircleDots} active={pathname.startsWith("/feedback")} />}
        <NavLink {...link} to="/observer" label="Observer" icon={Eye} active={pathname.startsWith("/observer")} needs={approvals.data?.pending?.length ?? 0} live={observer.data?.status ?? "off"} />
        <NavLink {...link} to="/connections" label="Connections" icon={PlugsConnected} active={pathname.startsWith("/connections")} />
        <NavLink {...link} to="/settings" label="Settings" icon={GearSix} active={pathname === "/settings"} />
      </SidebarMenu>
      {list("Projects", [...drafts, ...own])}
      {list("Not in a team", loose)}
    </>
  )
}

export function TeamPanel({ team, onBack, onNavigate }: { team: string; onBack: () => void; onNavigate: () => void }) {
  const { pathname } = useLocation()
  const link = { collapsed: false, onNavigate }
  const base = team ? `/t/${encodeURIComponent(team)}` : ""
  const clean = pathname.replace(/\/+$/, "")
  const people = clean.endsWith("/people")
  const rules = clean.endsWith("/rules")
  const permissions = clean.endsWith("/permissions")
  const settings = clean.endsWith("/settings")
  return (
    <Panel label="Team">
      <BackHeader title="Team" name="Team" onBack={onBack} />
      <SidebarMenu className="gap-0.5">
        {base && <NavLink {...link} to={base} label="Overview" icon={SquaresFour} active={inTeam(pathname) && !people && !rules && !permissions && !settings} />}
        {base && <NavLink {...link} to={`${base}/people`} label="People" icon={UsersThree} active={people} />}
        {base && <NavLink {...link} to={`${base}/rules`} label="Rules" icon={ListChecks} active={rules} />}
        {base && <NavLink {...link} to={`${base}/permissions`} label="Permissions" icon={ShieldCheck} active={permissions} />}
        {base && <NavLink {...link} to={`${base}/settings`} label="Settings" icon={GearSix} active={settings} />}
      </SidebarMenu>
    </Panel>
  )
}
