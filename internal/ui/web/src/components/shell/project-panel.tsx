import { Archive, ArrowCounterClockwise, CaretRight, ChatsCircle, Trash } from "@phosphor-icons/react"
import { useState } from "react"
import { Link } from "react-router"

import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/cone-labs/collapsible"
import { SidebarMenu } from "@/components/cone-labs/sidebar"
import { EmptyState } from "@/components/empty-state"
import { DeleteDialog } from "@/components/shell/conversation-dialogs"
import { ConversationNode } from "@/components/shell/conversation-node"
import { BackHeader, DrillRow, NavLink, Panel, focusRing } from "@/components/shell/nav-rows"
import type { Scope } from "@/components/shell/sidebar-model"
import type { ConversationActions } from "@/lib/conversation-actions"
import { useLanding } from "@/lib/landing"
import { projectLinks, projectPath, projectSettingsLink, projectSettingsLinks } from "@/lib/request-tabs"
import { plainTitle } from "@/lib/text"
import { cn } from "@/lib/utils"
import { Tip } from "@/components/cone-labs/tooltip"

const SHOWN = 8

type Shared = { pathname: string; collapsed: boolean; onNavigate: () => void }

const CLIENT_PAGES = new Set(["", "board", "deployments"])

const NOT_YET = "Available once the project is confirmed"

export function ProjectRoot({ entry, pathname, collapsed, client, actions, onNavigate, onOpenConversations, onOpenSettings }: Shared & { entry: Scope; client: boolean; actions?: ConversationActions; onOpenConversations: () => void; onOpenSettings: () => void }) {
  const [confirmDelete, setConfirmDelete] = useState(false)
  const draft = entry.kind === "draft"
  const base = projectPath(entry.name)
  const inConversation = entry.convs.some((c) => pathname.startsWith(`/c/${c.id}`))
  const settings = projectPath(entry.name, "settings")
  const inSettings = !draft && (pathname === settings || pathname.startsWith(`${settings}/`))
  const [overview, ...rest] = (client ? projectLinks.filter((l) => CLIENT_PAGES.has(l.path)) : projectLinks).filter((l) => l !== projectSettingsLink)
  const row = (l: (typeof projectLinks)[number]) => {
    const to = projectPath(entry.name, l.path)
    const active = !draft && (l.path ? pathname === to || pathname.startsWith(`${to}/`) : pathname === base || pathname === `${base}/`)
    return <NavLink key={l.label} to={to} label={l.label} icon={l.icon} active={active} collapsed={collapsed} onNavigate={onNavigate} unavailable={draft ? NOT_YET : undefined} />
  }
  return (
    <>
      <SidebarMenu className="gap-0.5 px-2 pt-2 group-data-[collapsible=icon]:px-1.5">
        {overview && row(overview)}
        <DrillRow label="Conversations" icon={ChatsCircle} active={inConversation} collapsed={collapsed} needs={entry.needs} onOpen={onOpenConversations} />
        {rest.map(row)}
        {!client &&
          (draft ? (
            row(projectSettingsLink)
          ) : (
            <DrillRow label={projectSettingsLink.label} icon={projectSettingsLink.icon} active={inSettings} collapsed={collapsed} onOpen={onOpenSettings} />
          ))}
        {draft && !collapsed && actions && (
          <li className="mt-2 flex flex-col gap-0.5 border-t pt-2">
            <button
              type="button"
              onClick={() => void actions.archive(entry.conv.id, true)}
              className={cn("text-muted-foreground hover:bg-sidebar-accent hover:text-foreground flex min-h-8 w-full items-center gap-2.5 rounded-lg px-2.5 py-1.5 text-start text-sm font-medium transition-colors", focusRing)}
            >
              <Archive className="size-4 shrink-0" aria-hidden />
              <span>Archive draft project</span>
            </button>
            {entry.conv.canDelete && (
              <button
                type="button"
                onClick={() => setConfirmDelete(true)}
                className={cn(
                  "text-destructive hover:bg-destructive/10 flex min-h-8 w-full items-center gap-2.5 rounded-lg px-2.5 py-1.5 text-start text-sm font-medium transition-colors",
                  focusRing,
                )}
              >
                <Trash className="size-4 shrink-0" aria-hidden />
                <span>Delete draft project</span>
              </button>
            )}
          </li>
        )}
      </SidebarMenu>
      {draft && confirmDelete && actions && (
        <DeleteDialog id={entry.conv.id} title={entry.name} project="" onClose={() => setConfirmDelete(false)} actions={actions} />
      )}
    </>
  )
}

