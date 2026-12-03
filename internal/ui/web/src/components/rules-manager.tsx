import { ListChecks, PencilSimple, Plus, Trash } from "@phosphor-icons/react"
import { useState } from "react"
import { Link } from "react-router"

import { ApiError, api } from "@/api/client"
import type { RuleSeverity, ScopedRule } from "@/api/types"
import { Alert, AlertDescription } from "@/components/optics/alert"
import { Badge } from "@/components/optics/badge"
import { Button } from "@/components/optics/button"
import { Empty, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/optics/empty"
import { Input } from "@/components/optics/input"
import { Label } from "@/components/optics/label"
import { Switch } from "@/components/optics/switch"
import { Textarea } from "@/components/optics/textarea"
import { Tile } from "@/components/ui-kit"
import { cn } from "@/lib/utils"

function severityBadge(severity: RuleSeverity) {
  return (
    <Badge variant={severity === "blocking" ? "destructive" : "secondary"} className="font-mono text-[0.6875rem] uppercase">
      {severity}
    </Badge>
  )
}

function errorMessage(err: unknown): string {
  if (err instanceof ApiError) return err.message
  if (err instanceof Error && err.message) return err.message
  return "Could not save rule. Try again."
}

type RuleFormProps = {
  idPrefix: string
  initialTitle?: string
  initialDescription?: string
  initialSeverity?: RuleSeverity
  submitLabel: string
  busy: boolean
  onSubmit: (values: { title: string; description: string; severity: RuleSeverity }) => Promise<void>
  onCancel: () => void
}

function RuleForm({
  idPrefix,
  initialTitle = "",
  initialDescription = "",
  initialSeverity = "advisory",
  submitLabel,
  busy,
  onSubmit,
  onCancel,
}: RuleFormProps) {
  const [title, setTitle] = useState(initialTitle)
  const [description, setDescription] = useState(initialDescription)
  const [severity, setSeverity] = useState<RuleSeverity>(initialSeverity)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    await onSubmit({ title: title.trim(), description: description.trim(), severity })
  }

  return (
    <form onSubmit={handleSubmit} className="bg-muted/30 space-y-3 rounded-lg border p-3.5">
      <div className="grid gap-3 @2xl/main:grid-cols-[minmax(0,1fr)_11rem]">
        <div className="space-y-1.5">
          <Label htmlFor={`${idPrefix}-title`}>Title</Label>
          <Input
            id={`${idPrefix}-title`}
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            placeholder="e.g. No raw SQL queries"
            disabled={busy}
            required
          />
        </div>
        <div className="space-y-1.5">
          <Label htmlFor={`${idPrefix}-severity`}>Severity</Label>
          <select
            id={`${idPrefix}-severity`}
            value={severity}
            onChange={(e) => setSeverity(e.target.value as RuleSeverity)}
            disabled={busy}
            className="border-input bg-background ring-offset-background focus-visible:ring-ring flex h-9 w-full rounded-md border px-2.5 text-sm focus-visible:ring-2 focus-visible:outline-none"
          >
            <option value="advisory">Advisory</option>
            <option value="blocking">Blocking</option>
          </select>
        </div>
      </div>
      <div className="space-y-1.5">
        <Label htmlFor={`${idPrefix}-description`}>Description</Label>
        <Textarea
          id={`${idPrefix}-description`}
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          placeholder="Describe what the factory and team should follow."
          rows={3}
          disabled={busy}
          required
        />
      </div>
      <div className="flex flex-wrap items-center justify-end gap-2">
        <Button type="button" variant="outline" size="sm" onClick={onCancel} disabled={busy}>
          Cancel
        </Button>
        <Button type="submit" size="sm" disabled={busy || !title.trim() || !description.trim()}>
          {busy ? "Saving…" : submitLabel}
        </Button>
      </div>
    </form>
  )
}

export type RulesManagerProps = {
  id: string
  title: string
  basePath: string
  rules: ScopedRule[]
  canManage: boolean
  readOnlyNote: string
  emptyLabel?: string
  onChanged?: () => void
}

