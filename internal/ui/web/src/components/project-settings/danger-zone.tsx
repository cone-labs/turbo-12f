import { Archive, Trash } from "@phosphor-icons/react"
import { useState, type FormEvent, type ReactNode } from "react"
import { useNavigate } from "react-router"

import { api } from "@/api/client"
import { Confirm } from "@/components/confirm"
import { Button } from "@/components/cone-labs/button"
import { Dialog, DialogClose, DialogDescription, DialogFooter, DialogHeader, DialogPopup, DialogTitle } from "@/components/cone-labs/dialog"
import { Input } from "@/components/cone-labs/input"
import { Label } from "@/components/cone-labs/label"
import { toast } from "@/components/cone-labs/sonner"
import { fetchHome } from "@/lib/home"
import { refreshProjects } from "@/lib/projects"
import { projectApi } from "@/pages/project/shared"

export function DeleteProjectDialog({ project, open, onOpenChange }: { project: string; open: boolean; onOpenChange: (open: boolean) => void }) {
  const navigate = useNavigate()
  const [confirmName, setConfirmName] = useState("")
  const [deleteConversations, setDeleteConversations] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState("")
  const errorId = "delete-confirm-error"

  const handleOpen = (next: boolean) => {
    onOpenChange(next)
    if (!next) {
      setConfirmName("")
      setDeleteConversations(false)
      setError("")
    }
  }

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    if (confirmName.trim() !== project) {
      setError(`Type "${project}" to confirm deletion.`)
      return
    }
    setBusy(true)
    setError("")
    try {
      const res = await api.post<{ ok: boolean; notice: string }>(`${projectApi(project)}/delete`, {
        confirmName: confirmName.trim(),
        deleteConversations: deleteConversations ? "1" : "0",
      })
      toast.success(res.notice)
      await Promise.all([fetchHome().catch(() => undefined), refreshProjects()])
      handleOpen(false)
      navigate("/", { replace: true })
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not delete project.")
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleOpen}>
      <DialogPopup containerClassName="gap-5 pb-0">
        <form onSubmit={(e) => void submit(e)} className="grid gap-4">
          <DialogHeader>
            <DialogTitle className="text-danger">Delete {project}</DialogTitle>
            <DialogDescription>
              This disconnects the project from the factory, removes its team access, Observer watches and environment variables, and deletes the local clone inside the factory home. Remote GitHub
              repositories are never deleted.
            </DialogDescription>
          </DialogHeader>
          <div className="grid gap-1.5">
            <Label htmlFor="delete-confirm-name">
              Type <span className="font-mono font-semibold">{project}</span> to confirm
            </Label>
            <Input
              id="delete-confirm-name"
              value={confirmName}
              onChange={(e) => {
                setConfirmName(e.target.value)
                setError("")
              }}
              placeholder={project}
              autoComplete="off"
              aria-invalid={Boolean(error) || undefined}
              aria-describedby={error ? errorId : undefined}
              className="font-mono text-sm"
            />
          </div>
          <div className="flex items-start gap-2 text-sm">
            <input
              id="delete-confirm-conversations"
              type="checkbox"
              checked={deleteConversations}
              onChange={(e) => setDeleteConversations(e.target.checked)}
              className="mt-0.5 size-4 rounded"
            />
            <Label htmlFor="delete-confirm-conversations" className="font-normal leading-snug">
              Also permanently delete all conversations and run history for this project
            </Label>
          </div>
          {error && (
            <p id={errorId} role="alert" className="text-danger text-xs">
              {error}
            </p>
          )}
          <DialogFooter>
            <DialogClose render={<Button type="button" variant="outline" />}>Cancel</DialogClose>
            <Button type="submit" variant="destructive" aria-busy={busy || undefined} disabled={busy || confirmName.trim() !== project}>
              {busy ? "Deleting…" : "Delete project"}
            </Button>
          </DialogFooter>
        </form>
      </DialogPopup>
    </Dialog>
  )
}

function DangerRow({ title, detail, action }: { title: string; detail: ReactNode; action: ReactNode }) {
  return (
    <li className="flex flex-wrap items-center justify-between gap-x-8 gap-y-3 py-4">
      <div className="min-w-0 flex-1 basis-72">
        <h3 className="text-sm font-medium">{title}</h3>
        <p className="text-muted-foreground mt-0.5 text-sm text-pretty">{detail}</p>
      </div>
      <div className="shrink-0">{action}</div>
    </li>
  )
}

export async function setProjectArchived(project: string, archived: boolean): Promise<string> {
  const res = await api.post<{ ok: boolean; archived: boolean; notice: string }>(`${projectApi(project)}/archive`, { archived: archived ? "1" : "0" })
  await Promise.all([fetchHome().catch(() => undefined), refreshProjects()])
  return res.notice
}

export function DangerZone({ project, archived, archivedAt, onChanged }: { project: string; archived: boolean; archivedAt?: string; onChanged: () => void }) {
  const [archiving, setArchiving] = useState(false)
  const [deleteOpen, setDeleteOpen] = useState(false)

  const toggleArchive = async (next: boolean) => {
    setArchiving(true)
    try {
      toast.success(await setProjectArchived(project, next))
      onChanged()
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Could not update archive status.")
    } finally {
      setArchiving(false)
    }
  }

  return (
    <>
      <section aria-label="Danger zone" className="bg-card border-danger/40 relative overflow-hidden rounded-xl border px-4 ps-5 shadow-xs">
        <span className="kerb-danger absolute inset-y-0 inset-s-0 w-1" aria-hidden />
        <ul className="divide-y">
          <DangerRow
            title={archived ? "Restore" : "Archive"}
            detail={
              archived
                ? `Put it back in the sidebar and project picker so people can open new conversations again.${archivedAt ? ` Archived ${archivedAt}.` : ""}`
                : "Hide it from the sidebar and project picker. Conversations and repository files stay, and you can restore it any time."
            }
            action={
              archived ? (
                <Button type="button" variant="outline" aria-busy={archiving || undefined} disabled={archiving} onClick={() => void toggleArchive(false)}>
                  <Archive aria-hidden /> {archiving ? "Restoring…" : "Restore project"}
                </Button>
              ) : (
                <Confirm
                  trigger={
                    <Button type="button" variant="outline" aria-busy={archiving || undefined} disabled={archiving}>
                      <Archive aria-hidden /> Archive project
                    </Button>
                  }
                  title={`Archive ${project}?`}
                  description="It disappears from your active sidebar and project picker until restored. No conversations or repository files are deleted."
                  confirmLabel="Archive project"
                  onConfirm={async () => {
                    await toggleArchive(true)
                    return true
                  }}
                />
              )
            }
          />
          <DangerRow
            title="Delete"
            detail={
              <>
                Disconnects <span className="font-mono text-[0.8125rem]">{project}</span> from the factory and removes its team access, Observer targets, environment variables and local clone.
                Repositories on GitHub are not touched. This cannot be undone.
              </>
            }
            action={
              <Button type="button" variant="destructive" onClick={() => setDeleteOpen(true)}>
                <Trash aria-hidden /> Delete project
              </Button>
            }
          />
        </ul>
      </section>
      <DeleteProjectDialog project={project} open={deleteOpen} onOpenChange={setDeleteOpen} />
    </>
  )
}