export function ProjectSettingsPanel({ entry, isAdmin = false, pathname, onBack, onNavigate }: Omit<Shared, "collapsed"> & { entry: Scope; isAdmin?: boolean; onBack: () => void }) {
  return (
    <Panel label="Project settings">
      <BackHeader title="Settings" name="Settings" onBack={onBack} />
      <SidebarMenu className="gap-0.5">
        {projectSettingsLinks
          .filter((l) => isAdmin || !l.adminOnly)
          .map((l) => {
            const to = projectPath(entry.name, l.path)
            return <NavLink key={l.path} collapsed={false} to={to} label={l.label} icon={l.icon} active={pathname === to} onNavigate={onNavigate} />
          })}
      </SidebarMenu>
    </Panel>
  )
}

function ArchivedList({ entry, actions, onNavigate }: { entry: Scope; actions: ConversationActions; onNavigate: () => void }) {
  const [open, setOpen] = useState(false)
  const landing = useLanding()
  if (entry.archived.length === 0) return null
  return (
    <Collapsible render={<li className="mt-1" />} open={open} onOpenChange={setOpen}>
      <CollapsibleTrigger
        className={cn("text-muted-foreground hover:bg-sidebar-accent hover:text-foreground flex min-h-8 w-full items-center gap-2.5 rounded-lg px-2.5 text-start text-xs transition-colors", focusRing)}
      >
        <Archive className="size-4 shrink-0" aria-hidden />
        <span className="flex-1">Archived ({entry.archived.length})</span>
        <CaretRight className={cn("size-3.5 transition-transform spring-spatial-fast", open && "rotate-90")} aria-hidden />
      </CollapsibleTrigger>
      <CollapsibleContent className="-my-1 py-1">
        <ul className="mt-px flex flex-col gap-px ps-2">
          {entry.archived.map((r) => (
            <li key={r.id} className="flex items-center gap-1">
              <Link to={landing(r.id)} onClick={onNavigate} className={cn("text-muted-foreground hover:text-foreground min-w-0 flex-1 truncate rounded-lg px-2.5 py-1.5 text-xs", focusRing)}>
                {plainTitle(r.title)}
              </Link>
              <Tip label="Restore">
                <button
                  type="button"
                  aria-label={`Restore ${plainTitle(r.title)}`}
                  onClick={() => void actions.archive(r.id, false)}
                  className={cn("text-muted-foreground hover:bg-sidebar-accent hover:text-foreground grid size-7 shrink-0 place-items-center rounded-md", focusRing)}
                >
                  <ArrowCounterClockwise className="size-3.5" aria-hidden />
                </button>
              </Tip>
            </li>
          ))}
        </ul>
      </CollapsibleContent>
    </Collapsible>
  )
}

export function ConversationsPanel({ entry, pathname, actions, onBack, onNavigate }: Omit<Shared, "collapsed"> & { entry: Scope; actions: ConversationActions; onBack: () => void }) {
  const [showAll, setShowAll] = useState(false)
  const current = entry.convs.find((c) => pathname === `/c/${c.id}` || pathname.startsWith(`/c/${c.id}/`))
  const listed = showAll ? entry.convs : entry.convs.filter((c, i) => i < SHOWN || c.id === current?.id)
  const hidden = entry.convs.length - listed.length
  return (
    <Panel label="Conversations">
      <BackHeader title="Conversations" name="Conversations" onBack={onBack} />
      <ul className="flex flex-col gap-px">
        {entry.convs.length === 0 && (
          <li>
            <EmptyState variant="inline" icon={ChatsCircle} title="No conversations yet" className="px-2.5 text-xs" />
          </li>
        )}
        {listed.map((c) => (
          <ConversationNode key={c.id} conv={c} project={entry.kind === "draft" ? "" : entry.name} current={c.id === current?.id} pathname={pathname} actions={actions} onNavigate={onNavigate} />
        ))}
        {hidden > 0 && (
          <li>
            <button type="button" onClick={() => setShowAll(true)} className={cn("text-muted-foreground hover:bg-sidebar-accent hover:text-foreground min-h-8 w-full rounded-lg px-2.5 text-start text-xs transition-colors", focusRing)}>
              Show {hidden} more
            </button>
          </li>
        )}
        <ArchivedList entry={entry} actions={actions} onNavigate={onNavigate} />
      </ul>
    </Panel>
  )
}