export function RulesManager({
  id,
  title,
  basePath,
  rules: initialRules,
  canManage,
  readOnlyNote,
  emptyLabel = "No rules yet",
  onChanged,
}: RulesManagerProps) {
  const [override, setOverride] = useState<{ base: ScopedRule[]; rules: ScopedRule[] } | null>(null)
  const rules = override && override.base === initialRules ? override.rules : initialRules
  const updateRules = (fn: (prev: ScopedRule[]) => ScopedRule[]) => {
    setOverride((prev) => ({ base: initialRules, rules: fn(prev && prev.base === initialRules ? prev.rules : initialRules) }))
  }
  const [adding, setAdding] = useState(false)
  const [editingId, setEditingId] = useState<string | null>(null)
  const [confirmDeleteId, setConfirmDeleteId] = useState<string | null>(null)
  const [busyId, setBusyId] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)

  const handleCreate = async (values: { title: string; description: string; severity: RuleSeverity }) => {
    setError(null)
    setBusyId("create")
    try {
      const created = await api.postJson<ScopedRule>(basePath, values)
      updateRules((prev) => [...prev, created])
      setAdding(false)
      onChanged?.()
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setBusyId(null)
    }
  }

  const handleEdit = async (ruleId: string, values: { title: string; description: string; severity: RuleSeverity }) => {
    setError(null)
    setBusyId(ruleId)
    try {
      const updated = await api.patch<ScopedRule>(`${basePath}/${encodeURIComponent(ruleId)}`, values)
      updateRules((prev) => prev.map((r) => (r.id === ruleId ? updated : r)))
      setEditingId(null)
      onChanged?.()
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setBusyId(null)
    }
  }

  const handleToggle = async (rule: ScopedRule, next: boolean) => {
    setError(null)
    setBusyId(rule.id)
    try {
      const updated = await api.patch<ScopedRule>(`${basePath}/${encodeURIComponent(rule.id)}`, { enabled: next })
      updateRules((prev) => prev.map((r) => (r.id === rule.id ? updated : r)))
      onChanged?.()
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setBusyId(null)
    }
  }

  const handleDelete = async (ruleId: string) => {
    setError(null)
    setBusyId(ruleId)
    try {
      await api.del(`${basePath}/${encodeURIComponent(ruleId)}`)
      updateRules((prev) => prev.filter((r) => r.id !== ruleId))
      setConfirmDeleteId(null)
      if (editingId === ruleId) setEditingId(null)
      onChanged?.()
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setBusyId(null)
    }
  }

  return (
    <Tile
      id={id}
      title={title}
      meta={rules.length > 0 ? `${rules.length}` : undefined}
      action={
        canManage && !adding ? (
          <Button type="button" size="sm" onClick={() => { setError(null); setAdding(true) }}>
            <Plus aria-hidden className="size-4" />
            Add rule
          </Button>
        ) : undefined
      }
    >
      <div className="space-y-4">
        {!canManage && <p className="text-muted-foreground text-sm">{readOnlyNote}</p>}

        {error && (
          <Alert variant="destructive" role="alert">
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}

        {canManage && adding && (
          <RuleForm
            idPrefix={`${id}-new`}
            submitLabel="Create rule"
            busy={busyId === "create"}
            onSubmit={handleCreate}
            onCancel={() => { setAdding(false); setError(null) }}
          />
        )}

        {rules.length === 0 ? (
          <div className="space-y-3">
            <Empty className="py-6">
              <EmptyHeader>
                <EmptyMedia variant="icon">
                  <ListChecks aria-hidden />
                </EmptyMedia>
                <EmptyTitle>{emptyLabel}</EmptyTitle>
              </EmptyHeader>
            </Empty>
            {canManage && !adding && (
              <div className="flex justify-center">
                <Button type="button" size="sm" variant="outline" onClick={() => { setError(null); setAdding(true) }}>
                  <Plus aria-hidden className="size-4" />
                  Add rule
                </Button>
              </div>
            )}
          </div>
        ) : (
          <ul className="divide-y">
            {rules.map((rule) => {
              const isEditing = editingId === rule.id
              const isConfirmingDelete = confirmDeleteId === rule.id
              const rowBusy = busyId === rule.id
              return (
                <li key={rule.id} className="space-y-2 py-3.5 first:pt-0 last:pb-0">
                  {isEditing ? (
                    <RuleForm
                      idPrefix={`${id}-edit-${rule.id}`}
                      initialTitle={rule.title}
                      initialDescription={rule.description}
                      initialSeverity={rule.severity}
                      submitLabel="Save"
                      busy={rowBusy}
                      onSubmit={(values) => handleEdit(rule.id, values)}
                      onCancel={() => { setEditingId(null); setError(null) }}
                    />
                  ) : (
                    <div className="flex flex-col gap-2 @2xl/main:flex-row @2xl/main:items-start @2xl/main:justify-between">
                      <div className={cn("min-w-0 space-y-1", !rule.enabled && "opacity-60")}>
                        <div className="flex flex-wrap items-center gap-2">
                          <span className="font-medium text-sm">{rule.title}</span>
                          {severityBadge(rule.severity)}
                          {!rule.enabled && <Badge variant="outline" className="text-[0.6875rem]">Disabled</Badge>}
                        </div>
                        <p className="text-muted-foreground text-sm whitespace-pre-wrap break-words">{rule.description}</p>
                      </div>

                      {canManage && (
                        <div className="flex shrink-0 flex-wrap items-center gap-2">
                          <Switch
                            aria-label={`Toggle ${rule.title}`}
                            checked={rule.enabled}
                            disabled={rowBusy}
                            onCheckedChange={(checked) => handleToggle(rule, checked)}
                          />
                          <Button
                            type="button"
                            variant="outline"
                            size="sm"
                            disabled={rowBusy}
                            onClick={() => { setError(null); setConfirmDeleteId(null); setEditingId(rule.id) }}
                          >
                            <PencilSimple aria-hidden className="size-3.5" />
                            Edit
                          </Button>
                          {isConfirmingDelete ? (
                            <>
                              <Button
                                type="button"
                                variant="destructive"
                                size="sm"
                                disabled={rowBusy}
                                onClick={() => handleDelete(rule.id)}
                              >
                                {rowBusy ? "Deleting…" : "Confirm delete"}
                              </Button>
                              <Button
                                type="button"
                                variant="outline"
                                size="sm"
                                disabled={rowBusy}
                                onClick={() => setConfirmDeleteId(null)}
                              >
                                Cancel
                              </Button>
                            </>
                          ) : (
                            <Button
                              type="button"
                              variant="outline"
                              size="sm"
                              disabled={rowBusy}
                              onClick={() => { setError(null); setConfirmDeleteId(rule.id) }}
                            >
                              <Trash aria-hidden className="size-3.5" />
                              Delete
                            </Button>
                          )}
                        </div>
                      )}
                    </div>
                  )}
                </li>
              )
            })}
          </ul>
        )}
      </div>
    </Tile>
  )
}

