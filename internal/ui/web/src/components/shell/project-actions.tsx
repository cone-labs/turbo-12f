import { Archive, Trash } from "@phosphor-icons/react"
import { useState } from "react"

import { Confirm } from "@/components/confirm"
import { Tip } from "@/components/cone-labs/tooltip"
import { toast } from "@/components/cone-labs/sonner"
import { DeleteProjectDialog, setProjectArchived } from "@/components/project-settings/danger-zone"
import { DeleteDialog } from "@/components/shell/conversation-dialogs"
import { focusRing } from "@/components/shell/nav-rows"
import { useProjectRole } from "@/components/shell/project-role"
import type { Scope } from "@/components/shell/sidebar-model"
import type { ConversationActions } from "@/lib/conversation-actions"
import { cn } from "@/lib/utils"

export type RowPerms = { archive: boolean; remove: boolean }

/** What this person may do to a sidebar project row: admins act on projects, the owner on their own draft. */
export function useRowPerms(entry: Scope, actions?: ConversationActions): RowPerms {
  const admin = useProjectRole(entry.kind === "project" ? entry.name : "") === "admin"
  if (entry.kind === "draft") return { archive: Boolean(actions), remove: Boolean(actions) && entry.conv.canDelete }
  return { archive: admin, remove: admin }
}

/** Fades out whatever the row's actions take the place of, while the pointer or keyboard focus is on the row. */
export const hideOnRowAction = "group-hover/project-row:opacity-0 group-has-focus-visible/project-row:opacity-0"

const button = cn(
  "text-muted-foreground grid min-h-6 min-w-6 place-items-center rounded-md transition-colors pointer-coarse:min-h-10 pointer-coarse:min-w-10",
  focusRing,
)
const archiveButton = cn(button, "hover:bg-sidebar-border hover:text-foreground")
const deleteButton = cn(button, "hover:bg-destructive/15 hover:text-destructive")

export function ProjectRowActions({ entry, perms, actions }: { entry: Scope; perms: RowPerms; actions?: ConversationActions }) {
  const [confirmDelete, setConfirmDelete] = useState(false)
  const name = entry.name
  const draft = entry.kind === "draft"
  const archiveLabel = `Archive ${name}`
  const archiveIcon = <Archive className="size-3.5" aria-hidden />
  return (
    <>
      <div
        className={cn(
          "pointer-events-none absolute inset-e-1.5 top-1/2 flex -translate-y-1/2 items-center gap-0.5 bg-linear-to-l from-sidebar-accent from-75% to-transparent ps-3 opacity-0 transition-opacity spring-effects-fast",
          "group-hover/project-row:pointer-events-auto group-hover/project-row:opacity-100 group-has-focus-visible/project-row:pointer-events-auto group-has-focus-visible/project-row:opacity-100",
        )}
      >
        {perms.archive &&
          (draft ? (
            <Tip label="Archive">
              <button type="button" aria-label={archiveLabel} onClick={() => void actions?.archive(entry.conv.id, true)} className={archiveButton}>
                {archiveIcon}
              </button>
            </Tip>
          ) : (
            <Confirm
              trigger={
                <button type="button" aria-label={archiveLabel} className={archiveButton}>
                  {archiveIcon}
                </button>
              }
              triggerTip="Archive"
              title={`Archive ${name}?`}
              description="It disappears from your active sidebar and project picker until restored. No conversations or repository files are deleted."
              confirmLabel="Archive project"
              onConfirm={async () => {
                try {
                  toast.success(await setProjectArchived(name, true))
                  return true
                } catch (err) {
                  toast.error(err instanceof Error ? err.message : "Could not archive the project.")
                  return false
                }
              }}
            />
          ))}
        {perms.remove && (
          <Tip label="Delete">
            <button type="button" aria-label={`Delete ${name}`} onClick={() => setConfirmDelete(true)} className={deleteButton}>
              <Trash className="size-3.5" aria-hidden />
            </button>
          </Tip>
        )}
      </div>
      {confirmDelete &&
        (entry.kind === "draft" ? (
          actions && <DeleteDialog id={entry.conv.id} title={name} project="" onClose={() => setConfirmDelete(false)} actions={actions} />
        ) : (
          <DeleteProjectDialog project={name} open onOpenChange={(open) => !open && setConfirmDelete(false)} />
        ))}
    </>
  )
}
