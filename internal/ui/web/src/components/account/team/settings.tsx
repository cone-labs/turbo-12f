import { LockSimple, Trash } from "@phosphor-icons/react"
import { useState, type FormEvent } from "react"
import { useNavigate } from "react-router"

import { api } from "@/api/client"
import type { TeamPage } from "@/api/types"
import { PictureEditor } from "@/components/account/avatar-editor"
import { TeamIcon } from "@/components/avatar"
import { Confirm } from "@/components/confirm"
import { Alert, AlertDescription } from "@/components/cone-labs/alert"
import { Button } from "@/components/cone-labs/button"
import { Input } from "@/components/cone-labs/input"
import { Label } from "@/components/cone-labs/label"
import { toast } from "@/components/cone-labs/sonner"
import { Switch } from "@/components/cone-labs/switch"
import { Tile } from "@/components/ui-kit"
import { formatAgo, formatTime } from "@/lib/format"
import { fetchHome } from "@/lib/home"
import { refreshProjects } from "@/lib/projects"
import { roleLabel } from "@/lib/roles"
import { useApp } from "@/lib/store"
import { Tip } from "@/components/cone-labs/tooltip"

export function TeamSettings({ d, syncAfterMutation }: { d: TeamPage; syncAfterMutation: () => Promise<void> }) {
  const navigate = useNavigate()
  const setActiveTeam = useApp((s) => s.setActiveTeam)
  const [name, setName] = useState(d.name)
  const [description, setDescription] = useState(d.description ?? "")
  const initialAutoResolve = d.autoResolveTechnical ?? true
  const [autoResolve, setAutoResolve] = useState(initialAutoResolve)
  const [saving, setSaving] = useState(false)
  const [deleting, setDeleting] = useState(false)

  const dirty = name.trim() !== d.name || description.trim() !== (d.description ?? "") || autoResolve !== initialAutoResolve

  const save = async (e: FormEvent) => {
    e.preventDefault()
    if (!name.trim()) return
    setSaving(true)
    try {
      const res = await api.post<{ notice?: string }>(`/api/t/${encodeURIComponent(d.slug)}`, {
        name: name.trim(),
        description: description.trim(),
        auto_resolve_technical: autoResolve ? "true" : "false",
      })
      toast.success(res.notice ?? "Saved team settings.")
      await syncAfterMutation()
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Could not save team settings.")
    } finally {
      setSaving(false)
    }
  }

  const deleteTeam = async (): Promise<boolean> => {
    setDeleting(true)
    try {
      const res = await api.post<{ notice?: string }>(`/api/t/${encodeURIComponent(d.slug)}/delete`, {})
      toast.success(res.notice ?? "Deleted team.")
      setActiveTeam(null)
      await Promise.all([fetchHome().catch(() => undefined), refreshProjects()])
      navigate("/teams", { replace: true })
      return true
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Could not delete team.")
      return false
    } finally {
      setDeleting(false)
    }
  }

  return (
    <div className="grid min-w-0 gap-6">
      {!d.canManage && (
        <Alert>
          <LockSimple aria-hidden />
          <AlertDescription>
            Your role is <span className="font-medium">{roleLabel(d.role)}</span>. Only team admins can edit team settings or delete this team.
          </AlertDescription>
        </Alert>
      )}

      <Tile id="team-general" title="General">
        {d.canManage ? (
          <form onSubmit={(e) => void save(e)} className="grid gap-5">
            <div className="grid gap-5 @2xl/main:grid-cols-[auto_minmax(0,1fr)] @2xl/main:items-start">
              <div className="flex items-center gap-3 @2xl/main:flex-col @2xl/main:items-center @2xl/main:gap-2">
                <TeamIcon icon={d.icon} name={name || d.name} className="size-14 text-lg" />
                <PictureEditor
                  path={`/api/t/${encodeURIComponent(d.slug)}/icon`}
                  current={d.icon}
                  label={name || d.name}
                  square
                  noun="icon"
                  onSaved={() => void syncAfterMutation()}
                />
              </div>
              <div className="grid min-w-0 gap-4 @3xl/main:grid-cols-2">
                <div className="grid min-w-0 gap-1.5">
                  <Label htmlFor="team-edit-name">Team name</Label>
                  <Input
                    id="team-edit-name"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    disabled={saving || deleting}
                    required
                    maxLength={60}
                  />
                </div>
                <div className="grid min-w-0 gap-1.5">
                  <Label htmlFor="team-edit-desc">Description</Label>
                  <Input
                    id="team-edit-desc"
                    value={description}
                    onChange={(e) => setDescription(e.target.value)}
                    disabled={saving || deleting}
                    placeholder="What the team builds"
                  />
                </div>
              </div>
            </div>
            <div className="flex items-start justify-between gap-4 border-t pt-4">
              <div className="grid min-w-0 gap-1">
                <Label htmlFor="team-auto-resolve">Auto-resolve technical questions</Label>
                <p id="team-auto-resolve-help" className="text-muted-foreground max-w-[68ch] text-xs text-pretty">
                  When on, the factory resolves non-trivial technical questions on its own while running instead of pausing for an answer. Unrecoverable errors still pause, and individual projects can override this setting.
                </p>
              </div>
              <Switch
                id="team-auto-resolve"
                aria-describedby="team-auto-resolve-help"
                checked={autoResolve}
                onCheckedChange={(checked) => setAutoResolve(Boolean(checked))}
                disabled={saving || deleting}
              />
            </div>
            <div className="flex flex-wrap items-center justify-between gap-3 border-t pt-4">
              <div className="text-muted-foreground flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
                <span className="font-mono">/t/{d.slug}</span>
                <Tip label={formatTime(d.created)}>
                  <span tabIndex={0} className="rounded outline-none">
                    Created {formatAgo(d.created)}
                    {d.createdBy ? ` by ${d.createdBy}` : ""}
                  </span>
                </Tip>
              </div>
              <Button type="submit" disabled={saving || deleting || !name.trim() || !dirty} aria-busy={saving || undefined}>
                {saving ? "Saving…" : "Save changes"}
              </Button>
            </div>
          </form>
        ) : (
          <div className="grid gap-5 @2xl/main:grid-cols-[auto_minmax(0,1fr)] @2xl/main:items-start">
            <TeamIcon icon={d.icon} name={d.name} className="size-12 text-base" />
            <dl className="grid min-w-0 gap-4 text-sm @2xl/main:grid-cols-2">
              <div className="min-w-0">
                <dt className="text-muted-foreground text-xs">Team name</dt>
                <dd className="mt-0.5 font-medium">{d.name}</dd>
              </div>
              <div className="min-w-0">
                <dt className="text-muted-foreground text-xs">Description</dt>
                <dd className="mt-0.5 text-pretty">{d.description || "–"}</dd>
              </div>
              <div className="min-w-0">
                <dt className="text-muted-foreground text-xs">Address</dt>
                <dd className="text-muted-foreground mt-0.5 font-mono text-xs">/t/{d.slug}</dd>
              </div>
              <div className="min-w-0">
                <dt className="text-muted-foreground text-xs">Auto-resolve technical questions</dt>
                <dd className="mt-0.5 text-sm">{initialAutoResolve ? "On" : "Off"}</dd>
              </div>
              <div className="min-w-0">
                <dt className="text-muted-foreground text-xs">Created</dt>
                <dd className="text-muted-foreground mt-0.5 text-xs">
                  <Tip label={formatTime(d.created)}>
                    <span tabIndex={0} className="rounded outline-none">
                      {formatAgo(d.created)}
                      {d.createdBy ? ` by ${d.createdBy}` : ""}
                    </span>
                  </Tip>
                </dd>
              </div>
            </dl>
          </div>
        )}
      </Tile>

      {d.canManage && (
        <Tile id="team-danger" title="Danger zone">
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div className="min-w-0">
              <p className="text-sm font-medium">Delete team</p>
              <p className="text-muted-foreground text-xs text-pretty">
                Projects inside this team become unassigned, but their repositories and conversations are not deleted.
              </p>
            </div>
            <Confirm
              trigger={
                <Button type="button" variant="outline" className="text-danger shrink-0" disabled={saving || deleting}>
                  <Trash aria-hidden /> Delete team
                </Button>
              }
              title={`Delete team ${d.name}?`}
              description="Projects inside this team become unassigned, but their repositories and conversations are not deleted."
              confirmLabel="Delete team"
              disabled={saving || deleting}
              destructive
              onConfirm={deleteTeam}
            />
          </div>
        </Tile>
      )}
    </div>
  )
}