export function InheritedTeamRules({
  teamSlug,
  teamName,
  rules,
}: {
  teamSlug: string
  teamName?: string
  rules: ScopedRule[]
}) {
  const label = teamName || teamSlug
  return (
    <Tile
      id="inherited-team-rules"
      title="Inherited from team"
      meta={rules.length > 0 ? `${rules.length}` : undefined}
      action={
        <Link
          to={`/t/${encodeURIComponent(teamSlug)}/rules`}
          className="text-muted-foreground hover:text-foreground text-xs underline underline-offset-4"
        >
          Manage in {label}
        </Link>
      }
    >
      {rules.length === 0 ? (
        <Empty className="py-6">
          <EmptyHeader>
            <EmptyMedia variant="icon">
              <ListChecks aria-hidden />
            </EmptyMedia>
            <EmptyTitle>No team rules inherited from {label}</EmptyTitle>
          </EmptyHeader>
        </Empty>
      ) : (
        <ul className="divide-y">
          {rules.map((rule) => (
            <li key={rule.id} className={cn("space-y-1 py-3 first:pt-0 last:pb-0", !rule.enabled && "opacity-60")}>
              <div className="flex flex-wrap items-center gap-2">
                <span className="font-medium text-sm">{rule.title}</span>
                {severityBadge(rule.severity)}
                {!rule.enabled && <Badge variant="outline" className="text-[0.6875rem]">Disabled</Badge>}
              </div>
              <p className="text-muted-foreground text-sm whitespace-pre-wrap break-words">{rule.description}</p>
            </li>
          ))}
        </ul>
      )}
    </Tile>
  )
}
