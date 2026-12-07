import { ArrowSquareOut, Bug, Eye, Hammer, SlidersHorizontal, Trash } from "@phosphor-icons/react"
import { useState, type ReactNode } from "react"
import { Link, useParams } from "react-router"

import type { SettingsPage } from "@/api/types"
import { BusyBanner, FailedBanner } from "@/components/banners"
import { Button, buttonVariants } from "@/components/cone-labs/button"
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia } from "@/components/cone-labs/empty"
import { Tip } from "@/components/cone-labs/tooltip"
import { Loaded, PageSkeleton } from "@/components/page"
import { ProjectPreferencesPanel } from "@/components/project-preferences"
import { RequestFrame } from "@/components/request-frame"
import { DeleteDialog } from "@/components/shell/conversation-dialogs"
import { CopyButton, Tile } from "@/components/ui-kit"
import { useConversationActions } from "@/lib/conversation-actions"
import { formatTime } from "@/lib/format"
import { conversationPath, type SettingsSection } from "@/lib/request-tabs"
import { useActions } from "@/lib/use-actions"
import { useRequestPage } from "@/lib/use-request"

function Fact({ label, children, copy }: { label: string; children: ReactNode; copy?: string }) {
  return (
    <div className="grid gap-0.5 py-3 @xl/main:grid-cols-[12rem_minmax(0,1fr)] @xl/main:gap-4">
      <dt className="text-muted-foreground text-sm">{label}</dt>
      <dd className="flex min-w-0 items-center gap-1.5 text-sm">
        <span className="min-w-0 [overflow-wrap:anywhere]">{children}</span>
        {copy && <CopyButton text={copy} label={`Copy ${label.toLowerCase()}`} />}
      </dd>
    </div>
  )
}

const mono = (text: string) => (text ? <span className="font-mono text-[0.8125rem]">{text}</span> : <span className="text-muted-foreground">None</span>)

function ActionRow({ title, children, action }: { title: string; children: ReactNode; action?: ReactNode }) {
  return (
    <li className="flex flex-wrap items-center justify-between gap-x-8 gap-y-3 py-4">
      <div className="min-w-0 flex-1 basis-72">
        <h3 className="text-sm font-medium">{title}</h3>
        <div className="text-muted-foreground mt-0.5 text-sm text-pretty">{children}</div>
      </div>
      {action && <div className="shrink-0">{action}</div>}
    </li>
  )
}

export function SettingsTab() {
  const { id, detailed, page } = useRequestPage<SettingsPage>("settings")
  const { section } = useParams()
  const active: SettingsSection = section === "actions" || section === "preferences" ? section : "general"
  const { pending, run } = useActions(page.refetch)
  const convActions = useConversationActions()
  const [confirmDelete, setConfirmDelete] = useState(false)

  return (
    <RequestFrame id={id} page={page}>
      <Loaded page={page} skeleton={<PageSkeleton rows={3} />}>
        {(d) => {
          const working = d.busy || d.building
          const buildReason = !d.bound
            ? "Available once the plan is confirmed."
            : working
              ? "The factory is already working on this."
              : !d.canBuild
                ? "Only a Developer or Admin of the team can start a build."
                : undefined
          const buildButton = (
            <Button
              focusableWhenDisabled
              aria-busy={pending || undefined}
              disabled={!d.canBuild || pending || working}
              onClick={() => void run(`/api/c/${id}/build`, {}, "The build has started.")}
            >
              <Hammer aria-hidden /> Build it
            </Button>
          )
          const previewReason = d.preview.other
            ? `The test site of ${d.preview.other} holds the port; it serves one project at a time.`
            : !d.bound
              ? "Available once the plan is confirmed."
              : !d.canPreview
                ? "You do not have permission to start the test site."
                : undefined
          const previewButton = (
            <Button
              variant="secondary"
              focusableWhenDisabled
              aria-busy={pending || undefined}
              disabled={!d.canPreview || pending}
              onClick={() => void run(`/api/c/${id}/preview`, {}, "The test site is starting.")}
            >
              <Eye aria-hidden /> Start the test site
            </Button>
          )
          return (
            <div className="min-w-0 space-y-6">
              {working && <BusyBanner>The factory is working on this. This page refreshes by itself.</BusyBanner>}
              <FailedBanner failed={d.failed} details={d.failedLines} />

              {active === "general" && (
                <>
                  <Tile
                    id="facts"
                    title="Conversation"
                    action={
                      d.project ? (
                        <Link to={`/p/${encodeURIComponent(d.project)}`} className={buttonVariants({ variant: "ghost", size: "sm" })}>
                          <ArrowSquareOut aria-hidden /> Open {d.project} workspace
                        </Link>
                      ) : undefined
                    }
                  >
                    <dl className="divide-y border-t">
                      <Fact label="Conversation id" copy={d.id}>
                        {mono(d.id)}
                      </Fact>
                      <Fact label="Project">{d.project ? mono(d.project) : mono("")}</Fact>
                      <Fact label="Opened by">{d.opener || <span className="text-muted-foreground">Unknown</span>}</Fact>
                      <Fact label="Created">{d.created > 0 ? formatTime(d.created) : <span className="text-muted-foreground">Unknown</span>}</Fact>
                      <Fact label="Repository" copy={d.repo || undefined}>
                        {mono(d.repo)}
                      </Fact>
                    </dl>
                  </Tile>

                  <Tile id="danger" title="Danger zone">
                    <ul className="divide-y border-t">
                      <ActionRow
                        title={d.project ? "Delete conversation" : "Delete draft project"}
                        action={(() => {
                          const canDelete = d.canDelete ?? d.canBuild
                          const deleteReason = working
                            ? "Stop the factory before deleting this conversation."
                            : d.delivered
                              ? "Released conversations cannot be deleted; archive them instead."
                              : !canDelete
                                ? "Only the opener, a Developer, or an Admin can delete this conversation."
                                : undefined
                          const btn = (
                            <Button
                              variant="destructive"
                              focusableWhenDisabled
                              disabled={Boolean(deleteReason)}
                              onClick={() => setConfirmDelete(true)}
                            >
                              <Trash aria-hidden /> {d.project ? "Delete conversation" : "Delete draft project"}
                            </Button>
                          )
                          return deleteReason ? <Tip label={deleteReason}>{btn}</Tip> : btn
                        })()}
                      >
                        {d.project
                          ? "Removes this conversation and everything the factory recorded for it. Released conversations cannot be deleted; archive them instead."
                          : "Removes this draft project and its conversation for good."}
                      </ActionRow>
                    </ul>
                  </Tile>

                  {confirmDelete && (
                    <DeleteDialog
                      id={d.id}
                      title={d.title || d.draftProject || d.id}
                      project={d.project || ""}
                      onClose={() => setConfirmDelete(false)}
                      actions={convActions}
                    />
                  )}
                </>
              )}

              {active === "actions" && (
                <Tile id="actions" title="Actions">
                  <ul className="divide-y border-t">
                    <ActionRow title="Build" action={buildReason && !pending ? <Tip label={buildReason}>{buildButton}</Tip> : buildButton}>
                      {buildReason ?? "Runs the whole build again from the plan."}
                    </ActionRow>
                    <ActionRow
                      title="Test site"
                      action={
                        d.preview.running ? (
                          <a href={d.preview.url} target="_blank" rel="noopener noreferrer" className={buttonVariants({ variant: "secondary" })}>
                            <ArrowSquareOut aria-hidden /> Open the test site
                          </a>
                        ) : previewReason && !pending ? (
                          <Tip label={previewReason}>{previewButton}</Tip>
                        ) : (
                          previewButton
                        )
                      }
                    >
                      {d.preview.running ? (
                        <span className="font-mono text-[0.8125rem] [overflow-wrap:anywhere]">{d.preview.url}</span>
                      ) : d.preview.other ? (
                        `The test site of ${d.preview.other} holds the port; it serves one project at a time.`
                      ) : !d.bound ? (
                        "Available once the plan is confirmed."
                      ) : d.preview.failed ? (
                        `The last test site did not start: ${d.preview.failed}`
                      ) : (
                        "Starts the project on this machine so you can try it."
                      )}
                    </ActionRow>
                    <ActionRow
                      title="Testers"
                      action={
                        <Link to={conversationPath(id, "signoff?section=bugbash", detailed)} className={buttonVariants({ variant: "outline", size: "sm" })}>
                          <Bug aria-hidden /> Open bug bash
                        </Link>
                      }
                    >
                      {d.testers.length > 0 ? `${d.testers.length} invited` : "None yet"}
                    </ActionRow>
                  </ul>
                </Tile>
              )}

              {active === "preferences" &&
                (d.project ? (
                  <div className="space-y-4">
                    <div className="flex justify-end">
                      <Link
                        to={`/p/${encodeURIComponent(d.project)}/settings/preferences${detailed ? "?view=detailed" : ""}`}
                        className={buttonVariants({ variant: "ghost", size: "sm" })}
                      >
                        <ArrowSquareOut aria-hidden /> Open full page
                      </Link>
                    </div>
                    <ProjectPreferencesPanel key={d.project} project={d.project} detailed={detailed} embedded />
                  </div>
                ) : (
                  <Tile id="preferences" title="Preferences">
                    <Empty className="border-t py-6">
                      <EmptyHeader>
                        <EmptyMedia variant="icon">
                          <SlidersHorizontal />
                        </EmptyMedia>
                        <EmptyDescription>Project preferences appear here once this conversation is bound to a project.</EmptyDescription>
                      </EmptyHeader>
                    </Empty>
                  </Tile>
                ))}
            </div>
          )
        }}
      </Loaded>
    </RequestFrame>
  )
}
